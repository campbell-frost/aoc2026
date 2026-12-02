package util

import (
	"fmt"
	"os"
	"strings"
	"testing"
)

func ReadInput(t *testing.T, day int) string {
	t.Helper()
	fp := fmt.Sprintf("../input/day%02d.txt", day)
	f, err := os.ReadFile(fp)
	if err != nil {
		t.Skipf("no input file %s: %v", fp, err)
	}
	return strings.TrimRight(string(f), "\r\n")
}

func Print[T any](t *testing.T, res T) {
	t.Helper()
	t.Logf("Result: %v", res)
}
