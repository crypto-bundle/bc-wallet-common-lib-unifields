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

// CallbackFunc is a persistent validation callback registered on a collection
// ([UnifielderStack] or [UnifielderList]) via RegisterCallback/RegisterCallbacks.
// It is invoked for every value about to be added to the collection —
// on Push/Add-style calls and on bulk paths (PushFields, AddAll, Merge) —
// BEFORE the element is cloned and appended. The same semantics as the
// per-push callbacks passed via *WithClb methods apply: a non-nil error
// aborts the operation (all-or-nothing for bulk paths), a nil error allows it.
//
// Invocation order for a single added value: registered callbacks run first,
// in registration order, then the per-push callback passed via a *WithClb
// method (if any).
//
// Callbacks are invoked while the collection write lock is held — a callback
// must NOT call back into the same collection (push/add/pop/...) or it
// deadlocks (same restriction as the existing per-push callbacks).
type CallbackFunc func(field Unifielder) error

// callbackRegistry holds the persistent callbacks of a single collection.
// Push-time invocation works on a snapshot taken under a short read lock, so
// a callback may safely register further callbacks without deadlocking.
type callbackRegistry struct {
	clbs []CallbackFunc
	mu   sync.RWMutex
}

// add appends clb to the registry. A nil clb or a nil registry is a no-op.
func (r *callbackRegistry) add(clb CallbackFunc) {
	if clb == nil || r == nil {
		return
	}

	r.mu.Lock()
	defer r.mu.Unlock()

	r.clbs = append(r.clbs, clb)
}

// snapshot returns a copy of the registered callbacks in registration order,
// or nil when none are registered. A nil registry yields nil.
func (r *callbackRegistry) snapshot() []CallbackFunc {
	if r == nil {
		return nil
	}

	r.mu.RLock()
	defer r.mu.RUnlock()

	if len(r.clbs) == 0 {
		return nil
	}

	out := make([]CallbackFunc, len(r.clbs))
	copy(out, r.clbs)

	return out
}

// run invokes every registered callback for fld in registration order,
// followed by clb (the per-push callback of a *WithClb call, nil on plain
// Push/Add paths). The first non-nil error aborts and is returned.
func (r *callbackRegistry) run(fld Unifielder, clb func(field Unifielder) error) error {
	for _, registeredClb := range r.snapshot() {
		if err := registeredClb(fld); err != nil {
			return err
		}
	}

	if clb != nil {
		if err := clb(fld); err != nil {
			return err
		}
	}

	return nil
}
