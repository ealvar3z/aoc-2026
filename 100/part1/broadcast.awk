FILENAME == ARGV[1] {
    for (direction = 1; direction <= 4; direction++)
        moves[$1, direction] = $(direction + 1)

    next
}

{
    state = $1
    robots = split(state, positions, ",")

    for (direction = 1; direction <= 4; direction++) {
        successor = ""

        for (robot = 1; robot <= robots; robot++)
            successor = successor \
                (robot == 1 ? "" : ",") \
                moves[positions[robot], direction]

        if (state != successor)
            print state, successor, substr("UDLR", direction, 1)
    }
}
