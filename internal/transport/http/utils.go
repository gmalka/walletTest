package http

import (
	"encoding/json"
	"net/http"

	"github.com/gmalka/walletTest/internal/models"
	"github.com/rs/zerolog/log"
)

type customError interface {
	Error() string
	Message() string
	Code() int
}

func writeJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)

	if err := json.NewEncoder(w).Encode(data); err != nil {
		log.Err(err).Msg("Failed to encode response")
	}
}

func writeError(w http.ResponseWriter, err error) {
	if errCustom, ok := err.(customError); ok {
		status := errCustom.Code()

		if status >= 400 && status < 500 {
			writeJSON(w, status, models.MessageResponse{
				Message: errCustom.Message(),
			})
			return
		}

		log.Err(errCustom).Msg("")
	} else {
		log.Err(err).Msg("Can't unwrap custom error")
	}

	writeJSON(w, http.StatusInternalServerError, models.MessageResponse{
		Message: "Internal server error",
	})
}
