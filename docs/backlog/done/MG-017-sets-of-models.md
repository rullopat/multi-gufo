# The sets of models loaded together

**Code:** MG-017
**Status:** Done

## Story

As the stack's user, I want to see which models llama-swap may keep loaded together, and to
check that those sets really fit, so that a budget changed or a model added can't quietly
produce a set that fails to load or keeps the GPU busy.

## Scope

- `multi-gufo sets`: the sets no other model fits beside, tightest first, from the same pools
  and capacities `gen` writes, and the models never loaded together. No hardware.
- `measure -sets`: load those sets together, send each model its request, and report what
  doesn't fit: memory or queues over the pools, the GPU busy at idle, Gufo's warnings.
- Proposed in [#3](https://github.com/rullopat/multi-gufo/issues/3); MG-002's acceptance asked
  for every allowed combination to load, which was checked by hand on a few.

## Results (2026-12-25)

- On the 19 models of the stack (Gufo 0.45.0): 228 sets fit the pools, 155 of them take no
  other model. `sets` would have shown at once what MG-016 found by hand: `chat` and
  `minimax-h3` are never loaded together. It lists 8 models `chat` is never beside.
- `measure -sets -n 40`, the 40 tightest sets of two or more models, in 44 minutes (MiniMax H3
  rendered its 5 s clip in 660 s beside Qwen3.8 27B): **all 40 fit.** Each took 8–16 GiB less
  than its declared figures add up to; the tightest, `embed` + `flash-next`, declared 111 GiB
  and took 97.4. No set held more than 8 GPU queues, the GPU stayed at most 4% busy at idle,
  and Gufo logged none of `queue_budget_exceeded`, `ram_cache_refused`,
  `host_pressure_release` or `state_reclaim_failed`.
- `guard` held 3 GPU queues beside `mistral5-nano` and `qwen4-35b-q8`, as `measure` saw alone,
  against the 5 it is given. With 3 it would fit beside the image, video and music models; it
  stays at 5 until a decision request has been measured (`measure` sends none yet).
- The other 115 sets leave 26 GiB or more of the pool free.
