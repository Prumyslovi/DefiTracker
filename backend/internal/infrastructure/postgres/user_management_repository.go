package postgres

import (
	"context"
	"errors"
	"fmt"

	userapp "defitracker/internal/application/users"
	"defitracker/internal/domain"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

type UserManagementRepository struct{ pool *pgxpool.Pool }

func NewUserManagementRepository(pool *pgxpool.Pool) *UserManagementRepository {
	return &UserManagementRepository{pool:pool}
}

func (r *UserManagementRepository) List(ctx context.Context, search string, limit, offset int) ([]userapp.User,error) {
	rows,err:=r.pool.Query(ctx,`
		SELECT id::text,email,first_name,last_name,avatar_path,availability,role::text,is_active,created_at,updated_at
		FROM users
		WHERE $1='' OR email ILIKE '%'||$1||'%' OR first_name ILIKE '%'||$1||'%' OR last_name ILIKE '%'||$1||'%'
		ORDER BY last_name,first_name,id LIMIT $2 OFFSET $3
	`,search,limit,offset)
	if err!=nil{return nil,fmt.Errorf("list users: %w",err)}
	defer rows.Close()
	result:=make([]userapp.User,0,limit)
	for rows.Next(){
		var u userapp.User
		if err:=rows.Scan(&u.ID,&u.Email,&u.FirstName,&u.LastName,&u.AvatarPath,&u.Availability,&u.Role,&u.IsActive,&u.CreatedAt,&u.UpdatedAt);err!=nil{
			return nil,fmt.Errorf("scan user: %w",err)
		}
		result=append(result,u)
	}
	if err:=rows.Err();err!=nil{return nil,fmt.Errorf("iterate users: %w",err)}
	return result,nil
}

func (r *UserManagementRepository) Get(ctx context.Context,id string)(*domain.User,error) {
	u:=&domain.User{}
	err:=r.pool.QueryRow(ctx,`
		SELECT id::text,email,password_hash,first_name,last_name,avatar_path,availability,role::text,is_active,created_at,updated_at
		FROM users WHERE id=$1
	`,id).Scan(&u.ID,&u.Email,&u.PasswordHash,&u.FirstName,&u.LastName,&u.AvatarPath,&u.Availability,&u.Role,&u.IsActive,&u.CreatedAt,&u.UpdatedAt)
	if errors.Is(err,pgx.ErrNoRows){return nil,userapp.ErrNotFound}
	if err!=nil{return nil,fmt.Errorf("get user: %w",err)}
	return u,nil
}

func (r *UserManagementRepository) Create(ctx context.Context,email,passwordHash,firstName,lastName string)(*userapp.User,error) {
	tx,err:=r.pool.Begin(ctx);if err!=nil{return nil,fmt.Errorf("begin user creation: %w",err)}
	defer tx.Rollback(ctx)
	var u userapp.User
	err=tx.QueryRow(ctx,`
		INSERT INTO users(email,password_hash,first_name,last_name,role,is_active)
		VALUES($1,$2,$3,$4,'user',TRUE)
		RETURNING id::text,email,first_name,last_name,avatar_path,availability,role::text,is_active,created_at,updated_at
	`,email,passwordHash,firstName,lastName).Scan(&u.ID,&u.Email,&u.FirstName,&u.LastName,&u.AvatarPath,&u.Availability,&u.Role,&u.IsActive,&u.CreatedAt,&u.UpdatedAt)
	if err!=nil{
		var pgErr *pgconn.PgError
		if errors.As(err,&pgErr)&&pgErr.Code=="23505"{return nil,userapp.ErrConflict}
		return nil,fmt.Errorf("insert user: %w",err)
	}
	if _,err:=tx.Exec(ctx,` INSERT INTO user_preferences(user_id) VALUES($1) `,u.ID);err!=nil{
		return nil,fmt.Errorf("create user preferences: %w",err)
	}
	if _,err:=tx.Exec(ctx,`
		INSERT INTO auth_events(user_id,email,event_type,success,details)
		VALUES($1,$2,'user_created',TRUE,jsonb_build_object('role','user'))
	`,u.ID,email);err!=nil{return nil,fmt.Errorf("audit user creation: %w",err)}
	if err:=tx.Commit(ctx);err!=nil{return nil,fmt.Errorf("commit user creation: %w",err)}
	return &u,nil
}

func (r *UserManagementRepository) UpdateProfile(ctx context.Context,id,email,firstName,lastName string,availability,avatar *string)(*userapp.User,error) {
	var u userapp.User
	err:=r.pool.QueryRow(ctx,`
		UPDATE users SET email=$2,first_name=$3,last_name=$4,availability=COALESCE($5,availability),avatar_path=CASE WHEN $6::text IS NULL THEN avatar_path ELSE NULLIF($6,'') END,updated_at=NOW()
		WHERE id=$1
		RETURNING id::text,email,first_name,last_name,avatar_path,availability,role::text,is_active,created_at,updated_at
	`,id,email,firstName,lastName,availability,avatar).Scan(&u.ID,&u.Email,&u.FirstName,&u.LastName,&u.AvatarPath,&u.Availability,&u.Role,&u.IsActive,&u.CreatedAt,&u.UpdatedAt)
	if errors.Is(err,pgx.ErrNoRows){return nil,userapp.ErrNotFound}
	if err!=nil{
		var pgErr *pgconn.PgError
		if errors.As(err,&pgErr)&&pgErr.Code=="23505"{return nil,userapp.ErrConflict}
		return nil,fmt.Errorf("update user profile: %w",err)
	}
	return &u,nil
}

func (r *UserManagementRepository) UpdateAccess(ctx context.Context,id,role string,active *bool)(*userapp.User,error) {
	tx,err:=r.pool.Begin(ctx);if err!=nil{return nil,fmt.Errorf("begin access update: %w",err)}
	defer tx.Rollback(ctx)
	if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(804221609)`); err != nil {
		return nil, fmt.Errorf("lock administrator access changes: %w", err)
	}
	var oldRole string
	var oldActive bool
	err=tx.QueryRow(ctx,` SELECT role::text,is_active FROM users WHERE id=$1 FOR UPDATE `,id).Scan(&oldRole,&oldActive)
	if errors.Is(err,pgx.ErrNoRows){return nil,userapp.ErrNotFound}
	if err!=nil{return nil,fmt.Errorf("lock user access: %w",err)}
	newRole:=oldRole
	if role!=""{newRole=role}
	newActive:=oldActive
	if active!=nil{newActive=*active}
	if oldRole=="admin"&&oldActive&&!(newRole=="admin"&&newActive){
		var remaining int
		err=tx.QueryRow(ctx,`
			SELECT COUNT(*) FROM users WHERE role='admin' AND is_active=TRUE AND id<>$1
		`,id).Scan(&remaining)
		if err!=nil{return nil,fmt.Errorf("count remaining administrators: %w",err)}
		if remaining==0{return nil,userapp.ErrLastAdmin}
	}
	var u userapp.User
	err=tx.QueryRow(ctx,`
		UPDATE users SET role=$2,is_active=$3,updated_at=NOW() WHERE id=$1
		RETURNING id::text,email,first_name,last_name,avatar_path,availability,role::text,is_active,created_at,updated_at
	`,id,newRole,newActive).Scan(&u.ID,&u.Email,&u.FirstName,&u.LastName,&u.AvatarPath,&u.Availability,&u.Role,&u.IsActive,&u.CreatedAt,&u.UpdatedAt)
	if err!=nil{return nil,fmt.Errorf("update user access: %w",err)}
	if oldRole!=newRole||oldActive!=newActive{
		if _,err:=tx.Exec(ctx,`
			UPDATE user_sessions SET revoked_at=COALESCE(revoked_at,NOW())
			WHERE user_id=$1 AND revoked_at IS NULL
		`,id);err!=nil{return nil,fmt.Errorf("revoke sessions after access change: %w",err)}
		if _,err:=tx.Exec(ctx,`
			INSERT INTO auth_events(user_id,email,event_type,success,details)
			VALUES($1,$2,'user_access_changed',TRUE,jsonb_build_object('old_role',$3,'new_role',$4,'old_active',$5,'new_active',$6))
		`,id,u.Email,oldRole,newRole,oldActive,newActive);err!=nil{return nil,fmt.Errorf("audit access change: %w",err)}
	}
	if err:=tx.Commit(ctx);err!=nil{return nil,fmt.Errorf("commit access change: %w",err)}
	return &u,nil
}

func (r *UserManagementRepository) SetPassword(ctx context.Context,id,passwordHash string) error {
	tx,err:=r.pool.Begin(ctx);if err!=nil{return fmt.Errorf("begin password reset: %w",err)}
	defer tx.Rollback(ctx)
	var email string
	err=tx.QueryRow(ctx,`
		UPDATE users SET password_hash=$2,updated_at=NOW() WHERE id=$1 RETURNING email
	`,id,passwordHash).Scan(&email)
	if errors.Is(err,pgx.ErrNoRows){return userapp.ErrNotFound}
	if err!=nil{return fmt.Errorf("update user password: %w",err)}
	if _,err:=tx.Exec(ctx,`
		UPDATE user_sessions SET revoked_at=COALESCE(revoked_at,NOW()) WHERE user_id=$1 AND revoked_at IS NULL
	`,id);err!=nil{return fmt.Errorf("revoke sessions after password reset: %w",err)}
	if _,err:=tx.Exec(ctx,`
		INSERT INTO auth_events(user_id,email,event_type,success) VALUES($1,$2,'password_changed',TRUE)
	`,id,email);err!=nil{return fmt.Errorf("audit password reset: %w",err)}
	if err:=tx.Commit(ctx);err!=nil{return fmt.Errorf("commit password reset: %w",err)}
	return nil
}

var _ userapp.Repository = (*UserManagementRepository)(nil)
