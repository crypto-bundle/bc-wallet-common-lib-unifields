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

package gen_test

import (
	"errors"
	"testing"
	"time"

	"github.com/crypto-bundle/bc-wallet-common-lib-unifields/pkg/unifields/gen"
)

var errTest = errors.New("test error value")

func TestString(t *testing.T) {
	fld := gen.String("val")

	var got string
	if err := fld.MarshalToStr(&got); err != nil {
		t.Fatalf("MarshalToStr failed: %v", err)
	}

	if got != "val" {
		t.Errorf("expected val=val, got %s", got)
	}
}

func TestSignedIntRoundTrip(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name  string
		field gen.Field
		want  int64
	}{
		{name: "int", field: gen.Int(-42), want: -42},
		{name: "int8", field: gen.Int8(-8), want: -8},
		{name: "int16", field: gen.Int16(-1600), want: -1600},
		{name: "int32", field: gen.Int32(-320000), want: -320000},
		{name: "int64", field: gen.Int64(-6400000000), want: -6400000000},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			var got int64
			if err := gen.MarshalTo(tc.field, &got); err != nil {
				t.Fatalf("MarshalTo failed: %v", err)
			}

			if got != tc.want {
				t.Errorf("got %d, want %d", got, tc.want)
			}
		})
	}
}

func TestUnsignedIntRoundTrip(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name  string
		field gen.Field
		want  uint64
	}{
		{name: "uint", field: gen.Uint(42), want: 42},
		{name: "uint8", field: gen.Uint8(8), want: 8},
		{name: "uint16", field: gen.Uint16(1600), want: 1600},
		{name: "uint32", field: gen.Uint32(320000), want: 320000},
		{name: "uint64", field: gen.Uint64(6400000000), want: 6400000000},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			var got uint64
			if err := gen.MarshalTo(tc.field, &got); err != nil {
				t.Fatalf("MarshalTo failed: %v", err)
			}

			if got != tc.want {
				t.Errorf("got %d, want %d", got, tc.want)
			}
		})
	}
}

func TestFloatRoundTrip(t *testing.T) {
	t.Parallel()

	fld32 := gen.Float32(1.5)

	var got32 float32
	if err := fld32.MarshalToFloat32(&got32); err != nil {
		t.Fatalf("MarshalToFloat32 failed: %v", err)
	}

	if got32 != 1.5 {
		t.Errorf("got %f, want 1.5", got32)
	}

	fld64 := gen.Float64(2.5)

	var got64 float64
	if err := fld64.MarshalToFloat64(&got64); err != nil {
		t.Fatalf("MarshalToFloat64 failed: %v", err)
	}

	if got64 != 2.5 {
		t.Errorf("got %f, want 2.5", got64)
	}
}

func TestTimeRoundTrip(t *testing.T) {
	tm := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	fld := gen.Time(tm)

	var got time.Time
	if err := fld.MarshalToTime(&got); err != nil {
		t.Fatalf("MarshalToTime failed: %v", err)
	}

	if !got.Equal(tm) {
		t.Errorf("got %v, want %v", got, tm)
	}
}

func TestErrorRoundTrip(t *testing.T) {
	fld := gen.Err(errTest)

	var got error
	if err := fld.MarshalToError(&got); err != nil {
		t.Fatalf("MarshalToError failed: %v", err)
	}

	if !errors.Is(got, errTest) {
		t.Errorf("got %v, want %v", got, errTest)
	}
}

func TestCrossGroupNumericConversion(t *testing.T) {
	t.Parallel()

	// Signed group: any signed integer reads as any signed integer type.
	fldI8 := gen.Int8(8)

	var gotI64 int64
	if err := fldI8.MarshalToInt64(&gotI64); err != nil {
		t.Fatalf("MarshalToInt64 from int8 failed: %v", err)
	}

	if gotI64 != 8 {
		t.Errorf("got %d, want 8", gotI64)
	}

	// Unsigned group: any unsigned integer reads as any unsigned integer type.
	fldU16 := gen.Uint16(16)

	var gotU64 uint64
	if err := fldU16.MarshalToUint64(&gotU64); err != nil {
		t.Fatalf("MarshalToUint64 from uint16 failed: %v", err)
	}

	if gotU64 != 16 {
		t.Errorf("got %d, want 16", gotU64)
	}

	// Float group: float32 reads as float64.
	fldF32 := gen.Float32(0.5)

	var gotF64 float64
	if err := fldF32.MarshalToFloat64(&gotF64); err != nil {
		t.Fatalf("MarshalToFloat64 from float32 failed: %v", err)
	}

	if gotF64 != 0.5 {
		t.Errorf("got %f, want 0.5", gotF64)
	}
}

func TestTypeMismatchBetweenGroups(t *testing.T) {
	t.Parallel()

	var dstInt int
	if err := gen.String("val").MarshalToInt(&dstInt); !errors.Is(err, gen.ErrTypeMismatch) {
		t.Errorf("expected ErrTypeMismatch, got %v", err)
	}

	var dstUint uint
	if err := gen.Int(42).MarshalToUint(&dstUint); !errors.Is(err, gen.ErrTypeMismatch) {
		t.Errorf("expected ErrTypeMismatch, got %v", err)
	}

	var dstStr string
	if err := gen.Int(42).MarshalToStr(&dstStr); !errors.Is(err, gen.ErrTypeMismatch) {
		t.Errorf("expected ErrTypeMismatch, got %v", err)
	}

	var dstFloat float64
	if err := gen.Uint64(42).MarshalToFloat64(&dstFloat); !errors.Is(err, gen.ErrTypeMismatch) {
		t.Errorf("expected ErrTypeMismatch, got %v", err)
	}

	var dstTime time.Time
	if err := gen.Int(42).MarshalToTime(&dstTime); !errors.Is(err, gen.ErrTypeMismatch) {
		t.Errorf("expected ErrTypeMismatch, got %v", err)
	}

	var dstErr error
	if err := gen.Int(42).MarshalToError(&dstErr); !errors.Is(err, gen.ErrTypeMismatch) {
		t.Errorf("expected ErrTypeMismatch, got %v", err)
	}
}

func TestNilDestination(t *testing.T) {
	t.Parallel()

	if err := gen.String("val").MarshalToStr(nil); !errors.Is(err, gen.ErrDstNil) {
		t.Errorf("expected ErrDstNil, got %v", err)
	}

	var dstInt *int
	if err := gen.Int(42).MarshalToInt(dstInt); !errors.Is(err, gen.ErrDstNil) {
		t.Errorf("expected ErrDstNil, got %v", err)
	}

	var dstErr *error
	if err := gen.Err(errTest).MarshalToError(dstErr); !errors.Is(err, gen.ErrDstNil) {
		t.Errorf("expected ErrDstNil, got %v", err)
	}
}

func TestEmptyField(t *testing.T) {
	t.Parallel()

	var fld gen.Field

	var got string
	if err := fld.MarshalToStr(&got); !errors.Is(err, gen.ErrEmptyField) {
		t.Errorf("expected ErrEmptyField, got %v", err)
	}

	var gotInt int
	if err := gen.MarshalTo(fld, &gotInt); !errors.Is(err, gen.ErrEmptyField) {
		t.Errorf("expected ErrEmptyField, got %v", err)
	}

	var gotErr error
	if err := fld.MarshalToError(&gotErr); !errors.Is(err, gen.ErrEmptyField) {
		t.Errorf("expected ErrEmptyField, got %v", err)
	}
}

func TestErrNilProducesEmptyField(t *testing.T) {
	t.Parallel()

	fld := gen.Err(nil)

	var got error
	if err := fld.MarshalToError(&got); !errors.Is(err, gen.ErrEmptyField) {
		t.Errorf("expected ErrEmptyField for nil error, got %v", err)
	}
}

func TestClone(t *testing.T) {
	t.Parallel()

	fld := gen.Int(42)
	clone := fld.Clone()

	var got int
	if err := clone.MarshalToInt(&got); err != nil {
		t.Fatalf("MarshalToInt from clone failed: %v", err)
	}

	if got != 42 {
		t.Errorf("got %d, want 42", got)
	}

	// A shallow clone shares the stored reference: reading through the clone
	// after cloning must not affect the original.
	var fromOriginal int
	if err := fld.MarshalToInt(&fromOriginal); err != nil {
		t.Fatalf("MarshalToInt from original failed: %v", err)
	}

	if fromOriginal != 42 {
		t.Errorf("got %d, want 42", fromOriginal)
	}
}

func TestGenericFactoryAndReader(t *testing.T) {
	t.Parallel()

	fld := gen.New(3.14)

	var got float64
	if err := gen.MarshalTo(fld, &got); err != nil {
		t.Fatalf("MarshalTo failed: %v", err)
	}

	if got != 3.14 {
		t.Errorf("got %f, want 3.14", got)
	}

	tm := time.Now()
	fldTime := gen.New(tm)

	var gotTime time.Time
	if err := gen.MarshalTo(fldTime, &gotTime); err != nil {
		t.Fatalf("MarshalTo failed: %v", err)
	}

	if !gotTime.Equal(tm) {
		t.Errorf("got %v, want %v", gotTime, tm)
	}
}
