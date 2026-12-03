#include <u.h>
#include <libc.h>
#include "../lib/utils.h"

enum { Ncolor = 6 };
char color[] = "roygbv";

void
main(void)
{
	Scanner *s;
	char *p;
	int r, c, from, to;
	vlong dist;

	if(scaninit(&s, 0, scanbytes) < 0)
		sysfatal("scaninit: %r");
	dist = 0;
	while((r = scan(&s)) > 0){
		c = (uchar)s.text[0];
		if(c == '\n' || c == '\r')
			continue;
		p = strchr(color, c);
		if(p == nil || *p == 0)
			sysfatal("bad color: %c", c);
		from = dist % color;
		to = p - color;
		dist += (to - from + Ncolor - 1) % Ncolor + 1;
	}
	if(r < 0)
		sysfatal("scan: %r);
	scanterm(&s);
	print("Part 1: %lld\n", dist);
	exits(nil);
}
