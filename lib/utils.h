#ifndef AOC_UTILS_H
#define AOC_UTILS_H

typedef struct Token Token;
typedef struct Scanner Scanner;
typedef long (*Splitfn)(const char*, long, int, Token*);

struct Token {
	const char *text;
	long len;
};

struct Scanner {
	int fd;
	Splitfn split;
	char *buf;
	long cap;
	long start;
	long end;
	const char *text;
	long len;
	int eof;
	int stop;
};

int	scaninit(Scanner*, int, Splitfn);
int	scan(Scanner*);
char*	scantext(Scanner*);
void	scanterm(Scanner*);
long	scanbytes(const char*, long, int, Token*);
long	scanlines(const char*, long, int, Token*);

#endif
