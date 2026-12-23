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

// StatusReceived is the status of a new order.
const StatusReceived = "received"

// statusTimes holds every status an order can have, and what setting it does to the two times.
// A time that is already there is kept, so setting the same status again changes nothing.
var statusTimes = map[string]string{
	StatusReceived: "shipped_at = NULL, delivered_at = NULL",
	"shipped":      "shipped_at = COALESCE(shipped_at, @now), delivered_at = NULL",
	"delivered":    "delivered_at = COALESCE(delivered_at, @now)",
}

// IsStatus reports whether an order can have this status.
func IsStatus(status string) bool {
	_, ok := statusTimes[status]
	return ok
}

// The most characters the texts of a Delivery can have.
const (
	MaxDeliveryNameLength = 100
	MaxPlaceLength        = 50 // for the city and the district
	MaxAddressLength      = 300
)

// Delivery says who gets an order, and where.
type Delivery struct {
	Name     string `json:"name"`
	Phone    string `json:"phone"`
	City     string `json:"city"`
	District string `json:"district"`
	Address  string `json:"address"`
}

// Order is one row of the orders table. The amounts are not stored; they are filled in from its items.
type Order struct {
	ID        int        `json:"id" gorm:"primaryKey"`
	UserID    int        `json:"-" gorm:"not null;index"`
	User      User       `json:"-"`
	CreatedAt time.Time  `json:"created_at" gorm:"not null"`
	Items     []CartItem `json:"items" gorm:"-"`
	Total     int        `json:"total" gorm:"-"`

	TotalText string `json:"total_text" gorm:"-"`

	Status      string     `json:"status" gorm:"not null;default:received"` // the default is for orders from before V13
	ShippedAt   *time.Time `json:"shipped_at"`                              // nil until it is shipped, and when that was skipped
	DeliveredAt *time.Time `json:"delivered_at"`

	Delivery *Delivery `json:"delivery" gorm:"embedded;embeddedPrefix:delivery_"` // nil for orders from before V13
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

// now is the time as orders keep it, in whole seconds.
func now() time.Time { return time.Now().UTC().Truncate(time.Second) }

// CreateOrder turns the user's cart into an order and empties the cart. Either both happen or neither does.
func CreateOrder(userID int, delivery Delivery) (Order, error) {
	order := Order{UserID: userID, CreatedAt: now(), Status: StatusReceived, Delivery: &delivery}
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
	orders := []Order{order}
	if err := fillItems(orders); err != nil {
		return Order{}, err
	}
	return orders[0], nil
}

// SetOrderStatus gives the order another status, see IsStatus, and returns the order or ErrOrderNotFound.
// The status and its times change in one statement, so two changes at the same time never leave them different.
func SetOrderStatus(id int, status string) (Order, error) {
	err := db.Exec("UPDATE orders SET status = @status, "+statusTimes[status]+" WHERE id = @id",
		map[string]any{"status": status, "now": now(), "id": id}).Error
	if err != nil {
		return Order{}, err
	}
	return OrderByID(id)
}

// OrdersOf returns the user's orders, newest first. Without orders the list is empty, not nil.
func OrdersOf(userID int) ([]Order, error) {
	orders := []Order{}
	if err := db.Where("user_id = ?", userID).Order("id DESC").Find(&orders).Error; err != nil {
		return nil, err
	}
	if err := fillItems(orders); err != nil {
		return nil, err
	}
	return orders, nil
}

// fillItems reads the items of all these orders in one query and fills in the amounts.
func fillItems(orders []Order) error {
	if len(orders) == 0 {
		return nil
	}
	ids := make([]int, len(orders))
	for i, order := range orders {
		ids[i] = order.ID
	}
	var rows []orderItemRow
	if err := db.Where("order_id IN ?", ids).Order("product_id").Find(&rows).Error; err != nil {
		return err
	}
	items := map[int][]CartItem{}
	for _, row := range rows {
		items[row.OrderID] = append(items[row.OrderID], CartItem{ProductID: row.ProductID, Name: row.Name, Price: row.Price, Quantity: row.Quantity})
	}
	for i := range orders {
		order := &orders[i]
		order.CreatedAt = order.CreatedAt.UTC() // the driver returns local time
		for _, at := range []*time.Time{order.ShippedAt, order.DeliveredAt} {
			if at != nil {
				*at = at.UTC()
			}
		}
		order.Items = items[order.ID]
		order.Total = fillAmounts(order.Items)
		order.TotalText = formatTL(order.Total)
	}
	return nil
}
