# trmnl-text-api

A tiny Go HTTP service that returns a random text snippet from a folder of `.txt` files. Built to feed text to a [TRMNL](https://usetrmnl.com) e-ink display, but it's just a JSON endpoint — anything can hit it.

## How it works

Bring your own corpus. The repo intentionally ships without any text files — `texts/` is gitignored. Create your own directory laid out like this:

```
texts/
├── Meditations/
│   ├── 10.1.txt
│   ├── 10.2.txt
│   └── ...
└── Tao Te Ching/
    ├── 1.txt
    └── ...
```

Each top-level subdirectory becomes an endpoint. Folder names are slugified (lowercased, non-ASCII stripped, non-alphanumerics collapsed to `-`), so `Tao Te Ching` is served at `/tao-te-ching`.

Only `.txt` files directly inside a source folder are picked up — no recursion, no other extensions.

## Running it

Requires Go 1.26+.

```sh
go run main.go                          # serves ./texts on :8080
go run main.go -dir /path/to/texts -port 9000
```

Drop new `.txt` files into a folder while the server is running and they'll show up on the next request — there's no caching or restart needed.

## API

### `GET /`

Lists every folder that currently has at least one `.txt` file.

```json
{
  "endpoints": ["meditations", "tao-te-ching"]
}
```

### `GET /<slug>`

Returns one randomly chosen snippet from the matching folder.

```json
{
  "source": "Meditations",
  "file": "10.1",
  "text": "Soul of mine, will you ever be good, simple, individual, bare..."
}
```

`source` is the original folder name, `file` is the snippet's filename without `.txt`, and `text` is the file contents trimmed of leading/trailing whitespace.

Returns `404` for unknown slugs or folders with no `.txt` files.

## Docker

```sh
docker build --platform linux/amd64 . -t mrosenbjerg/trmnls
docker push mrosenbjerg/trmnls
```

(Or just run `./publish.sh`.)

The Dockerfile bakes whatever is in `./texts` at build time into the image at `/texts` and runs `/app -dir /texts`. Since `texts/` is gitignored, each operator builds an image with their own corpus — the public repo intentionally has no texts to ship.

## License

MIT — see [LICENSE](LICENSE).
