package store

import (
	"cmp"
	"errors"
	"slices"
	"time"

	"gorm.io/gorm"
)

var (
	ErrCartEmpty     = errors.New("cart is empty")
	ErrOrderNotFound = errors.New("order not found")
)

// Order is one row of the orders table. Only the id, the user and the time are stored; the amounts are filled in from its items.
type Order struct {
	ID        int        `json:"id" gorm:"primaryKey"`
	UserID    int        `json:"-" gorm:"not null"`
	User      User       `json:"-"`
	CreatedAt time.Time  `json:"created_at" gorm:"not null"`
	Items     []CartItem `json:"items" gorm:"-"`
	Total     int        `json:"total" gorm:"-"`

	TotalText string `json:"total_text" gorm:"-"`
}

// orderItemRow is one row of the order_items table. Name and price are copies, and there is
// deliberately no foreign key to products: an order stays the same when a product changes or is deleted.
type orderItemRow struct {
	OrderID   int `gorm:"primaryKey;autoIncrement:false"`
	Order     Order
	ProductID int    `gorm:"primaryKey;autoIncrement:false"`
	Name      string `gorm:"not null"`
	Price     int    `gorm:"not null"`
	Quantity  int    `gorm:"not null"`
}

func (orderItemRow) TableName() string { return "order_items" }

// CreateOrder turns the user's cart into an order and empties the cart. Either both happen or neither does.
func CreateOrder(userID int) (Order, error) {
	order := Order{UserID: userID, CreatedAt: time.Now().UTC().Truncate(time.Second)}
	err := db.Transaction(func(tx *gorm.DB) error {
		// The lock makes a second order by the same user wait, and then find the cart empty.
		if err := tx.Exec("SELECT id FROM users WHERE id = ? FOR UPDATE", userID).Error; err != nil {
			return err
		}
		// The products are locked before the cart rows, in the same order DeleteProduct locks them,
		// and by number, so two orders of the same products never wait for each other.
		var productIDs []int
		if err := tx.Raw("SELECT product_id FROM cart_items WHERE user_id = ?", userID).Scan(&productIDs).Error; err != nil {
			return err
		}
		stock := map[int]int{}
		if err := lockStock(tx, productIDs, stock); err != nil {
			return err
		}
		// The order is made of exactly the rows this removes, so a quantity changed meanwhile is not lost.
		err := tx.Raw(`
			DELETE FROM cart_items USING products
			WHERE products.id = cart_items.product_id AND cart_items.user_id = ?
			RETURNING products.id AS product_id, products.name, products.price, cart_items.quantity`,
			userID).Scan(&order.Items).Error
		if err != nil {
			return err
		}
		if len(order.Items) == 0 {
			return ErrCartEmpty
		}
		if err := takeFromStock(tx, order.Items, stock); err != nil {
			return err // the rollback puts the cart back
		}
		if err := tx.Create(&order).Error; err != nil {
			return err
		}
		rows := make([]orderItemRow, len(order.Items))
		for i, item := range order.Items {
			rows[i] = orderItemRow{OrderID: order.ID, ProductID: item.ProductID, Name: item.Name, Price: item.Price, Quantity: item.Quantity}
		}
		return tx.Create(&rows).Error
	})
	if err != nil {
		return Order{}, err
	}
	slices.SortFunc(order.Items, func(a, b CartItem) int { return cmp.Compare(a.ProductID, b.ProductID) })
	order.Total = fillAmounts(order.Items)
	order.TotalText = formatTL(order.Total)
	return order, nil
}

// lockStock locks the products with these ids, by number, and reads their stock into stock.
// FOR NO KEY UPDATE, like the UPDATE that follows: it does not hold back adding the product to a cart.
func lockStock(tx *gorm.DB, ids []int, stock map[int]int) error {
	if len(ids) == 0 {
		return nil
	}
	var rows []struct{ ID, Stock int }
	if err := tx.Raw("SELECT id, stock FROM products WHERE id IN ? ORDER BY id FOR NO KEY UPDATE", ids).Scan(&rows).Error; err != nil {
		return err
	}
	for _, row := range rows {
		stock[row.ID] = row.Stock
	}
	return nil
}

// takeFromStock lowers the stock by the ordered quantities, or returns an OutOfStockError
// for the first product, by number, that there is not enough of.
func takeFromStock(tx *gorm.DB, items []CartItem, stock map[int]int) error {
	slices.SortFunc(items, func(a, b CartItem) int { return cmp.Compare(a.ProductID, b.ProductID) })
	// A product added to the cart after the products were locked is locked now.
	var missing []int
	for _, item := range items {
		if _, locked := stock[item.ProductID]; !locked {
			missing = append(missing, item.ProductID)
		}
	}
	if err := lockStock(tx, missing, stock); err != nil {
		return err
	}
	for _, item := range items {
		if stock[item.ProductID] < item.Quantity {
			return OutOfStockError{item.Name}
		}
	}
	for _, item := range items {
		if err := tx.Exec("UPDATE products SET stock = stock - ? WHERE id = ?", item.Quantity, item.ProductID).Error; err != nil {
			return err
		}
	}
	return nil
}

// OrderByID returns the order with the given id, or ErrOrderNotFound.
func OrderByID(id int) (Order, error) {
	var order Order
	result := db.Where("id = ?", id).Limit(1).Find(&order)
	if result.Error != nil {
		return Order{}, result.Error
	}
	if result.RowsAffected == 0 {
		return Order{}, ErrOrderNotFound
	}
	err := db.Table("order_items").
		Select("product_id, name, price, quantity").
		Where("order_id = ?", id).
		Order("product_id").
		Scan(&order.Items).Error
	if err != nil {
		return Order{}, err
	}
	order.CreatedAt = order.CreatedAt.UTC() // the driver returns local time
	order.Total = fillAmounts(order.Items)
	order.TotalText = formatTL(order.Total)
	return order, nil
}
