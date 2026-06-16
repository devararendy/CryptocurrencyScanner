package screener

import (
	"sync"

	"bismillah-crypto-screener/internal/binance"
	"bismillah-crypto-screener/internal/filters"
	"bismillah-crypto-screener/internal/models"
)

func StartWorkers(
	workerCount int,
	client *binance.Client,
	filterList []filters.Filter,
	jobs <-chan string,
	results chan<- models.SymbolMetrics,
) *sync.WaitGroup {
	var wg sync.WaitGroup

	for i := 0; i < workerCount; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for symbol := range jobs {
				klines, err := client.GetDailyKlines(symbol, 100)
				if err != nil {
					continue
				}

				metrics, err := ComputeMetrics(symbol, klines)
				if err != nil {
					continue
				}

				if MatchAll(metrics, filterList) {
					results <- *metrics
				}
			}
		}()
	}

	return &wg
}
