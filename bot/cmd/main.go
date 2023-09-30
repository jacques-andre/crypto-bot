package main

import (
	"cryptobot/internal"
	"net/http"
)

func main() {
	client := http.DefaultClient
	service := internal.NewService(client)
	service.GetCandleData()
}
