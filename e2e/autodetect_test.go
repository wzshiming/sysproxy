package e2e

import (
	"errors"
	"testing"

	"github.com/wzshiming/sysproxy"
)

// restoreAutoDetect puts the automatic detection back to what it is now once
// the test ends, or skips the test where it is not supported.
func restoreAutoDetect(t *testing.T) {
	t.Helper()
	reset, err := sysproxy.GetAutoDetect()
	if errors.Is(err, sysproxy.ErrUnsupported) {
		t.Skip(err)
	}
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if reset {
			sysproxy.OnAutoDetect()
		} else {
			sysproxy.OffAutoDetect()
		}
	})
}

func wantAutoDetect(t *testing.T, want bool) {
	t.Helper()
	got, err := sysproxy.GetAutoDetect()
	if err != nil {
		t.Fatal(err)
	}
	if got != want {
		t.Fatalf("GetAutoDetect: want %v, got %v", want, got)
	}
}

func TestAutoDetect(t *testing.T) {
	restoreAutoDetect(t)

	if err := sysproxy.OnAutoDetect(); err != nil {
		t.Fatal(err)
	}
	wantAutoDetect(t, true)
	// Turning it on twice is no different.
	if err := sysproxy.OnAutoDetect(); err != nil {
		t.Fatal(err)
	}
	wantAutoDetect(t, true)

	if err := sysproxy.OffAutoDetect(); err != nil {
		t.Fatal(err)
	}
	wantAutoDetect(t, false)
	if err := sysproxy.OffAutoDetect(); err != nil {
		t.Fatal(err)
	}
	wantAutoDetect(t, false)
}

// Turning the PAC off, when it is already off, leaves the automatic detection
// on; on Linux both are the mode 'auto'.
func TestAutoDetectAndPAC(t *testing.T) {
	restoreAutoDetect(t)
	pac.restore(t)

	pac.turnOff(t)
	if err := sysproxy.OnAutoDetect(); err != nil {
		t.Fatal(err)
	}
	pac.turnOff(t)
	wantAutoDetect(t, true)
	pac.want(t, "")

	if err := sysproxy.OffAutoDetect(); err != nil {
		t.Fatal(err)
	}
	wantAutoDetect(t, false)
}
