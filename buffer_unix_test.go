//go:build aix || linux || darwin || freebsd || openbsd || netbsd || dragonfly || solaris
// +build aix linux darwin freebsd openbsd netbsd dragonfly solaris

package prompt

import (
	"io/ioutil"
	"os"
	"strings"
	"testing"
)

func TestRefreshLongPrompt(t *testing.T) {
	for _, prefix := range []string{"12345678", "a long prompt: "} {
		out, err := ioutil.TempFile("", "prompt")
		if err != nil {
			t.Fatal(err)
		}
		defer os.Remove(out.Name())
		defer out.Close()

		buf := NewBuffer(prefix, out, true)
		buf.Cols = 8
		if err := buf.Refresh(); err != nil {
			t.Fatal(err)
		}
		if err := buf.Insert('a', 'b'); err != nil {
			t.Fatal(err)
		}
		if got := buf.String(); got != "ab" {
			t.Fatalf("buffer = %q, want ab", got)
		}
		data, err := ioutil.ReadFile(out.Name())
		if err != nil {
			t.Fatal(err)
		}
		if strings.Count(string(data), prefix+"\r\n") != 1 {
			t.Errorf("expected prompt once on its own line in %q", data)
		}
		if strings.Contains(string(data), "\x1b[0C") {
			t.Errorf("cursor moved right on an empty line in %q", data)
		}
		if !strings.Contains(string(data), "ab") {
			t.Errorf("input not visible in %q", data)
		}
	}
}
