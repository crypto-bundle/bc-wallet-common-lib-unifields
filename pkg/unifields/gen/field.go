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

// Package gen provides the generic-functions implementation of a typed field holder.
//
// Unlike the val and ptr packages, gen does not use a valueType discriminator tag:
// the stored value is kept as any and all typed access is performed through generic
// functions ([New], [MarshalTo]) constrained by the [Value] type set, so unsupported
// types are rejected at compile time.
//
// Error values are supported through the dedicated [Err] factory and the
// [Field.MarshalToError] reader because interfaces with methods cannot be used as
// union constraint terms in Go. Note that [Err] with a nil error produces an empty
// Field (a nil error assigned to any becomes nil).
//
// Supported value types: string, int, int8..int64, uint, uint8..uint64, float32,
// float64 and time.Time. Custom types with these underlying types are intentionally
// rejected by the [Value] constraint: factories store only canonical types, so the
// [MarshalTo] readers stay reliable across the whole supported matrix.
package gen

import (
	"errors"
	"fmt"
	"sync"
	"time"
)

// Value is the type constraint of the generic factory and readers. It enumerates
// the 14 value types supported by the generic implementation.
type Value interface {
	string |
		int | int8 | int16 | int32 | int64 |
		uint | uint8 | uint16 | uint32 | uint64 |
		float32 | float64 |
		time.Time
}

// Static error values for common failure cases.
var (
	ErrDstNil       = errors.New("dst is nil")
	ErrEmptyField   = errors.New("field is empty")
	ErrTypeMismatch = errors.New("type mismatch")
)

// Field holds exactly one typed value. The value is stored as any and typed access
// is performed by generic functions — no valueType discriminator tag is required.
// Field is a value type: copying it copies the reference to the stored value, so
// values with pointer semantics (including error) are shared between copies,
// matching the clone semantics of the val and ptr implementations.
type Field struct {
	val any
}

// fieldPool is a sync.Pool that reuses Field scratch structs across factory calls.
// Each factory function obtains a scratch struct from the pool, assigns the value and
// returns a value-copy to the caller. The scratch struct is returned to the pool before
// the factory returns — pool instances are never exposed to consumers. The value boxed
// into the returned copy's any field stays with the copy and is never pooled; boxing a
// non-constant value allocates once per factory call by design.
// It must be a global because sync.Pool requires shared state across all factories.
var fieldPool = sync.Pool{New: func() any { return new(Field) }} //nolint:gochecknoglobals // shared pool required by sync.Pool design

// acquireScratch returns a Field scratch struct from the pool. The pool New function
// always stores *Field, so the fallback is unreachable; the checked assertion form is
// used to satisfy the forcetypeassert linter.
func acquireScratch() *Field {
	scratch, ok := fieldPool.Get().(*Field)
	if !ok {
		return new(Field)
	}

	return scratch
}

// New creates a new Field holding the given typed value. The type parameter is
// constrained by [Value], so only supported types compile. The factory scratch struct
// is obtained from a package-level sync.Pool and returned to it before the call completes.
func New[T Value](val T) Field {
	f := acquireScratch()
	f.val = val

	result := *f
	fieldPool.Put(f)

	return result
}

// Err creates a new Field holding an error value. error cannot be a [Value]
// constraint term (interfaces with methods are not allowed in union constraints),
// so error values are stored through this dedicated factory. Passing nil produces
// an empty Field. The factory scratch struct is obtained from a package-level
// sync.Pool and returned to it before the call completes.
func Err(val error) Field {
	f := acquireScratch()
	f.val = val

	result := *f
	fieldPool.Put(f)

	return result
}

// Clone returns a shallow copy of the Field as an any value holding a Field,
// satisfying the root unifields.Unifielder contract (same dynamic type). Values
// with pointer semantics (including error) are shared between the original and
// the clone. Callers needing the concrete type assert: f.Clone().(Field).
func (f Field) Clone() any {
	return f
}

// IsEmpty reports whether the Field is empty — i.e. holds no value. It is
// consistent with the MarshalTo readers: IsEmpty returns true exactly for
// fields whose read returns ErrEmptyField, including the zero-value Field and
// the result of Err(nil) (a nil error assigned to any becomes nil).
func (f Field) IsEmpty() bool {
	return f.val == nil
}

// MarshalTo copies the stored value into dst using compile-time typed dispatch.
// Returns an error if dst is nil, the Field is empty, or the stored type does not
// belong to the conversion group of To (string, signed integer, unsigned integer,
// float or time.Time).
func MarshalTo[To Value](fld Field, dst *To) error {
	if dst == nil {
		return ErrDstNil
	}

	if fld.val == nil {
		return ErrEmptyField
	}

	return marshalValue(fld.val, dst)
}

// MarshalToStr copies the stored string value into dst.
// Returns an error if dst is nil, the Field is empty or holds a different type.
func (f Field) MarshalToStr(dst *string) error {
	return MarshalTo[string](f, dst)
}

// MarshalToInt copies the stored signed integer value into dst as int.
func (f Field) MarshalToInt(dst *int) error {
	return MarshalTo[int](f, dst)
}

// MarshalToInt8 copies the stored signed integer value into dst as int8.
func (f Field) MarshalToInt8(dst *int8) error {
	return MarshalTo[int8](f, dst)
}

// MarshalToInt16 copies the stored signed integer value into dst as int16.
func (f Field) MarshalToInt16(dst *int16) error {
	return MarshalTo[int16](f, dst)
}

// MarshalToInt32 copies the stored signed integer value into dst as int32.
func (f Field) MarshalToInt32(dst *int32) error {
	return MarshalTo[int32](f, dst)
}

// MarshalToInt64 copies the stored signed integer value into dst as int64.
func (f Field) MarshalToInt64(dst *int64) error {
	return MarshalTo[int64](f, dst)
}

// MarshalToUint copies the stored unsigned integer value into dst as uint.
func (f Field) MarshalToUint(dst *uint) error {
	return MarshalTo[uint](f, dst)
}

// MarshalToUint8 copies the stored unsigned integer value into dst as uint8.
func (f Field) MarshalToUint8(dst *uint8) error {
	return MarshalTo[uint8](f, dst)
}

// MarshalToUint16 copies the stored unsigned integer value into dst as uint16.
func (f Field) MarshalToUint16(dst *uint16) error {
	return MarshalTo[uint16](f, dst)
}

// MarshalToUint32 copies the stored unsigned integer value into dst as uint32.
func (f Field) MarshalToUint32(dst *uint32) error {
	return MarshalTo[uint32](f, dst)
}

// MarshalToUint64 copies the stored unsigned integer value into dst as uint64.
func (f Field) MarshalToUint64(dst *uint64) error {
	return MarshalTo[uint64](f, dst)
}

// MarshalToFloat32 copies the stored floating-point value into dst as float32.
// Accepts both float32 and float64 sources.
func (f Field) MarshalToFloat32(dst *float32) error {
	return MarshalTo[float32](f, dst)
}

// MarshalToFloat64 copies the stored floating-point value into dst as float64.
// Accepts both float32 and float64 sources.
func (f Field) MarshalToFloat64(dst *float64) error {
	return MarshalTo[float64](f, dst)
}

// MarshalToTime copies the stored time.Time value into dst.
func (f Field) MarshalToTime(dst *time.Time) error {
	return MarshalTo[time.Time](f, dst)
}

// MarshalToError copies the stored error value into dst.
// Returns an error if dst is nil, the Field is empty or holds a non-error type.
func (f Field) MarshalToError(dst *error) error {
	if dst == nil {
		return ErrDstNil
	}

	if f.val == nil {
		return ErrEmptyField
	}

	val, ok := f.val.(error)
	if !ok {
		return mismatchError(f.val, "error")
	}

	*dst = val

	return nil
}

// String creates a new Field with a string value.
func String(val string) Field {
	return New(val)
}

// Int creates a new Field with an int value.
func Int(val int) Field {
	return New(val)
}

// Int8 creates a new Field with an int8 value.
func Int8(val int8) Field {
	return New(val)
}

// Int16 creates a new Field with an int16 value.
func Int16(val int16) Field {
	return New(val)
}

// Int32 creates a new Field with an int32 value.
func Int32(val int32) Field {
	return New(val)
}

// Int64 creates a new Field with an int64 value.
func Int64(val int64) Field {
	return New(val)
}

// Uint creates a new Field with a uint value.
func Uint(val uint) Field {
	return New(val)
}

// Uint8 creates a new Field with a uint8 value.
func Uint8(val uint8) Field {
	return New(val)
}

// Uint16 creates a new Field with a uint16 value.
func Uint16(val uint16) Field {
	return New(val)
}

// Uint32 creates a new Field with a uint32 value.
func Uint32(val uint32) Field {
	return New(val)
}

// Uint64 creates a new Field with a uint64 value.
func Uint64(val uint64) Field {
	return New(val)
}

// Float32 creates a new Field with a float32 value.
func Float32(val float32) Field {
	return New(val)
}

// Float64 creates a new Field with a float64 value.
func Float64(val float64) Field {
	return New(val)
}

// Time creates a new Field with a time.Time value.
func Time(val time.Time) Field {
	return New(val)
}

// marshalValue dispatches to the reader matching the concrete destination type.
func marshalValue[To Value](val any, dst *To) error {
	switch typedDst := any(dst).(type) {
	case *string:
		return marshalString(val, typedDst)
	case *time.Time:
		return marshalTime(val, typedDst)
	case *int, *int8, *int16, *int32, *int64:
		return marshalSignedGroup(val, dst)
	case *uint, *uint8, *uint16, *uint32, *uint64:
		return marshalUnsignedGroup(val, dst)
	case *float32, *float64:
		return marshalFloatGroup(val, dst)
	default:
		return fmt.Errorf("%w: unsupported destination %T", ErrTypeMismatch, dst)
	}
}

// marshalSignedGroup converts any stored signed integer into the concrete signed
// destination type.
func marshalSignedGroup[To Value](val any, dst *To) error {
	switch typedDst := any(dst).(type) {
	case *int:
		return marshalSigned(val, typedDst, "int")
	case *int8:
		return marshalSigned(val, typedDst, "int8")
	case *int16:
		return marshalSigned(val, typedDst, "int16")
	case *int32:
		return marshalSigned(val, typedDst, "int32")
	case *int64:
		return marshalSigned(val, typedDst, "int64")
	default:
		return fmt.Errorf("%w: unsupported signed destination %T", ErrTypeMismatch, dst)
	}
}

// marshalUnsignedGroup converts any stored unsigned integer into the concrete
// unsigned destination type.
func marshalUnsignedGroup[To Value](val any, dst *To) error {
	switch typedDst := any(dst).(type) {
	case *uint:
		return marshalUnsigned(val, typedDst, "uint")
	case *uint8:
		return marshalUnsigned(val, typedDst, "uint8")
	case *uint16:
		return marshalUnsigned(val, typedDst, "uint16")
	case *uint32:
		return marshalUnsigned(val, typedDst, "uint32")
	case *uint64:
		return marshalUnsigned(val, typedDst, "uint64")
	default:
		return fmt.Errorf("%w: unsupported unsigned destination %T", ErrTypeMismatch, dst)
	}
}

// marshalFloatGroup converts any stored floating-point value into the concrete
// floating-point destination type.
func marshalFloatGroup[To Value](val any, dst *To) error {
	switch typedDst := any(dst).(type) {
	case *float32:
		return marshalFloat(val, typedDst, "float32")
	case *float64:
		return marshalFloat(val, typedDst, "float64")
	default:
		return fmt.Errorf("%w: unsupported float destination %T", ErrTypeMismatch, dst)
	}
}

// marshalString copies a stored string value into dst.
func marshalString(val any, dst *string) error {
	str, ok := val.(string)
	if !ok {
		return mismatchError(val, "str")
	}

	*dst = str

	return nil
}

// marshalTime copies a stored time.Time value into dst.
func marshalTime(val any, dst *time.Time) error {
	tm, ok := val.(time.Time)
	if !ok {
		return mismatchError(val, "time.Time")
	}

	*dst = tm

	return nil
}

// marshalSigned copies a stored signed integer value into dst, converting between
// signed integer types of the same group.
func marshalSigned[T int | int8 | int16 | int32 | int64](val any, dst *T, want string) error {
	num, ok := asInt64(val)
	if !ok {
		return mismatchError(val, want)
	}

	*dst = T(num)

	return nil
}

// marshalUnsigned copies a stored unsigned integer value into dst, converting
// between unsigned integer types of the same group.
func marshalUnsigned[T uint | uint8 | uint16 | uint32 | uint64](val any, dst *T, want string) error {
	num, ok := asUint64(val)
	if !ok {
		return mismatchError(val, want)
	}

	*dst = T(num)

	return nil
}

// marshalFloat copies a stored floating-point value into dst, converting between
// float32 and float64 of the same group.
func marshalFloat[T float32 | float64](val any, dst *T, want string) error {
	num, ok := asFloat64(val)
	if !ok {
		return mismatchError(val, want)
	}

	*dst = T(num)

	return nil
}

// asInt64 extracts the numeric value of any stored signed integer type.
func asInt64(val any) (int64, bool) {
	switch num := val.(type) {
	case int:
		return int64(num), true
	case int8:
		return int64(num), true
	case int16:
		return int64(num), true
	case int32:
		return int64(num), true
	case int64:
		return num, true
	default:
		return 0, false
	}
}

// asUint64 extracts the numeric value of any stored unsigned integer type.
func asUint64(val any) (uint64, bool) {
	switch num := val.(type) {
	case uint:
		return uint64(num), true
	case uint8:
		return uint64(num), true
	case uint16:
		return uint64(num), true
	case uint32:
		return uint64(num), true
	case uint64:
		return num, true
	default:
		return 0, false
	}
}

// asFloat64 extracts the numeric value of any stored floating-point type.
func asFloat64(val any) (float64, bool) {
	switch num := val.(type) {
	case float32:
		return float64(num), true
	case float64:
		return num, true
	default:
		return 0, false
	}
}

// mismatchError builds a descriptive type mismatch error.
func mismatchError(got any, want string) error {
	return fmt.Errorf("%w: got %T, want %s", ErrTypeMismatch, got, want)
}
