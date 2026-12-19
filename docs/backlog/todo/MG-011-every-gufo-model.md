# Every Gufo model in the stack

**Code:** MG-011
**Status:** Todo

## Story

As the person running the client on a Strix Halo, I want every model Gufo offers in the stack,
so that any of them answers through the same llama-swap address without a manual install.

## Scope

1. Add to `multi-gufo.yaml` every model `gufo model list` shows in Gufo 0.43.0 beyond MG-001's
   seven, with `memory_gib` from MG-002's measurements:

   | Gufo model | Serve | Size | Note |
   |---|---|---|---|
   | `deepseek41` | `llm` | 306.4 GB | 1214 only, not `-1017`, `-q2` or `-q4` |
   | `inkling-2-mini` | `llm` | 18.6 GB | |
   | `qwen27-q4`, `qwen27-q8` | `llm` | 19.7, 33.5 GB | |
   | `qwen4-35b-a3b-q4`, `qwen4-35b-a3b-q8` | `llm` | 37.4, 63.4 GB | |
   | `qwen-image-2.1` | `image` | 33.1 GB | beside MG-001's turbo; non-commercial |
   | `yue2-3b`, `yue2-3b-legacy` | `audio-generation` | 7.8 GB each | needs step 2 |

   About 530 GB on top of MG-001's 340 GB.
2. Accept `serve: audio-generation` (YuE2, experimental `/v1/audio/music`) in the stack: the
   modality list in `internal/stack`, `Validate`, `gen`, the README tables and a test. Check in
   Gufo's source which server options it takes (`--served-model-name`, `/ready`, a job root
   like video's). llama-swap doesn't route it
   ([#1458](https://github.com/mostlygeek/llama-swap/issues/1458)): reach it through
   `/upstream/<model>/v1/audio/music`.
3. `pull` the new models; one request each through llama-swap.

## Acceptance

- Every model in `gufo model list` but the three other DeepSeek variants and the Loom
  repositories is in the stack, installed, and answers once.
- `yue2-3b` makes a clip through `/upstream/`.
- DeepSeek loads alone: its `memory_gib` makes llama-swap unload the others first.

## Notes

- DeepSeek V4.1 Flash on one 128 GiB machine keeps its routed experts on the SSD, cached in free
  memory, and reads Engram rows per token: Gufo's notes give about 95-100 GiB in use. Its speed
  depends on the page cache, so measure it with the others unloaded.
- A copy of the Qwen4 35B-A3B Q4 made outside Gufo had the same sizes but a different first
  shard: Gufo's pins decide, so let `pull` download.
- Loom models install by repository (`loom-fun/<NAME>`), an open set: a separate story if wanted.
