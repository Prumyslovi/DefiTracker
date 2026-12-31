package http

import (
	"errors"
	"net/http"
	"time"

	meetingapp "defitracker/internal/application/meetings"
	"github.com/gin-gonic/gin"
)

type MeetingHandler struct{ service *meetingapp.Service }

func NewMeetingHandler(service *meetingapp.Service) *MeetingHandler {
	return &MeetingHandler{service: service}
}

func (h *MeetingHandler) List(c *gin.Context) {
	items, err := h.service.List(c.Request.Context(), c.GetString("user_id"))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Не удалось загрузить встречи."})
		return
	}
	c.JSON(http.StatusOK, gin.H{"items": items})
}
func (h *MeetingHandler) ListSubmitters(c *gin.Context) {
	items, err := h.service.ListSubmitters(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Не удалось загрузить список заявителей."})
		return
	}
	c.JSON(http.StatusOK, gin.H{"items": items})
}
func (h *MeetingHandler) Create(c *gin.Context) {
	var input meetingapp.CreateInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Проверьте заполнение встречи."})
		return
	}
	item, err := h.service.Create(c.Request.Context(), c.GetString("user_id"), input)
	if err != nil {
		meetingError(c, err)
		return
	}
	c.JSON(http.StatusCreated, item)
}
func (h *MeetingHandler) RespondInternal(c *gin.Context) {
	var input meetingapp.ResponseInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Проверьте ответ на приглашение."})
		return
	}
	if err := h.service.RespondInternal(c.Request.Context(), c.GetString("user_id"), c.Param("id"), input); err != nil {
		meetingError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}
func (h *MeetingHandler) Reschedule(c *gin.Context) {
	var input struct {
		StartsAt time.Time `json:"starts_at"`
		EndsAt   time.Time `json:"ends_at"`
	}
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Проверьте новое время встречи."})
		return
	}
	if err := h.service.Reschedule(c.Request.Context(), c.GetString("user_id"), c.Param("id"), input.StartsAt, input.EndsAt); err != nil {
		meetingError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}
func (h *MeetingHandler) AcceptProposal(c *gin.Context) {
	if err := h.service.AcceptProposal(c.Request.Context(), c.GetString("user_id"), c.Param("id"), c.Param("participant_type"), c.Param("participant_id")); err != nil {
		meetingError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}
func (h *MeetingHandler) SaveAttendance(c *gin.Context) {
	var input meetingapp.AttendanceInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Проверьте отметку присутствия."})
		return
	}
	if err := h.service.SaveAttendance(c.Request.Context(), c.GetString("user_id"), c.Param("id"), input); err != nil {
		meetingError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}
func (h *MeetingHandler) SaveOutcome(c *gin.Context) {
	var input struct {
		Outcome string `json:"outcome"`
	}
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Проверьте текст итога встречи."})
		return
	}
	if err := h.service.SaveOutcome(c.Request.Context(), c.GetString("user_id"), c.Param("id"), input.Outcome); err != nil {
		meetingError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}
func (h *MeetingHandler) PublicList(c *gin.Context) {
	items, err := h.service.PublicList(c.Request.Context(), tokenHash(c.Param("token")))
	if err != nil {
		meetingError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"items": items})
}
func (h *MeetingHandler) RespondSubmitter(c *gin.Context) {
	var input meetingapp.ResponseInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Проверьте ответ на приглашение."})
		return
	}
	if err := h.service.RespondSubmitter(c.Request.Context(), tokenHash(c.Param("token")), c.Param("id"), input); err != nil {
		meetingError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}
func meetingError(c *gin.Context, err error) {
	var conflict *meetingapp.ScheduleConflict
	if errors.As(err, &conflict) {
		c.JSON(http.StatusConflict, gin.H{"error": "Пересечение встреч", "conflict": conflict})
		return
	}
	switch {
	case errors.Is(err, meetingapp.ErrInvalidInput):
		c.JSON(http.StatusBadRequest, gin.H{"error": "Проверьте данные встречи и время её проведения."})
	case errors.Is(err, meetingapp.ErrForbidden):
		c.JSON(http.StatusForbidden, gin.H{"error": "Недостаточно прав для этого действия."})
	case errors.Is(err, meetingapp.ErrNotFound):
		c.JSON(http.StatusNotFound, gin.H{"error": "Встреча или участник не найдены либо действие уже недоступно."})
	case errors.Is(err, meetingapp.ErrConflict):
		c.JSON(http.StatusConflict, gin.H{"error": "Действие недоступно для текущего состояния встречи."})
	default:
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Не удалось выполнить действие со встречей."})
	}
}

func (h *MeetingHandler) PublicCreate(c *gin.Context) {
	var in meetingapp.CreateInput
	if err := c.ShouldBindJSON(&in); err != nil {
		meetingError(c, meetingapp.ErrInvalidInput)
		return
	}
	// Не передаём несвязанные сведения из справочника в ответ.
	item, err := h.service.CreatePublic(c.Request.Context(), tokenHash(c.Param("token")), in)
	if err != nil {
		meetingError(c, err)
		return
	}
	c.JSON(http.StatusCreated, gin.H{"id": item.ID})
}
func (h *MeetingHandler) PublicDirectory(c *gin.Context) {
	item, err := h.service.PublicDirectory(c.Request.Context(), tokenHash(c.Param("token")))
	if err != nil {
		meetingError(c, err)
		return
	}
	c.JSON(http.StatusOK, item)
}
func (h *MeetingHandler) PublicAttendance(c *gin.Context) {
	var in meetingapp.AttendanceInput
	if err := c.ShouldBindJSON(&in); err != nil {
		meetingError(c, meetingapp.ErrInvalidInput)
		return
	}
	if err := h.service.PublicAttendance(c.Request.Context(), tokenHash(c.Param("token")), c.Param("id"), in); err != nil {
		meetingError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}
func (h *MeetingHandler) PublicOutcome(c *gin.Context) {
	var in struct {
		Outcome string `json:"outcome"`
	}
	if err := c.ShouldBindJSON(&in); err != nil {
		meetingError(c, meetingapp.ErrInvalidInput)
		return
	}
	if err := h.service.PublicOutcome(c.Request.Context(), tokenHash(c.Param("token")), c.Param("id"), in.Outcome); err != nil {
		meetingError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}
func (h *MeetingHandler) PublicReschedule(c *gin.Context) {
	var in struct {
		StartsAt time.Time `json:"starts_at"`
		EndsAt   time.Time `json:"ends_at"`
	}
	if err := c.ShouldBindJSON(&in); err != nil {
		meetingError(c, meetingapp.ErrInvalidInput)
		return
	}
	if err := h.service.PublicReschedule(c.Request.Context(), tokenHash(c.Param("token")), c.Param("id"), in.StartsAt, in.EndsAt); err != nil {
		meetingError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}
func (h *MeetingHandler) PublicAcceptProposal(c *gin.Context) {
	if err := h.service.PublicAcceptProposal(c.Request.Context(), tokenHash(c.Param("token")), c.Param("id"), c.Param("participant_type"), c.Param("participant_id")); err != nil {
		meetingError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (h *MeetingHandler) SaveResult(c *gin.Context) {
	var in meetingapp.MeetingResultInput
	if err := c.ShouldBindJSON(&in); err != nil {
		meetingError(c, meetingapp.ErrInvalidInput)
		return
	}
	if err := h.service.SaveResult(c.Request.Context(), c.GetString("user_id"), c.Param("id"), in); err != nil {
		meetingError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}
func (h *MeetingHandler) PublicResult(c *gin.Context) {
	var in meetingapp.MeetingResultInput
	if err := c.ShouldBindJSON(&in); err != nil {
		meetingError(c, meetingapp.ErrInvalidInput)
		return
	}
	if err := h.service.PublicResult(c.Request.Context(), tokenHash(c.Param("token")), c.Param("id"), in); err != nil {
		meetingError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}
