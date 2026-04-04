# md2g

A CLI tool that syncs local Markdown files to Google Drive as native Google Docs, so they are fully readable and searchable from the Drive web UI.

## How it works

1. Scans a local directory for `.md` files
2. Converts each file from Markdown → HTML using [goldmark](https://github.com/yuin/goldmark) (GFM-compatible)
3. Uploads to Google Drive as `application/vnd.google-apps.document` — Drive's importer handles the HTML→Docs conversion
4. On subsequent runs, existing files are updated in-place (same Drive file ID, share links preserved)

State is tracked in `~/.config/md2g/<profile>/sync-state.json` so the tool never creates duplicates.

---

## Prerequisites

- Go 1.21+
- A Google Cloud project with the **Google Drive API** enabled
- An OAuth 2.0 **Desktop App** client ID and secret

---

## Google Cloud Setup

1. Go to [console.cloud.google.com](https://console.cloud.google.com) and create or select a project.
2. Navigate to **APIs & Services → Library** and enable the **Google Drive API**.
3. Navigate to **APIs & Services → Credentials** and click **Create Credentials → OAuth client ID**.
4. Choose **Desktop app** as the application type. Name it anything (e.g. `md2g`).
5. Download or note the **Client ID** and **Client Secret**.
6. Under **APIs & Services → OAuth consent screen**, add your Google account as a test user (required while the app is in "Testing" status).

---

## Build

```bash
git clone <repo>
cd md2g
go build -o md2g .
```

To bake credentials directly into the binary (no env vars needed at runtime):

```bash
go build -ldflags "-X main.clientID=YOUR_CLIENT_ID -X main.clientSecret=YOUR_CLIENT_SECRET" -o md2g .
```

---

## Usage

### Set credentials via environment variables

```bash
export MD2G_CLIENT_ID=YOUR_CLIENT_ID
export MD2G_CLIENT_SECRET=YOUR_CLIENT_SECRET
```

### First run — authenticate

The first time you run a sync, md2g will open your browser to the Google OAuth consent screen. After you authorize, the token is cached at `~/.config/md2g/default/token.json` and reused automatically on future runs (including silent refresh when it expires).

### Sync a directory

```bash
./md2g sync ./notes --folder "My Notes"
```

All `.md` files in `./notes` will be uploaded to a folder named **My Notes** in your Google Drive.

### Flags

| Flag | Default | Description |
|---|---|---|
| `--folder` | *(required)* | Name of the target folder in Google Drive |
| `--profile` | `default` | Named credential profile (for multiple accounts) |
| `--dry-run` | `false` | Print what would be synced without uploading |
| `--verbose` | `false` | Show Drive file IDs and per-file status |

### Examples

```bash
# Preview what would be synced
./md2g sync ./notes --folder "My Notes" --dry-run

# Sync with verbose output
./md2g sync ./notes --folder "My Notes" --verbose

# Use a named profile for a second Google account
./md2g sync ./work-docs --folder "Work Notes" --profile work
```

---

## Multiple accounts

Use `--profile` to manage separate credentials for different Google accounts. Each profile stores its token and sync state independently:

```
~/.config/md2g/
├── default/
│   ├── token.json
│   └── sync-state.json
└── work/
    ├── token.json
    └── sync-state.json
```

---

## File state

`sync-state.json` maps each local filename to its Drive file ID:

```json
{
  "notes.md": { "drive_file_id": "1BxiMVs0XRA5nFMdKvBdBZjgmUUqptlbs74OgVE2upms" },
  "ideas.md": { "drive_file_id": "1EAz8sVBnlrRIyA7OLcEKsMPIBK_aH2ggG91VZiMxYk4" }
}
```

This file is safe to inspect and commit alongside your notes if you want to share the mapping across machines.

---

## Markdown support

Conversion uses goldmark with GitHub Flavored Markdown extensions:

| Feature | Rendered in Google Docs |
|---|---|
| Headings | Yes |
| Bold / italic | Yes |
| Lists (ordered, unordered) | Yes |
| Links | Yes |
| Tables | Yes (via GFM extension) |
| Strikethrough | Yes (via GFM extension) |
| Task lists | Partial |
| Code blocks | Yes (monospace, no syntax highlighting) |
| Footnotes | Partial |
| Math / LaTeX | No |
