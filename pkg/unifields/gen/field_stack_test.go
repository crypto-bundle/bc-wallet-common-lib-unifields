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

func TestStackPushPeekPop(t *testing.T) {
	t.Parallel()

	stack := gen.NewFieldStack()
	if stack.Len() != 0 {
		t.Fatalf("expected empty stack, got len=%d", stack.Len())
	}

	stack.Push(gen.String("first"))
	stack.Push(gen.Int(2))

	if stack.Len() != 2 {
		t.Fatalf("expected len=2, got %d", stack.Len())
	}

	peeked := stack.Peek()
	var peekedInt int
	if err := peeked.MarshalToInt(&peekedInt); err != nil {
		t.Fatalf("Peek: expected int on top, got error: %v", err)
	}

	if peekedInt != 2 {
		t.Errorf("Peek: got %d, want 2", peekedInt)
	}

	if stack.Len() != 2 {
		t.Errorf("Peek must not remove elements, got len=%d", stack.Len())
	}

	popped := stack.Pop()

	var gotInt int
	if err := popped.MarshalToInt(&gotInt); err != nil {
		t.Fatalf("Pop: expected int, got error: %v", err)
	}

	if gotInt != 2 {
		t.Errorf("Pop: got %d, want 2", gotInt)
	}

	if stack.Len() != 1 {
		t.Errorf("expected len=1 after Pop, got %d", stack.Len())
	}

	second := stack.Pop()

	var gotStr string
	if err := second.MarshalToStr(&gotStr); err != nil {
		t.Fatalf("Pop: expected string, got error: %v", err)
	}

	if gotStr != "first" {
		t.Errorf("Pop: got %q, want first", gotStr)
	}
}

func TestStackPopOnEmptyReturnsZeroField(t *testing.T) {
	t.Parallel()

	stack := gen.NewFieldStack()

	popped := stack.Pop()
	var got string
	if err := popped.MarshalToStr(&got); !errors.Is(err, gen.ErrEmptyField) {
		t.Errorf("expected ErrEmptyField from zero Field, got %v", err)
	}

	peeked := stack.Peek()
	if err := peeked.MarshalToStr(&got); !errors.Is(err, gen.ErrEmptyField) {
		t.Errorf("expected ErrEmptyField from zero Field, got %v", err)
	}

	if stack.Len() != 0 {
		t.Errorf("expected empty stack, got len=%d", stack.Len())
	}
}

func TestStackPopN(t *testing.T) {
	t.Parallel()

	stack := gen.NewFieldStack()
	for i := range 5 {
		stack.Push(gen.Int(i))
	}

	popped := stack.PopN(2)
	if len(popped) != 2 {
		t.Fatalf("expected 2 elements, got %d", len(popped))
	}

	// Bottom-to-top order within the popped segment: 3 then 4.
	var first, second int
	if err := popped[0].MarshalToInt(&first); err != nil {
		t.Fatalf("MarshalToInt failed: %v", err)
	}

	if err := popped[1].MarshalToInt(&second); err != nil {
		t.Fatalf("MarshalToInt failed: %v", err)
	}

	if first != 3 || second != 4 {
		t.Errorf("got [%d %d], want [3 4]", first, second)
	}

	if stack.Len() != 3 {
		t.Errorf("expected len=3 after PopN(2), got %d", stack.Len())
	}
}

func TestStackPopNMoreThanLen(t *testing.T) {
	t.Parallel()

	stack := gen.NewFieldStack()
	stack.Push(gen.Int(1))
	stack.Push(gen.Int(2))

	popped := stack.PopN(10)
	if len(popped) != 2 {
		t.Fatalf("expected 2 elements, got %d", len(popped))
	}

	if stack.Len() != 0 {
		t.Errorf("expected empty stack after PopN(10), got len=%d", stack.Len())
	}
}

func TestStackPopNNonPositive(t *testing.T) {
	t.Parallel()

	stack := gen.NewFieldStack()
	stack.Push(gen.Int(1))

	if got := stack.PopN(0); got != nil {
		t.Errorf("expected nil for PopN(0), got %v", got)
	}

	if got := stack.PopN(-1); got != nil {
		t.Errorf("expected nil for PopN(-1), got %v", got)
	}

	if stack.Len() != 1 {
		t.Errorf("expected len=1 unchanged, got %d", stack.Len())
	}
}

func TestStackFlush(t *testing.T) {
	t.Parallel()

	stack := gen.NewFieldStack()
	stack.Push(gen.String("a"))
	stack.Push(gen.String("b"))

	flushed := stack.Flush()
	if len(flushed) != 2 {
		t.Fatalf("expected 2 elements, got %d", len(flushed))
	}

	if stack.Len() != 0 {
		t.Errorf("expected empty stack after Flush, got len=%d", stack.Len())
	}

	if got := stack.Flush(); got != nil {
		t.Errorf("expected nil Flush on empty stack, got %v", got)
	}
}

func TestStackClear(t *testing.T) {
	t.Parallel()

	stack := gen.NewFieldStack()
	stack.Push(gen.Int(1))
	stack.Push(gen.Int(2))
	stack.Clear()

	if stack.Len() != 0 {
		t.Errorf("expected empty stack after Clear, got len=%d", stack.Len())
	}
}

func TestStackPopReturnsClone(t *testing.T) {
	t.Parallel()

	stack := gen.NewFieldStack()
	stack.Push(gen.Int(42))

	popped := stack.Pop()
	clone := popped.Clone()

	var fromClone int
	if err := clone.MarshalToInt(&fromClone); err != nil {
		t.Fatalf("MarshalToInt from clone failed: %v", err)
	}

	if fromClone != 42 {
		t.Errorf("got %d, want 42", fromClone)
	}

	// The stack item was removed; a subsequent Pop returns the zero Field.
	again := stack.Pop()
	var got int
	if err := again.MarshalToInt(&got); !errors.Is(err, gen.ErrEmptyField) {
		t.Errorf("expected ErrEmptyField, got %v", err)
	}
}

func TestStackConcurrentAccess(t *testing.T) {
	t.Parallel()

	stack := gen.NewFieldStack()
	const goroutines = 8
	const pushesPerGoroutine = 50

	var wg sync.WaitGroup
	wg.Add(goroutines)

	for range goroutines {
		go func() {
			defer wg.Done()

			for j := range pushesPerGoroutine {
				stack.Push(gen.Int(j))
				_ = stack.Peek()
				_ = stack.Len()
				_ = stack.Pop()
			}
		}()
	}

	wg.Wait()

	stack.Clear()
	if stack.Len() != 0 {
		t.Errorf("expected empty stack after concurrent access, got len=%d", stack.Len())
	}
}

func TestStackPushWithClb(t *testing.T) {
	t.Parallel()

	stack := gen.NewFieldStack()

	calls := 0
	err := stack.PushWithClb(gen.Int(42), func(field gen.Field) error {
		calls++

		var got int
		if err := field.MarshalToInt(&got); err != nil {
			t.Errorf("callback: MarshalToInt failed: %v", err)
		}

		if got != 42 {
			t.Errorf("callback: got %d, want 42", got)
		}

		return nil
	})
	if err != nil {
		t.Fatalf("PushWithClb failed: %v", err)
	}

	if calls != 1 {
		t.Errorf("expected callback to be called once, got %d", calls)
	}

	if stack.Len() != 1 {
		t.Fatalf("expected len=1, got %d", stack.Len())
	}

	popped := stack.Pop()

	var got int
	if err := popped.MarshalToInt(&got); err != nil {
		t.Fatalf("Pop: MarshalToInt failed: %v", err)
	}

	if got != 42 {
		t.Errorf("Pop: got %d, want 42", got)
	}
}

func TestStackPushWithClbAbort(t *testing.T) {
	t.Parallel()

	stack := gen.NewFieldStack()
	stack.Push(gen.Int(1))

	wantErr := errors.New("rejected")
	err := stack.PushWithClb(gen.Int(2), func(field gen.Field) error {
		return wantErr
	})
	if !errors.Is(err, wantErr) {
		t.Fatalf("expected callback error, got %v", err)
	}

	// Early abort — nothing appended.
	if stack.Len() != 1 {
		t.Errorf("expected len=1 after aborted push, got %d", stack.Len())
	}

	popped := stack.Pop()

	var got int
	if err := popped.MarshalToInt(&got); err != nil {
		t.Fatalf("Pop: MarshalToInt failed: %v", err)
	}

	if got != 1 {
		t.Errorf("Pop: got %d, want 1", got)
	}
}

func TestStackPushWithClbNilCallback(t *testing.T) {
	t.Parallel()

	stack := gen.NewFieldStack()

	if err := stack.PushWithClb(gen.Int(7), nil); err != nil {
		t.Fatalf("PushWithClb with nil callback failed: %v", err)
	}

	if stack.Len() != 1 {
		t.Fatalf("expected len=1, got %d", stack.Len())
	}

	popped := stack.Pop()

	var got int
	if err := popped.MarshalToInt(&got); err != nil {
		t.Fatalf("Pop: MarshalToInt failed: %v", err)
	}

	if got != 7 {
		t.Errorf("Pop: got %d, want 7", got)
	}
}

func TestStackPushFieldsWithClb(t *testing.T) {
	t.Parallel()

	stack := gen.NewFieldStack()

	var seen []int
	err := stack.PushFieldsWithClb([]gen.Field{gen.Int(1), gen.Int(2), gen.Int(3)},
		func(field gen.Field) error {
			var got int
			if err := field.MarshalToInt(&got); err != nil {
				t.Errorf("callback: MarshalToInt failed: %v", err)
			}

			seen = append(seen, got)

			return nil
		})
	if err != nil {
		t.Fatalf("PushFieldsWithClb failed: %v", err)
	}

	// Callback invoked per item in input order (bottom-to-top).
	if len(seen) != 3 || seen[0] != 1 || seen[1] != 2 || seen[2] != 3 {
		t.Errorf("callback saw %v, want [1 2 3]", seen)
	}

	if stack.Len() != 3 {
		t.Fatalf("expected len=3, got %d", stack.Len())
	}

	// LIFO order on Pop.
	popped := stack.Pop()

	var got int
	if err := popped.MarshalToInt(&got); err != nil {
		t.Fatalf("Pop: MarshalToInt failed: %v", err)
	}

	if got != 3 {
		t.Errorf("Pop: got %d, want 3", got)
	}
}

func TestStackPushFieldsWithClbAbort(t *testing.T) {
	t.Parallel()

	stack := gen.NewFieldStack()
	stack.Push(gen.Int(0))

	wantErr := errors.New("rejected")
	calls := 0
	err := stack.PushFieldsWithClb([]gen.Field{gen.Int(1), gen.Int(2), gen.Int(3)},
		func(field gen.Field) error {
			calls++

			var got int
			if err := field.MarshalToInt(&got); err != nil {
				t.Errorf("callback: MarshalToInt failed: %v", err)
			}

			if got == 2 {
				return wantErr
			}

			return nil
		})
	if !errors.Is(err, wantErr) {
		t.Fatalf("expected callback error, got %v", err)
	}

	// Early abort — the callback stopped at the failing item.
	if calls != 2 {
		t.Errorf("expected callback to be called twice, got %d", calls)
	}

	// All-or-nothing — the stack retains only its pre-existing content.
	if stack.Len() != 1 {
		t.Errorf("expected len=1 after aborted bulk push, got %d", stack.Len())
	}

	popped := stack.Pop()

	var got int
	if err := popped.MarshalToInt(&got); err != nil {
		t.Fatalf("Pop: MarshalToInt failed: %v", err)
	}

	if got != 0 {
		t.Errorf("Pop: got %d, want 0", got)
	}
}

func TestStackPushFieldsWithClbEmptyInput(t *testing.T) {
	t.Parallel()

	stack := gen.NewFieldStack()

	calls := 0
	clb := func(field gen.Field) error {
		calls++

		return nil
	}

	if err := stack.PushFieldsWithClb(nil, clb); err != nil {
		t.Errorf("PushFieldsWithClb(nil) must be a no-op, got %v", err)
	}

	if err := stack.PushFieldsWithClb([]gen.Field{}, clb); err != nil {
		t.Errorf("PushFieldsWithClb(empty) must be a no-op, got %v", err)
	}

	if calls != 0 {
		t.Errorf("callback must not be called for empty input, got %d calls", calls)
	}

	if stack.Len() != 0 {
		t.Errorf("expected empty stack, got len=%d", stack.Len())
	}
}

func TestStackPushFieldsWithClbNilCallback(t *testing.T) {
	t.Parallel()

	stack := gen.NewFieldStack()

	if err := stack.PushFieldsWithClb([]gen.Field{gen.Int(1), gen.Int(2)}, nil); err != nil {
		t.Fatalf("PushFieldsWithClb with nil callback failed: %v", err)
	}

	if stack.Len() != 2 {
		t.Fatalf("expected len=2, got %d", stack.Len())
	}
}
