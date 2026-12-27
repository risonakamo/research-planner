package data

import "time"

const (
	AttachmentImage  string = "image"
	AttachmentWeb    string = "web"
	AttachmentFolder string = "folder"
)

type Attachment struct {
	ID           string `json:"id"`
	Kind         string `json:"kind"`
	Path         string `json:"path,omitempty"`
	URL          string `json:"url,omitempty"`
	FolderPath   string `json:"folderPath,omitempty"`
	DisplayText  string `json:"displayText,omitempty"`
	OriginalName string `json:"originalName,omitempty"`
}

type ResearchItem struct {
	ID          string       `json:"id"`
	Name        string       `json:"name"`
	Description string       `json:"description"`
	CreatedAt   time.Time    `json:"createdAt"`
	UpdatedAt   time.Time    `json:"updatedAt"`
	Completed   bool         `json:"completed"`
	Attachments []Attachment `json:"attachments"`
}
