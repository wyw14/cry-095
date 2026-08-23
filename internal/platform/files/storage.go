package files

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io"
	"mime"
	"os"
	"path/filepath"
	"strings"
)

var ErrUnsafeFile = errors.New("unsafe media file")

type StoredFile struct {
	Key, Digest, MIME string
	Size              int64
}

type Local struct {
	root    string
	maxSize int64
	allowed map[string]bool
}

func NewLocal(root string, maxSize int64) *Local {
	return &Local{root: root, maxSize: maxSize, allowed: map[string]bool{".mp3": true, ".wav": true, ".mp4": true, ".jpg": true, ".png": true}}
}

func (l *Local) Save(ctx context.Context, ownerID, name, declaredMIME string, src io.Reader) (StoredFile, error) {
	if err := ctx.Err(); err != nil {
		return StoredFile{}, err
	}
	ext := strings.ToLower(filepath.Ext(name))
	if !l.allowed[ext] || mime.TypeByExtension(ext) == "" || declaredMIME == "" {
		return StoredFile{}, ErrUnsafeFile
	}
	limited := io.LimitReader(src, l.maxSize+1)
	data, err := io.ReadAll(limited)
	if err != nil {
		return StoredFile{}, err
	}
	if int64(len(data)) > l.maxSize {
		return StoredFile{}, ErrUnsafeFile
	}
	digest := sha256.Sum256(data)
	key := filepath.Join(ownerID, hex.EncodeToString(digest[:])+ext)
	path := filepath.Join(l.root, key)
	if !strings.HasPrefix(filepath.Clean(path), filepath.Clean(l.root)+string(os.PathSeparator)) {
		return StoredFile{}, ErrUnsafeFile
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
		return StoredFile{}, err
	}
	if err := os.WriteFile(path, data, 0o640); err != nil {
		return StoredFile{}, err
	}
	return StoredFile{Key: key, Digest: hex.EncodeToString(digest[:]), MIME: declaredMIME, Size: int64(len(data))}, nil
}

func (l *Local) Open(ctx context.Context, key string) (io.ReadCloser, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	path := filepath.Join(l.root, filepath.Clean(key))
	if !strings.HasPrefix(path, filepath.Clean(l.root)+string(os.PathSeparator)) {
		return nil, ErrUnsafeFile
	}
	return os.Open(path)
}
