#!/usr/bin/env bash
# Shared by the local build and the two release architectures.
check_vpn_bundle() {
    local dir=$1 file path failed=0
    local -a required=(
        xl2tpd xl2tpd-control openvpn pptpd pptpctrl pptp
        pppd-bundle.tgz libreswan-bundle.tgz accel-ppp-bundle.tgz
        strongswan-bundle.tgz telemt ocserv ocserv-worker openconnect
        vpnc-script sstpc-bundle.tgz sstp-pppd-plugin.so
    )
    for file in "${required[@]}"; do
        path="$dir/$file"
        if [[ ! -f $path || ! -s $path || -L $path ]]; then
            printf 'Missing, empty or linked VPN artifact: %s\n' "$path" >&2
            failed=1
        elif [[ $file == *.tgz ]]; then
            if ! (set -o pipefail; tar -tzf "$path" | awk 'NF && !/\/$/ {found=1} END {exit !found}'); then
                printf 'Invalid VPN archive: %s\n' "$path" >&2
                failed=1
            fi
        fi
    done
    return "$failed"
}
if [[ ${BASH_SOURCE[0]} == "$0" ]]; then
    check_vpn_bundle "${1:?expected backend artifact directory}"
fi
