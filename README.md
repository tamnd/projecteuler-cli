# euler

Browse Project Euler problems from the terminal.

`euler` is a single pure-Go binary. It reads public projecteuler data
over plain HTTPS, shapes it into clean records, and prints output that pipes
into the rest of your tools. No API key, nothing to run alongside it.

The same package is also a [resource-URI driver](#use-it-as-a-resource-uri-driver),
so a host program like [ant](https://github.com/tamnd/ant) can address
projecteuler as `projecteuler://` URIs.

## Install

```bash
go install github.com/tamnd/projecteuler-cli/cmd/euler@latest
```

Or grab a prebuilt binary from the [releases](https://github.com/tamnd/projecteuler-cli/releases), or run
the container image:

```bash
docker run --rm ghcr.io/tamnd/euler:latest --help
```

## Usage

```bash
euler page <path>                      # fetch one page as a record
euler page <path> -o json              # as JSON, ready for jq
euler page <path> --template '{{.Body}}'  # just the readable body text
euler links <path>                     # the pages it links to, one per line
euler --help                           # the whole command tree
```

Every command shares one output contract: `-o table|json|jsonl|csv|tsv|url|raw`,
`--fields` to pick columns, `--template` for a custom line, and `-n` to limit.
The default adapts to where output goes (a table on a terminal, JSONL in a
pipe), so the same command reads well by hand and parses cleanly downstream.

This is a fresh scaffold. It ships one example resource type, `page`, wired end
to end. Model the real projecteuler records in `projecteuler/` and declare their
operations in `projecteuler/domain.go`; each one becomes a command, an HTTP
route, and an MCP tool at once.

## Serve it

The same operations are available over HTTP and as an MCP tool set for agents,
with no extra code:

```bash
euler serve --addr :7777    # GET /v1/page/<path>  returns NDJSON
euler mcp                   # speak MCP over stdio
```

## Use it as a resource-URI driver

`euler` registers a `projecteuler` domain the way a program registers a
database driver with `database/sql`. A host enables it with one blank import:

```go
import _ "github.com/tamnd/projecteuler-cli/projecteuler"
```

Then [ant](https://github.com/tamnd/ant) (or any program that links the package)
dereferences `projecteuler://` URIs without knowing anything about projecteuler:

```bash
ant get projecteuler://page/<path>   # fetch the record
ant cat projecteuler://page/<path>   # just the body text
ant ls  projecteuler://page/<path>   # the pages it links to, each addressable
ant url projecteuler://page/<path>   # the live https URL
```

## Development

```
cmd/euler/   thin main: hands cli.NewApp to kit.Run
cli/                 assembles the kit App from the projecteuler domain
projecteuler/                the library: HTTP client, data models, and domain.go (the driver)
docs/                tago documentation site
```

```bash
make build      # ./bin/euler
make test       # go test ./...
make vet        # go vet ./...
```

## Releasing

Push a version tag and GitHub Actions runs GoReleaser, which builds the
archives, Linux packages, the multi-arch GHCR image, checksums, SBOMs, and a
cosign signature:

```bash
git tag v0.1.0
git push --tags
```

The Homebrew and Scoop steps self-disable until their tokens exist, so the first
release works with no extra secrets.

## License

Apache-2.0. See [LICENSE](LICENSE).
