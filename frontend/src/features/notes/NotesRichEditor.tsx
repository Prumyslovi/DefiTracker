import {AppSelect} from '../../shared/ui/AppSelect'
import {useQuery} from '@tanstack/react-query'
import {useNavigate} from 'react-router-dom'
import {api,fetchAllTasks,getStoredUser} from '../../api'
import {useEffect,useRef,useState,type CSSProperties} from 'react'
import {createPortal} from 'react-dom'
import {EditorContent,useEditor,NodeViewContent,NodeViewWrapper,ReactNodeViewRenderer,type NodeViewProps} from '@tiptap/react'
import CodeBlock from '@tiptap/extension-code-block'
import TaskList from '@tiptap/extension-task-list'
import TaskItem from '@tiptap/extension-task-item'
import StarterKit from '@tiptap/starter-kit'
import {Markdown} from '@tiptap/markdown'
import {Bold,Underline as UnderlineIcon,List,ListOrdered,ListTodo,Code,IndentIncrease,IndentDecrease} from 'lucide-react'

type ReferenceKind='task'|'person'|'request'
type ReferenceTrigger={kind:ReferenceKind;query:string;from:number;to:number}
type PendingReference={kind:ReferenceKind;from:number;to:number;id:string;label:string;token:number}
function NotesCodeBlockView({node}:NodeViewProps){
 const [expanded,setExpanded]=useState(false)
 const [copyLabel,setCopyLabel]=useState('Копировать')
 const lineCount=node.textContent.split('\\n').length
 async function copy(){try{await navigator.clipboard.writeText(node.textContent);setCopyLabel('Скопировано');window.setTimeout(()=>setCopyLabel('Копировать'),1500)}catch{setCopyLabel('Не удалось скопировать');window.setTimeout(()=>setCopyLabel('Копировать'),1800)}}
 return <NodeViewWrapper className="notes-editor-code-block"><header contentEditable={false}><span>{node.attrs.language||'Код'}</span><div><button type="button" onClick={()=>void copy()}>{copyLabel}</button>{lineCount>20&&<button type="button" onClick={()=>setExpanded(value=>!value)}>{expanded?'Свернуть':'Развернуть'}</button>}</div></header><pre className={lineCount>20&&!expanded?'is-folded':''}><NodeViewContent/></pre></NodeViewWrapper>
}
const NotesCodeBlock=CodeBlock.extend({addNodeView(){return ReactNodeViewRenderer(NotesCodeBlockView)}})
function NotesTaskItemView({node,updateAttributes}:NodeViewProps){
 return <NodeViewWrapper as="li" className="notes-task-item" data-checked={node.attrs.checked?'true':'false'}><label className="notes-task-checkbox" contentEditable={false}><input type="checkbox" checked={Boolean(node.attrs.checked)} aria-label={node.attrs.checked?'Отметить как невыполненное':'Отметить как выполненное'} onChange={event=>updateAttributes({checked:event.currentTarget.checked})}/></label><NodeViewContent as="div" className="notes-task-content"/></NodeViewWrapper>
}
const NotesTaskItem=TaskItem.extend({addNodeView(){return ReactNodeViewRenderer(NotesTaskItemView)}})

type Props={value:string;onChange:(value:string)=>void;className?:string;onOpen?:(kind:string,id:string)=>void;onReferenceTrigger?:(trigger:ReferenceTrigger|null)=>void;pendingReference?:PendingReference|null;onReferenceInserted?:(token:number)=>void}
const referenceToken=/\[\[(task|person|request|note|meeting):([0-9a-f-]{36})\|([^\]]+)\]\]/gi
function toEditorMarkdown(value:string){return value.replace(/\\\\n/g,'\n').replace(referenceToken,(_all,kind,id,label)=>'['+String(label).replaceAll(']','\\\\]')+'](#'+kind+':'+id+')')}
function toStoredMarkdown(value:string){return value.replace(/\[([^\]]+)\]\(#(task|person|request|note|meeting):([0-9a-f-]{36})\)/gi,(_all,label,kind,id)=>'[['+kind+':'+id+'|'+String(label).replaceAll(']',' ')+']]')}
type Suggestion={kind:'task'|'person'|'request'|'note'|'meeting';title:string;id:string}
const linkTypes=[{kind:'meeting',label:'Встречи'},{kind:'person',label:'Сотрудники'},{kind:'task',label:'Задачи'},{kind:'request',label:'Заявки'},{kind:'note',label:'Заметки'}] as const
const normalize=(value:string)=>value.toLocaleLowerCase('ru-RU').replace(/\s/g,'')
type LinkSearch={category:string;query:string;from:number;to:number}
function readLinkSearch(editor:any):LinkSearch|null{
 const {$from}=editor.state.selection
 const before=$from.parent.textBetween(0,$from.parentOffset,'\n','\0')
 const match=before.match(/д\.([а-яё]*)(?:\.([^\n]*))?$/i)
 return match?{category:normalize(match[1]),query:normalize(match[2]??''),from:$from.pos-match[0].length,to:$from.pos}:null
}
export function NotesRichEditor({value,onChange,className,onOpen,onReferenceTrigger,pendingReference,onReferenceInserted}:Props){
 const lastEmittedValue=useRef(value)
 const [linkSearch,setLinkSearch]=useState<LinkSearch|null>(null)
 const [chosenKind,setChosenKind]=useState<Suggestion['kind']|null>(null)
 const popup=useRef<HTMLDivElement>(null)
 const [linkPosition,setLinkPosition]=useState<CSSProperties>({})
 const navigate=useNavigate()
 const user=getStoredUser()
 const allowed=Boolean(user&&!window.location.pathname.startsWith('/helpdesk/form/'))
 const tasks=useQuery({queryKey:['smart-links-tasks'],queryFn:()=>fetchAllTasks(new URLSearchParams({type:'standard'})),enabled:allowed&&!!linkSearch})
 const people=useQuery({queryKey:['directory'],queryFn:api.directory,enabled:allowed&&!!linkSearch})
 const notes=useQuery({queryKey:['notes'],queryFn:api.notes,enabled:allowed&&!!linkSearch})
 const meetings=useQuery({queryKey:['meetings'],queryFn:api.meetings,enabled:allowed&&!!linkSearch})
 const requests=useQuery({queryKey:['helpdesk','requests'],queryFn:api.helpdeskRequests,enabled:allowed&&!!linkSearch&&user?.role==='admin'})
 const availableTypes=linkTypes.filter(t=>t.kind!=='request'||user?.role==='admin')
 const matched=availableTypes.find(t=>normalize(t.label)===linkSearch?.category)
 const selectedType=chosenKind??matched?.kind
 const suggestions:Suggestion[]=[
  ...(tasks.data??[]).map(t=>({kind:'task' as const,id:t.id,title:t.title})),
  ...(people.data?.items??[]).map(t=>({kind:'person' as const,id:t.id,title:t.last_name+' '+t.first_name})),
  ...(notes.data?.items??[]).map(t=>({kind:'note' as const,id:t.id,title:t.title})),
  ...(meetings.data?.items??[]).filter(t=>t.is_participant).map(t=>({kind:'meeting' as const,id:t.id,title:t.title})),
  ...(requests.data?.items??[]).map(t=>({kind:'request' as const,id:t.id,title:t.title})),
 ].filter(t=>t.kind===selectedType&&normalize(t.title).includes(linkSearch?.query??''))
 function openReference(kind:string,id:string){
  if(kind==='meeting'){navigate('/meetings?meeting='+encodeURIComponent(id));return}
  if(kind==='request'){navigate('/helpdesk?request='+encodeURIComponent(id));return}
  if(onOpen){onOpen(kind,id);return}
  window.dispatchEvent(new CustomEvent('defitracker:open-'+kind,{detail:{id}}))
 }
 function placeLinkPicker(editor:any){try{const rect=editor.view.coordsAtPos(editor.state.selection.from);const width=Math.min(440,window.innerWidth-24);const below=window.innerHeight-rect.bottom;const height=Math.min(250,window.innerHeight-24);const top=Math.max(12,Math.min(below<height&&rect.top>below?rect.top-height-8:rect.bottom+8,window.innerHeight-height-12));setLinkPosition({position:'fixed',left:Math.max(12,Math.min(rect.left,window.innerWidth-width-12)),top,width,maxHeight:height})}catch{/* Редактор может быть скрыт во время закрытия окна. */}}
 function updateLinkSearch(editor:any){const next=readLinkSearch(editor);setLinkSearch(next);setChosenKind(null);if(next)placeLinkPicker(editor);onReferenceTrigger?.(null)}
 const editor=useEditor({
  immediatelyRender:false,
  extensions:[StarterKit.configure({link:{openOnClick:false},codeBlock:false}),NotesCodeBlock,TaskList,NotesTaskItem.configure({nested:true,a11y:{checkboxLabel:(_node,checked)=>checked?'Отметить как невыполненное':'Отметить как выполненное'}}),Markdown],
  content:toEditorMarkdown(value),
  contentType:'markdown',
  editorProps:{
   attributes:{class:'notes-rich-editor-content',role:'textbox','aria-label':'Текст заметки','data-placeholder':'Запишите мысль…'},
   handleClick:(_view,_pos,event)=>{const anchor=(event.target as HTMLElement).closest('a');const match=anchor?.getAttribute('href')?.match(/^#(task|person|request|note|meeting):([0-9a-f-]{36})$/i);if(match){event.preventDefault();openReference(match[1].toLowerCase(),match[2]);return true}return false},
  },
  onUpdate:({editor})=>{const next=toStoredMarkdown(editor.getMarkdown());lastEmittedValue.current=next;onChange(next);updateLinkSearch(editor)},
  onSelectionUpdate:({editor})=>updateLinkSearch(editor),
 })
 useEffect(()=>{
  if(!editor||!linkSearch)return
  const place=(event:Event)=>{if(event.type==='scroll'&&popup.current?.contains(event.target as Node))return;placeLinkPicker(editor)}
  window.addEventListener('scroll',place,true);window.addEventListener('resize',place)
  return()=>{window.removeEventListener('scroll',place,true);window.removeEventListener('resize',place)}
 },[editor,linkSearch])
 useEffect(()=>{
  if(!editor)return
  if(value===lastEmittedValue.current)return
  const normalized=toEditorMarkdown(value)
  editor.commands.setContent(normalized,{contentType:'markdown',emitUpdate:false})
  lastEmittedValue.current=value
 },[editor,value])
 useEffect(()=>{
  if(!editor||!pendingReference)return
  const href='#'+pendingReference.kind+':'+pendingReference.id
  editor.chain().focus().deleteRange({from:pendingReference.from,to:pendingReference.to}).insertContent({type:'text',text:pendingReference.label,marks:[{type:'link',attrs:{href}}]}).run()
  onReferenceInserted?.(pendingReference.token)
 },[editor,pendingReference?.token])
 if(!editor)return <div className="notes-rich-editor-loading">Загрузка редактора…</div>
 return <div className={["notes-rich-editor",className].filter(Boolean).join(" ")} onKeyDown={event=>{
  if(!linkSearch)return
  if(event.key==='Escape'){event.preventDefault();event.stopPropagation();setLinkSearch(null);return}
  if(event.key==='ArrowDown'||event.key==='ArrowUp'){
   const buttons=Array.from(popup.current?.querySelectorAll<HTMLButtonElement>('button')??[])
   if(!buttons.length)return
   event.preventDefault()
   const index=buttons.indexOf(document.activeElement as HTMLButtonElement)
   buttons[(index+(event.key==='ArrowDown'?1:buttons.length-1))%buttons.length]?.focus()
  }
 }}>
  <div className="notes-rich-toolbar" role="toolbar" aria-label="Форматирование заметки">
   <button type="button" title="Полужирный" aria-label="Полужирный" className={editor.isActive('bold')?'active':''} onClick={()=>editor.chain().focus().toggleBold().run()}><Bold size={15}/></button>
   <button type="button" title="Подчёркивание" aria-label="Подчёркивание" className={editor.isActive('underline')?'active':''} onClick={()=>editor.chain().focus().toggleUnderline().run()}><UnderlineIcon size={15}/></button>
   <button type="button" title="Маркированный список" aria-label="Маркированный список" className={editor.isActive('bulletList')?'active':''} onClick={()=>editor.chain().focus().toggleBulletList().run()}><List size={15}/></button>
   <button type="button" title="Нумерованный список" aria-label="Нумерованный список" className={editor.isActive('orderedList')?'active':''} onClick={()=>editor.chain().focus().toggleOrderedList().run()}><ListOrdered size={15}/></button>
   <button type="button" title="Чек-лист" aria-label="Чек-лист" className={editor.isActive('taskList')?'active':''} onClick={()=>editor.chain().focus().toggleTaskList().run()}><ListTodo size={15}/></button>
   <button type="button" title="Блок кода" aria-label="Блок кода" className={editor.isActive('codeBlock')?'active':''} onClick={()=>editor.chain().focus().toggleCodeBlock().run()}><Code size={15}/></button>
   <AppSelect aria-label="Размер текста" title="Размер текста" className="notes-toolbar-select" value={editor.isActive('heading',{level:1})?'large':editor.isActive('heading',{level:2})?'medium':editor.isActive('heading',{level:3})?'small':'normal'} onChange={event=>{const value=event.target.value;if(value==='normal')editor.chain().focus().setParagraph().run();else editor.chain().focus().toggleHeading({level:value==='large'?1:value==='medium'?2:3}).run()}}><option value="normal">Обычный</option><option value="large">Крупный</option><option value="medium">Средний</option><option value="small">Небольшой</option></AppSelect>
   <button type="button" title="Увеличить отступ списка" aria-label="Увеличить отступ" onClick={()=>editor.chain().focus().sinkListItem('listItem').run()}><IndentIncrease size={15}/></button>
   <button type="button" title="Уменьшить отступ списка" aria-label="Уменьшить отступ" onClick={()=>editor.chain().focus().liftListItem('listItem').run()}><IndentDecrease size={15}/></button>
  </div>
  <EditorContent editor={editor} className="notes-rich-editor-content-wrapper"/>
  {allowed&&linkSearch&&createPortal(<div ref={popup} style={linkPosition} className="smart-link-picker" role="dialog" aria-label="Вставка ссылки">
   <div className="smart-link-types">{availableTypes.filter(t=>!linkSearch.category||normalize(t.label).includes(linkSearch.category)||t.kind===selectedType).map(t=><button type="button" key={t.kind} className={selectedType===t.kind?'is-active':''} onMouseDown={event=>event.preventDefault()} onMouseEnter={()=>setChosenKind(t.kind)} onFocus={()=>setChosenKind(t.kind)} onClick={()=>setChosenKind(t.kind)}>{t.label}</button>)}</div>
   {selectedType&&<div className="smart-link-results">{suggestions.map(item=><button type="button" key={item.kind+item.id} onMouseDown={event=>event.preventDefault()} onClick={()=>{editor.chain().focus().deleteRange({from:linkSearch.from,to:linkSearch.to}).insertContent({type:'text',text:item.title,marks:[{type:'link',attrs:{href:'#'+item.kind+':'+item.id}}]}).run();setLinkSearch(null);setChosenKind(null)}}>{item.title}</button>)}{!suggestions.length&&<p>{tasks.isFetching||people.isFetching||notes.isFetching||meetings.isFetching||requests.isFetching?'Загружаем…':tasks.isError||people.isError||notes.isError||meetings.isError||requests.isError?'Не удалось загрузить часть списка':'Нет доступных результатов'}</p>}</div>}
  </div>,document.body)}
 </div>
}
