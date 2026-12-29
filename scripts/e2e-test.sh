#!/bin/bash
# E2E 自动化测试脚本 — EasyDarwinGo
# 覆盖：启动 → 健康检查 → 登录 → 受保护 API → 登出

set -e

BASE_URL="${EASYDARWIN_URL:-https://localhost:10008}"
COOKIE_JAR=$(mktemp)
PASS=0
FAIL=0

echo "=== EasyDarwinGo E2E 测试 ==="
echo "目标: $BASE_URL"
echo ""

# 1. 健康检查
echo -n "1. 健康检查 /healthz ... "
if curl -sk "$BASE_URL/healthz" | grep -q '"ok"'; then
    echo "PASS"; PASS=$((PASS+1))
else
    echo "FAIL"; FAIL=$((FAIL+1))
fi

# 2. 默认登录信息
echo -n "2. 默认登录信息 /api/v1/defaultlogininfo ... "
if curl -sk "$BASE_URL/api/v1/defaultlogininfo" | grep -q '"admin"'; then
    echo "PASS"; PASS=$((PASS+1))
else
    echo "FAIL"; FAIL=$((FAIL+1))
fi

# 3. 登录
echo -n "3. 登录 /api/v1/login ... "
MD5_ADMIN=$(echo -n "admin" | md5)
if curl -sk -c "$COOKIE_JAR" "$BASE_URL/api/v1/login?username=admin&password=$MD5_ADMIN" | grep -q '"admin"'; then
    echo "PASS"; PASS=$((PASS+1))
else
    echo "FAIL"; FAIL=$((FAIL+1))
fi

# 4. 受保护端点：userinfo
echo -n "4. 用户信息 /api/v1/userinfo ... "
if curl -sk -b "$COOKIE_JAR" "$BASE_URL/api/v1/userinfo" | grep -q '"admin"'; then
    echo "PASS"; PASS=$((PASS+1))
else
    echo "FAIL"; FAIL=$((FAIL+1))
fi

# 5. 受保护端点：serverinfo
echo -n "5. 服务器信息 /api/v1/serverinfo ... "
if curl -sk -b "$COOKIE_JAR" "$BASE_URL/api/v1/serverinfo" | grep -q '"Hardware"'; then
    echo "PASS"; PASS=$((PASS+1))
else
    echo "FAIL"; FAIL=$((FAIL+1))
fi

# 6. 受保护端点：pushers
echo -n "6. 推流列表 /api/v1/pushers ... "
if curl -sk -b "$COOKIE_JAR" "$BASE_URL/api/v1/pushers" | grep -q '"total"'; then
    echo "PASS"; PASS=$((PASS+1))
else
    echo "FAIL"; FAIL=$((FAIL+1))
fi

# 7. 受保护端点：players
echo -n "7. 拉流列表 /api/v1/players ... "
if curl -sk -b "$COOKIE_JAR" "$BASE_URL/api/v1/players" | grep -q '"total"'; then
    echo "PASS"; PASS=$((PASS+1))
else
    echo "FAIL"; FAIL=$((FAIL+1))
fi

# 8. 受保护端点：record
echo -n "8. 录像列表 /api/v1/record ... "
if curl -sk -b "$COOKIE_JAR" "$BASE_URL/api/v1/record" | grep -q '"code"'; then
    echo "PASS"; PASS=$((PASS+1))
else
    echo "FAIL"; FAIL=$((FAIL+1))
fi

# 9. 受保护端点：users
echo -n "9. 用户列表 /user/list ... "
if curl -sk -b "$COOKIE_JAR" "$BASE_URL/user/list" | grep -q '"admin"'; then
    echo "PASS"; PASS=$((PASS+1))
else
    echo "FAIL"; FAIL=$((FAIL+1))
fi

# 10. 未认证访问受保护端点 → 401
echo -n "10. 未认证访问返回 401 ... "
CODE=$(curl -sk -o /dev/null -w "%{http_code}" "$BASE_URL/api/v1/pushers")
if [ "$CODE" = "401" ]; then
    echo "PASS"; PASS=$((PASS+1))
else
    echo "FAIL (got $CODE)"; FAIL=$((FAIL+1))
fi

# 11. 登出
echo -n "11. 登出 /api/v1/logout ... "
if curl -sk -b "$COOKIE_JAR" "$BASE_URL/api/v1/logout" | grep -q '"OK"'; then
    echo "PASS"; PASS=$((PASS+1))
else
    echo "FAIL"; FAIL=$((FAIL+1))
fi

# 12. 登出响应应包含删除 cookie 的 Set-Cookie 头
echo -n "12. 登出响应删除 cookie ... "
LOGOUT_HEADERS=$(curl -sk -v -b "$COOKIE_JAR" "$BASE_URL/api/v1/logout" 2>&1 | grep -i "set-cookie")
if echo "$LOGOUT_HEADERS" | grep -q "easydarwin=;"; then
    echo "PASS"; PASS=$((PASS+1))
else
    echo "FAIL"; FAIL=$((FAIL+1))
fi

# 13. 使用过期 cookie 访问受保护端点 → 应返回 401（session 已销毁）
echo -n "13. 过期 session 访问返回 401 ... "
# 创建新的空 cookie jar 来模拟登出后的状态
EMPTY_JAR=$(mktemp)
CODE=$(curl -sk -o /dev/null -w "%{http_code}" -b "$EMPTY_JAR" "$BASE_URL/api/v1/pushers")
rm -f "$EMPTY_JAR"
if [ "$CODE" = "401" ]; then
    echo "PASS"; PASS=$((PASS+1))
else
    echo "FAIL (got $CODE)"; FAIL=$((FAIL+1))
fi

# 14. metrics 端点
echo -n "14. metrics /metrics ... "
if curl -sk "$BASE_URL/metrics" | grep -q "easydarwin_"; then
    echo "PASS"; PASS=$((PASS+1))
else
    echo "FAIL"; FAIL=$((FAIL+1))
fi

echo ""
echo "=== 结果: $PASS 通过, $FAIL 失败 ==="
rm -f "$COOKIE_JAR"

if [ "$FAIL" -gt 0 ]; then
    exit 1
fi
