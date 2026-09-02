package paymentvideo

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync"
)

type Method string

const (
	GiftCard Method = "gift-card"
	USDT     Method = "usdt"
)

type Asset struct {
	Path        string
	Language    string
	Fingerprint string
	Fallback    bool
}

type fingerprintEntry struct {
	size    int64
	modNano int64
	hash    string
}

type Resolver struct {
	dir          string
	mu           sync.Mutex
	fingerprints map[string]fingerprintEntry
}

type FileIDCache struct {
	mu     sync.RWMutex
	values map[string]string
}

func NewFileIDCache() *FileIDCache {
	return &FileIDCache{values: map[string]string{}}
}

func (c *FileIDCache) Get(key string) string {
	if c == nil {
		return ""
	}
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.values[key]
}

func (c *FileIDCache) Set(key, fileID string) {
	if c == nil {
		return
	}
	c.mu.Lock()
	c.values[key] = fileID
	c.mu.Unlock()
}

func New(dir string) *Resolver {
	return &Resolver{dir: strings.TrimSpace(dir), fingerprints: map[string]fingerprintEntry{}}
}

func (r *Resolver) Resolve(method Method, language string) (Asset, error) {
	if method != GiftCard && method != USDT {
		return Asset{}, fmt.Errorf("unsupported payment video method %q", method)
	}
	dir, err := r.directory()
	if err != nil {
		return Asset{}, err
	}
	language = normalizeLanguage(language)
	languages := []string{language}
	if language != "en" {
		languages = append(languages, "en")
	}
	var failures []error
	for _, candidate := range languages {
		path := filepath.Join(dir, string(method)+"-"+candidate+".mp4")
		fingerprint, fingerprintErr := r.fingerprint(path)
		if fingerprintErr == nil {
			return Asset{Path: path, Language: candidate, Fingerprint: fingerprint, Fallback: candidate != language}, nil
		}
		failures = append(failures, fmt.Errorf("%s: %w", path, fingerprintErr))
	}
	return Asset{}, fmt.Errorf("no usable %s payment video for language %s: %w", method, language, errors.Join(failures...))
}

func normalizeLanguage(language string) string {
	language = strings.ToLower(strings.TrimSpace(language))
	if separator := strings.IndexAny(language, "-_"); separator >= 0 {
		language = language[:separator]
	}
	switch language {
	case "en", "de", "ar", "es", "fr":
		return language
	default:
		return "en"
	}
}

func (r *Resolver) directory() (string, error) {
	if r.dir != "" {
		return r.dir, nil
	}
	starts := make([]string, 0, 2)
	if executable, err := os.Executable(); err == nil {
		if resolved, resolveErr := filepath.EvalSymlinks(executable); resolveErr == nil {
			executable = resolved
		}
		starts = append(starts, filepath.Dir(executable))
	}
	if workingDirectory, err := os.Getwd(); err == nil {
		starts = append(starts, workingDirectory)
	}
	seen := map[string]bool{}
	for _, start := range starts {
		for current := filepath.Clean(start); ; current = filepath.Dir(current) {
			candidate := filepath.Join(current, "dependencies", "payment-videos")
			if !seen[candidate] {
				seen[candidate] = true
				if info, err := os.Stat(candidate); err == nil && info.IsDir() {
					return candidate, nil
				}
			}
			parent := filepath.Dir(current)
			if parent == current {
				break
			}
		}
	}
	return "", errors.New("dependencies/payment-videos directory not found")
}

func (r *Resolver) fingerprint(path string) (string, error) {
	info, err := os.Stat(path)
	if err != nil {
		return "", err
	}
	if !info.Mode().IsRegular() || info.Size() == 0 {
		return "", errors.New("video is not a non-empty regular file")
	}
	r.mu.Lock()
	entry, ok := r.fingerprints[path]
	if ok && entry.size == info.Size() && entry.modNano == info.ModTime().UnixNano() {
		r.mu.Unlock()
		return entry.hash, nil
	}
	r.mu.Unlock()

	file, err := os.Open(path)
	if err != nil {
		return "", err
	}
	hasher := sha256.New()
	_, copyErr := io.Copy(hasher, file)
	closeErr := file.Close()
	if copyErr != nil {
		return "", copyErr
	}
	if closeErr != nil {
		return "", closeErr
	}
	hash := hex.EncodeToString(hasher.Sum(nil))
	r.mu.Lock()
	r.fingerprints[path] = fingerprintEntry{size: info.Size(), modNano: info.ModTime().UnixNano(), hash: hash}
	r.mu.Unlock()
	return hash, nil
}
