$8 == "<" && acc >= $9 { next }
$8 == ">" && acc <= $9 { next }

$4 == "+" { acc += $5 }
$4 == "-" { acc = $3 - acc }

END { print acc }
