# ADR-0001: Build on llama-swap, fork neither Gufo nor llama-swap

Status: accepted, 2026-12-18

## Context

Gufo serves one model per process. We want many Gufo models behind one
address, loaded on demand and unloaded to make room, plus an easy way to
download them all. Three ways were weighed: fork Gufo and add a router, write a
router from scratch, or put Gufo behind llama-swap.

## Findings

- Gufo's docs say "One process serves one model. To offer several models
  under one URL, put them behind llama-swap." Its maintainers closed in-process
  multi-model residency ([#208](https://github.com/gufo-org/gufo/issues/208))
  and a router ([#926](https://github.com/gufo-org/gufo/issues/926)) as not
  planned: "such use-case is on a different layer of abstraction than Gufo".
- Gufo changed fast: 567 commits and 9 releases from 18 November to
  17 December 2026, busiest in `src/serving/text` and `src/cli/serve`, where a
  router would go. A Windows fork that added a router was 656 commits ahead and
  645 behind.
- Gufo supports external routing: `/ready`, load progress llama-swap reads,
  repeatable `--served-model-name`, llama-server metrics, `--max-pending 0`,
  `X-Gufo-Job-ID` and `Prefer: wait` for media jobs, and a disk cache that
  survives restarts.
- llama-swap already knows Gufo (capability prober, usage extractor,
  `/v1/systemone`) and has a capacity router built for unified memory
  ([#1004](https://github.com/mostlygeek/llama-swap/issues/1004)). It took 47
  outside pull requests in the 60 days to 17 December 2026.
- At most 4 HIP processes fit on one GPU before its hardware queues are
  oversubscribed; Gufo budgets them across processes. llama.cpp's own router
  also runs one child process per model.

## Decision

multi-gufo generates llama-swap's configuration and installs models with
`gufo model install`. Routing gaps (video and media routes, job-aware
eviction) go to llama-swap as pull requests; until they land, clients use
`/upstream/` and `Prefer: wait`.

## Consequences

- New Gufo releases are an image tag in the stack; nothing to rebase.
- Memory budgets are declared, not measured, until multi-gufo can measure them.
- Loaded models can oversubscribe the GPU's 8 hardware compute queues; the
  stack's `gpu_queues` pool keeps llama-swap under them. A `gpu_processes` pool
  of 4 alone didn't: four servers took 10 queues in MG-001.
- Revisit if llama-swap turns down a change we can't work around, or if
  Gufo starts hosting several models in one process.
