package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"sort"
	"strings"
	"sync"
	"time"
)

const (
	workerSize = 50
)

var httpClient = &http.Client{
	Timeout: 15 * time.Second,
	Transport: &http.Transport{
		MaxIdleConns:        100,
		MaxIdleConnsPerHost: 100,
		MaxConnsPerHost:     100,
		IdleConnTimeout:     90 * time.Second,
	},
}

type Job struct {
	Symbol string
}

type Result struct {
	Symbol      string
	Close       float64
	PrevClose   float64
	Volume      float64
	VolumeMA20  float64
	ValueIDR    float64
	PriceChange float64
}

type Kline []interface{}

type Ticker24 struct {
	Symbol string `json:"symbol"`
}

func screening(pair string, idrRate float64) {
	symbols, err := getSymbols(pair)
	if err != nil {
		panic(err)
	}

	fmt.Printf("Found %d %s pairs\n", len(symbols), pair)

	jobs := make(chan Job, len(symbols))
	results := make(chan Result, len(symbols))

	var wg sync.WaitGroup

	for i := 0; i < workerSize; i++ {
		wg.Add(1)
		go worker(jobs, results, &wg, idrRate)
	}

	for _, symbol := range symbols {
		jobs <- Job{
			Symbol: symbol,
		}
	}

	close(jobs)

	go func() {
		wg.Wait()
		close(results)
	}()

	var matches []Result

	for r := range results {
		matches = append(matches, r)
	}

	sort.Slice(matches, func(i, j int) bool {
		return matches[i].PriceChange > matches[j].PriceChange
	})

	fmt.Println()
	fmt.Printf(
		"%-15s %-10s %-10s %-15s\n",
		"SYMBOL",
		"GAIN%",
		"VOLx",
		"VALUE(IDR)",
	)

	fmt.Println(strings.Repeat("-", 60))

	for _, r := range matches {

		fmt.Printf(
			"%-15s %-9.2f %-9.2f %-15.0f\n",
			r.Symbol,
			r.PriceChange,
			r.Volume/r.VolumeMA20,
			r.ValueIDR,
		)
	}

	fmt.Printf("\nMatched: %d symbols\n", len(matches))
}

func main() {
	screening("USDT", 17700)
	screening("USDC", 17700)
	screening("BTC", 1_165_000_000)
}

func worker(
	jobs <-chan Job,
	results chan<- Result,
	wg *sync.WaitGroup,
	idrRate float64,
) {
	defer wg.Done()

	for job := range jobs {

		r, ok := processSymbol(job.Symbol, idrRate)
		if !ok {
			continue
		}

		results <- r
	}
}

func processSymbol(symbol string, idrRate float64) (Result, bool) {

	url := fmt.Sprintf(
		"https://api.binance.com/api/v3/klines?symbol=%s&interval=1d&limit=22",
		symbol,
	)

	var klines []Kline

	err := getJSON(url, &klines)
	if err != nil {
		return Result{}, false
	}

	if len(klines) < 21 {
		return Result{}, false
	}

	var ma20 float64

	for i := 0; i < 20; i++ {
		ma20 += toFloat(klines[i][5])
	}

	ma20 /= 20

	last := klines[len(klines)-1]
	prev := klines[len(klines)-2]

	closePrice := toFloat(last[4])
	prevClose := toFloat(prev[4])

	volume := toFloat(last[5])

	priceRatio := closePrice / prevClose

	quoteVolume := toFloat(last[7])

	valueIDR := quoteVolume * idrRate

	if volume <= 2*ma20 {
		return Result{}, false
	}

	if priceRatio < 1.05 {
		return Result{}, false
	}

	if valueIDR < 100000000 {
		return Result{}, false
	}

	return Result{
		Symbol:      symbol,
		Close:       closePrice,
		PrevClose:   prevClose,
		Volume:      volume,
		VolumeMA20:  ma20,
		ValueIDR:    valueIDR,
		PriceChange: (priceRatio - 1.0) * 100.0,
	}, true
}

func getSymbols(pair string) ([]string, error) {

	var tickers []Ticker24

	err := getJSON(
		"https://api.binance.com/api/v3/ticker/24hr",
		&tickers,
	)

	if err != nil {
		return nil, err
	}

	var symbols []string

	for _, t := range tickers {

		if !strings.HasSuffix(t.Symbol, pair) {
			continue
		}

		symbols = append(symbols, t.Symbol)
	}

	return symbols, nil
}

func getJSON(url string, target interface{}) error {

	resp, err := httpClient.Get(url)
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

func toFloat(v interface{}) float64 {

	switch x := v.(type) {

	case string:
		var f float64
		fmt.Sscanf(x, "%f", &f)
		return f

	case float64:
		return x

	case int:
		return float64(x)

	default:
		return 0
	}
}
