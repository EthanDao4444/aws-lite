package control

import (
    "encoding/json"
    "log"
    "net/http"
)

func writeJSON(w http.ResponseWriter, status int, data any) {
    w.Header().Set("Content-Type", "application/json")
    w.WriteHeader(status)

    if err := json.NewEncoder(w).Encode(data); err != nil {
        log.Printf("writing JSON response: %v", err)
    }
}

func writeError(w http.ResponseWriter, status int, code, message string) {
    response := ErrorResponse{
        Err: APIError{
            Code:      code,
            Message:   message,
            RequestID: w.Header().Get("X-Request-ID"),
            Retryable: false,
        },
    }

    writeJSON(w, status, response)
}