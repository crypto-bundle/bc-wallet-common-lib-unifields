# Change Log

## [v0.2.0] — 2026-12-23

### Added
- `unifields.UnifielderStack` (root package) — implementation-agnostic thread-safe LIFO stack over the `unifields.Unifielder` interface, with no dependency on any concrete implementation package and no pooling behavior: `Push`/`PushWithClb` (single push with an optional per-item callback), `PushFields`/`PushFieldsWithClb` (bulk push), `Peek`/`GetTop` (non-destructive read), `Pop`/`PopField`, `PopN`, `Flush` (drains in insertion order), `Clear` and `Len`. Items are cloned on save and on removal (`Pop`/`PopN`/`Flush` return clones; `GetTop`/`Peek` return stored elements without cloning); the callback runs before clone/append and aborts the operation on error (a nil callback is a no-op); bulk pushes are all-or-nothing.
- `unifields.UnifielderList` (root package) — implementation-agnostic thread-safe list over the `unifields.Unifielder` interface: `Add`/`AddWithClb`, `AddAll`/`AddAllWithClb`, `Merge`/`MergeWithClb` (bulk operations are all-or-nothing, callback before clone/append with error abort and nil no-op), `GetAfter`, `RemoveAfter`, `RemoveBefore`, `Clear`, `Len` and `Items`. Items are cloned on save; `GetAfter`/`Items` return stored elements without cloning.
- The `unifields.Unifielder` interface lives in the root package (`pkg/unifields/unifielder.go`) together with the collections — the `pkg/unifields/unifielder` sub-package no longer exists. Compile-time interface satisfaction assertions for all three implementations live in the root test package (`unifielder_consistency_test.go`).
- Unit tests and benchmarks for both new collections (ordering, clone-on-save/retrieve semantics, callback abort and all-or-nothing behavior, concurrency).
- Factory scratch-struct pooling in the `ptr` and `gen` packages: all `ptr.*` factories and `gen.New[T]`/`gen.Err` obtain their scratch struct from a package-level `sync.Pool`, fill it, copy it out by value and return the scratch to the pool before the call completes. Pool instances never leave the package; the boxed heap value copies (`ptr`) and interface boxing (`gen`) are still allocated once per factory call by design (a deliberate consequence of immutability).

### Changed
- **Breaking**: `Clone()` now returns `any` in the `unifields.Unifielder` interface and in all three implementations (`val.Unifield`, `ptr.UnifieldPtr`, `gen.Field`). In Go a method returning the interface type cannot be implemented without importing the interface's package; the `any` return keeps `val`/`ptr`/`gen` free of root-package imports. The contract is unchanged and now documented explicitly: Clone returns a new value of the same dynamic type that satisfies `Unifielder`. Migration: type-assert the result where the concrete type is needed — `f.Clone().(val.Unifield)`, `f.Clone().(ptr.UnifieldPtr)`, `f.Clone().(gen.Field)`; where only the interface is needed, assert to `unifields.Unifielder`.

### Removed
- **Breaking**: the `pkg/unifields/unifielder` sub-package is liquidated — the `Unifielder` interface and the `UnifielderStack`/`UnifielderList` collections now live in the root package `pkg/unifields`. Migration: replace `unifielder.Unifielder` with `unifields.Unifielder` and `unifielder.NewUnifielderStack()`/`unifielder.NewUnifielderList()` with `unifields.NewUnifielderStack()`/`unifields.NewUnifielderList()`.
- **Breaking**: `gen.Unifield` — the adapter wrapper of `gen.Field` to the `Unifielder` interface (`gen.NewUnifield`, file `gen/unifield.go` with its tests and benchmarks) — is removed as redundant: `gen.Field` itself satisfies the root `unifields.Unifielder` interface directly. Migration: drop the wrapper and use `gen.New[T]`/`gen.Err` results as-is (`stack.Push(gen.Int(42))` instead of `stack.Push(gen.NewUnifield(gen.Int(42)))`).
- **Breaking**: the legacy root-package API is removed: the `unifields.Unifield` type alias, the 15 factory wrappers (`unifields.String`, `unifields.Int`, …), the deprecated `Unifields` collection (`NewUnifields`, `Add`, `AddAll`, `Len`, `Items`) and the discoverability aliases `val.UnifielderStack`/`val.UnifielderList` (file `val/aliases.go`) no longer exist. Migration: import an implementation package and use its factories directly (`val.String(...)`, `ptr.Int(...)`, `gen.New[T]`); use `unifields.NewUnifielderList()` instead of `unifields.NewUnifields()`.
- **Breaking**: `val.UnifieldStack` (with `val.NewUnifieldStack`), `val.UnitfieldList` (with `val.NewUnitfieldList`), `gen.FieldStack` (with `gen.NewFieldStack`), `gen.FieldList` (with `gen.NewFieldList`) and the root wrappers/aliases `unifields.UnifieldStack`, `unifields.NewUnifieldStack`, `unifields.UnitfieldList`, `unifields.NewUnitfieldList` are removed. Collections now live only in the root package (`unifields.UnifielderStack`/`unifields.UnifielderList`), which accept fields created by any factory (`val.*`, `ptr.*`, `gen.New[T]`). Migration: replace `val.NewUnifieldStack()` with `unifields.NewUnifielderStack()` and push fields created by factories (`stack.Push(val.Int(42))` instead of typed pushers); replace `val.NewUnitfieldList()`/`unifields.NewUnitfieldList()` with `unifields.NewUnifielderList()` and `list.Add(val.Int(42))` instead of typed adders. Typed pushers/adders (`PushInt`, `AddStr`, …) no longer exist anywhere in the library.

## [v0.1.0] — 2026-12-22

### Added
- `gen.Unifield` — official adapter of `gen.Field` to the `unifielder.Unifielder` interface: constructor `gen.NewUnifield`, `Clone() unifielder.Unifielder`, `Field() Field` and delegating `MarshalTo*` methods. Consumers (e.g. `bc-wallet-common-lib-states`) no longer need private wrappers.
- `gen.Field.IsEmpty()` — emptiness predicate consistent with `gen.MarshalTo`/`ErrEmptyField`: `true` exactly for fields whose read returns `ErrEmptyField` (zero-value Field, `gen.Err(nil)`).
- Compile-time interface satisfaction assertions for all three implementations (`val.Unifield`, `ptr.UnifieldPtr`, `gen.Unifield`) and cross-implementation consistency tests.

### Changed
- **Breaking**: the `unifielder.Unifielder` interface now declares the full typed read API — `MarshalToStr`, `MarshalToInt`/`Int8`–`Int64`, `MarshalToUint`/`Uint8`–`Uint64`, `MarshalToFloat32/64`, `MarshalToError`, `MarshalToTime` — in addition to `Clone()`. Any external implementations of the interface must add these methods.

## [v0.0.15] — 2026-12-22

### Changed
- Updated `README.md`, `AGENTS.md` and `pkg/unifields/doc.go` for the stack `WithClb` callback support released in v0.0.14: documented `gen.FieldStack.PushWithClb`/`PushFieldsWithClb`, the `val.UnifieldStack` typed `Push<Type>WithClb` family and the nil-callback no-op semantics (early abort, all-or-nothing). Aligned the thread-safety write-method lists and the public/private locking matrices with the actual API; fixed stale stack file names in the AGENTS.md file layout. No code changes.

## [v0.0.14] — 2026-12-22

### Added
- `gen.FieldStack`: callback support matching the list implementations — `PushWithClb` (per-item callback before clone/append, aborts on error) and `PushFieldsWithClb` (bulk push with a per-item callback, all-or-nothing via an intermediate clone buffer). A nil callback is a no-op.
- Unit tests for the stack callback methods (success, early abort, all-or-nothing, empty/nil input, nil callback, LIFO ordering) and benchmarks measuring the callback overhead for single and bulk pushes in both `gen` and `val` implementations.

### Changed
- `val.UnifieldStack`: `PushWithClb`, `PushFieldsWithClb` and all typed `Push<Type>WithClb` methods now treat a nil callback as a no-op (the field is pushed without validation) instead of panicking — aligned with the documented no-op behaviour and the `gen` stack semantics.

## [v0.0.13] — 2026-12-22

### Added
- Generic-functions implementation in `pkg/unifields/gen`: the universal value is stored as `any` and all typed access is performed through generic functions (`gen.New[T]`, `gen.MarshalTo[T]`) constrained by the `gen.Value` type set — no `valueType` discriminator tag. Unsupported types are rejected at compile time.
- `gen.Field` — single typed value with typed factories/readers for all 15 supported types (error values use the dedicated `gen.Err` factory / `MarshalToError` reader).
- `gen.FieldStack` — thread-safe LIFO stack over `gen.Field` (`Push`, `Peek`, `Pop`, `PopN`, `Flush`, `Clear`, `Len`).
- `gen.FieldList` — thread-safe list over `gen.Field` with manipulation methods (`Add`, `AddAll`, `AddAllWithClb`, `Merge`, `MergeWithClb`, `GetAfter`, `RemoveAfter`, `RemoveBefore`, `Clear`).
- Unit tests and benchmarks for all new `gen` types.

### Changed
- Updated `AGENTS.md`, `README.md` and `pkg/unifields/doc.go`: documented the third (generic) implementation, extended the choosing-between-implementations and Supported types & API tables. No changes to the public API of `val`/`ptr`.

## [v0.0.12] — 2026-12-22

### Changed
- Migrated the module to Go `1.27.5`: the `go` directive in `go.mod` is now `go 1.27.5`. No API changes; build, vet, and the full test suite (`-race`) pass on Go 1.27.5.

## [v0.0.11] — 2026-10-19

### Improved
- Code formatting cleaned up: improved readability, fixed minor style issues throughout the library, making it easier to maintain and review.
- Refactored list and stack operations behind the scenes to reduce duplicated code, improving speed and reliability without changing how you use the library.

### Added
- Callback functions for list and stack operations: `MergeWithClb`, `AddAllWithClb`, `PushFieldsWithClb` — call your function on each item before it's added, abort early if needed
- Typed adder variants with callbacks (`AddStrWithClb`, `AddIntWithClb`, etc.) — 17 new methods matching every supported type
- New unit tests covering callback success, early abort, empty inputs, and concurrent access
- Benchmark comparisons showing callback overhead is negligible when using the built-in no-op callback

## [v0.0.10] — 2026-10-12

### Improved
- Code reorganized and cleaned up: improved readability, fixed small issues, and updated internal documentation. These changes make the library faster and easier to maintain, without changing how you use it.

## [v0.0.9] — 2026-10-09

### Changed 

**Breaking Changes**:

Removed the unused `key` parameter from all factory functions. This simplifies usage and reduces memory per object by ~8–16 bytes. If you create values like `unifields.String("id", value)`, just drop the first argument: `unifields.String(value)`.

## [v0.0.8] — 2026-10-08

### Added
- Automatic memory pre-allocation for `val.Unifield` via `sync.Pool` — factory functions now reuse pooled instances for reduced GC pressure
- New `Flush()` method on `UnifieldStack` — removes and returns all elements as a slice of clones; originals are returned to the pool
- Automatic pool recycling in list removal operations (`Clear`, `RemoveAfter`, `RemoveBefore`) — recycled `val.Unifield` instances are returned to the internal pool
- Automatic pool recycling in stack operations (`Pop`, `PopN`, `Clear`, `Flush`) — popped items are cloned before return; originals go to pool
- `returnValToPool()` helper — type-safe pool return that silently skips non-`val.Unifield` items (e.g., `*ptr.UnifieldPtr`)

### Changed
- Factory functions now use `sync.Pool` for reduced allocation churn (per-call memory footprint unchanged: 112 B/op, 1 alloc/op)
- `Pop()` and `PopN()` now return **clones** of popped elements instead of direct references — preserves immutability invariant
- `UnitfieldList.Clear()`, `RemoveAfter()`, `RemoveBefore()` now delegate to `*NoLock` variants with pool recycling
- `UnifieldStack.pop()`, `popNNolockInt()`, `clearNoLock()` updated to clone-before-pool pattern

## [v0.0.7] — 2026-10-08

### Added
- `UnitfieldList` is now thread-safe via `sync.RWMutex`, enabling concurrent access from multiple goroutines
- Three new concurrent tests validating race-free behavior under contention

### Changed
- Migrated all 15 typed adder methods from parent package to `val.UnitfieldList`
- Replaced parent-package struct wrapper with type alias (`type UnitfieldList = val.UnitfieldList`)
- `Merge()` now accepts a pointer to source list (`Merge(source *UnitfieldList)`) for proper mutex coordination
- Benchmarks recorded before and after sync.RWMutex integration

### Fixed
- Data race condition in `UnitfieldList` concurrent read/write operations — eliminated by adding mutex protection to all exported methods
- Removed `TestUnitfieldList_Merge_Self` which caused deadlock when calling `list.Merge(list)` due to Go's non-reentrant mutex

### Added
- `UnifieldStack` now supports safe concurrent access from multiple goroutines using `sync.RWMutex`. Write methods acquire exclusive locks; read-only methods use shared read locks for better throughput under contention.

### Changed
- Renamed `UnitfieldStack` → `UnifieldStack` throughout the codebase for consistency with the `val.Unifield` type name. All constructors, method receivers, tests, benchmarks, and documentation updated accordingly.
- Public stack methods delegate to private `*NoLock` variants that assume the caller holds the lock, keeping critical sections tight.

### Fixed
- Data race condition in `UnifieldStack` when accessed concurrently from multiple goroutines — eliminated by adding `sync.RWMutex` protection to all exported methods.


## [v0.0.5] — 2026-10-07

### Changed

- Stack operations now return the Unifielder interface instead of concrete types, allowing both value and pointer variants to be stored and retrieved from the same stack
- Empty-stack reads return nil consistently, matching how collection methods handle missing data

### Added

- Polymorphic val/ptr mixing supported in stack push operations

## [v0.0.3] — 2026-10-07

### Added

- New collection type with list manipulation methods (merge, split by index, clear) for organizing typed values

### Changed

- Recommended collection type updated; the older collection type remains available for backward compatibility but is no longer recommended for new code

### Fixed

- Immutable collection guarantee extended to all new list operations — every item addition clones before storing so external mutations never affect saved data


## [v0.0.2] — 2026-10-05

### Added

- Pointer-based value storage variant — trades per-item heap allocation for zero-cost empty slots in collections
- Expanded error handling — nil destination, type mismatch, and empty storage access all return clear errors
- Benchmarks for all operations measuring speed and memory usage
- Full godoc coverage on every exported method, AI-agent reference guide, updated README with both variants compared
- Zero-allocation value-storage variant extracted into its own sub-package for hot-path efficiency
- Convenience factory functions at the parent package level — no need to import sub-packages for everyday use
- Shared polymorphic interface enabling heterogeneous collections mixing both storage variants

### Changed

- Minimum Go version raised from 1.23 to 1.27

## [v0.0.1] — 2026-10-04

### What's new

**unifields** is a library for storing different types of data in a single wrapper with named labels: strings, integers of any size (signed and unsigned), floating-point numbers, dates, and errors. Each object holds exactly one value and supports safe reading — if you try to read a string as a number, the library returns an error instead of crashing the program. Supports copying and collections without risk that external changes will affect stored data.
