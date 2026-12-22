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

package val

import (
	"testing"
	"time"

	unifielder "github.com/crypto-bundle/bc-wallet-common-lib-unifields/pkg/unifields/unifielder"
)

// BenchmarkNewUnifieldStack measures constructor allocation overhead.
func BenchmarkNewUnifieldStack(b *testing.B) {
	b.ReportAllocs()
	for range b.N {
		_ = NewUnifieldStack()
	}
}

// BenchmarkPushSingle measures single-element push throughput.
func BenchmarkPushSingle(b *testing.B) {
	b.ReportAllocs()
	fld := String("value")
	for range b.N {
		s := NewUnifieldStack()
		s.Push(fld)
	}
}

// BenchmarkPushLarge measures bulk push throughput for many elements.
func BenchmarkPushLarge(b *testing.B) {
	b.ReportAllocs()
	for range b.N {
		s := NewUnifieldStack()
		s.PushFields(
			String("alpha"), Int(1), Float64(1.0),
			String("delta"), Uint(5), Time(time.Now()),
		)
	}
}

// BenchmarkPushFieldsVariadic measures variadic PushFields throughput.
func BenchmarkPushFieldsVariadic(b *testing.B) {
	b.ReportAllocs()
	fields := []unifielder.Unifielder{
		String("1"), Int(2), Float64(3.0),
		Uint(4), String("5"),
	}
	for range b.N {
		s := NewUnifieldStack()
		s.PushFields(fields...)
	}
}

// BenchmarkPopSingle measures single-element pop throughput.
func BenchmarkPopSingle(b *testing.B) {
	b.ReportAllocs()
	for range b.N {
		s := NewUnifieldStack()
		s.Push(String("val"))
		_ = s.Pop()
	}
}

// BenchmarkPopNBatch measures batch pop throughput.
func BenchmarkPopNBatch(b *testing.B) {
	b.ReportAllocs()
	for range b.N {
		s := NewUnifieldStack()
		s.PushFields(String("1"), Int(2), Float64(3.0))
		_ = s.PopN(2)
	}
}

// BenchmarkGetTopPeek measures read-only peek throughput (no mutation).
func BenchmarkGetTopPeek(b *testing.B) {
	b.ReportAllocs()
	for range b.N {
		s := NewUnifieldStack()
		s.Push(Int(100))
		_ = s.GetTop()
	}
}

// BenchmarkClearThroughput measures Clear operation throughput.
func BenchmarkClearThroughput(b *testing.B) {
	b.ReportAllocs()
	for range b.N {
		s := NewUnifieldStack()
		s.PushFields(String("1"), Int(2), Float64(3.0))
		s.Clear()
	}
}

// BenchmarkLenAccess measures Len() call overhead.
func BenchmarkLenAccess(b *testing.B) {
	b.ReportAllocs()
	for range b.N {
		s := NewUnifieldStack()
		s.PushFields(
			String("1"), Int(2), Float64(3.0),
			Uint(4), Err(ErrTypeMismatch),
		)
		_ = s.Len()
	}
}

// BenchmarkPopN_Large stresses PopN with a large stack.
func BenchmarkPopN_Large(b *testing.B) {
	b.ReportAllocs()
	for range b.N {
		s := NewUnifieldStack()
		for j := range 1000 {
			s.Push(Int(j))
		}
		_ = s.PopN(500)
	}
}

// --- Callback-related benchmarks ---

func BenchmarkPushFields_Normal(b *testing.B) {
	b.ReportAllocs()
	fields := []unifielder.Unifielder{
		String("1"), Int(2), Float64(3.0), Uint(4), String("5"),
	}
	for range b.N {
		s := NewUnifieldStack()
		s.PushFields(fields...)
		_ = s.Len()
	}
}

func BenchmarkPushFieldsWithClb_nopeCallback(b *testing.B) {
	b.ReportAllocs()
	fields := []unifielder.Unifielder{
		String("1"), Int(2), Float64(3.0), Uint(4), String("5"),
	}
	for range b.N {
		s := NewUnifieldStack()
		if err := s.PushFieldsWithClb(fields, nopeCallback); err != nil {
			b.Fatal(err)
		}
		_ = s.Len()
	}
}

func BenchmarkPushFieldsWithClb_Functional(b *testing.B) {
	b.ReportAllocs()
	fields := []unifielder.Unifielder{
		String("1"), Int(2), Float64(3.0), Uint(4), String("5"),
	}
	for range b.N {
		s := NewUnifieldStack()
		if err := s.PushFieldsWithClb(fields, func(field unifielder.Unifielder) error { return nil }); err != nil {
			b.Fatal(err)
		}
		_ = s.Len()
	}
}

func BenchmarkPushFieldsWithClb_BigSlice(b *testing.B) {
	b.ReportAllocs()
	fields := make([]unifielder.Unifielder, 1000)
	for i := range fields {
		fields[i] = Int(i)
	}
	for range b.N {
		s := NewUnifieldStack()
		if err := s.PushFieldsWithClb(fields, nopeCallback); err != nil {
			b.Fatal(err)
		}
		_ = s.Len()
	}
}

func BenchmarkPushWithClb_nopeCallback(b *testing.B) {
	b.ReportAllocs()
	fld := Int(42)
	for range b.N {
		s := NewUnifieldStack()
		if err := s.PushWithClb(fld, nopeCallback); err != nil {
			b.Fatal(err)
		}
		_ = s.Len()
	}
}

func BenchmarkPushWithClb_NilCallback(b *testing.B) {
	b.ReportAllocs()
	fld := Int(42)
	for range b.N {
		s := NewUnifieldStack()
		if err := s.PushWithClb(fld, nil); err != nil {
			b.Fatal(err)
		}
		_ = s.Len()
	}
}
