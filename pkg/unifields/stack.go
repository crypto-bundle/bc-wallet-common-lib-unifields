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

package unifields

import "sync"

// UnifielderStack is a LIFO (Last-In-First-Out) stack backed by a slice of [Unifielder].
// The last element pushed is considered the most recent and is returned first by Pop, PopN, GetTop, and Peek.
// All operations work with the abstract [Unifielder] interface, enabling polymorphic storage
// of any implementation (val.Unifield, ptr.UnifieldPtr, gen.Field) without depending on
// the concrete packages. Empty-stack behavior returns nil — no panics, no zero-value structs.
// Callers must check results before use.
//
// Clone semantics: Push* operations store a Clone() of the pushed element, and Pop/PopN/Flush
// return clones of the stored elements. GetTop/Peek return the stored element itself (no clone)
// — the caller must not mutate it. Flush returns the values in insertion order (oldest first).
//
// Callback semantics: persistent callbacks registered via RegisterCallback/
// RegisterCallbacks are invoked for every pushed value BEFORE it is cloned and
// appended — in addition to (and before) the per-push callback of PushWithClb/
// PushFieldsWithClb, in registration order. The first callback error aborts the
// push (all-or-nothing for batches) and is returned by both Push/PushFields and
// the *WithClb variants. The per-push *WithClb API is unchanged.
//
// Thread safety: UnifielderStack is safe for concurrent access by multiple goroutines.
// Write methods (Push, PushWithClb, PushFields, PushFieldsWithClb, Pop, PopN, Clear, Flush)
// acquire exclusive Lock; read-only methods (Len, GetTop, Peek) acquire shared RLock
// for concurrent readers. Callback registration (RegisterCallback/RegisterCallbacks)
// is safe for concurrent use with pushes — invocation works on a snapshot, and a
// callback must not call back into the same stack.
//
// # Usage Example
//
//	stack := unifields.NewUnifielderStack()
//	stack.Push(val.String("value"))                  // polymorphic (val implementation)
//	stack.Push(gen.Int(200))                          // polymorphic (gen implementation)
//	stack.RegisterCallback(func(field unifields.Unifielder) error { ... }) // persistent callback, every push
//	stack.PushWithClb(fld, func(field unifields.Unifielder) error { ... }) // push with validation callback
//	top := stack.GetTop()                            // peek without removing
//	popped := stack.Pop()                            // remove and return top
//	all := stack.PopN(3)                             // pop up to 3 elements
//	stack.Clear()                                    // empty the stack
type UnifielderStack struct {
	callbacks *callbackRegistry
	items     []Unifielder
	mu        sync.RWMutex
}

// NewUnifielderStack creates a new empty UnifielderStack with zero-length backing slice.
func NewUnifielderStack() *UnifielderStack {
	return &UnifielderStack{
		callbacks: &callbackRegistry{mu: sync.RWMutex{}, clbs: make([]CallbackFunc, 0)},
		items:     make([]Unifielder, 0),
		mu:        sync.RWMutex{},
	}
}

// ---------------------------------------------------------------------------
// Internal helpers — SINGLE generic pusher (NO LOCK, caller holds it)
// ---------------------------------------------------------------------------

// pushNoLockWithClb: validates via registered callbacks then clb → clone → append.
// Shared by all pushers. A nil clb is a no-op. NO LOCK — caller holds it.
func (s *UnifielderStack) pushNoLockWithClb(fld Unifielder, clb func(field Unifielder) error) error {
	if err := s.callbacks.run(fld, clb); err != nil {
		return err
	}

	s.items = append(s.items, cloneUnifielder(fld))

	return nil
}

// pushFieldsNoLockWithClb pushes multiple items with intermediate clone buffer (all-or-nothing).
// A nil clb is a no-op. Caller must hold s.mu.Lock(). Not safe externally.
func (s *UnifielderStack) pushFieldsNoLockWithClb(fields []Unifielder, clb func(field Unifielder) error) error {
	if len(fields) == 0 {
		return nil
	}

	cloned := make([]Unifielder, len(fields))
	for i := range fields {
		if err := s.callbacks.run(fields[i], clb); err != nil {
			return err
		}

		cloned[i] = cloneUnifielder(fields[i])
	}

	s.items = append(s.items, cloned...)

	return nil
}

// ---------------------------------------------------------------------------
// Persistent callback registration
// ---------------------------------------------------------------------------

// RegisterCallback registers clb as a persistent validation callback on the stack.
// The callback is invoked for every pushed value BEFORE it is cloned and appended —
// before the per-push callback of PushWithClb/PushFieldsWithClb — and its error
// aborts the push (all-or-nothing for batches). A nil clb is a no-op.
// Registered callbacks cannot be removed; they live as long as the stack instance.
// Safe for concurrent use with pushes; must not call back into the same stack.
func (s *UnifielderStack) RegisterCallback(clb CallbackFunc) {
	s.callbacks.add(clb)
}

// RegisterCallbacks registers multiple persistent validation callbacks at once.
// The callbacks are invoked in registration order on every push. Nil callbacks
// are skipped. See RegisterCallback for the full semantics.
func (s *UnifielderStack) RegisterCallbacks(clbs ...CallbackFunc) {
	for _, clb := range clbs {
		s.callbacks.add(clb)
	}
}

// ---------------------------------------------------------------------------
// Public polymorphic pushers — accept pre-prepared Unifielder directly
// ---------------------------------------------------------------------------

// Push appends a clone of fld to the top of the stack.
// The returned error is the first registered-callback error (see RegisterCallback):
// a callback error aborts the push before the append. Nil on success.
func (s *UnifielderStack) Push(fld Unifielder) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	return s.pushNoLockWithClb(fld, nil) // nil callback is a no-op
}

// PushWithClb invokes clb for validation BEFORE the element is cloned and appended.
// A nil clb is a no-op — the field is pushed without validation.
// A clb error aborts the push and nothing is appended.
func (s *UnifielderStack) PushWithClb(fld Unifielder, clb func(field Unifielder) error) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	return s.pushNoLockWithClb(fld, clb)
}

// ---------------------------------------------------------------------------
// Bulk push — variadic input, intermediate clone buffer (all-or-nothing)
// ---------------------------------------------------------------------------

// PushFields appends clones of fields preserving their order. The last field
// becomes the top of the stack. Nil or empty input is a no-op.
// The returned error is the first registered-callback error (see RegisterCallback):
// a callback error aborts the whole batch before any append (all-or-nothing).
// Nil on success.
func (s *UnifielderStack) PushFields(fields ...Unifielder) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	return s.pushFieldsNoLockWithClb(fields, nil) // nil callback is a no-op
}

// PushFieldsWithClb invokes clb for each field BEFORE any element is cloned or appended
// (all-or-nothing via an intermediate clone buffer). A nil clb is a no-op.
// A clb error aborts the whole batch and nothing is appended.
func (s *UnifielderStack) PushFieldsWithClb(fields []Unifielder, clb func(field Unifielder) error) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	return s.pushFieldsNoLockWithClb(fields, clb)
}

// ---------------------------------------------------------------------------
// Pop / PopN / Flush — remove and return
// ---------------------------------------------------------------------------

// Pop removes the top element and returns its clone. Returns nil on an empty stack.
func (s *UnifielderStack) Pop() Unifielder { //nolint:ireturn
	s.mu.Lock()
	defer s.mu.Unlock()

	return s.pop()
}

// pop removes and returns a clone of the top element. NO LOCK — caller holds it.
func (s *UnifielderStack) pop() Unifielder { //nolint:ireturn
	n := len(s.items)
	if n == 0 {
		return nil
	}

	idx := n - 1
	result := cloneUnifielder(s.items[idx])
	s.items = s.items[:idx]

	return result
}

// PopField is an alias of Pop — removes the top element and returns its clone.
func (s *UnifielderStack) PopField() Unifielder { //nolint:ireturn
	return s.Pop()
}

// PopN removes and returns clones of up to count most recent elements.
// The result preserves the original slice order (oldest of the popped first).
// Returns nil for count <= 0 or an empty stack; count >= Len() pops all elements.
func (s *UnifielderStack) PopN(count int) []Unifielder {
	s.mu.Lock()
	defer s.mu.Unlock()

	return s.popNNolockInt(count)
}

// popNNolockInt removes and returns clones of up to count most recent elements.
// NO LOCK — caller holds it.
func (s *UnifielderStack) popNNolockInt(count int) []Unifielder {
	if count <= 0 || len(s.items) == 0 {
		return nil
	}

	if count >= len(s.items) {
		result := make([]Unifielder, len(s.items))
		for i := range s.items {
			result[i] = cloneUnifielder(s.items[i])
		}

		s.items = s.items[:0]

		return result
	}

	startIdx := len(s.items) - count

	result := make([]Unifielder, count)
	for i := startIdx; i < len(s.items); i++ {
		result[i-startIdx] = cloneUnifielder(s.items[i])
	}

	s.items = s.items[:startIdx]

	return result
}

// ---------------------------------------------------------------------------
// Read-only / Clear
// ---------------------------------------------------------------------------

// Clear empties the stack. Safe to call on an already-empty stack.
func (s *UnifielderStack) Clear() {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.clearNoLock()
}

// clearNoLock empties the backing slice. NO LOCK — caller holds it.
func (s *UnifielderStack) clearNoLock() {
	s.items = s.items[:0]
}

// Len returns the current number of elements in the stack.
func (s *UnifielderStack) Len() int {
	s.mu.RLock()
	defer s.mu.RUnlock()

	return s.lenNoLock()
}

// lenNoLock returns the current number of elements. NO LOCK — caller holds it.
func (s *UnifielderStack) lenNoLock() int {
	return len(s.items)
}

// GetTop returns the stored top element WITHOUT removing it and WITHOUT cloning.
// The caller must not mutate the returned element. Returns nil on an empty stack.
func (s *UnifielderStack) GetTop() Unifielder { //nolint:ireturn
	s.mu.RLock()
	defer s.mu.RUnlock()

	return s.getTopNoLock()
}

// getTopNoLock returns the stored top element without cloning. NO LOCK — caller holds it.
func (s *UnifielderStack) getTopNoLock() Unifielder { //nolint:ireturn
	n := len(s.items)
	if n == 0 {
		return nil
	}

	return s.items[n-1]
}

// Peek is an alias of GetTop — returns the stored top element without removing or cloning.
func (s *UnifielderStack) Peek() Unifielder { //nolint:ireturn
	return s.GetTop()
}

// Flush removes and returns clones of all elements in insertion order
// (oldest first). Returns nil on an empty stack.
func (s *UnifielderStack) Flush() []Unifielder {
	s.mu.Lock()
	defer s.mu.Unlock()

	return s.flush()
}

// flush removes and returns clones of all elements in insertion order. NO LOCK — caller holds it.
func (s *UnifielderStack) flush() []Unifielder {
	n := len(s.items)
	if n == 0 {
		return nil
	}

	result := make([]Unifielder, n)
	for i := range n {
		result[i] = cloneUnifielder(s.items[i])
	}

	s.items = s.items[:0]

	return result
}
