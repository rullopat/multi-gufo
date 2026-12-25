# Every model Gufo offers

What `gufo model list --registry` listed for Gufo 0.45.0 on 2026-12-24: 106 models.
Any of them can go in the stack: give its Gufo ID as `model`, and `multi-gufo pull` installs it,
with its extension first when that isn't built into Gufo.

- **Extension**: *built in* ships with Gufo; any other name is a reviewed extension that `pull`
  builds into the `gufo-extensions` volume before downloading the model.
- **Download**: what `gufo model install` fetches by default. *after install*: the extension
  works its files out when it's installed, so Gufo can't size them before.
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
  ghcr.io/gufo-org/toolboxes/gufo-runtime:0.45.0 gufo model list --registry
```

## Text

Chat and completions; many read images too. 49 models.

| Gufo ID | Model | Extension | Download | Memory loaded | Example |
| --- | --- | --- | --- | --- | --- |
| `deepseek41` | DeepSeek V4.1 Flash 1214, UD-IQ2_XXS, experts streamed into an in-memory cache | built in | 306.4 GB | 109 GiB (512k context), 111 GiB (1M) | `deepseek-v4.1-flash`, `deepseek-v4.1-flash-1m` |
| `deepseek41-1017` | DeepSeek V4.1 Flash 1017 (the earlier release), UD-IQ2_XXS | built in | 306.4 GB |  |  |
| `deepseek41-q2` | DeepSeek V4.1 Flash 1214, UD-Q2_K_XL | built in | 340.7 GB |  |  |
| `deepseek41-q4` | DeepSeek V4.1 Flash 1214, UD-Q4_K_XL | built in | 512.7 GB |  |  |
| `inkling-2-mini` | Inkling 2 Mini, Q4, images | built in | 18.6 GB | 52 GiB (512k context), 69 GiB (1M) | `inkling-2-mini`, `inkling-2-mini-1m` |
| `nemochonk-nano-95b-a7b-q4` | NemoChonk Nano 95B-A7B Preview (a Mistral 5 Nano preview), Q4, MTP drafting, images | built in | 60.3 GB | 74 GiB (512k context), 84 GiB (1M) | `mistral5-nano`, `mistral5-nano-1m` |
| `qwen27-q4` | Qwen3.8 27B, Q4 | built in | 19.7 GB | 53 GiB (256K context) | `qwen3.8-27b` |
| `qwen27-q8` | Qwen3.8 27B, Q8 | built in | 33.5 GB | 65 GiB (256K context) | `qwen3.8-27b-q8` |
| `flash-next-q4` | Qwen3.8 Flash-Next, Q4, images | built in | 112.6 GB | 109 GiB (256K context) | `flash-next` |
| `qwen4-35b-a3b-q4` | Qwen4 35B-A3B, Q4, DFlash2 drafting, images | built in | 37.4 GB | 56 GiB (512k context), 67 GiB (1M) | `qwen4-35b`, `qwen4-35b-1m` |
| `qwen4-35b-a3b-q8` | Qwen4 35B-A3B, Q8, DFlash2 drafting, images | built in | 63.4 GB | 69 GiB (512k context), 80 GiB (1M) | `qwen4-35b-q8`, `qwen4-35b-q8-1m` |
| `diffusiongemma-26b` | DiffusionGemma 26B-A4B, block-diffusion text model | `diffusion_gemma` | after install |  |  |
| `diffusiongemma-26b-a4b-it` | DiffusionGemma 26B-A4B, block-diffusion text model | `diffusion_gemma` | after install |  |  |
| `flash-next-iq` | Qwen3.8 Flash-Next, UD-IQ4_XS GGUF, images | `flash_next_iq` | after install |  |  |
| `flint` | Flint 40B MoE | `flint` | after install |  |  |
| `flint-40b` | Flint 40B MoE | `flint` | after install |  |  |
| `gemma-4-26B-A4B-it` | Gemma 4 26B-A4B, images, tools and reasoning | `gemma4` | after install |  |  |
| `gemma-4-31B-it` | Gemma 4 31B, images, tools and reasoning | `gemma4` | after install |  |  |
| `gemma-4-31B-it-qat` | Gemma 4 31B QAT, images, tools and reasoning | `gemma4` | after install |  |  |
| `granite-docling-v2-2b` | IBM Granite Docling V2 2B: documents to text | `granite` | 5.4 GB |  |  |
| `granite-vision-5.0-4b` | IBM Granite Vision 5.0 4B: images to text | `granite` | 8.0 GB |  |  |
| `Hy4 Flash` | Tencent Hy4 Flash, images, tools and reasoning | `hy4flash` | after install |  |  |
| `hy-memory-30b-a3b` | Tencent Hy-Memory 30B-A3B: writes and reconciles memories from text | `hymemory` | 60.1 GB |  |  |
| `Bienenelfe 1.1` | Aleph Alpha Bienenelfe 1.1, 75B-A3.44B MoE, 256K context | `kolibri1` | after install |  |  |
| `Kolibri 1.1` | Aleph Alpha Kolibri 1.1, 75B-A3.44B MoE, 256K context | `kolibri1` | after install |  |  |
| `d1-omni-2b` | d1-Omni 2B, images | `lfm3` | 2.5 GB |  |  |
| `lfm3-1.7b` | LFM3 1.7B | `lfm3` | 2.2 GB |  |  |
| `lfm3-vl-2b` | LFM3-VL 2B, images | `lfm3` | 2.6 GB |  |  |
| `Ling 3.2 Air` | inclusionAI Ling 3.2 Air, 124B-A5.1B, images, tools and reasoning | `ling32air` | after install |  |  |
| `medgemma-2-26B-A4B-it` | Google MedGemma 2 26B-A4B, text and images, BF16 | `medgemma` | after install |  |  |
| `medgemma-2-26B-A4B-it-Q8_0` | Google MedGemma 2 26B-A4B, text and images, Q8_0 | `medgemma` | after install |  |  |
| `Muse-Glimmer-1.5-30B-INT4` | Meta Muse Glimmer 1.5 30B, Meta's INT4 or Unsloth GGUF, DFlash2 drafting, images | `muse_glimmer` | after install |  |  |
| `muse-glimmer-1.5-30b` | Meta Muse Glimmer 1.5 30B, BF16, images | `muse_legacy` | 59.6 GB |  |  |
| `muse-glimmer-1.5-30b-int4-q4-k` | Meta Muse Glimmer 1.5 30B, INT4 Q4_K, DFlash2 drafting, images | `muse_legacy` | 19.3 GB |  |  |
| `muse-glimmer-1.5-30b-q8-0` | Meta Muse Glimmer 1.5 30B, Q8_0, DFlash2 drafting, images | `muse_legacy` | 34.7 GB |  |  |
| `muse-glimmer-1.5-30b-ud-q4-k-xl` | Meta Muse Glimmer 1.5 30B, UD-Q4_K_XL, DFlash2 drafting, images | `muse_legacy` | 19.3 GB |  |  |
| `muse-glimmer-30b` | Meta Muse-Glimmer-30B, BF16 | `muse_legacy` | 59.6 GB |  |  |
| `muse-glimmer-30b-gguf` | Meta Muse Glimmer 1.0 and 1.5 GGUF profiles kept from earlier releases | `muse_legacy` | after install |  |  |
| `muse-glimmer-30b-ud-q4-k-xl` | Meta Muse-Glimmer-30B, UD-Q4_K_XL, DFlash drafting, images | `muse_legacy` | 18.9 GB |  |  |
| `muse-glimmer-30b-ud-q6-k-xl` | Meta Muse-Glimmer-30B, UD-Q6_K_XL, DFlash drafting, images | `muse_legacy` | 29.3 GB |  |  |
| `nemotron-3.5-bolt` | NVIDIA Nemotron 3.5 Bolt 74B-A9B, LiLiCorr drafting, images | `nemotron` | 24.8 GB |  |  |
| `nemotron-3.5-bolt-e4b` | NVIDIA Nemotron 3.5 Bolt E4B, text and images | `nemotron_e4b` | after install |  |  |
| `flash-next-exl3-2bpw` | Qwen3.8 Flash-Next, EXL3 2.05 bpw | `qwen38_flash_next_exl3` | 63.6 GB |  |  |
| `flash-next-exl3-3bpw` | Qwen3.8 Flash-Next, EXL3 3.05 bpw | `qwen38_flash_next_exl3` | 85.9 GB |  |  |
| `flash-next-exl3-4bpw` | Qwen3.8 Flash-Next, EXL3 4.05 bpw | `qwen38_flash_next_exl3` | 108.3 GB |  |  |
| `flash-next-flavors` | Qwen3.8 Flash-Next builds Gufo core rejects: pruned 256-expert coders and IQ1_M to Q5_1 requantizations | `qwen38_flash_next_flavors` | after install |  |  |
| `qwen4moe-flavors` | Qwen4 35B-A3B builds: the AtomicChat IQ ladder and others | `qwen4moe_flavors` | after install |  |  |
| `qwen35moe` | Qwen3.6 35B-A3B and Ornith 1.5 122B, MTP and DFlash2 drafting | `strycast_qwen35moe` | after install |  |  |
| `unlimited-svg` | Baidu Unlimited-SVG: an image in, editable SVG out | `unlimited_svg` | 6.7 GB |  |  |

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
| `qwen3-vl-embedding-8b` | Qwen3-VL-Embedding 8B, text and images, BF16 | `qwen3_vl_retrieval` | 16.3 GB |  |  |
| `qwen3-vl-embedding-8b-q8` | Qwen3-VL-Embedding 8B, text and images, text trunk in Q8 | `qwen3_vl_retrieval` | 16.3 GB |  |  |

## Reranking

Scores documents against a query. 7 models.

| Gufo ID | Model | Extension | Download | Memory loaded | Example |
| --- | --- | --- | --- | --- | --- |
| `qwen3-reranker-0.6b` | Qwen3-Reranker 0.6B, BF16 | built in | 1.2 GB | 2 GiB | `qwen3-reranker-0.6b` |
| `qwen3-reranker-4b` | Qwen3-Reranker 4B, BF16 | `qwen3_reranker_4b` | 8.1 GB |  |  |
| `qwen3-reranker-8b` | Qwen3-Reranker 8B, BF16 | `qwen3_reranker_8b` | 16.4 GB |  |  |
| `qwen3-reranker-8b-q8` | Qwen3-Reranker-8B, from the BF16 safetensors | `qwen3_reranker_8b` | after install |  |  |
| `qwen3-reranker-0.6b-q8_0` | Qwen3-Reranker 0.6B, Q8_0 GGUF | `qwen3_reranker_q8` | 0.6 GB |  |  |
| `qwen3-vl-reranker-8b` | Qwen3-VL-Reranker 8B, text and images, BF16 | `qwen3_vl_retrieval` | 17.6 GB |  |  |
| `qwen3-vl-reranker-8b-q8` | Qwen3-VL-Reranker 8B, text and images, text trunk in Q8 | `qwen3_vl_retrieval` | 17.6 GB |  |  |

## Transcription

Speech to text. 6 models.

| Gufo ID | Model | Extension | Download | Memory loaded | Example |
| --- | --- | --- | --- | --- | --- |
| `qwen3-asr` | Qwen3-ASR 1.7B | built in | 4.7 GB | 8 GiB | `qwen3-asr` |
| `nemotron-3.5-transcribe` | NVIDIA Nemotron 3.5 Transcribe 30B-A4B: speakers, word times, overlapping speech | `call_diarization` | 22.0 GB |  |  |
| `cohere-transcribe-2` | Cohere Transcribe 2 (2B), 14 languages, on the NPU | `cohere_transcribe` | 4.3 GB |  |  |
| `lfm3-audio-2b` | LFM3-Audio 2B: transcription and speech in one model | `lfm3` | 2.4 GB |  |  |
| `nemotron-3.5-asr` | NVIDIA Nemotron 3.5 ASR Streaming 0.6B | `nemotron_asr` | 2.6 GB |  |  |
| `nemotron-3.5-asr-streaming-0.6b` | NVIDIA Nemotron 3.5 ASR Streaming 0.6B, 40 languages, uploads and live audio | `nemotron_asr` | after install |  |  |

## Speech

Text to speech. 5 models.

| Gufo ID | Model | Extension | Download | Memory loaded | Example |
| --- | --- | --- | --- | --- | --- |
| `qwen3-tts` | Qwen3-TTS 1.7B Base: voices cloned per request | built in | 4.5 GB | 9 GiB | `qwen3-tts-base` |
| `fish-drama-3` | Fish Audio Drama-3, 35B MoE (3B active), speech and voice cloning | `fish_drama3` | after install |  |  |
| `omnivoice` | k2-fsa OmniVoice: multilingual, voice design and cloning | `omnivoice` | 3.3 GB |  |  |
| `voxcpm2` | OpenBMB VoxCPM2: multilingual 48 kHz speech, voice design and cloning | `voxcpm` | 5.0 GB |  |  |
| `voxcpm2-q8` | OpenBMB VoxCPM2, Q8_0 GGUF | `voxcpm` | 3.0 GB |  |  |

Gufo also serves Qwen3-TTS's CustomVoice (nine named voices) and VoiceDesign (a voice
described in words) checkpoints, but doesn't install them: the example gives each as a path
with a Hugging Face `source`, which `multi-gufo pull` downloads (4.5 GB, 7 GiB loaded):
`qwen3-tts-customvoice` and `qwen3-tts-voicedesign`.

## Images

Generation and edits. 11 models.

| Gufo ID | Model | Extension | Download | Memory loaded | Example |
| --- | --- | --- | --- | --- | --- |
| `qwen-image-2.1` | Qwen-Image 2.1: generation and edits | built in | 33.1 GB | 37 GiB | `qwen-image-2.1` |
| `qwen-image-2.1-turbo` | Qwen-Image 2.1 Turbo: generation and edits, fewer steps | built in | 32.5 GB | 36 GiB | `qwen-image-2.1-turbo` |
| `flux-2-klein-4b` | FLUX.2 Klein 4B, text-to-image, img2img and multi-reference edits | `flux_klein` | after install |  |  |
| `flux-2-klein-9b` | FLUX.2 Klein 9B | `flux_klein` | after install |  |  |
| `flux-2-klein-9b-kv` | FLUX.2 Klein 9B-KV | `flux_klein` | after install |  |  |
| `flux-2-klein-base-4b` | FLUX.2 Klein Base 4B | `flux_klein` | after install |  |  |
| `flux-2-klein-base-9b` | FLUX.2 Klein Base 9B | `flux_klein` | after install |  |  |
| `flux-3-image-klein` | FLUX.3 Image Klein 5.6B | `flux_klein` | after install |  |  |
| `flux-3-image-klein-base` | FLUX.3 Image Klein Base 5.6B | `flux_klein` | after install |  |  |
| `krea-2-raw` | Krea 2 Raw 16B, text-to-image and img2img | `krea2` | after install |  |  |
| `krea-2-turbo` | Krea 2 Turbo 16B, text-to-image and img2img | `krea2` | after install |  |  |

## Video

Video generation. 1 models.

| Gufo ID | Model | Extension | Download | Memory loaded | Example |
| --- | --- | --- | --- | --- | --- |
| `minimax-h3` | MiniMax H3: video from text or an image, with sound | built in | 144.1 GB | 52 GiB | `minimax-h3` |

## Music

Songs, with lyrics. 2 models.

| Gufo ID | Model | Extension | Download | Memory loaded | Example |
| --- | --- | --- | --- | --- | --- |
| `yue2-3b` | YuE2 3B with the listening decoder | built in | 7.8 GB | 12 GiB | `yue2-3b` |
| `yue2-3b-legacy` | YuE2 3B with the decoder of the published WildSongBench scores | built in | 7.8 GB |  |  |

## Decisions and analysis

Verdicts, classifications, and readouts of a model's internals. 17 models.

| Gufo ID | Model | Extension | Download | Memory loaded | Example |
| --- | --- | --- | --- | --- | --- |
| `gemma-scope-2-270m-it` | Gemma 3 270M IT with Gemma Scope 2 sparse autoencoders (test size) | `gemmascope` | 0.7 GB |  |  |
| `gemma-scope-2-27b-it` | Gemma 3 27B IT with Gemma Scope 2 sparse autoencoders | `gemmascope` | 56.3 GB |  |  |
| `muse-glimmer-30b-jlens` | Jacobian lens of Meta Muse-Glimmer-30B: the tokens each layer is poised to say | `muse_legacy` | 64.1 GB |  |  |
| `pplx-decider-flash-v1.3` | Perplexity pplx-decider-flash v1.3: yes/no, choice and score questions | `pplx_decider` | 7.0 GB |  |  |
| `pplx-decider-v1.3` | Perplexity pplx-decider v1.3 (27B): yes/no, choice and score questions | `pplx_decider` | 32.6 GB |  |  |
| `privacy-filter` | OpenAI Privacy Filter: finds and redacts personal data and secrets | `privacy_filter` | 2.8 GB |  |  |
| `qwen3.8-27b-jlens` | Jacobian-lens readout for Qwen3.8 27B: per-layer next-token predictions | `qwen38_jlens` | after install |  |  |
| `qwen38-27b-jlens-q4` | Qwen3.8 27B, Q4, with the eyes-ml Jacobian lens | `qwen38_jlens` | 21.0 GB |  |  |
| `qwen38-27b-jlens-q8` | Qwen3.8 27B, Q8, with the eyes-ml Jacobian lens | `qwen38_jlens` | 34.8 GB |  |  |
| `qwen3-4b-saferl` | Qwen3-4B-SafeRL: safety-aligned completions, through the decision route | `qwen3_guard` | 8.1 GB |  |  |
| `qwen3guard-gen-0.6b` | Qwen3Guard-Gen 0.6B: Safe, Unsafe or Controversial, with categories | `qwen3_guard` | 1.5 GB |  |  |
| `qwen3guard-gen-4b` | Qwen3Guard-Gen 4B: Safe, Unsafe or Controversial, with categories | `qwen3_guard` | 8.8 GB | 10 GiB | `qwen3guard-gen-4b` |
| `qwen3guard-gen-8b` | Qwen3Guard-Gen 8B: Safe, Unsafe or Controversial, with categories | `qwen3_guard` | 16.4 GB |  |  |
| `qwen3guard-stream-0.6b` | Qwen3Guard-Stream 0.6B: moderates a reply as it's written, on the NPU | `qwen3_guard` | 1.2 GB |  |  |
| `qwen3guard-stream-4b` | Qwen3Guard-Stream 4B: moderates a reply as it's written | `qwen3_guard` | 8.1 GB |  |  |
| `qwen3guard-stream-8b` | Qwen3Guard-Stream 8B: moderates a reply as it's written | `qwen3_guard` | 15.2 GB |  |  |
| `reax-1.4` | REAX-1.4 decision ensemble (Utopia, Karpo, D3-Ultra) | `reax` | 135.3 GB |  |  |

## Not yet for this Gufo

These extensions have no reviewed release for Gufo 0.45.0's extension API, so their models
aren't listed above. Two would add kinds no model above serves: upscaling and 3D.

| Extension | What it serves |
| --- | --- |
| `ace_step` | ACE-Step 1.5 XL music generation |
| `clef2` | Cloudflare's Clef-2 decision model |
| `ming_image` | inclusionAI Ming-Image-0.2-Design text to image |
| `nemochonk_exl3` | NemoChonk Nano 95B-A7B in EXL3 (2.18 to 3.16 bpw), MTP, vision and LoRAs |
| `upscale` | Real-ESRGAN x2 and x4 image and video upscaling |
| `vibevoice_asr` | Microsoft VibeVoice-ASR: speaker-attributed, timestamped transcription |
