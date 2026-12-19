package validator

import "testing"

func BenchmarkParseInt(b *testing.B) {
	minimum, err := Min(1)
	if err != nil {
		b.Fatalf("constructing Min: %v", err)
	}

	maximum, err := Max(100)
	if err != nil {
		b.Fatalf("constructing Max: %v", err)
	}

	tests := []struct {
		name  string
		parse Parser[int]
	}{
		{"direct", ParseInt},
		{"composed", Compose(ParseInt, minimum, maximum)},
	}

	for _, test := range tests {
		b.Run(test.name, func(b *testing.B) {
			for i := 0; i < b.N; i++ {
				_, err := test.parse("42")
				if err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}
