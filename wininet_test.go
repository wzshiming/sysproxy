package sysproxy

import (
	"errors"
	"fmt"
	"reflect"
	"strconv"
	"strings"
	"testing"
)

// fakeReg stands in for reg.exe on the Internet Settings key, answering in
// the form the real one uses.
type fakeReg struct {
	t      *testing.T
	names  []string
	values map[string]regValue
	// notified counts the notifications sent to WinINet.
	notified int
	calls    []string
}

type regValue struct {
	typ  string
	data string
}

func newFakeReg(t *testing.T) *fakeReg {
	f := &fakeReg{t: t, values: map[string]regValue{}}
	// What a new account starts with.
	f.put("CertificateRevocation", "REG_DWORD", "1")
	f.put("User Agent", "REG_SZ", "Mozilla/4.0 (compatible; MSIE 8.0; Win32)")
	f.put("ProxyEnable", "REG_DWORD", "0")
	return f
}

func (f *fakeReg) put(name, typ, data string) {
	if typ == "REG_DWORD" {
		n, err := strconv.ParseUint(data, 0, 32)
		if err != nil {
			f.t.Fatalf("bad REG_DWORD %q for %s", data, name)
		}
		data = fmt.Sprintf("0x%x", n)
	}
	if _, ok := f.values[name]; !ok {
		f.names = append(f.names, name)
	}
	f.values[name] = regValue{typ, data}
}

func (f *fakeReg) remove(name string) {
	delete(f.values, name)
	for i, n := range f.names {
		if n == name {
			f.names = append(f.names[:i], f.names[i+1:]...)
			return
		}
	}
}

func (f *fakeReg) notify() error {
	f.notified++
	return nil
}

func (f *fakeReg) backend() wininet {
	return wininet{run: f.run, notify: f.notify}
}

func (f *fakeReg) run(name string, arg ...string) (string, error) {
	f.calls = append(f.calls, name+" "+strings.Join(arg, " "))
	if name != "reg" || len(arg) < 2 || arg[1] != wininetKey {
		f.t.Fatalf("unexpected command: %s %q", name, arg)
	}
	switch {
	case arg[0] == "query" && len(arg) == 2:
		var b strings.Builder
		b.WriteString("\r\n" + wininetKey + "\r\n")
		for _, name := range f.names {
			v := f.values[name]
			b.WriteString("    " + name + "    " + v.typ + "    " + v.data + "\r\n")
		}
		b.WriteString("\r\n" + wininetKey + `\5.0` + "\r\n")
		b.WriteString(wininetKey + `\Connections` + "\r\n")
		// The real command hands its output over trimmed.
		return strings.TrimSpace(b.String()), nil
	case arg[0] == "add" && len(arg) == 9 &&
		arg[2] == "/v" && arg[4] == "/t" && arg[6] == "/d" && arg[8] == "/f":
		f.put(arg[3], arg[5], arg[7])
		return "The operation completed successfully.", nil
	case arg[0] == "delete" && len(arg) == 5 && arg[2] == "/v" && arg[4] == "/f":
		if _, ok := f.values[arg[3]]; !ok {
			return "", errors.New("ERROR: The system was unable to find the specified registry key or value.")
		}
		f.remove(arg[3])
		return "The operation completed successfully.", nil
	}
	f.t.Fatalf("unexpected command: %s %q", name, arg)
	return "", nil
}

func TestWininet(t *testing.T) {
	f := newFakeReg(t)
	testBackend(t, f.backend(), false)

	// ProxyEnable may be missing altogether.
	f = newFakeReg(t)
	f.remove("ProxyEnable")
	testBackend(t, f.backend(), false)
}

// The programs that are running learn about every change.
func TestWininetNotifies(t *testing.T) {
	f := newFakeReg(t)
	w := f.backend()

	steps := []struct {
		name string
		do   func() error
		want int
	}{
		{"setProxy", func() error { return w.setProxy(kindHTTP, "127.0.0.1", "8080") }, 1},
		{"getProxy", func() error { _, err := w.getProxy(kindHTTP); return err }, 0},
		{"clearProxy", func() error { return w.clearProxy(kindHTTP) }, 1},
		{"clearProxy again", func() error { return w.clearProxy(kindHTTP) }, 0},
		{"setPAC", func() error { return w.setPAC("http://pac.example.com/") }, 1},
		{"getPAC", func() error { _, err := w.getPAC(); return err }, 0},
		{"clearPAC", w.clearPAC, 1},
		{"clearPAC again", w.clearPAC, 0},
		{"setNoProxy", func() error { return w.setNoProxy([]string{"<local>"}) }, 1},
		{"getNoProxy", func() error { _, err := w.getNoProxy(); return err }, 0},
		{"setNoProxy empty", func() error { return w.setNoProxy(nil) }, 1},
	}
	for _, step := range steps {
		f.notified = 0
		if err := step.do(); err != nil {
			t.Errorf("%s: %v", step.name, err)
		}
		if f.notified != step.want {
			t.Errorf("%s notified WinINet %d times, want %d", step.name, f.notified, step.want)
		}
	}

	// A failed notification is an error: the change did not take effect.
	w.notify = func() error { return errors.New("no wininet") }
	if err := w.setProxy(kindHTTP, "127.0.0.1", "8080"); err == nil {
		t.Error("setProxy worked although WinINet could not be notified")
	}
}

func TestWininetProxyServer(t *testing.T) {
	// One proxy for every protocol.
	f := newFakeReg(t)
	f.put("ProxyEnable", "REG_DWORD", "1")
	f.put("ProxyServer", "REG_SZ", "10.0.0.1:3128")
	w := f.backend()

	for _, kind := range []string{kindHTTP, kindHTTPS} {
		if got, err := w.getProxy(kind); err != nil || got != "10.0.0.1:3128" {
			t.Errorf("getProxy(%s) = %q, %v, want 10.0.0.1:3128", kind, got, err)
		}
	}
	// Changing one kind keeps the proxy for the others, and does not make
	// a SOCKS proxy out of it.
	if err := w.setProxy(kindHTTPS, "127.0.0.1", "8443"); err != nil {
		t.Fatal(err)
	}
	if got, want := f.values["ProxyServer"].data, "ftp=10.0.0.1:3128;http=10.0.0.1:3128;https=127.0.0.1:8443"; got != want {
		t.Errorf("ProxyServer = %q, want %q", got, want)
	}
	if got := f.values["ProxyEnable"].data; got != "0x1" {
		t.Errorf("ProxyEnable = %s, want 0x1", got)
	}

	// The proxies of other kinds survive too, and keep the configuration on.
	f = newFakeReg(t)
	f.put("ProxyEnable", "REG_DWORD", "1")
	f.put("ProxyServer", "REG_SZ", "http=10.0.0.1:3128;socks=10.0.0.2:1080")
	w = f.backend()
	if err := w.clearProxy(kindHTTP); err != nil {
		t.Fatal(err)
	}
	if got, want := f.values["ProxyServer"].data, "socks=10.0.0.2:1080"; got != want {
		t.Errorf("ProxyServer = %q, want %q", got, want)
	}
	if got := f.values["ProxyEnable"].data; got != "0x1" {
		t.Errorf("ProxyEnable = %s, want 0x1", got)
	}

	// The ProxyServer of a configuration that is switched off is not in
	// effect: it is not reported, not touched by turning a proxy off, and
	// not brought back by turning one on.
	f = newFakeReg(t)
	f.put("ProxyServer", "REG_SZ", "http=stale.example.com:3128;https=stale.example.com:3128")
	w = f.backend()
	if got, err := w.getProxy(kindHTTP); err != nil || got != "" {
		t.Errorf("getProxy(http) = %q, %v, want none", got, err)
	}
	before := len(f.calls)
	if err := w.clearProxy(kindHTTP); err != nil {
		t.Fatal(err)
	}
	for _, call := range f.calls[before:] {
		if !strings.HasPrefix(call, "reg query ") {
			t.Errorf("clearProxy ran %q with nothing to turn off", call)
		}
	}
	if err := w.setProxy(kindHTTP, "127.0.0.1", "8080"); err != nil {
		t.Fatal(err)
	}
	if got, want := f.values["ProxyServer"].data, "http=127.0.0.1:8080"; got != want {
		t.Errorf("ProxyServer = %q, want %q", got, want)
	}
	if got, err := w.getProxy(kindHTTPS); err != nil || got != "" {
		t.Errorf("getProxy(https) = %q, %v, want none", got, err)
	}
}

// The PAC URL is in effect whenever it is set, whatever ProxyEnable says.
func TestWininetPAC(t *testing.T) {
	f := newFakeReg(t)
	f.put("ProxyEnable", "REG_DWORD", "1")
	f.put("ProxyServer", "REG_SZ", "http=10.0.0.1:3128")
	f.put("AutoConfigURL", "REG_SZ", "http://pac.example.com/")
	w := f.backend()

	if got, err := w.getPAC(); err != nil || got != "http://pac.example.com/" {
		t.Errorf("getPAC() = %q, %v", got, err)
	}
	if err := w.setPAC("http://other.example.com/"); err != nil {
		t.Fatal(err)
	}
	if err := w.clearPAC(); err != nil {
		t.Fatal(err)
	}
	if _, ok := f.values["AutoConfigURL"]; ok {
		t.Error("AutoConfigURL is still there")
	}
	if got := f.values["ProxyEnable"].data; got != "0x1" {
		t.Errorf("ProxyEnable = %s, want it untouched at 0x1", got)
	}
	if got, err := w.getProxy(kindHTTP); err != nil || got != "10.0.0.1:3128" {
		t.Errorf("getProxy(http) = %q, %v, want 10.0.0.1:3128", got, err)
	}
}

func TestWininetNoProxy(t *testing.T) {
	f := newFakeReg(t)
	w := f.backend()

	if got, err := w.getNoProxy(); err != nil || len(got) != 0 {
		t.Errorf("getNoProxy() = %q, %v, want none", got, err)
	}
	f.put("ProxyOverride", "REG_SZ", "localhost;127.*; 10.*;;<local>")
	got, err := w.getNoProxy()
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{"localhost", "127.*", "10.*", "<local>"}; !reflect.DeepEqual(got, want) {
		t.Errorf("getNoProxy() = %q, want %q", got, want)
	}
	if err := w.setNoProxy([]string{"a.example.com", "<local>"}); err != nil {
		t.Fatal(err)
	}
	if got, want := f.values["ProxyOverride"].data, "a.example.com;<local>"; got != want {
		t.Errorf("ProxyOverride = %q, want %q", got, want)
	}
}

func TestParseRegQuery(t *testing.T) {
	const key = `HKEY_CURRENT_USER\Software\Microsoft\Windows\CurrentVersion\Internet Settings`
	tests := []struct {
		name string
		out  string
		want map[string]string
	}{
		{
			name: "as reg.exe prints it",
			out: "\r\n" + key + "\r\n" +
				"    CertificateRevocation    REG_DWORD    0x1\r\n" +
				"    User Agent    REG_SZ    Mozilla/4.0 (compatible; MSIE 8.0; Win32)\r\n" +
				"    ZonesSecurityUpgrade    REG_BINARY    ABCDEF0123456789\r\n" +
				"    ProxyEnable    REG_DWORD    0x0\r\n" +
				"    ProxyServer    REG_SZ    http=127.0.0.1:8080;https=127.0.0.1:8080\r\n" +
				"    ProxyOverride    REG_SZ    \r\n" +
				"    AutoConfigURL    REG_SZ    http://127.0.0.1:1080/proxy.pac\r\n" +
				"\r\n" + key + `\5.0` + "\r\n" +
				key + `\Connections` + "\r\n",
			want: map[string]string{
				"CertificateRevocation": "0x1",
				"User Agent":            "Mozilla/4.0 (compatible; MSIE 8.0; Win32)",
				"ZonesSecurityUpgrade":  "ABCDEF0123456789",
				"ProxyEnable":           "0x0",
				"ProxyServer":           "http=127.0.0.1:8080;https=127.0.0.1:8080",
				"ProxyOverride":         "",
				"AutoConfigURL":         "http://127.0.0.1:1080/proxy.pac",
			},
		},
		{
			// The values of other keys are not the ones that were asked for.
			name: "subkey with values",
			out: key + "\n" +
				"    ProxyEnable    REG_DWORD    0x1\n" +
				"\n" + key + `\Connections` + "\n" +
				"    ProxyEnable    REG_DWORD    0x0\n" +
				"    SavedLegacySettings    REG_BINARY    46000000\n",
			want: map[string]string{"ProxyEnable": "0x1"},
		},
		{
			name: "data that was trimmed away or holds spaces",
			out: key + "\n" +
				"    ProxyServer    REG_SZ    a:1    b:2\n" +
				"    ProxyOverride    REG_SZ",
			want: map[string]string{"ProxyServer": "a:1    b:2", "ProxyOverride": ""},
		},
		{
			name: "key without values",
			out:  key + "\r\n\r\n" + key + `\5.0` + "\r\n",
			want: map[string]string{},
		},
		{
			name: "nothing",
			out:  "",
			want: map[string]string{},
		},
	}
	for _, test := range tests {
		if got := parseRegQuery(test.out); !reflect.DeepEqual(got, test.want) {
			t.Errorf("%s: parseRegQuery() = %q, want %q", test.name, got, test.want)
		}
	}
}

func TestProxyServer(t *testing.T) {
	tests := []struct {
		server string
		want   map[string]string
		// format is what the proxies are written back as; empty means the
		// same as server.
		format string
	}{
		{"", map[string]string{}, ""},
		{"http=a:1", map[string]string{"http": "a:1"}, ""},
		{"http=a:1;https=b:2", map[string]string{"http": "a:1", "https": "b:2"}, ""},
		{"https=b:2;http=a:1", map[string]string{"http": "a:1", "https": "b:2"}, "http=a:1;https=b:2"},
		{"HTTP=a:1 https=b:2", map[string]string{"http": "a:1", "https": "b:2"}, "http=a:1;https=b:2"},
		{"http=a:1;;socks=c:3;", map[string]string{"http": "a:1", "socks": "c:3"}, "http=a:1;socks=c:3"},
		{"http=;https=b:2", map[string]string{"https": "b:2"}, "https=b:2"},
		{"http=http://a:1", map[string]string{"http": "http://a:1"}, ""},
		{"a:1", map[string]string{"http": "a:1", "https": "a:1", "ftp": "a:1"}, "ftp=a:1;http=a:1;https=a:1"},
		{"https=b:2;a:1", map[string]string{"http": "a:1", "https": "b:2", "ftp": "a:1"}, "ftp=a:1;http=a:1;https=b:2"},
	}
	for _, test := range tests {
		got := parseProxyServer(test.server)
		if !reflect.DeepEqual(got, test.want) {
			t.Errorf("parseProxyServer(%q) = %q, want %q", test.server, got, test.want)
		}
		want := test.format
		if want == "" {
			want = test.server
		}
		if got := formatProxyServer(got); got != want {
			t.Errorf("formatProxyServer(%q) = %q, want %q", test.want, got, want)
		}
	}
}
