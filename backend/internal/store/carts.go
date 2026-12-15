package store

import "errors"

var ErrCartNotFound = errors.New("cart not found")

// Cart is one row of the carts table. Only the id is stored; Items and Total are filled in when the cart is read.
type Cart struct {
	ID    int        `json:"id" gorm:"primaryKey"`
	Items []CartItem `json:"items" gorm:"-"`
	Total int        `json:"total" gorm:"-"`
}

// CartItem is one product in a cart. Price is the current price of a single product, in kuruş.
type CartItem struct {
	ProductID int    `json:"product_id"`
	Name      string `json:"name"`
	Price     int    `json:"price"`
	Quantity  int    `json:"quantity"`
}

// CreateCart opens a new empty cart.
func CreateCart() (Cart, error) {
	cart := Cart{Items: []CartItem{}}
	err := db.Create(&cart).Error
	return cart, err
}

// CartByID returns the cart with the given id, or ErrCartNotFound.
func CartByID(id int) (Cart, error) {
	cart := Cart{Items: []CartItem{}}
	result := db.Where("id = ?", id).Limit(1).Find(&cart)
	if result.Error != nil {
		return Cart{}, result.Error
	}
	if result.RowsAffected == 0 {
		return Cart{}, ErrCartNotFound
	}
	return cart, nil
}
