#!/usr/bin/env bash
# Installs dist/nestnas_*.deb on a clean Debian or Ubuntu and checks that the app starts its server.
# CI runs it in containers; it installs packages, so don't run it on your own computer.
set -euo pipefail
export DEBIAN_FRONTEND=noninteractive
apt-get update -qq
apt-get install -y -qq --no-install-recommends /src/dist/nestnas_*.deb xvfb xauth curl >/dev/null
xvfb-run -a nestnas-desktop >/tmp/log 2>&1 &
for _ in $(seq 1 40); do
  if curl -fs http://127.0.0.1:8080/api/status | grep -q '"setup_needed":true'; then
    sleep 5 # the window opens after the server; if it crashes, the server goes with it
    if curl -fs http://127.0.0.1:8080/api/status >/dev/null; then
      echo "ok: installed and running"
      exit 0
    fi
  fi
  sleep 0.5
done
echo "The app did not start:"
cat /tmp/log
exit 1
