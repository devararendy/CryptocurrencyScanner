package client

import "bismillah-crypto-screener/internal/model"

type Exchange interface {
	GetSymbols(pair string) ([]string, error)
	GetKlines(symbol string, limit int) ([]model.Kline, error)
	GetLastPrice(symbol string) (float64, error)
}
