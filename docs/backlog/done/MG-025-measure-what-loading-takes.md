# Measure what loading takes

**Code:** MG-025
**Status:** Done

## Story

As someone who plans with `measure`'s figures, I want them to cover what a model needs while it
loads, so that llama-swap doesn't start one where it can't finish loading.

## Scope

- `measure` also reads the mapped files of the processes on the GPU (`RssFile` in
  `/proc/<pid>/status`) and adds them to the GTT and VRAM of the same reading. The table shows the
  most of that sum as `WITH FILE`.
- `memory_gib` is what the model holds once loaded, with its prompt state and RAM cache, or
  `WITH FILE` when that is more, plus the same headroom. The RAM cache isn't added to
  `WITH FILE`: it fills after the load.
- `measure -sets` counts it for the set: the models already loaded, and the one loading with its
  file.

## Results (2026-12-31)

Why it was needed: `fish-drama-3` had 44 GiB in the example, its size once loaded, and beside a
loaded `qwen4-35b` it never finished loading (MG-021). `MemAvailable` counts mapped pages as free.

Only two of the 16 larger models looked at hold their file while they load, so the others keep
their figures:

| Model | GTT+VRAM | With file | `memory_gib` proposed |
| --- | --- | --- | --- |
| `fish-drama-3` | 38.6 GiB | 74.4 GiB | 79, was 44 |
| `muse-glimmer-1.5-30b` | 18.8 GiB | 30.4 GiB | 34, was 26 in the example |
| `muse-glimmer-1.5-30b-1m` | 21.1 GiB | 31.8 GiB | 35, was 28 in the example |
| `qwen3-reranker-0.6b`, a control | 1.5 GiB | 1.7 GiB | 2, as before |

The fourteen others had at most 1.2 GiB more than GTT+VRAM, most of them 0.2: DeepSeek V4.1 Flash,
Hy4.1 Flash, Flash-Next, Mistral 5 Nano, Qwen4 35B-A3B, Qwen3.8 27B, Inkling 2 Mini,
`pplx-decider-v1.3`, `krea-2-turbo`, `flux-2-klein-9b-kv`, `qwen-image-2.1-turbo`, `yue2-3b`,
`qwen3-vl-embedding-8b` and MiniMax H3, the last through the first 80 s of a render.

## Limits

- 79 GiB wasn't enough for `fish-drama-3` on the Strix Halo it was measured on: beside
  `pplx-decider-v1.3` (32 GiB) it stalled. The two need 104 GiB, inside the 112 of the pool, but
  the desktop left 100 to 103. The example keeps 84, set by hand, with which its largest
  neighbour, `flux-3-image-klein`, was tested. Muse Glimmer has the measured 34 and 35, which
  keep it from loading beside `mistral5-nano-1m`.
- A loader that could let go of its file under pressure would be counted as needing it. None of
  the models looked at is known to be one.
