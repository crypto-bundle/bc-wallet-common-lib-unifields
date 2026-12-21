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

// FieldList is a thread-safe collection of [Field] values with list-manipulation
// capabilities. All Add/Merge operations store clones, ensuring that the caller's
// Field values cannot mutate the collection's contents.
//
// Thread safety: FieldList is safe for concurrent access via sync.RWMutex.
// Write methods acquire exclusive Lock; read-only methods (Len, Items, GetAfter)
// acquire shared RLock.
//
// NOTE: Merge and MergeWithClb do NOT support passing the same list as receiver and
// source — the non-reentrant mutex deadlocks.
type FieldList struct {
	items []Field
	mu    sync.RWMutex
}

// NewFieldList creates a new empty FieldList with a zero-length backing slice.
func NewFieldList() *FieldList {
	return &FieldList{
		items: make([]Field, 0),
		mu:    sync.RWMutex{},
	}
}

// Add appends a clone of fld to the list.
func (l *FieldList) Add(fld Field) {
	l.mu.Lock()
	defer l.mu.Unlock()

	l.items = append(l.items, fld.Clone())
}

// AddAll appends clones of all given fields. Empty input is a no-op.
func (l *FieldList) AddAll(flds []Field) {
	l.mu.Lock()
	defer l.mu.Unlock()

	if len(flds) == 0 {
		return
	}

	for i := range flds {
		l.items = append(l.items, flds[i].Clone())
	}
}

// AddAllWithClb appends clones of all given fields, calling clb for each field before
// appending. Aborts early (all-or-nothing) if clb returns an error.
func (l *FieldList) AddAllWithClb(flds []Field, clb func(field Field) error) error {
	l.mu.Lock()
	defer l.mu.Unlock()

	if len(flds) == 0 {
		return nil
	}

	// Intermediate clone buffer — all-or-nothing semantics.
	cloned := make([]Field, len(flds))
	for i := range flds {
		if err := clb(flds[i]); err != nil {
			return err
		}

		cloned[i] = flds[i].Clone()
	}

	l.items = append(l.items, cloned...)

	return nil
}

// Merge appends clones of all items from source. Nil source is a no-op.
// Do NOT pass the same list as receiver and source — it deadlocks (non-reentrant mutex).
func (l *FieldList) Merge(source *FieldList) {
	l.mu.Lock()
	defer l.mu.Unlock()

	if source == nil {
		return
	}

	source.mu.RLock()
	defer source.mu.RUnlock()

	l.mergeNoLock(source.items)
}

// MergeWithClb appends clones of all items from source, calling clb for each field
// before appending. Aborts early (all-or-nothing) if clb returns an error.
// Do NOT pass the same list as receiver and source — it deadlocks (non-reentrant mutex).
func (l *FieldList) MergeWithClb(source *FieldList, clb func(field Field) error) error {
	l.mu.Lock()
	defer l.mu.Unlock()

	if source == nil {
		return nil
	}

	source.mu.RLock()
	defer source.mu.RUnlock()

	return l.mergeWithClbNoLock(source.items, clb)
}

// mergeNoLock appends clones of items. NO LOCK — caller holds it.
func (l *FieldList) mergeNoLock(items []Field) {
	if len(items) == 0 {
		return
	}

	cloned := make([]Field, len(items))
	for i := range items {
		cloned[i] = items[i].Clone()
	}

	l.items = append(l.items, cloned...)
}

// mergeWithClbNoLock appends clones of items with a per-item callback.
// NO LOCK — caller holds it. Aborts early (all-or-nothing).
func (l *FieldList) mergeWithClbNoLock(items []Field, clb func(field Field) error) error {
	if len(items) == 0 {
		return nil
	}

	// Intermediate clone buffer — all-or-nothing semantics.
	cloned := make([]Field, len(items))
	for i := range items {
		if err := clb(items[i]); err != nil {
			return err
		}

		cloned[i] = items[i].Clone()
	}

	l.items = append(l.items, cloned...)

	return nil
}

// GetAfter returns a copy of the items from index onward. Returns nil for an
// out-of-range index.
func (l *FieldList) GetAfter(index uint) []Field {
	l.mu.RLock()
	defer l.mu.RUnlock()

	idx := int(index)
	if idx >= len(l.items) {
		return nil
	}

	out := make([]Field, len(l.items)-idx)
	copy(out, l.items[idx:])

	return out
}

// RemoveAfter keeps the element at index and drops all elements after it.
// Out-of-range index is a no-op.
func (l *FieldList) RemoveAfter(index uint) {
	l.mu.Lock()
	defer l.mu.Unlock()

	idx := int(index)
	if idx >= len(l.items) {
		return
	}

	l.items = l.items[:idx+1]
}

// RemoveBefore keeps the element at index and drops all elements before it.
// Out-of-range index is a no-op.
func (l *FieldList) RemoveBefore(index uint) {
	l.mu.Lock()
	defer l.mu.Unlock()

	idx := int(index)
	if idx <= 0 || idx >= len(l.items) {
		return
	}

	l.items = l.items[idx:]
}

// Clear resets the list to empty.
func (l *FieldList) Clear() {
	l.mu.Lock()
	defer l.mu.Unlock()

	l.items = l.items[:0]
}

// Len returns the number of items in the list.
func (l *FieldList) Len() int {
	l.mu.RLock()
	defer l.mu.RUnlock()

	return len(l.items)
}

// Items returns a copy of the stored items. Mutating the returned slice does not
// affect the list.
func (l *FieldList) Items() []Field {
	l.mu.RLock()
	defer l.mu.RUnlock()

	out := make([]Field, len(l.items))
	copy(out, l.items)

	return out
}
