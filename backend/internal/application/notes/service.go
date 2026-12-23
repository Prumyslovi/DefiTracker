package notes
import("context";"errors";"strings";"defitracker/internal/domain")
var(ErrNotFound=errors.New("note not found");ErrInvalidInput=errors.New("invalid note input"))
type Service struct{repo Repository}
func NewService(r Repository)*Service{return &Service{repo:r}}
func(s *Service)List(ctx context.Context,owner string)([]Note,error){return s.repo.List(ctx,owner)}
func(s *Service)Get(ctx context.Context,owner,id string)(*Note,error){if !domain.ValidUUID(id){return nil,ErrInvalidInput};return s.repo.Get(ctx,owner,id)}
func(s *Service)Save(ctx context.Context,owner,id string,in Input)(*Note,error){in.Title=strings.TrimSpace(in.Title);if in.Title==""{in.Title="Новая заметка"};if len([]rune(in.Title))>160||len(in.Content)>20<<20{return nil,ErrInvalidInput};switch in.Color{case "yellow","blue","green","pink","purple","gray":default:in.Color="yellow"};if id!=""&&!domain.ValidUUID(id){return nil,ErrInvalidInput};return s.repo.Save(ctx,owner,id,in)}
func(s *Service)Delete(ctx context.Context,owner,id string)error{if !domain.ValidUUID(id){return ErrInvalidInput};return s.repo.Delete(ctx,owner,id)}
