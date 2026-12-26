package http

import(
 "crypto/rand"
 "crypto/aes"
 "crypto/cipher"
 "io"
 "log"
 "path/filepath"
 "crypto/sha256"
 "encoding/hex"
 "encoding/base64"
 "errors"
 "net/http"
 "strings"
 hd "defitracker/internal/application/helpdesk"
 "github.com/gin-gonic/gin"
 "github.com/jackc/pgx/v5/pgxpool"
)
type HelpdeskHandler struct{service *hd.Service;pool *pgxpool.Pool;tokenEncryptionKey []byte}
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

func(h *HelpdeskHandler)UploadAttachment(c *gin.Context){
 c.Request.Body=http.MaxBytesReader(c.Writer,c.Request.Body,52<<20)
 hash:=tokenHash(c.Param("token"))
 var submitterID string
 err:=h.pool.QueryRow(c.Request.Context(),`SELECT id::text FROM helpdesk_submitters s WHERE s.is_active=TRUE AND (s.access_token_hash=$1 OR EXISTS(SELECT 1 FROM helpdesk_submitter_token_history h WHERE h.submitter_id=s.id AND h.token_hash=$1))`,hash).Scan(&submitterID)
 if err!=nil{c.JSON(404,gin.H{"error":"helpdesk item not found"});return}
 file,header,err:=c.Request.FormFile("file");if err!=nil{c.JSON(400,gin.H{"error":"file is required"});return};defer file.Close()
 if header.Size<1||header.Size>50<<20{c.JSON(413,gin.H{"error":"file size must be 1-50 MiB"});return}
 data,err:=io.ReadAll(io.LimitReader(file,(50<<20)+1));if err!=nil||len(data)==0||len(data)>50<<20{c.JSON(400,gin.H{"error":"invalid file"});return}
 media:=http.DetectContentType(data);name:=filepath.Base(strings.ReplaceAll(header.Filename,"\\","/"));if isUnsafeAttachment(name,media){c.JSON(415,gin.H{"error":"unsupported file type"});return}
 if len(name)>255{name=name[:255]};sum:=sha256.Sum256(data);var aid string
 err=h.pool.QueryRow(c.Request.Context(),`INSERT INTO helpdesk_request_attachments(request_id,storage_key,original_name,media_type,size_bytes,sha256,data) SELECT $1,gen_random_uuid()::text,$2,$3,$4,$5,$6 WHERE EXISTS(SELECT 1 FROM helpdesk_requests WHERE id=$1 AND submitter_id=$7) RETURNING id::text` ,c.Param("id"),name,media,int64(len(data)),hex.EncodeToString(sum[:]),data,submitterID).Scan(&aid)
 if err!=nil{c.JSON(404,gin.H{"error":"request not found"});return}
 c.JSON(201,gin.H{"id":aid,"name":name,"media_type":media,"size_bytes":len(data)})
}
func(h *HelpdeskHandler)DownloadPublicAttachment(c *gin.Context){
 hash:=tokenHash(c.Param("token"))
 var name,media string
 var data []byte
 err:=h.pool.QueryRow(c.Request.Context(),`SELECT a.original_name,a.media_type,a.data
 FROM helpdesk_request_attachments a
 JOIN helpdesk_requests q ON q.id=a.request_id
 JOIN helpdesk_submitters s ON s.id=q.submitter_id
 WHERE a.id=$1 AND q.id=$2 AND s.is_active=TRUE
 AND (s.access_token_hash=$3 OR EXISTS(
  SELECT 1 FROM helpdesk_submitter_token_history h
  WHERE h.submitter_id=s.id AND h.token_hash=$3
 ))`,c.Param("attachment_id"),c.Param("id"),hash).Scan(&name,&media,&data)
 if err!=nil{c.Status(http.StatusNotFound);return}
 if media=="image/png"||media=="image/jpeg"||media=="image/gif"||media=="image/webp"||media=="image/bmp"||media=="application/pdf"{
  c.Header("Content-Disposition","inline")
 }else{
  c.Header("Content-Disposition","attachment")
 }
 c.Header("X-Content-Type-Options","nosniff")
 c.Data(http.StatusOK,media,data)
}

func(h *HelpdeskHandler)DeletePublicAttachment(c *gin.Context){
 hash:=tokenHash(c.Param("token"))
 tag,err:=h.pool.Exec(c.Request.Context(),`DELETE FROM helpdesk_request_attachments a
 USING helpdesk_requests q,helpdesk_submitters s
 WHERE a.id=$1 AND a.request_id=$2 AND q.id=a.request_id
 AND s.id=q.submitter_id AND s.is_active=TRUE
 AND (s.access_token_hash=$3 OR EXISTS(
  SELECT 1 FROM helpdesk_submitter_token_history h
  WHERE h.submitter_id=s.id AND h.token_hash=$3
 ))`,c.Param("attachment_id"),c.Param("id"),hash)
 if err!=nil{c.JSON(http.StatusInternalServerError,gin.H{"error":"could not delete attachment"});return}
 if tag.RowsAffected()==0{c.JSON(http.StatusNotFound,gin.H{"error":"attachment not found"});return}
 c.Status(http.StatusNoContent)
}

func(h *HelpdeskHandler)UploadAdminAttachment(c *gin.Context){
 c.Request.Body=http.MaxBytesReader(c.Writer,c.Request.Body,52<<20)
 file,header,err:=c.Request.FormFile("file");if err!=nil{c.JSON(400,gin.H{"error":"file is required"});return};defer file.Close()
 if header.Size<1||header.Size>50<<20{c.JSON(413,gin.H{"error":"file size must be 1-50 MiB"});return}
 data,err:=io.ReadAll(io.LimitReader(file,(50<<20)+1));if err!=nil||len(data)==0||len(data)>50<<20{c.JSON(400,gin.H{"error":"invalid file"});return}
 media:=http.DetectContentType(data);name:=filepath.Base(strings.ReplaceAll(header.Filename,"\\","/"));if isUnsafeAttachment(name,media){c.JSON(415,gin.H{"error":"unsupported file type"});return}
 if len(name)>255{name=name[:255]};sum:=sha256.Sum256(data);var aid string
 err=h.pool.QueryRow(c.Request.Context(),`INSERT INTO helpdesk_request_attachments(request_id,storage_key,original_name,media_type,size_bytes,sha256,data) VALUES($1,gen_random_uuid()::text,$2,$3,$4,$5,$6) RETURNING id::text`,c.Param("id"),name,media,int64(len(data)),hex.EncodeToString(sum[:]),data).Scan(&aid)
 if err!=nil{c.JSON(500,gin.H{"error":"could not store attachment"});return}
 c.JSON(201,gin.H{"id":aid,"name":name,"media_type":media,"size_bytes":len(data)})
}
func(h *HelpdeskHandler)DownloadAttachment(c *gin.Context){
 var name,media string;var data []byte
 err:=h.pool.QueryRow(c.Request.Context(),`SELECT original_name,media_type,data FROM helpdesk_request_attachments WHERE id=$1 AND request_id=$2`,c.Param("attachment_id"),c.Param("id")).Scan(&name,&media,&data)
 if err!=nil{c.Status(404);return};c.Header("Content-Disposition","attachment");c.Data(200,media,data)
}

func(h *HelpdeskHandler)DeleteAttachment(c *gin.Context){
 tag,err:=h.pool.Exec(c.Request.Context(),`DELETE FROM helpdesk_request_attachments WHERE id=$1 AND request_id=$2`,c.Param("attachment_id"),c.Param("id"))
 if err!=nil{c.JSON(http.StatusInternalServerError,gin.H{"error":"could not delete attachment"});return}
 if tag.RowsAffected()==0{c.JSON(http.StatusNotFound,gin.H{"error":"attachment not found"});return}
 c.Status(http.StatusNoContent)
}

func helpdeskError(c *gin.Context,err error){switch{case errors.Is(err,hd.ErrNotFound):c.JSON(404,gin.H{"error":"helpdesk item not found"});case errors.Is(err,hd.ErrInvalidInput):c.JSON(400,gin.H{"error":"invalid helpdesk input"});case errors.Is(err,hd.ErrConflict):c.JSON(409,gin.H{"error":"helpdesk transition conflict"});default:c.JSON(500,gin.H{"error":"helpdesk operation failed"})}}
var _ = strings.TrimSpace
var _ = http.StatusOK
