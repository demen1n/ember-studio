#!/usr/bin/env bash
# Starts or stops a local Firebird server (an unpacked install, e.g. ~/fb5)
# for integration tests. Usage: fb-local.sh start|stop
#
#   FB_HOME  install directory (default: $HOME/fb5)
#   FB_PORT  port the server listens on, from its firebird.conf (default: 3050)
set -euo pipefail

FB_HOME=${FB_HOME:-$HOME/fb5}
FB_PORT=${FB_PORT:-3050}
PID_FILE="$FB_HOME/tmp/ember-studio-test.pid"

port_open() {
	(exec 3<>"/dev/tcp/127.0.0.1/$FB_PORT") 2>/dev/null
}

start() {
	if [[ ! -x "$FB_HOME/bin/firebird" ]]; then
		echo "firebird not found in $FB_HOME (set FB_HOME)" >&2
		exit 1
	fi
	if port_open; then
		echo "port $FB_PORT is already in use: another server is running" >&2
		exit 1
	fi

	mkdir -p "$FB_HOME/tmp" "$FB_HOME/lock"
	(
		cd "$FB_HOME"
		FIREBIRD="$FB_HOME" FIREBIRD_LOCK="$FB_HOME/lock" FIREBIRD_TMP="$FB_HOME/tmp" \
			DYLD_LIBRARY_PATH="$FB_HOME/lib" LD_LIBRARY_PATH="$FB_HOME/lib" \
			nohup ./bin/firebird >/dev/null 2>&1 &
		echo $! >"$PID_FILE"
	)

	for _ in $(seq 50); do
		if port_open; then
			echo "firebird started on :$FB_PORT (pid $(cat "$PID_FILE"))"
			return
		fi
		sleep 0.2
	done
	echo "firebird did not open port $FB_PORT, see $FB_HOME/firebird.log" >&2
	stop
	exit 1
}

stop() {
	[[ -f "$PID_FILE" ]] || return 0
	pid=$(cat "$PID_FILE")
	kill "$pid" 2>/dev/null || true
	for _ in $(seq 50); do
		kill -0 "$pid" 2>/dev/null || break
		sleep 0.2
	done
	rm -f "$PID_FILE"
	echo "firebird stopped"
}

case "${1:-}" in
start) start ;;
stop) stop ;;
*)
	echo "usage: $0 start|stop" >&2
	exit 2
	;;
esac
