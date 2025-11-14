package utils

import (
	"encoding/json"
	"net/http"
)

type ErrorResponse struct {
	//Status string `json:"status"`
	Error string `json:"error"`
}

//type SuccessResponse struct {
//	Status  string      `json:"status"`
//	Payload interface{} `json:"payload"`
//}

func RespondWithError(w http.ResponseWriter, status int, message string) {
	errorResponse := ErrorResponse{
		Error: message,
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(errorResponse)
}

func RespondWithJSON(w http.ResponseWriter, status int, payload interface{}) {
	//successResponse := SuccessResponse{
	//	Status:  "ok",
	//	Payload: payload,
	//}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(payload)
}

func RespondWithXML(w http.ResponseWriter, status int, payload interface{}) {
	//successResponse := SuccessResponse{
	//	Status:  "ok",
	//	Payload: payload,
	//}

	w.Header().Set("Content-Type", "application/xml")
	w.WriteHeader(status)
	w.Write([]byte(payload.(string)))
}
