package db

import "fmt"

// turboDefaultOffResetSetting marks that the one-time Turbo reset is done.
const turboDefaultOffResetSetting = "turbo_default_off_reset_v1"

// turboDefaultOffResetSQL is the one-time Turbo reset, one statement per entry.
// The updated_at triggers are off for the reset only, so that an upgrade does
// not change updated_at. The chat list is sorted by it.
var turboDefaultOffResetSQL = []string{
	`ALTER TABLE conversations DISABLE TRIGGER trg_conversations_upd`,
	`UPDATE conversations SET turbo = false WHERE turbo`,
	`ALTER TABLE conversations ENABLE TRIGGER trg_conversations_upd`,
	`ALTER TABLE tasks DISABLE TRIGGER trg_tasks_upd`,
	// An unfinished task gets the turbo_changed activity that a switch through
	// the API also records, so its history shows why requests wait after the
	// upgrade.
	`WITH switched_off AS (
    UPDATE tasks SET turbo = false WHERE turbo
    RETURNING id, exploration_id, status, deleted_at, archived_at
)
INSERT INTO activity(exploration_id, worker, kind, summary, metadata)
SELECT exploration_id, 'system', 'turbo_changed',
       'Turbo mode changed from true to false (one-time reset at upgrade)',
       jsonb_build_object('task_id', id, 'changed_by', 'system', 'client_ip', '',
                          'before', true, 'after', false)
FROM switched_off
WHERE deleted_at IS NULL AND archived_at IS NULL
  AND status NOT IN ('done', 'failed', 'timeout')
ORDER BY id`,
	`ALTER TABLE tasks ENABLE TRIGGER trg_tasks_upd`,
}

// resetTurboOnce switches Turbo off once for every chat and task that exists.
// Earlier versions switched it on when a request did not name it, so a stored
// true does not show that an operator chose it. Turbo that an operator switches
// on after the reset stays on.
//
// Finished, archived and deleted tasks are included, because a finished task can
// run again and an archive restore keeps the turbo value of the row. Decisions,
// pins and scope entries that Turbo already approved stay as they are.
//
// The insert of the settings flag is the gate. It is in the same transaction as
// the reset, so a failure leaves no flag and the next start tries again. A
// second caller waits on the uncommitted flag row and then does nothing. Open
// calls this while another connection holds the schema advisory lock, so the
// transaction must not request that lock: it would wait forever.
func (d *DB) resetTurboOnce() error {
	tx, err := d.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback() //nolint:errcheck // no-op after Commit
	res, err := tx.Exec(`INSERT INTO settings(key, value) VALUES ($1, 'true') ON CONFLICT (key) DO NOTHING`, turboDefaultOffResetSetting)
	if err != nil {
		return fmt.Errorf("set %s: %w", turboDefaultOffResetSetting, err)
	}
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return nil
	}
	for i, q := range turboDefaultOffResetSQL {
		if _, err := tx.Exec(q); err != nil {
			return fmt.Errorf("statement %d: %w", i+1, err)
		}
	}
	return tx.Commit()
}
