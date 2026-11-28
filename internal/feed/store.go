// Package feed downloads and stores GTFS feeds.
package feed

import (
	"archive/zip"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// Source identifies a GTFS archive.
type Source struct {
	Name string
	URL  string
}

// OfficialSources are the publicly accessible feeds published by ODPT.
var OfficialSources = []Source{
	{Name: "train", URL: "https://api-public.odpt.org/api/v4/files/Toei/data/Toei-Train-GTFS.zip"},
	{Name: "bus", URL: "https://api-public.odpt.org/api/v4/files/Toei/data/ToeiBus-GTFS.zip"},
}

// Update downloads all feeds before atomically publishing the new snapshot.
func Update(ctx context.Context, client *http.Client, dir string, sources []Source) (err error) {
	if len(sources) == 0 {
		return fmt.Errorf("no feed sources")
	}
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	generation, err := os.MkdirTemp(dir, "snapshot-")
	if err != nil {
		return err
	}
	published := false
	defer func() {
		if !published {
			_ = os.RemoveAll(generation)
		}
	}()
	seen := make(map[string]bool)
	for _, source := range sources {
		if source.Name == "" || filepath.Base(source.Name) != source.Name || strings.ContainsAny(source.Name, `/\`) || seen[source.Name] {
			return fmt.Errorf("invalid or duplicate source name %q", source.Name)
		}
		seen[source.Name] = true
		if err := download(ctx, client, source, filepath.Join(generation, source.Name+".zip")); err != nil {
			return fmt.Errorf("%s: %w", source.Name, err)
		}
	}
	metadata := struct {
		DownloadedAt time.Time `json:"downloaded_at"`
		Sources      []Source  `json:"sources"`
	}{time.Now().UTC(), sources}
	data, err := json.MarshalIndent(metadata, "", "  ")
	if err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(generation, "metadata.json"), append(data, '\n'), 0600); err != nil {
		return err
	}
	link := generation + ".link"
	if err := os.Symlink(filepath.Base(generation), link); err != nil {
		return err
	}
	defer os.Remove(link)
	if err := os.Rename(link, filepath.Join(dir, "current")); err != nil {
		return err
	}
	published = true
	return nil
}

func download(ctx context.Context, client *http.Client, source Source, path string) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, source.URL, nil)
	if err != nil {
		return err
	}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("HTTP %s", resp.Status)
	}
	f, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		return err
	}
	const maxSize = 256 << 20
	n, copyErr := io.Copy(f, io.LimitReader(resp.Body, maxSize+1))
	closeErr := f.Close()
	if copyErr != nil {
		return copyErr
	}
	if closeErr != nil {
		return closeErr
	}
	if n > maxSize {
		return fmt.Errorf("archive exceeds size limit")
	}
	z, err := zip.OpenReader(path)
	if err != nil {
		return fmt.Errorf("invalid ZIP: %w", err)
	}
	defer z.Close()
	required := map[string]bool{"agency.txt": false, "stops.txt": false, "routes.txt": false, "trips.txt": false, "stop_times.txt": false}
	for _, f := range z.File {
		if _, ok := required[f.Name]; ok {
			required[f.Name] = true
		}
	}
	for name, found := range required {
		if !found {
			return fmt.Errorf("missing %s", name)
		}
	}
	return nil
}
