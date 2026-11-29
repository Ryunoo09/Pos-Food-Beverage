package middleware

import (
	"net/http"
	"strings"

	"github.com/ryunoo09/pos-food-beverage/backend/internal/auth"
	"github.com/ryunoo09/pos-food-beverage/backend/internal/httpx"
)

// AuthRequired memverifikasi Bearer token lalu memuat role & permission
// terbaru dari DB (bukan dari token) agar perubahan hak akses langsung berlaku.
// Query permission per request diterima untuk MVP; tambahkan cache TTL 60s bila
// profiling menunjukkan beban DB.
//
// Token dari header Authorization. Query param ?token= hanya untuk SSE
// (EventSource tidak bisa set header) dan hanya menerima token ber-scope "sse",
// supaya access token penuh tidak masuk URL yang tercatat di log.
func AuthRequired(svc *auth.Service, secret string) func(http.Handler) http.Handler {
	return authWithScope(svc, secret, false)
}

// SSEAuthRequired sama seperti AuthRequired, tetapi juga menerima token SSE
// berumur pendek. Token SSE ditolak AuthRequired agar tidak bisa dipakai untuk
// endpoint lain.
func SSEAuthRequired(svc *auth.Service, secret string) func(http.Handler) http.Handler {
	return authWithScope(svc, secret, true)
}

func authWithScope(svc *auth.Service, secret string, allowSSE bool) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			ctx := r.Context()
			requestID := httpx.RequestIDFrom(ctx)

			// Header Authorization utama. Query param hanya untuk SSE.
			raw, fromHeader := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
			fromQuery := false
			if !fromHeader || raw == "" {
				if !allowSSE {
					httpx.WriteError(w, httpx.NewError(http.StatusUnauthorized, "AUTH_TOKEN_MISSING",
						"Token akses tidak ditemukan."), requestID)
					return
				}
				raw = r.URL.Query().Get("token")
				fromQuery = true
			}
			if raw == "" {
				httpx.WriteError(w, httpx.NewError(http.StatusUnauthorized, "AUTH_TOKEN_MISSING",
					"Token akses tidak ditemukan."), requestID)
				return
			}

			claims, err := auth.ParseAccessToken(secret, raw)
			if err != nil {
				httpx.WriteError(w, httpx.NewError(http.StatusUnauthorized, "AUTH_TOKEN_EXPIRED",
					"Sesi sudah berakhir. Silakan login ulang."), requestID)
				return
			}
			if claims.Scope == "sse" && !allowSSE {
				httpx.WriteError(w, httpx.NewError(http.StatusUnauthorized, "AUTH_TOKEN_EXPIRED",
					"Sesi sudah berakhir. Silakan login ulang."), requestID)
				return
			}
			if claims.Scope != "" && claims.Scope != "sse" {
				httpx.WriteError(w, httpx.NewError(http.StatusUnauthorized, "AUTH_TOKEN_EXPIRED",
					"Sesi sudah berakhir. Silakan login ulang."), requestID)
				return
			}
			// Token lewat query wajib token SSE berumur pendek, bukan access token.
			if fromQuery && claims.Scope != "sse" {
				httpx.WriteError(w, httpx.NewError(http.StatusUnauthorized, "AUTH_TOKEN_EXPIRED",
					"Sesi sudah berakhir. Silakan login ulang."), requestID)
				return
			}

			actor, err := svc.LoadActor(ctx, claims.Subject, claims.BusinessID, requestID,
				httpx.ClientIP(r), r.UserAgent())
			if err != nil {
				httpx.WriteError(w, err, requestID)
				return
			}

			perms, err := svc.Permissions(ctx, claims.Subject)
			if err != nil {
				httpx.WriteError(w, err, requestID)
				return
			}
			actor.Permissions = perms

			next.ServeHTTP(w, r.WithContext(auth.WithActor(ctx, actor)))
		})
	}
}

// PermissionRequired menolak request bila salah satu permission tidak dimiliki.
// Prinsip: cek permission, bukan nama role. Default deny.
func PermissionRequired(perms ...string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			actor, ok := auth.ActorFrom(r.Context())
			if !ok {
				httpx.WriteError(w, httpx.NewError(http.StatusUnauthorized, "AUTH_TOKEN_MISSING",
					"Token akses tidak ditemukan."), httpx.RequestIDFrom(r.Context()))
				return
			}

			owned := make(map[string]struct{}, len(actor.Permissions))
			for _, p := range actor.Permissions {
				owned[p] = struct{}{}
			}
			for _, want := range perms {
				if _, has := owned[want]; !has {
					httpx.WriteError(w, httpx.NewError(http.StatusForbidden, "FORBIDDEN",
						"Anda tidak memiliki akses untuk aksi ini."), httpx.RequestIDFrom(r.Context()))
					return
				}
			}

			next.ServeHTTP(w, r)
		})
	}
}
