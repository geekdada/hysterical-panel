package api

import (
	"errors"
	"net/http"

	"ganigeorgiev.com/pocketbase/pocketbase/apis"
	"ganigeorgiev.com/pocketbase/pocketbase/core"
	"ganigeorgiev.com/pocketbase/pocketbase/tools/types"

	"hysterical-panel/internal/announcements"
)

func managementAnnouncement(rec *core.Record) (ManagementAnnouncement, error) {
	body := rec.GetString("html")
	markdown, err := announcements.HTMLToMarkdown(body)
	if err != nil {
		return ManagementAnnouncement{}, err
	}
	return ManagementAnnouncement{ManagedAnnouncement: managedAnnouncement(rec), HTML: body, Markdown: markdown}, nil
}

func respondManagementAnnouncement(e *core.RequestEvent, status int, rec *core.Record) error {
	out, err := managementAnnouncement(rec)
	if err != nil {
		return err
	}
	return e.JSON(status, out)
}

// managementAnnouncementBody returns nil when the request has no body field.
// External systems cannot produce the editor document, so the panel's editor
// loads the HTML instead (ADR-0018).
func managementAnnouncementBody(html, markdown *string) (*announcements.Body, error) {
	switch {
	case html != nil && markdown != nil:
		return nil, apis.NewBadRequestError("send either markdown or html, not both", nil)
	case markdown != nil:
		rendered, err := announcements.MarkdownToHTML(*markdown)
		if err != nil {
			return nil, announcementError(err)
		}
		return &announcements.Body{HTML: rendered}, nil
	case html != nil:
		return &announcements.Body{HTML: *html}, nil
	}
	return nil, nil
}

func (h *Handlers) mgmtListAnnouncements(e *core.RequestEvent) error {
	page, perPage := managementPage(e)
	recs, total, err := announcements.ListAllPage(h.app, page, perPage)
	if err != nil {
		return err
	}
	items := make([]ManagedAnnouncement, 0, len(recs))
	for _, rec := range recs {
		items = append(items, managedAnnouncement(rec))
	}
	return ok(e, ManagementAnnouncementListResponse{Items: items, Total: total, Page: page, PerPage: perPage})
}

func (h *Handlers) mgmtGetAnnouncement(e *core.RequestEvent) error {
	rec, err := h.app.FindRecordById(announcements.Collection, e.Request.PathValue("id"))
	if err != nil {
		return apis.NewNotFoundError("announcement not found", nil)
	}
	return respondManagementAnnouncement(e, http.StatusOK, rec)
}

func (h *Handlers) mgmtCreateAnnouncement(e *core.RequestEvent) error {
	var in ManagementAnnouncementCreateRequest
	if err := e.BindBody(&in); err != nil {
		return apis.NewBadRequestError("invalid body", err)
	}
	body, err := managementAnnouncementBody(in.HTML, in.Markdown)
	if err != nil {
		return err
	}
	if body == nil {
		return apis.NewBadRequestError("markdown or html is required", nil)
	}
	rec, err := announcements.Create(h.app, "", announcements.Input{
		Title: in.Title,
		Body:  *body,
		Flags: announcements.Flags{Pinned: in.Pinned, Hidden: in.Hidden},
	})
	if err != nil {
		return announcementError(err)
	}
	return respondManagementAnnouncement(e, http.StatusCreated, rec)
}

// mgmtUpdateAnnouncement reads, checks and saves in one transaction, so an
// edit made in the panel in between cannot slip past expected_updated.
func (h *Handlers) mgmtUpdateAnnouncement(e *core.RequestEvent) error {
	var in ManagementAnnouncementUpdateRequest
	if err := e.BindBody(&in); err != nil {
		return apis.NewBadRequestError("invalid body", err)
	}
	// Converted before the transaction, so long Markdown does not hold up other writes.
	body, err := managementAnnouncementBody(in.HTML, in.Markdown)
	if err != nil {
		return err
	}
	var rec *core.Record
	err = h.app.RunInTransaction(func(tx core.App) error {
		var err error
		rec, err = tx.FindRecordById(announcements.Collection, e.Request.PathValue("id"))
		if err != nil {
			return apis.NewNotFoundError("announcement not found", nil)
		}
		return applyManagementAnnouncementUpdate(tx, rec, in, body)
	})
	if err != nil {
		return err
	}
	return respondManagementAnnouncement(e, http.StatusOK, rec)
}

func applyManagementAnnouncementUpdate(app core.App, rec *core.Record, in ManagementAnnouncementUpdateRequest, body *announcements.Body) error {
	if err := checkExpectedUpdated(rec, in.ExpectedUpdated); err != nil {
		return err
	}
	err := announcements.Update(app, rec, announcements.Patch{
		Title: in.Title, Body: body, Pinned: in.Pinned, Hidden: in.Hidden,
	})
	// Without hidden in the request, the stored state caused the refusal.
	if errors.Is(err, announcements.ErrPinnedHidden) && in.Hidden == nil {
		return apis.NewApiError(http.StatusConflict, err.Error(), nil)
	}
	return announcementError(err)
}

func checkExpectedUpdated(rec *core.Record, raw *string) error {
	if raw == nil {
		return nil
	}
	expected, err := types.ParseDateTime(*raw)
	if err != nil || expected.IsZero() {
		return apis.NewBadRequestError("expected_updated must be a time", nil)
	}
	if !expected.Equal(rec.GetDateTime("updated")) {
		return apis.NewApiError(http.StatusConflict, "announcement changed since expected_updated", nil)
	}
	return nil
}
