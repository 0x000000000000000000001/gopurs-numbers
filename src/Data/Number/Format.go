package format

import (
	"math"
	"strconv"
	"strings"
)

func trimExp(s string) string {
	s = strings.Replace(s, "e+0", "e+", 1)
	s = strings.Replace(s, "e-0", "e-", 1)
	return s
}

func formatNonFinite(n float64) (string, bool) {
	if math.IsNaN(n) {
		return "NaN", true
	}
	if math.IsInf(n, 1) {
		return "Infinity", true
	}
	if math.IsInf(n, -1) {
		return "-Infinity", true
	}
	return "", false
}

func normalizeZero(n float64) float64 {
	if n == 0 {
		return 0
	}
	return n
}

func ToExponentialNative(fractionDigits int64, n float64) string {
	if s, ok := formatNonFinite(n); ok {
		return s
	}
	return trimExp(strconv.FormatFloat(normalizeZero(n), 'e', int(fractionDigits), 64))
}

func ToFixedNative(fractionDigits int64, n float64) string {
	if s, ok := formatNonFinite(n); ok {
		return s
	}
	return strconv.FormatFloat(normalizeZero(n), 'f', int(fractionDigits), 64)
}

func ToPrecisionNative(precision int64, n float64) string {
	if s, ok := formatNonFinite(n); ok {
		return s
	}
	return trimExp(strconv.FormatFloat(normalizeZero(n), 'g', int(precision), 64))
}

func ToString(n float64) string {
	if s, ok := formatNonFinite(n); ok {
		return s
	}
	return trimExp(strconv.FormatFloat(normalizeZero(n), 'g', -1, 64))
}
