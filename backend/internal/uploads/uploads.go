// Package uploads stores files in the generic, unprotected files collection
// (ADR-0015). Anyone holding a file's path can download it without signing in.
package uploads

import (
	"errors"
	"mime"
	"net/url"
	"strings"
	"unicode/utf8"

	"ganigeorgiev.com/pocketbase/pocketbase/core"
	"ganigeorgiev.com/pocketbase/pocketbase/tools/filesystem"
)

const (
	Collection = "files"
	// PathPrefix is where PocketBase serves records of Collection.
	PathPrefix = "/api/files/" + Collection + "/"
	// MaxBytes mirrors the MaxSize of the file field.
	MaxBytes     = 1 << 30
	maxNameRunes = 255
	maxMIMEBytes = 255
	fallbackMIME = "application/octet-stream"
)

var (
	ErrTooLarge     = errors.New("file is too large")
	ErrNameRequired = errors.New("name is required")
	ErrNameTooLong  = errors.New("name is too long")
)

// Stored describes a saved file. Path is relative so stored content survives
// a change of API domain or CDN.
type Stored struct {
	ID      string
	Name    string
	MIME    string
	Size    int64
	Path    string
	Created string
}

func FromRecord(record *core.Record) Stored {
	return Stored{
		ID:      record.Id,
		Name:    record.GetString("name"),
		MIME:    record.GetString("mime"),
		Size:    int64(record.GetInt("size")),
		Path:    Path(record.Id, record.GetString("file")),
		Created: record.GetString("created"),
	}
}

// Save stores one uploaded file. declaredMIME comes from the client and only
// helps the editor choose between an inline image and a download link.
func Save(app core.App, uploadedBy string, file *filesystem.File, declaredMIME string) (Stored, error) {
	if file.Size > MaxBytes {
		return Stored{}, ErrTooLarge
	}
	collection, err := app.FindCollectionByNameOrId(Collection)
	if err != nil {
		return Stored{}, err
	}
	record := core.NewRecord(collection)
	record.Set("file", file)
	record.Set("name", displayName(file))
	record.Set("mime", normalizeMIME(declaredMIME))
	record.Set("size", file.Size)
	record.Set("uploaded_by", uploadedBy)
	if err := app.Save(record); err != nil {
		return Stored{}, err
	}
	return FromRecord(record), nil
}

// List returns one page of files, newest first, and the total count.
func List(app core.App, page, perPage int) ([]Stored, int, error) {
	total, err := app.CountRecords(Collection)
	if err != nil {
		return nil, 0, err
	}
	offset := (max(page, 1) - 1) * perPage
	records, err := app.FindRecordsByFilter(Collection, "", "-created,-id", perPage, offset)
	if err != nil {
		return nil, 0, err
	}
	files := make([]Stored, 0, len(records))
	for _, record := range records {
		files = append(files, FromRecord(record))
	}
	return files, int(total), nil
}

// Rename changes the listed name only. The path keeps the stored name, so
// content that links to the file stays valid (ADR-0018).
func Rename(app core.App, record *core.Record, raw string) error {
	name := strings.TrimSpace(raw)
	if name == "" {
		return ErrNameRequired
	}
	if utf8.RuneCountInString(name) > maxNameRunes {
		return ErrNameTooLong
	}
	record.Set("name", name)
	return app.Save(record)
}

// FolderPath starts the path of every address that serves the file.
func FolderPath(recordID string) string {
	return PathPrefix + recordID + "/"
}

// Path is the relative download path of a stored file.
func Path(recordID, storedName string) string {
	return FolderPath(recordID) + url.PathEscape(storedName)
}

// displayName keeps the uploader's file name for link text, capped to the
// field limit. A blank name falls back to the stored one.
func displayName(file *filesystem.File) string {
	name := strings.TrimSpace(file.OriginalName)
	if name == "" {
		return file.Name
	}
	if utf8.RuneCountInString(name) > maxNameRunes {
		name = string([]rune(name)[:maxNameRunes])
	}
	return name
}

func normalizeMIME(declared string) string {
	mediaType, _, err := mime.ParseMediaType(strings.TrimSpace(declared))
	if err != nil || len(mediaType) > maxMIMEBytes {
		return fallbackMIME
	}
	return mediaType
}
