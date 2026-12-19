package validator

import "testing"

func BenchmarkStringTransforms(b *testing.B) {
	parse := Map(Map(ParseString, TrimSpace), ToLower)

	for b.Loop() {
		_, err := parse("  VALUE  ")
		if err != nil {
			b.Fatal(err)
		}
	}
}
