package model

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

type TickerPrice struct {
	Symbol string `json:"symbol"`
	Price  string `json:"price"`
}
