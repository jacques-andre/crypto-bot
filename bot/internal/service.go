package internal

import (
	"bytes"
	"compress/gzip"
	"cryptobot/models"
	"cryptobot/utils"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"time"

	"github.com/gorilla/websocket"
	"github.com/valyala/fastjson"
)

type Service struct {
	HttpClient    *http.Client
	WebsocketConn *websocket.Conn
}

type RequestOptions struct {
	Headers map[string]string
	Params  map[string]string
}

func NewService(client *http.Client) *Service {
	return &Service{
		HttpClient: client,
	}
}

func ParseRequest(apiUrl string, requestOptions *RequestOptions) *http.Request {
	req, err := http.NewRequest("GET", apiUrl, nil)
	if err != nil {
		fmt.Printf("unable to make request \n, %s", err)
	}
	// create request
	q := req.URL.Query()

	// add url params
	for key, value := range requestOptions.Params {
		if q.Has(key) {
			q.Del(key)
		}
		q.Add(key, value)
	}
	// add headers
	for key, value := range requestOptions.Headers {
		if len(req.Header.Get(key)) >= 1 {
			req.Header.Del(key)
		}
		req.Header.Add(key, value)
	}
	req.URL.RawQuery = q.Encode()
	return req
}

func (s *Service) DoRequestBuf(req *http.Request) ([]byte, error) {
	startTime := time.Now()
	fmt.Printf("making request.... %s \t", req.URL)

	resp, err := s.HttpClient.Do(req)
	if err != nil {
		fmt.Printf("unable to make request \n %s", err)
		return nil, err
	}
	defer resp.Body.Close()

	elapsedTime := time.Since(startTime)
	fmt.Printf("request took %s \n", elapsedTime)

	if resp.StatusCode != http.StatusOK {
		return nil, errors.New(resp.Status)
	}

	var bodyReader io.Reader = resp.Body

	// Check if the response is encoded with gzip or compress
	if resp.Header.Get("Content-Encoding") == "gzip" || resp.Header.Get("Content-Encoding") == "compress" {
		// Create a gzip reader to decompress the response body
		gzipReader, err := gzip.NewReader(resp.Body)
		if err != nil {
			fmt.Printf("unable to create gzip reader \n %s", err)
			return nil, err
		}
		defer gzipReader.Close()
		bodyReader = gzipReader
	}

	// Create a buffer to read the response body
	buffer := bytes.NewBuffer(make([]byte, 0, 8192))
	_, err = io.Copy(buffer, bodyReader)
	if err != nil {
		fmt.Printf("unable to read body \n %s", err)
		return nil, err
	}
	return buffer.Bytes(), nil
}

func (s *Service) CreateWebSocketConnection(endpoint string) (*websocket.Conn, error) {
	u, err := url.Parse(endpoint)
	if err != nil {
		return nil, err
	}

	conn, _, err := websocket.DefaultDialer.Dial(u.String(), nil)
	if err != nil {
		return nil, err
	}
	return conn, nil
}

func (s *Service) SubscribeToKucoinStream(topic string) {
	subscriptionMessage := map[string]interface{}{
		"id":      948204928303278231,
		"type":    "subscribe",
		"topic":   topic,
		"private": false,
	}

	if err := s.WebsocketConn.WriteJSON(subscriptionMessage); err != nil {
		log.Fatal(err)
	}
}

func (s *Service) HandleWebSocketMessages(ch chan<- models.Candle) {
	for {
		_, message, err := s.WebsocketConn.ReadMessage()
		if err != nil {
			log.Fatal(err)
			return
		}
		fmt.Printf("message: %s \n", message)
		jsonValue, err := fastjson.ParseBytes(message)
		var dataValue *fastjson.Object
		var candles [][]*fastjson.Value

		dataValue = jsonValue.GetObject("data")

		if dataValue != nil && dataValue.Get("candles") != nil {
			candlesMsg, _ := dataValue.Get("candles").Array()
			candles = append(candles, candlesMsg)
			fmt.Printf("candles: %s \n", candles)
		}
		if err != nil {
			fmt.Printf("unable to convert to fastjson \n")
		}
		for _, k := range candles {
			fmt.Printf("k: %s \n", k)
			time := k[0]
			open := k[1]
			close := k[2]
			candle := models.Candle{
				StartTime:  utils.ByteArrayToInt(time.GetStringBytes()),
				OpenPrice:  utils.ByteArrayToFloat64(open.GetStringBytes()),
				ClosePrice: utils.ByteArrayToFloat64(close.GetStringBytes()),
			}
			ch <- candle
		}
	}
}

func (s *Service) GetCandleData() ([]*models.Candle, error) {
	var candles []*models.Candle
	kuCoinURL := "https://api.kucoin.com/api/v1/market/candles"

	requestOptions := &RequestOptions{
		Params: map[string]string{"symbol": "BTC-USDT", "type": "1min"},
	}
	req := ParseRequest(kuCoinURL, requestOptions)
	v, err := s.DoRequestBuf(req)
	if err != nil {
		fmt.Printf("unable to do request %s \n", err)
		return nil, err
	}

	jsonValue, err := fastjson.ParseBytes(v)
	if err != nil {
		fmt.Printf("unable to convert to fastjson \n")
		return nil, err
	}

	candleArray := jsonValue.GetArray("data")
	for _, k := range candleArray {
		time := k.GetStringBytes("0")
		open := k.GetStringBytes("1")
		close := k.GetStringBytes("2")
		candle := &models.Candle{
			StartTime:  utils.ByteArrayToInt(time),
			OpenPrice:  utils.ByteArrayToFloat64(open),
			ClosePrice: utils.ByteArrayToFloat64(close),
		}

		candles = append(candles, candle)
	}
	return candles, nil
}
