---
name: Where it runs
does: is what people use, so a mistake here reaches them
kind: service
asks: yes
---
# Where it runs

Jira Quick Access runs on its users' Macs (Homebrew cask `diver80/tap/jira-quick-access`, DMG from the GitHub releases of
`diver80/jira-quick-access`); Windows and Linux binaries are experimental. The app only checks GitHub for a newer release and shows a
notice; it never updates itself.

Only the maintainer puts a change there: he sets the version, builds and runs `./build.sh release` on his Mac (tag, release, cask). Agents
never tag, release, publish, run `build.sh release` or touch `diver80/homebrew-tap`. Going back means the maintainer releasing the version
before as a new version; there is no command for agents.
