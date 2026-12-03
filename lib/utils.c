/* Scanner design adapted from Go bufio/scan.go.
 * Copyright 2013 The Go Authors. All rights reserved.
 * See LICENSE.go for the BSD-style license. */
#include <u.h>
#include <libc.h>
#include "utils.h"

enum { Startbufsize = 4096 };

int
scaninit(Scanner *s, int fd, Splitfn split)
{
	memset(s, 0, sizeof *s);
	s->fd = fd;
	s->split = split == nil ? scanlines : split;
	s->buf = malloc(Startbufsize);
	if(s->buf == nil){
		werrstr("scanner: out of memory");
		return -1;
	}
	s->cap = Startbufsize;
	return 0;
}

int
scan(Scanner *s)
{
	Token t;
	char *p;
	long advance, cap, n;

	s->text = nil;
	s->len = 0;
	if(s->stop != 0)
		return s->stop < 0 ? -1 : 0;
	for(;;){
		n = s->end - s->start;
		if(n > 0 || s->eof){
			t.text = nil;
			t.len = 0;
			advance = s->split(s->buf+s->start, n, s->eof, &t);
			if(advance < 0)
				goto Error;
			if(advance > n || t.len < 0 ||
			   (t.text != nil && advance == 0)){
				werrstr("scanner: invalid split");
				goto Error;
			}
			s->start += advance;
			if(t.text != nil){
				s->text = t.text;
				s->len = t.len;
				return 1;
			}
			if(advance > 0)
				continue;
		}
		if(s->eof){
			s->stop = 1;
			return 0;
		}
		if(s->start > 0 && (s->end == s->cap || s->start > s->cap/2)){
			s->end -= s->start;
			memmove(s->buf, s->buf+s->start, s->end);
			s->start = 0;
		}
		if(s->end == s->cap){
			if((unsigned long)s->cap > (~0UL >> 1)/2){
				werrstr("scanner: token too large");
				goto Error;
			}
			cap = s->cap * 2;
			p = realloc(s->buf, cap);
			if(p == nil){
				werrstr("scanner: out of memory");
				goto Error;
			}
			s->buf = p;
			s->cap = cap;
		}
		n = read(s->fd, s->buf+s->end, s->cap-s->end);
		if(n < 0)
			goto Error;
		s->end += n;
		s->eof = n == 0;
	}
Error:
	s->stop = -1;
	return -1;
}

char*
scantext(Scanner *s)
{
	char *p;

	if(s->text == nil){
		werrstr("scanner: no token");
		return nil;
	}
	p = malloc((unsigned long)s->len + 1);
	if(p == nil){
		werrstr("scanner: out of memory");
		return nil;
	}
	memmove(p, s->text, s->len);
	p[s->len] = 0;
	return p;
}

void
scanterm(Scanner *s)
{
	free(s->buf);
	memset(s, 0, sizeof *s);
	s->stop = 1;
}

long
scanbytes(const char *data, long n, int ateof, Token *t)
{
	USED(ateof);
	t->text = nil;
	t->len = 0;
	if(n == 0)
		return 0;
	t->text = data;
	t->len = 1;
	return 1;
}

long
scanlines(const char *data, long n, int ateof, Token *t)
{
	const char *p;
	long advance, len;

	t->text = nil;
	t->len = 0;
	if(n == 0)
		return 0;
	p = memchr(data, '\n', n);
	if(p != nil){
		len = p - data;
		advance = len + 1;
	}else if(ateof){
		len = n;
		advance = n;
	}else
		return 0;
	if(len > 0 && data[len-1] == '\r')
		len--;
	t->text = data;
	t->len = len;
	return advance;
}
