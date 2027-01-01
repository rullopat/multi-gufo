# Keep long conversations

**Code:** MG-027
**Status:** Done

## Story

As someone with a very long conversation, I want it to go on in seconds after another chat used the
model or the model was unloaded, so that I don't wait minutes for it to be read again.

## Problem

`mistral5-nano-1m` read a 645,000-token conversation in 4.5 minutes, answered, and read all of it
again for the next message. It has one session, so a small request from another chat had taken its
place, and its 2 GiB cache holds 183,573 tokens. In five days this entry and `mistral5-nano` read
conversations of more than 183,573 tokens again 32 times, 73 minutes in all: 10 times after another
chat cut in, 22 times as the first long one after a load (some of those may have been new).

## Scope

- `mistral5-nano`: 6 GiB of cache in memory and 32 on disk; `mistral5-nano-1m`: 12 and 32. A token
  takes 11,520 bytes, so each holds a full conversation in memory. `memory_gib` goes up by as much
  as the cache: 75 to 79, and 84 to 94. Muse Glimmer no longer fits beside `mistral5-nano`.
- Both Muse Glimmer entries: 16 GiB on disk. Their 2 GiB in memory hold 485,369 tokens.
- `inkling-2-mini`, `inkling-2-mini-1m` and `qwen3.8-27b`: 8 GiB in memory instead of 2, which held
  57,559, 57,559 and 29,021 tokens, and 32, 64 and 32 on disk. Each plans 6 GiB more.
- Left as they were: the Q8 variants and `hy4.1-flash`, not installed here to test, and the models
  whose context is 32,768 tokens or less.

## Results (2027-01-01)

Through llama-swap v287 on Gufo 0.46.0, Muse Glimmer in a container of its own: a long chat, another
chat right after its answer, the long chat again, an unload, the long chat again. Each time the
model still knew a code from the beginning.

| Model | Tokens | First read | After the other chat | After the unload, load included |
| --- | ---: | ---: | ---: | ---: |
| `mistral5-nano-1m` | 204,033 | 80 s | 0.7 s | 18 s |
| `mistral5-nano` | 204,033 | 75 s | 0.6 s | 19 s |
| `muse-glimmer-1.5-30b` | 26,173 | 36 s | 0.3 s | 11 s |
| `muse-glimmer-1.5-30b-1m` | 26,173 | 37 s | 0.3 s | 14 s |
| `inkling-2-mini` | 70,535 | 31 s | 2.0 s | 8 s |
| `inkling-2-mini-1m` | 70,535 | 32 s | 2.0 s | 9 s |
| `qwen3.8-27b` | 46,559 | 82 s | 0.8 s | 6 s |

- Unloaded right after an answer, `mistral5-nano-1m` read 46 tokens: only what an answer adds is
  still to be written.
- Not tried: a conversation that fills a whole context.
- A conversation larger than the memory cache is written to disk straight from the session, 2 to 5
  seconds for 2 GB. Another request before that drops the copy, and Gufo waits 1.5 s at most.
  `inkling-2-mini` and `qwen3.8-27b`, with 2 GiB in memory and 32 on disk, lost a conversation that
  way and kept it with 20 seconds in between, hence their 8 GiB. Theirs can still be lost that way
  past about 250,000 and 127,000 tokens.
