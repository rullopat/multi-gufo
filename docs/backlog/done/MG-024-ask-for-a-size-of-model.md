# Ask for a size of model

**Code:** MG-024
**Status:** Done

## Story

As someone whose agents need a model of some size, not one in particular, I want them to ask for
the smallest that will do, so that a larger one already loaded answers instead of being unloaded
and loaded again.

## Scope

- `classes` in the stack: `small`, `medium` and `large`, each a list of text models in the order
  to load them. `validate` refuses another class, a model in two, one that isn't text, and a
  model named like a class's selector.
- `gen` writes a llama-swap selector per class, `at-least-small`, `at-least-medium` and
  `at-least-large`, over the installed models of that class and the larger ones, with the
  strategy `fit`. A class with none installed is answered by a larger one; without any, it gets
  no selector.
- `clients` lists the names with the models behind them.
- The example's classes:

  | Class | Models, in the order to load them |
  | --- | --- |
  | small | Qwen4 35B-A3B, Inkling 2 Mini, Qwen3.8 27B, Muse Glimmer 1.5 30B |
  | medium | Mistral 5 Nano, Qwen3.8 Flash-Next |
  | large | DeepSeek V4.1 Flash, Hy4.1 Flash |

  Their 1M and Q8 entries are in the same class, so that a loaded one answers too.
- Mistral 5 Nano comes before Qwen3.8 Flash-Next: in daily use it did better in all or almost
  all cases. Flash-Next answers only when it is already loaded: it needs as many GPU processes
  and queues and more memory, so loading it never unloads less.

## Results (2026-12-31)

llama-swap v286 with this machine's stack, its pools and memory figures, and a stand-in server for
each model. "Companions" are the embedder and the reranker.

| Loaded | `at-least-small` | `at-least-medium` | `at-least-large` |
| --- | --- | --- | --- |
| nothing | loads `qwen4-35b` | loads `mistral5-nano` | loads `deepseek-v4.1-flash` |
| `qwen4-35b` | answers | loads `mistral5-nano` in its place | loads `deepseek-v4.1-flash` in its place |
| `qwen4-35b`, companions | answers | loads `mistral5-nano` in its place, keeps the companions | loads `deepseek-v4.1-flash` in its place, keeps the companions |
| `mistral5-nano` | answers | answers | loads `deepseek-v4.1-flash` in its place |
| `deepseek-v4.1-flash`, companions | answers | answers | answers |

## Limits

- The choice is made on every request: when what is loaded changes, a conversation moves to
  another model, which reads all of it again.
- The names don't work under `/upstream/`.
- `/v1/models` says nothing of a selector's context, inputs or reasoning levels: a client works
  them out from the targets. The example's targets all read pictures and take tools, the
  smallest context is 262,144 tokens, and only those of `at-least-large` share reasoning levels:
  none, high and max.
- LFM3 1.7B has no class: its 32,768-token context is too far from the others'.
