DAY=01
INPUT=$DAY/input.txt

CTARG=$DAY/a.out
GTARG=$DAY/b.out
OFILES=$DAY/main.o lib/utils.o

GO=/opt/homebrew/bin/go
MKSHELL=/bin/sh
PATH=$PLAN9/bin:/opt/homebrew/bin:/usr/bin:/bin

OCAMLOPT=opam exec --switch=oxcaml -- ocamlopt
OXTARG=$DAY/main-ox
OXSRC=$DAY/main.ml

all:V: $CTARG $GTARG

c:V: $CTARG

go:V: $GTARG

$CTARG: $OFILES
    9l -o $target $prereq

%.o: %.c
    9c -c -o $target $prereq

$GTARG: $DAY/main.go
    $GO build -o $target $prereq

run-c:V: $CTARG
    ./$CTARG < $INPUT

run-go:V: $GTARG
    ./$GTARG < $INPUT

run-rc:V:
    $PLAN9/bin/rc ./$DAY/main.rc < $INPUT

run:V: $CTARG $GTARG
    echo '=== C ==='
    ./$CTARG < $INPUT
    echo '=== Go ==='
    ./$GTARG < $INPUT
    echo '=== rc ==='
    $PLAN9/bin/rc ./$DAY/main.rc < $INPUT

sample:V:
    $PLAN9/bin/rc ./$DAY/main.rc < $DAY/sample.txt

$OXTARG: $OXSRC
	$OCAMLOPT -O3 -o $target $prereq

run-ox:V: $OXTARG
	./$OXTARG < $INPUT

sample-ox:V: $OXTARG
	./$OXTARG < $DAY/sample.txt

clean:V:
    rm -f $CTARG $GTARG $OFILES $OXTARG $DAY/*.cmx $DAY/*.cmi $DAY/*.o
