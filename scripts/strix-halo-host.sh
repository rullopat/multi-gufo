#!/bin/sh
# Host setup for Gufo on an AMD Strix Halo (Ryzen AI Max) with 128 GiB, as
# gufo-org/toolboxes docs/host-configuration.md describes it. Not for other hardware.
#
#   sudo scripts/strix-halo-host.sh apply   unlimited memlock; the user in video and render
#   scripts/strix-halo-host.sh check        check the whole host, as your user, after a reboot
#
# apply doesn't touch the kernel command line or the BIOS: those depend on the bootloader and
# the board, so check reports them and you set them.
set -eu

GTTSIZE=126976
PAGES_LIMIT=32505856
MIN_KERNEL=6.18.4

apply() {
	if [ "$(id -u)" -ne 0 ]; then
		echo "apply needs root: sudo $0 apply" >&2
		exit 2
	fi
	user=${SUDO_USER:-}
	if [ -z "$user" ] || [ "$user" = root ]; then
		echo "run apply through sudo from your own account, so it knows whom to add to the groups" >&2
		exit 2
	fi

	install -d -m 755 /etc/security/limits.d
	cat >/etc/security/limits.d/99-memlock.conf <<'EOF'
# Gufo: unlimited locked memory (multi-gufo scripts/strix-halo-host.sh)
*    soft    memlock    unlimited
*    hard    memlock    unlimited
EOF
	for m in system user; do
		install -d -m 755 /etc/systemd/$m.conf.d
		cat >/etc/systemd/$m.conf.d/30-memlock.conf <<'EOF'
# Gufo: unlimited locked memory (multi-gufo scripts/strix-halo-host.sh)
[Manager]
DefaultLimitMEMLOCK=infinity
EOF
	done
	echo "memlock: unlimited for login sessions and systemd"

	usermod -aG video,render "$user"
	echo "groups: $user is in video and render"

	echo
	echo "Now set the kernel options and the BIOS (see 'check'), reboot, then: $0 check"
}

failed=0
ok() { printf '  ok    %s\n' "$1"; }
bad() {
	printf '  FAIL  %s\n' "$1"
	failed=1
}

check() {
	kernel=$(uname -r | cut -d- -f1)
	if [ "$(printf '%s\n%s\n' "$MIN_KERNEL" "$kernel" | sort -V | head -n1)" = "$MIN_KERNEL" ]; then
		ok "kernel $kernel (>= $MIN_KERNEL)"
	else
		bad "kernel $kernel: needs $MIN_KERNEL or later"
	fi

	cmdline=$(cat /proc/cmdline)
	for opt in amdgpu.gttsize=$GTTSIZE ttm.pages_limit=$PAGES_LIMIT; do
		case " $cmdline " in
		*" $opt "*) ok "kernel option $opt" ;;
		*) bad "kernel option $opt is missing: add it in your bootloader's configuration" ;;
		esac
	done

	for f in /sys/class/drm/card*/device/mem_info_gtt_total; do
		[ -r "$f" ] || continue
		ok "GTT $(($(cat "$f") / 1073741824)) GiB (about 124 with the options above)"
	done
	for f in /sys/class/drm/card*/device/mem_info_vram_total; do
		[ -r "$f" ] || continue
		vram=$(($(cat "$f") / 1048576))
		if [ "$vram" -le 1024 ]; then
			ok "GPU memory in the BIOS: $vram MiB"
		else
			bad "GPU memory in the BIOS: $vram MiB; set it to its minimum (512 MiB, or 1 GiB on some BIOSes)"
		fi
	done

	groups=" $(id -nG) "
	for g in video render; do
		case "$groups" in
		*" $g "*) ok "$(id -un) is in $g" ;;
		*) bad "$(id -un) is not in $g: sudo $0 apply, then log in again" ;;
		esac
	done

	shell=$(ulimit -l)
	service=$(systemd-run --user --wait --pipe --quiet sh -c 'ulimit -l' 2>/dev/null || echo "?")
	if [ "$shell" = unlimited ] && [ "$service" = unlimited ]; then
		ok "memlock unlimited (shell and systemd --user)"
	else
		bad "memlock: shell $shell, systemd --user $service: sudo $0 apply, then reboot"
	fi

	if [ -e /dev/accel/accel0 ]; then
		ok "NPU at /dev/accel/accel0 (npu: true in the stack)"
	else
		echo "  info  no /dev/accel/accel0: set npu: false in the stack"
	fi

	echo "  info  linux-firmware must be 20260110 or later, and not 20251125: check your package manager"
	return $failed
}

case ${1:-} in
apply) apply ;;
check) check ;;
*)
	sed -n '2,9p' "$0" | sed 's/^# \{0,1\}//'
	exit 2
	;;
esac
