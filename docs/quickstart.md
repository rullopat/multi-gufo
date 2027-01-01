# Quick start

From a fresh Strix Halo machine to models answering on one address. You choose which models
to install: each one is a separate download, from 1.2 GB to 144 GB.

The commands assume a 128 GiB Strix Halo running Linux. On anything else, the host setup and
the memory numbers in the example are wrong.

## 1. Set up the host

Gufo needs the kernel, firmware, BIOS and permissions set up as gufo-org/toolboxes
[`docs/host-configuration.md`](https://github.com/gufo-org/toolboxes/blob/main/docs/host-configuration.md)
says. The repository's script does the parts that are files and groups, and checks the rest:

```sh
git clone https://github.com/rullopat/multi-gufo && cd multi-gufo
sudo scripts/strix-halo-host.sh apply   # unlimited locked memory; you in video and render
```

Then, by hand:

- **BIOS:** set the GPU memory (UMA frame buffer) to its minimum, 512 MiB (1 GiB on some
  BIOSes).
- **Kernel options:** add `amdgpu.gttsize=126976 ttm.pages_limit=32505856` to your bootloader's
  command line.
- **Versions:** kernel 6.18.4 or later; linux-firmware 20260110 or later, not 20251125.

Reboot, then check everything:

```sh
scripts/strix-halo-host.sh check        # prints each item; exits 1 if one fails
```

## 2. Install Podman, multi-gufo and llama-swap

Gufo runs in its `gufo-runtime` container under rootless Podman, which needs the `crun`
runtime:

```sh
podman info --format '{{.Host.OCIRuntime.Name}}'   # must print crun
```

multi-gufo needs Go 1.26 or later to build:

```sh
go install github.com/rullopat/multi-gufo/cmd/multi-gufo@latest   # into ~/go/bin
```

or, in the clone, `go build -o ~/.local/bin/multi-gufo ./cmd/multi-gufo`. Make sure the
directory is on your `PATH`.

[llama-swap](https://github.com/mostlygeek/llama-swap) is the proxy in front of the models.
Install the release multi-gufo is tested with (CI checks every change against it), and check its
checksum:

```sh
v=287
cd "$(mktemp -d)"
curl -fsSLO "https://github.com/mostlygeek/llama-swap/releases/download/v$v/llama-swap_${v}_linux_amd64.tar.gz"
curl -fsSLO "https://github.com/mostlygeek/llama-swap/releases/download/v$v/llama-swap_${v}_checksums.txt"
grep " llama-swap_${v}_linux_amd64.tar.gz\$" "llama-swap_${v}_checksums.txt" | sha256sum -c -
tar -xzf "llama-swap_${v}_linux_amd64.tar.gz" llama-swap
install -m 755 llama-swap ~/.local/bin/
```

## 3. Write your stack

The stack file lists the models you might serve. Start from the example:

```sh
cd ~/multi-gufo       # or wherever you keep it
cp examples/strix-halo.yaml multi-gufo.yaml
multi-gufo validate   # checks it and shows what each model uses
```

Its default models are one of each of
[Gufo's types](https://github.com/gufo-org/gufo/blob/main/docs/models/README.md#choose-a-model):
a text model of each class, a companion for each task and a studio model for each kind of
media but 3D, which no model serves yet. Qwen3-TTS comes as its three checkpoints, since each
does one thing: named voices, a voice described, a voice cloned. Each is named after itself, and the
alias in brackets says what it is for; requests and commands take either:

| Type | Name | What it is | Download | Memory loaded |
| --- | --- | --- | --- | --- |
| Medium MoE | `qwen4-35b` (`chat`) | Qwen4 35B-A3B, text and images, 524,288-token context | 37.8 GB | 56 GiB |
| Small | `lfm3-1.7b` | LFM3 1.7B, a small text model | 2.2 GB | 7 GiB |
| Medium dense | `qwen3.8-27b` | Qwen3.8 27B, dense, text and images, 262,144-token context | 19.7 GB | 59 GiB |
| Large MoE | `mistral5-nano` | Mistral 5 Nano 95B-A7B Preview, text and images, 524,288-token context | 60.3 GB | 79 GiB |
| Frontier | `deepseek-v4.1-flash` | DeepSeek V4.1 Flash, experts streamed from the SSD, 524,288-token context | 306.4 GB | 108 GiB |
| Embedding | `embeddinggemma-2` (`embed`) | EmbeddingGemma 2, embeddings | 1.5 GB | 2 GiB |
| Reranking | `qwen3-reranker-0.6b` (`rerank`) | Qwen3-Reranker 0.6B, reranking | 1.2 GB | 2 GiB |
| Speech to text | `qwen3-asr` (`transcribe`) | Qwen3-ASR 1.7B, speech to text | 4.7 GB | 8 GiB |
| Text to speech | `qwen3-tts-customvoice` (`speech`) | Qwen3-TTS CustomVoice, text to speech, nine named voices | 4.5 GB | 8 GiB |
| Text to speech | `qwen3-tts-voicedesign` (`speech-design`) | Qwen3-TTS VoiceDesign, a voice described in the request's `instructions` | 4.5 GB | 9 GiB |
| Text to speech | `qwen3-tts-base` (`speech-clone`) | Qwen3-TTS Base, a voice cloned from a recording sent with each request | 4.5 GB | 9 GiB |
| Decision | `clef-2` (`decide`) | Cloudflare Clef-2, yes/no, choice and score questions over text, JSON or pictures, with a probability for each option | 33.9 GB | 30 GiB |
| Image | `qwen-image-2.1-turbo` (`image`) | Qwen-Image 2.1 Turbo, images and edits | 32.5 GB | 43 GiB |
| Video | `minimax-h3` (`video`) | MiniMax H3, video | 144.1 GB | 52 GiB |
| Music | `yue2-3b` (`music`) | YuE2 3B, songs from a style and lyrics | 7.8 GB | 13 GiB |

They take about 666 GB of disk, 306 of them `deepseek-v4.1-flash`, and the example lists more
(step 4). Only 112 GiB can be loaded at once, so the larger ones run nearly alone: llama-swap
unloads the other models to load them, and loads those again on their next request. You
don't need all of them: the stack can list models you never install. Only installed models are served (step 5), so leave the file as it is and
choose in the next step. Delete a model from the file only if you want it gone for good.

Gufo offers about a hundred models: [every model](models.md) lists them by kind, with their
download size and, for those measured, the memory they take. To use one, add an entry like the
ones in the example with its Gufo ID as `model`; the [README](../README.md#the-stack-file)
explains every field.

## 4. Download the models you want

The example's models come in four groups (`groups` in the stack):

- `default`: the fifteen models above, one of each of Gufo's types, about 666 GB.
- `recommended`: `default` plus the most significant model of everything else Gufo serves on
  this machine, about 1,103 GB: every model made for serving that no other one here covers.
  The next two tables list them.
- `fine-tuning`: four checkpoints made to be trained further, which serve slowly, about
  107 GB (the third table below).
- `all`: every model in the example, about 1,517 GB: `recommended`, `fine-tuning`, the Q8
  variants, `flux-2-klein-9b`, `hy4.1-flash` and `privacy-filter`.

`recommended` adds four models that Gufo installs itself: a second medium MoE, the largest
Qwen, full-quality images and safety verdicts.

| Name | What it is | Download | Memory loaded |
| --- | --- | --- | --- |
| `inkling-2-mini` | Inkling 2 Mini 26B MoE, text and images, 524,288-token context | 18.6 GB | 59 GiB |
| `flash-next` | Qwen3.8 Flash-Next, the largest Qwen, text and images, 262,144-token context | 112.6 GB | 109 GiB |
| `qwen-image-2.1` (`image-full`) | Qwen-Image 2.1, 40 steps: slower than `qwen-image-2.1-turbo` and finer | 33.1 GB | 42 GiB |
| `qwen3guard-gen-4b` (`guard`) | Qwen3Guard-Gen 4B, safety verdicts on prompts and replies | 8.8 GB | 11 GiB |

It also adds what those can't do. Each of these comes from a Gufo extension, which `pull`
builds first (a minute or two each, once), as it does for `lfm3-1.7b` in
`default`. Two rows are only in `all`, as they say:

| Name | What it is | Download | Memory loaded |
| --- | --- | --- | --- |
| `qwen3-vl-embedding-8b` (`embed-image`) | Qwen3-VL-Embedding 8B, embeddings of text and pictures | 16.3 GB | 18 GiB |
| `qwen3-vl-reranker-8b` (`rerank-image`) | Qwen3-VL-Reranker 8B, reranking of text and pictures | 17.6 GB | 12 GiB |
| `nemotron-3.5-asr` (`transcribe-live`) | Nemotron 3.5 ASR Streaming, transcription as the audio arrives, 40 languages | 2.6 GB | 5 GiB |
| `voxcpm2` | VoxCPM2, 48 kHz speech in a voice described or cloned | 5.0 GB | 12 GiB |
| `omnivoice` | OmniVoice, speech in a voice from attributes or cloned (CC BY-NC) | 3.3 GB | 4 GiB |
| `fish-drama-3` | Fish Audio Drama-3, expressive speech with tags such as `[laughs]`; not beside a large model | 41.5 GB | 41 GiB, 84 to load |
| `lfm3-vl-2b` | LFM3-VL 2B, a small vision model: it describes pictures and answers questions about them | 2.6 GB | 7 GiB |
| `lfm3-audio-2b`, `lfm3-audio-2b-asr` | LFM3-Audio 2B, speech out and speech in from one download | 2.4 GB | 6 and 4 GiB |
| `d1-omni-2b` | d1-Omni 2B, decisions over text, pictures and audio | 2.5 GB | 4 GiB |
| `pplx-decider-flash-v1.3` | pplx-decider-flash v1.3, small and quick to load: yes/no, choice and score questions, and locate, which finds an answer's place in the text | 7.0 GB | 7 GiB |
| `pplx-decider-v1.3` | pplx-decider v1.3 (27B), the same questions, answered better and slower | 32.6 GB | 33 GiB |
| `unlimited-svg` (`svg`) | Unlimited-SVG, a vision model: a picture to SVG markup | 6.7 GB | 22 GiB |
| `flux-2-klein-4b` (`image-fast`) | FLUX.2 Klein 4B, an image in about 7 s, an edit in about 14 s | 16.0 GB | 27 GiB |
| `flux-2-klein-9b` | FLUX.2 Klein 9B, an image in about 12 s, more faithful than 4B (non-commercial, gated). In `all` only | 34.7 GB | 43 GiB |
| `flux-2-klein-9b-kv` | FLUX.2 Klein 9B-KV, the 9B with faster edits from reference pictures (non-commercial, gated) | 34.7 GB | 46 GiB |
| `flux-3-image-klein` | FLUX.3 Image Klein, images and edits (FLUX Kommunity License, gated) | 20.3 GB | 31 GiB |
| `krea-2-turbo` | Krea 2 Turbo, another image model, an image in about 27 s, takes LoRAs (gated) | 35.7 GB | 41 GiB |
| `muse-glimmer-1.5-30b` | Muse Glimmer 1.5 30B, dense, text and images, 524,288-token context | 17.8 GB | 21 GiB, 34 to load |
| `hy4.1-flash` | Tencent Hy4.1 Flash, a large MoE with its drafter, 262,144-token context; nothing else fits beside it. In `all` only | 171 GB | 110 GiB |

They were measured like the others (the decision models only loaded). Gufo doesn't download
`fish-drama-3` or the last seven itself: `pull` fetches them from Hugging Face, from the
`sources` the example gives. Four are gated repositories (`flux-2-klein-9b`,
`flux-2-klein-9b-kv`, `flux-3-image-klein`, `krea-2-turbo`): accept the terms on each one's
Hugging Face page, and set `HF_TOKEN` or run `hf auth login`. Without that, `pull` downloads
the rest and names those it couldn't.

`fine-tuning` holds four checkpoints, about 107 GB: image models above as they were before
distillation, published to be trained further. They serve too, through the same extensions,
but take minutes an image. The two FLUX.2 ones don't yet: the extension takes them for
distilled models and samples them in 4 steps without guidance, which isn't how they make a
good picture. `pull` fetches all four from Hugging Face like their siblings, and all but
`flux-2-klein-base-4b` are gated, each with terms of its own to accept:

| Name | What it is | Download | Memory loaded |
| --- | --- | --- | --- |
| `flux-2-klein-base-4b` | FLUX.2 Klein Base 4B (Apache 2.0) | 16.0 GB | 25 GiB |
| `flux-2-klein-base-9b` | FLUX.2 Klein Base 9B (non-commercial, gated) | 34.7 GB | 44 GiB |
| `flux-3-image-klein-base` | FLUX.3 Image Klein Base, about 2.5 minutes an image (FLUX Kommunity License, gated) | 20.3 GB | 29 GiB |
| `krea-2-raw` | Krea 2 Raw, about 3 minutes an image (gated) | 35.7 GB | 39 GiB |

`all` adds what `recommended` leaves out for a reason. `flux-2-klein-9b`, above:
`flux-2-klein-9b-kv` makes an image as fast and an edit faster. `hy4.1-flash`, above too: it
takes the whole machine, which leaves it only a quarter of its context. `privacy-filter` (`redact`:
finds personal data in text, on the NPU; 2.8 GB), whose extension needs
[one command by hand](models.md#extensions-that-dont-build-in-gufos-container) before `pull`
can build it. And the Q8 variants of two text models:

| Name | What it is | Download | Memory loaded |
| --- | --- | --- | --- |
| `qwen4-35b-q8` | Qwen4 35B-A3B, Q8: a little better than `qwen4-35b`, about half as fast, 524,288-token context | 64.6 GB | 69 GiB |
| `qwen3.8-27b-q8` | Qwen3.8 27B, Q8 | 33.5 GB | 65 GiB |

Six models with a 1,048,576-token context are in the example twice: under the names
above with half of it, which leaves room for other models (`qwen4-35b` fits beside a video), and
with all of it as `qwen4-35b-1m` (67 GiB), `inkling-2-mini-1m` (75), `mistral5-nano-1m` (94),
`deepseek-v4.1-flash-1m` (112, so it runs alone), `muse-glimmer-1.5-30b-1m` (35) and `qwen4-35b-q8-1m` (80).
Both use the same download. `hy4.1-flash` could hold as many tokens, but its weights leave the
machine about 5 GiB, and its 262,144-token context takes all but 1.4 GiB of that once a
conversation fills it, so that is the most it gets. The
client chooses by name (`chat-1m` also works for `qwen4-35b-1m`), and a conversation that moves to the other name is read again from the
start, so start a very long one in the `-1m` model.

Pull a group, or models by name:

```sh
multi-gufo pull -n              # prints what it would run for the default group
multi-gufo pull                 # downloads the default group
multi-gufo pull recommended     # or another group (all, fine-tuning)
multi-gufo pull chat embed      # or just those two
```

Models go to
`~/.local/share/gufo/models` (`gufo.models_dir` in the stack), and every file is checked
against its pinned hash. Two Qwen3-TTS checkpoints, `qwen3-tts-customvoice` and `qwen3-tts-voicedesign`, aren't
installed by Gufo: `pull` downloads them from Hugging Face into the same folder, at the path
their `model` gives, and checks them the same way. Running it again skips what's already there. Set `HF_TOKEN` to a
Hugging Face token to raise their rate limits; of the example's models only the seven gated
ones need one. If a model comes from a Gufo extension that isn't built in, `pull` installs the
extension first.

Add another model any time: `multi-gufo pull image`, then step 5 again.

To go back to a smaller set after trying more, `keep` deletes the installed models that aren't
the ones you name, after listing them with their sizes and asking:

```sh
multi-gufo keep -n default      # lists what would be deleted, and deletes nothing
multi-gufo keep default         # deletes it once you answer y; then step 5 again
```

It deletes only what `pull` installed and can install again: a model you gave as a path with
no `source` stays, and so do models in Gufo's store that the stack doesn't list.

Most text models with a long context keep their conversations on disk, in a prompt cache that
grows up to `cache.disk_gib` (32 GiB for `qwen4-35b`) and stays when its model is deleted. `clear` deletes those, or the caches of the models you name:

```sh
multi-gufo clear -n -unused     # caches no installed model owns: lists them, deletes nothing
multi-gufo clear -unused        # deletes them once you answer y
multi-gufo clear flash-next     # or one model's cache; unload the model first
```

## 5. Generate llama-swap's configuration

```sh
multi-gufo gen
```

It writes `llama-swap.yaml` with the models you've installed, and names the ones it left out:

```text
multi-gufo: 3 of 51 models are installed; left out until pulled: d1-omni-2b, deepseek-v4.1-flash, deepseek-v4.1-flash-1m, fish-drama-3, flash-next, …
```

`llama_swap.preload` in the stack loads `qwen4-35b` at startup; a preload that isn't installed is
dropped with a warning.

**Optional: measure.** The example's memory numbers were measured on a 128 GiB Strix Halo. To
measure your own, before starting the service (it needs the GPU to itself):

```sh
multi-gufo measure -write   # loads each installed model alone; writes memory_gib and gpu_queues
multi-gufo gen
```

`multi-gufo sets` shows which of your models llama-swap may keep loaded together and which
never are, from those numbers. `multi-gufo measure -sets -n 10` loads the ten tightest sets
together and reports any that take more than the machine allows.

## 6. Run it as a service

```sh
multi-gufo service -install          # writes ~/.config/systemd/user/multi-gufo.service
systemctl --user start multi-gufo
loginctl enable-linger               # start it at boot, without logging in
```

llama-swap now listens on `127.0.0.1:9931` and starts each model on its first request. It
watches `llama-swap.yaml`, so a later `multi-gufo gen` takes effect without a restart. Its log,
and every model's, is in `journalctl --user -u multi-gufo`.

## 7. Check it

```sh
curl -s 127.0.0.1:9931/v1/models | python3 -m json.tool | head -40
curl -s 127.0.0.1:9931/v1/chat/completions -H 'Content-Type: application/json' \
  -d '{"model": "qwen4-35b", "messages": [{"role": "user", "content": "What is 17 × 23?"}]}'
```

The first request loads the model, which takes from a few seconds to a minute; the request
waits for it.

llama-swap's web UI is at `http://127.0.0.1:9931/ui/`: it shows what is loaded, unloads models,
has a playground to try them, and lists the latest requests and the logs.

## 8. Connect your apps

```sh
multi-gufo clients -o clients.md
```

`clients.md` tells whoever configures a client the base URL, each model's name, and the route
for each kind of model. Point OpenAI-compatible apps at `http://127.0.0.1:9931/v1`.

An app that needs a text model of some size, not one in particular, can ask for
`at-least-small`, `at-least-medium` or `at-least-large`: a loaded model that is large enough
answers, instead of being unloaded for another. The stack's `classes` say which models are which.

Gufo has no authentication, so the stack listens on localhost only. To reach it from another
machine, forward the port over a private network such as Tailscale
(`tailscale serve --bg --tcp 9931 tcp://127.0.0.1:9931`), or set llama-swap's `apiKeys`
before listening anywhere else.

## Later

| To | Run |
| --- | --- |
| Add a model | `multi-gufo pull NAME`, then `multi-gufo gen` |
| Stop serving a model | Delete it from the stack, then `multi-gufo gen`; its files stay in the store |
| Move to a new Gufo release | Change `gufo.image` in the stack, then `multi-gufo pull -update` and `multi-gufo gen` |
| See what's loaded | `curl 127.0.0.1:9931/running`, or open `http://127.0.0.1:9931/ui/` |
| Unload everything | `curl 127.0.0.1:9931/unload` |
| Find out why a model won't load | `journalctl --user -u multi-gufo -e` |
