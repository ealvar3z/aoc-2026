BEGIN {
    print "digraph broadcast {"
}

{
    printf "  \"%s\" -> \"%s\" [label=\"%s\"];\n",
        $1, $2, $3
}

END {
    print "}"
}
