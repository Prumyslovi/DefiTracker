package http

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type DirectorReportHandler struct { pool *pgxpool.Pool }

func NewDirectorReportHandler(pool *pgxpool.Pool) *DirectorReportHandler {
	return &DirectorReportHandler{pool:pool}
}

type directorReportResponse struct {
	Month string `json:"month"`
	Content string `json:"content"`
	UpdatedAt *time.Time `json:"updated_at,omitempty"`
}

func (h *DirectorReportHandler) Get(c *gin.Context) {
	month := c.Param("month")
	parsed,err := time.Parse("2006-01",month)
	if err != nil { c.JSON(http.StatusBadRequest,gin.H{"error":"month must use YYYY-MM"}); return }
	var result directorReportResponse
	result.Month=month
	err=h.pool.QueryRow(c.Request.Context(),`SELECT content,updated_at FROM director_reports WHERE report_month=$1`,parsed.Format("2006-01-02")).Scan(&result.Content,&result.UpdatedAt)
	if err==pgx.ErrNoRows { c.JSON(http.StatusOK,result); return }
	if err!=nil { c.JSON(http.StatusInternalServerError,gin.H{"error":"director report unavailable"}); return }
	c.JSON(http.StatusOK,result)
}

func (h *DirectorReportHandler) Save(c *gin.Context) {
	month:=c.Param("month")
	parsed,err:=time.Parse("2006-01",month)
	if err!=nil { c.JSON(http.StatusBadRequest,gin.H{"error":"month must use YYYY-MM"}); return }
	var input struct { Content string `json:"content"` }
	if err:=c.ShouldBindJSON(&input);err!=nil { c.JSON(http.StatusBadRequest,gin.H{"error":"invalid report content"}); return }
	if len(input.Content)>100000 { c.JSON(http.StatusRequestEntityTooLarge,gin.H{"error":"report content must not exceed 100000 characters"}); return }
	var result directorReportResponse
	result.Month=month
	err=h.pool.QueryRow(c.Request.Context(),`
		INSERT INTO director_reports(report_month,content,created_by,updated_by)
		VALUES($1,$2,$3,$3)
		ON CONFLICT(report_month) DO UPDATE SET content=EXCLUDED.content,updated_by=EXCLUDED.updated_by,updated_at=NOW()
		RETURNING content,updated_at
	`,parsed.Format("2006-01-02"),input.Content,c.GetString("user_id")).Scan(&result.Content,&result.UpdatedAt)
	if err!=nil { c.JSON(http.StatusInternalServerError,gin.H{"error":"director report could not be saved"}); return }
	c.JSON(http.StatusOK,result)
}
