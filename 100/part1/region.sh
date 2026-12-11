#!/bin/bash

set -euo pipefail

root=$(cd "$(dirname "$0")" && pwd)

region=$1
directory=${region%.grid}

mkdir -p "$directory"
if test -s "$directory/cost.txt"; then
	cat "$directory/cost.txt"
	exit 0
fi

awk -f "$root/moves.awk" "$region" |
    sort -n > "$directory/moves.txt"

cd "$directory"

grep '@' moves.txt |
    cut -d ' ' -f1 |
    paste -sd ',' - > start.txt

bash "$root/frontier.sh" > cost.tmp
mv cost.tmp cost.txt

cat cost.txt
