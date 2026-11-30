package middleware

import (
	"net/http"
	"net/netip"
	"strings"
<<<<<<< HEAD
=======

>>>>>>> a9b0a958b2fd73e02b3a52bf6e6c23ce29f8bfef
	"toko-online/internal/adapter/delivery/http/httpx"
)

const headerForwardedFor = "X-Forwarded-For"

func ClientIP(trusted []netip.Prefix, next http.Handler) http.Handler {
	if len(trusted) == 0 {
		return next
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ip := resolveClientIP(r, trusted)
		next.ServeHTTP(w, r.WithContext(httpx.WithClientIP(r.Context(), ip)))
	})
}

func resolveClientIP(r *http.Request, trusted []netip.Prefix) string {
	remote := httpx.RemoteHost(r.RemoteAddr)
	peer, err := netip.ParseAddr(remote)
	if err != nil || !isTrusted(trusted, peer) {
		return remote
	}

	var hops []string
	for _, line := range r.Header.Values(headerForwardedFor) {
		for _, part := range strings.Split(line, ",") {
			hops = append(hops, strings.TrimSpace(part))
		}
	}

	client := remote
	for i := len(hops) - 1; i >= 0; i-- {
		addr, err := netip.ParseAddr(hops[i])
		if err != nil {
			return remote
		}
		client = normalizeAddr(addr).String()
		if !isTrusted(trusted, addr) {
			return client
		}
	}
	return client
}

func normalizeAddr(a netip.Addr) netip.Addr {
	return a.Unmap().WithZone("")
}

func isTrusted(trusted []netip.Prefix, a netip.Addr) bool {
	a = normalizeAddr(a)
	for _, p := range trusted {
		if p.Contains(a) {
			return true
		}
	}
	return false
}
