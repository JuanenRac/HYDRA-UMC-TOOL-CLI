// =============================================================================
// HYDRA-UMC-TOOL-CLI - Interactive REPL tests: cmd/hydra-cli/shell_test.go
// Copyright (C) 2026 JuanenRac (Electro Hobby 3D) <electrohobby3d@gmail.com>
// GPL-3.0 - see LICENSE
// =============================================================================
package main

import (
	"bytes"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSplitShellWords(t *testing.T) {
	cases := []struct {
		name  string
		line  string
		want  []string
		error bool
	}{
		{name: "simple", line: "status --server http://x:3000", want: []string{"status", "--server", "http://x:3000"}},
		{name: "double_quoted_with_space", line: `config validate --config "my file.json"`, want: []string{"config", "validate", "--config", "my file.json"}},
		{name: "single_quoted_with_space", line: `config validate --config 'my file.json'`, want: []string{"config", "validate", "--config", "my file.json"}},
		{name: "collapses_repeated_whitespace", line: "  status   robots  ", want: []string{"status", "robots"}},
		{name: "empty_line", line: "", want: nil},
		{name: "unterminated_quote", line: `config validate --config "no closing quote`, error: true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := splitShellWords(tc.line)
			if tc.error {
				if err == nil {
					t.Fatalf("expected an error, got tokens %v", got)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if len(got) != len(tc.want) {
				t.Fatalf("got %v, want %v", got, tc.want)
			}
			for i := range got {
				if got[i] != tc.want[i] {
					t.Fatalf("got %v, want %v", got, tc.want)
				}
			}
		})
	}
}

func TestCmdShell_DispatchesEachLineAndStopsOnExit(t *testing.T) {
	var received [][]string
	fakeDispatch := func(args []string) ExitCode {
		received = append(received, args)
		return ExitOK
	}

	in := strings.NewReader("version\nstatus --server http://example.invalid:1\nexit\n")
	var out bytes.Buffer

	err := cmdShell(&out, in, nil, fakeDispatch)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(received) != 2 {
		t.Fatalf("expected 2 dispatched lines, got %d: %v", len(received), received)
	}
	if received[0][0] != "version" {
		t.Fatalf("first command = %v, want [version]", received[0])
	}
	if received[1][0] != "status" {
		t.Fatalf("second command = %v, want to start with status", received[1])
	}
}

func TestCmdShell_StopsCleanlyOnEOF(t *testing.T) {
	fakeDispatch := func(args []string) ExitCode { return ExitOK }
	in := strings.NewReader("version\n") // no exit/quit line - just runs out
	var out bytes.Buffer

	if err := cmdShell(&out, in, nil, fakeDispatch); err != nil {
		t.Fatalf("unexpected error on EOF: %v", err)
	}
}

func TestCmdShell_SkipsBlankLinesAndUnknownServerFlagUsage(t *testing.T) {
	fakeDispatch := func(args []string) ExitCode { return ExitOK }
	in := strings.NewReader("\n   \nquit\n")
	var out bytes.Buffer

	if err := cmdShell(&out, in, nil, fakeDispatch); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestCmdShell_RejectsExtraArguments(t *testing.T) {
	fakeDispatch := func(args []string) ExitCode { return ExitOK }
	var out bytes.Buffer

	err := cmdShell(&out, strings.NewReader(""), []string{"unexpected"}, fakeDispatch)
	if err == nil {
		t.Fatal("expected an error for an unrecognized extra argument")
	}
}

func TestCmdShell_SetsSessionServerFromFlag(t *testing.T) {
	original, hadOriginal := os.LookupEnv("HYDRA_CLI_SERVER")
	defer func() {
		if hadOriginal {
			os.Setenv("HYDRA_CLI_SERVER", original)
		} else {
			os.Unsetenv("HYDRA_CLI_SERVER")
		}
	}()
	os.Unsetenv("HYDRA_CLI_SERVER")

	fakeDispatch := func(args []string) ExitCode { return ExitOK }
	var out bytes.Buffer

	err := cmdShell(&out, strings.NewReader("quit\n"), []string{"--server", "http://session-target:9000"}, fakeDispatch)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got := os.Getenv("HYDRA_CLI_SERVER"); got != "http://session-target:9000" {
		t.Fatalf("HYDRA_CLI_SERVER = %q, want the session --server value", got)
	}
}

// TestCmdShell_SetsSessionServerAndTimeoutFromConfigFlag closes the real
// gap found while auditing the code: a --config
// file was already schema-validated, but no live command (including a
// `shell` session) ever consulted it - this proves --config passed to
// `shell` itself now becomes BOTH session defaults, so every line typed
// afterward (dispatched through the exact same resolveTarget every
// one-shot command uses) inherits the config file's server and timeout
// without retyping --config on every line.
func TestCmdShell_SetsSessionServerAndTimeoutFromConfigFlag(t *testing.T) {
	for _, name := range []string{"HYDRA_CLI_SERVER", "HYDRA_CLI_TIMEOUT_SEC"} {
		original, hadOriginal := os.LookupEnv(name)
		defer func(name, original string, hadOriginal bool) {
			if hadOriginal {
				os.Setenv(name, original)
			} else {
				os.Unsetenv(name)
			}
		}(name, original, hadOriginal)
		os.Unsetenv(name)
	}

	path := writeConfigFile(t, `{"server": "http://config-session-target:9100", "timeoutSec": 9}`)
	fakeDispatch := func(args []string) ExitCode { return ExitOK }
	var out bytes.Buffer

	err := cmdShell(&out, strings.NewReader("quit\n"), []string{"--config", path}, fakeDispatch)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got := os.Getenv("HYDRA_CLI_SERVER"); got != "http://config-session-target:9100" {
		t.Fatalf("HYDRA_CLI_SERVER = %q, want the session --config file's own server", got)
	}
	if got := os.Getenv("HYDRA_CLI_TIMEOUT_SEC"); got != "9" {
		t.Fatalf("HYDRA_CLI_TIMEOUT_SEC = %q, want the session --config file's own timeoutSec", got)
	}
}

func TestCmdShell_RefusesToNestAnotherShell(t *testing.T) {
	var received [][]string
	fakeDispatch := func(args []string) ExitCode {
		received = append(received, args)
		return ExitOK
	}
	var out bytes.Buffer

	err := cmdShell(&out, strings.NewReader("shell\nquit\n"), nil, fakeDispatch)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(received) != 0 {
		t.Fatalf("expected 'shell' to be intercepted before dispatch, got %v", received)
	}
	if !strings.Contains(out.String(), "already in an interactive shell") {
		t.Fatalf("expected a refusal notice, got output: %q", out.String())
	}
}

func TestCmdShell_ExitsWithTheCodeOfTheLastCommand(t *testing.T) {
	codes := map[string]ExitCode{"good": ExitOK, "bad": ExitUsageError}
	dispatch := func(args []string) ExitCode { return codes[args[0]] }

	var out bytes.Buffer
	err := cmdShell(&out, strings.NewReader("good\nbad\nquit\n"), nil, dispatch)
	if got := exitCodeFor(err); err == nil || got != ExitUsageError {
		t.Fatalf("exit code after a failing last command = %v (err %v), want %v", got, err, ExitUsageError)
	}

	out.Reset()
	if err := cmdShell(&out, strings.NewReader("bad\ngood\n"), nil, dispatch); err != nil {
		t.Fatalf("a later success must clear an earlier failure, got %v", err)
	}
}

type failingReader struct{}

func (failingReader) Read([]byte) (int, error) { return 0, errors.New("disk on fire") }

func TestCmdShell_ReportsAReadErrorInsteadOfEndingCleanly(t *testing.T) {
	var out bytes.Buffer
	err := cmdShell(&out, failingReader{}, nil, func([]string) ExitCode { return ExitOK })
	if err == nil || exitCodeFor(err) != ExitGeneralError {
		t.Fatalf("want a general error for an unreadable input, got %v", err)
	}
}

func TestShellNeverRunsTheLineOfAPassword(t *testing.T) {
	clearCredentials(t)
	srv, seen := fakeServer(t, func(r *http.Request, rec recorded) (int, string) { return 200, `{"token":"t","refreshToken":"r"}` })
	t.Setenv("HYDRA_CLI_SERVER", srv.URL)
	var out bytes.Buffer
	input := "login --user x --password-stdin\nS3cret-word\nlogin --password-stdin --nonsense\nOther-secret\nexit\n"
	var errOut string
	stdout := captureStdout(t, func() {
		errOut = captureStderr(t, func() {
			_ = cmdShell(&out, strings.NewReader(input), nil, run)
		})
	})
	all := out.String() + stdout + errOut
	if strings.Contains(all, "S3cret-word") || strings.Contains(all, "Other-secret") {
		t.Fatalf("a password was printed:\n%s", all)
	}
	if len(*seen) != 1 || (*seen)[0].Body["password"] != "S3cret-word" {
		t.Fatalf("the login did not read its password from the shell: %+v\n%s", *seen, all)
	}
}

func TestShellRefusesAPlanFromItsOwnInput(t *testing.T) {
	var out bytes.Buffer
	errOut := captureStderr(t, func() {
		_ = cmdShell(&out, strings.NewReader("plan-simulate --plan -\nexit\n"), nil, run)
	})
	if !strings.Contains(errOut, "cannot be used inside shell") {
		t.Fatalf("%q", errOut)
	}
}

func TestShellKeepsWhatTheConfigFileGave(t *testing.T) {
	clearCredentials(t)
	for _, name := range []string{"HYDRA_CLI_SERVER", "HYDRA_CLI_TIMEOUT_SEC", caFileEnv, allowInsecureEnv} {
		t.Setenv(name, "")
	}
	t.Setenv(tokenFileEnv, "")
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"appVersion":"0.8.0"}`))
	}))
	defer server.Close()
	tokenFile := filepath.Join(t.TempDir(), "session.json")
	config := writeConfigFile(t, `{"server":"`+server.URL+`","timeoutSec":7,"tokenFile":`+quoteJSON(tokenFile)+`,"caFile":`+quoteJSON(writeServerCA(t, server))+`}`)
	var seenToken, seenTimeout string
	stdout := captureStdout(t, func() {
		err := cmdShell(&bytes.Buffer{}, strings.NewReader("status\nexit\n"), []string{"--config", config}, func(args []string) ExitCode {
			code := run(args)
			seenToken, _ = sessionPath()
			seenTimeout = os.Getenv("HYDRA_CLI_TIMEOUT_SEC")
			return code
		})
		if err != nil {
			t.Errorf("shell --config: %v", err)
		}
	})
	if !strings.Contains(stdout, "0.8.0") || seenToken != tokenFile || seenTimeout != "7" {
		t.Fatalf("token file %q, timeout %q\n%s", seenToken, seenTimeout, stdout)
	}
}
