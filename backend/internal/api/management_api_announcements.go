package api

import (
	"errors"
	"net/http"

	"ganigeorgiev.com/pocketbase/pocketbase/apis"
	"ganigeorgiev.com/pocketbase/pocketbase/core"

	"hysterical-panel/internal/announcements"
)

func managementAnnouncement(rec *core.Record) ManagementAnnouncement {
	return ManagementAnnouncement{ManagedAnnouncement: managedAnnouncement(rec), HTML: rec.GetString("html")}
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
	return ok(e, managementAnnouncement(rec))
}

// mgmtCreateAnnouncement takes HTML only. External systems cannot produce the
// editor document, so the panel's editor loads the HTML instead (ADR-0018).
func (h *Handlers) mgmtCreateAnnouncement(e *core.RequestEvent) error {
	var in ManagementAnnouncementCreateRequest
	if err := e.BindBody(&in); err != nil {
		return apis.NewBadRequestError("invalid body", err)
	}
	rec, err := announcements.Create(h.app, "", announcements.Input{
		Title: in.Title,
		Body:  announcements.Body{HTML: in.HTML},
		Flags: announcements.Flags{Pinned: in.Pinned, Hidden: in.Hidden},
	})
	if err != nil {
		return announcementError(err)
	}
	return e.JSON(http.StatusCreated, managementAnnouncement(rec))
}

func (h *Handlers) mgmtUpdateAnnouncement(e *core.RequestEvent) error {
	rec, err := h.app.FindRecordById(announcements.Collection, e.Request.PathValue("id"))
	if err != nil {
		return apis.NewNotFoundError("announcement not found", nil)
	}
	var in ManagementAnnouncementUpdateRequest
	if err := e.BindBody(&in); err != nil {
		return apis.NewBadRequestError("invalid body", err)
	}
	patch := announcements.Patch{Title: in.Title, Pinned: in.Pinned, Hidden: in.Hidden}
	if in.HTML != nil {
		patch.Body = &announcements.Body{HTML: *in.HTML}
	}
	err = announcements.Update(h.app, rec, patch)
	// Without hidden in the request, the stored state caused the refusal.
	if errors.Is(err, announcements.ErrPinnedHidden) && in.Hidden == nil {
		return apis.NewApiError(http.StatusConflict, err.Error(), nil)
	}
	if err != nil {
		return announcementError(err)
	}
	return ok(e, managementAnnouncement(rec))
}
