package download

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"sync"
)

type DownloadItem struct {
	RawURL   string
	SavePath string
}

type Manager struct {
	Concurrency int
}

func NewManager(concurrency int) *Manager {
	if concurrency <= 0 {
		concurrency = 5
	}
	return &Manager{Concurrency: concurrency}
}

type Progress struct {
	Item     DownloadItem
	Error    error
}

func (m *Manager) Download(items []DownloadItem, token string, progressCh chan<- Progress) {
	var wg sync.WaitGroup
	sem := make(chan struct{}, m.Concurrency)

	for _, item := range items {
		wg.Add(1)
		sem <- struct{}{}
		go func(it DownloadItem) {
			defer wg.Done()
			defer func() { <-sem }()

			err := downloadFile(it.RawURL, it.SavePath, token)
			if progressCh != nil {
				progressCh <- Progress{
					Item:  it,
					Error: err,
				}
			}
		}(item)
	}

	wg.Wait()
	if progressCh != nil {
		close(progressCh)
	}
}

func downloadFile(url, savePath, token string) error {

	dir := filepath.Dir(savePath)
	if err := os.MkdirAll(dir, os.ModePerm); err != nil {
		return err
	}

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return err
	}
	if token != "" {
		req.Header.Set("Authorization", "token "+token)
	}

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("failed to download %s: status %s", url, resp.Status)
	}

	out, err := os.Create(savePath)
	if err != nil {
		return err
	}
	defer out.Close()

	_, err = io.Copy(out, resp.Body)
	return err
}
