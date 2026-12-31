//go:build unix

package main

import (
	"log"
	"net/http"
	"os"
	"testing"
)

type registrationTransport struct {
	attempts int
}

func (tr *registrationTransport) RoundTrip(*http.Request) (*http.Response, error) {
	tr.attempts++
	status := http.StatusCreated
	if tr.attempts == 1 {
		status = http.StatusUnprocessableEntity
	}
	return &http.Response{StatusCode: status, Status: http.StatusText(status), Body: http.NoBody}, nil
}

func TestDedupOnlyMarksSuccessfulRegistrations(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)
	t.Setenv("PATH", dir)
	const timew = "#!/bin/sh\nprintf '%s\\n' \"$*\" >> annotations\n"
	if err := os.WriteFile("timew", []byte(timew), 0o700); err != nil {
		t.Fatal(err)
	}

	const input = `reports.gitlabspend.host: gitlab.invalid
reports.gitlabspend.token: unused
reports.gitlabspend.dedup: yes
confirmation: no

[
  {"id":1,"start":"20260314T090000Z","end":"20260314T100000Z","annotation":"gitlab:group/project#10"},
  {"id":2,"start":"20260314T100000Z","end":"20260314T110000Z","annotation":"gitlab:group/project#20"}
]`
	if err := os.WriteFile("input", []byte(input), 0o600); err != nil {
		t.Fatal(err)
	}
	f, err := os.Open("input")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()

	stdin, transport, writer := os.Stdin, http.DefaultTransport, log.Writer()
	defer func() {
		os.Stdin, http.DefaultTransport = stdin, transport
		log.SetOutput(writer)
	}()
	tr := &registrationTransport{}
	os.Stdin, http.DefaultTransport = f, tr
	main()

	if tr.attempts != 2 {
		t.Fatalf("expected both registrations to be attempted, got %d", tr.attempts)
	}
	got, err := os.ReadFile("annotations")
	if err != nil {
		t.Fatal(err)
	}
	const want = "annotate @2 registered:gitlab:group/project#20\n"
	if string(got) != want {
		t.Errorf("timew calls = %q, want %q", got, want)
	}
}
