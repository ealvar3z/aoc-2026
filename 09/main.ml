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

exception Contradiction

let ( >> ) : ('a -> 'b) -> ('b -> 'c) -> 'a -> 'c =
  fun f g x -> g (f x)

let ( << ) : ('b -> 'c) -> ('a -> 'b) -> 'a -> 'c =
  fun f g x -> f (g x)

let sum : (int -> 'a -> int) -> 'a array -> int =
  fun f xs ->
    Array.to_seqi xs
    |> Seq.fold_left (fun acc (i, x) -> acc + f i x) 0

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

let required : tile -> direction -> bool =
  fun t d ->
    match t with
    | Block -> false
    | Trace [] -> raise Contradiction
    | Trace xs -> List.for_all (fun s -> connects s d) xs

let restrict : (shape -> bool) -> tile -> tile =
  fun predicate -> function
    | Block -> Block
    | Trace xs ->
        match List.filter predicate xs with
        | [] -> raise Contradiction
        | ys -> Trace ys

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
  fun neighbor ->
    restrict (fun s ->
      List.for_all
        (fun d -> compatible d s (neighbor d))
        directions)

module Grid = struct
  let height : board -> int = Array.length

  let width : board -> int =
    fun g -> if height g = 0 then 0 else Array.length g.(0)

  let index : board -> position -> int =
    fun g (r, c) -> r * width g + c

  let count : board -> int =
    sum (fun _ -> sum (fun _ -> function
      | Block -> 0
      | Trace _ -> 1))

  let iter : (position -> tile -> unit) -> board -> unit =
    fun f ->
      Array.iteri (fun r -> Array.iteri (fun c -> f (r, c)))

  let map : (position -> tile -> tile) -> board -> board =
    fun f ->
      Array.mapi (fun r -> Array.mapi (fun c -> f (r, c)))
end

let sweep : board -> board =
  fun g -> Grid.map (fun p -> revise (get g << step p)) g

let rec fix : ('a -> 'a) -> 'a -> 'a =
  fun f x ->
    let y = f x in 
    if x = y then x else fix f y

let repair : board -> board =
  fix sweep 

module Circuit : sig
  type t
  val build : board -> t
  val board : t -> board
  val component : t -> position -> int
  val spanning : t -> int -> bool
  val spanning_pair : t -> int -> int -> bool
end = struct
  type t = {
    board : board;
    parent : int array;
    size : int array;
    total : int;
  }

  let create : board -> t =
    fun g ->
      let n = Grid.height g * Grid.width g in
      let total = Grid.count g in
      if total = 0 then raise Contradiction;
      { board = g; parent = Array.init n Fun.id;
        size = Array.make n 1; total }

  let board : t -> board =
    fun c -> c.board

  let rec root : t -> int -> int =
    fun c x ->
      let p = c.parent.(x) in
      if p = x then x
      else (
        let r = root c p in
        c.parent.(x) <- r;
        r)

  let component : t -> position -> int =
    fun c -> Grid.index c.board >> root c

  let size : t -> int -> int =
    fun c i -> c.size.(i)

  let spanning : t -> int -> bool =
    fun c i -> size c i = c.total

  let spanning_pair : t -> int -> int -> bool =
    fun c a b -> a <> b && size c a + size c b = c.total

  let merge : t -> int -> int -> unit =
    fun c a b ->
      let a, b = if size c a >= size c b then a, b else b, a in
      c.parent.(b) <- a;
      c.size.(a) <- size c a + size c b

  let join : t -> int -> int -> unit =
    fun c a b ->
      if a <> b then merge c a b
      else if not (spanning c a) then raise Contradiction

  let connect : t -> position -> direction -> unit =
    fun c p d ->
      join c (component c p) (component c (step p d))

  let discover : t -> position -> tile -> unit =
    fun c p t ->
      [E; S]
      |> List.filter (required t)
      |> List.iter (connect c p)

  let build : board -> t =
    fun g ->
      let c = create g in
      Grid.iter (discover c) g;
      c
end

module Subtour = struct
  let targets : Circuit.t -> position -> tile -> shape -> int list =
    fun c p t s ->
      ports s
      |> List.filter (required t >> not)
      |> List.map (step p >> Circuit.component c)

  let edge_ok : Circuit.t -> int -> int list -> bool =
    fun c origin ->
      List.for_all (fun target ->
        origin <> target || Circuit.spanning c origin)

  let shape_ok : Circuit.t -> int -> int list -> bool =
    fun c origin -> function
      | [a; b] when a = b && origin <> a ->
          Circuit.spanning_pair c origin a
      | _ -> true

  let admissible : Circuit.t -> position -> tile -> shape -> bool =
    fun c p t s ->
      let origin = Circuit.component c p in
      let ts = targets c p t s in
      edge_ok c origin ts && shape_ok c origin ts

  let prune_tile : Circuit.t -> position -> tile -> tile =
    fun c p t -> restrict (admissible c p t) t

  let prune : Circuit.t -> board =
    fun c -> Grid.map (prune_tile c) (Circuit.board c)
end

let subtours : board -> board =
  Circuit.build >> Subtour.prune

let propagate : board -> board =
  fix (repair >> subtours)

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

let price : board -> int =
  sum (fun r ->
    sum (fun c -> function
      | Trace [s] -> cost s * (1 + r + 1000 * c)
      | _ -> 0))

let complete : board -> board =
  fun g ->
    if Array.for_all
      (Array.for_all (function
        | Block | Trace [_] -> true
        | _ -> false)) g
    then g
    else failwith "unresolved circuit"

let part1 : string array -> int =
  parse >> repair >> price

let part2 : string array -> int =
  parse >> propagate >> complete >> price

let () =
  let input = 
    In_channel.input_lines stdin |> Array.of_list
  in
  Printf.printf "001 %d\n" (part1 input);
  Printf.printf "002 %d\n" (part2 input)




