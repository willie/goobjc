//go:build darwin && !tinygo

package goobjc

// tinygo test cannot build a test binary with -scheduler=none on darwin, so
// the tests are programs under testdata, each with the output it must print
// in want.txt. This test runs them with the TinyGo named by $TINYGO (default:
// tinygo on $PATH).

import (
	"cmp"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func TestPrograms(t *testing.T) {
	tinygo := cmp.Or(os.Getenv("TINYGO"), "tinygo")
	programs := []struct {
		name  string
		needs string // the -gc it needs, or "" if any works
	}{
		{"messaging", ""},
		{"strings", ""},
		{"lifetime", "rc"},
		{"goclass", "rc"},
	}
	for _, p := range programs {
		want, err := os.ReadFile(filepath.Join("testdata", p.name, "want.txt"))
		if err != nil {
			t.Fatal(err)
		}
		gcs := []string{"rc", "conservative"}
		if p.needs != "" {
			gcs = []string{p.needs}
		}
		for _, gc := range gcs {
			for _, opt := range []string{"0", "2"} {
				t.Run(p.name+"/gc="+gc+"/opt="+opt, func(t *testing.T) {
					t.Parallel()
					args := []string{"run", "-gc=" + gc, "-scheduler=none", "-opt=" + opt}
					if gc == "rc" {
						args = append(args, "-tags=rcdebug")
					}
					args = append(args, "./testdata/"+p.name)
					out, err := exec.Command(tinygo, args...).CombinedOutput()
					if err != nil {
						t.Fatalf("tinygo %v: %v\n%s", args, err, out)
					}
					if string(out) != string(want) {
						t.Errorf("tinygo %v\ngot:\n%s\nwant:\n%s", args, out, want)
					}
				})
			}
		}
	}
}
