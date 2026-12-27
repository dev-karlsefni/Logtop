package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

type Cases struct {
	name     string
	content  string
	arg      []string
	contains []string
	missing  []string
	order    []string
	want     int
}

func TestRun(t *testing.T) {

	dir := t.TempDir()
	path := filepath.Join(dir, "sample.txt")
	fixture := "go go go go go\ner er er nil if if\nreturn aa bb cc dd ee ff gg\n"

	cases := []Cases{

		{
			"default n is 10",
			fixture,
			[]string{path},
			[]string{"go", "er", "if", "aa", "bb", "cc", "dd", "ee", "ff", "gg"},
			[]string{"nil", "return"},
			nil,
			0,
		},
		{
			"n cut to 2",
			fixture,
			[]string{"-n", "2", path},
			[]string{"go", "er"},
			[]string{"if", "nil", "return", "aa", "bb", "cc", "dd", "ee", "ff", "gg"},
			nil,
			0,
		},
		{
			"n larger than word count",
			fixture,
			[]string{"-n", "99", path},
			[]string{"nil", "return", "gg"},
			nil,
			nil,
			0,
		},
		{
			"missing file",
			"irrelevant",
			[]string{filepath.Join(dir, "nope.txt")},
			nil,
			nil,
			nil,
			1,
		},
		{
			"no arguments",
			"irrelevant",
			[]string{},
			nil,
			nil,
			nil,
			2,
		},
		{
			"negative n",
			fixture,
			[]string{"-n", "-1", path},
			nil,
			nil,
			nil,
			2,
		},
		{
			"tiebreak is alphabetical",
			"cc bb aa\n",
			[]string{path},
			nil,
			nil,
			[]string{"aa", "bb", "cc"},
			0,
		},
		{
			"sort descending by count",
			"aa aa aa bb bb cc\n",
			[]string{path},
			nil,
			nil,
			[]string{"aa", "bb", "cc"},
			0,
		},
	}

	for _, c := range cases {

		os.WriteFile(path, []byte(c.content), 0644)

		t.Run(c.name, func(t *testing.T) {

			var out, terr bytes.Buffer
			codeGot := run(c.arg, &out, &terr)

			if codeGot != c.want {
				t.Errorf("exit code: want %d, got %d\nstderr:\n%s", c.want, codeGot, terr.String())
			}

			if c.want != 0 {
				if out.Len() != 0 {
					t.Fatal("want nothing on stdout")
				}
				if terr.Len() == 0 {
					t.Fatal("want a usage message on stderr")
				}
			}

			got := out.String()
			prev := -1

			for _, w := range c.order {

				idx := strings.Index(got, w)

				if idx < 0 {
					t.Errorf("order: %q missing from output\ngot:\n%s", w, got)
					continue
				}

				if idx < prev {
					t.Errorf("order: %q out of place\ngot:\n%s", w, got)
				}

				prev = idx
			}

			for _, want := range c.contains {
				if !strings.Contains(got, want) {
					t.Errorf("missing %q\noutput:\n%s", want, got)
				}
			}

			for _, bad := range c.missing {
				if strings.Contains(got, bad) {
					t.Errorf("stdout should not contain %q\noutput:\n%s", bad, got)
				}
			}

		})
	}

}
