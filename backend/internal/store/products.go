package store

import (
	"fmt"
	"strconv"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// Product is one row of the products table. Price is in kuruş: 19999 means 199.99 TL.
// PriceText is not stored; it is filled in when the product is read.
type Product struct {
	ID    int    `json:"id" gorm:"primaryKey;autoIncrement:false"`
	Name  string `json:"name" gorm:"not null"`
	Price int    `json:"price" gorm:"not null;check:price >= 0"`

	PriceText string `json:"price_text" gorm:"-"`
}

// formatTL writes a kuruş amount the Turkish way: 199990 becomes "1.999,90 TL". The amount must not be negative.
func formatTL(kurus int) string {
	lira := strconv.Itoa(kurus / 100)
	for i := len(lira) - 3; i > 0; i -= 3 {
		lira = lira[:i] + "." + lira[i:]
	}
	return fmt.Sprintf("%s,%02d TL", lira, kurus%100)
}

var db *gorm.DB

// Open connects to PostgreSQL, creates the tables and adds the sample products.
// Products that already exist are left as they are.
func Open(dsn string) error {
	conn, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		return err
	}
	if err := conn.AutoMigrate(&Product{}, &Cart{}, &cartItemRow{}, &Order{}, &orderItemRow{}); err != nil {
		return err
	}
	samples := []Product{
		{ID: 1, Name: "Tişört", Price: 19999},
		{ID: 2, Name: "Kupa", Price: 8990},
		{ID: 3, Name: "Defter", Price: 4500},
	}
	if err := conn.Clauses(clause.OnConflict{DoNothing: true}).Create(&samples).Error; err != nil {
		return err
	}
	db = conn
	return nil
}

// Products returns all products ordered by id.
func Products() ([]Product, error) {
	var products []Product
	err := db.Order("id").Find(&products).Error
	for i := range products {
		products[i].PriceText = formatTL(products[i].Price)
	}
	return products, err
}

// ProductByID returns the product with the given id, or false if there is none.
func ProductByID(id int) (Product, bool, error) {
	var product Product
	result := db.Where("id = ?", id).Limit(1).Find(&product)
	product.PriceText = formatTL(product.Price)
	return product, result.RowsAffected == 1, result.Error
}
