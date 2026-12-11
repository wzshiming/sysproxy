package sysproxy

import "testing"

func TestCurrentDesktop(t *testing.T) {
	fakeKDE(t)
	if d, ok := currentDesktop().(kde); !ok {
		t.Fatalf("currentDesktop() = %#v on KDE", d)
	}
	setenv(t, "XDG_CURRENT_DESKTOP", "ubuntu:GNOME")
	if d, ok := currentDesktop().(gnome); !ok {
		t.Fatalf("currentDesktop() = %#v on GNOME", d)
	}
}
