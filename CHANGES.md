# Changes from upstream

This is a fork of mattermost/mattermost-plugin-calls v1.12.7, licensed under AGPL-3.0 (see LICENSE.txt, NOTICE.txt).

- The licence checker (`server/enterprise/license.go`) is replaced: group calls and host controls are always allowed; recordings, transcriptions and rtcd are not allowed. No licence or env-var lookups.
- `server/enterprise/LICENSE` (Source Available terms) is removed and is not distributed.
- The plugin id is kept as `com.mattermost.calls`.
- Upstream `.github/workflows/*` are moved to `.github/workflows-upstream-disabled/` so no upstream CI runs; Sticky Pigeon adds its own workflow later.
