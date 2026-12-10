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

# Free any stale listeners on the suite ports
for PORT in 3000 3002 3003 3004 3005 3006 3007 8080; do
    PIDS=$(lsof -ti :"$PORT" 2>/dev/null || true)
    if [ -n "$PIDS" ]; then
        echo "Freeing port $PORT (PIDs: $PIDS)..."
        echo "$PIDS" | xargs kill -9 2>/dev/null || true
    fi
done

echo "Building Hayagriva Multi-Domain Engine..."
go build -o bin/server ./cmd/server

echo "Starting all portals..."
nohup env -u HTTP_PROXY -u HTTPS_PROXY -u http_proxy -u https_proxy PORT=8080 ./bin/server >> "$LOG_FILE" 2>&1 &
NEW_PID=$!
echo "$NEW_PID" > "$PID_FILE"
sleep 2

echo ""
echo "================================================================"
echo "  Hayagriva Professionals LLP — All Portals Running (PID: $NEW_PID)"
echo "================================================================"
echo "  • Hayagriva LLP (Parent):    http://localhost:3000/"
echo "  • IBC Practice Hub:          http://localhost:3002/professionals/"
echo "  • BNS Criminal Hub:          http://localhost:3003/investigators/"
echo "  • ProfessionalWatch:         http://localhost:3004/ip/"
echo "  • InvestorWatch:             http://localhost:3005/funds/"
echo "  • CreditorWatch:             http://localhost:3006/financial/"
echo "  • DebtorWatch:               http://localhost:3007/corporate/"
echo "  • Unified Multi-Host Engine: http://localhost:8080/ (?domain=...)"
echo "================================================================"
echo "  Logs:   $LOG_FILE"
echo "  Status: ./status.sh"
echo "  Stop:   ./stop.sh"

# Open all portal tabs in default browser on macOS (set NO_BROWSER=1 to skip)
if [ "${NO_BROWSER:-0}" != "1" ] && command -v open >/dev/null 2>&1; then
    echo ""
    echo "Opening all portal tabs in browser..."
    open \
        "http://localhost:3000/" \
        "http://localhost:3004/ip/" \
        "http://localhost:3005/funds/" \
        "http://localhost:3006/financial/" \
        "http://localhost:3007/corporate/" \
        "http://localhost:3002/professionals/" \
        "http://localhost:3003/investigators/"
fi
