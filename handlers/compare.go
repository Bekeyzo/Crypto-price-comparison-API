package handlers

import (
	"net/http"
	"time"

	"price-compare/models"
	"price-compare/services"

	"github.com/labstack/echo/v4"
)

func ComparePrice(c echo.Context) error {
	symbol := c.Param("symbol")

	resultsChan := make(chan *models.Price, 2)

	go func() {
		start := time.Now()
		price, err := services.GetBinancePrice(symbol)
		println("Binance took:", time.Since(start).String())
		if err == nil {
			resultsChan <- price
		} else {
			println("Binance error:", err.Error())
			resultsChan <- nil
		}
	}()

	go func() {
		start := time.Now()
		price, err := services.GetCoinbasePrice(symbol)
		println("Coinbase took:", time.Since(start).String())
		if err == nil {
			resultsChan <- price
		} else {
			println("Coinbase error:", err.Error())
			resultsChan <- nil
		}
	}()

	var results []models.Price
	for i := 0; i < 2; i++ {
		price := <-resultsChan
		if price != nil {
			results = append(results, *price)
		}
	}

	if len(results) == 0 {
		return c.JSON(http.StatusNotFound, map[string]string{"error": "Could not fetch price from any exchange"})
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"symbol": symbol,
		"prices": results,
	})
}
