package main

import (
	"regexp"

	"net/http"

	"github.com/gin-gonic/gin"
)

type Product struct {
	Sku             string  `json:"sku"`
	ProductName     string  `json:"productName"`
	QuantityInStock int     `json:"quantityInStock"`
	Price           float64 `json:"price"`
	Category        string  `json:"category"`
}

var allowedCategories = map[string]bool{
	"Electronics": true,
	"Books":       true,
	"Apparel":     true,
	"Home Goods":  true,
}

func ValidateProduct(p Product) []string {
	var errs []string

	// --- 1. sku ---
	if p.Sku == "" {
		errs = append(errs, "The sku is a mandatory field")
	} else {
		skuRegex := regexp.MustCompile(`^SKU-\d{8}$`)
		if !skuRegex.MatchString(p.Sku) {
			errs = append(errs, "The sku must be in the format SKU-XXXXXXXX")
		}
	}

	// --- 2. productName ---
	if p.ProductName == "" {
		errs = append(errs, "The productName is a mandatory field")
	}

	// --- 3. quantityInStock ---
	if p.QuantityInStock < 0 {
		errs = append(errs, "The quantityInStock cannot be negative")
	}

	// --- 4. price ---
	if p.Price <= 0 {
		errs = append(errs, "The price must be greater than zero")
	}

	// --- 5. category ---
	if p.Category == "" {
		errs = append(errs, "The category is a mandatory field")
	} else if !allowedCategories[p.Category] {
		errs = append(errs, "Invalid product category")
	}

	return errs
}

func main() {
	r := gin.Default()

	r.POST("/products", func(c *gin.Context) {
		var p Product

		if err := c.ShouldBindJSON(&p); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"errors": []string{"Invalid JSON payload"},
			})
			return
		}

		// Validate product
		errors := ValidateProduct(p)

		if len(errors) > 0 {
			c.JSON(http.StatusBadRequest, gin.H{
				"errors": errors,
			})
			return
		}

		// All good
		c.JSON(http.StatusOK, gin.H{
			"message": "Product accepted",
		})
	})

	r.Run(":8080")
}
