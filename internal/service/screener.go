package service

import (
	"fmt"
	"sort"
	"sync"

	"bismillah-crypto-screener/internal/client"
	"bismillah-crypto-screener/internal/model"
)

type Screener struct {
	exchange client.Exchange

	idrRate float64
}

func NewScreener(exchange client.Exchange) *Screener {
	return &Screener{exchange: exchange}
}

func (s *Screener) Run(cfg Config) ([]model.Result, error) {
	symbols, err := s.exchange.GetSymbols(cfg.Pair)
	if err != nil {
		return nil, err
	}

	s.idrRate, err = s.exchange.GetLastPrice(fmt.Sprintf("%sIDR", cfg.Pair))
	if err != nil {
		return nil, fmt.Errorf("Run.GetLastPrice: %s, err: %w", cfg.Pair, err)
	}

	fmt.Printf("Found %d %s pairs, IDR Rate %-15s\n", len(symbols), cfg.Pair, formatThousandSeparator(s.idrRate))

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
	valueIDR := toFloat(last[7]) * s.idrRate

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
