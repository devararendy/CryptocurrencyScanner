package binance

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"
)

type Client struct {
	httpClient *http.Client
}

func NewClient() *Client {

	return &Client{
		httpClient: &http.Client{
			Timeout: 40 * time.Second,
			Transport: &http.Transport{
				MaxIdleConns:        100,
				MaxIdleConnsPerHost: 100,
				MaxConnsPerHost:     100,
				IdleConnTimeout:     90 * time.Second,
			},
		},
	}
}

func (c *Client) GetJSON(
	url string,
	target interface{},
) error {
	resp, err := c.httpClient.Get(url)
	if err != nil {
		return err
	}

	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf(
			"status=%d body=%s",
			resp.StatusCode,
			string(body),
		)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
	}

	return json.Unmarshal(body, target)
}

func (c *Client) GetSymbols(symbol string) ([]string, error) {
	var tickers []Ticker24

	err := c.GetJSON(
		"https://api.binance.com/api/v3/ticker/24hr",
		&tickers,
	)
	if err != nil {
		return nil, err
	}

	symbols := make([]string, 0)

	for _, t := range tickers {
		if !strings.HasSuffix(
			t.Symbol,
			symbol,
		) {
			continue
		}

		symbols = append(
			symbols,
			t.Symbol,
		)
	}

	return symbols, nil
}

func (c *Client) GetDailyKlines(
	symbol string,
	limit int,
) ([]Kline, error) {

	url := fmt.Sprintf(
		"https://api.binance.com/api/v3/klines?symbol=%s&interval=1d&limit=%d",
		symbol,
		limit,
	)

	var klines []Kline

	err := c.GetJSON(
		url,
		&klines,
	)

	return klines, err
}

func (b *Client) GetLastPrice(symbol string) (float64, error) {
	url := fmt.Sprintf("https://api.binance.com/api/v3/ticker/price?symbol=%s", symbol)

	var ticker TickerPrice
	if err := b.GetJSON(url, &ticker); err != nil {
		return 0, err
	}

	price, err := strconv.ParseFloat(ticker.Price, 64)
	if err != nil {
		return 0, fmt.Errorf("parse price for %s: %w", symbol, err)
	}
	return price, nil
}
