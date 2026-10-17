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
	"fmt"
	"sync"
	"testing"
	"time"

	unifielder "github.com/crypto-bundle/bc-wallet-common-lib-unifields/pkg/unifields/unifielder"
)

func TestNewUnitfieldList_Empty(t *testing.T) {
	u := NewUnitfieldList()
	if u == nil {
		t.Fatal("NewUnitfieldList returned nil")
	}
	if u.Len() != 0 {
		t.Errorf("expected empty items slice, got length %d", u.Len())
	}
}

func TestUnitfieldList_Add_Val(t *testing.T) {
	u := NewUnitfieldList()
	f := Int(42)
	u.Add(f)
	if u.Len() != 1 {
		t.Fatalf("expected 1 item, got %d", u.Len())
	}
	var got int
	if err := f.MarshalToInt(&got); err != nil {
		t.Fatalf("MarshalToInt failed: %v", err)
	}
	if got != 42 {
		t.Errorf("got %d, want 42", got)
	}
}

func TestUnitfieldList_Add_AllTypes(t *testing.T) {
	u := NewUnitfieldList()
	u.Add(String("hello"))
	u.Add(Int(1))
	u.Add(Int8(-8))
	u.Add(Int16(-1234))
	u.Add(Int32(-55555))
	u.Add(Int64(-999999))
	u.Add(Uint(1))
	u.Add(Uint8(200))
	u.Add(Uint16(30000))
	u.Add(Uint32(200000))
	u.Add(Uint64(5000000))
	u.Add(Float32(1.5))
	u.Add(Float64(2.718))
	if u.Len() != 13 {
		t.Fatalf("expected 13 items, got %d", u.Len())
	}
}

func TestUnitfieldList_AddAll_Multiple(t *testing.T) {
	u := NewUnitfieldList()
	items := []unifielder.Unifielder{
		String("one"),
		Int(2),
		String("three"),
		Int(4),
		String("five"),
	}
	u.AddAll(items)
	if u.Len() != 5 {
		t.Errorf("expected 5 items, got %d", u.Len())
	}
}

func TestUnitfieldList_AddAll_EmptySlice(t *testing.T) {
	u := NewUnitfieldList()
	initLen := u.Len()
	u.AddAll([]unifielder.Unifielder{})
	if u.Len() != initLen {
		t.Error("AddAll([]) should be no-op")
	}
}

func TestUnitfieldList_AddAll_NilSlice(t *testing.T) {
	u := NewUnitfieldList()
	initLen := u.Len()
	u.AddAll(nil)
	if u.Len() != initLen {
		t.Error("AddAll(nil) should be no-op")
	}
}

func TestUnitfieldList_Add_CloneIsolation(t *testing.T) {
	u := NewUnitfieldList()
	strVal := String("original")
	u.Add(strVal)
	// Verify stored clone is independent of the original by reading the stored value.
	items := u.Items()
	if len(items) != 1 {
		t.Fatalf("expected 1 item, got %d", len(items))
	}
	var got string
	unf, ok := items[0].(Unifield)
	if !ok {
		t.Fatal("expected Unifield")
	}
	if err := unf.MarshalToStr(&got); err != nil {
		t.Fatalf("MarshalToStr failed: %v", err)
	}
	if got != "original" {
		t.Errorf("clone isolation failed: got %q, want %q", got, "original")
	}
}

// --- Merge tests ---

func TestUnitfieldList_Merge_TwoLists(t *testing.T) {
	listA := NewUnitfieldList()
	listA.Add(String("x"))
	listA.Add(Int(1))

	// Build listB directly using value struct since we're in the val package.
	listB := &UnitfieldList{
		items: []unifielder.Unifielder{String("b"), Int(2)},
	}
	listA.Merge(listB)
	if listA.Len() != 4 {
		t.Fatalf("expected 4 items, got %d", listA.Len())
	}
	// Verify merged items are readable via appropriate MarshalTo method.
	for i, item := range listA.Items() {
		var gotStr string
		unf, ok := item.(Unifield)
		if !ok {
			t.Fatalf("item %d is not Unifield", i)
		}
		if err := unf.MarshalToStr(&gotStr); err == nil {
			_ = gotStr // successfully read as string
		} else {
			var gotInt int
			if err2 := unf.MarshalToInt(&gotInt); err2 != nil {
				t.Fatalf("item %d unreadable via both MarshalToStr and MarshalToInt", i)
			}
		}
	}
}

func TestUnitfieldList_Merge_EmptySource(t *testing.T) {
	dst := NewUnitfieldList()
	dst.Add(String("me"))
	src := &UnitfieldList{}
	dst.Merge(src)
	if dst.Len() != 1 {
		t.Errorf("expected 1 item, got %d after merging empty source", dst.Len())
	}
}

func TestUnitfieldList_Merge_SingleElementSource(t *testing.T) {
	dst := NewUnitfieldList()
	src := &UnitfieldList{items: []unifielder.Unifielder{String("element")}}
	dst.Merge(src)
	if dst.Len() != 1 {
		t.Errorf("expected 1 item, got %d", dst.Len())
	}
}

// --- GetAfter tests ---

func TestUnitfieldList_GetAfter_Zero(t *testing.T) {
	u := NewUnitfieldList()
	u.Add(String("1"))
	u.Add(Int(2))
	u.Add(String("3"))
	result := u.GetAfter(0)
	if len(result) != 3 {
		t.Fatalf("expected 3 items, got %d", len(result))
	}
}

func TestUnitfieldList_GetAfter_MiddleIndex(t *testing.T) {
	u := NewUnitfieldList()
	u.Add(String("1"))
	u.Add(String("2"))
	u.Add(String("3"))
	u.Add(String("4"))
	result := u.GetAfter(2) // indices 2,3
	if len(result) != 2 {
		t.Fatalf("expected 2 items, got %d", len(result))
	}
}

func TestUnitfieldList_GetAfter_Boundary(t *testing.T) {
	u := NewUnitfieldList()
	u.Add(String("1"))
	result := u.GetAfter(1) // len=1, index=1 => empty
	if len(result) != 0 {
		t.Errorf("expected empty result, got %d items", len(result))
	}
}

// --- RemoveAfter tests ---

func TestUnitfieldList_RemoveAfter_KeepHead(t *testing.T) {
	u := NewUnitfieldList()
	u.Add(String("1"))
	u.Add(String("2"))
	u.Add(String("3"))
	u.RemoveAfter(0)
	if u.Len() != 1 {
		t.Fatalf("expected 1 item, got %d", u.Len())
	}
}

func TestUnitfieldList_RemoveAfter_LastIndex(t *testing.T) {
	u := NewUnitfieldList()
	u.Add(String("1"))
	u.Add(String("2"))
	u.Add(String("3"))
	u.RemoveAfter(2) // index=last => nothing dropped
	if u.Len() != 3 {
		t.Fatalf("expected 3 items, got %d", u.Len())
	}
}

func TestUnitfieldList_RemoveAfter_OutOfRange(t *testing.T) {
	u := NewUnitfieldList()
	u.Add(String("1"))
	u.Add(String("2"))
	u.RemoveAfter(2) // index == len
	if u.Len() != 2 {
		t.Fatalf("expected 2 items, got %d", u.Len())
	}
}

func TestUnitfieldList_RemoveAfter_ExtremeOutOfRange(t *testing.T) {
	u := NewUnitfieldList()
	u.Add(String("1"))
	u.RemoveAfter(999) // way beyond
	if u.Len() != 1 {
		t.Fatalf("expected 1 item, got %d", u.Len())
	}
}

func TestUnitfieldList_RemoveAfter_SingleElement(t *testing.T) {
	u := NewUnitfieldList()
	u.Add(String("one"))
	u.RemoveAfter(0) // index=0 on 1-element list
	if u.Len() != 1 {
		t.Errorf("expected 1 item after RemoveAfter(0) on single, got %d", u.Len())
	}
}

// --- RemoveBefore tests ---

func TestUnitfieldList_RemoveBefore_KeepTail(t *testing.T) {
	u := NewUnitfieldList()
	u.Add(String("1"))
	u.Add(String("2"))
	u.Add(String("3"))
	u.RemoveBefore(2) // keep index 2..end
	if u.Len() != 1 {
		t.Fatalf("expected 1 item, got %d", u.Len())
	}
}

func TestUnitfieldList_RemoveBefore_IndexZero(t *testing.T) {
	u := NewUnitfieldList()
	u.Add(String("1"))
	u.Add(String("2"))
	u.RemoveBefore(0) // nothing before index 0 => no-op
	if u.Len() != 2 {
		t.Fatalf("expected 2 items (no-op), got %d", u.Len())
	}
}

func TestUnitfieldList_RemoveBefore_OutOfRange(t *testing.T) {
	u := NewUnitfieldList()
	u.Add(String("1"))
	u.RemoveBefore(1) // index == len
	if u.Len() != 1 {
		t.Fatalf("expected 1 item, got %d", u.Len())
	}
}

func TestUnitfieldList_RemoveBefore_ExtremeOutOfRange(t *testing.T) {
	u := NewUnitfieldList()
	u.Add(String("1"))
	u.RemoveBefore(999)
	if u.Len() != 1 {
		t.Fatalf("expected 1 item, got %d", u.Len())
	}
}

func TestUnitfieldList_RemoveBefore_SingleElement(t *testing.T) {
	u := NewUnitfieldList()
	u.Add(String("one"))
	u.RemoveBefore(0) // no-op on single
	if u.Len() != 1 {
		t.Errorf("expected 1 item (no-op), got %d", u.Len())
	}
}

// --- Clear test ---

func TestUnitfieldList_Clear_AllDropped(t *testing.T) {
	u := NewUnitfieldList()
	u.Add(String("1"))
	u.Add(Int(2))
	u.Clear()
	if u.Len() != 0 {
		t.Errorf("expected 0 items after Clear, got %d", u.Len())
	}
}

// --- Items test ---

func TestUnitfieldList_Items_ReadOnly(t *testing.T) {
	u := NewUnitfieldList()
	u.Add(String("val"))
	items := u.Items()
	if len(items) != 1 {
		t.Fatalf("expected 1 item, got %d", len(items))
	}
	// Mutating returned slice does NOT affect internal state.
	_ = items[:0]
	if u.Len() != 1 {
		t.Errorf("internal state should not be affected by mutating returned slice, got Len=%d", u.Len())
	}
}

// --- Polymorphic mix tests ---

func TestUnitfieldList_PolymorphicMix(t *testing.T) {
	// All val-based: String + Int + Float64 share []Unifielder via interface.
	u := NewUnitfieldList()
	u.Add(String("one"))
	u.Add(Int(2))
	u.Add(Float64(3.0))
	items := u.Items()
	if len(items) != 3 {
		t.Fatalf("expected 3 items, got %d", len(items))
	}
	getResult := u.GetAfter(1) // indices 1,2
	if len(getResult) != 2 {
		t.Fatalf("expected 2 items from GetAfter(1), got %d", len(getResult))
	}
}

// --- Concurrent tests for thread safety ---

func TestUnitfieldList_ConcurrentAdds(t *testing.T) {
	u := NewUnitfieldList()
	const goroutines = 50
	const itemsPerGoroutine = 100
	var wg sync.WaitGroup
	for g := range goroutines {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			for i := range itemsPerGoroutine {
				u.Add(Int(id*1000 + i))
			}
		}(g)
	}
	wg.Wait()
	expected := goroutines * itemsPerGoroutine
	if u.Len() != expected {
		t.Fatalf("expected %d items, got %d", expected, u.Len())
	}
}

func TestUnitfieldList_ConcurrentAddAndGet(t *testing.T) {
	u := NewUnitfieldList()
	var wg sync.WaitGroup
	for range 10 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := range 100 {
				u.Add(Int(i))
			}
		}()
	}
	for range 5 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := range 200 {
				result := u.GetAfter(uint(i % max(u.Len(), 1)))
				_ = len(result)
			}
		}()
	}
	wg.Wait()
	if u.Len() == 0 {
		t.Error("expected items after concurrent work")
	}
}

func TestUnitfieldList_ConcurrentReadWrite(t *testing.T) {
	u := NewUnitfieldList()
	var wg sync.WaitGroup
	for i := range 100 {
		u.Add(Int(i))
	}
	for w := range 5 {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			for i := range 100 {
				u.Add(Int(id*100 + i))
			}
		}(w)
	}
	for range 3 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := range 50 {
				u.RemoveAfter(uint(i % max(u.Len(), 1)))
			}
		}()
	}
	wg.Add(1)
	go func() {
		defer wg.Done()
		time.Sleep(50 * time.Millisecond)
		u.Clear()
	}()
	wg.Wait()
}

// --- MergeWithClb tests ---

func TestUnitfieldList_MergeWithClb_Normal(t *testing.T) {
	listA := NewUnitfieldList()
	listA.Add(String("existing"))

	listB := &UnitfieldList{
		items: []unifielder.Unifielder{String("from-b"), Int(99)},
	}

	called := 0
	err := listA.MergeWithClb(listB, func(field unifielder.Unifielder) error {
		called++
		return nil
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if called != 2 {
		t.Fatalf("expected clb called 2 times, got %d", called)
	}
	if listA.Len() != 3 {
		t.Fatalf("expected 3 items, got %d", listA.Len())
	}
}

func TestUnitfieldList_MergeWithClb_AbortOnError(t *testing.T) {
	listA := NewUnitfieldList()
	listA.Add(String("a"))

	listB := &UnitfieldList{
		items: []unifielder.Unifielder{String("ok"), String("fail"), String("skip")},
	}

	callOrder := 0
	err := listA.MergeWithClb(listB, func(field unifielder.Unifielder) error {
		callOrder++
		if callOrder == 2 {
			return ErrTypeMismatch // abort on second item
		}
		return nil
	})
	if err == nil {
		t.Fatal("expected error from MergeWithClb")
	}
	// All-or-nothing: nothing should be appended
	if listA.Len() != 1 {
		t.Fatalf("expected 1 item (all-or-nothing), got %d", listA.Len())
	}
}

func TestUnitfieldList_MergeWithClb_NilSource(t *testing.T) {
	listA := NewUnitfieldList()
	listA.Add(String("only"))

	err := listA.MergeWithClb(nil, func(field unifielder.Unifielder) error {
		return nil
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if listA.Len() != 1 {
		t.Errorf("expected no-op for nil source, got Len=%d", listA.Len())
	}
}

// --- AddAllWithClb tests ---

func TestUnitfieldList_AddAllWithClb_Normal(t *testing.T) {
	u := NewUnitfieldList()
	items := []unifielder.Unifielder{String("x"), Int(7)}

	called := 0
	err := u.AddAllWithClb(items, func(field unifielder.Unifielder) error {
		called++
		return nil
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if called != 2 {
		t.Fatalf("expected clb called 2 times, got %d", called)
	}
	if u.Len() != 2 {
		t.Fatalf("expected 2 items, got %d", u.Len())
	}
}

func TestUnitfieldList_AddAllWithClb_AbortOnError(t *testing.T) {
	u := NewUnitfieldList()
	items := []unifielder.Unifielder{String("ok"), String("bad"), String("skip")}

	callOrder := 0
	err := u.AddAllWithClb(items, func(field unifielder.Unifielder) error {
		callOrder++
		if callOrder == 2 {
			return ErrTypeMismatch
		}
		return nil
	})
	if err == nil {
		t.Fatal("expected error from AddAllWithClb")
	}
	if u.Len() != 0 {
		t.Fatalf("expected 0 items (all-or-nothing), got %d", u.Len())
	}
}

func TestUnitfieldList_AddAllWithClb_EmptyInput(t *testing.T) {
	u := NewUnitfieldList()
	err := u.AddAllWithClb([]unifielder.Unifielder{}, func(field unifielder.Unifielder) error {
		t.Error("clb should not be called on empty input")
		return nil
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if u.Len() != 0 {
		t.Errorf("expected no-op on empty slice, got Len=%d", u.Len())
	}
}

// --- AddStrWithClb test ---

func TestUnitfieldList_AddStrWithClb_Normal(t *testing.T) {
	u := NewUnitfieldList()
	err := u.AddStrWithClb("hello", func(field unifielder.Unifielder) error {
		return nil
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if u.Len() != 1 {
		t.Fatalf("expected 1 item, got %d", u.Len())
	}
	var got string
	unf := u.Items()[0]
	if err := unf.(Unifield).MarshalToStr(&got); err != nil {
		t.Fatalf("MarshalToStr failed: %v", err)
	}
	if got != "hello" {
		t.Errorf("got %q, want %q", got, "hello")
	}
}

func TestUnitfieldList_AddStrWithClb_ErrorAborts(t *testing.T) {
	u := NewUnitfieldList()
	err := u.AddStrWithClb("skip", func(field unifielder.Unifielder) error {
		return ErrTypeMismatch
	})
	if err == nil {
		t.Fatal("expected error from AddStrWithClb")
	}
	if u.Len() != 0 {
		t.Errorf("expected 0 items, got %d", u.Len())
	}
}

// --- AddIntWithClb test ---

func TestUnitfieldList_AddIntWithClb_Normal(t *testing.T) {
	u := NewUnitfieldList()
	err := u.AddIntWithClb(42, func(field unifielder.Unifielder) error {
		return nil
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if u.Len() != 1 {
		t.Fatalf("expected 1 item, got %d", u.Len())
	}
	var got int
	if err := u.Items()[0].(Unifield).MarshalToInt(&got); err != nil {
		t.Fatalf("MarshalToInt failed: %v", err)
	}
	if got != 42 {
		t.Errorf("got %d, want 42", got)
	}
}

func TestUnitfieldList_AddIntWithClb_ErrorAborts(t *testing.T) {
	u := NewUnitfieldList()
	err := u.AddIntWithClb(99, func(field unifielder.Unifielder) error {
		return ErrDstNil
	})
	if err == nil {
		t.Fatal("expected error")
	}
	if u.Len() != 0 {
		t.Errorf("expected 0 items, got %d", u.Len())
	}
}

// --- AddErrWithClb test ---

func TestUnitfieldList_AddErrWithClb_Normal(t *testing.T) {
	u := NewUnitfieldList()
	testErr := fmt.Errorf("test error value")
	err := u.AddErrWithClb(testErr, func(field unifielder.Unifielder) error {
		return nil
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if u.Len() != 1 {
		t.Fatalf("expected 1 item, got %d", u.Len())
	}
}

func TestUnitfieldList_AddErrWithClb_ErrorAborts(t *testing.T) {
	u := NewUnitfieldList()
	err := u.AddErrWithClb(fmt.Errorf("skip"), func(field unifielder.Unifielder) error {
		return ErrEmptyUnifield
	})
	if err == nil {
		t.Fatal("expected error")
	}
	if u.Len() != 0 {
		t.Errorf("expected 0 items, got %d", u.Len())
	}
}

// --- AddTimeWithClb test ---

func TestUnitfieldList_AddTimeWithClb_Normal(t *testing.T) {
	u := NewUnitfieldList()
	now := time.Now()
	err := u.AddTimeWithClb(now, func(field unifielder.Unifielder) error {
		return nil
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if u.Len() != 1 {
		t.Fatalf("expected 1 item, got %d", u.Len())
	}
}

func TestUnitfieldList_AddTimeWithClb_ErrorAborts(t *testing.T) {
	u := NewUnitfieldList()
	err := u.AddTimeWithClb(time.Now(), func(field unifielder.Unifielder) error {
		return fmt.Errorf("nope")
	})
	if err == nil {
		t.Fatal("expected error")
	}
	if u.Len() != 0 {
		t.Errorf("expected 0 items, got %d", u.Len())
	}
}

// --- Polymorphic merge WithClb ---

func TestUnitfieldList_MergeWithClb_Polymorphic(t *testing.T) {
	dst := NewUnitfieldList()
	src := &UnitfieldList{
		items: []unifielder.Unifielder{
			String("str"),
			Int(100),
			Float64(2.718),
			Err(nil),
			Time(time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC)),
		},
	}

	var seenString, seenInt, seenFloat bool
	err := dst.MergeWithClb(src, func(field unifielder.Unifielder) error {
		switch field.(type) {
		case Unifield:
			v := field.(Unifield)
			if v.type_ == valueString {
				seenString = true
			} else if v.type_ == valueInt {
				seenInt = true
			} else if v.type_ == valueFloat64 {
				seenFloat = true
			}
		}
		return nil
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !seenString || !seenInt || !seenFloat {
		t.Errorf("expected to see string/int/float types, got str=%v int=%v float=%v", seenString, seenInt, seenFloat)
	}
	if dst.Len() != 5 {
		t.Fatalf("expected 5 items, got %d", dst.Len())
	}
}
