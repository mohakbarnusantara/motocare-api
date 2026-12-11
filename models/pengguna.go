package models

import "time"

type Pengguna struct {
	ID             int       `json:"id"`
	Nama           string    `json:"nama"`
	Email          string    `json:"email"`
	KataSandi      string    `json:"-"`
	NoHP           string    `json:"no_hp"`
	Peran          string    `json:"peran"`
	DibuatPada     time.Time `json:"dibuat_pada"`
	DiperbaruiPada time.Time `json:"diperbarui_pada"`
}

type RequestDaftar struct {
	Nama      string `json:"nama"`
	Email     string `json:"email"`
	KataSandi string `json:"-"`
	NoHP      string `json:"no_hp"`
}

type RequestTambahStaf struct {
	Nama      string `json:"nama"`
	Email     string `json:"email"`
	KataSandi string `json:"kata_sandi"`
	NoHP      string `json:"no_hp"`
	Peran     string `json:"peran"`
}

type RequestMasuk struct {
	Email     string `json:"email"`
	KataSandi string `json:"kata_sandi"`
}

type ResponsLogin struct {
	Token    string   `json:"token"`
	Pengguna Pengguna `json:"pengguna"`
}
