package api

import (
	"net/http"

	"github.com/getkin/kin-openapi/openapi3"
)

var managementAnnouncementSchemaDefs = map[string]any{
	"ManagedAnnouncement":                 ManagedAnnouncement{},
	"ManagementAnnouncement":              ManagementAnnouncement{},
	"ManagementAnnouncementListResponse":  ManagementAnnouncementListResponse{},
	"ManagementAnnouncementCreateRequest": ManagementAnnouncementCreateRequest{},
	"ManagementAnnouncementUpdateRequest": ManagementAnnouncementUpdateRequest{},
	"ManagementFile":                      ManagementFile{},
	"ManagementFileListResponse":          ManagementFileListResponse{},
	"ManagementFileUpdateRequest":         ManagementFileUpdateRequest{},
}

var managementAnnouncementRequiredFields = map[string][]string{
	"ManagedAnnouncement":                 {"id", "title", "pinned", "hidden", "created", "updated"},
	"ManagementAnnouncement":              {"id", "title", "pinned", "hidden", "created", "updated", "html"},
	"ManagementAnnouncementListResponse":  {"items", "total", "page", "per_page"},
	"ManagementAnnouncementCreateRequest": {"title", "html"},
	"ManagementFile":                      {"id", "name", "mime", "size", "path", "created"},
	"ManagementFileListResponse":          {"items", "total", "page", "per_page"},
	"ManagementFileUpdateRequest":         {"name"},
}

var (
	exampleManagementFile = ManagementFile{
		ID:      "f7c2k9m4x1b8n3q",
		Name:    "Maintenance.png",
		MIME:    "image/png",
		Size:    48213,
		Path:    "/api/files/files/f7c2k9m4x1b8n3q/maintenance_a1b2c3d4e5.png",
		Created: "2026-06-01 08:30:00.000Z",
	}
	exampleManagementAnnouncement = ManagementAnnouncement{
		ManagedAnnouncement: ManagedAnnouncement{
			ID:      "a3n8v1c6x9m2k5q",
			Title:   "Maintenance on Sunday",
			Pinned:  true,
			Created: "2026-06-01 08:35:00.000Z",
			Updated: "2026-06-01 08:35:00.000Z",
		},
		HTML: `<p>Tokyo 1 is offline from 02:00 to 03:00 UTC.</p><img src="` + exampleManagementFile.Path + `">`,
	}
)

var (
	announcementNotFound = mgmtError{http.StatusNotFound, "The announcement does not exist"}
	fileNotFound         = mgmtError{http.StatusNotFound, "The file does not exist"}
)

func integerQueryParam(name, description string) *openapi3.ParameterRef {
	return &openapi3.ParameterRef{Value: openapi3.NewQueryParameter(name).
		WithDescription(description).WithSchema(openapi3.NewIntegerSchema())}
}

func managementPageParams() openapi3.Parameters {
	return openapi3.Parameters{
		integerQueryParam("page", "1-based page number, 1 by default"),
		integerQueryParam("per_page", "25, 50 or 100, 25 by default. Other values use the nearest of these"),
	}
}

func managementAnnouncementOperations() []mgmtOperation {
	announcementID := pathParam("id", "Announcement ID", exampleManagementAnnouncement.ID)
	return []mgmtOperation{
		{
			method: http.MethodGet, path: "/api/mgmt/announcements", id: "mgmtListAnnouncements", tag: "Announcements",
			summary: "List announcements",
			description: `List every announcement, hidden ones included, newest first.
- Items leave out html. Get a single announcement to read it.`,
			params: managementPageParams(),
			status: http.StatusOK, successDesc: "One page of announcements",
			successSchema: schemaRef("ManagementAnnouncementListResponse"),
			successExample: ManagementAnnouncementListResponse{
				Items: []ManagedAnnouncement{exampleManagementAnnouncement.ManagedAnnouncement},
				Total: 1, Page: 1, PerPage: 25,
			},
		},
		{
			method: http.MethodPost, path: "/api/mgmt/announcements", id: "mgmtCreateAnnouncement", tag: "Announcements",
			summary: "Publish an announcement",
			description: `Publish an announcement. Users can read it right away unless hidden is true.
- title holds up to 200 characters. html holds up to 256 KiB and needs some text or an image.
- Allowed elements are p, br, h2, h3, strong, em, s, code, pre, blockquote, ul, ol, li, hr, a and img. Other markup is removed without an error, so check html in the response.
- An img src must be the path of an uploaded file. Images hosted elsewhere are removed.
- An a href takes http, https and mailto links, or the path of an uploaded file. Add ?download=1 to the path to make the browser download it.
- A hidden announcement cannot be pinned.
- Creating is not idempotent: a repeated request publishes a second announcement. After an unknown outcome, list the announcements before retrying.`,
			bodySchema: "ManagementAnnouncementCreateRequest",
			bodyExample: ManagementAnnouncementCreateRequest{
				Title: exampleManagementAnnouncement.Title, HTML: exampleManagementAnnouncement.HTML, Pinned: true,
			},
			status: http.StatusCreated, successDesc: "The announcement as saved",
			successSchema: schemaRef("ManagementAnnouncement"), successExample: exampleManagementAnnouncement,
			errors: []mgmtError{{400, "title or html is missing, empty or too long, or both pinned and hidden are true"}},
		},
		{
			method: http.MethodGet, path: "/api/mgmt/announcements/{id}", id: "mgmtGetAnnouncement", tag: "Announcements",
			summary:     "Get an announcement",
			description: "Read a single announcement with its html, hidden or not.",
			params:      openapi3.Parameters{announcementID},
			status:      http.StatusOK, successDesc: "The announcement",
			successSchema: schemaRef("ManagementAnnouncement"), successExample: exampleManagementAnnouncement,
			errors: []mgmtError{announcementNotFound},
		},
		{
			method: http.MethodPatch, path: "/api/mgmt/announcements/{id}", id: "mgmtUpdateAnnouncement", tag: "Announcements",
			summary: "Edit, pin or hide an announcement",
			description: `Change any of title, html, pinned and hidden. Omitted fields keep their values.
- html follows the same rules as when publishing and replaces the whole body.
- Hiding an announcement also unpins it. Showing it again does not pin it again.
- The publish time does not change.`,
			params:      openapi3.Parameters{announcementID},
			bodySchema:  "ManagementAnnouncementUpdateRequest",
			bodyExample: ManagementAnnouncementUpdateRequest{Pinned: boolPtr(true)},
			status:      http.StatusOK, successDesc: "The announcement as saved",
			successSchema: schemaRef("ManagementAnnouncement"), successExample: exampleManagementAnnouncement,
			errors: []mgmtError{
				{400, "title or html is empty or too long, or both pinned and hidden are true"},
				announcementNotFound,
				{409, "The announcement is hidden, so it cannot be pinned"},
			},
		},
		{
			method: http.MethodDelete, path: "/api/mgmt/announcements/{id}", id: "mgmtDeleteAnnouncement", tag: "Announcements",
			summary:     "Delete an announcement",
			description: "Delete an announcement permanently. The files it uses are kept.",
			params:      openapi3.Parameters{announcementID},
			status:      http.StatusOK, successDesc: "Deletion confirmed",
			successSchema: schemaRef("DeleteResponse"), successExample: DeleteResponse{Deleted: true},
			errors: []mgmtError{announcementNotFound},
		},
	}
}

func managementFileOperations() []mgmtOperation {
	fileID := pathParam("id", "File ID", exampleManagementFile.ID)
	return []mgmtOperation{
		{
			method: http.MethodGet, path: "/api/mgmt/files", id: "mgmtListFiles", tag: "Files",
			summary:     "List files",
			description: "List every uploaded file, newest first, including those uploaded in the panel.",
			params:      managementPageParams(),
			status:      http.StatusOK, successDesc: "One page of files",
			successSchema: schemaRef("ManagementFileListResponse"),
			successExample: ManagementFileListResponse{
				Items: []ManagementFile{exampleManagementFile}, Total: 1, Page: 1, PerPage: 25,
			},
		},
		{
			method: http.MethodPost, path: "/api/mgmt/files", id: "mgmtUploadFile", tag: "Files",
			summary: "Upload a file",
			description: `Upload one file of up to 1 GiB as multipart/form-data.
- Put the returned path into the html of an announcement as it is. To download the file yourself, add the panel API address in front of it.
- mime is the Content-Type sent with the file part. Without one it is application/octet-stream.
- Uploading is not idempotent: a repeated request stores a second copy. After an unknown outcome, list the files before retrying.`,
			formSchema: uploadFormSchema(),
			status:     http.StatusCreated, successDesc: "The stored file",
			successSchema: schemaRef("ManagementFile"), successExample: exampleManagementFile,
			errors: []mgmtError{
				{400, "The file is missing, or more than one was sent"},
				{413, "The file is larger than 1 GiB"},
			},
		},
		{
			method: http.MethodGet, path: "/api/mgmt/files/{id}", id: "mgmtGetFile", tag: "Files",
			summary:     "Get a file's details",
			description: "Look up a single file by ID. The response describes the file and does not contain its bytes.",
			params:      openapi3.Parameters{fileID},
			status:      http.StatusOK, successDesc: "The file",
			successSchema: schemaRef("ManagementFile"), successExample: exampleManagementFile,
			errors: []mgmtError{fileNotFound},
		},
		{
			method: http.MethodPatch, path: "/api/mgmt/files/{id}", id: "mgmtRenameFile", tag: "Files",
			summary: "Rename a file",
			description: `Change the name shown in file lists, up to 255 characters.
- path and the text of existing links do not change.
- The bytes of a file cannot be replaced. Upload a new file and update the announcements that use the old one.`,
			params:      openapi3.Parameters{fileID},
			bodySchema:  "ManagementFileUpdateRequest",
			bodyExample: ManagementFileUpdateRequest{Name: exampleManagementFile.Name},
			status:      http.StatusOK, successDesc: "The renamed file",
			successSchema: schemaRef("ManagementFile"), successExample: exampleManagementFile,
			errors: []mgmtError{{400, "name is missing, empty or too long"}, fileNotFound},
		},
		{
			method: http.MethodDelete, path: "/api/mgmt/files/{id}", id: "mgmtDeleteFile", tag: "Files",
			summary: "Delete a file",
			description: `Delete a file permanently.
- A file that an announcement still uses, hidden or not, cannot be deleted. The error names those announcements.
- Browsers and CDNs may keep serving copies they have cached.`,
			params: openapi3.Parameters{fileID},
			status: http.StatusOK, successDesc: "Deletion confirmed",
			successSchema: schemaRef("DeleteResponse"), successExample: DeleteResponse{Deleted: true},
			errors: []mgmtError{fileNotFound, {409, "An announcement still uses the file"}},
		},
	}
}
