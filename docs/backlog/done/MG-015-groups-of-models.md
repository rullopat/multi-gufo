# Groups of models, and more text models in the example

**Code:** MG-015
**Status:** Done, 2026-12-21

## Story

As someone setting up the stack, I want to pull a named set of models, so that the default is
one model of each kind and a larger set adds the rest, text models for when a task needs more
than `chat` among them, without naming them all.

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

## After 0.2.0 (2026-12-21)

`extended` had only the text models: a client defaulting to it got a Speech setting with only
Base, which needs a recording with every request, and no music. It now holds every model of the
Strix Halo's own stack but the two Q8 variants: 17 models, about 803 GB.

- `speech` is Qwen3-TTS CustomVoice (nine named voices), downloaded from its pinned `source`
  into `~/models`, in `default` too; `speech-design` (VoiceDesign) is the other path
  checkpoint, and Base becomes `speech-clone`.
- `image-full` (Qwen-Image 2.1, 40 steps), `music` (YuE2 3B) and `guard` (Qwen3Guard-Gen 4B,
  from the `qwen3_guard` extension) join `extended`.
- `extended-q8` is `extended` plus the Q8 variants of Qwen4 35B-A3B and Qwen3.8 27B
  (`qwen4-35b-q8`, `qwen3.8-27b-q8`): 19 models, about 900 GB, the Strix Halo's stack.
- The example now warns that its path models don't exist until pulled; its test accepts that
  warning and no other.
