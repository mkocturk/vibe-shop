package store

import (
	"errors"
	"fmt"
	"strconv"
	"time"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// MaxPrice is the highest price a product can have: 1,000,000 TL, in kuruş.
const MaxPrice = 100_000_000

// MaxNameLength is the most characters a product name can have.
const MaxNameLength = 100

// MaxStock is the most a product can have in stock.
const MaxStock = 1_000_000

// maxConnections is the most connections the server opens to the database.
const maxConnections = 25

// Product is one row of the products table. Price is in kuruş: 19999 means 199.99 TL.
// PriceText, InStock and PhotoURL are not stored here; they are filled in when the product is read.
//
// Stock is never written to JSON: only an admin may see it, through StockForAdmin.
// The default of 100 is for the products that were there before V9; new ones always get their stock written.
type Product struct {
	ID    int    `json:"id" gorm:"primaryKey"`
	Name  string `json:"name" gorm:"not null"`
	Price int    `json:"price" gorm:"not null;check:price >= 0"`
	Stock int    `json:"-" gorm:"not null;default:100;check:stock BETWEEN 0 AND 1000000"`

	PriceText string `json:"price_text" gorm:"-"`
	InStock   bool   `json:"in_stock" gorm:"-"`

	CategoryID *int      `json:"-" gorm:"index"`
	Category   *Category `json:"category"` // nil for a product without a category

	PhotoURL PhotoURL `json:"photo_url" gorm:"-"`

	StockForAdmin *int `json:"stock,omitempty" gorm:"-"`
}

// fill fills in the fields that are not stored in the products table.
func fill(conn *gorm.DB, products []Product) error {
	ids := make([]int, len(products))
	for i, product := range products {
		ids[i] = product.ID
	}
	urls, err := photoURLs(conn, ids)
	for i := range products {
		p := &products[i]
		p.PriceText = formatTL(p.Price)
		p.InStock = p.Stock > 0
		p.PhotoURL = urls[p.ID]
	}
	return err
}

// WithStock returns the product as an admin sees it, with the stock count.
func (p Product) WithStock() Product {
	stock := p.Stock
	p.StockForAdmin = &stock
	return p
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

// Codes PostgreSQL gives to its errors.
const (
	foreignKeyViolation = "23503"
	uniqueViolation     = "23505"
)

// sqlState returns the code of a PostgreSQL error, or "" for any other error and for nil.
func sqlState(err error) string {
	var pgErr interface{ SQLState() string }
	if errors.As(err, &pgErr) {
		return pgErr.SQLState()
	}
	return ""
}

// Open connects to PostgreSQL and creates the tables. If there are no products, it adds the samples.
// A shop from before V15 gets the sample photos, once.
func Open(dsn string) error {
	// GORM would log failed and slow statements with their values. Handlers log the errors.
	conn, err := gorm.Open(postgres.Open(dsn), &gorm.Config{Logger: logger.Discard})
	if err != nil {
		return err
	}
	pool, err := conn.DB()
	if err != nil {
		return err
	}
	// PostgreSQL accepts 100 connections and refuses the rest. With a limit here, requests wait for a free one instead.
	// Idle ones are kept, because opening a connection costs more than most queries.
	pool.SetMaxOpenConns(maxConnections)
	pool.SetMaxIdleConns(maxConnections)
	pool.SetConnMaxIdleTime(5 * time.Minute)
	// GORM would add the new columns to the old tables and leave the old ones, and then no user could be added.
	// cart_id was used until V6, password_hash in V7.
	if conn.Migrator().HasColumn(&cartItemRow{}, "cart_id") || conn.Migrator().HasColumn(&User{}, "password_hash") {
		return errors.New("this database is from before V8 and cannot be used. Reset it with: docker compose down -v (deletes all data)")
	}
	if err := conn.AutoMigrate(&User{}, &Category{}, &Product{}, &cartItemRow{}, &Order{}, &orderItemRow{}); err != nil {
		return err
	}
	if err := conn.Transaction(addPhotoTable); err != nil {
		return err
	}
	var count int64
	if err := conn.Model(&Product{}).Count(&count).Error; err != nil {
		return err
	}
	if count == 0 {
		if err := conn.Transaction(addSamples); err != nil {
			return err
		}
	}
	if db != nil { // only in tests, which open several databases: their idle connections would use up PostgreSQL's limit
		if old, err := db.DB(); err == nil {
			old.Close()
		}
	}
	db = conn
	return nil
}

// samples are the products of a new shop. There they get the numbers 1, 2 and 3.
var samples = []struct {
	category string
	product  Product
	photo    string // in the folder photos
}{
	{"Giyim", Product{Name: "Tişört", Price: 19999, Stock: 100}, "tisort.webp"},
	{"Mutfak", Product{Name: "Kupa", Price: 8990, Stock: 100}, "kupa.webp"},
	{"Kırtasiye", Product{Name: "Defter", Price: 4500, Stock: 100}, "defter.webp"},
}

// addSamples adds three products with photos, each in a category. The categories may still be there from before.
func addSamples(tx *gorm.DB) error {
	for _, sample := range samples {
		var category Category
		if err := tx.Where(Category{NameKey: nameKey(sample.category)}).Attrs(Category{Name: sample.category}).FirstOrCreate(&category).Error; err != nil {
			return err
		}
		sample.product.CategoryID = &category.ID
		if err := tx.Create(&sample.product).Error; err != nil {
			return err
		}
		if err := saveSamplePhoto(tx, sample.product.ID, sample.photo); err != nil {
			return err
		}
	}
	return nil
}

// PageSize is the number of products on one page.
const PageSize = 12

// ProductPage is one page of a product list. Total and PageCount are about the whole list.
type ProductPage struct {
	Items       []Product    `json:"items"`
	Total       int64        `json:"total"`
	Page        int          `json:"page"`
	PageCount   int          `json:"page_count"`
	StockCounts *StockCounts `json:"stock_counts,omitempty"` // only for an admin
}

// StockCounts says how many products there are, and how many of them are in stock and sold out.
type StockCounts struct {
	All int64 `json:"all"`
	In  int64 `json:"in"`
	Out int64 `json:"out"`
}

// ProductQuery says which products to list. The zero value of each field but Page asks for nothing special.
type ProductQuery struct {
	Search     string // a part of the name
	CategoryID *int
	Page       int // from 1

	CountStock bool   // fill in StockCounts, whatever Stock is
	Stock      string // InStock or SoldOut, for only those; needs CountStock
}

// The values of ProductQuery.Stock.
const (
	InStock = "in"
	SoldOut = "out"
)

// MaxSearchLength is the most characters a search can have.
const MaxSearchLength = 100

// plain makes the names "Tişört" and "TISORT" the same. Turkish letters are replaced before lower(), because what lower() does with
// them depends on the locale of the database.
func plain(sql string) string {
	return "lower(translate(" + sql + ", 'ÇĞIİÖŞÜçğıöşüÂÎÛâîû', 'cgiiosucgiosuaiuaiu'))"
}

// Products returns one page of the products, the newest first. A page after the last one is empty.
// It returns ErrCategoryNotFound if there is no such category.
func Products(query ProductQuery) (ProductPage, error) {
	list := ProductPage{Items: []Product{}, Page: query.Page}
	products := db.Model(&Product{})
	if query.CategoryID != nil {
		if found, err := categoryExists(db, *query.CategoryID); err != nil {
			return list, err
		} else if !found {
			return list, ErrCategoryNotFound
		}
		products = products.Where("category_id = ?", *query.CategoryID)
	}
	if query.Search != "" {
		products = products.Where("strpos("+plain("name")+", "+plain("?")+") > 0", query.Search) // not LIKE, where % and _ are special
	}
	products = products.Session(&gorm.Session{}) // the queries below start from here
	if query.CountStock {
		counts := &StockCounts{}
		if err := products.Select("count(*) AS all, count(*) FILTER (WHERE stock > 0) AS in, count(*) FILTER (WHERE stock = 0) AS out").Scan(counts).Error; err != nil {
			return list, err
		}
		list.StockCounts, list.Total = counts, counts.All
		switch query.Stock {
		case InStock:
			products, list.Total = products.Where("stock > 0").Session(&gorm.Session{}), counts.In
		case SoldOut:
			products, list.Total = products.Where("stock = 0").Session(&gorm.Session{}), counts.Out
		}
	} else if err := products.Count(&list.Total).Error; err != nil {
		return list, err
	}
	list.PageCount = int((list.Total + PageSize - 1) / PageSize)
	if query.Page > list.PageCount { // also keeps the offset of a huge page number from overflowing
		return list, nil
	}
	err := products.Preload("Category").Order("id DESC").Limit(PageSize).Offset((query.Page - 1) * PageSize).Find(&list.Items).Error
	if err != nil {
		return list, err
	}
	return list, fill(db, list.Items)
}

// ProductByID returns the product with the given id, or false if there is none.
func ProductByID(id int) (Product, bool, error) { return productByID(db, id) }

func productByID(conn *gorm.DB, id int) (Product, bool, error) {
	var products []Product
	if err := conn.Preload("Category").Where("id = ?", id).Find(&products).Error; err != nil || len(products) == 0 {
		return Product{}, false, err
	}
	err := fill(conn, products)
	return products[0], true, err
}

// CreateProduct adds a product and returns it with its new id, or returns ErrCategoryNotFound.
// Without a category, categoryID is nil.
func CreateProduct(name string, price, stock int, categoryID *int) (Product, error) {
	var product Product
	err := db.Transaction(func(tx *gorm.DB) error {
		// Plain SQL: GORM leaves a zero stock out of the INSERT, even with Select, and the default of 100 would be stored.
		var id int
		err := tx.Raw("INSERT INTO products (name, price, stock, category_id) VALUES (?, ?, ?, ?) RETURNING id", name, price, stock, categoryID).Scan(&id).Error
		if err == nil {
			product, _, err = productByID(tx, id)
		}
		return err
	})
	if sqlState(err) == foreignKeyViolation {
		return Product{}, ErrCategoryNotFound
	}
	return product, err
}

// CategoryChange says what UpdateProduct does with the category. The zero value leaves it as it is.
type CategoryChange struct {
	Set bool
	ID  *int // nil takes the product out of its category
}

// ErrStockChanged means that a product was sold or changed after its stock was read.
var ErrStockChanged = errors.New("stock has changed")

// UpdateProduct replaces the name, price and stock of a product, and its category if asked to.
// With an expectedStock, it changes nothing unless that is the stock at this moment.
// It returns the product, or ErrProductNotFound, ErrCategoryNotFound or ErrStockChanged.
func UpdateProduct(id int, name string, price, stock int, category CategoryChange, expectedStock *int) (Product, error) {
	values := map[string]any{"name": name, "price": price, "stock": stock}
	if category.Set {
		values["category_id"] = category.ID
	}
	var product Product
	err := db.Transaction(func(tx *gorm.DB) error {
		row := tx.Model(&Product{}).Where("id = ?", id)
		if expectedStock != nil {
			// In the UPDATE itself: when an order holds the row, this waits for it and then looks at the new stock.
			row = row.Where("stock = ?", *expectedStock)
		}
		result := row.Updates(values)
		if result.Error != nil {
			return result.Error
		}
		if result.RowsAffected == 0 {
			return whyNotUpdated(tx, id, category)
		}
		var err error
		product, _, err = productByID(tx, id)
		return err
	})
	if sqlState(err) == foreignKeyViolation {
		return Product{}, ErrCategoryNotFound
	}
	return product, err
}

// whyNotUpdated finds the reason after an UPDATE that found no row. What is missing comes before a changed stock.
func whyNotUpdated(tx *gorm.DB, id int, category CategoryChange) error {
	if _, found, err := productByID(tx, id); err != nil {
		return err
	} else if !found {
		return ErrProductNotFound
	}
	if category.ID != nil {
		if found, err := categoryExists(tx, *category.ID); err != nil {
			return err
		} else if !found {
			return ErrCategoryNotFound
		}
	}
	return ErrStockChanged
}

// DeleteProduct deletes a product with its photo and takes it out of every cart, or returns ErrProductNotFound.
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
