package http

import (
	"errors"
	"net/http"
	"strconv"
	"time"

	recapp "defitracker/internal/application/recurrence"

	"github.com/gin-gonic/gin"
)

type RecurrenceHandler struct{ service *recapp.Service }

func NewRecurrenceHandler(service *recapp.Service) *RecurrenceHandler {
	return &RecurrenceHandler{service: service}
}

type createSeriesRequest struct {
	Title string `json:"title" binding:"required"`
	Description string `json:"description"`
	ResponsibleID string `json:"responsible_id"`
	IntervalValue int `json:"interval_value" binding:"required,min=1,max=365"`
	IntervalUnit string `json:"interval_unit" binding:"required"`
	NextDueDate string `json:"next_due_date" binding:"required"`
	AssigneeIDs []string `json:"assignee_ids"`
	ReminderDaysBefore *int `json:"reminder_days_before"`
}

type seriesCommentRequest struct { Content string `json:"content" binding:"required"` }

type seriesStatusRequest struct {
	Status string `json:"status" binding:"required"`
}

type continuationRequest struct {
	Decision string `json:"decision" binding:"required"`
}

func (h *RecurrenceHandler) Create(c *gin.Context) {
	var req createSeriesRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request"})
		return
	}
	due, err := time.Parse("2006-01-02", req.NextDueDate)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "next_due_date must use YYYY-MM-DD"})
		return
	}
	leadDays:=1;if req.ReminderDaysBefore!=nil{leadDays=*req.ReminderDaysBefore}
	series, err := h.service.Create(c.Request.Context(), c.GetString("user_id"), c.GetString("user_role"), recapp.CreateInput{
		Title: req.Title, Description: req.Description,
		ResponsibleID: req.ResponsibleID, IntervalValue: req.IntervalValue,
		IntervalUnit: req.IntervalUnit, NextDueDate: due, AssigneeIDs: req.AssigneeIDs, ReminderDaysBefore: leadDays,
	})
	if err != nil { recurrenceError(c, err); return }
	c.JSON(http.StatusCreated, series)
}

func (h *RecurrenceHandler) Update(c *gin.Context) {
 var req createSeriesRequest
 if err:=c.ShouldBindJSON(&req);err!=nil{c.JSON(http.StatusBadRequest,gin.H{"error":"invalid request"});return}
 due,err:=time.Parse("2006-01-02",req.NextDueDate);if err!=nil{c.JSON(http.StatusBadRequest,gin.H{"error":"next_due_date must use YYYY-MM-DD"});return}
 leadDays:=1;if req.ReminderDaysBefore!=nil{leadDays=*req.ReminderDaysBefore}
 item,err:=h.service.Update(c.Request.Context(),c.GetString("user_id"),c.GetString("user_role"),c.Param("id"),recapp.CreateInput{
  Title:req.Title,Description:req.Description,ResponsibleID:req.ResponsibleID,IntervalValue:req.IntervalValue,
  IntervalUnit:req.IntervalUnit,NextDueDate:due,AssigneeIDs:req.AssigneeIDs,ReminderDaysBefore:leadDays,
 })
 if err!=nil{recurrenceError(c,err);return};c.JSON(http.StatusOK,item)
}
func (h *RecurrenceHandler) Comments(c *gin.Context) {
 limit,err:=strconv.Atoi(c.DefaultQuery("limit","50"));if err!=nil{c.JSON(http.StatusBadRequest,gin.H{"error":"invalid limit"});return}
 items,err:=h.service.ListComments(c.Request.Context(),c.GetString("user_id"),c.GetString("user_role"),c.Param("id"),limit)
 if err!=nil{recurrenceError(c,err);return};c.JSON(http.StatusOK,gin.H{"items":items})
}
func (h *RecurrenceHandler) AddComment(c *gin.Context) {
 var req seriesCommentRequest;if err:=c.ShouldBindJSON(&req);err!=nil{c.JSON(http.StatusBadRequest,gin.H{"error":"invalid request"});return}
 item,err:=h.service.AddComment(c.Request.Context(),c.GetString("user_id"),c.GetString("user_role"),c.Param("id"),req.Content)
 if err!=nil{recurrenceError(c,err);return};c.JSON(http.StatusCreated,item)
}

func (h *RecurrenceHandler) List(c *gin.Context) {
	limit, err := strconv.Atoi(c.DefaultQuery("limit", "50"))
	if err != nil { c.JSON(http.StatusBadRequest, gin.H{"error":"invalid limit"}); return }
	series, err := h.service.List(c.Request.Context(), c.GetString("user_id"), c.GetString("user_role"), limit)
	if err != nil { recurrenceError(c, err); return }
	c.JSON(http.StatusOK, gin.H{"items": series})
}

func (h *RecurrenceHandler) UpdateStatus(c *gin.Context) {
	var req seriesStatusRequest
	if err := c.ShouldBindJSON(&req); err != nil { c.JSON(http.StatusBadRequest, gin.H{"error":"invalid request"}); return }
	series, err := h.service.UpdateStatus(c.Request.Context(), c.GetString("user_id"), c.GetString("user_role"), c.Param("id"), req.Status)
	if err != nil { recurrenceError(c, err); return }
	c.JSON(http.StatusOK, series)
}

func (h *RecurrenceHandler) Occurrences(c *gin.Context) {
	limit, err := strconv.Atoi(c.DefaultQuery("limit", "50"))
	if err != nil { c.JSON(http.StatusBadRequest, gin.H{"error":"invalid limit"}); return }
	items, err := h.service.ListOccurrences(c.Request.Context(), c.GetString("user_id"), c.GetString("user_role"), c.Param("id"), limit)
	if err != nil { recurrenceError(c, err); return }
	c.JSON(http.StatusOK, gin.H{"items": items})
}

func (h *RecurrenceHandler) DecideContinuation(c *gin.Context) {
	var req continuationRequest
	if err := c.ShouldBindJSON(&req); err != nil { c.JSON(http.StatusBadRequest, gin.H{"error":"invalid request"}); return }
	if err := h.service.DecideContinuation(c.Request.Context(), c.GetString("user_id"), c.GetString("user_role"), c.Param("occurrence_id"), req.Decision); err != nil {
		recurrenceError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func recurrenceError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, recapp.ErrNotFound):
		c.JSON(http.StatusNotFound, gin.H{"error":"recurring item not found"})
	case errors.Is(err, recapp.ErrForbidden):
		c.JSON(http.StatusForbidden, gin.H{"error":"forbidden"})
	case errors.Is(err, recapp.ErrInvalidInput):
		c.JSON(http.StatusBadRequest, gin.H{"error":"invalid recurring task input"})
	case errors.Is(err, recapp.ErrOccurrenceNotReady):
		c.JSON(http.StatusConflict, gin.H{"error":"task must be completed before deciding continuation"})
	default:
		c.JSON(http.StatusInternalServerError, gin.H{"error":"recurring task operation failed"})
	}
}
