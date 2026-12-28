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
v=286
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

Its default models, one of each kind. Each is named after itself, and the alias in brackets
says what it is for; requests and commands take either:

| Name | What it is | Download | Memory loaded |
| --- | --- | --- | --- |
| `qwen4-35b` (`chat`) | Qwen4 35B-A3B, text and images, 524,288-token context | 37.4 GB | 56 GiB |
| `embeddinggemma-2` (`embed`) | EmbeddingGemma 2, embeddings | 1.5 GB | 2 GiB |
| `qwen3-reranker-0.6b` (`rerank`) | Qwen3-Reranker 0.6B, reranking | 1.2 GB | 2 GiB |
| `qwen3-asr` (`transcribe`) | Qwen3-ASR 1.7B, speech to text | 4.7 GB | 8 GiB |
| `qwen3-tts-customvoice` (`speech`) | Qwen3-TTS CustomVoice, text to speech, nine named voices | 4.5 GB | 8 GiB |
| `qwen-image-2.1-turbo` (`image`) | Qwen-Image 2.1 Turbo, images and edits | 32.5 GB | 36 GiB |
| `minimax-h3` (`video`) | MiniMax H3, video | 144.1 GB | 52 GiB |

They take about 226 GB of disk, and the example lists more (step 4). You
don't need all of them: the stack can list models you never install. Only installed models are served (step 5), so leave the file as it is and
choose in the next step. Delete a model from the file only if you want it gone for good.

Gufo offers about a hundred models: [every model](models.md) lists them by kind, with their
download size and, for those measured, the memory they take. To use one, add an entry like the
ones in the example with its Gufo ID as `model`; the [README](../README.md#the-stack-file)
explains every field.

## 4. Download the models you want

The example's models come in three groups (`groups` in the stack):

- `default`: the seven models above, one of each kind, about 226 GB.
- `extended`: `default` plus ten more (the table below): text models smaller and larger than
  `qwen4-35b`, for when a task needs more than it, the other speech models, full-quality images,
  music and safety verdicts.
- `extended-q8`: `extended` plus the Q8 variants of `qwen4-35b` and `qwen3.8-27b`.

| Name | What it is | Download | Memory loaded |
| --- | --- | --- | --- |
| `inkling-2-mini` | Inkling 2 Mini 26B MoE, text and images, 524,288-token context | 18.6 GB | 52 GiB |
| `qwen3.8-27b` | Qwen3.8 27B, dense, text and images, 262,144-token context | 19.7 GB | 53 GiB |
| `mistral5-nano` | Mistral 5 Nano 95B-A7B Preview, text and images, 524,288-token context | 60.3 GB | 74 GiB |
| `flash-next` | Qwen3.8 Flash-Next, the largest Qwen, text and images, 262,144-token context | 112.6 GB | 109 GiB |
| `deepseek-v4.1-flash` | DeepSeek V4.1 Flash, experts streamed from the SSD, 524,288-token context | 306.4 GB | 109 GiB |
| `qwen3-tts-voicedesign` (`speech-design`) | Qwen3-TTS VoiceDesign, a voice described in the request's `instructions` | 4.5 GB | 9 GiB |
| `qwen3-tts-base` (`speech-clone`) | Qwen3-TTS Base, a voice cloned from a recording sent with each request | 4.5 GB | 9 GiB |
| `qwen-image-2.1` (`image-full`) | Qwen-Image 2.1, 40 steps: slower than `qwen-image-2.1-turbo` and finer | 33.1 GB | 37 GiB |
| `yue2-3b` (`music`) | YuE2 3B, songs from a style and lyrics | 7.8 GB | 12 GiB |
| `qwen3guard-gen-4b` (`guard`) | Qwen3Guard-Gen 4B, safety verdicts on prompts and replies | 8.8 GB | 10 GiB |

`extended` takes about 803 GB of disk. Only 112 GiB can be loaded at once, so the larger ones
run nearly alone: llama-swap unloads the other models to load them, and loads those again on
their next request.

`extended-q8` adds two models, about 900 GB in all:

| Name | What it is | Download | Memory loaded |
| --- | --- | --- | --- |
| `qwen4-35b-q8` | Qwen4 35B-A3B, Q8: a little better than `qwen4-35b`, about half as fast, 524,288-token context | 63.4 GB | 69 GiB |
| `qwen3.8-27b-q8` | Qwen3.8 27B, Q8 | 33.5 GB | 65 GiB |

The five models with a 1,048,576-token context are in the example twice: under the names
above with half of it, which leaves room for other models (`qwen4-35b` fits beside a video), and
with all of it as `qwen4-35b-1m` (67 GiB), `inkling-2-mini-1m` (69), `mistral5-nano-1m` (84),
`deepseek-v4.1-flash-1m` (111) and `qwen4-35b-q8-1m` (80). Both use the same download. The
client chooses by name (`chat-1m` also works for `qwen4-35b-1m`), and a conversation that moves to the other name is read again from the
start, so start a very long one in the `-1m` model.

Pull a group, or models by name:

```sh
multi-gufo pull -n              # prints what it would run for the default group
multi-gufo pull                 # downloads the default group
multi-gufo pull extended        # or the extended one (extended-q8 likewise)
multi-gufo pull chat embed      # or just those two
```

Models go to
`~/.local/share/gufo/models` (`gufo.models_dir` in the stack), and every file is checked
against its pinned hash. Two Qwen3-TTS checkpoints, `qwen3-tts-customvoice` and `qwen3-tts-voicedesign`, aren't
installed by Gufo: `pull` downloads them from Hugging Face into `~/models`, the path their
`model` gives, and checks them the same way. Running it again skips what's already there. Set `HF_TOKEN` to a
Hugging Face token to raise their rate limits; none of the example's models need one. If a
model comes from a Gufo extension that isn't built in, `pull` installs the extension first.

Add another model any time: `multi-gufo pull image`, then step 5 again.

## 5. Generate llama-swap's configuration

```sh
multi-gufo gen
```

It writes `llama-swap.yaml` with the models you've installed, and names the ones it left out:

```text
multi-gufo: 3 of 24 models are installed; left out until pulled: deepseek-v4.1-flash, deepseek-v4.1-flash-1m, flash-next, inkling-2-mini, inkling-2-mini-1m, minimax-h3, mistral5-nano, mistral5-nano-1m, qwen-image-2.1, qwen-image-2.1-turbo, qwen3-asr, qwen3-reranker-0.6b, qwen3-tts-base, qwen3-tts-customvoice, qwen3-tts-voicedesign, qwen3.8-27b, qwen3.8-27b-q8, qwen3guard-gen-4b, qwen4-35b-q8, qwen4-35b-q8-1m, yue2-3b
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
