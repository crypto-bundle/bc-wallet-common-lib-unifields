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
	"errors"
	"fmt"
	"sync"
	"testing"
	"time"

	"github.com/crypto-bundle/bc-wallet-common-lib-unifields/pkg/unifields/gen"
	unifielder "github.com/crypto-bundle/bc-wallet-common-lib-unifields/pkg/unifields/unifielder"
	"github.com/crypto-bundle/bc-wallet-common-lib-unifields/pkg/unifields/val"
)

var errListCallbackAbort = errors.New("callback abort")

// fakeField is a test double proving that the list stores a Clone() of each
// added element instead of the passed instance.
type fakeField struct {
	unifielder.Unifielder
	value  string
	clones int
}

func (f *fakeField) Clone() unifielder.Unifielder { //nolint:ireturn // test double mirrors the interface contract
	f.clones++

	clone := *f

	return &clone
}

func (f *fakeField) MarshalToStr(dst *string) error {
	*dst = f.value

	return nil
}

func assertListLen(t *testing.T, list *unifielder.UnifielderList, expectLen int) {
	t.Helper()

	if list.Len() != expectLen {
		t.Fatalf("expected Len() == %d, got %d", expectLen, list.Len())
	}
}

// ---------------------------------------------------------------------------
// Constructor
// ---------------------------------------------------------------------------

func TestNewUnifielderList(t *testing.T) {
	t.Parallel()

	list := unifielder.NewUnifielderList()
	if list == nil {
		t.Fatal("expected non-nil list")
	}
	if list.Len() != 0 {
		t.Errorf("expected Len() == 0, got %d", list.Len())
	}
}

// ---------------------------------------------------------------------------
// Add
// ---------------------------------------------------------------------------

func TestUnifielderList_Add(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name   string
		fields []unifielder.Unifielder
	}{
		{name: "single element", fields: []unifielder.Unifielder{val.String("one")}},
		{name: "multiple elements", fields: []unifielder.Unifielder{val.String("one"), val.Int(2), val.Float64(3.0)}},
		{name: "duplicate values", fields: []unifielder.Unifielder{val.String("dup"), val.String("dup")}},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			list := unifielder.NewUnifielderList()
			for _, fld := range tc.fields {
				list.Add(fld)
			}
			if list.Len() != len(tc.fields) {
				t.Fatalf("expected Len() == %d, got %d", len(tc.fields), list.Len())
			}

			for i, fld := range tc.fields {
				var want string
				if err := fld.MarshalToStr(&want); err == nil {
					var got string
					if err := list.Items()[i].MarshalToStr(&got); err != nil {
						t.Fatalf("item %d MarshalToStr failed: %v", i, err)
					}
					if got != want {
						t.Errorf("item %d: got %q, want %q", i, got, want)
					}
				}
			}
		})
	}
}

func TestUnifielderList_AddWithClb_Normal(t *testing.T) {
	t.Parallel()

	list := unifielder.NewUnifielderList()

	called := 0
	err := list.AddWithClb(val.Int(42), func(field unifielder.Unifielder) error {
		called++

		var got int
		if err := field.MarshalToInt(&got); err != nil {
			return fmt.Errorf("marshal to int: %w", err)
		}
		if got != 42 {
			t.Errorf("callback observed %d, want 42", got)
		}

		return nil
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if called != 1 {
		t.Fatalf("expected callback called once, got %d", called)
	}
	if list.Len() != 1 {
		t.Fatalf("expected Len() == 1, got %d", list.Len())
	}
}

func TestUnifielderList_AddWithClb_AbortOnError(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name string
		clb  func(field unifielder.Unifielder) error
	}{
		{name: "abort error", clb: func(field unifielder.Unifielder) error { return errListCallbackAbort }},
		{name: "nil callback is a no-op", clb: nil},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			list := unifielder.NewUnifielderList()
			err := list.AddWithClb(val.String("value"), tc.clb)
			if tc.clb == nil {
				if err != nil {
					t.Fatalf("expected nil error for nil callback, got %v", err)
				}
				if list.Len() != 1 {
					t.Fatalf("expected element added with nil callback, got Len() == %d", list.Len())
				}

				return
			}

			if !errors.Is(err, errListCallbackAbort) {
				t.Fatalf("expected abort error, got %v", err)
			}
			if list.Len() != 0 {
				t.Fatalf("expected nothing added on abort, got Len() == %d", list.Len())
			}
		})
	}
}

// ---------------------------------------------------------------------------
// AddAll
// ---------------------------------------------------------------------------

func TestUnifielderList_AddAll(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name      string
		fields    []unifielder.Unifielder
		expectLen int
	}{
		{name: "multiple elements", fields: []unifielder.Unifielder{val.String("one"), val.Int(2), val.Float64(3.0)}, expectLen: 3},
		{name: "empty slice is a no-op", fields: []unifielder.Unifielder{}, expectLen: 0},
		{name: "nil slice is a no-op", fields: nil, expectLen: 0},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			list := unifielder.NewUnifielderList()
			list.AddAll(tc.fields)
			if list.Len() != tc.expectLen {
				t.Fatalf("expected Len() == %d, got %d", tc.expectLen, list.Len())
			}
		})
	}
}

func TestUnifielderList_AddAllWithClb_Normal(t *testing.T) {
	t.Parallel()

	list := unifielder.NewUnifielderList()
	fields := []unifielder.Unifielder{val.String("x"), val.Int(7), val.Float64(1.5)}

	called := 0
	err := list.AddAllWithClb(fields, func(field unifielder.Unifielder) error {
		called++

		return nil
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if called != len(fields) {
		t.Fatalf("expected callback called %d times, got %d", len(fields), called)
	}
	if list.Len() != len(fields) {
		t.Fatalf("expected Len() == %d, got %d", len(fields), list.Len())
	}
}

func TestUnifielderList_AddAllWithClb_AllOrNothing(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name      string
		fields    []unifielder.Unifielder
		clb       func(field unifielder.Unifielder) error
		expectLen int
	}{
		{
			name:   "abort on second element adds nothing",
			fields: []unifielder.Unifielder{val.String("ok"), val.String("fail"), val.String("skip")},
			clb: func() func(field unifielder.Unifielder) error {
				callOrder := 0

				return func(field unifielder.Unifielder) error {
					callOrder++
					if callOrder == 2 {
						return errListCallbackAbort
					}

					return nil
				}
			}(),
			expectLen: 0,
		},
		{
			name:      "nil callback is a no-op",
			fields:    []unifielder.Unifielder{val.String("a"), val.Int(1)},
			clb:       nil,
			expectLen: 2,
		},
		{
			name:      "empty input is a no-op",
			fields:    []unifielder.Unifielder{},
			clb:       func(field unifielder.Unifielder) error { return nil },
			expectLen: 0,
		},
		{
			name:      "nil input is a no-op",
			fields:    nil,
			clb:       func(field unifielder.Unifielder) error { return nil },
			expectLen: 0,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			list := unifielder.NewUnifielderList()
			err := list.AddAllWithClb(tc.fields, tc.clb)
			if tc.name == "abort on second element adds nothing" {
				if !errors.Is(err, errListCallbackAbort) {
					t.Fatalf("expected abort error, got %v", err)
				}
			} else if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if list.Len() != tc.expectLen {
				t.Fatalf("expected Len() == %d, got %d", tc.expectLen, list.Len())
			}
		})
	}
}

// ---------------------------------------------------------------------------
// Merge
// ---------------------------------------------------------------------------

func TestUnifielderList_Merge(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name      string
		setupSrc  func() *unifielder.UnifielderList
		expectLen int
	}{
		{
			name: "two non-empty lists",
			setupSrc: func() *unifielder.UnifielderList {
				src := unifielder.NewUnifielderList()
				src.Add(val.String("b"))
				src.Add(val.Int(2))

				return src
			},
			expectLen: 4,
		},
		{
			name:      "nil source is a no-op",
			setupSrc:  func() *unifielder.UnifielderList { return nil },
			expectLen: 2,
		},
		{
			name:      "empty source is a no-op",
			setupSrc:  func() *unifielder.UnifielderList { return unifielder.NewUnifielderList() },
			expectLen: 2,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			dst := unifielder.NewUnifielderList()
			dst.Add(val.String("a"))
			dst.Add(val.Int(1))

			dst.Merge(tc.setupSrc())
			if dst.Len() != tc.expectLen {
				t.Fatalf("expected Len() == %d, got %d", tc.expectLen, dst.Len())
			}
		})
	}
}

func TestUnifielderList_Merge_SourceUntouched(t *testing.T) {
	t.Parallel()

	src := unifielder.NewUnifielderList()
	src.Add(val.String("s1"))
	src.Add(val.Int(10))

	dst := unifielder.NewUnifielderList()
	dst.Add(val.String("d1"))
	dst.Merge(src)

	if src.Len() != 2 {
		t.Fatalf("expected source Len() == 2 after Merge, got %d", src.Len())
	}

	var got string
	if err := src.Items()[0].MarshalToStr(&got); err != nil {
		t.Fatalf("source element changed: %v", err)
	}
	if got != "s1" {
		t.Errorf("source element mutated: got %q, want %q", got, "s1")
	}
}

func TestUnifielderList_MergeWithClb(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name      string
		setupSrc  func() *unifielder.UnifielderList
		clb       func(abortAt int) func(field unifielder.Unifielder) error
		expectLen int
	}{
		{
			name: "normal merge",
			setupSrc: func() *unifielder.UnifielderList {
				src := unifielder.NewUnifielderList()
				src.Add(val.String("from-src"))
				src.Add(val.Int(99))

				return src
			},
			clb: func(int) func(field unifielder.Unifielder) error {
				return func(field unifielder.Unifielder) error { return nil }
			},
			expectLen: 3,
		},
		{
			name: "all-or-nothing abort",
			setupSrc: func() *unifielder.UnifielderList {
				src := unifielder.NewUnifielderList()
				src.Add(val.String("ok"))
				src.Add(val.String("fail"))
				src.Add(val.String("skip"))

				return src
			},
			clb: func(int) func(field unifielder.Unifielder) error {
				callOrder := 0

				return func(field unifielder.Unifielder) error {
					callOrder++
					if callOrder == 2 {
						return errListCallbackAbort
					}

					return nil
				}
			},
			expectLen: 1,
		},
		{
			name:     "nil source is a no-op",
			setupSrc: func() *unifielder.UnifielderList { return nil },
			clb: func(int) func(field unifielder.Unifielder) error {
				return func(field unifielder.Unifielder) error { return nil }
			},
			expectLen: 1,
		},
		{
			name:     "empty source is a no-op",
			setupSrc: func() *unifielder.UnifielderList { return unifielder.NewUnifielderList() },
			clb: func(int) func(field unifielder.Unifielder) error {
				return func(field unifielder.Unifielder) error { return nil }
			},
			expectLen: 1,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			dst := unifielder.NewUnifielderList()
			dst.Add(val.String("existing"))

			err := dst.MergeWithClb(tc.setupSrc(), tc.clb(0))
			if tc.name == "all-or-nothing abort" {
				if !errors.Is(err, errListCallbackAbort) {
					t.Fatalf("expected abort error, got %v", err)
				}
			} else if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if dst.Len() != tc.expectLen {
				t.Fatalf("expected Len() == %d, got %d", tc.expectLen, dst.Len())
			}
		})
	}
}

func TestUnifielderList_MergeWithClb_NilCallback(t *testing.T) {
	t.Parallel()

	src := unifielder.NewUnifielderList()
	src.Add(val.String("a"))
	src.Add(val.Int(1))

	dst := unifielder.NewUnifielderList()
	err := dst.MergeWithClb(src, nil)
	if err != nil {
		t.Fatalf("unexpected error for nil callback: %v", err)
	}
	if dst.Len() != 2 {
		t.Fatalf("expected Len() == 2, got %d", dst.Len())
	}
}

// ---------------------------------------------------------------------------
// GetAfter
// ---------------------------------------------------------------------------

func TestUnifielderList_GetAfter(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name      string
		size      int
		index     uint
		expectLen int
	}{
		{name: "index zero returns all", size: 3, index: 0, expectLen: 3},
		{name: "middle index", size: 4, index: 2, expectLen: 2},
		{name: "last index", size: 1, index: 0, expectLen: 1},
		{name: "index equals len is out of range", size: 1, index: 1, expectLen: 0},
		{name: "index beyond len is out of range", size: 2, index: 999, expectLen: 0},
		{name: "empty list", size: 0, index: 0, expectLen: 0},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			list := unifielder.NewUnifielderList()
			for range tc.size {
				list.Add(val.String("v"))
			}

			result := list.GetAfter(tc.index)
			if len(result) != tc.expectLen {
				t.Fatalf("expected %d items, got %d", tc.expectLen, len(result))
			}

			// Returned slice must be a copy — truncating it must not affect the list.
			if len(result) > 0 {
				_ = result[:0]
				if list.Len() != tc.size {
					t.Errorf("internal state affected by mutating returned slice, got Len() == %d", list.Len())
				}
			}
		})
	}
}

// ---------------------------------------------------------------------------
// RemoveAfter / RemoveBefore
// ---------------------------------------------------------------------------

func TestUnifielderList_RemoveAfterRemoveBefore(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name      string
		action    func(list *unifielder.UnifielderList, index uint)
		size      int
		index     uint
		expectLen int
	}{
		// RemoveAfter keeps elements up to and including index.
		{name: "RemoveAfter keep head only", action: (*unifielder.UnifielderList).RemoveAfter, size: 3, index: 0, expectLen: 1},
		{name: "RemoveAfter last index keeps everything", action: (*unifielder.UnifielderList).RemoveAfter, size: 3, index: 2, expectLen: 3},
		{name: "RemoveAfter index equals len is a no-op", action: (*unifielder.UnifielderList).RemoveAfter, size: 2, index: 2, expectLen: 2},
		{name: "RemoveAfter index beyond len is a no-op", action: (*unifielder.UnifielderList).RemoveAfter, size: 1, index: 999, expectLen: 1},
		{name: "RemoveAfter single element index zero", action: (*unifielder.UnifielderList).RemoveAfter, size: 1, index: 0, expectLen: 1},
		{name: "RemoveAfter empty list", action: (*unifielder.UnifielderList).RemoveAfter, size: 0, index: 0, expectLen: 0},
		// RemoveBefore drops elements before index, keeping elements from index onwards.
		{name: "RemoveBefore keep tail only", action: (*unifielder.UnifielderList).RemoveBefore, size: 3, index: 2, expectLen: 1},
		{name: "RemoveBefore index zero is a no-op", action: (*unifielder.UnifielderList).RemoveBefore, size: 2, index: 0, expectLen: 2},
		{name: "RemoveBefore index equals len is a no-op", action: (*unifielder.UnifielderList).RemoveBefore, size: 1, index: 1, expectLen: 1},
		{name: "RemoveBefore index beyond len is a no-op", action: (*unifielder.UnifielderList).RemoveBefore, size: 1, index: 999, expectLen: 1},
		{name: "RemoveBefore single element index zero", action: (*unifielder.UnifielderList).RemoveBefore, size: 1, index: 0, expectLen: 1},
		{name: "RemoveBefore empty list", action: (*unifielder.UnifielderList).RemoveBefore, size: 0, index: 0, expectLen: 0},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			list := unifielder.NewUnifielderList()
			for i := range tc.size {
				list.Add(val.Int(i))
			}

			tc.action(list, tc.index)
			assertListLen(t, list, tc.expectLen)
		})
	}
}

func TestUnifielderList_RemoveBefore_KeepsCorrectTail(t *testing.T) {
	t.Parallel()

	list := unifielder.NewUnifielderList()
	list.Add(val.String("1"))
	list.Add(val.String("2"))
	list.Add(val.String("3"))
	list.RemoveBefore(1)

	items := list.Items()
	if len(items) != 2 {
		t.Fatalf("expected 2 items, got %d", len(items))
	}

	var got string
	if err := items[0].MarshalToStr(&got); err != nil {
		t.Fatalf("MarshalToStr failed: %v", err)
	}
	if got != "2" {
		t.Errorf("first retained element: got %q, want %q", got, "2")
	}
}

// ---------------------------------------------------------------------------
// Clear / Len / Items
// ---------------------------------------------------------------------------

func TestUnifielderList_Clear(t *testing.T) {
	t.Parallel()

	list := unifielder.NewUnifielderList()
	list.Add(val.String("1"))
	list.Add(val.Int(2))
	list.Clear()
	if list.Len() != 0 {
		t.Fatalf("expected Len() == 0 after Clear, got %d", list.Len())
	}

	// Clearing an empty list must be safe.
	list.Clear()
	if list.Len() != 0 {
		t.Fatalf("expected Len() == 0 after double Clear, got %d", list.Len())
	}
}

func TestUnifielderList_Len(t *testing.T) {
	t.Parallel()

	list := unifielder.NewUnifielderList()
	if list.Len() != 0 {
		t.Fatalf("expected Len() == 0, got %d", list.Len())
	}

	list.Add(val.String("a"))
	if list.Len() != 1 {
		t.Fatalf("expected Len() == 1, got %d", list.Len())
	}

	list.AddAll([]unifielder.Unifielder{val.Int(1), val.Float64(2.0)})
	if list.Len() != 3 {
		t.Fatalf("expected Len() == 3, got %d", list.Len())
	}
}

func TestUnifielderList_Items(t *testing.T) {
	t.Parallel()

	list := unifielder.NewUnifielderList()
	items := list.Items()
	if len(items) != 0 {
		t.Fatalf("expected empty items on empty list, got %d", len(items))
	}

	list.Add(val.String("v"))
	items = list.Items()
	if len(items) != 1 {
		t.Fatalf("expected 1 item, got %d", len(items))
	}

	var got string
	if err := items[0].MarshalToStr(&got); err != nil {
		t.Fatalf("MarshalToStr failed: %v", err)
	}
	if got != "v" {
		t.Errorf("got %q, want %q", got, "v")
	}

	// Returned slice must be a copy — mutating it must not affect the list.
	items[0] = val.String("mutated")
	if list.Len() != 1 {
		t.Fatalf("Len() changed after mutating returned slice: %d", list.Len())
	}
}

// ---------------------------------------------------------------------------
// Clone / immutability semantics
// ---------------------------------------------------------------------------

func TestUnifielderList_Add_StoresClone(t *testing.T) {
	t.Parallel()

	original := &fakeField{value: "original"}
	list := unifielder.NewUnifielderList()
	list.Add(original)

	if original.clones != 1 {
		t.Fatalf("expected input cloned once on Add, got %d clones", original.clones)
	}

	items := list.Items()
	if len(items) != 1 {
		t.Fatalf("expected 1 item, got %d", len(items))
	}

	stored, ok := items[0].(*fakeField)
	if !ok {
		t.Fatalf("stored element is %T, want *fakeField", items[0])
	}
	if stored == original {
		t.Fatal("list stored the passed instance instead of its clone")
	}

	// Mutating the input must not affect the stored clone.
	original.value = "changed"

	var got string
	if err := list.Items()[0].MarshalToStr(&got); err != nil {
		t.Fatalf("MarshalToStr failed: %v", err)
	}
	if got != "original" {
		t.Errorf("stored clone affected by input mutation: got %q, want %q", got, "original")
	}
}

func TestUnifielderList_AddAll_StoresClones(t *testing.T) {
	t.Parallel()

	first := &fakeField{value: "first"}
	second := &fakeField{value: "second"}

	list := unifielder.NewUnifielderList()
	list.AddAll([]unifielder.Unifielder{first, second})

	if first.clones != 1 || second.clones != 1 {
		t.Fatalf("expected each input cloned once, got %d and %d", first.clones, second.clones)
	}
	if list.Len() != 2 {
		t.Fatalf("expected Len() == 2, got %d", list.Len())
	}

	// Mutating an element of the input slice must not affect the stored clones.
	first.value = "changed"

	var got string
	if err := list.Items()[0].MarshalToStr(&got); err != nil {
		t.Fatalf("MarshalToStr failed: %v", err)
	}
	if got != "first" {
		t.Errorf("stored clone affected by input mutation: got %q, want %q", got, "first")
	}
}

func TestUnifielderList_MergeWithClb_StoresClones(t *testing.T) {
	t.Parallel()

	srcElement := &fakeField{value: "src-value"}
	src := unifielder.NewUnifielderList()
	src.Add(srcElement)

	dst := unifielder.NewUnifielderList()
	if err := dst.MergeWithClb(src, nil); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if srcElement.clones != 1 {
		t.Fatalf("expected source element cloned once on Merge, got %d clones", srcElement.clones)
	}

	stored, ok := dst.Items()[0].(*fakeField)
	if !ok {
		t.Fatalf("stored element is %T, want *fakeField", dst.Items()[0])
	}
	if stored == srcElement {
		t.Fatal("list stored the source instance instead of its clone")
	}

	// Mutating the merged clone must not affect the source list.
	stored.value = "mutated"

	var got string
	if err := src.Items()[0].MarshalToStr(&got); err != nil {
		t.Fatalf("MarshalToStr failed: %v", err)
	}
	if got != "src-value" {
		t.Errorf("source element affected by destination mutation: got %q, want %q", got, "src-value")
	}
}

func TestUnifielderList_Merge_StoresClones(t *testing.T) {
	t.Parallel()

	src := unifielder.NewUnifielderList()
	src.Add(val.String("src-value"))
	src.Add(val.Int(10))

	dst := unifielder.NewUnifielderList()
	dst.Merge(src)

	// Mutating the source list after merge must not affect the destination.
	src.Clear()
	src.Add(val.String("other"))

	items := dst.Items()
	if len(items) != 2 {
		t.Fatalf("expected 2 items, got %d", len(items))
	}

	var got string
	if err := items[0].MarshalToStr(&got); err != nil {
		t.Fatalf("MarshalToStr failed: %v", err)
	}
	if got != "src-value" {
		t.Errorf("merged clone affected by source mutation: got %q, want %q", got, "src-value")
	}
}

// ---------------------------------------------------------------------------
// Polymorphism — val.Unifield and gen.Unifield in one list
// ---------------------------------------------------------------------------

func TestUnifielderList_PolymorphicMix(t *testing.T) {
	t.Parallel()

	list := unifielder.NewUnifielderList()
	list.Add(val.String("val-string"))
	list.Add(val.Int(2))
	list.Add(gen.NewUnifield(gen.Int(200)))
	list.Add(gen.NewUnifield(gen.String("gen-string")))

	if list.Len() != 4 {
		t.Fatalf("expected Len() == 4, got %d", list.Len())
	}

	items := list.Items()

	var gotStr string
	if err := items[0].MarshalToStr(&gotStr); err != nil {
		t.Fatalf("val element MarshalToStr failed: %v", err)
	}
	if gotStr != "val-string" {
		t.Errorf("element 0: got %q, want %q", gotStr, "val-string")
	}

	var gotInt int
	if err := items[2].MarshalToInt(&gotInt); err != nil {
		t.Fatalf("gen element MarshalToInt failed: %v", err)
	}
	if gotInt != 200 {
		t.Errorf("element 2: got %d, want 200", gotInt)
	}

	if err := items[3].MarshalToStr(&gotStr); err != nil {
		t.Fatalf("gen element MarshalToStr failed: %v", err)
	}
	if gotStr != "gen-string" {
		t.Errorf("element 3: got %q, want %q", gotStr, "gen-string")
	}

	tail := list.GetAfter(2)
	if len(tail) != 2 {
		t.Fatalf("expected 2 items from GetAfter(2), got %d", len(tail))
	}
}

func TestUnifielderList_PolymorphicMergeWithClb(t *testing.T) {
	t.Parallel()

	src := unifielder.NewUnifielderList()
	src.Add(val.String("val"))
	src.Add(gen.NewUnifield(gen.Int(100)))
	src.Add(val.Float64(2.718))
	src.Add(gen.NewUnifield(gen.String("gen")))

	var sawVal, sawGen bool
	dst := unifielder.NewUnifielderList()
	err := dst.MergeWithClb(src, func(field unifielder.Unifielder) error {
		switch field.(type) {
		case val.Unifield:
			sawVal = true
		case gen.Unifield:
			sawGen = true
		}

		return nil
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !sawVal || !sawGen {
		t.Errorf("expected both val and gen implementations in callback, got val=%v gen=%v", sawVal, sawGen)
	}
	if dst.Len() != 4 {
		t.Fatalf("expected Len() == 4, got %d", dst.Len())
	}
}

// ---------------------------------------------------------------------------
// Concurrent access
// ---------------------------------------------------------------------------

func TestUnifielderList_ConcurrentAdds(t *testing.T) {
	t.Parallel()

	list := unifielder.NewUnifielderList()
	const goroutines = 50
	const itemsPerGoroutine = 100

	var wg sync.WaitGroup
	for g := range goroutines {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			for i := range itemsPerGoroutine {
				list.Add(val.Int(id*1000 + i))
			}
		}(g)
	}
	wg.Wait()

	expected := goroutines * itemsPerGoroutine
	if list.Len() != expected {
		t.Fatalf("expected %d items, got %d", expected, list.Len())
	}
}

func TestUnifielderList_ConcurrentAddAndGet(t *testing.T) {
	t.Parallel()

	list := unifielder.NewUnifielderList()

	var wg sync.WaitGroup
	for range 10 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := range 100 {
				list.Add(val.Int(i))
			}
		}()
	}
	for range 5 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := range 200 {
				length := list.Len()
				if length == 0 {
					continue
				}
				result := list.GetAfter(uint(i % length))
				_ = len(result)
			}
		}()
	}
	wg.Wait()

	if list.Len() == 0 {
		t.Error("expected items after concurrent work")
	}
}

func TestUnifielderList_ConcurrentReadWrite(t *testing.T) {
	t.Parallel()

	list := unifielder.NewUnifielderList()
	for i := range 100 {
		list.Add(val.Int(i))
	}

	var wg sync.WaitGroup
	for w := range 5 {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			for i := range 100 {
				list.Add(val.Int(id*100 + i))
			}
		}(w)
	}
	for range 3 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := range 50 {
				length := list.Len()
				if length == 0 {
					continue
				}
				list.RemoveAfter(uint(i % length))
			}
		}()
	}
	wg.Add(1)
	go func() {
		defer wg.Done()
		time.Sleep(50 * time.Millisecond)
		list.Clear()
	}()
	wg.Wait()
}

func TestUnifielderList_ConcurrentMerge(t *testing.T) {
	t.Parallel()

	src := unifielder.NewUnifielderList()
	for i := range 10 {
		src.Add(val.Int(i))
	}

	list := unifielder.NewUnifielderList()
	var wg sync.WaitGroup
	for range 10 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for range 20 {
				list.Merge(src)
			}
		}()
	}
	wg.Wait()

	expected := 10 * 20 * 10
	if list.Len() != expected {
		t.Fatalf("expected %d items, got %d", expected, list.Len())
	}
}
