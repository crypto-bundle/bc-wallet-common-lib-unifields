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
	"time"

	unifielder "github.com/crypto-bundle/bc-wallet-common-lib-unifields/pkg/unifields/unifielder"
)

// nopeCallback is a no-op callback used by refactored methods delegating to _WithClb variants.
var nopeCallback = func(field unifielder.Unifielder) error { //nolint:gochecknoglobals // intentionally global
	return nil
}

// UnitfieldList is an immutable collection supporting both val.Unifield and ptr.UnifieldPtr
// via the shared [Unifielder] interface. External users cannot mutate internal state — all Add
// operations store clones, ensuring that modifying a returned Unifielder does not affect
// the collection's contents.
type UnitfieldList struct {
	items []unifielder.Unifielder
	mu    sync.RWMutex
}

// NewUnitfieldList creates a new empty UnitfieldList with zero-length items slice.
func NewUnitfieldList() *UnitfieldList {
	return &UnitfieldList{items: make([]unifielder.Unifielder, 0)}
}

// Add appends a clone of the given Unifielder to the collection.
// Accepts both val.Unifield and ptr.UnifieldPtr implementations.
func (u *UnitfieldList) Add(fld unifielder.Unifielder) {
	u.mu.Lock()
	defer u.mu.Unlock()

	_ = u.addNoLockWithClb(fld, nopeCallback)
}

// AddWithClb is a universal entry point: accepts any Unifielder and calls clb before cloning/appending.
// Lock acquired internally; returns error if clb aborts.
func (u *UnitfieldList) AddWithClb(fld unifielder.Unifielder, clb func(field unifielder.Unifielder) error) error {
	u.mu.Lock()
	defer u.mu.Unlock()

	return u.addNoLockWithClb(fld, clb)
}

// addNoLockWithClb is the SINGLE internal helper shared by ALL typed adders.
// Takes a PREPARED Unifielder and delegates: validate → clone → append.
// NO LOCK — caller holds it. Returns error if callback aborts.
func (u *UnitfieldList) addNoLockWithClb(fld unifielder.Unifielder, clb func(field unifielder.Unifielder) error) error {
	if err := clb(fld); err != nil {
		return err
	}

	c := fld.Clone()

	u.items = append(u.items, c)

	return nil
}

// ---------------------------------------------------------------------------
// Bulk helpers — NO LOCK, caller holds it
// ---------------------------------------------------------------------------

func (u *UnitfieldList) addAllWithClbNoLock(flds []unifielder.Unifielder, clb func(field unifielder.Unifielder) error) error {
	if len(flds) == 0 {
		return nil
	}

	// Intermediate clone buffer — all-or-nothing semantics
	cloned := make([]unifielder.Unifielder, len(flds))
	for i := range flds {
		if err := clb(flds[i]); err != nil {
			return err
		}

		cloned[i] = flds[i].Clone()
	}

	u.items = append(u.items, cloned...)

	return nil
}

func (u *UnitfieldList) mergeWithClbNoLock(items []unifielder.Unifielder, clb func(field unifielder.Unifielder) error) error {
	if len(items) == 0 {
		return nil
	}

	// Intermediate clone buffer — all-or-nothing semantics
	cloned := make([]unifielder.Unifielder, len(items))
	for i := range items {
		if err := clb(items[i]); err != nil {
			return err
		}

		cloned[i] = items[i].Clone()
	}

	u.items = append(u.items, cloned...)

	return nil
}

// ---------------------------------------------------------------------------
// Public typed adders — lock + prepare(Unifielder factory) → delegate to addNoLockWithClb
// ---------------------------------------------------------------------------

// --- String ---

func (u *UnitfieldList) AddStr(value string) {
	u.mu.Lock()
	defer u.mu.Unlock()

	_ = u.addNoLockWithClb(String(value), nopeCallback)
}

func (u *UnitfieldList) AddStrWithClb(value string, clb func(field unifielder.Unifielder) error) error {
	u.mu.Lock()
	defer u.mu.Unlock()

	return u.addNoLockWithClb(String(value), clb)
}

// --- Int ---

func (u *UnitfieldList) AddInt(value int) {
	u.mu.Lock()
	defer u.mu.Unlock()

	_ = u.addNoLockWithClb(Int(value), nopeCallback)
}

func (u *UnitfieldList) AddIntWithClb(value int, clb func(field unifielder.Unifielder) error) error {
	u.mu.Lock()
	defer u.mu.Unlock()

	return u.addNoLockWithClb(Int(value), clb)
}

// --- Int8 ---

func (u *UnitfieldList) AddInt8(value int8) {
	u.mu.Lock()
	defer u.mu.Unlock()

	_ = u.addNoLockWithClb(Int8(value), nopeCallback)
}

func (u *UnitfieldList) AddInt8WithClb(value int8, clb func(field unifielder.Unifielder) error) error {
	u.mu.Lock()
	defer u.mu.Unlock()

	return u.addNoLockWithClb(Int8(value), clb)
}

// --- Int16 ---

func (u *UnitfieldList) AddInt16(value int16) {
	u.mu.Lock()
	defer u.mu.Unlock()

	_ = u.addNoLockWithClb(Int16(value), nopeCallback)
}

func (u *UnitfieldList) AddInt16WithClb(value int16, clb func(field unifielder.Unifielder) error) error {
	u.mu.Lock()
	defer u.mu.Unlock()

	return u.addNoLockWithClb(Int16(value), clb)
}

// --- Int32 ---

func (u *UnitfieldList) AddInt32(value int32) {
	u.mu.Lock()
	defer u.mu.Unlock()

	_ = u.addNoLockWithClb(Int32(value), nopeCallback)
}

func (u *UnitfieldList) AddInt32WithClb(value int32, clb func(field unifielder.Unifielder) error) error {
	u.mu.Lock()
	defer u.mu.Unlock()

	return u.addNoLockWithClb(Int32(value), clb)
}

// --- Int64 ---

func (u *UnitfieldList) AddInt64(value int64) {
	u.mu.Lock()
	defer u.mu.Unlock()

	_ = u.addNoLockWithClb(Int64(value), nopeCallback)
}

func (u *UnitfieldList) AddInt64WithClb(value int64, clb func(field unifielder.Unifielder) error) error {
	u.mu.Lock()
	defer u.mu.Unlock()

	return u.addNoLockWithClb(Int64(value), clb)
}

// --- Uint ---

func (u *UnitfieldList) AddUint(value uint) {
	u.mu.Lock()
	defer u.mu.Unlock()

	_ = u.addNoLockWithClb(Uint(value), nopeCallback)
}

func (u *UnitfieldList) AddUintWithClb(value uint, clb func(field unifielder.Unifielder) error) error {
	u.mu.Lock()
	defer u.mu.Unlock()

	return u.addNoLockWithClb(Uint(value), clb)
}

// --- Uint8 ---

func (u *UnitfieldList) AddUint8(value uint8) {
	u.mu.Lock()
	defer u.mu.Unlock()

	_ = u.addNoLockWithClb(Uint8(value), nopeCallback)
}

func (u *UnitfieldList) AddUint8WithClb(value uint8, clb func(field unifielder.Unifielder) error) error {
	u.mu.Lock()
	defer u.mu.Unlock()

	return u.addNoLockWithClb(Uint8(value), clb)
}

// --- Uint16 ---

func (u *UnitfieldList) AddUint16(value uint16) {
	u.mu.Lock()
	defer u.mu.Unlock()

	_ = u.addNoLockWithClb(Uint16(value), nopeCallback)
}

func (u *UnitfieldList) AddUint16WithClb(value uint16, clb func(field unifielder.Unifielder) error) error {
	u.mu.Lock()
	defer u.mu.Unlock()

	return u.addNoLockWithClb(Uint16(value), clb)
}

// --- Uint32 ---

func (u *UnitfieldList) AddUint32(value uint32) {
	u.mu.Lock()
	defer u.mu.Unlock()

	_ = u.addNoLockWithClb(Uint32(value), nopeCallback)
}

func (u *UnitfieldList) AddUint32WithClb(value uint32, clb func(field unifielder.Unifielder) error) error {
	u.mu.Lock()
	defer u.mu.Unlock()

	return u.addNoLockWithClb(Uint32(value), clb)
}

// --- Uint64 ---

func (u *UnitfieldList) AddUint64(value uint64) {
	u.mu.Lock()
	defer u.mu.Unlock()

	_ = u.addNoLockWithClb(Uint64(value), nopeCallback)
}

func (u *UnitfieldList) AddUint64WithClb(value uint64, clb func(field unifielder.Unifielder) error) error {
	u.mu.Lock()
	defer u.mu.Unlock()

	return u.addNoLockWithClb(Uint64(value), clb)
}

// --- Float32 ---

func (u *UnitfieldList) AddFloat32(value float32) {
	u.mu.Lock()
	defer u.mu.Unlock()

	_ = u.addNoLockWithClb(Float32(value), nopeCallback)
}

func (u *UnitfieldList) AddFloat32WithClb(value float32, clb func(field unifielder.Unifielder) error) error {
	u.mu.Lock()
	defer u.mu.Unlock()

	return u.addNoLockWithClb(Float32(value), clb)
}

// --- Float64 ---

func (u *UnitfieldList) AddFloat64(value float64) {
	u.mu.Lock()
	defer u.mu.Unlock()

	_ = u.addNoLockWithClb(Float64(value), nopeCallback)
}

func (u *UnitfieldList) AddFloat64WithClb(value float64, clb func(field unifielder.Unifielder) error) error {
	u.mu.Lock()
	defer u.mu.Unlock()

	return u.addNoLockWithClb(Float64(value), clb)
}

// --- Error ---

func (u *UnitfieldList) AddErr(value error) {
	u.mu.Lock()
	defer u.mu.Unlock()

	_ = u.addNoLockWithClb(Err(value), nopeCallback)
}

func (u *UnitfieldList) AddErrWithClb(value error, clb func(field unifielder.Unifielder) error) error {
	u.mu.Lock()
	defer u.mu.Unlock()

	return u.addNoLockWithClb(Err(value), clb)
}

// --- Time ---

func (u *UnitfieldList) AddTime(value time.Time) {
	u.mu.Lock()
	defer u.mu.Unlock()

	_ = u.addNoLockWithClb(Time(value), nopeCallback)
}

func (u *UnitfieldList) AddTimeWithClb(value time.Time, clb func(field unifielder.Unifielder) error) error {
	u.mu.Lock()
	defer u.mu.Unlock()

	return u.addNoLockWithClb(Time(value), clb)
}

// ---------------------------------------------------------------------------
// Public bulk operations — thin wrappers (lock + delegate, NO PANIC with noop)
// ---------------------------------------------------------------------------

func (u *UnitfieldList) AddAll(flds []unifielder.Unifielder) {
	u.mu.Lock()
	defer u.mu.Unlock()

	if len(flds) == 0 {
		return
	}

	for _, item := range flds {
		u.items = append(u.items, item.Clone())
	}
}

func (u *UnitfieldList) AddAllWithClb(flds []unifielder.Unifielder, clb func(field unifielder.Unifielder) error) error {
	u.mu.Lock()
	defer u.mu.Unlock()

	return u.addAllWithClbNoLock(flds, clb)
}

func (u *UnitfieldList) Merge(source *UnitfieldList) {
	u.mu.Lock()
	defer u.mu.Unlock()

	if source == nil {
		return
	}

	source.mu.RLock()
	defer source.mu.RUnlock()

	_ = u.mergeWithClbNoLock(source.items, nopeCallback) // nopeCallback never errors — no panic
}

func (u *UnitfieldList) MergeWithClb(source *UnitfieldList, clb func(field unifielder.Unifielder) error) error {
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

func (u *UnitfieldList) GetAfter(index uint) []unifielder.Unifielder {
	u.mu.RLock()
	defer u.mu.RUnlock()

	n := len(u.items)

	idx := int(index)
	if idx < 0 || idx >= n {
		return nil
	}

	out := make([]unifielder.Unifielder, n-idx)
	copy(out, u.items[idx:])

	return out
}

func (u *UnitfieldList) RemoveAfter(index uint) {
	u.mu.Lock()
	defer u.mu.Unlock()

	u.removeAfterNoLock(int(index))
}

func (u *UnitfieldList) removeAfterNoLock(index int) {
	n := len(u.items)

	idx := index
	if idx < 0 || idx >= n {
		return
	}

	for i := idx + 1; i < n; i++ {
		returnValToPool(u.items[i])
	}

	u.items = u.items[:idx+1]
}

func (u *UnitfieldList) RemoveBefore(index uint) {
	u.mu.Lock()
	defer u.mu.Unlock()

	u.removeBeforeNoLock(int(index))
}

func (u *UnitfieldList) removeBeforeNoLock(index int) {
	n := len(u.items)

	idx := index
	if idx <= 0 || idx >= n {
		return
	}

	for _, item := range u.items[:idx] {
		returnValToPool(item)
	}

	u.items = u.items[idx:]
}

func (u *UnitfieldList) clearNoLock() {
	for _, item := range u.items {
		returnValToPool(item)
	}

	u.items = u.items[:0]
}

func (u *UnitfieldList) Clear() {
	u.mu.Lock()
	defer u.mu.Unlock()

	u.clearNoLock()
}

func (u *UnitfieldList) Len() int {
	u.mu.RLock()
	defer u.mu.RUnlock()

	return len(u.items)
}

func (u *UnitfieldList) Items() []unifielder.Unifielder {
	u.mu.RLock()
	defer u.mu.RUnlock()

	out := make([]unifielder.Unifielder, len(u.items))
	copy(out, u.items)

	return out
}
