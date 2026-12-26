package http

import (
	"errors"
	"log"
	"net/http"
	"time"

	analyticsapp "defitracker/internal/application/analytics"

	"github.com/gin-gonic/gin"
)

type AnalyticsHandler struct{service *analyticsapp.Service}
func NewAnalyticsHandler(service *analyticsapp.Service)*AnalyticsHandler{return &AnalyticsHandler{service:service}}

func(h *AnalyticsHandler)Dashboard(c *gin.Context){
	from,err:=parseOptionalDate(c.Query("from"))
	if err!=nil{c.JSON(http.StatusBadRequest,gin.H{"error":"from must use YYYY-MM-DD"});return}
	to,err:=parseOptionalDate(c.Query("to"))
	if err!=nil{c.JSON(http.StatusBadRequest,gin.H{"error":"to must use YYYY-MM-DD"});return}
	result,err:=h.service.Dashboard(c.Request.Context(),from,to,c.Query("assigned_to"))
	if err!=nil{
		if errors.Is(err,analyticsapp.ErrInvalidFilter){c.JSON(http.StatusBadRequest,gin.H{"error":"assigned_to must be a valid user ID"});return}
		if errors.Is(err,analyticsapp.ErrInvalidPeriod){c.JSON(http.StatusBadRequest,gin.H{"error":"analytics period must not exceed 100 years"});return}
		requestID := c.GetString(requestIDKey)
		log.Printf("Ошибка аналитики: request_id=%s operation=dashboard from=%s to=%s assigned_to=%q error=%+v",
			requestID, c.Query("from"), c.Query("to"), c.Query("assigned_to"), err)
		c.JSON(http.StatusInternalServerError,gin.H{"error":"analytics unavailable","request_id":requestID})
		return
	}
	c.JSON(http.StatusOK,result)
}

func parseOptionalDate(value string)(time.Time,error){
	if value==""{return time.Time{},nil}
	return time.Parse("2006-01-02",value)
}
