package store

import "errors"

// MaxQuantity is the most a cart can hold of one product.
const MaxQuantity = 100

var (
	ErrProductNotFound = errors.New("product not found")
	ErrNotInCart       = errors.New("product is not in the cart")
	ErrTooMany         = errors.New("a cart can hold at most 100 of one product")
)

// Cart is what a user has in cart_items. Nothing else about a cart is stored, so every user has exactly one.
type Cart struct {
	Items []CartItem `json:"items"`
	Total int        `json:"total"`

	TotalText string `json:"total_text"`
}

// CartItem is one product in a cart. Price is the current price of a single product; amounts are in kuruş.
type CartItem struct {
	ProductID    int    `json:"product_id"`
	Name         string `json:"name"`
	Price        int    `json:"price"`
	PriceText    string `json:"price_text"`
	Quantity     int    `json:"quantity"`
	Subtotal     int    `json:"subtotal"`
	SubtotalText string `json:"subtotal_text"`
}

// cartItemRow is one row of the cart_items table. A product has at most one row per user.
type cartItemRow struct {
	UserID    int `gorm:"primaryKey;autoIncrement:false"`
	User      User
	ProductID int `gorm:"primaryKey;autoIncrement:false"`
	Product   Product
	Quantity  int `gorm:"not null"`
}

func (cartItemRow) TableName() string { return "cart_items" }

// CartOf returns the user's cart, which is empty until something is added.
func CartOf(userID int) (Cart, error) {
	cart := Cart{Items: []CartItem{}}
	err := db.Table("cart_items").
		Select("products.id AS product_id, products.name, products.price, cart_items.quantity").
		Joins("JOIN products ON products.id = cart_items.product_id").
		Where("cart_items.user_id = ?", userID).
		Order("products.id").
		Scan(&cart.Items).Error
	if err != nil {
		return Cart{}, err
	}
	cart.Total = fillAmounts(cart.Items)
	cart.TotalText = formatTL(cart.Total)
	return cart, nil
}

// fillAmounts fills in the price texts and subtotals of items and returns their total.
func fillAmounts(items []CartItem) int {
	total := 0
	for i := range items {
		item := &items[i]
		item.PriceText = formatTL(item.Price)
		item.Subtotal = item.Price * item.Quantity
		item.SubtotalText = formatTL(item.Subtotal)
		total += item.Subtotal
	}
	return total
}

// AddItem adds quantity of a product to the user's cart, on top of what is already there.
func AddItem(userID, productID, quantity int) error {
	_, found, err := ProductByID(productID)
	if err != nil {
		return err
	}
	if !found {
		return ErrProductNotFound
	}
	// One statement, so two requests at the same time cannot overwrite each other.
	result := db.Exec(`
		INSERT INTO cart_items (user_id, product_id, quantity) VALUES (?, ?, ?)
		ON CONFLICT (user_id, product_id) DO UPDATE
		SET quantity = cart_items.quantity + excluded.quantity
		WHERE cart_items.quantity + excluded.quantity <= ?`,
		userID, productID, quantity, MaxQuantity)
	// 23503 is a foreign key violation: the product was deleted after the check above. Users are never deleted.
	var pgErr interface{ SQLState() string }
	if errors.As(result.Error, &pgErr) && pgErr.SQLState() == "23503" {
		return ErrProductNotFound
	}
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return ErrTooMany
	}
	return nil
}

// SetQuantity changes the quantity of a product that is already in the user's cart.
func SetQuantity(userID, productID, quantity int) error {
	result := db.Exec("UPDATE cart_items SET quantity = ? WHERE user_id = ? AND product_id = ?", quantity, userID, productID)
	if result.Error == nil && result.RowsAffected == 0 {
		return ErrNotInCart
	}
	return result.Error
}

// RemoveItem takes a product out of the user's cart.
func RemoveItem(userID, productID int) error {
	result := db.Exec("DELETE FROM cart_items WHERE user_id = ? AND product_id = ?", userID, productID)
	if result.Error == nil && result.RowsAffected == 0 {
		return ErrNotInCart
	}
	return result.Error
}
