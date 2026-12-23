import {useEffect} from 'react'
import {EditorContent,useEditor} from '@tiptap/react'
import StarterKit from '@tiptap/starter-kit'
import Underline from '@tiptap/extension-underline'
import {Markdown} from '@tiptap/markdown'
import {Bold,Underline as UnderlineIcon,List,ListOrdered} from 'lucide-react'

type ReferenceKind='task'|'person'|'request'
function toEditorMarkdown(value:string){return value.replace(referenceToken,(_all,kind,id,label)=>'['+String(label).replaceAll(']','\\]')+'](#'+kind+':'+id+')')}
type PendingReference=ReferenceTrigger&{id:string;label:string;token:number}
type Props={value:string;onChange:(value:string)=>void;onOpen?:(kind:string,id:string)=>void;onReferenceTrigger?:(trigger:ReferenceTrigger|null)=>void;pendingReference?:PendingReference|null;onReferenceInserted?:(token:number)=>void}
const referenceToken=/\[\[(task|person|request):([0-9a-f-]{36})\|([^\]]+)\]\]/gi
function toEditorMarkdown(value:string){return value.replace(referenceToken,(_all,kind,id,label)=>'['+String(label).replaceAll(']','\\\\]')+'](#'+kind+':'+id+')')}
function toStoredMarkdown(value:string){return value.replace(/\[([^\]]+)\]\(#(task|person|request):([0-9a-f-]{36})\)/gi,(_all,label,kind,id)=>'[['+kind+':'+id+'|'+String(label).replaceAll(']',' ')+']]')}
function detectReference(editor:any,onTrigger?:Props['onReferenceTrigger']){
 if(!onTrigger)return
 const {$from}=editor.state.selection
 const before=$from.parent.textBetween(0,$from.parentOffset,'\n','\0')
 const match=before.match(/д\.(задачи|сотрудники|заявки)(?:\.([^\s]*))?$/i)
 if(!match){onTrigger(null);return}
 const kind:ReferenceKind=match[1].toLowerCase()==='задачи'?'task':match[1].toLowerCase()==='сотрудники'?'person':'request'
 onTrigger({kind,query:match[2]??'',from:$from.pos-match[0].length,to:$from.pos})
}
export function NotesRichEditor({value,onChange,onOpen,onReferenceTrigger,pendingReference,onReferenceInserted}:Props){
 const editor=useEditor({
  immediatelyRender:false,
  extensions:[StarterKit.configure({link:{openOnClick:false}}),Underline,Markdown],
  content:toEditorMarkdown(value),
  contentType:'markdown',
  editorProps:{
   attributes:{class:'notes-rich-editor-content',role:'textbox','aria-label':'Текст заметки','data-placeholder':'Запишите мысль…'},
   handleClick:(_view,_pos,event)=>{const anchor=(event.target as HTMLElement).closest('a');const match=anchor?.getAttribute('href')?.match(/^#(task|person|request):([0-9a-f-]{36})$/i);if(match){event.preventDefault();onOpen?.(match[1].toLowerCase(),match[2]);return true}return false},
  },
  onUpdate:({editor})=>{onChange(toStoredMarkdown(editor.getMarkdown()));detectReference(editor,onReferenceTrigger)},
  onSelectionUpdate:({editor})=>detectReference(editor,onReferenceTrigger),
 })
 useEffect(()=>{
  if(!editor)return
  const normalized=toEditorMarkdown(value)
  if(editor.getMarkdown()!==normalized)editor.commands.setContent(normalized,{contentType:'markdown',emitUpdate:false})
 },[editor,value])
 useEffect(()=>{
  if(!editor||!pendingReference)return
  const href='#'+pendingReference.kind+':'+pendingReference.id
  editor.chain().focus().deleteRange({from:pendingReference.from,to:pendingReference.to}).insertContent({type:'text',text:pendingReference.label,marks:[{type:'link',attrs:{href}}]}).run()
  onReferenceInserted?.(pendingReference.token)
 },[editor,pendingReference?.token])
 if(!editor)return <div className="notes-rich-editor-loading">Загрузка редактора…</div>
 return <div className="notes-rich-editor">
  <div className="notes-rich-toolbar" role="toolbar" aria-label="Форматирование заметки">
   <button type="button" title="Полужирный" aria-label="Полужирный" className={editor.isActive('bold')?'active':''} onClick={()=>editor.chain().focus().toggleBold().run()}><Bold size={15}/></button>
   <button type="button" title="Подчёркивание" aria-label="Подчёркивание" className={editor.isActive('underline')?'active':''} onClick={()=>editor.chain().focus().toggleUnderline().run()}><UnderlineIcon size={15}/></button>
   <button type="button" title="Маркированный список" aria-label="Маркированный список" className={editor.isActive('bulletList')?'active':''} onClick={()=>editor.chain().focus().toggleBulletList().run()}><List size={15}/></button>
   <button type="button" title="Нумерованный список" aria-label="Нумерованный список" className={editor.isActive('orderedList')?'active':''} onClick={()=>editor.chain().focus().toggleOrderedList().run()}><ListOrdered size={15}/></button>
  </div>
  <EditorContent editor={editor}/>
 </div>
}
