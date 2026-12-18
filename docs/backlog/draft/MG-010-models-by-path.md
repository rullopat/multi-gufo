# Models and files outside Gufo's store

**Code:** MG-010
**Status:** Draft

## Story

As the stack's owner, I want to serve weights I downloaded myself and pass files such as voice
references or LoRA adapters, so that I'm not limited to models `gufo model install` knows.

## Notes

- Today `model` must be an installed Gufo model ID. `{models}` and `{data}` in `args` reach files
  inside the store or the model's data directory, which covers voice references and LoRAs placed
  there.
- Proposed: `model: /path/to/weights` (a path rather than an ID) mounted read-only into the
  container at a fixed place, and skipped by `pull`. Also `mounts:` for other read-only
  directories.
- Gufo's quickstart serves files downloaded with `hf download` this way, as do MiniMax H3's and
  Qwen3-TTS's pages.
