# llama-swap: route Gufo's media endpoints by model

**Code:** MG-005
**Status:** Todo

## Story

As someone serving Gufo's media models behind llama-swap, I want their POST routes routed by
the request's `model`, so that clients don't need `/upstream/<model>/` for them.

## Scope

- llama-swap [#1458](https://github.com/mostlygeek/llama-swap/issues/1458), open since
  2026-12-12, proposes the change: `/v1/audio/music`, `/v1/audio/sound-effects` and
  `/v1/3d/generations` (JSON), and `/v1/images/upscale` (JSON or multipart).
- First comment on #1458 offering the PR; their rules ask for that before new functionality.
- In llama-swap's `internal/server/server.go`: add the routes to `modelPostJSONRoutes` and
  `modelPostFormRoutes`, with a `meteredRoutes` entry each. Job routes (`GET …/{id}`,
  `/content`, `DELETE`) carry no model and stay on `/upstream/`.
- Tests named `TestProxy_…`; squash; commit format from `docs/development/commit-rules.md`
  with its `ai: <model>` line; review it locally before opening.
- Test against Gufo on the Strix Halo. Music has a model built into Gufo 0.43.0: YuE2
  (`yue2-3b`, `gufo serve audio-generation`; weights CC BY-NC 4.0). For the other routes,
  `gufo model list --registry` shows which extension models exist.

## Acceptance

- The PR is merged, or its review asks for a different design, recorded here.
- With the release that has it, multi-gufo's README drops these routes from its known gaps.

## Progress (2026-12-21)

- The issue's author opened the PR: [#1469](https://github.com/mostlygeek/llama-swap/pull/1469)
  (2026-12-13), with the four routes, metering, a `202` counted as success, and binary replies
  passed through unbuffered. No maintainer review yet; it conflicts with `main` (v285) in
  `internal/server/metrics_test.go` only: two new tests at the same spot, both kept.
- Tested here against Gufo 0.44.0 with YuE2 (`music`), the PR merged into `main` on its own
  port: music with `Prefer: wait` returned the WAV (200, 30 s), without it a `202` job that
  `/upstream/` polling finished; sound effects reached Gufo (400: YuE2 makes music only). v284
  answers 404 to all three. The activity log recorded each with its outcome.
- [Results posted on the PR](https://github.com/mostlygeek/llama-swap/pull/1469#issuecomment-7906038284).
  What's left is the maintainers': merge, or ask for changes.
