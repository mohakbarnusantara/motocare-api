package utils

import (
	"encoding/json"
	"net/http"
)


type ResponsAPI struct {
	Status bool   `json:"status"`
	Pesan  string `json:"pesan"`
	Data   any    `json:"data,omitempty"` 
}


func KirimSukses(w http.ResponseWriter, kodeStatus int, pesan string, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(kodeStatus)

	respons := ResponsAPI{
		Status: true,
		Pesan:  pesan,
		Data:   data,
	}

	json.NewEncoder(w).Encode(respons)
}


func KirimError(w http.ResponseWriter, kodeStatus int, pesan string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(kodeStatus)

	respons := ResponsAPI{
		Status: false,
		Pesan:  pesan,
	}

	json.NewEncoder(w).Encode(respons)
}