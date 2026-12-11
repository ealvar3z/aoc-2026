BEGIN {
    RS = ""
}

{
    filename = sprintf("%s/region-%06d.grid", directory, NR)

    print $0 > filename
    close(filename)
}
