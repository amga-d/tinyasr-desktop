package models

import (
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

func TestCatalog(t *testing.T) {
	for code, name := range Languages {
		if name == "" || packs[code] == "" {
			t.Fatal(code)
		}
		if Bundled(code) {
			continue
		}
		p := catalog[packs[code]]
		sum, err := hex.DecodeString(p.digest)
		if err != nil || len(sum) != sha256.Size || p.size <= 0 {
			t.Fatal(code, p)
		}
	}
	if Path("app", "user", "en") != filepath.Join("app", "models", "en-ru-uk.tzf") || Path("app", "user", "../bad") != "" {
		t.Fatal("invalid resolution")
	}
}

func TestPackLifecycle(t *testing.T) {
	dir := t.TempDir()
	dest := Path("", dir, "fr")
	var b bytes.Buffer
	z := gzip.NewWriter(&b)
	z.Write([]byte("sample"))
	if err := z.Close(); err != nil {
		t.Fatal(err)
	}
	p := pack{int64(b.Len()), fmt.Sprintf("%x", sha256.Sum256(b.Bytes()))}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.Write(b.Bytes()) }))
	defer server.Close()
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	if err := p.download(ctx, server.URL, dest, func(int) { cancel() }); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
	bad := p
	bad.digest = "wrong"
	if err := bad.download(t.Context(), server.URL, dest, func(int) {}); !errors.Is(err, ErrIntegrity) {
		t.Fatal(err)
	}
	files, err := os.ReadDir(filepath.Dir(dest))
	if err != nil || len(files) != 0 {
		t.Fatal(files, err)
	}
	progress := 0
	if err := p.download(t.Context(), server.URL, dest, func(n int) { progress = n }); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(dest)
	if err != nil || string(data) != "sample" || progress != 100 || AvailableOrEnglish(dir, "de") != "de" {
		t.Fatal(progress, string(data), err)
	}
	if Remove(dir, "fr", "de") == nil || Remove(dir, "en", "fr") == nil {
		t.Fatal("removed protected pack")
	}
	if err := Remove(dir, "de", "en"); err != nil || AvailableOrEnglish(dir, "fr") != "en" {
		t.Fatal(err)
	}
}
