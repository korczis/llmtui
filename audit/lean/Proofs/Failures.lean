/-
  Formal failure proofs for the llmtui audit — Lean 4, no Mathlib.

  Each section models the buggy logic exactly as the source carries it and
  proves the property that makes it a defect. The point is not that correct
  code could exist; it is that THIS logic, as written, violates the behaviour
  the code claims. `native_decide` evaluates the model on the shown inputs.

  Commit 65bca16. Educational: it shows a found bug reduced to a checkable
  statement a machine refuses to let us fudge.
-/

namespace Audit

/- ===================================================================== -/
/- N47 — a case fold makes two different files look like one.            -/
/- internal/agent/criteria.go:373 lowercases both sides before compare,  -/
/- so reading one file satisfies a criterion naming the other.           -/
/- ===================================================================== -/

def canon (s : String) : String := s.toLower

theorem n47_distinct_files_collapse :
    canon "Notes.txt" = canon "notes.txt" ∧ "Notes.txt" ≠ "notes.txt" := by
  native_decide

/- ===================================================================== -/
/- F06 / N45 — the idempotency key drops path and body, so two distinct  -/
/- writes share one key. On resume the second is skipped and reported OK.-/
/- internal/history/operations.go:201.                                   -/
/- ===================================================================== -/

structure Call where
  id   : String   -- generated "call_1", restarts every process
  tool : String
  path : String
  body : String
deriving DecidableEq

/-- The key for an ID-bearing call is the ID alone. -/
def keyOf (c : Call) : String := c.id

def writeA : Call := ⟨"call_1", "write_file", "a.txt", "A"⟩
def writeB : Call := ⟨"call_1", "write_file", "b.txt", "B"⟩

/-- Two writes to different paths with different content collide, so after a
    resume the runtime treats the second as already done. -/
theorem f06_distinct_writes_collide :
    keyOf writeA = keyOf writeB ∧ writeA ≠ writeB := by
  native_decide

/- ===================================================================== -/
/- F29 — a line is matched only to the buffer limit, yet the scan reports -/
/- `complete = true` and a total of zero. internal/tools/search_v2.go.    -/
/- ===================================================================== -/

/-- Model: read the first `limit` runes, test the marker, always claim the
    scan was complete. Returns (matchFound, reportedComplete). -/
def scan (limit : Nat) (marker : Char) (line : List Char) : Bool × Bool :=
  ((line.take limit).contains marker, true)

/-- A 20000-rune line whose only match sits past the 16384-byte buffer. -/
def longLine : List Char := (List.replicate 20000 'x') ++ ['Q']

/-- The scan reports "not found, and the scan was exhaustive", while the
    character really is on the line. -/
theorem f29_false_exhaustive_zero :
    scan 16384 'Q' longLine = (false, true) ∧ longLine.contains 'Q' = true := by
  native_decide

/- ===================================================================== -/
/- F28 — edit_file uses a non-overlapping count and treats 1 as unique,   -/
/- so an ambiguous replacement is applied to the first of two places.     -/
/- internal/tools/tools.go:1397.                                          -/
/- ===================================================================== -/

def isPrefixL : List Char → List Char → Bool
  | [], _ => true
  | _::_, [] => false
  | a :: as, b :: bs => (a == b) && isPrefixL as bs

/-- Count occurrences the way strings.Count does: on a match, jump past the
    whole needle (no overlaps); `fuel` bounds the recursion. -/
def countNoOverlap : Nat → List Char → List Char → Nat
  | 0, _, _ => 0
  | _, _, [] => 0
  | f + 1, pat, s =>
      if isPrefixL pat s then 1 + countNoOverlap f pat (s.drop pat.length)
      else countNoOverlap f pat s.tail

def banana : List Char := "banana".toList
def ana : List Char := "ana".toList

/-- "ana" occurs at index 1 and at index 3 of "banana" — two distinct, valid
    edit sites — yet the non-overlapping count is 1, so the edit is accepted
    as unambiguous and written to the first. -/
theorem f28_ambiguous_passes_as_unique :
    isPrefixL ana (banana.drop 1) = true ∧
    isPrefixL ana (banana.drop 3) = true ∧
    (1 : Nat) ≠ 3 ∧
    countNoOverlap 100 ana banana = 1 := by
  native_decide

/- ===================================================================== -/
/- F41 — a build made after a tag ranks below it, so self-update offers   -/
/- the older tag as an upgrade. internal/selfupdate/version.go:124.       -/
/- ===================================================================== -/

structure Ver where
  nums : Nat × Nat × Nat
  pre  : Option String   -- none = a release; some = a pre-release / git-describe tail

def cmp3 (a b : Nat × Nat × Nat) : Ordering :=
  match compare a.1 b.1 with
  | .eq => match compare a.2.1 b.2.1 with
           | .eq => compare a.2.2 b.2.2
           | o => o
  | o => o

/-- SemVer precedence: equal numbers, then a release outranks any pre-release. -/
def cmpVer (a b : Ver) : Ordering :=
  match cmp3 a.nums b.nums with
  | .eq => match a.pre, b.pre with
           | none,   none   => .eq
           | none,   some _ => .gt
           | some _, none   => .lt
           | some x, some y => compare x.length y.length
  | o => o

def built : Ver := ⟨(1, 0, 22), some "3-gabc123"⟩  -- `git describe`: 3 commits after v1.0.22
def tag   : Ver := ⟨(1, 0, 22), none⟩

/-- The running build is newer than v1.0.22 (it is 3 commits past the tag),
    yet the comparator ranks it strictly below the tag — so the updater sees
    v1.0.22 as "available" and offers a downgrade. -/
theorem f41_newer_build_ranks_below_tag :
    cmpVer built tag = Ordering.lt := by
  native_decide

end Audit
