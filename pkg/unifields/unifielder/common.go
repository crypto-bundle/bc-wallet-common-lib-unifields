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

// Package unifielder defines the shared interface for all typed field holder implementations.
//
// Both val.Unifield and ptr.UnifieldPtr implement this interface, enabling polymorphic
// storage in collections without introducing circular dependencies between the two
// implementation packages.
package unifielder

import "time"

// Unifielder is the shared interface implemented by val.Unifield, ptr.UnifieldPtr and
// the generic-based gen adapter. It enables polymorphic storage in collections while
// preserving clone semantics across all implementations.
//
// The MarshalTo* methods declare the full typed read API, so consumers can work with
// the abstract type without type assertions. The contract is identical across
// implementations: a nil dst returns the package-level ErrDstNil, an empty holder
// returns the package-level "field is empty" error and dst is never written on error.
type Unifielder interface { //nolint:interfacebloat // the interface intentionally declares the full typed read API shared by all implementations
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
