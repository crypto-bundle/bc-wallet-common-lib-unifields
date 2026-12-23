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

package unifields_test

import (
	"errors"
	"fmt"
	"slices"
	"sync"
	"sync/atomic"
	"testing"

	unifields "github.com/crypto-bundle/bc-wallet-common-lib-unifields/pkg/unifields"
	"github.com/crypto-bundle/bc-wallet-common-lib-unifields/pkg/unifields/val"
)

// ---------------------------------------------------------------------------
// Helpers
// ---------------------------------------------------------------------------

// callbackRecorder collects callback invocation names in order (thread-safe).
type callbackRecorder struct {
	mu    sync.Mutex
	calls []string
}

func (r *callbackRecorder) record(name string) unifields.CallbackFunc {
	return func(_ unifields.Unifielder) error {
		r.mu.Lock()
		defer r.mu.Unlock()

		r.calls = append(r.calls, name)

		return nil
	}
}

func (r *callbackRecorder) snapshot() []string {
	r.mu.Lock()
	defer r.mu.Unlock()

	out := make([]string, len(r.calls))
	copy(out, r.calls)

	return out
}

func mustMarshalStr(t *testing.T, fld unifields.Unifielder) string {
	t.Helper()

	var got string
	if err := fld.MarshalToStr(&got); err != nil {
		t.Fatalf("MarshalToStr failed: %v", err)
	}

	return got
}

// ---------------------------------------------------------------------------
// UnifielderStack — persistent callback registration
// ---------------------------------------------------------------------------

func TestUnifielderStack_RegisterCallback_MultipleCallbacksInvokedPerPush(t *testing.T) {
	t.Parallel()

	stack := unifields.NewUnifielderStack()

	var firstCalls, secondCalls int
	stack.RegisterCallback(func(_ unifields.Unifielder) error {
		firstCalls++

		return nil
	})
	stack.RegisterCallback(func(_ unifields.Unifielder) error {
		secondCalls++

		return nil
	})

	// Plain Push — registered callbacks fire without any per-push callback.
	_ = stack.Push(val.String("one"))
	if firstCalls != 1 || secondCalls != 1 {
		t.Fatalf("expected both callbacks once after Push, got %d and %d", firstCalls, secondCalls)
	}

	// PushWithClb — registered callbacks fire in addition to the per-push one.
	err := stack.PushWithClb(val.String("two"), func(_ unifields.Unifielder) error {
		return nil
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if firstCalls != 2 || secondCalls != 2 {
		t.Fatalf("expected both callbacks twice, got %d and %d", firstCalls, secondCalls)
	}

	if stack.Len() != 2 {
		t.Fatalf("expected Len() == 2, got %d", stack.Len())
	}
}

func TestUnifielderStack_RegisterCallback_InvocationOrder(t *testing.T) {
	t.Parallel()

	stack := unifields.NewUnifielderStack()
	recorder := &callbackRecorder{}

	stack.RegisterCallback(recorder.record("first"))
	stack.RegisterCallback(recorder.record("second"))

	err := stack.PushWithClb(val.String("value"), func(fld unifields.Unifielder) error {
		if got := mustMarshalStr(t, fld); got != "value" {
			t.Errorf("per-push callback: got %q, want %q", got, "value")
		}

		recorder.mu.Lock()
		recorder.calls = append(recorder.calls, "per-push")
		recorder.mu.Unlock()

		return nil
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	want := []string{"first", "second", "per-push"}
	got := recorder.snapshot()
	if len(got) != len(want) {
		t.Fatalf("expected %d calls, got %d: %v", len(want), len(got), got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("call %d: got %q, want %q (full order: %v)", i, got[i], want[i], got)
		}
	}
}

func TestUnifielderStack_RegisterCallback_BatchInvocationOrder(t *testing.T) {
	t.Parallel()

	stack := unifields.NewUnifielderStack()
	recorder := &callbackRecorder{}

	stack.RegisterCallback(recorder.record("registered"))

	err := stack.PushFieldsWithClb(
		[]unifields.Unifielder{val.String("one"), val.String("two")},
		func(_ unifields.Unifielder) error {
			recorder.mu.Lock()
			recorder.calls = append(recorder.calls, "per-push")
			recorder.mu.Unlock()

			return nil
		},
	)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// Registered callbacks run for every field, before the per-push one.
	want := []string{
		"registered", "per-push",
		"registered", "per-push",
	}
	got := recorder.snapshot()
	if len(got) != len(want) {
		t.Fatalf("expected %d calls, got %d: %v", len(want), len(got), got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("call %d: got %q, want %q (full order: %v)", i, got[i], want[i], got)
		}
	}

	if stack.Len() != 2 {
		t.Fatalf("expected Len() == 2, got %d", stack.Len())
	}
}

func TestUnifielderStack_RegisterCallback_ErrorAbortsPush(t *testing.T) {
	t.Parallel()

	stack := unifields.NewUnifielderStack()
	_ = stack.Push(val.String("before-registration"))

	stack.RegisterCallback(func(_ unifields.Unifielder) error {
		return errCallbackAbort
	})

	err := stack.PushWithClb(val.String("rejected"), func(_ unifields.Unifielder) error {
		t.Error("per-push callback must not run after a registered callback error")

		return nil
	})
	if !errors.Is(err, errCallbackAbort) {
		t.Fatalf("expected callback error, got %v", err)
	}

	if stack.Len() != 1 {
		t.Fatalf("expected Len() == 1 after aborted push, got %d", stack.Len())
	}
	if got := mustMarshalStr(t, stack.Pop()); got != "before-registration" {
		t.Errorf("got %q, want %q", got, "before-registration")
	}
}

func TestUnifielderStack_RegisterCallback_Batch(t *testing.T) {
	t.Parallel()

	t.Run("callback invoked per field in batch", func(t *testing.T) {
		t.Parallel()

		stack := unifields.NewUnifielderStack()

		var seen int
		stack.RegisterCallback(func(_ unifields.Unifielder) error {
			seen++

			return nil
		})

		_ = stack.PushFields(val.String("one"), val.String("two"), val.String("three"))
		if seen != 3 {
			t.Fatalf("expected registered callback to see 3 fields, got %d", seen)
		}
		if stack.Len() != 3 {
			t.Fatalf("expected Len() == 3, got %d", stack.Len())
		}
	})

	t.Run("aborted batch is all-or-nothing", func(t *testing.T) {
		t.Parallel()

		stack := unifields.NewUnifielderStack()
		_ = stack.Push(val.String("existing"))

		var seen int
		stack.RegisterCallback(func(_ unifields.Unifielder) error {
			seen++
			if seen == 2 {
				return errCallbackAbort
			}

			return nil
		})

		err := stack.PushFieldsWithClb([]unifields.Unifielder{val.String("a"), val.String("b")}, nil)
		if !errors.Is(err, errCallbackAbort) {
			t.Fatalf("expected callback error, got %v", err)
		}

		// All-or-nothing: the aborted batch left the stack unchanged.
		if stack.Len() != 1 {
			t.Fatalf("expected Len() == 1 after aborted batch, got %d", stack.Len())
		}
	})
}

func TestUnifielderStack_RegisterCallback_PerPushErrorStillAborts(t *testing.T) {
	t.Parallel()

	stack := unifields.NewUnifielderStack()

	var registeredCalls int
	stack.RegisterCallback(func(_ unifields.Unifielder) error {
		registeredCalls++

		return nil
	})

	err := stack.PushWithClb(val.String("rejected"), func(_ unifields.Unifielder) error {
		return errCallbackAbort
	})
	if !errors.Is(err, errCallbackAbort) {
		t.Fatalf("expected callback error, got %v", err)
	}
	if registeredCalls != 1 {
		t.Fatalf("expected registered callback called once, got %d", registeredCalls)
	}
	if stack.Len() != 0 {
		t.Fatalf("expected empty stack after aborted push, got Len() == %d", stack.Len())
	}
}

func TestUnifielderStack_RegisterCallback_NilCallbackIsNoop(t *testing.T) {
	t.Parallel()

	stack := unifields.NewUnifielderStack()
	stack.RegisterCallback(nil)

	_ = stack.Push(val.String("one"))
	if stack.Len() != 1 {
		t.Fatalf("expected Len() == 1, got %d", stack.Len())
	}
}

func TestUnifielderStack_RegisterCallbacks_Variadic(t *testing.T) {
	t.Parallel()

	stack := unifields.NewUnifielderStack()

	var firstCalls, secondCalls int
	stack.RegisterCallbacks(
		nil, // nil callbacks are skipped
		func(_ unifields.Unifielder) error {
			firstCalls++

			return nil
		},
		nil,
		func(_ unifields.Unifielder) error {
			secondCalls++

			return nil
		},
	)

	_ = stack.Push(val.String("one"))
	_ = stack.Push(val.String("two"))

	if firstCalls != 2 || secondCalls != 2 {
		t.Fatalf("expected both callbacks twice, got %d and %d", firstCalls, secondCalls)
	}
}

// concurrentOps abstracts the collection operations exercised by
// runConcurrentRegistrationScenario — implemented per collection type.
type concurrentOps struct {
	register func(clb unifields.CallbackFunc)
	add      func(fld unifields.Unifielder, clb func(unifields.Unifielder) error) error
	len      func() int
}

// runConcurrentRegistrationScenario registers callbacks from several goroutines
// while other goroutines add values with per-push callbacks, then verifies the
// totals. Registered callbacks also observe adds that run after their
// registration, so only the lower bound of their call count is deterministic.
func runConcurrentRegistrationScenario(t *testing.T, ops concurrentOps) {
	t.Helper()

	var registeredCalls atomic.Int32
	var perPushCalls atomic.Int32

	const registrars = 5
	const adders = 5
	const addsPerGoroutine = 50

	var wg sync.WaitGroup
	wg.Add(registrars + adders)

	for range registrars {
		go func() {
			defer wg.Done()

			ops.register(func(_ unifields.Unifielder) error {
				registeredCalls.Add(1)

				return nil
			})
		}()
	}

	for range adders {
		go func() {
			defer wg.Done()

			for range addsPerGoroutine {
				if err := ops.add(val.String("value"), func(_ unifields.Unifielder) error {
					perPushCalls.Add(1)

					return nil
				}); err != nil {
					t.Errorf("unexpected add error: %v", err)

					return
				}
			}
		}()
	}

	wg.Wait()

	const totalAdds = adders * addsPerGoroutine
	if got := perPushCalls.Load(); got != totalAdds {
		t.Errorf("expected %d per-push calls, got %d", totalAdds, got)
	}
	if got := registeredCalls.Load(); got < totalAdds {
		t.Errorf("expected at least %d registered calls, got %d", totalAdds, got)
	}
	if got := ops.len(); got != totalAdds {
		t.Errorf("expected Len() == %d, got %d", totalAdds, got)
	}
}

func TestUnifielderStack_RegisterCallback_Concurrent(t *testing.T) {
	t.Parallel()

	stack := unifields.NewUnifielderStack()

	runConcurrentRegistrationScenario(t, concurrentOps{
		register: stack.RegisterCallback,
		add:      stack.PushWithClb,
		len:      stack.Len,
	})
}

// ---------------------------------------------------------------------------
// UnifielderList — persistent callback registration
// ---------------------------------------------------------------------------

func TestUnifielderList_RegisterCallback_AddPaths(t *testing.T) {
	t.Parallel()

	t.Run("Add and AddWithClb", func(t *testing.T) {
		t.Parallel()

		list := unifields.NewUnifielderList()

		var registeredCalls, perPushCalls int
		list.RegisterCallback(func(_ unifields.Unifielder) error {
			registeredCalls++

			return nil
		})

		_ = list.Add(val.String("one"))
		if err := list.AddWithClb(val.String("two"), func(_ unifields.Unifielder) error {
			perPushCalls++

			return nil
		}); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		if registeredCalls != 2 || perPushCalls != 1 {
			t.Fatalf("expected registered=2 per-push=1, got %d and %d", registeredCalls, perPushCalls)
		}
		if list.Len() != 2 {
			t.Fatalf("expected Len() == 2, got %d", list.Len())
		}
	})

	t.Run("AddAll and AddAllWithClb", func(t *testing.T) {
		t.Parallel()

		list := unifields.NewUnifielderList()

		var registeredCalls int
		list.RegisterCallback(func(_ unifields.Unifielder) error {
			registeredCalls++

			return nil
		})

		_ = list.AddAll([]unifields.Unifielder{val.String("one"), val.String("two")})
		if err := list.AddAllWithClb([]unifields.Unifielder{val.String("three")}, nil); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		if registeredCalls != 3 {
			t.Fatalf("expected registered callback 3 times, got %d", registeredCalls)
		}
		if list.Len() != 3 {
			t.Fatalf("expected Len() == 3, got %d", list.Len())
		}
	})
}

func TestUnifielderList_RegisterCallback_MergePaths(t *testing.T) {
	t.Parallel()

	source := unifields.NewUnifielderList()
	_ = source.AddAll([]unifields.Unifielder{val.String("one"), val.String("two")})

	t.Run("Merge", func(t *testing.T) {
		t.Parallel()

		list := unifields.NewUnifielderList()

		var registeredCalls int
		list.RegisterCallback(func(_ unifields.Unifielder) error {
			registeredCalls++

			return nil
		})

		_ = list.Merge(source)
		if registeredCalls != 2 {
			t.Fatalf("expected registered callback 2 times, got %d", registeredCalls)
		}
		if list.Len() != 2 {
			t.Fatalf("expected Len() == 2, got %d", list.Len())
		}
	})

	t.Run("MergeWithClb", func(t *testing.T) {
		t.Parallel()

		list := unifields.NewUnifielderList()

		var registeredCalls, perPushCalls int
		list.RegisterCallback(func(_ unifields.Unifielder) error {
			registeredCalls++

			return nil
		})

		err := list.MergeWithClb(source, func(_ unifields.Unifielder) error {
			perPushCalls++

			return nil
		})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if registeredCalls != 2 || perPushCalls != 2 {
			t.Fatalf("expected registered=2 per-push=2, got %d and %d", registeredCalls, perPushCalls)
		}
		if list.Len() != 2 {
			t.Fatalf("expected Len() == 2, got %d", list.Len())
		}
	})
}

func TestUnifielderList_RegisterCallback_ErrorAbortsAdd(t *testing.T) {
	t.Parallel()

	t.Run("AddWithClb abort", func(t *testing.T) {
		t.Parallel()

		list := unifields.NewUnifielderList()
		_ = list.Add(val.String("before-registration"))

		list.RegisterCallback(func(_ unifields.Unifielder) error {
			return errCallbackAbort
		})

		err := list.AddWithClb(val.String("rejected"), func(_ unifields.Unifielder) error {
			t.Error("per-push callback must not run after a registered callback error")

			return nil
		})
		if !errors.Is(err, errCallbackAbort) {
			t.Fatalf("expected callback error, got %v", err)
		}
		if list.Len() != 1 {
			t.Fatalf("expected Len() == 1 after aborted add, got %d", list.Len())
		}
	})

	t.Run("merge abort is all-or-nothing", func(t *testing.T) {
		t.Parallel()

		source := unifields.NewUnifielderList()
		_ = source.AddAll([]unifields.Unifielder{val.String("one"), val.String("two")})

		list := unifields.NewUnifielderList()
		_ = list.Add(val.String("existing"))

		var seen int
		list.RegisterCallback(func(_ unifields.Unifielder) error {
			seen++
			if seen == 2 {
				return errCallbackAbort
			}

			return nil
		})

		err := list.MergeWithClb(source, nil)
		if !errors.Is(err, errCallbackAbort) {
			t.Fatalf("expected callback error, got %v", err)
		}
		if list.Len() != 1 {
			t.Fatalf("expected Len() == 1 after aborted merge, got %d", list.Len())
		}
		if got := mustMarshalStr(t, list.Items()[0]); got != "existing" {
			t.Errorf("got %q, want %q", got, "existing")
		}
	})
}

func TestUnifielderList_RegisterCallback_Concurrent(t *testing.T) {
	t.Parallel()

	list := unifields.NewUnifielderList()

	runConcurrentRegistrationScenario(t, concurrentOps{
		register: list.RegisterCallback,
		add:      list.AddWithClb,
		len:      list.Len,
	})
}

// ---------------------------------------------------------------------------
// Plain mutators return the registered-callback error
// ---------------------------------------------------------------------------

// plainMutatorOps abstracts a plain (non-*WithClb) mutator of a collection.
type plainMutatorOps struct {
	mutate   func(flds ...unifields.Unifielder) error
	register func(clb unifields.CallbackFunc)
	length   func() int
	items    func() []unifields.Unifielder
}

func toStrings(t *testing.T, flds []unifields.Unifielder) []string {
	t.Helper()

	out := make([]string, 0, len(flds))
	for _, fld := range flds {
		out = append(out, mustMarshalStr(t, fld))
	}

	return out
}

func TestPlainMutators_ReturnRegisteredCallbackError(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		ops  func() plainMutatorOps
	}{
		{
			name: "stack Push",
			ops: func() plainMutatorOps {
				stack := unifields.NewUnifielderStack()

				return plainMutatorOps{
					mutate: func(flds ...unifields.Unifielder) error {
						for _, fld := range flds {
							if err := stack.Push(fld); err != nil {
								return fmt.Errorf("push: %w", err)
							}
						}

						return nil
					},
					register: stack.RegisterCallback,
					length:   stack.Len,
					items:    stack.Flush,
				}
			},
		},
		{
			name: "stack PushFields",
			ops: func() plainMutatorOps {
				stack := unifields.NewUnifielderStack()

				return plainMutatorOps{
					mutate: func(flds ...unifields.Unifielder) error {
						return stack.PushFields(flds...)
					},
					register: stack.RegisterCallback,
					length:   stack.Len,
					items:    stack.Flush,
				}
			},
		},
		{
			name: "list Add",
			ops: func() plainMutatorOps {
				list := unifields.NewUnifielderList()

				return plainMutatorOps{
					mutate: func(flds ...unifields.Unifielder) error {
						for _, fld := range flds {
							if err := list.Add(fld); err != nil {
								return fmt.Errorf("add: %w", err)
							}
						}

						return nil
					},
					register: list.RegisterCallback,
					length:   list.Len,
					items:    list.Items,
				}
			},
		},
		{
			name: "list AddAll",
			ops: func() plainMutatorOps {
				list := unifields.NewUnifielderList()

				return plainMutatorOps{
					mutate: func(flds ...unifields.Unifielder) error {
						if err := list.AddAll(flds); err != nil {
							return fmt.Errorf("add all: %w", err)
						}

						return nil
					},
					register: list.RegisterCallback,
					length:   list.Len,
					items:    list.Items,
				}
			},
		},
		{
			name: "list Merge",
			ops: func() plainMutatorOps {
				list := unifields.NewUnifielderList()

				return plainMutatorOps{
					mutate: func(flds ...unifields.Unifielder) error {
						source := unifields.NewUnifielderList()
						if err := source.AddAll(flds); err != nil {
							return fmt.Errorf("seed source: %w", err)
						}

						if err := list.Merge(source); err != nil {
							return fmt.Errorf("merge: %w", err)
						}

						return nil
					},
					register: list.RegisterCallback,
					length:   list.Len,
					items:    list.Items,
				}
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			t.Run("rejecting registered callback", func(t *testing.T) {
				t.Parallel()

				ops := tc.ops()
				if err := ops.mutate(val.String("existing")); err != nil {
					t.Fatalf("seed: unexpected error: %v", err)
				}

				ops.register(func(_ unifields.Unifielder) error {
					return errCallbackAbort
				})

				err := ops.mutate(val.String("rejected"))
				if !errors.Is(err, errCallbackAbort) {
					t.Fatalf("expected callback error, got %v", err)
				}
				if ops.length() != 1 {
					t.Fatalf("expected unchanged length 1, got %d", ops.length())
				}
				if got := toStrings(t, ops.items()); !slices.Equal(got, []string{"existing"}) {
					t.Errorf("got %v, want [existing]", got)
				}
			})

			t.Run("accepting registered callback", func(t *testing.T) {
				t.Parallel()

				ops := tc.ops()

				err := ops.mutate(val.String("one"), val.String("two"))
				if err != nil {
					t.Fatalf("expected nil error, got %v", err)
				}
				if ops.length() != 2 {
					t.Fatalf("expected length 2, got %d", ops.length())
				}
				if got := toStrings(t, ops.items()); !slices.Equal(got, []string{"one", "two"}) {
					t.Errorf("got %v, want [one two]", got)
				}
			})
		})
	}
}
