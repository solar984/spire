package spire

import (
	"strings"
	"testing"
)

func TestReadAdminPassword(t *testing.T) {
	const want = "  spaces & punctuation!  "
	for _, ending := range []string{"", "\n", "\r\n"} {
		got, err := readAdminPassword(strings.NewReader(want + ending))
		if err != nil || got != want {
			t.Fatal("password text changed or was rejected", err)
		}
	}
	for _, input := range []string{"", "\r\n", "one\ntwo", "one\n\n", "one\rtwo", "one\x00two"} {
		if _, err := readAdminPassword(strings.NewReader(input)); err == nil {
			t.Fatal("accepted invalid password input")
		}
	}
}

func TestInitPasswordArguments(t *testing.T) {
	cmd := NewInitCommand(nil).Command()
	if err := cmd.ValidateArgs([]string{"admin", "legacy-password"}); err != nil {
		t.Fatal("positional password rejected", err)
	}
	if err := cmd.ValidateArgs([]string{"admin"}); err == nil {
		t.Fatal("missing positional password accepted")
	}
	if err := cmd.ParseFlags([]string{"--password-stdin"}); err != nil {
		t.Fatal(err)
	}
	if err := cmd.ValidateArgs([]string{"admin"}); err != nil {
		t.Fatal("stdin form rejected", err)
	}
	if err := cmd.ValidateArgs([]string{"admin", "positional-password"}); err == nil {
		t.Fatal("accepted two password sources")
	}
}
