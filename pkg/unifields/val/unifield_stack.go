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

// UnifieldStack is a LIFO (Last-In-First-Out) stack backed by a slice of [unifielder.Unifielder].
// The last element pushed is considered the most recent and is returned first by Pop, PopN, GetTop, and Peek.
// All read/pop operations return the [unifielder.Unifielder] interface, enabling polymorphic storage
// of both [val.Unifield] and [ptr.UnifieldPtr]. Empty-stack behavior returns nil — no panics,
// no zero-value structs. Callers must check results before use.
//
// Thread safety: UnifieldStack is safe for concurrent access by multiple goroutines.
// Write methods (Push, PushWithClb, PushFields, PushFieldsWithClb, PushXxx, PushXxxWithClb,
// Pop, PopN, Clear) acquire exclusive Lock;
// read-only methods (Len, GetTop, Peek) acquire shared RLock for concurrent readers.
//
// # Usage Example
//
//	stack := val.NewUnifieldStack()
//	stack.Push(val.String("key", "value"))              // polimorphic (Unifielder)
//	stack.Push(ptr.Int("status", 200))                  // polimorphic (Unifielder)
//	stack.PushInt(42)                                   // typed entry point
//	stack.PushIntWithClb(100, func(field Unifielder) error { ... }) // typed + callback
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

// ---------------------------------------------------------------------------
// Internal helpers — SINGLE generic pusher (NO LOCK, caller holds it)
// ---------------------------------------------------------------------------
// pushNoLockWithClb: validates via callback → clone → append. Shared by ALL typed pushers.
// A nil clb is a no-op. NO LOCK — caller holds it.
func (s *UnifieldStack) pushNoLockWithClb(fld unifielder.Unifielder, clb func(field unifielder.Unifielder) error) error {
	if clb != nil {
		if err := clb(fld); err != nil {
			return err
		}
	}

	s.items = append(s.items, fld.Clone())

	return nil
}

// pushFieldsNoLockWithClb pushes multiple items with intermediate clone buffer (all-or-nothing).
// A nil clb is a no-op. Caller must hold s.mu.Lock(). Not safe externally.
func (s *UnifieldStack) pushFieldsNoLockWithClb(fields []unifielder.Unifielder, clb func(field unifielder.Unifielder) error) error {
	if len(fields) == 0 {
		return nil
	}

	cloned := make([]unifielder.Unifielder, len(fields))
	for i := range fields {
		if clb != nil {
			if err := clb(fields[i]); err != nil {
				return err
			}
		}

		cloned[i] = fields[i].Clone()
	}

	s.items = append(s.items, cloned...)

	return nil
}

// ---------------------------------------------------------------------------
// Public polymorphic pushers — accept pre-prepared Unifielder directly
// ---------------------------------------------------------------------------

func (s *UnifieldStack) Push(fld unifielder.Unifielder) {
	s.mu.Lock()
	defer s.mu.Unlock()

	_ = s.pushNoLockWithClb(fld, nopeCallback)
}

func (s *UnifieldStack) PushWithClb(fld unifielder.Unifielder, clb func(field unifielder.Unifielder) error) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	// nil clb is a no-op — the field is pushed without validation.
	return s.pushNoLockWithClb(fld, clb)
}

// ---------------------------------------------------------------------------
// Bulk push — variadic input, intermediate clone buffer (all-or-nothing)
// ---------------------------------------------------------------------------

func (s *UnifieldStack) PushFields(fields ...unifielder.Unifielder) {
	s.mu.Lock()
	defer s.mu.Unlock()

	_ = s.pushFieldsNoLockWithClb(fields, nopeCallback) // nopeCallback never errors — no panic
}

func (s *UnifieldStack) PushFieldsWithClb(fields []unifielder.Unifielder, clb func(field unifielder.Unifielder) error) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	// nil clb is a no-op — the fields are pushed without validation.
	return s.pushFieldsNoLockWithClb(fields, clb)
}

// ---------------------------------------------------------------------------
// Typed pushers — lock + prepare(factory) → delegate to pushNoLockWithClb
// ---------------------------------------------------------------------------

// --- Int ---

func (s *UnifieldStack) PushInt(value int) {
	s.mu.Lock()
	defer s.mu.Unlock()

	_ = s.pushNoLockWithClb(Int(value), nopeCallback)
}

func (s *UnifieldStack) PushIntWithClb(value int, clb func(field unifielder.Unifielder) error) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	return s.pushNoLockWithClb(Int(value), clb)
}

// --- Int8 ---

func (s *UnifieldStack) PushInt8(value int8) {
	s.mu.Lock()
	defer s.mu.Unlock()

	_ = s.pushNoLockWithClb(Int8(value), nopeCallback)
}

func (s *UnifieldStack) PushInt8WithClb(value int8, clb func(field unifielder.Unifielder) error) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	return s.pushNoLockWithClb(Int8(value), clb)
}

// --- Int16 ---

func (s *UnifieldStack) PushInt16(value int16) {
	s.mu.Lock()
	defer s.mu.Unlock()

	_ = s.pushNoLockWithClb(Int16(value), nopeCallback)
}

func (s *UnifieldStack) PushInt16WithClb(value int16, clb func(field unifielder.Unifielder) error) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	return s.pushNoLockWithClb(Int16(value), clb)
}

// --- Int32 ---

func (s *UnifieldStack) PushInt32(value int32) {
	s.mu.Lock()
	defer s.mu.Unlock()

	_ = s.pushNoLockWithClb(Int32(value), nopeCallback)
}

func (s *UnifieldStack) PushInt32WithClb(value int32, clb func(field unifielder.Unifielder) error) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	return s.pushNoLockWithClb(Int32(value), clb)
}

// --- Int64 ---

func (s *UnifieldStack) PushInt64(value int64) {
	s.mu.Lock()
	defer s.mu.Unlock()

	_ = s.pushNoLockWithClb(Int64(value), nopeCallback)
}

func (s *UnifieldStack) PushInt64WithClb(value int64, clb func(field unifielder.Unifielder) error) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	return s.pushNoLockWithClb(Int64(value), clb)
}

// --- Uint ---

func (s *UnifieldStack) PushUint(value uint) {
	s.mu.Lock()
	defer s.mu.Unlock()

	_ = s.pushNoLockWithClb(Uint(value), nopeCallback)
}

func (s *UnifieldStack) PushUintWithClb(value uint, clb func(field unifielder.Unifielder) error) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	return s.pushNoLockWithClb(Uint(value), clb)
}

// --- Uint8 ---

func (s *UnifieldStack) PushUint8(value uint8) {
	s.mu.Lock()
	defer s.mu.Unlock()

	_ = s.pushNoLockWithClb(Uint8(value), nopeCallback)
}

func (s *UnifieldStack) PushUint8WithClb(value uint8, clb func(field unifielder.Unifielder) error) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	return s.pushNoLockWithClb(Uint8(value), clb)
}

// --- Uint16 ---

func (s *UnifieldStack) PushUint16(value uint16) {
	s.mu.Lock()
	defer s.mu.Unlock()

	_ = s.pushNoLockWithClb(Uint16(value), nopeCallback)
}

func (s *UnifieldStack) PushUint16WithClb(value uint16, clb func(field unifielder.Unifielder) error) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	return s.pushNoLockWithClb(Uint16(value), clb)
}

// --- Uint32 ---

func (s *UnifieldStack) PushUint32(value uint32) {
	s.mu.Lock()
	defer s.mu.Unlock()

	_ = s.pushNoLockWithClb(Uint32(value), nopeCallback)
}

func (s *UnifieldStack) PushUint32WithClb(value uint32, clb func(field unifielder.Unifielder) error) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	return s.pushNoLockWithClb(Uint32(value), clb)
}

// --- Uint64 ---

func (s *UnifieldStack) PushUint64(value uint64) {
	s.mu.Lock()
	defer s.mu.Unlock()

	_ = s.pushNoLockWithClb(Uint64(value), nopeCallback)
}

func (s *UnifieldStack) PushUint64WithClb(value uint64, clb func(field unifielder.Unifielder) error) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	return s.pushNoLockWithClb(Uint64(value), clb)
}

// --- Float32 ---

func (s *UnifieldStack) PushFloat32(value float32) {
	s.mu.Lock()
	defer s.mu.Unlock()

	_ = s.pushNoLockWithClb(Float32(value), nopeCallback)
}

func (s *UnifieldStack) PushFloat32WithClb(value float32, clb func(field unifielder.Unifielder) error) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	return s.pushNoLockWithClb(Float32(value), clb)
}

// --- Float64 ---

func (s *UnifieldStack) PushFloat64(value float64) {
	s.mu.Lock()
	defer s.mu.Unlock()

	_ = s.pushNoLockWithClb(Float64(value), nopeCallback)
}

func (s *UnifieldStack) PushFloat64WithClb(value float64, clb func(field unifielder.Unifielder) error) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	return s.pushNoLockWithClb(Float64(value), clb)
}

// --- String ---

func (s *UnifieldStack) PushStr(value string) {
	s.mu.Lock()
	defer s.mu.Unlock()

	_ = s.pushNoLockWithClb(String(value), nopeCallback)
}

func (s *UnifieldStack) PushStrWithClb(value string, clb func(field unifielder.Unifielder) error) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	return s.pushNoLockWithClb(String(value), clb)
}

// --- Error ---

func (s *UnifieldStack) PushErr(value error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	_ = s.pushNoLockWithClb(Err(value), nopeCallback)
}

func (s *UnifieldStack) PushErrWithClb(value error, clb func(field unifielder.Unifielder) error) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	return s.pushNoLockWithClb(Err(value), clb)
}

// --- Time ---

func (s *UnifieldStack) PushTime(value time.Time) {
	s.mu.Lock()
	defer s.mu.Unlock()

	_ = s.pushNoLockWithClb(Time(value), nopeCallback)
}

func (s *UnifieldStack) PushTimeWithClb(value time.Time, clb func(field unifielder.Unifielder) error) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	return s.pushNoLockWithClb(Time(value), clb)
}

// ---------------------------------------------------------------------------
// Pop / PopN / Flush — remove and return
// ---------------------------------------------------------------------------

func (s *UnifieldStack) Pop() unifielder.Unifielder { //nolint:ireturn
	s.mu.Lock()
	defer s.mu.Unlock()

	return s.pop()
}

func (s *UnifieldStack) pop() unifielder.Unifielder { //nolint:ireturn
	n := len(s.items)
	if n == 0 {
		return nil
	}

	idx := n - 1
	result := s.items[idx].Clone()
	returnValToPool(s.items[idx])
	s.items = s.items[:idx]

	return result
}

func (s *UnifieldStack) PopField() unifielder.Unifielder { //nolint:ireturn
	return s.Pop()
}

func (s *UnifieldStack) PopN(count int) []unifielder.Unifielder {
	s.mu.Lock()
	defer s.mu.Unlock()

	return s.popNNolockInt(count)
}

func (s *UnifieldStack) popNNolockInt(count int) []unifielder.Unifielder {
	if count <= 0 || len(s.items) == 0 {
		return nil
	}

	if count >= len(s.items) {
		result := make([]unifielder.Unifielder, len(s.items))
		for i := range s.items {
			result[i] = s.items[i].Clone()
			returnValToPool(s.items[i])
		}

		s.items = s.items[:0]

		return result
	}

	startIdx := len(s.items) - count

	result := make([]unifielder.Unifielder, count)
	for i := startIdx; i < len(s.items); i++ {
		result[i-startIdx] = s.items[i].Clone()
		returnValToPool(s.items[i])
	}

	s.items = s.items[:startIdx]

	return result
}

// ---------------------------------------------------------------------------
// Read-only / Clear
// ---------------------------------------------------------------------------

func (s *UnifieldStack) Clear() {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.clearNoLock()
}

func (s *UnifieldStack) clearNoLock() {
	for _, item := range s.items {
		returnValToPool(item)
	}

	s.items = s.items[:0]
}

func (s *UnifieldStack) Len() int {
	s.mu.RLock()
	defer s.mu.RUnlock()

	return s.lenNoLock()
}

func (s *UnifieldStack) lenNoLock() int {
	return len(s.items)
}

func (s *UnifieldStack) GetTop() unifielder.Unifielder { //nolint:ireturn
	s.mu.RLock()
	defer s.mu.RUnlock()

	return s.getTopNoLock()
}

func (s *UnifieldStack) getTopNoLock() unifielder.Unifielder { //nolint:ireturn
	n := len(s.items)
	if n == 0 {
		return nil
	}

	return s.items[n-1]
}

func (s *UnifieldStack) Peek() unifielder.Unifielder { //nolint:ireturn
	return s.GetTop()
}

func (s *UnifieldStack) Flush() []unifielder.Unifielder {
	s.mu.Lock()
	defer s.mu.Unlock()

	return s.flush()
}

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
