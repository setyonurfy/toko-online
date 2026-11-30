package middleware

import (
	"net/http"
	"net/http/httptest"
	"net/netip"
	"testing"

	"toko-online/internal/adapter/delivery/http/httpx"
)

func daftarPrefix(daftar ...string) []netip.Prefix {
	hasil := make([]netip.Prefix, 0, len(daftar))
	for _, s := range daftar {
		hasil = append(hasil, netip.MustParsePrefix(s))
	}
	return hasil
}

func TestResolveClientIP(t *testing.T) {
	proxy := []string{"10.0.0.0/8", "172.16.0.0/12"}

	tests := []struct {
		name       string
		trusted    []string
		remoteAddr string
		xff        []string
		want       string
	}{
		{"peer tidak tepercaya, header diabaikan", proxy, "203.0.113.9:5555", []string{"1.1.1.1"}, "203.0.113.9"},
		{"peer tepercaya tanpa header", proxy, "10.0.0.2:4000", nil, "10.0.0.2"},
		{"satu hop", proxy, "10.0.0.2:4000", []string{"198.51.100.7"}, "198.51.100.7"},
		{"pemalsuan di sisi kiri diabaikan", proxy, "10.0.0.2:4000", []string{"6.6.6.6, 198.51.100.7"}, "198.51.100.7"},
		{"rantai proxy tepercaya dilewati", proxy, "10.0.0.2:4000", []string{"198.51.100.7, 10.1.1.1, 172.16.5.5"}, "198.51.100.7"},
		{"beberapa baris header digabung berurutan", proxy, "10.0.0.2:4000", []string{"6.6.6.6", "198.51.100.7, 10.1.1.1"}, "198.51.100.7"},
		{"semua hop tepercaya memakai yang paling kiri", proxy, "10.0.0.2:4000", []string{"10.9.9.9, 10.1.1.1"}, "10.9.9.9"},
		{"entri tidak valid kembali ke alamat peer", proxy, "10.0.0.2:4000", []string{"198.51.100.7, bukan-ip"}, "10.0.0.2"},
		{"klien IPv6", proxy, "10.0.0.2:4000", []string{"2001:db8::1"}, "2001:db8::1"},
		{"IPv4 dalam IPv6 dinormalkan", proxy, "10.0.0.2:4000", []string{"::ffff:198.51.100.7"}, "198.51.100.7"},
		{"alamat peer tanpa port", proxy, "10.0.0.2", []string{"198.51.100.7"}, "198.51.100.7"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/", nil)
			req.RemoteAddr = tt.remoteAddr
			for _, v := range tt.xff {
				req.Header.Add("X-Forwarded-For", v)
			}

			got := resolveClientIP(req, daftarPrefix(tt.trusted...))
			if got != tt.want {
				t.Errorf("resolveClientIP = %q, ingin %q", got, tt.want)
			}
		})
	}
}

func TestClientIP_Middleware(t *testing.T) {
	var dilihat string
	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		dilihat = httpx.ClientIP(r)
	})

	kirim := func(h http.Handler) {
		req := httptest.NewRequest(http.MethodGet, "/", nil)
		req.RemoteAddr = "10.0.0.2:4000"
		req.Header.Set("X-Forwarded-For", "198.51.100.7")
		h.ServeHTTP(httptest.NewRecorder(), req)
	}

	kirim(ClientIP(nil, next))
	if dilihat != "10.0.0.2" {
		t.Errorf("tanpa proxy tepercaya: ClientIP = %q, ingin %q", dilihat, "10.0.0.2")
	}

	kirim(ClientIP(daftarPrefix("10.0.0.0/8"), next))
	if dilihat != "198.51.100.7" {
		t.Errorf("dengan proxy tepercaya: ClientIP = %q, ingin %q", dilihat, "198.51.100.7")
	}
}
