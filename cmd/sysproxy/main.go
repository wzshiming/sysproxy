package main

import (
	"bufio"
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"
	"runtime/debug"
	"strings"

	"github.com/wzshiming/sysproxy"
)

var name = filepath.Base(os.Args[0])

// The exit statuses of the command.
const (
	exitOK      = 0
	exitFailure = 1 // The setting could not be read or changed.
	exitUsage   = 2 // The command line is wrong.
)

// setting is a proxy setting of the system, with its value as the text of the
// command line.
type setting struct {
	// noValue is true for a setting that is turned on without a value.
	noValue bool
	on      func(value string) error
	off     func() error
	get     func() (string, error)
}

var settings = map[string]setting{
	"http":  {on: sysproxy.OnHTTP, off: sysproxy.OffHTTP, get: sysproxy.GetHTTP},
	"https": {on: sysproxy.OnHTTPS, off: sysproxy.OffHTTPS, get: sysproxy.GetHTTPS},
	"socks": {on: sysproxy.OnSOCKS, off: sysproxy.OffSOCKS, get: sysproxy.GetSOCKS},
	"ftp":   {on: sysproxy.OnFTP, off: sysproxy.OffFTP, get: sysproxy.GetFTP},
	"pac":   {on: sysproxy.OnPAC, off: sysproxy.OffPAC, get: sysproxy.GetPAC},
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
	"autodetect": {
		noValue: true,
		on:      func(string) error { return sysproxy.OnAutoDetect() },
		off:     sysproxy.OffAutoDetect,
		get: func() (string, error) {
			on, err := sysproxy.GetAutoDetect()
			return onOff(on), err
		},
	},
}

// getAll and setAll read and write every setting at once; tests replace them.
var (
	getAll = sysproxy.Get
	setAll = sysproxy.Set
)

func onOff(on bool) string {
	if on {
		return "on"
	}
	return "off"
}

func printDefaults(w io.Writer) {
	fmt.Fprintf(w, `System proxy settings.

Usage:
	%[1]s <setting> on <value>
	%[1]s <setting> off
	%[1]s <setting> get
	%[1]s all get|set|off
	%[1]s help
	%[1]s version

Settings:
	http, https, socks, ftp  the host:port of the proxy
	pac                      the URL of the proxy auto-config file
	no_proxy                 the hosts that bypass the proxies, separated by commas
	autodetect               the automatic detection of the proxy (WPAD); on takes no value

"all get" prints every setting, one name=value a line. "all set" reads lines
like those from standard input and makes the settings of the system those,
turning off the settings it is not given. "all off" turns every setting off.

Examples:
	%[1]s http on 127.0.0.1:8080
	%[1]s http off
	%[1]s http get
	%[1]s https on 127.0.0.1:8080
	%[1]s https off
	%[1]s https get
	%[1]s socks on 127.0.0.1:1080
	%[1]s socks off
	%[1]s socks get
	%[1]s ftp on 127.0.0.1:8080
	%[1]s ftp off
	%[1]s ftp get
	%[1]s no_proxy on localhost,127.0.0.1,::1
	%[1]s no_proxy off
	%[1]s no_proxy get
	%[1]s pac on http://127.0.0.1:8080/proxy.pac
	%[1]s pac off
	%[1]s pac get
	%[1]s autodetect on
	%[1]s autodetect off
	%[1]s autodetect get
	%[1]s all get > saved
	%[1]s all set < saved
	%[1]s all off
`, name)
}

func main() {
	logger := log.New(os.Stderr, "", 0)
	os.Exit(run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr, logger))
}

// run carries out the command line args, reads the settings of "all set" from
// stdin, prints what it gets and the help to stdout, and returns the exit
// status. Errors go to logger, those of the command line after the name of
// the command.
func run(args []string, stdin io.Reader, stdout, stderr io.Writer, logger *log.Logger) int {
	usageError := func(format string, a ...interface{}) int {
		logger.Printf(name+": "+format, a...)
		fmt.Fprintf(stderr, "Run '%s help' for usage.\n", name)
		return exitUsage
	}
	if len(args) == 0 {
		printDefaults(stderr)
		return exitUsage
	}

	switch args[0] {
	case "help", "-h", "-help", "--help":
		if len(args) > 1 {
			return usageError("help takes no arguments")
		}
		printDefaults(stdout)
		return exitOK
	case "version", "-version", "--version":
		if len(args) > 1 {
			return usageError("version takes no arguments")
		}
		fmt.Fprintln(stdout, version())
		return exitOK
	case "all":
		return runAll(args[1:], stdin, stdout, logger, usageError)
	}

	s, ok := settings[args[0]]
	if !ok {
		return usageError("unknown setting %q", args[0])
	}
	if len(args) == 1 {
		return usageError("%s needs an option: on, off or get", args[0])
	}

	// The arguments each option takes after the setting and it.
	want := 0
	if args[1] == "on" && !s.noValue {
		want = 1
	}
	switch {
	case args[1] != "on" && args[1] != "off" && args[1] != "get":
		return usageError("unknown option %q of %s", args[1], args[0])
	case len(args) < 2+want:
		return usageError("%s on needs a value", args[0])
	case len(args) > 2+want:
		return usageError("too many arguments for %s %s", args[0], args[1])
	}

	var err error
	switch args[1] {
	case "on":
		value := ""
		if want == 1 {
			value = args[2]
		}
		err = s.on(value)
	case "off":
		err = s.off()
	case "get":
		var out string
		out, err = s.get()
		if err == nil {
			fmt.Fprintln(stdout, out)
		}
	}
	if err != nil {
		logger.Println(err)
		return exitFailure
	}
	return exitOK
}

// runAll carries out "all get", "all set" and "all off".
func runAll(args []string, stdin io.Reader, stdout io.Writer, logger *log.Logger, usageError func(string, ...interface{}) int) int {
	if len(args) == 0 {
		return usageError("all needs an option: get, set or off")
	}
	if len(args) > 1 {
		return usageError("too many arguments for all %s", args[0])
	}
	var err error
	switch args[0] {
	default:
		return usageError("unknown option %q of all", args[0])
	case "get":
		var s sysproxy.Settings
		s, err = getAll()
		if err == nil {
			io.WriteString(stdout, formatSettings(s))
		}
	case "set":
		var s sysproxy.Settings
		s, err = parseSettings(stdin)
		if err == nil {
			err = setAll(s)
		}
	case "off":
		err = setAll(sysproxy.Settings{})
	}
	if err != nil {
		logger.Println(err)
		return exitFailure
	}
	return exitOK
}

// The names of "all get" and "all set", in the order "all get" prints them.
var allNames = []string{"autodetect", "pac", "http", "https", "socks", "ftp", "no_proxy"}

// formatSettings writes s as "all get" prints it.
func formatSettings(s sysproxy.Settings) string {
	values := map[string]string{
		"autodetect": onOff(s.AutoDetect),
		"pac":        s.PAC,
		"http":       s.HTTP,
		"https":      s.HTTPS,
		"socks":      s.SOCKS,
		"ftp":        s.FTP,
		"no_proxy":   strings.Join(s.NoProxy, ","),
	}
	var b strings.Builder
	for _, n := range allNames {
		fmt.Fprintf(&b, "%s=%s\n", n, values[n])
	}
	return b.String()
}

// parseSettings reads the lines of "all set": name=value, as "all get" prints
// them. Blank lines and lines that start with # are skipped, and a setting that
// is left out is off.
func parseSettings(r io.Reader) (sysproxy.Settings, error) {
	var s sysproxy.Settings
	seen := map[string]bool{}
	scanner := bufio.NewScanner(r)
	for n := 1; scanner.Scan(); n++ {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		i := strings.Index(line, "=")
		if i < 0 {
			return sysproxy.Settings{}, fmt.Errorf("line %d: %q is not name=value", n, line)
		}
		key, value := strings.TrimSpace(line[:i]), strings.TrimSpace(line[i+1:])
		if seen[key] {
			return sysproxy.Settings{}, fmt.Errorf("line %d: %s is given twice", n, key)
		}
		seen[key] = true
		switch key {
		default:
			return sysproxy.Settings{}, fmt.Errorf("line %d: unknown setting %q", n, key)
		case "autodetect":
			switch value {
			case "on":
				s.AutoDetect = true
			case "off", "":
			default:
				return sysproxy.Settings{}, fmt.Errorf("line %d: autodetect is %q, not on or off", n, value)
			}
		case "pac":
			s.PAC = value
		case "http":
			s.HTTP = value
		case "https":
			s.HTTPS = value
		case "socks":
			s.SOCKS = value
		case "ftp":
			s.FTP = value
		case "no_proxy":
			for _, host := range strings.Split(value, ",") {
				if host = strings.TrimSpace(host); host != "" {
					s.NoProxy = append(s.NoProxy, host)
				}
			}
		}
	}
	if err := scanner.Err(); err != nil {
		return sysproxy.Settings{}, err
	}
	return s, nil
}

// version returns the version of the module the command was built from, as Go
// recorded it, such as v0.3.0 for go install github.com/wzshiming/sysproxy/cmd/sysproxy@v0.3.0.
func version() string {
	info, ok := debug.ReadBuildInfo()
	if !ok || info.Main.Version == "" {
		return "(devel)"
	}
	return info.Main.Version
}
