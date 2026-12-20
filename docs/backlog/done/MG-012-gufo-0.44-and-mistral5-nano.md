# Gufo 0.44.0 and Mistral 5 Nano

**Code:** MG-012
**Status:** Done

## Story

As the stack's user, I want it on Gufo 0.44.0 with the model it adds, a preview of Mistral 5
Nano, so that I can pick a fast large MoE that reads images, and Qwen4 reads long prompts faster.

## Scope

- Move `gufo.image` to `gufo-runtime:0.44.0`, in the example too. No installed model's pins
  changed between 0.43.0 and 0.44.0 (`models.lock.json`), so `pull -update` should move nothing.
- Add `nemochonk-nano-95b-a7b-q4` as `mistral5-nano-95b`, aliases `mistral5-nano` and
  `nemochonk-nano`: Gufo calls it NemoChonk Nano 95B-A7B, a preview of Mistral 5 Nano.
  Unsloth's UD-Q4_K_XL, its MTP layer (`mtp`, `--mtp-model`, `--speculative mtp`) and its
  vision projector, about 57 GB. 1,048,576 tokens of native context.
- Its K/V rows are mapped as they are written, so its memory grows with the context instead of
  being reserved at load: measure it loaded and after a long prompt, and set `memory_gib` from
  the second.
- Check that every text model still loads and answers on 0.44.0.

## Acceptance

- `mistral5-nano-95b` answers through llama-swap by each name, with text and with an image.
- Its `memory_gib` covers a long conversation, and the other text models answer on 0.44.0.

## Notes

- Licence: the Mistral 5 Ecosystem Open Weight License; model-as-a-service providers and
  companies with over $1B in revenue need another.
- `reasoning_effort` takes `low`, `high` (default) and `max`; off asks for `low`.
- Gufo's figures (Strix Halo, 2026-12-19/20): 61–70 GiB; about 2,260 tok/s reading and 62 tok/s
  writing with MTP (36 without); 1,300 and 52 at a 1M-token depth.

## Results (2026-12-20)

- `gufo-runtime:0.44.0` is the stack's image. `pull -update` reported all 18 models up to date,
  and the seven other text models loaded and answered through llama-swap on it.
- Mistral 5 Nano downloaded in 527 s (60.3 GB). `pull` needed no code change: the stack takes
  `components: [mtp, mmproj]`, and Gufo's `installed.json` gives the options.
- `measure`: ready in 28.6 s, 61.6 GiB loaded, 10.7 GiB of state still to fill at 1M tokens:
  `memory_gib` 79, 3 GPU queues.
- A 1,039,426-token prompt read in 577 s (1,803 tok/s) and wrote at 30 tok/s; GTT rose 11.2 GiB
  to 81.4 GiB with nothing else loaded, so 79 covers the model at a full context.
- All three names answered; an image was described correctly (402 prompt tokens, 0.7 s).
  Writing code: 55 tok/s with MTP.
- Quoting one record from tens of thousands of near-identical ones: 6 of 8 right at 100K tokens,
  the same as Qwen4 35B-A3B. Single tries missed at 62K, 520K and 1M tokens, so long-context
  recall is no better than that.
- Pi lists it, with thinking `off` mapped to `low`: the model always thinks a little.
