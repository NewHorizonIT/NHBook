package book_test

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/NewHorizonIT/nhbook-api/internal/modules/book"
	"github.com/NewHorizonIT/nhbook-api/internal/shared/config"
	"github.com/NewHorizonIT/nhbook-api/internal/shared/middlewares"
	"github.com/NewHorizonIT/nhbook-api/pkg/auth"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	_ "github.com/lib/pq"
)

const testSecret = "test-secret"

// These tests need a migrated Postgres database, e.g.
// TEST_DATABASE_URL="postgres://root:root@localhost:5433/nhbook_test?sslmode=disable"
func newRouter(t *testing.T) *gin.Engine {
	t.Helper()
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("TEST_DATABASE_URL is not set")
	}
	db, err := sql.Open("postgres", url)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })

	gin.SetMode(gin.TestMode)
	router := gin.New()
	book.NewBookModule(db).RegisterRoutes(router.Group("/"), middlewares.RequireAuth(config.JWTConfig{Secret: testSecret}))
	return router
}

type bookBody struct {
	ID    string `json:"id"`
	Title string `json:"title"`
	Price string `json:"price"`
	Stock int32  `json:"stock"`
}

func call(t *testing.T, router http.Handler, method, path, body string) (int, bookBody) {
	t.Helper()
	token, err := auth.GenerateJWT(auth.AccessToken, uuid.NewString(), middlewares.RoleAdmin, testSecret, time.Minute)
	if err != nil {
		t.Error(err)
	}
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	req.Header.Set("Authorization", "Bearer "+token)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	var res struct {
		Data bookBody `json:"data"`
	}
	if rec.Body.Len() > 0 {
		if err := json.Unmarshal(rec.Body.Bytes(), &res); err != nil {
			t.Errorf("%s %s: %v: %s", method, path, err, rec.Body)
		}
	}
	return rec.Code, res.Data
}

func createBook(t *testing.T, router http.Handler) string {
	t.Helper()
	status, created := call(t, router, http.MethodPost, "/books", `{"title":"Go","price":"12.50","stock":3}`)
	if status != http.StatusCreated || created.Price != "12.50" {
		t.Fatalf("create book = %d %+v, want 201 with price 12.50", status, created)
	}
	t.Cleanup(func() { call(t, router, http.MethodDelete, "/books/"+created.ID, "") })
	return created.ID
}

func TestPriceSurvivesReadsAndUpdates(t *testing.T) {
	router := newRouter(t)
	path := "/books/" + createBook(t, router)

	for range 2 {
		if status, got := call(t, router, http.MethodGet, path, ""); status != http.StatusOK || got.Price != "12.50" {
			t.Fatalf("get = %d %+v, want price 12.50", status, got)
		}
	}
	if status, got := call(t, router, http.MethodPut, path, `{"title":"Go 2"}`); status != http.StatusOK || got.Price != "12.50" {
		t.Fatalf("rename = %d %+v, want price 12.50", status, got)
	}
	if _, got := call(t, router, http.MethodGet, path, ""); got.Title != "Go 2" || got.Price != "12.50" {
		t.Errorf("after rename = %+v", got)
	}
}

func TestInvalidPriceRejected(t *testing.T) {
	router := newRouter(t)
	path := "/books/" + createBook(t, router)

	requests := []struct{ method, path, body string }{
		{http.MethodPost, "/books", `{"title":"Go","price":"0","stock":1}`},
		{http.MethodPost, "/books", `{"title":"Go","stock":1}`},
		{http.MethodPut, path, `{"price":"-1"}`},
		{http.MethodPost, "/books", `{"title":"Go","price":"0.001","stock":1}`},
		{http.MethodPut, path, `{"price":"99999999999"}`},
		{http.MethodPatch, path + "/change-price", `{"price":"-1"}`},
		{http.MethodPatch, path + "/change-price", `{}`},
	}
	for _, r := range requests {
		if status, _ := call(t, router, r.method, r.path, r.body); status != http.StatusBadRequest {
			t.Errorf("%s %s %s = %d, want 400", r.method, r.path, r.body, status)
		}
	}

	if status, got := call(t, router, http.MethodPatch, path+"/change-price", `{"price":"20"}`); status != http.StatusOK || got.Price != "20.00" {
		t.Errorf("valid change = %d %+v, want price 20.00", status, got)
	}
}

func TestStockNeverGoesNegative(t *testing.T) {
	router := newRouter(t)
	path := "/books/" + createBook(t, router)

	if status, _ := call(t, router, http.MethodPatch, path+"/adjust-stock", `{"delta":-4}`); status != http.StatusBadRequest {
		t.Errorf("adjust below zero = %d, want 400", status)
	}

	// Ten concurrent decrements on a stock of 3: exactly three succeed.
	var wg sync.WaitGroup
	statuses := make([]int, 10)
	for i := range statuses {
		wg.Add(1)
		go func() {
			defer wg.Done()
			statuses[i], _ = call(t, router, http.MethodPatch, path+"/adjust-stock", `{"delta":-1}`)
		}()
	}
	wg.Wait()

	ok := 0
	for _, status := range statuses {
		if status == http.StatusOK {
			ok++
		}
	}
	if _, got := call(t, router, http.MethodGet, path, ""); ok != 3 || got.Stock != 0 {
		t.Errorf("%d decrements succeeded, stock = %d; want 3 and 0", ok, got.Stock)
	}
	if status, _ := call(t, router, http.MethodPatch, "/books/00000000-0000-0000-0000-000000000001/adjust-stock", `{"delta":1}`); status != http.StatusNotFound {
		t.Errorf("unknown book = %d, want 404", status)
	}
}

func TestUpdateKeepsConcurrentStockChanges(t *testing.T) {
	router := newRouter(t)
	path := "/books/" + createBook(t, router)
	if status, _ := call(t, router, http.MethodPut, path, `{"stock":100}`); status != http.StatusOK {
		t.Fatalf("set stock = %d", status)
	}

	// Rename the book over and over while its stock goes down.
	stop, renamed := make(chan struct{}), make(chan struct{})
	go func() {
		defer close(renamed)
		for {
			select {
			case <-stop:
				return
			default:
				call(t, router, http.MethodPut, path, `{"title":"Renamed"}`)
			}
		}
	}()
	for range 100 {
		if status, _ := call(t, router, http.MethodPatch, path+"/adjust-stock", `{"delta":-1}`); status != http.StatusOK {
			t.Errorf("adjust = %d, want 200", status)
		}
	}
	close(stop)
	<-renamed

	if _, got := call(t, router, http.MethodGet, path, ""); got.Stock != 0 || got.Title != "Renamed" {
		t.Errorf("got %+v, want stock 0 and title Renamed", got)
	}
}
