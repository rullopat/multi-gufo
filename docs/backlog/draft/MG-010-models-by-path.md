# Models and files outside Gufo's store

**Code:** MG-010
**Status:** Draft

## Story

As the stack's owner, I want to serve weights I downloaded myself and pass files such as voice
references or LoRA adapters, so that I'm not limited to models `gufo model install` knows.

## Notes

- Done on 2026-12-19, for MG-001's speech models: `model` may be a path (`/`, `~`, `./`,
  `../`), mounted read-only at `/weights/<name>` in the container, skipped by `pull`, and without
  `components`. Still open: `mounts:` for other directories, and pinning or downloading such
  weights (today: by hand, a `REVISION` file beside them).
- Before that, `model` had to be an installed Gufo model ID. `{models}` and `{data}` in `args` reach files
  inside the store or the model's data directory, which covers voice references and LoRAs placed
  there.
- Gufo's quickstart serves files downloaded with `hf download` this way, as do MiniMax H3's and
  Qwen3-TTS's pages.
