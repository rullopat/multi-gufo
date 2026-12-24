# Gufo 0.45.0 and llama-swap v286

**Code:** MG-016
**Status:** Done

## Story

As the stack's user, I want it on Gufo 0.45.0 and llama-swap v286, so that its models run
faster and a video job keeps its model loaded until the video is downloaded.

## Scope

- Move `gufo.image` to `gufo-runtime:0.45.0` and llama-swap to v286 (CI, the quick start).
- Rebuild the extensions and update the models (`pull -update`), measure every model again, and
  refresh `docs/models.md`.
- Route video through `/v1/videos`, which llama-swap routes and follows since v286, in the
  client guide and the README.
- Check that a video job survives a request that needs its model's room, and whether the other
  media jobs still don't (MG-008).

## Results (2026-12-24/25)

- `pull -update extended-q8`: the one extension built outside Gufo, `qwen3_guard`, rebuilt for
  0.45.0; all 19 models were already at 0.45.0's pins, so nothing was downloaded. v286 validated
  the configuration and the schema test passed unchanged.
- `measure`, twice over all 19 models (the higher reading is kept, and no figure is lowered: the
  text models' readings move 1–3 GiB between runs):

  | Model | Before | 0.45.0 |
  | --- | ---: | ---: |
  | `minimax-h3` | 44 | 52 (47.9 GiB rendering) |
  | `transcribe` | 6 | 8 |
  | `speech` | 7 | 8 |
  | `speech-design`, `speech-clone` | 7 | 9 |
  | `mistral5-nano` | 83 | 84 |
  | `flash-next` | 108 | 109 |
  | `image-full` | 36 | 37 |

  DeepSeek V4.1 Flash read 113 once with its 84 GiB expert cache, over the 112 GiB pool, and 111
  the second time. With an 82 GiB cache (`--expert-cache-bytes 88046829568`) it read 108 and
  109; its `memory_gib` stays 111 for that spread. The others read the same or lower.
- 0.45.0 rendered the 5 s 512x512 MiniMax H3 clip in 662 s (17 minutes on 0.44.0).
- With MiniMax H3 at 52 GiB, `chat` (67) no longer fits beside it in the 112 GiB pool (111 on
  0.44.0). Since v286 keeps a rendering video model loaded, a request for `chat` during a render
  waits for the render. Open: a smaller `chat` context, or accepting the wait.
- `/v1/models` lists 19 models; `chat` and `qwen4-35b` answer, and embeddings, reranking and
  the nine CustomVoice voices answer through llama-swap.
- **A video job keeps its model** (v286). A MiniMax H3 job created through `/v1/videos`, then a
  `Prefer: wait` music request 30 s later, which needs MiniMax H3's GPU queues: the music
  request waited 11 minutes. llama-swap logged `async task <id>: completed, done with model
  minimax-h3` on the download, and `capacity: model=music evict=[minimax-h3]` the same second.
- **The other media jobs still don't** (MG-008). A YuE2 music job created through
  `/upstream/music/`, then a video request 6 s later: `capacity: model=minimax-h3
  evict=[music]`, the job `cancelled`, although Gufo's `/ready` said `{"status":"ready",
  "model":"music","jobs_queued":0,"jobs_running":1}` and `/health` the same counts. The client's
  next poll waited behind the protected video job for 5 minutes, until that job was deleted,
  then got 404 `job_not_found`.
- New in 0.45.0's registry, left out of the stack: Meta Muse Glimmer 1.5 30B (text, in the
  `muse_glimmer` and `muse_legacy` extensions) and Fish Audio Drama-3 (speech and cloning,
  `fish_drama3`); neither extension is built in.
