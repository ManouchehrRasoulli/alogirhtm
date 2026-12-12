package day5

import (
	"testing"
)

func TestAppend_Execute(t *testing.T) {
	tests := []struct {
		name  string
		input string
		value string
		want  string
	}{
		{
			name:  "append to number",
			input: "12",
			value: "3",
			want:  "123",
		},
		{
			name:  "append exceeding four digits is a no-op",
			input: "123",
			value: "45",
			want:  "123",
		},
		{
			name:  "append to zero",
			input: "0",
			value: "12",
			want:  "12",
		},
		{
			name:  "append to empty",
			input: "",
			value: "12",
			want:  "12",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := (Append{value: tt.value}).Execute(tt.input)
			if got != tt.want {
				t.Errorf("Execute(%q) = %q, want %q", tt.input, got, tt.want)
			}
		})
	}
}

func TestMultiply_Execute(t *testing.T) {
	tests := []struct {
		name  string
		input string
		value string
		want  string
	}{
		{name: "multiply numbers", input: "12", value: "3", want: "36"},
		{name: "multiply by zero", input: "12", value: "0", want: "0"},
		{name: "zero input", input: "0", value: "5", want: "0"},
		{name: "empty input", input: "", value: "5", want: "0"},
		{name: "negative number", input: "-4", value: "3", want: "-12"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := (Multiply{value: tt.value}).Execute(tt.input)
			if got != tt.want {
				t.Errorf("Execute(%q) = %q, want %q", tt.input, got, tt.want)
			}
		})
	}
}

func TestDivide_Execute(t *testing.T) {
	tests := []struct {
		name  string
		input string
		value string
		want  string
	}{
		{name: "divide numbers", input: "12", value: "3", want: "4"},
		{name: "integer division", input: "10", value: "3", want: "3"},
		{name: "divide by one", input: "12", value: "1", want: "12"},
		{name: "zero input", input: "0", value: "5", want: "0"},
		{name: "empty input", input: "", value: "5", want: "0"},
		{name: "negative number", input: "-12", value: "3", want: "-4"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := (Divide{value: tt.value}).Execute(tt.input)
			if got != tt.want {
				t.Errorf("Execute(%q) = %q, want %q", tt.input, got, tt.want)
			}
		})
	}
}

func TestReplace_Execute(t *testing.T) {
	tests := []struct {
		name   string
		input  string
		source string
		target string
		want   string
	}{
		{name: "replace substring", input: "1234", source: "3", target: "9", want: "1294"},
		{name: "replace multiple occurrences", input: "1212", source: "1", target: "9", want: "9292"},
		{name: "replace with empty", input: "1234", source: "3", target: "", want: "124"},
		{name: "no match", input: "1234", source: "6", target: "9", want: "1234"},
		{name: "empty input", input: "", source: "1", target: "9", want: "0"},
		{name: "normalize leading zeros", input: "101", source: "1", target: "0", want: "0"},
		{name: "exceeding four digits is a no-op", input: "9999", source: "9", target: "99", want: "9999"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := (Replace{source: tt.source, target: tt.target}).Execute(tt.input)
			if got != tt.want {
				t.Errorf("Execute(%q) = %q, want %q", tt.input, got, tt.want)
			}
		})
	}
}

func TestOct_Execute(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{name: "convert 8", input: "8", want: "10"},
		{name: "convert 64", input: "64", want: "100"},
		{name: "convert 10", input: "10", want: "12"},
		{name: "convert 100", input: "100", want: "144"},
		{name: "zero", input: "0", want: "0"},
		{name: "negative number", input: "-8", want: "-10"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := (Oct{}).Execute(tt.input)
			if got != tt.want {
				t.Errorf("Execute(%q) = %q, want %q", tt.input, got, tt.want)
			}
		})
	}
}

func TestBackspace_Execute(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{name: "remove last digit", input: "12345", want: "1234"},
		{name: "single digit", input: "5", want: "0"},
		{name: "zero", input: "0", want: "0"},
		{name: "multiple digits", input: "987654", want: "98765"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := (Backspace{}).Execute(tt.input)
			if got != tt.want {
				t.Errorf("Execute(%q) = %q, want %q", tt.input, got, tt.want)
			}
		})
	}
}

func TestParse(t *testing.T) {
	is := Parse(sample)
	for _, i := range is {
		t.Log(i)
	}
}
