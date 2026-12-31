# Gufo 0.46.0 and Clef-2

**Code:** MG-026
**Status:** Done

## Story

As the stack's user, I want it on Gufo 0.46.0, with Cloudflare's Clef-2 among the default models,
so that its models run faster and typed questions get a stronger model than the small decider.

## Scope

- Move `gufo.image` to `gufo-runtime:0.46.0`, rebuild the extensions, move Qwen4 35B to the
  weights 0.46.0 pins, and measure the models again.
- `clef-2` (Gufo's `clef-2-q4`) in the example and in `default`, beside
  `pplx-decider-flash-v1.3`, which stays: it is small, and it answers `locate` questions.
- Gufo's one breaking change: it reads command lines with clap, which refuses an option given
  twice. `validate` warns when a model's `args` do.
- Refresh `docs/models.md`.

Left out: `clef-2-q8` (50.0 GB, 38 to 40 GiB by Gufo's figures), and MiniMax H3's `references`
component (66 GB more, for videos that follow pictures, clips or sounds), which
`components: [references]` would install.

## Results (2026-12-31)

In 0.8.1 `clef-2` became the only decision model in `default` and took the alias `decide`: it is
the one Gufo's home page names. `pplx-decider-flash-v1.3` moved to `recommended`. It fits beside
almost nothing more than Clef-2 does, since each plans 5 of the GPU's 8 compute queues; what it
has over Clef-2 is its size, a quicker load and `locate` questions.

- **Clef-2** answered yes/no, choice, score and picture questions, and took 23.0 GiB once loaded.
  A state that fills its 16,384 tokens took it to 27.0 GiB, which `measure` doesn't see (it only
  loads decision models): `memory_gib` is 30, by hand, where `measure` proposes 26.
- **Qwen4 35B**: `pull -update` moved it to the new weights; one of its two files changed, 25.1 GB.
- **Extensions**: all fourteen in use built again for 0.46.0, `privacy_filter` by the command in
  [docs/models.md](../../models.md#extensions-that-dont-build-in-gufos-container).
- **`measure`** over the 43 installed models, in 25 minutes, none failing. As in MG-016 a figure
  goes up when one run says so and doesn't come down. Up by 1 to 4 GiB:

  | Model | Before | 0.46.0 |
  | --- | ---: | ---: |
  | `voxcpm2` (its file, while it loads) | 8 | 12 |
  | `nemotron-3.5-asr` (its file, while it loads) | 2 | 5 |
  | `unlimited-svg` (its file, while it loads) | 19 | 22 |
  | `flux-3-image-klein` | 28 | 31 |
  | `flux-2-klein-4b` | 25 | 27 |
  | `krea-2-turbo` | 39 | 41 |

  and by 1 `inkling-2-mini`, `mistral5-nano`, `omnivoice`, `pplx-decider-v1.3`,
  `qwen-image-2.1-turbo`, `qwen3guard-gen-4b` and `yue2-3b`. `qwen3.8-27b` measured 46 where the
  example has 53. The entries not installed here (the fine-tuning checkpoints, the Q8 variants,
  `flux-2-klein-9b`, `privacy-filter`) keep their 0.45.0 figures.
- **Mistral 5 Nano takes 4 compute queues**, one more than before and than other text models, so
  the example sets its `gpu_queues`. The embedder and the reranker (2 each) still fit beside it.
- Through llama-swap v287: chat with and without thinking, `at-least-small`, `-medium` and
  `-large`, embedding, reranking, speech, transcription, both decision models, and four models
  from extensions answered; a video job was followed and cancelled. DeepSeek V4.1 Flash, the
  embedder and the reranker together left 5 GiB free.
- Gufo's servers log `cannot pin host memory: the system refuses it`: podman's default seccomp
  profile blocks `io_uring`. 0.45.0 couldn't pin either, and didn't say so. Gufo works without it;
  its container page describes a profile that allows it, which multi-gufo has no setting for.
