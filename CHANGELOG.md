# Changelog

All notable changes to Jira Quick Access are listed here. The format follows
[Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and the project uses
[Semantic Versioning](https://semver.org/).

The entries up to 1.3.3 were reconstructed from the git tags and commit messages. Versions
1.0.1 to 1.0.5 were never tagged; their changes are part of 1.0.6.

## [Unreleased]

### Added
- Project website at https://diver80.github.io/jira-quick-access/ (English and German), served by GitHub Pages from `docs/`.
- MIT `LICENSE` (copyright Frank Hess).
- `CHANGELOG.md` and `SECURITY.md`.
- CI on GitHub Actions (`.github/workflows/check.yml`): required checks `linux` and `macos` run vet, `go test -race` and the builds on
  every pull request.
- OpenFactory setup: `AGENTS.md` and `factory/` describe how the project is built, checked and reviewed.

### Changed
- The bundle ID is now `de.diver80.jira-quick-access` (`com.avono.jira-quick-access` was the previous bundle ID). macOS treats
  the app as a new app, so *Launch at login* and the notification permission may have to be turned on again.
- README rewritten against the code: the four settings tabs, code layout, platform notes, a Security & privacy section, a Development
  section, and a note that the screenshots are being redone in demo mode.
- Open tasks moved to GitHub issues; `docs/OPEN_TASKS.md` now points there.
- Example configuration and test data use fictitious hosts and names.

### Fixed
- The Homebrew cask's `zap` now removes `~/.jira-quick-access` and the preferences of the old and the new bundle ID (takes effect with
  the next release of the cask).

### Removed
- `instructions.md`, an early design draft that described features the app does not have.
- Screenshots that showed real Jira data; new ones will be made in demo mode. The README and the site describe those states in
  text and drawings until then.

## [1.3.3] - 2026-10-22

### Fixed
- Changes tab: your own changes never count as unread.

## [1.3.2] - 2026-10-22

### Added
- Overview (board) icon above the settings icon on the resting capsule, with a clearer divider.

## [1.3.1] - 2026-10-22

### Added
- Amber ticket count on the resting capsule for sites with unseen changes.
- Windows/Linux: tickets open in the browser instead of the embedded view.

### Fixed
- Close, gear and chevron icons are drawn again.

## [1.3.0] - 2026-10-22

### Added
- Changes: a per-instance changelog with new and edited comments as a second tab of the board, with unread marks and @mention
  notifications; can be switched off per instance.
- Filter the Changes tab by ticket key; the ticket key on a board card opens its changes.

### Changed
- The board button is now called **Overview**.
- Go toolchain pinned to 1.27.3; goffi and naga patch releases.

## [1.2.0] - 2026-10-18

### Added
- Read-only board with *To Do*, *In Progress* and *Done* columns.
- **Shortcuts** tab in the settings with an overview of all key bindings.

## [1.1.0] - 2026-10-18

### Added
- Global hotkey ⌥⌘J, ticket header with copy actions, macOS notifications for new tickets and status changes, ticket order and a daily
  update check (notice only).

## [1.0.8] - 2026-10-16

### Fixed
- The ticket panel's buttons stay visible after re-docking.

## [1.0.7] - 2026-10-16

### Added
- Open-in-browser button in the ticket panel.
- Homebrew cask distribution and release automation.

### Changed
- Neutral defaults; legacy single-instance configs are migrated.
- gogpu updated to v0.53.2, golang.org/x modules updated.
- Line endings normalized to LF.

### Fixed
- Jira Cloud uses `search/jql` first and paginates; no blind fallbacks between API versions.
- A `.env` can no longer redirect a stored token to another host.
- Background state changes are applied on the UI thread; results of superseded refreshes are dropped.
- The selected ticket is tracked by instance and key; the ticket panel stays on the ticket's site.
- Tracking areas no longer stack up; `OpenURL` is hardened.

### Removed
- Unused legacy widgets and old background documents.

## [1.0.6] - 2026-09-19

### Added
- Atlassian Cloud status monitor: Statuspage client, status panel (780×580) with Jira Software, Jira Service Management, Confluence,
  Bitbucket, Atlassian Migrations, Atlassian Analytics, Rovo and Rovo Dev, a global status badge and adjustable polling intervals.
- Version numbers in build file names, `-v`/`--version` flag and a version badge in the settings.

### Changed
- Settings split into separate sections with a symmetric layout.

### Fixed
- Zoom bug when overlays opened from the Rest or Fan state.
- Empty side shelf ticket list after viewing the global status.
- Bottom tickets in the fan were not clickable; the work item close button is reliably visible.

## [1.0.0] - 2026-09-17

First release.

### Added
- Edge rail with three states: a frosted resting capsule with instance beacons, ticket counts and proportional status gauges; a fan of
  ticket tabs with search and Dock-style hover magnification; an embedded WebKit ticket view without Jira's navigation header.
- Several Jira Cloud and Data Center instances with their own credentials, JQL and accent colors.
- Docking to the left or right edge, multi-monitor support, auto-hide and always on top.
- Native tooltips with the ticket summary, three-line tabs.
- macOS app icon, DMG packaging, Edit menu with ⌘V paste in WebKit, demo data on first run.
- Atomic config writes with automatic backups and recovery.

[Unreleased]: https://github.com/diver80/jira-quick-access/compare/v1.3.3...HEAD
[1.3.3]: https://github.com/diver80/jira-quick-access/compare/v1.3.2...v1.3.3
[1.3.2]: https://github.com/diver80/jira-quick-access/compare/v1.3.1...v1.3.2
[1.3.1]: https://github.com/diver80/jira-quick-access/compare/v1.3.0...v1.3.1
[1.3.0]: https://github.com/diver80/jira-quick-access/compare/v1.2.0...v1.3.0
[1.2.0]: https://github.com/diver80/jira-quick-access/compare/v1.1.0...v1.2.0
[1.1.0]: https://github.com/diver80/jira-quick-access/compare/v1.0.8...v1.1.0
[1.0.8]: https://github.com/diver80/jira-quick-access/compare/v1.0.7...v1.0.8
[1.0.7]: https://github.com/diver80/jira-quick-access/compare/v1.0.6...v1.0.7
[1.0.6]: https://github.com/diver80/jira-quick-access/compare/v1.0.0...v1.0.6
[1.0.0]: https://github.com/diver80/jira-quick-access/releases/tag/v1.0.0
