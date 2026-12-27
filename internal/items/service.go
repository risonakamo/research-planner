package items

import (
	"crypto/rand"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"mime"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"research-planner/internal/data"
)

type Service struct {
	store      *data.Store
	httpClient *http.Client
}

func NewService(store *data.Store) *Service {
	return &Service{
		store: store,
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

func (service *Service) GetItems() ([]data.ResearchItem, error) {
	return service.store.ReadItems()
}

func (service *Service) CreateItem(item data.ResearchItem) (data.ResearchItem, error) {
	var err error
	var trimmedName string = strings.TrimSpace(item.Name)
	if trimmedName == "" {
		return data.ResearchItem{}, errors.New("a name is required")
	}

	var now time.Time = time.Now()
	item.ID, err = newID()
	if err != nil {
		return data.ResearchItem{}, err
	}
	item.Name = trimmedName
	item.CreatedAt = now
	item.UpdatedAt = now
	item.Completed = false
	if item.Attachments == nil {
		item.Attachments = []data.Attachment{}
	}
	for index := range item.Attachments {
		if item.Attachments[index].ID == "" {
			item.Attachments[index].ID, err = newID()
			if err != nil {
				return data.ResearchItem{}, err
			}
		}
		if err := validateAttachment(item.Attachments[index]); err != nil {
			return data.ResearchItem{}, err
		}
	}

	err = service.store.UpdateItems(func(items []data.ResearchItem) ([]data.ResearchItem, error) {
		return append([]data.ResearchItem{item}, items...), nil
	})
	if err != nil {
		return data.ResearchItem{}, err
	}
	return item, nil
}

func (service *Service) UpdateItem(item data.ResearchItem) (data.ResearchItem, error) {
	var err error
	var trimmedName string = strings.TrimSpace(item.Name)
	if trimmedName == "" {
		return data.ResearchItem{}, errors.New("a name is required")
	}

	var updatedItem data.ResearchItem
	var now time.Time = time.Now()
	for index := range item.Attachments {
		if item.Attachments[index].ID == "" {
			item.Attachments[index].ID, err = newID()
			if err != nil {
				return data.ResearchItem{}, err
			}
		}
		if err := validateAttachment(item.Attachments[index]); err != nil {
			return data.ResearchItem{}, err
		}
	}
	err = service.store.UpdateItems(func(items []data.ResearchItem) ([]data.ResearchItem, error) {
		for index, existingItem := range items {
			if existingItem.ID == item.ID {
				item.Name = trimmedName
				item.CreatedAt = existingItem.CreatedAt
				item.UpdatedAt = now
				if item.Attachments == nil {
					item.Attachments = []data.Attachment{}
				}
				items[index] = item
				updatedItem = item
				return items, nil
			}
		}
		return nil, fmt.Errorf("research item %q was not found", item.ID)
	})
	if err != nil {
		return data.ResearchItem{}, err
	}
	return updatedItem, nil
}

func (service *Service) SetCompleted(itemID string, completed bool) error {
	var now time.Time = time.Now()
	return service.store.UpdateItems(func(items []data.ResearchItem) ([]data.ResearchItem, error) {
		for index := range items {
			if items[index].ID == itemID {
				items[index].Completed = completed
				items[index].UpdatedAt = now
				return items, nil
			}
		}
		return nil, fmt.Errorf("research item %q was not found", itemID)
	})
}

func (service *Service) AddAttachment(itemID string, attachment data.Attachment) (data.Attachment, error) {
	if attachment.ID == "" {
		var err error
		attachment.ID, err = newID()
		if err != nil {
			return data.Attachment{}, err
		}
	}
	if err := validateAttachment(attachment); err != nil {
		return data.Attachment{}, err
	}

	var now time.Time = time.Now()
	var err error = service.store.UpdateItems(func(items []data.ResearchItem) ([]data.ResearchItem, error) {
		for index := range items {
			if items[index].ID == itemID {
				items[index].Attachments = append(items[index].Attachments, attachment)
				items[index].UpdatedAt = now
				return items, nil
			}
		}
		return nil, fmt.Errorf("research item %q was not found", itemID)
	})
	if err != nil {
		return data.Attachment{}, err
	}
	return attachment, nil
}

func (service *Service) RemoveAttachment(itemID string, attachmentID string) error {
	var now time.Time = time.Now()
	return service.store.UpdateItems(func(items []data.ResearchItem) ([]data.ResearchItem, error) {
		for itemIndex := range items {
			if items[itemIndex].ID != itemID {
				continue
			}
			var keptAttachments []data.Attachment = make([]data.Attachment, 0, len(items[itemIndex].Attachments))
			for _, attachment := range items[itemIndex].Attachments {
				if attachment.ID != attachmentID {
					keptAttachments = append(keptAttachments, attachment)
				}
			}
			items[itemIndex].Attachments = keptAttachments
			items[itemIndex].UpdatedAt = now
			return items, nil
		}
		return nil, fmt.Errorf("research item %q was not found", itemID)
	})
}

func (service *Service) NewWebLink(rawURL string, displayText string) (data.Attachment, error) {
	var parsedURL *url.URL
	var err error
	parsedURL, err = url.Parse(strings.TrimSpace(rawURL))
	if err != nil || (parsedURL.Scheme != "http" && parsedURL.Scheme != "https") || parsedURL.Host == "" {
		return data.Attachment{}, errors.New("enter a valid http or https URL")
	}
	var attachmentID string
	attachmentID, err = newID()
	if err != nil {
		return data.Attachment{}, err
	}
	return data.Attachment{
		ID:          attachmentID,
		Kind:        data.AttachmentWeb,
		URL:         parsedURL.String(),
		DisplayText: strings.TrimSpace(displayText),
	}, nil
}

func (service *Service) NewFolderLink(folderPath string, displayText string) (data.Attachment, error) {
	if strings.TrimSpace(folderPath) == "" {
		return data.Attachment{}, errors.New("folder path is required")
	}
	var absolutePath string
	var err error
	absolutePath, err = filepath.Abs(strings.TrimSpace(folderPath))
	if err != nil {
		return data.Attachment{}, fmt.Errorf("resolve folder path: %w", err)
	}
	var attachmentID string
	attachmentID, err = newID()
	if err != nil {
		return data.Attachment{}, err
	}
	return data.Attachment{
		ID:          attachmentID,
		Kind:        data.AttachmentFolder,
		FolderPath:  absolutePath,
		DisplayText: strings.TrimSpace(displayText),
	}, nil
}

func (service *Service) ImportImage(fileName string, mediaType string, encodedImage string) (data.Attachment, error) {
	var imageBytes []byte
	var err error
	imageBytes, err = base64.StdEncoding.DecodeString(encodedImage)
	if err != nil {
		return data.Attachment{}, fmt.Errorf("decode image data: %w", err)
	}
	if len(imageBytes) == 0 {
		return data.Attachment{}, errors.New("image file is empty")
	}
	return service.saveImage(fileName, mediaType, imageBytes)
}

func (service *Service) saveImage(fileName string, mediaType string, imageBytes []byte) (data.Attachment, error) {
	if len(imageBytes) == 0 {
		return data.Attachment{}, errors.New("image file is empty")
	}
	var imageID string
	var err error
	imageID, err = newID()
	if err != nil {
		return data.Attachment{}, err
	}
	return service.store.SaveImage(imageID, fileName, mediaType, imageBytes)
}

func (service *Service) ImportImageFromURL(rawURL string) (data.Attachment, error) {
	var parsedURL *url.URL
	var err error
	parsedURL, err = url.Parse(strings.TrimSpace(rawURL))
	if err != nil || (parsedURL.Scheme != "http" && parsedURL.Scheme != "https") || parsedURL.Host == "" {
		return data.Attachment{}, errors.New("image URL must use http or https")
	}

	var request *http.Request
	request, err = http.NewRequest(http.MethodGet, parsedURL.String(), nil)
	if err != nil {
		return data.Attachment{}, fmt.Errorf("create image request: %w", err)
	}
	request.Header.Set("User-Agent", "ResearchPlanner/1.0")

	var response *http.Response
	response, err = service.httpClient.Do(request)
	if err != nil {
		return data.Attachment{}, fmt.Errorf("download image: %w", err)
	}
	defer response.Body.Close()
	if response.StatusCode < 200 || response.StatusCode >= 300 {
		return data.Attachment{}, fmt.Errorf("download image returned %s", response.Status)
	}

	var mediaType string = strings.TrimSpace(strings.Split(response.Header.Get("Content-Type"), ";")[0])
	if !strings.HasPrefix(strings.ToLower(mediaType), "image/") {
		return data.Attachment{}, errors.New("dropped URL did not return an image")
	}
	var imageBytes []byte
	imageBytes, err = io.ReadAll(response.Body)
	if err != nil {
		return data.Attachment{}, fmt.Errorf("read downloaded image: %w", err)
	}
	var fileName string = filepath.Base(parsedURL.Path)
	if fileName == "." || fileName == "/" || fileName == "" {
		fileName = "online-image"
	}
	return service.saveImage(fileName, mediaType, imageBytes)
}

func (service *Service) ImportDroppedPath(droppedPath string) (data.Attachment, error) {
	var absolutePath string
	var err error
	absolutePath, err = filepath.Abs(droppedPath)
	if err != nil {
		return data.Attachment{}, fmt.Errorf("resolve dropped path: %w", err)
	}

	var fileInfo os.FileInfo
	fileInfo, err = os.Stat(absolutePath)
	if err != nil {
		return data.Attachment{}, fmt.Errorf("inspect dropped path: %w", err)
	}
	if fileInfo.IsDir() {
		return service.NewFolderLink(absolutePath, "")
	}

	var imageBytes []byte
	imageBytes, err = os.ReadFile(absolutePath)
	if err != nil {
		return data.Attachment{}, fmt.Errorf("read dropped file: %w", err)
	}
	var mediaType string = mime.TypeByExtension(filepath.Ext(absolutePath))
	if mediaType == "" && len(imageBytes) > 0 {
		mediaType = http.DetectContentType(imageBytes)
	}
	return service.saveImage(filepath.Base(absolutePath), mediaType, imageBytes)
}

func (service *Service) OpenWebURL(rawURL string) error {
	var attachment data.Attachment = data.Attachment{Kind: data.AttachmentWeb, URL: rawURL}
	if err := validateAttachment(attachment); err != nil {
		return err
	}
	if err := exec.Command("rundll32.exe", "url.dll,FileProtocolHandler", rawURL).Start(); err != nil {
		return fmt.Errorf("open URL: %w", err)
	}
	return nil
}

func (service *Service) OpenFolder(folderPath string) error {
	if strings.TrimSpace(folderPath) == "" {
		return errors.New("folder path is empty")
	}
	var folderInfo os.FileInfo
	var err error
	folderInfo, err = os.Stat(folderPath)
	if err != nil {
		return fmt.Errorf("folder is unavailable: %w", err)
	}
	if !folderInfo.IsDir() {
		return errors.New("stored folder path is not a folder")
	}
	if err := exec.Command("explorer.exe", folderPath).Start(); err != nil {
		return fmt.Errorf("open folder: %w", err)
	}
	return nil
}

func validateAttachment(attachment data.Attachment) error {
	switch attachment.Kind {
	case data.AttachmentImage:
		if attachment.ID == "" || !strings.HasPrefix(filepath.ToSlash(attachment.Path), "images/") {
			return errors.New("invalid image attachment")
		}
	case data.AttachmentWeb:
		var parsedURL *url.URL
		var err error
		parsedURL, err = url.Parse(strings.TrimSpace(attachment.URL))
		if err != nil || (parsedURL.Scheme != "http" && parsedURL.Scheme != "https") || parsedURL.Host == "" {
			return errors.New("enter a valid http or https URL")
		}
	case data.AttachmentFolder:
		if strings.TrimSpace(attachment.FolderPath) == "" || !filepath.IsAbs(attachment.FolderPath) {
			return errors.New("folder path must be absolute")
		}
	default:
		return errors.New("unsupported attachment type")
	}
	return nil
}

func newID() (string, error) {
	var randomBytes [16]byte
	var err error
	if _, err = rand.Read(randomBytes[:]); err != nil {
		return "", fmt.Errorf("generate ID: %w", err)
	}
	return hex.EncodeToString(randomBytes[:]), nil
}
