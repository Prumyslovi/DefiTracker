package helpdesk
import("context";"errors";"strings";"time";"defitracker/internal/domain")
var(ErrInvalidInput=errors.New("invalid helpdesk input");ErrNotFound=errors.New("helpdesk item not found");ErrConflict=errors.New("helpdesk conflict"))
type Service struct{repo Repository}
func NewService(r Repository)*Service{return &Service{repo:r}}
func(s *Service)List(ctx context.Context)([]Request,error){return s.repo.List(ctx)}
func(s *Service)Get(ctx context.Context,id string)(*Request,error){if !domain.ValidUUID(id){return nil,ErrInvalidInput};return s.repo.Get(ctx,id)}
func(s *Service)CreateSubmitter(ctx context.Context,first,last,dept,hash string,ciphertext []byte,actor string)(*Submitter,error){first=strings.TrimSpace(first);last=strings.TrimSpace(last);dept=strings.TrimSpace(dept);if first==""||last==""||dept==""||len(first)>100||len(last)>100||len(dept)>120||len(hash)!=64||len(ciphertext)==0{return nil,ErrInvalidInput};return s.repo.CreateSubmitter(ctx,first,last,dept,hash,ciphertext,actor)}
func(s *Service)ListSubmitters(ctx context.Context)([]Submitter,error){return s.repo.ListSubmitters(ctx)}
func(s *Service)RotateSubmitterToken(ctx context.Context,id,hash string,ciphertext []byte)error{if !domain.ValidUUID(id)||len(hash)!=64||len(ciphertext)==0{return ErrInvalidInput};return s.repo.RotateSubmitterToken(ctx,id,hash,ciphertext)}
func(s *Service)PublicSubmitter(ctx context.Context,hash string)(*Submitter,error){if len(hash)!=64{return nil,ErrNotFound};return s.repo.PublicSubmitter(ctx,hash)}
func(s *Service)PublicRequests(ctx context.Context,hash string)([]PublicRequest,error){if len(hash)!=64{return nil,ErrNotFound};return s.repo.PublicRequests(ctx,hash)}
func(s *Service)Submit(ctx context.Context,hash string,in SubmitInput)(*Request,error){in.Title=strings.TrimSpace(in.Title);in.Description=strings.TrimSpace(in.Description);if len(hash)!=64||in.Title==""||len(in.Title)>255||in.Description==""||len(in.Description)>50000{return nil,ErrInvalidInput};switch in.Impact{case "financial_risk","work_blocked","regulatory","time_optimization","work_convenience":default:return nil,ErrInvalidInput};return s.repo.Submit(ctx,hash,in)}
func(s *Service)CreateOnBehalf(ctx context.Context,submitterID,actor string,in SubmitInput)(*Request,error){if !domain.ValidUUID(submitterID)||!domain.ValidUUID(actor){return nil,ErrInvalidInput};in.Title=strings.TrimSpace(in.Title);in.Description=strings.TrimSpace(in.Description);if in.Title==""||len(in.Title)>255||in.Description==""||len(in.Description)>50000{return nil,ErrInvalidInput};switch in.Impact{case "financial_risk","work_blocked","regulatory","time_optimization","work_convenience":default:return nil,ErrInvalidInput};return s.repo.CreateOnBehalf(ctx,submitterID,actor,in)}
func(s *Service)UpdateDetails(ctx context.Context,id,actor string,in DetailsInput)(*Request,error){
 if !domain.ValidUUID(id)||!domain.ValidUUID(actor){return nil,ErrInvalidInput}
 in.Title=strings.TrimSpace(in.Title);in.Description=strings.TrimSpace(in.Description);in.DeveloperNote=strings.TrimSpace(in.DeveloperNote);
 if in.Title==""||len(in.Title)>255||in.Description==""||len(in.Description)>50000||len(in.DeveloperNote)>50000{return nil,ErrInvalidInput}
 switch in.Impact{case "financial_risk","work_blocked","regulatory","time_optimization","work_convenience":default:return nil,ErrInvalidInput}
 return s.repo.UpdateDetails(ctx,id,actor,in)
}
func(s *Service)UpdateStatus(ctx context.Context,id,actor string,in StatusInput)(*Request,error){if !domain.ValidUUID(id)||!domain.ValidUUID(actor){return nil,ErrInvalidInput};in.Reason=strings.TrimSpace(in.Reason);switch in.Status{case "under_review","accepted":case "rejected":if in.Reason==""{return nil,ErrInvalidInput};case "deferred":if in.DeferredUntil==nil||!in.DeferredUntil.After(time.Now()){return nil,ErrInvalidInput};default:return nil,ErrInvalidInput};return s.repo.UpdateStatus(ctx,id,actor,in)}
func(s *Service)LinkTask(ctx context.Context,id,task,actor string)(*Request,error){if !domain.ValidUUID(id)||!domain.ValidUUID(task)||!domain.ValidUUID(actor){return nil,ErrInvalidInput};return s.repo.LinkTask(ctx,id,task,actor)}
func(s *Service)UnlinkTask(ctx context.Context,id,task,actor string)error{if !domain.ValidUUID(id)||!domain.ValidUUID(task)||!domain.ValidUUID(actor){return ErrInvalidInput};return s.repo.UnlinkTask(ctx,id,task,actor)}
func(s *Service)Events(ctx context.Context,id string)([]Event,error){if !domain.ValidUUID(id){return nil,ErrInvalidInput};return s.repo.Events(ctx,id)}
func(s *Service)PublicNotifications(ctx context.Context,hash string)([]Notification,error){return s.repo.PublicNotifications(ctx,hash)}
func(s *Service)MarkPublicNotificationsRead(ctx context.Context,hash string)error{return s.repo.MarkPublicNotificationsRead(ctx,hash)}
func(s *Service)ProcessDueReminders(ctx context.Context)(int64,error){return s.repo.ProcessDueReminders(ctx)}

// Деактивация сохраняет исторические связи сотрудника, но отзывает все ссылки.
func(s *Service)DeactivateSubmitter(ctx context.Context,id,actor string)error{
 if !domain.ValidUUID(id)||!domain.ValidUUID(actor){return ErrInvalidInput}
 return s.repo.DeactivateSubmitter(ctx,id,actor)
}
