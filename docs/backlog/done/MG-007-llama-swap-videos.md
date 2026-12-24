# llama-swap: /v1/videos

**Code:** MG-007
**Status:** Done upstream: llama-swap v286

## Story

As a client generating video through llama-swap, I want `/v1/videos` routed by model like the
other endpoints, so that video needs no `/upstream/` address.

## Notes

- llama-swap [#990](https://github.com/mostlygeek/llama-swap/issues/990): closed as stale, then
  reopened by its maintainer on 2026-10-10. Before routing it, he wants llama-swap's "SPL" (#1112:
  a default model per path) and a backend to test with. Gufo's MiniMax H3 is one: offer it.
- The job routes (`GET /v1/videos/{id}`, `/content`, `DELETE`) carry no model. Options: a
  required `?model=` (as `/props` does), or llama-swap remembering which model each job ID
  belongs to. Gufo's `X-Gufo-Job-ID` lets a client choose the ID.
- Overlaps with MG-008: a running job should keep its model loaded.

## Results (2026-12-25)

- llama-swap v286 (2026-12-23, #1545) routes `POST /v1/videos` by its `model` and the job's
  other requests by the job's ID, which it remembers; #990 is closed. It also keeps the model
  loaded while the job runs (MG-008). multi-gufo needed no new key: the client guide's video
  route is `/v1/videos` since 0.3.0, tested with MiniMax H3 in MG-016.
