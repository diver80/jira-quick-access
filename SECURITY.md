# Security policy

## Reporting a vulnerability

Please do **not** open a public issue for a security problem.

Report it privately through GitHub instead: on the repository's **Security** tab choose
**Report a vulnerability** ([direct link](https://github.com/diver80/jira-quick-access/security/advisories/new)).
This opens a private security advisory that only you and the maintainer can see.

Please include what is affected (version, macOS/Windows/Linux, Cloud or Data Center), the steps to reproduce and what an attacker
could gain. Never send real API tokens, Jira URLs of your company or ticket contents; fake values are enough.

You will get an answer as soon as the maintainer can; this is a one-person spare-time project, so there is no fixed response time.
Once a fix is released, the advisory is published and you are credited if you want to be.

## Supported versions

Only the **latest release** ([GitHub Releases](https://github.com/diver80/jira-quick-access/releases/latest), also via
`brew upgrade --cask jira-quick-access`) receives security fixes. Older versions are not patched.

## Known gaps

These are known and tracked in public; no need to report them again:

- [#2](https://github.com/diver80/jira-quick-access/issues/2): API tokens are stored in plain text in `~/.jira-quick-access/config.json`,
  `config.json.bak` and `backups/`, protected only by the file permissions (`0600`, folder `0700`).
- [#3](https://github.com/diver80/jira-quick-access/issues/3): `http://` Jira base URLs are still accepted, so a token could travel
  unencrypted if such a URL is configured.

## Scope

In scope: the app in this repository and its release builds. Out of scope: attackers who already have access to your user account on
the machine, Jira itself, and the Atlassian status pages.
