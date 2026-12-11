# each para is an independent region
BEGIN {
	RS = ""
	FS = "\n"
	print "graph ice {"
}

# id unique nodes across all regions
function node(region, row, column) {
	return "r" region "_" row "_" column
}

{
	region = NR
	for (row = 1; row <= NF; row++)
		for (col = 1; col <= length($row); col++) {
			tile = substr($row, col, 1)

			# found a crystal
			if (tile == "#") continue

			name = node(region, row, col)
			printf "  %s [kind=\"%s\", region=%d];\n",
				name, tile, region 

			# connect the left neighbor
			if (col > 1 &&
				substr($row, col-1, 1) != "#")
				printf "  %s -- %s;\n",
					name, node(region, row, col-1)

			# connect the northern neighbor
			if (row > 1 &&
				col <= length($(row-1)) &&
				substr($(row-1), col, 1) != "#")
				printf "  %s -- %s;\n",
					name, node(region, row-1, col)
		}
}
END {
	print "}"
}
