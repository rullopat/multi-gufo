# Backlog

One story per file, `MG-NNN-short-slug.md`, in `todo/` (ready), `draft/` (an idea that needs
research or a decision) or `done/`. Move the file when its state changes; IDs are never reused.

## Where things stand (2027-01-01)

[MG-001](done/MG-001-first-run-on-strix-halo.md) is done: the example stack, plus Qwen3-TTS's
CustomVoice and VoiceDesign served by path, ran end to end on the Strix Halo through one
llama-swap address. Its Results section has each model's load time, memory and speed, and what
changed: a `gpu_queues` pool, models given as paths, and `Prefer: wait` not holding video jobs.
[MG-002](done/MG-002-measure.md) is done too: `multi-gufo measure` measured every model's memory
and GPU queues, wrote them into the stack, and chat now runs its full 262,144-token context.
[MG-011](done/MG-011-every-gufo-model.md) put every kind of Gufo model in the stack, 17 in all:
`qwen4-35b` (also answering to `chat`) is the default, Qwen4 35B-A3B with a 1M context, beside Qwen3.8 Flash-Next and 27B (`qwen38-…`), Inkling,
DeepSeek V4.1 Flash (1M, streamed), Qwen-Image 2.1 and YuE2 music.
[MG-003](done/MG-003-llama-swap-service.md) runs llama-swap as a systemd user service
(`multi-gufo service -install`) and comes back after a reboot with `loginctl enable-linger`.
[MG-012](done/MG-012-gufo-0.44-and-mistral5-nano.md) moved the stack to Gufo 0.44.0 and added
Mistral 5 Nano 95B-A7B Preview (Gufo's NemoChonk Nano), 18 models in all.
[MG-004](done/MG-004-a-remote-client-uses-the-stack.md): an agent app on another machine chats
through the stack; its media settings need a provider that sorts the models by kind.
[MG-013](done/MG-013-capabilities-in-the-listing.md): `/v1/models` says each model's kind,
route, inputs and outputs, context and reasoning levels, loaded or not, for that provider.
[MG-006](done/MG-006-ci.md): CI checks every push, and the example's configuration against
llama-swap's release and its schema.
[MG-009](done/MG-009-extensions-in-the-stack.md): `pull` installs the Gufo extensions the
models come from; Qwen3Guard-Gen-4B is the stack's first decision model, 19 in all.
[MG-010](done/MG-010-models-by-path.md): a model given as a path takes a pinned Hugging Face
`source`, which `pull` downloads and checks.
[MG-014](done/MG-014-choose-the-models.md): `gen` serves the models installed, so a stack can
list more than you pull; [the quick start](../quickstart.md) walks through every step.
[MG-015](done/MG-015-groups-of-models.md): `groups` in the stack; the example's `default` is one
model of each kind, and `extended` adds the other text, speech, image, music and safety models.
[MG-016](done/MG-016-gufo-0.45-and-llama-swap-v286.md) moved the stack to Gufo 0.45.0 and
llama-swap v286, which keeps a video model loaded while its job runs: video goes through
`/v1/videos`.
[MG-017](done/MG-017-sets-of-models.md): `sets` lists the models llama-swap may keep loaded
together, and `measure -sets` checks them: the 40 tightest sets fit.
[MG-019](done/MG-019-two-contexts-per-model.md): the 1M-context models come with half their
context and, as `<name>-1m`, with all of it; `chat` now answers while a video renders.
[MG-020](done/MG-020-reasoning-default-in-the-listing.md): `/v1/models` says the reasoning
effort each text model uses by default, and lists only the levels it really has.
[MG-021](done/MG-021-more-kinds-of-models.md): 27 more entries in the example, from Gufo's
extensions, measured on the Strix Halo, twelve of them downloaded through `pull`'s new
`sources`. The example's groups are named for their purpose: `default` (one model of each of
Gufo's types), `recommended`, `fine-tuning`, `all`.
[MG-022](done/MG-022-keep-only-some-models.md): `multi-gufo keep NAME...` deletes the installed
models outside the models or groups named, after listing them and asking.
[MG-023](done/MG-023-clear-prompt-caches.md): `multi-gufo clear` deletes prompt caches on disk,
those of the models named or those no installed model owns.
[MG-024](done/MG-024-ask-for-a-size-of-model.md): `classes` in the stack; a client can ask for
`at-least-small`, `at-least-medium` or `at-least-large`, and a loaded model that is large enough
answers.
The Strix Halo runs llama-swap v287 since 2026-12-31, after a video rendered through it.
[MG-025](done/MG-025-measure-what-loading-takes.md): `measure` counts the weights' file a model
keeps in memory while it loads.
[MG-026](done/MG-026-gufo-0.46-and-clef-2.md) moved the stack to Gufo 0.46.0 and added Cloudflare's
Clef-2, now the default decision model (`decide`).
[MG-027](done/MG-027-keep-long-conversations.md): Mistral 5 Nano, Inkling, Qwen3.8 27B and
Muse Glimmer keep a long conversation when another one cuts in and when they are unloaded.
[MG-028](done/MG-028-what-a-model-is-for.md): `/v1/models` says which speech models clone a
voice, and what the decision models and the one that draws are for.

## Next actions, in order

1. [MG-005](todo/MG-005-llama-swap-media-routes.md) **llama-swap PR**: route Gufo's media
   endpoints by model. [#1469](https://github.com/mostlygeek/llama-swap/pull/1469), by the
   issue's author, works here (tested 2026-12-21); it waits for the maintainers.
   [#1569](https://github.com/mostlygeek/llama-swap/pull/1569) (2026-12-28) routes the same
   routes through v286's job tracker. Its checks pass, and the maintainer would rather wait until
   Gufo's routes are stable.
2. [MG-008](todo/MG-008-job-aware-unloading.md) **Don't unload a model mid-job**: done for
   video by llama-swap v286. Gufo 0.45.0 reports its jobs in `/ready`; music, sound effects,
   upscaling and 3D wait for llama-swap to read them
   ([llama-swap#1252](https://github.com/mostlygeek/llama-swap/issues/1252)), or for #1569,
   which follows music, sound effect and 3D jobs.

[MG-007](done/MG-007-llama-swap-videos.md), `/v1/videos` in llama-swap, was done upstream in v286.

Drafts:

- [MG-018](draft/MG-018-two-machines.md) **Two machines through one llama-swap**
  ([#2](https://github.com/rullopat/multi-gufo/issues/2)): proposed in
  [ADR-0002](../decisions/ADR-0002-two-machines-through-one-llama-swap.md); waits for a second
  machine to test on.

## Story format

```md
# Title

**Code:** MG-000
**Status:** Todo | Draft | Done

## Story

As [someone], I want [...], so that [...].

## Scope

- ...

## Acceptance

- ...

## Notes

- ...
```
