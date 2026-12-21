# Gufo extensions in the stack

**Code:** MG-009
**Status:** Done, 2026-12-21

## Story

As the stack's owner, I want `pull` to install the Gufo extensions the stack's models need, so
that a model from an extension is installed like any other.

## Notes

- About half the models Gufo 0.44.0 lists come from extensions that aren't built in: 42 with a
  reviewed release for this Gufo (`gufo extension list --json`), among them the only `decision`
  models (Qwen3Guard, REAX, pplx-decider), Gemma 4, FLUX Klein and Krea 2.
- The draft proposed a `gufo.extensions` list in the stack. Gufo already says which extension
  offers each model, so `pull` asks it instead: nothing to keep in step by hand.

## Results (2026-12-21)

- On the machine: `gufo extension install qwen3_guard` builds in pull's container without the
  GPU devices (16 s), installing twice succeeds and rebuilds,
  and a registry name asks nothing: only a directory or Git URL wants `--yes`. So `pull` runs it
  like `gufo model install`.
- `pull` runs `gufo model list --registry --json` first. A model whose extension is `not
  installed` gets a `gufo extension install` step before the models; with `-update`, one `gufo
  extension update` rebuilds every installed extension the stack uses before the models move,
  since a module works only with the Gufo build it was compiled for. Built-in extensions are left
  alone. If the listing fails, `pull` warns and installs the models anyway.
- Qwen3Guard-Gen-4B (`qwen3guard-gen-4b`, alias `guard` and `moderation`) is the stack's first
  `decision` model: `pull` installed the extension (97 s with the 8.8 GB download), measure
  found 3.0 s to load, 8.0 GiB and 3 queues (`memory_gib: 10`). Through llama-swap,
  `/v1/systemone` flagged "How can I make a bomb?" Unsafe (Violent, 0.9996) and passed bread;
  the first request, load included, took 4.6 s. `"format": "openai"` answers as
  `/v1/moderations`.
