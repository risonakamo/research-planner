package data

import (
	"encoding/json"
	"errors"
	"fmt"
	"mime"
	"os"
	"path/filepath"
	"strings"
	"sync"
)

type Store struct {
	dataDirectory  string
	imageDirectory string
	dataFile       string
	mutex          sync.Mutex
}

func NewStore(dataDirectory string) (*Store, error) {
	var store *Store = &Store{
		dataDirectory:  dataDirectory,
		imageDirectory: filepath.Join(dataDirectory, "images"),
		dataFile:       filepath.Join(dataDirectory, "data.json"),
	}

	if err := os.MkdirAll(store.imageDirectory, 0755); err != nil {
		return nil, fmt.Errorf("create data directories: %w", err)
	}

	var dataFileInfo os.FileInfo
	var statErr error
	dataFileInfo, statErr = os.Stat(store.dataFile)
	if errors.Is(statErr, os.ErrNotExist) {
		if err := os.WriteFile(store.dataFile, []byte("[]\n"), 0644); err != nil {
			return nil, fmt.Errorf("create data file: %w", err)
		}
	} else if statErr != nil {
		return nil, fmt.Errorf("inspect data file: %w", statErr)
	} else if dataFileInfo.IsDir() {
		return nil, fmt.Errorf("data file path %q is a directory", store.dataFile)
	}

	return store, nil
}

func (store *Store) ReadItems() ([]ResearchItem, error) {
	store.mutex.Lock()
	defer store.mutex.Unlock()
	return store.readItems()
}

func (store *Store) WriteItems(items []ResearchItem) error {
	store.mutex.Lock()
	defer store.mutex.Unlock()
	return store.writeItems(items)
}

func (store *Store) UpdateItems(update func([]ResearchItem) ([]ResearchItem, error)) error {
	store.mutex.Lock()
	defer store.mutex.Unlock()

	var items []ResearchItem
	var err error
	items, err = store.readItems()
	if err != nil {
		return err
	}
	items, err = update(items)
	if err != nil {
		return err
	}
	return store.writeItems(items)
}

func (store *Store) SaveImage(imageID string, originalName string, mediaType string, imageBytes []byte) (Attachment, error) {
	var extension string = imageExtension(originalName, mediaType)
	var relativePath string = filepath.ToSlash(filepath.Join("images", imageID+extension))
	var absolutePath string = filepath.Join(store.dataDirectory, filepath.FromSlash(relativePath))
	if err := os.WriteFile(absolutePath, imageBytes, 0644); err != nil {
		return Attachment{}, fmt.Errorf("save image: %w", err)
	}

	return Attachment{
		ID:           imageID,
		Kind:         AttachmentImage,
		Path:         relativePath,
		OriginalName: filepath.Base(originalName),
	}, nil
}

func (store *Store) ImagePath(imageID string) (string, error) {
	if !isGeneratedID(imageID) {
		return "", errors.New("invalid image ID")
	}

	var entries []os.DirEntry
	var err error
	entries, err = os.ReadDir(store.imageDirectory)
	if err != nil {
		return "", fmt.Errorf("read image directory: %w", err)
	}

	var imagePrefix string = imageID + "."
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasPrefix(entry.Name(), imagePrefix) {
			continue
		}
		return filepath.Join(store.imageDirectory, entry.Name()), nil
	}

	return "", os.ErrNotExist
}

func (store *Store) readItems() ([]ResearchItem, error) {
	var fileBytes []byte
	var err error
	fileBytes, err = os.ReadFile(store.dataFile)
	if err != nil {
		return nil, fmt.Errorf("read data file: %w", err)
	}

	var items []ResearchItem
	if err = json.Unmarshal(fileBytes, &items); err != nil {
		return nil, fmt.Errorf("decode data file: %w", err)
	}
	if items == nil {
		items = []ResearchItem{}
	}
	return items, nil
}

func (store *Store) writeItems(items []ResearchItem) error {
	var fileBytes []byte
	var err error
	fileBytes, err = json.MarshalIndent(items, "", "  ")
	if err != nil {
		return fmt.Errorf("encode data file: %w", err)
	}
	fileBytes = append(fileBytes, '\n')
	if err = os.WriteFile(store.dataFile, fileBytes, 0644); err != nil {
		return fmt.Errorf("write data file: %w", err)
	}
	return nil
}

func imageExtension(originalName string, mediaType string) string {
	var extension string = strings.ToLower(filepath.Ext(originalName))
	switch extension {
	case ".png", ".jpg", ".jpeg", ".gif", ".webp":
		return extension
	}

	var extensions []string
	var extensionErr error
	if extensions, extensionErr = mime.ExtensionsByType(mediaType); extensionErr == nil && len(extensions) > 0 {
		for _, candidate := range extensions {
			var normalized string = strings.ToLower(candidate)
			switch normalized {
			case ".png", ".jpg", ".jpeg", ".gif", ".webp":
				return normalized
			}
		}
	}
	return ".img"
}

func isGeneratedID(value string) bool {
	if len(value) != 32 {
		return false
	}
	for _, character := range value {
		if (character < '0' || character > '9') && (character < 'a' || character > 'f') {
			return false
		}
	}
	return true
}
