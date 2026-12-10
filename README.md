# sysproxy

[![Go Reference](https://pkg.go.dev/badge/github.com/wzshiming/sysproxy.svg)](https://pkg.go.dev/github.com/wzshiming/sysproxy)
[![Test](https://github.com/wzshiming/sysproxy/actions/workflows/test.yml/badge.svg)](https://github.com/wzshiming/sysproxy/actions/workflows/test.yml)
[![GitHub license](https://img.shields.io/github/license/wzshiming/sysproxy.svg)](https://github.com/wzshiming/sysproxy/blob/master/LICENSE)

Read and change the proxy settings of the system, from Go or from the command
line: the HTTP proxy, the HTTPS proxy, the proxy auto-config (PAC) URL and the
list of hosts that bypass the proxy.

It drives the tools each system ships with, so it has no dependencies and
needs no cgo.

| System  | Tool               | What it configures                                  |
| ------- | ------------------ | --------------------------------------------------- |
| Linux   | `gsettings`        | GNOME, and the desktops that share its settings     |
| macOS   | `networksetup`     | The network service that is in use                  |
| Windows | `reg.exe`, WinINet | The current user                                    |

On any other system every function returns `sysproxy.ErrUnsupported`.

## Command

```bash
go install github.com/wzshiming/sysproxy/cmd/sysproxy@latest
```

```
sysproxy <setting> <on|off|get> [value]

sysproxy http on 127.0.0.1:8080
sysproxy http off
sysproxy http get
sysproxy https on 127.0.0.1:8080
sysproxy https off
sysproxy https get
sysproxy no_proxy on 127.0.0.1,[::]
sysproxy no_proxy off
sysproxy no_proxy get
sysproxy pac on http://127.0.0.1:8080
sysproxy pac off
sysproxy pac get
```

`get` prints an empty line when the setting is off. The exit status is 0 on
success, 1 when the setting could not be read or changed, and 2 when the
command line is wrong.

## Library

```bash
go get github.com/wzshiming/sysproxy
```

```go
package main

import (
	"fmt"
	"log"

	"github.com/wzshiming/sysproxy"
)

func main() {
	if err := sysproxy.OnHTTP("127.0.0.1:8080"); err != nil {
		log.Fatal(err)
	}

	proxy, err := sysproxy.GetHTTP()
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(proxy) // 127.0.0.1:8080

	if err := sysproxy.OffHTTP(); err != nil {
		log.Fatal(err)
	}
}
```

Each setting has an `On`, an `Off` and a `Get` function:

| Setting         | Functions                                 | Value                         |
| --------------- | ----------------------------------------- | ----------------------------- |
| HTTP proxy      | `OnHTTP`, `OffHTTP`, `GetHTTP`            | `host:port`                   |
| HTTPS proxy     | `OnHTTPS`, `OffHTTPS`, `GetHTTPS`         | `host:port`                   |
| PAC URL         | `OnPAC`, `OffPAC`, `GetPAC`               | The URL of the PAC file       |
| Bypass list     | `OnNoProxy`, `OffNoProxy`, `GetNoProxy`   | A list of hosts               |

A `Get` function returns `""`, or an empty list, when the setting is not in
effect.

## What to expect

Turning one setting off leaves the others as they are. The rest depends on
the system:

- **Linux.** GNOME has a single switch for "manual" and "automatic", so the
  PAC URL and the HTTP and HTTPS proxies cannot be in effect together:
  `OnPAC` takes over from the proxies, and `OnHTTP` or `OnHTTPS` takes over
  from the PAC URL. The settings live in the session of the user; outside a
  desktop session `gsettings` may accept a change that nothing reads.
- **macOS.** The settings belong to a network service, such as "Wi-Fi". The
  one configured is the service of the default route; if that route goes
  through a VPN, the first connected service. A proxy turned on while on one
  network is not turned off from another.
- **Windows.** A PAC URL is used whenever it is set, and comes before the
  HTTP and HTTPS proxies. Running programs are told about every change.
- **Bypass list.** Each system has its own form for an entry (`*.example.com`,
  `127.0.0.0/8`, `<local>`, ...), and the list is passed on as it is.
  `OffNoProxy` empties the list, the entries the system put there included.

## Tests

`go test ./...` runs every backend against a stand-in for its tool, on any
system, and changes nothing on the machine.

The end-to-end tests in [`e2e`](e2e) change the real proxy settings of the
machine, and put them back afterwards. They are a module of their own, so
`go test ./...` at the top never reaches them:

```bash
cd e2e && go test ./...
```

On Linux, outside a desktop session, give `gsettings` a session bus:

```bash
cd e2e && dbus-run-session -- go test ./...
```

GitHub Actions runs both on Linux, macOS and Windows.

## License

Licensed under the MIT License. See [LICENSE](https://github.com/wzshiming/sysproxy/blob/master/LICENSE) for the full license text.
