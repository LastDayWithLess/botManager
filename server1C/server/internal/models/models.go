package models

import "fmt"

type Products struct {
	Id            int
	TypeProductID int
	PhotoID       int
	Name          string
	PriceDiller   float64
	PriceRetail   float64
	Quantity      int
}

type TypeProducts struct {
	Id   int    `json:"id"`
	Type string `json:"type"`
}

type Photos struct {
	Id    int
	Photo string
}

type ProductsDTO struct {
	TypeProduct string  `json:"type_product"`
	Photo       string  `json:"photo"`
	Name        string  `json:"name"`
	PriceDiller float64 `json:"price_diller"`
	PriceRetail float64 `json:"price_retail"`
	Quantity    int     `json:"quantity"`
}

func (p *ProductsDTO) Validate() error {
	if p.TypeProduct == "" {
		return fmt.Errorf("product type product is required")
	}
	if p.Name == "" {
		return fmt.Errorf("product name is required")
	}
	if p.PriceDiller <= 0 {
		return fmt.Errorf("price diller must be positive")
	}
	if p.PriceRetail <= 0 {
		return fmt.Errorf("price retail must be positive")
	}
	if p.Quantity < 0 {
		return fmt.Errorf("quantity cannot be negative")
	}
	if p.Photo == "" {
		return fmt.Errorf("photo is required")
	}
	return nil
}

type ProductTypeDTO struct {
	Type string
}
