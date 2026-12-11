package handlers

import (
	"encoding/json"
	"net/http"

	"motocare-api/middlewares"
	"motocare-api/models"
	"motocare-api/services"
	"motocare-api/utils"
)

// HandlerAutentikasi menangani endpoint HTTP untuk autentikasi dan manajemen pengguna
type HandlerAutentikasi struct {
	serviceAuth *services.ServiceAutentikasi
}

// BuatHandlerAutentikasi membuat instance baru HandlerAutentikasi
func BuatHandlerAutentikasi(serviceAuth *services.ServiceAutentikasi) *HandlerAutentikasi {
	return &HandlerAutentikasi{serviceAuth: serviceAuth}
}

// DaftarCustomer menangani POST /api/auth/register
func (h *HandlerAutentikasi) DaftarCustomer(w http.ResponseWriter, r *http.Request) {
	var req models.RequestDaftar
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		utils.KirimError(w, http.StatusBadRequest, "format JSON tidak valid")
		return
	}

	pengguna, err := h.serviceAuth.DaftarCustomer(req)
	if err != nil {
		utils.KirimError(w, http.StatusBadRequest, err.Error())
		return
	}

	utils.KirimSukses(w, http.StatusCreated, "registrasi akun berhasil", pengguna)
}

// MasukAkun menangani POST /api/auth/login
func (h *HandlerAutentikasi) MasukAkun(w http.ResponseWriter, r *http.Request) {
	var req models.RequestMasuk
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		utils.KirimError(w, http.StatusBadRequest, "format JSON tidak valid")
		return
	}

	hasilLogin, err := h.serviceAuth.MasukAkun(req)
	if err != nil {
		utils.KirimError(w, http.StatusUnauthorized, err.Error())
		return
	}

	utils.KirimSukses(w, http.StatusOK, "login berhasil", hasilLogin)
}

// AmbilProfil menangani GET /api/pengguna/profil
func (h *HandlerAutentikasi) AmbilProfil(w http.ResponseWriter, r *http.Request) {
	idPengguna, ok := middlewares.AmbilIDPenggunaDariKonteks(r.Context())
	if !ok {
		utils.KirimError(w, http.StatusUnauthorized, "sesi pengguna tidak valid")
		return
	}

	pengguna, err := h.serviceAuth.AmbilProfil(idPengguna)
	if err != nil {
		utils.KirimError(w, http.StatusNotFound, err.Error())
		return
	}

	utils.KirimSukses(w, http.StatusOK, "profil pengguna berhasil diambil", pengguna)
}

// TambahStaf menangani POST /api/pengguna/staf (khusus Kasir)
func (h *HandlerAutentikasi) TambahStaf(w http.ResponseWriter, r *http.Request) {
	var req models.RequestTambahStaf
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		utils.KirimError(w, http.StatusBadRequest, "format JSON tidak valid")
		return
	}

	stafBaru, err := h.serviceAuth.TambahStaf(req)
	if err != nil {
		utils.KirimError(w, http.StatusBadRequest, err.Error())
		return
	}

	utils.KirimSukses(w, http.StatusCreated, "akun staf berhasil ditambahkan", stafBaru)
}

// AmbilDaftarPengguna menangani GET /api/pengguna (khusus Kasir)
func (h *HandlerAutentikasi) AmbilDaftarPengguna(w http.ResponseWriter, r *http.Request) {
	filterPeran := r.URL.Query().Get("peran")

	daftarPengguna, err := h.serviceAuth.AmbilDaftarPengguna(filterPeran)
	if err != nil {
		utils.KirimError(w, http.StatusBadRequest, err.Error())
		return
	}

	utils.KirimSukses(w, http.StatusOK, "daftar pengguna berhasil diambil", daftarPengguna)
}