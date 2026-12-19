# multi-gufo measure

**Code:** MG-002
**Status:** Done, 2026-12-19

## When

Right after MG-001 passes, and before adding models or changing `--context` or `--sessions`.
It's overdue if a load dies with `SVM mapping failed … exceeds resident system memory limit`,
Gufo logs `ram_cache_refused`, or llama-swap unloads more models than it needs to.

## Story

As the stack's owner, I want each model's memory measured on this machine, so that llama-swap's
capacity router plans with real numbers, not the example's estimates, which come from Gufo's
docs.

## Scope

- `multi-gufo measure [model...]` loads each model alone, with the command `gen` writes on a
  fixed port and nothing else loaded (`POST /api/models/unload` on llama-swap first, or stop it).
  It waits for `/ready`, sends one request of the model's kind, then stops it.
- Read before loading, at `/ready`, and after the request:
  - GTT and VRAM in use: `/sys/class/drm/card*/device/mem_info_gtt_used` and
    `mem_info_vram_used`, on the card whose `vendor` is `0x1002`;
  - `MemAvailable` in `/proc/meminfo`, the cross-check on unified memory;
  - the server process's RSS;
  - text models: `gufo_prompt_state_{budget,reserved,available}_bytes` from Gufo's `/metrics`;
  - load time until `/ready`, as a basis for `evict_cost`.
  - GPU queues taken: the `queue_budget` line the server logs, measured from an idle GPU, as
    its `gpu_queues` (defaults in `stack.ModalityQueues`; tts, image and video are unmeasured).
- Text models reserve their context at startup, so the reading at `/ready` includes it. The RAM
  cache grows later, up to `cache.ram_gib`: add it.
- Proposed `memory_gib`: the peak plus 10%, rounded up. Print a table; with `--write`, update the
  stack in place, keeping its comments (yaml.v3's `Node` API).

## Acceptance

- [x] `measure` on the example stack prints a figure for each model and can write them back.
- [x] With those figures, every combination llama-swap allows loads without a memory failure.
- [x] Tests cover the reading and the arithmetic with recorded sysfs files.

## Notes

- Decide on the machine which sum matches reality. GTT pages are system RAM, and RSS may count
  the GPU buffers a process maps, so GTT + RSS can count memory twice; `MemAvailable` settles it.
- Once the method proves itself, propose automatic measurement to llama-swap: its `internal/hw`
  and `internal/perf` already read AMD's sysfs.

## Results

Measured on the Strix Halo (128 GiB, Gufo 0.43.0) on 2026-12-19, each model alone from an idle
GPU, with one request (speech-clone loaded only: a cloning checkpoint needs a reference
recording).

| Model | Load | GTT+VRAM | MemAvailable drop | State to fill | Queues | memory_gib | gpu_queues |
|---|---:|---:|---:|---:|---:|---|---|
| chat (262,144 × 1) | 64 s | 90.3 GiB | 91.1 GiB | 2.5 GiB | 3 | 92 → 108 | 3 |
| image | 0.5 s | 31.7 GiB | 32.1 GiB | – | 5 | 32 → 36 | 5 |
| video (5 s 512x512 render) | 0.5 s | 39.3 GiB | 38.4 GiB | – | 5 | 42 → 44 | 3 → 5 |
| speech, speech-design, speech-clone | 2 s | 6.0 GiB | 6.0–6.3 GiB | – | 2 | 9 → 7–8 | 2 |
| transcribe | 2 s | 5.2 GiB | 5.4 GiB | – | 2 | 6 | 2 |
| rerank | 1.5 s | 1.6 GiB | 1.7–1.9 GiB | – | 3 | 2 → 3 | 2 → 3 |
| embed | 2.5 s | 1.1 GiB | 1.1–1.4 GiB | – | 3 | 2 | 3 |

What the work settled:

- **The two memory measures agree** within about 1 GiB for every model, so GTT+VRAM and the
  `MemAvailable` drop are the same memory; RSS isn't needed. `measure` takes the larger.
- **Queues come from KFD**, `/sys/class/kfd/kfd/proc/<pid>/queues/*/type` (0 compute), more
  reliable than the log line. rerank takes 3 and video 5: `stack.ModalityQueues` now says so.
- **A text model's state isn't all backed at `/ready`.** Gufo's `load_completed` line reports
  `state_outstanding_mib`, reserved but not yet filled; a short request doesn't fill it, so
  `measure` adds it. Its size varies between runs (8.7–12.1 GiB for 262,144 × 2 sessions).
  Flash-Next has no `gufo_prompt_state_*` gauges: it reserves its KV at startup.
- **Headroom is 10%, at most 4 GiB:** 10% of chat would keep 10 GiB idle.
- **Chat runs its full context with one session.** 262,144 tokens × 2 sessions needs about
  115 GiB, more than the 112 budget; × 1 and 131,072 × 2 both need 106–108.
- **The tightest combinations load** with these figures through llama-swap: chat with rerank
  and a 27,057-token prompt (19 GiB left available, GPU idle at 1%); the three speech models
  with transcribe (8 queues, idle at 0%, chat evicted for them). No memory failure and no
  `queue_budget_exceeded`.
- `--write` edits only the `memory_gib` and `gpu_queues` lines (or adds them after the model's
  last line), keeping every other byte; it refuses models it can't edit line by line.
- Video only shows its memory while rendering, so measuring it takes one 5 s clip, about 17
  minutes.
