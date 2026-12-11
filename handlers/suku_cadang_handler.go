package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"

	"motocare-api/models"
	"motocare-api/services"
	"motocare-api/utils"
)

// HandlerSukuCadang menangani endpoint HTTP untuk suku cadang
type HandlerSukuCadang struct {
	serviceSukuCadang *services.ServiceSukuCadang
}

// BuatHandlerSukuCadang membuat instance baru HandlerSukuCadang
func BuatHandlerSukuCadang(serviceSukuCadang *services.ServiceSukuCadang) *HandlerSukuCadang {
	return &HandlerSukuCadang{serviceSukuCadang: serviceSukuCadang}
}

// TambahSukuCadang menangani POST /api/suku-cadang (khusus Kasir)
func (h *HandlerSukuCadang) TambahSukuCadang(w http.ResponseWriter, r *http.Request) {
	var req models.RequestSukuCadang
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		utils.KirimError(w, http.StatusBadRequest, "format JSON tidak valid")
		return
	}

	barangBaru, err := h.serviceSukuCadang.TambahSukuCadang(req)
	if err != nil {
		utils.KirimError(w, http.StatusBadRequest, err.Error())
		return
	}

	utils.KirimSukses(w, http.StatusCreated, "suku cadang berhasil ditambahkan", barangBaru)
}

// AmbilSemuaSukuCadang menangani GET /api/suku-cadang (Publik)
func (h *HandlerSukuCadang) AmbilSemuaSukuCadang(w http.ResponseWriter, r *http.Request) {
	daftarBarang, err := h.serviceSukuCadang.AmbilSemuaSukuCadang()
	if err != nil {
		utils.KirimError(w, http.StatusInternalServerError, err.Error())
		return
	}

	utils.KirimSukses(w, http.StatusOK, "daftar suku cadang berhasil diambil", daftarBarang)
}

// AmbilDetailSukuCadang menangani GET /api/suku-cadang/{id} (Publik)
func (h *HandlerSukuCadang) AmbilDetailSukuCadang(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(chi.URLParam(r, "id"))
	if err != nil {
		utils.KirimError(w, http.StatusBadRequest, "ID suku cadang harus berupa angka")
		return
	}

	barang, err := h.serviceSukuCadang.AmbilDetailSukuCadang(id)
	if err != nil {
		utils.KirimError(w, http.StatusNotFound, err.Error())
		return
	}

	utils.KirimSukses(w, http.StatusOK, "detail suku cadang berhasil diambil", barang)
}

// PerbaruiSukuCadang menangani PUT /api/suku-cadang/{id} (khusus Kasir)
func (h *HandlerSukuCadang) PerbaruiSukuCadang(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(chi.URLParam(r, "id"))
	if err != nil {
		utils.KirimError(w, http.StatusBadRequest, "ID suku cadang harus berupa angka")
		return
	}

	var req models.RequestSukuCadang
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		utils.KirimError(w, http.StatusBadRequest, "format JSON tidak valid")
		return
	}

	barangDiperbarui, err := h.serviceSukuCadang.PerbaruiSukuCadang(id, req)
	if err != nil {
		utils.KirimError(w, http.StatusBadRequest, err.Error())
		return
	}

	utils.KirimSukses(w, http.StatusOK, "suku cadang berhasil diperbarui", barangDiperbarui)
}

// HapusSukuCadang menangani DELETE /api/suku-cadang/{id} (khusus Kasir)
func (h *HandlerSukuCadang) HapusSukuCadang(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(chi.URLParam(r, "id"))
	if err != nil {
		utils.KirimError(w, http.StatusBadRequest, "ID suku cadang harus berupa angka")
		return
	}

	if err := h.serviceSukuCadang.HapusSukuCadang(id); err != nil {
		utils.KirimError(w, http.StatusBadRequest, err.Error())
		return
	}

	utils.KirimSukses(w, http.StatusOK, "suku cadang berhasil dihapus", nil)
}