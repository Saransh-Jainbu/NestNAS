package cli

import "testing"

func TestCanOpenBrowser(t *testing.T) {
	for _, c := range []struct {
		name, goos string
		terminal   bool
		env        map[string]string
		want       bool
	}{
		{"windows double click", "windows", true, nil, true},
		{"mac terminal", "darwin", true, nil, true},
		{"linux desktop", "linux", true, map[string]string{"DISPLAY": ":0"}, true},
		{"linux wayland", "linux", true, map[string]string{"WAYLAND_DISPLAY": "wayland-0"}, true},
		{"linux without a screen", "linux", true, nil, false},
		{"over ssh", "darwin", true, map[string]string{"SSH_CONNECTION": "10.0.0.2 1 10.0.0.3 22"}, false},
		{"as a service", "linux", false, map[string]string{"DISPLAY": ":0"}, false},
		{"switched off", "windows", true, map[string]string{"NESTNAS_NO_BROWSER": "1"}, false},
	} {
		if got := canOpenBrowser(c.goos, c.terminal, func(k string) string { return c.env[k] }); got != c.want {
			t.Errorf("%s: got %v, want %v", c.name, got, c.want)
		}
	}
}
