# A client on another machine uses the stack

**Code:** MG-004
**Status:** Done, 2026-12-20

## Story

As the user of an agent app on another machine, I want it to use the Strix Halo's models
through multi-gufo's address, so that chat, and then images, speech and video, run on this
machine.

## Scope

- **Chat.** Point the app's llama.cpp-style provider at `http://127.0.0.1:9931/v1`, or the
  forwarded address below, and check the context window it shows. Such providers read it from
  llama.cpp's model listing or `/props`, which llama-swap may not pass on.
- **Media.** Apps with fixed lists of hosted image, speech and video providers need a local
  provider per kind, pointed at the same address. Video goes through
  `/upstream/minimax-h3/v1/videos`, polled like a hosted video job (`Prefer: wait` doesn't hold
  this route; MG-008).
- **Speech** has three models on the stack (MG-001): `speech` (CustomVoice) lists nine named
  voices on `GET /v1/audio/voices?model=speech`, `speech-design` takes a voice described in
  `instructions`, and `speech-clone` (Base) clones a voice sent with each request as
  `reference_audio` (a `data:` URL) and `reference_text`. A client lists the first like a hosted
  one; the other two need a voice description, or a recording the user keeps sent on every
  request.
- A client's own local models (memory search, say) count against the 4-process GPU limit if
  they run on this machine.
- From another machine: keep llama-swap on `127.0.0.1` and forward its port over Tailscale,
  tailnet only: `tailscale serve --bg --tcp 9931 tcp://127.0.0.1:9931` (done on the first host,
  2026-12-19; `tailscale serve --tcp=9931 off` undoes it). The client then uses
  `http://<host>.<tailnet>.ts.net:9931/v1`. Anyone on the tailnet can use it, since neither Gufo
  nor llama-swap asks for a key; llama-swap's `apiKeys` would close that. It also needs
  llama-swap running as a service (MG-003).

## Acceptance

- An agent on another machine chats through the stack, and the model loads on its first message.
- Each media kind either works through the stack or needs work in the client.

## Results (2026-12-20)

- **Chat works** over Tailscale with the client's llama.cpp provider. It reads each window from
  `/props?model=…`, which llama-swap passes to Gufo (`default_generation_settings.n_ctx`,
  1,048,576 for `qwen4-35b`); an unloaded model gets 409 with `autoload=false` and loads on the
  turn's first message.
- **Media works only when asked:** an agent finds the models in `/v1/models` and calls them, but
  the client's image, speech and video settings list hosted providers only, and a llama.cpp
  provider gives chat and embeddings only. A provider that sorts the models by kind is client
  work; [MG-013](MG-013-capabilities-in-the-listing.md) makes the listing say each model's kind
  and route.
- **Memory search** ran on the client's own machine, not on this GPU.
