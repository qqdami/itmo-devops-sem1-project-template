package main

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"path"
	"strconv"
	"strings"
	"time"
)

var csvHeader = []string{"id", "name", "category", "price", "create_date"}

var errNoCSV = errors.New("no csv file in archive")

// extractCSV возвращает содержимое первого CSV-файла из архива.
func extractCSV(data []byte, archiveType string) ([]byte, error) {
	if archiveType == "tar" {
		return extractFromTar(data)
	}
	return extractFromZip(data)
}

func extractFromZip(data []byte) ([]byte, error) {
	reader, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return nil, err
	}

	for _, file := range reader.File {
		if file.FileInfo().IsDir() || !isDataFile(file.Name) {
			continue
		}
		content, err := file.Open()
		if err != nil {
			return nil, err
		}
		defer content.Close()

		return readLimited(content)
	}
	return nil, errNoCSV
}

func extractFromTar(data []byte) ([]byte, error) {
	reader := tar.NewReader(bytes.NewReader(data))
	for {
		header, err := reader.Next()
		if errors.Is(err, io.EOF) {
			return nil, errNoCSV
		}
		if err != nil {
			return nil, err
		}
		if header.Typeflag == tar.TypeReg && isDataFile(header.Name) {
			return readLimited(reader)
		}
	}
}

// isDataFile отсеивает служебные файлы вроде "._data.csv", которые добавляет macOS.
func isDataFile(name string) bool {
	base := path.Base(name)
	return strings.HasSuffix(strings.ToLower(base), ".csv") && !strings.HasPrefix(base, ".")
}

// readLimited защищает от архивов, которые раздуваются при распаковке.
func readLimited(r io.Reader) ([]byte, error) {
	data, err := io.ReadAll(io.LimitReader(r, maxUploadSize+1))
	if err != nil {
		return nil, err
	}
	if len(data) > maxUploadSize {
		return nil, errors.New("csv file is too large")
	}
	return data, nil
}

// parseCSV сопоставляет колонки по именам из заголовка, поэтому их порядок не важен.
func parseCSV(r io.Reader) ([]Price, error) {
	reader := csv.NewReader(r)

	header, err := reader.Read()
	if err != nil {
		return nil, fmt.Errorf("read header: %w", err)
	}

	columns := make(map[string]int, len(header))
	for i, name := range header {
		name = strings.TrimPrefix(name, "\ufeff")
		columns[strings.ToLower(strings.TrimSpace(name))] = i
	}
	for _, name := range csvHeader {
		if _, ok := columns[name]; !ok {
			return nil, fmt.Errorf("missing column %q", name)
		}
	}

	var prices []Price
	for {
		record, err := reader.Read()
		if errors.Is(err, io.EOF) {
			return prices, nil
		}
		if err != nil {
			return nil, err
		}

		price := Price{
			Name:       record[columns["name"]],
			Category:   record[columns["category"]],
			Price:      record[columns["price"]],
			CreateDate: record[columns["create_date"]],
		}

		line, _ := reader.FieldPos(0)
		if price.ID, err = strconv.ParseInt(record[columns["id"]], 10, 64); err != nil {
			return nil, fmt.Errorf("line %d: invalid id: %w", line, err)
		}
		if _, err = strconv.ParseFloat(price.Price, 64); err != nil {
			return nil, fmt.Errorf("line %d: invalid price: %w", line, err)
		}
		if _, err = time.Parse(time.DateOnly, price.CreateDate); err != nil {
			return nil, fmt.Errorf("line %d: invalid create_date: %w", line, err)
		}

		prices = append(prices, price)
	}
}

// buildZip упаковывает записи в zip-архив с файлом data.csv.
func buildZip(prices []Price) ([]byte, error) {
	var buffer bytes.Buffer
	archive := zip.NewWriter(&buffer)

	file, err := archive.Create("data.csv")
	if err != nil {
		return nil, err
	}

	writer := csv.NewWriter(file)
	if err := writer.Write(csvHeader); err != nil {
		return nil, err
	}
	for _, p := range prices {
		record := []string{strconv.FormatInt(p.ID, 10), p.Name, p.Category, p.Price, p.CreateDate}
		if err := writer.Write(record); err != nil {
			return nil, err
		}
	}
	writer.Flush()
	if err := writer.Error(); err != nil {
		return nil, err
	}

	if err := archive.Close(); err != nil {
		return nil, err
	}
	return buffer.Bytes(), nil
}
