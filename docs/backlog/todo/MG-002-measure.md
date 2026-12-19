# multi-gufo measure

**Code:** MG-002
**Status:** Todo, after MG-001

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

- `measure` on the example stack prints a figure for each model and can write them back.
- With those figures, every combination llama-swap allows loads without a memory failure.
- Tests cover the reading and the arithmetic with recorded sysfs files. llama-swap keeps a Strix
  Halo sysfs fixture under `internal/perf/monitor/testdata/sysfs/` to copy the layout from.

## Notes

- Decide on the machine which sum matches reality. GTT pages are system RAM, and RSS may count
  the GPU buffers a process maps, so GTT + RSS can count memory twice; `MemAvailable` settles it.
- Once the method proves itself, propose automatic measurement to llama-swap: its `internal/hw`
  and `internal/perf` already read AMD's sysfs.
