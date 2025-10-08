#!/bin/bash

if [ -z "$HERO_ID" ]; then
  echo "Error: HERO_ID environment variable is not set."
  exit 1
fi

URL="https://acad.learn2earn.ng/assets/superhero/all.json"

curl -s $URL | jq -r --arg id "$HERO_ID" '.[] | select(.id==($id|tonumber)) | .relatives' | sed 's/"//g'
