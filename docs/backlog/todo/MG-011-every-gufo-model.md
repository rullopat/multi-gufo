# Every kind of Gufo model in the stack

**Code:** MG-011
**Status:** Todo

## Story

As the person running the client on a Strix Halo, I want at least one model of each kind Gufo
offers in the stack, the newest of each, so that any of them answers through the same llama-swap
address without a manual install.

## Scope

1. Add to `multi-gufo.yaml` the models `gufo model list` shows in Gufo 0.43.0 beyond MG-001's
   seven, leaving out those a newer one supersedes (see Notes), with `memory_gib` from MG-002's
   measurements:

   | Gufo model | Serve | Size | Note |
   |---|---|---|---|
   | `deepseek41` | `llm` | 306.4 GB | 1214 only, not `-1017`, `-q2` or `-q4` |
   | `inkling-2-mini` | `llm` | 18.6 GB | |
   | `qwen27-q4`, `qwen27-q8` | `llm` | 19.7, 33.5 GB | |
   | `qwen4-35b-a3b-q4`, `qwen4-35b-a3b-q8` | `llm` | 37.4, 63.4 GB | |
   | `qwen-image-2.1` | `image` | 33.1 GB | beside MG-001's turbo; non-commercial |
   | `yue2-3b` | `audio-generation` | 7.8 GB | |

   About 520 GB on top of MG-001's 340 GB.

   Every text model gets its own name. The default, what a client gets as `chat`, is a small
   fast one, Qwen4 35B-A3B; Flash-Next and DeepSeek are the big options. DeepSeek streams its
   experts and fills the machine on its own: give it `--context 1048576` (its native context)
   and size `--expert-cache-bytes` by measuring.

2. YuE2: the stack already accepts `serve: audio-generation`. Check in Gufo's source which
   server options it takes (`--served-model-name`, `/ready`, a job root like video's), and
   reach it through `/upstream/<model>/v1/audio/music`: llama-swap doesn't route it
   ([#1458](https://github.com/mostlygeek/llama-swap/issues/1458)). It honours `Prefer: wait`.
3. `pull` the new models; one request each through llama-swap.

## Acceptance

- Every model in the table is in the stack, installed, and answers once.
- `yue2-3b` makes a clip through `/upstream/`.
- DeepSeek loads alone: its `memory_gib` makes llama-swap unload the others first.

## Notes

- Which models: at least one of each kind, and of a kind only the newest when it obviously
  supersedes the older (DeepSeek 1214 over 1017, `yue2-3b` over `yue2-3b-legacy`). A superseded
  model already installed stays as legacy; new pulls take the newer one. Variants that trade
  one thing for another aren't superseded: quantizations (Q4 against Q8), Qwen-Image against
  its Turbo, DeepSeek's quantizations (left out for disk: Q2 341 GB, Q4 513 GB).

- DeepSeek V4.1 Flash on one 128 GiB machine keeps its routed experts on the SSD, cached in free
  memory, and reads Engram rows per token: Gufo's notes give about 95-100 GiB in use. Its speed
  depends on the page cache, so measure it with the others unloaded.
- A copy of the Qwen4 35B-A3B Q4 made outside Gufo had the same sizes but a different first
  shard: Gufo's pins decide, so let `pull` download.
- Loom models install by repository (`loom-fun/<NAME>`), an open set: a separate story if wanted.
