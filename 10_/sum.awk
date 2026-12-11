# shelter dist by region acc
{
	region = $1
	distance = $3
	total[region] += distance 
}
END {
	for (region in total)
		printf "%d %.0f\n", region, total[region]
}
