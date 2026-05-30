---
name: Go Fundamentals
tags: [go, programming]
---

# Zero value of `int`, `float64`, `bool`
`int`/`float64` = `0`, `bool` = `false`. No uninitialized variables in Go.

---

# Zero value of `string`
`""` (empty string), not `nil`. Strings are value types.

---

# Q: Which of these has a zero value of `nil`?
- [ ] `int`
- [ ] `string`
- [ ] `struct{}`
- [x] `map[string]int`
> Slices, maps, channels, funcs, pointers, and interfaces all zero to `nil`.

---

# Difference between `var x int = 5` and `x := 5`
`var` works at package or function scope; `:=` is short declaration, **function scope only**, and requires at least one new variable on the LHS.

---

# Scope rule for `:=` inside an `if`
The variable is scoped to the `if`/`else` block only: `if v, err := f(); err != nil { ... }`.

---

# Three fields backing a slice header
Pointer to underlying array, `len`, and `cap`. A slice is a small struct, not the array itself.

---

# What does `append` do when `cap` is exceeded?
Allocates a new backing array (typically doubling), copies, and returns a new slice header. Old slice still points to old array.

---

# Q: After `b := a[:2]; b = append(b, 99)`, what's true if `cap(a) > 2`?
- [ ] `a` is unchanged
- [x] `a[2]` is now `99`
- [ ] Compile error
- [ ] Panic at runtime
> Re-slicing shares the backing array, so `append` writes into `a`'s memory when capacity allows.

---

# Zero value of a `map`, and how to make it usable
Zero value is `nil`. Reads return zero value; **writes panic**. Use `make(map[K]V)` or a literal.

---

# Result of `v, ok := m[key]` when key absent
`v` is the value type's zero value, `ok` is `false`. The comma-ok idiom distinguishes "missing" from "present with zero".

---

# `range` over a map: ordering guarantee?
**None.** Iteration order is randomized intentionally to prevent code depending on it.

---

# `range` over a channel — when does it stop?
When the channel is **closed** and drained. Ranging over an open, empty channel blocks.

---

# Unbuffered channel send behavior
`ch <- v` blocks until another goroutine executes `<-ch`. Synchronous rendezvous.

---

# Buffered channel: when does send block?
When the buffer is full. Receive blocks when buffer is empty.

---

# Q: Receiving from a closed channel returns:
- [ ] panic
- [x] zero value with `ok == false`
- [ ] zero value with `ok == true`
- [ ] blocks forever
> Sending to a closed channel panics; receiving never does.

---

# Behavior of send/receive on a `nil` channel
**Blocks forever.** Useful in `select` to disable a case dynamically.

---

# Purpose of `select` `default` branch
Makes the `select` **non-blocking** — runs `default` if no other case is ready.

---

# How to launch a goroutine
`go f(args)`. The call returns immediately; `f` runs concurrently. Arguments evaluated at call site.

---

# `sync.Mutex` vs `sync.RWMutex`
`Mutex` is one-at-a-time. `RWMutex` allows many concurrent `RLock` holders OR one `Lock` holder — good when reads dominate writes.

---

# `sync.WaitGroup` usage pattern
`wg.Add(n)` before launching, `defer wg.Done()` inside each goroutine, `wg.Wait()` in the parent. Always `Add` before `go`.

---

# Three things `context.Context` carries
**Cancellation signal**, **deadline/timeout**, and **request-scoped values**. Always pass as the first parameter, named `ctx`.

---

# `defer` evaluation rules
Deferred calls run in **LIFO** order when the function returns. **Arguments evaluated immediately**, body runs later.

---

# Q: What prints? `i := 0; defer fmt.Println(i); i = 5`
- [x] `0`
- [ ] `5`
- [ ] nothing
- [ ] compile error
> Argument `i` is captured at defer time, not at call time.

---

# `panic` / `recover` — where does `recover` work?
Only inside a **deferred function**. Outside `defer`, `recover` returns `nil`.

---

# Error vs panic philosophy in Go
Return `error` for expected failures (I/O, parsing). `panic` for programmer bugs / unrecoverable state. Don't use panic for control flow.

---

# How does a type satisfy an interface in Go?
**Implicitly** — if its method set includes all the interface's methods. No `implements` keyword.

---

# Empty interface `interface{}` / `any`
Satisfied by every type. Used as a generic container; pulls type out with assertion or switch.

---

# Type assertion syntax (safe form)
`v, ok := x.(T)`. If `x`'s dynamic type isn't `T`, `ok` is `false` (no panic). The single-value form panics.

---

# Type switch syntax
```go
switch v := x.(type) {
case int:  // v is int
case string: // v is string
}
```

---

# Pointer receiver vs value receiver
Pointer receiver `(p *T)` can mutate the receiver and avoids copying. Value receiver `(p T)` operates on a copy. Be consistent within a type.

---

# Struct embedding ≠ inheritance — what is it?
**Composition with field/method promotion.** The outer struct gets the embedded type's methods, but there's no subtype polymorphism.

---

# Rule for exported identifiers
Identifier is exported iff it **starts with a capital letter**. Applies to packages, types, fields, methods, functions, constants.

---

# What does `go mod tidy` do?
Adds missing module requirements and removes unused ones from `go.mod` and `go.sum`.

---

# Build tag syntax (modern)
`//go:build linux && amd64` as the first non-blank line, followed by a blank line, then `package`.

---

# What is `iota`?
A `const`-block counter that resets to `0` per block and increments by `1` per `ConstSpec`. Used to build enums.

---

# Q: A `rune` in Go is an alias for:
- [ ] `byte`
- [ ] `uint8`
- [x] `int32`
- [ ] `uint32`
> `byte` = `uint8`; `rune` = `int32` (a Unicode code point).

---

# Are Go strings mutable?
**No.** Strings are immutable byte sequences. Convert to `[]byte` or `[]rune` to modify, then back to `string`.

---

# Efficient string concatenation in a loop
Use `strings.Builder` and `b.WriteString(...)`, then `b.String()`. Avoids O(n^2) copies of `+=`.

---

# `%v` vs `%+v` vs `%#v`
`%v` default format; `%+v` adds **field names** for structs; `%#v` Go-syntax representation (useful for debug).

---

# JSON struct tag syntax
`` `json:"field_name,omitempty"` ``. Without a tag, JSON key matches the **exported** field name verbatim.

---

# Common goroutine leak cause
Goroutine blocked on a channel send/receive that will never happen (no reader, or cancelled parent didn't signal). Use `context` + `select` to exit.

---

# Flag to enable the race detector
`go run -race` / `go test -race` / `go build -race`. Adds runtime instrumentation; slower but finds data races.

---

# Q: `const` vs `var` in Go — which is true?
- [ ] Both can hold function results
- [x] `const` must be a compile-time constant expression
- [ ] `const` can be assigned at runtime
- [ ] `var` cannot be at package scope
> Constants are evaluated at compile time and cannot hold runtime values like `time.Now()`.
