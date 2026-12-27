package http
import("errors";"net/http";"time";notesapp "defitracker/internal/application/notes";attachmentsapp "defitracker/internal/application/attachments";"defitracker/internal/domain";"github.com/gin-gonic/gin";"github.com/jackc/pgx/v5/pgxpool")
type NotesHandler struct{service *notesapp.Service;pool *pgxpool.Pool;attachments *attachmentsapp.Service}
func NewNotesHandler(s *notesapp.Service,p *pgxpool.Pool)*NotesHandler{return &NotesHandler{service:s,pool:p}}
func(h *NotesHandler)List(c *gin.Context){items,err:=h.service.List(c.Request.Context(),c.GetString("user_id"));if err!=nil{c.JSON(500,gin.H{"error":"notes operation failed"});return};c.JSON(200,gin.H{"items":items})}
func(h *NotesHandler)Get(c *gin.Context){n,err:=h.service.Get(c.Request.Context(),c.GetString("user_id"),c.Param("id"));if err!=nil{notesError(c,err);return};c.JSON(200,n)}
func(h *NotesHandler)Save(c *gin.Context){var in notesapp.Input;if err:=c.ShouldBindJSON(&in);err!=nil{c.JSON(400,gin.H{"error":"invalid request"});return};n,err:=h.service.Save(c.Request.Context(),c.GetString("user_id"),c.Param("id"),in);if err!=nil{notesError(c,err);return};c.JSON(200,n)}
func(h *NotesHandler)Delete(c *gin.Context){if err:=h.service.Delete(c.Request.Context(),c.GetString("user_id"),c.Param("id"));err!=nil{notesError(c,err);return};c.Status(204)}
type deletedNoteItem struct {
 ID string `json:"id"`
 Title string `json:"title"`
 OwnerFirstName string `json:"owner_first_name"`
 OwnerLastName string `json:"owner_last_name"`
 DeletedAt time.Time `json:"deleted_at"`
 AttachmentsCount int `json:"attachments_count"`
}
func(h *NotesHandler)ListDeleted(c *gin.Context){
 rows,err:=h.pool.Query(c.Request.Context(),`SELECT n.id::text,n.title,u.first_name,u.last_name,n.deleted_at,COUNT(a.id)::int
 FROM notes n JOIN users u ON u.id=n.owner_id LEFT JOIN note_attachments a ON a.note_id=n.id
 WHERE n.deleted_at IS NOT NULL GROUP BY n.id,u.id ORDER BY n.deleted_at DESC,n.id DESC`)
 if err!=nil{c.JSON(500,gin.H{"error":"Не удалось загрузить удалённые заметки."});return}
 defer rows.Close()
 items:=make([]deletedNoteItem,0)
 for rows.Next(){var item deletedNoteItem;if err:=rows.Scan(&item.ID,&item.Title,&item.OwnerFirstName,&item.OwnerLastName,&item.DeletedAt,&item.AttachmentsCount);err!=nil{c.JSON(500,gin.H{"error":"Не удалось прочитать удалённые заметки."});return};items=append(items,item)}
 if err:=rows.Err();err!=nil{c.JSON(500,gin.H{"error":"Не удалось прочитать удалённые заметки."});return}
 c.JSON(200,gin.H{"items":items})
}
func(h *NotesHandler)Restore(c *gin.Context){
 id:=c.Param("id")
 if !domain.ValidUUID(id){c.JSON(400,gin.H{"error":"Некорректный идентификатор заметки."});return}
 tag,err:=h.pool.Exec(c.Request.Context(),`UPDATE notes SET deleted_at=NULL,deleted_by=NULL,updated_at=NOW() WHERE id=$1 AND deleted_at IS NOT NULL`,id)
 if err!=nil{c.JSON(500,gin.H{"error":"Не удалось восстановить заметку."});return}
 if tag.RowsAffected()==0{c.JSON(404,gin.H{"error":"Удалённая заметка не найдена."});return}
 c.Status(204)
}
func(h *NotesHandler)Upload(c *gin.Context) {
	id := c.Param("id")
	if _, err := h.service.Get(c.Request.Context(), c.GetString("user_id"), id); err != nil {
		notesError(c, err)
		return
	}
	upload, status, message := readAttachmentUpload(c)
	if status != 0 {
		c.JSON(status, gin.H{"error": message})
		return
	}
	result, err := h.attachments.Upload(c.Request.Context(), attachmentsapp.NoteKind, id, c.GetString("user_id"), "", *upload)
	if err != nil {
		attachmentError(c, err)
		return
	}
	c.JSON(http.StatusCreated, result)
}

func(h *NotesHandler)DeleteAttachment(c *gin.Context) {
	if err := h.attachments.Delete(c.Request.Context(), attachmentsapp.NoteKind, c.Param("id"), c.Param("attachment_id"), c.GetString("user_id"), ""); err != nil {
		attachmentError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func(h *NotesHandler)Download(c *gin.Context) {
	file, err := h.attachments.Get(c.Request.Context(), attachmentsapp.NoteKind, c.Param("id"), c.Param("attachment_id"), c.GetString("user_id"), "")
	if err != nil {
		attachmentError(c, err)
		return
	}
	setAttachmentResponseHeaders(c, file.Name, file.MediaType, true)
	c.Data(http.StatusOK, file.MediaType, file.Data)
}

func notesError(c *gin.Context,err error){switch{case errors.Is(err,notesapp.ErrNotFound):c.JSON(404,gin.H{"error":"note not found"});case errors.Is(err,notesapp.ErrInvalidInput):c.JSON(400,gin.H{"error":"invalid note input"});default:c.JSON(500,gin.H{"error":"notes operation failed"})}}
