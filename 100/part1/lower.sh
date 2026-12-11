#!/bin/bash

set -euo pipefail

export LC_ALL=C

cp subset.txt frontier.txt
cp subset.txt visited.txt

depth=0

while test -s frontier.txt; do
    if test -n "$(awk -f goal.awk moves.txt frontier.txt)"; then
        printf '%d\n' "$depth"
        exit 0
    fi

    awk -f broadcast.awk moves.txt frontier.txt |
        cut -d ' ' -f2 |
        sort -u |
        comm -23 - visited.txt > next.txt

    sort -m -u visited.txt next.txt > merged.txt

    mv merged.txt visited.txt
    mv next.txt frontier.txt

    depth=$((depth + 1))
done

exit 1
