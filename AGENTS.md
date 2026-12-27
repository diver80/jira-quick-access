# jira-quick-access
Jira Quick Access: Jira tickets at the edge of the screen. A frameless rail docked to the right screen edge shows the user's tickets of one or
more Jira instances (Cloud and Data Center); hovering fans them out, clicking opens a ticket in an embedded WebKit view. Plus a board, a
per-instance Changes tab with unread counts and @mention notifications, and the Atlassian Cloud status. Go (`main.go`, `pkg/`) on
[gogpu/ui](https://github.com/gogpu/ui), with a native Cocoa/WebKit layer in Objective-C via cgo (`pkg/window/*_darwin.*`).

## Product
- **For** people who work in Jira all day, on macOS (primary, the maintainer's daily driver and the only tested platform).
- **Must do well:** the rail is always there and never in the way; tickets, counts and changes are current without the user doing anything;
  a ticket opens instantly; API tokens stay secret; several instances (Cloud + DC) side by side.
- **Won't:** no account, server or telemetry of its own; no Electron; never write to Jira without a click by the user (today the UI
  only reads from Jira). Windows and Linux builds are experimental: tickets open in the browser, no hotkey, notifications, auto-hide or
  launch at login.
- Plans and open decisions: GitHub issues (e.g. #12: mygo 1.0 and a `pkg/jira` shared with OmaCove). `docs/OPEN_TASKS.md` is older notes.

## Design
Calm, native-looking macOS chrome: a frosted capsule on the edge, pastel ticket tabs, the instance's accent colour, motion only where it
explains (fan, magnification, slide-open). Colours, sizes and fonts come from `pkg/ui/theme.go`; reuse what is there before making new
ones. Check every view you change at rest, fanned and expanded, empty (no tickets, no instance), full (many tickets, long summaries),
failing (instance unreachable, bad token), with one and several instances, docked left and right, and on a small and a Retina screen.
Screenshots for the README and the project site live in `docs/screenshots/`; take them in demo mode only, never with real
Jira data (no ticket keys, summaries, site names or emails, not even pixelated). The site (`docs/index.html` English, `docs/de/index.html`
German, GitHub Pages from `main` `/docs`) states facts from the README; change both together. `docs/og.png` comes from
`assets/generate_og.go`.

## Code map
- `main.go`: start, window setup, poll loop, update check.
- `pkg/jira`: REST client (`client.go`: Cloud `/rest/api/3/search/jql` with `nextPageToken`, DC `/rest/api/2/search`), config and its
  backups (`storage.go`, `~/.jira-quick-access/config.json`), changelog/comments feed (`changelog*.go`), demo data (`mock.go`).
- `pkg/status`: Atlassian Statuspage feed. `pkg/update`: checks GitHub `releases/latest` and only shows a notice; it downloads nothing.
- `pkg/ui`: everything drawn (`app_view.go` state machine Rest → Fan → Expanded, `board.go`, `changes.go`, `settings_*.go`, `theme.go`).
- `pkg/window`: the platform layer. `manager_darwin.go` + `system_darwin.m` + `webview_delegate_darwin.m` (`darwin && cgo`): NSPanel, edge
  docking, auto-hide, WKWebView, hotkey ⌥⌘J, notifications. `manager_windows.go`, `manager_fallback.go`: reduced versions.
  `capabilities_*.go` say what the platform has (`EmbeddedTicketView`, `PointerTracking`); code and tests branch on those.

## Security
- **API tokens are secrets.** Never log, print or show a token: debug logs use `maskForLog`; tests, errors, PRs and chat use fake values.
  Known gap (#2): tokens are stored in plain text in `config.json`, `config.json.bak` and `backups/`. Never add another place that stores
  them in plain text.
- **Tokens go only to the instance they belong to, over https.** Known gap (#3): `http://` base URLs are still accepted. Known gap (#5):
  transitions resolve the instance by key only. Never send a token to a host derived from data Jira returned.
- **The embedded WebKit view gets no credentials;** login is the page's own (cookies/SSO). Links to other hosts open outside, only `http`,
  `https`, `mailto`. `window.OpenURL` opens only `http(s)` URLs with a host and never uses a shell.
- **Content from Jira and Statuspage is untrusted:** escape it before it goes into HTML (`html.EscapeString`), never build a command from it.
- **Writes to Jira:** the UI only reads from Jira today (`pkg/jira` has transition client code that no view calls). Any write added
  later happens only after a click by the user, against the instance the ticket came from.
- Not a concern: local attackers with the user's account.

## Commands
- `go vet ./... && go test -count=1 ./...`: the check (see below); on the Mac add `-race`
- `go run .`: development run; `./build.sh [mac|windows|linux|all|install|clean]`: local builds into `dist/` (`dist/` is not committed)
- `./build.sh release`: the maintainer's release (GitHub release + `diver80/homebrew-tap`). Agents never run it.

## Check your work
`go vet ./... && go test -count=1 ./...` must pass before you say a change is done, on the Mac also with `-race`. After a change in
`pkg/window` or a platform branch also run `GOOS=darwin CGO_ENABLED=0 go vet ./... && GOOS=windows go vet ./... && GOOS=linux go vet ./...`.
CI (`.github/workflows/check.yml`, required checks `linux` and `macos`) runs it again from a fresh checkout and builds the app. Then start
the app (`go run .`) and use what you changed.
- **Never touch the user's real data in tests:** not `~/.jira-quick-access/` (config with tokens, backups, changelog), not the real
  clipboard or browser where you can avoid it. `storage.go` redirects the config to a temp folder under `go test`, unless
  `JIRA_QUICK_ACCESS_CONFIG` is set (it wins), so never run the tests with it exported; tests that need their own config use
  `t.TempDir()` with `jira.SetConfigFilePathForTesting`. New code that opens URLs goes through the swappable `openURL`
  (`app_view.go`), never `window.OpenURL` directly, so tests can't open a browser (some older call sites in `changes.go`, `app_view.go`,
  `settings_interaction.go` still do, and `TestWindowManagerInterfaceAndLifecycle` calls the real `OpenTicketURL`; move them when you
  touch them).
- **Tests run on every OS.** Tests of the macOS path set the capability they need (`withEmbeddedTicketView`, `withoutNativeFeatures` in
  `pkg/ui/platform_test.go`); tests that need the Cocoa bridge itself live in `*_darwin_test.go` with `//go:build darwin && cgo`.
- **UI thread:** background goroutines (polls, changelog, status, update) change shared state only under `v.mu` and hand UI work to the UI
  thread (`postToUI` / `RunUITasks`, `app_view.go`). Cocoa calls go through `dispatch_async(dispatch_get_main_queue(), …)`; never read
  window frames or the pasteboard off the main thread (known gaps in `docs/OPEN_TASKS.md`).
- **Jira API:** keep both Cloud and DC paths working (`client.go`), keep responses bounded (8 MB), test against `httptest`, never against a
  real instance.

## Language
- Code, comments, commits, PRs, `README.md`, `AGENTS.md`, `factory/`: English. The UI is English.
- `HANDOFF.md` and answers to the maintainer: German, concise, unless he writes English.

## How we work
- **One agent leads:** the one the person talks to. It cuts the work into tasks, hands them on, follows each to the end and answers for it.
- **The roles are kept apart.** No agent holds two of them for the same change.
- **One GitHub issue, one fresh session, one branch and worktree;** the PR body says `Closes #<n>`. The parts of one feature join its branch.
- **A change users notice gets a line under `[Unreleased]` in `CHANGELOG.md`** in the same PR; the maintainer turns it into a version
  at release time.
- **Fix the cause.** A bug fix comes with a test that failed before it. The same kind of problem twice: change the design. Never skip,
  delete or loosen a test to make it pass. The one exception: a CI skip that names an open issue next to it,
  removed in the PR that closes that issue.
- **A second agent, in a fresh session that didn't write the change, reviews it before it merges,** a small fix included, against Security,
  UI thread and the platform rules above. It looks for what breaks, not for style. A change to Security gets two reviewers.
- **After you open a pull request,** read failed checks and comments, fix the cause, and go on until it is through.
- **Merge** only when the review has nothing open **and** all required checks (`linux`, `macos`) are green. Then the agent may merge or turn
  on `gh pr merge --auto --squash`. The maintainer decides the merge when the change touches something under "Ask first".
- **Releases are the maintainer's alone, on his Mac** (`./build.sh release`: version, tag, DMG, cask). Agents never bump the version for a
  release, tag, run `build.sh release`, publish a release or touch `diver80/homebrew-tap`.
- **What the person agreed stays agreed.** Don't ask twice, and don't narrow or delay it without saying so.
- The last message about every change ends with `Reviewed by: <which agent, and what it found>` or `Not reviewed`.
- When a person corrects you, a review finds a real problem, or a check fails for a reason you should have known, add the missing fact to
  the file it belongs in, in the same pull request.

## HANDOFF.md
Local, untracked, in German. Resuming? Read it first. Asked to hand off? Overwrite it (don't append): HEAD/branch/PR, goal and exact next
steps, decisions and rejected options, open risks and unrun checks, relevant paths. Workstream done: reset it to idle.

## The factory
`factory/` says how this team is set up. Read your role's page, and follow the page of the work that fits. Give what you hand on the result
wanted, what is left out and how to check it.
- `factory/roles/`: one page for each role, with what it does and never does
- `factory/workflows/`: one page for each kind of work, with its steps, who does each, and where a person comes in

It can be changed: another role, another order, another place where a person decides. To do that:
1. Read `npx --yes github:AgentlyLabs/openfactory#v1.17.0 guide factory`: it says what a page can hold.
2. Change the page, or add one.
3. Run `npx --yes github:AgentlyLabs/openfactory#v1.17.0 setup`, which adds the agent files a new role needs.
4. Run `npx --yes github:AgentlyLabs/openfactory#v1.17.0` and repair what it finds about `factory/`. Only when that is nothing is the change done.

## Ask first
Reading, tests, builds, edits in this project, branches, PRs and the merges above go without asking. Ask before you delete data, send a
message, spend money, change who has access, touch the real `~/.jira-quick-access/` or a real Jira instance, rewrite git history, or do
anything that can't be undone. Never release.
