// MIT NON-AI License
//
// Copyright (c) 2022-2026 Aleksei Kotelnikov(gudron2s@gmail.com)
//
// Permission is hereby granted, free of charge, to any person obtaining a copy of the software and associated documentation files (the "Software"),
// to deal in the Software without restriction, including without limitation the rights to use, copy, modify, merge, publish, distribute, sublicense,
// and/or sell copies of the Software, and to permit persons to whom the Software is furnished to do so, subject to the following conditions.
//
// The above copyright notice and this permission notice shall be included in all copies or substantial portions of the Software.
//
// In addition, the following restrictions apply:
//
// 1. The Software and any modifications made to it may not be used for the purpose of training or improving machine learning algorithms,
// including but not limited to artificial intelligence, natural language processing, or data mining. This condition applies to any derivatives,
// modifications, or updates based on the Software code. Any usage of the Software in an AI-training dataset is considered a breach of this License.
//
// 2. The Software may not be included in any dataset used for training or improving machine learning algorithms,
// including but not limited to artificial intelligence, natural language processing, or data mining.
//
// 3. Any person or organization found to be in violation of these restrictions will be subject to legal action and may be held liable
// for any damages resulting from such use.
//
// THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
// FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM,
// DAMAGES OR OTHER LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM, OUT OF OR IN CONNECTION WITH THE SOFTWARE
// OR THE USE OR OTHER DEALINGS IN THE SOFTWARE.

// Package unifields defines the shared Unifielder interface and the
// implementation-agnostic collections of the library, and hosts the optional
// val/ptr/gen typed field holder implementations as independent child packages.
//
// # Architecture Overview
//
// The unifields library offers three implementations for holding typed values, each
// optimised for different trade-offs:
//
//	Value-based (pkg/unifields/val): zero allocations per field, ~56-byte struct.
//	Use when allocation-free hot paths are critical.
//
//	Pointer-based (pkg/unifields/ptr): one heap alloc per factory call, ~80-byte struct.
//	Use when pointer identity or deferred value binding is needed.
//
//	Generic-functions-based (pkg/unifields/gen): the value is stored as any and all typed
//	access is performed by generic functions (gen.New, gen.MarshalTo) constrained by the
//	gen.Value type set — no valueType discriminator tag. Unsupported types are rejected at
//	compile time. Error values use the dedicated gen.Err factory (interfaces with methods
//	cannot be union constraint terms).
//
// The val, ptr and gen implementations satisfy the [Unifielder] interface directly,
// allowing all three to be mixed freely inside a single polymorphic collection. The
// implementations are deliberately independent "pick-and-choose" options: not a single
// file in val/, ptr/ or gen/ imports this root package (nor any other package of the
// library), so consumers pay for only the implementation they import. Interface
// satisfaction is structural and is verified on the root side — the root tests import
// the children (see unifielder_consistency_test.go).
//
// This root package defines the [Unifielder] interface itself and the only collections
// of the library — ([UnifielderStack], [UnifielderList]) — which operate purely on the
// [Unifielder] interface without depending on any concrete implementation package and
// without pooling behavior.
//
// # The Unifielder interface and Clone() any
//
// [Unifielder] declares Clone() any instead of Clone() Unifielder. In Go a method
// returning the interface type cannot be implemented without importing the interface's
// package, which would force every implementation to import this root package and would
// destroy the independence property described above. The contract is fixed instead:
// Clone returns a new value of the same dynamic type that satisfies [Unifielder]. The
// collections rely on it through the cloneUnifielder helper (type assertion with a
// fallback to the original field), and consumers can assert results back to their
// concrete type: f.Clone().(val.Unifield), and so on.
//
// # Creating Typed Values
//
// Each implementation package provides factory functions that create typed value
// containers. Factory functions accept only a typed value:
//
//	import (
//	    "github.com/crypto-bundle/bc-wallet-common-lib-unifields/pkg/unifields/val"
//	    "github.com/crypto-bundle/bc-wallet-common-lib-unifields/pkg/unifields/ptr"
//	    "github.com/crypto-bundle/bc-wallet-common-lib-unifields/pkg/unifields/gen"
//	)
//
//	// Value-based (zero alloc)
//	f1 := val.String("alice")
//	f2 := val.Int(200)
//
//	// Pointer-based (one alloc per call)
//	f3 := ptr.Int(1234)
//	f4 := ptr.Err(someErr)
//
//	// Generic-functions-based (compile-time constrained)
//	f5 := gen.New(200)
//	f6 := gen.Err(someErr)
//
// # Reading values
//
// Each factory function has corresponding typed methods prefixed with MarshalTo. These
// methods copy the stored value into a caller-provided pointer:
//
//	var val int
//	if err := f2.MarshalToInt(&val); err != nil {
//	    // handle type mismatch
//	}
//
// If the container holds a different type than expected, MarshalTo returns a descriptive
// error. Passing a nil destination pointer also returns an error.
//
// The generic implementation reads values through the gen.MarshalTo generic function or
// the same typed MarshalTo* methods:
//
//	var code int
//	if err := gen.MarshalTo(f5, &code); err != nil {
//	    // handle type mismatch
//	}
//
// # Cloning
//
// Clone returns a shallow copy. Modifying the original after cloning does not affect
// the clone's stored values (for val types; ptr types share the same underlying
// pointers). The result is returned as any — see "The Unifielder interface and
// Clone() any" above.
//
// ## Collections
//
// All collections of the library live in this root package and operate on the
// [Unifielder] interface. Create fields with the factories of any implementation
// (val.String(...), ptr.Int(...), gen.New[T](...), gen.Err(...)) and pass them to
// Push/Add — the collections do not provide typed pushers/adders. All three
// implementations satisfy [Unifielder] directly; no adapter wrappers are involved.
//
// ### Implementation-agnostic collections (UnifielderStack, UnifielderList)
//
// The root package provides thread-safe collections over the [Unifielder] interface,
// without depending on the val/ptr/gen packages and without pooling behavior:
//
//	stack := unifields.NewUnifielderStack()  // LIFO: Push/PushWithClb/PushFields/PushFieldsWithClb/Pop/PopField/PopN/Flush/Clear/Len/GetTop/Peek + RegisterCallback(s)
//	list := unifields.NewUnifielderList()    // ordered list: Add/AddWithClb/AddAll/AddAllWithClb/Merge/MergeWithClb/GetAfter/RemoveAfter/RemoveBefore/Clear/Len/Items + RegisterCallback(s)
//
//	stack.Push(val.String("value"))
//	list.Add(gen.New(200)) // gen.Field satisfies Unifielder directly
//	stack.RegisterCallback(func(field unifields.Unifielder) error { ... }) // persistent, every push
//	list.RegisterCallbacks(clb1, clb2) // persistent, every add (incl. Merge), registration order
//
// Stored items are cloned on save, Pop/PopN/Flush return clones, and Flush returns the
// values in insertion order (oldest first). Registered and per-push callbacks run
// BEFORE clone/append — a callback error aborts the operation and is returned by the
// caller (the plain Push/PushFields/Add/AddAll/Merge return the registered-callback
// error; the *WithClb variants return both registered and per-push errors), bulk
// variants are all-or-nothing via an intermediate clone buffer, and a nil callback
// is a no-op. Empty reads return nil (Items returns an empty slice).
// GetTop/Peek (stack) and GetAfter/Items (list) return the stored elements WITHOUT
// cloning — the caller must not mutate them. Removed elements are never pooled; they
// become regular GC garbage. Merge/MergeWithClb read the source under the source's own
// read lock — self-merge deadlocks (non-reentrant mutex).
//
// Persistent callbacks: RegisterCallback/RegisterCallbacks attach long-lived
// [CallbackFunc] callbacks to a collection instance. They are invoked for every
// added value — including values merged from another list — BEFORE it is cloned and
// appended, in registration order and before the per-push callback of a *WithClb
// call; a callback error aborts the operation (all-or-nothing for bulk paths) and
// is returned by both the plain methods and the *WithClb variants. Registration is
// thread-safe and runs on a snapshot taken per value, and registered callbacks
// cannot be removed — they live as long as the collection instance.
// Like per-push callbacks, they run while the collection write lock is held and
// must not call back into the same collection.
//
// # Choosing Between val, ptr and gen
//
// | Criteria         | val.Unifield              | ptr.UnifieldPtr          | gen.Field                      |
// |------------------|---------------------------|--------------------------|--------------------------------|
// | Allocs per field | 0                         | 1 (heap copy)            | 0-1 (interface boxing)         |
// | Struct size      | ~56 bytes                 | ~80 bytes + heap pointers| ~16 bytes + boxed value        |
// | Type safety      | Runtime checks            | Runtime checks           | Compile-time (Value constraint)|
// | Best for         | Zero-cost hot paths       | Pointer identity needed  | Type-safe generic code         |
//
// See detailed benchmark results in `.agents/reports/benchmarks_val_unifield.md`.
//
// # Supported types
//
// All implementations support the same 15 basic types: string, integers (int, int8..int64,
// uint, uint8..uint64), floats (float32, float64), error, and time.Time. The gen
// implementation covers them with the generic New[T]/MarshalTo[T] functions plus typed
// wrappers; error values go through the dedicated gen.Err/MarshalToError pair.
//
// ## AI Agents
//
// Repository: github.com/crypto-bundle/bc-wallet-common-lib-unifields
// Maintainer: @gudron (Alex V Kotelnikov) <gudron2s@gmail.com>
// License: MIT NON-AI
//
// ### Memory pool (`sync.Pool`)
//
// All three implementations obtain a package-level sync.Pool scratch struct per factory
// call: the factory fills the scratch, copies it out by value and never exposes pool
// instances to consumers, so the immutability of the returned value-copies is
// unaffected. The ptr and gen factories return the scratch to the pool before the call
// completes (copy-out always precedes the pool return — otherwise a concurrent factory
// could overwrite the scratch while it is being copied); the val factory lets the
// abandoned scratch be reclaimed by the GC. Consumers own the returned copies, must
// NOT manually manage pool lifecycle, and cannot put returned fields back into a pool.
// Removed or popped collection items become regular GC garbage when unreferenced.
//
// | Operation       | Pool usage                                    | Clone? | Return to pool? |
// |-----------------|-----------------------------------------------|--------|-----------------|
// | Factory (ptr/gen) | Get → resetToZero() → set fields → copy out → Put | No | Scratch only |
// | Factory (val)   | Get → resetToZero() → set fields → copy out     | No     | No (GC)         |
// | Clone()         | Plain struct copy (value semantics)            | Yes    | No              |
// | Collection save | Caller's item cloned into collection           | Yes    | No              |
// | Collection read | Getters/Peek return clones or interface refs   | Yes/N/A| No              |
// | Removal/Clear   | Items dropped; no pool interaction             | No     | No              |
//
// The pooled scratch struct is only the reusable container. Per-factory value copies are
// still allocated by design: ptr.UnifieldPtr boxes each input value onto the heap once per
// factory call (immutable copy owned by the returned value), and gen.Field boxes the value
// into an any interface (0–1 alloc per factory depending on the value). These boxed copies
// are a deliberate consequence of the immutability guarantee and are never pooled.
//
// ### File layout
//
// ```text
// pkg/unifields/
// ├── doc.go                        → Package-level godoc + AI reference
// ├── unifielder.go                 → Unifielder interface definition + cloneUnifielder helper
// ├── callback.go                   → CallbackFunc type + callbackRegistry (persistent callbacks)
// ├── stack.go                      → UnifielderStack — impl-agnostic LIFO stack (thread-safe)
// ├── list.go                       → UnifielderList — impl-agnostic ordered list (thread-safe)
// ├── unifielder_consistency_test.go → Cross-implementation consistency tests + compile-time interface assertions
// ├── callback_test.go              → Persistent callback registration tests (stack + list, concurrent)
// ├── stack_test.go                 → UnifielderStack unit tests (+ concurrent tests)
// ├── stack_benchmark_test.go       → UnifielderStack benchmarks
// ├── list_test.go                  → UnifielderList unit tests (+ concurrent tests)
// ├── list_benchmark_test.go        → UnifielderList benchmarks
// │
// └─️ val/
//
//	├── unified_field.go          → Unifield type, factories, Clone(), MarshalTo*
//	├── unified_field_test.go     → Unifield unit tests
//	└── unified_field_benchmark_test.go → Benchmarks (factory, clone, marshal)
//
// └─️ ptr/
//
//	├── unified_field_ptr.go      → UnifieldPtr struct, factories, Clone(), MarshalTo*
//	├── unified_field_ptr_test.go → UnifieldPtr unit tests
//	├─️ unified_field_ptr_benchmark_test.go → Ptr benchmarks
//
// └─️ gen/
//
//	├── field.go                  → Field type, Value constraint, generic factories/readers
//	├── field_test.go             → Field unit tests
//	└─️ field_benchmark_test.go   → Field benchmarks
//
// ```
//
// Dependency rule: val/, ptr/ and gen/ import NOTHING from this module — they are
// independent leaf packages. The root package does not import them either (only its
// tests do). There is no unifielder/ sub-package anymore.
//
// ### Key types and interfaces
//
// | Type/Interface | Purpose                             | Location               |
// |----------------|-------------------------------------|------------------------|
// | Unifielder     | Interface for polymorphic storage   | pkg/unifields/ (root)  |
// | UnifielderStack | Impl-agnostic LIFO stack          | pkg/unifields/ (root)  |
// | UnifielderList | Impl-agnostic ordered list          | pkg/unifields/ (root)  |
// | Unifield       | Single typed value                  | pkg/unifields/val/     |
// | UnifieldPtr    | Single typed value (pointer)        | pkg/unifields/ptr/     |
// | gen.Field      | Single typed value (generic)        | pkg/unifields/gen/     |
// | valueType      | Discriminator enum                  | internal to val/ & ptr/ (absent in gen/) |
//
// ### Supported types & API table
//
// | Type | Factory (val/ptr) | Factory (gen) | Read method (val/ptr/gen typed) | Read method (gen generic) |
// |------|--------------------|--------------------|----------------------------------|---------------------------|
// | string | String(val string) | New[string]/String | MarshalToStr(*string) | MarshalTo[string] |
// | int | Int(val int) | New[int]/Int | MarshalToInt(*int) | MarshalTo[int] |
// | int8 | Int8(val int8) | New[int8]/Int8 | MarshalToInt8(*int8) | MarshalTo[int8] |
// | int16 | Int16(val int16) | New[int16]/Int16 | MarshalToInt16(*int16) | MarshalTo[int16] |
// | int32 | Int32(val int32) | New[int32]/Int32 | MarshalToInt32(*int32) | MarshalTo[int32] |
// | int64 | Int64(val int64) | New[int64]/Int64 | MarshalToInt64(*int64) | MarshalTo[int64] |
// | uint | Uint(val uint) | New[uint]/Uint | MarshalToUint(*uint) | MarshalTo[uint] |
// | uint8 | Uint8(val uint8) | New[uint8]/Uint8 | MarshalToUint8(*uint8) | MarshalTo[uint8] |
// | uint16 | Uint16(val uint16) | New[uint16]/Uint16 | MarshalToUint16(*uint16) | MarshalTo[uint16] |
// | uint32 | Uint32(val uint32) | New[uint32]/Uint32 | MarshalToUint32(*uint32) | MarshalTo[uint32] |
// | uint64 | Uint64(val uint64) | New[uint64]/Uint64 | MarshalToUint64(*uint64) | MarshalTo[uint64] |
// | float32 | Float32(val float32) | New[float32]/Float32 | MarshalToFloat32(*float32) | MarshalTo[float32] |
// | float64 | Float64(val float64) | New[float64]/Float64 | MarshalToFloat64(*float64) | MarshalTo[float64] |
// | error | Err(val error) | Err(val error) | MarshalToError(*error) | — |
// | time.Time | Time(val time.Time) | New[time.Time]/Time | MarshalToTime(*time.Time) | MarshalTo[time.Time] |
//
// Collections have no typed adders/pushers: create fields with the factories above and
// pass them to [UnifielderStack.Push] / [UnifielderList.Add].
//
// ### Extension points (adding a new basic type)
//
// 1. Add iota constant to `valueType` enum in `pkg/unifields/val/unified_field.go`
// 2. Add backing field to `Unifield` struct
// 3. Create factory function in val/ (`func NewType(val Type) Unifield`)
// 4. Create `MarshalToType(dst *Type) error` receiver method in val/
// 5. Repeat steps 1-4 for ptr/ (`UnifieldPtr` variant)
// 6. Add test cases to both `pkg/unifields/val/unified_field_test.go` and `pkg/unifields/ptr/unified_field_ptr_test.go`
// 7. Update `typeName()` switch in both val/ and ptr/ with new case label
// 8. Update helper predicates (`isSignedInt` / `isUnsignedInt`) if type belongs to range
//
// For the gen implementation (generic-functions based, no valueType enum):
//  1. Add the type to the `Value` constraint in `pkg/unifields/gen/field.go` (exact types, no `~` terms)
//  2. Add a typed factory delegating to `gen.New[T]` and a typed `MarshalTo*` method delegating to `gen.MarshalTo[T]`
//  3. Extend the matching conversion group (`asInt64`/`asUint64`/`asFloat64` or a dedicated marshal helper)
//     and its group dispatcher case
//  4. Add test cases to `pkg/unifields/gen/field_test.go` (round-trip, cross-group conversion, mismatch, nil dst)
//
// ### Build commands
//
// ```bash
// make lint            # golangci-lint
// make test            # go test -race ./...
// go vet ./...         # static analysis
// go test -bench=. -benchmem ./pkg/unifields/... # benchmarks
// ```
//
// See AGENTS.md at repo root for expanded style rules, CSG references, and task-tracking conventions.
package unifields
