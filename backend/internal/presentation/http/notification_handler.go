package http

import (
	"errors"
	"net/http"
	"strconv"

	notifyapp "defitracker/internal/application/notifications"

	"github.com/gin-gonic/gin"
)

type NotificationHandler struct{service *notifyapp.Service}
func NewNotificationHandler(service *notifyapp.Service)*NotificationHandler{return &NotificationHandler{service:service}}

func(h *NotificationHandler)List(c *gin.Context){
	limit,err:=strconv.Atoi(c.DefaultQuery("limit","50"))
	if err!=nil{c.JSON(http.StatusBadRequest,gin.H{"error":"invalid limit"});return}
	page,err:=h.service.List(c.Request.Context(),c.GetString("user_id"),notifyapp.Filter{
		Limit:limit,Cursor:c.Query("cursor"),UnreadOnly:c.Query("unread_only")=="true",
	})
	if err!=nil{notificationError(c,err);return}
	c.JSON(http.StatusOK,page)
}
func(h *NotificationHandler)MarkRead(c *gin.Context){
	if err:=h.service.MarkRead(c.Request.Context(),c.GetString("user_id"),c.Param("id"));err!=nil{
		notificationError(c,err);return
	}
	c.Status(http.StatusNoContent)
}
func(h *NotificationHandler)MarkAllRead(c *gin.Context){
	count,err:=h.service.MarkAllRead(c.Request.Context(),c.GetString("user_id"))
	if err!=nil{notificationError(c,err);return}
	c.JSON(http.StatusOK,gin.H{"updated":count})
}
func notificationError(c *gin.Context,err error){
	switch{
	case errors.Is(err,notifyapp.ErrNotFound):c.JSON(http.StatusNotFound,gin.H{"error":"notification not found"})
	case errors.Is(err,notifyapp.ErrInvalidInput):c.JSON(http.StatusBadRequest,gin.H{"error":"invalid notification query"})
	default:c.JSON(http.StatusInternalServerError,gin.H{"error":"notification operation failed"})
	}
}
