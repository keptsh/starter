# kept/starter

`kept-starter` scaffolds a new project, with a CI workflow and Dockerfile, from templates built into one binary.

**Replaces: AWS CodeStar (retired Jul 25, 2024)**

Part of [kept](https://github.com/keptsh) — open source that doesn't get shut down.

## Quick start

Go (1.22+):

```sh
go build -o kept-starter .
./kept-starter list
./kept-starter new go-api orders -module github.com/acme/orders
cd orders && go test ./...
```

Docker (mount the directory you want the project written into):

```sh
docker build -t kept-starter .
docker run --rm -u "$(id -u):$(id -g)" -v "$PWD:/work" kept-starter new node-api billing
```

## Commands

| Command | Description |
|---|---|
| `kept-starter list` | List the embedded templates |
| `kept-starter new <template> <name> [-dir path] [-module path]` | Write a new project to `./<name>` (or `-dir`). Refuses to write into a non-empty directory |
| `kept-starter version` | Print the version (0.1.0) |

## Templates

| Template | What you get |
|---|---|
| `go-api` | Go standard-library JSON API with `/healthz`, httptest tests, `go.mod` (`-module`, default `example.com/<name>`), distroless non-root Dockerfile, CI running `go vet`, `go test` and `docker build` |
| `static-site` | `index.html` + `style.css`, unprivileged nginx Dockerfile on port 8080, CI that builds the image and smoke-tests it |
| `node-api` | Dependency-free Node.js (20+) JSON API with `node:test` tests, non-root Dockerfile, CI running `npm test` and `docker build` |

Every project gets `README.md`, `.gitignore`, `Dockerfile` and
`.github/workflows/ci.yml`. Names must be lowercase letters, digits, `.`, `-`
or `_`.

Templates live in [`templates/`](templates) and are embedded with `embed.FS`.
Each file ends in `.tmpl` and uses `[[.Name]]` / `[[.Module]]` placeholders
(square brackets, so GitHub Actions `${{ }}` expressions pass through
untouched). To add a template, add a directory there and a line to
`descriptions` in `main.go`.

## Configuration

No environment variables or port: `kept-starter` is a command-line tool.
Generated services read `PORT` (default `8080`).

## Licence

AGPL-3.0-or-later. See [LICENSE](LICENSE).
