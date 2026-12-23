# Notes and Requests implementation

## Navigation
The left navigation contains Notes and Requests. Requests is the authenticated management workspace; token-based public submission forms remain available to employees.

## Notes
- Notes are private to their owner; all note and attachment reads, updates and deletes are owner-scoped.
- Cards remain fixed-size, pinned first, with selectable header colors.
- Each floating note has one writing surface; there is no duplicate read-only preview pane.
- Changes are saved automatically after a short pause and flushed when the window closes.
- The toolbar inserts bold, underline, bulleted-list and numbered-list Markdown.
- Clipboard images and files can be attached. Images, PDF and plain-text/CSV files open in a separate read-only browser preview where supported; other formats download.
- Attachments are limited to 50 MiB each. Delete is permanent.
- Internal references use `[[task:<uuid>|<label>]]`, `[[person:<uuid>|<label>]]` and `[[request:<uuid>|<label>]]` tokens.

## Employee request form
- A requester is a lightweight directory entry (first name, last name, department), not a DefiTracker login.
- Admin creates an entry and receives a unique private form URL. Only a hash of the token is stored.
- The form resolves the requester from the token; the browser cannot choose another requester.
- Required: topic, detailed problem statement and impact (convenience, critical error, wishlist). There is no separate comment field.
- Attachments are optional and limited to 50 MiB each.

## Request workflow
- A new submission starts with status New.
- Under review is an optional intermediate state. An administrator may instead directly reject, defer or accept a New request.
- Rejection requires a reason and notifies the requester.
- Deferral requires a reminder date. At the due time, the request returns to Under review and notifies both the requester and administrators.
- Accepted requests must have at least one linked ordinary task. Tasks can be created from the request or linked by ID.
- A rejected/failed linked task does not complete or remove the request. The request is completed only when every linked task has status successful.
- Completed requests leave the active list while their history remains available.
- Requests can be filtered by status and sorted by date, impact or status, with card and compact-list layouts.

## Floating windows and object references
- Notes are small non-modal floating windows and do not block navigation.
- Multiple notes can remain open. Reopening an already-open note focuses its existing window.
- Windows can be moved and minimized independently.
- Task chips open the task dialog; employee chips open the employee context; request chips open the matching request (admin-only).
- Task details expose the inverse relationship to linked requests.
