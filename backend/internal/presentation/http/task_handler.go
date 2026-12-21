package http

import (
	"errors"
	"time"
	"net/http"
	"strconv"

	taskapp "defitracker/internal/application/tasks"

	"github.com/gin-gonic/gin"
)

type TaskHandler struct{ service *taskapp.Service }

func NewTaskHandler(service *taskapp.Service) *TaskHandler {
	return &TaskHandler{service: service}
}

type createTaskRequest struct {
	Title string `json:"title"`
	Description string `json:"description"`
	Priority string `json:"priority"`
	PlannedStartDate string `json:"planned_start_date"`
	PlannedDueDate string `json:"planned_due_date"`
	AssigneeIDs []string `json:"assignee_ids"`
}

type updateTaskRequest struct {
	Title *string `json:"title"`
	Description *string `json:"description"`
	Priority *string `json:"priority"`
	PlannedStartDate *string `json:"planned_start_date"`
	PlannedDueDate *string `json:"planned_due_date"`
	AddAssigneeIDs []string `json:"add_assignee_ids"`
	RemoveAssigneeIDs []string `json:"remove_assignee_ids"`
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
	start, err := taskapp.ParseDate(req.PlannedStartDate)
	if err != nil { taskError(c, err); return }
	due, err := taskapp.ParseDate(req.PlannedDueDate)
	if err != nil { taskError(c, err); return }
	result, err := h.service.Create(c.Request.Context(), c.GetString("user_id"), taskapp.CreateInput{
		Title: req.Title, Description: req.Description, Priority: req.Priority,
		PlannedStartDate: start, PlannedDueDate: due, AssigneeIDs: req.AssigneeIDs,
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
		PlannedStartDate:start, PlannedDueDate:due, AddAssigneeIDs:req.AddAssigneeIDs, RemoveAssigneeIDs:req.RemoveAssigneeIDs,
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
