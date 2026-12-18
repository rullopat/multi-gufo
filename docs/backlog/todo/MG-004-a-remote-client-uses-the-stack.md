# The client on the stack

**Code:** MG-004
**Status:** Todo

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
  The client already polls hosted video, or held open with `Prefer: wait` (MG-008).
- **The client's memory search** runs its own local models. Check whether they use the GPU: a
  process that does counts against the 4-process limit.
- If the client runs on another machine, llama-swap must listen beyond localhost: set its
  `apiKeys` first, since Gufo has no authentication.

## Acceptance

- A the client Agent chats through the stack, and the model loads on its first message.
- Each media kind either works through the stack or has a the client story of its own.
