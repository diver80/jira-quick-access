# 🚀 Jira Quick Access

Jira tickets that live at the edge of your screen. A native desktop companion for Jira Cloud and Jira Data Center, built in Go with [gogpu/ui](https://github.com/gogpu/ui) and native macOS WebKit.

No dock clutter, no window to manage. Slide the pointer to the edge of the screen and the deck fans out.

🌐 **Website:** [diver80.github.io/jira-quick-access](https://diver80.github.io/jira-quick-access/) (English and German).

📥 **Download:** the [latest release on GitHub](https://github.com/diver80/jira-quick-access/releases/latest), or with Homebrew: `brew install --cask diver80/tap/jira-quick-access` (details in [How to Install](#-how-to-install--launch-on-macos)). Open source under the [MIT License](LICENSE). What changed between versions: [CHANGELOG.md](CHANGELOG.md).

Current source version: **1.3.3** (`main.go`, `build.sh`). Build outputs are generated locally under `dist/` and are not committed to Git; release binaries are on [GitHub Releases](https://github.com/diver80/jira-quick-access/releases).

> [!NOTE]
> **Platform support**: **macOS (Darwin) is the primary platform and the only one that is tested** (native Cocoa edge docking, embedded WebKit, Retina icons; the app requires macOS 12 or later because Go 1.25+ does; *Launch at login* macOS 13 or later). Windows and Linux builds are experimental and not tested: tickets open in the default browser (no embedded ticket view), the fan closes after 8 seconds without pointer movement ([#1](https://github.com/diver80/jira-quick-access/issues/1)), and the global hotkey, notifications, launch at login and always-on-top/auto-hide are not available.

---

> [!NOTE]
> **The screenshots are outdated.** They were taken around **v1.0.x** and do not show newer parts of the app such as the board, the Changes tab, the ticket header actions, the overview icon on the capsule or the four settings tabs. The text below describes the current version.

| At rest | Fanned | A ticket pulled open |
|---|---|---|
| ![The deck at rest: frosted capsule with instance beacons and status gauges (v1.0.x)](docs/screenshots/rest.png) | ![The deck fanned into shingled pastel tabs (v1.0.x)](docs/screenshots/fan.png) | ![A ticket pulled open in the embedded WebKit view (v1.0.x)](docs/screenshots/expanded.png) |

| State | What you see | Trigger |
|---|---|---|
| **Rest** | A 36 pt frosted glass capsule on the screen edge — glowing beacons, live ticket counts and proportional status gauges (To Do / In Progress / Done) per instance, plus the overview and settings icons | idle |
| **Fan** | Ticket tabs shingle down the edge with instant search, multi-instance cycling and Dock-style hover magnification | pointer enters the capsule |
| **Expanded** | The ticket slides open in an embedded WebKit view, with Jira's global navigation header removed (macOS; elsewhere the ticket opens in the browser) | click a tab |

---

## ⚙️ Settings

![Settings overlay, Jira instances tab (v1.0.x layout; tenant and names pixelated)](docs/screenshots/settings.png)

*The screenshot shows the settings layout of v1.0.x. Today the overlay has four tabs:*

| Tab | What it holds |
|---|---|
| **Jira instances** | One sub-tab per instance (**+ Add** for another): instance name, Jira base URL, user email, API token and ticket query (JQL); the instance accent color; the **Changelog** switch for that instance's Changes tab; **Import .env** and **Test connection**. |
| **Application** | Window & display: dock to the left or right edge, always on top, auto-hide, which display. Background updates: ticket refresh and Atlassian health refresh intervals (seconds, with presets), health monitoring on/off. Data source & diagnostics: Live/Demo mode and debug logging. |
| **System** | *Launch at login*, the global hotkey ⌥⌘J, notifications, ticket order (Jira order, last updated, priority, status) and the update check (**Check daily**, **Check now**, release notes). |
| **Shortcuts** | An overview of all key bindings (see *Shortcuts* below). |

Window & display options and everything on the System tab apply and save immediately. Everything else is applied with **Save all settings**, which covers all instances and the application settings at once.

You can also put a `.env` file (see [`.env.example`](.env.example)) in the app's working directory and click **Import .env** on the **Jira instances** tab to fill in the selected instance's credentials. (The `.env` is read from the current working directory, see [#7](https://github.com/diver80/jira-quick-access/issues/7).)

Where the settings are stored is described under [Security & privacy](#-security--privacy).

---

## 🌐 Atlassian Cloud Live-Status

![Atlassian Cloud status panel (v1.0.x)](docs/screenshots/status.png)

Service health of 8 Atlassian Cloud products (**Jira Software**, **Jira Service Management**, **Confluence**, **Bitbucket**, **Atlassian Migrations**, **Atlassian Analytics**, **Rovo**, **Rovo Dev**) from Atlassian's public status pages, with links to each product's status page. It can be switched off in **Settings → Application**.

---

## ✨ Features

### 🏝️ Three states on the edge
- **Resting capsule (36×224)**: a frosted glass capsule anchored to the screen edge, with instance beacons, count badges and gauge lines scaled against the largest workload. A site with unseen changes shows its ticket count in amber.
- **Fan deck (120×H)**: vertical tabs cascade down the edge. Hovering a tab lifts it like an icon in the macOS Dock.
- **Embedded WebKit (780×580, macOS)**: a native `WKWebView` shows the full Jira issue. A user script removes Atlassian's global navigation header. The view gets no credentials from the app; you log in to Jira in it as in a browser (cookies/SSO).

### 🌐 Several Jira instances
- Jira Cloud and Data Center instances side by side, each with its own credentials, JQL and accent color.
- Cycle through instances with a click on the header pill in the fan.
- If one site fails, its tickets stay visible from the last refresh and its beacon turns red; the other sites keep updating.

### 🧰 Ticket panel, board, changes, notifications, updates
- **Ticket header**: the ticket key and summary with **Copy key**, **Copy link**, **Copy branch** and **Open ↗** (browser).
- **Board**: the **Overview** button (or `⌘B`) shows the same tickets — configured JQL, instance filter and search — in three read-only columns by Jira status category: *To Do*, *In Progress*, *Done*. Click a card to open the ticket, or its **ticket key** to see that ticket's changes.
- **Changes**: the board's second tab is a changelog per instance for the tickets of its JQL filter — status changes, other field updates (assignee, priority, sprint, …), **new and edited comments** with author and excerpt, and tickets entering or leaving the filter — grouped by day, newest first. Comments that @mention you are highlighted and announced with a notification. New entries since your last visit get a dot (and a counter on the tab, a dot on the Overview button and an amber ticket count on the resting capsule); your own changes never count as new, and **Hide mine** hides them from the list. Click an entry to open the ticket, scrolled to the comment; click its **ticket key** to show only that ticket's changes (`Esc` or the chip in the header clears the filter). Each refresh runs one extra search per instance (`updated` since the last check, with Jira's changelog) plus one comment request per changed ticket; the first check looks back 7 days. Entries are kept 30 days. The changelog can be switched off per instance.
- **Notifications (macOS)**: after each refresh, new tickets (any ticket that is new in an instance's JQL result) and status changes are announced. Changes to tickets you opened in the last 15 minutes are skipped; clicking a notification opens the ticket.
- **Ticket order**: Jira order (each instance's JQL `ORDER BY`), last updated, priority or status.
- **Update check**: once a day the app asks GitHub for the latest release and shows a notice in Settings when a newer version exists. It downloads and installs nothing.

### ⌨️ Shortcuts
Standard macOS clipboard shortcuts work in the embedded WebKit view and in input fields. **Settings → Shortcuts** lists all app shortcuts.

| Shortcut | Action |
|---|---|
| `⌘V` | Paste (API tokens, OTP / 2FA verification codes, text) |
| `⌘C` | Copy selected text |
| `⌘A` | Select all |
| `⌘Z` | Undo |
| `⌥⌘J` | Global hotkey (macOS): open the ticket list with search focused from any app (press again to close) |
| `↑` / `↓` | Select the previous / next ticket |
| `⌘K` / `⌘F` | Focus the ticket search |
| `⌘R` | Refresh tickets now |
| `⌘B` | Open or close the board |
| `⌘L` | Open or close the **Changes** tab of the board |
| `⌘O` | Open the selected ticket in the browser |
| `⌘C` | Copy the selected ticket key (outside text fields) |
| `⌘⇧C` | Copy a Git branch name for the selected ticket (`feature/OPS-12-fix-login-timeout`) |
| `Esc` / `⌘W` | Clear the search, close the ticket view, board or settings, or collapse the fan to the resting capsule |
| `Backspace` | Erase the search query in the fan |
| `Tab` / `⇧Tab` / `Enter` | Next / previous field in the settings overlay |

---

## 🔒 Security & privacy

- **Where your data lives**: everything stays on your machine, in `~/.jira-quick-access/` (Windows: `%USERPROFILE%\.jira-quick-access\`): `config.json` (instances, JQL, settings and API tokens), the safety copies `config.json.bak` and `backups/`, and `changelog.json` (the Changes tab, including comment excerpts, kept 30 days). The folder is created with permissions `0700`, the files with `0600`.
- **API tokens are currently stored in plain text** in those files, protected only by the file permissions. Moving them to the macOS Keychain is tracked in [#2](https://github.com/diver80/jira-quick-access/issues/2). Tokens are masked in the UI (`AT••••••••••••00`) and in debug logs.
- **No telemetry**: no account, no server of its own, no analytics or tracking. Besides your Jira sites, the app only contacts Atlassian's public status pages (health monitoring) and the GitHub releases API (update check); both can be switched off in Settings.
- **Update check only notifies**: it never downloads or installs anything.
- **Direct to Jira**: requests go straight from your machine to the Jira instances you configured. Use `https://` base URLs; `http://` is still accepted today ([#3](https://github.com/diver80/jira-quick-access/issues/3)).
- **Read-only towards Jira**: the app only reads from your Jira instances; it changes no tickets.

To report a vulnerability, see [SECURITY.md](SECURITY.md).

---

## 🍎 How to Install & Launch on macOS

#### Option A: Homebrew Cask (recommended)
```bash
brew install --cask diver80/tap/jira-quick-access
brew upgrade --cask jira-quick-access   # later, to update
```

> **First launch note:** the app is only ad-hoc signed, not notarized. If macOS blocks it on first launch, run:
> ```bash
> xattr -dr com.apple.quarantine "/Applications/Jira Quick Access.app"
> ```

#### Option B: DMG
Download the `…-macOS-Universal.dmg` of the [latest release](https://github.com/diver80/jira-quick-access/releases/latest), open it in Finder and drag **Jira Quick Access** onto the **Applications** shortcut.

#### Option C: Build it yourself
Run `./build.sh install` (on a Mac). It builds the Universal 2 app, installs it into `/Applications/` and clears the quarantine flag.

### 🚀 Launching & autostart
1. **Launch**: press `⌘ + Space`, type `Jira Quick Access`, hit `Enter`.
2. **Launch at login (optional)**: turn on **Settings → System → Launch at login** (macOS 13+). If macOS asks, allow the app under **System Settings → General → Login Items**.

---

## 🛠️ Development

Requires **Go 1.27+** (`go.mod`); `go.mod` pins toolchain **go1.27.3**, which the go command downloads automatically when your local Go is older. The macOS build uses cgo with Cocoa/WebKit (Xcode command line tools); Windows and Linux builds need no C libraries (`CGO_ENABLED=0`).

```bash
go run .                                   # development run
go run . --version                         # print the version
go vet ./... && go test -count=1 ./...     # the check (on a Mac add -race)

# after changes to pkg/window or a platform branch, also:
GOOS=darwin CGO_ENABLED=0 go vet ./... && GOOS=windows go vet ./... && GOOS=linux go vet ./...
```

The tests never touch your real `~/.jira-quick-access/`: under `go test` the config is redirected to a temporary folder (unless `JIRA_QUICK_ACCESS_CONFIG` is set, so don't export it while testing).

`build.sh` builds into `dist/`:

| Command | Result |
|---|---|
| `./build.sh mac` (also `osx`, `darwin`, `dmg`) | `dist/osx.noindex/Jira Quick Access.app` (Universal 2 with `lipo`), `.dmg` and `.tar.gz` in `dist/osx/` |
| `./build.sh windows` (`win`) | `dist/win/jira-quick-access-v<version>-windows-{amd64,arm64}.zip` |
| `./build.sh linux` (`lin`) | `dist/lin/jira-quick-access-v<version>-linux-{amd64,arm64}.tar.gz` |
| `./build.sh all` (default) | cleans `dist/`, then all of the above |
| `./build.sh install` | builds the macOS app and installs it into `/Applications/` |
| `./build.sh clean` | empties `dist/` |
| `./build.sh release` | the maintainer's release (GitHub release + Homebrew cask) — not for contributors |

**CI**: [`.github/workflows/check.yml`](.github/workflows/check.yml) runs on every pull request and on `main`. The required checks are `linux` (vet for linux and windows, `go test -race`, linux and windows builds) and `macos` (vet with and without cgo, `go test -race`, the cgo build as released).

### Code layout

```
jira-quick-access/
├── main.go                   # start, window setup, poll loop, update check, --version
├── build.sh                  # builds, packaging, install, release
├── assets/                   # app icon and its generator, generate_og.go (the site's og.png)
├── docs/                     # project website (GitHub Pages from main /docs): index.html, de/, og.png
│   └── screenshots/          # README and site screenshots (v1.0.x)
├── factory/                  # how the agent team works (OpenFactory)
├── .github/workflows/        # CI (check.yml)
└── pkg/
    ├── jira/
    │   ├── client.go         # REST client: Cloud /rest/api/3/search/jql, DC /rest/api/2/search, transitions
    │   ├── models.go         # Config, InstanceConfig, Issue, Transition, defaults
    │   ├── storage.go        # config.json, backups, .env import
    │   ├── config_snapshot.go # independent copies of the config
    │   ├── changelog*.go     # Changes feed: search, comments, ADF/wiki text, changelog.json store
    │   ├── sort.go           # ticket order
    │   └── mock.go           # demo data
    ├── status/               # Atlassian Statuspage client
    ├── update/               # GitHub releases/latest check (notice only)
    ├── ui/
    │   ├── app_view.go       # root view and state machine Rest → Fan → Expanded
    │   ├── board.go          # board (To Do / In Progress / Done)
    │   ├── changes.go        # Changes tab: changelog, unread marks, mentions
    │   ├── settings_layout.go, settings_overlay.go, settings_interaction.go  # the settings overlay
    │   ├── shortcuts.go      # key bindings
    │   ├── features.go, components.go, icons.go
    │   └── theme.go          # colors, sizes, fonts
    └── window/               # platform layer
        ├── manager.go        # the Manager interface the UI talks to
        ├── browser.go        # OpenURL: http(s) links in the default browser
        ├── manager_darwin.go, system_darwin.m, webview_delegate_darwin.m  # macOS: NSPanel, docking, WKWebView, hotkey, notifications
        ├── system_darwin.go, system_other.go                             # hotkey, notifications, launch at login (macOS) / no-op stubs
        ├── manager_windows.go, manager_fallback.go                       # Windows / Linux (reduced)
        └── capabilities_*.go # what the platform can do
```

---

## 🤝 Contributing

Issues and pull requests are welcome. Plans and known problems are tracked as [GitHub issues](https://github.com/diver80/jira-quick-access/issues). How the project is built — code map, security rules, the check, UI-thread rules and how changes are reviewed — is in [AGENTS.md](AGENTS.md); please read it before you open a pull request.

---

## 📄 License

MIT License — see [LICENSE](LICENSE).
