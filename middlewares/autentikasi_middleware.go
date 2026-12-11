package middlewares

import (
	"context"
	"net/http"
	"strings"

	"motocare-api/utils"
)

type kunciKonteks string

const (
	KunciIDPengguna kunciKonteks = "id_pengguna"
	KunciPeran      kunciKonteks = "peran"
)

// MiddlewareAutentikasi memverifikasi token JWT dari header Authorization
func MiddlewareAutentikasi(berikutnya http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		headerAuth := r.Header.Get("Authorization")
		if headerAuth == "" {
			utils.KirimError(w, http.StatusUnauthorized, "token autentikasi tidak ditemukan")
			return
		}

		// Format header harus "Bearer <token>"
		bagianHeader := strings.SplitN(headerAuth, " ", 2)
		if len(bagianHeader) != 2 || bagianHeader[0] != "Bearer" {
			utils.KirimError(w, http.StatusUnauthorized, "format header Authorization harus Bearer <token>")
			return
		}

		klaim, err := utils.ValidasiTokenJWT(bagianHeader[1])
		if err != nil {
			utils.KirimError(w, http.StatusUnauthorized, "token tidak valid atau sudah kedaluwarsa")
			return
		}

		// Simpan IDPengguna dan Peran ke dalam context agar bisa dibaca oleh handler
		ctx := context.WithValue(r.Context(), KunciIDPengguna, klaim.IDPengguna)
		ctx = context.WithValue(ctx, KunciPeran, klaim.Peran)

		berikutnya.ServeHTTP(w, r.WithContext(ctx))
	})
}

// MiddlewareWajibPeran membatasi akses endpoint hanya untuk peran tertentu
func MiddlewareWajibPeran(peranDiizinkan ...string) func(http.Handler) http.Handler {
	return func(berikutnya http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			peranPengguna, ok := AmbilPeranDariKonteks(r.Context())
			if !ok {
				utils.KirimError(w, http.StatusUnauthorized, "data peran pengguna tidak ditemukan")
				return
			}

			diizinkan := false
			for _, peran := range peranDiizinkan {
				if peranPengguna == peran {
					diizinkan = true
					break
				}
			}

			if !diizinkan {
				utils.KirimError(w, http.StatusForbidden, "anda tidak memiliki hak akses untuk fitur ini")
				return
			}

			berikutnya.ServeHTTP(w, r)
		})
	}
}

// AmbilIDPenggunaDariKonteks mengambil ID pengguna yang sedang login dari context request
func AmbilIDPenggunaDariKonteks(ctx context.Context) (int, bool) {
	idPengguna, ok := ctx.Value(KunciIDPengguna).(int)
	return idPengguna, ok
}

// AmbilPeranDariKonteks mengambil peran pengguna yang sedang login dari context request
func AmbilPeranDariKonteks(ctx context.Context) (string, bool) {
	peran, ok := ctx.Value(KunciPeran).(string)
	return peran, ok
}