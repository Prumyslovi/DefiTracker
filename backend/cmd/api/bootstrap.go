package main
import (
	"context"
	"fmt"
	"net/mail"
	"os"
	"strings"

	"github.com/jackc/pgx/v5/pgxpool"
	"defitracker/internal/infrastructure/security"
)
func bootstrapAdmin(ctx context.Context,pool *pgxpool.Pool) error {
	email:=strings.ToLower(strings.TrimSpace(os.Getenv("BOOTSTRAP_ADMIN_EMAIL")))
	password:=os.Getenv("BOOTSTRAP_ADMIN_PASSWORD")
	firstName:=strings.TrimSpace(os.Getenv("BOOTSTRAP_ADMIN_FIRST_NAME"))
	lastName:=strings.TrimSpace(os.Getenv("BOOTSTRAP_ADMIN_LAST_NAME"))
	parsed,err:=mail.ParseAddress(email)
	if err!=nil||parsed.Address!=email||len(email)>254{return fmt.Errorf("BOOTSTRAP_ADMIN_EMAIL must be a valid email")}
	if len(password)<12||len(password)>128{return fmt.Errorf("BOOTSTRAP_ADMIN_PASSWORD must contain 12-128 characters")}
	if firstName==""||lastName==""||len(firstName)>100||len(lastName)>100{return fmt.Errorf("bootstrap administrator names are required")}
	hash,err:=security.HashPasswordContext(ctx,password)
	if err!=nil{return fmt.Errorf("hash administrator password: %w",err)}
	tx,err:=pool.Begin(ctx)
	if err!=nil{return fmt.Errorf("begin bootstrap: %w",err)}
	defer tx.Rollback(ctx)
	if _,err:=tx.Exec(ctx,` SELECT pg_advisory_xact_lock(804221607) `);err!=nil{return fmt.Errorf("lock bootstrap: %w",err)}
	var exists bool
	if err:=tx.QueryRow(ctx,` SELECT EXISTS(SELECT 1 FROM users WHERE role='admin') `).Scan(&exists);err!=nil{return fmt.Errorf("check administrators: %w",err)}
	if exists{return fmt.Errorf("an administrator already exists; bootstrap is disabled")}
	var id string
	if err:=tx.QueryRow(ctx,`
		INSERT INTO users(email,password_hash,first_name,last_name,role,is_active)
		VALUES($1,$2,$3,$4,'admin',TRUE) RETURNING id::text
	`,email,hash,firstName,lastName).Scan(&id);err!=nil{return fmt.Errorf("insert administrator: %w",err)}
	if _,err:=tx.Exec(ctx,` INSERT INTO user_preferences(user_id) VALUES($1) `,id);err!=nil{return fmt.Errorf("create preferences: %w",err)}
	if _,err:=tx.Exec(ctx,`
		INSERT INTO auth_events(user_id,email,event_type,success,details)
		VALUES($1,$2,'admin_bootstrap',TRUE,'{"method":"one-time-command"}'::jsonb)
	`,id,email);err!=nil{return fmt.Errorf("audit bootstrap: %w",err)}
	if err:=tx.Commit(ctx);err!=nil{return fmt.Errorf("commit bootstrap: %w",err)}
	return nil
}