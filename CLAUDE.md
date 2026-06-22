# Content Creator Agent

A Go CLI application that acts as an AI-powered content creation assistant. It stores profile information about companies and their social media channels in a local SQLite database, manages a local assets folder, and interactively guides content creation through a conversational CLI.

## Architecture Overview

```
content-creator-agent/
├── CLAUDE.md
├── go.mod
├── go.sum
├── main.go                  # Entry point, CLI command wiring
├── cmd/
│   ├── root.go              # Root cobra command, global flags
│   ├── init.go              # `init` subcommand — first-run setup wizard
│   ├── create.go            # `create` subcommand — interactive content creation session
│   ├── profile.go           # `profile` subcommand — view/edit company/channel profiles
│   └── assets.go            # `assets` subcommand — list/add/remove assets
├── internal/
│   ├── db/
│   │   ├── db.go            # SQLite connection, migrations, schema
│   │   └── models.go        # Struct definitions for DB rows
│   ├── agent/
│   │   ├── agent.go         # Core AI agent logic (Claude API calls + tool loop)
│   │   ├── prompts.go       # System prompts and question templates
│   │   ├── session.go       # Manages a single interactive content session
│   │   └── tools.go         # Tool definitions passed to Claude (tool_use)
│   ├── profile/
│   │   └── profile.go       # CRUD for company and channel profiles
│   ├── assets/
│   │   └── assets.go        # Asset discovery, metadata indexing
│   ├── editor/
│   │   ├── imagemagick.go   # ImageMagick wrappers (resize, crop, overlay, convert)
│   │   ├── ffmpeg.go        # FFmpeg wrappers (trim, extract frame, transcode, overlay)
│   │   └── editor.go        # Tool dispatcher: routes tool_use calls to the right backend
│   └── config/
│       └── config.go        # App config (db path, assets path, API key)
└── assets/                  # Default local assets directory
    └── output/              # Edited/generated files written here
```

## Key Concepts

**Profile** — a Company record plus one or more Channel records (Instagram, YouTube, TikTok, LinkedIn, etc.). Stored in SQLite. Loaded at the start of every `create` session to give the AI context about tone, audience, and platform requirements.

**Asset** — any file in `./assets/` (image, video, audio, text, PDF). The agent indexes them by name/type and can reference them during content generation.

**Session** — a single `create` run. The agent asks clarifying questions (topic, goal, format, tone, deadline), then generates platform-specific content drafts. Session transcript is saved to SQLite for reference.

**Tool use** — the agent runs a tool loop: after each Claude response the app checks for `tool_use` blocks, dispatches them to `internal/editor`, feeds results back as `tool_result` messages, and loops until Claude returns a plain text response. This lets the agent decide mid-session whether it needs to edit an asset before finalising content.

## Database Schema

```sql
-- Company profile
CREATE TABLE companies (
    id          INTEGER PRIMARY KEY,
    name        TEXT NOT NULL,
    description TEXT,
    industry    TEXT,
    tone        TEXT,   -- e.g. "casual", "professional", "humorous"
    audience    TEXT,
    website     TEXT,
    created_at  DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at  DATETIME DEFAULT CURRENT_TIMESTAMP
);

-- Social / distribution channels
CREATE TABLE channels (
    id          INTEGER PRIMARY KEY,
    company_id  INTEGER NOT NULL REFERENCES companies(id),
    platform    TEXT NOT NULL,  -- "instagram", "youtube", "tiktok", "linkedin", etc.
    handle      TEXT,
    url         TEXT,
    notes       TEXT,           -- platform-specific guidance (posting cadence, hashtag style, etc.)
    created_at  DATETIME DEFAULT CURRENT_TIMESTAMP
);

-- Content creation sessions
CREATE TABLE sessions (
    id          INTEGER PRIMARY KEY,
    company_id  INTEGER REFERENCES companies(id),
    topic       TEXT,
    goal        TEXT,
    transcript  TEXT,           -- JSON array of {role, content} turns
    output      TEXT,           -- Final generated content (JSON keyed by platform)
    created_at  DATETIME DEFAULT CURRENT_TIMESTAMP
);

-- Asset metadata index
CREATE TABLE assets (
    id          INTEGER PRIMARY KEY,
    filename    TEXT NOT NULL UNIQUE,
    path        TEXT NOT NULL,
    type        TEXT,           -- "image", "video", "audio", "text", "other"
    description TEXT,
    created_at  DATETIME DEFAULT CURRENT_TIMESTAMP
);
```

## Agent Tools (tool_use)

These are the functions the agent can call during a session. Defined in `internal/agent/tools.go`, executed in `internal/editor/`.

### Image tools (ImageMagick)

| Tool | Inputs | Description |
|---|---|---|
| `image_resize` | `src`, `width`, `height`, `dest` | Resize to exact dimensions or percentage |
| `image_crop` | `src`, `x`, `y`, `width`, `height`, `dest` | Crop a region |
| `image_convert` | `src`, `dest`, `format` | Convert format (jpg→png, png→webp, etc.) |
| `image_overlay_text` | `src`, `text`, `x`, `y`, `font`, `size`, `color`, `dest` | Burn text onto an image |
| `image_overlay_image` | `base`, `overlay`, `x`, `y`, `dest` | Composite one image over another (logo, watermark) |
| `image_strip_metadata` | `src`, `dest` | Remove EXIF data |

### Video tools (FFmpeg)

| Tool | Inputs | Description |
|---|---|---|
| `video_trim` | `src`, `start`, `duration`, `dest` | Cut a clip by time range |
| `video_extract_frame` | `src`, `timestamp`, `dest` | Export a single frame as an image |
| `video_transcode` | `src`, `dest`, `format`, `resolution` | Re-encode (mp4→webm, change resolution) |
| `video_overlay_text` | `src`, `text`, `start`, `duration`, `x`, `y`, `font`, `size`, `color`, `dest` | Burn subtitles / title cards |
| `video_overlay_image` | `src`, `image`, `start`, `duration`, `x`, `y`, `dest` | Overlay a logo or graphic on video |
| `video_extract_audio` | `src`, `dest` | Strip audio track to mp3/aac |

### Asset tools

| Tool | Inputs | Description |
|---|---|---|
| `assets_list` | `type` (optional filter) | Return indexed assets available in `./assets/` |
| `assets_read_text` | `filename` | Read a text/markdown asset as a string |

### Safety rules for tool execution

- All `dest` paths are resolved relative to `./assets/output/` — the editor package enforces this, preventing path traversal.
- `src` paths must resolve to a file inside `./assets/` — same enforcement.
- No shell interpolation: all arguments are passed as discrete `exec.Command` arguments, never concatenated into a shell string.
- If a tool call fails, the error is returned to Claude as the `tool_result` content so it can adapt.

## CLI Commands

```
content-creator init              # First-run: set up company profile and channels
content-creator create            # Start an interactive content creation session
content-creator profile show      # Print current company + channel profiles
content-creator profile edit      # Edit company profile fields
content-creator profile channel add/remove/list
content-creator assets list       # Show indexed assets
content-creator assets scan       # Re-scan ./assets/ folder and update index
content-creator sessions list     # Show past sessions
content-creator sessions show <id>
```

## Dependencies

- `github.com/spf13/cobra` — CLI framework
- `github.com/mattn/go-sqlite3` — SQLite driver (requires CGO)
- `github.com/anthropics/anthropic-sdk-go` — Claude API client (tool_use support)
- `github.com/charmbracelet/bubbletea` or plain `bufio.Scanner` — interactive prompts
- `github.com/joho/godotenv` — `.env` support for `ANTHROPIC_API_KEY`

### System dependencies (must be installed separately)

- `imagemagick` — `convert` / `magick` binary must be on PATH
- `ffmpeg` — `ffmpeg` binary must be on PATH
- Both are checked at startup; missing binaries disable only the affected tools with a warning.

## Environment

```
ANTHROPIC_API_KEY=sk-ant-...   # Required for AI features
CONTENT_DB_PATH=./content.db   # Optional, defaults to ./content.db
CONTENT_ASSETS_PATH=./assets   # Optional, defaults to ./assets
```

## Development Conventions

- All DB access goes through `internal/db` — no raw SQL outside that package.
- Agent/LLM calls go through `internal/agent` — no direct API calls in cmd/.
- `cmd/` packages only wire flags, call internal packages, and print output.
- Use `errors.New` / `fmt.Errorf("%w", err)` — no panics outside `main`.
- Run `go vet ./...` and `go test ./...` before committing.
- CGO is required for `go-sqlite3`; set `CGO_ENABLED=1` in the build environment.

## Getting Started

```bash
# 1. Install dependencies
go mod tidy

# 2. Set your Anthropic API key
cp .env.example .env
echo "ANTHROPIC_API_KEY=sk-ant-..." >> .env

# 3. First-run setup (creates DB, walks through profile wizard)
go run . init

# 4. Create content
go run . create
```
