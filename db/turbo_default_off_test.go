package db

import (
	"fmt"
	"sync"
	"testing"
	"time"
)

// assertTurboDefaultsOff checks that conversations and tasks are the only
// tables with a turbo column and that both columns default to false.
func assertTurboDefaultsOff(t *testing.T, d *DB) {
	t.Helper()
	var got string
	if err := d.QueryRow(`SELECT COALESCE(string_agg(table_name::text || '=' || COALESCE(column_default::text, 'none'), ' ' ORDER BY table_name::text), '')
		FROM information_schema.columns WHERE table_schema=current_schema() AND column_name='turbo'`).Scan(&got); err != nil {
		t.Fatalf("read turbo column defaults: %v", err)
	}
	if want := "conversations=false tasks=false"; got != want {
		t.Fatalf("turbo column defaults = %q, want %q", got, want)
	}
}

// insertChat stores a chat with an old updated_at. An empty turbo leaves the
// value to the column default.
func insertChat(t *testing.T, d *DB, title, turbo string, updatedAt time.Time) int64 {
	t.Helper()
	columns, values := "", ""
	if turbo != "" {
		columns, values = ", turbo", ", "+turbo
	}
	var id int64
	if err := d.QueryRow(`INSERT INTO conversations(agent_key, title, updated_at`+columns+`)
		VALUES ('auto', $1, $2`+values+`) RETURNING id`, title, updatedAt).Scan(&id); err != nil {
		t.Fatalf("insert chat %q: %v", title, err)
	}
	return id
}

// A new database has the false default, also for an INSERT that does not name
// the column.
func TestTurboColumnDefaultsOffOnFreshDatabase(t *testing.T) {
	d, err := Open(scratchDSN(t, "turbo_default_fresh"))
	if err != nil {
		t.Fatal(err)
	}
	defer d.Close()
	assertTurboDefaultsOff(t, d)
	if d.ConversationTurbo(insertChat(t, d, "column default", "", time.Now())) {
		t.Fatal("a chat that takes the column default has turbo=true")
	}
}

// clearTurboReset returns a database to the state before the reset: a true
// column default and no settings flag.
func clearTurboReset(t *testing.T, d *DB) {
	t.Helper()
	if _, err := d.Exec(`ALTER TABLE conversations ALTER COLUMN turbo SET DEFAULT true`); err != nil {
		t.Fatalf("restore the old column default: %v", err)
	}
	if _, err := d.Exec(`DELETE FROM settings WHERE key=$1`, turboDefaultOffResetSetting); err != nil {
		t.Fatalf("delete the reset flag: %v", err)
	}
}

// Migration 0040 adds the column with a true default. On a database that did not
// apply it yet, schema.sql adds the column first, so the default stays false.
func TestTurboColumnDefaultsOffBeforeMigration0040(t *testing.T) {
	dsn := scratchDSN(t, "turbo_default_pre0040")
	d, err := Open(dsn)
	if err != nil {
		t.Fatalf("initial Open: %v", err)
	}
	for _, q := range []string{
		`ALTER TABLE conversations DROP COLUMN turbo`,
		`DELETE FROM schema_migrations WHERE version >= 40`,
		`INSERT INTO conversations(agent_key, title) VALUES ('auto', 'pre-0040 chat')`,
	} {
		if _, err := d.Exec(q); err != nil {
			t.Fatalf("%s: %v", q, err)
		}
	}
	d.Close()

	d, err = Open(dsn)
	if err != nil {
		t.Fatalf("Open with migration 0040 pending: %v", err)
	}
	defer d.Close()
	assertTurboDefaultsOff(t, d)
	var turbo bool
	if err := d.QueryRow(`SELECT turbo FROM conversations WHERE title='pre-0040 chat'`).Scan(&turbo); err != nil {
		t.Fatal(err)
	}
	if turbo {
		t.Error("the pre-0040 chat has turbo=true")
	}
}

// The first Open of an upgraded database makes the column default false and
// switches Turbo off for every chat and task. A later Open leaves the choice of
// the operator alone.
func TestTurboResetRunsOnce(t *testing.T) {
	dsn := scratchDSN(t, "turbo_reset")
	d, err := Open(dsn)
	if err != nil {
		t.Fatalf("initial Open: %v", err)
	}
	newTask := func(name string, turbo bool, set string) *Task {
		t.Helper()
		opts := TaskCreateOptions{Turbo: turbo}
		if turbo {
			opts.TurboChangedBy = "alice"
		}
		task, err := d.CreateTaskWithOptions(name, "goal", opts)
		if err != nil {
			t.Fatalf("create task %q: %v", name, err)
		}
		if _, err := d.Exec(`UPDATE tasks SET `+set+` WHERE id=$1`, task.ID); err != nil {
			t.Fatalf("prepare task %q: %v", name, err)
		}
		return task
	}
	running := newTask("running turbo", true, "status='running'")
	done := newTask("done turbo", true, "status='done'")
	paused := newTask("paused turbo", true, "status='paused'")
	failed := newTask("failed turbo", true, "status='failed'")
	timedOut := newTask("timeout turbo", true, "status='timeout'")
	// Unfinished, so only the archive columns keep them out of the history.
	archived := newTask("archived turbo", true, "status='paused', deleted_at=now(), archived_at=now()")
	deleted := newTask("deleted turbo", true, "status='paused', deleted_at=now()")
	plain := newTask("running plain", false, "status='running'")
	tasks := []*Task{running, paused, done, failed, timedOut, archived, deleted, plain}

	clearTurboReset(t, d)
	old := time.Date(2024, 1, 2, 3, 4, 5, 0, time.UTC)
	chatDefault := insertChat(t, d, "legacy default", "", old)
	chatOn := insertChat(t, d, "legacy on", "true", old)
	chatOff := insertChat(t, d, "legacy off", "false", old)
	if !d.ConversationTurbo(chatDefault) || !d.ConversationTurbo(chatOn) || d.ConversationTurbo(chatOff) {
		t.Fatal("the fixture does not have the expected chat turbo values")
	}
	taskState := func(id int64) (turbo bool, updatedAt time.Time) {
		t.Helper()
		if err := d.QueryRow(`SELECT turbo, updated_at FROM tasks WHERE id=$1`, id).Scan(&turbo, &updatedAt); err != nil {
			t.Fatalf("read task %d: %v", id, err)
		}
		return turbo, updatedAt
	}
	taskUpdated := map[int64]time.Time{}
	for _, task := range tasks {
		turbo, updatedAt := taskState(task.ID)
		if turbo != (task != plain) {
			t.Fatalf("task %q has turbo=%v before the upgrade", task.Description, turbo)
		}
		taskUpdated[task.ID] = updatedAt
	}
	d.Close()

	// The upgrade.
	d, err = Open(dsn)
	if err != nil {
		t.Fatalf("Open with the reset pending: %v", err)
	}
	assertTurboDefaultsOff(t, d)
	for _, id := range []int64{chatDefault, chatOn, chatOff} {
		var turbo bool
		var updatedAt time.Time
		if err := d.QueryRow(`SELECT turbo, updated_at FROM conversations WHERE id=$1`, id).Scan(&turbo, &updatedAt); err != nil {
			t.Fatalf("read chat %d: %v", id, err)
		}
		if turbo || !updatedAt.Equal(old) {
			t.Errorf("chat %d after the upgrade: turbo=%v updated_at=%v, want false and %v", id, turbo, updatedAt, old)
		}
	}
	for _, task := range tasks {
		turbo, updatedAt := taskState(task.ID)
		if turbo || !updatedAt.Equal(taskUpdated[task.ID]) {
			t.Errorf("task %d after the upgrade: turbo=%v updated_at=%v, want false and %v", task.ID, turbo, updatedAt, taskUpdated[task.ID])
		}
	}
	// Only the unfinished Turbo tasks record the reset.
	created := `{"task_id":%[1]d,"changed_by":"alice","client_ip":"","before":false,"after":true}`
	reset := `{"task_id":%[1]d,"changed_by":"system","client_ip":"","before":true,"after":false}`
	for _, c := range []struct {
		task *Task
		want string
	}{
		{running, fmt.Sprintf("["+created+","+reset+"]", running.ID)},
		{paused, fmt.Sprintf("["+created+","+reset+"]", paused.ID)},
		{done, fmt.Sprintf("["+created+"]", done.ID)},
		{failed, fmt.Sprintf("["+created+"]", failed.ID)},
		{timedOut, fmt.Sprintf("["+created+"]", timedOut.ID)},
		{archived, fmt.Sprintf("["+created+"]", archived.ID)},
		{deleted, fmt.Sprintf("["+created+"]", deleted.ID)},
		{plain, "[]"},
	} {
		if got, want := turboActivity(t, d, c.task.ExplorationID), normJSON(t, d, c.want); got != want {
			t.Errorf("turbo activity of task %d = %s, want %s", c.task.ID, got, want)
		}
	}
	var triggers int
	if err := d.QueryRow(`SELECT count(*) FROM pg_trigger
		WHERE tgname IN ('trg_conversations_upd', 'trg_tasks_upd') AND tgenabled='O'`).Scan(&triggers); err != nil {
		t.Fatal(err)
	}
	if triggers != 2 {
		t.Errorf("enabled updated_at triggers = %d, want 2", triggers)
	}
	if v, _, err := d.GetSetting(turboDefaultOffResetSetting); err != nil || v != "true" {
		t.Errorf("reset flag = %q, %v, want true", v, err)
	}

	// The operator switches Turbo on again. The next start keeps that choice.
	if _, err := d.UpdateConversationTurbo(chatOn, true); err != nil {
		t.Fatal(err)
	}
	on := true
	if _, err := d.UpdateTask(running.ID, TaskPatch{Turbo: &on, ChangedBy: "alice"}); err != nil {
		t.Fatal(err)
	}
	d.Close()
	d, err = Open(dsn)
	if err != nil {
		t.Fatalf("Open after the upgrade: %v", err)
	}
	defer d.Close()
	if !d.ConversationTurbo(chatOn) {
		t.Error("the next start reset the chat that the operator switched on")
	}
	if d.ConversationTurbo(chatDefault) {
		t.Error("the next start switched Turbo on for another chat")
	}
	if turbo, _ := taskState(running.ID); !turbo {
		t.Error("the next start reset the task that the operator switched on")
	}
	want := normJSON(t, d, fmt.Sprintf("["+created+","+reset+","+created+"]", running.ID))
	if got := turboActivity(t, d, running.ExplorationID); got != want {
		t.Errorf("turbo activity after the next start = %s, want %s", got, want)
	}
}

// A failed reset leaves no flag and no partial change. Two callers that start
// together apply the reset one time.
func TestTurboResetIsAtomicAndConcurrencySafe(t *testing.T) {
	d, err := Open(scratchDSN(t, "turbo_reset_race"))
	if err != nil {
		t.Fatal(err)
	}
	defer d.Close()
	task, err := d.CreateTaskWithOptions("turbo", "goal", TaskCreateOptions{Turbo: true, TurboChangedBy: "alice"})
	if err != nil {
		t.Fatal(err)
	}
	chat := insertChat(t, d, "turbo", "true", time.Now())
	clearTurboReset(t, d)

	// The tasks statements run after the chats, so the missing trigger fails the
	// reset when the chats are already updated.
	if _, err := d.Exec(`ALTER TRIGGER trg_tasks_upd ON tasks RENAME TO trg_tasks_upd_away`); err != nil {
		t.Fatal(err)
	}
	if err := d.resetTurboOnce(); err == nil {
		t.Fatal("the reset succeeded without trg_tasks_upd")
	}
	if _, ok, err := d.GetSetting(turboDefaultOffResetSetting); err != nil || ok {
		t.Fatalf("reset flag after a failed reset: present=%v err=%v, want absent", ok, err)
	}
	if !d.ConversationTurbo(chat) {
		t.Fatal("the failed reset switched the chat off")
	}
	if _, err := d.Exec(`ALTER TRIGGER trg_tasks_upd_away ON tasks RENAME TO trg_tasks_upd`); err != nil {
		t.Fatal(err)
	}

	errs := make([]error, 2)
	var wg sync.WaitGroup
	for i := range errs {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			errs[i] = d.resetTurboOnce()
		}(i)
	}
	wg.Wait()
	for i, err := range errs {
		if err != nil {
			t.Errorf("concurrent reset %d: %v", i, err)
		}
	}
	if d.ConversationTurbo(chat) {
		t.Error("the chat still has turbo=true after the reset")
	}
	want := normJSON(t, d, fmt.Sprintf(`[{"task_id":%[1]d,"changed_by":"alice","client_ip":"","before":false,"after":true},
		{"task_id":%[1]d,"changed_by":"system","client_ip":"","before":true,"after":false}]`, task.ID))
	if got := turboActivity(t, d, task.ExplorationID); got != want {
		t.Errorf("turbo activity = %s, want %s", got, want)
	}
}
