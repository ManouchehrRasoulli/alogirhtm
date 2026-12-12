package day5

import (
	"fmt"
	"strconv"
	"strings"
)

type Instruction interface {
	Execute(input string) string
	String() string
}

// Append
// parse convert [A] to Append{value:A}
type Append struct {
	value string
}

var _ Instruction = &Append{}

func (a Append) Execute(input string) string {
	if input == "0" || len(input) == 0 {
		return a.value
	}

	nv := input + a.value
	if len(nv) > 4 {
		return input
	}

	return nv
}

func (a Append) String() string {
	return fmt.Sprintf("Append{value:%s}", a.value)
}

// Multiply
// parse convert [*A] to Multiply{value:A}
type Multiply struct {
	value string
}

var _ Instruction = &Multiply{}

func (a Multiply) Execute(input string) string {
	if input == "0" || len(input) == 0 {
		return "0"
	}
	ip, _ := strconv.Atoi(input)
	vp, _ := strconv.Atoi(a.value)
	nv := strconv.Itoa(ip * vp)
	if len(nv) > 4 {
		return input
	}
	return nv
}

func (a Multiply) String() string {
	return fmt.Sprintf("Multiply{value:%s}", a.value)
}

// Divide
// parse convert [/A] to Divide{value:A}
type Divide struct {
	value string
}

var _ Instruction = &Divide{}

func (a Divide) Execute(input string) string {
	if input == "0" || len(input) == 0 {
		return "0"
	}
	ip, _ := strconv.Atoi(input)
	vp, _ := strconv.Atoi(a.value)
	return strconv.Itoa(ip / vp)
}

func (a Divide) String() string {
	return fmt.Sprintf("Divide{value:%s}", a.value)
}

// Replace
// parse convert [A->B] to Replace{source:A, target:B}
type Replace struct {
	source string
	target string
}

var _ Instruction = &Replace{}

func (a Replace) Execute(input string) string {
	nv := strings.Replace(input, a.source, a.target, -1)
	if nv == "" {
		nv = "0"
	}
	n, err := strconv.Atoi(nv)
	if err != nil {
		return input
	}
	nv = strconv.Itoa(n)
	if len(nv) > 4 {
		return input
	}
	return nv
}

func (a Replace) String() string {
	return fmt.Sprintf("Replace{source:%s, target:%s}", a.source, a.target)
}

// Oct
// parse convert [oct] to Oct{}
type Oct struct{}

var _ Instruction = &Oct{}

func (o Oct) Execute(input string) string {
	ip, _ := strconv.Atoi(input)
	is := strconv.FormatInt(int64(ip), 8)
	if len(is) > 4 {
		return input
	}
	ds, _ := strconv.ParseInt(is, 10, 64)
	return strconv.Itoa(int(ds))
}

func (o Oct) String() string {
	return "Oct{}"
}

// Backspace
// parse convert [bksp] to Backspace{}
type Backspace struct{}

var _ Instruction = &Backspace{}

func (b Backspace) Execute(input string) string {
	ib := []byte(input)
	ib = ib[:len(ib)-1]
	if len(ib) == 0 {
		return "0"
	}
	return string(ib)
}

func (b Backspace) String() string {
	return "Backspace{}"
}

// Parse
// the input will be in this format [9] [*9] [/9] [9->8] [oct] [bksp]
// output  [Append{value:9},Multiply{value:9},Divide{value:9},Replace{source:9,target:8},Oct{},Backspace{}]
func Parse(input string) []Instruction {
	var (
		instructions []Instruction
		raws         = strings.Split(input, " ")
	)

	for _, raw := range raws {
		raw = strings.TrimSuffix(strings.TrimPrefix(raw, "["), "]")
		// *A
		if strings.HasPrefix(raw, "*") {
			raw = strings.TrimPrefix(raw, "*")
			instructions = append(instructions, &Multiply{
				value: raw,
			})
			continue
		}
		// /A
		if strings.HasPrefix(raw, "/") {
			raw = strings.TrimPrefix(raw, "/")
			instructions = append(instructions, &Divide{
				value: raw,
			})
			continue
		}
		// A->B
		if strings.Contains(raw, "->") {
			rp := strings.Split(raw, "->")
			instructions = append(instructions, &Replace{
				source: rp[0],
				target: rp[1],
			})
			continue
		}
		// oct
		if raw == "oct" {
			instructions = append(instructions, &Oct{})
			continue
		}
		// bksp
		if raw == "bksp" {
			instructions = append(instructions, &Backspace{})
			continue
		}
		// A
		instructions = append(instructions, &Append{
			value: raw,
		})
	}

	return instructions
}
