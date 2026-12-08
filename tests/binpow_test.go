package tests

import (
	"testing"

	"github.com/KelvinAkpobome/150-DSA-Questions-GO/recursion"
)

func TestBinpow(t *testing.T) {
	tests := []struct {
		name string
		b    int64
		e    int64
		want int64
	}{
		{
			name: "zero exponent returns 1",
			b:    5,
			e:    0,
			want: 1,
		},
		{
			name: "zero base and zero exponent returns 1",
			b:    0,
			e:    0,
			want: 1,
		},
		{
			name: "zero base with positive exponent returns 0",
			b:    0,
			e:    7,
			want: 0,
		},
		{
			name: "base of 1 with large exponent",
			b:    1,
			e:    1_000_000,
			want: 1,
		},
		{
			name: "exponent of 1 returns base",
			b:    42,
			e:    1,
			want: 42,
		},
		{
			name: "even exponent",
			b:    2,
			e:    10,
			want: 1024,
		},
		{
			name: "odd exponent",
			b:    3,
			e:    13,
			want: 1594323,
		},
		{
			name: "negative base with even exponent returns positive",
			b:    -2,
			e:    4,
			want: 16,
		},
		{
			name: "negative base with odd exponent returns negative",
			b:    -2,
			e:    5,
			want: -32,
		},
		{
			name: "large power within int64 bounds",
			b:    2,
			e:    62,
			want: 4611686018427387904,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := recursion.Binpow(tt.b, tt.e)
			if got != tt.want {
				t.Errorf("Binpow(%d, %d) = %d; want %d", tt.b, tt.e, got, tt.want)
			}
		})
	}
}
