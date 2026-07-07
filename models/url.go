package models

type Url struct {
	ID           int    `json:"id"`
	URL          string `json:"url"`
	URLShortened string `json:"url_shortened"`
}

type ShortenUrl struct {
	URL string `json:"url"`
}
