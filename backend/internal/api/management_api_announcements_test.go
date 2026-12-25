package api

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"ganigeorgiev.com/pocketbase/pocketbase/apis"
	"ganigeorgiev.com/pocketbase/pocketbase/core"
	"github.com/getkin/kin-openapi/openapi3"

	"hysterical-panel/internal/uploads"
)

// mgmtClient sends requests through the real router with a valid token and
// checks each response against the Management API spec.
type mgmtClient struct {
	t   *testing.T
	app core.App
	mux http.Handler
	doc *openapi3.T
}

func newMgmtClient(t *testing.T) mgmtClient {
	t.Helper()
	app := newMigratedTestApp(t)
	settings, err := (&Handlers{app: app}).settingsRecord()
	if err != nil {
		t.Fatal(err)
	}
	settings.Set("management_api_enabled", true)
	settings.Set("management_api_token_hash", hashManagementAPIToken("good-token"))
	if err := app.Save(settings); err != nil {
		t.Fatal(err)
	}
	return mgmtClient{t: t, app: app, mux: newAnnouncementMux(t, app), doc: loadManagementSpec(t)}
}

func (c mgmtClient) send(method, template, id string, body io.Reader, contentType string, want int) *httptest.ResponseRecorder {
	c.t.Helper()
	path, query, _ := strings.Cut(template, "?")
	req := httptest.NewRequest(method, strings.Replace(template, "{id}", id, 1), body)
	req.Header.Set("Content-Type", contentType)
	req.Header.Set("Authorization", "Bearer good-token")
	res := httptest.NewRecorder()
	c.mux.ServeHTTP(res, req)
	if res.Code != want {
		c.t.Fatalf("%s %s?%s = %d, want %d: %s", method, path, query, res.Code, want, res.Body.String())
	}
	documented := c.doc.Paths.Find(path).GetOperation(method).Responses.Status(want)
	if documented == nil {
		c.t.Fatalf("%s %s returned undocumented status %d", method, path, want)
	}
	schema := documented.Value.Content.Get("application/json").Schema.Value
	decoded := decodeBody[any](c.t, res)
	if err := schema.VisitJSON(decoded); err != nil {
		c.t.Fatalf("%s %s body does not match the spec: %v", method, path, err)
	}
	assertNoUndocumentedKeys(c.t, method+" "+path, schema, decoded)
	return res
}

func (c mgmtClient) json(method, template, id string, body map[string]any, want int) *httptest.ResponseRecorder {
	c.t.Helper()
	raw, err := json.Marshal(body)
	if err != nil {
		c.t.Fatal(err)
	}
	return c.send(method, template, id, bytes.NewReader(raw), "application/json", want)
}

func (c mgmtClient) upload(name, mime string, content io.Reader) ManagementFile {
	c.t.Helper()
	body, contentType := multipartUpload(c.t, name, mime, content)
	res := c.send(http.MethodPost, "/api/mgmt/files", "", body, contentType, http.StatusCreated)
	return decodeBody[ManagementFile](c.t, res)
}

const (
	mgmtAnnouncements = "/api/mgmt/announcements"
	mgmtAnnouncement  = "/api/mgmt/announcements/{id}"
	mgmtFiles         = "/api/mgmt/files"
	mgmtFile          = "/api/mgmt/files/{id}"
)

func TestMgmtAnnouncementLifecycle(t *testing.T) {
	c := newMgmtClient(t)
	created := decodeBody[ManagementAnnouncement](t, c.json(http.MethodPost, mgmtAnnouncements, "", map[string]any{
		"title": " Maintenance ", "html": `<p>Hi</p><img src="https://example.com/a.png"><script>x</script>`, "pinned": true,
	}, http.StatusCreated))
	if created.Title != "Maintenance" || created.HTML != "<p>Hi</p>" || !created.Pinned {
		t.Fatalf("created = %+v", created)
	}

	c.json(http.MethodPatch, mgmtAnnouncement, created.ID, map[string]any{"pinned": true, "hidden": true}, http.StatusBadRequest)
	hidden := decodeBody[ManagementAnnouncement](t, c.json(http.MethodPatch, mgmtAnnouncement, created.ID, map[string]any{"hidden": true}, http.StatusOK))
	if !hidden.Hidden || hidden.Pinned || hidden.HTML != "<p>Hi</p>" {
		t.Fatalf("hidden = %+v", hidden)
	}
	c.json(http.MethodPatch, mgmtAnnouncement, created.ID, map[string]any{"pinned": true}, http.StatusConflict)
	c.json(http.MethodPatch, mgmtAnnouncement, created.ID, map[string]any{"html": "<p></p>"}, http.StatusBadRequest)

	got := decodeBody[ManagementAnnouncement](t, c.json(http.MethodGet, mgmtAnnouncement, created.ID, nil, http.StatusOK))
	if got.ID != created.ID || !got.Hidden {
		t.Fatalf("hidden announcement detail = %+v", got)
	}
	list := decodeBody[ManagementAnnouncementListResponse](t, c.json(http.MethodGet, mgmtAnnouncements+"?page=1&per_page=50", "", nil, http.StatusOK))
	if list.Total != 1 || list.PerPage != 50 || len(list.Items) != 1 || !list.Items[0].Hidden {
		t.Fatalf("list = %+v", list)
	}

	c.json(http.MethodDelete, mgmtAnnouncement, created.ID, nil, http.StatusOK)
	c.json(http.MethodGet, mgmtAnnouncement, created.ID, nil, http.StatusNotFound)
	c.json(http.MethodPatch, mgmtAnnouncement, created.ID, map[string]any{}, http.StatusNotFound)
	c.json(http.MethodDelete, mgmtAnnouncement, created.ID, nil, http.StatusNotFound)
}

func TestMgmtCreateAnnouncementRejectsInvalidInput(t *testing.T) {
	c := newMgmtClient(t)
	for name, body := range map[string]map[string]any{
		"no title":      {"html": "<p>x</p>"},
		"no body":       {"title": "t"},
		"both bodies":   {"title": "t", "html": "<p>x</p>", "markdown": "x"},
		"empty body":    {"title": "t", "markdown": "<!-- x -->"},
		"pinned hidden": {"title": "t", "html": "<p>x</p>", "pinned": true, "hidden": true},
	} {
		t.Run(name, func(t *testing.T) {
			c.json(http.MethodPost, mgmtAnnouncements, "", body, http.StatusBadRequest)
		})
	}
}

// The panel editor falls back to the HTML when the editor document is empty,
// so an external edit must not leave the old document behind.
func TestMgmtHTMLEditClearsPanelEditorDocument(t *testing.T) {
	c := newMgmtClient(t)
	h := &Handlers{app: c.app}
	admin := newAnnouncementAdmin(t, c.app)
	created := createTestAnnouncement(t, h, admin, announcementBodyFor("Panel"))
	panelDetail := func() ManagedAnnouncementDetail {
		e, rec := panelEvent(t, c.app, http.MethodGet, "/api/panel/announcements/manage/"+created.ID, created.ID, nil, admin)
		if err := h.getManagedAnnouncement(e); err != nil {
			t.Fatal(err)
		}
		return decodeBody[ManagedAnnouncementDetail](t, rec)
	}

	c.json(http.MethodPatch, mgmtAnnouncement, created.ID, map[string]any{"title": "Renamed"}, http.StatusOK)
	if got := panelDetail(); got.Content["type"] != "doc" {
		t.Fatalf("title edit dropped the editor document: %+v", got)
	}
	c.json(http.MethodPatch, mgmtAnnouncement, created.ID, map[string]any{"html": "<p>New</p>"}, http.StatusOK)
	if got := panelDetail(); got.HTML != "<p>New</p>" || got.Content == nil || len(got.Content) != 0 {
		t.Fatalf("after html edit = %+v", got)
	}
}

func TestMgmtEditPanelAnnouncementAsMarkdown(t *testing.T) {
	c := newMgmtClient(t)
	h := &Handlers{app: c.app}
	body := announcementBodyFor("Panel")
	image := `<img src="/api/files/files/abcdefghij12345/a.png" width="300">`
	body["html"] = "<p><strong>注意：</strong>02:00 开始</p>" + image
	created := createTestAnnouncement(t, h, newAnnouncementAdmin(t, c.app), body)

	read := decodeBody[ManagementAnnouncement](t, c.json(http.MethodGet, mgmtAnnouncement, created.ID, nil, http.StatusOK))
	if want := "**注意：**02:00 开始\n\n" + image; read.Markdown != want {
		t.Fatalf("markdown = %q, want %q", read.Markdown, want)
	}
	// updated has millisecond precision, and the requests here take less.
	time.Sleep(2 * time.Millisecond)
	edit := map[string]any{"markdown": strings.Replace(read.Markdown, "02:00", "03:00", 1), "expected_updated": read.Updated}
	saved := decodeBody[ManagementAnnouncement](t, c.json(http.MethodPatch, mgmtAnnouncement, created.ID, edit, http.StatusOK))
	if !strings.Contains(saved.HTML, "<strong>注意：</strong>03:00 开始") || !strings.Contains(saved.HTML, image) || saved.Created != read.Created {
		t.Fatalf("saved = %+v", saved)
	}

	// The same edit now carries the updated value from before the first save.
	edit["title"] = "Stale"
	c.json(http.MethodPatch, mgmtAnnouncement, created.ID, edit, http.StatusConflict)
	for _, invalid := range []map[string]any{{"expected_updated": "yesterday"}, {"expected_updated": ""}, {"html": "<p>x</p>", "markdown": "x"}} {
		c.json(http.MethodPatch, mgmtAnnouncement, created.ID, invalid, http.StatusBadRequest)
	}
	if got := decodeBody[ManagementAnnouncement](t, c.json(http.MethodGet, mgmtAnnouncement, created.ID, nil, http.StatusOK)); got != saved {
		t.Fatalf("rejected edits changed the announcement: %+v, want %+v", got, saved)
	}
}

func TestMgmtFileLifecycle(t *testing.T) {
	c := newMgmtClient(t)
	file := c.upload("Report.pdf", "application/pdf", strings.NewReader("%PDF-1.4"))
	if file.Name != "Report.pdf" || file.MIME != "application/pdf" || file.Size != 8 || file.Created == "" {
		t.Fatalf("uploaded = %+v", file)
	}

	renamed := decodeBody[ManagementFile](t, c.json(http.MethodPatch, mgmtFile, file.ID, map[string]any{"name": " Q2.pdf "}, http.StatusOK))
	if renamed.Name != "Q2.pdf" || renamed.Path != file.Path {
		t.Fatalf("renamed = %+v, want the same path %q", renamed, file.Path)
	}
	for _, body := range []map[string]any{{}, {"name": " "}, {"name": strings.Repeat("a", 256)}} {
		c.json(http.MethodPatch, mgmtFile, file.ID, body, http.StatusBadRequest)
	}
	if got := decodeBody[ManagementFile](t, c.json(http.MethodGet, mgmtFile, file.ID, nil, http.StatusOK)); got != renamed {
		t.Fatalf("detail = %+v, want %+v", got, renamed)
	}
	list := decodeBody[ManagementFileListResponse](t, c.json(http.MethodGet, mgmtFiles, "", nil, http.StatusOK))
	if list.Total != 1 || list.Page != 1 || list.PerPage != 25 || len(list.Items) != 1 || list.Items[0] != renamed {
		t.Fatalf("list = %+v", list)
	}

	if code := serveAs(c.mux, http.MethodGet, file.Path, ""); code != http.StatusOK {
		t.Fatalf("public download = %d, want 200", code)
	}
	c.json(http.MethodDelete, mgmtFile, file.ID, nil, http.StatusOK)
	c.json(http.MethodGet, mgmtFile, file.ID, nil, http.StatusNotFound)
	c.json(http.MethodPatch, mgmtFile, file.ID, map[string]any{"name": "x"}, http.StatusNotFound)
	c.json(http.MethodDelete, mgmtFile, file.ID, nil, http.StatusNotFound)
	assertStoredBytesDeleted(t, c.app, file)
}

func assertStoredBytesDeleted(t *testing.T, app core.App, file ManagementFile) {
	t.Helper()
	collection, err := app.FindCollectionByNameOrId(uploads.Collection)
	if err != nil {
		t.Fatal(err)
	}
	fsys, err := app.NewFilesystem()
	if err != nil {
		t.Fatal(err)
	}
	defer fsys.Close()
	stored := collection.BaseFilesPath() + strings.TrimPrefix(file.Path, strings.TrimSuffix(uploads.PathPrefix, "/"))
	// PocketBase removes the bytes in the background after the record is gone.
	for deadline := time.Now().Add(5 * time.Second); ; time.Sleep(10 * time.Millisecond) {
		exists, err := fsys.Exists(stored)
		if err != nil {
			t.Fatal(err)
		}
		if !exists {
			return
		}
		if time.Now().After(deadline) {
			t.Fatalf("stored bytes still exist at %s", stored)
		}
	}
}

func TestMgmtDeleteFileRefusedWhileAnnouncementUsesIt(t *testing.T) {
	c := newMgmtClient(t)
	file := c.upload("a.png", "image/png", strings.NewReader("png"))
	using := decodeBody[ManagementAnnouncement](t, c.json(http.MethodPost, mgmtAnnouncements, "", map[string]any{
		"title": "t", "html": `<p><a href="` + file.Path + `?download=1">a</a></p>`, "hidden": true,
	}, http.StatusCreated))

	res := c.json(http.MethodDelete, mgmtFile, file.ID, nil, http.StatusConflict)
	if !strings.Contains(res.Body.String(), using.ID) {
		t.Fatalf("conflict does not name announcement %s: %s", using.ID, res.Body.String())
	}
	c.json(http.MethodDelete, mgmtAnnouncement, using.ID, nil, http.StatusOK)
	c.json(http.MethodDelete, mgmtFile, file.ID, nil, http.StatusOK)
}

func TestMgmtUploadAcceptsBodiesAboveDefaultLimit(t *testing.T) {
	c := newMgmtClient(t)
	size := apis.DefaultMaxBodySize + 1<<20
	if file := c.upload("big.bin", "application/octet-stream", io.LimitReader(zeroReader{}, size)); file.Size != size {
		t.Fatalf("size = %d, want %d", file.Size, size)
	}
}
