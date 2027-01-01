# Every model Gufo offers

What `gufo model list --registry` listed for Gufo 0.46.0 on 2026-12-31: 114 entries.

- **80 are models Gufo downloads.** Give the Gufo ID as `model`, and `multi-gufo pull` installs
  it, with its extension first when that isn't built into Gufo.
- **34 only name what an extension serves**: Gufo has no files to download for them, and they
  leave the listing once their extension is installed. Their Download column says *by hand*:
  the extension's README names the weights. The stack takes such a model as a path, with the
  `sources` to fill it from and the `extension` that serves it, and `pull` fetches the files
  and builds the extension: the example has twelve, `hy4.1-flash` among them.

The columns:

- **Extension**: *built in* ships with Gufo; any other name is a reviewed extension that `pull`
  builds into the `gufo-extensions` volume before downloading the model. Four of the sixteen
  tried here don't build there: see [the end of this page](#extensions-that-dont-build-in-gufos-container).
- **Download**: what `gufo model install` fetches by default, or *by hand*; for the by-hand
  models in the example, with the size of the files its `sources` take.
- **Memory loaded**: measured on a 128 GiB Strix Halo with `multi-gufo measure`, for the models
  served there; text models at the context shown, one session. Blank: not measured. Memory
  depends on the context and sessions you set, so measure your own.
- **Example**: the name the model has in [`examples/strix-halo.yaml`](../examples/strix-halo.yaml).

Gufo doesn't publish a model's kind in its listing: the grouping below follows each extension's
description. The stack's `serve` for the built-in kinds is `llm`, `embedding`, `rerank`, `asr`,
`tts`, `image`, `video`, `audio-generation` and `decision`; an extension's README says which
`gufo serve` modality its models use, and what else they need.

For the current list, with your Gufo release and what's installed:

```sh
podman run --rm -e GUFO_MODELS_DIR=/models -v ~/.local/share/gufo/models:/models:ro \
  -v gufo-extensions:/home/gufo/.local/share/gufo/extensions \
  ghcr.io/gufo-org/toolboxes/gufo-runtime:0.46.0 gufo model list --registry
```

## Text

Chat and completions; many read images too. 46 models.

| Gufo ID | Model | Extension | Download | Memory loaded | Example |
| --- | --- | --- | --- | --- | --- |
| `deepseek41` | DeepSeek V4.1 Flash 1214, UD-IQ2_XXS, experts streamed into an in-memory cache | built in | 306.4 GB | 108 GiB (512k context), 112 GiB (1M) | `deepseek-v4.1-flash`, `deepseek-v4.1-flash-1m` |
| `deepseek41-1017` | DeepSeek V4.1 Flash 1017 (the earlier release), UD-IQ2_XXS | built in | 306.4 GB |  |  |
| `deepseek41-q2` | DeepSeek V4.1 Flash 1214, UD-Q2_K_XL | built in | 340.7 GB |  |  |
| `deepseek41-q4` | DeepSeek V4.1 Flash 1214, UD-Q4_K_XL | built in | 512.7 GB |  |  |
| `inkling-2-mini` | Inkling 2 Mini, Q4, images | built in | 18.6 GB | 59 GiB (512k context), 75 GiB (1M) | `inkling-2-mini`, `inkling-2-mini-1m` |
| `nemochonk-nano-95b-a7b-q4` | NemoChonk Nano 95B-A7B Preview (a Mistral 5 Nano preview), Q4, MTP drafting, images | built in | 60.3 GB | 79 GiB (512k context), 94 GiB (1M) | `mistral5-nano`, `mistral5-nano-1m` |
| `qwen27-q4` | Qwen3.8 27B, Q4 | built in | 19.7 GB | 59 GiB (256K context) | `qwen3.8-27b` |
| `qwen27-q8` | Qwen3.8 27B, Q8 | built in | 33.5 GB | 65 GiB (256K context) | `qwen3.8-27b-q8` |
| `flash-next-q4` | Qwen3.8 Flash-Next, Q4, images | built in | 112.6 GB | 109 GiB (256K context) | `flash-next` |
| `qwen4-35b-a3b-q4` | Qwen4 35B-A3B, Q4, DFlash2 drafting, images | built in | 37.8 GB | 56 GiB (512k context), 67 GiB (1M) | `qwen4-35b`, `qwen4-35b-1m` |
| `qwen4-35b-a3b-q8` | Qwen4 35B-A3B, Q8, DFlash2 drafting, images | built in | 64.6 GB | 69 GiB (512k context), 80 GiB (1M) | `qwen4-35b-q8`, `qwen4-35b-q8-1m` |
| `diffusiongemma-26b` | DiffusionGemma 26B-A4B, block-diffusion text model | `diffusion_gemma` | by hand |  |  |
| `diffusiongemma-26b-a4b-it` | DiffusionGemma 26B-A4B, block-diffusion text model | `diffusion_gemma` | by hand |  |  |
| `flash-next-iq` | Qwen3.8 Flash-Next, UD-IQ4_XS GGUF, images | `flash_next_iq` | by hand |  |  |
| `flint` | Flint 40B MoE | `flint` | by hand |  |  |
| `flint-40b` | Flint 40B MoE | `flint` | by hand |  |  |
| `gemma-4-26B-A4B-it` | Gemma 4 26B-A4B, images, tools and reasoning | `gemma4` | by hand |  |  |
| `gemma-4-31B-it` | Gemma 4 31B, images, tools and reasoning | `gemma4` | by hand |  |  |
| `gemma-4-31B-it-qat` | Gemma 4 31B QAT, images, tools and reasoning | `gemma4` | by hand |  |  |
| `Hy4 Flash` | Tencent Hy4 Flash, images, tools and reasoning | `hy4flash` | by hand |  |  |
| `Hy4.1 Flash` | Tencent Hy4.1 Flash: Hy4 Flash's architecture, retrained; images, tools and reasoning | `hy4flash` | by hand, 171 GB | 110 GiB | `hy4.1-flash` |
| `hy-memory-30b-a3b` | Tencent Hy-Memory 30B-A3B: writes and reconciles memories from text | `hymemory` | 60.1 GB |  |  |
| `Bienenelfe 1.1` | Aleph Alpha Bienenelfe 1.1, 75B-A3.44B MoE, 256K context | `kolibri1` | by hand |  |  |
| `Kolibri 1.1` | Aleph Alpha Kolibri 1.1, 75B-A3.44B MoE, 256K context | `kolibri1` | by hand |  |  |
| `d1-omni-2b` | d1-Omni 2B, images | `lfm3` | 2.5 GB | 4 GiB | `d1-omni-2b` |
| `lfm3-1.7b` | LFM3 1.7B | `lfm3` | 2.2 GB | 7 GiB | `lfm3-1.7b` |
| `Ling 3.2 Air` | inclusionAI Ling 3.2 Air, 124B-A5.1B, images, tools and reasoning | `ling32air` | by hand |  |  |
| `medgemma-2-26B-A4B-it` | Google MedGemma 2 26B-A4B, text and images, BF16 | `medgemma` | by hand |  |  |
| `medgemma-2-26B-A4B-it-Q8_0` | Google MedGemma 2 26B-A4B, text and images, Q8_0 | `medgemma` | by hand |  |  |
| `Muse-Glimmer-1.5-30B-INT4` | Meta Muse Glimmer 1.5 30B, Meta's INT4 or Unsloth GGUF, DFlash2 drafting, images | `muse_glimmer` | by hand, 17.8 GB | 21 GiB, 34 to load; 23 and 35 with its full context | `muse-glimmer-1.5-30b`, `muse-glimmer-1.5-30b-1m` |
| `muse-glimmer-1.5-30b` | Meta Muse Glimmer 1.5 30B, BF16, images | `muse_legacy` | 59.6 GB |  |  |
| `muse-glimmer-1.5-30b-int4-q4-k` | Meta Muse Glimmer 1.5 30B, INT4 Q4_K, DFlash2 drafting, images | `muse_legacy` | 19.3 GB |  |  |
| `muse-glimmer-1.5-30b-q8-0` | Meta Muse Glimmer 1.5 30B, Q8_0, DFlash2 drafting, images | `muse_legacy` | 34.7 GB |  |  |
| `muse-glimmer-1.5-30b-ud-q4-k-xl` | Meta Muse Glimmer 1.5 30B, UD-Q4_K_XL, DFlash2 drafting, images | `muse_legacy` | 19.3 GB |  |  |
| `muse-glimmer-30b` | Meta Muse-Glimmer-30B, BF16 | `muse_legacy` | 59.6 GB |  |  |
| `muse-glimmer-30b-gguf` | Meta Muse Glimmer 1.0 and 1.5 GGUF profiles kept from earlier releases | `muse_legacy` | by hand |  |  |
| `muse-glimmer-30b-ud-q4-k-xl` | Meta Muse-Glimmer-30B, UD-Q4_K_XL, DFlash drafting, images | `muse_legacy` | 18.9 GB |  |  |
| `muse-glimmer-30b-ud-q6-k-xl` | Meta Muse-Glimmer-30B, UD-Q6_K_XL, DFlash drafting, images | `muse_legacy` | 29.3 GB |  |  |
| `nemotron-3.5-bolt` | NVIDIA Nemotron 3.5 Bolt 74B-A9B, LiLiCorr drafting, images | `nemotron` | 24.8 GB |  |  |
| `nemotron-3.5-bolt-e4b` | NVIDIA Nemotron 3.5 Bolt E4B, text and images | `nemotron_e4b` | by hand |  |  |
| `flash-next-exl3-2bpw` | Qwen3.8 Flash-Next, EXL3 2.05 bpw | `qwen38_flash_next_exl3` | 63.6 GB |  |  |
| `flash-next-exl3-3bpw` | Qwen3.8 Flash-Next, EXL3 3.05 bpw | `qwen38_flash_next_exl3` | 85.9 GB |  |  |
| `flash-next-exl3-4bpw` | Qwen3.8 Flash-Next, EXL3 4.05 bpw | `qwen38_flash_next_exl3` | 108.3 GB |  |  |
| `flash-next-flavors` | Qwen3.8 Flash-Next builds Gufo core rejects: pruned 256-expert coders and IQ1_M to Q5_1 requantizations | `qwen38_flash_next_flavors` | by hand |  |  |
| `qwen4moe-flavors` | Qwen4 35B-A3B builds: the AtomicChat IQ ladder and others | `qwen4moe_flavors` | by hand |  |  |
| `qwen35moe` | Qwen3.6 35B-A3B and Ornith 1.5 122B, MTP and DFlash2 drafting | `strycast_qwen35moe` | by hand |  |  |

## Vision

Models made to understand what they see: a picture or a page in, text out. Gufo serves them
as text models (`serve: llm`), but they aren't for chat. 4 models.

| Gufo ID | Model | Extension | Download | Memory loaded | Example |
| --- | --- | --- | --- | --- | --- |
| `granite-docling-v2-2b` | IBM Granite Docling V2 2B: documents to text | `granite` | 5.4 GB |  |  |
| `granite-vision-5.0-4b` | IBM Granite Vision 5.0 4B: images to text | `granite` | 8.0 GB |  |  |
| `lfm3-vl-2b` | LFM3-VL 2B: pictures to text. The checkpoint reads video too, which Gufo's extension doesn't yet | `lfm3` | 2.6 GB | 7 GiB | `lfm3-vl-2b` |
| `unlimited-svg` | Baidu Unlimited-SVG: an image in, editable SVG out | `unlimited_svg` | 6.7 GB | 22 GiB | `unlimited-svg` |

## Embeddings

Vectors for search and memory. 8 models.

| Gufo ID | Model | Extension | Download | Memory loaded | Example |
| --- | --- | --- | --- | --- | --- |
| `embeddinggemma-2` | EmbeddingGemma 2 | built in | 1.5 GB | 2 GiB | `embeddinggemma-2` |
| `qwen3-embedding-0.6b` | Qwen3-Embedding 0.6B, BF16 | `qwen3_embedding` | 1.2 GB |  |  |
| `qwen3-embedding-0.6b-f16` | Qwen3-Embedding 0.6B, F16 GGUF | `qwen3_embedding` | 1.2 GB |  |  |
| `qwen3-embedding-0.6b-q8_0` | Qwen3-Embedding 0.6B, Q8_0 GGUF | `qwen3_embedding` | 0.6 GB |  |  |
| `qwen3-embedding-4b` | Qwen3-Embedding 4B, Q8_0 GGUF | `qwen3_embedding_4b` | 4.3 GB |  |  |
| `qwen3-embedding-8b` | Qwen3-Embedding 8B, Q8_0 GGUF | `qwen3_embedding_8b` | 8.0 GB |  |  |
| `qwen3-vl-embedding-8b` | Qwen3-VL-Embedding 8B, text and images, BF16 | `qwen3_vl_retrieval` | 16.3 GB | 18 GiB | `qwen3-vl-embedding-8b` |
| `qwen3-vl-embedding-8b-q8` | Qwen3-VL-Embedding 8B, text and images, text trunk in Q8 | `qwen3_vl_retrieval` | 16.3 GB |  |  |

## Reranking

Scores documents against a query. 7 models.

| Gufo ID | Model | Extension | Download | Memory loaded | Example |
| --- | --- | --- | --- | --- | --- |
| `qwen3-reranker-0.6b` | Qwen3-Reranker 0.6B, BF16 | built in | 1.2 GB | 2 GiB | `qwen3-reranker-0.6b` |
| `qwen3-reranker-4b` | Qwen3-Reranker 4B, BF16 | `qwen3_reranker_4b` | 8.1 GB |  |  |
| `qwen3-reranker-8b` | Qwen3-Reranker 8B, BF16 | `qwen3_reranker_8b` | 16.4 GB |  |  |
| `qwen3-reranker-8b-q8` | Qwen3-Reranker-8B, from the BF16 safetensors | `qwen3_reranker_8b` | by hand |  |  |
| `qwen3-reranker-0.6b-q8_0` | Qwen3-Reranker 0.6B, Q8_0 GGUF | `qwen3_reranker_q8` | 0.6 GB |  |  |
| `qwen3-vl-reranker-8b` | Qwen3-VL-Reranker 8B, text and images, BF16 | `qwen3_vl_retrieval` | 17.6 GB | 12 GiB | `qwen3-vl-reranker-8b` |
| `qwen3-vl-reranker-8b-q8` | Qwen3-VL-Reranker 8B, text and images, text trunk in Q8 | `qwen3_vl_retrieval` | 17.6 GB |  |  |

## Transcription

Speech to text. 9 models.

| Gufo ID | Model | Extension | Download | Memory loaded | Example |
| --- | --- | --- | --- | --- | --- |
| `qwen3-asr` | Qwen3-ASR 1.7B | built in | 4.7 GB | 8 GiB | `qwen3-asr` |
| `nemotron-3.5-transcribe` | NVIDIA Nemotron 3.5 Transcribe 30B-A4B: speakers, word times, overlapping speech | `call_diarization` | 22.0 GB |  |  |
| `cohere-transcribe-2` | Cohere Transcribe 2 (2B), 14 languages, on the NPU | `cohere_transcribe` | 4.3 GB |  |  |
| `lfm3-audio-2b` | LFM3-Audio 2B: transcription and speech in one model | `lfm3` | 2.4 GB | 6 GiB speaking, 4 GiB transcribing | `lfm3-audio-2b`, `lfm3-audio-2b-asr` |
| `nemotron-3.5-asr` | NVIDIA Nemotron 3.5 ASR Streaming 0.6B | `nemotron_asr` | 2.6 GB | 5 GiB | `nemotron-3.5-asr` |
| `nemotron-3.5-asr-streaming-0.6b` | NVIDIA Nemotron 3.5 ASR Streaming 0.6B, 40 languages, uploads and live audio | `nemotron_asr` | by hand |  |  |
| `dots-scribe` | dots.scribe 30B: speakers and timestamps as JSON segments | `vibevoice_asr` | 63.5 GB |  |  |
| `dots-scribe-mini` | dots.scribe-mini (Qwen3-ASR 1.7B architecture): speakers and timestamps as JSON segments | `vibevoice_asr` | 4.7 GB |  |  |
| `vibevoice-asr` | Microsoft VibeVoice-ASR: timestamped utterances with speaker labels | `vibevoice_asr` | 18.3 GB |  |  |

## Speech

Text to speech. 5 models.

| Gufo ID | Model | Extension | Download | Memory loaded | Example |
| --- | --- | --- | --- | --- | --- |
| `qwen3-tts` | Qwen3-TTS 1.7B Base: voices cloned per request | built in | 4.5 GB | 9 GiB | `qwen3-tts-base` |
| `fish-drama-3` | Fish Audio Drama-3, 35B MoE (3B active), speech and voice cloning | `fish_drama3` | by hand, 41.5 GB | 41 GiB, 84 to load | `fish-drama-3` |
| `omnivoice` | k2-fsa OmniVoice: multilingual, voice design and cloning | `omnivoice` | 3.3 GB | 4 GiB | `omnivoice` |
| `voxcpm2` | OpenBMB VoxCPM2: multilingual 48 kHz speech, voice design and cloning | `voxcpm` | 5.0 GB | 12 GiB | `voxcpm2` |
| `voxcpm2-q8` | OpenBMB VoxCPM2, Q8_0 GGUF | `voxcpm` | 3.0 GB |  |  |

Gufo also serves Qwen3-TTS's CustomVoice (nine named voices) and VoiceDesign (a voice
described in words) checkpoints, but doesn't install them: the example gives each as a path
with a Hugging Face `source`, which `multi-gufo pull` downloads (4.5 GB, 7 GiB loaded):
`qwen3-tts-customvoice` and `qwen3-tts-voicedesign`.

## Images

Generation and edits. 11 models.

| Gufo ID | Model | Extension | Download | Memory loaded | Example |
| --- | --- | --- | --- | --- | --- |
| `qwen-image-2.1` | Qwen-Image 2.1: generation and edits | built in | 33.1 GB | 42 GiB | `qwen-image-2.1` |
| `qwen-image-2.1-turbo` | Qwen-Image 2.1 Turbo: generation and edits, fewer steps | built in | 32.5 GB | 43 GiB | `qwen-image-2.1-turbo` |
| `flux-2-klein-4b` | FLUX.2 Klein 4B, text-to-image, img2img and multi-reference edits | `flux_klein` | by hand, 16.0 GB | 27 GiB | `flux-2-klein-4b` |
| `flux-2-klein-9b` | FLUX.2 Klein 9B | `flux_klein` | by hand, 34.7 GB | 43 GiB | `flux-2-klein-9b` |
| `flux-2-klein-9b-kv` | FLUX.2 Klein 9B-KV | `flux_klein` | by hand, 34.7 GB | 46 GiB | `flux-2-klein-9b-kv` |
| `flux-2-klein-base-4b` | FLUX.2 Klein Base 4B | `flux_klein` | by hand, 16.0 GB | 25 GiB | `flux-2-klein-base-4b` |
| `flux-2-klein-base-9b` | FLUX.2 Klein Base 9B | `flux_klein` | by hand, 34.7 GB | 44 GiB | `flux-2-klein-base-9b` |
| `flux-3-image-klein` | FLUX.3 Image Klein 5.6B | `flux_klein` | by hand, 20.3 GB | 31 GiB | `flux-3-image-klein` |
| `flux-3-image-klein-base` | FLUX.3 Image Klein Base 5.6B | `flux_klein` | by hand, 20.3 GB | 29 GiB | `flux-3-image-klein-base` |
| `krea-2-raw` | Krea 2 Raw 16B, text-to-image and img2img | `krea2` | by hand, 35.7 GB | 39 GiB | `krea-2-raw` |
| `krea-2-turbo` | Krea 2 Turbo 16B, text-to-image and img2img | `krea2` | by hand, 35.7 GB | 41 GiB | `krea-2-turbo` |

## Video

Video generation. 1 models.

| Gufo ID | Model | Extension | Download | Memory loaded | Example |
| --- | --- | --- | --- | --- | --- |
| `minimax-h3` | MiniMax H3: video from text or an image, with sound | built in | 144.1 GB | 52 GiB | `minimax-h3` |

## Music

Songs, with lyrics. 2 models.

| Gufo ID | Model | Extension | Download | Memory loaded | Example |
| --- | --- | --- | --- | --- | --- |
| `yue2-3b` | YuE2 3B with the listening decoder | built in | 7.8 GB | 13 GiB | `yue2-3b` |
| `yue2-3b-legacy` | YuE2 3B with the decoder of the published WildSongBench scores | built in | 7.8 GB |  |  |

## Decisions and analysis

Verdicts, classifications, and readouts of a model's internals. 21 models.

| Gufo ID | Model | Extension | Download | Memory loaded | Example |
| --- | --- | --- | --- | --- | --- |
| `clef-2-q4` | Cloudflare Clef-2: yes/no, choice and score questions over text, JSON or pictures, Q4 | built in | 33.9 GB | 30 GiB | `clef-2` |
| `clef-2-q8` | Cloudflare Clef-2, Q8: a little closer to the official model, faster from about 1,000 tokens | built in | 50.0 GB |  |  |
| `gemma-scope-2-270m-it` | Gemma 3 270M IT with Gemma Scope 2 sparse autoencoders (test size) | `gemmascope` | 0.7 GB |  |  |
| `gemma-scope-2-27b-it` | Gemma 3 27B IT with Gemma Scope 2 sparse autoencoders | `gemmascope` | 56.3 GB |  |  |
| `muse-glimmer-30b-jlens` | Jacobian lens of Meta Muse-Glimmer-30B: the tokens each layer is poised to say | `muse_legacy` | 64.1 GB |  |  |
| `pplx-decider-flash-v1.3` | Perplexity pplx-decider-flash v1.3: yes/no, choice and score questions | `pplx_decider` | 7.0 GB | 7 GiB | `pplx-decider-flash-v1.3` |
| `pplx-decider-flash-v1.3-int4` | Perplexity pplx-decider-flash v1.3, 4-bit feed-forward weights | `pplx_decider` | 6.2 GB |  |  |
| `pplx-decider-v1.3` | Perplexity pplx-decider v1.3 (27B): yes/no, choice and score questions | `pplx_decider` | 32.6 GB | 33 GiB | `pplx-decider-v1.3` |
| `pplx-decider-v1.3-int4` | Perplexity pplx-decider v1.3 (27B), 4-bit feed-forward weights | `pplx_decider` | 23.3 GB |  |  |
| `privacy-filter` | OpenAI Privacy Filter: finds and redacts personal data and secrets | `privacy_filter` | 2.8 GB | 3 GiB | `privacy-filter` |
| `qwen3.8-27b-jlens` | Jacobian-lens readout for Qwen3.8 27B: per-layer next-token predictions | `qwen38_jlens` | by hand |  |  |
| `qwen38-27b-jlens-q4` | Qwen3.8 27B, Q4, with the eyes-ml Jacobian lens | `qwen38_jlens` | 21.0 GB |  |  |
| `qwen38-27b-jlens-q8` | Qwen3.8 27B, Q8, with the eyes-ml Jacobian lens | `qwen38_jlens` | 34.8 GB |  |  |
| `qwen3-4b-saferl` | Qwen3-4B-SafeRL: safety-aligned completions, through the decision route | `qwen3_guard` | 8.1 GB |  |  |
| `qwen3guard-gen-0.6b` | Qwen3Guard-Gen 0.6B: Safe, Unsafe or Controversial, with categories | `qwen3_guard` | 1.5 GB |  |  |
| `qwen3guard-gen-4b` | Qwen3Guard-Gen 4B: Safe, Unsafe or Controversial, with categories | `qwen3_guard` | 8.8 GB | 11 GiB | `qwen3guard-gen-4b` |
| `qwen3guard-gen-8b` | Qwen3Guard-Gen 8B: Safe, Unsafe or Controversial, with categories | `qwen3_guard` | 16.4 GB |  |  |
| `qwen3guard-stream-0.6b` | Qwen3Guard-Stream 0.6B: moderates a reply as it's written, on the NPU | `qwen3_guard` | 1.2 GB |  |  |
| `qwen3guard-stream-4b` | Qwen3Guard-Stream 4B: moderates a reply as it's written | `qwen3_guard` | 8.1 GB |  |  |
| `qwen3guard-stream-8b` | Qwen3Guard-Stream 8B: moderates a reply as it's written | `qwen3_guard` | 15.2 GB |  |  |
| `reax-1.4` | REAX-1.4 decision ensemble (Utopia, Karpo, D3-Ultra) | `reax` | 135.3 GB |  |  |

## Not yet for this Gufo

These extensions have no reviewed release for Gufo 0.46.0's extension API, so their models
aren't listed above. Two would add a kind no model above serves: upscaling, and song audio to a
score. Nothing in the registry serves 3D.

| Extension | What it serves |
| --- | --- |
| `ace_step` | ACE-Step 1.5 XL music generation |
| `clef2` | Cloudflare's Clef-2 decision model, which Gufo now has built in as `clef_2` |
| `ideogram46` | Ideogram 4.6 dev text to image and edits |
| `ming_image` | inclusionAI Ming-Image-0.2-Design text to image |
| `nemochonk_exl3` | NemoChonk Nano 95B-A7B in EXL3 (2.18 to 3.16 bpw), MTP, vision and LoRAs |
| `sheetsage2` | SheetSage2, song audio to an editable ABC score |
| `upscale` | Real-ESRGAN x2 and x4 image and video upscaling |
| `whisper_turbo` | OpenAI Whisper large-v3-turbo speech recognition |

## Extensions that don't build in Gufo's container

`gufo extension install`, which `pull` runs in the `gufo-runtime` container, built 12 of the 16
extensions tried on 2026-12-28 with Gufo 0.45.0: `fish_drama3`, `flux_klein`, `hy4flash`,
`krea2`, `lfm3`, `muse_glimmer`, `nemotron_asr`, `omnivoice`, `pplx_decider`,
`qwen3_vl_retrieval`, `unlimited_svg` and `voxcpm`. All twelve built again with 0.46.0 on
2026-12-31, and so did `qwen3_guard` and, by the command below, `privacy_filter`. The other
extensions weren't tried.

These four stop at configure, because they need something the image doesn't ship:

| Extension | Models | What the build lacks |
| --- | --- | --- |
| `call_diarization` | `nemotron-3.5-transcribe` | The NeMo-Speech.cpp SDK |
| `granite` | `granite-docling-v2-2b`, `granite-vision-5.0-4b` | AOTriton, as the pkg-config module `granite-aotriton` |
| `privacy_filter` | `privacy-filter` | Its Rust crates, fetched beforehand: the tokenizer builds offline |
| `vibevoice_asr` | `vibevoice-asr`, `dots-scribe`, `dots-scribe-mini` | AOTriton, as the pkg-config module `granite-aotriton` |

The first, second and fourth need a library built with Nix, which the module then loads when
Gufo serves: their READMEs build it for a Gufo that Nix built too, and `pull` can't install
their models in the container.

`privacy_filter` needs only its crates at build time, and the image has the Cargo to fetch
them. Once, before `multi-gufo pull privacy-filter`:

```sh
podman run --rm --userns=keep-id:uid=1000,gid=1000 \
  -v gufo-extensions:/home/gufo/.local/share/gufo/extensions \
  ghcr.io/gufo-org/toolboxes/gufo-runtime:0.46.0 sh -ec '
    rust=$(ls -d /nix/store/*-rust-minimal-*/bin | head -1)
    git clone --quiet https://github.com/mecattaf/privacy-filter-gufo-extension /tmp/src
    git -C /tmp/src checkout --quiet 1ea2437492b12974413c81f253690cdaf6a86c92   # release 0.2.0
    RUSTC=$rust/rustc $rust/cargo fetch --locked \
      --manifest-path /tmp/src/src/privacy_filter/tokenizer-rs/Cargo.toml
    gufo extension install privacy_filter'
```

The crates land in the container's own home, so the fetch and the build share one container;
after `pull -update` moves the stack to another Gufo, run it again in place of the rebuild.
