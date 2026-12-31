# More kinds of models

**Code:** MG-021
**Status:** Done, 2026-12-29

## Story

As someone who runs the stack, I want the models that do what none of mine does (pictures in
embeddings and reranking, live transcription, more voices, decisions, personal data, SVG, faster
images) and the text models I asked for by name (Hy4.1 Flash, LFM3, Muse Glimmer 1.5), so that
one address serves them all.

## Scope

- `docs/models.md` follows Gufo's registry on 2026-12-28: 112 entries. 34 of them are no model
  Gufo downloads: they name what an extension serves and leave the listing once it is
  installed. The page said "after install" for them, as if Gufo sized them then; it says
  *by hand* now.
- A model given as a path can be one of those:
  - `sources`: several repositories, each at one commit, each with the `files` to take and
    the `dir` under the path they go to. Hy4.1 Flash takes 169 GB of a 748 GB repository, and
    its drafter is one shard of another.
  - `entry`: what `--model` gets when it isn't the path, such as the first part of a GGUF.
  - `extension`: the extension that serves it, which `pull` builds first. `pull` asks `gufo
    extension list --json`, since `gufo extension install` builds an installed one again.
  - `{weights}` in `args`: the path as Gufo sees it, for a drafter beside the model.
- The example gets twenty-three entries, and groups that say why a model is there (below).

## Results (2026-12-28)

- Extensions: 12 of the 16 tried build with `gufo extension install` in the 0.45.0 image.
  `privacy_filter` builds once its Rust crates are fetched with the image's Cargo
  ([docs/models.md](../../models.md#extensions-that-dont-build-in-gufos-container)).
- Downloaded on the Strix Halo: the thirteen models Gufo installs (103 GB) and the nine by
  hand, through `pull`'s new `sources` (392 GB).
- Twenty-one of the twenty-three answered a request, each started with the command `gen` writes,
  alone in a container beside a loaded `qwen4-35b`. These are single readings after the
  request, not `measure`'s peaks:

  | Model | Request | GPU memory | Compute queues |
  | --- | --- | --- | --- |
  | `qwen3-vl-embedding-8b` | two texts and a picture: the picture is nearer its caption (0.73) than a recipe (0.11) | 13.3 to 15.7 GiB | 5 |
  | `qwen3-vl-reranker-8b` | a picture among two texts, ranked first for what it shows | 10.5 GiB | 5 |
  | `nemotron-3.5-asr` | a spoken sentence, transcribed word for word | 1.5 GiB | |
  | `voxcpm2` | a sentence in the voice `auto` | 5.6 GiB | 3 |
  | `omnivoice` | a sentence in the voice `auto` | 2.2 GiB | |
  | `lfm3-1.7b` | a chat turn, drafter loaded | 3.6 GiB | 3 |
  | `lfm3-vl-2b` | a chat turn, drafter loaded | 3.8 GiB | |
  | `lfm3-audio-2b` | a sentence in the voice `female` | 4.5 GiB | 2 |
  | `lfm3-audio-2b-asr` | that sentence back, word for word | 3.0 GiB | |
  | `d1-omni-2b` | a choice and a yes/no question | 2.8 to 6.9 GiB | 5 |
  | `pplx-decider-flash-v1.3` | the same two questions | 6.0 GiB | |
  | `pplx-decider-v1.3` | the same two questions | 29.0 GiB | |
  | `privacy-filter` | a name, a phone number, an address and a card number, all four found | none (2.4 GiB of RAM) | 0 |
  | `unlimited-svg` | a red disc, drawn back as an SVG circle | 11.7 GiB | |
  | `flux-2-klein-4b` | a 1024×1024 image in 6.4 s, the first in 10.7 s; an edit in 13.9 s | 19.7 GiB, 22.0 editing | 5 |
  | `flux-2-klein-9b` | an image in 12.4 s, the first in 26.3 s; an edit in 27.5 s | 36.1 GiB, 37.6 editing | 5 |
  | `flux-2-klein-9b-kv` | an image in 12.7 s; an edit in 17.7 s | 36.1 GiB, 41.2 editing | 5 |
  | `flux-3-image-klein` | an image in 29 s; an edit in 58 s | 23.0 GiB, 23.7 editing | 5 |
  | `flux-3-image-klein-base` | an image in 173 s; its edit wasn't tried | 22.5 GiB | 5 |
  | `krea-2-turbo` | an image in 27.2 s, the first in 34.8 s; it refuses edits with a 400 | 36.3 GiB | 5 |
  | `muse-glimmer-1.5-30b` | a chat turn, drafting | 17.6 GiB | |

  The example's `memory_gib` went up where a reading passed the README's figure (both FLUX
  models, `d1-omni-2b`, the LFM3 models), and `gpu_queues` is set where a model took more than
  its kind's default (`voxcpm2` 3, the two Qwen3-VL models 5).
- The voices Gufo lists are the example's: `auto` and `voice-design` for `voxcpm2` and
  `omnivoice`, `female` and `male` for `lfm3-audio-2b`.
- `measure` sends a picture to a text model that reads only pictures (`unlimited-svg` refuses
  text), describes a voice only to `voice-design`, and only loads a speech model that lists no
  voice. An image model now edits the image it made: an edit takes more memory than a new
  image, up to 5 GiB more here, so the figures measured before for `qwen-image-2.1` and
  `qwen-image-2.1-turbo` cover new images only.

## Measured (2026-12-28 and 29)

`multi-gufo measure -write`, each model alone with the GPU to itself, the service stopped for
20 minutes. All twenty-three loaded and all but the decision models, which `measure` only
loads, answered their request; the example has these figures.

| Model | Load | Needs | `memory_gib` | Compute queues | Request |
| --- | --- | --- | --- | --- | --- |
| `qwen3-vl-embedding-8b` | 5.0 s | 15.6 GiB | 18 | 5 | an embedding |
| `qwen3-vl-reranker-8b` | 7.5 s | 10.4 GiB | 12 | 5 | a reranking |
| `nemotron-3.5-asr` | 2.0 s | 1.5 GiB | 2 | 2 | a transcription |
| `voxcpm2` | 4.5 s | 6.4 GiB | 8 | 3 | a sentence spoken |
| `omnivoice` | 2.5 s | 2.1 GiB | 3 | 2 | a sentence spoken |
| `fish-drama-3` | 37.1 s | 39.8 GiB | 44 | 3 | 3 s of speech in 2.6 s |
| `lfm3-1.7b` | 1.5 s | 4.7 GiB | 7 | 3 | a chat turn |
| `lfm3-vl-2b` | 1.5 s | 5.2 GiB | 7 | 3 | a chat turn |
| `lfm3-audio-2b` | 1.5 s | 4.6 GiB | 6 | 2 | a sentence spoken |
| `lfm3-audio-2b-asr` | 1.5 s | 3.0 GiB | 4 | 2 | a transcription |
| `d1-omni-2b` | 1.5 s | 3.2 GiB | 4 | 5 | loaded only |
| `pplx-decider-flash-v1.3` | 3.0 s | 6.0 GiB | 7 | 5 | loaded only |
| `pplx-decider-v1.3` | 10.0 s | 29.0 GiB | 32 | 5 | loaded only |
| `privacy-filter` | 3.5 s | 1.9 GiB of RAM | 3 | 0 | loaded only |
| `unlimited-svg` | 7.0 s | 15.5 GiB | 19 | 3 | a picture to SVG |
| `flux-2-klein-4b` | 1.0 s | 21.9 GiB | 25 | 5 | an image in 10.0 s, an edit in 13.9 s |
| `flux-2-klein-9b` | 1.0 s | 38.9 GiB | 43 | 5 | an image in 21.0 s, an edit in 27.5 s |
| `flux-2-klein-9b-kv` | 1.0 s | 41.5 GiB | 46 | 5 | an image in 20.4 s, an edit in 17.8 s |
| `flux-3-image-klein` | 1.0 s | 24.6 GiB | 28 | 5 | an image in 27.5 s, an edit in 58.7 s |
| `flux-3-image-klein-base` | 1.0 s | 25.8 GiB | 29 | 5 | an image in 143 s, an edit in 355 s |
| `krea-2-turbo` | 1.0 s | 35.3 GiB | 39 | 5 | an image in 34.6 s; the edit refused |
| `muse-glimmer-1.5-30b` | 8.0 s | 18.8 GiB | 23 | 3 | a chat turn |
| `hy4.1-flash` | 30.6 s | 100.6 GiB | 107 | 3 | a chat turn at 22.7 tokens/s, drafting |

- Each image time is the model's first request, so it includes warming up: a second image came
  in 6.4 s from `flux-2-klein-4b` and in 12.4 s from `flux-2-klein-9b`.
- `hy4.1-flash` takes its drafter from a directory that holds only the one shard, and leaves 7
  GiB of memory to the machine: nothing else fits beside it.
- The two Qwen-Image models, measured again now that `measure` edits: 37.4 and 37.3 GiB, so
  `memory_gib` 42 for both, up from 36 and 37. `qwen-image-2.1-turbo` made an image in 19.8 s
  and an edit in 17.9 s, `qwen-image-2.1` in 70.9 and 78.0 s.

## Groups (2026-12-29)

The example went from 24 entries to 50, too many for `default` and `extended` to sort, so its
groups are now named for their purpose:

| Group | Holds | Disk |
| --- | --- | --- |
| `default` | one model of each of Gufo's types: 15 | 638 GB |
| `recommended` | `default` and every model made for serving that no other one covers: 42 names, 36 downloads | 1,240 GB |
| `fine-tuning` | checkpoints made to be trained further: the FLUX Klein Base ones and Krea 2 Raw, 4 | 107 GB |
| `all` | every model: 51 names, 44 downloads | 1,481 GB |

- `default` follows the figure in Gufo's `docs/models/README.md`: a text model of each class,
  a companion for each task and a studio model for each. It was seven models, 226 GB; it adds
  `qwen3.8-27b` (medium dense), `mistral5-nano` (large MoE), `deepseek-v4.1-flash` (frontier)
  and `yue2-3b` (music), and for the two types Gufo's figure leaves in progress, models from
  extensions: `lfm3-1.7b` (small) and `pplx-decider-flash-v1.3` (decision). Nothing serves 3D.
  Text to speech is Qwen3-TTS's three checkpoints, since each does one thing.
- `extended` and `extended-q8` are gone: `all` has what they had and `recommended` hasn't.
- A model is left out of `recommended` only when a measurement shows another covering it:
  `flux-2-klein-9b-kv` made images as fast as `flux-2-klein-9b` and edits faster. Belonging to
  an older generation isn't enough (Flash-Next is the largest Qwen), nor is overlap nobody
  compared (Inkling beside Qwen4, the three Qwen3-TTS checkpoints beside VoxCPM2, Qwen-Image
  beside its Turbo).
- No model here is superseded by another in the registry, so there is no `legacy` group yet;
  the stack refuses an empty one.
- `privacy-filter` is only in `all`, while `pull` can't build its extension unattended.
- Vision models (`lfm3-vl-2b`, `unlimited-svg`) are served as text models but listed apart
  from them in the README and `docs/models.md`: they are made to understand pictures.
- A group is named for its purpose: `fine-tuning` was `base` for a few hours, which read as
  if `qwen3-tts-base`, a model for serving, belonged in it.

## The fine-tuning checkpoints (2026-12-29)

Three more base checkpoints joined `fine-tuning`, each downloaded, measured alone and deleted
again; the service was stopped for 84 seconds and for three and a half minutes.

| Model | Needs | `memory_gib` | Request |
| --- | --- | --- | --- |
| `flux-2-klein-base-4b` | 22.3 GiB | 25 | an image in 10.3 s, an edit in 13.6 s: 4 steps, no guidance |
| `flux-2-klein-base-9b` | 39.2 GiB | 44 | an image in 20.8 s, an edit in 27.2 s: 4 steps, no guidance |
| `krea-2-raw` | 34.8 GiB | 39 | an image in 194 s: 28 steps, guidance 5.5; the edit refused |

- The two FLUX.2 ones ran like their distilled siblings, which is wrong for them: `flux_klein`
  0.1.0 reads `is_distilled` from `model_index.json` and takes true when it is missing, and
  these repositories leave it out. A request's `guidance_scale` is then ignored. FLUX.3 Image
  Klein Base (50 steps, guidance 3.5) and Krea 2 Raw are sampled as base models. This wants a
  fix in the extension; nothing in the stack can override it.

## Contexts of the two new 1M models (2026-12-29)

Measured alone on the GPU, the service stopped for 91 seconds:

| Entry | Context | Needs | `memory_gib` | Memory left to the machine, loaded |
| --- | ---: | --- | --- | --- |
| `muse-glimmer-1.5-30b` | 524,288 | 20.7 GiB | 26 | 82 GiB |
| `muse-glimmer-1.5-30b-1m` | 1,048,576 | 22.6 GiB | 28 | 79 GiB |
| `hy4.1-flash` | 262,144 | 97.4 GiB and 3.8 to fill | 108 | 5.1 GiB, 1.4 once full |
| `hy4.1-flash` at 524,288, not kept | 524,288 | 98.9 GiB and 7.5 to fill | 113 | 5.5 GiB, none once full |

- `muse-glimmer-1.5-30b` follows the rule of the other 1M models: 524,288 tokens under its
  name, and `muse-glimmer-1.5-30b-1m` with all of them, both from the one download. It
  reserves its context at load, 1.9 GiB for the second half.
- `hy4.1-flash` goes from 131,072 to 262,144 tokens, the user's choice, and has no `-1m`
  entry. Its state is mapped as a conversation fills it, 1.9 GiB per 131,072 tokens, and the
  weights leave the machine 5 to 7 GiB: 262,144 tokens fit the 112 GiB budget and leave about
  1.4 GiB once full, and 524,288 don't fit it. It was 107 GiB at 131,072 tokens.

## Limits

- `fish-drama-3`'s voices weren't read: it spoke in the first voice it lists, and the example
  gives it no `capabilities.voices`.
- `fish-drama-3`'s `memory_gib` was 44, its size once loaded, until 2026-12-31. While it loads,
  the whole file stays mapped (36 GiB) beside the GPU's copy (41), and beside a loaded
  `qwen4-35b` it stopped after 25 GiB and held the machine under memory pressure, twice. Alone
  it loaded in 45 s, beside `flux-3-image-klein` (25 GiB) in 16 s with its files cached, and
  `qwen4-35b` loads beside it once it is up. llama-swap takes one figure per model, so it is 84
  now. `measure` didn't count the mapped file; it does since
  [MG-025](MG-025-measure-what-loading-takes.md).
- `measure` only loads decision models: it has no request for them.
- The first readings, on 2026-12-28, were taken while the service was answering chat requests
  from another machine, which they slowed down; the figures in the example are from the runs
  with the service stopped. Test beside a service only when it is idle, and read its log for
  requests in flight, not only `/running`.
- Six models wait for their extension: `granite` (`granite-docling-v2-2b`,
  `granite-vision-5.0-4b`) and `vibevoice_asr` (`vibevoice-asr`, `dots-scribe`,
  `dots-scribe-mini`) need AOTriton, and `call_diarization` (`nemotron-3.5-transcribe`) the
  NeMo-Speech.cpp SDK. Both are built with Nix and loaded when Gufo serves, so they want a Gufo
  that Nix built (`gufo.runtime: native`), not the container. Transcription with speakers is
  the kind still missing.
- Gated repositories have terms to accept on each page. FLUX.2 Klein 9B and 9B-KV and Krea 2
  Turbo opened on 2026-12-28 and joined the example. FLUX.2 Klein Base 9B and Krea 2 Raw
  opened too and were left out: the slower, undistilled siblings of models the example has, 35
  GB each. FLUX.3 Image Klein Base opened later the same day and joined the example. An entry
  like `flux-2-klein-9b`'s or `krea-2-turbo`'s serves the two left out.
- `pull` can't build `privacy_filter` by itself.
