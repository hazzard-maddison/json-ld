package jsonld

import (
	"encoding/json"
)

type Product struct {
	Context     string         `json:"@context"`
	Type        string         `json:"@type"`
	Name        string         `json:"name"`
	Image       []string       `json:"image"`
	Description string         `json:"description"`
	SKU         string         `json:"sku"`
	MPN         string         `json:"mpn,omitempty"`
	Brand       Brand          `json:"brand"`
	Offers      AggregateOffer `json:"offers"`
}

type Brand struct {
}

type AggregateOffer struct {
	Type          string `json:"@type"`
	LowPrice      int    `json:"lowPrice"`
	HighPrice     int    `json:"highPrice"`
	PriceCurrency string `json:"priceCurrency"`
	OfferCount    int    `json:"offerCount"`
}

type Breadcrumbs struct {
	Context  string            `json:"@context"`
	Type     string            `json:"@type"`
	ItemList []BreadcrumbsItem `json:"itemListElement"`
}

type BreadcrumbsItem struct {
	Type     string `json:"@type"`
	Position int    `json:"position"`
	Name     string `json:"name"`
	Item     string `json:"item"`
}

func (b *Breadcrumbs) New() *Breadcrumbs {
	b.Context = "https://schema.org"
	b.Type = "BreadcrumbList"
	return b
}

func (b *Breadcrumbs) AddItem(name, item string) {
	position := len(b.ItemList) + 1
	b.ItemList = append(b.ItemList, BreadcrumbsItem{
		Type:     "ListItem",
		Position: position,
		Name:     name,
		Item:     item,
	})
}

func (b *Breadcrumbs) ToJSON() (string, error) {
	data, err := json.MarshalIndent(b, "", "  ")
	if err != nil {
		return "", err
	}
	return string(data), nil
}
