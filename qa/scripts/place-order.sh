#!/bin/sh
# Places one order through the app's API for the loyalty member in $1 with the
# item type in $2, waits until it reports order_status $3 (timeout $4 seconds),
# and prints {"order_id": "..."}.
set -eu
member="$1"
item="$2"
want="$3"
limit="${4:-30}"
base="${QA_BASE_URL%/}"

curl -fsS -X POST "$base/v1/api/orders" \
  -H 'Content-Type: application/json' \
  -d "{\"commandType\":0,\"orderSource\":0,\"location\":0,\"loyaltyMemberId\":\"$member\",\"timestamp\":\"2022-07-04T11:38:00.210Z\",\"baristaItems\":[{\"itemType\":$item}],\"kitchenItems\":[]}" >/dev/null

end=$(( $(date +%s) + limit ))
while [ "$(date +%s)" -le "$end" ]; do
  id=$(curl -fsS "$base/v1/fulfillment-orders" |
    jq -r --arg m "$member" --argjson s "$want" \
      '[.orders[]? | select(.loyaltyMemberId == $m and (.orderStatus // 0) == $s)] | .[0].id // empty')
  if [ -n "$id" ]; then
    printf '{"order_id":"%s"}\n' "$id"
    exit 0
  fi
  sleep 1
done
echo "order for $member never reached status $want" >&2
exit 1
