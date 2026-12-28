//go:build darwin

package cli

import "testing"

func TestLaunchdLabel(t *testing.T) {
	const listing = "PID\tStatus\tLabel\n" +
		"-\t0\tcom.y3owk1n.neru\n" +
		"420\t0\tcom.example.other\n" +
		"42\t-9\tdev.oku.neru\n" +
		"77\t0\tapplication.com.y3owk1n.neru.1.2\n"

	testCases := []struct {
		name string
		pid  int
		want string
	}{
		{name: "login job", pid: 42, want: "dev.oku.neru"},
		{name: "app opened from Finder", pid: 77, want: "application.com.y3owk1n.neru.1.2"},
		{name: "started from a terminal", pid: 4, want: ""},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			if got := launchdLabel(listing, testCase.pid); got != testCase.want {
				t.Errorf("launchdLabel() = %q, want %q", got, testCase.want)
			}
		})
	}
}
