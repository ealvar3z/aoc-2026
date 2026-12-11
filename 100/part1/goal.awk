# A state is terminal iff every robot
# occupies a distinct shelter.
FILENAME == ARGV[1] {
    if ($6 == "S")
        shelters[$1] = 1

    next
}

{
    robots = split($1, positions, ",")
    delete occupied

    for (robot = 1; robot <= robots; robot++) {
        position = positions[robot]

        if (!(position in shelters) ||
            position in occupied)
            next

        occupied[position] = 1
    }

    print $1
    exit
}
