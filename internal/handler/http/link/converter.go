package link

import "url-shortener/internal/model"

func toLinkResponse(link *model.Link) LinkResponse {
	return LinkResponse{
		ID:        link.ID,
		LongURL:   link.LongURL,
		ShortCode: link.ShortCode,
		CreatedAt: link.CreatedAt,
	}
}
