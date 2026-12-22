package errorreport

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/getsentry/sentry-go"
	"github.com/wowsims/forever/sim/selfupdate"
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

func TestUpdateError(t *testing.T) {
	transport := &sentry.MockTransport{}
	if err := sentry.Init(sentry.ClientOptions{Dsn: "https://key@example.com/1", Transport: transport}); err != nil {
		t.Fatal(err)
	}
	home := filepath.Join(t.TempDir(), "PlayerName")
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	executable, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}

	UpdateError("apply", fmt.Errorf("%w: read-only", selfupdate.ErrNotWritable))
	UpdateError("apply", fmt.Errorf("downloading: %w", context.Canceled))
	if n := len(transport.Events()); n != 0 {
		t.Fatalf("%d reports for a read-only folder and a closed page, want none", n)
	}

	UpdateError("apply", errors.New("rename "+executable+" "+filepath.Join(home, "sim")+": file busy"))
	events := transport.Events()
	if len(events) != 1 {
		t.Fatalf("%d reports for a failed update, want 1", len(events))
	}
	message := events[0].Exception[0].Value
	if strings.Contains(message, "PlayerName") || strings.Contains(message, filepath.Dir(executable)) {
		t.Errorf("the report holds a local folder: %s", message)
	}
	if !strings.Contains(message, "file busy") {
		t.Errorf("the report lost its cause: %s", message)
	}
}
