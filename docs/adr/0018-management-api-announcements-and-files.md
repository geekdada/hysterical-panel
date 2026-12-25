---
status: accepted
---

# Let the Management API manage Announcements and Uploaded Files

External systems can use the Management API Bearer token to publish, edit and delete Announcements, and to upload, list, rename and delete Uploaded Files. Files stay generic as ADR-0015 decided: an Announcement links to a file by path and does not own it.

Three rules differ from what a caller might expect:

- **An Announcement body is HTML only.** The panel stores HTML together with the TipTap document its editor loads, and only the editor can produce that document. The Management API therefore takes HTML, runs it through the same allowlist, and stores no editor document. Changing the HTML of an Announcement written in the panel clears its document, so the editor cannot load the old text. When there is no document, the editor loads the HTML, and saving from the panel stores a document again.
- **The bytes of a file cannot be replaced.** A PATCH changes only the listed name. PocketBase gives a replaced file a new stored name, which would break every link to the old path, and browsers and CDNs may cache a file for 30 days.
- **A file an Announcement still uses cannot be deleted.** The API answers 409 and names the Announcements, hidden ones included.

## Considered options

- Attachments owned by an Announcement, deleted with it. We rejected it for the reason in ADR-0015 and because it would need a data migration.
- Accepting Markdown. We rejected it because it adds a converter, and a caller would still read HTML back.
- Rejecting HTML with unsupported markup. We rejected it because a harmless extra attribute would fail the request. The response returns the HTML as saved, so callers can compare.
- A separate switch or scope for these endpoints. We rejected it to keep one global token.

## Consequences

- Any holder of the token can publish to every User and delete any Announcement or unused file, including those made in the panel.
- Records created this way have an empty `created_by` or `uploaded_by`, because no panel User made the request.
- Creating an Announcement and uploading a file are not idempotent. After an unknown outcome, callers list before retrying.
- Deleting a file does not remove copies already cached by browsers or CDNs. Only Announcements are checked, so a link to the file from anywhere else breaks.
- Unused files are still never cleaned up automatically, and the panel has no page for managing them.
- Deployments behind another proxy or CDN must allow large request bodies on `/api/mgmt/files` too.
