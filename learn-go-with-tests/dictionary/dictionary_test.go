package dictionary

import "testing"

func TestSearch(t *testing.T) {
	t.Run("should return value with key", func(t *testing.T) {
		d := Dictionary{"test": "this is just a test"}
		assertDefinition(t, d, "test", "this is just a test")
	})

	t.Run("should return error if value does not exist", func(t *testing.T) {
		d := Dictionary{}
		_, err := d.Search("test")

		if err == nil {
			t.Fatal("should have errored")
		}

		assertError(t, ErrNotFound, err)
	})
}

func TestAdd(t *testing.T) {
	t.Run("adding value should allow it to be searched", func(t *testing.T) {
		d := Dictionary{}
		_ = d.Add("test", "this is just a test")

		want := "this is just a test"
		assertDefinition(t, d, "test", want)
	})

	t.Run("existing word", func(t *testing.T) {
		d := Dictionary{"test": "this is just a test"}
		err := d.Add("test", "another test")

		if err == nil {
			t.Fatal("should have errored")
		}

		assertError(t, ErrExist, err)
	})
}

func TestUpdate(t *testing.T) {
	t.Run("update existing word", func(t *testing.T) {
		d := Dictionary{"test": "value1"}
		_ = d.Update("test", "value2")

		want := "value2"

		assertDefinition(t, d, "test", want)
	})

	t.Run("update non-existing word", func(t *testing.T) {
		d := Dictionary{}

		err := d.Update("test", "value2")

		if err == nil {
			t.Fatal("should have errored")
		}

		assertError(t, ErrNotFound, err)
	})
}

func assertDefinition(t testing.TB, d Dictionary, key string, value string) {
	t.Helper()

	got, err := d.Search(key)
	if err != nil {
		t.Fatal("should find added word:", err)
	}
	assertStrings(t, got, value)
}

func assertError(t testing.TB, got error, want error) {
	t.Helper()

	if got != want {
		t.Errorf("wanted %q, got %q", want, got)
	}
}

func assertStrings(t testing.TB, got string, want string) {
	t.Helper()

	if got != want {
		t.Errorf("wanted %q, got %q", want, got)
	}
}
