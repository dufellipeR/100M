package crypto

import "testing"

// BenchmarkDefaultKDF measures unlock cost with production parameters (RNF-08: ≤ 1.5 s).
func BenchmarkDefaultKDF(b *testing.B) {
	h, _ := NewHeader(DefaultParams)
	for i := 0; i < b.N; i++ {
		h.DeriveKey([]byte("benchmark-password"))
	}
}
