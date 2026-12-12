package day5

import (
	"strconv"
)

func Downcast(input int, base int) int {
	is := strconv.FormatInt(int64(input), base)
	ds, _ := strconv.ParseInt(is, 10, 64)
	return int(ds)
}
