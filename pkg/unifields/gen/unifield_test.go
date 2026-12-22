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
	"github.com/crypto-bundle/bc-wallet-common-lib-unifields/pkg/unifields/unifielder"
)

func TestNewUnifieldAndField(t *testing.T) {
	t.Parallel()

	fld := gen.Int(42)
	u := gen.NewUnifield(fld)

	var got int
	if err := u.MarshalToInt(&got); err != nil {
		t.Fatalf("MarshalToInt failed: %v", err)
	}

	if got != 42 {
		t.Errorf("got %d, want 42", got)
	}

	if u.Field() != fld {
		t.Errorf("Field() returned %v, want %v", u.Field(), fld)
	}
}

func TestUnifieldMarshalToStr(t *testing.T) {
	t.Parallel()

	u := gen.NewUnifield(gen.String("val"))

	var got string
	if err := u.MarshalToStr(&got); err != nil {
		t.Fatalf("MarshalToStr failed: %v", err)
	}

	if got != "val" {
		t.Errorf("got %s, want val", got)
	}
}

func TestUnifieldMarshalToSignedInts(t *testing.T) {
	t.Parallel()

	t.Run("int", func(t *testing.T) {
		t.Parallel()

		u := gen.NewUnifield(gen.Int(-42))

		var got int
		if err := u.MarshalToInt(&got); err != nil {
			t.Fatalf("MarshalToInt failed: %v", err)
		}

		if got != -42 {
			t.Errorf("got %d, want -42", got)
		}
	})

	t.Run("int8", func(t *testing.T) {
		t.Parallel()

		u := gen.NewUnifield(gen.Int8(-8))

		var got int8
		if err := u.MarshalToInt8(&got); err != nil {
			t.Fatalf("MarshalToInt8 failed: %v", err)
		}

		if got != -8 {
			t.Errorf("got %d, want -8", got)
		}
	})

	t.Run("int16", func(t *testing.T) {
		t.Parallel()

		u := gen.NewUnifield(gen.Int16(-1600))

		var got int16
		if err := u.MarshalToInt16(&got); err != nil {
			t.Fatalf("MarshalToInt16 failed: %v", err)
		}

		if got != -1600 {
			t.Errorf("got %d, want -1600", got)
		}
	})

	t.Run("int32", func(t *testing.T) {
		t.Parallel()

		u := gen.NewUnifield(gen.Int32(-320000))

		var got int32
		if err := u.MarshalToInt32(&got); err != nil {
			t.Fatalf("MarshalToInt32 failed: %v", err)
		}

		if got != -320000 {
			t.Errorf("got %d, want -320000", got)
		}
	})

	t.Run("int64", func(t *testing.T) {
		t.Parallel()

		u := gen.NewUnifield(gen.Int64(-6400000000))

		var got int64
		if err := u.MarshalToInt64(&got); err != nil {
			t.Fatalf("MarshalToInt64 failed: %v", err)
		}

		if got != -6400000000 {
			t.Errorf("got %d, want -6400000000", got)
		}
	})
}

func TestUnifieldMarshalToUnsignedInts(t *testing.T) {
	t.Parallel()

	t.Run("uint", func(t *testing.T) {
		t.Parallel()

		u := gen.NewUnifield(gen.Uint(42))

		var got uint
		if err := u.MarshalToUint(&got); err != nil {
			t.Fatalf("MarshalToUint failed: %v", err)
		}

		if got != 42 {
			t.Errorf("got %d, want 42", got)
		}
	})

	t.Run("uint8", func(t *testing.T) {
		t.Parallel()

		u := gen.NewUnifield(gen.Uint8(8))

		var got uint8
		if err := u.MarshalToUint8(&got); err != nil {
			t.Fatalf("MarshalToUint8 failed: %v", err)
		}

		if got != 8 {
			t.Errorf("got %d, want 8", got)
		}
	})

	t.Run("uint16", func(t *testing.T) {
		t.Parallel()

		u := gen.NewUnifield(gen.Uint16(1600))

		var got uint16
		if err := u.MarshalToUint16(&got); err != nil {
			t.Fatalf("MarshalToUint16 failed: %v", err)
		}

		if got != 1600 {
			t.Errorf("got %d, want 1600", got)
		}
	})

	t.Run("uint32", func(t *testing.T) {
		t.Parallel()

		u := gen.NewUnifield(gen.Uint32(320000))

		var got uint32
		if err := u.MarshalToUint32(&got); err != nil {
			t.Fatalf("MarshalToUint32 failed: %v", err)
		}

		if got != 320000 {
			t.Errorf("got %d, want 320000", got)
		}
	})

	t.Run("uint64", func(t *testing.T) {
		t.Parallel()

		u := gen.NewUnifield(gen.Uint64(6400000000))

		var got uint64
		if err := u.MarshalToUint64(&got); err != nil {
			t.Fatalf("MarshalToUint64 failed: %v", err)
		}

		if got != 6400000000 {
			t.Errorf("got %d, want 6400000000", got)
		}
	})
}

func TestUnifieldMarshalToFloats(t *testing.T) {
	t.Parallel()

	t.Run("float32", func(t *testing.T) {
		t.Parallel()

		u := gen.NewUnifield(gen.Float32(1.5))

		var got float32
		if err := u.MarshalToFloat32(&got); err != nil {
			t.Fatalf("MarshalToFloat32 failed: %v", err)
		}

		if got != 1.5 {
			t.Errorf("got %f, want 1.5", got)
		}
	})

	t.Run("float64", func(t *testing.T) {
		t.Parallel()

		u := gen.NewUnifield(gen.Float64(2.5))

		var got float64
		if err := u.MarshalToFloat64(&got); err != nil {
			t.Fatalf("MarshalToFloat64 failed: %v", err)
		}

		if got != 2.5 {
			t.Errorf("got %f, want 2.5", got)
		}
	})
}

func TestUnifieldMarshalToError(t *testing.T) {
	t.Parallel()

	u := gen.NewUnifield(gen.Err(errTest))

	var got error
	if err := u.MarshalToError(&got); err != nil {
		t.Fatalf("MarshalToError failed: %v", err)
	}

	if !errors.Is(got, errTest) {
		t.Errorf("got %v, want %v", got, errTest)
	}
}

func TestUnifieldMarshalToTime(t *testing.T) {
	t.Parallel()

	tm := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)

	u := gen.NewUnifield(gen.Time(tm))

	var got time.Time
	if err := u.MarshalToTime(&got); err != nil {
		t.Fatalf("MarshalToTime failed: %v", err)
	}

	if !got.Equal(tm) {
		t.Errorf("got %v, want %v", got, tm)
	}
}

func TestUnifieldEmptyField(t *testing.T) {
	t.Parallel()

	u := gen.NewUnifield(gen.Field{})

	empty := gen.Field{}

	if !empty.IsEmpty() {
		t.Error("IsEmpty() = false for zero-value Field, want true")
	}

	var str string
	if err := u.MarshalToStr(&str); !errors.Is(err, gen.ErrEmptyField) {
		t.Errorf("MarshalToStr err = %v, want %v", err, gen.ErrEmptyField)
	}

	var i int
	if err := u.MarshalToInt(&i); !errors.Is(err, gen.ErrEmptyField) {
		t.Errorf("MarshalToInt err = %v, want %v", err, gen.ErrEmptyField)
	}

	var i64 int64
	if err := u.MarshalToInt64(&i64); !errors.Is(err, gen.ErrEmptyField) {
		t.Errorf("MarshalToInt64 err = %v, want %v", err, gen.ErrEmptyField)
	}

	var u64 uint64
	if err := u.MarshalToUint64(&u64); !errors.Is(err, gen.ErrEmptyField) {
		t.Errorf("MarshalToUint64 err = %v, want %v", err, gen.ErrEmptyField)
	}

	var f64 float64
	if err := u.MarshalToFloat64(&f64); !errors.Is(err, gen.ErrEmptyField) {
		t.Errorf("MarshalToFloat64 err = %v, want %v", err, gen.ErrEmptyField)
	}

	var errDst error
	if err := u.MarshalToError(&errDst); !errors.Is(err, gen.ErrEmptyField) {
		t.Errorf("MarshalToError err = %v, want %v", err, gen.ErrEmptyField)
	}

	var tm time.Time
	if err := u.MarshalToTime(&tm); !errors.Is(err, gen.ErrEmptyField) {
		t.Errorf("MarshalToTime err = %v, want %v", err, gen.ErrEmptyField)
	}
}

func TestUnifieldNilDst(t *testing.T) {
	t.Parallel()

	u := gen.NewUnifield(gen.Int(42))

	if err := u.MarshalToStr(nil); !errors.Is(err, gen.ErrDstNil) {
		t.Errorf("MarshalToStr err = %v, want %v", err, gen.ErrDstNil)
	}

	if err := u.MarshalToInt(nil); !errors.Is(err, gen.ErrDstNil) {
		t.Errorf("MarshalToInt err = %v, want %v", err, gen.ErrDstNil)
	}

	if err := u.MarshalToInt8(nil); !errors.Is(err, gen.ErrDstNil) {
		t.Errorf("MarshalToInt8 err = %v, want %v", err, gen.ErrDstNil)
	}

	if err := u.MarshalToInt16(nil); !errors.Is(err, gen.ErrDstNil) {
		t.Errorf("MarshalToInt16 err = %v, want %v", err, gen.ErrDstNil)
	}

	if err := u.MarshalToInt32(nil); !errors.Is(err, gen.ErrDstNil) {
		t.Errorf("MarshalToInt32 err = %v, want %v", err, gen.ErrDstNil)
	}

	if err := u.MarshalToInt64(nil); !errors.Is(err, gen.ErrDstNil) {
		t.Errorf("MarshalToInt64 err = %v, want %v", err, gen.ErrDstNil)
	}

	if err := u.MarshalToUint(nil); !errors.Is(err, gen.ErrDstNil) {
		t.Errorf("MarshalToUint err = %v, want %v", err, gen.ErrDstNil)
	}

	if err := u.MarshalToUint8(nil); !errors.Is(err, gen.ErrDstNil) {
		t.Errorf("MarshalToUint8 err = %v, want %v", err, gen.ErrDstNil)
	}

	if err := u.MarshalToUint16(nil); !errors.Is(err, gen.ErrDstNil) {
		t.Errorf("MarshalToUint16 err = %v, want %v", err, gen.ErrDstNil)
	}

	if err := u.MarshalToUint32(nil); !errors.Is(err, gen.ErrDstNil) {
		t.Errorf("MarshalToUint32 err = %v, want %v", err, gen.ErrDstNil)
	}

	if err := u.MarshalToUint64(nil); !errors.Is(err, gen.ErrDstNil) {
		t.Errorf("MarshalToUint64 err = %v, want %v", err, gen.ErrDstNil)
	}

	if err := u.MarshalToFloat32(nil); !errors.Is(err, gen.ErrDstNil) {
		t.Errorf("MarshalToFloat32 err = %v, want %v", err, gen.ErrDstNil)
	}

	if err := u.MarshalToFloat64(nil); !errors.Is(err, gen.ErrDstNil) {
		t.Errorf("MarshalToFloat64 err = %v, want %v", err, gen.ErrDstNil)
	}

	if err := u.MarshalToError(nil); !errors.Is(err, gen.ErrDstNil) {
		t.Errorf("MarshalToError err = %v, want %v", err, gen.ErrDstNil)
	}

	if err := u.MarshalToTime(nil); !errors.Is(err, gen.ErrDstNil) {
		t.Errorf("MarshalToTime err = %v, want %v", err, gen.ErrDstNil)
	}
}

func TestUnifieldTypeMismatch(t *testing.T) {
	t.Parallel()

	u := gen.NewUnifield(gen.String("val"))

	got := -1
	if err := u.MarshalToInt(&got); !errors.Is(err, gen.ErrTypeMismatch) {
		t.Errorf("MarshalToInt err = %v, want %v", err, gen.ErrTypeMismatch)
	}

	if got != -1 {
		t.Errorf("dst modified on error: got %d, want -1", got)
	}
}

func TestUnifieldClone(t *testing.T) {
	t.Parallel()

	u := gen.NewUnifield(gen.Int(42))

	cloned, ok := u.Clone().(gen.Unifield)
	if !ok {
		t.Fatalf("Clone() returned %T, want gen.Unifield", u.Clone())
	}

	var got int
	if err := cloned.MarshalToInt(&got); err != nil {
		t.Fatalf("MarshalToInt on clone failed: %v", err)
	}

	if got != 42 {
		t.Errorf("got %d, want 42", got)
	}

	// Clones share the same wrapped Field value — reading through either
	// wrapper must return the same value.
	if cloned.Field() != u.Field() {
		t.Error("clone wraps a different Field value")
	}
}

func TestUnifieldCloneErrorSharesValue(t *testing.T) {
	t.Parallel()

	u := gen.NewUnifield(gen.Err(errTest))

	cloned := u.Clone()

	var got error
	if err := cloned.MarshalToError(&got); err != nil {
		t.Fatalf("MarshalToError on clone failed: %v", err)
	}

	// Shallow-copy semantics: the error interface value is shared between
	// the original and the clone, matching Field.Clone and the val/ptr
	// implementations.
	if !errors.Is(got, errTest) {
		t.Errorf("got %v, want %v", got, errTest)
	}
}

func TestFieldIsEmpty(t *testing.T) {
	t.Parallel()

	tm := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)

	testCases := []struct {
		name  string
		field gen.Field
		want  bool
	}{
		{name: "zero value", field: gen.Field{}, want: true},
		{name: "Err(nil)", field: gen.Err(nil), want: true},
		{name: "string", field: gen.String("val"), want: false},
		{name: "int", field: gen.Int(42), want: false},
		{name: "int8", field: gen.Int8(8), want: false},
		{name: "uint64", field: gen.Uint64(64), want: false},
		{name: "float64", field: gen.Float64(1.5), want: false},
		{name: "time", field: gen.Time(tm), want: false},
		{name: "error", field: gen.Err(errTest), want: false},
		{name: "clone of empty", field: gen.Field{}.Clone(), want: true},
		{name: "clone of value", field: gen.Int(42).Clone(), want: false},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			if got := tc.field.IsEmpty(); got != tc.want {
				t.Errorf("IsEmpty() = %v, want %v", got, tc.want)
			}
		})
	}
}

// Compile-time check that the adapter is usable through the abstract type.
var _ unifielder.Unifielder = gen.Unifield{}
