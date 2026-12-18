package main

import (
	"bufio"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"strings"
)

func newGatewayKey() (string, error) {
	var b [32]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", errors.New("could not make a gateway key")
	}
	return hex.EncodeToString(b[:]), nil
}

func promptPrimary(input *bufio.Reader, out io.Writer, secret func(*bufio.Reader) (string, error)) (string, string, error) {
	for {
		fmt.Fprint(out, "Select 1, 2 or 3 [3]: ")
		choice, err := input.ReadString('\n')
		if err != nil {
			return "", "", errors.New("setup cancelled")
		}
		var base string
		switch strings.TrimSpace(choice) {
		case "1":
			base = "https://api.deepseek.com"
		case "2":
			fmt.Fprint(out, "Upstream API base URL: ")
			base, err = input.ReadString('\n')
			if err != nil {
				return "", "", errors.New("setup cancelled")
			}
			base = strings.TrimSpace(base)
			if base == "" {
				fmt.Fprintln(out, "A base URL is required for a custom API.")
				continue
			}
		case "3", "":
			return "", "", nil
		default:
			fmt.Fprintln(out, "Invalid choice. Enter 1, 2 or 3.")
			continue
		}
		fmt.Fprint(out, "Upstream API key (input hidden): ")
		key, err := secret(input)
		fmt.Fprintln(out)
		if err != nil {
			return "", "", err
		}
		key = strings.TrimSpace(key)
		if key == "" {
			fmt.Fprintln(out, "The API key cannot be empty.")
			continue
		}
		if _, err = readUpstream(base, key); err != nil {
			fmt.Fprintln(out, err)
			continue
		}
		return base, key, nil
	}
}
