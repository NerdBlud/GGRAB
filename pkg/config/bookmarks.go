package config

import (
	"encoding/json"
	"os"
	"path/filepath"
)

type Bookmark struct {
	Owner string `json:"owner"`
	Repo  string `json:"repo"`
	URL   string `json:"url"`
}

func getBookmarksPath() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".ggrab_bookmarks.json"), nil
}

func LoadBookmarks() ([]Bookmark, error) {
	path, err := getBookmarksPath()
	if err != nil {
		return nil, err
	}

	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return []Bookmark{}, nil
		}
		return nil, err
	}

	var b []Bookmark
	if err := json.Unmarshal(data, &b); err != nil {
		return nil, err
	}
	return b, nil
}

func SaveBookmark(owner, repo, url string) error {
	bookmarks, err := LoadBookmarks()
	if err != nil {
		return err
	}

	for _, b := range bookmarks {
		if b.Owner == owner && b.Repo == repo {
			return nil 
		}
	}

	bookmarks = append(bookmarks, Bookmark{Owner: owner, Repo: repo, URL: url})
	
	path, err := getBookmarksPath()
	if err != nil {
		return err
	}

	data, err := json.MarshalIndent(bookmarks, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(path, data, 0644)
}
