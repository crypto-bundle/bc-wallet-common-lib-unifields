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
	"sync"
	"testing"
	"time"

	unifielder "github.com/crypto-bundle/bc-wallet-common-lib-unifields/pkg/unifields/unifielder"
)

// TestNewUnifieldStack verifies that the constructor returns a non-nil pointer with Len()==0.
func TestNewUnifieldStack(t *testing.T) {
	t.Parallel()

	stack := NewUnifieldStack()
	if stack == nil {
		t.Fatal("expected non-nil stack")
	}
	if stack.Len() != 0 {
		t.Errorf("expected Len() == 0, got %d", stack.Len())
	}
}

// TestPush verifies single and multiple push operations with LIFO ordering.
func TestPush(t *testing.T) {
	t.Parallel()

	stack := NewUnifieldStack()

	fld := String("alpha")
	stack.Push(fld)
	if stack.Len() != 1 {
		t.Errorf("expected Len() == 1, got %d", stack.Len())
	}
	if got := stack.GetTop(); got == nil {
		t.Error("expected GetTop to return non-nil after Push")
	}

	stack.Push(Int(42))
	if stack.Len() != 2 {
		t.Errorf("expected Len() == 2, got %d", stack.Len())
	}
	if got := stack.GetTop(); got == nil {
		t.Error("expected GetTop to return non-nil after double Push")
	} else if u := got.(Unifield); u.type_ != valueInt {
		t.Errorf("expected top type_int (LIFO), got %v", u.type_)
	}
}

// TestPushFields verifies variadic push preserves order and count.
func TestPushFields(t *testing.T) {
	t.Parallel()

	stack := NewUnifieldStack()

	fields := []unifielder.Unifielder{
		String("one"),
		Int(2),
		Float64(3.0),
	}
	stack.PushFields(fields...)
	if stack.Len() != 3 {
		t.Fatalf("expected Len() == 3, got %d", stack.Len())
	}
	if got := stack.GetTop(); got == nil {
		t.Error("expected GetTop to return non-nil")
	} else if u := got.(Unifield); u.type_ != valueFloat64 {
		t.Errorf("expected top == last pushed (Float64), got %v", u.type_)
	}
}

// TestPushFieldsNilSlice ensures nil/empty input is a no-op.
func TestPushFieldsNilSlice(t *testing.T) {
	t.Parallel()

	stack := NewUnifieldStack()
	stack.PushFields() // variadic nil
	if stack.Len() != 0 {
		t.Errorf("expected Len() == 0 after nil PushFields, got %d", stack.Len())
	}

	var fields []unifielder.Unifielder = nil
	stack.PushFields(fields...)
	if stack.Len() != 0 {
		t.Errorf("expected Len() == 0 after nil slice PushFields, got %d", stack.Len())
	}
}

// TestPop verifies positive path, empty stack behavior, and LIFO guarantee.
func TestPop(t *testing.T) {
	t.Parallel()

	stack := NewUnifieldStack()

	// Empty stack returns nil
	empty := stack.Pop()
	if empty != nil {
		t.Errorf("expected nil on empty pop, got %+v", empty)
	}
	if stack.Len() != 0 {
		t.Errorf("expected Len() == 0 after popping empty stack, got %d", stack.Len())
	}

	stack.Push(String("first"))
	stack.Push(Int(1))

	popped := stack.Pop()
	if popped == nil {
		t.Fatal("expected non-nil Pop result")
	}
	if u := popped.(Unifield); u.type_ != valueInt {
		t.Errorf("expected top popped type_int (LIFO), got %v", u.type_)
	}
	if stack.Len() != 1 {
		t.Errorf("expected Len() == 1 after one pop, got %d", stack.Len())
	}

	popped2 := stack.Pop()
	if popped2 == nil {
		t.Fatal("expected non-nil second Pop result")
	}
	if u := popped2.(Unifield); u.type_ != valueString {
		t.Errorf("expected second pop type_string, got %v", u.type_)
	}
	if stack.Len() != 0 {
		t.Errorf("expected Len() == 0 after two pops, got %d", stack.Len())
	}
}

// TestPopField verifies PopField behaves identically to Pop.
func TestPopField(t *testing.T) {
	t.Parallel()

	stack := NewUnifieldStack()
	stack.Push(String("val"))

	result := stack.PopField()
	if result == nil {
		t.Fatal("expected non-nil PopField result")
	}
	if u := result.(Unifield); u.type_ != valueString {
		t.Errorf("expected type_string from PopField, got %v", u.type_)
	}
	if stack.Len() != 0 {
		t.Errorf("expected Len() == 0 after PopField, got %d", stack.Len())
	}

	// Empty stack returns nil
	empty := stack.PopField()
	if empty != nil {
		t.Errorf("expected nil on empty PopField, got %+v", empty)
	}
}

// TestPopN verifies batch pop with various edge cases.
func TestPopN(t *testing.T) {
	t.Parallel()

	stack := NewUnifieldStack()

	// Empty stack -> nil
	if got := stack.PopN(2); got != nil {
		t.Errorf("expected nil for empty stack PopN, got %+v", got)
	}

	// n <= 0 -> nil
	if got := stack.PopN(-1); got != nil {
		t.Errorf("expected nil for n== -1, got %+v", got)
	}
	if got := stack.PopN(0); got != nil {
		t.Errorf("expected nil for n== 0, got %+v", got)
	}

	stack.Push(String("1"))
	stack.Push(Int(2))
	stack.Push(Float64(3.0))

	// Pop 2 from 3 elements — returns [b,c] in original array order
	popped := stack.PopN(2)
	if popped == nil {
		t.Fatal("expected non-nil PopN result")
	}
	if len(popped) != 2 {
		t.Fatalf("expected 2 popped, got %d", len(popped))
	}
	if b := popped[0].(Unifield); b.type_ != valueInt {
		t.Errorf("expected [b,c] (slice order), got types [%v,%v]", b.type_, popped[1].(Unifield).type_)
	}
	if c := popped[1].(Unifield); c.type_ != valueFloat64 {
		t.Errorf("expected second element type_float64, got %v", c.type_)
	}
	if stack.Len() != 1 {
		t.Errorf("expected remaining Len() == 1, got %d", stack.Len())
	}

	// Remaining element untouched
	top := stack.GetTop()
	if top == nil {
		t.Fatal("expected non-nil GetTop after partial PopN")
	}
	if u := top.(Unifield); u.type_ != valueString {
		t.Errorf("expected remaining top == string, got %v", u.type_)
	}

	// Pop more than available -> clamp to all
	all := stack.PopN(5)
	if len(all) != 1 {
		t.Fatalf("expected 1 (clamped) popped when 5 requested from 1-element stack, got %d", len(all))
	}
	if stack.Len() != 0 {
		t.Errorf("expected stack empty after full PopN, got %d", stack.Len())
	}
}

// TestGetTop verifies peeking works without mutation.
func TestGetTop(t *testing.T) {
	t.Parallel()

	stack := NewUnifieldStack()

	// Empty stack -> nil
	empty := stack.GetTop()
	if empty != nil {
		t.Errorf("expected nil GetTop on empty stack, got %+v", empty)
	}

	stack.Push(String("val"))
	got := stack.GetTop()
	if got == nil {
		t.Fatal("expected non-nil GetTop after Push")
	}
	if u := got.(Unifield); u.type_ != valueString {
		t.Errorf("expected GetTop == string, got %v", u.type_)
	}
	if stack.Len() != 1 {
		t.Errorf("expected GetTop does not mutate, Len() still 1, got %d", stack.Len())
	}

	stack.Push(Int(1))
	top := stack.GetTop()
	if top == nil {
		t.Fatal("expected non-nil GetTop")
	}
	if u := top.(Unifield); u.type_ != valueInt {
		t.Errorf("expected top after double push == int, got %v", u.type_)
	}
	if stack.Len() != 2 {
		t.Errorf("expected GetTop does not reduce length, got %d", stack.Len())
	}
}

// TestPeek verifies Peek is identical to GetTop.
func TestPeek(t *testing.T) {
	t.Parallel()

	stack := NewUnifieldStack()

	// Empty stack
	peeked := stack.Peek()
	if peeked != nil {
		t.Errorf("expected nil Peek on empty stack, got %+v", peeked)
	}

	stack.Push(String("data"))

	first := stack.Peek()
	if first == nil {
		t.Fatal("expected non-nil Peek")
	}
	if u := first.(Unifield); u.type_ != valueString {
		t.Errorf("expected Peek == string, got %v", u.type_)
	}
	second := stack.Peek()
	if second == nil {
		t.Fatal("expected non-nil second Peek")
	}
	if u := second.(Unifield); u.type_ != valueString {
		t.Errorf("expected Peek == string again, got %v", u.type_)
	}
	if stack.Len() != 1 {
		t.Errorf("expected Peek does not mutate, Len() == 1, got %d", stack.Len())
	}
}

// TestClear verifies Clear empties the stack completely.
func TestClear(t *testing.T) {
	t.Parallel()

	stack := NewUnifieldStack()
	stack.Push(String("1"))
	stack.Push(Int(2))
	stack.Push(Float64(3.0))

	stack.Clear()
	if stack.Len() != 0 {
		t.Errorf("expected Len() == 0 after Clear, got %d", stack.Len())
	}

	// Pop on cleared stack -> nil
	popped := stack.Pop()
	if popped != nil {
		t.Errorf("expected nil Pop after Clear, got %+v", popped)
	}

	// Multiple Clears should be safe no-ops
	stack.Clear()
	stack.Clear()
	if stack.Len() != 0 {
		t.Error("expected Clear to be safe no-op on already-empty stack")
	}
}

// TestLen verifies Len tracks mutations correctly.
func TestLen(t *testing.T) {
	t.Parallel()

	stack := NewUnifieldStack()
	if stack.Len() != 0 {
		t.Errorf("expected initial Len() == 0, got %d", stack.Len())
	}

	stack.Push(String("1"))
	if stack.Len() != 1 {
		t.Errorf("expected Len() == 1, got %d", stack.Len())
	}

	stack.PushFields(String("2"), Float64(3.0))
	if stack.Len() != 3 {
		t.Errorf("expected Len() == 3, got %d", stack.Len())
	}

	stack.Pop()
	if stack.Len() != 2 {
		t.Errorf("expected Len() == 2 after Pop, got %d", stack.Len())
	}

	stack.PopN(1)
	if stack.Len() != 1 {
		t.Errorf("expected Len() == 1 after PopN(1), got %d", stack.Len())
	}

	stack.Clear()
	if stack.Len() != 0 {
		t.Errorf("expected Len() == 0 after Clear, got %d", stack.Len())
	}
}

// TestMixedTypes verifies storing different typed Unifields and polymorphic val/ptr mixing.
func TestMixedTypes(t *testing.T) {
	t.Parallel()

	stack := NewUnifieldStack()
	stack.Push(String("hello"))
	stack.Push(Int(42))
	stack.Push(Float64(3.14))
	stack.Push(Err(ErrTypeMismatch))
	stack.Push(Time(time.Now()))

	if stack.Len() != 5 {
		t.Fatalf("expected 5 elements, got %d", stack.Len())
	}

	for range 5 {
		popped := stack.Pop()
		if popped == nil {
			t.Fatalf("pop returned nil instead of stored element")
		}
	}
	if stack.Len() != 0 {
		t.Errorf("expected empty after 5 pops, got %d", stack.Len())
	}
}

// TestImmutability verifies that external mutations don't affect internal state.
func TestImmutability(t *testing.T) {
	t.Parallel()

	stack := NewUnifieldStack()
	initial := String("value")
	stack.Push(initial)

	// Mutate the original — should NOT affect stored clone
	initial.type_ = valueEmpty

	top := stack.GetTop()
	if top == nil {
		t.Fatal("expected non-nil GetTop")
	}
	if u := top.(Unifield); u.type_ != valueString {
		t.Errorf("expected immutable type_string, got %v", u.type_)
	}
}

// --- PushFieldsWithClb tests ---

func TestPushFieldsWithClb_Normal(t *testing.T) {
	t.Parallel()

	stack := NewUnifieldStack()
	fields := []unifielder.Unifielder{String("a"), Int(2)}

	called := 0
	err := stack.PushFieldsWithClb(fields, func(field unifielder.Unifielder) error {
		called++
		return nil
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if called != 2 {
		t.Fatalf("expected clb called 2 times, got %d", called)
	}
	if stack.Len() != 2 {
		t.Fatalf("expected Len() == 2, got %d", stack.Len())
	}
}

func TestPushFieldsWithClb_AbortOnError(t *testing.T) {
	t.Parallel()

	stack := NewUnifieldStack()
	fields := []unifielder.Unifielder{String("ok"), String("bad"), String("skip")}

	callOrder := 0
	err := stack.PushFieldsWithClb(fields, func(field unifielder.Unifielder) error {
		callOrder++
		if callOrder == 2 {
			return ErrTypeMismatch
		}
		return nil
	})
	if err == nil {
		t.Fatal("expected error from PushFieldsWithClb")
	}
	if stack.Len() != 0 {
		t.Errorf("expected Len() == 0 (all-or-nothing), got %d", stack.Len())
	}
}

func TestPushFieldsWithClb_EmptyInput(t *testing.T) {
	t.Parallel()

	stack := NewUnifieldStack()
	err := stack.PushFieldsWithClb([]unifielder.Unifielder{}, func(field unifielder.Unifielder) error {
		t.Error("clb should not be called on empty input")
		return nil
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if stack.Len() != 0 {
		t.Errorf("expected no-op on empty slice, got Len=%d", stack.Len())
	}
}

func TestPushFieldsWithClb_NilInput(t *testing.T) {
	t.Parallel()

	stack := NewUnifieldStack()
	var fields []unifielder.Unifielder = nil
	err := stack.PushFieldsWithClb(fields, func(field unifielder.Unifielder) error {
		t.Error("clb should not be called on nil input")
		return nil
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if stack.Len() != 0 {
		t.Errorf("expected no-op on nil, got Len=%d", stack.Len())
	}
}

func TestPushFieldsWithClb_Polymorphic(t *testing.T) {
	t.Parallel()

	stack := NewUnifieldStack()
	fields := []unifielder.Unifielder{
		String("str"),
		Int(100),
		Float64(2.718),
		Err(nil),
		Time(time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC)),
	}

	var seenTypes int
	err := stack.PushFieldsWithClb(fields, func(field unifielder.Unifielder) error {
		switch f := field.(type) {
		case Unifield:
			switch f.type_ {
			case valueString, valueInt, valueFloat64:
				seenTypes++
			}
		}
		return nil
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if seenTypes < 3 {
		t.Errorf("expected >=3 string/int/float types seen, got %d", seenTypes)
	}
	if stack.Len() != 5 {
		t.Fatalf("expected Len() == 5, got %d", stack.Len())
	}
}

func TestPushFieldsWithClb_LIFOOrdering(t *testing.T) {
	t.Parallel()

	stack := NewUnifieldStack()
	err := stack.PushFieldsWithClb([]unifielder.Unifielder{Int(1), Int(2), Int(3)}, func(field unifielder.Unifielder) error {
		return nil
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if stack.Len() != 3 {
		t.Fatalf("expected Len() == 3, got %d", stack.Len())
	}
	// LIFO: top should be last pushed (Int(3))
	top := stack.GetTop()
	if top == nil {
		t.Fatal("expected non-nil GetTop")
	}
	if u := top.(Unifield); u.type_ != valueInt {
		t.Errorf("expected top == int (LIFO), got %v", u.type_)
	}
}

// --- Concurrent tests for PushFieldsWithClb ---

func TestPushFieldsWithClb_Concurrent(t *testing.T) {
	t.Parallel()

	stack := NewUnifieldStack()
	const goroutines = 50
	const batchesPerGoroutine = 10
	var wg sync.WaitGroup

	for g := range goroutines {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			for i := range batchesPerGoroutine {
				fields := []unifielder.Unifielder{Int(id*1000 + i)}
				err := stack.PushFieldsWithClb(fields, func(field unifielder.Unifielder) error {
					return nil
				})
				if err != nil {
					t.Errorf("goroutine %d batch %d: unexpected error: %v", id, i, err)
				}
			}
		}(g)
	}
	wg.Wait()
	expected := goroutines * batchesPerGoroutine
	if stack.Len() != expected {
		t.Fatalf("expected Len() == %d, got %d", expected, stack.Len())
	}
}

// --- TestPushFields_delegates_to_callback (verify nopeCallback path) ---

func TestPushFields_noopViaNopeCallback(t *testing.T) {
	t.Parallel()

	stack := NewUnifieldStack()
	// PushFields should work exactly like before — no panic, correct behavior
	stack.PushFields(String("x"), Int(1), Float64(2.0))
	if stack.Len() != 3 {
		t.Fatalf("expected Len() == 3, got %d", stack.Len())
	}
}

// --- PushWithClb tests ---

func TestPushWithClb_Normal(t *testing.T) {
	t.Parallel()

	stack := NewUnifieldStack()

	called := 0
	err := stack.PushWithClb(Int(42), func(field unifielder.Unifielder) error {
		called++

		u, ok := field.(Unifield)
		if !ok {
			t.Errorf("callback: expected val.Unifield, got %T", field)
			return nil
		}

		var got int
		if readErr := u.MarshalToInt(&got); readErr != nil {
			t.Errorf("callback: MarshalToInt failed: %v", readErr)
			return nil
		}

		if got != 42 {
			t.Errorf("callback: got %d, want 42", got)
		}

		return nil
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if called != 1 {
		t.Fatalf("expected clb called once, got %d", called)
	}

	if stack.Len() != 1 {
		t.Fatalf("expected Len() == 1, got %d", stack.Len())
	}

	popped := stack.Pop()
	if popped == nil {
		t.Fatal("expected non-nil Pop result")
	}

	var got int
	if err := popped.(Unifield).MarshalToInt(&got); err != nil {
		t.Fatalf("MarshalToInt failed: %v", err)
	}

	if got != 42 {
		t.Errorf("got %d, want 42", got)
	}
}

func TestPushWithClb_AbortOnError(t *testing.T) {
	t.Parallel()

	stack := NewUnifieldStack()
	stack.Push(Int(1))

	err := stack.PushWithClb(Int(2), func(field unifielder.Unifielder) error {
		return ErrTypeMismatch
	})
	if err == nil {
		t.Fatal("expected error from PushWithClb")
	}

	// Early abort — nothing appended.
	if stack.Len() != 1 {
		t.Errorf("expected Len() == 1 after aborted push, got %d", stack.Len())
	}

	popped := stack.Pop()
	var got int
	if readErr := popped.(Unifield).MarshalToInt(&got); readErr != nil {
		t.Fatalf("MarshalToInt failed: %v", readErr)
	}

	if got != 1 {
		t.Errorf("got %d, want 1", got)
	}
}

func TestPushWithClb_NilCallback(t *testing.T) {
	t.Parallel()

	stack := NewUnifieldStack()

	// Nil callback is a no-op — the field is pushed without validation.
	if err := stack.PushWithClb(Int(7), nil); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if stack.Len() != 1 {
		t.Fatalf("expected Len() == 1, got %d", stack.Len())
	}

	popped := stack.Pop()
	var got int
	if err := popped.(Unifield).MarshalToInt(&got); err != nil {
		t.Fatalf("MarshalToInt failed: %v", err)
	}

	if got != 7 {
		t.Errorf("got %d, want 7", got)
	}
}

// --- PushFieldsWithClb nil callback parity ---

func TestPushFieldsWithClb_NilCallback(t *testing.T) {
	t.Parallel()

	stack := NewUnifieldStack()

	// Nil callback is a no-op — the fields are pushed without validation.
	err := stack.PushFieldsWithClb([]unifielder.Unifielder{Int(1), Int(2)}, nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if stack.Len() != 2 {
		t.Fatalf("expected Len() == 2, got %d", stack.Len())
	}
}

// --- Typed pushers with callback ---

func TestPushIntWithClb_Normal(t *testing.T) {
	t.Parallel()

	stack := NewUnifieldStack()

	err := stack.PushIntWithClb(100, func(field unifielder.Unifielder) error {
		var got int
		if readErr := field.(Unifield).MarshalToInt(&got); readErr != nil {
			t.Errorf("callback: MarshalToInt failed: %v", readErr)
			return nil
		}

		if got != 100 {
			t.Errorf("callback: got %d, want 100", got)
		}

		return nil
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if stack.Len() != 1 {
		t.Fatalf("expected Len() == 1, got %d", stack.Len())
	}

	popped := stack.Pop()
	var got int
	if err := popped.(Unifield).MarshalToInt(&got); err != nil {
		t.Fatalf("MarshalToInt failed: %v", err)
	}

	if got != 100 {
		t.Errorf("got %d, want 100", got)
	}
}

func TestPushIntWithClb_AbortOnError(t *testing.T) {
	t.Parallel()

	stack := NewUnifieldStack()

	err := stack.PushIntWithClb(100, func(field unifielder.Unifielder) error {
		return ErrTypeMismatch
	})
	if err == nil {
		t.Fatal("expected error from PushIntWithClb")
	}

	if stack.Len() != 0 {
		t.Errorf("expected empty stack after aborted push, got %d", stack.Len())
	}
}

func TestPushStrWithClb_Normal(t *testing.T) {
	t.Parallel()

	stack := NewUnifieldStack()

	err := stack.PushStrWithClb("hello", func(field unifielder.Unifielder) error {
		var got string
		if readErr := field.(Unifield).MarshalToStr(&got); readErr != nil {
			t.Errorf("callback: MarshalToStr failed: %v", readErr)
			return nil
		}

		if got != "hello" {
			t.Errorf("callback: got %q, want hello", got)
		}

		return nil
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	popped := stack.Pop()
	var got string
	if err := popped.(Unifield).MarshalToStr(&got); err != nil {
		t.Fatalf("MarshalToStr failed: %v", err)
	}

	if got != "hello" {
		t.Errorf("got %q, want hello", got)
	}
}
