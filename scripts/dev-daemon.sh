#!/usr/bin/env bash
# Local dev launcher (session bus, no root).
set -euo pipefail
ROOT="$(cd "$(dirname "$0")/.." && pwd)"
mkdir -p /tmp/nm-xrayd-dev/{store,run}
export NM_XRAYD_STORE=/tmp/nm-xrayd-dev/store
export NM_XRAYD_WORKDIR=/tmp/nm-xrayd-dev/run
exec "$ROOT/bin/nm-xrayd" --bus=session
