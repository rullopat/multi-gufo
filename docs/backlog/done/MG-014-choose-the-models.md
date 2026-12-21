# Choose the models, and a quick start

**Code:** MG-014
**Status:** Done, 2026-12-21

## Story

As someone setting up the stack, I want to install only the models I want and follow one page
from a fresh machine, so that I don't need 300 GB of disk or the whole README to start.

## Results (2026-12-21)

- `pull NAME...` already installed only the models named, but `gen` refused the stack while any
  model wasn't installed, so choosing meant deleting models from the stack file.
- Now `gen`, `clients` and `measure` (without names) take only the installed models: a Gufo
  model in the store, or a path that exists (`gufo.Store.Has`, `stack.Stack.Only`). The others
  are named in a warning, a preload that isn't installed is dropped with one, and `gen` fails only
  when no model is installed or an installed one lacks a component it names. The stack file can
  stay a full menu.
- [docs/quickstart.md](../../quickstart.md): host setup, Podman, multi-gufo (`go install`,
  checked) and llama-swap with its checksum, the example's models with their download sizes,
  `pull` of a chosen few, `gen`, the service, a first request, clients, and what to run later.
  Linked from the top of the README.
- On the machine every model is installed, so the generated configuration is unchanged.
