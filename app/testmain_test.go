package app

import (
	"os"
	"testing"
)

// Tests read content/, data/ and templates/ by relative path, like the server,
// which runs from the repository root; go test runs inside app/, so step up.
func TestMain(m *testing.M) {
	if err := os.Chdir(".."); err != nil {
		panic(err)
	}
	os.Exit(m.Run())
}
