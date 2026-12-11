#!/usr/bin/env bash

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PID_FILE="$SCRIPT_DIR/.server.pid"

echo "Stopping Hayagriva Multi-Domain Engine..."

if [ -f "$PID_FILE" ]; then
    PID=$(cat "$PID_FILE")
    if [ -n "$PID" ] && ps -p "$PID" > /dev/null 2>&1; then
        kill -15 "$PID" 2>/dev/null || true
        sleep 1
        if ps -p "$PID" > /dev/null 2>&1; then
            kill -9 "$PID" 2>/dev/null || true
        fi
    fi
    rm -f "$PID_FILE"
fi

for PORT in 3000 3001 3002 3003 3004 3005 3006 3007 3008 8080; do
    PIDS=$(lsof -ti :"$PORT" 2>/dev/null || true)
    if [ -n "$PIDS" ]; then
        echo "Cleaning up port $PORT (PIDs: $PIDS)..."
        echo "$PIDS" | xargs kill -9 2>/dev/null || true
    fi
done

echo "All Hayagriva portals stopped and ports freed."
