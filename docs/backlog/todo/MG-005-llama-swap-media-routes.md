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

## Progress (2026-12-28)

- #1469 still has no maintainer review after 15 days. llama-swap v286 gained a job tracker
  (#1545) that outside contributors have since extended to sd-server's routes within a day each.
- Opened [#1569](https://github.com/mostlygeek/llama-swap/pull/1569), which puts
  `/v1/audio/music`, `/v1/audio/sound-effects` and `/v1/3d/generations` into that tracker, so
  they are routed by `model` and their job requests by ID, and adds `/v1/images/upscale` as an
  ordinary route. It overlaps #1469 and says so.
- Tested here with YuE2 on Gufo 0.45.0, the branch built and run on its own port: 202 from
  `POST /v1/audio/music`, status, score, content and `DELETE` by job ID, and `Prefer: wait`
  still returning the WAV. v286 answers 404.
- Left out: `/v1/videos/upscale` and `/v1/videos/interpolate`, whose job paths conflict with
  `/v1/videos/{id}/content` in Go's `ServeMux`; they stay on `/upstream/`.

## Progress (2026-12-30)

- The maintainer wrote on #1458 (2026-12-28) that it is fine to wait until Gufo's routes are
  stable, since `/upstream/` reaches them. #1569 stays open, with the question whether to take
  it now or then.
- #1569 is one commit on llama-swap's `main` again, after v287. An upscaled image is no longer
  kept in memory to look for usage, and the guide says that `/upstream/` needs its own grant.
- The three job routes aren't metered, as `/v1/videos` isn't: llama-swap records their 202 as a
  failed request.
