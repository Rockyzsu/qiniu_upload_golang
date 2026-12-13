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

# Match argv[0] directly, even after go build replaces the running binary.
is_qiniu() {
  local cmd
  [[ /proc/$1/cwd -ef . ]] || return 1
  IFS= read -r -d '' cmd 2>/dev/null < "/proc/$1/cmdline" || return 1
  [[ "$cmd" == ./qiniu || "$cmd" == "$PWD/qiniu" ]]
}

for proc in /proc/[0-9]*; do
  pid=${proc##*/}
  if ! is_qiniu "$pid"; then continue; fi
  if [[ "$action" != deploy ]]; then
    echo "Already running: ./qiniu (PID $pid)"
    exit 0
  fi
  echo "Stopping ./qiniu (PID $pid)"
  if ! kill "$pid" && is_qiniu "$pid"; then exit 1; fi
  for ((i=0; i<30; i++)); do
    if ! is_qiniu "$pid"; then break; fi
    sleep 0.1
  done
  if is_qiniu "$pid"; then
    kill -9 "$pid"
    sleep 0.2
    if is_qiniu "$pid"; then
      echo "Failed to stop PID $pid" >&2
      exit 1
    fi
  fi
done

if [[ "$action" == run ]]; then exec ./qiniu 9>&-; fi

nohup ./qiniu </dev/null >>"$logfile" 2>&1 9>&- &
pid=$!
sleep 1
if ! kill -0 "$pid" 2>/dev/null; then
  echo "Startup failed. Check $logfile" >&2
  exit 1
fi
echo "Started ./qiniu (PID $pid), log: $PWD/$logfile"
