# What a model is for in the listing

**Code:** MG-028
**Status:** Done

## Story

As an app that sorts the stack's models by what `/v1/models` says, never by their names, I want
it to say which speech models clone a voice, which text model draws, and what each decision
model answers, so that I can offer each one for what it does.

## Scope

- `capabilities.reference_audio` in the stack, for speech models: `required` (Qwen3-TTS Base) or
  `optional` (VoxCPM2, OmniVoice, Drama-3, which also speak without a recording).
- `capabilities.task`, for what `serve` doesn't say: `picture-to-svg` for a text model;
  `questions`, `moderation` or `personal-data` for a decision model.
- `capabilities.questions`, for a model whose task is `questions`: `noul` (yes or no), `choice`,
  `score`, `locate` (a span of the text), `box` and `boxes` (places in a picture).
- `gen` writes the three under `metadata.multi_gufo`, which llama-swap lists as
  `meta.llamaswap.multi_gufo`; `validate` checks them, and the clients' guide explains them.
- Drama-3 lists its two voices, `default` and `voice-clone`. Without them in the stack,
  `GET /v1/audio/voices?model=fish-drama-3` loaded the model and unloaded the chat model for it; a
  test now checks that every speech model in the example states its voices.

## Why not `voice-clone` among the voices

A speech request may name only a voice its model lists: VoxCPM2 and OmniVoice answer
`"voice": "voice-clone"` with a 400 (`invalid_voice`), reference or not. Without `voice`, all
four clone the `reference_audio` a request sends.

## Results (2027-01-01)

Read in Gufo 0.46.0's source and its extensions', and tried through the service with VoxCPM2,
OmniVoice and Qwen3Guard-Gen 4B:

- The recording is a WAV, PCM16 or float32, of at most 30 seconds, in base64, alone or after
  exactly `data:audio/wav;base64,`. `data:audio/x-wav;base64,` is a 400, and so is any other format.
- `reference_text` is needed too, unless `voice_clone_mode` is `speaker_embedding_only`, which
  OmniVoice and Drama-3 refuse.
- `voice-design` doesn't mean the same everywhere: Qwen3-TTS VoiceDesign and VoxCPM2 take a
  description in any words, OmniVoice only its own items (`male`, `elderly`, `low pitch`, …), and
  answers anything else with a 500 that lists them.
- llama-swap v287, given the example's configuration, lists the fields for the ten models of them
  installed here.

## Limits

- The fields are copied by hand from Gufo and its extensions: check them when the image changes.
- A stack that doesn't set them lists nothing: clients must treat that as unknown.
