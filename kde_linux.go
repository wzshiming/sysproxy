package sysproxy

import (
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
)

// kde is the proxy settings of KDE Plasma, in the group Proxy Settings of
// kioslaverc, which kreadconfig and kwriteconfig of one version of KDE
// Frameworks read and write.
type kde struct {
	read, write string
}

// kdeDesktop returns the proxy settings of KDE when the desktop is KDE Plasma
// and its tools are installed. Otherwise the settings of GNOME are used.
func kdeDesktop() (kde, bool) {
	if !inKDE() {
		return kde{}, false
	}
	for _, version := range []string{"6", "5"} {
		read, write := "kreadconfig"+version, "kwriteconfig"+version
		if _, err := exec.LookPath(read); err != nil {
			continue
		}
		if _, err := exec.LookPath(write); err != nil {
			continue
		}
		return kde{read: read, write: write}, true
	}
	return kde{}, false
}

// inKDE reports whether the desktop is KDE Plasma. XDG_CURRENT_DESKTOP says
// so when it is set. Where it is not, as in some services, terminals and
// sessions started by hand, the variables KDE sets in its sessions and the
// name of the session tell.
func inKDE() bool {
	if desktops := os.Getenv("XDG_CURRENT_DESKTOP"); desktops != "" {
		return isKDE(desktops)
	}
	if os.Getenv("KDE_FULL_SESSION") == "true" || os.Getenv("KDE_SESSION_VERSION") != "" {
		return true
	}
	session := strings.ToLower(filepath.Base(os.Getenv("DESKTOP_SESSION")))
	return strings.HasPrefix(session, "plasma") || strings.HasPrefix(session, "kde")
}

// isKDE reports whether XDG_CURRENT_DESKTOP, a list separated by colons,
// names KDE.
func isKDE(desktops string) bool {
	for _, d := range strings.Split(desktops, ":") {
		if strings.EqualFold(d, "KDE") {
			return true
		}
	}
	return false
}

// The values of ProxyType.
const (
	kdeNone       = 0
	kdeManual     = 1
	kdePAC        = 2
	kdeAutoDetect = 3
)

// kdeKeys names the key of each kind of proxy.
var kdeKeys = map[string]string{
	protocolHTTP:  "httpProxy",
	protocolHTTPS: "httpsProxy",
	protocolSOCKS: "socksProxy",
	protocolFTP:   "ftpProxy",
}

const (
	kdeNoProxyKey = "NoProxyFor"
	kdePACKey     = "Proxy Config Script"
)

func (k kde) onProxy(protocol, address string) error {
	host, port, err := net.SplitHostPort(address)
	if err != nil {
		return err
	}
	err = k.set(kdeKeys[protocol], formatKDEProxy(protocol, host, port))
	if err != nil {
		return err
	}
	return k.setManualMode(protocol)
}

func (k kde) offProxy(protocol string) error {
	err := k.del(kdeKeys[protocol])
	if err != nil {
		return err
	}
	return k.leaveManualMode()
}

func (k kde) getProxy(protocol string) (string, error) {
	mode, err := k.mode()
	if err != nil || mode != kdeManual {
		return "", err
	}
	value, err := k.get(kdeKeys[protocol])
	if err != nil {
		return "", err
	}
	return parseKDEProxy(value), nil
}

// setManualMode turns manual mode on. Like GNOME, KDE keeps the proxies of a
// configuration that was switched off, so coming from another mode it first
// forgets the proxies other than keep.
func (k kde) setManualMode(keep string) error {
	mode, err := k.mode()
	if err != nil {
		return err
	}
	if mode == kdeManual {
		return nil
	}
	for _, other := range protocols {
		if other == keep {
			continue
		}
		err = k.del(kdeKeys[other])
		if err != nil {
			return err
		}
	}
	return k.setMode(kdeManual)
}

// leaveManualMode turns manual mode off once no proxy is left.
func (k kde) leaveManualMode() error {
	mode, err := k.mode()
	if err != nil || mode != kdeManual {
		return err
	}
	for _, protocol := range protocols {
		value, err := k.get(kdeKeys[protocol])
		if err != nil {
			return err
		}
		if parseKDEProxy(value) != "" {
			return nil
		}
	}
	return k.setMode(kdeNone)
}

func (k kde) onNoProxy(list []string) error {
	list = nonEmpty(list)
	if len(list) == 0 {
		return k.del(kdeNoProxyKey)
	}
	return k.set(kdeNoProxyKey, strings.Join(list, ","))
}

func (k kde) getNoProxy() ([]string, error) {
	value, err := k.get(kdeNoProxyKey)
	if err != nil {
		return nil, err
	}
	list := []string{}
	for _, item := range strings.Split(value, ",") {
		if item = strings.TrimSpace(item); item != "" {
			list = append(list, item)
		}
	}
	return list, nil
}

func (k kde) onPAC(pac string) error {
	err := k.set(kdePACKey, pac)
	if err != nil {
		return err
	}
	return k.setMode(kdePAC)
}

func (k kde) offPAC() error {
	mode, err := k.mode()
	if err != nil {
		return err
	}
	if mode == kdePAC {
		err = k.setMode(kdeNone)
		if err != nil {
			return err
		}
	}
	return k.del(kdePACKey)
}

func (k kde) getPAC() (string, error) {
	mode, err := k.mode()
	if err != nil || mode != kdePAC {
		return "", err
	}
	return k.get(kdePACKey)
}

func (k kde) onAutoDetect() error {
	return k.setMode(kdeAutoDetect)
}

func (k kde) offAutoDetect() error {
	mode, err := k.mode()
	if err != nil || mode != kdeAutoDetect {
		return err
	}
	return k.setMode(kdeNone)
}

func (k kde) getAutoDetect() (bool, error) {
	mode, err := k.mode()
	return mode == kdeAutoDetect, err
}

// mode returns the value of ProxyType, which is none when it is not set.
func (k kde) mode() (int, error) {
	value, err := k.get("ProxyType")
	if err != nil || value == "" {
		return kdeNone, err
	}
	return strconv.Atoi(value)
}

func (k kde) setMode(mode int) error {
	return k.set("ProxyType", strconv.Itoa(mode))
}

// formatKDEProxy writes a proxy as KDE does, with a space before the port.
func formatKDEProxy(protocol, host, port string) string {
	scheme := "http://"
	if protocol == protocolSOCKS {
		scheme = "socks://"
	}
	if strings.Contains(host, ":") {
		host = "[" + host + "]"
	}
	return scheme + host + " " + port
}

// parseKDEProxy reads a proxy as KDE writes it, "http://host port", or as
// "host:port", and returns its host:port.
func parseKDEProxy(value string) string {
	value = strings.TrimSpace(value)
	if i := strings.Index(value, "://"); i >= 0 {
		value = value[i+len("://"):]
	}
	value = strings.TrimSuffix(value, "/")
	if i := strings.LastIndex(value, " "); i >= 0 {
		host := strings.TrimSpace(value[:i])
		host = strings.TrimSuffix(strings.TrimPrefix(host, "["), "]")
		return net.JoinHostPort(host, strings.TrimSpace(value[i+1:]))
	}
	return value
}

func (k kde) get(key string) (string, error) {
	return command(k.read, "--file", "kioslaverc", "--group", "Proxy Settings", "--key", key)
}

func (k kde) set(key, value string) error {
	_, err := command(k.write, "--file", "kioslaverc", "--group", "Proxy Settings", "--key", key, value)
	if err != nil {
		return err
	}
	k.notify()
	return nil
}

func (k kde) del(key string) error {
	_, err := command(k.write, "--file", "kioslaverc", "--group", "Proxy Settings", "--key", key, "--delete")
	if err != nil {
		return err
	}
	k.notify()
	return nil
}

// notify tells the running programs of KDE to read the proxy settings again,
// as the settings of the desktop do. Without a session bus there is nobody to
// tell, so a failure is no error.
func (k kde) notify() {
	command("dbus-send", "--type=signal", "/KIO/Scheduler", "org.kde.KIO.Scheduler.reparseSlaveConfiguration", "string:")
}
