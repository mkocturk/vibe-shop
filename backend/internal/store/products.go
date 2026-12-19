package store

import (
	"fmt"
	"strconv"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// MaxPrice is the highest price a product can have: 1,000,000 TL, in kuruş.
const MaxPrice = 100_000_000

// MaxNameLength is the most characters a product name can have.
const MaxNameLength = 100

// Product is one row of the products table. Price is in kuruş: 19999 means 199.99 TL.
// PriceText is not stored; it is filled in when the product is read.
type Product struct {
	ID    int    `json:"id" gorm:"primaryKey"`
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

// numberProducts makes the database give new products their id. GORM does this only for a table it creates,
// not for a products table from before V6. The sequence only moves forward, so a deleted id is never used again.
const numberProducts = `
	CREATE SEQUENCE IF NOT EXISTS products_id_seq OWNED BY products.id;
	ALTER TABLE products ALTER COLUMN id SET DEFAULT nextval('products_id_seq');
	SELECT setval('products_id_seq', p.max_id)
	FROM (SELECT max(id) AS max_id FROM products) p, products_id_seq s
	WHERE p.max_id >= s.last_value`

// Open connects to PostgreSQL and creates the tables. If there are no products, it adds the samples.
func Open(dsn string) error {
	// GORM would log failed and slow statements with their values, password hashes included. Handlers log the errors.
	conn, err := gorm.Open(postgres.Open(dsn), &gorm.Config{Logger: logger.Discard})
	if err != nil {
		return err
	}
	if err := conn.AutoMigrate(&User{}, &Product{}, &Cart{}, &cartItemRow{}, &Order{}, &orderItemRow{}); err != nil {
		return err
	}
	if err := conn.Exec(numberProducts).Error; err != nil {
		return err
	}
	var count int64
	if err := conn.Model(&Product{}).Count(&count).Error; err != nil {
		return err
	}
	if count == 0 {
		samples := []Product{{Name: "Tişört", Price: 19999}, {Name: "Kupa", Price: 8990}, {Name: "Defter", Price: 4500}}
		if err := conn.Create(&samples).Error; err != nil {
			return err
		}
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

// CreateProduct adds a product and returns it with its new id.
func CreateProduct(name string, price int) (Product, error) {
	product := Product{Name: name, Price: price, PriceText: formatTL(price)}
	err := db.Create(&product).Error
	return product, err
}

// UpdateProduct replaces the name and price of a product and returns it, or ErrProductNotFound.
func UpdateProduct(id int, name string, price int) (Product, error) {
	result := db.Exec("UPDATE products SET name = ?, price = ? WHERE id = ?", name, price, id)
	if result.Error != nil {
		return Product{}, result.Error
	}
	if result.RowsAffected == 0 {
		return Product{}, ErrProductNotFound
	}
	return Product{ID: id, Name: name, Price: price, PriceText: formatTL(price)}, nil
}

// DeleteProduct deletes a product and takes it out of every cart, or returns ErrProductNotFound.
// Orders keep their own copy of the name and price.
func DeleteProduct(id int) error {
	return db.Transaction(func(tx *gorm.DB) error {
		// The lock comes first: until this ends, no cart can get a new row for the product.
		var locked int
		result := tx.Raw("SELECT id FROM products WHERE id = ? FOR UPDATE", id).Scan(&locked)
		if result.Error != nil {
			return result.Error
		}
		if result.RowsAffected == 0 {
			return ErrProductNotFound
		}
		if err := tx.Exec("DELETE FROM cart_items WHERE product_id = ?", id).Error; err != nil {
			return err
		}
		return tx.Exec("DELETE FROM products WHERE id = ?", id).Error
	})
}
