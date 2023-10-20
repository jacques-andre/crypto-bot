package internal

import (
	"bytes"
	"crypto-bot/bot/models"
	"crypto-bot/bot/pkg/config"
	"crypto-bot/bot/utils"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"

	"github.com/gorilla/websocket"
	"github.com/valyala/fastjson"
)

type Service struct {
	HttpClient    *http.Client
	WebsocketConn *websocket.Conn
	Config        *config.Config
}

type RequestOptions struct {
	Headers map[string]string
	Params  map[string]string
}

func NewService(client *http.Client, config *config.Config) *Service {
	return &Service{
		HttpClient: client,
		Config:     config,
	}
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
		"id":      s.Config.ID,
		"topic":   topic,
		"type":    "subscribe",
		"private": false,
	}
	s.WriteSocketMessage(subscriptionMessage)
}

func (s *Service) PingStream() {
	message := map[string]interface{}{
		"id":   s.Config.ID,
		"type": "ping",
	}
	s.WriteSocketMessage(message)
}

func (s *Service) GetToken() (string, error) {
	value, err := s.PostData("https://api.kucoin.com/api/v1/bullet-public", nil, nil)
	if err != nil {
		fmt.Printf("unable to make token request %s \n", err)
		return "", err
	}
	tokenObj := value.GetObject("data")
	tokenValue := tokenObj.Get("token").GetStringBytes()
	return string(tokenValue), nil
}

func (s *Service) WriteSocketMessage(msg map[string]interface{}) error {
	if err := s.WebsocketConn.WriteJSON(msg); err != nil {
		fmt.Printf("error sending json to websocket %s \n", err)
		return err
	}
	return nil
}

func (s *Service) HandleWebSocketConnection(ch chan<- models.Candle, timeRange string) error {
	// get token
	token, err := s.GetToken()
	if err != nil {
		fmt.Printf("unable to get token %s \n", err)
	}

	// get connection
	conn, err := s.CreateWebSocketConnection(fmt.Sprintf("wss://ws-api-spot.kucoin.com?token=%s", token))
	if err != nil {
		fmt.Printf("unable to create socket connection")
	}
	s.WebsocketConn = conn
	s.SubscribeToKucoinStream(fmt.Sprintf("/market/candles:BTC-USDT_%s", timeRange))

	for {
		_, message, err := s.WebsocketConn.ReadMessage()
		if err != nil {
			fmt.Printf("error: %v \n", err)
			if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseAbnormalClosure) {
				fmt.Printf("error (unexpected close error): %v \n", err)
			}
			return err
		}
		fmt.Printf("websocket raw msg: %s \n", message)

		// parse websocket to fastjson
		jsonValue, err := fastjson.ParseBytes(message)
		if err != nil {
			fmt.Printf("unable to parse to json %s \n", err)
			return err
		}
		var dataValue *fastjson.Object
		var candles [][]*fastjson.Value
		dataValue = jsonValue.GetObject("data")

		// check the parsed json for the candle array, append
		if dataValue != nil && dataValue.Get("candles") != nil {
			candlesMsg, _ := dataValue.Get("candles").Array()
			candles = append(candles, candlesMsg)
		}
		// go through candles, parse to struct
		for _, k := range candles {
			time := k[0]
			open := k[1]
			close := k[2]
			high := k[3]
			low := k[4]
			volume := k[5]
			candle := models.Candle{
				StartTime:  utils.ByteArrayToInt(time.GetStringBytes()),
				OpenPrice:  utils.ByteArrayToFloat64(open.GetStringBytes()),
				ClosePrice: utils.ByteArrayToFloat64(close.GetStringBytes()),
				HighPrice:  utils.ByteArrayToFloat64(high.GetStringBytes()),
				LowPrice:   utils.ByteArrayToFloat64(low.GetStringBytes()),
				Volume:     utils.ByteArrayToFloat64(volume.GetStringBytes()),
				Symbol:     string(dataValue.Get("symbol").GetStringBytes()),
				TimeRange:  timeRange,
			}
			// send to channel
			ch <- candle
		}
	}
}

func (s *Service) ReadSocketMessages(ch chan<- models.Candle) {
	defer func() {
		s.WebsocketConn.Close()
	}()
	for {
		_, message, err := s.WebsocketConn.ReadMessage()
		if err != nil {
			fmt.Printf("error: %v \n", err)
			if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseAbnormalClosure) {
				fmt.Printf("error (unexpected close error): %v \n", err)
			}
			break
		}
		fmt.Printf("websocket raw msg: %s \n", message)

		// parse websocket to fastjson
		jsonValue, err := fastjson.ParseBytes(message)
		if err != nil {
			fmt.Printf("unable to parse to json %s \n", err)
			break
		}
		var dataValue *fastjson.Object
		var candles [][]*fastjson.Value
		dataValue = jsonValue.GetObject("data")

		// check the parsed json for the candle array, append
		if dataValue != nil && dataValue.Get("candles") != nil {
			candlesMsg, _ := dataValue.Get("candles").Array()
			candles = append(candles, candlesMsg)
		}
		// go through candles, parse to struct
		for _, k := range candles {
			time := k[0]
			open := k[1]
			close := k[2]
			candle := models.Candle{
				StartTime:  utils.ByteArrayToInt(time.GetStringBytes()),
				OpenPrice:  utils.ByteArrayToFloat64(open.GetStringBytes()),
				ClosePrice: utils.ByteArrayToFloat64(close.GetStringBytes()),
				Symbol:     string(dataValue.Get("symbol").GetStringBytes()),
			}
			// send to channel
			ch <- candle
		}
	}
}

func (s *Service) PostData(postURL string, respoRequestOptions *RequestOptions, body *fastjson.Value) (*fastjson.Value, error) {
	var payloadBytes []byte

	req, reqError := http.NewRequest("POST", postURL, nil)
	if body != nil {
		payloadBytes = body.MarshalTo(nil)
		req, reqError = http.NewRequest("POST", postURL, bytes.NewBuffer(payloadBytes))
	}
	if reqError != nil {
		fmt.Println("Error creating request: \n", reqError)
		return nil, reqError
	}
	if respoRequestOptions != nil && respoRequestOptions.Headers != nil {
		// Set custom headers
		for key, value := range respoRequestOptions.Headers {
			req.Header.Set(key, value)
		}
	}
	// Add query parameters (optional)
	query := req.URL.Query()
	if respoRequestOptions != nil && respoRequestOptions.Params != nil {
		for key, value := range respoRequestOptions.Params {
			query.Add(key, value)
		}
	}
	req.URL.RawQuery = query.Encode()

	// Perform the HTTP POST request
	resp, err := s.HttpClient.Do(req)
	if err != nil {
		fmt.Println("Error making request:", err)
		return nil, err
	}
	defer resp.Body.Close()
	responseBody, err := io.ReadAll(resp.Body)
	if err != nil {
		fmt.Printf("unable to read body \n %s", err)
		return nil, err
	}
	if resp.StatusCode != 200 {
		return nil, errors.New(resp.Status)
	}
	// parse json
	v, err := fastjson.ParseBytes(responseBody)
	if err != nil {
		fmt.Printf("cannot parse %s\n", string(responseBody))
		return nil, err
	}
	return v, nil
}
