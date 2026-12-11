package sysproxy

import (
	"reflect"
	"strings"
	"testing"
)

// regQuery is what reg query prints for settingPath, once command has trimmed
// it: the values of the key, a blank line, then its subkeys.
var regQuery = strings.Join([]string{
	`HKEY_CURRENT_USER\Software\Microsoft\Windows\CurrentVersion\Internet Settings`,
	`    User Agent    REG_SZ    Mozilla/4.0 (compatible; MSIE 8.0; Win32)`,
	`    IE5_UA_Backup_Flag    REG_SZ    5.0`,
	`    ProxyEnable    REG_DWORD    0x1`,
	`    ProxyServer    REG_SZ    http=127.0.0.1:8080;https=127.0.0.1:8443`,
	`    ProxyOverride    REG_SZ    `,
	`    AutoConfigURL    REG_SZ    http://127.0.0.1/proxy.pac`,
	`    Spaced    REG_SZ    a    b`,
	``,
	`HKEY_CURRENT_USER\Software\Microsoft\Windows\CurrentVersion\Internet Settings\5.0`,
	`HKEY_CURRENT_USER\Software\Microsoft\Windows\CurrentVersion\Internet Settings\Cache`,
}, "\r\n")

func TestGetFrom(t *testing.T) {
	tests := []struct {
		name string
		data string
		keys []string
		want map[string]string
	}{
		{
			name: "one value",
			data: regQuery,
			keys: []string{"ProxyServer"},
			want: map[string]string{"ProxyServer": "http=127.0.0.1:8080;https=127.0.0.1:8443"},
		},
		{
			name: "several values",
			data: regQuery,
			keys: []string{"ProxyEnable", "AutoConfigURL"},
			want: map[string]string{"ProxyEnable": "0x1", "AutoConfigURL": "http://127.0.0.1/proxy.pac"},
		},
		{
			name: "name with a space",
			data: regQuery,
			keys: []string{"User Agent"},
			want: map[string]string{"User Agent": "Mozilla/4.0 (compatible; MSIE 8.0; Win32)"},
		},
		{
			name: "empty value",
			data: regQuery,
			keys: []string{"ProxyOverride"},
			want: map[string]string{"ProxyOverride": ""},
		},
		{
			// Only the first run of four spaces after the type separates.
			name: "value with four spaces",
			data: regQuery,
			keys: []string{"Spaced"},
			want: map[string]string{"Spaced": "a    b"},
		},
		{
			// An absent value is left out, so callers can tell it from an
			// empty one.
			name: "absent value",
			data: regQuery,
			keys: []string{"ProxyServer", "Missing"},
			want: map[string]string{"ProxyServer": "http=127.0.0.1:8080;https=127.0.0.1:8443"},
		},
		{
			// The subkeys after the blank line are not values.
			name: "subkey",
			data: regQuery,
			keys: []string{`HKEY_CURRENT_USER\Software\Microsoft\Windows\CurrentVersion\Internet Settings\5.0`},
			want: map[string]string{},
		},
		{
			name: "line feeds",
			data: strings.Replace(regQuery, "\r\n", "\n", -1),
			keys: []string{"ProxyEnable"},
			want: map[string]string{"ProxyEnable": "0x1"},
		},
		{
			name: "no key",
			data: "",
			keys: []string{"ProxyEnable"},
			want: map[string]string{},
		},
	}
	for _, test := range tests {
		got, err := getFrom(test.data, settingPath, test.keys...)
		if err != nil {
			t.Errorf("%s: %v", test.name, err)
			continue
		}
		if !reflect.DeepEqual(got, test.want) {
			t.Errorf("%s: getFrom() = %q, want %q", test.name, got, test.want)
		}
	}
}

func TestParseProxyServer(t *testing.T) {
	tests := []struct {
		value string
		want  map[string]string
	}{
		{"", map[string]string{}},
		{"http=127.0.0.1:8080", map[string]string{"http": "127.0.0.1:8080"}},
		{
			"ftp=127.0.0.1:21;http=127.0.0.1:8080;https=127.0.0.1:8443;socks=127.0.0.1:1080",
			map[string]string{
				"ftp":   "127.0.0.1:21",
				"http":  "127.0.0.1:8080",
				"https": "127.0.0.1:8443",
				"socks": "127.0.0.1:1080",
			},
		},
		// A trailing or doubled separator adds nothing.
		{"http=127.0.0.1:8080;;https=127.0.0.1:8443;", map[string]string{"http": "127.0.0.1:8080", "https": "127.0.0.1:8443"}},
		// An address without a protocol is the proxy of every protocol but
		// SOCKS.
		{"127.0.0.1:8080", map[string]string{"http": "127.0.0.1:8080", "https": "127.0.0.1:8080", "ftp": "127.0.0.1:8080"}},
		{"[::1]:8080", map[string]string{"http": "[::1]:8080", "https": "[::1]:8080", "ftp": "[::1]:8080"}},
	}
	for _, test := range tests {
		got := parseProxyServer(test.value)
		if !reflect.DeepEqual(got, test.want) {
			t.Errorf("parseProxyServer(%q) = %q, want %q", test.value, got, test.want)
		}
	}
}
