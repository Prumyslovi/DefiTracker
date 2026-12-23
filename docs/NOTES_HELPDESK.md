# Notes and Helpdesk implementation notes

## Navigation
Two top-level left-navigation entries are required: Notes and Helpdesk. Helpdesk includes a public token-based request form and a separate authenticated management workspace.

## Notes
- Private to owner; every read, update, delete, attachment operation is owner-scoped in SQL.
- Fixed-size sticky-note cards, internal scrolling, pinned-first ordering, selectable header colors.
- Markdown supports lists, task checklists, links to tasks and employees, fenced code blocks with Copy, and automatic folding after 20 lines in expanded view.
- Clipboard images upload directly from paste; file downloads are authenticated.
- Delete is permanent. Use the shared trash icon.

## Helpdesk requester form
- A requester is a lightweight directory entry (first name, last name, department), not a DefiTracker login.
- Admin creates an entry and receives a unique private form URL. Only a hash of the token is stored.
- The form resolves the requester from the token; the browser cannot choose another requester.
- Required: topic, detailed problem statement, impact. Impact choices: convenience, critical error, wishlist. Comment and attachments are optional.
- The form validates fields before submission and shows the request's current state and requester notifications using the same token.

## Helpdesk workflow
- New submissions start as Unclarified.
- Admin clarifies the request and moves it to Under review.
- Admin chooses Accepted, Rejected (mandatory reason), or Deferred (mandatory reminder date).
- Deferred requests remain visible in a separate group. At the due time, a reminder is created and the request returns to Under review for a new capacity/period decision.
- Accepted requests must have at least one manually linked ordinary task. One request may link multiple tasks.
- The request completes automatically only when every linked task has status successful. Completion sends a requester notification and removes the request from the active list while preserving history.
- Admin sees an explicit count of unclarified requests.
