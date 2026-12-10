type direction = N | E | S | W

type shape =
  | Vertical
  | Horizontal
  | F | Seven | L | J

type tile =
  | Block
  | Trace of shape list

type position = int * int 
type board = tile array array

let shapes : shape list =
  [Vertical; Horizontal; F; Seven; L; J]

let directions : direction list =
  [N; E; S; W]

let opposite : direction -> direction = function
  | N -> S
  | S -> N
  | E -> W
  | W -> E 

let ports : shape -> direction list = function
  | Vertical    -> [N; S]
  | Horizontal  -> [E; W]
  | F           -> [E; S]
  | Seven       -> [S; W]
  | L           -> [N; E]
  | J           -> [N; W]

let connects : shape -> direction -> bool = 
  fun s d -> List.mem d (ports s)

let compatible : direction -> shape -> tile -> bool =
  fun d a -> function
    | Block -> not (connects a d)
    | Trace bs ->
        List.exists
        (fun b -> connects a d = connects b (opposite d))
        bs

let step : position -> direction -> position =
  fun (r, c) -> function
    | N -> (r-1, c)
    | E -> (r, c+1)
    | S -> (r+1, c)
    | W -> (r, c-1)

let get : board -> position -> tile =
  fun g (r, c) ->
    if r < 0 || r >= Array.length g ||
       c < 0 || c >= Array.length g.(r)
    then Block
    else g.(r).(c)

let revise : (direction -> tile) -> tile -> tile =
  fun neighbor -> function
    | Block -> Block
    | Trace xs ->
        match List.filter
          (fun s ->
            List.for_all
              (fun d -> compatible d s (neighbor d))
              directions)
          xs
        with
        | [] -> failwith "empty trace domain"
        | ys -> Trace ys

let sweep : board -> board =
  fun g ->
    Array.mapi (fun r row ->
        Array.mapi (fun c col ->
            revise (fun d -> get g (step (r, c) d)) col
            ) row
    ) g

let rec fix : ('a -> 'a) -> 'a -> 'a =
  fun f x ->
    let y = f x in 
    if x = y then x else fix f y

let repair : board -> board =
  fix sweep 

let decode : char -> tile = function 
  | '#' -> Block 
  | '.' -> Trace shapes 
  | '|' -> Trace [Vertical]
  | '-' -> Trace [Horizontal]
  | 'F' -> Trace [F]
  | '7' -> Trace [Seven]
  | 'L' -> Trace [L]
  | 'J' -> Trace [J]
  | _   -> invalid_arg "tile"

let parse : string array -> board =
  Array.map
  (fun s ->
    Array.init (String.length s)
    (fun i -> decode s.[i]))

let cost : shape -> int = function
  | Vertical    -> 2
  | Horizontal  -> 3
  | F           -> 5
  | Seven       -> 7
  | L           -> 11
  | J           -> 13

let sum : (int -> 'a -> int) -> 'a array -> int =
  fun f xs ->
    Array.to_seqi xs
    |> Seq.fold_left (fun acc (i, x) -> acc + f i x) 0

let price : board -> int =
  sum (fun r ->
    sum (fun c -> function
      | Trace [s] -> cost s * (1 + r + 1000 * c)
      | _ -> 0))

let ( >> ) : ('a -> 'b) -> ('b -> 'c) -> 'a -> 'c =
  fun f g x -> g (f x)

let solve : string array -> int =
  parse >> repair >> price 

let () =
  In_channel.input_lines stdin
  |> Array.of_list
  |> solve
  |> Printf.printf "%d\n"




