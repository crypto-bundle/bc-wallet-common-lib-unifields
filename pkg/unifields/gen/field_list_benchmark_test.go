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

// BenchmarkNewFieldList measures constructor allocation overhead.
func BenchmarkNewFieldList(b *testing.B) {
	b.ReportAllocs()
	for range b.N {
		_ = gen.NewFieldList()
	}
}

// BenchmarkListAdd measures single-element add throughput.
func BenchmarkListAdd(b *testing.B) {
	fld := gen.Int(42)
	list := gen.NewFieldList()
	b.ReportAllocs()
	for range b.N {
		list.Add(fld)
	}
}

// BenchmarkListAddAll measures bulk add throughput.
func BenchmarkListAddAll(b *testing.B) {
	fields := make([]gen.Field, 100)
	for i := range fields {
		fields[i] = gen.Int(i)
	}

	list := gen.NewFieldList()
	b.ReportAllocs()
	for range b.N {
		list.AddAll(fields)
	}
}

// BenchmarkListMerge measures merge throughput.
func BenchmarkListMerge(b *testing.B) {
	src := gen.NewFieldList()
	for i := range 100 {
		src.Add(gen.Int(i))
	}

	dst := gen.NewFieldList()
	b.ReportAllocs()
	for range b.N {
		dst.Merge(src)
	}
}

// BenchmarkListGetAfter measures tail-slice read throughput.
func BenchmarkListGetAfter(b *testing.B) {
	list := gen.NewFieldList()
	for i := range 100 {
		list.Add(gen.Int(i))
	}

	b.ReportAllocs()
	for range b.N {
		_ = list.GetAfter(50)
	}
}

// BenchmarkListItems measures full-slice read throughput.
func BenchmarkListItems(b *testing.B) {
	list := gen.NewFieldList()
	for i := range 100 {
		list.Add(gen.Int(i))
	}

	b.ReportAllocs()
	for range b.N {
		_ = list.Items()
	}
}

// BenchmarkListRemoveAfter measures tail-truncation throughput.
func BenchmarkListRemoveAfter(b *testing.B) {
	list := gen.NewFieldList()
	for i := range 100 {
		list.Add(gen.Int(i))
	}

	b.ReportAllocs()
	for range b.N {
		list.RemoveAfter(50)
	}
}

// BenchmarkListClear measures clear throughput.
func BenchmarkListClear(b *testing.B) {
	list := gen.NewFieldList()
	for i := range 100 {
		list.Add(gen.Int(i))
	}

	b.ReportAllocs()
	for range b.N {
		list.Clear()
	}
}
