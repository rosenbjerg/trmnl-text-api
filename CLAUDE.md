# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Commands

Run locally:
```
go run main.go                       # serves ./texts on :8080
go run main.go -dir ./texts -port 8080
```

Build:
```
go build -o app main.go
```

Build & publish the Docker image (linux/amd64, tagged `mrosenbjerg/trmnls`):
```
./publish.sh
```

There is no test suite, lint config, or CI in this repo.

## Architecture

Single-file Go HTTP service (`main.go`) that serves a random `.txt` file from a directory tree as JSON. Intended to feed text snippets to a TRMNL e-ink display.

- **Texts directory layout** — top-level subdirectories of `-dir` (default `./texts`) are "sources"; each `.txt` file inside is one snippet (e.g. `texts/Meditations/10.1.txt`). Folder names are human-readable; only `.txt` files at depth 1 are picked up (no recursion, no other extensions).
- **Slug routing** — folder names are slugified at request time (`slugify`: NFKD normalize → strip non-ASCII → lowercase → non-`[a-z0-9]` → `-` → collapse). `GET /<slug>` returns a random snippet from the matching folder as `{source, file, text}`. `GET /` returns `{endpoints: [...slugs]}` listing every folder that currently has at least one `.txt`.
- **No state, no caching** — every request re-reads the directory and the chosen file from disk, so dropping new `.txt` files into a folder makes them immediately available without a restart. Selection uses `math/rand` without seeding.
- **Texts are not in the repo** — `texts/` is gitignored on purpose; the public repo deliberately ships no corpus. Each operator supplies their own folder. Don't add example `.txt` files to the repo or assume any exist when reasoning about behavior.
- **Docker packaging** — the Dockerfile `COPY texts /texts`'s the builder's local corpus into the image at build time, and the entrypoint is `/app -dir /texts`. The published image is therefore operator-specific by design.
