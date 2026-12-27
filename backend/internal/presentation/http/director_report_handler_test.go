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

