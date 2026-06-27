package services

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	"price-compare/models"
)

type coinbaseResponse struct {
	Data struct {
		Amount   string `json:"amount"`
		Currency string `json:"currency"`
	} `json:"data"`
}

func GetCoinbasePrice(symbol string) (*models.Price, error) {
	pair := strings.ToUpper(symbol) + "-USD"

	url := fmt.Sprintf("https://api.coinbase.com/v2/prices/%s/spot", pair)

	resp, err := http.Get(url)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("coinbase returned status %d", resp.StatusCode)
	}

	var data coinbaseResponse
	if err := json.NewDecoder(resp.Body).Decode(&data); err != nil {
		return nil, err
	}

	var priceFloat float64
	fmt.Sscanf(data.Data.Amount, "%f", &priceFloat)

	return &models.Price{
		Exchange: "Coinbase",
		Symbol:   strings.ToUpper(symbol),
		Price:    priceFloat,
	}, nil
}
