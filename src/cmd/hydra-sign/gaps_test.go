// HYDRA-UMC-TOOL-CLI - src/cmd/hydra-sign/gaps_test.go
// Copyright (C) 2026 JuanenRac (Electro Hobby 3D) <electrohobby3d@gmail.com>
// GPL-3.0-or-later - see LICENSE
//
// Edge cases of the signing tool: keys of another type, damaged sidecar files and failing writes.
// Every key is made for the test; no real key is read.
package main

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509"
	"encoding/base64"
	"encoding/pem"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writePEM(t *testing.T, path, kind string, der []byte) {
	t.Helper()
	if err := os.WriteFile(path, pem.EncodeToMemory(&pem.Block{Type: kind, Bytes: der}), 0o600); err != nil {
		t.Fatal(err)
	}
}

func TestAKeyOfAnotherTypeIsRefused(t *testing.T) {
	f := newFixture(t)
	ec, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	privDer, err := x509.MarshalPKCS8PrivateKey(ec)
	if err != nil {
		t.Fatal(err)
	}
	pubDer, err := x509.MarshalPKIXPublicKey(&ec.PublicKey)
	if err != nil {
		t.Fatal(err)
	}
	ecPrivate := filepath.Join(f.dir, "ec-private.pem")
	ecPublic := filepath.Join(f.dir, "ec-public.pem")
	writePEM(t, ecPrivate, "PRIVATE KEY", privDer)
	writePEM(t, ecPublic, "PUBLIC KEY", pubDer)

	code, _, errOut := call("sign", "--key", ecPrivate, f.binary)
	if code != 1 || !strings.Contains(errOut, "not an Ed25519 key") {
		t.Fatalf("an EC private key must be refused: %d %q", code, errOut)
	}
	code, _, errOut = call("pubkey", "--key", ecPrivate)
	if code != 1 || !strings.Contains(errOut, "not an Ed25519 key") {
		t.Fatalf("pubkey with an EC private key must be refused: %d %q", code, errOut)
	}
	code, _, errOut = call("verify", "--pub", ecPublic, f.binary)
	if code != 1 || !strings.Contains(errOut, "not an Ed25519 key") {
		t.Fatalf("an EC public key must be refused: %d %q", code, errOut)
	}
	if _, err := os.Stat(f.binary + ".sig"); err == nil {
		t.Fatal("a refused key must not leave a signature behind")
	}
}

func TestKeyFilesThatAreNotKeysAreRefused(t *testing.T) {
	f := newFixture(t)
	garbage := filepath.Join(f.dir, "garbage.pem")
	writePEM(t, garbage, "PRIVATE KEY", []byte("these bytes are not DER"))
	if code, _, errOut := call("sign", "--key", garbage, f.binary); code != 1 || !strings.Contains(errOut, "not a PKCS#8 key") {
		t.Fatalf("garbage private key: %d %q", code, errOut)
	}
	if code, _, errOut := call("verify", "--pub", garbage, f.binary); code != 1 || !strings.Contains(errOut, "not a PKIX key") {
		t.Fatalf("garbage public key: %d %q", code, errOut)
	}
	missing := filepath.Join(f.dir, "missing.pem")
	if code, _, errOut := call("verify", "--pub", missing, f.binary); code != 1 || !strings.Contains(errOut, "reading the public key file") {
		t.Fatalf("missing public key: %d %q", code, errOut)
	}
	notPEM := filepath.Join(f.dir, "plain.txt")
	if err := os.WriteFile(notPEM, []byte("plain text"), 0o600); err != nil {
		t.Fatal(err)
	}
	if code, _, errOut := call("verify", "--pub", notPEM, f.binary); code != 1 || !strings.Contains(errOut, "not PEM") {
		t.Fatalf("a public key that is not PEM: %d %q", code, errOut)
	}
}

func TestSigningAMissingFileFails(t *testing.T) {
	f := newFixture(t)
	code, out, errOut := call("sign", "--key", f.private, filepath.Join(f.dir, "absent"))
	if code != 1 || out != "" || !strings.Contains(errOut, "error:") {
		t.Fatalf("a missing file must fail without output: %d %q %q", code, out, errOut)
	}
}

func TestSigningStopsAtTheFirstFileThatFails(t *testing.T) {
	f := newFixture(t)
	absent := filepath.Join(f.dir, "absent")
	later := filepath.Join(f.dir, "later")
	if err := os.WriteFile(later, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	if code, _, _ := call("sign", "--key", f.private, absent, later); code != 1 {
		t.Fatalf("expected status 1, got %d", code)
	}
	if _, err := os.Stat(later + ".sig"); err == nil {
		t.Fatal("the file after the failure must not be signed")
	}
}

func TestSidecarThatCannotBeWrittenFails(t *testing.T) {
	f := newFixture(t)
	if err := os.Mkdir(f.binary+".sha256", 0o755); err != nil {
		t.Fatal(err)
	}
	if code, _, _ := call("sign", "--key", f.private, f.binary); code != 1 {
		t.Fatalf("a .sha256 that is a directory must fail, got %d", code)
	}
	if err := os.Remove(f.binary + ".sha256"); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(f.binary+".sig", 0o755); err != nil {
		t.Fatal(err)
	}
	if code, _, _ := call("sign", "--key", f.private, f.binary); code != 1 {
		t.Fatalf("a .sig that is a directory must fail, got %d", code)
	}
}

func TestDamagedSidecarFilesAreRefusedWithTheirReason(t *testing.T) {
	f := newFixture(t)
	call("sign", "--key", f.private, f.binary)

	if err := os.WriteFile(f.binary+".sha256", nil, 0o644); err != nil {
		t.Fatal(err)
	}
	if code, _, errOut := call("verify", "--pub", f.public, f.binary); code != 1 || !strings.Contains(errOut, "does not match its .sha256") {
		t.Fatalf("an empty .sha256: %d %q", code, errOut)
	}

	call("sign", "--key", f.private, f.binary)
	short := base64.StdEncoding.EncodeToString([]byte("too short")) + "\n"
	if err := os.WriteFile(f.binary+".sig", []byte(short), 0o644); err != nil {
		t.Fatal(err)
	}
	if code, _, errOut := call("verify", "--pub", f.public, f.binary); code != 1 || !strings.Contains(errOut, "not a base64 Ed25519 signature") {
		t.Fatalf("a signature of the wrong length: %d %q", code, errOut)
	}

	if err := os.Remove(f.binary + ".sig"); err != nil {
		t.Fatal(err)
	}
	if code, _, errOut := call("verify", "--pub", f.public, f.binary); code != 1 || !strings.Contains(errOut, "missing hydra-cli.sig") {
		t.Fatalf("a missing .sig: %d %q", code, errOut)
	}
}

func TestVerifyToleratesSurroundingWhitespaceInTheSignature(t *testing.T) {
	f := newFixture(t)
	call("sign", "--key", f.private, f.binary)
	sig, err := os.ReadFile(f.binary + ".sig")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(f.binary+".sig", []byte("\n  "+strings.TrimSpace(string(sig))+"  \r\n\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if code, _, errOut := call("verify", "--pub", f.public, f.binary); code != 0 {
		t.Fatalf("whitespace around the signature must be accepted: %d %q", code, errOut)
	}
}

func TestAnUnknownFlagIsAUsageError(t *testing.T) {
	f := newFixture(t)
	for _, args := range [][]string{
		{"sign", "--nonsense", f.binary},
		{"verify", "--pub"},
	} {
		code, out, _ := call(args...)
		if code != 2 || out != "" {
			t.Errorf("%v: expected a usage error (2) without output, got %d %q", args, code, out)
		}
	}
}

func TestVerifyWithNothingToCheckIsAUsageError(t *testing.T) {
	f := newFixture(t)
	if code, _, errOut := call("verify", f.binary); code != 2 || !strings.Contains(errOut, "verify needs --pub") {
		t.Fatalf("a missing --pub: %d %q", code, errOut)
	}
}
