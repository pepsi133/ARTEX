<!-- Raw report of a read-only subagent (Claude Opus 5.5). Scope 25-ci-workflows: what the GitHub workflows of the fork do on a push to main, at e9d4217e and at 9c5069c6. Fork settings were checked through the GitHub API by the lead, not by this agent. No second agent checked this report. See ../REPORT.md section 3. -->

I read every file under `.github/` at HEAD and at `upstream/main`. A push of the audit commits to `main` would start one workflow, `ci.yml`, which builds and runs the repository's own Go tests and shell scripts. Nothing in it publishes, comments or uses a secret. The one catch is that five of its jobs get the token permissions from your fork's settings, which I can't see from here (see the verdict). Nothing needs changing before the push. I changed nothing and executed nothing from the repository.

HEAD is actually `91c260e1` (`e9d4217e` plus the two audit commits). `git diff --stat e9d4217e HEAD` lists 29 changed files, all under `security-audit/`, and `.github/` is identical. There's no other CI or automation config at the top level: no renovate, GitLab, CircleCI, Travis, codecov, devcontainer or `action.yml`. `.github/` holds 3 workflows, `dependabot.yml`, `scripts/bot.sh`, an issue form and a PR template.

## Workflows at HEAD

| File | Triggers | Starts on an audit-only push to main? | Effects with no secrets | Secrets used |
|---|---|---|---|---|
| `.github/workflows/ci.yml` | `push: branches: [main]`, `pull_request` (any branch), `workflow_dispatch` (:3-7). No paths filter on the trigger, no tags, no cron. | **Yes.** The job filter decides which jobs run: `govulncheck` runs on every push (:197). `shell` runs because any added file counts (`added: '**'`, :73). `go` and `go-stable` almost certainly run too: `'!*.md'` (:43) should only exclude top-level `.md` files, so `security-audit/**` matches `'**'` (:36). That reading of the filter syntax is from memory. If the filter job fails, every job runs (:77). `web`, `python`, `helm` and `jepa` don't run. | It runs repository code: `go build/vet/test`, and a `sudo` run of a test binary (:108-148). `shell` runs `bash scripts/test-*.sh` (:219-230). The runner downloads from Docker Hub (postgres image), proxy.golang.org / go.dev and vuln.go.dev (govulncheck). It publishes nothing, writes no comments and uploads no artifacts on this path (the only upload is the helm job on failure, :278). | None |
| `.github/workflows/bot.yml` | `issues: opened`, `issue_comment: created`, `pull_request: opened` (:3-9). Strangers can fire all three. | No | The token can write issues and PRs (:11-14). `bot.sh` exits 0 when `DEEPSEEK_API_KEY` is empty (`bot.sh:20`), before any `gh`, `curl` or comment call. With no secret: checkout, then a clean exit. Without the check, it would call api.deepseek.com, comment, add labels and reactions, and create labels. | `DEEPSEEK_API_KEY` (:33), `GITHUB_TOKEN` |
| `.github/workflows/release.yml` | `push: tags: ["v*"]`, `workflow_dispatch` (:2-7) | No. Only a `v*` tag push starts it. | **It needs no secret to publish.** On a tag push it creates a GitHub Release (`softprops/action-gh-release`, :145-153, `contents: write` :88). It also pushes `ghcr.io/<fork owner>/artex` with the token (:233-239, :250, :260). The four sandbox images go to `ghcr.io/baarai/artex-*` (:186) and should be refused, because your token has no rights in that namespace. It also records a build-provenance attestation, which is signed through Sigstore (:125, `id-token: write` :89). Docker Hub is skipped unless `vars.DOCKERHUB_ENABLED == 'true'` (:241). A manual dry run only builds. | `GITHUB_TOKEN`, `DOCKERHUB_USERNAME`/`DOCKERHUB_TOKEN` (:244-245, unused while the variable is unset) |

**Token permissions:**
- `ci.yml` has no workflow-level block. `changes` is read-only (:14-16), and so are `govulncheck`, `helm` and `jepa`. `go`, `go-stable`, `shell`, `web` and `python` set nothing, so they get your fork's default workflow permissions.
- `bot.yml` sets permissions for the whole workflow (:11-14).
- `release.yml` sets `contents: read` for the workflow (:9). Job-level grants: `release` (:87-90), `sandbox-images` and `docker` get `packages: write` (:162-164, :226-228).

**Third-party actions:** every `uses:` is pinned to a 40-character commit SHA. That covers `dorny/paths-filter`, `golang/govulncheck-action`, `anchore/sbom-action`, `softprops/action-gh-release`, the `docker/*` actions and the `actions/*` ones. One harmless slip: `release.yml:92` labels the checkout SHA `# v4.4.0`, while every other use of that SHA says `# v7.0.1`.

## Dependabot and other automation

- **`.github/dependabot.yml`:** weekly updates for docker and github-actions (:10-31). When it runs, it opens PRs on your fork. As far as I know, GitHub doesn't run Dependabot version updates on forks until you turn them on, but I couldn't confirm that from here.
- **Issue form and PR template:** these are passive. The issue form's `labels: ["question"]` (`installation.yml:4`) is applied by GitHub when someone uses the form.
- **No injected text:** none of the `.github` files contains text aimed at an AI agent or auditor. The prompts inside `bot.sh` are written for the DeepSeek model.

## Upstream changes to `.github` (HEAD vs `upstream/main`)

Only `ci.yml` and `bot.sh` differ. `bot.yml`, `release.yml` and `dependabot.yml` are identical.

- **`ci.yml`:**
  - adds a `concurrency` group;
  - splits `go` into `go-checks` and a 3-shard `go-test`, plus a `go` gate job with `permissions: {}`;
  - changes the condition to `outputs.go != 'false'`, which runs more often, not less;
  - pulls postgres from `public.ecr.aws`, so that host joins the list;
  - adds `bash scripts/test-bot-mention.sh`.

  Triggers and secrets are unchanged, and the new jobs set no permissions apart from the gate job.
- **`bot.sh`:** adds a mention parser. The empty-key exit is still at line 20.

After a merge, the verdict below stays the same.

## Verdict

**Audit-only push to `main`, no secrets:**
- `ci.yml` runs `changes`, `govulncheck`, `shell`, and almost certainly `go` and `go-stable`.
- Nothing is published, released, commented or labelled.
- Network traffic is limited to downloading packages and images from the hosts listed above.

The real exposure is that repository code runs on the runner:
- `actions/checkout` keeps the token in `.git/config`, because `persist-credentials` isn't set to false.
- `go`, `go-stable` and `shell` get the default permissions.

So code you consider untrusted holds a token. If the fork's default is "Read and write", that code could push to the fork. A quick grep of the test scripts and Go code found no `git push` or token use, but that's not proof.

**Events outsiders can trigger on a public fork:**
- **`bot.yml` (issues, comments, PRs):** it starts, then exits at `bot.sh:20`, so no external call and no comment.
- **`ci.yml` on an outsider PR:** this runs the attacker's code. Fork PRs get a read-only token and no secrets, so it can't write to the repo or a registry. It can make outbound network calls and use your Actions minutes.
- **`bot.yml` on an outsider PR:** it runs the PR's own copy of `bot.sh`, under the same read-only, no-secrets limits.
- **Approval gate:** GitHub's "require approval for outside contributors" setting gates both of these.
- **`release.yml` and manual runs:** strangers can't start either.

**Where a publish could happen:** only through `release.yml`, if a `v*` tag reaches the fork. Your local repo has 7 tags, including `v0.5.1` to `v0.7.2`. A `git push --tags`, or a new upstream tag pushed later, would create a Release and a GHCR package on your account without any secret. Pushing a tag that already exists on the fork does nothing. Plain `git push origin main` doesn't push tags, and no `push.followTags` is configured.

**Settings to check on GitHub, which I couldn't see from here:**
1. Whether `pepsi133/ARTEX` is a real GitHub fork. If it is, Actions are normally off until someone clicks "enable workflows" on the Actions tab, so nothing at all would run. That comes from my knowledge of GitHub, not from this repo.
2. Settings → Actions → General → "Workflow permissions": it should be "Read repository contents".
3. Whether outside contributors need approval before workflows run.
4. Whether Dependabot version updates are on.

Possible changes, which I haven't made and won't without your go-ahead:
- Disable Actions on the fork, or disable `ci.yml`, `bot.yml` and `release.yml` one by one.
- Set the default workflow token to read-only.
- Push only `main`, never `--tags`.

**Open question:** is `pepsi133/ARTEX` a GitHub-created fork with Actions already enabled? The answer decides whether anything runs at all.
