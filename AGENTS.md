# Development Guidelines — bc-wallet-common-lib-unifields

> **Repository:** `github.com/crypto-bundle/bc-wallet-common-lib-unifields`
> **Maintainer:** [@gudron (Alex V Kotelnikov)](https://github.com/gudron)
> **License:** [MIT NON-AI](./LICENSE)

## Package overview

This repo contains **four** packages under `pkg/unifields/`:

| Package | Variant | Storage pattern | Per-field alloc | Struct size | Interface |
|---------|---------|----------------|-----------------|-------------|-----------|
| `unifields` | Collection + wrappers | Slice of `Unifielder` | N/A | ~16 bytes (slice header) | Holds `Unifielder` items |
| `val` | Value-based | Flat value fields | Zero | ~56 bytes | Implements `Unifielder` |
| `ptr` | Pointer-based | Pointer fields | One alloc per factory | ~80 bytes | Implements `Unifielder` |
| `gen` | Generic-functions-based | Single `any` value, generic access | 0–1 (interface boxing) | ~16 bytes | Implements `Unifielder` via `gen.Unifield` adapter |

**Quick access:** Consumers can use factory functions directly from `pkg/unifields/` without importing sub-packages: `unifields.String(...)`, `unifields.Int(...)`, etc. These wrap `val.` internally for zero-allocation usage. Both `val.Unifield` and `ptr.UnifieldPtr` share the same 15 supported types and identical API conventions. Use `val` for zero-allocation hot paths; use `ptr` when pointer identity or deferred binding is needed.

For collections, prefer [`UnitfieldList`](./pkg/unifields/) — the recommended collection with list-manipulation methods (`Merge`, `MergeWithClb`, `GetAfter`, `RemoveAfter`, `RemoveBefore`, `Clear`). The legacy `Unifolds` type remains for backward compatibility but is deprecated.

### File layout

```text
pkg/unifields/
├── unified_field.go                # Type alias (Unifield = val.Unifield) + 15 factory wrappers
├── unitfield_list.go               # UnitfieldList type, NewUnitfieldList, 17 typed adders
├── unified_fields.go             # Deprecated Unifolds collection + Unifielder interface alias
├── unified_fields_test.go        # Collection tests (polymorphic val/ptr)
├── unifielder/
│   └── common.go                 # Unifielder interface definition
└─️ val/
    ├── unified_field.go          # Unifield struct, factories, Clone(), MarshalTo*
    ├── unified_field_test.go     # Val unit tests
    ├─️ unified_field_benchmark_test.go # Benchmarks (factory, clone, marshal, collection)
    ├── unified_field_list.go     # UnitfieldList type + list manipulation methods
    ├── unified_field_list_test.go         # UnitfieldList unit tests
    └─️ unified_field_list_benchmark_test.go # UnitfieldList benchmarks
    ├── unifield_stack.go         # UnifieldStack LIFO stack with sync.RWMutex thread safety
    ├── unifield_stack_test.go    # UnifieldStack unit tests (+ concurrent tests)
    └── unifield_stack_benchmark_test.go   # UnifieldStack benchmarks
└─️ ptr/
    ├── unified_field_ptr.go      # UnifieldPtr struct, factories, Clone(), MarshalTo*
    ├── unified_field_ptr_test.go # Ptr unit tests
    ├─️ unified_field_ptr_benchmark_test.go # Ptr benchmarks
└─️ gen/
    ├── field.go                  # Field struct, Value constraint, generic factories/readers, IsEmpty
    ├── unifield.go               # Unifield adapter to unifielder.Unifielder (NewUnifield, Clone, Field, MarshalTo*)
    ├── field_test.go             # Field unit tests
    ├── unifield_test.go          # Unifield adapter unit tests (typed reads, clone, empty/nil-dst)
    ├── field_benchmark_test.go   # Field benchmarks
    └── unifield_benchmark_test.go # Unifield adapter benchmarks
    ├── field_stack.go            # FieldStack LIFO stack (sync.RWMutex)
    ├── field_stack_test.go       # FieldStack unit tests
    ├── field_stack_benchmark_test.go   # FieldStack benchmarks
    ├── field_list.go             # FieldList list manipulation methods
    ├── field_list_test.go        # FieldList unit tests
    └── field_list_benchmark_test.go    # FieldList benchmarks
```

### Supported types

| Type | Factory | Read method | Collection adder | Backing field (val) | Backing field (ptr) |
|------|---------|-------------|------------------|--------------------|--------------------|
| string | `String(val string)` | `MarshalToStr(dst *string)` | `AddStr` | `str string` | `strP *string` |
| int | `Int(val int)` | `MarshalToInt(dst *int)` | `AddInt` | `i64 int64` | `i64P *int64` |
| int8 | `Int8(val int8)` | `MarshalToInt8(dst *int8)` | `AddInt8` | `i64 int64` | `i64P *int64` |
| int16 | `Int16(val int16)` | `MarshalToInt16(dst *int16)` | `AddInt16` | `i64 int64` | `i64P *int64` |
| int32 | `Int32(val int32)` | `MarshalToInt32(dst *int32)` | `AddInt32` | `i64 int64` | `i64P *int64` |
| int64 | `Int64(val int64)` | `MarshalToInt64(dst *int64)` | `AddInt64` | `i64 int64` | `i64P *int64` |
| uint | `Uint(val uint)` | `MarshalToUint(dst *uint)` | `AddUint` | `u64 uint64` | `u64P *uint64` |
| uint8 | `Uint8(val uint8)` | `MarshalToUint8(dst *uint8)` | `AddUint8` | `u64 uint64` | `u64P *uint64` |
| uint16 | `Uint16(val uint16)` | `MarshalToUint16(dst *uint16)` | `AddUint16` | `u64 uint64` | `u64P *uint64` |
| uint32 | `Uint32(val uint32)` | `MarshalToUint32(dst *uint32)` | `AddUint32` | `u64 uint64` | `u64P *uint64` |
| uint64 | `Uint64(val uint64)` | `MarshalToUint64(dst *uint64)` | `AddUint64` | `u64 uint64` | `u64P *uint64` |
| float32 | `Float32(val float32)` | `MarshalToFloat32(dst *float32)` | `AddFloat32` | `f64 float64` | `f64P *float64` |
| float64 | `Float64(val float64)` | `MarshalToFloat64(dst *float64)` | `AddFloat64` | `f64 float64` | `f64P *float64` |
| error | `Err(val error)` | `MarshalToError(dst *error)` | `AddErr` | `err error` | `errP error` |
| time.Time | `Time(val time.Time)` | `MarshalToTime(dst *time.Time)` | `AddTime` | `tm time.Time` | `tmP *time.Time` |

The `gen` implementation stores every value in a single `val any` field (no per-type backing fields, no `valueType` tag). Typed access is performed entirely by generic functions: `gen.New[T]` / typed factories store, `gen.MarshalTo[T]` / typed `MarshalTo*` methods read. The `gen.Value` constraint enumerates the 14 value types; `error` values use the dedicated `gen.Err` factory and `MarshalToError` reader (interfaces with methods cannot be union constraint terms).

### Thread safety (`UnifieldStack`)

`UnifieldStack` uses a [`sync.RWMutex`](https://pkg.go.dev/sync#RWMutex) for safe concurrent access from multiple goroutines. Write operations (`Push`, `PushWithClb`, `PushFields`, `PushFieldsWithClb`, typed `Push<Type>WithClb`, `Pop`, `PopN`, `Clear`, `Flush`) acquire exclusive `mu.Lock()`. Read-only operations (`Len`, `GetTop`, `Peek`) acquire shared `mu.RLock()`, allowing concurrent readers.

Each exported method delegates to a private `*NoLock` variant that assumes the caller already holds the appropriate lock. Never call a `*NoLock` method without holding the lock — this prevents deadlocks from recursive lock acquisition.

### UnitfieldList thread safety (`val.UnitfieldList`)

`val.UnitfieldList` uses `sync.RWMutex` for safe concurrent access from multiple goroutines:
- Write operations (Add, AddAll, Merge, Remove*, Clear): `mu.Lock()` / `defer mu.Unlock()`
- Read operations (GetAfter, Len, Items): `mu.RLock()` / `defer mu.RUnlock()`
- Each public method delegates to private `*NoLock` variants (lock assumed held by caller)
- `Merge(source *UnitfieldList)` acquires exclusive lock on caller (`u`) and shared RLock on source (`source`)
- **Critical:** DO NOT call `list.Merge(list)` — self-merge causes deadlock because the same mutex is locked both exclusively (via Lock()) and subsequently for reading (via RLock()). Since Go's sync.RWMutex is not reentrant, RLock() blocks waiting for exclusive release, but exclusive lock holder never releases it.

#### Public/private locking matrix (UnitfieldList)

| Exported method | Lock type | Private counterpart |
|----------------|-----------|---------------------|
| `Add`, `AddAll`, `RemoveAfter`, `RemoveBefore`, `Clear` | `mu.Lock()` / `defer mu.Unlock()` | `addNoLock`, `addAllNoLock`, `removeAfterNoLock`, `removeBeforeNoLock`, `clearNoLock` |
| `GetAfter` | `mu.RLock()` / `defer mu.RUnlock()` | `getAfterNoLock` |
| `Len` | `mu.RLock()` / `defer mu.RUnlock()` | `lenNoLock` |
| `Items` | `mu.RLock()` / `defer mu.RUnlock()` | `itemsNoLock` |
| `Merge(*UnitfieldList)` | `mu.Lock()` on `this`, `mu.RLock()` on `source` | `mergeWithClbNoLock([]Unifielder, clb)` |
| `MergeWithClb(source *UnitfieldList, func(field Unifielder) error) error` | `mu.Lock()` on `this`, `mu.RLock()` on `source` | `mergeWithClbNoLock([]Unifielder, clb)` |
| `AddAllWithClb([]Unifielder, func(field Unifielder) error) error` | `mu.Lock()` / `defer mu.Unlock()` | `addAllWithClbNoLock([]Unifielder, clb)` |
| `Add(Unifielder)` / `AddWithClb(Unifielder, clb)` | `mu.Lock()` / `defer mu.Unlock()` | `addNoLockWithClb(Unifielder, clb)` |
| `AddStr…AddTime` (typed) / `AddStrWithClb…AddTimeWithClb` | `mu.Lock()` / `defer mu.Unlock()` | delegate to `addNoLockWithClb(factory(value), callback)` |

#### Public/private locking matrix (UnifieldStack)

| Exported method | Lock type | Private counterpart |
|----------------|-----------|---------------------|
| `Push`, `PushWithClb`, `PushFields`, `Pop`, `PopN`, `Clear` | `mu.Lock()` / `defer mu.Unlock()` | `pushNoLockWithClb`, `pushFieldsNoLockWithClb`, `popNNolockInt`, `clearNoLock` |
| `PushXxx` / `PushXxxWithClb` (15 types: Int, Int8…Time) | `mu.Lock()` / `defer mu.Unlock()` | `pushNoLockWithClb(factory(value), callback)` |
| `PushFieldsWithClb([]Unifielder, func(field Unifielder) error) error` | `mu.Lock()` / `defer mu.Unlock()` | `pushFieldsNoLockWithClb(fields, clb)` |
| `Len`, `GetTop`, `Peek` | `mu.RLock()` / `defer mu.RUnlock()` | `lenNoLock`, `getTopNoLock` |
| `PopField()` | delegates to `Pop()` | N/A (inherits Pop's lock) |
| `Peek()` | `mu.RLock()` | delegates to `getTopNoLock()` (no separate `peekNoLock`) |
| `Flush()` | `mu.Lock()` / `defer mu.Unlock()` | `flush()` (clone + pool + truncate) |

#### Public/private locking matrix (gen.FieldStack / gen.FieldList)

`gen.FieldStack` and `gen.FieldList` follow the same exported/`*NoLock` pattern: exported methods acquire `mu.Lock()`/`mu.RLock()` and delegate to private no-lock variants (`peekNoLock`, `popNoLock`, `popNNoLock`, `flushNoLock` for the stack; `mergeNoLock`, `mergeWithClbNoLock` for the list). `FieldList.Merge`/`MergeWithClb` acquire `mu.Lock()` on the receiver and `mu.RLock()` on the source — self-merge deadlocks (non-reentrant mutex). `FieldStack.PushWithClb`/`PushFieldsWithClb` (added in v0.0.14) hold `mu.Lock()` and run the callback loop inline: per-item callback before clone/append, early abort on error, all-or-nothing for the bulk variant via an intermediate clone buffer.

**Key principle:** Internal `_NoLock` / `_NoLockWithClb` helpers **DO NOT acquire locks** — the caller holds them. This enables recursive `_NoLock` calls from other internal methods (e.g., `Merge` holds both locks and calls `mergeWithClbNoLock`). Panic is eliminated when calling with `nopeCallback` — the result is silently ignored via `_ = helper(...)`. All stack `WithClb` helpers (`pushNoLockWithClb`, `pushFieldsNoLockWithClb` in val; inline loops in gen) treat a nil callback as a no-op: the field is pushed without validation.

## Design conventions

### Flat storage pattern (val)
Each `val.Unifield` uses ONE struct with separate value fields:
```go
type Unifield struct {
    * removed: key field deleted by Plan-009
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
    * removed: key field deleted by Plan-009
    errP  error      // error value stored directly (not as pointer)
    i64P  *int64     // pointer to signed int value (nil if not set)
    u64P  *uint64    // pointer to unsigned int value (nil if not set)
    f64P  *float64   // pointer to float value (nil if not set)
    tmP   *time.Time // pointer to time.Time value (nil if not set)
    strP  *string    // pointer to string value (nil if not set)
    type_ valueType   // discriminator tag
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
- No `sync.Pool`: gen fields are plain value copies and become regular GC garbage; only `val.Unifield` participates in pooling.
- `Clone()` returns the concrete `Field` (not `Unifielder`): gen collections are homogeneous, so no interface return is needed. Consumers that need the abstract type use the `gen.Unifield` adapter (`gen.NewUnifield`).

### Interface abstraction (`Unifielder`)
The shared [Unifielder](./unifielder/common.go) interface enables polymorphic collection storage:
```go
type Unifielder interface {
    Clone() Unifielder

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
All three implementations satisfy this interface: `val.Unifield` and `ptr.UnifieldPtr` directly, and the generic `gen.Field` through the `gen.Unifield` adapter (`gen.NewUnifield`). The return type `Unifielder` allows heterogeneous collections (`[]Unifielder`) without type parameters. See `.agents/plans/003_unifield_val_refactor_plan.md` for architectural rationale.

### UnitfieldList design conventions

[`UnitfieldList`](./pkg/unifields/val/unified_field_list.go) is the recommended collection type with list-manipulation capabilities. It wraps `[]unifolderv2.Unifielder` and provides structured list operations:

**Methods:**
- `Merge(list UnitfieldList)` — appends each item from `list.items` via `Clone()`. Uses **pointer-receiver** with defensive copy to prevent aliasing through shared backing array. Keys may not be unique across merged result.
- `GetAfter(index uint) []Unifielder` — returns copy of items from index N (inclusive); graceful no-op when `index >= len`.
- `RemoveAfter(index uint)` — keeps element at index N, drops N+1..end; graceful no-op when `index >= len`.
- `RemoveBefore(index uint)` — keeps element at index N, drops 0..N-1; graceful no-op when `index <= 0` or `index >= len`.
- `Clear()` — resets items slice to empty (zero-capacity).

**Graceful bounds handling:** All index-based methods check bounds and return gracefully rather than panicking on out-of-range indices (`index >= len(items)`).

### Naming conventions
- **Factory functions**: bare type names → `String`, `Int`, `Float64`, `Err`, `Time`
- **Read methods**: `MarshalTo<Type>` prefix → `MarshalToStr`, `MarshalToInt`, `MarshalToFloat64`
- **Collection adders**: `Add<Type>` prefix → `AddStr`, `AddInt`, `AddAll`
- **Errors**: package-level vars → `ErrDstNil`, `ErrTypeMismatch`, `ErrEmptyUnifield`

### Error handling
- Nil destination pointer → `return ErrDstNil` (first check)
- No value stored / all pointers nil (ptr) / wrong tag (val) → returns descriptive `%w` wrapped error
- Type mismatch → `return fmt.Errorf("%w: got %s, want <target>", ErrTypeMismatch, typeName(u.type_))`
- Use `%w` wrapping, never `errors.New()` inline

### Immutability guarantees
- `Clone()` returns a copy — all fields copied by Go pass-by-value semantics (val); pointers themselves are copied (ptr)
- Collection `Add()` auto-clones input before appending
- External mutation of returned Unifield does NOT affect collection contents
- `AddAll(s []Unifielder)` pre-allocates cloned slice to avoid reallocation
- `Merge()` clones each source item individually, matching `Add()` invariant

### Float cross-type compatibility
Both `MarshalToFloat32` and `MarshalToFloat64` accept **either** `valueFloat32` OR `valueFloat64` since they share the same `f64` backing field. Narrowing/widening is implicit.

### Wrapper factory functions (parent `unifields` package)

The parent `unifields` package exposes 15 wrapper factory functions that delegate to `val`. Consumers do not need to import `val/` for normal usage:

```go
import "github.com/crypto-bundle/bc-wallet-common-lib-unifields/pkg/unifields"

// All work through the parent package — no val/ import needed
f := unifields.String("value")   // delegates to val.String()
g := unifields.Int("counter", 42)       // delegates to val.Int()
h := unifields.Err("err", someErr)      // delegates to val.Err()
```

A type alias `Unifield = val.Unifield` is defined at the parent level so consumers can use the `Unifield` type name without importing `val/`.

#### Factory wrapper template (parent unifields package)

```go
func TypeName(val <Type>) Unifield { // Unifield is aliased to val.Unifield
    return valpkg.TypeName(val)
}
```
Single-line delegation. Zero runtime overhead — compiler inlines these calls.

### Pointer-based variant (`unifields/ptr` sub-package)

`UnifieldPtr` stores pointers to typed values instead of flat fields. Only one pointer is non-nil at a time; all others remain nil. This trades per-call heap allocation (one alloc per factory call) for zero cost on unused slots in collections.

#### Factory function template (ptr)

```go
func TypeName(val Type) UnifieldPtr {
    v := val             // or v := Type(val) if conversion needed
    return UnifieldPtr{ <field>P: &v, type_: value<Type>}
}
```
Return plain struct literal. Heap copy via local variable ensures immutability. For `Err(val error)`, passing nil produces an empty UnifieldPtr.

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

In addition to positive, type-mismatch, nil-dst, and zero-value tests, ptr tests must cover empty UnifieldPtr access errors (calling any MarshalTo on `{}` should return `ErrEmptyUnifield`). Clone separation tests verify that cloned structs have independent `type_` field. Note that `Clone()` returns `Unifielder` interface — type assertions in tests must handle the interface-to-concrete cast.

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

### Clone method template (both)
```go
func (u Unifield) Clone() unifolderv2.Unifielder { //nolint:ireturn // intentionally returns interface for polymorphic collections
    return u
}
```
`Clone()` returns `Unifielder` interface — this is intentional design for polymorphic collections. The `//nolint:ireturn` comment suppresses the linter warning since returning an interface is the core abstraction mechanism.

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
- `val/unified_field_list_test.go`: all UnitfieldList methods — Add, AddAll, Merge (two-lists, self, empty-source, single-element, zero-value receiver), GetAfter (zero/middle/boundary/out-of-range/extra-out), RemoveAfter (keep-head, last-index, out-of-range, extra-out, single-element), RemoveBefore (keep-tail, index-zero, out-of-range, extra-out, single-element), Clear, Items (read-only), polymorphic mix
- `unified_fields_test.go`: NewUnifields, Add, AddAll, polymorphic val/ptr, AddVal/AddPtr typed tests, ItemsReadOnly, UnitfieldListNew/Typed tests

Each supported type needs: positive test, type-mismatch negative, nil-dst negative, zero-value test.

For Clone assertions after `Clone()`, note that the method returns `Unifielder` interface — tests should use either value assertion `(Unifield)` or check results via `MarshalTo*` methods rather than direct field access across package boundaries. Add `//nolint:forcetypeassert` when asserting concrete types from `Clone()` return values.

### Linter exclusions (version 2 config)
See `.golangci.yml` for full rules. Key exclusions:
- `_test\.go` → cyclop, exhaustruct_v5, err113, funlen, gocognit, gocritic, goconst, nlreturn, paralleltest, govet, wsl_v5
- `unified_field\.go`, `unified_field_ptr\.go` → cyclop, exhaustruct_v5, goheader, gosec, nlreturn, ireturn, wsl_v5
- `unified_fields\.go` → cyclop, exhaustruct_v5, gosec, nlreturn, wsl_v5
- `unified_field_list\.go` → cyclop, exhaustruct_v5, gosec, nlreturn, wsl_v5
- `doc\.go` → goheader, gci
- Source lines starting with `* ` → lll (long lines in comments)

## Task tracking

Use `.agents/tasks/NNN_task_name.md` for task descriptions and `.agents/plans/NNN_plan_name.md` for execution plans. Each plan step maps to one git commit. Numbering must be sequential and match between tasks and plans. Update the plan's status table after completing each commit.
