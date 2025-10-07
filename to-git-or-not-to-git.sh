#!/bin/bash
jq -r '.[] | select(.id == 170) | "\(.name) \(.powerstats.power) \(.appearance.gender)"' <(curl -s https://acad.learn2earn.ng/assets/superhero/all.json)
