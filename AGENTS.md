# AGENTS.md

Guidance for coding agents in this repository; Claude Code reads it through `CLAUDE.md`.
multi-gufo serves several [Gufo](https://github.com/gufo-org/gufo) models on one AMD Strix Halo
machine behind one [llama-swap](https://github.com/mostlygeek/llama-swap) address: `pull` installs
them with `gufo model install`, and `gen` writes llama-swap's configuration for its capacity
router. [ADR-0001](docs/decisions/ADR-0001-build-on-llama-swap.md) says why it builds on
llama-swap instead of forking Gufo or writing a router.

**Start here:** [docs/backlog/README.md](docs/backlog/README.md) lists the next actions in order.
[MG-001](docs/backlog/done/MG-001-first-run-on-strix-halo.md) brought the stack up on the Strix
Halo on 2026-12-19; its Results section holds what that machine measured and confirmed.

## Commands

Go 1.26 or later (`golang.org/x/term` requires it).

```sh
go build -o bin/multi-gufo ./cmd/multi-gufo
go test ./...                  # every package; needs no GPU, Gufo or llama-swap
go vet ./... && gofmt -l .     # gofmt -l must print nothing
./bin/multi-gufo validate -f examples/strix-halo.yaml
./bin/multi-gufo pull -n -f examples/strix-halo.yaml    # print the install commands only
./bin/multi-gufo gen -f multi-gufo.yaml -o -             # the llama-swap config on stdout
# What CI's llama-swap job runs: the example's config through llama-swap -validate, and every
# key against its schema (both tests skip without these two variables).
LLAMA_SWAP=/path/to/llama-swap LLAMA_SWAP_SCHEMA=/path/to/config-schema.json \
  go test -run 'LlamaSwapValidates|KeysAreInLlamaSwapsSchema' -v ./internal/swapconfig/
```

CI (`.github/workflows/ci.yml`) runs vet, gofmt and the tests on every push and pull request,
and those two tests against llama-swap's release `LLAMA_SWAP_VERSION`, checked against its
checksums. Move that version with the stack's llama-swap.

## Layout

- `cmd/multi-gufo`: the CLI: `validate`, `pull`, `keep`, `clear`, `gen`, `measure`, `sets`,
  `service`, `clients`, `version`. Exit status 0 done, 1 failed, 2 a usage error.
- `internal/stack`: the stack file: types, defaults, and `Validate`, which reports every problem
  at once plus warnings. Unknown fields are errors.
- `internal/gufo`: Gufo's model store (`installed.json`) and the command lines that install and
  serve a model, natively or in the gufo-runtime container.
- `internal/swapconfig`: the llama-swap configuration: `Generate`, `Marshal`, `DataDirs`.
- `internal/sets`: the sets of models the capacity router may keep loaded together, from
  `swapconfig.Pools` and `Capacities`, which `gen` writes too.
- `internal/pull`: plans and runs `gufo extension install` and `gufo model install`, and the
  downloads of a model given as a path; `keep`'s deletions (`keep.go`): `gufo model remove`,
  or the folder of a path model that has a source; and `clear`'s (`clear.go`): the prompt
  caches on disk, each under the lock its server would hold.
- `internal/hub`: downloads a Hugging Face repository at one commit, or the files of it that
  patterns select, checking each file's hash, for models given as a path with a `source` or
  `sources`.
- `internal/clients`: the guide for clients, with each modality's route (`Routes`).
- `internal/service`: the systemd user unit (`multi-gufo.service`) that runs llama-swap.
- `internal/measure`: loads models one at a time and reads sysfs, `/proc/meminfo`, KFD's
  per-process queues and the files those processes map; `--write` edits the stack through yaml.v3
  nodes; `RunSets` loads sets together (`measure -sets`).
- `internal/gufo/testdata/store/installed.json`: a store in Gufo's real format (schema 1).
- `examples/strix-halo.yaml`: a test loads it, so keep it valid and free of warnings.
- `scripts/strix-halo-host.sh`: host setup (`apply`: memlock, groups) and `check`, for Strix
  Halo with 128 GiB only; keep it in step with the host setup below.
- `docs/quickstart.md`: every step from a fresh machine; keep it in step with the commands and
  the example's models.
- `docs/models.md`: every model Gufo's registry lists, by kind, as of a Gufo release; refresh it
  when the stack's image changes.
- `docs/decisions/`: decisions. `docs/backlog/`: one story per file.

## Rules

- Standard library, `gopkg.in/yaml.v3` (llama-swap's YAML library) and `golang.org/x/term`. Ask
  before adding a dependency.
- A new stack field goes in the struct, the defaults, `Validate`, the README tables, and the
  example when it helps.
- Build commands as `[][]string` lines rendered by `gufo.Render`; never assemble shell strings.
  llama-swap splits `cmd` like a POSIX shell and drops lines that start with `#`.
- Every key written for llama-swap must exist in its `docs/config-schema.json`: llama-swap
  ignores a key it doesn't know, and `-validate` passes it. CI's schema test checks them.
- Tests sit next to the code; a CLI change gets a case in `cmd/multi-gufo/main_test.go`.
- Keep personal paths, hostnames and tokens out of the repository: it is public.
- The stack aims at at least one model of each kind Gufo offers, the newest of each: when a model
  obviously supersedes another (DeepSeek V4.1 Flash 1214 over 1017), new pulls take the newer
  and an installed older one stays as legacy. Quantizations and speed variants aren't successors.
- The example's groups are named for their purpose. `default`: one model of each of Gufo's types,
  after the figure in its `docs/models/README.md`: a text model per class (frontier, large MoE,
  medium dense, medium MoE, small), a companion per task (embedding, reranking, speech to text,
  text to speech as Qwen3-TTS's three checkpoints, decision as `clef-2`) and a studio model per
  task (image, video, music; nothing serves 3D). `recommended`: also every other model made for
  serving that no other one covers. `fine-tuning`: checkpoints made to be trained further, not
  served (the FLUX Klein Base ones, Krea 2 Raw). `all`: every model, so also the Q8 variants, a model another
  covers once a measurement shows it (FLUX.2 Klein 9B-KV over 9B), `hy4.1-flash`, which takes the
  whole machine for a quarter of its context, and `privacy-filter`, which `pull` can't install
  unattended. A superseded model that stays would get a `legacy` group; the
  stack refuses an empty one.

## What we know about Gufo

Read in Gufo's source at main `481dc4a`, just after v0.43.0, on 2026-12-18, and checked again
against v0.44.0 on 2026-12-20 (MG-012), v0.45.0 on 2026-12-24 (MG-016) and v0.46.0 on 2026-12-31
(MG-026). Check again when the stack's image changes.

- `gufo serve [server options] <modality> [model options]` serves one model per process.
  multi-gufo puts `--host` and `--port` before the modality and everything else after, as
  Gufo's docs do.
- `--model <id>` works in every command once the model is installed: Gufo resolves it through
  `$GUFO_MODELS_DIR/installed.json`. Companion files are not found by ID: their option
  (`--dflash-model`, `--mmproj`, …) needs the path. `installed.json` (schema 1) records each
  component's `role`, `option` and `entry`; the path is `<store>/<id>/<entry>`, `.` being the
  model's directory.
- `gufo model install <id>` installs the required and default components. With any
  `--component ROLE`, it installs the required ones and those named (plus any already
  installed), not the defaults. Models resolved from a repository (`owner/name`) refuse
  `--component`.
- `gufo model remove ID` deletes an installed model and the files no other installed model
  uses, and asks nothing; a running server keeps its files until it exits. `gufo model clean
  --keep ID... --delete` deletes every other installed model, those the stack doesn't list
  too, so `keep` runs `remove` once per model instead.
- A server owns its `--cache-disk` folder through an exclusive `flock` on the file `LOCK` in
  it, taken without waiting: a second server on the folder exits with "cache directory
  ownership unavailable". It creates `LOCK` and the folder `v2` when they are missing
  (`runtime/cache/disk.cpp`, 0.45.0), so `clear` takes the same lock, deletes everything but
  `LOCK`, and leaves the folder as a first start finds it.
- Since 0.46.0 an option given twice stops Gufo at start (the last one used to win), but for those
  that take several values: `--served-model-name`, `--lora…` and `--voice…`. `Validate` warns of it
  in `args`; `ReservedArgs` keeps `args` from repeating what `gen` writes.
- `--served-model-name` repeats for aliases on every modality. On `video` (checked on 0.45.0) a
  served name means plain `minimax-h3`, so `gen` leaves out names that start with it: some of
  Gufo's own select a speed preset.
- While loading, every route answers 503; `/ready` returns 200 once requests can run. Text
  models put `progress` and `message` in the 503 body, which llama-swap shows.
- A GPU reset makes Gufo exit with status 75 (`device_lost`), for a supervisor to restart it.
- Text models reserve memory for `--context` × `--sessions` at startup. The RAM prompt cache
  takes half the memory free at load, up to 32 GiB, unless `--cache-ram-bytes` sets it; it gives
  memory back when other processes need it. `--cache-disk DIR` survives restarts, one server
  per directory: restoring 24,866 tokens took 1.8 s against about 50 s from scratch.
- With one session, any other conversation pushes the last one out of the GPU, and unloading
  empties the RAM cache too. In five days Mistral 5 Nano, with 2 GiB and no disk, read long
  conversations (200,000 to 686,000 tokens) again 32 times, up to 5 minutes each: 10 after another
  one cut in, 22 after a load. What fits in `ram_gib` is kept at once (the log warns at load:
  `ram_budget_below_context`, `covered_tokens`); what doesn't is written to `disk_gib` straight
  from the session, 2 to 5 s for 2 GB, and a request that comes sooner drops it
  (`persistence_incomplete`). So a model with long conversations needs both (MG-027).
- Since 0.46.0 a server logs `cannot pin host memory: the system refuses it` when it can't use
  `io_uring`, which podman's default seccomp profile blocks (0.45.0 failed in silence). It works
  without; allowing it takes a profile of one's own (Gufo's `docs/install/container.md`).
- At most 4 HIP processes fit on the GPU: past 8 hardware compute queues it stays busy at idle,
  about 26 W more. Four can already be too many: on 2026-12-19 chat, embed, rerank and asr
  took 3, 3, 3 and 2 queues (KFD's count, MG-002), and the GPU sat at 100% busy at idle. The stack's
  `gpu_queues` pool (8) and each model's share (`stack.ModalityQueues`) keep llama-swap under
  the budget. Each Gufo server caps its own queues (`serve llm` 3, `tts` and `asr` 2,
  `image`, `video` and `embedding` up to 5), logs `queue_budget`, and warns with
  `queue_budget_exceeded` when it can't fit. `GPU_MAX_HW_QUEUES` in a model's `env` sets the cap,
  N giving at most N + 1 queues: at 1 the embedder and the reranker take 2 each instead of 3, as
  fast as before (reranking 47,000 to 49,000 tokens/s, embedding 41,000 to 44,000, seen
  2026-12-30), so both stay loaded beside a text model. With 3 each, a client that alternated
  them had llama-swap reload one for the other 299 times in half an hour.
- Without `--context` a text model gets its native context: 1,048,576 tokens for Qwen4
  35B-A3B, Inkling, DeepSeek and Mistral 5 Nano, 262,144 for the Qwen3.8 models. Each session
  reserves its full context (about 23 GiB per 1M-token session for Qwen4, 32 for Inkling), so
  set `--sessions` with it. The example lists each 1M model twice, at 524,288 tokens and as
  `<name>-1m`, so that `chat` fits beside video (MG-019). Two extensions' models default lower
  and take `--context` up to 1,048,576: Muse-Glimmer 262,144 (1.3 GB a session, by its docs)
  and Hy4.1 Flash 32,768. Muse-Glimmer reserves its context at load (20.7 GiB at 524,288
  tokens, 22.6 at 1M). Hy4.1 Flash is the one 1M model listed once, at 262,144 tokens: loaded
  it leaves the machine 5 to 7 GiB whatever its context, and maps 1.9 GiB of state per 131,072
  tokens as they fill, so its 262,144 leave about 1.4 GiB once full and 524,288 would plan 113
  GiB (measured 2026-12-29). DeepSeek streams its experts into `--expert-cache-bytes`; on 128 GiB
  with a 1M context, 84 GiB kept it inside the 112 GiB budget (MG-011) and 82 GiB did on
  0.45.0, which uses about 2 GiB more (MG-016). The option only limits: Gufo gives the cache the
  memory free at load less 2 GiB, 72 to 80 GiB on this desktop. The example's 512k entry stops
  at 74, which leaves room for the embedder and the reranker (the three together left the
  machine 3 GiB, 2026-12-30); the `-1m` one has no limit (77.8 GiB) and plans all 112 GiB, so
  it runs alone. Mistral 5 Nano
  (Gufo's `nemochonk-nano-95b-a7b-q4`, an extension built into Gufo since 0.44.0) maps its K/V
  as the context fills instead; Gufo announces the rest at load as `state_outstanding_mib`
  (10.7 GiB for 1M tokens), which `measure` counts, and a 1,039,426-token prompt took 11.2 GiB
  more (MG-012).
- Most of the registry's models come from extensions that aren't built in. `gufo model list
  --registry --json` names each model's `extension` and its `extensionStatus` (`built-in`,
  `not installed`, `installed`, …). `gufo extension install <name>` builds a reviewed release
  into the extensions volume without the GPU and asks nothing (only a directory or Git URL
  wants `--yes`); on an installed extension it builds it again (seen 2026-12-28: 21 s for
  `muse_glimmer`, 334 s for `hy4flash`), so `pull` runs it only for a missing one. After an
  image change `gufo extension update` rebuilds it, since a module matches one Gufo build
  (MG-009).
- 34 of the registry's 114 entries (0.46.0, 2026-12-31) are no model Gufo can install
  (`downloadable: false`): they name what an extension serves, and leave the listing once it is
  installed. The stack gives such a model as a path with `sources`, an `entry` when `--model`
  isn't the path itself, and its `extension`; `gufo extension list --json` says whether that one
  is `installed`, `builtin`, or has no release for this Gufo (`newest` empty, with a `reason`).
- Gufo leaves a folder in its store that `installed.json` doesn't list alone: `gufo model clean`
  says "not in installed.json; delete it yourself", with `--delete` too (0.45.0, tried
  2026-12-31). So the example keeps the models given as a path there, in one folder with the rest.
- Four extensions don't build in the gufo-runtime image (0.45.0, `privacy_filter` again on 0.46.0): `granite` and `vibevoice_asr`
  want AOTriton and `call_diarization` the NeMo-Speech.cpp SDK, both built with Nix and loaded
  when serving; `privacy_filter` wants its Rust crates fetched first, which the image's own
  Cargo can do ([docs/models.md](docs/models.md) has the command).
- An extension's model can take more queues than its kind's built-in server: beside a loaded
  model (2026-12-28) the Qwen3-VL embedding and reranking models took 5 compute queues and
  VoxCPM2 3, so the example sets their `gpu_queues`; `privacy-filter` runs on the NPU and takes
  none. A built-in one can too: Mistral 5 Nano takes 4 since 0.46.0. `unlimited-svg` is a text
  model that refuses text: one picture per request.
- Vision models (`lfm3-vl-2b`, `unlimited-svg`, the Granite ones) are served as `llm` but made
  to understand pictures, so the docs list them as vision, not text. LFM3-VL's extension reads
  text and still pictures; the checkpoint also takes video, which the extension doesn't read.
- A model can need far more memory while it loads than after: `fish-drama-3` keeps its whole file
  mapped beside the GPU's copy, 77 GiB for a model of 41, and never finished loading beside
  `qwen4-35b` (2026-12-31). `MemAvailable` counts mapped pages as free, so `measure` adds the
  mapped files to the GPU's memory (`WITH FILE`, MG-025); Muse Glimmer needs it too, and by a few GiB
  VoxCPM2, Unlimited-SVG and Nemotron 3.5 ASR. The example has 84 GiB for `fish-drama-3`, by hand: the 79 `measure` proposes let
  `pplx-decider-v1.3` stay, and on a desktop that left 100 to 103 GiB free the two stalled.
- An image edit takes more memory than a new image (2026-12-28, FLUX.2 Klein 9B-KV: 41 GiB
  against 36; Qwen-Image 2.1: 37 against 33), so `measure` makes an image and then edits it. A
  model that doesn't edit (Krea 2) answers the edit with a 400.
- `flux_klein` 0.1.0 reads `is_distilled` from a FLUX.2 checkpoint's `model_index.json` and
  takes true when it is missing; the FLUX.2 Klein Base repositories leave it out (Diffusers
  takes false). So it samples them as distilled: 4 steps by default and guidance fixed at 1,
  whatever `guidance_scale` a request sends (seen 2026-12-29, and in `weights.cpp` and
  `image.cpp`). FLUX.3 Image Klein Base, told apart by `flow_map`, and Krea 2 Raw, whose
  extension takes false, get their steps and guidance. No option overrides it.
- Drafter roles differ by model: `dflash2` (Qwen4, Inkling), `dflash` (Qwen3.8), `dspark`
  (DeepSeek), `mtp` (Mistral 5 Nano, `--speculative mtp`); `installed.json` has them.
- Reasoning (v0.45.0's source, read 2026-12-28): `reasoning_effort` is `none`, `minimal`, `low`,
  `medium`, `high`, `xhigh` or `max`, and each model maps them onto its own levels. Qwen4: none,
  low, high, xhigh; default high. Qwen3.8 27B and Flash-Next: none, low, medium, xhigh (high and
  max are xhigh); default xhigh. DeepSeek V4.1 Flash: none, low, high, max (medium and xhigh are
  high); default high. Inkling: none to xhigh, max being xhigh and none still thinking a little;
  default high. Mistral 5 Nano: low, high, max, never off; default high. `--think on|off|auto`
  and `--reasoning-effort` change a server's default. The example's `capabilities` say all this
  (MG-020): check them when the image changes.
- Media jobs (video, music, 3D) run after the POST returns. `Prefer: wait` holds the POST until
  the job ends only on the experimental media routes (music, sound effects, upscaling,
  interpolation, 3D); `POST /v1/videos` answers 202 at once whatever it is sent (seen
  2026-12-19). Clients poll `GET /v1/videos/{id}`, then fetch `/content`; through llama-swap's
  `/upstream/` each poll counts as a request and restarts the model's `ttl`. `X-Gufo-Job-ID` (24
  lowercase hex digits) lets the client follow or cancel a job. Since 0.45.0 the servers that run
  jobs (`video`, `audio-generation`, `frame-postprocess`, `object-generation`) add `jobs_queued`
  and `jobs_running` to `/ready` and `/health` (gufo#2291); a deleted job counts as running until
  its work returns.
- Qwen3-TTS: Gufo serves the CustomVoice (nine built-in voices), VoiceDesign (`instructions`)
  and Base (cloning) checkpoints, but `gufo model install` offers only Base (`qwen3-tts`); the
  others are downloaded and given to the stack as a path. Base clones per request too:
  `reference_audio` as a `data:` URL plus `reference_text`. So do VoxCPM2, OmniVoice and Drama-3,
  but the first two refuse `"voice": "voice-clone"`: a request may name only a voice its model
  lists, and without `voice` all four clone. The recording is a PCM16 or float32 WAV of at most 30
  seconds, and the URL starts with exactly `data:audio/wav;base64,` (`audio/x-wav` is a 400). The
  example's `reference_audio`, `task` and `questions` (MG-028) are copied by hand from Gufo and its
  extensions: check them when the image changes.
- Memory in Gufo's docs: Qwen3.8 Flash-Next peaks at 85–89 GiB GTT with a 262,144-token context;
  Qwen3.8 27B about 39 GiB; Qwen-Image 2.1 weights 28.5–29.8 GiB; MiniMax H3 about 40 GiB peak;
  speech, embedding and reranking models a few GiB.
- Gufo has no authentication: keep it, and llama-swap, on localhost.
- Host setup (gufo-org/toolboxes `docs/host-configuration.md`): kernel 6.18.4 or later,
  linux-firmware 20260110 or later (not 20251125), GPU memory in the BIOS at its 512 MiB minimum,
  `amdgpu.gttsize=126976 ttm.pages_limit=32505856` for 128 GiB, the user in `video` and `render`,
  memlock unlimited.

## What we know about llama-swap

Read in v284, released 2026-12-17; the stack ran v286 (2026-12-23) from 0.3.0, and CI and the quick
start moved to v287 (2026-12-29) on 2026-12-30. v285 touched none of the keys multi-gufo writes
(authentication and UI sessions only); v286 added `/v1/videos`. v287 adds stable-diffusion.cpp's
image and video jobs, which Gufo doesn't serve, and no key multi-gufo needs. It rewrote the job
tracker behind `/v1/videos` to follow both; a real Gufo video ran through it on 2026-12-31: an
image request that needed the video model's place waited 682 s, until the video was rendered and
downloaded. The service that test ran on has stayed on v287.

- The capacity router: `routing.router.use: capacity`, pools under
  `routing.router.settings.capacity.pools`, and `capacities` and `evict_cost` per model. It keeps
  busy models first, then unloads the cheapest by summed `evict_cost`. It measures nothing.
- `${PORT}` counts up from `startPort`. `cmdStop` stops a container; `unloadTimeout` (10 s by
  default) is how long it waits before killing the process.
- `checkEndpoint` is `/ready` here. `healthCheckTimeout` starts again whenever the reported load
  progress changes.
- It routes by the request's `model` for chat, responses, completions, messages, embeddings,
  rerank, speech, transcriptions, voices, image generation and edits, and `/v1/systemone`, and
  `/v1/realtime` by query. It doesn't route Gufo's experimental media routes
  ([#1458](https://github.com/mostlygeek/llama-swap/issues/1458)) or Gufo's TTS stream
  WebSocket: reach those through `/upstream/<model>/<path>`.
- Since v286 it routes `/v1/videos` by the `POST`'s `model`, and the job's other requests by its
  ID. It polls each job every 2 s and keeps the model from being swapped out or unloaded by its
  `ttl` until the job fails, is cancelled, or completes and is downloaded; `models.*.async.wait`
  (60 s by default, 0 without limit) bounds the wait for the download while another model waits.
  It follows only jobs created through `/v1/videos`, not through `/upstream/`, and reads only the
  job's `status` (`queued`, `in_progress`, `completed`, `failed`, …) and `progress`. Other media
  jobs still look idle: `busyCheck`
  ([#1253](https://github.com/mostlygeek/llama-swap/pull/1253)) would read Gufo's `jobs_*`.
- It already knows Gufo: a capability prober and a usage reader for draft rounds. The prober
  runs when a model becomes ready, isn't kept across restarts, and found only text input for
  Qwen4 (no images, tools or reasoning), so `gen` declares each model's `capabilities`: values
  configured win field by field over discovered ones. `/v1/models` renders them as
  `architecture`, flags (text in and audio out is `audio_speech`, so music declares no input),
  `context_window` and `meta.n_ctx`; the model's `metadata` goes under `meta.llamaswap`. Its
  `reasoning` block has only `supported_efforts` and `mandatory`, false for every configured
  model, so a text model's default effort goes in `meta.llamaswap.multi_gufo.reasoning_default`.
  `capabilities.voices` answers `GET /v1/audio/voices` as `{"voices": [...], "model": ...}`
  without loading the model, Gufo's `data` objects left out (MG-013).
- Selectors are names resolved to one of their `targets` on every request, never under
  `/upstream/`. `gen` writes one per class of the stack's `classes` (`at-least-small`, `-medium`,
  `-large`; MG-024) with the strategy `fit` (since v273): the target that unloads the lowest
  `evict_cost`, then the fewest models, then a loaded one, then the first listed. So a loaded
  target always wins, and the order of `classes` decides only among equals. `/v1/models` lists a
  selector with its `name`, `description`, `targets` and `type: selector`, and no capabilities.
  A client can count only on what all its targets have: in the example 524,288 tokens of context
  (why the 262,144 models have no class) and the reasoning levels low and high, with max for
  `at-least-medium`, and none and max for `at-least-large`. Without `reasoning_effort` the model
  that answers uses its own default: high, but xhigh for Muse Glimmer.
- `-validate` checks a config without starting; `-watch-config` reloads it on change, which is
  why `gen` writes the file in one rename and leaves an identical one alone: a reload unloads
  every model, then loads `preload` again. On SIGTERM it stops every model it started.
- Contributing: open or join an issue before new functionality and offer the PR there; a bug fix
  with a test can go straight to a PR. Squash, follow `docs/development/commit-rules.md` (it ends
  with an `ai: <model>` line), add a KB guide under `docs/kb/guides/` for a config option, name
  tests `TestProxy_…`, and review it yourself first: their AI reviewers are a scarce resource.
