package helper

import "strconv"

type ListArgs struct {
	Limit  int
	Offset int
	SortBy string
}

func ParseInt(s string, defaultValue int) int {
	i, err := strconv.Atoi(s)
	if err != nil {
		return defaultValue
	}
	return i
}
