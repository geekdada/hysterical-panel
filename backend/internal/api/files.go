package api

import (
	"errors"
	"net/http"

	"ganigeorgiev.com/pocketbase/pocketbase/apis"
	"ganigeorgiev.com/pocketbase/pocketbase/core"

	"hysterical-panel/internal/uploads"
)

// uploadBodyLimit leaves room for the multipart framing around a file of the
// largest allowed size. It replaces PocketBase's default 32 MiB limit on the
// upload route only.
const uploadBodyLimit = uploads.MaxBytes + 1<<20

const uploadFormField = "file"

func (h *Handlers) uploadFile(e *core.RequestEvent) error {
	stored, err := h.saveUpload(e, e.Auth.Id)
	if err != nil {
		return err
	}
	return ok(e, UploadedFile{ID: stored.ID, Name: stored.Name, MIME: stored.MIME, Size: stored.Size, Path: stored.Path})
}

// saveUpload stores the single file of a multipart request. uploadedBy is
// empty when no panel User made the request.
func (h *Handlers) saveUpload(e *core.RequestEvent, uploadedBy string) (uploads.Stored, error) {
	files, err := e.FindUploadedFiles(uploadFormField)
	if errors.Is(err, http.ErrMissingFile) {
		return uploads.Stored{}, apis.NewBadRequestError("file is required", nil)
	}
	if err != nil {
		return uploads.Stored{}, apis.NewBadRequestError("invalid upload", err)
	}
	if len(files) != 1 {
		return uploads.Stored{}, apis.NewBadRequestError("upload one file at a time", nil)
	}
	stored, err := uploads.Save(h.app, uploadedBy, files[0], declaredUploadMIME(e))
	if errors.Is(err, uploads.ErrTooLarge) {
		return uploads.Stored{}, apis.NewApiError(http.StatusRequestEntityTooLarge, err.Error(), nil)
	}
	if err != nil {
		return uploads.Stored{}, apis.NewBadRequestError("failed to save file", err)
	}
	return stored, nil
}

// declaredUploadMIME reads the part's Content-Type, which the browser sets
// from the file's type. PocketBase drops part headers when it builds files.
func declaredUploadMIME(e *core.RequestEvent) string {
	form := e.Request.MultipartForm
	if form == nil || len(form.File[uploadFormField]) == 0 {
		return ""
	}
	return form.File[uploadFormField][0].Header.Get("Content-Type")
}
