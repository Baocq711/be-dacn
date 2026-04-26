package logger

import (
	"compress/gzip"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

type rotatingFileWriter struct {
	dir              string
	maxSizeBytes     int64
	maxAgeDays       int
	compressOldFiles bool

	mu          sync.Mutex
	currentDate string
	currentIdx  int
	currentSize int64
	file        *os.File
}

func newRotatingFileWriter(dir string, maxSizeMB int64, maxAgeDays int, compress bool) *rotatingFileWriter {
	return &rotatingFileWriter{
		dir:              dir,
		maxSizeBytes:     maxSizeMB * 1024 * 1024,
		maxAgeDays:       maxAgeDays,
		compressOldFiles: compress,
	}
}

func (w *rotatingFileWriter) Write(p []byte) (int, error) {
	w.mu.Lock()
	defer w.mu.Unlock()

	if err := w.ensureFile(int64(len(p))); err != nil {
		return 0, err
	}

	n, err := w.file.Write(p)
	w.currentSize += int64(n)
	return n, err
}

func (w *rotatingFileWriter) Close() error {
	w.mu.Lock()
	defer w.mu.Unlock()

	if w.file == nil {
		return nil
	}

	if err := w.file.Sync(); err != nil {
		_ = w.file.Close()
		return err
	}

	err := w.file.Close()
	w.file = nil
	return err
}

func (w *rotatingFileWriter) ensureFile(incoming int64) error {
	today := time.Now().Format("2006-01-02")

	if w.file == nil || w.currentDate != today {
		return w.rotate(today, 0)
	}

	if w.maxSizeBytes > 0 && w.currentSize+incoming > w.maxSizeBytes {
		return w.rotate(today, w.currentIdx+1)
	}

	return nil
}

func (w *rotatingFileWriter) rotate(date string, idx int) error {
	var previousFile string

	if w.file != nil {
		previousFile = w.file.Name()
		_ = w.file.Sync()
		_ = w.file.Close()
		w.file = nil
	}

	if err := os.MkdirAll(w.dir, 0755); err != nil {
		return fmt.Errorf("mkdir log dir: %w", err)
	}

	target := w.filePath(date, idx)
	f, err := os.OpenFile(target, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
	if err != nil {
		return fmt.Errorf("open log file: %w", err)
	}

	info, err := f.Stat()
	if err != nil {
		_ = f.Close()
		return fmt.Errorf("stat log file: %w", err)
	}

	w.file = f
	w.currentDate = date
	w.currentIdx = idx
	w.currentSize = info.Size()

	if previousFile != "" && w.compressOldFiles {
		_ = gzipFile(previousFile)
	}

	_ = w.cleanupExpired()
	return nil
}

func (w *rotatingFileWriter) filePath(date string, idx int) string {
	if idx == 0 {
		return filepath.Join(w.dir, date+".log")
	}
	return filepath.Join(w.dir, fmt.Sprintf("%s.%d.log", date, idx))
}

func (w *rotatingFileWriter) cleanupExpired() error {
	if w.maxAgeDays <= 0 {
		return nil
	}

	entries, err := os.ReadDir(w.dir)
	if err != nil {
		return err
	}

	cutoff := time.Now().AddDate(0, 0, -w.maxAgeDays)

	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}

		name := entry.Name()
		if len(name) < len("2006-01-02") {
			continue
		}

		datePart := name[:10]
		fileDate, err := time.Parse("2006-01-02", datePart)
		if err != nil {
			continue
		}

		if fileDate.Before(cutoff) {
			_ = os.Remove(filepath.Join(w.dir, name))
		}
	}

	return nil
}

func gzipFile(path string) error {
	if strings.HasSuffix(path, ".gz") {
		return nil
	}

	src, err := os.Open(path)
	if err != nil {
		return err
	}
	defer src.Close()

	dstPath := path + ".gz"
	dst, err := os.Create(dstPath)
	if err != nil {
		return err
	}

	gz := gzip.NewWriter(dst)

	if _, err = io.Copy(gz, src); err != nil {
		_ = gz.Close()
		_ = dst.Close()
		return err
	}

	if err = gz.Close(); err != nil {
		_ = dst.Close()
		return err
	}

	if err = dst.Close(); err != nil {
		return err
	}

	return os.Remove(path)
}
