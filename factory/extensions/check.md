---
name: The check
does: says whether the project works, and is the only way into the main branch
kind: check
---
# The check

Locally: `go vet ./... && go test -count=1 ./...` (on the Mac with `-race`), as `AGENTS.md` says under "Check your work". CI
(`.github/workflows/check.yml`) runs it again from a fresh checkout on every pull request, as the required checks `linux` and `macos`:
vet for darwin, linux and windows, the tests (with `-race` on macOS) and a build of the app. Read the result with `gh pr checks <n>` and a
failed log with `gh run view <run-id> --log-failed`.

Red means no merge, whoever asks. A test that fails now and then is a bug of its own: write it down as an issue. Never skip, delete or
loosen a test to get green; a test that only holds on one OS sets the platform capability it needs or is guarded by build tags. A CI skip is
allowed only when it names an open issue next to it and goes away in the PR that closes that issue.
