package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"log"
	"mime"
	"net/http"
)

// maxUploadSize ограничивает размер загружаемого архива.
const maxUploadSize = 100 << 20

func postPrices(store *Store) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		archiveType := r.URL.Query().Get("type")
		if archiveType == "" {
			archiveType = "zip"
		}
		if archiveType != "zip" && archiveType != "tar" {
			http.Error(w, "type must be zip or tar", http.StatusBadRequest)
			return
		}

		r.Body = http.MaxBytesReader(w, r.Body, maxUploadSize)
		data, err := readArchive(r)
		if err != nil {
			status := http.StatusBadRequest
			var tooLarge *http.MaxBytesError
			if errors.As(err, &tooLarge) {
				status = http.StatusRequestEntityTooLarge
			}
			http.Error(w, "read archive: "+err.Error(), status)
			return
		}

		csvData, err := extractCSV(data, archiveType)
		if err != nil {
			http.Error(w, "unpack archive: "+err.Error(), http.StatusBadRequest)
			return
		}

		prices, err := parseCSV(bytes.NewReader(csvData))
		if err != nil {
			http.Error(w, "parse csv: "+err.Error(), http.StatusBadRequest)
			return
		}

		stats, err := store.Insert(r.Context(), prices)
		if err != nil {
			log.Printf("insert prices: %v", err)
			http.Error(w, "internal server error", http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(stats); err != nil {
			log.Printf("write response: %v", err)
		}
	}
}

// readArchive принимает архив как в поле file формы multipart/form-data,
// так и напрямую в теле запроса.
func readArchive(r *http.Request) ([]byte, error) {
	mediaType, _, _ := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if mediaType != "multipart/form-data" {
		return io.ReadAll(r.Body)
	}

	file, _, err := r.FormFile("file")
	if err != nil {
		return nil, err
	}
	defer file.Close()

	return io.ReadAll(file)
}

func getPrices(store *Store) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		prices, err := store.All(r.Context())
		if err != nil {
			log.Printf("select prices: %v", err)
			http.Error(w, "internal server error", http.StatusInternalServerError)
			return
		}

		archive, err := buildZip(prices)
		if err != nil {
			log.Printf("build archive: %v", err)
			http.Error(w, "internal server error", http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/zip")
		w.Header().Set("Content-Disposition", `attachment; filename="data.zip"`)
		if _, err := w.Write(archive); err != nil {
			log.Printf("write response: %v", err)
		}
	}
}
