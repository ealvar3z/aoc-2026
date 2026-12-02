#include <u.h>
#include <libc.h>
#include <bio.h>
#include <ctype.h>

enum {
	Npick = 3
};

typedef struct Count Count;
struct Count {
	vlong id;
	vlong n;
};

int
countcmp(const void *va, const void *vb)
{
	const Count *a, *b;

	a = va;
	b = vb;
	return (a->n < b->n) - (a->n > b->n);
}

void
main(void)
{
	Biobuf b;
	Count *count, *grown;
	char *s, *end;
	vlong id, p1, p2;
	int i, n, capacity;

	if(Binit(&b, 0, OREAD) < 0)
		sysfatal("Binit: %r");

	count = nil;
	n = capacity = 0;
	while((s = Brdstr(&b, '\n', 1)) != nil){
		id = strtoll(s, &end, 10);
		if(end == s)
			sysfatal("invalid id: %s", s);
		while(isspace((uchar)*end))
			end++;
		if(*end != '\0')
			sysfatal("invalid id: %s", s);
		free(s);
		for(i = 0; i < n; i++)
			if(count[i].id == id)
				break;
		if(i == n){
			if(n == capacity){
				capacity = capacity ? 2*capacity : 64;
				grown = realloc(count, capacity * sizeof count[0]);
				if(grown == nil)
					sysfatal("realloc: %r");
				count = grown;
			}
			count[n].id = id;
			count[n].n = 0;
			n++;
		}
		count[i].n++;
	}
	Bterm(&b);

	if(n < 2*Npick)
		sysfatal("need at least six distinct ids");

	qsort(count, n, sizeof count[0], countcmp);
	if(count[Npick-1].n == count[Npick].n ||
	   count[n-Npick-1].n == count[n-Npick].n)
		sysfatal("frequency tie at a selection cutoff");

	p1 = p2 = 1;
	for(i = 0; i < Npick; i++){
		p1 *= count[i].id;
		p2 *= count[n-1-i].id;
	}
	free(count);
	print("Part 1: %lld\n", p1);
	print("Part 2: %lld\n", p2);
	exits(nil);
}
