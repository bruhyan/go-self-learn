package iteration

import "testing"

func TestRep(t *testing.T) {
	t.Run("should repeat characters n times", func(t *testing.T) {
		res := Repeat("a", 5)
		expected := "aaaaa"

		if res != expected {
			t.Errorf("expected %q but got %q", expected, res)
		}
	})
}

// go test -bench=. -benchmem
func BenchmarkRepeat(b *testing.B) {
	for b.Loop() {
		Repeat("a", 5)
	}
}
