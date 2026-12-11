package services

import (
	"errors"
	"strings"

	"motocare-api/models"
	"motocare-api/repositories"
)

// ServicePaketServis menangani logika bisnis pengelolaan paket jasa servis
type ServicePaketServis struct {
	repoPaket *repositories.RepositoriPaketServis
}

// BuatServicePaketServis membuat instance baru ServicePaketServis
func BuatServicePaketServis(repoPaket *repositories.RepositoriPaketServis) *ServicePaketServis {
	return &ServicePaketServis{repoPaket: repoPaket}
}

// TambahPaket memvalidasi dan menyimpan paket servis baru
func (s *ServicePaketServis) TambahPaket(req models.RequestPaketServis) (*models.PaketServis, error) {
	req.NamaPaket = strings.TrimSpace(req.NamaPaket)
	req.Deskripsi = strings.TrimSpace(req.Deskripsi)

	if req.NamaPaket == "" {
		return nil, errors.New("nama paket servis wajib diisi")
	}
	if req.HargaJasa <= 0 {
		return nil, errors.New("harga jasa harus lebih dari 0")
	}

	paketBaru := &models.PaketServis{
		NamaPaket: req.NamaPaket,
		Deskripsi: req.Deskripsi,
		HargaJasa: req.HargaJasa,
	}

	if err := s.repoPaket.SimpanPaket(paketBaru); err != nil {
		return nil, errors.New("gagal menyimpan paket servis")
	}

	return paketBaru, nil
}

// AmbilSemuaPaket mengembalikan daftar seluruh paket servis
func (s *ServicePaketServis) AmbilSemuaPaket() ([]models.PaketServis, error) {
	daftar, err := s.repoPaket.AmbilSemuaPaket()
	if err != nil {
		return nil, errors.New("gagal mengambil daftar paket servis")
	}
	return daftar, nil
}

// AmbilDetailPaket mengambil detail satu paket servis berdasarkan ID
func (s *ServicePaketServis) AmbilDetailPaket(id int) (*models.PaketServis, error) {
	paket, err := s.repoPaket.CariPaketBerdasarkanID(id)
	if err != nil {
		return nil, errors.New("gagal mengambil detail paket servis")
	}
	if paket == nil {
		return nil, errors.New("paket servis tidak ditemukan")
	}
	return paket, nil
}

// PerbaruiPaket memvalidasi dan memperbarui data paket servis yang ada
func (s *ServicePaketServis) PerbaruiPaket(id int, req models.RequestPaketServis) (*models.PaketServis, error) {
	paketAda, err := s.repoPaket.CariPaketBerdasarkanID(id)
	if err != nil {
		return nil, errors.New("gagal memeriksa data paket servis")
	}
	if paketAda == nil {
		return nil, errors.New("paket servis tidak ditemukan")
	}

	req.NamaPaket = strings.TrimSpace(req.NamaPaket)
	req.Deskripsi = strings.TrimSpace(req.Deskripsi)

	if req.NamaPaket == "" {
		return nil, errors.New("nama paket servis wajib diisi")
	}
	if req.HargaJasa <= 0 {
		return nil, errors.New("harga jasa harus lebih dari 0")
	}

	paketAda.NamaPaket = req.NamaPaket
	paketAda.Deskripsi = req.Deskripsi
	paketAda.HargaJasa = req.HargaJasa

	if err := s.repoPaket.PerbaruiPaket(paketAda); err != nil {
		return nil, errors.New("gagal memperbarui paket servis")
	}

	return paketAda, nil
}

// HapusPaket menghapus paket servis berdasarkan ID
func (s *ServicePaketServis) HapusPaket(id int) error {
	paketAda, err := s.repoPaket.CariPaketBerdasarkanID(id)
	if err != nil {
		return errors.New("gagal memeriksa data paket servis")
	}
	if paketAda == nil {
		return errors.New("paket servis tidak ditemukan")
	}

	if err := s.repoPaket.HapusPaket(id); err != nil {
		return errors.New("paket servis tidak dapat dihapus karena masih digunakan dalam transaksi booking")
	}

	return nil
}