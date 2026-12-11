// Package e2e tests sysproxy end to end: its tests change the proxy settings
// of the machine they run on, through the real tool of the system, and put
// them back afterwards as well as the exported functions allow.
//
// It is a module of its own, so that go test ./... at the top of the
// repository never reaches it. Run it from this directory:
//
//	go test ./...
//
// On Linux, gsettings needs a session bus; outside a desktop session, start
// one for the tests:
//
//	dbus-run-session -- go test ./...
package e2e
