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

// HandlerPaketServis menangani endpoint HTTP untuk paket servis
type HandlerPaketServis struct {
	servicePaket *services.ServicePaketServis
}

// BuatHandlerPaketServis membuat instance baru HandlerPaketServis
func BuatHandlerPaketServis(servicePaket *services.ServicePaketServis) *HandlerPaketServis {
	return &HandlerPaketServis{servicePaket: servicePaket}
}

// TambahPaket menangani POST /api/paket-servis (khusus Kasir)
func (h *HandlerPaketServis) TambahPaket(w http.ResponseWriter, r *http.Request) {
	var req models.RequestPaketServis
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		utils.KirimError(w, http.StatusBadRequest, "format JSON tidak valid")
		return
	}

	paketBaru, err := h.servicePaket.TambahPaket(req)
	if err != nil {
		utils.KirimError(w, http.StatusBadRequest, err.Error())
		return
	}

	utils.KirimSukses(w, http.StatusCreated, "paket servis berhasil ditambahkan", paketBaru)
}

// AmbilSemuaPaket menangani GET /api/paket-servis (Publik)
func (h *HandlerPaketServis) AmbilSemuaPaket(w http.ResponseWriter, r *http.Request) {
	daftarPaket, err := h.servicePaket.AmbilSemuaPaket()
	if err != nil {
		utils.KirimError(w, http.StatusInternalServerError, err.Error())
		return
	}

	utils.KirimSukses(w, http.StatusOK, "daftar paket servis berhasil diambil", daftarPaket)
}

// AmbilDetailPaket menangani GET /api/paket-servis/{id} (Publik)
func (h *HandlerPaketServis) AmbilDetailPaket(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(chi.URLParam(r, "id"))
	if err != nil {
		utils.KirimError(w, http.StatusBadRequest, "ID paket servis harus berupa angka")
		return
	}

	paket, err := h.servicePaket.AmbilDetailPaket(id)
	if err != nil {
		utils.KirimError(w, http.StatusNotFound, err.Error())
		return
	}

	utils.KirimSukses(w, http.StatusOK, "detail paket servis berhasil diambil", paket)
}

// PerbaruiPaket menangani PUT /api/paket-servis/{id} (khusus Kasir)
func (h *HandlerPaketServis) PerbaruiPaket(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(chi.URLParam(r, "id"))
	if err != nil {
		utils.KirimError(w, http.StatusBadRequest, "ID paket servis harus berupa angka")
		return
	}

	var req models.RequestPaketServis
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		utils.KirimError(w, http.StatusBadRequest, "format JSON tidak valid")
		return
	}

	paketDiperbarui, err := h.servicePaket.PerbaruiPaket(id, req)
	if err != nil {
		utils.KirimError(w, http.StatusBadRequest, err.Error())
		return
	}

	utils.KirimSukses(w, http.StatusOK, "paket servis berhasil diperbarui", paketDiperbarui)
}

// HapusPaket menangani DELETE /api/paket-servis/{id} (khusus Kasir)
func (h *HandlerPaketServis) HapusPaket(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(chi.URLParam(r, "id"))
	if err != nil {
		utils.KirimError(w, http.StatusBadRequest, "ID paket servis harus berupa angka")
		return
	}

	if err := h.servicePaket.HapusPaket(id); err != nil {
		utils.KirimError(w, http.StatusBadRequest, err.Error())
		return
	}

	utils.KirimSukses(w, http.StatusOK, "paket servis berhasil dihapus", nil)
}