package main

import (
	"cryptobot/internal"
	"cryptobot/internal/technical"
	"cryptobot/models"
	"fmt"
	"net/http"
	"sync"
	"time"
)

func old() {
	client := http.DefaultClient
	service := internal.NewService(client)
	candles, _ := service.GetCandleData()

	for i, k := range candles {
		fmt.Printf("got this candle (%d) %+v \n", i, k)
	}

	period := 14
	rsiValues := technical.CalculateRSI(candles, period)

	fmt.Println("RSI Values:")
	for i, rsi := range rsiValues {
		fmt.Printf("Time: %s, RSI: %.2f\n", time.Unix(rsi.Time, 0).Format("2006-01-02 15:04:05"), rsi.RSI)
		if i == 5 {
			break
		}
	}
}

func main() {
	client := http.DefaultClient
	service := internal.NewService(client)

	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		// Create a WebSocket connection to KuCoin
		service.CreateWebSocketConnection("wss://ws-api-spot.kucoin.com/?token=2neAiuYvAU61ZDXANAGAsiL4-iAExhsBXZxftpOeh_55i3Ysy2q2LEsEWU64mdzUOPusi34M_wGoSf7iNyEWJ2xy0AbDvLOIwShLb7wtVPhKle_68V_7iNiYB9J6i9GjsxUuhPw3BlrzazF6ghq4LxId3JR7l4Glmckaztem-B8=.lX-Fnr9pcY43FTgcLa7ZbA==")
		service.SubscribeToKucoinStream("/market/candles:BTC-USDT_1hour")
		wg.Done()
	}()
	wg.Wait()
	candleChannel := make(chan models.Candle)
	go service.HandleWebSocketMessages(candleChannel)
	for v := range candleChannel {
		fmt.Printf("v:%+v \n", v)
	}
}
