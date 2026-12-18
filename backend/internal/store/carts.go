package store

import "errors"

// MaxQuantity is the most a cart can hold of one product.
const MaxQuantity = 100

var (
	ErrCartNotFound    = errors.New("cart not found")
	ErrProductNotFound = errors.New("product not found")
	ErrNotInCart       = errors.New("product is not in the cart")
	ErrTooMany         = errors.New("a cart can hold at most 100 of one product")
)

// Cart is one row of the carts table. Only the id is stored; the rest is filled in when the cart is read.
type Cart struct {
	ID    int        `json:"id" gorm:"primaryKey"`
	Items []CartItem `json:"items" gorm:"-"`
	Total int        `json:"total" gorm:"-"`

	TotalText string `json:"total_text" gorm:"-"`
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

// cartItemRow is one row of the cart_items table. A product has at most one row per cart.
type cartItemRow struct {
	CartID    int `gorm:"primaryKey;autoIncrement:false"`
	Cart      Cart
	ProductID int `gorm:"primaryKey;autoIncrement:false"`
	Product   Product
	Quantity  int `gorm:"not null"`
}

func (cartItemRow) TableName() string { return "cart_items" }

// CreateCart opens a new empty cart.
func CreateCart() (Cart, error) {
	cart := Cart{Items: []CartItem{}, TotalText: formatTL(0)}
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
	err := db.Table("cart_items").
		Select("products.id AS product_id, products.name, products.price, cart_items.quantity").
		Joins("JOIN products ON products.id = cart_items.product_id").
		Where("cart_items.cart_id = ?", id).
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

// AddItem adds quantity of a product to the cart, on top of what is already there.
func AddItem(cartID, productID, quantity int) error {
	if _, err := CartByID(cartID); err != nil {
		return err
	}
	_, found, err := ProductByID(productID)
	if err != nil {
		return err
	}
	if !found {
		return ErrProductNotFound
	}
	// One statement, so two requests at the same time cannot overwrite each other.
	result := db.Exec(`
		INSERT INTO cart_items (cart_id, product_id, quantity) VALUES (?, ?, ?)
		ON CONFLICT (cart_id, product_id) DO UPDATE
		SET quantity = cart_items.quantity + excluded.quantity
		WHERE cart_items.quantity + excluded.quantity <= ?`,
		cartID, productID, quantity, MaxQuantity)
	// 23503 is a foreign key violation: the product was deleted after the check above. Carts are never deleted.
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

// SetQuantity changes the quantity of a product that is already in the cart.
func SetQuantity(cartID, productID, quantity int) error {
	if _, err := CartByID(cartID); err != nil {
		return err
	}
	result := db.Exec("UPDATE cart_items SET quantity = ? WHERE cart_id = ? AND product_id = ?", quantity, cartID, productID)
	if result.Error == nil && result.RowsAffected == 0 {
		return ErrNotInCart
	}
	return result.Error
}

// RemoveItem takes a product out of the cart.
func RemoveItem(cartID, productID int) error {
	if _, err := CartByID(cartID); err != nil {
		return err
	}
	result := db.Exec("DELETE FROM cart_items WHERE cart_id = ? AND product_id = ?", cartID, productID)
	if result.Error == nil && result.RowsAffected == 0 {
		return ErrNotInCart
	}
	return result.Error
}
