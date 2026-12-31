package postgres

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	meetingapp "defitracker/internal/application/meetings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

type MeetingRepository struct{ pool *pgxpool.Pool }

func NewMeetingRepository(pool *pgxpool.Pool) *MeetingRepository {
	return &MeetingRepository{pool: pool}
}

func (r *MeetingRepository) get(ctx context.Context, id string) (*meetingapp.Meeting, error) {
	var item meetingapp.Meeting
	err := r.pool.QueryRow(ctx, `SELECT id::text,title,purpose,description,starts_at,ends_at,status,COALESCE(created_by::text,''),COALESCE(created_by_submitter::text,''),created_at,updated_at,outcome,location_type,location_details FROM meetings WHERE id=$1`, id).
		Scan(&item.ID, &item.Title, &item.Purpose, &item.Description, &item.StartsAt, &item.EndsAt, &item.Status, &item.CreatedBy, &item.CreatedBySubmitter, &item.CreatedAt, &item.UpdatedAt, &item.Outcome, &item.LocationType, &item.LocationDetails)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, meetingapp.ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("получение встречи: %w", err)
	}
	item.InternalParticipants = make([]meetingapp.InternalParticipant, 0)
	rows, err := r.pool.Query(ctx, `SELECT p.user_id::text,u.first_name,u.last_name,p.response,p.attended,p.proposed_start_at,p.proposed_end_at,p.response_comment,p.responded_at FROM meeting_internal_participants p JOIN users u ON u.id=p.user_id WHERE p.meeting_id=$1 ORDER BY u.last_name,u.first_name`, id)
	if err != nil {
		return nil, fmt.Errorf("получение участников встречи: %w", err)
	}
	for rows.Next() {
		var p meetingapp.InternalParticipant
		if err := rows.Scan(&p.UserID, &p.FirstName, &p.LastName, &p.Response, &p.Attended, &p.ProposedStartAt, &p.ProposedEndAt, &p.ResponseComment, &p.RespondedAt); err != nil {
			rows.Close()
			return nil, err
		}
		item.InternalParticipants = append(item.InternalParticipants, p)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return nil, err
	}
	rows.Close()
	item.SubmitterParticipants = make([]meetingapp.SubmitterParticipant, 0)
	rows, err = r.pool.Query(ctx, `SELECT p.submitter_id::text,s.first_name,s.last_name,s.department,p.response,p.attended,p.proposed_start_at,p.proposed_end_at,p.response_comment,p.responded_at FROM meeting_submitter_participants p JOIN helpdesk_submitters s ON s.id=p.submitter_id WHERE p.meeting_id=$1 ORDER BY s.last_name,s.first_name`, id)
	if err != nil {
		return nil, fmt.Errorf("получение заявителей встречи: %w", err)
	}
	for rows.Next() {
		var p meetingapp.SubmitterParticipant
		if err := rows.Scan(&p.SubmitterID, &p.FirstName, &p.LastName, &p.Department, &p.Response, &p.Attended, &p.ProposedStartAt, &p.ProposedEndAt, &p.ResponseComment, &p.RespondedAt); err != nil {
			rows.Close()
			return nil, err
		}
		item.SubmitterParticipants = append(item.SubmitterParticipants, p)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return nil, err
	}
	rows.Close()
	item.ExternalParticipants = make([]meetingapp.ExternalParticipant, 0)
	rows, err = r.pool.Query(ctx, `SELECT id::text,company,first_name,last_name,contact,attended FROM meeting_external_participants WHERE meeting_id=$1 ORDER BY created_at,id`, id)
	if err != nil {
		return nil, fmt.Errorf("получение внешних участников встречи: %w", err)
	}
	for rows.Next() {
		var p meetingapp.ExternalParticipant
		if err := rows.Scan(&p.ID, &p.Company, &p.FirstName, &p.LastName, &p.Contact, &p.Attended); err != nil {
			rows.Close()
			return nil, err
		}
		item.ExternalParticipants = append(item.ExternalParticipants, p)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return nil, err
	}
	rows.Close()
	return &item, nil
}

func (r *MeetingRepository) Create(ctx context.Context, actor string, in meetingapp.CreateInput) (*meetingapp.Meeting, error) {
	return r.create(ctx, actor, "", in)
}
func (r *MeetingRepository) CreatePublic(ctx context.Context, token string, in meetingapp.CreateInput) (*meetingapp.Meeting, error) {
	return r.create(ctx, "", token, in)
}
func (r *MeetingRepository) create(ctx context.Context, actor, token string, in meetingapp.CreateInput) (*meetingapp.Meeting, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)
	var id, submitterActor string
	if token != "" {
		err = tx.QueryRow(ctx, `SELECT id::text FROM helpdesk_submitters s WHERE s.is_active AND (s.access_token_hash=$1 OR EXISTS(SELECT 1 FROM helpdesk_submitter_token_history h WHERE h.submitter_id=s.id AND h.token_hash=$1)) FOR SHARE`, token).Scan(&submitterActor)
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, meetingapp.ErrNotFound
		}
		if err != nil {
			return nil, err
		}
		found := false
		for _, p := range in.SubmitterIDs {
			if p == submitterActor {
				found = true
			}
		}
		if !found {
			in.SubmitterIDs = append(in.SubmitterIDs, submitterActor)
		}
	}
	viewer := actor
	if submitterActor != "" {
		viewer = "submitter:" + submitterActor
	}
	if err = checkScheduleConflict(ctx, tx, viewer, "", in.InternalParticipantIDs, in.SubmitterIDs, in.StartsAt, in.EndsAt); err != nil {
		return nil, err
	}
	err = tx.QueryRow(ctx, `INSERT INTO meetings(title,purpose,description,starts_at,ends_at,created_by,created_by_submitter,location_type,location_details) VALUES($1,$2,$3,$4,$5,NULLIF($6,'')::uuid,NULLIF($7,'')::uuid,$8,$9) RETURNING id::text`, in.Title, in.Purpose, in.Description, in.StartsAt, in.EndsAt, actor, submitterActor, in.LocationType, in.LocationDetails).Scan(&id)
	if err != nil {
		return nil, fmt.Errorf("создание встречи: %w", err)
	}
	for _, userID := range in.InternalParticipantIDs {
		response := "pending"
		if userID == actor {
			response = "attending"
		}
		tag, insertErr := tx.Exec(ctx, `INSERT INTO meeting_internal_participants(meeting_id,user_id,response,responded_at) SELECT $1,id,$3,CASE WHEN $4::boolean THEN NOW() ELSE NULL END FROM users WHERE id=$2 AND is_active`, id, userID, response, response == "attending")
		err = insertErr
		if err == nil && tag.RowsAffected() == 0 {
			return nil, meetingapp.ErrNotFound
		}
		if err != nil {
			return nil, fmt.Errorf("добавление внутреннего участника: %w", err)
		}
		if userID != actor {
			_, err = tx.Exec(ctx, `INSERT INTO notifications(user_id,meeting_id,type,title,message) VALUES($1,$2,'meeting_invitation',$3,'Вас пригласили на встречу. Подтвердите участие или предложите другое время.')`, userID, id, in.Title)
			if err != nil {
				return nil, fmt.Errorf("уведомление внутреннего участника: %w", err)
			}
		}
	}
	for _, submitterID := range in.SubmitterIDs {
		tag, execErr := tx.Exec(ctx, `INSERT INTO meeting_submitter_participants(meeting_id,submitter_id,response,responded_at) SELECT $1,id,CASE WHEN id::text=$3 THEN 'attending' ELSE 'pending' END,CASE WHEN id::text=$3 THEN NOW() ELSE NULL END FROM helpdesk_submitters WHERE id=$2 AND is_active=TRUE`, id, submitterID, submitterActor)
		if execErr != nil {
			return nil, fmt.Errorf("добавление заявителя встречи: %w", execErr)
		}
		if tag.RowsAffected() == 0 {
			return nil, meetingapp.ErrNotFound
		}
		if submitterID == submitterActor {
			continue
		}
		_, err = tx.Exec(ctx, `INSERT INTO helpdesk_submitter_notifications(submitter_id,meeting_id,title,message) VALUES($1,$2,$3,'Вас пригласили на встречу. Откройте личную ссылку, чтобы подтвердить участие или предложить другое время.')`, submitterID, id, in.Title)
		if err != nil {
			return nil, fmt.Errorf("уведомление заявителя о встрече: %w", err)
		}
	}
	for _, p := range in.ExternalParticipants {
		_, err = tx.Exec(ctx, `INSERT INTO meeting_external_participants(meeting_id,company,first_name,last_name,contact) VALUES($1,$2,$3,$4,$5)`, id, p.Company, p.FirstName, p.LastName, p.Contact)
		if err != nil {
			return nil, fmt.Errorf("добавление внешнего участника: %w", err)
		}
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("сохранение встречи: %w", err)
	}
	return r.get(ctx, id)
}

func (r *MeetingRepository) List(ctx context.Context, userID string) ([]meetingapp.Meeting, error) {
	// По окончании времени встречи фиксируем завершённый статус. Предварительные ответы участников не меняем.
	if _, err := r.pool.Exec(ctx, `UPDATE meetings SET status='completed',updated_at=NOW() WHERE status='scheduled' AND ends_at<=NOW()`); err != nil {
		return nil, fmt.Errorf("завершение прошедших встреч: %w", err)
	}
	rows, err := r.pool.Query(ctx, `SELECT m.id::text FROM meetings m ORDER BY m.starts_at ASC,m.id`)
	if err != nil {
		return nil, err
	}
	ids := make([]string, 0)
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			rows.Close()
			return nil, err
		}
		ids = append(ids, id)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return nil, err
	}
	rows.Close()
	items := make([]meetingapp.Meeting, 0, len(ids))
	for _, id := range ids {
		item, err := r.get(ctx, id)
		if err != nil {
			return nil, err
		}
		// Сотрудники вне встречи видят только расписание и состав участников.
		err = r.pool.QueryRow(ctx, "SELECT (COALESCE(m.created_by=$2,FALSE) OR EXISTS(SELECT 1 FROM meeting_internal_participants p WHERE p.meeting_id=m.id AND p.user_id=$2)) FROM meetings m WHERE m.id=$1", id, userID).Scan(&item.IsParticipant)
		if err != nil {
			return nil, fmt.Errorf("проверка доступа к подробностям встречи: %w", err)
		}
		if !item.IsParticipant {
			item.Title = ""
			item.Purpose = ""
			item.Description = ""
			item.Outcome = ""
			item.CreatedBy = ""
			item.CreatedBySubmitter = ""
			item.LocationType = ""
			item.LocationDetails = ""
			item.Status = ""
			item.CreatedAt = time.Time{}
			item.UpdatedAt = time.Time{}
			for i := range item.InternalParticipants {
				item.InternalParticipants[i].Response = ""
				item.InternalParticipants[i].Attended = nil
				item.InternalParticipants[i].ProposedStartAt = nil
				item.InternalParticipants[i].ProposedEndAt = nil
				item.InternalParticipants[i].ResponseComment = ""
				item.InternalParticipants[i].RespondedAt = nil
			}
			for i := range item.SubmitterParticipants {
				item.SubmitterParticipants[i].Response = ""
				item.SubmitterParticipants[i].Attended = nil
				item.SubmitterParticipants[i].ProposedStartAt = nil
				item.SubmitterParticipants[i].ProposedEndAt = nil
				item.SubmitterParticipants[i].ResponseComment = ""
				item.SubmitterParticipants[i].RespondedAt = nil
			}
			for i := range item.ExternalParticipants {
				item.ExternalParticipants[i].Contact = ""
				item.ExternalParticipants[i].Attended = nil
			}
		}
		items = append(items, *item)
	}
	return items, nil
}

func (r *MeetingRepository) ListSubmitters(ctx context.Context) ([]meetingapp.SubmitterOption, error) {
	rows, err := r.pool.Query(ctx, `SELECT id::text,first_name,last_name,department FROM helpdesk_submitters WHERE is_active=TRUE ORDER BY last_name,first_name`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := make([]meetingapp.SubmitterOption, 0)
	for rows.Next() {
		var item meetingapp.SubmitterOption
		if err := rows.Scan(&item.ID, &item.FirstName, &item.LastName, &item.Department); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func (r *MeetingRepository) PublicList(ctx context.Context, tokenHash string) ([]meetingapp.PublicMeeting, error) {
	actor, err := r.ResolvePublicActor(ctx, tokenHash)
	if err != nil {
		return nil, err
	}
	if _, err = r.pool.Exec(ctx, `UPDATE meetings SET status='completed',updated_at=NOW() WHERE status='scheduled' AND ends_at<=NOW()`); err != nil {
		return nil, err
	}
	rows, err := r.pool.Query(ctx, `SELECT m.id::text,m.title,m.purpose,m.description,m.starts_at,m.ends_at,m.status,p.response,p.proposed_start_at,p.proposed_end_at,p.response_comment,p.responded_at,m.outcome,m.location_type,m.location_details,COALESCE(m.created_by::text,''),COALESCE(m.created_by_submitter::text,'') FROM meetings m JOIN meeting_submitter_participants p ON p.meeting_id=m.id JOIN helpdesk_submitters s ON s.id=p.submitter_id WHERE s.is_active=TRUE AND (s.access_token_hash=$1 OR EXISTS(SELECT 1 FROM helpdesk_submitter_token_history h WHERE h.submitter_id=s.id AND h.token_hash=$1)) ORDER BY m.starts_at ASC`, tokenHash)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := make([]meetingapp.PublicMeeting, 0)
	for rows.Next() {
		var item meetingapp.PublicMeeting
		if err := rows.Scan(&item.ID, &item.Title, &item.Purpose, &item.Description, &item.StartsAt, &item.EndsAt, &item.Status, &item.MyResponse, &item.ProposedStartAt, &item.ProposedEndAt, &item.ResponseComment, &item.RespondedAt, &item.Outcome, &item.LocationType, &item.LocationDetails, &item.CreatedBy, &item.CreatedBySubmitter); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	rows.Close()
	for i := range items {
		meeting, err := r.get(ctx, items[i].ID)
		if err != nil {
			return nil, err
		}
		items[i].IsOrganizer = items[i].CreatedBySubmitter == actor
		items[i].InternalParticipants = meeting.InternalParticipants
		items[i].SubmitterParticipants = meeting.SubmitterParticipants
		items[i].ExternalParticipants = meeting.ExternalParticipants
	}
	return items, nil
}

func (r *MeetingRepository) RespondInternal(ctx context.Context, userID, meetingID string, in meetingapp.ResponseInput) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	if _, err = tx.Exec(ctx, `SELECT pg_advisory_xact_lock(174329881, 1)`); err != nil {
		return err
	}
	var creator, title string
	err = tx.QueryRow(ctx, `SELECT COALESCE(m.created_by::text,'submitter:'||m.created_by_submitter::text),m.title FROM meetings m JOIN meeting_internal_participants p ON p.meeting_id=m.id WHERE m.id=$1 AND p.user_id=$2 AND m.status='scheduled' AND m.starts_at>NOW()`, meetingID, userID).Scan(&creator, &title)
	if errors.Is(err, pgx.ErrNoRows) {
		return meetingapp.ErrNotFound
	}
	if err != nil {
		return err
	}
	if in.Response != "not_attending" {
		var start, end time.Time
		if err = tx.QueryRow(ctx, `SELECT starts_at,ends_at FROM meetings WHERE id=$1`, meetingID).Scan(&start, &end); err != nil {
			return err
		}
		if err = checkScheduleConflict(ctx, tx, userID, meetingID, []string{userID}, nil, start, end); err != nil {
			return err
		}
	}
	tag, err := tx.Exec(ctx, `UPDATE meeting_internal_participants SET response=$3,proposed_start_at=$4,proposed_end_at=$5,response_comment=$6,responded_at=NOW() WHERE meeting_id=$1 AND user_id=$2`, meetingID, userID, in.Response, in.ProposedStartAt, in.ProposedEndAt, in.Comment)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return meetingapp.ErrNotFound
	}
	if creator != userID {
		notificationType := "meeting_response"
		if in.Response == "time_proposed" {
			notificationType = "meeting_reschedule"
		}
		message := "Участник ответил: " + meetingResponseLabel(in.Response)
		if in.Comment != "" {
			message += ". " + in.Comment
		}
		err = notifyMeetingOrganizer(ctx, tx, creator, meetingID, notificationType, "Ответ на приглашение: "+title, message)
		if err != nil {
			return err
		}
	}
	return tx.Commit(ctx)
}

func (r *MeetingRepository) RespondSubmitter(ctx context.Context, tokenHash, meetingID string, in meetingapp.ResponseInput) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	if _, err = tx.Exec(ctx, `SELECT pg_advisory_xact_lock(174329881, 1)`); err != nil {
		return err
	}
	var creator, title, submitterID string
	err = tx.QueryRow(ctx, `SELECT COALESCE(m.created_by::text,'submitter:'||m.created_by_submitter::text),m.title,s.id::text FROM meetings m JOIN meeting_submitter_participants p ON p.meeting_id=m.id JOIN helpdesk_submitters s ON s.id=p.submitter_id WHERE m.id=$1 AND s.is_active=TRUE AND (s.access_token_hash=$2 OR EXISTS(SELECT 1 FROM helpdesk_submitter_token_history h WHERE h.submitter_id=s.id AND h.token_hash=$2)) AND m.status='scheduled' AND m.starts_at>NOW()`, meetingID, tokenHash).Scan(&creator, &title, &submitterID)
	if errors.Is(err, pgx.ErrNoRows) {
		return meetingapp.ErrNotFound
	}
	if err != nil {
		return err
	}
	if in.Response != "not_attending" {
		var start, end time.Time
		if err = tx.QueryRow(ctx, `SELECT starts_at,ends_at FROM meetings WHERE id=$1`, meetingID).Scan(&start, &end); err != nil {
			return err
		}
		if err = checkScheduleConflict(ctx, tx, "submitter:"+submitterID, meetingID, nil, []string{submitterID}, start, end); err != nil {
			return err
		}
	}
	tag, err := tx.Exec(ctx, `UPDATE meeting_submitter_participants SET response=$3,proposed_start_at=$4,proposed_end_at=$5,response_comment=$6,responded_at=NOW() WHERE meeting_id=$1 AND submitter_id=$2`, meetingID, submitterID, in.Response, in.ProposedStartAt, in.ProposedEndAt, in.Comment)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return meetingapp.ErrNotFound
	}
	if creator == "submitter:"+submitterID {
		return tx.Commit(ctx)
	}
	notificationType := "meeting_response"
	if in.Response == "time_proposed" {
		notificationType = "meeting_reschedule"
	}
	message := "Заявитель ответил: " + meetingResponseLabel(in.Response)
	if in.Comment != "" {
		message += ". " + in.Comment
	}
	err = notifyMeetingOrganizer(ctx, tx, creator, meetingID, notificationType, "Ответ заявителя на приглашение: "+title, message)
	if err != nil {
		return err
	}
	return tx.Commit(ctx)
}

func (r *MeetingRepository) AcceptProposal(ctx context.Context, actorID, meetingID, participantType, participantID string) error {
	return r.changeMeetingTime(ctx, actorID, meetingID, time.Time{}, time.Time{}, participantType, participantID)
}

func (r *MeetingRepository) SaveAttendance(ctx context.Context, actorID, meetingID string, in meetingapp.AttendanceInput) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	var creatorID string
	var startsAt time.Time
	err = tx.QueryRow(ctx, "SELECT COALESCE(created_by::text,'submitter:'||created_by_submitter::text),starts_at FROM meetings WHERE id=$1 AND status IN ('scheduled','completed') FOR UPDATE", meetingID).Scan(&creatorID, &startsAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return meetingapp.ErrNotFound
	}
	if err != nil {
		return err
	}
	if creatorID != actorID {
		return meetingapp.ErrForbidden
	}
	if startsAt.After(time.Now()) {
		return meetingapp.ErrConflict
	}
	var tag pgconn.CommandTag
	switch in.ParticipantType {
	case "internal":
		tag, err = tx.Exec(ctx, "UPDATE meeting_internal_participants SET attended=$3 WHERE meeting_id=$1 AND user_id=$2", meetingID, in.ParticipantID, in.Attended)
	case "submitter":
		tag, err = tx.Exec(ctx, "UPDATE meeting_submitter_participants SET attended=$3 WHERE meeting_id=$1 AND submitter_id=$2", meetingID, in.ParticipantID, in.Attended)
	case "external":
		tag, err = tx.Exec(ctx, "UPDATE meeting_external_participants SET attended=$3 WHERE meeting_id=$1 AND id=$2", meetingID, in.ParticipantID, in.Attended)
	default:
		return meetingapp.ErrInvalidInput
	}
	if err != nil {
		return fmt.Errorf("сохранение присутствия участника: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return meetingapp.ErrNotFound
	}
	return tx.Commit(ctx)
}

func (r *MeetingRepository) SaveOutcome(ctx context.Context, actorID, meetingID, outcome string) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	if _, err = tx.Exec(ctx, `UPDATE meetings SET status='completed',updated_at=NOW() WHERE id=$1 AND status='scheduled' AND ends_at<=NOW()`, meetingID); err != nil {
		return fmt.Errorf("обновление статуса завершения встречи: %w", err)
	}
	var organizerID, status string
	var finished bool
	err = tx.QueryRow(ctx, "SELECT COALESCE(created_by::text,'submitter:'||created_by_submitter::text),status,ends_at<=NOW() FROM meetings WHERE id=$1 FOR UPDATE", meetingID).Scan(&organizerID, &status, &finished)
	if errors.Is(err, pgx.ErrNoRows) {
		return meetingapp.ErrNotFound
	}
	if err != nil {
		return err
	}
	if organizerID != actorID {
		return meetingapp.ErrForbidden
	}
	if status != "completed" || !finished {
		return meetingapp.ErrConflict
	}
	if _, err = tx.Exec(ctx, "UPDATE meetings SET outcome=$2,updated_at=NOW() WHERE id=$1", meetingID, outcome); err != nil {
		return fmt.Errorf("сохранение итога встречи: %w", err)
	}
	return tx.Commit(ctx)
}

var _ meetingapp.Repository = (*MeetingRepository)(nil)

func (r *MeetingRepository) Reschedule(ctx context.Context, actorID, meetingID string, startsAt, endsAt time.Time) error {
	return r.changeMeetingTime(ctx, actorID, meetingID, startsAt, endsAt, "", "")
}

func (r *MeetingRepository) changeMeetingTime(ctx context.Context, actorID, meetingID string, startsAt, endsAt time.Time, kind, participantID string) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	// Общая блокировка упорядочивает создания и переносы до блокировки строк.
	if _, err = tx.Exec(ctx, `SELECT pg_advisory_xact_lock(174329881, 1)`); err != nil {
		return err
	}
	var organizerID, title string
	err = tx.QueryRow(ctx, `SELECT COALESCE(created_by::text,'submitter:'||created_by_submitter::text),title FROM meetings WHERE id=$1 AND status='scheduled' AND starts_at>NOW() FOR UPDATE`, meetingID).Scan(&organizerID, &title)
	if errors.Is(err, pgx.ErrNoRows) {
		return meetingapp.ErrNotFound
	}
	if err != nil {
		return err
	}
	if organizerID != actorID {
		return meetingapp.ErrForbidden
	}
	if kind != "" {
		if kind == "internal" {
			err = tx.QueryRow(ctx, `SELECT proposed_start_at,proposed_end_at FROM meeting_internal_participants WHERE meeting_id=$1 AND user_id=$2 AND response='time_proposed' AND proposed_start_at>NOW()`, meetingID, participantID).Scan(&startsAt, &endsAt)
		} else if kind == "submitter" {
			err = tx.QueryRow(ctx, `SELECT proposed_start_at,proposed_end_at FROM meeting_submitter_participants WHERE meeting_id=$1 AND submitter_id=$2 AND response='time_proposed' AND proposed_start_at>NOW()`, meetingID, participantID).Scan(&startsAt, &endsAt)
		} else {
			return meetingapp.ErrInvalidInput
		}
		if errors.Is(err, pgx.ErrNoRows) {
			return meetingapp.ErrNotFound
		}
		if err != nil {
			return err
		}
	}
	if !startsAt.After(time.Now()) || !endsAt.After(startsAt) {
		return meetingapp.ErrConflict
	}
	var internalIDs, submitterIDs []string
	if err = tx.QueryRow(ctx, `SELECT ARRAY(SELECT user_id::text FROM meeting_internal_participants WHERE meeting_id=$1 AND response<>'not_attending'),ARRAY(SELECT submitter_id::text FROM meeting_submitter_participants WHERE meeting_id=$1 AND response<>'not_attending')`, meetingID).Scan(&internalIDs, &submitterIDs); err != nil {
		return err
	}
	if err = checkScheduleConflict(ctx, tx, actorID, meetingID, internalIDs, submitterIDs, startsAt, endsAt); err != nil {
		return err
	}
	if _, err = tx.Exec(ctx, `UPDATE meetings SET starts_at=$2,ends_at=$3,updated_at=NOW() WHERE id=$1`, meetingID, startsAt, endsAt); err != nil {
		return err
	}
	if _, err = tx.Exec(ctx, `UPDATE meeting_internal_participants p SET response=CASE WHEN p.user_id=m.created_by OR ($2='internal' AND p.user_id::text=$3) THEN 'attending' ELSE 'pending' END,proposed_start_at=NULL,proposed_end_at=NULL,response_comment='',responded_at=CASE WHEN p.user_id=m.created_by OR ($2='internal' AND p.user_id::text=$3) THEN NOW() ELSE NULL END FROM meetings m WHERE p.meeting_id=m.id AND m.id=$1`, meetingID, kind, participantID); err != nil {
		return err
	}
	if _, err = tx.Exec(ctx, `UPDATE meeting_submitter_participants p SET response=CASE WHEN p.submitter_id=m.created_by_submitter OR ($2='submitter' AND p.submitter_id::text=$3) THEN 'attending' ELSE 'pending' END,proposed_start_at=NULL,proposed_end_at=NULL,response_comment='',responded_at=CASE WHEN p.submitter_id=m.created_by_submitter OR ($2='submitter' AND p.submitter_id::text=$3) THEN NOW() ELSE NULL END FROM meetings m WHERE p.meeting_id=m.id AND m.id=$1`, meetingID, kind, participantID); err != nil {
		return err
	}
	if _, err = tx.Exec(ctx, `INSERT INTO notifications(user_id,meeting_id,type,title,message) SELECT user_id,$1,'meeting_reschedule',$2,'Время встречи изменено. Подтвердите участие.' FROM meeting_internal_participants WHERE meeting_id=$1 AND response='pending'`, meetingID, "Перенесена встреча: "+title); err != nil {
		return err
	}
	if _, err = tx.Exec(ctx, `INSERT INTO helpdesk_submitter_notifications(submitter_id,meeting_id,title,message) SELECT submitter_id,$1,$2,'Время встречи изменено. Подтвердите участие.' FROM meeting_submitter_participants WHERE meeting_id=$1 AND response='pending'`, meetingID, "Перенесена встреча: "+title); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

func meetingResponseLabel(response string) string {
	switch response {
	case "attending":
		return "Буду"
	case "not_attending":
		return "Не буду"
	case "time_proposed":
		return "Предложено другое время"
	}
	return "Ожидает ответа"
}
func notifyMeetingOrganizer(ctx context.Context, tx pgx.Tx, creator, meetingID, kind, title, message string) error {
	if id, ok := strings.CutPrefix(creator, "submitter:"); ok {
		_, err := tx.Exec(ctx, `INSERT INTO helpdesk_submitter_notifications(submitter_id,meeting_id,title,message) VALUES($1,$2,$3,$4)`, id, meetingID, title, message)
		return err
	}
	_, err := tx.Exec(ctx, `INSERT INTO notifications(user_id,meeting_id,type,title,message) VALUES($1,$2,$3,$4,$5)`, creator, meetingID, kind, title, message)
	return err
}
func (r *MeetingRepository) ResolvePublicActor(ctx context.Context, token string) (string, error) {
	var id string
	err := r.pool.QueryRow(ctx, `SELECT s.id::text FROM helpdesk_submitters s WHERE s.is_active AND (s.access_token_hash=$1 OR EXISTS(SELECT 1 FROM helpdesk_submitter_token_history h WHERE h.submitter_id=s.id AND h.token_hash=$1))`, token).Scan(&id)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", meetingapp.ErrNotFound
	}
	return id, err
}
func (r *MeetingRepository) PublicDirectory(ctx context.Context, token string) (*meetingapp.PublicDirectory, error) {
	if _, err := r.ResolvePublicActor(ctx, token); err != nil {
		return nil, err
	}
	submitters, err := r.ListSubmitters(ctx)
	if err != nil {
		return nil, err
	}
	result := &meetingapp.PublicDirectory{Internal: make([]meetingapp.SubmitterOption, 0), Submitters: submitters}
	rows, err := r.pool.Query(ctx, `SELECT id::text,first_name,last_name FROM users WHERE is_active ORDER BY last_name,first_name`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var p meetingapp.SubmitterOption
		if err := rows.Scan(&p.ID, &p.FirstName, &p.LastName); err != nil {
			return nil, err
		}
		result.Internal = append(result.Internal, p)
	}
	return result, rows.Err()
}

// SaveResult сохраняет итог и отметки участников в одной транзакции.
func (r *MeetingRepository) SaveResult(ctx context.Context, actorID, meetingID string, in meetingapp.MeetingResultInput) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	var organizer, status string
	var started, finished bool
	err = tx.QueryRow(ctx, `SELECT COALESCE(created_by::text,'submitter:'||created_by_submitter::text),status,starts_at<=NOW(),ends_at<=NOW() FROM meetings WHERE id=$1 FOR UPDATE`, meetingID).Scan(&organizer, &status, &started, &finished)
	if errors.Is(err, pgx.ErrNoRows) {
		return meetingapp.ErrNotFound
	}
	if err != nil {
		return err
	}
	if organizer != actorID {
		return meetingapp.ErrForbidden
	}
	if status == "cancelled" || !started || (in.Outcome != nil && !finished) {
		return meetingapp.ErrConflict
	}
	for _, v := range in.Attendance {
		var tag pgconn.CommandTag
		switch v.ParticipantType {
		case "internal":
			tag, err = tx.Exec(ctx, `UPDATE meeting_internal_participants SET attended=$3 WHERE meeting_id=$1 AND user_id=$2`, meetingID, v.ParticipantID, v.Attended)
		case "submitter":
			tag, err = tx.Exec(ctx, `UPDATE meeting_submitter_participants SET attended=$3 WHERE meeting_id=$1 AND submitter_id=$2`, meetingID, v.ParticipantID, v.Attended)
		case "external":
			tag, err = tx.Exec(ctx, `UPDATE meeting_external_participants SET attended=$3 WHERE meeting_id=$1 AND id=$2`, meetingID, v.ParticipantID, v.Attended)
		default:
			return meetingapp.ErrInvalidInput
		}
		if err != nil {
			return err
		}
		if tag.RowsAffected() != 1 {
			return meetingapp.ErrNotFound
		}
	}
	if in.Outcome != nil {
		if _, err = tx.Exec(ctx, `UPDATE meetings SET outcome=$2,status='completed',updated_at=NOW() WHERE id=$1`, meetingID, *in.Outcome); err != nil {
			return err
		}
	}
	return tx.Commit(ctx)
}

// checkScheduleConflict вызывается под транзакционной блокировкой планирования.
// Название раскрывается лишь участнику существующей встречи.
func checkScheduleConflict(ctx context.Context, tx pgx.Tx, viewer, excluded string, users, submitters []string, start, end time.Time) error {
	if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(174329881, 1)`); err != nil {
		return err
	}
	var conflict meetingapp.ScheduleConflict
	err := tx.QueryRow(ctx, `
 SELECT CASE WHEN EXISTS(SELECT 1 FROM meeting_internal_participants x WHERE x.meeting_id=m.id AND x.user_id::text=$6)
 OR EXISTS(SELECT 1 FROM meeting_submitter_participants x WHERE x.meeting_id=m.id AND 'submitter:'||x.submitter_id::text=$6)
 THEN m.title ELSE 'Встреча' END,m.starts_at,m.ends_at,p.name
 FROM meetings m
 JOIN LATERAL (
 SELECT u.last_name||' '||u.first_name AS name FROM meeting_internal_participants q JOIN users u ON u.id=q.user_id
 WHERE q.meeting_id=m.id AND q.response<>'not_attending' AND q.user_id::text=ANY($3::text[])
 UNION ALL
 SELECT h.last_name||' '||h.first_name FROM meeting_submitter_participants q JOIN helpdesk_submitters h ON h.id=q.submitter_id
 WHERE q.meeting_id=m.id AND q.response<>'not_attending' AND q.submitter_id::text=ANY($4::text[])
 ) p ON TRUE
 WHERE m.status='scheduled' AND m.starts_at<$2 AND m.ends_at>$1 AND m.id::text<>$5
 ORDER BY m.starts_at,m.id LIMIT 1`, start, end, users, submitters, excluded, viewer).Scan(&conflict.Title, &conflict.StartsAt, &conflict.EndsAt, &conflict.Participant)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("проверка пересечений встреч: %w", err)
	}
	return &conflict
}
