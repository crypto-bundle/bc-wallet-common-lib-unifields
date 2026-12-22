// MIT NON-AI License
//
// Copyright (c) 2024-2026 Aleksei Kotelnikov(gudron2s@gmail.com)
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

package unifields

import "time"

// Unifielder is the shared interface implemented by val.Unifield, ptr.UnifieldPtr and
// the generic-based gen adapter (gen.Unifield). It enables polymorphic storage in
// collections while preserving clone semantics across all implementations.
//
// The MarshalTo* methods declare the full typed read API, so consumers can work with
// the abstract type without type assertions. The contract is identical across
// implementations: a nil dst returns the package-level ErrDstNil, an empty holder
// returns the package-level "field is empty" error and dst is never written on error.
//
// Clone returns a new value of the same dynamic type that satisfies Unifielder. The
// signature is Clone() any rather than Clone() Unifielder: in Go a method returning
// the interface type cannot be implemented without importing the interface's package,
// which would force every implementation (val, ptr, gen) to import this root package
// and would destroy the "optional implementation" property of the library — the
// implementations are meant to be independent pick-and-choose packages. Declaring
// Clone() any keeps the implementations import-free while the structural contract
// above guarantees the returned value can be type-asserted back to Unifielder. The
// root-package collections do exactly that via the cloneUnifielder helper.
type Unifielder interface { //nolint:interfacebloat // the interface intentionally declares the full typed read API shared by all implementations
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

// cloneUnifielder returns a clone of fld as a Unifielder.
//
// Per the Clone contract the dynamic type of fld.Clone() always satisfies
// Unifielder. If a custom implementation violates the contract and returns a value
// of another type, the fallback returns the original field unchanged — the operation
// still stores/returns a valid Unifielder instead of panicking.
func cloneUnifielder(fld Unifielder) Unifielder { //nolint:ireturn // returning the interface is the purpose of the helper
	cloned, ok := fld.Clone().(Unifielder)
	if !ok {
		return fld
	}

	return cloned
}
