package store

import (
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// Product is one row of the products table. Price is in kuruş: 19999 means 199.99 TL.
type Product struct {
	ID    int    `json:"id" gorm:"primaryKey;autoIncrement:false"`
	Name  string `json:"name" gorm:"not null"`
	Price int    `json:"price" gorm:"not null"`
}

var db *gorm.DB

// Open connects to PostgreSQL, creates the tables and adds the sample products.
// Products that already exist are left as they are.
func Open(dsn string) error {
	conn, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		return err
	}
	if err := conn.AutoMigrate(&Product{}, &Cart{}, &cartItemRow{}); err != nil {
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
	return products, err
}

// ProductByID returns the product with the given id, or false if there is none.
func ProductByID(id int) (Product, bool, error) {
	var product Product
	result := db.Where("id = ?", id).Limit(1).Find(&product)
	return product, result.RowsAffected == 1, result.Error
}
