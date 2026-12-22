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

package gen

import (
	"time"

	"github.com/crypto-bundle/bc-wallet-common-lib-unifields/pkg/unifields/unifielder"
)

// Unifield is the official adapter of Field to the unifielder.Unifielder interface.
// It allows consumers (e.g. bc-wallet-common-lib-states) to store gen-based fields
// in polymorphic collections alongside val.Unifield and ptr.UnifieldPtr without
// writing their own wrappers.
//
// Unifield is a value type: copying it copies the Field value, so the adapter is
// value-semantics-safe. Clone returns an independent wrapper holding a Clone of the
// wrapped Field — with the same shallow-copy semantics as Field.Clone (values with
// pointer semantics, including error, are shared between the original and the clone).
type Unifield struct {
	fld Field
}

// Compile-time check that Unifield satisfies the shared unifielder.Unifielder interface.
var _ unifielder.Unifielder = (*Unifield)(nil)

// NewUnifield creates a new Unifield adapter wrapping the given Field. The Field is
// stored by value, so later mutations of the source Field (via New/Err factories)
// do not affect the adapter — Field itself is immutable after construction.
func NewUnifield(fld Field) Unifield {
	return Unifield{fld: fld}
}

// Field returns the wrapped Field value.
func (u Unifield) Field() Field {
	return u.fld
}

// Clone returns an independent Unifield wrapper holding a Clone of the wrapped Field.
// The wrapped Field is copied by value; values with pointer semantics (including
// error) are shared between the original and the clone, matching Field.Clone and
// the clone semantics of the val and ptr implementations.
func (u Unifield) Clone() unifielder.Unifielder { //nolint:ireturn // intentionally returns interface for polymorphic collections
	return Unifield{fld: u.fld.Clone()}
}

// MarshalToStr copies the stored string value into dst.
// Returns an error if dst is nil, the Field is empty or holds a different type.
func (u Unifield) MarshalToStr(dst *string) error {
	return u.fld.MarshalToStr(dst)
}

// MarshalToInt copies the stored signed integer value into dst as int.
func (u Unifield) MarshalToInt(dst *int) error {
	return u.fld.MarshalToInt(dst)
}

// MarshalToInt8 copies the stored signed integer value into dst as int8.
func (u Unifield) MarshalToInt8(dst *int8) error {
	return u.fld.MarshalToInt8(dst)
}

// MarshalToInt16 copies the stored signed integer value into dst as int16.
func (u Unifield) MarshalToInt16(dst *int16) error {
	return u.fld.MarshalToInt16(dst)
}

// MarshalToInt32 copies the stored signed integer value into dst as int32.
func (u Unifield) MarshalToInt32(dst *int32) error {
	return u.fld.MarshalToInt32(dst)
}

// MarshalToInt64 copies the stored signed integer value into dst as int64.
func (u Unifield) MarshalToInt64(dst *int64) error {
	return u.fld.MarshalToInt64(dst)
}

// MarshalToUint copies the stored unsigned integer value into dst as uint.
func (u Unifield) MarshalToUint(dst *uint) error {
	return u.fld.MarshalToUint(dst)
}

// MarshalToUint8 copies the stored unsigned integer value into dst as uint8.
func (u Unifield) MarshalToUint8(dst *uint8) error {
	return u.fld.MarshalToUint8(dst)
}

// MarshalToUint16 copies the stored unsigned integer value into dst as uint16.
func (u Unifield) MarshalToUint16(dst *uint16) error {
	return u.fld.MarshalToUint16(dst)
}

// MarshalToUint32 copies the stored unsigned integer value into dst as uint32.
func (u Unifield) MarshalToUint32(dst *uint32) error {
	return u.fld.MarshalToUint32(dst)
}

// MarshalToUint64 copies the stored unsigned integer value into dst as uint64.
func (u Unifield) MarshalToUint64(dst *uint64) error {
	return u.fld.MarshalToUint64(dst)
}

// MarshalToFloat32 copies the stored floating-point value into dst as float32.
func (u Unifield) MarshalToFloat32(dst *float32) error {
	return u.fld.MarshalToFloat32(dst)
}

// MarshalToFloat64 copies the stored floating-point value into dst as float64.
func (u Unifield) MarshalToFloat64(dst *float64) error {
	return u.fld.MarshalToFloat64(dst)
}

// MarshalToError copies the stored error value into dst.
// Returns an error if dst is nil, the Field is empty or holds a non-error type.
func (u Unifield) MarshalToError(dst *error) error {
	return u.fld.MarshalToError(dst)
}

// MarshalToTime copies the stored time.Time value into dst.
// Returns an error if dst is nil, the Field is empty or holds a different type.
func (u Unifield) MarshalToTime(dst *time.Time) error {
	return u.fld.MarshalToTime(dst)
}
