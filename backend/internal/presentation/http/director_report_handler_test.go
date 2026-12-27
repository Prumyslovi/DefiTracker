package http

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	reportsapp "defitracker/internal/application/reports"
	"defitracker/internal/infrastructure/postgres"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
)

func TestDirectorReportCanBeSavedAndUpdatedPostgres(t *testing.T) {
	adminDSN:=os.Getenv("TEST_DATABASE_URL")
	appDSN:=os.Getenv("TEST_APP_DATABASE_URL")
	if adminDSN==""||appDSN=="" { t.Skip("Для интеграционного теста нужны TEST_DATABASE_URL и TEST_APP_DATABASE_URL") }
	ctx,cancel:=context.WithTimeout(context.Background(),30*time.Second)
	defer cancel()
	adminPool,err:=pgxpool.New(ctx,adminDSN);if err!=nil{t.Fatal(err)};t.Cleanup(adminPool.Close)
	appPool,err:=pgxpool.New(ctx,appDSN);if err!=nil{t.Fatal(err)};t.Cleanup(appPool.Close)
	if err:=adminPool.Ping(ctx);err!=nil{t.Fatal(err)}
	if err:=appPool.Ping(ctx);err!=nil{t.Fatal(err)}
	var actor string
	if err:=adminPool.QueryRow(ctx,`INSERT INTO users(email,password_hash,first_name,last_name,role,is_active) VALUES('report-'||gen_random_uuid()::text||'@example.test','test-hash','Тест','Отчётов','admin',TRUE) RETURNING id::text`).Scan(&actor);err!=nil{t.Fatal(err)}
	t.Cleanup(func(){_,_=adminPool.Exec(context.Background(),`DELETE FROM users WHERE id=$1`,actor)})
	previousMode:=gin.Mode();gin.SetMode(gin.TestMode);t.Cleanup(func(){gin.SetMode(previousMode)})
	handler:=NewDirectorReportHandler(reportsapp.NewService(postgres.NewDirectorReportRepository(appPool)))
	router:=gin.New()
	router.PUT("/reports/director/:month",func(c *gin.Context){c.Set("user_id",actor);handler.Save(c)})
	router.GET("/reports/director/:month",handler.Get)
	month:="2099-11"
	if _,err:=adminPool.Exec(ctx,`DELETE FROM director_reports WHERE report_month=$1`,month+"-01");err!=nil{t.Fatal(err)}
	t.Cleanup(func(){_,_=adminPool.Exec(context.Background(),`DELETE FROM director_reports WHERE report_month=$1`,month+"-01")})
	for _,content:=range []string{"Первый вариант","Обновлённый вариант"}{
		body,_:=json.Marshal(map[string]string{"content":content})
		request:=httptest.NewRequest(http.MethodPut,"/reports/director/"+month,bytes.NewReader(body))
		request.Header.Set("Content-Type","application/json")
		response:=httptest.NewRecorder();router.ServeHTTP(response,request)
		if response.Code!=http.StatusOK{t.Fatalf("сохранение отчёта вернуло %d: %s",response.Code,response.Body.String())}
	}
	request:=httptest.NewRequest(http.MethodGet,"/reports/director/"+month,nil)
	response:=httptest.NewRecorder();router.ServeHTTP(response,request)
	if response.Code!=http.StatusOK{t.Fatalf("чтение отчёта вернуло %d: %s",response.Code,response.Body.String())}
	var result struct{Content string `json:"content"`}
	if err:=json.Unmarshal(response.Body.Bytes(),&result);err!=nil{t.Fatal(err)}
	if result.Content!="Обновлённый вариант"{t.Fatalf("ожидался последний текст отчёта, получено %q",result.Content)}
	var count int
	if err:=appPool.QueryRow(ctx,`SELECT COUNT(*) FROM director_reports WHERE report_month=$1`,month+"-01").Scan(&count);err!=nil{t.Fatal(err)}
	if count!=1{t.Fatalf("ожидалась одна запись отчёта за месяц, получено %d",count)}
}

func TestMonthlyReportIncludesSuccessfulAndTestingWorkFromSelectedMonth(t *testing.T) {
	adminDSN := os.Getenv("TEST_DATABASE_URL")
	appDSN := os.Getenv("TEST_APP_DATABASE_URL")
	if adminDSN == "" || appDSN == "" {
		t.Skip("Для интеграционного теста нужны TEST_DATABASE_URL и TEST_APP_DATABASE_URL")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	adminPool, err := pgxpool.New(ctx, adminDSN)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(adminPool.Close)
	appPool, err := pgxpool.New(ctx, appDSN)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(appPool.Close)

	var actor string
	if err := adminPool.QueryRow(ctx, `
		INSERT INTO users(email,password_hash,first_name,last_name,role,is_active)
		VALUES('report-tasks-'||gen_random_uuid()::text||'@example.test','test-hash','Тест','Отчётов','admin',TRUE)
		RETURNING id::text
	`).Scan(&actor); err != nil {
		t.Fatal(err)
	}
	var taskIDs []string
	t.Cleanup(func() {
		if len(taskIDs) > 0 {
			_, _ = adminPool.Exec(context.Background(), `DELETE FROM task_status_history WHERE task_id=ANY($1::uuid[])`, taskIDs)
			_, _ = adminPool.Exec(context.Background(), `DELETE FROM task_assignees WHERE task_id=ANY($1::uuid[])`, taskIDs)
			_, _ = adminPool.Exec(context.Background(), `DELETE FROM task_cycles WHERE task_id=ANY($1::uuid[])`, taskIDs)
			_, _ = adminPool.Exec(context.Background(), `DELETE FROM tasks WHERE id=ANY($1::uuid[])`, taskIDs)
		}
		_, _ = adminPool.Exec(context.Background(), `DELETE FROM users WHERE id=$1`, actor)
	})

	monthStart := time.Date(2099, time.November, 1, 0, 0, 0, 0, time.UTC)
	items := []struct {
		title  string
		status string
		at     time.Time
	}{
		{title: "Успешная задача", status: "successful", at: time.Date(2099, 11, 12, 9, 0, 0, 0, time.FixedZone("MSK", 3*60*60))},
		{title: "Задача на тестировании", status: "testing", at: time.Date(2099, 11, 18, 14, 0, 0, 0, time.FixedZone("MSK", 3*60*60))},
	}
	for index, item := range items {
		var taskID, cycleID string
		if err := adminPool.QueryRow(ctx, `
			INSERT INTO tasks(title,description,type,status,priority,created_by)
			VALUES($1,$2,'standard',$3,'normal',$4)
			RETURNING id::text
		`, item.title, "Описание "+item.title, item.status, actor).Scan(&taskID); err != nil {
			t.Fatal(err)
		}
		taskIDs = append(taskIDs, taskID)
		var completedAt, testingAt *time.Time
		if item.status == "successful" {
			completedAt = &item.at
		} else {
			testingAt = &item.at
		}
		if err := adminPool.QueryRow(ctx, `
			INSERT INTO task_cycles(task_id,cycle_number,completed_at,testing_at)
			VALUES($1,1,$2,$3)
			RETURNING id::text
		`, taskID, completedAt, testingAt).Scan(&cycleID); err != nil {
			t.Fatal(err)
		}
		if _, err := adminPool.Exec(ctx, `
			INSERT INTO task_status_history(task_id,cycle_id,previous_status,new_status,changed_by,created_at)
			VALUES($1,$2,NULL,$3,$4,$5)
		`, taskID, cycleID, item.status, actor, item.at); err != nil {
			t.Fatal(err)
		}
		if index == 0 {
			if _, err := adminPool.Exec(ctx, `
				INSERT INTO task_assignees(task_id,user_id,assigned_by) VALUES($1,$2,$2)
			`, taskID, actor); err != nil {
				t.Fatal(err)
			}
		}
	}

	result, err := postgres.NewDirectorReportRepository(appPool).ListMonthlyCompletedTasks(ctx, monthStart)
	if err != nil {
		t.Fatal(err)
	}
	if len(result) != 2 {
		t.Fatalf("ожидались две завершённые задачи, получено %d: %+v", len(result), result)
	}
	if result[0].Title != "Задача на тестировании" || result[0].Status != "testing" {
		t.Fatalf("задача на тестировании не попала в отчёт корректно: %+v", result[0])
	}
	if result[1].Title != "Успешная задача" || result[1].Status != "successful" {
		t.Fatalf("успешная задача не попала в отчёт корректно: %+v", result[1])
	}
	if result[1].Description != "Описание Успешная задача" || len(result[1].AssigneeIDs) != 1 || result[1].AssigneeIDs[0] != actor {
		t.Fatalf("отчёт потерял описание или исполнителя: %+v", result[1])
	}
}
