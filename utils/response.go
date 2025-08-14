package utils

import (
    "encoding/json"
    "net/http"
    "time"
    "go-auth/models"
)

func WriteJSON(w http.ResponseWriter, statusCode int, data interface{}) {
    w.Header().Set("Content-Type", "application/json")
    w.WriteHeader(statusCode)
    json.NewEncoder(w).Encode(data)
}

func SuccessResponse(w http.ResponseWriter, message string, data ...interface{}) {
	var respData interface{} = nil
    if len(data) > 0 {
        respData = data[0]
    }
    response := models.ApiResponse{
        Success:    true,
        StatusCode: http.StatusOK,
        Message:    message,
        Data:       respData,
        Timestamp:  time.Now(),
    }
    WriteJSON(w, http.StatusOK, response)
}

func ErrorResponse(w http.ResponseWriter, statusCode int, message string, errors ...string) {
    response := models.ApiResponse{
        Success:    false,
        StatusCode: statusCode,
        Message:    message,
        Errors:     errors,
        Timestamp:  time.Now(),
    }
    WriteJSON(w, statusCode, response)
}