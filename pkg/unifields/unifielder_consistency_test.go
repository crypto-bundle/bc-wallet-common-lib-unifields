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

import (
	"errors"
	"testing"
	"time"

	"github.com/crypto-bundle/bc-wallet-common-lib-unifields/pkg/unifields/gen"
	"github.com/crypto-bundle/bc-wallet-common-lib-unifields/pkg/unifields/ptr"
	valpkg "github.com/crypto-bundle/bc-wallet-common-lib-unifields/pkg/unifields/val"
)

var errTest = errors.New("test error value")

// Compile-time checks that all three implementations satisfy the root Unifielder
// interface. The implementations live in child packages that must not import this
// root package, so the assertions are kept here — on the root side — where
// importing the children is allowed.
var (
	_ Unifielder = valpkg.Unifield{}
	_ Unifielder = ptr.UnifieldPtr{}
	_ Unifielder = gen.Unifield{}
)

// unifielderFactories builds the same logical value through all three
// implementations of Unifielder.
func unifielderFactories() map[string]func() Unifielder {
	return map[string]func() Unifielder{
		"val": func() Unifielder { return valpkg.Int(42) },
		"ptr": func() Unifielder { return ptr.Int(42) },
		"gen": func() Unifielder { return gen.NewUnifield(gen.Int(42)) },
	}
}

// emptyUnifielders builds an empty holder through all three implementations.
// Note: the empty-field error sentinels differ per package
// (val/ptr: ErrEmptyUnifield, gen: ErrEmptyField), so the tests below assert
// the shared contract — non-nil error and untouched dst — instead of a
// specific sentinel value.
func emptyUnifielders() map[string]func() Unifielder {
	return map[string]func() Unifielder{
		"val": func() Unifielder { return valpkg.Unifield{} },
		"ptr": func() Unifielder { return ptr.UnifieldPtr{} },
		"gen": func() Unifielder { return gen.NewUnifield(gen.Field{}) },
	}
}

func TestUnifielderConsistentValueRead(t *testing.T) {
	t.Parallel()

	for name, factory := range unifielderFactories() {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			u := factory()

			var got int
			if err := u.MarshalToInt(&got); err != nil {
				t.Fatalf("MarshalToInt failed: %v", err)
			}

			if got != 42 {
				t.Errorf("got %d, want 42", got)
			}
		})
	}
}

func TestUnifielderConsistentStringRead(t *testing.T) {
	t.Parallel()

	holders := map[string]Unifielder{
		"val": valpkg.String("val"),
		"ptr": ptr.String("val"),
		"gen": gen.NewUnifield(gen.String("val")),
	}

	for name, u := range holders {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			var got string
			if err := u.MarshalToStr(&got); err != nil {
				t.Fatalf("MarshalToStr failed: %v", err)
			}

			if got != "val" {
				t.Errorf("got %s, want val", got)
			}
		})
	}
}

func TestUnifielderConsistentTimeRead(t *testing.T) {
	t.Parallel()

	tm := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)

	holders := map[string]Unifielder{
		"val": valpkg.Time(tm),
		"ptr": ptr.Time(tm),
		"gen": gen.NewUnifield(gen.Time(tm)),
	}

	for name, u := range holders {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			var got time.Time
			if err := u.MarshalToTime(&got); err != nil {
				t.Fatalf("MarshalToTime failed: %v", err)
			}

			if !got.Equal(tm) {
				t.Errorf("got %v, want %v", got, tm)
			}
		})
	}
}

func TestUnifielderConsistentErrorRead(t *testing.T) {
	t.Parallel()

	holders := map[string]Unifielder{
		"val": valpkg.Err(errTest),
		"ptr": ptr.Err(errTest),
		"gen": gen.NewUnifield(gen.Err(errTest)),
	}

	for name, u := range holders {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			var got error
			if err := u.MarshalToError(&got); err != nil {
				t.Fatalf("MarshalToError failed: %v", err)
			}

			if !errors.Is(got, errTest) {
				t.Errorf("got %v, want %v", got, errTest)
			}
		})
	}
}

func TestUnifielderConsistentEmptyRead(t *testing.T) {
	t.Parallel()

	for name, factory := range emptyUnifielders() {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			u := factory()

			dst := -1
			if err := u.MarshalToInt(&dst); err == nil {
				t.Error("MarshalToInt on empty holder returned nil error")
			}

			if dst != -1 {
				t.Errorf("dst modified on empty read: got %d, want -1", dst)
			}

			strDst := "sentinel"
			if err := u.MarshalToStr(&strDst); err == nil {
				t.Error("MarshalToStr on empty holder returned nil error")
			}

			if strDst != "sentinel" {
				t.Errorf("dst modified on empty read: got %s, want sentinel", strDst)
			}
		})
	}
}

func TestUnifielderConsistentNilDst(t *testing.T) {
	t.Parallel()

	for name, factory := range unifielderFactories() {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			u := factory()

			if err := u.MarshalToInt(nil); err == nil {
				t.Error("MarshalToInt with nil dst returned nil error")
			}

			if err := u.MarshalToStr(nil); err == nil {
				t.Error("MarshalToStr with nil dst returned nil error")
			}
		})
	}
}

func TestUnifielderConsistentClone(t *testing.T) {
	t.Parallel()

	for name, factory := range unifielderFactories() {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			u := factory()
			cloned, ok := u.Clone().(Unifielder)
			if !ok {
				t.Fatalf("Clone() returned %T, which does not satisfy Unifielder", u.Clone())
			}

			var got int
			if err := cloned.MarshalToInt(&got); err != nil {
				t.Fatalf("MarshalToInt on clone failed: %v", err)
			}

			if got != 42 {
				t.Errorf("got %d, want 42", got)
			}
		})
	}
}
