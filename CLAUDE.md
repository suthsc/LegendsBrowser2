# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project Overview

Legends Browser 2 is a Go web application that parses Dwarf Fortress Legends XML exports and serves them as browsable HTML pages at `http://localhost:58881`. It is a single-binary app with embedded templates and static assets.

## Build & Run

All commands run from `backend/`:

```bash
# Build for current platform
go build -o legendsbrowser

# Run (loads last used file)
go run main.go -l=true

# Cross-platform builds (output to ../bin/)
make buildLinux
make buildWindows
make buildMacOs
```

No separate test suite exists. The main development loop is build → run → browser.

## Architecture

The codebase has two independent Go modules:

**`backend/`** — the main application:
- `main.go` / `cmd/root.go` — CLI entry point (cobra), flag parsing, server startup
- `model/` — XML parsing and the world data model. `model.go` is **code-generated** (see `analyze/`). `parse.go` / `process.go` handle loading. `events.go` / `functions.go` contain template helper logic.
- `server/` — HTTP server (gorilla/mux). Routes are registered in `server.go`; each world object type (entity, hf, site, etc.) gets its own `RegisterWorldResourcePage` call. `loading.go` handles async XML ingestion with progress.
- `templates/` — Go HTML templates embedded via `//go:embed`. `templates.go` supports a debug mode (`DebugTemplates = true`) that reads templates from disk without recompiling.
- `static/` — embedded CSS/JS/fonts (Leaflet for maps).
- `util/` — XML parser wrapper, CP437→UTF-8 converter.

**`analyze/`** — a separate code-generation tool that analyzes raw DF XML to produce `backend/model/model.go`. Run this when the DF XML schema changes.

## Key Patterns

- **Template hot-reload**: Set `templates.DebugTemplates = true` in `server/templates.go` to reload HTML templates from disk on every request — useful during UI development without recompiling.
- **Embedded assets**: Both templates and static files use `//go:embed`, so a production build is a single binary.
- **World loading**: XML parsing is done in two passes — `legends.xml` then optionally `legends_plus.xml` (DFHack export). Loading is async; `server/loading.go` polls progress.
- **Code generation**: `backend/model/model.go` has a `// Code generated` header — do not hand-edit it. Changes to DF world object structure go through `analyze/`.

## Code Exploration

**Prefer `codebase-memory-mcp` tools over `grep`/`find` for code exploration.** The MCP graph tools return precise structural results far more efficiently than text search.

```
search_graph(name_pattern="...")       # find functions/types by name
trace_path(function_name="...", ...)   # follow call chains
get_code_snippet(qualified_name="...")  # read exact source for a symbol
search_code(pattern="...")             # text search as a fallback
```

Use `grep`/`find` only for non-code files (XML, configs, templates) or when the MCP index is not available.


<!-- BEGIN BEADS INTEGRATION v:1 profile:minimal hash:7510c1e2 -->
## Beads Issue Tracker

This project uses **bd (beads)** for issue tracking. Run `bd prime` to see full workflow context and commands.

### Quick Reference

```bash
bd ready              # Find available work
bd show <id>          # View issue details
bd update <id> --claim  # Claim work
bd close <id>         # Complete work
```

### Rules

- Use `bd` for ALL task tracking — do NOT use TodoWrite, TaskCreate, or markdown TODO lists
- Run `bd prime` for detailed command reference and session close protocol
- Use `bd remember` for persistent knowledge — do NOT use MEMORY.md files

**Architecture in one line:** issues live in a local Dolt DB; sync uses `refs/dolt/data` on your git remote; `.beads/issues.jsonl` is a passive export. See https://github.com/gastownhall/beads/blob/main/docs/SYNC_CONCEPTS.md for details and anti-patterns.

## Session Completion

**When ending a work session**, you MUST complete ALL steps below. Work is NOT complete until `git push` succeeds.

**MANDATORY WORKFLOW:**

1. **File issues for remaining work** - Create issues for anything that needs follow-up
2. **Run quality gates** (if code changed) - Tests, linters, builds
3. **Update issue status** - Close finished work, update in-progress items
4. **PUSH TO REMOTE** - This is MANDATORY:
   ```bash
   git pull --rebase
   git push
   git status  # MUST show "up to date with origin"
   ```
5. **Clean up** - Clear stashes, prune remote branches
6. **Verify** - All changes committed AND pushed
7. **Hand off** - Provide context for next session

**CRITICAL RULES:**
- Work is NOT complete until `git push` succeeds
- NEVER stop before pushing - that leaves work stranded locally
- NEVER say "ready to push when you are" - YOU must push
- If push fails, resolve and retry until it succeeds
<!-- END BEADS INTEGRATION -->
