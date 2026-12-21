# CI

**Code:** MG-006
**Status:** Done, 2026-12-21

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

## Results (2026-12-21)

- `.github/workflows/ci.yml`: a `go` job (vet, gofmt, tests) and a `llama-swap` job, which
  downloads release `LLAMA_SWAP_VERSION` (284), checks it against the release's checksums
  file, and runs two tests that skip without it, failing if either skips: llama-swap
  `-validate` on the example's generated configuration, and every key against llama-swap's
  `docs/config-schema.json` at the same tag. Actions are pinned to release commits.
- `-validate` alone doesn't catch a wrong key: llama-swap ignores model keys it doesn't know,
  and its schema doesn't forbid them. `evict_cost` written as `evictCost` passed it. The
  schema test, a standard-library walk of the configuration through the schema's properties,
  `$ref`s and branches, named that key and a wrong `capabilities` key (run locally).
- The first push ([run 50759543055](https://github.com/rullopat/multi-gufo/actions/runs/50759543055))
  passed both jobs: the checksum matched, v284 ran, both tests passed.
