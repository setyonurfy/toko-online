package router

import (
	"net/http"
	"net/http/httptest"
	"net/netip"
	"strings"
	"testing"

	"toko-online/internal/adapter/delivery/http/auth"
	"toko-online/internal/adapter/delivery/http/middleware"
	"toko-online/internal/adapter/delivery/http/order"
	"toko-online/internal/adapter/delivery/http/product"
	"toko-online/internal/domain"
)

func routerBatasIP(proxies []netip.Prefix) http.Handler {
	svc := &fakeAuth{user: &domain.User{ID: 1, Role: domain.RoleCustomer}}
	d := Dependencies{
		Auth:          auth.NewAuthHandler(svc, middleware.NewRateLimiter(6000, 1000)),
		Products:      product.NewProductHandler(&fakeProducts{}),
		Orders:        order.NewOrderHandler(&fakeOrders{}),
		Tokens:        fakeParserMap{},
		Users:         svc,
		AuthLimiter:   middleware.NewRateLimiter(1, 1),
		ReadLimiter:   middleware.NewRateLimiter(6000, 1000),
		ActionLimiter: middleware.NewRateLimiter(6000, 1000),
		AdminLimiter:  middleware.NewRateLimiter(6000, 1000),
	}
	d.TrustedProxies = proxies
	return NewRouter(d)
}

func kirimLogin(router http.Handler, remoteAddr, forwardedFor string) int {
	body := strings.NewReader(`{"email":"a@mail.com","password":"rahasia123"}`)
	req := httptest.NewRequest(http.MethodPost, "/auth/login", body)
	req.RemoteAddr = remoteAddr
	if forwardedFor != "" {
		req.Header.Set("X-Forwarded-For", forwardedFor)
	}
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	return rec.Code
}

func TestRouter_BatasIP_ProxyTepercaya(t *testing.T) {
	proxies := []netip.Prefix{netip.MustParsePrefix("10.0.0.0/8")}

	t.Run("tanpa daftar proxy semua klien dihitung sebagai alamat proxy", func(t *testing.T) {
		router := routerBatasIP(nil)
		if got := kirimLogin(router, "10.0.0.2:4000", "198.51.100.1"); got != http.StatusOK {
			t.Fatalf("permintaan pertama: status = %d, ingin 200", got)
		}
		if got := kirimLogin(router, "10.0.0.2:4000", "198.51.100.2"); got != http.StatusTooManyRequests {
			t.Errorf("klien lain di balik proxy yang sama: status = %d, ingin 429", got)
		}
	})

	t.Run("proxy tepercaya membedakan klien", func(t *testing.T) {
		router := routerBatasIP(proxies)
		if got := kirimLogin(router, "10.0.0.2:4000", "198.51.100.1"); got != http.StatusOK {
			t.Fatalf("klien pertama: status = %d, ingin 200", got)
		}
		if got := kirimLogin(router, "10.0.0.2:4000", "198.51.100.1"); got != http.StatusTooManyRequests {
			t.Errorf("klien pertama lagi: status = %d, ingin 429", got)
		}
		if got := kirimLogin(router, "10.0.0.2:4000", "198.51.100.2"); got != http.StatusOK {
			t.Errorf("klien kedua: status = %d, ingin 200", got)
		}
	})

	t.Run("alamat tidak tepercaya tidak bisa memalsukan header", func(t *testing.T) {
		router := routerBatasIP(proxies)
		if got := kirimLogin(router, "203.0.113.9:4000", "198.51.100.1"); got != http.StatusOK {
			t.Fatalf("permintaan pertama: status = %d, ingin 200", got)
		}
		if got := kirimLogin(router, "203.0.113.9:4000", "198.51.100.2"); got != http.StatusTooManyRequests {
			t.Errorf("header palsu dari alamat tidak tepercaya: status = %d, ingin 429", got)
		}
	})
}
