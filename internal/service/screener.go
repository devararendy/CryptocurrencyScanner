package service

import (
	"fmt"
	"sort"
	"strconv"
	"strings"
	"sync"

	"bismillah-crypto-screener/internal/client"
	"bismillah-crypto-screener/internal/model"
)

type Screener struct {
	exchange client.Exchange
}

type Reporter struct{}

func NewScreener(exchange client.Exchange) *Screener {
	return &Screener{exchange: exchange}
}

func NewReporter() *Reporter {
	return &Reporter{}
}

func (s *Screener) Run(cfg Config) ([]model.Result, error) {
	symbols, err := s.exchange.GetSymbols(cfg.Pair)
	if err != nil {
		return nil, err
	}

	fmt.Printf("Found %d %s pairs\n", len(symbols), cfg.Pair)

	jobs := make(chan model.Job, len(symbols))
	results := make(chan model.Result, len(symbols))

	var wg sync.WaitGroup
	for i := 0; i < cfg.WorkerSize; i++ {
		wg.Add(1)
		go s.worker(jobs, results, &wg, cfg)
	}

	for _, symbol := range symbols {
		jobs <- model.Job{Symbol: symbol}
	}
	close(jobs)

	go func() {
		wg.Wait()
		close(results)
	}()

	var matches []model.Result
	for r := range results {
		matches = append(matches, r)
	}

	sort.Slice(matches, func(i, j int) bool {
		return matches[i].PriceChange > matches[j].PriceChange
	})

	return matches, nil
}

func (r *Reporter) PrintResults(results []model.Result) {
	fmt.Println()
	fmt.Printf(
		"%-15s %-10s %-10s %-15s\n",
		"SYMBOL",
		"GAIN%",
		"VOLx",
		"VALUE(IDR)",
	)
	fmt.Println(strings.Repeat("-", 60))

	for _, result := range results {
		fmt.Printf(
			"%-15s %-9.2f %-9.2f %-15s\n",
			result.Symbol,
			result.PriceChange,
			result.Volume/result.VolumeMA20,
			formatThousandSeparator(result.ValueIDR),
		)
	}

	fmt.Printf("\nMatched: %d symbols\n", len(results))
}

func (s *Screener) worker(
	jobs <-chan model.Job,
	results chan<- model.Result,
	wg *sync.WaitGroup,
	cfg Config,
) {
	defer wg.Done()

	for job := range jobs {
		if r, ok := s.processSymbol(job.Symbol, cfg); ok {
			results <- r
		}
	}
}

func (s *Screener) processSymbol(symbol string, cfg Config) (model.Result, bool) {
	klines, err := s.exchange.GetKlines(symbol, cfg.KlineLimit)
	if err != nil || len(klines) < 21 {
		return model.Result{}, false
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
	valueIDR := toFloat(last[7]) * cfg.IDRRate

	if volume <= cfg.MinVolumeMultiplier*ma20 {
		return model.Result{}, false
	}
	if priceRatio < cfg.MinPriceChangeRatio {
		return model.Result{}, false
	}
	if valueIDR < cfg.MinValueIDR {
		return model.Result{}, false
	}

	return model.Result{
		Symbol:      symbol,
		Close:       closePrice,
		PrevClose:   prevClose,
		Volume:      volume,
		VolumeMA20:  ma20,
		ValueIDR:    valueIDR,
		PriceChange: (priceRatio - 1.0) * 100.0,
	}, true
}

func formatThousandSeparator(value float64) string {
	n := int64(value)
	s := strconv.FormatInt(n, 10)
	if len(s) <= 3 {
		return s
	}

	var b strings.Builder
	remainder := len(s) % 3
	if remainder == 0 {
		remainder = 3
	}
	b.WriteString(s[:remainder])
	for i := remainder; i < len(s); i += 3 {
		b.WriteByte('.')
		b.WriteString(s[i : i+3])
	}
	return b.String()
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
