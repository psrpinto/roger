#!/bin/sh
set -eu

# The user storage, wherever this model mounts it, holds plugin content.
for dir in /sdcard /storage /nvme; do
  if grep -q " $dir " /proc/mounts; then
    mkdir -p "$dir/Synths"
  fi
done

# The device tree gives the model's product code, as a string ending in a NUL.
if [ -n "${PRODUCT_CODE:-}" ]; then
  mkdir -p /sys/firmware/devicetree/base
  printf '%s\0' "$PRODUCT_CODE" >/sys/firmware/devicetree/base/inmusic,product-code
fi

# The Developer Panel is on.
/usr/sbin/sshd
exec sleep infinity
