package utils

import (
	"crypto-bot/bot/models"
	"strconv"
)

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

func MapValuesToSlice(mapValue map[int]models.Candle) []*models.Candle {
	candles := make([]*models.Candle, 0)
	for _, c := range mapValue {
		candles = append(candles, &c)
	}
	return candles
}
