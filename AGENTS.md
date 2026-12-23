# Development Guidelines — bc-wallet-common-lib-unifields

> **Repository:** `github.com/crypto-bundle/bc-wallet-common-lib-unifields`
> **Maintainer:** [@gudron (Alex V Kotelnikov)](https://github.com/gudron)
> **License:** [MIT NON-AI](./LICENSE)

## Package overview

This repo contains **four** packages under `pkg/unifields/`:

| Package | Variant | Storage pattern | Per-field alloc | Struct size | Interface |
|---------|---------|----------------|-----------------|-------------|-----------|
| `unifields` (root) | Shared interface + collections | Slice of `Unifielder` | N/A | N/A | Defines `Unifielder`; collections hold `Unifielder` items |
| `val` | Value-based | Flat value fields | Zero | ~56 bytes | Implements `Unifielder` |
| `ptr` | Pointer-based | Pointer fields | One alloc per factory | ~80 bytes | Implements `Unifielder` |
| `gen` | Generic-functions-based | Single `any` value, generic access | 0–1 (interface boxing) | ~16 bytes | Implements `Unifielder` |

**Dependency rule (hard invariant):** `val`, `ptr` and `gen` are independent
"pick-and-choose" packages — not a single file in them imports the root `unifields`
package (nor any sibling package), in code or in tests. The root package defines the
`Unifielder` interface and the collections; it does not import the children either —
only the root tests do (see `unifielder_consistency_test.go`), which is where
compile-time interface satisfaction is asserted. Satisfaction is structural
(implicit), never via an import.

**Quick access:** pick an implementation package and use its factories directly:
`val.String(...)`, `val.Int(...)`, `ptr.Int(...)`, `gen.New[T]`, ... Both `val.Unifield`
and `ptr.UnifieldPtr` share the same 15 supported types and identical API conventions.
Use `val` for zero-allocation hot paths; use `ptr` when pointer identity or deferred
binding is needed; use `gen` for compile-time type safety.

For collections, use the thread-safe collections of the root package —
`UnifielderStack` (LIFO) and `UnifielderList` (ordered list). They are the only
collections of the library and operate purely on the `Unifielder` interface without
depending on the `val`/`ptr`/`gen` packages and without pooling behavior. Create
fields with any factory (`val.String(...)`, `ptr.Int(...)`,
`gen.New[T](...)`, `gen.Err(...)`) and pass them to `Push`/`Add` — collections do
not provide typed pushers/adders. All three implementations satisfy `Unifielder`
directly; no adapter wrappers are involved.

### File layout

```text
pkg/unifields/
├── doc.go                        # Package-level godoc + AI reference
├── unifielder.go                 # Unifielder interface definition + cloneUnifielder helper
├── callback.go                   # CallbackFunc type + callbackRegistry (persistent callbacks)
├── stack.go                      # UnifielderStack — impl-agnostic LIFO stack (thread-safe, no pooling)
├── list.go                       # UnifielderList — impl-agnostic ordered list (thread-safe, no pooling)
├── unifielder_consistency_test.go # Cross-implementation consistency tests + compile-time interface assertions
├── callback_test.go              # Persistent callback registration tests (stack + list, concurrent)
├── stack_test.go                 # UnifielderStack unit tests (+ concurrent tests)
├── stack_benchmark_test.go       # UnifielderStack benchmarks
├── list_test.go                  # UnifielderList unit tests (+ concurrent tests)
└── list_benchmark_test.go        # UnifielderList benchmarks
└─️ val/
    ├── unified_field.go          # Unifield struct, factories, Clone(), MarshalTo*
    ├── unified_field_test.go     # Val unit tests
    └─️ unified_field_benchmark_test.go # Benchmarks (factory, clone, marshal)
└─️ ptr/
    ├── unified_field_ptr.go      # UnifieldPtr struct, factories, Clone(), MarshalTo*
    ├── unified_field_ptr_test.go # Ptr unit tests
    ├─️ unified_field_ptr_benchmark_test.go # Ptr benchmarks
└─️ gen/
    ├── field.go                  # Field struct, Value constraint, generic factories/readers, IsEmpty (satisfies Unifielder)
    ├── field_test.go             # Field unit tests
    └── field_benchmark_test.go   # Field benchmarks
```

### Supported types

| Type | Factory | Read method | Backing field (val) | Backing field (ptr) |
|------|---------|-------------|--------------------|--------------------|
| string | `String(val string)` | `MarshalToStr(dst *string)` | `str string` | `strP *string` |
| int | `Int(val int)` | `MarshalToInt(dst *int)` | `i64 int64` | `i64P *int64` |
| int8 | `Int8(val int8)` | `MarshalToInt8(dst *int8)` | `i64 int64` | `i64P *int64` |
| int16 | `Int16(val int16)` | `MarshalToInt16(dst *int16)` | `i64 int64` | `i64P *int64` |
| int32 | `Int32(val int32)` | `MarshalToInt32(dst *int32)` | `i64 int64` | `i64P *int64` |
| int64 | `Int64(val int64)` | `MarshalToInt64(dst *int64)` | `i64 int64` | `i64P *int64` |
| uint | `Uint(val uint)` | `MarshalToUint(dst *uint)` | `u64 uint64` | `u64P *uint64` |
| uint8 | `Uint8(val uint8)` | `MarshalToUint8(dst *uint8)` | `u64 uint64` | `u64P *uint64` |
| uint16 | `Uint16(val uint16)` | `MarshalToUint16(dst *uint16)` | `u64 uint64` | `u64P *uint64` |
| uint32 | `Uint32(val uint32)` | `MarshalToUint32(dst *uint32)` | `u64 uint64` | `u64P *uint64` |
| uint64 | `Uint64(val uint64)` | `MarshalToUint64(dst *uint64)` | `u64 uint64` | `u64P *uint64` |
| float32 | `Float32(val float32)` | `MarshalToFloat32(dst *float32)` | `f64 float64` | `f64P *float64` |
| float64 | `Float64(val float64)` | `MarshalToFloat64(dst *float64)` | `f64 float64` | `f64P *float64` |
| error | `Err(val error)` | `MarshalToError(dst *error)` | `err error` | `errP error` |
| time.Time | `Time(val time.Time)` | `MarshalToTime(dst *time.Time)` | `tm time.Time` | `tmP *time.Time` |

The `gen` implementation stores every value in a single `val any` field (no per-type backing fields, no `valueType` tag). Typed access is performed entirely by generic functions: `gen.New[T]` / typed factories store, `gen.MarshalTo[T]` / typed `MarshalTo*` methods read. The `gen.Value` constraint enumerates the 14 value types; `error` values use the dedicated `gen.Err` factory and `MarshalToError` reader (interfaces with methods cannot be union constraint terms).

### Thread safety (`UnifielderStack` / `UnifielderList`)

The collections use a [`sync.RWMutex`](https://pkg.go.dev/sync#RWMutex) for safe concurrent
access from multiple goroutines. Write operations (`Push`, `PushWithClb`, `PushFields`,
`PushFieldsWithClb`, `Pop`, `PopN`, `Clear`, `Flush`, `Add`, `AddWithClb`, `AddAll`,
`AddAllWithClb`, `RemoveAfter`, `RemoveBefore`) acquire exclusive `mu.Lock()`; read-only
operations (`Len`, `GetTop`, `Peek`, `GetAfter`, `Items`) acquire shared `mu.RLock()`,
allowing concurrent readers.

Each exported method delegates to a private `*NoLock` variant that assumes the caller
already holds the appropriate lock. Never call a `*NoLock` method without holding the lock —
this prevents deadlocks from recursive lock acquisition.

#### Public/private locking matrix (unifields.UnifielderStack / unifields.UnifielderList)

The collections follow the exported/`*NoLock` delegation pattern:

| Exported method | Lock type | Private counterpart |
|----------------|-----------|---------------------|
| `Push`, `PushWithClb`, `PushFields`, `PushFieldsWithClb`, `Pop`, `PopN`, `Clear`, `Flush` (stack) | `mu.Lock()` / `defer mu.Unlock()` | `pushNoLockWithClb`, `pushFieldsNoLockWithClb`, `pop`, `popNNolockInt`, `clearNoLock`, `flush` |
| `Len`, `GetTop`, `Peek` (stack) | `mu.RLock()` / `defer mu.RUnlock()` | `lenNoLock`, `getTopNoLock` |
| `Add`, `AddWithClb`, `AddAll`, `AddAllWithClb`, `RemoveAfter`, `RemoveBefore`, `Clear` (list) | `mu.Lock()` / `defer mu.Unlock()` | `addNoLockWithClb`, `addAllWithClbNoLock`, `removeAfterNoLock`, `removeBeforeNoLock`, `clearNoLock` |
| `Merge`, `MergeWithClb` (list) | `mu.Lock()` on receiver, `mu.RLock()` on source | `mergeWithClbNoLock` |
| `GetAfter`, `Len`, `Items` (list) | `mu.RLock()` / `defer mu.RUnlock()` | inline (slice copy) |

Key properties of the collections:
- **No pooling.** `pop`/`popNNolockInt`/`flush`/`clearNoLock`/`removeAfterNoLock`/`removeBeforeNoLock`
  only reslice the backing slice; removed elements are never returned to a pool and become
  regular GC garbage.
- **Nil-callback strategy via nil checks.** The no-lock helpers delegate validation to
  `callbacks.run(fld, clb)`; a nil `clb` is handled inside `run` (no-op). Plain
  `Push`/`PushFields`/`Add`/`AddAll`/`Merge` wrappers pass `nil` and return the first
  registered-callback error from `run` (nil on success; abort-before-append semantics).
  There is no `nopeCallback` package-level func in the root package.
- **Persistent callbacks via `callbackRegistry`.** Each collection holds a
  `*callbackRegistry` (`callback.go`) — a mutex-guarded slice of `CallbackFunc`.
  `RegisterCallback`/`RegisterCallbacks` append callbacks (nil ones skipped, no removal
  API). Push-time invocation works on a per-value snapshot taken under the registry's
  read lock: registered callbacks run in registration order, then the per-push `clb`.
  The registry field is a pointer with nil-safe methods, so zero-value collections
  (`&UnifielderStack{}`) keep working.
- **No imports of `val`/`ptr`/`gen`** — the root package depends only on the interface
  defined in `unifielder.go`.
- **Cloning goes through `cloneUnifielder`** — a helper that type-asserts `fld.Clone()` back
  to `Unifielder` and falls back to the original field if a custom implementation violates
  the Clone contract (see the interface abstraction section below).
- `Flush` returns clones of all elements in insertion order (oldest first); `GetTop`/`Peek`
  (stack) and `GetAfter`/`Items` (list) return stored elements WITHOUT cloning (caller must
  not mutate them). `Merge`/`MergeWithClb` read the source under the source's own `RLock` —
  self-merge deadlocks (non-reentrant mutex).

## Design conventions

### Flat storage pattern (val)
Each `val.Unifield` uses ONE struct with separate value fields:
```go
type Unifield struct {
    err   error       // error value (interface)
    tm    time.Time   // time value
    str   string      // string value
    i64   int64       // signed int storage
    u64   uint64      // unsigned int storage
    f64   float64     // float storage
    type_ valueType   // discriminator tag
}
```
Only one data field is active at a time; `type_` indicates which one. This zeroes out unused fields implicitly — no wasted heap per unused type.

### Pointer storage pattern (ptr)
Each `ptr.UnifieldPtr` stores pointers to typed values:
```go
type UnifieldPtr struct { //nolint:govet // alignment constrained by string+error+5*pointer types
    errP  error      // error value stored directly (not as pointer)
    i64P  *int64     // pointer to signed int value (nil if not set)
    u64P  *uint64    // pointer to unsigned int value (nil if not set)
    f64P  *float64   // pointer to float value (nil if not set)
    tmP   *time.Time // pointer to time.Time value (nil if not set)
    strP  *string    // pointer to string value (nil if not set)
    type_ valueType  // discriminator tag
}
```
Field layout totals ~80 bytes. Due to alignment constraints with string header (16B) and error interface (16B), rearranging fields would break intentional grouping.

### Generic storage pattern (gen)
The `gen.Field` type holds the value as `any` and relies on generic functions for all typed access — no discriminator tag:
```go
type Value interface {
    string | int | int8 | int16 | int32 | int64 |
        uint | uint8 | uint16 | uint32 | uint64 |
        float32 | float64 | time.Time
}

type Field struct {
    val any // the stored value, always one of the canonical Value types (or error via Err)
}
```
- `gen.New[T Value](val T) Field` is the generic factory; typed factories (`gen.String`, `gen.Int`, …) delegate to it.
- `gen.MarshalTo[To Value](fld Field, dst *To) error` dispatches to the conversion group of `To` (string / signed / unsigned / float / time.Time); typed `MarshalTo*` methods delegate to it.
- Exact canonical types only: the constraint uses exact types (no `~` terms), so derived types are rejected at compile time and readers can rely on canonical storage.
- `error` support: `gen.Err(val error)` + `Field.MarshalToError` — kept outside the constraint by design. `gen.Err(nil)` produces an empty Field.
- `sync.Pool` reuse of factory scratch structs: `gen.New[T]`/`gen.Err` obtain the scratch `Field` from a package-level pool, fill it and return it before the call completes; the interface boxing of the stored value is unchanged (0–1 alloc per factory by design). Pool instances never leave the package.
- `gen.Field.Clone() any` satisfies the root `Unifielder` contract (returns the same dynamic type); callers needing the concrete type assert `f.Clone().(gen.Field)`.

### Interface abstraction (`Unifielder`)
The shared `Unifielder` interface (root package, `unifielder.go`) enables polymorphic
collection storage:
```go
type Unifielder interface {
    Clone() any

    MarshalToStr(dst *string) error
    MarshalToInt(dst *int) error
    MarshalToInt8(dst *int8) error
    MarshalToInt16(dst *int16) error
    MarshalToInt32(dst *int32) error
    MarshalToInt64(dst *int64) error
    MarshalToUint(dst *uint) error
    MarshalToUint8(dst *uint8) error
    MarshalToUint16(dst *uint16) error
    MarshalToUint32(dst *uint32) error
    MarshalToUint64(dst *uint64) error
    MarshalToFloat32(dst *float32) error
    MarshalToFloat64(dst *float64) error
    MarshalToError(dst *error) error
    MarshalToTime(dst *time.Time) error
}
```
All three implementations satisfy this interface directly: `val.Unifield`,
`ptr.UnifieldPtr` and `gen.Field`.

**Why `Clone() any` and not `Clone() Unifielder`:** in Go a method returning the interface
type cannot be implemented without importing the interface's package. Declaring
`Clone() Unifielder` would force `val`/`ptr`/`gen` to import the root package, destroying
their independence (see the dependency rule above). The signature is therefore `Clone() any`
with a fixed contract: *Clone returns a new value of the same dynamic type that satisfies
Unifielder*. The root collections rely on the contract through `cloneUnifielder`; consumers
assert back to the concrete type (`f.Clone().(val.Unifield)`). Compile-time satisfaction is
asserted in the root test package only (`unifielder_consistency_test.go`), where importing
the children is allowed.

### Persistent callbacks (`callbackRegistry`)
Both collections support long-lived validation callbacks registered after construction
(`RegisterCallback` for one, `RegisterCallbacks` for several):
- Invoked for EVERY added value — stack pushes (single and batch) and list adds,
  including values merged from another list — BEFORE clone/append.
- Invocation order per value: registered callbacks in registration order, then the
  per-push callback of a `*WithClb` call (if any).
- A callback error aborts the operation; bulk paths stay all-or-nothing.
- Thread safety: registration takes the registry's own `Lock`; invocation snapshots the
  slice under `RLock` per value and runs callbacks WITHOUT holding the registry lock, so
  a callback may register further callbacks. Callbacks DO run while the collection write
  lock is held — they must not call back into the same collection (same restriction as
  per-push callbacks).
- No removal API: registered callbacks live as long as the collection instance.

### UnifielderList design conventions

[`UnifielderList`](./pkg/unifields/list.go) is the ordered-list collection with
list-manipulation capabilities. It wraps `[]Unifielder` and provides structured list
operations:

**Methods:**
- `Merge(source *UnifielderList)` — appends each item from the source via `Clone()`. Uses **pointer-receiver** with defensive copy to prevent aliasing through shared backing array.
- `GetAfter(index uint) []Unifielder` — returns copy of items from index N (inclusive); graceful no-op when `index >= len`.
- `RemoveAfter(index uint)` — keeps element at index N, drops N+1..end; graceful no-op when `index >= len`.
- `RemoveBefore(index uint)` — keeps element at index N, drops 0..N-1; graceful no-op when `index <= 0` or `index >= len`.
- `Clear()` — resets items slice to empty (zero-capacity).

**Graceful bounds handling:** All index-based methods check bounds and return gracefully rather than panicking on out-of-range indices (`index >= len(items)`).

### Naming conventions
- **Factory functions**: bare type names → `String`, `Int`, `Float64`, `Err`, `Time`
- **Read methods**: `MarshalTo<Type>` prefix → `MarshalToStr`, `MarshalToInt`, `MarshalToFloat64`
- **Collection mutation**: `Push` (stack) / `Add` (list) take pre-built fields from any factory; collections do NOT provide typed adders/pushers
- **Errors**: package-level vars → `ErrDstNil`, `ErrTypeMismatch`, `ErrEmptyUnifield`

### Error handling
- Nil destination pointer → `return ErrDstNil` (first check)
- No value stored / all pointers nil (ptr) / wrong tag (val) → returns descriptive `%w` wrapped error
- Type mismatch → `return fmt.Errorf("%w: got %s, want <target>", ErrTypeMismatch, typeName(u.type_))`
- Use `%w` wrapping, never `errors.New()` inline

### Immutability guarantees
- `Clone()` returns a copy — all fields copied by Go pass-by-value semantics (val); pointers themselves are copied (ptr)
- Collection `Add()` auto-clones input before appending (via `cloneUnifielder`)
- External mutation of returned Unifield does NOT affect collection contents
- `AddAll(s []Unifielder)` pre-allocates cloned slice to avoid reallocation
- `Merge()` clones each source item individually, matching `Add()` invariant

### Float cross-type compatibility
Both `MarshalToFloat32` and `MarshalToFloat64` accept **either** `valueFloat32` OR `valueFloat64` since they share the same `f64` backing field. Narrowing/widening is implicit.

### Pointer-based variant (`unifields/ptr` sub-package)

`UnifieldPtr` stores pointers to typed values instead of flat fields. Only one pointer is non-nil at a time; all others remain nil. This trades per-call heap allocation (one alloc per factory call) for zero cost on unused slots in collections.

#### Factory function template (ptr)

```go
func TypeName(val Type) UnifieldPtr {
    u := acquireScratch() // package-level sync.Pool scratch struct
    u.resetToZero()

    v := val             // or v := Type(val) if conversion needed
    u.<field>P = &v
    u.type_ = value<Type>

    result := *u         // copy out by value
    unifieldPtrPool.Put(u)

    return result
}
```
The scratch struct comes from a package-level `sync.Pool` and is returned to the pool before
the call completes (copy-out first — returning the scratch earlier would race with the copy).
Pool instances never leave the package. The heap copy of `val` is still allocated once per
factory call — it is the immutable boxed value owned by the returned copy and must never be
pooled. For `Err(val error)`, passing nil produces an empty UnifieldPtr.

#### MarshalTo method template (ptr)

```go
func (u UnifieldPtr) MarshalTo<DstType>(dst *DstType) error {
    if dst == nil {                      // blank line required after if-block (nlreturn rule)
        return ErrDstNil
    }
    if u.<field>P == nil {               // blank line required after if-block (nlreturn rule)
        return ErrEmptyUnifield
    }
    if !is<Predicate>(u.type_) {         // or exact match: if u.type_ != value<Type>
        return fmt.Errorf("%w: got %s, want <type>", ErrTypeMismatch, typeName(u.type_))
    }
    *dst = <conversion>(*u.<field>P)

    return nil                           // blank line before return (nlreturn rule)
}
```

#### Test patterns (ptr)

In addition to positive, type-mismatch, nil-dst, and zero-value tests, ptr tests must cover empty UnifieldPtr access errors (calling any MarshalTo on `{}` should return `ErrEmptyUnifield`). Clone separation tests verify that cloned structs have independent `type_` field. Note that `Clone()` returns `any` — type assertions in tests must handle the any-to-concrete cast.

## Build & test commands

```bash
make lint                    # golangci-lint run with project rules
make test                    # go test -race ./...
go vet ./...                 # static analysis
go build ./...               # verify compilation
go test -bench=. -benchmem ./pkg/unifields/... # benchmarks
```

## Code style rules

### File headers
Every `.go` file must include the MIT NON-AI license block from `copyright.txt.tpl`. License text must match verbatim.

### Factory function template (val)
```go
func TypeName(val <Type>) Unifield {
    return Unifield{ <field>: val, type_: value<Type>}
}
```
Return plain struct literal. No nil checks — invalid inputs produce zero-value Unifield (documented behavior).

### Clone method template (all implementations)
```go
func (u Unifield) Clone() any {
    return u
}
```
`Clone()` returns `any` — NOT the `Unifielder` interface. The contract (documented on the
interface) requires the returned value to have the same dynamic type as the receiver and to
satisfy `unifields.Unifielder`; the `any` signature is what keeps the implementation
packages free of root-package imports. Do NOT add compile-time `var _ unifields.Unifielder = ...`
assertions inside `val`/`ptr`/`gen` — they would require the forbidden import. Such
assertions live in the root test package instead.

### MarshalTo method template (val)
```go
func (u Unifield) MarshalTo<Type>(dst *<Type>) error {
    if dst == nil {
        return ErrDstNil          // blank line required after if-block (nlreturn rule)
    }
    if !matches<u.Type>() {
        return fmt.Errorf("%w: got %s, want <type>", ErrTypeMismatch, typeName(u.type_))
    }
    *dst = u.<field>

    return nil                   // blank line before return (nlreturn rule)
}
```

### Test patterns
Group tests by target file:
- `val/unified_field_test.go`: factory + Clone + MarshalTo + error cases (same coverage as ptr)
- `ptr/unified_field_ptr_test.go`: factory + Clone + MarshalTo + empty access + error cases
- `unifielder_consistency_test.go` (root): cross-implementation consistency of the typed
  read contract, Clone contract assertions, and compile-time `var _ Unifielder = ...`
  satisfaction checks for all three implementations

Each supported type needs: positive test, type-mismatch negative, nil-dst negative, zero-value test.

For Clone assertions after `Clone()`, note that the method returns `any` — tests should use
either a type assertion (`c.(Unifield)`) or check results via `MarshalTo*` methods rather
than direct field access across package boundaries.

### Linter exclusions (version 2 config)
See `.golangci.yml` for full rules. Key exclusions:
- `_test\.go` → cyclop, exhaustruct_v5, err113, funlen, gocognit, gocritic, goconst, nlreturn, paralleltest, govet, wsl_v5, forcetypeassert, varnamelen
- `unified_field\.go` → cyclop, exhaustruct_v5, gosec, forcetypeassert
- `unified_field_ptr\.go` → cyclop, exhaustruct_v5, gosec
- `doc\.go` → goheader, gci
- Source lines starting with `* ` → lll (long lines in comments)

## Task tracking

Use `.agents/tasks/NNN_task_name.md` for task descriptions and `.agents/plans/NNN_plan_name.md` for execution plans. Each plan step maps to one git commit. Numbering must be sequential and match between tasks and plans. Update the plan's status table after completing each commit.
