package validator

import "testing"

func BenchmarkParseTime(b *testing.B) {
	for b.Loop() {
		_, err := ParseTime("2026-01-01T12:00:00Z")
		if err != nil {
			b.Fatal(err)
		}
	}
}
