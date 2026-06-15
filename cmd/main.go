package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"sort"
)

const (
	idrRate = 16500.0 // ubah sesuai kurs USD/IDR
)

type Kline []interface{}

type Result struct {
	Symbol       string
	Close        float64
	PrevClose    float64
	Volume       float64
	VolumeMA20   float64
	ValueIDR     float64
	PriceChange  float64
}

func getJSON(url string, target interface{}) error {
	resp, err := http.Get(url)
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

func main() {

	var tickers []map[string]interface{}
	err := getJSON(
		"https://api.binance.com/api/v3/ticker/24hr",
		&tickers,
	)
	if err != nil {
		panic(err)
	}

	var results []Result

	for _, t := range tickers {

		symbol := t["symbol"].(string)

		if len(symbol) < 4 || symbol[len(symbol)-4:] != "USDT" {
			continue
		}

		url := fmt.Sprintf(
			"https://api.binance.com/api/v3/klines?symbol=%s&interval=1d&limit=22",
			symbol,
		)

		var klines []Kline
		err := getJSON(url, &klines)
		if err != nil || len(klines) < 21 {
			continue
		}

		var ma20 float64

		for i := 0; i < 20; i++ {
			vol := toFloat(klines[i][5])
			ma20 += vol
		}

		ma20 /= 20

		last := klines[len(klines)-1]
		prev := klines[len(klines)-2]

		closePrice := toFloat(last[4])
		prevClose := toFloat(prev[4])

		volume := toFloat(last[5])

		priceChange := closePrice / prevClose

		quoteVolume := toFloat(last[7])

		valueIDR := quoteVolume * idrRate

		if volume > 2*ma20 &&
			priceChange >= 1.05 &&
			valueIDR >= 100000000 {

			results = append(results, Result{
				Symbol:      symbol,
				Close:       closePrice,
				PrevClose:   prevClose,
				Volume:      volume,
				VolumeMA20:  ma20,
				ValueIDR:    valueIDR,
				PriceChange: (priceChange - 1) * 100,
			})
		}
	}

	sort.Slice(results, func(i, j int) bool {
		return results[i].PriceChange > results[j].PriceChange
	})

	fmt.Printf("%-12s %-8s %-8s %-12s\n",
		"SYMBOL", "%GAIN", "VOLx", "VALUE(IDR)")

	for _, r := range results {

		fmt.Printf(
			"%-12s %7.2f%% %7.2fx %15.0f\n",
			r.Symbol,
			r.PriceChange,
			r.Volume/r.VolumeMA20,
			r.ValueIDR,
		)
	}
}

func toFloat(v interface{}) float64 {
	switch t := v.(type) {
	case string:
		var f float64
		fmt.Sscanf(t, "%f", &f)
		return f
	case float64:
		return t
	}
	return 0
}

