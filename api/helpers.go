package api

import (
	"encoding/json"
	"net/http"

	"go.uber.org/zap"
)

func writeError(w http.ResponseWriter, logger *zap.SugaredLogger, statusCode int, msg string, kvs ...any) {
	http.Error(w, msg, statusCode)
	switch {
	case statusCode >= 400 && statusCode < 500:
		logger.Debugw(msg, kvs...)
	case statusCode >= 500 && statusCode < 600:
		logger.Errorw(msg, kvs...)
	default:
		logger.Errorw(msg, kvs...)
	}
}

func writeJsonResponse(w http.ResponseWriter, logger *zap.SugaredLogger, data interface{}) error {
	w.Header().Set("Content-Type", "application/json")

	resp, err := json.Marshal(data)
	if err != nil {
		return err
	}

	if _, err := w.Write(resp); err != nil {
		logger.Errorw("Error writing response", "error", err)
	}
	return nil
}
