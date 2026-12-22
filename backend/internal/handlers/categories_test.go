package handlers

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"sync"
	"testing"

	"vibe-shop/internal/store"
)

func sendCategory(method, id, body string) *httptest.ResponseRecorder {
	return sendAs(adminToken(), method, "/api/categories"+id, body)
}

// createCategory adds a category that is deleted when the test ends.
func createCategory(t *testing.T, name string) store.Category {
	t.Helper()
	rec := sendCategory(http.MethodPost, "", `{"name": "`+name+`"}`)
	if rec.Code != http.StatusCreated {
		t.Fatalf("add %q: status = %d, want %d: %s", name, rec.Code, http.StatusCreated, rec.Body)
	}
	var category store.Category
	if err := json.Unmarshal(rec.Body.Bytes(), &category); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { sendCategory(http.MethodDelete, "/"+strconv.Itoa(category.ID), "") })
	return category
}

// listCategories returns what someone without a token gets.
func listCategories(t *testing.T) string {
	t.Helper()
	rec := httptest.NewRecorder()
	newMux().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/categories", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("list: status = %d, want %d", rec.Code, http.StatusOK)
	}
	return strings.TrimSpace(rec.Body.String())
}

func checkError(t *testing.T, what string, rec *httptest.ResponseRecorder, status int, message string) {
	t.Helper()
	if got := strings.TrimSpace(rec.Body.String()); rec.Code != status || got != message {
		t.Errorf("%s: %d %q, want %d %q", what, rec.Code, got, status, message)
	}
}

func TestCategoriesGETWithoutCategoriesIsAnEmptyList(t *testing.T) {
	dsn := useNewDatabase(t, "no_categories")
	reopen(t, dsn)
	execSQLIn(t, dsn, "TRUNCATE categories CASCADE")
	if got := listCategories(t); got != "[]" {
		t.Errorf("categories = %s, want []", got)
	}
}

func TestCategoryIsAddedRenamedAndDeleted(t *testing.T) {
	before := listCategories(t)
	first := createCategory(t, "  Oyuncak ")
	second := createCategory(t, "Bahçe")
	if first.Name != "Oyuncak" || first.ID < 1 || second.ID <= first.ID {
		t.Fatalf("added %+v and %+v", first, second)
	}
	id := strconv.Itoa(first.ID)

	rec := sendCategory(http.MethodPut, "/"+id, `{"name": "Oyun"}`)
	renamed := `{"id":` + id + `,"name":"Oyun"}`
	if got := strings.TrimSpace(rec.Body.String()); rec.Code != http.StatusOK || got != renamed {
		t.Errorf("rename: %d %s, want 200 %s", rec.Code, got, renamed)
	}
	// By number, not by name, and with nothing but these fields.
	want := `{"id":` + id + `,"name":"Oyun","product_count":0},{"id":` + strconv.Itoa(second.ID) + `,"name":"Bahçe","product_count":0}]`
	if got := listCategories(t); !strings.HasSuffix(got, want) {
		t.Errorf("categories = %s, want them to end with %s", got, want)
	}

	for _, category := range []store.Category{first, second} {
		rec := sendCategory(http.MethodDelete, "/"+strconv.Itoa(category.ID), "")
		if rec.Code != http.StatusNoContent || rec.Body.Len() != 0 {
			t.Errorf("delete: %d %q, want 204 without a body", rec.Code, rec.Body)
		}
	}
	if got := listCategories(t); got != before {
		t.Errorf("after deleting: categories = %s, want %s", got, before)
	}
	if again := createCategory(t, "Oyuncak"); again.ID <= second.ID {
		t.Errorf("the number %d was used again", again.ID)
	}
}

func TestCategoryNameLimits(t *testing.T) {
	createCategory(t, "Ş")
	createCategory(t, strings.Repeat("ğ", 50))
}

func TestCategoryNamesAreUniqueInTurkish(t *testing.T) {
	stationery := createCategory(t, "Kırtasiyeler")
	other := createCategory(t, "Isıtıcı")
	const exists = "a category with this name already exists"
	for _, name := range []string{"Kırtasiyeler", " KIRTASİYELER ", "kırtasiyeler"} {
		checkError(t, "add "+name, sendCategory(http.MethodPost, "", `{"name": "`+name+`"}`), http.StatusConflict, exists)
	}
	before := listCategories(t)
	checkError(t, "rename to a used name", sendCategory(http.MethodPut, "/"+strconv.Itoa(other.ID), `{"name": "KIRTASİYELER"}`), http.StatusConflict, exists)
	if got := listCategories(t); got != before {
		t.Errorf("categories = %s, want %s", got, before)
	}
	// i and ı are different letters.
	createCategory(t, "İsitici")
	// Its own name is not in the way.
	if rec := sendCategory(http.MethodPut, "/"+strconv.Itoa(stationery.ID), `{"name": "KIRTASİYELER"}`); rec.Code != http.StatusOK {
		t.Errorf("change the case of its own name: %d %s", rec.Code, rec.Body)
	}
}

func TestCategoryPOSTAtTheSameTimeAddsOne(t *testing.T) {
	var wg sync.WaitGroup
	codes := make([]int, 10)
	for i := range codes {
		wg.Go(func() { codes[i] = sendCategory(http.MethodPost, "", `{"name": "Yarış"}`).Code })
	}
	wg.Wait()
	count := map[int]int{}
	for _, code := range codes {
		count[code]++
	}
	if count[http.StatusCreated] != 1 || count[http.StatusConflict] != 9 {
		t.Errorf("statuses = %v, want one 201 and nine 409", count)
	}
	execSQL(t, "DELETE FROM categories WHERE name = 'Yarış'")
}

func TestCategoryErrorsChangeNothing(t *testing.T) {
	id := "/" + strconv.Itoa(createCategory(t, "Spor").ID)
	before := listCategories(t)
	const badName = "name must be between 1 and 50 characters, without \\u0000"
	const badJSON = "invalid or too large JSON body"
	for _, body := range []struct{ body, message string }{
		{`{}`, badName},
		{`{"name": "   "}`, badName},
		{`{"name": "` + strings.Repeat("ğ", 51) + `"}`, badName},
		{`{"name": "a\u0000b"}`, badName},
		{`{"name": 5}`, badJSON},
		{`not json`, badJSON},
	} {
		checkError(t, "POST "+body.body, sendCategory(http.MethodPost, "", body.body), http.StatusBadRequest, body.message)
		checkError(t, "PUT "+body.body, sendCategory(http.MethodPut, id, body.body), http.StatusBadRequest, body.message)
	}
	for _, method := range []string{http.MethodPut, http.MethodDelete} {
		checkError(t, method+" abc", sendCategory(method, "/abc", `{"name": "Yeni"}`), http.StatusBadRequest, "invalid id in URL")
		checkError(t, method+" missing", sendCategory(method, "/999999", `{"name": "Yeni"}`), http.StatusNotFound, "category not found")
	}
	if rec := sendCategory(http.MethodGet, id, ""); rec.Code != http.StatusMethodNotAllowed {
		t.Errorf("GET one: status = %d, want %d", rec.Code, http.StatusMethodNotAllowed)
	}
	if got := listCategories(t); got != before {
		t.Errorf("categories = %s, want %s", got, before)
	}
}

func TestCategoryChangesNeedAdmin(t *testing.T) {
	id := "/" + strconv.Itoa(createCategory(t, "Müzik").ID)
	before := listCategories(t)
	for _, change := range []struct{ method, id string }{{http.MethodPost, ""}, {http.MethodPut, id}, {http.MethodDelete, id}} {
		// The body is wrong too: permission is checked first.
		for token, want := range map[string]int{"": http.StatusUnauthorized, "bozuk": http.StatusUnauthorized, tokenFor("a-customer"): http.StatusForbidden} {
			if rec := sendAs(token, change.method, "/api/categories"+change.id, "not json"); rec.Code != want {
				t.Errorf("%s with token %.5q: status = %d, want %d", change.method, token, rec.Code, want)
			}
		}
	}
	if got := listCategories(t); got != before {
		t.Errorf("categories = %s, want %s", got, before)
	}
}

// checkCategory checks what a product answer says about the category.
func checkCategory(t *testing.T, what string, rec *httptest.ResponseRecorder, status int, category *store.Category) {
	t.Helper()
	want := `"category":null`
	if category != nil {
		want = fmt.Sprintf(`"category":{"id":%d,"name":%q}`, category.ID, category.Name)
	}
	if rec.Code != status || !strings.Contains(rec.Body.String(), want) {
		t.Errorf("%s: %d %s, want %d with %s", what, rec.Code, rec.Body, status, want)
	}
}

func TestProductHasACategory(t *testing.T) {
	pens, gifts := createCategory(t, "Kalemler"), createCategory(t, "Hediyeler")
	removeAddedProducts(t)
	body := func(category string) string {
		return `{"name": "Kalem", "price": 1500, "stock": 40` + category + `}`
	}
	in := func(category store.Category) string { return fmt.Sprintf(`, "category_id": %d`, category.ID) }

	checkCategory(t, "add with null", postProduct(body(`, "category_id": null`)), http.StatusCreated, nil)
	rec := postProduct(body(in(pens)))
	checkCategory(t, "add with a category", rec, http.StatusCreated, &pens)
	var product store.Product
	if err := json.Unmarshal(rec.Body.Bytes(), &product); err != nil {
		t.Fatal(err)
	}
	id := strconv.Itoa(product.ID)

	checkCategory(t, "read", sendAs("", http.MethodGet, "/api/products/"+id, ""), http.StatusOK, &pens)
	checkCategory(t, "list", sendAs("", http.MethodGet, "/api/products", ""), http.StatusOK, &pens)
	checkCategory(t, "change without the field", putProduct(id, body("")), http.StatusOK, &pens)
	checkCategory(t, "change", putProduct(id, body(in(gifts))), http.StatusOK, &gifts)
	sendCategory(http.MethodPut, "/"+strconv.Itoa(gifts.ID), `{"name": "Hediyelik"}`)
	gifts.Name = "Hediyelik"
	checkCategory(t, "read after renaming", sendAs("", http.MethodGet, "/api/products/"+id, ""), http.StatusOK, &gifts)
	checkCategory(t, "take out", putProduct(id, body(`, "category_id": null`)), http.StatusOK, nil)
	checkCategory(t, "read after taking out", sendAs("", http.MethodGet, "/api/products/"+id, ""), http.StatusOK, nil)
}

func TestProductWithAMissingCategoryChangesNothing(t *testing.T) {
	const body = `{"name": "Kalem", "price": 1500, "stock": 40, "category_id": 999999}`
	checkError(t, "add", postProduct(body), http.StatusNotFound, "category not found")
	checkError(t, "change", putProduct("2", body), http.StatusNotFound, "category not found")
	checkError(t, "change a missing product", putProduct("999999", body), http.StatusNotFound, "product not found")
	checkProductsUnchanged(t)
}

func TestCategoryWithProductsIsNotDeleted(t *testing.T) {
	category := createCategory(t, "Kalemler")
	id := "/" + strconv.Itoa(category.ID)
	removeAddedProducts(t)
	product := createProduct(t, fmt.Sprintf(`{"name": "Kalem", "price": 1500, "stock": 0, "category_id": %d}`, category.ID))

	checkError(t, "delete", sendCategory(http.MethodDelete, id, ""), http.StatusConflict, "category still has products")
	checkCategory(t, "read", sendAs("", http.MethodGet, fmt.Sprintf("/api/products/%d", product.ID), ""), http.StatusOK, &category)

	sendProduct(http.MethodDelete, strconv.Itoa(product.ID))
	if rec := sendCategory(http.MethodDelete, id, ""); rec.Code != http.StatusNoContent {
		t.Errorf("delete after its product: %d %s, want 204", rec.Code, rec.Body)
	}
}

func TestCategoryDELETEAtTheSameTimeAsItsFirstProduct(t *testing.T) {
	removeAddedProducts(t)
	moved := createProduct(t, `{"name": "Defter", "price": 1500, "stock": 1}`)
	for i := range 30 {
		category := createCategory(t, fmt.Sprintf("Kısa ömürlü %d", i))
		var wg sync.WaitGroup
		var added, changed, deleted int
		body := fmt.Sprintf(`{"name": "Kalem", "price": 1500, "stock": 1, "category_id": %d}`, category.ID)
		wg.Go(func() { added = postProduct(body).Code })
		wg.Go(func() { changed = putProduct(strconv.Itoa(moved.ID), body).Code })
		wg.Go(func() { deleted = sendCategory(http.MethodDelete, "/"+strconv.Itoa(category.ID), "").Code })
		wg.Wait()
		switch {
		case deleted == http.StatusNoContent && added == http.StatusNotFound && changed == http.StatusNotFound:
		case deleted == http.StatusConflict && (added == http.StatusCreated || changed == http.StatusOK):
		default:
			t.Errorf("round %d: add %d, change %d, delete %d", i, added, changed, deleted)
		}
	}
}
