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
	"testing"

	"github.com/crypto-bundle/bc-wallet-common-lib-unifields/pkg/unifields/gen"
)

// BenchmarkNewFieldStack measures constructor allocation overhead.
func BenchmarkNewFieldStack(b *testing.B) {
	b.ReportAllocs()
	for range b.N {
		_ = gen.NewFieldStack()
	}
}

// BenchmarkStackPush measures single-element push throughput.
func BenchmarkStackPush(b *testing.B) {
	fld := gen.Int(42)
	stack := gen.NewFieldStack()
	b.ReportAllocs()
	for range b.N {
		stack.Push(fld)
	}
}

// BenchmarkStackPeek measures peek throughput.
func BenchmarkStackPeek(b *testing.B) {
	stack := gen.NewFieldStack()
	stack.Push(gen.Int(42))
	b.ReportAllocs()
	for range b.N {
		_ = stack.Peek()
	}
}

// BenchmarkStackPop measures pop (clone) throughput on a pre-filled stack.
func BenchmarkStackPop(b *testing.B) {
	stack := gen.NewFieldStack()
	for i := range 100 {
		stack.Push(gen.Int(i))
	}

	b.ReportAllocs()
	for range b.N {
		popped := stack.Pop()
		stack.Push(popped)
	}
}

// BenchmarkStackPopN measures bulk pop throughput.
func BenchmarkStackPopN(b *testing.B) {
	stack := gen.NewFieldStack()
	for i := range 100 {
		stack.Push(gen.Int(i))
	}

	b.ReportAllocs()
	for range b.N {
		popped := stack.PopN(10)
		for _, fld := range popped {
			stack.Push(fld)
		}
	}
}

// BenchmarkStackFlush measures flush throughput.
func BenchmarkStackFlush(b *testing.B) {
	stack := gen.NewFieldStack()
	for i := range 100 {
		stack.Push(gen.Int(i))
	}

	b.ReportAllocs()
	for range b.N {
		flushed := stack.Flush()
		for _, fld := range flushed {
			stack.Push(fld)
		}
	}
}

// BenchmarkStackPushWithClb measures single-element push throughput with a no-op callback.
func BenchmarkStackPushWithClb(b *testing.B) {
	fld := gen.Int(42)
	stack := gen.NewFieldStack()
	clb := func(field gen.Field) error { return nil }

	b.ReportAllocs()
	for range b.N {
		if err := stack.PushWithClb(fld, clb); err != nil {
			b.Fatal(err)
		}
		_ = stack.Pop()
	}
}

// BenchmarkStackPushWithClbNilCallback measures single-element push throughput with a nil callback.
func BenchmarkStackPushWithClbNilCallback(b *testing.B) {
	fld := gen.Int(42)
	stack := gen.NewFieldStack()

	b.ReportAllocs()
	for range b.N {
		if err := stack.PushWithClb(fld, nil); err != nil {
			b.Fatal(err)
		}
		_ = stack.Pop()
	}
}

// BenchmarkStackPushFieldsWithClb measures bulk push throughput with a no-op callback.
func BenchmarkStackPushFieldsWithClb(b *testing.B) {
	fields := make([]gen.Field, 1000)
	for i := range fields {
		fields[i] = gen.Int(i)
	}

	stack := gen.NewFieldStack()
	clb := func(field gen.Field) error { return nil }

	b.ReportAllocs()
	for range b.N {
		if err := stack.PushFieldsWithClb(fields, clb); err != nil {
			b.Fatal(err)
		}
		stack.Clear()
	}
}

// BenchmarkStackPushFieldsWithClbNilCallback measures bulk push throughput with a nil callback.
func BenchmarkStackPushFieldsWithClbNilCallback(b *testing.B) {
	fields := make([]gen.Field, 1000)
	for i := range fields {
		fields[i] = gen.Int(i)
	}

	stack := gen.NewFieldStack()

	b.ReportAllocs()
	for range b.N {
		if err := stack.PushFieldsWithClb(fields, nil); err != nil {
			b.Fatal(err)
		}
		stack.Clear()
	}
}
