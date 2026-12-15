package main

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

// go test ./6-benchmark/ -bench=. -run=NotMatch
func TestHelloWorld(t *testing.T) {
	assert.Equal(t, "Helloo budi", HelloWorld("budi"))
}

func BenchmarkHelloWorld(b *testing.B) {
	for i := 0; i < b.N; i++ {
		HelloWorld("Budi")
	}
}

func BenchmarkSub(b *testing.B) {
	b.Run("Budi", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			HelloWorld("Budi")
		}
	})
	b.Run("Panjang", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			HelloWorld("mpksadadnkwndknkasnkda")
		}
	})
}

func BenchmarkTable(b *testing.B) {
	benchmarks := []struct {
		name    string
		request string
	}{
		{name: "pendek", request: "budi"},
		{name: "panjang", request: "mpksadadnkwndknkasnkda"},
	}

	for _, bm := range benchmarks {
		b.Run(bm.name, func(b *testing.B) {
			for i := 0; i < b.N; i++ {
				HelloWorld(bm.request)
			}
		})
	}
}

func BenchmarkNewLoop(b *testing.B) {
	data := strings.Repeat("a", 1_000_000)

	for b.Loop() {
		strings.ToUpper(data[:10])
	}
}
