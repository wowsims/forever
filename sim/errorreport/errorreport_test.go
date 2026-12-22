package errorreport

import (
	"os"
	"testing"
)

func TestDSN(t *testing.T) {
	const other = "https://key@example.com/1"
	unset := "unset"
	for name, test := range map[string]struct {
		version, doNotTrack, sentryDSN, want string
	}{
		"a release reports":                        {"v1.2.3", unset, unset, releaseDSN},
		"a development build does not":             {"development", unset, unset, ""},
		"a build without a version does not":       {"", unset, unset, ""},
		"an empty SENTRY_DSN turns a release off":  {"v1.2.3", unset, "", ""},
		"SENTRY_DSN replaces the target":           {"development", unset, other, other},
		"DO_NOT_TRACK=1 turns a release off":       {"v1.2.3", "1", unset, ""},
		"DO_NOT_TRACK=1 wins over SENTRY_DSN":      {"v1.2.3", "1", other, ""},
		"DO_NOT_TRACK=0 leaves a release as it is": {"v1.2.3", "0", unset, releaseDSN},
	} {
		t.Run(name, func(t *testing.T) {
			for key, value := range map[string]string{"DO_NOT_TRACK": test.doNotTrack, "SENTRY_DSN": test.sentryDSN} {
				// Setenv first, so the test puts the old value back.
				t.Setenv(key, value)
				if value == unset {
					os.Unsetenv(key)
				}
			}
			if got := DSN(test.version); got != test.want {
				t.Errorf("DSN(%q) = %q, want %q", test.version, got, test.want)
			}
		})
	}
}
