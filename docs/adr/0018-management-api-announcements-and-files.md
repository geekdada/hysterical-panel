---
status: accepted
---

# Let the Management API manage Announcements and Uploaded Files

External systems can use the Management API Bearer token to publish, edit and delete Announcements, and to upload, list, rename and delete Uploaded Files. Files stay generic as ADR-0015 decided: an Announcement links to a file by path and does not own it.

Three rules differ from what a caller might expect:

- **An Announcement body is stored as HTML only, and Markdown is a view of it.** The panel stores HTML together with the TipTap document its editor loads, and only the editor can produce that document. The Management API therefore takes HTML or Markdown, runs the resulting HTML through the same allowlist, and stores no editor document. Changing the body of an Announcement written in the panel clears its document, so the editor cannot load the old text. When there is no document, the editor loads the HTML, and saving from the panel stores a document again.
- **Reading Markdown and sending it back keeps the content.** Markdown cannot express image widths, download names, or some emphasis next to letters and brackets. The writer converts each block, reads the result back and compares it with the original. A block that changed is written again with HTML tags for emphasis, and then as plain HTML if that also fails. Whitespace the browser collapses and empty paragraphs are not kept. An edit can carry the `updated` value it was based on and gets 409 when the Announcement has changed since.
- **The bytes of a file cannot be replaced.** A PATCH changes only the listed name. PocketBase gives a replaced file a new stored name, which would break every link to the old path, and browsers and CDNs may cache a file for 30 days.
- **A file an Announcement still uses cannot be deleted.** The API answers 409 and names the Announcements, hidden ones included.

## Considered options

- Attachments owned by an Announcement, deleted with it. We rejected it for the reason in ADR-0015 and because it would need a data migration.
- Storing the Markdown a caller sent. We rejected it because an edit in the panel would leave it out of date, and Announcements written in the panel never have any.
- Trusting the HTML-to-Markdown library alone. We rejected it because it merged neighbouring bold and italic text, turned double line breaks into paragraphs, and wrote bold text that Markdown readers show as literal asterisks.
- Search-and-replace edits like Notion's API. We left them out until a caller needs them.
- Rejecting HTML with unsupported markup. We rejected it because a harmless extra attribute would fail the request. The response returns the HTML as saved, so callers can compare.
- A separate switch or scope for these endpoints. We rejected it to keep one global token.

## Consequences

- `goldmark` alone does not recognise bold text between Chinese punctuation and letters, a known gap in CommonMark, so the panel also depends on `goldmark-cjk-friendly`.
- The panel editor does not send an expected `updated` value. Saving there still overwrites a change made through the API while the page was open.
- Any holder of the token can publish to every User and delete any Announcement or unused file, including those made in the panel.
- Records created this way have an empty `created_by` or `uploaded_by`, because no panel User made the request.
- Creating an Announcement and uploading a file are not idempotent. After an unknown outcome, callers list before retrying.
- Deleting a file does not remove copies already cached by browsers or CDNs. Only Announcements are checked, so a link to the file from anywhere else breaks.
- Unused files are still never cleaned up automatically, and the panel has no page for managing them.
- Deployments behind another proxy or CDN must allow large request bodies on `/api/mgmt/files` too.
