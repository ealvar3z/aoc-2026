# Load the transition relation.

FILENAME == ARGV[1] {
    for (direction = 1; direction <= 4; direction++)
        moves[$1, direction] = $(direction + 1)

    tiles[$1] = $6

    next
}

# Execute the instruction sequence.

{
    robots = split($1, positions, ",")

    for (step = 1; step <= length(instructions); step++) {
        direction = index("UDLR", substr(instructions, step, 1))

        if (!direction) exit 1

        for (robot = 1; robot <= robots; robot++)
            positions[robot] = moves[positions[robot], direction]
    }

    # Verify that every robot occupies a distinct shelter.

    for (robot = 1; robot <= robots; robot++)
        if (tiles[positions[robot]] != "S" ||
            positions[robot] in occupied)
            exit 1
        else
            occupied[positions[robot]] = 1

    print length(instructions)
}
