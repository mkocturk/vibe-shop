package store

import (
	"crypto/sha256"
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"slices"

	"gorm.io/gorm"
)

// MaxPhotoSize is the most bytes a photo can have: 1 MB.
const MaxPhotoSize = 1 << 20

var ErrPhotoNotFound = errors.New("photo not found")

// PhotoURL is the address of a product's photo, or empty without one, which is null in JSON.
type PhotoURL string

func (u PhotoURL) MarshalJSON() ([]byte, error) {
	if u == "" {
		return []byte("null"), nil
	}
	return json.Marshal(string(u))
}

// Photo is the photo of a product, one row of the product_photos table. Version changes with the content.
// It is not a part of Product, so that reading products never reads the files.
type Photo struct {
	ProductID   int     `gorm:"primaryKey;autoIncrement:false"`
	Product     Product `gorm:"constraint:OnDelete:CASCADE"`
	Content     []byte  `gorm:"not null"`
	ContentType string  `gorm:"not null"`
	Version     string  `gorm:"not null"`
}

func (Photo) TableName() string { return "product_photos" }

// photoURLs returns the addresses of the photos of these products. A product without a photo is not in the map.
func photoURLs(conn *gorm.DB, productIDs []int) (map[int]PhotoURL, error) {
	urls := map[int]PhotoURL{}
	if len(productIDs) == 0 {
		return urls, nil
	}
	productIDs = slices.Compact(slices.Sorted(slices.Values(productIDs))) // many orders can have the same product
	var rows []Photo
	if err := conn.Select("product_id", "version").Where("product_id IN ?", productIDs).Find(&rows).Error; err != nil {
		return nil, err
	}
	for _, row := range rows {
		urls[row.ProductID] = PhotoURL(fmt.Sprintf("/api/products/%d/photo?v=%s", row.ProductID, row.Version))
	}
	return urls, nil
}

//go:embed photos
var samplePhotos embed.FS

// addPhotoTable creates the product_photos table. Until V14 the site itself showed the sample photos, for the products
// 1, 2 and 3, so when the table is new, the products with these numbers get them. It must run in a transaction:
// a table without the photos would look as if they had been removed.
func addPhotoTable(tx *gorm.DB) error {
	isNew := !tx.Migrator().HasTable(&Photo{})
	if err := tx.AutoMigrate(&Photo{}); err != nil || !isNew {
		return err
	}
	var ids []int
	if err := tx.Raw("SELECT id FROM products WHERE id BETWEEN 1 AND ?", len(samples)).Scan(&ids).Error; err != nil {
		return err
	}
	for _, id := range ids {
		if err := saveSamplePhoto(tx, id, samples[id-1].photo); err != nil {
			return err
		}
	}
	return nil
}

func saveSamplePhoto(tx *gorm.DB, productID int, name string) error {
	content, err := samplePhotos.ReadFile("photos/" + name)
	if err != nil {
		return err
	}
	return savePhoto(tx, productID, "image/webp", content)
}

// fillPhotos fills in the photo addresses of items.
func fillPhotos(conn *gorm.DB, items []CartItem) error {
	ids := make([]int, len(items))
	for i, item := range items {
		ids[i] = item.ProductID
	}
	urls, err := photoURLs(conn, ids)
	for i := range items {
		items[i].PhotoURL = urls[items[i].ProductID]
	}
	return err
}

// PhotoOf returns the photo of a product, or ErrProductNotFound or ErrPhotoNotFound.
func PhotoOf(productID int) (Photo, error) {
	var photo Photo
	result := db.Where("product_id = ?", productID).Limit(1).Find(&photo)
	if result.Error == nil && result.RowsAffected == 0 {
		return Photo{}, whyNoPhoto(productID)
	}
	return photo, result.Error
}

// SetPhoto gives a product a photo in place of the one it may have, and returns the product or ErrProductNotFound.
func SetPhoto(productID int, contentType string, content []byte) (Product, error) {
	var product Product
	err := db.Transaction(func(tx *gorm.DB) error {
		if err := savePhoto(tx, productID, contentType, content); err != nil {
			return err
		}
		var err error
		product, _, err = productByID(tx, productID)
		return err
	})
	if sqlState(err) == foreignKeyViolation {
		return Product{}, ErrProductNotFound
	}
	return product, err
}

func savePhoto(tx *gorm.DB, productID int, contentType string, content []byte) error {
	version := fmt.Sprintf("%x", sha256.Sum256(content))[:12]
	return tx.Exec(`
		INSERT INTO product_photos (product_id, content, content_type, version) VALUES (?, ?, ?, ?)
		ON CONFLICT (product_id) DO UPDATE
		SET content = excluded.content, content_type = excluded.content_type, version = excluded.version`,
		productID, content, contentType, version).Error
}

// DeletePhoto takes the photo away from a product, or returns ErrProductNotFound or ErrPhotoNotFound.
func DeletePhoto(productID int) error {
	result := db.Exec("DELETE FROM product_photos WHERE product_id = ?", productID)
	if result.Error == nil && result.RowsAffected == 0 {
		return whyNoPhoto(productID)
	}
	return result.Error
}

func whyNoPhoto(productID int) error {
	if _, found, err := ProductByID(productID); err != nil {
		return err
	} else if !found {
		return ErrProductNotFound
	}
	return ErrPhotoNotFound
}
