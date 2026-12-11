package utils

import "golang.org/x/crypto/bcrypt"


func HashKataSandi(kataSandi string) (string, error) {
	hasilHash, err := bcrypt.GenerateFromPassword([]byte(kataSandi), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}
	return string(hasilHash), nil
}

func CekKataSandi(kataSandiPolos, hashKataSandi string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(hashKataSandi), []byte(kataSandiPolos))
	return err == nil
}