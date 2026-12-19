# Backlog

One story per file, `MG-NNN-short-slug.md`, in `todo/` (ready), `draft/` (an idea that needs
research or a decision) or `done/`. Move the file when its state changes; IDs are never reused.

## Where things stand (2026-12-18)

The skeleton was written and tested on a Mac: `validate`, `pull` and `gen` work, their tests
pass, and the generated configuration passes llama-swap v284's JSON schema. Nothing has run
against Gufo, a GPU or llama-swap itself: llama-swap's own `-validate` couldn't run there either.

## Next actions, in order

1. [MG-001](todo/MG-001-first-run-on-strix-halo.md) **First run on the Strix Halo.** Host
   setup, `pull`, `gen`, `llama-swap -validate`, every model answering once, and the list of
   assumptions to confirm. Everything else waits on it.
2. [MG-002](todo/MG-002-measure.md) **`multi-gufo measure`.** Start right after MG-001 passes,
   before adding models or changing contexts.
3. [MG-011](todo/MG-011-every-gufo-model.md) **Every kind of Gufo model in the stack**, the
   newest of each, and `serve: audio-generation` for YuE2.
4. [MG-003](todo/MG-003-llama-swap-service.md) **llama-swap as a service**, so the stack
   survives reboots and Gufo updates are one command.
5. [MG-004](todo/MG-004-a-remote-client-uses-the-stack.md) **the client on the stack**: chat first, then
   whatever media the client can send to a local server.
6. [MG-005](todo/MG-005-llama-swap-media-routes.md) **llama-swap PR**: route Gufo's media
   endpoints by model ([#1458](https://github.com/mostlygeek/llama-swap/issues/1458)).
7. [MG-006](todo/MG-006-ci.md) **CI**: tests on every push, and llama-swap's `-validate` on the
   generated example. Small; can be done any time.

Drafts, for after those:

- [MG-007](draft/MG-007-llama-swap-videos.md) `/v1/videos` in llama-swap
  ([#990](https://github.com/mostlygeek/llama-swap/issues/990)).
- [MG-008](draft/MG-008-job-aware-unloading.md) Don't unload a model while its async job runs.
- [MG-009](draft/MG-009-extensions-in-the-stack.md) Gufo extensions in the stack.
- [MG-010](draft/MG-010-models-by-path.md) Models and files outside Gufo's store.

## Story format

```md
# Title

**Code:** MG-000
**Status:** Todo | Draft | Done

## Story

As [someone], I want [...], so that [...].

## Scope

- ...

## Acceptance

- ...

## Notes

- ...
```
