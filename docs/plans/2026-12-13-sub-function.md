# Plan: add `Sub` next to `Add`

**Spec (brief):** "Add `Sub(a, b int) int` to the scratch repo with a table test, next to `Add`."

**Repo facts:** Go module `example.com/repscratch` (go 1.27), package `repscratch`.
`calc.go` holds `Add`; `calc_test.go` holds `TestAdd` (a single-case test, not table-driven).

**Assumptions (safe defaults, unattended run):**
- `Sub` returns `a - b`, the conventional meaning of the name.
- "next to `Add`" means directly below `Add` in `calc.go`, with its test directly below `TestAdd` in `calc_test.go`.
- `TestAdd` stays as it is; the brief asks for a table test for `Sub` only.
- Plain `int` arithmetic, matching `Add` (overflow wraps, as `Add` does); no extra handling.

**File map:**
- Modify: `calc.go` - add `Sub` below `Add`.
- Modify: `calc_test.go` - add `TestSub` (table-driven) below `TestAdd`.

No slow checks exist; `go test ./...` runs in about a second, so there are no batch points.

---

### Task 1: `Sub` with a table test

**Files:**
- Modify: `calc.go`
- Test: `calc_test.go`

**Depends on:** None

- [ ] Write failing test - append to the end of `calc_test.go` (after `TestAdd`):
  ```go

  func TestSub(t *testing.T) {
  	tests := []struct {
  		name string
  		a, b int
  		want int
  	}{
  		{"positive result", 5, 3, 2},
  		{"negative result", 3, 5, -2},
  		{"zero operands", 0, 0, 0},
  		{"subtract negative", 2, -3, 5},
  		{"equal operands", 7, 7, 0},
  	}
  	for _, tt := range tests {
  		t.Run(tt.name, func(t *testing.T) {
  			if got := Sub(tt.a, tt.b); got != tt.want {
  				t.Errorf("Sub(%d, %d) = %d, want %d", tt.a, tt.b, got, tt.want)
  			}
  		})
  	}
  }
  ```

- [ ] Verify failure
  Run: `go test ./...`
  Expected: FAIL - build error `undefined: Sub`.

- [ ] Implement - append to the end of `calc.go` (after the `Add` line):
  ```go

  // Sub returns a - b.
  func Sub(a, b int) int { return a - b }
  ```

- [ ] Verify pass
  Run: `gofmt -l . && go vet ./... && go test -v ./...`
  Expected: `gofmt -l` prints nothing; vet clean; `TestAdd` and all five `TestSub` subtests PASS.

- [ ] Commit
  `git add calc.go calc_test.go && git commit -m "feat: add Sub with table test"`
