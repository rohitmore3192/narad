#!/bin/bash
# Narad Smoke Tests — Run against running NCC instance
# Usage: bash scripts/smoke-test.sh [http://localhost:9099]

BASE="${1:-http://localhost:9099}/api/v1"
PASS=0; FAIL=0
green() { echo -e "\033[32mPASS\033[0m $1"; ((PASS++)); }
red() { echo -e "\033[31mFAIL\033[0m $1 — $2"; ((FAIL++)); }

echo "=== Narad Smoke Tests ==="
echo "Target: $BASE"
echo ""

# 1. Health
echo -n "Health check... "
RES=$(curl -s -o /dev/null -w "%{http_code}" "$BASE/health" 2>/dev/null)
[[ "$RES" =~ ^(200|201|404) ]] && green "$RES" || red "health" "HTTP $RES"

# 2. Register user
echo -n "Register user... "
EMAIL="smoke-$(date +%s)@narad.local"
RES=$(curl -s -X POST "$BASE/auth/register" -H "Content-Type: application/json" \
  -d "{\"username\":\"smoke\",\"email\":\"$EMAIL\",\"password\":\"Smoke@123!\",\"full_name\":\"Smoke Test\"}" \
  -w "%{http_code}" -o /tmp/narad-smoke-reg.json 2>/dev/null)
[[ "$RES" == "201" ]] && green "$EMAIL" || red "register" "HTTP $RES"

# 3. Login
echo -n "Login... "
RES=$(curl -s -X POST "$BASE/auth/login" -H "Content-Type: application/json" \
  -d "{\"username\":\"smoke\",\"email\":\"$EMAIL\",\"password\":\"Smoke@123!\"}" \
  -o /tmp/narad-smoke-login.json -w "%{http_code}" 2>/dev/null)
TOKEN=""
if [[ "$RES" == "200" ]]; then
  TOKEN=$(grep -o '"access_token":"[^"]*"' /tmp/narad-smoke-login.json | cut -d'"' -f4)
  green "token obtained"
else
  red "login" "HTTP $RES"
fi

# 4. Get me
echo -n "Auth me... "
RES=$(curl -s -o /dev/null -w "%{http_code}" "$BASE/auth/me" -H "Authorization: Bearer $TOKEN" 2>/dev/null)
[[ "$RES" == "200" ]] && green "$RES" || red "me" "HTTP $RES"

# 5. Create server
echo -n "Create server... "
RES=$(curl -s -X POST "$BASE/servers" -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"name":"smoke-test-server","environment":"test","os":"Linux","cpu_cores":2,"ram_gb":4}' \
  -o /tmp/narad-smoke-server.json -w "%{http_code}" 2>/dev/null)
SID=$(grep -o '"id":"[^"]*"' /tmp/narad-smoke-server.json | head -1 | cut -d'"' -f4)
[[ "$RES" == "201" ]] && green "id=$SID" || red "server create" "HTTP $RES"

# 6. List servers
echo -n "List servers... "
RES=$(curl -s -o /dev/null -w "%{http_code}" "$BASE/servers" -H "Authorization: Bearer $TOKEN" 2>/dev/null)
[[ "$RES" == "200" ]] && green "$RES" || red "servers list" "HTTP $RES"

# 7. Create API
echo -n "Create API... "
RES=$(curl -s -X POST "$BASE/apis" -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"name":"Smoke Test API","base_url":"http://smoke","method":"GET","version":"v1"}' \
  -w "%{http_code}" -o /dev/null 2>/dev/null)
[[ "$RES" == "201" ]] && green "$RES" || red "api create" "HTTP $RES"

# 8. List APIs
echo -n "List APIs... "
RES=$(curl -s -o /dev/null -w "%{http_code}" "$BASE/apis" -H "Authorization: Bearer $TOKEN" 2>/dev/null)
[[ "$RES" == "200" ]] && green "$RES" || red "apis list" "HTTP $RES"

# 9. AI analyze
echo -n "AI analyze... "
RES=$(curl -s -X POST "$BASE/ai/analyze" -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"query":"How many servers?","task_type":"infrastructure"}' \
  -w "%{http_code}" -o /dev/null 2>/dev/null)
[[ "$RES" == "200" ]] && green "$RES" || red "ai analyze" "HTTP $RES"

# 10. Metrics
echo -n "Metrics... "
RES=$(curl -s -o /dev/null -w "%{http_code}" "$BASE/../metrics" 2>/dev/null)
[[ "$RES" == "200" ]] && green "$RES" || red "metrics" "HTTP $RES"

# 11. Unauthorized access
echo -n "Unauthorized block... "
RES=$(curl -s -o /dev/null -w "%{http_code}" "$BASE/servers" 2>/dev/null)
[[ "$RES" == "401" ]] && green "$RES" || red "unauthorized" "HTTP $RES (expected 401)"

# 12. Invalid route
echo -n "404 handling... "
RES=$(curl -s -o /dev/null -w "%{http_code}" "$BASE/nonexistent" 2>/dev/null)
[[ "$RES" == "404" ]] && green "$RES" || red "404" "HTTP $RES"

# Cleanup
if [[ -n "$SID" ]]; then
  curl -s -X DELETE "$BASE/servers/$SID" -H "Authorization: Bearer $TOKEN" > /dev/null 2>&1
fi

echo ""
echo "=== Results: $PASS passed, $FAIL failed, $((PASS+FAIL)) total ==="
[[ "$FAIL" -eq 0 ]] && echo "ALL TESTS PASSED" || echo "SOME TESTS FAILED"
exit $FAIL
