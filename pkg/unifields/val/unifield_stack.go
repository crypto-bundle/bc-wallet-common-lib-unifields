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

	unifielder "github.com/crypto-bundle/bc-wallet-common-lib-unifields/pkg/unifields/unifielder"
)

// UnifieldStack is a LIFO (Last-In-First-Out) stack backed by a slice of [unifielder.Unifielder].
// The last element pushed is considered the most recent and is returned first by Pop, PopN, GetTop, and Peek.
// All read/pop operations return the [unifielder.Unifielder] interface, enabling polymorphic storage
// of both [val.Unifield] and [ptr.UnifieldPtr]. Empty-stack behavior returns nil — no panics,
// no zero-value structs. Callers must check results before use.
//
// Thread safety: UnifieldStack is safe for concurrent access by multiple goroutines.
// Write methods (Push, PushFields, Pop, PopN, Clear) acquire exclusive Lock;
// read-only methods (Len, GetTop, Peek) acquire shared RLock for concurrent readers.
//
// # Usage Example
//
//	stack := val.NewUnifieldStack()
//	stack.Push(val.String("key", "value"))             // val.Unifield
//	stack.Push(ptr.Int("status", 200))                 // ptr.UnifieldPtr (polymorphic!)
//	top := stack.GetTop()                               // peek without removing
//	popped := stack.Pop()                               // remove and return top
//	all := stack.PopN(3)                                // pop up to 3 elements
//	stack.Clear()                                       // empty the stack
type UnifieldStack struct {
	items []unifielder.Unifielder
	mu    sync.RWMutex
}

// NewUnifieldStack creates a new empty UnifieldStack with zero-length backing slice.
func NewUnifieldStack() *UnifieldStack {
	return &UnifieldStack{
		mu:    sync.RWMutex{},
		items: make([]unifielder.Unifielder, 0),
	}
}

// Push adds a single Unifielder onto the top of the stack.
// Accepts both val.Unifield and ptr.UnifieldPtr via the [unifielder.Unifielder] interface.
// Thread-safe: acquires exclusive lock.
func (s *UnifieldStack) Push(fld unifielder.Unifielder) {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.pushNoLock(fld)
}

// pushNoLock adds fld assuming caller holds s.mu.Lock(). Not safe externally.
func (s *UnifieldStack) pushNoLock(fld unifielder.Unifielder) {
	s.items = append(s.items, fld.Clone())
}

// PushFields adds multiple Unifielders onto the top of the stack.
// Each element is cloned before storage to maintain immutability — modifying
// a caller-supplied Unifielder after this call does not affect the stack's contents.
// If fields is nil or empty, this is a no-op.
// Thread-safe: acquires exclusive lock.
func (s *UnifieldStack) PushFields(fields ...unifielder.Unifielder) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if err := s.pushFieldsNoLockWithClb(fields, nopeCallback); err != nil {
		panic("internal error: pushFieldsNoLockWithClb returned unexpected error: " + err.Error())
	}
}

// pushFieldsNoLock adds fields assuming caller holds s.mu.Lock(). Not safe externally.
func (s *UnifieldStack) pushFieldsNoLock(fields []unifielder.Unifielder) {
	if len(fields) == 0 {
		return
	}

	for i := range fields {
		s.items = append(s.items, fields[i].Clone())
	}
}

// pushFieldsNoLockWithClb pushes fields with callback.
// Creates intermediate list first — only appends if all callbacks succeed (all-or-nothing).
// Caller must hold s.mu.Lock(). Not safe externally.
func (s *UnifieldStack) pushFieldsNoLockWithClb(fields []unifielder.Unifielder, clb func(field unifielder.Unifielder) error) error {
	if len(fields) == 0 {
		return nil
	}

	cloned := make([]unifielder.Unifielder, len(fields))
	for i := range fields {
		if err := clb(fields[i]); err != nil {
			return err // abort early — nothing appended yet
		}
		cloned[i] = fields[i].Clone()
	}

	s.items = append(s.items, cloned...)
	return nil
}

// PushFieldsWithClb adds multiple Unifielders onto the top of the stack, calling clb(field) on each before cloning.
// If clb returns non-nil, stops processing and returns the error immediately — no items are pushed.
// If fields is nil or empty, this is a no-op.
// Thread-safe: acquires exclusive lock.
func (s *UnifieldStack) PushFieldsWithClb(fields []unifielder.Unifielder, clb func(field unifielder.Unifielder) error) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	return s.pushFieldsNoLockWithClb(fields, clb)
}

// Pop removes and returns the top element from the stack.
// Returns nil when the stack is empty. Follows the [UnitfieldList] convention:
// single return value, nil on empty, never panics.
// Thread-safe: acquires exclusive lock.
func (s *UnifieldStack) Pop() unifielder.Unifielder { //nolint:ireturn
	s.mu.Lock()
	defer s.mu.Unlock()

	return s.pop()
}

// pop removes and returns the top element from the stack.
// Caller must hold s.mu.Lock(). Not safe externally.
func (s *UnifieldStack) pop() unifielder.Unifielder { //nolint:ireturn
	n := len(s.items)
	if n == 0 {
		return nil
	}

	idx := n - 1
	result := s.items[idx].Clone() // ① clone BEFORE anything else
	returnValToPool(s.items[idx])  // ② put original into pool
	s.items = s.items[:idx]        // ③ truncate

	return result // ④ caller gets independent copy
}

// PopField is an alias for [Pop]. Both names perform the same operation.
func (s *UnifieldStack) PopField() unifielder.Unifielder { //nolint:ireturn
	return s.Pop()
}

// PopN removes and returns up to count elements from the top of the stack.
// Returns nil when the stack is empty or count <= 0.
// When count exceeds the stack length, all elements are popped.
// Elements are returned in bottom-to-top order (slice order), not reversed LIFO.
// Thread-safe: acquires exclusive lock.
func (s *UnifieldStack) PopN(count int) []unifielder.Unifielder {
	s.mu.Lock()
	defer s.mu.Unlock()

	return s.popNNolockInt(count)
}

// popNNolockInt pops count elements assuming caller holds s.mu.Lock(). Not safe externally.
func (s *UnifieldStack) popNNolockInt(count int) []unifielder.Unifielder {
	if count <= 0 || len(s.items) == 0 {
		return nil
	}

	if count >= len(s.items) {
		// Branch A: pop all elements
		result := make([]unifielder.Unifielder, len(s.items))
		for i := range len(s.items) {
			result[i] = s.items[i].Clone() // clone each element
			returnValToPool(s.items[i])    // pool original
		}

		s.items = s.items[:0]

		return result
	}

	// Branch B: pop partial from top
	startIdx := len(s.items) - count

	result := make([]unifielder.Unifielder, count)
	for i := startIdx; i < len(s.items); i++ {
		result[i-startIdx] = s.items[i].Clone() // clone each element
		returnValToPool(s.items[i])             // pool original
	}

	s.items = s.items[:startIdx]

	return result
}

// Clear removes all elements from the stack, resetting the internal slice to empty.
// Subsequent calls to Len() return 0. No effect when the stack is already empty.
// Items are returned to the pool.
// Thread-safe: acquires exclusive lock.
func (s *UnifieldStack) Clear() {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.clearNoLock()
}

// clearNoLock clears all items from the stack and returns them to the pool.
// Caller must hold s.mu.Lock(). Not safe externally.
func (s *UnifieldStack) clearNoLock() {
	for _, item := range s.items {
		returnValToPool(item)
	}

	s.items = s.items[:0]
}

// Len returns the number of elements currently stored in the stack.
// Thread-safe: acquires shared read lock, allowing concurrent readers.
func (s *UnifieldStack) Len() int {
	s.mu.RLock()
	defer s.mu.RUnlock()

	return s.lenNoLock()
}

// lenNoLock returns the length assuming caller holds s.mu.RLock(). Not safe externally.
func (s *UnifieldStack) lenNoLock() int {
	return len(s.items)
}

// GetTop returns the top element of the stack without removing it.
// Returns nil when the stack is empty. Follows the [UnitfieldList] convention:
// single return value, nil on empty, never panics.
// Thread-safe: acquires shared read lock, allowing concurrent readers.
func (s *UnifieldStack) GetTop() unifielder.Unifielder { //nolint:ireturn
	s.mu.RLock()
	defer s.mu.RUnlock()

	return s.getTopNoLock()
}

// getTopNoLock returns the top element assuming caller holds s.mu.RLock(). Not safe externally.
func (s *UnifieldStack) getTopNoLock() unifielder.Unifielder { //nolint:ireturn
	n := len(s.items)
	if n == 0 {
		return nil
	}

	return s.items[n-1]
}

// Peek is an alias for [GetTop]. Both names peek at the top element without popping.
// Thread-safe: acquires shared read lock.
func (s *UnifieldStack) Peek() unifielder.Unifielder { //nolint:ireturn
	s.mu.RLock()
	defer s.mu.RUnlock()

	return s.getTopNoLock()
}

// Flush removes and returns all elements from the stack as a slice.
// The stack becomes empty afterward (equivalent to Pop + Clear combined).
// Items returned are clones; originals are returned to the pool.
// Thread-safe: acquires exclusive lock.
func (s *UnifieldStack) Flush() []unifielder.Unifielder {
	s.mu.Lock()
	defer s.mu.Unlock()

	return s.flush()
}

// flush removes and returns all items, returning originals to the pool.
// Caller must hold s.mu.Lock(). Not safe externally.
func (s *UnifieldStack) flush() []unifielder.Unifielder {
	n := len(s.items)
	if n == 0 {
		return nil
	}

	result := make([]unifielder.Unifielder, n)
	for i := range n {
		result[i] = s.items[i].Clone()
		returnValToPool(s.items[i])
	}

	s.items = s.items[:0]

	return result
}
