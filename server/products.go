package main

import (
	"encoding/json"
	"errors"
	"io"
	"log"
	"math"
	"net/http"
	"net/url"
	"strconv"
)

type product struct {
	ID              string  `json:"id"`
	Title           string  `json:"title"`
	Category        string  `json:"category"`
	Description     string  `json:"description"`
	Specs           string  `json:"specs"`
	Price           float64 `json:"price"`
	DiscountPercent float64 `json:"discountPercent"`
	IsAvailable     bool    `json:"isAvailable"`
}

var categories = map[string]string{
	"strings": "Струнные",
	"keys":    "Клавишные",
	"drums":   "Ударные",
	"winds":   "Духовые",
}

func readProducts(source io.Reader) ([]product, error) {
	var products []product
	err := json.NewDecoder(source).Decode(&products)
	return products, err
}

func (item product) finalPrice() float64 {
	discount := math.Round(item.Price*item.DiscountPercent) / 100
	return item.Price - discount
}

func priceLimit(raw string, fallback float64) (float64, error) {
	if raw == "" {
		return fallback, nil
	}
	value, err := strconv.ParseFloat(raw, 64)
	if err != nil || value < 0 || math.IsNaN(value) || math.IsInf(value, 0) {
		return 0, errors.New("цена должна быть неотрицательным числом")
	}
	return value, nil
}

func filterProducts(products []product, query url.Values) ([]product, error) {
	minimum, err := priceLimit(query.Get("price-from"), 0)
	if err != nil {
		return nil, err
	}
	maximum, err := priceLimit(query.Get("price-to"), math.Inf(1))
	if err != nil {
		return nil, err
	}

	selected := make(map[string]bool)
	for _, code := range query["category"] {
		if category, ok := categories[code]; ok {
			selected[category] = true
		}
	}

	matches := make([]product, 0, len(products))
	for _, item := range products {
		price := item.finalPrice()
		if (len(selected) == 0 || selected[item.Category]) && price >= minimum && price <= maximum {
			matches = append(matches, item)
		}
	}
	return matches, nil
}

func productHandler(products []product) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		matches, err := filterProducts(products, r.URL.Query())
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}

		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		if err := json.NewEncoder(w).Encode(matches); err != nil {
			log.Printf("ответ каталога: %v", err)
		}
	}
}
