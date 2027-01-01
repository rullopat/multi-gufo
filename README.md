# multi-gufo

Several [Gufo](https://github.com/gufo-org/gufo) models behind one address on an
AMD Strix Halo machine, loaded when a request asks for them and unloaded to make
room, as LM Studio or llama.cpp's router do.

multi-gufo is an independent project, not part of Gufo or llama-swap.

**New here?** [The quick start](docs/quickstart.md) goes from a fresh machine to models
answering, every step included, installing only the models you choose.
[Every model](docs/models.md) lists the ~100 models Gufo offers, by kind, with their sizes.

Gufo serves one model per process, and its maintainers keep routing out of Gufo
([why multi-gufo doesn't fork it](docs/decisions/ADR-0001-build-on-llama-swap.md)).
[llama-swap](https://github.com/mostlygeek/llama-swap) already starts and stops
servers on demand, and its capacity router unloads models until the one asked for
fits in memory. multi-gufo does the part that is specific to Gufo and this
machine:

- one **stack file** lists the models, how Gufo runs, and what each model uses;
- `multi-gufo pull` downloads them with `gufo model install`, which pins and
  checks every file, after installing the Gufo extensions they come from;
- `multi-gufo gen` writes the llama-swap configuration for the models installed:
  the container or native command for each model, its draft model and image projector, its
  cache sizes, and the memory and GPU budgets;
- `multi-gufo measure` loads each model alone and measures what it takes, so
  those budgets are this machine's.
- `multi-gufo sets` lists the sets of models those budgets let llama-swap keep
  loaded together, and `measure -sets` loads the tightest of them to check.

## Models

The [example stack](examples/strix-halo.yaml) has 45 models, six of them in two context sizes.
Install the ones you want, by name or by group:

- the fifteen marked **default** are one of each of
  [Gufo's types](https://github.com/gufo-org/gufo/blob/main/docs/models/README.md#choose-a-model):
  a text model of each class, and a model for each companion and studio task, Qwen3-TTS as
  its three checkpoints. About 666 GB of disk, 306 of them `deepseek-v4.1-flash`;
- the `recommended` group adds every other model made for serving that no other one covers:
  the rows below with no mark, about 1,103 GB in all;
- `fine-tuning` holds the four checkpoints made to be trained further, about 107 GB;
- `all` is every model, about 1,517 GB.

| Name | Aliases | What it does | Context | Download | Memory loaded |
| --- | --- | --- | ---: | ---: | ---: |
| **Text** (all but `lfm3-1.7b` read images too) | | | | | |
| `qwen4-35b` (**default**) | `chat`, `qwen4` | Qwen4 35B-A3B, a medium MoE, the everyday model | 512k | 37.8 GB | 56 GiB |
| `qwen4-35b-1m` | `chat-1m` | `qwen4-35b` with its full context | 1M | same | 67 GiB |
| `inkling-2-mini` | `inkling` | Inkling 2 Mini 26B, another medium MoE | 512k | 18.6 GB | 59 GiB |
| `inkling-2-mini-1m` |  | `inkling-2-mini` with its full context | 1M | same | 75 GiB |
| `lfm3-1.7b` (**default**) |  | LFM3 1.7B, a small model that fits beside any other | 32k | 2.2 GB | 7 GiB |
| `qwen3.8-27b` (**default**) |  | Qwen3.8 27B, medium and dense, so slower per token | 256k | 19.7 GB | 59 GiB |
| `muse-glimmer-1.5-30b` |  | Muse Glimmer 1.5 30B, dense, in the least memory of the medium ones | 512k | 17.8 GB | 21 GiB, 34 to load |
| `muse-glimmer-1.5-30b-1m` |  | `muse-glimmer-1.5-30b` with its full context | 1M | same | 23 GiB, 35 to load |
| `mistral5-nano` (**default**) |  | Mistral 5 Nano 95B-A7B Preview, a large MoE; always thinks before it answers | 512k | 60.3 GB | 79 GiB |
| `mistral5-nano-1m` |  | `mistral5-nano` with its full context | 1M | same | 94 GiB |
| `flash-next` |  | Qwen3.8 Flash-Next, the largest Qwen | 256k | 112.6 GB | 109 GiB |
| `hy4.1-flash` (`all` only) |  | Tencent Hy4.1 Flash, a large MoE; nothing else fits beside it, and 128 GiB leave it a quarter of its context | 256k | 171 GB | 110 GiB |
| `deepseek-v4.1-flash` (**default**) | `deepseek` | DeepSeek V4.1 Flash, the frontier model, read from the SSD as it runs | 512k | 306.4 GB | 108 GiB |
| `deepseek-v4.1-flash-1m` |  | `deepseek-v4.1-flash` with its full context and all the memory: it runs alone | 1M | same | 112 GiB |
| `qwen4-35b-q8` (`all` only) |  | `qwen4-35b` at higher precision: a little better, about half as fast | 512k | 64.6 GB | 69 GiB |
| `qwen4-35b-q8-1m` (`all` only) |  | `qwen4-35b-q8` with its full context | 1M | same | 80 GiB |
| `qwen3.8-27b-q8` (`all` only) |  | `qwen3.8-27b` at higher precision | 256k | 33.5 GB | 65 GiB |
| **Vision** (a picture in, text out) | | | | | |
| `lfm3-vl-2b` |  | LFM3-VL 2B, a small model made to understand pictures: it describes them and answers questions about them | 16k | 2.6 GB | 7 GiB |
| `unlimited-svg` | `svg` | Unlimited-SVG, turns a picture into SVG markup | 32k | 6.7 GB | 22 GiB |
| **Images, video and music** | | | | | |
| `qwen-image-2.1-turbo` (**default**) | `image` | Qwen-Image 2.1 Turbo, makes and edits images |  | 32.5 GB | 43 GiB |
| `qwen-image-2.1` | `image-full` | Qwen-Image 2.1, slower and finer |  | 33.1 GB | 42 GiB |
| `flux-2-klein-4b` | `image-fast` | FLUX.2 Klein 4B, the fastest images and edits here |  | 16.0 GB | 27 GiB |
| `flux-2-klein-9b-kv` |  | FLUX.2 Klein 9B-KV, more faithful than 4B, fast edits from reference pictures (gated) |  | 34.7 GB | 46 GiB |
| `flux-2-klein-9b` (`all` only) |  | FLUX.2 Klein 9B, which 9B-KV covers (gated) |  | 34.7 GB | 43 GiB |
| `flux-2-klein-base-4b` (`fine-tuning`) |  | FLUX.2 Klein Base 4B, the 4B's checkpoint to train further |  | 16.0 GB | 25 GiB |
| `flux-2-klein-base-9b` (`fine-tuning`) |  | FLUX.2 Klein Base 9B, the 9B's checkpoint to train further (gated) |  | 34.7 GB | 44 GiB |
| `flux-3-image-klein` |  | FLUX.3 Image Klein, images and edits (gated) |  | 20.3 GB | 31 GiB |
| `flux-3-image-klein-base` (`fine-tuning`) |  | FLUX.3 Image Klein Base, the checkpoint to train further: minutes an image (gated) |  | 20.3 GB | 29 GiB |
| `krea-2-turbo` |  | Krea 2 Turbo, images without edits, takes LoRAs (gated) |  | 35.7 GB | 41 GiB |
| `krea-2-raw` (`fine-tuning`) |  | Krea 2 Raw, Krea 2's checkpoint to train further (gated) |  | 35.7 GB | 39 GiB |
| `minimax-h3` (**default**) | `video` | MiniMax H3, video from text or an image |  | 144.1 GB | 52 GiB |
| `yue2-3b` (**default**) | `music` | YuE2 3B, songs from a style and lyrics |  | 7.8 GB | 13 GiB |
| **Speech** | | | | | |
| `qwen3-tts-customvoice` (**default**) | `speech`, `tts-1` | Qwen3-TTS, text to speech with nine voices |  | 4.5 GB | 8 GiB |
| `qwen3-tts-voicedesign` (**default**) | `speech-design` | Qwen3-TTS, a voice you describe in words |  | 4.5 GB | 9 GiB |
| `qwen3-tts-base` (**default**) | `speech-clone` | Qwen3-TTS, a voice cloned from a recording |  | 4.5 GB | 9 GiB |
| `voxcpm2` |  | VoxCPM2, 48 kHz speech in a voice described or cloned |  | 5.0 GB | 12 GiB |
| `omnivoice` |  | OmniVoice, a voice from attributes or cloned |  | 3.3 GB | 4 GiB |
| `fish-drama-3` |  | Fish Audio Drama-3, expressive speech with tags such as `[laughs]` |  | 41.5 GB | 41 GiB, 84 to load |
| `lfm3-audio-2b` |  | LFM3-Audio 2B, speech in 18 languages |  | 2.4 GB | 6 GiB |
| `lfm3-audio-2b-asr` |  | `lfm3-audio-2b` transcribing |  | same | 4 GiB |
| `qwen3-asr` (**default**) | `transcribe`, `whisper-1` | Qwen3-ASR 1.7B, speech to text |  | 4.7 GB | 8 GiB |
| `nemotron-3.5-asr` | `transcribe-live` | Nemotron 3.5 ASR Streaming, transcribes as the audio arrives, 40 languages |  | 2.6 GB | 5 GiB |
| **Search and decisions** | | | | | |
| `embeddinggemma-2` (**default**) | `embed` | EmbeddingGemma 2, embeddings for search by meaning |  | 1.5 GB | 2 GiB |
| `qwen3-vl-embedding-8b` | `embed-image` | Qwen3-VL-Embedding 8B, embeddings of text and pictures |  | 16.3 GB | 18 GiB |
| `qwen3-reranker-0.6b` (**default**) | `rerank` | Qwen3-Reranker 0.6B, sorts search results by relevance |  | 1.2 GB | 2 GiB |
| `qwen3-vl-reranker-8b` | `rerank-image` | Qwen3-VL-Reranker 8B, sorts text and pictures by relevance |  | 17.6 GB | 12 GiB |
| `clef-2` (**default**) | `decide` | Cloudflare Clef-2, yes/no, choice and score questions over text, JSON or pictures, with a probability for each option |  | 33.9 GB | 30 GiB |
| `pplx-decider-flash-v1.3` |  | pplx-decider-flash v1.3, small and quick to load, answers yes/no, choice, score and locate questions |  | 7.0 GB | 7 GiB |
| `pplx-decider-v1.3` |  | pplx-decider v1.3 (27B), the same questions, answered better and slower |  | 32.6 GB | 33 GiB |
| `d1-omni-2b` |  | d1-Omni 2B, decisions over text, pictures and audio |  | 2.5 GB | 4 GiB |
| `qwen3guard-gen-4b` | `guard`, `moderation` | Qwen3Guard-Gen 4B, flags unsafe prompts and replies |  | 8.8 GB | 11 GiB |
| `privacy-filter` (`all` only) | `redact` | OpenAI Privacy Filter, finds personal data in text, on the NPU |  | 2.8 GB | 3 GiB |

Context is how much text one conversation can hold: 262,144 tokens (256k), 524,288 (512k) or
1,048,576 (1M), and less for the small models and `hy4.1-flash`. Five text models come in two
sizes from one download: the plain name leaves more memory for other models (`qwen4-35b` fits
beside a video), and the `-1m` one is for very long conversations. The client chooses by name.

Requests and commands take a model's name or any of its aliases. The aliases say what a model is
for: a client that asks for `chat` or `image` keeps working when another model takes over.

A client that needs a text model of some size, not one in particular, can ask for
`at-least-small`, `at-least-medium` or `at-least-large`. A loaded model that is large enough
answers, instead of being unloaded for another:

| Size | Models, the first loaded when none is |
| --- | --- |
| small | `qwen4-35b`, `inkling-2-mini`, `muse-glimmer-1.5-30b` |
| medium | `mistral5-nano` |
| large | `deepseek-v4.1-flash` |

Their `-1m` and `-q8` variants are in the same class. All of them have a context of 512k or more,
so that a client can count on it whichever answers; `qwen3.8-27b`, `flash-next` and `hy4.1-flash`
have 256k and are asked for by name. The stack's `classes` set all this; [Use](#use) says how a
model is chosen.

Up to 112 GiB of models stay loaded together. `embeddinggemma-2` and `qwen3-reranker-0.6b` both
stay loaded beside any text model but `flash-next`, `hy4.1-flash` and `deepseek-v4.1-flash-1m`.
A video takes 5 of the GPU's 8 queues for minutes: beside it there is room for one text model of
up to 60 GiB, such as `qwen4-35b`, or for one of those two, and clients that ask for more than
one of them meanwhile make llama-swap load them in turn.
Check each model's license before you use it: several of the image models and `yue2-3b`, for
example, are for non-commercial use.

## Build

Go 1.26 or later:

```sh
go build -o bin/multi-gufo ./cmd/multi-gufo
GOOS=linux GOARCH=amd64 go build -o bin/multi-gufo-linux-amd64 ./cmd/multi-gufo   # for the Strix Halo box
go test ./...
```

With Nix (nixpkgs with Go 1.26 or later), build and test the CLI
from the repository root. Gufo and llama-swap are installed separately.

```sh
nix-build
./result/bin/multi-gufo validate -f examples/strix-halo.yaml
```

## Host setup

Gufo needs the Strix Halo host set up as gufo-org/toolboxes
[`docs/host-configuration.md`](https://github.com/gufo-org/toolboxes/blob/main/docs/host-configuration.md)
says; that page is the reference. In short, for a 128 GiB machine:

- kernel 6.18.4 or later; linux-firmware 20260110 or later, not 20251125;
- GPU memory in the BIOS at its minimum: 512 MiB, or 1 GiB on some BIOSes;
- kernel options `amdgpu.gttsize=126976 ttm.pages_limit=32505856`;
- your user in the `video` and `render` groups;
- unlimited locked memory (memlock).

[`scripts/strix-halo-host.sh`](scripts/strix-halo-host.sh) does the last two and
checks all of them. It is for Strix Halo with 128 GiB only: the numbers are
wrong for other hardware.

```sh
sudo scripts/strix-halo-host.sh apply   # memlock (limits.d and systemd), video and render
# set the kernel options in your bootloader and the GPU memory in the BIOS, then reboot
scripts/strix-halo-host.sh check        # every item; exits 1 if one fails
```

## Use

On the Strix Halo machine, with rootless Podman and the GPU set up as in
[Gufo's install guide](https://github.com/gufo-org/gufo/blob/main/docs/install.md):

```sh
cp examples/strix-halo.yaml multi-gufo.yaml   # then edit it
multi-gufo validate                # checks the stack, shows what each model uses
multi-gufo pull                    # downloads the default group: one model of each type
multi-gufo pull recommended        # or a larger group; models by name work too
multi-gufo measure -write         # measures each model, writes its budgets
multi-gufo sets                    # which models may be loaded together
multi-gufo gen                     # writes llama-swap.yaml
multi-gufo service -install        # a systemd user unit that runs llama-swap
systemctl --user start multi-gufo
loginctl enable-linger             # start it at boot, with nobody logged in
multi-gufo clients -o clients.md   # a guide for clients: URL, names, routes
multi-gufo keep recommended        # later: delete the installed models outside a group
multi-gufo clear -unused           # and the prompt caches the deleted models left on disk
```

`127.0.0.1:9931` is the default address; `service -listen` changes it.
Gufo has no authentication; keep llama-swap on localhost, or set its `apiKeys` before listening anywhere else.

llama-swap's web UI is at `http://127.0.0.1:9931/ui/`: every model and whether it is loaded,
buttons to unload them, a playground to try the models, the logs, and the latest requests
with what they sent and received. It shows those requests to whoever can open it, one more
reason to keep the port on localhost.

Every command reads the stack from `-f`, else `$MULTI_GUFO_STACK`, else
`multi-gufo.yaml`. `pull -n` prints the commands without running them.
`gen -o -` writes to standard output. Exit status: 0 done, 1 failed, 2 a usage
error.

`pull` passes `HF_TOKEN` and `HF_ENDPOINT` to Gufo when they are set: a token is needed for
gated models (in the example, the FLUX Klein models but the two 4B ones, and the Krea 2 ones) and raises Hugging Face's rate limits.

The stack can list more models than you install. `gen`, `clients` and `measure`
take only the installed ones (a model given as a path counts when its directory,
or its `entry`, exists), name the others in a warning, and drop a preload that isn't installed;
`gen` fails only when none is, or when an installed model lacks a component it
names. `gen` creates each served model's data directory.

`keep` is for after you tried more models than you serve: `multi-gufo keep NAME...` deletes
the stack's installed models that aren't the models or groups named, and `pull` followed by
`keep` of the same group leaves exactly that group. It removes a model Gufo installed with
`gufo model remove`, which also frees the files no other model uses, and deletes the folder of
a model given as a path that `pull` downloaded. It lists what would go with its size and asks
first: `-n` only lists, `-y` doesn't ask, and without a terminal it refuses unless given one
of them. It leaves alone:

- a model served from the same download as a kept one (`qwen4-35b-1m` beside `qwen4-35b`);
- a model given as a path with no `source`, since `pull` couldn't download it again;
- models in Gufo's store that the stack doesn't list;
- each model's data directory, with its prompt cache and logs: `clear` is for those.

It deletes nothing at all when a folder it would delete holds something that must stay:
another model's folder, the model store, the data directory, your home or the directory you
run it from. Run `gen` afterwards, so llama-swap stops offering what was deleted.

`clear` deletes prompt caches on disk, which a text model with `cache.disk_gib` fills up to
that size and keeps when it is unloaded: `multi-gufo clear NAME...` those of the models or
groups named, and `multi-gufo clear -unused` those in the data directory that no installed
model of the stack owns, so a model's that `keep` deleted, or one left under a name the stack
no longer has. Like `keep` it lists them with their sizes and asks: `-n` only lists, `-y`
doesn't ask. A cache in use by a running server is left and named, and the exit status is 1:
unload the model first. A cleared cache costs time, not answers: the next request of a long
conversation reads its prompt from the start, about 50 seconds for 25,000 tokens instead of
two. It leaves a model's other files (logs, compiled kernels, video and music jobs).

`service` prints a systemd user unit that runs `llama-swap -config
llama-swap.yaml -watch-config -listen 127.0.0.1:9931` (`-config`, `-listen` and
`-llama-swap` change them; llama-swap is looked for on `PATH`, then next to
multi-gufo). `-install` writes it to `~/.config/systemd/user/multi-gufo.service`
and enables it without starting it. Stopping the unit stops the Gufo servers
llama-swap started; their output goes to the journal
(`journalctl --user -u multi-gufo`).

`clients` writes a Markdown guide for whoever configures a client: the base
URL, every model's name and aliases, its kind and route, its description,
context and idle timeout, and a curl request per kind. `-url` sets the address
clients use (`http://127.0.0.1:9931` by default; give the tailnet name for
other machines), `-o` a file. Run it again after changing the stack.

`GET /v1/models` says what each model is, loaded or not: `gen` declares its
capabilities in llama-swap's configuration, from its modality and the stack's
`capabilities`. llama-swap renders them as `architecture.input_modalities` and
`output_modalities`, flags such as `vision`, `image_generation` and
`audio_speech`, `context_window` and `meta.n_ctx` for text models, and the
reasoning levels. `meta.llamaswap.multi_gufo` adds the Gufo modality, the kind,
the route to send it (`/upstream/<name>/…` for video and music) with the
model's other routes, a speech model's voices, and a text model's
`reasoning_default`: the level a request gets when it names none, which
llama-swap's listing has no field for. Three more fields say what the modality
doesn't: `reference_audio` marks a speech model that clones the voice of a
recording, `task` tells apart models of one kind, and `questions` lists what a
decision model answers. Music declares no input, so
llama-swap doesn't call it speech; what llama-swap discovers from a loaded
model fills only what the configuration leaves unset.

With `classes` in the stack, a client that needs a text model of some size, not
one in particular, asks for `at-least-small`, `at-least-medium` or
`at-least-large`. A loaded model of that size or larger answers, so nothing is
swapped for it; when none is loaded, llama-swap loads the one that unloads the
least, the first listed among equals. `gen` writes these names as llama-swap
[selectors](https://github.com/mostlygeek/llama-swap/blob/main/docs/kb/guides/routing/profiles-and-selectors.md)
with the strategy `fit` (llama-swap v273 or later) over the installed models.
The choice is made on every request: a conversation can move to another model
when what is loaded changes, and that model reads all of it again. A request
without `reasoning_effort` gets the default of the model that answers.
`GET /v1/models` lists them with `meta.llamaswap.type` `selector` and their
`targets`, and none of what it says about a model. They don't work under
`/upstream/`.

With the service running, `gen` is enough to change the stack: llama-swap
reloads the file by itself, which unloads every model, so `gen` leaves an
identical file alone. To move to a new Gufo release, change `gufo.image`, then:

```sh
multi-gufo pull -update   # gufo extension update, then gufo model update
multi-gufo gen
```

A model from an extension that isn't built into Gufo is installed like any other: `pull` asks
`gufo model list --registry` which extension offers each model and runs `gufo extension
install` for the missing ones first, from the registry's reviewed releases. A module works only
with the Gufo build it was compiled for, so `-update` rebuilds the installed ones first.

Some extensions serve models that Gufo doesn't download: its listing names them only until the
extension is installed ([docs/models.md](docs/models.md) marks them *by hand*). The stack gives
such a model as a path, says where its files come from, and names its extension, and `pull`
does the rest:

```yaml
hy4.1-flash:
  model: ~/.local/share/gufo/models/Hy4.1-flash
  entry: Hy4.1-flash-Q4_K_M-00001-of-00002.gguf # what gufo serve --model gets
  extension: hy4flash # built first, when gufo extension list says it isn't installed
  sources:
    - repo: AngelSlim/Hy4.1-flash-GGUF@a5fecdf3d22005a259ffb6ba1fbe79305bcf0847
      files: ["Hy4.1-flash-Q4_K_M-*.gguf", mmproj-hy4.1-flash-bf16.gguf] # of 748 GB, 169
    - repo: tencent/Hy4.1-flash@e08355106a4203e212bc512c809912a28d2509ff
      files: [model-00132-of-00132.safetensors] # the drafter
      dir: dfly21
  args: [--dfly-model, "{weights}/dfly21"]
```

The example puts these beside the models Gufo installs, so that all are in one folder. Gufo
leaves a folder it doesn't know alone: `gufo model list` doesn't count it as installed, and
`gufo model clean` names it without deleting it. The path is written out in full, so change it
too if you change `gufo.models_dir`.

`measure [model...]` needs the GPU to itself: unload llama-swap's models first
(`curl 127.0.0.1:9931/unload`, or `systemctl --user stop multi-gufo`). It starts each model with the command `gen`
writes, waits for `/ready`, sends one request of its kind, and reads, every
250 ms, GTT and VRAM in use, `MemAvailable`, the compute queues KFD lists for
the process, and the files it has mapped. It proposes `memory_gib` as the
larger of the two memory rises, the prompt state a text model reserved but
hasn't filled yet (from Gufo's `load_completed` log line) and any
`cache.ram_gib`; or, when that is more, GTT, VRAM and mapped files together
(`WITH FILE`), since a few models keep their whole file in memory beside the
GPU's copy until they have loaded. It adds 10% (at most 4 GiB) and rounds up.
`gpu_queues` is the queues seen; `-write` puts both into the stack file, keeping its comments. A
video model only shows its memory while rendering, so measuring it takes
about as long as one 5 s clip (a music model makes a 10 s instrumental). An image model makes an
image and then edits it, since an edit takes more memory; `-load-only` sends no request at all. Each
server's output goes to `measure.log` in its data directory.

llama-swap adds up the declared budgets, so a set of models whose figures fit is
one it may keep loaded together. `sets` lists the sets no other model fits
beside, tightest first, with what each takes from the pools, and the models
that are never loaded together: llama-swap unloads one to load the other. It
reads the installed models, as `gen` does; `-all` takes the whole stack. Loading
models together isn't always additive: a text model's prompt state fills after
`/ready`, the RAM prompt cache takes part of the memory free at load, and the GPU
can stay busy at idle. `measure -sets` loads each set of two or more models
together, tightest first (`-n` how many), sends each its request, and reports a
set that took more memory or queues than the pools, left the GPU at least 50%
busy at idle, or made Gufo log `queue_budget_exceeded`, `ram_cache_refused`,
`host_pressure_release` or `state_reclaim_failed`.

## The stack file

[`examples/strix-halo.yaml`](examples/strix-halo.yaml) serves chat,
embeddings, reranking, speech in and out, images and video. Unknown fields are
errors, so a misspelt one doesn't go unnoticed.

| Field | Default | Meaning |
| --- | --- | --- |
| `gufo.runtime` | `podman` | `podman`, `docker` or `native`. |
| `gufo.image` | `…/gufo-runtime:latest` | The gufo-runtime image. Pin a version. |
| `gufo.binary` | `gufo` | The executable, with `native`. |
| `gufo.models_dir` | `~/.local/share/gufo/models` | Gufo's model store (`GUFO_MODELS_DIR`). |
| `gufo.data_dir` | `~/.local/share/multi-gufo` | One writable directory per model: its disk cache, Gufo's hashes of the model files, video jobs. |
| `gufo.npu` | `true` | Pass the XDNA NPU into containers. |
| `gufo.selinux` | `false` | Relabel mounts (`:z`), for Fedora. |
| `gufo.gpu_groups` | | With `docker`: the GIDs owning `/dev/kfd` and the render node. |
| `machine.memory_gib` | required | What loaded models may use together. |
| `machine.gpu_processes` | `4` | Gufo processes loaded at once. |
| `machine.gpu_queues` | `8` | Hardware compute queues loaded models may take together. Past the GPU's 8, it stays busy at idle, about 26 W more. |
| `llama_swap.health_check_timeout` | `600` | Seconds a load may go without progress. |
| `llama_swap.start_port` | `10001` | First port given to a model. |
| `llama_swap.preload` | | Models loaded when llama-swap starts. |
| `groups` | | Named sets of models for `pull` and `measure`: each member is a model or another group. `pull` with no names takes the group `default`, or every model without one. |
| `classes` | | Text models by size: `small`, `medium` and `large`, each a list of models in the order to load them, a model in one class at most. Clients can then ask for `at-least-small`, `at-least-medium` or `at-least-large` instead of a model. |

Each entry under `models` is a name clients send:

| Field | Default | Meaning |
| --- | --- | --- |
| `model` | required | The Gufo model ID, as `gufo model list` shows it; or a path (starting with `/`, `~`, `./` or `../`) to weights downloaded outside Gufo's store, such as a Qwen3-TTS variant Gufo serves but doesn't install. A path is mounted read-only in the container, and it takes no `components`. |
| `source` | | For a path: the Hugging Face repository at one commit, `owner/name@<40-hex commit>`, that `pull` downloads into it, checking every file against the hash the Hub lists and skipping those already right. Without it `pull` leaves the path alone. `HF_TOKEN` (or the token `hf auth login` saved) is sent for gated repositories, whose terms you accept on the Hub first. |
| `sources` | | Instead of `source`, for a path filled from several repositories or from some of a repository's files: a list of `repo` (as `source`), `files` and `dir`. `files` are patterns for what to take, all of it when empty: `*` stays within one name, and a pattern that matches a directory takes everything under it, so `["*.json", vae]` is the top-level JSON files and the `vae` directory; a pattern that matches nothing is an error. `dir` is the directory under the path the files go to, the path itself when empty. |
| `entry` | | For a path: the file or directory under it that `gufo serve --model` gets when that isn't the path itself, such as the first part of a GGUF. The path is still what the container mounts, so the files beside the entry come with it. |
| `extension` | | For a path: the Gufo extension that serves it. `pull` asks `gufo extension list` and builds it first when it isn't installed; `-update` rebuilds it. For a model ID, Gufo's registry says which extension. |
| `serve` | `llm` | The `gufo serve` modality: `llm`, `embedding`, `asr`, `tts`, `image`, `video`, `rerank`, … |
| `components` | the model's defaults | Roles to install and pass, such as `dflash` or `mmproj`. Listing any installs only those (and the weights). |
| `aliases` | | More names for the model. |
| `memory_gib` | required | What it uses when loaded: weights, reserved context, RAM cache. |
| `gpu_queues` | by `serve` | Hardware compute queues the loaded server takes: `llm` 3, `embedding` 3, `rerank` 3, `asr` 2, `tts` 2, `video` 5, `image` and the rest 5. Gufo logs its share as `queue_budget`. |
| `evict_cost` | `0` | Higher keeps it loaded over others. |
| `ttl` | never | Idle seconds before it is unloaded. |
| `cache.ram_gib`, `cache.disk_gib` | Gufo's | Text models' prompt cache. Set `ram_gib`, or Gufo takes up to 32 GiB. A conversation that `ram_gib` can't hold is read again from the start once another one has used the model (Gufo's log says how much fits: `ram_budget_below_context`, `covered_tokens`), and any is once the model was unloaded. `disk_gib` keeps it on the SSD through both, without taking memory, if the model is free for a few seconds after the answer to write it. |
| `env` | | Environment for the server. |
| `args` | | More `gufo serve` options; `{data}` and `{models}` are the model's data directory and the model store, as Gufo sees them, and `{weights}` the path of a model given as one, for a file beside it such as a drafter. Give each option once: since 0.46.0 Gufo refuses to start with one given twice, but for `--lora` and `--voice` and their settings. |
| `capabilities` | by `serve` | What `/v1/models` says the model reads and makes. `in` and `out` (`text`, `audio`, `image`, `video`; `out` also `decisions`) replace the modality's; `reasoning_efforts` are a text model's own levels, from `none`, `minimal`, `low`, `medium`, `high`, `xhigh`, `max` (all by default); `reasoning_default` is the one of them a request gets when it names none, listed only when set here or by `--reasoning-effort` or `--think off` in `args`, which must agree with it; `voices` are a speech model's, listed without loading it; a model that leaves them out is loaded, and others unloaded for it, when a client asks for them. `reference_audio` is for a speech model that clones the voice of the recording a request sends: `required`, or `optional` when it also speaks without one. `task` says what a model is for when `serve` doesn't: `picture-to-svg` for a text model; `questions`, `moderation` or `personal-data` for a decision model. `questions` are the types a `task: questions` model answers: `noul` (yes or no), `choice`, `score`, `locate` (a span of the text), `box` and `boxes` (places in a picture). |

## Known gaps

- **The budgets are yours to measure.** llama-swap plans with what
  `memory_gib` and `gpu_queues` say and measures nothing: run `multi-gufo
  measure -write` after pulling, and again after changing a model's context,
  sessions or cache. The example's figures are one machine's.
- **Gufo's experimental media routes aren't routed by model** in llama-swap yet
  ([#1458](https://github.com/mostlygeek/llama-swap/issues/1458)): music, sound
  effects, upscaling, interpolation and 3D go through `/upstream/<name>/...`.
  Video goes through `/v1/videos`, which llama-swap routes since v286.
- **A media job looks idle to llama-swap**, which may unload the model mid-job.
  llama-swap follows video jobs created through `/v1/videos` and keeps their model
  loaded, but not the other media jobs. Gufo reports its queued and running jobs in
  `/ready` since 0.45.0, which llama-swap doesn't read yet
  ([#1252](https://github.com/mostlygeek/llama-swap/issues/1252)): send `Prefer:
  wait` to hold the request open, or poll the job while it runs, since each poll
  restarts the model's `ttl`.

## Next

[docs/backlog](docs/backlog/README.md) lists the next actions in order.

## License

[MIT](LICENSE).
