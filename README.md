# 🚀 Jira Quick Access

Jira tickets that live at the edge of your screen. A high-performance native desktop companion built in Go with [gogpu/ui](https://github.com/gogpu/ui) and native macOS WebKit.

No dock clutter, no window to manage. Slide the pointer to the right edge and the deck fans out.

📥 **Download:** the [latest release on GitHub](https://github.com/diver80/jira-quick-access/releases/latest), or with Homebrew: `brew install --cask diver80/tap/jira-quick-access` (details in [How to Install](#-how-to-install--launch-on-macos)). Open source under the [MIT License](LICENSE).

Current source version: **1.3.3**. Build outputs are generated locally under `dist/` and are not committed to Git; release binaries and the release history are on [GitHub Releases](https://github.com/diver80/jira-quick-access/releases).

> [!NOTE]
> **Platform Support**: Currently, **only the macOS (Darwin) version is actively tested and verified** (with native Cocoa edge docking, Retina multi-resolution icons, and embedded WebKit). Windows and Linux builds are experimental cross-compilations and not yet thoroughly tested. On Windows and Linux, tickets open in the default browser (no embedded ticket view), the fan closes after 8 seconds without pointer movement, and the global hotkey, notifications, launch at login and always-on-top/auto-hide are not available.

---

| At rest | Fanned | A ticket pulled open |
|---|---|---|
| ![The deck at rest: 36 pt macOS Dock frosted capsule with instance beacons & proportional status gauges](docs/screenshots/rest.png) | ![The deck fanned into shingled pastel tabs](docs/screenshots/fan.png) | ![A ticket pulled open in full-size native WebKit view](docs/screenshots/expanded.png) |

| State | What you see | Trigger |
|---|---|---|
| **Rest** | A 36 pt discrete frosted glass capsule on the right screen edge — glowing beacons, live ticket counts, and proportional status breakdown gauges (To Do / In Progress / Done) per instance | idle |
| **Fan** | Ticket tabs shingle down the edge with instant search, multi-instance cycling, and animated Dock-style hover magnification | pointer enters the capsule |
| **Expanded** | The ticket slides open in full size via embedded hardware-accelerated WebKit, stripped of bloated Jira navigation headers, level with its own side shelf | click a tab |

---

## 📸 Settings & Multi-Instance Management

![Jira Instances & Credentials Settings Overlay](docs/screenshots/settings.png)

Settings are split into **Jira instances** (credentials, JQL, accent color, connection testing, `.env` import, and instance management) and **Application** (window/display controls, refresh intervals, health monitoring, Live/Demo mode, and debug logging). **Save all settings** applies across both sections; window controls apply immediately.

> The screenshot above shows the earlier settings layout. Version **1.0.6** introduces the separated tabs described here.

### 💾 Where Settings & Credentials Are Stored

All instance settings, JQL queries, and credentials are saved locally on your device:

| Operating System | Configuration File Path |
|---|---|
| **macOS & Linux** | `~/.jira-quick-access/config.json` |
| **Windows** | `%USERPROFILE%\.jira-quick-access\config.json` |

You can also drop a `.env` file (see `.env.example`) directly in the app's working directory and click **Import .env** in **Jira instances** to populate the selected instance's credentials.

---

## 🌐 Atlassian Cloud Live-Status

![Atlassian Cloud Status Panel](docs/screenshots/status.png)

Global real-time incident telemetry and service health monitoring across 8 core Atlassian products (**Jira Software**, **Jira Service Management**, **Confluence**, **Bitbucket**, **Atlassian Migrations**, **Atlassian Analytics**, **Rovo**, **Rovo Dev**) with direct links to component statuspages.

---

## ✨ Features & Polish

### 🏝️ 3-State Edge Rail Architecture
- **Resting Capsule (36×224)**: Minimalist frosted glass capsule anchored to the screen edge. Features continuous 1.5px frosted white border stroke, instance beacon halos, centered count badges, and proportional gauge lines scaled against maximum workload.
- **Interactive Fan Deck (120×H)**: Vertical tabs cascade down the edge. Resting the mouse over a tab triggers an organic **macOS Dock lift effect** — sliding 4px to the left with a radiant glowing border and vibrant indicator pill.
- **Embedded WebKit Experience (780×580)**: Native macOS `WKWebView` renders the complete Jira issue directly on screen. Clean user script removes global Atlassian navigation headers, giving you pure issue content.

### 🌐 Multi-Instance Jira Support
- Manage multiple Jira Cloud & Data Center instances simultaneously.
- Color-coded instance beacons (Cyan, Purple, Amber, Emerald) and per-instance JQL filters.
- Cycle through active instances with a single click on the header pill in Fan mode.

### ⌨️ Native Shortcuts & Copy-Paste Support
Standard macOS clipboard shortcuts dispatch natively throughout embedded WebViews and input fields. **Settings → Shortcuts** lists all app shortcuts.

| Shortcut | Action |
|---|---|
| `⌘V` | Paste (API tokens, OTP / 2FA verification codes, text) |
| `⌘C` | Copy selected text or credentials |
| `⌘A` | Select all |
| `⌘Z` | Undo |
| `⌥⌘J` | Global hotkey: open the ticket list with search focused from any app (press again to close) |
| `↑` / `↓` | Select the previous / next ticket |
| `⌘K` / `⌘F` | Focus the ticket search |
| `⌘R` | Refresh tickets now |
| `⌘B` | Open or close the board |
| `⌘L` | Open or close the **Changes** tab of the board |
| `⌘O` | Open the selected ticket in the browser |
| `⌘C` | Copy the selected ticket key (outside text fields) |
| `⌘⇧C` | Copy a Git branch name for the selected ticket (`feature/OPS-12-fix-login-timeout`) |
| `Esc` / `⌘W` | Clear the search, close the ticket view, board or settings, or collapse the Fan deck to the Rest capsule |
| `Backspace` | Erase instant search query in Fan mode |
| `Tab` / `⇧Tab` / `Enter` | Next / previous field in the Settings overlay |

### 🧰 Ticket Panel, Notifications & Updates
- **Ticket header**: The panel shows the ticket key and summary with **Copy key**, **Copy link**, **Copy branch** and **Open ↗** (browser) actions.
- **Notifications**: After each refresh, macOS notifications announce newly assigned tickets and status changes. Changes to tickets you opened in the panel during the last 15 minutes are skipped; clicking a notification opens the ticket.
- **Board**: The **Overview** button in the fan (or `⌘B`) shows the same tickets — configured JQL, instance filter and search — in three read-only columns by Jira status category: *To Do*, *In Progress*, *Done*. Click a card to open the ticket, or its **ticket key** to see that ticket's changes.
- **Changes**: The board's second tab is a changelog per instance for the tickets of its JQL filter — status changes, other field updates (assignee, priority, sprint, …), **new and edited comments** with author and excerpt, and tickets entering or leaving the filter — grouped by day, newest first. Comments that @mention you are highlighted and announced with a notification. New entries since your last visit get a dot (and a counter on the tab, a dot on the Overview button and an amber ticket count for that site on the resting capsule); Your own changes never count as new (a ticket entering your filter right after you changed it counts as yours); **Hide mine** also hides them from the list. Click an entry to open the ticket, scrolled to the comment; click its **ticket key** to show only that ticket's changes (the chip in the header or `Esc` clears the filter). Each refresh runs one extra search per instance (`updated` since the last check, with Jira's changelog) plus one comment request per changed ticket; the first check looks back 7 days. Entries are kept 30 days in `~/.jira-quick-access/changelog.json`. The changelog can be switched off per instance in **Settings → Jira instances**.
- **Ticket order**: Jira order (per instance JQL), last updated, priority or status.
- **Sync errors per instance**: If one Jira site fails, its tickets stay visible from the last refresh and its beacon turns red; the other sites keep updating.
- **Update check**: Once a day the app asks GitHub for the latest release and shows a badge in Settings when a newer version is available.

All of these live in **Settings → System** (together with *Launch at login* and the hotkey switch).

---

## 🔒 Security & Privacy

- **Local Storage Only**: Configurations and tokens are saved strictly to your local machine at `~/.jira-quick-access/config.json`; the changelog (including comment excerpts) is kept next to it in `changelog.json`.
- **Zero Telemetry**: No tracking SDKs, no analytics. Besides your Jira sites, the app only contacts the Atlassian status page (health monitoring) and the GitHub releases API (update check); both can be switched off in Settings.
- **Direct Atlassian API**: All requests travel directly between your machine and your configured Jira instances via TLS.
- **Token Masking**: API tokens are masked in the UI (`AT••••••••••••00`) to prevent accidental shoulder surfing.

---

## 🛠️ Multi-Platform Build & Run

Requires **Go 1.27+** (matching `go.mod`); `go.mod` pins toolchain **go1.27.3** (security fixes), which the go command downloads automatically when your local Go is older. Zero external C libraries required on Windows and Linux; uses native Cocoa/WebKit on macOS.

### Quick Start:
```bash
# Run locally in development
go run .

# Run test suite
go test -v ./...
```

### Build & Installation:
The bundled `build.sh` script automates cross-compilation, icon packaging, and disk image installer creation:

```bash
# 🚀 1-Click Install to /Applications (macOS)
./build.sh install

# Build macOS Universal 2 .app bundle & .dmg installer
./build.sh osx

# Build all platforms (macOS DMG + App, Windows .exe + .zip, Linux)
./build.sh all
```

Generated artifacts are placed in `dist/`:
- `dist/osx.noindex/Jira Quick Access.app` (macOS Universal 2 App Bundle with Retina `AppIcon.icns`)
- `dist/osx/Jira Quick Access-v1.3.3-macOS-Universal.dmg` (Drag-and-Drop Disk Image Installer)
- `dist/osx/JiraQuickAccess-v1.3.3-macOS-Universal.tar.gz`
- `dist/win/jira-quick-access-v1.3.3-windows-{amd64,arm64}.zip`
- `dist/lin/jira-quick-access-v1.3.3-linux-{amd64,arm64}.tar.gz`

### 🍎 How to Install & Launch on macOS:

#### Option A: Homebrew Cask (Recommended)
Install directly via the diver80 tap:
```bash
brew install --cask diver80/tap/jira-quick-access
```

To upgrade to newer versions:
```bash
brew upgrade --cask jira-quick-access
```

> **First launch note:** If macOS blocks the app on first launch (unidentified developer), run:
> ```bash
> xattr -dr com.apple.quarantine "/Applications/Jira Quick Access.app"
> ```

#### Option B: Automated Local Build
Run `./build.sh install`. This compiles Universal 2 binaries, creates the `.app` bundle, installs it directly into `/Applications/`, and clears quarantine flags.

#### Option C: Standard macOS DMG Installer
Download `Jira.Quick.Access-v1.3.3-macOS-Universal.dmg` from [GitHub Releases](https://github.com/diver80/jira-quick-access/releases), open the `.dmg` in Finder, and drag the **Jira Quick Access** icon onto the **Applications** folder shortcut.

### 🚀 Launching & Autostart
1. **Launch**: Press `⌘ + Space`, type `Jira Quick Access`, and hit `Enter`.
2. **Launch at Login (Optional)**: Turn on **Settings → System → Launch at login** (macOS 13+). If macOS asks for approval, allow the app under **System Settings → General → Login Items**.

---

## 📁 Architecture & Layout

```
jira-quick-access/
├── main.go                     # Application entry point & window initialization
├── build.sh                    # Multi-platform build & packaging automation
├── docs/screenshots/           # UI screenshots for documentation
├── pkg/
│   ├── jira/
│   │   ├── client.go           # Multi-instance Jira REST API v3 client
│   │   ├── models.go           # Issue, InstanceConfig, Status & Theme models
│   │   ├── storage.go          # Config serialization & .env loader
│   │   ├── changelog*.go       # Changes search, comments, ADF/wiki text & changelog store
│   │   └── mock.go             # Demo mock data generator
│   ├── ui/
│   │   ├── app_view.go         # 3-State root view, mouse tracking & Dock rendering
│   │   ├── board.go            # Board overlay (status columns)
│   │   ├── changes.go          # Changes tab: changelog list, unread marks, mentions
│   │   ├── theme.go            # Glassmorphic pastel palettes & design tokens
│   │   ├── components.go       # Toast notifications & UI helpers
│   │   └── settings_widget.go  # Multi-instance credentials overlay
│   └── window/
│       ├── manager_darwin.go   # macOS Cocoa edge docking, WKWebView & Edit Menu
│       ├── manager_windows.go  # Windows edge rail manager
│       └── manager_fallback.go # Linux edge rail manager
```

---

## 📄 License

MIT License — see [LICENSE](LICENSE) for details.
