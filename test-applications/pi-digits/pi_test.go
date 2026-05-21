package main

import (
	"math/big"
	"os"
	"os/exec"
	"strings"
	"testing"
)

func TestMain(m *testing.M) {
	if os.Getenv("PI_DIGITS_RUN_MAIN") == "1" {
		main()
		return
	}

	os.Exit(m.Run())
}

func TestCalculatePi(t *testing.T) {
	tests := []struct {
		name               string
		digitsAfterDecimal int
		want               string
	}{
		{
			name:               "integer part",
			digitsAfterDecimal: 0,
			want:               "3",
		},
		{
			name:               "one digit",
			digitsAfterDecimal: 1,
			want:               "3.1",
		},
		{
			name:               "ten digits",
			digitsAfterDecimal: 10,
			want:               "3.1415926535",
		},
		{
			name:               "fifty digits",
			digitsAfterDecimal: 50,
			want:               "3.14159265358979323846264338327950288419716939937510",
		},
		{
			name:               "one hundred digits",
			digitsAfterDecimal: 100,
			want:               "3.1415926535897932384626433832795028841971693993751058209749445923078164062862089986280348253421170679",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got := CalculatePi(test.digitsAfterDecimal)
			if got != test.want {
				t.Fatalf("CalculatePi(%d) = %q, want %q", test.digitsAfterDecimal, got, test.want)
			}
		})
	}
}

func TestCommandPrintsRequestedDigits(t *testing.T) {
	command := exec.Command(os.Args[0], "5")
	command.Env = append(os.Environ(), "PI_DIGITS_RUN_MAIN=1")

	output, err := command.CombinedOutput()
	if err != nil {
		t.Fatalf("command failed: %v\n%s", err, output)
	}

	got := strings.TrimSpace(string(output))
	want := "3.14159"

	if got != want {
		t.Fatalf("command output = %q, want %q", got, want)
	}
}

func TestCommandRejectsInvalidDigits(t *testing.T) {
	command := exec.Command(os.Args[0], "-1")
	command.Env = append(os.Environ(), "PI_DIGITS_RUN_MAIN=1")

	output, err := command.CombinedOutput()
	if err == nil {
		t.Fatalf("command unexpectedly succeeded:\n%s", output)
	}

	if !strings.Contains(string(output), `invalid digit count "-1"`) {
		t.Fatalf("command output %q did not explain the invalid digit count", output)
	}
}

func TestFormatScaledDecimalPadsLeadingFractionalZeroes(t *testing.T) {
	got := formatScaledDecimal(bigIntFromString(t, "12"), 4)
	want := "0.0012"

	if got != want {
		t.Fatalf("formatScaledDecimal returned %q, want %q", got, want)
	}
}

func TestTermsForDigits(t *testing.T) {
	tests := []struct {
		digits      int
		wantAtLeast int
	}{
		{digits: 0, wantAtLeast: 1},
		{digits: 14, wantAtLeast: 2},
		{digits: 100, wantAtLeast: 8},
	}

	for _, test := range tests {
		got := termsForDigits(test.digits)
		if got < test.wantAtLeast {
			t.Fatalf("termsForDigits(%d) = %d, want at least %d", test.digits, got, test.wantAtLeast)
		}
	}
}

func bigIntFromString(t *testing.T, value string) *big.Int {
	t.Helper()

	result, ok := new(big.Int).SetString(value, 10)
	if !ok {
		t.Fatalf("failed to parse test integer %q", value)
	}

	return result
}
