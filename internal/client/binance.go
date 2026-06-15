package client

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	"bismillah-crypto-screener/internal/model"
)

const baseURL = "https://api.binance.com/api/v3"

type Binance struct {
	http *http.Client
}

func NewBinance() *Binance {
	return &Binance{
		http: &http.Client{
			Timeout: 15 * time.Second,
			Transport: &http.Transport{
				MaxIdleConns:        100,
				MaxIdleConnsPerHost: 100,
				MaxConnsPerHost:     100,
				IdleConnTimeout:     90 * time.Second,
			},
		},
	}
}

func (b *Binance) GetSymbols(pair string) ([]string, error) {
	var tickers []model.Ticker24
	if err := b.getJSON(baseURL+"/ticker/24hr", &tickers); err != nil {
		return nil, err
	}

	var symbols []string
	for _, t := range tickers {
		if strings.HasSuffix(t.Symbol, pair) {
			symbols = append(symbols, t.Symbol)
		}
	}
	return symbols, nil
}

func (b *Binance) GetKlines(symbol string, limit int) ([]model.Kline, error) {
	url := fmt.Sprintf(
		"%s/klines?symbol=%s&interval=1d&limit=%d",
		baseURL, symbol, limit,
	)

	var klines []model.Kline
	if err := b.getJSON(url, &klines); err != nil {
		return nil, err
	}
	return klines, nil
}

func (b *Binance) GetLastPrice(symbol string) (float64, error) {
	url := fmt.Sprintf("%s/ticker/price?symbol=%s", baseURL, symbol)

	var ticker model.TickerPrice
	if err := b.getJSON(url, &ticker); err != nil {
		return 0, err
	}

	price, err := strconv.ParseFloat(ticker.Price, 64)
	if err != nil {
		return 0, fmt.Errorf("parse price for %s: %w", symbol, err)
	}
	return price, nil
}

func (b *Binance) getJSON(url string, target interface{}) error {
	resp, err := b.http.Get(url)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
	}
	return json.Unmarshal(body, target)
}
