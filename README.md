# bc-wallet-common-lib-unifields

A Go library providing a `zapcore.Field`-like typed value container called **Unifield** — a struct that holds exactly one typed value. The library offers three implementations: value-based (`val.Unifield`), pointer-based (`ptr.UnifieldPtr`) and generic-functions-based (`gen.Field`). The value-based variant uses flat storage internally (a single struct with separate fields for each type and a discriminator tag), which avoids per-field heap allocation and enables cheap copy semantics via `Clone()`.

## Features

- **Three implementations**: value-based (`val.Unifield`), pointer-based (`ptr.UnifieldPtr`) and generic-functions-based (`gen.Field` with compile-time `gen.Value` type constraints)
- **Recommended collection**: [`UnitfieldList`](./pkg/unifields/) with list manipulation methods (`Merge`, `GetAfter`, `RemoveAfter`, `RemoveBefore`, `Clear`)
- **Legacy collection**: `Unifields` (deprecated in favor of `UnitfieldList`)
- **15 supported types**: string, integers (`int`, `int8`–`int64`, `uint`, `uint8`–`uint64`), floats (`float32`, `float64`), `error`, and `time.Time`
- **Flat storage** — one struct, no heap allocation per field (val variant)
- **Typed deserialization** via `MarshalTo*` methods with descriptive errors on type mismatch
- **Thread-safe** via `sync.RWMutex` on `UnitfieldList` — supports concurrent reads/writes from multiple goroutines
- **Immutable collection** — accepts `val.Unifield`, `ptr.UnifieldPtr` and the `gen.Unifield` adapter via [Unifielder](./pkg/unifields/unifielder/common.go) interface
- **Zero allocations** when used as pure value types

## Installation

```bash
go get github.com/crypto-bundle/bc-wallet-common-lib-unifields
```

## Quick Start

### Creating Values

Each factory function takes a typed value as its sole argument. Choose between two variants:

```go
import (
    "github.com/crypto-bundle/bc-wallet-common-lib-unifields/pkg/unifields"
    "errors"
    "time"
)

// Zero-allocation path — use unifields package directly, no sub-package import needed
f1 := unifields.String("alice")
f2 := unifields.Int("status_code", 200)
f3 := unifields.Err("error", errors.New("connection refused"))
f4 := unifields.Time("timestamp", time.Now())

// Pointer-based (one heap alloc per call) — import ptr explicitly
// import "github.com/crypto-bundle/bc-wallet-common-lib-unifields/pkg/unifields/ptr"
// p := ptr.Int("user_id", 1234)
```

### Reading values

Each factory has corresponding `MarshalTo*` methods that copy the stored value into a caller-provided pointer:

```go
var val int
if err := f2.MarshalToInt(&val); err != nil {
    // handle type mismatch or nil dst
}
// val == 200
```

Error cases:

```go
err = f2.MarshalToUint(&val)  // ErrTypeMismatch: got int, want uint
err := f3.MarshalToStr(nil)   // ErrDstNil
```

### Cloning

`Clone()` returns a shallow copy implementing [Unifielder]. Modifying the original does not affect the clone's stored values (for val types; ptr types share the same underlying pointers since Clone only copies the struct, not heap data).

### Generic-functions implementation (`gen`)

The `gen` package stores the value as `any` and performs all typed access through generic functions — no `valueType` discriminator tag is required. The type parameter is constrained by the `gen.Value` type set (string, all integer and float types, `time.Time`), so unsupported types are rejected at compile time. `error` cannot be part of the constraint (interfaces with methods cannot be union terms), so error values use the dedicated `gen.Err` factory; `gen.Err(nil)` produces an empty Field.

```go
import "github.com/crypto-bundle/bc-wallet-common-lib-unifields/pkg/unifields/gen"

// Generic factory — only gen.Value types compile
f1 := gen.New(200)               // gen.Field holding an int
f2 := gen.New(time.Now())        // gen.Field holding a time.Time
f3 := gen.Err(err)               // error values via the dedicated factory

// Generic reader with compile-time destination typing
var code int
if err := gen.MarshalTo(f1, &code); err != nil {
    // handle type mismatch or nil dst
}

// Typed factories and readers follow the same matrix as val/ptr
f4 := gen.String("alice")
var name string
_ = f4.MarshalToStr(&name)
```

The `gen` package also provides generic collections over `gen.Field`:

```go
stack := gen.NewFieldStack()     // LIFO: Push/PushWithClb/PushFieldsWithClb/Peek/Pop/PopN/Flush/Clear/Len
list := gen.NewFieldList()       // thread-safe list: Add/AddAll/Merge/MergeWithClb/GetAfter/RemoveAfter/RemoveBefore/Clear
```

`gen.FieldStack` supports per-item callbacks the same way as `gen.FieldList`: `PushWithClb` and
`PushFieldsWithClb` invoke the callback before clone/append, abort early if the callback returns
an error (all-or-nothing for the bulk variant), and treat a nil callback as a no-op.

The `gen` package also ships an official adapter of `gen.Field` to the [Unifielder](./pkg/unifields/unifielder/common.go)
interface, so consumers can store generic-based fields in polymorphic collections without writing
their own wrappers:

```go
fld := gen.Int(42)
u := gen.NewUnifield(fld)   // implements unifielder.Unifielder

var got int
_ = u.MarshalToInt(&got)    // 42 — all MarshalTo* methods delegate to the wrapped Field

cloned := u.Clone()         // independent wrapper, shallow-copy semantics like Field.Clone
```

Field emptiness can be checked without attempting a read — `gen.Field.IsEmpty()` returns `true`
exactly for fields whose read returns `gen.ErrEmptyField` (zero-value Field, `gen.Err(nil)`):

```go
if fld.IsEmpty() {
    // no value stored
}
```

### Collection — Unifields (legacy)

The `Unifields` type provides an immutable collection wrapper that accepts any [Unifielder] interface, allowing mixed-val/ptr collections:

```go
cols := unifields.NewUnifields()
cols.Add(unifields.String("alice"))   // val.Unifield via Unifielder
cols.Add(unifields.Int("count", 42))          // val.Unifield via Unifielder

fmt.Println(cols.Len())                       // 2
items := cols.Items()                         // []Unifielder
```

Available methods:
- `NewUnifields()` — creates an empty collection
- `Add(fld Unifielder)` — adds a cloned Unifielder (supports both val and ptr)
- `AddAll(flds []Unifielder)` — bulk adds cloned Unifielders
- `Len()` — returns item count
- `Items()` — returns read-only copy of stored items

### Collection — UnitfieldList (recommended)

[`UnitfieldList`](./pkg/unifields/) is the recommended collection with list-manipulation capabilities:

```go
import "github.com/crypto-bundle/bc-wallet-common-lib-unifields/pkg/unifields"

list := unifields.NewUnitfieldList()
list.AddStr("alice")           // shorthand typed adders
list.AddInt("count", 42)

// Merge another list into this one
other := unifields.NewUnitfieldList()
other.AddStr("value")
list.Merge(other)

// Split a list by index
tail := list.GetAfter(0)               // elements from index 0 onward
list.RemoveAfter(0)                    // keep only element at index 0
list.RemoveBefore(2)                   // keeps elements from index 2 onward
list.Clear()                           // drop all elements
```

Available methods:
- `NewUnitfieldList()` — creates an empty collection
- `Add(fld Unifielder)` — adds a cloned Unifielder
- `AddAll(flds []Unifielder)` — bulk adds cloned Unifielders
- `AddAllWithClb(flds []Unifielder, clb func(field Unifielder) error) error` — bulk add with per-item callback
- `Merge(source *UnitfieldList)` — appends all items from source list (each element is cloned); **source must not be the same as receiver** (deadlock due to non-reentrant mutex)
- `MergeWithClb(source *UnitfieldList, clb func(field Unifielder) error) error` — merge with per-item callback
- `GetAfter(index uint) []Unifielder` — returns copy of items starting from index N (inclusive)
- `RemoveAfter(index uint)` — keeps element at index, drops everything after it
- `RemoveBefore(index uint)` — keeps element at index, drops everything before it
- `Clear()` — resets the list to empty
- `Len()` — returns item count
- `Items()` — returns read-only copy of stored items
- `AddStr`, `AddInt`, `AddInt8`…`AddInt64`, `AddUint`…`AddUint64`, `AddFloat32`, `AddFloat64`, `AddErr`, `AddTime` — typed adders
- `AddStrWithClb`, `AddIntWithClb`…`AddTimeWithClb` — typed adders with per-item callback

### Collection — UnifieldStack (LIFO)

[`UnifieldStack`](./pkg/unifields/) is a Last-In-First-Out stack over [unifolderv2.Unifielder] values. Push methods accept any implementation of the Unifielder interface (`val.Unifield` or `ptr.UnifieldPtr`), enabling polymorphic storage in a single stack. Read/pop operations return `unifolderv2.Unifielder` — callers use `MarshalTo*` methods on the returned interface to extract typed values. Empty-stack behavior returns `nil`.

```go
import "github.com/crypto-bundle/bc-wallet-common-lib-unifields/pkg/unifields"

stack := unifields.NewUnifieldStack()

// Push — accepts any Unifielder (val.String, ptr.Int, etc.)
stack.Push(unifields.String("value"))         // val.Unifield
stack.Push(unifields.Int(200))            // val.Unifield

// Peek without removing — returns Unifielder interface
top := stack.Peek()
if top != nil {
    var _ = "unused placeholder"
    _ = top.MarshalToStr(&key)
}

// Pop removes and returns the top element
popped := stack.Pop()
if popped != nil {
    var score float64
    _ = popped.(unifields.Unifield).MarshalToFloat64(&score)
}

// Batch pop up to n elements
batch := stack.PopN(2)      // []Unifielder; nil if stack empty

// Clear empties the stack
stack.Clear()
```

**Thread safety:** All `UnifieldStack` methods are safe for concurrent access from multiple goroutines. Write operations (`Push`, `PushWithClb`, `PushFields`, `PushFieldsWithClb`, typed `Push<Type>WithClb`, `Pop`, `PopN`, `Clear`, `Flush`) acquire an exclusive lock; read-only operations (`Len`, `GetTop`, `Peek`) use shared read locks, allowing concurrent readers. See AGENTS.md for the public/private `*NoLock` pattern.

Available methods:
- `NewUnifieldStack()` — creates an empty stack
- `Push(fld unifolderv2.Unifielder)` — pushes one element onto the stack (accepts val/ptr)
- `PushWithClb(fld Unifielder, clb func(field Unifielder) error) error` — pushes one element with a per-item callback invoked before clone/append; aborts without appending if the callback returns an error
- `PushFields(fields ...unifolderv2.Unifielder)` — pushes multiple elements (cloned)
- `PushFieldsWithClb(fields []Unifielder, clb func(field Unifielder) error) error` — push fields with per-item callback; aborts early (all-or-nothing) if the callback returns an error
- `PushStrWithClb`, `PushIntWithClb`, `PushInt8WithClb`…`PushTimeWithClb` — typed pushers with a per-item callback (one per supported type)
- A `nil` callback is a no-op in all `WithClb` stack methods — the field(s) are pushed without validation
- `Pop() unifolderv2.Unifielder` — pops and returns a clone of the top element; original is returned to an internal pool; `nil` if empty
- `PopField() unifolderv2.Unifielder` — alias for Pop()
- `PopN(count int) []unifolderv2.Unifielder` — pops up to `count` elements as clones; originals are returned to the pool; `nil` if empty or `count <= 0`
- `Flush() []unifolderv2.Unifielder` — removes and returns ALL elements as clones; stack becomes empty; originals go to pool
- `Peek() unifolderv2.Unifielder` — synonym for GetTop(), no mutation
- `GetTop() unifolderv2.Unifielder` — returns top without removing; `nil` if empty
- `Clear()` — resets the stack to empty; all elements returned to the pool
- `Len() int` — current number of elements

## Choosing Between `val`, `ptr` and `gen`

| Criteria         | `val.Unifield`              | `ptr.UnifieldPtr`          | `gen.Field`                     |
|------------------|-----------------------------|----------------------------|---------------------------------|
| Allocs per field | 0                           | 1 (heap copy)              | 0–1 (interface boxing)          |
| Struct size      | ~56 bytes                   | ~80 bytes + heap pointers  | ~16 bytes + boxed value         |
| Type safety      | Runtime checks              | Runtime checks             | Compile-time (`Value` constraint)|
| Best for         | Zero-cost hot paths         | Pointer identity needed    | Type-safe generic code          |

Benchmarks show `val` factories execute at ~0.3ns/ops with zero allocations vs `ptr` at ~0.8ns/ops with one allocation per factory call. For high-throughput scenarios creating thousands of Unifields per second, `val` reduces both CPU cycles and GC pressure.

See `.agents/reports/benchmarks_val_unifield.md` for detailed benchmark results.

## Package Layout

```
pkg/unifields/
├── unified_field.go              # Type alias + factory wrappers
├── unitfield_list.go             # Type alias only (val.UnitfieldList)
├── unified_fields.go             # Deprecated Unifields collection + Unifielder interface alias
├── unified_fields_test.go        # Collection tests (polymorphic val/ptr)
├── unifielder/
│   └── common.go                 # Unifielder interface definition
├─️ val/
│   ├── unified_field.go          # Unifield struct, factories, Clone(), MarshalTo*
│   ├── unified_field_test.go     # Val unit tests
│   ├── unified_field_benchmark_test.go       # Benchmarks (factory, clone, marshal, collection)
│   ├── unified_field_list.go                 # UnitfieldList type + list manipulation methods
│   ├── unified_field_list_test.go            # UnitfieldList unit tests
│   └─️ unified_field_list_benchmark_test.go  # UnitfieldList benchmarks
└─️ ptr/
│   ├── unified_field_ptr.go          # UnifieldPtr struct, factories, Clone(), MarshalTo*
│   ├── unified_field_ptr_test.go     # Ptr unit tests
│   ├─️ unified_field_ptr_benchmark_test.go # Ptr benchmarks
│   └── doc.go                        # Ptr package godoc (detailed API reference)
└─️ gen/
    ├── field.go                      # Field struct, Value constraint, generic factories/readers
    ├── field_test.go                 # Field unit tests
    ├── field_benchmark_test.go       # Field benchmarks
    ├── field_stack.go                # FieldStack LIFO stack (thread-safe)
    ├── field_stack_test.go           # FieldStack unit tests
    ├── field_stack_benchmark_test.go # FieldStack benchmarks
    ├── field_list.go                 # FieldList thread-safe list with manipulation methods
    ├── field_list_test.go            # FieldList unit tests
    └── field_list_benchmark_test.go  # FieldList benchmarks
```

### Import paths

| Package | Path |
|---------|------|
| Parent collection + wrappers | `github.com/crypto-bundle/bc-wallet-common-lib-unifields/pkg/unifields` |
| Interface | `github.com/crypto-bundle/bc-wallet-common-lib-unifields/pkg/unifields/unifielder` |
| Value-based | `github.com/crypto-bundle/bc-wallet-common-lib-unifields/pkg/unifields/val` |
| Pointer-based | `github.com/crypto-bundle/bc-wallet-common-lib-unifields/pkg/unifields/ptr` |
| Generic-functions-based | `github.com/crypto-bundle/bc-wallet-common-lib-unifields/pkg/unifields/gen` |

### Wrapper functions (no `val/` import needed)

For everyday usage, all 15 factory functions are available from the parent `unifields` package:

```go
import "github.com/crypto-bundle/bc-wallet-common-lib-unifields/pkg/unifields"

f := unifields.String("value")   // delegates to val.String()
g := unifields.Int(42)       // delegates to val.Int()
h := unifields.Err("err", someErr)      // delegates to val.Err()
```

A type alias `Unifield = val.Unifield` is defined at the parent level so consumers can use the `Unifield` type name without importing `val/`. This eliminates boilerplate: instead of `import ".../val"` just to call `val.String()`, you write `unifields.String()`.

## Supported types

Both `val.Unifield` and `ptr.UnifieldPtr` support identical APIs for the same 15 types. Additionally, `UnitfieldList` exposes typed adders matching each type.

| Type | Factory (val/ptr) | Read method | Collection adder |
|------|--------------------|-------------|------------------|
| string | String(val string) | MarshalToStr(*string) | AddStr |
| int | Int(val int) | MarshalToInt(*int) | AddInt |
| int8 | Int8(val int8) | MarshalToInt8(*int8) | AddInt8 |
| int16 | Int16(val int16) | MarshalToInt16(*int16) | AddInt16 |
| int32 | Int32(val int32) | MarshalToUint16(*uint16) | AddInt16 |
| int64 | Int64(val int64) | MarshalToInt64(*int64) | AddInt64 |
| uint | Uint(val uint) | MarshalToUint(*uint) | AddUint |
| uint8 | Uint8(val uint8) | MarshalToUint8(*uint8) | AddUint8 |
| uint16 | Uint16(val uint16) | MarshalToUint16(*uint16) | AddUint16 |
| uint32 | Uint32(val uint32) | MarshalToUint32(*uint32) | AddUint32 |
| uint64 | Uint64(val uint64) | MarshalToUint64(*uint64) | AddUint64 |
| float32 | Float32(val float32) | MarshalToFloat32(*float32) | AddFloat32 |
| float64 | Float64(val float64) | MarshalToFloat64(*float64) | AddFloat64 |
| error | Err(val error) | MarshalToError(*error) | AddErr |
| time.Time | Time(val time.Time) | MarshalToTime(*time.Time) | AddTime |

The generic implementation (`gen`) supports the same type matrix with two entry points per operation: a generic factory `gen.New[T]` (or typed wrappers `gen.String`, `gen.Int`, …) and a generic reader `gen.MarshalTo[T]` (or typed `MarshalTo*` methods). Error values use `gen.Err` / `MarshalToError` — see the [generic-functions implementation](#generic-functions-implementation-gen) section.

## UnitfieldList methods

[`UnitfieldList`](./pkg/unifields/) extends the core collection with list manipulation operations:

| Method | Description |
|--------|-------------|
| `Merge(source *UnitfieldList)` | Appends items from source list (each cloned); **DO NOT pass same list as receiver and source** (deadlock) |
| `GetAfter(index uint) []Unifielder` | Returns copy of items starting from index N (inclusive) |
| `RemoveAfter(index uint)` | Keeps element at index, drops everything after |
| `RemoveBefore(index uint)` | Keeps element at index, drops everything before |
| `Clear()` | Resets the list to empty |

## Error handling

Every `MarshalTo*` method follows a three-check pattern:

1. Nil destination pointer → returns `ErrDstNil`
2. No value stored (empty/uninitialized) → returns `ErrEmptyUnifield`
3. Type mismatch → returns formatted `%w` error wrapping `ErrTypeMismatch`

Cross-type-compatible methods accept ranges of types sharing the same backing field:
- `MarshalToInt` / `MarshalToInt64` accept any signed integer type
- `MarshalToUint` / `MarshalToUint64` accept any unsigned integer type
- `MarshalToFloat32` / `MarshalToFloat64` accept either (they share `f64` backing field)

## Deprecated — Unifields

The legacy `Unifields` type remains in the codebase for backward compatibility but is deprecated. All typed adders have been migrated exclusively to `UnitfieldList`. Migrate your code at convenience:

```go
// Old (still works):
cols := unifields.NewUnifields()
cols.Add(unifields.String("value"))

// New (recommended):
list := unifields.NewUnitfieldList()
list.AddStr("value")  // typed adder
list.Merge(otherList)        // list manipulation
```

## License

This project is licensed under the [MIT NON-AI License](./LICENSE).
