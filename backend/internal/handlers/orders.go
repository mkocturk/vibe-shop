package handlers

import (
	"fmt"
	"net/http"
	"regexp"
	"slices"
	"strings"
	"unicode/utf8"

	"vibe-shop/internal/store"
)

// CreateOrder turns the user's cart into an order for the delivery in the body, and empties the cart.
func CreateOrder(w http.ResponseWriter, r *http.Request, user store.User) {
	delivery, ok := readDelivery(w, r)
	if !ok {
		return
	}
	order, err := store.CreateOrder(user.ID, delivery)
	respond(w, http.StatusCreated, order, err)
}

var phonePattern = regexp.MustCompile(`^\+?[0-9]{10,15}$`)

// readDelivery reads the delivery details from the body. It writes a 400 response and returns false when they are invalid.
func readDelivery(w http.ResponseWriter, r *http.Request) (delivery store.Delivery, ok bool) {
	var body struct {
		Delivery store.Delivery `json:"delivery"`
	}
	if !readJSON(w, r, &body) {
		return delivery, false
	}
	delivery = body.Delivery
	for _, field := range []struct {
		name      string
		text      *string
		maxLength int
	}{
		{"name", &delivery.Name, store.MaxDeliveryNameLength},
		{"city", &delivery.City, store.MaxPlaceLength},
		{"district", &delivery.District, store.MaxPlaceLength},
		{"address", &delivery.Address, store.MaxAddressLength},
	} {
		if *field.text, ok = checkText(w, field.name, *field.text, field.maxLength); !ok {
			return delivery, false
		}
	}
	delivery.Phone = strings.Join(strings.Fields(delivery.Phone), "")
	if !phonePattern.MatchString(delivery.Phone) {
		http.Error(w, "phone must be 10 to 15 digits, with an optional + in front", http.StatusBadRequest)
		return delivery, false
	}
	return delivery, true
}

// ListOrders returns the user's own orders, newest first. An admin too sees only their own here.
func ListOrders(w http.ResponseWriter, r *http.Request, user store.User) {
	orders, err := store.OrdersOf(user.ID)
	respond(w, http.StatusOK, orders, err)
}

// GetOrder returns the order whose id is in the URL to its owner or an admin. For others it does not exist.
func GetOrder(w http.ResponseWriter, r *http.Request, user store.User) {
	orderID, ok := readPathID(w, r, "id")
	if !ok {
		return
	}
	order, err := store.OrderByID(orderID)
	if err == nil && order.UserID != user.ID && !user.IsAdmin {
		err = store.ErrOrderNotFound
	}
	respond(w, http.StatusOK, order, err)
}

// CancelOrder cancels the order whose id is in the URL for its owner. An admin too is a customer here.
func CancelOrder(w http.ResponseWriter, r *http.Request, user store.User) {
	id, ok := readPathID(w, r, "id")
	if !ok {
		return
	}
	var body struct {
		Reason *string `json:"reason"`
		Note   *string `json:"note"`
	}
	if !readJSON(w, r, &body) {
		return
	}
	note, ok := checkReason(w, body.Reason, body.Note, "changed_mind", "wrong_product", "wrong_address", reasonOther)
	if !ok {
		return
	}
	order, err := store.CancelOwnOrder(user.ID, id, body.Reason, note)
	respond(w, http.StatusOK, order, err)
}

// reasonOther is the only reason that can have a note.
const reasonOther = "other"

// checkReason checks a reason, which may be nil, and its note. It returns the note without the spaces around it,
// nil when nothing is left. It writes a 400 response and returns false when they are invalid.
func checkReason(w http.ResponseWriter, reason, note *string, reasons ...string) (*string, bool) {
	if reason != nil && !slices.Contains(reasons, *reason) {
		http.Error(w, "reason must be one of "+strings.Join(reasons, ", "), http.StatusBadRequest)
		return nil, false
	}
	if note == nil || strings.TrimSpace(*note) == "" {
		return nil, true
	}
	text := strings.TrimSpace(*note)
	if utf8.RuneCountInString(text) > store.MaxNoteLength || strings.Contains(text, "\x00") {
		http.Error(w, fmt.Sprintf("note must be at most %d characters, without \\u0000", store.MaxNoteLength), http.StatusBadRequest)
		return nil, false
	}
	if reason == nil || *reason != reasonOther {
		http.Error(w, "note is only allowed with the reason "+reasonOther, http.StatusBadRequest)
		return nil, false
	}
	return &text, true
}

// ListAllOrders returns one page of the orders of everyone, only those with the status in the URL if there is one.
func ListAllOrders(w http.ResponseWriter, r *http.Request, _ store.User) {
	query := r.URL.Query()
	status := query.Get("status")
	if query.Has("status") && !store.IsStatus(status) && status != store.StatusCancelled {
		http.Error(w, "status must be received, shipped, delivered or cancelled", http.StatusBadRequest)
		return
	}
	page, ok := readQueryNumber(w, r, "page")
	if !ok {
		return
	}
	if page == nil {
		page = new(1)
	}
	list, err := store.AllOrders(status, *page)
	respond(w, http.StatusOK, list, err)
}

// SetOrderStatus gives the order whose id is in the URL another status. Any status may follow any other,
// but a cancelled order stays cancelled.
func SetOrderStatus(w http.ResponseWriter, r *http.Request, _ store.User) {
	id, ok := readPathID(w, r, "id")
	if !ok {
		return
	}
	var body struct {
		Status string `json:"status"`
	}
	if !readJSON(w, r, &body) {
		return
	}
	if !store.IsStatus(body.Status) {
		http.Error(w, "status must be received, shipped or delivered", http.StatusBadRequest)
		return
	}
	order, err := store.SetOrderStatus(id, body.Status)
	respond(w, http.StatusOK, order, err)
}

// CancelAnyOrder cancels the order whose id is in the URL for an admin. The body says for each product
// how many go back to the stock, and why the others do not.
func CancelAnyOrder(w http.ResponseWriter, r *http.Request, _ store.User) {
	id, ok := readPathID(w, r, "id")
	if !ok {
		return
	}
	var body struct {
		Items []store.RestockItem `json:"items"`
	}
	if !readJSON(w, r, &body) {
		return
	}
	for i := range body.Items {
		item := &body.Items[i]
		if item.Note, ok = checkReason(w, item.Reason, item.Note, "damaged", "missing", "used", reasonOther); !ok {
			return
		}
		if item.Reason != nil && *item.Reason == reasonOther && item.Note == nil {
			http.Error(w, "note is required with the reason "+reasonOther, http.StatusBadRequest)
			return
		}
	}
	order, err := store.CancelAnyOrder(id, body.Items)
	respond(w, http.StatusOK, order, err)
}
