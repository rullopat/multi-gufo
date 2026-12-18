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
