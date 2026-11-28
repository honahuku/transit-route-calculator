package feed

import (
	"archive/zip"
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

func archive(t *testing.T) []byte {
	t.Helper()
	var data bytes.Buffer
	w := zip.NewWriter(&data)
	for _, name := range []string{"agency.txt", "stops.txt", "routes.txt", "trips.txt", "stop_times.txt"} {
		f, err := w.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := f.Write([]byte("header\n")); err != nil {
			t.Fatal(err)
		}
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	return data.Bytes()
}

func TestUpdatePublishesBothFeeds(t *testing.T) {
	data := archive(t)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write(data)
	}))
	defer server.Close()
	dir := t.TempDir()
	if err := Update(context.Background(), server.Client(), dir, []Source{
		{Name: "train", URL: server.URL},
		{Name: "bus", URL: server.URL},
	}); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"train.zip", "bus.zip"} {
		got, err := os.ReadFile(filepath.Join(dir, "current", name))
		if err != nil || !bytes.Equal(got, data) {
			t.Fatalf("%s: incorrect contents: %v", name, err)
		}
	}
}

func TestFailedUpdateKeepsPreviousData(t *testing.T) {
	data := archive(t)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/bad" {
			http.Error(w, "unavailable", http.StatusServiceUnavailable)
			return
		}
		_, _ = w.Write(data)
	}))
	defer server.Close()
	dir := t.TempDir()
	sources := []Source{{Name: "train", URL: server.URL}, {Name: "bus", URL: server.URL}}
	if err := Update(context.Background(), server.Client(), dir, sources); err != nil {
		t.Fatal(err)
	}
	sources[1].URL = server.URL + "/bad"
	if err := Update(context.Background(), server.Client(), dir, sources); err == nil {
		t.Fatal("expected failure")
	}
	for _, name := range []string{"train.zip", "bus.zip"} {
		got, err := os.ReadFile(filepath.Join(dir, "current", name))
		if err != nil || !bytes.Equal(got, data) {
			t.Fatalf("%s: previous feed lost: %v", name, err)
		}
	}
}

func TestUpdateRejectsInvalidArchive(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("not a zip"))
	}))
	defer server.Close()
	if err := Update(context.Background(), server.Client(), t.TempDir(), []Source{{Name: "train", URL: server.URL}}); err == nil {
		t.Fatal("expected invalid archive error")
	}
}
