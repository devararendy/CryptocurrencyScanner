package service

import (
	"fmt"
	"strconv"
	"strings"
)

func formatThousandSeparator(value float64) string {
	n := int64(value)
	s := strconv.FormatInt(n, 10)
	if len(s) <= 3 {
		return s
	}

	var b strings.Builder
	remainder := len(s) % 3
	if remainder == 0 {
		remainder = 3
	}
	b.WriteString(s[:remainder])
	for i := remainder; i < len(s); i += 3 {
		b.WriteByte('.')
		b.WriteString(s[i : i+3])
	}
	return b.String()
}

func toFloat(v interface{}) float64 {
	switch x := v.(type) {
	case string:
		var f float64
		fmt.Sscanf(x, "%f", &f)
		return f
	case float64:
		return x
	case int:
		return float64(x)
	default:
		return 0
	}
}
