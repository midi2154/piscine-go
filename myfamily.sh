#!/bin/bash


if [ -z "$HERO_ID" ]; then
  echo "HERO_ID environment variable is not set."
  exit 1
fi

curl -s https://acad.learn2earn.ng/assets/superhero/all.json | jq -r --arg id "$HERO_ID" '
  .[] 
  | select(.id == ($id | tonumber)) 
  | if .relatives == null then "" else .relatives | gsub("\""; "") end
' | tr -d '\n'
