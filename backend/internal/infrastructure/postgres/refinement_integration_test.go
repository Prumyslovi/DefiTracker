package postgres

import (
	"context"
	"testing"
	"time"

	helpdeskapp "defitracker/internal/application/helpdesk"
	meetingapp "defitracker/internal/application/meetings"
	taskapp "defitracker/internal/application/tasks"
	userapp "defitracker/internal/application/users"
)

func TestPublicMeetingOrganizerAndRevocationPostgres(t *testing.T) {
	pool, ctx := openIntegrationPool(t)
	appPool := openIntegrationAppPool(t)
	admin := createIntegrationUser(t, pool, ctx)
	invitee := createIntegrationUser(t, pool, ctx)
	outsider := createIntegrationUser(t, pool, ctx)
	createSubmitter := func() (string, string) {
		var id, hash string
		err := pool.QueryRow(ctx, `INSERT INTO helpdesk_submitters(first_name,last_name,department,access_token_hash,created_by) VALUES('Анна','Тест','ИТ',encode(gen_random_bytes(32),'hex'),$1) RETURNING id::text,access_token_hash`, admin).Scan(&id, &hash)
		if err != nil {
			t.Fatal(err)
		}
		return id, hash
	}
	organizer, token := createSubmitter()
	other, otherToken := createSubmitter()
	var oldToken string
	if err := pool.QueryRow(ctx, `INSERT INTO helpdesk_submitter_token_history(submitter_id,token_hash) VALUES($1,encode(gen_random_bytes(32),'hex')) RETURNING token_hash`, organizer).Scan(&oldToken); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		c := context.Background()
		_, _ = pool.Exec(c, `DELETE FROM notifications WHERE meeting_id IN(SELECT id FROM meetings WHERE created_by_submitter=$1)`, organizer)
		_, _ = pool.Exec(c, `DELETE FROM helpdesk_submitter_notifications WHERE meeting_id IN(SELECT id FROM meetings WHERE created_by_submitter=$1)`, organizer)
		_, _ = pool.Exec(c, `DELETE FROM meetings WHERE created_by_submitter=$1`, organizer)
		_, _ = pool.Exec(c, `DELETE FROM helpdesk_submitters WHERE id IN($1,$2)`, organizer, other)
		_, _ = pool.Exec(c, `DELETE FROM auth_events WHERE user_id=$1`, admin)
		_, _ = pool.Exec(c, `DELETE FROM users WHERE id IN($1,$2,$3)`, admin, invitee, outsider)
	})
	service := meetingapp.NewService(NewMeetingRepository(appPool))
	start := time.Now().Add(2 * time.Hour)
	in := meetingapp.CreateInput{Title: "Встреча из Helpdesk", LocationType: "video", LocationDetails: "https://example.test/meeting", StartsAt: start, EndsAt: start.Add(time.Hour), InternalParticipantIDs: []string{invitee}, SubmitterIDs: []string{other}, ExternalParticipants: []meetingapp.ExternalParticipantInput{{FirstName: "Иван", LastName: "Тест"}}}
	if _, err := service.CreatePublic(ctx, "bad", in); err != meetingapp.ErrInvalidInput {
		t.Fatalf("неверный токен: %v", err)
	}
	item, err := service.CreatePublic(ctx, token, in)
	if err != nil {
		t.Fatal(err)
	}
	if item.CreatedBy != "" || item.CreatedBySubmitter != organizer || item.LocationType != "video" || item.LocationDetails != in.LocationDetails || len(item.SubmitterParticipants) != 2 {
		t.Fatalf("неверная встреча: %+v", item)
	}
	public, err := service.PublicList(ctx, token)
	if err != nil || len(public) != 1 || !public[0].IsOrganizer {
		t.Fatalf("организатор не получил встречу: %+v %v", public, err)
	}
	otherList, err := service.PublicList(ctx, otherToken)
	if err != nil || len(otherList) != 1 || otherList[0].IsOrganizer {
		t.Fatalf("приглашённый не должен быть организатором: %+v %v", otherList, err)
	}
	list, err := service.List(ctx, outsider)
	if err != nil {
		t.Fatal(err)
	}
	for _, m := range list {
		if m.ID == item.ID && (m.IsParticipant || m.LocationDetails != "" || m.CreatedBySubmitter != "") {
			t.Fatalf("утечка данных встречи: %+v", m)
		}
	}
	if err = service.PublicReschedule(ctx, otherToken, item.ID, start.Add(time.Hour), start.Add(2*time.Hour)); err != meetingapp.ErrForbidden {
		t.Fatalf("чужой перенос: %v", err)
	}
	if err = service.RespondInternal(ctx, invitee, item.ID, meetingapp.ResponseInput{Response: "attending"}); err != nil {
		t.Fatal(err)
	}
	var count int
	if err = appPool.QueryRow(ctx, `SELECT COUNT(*) FROM helpdesk_submitter_notifications WHERE submitter_id=$1 AND meeting_id=$2`, organizer, item.ID).Scan(&count); err != nil || count != 1 {
		t.Fatalf("ответ не доставлен организатору: %d %v", count, err)
	}
	if err = service.PublicReschedule(ctx, token, item.ID, start.Add(time.Hour), start.Add(2*time.Hour)); err != nil {
		t.Fatal(err)
	}
	if _, err = pool.Exec(ctx, `UPDATE meetings SET starts_at=NOW()-INTERVAL '2 hour',ends_at=NOW()-INTERVAL '1 hour' WHERE id=$1`, item.ID); err != nil {
		t.Fatal(err)
	}
	resultText := "Атомарный итог"
 result := meetingapp.MeetingResultInput{Outcome:&resultText,Attendance:[]meetingapp.AttendanceInput{{ParticipantType:"internal",ParticipantID:invitee,Attended:true},{ParticipantType:"internal",ParticipantID:outsider,Attended:true}}}
 if err=service.PublicResult(ctx,otherToken,item.ID,result);err!=meetingapp.ErrForbidden{t.Fatalf("чужой итог: %v",err)}
 if err=service.PublicResult(ctx,token,item.ID,result);err!=meetingapp.ErrNotFound{t.Fatalf("несуществующий участник: %v",err)}
 var storedOutcome string;var storedAttendance *bool
 if err=pool.QueryRow(ctx,`SELECT m.outcome,p.attended FROM meetings m JOIN meeting_internal_participants p ON p.meeting_id=m.id WHERE m.id=$1 AND p.user_id=$2`,item.ID,invitee).Scan(&storedOutcome,&storedAttendance);err!=nil{t.Fatal(err)}
 if storedOutcome!=""||storedAttendance!=nil{t.Fatalf("транзакция частично сохранилась: %q %+v",storedOutcome,storedAttendance)}
 result.Attendance=result.Attendance[:1]
 if err=service.PublicResult(ctx,token,item.ID,result);err!=nil{t.Fatalf("сохранение результата: %v",err)}
	input := meetingapp.AttendanceInput{ParticipantType: "internal", ParticipantID: invitee, Attended: true}
	if err = service.PublicAttendance(ctx, otherToken, item.ID, input); err != meetingapp.ErrForbidden {
		t.Fatalf("отметка чужой встречи: %v", err)
	}
	if err = service.PublicAttendance(ctx, token, item.ID, input); err != nil {
		t.Fatal(err)
	}
	if err = service.PublicOutcome(ctx, token, item.ID, "Итог"); err != nil {
		t.Fatal(err)
	}
	if err = helpdeskapp.NewService(NewHelpdeskRepository(appPool)).DeactivateSubmitter(ctx, organizer, admin); err != nil {
		t.Fatal(err)
	}
	for _, hash := range []string{token, oldToken} {
		if _, err = service.PublicList(ctx, hash); err != meetingapp.ErrNotFound {
			t.Fatalf("ссылка не отозвана: %v", err)
		}
	}
	otherList, err = service.PublicList(ctx, otherToken)
	if err != nil || len(otherList) != 1 || otherList[0].Outcome != "Итог" || otherList[0].InternalParticipants[0].Attended == nil || !*otherList[0].InternalParticipants[0].Attended {
		t.Fatalf("история потеряна после удаления организатора: %+v %v", otherList, err)
	}
}

func TestProfileAvailabilityAndTaskHistoryPostgres(t *testing.T) {
	pool, ctx := openIntegrationPool(t)
	app := openIntegrationAppPool(t)
	actor := createIntegrationUser(t, pool, ctx)
	t.Cleanup(func() { cleanupIntegrationTaskData(context.Background(), pool, actor) })
	users := NewUserManagementRepository(app)
	user, err := users.Get(ctx, actor)
	if err != nil {
		t.Fatal(err)
	}
	status := "busy"
	service := userapp.NewService(users, nil, nil)
	updated, err := service.UpdateProfile(ctx, actor, userapp.ProfileInput{Email: user.Email, FirstName: "Иван", LastName: "Тест", Availability: &status})
	if err != nil || updated.Availability != "busy" {
		t.Fatalf("статус не сохранён: %+v %v", updated, err)
	}
	current, err := users.Get(ctx, actor)
	if err != nil || current.Availability != "busy" {
		t.Fatalf("статус не загружен: %+v %v", current, err)
	}
	tasks := NewTaskRepository(app)
	task, err := tasks.Create(ctx, actor, taskapp.CreateInput{Title: "Проверка истории", Priority: "normal", AssigneeIDs: []string{actor}})
	if err != nil {
		t.Fatal(err)
	}
	if _, err = tasks.Transition(ctx, actor, false, task.ID, "in_progress", ""); err != nil {
		t.Fatal(err)
	}
	history, err := tasks.History(ctx, actor, false, task.ID, 50, "")
	if err != nil || len(history.Items) < 2 || history.Items[0].ActorName != "Тест Иван" {
		t.Fatalf("история не получена: %+v %v", history, err)
	}
}
