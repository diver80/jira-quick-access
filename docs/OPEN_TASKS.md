# Open tasks

Plans, bugs and open decisions are tracked as [GitHub issues](https://github.com/diver80/jira-quick-access/issues), among them:
the fan on Windows/Linux (#1), API tokens in plain text / Keychain (#2), `http://` base URLs (#3), 429 handling (#4), transitions
resolving the instance by key (#5), a corrupt `config.json` (#6), `.env` from the working directory (#7), the Pages site (#10), the
Homebrew cask (#11) and mygo 1.0 with a `pkg/jira` shared with OmaCove (#12).

This file keeps only older notes that have no issue yet. When you start on one, open an issue for it and remove it here.

## Waiting for an Apple Developer ID

### Code signing and notarization
Sign the app with a Developer ID certificate and notarize it in `./build.sh release`.
This removes the `xattr -dr com.apple.quarantine` step from the Homebrew cask caveats
and gives the app a stable identity across updates, which the Keychain storage of API tokens
(#2) needs: with ad-hoc signed builds macOS treats every release as a different app, so each
`brew upgrade` would ask for the login password once.

## Review findings not yet fixed

- `IsMouseInside` reads the window frame off the main thread.
- The `NSWindow (AllowKeyWindow)` category overrides key handling for every window in the
  process; a subclass or a check for the HUD window would be safer.
- The window drag loop can stay active after very quick clicks.
- Multi-monitor: displays that are added or removed while running are not handled, and
  auto-hide can tuck onto the inner edge between two displays.
- `copyToClipboard` is called while the view lock is held.
- `SaveConfig` does not `fsync` before the atomic rename.
- `main.go` re-reads the config file on every status poll tick.

## Ideas

- Notifications for every new comment (today only @mentions notify; all comments are in the Changes tab).
- Changes tab: older edited comments beyond the newest 50 of a ticket are not detected.
- Configurable global hotkey (currently fixed to ⌥⌘J).
