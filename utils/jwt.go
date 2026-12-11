package utils

import (
	"errors"
	"os"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

// KlaimJWT menyimpan data identitas pengguna yang disisipkan ke dalam payload token
type KlaimJWT struct {
	IDPengguna int    `json:"id_pengguna"`
	Peran      string `json:"peran"`
	jwt.RegisteredClaims
}

func ambilKunciRahasia() []byte {
	kunci := os.Getenv("JWT_SECRET")
	if kunci == "" {
		kunci = "kunci_cadangan_motocare"
	}
	return []byte(kunci)
}

// BuatTokenJWT menghasilkan string token JWT yang berlaku selama 24 jam
func BuatTokenJWT(idPengguna int, peran string) (string, error) {
	waktuSekarang := time.Now()

	klaim := KlaimJWT{
		IDPengguna: idPengguna,
		Peran:      peran,
		RegisteredClaims: jwt.RegisteredClaims{
			IssuedAt:  jwt.NewNumericDate(waktuSekarang),
			ExpiresAt: jwt.NewNumericDate(waktuSekarang.Add(24 * time.Hour)),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, klaim)
	return token.SignedString(ambilKunciRahasia())
}

// ValidasiTokenJWT memeriksa tanda tangan serta masa berlaku token dan mengembalikan isinya
func ValidasiTokenJWT(stringToken string) (*KlaimJWT, error) {
	token, err := jwt.ParseWithClaims(stringToken, &KlaimJWT{}, func(t *jwt.Token) (any, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, errors.New("metode tanda tangan token tidak valid")
		}
		return ambilKunciRahasia(), nil
	})

	if err != nil {
		return nil, err
	}

	klaim, ok := token.Claims.(*KlaimJWT)
	if !ok || !token.Valid {
		return nil, errors.New("token tidak valid atau sudah kedaluwarsa")
	}

	return klaim, nil
}