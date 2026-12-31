package http

import (
	"fmt"
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"

	attachmentsapp "defitracker/internal/application/attachments"
	meetingapp "defitracker/internal/application/meetings"
	reportsapp "defitracker/internal/application/reports"
	"defitracker/internal/infrastructure/postgres"
	"defitracker/internal/infrastructure/security"
)

func NewRouter(pool *pgxpool.Pool, tokenManager *security.TokenManager, authHandler *AuthHandler,
	taskHandler *TaskHandler, userHandler *UserHandler, recurrenceHandler *RecurrenceHandler,
	notificationHandler *NotificationHandler, analyticsHandler *AnalyticsHandler, searchHandler *SearchHandler, notesHandler *NotesHandler, helpdeskHandler *HelpdeskHandler) *gin.Engine {
	router := gin.New()
	meetingHandler := NewMeetingHandler(meetingapp.NewService(postgres.NewMeetingRepository(pool)))
	attachmentService := attachmentsapp.NewService(postgres.NewAttachmentRepository(pool))
	if taskHandler != nil {
		taskHandler.attachments = attachmentService
	}
	if notesHandler != nil {
		notesHandler.attachments = attachmentService
	}
	if helpdeskHandler != nil {
		helpdeskHandler.attachments = attachmentService
	}

	if err := router.SetTrustedProxies(nil); err != nil {
		panic(err)
	}
	router.Use(
		RequestIDMiddleware(),
		SecurityHeadersMiddleware(),
		ErrorLoggingMiddleware(),
		MaxRequestBodySize(52<<20),
		gin.LoggerWithFormatter(func(param gin.LogFormatterParams) string {
			return fmt.Sprintf("Запрос: метод=%s путь=%s статус=%d длительность=%s IP=%s\n", param.Method, redactSensitivePath(param.Path), param.StatusCode, param.Latency, param.ClientIP)
		}),
		gin.CustomRecovery(func(c *gin.Context, recovered any) {
			log.Printf("Необработанная ошибка: id=%s путь=%s причина=%v", c.GetString(requestIDKey), c.Request.URL.Path, recovered)
			c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": "Внутренняя ошибка сервера."})
		}),
	)

	router.GET("/health/live", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "alive"})
	})
	router.GET("/health/ready", func(c *gin.Context) {
		if err := pool.Ping(c.Request.Context()); err != nil {
			c.JSON(http.StatusServiceUnavailable, gin.H{"status": "not ready", "error": "database unavailable"})
			return
		}
		c.JSON(http.StatusOK, gin.H{"status": "ready", "database": "connected"})
	})

	api := router.Group("/api/v1")
	api.GET("/search", AuthMiddleware(tokenManager, pool), searchHandler.Search)

	notes := api.Group("/notes", AuthMiddleware(tokenManager, pool))
	notes.GET("", notesHandler.List)
	notes.GET("/deleted", RequireRoles("admin"), notesHandler.ListDeleted)
	notes.POST("/:id/restore", RequireRoles("admin"), notesHandler.Restore)
	notes.POST("", notesHandler.Save)
	notes.GET("/:id", notesHandler.Get)
	notes.PUT("/:id", notesHandler.Save)
	notes.DELETE("/:id", notesHandler.Delete)
	notes.POST("/:id/attachments", notesHandler.Upload)
	notes.DELETE("/:id/attachments/:attachment_id", notesHandler.DeleteAttachment)
	notes.GET("/:id/attachments/:attachment_id", notesHandler.Download)

	helpdesk := api.Group("/helpdesk")
	helpdesk.GET("/form/:token", helpdeskHandler.PublicForm)
	helpdesk.GET("/form/:token/requests", helpdeskHandler.PublicRequests)
	helpdesk.POST("/form/:token/requests", helpdeskHandler.PublicSubmit)
	helpdesk.POST("/form/:token/requests/:id/attachments", helpdeskHandler.UploadAttachment)
	helpdesk.GET("/form/:token/requests/:id/attachments/:attachment_id", helpdeskHandler.DownloadPublicAttachment)
	helpdesk.DELETE("/form/:token/requests/:id/attachments/:attachment_id", helpdeskHandler.DeletePublicAttachment)
	helpdesk.GET("/form/:token/notifications", helpdeskHandler.PublicNotifications)
	helpdesk.GET("/form/:token/meetings", meetingHandler.PublicList)
	helpdesk.POST("/form/:token/meetings", meetingHandler.PublicCreate)
	helpdesk.GET("/form/:token/meeting-directory", meetingHandler.PublicDirectory)
	helpdesk.PATCH("/form/:token/meetings/:id/attendance", meetingHandler.PublicAttendance)
	helpdesk.PATCH("/form/:token/meetings/:id/outcome", meetingHandler.PublicOutcome)
	helpdesk.PATCH("/form/:token/meetings/:id/result", meetingHandler.PublicResult)
	helpdesk.PATCH("/form/:token/meetings/:id/reschedule", meetingHandler.PublicReschedule)
	helpdesk.PATCH("/form/:token/meetings/:id/proposals/:participant_type/:participant_id/accept", meetingHandler.PublicAcceptProposal)
	helpdesk.PATCH("/form/:token/meetings/:id/response", meetingHandler.RespondSubmitter)
	adminHelpdesk := helpdesk.Group("", AuthMiddleware(tokenManager, pool), RequireRoles("admin"))
	adminHelpdesk.GET("/requests", helpdeskHandler.List)
	adminHelpdesk.POST("/requests", helpdeskHandler.CreateOnBehalf)
	adminHelpdesk.GET("/requests/:id", helpdeskHandler.Get)
	adminHelpdesk.GET("/submitters", helpdeskHandler.Submitters)
	adminHelpdesk.POST("/submitters", helpdeskHandler.CreateSubmitter)
	adminHelpdesk.POST("/submitters/:id/link", helpdeskHandler.RotateSubmitterLink)
	adminHelpdesk.DELETE("/submitters/:id", helpdeskHandler.DeactivateSubmitter)
	adminHelpdesk.PATCH("/requests/:id/status", helpdeskHandler.UpdateStatus)
	adminHelpdesk.PATCH("/requests/:id/details", helpdeskHandler.UpdateDetails)
	adminHelpdesk.POST("/requests/:id/tasks", helpdeskHandler.LinkTask)
	adminHelpdesk.DELETE("/requests/:id/tasks/:task_id", helpdeskHandler.UnlinkTask)
	adminHelpdesk.GET("/requests/:id/events", helpdeskHandler.Events)
	adminHelpdesk.POST("/requests/:id/attachments", helpdeskHandler.UploadAdminAttachment)
	adminHelpdesk.GET("/requests/:id/attachments/:attachment_id", helpdeskHandler.DownloadAttachment)
	adminHelpdesk.DELETE("/requests/:id/attachments/:attachment_id", helpdeskHandler.DeleteAttachment)
	auth := api.Group("/auth")
	auth.POST("/login/session", authHandler.CreateLoginSession)
	auth.POST("/login", authHandler.Login)
	auth.POST("/refresh", authHandler.Refresh)
	auth.POST("/logout", authHandler.Logout)
	auth.POST("/logout-all", AuthMiddleware(tokenManager, pool), authHandler.LogoutAll)
	auth.GET("/me", AuthMiddleware(tokenManager, pool), authHandler.CurrentUser)

	meetings := api.Group("/meetings", AuthMiddleware(tokenManager, pool))
	meetings.GET("", meetingHandler.List)
	meetings.GET("/submitters", meetingHandler.ListSubmitters)
	meetings.POST("", meetingHandler.Create)
	meetings.PATCH("/:id/response", meetingHandler.RespondInternal)
	meetings.PATCH("/:id/reschedule", meetingHandler.Reschedule)
	meetings.PATCH("/:id/outcome", meetingHandler.SaveOutcome)
	meetings.PATCH("/:id/result", meetingHandler.SaveResult)
	meetings.PATCH("/:id/attendance", meetingHandler.SaveAttendance)
	meetings.PATCH("/:id/proposals/:participant_type/:participant_id/accept", meetingHandler.AcceptProposal)

	tasks := api.Group("/tasks", AuthMiddleware(tokenManager, pool))
	tasks.GET("", taskHandler.List)
	tasks.GET("/:id/attachments", taskHandler.ListAttachments)
	tasks.POST("/:id/attachments", taskHandler.UploadAttachment)
	tasks.GET("/:id/attachments/:attachment_id", taskHandler.DownloadAttachment)
	tasks.DELETE("/:id/attachments/:attachment_id", taskHandler.DeleteAttachment)
	tasks.POST("", taskHandler.Create)
	tasks.PATCH("/comments/:comment_id", taskHandler.EditComment)
	tasks.GET("/:id/helpdesk-requests", taskHandler.HelpdeskRequests)
	tasks.GET("/:id", taskHandler.Get)
	tasks.PATCH("/:id", taskHandler.Update)
	tasks.POST("/:id/status", taskHandler.Transition)
	tasks.POST("/:id/archive", taskHandler.Archive)
	tasks.POST("/:id/unarchive", taskHandler.Unarchive)
	tasks.GET("/:id/history", taskHandler.History)
	tasks.GET("/:id/comments", taskHandler.Comments)
	tasks.POST("/:id/comments", taskHandler.AddComment)
	reports := api.Group("/reports", AuthMiddleware(tokenManager, pool))
	reports.GET("/history", taskHandler.HistoryReport)
	directorReports := reports.Group("", RequireRoles("admin"))
	directorReportHandler := NewDirectorReportHandler(reportsapp.NewService(postgres.NewDirectorReportRepository(pool)))
	directorReports.GET("/director/:month", directorReportHandler.Get)
	directorReports.GET("/director/:month/tasks", directorReportHandler.Tasks)
	directorReports.PUT("/director/:month", directorReportHandler.Save)

	users := api.Group("/users", AuthMiddleware(tokenManager, pool))
	users.GET("/me", userHandler.Get)
	users.PATCH("/me/profile", userHandler.UpdateProfile)
	users.PATCH("/me/password", userHandler.ChangeOwnPassword)
	users.GET("/directory", userHandler.Directory)
	users.GET("", RequireRoles("admin"), userHandler.List)
	users.POST("", RequireRoles("admin"), userHandler.Create)
	users.GET("/:id", userHandler.Get)
	users.PATCH("/:id/profile", userHandler.UpdateProfile)
	users.PATCH("/:id/access", RequireRoles("admin"), userHandler.UpdateAccess)
	users.PATCH("/:id/password", RequireRoles("admin"), userHandler.ResetPassword)

	recurring := api.Group("/recurring", AuthMiddleware(tokenManager, pool))
	recurring.GET("", recurrenceHandler.List)
	recurring.POST("", recurrenceHandler.Create)
	recurring.PATCH("/:id", recurrenceHandler.Update)
	recurring.GET("/:id/comments", recurrenceHandler.Comments)
	recurring.POST("/:id/comments", recurrenceHandler.AddComment)
	recurring.PATCH("/:id/status", recurrenceHandler.UpdateStatus)
	recurring.GET("/:id/occurrences", recurrenceHandler.Occurrences)
	recurring.PATCH("/occurrences/:occurrence_id/continuation", recurrenceHandler.DecideContinuation)

	notifications := api.Group("/notifications", AuthMiddleware(tokenManager, pool))
	notifications.GET("", notificationHandler.List)
	notifications.PATCH("/:id/read", notificationHandler.MarkRead)
	notifications.PATCH("/read-all", notificationHandler.MarkAllRead)

	analytics := api.Group("/analytics", AuthMiddleware(tokenManager, pool))
	analytics.GET("/dashboard", analyticsHandler.Dashboard)
	return router
}
