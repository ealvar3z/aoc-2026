#!/bin/bash

set -euo pipefail

export LC_ALL=C

root=$(cd "$(dirname "$0")" && pwd)

cp start.txt frontier.txt
sort -u start.txt > visited.txt

rm -f goal.txt

depth=0

while test -s frontier.txt; do
    goal=$(awk -f "$root/goal.awk" moves.txt frontier.txt)

    if test -n "$goal"; then
        printf '%s\n' "$goal" > goal.txt
        printf '%d\n' "$depth"
        exit 0
    fi

    awk -f "$root/broadcast.awk" moves.txt frontier.txt |
        cut -d ' ' -f2 |
        sort -u |
        comm -23 - visited.txt > next.txt

    sort -m -u visited.txt next.txt > merged.txt

    mv merged.txt visited.txt
    mv next.txt frontier.txt

    depth=$((depth + 1))

    printf 'depth=%d frontier=%d visited=%d\n' \
        "$depth" \
        "$(wc -l < frontier.txt)" \
        "$(wc -l < visited.txt)" >&2
done

echo "Unsolvable region" >&2
exit 1
