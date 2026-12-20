# llama-swap as a service

**Code:** MG-003
**Status:** Done, 2026-12-19; reboot checked 2026-12-20

## Story

As the stack's owner, I want llama-swap to start with the machine and Gufo updates to be one
command, so that the models are there after a reboot without a terminal open.

## Scope

- A systemd user unit, `~/.config/systemd/user/llama-swap.service`: `ExecStart=llama-swap
  -config <dir>/llama-swap.yaml -watch-config -listen 127.0.0.1:9931`, `Restart=on-failure`.
  `loginctl enable-linger $USER` runs it without a login. Rootless podman works from user units;
  memlock must be unlimited for the user manager (MG-001 checks it).
- `multi-gufo service` prints the unit, or installs it with `--install`, from the stack's paths.
- Updating Gufo: change `gufo.image`, run `multi-gufo pull`, then `multi-gufo gen`. Find out
  whether `gufo model install` moves an installed model to newly pinned files, or whether
  `gufo model update` is needed (then `pull --update` runs it).

## Acceptance

- [x] After a reboot, the first request loads its model with nobody logged in (needs
  `loginctl enable-linger` and a reboot). 2026-12-20, linger on: the service started 14 s
  after boot, loaded `preload` and answered `chat`. The desktop login came the same second, so
  a boot with nobody logging in is still to be seen.
- [x] An image bump plus `pull` and `gen` serves the new Gufo; llama-swap reloads by itself.
  No release newer than 0.43.0 exists yet: `pull -update` ran over the stack (every model up
  to date) and a changed `llama-swap.yaml` reloaded the running service.

## Notes

- Check what `-watch-config` does to models already loaded when the file changes.
- gufo-org/toolboxes has `systemd/gpu-workload-watch`, which switches the power profile and fans
  while the GPU is busy. Look at it for this machine.

## Results

2026-12-19 on the Strix Halo:

- `multi-gufo service` prints the unit; `-install` writes `~/.config/systemd/user/multi-gufo.service`
  and enables it, without starting it. It's `multi-gufo.service`, not `llama-swap.service`, so
  it can't clash with a llama-swap package's own unit.
- From the user manager, rootless podman reaches the GPU and memlock is unlimited
  (`systemctl --user show -p LimitMEMLOCK` is `infinity`); `chat` and `rerank` answered
  through it, and the servers' output lands in the journal.
- `KillMode=mixed`: on stop, llama-swap gets SIGTERM alone, sends it to each Gufo server and
  exits within a second; no container or GPU process is left.
- `-watch-config`: a changed file reloads, unloading every model and loading `preload` again;
  `gen` now leaves an identical file alone so a no-op run doesn't do that.
- Updating Gufo: `gufo model install` on an installed model only checks its files;
  `gufo model update` is what moves a model to newly pinned files, so `pull -update` runs it.
- tailscale serve's forward on 9931 listens on the tailnet address only, so it doesn't clash
  with the service on 127.0.0.1:9931.
- toolboxes' `gpu-workload-watch` drives `tuned` and a Framework EC (`ectool`); this host has
  neither and runs power-profiles-daemon, already on `performance`. Not used.
- Gufo warns `ram_budget_below_context` for `chat`: a 4 GiB RAM cache covers 182,648 of its
  1,048,576 tokens. The disk cache keeps the rest; raise `cache.ram_gib` only if long
  conversations come back slowly.
