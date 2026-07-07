package handlers

import (
	"encoding/json"
	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"net/http"
	"url-shortener/models"
	"url-shortener/utils"
)

type DBHandler struct {
	Pool *pgxpool.Pool
}

func (h *DBHandler) Shorten(w http.ResponseWriter, r *http.Request) {
	var rawUrl models.ShortenUrl
	if err := json.NewDecoder(r.Body).Decode(&rawUrl); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid body"})
		return
	}
	rndString := utils.GenerateRandomString(6)

	_, err := h.Pool.Exec(r.Context(), "INSERT INTO urls (url, url_short) Values ($1, $2)", rawUrl.URL, rndString)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"your shortened url:": rndString})
}

func (h *DBHandler) GetUrl(w http.ResponseWriter, r *http.Request) {
	var url string
	urlShort := chi.URLParam(r, "code")
	err := h.Pool.QueryRow(r.Context(), "SELECT url FROM urls WHERE url_short = $1", urlShort).Scan(&url)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	http.Redirect(w, r, url, http.StatusMovedPermanently)
}

func writeJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}
