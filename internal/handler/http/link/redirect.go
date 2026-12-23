package link

import (
	"net/http"
)

func (h *Handler) Redirect(w http.ResponseWriter, r *http.Request) {
	code := r.PathValue("code")

	link, err := h.service.GetByShortCode(r.Context(), code)
	if err != nil {
		status := toHTTPStatus(err)
		http.Error(w, http.StatusText(status), status)
		return
	}

	http.Redirect(w, r, link.LongURL, http.StatusFound)
}
