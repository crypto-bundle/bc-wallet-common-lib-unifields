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

package unifielder_test

import (
	"testing"

	unifielder "github.com/crypto-bundle/bc-wallet-common-lib-unifields/pkg/unifields/unifielder"
	"github.com/crypto-bundle/bc-wallet-common-lib-unifields/pkg/unifields/val"
)

// BenchmarkNewUnifielderList measures constructor allocation overhead.
func BenchmarkNewUnifielderList(b *testing.B) {
	b.ReportAllocs()
	for range b.N {
		_ = unifielder.NewUnifielderList()
	}
}

// BenchmarkUnifielderListAddSingle measures single-element add throughput.
func BenchmarkUnifielderListAddSingle(b *testing.B) {
	b.ReportAllocs()
	fld := val.String("value")
	for range b.N {
		list := unifielder.NewUnifielderList()
		list.Add(fld)
	}
}

// BenchmarkUnifielderListAddAll10 measures bulk add of 10 elements.
func BenchmarkUnifielderListAddAll10(b *testing.B) {
	b.ReportAllocs()
	items := []unifielder.Unifielder{
		val.String("1"), val.Int(2), val.String("3"),
		val.Int(4), val.String("5"), val.Uint(6),
		val.Uint64(7), val.Float32(8.1), val.Float64(9.9),
		val.String("last"),
	}
	for range b.N {
		list := unifielder.NewUnifielderList()
		list.AddAll(items)
	}
}

// BenchmarkUnifielderListAddAll1000 measures bulk add of 1000 elements.
func BenchmarkUnifielderListAddAll1000(b *testing.B) {
	b.ReportAllocs()
	items := make([]unifielder.Unifielder, 1000)
	for j := range 1000 {
		items[j] = val.String(string(rune(j)))
	}
	for range b.N {
		list := unifielder.NewUnifielderList()
		list.AddAll(items)
	}
}

// BenchmarkUnifielderListAddAllWithClbNilCallback measures bulk add with a nil callback.
func BenchmarkUnifielderListAddAllWithClbNilCallback(b *testing.B) {
	b.ReportAllocs()
	items := make([]unifielder.Unifielder, 500)
	for i := range items {
		items[i] = val.Int(i)
	}
	b.ResetTimer()
	for range b.N {
		list := unifielder.NewUnifielderList()
		if err := list.AddAllWithClb(items, nil); err != nil {
			b.Fatal(err)
		}
		_ = list.Len()
	}
}

// BenchmarkUnifielderListAddAllWithClbFunctional measures bulk add with a functional callback.
func BenchmarkUnifielderListAddAllWithClbFunctional(b *testing.B) {
	b.ReportAllocs()
	items := make([]unifielder.Unifielder, 500)
	for i := range items {
		items[i] = val.Int(i)
	}
	b.ResetTimer()
	for range b.N {
		list := unifielder.NewUnifielderList()
		if err := list.AddAllWithClb(items, func(field unifielder.Unifielder) error { return nil }); err != nil {
			b.Fatal(err)
		}
		_ = list.Len()
	}
}

// BenchmarkUnifielderListMergeTwoMediumLists measures merging two 50-element lists.
func BenchmarkUnifielderListMergeTwoMediumLists(b *testing.B) {
	b.ReportAllocs()
	srcA := newUnifielderListValue(50, "a")
	srcB := newUnifielderListValue(50, "b")
	b.ResetTimer()
	for range b.N {
		dst := unifielder.NewUnifielderList()
		dst.Merge(srcA)
		dst.Merge(srcB)
		_ = dst.Len()
	}
}

// BenchmarkUnifielderListMergeWithClbNilCallback measures merge with a nil callback.
func BenchmarkUnifielderListMergeWithClbNilCallback(b *testing.B) {
	b.ReportAllocs()
	srcA := newUnifielderListValue(100, "a")
	srcB := newUnifielderListValue(100, "b")
	b.ResetTimer()
	for range b.N {
		dst := unifielder.NewUnifielderList()
		if err := dst.MergeWithClb(srcA, nil); err != nil {
			b.Fatal(err)
		}
		if err := dst.MergeWithClb(srcB, nil); err != nil {
			b.Fatal(err)
		}
		_ = dst.Len()
	}
}

// BenchmarkUnifielderListMergeWithClbFunctional measures merge with a functional callback.
func BenchmarkUnifielderListMergeWithClbFunctional(b *testing.B) {
	b.ReportAllocs()
	srcA := newUnifielderListValue(100, "a")
	srcB := newUnifielderListValue(100, "b")
	b.ResetTimer()
	for range b.N {
		dst := unifielder.NewUnifielderList()
		if err := dst.MergeWithClb(srcA, func(field unifielder.Unifielder) error { return nil }); err != nil {
			b.Fatal(err)
		}
		if err := dst.MergeWithClb(srcB, func(field unifielder.Unifielder) error { return nil }); err != nil {
			b.Fatal(err)
		}
		_ = dst.Len()
	}
}

// BenchmarkUnifielderListGetAfterHalfSlice measures tail snapshot retrieval.
func BenchmarkUnifielderListGetAfterHalfSlice(b *testing.B) {
	b.ReportAllocs()
	list := newUnifielderListValue(100, "m")
	half := list.Len() / 2
	for range b.N {
		result := list.GetAfter(uint(half))
		_ = len(result)
	}
}

// BenchmarkUnifielderListRemoveAfterTailDrop measures tail truncation.
func BenchmarkUnifielderListRemoveAfterTailDrop(b *testing.B) {
	b.ReportAllocs()
	const size = 100
	splitIdx := size / 2
	for range b.N {
		tmp := newUnifielderListValue(size, "o")
		tmp.RemoveAfter(uint(splitIdx))
	}
}

// BenchmarkUnifielderListRemoveBeforeHeadDrop measures head truncation.
func BenchmarkUnifielderListRemoveBeforeHeadDrop(b *testing.B) {
	b.ReportAllocs()
	const size = 100
	splitIdx := size / 2
	for range b.N {
		tmp := newUnifielderListValue(size, "q")
		tmp.RemoveBefore(uint(splitIdx))
	}
}

// BenchmarkUnifielderListItemsSnapshot measures full snapshot retrieval.
func BenchmarkUnifielderListItemsSnapshot(b *testing.B) {
	b.ReportAllocs()
	list := newUnifielderListValue(100, "s")
	for range b.N {
		result := list.Items()
		_ = len(result)
	}
}

// BenchmarkUnifielderListClearFastReset measures list reset after bulk fill.
func BenchmarkUnifielderListClearFastReset(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for range b.N {
		list := unifielder.NewUnifielderList()
		for i := range 200 {
			list.Add(val.Int(i))
		}
		list.Clear()
	}
}

// newUnifielderListValue creates a UnifielderList with count string elements using the given prefix.
func newUnifielderListValue(count int, prefix string) *unifielder.UnifielderList {
	list := unifielder.NewUnifielderList()
	for range count {
		list.Add(val.String(prefix))
	}

	return list
}
