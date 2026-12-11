package services

import (
	"errors"
	"strings"

	"motocare-api/models"
	"motocare-api/repositories"
	"motocare-api/utils"
)

// ServiceAutentikasi menangani logika bisnis registrasi, login, dan manajemen pengguna
type ServiceAutentikasi struct {
	repoPengguna *repositories.RepositoriPengguna
}

// BuatServiceAutentikasi membuat instance baru ServiceAutentikasi
func BuatServiceAutentikasi(repoPengguna *repositories.RepositoriPengguna) *ServiceAutentikasi {
	return &ServiceAutentikasi{repoPengguna: repoPengguna}
}

// DaftarCustomer memvalidasi dan mendaftarkan akun baru dengan peran default "customer"
func (s *ServiceAutentikasi) DaftarCustomer(req models.RequestDaftar) (*models.Pengguna, error) {
	req.Nama = strings.TrimSpace(req.Nama)
	req.Email = strings.TrimSpace(strings.ToLower(req.Email))

	if req.Nama == "" || req.Email == "" || req.KataSandi == "" {
		return nil, errors.New("nama, email, dan kata sandi wajib diisi")
	}
	if len(req.KataSandi) < 6 {
		return nil, errors.New("kata sandi minimal terdiri dari 6 karakter")
	}

	penggunaAda, err := s.repoPengguna.CariBerdasarkanEmail(req.Email)
	if err != nil {
		return nil, errors.New("gagal memeriksa ketersediaan email")
	}
	if penggunaAda != nil {
		return nil, errors.New("email sudah terdaftar")
	}

	hashSandi, err := utils.HashKataSandi(req.KataSandi)
	if err != nil {
		return nil, errors.New("gagal memproses kata sandi")
	}

	penggunaBaru := &models.Pengguna{
		Nama:      req.Nama,
		Email:     req.Email,
		KataSandi: hashSandi,
		NoHP:      strings.TrimSpace(req.NoHP),
		Peran:     "customer",
	}

	if err := s.repoPengguna.SimpanPengguna(penggunaBaru); err != nil {
		return nil, errors.New("gagal menyimpan data pengguna")
	}

	return s.repoPengguna.CariBerdasarkanID(penggunaBaru.ID)
}

// MasukAkun memverifikasi kredensial pengguna dan menghasilkan token JWT
func (s *ServiceAutentikasi) MasukAkun(req models.RequestMasuk) (*models.ResponsLogin, error) {
	req.Email = strings.TrimSpace(strings.ToLower(req.Email))

	if req.Email == "" || req.KataSandi == "" {
		return nil, errors.New("email dan kata sandi wajib diisi")
	}

	pengguna, err := s.repoPengguna.CariBerdasarkanEmail(req.Email)
	if err != nil {
		return nil, errors.New("terjadi kesalahan saat memeriksa akun")
	}
	if pengguna == nil || !utils.CekKataSandi(req.KataSandi, pengguna.KataSandi) {
		return nil, errors.New("email atau kata sandi salah")
	}

	tokenJWT, err := utils.BuatTokenJWT(pengguna.ID, pengguna.Peran)
	if err != nil {
		return nil, errors.New("gagal membuat token autentikasi")
	}

	return &models.ResponsLogin{
		Token:    tokenJWT,
		Pengguna: *pengguna,
	}, nil
}

// AmbilProfil mengambil detail profil pengguna berdasarkan ID
func (s *ServiceAutentikasi) AmbilProfil(idPengguna int) (*models.Pengguna, error) {
	pengguna, err := s.repoPengguna.CariBerdasarkanID(idPengguna)
	if err != nil {
		return nil, errors.New("gagal mengambil data profil")
	}
	if pengguna == nil {
		return nil, errors.New("pengguna tidak ditemukan")
	}
	return pengguna, nil
}

// TambahStaf digunakan kasir untuk mendaftarkan akun internal (mekanik atau kasir)
func (s *ServiceAutentikasi) TambahStaf(req models.RequestTambahStaf) (*models.Pengguna, error) {
	req.Nama = strings.TrimSpace(req.Nama)
	req.Email = strings.TrimSpace(strings.ToLower(req.Email))
	req.Peran = strings.TrimSpace(strings.ToLower(req.Peran))

	if req.Nama == "" || req.Email == "" || req.KataSandi == "" || req.Peran == "" {
		return nil, errors.New("nama, email, kata sandi, dan peran wajib diisi")
	}
	if req.Peran != "mekanik" && req.Peran != "kasir" {
		return nil, errors.New("peran staf hanya boleh diisi 'mekanik' atau 'kasir'")
	}
	if len(req.KataSandi) < 6 {
		return nil, errors.New("kata sandi minimal terdiri dari 6 karakter")
	}

	penggunaAda, err := s.repoPengguna.CariBerdasarkanEmail(req.Email)
	if err != nil {
		return nil, errors.New("gagal memeriksa ketersediaan email")
	}
	if penggunaAda != nil {
		return nil, errors.New("email sudah terdaftar")
	}

	hashSandi, err := utils.HashKataSandi(req.KataSandi)
	if err != nil {
		return nil, errors.New("gagal memproses kata sandi")
	}

	stafBaru := &models.Pengguna{
		Nama:      req.Nama,
		Email:     req.Email,
		KataSandi: hashSandi,
		NoHP:      strings.TrimSpace(req.NoHP),
		Peran:     req.Peran,
	}

	if err := s.repoPengguna.SimpanPengguna(stafBaru); err != nil {
		return nil, errors.New("gagal menyimpan data staf")
	}

	return s.repoPengguna.CariBerdasarkanID(stafBaru.ID)
}

// AmbilDaftarPengguna mengambil daftar semua akun dengan filter peran opsional
func (s *ServiceAutentikasi) AmbilDaftarPengguna(filterPeran string) ([]models.Pengguna, error) {
	filterPeran = strings.TrimSpace(strings.ToLower(filterPeran))
	if filterPeran != "" && filterPeran != "customer" && filterPeran != "mekanik" && filterPeran != "kasir" {
		return nil, errors.New("filter peran tidak valid (gunakan: customer, mekanik, atau kasir)")
	}

	daftar, err := s.repoPengguna.AmbilSemuaPengguna(filterPeran)
	if err != nil {
		return nil, errors.New("gagal mengambil daftar pengguna")
	}
	return daftar, nil
}