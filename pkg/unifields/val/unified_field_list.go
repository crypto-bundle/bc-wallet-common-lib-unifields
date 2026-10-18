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

func (u *UnitfieldList) AddWithClb(fld unifielder.Unifielder, clb func(field unifielder.Unifielder) error) error {
	u.mu.Lock()
	defer u.mu.Unlock()

	return u.addNoLockWithClb(fld, clb)
}

func (u *UnitfieldList) addNoLockWithClb(fld unifielder.Unifielder, clb func(field unifielder.Unifielder) error) error {
	if err := clb(fld); err != nil {
		return err
	}

	c := fld.Clone()
	u.items = append(u.items, c)

	return nil
}

// ---------------------------------------------------------------------------
// Internal helpers — pair pattern (non-exported, NO LOCK — caller holds it)
// ---------------------------------------------------------------------------
// Design: публичные методы ТОЛЬКО делают lock + делегируют внутренним хелперам.
// Внутренние хелперы НЕ делают блокировку и НЕ содержат логику создания Unifield.
// Это позволяет вызывать _NoLock из других внутренних методов (например, Merge вызывает mergeWithClbNoLock).

// --- String ---

func (u *UnitfieldList) addStrNoLock(value string) {
	u.items = append(u.items, String(value))
}

func (u *UnitfieldList) addStrWithClbNoLock(value string, clb func(field unifielder.Unifielder) error) error {
	field := String(value)
	if err := clb(field); err != nil {
		return err
	}
	u.items = append(u.items, field)
	return nil
}

// --- Int ---

func (u *UnitfieldList) addIntNoLock(value int) {
	u.items = append(u.items, Int(value))
}

func (u *UnitfieldList) addIntWithClbNoLock(value int, clb func(field unifielder.Unifielder) error) error {
	field := Int(value)
	if err := clb(field); err != nil {
		return err
	}
	u.items = append(u.items, field)
	return nil
}

// --- Int8 ---

func (u *UnitfieldList) addInt8NoLock(value int8) {
	u.items = append(u.items, Int8(value))
}

func (u *UnitfieldList) addInt8WithClbNoLock(value int8, clb func(field unifielder.Unifielder) error) error {
	field := Int8(value)
	if err := clb(field); err != nil {
		return err
	}
	u.items = append(u.items, field)
	return nil
}

// --- Int16 ---

func (u *UnitfieldList) addInt16NoLock(value int16) {
	u.items = append(u.items, Int16(value))
}

func (u *UnitfieldList) addInt16WithClbNoLock(value int16, clb func(field unifielder.Unifielder) error) error {
	field := Int16(value)
	if err := clb(field); err != nil {
		return err
	}
	u.items = append(u.items, field)
	return nil
}

// --- Int32 ---

func (u *UnitfieldList) addInt32NoLock(value int32) {
	u.items = append(u.items, Int32(value))
}

func (u *UnitfieldList) addInt32WithClbNoLock(value int32, clb func(field unifielder.Unifielder) error) error {
	field := Int32(value)
	if err := clb(field); err != nil {
		return err
	}
	u.items = append(u.items, field)
	return nil
}

// --- Int64 ---

func (u *UnitfieldList) addInt64NoLock(value int64) {
	u.items = append(u.items, Int64(value))
}

func (u *UnitfieldList) addInt64WithClbNoLock(value int64, clb func(field unifielder.Unifielder) error) error {
	field := Int64(value)
	if err := clb(field); err != nil {
		return err
	}
	u.items = append(u.items, field)
	return nil
}

// --- Uint ---

func (u *UnitfieldList) addUintNoLock(value uint) {
	u.items = append(u.items, Uint(value))
}

func (u *UnitfieldList) addUintWithClbNoLock(value uint, clb func(field unifielder.Unifielder) error) error {
	field := Uint(value)
	if err := clb(field); err != nil {
		return err
	}
	u.items = append(u.items, field)
	return nil
}

// --- Uint8 ---

func (u *UnitfieldList) addUint8NoLock(value uint8) {
	u.items = append(u.items, Uint8(value))
}

func (u *UnitfieldList) addUint8WithClbNoLock(value uint8, clb func(field unifielder.Unifielder) error) error {
	field := Uint8(value)
	if err := clb(field); err != nil {
		return err
	}
	u.items = append(u.items, field)
	return nil
}

// --- Uint16 ---

func (u *UnitfieldList) addUint16NoLock(value uint16) {
	u.items = append(u.items, Uint16(value))
}

func (u *UnitfieldList) addUint16WithClbNoLock(value uint16, clb func(field unifielder.Unifielder) error) error {
	field := Uint16(value)
	if err := clb(field); err != nil {
		return err
	}
	u.items = append(u.items, field)
	return nil
}

// --- Uint32 ---

func (u *UnitfieldList) addUint32NoLock(value uint32) {
	u.items = append(u.items, Uint32(value))
}

func (u *UnitfieldList) addUint32WithClbNoLock(value uint32, clb func(field unifielder.Unifielder) error) error {
	field := Uint32(value)
	if err := clb(field); err != nil {
		return err
	}
	u.items = append(u.items, field)
	return nil
}

// --- Uint64 ---

func (u *UnitfieldList) addUint64NoLock(value uint64) {
	u.items = append(u.items, Uint64(value))
}

func (u *UnitfieldList) addUint64WithClbNoLock(value uint64, clb func(field unifielder.Unifielder) error) error {
	field := Uint64(value)
	if err := clb(field); err != nil {
		return err
	}
	u.items = append(u.items, field)
	return nil
}

// --- Float32 ---

func (u *UnitfieldList) addFloat32NoLock(value float32) {
	u.items = append(u.items, Float32(value))
}

func (u *UnitfieldList) addFloat32WithClbNoLock(value float32, clb func(field unifielder.Unifielder) error) error {
	field := Float32(value)
	if err := clb(field); err != nil {
		return err
	}
	u.items = append(u.items, field)
	return nil
}

// --- Float64 ---

func (u *UnitfieldList) addFloat64NoLock(value float64) {
	u.items = append(u.items, Float64(value))
}

func (u *UnitfieldList) addFloat64WithClbNoLock(value float64, clb func(field unifielder.Unifielder) error) error {
	field := Float64(value)
	if err := clb(field); err != nil {
		return err
	}
	u.items = append(u.items, field)
	return nil
}

// --- Error ---

func (u *UnitfieldList) addErrNoLock(value error) {
	u.items = append(u.items, Err(value))
}

func (u *UnitfieldList) addErrWithClbNoLock(value error, clb func(field unifielder.Unifielder) error) error {
	field := Err(value)
	if err := clb(field); err != nil {
		return err
	}
	u.items = append(u.items, field)
	return nil
}

// --- Time ---

func (u *UnitfieldList) addTimeNoLock(value time.Time) {
	u.items = append(u.items, Time(value))
}

func (u *UnitfieldList) addTimeWithClbNoLock(value time.Time, clb func(field unifielder.Unifielder) error) error {
	field := Time(value)
	if err := clb(field); err != nil {
		return err
	}
	u.items = append(u.items, field)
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

func (u *UnitfieldList) addAllNoLock(flds []unifielder.Unifielder) {
	for _, item := range flds {
		u.items = append(u.items, item.Clone())
	}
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
// Public typed adders — thin wrappers (lock + delegate to internal helper)
// ---------------------------------------------------------------------------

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

func (u *UnitfieldList) AddInt8(value int8) {
	u.mu.Lock()
	defer u.mu.Unlock()
	u.addInt8NoLock(value)
}

func (u *UnitfieldList) AddInt16(value int16) {
	u.mu.Lock()
	defer u.mu.Unlock()
	u.addInt16NoLock(value)
}

func (u *UnitfieldList) AddInt32(value int32) {
	u.mu.Lock()
	defer u.mu.Unlock()
	u.addInt32NoLock(value)
}

func (u *UnitfieldList) AddInt64(value int64) {
	u.mu.Lock()
	defer u.mu.Unlock()
	u.addInt64NoLock(value)
}

func (u *UnitfieldList) AddUint(value uint) {
	u.mu.Lock()
	defer u.mu.Unlock()
	u.addUintNoLock(value)
}

func (u *UnitfieldList) AddUint8(value uint8) {
	u.mu.Lock()
	defer u.mu.Unlock()
	u.addUint8NoLock(value)
}

func (u *UnitfieldList) AddUint16(value uint16) {
	u.mu.Lock()
	defer u.mu.Unlock()
	u.addUint16NoLock(value)
}

func (u *UnitfieldList) AddUint32(value uint32) {
	u.mu.Lock()
	defer u.mu.Unlock()
	u.addUint32NoLock(value)
}

func (u *UnitfieldList) AddUint64(value uint64) {
	u.mu.Lock()
	defer u.mu.Unlock()
	u.addUint64NoLock(value)
}

func (u *UnitfieldList) AddFloat32(value float32) {
	u.mu.Lock()
	defer u.mu.Unlock()
	u.addFloat32NoLock(value)
}

func (u *UnitfieldList) AddFloat64(value float64) {
	u.mu.Lock()
	defer u.mu.Unlock()
	u.addFloat64NoLock(value)
}

func (u *UnitfieldList) AddErr(value error) {
	u.mu.Lock()
	defer u.mu.Unlock()
	u.addErrNoLock(value)
}

func (u *UnitfieldList) AddTime(value time.Time) {
	u.mu.Lock()
	defer u.mu.Unlock()
	u.addTimeNoLock(value)
}

func (u *UnitfieldList) AddInt8WithClb(value int8, clb func(field unifielder.Unifielder) error) error {
	u.mu.Lock()
	defer u.mu.Unlock()
	return u.addInt8WithClbNoLock(value, clb)
}

func (u *UnitfieldList) AddInt16WithClb(value int16, clb func(field unifielder.Unifielder) error) error {
	u.mu.Lock()
	defer u.mu.Unlock()
	return u.addInt16WithClbNoLock(value, clb)
}

func (u *UnitfieldList) AddInt32WithClb(value int32, clb func(field unifielder.Unifielder) error) error {
	u.mu.Lock()
	defer u.mu.Unlock()
	return u.addInt32WithClbNoLock(value, clb)
}

func (u *UnitfieldList) AddInt64WithClb(value int64, clb func(field unifielder.Unifielder) error) error {
	u.mu.Lock()
	defer u.mu.Unlock()
	return u.addInt64WithClbNoLock(value, clb)
}

func (u *UnitfieldList) AddUintWithClb(value uint, clb func(field unifielder.Unifielder) error) error {
	u.mu.Lock()
	defer u.mu.Unlock()
	return u.addUintWithClbNoLock(value, clb)
}

func (u *UnitfieldList) AddUint8WithClb(value uint8, clb func(field unifielder.Unifielder) error) error {
	u.mu.Lock()
	defer u.mu.Unlock()
	return u.addUint8WithClbNoLock(value, clb)
}

func (u *UnitfieldList) AddUint16WithClb(value uint16, clb func(field unifielder.Unifielder) error) error {
	u.mu.Lock()
	defer u.mu.Unlock()
	return u.addUint16WithClbNoLock(value, clb)
}

func (u *UnitfieldList) AddUint32WithClb(value uint32, clb func(field unifielder.Unifielder) error) error {
	u.mu.Lock()
	defer u.mu.Unlock()
	return u.addUint32WithClbNoLock(value, clb)
}

func (u *UnitfieldList) AddUint64WithClb(value uint64, clb func(field unifielder.Unifielder) error) error {
	u.mu.Lock()
	defer u.mu.Unlock()
	return u.addUint64WithClbNoLock(value, clb)
}

func (u *UnitfieldList) AddFloat32WithClb(value float32, clb func(field unifielder.Unifielder) error) error {
	u.mu.Lock()
	defer u.mu.Unlock()
	return u.addFloat32WithClbNoLock(value, clb)
}

func (u *UnitfieldList) AddFloat64WithClb(value float64, clb func(field unifielder.Unifielder) error) error {
	u.mu.Lock()
	defer u.mu.Unlock()
	return u.addFloat64WithClbNoLock(value, clb)
}

func (u *UnitfieldList) AddErrWithClb(value error, clb func(field unifielder.Unifielder) error) error {
	u.mu.Lock()
	defer u.mu.Unlock()
	return u.addErrWithClbNoLock(value, clb)
}

func (u *UnitfieldList) AddTimeWithClb(value time.Time, clb func(field unifielder.Unifielder) error) error {
	u.mu.Lock()
	defer u.mu.Unlock()
	return u.addTimeWithClbNoLock(value, clb)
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
