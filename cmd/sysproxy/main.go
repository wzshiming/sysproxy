// Command sysproxy reads and changes the proxy settings of the system.
package main

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/wzshiming/sysproxy"
)

// setting is one thing the command turns on, turns off and prints.
type setting struct {
	name string
	// example is the value the usage text turns it on with.
	example string
	on      func(value string) error
	off     func() error
	get     func() (string, error)
}

var settings = []setting{
	{"http", "127.0.0.1:8080", sysproxy.OnHTTP, sysproxy.OffHTTP, sysproxy.GetHTTP},
	{"https", "127.0.0.1:8080", sysproxy.OnHTTPS, sysproxy.OffHTTPS, sysproxy.GetHTTPS},
	{"no_proxy", "127.0.0.1,[::]", onNoProxy, sysproxy.OffNoProxy, getNoProxy},
	{"pac", "http://127.0.0.1:8080", sysproxy.OnPAC, sysproxy.OffPAC, sysproxy.GetPAC},
}

func onNoProxy(value string) error {
	return sysproxy.OnNoProxy(strings.Split(value, ","))
}

func getNoProxy() (string, error) {
	list, err := sysproxy.GetNoProxy()
	return strings.Join(list, ","), err
}

// Exit statuses.
const (
	exitOK     = 0
	exitFailed = 1
	exitUsage  = 2
)

func main() {
	os.Exit(run(filepath.Base(os.Args[0]), os.Args[1:], os.Stdout, os.Stderr))
}

func run(name string, args []string, stdout, stderr io.Writer) int {
	if len(args) == 1 {
		switch args[0] {
		case "-h", "-help", "--help", "help":
			usage(stdout, name)
			return exitOK
		}
	}

	misuse := func(format string, arg ...interface{}) int {
		say(stderr, "%s: "+format, append([]interface{}{name}, arg...)...)
		usage(stderr, name)
		return exitUsage
	}
	if len(args) == 0 {
		usage(stderr, name)
		return exitUsage
	}

	var s *setting
	for i := range settings {
		if settings[i].name == args[0] {
			s = &settings[i]
		}
	}
	if s == nil {
		return misuse("unsupported setting %q", args[0])
	}
	if len(args) == 1 {
		return misuse("%s needs one of on, off and get", s.name)
	}

	var err error
	switch option := args[1]; {
	case option == "on" && len(args) == 3:
		err = s.on(args[2])
	case option == "on":
		return misuse("%s on needs one value", s.name)
	case option != "off" && option != "get":
		return misuse("unsupported option %q", option)
	case len(args) != 2:
		return misuse("%s %s takes no value", s.name, option)
	case option == "off":
		err = s.off()
	default:
		var value string
		if value, err = s.get(); err == nil {
			say(stdout, "%s", value)
		}
	}
	if err != nil {
		say(stderr, "%v", err)
		return exitFailed
	}
	return exitOK
}

func usage(w io.Writer, name string) {
	say(w, "System proxy settings.\nUsage:\n\t%s <setting> <on|off|get> [value]", name)
	for _, s := range settings {
		say(w, "\t%s %s on %s", name, s.name, s.example)
		say(w, "\t%s %s off", name, s.name)
		say(w, "\t%s %s get", name, s.name)
	}
}

// say writes a line. A failure to write to the terminal is left at that:
// there is nowhere to report it.
func say(w io.Writer, format string, arg ...interface{}) {
	_, _ = fmt.Fprintf(w, format+"\n", arg...)
}
