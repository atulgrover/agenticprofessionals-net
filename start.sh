#!/usr/bin/env bash
set -e

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PID_FILE="$SCRIPT_DIR/.server.pid"
LOG_FILE="$SCRIPT_DIR/server.log"

cd "$SCRIPT_DIR"

if [ -f "$PID_FILE" ]; then
    OLD_PID=$(cat "$PID_FILE")
    if [ -n "$OLD_PID" ] && ps -p "$OLD_PID" > /dev/null 2>&1; then
        echo "Hayagriva Multi-Domain Engine is already running (PID: $OLD_PID)."
        ./status.sh
        exit 0
    fi
    rm -f "$PID_FILE"
fi

# Free any stale listeners on active and archived ports
for PORT in 3000 3001 3002 3003 3004 3005 3006 3007 3008 8080; do
    PIDS=$(lsof -ti :"$PORT" 2>/dev/null || true)
    if [ -n "$PIDS" ]; then
        echo "Freeing port $PORT (PIDs: $PIDS)..."
        echo "$PIDS" | xargs kill -9 2>/dev/null || true
    fi
done

echo "Building Hayagriva Multi-Domain Engine..."
go build -o bin/server ./cmd/server

echo "Starting all 7 Hayagriva portals..."
nohup env -u HTTP_PROXY -u HTTPS_PROXY -u http_proxy -u https_proxy PORT=8080 ./bin/server >> "$LOG_FILE" 2>&1 &
NEW_PID=$!
echo "$NEW_PID" > "$PID_FILE"
sleep 2

echo ""
echo "================================================================"
echo "  Hayagriva Multi-Domain Suite Running (PID: $NEW_PID)"
echo "================================================================"
echo "  • Hayagriva App (hayagriva.app):        http://localhost:3000/"
echo "  • Hayagriva Pro (hayagriva.pro):        http://localhost:3008/"
echo "  • Hayagriva Spaces (hayagriva.space):   http://localhost:3001/"
echo "  • Practitioners (*.hayagriva.app):      http://localhost:3004/ip/"
echo "  • Investors (*.hayagriva.app):          http://localhost:3005/funds/"
echo "  • Creditors (*.hayagriva.app):          http://localhost:3006/financial/"
echo "  • Debtors (*.hayagriva.app):            http://localhost:3007/corporate/"
echo "  • Unified Multi-Host Engine:            http://localhost:8080/ (?domain=...)"
echo "================================================================"
echo "  Logs:   $LOG_FILE"
echo "  Status: ./status.sh"
echo "  Stop:   ./stop.sh"

# Open all 6 active portal tabs in default browser on macOS (set NO_BROWSER=1 to skip)
if [ "${NO_BROWSER:-0}" != "1" ] && command -v open >/dev/null 2>&1; then
    echo ""
    echo "Opening all 7 portal tabs in browser..."
    open \
        "http://localhost:3000/" \
        "http://localhost:3008/" \
        "http://localhost:3001/" \
        "http://localhost:3004/ip/" \
        "http://localhost:3005/funds/" \
        "http://localhost:3006/financial/" \
        "http://localhost:3007/corporate/"
fi
