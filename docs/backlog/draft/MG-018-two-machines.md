# Two machines through one llama-swap

**Code:** MG-018
**Status:** Draft: waits on [ADR-0002](../../decisions/ADR-0002-two-machines-through-one-llama-swap.md) and a second machine

## Story

As the owner of two Strix Halos joined by USB4, I want them to serve DeepSeek V4.1 Flash or
Qwen3.8-Flash-Next as a pair when one is requested, and their own models otherwise, behind one
llama-swap address, so that the largest models run from memory and at twice the speed without
giving up the second machine the rest of the time.

## Scope

1. `machines:` and pair models in the stack, `validate` and `gen` with pools per machine.
   Without `machines:`, nothing changes. Tests only.
2. A launcher subcommand that runs a model on the second machine over SSH with
   `systemd-run --user`: one-machine models first, then pairs (rank 1 there, rank 0 here).
3. `measure`, `sets` (MG-017) and the host check on both machines, the last including the link:
   the RDMA device, both cables at `20.0 Gb/s x2`, H2H applied this boot, the token file on both.
4. On a real pair: Flash-Next beside one-machine models on both machines; DeepSeek V4.1 Flash
   clearing both; how long switching back takes; a cable pulled mid-reply.

## Acceptance

- A stack without `machines:` writes the same llama-swap configuration as before.
- Both pair models answer through llama-swap; a request for a one-machine model then evicts the
  pair, and the next pair request starts both ranks again.
- Nothing on the second machine listens beyond the USB4 link's address.

## Notes

- Proposed by a contributor in [#2](https://github.com/rullopat/multi-gufo/issues/2), who
  expects a second machine in a few weeks and offered to build steps 1 and 2 first.
- The pair runs DeepSeek V4.1 Flash `UD-Q2_K_XL` (186 GiB), a larger quantization than the
  stack's `deepseek41`.
- Open: the SSH key's restrictions; how to find and stop leftover units after the first machine
  crashes; whether a pair without `--cache-disk` stops fast enough to make switching back cheap.
