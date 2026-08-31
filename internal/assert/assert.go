package assert

import (
	"strings"
	"testing"
)

func Equal[T comparable](t *testing.T, actual, wanted T) {
	t.Helper()
	if actual != wanted {
		t.Errorf("got: %v ; wanted: %v", actual, wanted)
	}
}

func StringContains(t *testing.T, actual, expectedString string) {
	t.Helper()
	if !strings.Contains(actual, expectedString) {
		t.Errorf("got: %v ; wanted: %v", actual, expectedString)
	}
}

func NilError(t *testing.T, actual error) {
	t.Helper()
	if actual != nil {
		t.Errorf("got: %v; expected:nil", actual)
	}
}
