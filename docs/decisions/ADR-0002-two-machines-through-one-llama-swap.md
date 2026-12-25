# ADR-0002: Two machines through one llama-swap, with pools per machine

Status: proposed, 2026-12-25 ([#2](https://github.com/rullopat/multi-gufo/issues/2))

## Context

Gufo serves DeepSeek V4.1 Flash and Qwen3.8-Flash-Next as a pair across two Strix Halos joined
by USB4 ([two machines](https://github.com/gufo-org/gufo/blob/v0.44.0/docs/two-machines/README.md)).
Each machine holds half of the model. Rank 0 serves HTTP; rank 1 serves nothing and runs rank
0's model calls on its half. We want two machines to act as one when a pair model is requested,
and as two machines otherwise, behind the one address multi-gufo already provides. Nobody
working on multi-gufo has a second machine yet: a contributor expects one in a few weeks.

## Findings

- Gufo's figures (2026-12-17), DeepSeek V4.1 Flash `UD-Q2_K_XL` (186 GiB): one machine streams
  most experts from the SSD, a pair holds them in memory. Decode rises from 11.4 to 27.0 tokens/s,
  or 12.5 to 44.4 with DSpark, and a 28,501-token prefill from 566 to 2,130 tokens/s. Flash-Next
  decodes 61 tokens/s instead of 45 with MTP, with about 49 GiB per machine. That is a larger
  DeepSeek quantization than the stack's (`deepseek41`, UD-IQ2_XXS).
- Only those two models split: others refuse `--tp-world-size 2` at load. LoRA adapters are
  refused on a pair, and images need the same `--mmproj` on both, about 1 GiB more on each.
- Gufo's limits for a supervisor: if either machine exits or the link drops, rank 0 fails its
  open requests and exits; rank 1 exits with status 0 after a graceful stop and must restart
  whenever rank 0 does; rank 0 waits up to 12 minutes for rank 1 to pair, and a graceful stop can
  take 10 minutes while the disk cache is written.
- The pair authenticates with a shared token file, but its frames are not encrypted. Rank 0
  listens on ports 29600 to 29602; with `--tp-transport tcp`, model inputs cross the pairing
  address in the clear. Gufo's HTTP API has no authentication at all.
- Rank 0 sizes the pair's RAM prompt cache from the smaller of the two machines' free memory at
  load; a DSpark drafter (about 5.4 GiB) loads on whichever machine has more free memory.
- llama-swap v286's capacity router takes pools of any name (its schema allows any key), a
  `proxy` to any URL and an `unloadTimeout` per model, and since #1543 waits for `cmdStop` to
  return before it starts the next model. Its `cmd` is one local process: it can't start one on
  another host. Two llama-swaps joined as peers each see only their own machine: neither could
  charge a model that spans both, and the one running rank 1 would see no requests and could
  stop it mid-reply.

## Decision (proposed)

- **One llama-swap, pools per machine.** Without `machines:` the stack describes one machine, as
  today. With it, `gen` declares memory, GPU process and GPU queue pools for each machine; a
  one-machine model charges its own machine's, a pair model its `memory_gib`, one process and
  its queues on both. The capacity router then switches between the two arrangements by itself,
  by `evict_cost`: no new scheduler, so ADR-0001 holds.
- **A launcher in multi-gufo.** A small subcommand is the `cmd` of every model that runs on the
  second machine: it starts the process there, keeps it in the foreground for llama-swap, and
  stops it when llama-swap stops it. For a pair it starts rank 1, runs rank 0, passes a stop on to
  rank 0, and exits only after rank 1 has. Command lines stay `[][]string` rendered by
  `gufo.Render`.
- **The second machine is reached over SSH, with `systemd-run --user` there**, so that its
  systemd applies the stop timeout and a memory limit, and a stray unit can be found and stopped
  by name. A long-running agent on the second machine, or remote processes in llama-swap itself,
  stay options for later; the latter is worth proposing to llama-swap once this works.
- **A pair model has its own name** (`flash-next-pair`): llama-swap can't send one name to a pair
  when both machines are free and to one machine otherwise.
- **Nothing listens beyond the link.** Backends on the second machine and rank 0's pairing ports
  bind the USB4 link's own address only, never a LAN or tailnet address, and `validate` refuses a
  pair with `--tp-transport tcp` on any other address.
- **The pair's prompt cache and drafter are set, not left to Gufo.** `cache.ram_gib` is required
  for a pair model and charged on both machines, and a drafter is charged on both.
- **Built in steps, tested on a real pair before release:** the stack, `validate` and `gen` with
  pools per machine (tests only); the launcher, one-machine models on the second machine first,
  then pairs; `measure`, `sets` and the host check on both machines.

## Consequences

- The service needs an SSH key for the second machine, restricted to the commands the launcher
  runs, and a sweep of leftover units after the first machine crashes.
- Switching from a pair back to one-machine models can take up to 10 minutes while the ranks
  write their disk cache: measure it, and set `evict_cost` and `unloadTimeout` from it.
- `measure` and `sets` gain a machine dimension; MG-017's sets check matters more, since a pair's
  cache and drafter are placed from free memory at load.
- Nothing merges before a pair has run DeepSeek V4.1 Flash and Flash-Next through llama-swap,
  switched back to one-machine models, and survived a cable pulled mid-reply.
- Revisit if llama-swap gains remote processes, or Gufo pairs more than two machines.
