package binance

type Ticker24 struct {
	Symbol string `json:"symbol"`
}

type Kline []interface{}

type TickerPrice struct {
	Symbol string `json:"symbol"`
	Price  string `json:"price"`
}
