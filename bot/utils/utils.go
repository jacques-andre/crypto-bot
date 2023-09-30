package utils

import "strconv"

func ByteArrayToInt(bytes []byte) int {
	result := 0
	for _, b := range bytes {
		result = result*10 + int(b-'0')
	}
	return result
}

func ByteArrayToFloat64(bytes []byte) float64 {
	str := string(bytes)
	floatValue, err := strconv.ParseFloat(str, 64)
	if err != nil {
		return 0.0
	}
	return floatValue
}
