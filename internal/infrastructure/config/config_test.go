package config

import (
	"net/netip"
	"testing"
	"time"
)

func aturEnv(t *testing.T, ttl, interval, batch string) {
	t.Helper()
	t.Setenv("ORDER_PAYMENT_TTL", ttl)
	t.Setenv("ORDER_EXPIRY_INTERVAL", interval)
	t.Setenv("ORDER_EXPIRY_BATCH", batch)
	t.Setenv("PORT", "8080")
	t.Setenv("DATABASE_URL", "postgres://localhost:5432/toko_online?sslmode=disable")
}

func TestLoad_NilaiBawawanKedaluwarsa(t *testing.T) {
	aturEnv(t, "", "", "")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load gagal: %v", err)
	}
	if cfg.PaymentTTL != 24*time.Hour {
		t.Errorf("PaymentTTL = %v, ingin 24h", cfg.PaymentTTL)
	}
	if cfg.ExpiryInterval != time.Minute {
		t.Errorf("ExpiryInterval = %v, ingin 1m", cfg.ExpiryInterval)
	}
	if cfg.ExpiryBatch != 100 {
		t.Errorf("ExpiryBatch = %d, ingin 100", cfg.ExpiryBatch)
	}
}

func TestLoad_NilaiDariEnvironment(t *testing.T) {
	aturEnv(t, "2h", "30s", "25")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load gagal: %v", err)
	}
	if cfg.PaymentTTL != 2*time.Hour {
		t.Errorf("PaymentTTL = %v, ingin 2h", cfg.PaymentTTL)
	}
	if cfg.ExpiryInterval != 30*time.Second {
		t.Errorf("ExpiryInterval = %v, ingin 30s", cfg.ExpiryInterval)
	}
	if cfg.ExpiryBatch != 25 {
		t.Errorf("ExpiryBatch = %d, ingin 25", cfg.ExpiryBatch)
	}
}

func TestLoad_NilaiTidakValid(t *testing.T) {
	tests := []struct {
		name                 string
		ttl, interval, batch string
	}{
		{"ttl bukan durasi", "abc", "", ""},
		{"ttl nol", "0s", "", ""},
		{"ttl negatif", "-1h", "", ""},
		{"interval bukan durasi", "", "abc", ""},
		{"interval nol", "", "0s", ""},
		{"batch bukan angka", "", "", "abc"},
		{"batch nol", "", "", "0"},
		{"batch negatif", "", "", "-5"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			aturEnv(t, tt.ttl, tt.interval, tt.batch)

			if _, err := Load(); err == nil {
				t.Error("Load harus gagal untuk nilai tidak valid")
			}
		})
	}
}
func TestLoad_LogBawaan(t *testing.T) {
	aturEnv(t, "", "", "")
	t.Setenv("LOG_LEVEL", "")
	t.Setenv("LOG_FORMAT", "")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load gagal: %v", err)
	}
	if cfg.LogLevel != "info" {
		t.Errorf("LogLevel = %q, ingin info", cfg.LogLevel)
	}
	if cfg.LogFormat != "text" {
		t.Errorf("LogFormat = %q, ingin text", cfg.LogFormat)
	}
}

func TestLoad_LogDariEnvironment(t *testing.T) {
	aturEnv(t, "", "", "")
	t.Setenv("LOG_LEVEL", "debug")
	t.Setenv("LOG_FORMAT", "json")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load gagal: %v", err)
	}
	if cfg.LogLevel != "debug" {
		t.Errorf("LogLevel = %q, ingin debug", cfg.LogLevel)
	}
	if cfg.LogFormat != "json" {
		t.Errorf("LogFormat = %q, ingin json", cfg.LogFormat)
	}
}
func TestLoad_ShutdownBawaan(t *testing.T) {
	aturEnv(t, "", "", "")
	t.Setenv("SHUTDOWN_TIMEOUT", "")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load gagal: %v", err)
	}
	if cfg.ShutdownTimeout != 15*time.Second {
		t.Errorf("ShutdownTimeout = %v, ingin 15s", cfg.ShutdownTimeout)
	}
}

func TestLoad_ShutdownDariEnvironment(t *testing.T) {
	aturEnv(t, "", "", "")
	t.Setenv("SHUTDOWN_TIMEOUT", "30s")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load gagal: %v", err)
	}
	if cfg.ShutdownTimeout != 30*time.Second {
		t.Errorf("ShutdownTimeout = %v, ingin 30s", cfg.ShutdownTimeout)
	}
}

func TestLoad_ShutdownTidakValid(t *testing.T) {
	for _, nilai := range []string{"abc", "0s", "-5s"} {
		t.Run(nilai, func(t *testing.T) {
			aturEnv(t, "", "", "")
			t.Setenv("SHUTDOWN_TIMEOUT", nilai)

			if _, err := Load(); err == nil {
				t.Errorf("Load harus gagal untuk SHUTDOWN_TIMEOUT=%q", nilai)
			}
		})
	}
}

func TestLoad_ProxyTepercayaKosongSecaraBawaan(t *testing.T) {
	aturEnv(t, "", "", "")
	t.Setenv("TRUSTED_PROXIES", "")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load gagal: %v", err)
	}
	if len(cfg.TrustedProxies) != 0 {
		t.Errorf("TrustedProxies = %v, ingin kosong", cfg.TrustedProxies)
	}
}

func TestLoad_ProxyTepercayaDariEnvironment(t *testing.T) {
	aturEnv(t, "", "", "")
	t.Setenv("TRUSTED_PROXIES", " 10.0.0.5/8, 192.168.1.5 ,2001:db8::/32, ::ffff:172.16.0.9 ,")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load gagal: %v", err)
	}

	want := []netip.Prefix{
		netip.MustParsePrefix("10.0.0.0/8"),
		netip.MustParsePrefix("192.168.1.5/32"),
		netip.MustParsePrefix("2001:db8::/32"),
		netip.MustParsePrefix("172.16.0.9/32"),
	}
	if len(cfg.TrustedProxies) != len(want) {
		t.Fatalf("TrustedProxies = %v, ingin %v", cfg.TrustedProxies, want)
	}
	for i := range want {
		if cfg.TrustedProxies[i] != want[i] {
			t.Errorf("TrustedProxies[%d] = %v, ingin %v", i, cfg.TrustedProxies[i], want[i])
		}
	}
}

func TestLoad_ProxyTepercayaTidakValid(t *testing.T) {
	tests := []struct {
		name  string
		nilai string
	}{
		{"bukan alamat IP", "bukan-ip"},
		{"panjang prefix melebihi batas", "10.0.0.0/33"},
		{"prefix IPv4 nol", "0.0.0.0/0"},
		{"prefix IPv6 nol", "::/0"},
		{"prefix IPv4 dalam IPv6", "::ffff:10.0.0.0/104"},
		{"satu entri salah di antara yang benar", "10.0.0.0/8,xyz"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			aturEnv(t, "", "", "")
			t.Setenv("TRUSTED_PROXIES", tt.nilai)

			if _, err := Load(); err == nil {
				t.Errorf("Load seharusnya gagal untuk %q", tt.nilai)
			}
		})
	}
}
