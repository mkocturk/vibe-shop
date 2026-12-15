package store

import "errors"

// MaxQuantity is the most a cart can hold of one product.
const MaxQuantity = 100

var (
	ErrCartNotFound    = errors.New("cart not found")
	ErrProductNotFound = errors.New("product not found")
	ErrTooMany         = errors.New("a cart can hold at most 100 of one product")
)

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
	err := db.Table("cart_items").
		Select("products.id AS product_id, products.name, products.price, cart_items.quantity").
		Joins("JOIN products ON products.id = cart_items.product_id").
		Where("cart_items.cart_id = ?", id).
		Order("products.id").
		Scan(&cart.Items).Error
	if err != nil {
		return Cart{}, err
	}
	for _, item := range cart.Items {
		cart.Total += item.Price * item.Quantity
	}
	return cart, nil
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
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return ErrTooMany
	}
	return nil
}
