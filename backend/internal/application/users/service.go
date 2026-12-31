package users

import (
	"context"
	"errors"
	"net/mail"
	"strings"

	"defitracker/internal/domain"
)

var (
	ErrNotFound = errors.New("user not found")
	ErrInvalidInput = errors.New("invalid user input")
	ErrInvalidPassword = errors.New("invalid current password")
	ErrLastAdmin = errors.New("cannot remove the last active administrator")
	ErrConflict = errors.New("user already exists")
)

type Service struct {
	repo Repository
	hash PasswordHasher
	verify PasswordChecker
}

func NewService(repo Repository, hash PasswordHasher, verify PasswordChecker) *Service {
	return &Service{repo:repo, hash:hash, verify:verify}
}

func (s *Service) List(ctx context.Context, search string, limit, page int) ([]User,error) {
	if limit==0 { limit=50 }
	if page==0 { page=1 }
	if limit<1 || limit>100 || page<1 || page>1000 || len(search)>200 { return nil,ErrInvalidInput }
	return s.repo.List(ctx,strings.TrimSpace(search),limit,(page-1)*limit)
}

func (s *Service) Get(ctx context.Context,id string)(*domain.User,error) {
	if !domain.ValidUUID(id) { return nil, ErrInvalidInput }
	return s.repo.Get(ctx,id)
}

func (s *Service) Create(ctx context.Context,in CreateInput)(*User,error) {
	in.Email=normalizeEmail(in.Email)
	in.FirstName=strings.TrimSpace(in.FirstName)
	in.LastName=strings.TrimSpace(in.LastName)
	if !validEmail(in.Email) || in.FirstName=="" || in.LastName=="" ||
		len(in.FirstName)>100 || len(in.LastName)>100 || len(in.Password)<12 || len(in.Password)>128 {
		return nil,ErrInvalidInput
	}
	hash,err:=s.hash(ctx,in.Password)
	if err!=nil{return nil,err}
	return s.repo.Create(ctx,in.Email,hash,in.FirstName,in.LastName)
}

func (s *Service) UpdateProfile(ctx context.Context,id string,in ProfileInput)(*User,error) {
	if !domain.ValidUUID(id) { return nil, ErrInvalidInput }
	in.Email=normalizeEmail(in.Email)
	in.FirstName=strings.TrimSpace(in.FirstName)
	in.LastName=strings.TrimSpace(in.LastName)
	if !validEmail(in.Email)||in.FirstName==""||in.LastName==""||
		len(in.FirstName)>100||len(in.LastName)>100{return nil,ErrInvalidInput}
	if in.Availability!=nil && *in.Availability!="available" && *in.Availability!="busy" && *in.Availability!="away" {return nil,ErrInvalidInput}
 if in.Avatar!=nil && *in.Avatar!="" {
  avatar,err:=normalizeAvatar(*in.Avatar);if err!=nil{return nil,err};in.Avatar=&avatar
 }
 return s.repo.UpdateProfile(ctx,id,in.Email,in.FirstName,in.LastName,in.Availability,in.Avatar)
}

func (s *Service) UpdateAccess(ctx context.Context,id,role string,active *bool)(*User,error) {
	if !domain.ValidUUID(id) { return nil, ErrInvalidInput }
	role=strings.TrimSpace(role)
	if role!="" && role!="admin" && role!="user" {return nil,ErrInvalidInput}
	return s.repo.UpdateAccess(ctx,id,role,active)
}

func (s *Service) ResetPassword(ctx context.Context,id,password string) error {
	if !domain.ValidUUID(id) { return ErrInvalidInput }
	if len(password)<12||len(password)>128{return ErrInvalidInput}
	hash,err:=s.hash(ctx,password)
	if err!=nil{return err}
	return s.repo.SetPassword(ctx,id,hash)
}

func (s *Service) ChangeOwnPassword(ctx context.Context,id,currentPassword,newPassword string) error {
	if !domain.ValidUUID(id) { return ErrInvalidInput }
	if len(newPassword)<12||len(newPassword)>128{return ErrInvalidInput}
	user,err:=s.repo.Get(ctx,id)
	if err!=nil{return err}
	valid,err:=s.verify(ctx,currentPassword,user.PasswordHash)
	if err!=nil{return err}
	if !valid{return ErrInvalidPassword}
	hash,err:=s.hash(ctx,newPassword)
	if err!=nil{return err}
	return s.repo.SetPassword(ctx,id,hash)
}

func normalizeEmail(email string) string { return strings.ToLower(strings.TrimSpace(email)) }

func validEmail(email string) bool {
	parsed,err:=mail.ParseAddress(email)
	return err==nil && parsed.Address==email && len(email)<=254 && strings.Contains(email,"@")
}
