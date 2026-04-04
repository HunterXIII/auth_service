package handler

import (
	"encoding/json"
	"net/http"
)

func WriteJson(statusCode int, obj any, w http.ResponseWriter) error {
	w.Header().Set("Content-Type", "application/json")
	res, err := json.Marshal(obj)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		return err
	}
	w.WriteHeader(statusCode)
	w.Write(res)
	return nil
}
