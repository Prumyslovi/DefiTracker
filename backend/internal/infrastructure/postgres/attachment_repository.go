package postgres

import (
	"context"
	"errors"

	attachmentsapp "defitracker/internal/application/attachments"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type AttachmentRepository struct {
	pool *pgxpool.Pool
}

func NewAttachmentRepository(pool *pgxpool.Pool) *AttachmentRepository {
	return &AttachmentRepository{pool: pool}
}

func (r *AttachmentRepository) List(ctx context.Context, kind attachmentsapp.Kind, parentID string) ([]attachmentsapp.Metadata, error) {
	if kind != attachmentsapp.TaskKind {
		return nil, attachmentsapp.ErrInvalidInput
	}
	rows, err := r.pool.Query(ctx, `
		SELECT id::text,original_name,media_type,size_bytes,created_at
		FROM task_attachments
		WHERE task_id=$1
		ORDER BY created_at,id
	`, parentID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := make([]attachmentsapp.Metadata, 0)
	for rows.Next() {
		var item attachmentsapp.Metadata
		if err := rows.Scan(&item.ID, &item.Name, &item.MediaType, &item.SizeBytes, &item.CreatedAt); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func (r *AttachmentRepository) Save(ctx context.Context, kind attachmentsapp.Kind, parentID, actorID, submitterID string, file attachmentsapp.StoredFile) (attachmentsapp.Metadata, error) {
	var query string
	var args []any
	switch kind {
	case attachmentsapp.TaskKind:
		query = `
			INSERT INTO task_attachments(task_id,uploaded_by,storage_key,original_name,media_type,size_bytes,sha256,data)
			VALUES($1,$2,gen_random_uuid()::text,$3,$4,$5,$6,$7)
			RETURNING id::text,original_name,media_type,size_bytes,created_at
		`
		args = []any{parentID, actorID, file.Name, file.MediaType, file.SizeBytes, file.SHA256, file.Data}
	case attachmentsapp.NoteKind:
		query = `
			INSERT INTO note_attachments(note_id,owner_id,storage_key,original_name,media_type,size_bytes,sha256,data)
			SELECT $1,$2,gen_random_uuid()::text,$3,$4,$5,$6,$7
			WHERE EXISTS(SELECT 1 FROM notes WHERE id=$1 AND owner_id=$2 AND deleted_at IS NULL)
			RETURNING id::text,original_name,media_type,size_bytes,created_at
		`
		args = []any{parentID, actorID, file.Name, file.MediaType, file.SizeBytes, file.SHA256, file.Data}
	case attachmentsapp.HelpdeskKind:
		if submitterID == "" {
			query = `
				INSERT INTO helpdesk_request_attachments(request_id,storage_key,original_name,media_type,size_bytes,sha256,data)
				SELECT $1,gen_random_uuid()::text,$2,$3,$4,$5,$6
				WHERE EXISTS(SELECT 1 FROM helpdesk_requests WHERE id=$1)
				RETURNING id::text,original_name,media_type,size_bytes,created_at
			`
			args = []any{parentID, file.Name, file.MediaType, file.SizeBytes, file.SHA256, file.Data}
		} else {
			query = `
				INSERT INTO helpdesk_request_attachments(request_id,storage_key,original_name,media_type,size_bytes,sha256,data)
				SELECT $1,gen_random_uuid()::text,$2,$3,$4,$5,$6
				WHERE EXISTS(
					SELECT 1 FROM helpdesk_requests q
					JOIN helpdesk_submitters s ON s.id=q.submitter_id
					WHERE q.id=$1 AND q.submitter_id=$7 AND s.is_active=TRUE
				)
				RETURNING id::text,original_name,media_type,size_bytes,created_at
			`
			args = []any{parentID, file.Name, file.MediaType, file.SizeBytes, file.SHA256, file.Data, submitterID}
		}
	default:
		return attachmentsapp.Metadata{}, attachmentsapp.ErrInvalidInput
	}
	var result attachmentsapp.Metadata
	err := r.pool.QueryRow(ctx, query, args...).Scan(&result.ID, &result.Name, &result.MediaType, &result.SizeBytes, &result.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return attachmentsapp.Metadata{}, attachmentsapp.ErrNotFound
	}
	return result, err
}

func (r *AttachmentRepository) Get(ctx context.Context, kind attachmentsapp.Kind, parentID, attachmentID, actorID, submitterID string) (attachmentsapp.File, error) {
	var query string
	var args []any
	switch kind {
	case attachmentsapp.TaskKind:
		query = `SELECT id::text,original_name,media_type,size_bytes,created_at,data FROM task_attachments WHERE id=$1 AND task_id=$2`
		args = []any{attachmentID, parentID}
	case attachmentsapp.NoteKind:
		query = `SELECT a.id::text,a.original_name,a.media_type,a.size_bytes,a.created_at,a.data FROM note_attachments a JOIN notes n ON n.id=a.note_id WHERE a.id=$1 AND a.note_id=$2 AND n.owner_id=$3 AND n.deleted_at IS NULL`
		args = []any{attachmentID, parentID, actorID}
	case attachmentsapp.HelpdeskKind:
		if submitterID == "" {
			query = `SELECT id::text,original_name,media_type,size_bytes,created_at,data FROM helpdesk_request_attachments WHERE id=$1 AND request_id=$2`
			args = []any{attachmentID, parentID}
		} else {
			query = `SELECT a.id::text,a.original_name,a.media_type,a.size_bytes,a.created_at,a.data FROM helpdesk_request_attachments a JOIN helpdesk_requests q ON q.id=a.request_id JOIN helpdesk_submitters s ON s.id=q.submitter_id AND s.is_active=TRUE WHERE a.id=$1 AND a.request_id=$2 AND q.submitter_id=$3`
			args = []any{attachmentID, parentID, submitterID}
		}
	default:
		return attachmentsapp.File{}, attachmentsapp.ErrInvalidInput
	}
	var result attachmentsapp.File
	err := r.pool.QueryRow(ctx, query, args...).Scan(&result.ID, &result.Name, &result.MediaType, &result.SizeBytes, &result.CreatedAt, &result.Data)
	if errors.Is(err, pgx.ErrNoRows) {
		return attachmentsapp.File{}, attachmentsapp.ErrNotFound
	}
	return result, err
}

func (r *AttachmentRepository) Delete(ctx context.Context, kind attachmentsapp.Kind, parentID, attachmentID, actorID, submitterID string) error {
	var query string
	var args []any
	switch kind {
	case attachmentsapp.TaskKind:
		query = `DELETE FROM task_attachments WHERE id=$1 AND task_id=$2`
		args = []any{attachmentID, parentID}
	case attachmentsapp.NoteKind:
		query = `DELETE FROM note_attachments a USING notes n WHERE a.id=$1 AND a.note_id=$2 AND n.id=a.note_id AND n.owner_id=$3 AND n.deleted_at IS NULL`
		args = []any{attachmentID, parentID, actorID}
	case attachmentsapp.HelpdeskKind:
		if submitterID == "" {
			query = `DELETE FROM helpdesk_request_attachments WHERE id=$1 AND request_id=$2`
			args = []any{attachmentID, parentID}
		} else {
			query = `DELETE FROM helpdesk_request_attachments a USING helpdesk_requests q,helpdesk_submitters s WHERE a.id=$1 AND a.request_id=$2 AND q.id=a.request_id AND q.submitter_id=$3 AND s.id=q.submitter_id AND s.is_active=TRUE`
			args = []any{attachmentID, parentID, submitterID}
		}
	default:
		return attachmentsapp.ErrInvalidInput
	}
	tag, err := r.pool.Exec(ctx, query, args...)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return attachmentsapp.ErrNotFound
	}
	return nil
}
