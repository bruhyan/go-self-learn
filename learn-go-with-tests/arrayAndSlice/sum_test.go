package arrays

import "testing"

func TestSum(t *testing.T) {
	nums := []int{1, 2, 3, 4, 5}
	got := Sum(nums)
	want := 15

	if got != want {
		t.Errorf("Given %v, Want %q, got %q", nums, want, got)
	}
}
