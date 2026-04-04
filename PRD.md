# PRD: md2g — Markdown to Google Drive CLI

## Overview

`md2g` is a CLI binary that syncs local Markdown files to a Google Drive folder, keeping them readable natively in the Drive UI.

---

## Goals

- Upload all `.md` files from a local directory to a specified Google Drive folder
- Convert Markdown to Google Docs format so files are viewable and editable in the Drive web UI (not just raw text downloads)
- Cache OAuth credentials so re-authentication is not required on every run
- Detect already-uploaded files and update them in-place rather than creating duplicates
- Be a single self-contained binary with no required runtime dependencies

---

## Non-Goals

- Two-way sync (Drive → local)
- Syncing non-Markdown file types
- Watching for file changes in real-time (no daemon mode in v1)
- Preserving full Markdown fidelity in Google Docs (best-effort conversion is acceptable)

---

## User Stories

1. **First run:** User runs `md2g sync ./notes --folder "My Notes"`, is prompted to authenticate via browser OAuth flow, and all `.md` files are uploaded as Google Docs into the target folder.
2. **Subsequent runs:** User runs the same command again; files that already exist are updated in-place, new files are created, deleted local files are left untouched (no auto-deletion in v1).
3. **Token expiry:** Access token expires silently; tool auto-refreshes using the cached refresh token without user interaction.
4. **Different accounts:** User can specify a named profile (`--profile work`) to manage credentials for multiple Google accounts.

---

## CLI Interface

```
md2g sync <source-dir> --folder <drive-folder-name> [flags]

Flags:
  --folder      Name (or Drive ID) of the target folder in Google Drive  [required]
  --profile     Named credential profile to use                          [default: "default"]
  --dry-run     Print what would be uploaded/updated without doing it
  --verbose     Show per-file status
  --help
```

Future subcommands (v2+): `md2g auth login`, `md2g auth logout`, `md2g auth status`

---

## Authentication

- **Method:** OAuth 2.0 with a desktop app client ID (user supplies their own Google Cloud project credentials)
- **Scopes required:** `https://www.googleapis.com/auth/drive.file` (access only to files created by the app — principle of least privilege)
- **Token cache:** Stored in `~/.config/md2g/<profile>/token.json`; refreshed automatically when expired
- **First-time flow:** Starts a local HTTP server on a random free port, opens the browser to the Google consent screen; Google redirects to `localhost:<port>/callback` with the auth code, which is exchanged for access + refresh tokens and cached
- **Credentials:** Supplied via `MD2G_CLIENT_ID` / `MD2G_CLIENT_SECRET` environment variables, or baked into the binary at build time with `-ldflags "-X main.clientID=... -X main.clientSecret=..."`

---

## File Sync Logic

1. Scan `<source-dir>` for all `.md` files (non-recursive in v1)
2. Load `sync-state.json` for the active profile
3. For each local `.md` file:
   - If the filename is **not** in sync-state → **create** as a new Google Doc; record the returned Drive file ID
   - If the filename **is** in sync-state → **update** the existing Google Doc in-place using its stored Drive file ID (no Drive search needed)
4. Matching strategy: by filename (e.g., `notes.md` → Drive doc titled `notes`)
5. No deletions in v1 (files removed locally are left in Drive)
6. Sync state is persisted after all files are processed

---

## Markdown → Google Docs Conversion

The key to Drive readability is uploading with the correct MIME type so Drive renders the content rather than offering a download.

**Approach:** Convert `.md` → HTML locally, then import into Drive as `application/vnd.google-apps.document` via the `multipart/form-data` upload API. Drive's importer handles HTML→Docs conversion natively.

Trade-offs:
- Headings, bold, italic, lists, links, and code blocks will render reasonably well
- Complex Markdown (tables, footnotes, math) will have degraded fidelity — acceptable for v1
- Alternative (upload raw `.md` as `text/plain`) would make files readable as plain text but not formatted — rejected

---

## File Storage & Metadata

- Each synced file's Drive file ID is stored in `~/.config/md2g/<profile>/sync-state.json`, keyed by filename (e.g., `"notes.md": { "drive_file_id": "1abc..." }`)
- On first upload the file ID is written; on subsequent runs it is used directly — no Drive API listing or searching required
- State is stored per profile, so multiple accounts remain fully isolated

---

## Error Handling

| Scenario | Behavior |
|---|---|
| Network failure mid-upload | Print error, continue with remaining files, exit non-zero |
| Target Drive folder not found | Fatal error with clear message |
| File permission error (local) | Skip file, warn, continue |
| Token refresh failure | Prompt user to re-authenticate (`md2g auth login`) |
| Quota exceeded | Fatal error with Google's message |

---

## Success Metrics (v1)

- Uploads and converts a folder of 50 `.md` files in under 30 seconds
- Re-running on an unchanged folder produces zero Drive mutations
- No re-authentication required within a 7-day window (standard Google refresh token lifetime)

---

## Tech Stack

**Language:** Go

Chosen for: single static binary output (`go build`), official Google API client, automatic OAuth2 token refresh, cross-platform compilation, fast CLI startup.

### Key Dependencies

| Package | Purpose |
|---|---|
| `google.golang.org/api/drive/v3` | Official Google Drive API client |
| `golang.org/x/oauth2/google` | OAuth2 flow + automatic token refresh |
| `github.com/yuin/goldmark` | Markdown → HTML conversion (CommonMark + GFM) |

CLI flag parsing uses the Go standard library (`flag` package) — no external dependency needed.

### Project Structure

```
md2g/
├── main.go                  # Entrypoint, cobra root command
├── cmd/
│   └── sync.go              # `sync` subcommand
├── internal/
│   ├── auth/
│   │   └── auth.go          # OAuth2 flow, token cache read/write
│   ├── drive/
│   │   └── client.go        # Drive API wrapper (upload, update, folder lookup)
│   ├── markdown/
│   │   └── convert.go       # .md → HTML via goldmark
│   └── state/
│       └── state.go         # sync-state.json read/write (filename → Drive file ID)
└── go.mod
```

### Authentication Flow (implementation detail)

1. On first run, `auth.go` checks for `~/.config/md2g/<profile>/token.json`
2. If absent or invalid, start a local HTTP server on a random port, open the browser to the Google OAuth consent URL
3. Google redirects to `localhost:<port>/callback` with the auth code; exchange for access + refresh tokens
4. Persist the token JSON to disk; `golang.org/x/oauth2` reuses and auto-refreshes it on subsequent runs

### Upload Flow (implementation detail)

1. `goldmark` renders `.md` → HTML string (with `unsafe` option enabled to preserve any raw HTML in source)
2. Drive API `Files.Create` or `Files.Update` called with:
   - `Content-Type: text/html` as the upload body MIME type
   - `mimeType: application/vnd.google-apps.document` in file metadata — triggers Drive's HTML→Docs import
3. On create, the returned file ID is written to `sync-state.json`
4. On update, the existing file ID from `sync-state.json` is used directly (no search needed)

---

## Open Questions / Future Work

1. **Bundled OAuth credentials:** ✅ Resolved — user supplies their own client ID/secret via env vars or build-time ldflags. Keeps the binary independent of any single Google Cloud project.
2. **Recursive directory support:** Not in v1. v1.5 candidate — mirror local subfolder hierarchy as Drive subfolders.
3. **Deletion policy:** Not in v1. A `--prune` flag could delete Drive files whose local counterpart was removed.
4. **Binary distribution:** Not yet decided — GitHub Releases (single binary download) is the simplest path; `brew` tap is a v2 option.
5. **`auth` subcommands:** `md2g auth login / logout / status` are v2 — currently login happens implicitly on first `sync`.
