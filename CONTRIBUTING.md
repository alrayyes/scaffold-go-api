# Contributing

This file is for whoever changes this template. The
[README](README.md) is for whoever stamps a project out of it.

## Getting set up

- **Go 1.25 or newer.**
- **[bun](https://bun.sh)** for the tooling that isn't Go — commitlint,
  Biome, markdownlint, [Redocly](https://redocly.com/docs/cli), and the
  [lefthook](https://lefthook.dev) that runs the git hooks. There's a
  `package.json`, but nothing here is JavaScript; it exists only so those
  tools resolve and stay pinned.
- **[golangci-lint](https://golangci-lint.run) v2.12.2**, which the
  pre-commit hook runs from your `PATH` while CI runs it pinned. Install
  that version rather than whichever is current: when the two disagree, the
  hook passes and the pipeline fails, and the reason isn't obvious from the
  failure.
- **[gitleaks](https://github.com/gitleaks/gitleaks)** needs nothing installed:
  the pre-commit and pre-push hooks scan for secrets with its pinned image, the
  one CI runs, under docker. A hit is a leaked credential: rotate it first.
- **[Vale](https://vale.sh)** needs nothing installed: `scripts/vale.sh` runs
  it under docker from a
  [container image](https://github.com/alrayyes/vale) that carries both style
  packages. `docker/vale/Dockerfile` is the one place the image is pinned, and
  Dependabot bumps it there.
- **Go patch releases** arrive as a pull request from
  `.github/workflows/go-version.yml`, which runs `scripts/bump-go.sh` daily. It
  needs the `RELEASE_TOKEN` secret, so CI runs on that pull request. A new minor
  is moved by hand.

  `ltex-cli-plus` needs nothing installed: the hook runs its pinned image with
  docker.

One command installs the linters and the git hooks:

```sh
bun install
```

An uninstalled hook silently does nothing, which is worse than not having
one, so the `prepare` script runs `lefthook install` for you. You find out
at the pipeline otherwise, not at the commit.

## Everyday commands

Every one of these is what a hook or CI runs — see `lefthook.yml` and
`.github/workflows/*.yml` for exactly which.

```sh
go build ./...
go vet ./...
go test ./...
go test -coverprofile=coverage.out -coverpkg=./... ./... && go tool cover -func=coverage.out
golangci-lint run
golangci-lint fmt          # the fixer; `run` stays the check
./scripts/deadcode.sh      # functions no main reaches, report only

bun run format:check       # biome format, add --write to fix
bun run lint:md
bun run lint:api           # redocly lint, bare — no path argument
bun run lint:prose         # vale
bun run lint:mechanics     # ltex-cli-plus: grammar and spelling, every document
```

CI's `test` job runs the tests twice: once with `-race`, once for coverage.
They're apart on purpose. Atomic coverage counters look like synchronisation to
the [race detector](https://go.dev/doc/articles/race_detector), so one run doing
both misses real races.

The pre-push hook runs these over the whole tree, except grammar and spelling:
that checks only the Markdown in your push, and all of it when `.ltex.json` or
`scripts/lint-mechanics.sh` changed, so a push with no prose never starts the
JVM. CI checks every document.

## How it fits together

`internal/api` holds the handler, `internal/server` listens and serves,
`internal/cli` holds the cobra commands and `internal/config` the settings, read
with viper. `cmd/scaffold-go-api/main.go` is the composition root that wires
them up — per `go.md`'s "a server keeps everything in `internal/` and its
commands in `cmd/`", since there's nothing here worth exporting. No finer `internal/domain`/
`internal/adapter` split on top of that: that shape earns its keep the day a
second resource needs it, not on day one of a template nobody's used yet.

## The `katex` override

`package.json` overrides `katex` to 0.18.2. `markdownlint-cli2` brings it in
through `micromark-extension-math`, which asks for `^0.16.0`, and every 0.16
release has the advisory
[GHSA-238p-pmpm-9mq7](https://github.com/advisories/GHSA-238p-pmpm-9mq7). Drop
the override once that package accepts a fixed `katex`.

## Dead code

The `unused` linter skips exported names, so an exported function that only a
test calls passes it.
[`deadcode`](https://pkg.go.dev/golang.org/x/tools/cmd/deadcode) covers that.
`scripts/deadcode.sh` lists the functions no `main` can reach, leaving out
those in `.deadcode-allow`. It runs in CI only and never fails on a finding.
It does fail when the run breaks. To run it in the pinned Go image, use
`scripts/go-docker.sh scripts/deadcode.sh`.

`.deadcode-allow` holds one `<package> <function>` per line, sorted with
`LC_ALL=C sort`. It's empty today. A project with older findings lists them
there.

## The contract

`api/openapi.yaml` describes the API and is handwritten, not generated
from the handlers — see the header comment for why. `redocly lint` checks
the document is valid OpenAPI; nothing yet checks the handler still
matches it, the way `form-handler`'s `openapi_test.go` does for a real
service. Add that test the day this scaffold's example resource stops
being an example.

## Commit messages

[Conventional Commits](https://www.conventionalcommits.org/):
`type(scope): description`, types `feat`/`fix`/`docs`/`style`/`refactor`/
`perf`/`test`/`build`/`ci`/`chore`/`revert`. Subject under 50 characters,
lowercase, no trailing full stop. commitlint enforces the shape at
commit-msg and again in CI; the length and case rules are tighter than
what it checks, so hold to them anyway.

## Branching, review, and release

Every change goes through a pull request — nothing is pushed straight to
`main`, including the bootstrapping that built this repo. GitHub's branch
protection needs a paid plan this account doesn't have, so nothing enforces
that mechanically here; it's discipline, not a gate.

The pull request **title** has to be a valid Conventional Commit too —
`pr-title.yml` checks it. commitlint only ever reads commit objects, and a
squash merge defaults its commit message to the pull request title, so this
is the only check standing between a badly titled pull request and a bad
message on `main`.

Once a pull request's checks are green, squash-merge it and delete the
branch. [release-please](https://github.com/googleapis/release-please)
reads the Conventional Commits on `main` and keeps a release pull request
open with the next version and changelog entry; merging that one tags the
release, and [goreleaser](https://goreleaser.com) builds the binaries onto
it. Nobody picks a version by hand.
