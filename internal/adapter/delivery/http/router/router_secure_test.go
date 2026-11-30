package router

import (
	"net/http"
	"testing"

	"toko-online/internal/adapter/delivery/http/auth"
	"toko-online/internal/adapter/delivery/http/middleware"
	"toko-online/internal/adapter/delivery/http/order"
	"toko-online/internal/adapter/delivery/http/product"
)

type produkPanik struct {
	product.ProductService
}

func TestRouter_HeaderKeamanan(t *testing.T) {
	router := newTestRouter(&fakeAuth{}, &fakeProducts{}, fakeParser{})

	for _, path := range []string{"/health", "/tidak-ada"} {
		rec := panggil(router, http.MethodGet, path, "")
		if got := rec.Header().Get("X-Content-Type-Options"); got != "nosniff" {
			t.Errorf("%s: X-Content-Type-Options = %q, ingin nosniff", path, got)
		}
		if got := rec.Header().Get("Cache-Control"); got != "no-store" {
			t.Errorf("%s: Cache-Control = %q, ingin no-store", path, got)
		}
	}
}

func TestRouter_PanicHandlerMenjadi500(t *testing.T) {
	svc := &fakeAuth{}
	router := NewRouter(Dependencies{
		Auth:          auth.NewAuthHandler(svc, middleware.NewRateLimiter(6000, 1000)),
		Products:      product.NewProductHandler(produkPanik{}),
		Orders:        order.NewOrderHandler(&fakeOrders{}),
		Tokens:        fakeParserMap{},
		Users:         svc,
		AuthLimiter:   middleware.NewRateLimiter(6000, 1000),
		ReadLimiter:   middleware.NewRateLimiter(6000, 1000),
		ActionLimiter: middleware.NewRateLimiter(6000, 1000),
		AdminLimiter:  middleware.NewRateLimiter(6000, 1000),
	})

	rec := panggil(router, http.MethodGet, "/products", "")
	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, ingin 500", rec.Code)
	}
	if got := rec.Header().Get("X-Content-Type-Options"); got != "nosniff" {
		t.Errorf("X-Content-Type-Options = %q, ingin nosniff", got)
	}
}
