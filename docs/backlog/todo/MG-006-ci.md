# CI

**Code:** MG-006
**Status:** Todo

## Story

As the maintainer, I want every push checked, including by llama-swap itself, so that a change
that breaks the generated configuration is caught before it reaches the Strix Halo.

## Scope

- GitHub Actions on push and pull request, `ubuntu-latest`, Go from `go.mod`: `go vet ./...`,
  `test -z "$(gofmt -l .)"`, `go test ./...`.
- A second job downloads llama-swap's release for linux-amd64 at a pinned version, checks it
  against the release's checksums file, generates the example's configuration with the fixture
  store, and runs `llama-swap -config … -validate`. That's the check the Mac session couldn't
  run.

## Acceptance

- A push runs both jobs, and a deliberately wrong key in `swapconfig` fails the second.
