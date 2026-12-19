package day8

import (
	"strconv"
	"strings"
	"testing"
)

func TestPasswordSamplePart1(t *testing.T) {
	smpl, psi, psl, exp := in(sample)
	t.Log(smpl, psi, psl, exp)
	rl := Password([]byte(smpl), 1, psi, psl)
	t.Log(string(rl), exp)
}

func TestPasswordPuzzlePart1(t *testing.T) {
	smpl, psi, psl, exp := in(puzzle)
	t.Log(smpl, psi, psl, exp)
	rl := Password([]byte(smpl), 1, psi, psl)
	t.Log(string(rl), exp)
}

func TestLongPasswordPuzzlePart2(t *testing.T) {
	smpl, psi, psl, exp := in(puzzle)
	t.Log(smpl, psi, psl, exp)
	rl := LongPassword([]byte(smpl), int64(psi), int64(psl))
	t.Log(string(rl), exp)
}

func in(input string) (smpl string, psi int, psl int, exp string) {
	lns := strings.Split(input, "\n")
	smpl = strings.Split(lns[0], ": ")[1]
	psi, _ = strconv.Atoi(strings.Split(lns[1], ": ")[1])
	psl, _ = strconv.Atoi(strings.Split(lns[2], ": ")[1])
	if len(lns) > 3 {
		exp = strings.Split(lns[3], ": ")[1]
	}
	return smpl, psi, psl, exp
}
