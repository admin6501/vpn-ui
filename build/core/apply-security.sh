#!/usr/bin/env bash
set -euo pipefail
root="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"
src="${1:-$root/third_party/Xray-core}"
activity_patch="$root/build/core/client-activity.patch"
limit_patch="$root/build/core/live-client-limits.patch"
if git -C "$src" apply --reverse --check "$limit_patch" 2>/dev/null; then
    git -C "$src" apply --reverse "$limit_patch"
fi

# The activity patch extends the membership counters and Hysteria listener.
# Unlayer it before checking the earlier patches when reusing a checkout.
if git -C "$src" apply --reverse --check "$activity_patch" 2>/dev/null; then
    git -C "$src" apply --reverse "$activity_patch"
fi
patch="$root/build/core/security-dependencies.patch"
# Normalize a replacement left by an earlier fallback build.
if grep -Fq "replace github.com/apernet/quic-go => $root/third_party/quic-go" "$src/go.mod"; then
    (cd "$src" && go mod edit "-replace=github.com/apernet/quic-go=../quic-go")
fi
if git -C "$src" apply --check "$patch" 2>/dev/null; then
    git -C "$src" apply "$patch"
elif ! git -C "$src" apply --reverse --check "$patch" 2>/dev/null; then
    echo "Xray security dependency patch does not match this checkout; refusing an unpatched build." >&2
    exit 1
fi
patch="$root/build/core/tcp-timeout.patch"
if git -C "$src" apply --check "$patch" 2>/dev/null; then
 git -C "$src" apply "$patch"
elif ! git -C "$src" apply --reverse --check "$patch" 2>/dev/null; then
 echo "Xray TCP timeout patch does not match this checkout." >&2
 exit 1
fi
patch="$root/build/core/hysteria-fixes.patch"
if git -C "$src" apply --check "$patch" 2>/dev/null; then
 git -C "$src" apply "$patch"
elif ! git -C "$src" apply --reverse --check "$patch" 2>/dev/null; then
 echo "Xray Hysteria patch does not match this checkout." >&2
 exit 1
fi
patch="$root/build/core/membership-online.patch"
if git -C "$src" apply --check "$patch" 2>/dev/null; then
 git -C "$src" apply "$patch"
elif ! git -C "$src" apply --reverse --check "$patch" 2>/dev/null; then
 echo "Xray membership online patch does not match this checkout." >&2
 exit 1
fi
patch="$root/build/core/speedlimit-regression.patch"
if git -C "$src" apply --check "$patch" 2>/dev/null; then
 git -C "$src" apply "$patch"
elif ! git -C "$src" apply --reverse --check "$patch" 2>/dev/null; then
 echo "Xray speed-limit regression patch does not match this checkout." >&2
 exit 1
fi
patch="$root/build/core/socket-setup.patch"
if git -C "$src" apply --check "$patch" 2>/dev/null; then
 git -C "$src" apply "$patch"
elif ! git -C "$src" apply --reverse --check "$patch" 2>/dev/null; then
 echo "Xray listener socket setup patch does not match this checkout." >&2
 exit 1
fi
patch="$root/build/core/outbound-interface.patch"
if git -C "$src" apply --check "$patch" 2>/dev/null; then
 git -C "$src" apply "$patch"
elif ! git -C "$src" apply --reverse --check "$patch" 2>/dev/null; then
 echo "Xray outbound interface patch does not match this checkout." >&2
 exit 1
fi
patch="$root/build/core/membership-traffic.patch"
if git -C "$src" apply --check "$patch" 2>/dev/null; then
 git -C "$src" apply "$patch"
elif ! git -C "$src" apply --reverse --check "$patch" 2>/dev/null; then
 echo "Xray membership traffic patch does not match this checkout." >&2
 exit 1
fi
patch="$root/build/core/tls-ca-pin.patch"
if git -C "$src" apply --check "$patch" 2>/dev/null; then
 git -C "$src" apply "$patch"
elif ! git -C "$src" apply --reverse --check "$patch" 2>/dev/null; then
 echo "Xray CA-pinning security patch does not match this checkout." >&2
 exit 1
fi
patch="$root/build/core/balancer-failover.patch"
if git -C "$src" apply --check "$patch" 2>/dev/null; then
 git -C "$src" apply "$patch"
elif ! git -C "$src" apply --reverse --check "$patch" 2>/dev/null; then
 echo "Xray balancer failover patch does not match this checkout." >&2
 exit 1
fi
patch="$root/build/core/balancer-selection.patch"
if git -C "$src" apply --check "$patch" 2>/dev/null; then
 git -C "$src" apply "$patch"
elif ! git -C "$src" apply --reverse --check "$patch" 2>/dev/null; then
 echo "Xray balancer selection patch does not match this checkout." >&2
 exit 1
fi
if git -C "$src" apply --check "$activity_patch" 2>/dev/null; then
 git -C "$src" apply "$activity_patch"
else
 echo "Xray client activity patch does not match this checkout." >&2
 exit 1
fi
git -C "$src" apply "$limit_patch"
# A fallback clone may live outside third_party; use an absolute module path there.
if [[ "$(cd "$src" && pwd)" != "$root/third_party/Xray-core" ]]; then
    (cd "$src" && go mod edit "-replace=github.com/apernet/quic-go=$root/third_party/quic-go")
fi
