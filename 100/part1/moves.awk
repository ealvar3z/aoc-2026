NR == 1 {
	stride = length($0) + 2
	offset[1] = -stride
	offset[2] = stride
	offset[3] = -1
	offset[4] =  1
}

{
	for (col = 1; col <= length($0); col++) {
		tile = substr($0, col, 1)
		if (tile != "#")
			tiles[NR * stride + col] = tile
	}
}
END {
	for (pos in tiles) {
		printf "%d", pos
		for (dir = 1; dir <= 4; dir++) {
			nbor = pos + offset[dir]
			printf " %d", \
				nbor in tiles ? nbor : pos
		}
		printf " %s\n", tiles[pos]
	}
}

