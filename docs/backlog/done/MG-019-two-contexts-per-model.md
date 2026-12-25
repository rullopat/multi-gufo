# Two context sizes for the 1M-token models

**Code:** MG-019
**Status:** Done

## Story

As the stack's user, I want to choose between half and all of a model's 1M-token context, so
that `chat` stays loaded and answers while a video renders, and a very long conversation is
still possible.

## Scope

- The example's five models with a 1,048,576-token context each come twice: the plain name with
  524,288 tokens, and `<name>-1m` with all of it. One download serves both; no code changes.
- `guard` takes 3 GPU queues, not the 5 a `decision` model gets by default.

## Results (2026-12-25, Gufo 0.45.0)

- Measured twice alone at 524,288 tokens, the higher kept: `chat` 53 GiB, set to 56 since
  Gufo's estimate of its context moves by about 3 GiB between loads; `inkling-2-mini` 52,
  `mistral5-nano` 74, `deepseek-v4.1-flash` 109, `qwen4-35b-q8` 69.
- `chat` and `minimax-h3` fit together, at 108 of 112 GiB and 8 of 8 GPU queues. The ten
  tightest sets all fit (`measure -sets -n 10`), 6–19 GiB under their declared figures.
- Through llama-swap, `chat` answered ten short requests during a 5 s 512x512 render, neither
  model unloaded: 20–36 tokens/s, against about 100 alone. The render took 694 s, against 660.
- DeepSeek gains little: its expert cache takes the memory, so half the context makes room only
  for `embed` or `rerank`.
- `guard` held 3 compute queues while loading, answering, and answering four requests at once;
  it now fits beside an image, video or music model.

## Limits

- llama-swap routes by name, not by the prompt's length: the client chooses the size.
- Each name has its own prompt cache. A conversation that moves is read again from the start,
  and `chat` and `chat-1m` don't fit together, so moving also loads a model.
- Not tested: a conversation near 524,288 tokens during a render.

## Names (0.4.1)

Every model in the example is named after itself, with what it is for as an alias: `chat` is now
`qwen4-35b`, `image` is `qwen-image-2.1-turbo`, and `minimax-h3` also answers to `video`. The
names above are the old ones, which still work. `gen` now passes a video model's aliases to
Gufo, which refused `video` before, and `pull` and `measure` take aliases.
