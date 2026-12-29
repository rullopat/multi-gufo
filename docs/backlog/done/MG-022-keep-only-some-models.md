# Keep only some models

**Code:** MG-022
**Status:** Done, 2026-12-29

## Story

As someone who pulled more models than the machine serves, to try them, I want to say which
models or groups I keep and have the rest deleted, so that I get the disk back without finding
each model's files myself.

## Results (2026-12-29)

- `multi-gufo keep [-n] [-y] NAME...` deletes the stack's installed models that aren't the
  models, aliases or groups named. `pull GROUP` followed by `keep GROUP` leaves exactly that
  group. It takes no default: without a name it is a usage error.
- A model Gufo installed goes with `gufo model remove`, which also frees the files no other
  installed model uses. `gufo model clean --keep ... --delete` would do it in one command, but
  deletes the models the stack doesn't list as well.
- A model given as a path goes by deleting its folder, only when it has a `source` or
  `sources`, so that `pull` can download it again. Before deleting anything `keep` refuses the
  whole run when such a folder holds, or is inside, another model's folder, or holds the model
  store, the data directory, the home directory or the working directory, or sits right under
  the root.
- Left alone, and named in what it prints: models served from the same download as a kept one,
  path models without a source, and models in Gufo's store that the stack doesn't list. Data
  directories stay too.
- It prints what stays and what goes, with each size and the total, then asks; `-n` stops after
  the list, `-y` skips the question, and without a terminal it refuses unless given one of
  them. A failed deletion doesn't stop the others; the exit status is 1 and the failures are
  named.
- On the Strix Halo, `keep recommended` deleted the three installed models outside that group:
  the folders of `flux-2-klein-9b` (34.7 GB) and `flux-3-image-klein-base` (20.3 GB), and
  `privacy-filter` (2.8 GB) with `gufo model remove`, which answered "Removed privacy-filter.
  Running gufo processes keep its files until they exit." The disk went from 75 to 130 GiB
  free.

## Limits

- The size of a model in Gufo's store is its folder's; files it shares with a kept model stay,
  so less may be freed.
- It doesn't tell llama-swap: run `gen` afterwards. A model that is loaded keeps serving until
  it is unloaded.
- A model's data directory (prompt cache, logs) isn't deleted: `keep` says how large the
  caches it leaves are, and `clear -unused` deletes them
  ([MG-023](MG-023-clear-prompt-caches.md)).
