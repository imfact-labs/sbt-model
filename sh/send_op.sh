#!/bin/bash



command=$1
api="http://localhost:54320"
height=$(curl -s $api | jq " ._embedded[0] | .last_manifest.height ")
echo -e "current height: $height"

tmpfile=$(mktemp)
bash "$command" | tee "$tmpfile"

response=$( curl -s -w "\n%{http_code}" -X POST $api/builder/send -H "Content-Type: application/json" -d @"$tmpfile")

body=$(echo "$response" | sed '$d')
http_status=$(echo "$response" | tail -n1)

if [ "$http_status" -ne 200  ]; then
  echo ""
  echo "요청이 실패했습니다. status code: $http_status"
  echo "response: $body"
  echo ""
  exit 1
fi

echo ""

count=0

while [ $count -le 20 ]
do
  nheight=$(curl -s $api | jq " ._embedded[0] | .last_manifest.height ")
  if [ $nheight != $height ]; then
    break
  fi
  echo -e "fetched height: $nheight\n"
  sleep 1
  ((count++))
done

echo "processed height: $nheight"