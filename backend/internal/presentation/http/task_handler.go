package http

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io"
	"log"
	"path/filepath"
	"strings"
	"time"
	"net/http"
	"strconv"

	taskapp "defitracker/internal/application/tasks"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
)

type TaskHandler struct{ service *taskapp.Service; pool *pgxpool.Pool }

func NewTaskHandler(service *taskapp.Service, pool *pgxpool.Pool) *TaskHandler {
	return &TaskHandler{service: service, pool: pool}
}

type TaskAttachment struct {
	ID string `json:"id"`
	Name string `json:"name"`
	MediaType string `json:"media_type"`
	Size int64 `json:"size_bytes"`
	CreatedAt time.Time `json:"created_at"`
}

func (h *TaskHandler) ensureTaskAccess(c *gin.Context) bool {
	if _, err := h.service.Get(c.Request.Context(), c.GetString("user_id"), c.GetString("user_role"), c.Param("id")); err != nil {
		taskError(c, err)
		return false
	}
	return true
}

func (h *TaskHandler) ListAttachments(c *gin.Context) {
	if !h.ensureTaskAccess(c) { return }
	rows, err := h.pool.Query(c.Request.Context(), `SELECT id::text,original_name,media_type,size_bytes,created_at FROM task_attachments WHERE task_id=$1 ORDER BY created_at,id`, c.Param("id"))
	if err != nil { c.JSON(http.StatusInternalServerError, gin.H{"error":"task attachments unavailable"}); return }
	defer rows.Close()
	items := make([]TaskAttachment, 0)
	for rows.Next() {
		var item TaskAttachment
		if err := rows.Scan(&item.ID,&item.Name,&item.MediaType,&item.Size,&item.CreatedAt); err != nil { c.JSON(http.StatusInternalServerError, gin.H{"error":"task attachments unavailable"}); return }
		items = append(items,item)
	}
	if err := rows.Err(); err != nil { c.JSON(http.StatusInternalServerError, gin.H{"error":"task attachments unavailable"}); return }
	c.JSON(http.StatusOK, gin.H{"items":items})
}

func (h *TaskHandler) UploadAttachment(c *gin.Context) {
	if !h.ensureTaskAccess(c) { return }
	c.Request.Body = http.MaxBytesReader(c.Writer,c.Request.Body,52<<20)
	file,header,err := c.Request.FormFile("file")
	if err != nil { c.JSON(http.StatusBadRequest,gin.H{"error":"file is required"}); return }
	defer file.Close()
	if header.Size < 1 || header.Size > 50<<20 { c.JSON(http.StatusRequestEntityTooLarge,gin.H{"error":"file size must be 1-50 MiB"}); return }
	data,err := io.ReadAll(io.LimitReader(file,(50<<20)+1))
	if err != nil || len(data)==0 || len(data)>50<<20 { c.JSON(http.StatusBadRequest,gin.H{"error":"invalid file"}); return }
	media := http.DetectContentType(data)
	if strings.Contains(media,"x-dosexec") || strings.Contains(media,"x-executable") || strings.Contains(media,"x-sh") { c.JSON(http.StatusUnsupportedMediaType,gin.H{"error":"unsupported file type"}); return }
	name := filepath.Base(header.Filename)
	if len(name)>255 { name=name[:255] }
	sum := sha256.Sum256(data)
	var id string
	err = h.pool.QueryRow(c.Request.Context(),`INSERT INTO task_attachments(task_id,uploaded_by,storage_key,original_name,media_type,size_bytes,sha256,data) VALUES($1,$2,gen_random_uuid()::text,$3,$4,$5,$6,$7) RETURNING id::text`,c.Param("id"),c.GetString("user_id"),name,media,int64(len(data)),hex.EncodeToString(sum[:]),data).Scan(&id)
	if err != nil { c.JSON(http.StatusInternalServerError,gin.H{"error":"could not store task attachment"}); return }
	c.JSON(http.StatusCreated,TaskAttachment{ID:id,Name:name,MediaType:media,Size:int64(len(data)),CreatedAt:time.Now()})
}

func (h *TaskHandler) DownloadAttachment(c *gin.Context) {
	if !h.ensureTaskAccess(c) { return }
	var name,media string
	var data []byte
	err := h.pool.QueryRow(c.Request.Context(),`SELECT original_name,media_type,data FROM task_attachments WHERE id=$1 AND task_id=$2`,c.Param("attachment_id"),c.Param("id")).Scan(&name,&media,&data)
	if err != nil { c.JSON(http.StatusNotFound,gin.H{"error":"attachment not found"}); return }
	c.Header("Content-Disposition","attachment")
	c.Data(http.StatusOK,media,data)
}

func (h *TaskHandler) DeleteAttachment(c *gin.Context) {
	if !h.ensureTaskAccess(c) { return }
	tag,err := h.pool.Exec(c.Request.Context(),`DELETE FROM task_attachments WHERE id=$1 AND task_id=$2`,c.Param("attachment_id"),c.Param("id"))
	if err != nil { c.JSON(http.StatusInternalServerError,gin.H{"error":"could not delete task attachment"}); return }
	if tag.RowsAffected()==0 { c.JSON(http.StatusNotFound,gin.H{"error":"attachment not found"}); return }
	c.Status(http.StatusNoContent)
}

type HelpdeskRequestLink struct { ID string `json:"id"`; Title string `json:"title"`; Status string `json:"status"`; SubmittedAt time.Time `json:"submitted_at"` }
func (h *TaskHandler) HelpdeskRequests(c *gin.Context) {
 if c.GetString("user_role")!="admin" { c.JSON(200,gin.H{"items":[]HelpdeskRequestLink{}});return }
 if _,err:=h.service.Get(c.Request.Context(),c.GetString("user_id"),c.GetString("user_role"),c.Param("id"));err!=nil{taskError(c,err);return}
 rows,err:=h.pool.Query(c.Request.Context(),`SELECT q.id::text,q.title,q.status::text,q.submitted_at FROM helpdesk_request_tasks l JOIN helpdesk_requests q ON q.id=l.request_id WHERE l.task_id=$1 ORDER BY q.submitted_at DESC`,c.Param("id"));if err!=nil{c.JSON(500,gin.H{"error":"helpdesk references unavailable"});return};defer rows.Close();items:=make([]HelpdeskRequestLink,0);for rows.Next(){var item HelpdeskRequestLink;if err:=rows.Scan(&item.ID,&item.Title,&item.Status,&item.SubmittedAt);err!=nil{c.JSON(500,gin.H{"error":"helpdesk references unavailable"});return};items=append(items,item)};if err:=rows.Err();err!=nil{c.JSON(500,gin.H{"error":"helpdesk references unavailable"});return};c.JSON(200,gin.H{"items":items})
}

type createTaskRequest struct {
	Title string `json:"title"`
	Description string `json:"description"`
	Priority string `json:"priority"`
	PlannedStartDate string `json:"planned_start_date"`
	PlannedDueDate string `json:"planned_due_date"`
	AssigneeIDs []string `json:"assignee_ids"`
	HelpdeskRequestIDs []string `json:"helpdesk_request_ids"`
}

type updateTaskRequest struct {
	Title *string `json:"title"`
	Description *string `json:"description"`
	Priority *string `json:"priority"`
	PlannedStartDate *string `json:"planned_start_date"`
	PlannedDueDate *string `json:"planned_due_date"`
	AddAssigneeIDs []string `json:"add_assignee_ids"`
	RemoveAssigneeIDs []string `json:"remove_assignee_ids"`
	AddHelpdeskRequestIDs []string `json:"add_helpdesk_request_ids"`
}

type statusRequest struct {
	Status string `json:"status" binding:"required"`
	Reason string `json:"reason"`
}

type commentRequest struct {
	Content string `json:"content" binding:"required"`
}

func (h *TaskHandler) Create(c *gin.Context) {
	var req createTaskRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request"})
		return
	}
	if len(req.HelpdeskRequestIDs)>0 && c.GetString("user_role")!="admin" { c.JSON(http.StatusForbidden,gin.H{"error":"forbidden"});return }
	start, err := taskapp.ParseDate(req.PlannedStartDate)
	if err != nil { taskError(c, err); return }
	due, err := taskapp.ParseDate(req.PlannedDueDate)
	if err != nil { taskError(c, err); return }
	result, err := h.service.Create(c.Request.Context(), c.GetString("user_id"), taskapp.CreateInput{
		Title: req.Title, Description: req.Description, Priority: req.Priority,
		PlannedStartDate: start, PlannedDueDate: due, AssigneeIDs: req.AssigneeIDs, HelpdeskRequestIDs:req.HelpdeskRequestIDs,
	})
	if err != nil { taskError(c, err); return }
	c.JSON(http.StatusCreated, result)
}

func (h *TaskHandler) List(c *gin.Context) {
	limit := 25
	if raw := c.Query("limit"); raw != "" {
		value, err := strconv.Atoi(raw)
		if err != nil { c.JSON(http.StatusBadRequest, gin.H{"error":"invalid limit"}); return }
		limit = value
	}
	createdFrom, err := taskapp.ParseDate(c.Query("created_from"))
	if err != nil { taskError(c, err); return }
	createdTo, err := taskapp.ParseDate(c.Query("created_to"))
	if err != nil { taskError(c, err); return }
	overdueOnly := false
	if raw := c.Query("overdue_only"); raw != "" {
		overdueOnly, err = strconv.ParseBool(raw)
		if err != nil { c.JSON(http.StatusBadRequest, gin.H{"error":"overdue_only must be true or false"}); return }
	}
	page, err := h.service.List(c.Request.Context(), c.GetString("user_id"), c.GetString("user_role"), taskapp.Filter{
		Status: c.Query("status"), Priority: c.Query("priority"), Type: c.Query("type"),
		Search: c.Query("search"), AssignedTo: c.Query("assigned_to"), CreatedBy: c.Query("created_by"),
		CreatedFrom: createdFrom, CreatedTo: createdTo, OverdueOnly: overdueOnly,
		IncludeArchived: c.Query("include_archived") == "true",
		Cursor: c.Query("cursor"), Limit: limit,
	})
	if err != nil { taskError(c, err); return }
	c.JSON(http.StatusOK, page)
}

func (h *TaskHandler) Get(c *gin.Context) {
	result, err := h.service.Get(c.Request.Context(), c.GetString("user_id"), c.GetString("user_role"), c.Param("id"))
	if err != nil { taskError(c, err); return }
	c.JSON(http.StatusOK, result)
}

func (h *TaskHandler) Update(c *gin.Context) {
	var req updateTaskRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error":"invalid request"})
		return
	}
	if len(req.AddHelpdeskRequestIDs)>0 && c.GetString("user_role")!="admin" { c.JSON(http.StatusForbidden,gin.H{"error":"forbidden"});return }
	var start **time.Time
	var due **time.Time
	if req.PlannedStartDate != nil {
		parsed, err := taskapp.ParseDate(*req.PlannedStartDate)
		if err != nil { taskError(c, err); return }
		start = &parsed
	}
	if req.PlannedDueDate != nil {
		parsed, err := taskapp.ParseDate(*req.PlannedDueDate)
		if err != nil { taskError(c, err); return }
		due = &parsed
	}
	result, err := h.service.Update(c.Request.Context(), c.GetString("user_id"), c.GetString("user_role"), c.Param("id"), taskapp.UpdateInput{
		Title:req.Title, Description:req.Description, Priority:req.Priority,
		PlannedStartDate:start, PlannedDueDate:due, AddAssigneeIDs:req.AddAssigneeIDs, RemoveAssigneeIDs:req.RemoveAssigneeIDs, AddHelpdeskRequestIDs:req.AddHelpdeskRequestIDs,
	})
	if err != nil { taskError(c, err); return }
	c.JSON(http.StatusOK, result)
}

func (h *TaskHandler) Transition(c *gin.Context) {
	var req statusRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error":"invalid request"})
		return
	}
	result, err := h.service.Transition(c.Request.Context(), c.GetString("user_id"), c.GetString("user_role"),
		c.Param("id"), req.Status, req.Reason)
	if err != nil { taskError(c, err); return }
	c.JSON(http.StatusOK, result)
}

func (h *TaskHandler) Archive(c *gin.Context) {
	if err := h.service.Archive(c.Request.Context(), c.GetString("user_id"), c.GetString("user_role"), c.Param("id"), true); err != nil {
		taskError(c, err); return
	}
	c.Status(http.StatusNoContent)
}

func (h *TaskHandler) Unarchive(c *gin.Context) {
	if err := h.service.Archive(c.Request.Context(), c.GetString("user_id"), c.GetString("user_role"), c.Param("id"), false); err != nil {
		taskError(c, err); return
	}
	c.Status(http.StatusNoContent)
}

func (h *TaskHandler) History(c *gin.Context) {
	limit := queryLimit(c, 50)
	result, err := h.service.History(c.Request.Context(), c.GetString("user_id"), c.GetString("user_role"), c.Param("id"), limit, c.Query("cursor"))
	if err != nil { taskError(c, err); return }
	c.JSON(http.StatusOK, result)
}

func (h *TaskHandler) Comments(c *gin.Context) {
	limit := queryLimit(c, 50)
	result, err := h.service.ListComments(c.Request.Context(), c.GetString("user_id"), c.GetString("user_role"), c.Param("id"), limit, c.Query("cursor"))
	if err != nil { taskError(c, err); return }
	c.JSON(http.StatusOK, result)
}

func (h *TaskHandler) AddComment(c *gin.Context) {
	var req commentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error":"invalid request"})
		return
	}
	result, err := h.service.AddComment(c.Request.Context(), c.GetString("user_id"), c.GetString("user_role"), c.Param("id"), req.Content)
	if err != nil { taskError(c, err); return }
	c.JSON(http.StatusCreated, result)
}

func (h *TaskHandler) EditComment(c *gin.Context) {
	var req commentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error":"invalid request"})
		return
	}
	result, err := h.service.EditComment(c.Request.Context(), c.GetString("user_id"), c.GetString("user_role"), c.Param("comment_id"), req.Content)
	if err != nil { taskError(c, err); return }
	c.JSON(http.StatusOK, result)
}

func queryLimit(c *gin.Context, fallback int) int {
	value, err := strconv.Atoi(c.DefaultQuery("limit", strconv.Itoa(fallback)))
	if err != nil { return 0 }
	return value
}

func taskError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, taskapp.ErrNotFound):
		c.JSON(http.StatusNotFound, gin.H{"error":"task not found"})
	case errors.Is(err, taskapp.ErrForbidden):
		c.JSON(http.StatusForbidden, gin.H{"error":"forbidden"})
	case errors.Is(err, taskapp.ErrInvalidInput):
		c.JSON(http.StatusBadRequest, gin.H{"error":"invalid input"})
	case errors.Is(err, taskapp.ErrInvalidTransition):
		c.JSON(http.StatusConflict, gin.H{"error":"invalid status transition"})
	case errors.Is(err, taskapp.ErrReasonRequired):
		c.JSON(http.StatusUnprocessableEntity, gin.H{"error":"reason is required"})
	default:
		log.Printf("Ошибка операции задачи: request_id=%s method=%s path=%s error=%v", c.GetString(requestIDKey), c.Request.Method, redactSensitivePath(c.Request.URL.Path), err)
		c.JSON(http.StatusInternalServerError, gin.H{"error":"task operation failed"})
	}
}

func (h *TaskHandler) HistoryReport(c *gin.Context) {
 limit:=queryLimit(c,50)
 from,err:=taskapp.ParseDate(c.Query("from"))
 if err!=nil{taskError(c,err);return}
 to,err:=taskapp.ParseDate(c.Query("to"))
 if err!=nil{taskError(c,err);return}
 result,err:=h.service.HistoryReport(c.Request.Context(),c.GetString("user_id"),c.GetString("user_role"),taskapp.HistoryReportFilter{
  From:from,To:to,ActorID:c.Query("actor_id"),TaskID:c.Query("task_id"),EventType:c.Query("event_type"),Limit:limit,Cursor:c.Query("cursor"),
 })
 if err!=nil{taskError(c,err);return}
 c.JSON(http.StatusOK,result)
}
