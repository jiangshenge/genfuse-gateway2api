package main

import (
	"bufio"
	"bytes"
	"encoding/hex"
	"errors"
	"strings"
	"testing"
)

func TestSetup(t *testing.T) {
	hidden := func(in *bufio.Reader) (string, error) { return in.ReadString('\n') }
	for _, tc := range []struct{ name, input, base, key string }{
		{"deepseek", "1\nmock-secret\n", "https://api.deepseek.com", "mock-secret"},
		{"custom with spaces", "2\n https://example.test/v1 \n mock-secret \n", "https://example.test/v1", "mock-secret"},
		{"health check", "\n", "", ""},
		{"invalid input retry", "5\n3\n", "", ""},
		{"invalid upstream retry", "2\nhttp://example.test\nmock-secret\n3\n", "", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var out bytes.Buffer
			base, key, err := promptPrimary(bufio.NewReader(strings.NewReader(tc.input)), &out, hidden)
			if err != nil || base != tc.base || key != tc.key {
				t.Fatalf("wrong result: base=%q, error=%v", base, err)
			}
			if strings.Contains(out.String(), "mock-secret") {
				t.Fatal("secret was printed")
			}
		})
	}
	_, _, err := promptPrimary(bufio.NewReader(strings.NewReader("1\n")), new(bytes.Buffer), func(*bufio.Reader) (string, error) { return "", errors.New("cancelled") })
	if err == nil {
		t.Fatal("expected cancelled secret prompt to fail")
	}
}

func TestGatewayKey(t *testing.T) {
	a, err := newGatewayKey()
	if err != nil {
		t.Fatal(err)
	}
	b, err := newGatewayKey()
	if err != nil {
		t.Fatal(err)
	}
	parsed, err := hex.DecodeString(a)
	if err != nil || len(parsed) != 32 || a == b {
		t.Fatal("gateway key is not unique 256-bit hex")
	}
}
