# Each model's capabilities in the listing

**Code:** MG-013
**Status:** Todo

## Story

As a client of the stack (the client, Pi, any OpenAI-compatible app), I want `/v1/models` to say
what each model does and where to send it, loaded or not, so that I can put every model under
the right setting without loading it or being told.

## Scope

- `gen` writes llama-swap's `capabilities` for each model from its modality (llama-swap v284
  `docs/config-schema.json`): `in` and `out`, `embeddings`, `reranker`, `context` (from
  `--context`, or the model's native context) and `reasoning_efforts` for text models, and
  `voices` for speech models, so that listing voices loads nothing (CustomVoice's nine names,
  `voice-design`, `voice-clone`).
- llama-swap renders them in `/v1/models` as `architecture.input_modalities` /
  `output_modalities`, `capabilities` flags, `context_window` and `meta.n_ctx`.
- `metadata` (under `meta.llamaswap`): the model's Gufo modality and route, with the
  `/upstream/<model>/…` paths for video and music; `internal/clients.Routes` has them.
- llama-swap calls any model with text in and audio out `audio_speech`, music too: the
  modality in `metadata` tells them apart.
- Every key must be in llama-swap's schema; `-validate` the generated example.

## Acceptance

- With only the default model loaded, `/v1/models` gives every model's kind, route and, for
  text models, its context window; `/v1/audio/voices?model=speech` answers without loading it.
- The client's multi-gufo provider (the client's tracker)
  can sort the models from the listing alone.

## Notes

- llama-swap still discovers capabilities from Gufo once a model is ready; what's discovered
  wins over what's configured.
