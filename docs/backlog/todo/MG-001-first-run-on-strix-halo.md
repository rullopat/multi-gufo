# First run on the Strix Halo

**Code:** MG-001
**Status:** Todo

## Story

As the person running the client on a Strix Halo, I want the example stack to run end to end on
that machine, so that every model answers through one llama-swap address and we know which of
multi-gufo's assumptions hold.

## Scope

1. **Host**, as gufo-org/toolboxes `docs/host-configuration.md` says (summary in AGENTS.md):
   `sudo scripts/strix-halo-host.sh apply`, the kernel options and the BIOS, a reboot, then
   `scripts/strix-halo-host.sh check` passes.
   Then `gufo diagnose` in the container passes, using the `podman run` line in Gufo's README.
2. **Build**: Go 1.26 or later, `go test ./...`, `go build -o bin/multi-gufo ./cmd/multi-gufo`.
3. **llama-swap v284** from its GitHub release; check the archive against the release's
   checksums file.
4. **Stack**: `cp examples/strix-halo.yaml multi-gufo.yaml`. Set `npu` (is
   `/dev/accel/accel0` there?) and `selinux` (Fedora) for this host. Drop the models you don't
   want: Qwen-Image's license is non-commercial. MiniMax H3 isn't gated (`MiniMaxAI/MiniMax-H3`,
   checked 2026-12-19); `HF_TOKEN` only raises Hugging Face's rate limits.
5. `multi-gufo validate`, then `multi-gufo pull`. That's hundreds of GB: `pull chat speech
   transcribe` first.
6. `multi-gufo gen`, then `llama-swap -config llama-swap.yaml -validate`.
7. `llama-swap -config llama-swap.yaml -watch-config -listen 127.0.0.1:9931`, then one request
   per model, watching `podman ps` and llama-swap's log:

```sh
B=http://127.0.0.1:9931
curl -s $B/v1/models | jq -r '.data[].id'
curl -s $B/v1/chat/completions -H 'Content-Type: application/json' \
  -d '{"model":"chat","messages":[{"role":"user","content":"Say hi"}]}'
curl -s $B/v1/embeddings -H 'Content-Type: application/json' -d '{"model":"embed","input":"hello"}'
curl -s $B/v1/rerank -H 'Content-Type: application/json' \
  -d '{"model":"rerank","query":"cat","documents":["a cat","a car"]}'
curl -s "$B/v1/audio/voices?model=speech"      # pick a voice for the next line
curl -s $B/v1/audio/speech -H 'Content-Type: application/json' \
  -d '{"model":"speech","voice":"VOICE","input":"Hello from Gufo."}' -o hello.wav
curl -s $B/v1/audio/transcriptions -F model=transcribe -F file=@hello.wav
curl -s $B/v1/images/generations -H 'Content-Type: application/json' \
  -d '{"model":"image","prompt":"a red fox in snow"}'
curl -s $B/upstream/minimax-h3/v1/videos -H 'Prefer: wait' -H 'Content-Type: application/json' \
  -d '{"model":"minimax-h3","prompt":"a red fox in snow","size":"512x512","seconds":5}' -o fox.mp4
```

If the speech model lists no voices, it is a voice-cloning checkpoint: put a reference clip and
its text in its data directory and add `--voice name={data}/ref.wav --voice-text
name={data}/ref.txt` to its `args`.

## Acceptance

Every model answers once through `127.0.0.1:9931`, loading on demand, and each assumption below
is confirmed, or fixed in the code with a test:

- [ ] `--model <id>` works for every modality, video included (MiniMax H3's page passes a
      directory).
- [ ] `/ready` answers on every modality, not only text.
- [ ] `rerank`, `tts`, `asr`, `image` and `embedding` accept `--served-model-name`.
- [ ] `serve video` takes `--root` and `--ttl` as the example passes them.
- [ ] Unloading: `podman stop -t 10` can outlast llama-swap's 10 s `unloadTimeout`. If
      llama-swap kills the process instead, have `gen` set `unloadTimeout: 20` on container
      models.
- [ ] The GPU queue budget works across containers: each server logs `queue_budget`, and with
      4 models loaded `/sys/class/drm/card*/device/gpu_busy_percent` falls to about 0 at idle.
- [ ] Eviction follows the pools: with chat loaded, ask for the image model, then the video
      model, and `podman ps` shows what llama-swap says is running.
- [x] `pull` gets `HF_TOKEN` into the container (`-e HF_TOKEN` copies it by name): seen in the
      environment of `gufo model install minimax-h3` on 2026-12-19.
- [ ] The command llama-swap logs for each model is the one `gen` wrote (quoting, `${PORT}`).
- [ ] Docker is untested anywhere: leave it unless needed.

## Notes

- Some BIOSes can't set the GPU's memory to 512 MiB: on the first host its minimum is 1 GiB, which
  is fine since the GTT carries the models.
- Omarchy on systemd-boot builds the kernel command line from `/etc/kernel/cmdline`, its
  defaults, then `/etc/cmdline.d/*.conf` in name order, and its own `amd-gpu-memory.conf` sets
  `ttm.pages_limit` lower than ours. Leave that file to Omarchy and add ours after it:
  `sudo omarchy-boot-cmdline set strix-halo-gufo amdgpu.gttsize=126976
  ttm.pages_limit=32505856`, `sudo omarchy-boot-rebuild`, then reboot; the last value wins.
  Kernel updates keep it: the pacman hook rebuilds from the same files. `check` reads the last
  value and `/sys/module/ttm/parameters/pages_limit`.
- llama-swap v284's `-validate` passes on `gen`'s output for the example, generated against the
  test store (`internal/gufo/testdata/store`) before any model was pulled.
- `gen` refuses the whole stack while any model isn't installed, so pulling a few models first
  doesn't let llama-swap start with them. Only models with `components` need the store to
  write their command: consider generating the others anyway, or a flag that leaves out
  uninstalled models.
- Write down the memory each model showed (`mem_info_gtt_used`, `free -g`): MG-002 starts from
  those numbers.
- The model IDs in the example exist in Gufo v0.43.0 (checked in each model's `extension.json`).
