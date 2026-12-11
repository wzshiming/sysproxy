package main

import (
	"fmt"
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

func printDefaults() {
	fmt.Fprintf(os.Stderr, `System proxy settings.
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
	os.Exit(1)
}

func main() {
	args := os.Args[1:]
	if len(args) == 0 {
		printDefaults()
	}
	s, ok := settings[args[0]]
	if !ok {
		log.Printf("unsupport %q", args[0])
		printDefaults()
	}
	if len(args) == 1 {
		printDefaults()
	}

	var err error
	switch args[1] {
	default:
		log.Printf("unsupport %q", args[1])
		printDefaults()
	case "on":
		if len(args) == 2 {
			printDefaults()
		}
		err = s.on(args[2])
	case "off":
		err = s.off()
	case "get":
		var out string
		out, err = s.get()
		if err == nil {
			fmt.Println(out)
		}
	}
	if err != nil {
		log.Println(err)
		printDefaults()
	}
}
