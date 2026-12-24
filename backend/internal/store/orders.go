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

	ErrOrderShipped   = errors.New("order has already been shipped")
	ErrOrderCancelled = errors.New("order is cancelled")

	ErrRestockItems    = errors.New("items must have every product of the order exactly once")
	ErrRestockQuantity = errors.New("restock must be between 0 and the ordered quantity")
	ErrReasonRequired  = errors.New("reason is required when restock is less than the ordered quantity")
	ErrReasonExtra     = errors.New("reason is only allowed when restock is less than the ordered quantity")
)

// StatusReceived is the status of a new order.
const StatusReceived = "received"

// StatusCancelled is final. An order gets it from CancelOrder, not from SetOrderStatus.
const StatusCancelled = "cancelled"

// statusTimes holds every status SetOrderStatus can give an order, and what setting it does to the two times.
// A time that is already there is kept, so setting the same status again changes nothing.
var statusTimes = map[string]string{
	StatusReceived: "shipped_at = NULL, delivered_at = NULL",
	"shipped":      "shipped_at = COALESCE(shipped_at, @now), delivered_at = NULL",
	"delivered":    "delivered_at = COALESCE(delivered_at, @now)",
}

// IsStatus reports whether SetOrderStatus can give an order this status.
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

// MaxNoteLength is the most characters a note about a cancellation can have.
const MaxNoteLength = 200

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

	CancelledAt  *time.Time `json:"cancelled_at"`
	CancelledBy  *string    `json:"cancelled_by"` // "customer" or "admin"
	CancelReason *string    `json:"-"`            // the customer's; only AdminOrder writes it to JSON
	CancelNote   *string    `json:"-"`

	Delivery *Delivery `json:"delivery" gorm:"embedded;embeddedPrefix:delivery_"` // nil for orders from before V13

	restocks []Restock // of the items, in the same order
}

// Restock says what became of an ordered product when the order was cancelled. Everything is nil until then.
// Without a reason, a Restocked of 0 means that the product had been deleted.
type Restock struct {
	Restocked     *int    `json:"restocked"` // how many went back to the stock
	RestockReason *string `json:"restock_reason"`
	RestockNote   *string `json:"restock_note"`
}

// AdminOrder is an order as an admin sees it, with who placed it and why it was cancelled. It is a type of its own,
// so that these are never written to JSON for a customer by accident.
type AdminOrder struct {
	Order
	Items        []AdminOrderItem `json:"items"` // instead of those of the Order
	CancelReason *string          `json:"cancel_reason"`
	CancelNote   *string          `json:"cancel_note"`
	Customer     Customer         `json:"customer"`
}

// AdminOrderItem is an item of an AdminOrder.
type AdminOrderItem struct {
	CartItem
	Restock
}

// Customer says who placed an order. Username is nil until the customer's first request since V13.
type Customer struct {
	ID       int     `json:"id"`
	Username *string `json:"username"`
}

// forAdmin needs an order with its User and items.
func forAdmin(order Order) AdminOrder {
	items := make([]AdminOrderItem, len(order.Items))
	for i, item := range order.Items {
		items[i] = AdminOrderItem{CartItem: item, Restock: order.restocks[i]}
	}
	return AdminOrder{
		Order:        order,
		Items:        items,
		CancelReason: order.CancelReason,
		CancelNote:   order.CancelNote,
		Customer:     Customer{ID: order.User.ID, Username: order.User.Username},
	}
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
	Restock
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
		if err := tx.Create(&rows).Error; err != nil {
			return err
		}
		return fillPhotos(tx, order.Items) // in here, so that an order is never made and then answered with an error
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

// SetOrderStatus gives the order another status, see IsStatus, and returns the order, ErrOrderNotFound or ErrOrderCancelled.
// The status and its times change in one statement, so two changes at the same time never leave them different.
func SetOrderStatus(id int, status string) (AdminOrder, error) {
	result := db.Exec("UPDATE orders SET status = @status, "+statusTimes[status]+" WHERE id = @id AND status <> @cancelled",
		map[string]any{"status": status, "now": now(), "id": id, "cancelled": StatusCancelled})
	if result.Error != nil {
		return AdminOrder{}, result.Error
	}
	order, err := adminOrderByID(id)
	if err == nil && result.RowsAffected == 0 {
		err = ErrOrderCancelled
	}
	return order, err
}

func adminOrderByID(id int) (AdminOrder, error) {
	order, err := OrderByID(id)
	if err != nil {
		return AdminOrder{}, err
	}
	err = db.Take(&order.User, order.UserID).Error
	return forAdmin(order), err
}

// CancelOwnOrder cancels an order of the user that is not shipped yet, and returns everything in it to the stock.
// The reason and the note may be nil. For an order of someone else it returns ErrOrderNotFound.
func CancelOwnOrder(userID, id int, reason, note *string) (Order, error) {
	err := cancelOrder(id, "customer", reason, note, func(order Order, items []orderItemRow) error {
		switch {
		case order.UserID != userID:
			return ErrOrderNotFound
		case order.Status == StatusCancelled:
			return ErrOrderCancelled
		case order.Status != StatusReceived:
			return ErrOrderShipped
		}
		for i := range items {
			items[i].Restocked = &items[i].Quantity
		}
		return nil
	})
	if err != nil {
		return Order{}, err
	}
	return OrderByID(id)
}

// RestockItem is what an admin says about one product of an order they cancel: how many can be sold again,
// and why the others cannot.
type RestockItem struct {
	ProductID int     `json:"product_id"`
	Restock   *int    `json:"restock"` // nil when it was left out, which is not the same as 0
	Reason    *string `json:"reason"`
	Note      *string `json:"note"`
}

// CancelAnyOrder cancels an order for an admin, whatever its status, and returns only what is fit to the stock.
// There must be one item for each product of the order, see the ErrRestock and ErrReason errors.
func CancelAnyOrder(id int, items []RestockItem) (AdminOrder, error) {
	err := cancelOrder(id, "admin", nil, nil, func(order Order, ordered []orderItemRow) error {
		if order.Status == StatusCancelled {
			return ErrOrderCancelled
		}
		byProduct := map[int]RestockItem{}
		for _, item := range items {
			byProduct[item.ProductID] = item
		}
		if len(items) != len(ordered) || len(byProduct) != len(ordered) {
			return ErrRestockItems
		}
		for i := range ordered {
			item, ok := byProduct[ordered[i].ProductID]
			switch {
			case !ok:
				return ErrRestockItems
			case item.Restock == nil || *item.Restock < 0 || *item.Restock > ordered[i].Quantity:
				return ErrRestockQuantity
			case *item.Restock < ordered[i].Quantity && item.Reason == nil:
				return ErrReasonRequired
			case *item.Restock == ordered[i].Quantity && item.Reason != nil:
				return ErrReasonExtra
			}
			ordered[i].Restock = Restock{Restocked: item.Restock, RestockReason: item.Reason, RestockNote: item.Note}
		}
		return nil
	})
	if err != nil {
		return AdminOrder{}, err
	}
	return adminOrderByID(id)
}

// cancelOrder cancels the order and returns its products to the stock, all in one transaction. decide says
// whether it may be cancelled, and fills in the Restock of the items, which are sorted by product number.
func cancelOrder(id int, by string, reason, note *string, decide func(Order, []orderItemRow) error) error {
	return db.Transaction(func(tx *gorm.DB) error {
		// The lock makes another cancellation, or a change of the status, wait and then find the order cancelled.
		var order Order
		result := tx.Raw("SELECT * FROM orders WHERE id = ? FOR NO KEY UPDATE", id).Scan(&order)
		if result.Error != nil {
			return result.Error
		}
		if result.RowsAffected == 0 {
			return ErrOrderNotFound
		}
		var items []orderItemRow
		if err := tx.Where("order_id = ?", id).Order("product_id").Find(&items).Error; err != nil {
			return err
		}
		if err := decide(order, items); err != nil {
			return err
		}
		if err := returnToStock(tx, items); err != nil {
			return err
		}
		return tx.Exec("UPDATE orders SET status = ?, cancelled_at = ?, cancelled_by = ?, cancel_reason = ?, cancel_note = ? WHERE id = ?",
			StatusCancelled, now(), by, reason, note, id).Error
	})
}

// returnToStock raises the stock by the Restocked quantity of each item, and stores the Restock with the item.
// Of a product that has been deleted, nothing goes back.
func returnToStock(tx *gorm.DB, items []orderItemRow) error {
	ids := make([]int, len(items))
	for i, item := range items {
		ids[i] = item.ProductID
	}
	stock := map[int]int{}
	if err := lockStock(tx, ids, stock); err != nil {
		return err
	}
	for _, item := range items {
		restock := item.Restock
		if _, exists := stock[item.ProductID]; !exists {
			restock = Restock{Restocked: new(0)}
		}
		if err := tx.Exec("UPDATE products SET stock = LEAST(stock + ?, ?) WHERE id = ?", *restock.Restocked, MaxStock, item.ProductID).Error; err != nil {
			return err
		}
		err := tx.Exec("UPDATE order_items SET restocked = ?, restock_reason = ?, restock_note = ? WHERE order_id = ? AND product_id = ?",
			restock.Restocked, restock.RestockReason, restock.RestockNote, item.OrderID, item.ProductID).Error
		if err != nil {
			return err
		}
	}
	return nil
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

// OrderPageSize is the number of orders on one page.
const OrderPageSize = 12

// OrderPage is one page of the orders of everyone. Total and PageCount are about the whole list.
type OrderPage struct {
	Items     []AdminOrder `json:"items"`
	Total     int64        `json:"total"`
	Page      int          `json:"page"`
	PageCount int          `json:"page_count"`
}

// AllOrders returns the given page, from 1, of the orders of everyone, the newest first. A page after the last one is empty.
// An empty status finds every order.
func AllOrders(status string, page int) (OrderPage, error) {
	list := OrderPage{Items: []AdminOrder{}, Page: page}
	query := db.Model(&Order{})
	if status != "" {
		query = query.Where("status = ?", status)
	}
	query = query.Session(&gorm.Session{}) // both queries below start from here
	if err := query.Count(&list.Total).Error; err != nil {
		return list, err
	}
	list.PageCount = int((list.Total + OrderPageSize - 1) / OrderPageSize)
	if page > list.PageCount { // also keeps the offset of a huge page number from overflowing
		return list, nil
	}
	var orders []Order
	if err := query.Preload("User").Order("id DESC").Limit(OrderPageSize).Offset((page - 1) * OrderPageSize).Find(&orders).Error; err != nil {
		return list, err
	}
	if err := fillItems(orders); err != nil {
		return list, err
	}
	for _, order := range orders {
		list.Items = append(list.Items, forAdmin(order))
	}
	return list, nil
}

// fillItems reads the items of all these orders in one query, their photos in another, and fills in the amounts.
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
	all := make([]CartItem, len(rows))
	for i, row := range rows {
		all[i] = CartItem{ProductID: row.ProductID, Name: row.Name, Price: row.Price, Quantity: row.Quantity}
	}
	if err := fillPhotos(db, all); err != nil {
		return err
	}
	items := map[int][]CartItem{}
	restocks := map[int][]Restock{}
	for i, row := range rows {
		items[row.OrderID] = append(items[row.OrderID], all[i])
		restocks[row.OrderID] = append(restocks[row.OrderID], row.Restock)
	}
	for i := range orders {
		order := &orders[i]
		order.CreatedAt = order.CreatedAt.UTC() // the driver returns local time
		for _, at := range []*time.Time{order.ShippedAt, order.DeliveredAt, order.CancelledAt} {
			if at != nil {
				*at = at.UTC()
			}
		}
		order.Items = items[order.ID]
		order.restocks = restocks[order.ID]
		order.Total = fillAmounts(order.Items)
		order.TotalText = formatTL(order.Total)
	}
	return nil
}
