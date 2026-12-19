# Don't unload a model while its job runs

**Code:** MG-008
**Status:** Draft

## Story

As a client starting a video or music job, I want llama-swap to keep the model loaded until the
job ends, so that another request can't unload it mid-render.

## Notes

- A job runs after its POST returns 202, so llama-swap sees no request in flight and may unload
  the model, which ends the job. The client polls hosted video jobs in the same way.
- Workaround today: poll the job through `/upstream/`, since each poll restarts the model's
  `ttl`. `Prefer: wait` holds the POST only on Gufo's experimental media routes, not on
  `/v1/videos` (MG-001, 2026-12-19). Raising `evict_cost` only helps when there's something else
  to unload; another model's request can still evict a rendering one.
- MG-001: a 5 s 512x512 MiniMax H3 clip took 17 minutes, longer than its 15-minute `ttl`.
- Proposal for llama-swap, once MG-001 shows it happening: count a model as busy while a job it
  accepted hasn't finished, judged from the 202 response and the job's status. It's general:
  vLLM-omni and stable-diffusion.cpp video jobs behave the same way.
