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
	"sync"
	"testing"

	"github.com/crypto-bundle/bc-wallet-common-lib-unifields/pkg/unifields/gen"
)

var errCallbackAbort = errors.New("callback abort")

func TestListAddAndLen(t *testing.T) {
	t.Parallel()

	list := gen.NewFieldList()
	if list.Len() != 0 {
		t.Fatalf("expected empty list, got len=%d", list.Len())
	}

	list.Add(gen.String("one"))
	list.Add(gen.Int(2))

	if list.Len() != 2 {
		t.Errorf("expected len=2, got %d", list.Len())
	}
}

func TestListAddAll(t *testing.T) {
	t.Parallel()

	list := gen.NewFieldList()
	list.AddAll([]gen.Field{gen.Int(1), gen.Int(2), gen.Int(3)})

	if list.Len() != 3 {
		t.Errorf("expected len=3, got %d", list.Len())
	}

	list.AddAll(nil)
	if list.Len() != 3 {
		t.Errorf("AddAll(nil) must be a no-op, got len=%d", list.Len())
	}
}

func TestListItemsReturnsCopy(t *testing.T) {
	t.Parallel()

	list := gen.NewFieldList()
	list.Add(gen.Int(1))
	list.Add(gen.Int(2))

	items := list.Items()
	if len(items) != 2 {
		t.Fatalf("expected 2 items, got %d", len(items))
	}

	// Mutating the returned slice must not affect the list.
	items[0] = gen.Int(99)

	var got int
	first := list.Items()[0]
	if err := first.MarshalToInt(&got); err != nil {
		t.Fatalf("MarshalToInt failed: %v", err)
	}

	if got != 1 {
		t.Errorf("got %d, want 1", got)
	}
}

func TestListAddAllWithClb(t *testing.T) {
	t.Parallel()

	list := gen.NewFieldList()

	calls := 0
	clb := func(field gen.Field) error {
		calls++

		return nil
	}

	err := list.AddAllWithClb([]gen.Field{gen.Int(1), gen.Int(2)}, clb)
	if err != nil {
		t.Fatalf("AddAllWithClb failed: %v", err)
	}

	if calls != 2 {
		t.Errorf("expected 2 callback calls, got %d", calls)
	}

	if list.Len() != 2 {
		t.Errorf("expected len=2, got %d", list.Len())
	}

	if err := list.AddAllWithClb(nil, clb); err != nil {
		t.Errorf("AddAllWithClb(nil) must be a no-op, got %v", err)
	}
}

func TestListAddAllWithClbAbort(t *testing.T) {
	t.Parallel()

	list := gen.NewFieldList()

	calls := 0
	clb := func(field gen.Field) error {
		calls++
		if calls == 2 {
			return errCallbackAbort
		}

		return nil
	}

	err := list.AddAllWithClb([]gen.Field{gen.Int(1), gen.Int(2), gen.Int(3)}, clb)
	if !errors.Is(err, errCallbackAbort) {
		t.Fatalf("expected errCallbackAbort, got %v", err)
	}

	// All-or-nothing: nothing appended.
	if list.Len() != 0 {
		t.Errorf("expected empty list after abort, got len=%d", list.Len())
	}
}

func TestListMerge(t *testing.T) {
	t.Parallel()

	src := gen.NewFieldList()
	src.Add(gen.String("one"))
	src.Add(gen.String("two"))

	dst := gen.NewFieldList()
	dst.Add(gen.Int(0))
	dst.Merge(src)

	if dst.Len() != 3 {
		t.Fatalf("expected len=3, got %d", dst.Len())
	}

	// Items of source must be cloned: clearing source must not affect dst.
	src.Clear()
	if dst.Len() != 3 {
		t.Errorf("expected len=3 after source clear, got %d", dst.Len())
	}

	dst.Merge(nil)
	if dst.Len() != 3 {
		t.Errorf("Merge(nil) must be a no-op, got len=%d", dst.Len())
	}
}

func TestListMergeWithClbAbort(t *testing.T) {
	t.Parallel()

	src := gen.NewFieldList()
	src.Add(gen.Int(1))
	src.Add(gen.Int(2))

	dst := gen.NewFieldList()

	clb := func(field gen.Field) error {
		return errCallbackAbort
	}

	err := dst.MergeWithClb(src, clb)
	if !errors.Is(err, errCallbackAbort) {
		t.Fatalf("expected errCallbackAbort, got %v", err)
	}

	if dst.Len() != 0 {
		t.Errorf("expected empty list after abort, got len=%d", dst.Len())
	}
}

func TestListGetAfter(t *testing.T) {
	t.Parallel()

	list := gen.NewFieldList()
	for i := range 5 {
		list.Add(gen.Int(i))
	}

	tail := list.GetAfter(2)
	if len(tail) != 3 {
		t.Fatalf("expected 3 items, got %d", len(tail))
	}

	var first int
	if err := tail[0].MarshalToInt(&first); err != nil {
		t.Fatalf("MarshalToInt failed: %v", err)
	}

	if first != 2 {
		t.Errorf("got %d, want 2", first)
	}

	if got := list.GetAfter(0); len(got) != 5 {
		t.Errorf("GetAfter(0): expected 5 items, got %d", len(got))
	}

	if got := list.GetAfter(5); got != nil {
		t.Errorf("GetAfter(out-of-range): expected nil, got %v", got)
	}
}

func TestListRemoveAfter(t *testing.T) {
	t.Parallel()

	list := gen.NewFieldList()
	for i := range 5 {
		list.Add(gen.Int(i))
	}

	list.RemoveAfter(2)
	if list.Len() != 3 {
		t.Fatalf("expected len=3, got %d", list.Len())
	}

	last := list.Items()[2]

	var got int
	if err := last.MarshalToInt(&got); err != nil {
		t.Fatalf("MarshalToInt failed: %v", err)
	}

	if got != 2 {
		t.Errorf("got %d, want 2", got)
	}

	// Out-of-range is a no-op.
	list.RemoveAfter(10)
	if list.Len() != 3 {
		t.Errorf("expected len=3 after out-of-range RemoveAfter, got %d", list.Len())
	}
}

func TestListRemoveBefore(t *testing.T) {
	t.Parallel()

	list := gen.NewFieldList()
	for i := range 5 {
		list.Add(gen.Int(i))
	}

	list.RemoveBefore(2)
	if list.Len() != 3 {
		t.Fatalf("expected len=3, got %d", list.Len())
	}

	first := list.Items()[0]

	var got int
	if err := first.MarshalToInt(&got); err != nil {
		t.Fatalf("MarshalToInt failed: %v", err)
	}

	if got != 2 {
		t.Errorf("got %d, want 2", got)
	}

	// Out-of-range is a no-op.
	list.RemoveBefore(0)
	if list.Len() != 3 {
		t.Errorf("expected len=3 after out-of-range RemoveBefore, got %d", list.Len())
	}
}

func TestListClear(t *testing.T) {
	t.Parallel()

	list := gen.NewFieldList()
	list.Add(gen.Int(1))
	list.Clear()

	if list.Len() != 0 {
		t.Errorf("expected empty list after Clear, got len=%d", list.Len())
	}
}

func TestListConcurrentAccess(t *testing.T) {
	t.Parallel()

	list := gen.NewFieldList()
	const goroutines = 8
	const addsPerGoroutine = 25

	var wg sync.WaitGroup
	wg.Add(goroutines)

	for range goroutines {
		go func() {
			defer wg.Done()

			for j := range addsPerGoroutine {
				list.Add(gen.Int(j))
				_ = list.Len()
				_ = list.Items()
			}
		}()
	}

	wg.Wait()

	if list.Len() != goroutines*addsPerGoroutine {
		t.Errorf("expected len=%d, got %d", goroutines*addsPerGoroutine, list.Len())
	}

	list.Clear()
	if list.Len() != 0 {
		t.Errorf("expected empty list after concurrent access, got len=%d", list.Len())
	}
}
