// Package run is the only place mdlive starts another program, so that a
// failed tool's own output always reaches the error.
package run

import (
	"bytes"
	"fmt"
	"os/exec"
	"strings"
)

// Cmd runs name with args in dir and returns its combined output. On
// failure the error carries that output, which is where Quarto and d2 say
// what went wrong.
func Cmd(dir, name string, args ...string) (string, error) {
	c := exec.Command(name, args...)
	c.Dir = dir
	var out bytes.Buffer
	c.Stdout = &out
	c.Stderr = &out
	if err := c.Run(); err != nil {
		return out.String(), fmt.Errorf("%s %s: %w\n%s", name, strings.Join(args, " "), err, strings.TrimSpace(out.String()))
	}
	return out.String(), nil
}

// Start launches name and does not wait for it: a browser outlives mdlive.
func Start(name string, args ...string) error {
	c := exec.Command(name, args...)
	if err := c.Start(); err != nil {
		return err
	}
	go func() { _ = c.Wait() }()
	return nil
}

// Look reports where name is on the PATH, or "" when it is not.
func Look(name string) string {
	p, err := exec.LookPath(name)
	if err != nil {
		return ""
	}
	return p
}

// Pipe runs name with args in dir, feeding it stdin, and returns what it
// wrote to stdout. stderr goes into the error on failure, and nowhere on
// success: d2 reports "success" there.
func Pipe(dir string, stdin []byte, name string, args ...string) ([]byte, error) {
	c := exec.Command(name, args...)
	c.Dir = dir
	c.Stdin = bytes.NewReader(stdin)
	var out, errb bytes.Buffer
	c.Stdout = &out
	c.Stderr = &errb
	if err := c.Run(); err != nil {
		return nil, fmt.Errorf("%s: %w\n%s", name, err, strings.TrimSpace(errb.String()))
	}
	return out.Bytes(), nil
}
