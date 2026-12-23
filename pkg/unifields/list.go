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

// UnifielderList is a thread-safe ordered collection backed by a slice of [Unifielder].
// It enables polymorphic storage of any implementation (val.Unifield, ptr.UnifieldPtr,
// gen.Field) without depending on the concrete packages. Out-of-range indices in
// GetAfter, RemoveAfter and RemoveBefore are treated as no-ops — no panics.
//
// Clone semantics: Add* and Merge operations store a Clone() of each element, so
// modifying the passed element after the call does not affect the collection.
// Merge never mutates the source collection. GetAfter and Items return a copy of the
// elements slice, but the elements themselves are the stored instances (no clone) —
// the caller must not mutate them.
//
// Callback semantics: *WithClb variants invoke the callback BEFORE an element is
// cloned and appended. A callback error aborts the operation. Bulk operations
// (AddAllWithClb, MergeWithClb) are all-or-nothing — a callback error leaves the
// collection unchanged. A nil callback is a no-op. Persistent callbacks registered
// via RegisterCallback/RegisterCallbacks are invoked for every added value —
// including merged ones — before the per-push callback, in registration order.
// The first callback error aborts the operation (all-or-nothing for bulk paths)
// and is returned by both the plain methods (Add/AddAll/Merge) and the *WithClb
// variants.
//
// Thread safety: UnifielderList is safe for concurrent access by multiple goroutines.
// Write methods (Add, AddWithClb, AddAll, AddAllWithClb, Merge, MergeWithClb,
// RemoveAfter, RemoveBefore, Clear) acquire exclusive Lock; read-only methods
// (GetAfter, Len, Items) acquire shared RLock for concurrent readers. Callback
// registration (RegisterCallback/RegisterCallbacks) is safe for concurrent use
// with adds — invocation works on a snapshot, and a callback must not call back
// into the same list.
//
// # Usage Example
//
//	list := unifields.NewUnifielderList()
//	list.Add(val.String("value"))                        // polymorphic (val implementation)
//	list.RegisterCallback(func(field unifields.Unifielder) error { ... }) // persistent callback, every add
//	list.AddWithClb(fld, func(field unifields.Unifielder) error { ... }) // validated add
//	err := list.AddAll(fields)                           // bulk add, cloned
//	err = list.Merge(otherList)                          // merge clones from another list
//	items := list.Items()                                // snapshot copy of the slice
//	tail := list.GetAfter(2)                             // elements from index 2 onwards
//	list.RemoveBefore(2)                                 // drop everything before index 2
//	list.Clear()                                         // empty the list
type UnifielderList struct {
	callbacks *callbackRegistry
	items     []Unifielder
	mu        sync.RWMutex
}

// NewUnifielderList creates a new empty UnifielderList with zero-length backing slice.
func NewUnifielderList() *UnifielderList {
	return &UnifielderList{
		callbacks: &callbackRegistry{mu: sync.RWMutex{}, clbs: make([]CallbackFunc, 0)},
		items:     make([]Unifielder, 0),
		mu:        sync.RWMutex{},
	}
}

// ---------------------------------------------------------------------------
// Internal helpers — SINGLE generic adder (NO LOCK, caller holds it)
// ---------------------------------------------------------------------------

// addNoLockWithClb: validates via registered callbacks then clb → clone → append.
// Shared by all adders. A nil clb is a no-op. NO LOCK — caller holds it.
func (u *UnifielderList) addNoLockWithClb(fld Unifielder, clb func(field Unifielder) error) error {
	if err := u.callbacks.run(fld, clb); err != nil {
		return err
	}

	u.items = append(u.items, cloneUnifielder(fld))

	return nil
}

// addAllWithClbNoLock adds multiple items with an intermediate clone buffer (all-or-nothing).
// A nil clb is a no-op. Caller must hold u.mu.Lock().
func (u *UnifielderList) addAllWithClbNoLock(flds []Unifielder, clb func(field Unifielder) error) error {
	if len(flds) == 0 {
		return nil
	}

	cloned := make([]Unifielder, len(flds))
	for i := range flds {
		if err := u.callbacks.run(flds[i], clb); err != nil {
			return err
		}

		cloned[i] = cloneUnifielder(flds[i])
	}

	u.items = append(u.items, cloned...)

	return nil
}

// mergeWithClbNoLock appends clones of items with an intermediate clone buffer
// (all-or-nothing). A nil clb is a no-op. Caller must hold u.mu.Lock().
func (u *UnifielderList) mergeWithClbNoLock(items []Unifielder, clb func(field Unifielder) error) error {
	if len(items) == 0 {
		return nil
	}

	cloned := make([]Unifielder, len(items))
	for i := range items {
		if err := u.callbacks.run(items[i], clb); err != nil {
			return err
		}

		cloned[i] = cloneUnifielder(items[i])
	}

	u.items = append(u.items, cloned...)

	return nil
}

// removeAfterNoLock truncates the list keeping elements up to and including index.
// Out-of-range index is a no-op. NO LOCK — caller holds it.
func (u *UnifielderList) removeAfterNoLock(index int) {
	n := len(u.items)

	idx := index
	if idx < 0 || idx >= n {
		return
	}

	u.items = u.items[:idx+1]
}

// removeBeforeNoLock drops elements before index, keeping elements from index onwards.
// index <= 0 or out-of-range is a no-op. NO LOCK — caller holds it.
func (u *UnifielderList) removeBeforeNoLock(index int) {
	n := len(u.items)

	idx := index
	if idx <= 0 || idx >= n {
		return
	}

	u.items = u.items[idx:]
}

// clearNoLock empties the backing slice. NO LOCK — caller holds it.
func (u *UnifielderList) clearNoLock() {
	u.items = u.items[:0]
}

// ---------------------------------------------------------------------------
// Persistent callback registration
// ---------------------------------------------------------------------------

// RegisterCallback registers clb as a persistent validation callback on the list.
// The callback is invoked for every added value — including values merged from
// another list — BEFORE it is cloned and appended, and before the per-push
// callback of AddWithClb/AddAllWithClb/MergeWithClb. Its error aborts the
// operation (all-or-nothing for bulk paths). A nil clb is a no-op. Registered
// callbacks cannot be removed; they live as long as the list instance.
// Safe for concurrent use with adds; must not call back into the same list.
func (u *UnifielderList) RegisterCallback(clb CallbackFunc) {
	u.callbacks.add(clb)
}

// RegisterCallbacks registers multiple persistent validation callbacks at once.
// The callbacks are invoked in registration order on every add. Nil callbacks
// are skipped. See RegisterCallback for the full semantics.
func (u *UnifielderList) RegisterCallbacks(clbs ...CallbackFunc) {
	for _, clb := range clbs {
		u.callbacks.add(clb)
	}
}

// ---------------------------------------------------------------------------
// Public add operations
// ---------------------------------------------------------------------------

// Add appends a clone of fld to the end of the list.
// The returned error is the first registered-callback error (see RegisterCallback):
// a callback error aborts the add before the append. Nil on success.
func (u *UnifielderList) Add(fld Unifielder) error {
	u.mu.Lock()
	defer u.mu.Unlock()

	return u.addNoLockWithClb(fld, nil) // nil callback is a no-op
}

// AddWithClb invokes clb for validation BEFORE the element is cloned and appended.
// A nil clb is a no-op — the field is added without validation.
// A clb error aborts the add and nothing is appended.
func (u *UnifielderList) AddWithClb(fld Unifielder, clb func(field Unifielder) error) error {
	u.mu.Lock()
	defer u.mu.Unlock()

	return u.addNoLockWithClb(fld, clb)
}

// AddAll appends clones of flds preserving their order. Nil or empty input is a no-op.
// The returned error is the first registered-callback error (see RegisterCallback):
// a callback error aborts the whole batch before any append (all-or-nothing).
// Nil on success.
func (u *UnifielderList) AddAll(flds []Unifielder) error {
	u.mu.Lock()
	defer u.mu.Unlock()

	return u.addAllWithClbNoLock(flds, nil) // nil callback is a no-op
}

// AddAllWithClb invokes clb for each field BEFORE any element is cloned or appended
// (all-or-nothing via an intermediate clone buffer). A nil clb is a no-op.
// A clb error aborts the whole batch and nothing is appended.
func (u *UnifielderList) AddAllWithClb(flds []Unifielder, clb func(field Unifielder) error) error {
	u.mu.Lock()
	defer u.mu.Unlock()

	return u.addAllWithClbNoLock(flds, clb)
}

// ---------------------------------------------------------------------------
// Public merge operations — source is read under its own read lock and never mutated
// ---------------------------------------------------------------------------

// Merge appends clones of all elements from source to the end of the list.
// A nil or empty source is a no-op. The source collection is never mutated.
// The returned error is the first registered-callback error (see RegisterCallback):
// a callback error aborts the whole merge before any append (all-or-nothing).
// Nil on success.
func (u *UnifielderList) Merge(source *UnifielderList) error {
	u.mu.Lock()
	defer u.mu.Unlock()

	if source == nil {
		return nil
	}

	source.mu.RLock()
	defer source.mu.RUnlock()

	return u.mergeWithClbNoLock(source.items, nil) // nil callback is a no-op
}

// MergeWithClb invokes clb for each source element BEFORE any element is cloned or
// appended (all-or-nothing via an intermediate clone buffer). A nil clb is a no-op.
// A clb error aborts the whole batch and nothing is appended.
// A nil or empty source is a no-op. The source collection is never mutated.
func (u *UnifielderList) MergeWithClb(source *UnifielderList, clb func(field Unifielder) error) error {
	u.mu.Lock()
	defer u.mu.Unlock()

	if source == nil {
		return nil
	}

	source.mu.RLock()
	defer source.mu.RUnlock()

	return u.mergeWithClbNoLock(source.items, clb)
}

// ---------------------------------------------------------------------------
// Immutable accessors
// ---------------------------------------------------------------------------

// GetAfter returns a copy of the elements slice starting at index (inclusive).
// The elements themselves are NOT cloned — the caller must not mutate them.
// Returns nil for an out-of-range index or an empty list.
func (u *UnifielderList) GetAfter(index uint) []Unifielder {
	u.mu.RLock()
	defer u.mu.RUnlock()

	n := len(u.items)

	idx := int(index)
	if idx < 0 || idx >= n {
		return nil
	}

	out := make([]Unifielder, n-idx)
	copy(out, u.items[idx:])

	return out
}

// RemoveAfter truncates the list keeping elements up to and including index.
// An out-of-range index is a no-op.
func (u *UnifielderList) RemoveAfter(index uint) {
	u.mu.Lock()
	defer u.mu.Unlock()

	u.removeAfterNoLock(int(index))
}

// RemoveBefore drops all elements before index, keeping elements from index onwards.
// index == 0 or an out-of-range index is a no-op.
func (u *UnifielderList) RemoveBefore(index uint) {
	u.mu.Lock()
	defer u.mu.Unlock()

	u.removeBeforeNoLock(int(index))
}

// Clear empties the list. Safe to call on an already-empty list.
func (u *UnifielderList) Clear() {
	u.mu.Lock()
	defer u.mu.Unlock()

	u.clearNoLock()
}

// Len returns the current number of elements in the list.
func (u *UnifielderList) Len() int {
	u.mu.RLock()
	defer u.mu.RUnlock()

	return len(u.items)
}

// Items returns a copy of the elements slice. The elements themselves are NOT
// cloned — the caller must not mutate them. Returns an empty slice on an empty list.
func (u *UnifielderList) Items() []Unifielder {
	u.mu.RLock()
	defer u.mu.RUnlock()

	out := make([]Unifielder, len(u.items))
	copy(out, u.items)

	return out
}
