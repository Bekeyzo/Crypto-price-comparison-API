package services

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	"price-compare/models"
)

type binanceResponse struct {
	Symbol string `json:"symbol"`
	Price  string `json:"price"`
}

func GetBinancePrice(symbol string) (*models.Price, error) {
	pair := strings.ToUpper(symbol) + "USDT"

	url := fmt.Sprintf("https://data-api.binance.vision/api/v3/ticker/price?symbol=%s", pair)

	resp, err := http.Get(url)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("binance returned status %d", resp.StatusCode)
	}

	var data binanceResponse
	if err := json.NewDecoder(resp.Body).Decode(&data); err != nil {
		return nil, err
	}

	var priceFloat float64
	fmt.Sscanf(data.Price, "%f", &priceFloat)

	return &models.Price{
		Exchange: "Binance",
		Symbol:   strings.ToUpper(symbol),
		Price:    priceFloat,
	}, nil
}
