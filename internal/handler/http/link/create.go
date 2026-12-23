package link

import (
	"encoding/json"
	"errors"
	"io"
	"mime"
	"net/http"
)

type CreateRequest struct {
	LongURL string `json:"long_url"`
}

const maxRequestBodySize = 1 << 20

func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
	contentType := r.Header.Get("Content-Type")
	mimeType, _, err := mime.ParseMediaType(contentType)
	if mimeType != "application/json" || err != nil {
		errorResponse := ErrorResponse{
			Error: "content type must be application/json",
		}
		writeJSON(w, http.StatusUnsupportedMediaType, errorResponse)
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, int64(maxRequestBodySize))

	var body CreateRequest
	decoder := json.NewDecoder(r.Body)
	err = decoder.Decode(&body)
	if err != nil {
		if _, ok := errors.AsType[*http.MaxBytesError](err); ok {
			errorResponse := ErrorResponse{
				Error: "request body too large",
			}
			writeJSON(w, http.StatusRequestEntityTooLarge, errorResponse)
			return
		}

		errorResponse := ErrorResponse{
			Error: "invalid request body",
		}
		writeJSON(w, http.StatusBadRequest, errorResponse)
		return
	}

	var extra any
	err = decoder.Decode(&extra)
	if !errors.Is(err, io.EOF) {
		if _, ok := errors.AsType[*http.MaxBytesError](err); ok {
			errorResponse := ErrorResponse{
				Error: "request body too large",
			}
			writeJSON(w, http.StatusRequestEntityTooLarge, errorResponse)
			return
		}

		errorResponse := ErrorResponse{
			Error: "request body must contain a single JSON object",
		}
		writeJSON(w, http.StatusBadRequest, errorResponse)
		return
	}

	if body.LongURL == "" {
		errorResponse := ErrorResponse{
			Error: "long_url is required",
		}
		writeJSON(w, http.StatusBadRequest, errorResponse)
		return
	}

	link, err := h.service.Create(r.Context(), body.LongURL)
	if err != nil {
		status := toHTTPStatus(err)
		writeJSON(w, status, toErrorResponse(err))
		return
	}

	writeJSON(w, http.StatusOK, toLinkResponse(link))
	return
}
