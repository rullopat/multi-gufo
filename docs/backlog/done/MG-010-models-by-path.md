# Models and files outside Gufo's store

**Code:** MG-010
**Status:** Done, 2026-12-21

## Story

As the stack's owner, I want to serve weights I downloaded myself and pass files such as voice
references or LoRA adapters, so that I'm not limited to models `gufo model install` knows.

## Notes

- Done on 2026-12-19, for MG-001's speech models: `model` may be a path (`/`, `~`, `./`,
  `../`), mounted read-only at `/weights/<name>` in the container, and without `components`.
  Pinning and downloading such weights were left for later (by hand, a `REVISION` file beside
  them).
- Before that, `model` had to be an installed Gufo model ID. `{models}` and `{data}` in `args` reach files
  inside the store or the model's data directory, which covers voice references and LoRAs placed
  there.
- Gufo's quickstart serves files downloaded with `hf download` this way, as do MiniMax H3's and
  Qwen3-TTS's pages.

## Results (2026-12-21)

- `gufo model install owner/name` resolves only owners an extension registers (`loom-fun` on
  0.44.0), and the gufo-runtime image has no `hf` or Python, so multi-gufo downloads itself:
  `internal/hub`, standard library only. It lists the repository at the commit
  (`/api/models/<repo>/tree/<commit>?recursive=true`, following `Link` pages), fetches each file
  from `/resolve/<commit>/`, and checks it against the SHA-256 the Hub records for LFS files or
  the Git object ID for the rest, writing beside the file and renaming once checked.
- A model given as a path takes `source: owner/name@<40-hex commit>`; a branch or tag is
  refused. `pull` downloads it into the path, skipping files already right; without `source` it
  leaves the path alone as before.
- On the machine, the two Qwen3-TTS checkpoints got their `REVISION` pins as `source`: `pull`
  found all 13 files of each already right (8.6 GB hashed in 5.9 s). A fresh download of
  CustomVoice took 56 s for 4.2 GiB and matched the earlier `hf download` file for file.
- `mounts:` for other directories is dropped: nothing in the stack needs one, and `{data}` and
  `{models}` in `args` reach voice references and LoRAs placed there.
