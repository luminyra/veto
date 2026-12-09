package veto

import (
	"strconv"
	"strings"
)

func joinPath(prefix, child string) string {
	switch {
	case prefix == "":
		return child
	case child == "" || strings.HasPrefix(child, "["):
		return prefix + child
	default:
		return prefix + "." + child
	}
}

func indexPath(prefix string, index int) string {
	return prefix + "[" + strconv.Itoa(index) + "]"
}
