#!/usr/bin/env bash
set -euo pipefail
cd -P -- "$(dirname -- "${BASH_SOURCE[0]}")"
umask 077

action=${1:-deploy}
case "$action" in
  build|start|deploy|run) ;;
  *) echo "Usage: bash build.sh [deploy|build|start|run]" >&2; exit 2 ;;
esac

exec 9>.qiniu.lock
flock -n 9 || { echo "Another deployment is running." >&2; exit 1; }

if [[ "$action" != build && ! -r service/config.json ]]; then
  echo "Missing service/config.json" >&2
  exit 1
fi

if [[ "$action" != build ]]; then
  command -v ss >/dev/null || { echo "Missing ss (install iproute2)." >&2; exit 1; }
  port=$(python3 - <<'PY'
import json
with open("service/config.json", encoding="utf-8") as f:
    config = {key.lower(): value for key, value in json.load(f).items()}
port = config.get("httpport")
if type(port) is not int or not 1 <= port <= 65535:
    raise SystemExit("Invalid HttpPort in service/config.json (expected 1-65535)")
print(port)
PY
  )
fi

if [[ "$action" != start ]]; then
  go build -o qiniu
  echo "Built $PWD/qiniu"
  if [[ "$action" == build ]]; then exit 0; fi
fi

[[ -f qiniu && -x qiniu ]] || { echo "Run bash build.sh build first." >&2; exit 1; }
mkdir -p upload log
export GIN_MODE="${GIN_MODE:-release}"

logfile="qiniu_log$(date +%F).txt"
touch -- "$logfile"
chmod 600 -- "$logfile"

listeners() {
  ss -H -ltnp "sport = :$port"
}

port_busy() {
  echo "Port $port is still occupied. Check the service owner and any automatic restart policy." >&2
  echo "$sockets" >&2
  exit 1
}

is_project_process() {
  local exe cwd
  exe=$(readlink "/proc/$1/exe") || return 1
  exe=${exe%" (deleted)"}
  [[ "$exe" == "$PWD/qiniu" || "$exe" == "$PWD/build/qiniu" ]] && return 0
  cwd=$(readlink "/proc/$1/cwd") || return 1
  [[ "$cwd" == "$PWD" && ( "${exe##*/}" == qiniu || "$exe" == */go-build*/exe/main ) ]]
}

sockets=$(listeners)
if [[ -n "$sockets" ]]; then
  echo "$sockets"
  # Only stop a verified project listener. Never signal an unknown port owner.
  [[ "$sockets" =~ pid=([0-9]+), ]] || port_busy
  pid=${BASH_REMATCH[1]}
  is_project_process "$pid" || port_busy
  if [[ "$action" == start ]]; then
    echo "Already running: PID $pid on port $port"
    exit 0
  fi
  [[ "$action" == deploy ]] || port_busy
  echo "Stopping PID $pid on port $port"
  if ! kill -TERM "$pid" && is_project_process "$pid"; then exit 1; fi
  for ((i=0; i<100; i++)); do
    sockets=$(listeners)
    [[ "$sockets" == *"pid=$pid,"* ]] || break
    sleep 0.1
  done
  if [[ "$sockets" == *"pid=$pid,"* ]] && is_project_process "$pid"; then
    echo "PID $pid still listening after 10s, sending SIGKILL." >&2
    kill -KILL "$pid"
    for ((i=0; i<20; i++)); do
      sleep 0.1
      sockets=$(listeners)
      [[ -n "$sockets" ]] || break
    done
  fi
  [[ -z "$sockets" ]] || port_busy
fi

if [[ "$action" == run ]]; then exec ./qiniu 9>&-; fi

nohup ./qiniu </dev/null >>"$logfile" 2>&1 9>&- &
pid=$!
for ((i=0; i<100; i++)); do
  sleep 0.1
  sockets=$(listeners)
  kill -0 "$pid" 2>/dev/null || break
  if [[ "$sockets" == *"pid=$pid,"* ]]; then
    echo "Started qiniu (PID $pid, port $port), log: $PWD/$logfile"
    exit 0
  fi
done
echo "PID $pid failed to listen on port $port. Check $logfile" >&2
kill -TERM "$pid" 2>/dev/null || true
if [[ -n "$sockets" ]]; then port_busy; fi
exit 1
