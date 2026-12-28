# Don't unload a model while its job runs

**Code:** MG-008
**Status:** Todo: video done; the other media jobs wait on llama-swap

## Story

As a client starting a video or music job, I want llama-swap to keep the model loaded until the
job ends, so that another request can't unload it mid-render.

## Notes

- A job runs after its POST returns 202, so llama-swap sees no request in flight and may unload
  the model, which ends the job. Clients poll hosted video jobs in the same way.
- Workaround today: poll the job through `/upstream/`, since each poll restarts the model's
  `ttl`. `Prefer: wait` holds the POST only on Gufo's experimental media routes, not on
  `/v1/videos` (MG-001, 2026-12-19). Raising `evict_cost` only helps when there's something else
  to unload; another model's request can still evict a rendering one.
- MG-001: a 5 s 512x512 MiniMax H3 clip took 17 minutes, longer than its 15-minute `ttl`.
- It needs both sides: Gufo has to say it's busy, and llama-swap has to listen.

## Progress (2026-12-21)

- Seen happening on v284: a YuE2 music job started through `/upstream`, and 21 s later a
  request for MiniMax H3 (5 + 5 queues, over the 8-queue pool) logged `capacity:
  model=minimax-h3 evict=[yue2-3b]`; Gufo logged the job `cancelled`, and the client's next
  poll restarted YuE2 and got 404 `job_not_found`.
- llama-swap's capacity router keeps a model only while requests to it are in flight
  (`/upstream` ones count); a 202 job leaves none. ComfyUI has the same problem: issue
  [#1252](https://github.com/mostlygeek/llama-swap/issues/1252), and PR
  [#1253](https://github.com/mostlygeek/llama-swap/pull/1253) adds a per-model `busyCheck`
  (an endpoint polled every second; busy while any listed top-level field is non-zero),
  unreviewed and conflicting since 2026-11. The maintainer prefers the backend's health
  endpoint to report busy (an `unloading` key), not built yet in v285.
- Gufo's `/ready` says only `status` and `model`; media servers answer `/metrics` with 404, and
  `/slots` (gufo-org/gufo#329) covers text models only. So Gufo has no busy signal for a job.
- Asked Gufo for `jobs_queued` and `jobs_running` in `/ready`
  ([gufo-org/gufo#2291](https://github.com/gufo-org/gufo/issues/2291)), and told llama-swap
  that Gufo fits `busyCheck: {endpoint: /ready, fields: [jobs_queued, jobs_running]}`
  ([comment on #1252](https://github.com/mostlygeek/llama-swap/issues/1252#issuecomment-7906921267)).

## Progress (2026-12-25)

- Gufo 0.45.0 has the counts (gufo-org/gufo#2299): `/ready` and `/health` on the video,
  audio-generation, frame-postprocess and object-generation servers add `jobs_queued` and
  `jobs_running`.
- llama-swap v286 follows video jobs itself (#1545): a job created through `/v1/videos` keeps
  its model loaded until the video is downloaded, or `async.wait` (60 s) after it completes with
  another model waiting. Tested in MG-016: a music request waited for an 11-minute render. The
  stack routes video through `/v1/videos` since 0.3.0.
- The other media jobs are still lost: v286 doesn't read Gufo's counts, and evicted a music job
  6 s after a video request while `/ready` said `jobs_running: 1` (MG-016). `busyCheck` (#1253)
  is still open, unchanged since 2026-11-29.
- Next, once llama-swap reads a busy signal: `gen` writes it for the audio-generation,
  frame-postprocess and object-generation models, and the README's known gap goes.

## Progress (2026-12-28)

- Opened [llama-swap#1569](https://github.com/mostlygeek/llama-swap/pull/1569): music, sound
  effect and 3D jobs created through their own routes are followed like `/v1/videos` jobs.
  Tested here: an embedding request that needed YuE2's GPU queues waited 28 s, through a 16 s
  music job and until its WAV was downloaded; `DELETE` released the model at once.
- It does not read Gufo's `jobs_*` counts: a job created through `/upstream/` is still lost,
  and so are video upscaling and interpolation jobs, which the PR can't route.
- Once a release has it: `clients` and the README send music, sound effects and 3D to their own
  routes, and this story closes for those three.
