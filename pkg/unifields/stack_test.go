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

package unifields_test

import (
	"errors"
	"sync"
	"testing"

	unifields "github.com/crypto-bundle/bc-wallet-common-lib-unifields/pkg/unifields"
	"github.com/crypto-bundle/bc-wallet-common-lib-unifields/pkg/unifields/gen"
	"github.com/crypto-bundle/bc-wallet-common-lib-unifields/pkg/unifields/val"
)

var errCallbackAbort = errors.New("callback abort")

// ---------------------------------------------------------------------------
// Constructor
// ---------------------------------------------------------------------------

// TestNewUnifielderStack verifies that the constructor returns a non-nil pointer with Len()==0.
func TestNewUnifielderStack(t *testing.T) {
	t.Parallel()

	stack := unifields.NewUnifielderStack()
	if stack == nil {
		t.Fatal("expected non-nil stack")
	}
	if stack.Len() != 0 {
		t.Errorf("expected Len() == 0, got %d", stack.Len())
	}
}

// ---------------------------------------------------------------------------
// Push / Pop LIFO ordering
// ---------------------------------------------------------------------------

func TestPushPopLIFOOrdering(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name   string
		values []string
	}{
		{name: "single element", values: []string{"one"}},
		{name: "multiple elements", values: []string{"one", "two", "three"}},
		{name: "duplicate values", values: []string{"dup", "dup", "dup"}},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			stack := unifields.NewUnifielderStack()
			for _, v := range tc.values {
				_ = stack.Push(val.String(v))
			}
			if stack.Len() != len(tc.values) {
				t.Fatalf("expected Len() == %d, got %d", len(tc.values), stack.Len())
			}

			// Pop in reverse insertion order (LIFO).
			for i := len(tc.values) - 1; i >= 0; i-- {
				popped := stack.Pop()
				if popped == nil {
					t.Fatalf("expected non-nil Pop at index %d", i)
				}
				var got string
				if err := popped.MarshalToStr(&got); err != nil {
					t.Fatalf("MarshalToStr failed: %v", err)
				}
				if got != tc.values[i] {
					t.Errorf("expected %q at pop position, got %q", tc.values[i], got)
				}
			}
			if stack.Len() != 0 {
				t.Errorf("expected empty stack after all pops, got Len() == %d", stack.Len())
			}
		})
	}
}

func TestPopEmptyStack(t *testing.T) {
	t.Parallel()

	stack := unifields.NewUnifielderStack()

	if got := stack.Pop(); got != nil {
		t.Errorf("expected nil Pop on empty stack, got %+v", got)
	}
	if got := stack.PopField(); got != nil {
		t.Errorf("expected nil PopField on empty stack, got %+v", got)
	}
	if stack.Len() != 0 {
		t.Errorf("expected Len() == 0 after popping empty stack, got %d", stack.Len())
	}
}

func TestPopFieldAlias(t *testing.T) {
	t.Parallel()

	stack := unifields.NewUnifielderStack()
	_ = stack.Push(val.Int(42))

	result := stack.PopField()
	if result == nil {
		t.Fatal("expected non-nil PopField result")
	}
	var got int
	if err := result.MarshalToInt(&got); err != nil {
		t.Fatalf("MarshalToInt failed: %v", err)
	}
	if got != 42 {
		t.Errorf("got %d, want 42", got)
	}
	if stack.Len() != 0 {
		t.Errorf("expected Len() == 0 after PopField, got %d", stack.Len())
	}
}

// ---------------------------------------------------------------------------
// PopN
// ---------------------------------------------------------------------------

func TestPopN(t *testing.T) {
	t.Parallel()

	t.Run("empty stack returns nil", func(t *testing.T) {
		t.Parallel()

		stack := unifields.NewUnifielderStack()
		if got := stack.PopN(2); got != nil {
			t.Errorf("expected nil for empty stack PopN, got %+v", got)
		}
	})

	t.Run("count <= 0 returns nil", func(t *testing.T) {
		t.Parallel()

		stack := unifields.NewUnifielderStack()
		_ = stack.Push(val.Int(1))

		if got := stack.PopN(0); got != nil {
			t.Errorf("expected nil for n == 0, got %+v", got)
		}
		if got := stack.PopN(-3); got != nil {
			t.Errorf("expected nil for n == -3, got %+v", got)
		}
		if stack.Len() != 1 {
			t.Errorf("expected stack untouched, got Len() == %d", stack.Len())
		}
	})

	t.Run("n less than len pops most recent in slice order", func(t *testing.T) {
		t.Parallel()

		stack := unifields.NewUnifielderStack()
		_ = stack.Push(val.String("1"))
		_ = stack.Push(val.Int(2))
		_ = stack.Push(val.Float64(3))

		popped := stack.PopN(2)
		if len(popped) != 2 {
			t.Fatalf("expected 2 popped, got %d", len(popped))
		}

		var asInt int
		if err := popped[0].MarshalToInt(&asInt); err != nil {
			t.Fatalf("expected first popped to hold int: %v", err)
		}
		if asInt != 2 {
			t.Errorf("expected first popped == 2, got %d", asInt)
		}

		var asFloat float64
		if err := popped[1].MarshalToFloat64(&asFloat); err != nil {
			t.Fatalf("expected second popped to hold float64: %v", err)
		}
		if asFloat != 3 {
			t.Errorf("expected second popped == 3, got %v", asFloat)
		}

		if stack.Len() != 1 {
			t.Errorf("expected remaining Len() == 1, got %d", stack.Len())
		}

		// Remaining element is untouched.
		top := stack.GetTop()
		if top == nil {
			t.Fatal("expected non-nil GetTop after partial PopN")
		}
		var asStr string
		if err := top.MarshalToStr(&asStr); err != nil {
			t.Fatalf("expected remaining top to hold string: %v", err)
		}
		if asStr != "1" {
			t.Errorf("expected remaining top == \"1\", got %q", asStr)
		}
	})

	t.Run("n greater than or equal to len pops all", func(t *testing.T) {
		t.Parallel()

		stack := unifields.NewUnifielderStack()
		_ = stack.Push(val.Int(1))

		all := stack.PopN(5)
		if len(all) != 1 {
			t.Fatalf("expected 1 (clamped) popped when 5 requested from 1-element stack, got %d", len(all))
		}
		if stack.Len() != 0 {
			t.Errorf("expected stack empty after full PopN, got %d", stack.Len())
		}

		// Subsequent PopN on empty stack returns nil.
		if got := stack.PopN(1); got != nil {
			t.Errorf("expected nil PopN on empty stack, got %+v", got)
		}
	})
}

// ---------------------------------------------------------------------------
// GetTop / Peek
// ---------------------------------------------------------------------------

func TestGetTopPeek(t *testing.T) {
	t.Parallel()

	t.Run("empty stack returns nil", func(t *testing.T) {
		t.Parallel()

		stack := unifields.NewUnifielderStack()
		if got := stack.GetTop(); got != nil {
			t.Errorf("expected nil GetTop on empty stack, got %+v", got)
		}
		if got := stack.Peek(); got != nil {
			t.Errorf("expected nil Peek on empty stack, got %+v", got)
		}
	})

	t.Run("peek does not mutate", func(t *testing.T) {
		t.Parallel()

		stack := unifields.NewUnifielderStack()
		_ = stack.Push(val.String("first"))

		for range 2 {
			top := stack.GetTop()
			if top == nil {
				t.Fatal("expected non-nil GetTop after Push")
			}
			var got string
			if err := top.MarshalToStr(&got); err != nil {
				t.Fatalf("MarshalToStr failed: %v", err)
			}
			if got != "first" {
				t.Errorf("expected GetTop == \"first\", got %q", got)
			}
		}
		if stack.Len() != 1 {
			t.Errorf("expected GetTop does not mutate, Len() still 1, got %d", stack.Len())
		}

		peeked := stack.Peek()
		if peeked == nil {
			t.Fatal("expected non-nil Peek")
		}
		var got string
		if err := peeked.MarshalToStr(&got); err != nil {
			t.Fatalf("MarshalToStr failed: %v", err)
		}
		if got != "first" {
			t.Errorf("expected Peek == \"first\", got %q", got)
		}
		if stack.Len() != 1 {
			t.Errorf("expected Peek does not mutate, Len() still 1, got %d", stack.Len())
		}
	})

	t.Run("top is the last pushed element", func(t *testing.T) {
		t.Parallel()

		stack := unifields.NewUnifielderStack()
		_ = stack.Push(val.Int(1))
		_ = stack.Push(val.Int(2))

		top := stack.GetTop()
		var got int
		if err := top.MarshalToInt(&got); err != nil {
			t.Fatalf("MarshalToInt failed: %v", err)
		}
		if got != 2 {
			t.Errorf("expected top == 2 (LIFO), got %d", got)
		}
	})
}

// ---------------------------------------------------------------------------
// Flush
// ---------------------------------------------------------------------------

func TestFlush(t *testing.T) {
	t.Parallel()

	t.Run("returns values in insertion order", func(t *testing.T) {
		t.Parallel()

		stack := unifields.NewUnifielderStack()
		_ = stack.Push(val.Int(1))
		_ = stack.Push(val.Int(2))
		_ = stack.Push(val.Int(3))

		flushed := stack.Flush()
		if len(flushed) != 3 {
			t.Fatalf("expected 3 flushed elements, got %d", len(flushed))
		}
		for i, want := range []int{1, 2, 3} {
			var got int
			if err := flushed[i].MarshalToInt(&got); err != nil {
				t.Fatalf("MarshalToInt failed at index %d: %v", i, err)
			}
			if got != want {
				t.Errorf("expected flushed[%d] == %d (insertion order), got %d", i, want, got)
			}
		}
		if stack.Len() != 0 {
			t.Errorf("expected empty stack after Flush, got Len() == %d", stack.Len())
		}
	})

	t.Run("empty stack returns nil", func(t *testing.T) {
		t.Parallel()

		stack := unifields.NewUnifielderStack()
		if got := stack.Flush(); got != nil {
			t.Errorf("expected nil Flush on empty stack, got %+v", got)
		}
	})
}

// ---------------------------------------------------------------------------
// Clear / Len
// ---------------------------------------------------------------------------

func TestClear(t *testing.T) {
	t.Parallel()

	stack := unifields.NewUnifielderStack()
	_ = stack.Push(val.Int(1))
	_ = stack.Push(val.Int(2))
	_ = stack.Push(val.Int(3))

	stack.Clear()
	if stack.Len() != 0 {
		t.Errorf("expected Len() == 0 after Clear, got %d", stack.Len())
	}
	if popped := stack.Pop(); popped != nil {
		t.Errorf("expected nil Pop after Clear, got %+v", popped)
	}

	// Multiple Clears are safe no-ops.
	stack.Clear()
	stack.Clear()
	if stack.Len() != 0 {
		t.Error("expected Clear to be safe no-op on already-empty stack")
	}
}

func TestLen(t *testing.T) {
	t.Parallel()

	stack := unifields.NewUnifielderStack()
	if stack.Len() != 0 {
		t.Errorf("expected initial Len() == 0, got %d", stack.Len())
	}

	_ = stack.Push(val.Int(1))
	if stack.Len() != 1 {
		t.Errorf("expected Len() == 1, got %d", stack.Len())
	}

	_ = stack.PushFields(val.Int(2), val.Int(3))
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

// ---------------------------------------------------------------------------
// PushFields
// ---------------------------------------------------------------------------

func TestPushFields(t *testing.T) {
	t.Parallel()

	t.Run("preserves order and count", func(t *testing.T) {
		t.Parallel()

		stack := unifields.NewUnifielderStack()
		_ = stack.PushFields(val.String("one"), val.Int(2), val.Float64(3))
		if stack.Len() != 3 {
			t.Fatalf("expected Len() == 3, got %d", stack.Len())
		}

		top := stack.GetTop()
		var got float64
		if err := top.MarshalToFloat64(&got); err != nil {
			t.Fatalf("expected top to hold float64: %v", err)
		}
		if got != 3 {
			t.Errorf("expected top == 3 (last pushed), got %v", got)
		}
	})

	t.Run("nil and empty input are no-ops", func(t *testing.T) {
		t.Parallel()

		stack := unifields.NewUnifielderStack()
		_ = stack.PushFields() // variadic nil
		if stack.Len() != 0 {
			t.Errorf("expected Len() == 0 after nil PushFields, got %d", stack.Len())
		}

		var fields []unifields.Unifielder = nil
		_ = stack.PushFields(fields...)
		if stack.Len() != 0 {
			t.Errorf("expected Len() == 0 after nil slice PushFields, got %d", stack.Len())
		}
	})
}

// ---------------------------------------------------------------------------
// PushWithClb / PushFieldsWithClb
// ---------------------------------------------------------------------------

func TestPushWithClb(t *testing.T) {
	t.Parallel()

	t.Run("normal path invokes callback before push", func(t *testing.T) {
		t.Parallel()

		stack := unifields.NewUnifielderStack()

		called := 0
		err := stack.PushWithClb(val.Int(42), func(field unifields.Unifielder) error {
			called++

			var got int
			if readErr := field.MarshalToInt(&got); readErr != nil {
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
		if err := popped.MarshalToInt(&got); err != nil {
			t.Fatalf("MarshalToInt failed: %v", err)
		}
		if got != 42 {
			t.Errorf("got %d, want 42", got)
		}
	})

	t.Run("callback error aborts push", func(t *testing.T) {
		t.Parallel()

		stack := unifields.NewUnifielderStack()
		_ = stack.Push(val.Int(1))

		err := stack.PushWithClb(val.Int(2), func(field unifields.Unifielder) error {
			return errCallbackAbort
		})
		if err == nil {
			t.Fatal("expected error from PushWithClb")
		}
		if !errors.Is(err, errCallbackAbort) {
			t.Errorf("expected callback error, got %v", err)
		}

		// Early abort — nothing appended.
		if stack.Len() != 1 {
			t.Errorf("expected Len() == 1 after aborted push, got %d", stack.Len())
		}

		popped := stack.Pop()
		var got int
		if readErr := popped.MarshalToInt(&got); readErr != nil {
			t.Fatalf("MarshalToInt failed: %v", readErr)
		}
		if got != 1 {
			t.Errorf("got %d, want 1", got)
		}
	})

	t.Run("nil callback is a no-op", func(t *testing.T) {
		t.Parallel()

		stack := unifields.NewUnifielderStack()

		if err := stack.PushWithClb(val.Int(7), nil); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if stack.Len() != 1 {
			t.Fatalf("expected Len() == 1, got %d", stack.Len())
		}

		popped := stack.Pop()
		var got int
		if err := popped.MarshalToInt(&got); err != nil {
			t.Fatalf("MarshalToInt failed: %v", err)
		}
		if got != 7 {
			t.Errorf("got %d, want 7", got)
		}
	})
}

func TestPushFieldsWithClb(t *testing.T) {
	t.Parallel()

	t.Run("normal path", func(t *testing.T) {
		t.Parallel()

		stack := unifields.NewUnifielderStack()
		fields := []unifields.Unifielder{val.String("a"), val.Int(2)}

		called := 0
		err := stack.PushFieldsWithClb(fields, func(field unifields.Unifielder) error {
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
	})

	t.Run("abort on error is all-or-nothing", func(t *testing.T) {
		t.Parallel()

		stack := unifields.NewUnifielderStack()
		fields := []unifields.Unifielder{val.String("ok"), val.String("bad"), val.String("skip")}

		callOrder := 0
		err := stack.PushFieldsWithClb(fields, func(field unifields.Unifielder) error {
			callOrder++
			if callOrder == 2 {
				return errCallbackAbort
			}
			return nil
		})
		if err == nil {
			t.Fatal("expected error from PushFieldsWithClb")
		}
		if stack.Len() != 0 {
			t.Errorf("expected Len() == 0 (all-or-nothing), got %d", stack.Len())
		}
	})

	t.Run("empty input does not invoke callback", func(t *testing.T) {
		t.Parallel()

		stack := unifields.NewUnifielderStack()
		err := stack.PushFieldsWithClb([]unifields.Unifielder{}, func(field unifields.Unifielder) error {
			t.Error("clb should not be called on empty input")
			return nil
		})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if stack.Len() != 0 {
			t.Errorf("expected no-op on empty slice, got Len == %d", stack.Len())
		}
	})

	t.Run("nil input does not invoke callback", func(t *testing.T) {
		t.Parallel()

		stack := unifields.NewUnifielderStack()
		var fields []unifields.Unifielder = nil
		err := stack.PushFieldsWithClb(fields, func(field unifields.Unifielder) error {
			t.Error("clb should not be called on nil input")
			return nil
		})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if stack.Len() != 0 {
			t.Errorf("expected no-op on nil, got Len == %d", stack.Len())
		}
	})

	t.Run("nil callback is a no-op", func(t *testing.T) {
		t.Parallel()

		stack := unifields.NewUnifielderStack()

		err := stack.PushFieldsWithClb([]unifields.Unifielder{val.Int(1), val.Int(2)}, nil)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if stack.Len() != 2 {
			t.Fatalf("expected Len() == 2, got %d", stack.Len())
		}
	})

	t.Run("LIFO ordering after batch push", func(t *testing.T) {
		t.Parallel()

		stack := unifields.NewUnifielderStack()
		err := stack.PushFieldsWithClb([]unifields.Unifielder{val.Int(1), val.Int(2), val.Int(3)},
			func(field unifields.Unifielder) error {
				return nil
			})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if stack.Len() != 3 {
			t.Fatalf("expected Len() == 3, got %d", stack.Len())
		}

		// LIFO: top should be last pushed (3).
		top := stack.GetTop()
		var got int
		if err := top.MarshalToInt(&got); err != nil {
			t.Fatalf("MarshalToInt failed: %v", err)
		}
		if got != 3 {
			t.Errorf("expected top == 3 (LIFO), got %d", got)
		}
	})
}

// ---------------------------------------------------------------------------
// Immutability — external mutations must not affect stored state
// ---------------------------------------------------------------------------

func TestImmutabilityOnPush(t *testing.T) {
	t.Parallel()

	// Pushing the same element twice must store two independent clones:
	// each Pop returns the original value and a third Pop finds the stack empty.
	stack := unifields.NewUnifielderStack()
	original := val.String("value")
	_ = stack.Push(original)
	_ = stack.Push(original)

	for i := range 2 {
		popped := stack.Pop()
		if popped == nil {
			t.Fatalf("expected non-nil Pop result at index %d", i)
		}
		var got string
		if err := popped.MarshalToStr(&got); err != nil {
			t.Fatalf("MarshalToStr failed: %v", err)
		}
		if got != "value" {
			t.Errorf("expected stored clone to keep value \"value\" at index %d, got %q", i, got)
		}
	}
	if got := stack.Pop(); got != nil {
		t.Errorf("expected empty stack after two pops, got %+v", got)
	}
}

func TestImmutabilityReturnedElements(t *testing.T) {
	t.Parallel()

	stack := unifields.NewUnifielderStack()
	_ = stack.Push(val.Int(1))
	_ = stack.Push(val.Int(2))

	// Flush returns clones — mutating them (via re-push + isolation) must not
	// corrupt the source stack state.
	first := stack.Flush()
	if len(first) != 2 {
		t.Fatalf("expected 2 flushed, got %d", len(first))
	}
	if stack.Len() != 0 {
		t.Errorf("expected empty after Flush, got %d", stack.Len())
	}

	// Push the popped elements into a second stack and drain it — values intact.
	other := unifields.NewUnifielderStack()
	_ = other.PushFields(first...)
	second := other.Flush()
	if len(second) != 2 {
		t.Fatalf("expected 2 re-flushed, got %d", len(second))
	}
	for i, want := range []int{1, 2} {
		var got int
		if err := second[i].MarshalToInt(&got); err != nil {
			t.Fatalf("MarshalToInt failed at index %d: %v", i, err)
		}
		if got != want {
			t.Errorf("expected value %d intact after round-trip, got %d", want, got)
		}
	}
}

// ---------------------------------------------------------------------------
// Polymorphism — mixing val and gen implementations in a single stack
// ---------------------------------------------------------------------------

func TestPolymorphicStorage(t *testing.T) {
	t.Parallel()

	stack := unifields.NewUnifielderStack()
	_ = stack.Push(val.String("val-impl"))
	_ = stack.Push(gen.Int(200))
	_ = stack.Push(val.Float64(3.14))
	_ = stack.Push(gen.String("gen-impl"))

	if stack.Len() != 4 {
		t.Fatalf("expected 4 elements, got %d", stack.Len())
	}

	// LIFO drain: gen string, val float64, gen int, val string.
	var asStr string
	if err := stack.Pop().MarshalToStr(&asStr); err != nil || asStr != "gen-impl" {
		t.Errorf("expected \"gen-impl\", got %q (err: %v)", asStr, err)
	}

	var asFloat float64
	if err := stack.Pop().MarshalToFloat64(&asFloat); err != nil || asFloat != 3.14 {
		t.Errorf("expected 3.14, got %v (err: %v)", asFloat, err)
	}

	var asInt int
	if err := stack.Pop().MarshalToInt(&asInt); err != nil || asInt != 200 {
		t.Errorf("expected 200, got %d (err: %v)", asInt, err)
	}

	if err := stack.Pop().MarshalToStr(&asStr); err != nil || asStr != "val-impl" {
		t.Errorf("expected \"val-impl\", got %q (err: %v)", asStr, err)
	}

	if stack.Len() != 0 {
		t.Errorf("expected empty after polymorphic drain, got %d", stack.Len())
	}
}

// ---------------------------------------------------------------------------
// Concurrent access
// ---------------------------------------------------------------------------

func TestConcurrentAccess(t *testing.T) {
	t.Parallel()

	stack := unifields.NewUnifielderStack()
	const goroutines = 50
	const opsPerGoroutine = 20

	var wg sync.WaitGroup
	for g := range goroutines {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			for i := range opsPerGoroutine {
				switch i % 5 {
				case 0:
					_ = stack.Push(val.Int(id*1000 + i))
				case 1:
					_ = stack.PushWithClb(val.Int(id*1000+i), func(field unifields.Unifielder) error {
						return nil
					})
				case 2:
					fields := []unifields.Unifielder{val.Int(id), val.Int(i)}
					_ = stack.PushFieldsWithClb(fields, nil)
				case 3:
					_ = stack.Pop()
					_ = stack.GetTop()
					_ = stack.Peek()
					_ = stack.Len()
				default:
					_ = stack.PopN(2)
					_ = stack.Flush()
					stack.Clear()
				}
			}
		}(g)
	}
	wg.Wait()

	// No invariant to assert beyond race-detector cleanliness and no panics;
	// drain whatever remains to ensure the stack is still usable.
	_ = stack.Flush()
	if stack.Len() != 0 {
		t.Errorf("expected empty stack after Flush, got %d", stack.Len())
	}
}

func TestPushFieldsWithClb_Concurrent(t *testing.T) {
	t.Parallel()

	stack := unifields.NewUnifielderStack()
	const goroutines = 50
	const batchesPerGoroutine = 10
	var wg sync.WaitGroup

	for g := range goroutines {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			for i := range batchesPerGoroutine {
				fields := []unifields.Unifielder{val.Int(id*1000 + i)}
				err := stack.PushFieldsWithClb(fields, func(field unifields.Unifielder) error {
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
