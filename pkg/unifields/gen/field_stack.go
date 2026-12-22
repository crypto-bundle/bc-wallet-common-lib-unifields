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

package gen

import "sync"

// FieldStack is a LIFO (Last-In-First-Out) stack of [Field] values. The last element
// pushed is considered the most recent and is returned first by Pop, PopN and Flush.
// Empty-stack behavior returns the zero Field or nil slices — no panics. A zero Field
// reads back as [ErrEmptyField] from any MarshalTo reader.
//
// Thread safety: FieldStack is safe for concurrent access by multiple goroutines.
// Write methods (Push, PushWithClb, PushFieldsWithClb, Pop, PopN, Flush, Clear)
// acquire exclusive Lock; read-only methods (Len, Peek) acquire shared RLock
// for concurrent readers.
type FieldStack struct {
	items []Field
	mu    sync.RWMutex
}

// NewFieldStack creates a new empty FieldStack with a zero-length backing slice.
func NewFieldStack() *FieldStack {
	return &FieldStack{
		items: make([]Field, 0),
		mu:    sync.RWMutex{},
	}
}

// Push adds a clone of fld to the top of the stack.
func (s *FieldStack) Push(fld Field) {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.items = append(s.items, fld.Clone())
}

// PushWithClb adds a clone of fld to the top of the stack, calling clb for the
// field before cloning/appending. Aborts without appending anything if clb
// returns an error. A nil clb is a no-op.
func (s *FieldStack) PushWithClb(fld Field, clb func(field Field) error) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if clb != nil {
		if err := clb(fld); err != nil {
			return err
		}
	}

	s.items = append(s.items, fld.Clone())

	return nil
}

// PushFieldsWithClb adds clones of all given fields to the top of the stack,
// calling clb for each field before cloning/appending. Aborts early
// (all-or-nothing) if clb returns an error — nothing is appended. Empty or nil
// input is a no-op. A nil clb is a no-op.
func (s *FieldStack) PushFieldsWithClb(flds []Field, clb func(field Field) error) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if len(flds) == 0 {
		return nil
	}

	// Intermediate clone buffer — all-or-nothing semantics.
	cloned := make([]Field, len(flds))
	for i := range flds {
		if clb != nil {
			if err := clb(flds[i]); err != nil {
				return err
			}
		}

		cloned[i] = flds[i].Clone()
	}

	s.items = append(s.items, cloned...)

	return nil
}

// Peek returns the top element without removing it. Returns the zero Field if the stack is empty.
func (s *FieldStack) Peek() Field {
	s.mu.RLock()
	defer s.mu.RUnlock()

	return s.peekNoLock()
}

func (s *FieldStack) peekNoLock() Field {
	if len(s.items) == 0 {
		return Field{val: nil}
	}

	return s.items[len(s.items)-1]
}

// Pop removes and returns a clone of the top element, preserving immutability of the
// stored items. Returns the zero Field if the stack is empty.
func (s *FieldStack) Pop() Field {
	s.mu.Lock()
	defer s.mu.Unlock()

	return s.popNoLock()
}

func (s *FieldStack) popNoLock() Field {
	if len(s.items) == 0 {
		return Field{val: nil}
	}

	idx := len(s.items) - 1
	result := s.items[idx].Clone()
	s.items = s.items[:idx]

	return result
}

// PopN removes and returns clones of up to count top elements in their original
// (bottom-to-top) order. Returns nil if count is not positive or the stack is empty;
// pops all elements when count exceeds the stack length.
func (s *FieldStack) PopN(count int) []Field {
	s.mu.Lock()
	defer s.mu.Unlock()

	return s.popNNoLock(count)
}

func (s *FieldStack) popNNoLock(count int) []Field {
	if count <= 0 || len(s.items) == 0 {
		return nil
	}

	if count >= len(s.items) {
		return s.flushNoLock()
	}

	startIdx := len(s.items) - count
	result := make([]Field, count)

	for i := startIdx; i < len(s.items); i++ {
		result[i-startIdx] = s.items[i].Clone()
	}

	s.items = s.items[:startIdx]

	return result
}

// Flush removes and returns clones of all remaining elements (bottom-to-top order),
// leaving the stack empty. Returns nil if the stack is already empty.
func (s *FieldStack) Flush() []Field {
	s.mu.Lock()
	defer s.mu.Unlock()

	return s.flushNoLock()
}

func (s *FieldStack) flushNoLock() []Field {
	if len(s.items) == 0 {
		return nil
	}

	result := make([]Field, len(s.items))
	for i := range s.items {
		result[i] = s.items[i].Clone()
	}

	s.items = s.items[:0]

	return result
}

// Clear empties the stack.
func (s *FieldStack) Clear() {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.items = s.items[:0]
}

// Len returns the number of elements in the stack.
func (s *FieldStack) Len() int {
	s.mu.RLock()
	defer s.mu.RUnlock()

	return len(s.items)
}
