# Groups of models, and more text models in the example

**Code:** MG-015
**Status:** Done, 2026-12-21

## Story

As someone setting up the stack, I want to pull a named set of models, so that the default is
one model of each kind and a larger set adds the other text models, for when a task needs more
than `chat`, without naming twelve models.

## Results (2026-12-21)

- `groups` in the stack names sets of models; a member is a model or another group. `pull` and
  `measure` take group names beside model names (`stack.Stack.Expand`), and `pull` with no names
  takes the group `default`, or every model when there is none, as before. `Validate` refuses a
  group named like a model, an empty one, a member listed twice or unknown, and groups that
  include each other.
- The example gains the newest of each of Gufo's other built-in text models, at Q4 where Gufo
  offers Q4 and Q8: Inkling 2 Mini, Qwen3.8 27B, Mistral 5 Nano 95B-A7B Preview (NemoChonk),
  Qwen3.8 Flash-Next and DeepSeek V4.1 Flash 1214 (only UD-IQ2_XXS fits; Q4 is 512.7 GB). Its
  `default` group is the seven models it had, about 226 GB; `extended` adds the five, about
  744 GB. Gufo's extension text models (Gemma 4, Muse-Glimmer, Nemotron, …) aren't measured
  here and stay out.
- Measured on Gufo 0.44.0, twice each, taking the higher reading: Inkling 69 GiB, Qwen3.8 27B 53
  (51 on 0.43.0), Mistral 5 Nano 83 (79), Flash-Next 108, DeepSeek 111 (110). The prompt state
  Gufo announces at load varies between loads (Qwen4: 15.1 to 20.0 GiB over four), so the
  example's `chat` plans for 67 GiB, not the 63 of 0.1.3.
- The test store gains the four models' real entries, so CI checks the 12-model example
  against llama-swap.
