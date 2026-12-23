package notes
import("context";"time")
type Attachment struct{ID string `json:"id"`;Name string `json:"name"`;MediaType string `json:"media_type"`;Size int64 `json:"size_bytes"`;CreatedAt time.Time `json:"created_at"`}
type Note struct{ID string `json:"id"`;Title string `json:"title"`;Content string `json:"content"`;Color string `json:"color"`;Pinned bool `json:"is_pinned"`;CreatedAt time.Time `json:"created_at"`;UpdatedAt time.Time `json:"updated_at"`;Attachments []Attachment `json:"attachments"`}
type Input struct{Title string `json:"title"`;Content string `json:"content"`;Color string `json:"color"`;Pinned *bool `json:"is_pinned"`}
type Repository interface{List(context.Context,string)([]Note,error);Get(context.Context,string,string)(*Note,error);Save(context.Context,string,string,Input)(*Note,error);Delete(context.Context,string,string)error}
