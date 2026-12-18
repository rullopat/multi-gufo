# llama-swap as a service

**Code:** MG-003
**Status:** Todo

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

- After a reboot, the first request loads its model with nobody logged in.
- An image bump plus `pull` and `gen` serves the new Gufo; llama-swap reloads by itself.

## Notes

- Check what `-watch-config` does to models already loaded when the file changes.
- gufo-org/toolboxes has `systemd/gpu-workload-watch`, which switches the power profile and fans
  while the GPU is busy. Look at it for this machine.
