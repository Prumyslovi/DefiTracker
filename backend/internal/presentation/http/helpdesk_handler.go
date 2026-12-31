package http

import(
 "crypto/rand"
 "crypto/aes"
 "crypto/cipher"

 "log"

 "crypto/sha256"
 "encoding/hex"
 "encoding/base64"
 "errors"
 "net/http"

 hd "defitracker/internal/application/helpdesk"
 attachmentsapp "defitracker/internal/application/attachments"
 "github.com/gin-gonic/gin"
 "github.com/jackc/pgx/v5/pgxpool"
)
type HelpdeskHandler struct{service *hd.Service;pool *pgxpool.Pool;tokenEncryptionKey []byte;attachments *attachmentsapp.Service}
func NewHelpdeskHandler(s *hd.Service,p *pgxpool.Pool,secret []byte)*HelpdeskHandler{return &HelpdeskHandler{service:s,pool:p,tokenEncryptionKey:append([]byte(nil),secret...)}}

// Ключ шифрования выводится из JWT-секрета, который уже хранится в защищённой конфигурации сервера.
func formTokenAEAD(secret []byte)(cipher.AEAD,error){key:=sha256.Sum256(append([]byte("defitracker-helpdesk-form-token:"),secret...));block,err:=aes.NewCipher(key[:]);if err!=nil{return nil,err};return cipher.NewGCM(block)}
func encryptFormToken(secret []byte,token string)([]byte,error){aead,err:=formTokenAEAD(secret);if err!=nil{return nil,err};nonce:=make([]byte,aead.NonceSize());if _,err:=rand.Read(nonce);err!=nil{return nil,err};sealed:=aead.Seal(nil,nonce,[]byte(token),[]byte("helpdesk-form-token"));return append(nonce,sealed...),nil}
func decryptFormToken(secret,ciphertext []byte)(string,error){aead,err:=formTokenAEAD(secret);if err!=nil{return "",err};if len(ciphertext)<aead.NonceSize(){return "",errors.New("invalid encrypted form token")};nonce:=ciphertext[:aead.NonceSize()];plain,err:=aead.Open(nil,nonce,ciphertext[aead.NonceSize():],[]byte("helpdesk-form-token"));if err!=nil{return "",err};return string(plain),nil}
func(h *HelpdeskHandler)Get(c *gin.Context){q,err:=h.service.Get(c.Request.Context(),c.Param("id"));if err!=nil{if errors.Is(err,hd.ErrNotFound){c.JSON(404,gin.H{"error":"helpdesk item not found"})}else if errors.Is(err,hd.ErrInvalidInput){c.JSON(400,gin.H{"error":"invalid helpdesk request id"})}else{c.JSON(500,gin.H{"error":"helpdesk operation failed"})};return};c.JSON(200,q)}
type adminCreateRequest struct{SubmitterID string `json:"submitter_id" binding:"required"`;Title string `json:"title" binding:"required"`;Description string `json:"description" binding:"required"`;Impact string `json:"impact" binding:"required"`}
func(h *HelpdeskHandler)CreateOnBehalf(c *gin.Context){var in adminCreateRequest;if err:=c.ShouldBindJSON(&in);err!=nil{c.JSON(400,gin.H{"error":"invalid request"});return};q,err:=h.service.CreateOnBehalf(c.Request.Context(),in.SubmitterID,c.GetString("user_id"),hd.SubmitInput{Title:in.Title,Description:in.Description,Impact:in.Impact});if err!=nil{helpdeskError(c,err);return};c.JSON(201,q)}
func(h *HelpdeskHandler)List(c *gin.Context){items,err:=h.service.List(c.Request.Context());if err!=nil{c.JSON(500,gin.H{"error":"helpdesk operation failed"});return};unclarified:=0;deferred:=0;for _,q:=range items{if q.Status=="new"{unclarified++};if q.Status=="deferred"{deferred++}};c.JSON(200,gin.H{"items":items,"new_count":unclarified,"deferred_count":deferred})}
func(h *HelpdeskHandler)Submitters(c *gin.Context){items,err:=h.service.ListSubmitters(c.Request.Context());if err!=nil{c.JSON(500,gin.H{"error":"helpdesk operation failed"});return};for i:=range items{if len(items[i].AccessTokenCiphertext)==0{continue};token,err:=decryptFormToken(h.tokenEncryptionKey,items[i].AccessTokenCiphertext);if err!=nil{c.JSON(500,gin.H{"error":"helpdesk link decryption failed"});return};items[i].FormToken=token;items[i].AccessTokenCiphertext=nil};c.JSON(200,gin.H{"items":items})}
type createSubmitterRequest struct{FirstName string `json:"first_name" binding:"required"`;LastName string `json:"last_name" binding:"required"`;Department string `json:"department" binding:"required"`}
func(h *HelpdeskHandler)RotateSubmitterLink(c *gin.Context){
 var raw [32]byte
 if _,err:=rand.Read(raw[:]);err!=nil{c.JSON(500,gin.H{"error":"token generation failed"});return}
 token:=base64.RawURLEncoding.EncodeToString(raw[:]);sum:=sha256.Sum256([]byte(token));hash:=hex.EncodeToString(sum[:]);encrypted,err:=encryptFormToken(h.tokenEncryptionKey,token);if err!=nil{c.JSON(500,gin.H{"error":"token encryption failed"});return}
 if err:=h.service.RotateSubmitterToken(c.Request.Context(),c.Param("id"),hash,encrypted);err!=nil{helpdeskError(c,err);return}
 c.JSON(200,gin.H{"form_token":token})
}
func(h *HelpdeskHandler)CreateSubmitter(c *gin.Context){var in createSubmitterRequest;if err:=c.ShouldBindJSON(&in);err!=nil{c.JSON(400,gin.H{"error":"invalid request"});return};var raw [32]byte;if _,err:=rand.Read(raw[:]);err!=nil{c.JSON(500,gin.H{"error":"token generation failed"});return};token:=base64.RawURLEncoding.EncodeToString(raw[:]);sum:=sha256.Sum256([]byte(token));hash:=hex.EncodeToString(sum[:]);encrypted,err:=encryptFormToken(h.tokenEncryptionKey,token);if err!=nil{c.JSON(500,gin.H{"error":"token encryption failed"});return};s,err:=h.service.CreateSubmitter(c.Request.Context(),in.FirstName,in.LastName,in.Department,hash,encrypted,c.GetString("user_id"));if err!=nil{helpdeskError(c,err);return};c.JSON(201,gin.H{"submitter":s,"form_token":token})}
func tokenHash(token string)string{sum:=sha256.Sum256([]byte(token));return hex.EncodeToString(sum[:])}
func(h *HelpdeskHandler)PublicForm(c *gin.Context){s,err:=h.service.PublicSubmitter(c.Request.Context(),tokenHash(c.Param("token")));if err!=nil{helpdeskError(c,err);return};c.JSON(200,gin.H{"submitter":s})}
func(h *HelpdeskHandler)PublicRequests(c *gin.Context){items,err:=h.service.PublicRequests(c.Request.Context(),tokenHash(c.Param("token")));if err!=nil{helpdeskError(c,err);return};c.JSON(200,gin.H{"items":items})}
func(h *HelpdeskHandler)PublicSubmit(c *gin.Context){var in hd.SubmitInput;if err:=c.ShouldBindJSON(&in);err!=nil{c.JSON(400,gin.H{"error":"invalid request"});return};q,err:=h.service.Submit(c.Request.Context(),tokenHash(c.Param("token")),in);if err!=nil{helpdeskError(c,err);return};c.JSON(201,q)}
func(h *HelpdeskHandler)PublicNotifications(c *gin.Context){hash:=tokenHash(c.Param("token"))
 c.Request.Body=http.MaxBytesReader(c.Writer,c.Request.Body,52<<20);items,err:=h.service.PublicNotifications(c.Request.Context(),hash);if err!=nil{helpdeskError(c,err);return};if err=h.service.MarkPublicNotificationsRead(c.Request.Context(),hash);err!=nil{c.JSON(500,gin.H{"error":"helpdesk operation failed"});return};c.JSON(200,gin.H{"items":items})}
type updateDetailsRequest struct{Title string `json:"title" binding:"required"`;Description string `json:"description" binding:"required"`;Impact string `json:"impact" binding:"required"`}
func(h *HelpdeskHandler)UpdateDetails(c *gin.Context){var in hd.DetailsInput;if err:=c.ShouldBindJSON(&in);err!=nil{c.JSON(400,gin.H{"error":"invalid request"});return};q,err:=h.service.UpdateDetails(c.Request.Context(),c.Param("id"),c.GetString("user_id"),in);if err!=nil{helpdeskError(c,err);return};c.JSON(200,q)}
func(h *HelpdeskHandler)UpdateStatus(c *gin.Context){var in hd.StatusInput;if err:=c.ShouldBindJSON(&in);err!=nil{c.JSON(400,gin.H{"error":"invalid request"});return};q,err:=h.service.UpdateStatus(c.Request.Context(),c.Param("id"),c.GetString("user_id"),in);if err!=nil{log.Printf("Ошибка изменения статуса заявки: request_id=%s actor_id=%s status=%s error=%+v",c.Param("id"),c.GetString("user_id"),in.Status,err);helpdeskError(c,err);return};c.JSON(200,q)}
type linkTaskRequest struct{TaskID string `json:"task_id" binding:"required"`}
func(h *HelpdeskHandler)LinkTask(c *gin.Context){var in linkTaskRequest;if err:=c.ShouldBindJSON(&in);err!=nil{c.JSON(400,gin.H{"error":"invalid request"});return};q,err:=h.service.LinkTask(c.Request.Context(),c.Param("id"),in.TaskID,c.GetString("user_id"));if err!=nil{helpdeskError(c,err);return};c.JSON(200,q)}
func(h *HelpdeskHandler)UnlinkTask(c *gin.Context){if err:=h.service.UnlinkTask(c.Request.Context(),c.Param("id"),c.Param("task_id"),c.GetString("user_id"));err!=nil{helpdeskError(c,err);return};c.Status(http.StatusNoContent)}
func(h *HelpdeskHandler)Events(c *gin.Context){items,err:=h.service.Events(c.Request.Context(),c.Param("id"));if err!=nil{helpdeskError(c,err);return};c.JSON(200,gin.H{"items":items})}

func(h *HelpdeskHandler)UploadAttachment(c *gin.Context) {
	submitter, err := h.service.PublicSubmitter(c.Request.Context(), tokenHash(c.Param("token")))
	if err != nil {
		helpdeskError(c, err)
		return
	}
	upload, status, message := readAttachmentUpload(c)
	if status != 0 {
		c.JSON(status, gin.H{"error": message})
		return
	}
	result, err := h.attachments.Upload(c.Request.Context(), attachmentsapp.HelpdeskKind, c.Param("id"), "", submitter.ID, *upload)
	if err != nil {
		attachmentError(c, err)
		return
	}
	c.JSON(http.StatusCreated, result)
}

func(h *HelpdeskHandler)DownloadPublicAttachment(c *gin.Context) {
	submitter, err := h.service.PublicSubmitter(c.Request.Context(), tokenHash(c.Param("token")))
	if err != nil {
		helpdeskError(c, err)
		return
	}
	file, err := h.attachments.Get(c.Request.Context(), attachmentsapp.HelpdeskKind, c.Param("id"), c.Param("attachment_id"), "", submitter.ID)
	if err != nil {
		attachmentError(c, err)
		return
	}
	setAttachmentResponseHeaders(c, file.Name, file.MediaType, true)
	c.Data(http.StatusOK, file.MediaType, file.Data)
}

func(h *HelpdeskHandler)DeletePublicAttachment(c *gin.Context) {
	submitter, err := h.service.PublicSubmitter(c.Request.Context(), tokenHash(c.Param("token")))
	if err != nil {
		helpdeskError(c, err)
		return
	}
	if err := h.attachments.Delete(c.Request.Context(), attachmentsapp.HelpdeskKind, c.Param("id"), c.Param("attachment_id"), "", submitter.ID); err != nil {
		attachmentError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func(h *HelpdeskHandler)UploadAdminAttachment(c *gin.Context) {
	upload, status, message := readAttachmentUpload(c)
	if status != 0 {
		c.JSON(status, gin.H{"error": message})
		return
	}
	result, err := h.attachments.Upload(c.Request.Context(), attachmentsapp.HelpdeskKind, c.Param("id"), c.GetString("user_id"), "", *upload)
	if err != nil {
		attachmentError(c, err)
		return
	}
	c.JSON(http.StatusCreated, result)
}

func(h *HelpdeskHandler)DownloadAttachment(c *gin.Context) {
	file, err := h.attachments.Get(c.Request.Context(), attachmentsapp.HelpdeskKind, c.Param("id"), c.Param("attachment_id"), c.GetString("user_id"), "")
	if err != nil {
		attachmentError(c, err)
		return
	}
	setAttachmentResponseHeaders(c, file.Name, file.MediaType, false)
	c.Data(http.StatusOK, file.MediaType, file.Data)
}

func(h *HelpdeskHandler)DeleteAttachment(c *gin.Context) {
	if err := h.attachments.Delete(c.Request.Context(), attachmentsapp.HelpdeskKind, c.Param("id"), c.Param("attachment_id"), c.GetString("user_id"), ""); err != nil {
		attachmentError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func helpdeskError(c *gin.Context,err error){switch{case errors.Is(err,hd.ErrNotFound):c.JSON(404,gin.H{"error":"helpdesk item not found"});case errors.Is(err,hd.ErrInvalidInput):c.JSON(400,gin.H{"error":"invalid helpdesk input"});case errors.Is(err,hd.ErrConflict):c.JSON(409,gin.H{"error":"helpdesk transition conflict"});default:c.JSON(500,gin.H{"error":"helpdesk operation failed"})}}
var _ = http.StatusOK

func(h *HelpdeskHandler)DeactivateSubmitter(c *gin.Context){
 if err:=h.service.DeactivateSubmitter(c.Request.Context(),c.Param("id"),c.GetString("user_id"));err!=nil{helpdeskError(c,err);return}
 c.Status(204)
}
