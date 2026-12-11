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

func TestInKDE(t *testing.T) {
	tests := []struct {
		current, full, version, session string
		want                            bool
	}{
		{current: "KDE", want: true},
		{current: "ubuntu:GNOME"},
		// XDG_CURRENT_DESKTOP is believed whenever it is set.
		{current: "GNOME", full: "true", session: "plasma"},
		{},
		{full: "true", want: true},
		{version: "6", want: true},
		{session: "plasma", want: true},
		{session: "plasmawayland", want: true},
		{session: "/usr/share/xsessions/plasma", want: true},
		{session: "KDE-Plasma", want: true},
		{session: "gnome"},
		{session: "xfce"},
	}
	for _, test := range tests {
		setenv(t, "XDG_CURRENT_DESKTOP", test.current)
		setenv(t, "KDE_FULL_SESSION", test.full)
		setenv(t, "KDE_SESSION_VERSION", test.version)
		setenv(t, "DESKTOP_SESSION", test.session)
		if got := inKDE(); got != test.want {
			t.Errorf("inKDE() = %v with %+v", got, test)
		}
	}
}
