#!/usr/bin/env bash

echo "=== Hayagriva Two-LLP Suite Status ==="
for ENTRY in \
    "3000:Hayagriva App (hayagriva.app):http://127.0.0.1:3000/" \
    "3008:Hayagriva Pro (hayagriva.pro):http://127.0.0.1:3008/" \
    "3001:Hayagriva Spaces (hayagriva.space):http://127.0.0.1:3001/" \
    "3004:Practitioners (practitioners.hayagriva.app):http://127.0.0.1:3004/ip/" \
    "3005:Investors (investors.hayagriva.app):http://127.0.0.1:3005/funds/" \
    "3006:Creditors (creditors.hayagriva.app):http://127.0.0.1:3006/financial/" \
    "3007:Debtors (debtors.hayagriva.app):http://127.0.0.1:3007/corporate/" \
    "8080:Unified Multi-Host Engine:http://127.0.0.1:8080/"
do
    PORT="${ENTRY%%:*}"
    REST="${ENTRY#*:}"
    NAME="${REST%%:*}"
    URL="${REST#*:}"
    CODE=$(curl -s -o /dev/null -w "%{http_code}" "$URL" || echo "000")
    printf "  Port %-4s | %-44s | HTTP %s\n" "$PORT" "$NAME" "$CODE"
done
