# Every kind of Gufo model in the stack

**Code:** MG-011
**Status:** Done, 2026-12-19

## Story

As the person running an agent app on a Strix Halo, I want at least one model of each kind Gufo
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

- [x] Every model in the table is in the stack, installed, and answers once.
- [x] `yue2-3b` makes a clip through `/upstream/`.
- [x] DeepSeek loads alone: its `memory_gib` makes llama-swap unload the others first (all
  but `embed`, whose 2 GiB still fit beside it).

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

## Results

On the Strix Halo, 2026-12-19. The eight models downloaded in about 1.5 hours at ~100 MB/s
(about 480 GB); DeepSeek's sequential rewrite took 5.5 minutes and `gufo model verify` passed.

The stack's names, with `multi-gufo measure`'s figures. "Load" is until `/ready`; speed is one
short answer through llama-swap.

| Name | Gufo model | Context × sessions | Load | memory_gib | Speed |
|---|---|---|---:|---:|---:|
| `qwen4-35b` (aliases `chat`, `qwen4`) | `qwen4-35b-a3b-q4` | 1,048,576 × 1 | 22 s | 66 | 139–146 tok/s |
| `qwen4-35b-q8` | `qwen4-35b-a3b-q8` | 1,048,576 × 1 | 10 s | 78 | 154 tok/s |
| `qwen38-27b` | `qwen27-q4` | 262,144 × 1 | 7 s | 51 | 44 tok/s |
| `qwen38-27b-q8` | `qwen27-q8` | 262,144 × 1 | 10 s | 68 | 32 tok/s |
| `inkling-2-mini` (alias `inkling`) | `inkling-2-mini` | 1,048,576 × 1 | 5 s | 69 | 115 tok/s |
| `deepseek-v41-flash` (alias `deepseek`) | `deepseek41` | 1,048,576 × 1, 84 GiB expert cache | 30–73 s | 110 | 15, then 27 tok/s |
| `qwen38-flash-next` (alias `flash-next`) | `flash-next-q4` (was `chat`) | 262,144 × 1 | 64 s | 108 | |
| `image-full` | `qwen-image-2.1` | 40 steps | 1 s | 37 | 1024×1024 in 97 s |
| `music` | `yue2-3b` | | 3 s | 12 | 40 s song in 34 s |

What the work settled:

- **Without `--context`, Gufo gives a text model its native context**: 1,048,576 tokens for
  Qwen4 35B-A3B and Inkling, 262,144 for Qwen3.8 27B. Each 1M-token session reserves about
  23 GiB (Qwen4) or 32 GiB (Inkling), so `--sessions` decides more than the weights do. `chat`
  runs 1M × 1 (66 GiB); 1M × 2 would need 91. (It was first named `chat`; renamed the same day
  to `qwen4-35b`, keeping `chat` as an alias so clients asking for `chat` still get it; the
  Qwen3.8 models became `qwen38-27b`, `qwen38-27b-q8` and `qwen38-flash-next`, and Inkling and
  DeepSeek `inkling-2-mini` and `deepseek-v41-flash`, their short names kept as aliases. The
  other models followed: `embeddinggemma-2`, `qwen3-reranker-0.6b`, `qwen3-asr`,
  `qwen3-tts-customvoice`, `qwen3-tts-voicedesign`, `qwen3-tts-base`, `qwen-image-2.1-turbo`,
  `qwen-image-2.1` and `yue2-3b`, each with its old name as an alias.)
- **DeepSeek's expert cache sets its memory.** The 92 GiB cache in Gufo's docs plus the 1M
  context used 108.6 GiB, proposing 117, over the 112 budget; 84 GiB
  (`--expert-cache-bytes 90194313216`) uses 102 GiB and proposes 110.
- **Every text model installs a drafter and an image projector**, with different role names:
  `dflash2` (Qwen4, Inkling), `dflash` (Qwen3.8 27B, Flash-Next), `dspark` (DeepSeek), and
  `mmproj`. YuE2's decoder (`vae`) is found in the model's directory without an option.
- **YuE2 serves like video**: a job root (`--root`), `/ready`, `--served-model-name`, 5 GPU
  queues. Through `/upstream/music/v1/audio/music`, `Prefer: wait` returns the WAV
  (`Preference-Applied: wait`). `measure` makes a 10 s instrumental.
- The music and image servers take 5 queues each, so llama-swap doesn't keep both loaded.
- Renaming a model moves its data directory: Flash-Next's disk cache moved from `chat/` to
  `flash-next/` by hand.
