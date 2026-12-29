# Clear prompt caches

**Code:** MG-023
**Status:** Done, 2026-12-29

## Story

As someone short of disk, I want to delete the prompt caches text models keep on disk, those
of the models I name or those no installed model uses any more, so that I get the space back
without finding the folders myself or deleting one a server is using.

## Results (2026-12-29)

- `multi-gufo clear [-n] [-y] [-unused] [NAME...]` deletes prompt caches on disk: the `cache`
  folder of a model's data directory, which `cache.disk_gib` bounds. With names (models,
  aliases or groups) it takes those models' caches; with `-unused`, the caches in the data
  directory that no installed model of the stack owns: a model's that `keep` deleted, or one
  under a name the stack no longer has. Both together work. Neither is a usage error.
- It only takes a folder Gufo made: a real `cache` folder, not a link, with Gufo's `LOCK`
  file in it. A folder of the data directory without one is never touched.
- A Gufo server holds an exclusive `flock` on `LOCK` for as long as it owns the cache. `clear`
  takes that lock without waiting: when a server has it, the cache is left, named, and the exit
  status is 1. While `clear` deletes it holds the lock and leaves the `LOCK` file, so a server
  starting at that moment fails instead of reading a cache half gone. What is left is the
  folder as a first start finds it: Gufo creates `v2` again.
- Like `keep` it prints the caches with their sizes and the total, then asks; `-n` stops
  after the list, `-y` skips the question, and without a terminal it refuses unless given one
  of them.
- `keep` now says how large the caches of the models it deletes are, and names `clear -unused`.
- On the Strix Halo, `clear -n recommended` listed the caches of five models, 57.5 GB, most of
  it `qwen4-35b` (33.6 GB) and `flash-next` (22.5 GB), and `clear -n -unused` none. With
  `qwen4-35b` loaded by llama-swap, in its container, `clear -n qwen4-35b flash-next` named its
  cache as in use and listed only the other. Nothing was deleted there.

## Limits

- No cache was deleted on the Strix Halo: the tests delete caches under a temporary directory,
  and hold the lock the way a server does.
- Listing takes each free cache's lock for an instant, to tell whether a server has it. A
  server that starts on that cache in the same instant would fail to load, once.
- It leaves a model's other files: `measure.log`, compiled kernels (`xdg-cache`, about 20 MB a
  model) and the files of video and music jobs (`jobs`).
- It can't shrink a cache, only empty it: `cache.disk_gib` is what bounds one.
