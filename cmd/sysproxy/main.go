package main

import (
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"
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

func printDefaults(w io.Writer) {
	fmt.Fprintf(w, `System proxy settings.
Usage: 
	%[1]s <scheme> <option> <proxy address>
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
	%[1]s no_proxy on 127.0.0.1,[::]
	%[1]s no_proxy off
	%[1]s no_proxy get
	%[1]s pac on http://127.0.0.1:8080
	%[1]s pac off
	%[1]s pac get
`, name)
}

func main() {
	logger := log.New(os.Stderr, "", log.LstdFlags)
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr, logger))
}

// run carries out the command line args, prints the value it gets to
// stdout, and returns the exit status. Errors go to logger, and the usage to
// stderr.
func run(args []string, stdout, stderr io.Writer, logger *log.Logger) int {
	usage := func() int {
		printDefaults(stderr)
		return 1
	}
	if len(args) == 0 {
		return usage()
	}
	s, ok := settings[args[0]]
	if !ok {
		logger.Printf("unsupport %q", args[0])
		return usage()
	}
	if len(args) == 1 {
		return usage()
	}

	var err error
	switch args[1] {
	default:
		logger.Printf("unsupport %q", args[1])
		return usage()
	case "on":
		if len(args) == 2 {
			return usage()
		}
		err = s.on(args[2])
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
		return usage()
	}
	return 0
}
