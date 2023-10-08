package internal

import (
	"bytes"
	"cryptobot/config"
	"cryptobot/models"
	"cryptobot/utils"
	"errors"
	"fmt"
	"io"
	"log"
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

	if err := s.WebsocketConn.WriteJSON(subscriptionMessage); err != nil {
		log.Fatal(err)
	}
}

func (s *Service) PingStream() {
	message := map[string]interface{}{
		"id":   s.Config.ID,
		"type": "ping",
	}
	if err := s.WebsocketConn.WriteJSON(message); err != nil {
		log.Fatal(err)
	}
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

func (s *Service) HandleWebSocketMessages(ch chan<- models.Candle) {
	for {
		// TODO Refactor, consider topic for managing other coins
		_, message, err := s.WebsocketConn.ReadMessage()
		if err != nil {
			if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseAbnormalClosure) {
				fmt.Printf("error reading websocket: %s \n", err)
			}
			break
		}
		fmt.Printf("websocket raw msg: %s \n", message)
		jsonValue, err := fastjson.ParseBytes(message)
		var dataValue *fastjson.Object
		var candles [][]*fastjson.Value

		dataValue = jsonValue.GetObject("data")

		if dataValue != nil && dataValue.Get("candles") != nil {
			candlesMsg, _ := dataValue.Get("candles").Array()
			candles = append(candles, candlesMsg)
		}
		if err != nil {
			fmt.Printf("unable to convert to fastjson \n")
		}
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
