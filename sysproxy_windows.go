package sysproxy

import (
	"bufio"
	"bytes"
	"encoding/binary"
	"encoding/hex"
	"io"
	"net"
	"net/textproto"
	"sort"
	"strconv"
	"strings"
	"syscall"
)

const (
	settingPath = `HKEY_CURRENT_USER\Software\Microsoft\Windows\CurrentVersion\Internet Settings`
)

func OnNoProxy(list []string) error {
	return setAndReload("ProxyOverride", strings.Join(nonEmpty(list), ";"))
}

func OffNoProxy() error {
	return OnNoProxy(nil)
}

func GetNoProxy() ([]string, error) {
	m, err := get("ProxyOverride")
	if err != nil {
		return nil, err
	}
	return nonEmpty(strings.Split(m["ProxyOverride"], ";")), nil
}

func onProxy(protocol, address string) error {
	_, _, err := net.SplitHostPort(address)
	if err != nil {
		return err
	}
	m, err := getEnabledProxy()
	if err != nil {
		return err
	}
	m[protocol] = address
	return setAllProxy(m)
}

func offProxy(protocol string) error {
	m, err := getEnabledProxy()
	if err != nil {
		return err
	}
	delete(m, protocol)
	return setAllProxy(m)
}

func getProxy(protocol string) (string, error) {
	m, err := getEnabledProxy()
	if err != nil {
		return "", err
	}
	return m[protocol], nil
}

// getEnabledProxy returns the proxy of each protocol that is in effect:
// those of ProxyServer, or none while ProxyEnable is off.
func getEnabledProxy() (map[string]string, error) {
	b, err := proxyEnabled()
	if err != nil {
		return nil, err
	}
	if !b {
		return map[string]string{}, nil
	}
	return getAllProxy()
}

func setAllProxy(m map[string]string) error {
	list := make([]string, 0, len(m))
	for key, item := range m {
		if item == "" {
			continue
		}
		list = append(list, strings.Join([]string{key, item}, "="))
	}
	sort.Strings(list)
	err := set("ProxyServer", "REG_SZ", strings.Join(list, ";"))
	if err != nil {
		return err
	}
	err = useProxy(len(list) != 0)
	if err != nil {
		return err
	}
	return reloadWinProxy()
}

func getAllProxy() (map[string]string, error) {
	m, err := get("ProxyServer")
	if err != nil {
		return nil, err
	}
	return parseProxyServer(m["ProxyServer"]), nil
}

// parseProxyServer reads the value of ProxyServer: protocol=address pairs
// separated by semicolons, or a single address that is the proxy of every
// protocol but SOCKS.
func parseProxyServer(value string) map[string]string {
	proxy := map[string]string{}
	for _, item := range strings.Split(value, ";") {
		if item == "" {
			continue
		}
		n := strings.SplitN(item, "=", 2)
		if len(n) == 1 {
			// A proxy without a protocol is the proxy of every protocol
			// but SOCKS.
			proxy[protocolHTTP] = item
			proxy[protocolHTTPS] = item
			proxy[protocolFTP] = item
			break
		}
		proxy[n[0]] = n[1]
	}
	return proxy
}

func OnPAC(pac string) error {
	return setAndReload("AutoConfigURL", pac)
}

func OffPAC() error {
	m, err := get("AutoConfigURL")
	if err != nil {
		return err
	}
	// reg.exe fails to delete a value that is not there.
	if _, ok := m["AutoConfigURL"]; !ok {
		return nil
	}
	err = del("AutoConfigURL")
	if err != nil {
		return err
	}
	return reloadWinProxy()
}

func GetPAC() (string, error) {
	m, err := get("AutoConfigURL")
	if err != nil {
		return "", err
	}
	// WinINet uses the PAC URL whenever it is set, whatever ProxyEnable
	// says.
	return m["AutoConfigURL"], nil
}

// connectionsPath holds the settings of each connection, in a binary form of
// their own that the Internet Options dialog and the Settings app show. The
// automatic detection is only there.
const (
	connectionsPath    = settingPath + `\Connections`
	connectionSettings = "DefaultConnectionSettings"
)

// The flags of the connection settings, a DWORD at offset 8.
const (
	flagDirect     = 0x01
	flagAutoDetect = 0x08
)

func onAutoDetect() error {
	return setAutoDetect(true)
}

func offAutoDetect() error {
	on, err := getAutoDetect()
	if err != nil || !on {
		return err
	}
	return setAutoDetect(false)
}

func getAutoDetect() (bool, error) {
	blob, err := getConnectionSettings()
	if err != nil {
		return false, err
	}
	flags, ok := connectionFlags(blob)
	return ok && flags&flagAutoDetect != 0, nil
}

func setAutoDetect(on bool) error {
	blob, err := getConnectionSettings()
	if err != nil {
		return err
	}
	blob = withAutoDetect(blob, on)
	_, err = command(`reg`, `add`, connectionsPath, `/v`, connectionSettings, `/t`, `REG_BINARY`, `/d`, strings.ToUpper(hex.EncodeToString(blob)), `/f`)
	if err != nil {
		return err
	}
	return reloadWinProxy()
}

// getConnectionSettings returns the connection settings, or nil when there
// are none yet.
func getConnectionSettings() ([]byte, error) {
	out, err := command(`reg`, `query`, connectionsPath, `/v`, connectionSettings)
	if err != nil {
		// reg fails so when the key or the value is not there, as on an
		// account that has never changed its settings, and its message
		// is in the language of the system.
		return nil, nil
	}
	m, err := getFrom(out, connectionsPath, connectionSettings)
	if err != nil {
		return nil, err
	}
	return hex.DecodeString(m[connectionSettings])
}

// connectionFlags returns the flags of the connection settings blob, and
// whether it is long enough to have them.
func connectionFlags(blob []byte) (uint32, bool) {
	if len(blob) < 12 {
		return 0, false
	}
	return binary.LittleEndian.Uint32(blob[8:12]), true
}

// withAutoDetect returns a copy of the connection settings blob with the
// automatic detection on or off, and its counter of changes moved on. With
// no blob, it makes one that has nothing else set.
func withAutoDetect(blob []byte, on bool) []byte {
	if len(blob) < 12 {
		// The version, the counter, the flags, the lengths of the proxy,
		// of the bypass list and of the PAC URL, and the zeros that
		// follow them.
		blob = make([]byte, 56)
		binary.LittleEndian.PutUint32(blob[0:4], 0x46)
		binary.LittleEndian.PutUint32(blob[8:12], flagDirect)
	}
	out := append([]byte(nil), blob...)
	binary.LittleEndian.PutUint32(out[4:8], binary.LittleEndian.Uint32(out[4:8])+1)
	flags := binary.LittleEndian.Uint32(out[8:12])
	if on {
		flags |= flagAutoDetect
	} else {
		flags &^= flagAutoDetect
	}
	binary.LittleEndian.PutUint32(out[8:12], flags)
	return out
}

func set(key string, typ string, value string) error {
	_, err := command(`reg`, `add`, settingPath, `/v`, key, `/t`, typ, `/d`, value, `/f`)
	return err
}

// setAndReload writes a string value and has WinINet read the settings again.
func setAndReload(key string, value string) error {
	err := set(key, "REG_SZ", value)
	if err != nil {
		return err
	}
	return reloadWinProxy()
}

func get(keys ...string) (map[string]string, error) {
	buf, err := command(`reg`, `query`, settingPath)
	if err != nil {
		return nil, err
	}
	return getFrom(buf, settingPath, keys...)
}

func del(key string) error {
	_, err := command(`reg`, `delete`, settingPath, `/v`, key, `/f`)
	return err
}

func strBool(b bool) string {
	if b {
		return "1"
	}
	return "0"
}

func useProxy(b bool) error {
	return set("ProxyEnable", "REG_DWORD", strBool(b))
}

func proxyEnabled() (bool, error) {
	m, err := get("ProxyEnable")
	if err != nil {
		return false, err
	}
	// A new account may not have the value yet.
	if m["ProxyEnable"] == "" {
		return false, nil
	}
	i, err := strconv.ParseInt(m["ProxyEnable"], 0, 0)
	if err != nil {
		return false, err
	}
	return i != 0, nil
}

func reloadWinProxy() error {
	h, err := syscall.LoadLibrary("wininet.dll")
	if err != nil {
		return err
	}
	f, err := syscall.GetProcAddress(h, "InternetSetOptionW")
	if err != nil {
		return err
	}
	ret, _, errno := syscall.Syscall6(uintptr(f), 4, 0, 39, 0, 0, 0, 0)
	if ret != 1 {
		return errno
	}
	ret, _, errno = syscall.Syscall6(uintptr(f), 4, 0, 37, 0, 0, 0, 0)
	if ret != 1 {
		return errno
	}
	return nil
}

func getFrom(data string, path string, keys ...string) (map[string]string, error) {
	m := map[string]string{}
	index := strings.Index(data, path)
	if index == -1 {
		return m, nil
	}
	data = data[index+len(path):]
	reader := textproto.NewReader(bufio.NewReader(bytes.NewBufferString(data)))
	reader.ReadLine()
	for len(m) != len(keys) {
		row, err := reader.ReadLine()
		if err != nil {
			if err == io.EOF {
				break
			}
			return nil, err
		}
		if row == "" {
			break
		}
		row = strings.TrimSpace(row)
		s := strings.SplitN(row, "    ", 3)
		key := s[0]
		skip := true
		for _, k := range keys {
			if k == key {
				skip = false
				break
			}
		}
		if skip {
			continue
		}
		val := ""
		if len(s) == 3 {
			val = s[2]
		}
		m[key] = val
	}
	return m, nil
}
