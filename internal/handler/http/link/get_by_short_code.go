package link

import (
	"mime"
	"net/http"
)

func (h *Handler) GetByShortCode(w http.ResponseWriter, r *http.Request) {
	contentType := r.Header.Get("Content-Type")
	mimeType, _, err := mime.ParseMediaType(contentType)
	if mimeType != "application/json" || err != nil {
		errorResponse := ErrorResponse{
			Error: "content type must be application/json",
		}
		writeJSON(w, http.StatusUnsupportedMediaType, errorResponse)
		return
	}

	link, err := h.service.GetByShortCode(r.Context(), "")
	if err != nil {
		status := toHTTPStatus(err)
		writeJSON(w, status, toErrorResponse(err))
		return
	}

	writeJSON(w, http.StatusOK, toLinkResponse(link))
	return
}
