package http

import (
	"errors"
	"net/http"
	"strconv"
	"time"

	userapp "defitracker/internal/application/users"
	"defitracker/internal/domain"

	"github.com/gin-gonic/gin"
)

type UserHandler struct{ service *userapp.Service }

func NewUserHandler(service *userapp.Service) *UserHandler { return &UserHandler{service: service} }

type createUserRequest struct {
	Email string `json:"email" binding:"required"`
	Password string `json:"password" binding:"required"`
	FirstName string `json:"first_name" binding:"required"`
	LastName string `json:"last_name" binding:"required"`
}
type profileRequest struct {
	Availability *string `json:"availability"`
	Avatar *string `json:"avatar"`
	Email string `json:"email" binding:"required"`
	FirstName string `json:"first_name" binding:"required"`
	LastName string `json:"last_name" binding:"required"`
}
type accessRequest struct {
	Role *string `json:"role"`
	IsActive *bool `json:"is_active"`
}
type passwordRequest struct {
	Password string `json:"password" binding:"required"`
}
type changePasswordRequest struct {
	CurrentPassword string `json:"current_password" binding:"required"`
	NewPassword string `json:"new_password" binding:"required"`
}
type userResponse struct {
	ID string `json:"id"`
	Email string `json:"email"`
	FirstName string `json:"first_name"`
	LastName string `json:"last_name"`
	AvatarPath *string `json:"avatar_path,omitempty"`
	Availability string `json:"availability"`
	Role string `json:"role"`
	IsActive bool `json:"is_active"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func responseUser(u *userapp.User) userResponse {
	return userResponse{u.ID,u.Email,u.FirstName,u.LastName,u.AvatarPath,u.Availability,u.Role,u.IsActive,u.CreatedAt,u.UpdatedAt}
}
func responseDomainUser(u *domain.User) userResponse {
	return userResponse{u.ID,u.Email,u.FirstName,u.LastName,u.AvatarPath,u.Availability,u.Role,u.IsActive,u.CreatedAt,u.UpdatedAt}
}

func (h *UserHandler) List(c *gin.Context) {
	limit,err:=strconv.Atoi(c.DefaultQuery("limit","50"))
	if err!=nil{c.JSON(http.StatusBadRequest,gin.H{"error":"invalid limit"});return}
	page,err:=strconv.Atoi(c.DefaultQuery("page","1"))
	if err!=nil{c.JSON(http.StatusBadRequest,gin.H{"error":"invalid page"});return}
	items,err:=h.service.List(c.Request.Context(),c.Query("search"),limit,page)
	if err!=nil{userError(c,err);return}
	out:=make([]userResponse,0,len(items))
	for i:=range items{out=append(out,responseUser(&items[i]))}
	c.JSON(http.StatusOK,gin.H{"items":out,"page":page,"limit":limit})
}
func (h *UserHandler) Create(c *gin.Context) {
	var req createUserRequest
	if err:=c.ShouldBindJSON(&req);err!=nil{c.JSON(http.StatusBadRequest,gin.H{"error":"invalid request"});return}
	u,err:=h.service.Create(c.Request.Context(),userapp.CreateInput{
		Email:req.Email,Password:req.Password,FirstName:req.FirstName,LastName:req.LastName,
	})
	if err!=nil{userError(c,err);return}
	c.JSON(http.StatusCreated,responseUser(u))
}
func (h *UserHandler) Get(c *gin.Context) {
	id:=c.Param("id")
	if id==""||id=="me"{id=c.GetString("user_id")}
	if id!=c.GetString("user_id")&&c.GetString("user_role")!="admin"{c.JSON(http.StatusForbidden,gin.H{"error":"forbidden"});return}
	u,err:=h.service.Get(c.Request.Context(),id)
	if err!=nil{userError(c,err);return}
	c.JSON(http.StatusOK,responseDomainUser(u))
}
func (h *UserHandler) UpdateProfile(c *gin.Context) {
	id:=c.Param("id")
	if id==""||id=="me"{id=c.GetString("user_id")}
	if id!=c.GetString("user_id")&&c.GetString("user_role")!="admin"{c.JSON(http.StatusForbidden,gin.H{"error":"forbidden"});return}
	var req profileRequest
	if err:=c.ShouldBindJSON(&req);err!=nil{c.JSON(http.StatusBadRequest,gin.H{"error":"invalid request"});return}
	u,err:=h.service.UpdateProfile(c.Request.Context(),id,userapp.ProfileInput{Email:req.Email,FirstName:req.FirstName,LastName:req.LastName,Availability:req.Availability,Avatar:req.Avatar})
	if err!=nil{userError(c,err);return}
	c.JSON(http.StatusOK,responseUser(u))
}
func (h *UserHandler) UpdateAccess(c *gin.Context) {
	var req accessRequest
	if err:=c.ShouldBindJSON(&req);err!=nil{c.JSON(http.StatusBadRequest,gin.H{"error":"invalid request"});return}
	role:=""
	if req.Role!=nil{role=*req.Role}
	u,err:=h.service.UpdateAccess(c.Request.Context(),c.Param("id"),role,req.IsActive)
	if err!=nil{userError(c,err);return}
	c.JSON(http.StatusOK,responseUser(u))
}
func (h *UserHandler) ResetPassword(c *gin.Context) {
	var req passwordRequest
	if err:=c.ShouldBindJSON(&req);err!=nil{c.JSON(http.StatusBadRequest,gin.H{"error":"invalid request"});return}
	if err:=h.service.ResetPassword(c.Request.Context(),c.Param("id"),req.Password);err!=nil{userError(c,err);return}
	c.Status(http.StatusNoContent)
}
func (h *UserHandler) ChangeOwnPassword(c *gin.Context) {
	var req changePasswordRequest
	if err:=c.ShouldBindJSON(&req);err!=nil{c.JSON(http.StatusBadRequest,gin.H{"error":"invalid request"});return}
	if err:=h.service.ChangeOwnPassword(c.Request.Context(),c.GetString("user_id"),req.CurrentPassword,req.NewPassword);err!=nil{userError(c,err);return}
	c.Status(http.StatusNoContent)
}
func userError(c *gin.Context,err error) {
	switch {
	case errors.Is(err,userapp.ErrNotFound): c.JSON(http.StatusNotFound,gin.H{"error":"user not found"})
	case errors.Is(err,userapp.ErrInvalidInput): c.JSON(http.StatusBadRequest,gin.H{"error":"invalid user input"})
	case errors.Is(err,userapp.ErrConflict): c.JSON(http.StatusConflict,gin.H{"error":"email already exists"})
	case errors.Is(err,userapp.ErrLastAdmin): c.JSON(http.StatusConflict,gin.H{"error":"at least one active administrator must remain"})
	case errors.Is(err,userapp.ErrInvalidPassword): c.JSON(http.StatusUnauthorized,gin.H{"error":"current password is incorrect"})
	default: c.JSON(http.StatusInternalServerError,gin.H{"error":"user operation failed"})
	}
}

type directoryUserResponse struct {
	ID string `json:"id"`
	FirstName string `json:"first_name"`
	LastName string `json:"last_name"`
	AvatarPath *string `json:"avatar_path,omitempty"`
	Availability string `json:"availability"`
	Role string `json:"role"`
}

func (h *UserHandler) Directory(c *gin.Context) {
	items, err := h.service.List(c.Request.Context(), c.Query("search"), 100, 1)
	if err != nil { userError(c, err); return }
	result := make([]directoryUserResponse, 0, len(items))
	for _, u := range items {
		if !u.IsActive { continue }
		result = append(result, directoryUserResponse{ID:u.ID,FirstName:u.FirstName,LastName:u.LastName,AvatarPath:u.AvatarPath,Availability:u.Availability,Role:u.Role})
	}
	c.JSON(http.StatusOK, gin.H{"items":result})
}
