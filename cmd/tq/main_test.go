package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestMain(t *testing.T) {
	args := []string{
		"-q",
		".fruit[0].color[].name",
		"-i",
		"-m",
		"-t",
		"-s",
		"  ",
	}
	tomlInput := `
[[fruit]]
  name = "apple"

  [fruit.geometry]
    shape = "round"

  [[fruit.color]]
    name = "red"

  [[fruit.color]]
    name = "green"

[[fruit]]
  name = "banana"

  [[fruit.color]]
    name = "yellow"
`
	input := strings.NewReader(tomlInput)
	var output bytes.Buffer
	exitCode, err := run(args, input, &output)
	if exitCode != exitSuccess {
		t.Errorf("have: %d; want: %d", exitCode, exitSuccess)
	}
	if err != nil {
		t.Errorf("should not return an error: %s", err)
	}
	want := `red
green
`
	if have := output.String(); have != want {
		t.Errorf("have: %s\nwant: %s", have, want)
	}
}

func TestRunSelectedValues(t *testing.T) {
	for _, tc := range []struct {
		input string
		want  string
	}{
		{"0xFFFF", "65535"},
		{"5e-3", "0.005"},
		{"false", "false"},
		{"2026-10-12 22:00", "2026-10-12T22:00:00"},
		{"[1, 2]", "[1, 2]"},
		{"[{id = 1}, {id = 2}]", "[{id = 1}, {id = 2}]"},
		{"{port = 8080}", "port = 8080"},
	} {
		t.Run(tc.input, func(t *testing.T) {
			input := strings.NewReader("value = " + tc.input)
			var output bytes.Buffer
			_, err := run([]string{"-q", ".value"}, input, &output)
			if err != nil {
				t.Fatal(err)
			}
			if have, want := output.String(), tc.want+"\n"; have != want {
				t.Errorf("have: %q, want: %q", have, want)
			}
		})
	}
}
