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

package gen_test

import (
	"errors"
	"testing"
	"time"

	"github.com/crypto-bundle/bc-wallet-common-lib-unifields/pkg/unifields/gen"
)

var errBenchmark = errors.New("benchmark error")

// BenchmarkNew measures the generic factory allocation overhead.
func BenchmarkNew(b *testing.B) {
	b.ReportAllocs()
	for range b.N {
		_ = gen.New(42)
	}
}

// BenchmarkString measures the typed string factory.
func BenchmarkString(b *testing.B) {
	b.ReportAllocs()
	for range b.N {
		_ = gen.String("value")
	}
}

// BenchmarkInt measures the typed int factory.
func BenchmarkInt(b *testing.B) {
	b.ReportAllocs()
	for range b.N {
		_ = gen.Int(42)
	}
}

// BenchmarkInt64 measures the typed int64 factory.
func BenchmarkInt64(b *testing.B) {
	b.ReportAllocs()
	for range b.N {
		_ = gen.Int64(64)
	}
}

// BenchmarkFloat64 measures the typed float64 factory.
func BenchmarkFloat64(b *testing.B) {
	b.ReportAllocs()
	for range b.N {
		_ = gen.Float64(64.5)
	}
}

// BenchmarkTime measures the typed time.Time factory.
func BenchmarkTime(b *testing.B) {
	tm := time.Now()
	b.ReportAllocs()
	for range b.N {
		_ = gen.Time(tm)
	}
}

// BenchmarkErr measures the error factory.
func BenchmarkErr(b *testing.B) {
	b.ReportAllocs()
	for range b.N {
		_ = gen.Err(errBenchmark)
	}
}

// BenchmarkClone measures clone overhead.
func BenchmarkClone(b *testing.B) {
	fld := gen.Int(42)
	b.ReportAllocs()
	for range b.N {
		_ = fld.Clone()
	}
}

// BenchmarkMarshalToStr measures string read throughput.
func BenchmarkMarshalToStr(b *testing.B) {
	fld := gen.String("value")
	var dst string
	b.ReportAllocs()
	for range b.N {
		_ = fld.MarshalToStr(&dst)
	}
}

// BenchmarkMarshalToInt measures signed integer read throughput.
func BenchmarkMarshalToInt(b *testing.B) {
	fld := gen.Int(42)
	var dst int
	b.ReportAllocs()
	for range b.N {
		_ = fld.MarshalToInt(&dst)
	}
}

// BenchmarkMarshalToGeneric measures the generic reader dispatch overhead.
func BenchmarkMarshalToGeneric(b *testing.B) {
	fld := gen.Int(42)
	var dst int64
	b.ReportAllocs()
	for range b.N {
		_ = gen.MarshalTo(fld, &dst)
	}
}

// BenchmarkMarshalToError measures error read throughput.
func BenchmarkMarshalToError(b *testing.B) {
	fld := gen.Err(errBenchmark)
	var dst error
	b.ReportAllocs()
	for range b.N {
		_ = fld.MarshalToError(&dst)
	}
}
