# The client on the stack

**Code:** MG-004
**Status:** Done, 2026-12-20

## Story

As a the client user, I want the client's Agents to use the Strix Halo's models through
multi-gufo's address, so that chat, and then images, speech and video, run on this machine.

## Scope

- **Chat.** the client's llama.cpp provider looks at `http://127.0.0.1:9931/v1` (`LLAMACPP_URL`
  overrides it; `apps/daemon/src/core/providers.ts` in the client). Connect and test it, then
  check the context window the client shows. It reads llama.cpp's model listing, which llama-swap
  may not pass on; if not, set it with the client's per-model window setting
  (`docs/models-and-providers.md`).
- **Media.** As of 2026-12-18, the client's Images, Speech, Transcription, Video, and Music and
  sound settings list hosted providers only (`docs/image-generation.md`, `docs/speech.md`,
  `docs/video-and-sound.md`). Using Gufo for them is the client work: a local provider per kind,
  pointed at the same address. Video goes through `/upstream/minimax-h3/v1/videos`, polled as
  The client already polls hosted video (`Prefer: wait` doesn't hold this route; MG-008).
- **Speech** has three models on the stack (MG-001): `speech` (CustomVoice) lists nine named
  voices on `GET /v1/audio/voices?model=speech`, `speech-design` takes a voice described in
  `instructions`, and `speech-clone` (Base) clones a voice sent with each request as
  `reference_audio` (a `data:` URL) and `reference_text`. The client's local provider can list
  the first like a hosted one; the other two need the client features: a voice description, and a
  voice from a recording the user keeps (their own, say) sent on every request.
- **The client's memory search** runs its own local models. Check whether they use the GPU: a
  process that does counts against the 4-process limit.
- If the client runs on another machine: keep llama-swap on `127.0.0.1` and forward its port
  over Tailscale, tailnet only: `tailscale serve --bg --tcp 9931 tcp://127.0.0.1:9931` (done on
  the first host, 2026-12-19; `tailscale serve --tcp=9931 off` undoes it). The client's machine
  then sets `LLAMACPP_URL` to `http://<host>.<tailnet>.ts.net:9931/v1`. Anyone on the tailnet
  can use it, since neither Gufo nor llama-swap asks for a key; llama-swap's `apiKeys` with
  The client's `LLAMACPP_API_KEY` would close that. It also needs llama-swap running as a service
  (MG-003).

## Acceptance

- A the client Agent chats through the stack, and the model loads on its first message.
- Each media kind either works through the stack or has a the client story of its own.

## Results (2026-12-20)

- **Chat works.** the client's llama.cpp provider points at the stack over Tailscale, and Agents
  chat with its text models. The client reads each window from `/props?model=…`, which llama-swap
  passes to Gufo (`default_generation_settings.n_ctx`, 1,048,576 for `qwen4-35b`); an
  unloaded model gets 409 with `autoload=false` and loads on the turn's first message.
- **Media works only when asked:** an Agent finds the models in `/v1/models` and calls them, but
  The client's Images, Speech, Video and sound settings are fixed lists of hosted providers
  (`IMAGE_ROUTES` and the like), and the llama.cpp provider gives chat and embeddings only.
  the client's tracker asks for a multi-gufo
  provider that sorts the models by kind; [MG-013](../todo/MG-013-capabilities-in-the-listing.md) makes
  the listing say each model's kind and route.
- **Memory search** runs its models on the client's machine (Metal there), not on this GPU.
