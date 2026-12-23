# bc-wallet-common-lib-unifields

A Go library providing a `zapcore.Field`-like typed value container called **Unifield** — a struct that holds exactly one typed value. The library offers three implementations: value-based (`val.Unifield`), pointer-based (`ptr.UnifieldPtr`) and generic-functions-based (`gen.Field`). The value-based variant uses flat storage internally (a single struct with separate fields for each type and a discriminator tag), which avoids per-field heap allocation and enables cheap copy semantics via `Clone()`.

## Features

- **Three implementations**: value-based (`val.Unifield`), pointer-based (`ptr.UnifieldPtr`) and generic-functions-based (`gen.Field` with compile-time `gen.Value` type constraints) — independent "pick-and-choose" packages, none of them imports the root package or any sibling
- **Shared interface**: `unifields.Unifielder` — declared in the root package with the full typed read API; `val.Unifield`, `ptr.UnifieldPtr` and `gen.Field` satisfy it directly
- **Implementation-agnostic collections** — `unifields.UnifielderStack` (LIFO) and `unifields.UnifielderList` (ordered list) are the only collections of the library: they operate purely on the [Unifielder](./pkg/unifields/unifielder.go) interface, accept `val.Unifield`, `ptr.UnifieldPtr` and `gen.Field`, do not depend on the `val`/`ptr`/`gen` packages and perform no pooling
- **15 supported types**: string, integers (`int`, `int8`–`int64`, `uint`, `uint8`–`uint64`), floats (`float32`, `float64`), `error`, and `time.Time`
- **Flat storage** — one struct, no heap allocation per field (val variant)
- **Typed deserialization** via `MarshalTo*` methods with descriptive errors on type mismatch
- **Thread-safe** via `sync.RWMutex` on `UnifielderStack`/`UnifielderList` — supports concurrent reads/writes from multiple goroutines
- **Zero allocations** when used as pure value types

## Installation

```bash
go get github.com/crypto-bundle/bc-wallet-common-lib-unifields
```

## Quick Start

### Creating Values

Pick one of the three implementation packages and use its factory functions — each factory takes a typed value as its sole argument:

```go
import (
    "errors"
    "time"

    "github.com/crypto-bundle/bc-wallet-common-lib-unifields/pkg/unifields/val"
    "github.com/crypto-bundle/bc-wallet-common-lib-unifields/pkg/unifields/ptr"
    "github.com/crypto-bundle/bc-wallet-common-lib-unifields/pkg/unifields/gen"
)

// Value-based (zero alloc)
f1 := val.String("alice")
f2 := val.Int(200)
f3 := val.Err(errors.New("connection refused"))
f4 := val.Time(time.Now())

// Pointer-based (one heap alloc per call)
p1 := ptr.Int(1234)

// Generic-functions-based (compile-time constrained)
g1 := gen.New(200)
g2 := gen.Err(errors.New("connection refused"))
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

`Clone()` returns a shallow copy as `any`. Modifying the original does not affect the clone's stored values (for val types; ptr types share the same underlying pointers since Clone only copies the struct, not heap data). The dynamic type of the result is always the same as the receiver's, and it satisfies the [Unifielder](./pkg/unifields/unifielder.go) interface — assert it back when needed:

```go
cloned := f2.Clone().(val.Unifield)
```

The interface declares `Clone() any` (rather than `Clone() Unifielder`) so that the implementations can live in packages that do not import the root package — in Go a method returning the interface type cannot be implemented without importing the interface's package.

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

`gen.Field` satisfies the [Unifielder](./pkg/unifields/unifielder.go) interface directly (all
`MarshalTo*` readers plus the `Clone() any` contract), so generic-based fields can be stored in
polymorphic collections as-is:

```go
fld := gen.Int(42)          // implements unifields.Unifielder

var got int
_ = fld.MarshalToInt(&got)  // 42

cloned := fld.Clone().(gen.Field) // shallow copy, same semantics as before
```

Field emptiness can be checked without attempting a read — `gen.Field.IsEmpty()` returns `true`
exactly for fields whose read returns `gen.ErrEmptyField` (zero-value Field, `gen.Err(nil)`):

```go
if fld.IsEmpty() {
    // no value stored
}
```

### Collections — UnifielderStack / UnifielderList (implementation-agnostic)

The root package provides thread-safe collections that operate purely on
the `Unifielder` interface. They accept any implementation (`val.Unifield`, `ptr.UnifieldPtr`,
`gen.Field`) without depending on the concrete packages, and perform no pooling — removed
elements become regular GC garbage.

```go
import (
    "github.com/crypto-bundle/bc-wallet-common-lib-unifields/pkg/unifields"
    "github.com/crypto-bundle/bc-wallet-common-lib-unifields/pkg/unifields/val"
)

// Stack (LIFO)
stack := unifields.NewUnifielderStack()
stack.Push(val.String("value"))     // val.Unifield via Unifielder
stack.Push(val.Int(200))            // val.Unifield via Unifielder
stack.RegisterCallback(func(field unifields.Unifielder) error {
    // runs on every push, before clone/append; return an error to abort
    return nil
})

top := stack.Pop()                  // clone of the top element; nil if empty
all := stack.Flush()                // clones of all elements, insertion order

// List
list := unifields.NewUnifielderList()
list.Add(val.String("alice"))
list.RegisterCallbacks(firstClb, secondClb) // long-lived callbacks, registration order
list.AddAll([]unifields.Unifielder{val.Int(42)})
list.Merge(otherList)               // clones each element of the source list
items := list.Items()               // copy of the slice (elements not cloned)
```

Semantics: elements are cloned on save and on Pop/PopN/Flush;
`*WithClb` variants invoke the callback before clone/append — a callback error aborts the
operation, bulk variants (`PushFieldsWithClb`, `AddAllWithClb`, `MergeWithClb`) are
all-or-nothing, and a nil callback is a no-op. The plain methods (`Push`, `PushFields`,
`Add`, `AddAll`, `Merge`) run the registered callbacks and return the first callback error
(nil on success). `GetTop`/`Peek` (stack) and `GetAfter`/`Items`
(list) return stored elements without cloning — do not mutate them. `Flush` returns values in
insertion order (oldest first); empty reads return `nil` (`Items` returns an empty slice).

Persistent callbacks: `RegisterCallback`/`RegisterCallbacks` attach long-lived validation
callbacks to a collection instance. They run on every added value — including merged ones —
before the `*WithClb` callback, in registration order; an error aborts the operation the
same way and is returned by both the plain methods and the `*WithClb` variants. Registration
is thread-safe and works on a snapshot, so callbacks must not call back into their own
collection.

Available methods:
- `NewUnifielderStack()` / `NewUnifielderList()` — create empty collections
- Stack: `Push`, `PushWithClb`, `PushFields`, `PushFieldsWithClb`, `Pop`, `PopField`, `PopN`, `Flush`, `GetTop`, `Peek`, `Clear`, `Len`, `RegisterCallback`, `RegisterCallbacks`
- List: `Add`, `AddWithClb`, `AddAll`, `AddAllWithClb`, `Merge`, `MergeWithClb`, `GetAfter`, `RemoveAfter`, `RemoveBefore`, `Clear`, `Len`, `Items`, `RegisterCallback`, `RegisterCallbacks`

Note: the plain mutators (`Push`, `PushFields`, `Add`, `AddAll`, `Merge`) return the first
registered-callback error and abort the operation on it, exactly like their `*WithClb`
counterparts — check the returned error when callbacks can reject values.

## Choosing Between `val`, `ptr` and `gen`

| Criteria         | `val.Unifield`              | `ptr.UnifieldPtr`          | `gen.Field`                     |
|------------------|-----------------------------|----------------------------|---------------------------------|
| Allocs per field | 0                           | 1 (heap copy)              | 0–1 (interface boxing)          |
| Struct size      | ~56 bytes                   | ~80 bytes + heap pointers  | ~16 bytes + boxed value         |
| Type safety      | Runtime checks              | Runtime checks             | Compile-time (`Value` constraint)|
| Best for         | Zero-cost hot paths         | Pointer identity needed    | Type-safe generic code          |

Benchmarks show `val` factories execute at ~0.3ns/ops with zero allocations vs `ptr` at ~0.8ns/ops with one allocation per factory call. For high-throughput scenarios creating thousands of Unifields per second, `val` reduces both CPU cycles and GC pressure.

See `.agents/reports/benchmarks_val_unifield.md` for detailed benchmark results.

### Choosing a collection

| Need | Choose |
|------|--------|
| Any collection need — polymorphic, thread-safe, no pooling | `unifields.NewUnifielderStack` / `unifields.NewUnifielderList` |

There is a single collection implementation pair in the library. Create fields with the
factories of any implementation (`val.String(...)`, `ptr.Int(...)`, `gen.New[T](...)`, `gen.Err(...)`)
and pass them to `Push`/`Add` — collections do not provide typed pushers/adders. All three
implementations satisfy the `Unifielder` interface directly; no adapter wrappers are involved.

## Package Layout

```
pkg/unifields/
├── doc.go                        # Package-level godoc + AI reference
├── unifielder.go                 # Unifielder interface definition + cloneUnifielder helper
├── stack.go                      # UnifielderStack — LIFO stack (thread-safe)
├── list.go                       # UnifielderList — ordered list (thread-safe)
├── unifielder_consistency_test.go # Cross-implementation consistency tests + compile-time assertions
├── stack_test.go                 # UnifielderStack unit tests (+ concurrent tests)
├── stack_benchmark_test.go       # UnifielderStack benchmarks
├── list_test.go                  # UnifielderList unit tests (+ concurrent tests)
├── list_benchmark_test.go        # UnifielderList benchmarks
├─️ val/
│   ├── unified_field.go          # Unifield struct, factories, Clone(), MarshalTo*
│   ├── unified_field_test.go     # Val unit tests
│   └── unified_field_benchmark_test.go   # Benchmarks (factory, clone, marshal)
└─️ ptr/
│   ├── unified_field_ptr.go          # UnifieldPtr struct, factories, Clone(), MarshalTo*
│   ├── unified_field_ptr_test.go     # Ptr unit tests
│   ├─️ unified_field_ptr_benchmark_test.go # Ptr benchmarks
└─️ gen/
    ├── field.go                      # Field struct, Value constraint, generic factories/readers
    ├── field_test.go                 # Field unit tests
    └── field_benchmark_test.go       # Field benchmarks
```

The `val`, `ptr` and `gen` packages are fully independent leaf packages: none of them imports
the root `unifields` package (or any sibling). The root package defines the interface and the
collections; its tests import the children to verify structural interface satisfaction.

### Import paths

| Package | Path |
|---------|------|
| Interface + collections | `github.com/crypto-bundle/bc-wallet-common-lib-unifields/pkg/unifields` |
| Value-based | `github.com/crypto-bundle/bc-wallet-common-lib-unifields/pkg/unifields/val` |
| Pointer-based | `github.com/crypto-bundle/bc-wallet-common-lib-unifields/pkg/unifields/ptr` |
| Generic-functions-based | `github.com/crypto-bundle/bc-wallet-common-lib-unifields/pkg/unifields/gen` |

## Supported types

`val.Unifield` and `ptr.UnifieldPtr` support identical APIs for the same 15 types. `gen.Field`
covers the same matrix with `gen.New[T]` / `gen.MarshalTo[T]` plus typed wrappers. Collections
have no typed adders/pushers — create fields with a factory and pass them to
[`UnifielderStack.Push`](./pkg/unifields/stack.go) / [`UnifielderList.Add`](./pkg/unifields/list.go).

| Type | Factory (val/ptr) | Read method |
|------|--------------------|-------------|
| string | String(val string) | MarshalToStr(*string) |
| int | Int(val int) | MarshalToInt(*int) |
| int8 | Int8(val int8) | MarshalToInt8(*int8) |
| int16 | Int16(val int16) | MarshalToInt16(*int16) |
| int32 | Int32(val int32) | MarshalToInt32(*int32) |
| int64 | Int64(val int64) | MarshalToInt64(*int64) |
| uint | Uint(val uint) | MarshalToUint(*uint) |
| uint8 | Uint8(val uint8) | MarshalToUint8(*uint8) |
| uint16 | Uint16(val uint16) | MarshalToUint16(*uint16) |
| uint32 | Uint32(val uint32) | MarshalToUint32(*uint32) |
| uint64 | Uint64(val uint64) | MarshalToUint64(*uint64) |
| float32 | Float32(val float32) | MarshalToFloat32(*float32) |
| float64 | Float64(val float64) | MarshalToFloat64(*float64) |
| error | Err(val error) | MarshalToError(*error) |
| time.Time | Time(val time.Time) | MarshalToTime(*time.Time) |

The generic implementation (`gen`) supports the same type matrix with two entry points per operation: a generic factory `gen.New[T]` (or typed wrappers `gen.String`, `gen.Int`, …) and a generic reader `gen.MarshalTo[T]` (or typed `MarshalTo*` methods). Error values use `gen.Err` / `MarshalToError` — see the [generic-functions implementation](#generic-functions-implementation-gen) section.

## Error handling

Every `MarshalTo*` method follows a three-check pattern:

1. Nil destination pointer → returns `ErrDstNil`
2. No value stored (empty/uninitialized) → returns `ErrEmptyUnifield` (val/ptr) or `ErrEmptyField` (gen)
3. Type mismatch → returns formatted `%w` error wrapping `ErrTypeMismatch`

Cross-type-compatible methods accept ranges of types sharing the same backing field:
- `MarshalToInt` / `MarshalToInt64` accept any signed integer type
- `MarshalToUint` / `MarshalToUint64` accept any unsigned integer type
- `MarshalToFloat32` / `MarshalToFloat64` accept either (they share `f64` backing field)

## License

This project is licensed under the [MIT NON-AI License](./LICENSE).
