#!/usr/bin/env bash
set -euo pipefail

[[ "$PLATFORM" == arch ]] || exit 0

product_name=""
if [[ -r /sys/class/dmi/id/product_name ]]; then
    product_name="$(</sys/class/dmi/id/product_name)"
fi
if [[ "$product_name" == MacBookPro* ]]; then
    printf '[WARNING] T2 MacBook Pro Touch Bar support is not covered by pacman packages. Install the t2linux kernel stack plus apple-ib-drv-dkms-git from the AUR, then reboot.\n'
fi
