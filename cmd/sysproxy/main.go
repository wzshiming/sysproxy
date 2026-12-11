package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime/debug"
	"strings"

	"github.com/wzshiming/sysproxy"
)

var name = filepath.Base(os.Args[0])

// setting is a proxy setting of the system, with its value as the text of the
// command line.
type setting struct {
	on  func(value string) error
	off func() error
	get func() (string, error)
}

var settings = map[string]setting{
	"http":  {sysproxy.OnHTTP, sysproxy.OffHTTP, sysproxy.GetHTTP},
	"https": {sysproxy.OnHTTPS, sysproxy.OffHTTPS, sysproxy.GetHTTPS},
	"socks": {sysproxy.OnSOCKS, sysproxy.OffSOCKS, sysproxy.GetSOCKS},
	"ftp":   {sysproxy.OnFTP, sysproxy.OffFTP, sysproxy.GetFTP},
	"pac":   {sysproxy.OnPAC, sysproxy.OffPAC, sysproxy.GetPAC},
	"no_proxy": {
		on: func(value string) error {
			return sysproxy.OnNoProxy(strings.Split(value, ","))
		},
		off: sysproxy.OffNoProxy,
		get: func() (string, error) {
			list, err := sysproxy.GetNoProxy()
			return strings.Join(list, ","), err
		},
	},
}

// order is the order in which status shows the settings.
var order = []string{"http", "https", "socks", "ftp", "pac", "no_proxy"}

// Exit statuses.
const (
	exitOK    = 0
	exitError = 1
	exitUsage = 2
)

func printUsage(w io.Writer) {
	fmt.Fprintf(w, `Set the proxy of the system.

Usage:
	%[1]s <setting> on <value>
	%[1]s <setting> off
	%[1]s <setting> get
	%[1]s status
	%[1]s version
	%[1]s help

Settings:
	http, https, socks, ftp   host:port of the proxy
	pac                       URL of the proxy auto-config file
	no_proxy                  hosts that bypass the proxy, separated by commas

Examples:
	%[1]s http on 127.0.0.1:8080
	%[1]s http off
	%[1]s http get
	%[1]s https on 127.0.0.1:8080
	%[1]s socks on 127.0.0.1:1080
	%[1]s ftp on 127.0.0.1:8080
	%[1]s no_proxy on 127.0.0.1,[::]
	%[1]s pac on http://127.0.0.1:8080/proxy.pac
`, name)
}

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

// run carries out the command line args, prints what it reads to stdout,
// and returns the exit status. Errors go to stderr, followed by the usage
// when the command line itself is wrong.
func run(args []string, stdout, stderr io.Writer) int {
	usageError := func(format string, a ...interface{}) int {
		fmt.Fprintf(stderr, "%s: %s\n\n", name, fmt.Sprintf(format, a...))
		printUsage(stderr)
		return exitUsage
	}
	fail := func(err error) int {
		fmt.Fprintf(stderr, "%s: %v\n", name, err)
		return exitError
	}

	if len(args) == 0 {
		printUsage(stderr)
		return exitUsage
	}
	switch args[0] {
	case "help", "-h", "-help", "--help":
		printUsage(stdout)
		return exitOK
	case "version", "-version", "--version":
		fmt.Fprintln(stdout, name, version())
		return exitOK
	case "status":
		if len(args) > 1 {
			return usageError("status takes no argument")
		}
		return status(stdout, stderr)
	}

	s, ok := settings[args[0]]
	if !ok {
		return usageError("unknown setting %q", args[0])
	}
	if len(args) == 1 {
		return usageError("%s needs on, off or get", args[0])
	}
	option, rest := args[1], args[2:]

	var err error
	switch option {
	default:
		return usageError("unknown option %q of %s", option, args[0])
	case "on":
		if len(rest) != 1 {
			return usageError("%s on needs one value", args[0])
		}
		err = s.on(rest[0])
	case "off":
		if len(rest) != 0 {
			return usageError("%s off takes no value", args[0])
		}
		err = s.off()
	case "get":
		if len(rest) != 0 {
			return usageError("%s get takes no value", args[0])
		}
		var out string
		out, err = s.get()
		if err == nil {
			fmt.Fprintln(stdout, out)
		}
	}
	if err != nil {
		return fail(err)
	}
	return exitOK
}

// status prints every setting, one a line. A setting the system does not
// support is shown as such; any other failure is reported, and the others
// are still shown.
func status(stdout, stderr io.Writer) int {
	code := exitOK
	for _, key := range order {
		value, err := settings[key].get()
		switch {
		case errors.Is(err, sysproxy.ErrUnsupported):
			value = "(unsupported)"
		case err != nil:
			fmt.Fprintf(stderr, "%s: %s: %v\n", name, key, err)
			code = exitError
			continue
		case value == "":
			value = "(off)"
		}
		fmt.Fprintf(stdout, "%-9s %s\n", key+":", value)
	}
	return code
}

// version returns the version of the module the command was built from, as
// go install records it.
func version() string {
	info, ok := debug.ReadBuildInfo()
	if !ok || info.Main.Version == "" {
		return "(unknown)"
	}
	return info.Main.Version
}
