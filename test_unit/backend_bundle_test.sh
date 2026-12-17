#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
source build/backend/check-bundle.sh
dir=$(mktemp -d)
trap 'rm -r -- "$dir"' EXIT
require_rejection() {
    if check_vpn_bundle "$dir" 2>/dev/null; then echo "accepted $1" >&2; exit 1; fi
}
require_rejection empty
for unit in xl2tpd xl2tpd-control openvpn pptpd pptpctrl pptp telemt ocserv ocserv-worker openconnect vpnc-script sstp-pppd-plugin.so; do
    echo test >"$dir/$unit"
done
for bundle in pppd libreswan accel-ppp strongswan sstpc; do
    tar -czf "$dir/$bundle-bundle.tgz" -C "$dir" openvpn
done
check_vpn_bundle "$dir"
for file in "$dir"/*; do
    mv "$file" "$file.bak"
    require_rejection "$file"
    : > "$file"
    require_rejection "empty $file"
    mv "$file.bak" "$file"
done
printf 'corrupt' > "$dir/pppd-bundle.tgz"
require_rejection corrupt
echo 'PASS structural validation of 17 required artifacts, missing/empty files and corrupt archive'
