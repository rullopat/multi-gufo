# Don't unload a model while its job runs

**Code:** MG-008
**Status:** Draft

## Story

As a client starting a video or music job, I want llama-swap to keep the model loaded until the
job ends, so that another request can't unload it mid-render.

## Notes

- A job runs after its POST returns 202, so llama-swap sees no request in flight and may unload
  the model, which ends the job. The client polls hosted video jobs in the same way.
- Workaround today: send `Prefer: wait`, which holds the POST until the job ends, plus
  `X-Gufo-Job-ID` to follow or cancel the job while waiting. Raising `evict_cost` only helps when
  there's something else to unload.
- Proposal for llama-swap, once MG-001 shows it happening: count a model as busy while a job it
  accepted hasn't finished, judged from the 202 response and the job's status. It's general:
  vLLM-omni and stable-diffusion.cpp video jobs behave the same way.
