#!/bin/bash

set -euo pipefail

input=${1:-input.txt}
jobs=${JOBS:-4}

key=$(
    shasum -a 256 "$input" *.awk frontier.sh region.sh |
    shasum -a 256 |
    cut -d ' ' -f1
)

directory="work/$key"

mkdir -p "$directory"

awk -v directory="$directory" -f split.awk "$input"

parallel -k -j "$jobs" \
    --halt soon,fail=1 \
    --joblog "$directory/jobs.tsv" \
    bash region.sh {} ::: "$directory"/*.grid \
    > "$directory/costs.txt"

paste -sd '*' "$directory/costs.txt" | bc
