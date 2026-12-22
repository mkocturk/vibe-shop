package handlers

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"slices"
	"strings"
	"testing"

	"vibe-shop/internal/store"
)

// listJSON is the answer of GET /api/products. The items are only counted on by their numbers.
type listJSON struct {
	Items     []struct{ ID int }
	Total     int
	Page      int
	PageCount int `json:"page_count"`
}

// getList asks for products without a token; query is what comes after the ?.
func getList(query string) *httptest.ResponseRecorder {
	return sendAs("", http.MethodGet, "/api/products?"+query, "")
}

func readList(t *testing.T, query string) listJSON {
	t.Helper()
	rec := getList(query)
	var list listJSON
	if rec.Code != http.StatusOK || json.Unmarshal(rec.Body.Bytes(), &list) != nil {
		t.Fatalf("?%s: %d %.200s, want 200 with a page", query, rec.Code, rec.Body)
	}
	return list
}

// addProducts adds n products named "Kalem 1", "Kalem 2"... and returns their numbers.
func addProducts(t *testing.T, n int, category *store.Category) []int {
	t.Helper()
	categoryID := "null"
	if category != nil {
		categoryID = fmt.Sprint(category.ID)
	}
	ids := make([]int, n)
	for i := range ids {
		ids[i] = createProduct(t, fmt.Sprintf(`{"name": "Kalem %d", "price": 1500, "stock": 0, "category_id": %s}`, i+1, categoryID)).ID
	}
	return ids
}

func TestProductListPages(t *testing.T) {
	pens := createCategory(t, "Kalemler")
	removeAddedProducts(t)
	var ids []int
	for _, tt := range []struct{ count, pages, last int }{{0, 0, 0}, {1, 1, 1}, {12, 1, 12}, {13, 2, 1}, {24, 2, 12}, {25, 3, 1}} {
		ids = append(ids, addProducts(t, tt.count-len(ids), &pens)...)
		query := fmt.Sprintf("category_id=%d", pens.ID)

		var got []int
		for page := 1; page <= tt.pages; page++ {
			list := readList(t, fmt.Sprintf("%s&page=%d", query, page))
			want := 12
			if page == tt.pages {
				want = tt.last
			}
			if len(list.Items) != want || list.Total != tt.count || list.Page != page || list.PageCount != tt.pages {
				t.Errorf("%d products, page %d: %d items, %+v", tt.count, page, len(list.Items), list)
			}
			for _, item := range list.Items {
				got = append(got, item.ID)
			}
		}
		// All of them, each once, the newest first.
		for i, id := range got {
			if len(got) != len(ids) || id != ids[len(ids)-1-i] {
				t.Fatalf("%d products: the pages have %v, want %v from the end", tt.count, got, ids)
			}
		}

		for _, page := range []string{fmt.Sprint(tt.pages + 1), "9223372036854775807"} {
			want := fmt.Sprintf(`{"items":[],"total":%d,"page":%s,"page_count":%d}`+"\n", tt.count, page, tt.pages)
			if rec := getList(query + "&page=" + page); rec.Code != http.StatusOK || rec.Body.String() != want {
				t.Errorf("%d products, page %s: %d %s, want 200 %s", tt.count, page, rec.Code, rec.Body, want)
			}
		}
	}

	// Without a category the samples count too, and without a page it is the first one.
	if list := readList(t, ""); list.Total != 28 || list.Page != 1 || list.PageCount != 3 || list.Items[0].ID != ids[24] {
		t.Errorf("without parameters: %+v", list)
	}
}

func TestProductListErrors(t *testing.T) {
	const badPage, badCategory = "page must be a whole number, at least 1", "category_id must be a whole number, at least 1"
	for query, message := range map[string]string{
		"page=0": badPage, "page=-1": badPage, "page=abc": badPage, "page=1.5": badPage, "page=": badPage, "page=9223372036854775808": badPage,
		"category_id=0": badCategory, "category_id=-1": badCategory, "category_id=abc": badCategory, "category_id=": badCategory,
		"category_id=999999&page=0": badPage, // 400 comes before 404
	} {
		checkError(t, query, getList(query), http.StatusBadRequest, message)
	}
	checkError(t, "missing category", getList("category_id=999999"), http.StatusNotFound, "category not found")
	checkError(t, "missing category, late page", getList("category_id=999999&page=99"), http.StatusNotFound, "category not found")
}

func TestProductListShowsStockOnlyToAdmin(t *testing.T) {
	const query = "/api/products?category_id=2&page=1"
	if rec := sendAs(adminToken(), http.MethodGet, query, ""); !strings.Contains(rec.Body.String(), `"stock":100`) {
		t.Errorf("admin: %s has no stock count", rec.Body)
	}
	if rec := sendAs(tokenFor("a-customer"), http.MethodGet, query, ""); rec.Code != http.StatusOK || strings.Contains(rec.Body.String(), `"stock"`) {
		t.Errorf("customer: %d %s, want no stock count", rec.Code, rec.Body)
	}
}

func TestCategoriesCountTheirProducts(t *testing.T) {
	pens, empty := createCategory(t, "Kalemler"), createCategory(t, "Boş")
	removeAddedProducts(t)
	addProducts(t, 2, &pens) // sold out, they count too
	addProducts(t, 1, nil)
	want := fmt.Sprintf(`{"id":%d,"name":"Kalemler","product_count":2},{"id":%d,"name":"Boş","product_count":0}]`, pens.ID, empty.ID)
	if got := listCategories(t); !strings.HasSuffix(got, want) {
		t.Errorf("categories = %s, want them to end with %s", got, want)
	}
}

func TestProductListSearch(t *testing.T) {
	category := createCategory(t, "Kalemler")
	removeAddedProducts(t)
	add := func(name, categoryID string) int {
		return createProduct(t, fmt.Sprintf(`{"name": %q, "price": 1500, "stock": 0, "category_id": %s}`, name, categoryID)).ID
	}
	pen := add("Dolma Kalem", "null")
	inkPen := add("Çini Mürekkebi IŞIK", fmt.Sprint(category.ID))
	percent := add("%50 yün_çorap", "null")
	hat := add("Kâğıt ŞAPKA İĞNESİ", "null")

	for q, want := range map[string][]int{
		"tisort": {1}, "TİŞÖRT": {1}, "TISORT": {1}, "şör": {1}, "  Tişört  ": {1},
		"kalem": {pen}, "dolma kalem": {pen}, "kalem dolma": {},
		"cini": {inkPen}, "ısık": {inkPen}, "IŞIK": {inkPen}, "murekkebi": {inkPen},
		"%": {percent}, "_": {percent}, "%50": {percent}, "yun_corap": {percent}, "n%c": {}, `\`: {}, "'": {},
		"kagit": {hat}, "şapka": {hat}, "igne": {hat}, "İĞNE": {hat},
		"k": {hat, inkPen, pen, 2}, "": {hat, percent, inkPen, pen, 3, 2, 1}, "   ": {hat, percent, inkPen, pen, 3, 2, 1},
		"yok böyle": {}, strings.Repeat("ş", 100): {},
	} {
		list := readList(t, "q="+url.QueryEscape(q))
		got := []int{}
		for _, item := range list.Items {
			got = append(got, item.ID)
		}
		if !slices.Equal(got, want) || list.Total != len(want) {
			t.Errorf("%q: products %v, total %d, want %v", q, got, list.Total, want)
		}
	}

	// Together with a category.
	if list := readList(t, fmt.Sprintf("q=k&category_id=%d", category.ID)); list.Total != 1 || list.Items[0].ID != inkPen {
		t.Errorf("in a category: %+v, want only %d", list, inkPen)
	}
	// A new name is found, the old one is not.
	putProduct(fmt.Sprint(pen), `{"name": "Fırça", "price": 1500, "stock": 0}`)
	if list := readList(t, "q=firca"); list.Total != 1 || readList(t, "q=dolma").Total != 0 {
		t.Errorf("after renaming: %+v", list)
	}
}

func TestProductListSearchHasPages(t *testing.T) {
	removeAddedProducts(t)
	ids := addProducts(t, 13, nil)
	addProduct := createProduct(t, `{"name": "Silgi", "price": 1500, "stock": 0}`)
	list := readList(t, "q=KALEM&page=2")
	if list.Total != 13 || list.PageCount != 2 || len(list.Items) != 1 || list.Items[0].ID != ids[0] {
		t.Errorf("page 2 without product %d: %+v", addProduct.ID, list)
	}
}

func TestProductListSearchErrors(t *testing.T) {
	const message = "q must be at most 100 characters, without \\u0000"
	checkError(t, "101 characters", getList("q="+url.QueryEscape(strings.Repeat("ş", 101))), http.StatusBadRequest, message)
	checkError(t, "a zero byte", getList("q=a%00b"), http.StatusBadRequest, message)
	checkError(t, "not UTF-8", getList("q=%ff"), http.StatusBadRequest, message)
	checkError(t, "before the category", getList("q=%00&category_id=999999"), http.StatusBadRequest, message)
}

func TestProductListFindsProductsFromV11(t *testing.T) {
	dsn := useNewDatabase(t, "from_v11")
	reopen(t, dsn)
	execSQLIn(t, dsn, "INSERT INTO products (name, price, stock) VALUES ('Eski Çanta', 500, 1)") // as V11 stored it
	reopen(t, dsn)
	if list := readList(t, "q=canta"); list.Total != 1 {
		t.Errorf("list = %+v, want the old product", list)
	}
}
