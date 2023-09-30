package internal

import (
	"bytes"
	"compress/gzip"
	"cryptobot/models"
	"cryptobot/utils"
	"errors"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/valyala/fastjson"
)

type Service struct {
	HttpClient *http.Client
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

func (s *Service) GetCandleData() ([]*models.Candle, error) {
	var candles []*models.Candle
	kuCoinURL := "https://api.kucoin.com/api/v1/market/candles"

	requestOptions := &RequestOptions{
		Params: map[string]string{"symbol": "BTC-USDT", "type": "5min"},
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
