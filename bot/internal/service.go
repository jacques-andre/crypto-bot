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

func (s *Service) PingStream() {
	message := map[string]interface{}{
		"id":   948204928303278231,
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
	}
	tokenObj := value.GetObject("data")
	tokenValue := tokenObj.Get("token").GetStringBytes()
	return string(tokenValue), nil
}

func (s *Service) HandleWebSocketMessages(ch chan<- models.Candle) {
	for {
		_, message, err := s.WebsocketConn.ReadMessage()
		if err != nil {
			log.Fatal(err)
			return
		}
		fmt.Printf("msg: %s \n", message)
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
