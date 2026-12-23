package store

import (
	"errors"
	"strings"
	"unicode"

	"gorm.io/gorm"
)

// MaxCategoryNameLength is the most characters a category name can have.
const MaxCategoryNameLength = 50

var (
	ErrCategoryNotFound = errors.New("category not found")
	ErrCategoryExists   = errors.New("a category with this name already exists")
	ErrCategoryNotEmpty = errors.New("category still has products")
)

// Category is one row of the categories table. NameKey is what makes a name unique, see nameKey.
type Category struct {
	ID      int    `json:"id" gorm:"primaryKey"`
	Name    string `json:"name" gorm:"not null"`
	NameKey string `json:"-" gorm:"not null;unique"`
}

// nameKey is the same for names that differ only in case, by the Turkish rules: I becomes ı, and İ becomes i.
// It is made here because lower() in PostgreSQL depends on the locale of the database.
func nameKey(name string) string { return strings.ToLowerSpecial(unicode.TurkishCase, name) }

// CategoryWithCount is a category in the list of all categories.
type CategoryWithCount struct {
	ID           int    `json:"id"`
	Name         string `json:"name"`
	ProductCount int    `json:"product_count"`
}

// Categories returns all categories ordered by id. Without categories the list is empty, not nil.
func Categories() ([]CategoryWithCount, error) {
	categories := []CategoryWithCount{}
	err := db.Raw(`SELECT c.id, c.name, count(p.id) AS product_count
		FROM categories c LEFT JOIN products p ON p.category_id = c.id
		GROUP BY c.id ORDER BY c.id`).Scan(&categories).Error
	return categories, err
}

// CreateCategory adds a category and returns it with its new id, or returns ErrCategoryExists.
func CreateCategory(name string) (Category, error) {
	category := Category{Name: name, NameKey: nameKey(name)}
	err := db.Create(&category).Error
	if sqlState(err) == uniqueViolation {
		return Category{}, ErrCategoryExists
	}
	return category, err
}

// RenameCategory returns the category with its new name, or ErrCategoryNotFound or ErrCategoryExists.
func RenameCategory(id int, name string) (Category, error) {
	category := Category{ID: id, Name: name, NameKey: nameKey(name)}
	result := db.Exec("UPDATE categories SET name = ?, name_key = ? WHERE id = ?", category.Name, category.NameKey, id)
	if sqlState(result.Error) == uniqueViolation {
		return Category{}, ErrCategoryExists
	}
	if result.Error == nil && result.RowsAffected == 0 {
		return Category{}, ErrCategoryNotFound
	}
	return category, result.Error
}

// DeleteCategory deletes a category, or returns ErrCategoryNotFound or ErrCategoryNotEmpty.
// The database refuses to delete one that has products, also when a product is being added to it at that moment.
func DeleteCategory(id int) error {
	result := db.Exec("DELETE FROM categories WHERE id = ?", id)
	if sqlState(result.Error) == foreignKeyViolation {
		return ErrCategoryNotEmpty
	}
	if result.Error == nil && result.RowsAffected == 0 {
		return ErrCategoryNotFound
	}
	return result.Error
}

func categoryExists(conn *gorm.DB, id int) (bool, error) {
	var found int64
	err := conn.Model(&Category{}).Where("id = ?", id).Count(&found).Error
	return found > 0, err
}
