package api

import (
	"errors"
	"net/http"
	"strings"

	"ganigeorgiev.com/pocketbase/pocketbase/apis"
	"ganigeorgiev.com/pocketbase/pocketbase/core"

	"hysterical-panel/internal/announcements"
	"hysterical-panel/internal/uploads"
)

func managementPage(e *core.RequestEvent) (page, perPage int) {
	query := e.Request.URL.Query()
	return clampUserListPage(query.Get("page")), clampUserListPerPage(query.Get("per_page"))
}

func managementFile(stored uploads.Stored) ManagementFile {
	return ManagementFile{
		ID:      stored.ID,
		Name:    stored.Name,
		MIME:    stored.MIME,
		Size:    stored.Size,
		Path:    stored.Path,
		Created: stored.Created,
	}
}

func findUploadedFile(app core.App, id string) (*core.Record, error) {
	rec, err := app.FindRecordById(uploads.Collection, id)
	if err != nil {
		return nil, apis.NewNotFoundError("file not found", nil)
	}
	return rec, nil
}

func (h *Handlers) mgmtListFiles(e *core.RequestEvent) error {
	page, perPage := managementPage(e)
	files, total, err := uploads.List(h.app, page, perPage)
	if err != nil {
		return err
	}
	items := make([]ManagementFile, 0, len(files))
	for _, file := range files {
		items = append(items, managementFile(file))
	}
	return ok(e, ManagementFileListResponse{Items: items, Total: total, Page: page, PerPage: perPage})
}

func (h *Handlers) mgmtUploadFile(e *core.RequestEvent) error {
	stored, err := h.saveUpload(e, "")
	if err != nil {
		return err
	}
	return e.JSON(http.StatusCreated, managementFile(stored))
}

func (h *Handlers) mgmtGetFile(e *core.RequestEvent) error {
	rec, err := findUploadedFile(h.app, e.Request.PathValue("id"))
	if err != nil {
		return err
	}
	return ok(e, managementFile(uploads.FromRecord(rec)))
}

func (h *Handlers) mgmtRenameFile(e *core.RequestEvent) error {
	rec, err := findUploadedFile(h.app, e.Request.PathValue("id"))
	if err != nil {
		return err
	}
	var in ManagementFileUpdateRequest
	if err := e.BindBody(&in); err != nil {
		return apis.NewBadRequestError("invalid body", err)
	}
	err = uploads.Rename(h.app, rec, in.Name)
	if errors.Is(err, uploads.ErrNameRequired) || errors.Is(err, uploads.ErrNameTooLong) {
		return apis.NewBadRequestError(err.Error(), nil)
	}
	if err != nil {
		return err
	}
	return ok(e, managementFile(uploads.FromRecord(rec)))
}

// mgmtDeleteFile refuses to delete a file an Announcement still uses
// (ADR-0018). The check and the delete share a transaction, so an
// Announcement saved in between cannot be missed.
func (h *Handlers) mgmtDeleteFile(e *core.RequestEvent) error {
	err := h.app.RunInTransaction(func(tx core.App) error {
		rec, err := findUploadedFile(tx, e.Request.PathValue("id"))
		if err != nil {
			return err
		}
		usedBy, err := announcements.IDsContaining(tx, uploads.FolderPath(rec.Id))
		if err != nil {
			return err
		}
		if len(usedBy) > 0 {
			return apis.NewApiError(http.StatusConflict, "file is used by announcements: "+strings.Join(usedBy, ", "), nil)
		}
		return tx.Delete(rec)
	})
	if err != nil {
		return err
	}
	return ok(e, DeleteResponse{Deleted: true})
}
