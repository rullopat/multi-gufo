# The default reasoning effort in the listing

**Code:** MG-020
**Status:** Done

## Story

As an app that lets its user choose how much a model thinks, I want `/v1/models` to say which
level a request gets when it names none, and to list only the levels a model really has, so
that "the model's default" means something and no two choices do the same thing.

## Scope

- `capabilities.reasoning_default` in the stack: one of the model's `reasoning_efforts`, for
  text models only. `--reasoning-effort` and `--think off` in a model's `args` set the default
  too (`--think off` is `none`): `validate` refuses a stack where the two disagree.
- `gen` writes it as `metadata.multi_gufo.reasoning_default`, which llama-swap lists as
  `meta.llamaswap.multi_gufo.reasoning_default`. llama-swap's own `reasoning` block has only
  `supported_efforts` and `mandatory`. A default that isn't one of the model's listed levels
  is left out, with a warning from `validate`.
- The example says each text model's levels and default, from Gufo 0.45.0's source:

  | Models | `reasoning_efforts` | `reasoning_default` |
  | --- | --- | --- |
  | `qwen4-35b`, its `-1m` and `-q8` entries | none, low, high, xhigh | high |
  | `qwen3.8-27b`, `qwen3.8-27b-q8`, `flash-next` | none, low, medium, xhigh | xhigh |
  | `deepseek-v4.1-flash`, `-1m` | none, low, high, max | high |
  | `inkling-2-mini`, `-1m` | none, minimal, low, medium, high, xhigh | high |
  | `mistral5-nano`, `-1m` | low, high, max | high |

  Until now the Qwen3.8, DeepSeek and Inkling entries listed all seven efforts.

## Results (2026-12-28)

- llama-swap v286, given the example's configuration, lists the five rows above for the ten
  text models installed here, and no default for the other models.
- The other efforts still work: Gufo maps them (for Qwen3.8, high and max are xhigh; for
  DeepSeek, medium and xhigh are high; for Inkling, max is xhigh).

## Limits

- A stack without `reasoning_default` lists no default: clients must treat it as unknown.
- llama-swap's `reasoning.mandatory` is false for every configured model. A model that can't
  stop thinking (Mistral 5 Nano) shows it only by having no `none` among its levels; Inkling
  keeps `none`, its lowest level, though it still thinks a little there.
- The levels and defaults are Gufo's, copied by hand: check them when the image changes.
