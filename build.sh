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
if [[ "$action" == run ]]; then exec ./qiniu 9>&-; fi

logfile="qiniu_log$(date +%F).txt"
touch -- "$logfile"
chmod 600 -- "$logfile"

# Linux marks the running executable as deleted after go build replaces it.
is_project_process() {
  local exe
  exe=$(readlink "/proc/$1/exe") || return 1
  exe=${exe%" (deleted)"}
  [[ "$exe" == "$PWD/qiniu" || "$exe" == "$PWD/build/qiniu" ]]
}

for proc in /proc/[0-9]*; do
  pid=${proc##*/}
  if ! is_project_process "$pid"; then continue; fi
  if [[ "$action" == start ]]; then
    echo "Already running: PID $pid"
    exit 0
  fi
  echo "Stopping PID $pid"
  if ! kill -TERM "$pid" && is_project_process "$pid"; then exit 1; fi
  for ((i=0; i<100; i++)); do
    if ! is_project_process "$pid"; then break; fi
    sleep 0.1
  done
  if is_project_process "$pid"; then
    echo "PID $pid did not stop within 10 seconds." >&2
    exit 1
  fi
done

nohup ./qiniu </dev/null >>"$logfile" 2>&1 9>&- &
pid=$!
sleep 1
if ! kill -0 "$pid" 2>/dev/null; then
  echo "Startup failed. Check $logfile" >&2
  exit 1
fi
echo "Started qiniu (PID $pid), log: $PWD/$logfile"
