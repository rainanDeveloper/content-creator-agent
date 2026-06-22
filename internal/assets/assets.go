package assets

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/rainanmj/content-creator-agent/internal/db"
)

var imageExts = map[string]bool{".jpg": true, ".jpeg": true, ".png": true, ".gif": true, ".webp": true, ".tiff": true, ".bmp": true}
var videoExts = map[string]bool{".mp4": true, ".mov": true, ".avi": true, ".mkv": true, ".webm": true}
var audioExts = map[string]bool{".mp3": true, ".wav": true, ".aac": true, ".flac": true, ".ogg": true}
var textExts  = map[string]bool{".txt": true, ".md": true, ".csv": true, ".json": true, ".html": true}

func fileType(ext string) string {
	switch {
	case imageExts[strings.ToLower(ext)]:
		return "image"
	case videoExts[strings.ToLower(ext)]:
		return "video"
	case audioExts[strings.ToLower(ext)]:
		return "audio"
	case textExts[strings.ToLower(ext)]:
		return "text"
	default:
		return "other"
	}
}

// Scan walks assetsDir, upserts records into assets table, and returns the current list.
func Scan(sqldb *sql.DB, assetsDir string) ([]db.Asset, error) {
	err := filepath.WalkDir(assetsDir, func(path string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		// skip the output subdirectory
		if strings.Contains(filepath.ToSlash(path), "/output/") {
			return nil
		}
		rel, _ := filepath.Rel(assetsDir, path)
		ext := filepath.Ext(path)
		_, dbErr := sqldb.Exec(
			`INSERT INTO assets (filename, path, type) VALUES (?, ?, ?)
			 ON CONFLICT(filename) DO UPDATE SET path=excluded.path, type=excluded.type`,
			rel, path, fileType(ext),
		)
		return dbErr
	})
	if err != nil {
		return nil, err
	}
	return List(sqldb)
}

func List(sqldb *sql.DB) ([]db.Asset, error) {
	rows, err := sqldb.Query(
		`SELECT id, filename, path, COALESCE(type,'other'), COALESCE(description,''), created_at
		 FROM assets ORDER BY filename`,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var list []db.Asset
	for rows.Next() {
		var a db.Asset
		if err := rows.Scan(&a.ID, &a.Filename, &a.Path, &a.Type, &a.Description, &a.CreatedAt); err != nil {
			return nil, err
		}
		list = append(list, a)
	}
	return list, rows.Err()
}

func ReadText(path string) (string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	return string(data), nil
}

func Summary(list []db.Asset) string {
	if len(list) == 0 {
		return "No assets found in the assets folder."
	}
	counts := map[string]int{}
	for _, a := range list {
		counts[a.Type]++
	}
	s := fmt.Sprintf("%d asset(s) available:", len(list))
	for t, n := range counts {
		s += fmt.Sprintf(" %d %s", n, t)
	}
	return s
}
