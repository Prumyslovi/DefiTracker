import {AppSelect} from '../../shared/ui/AppSelect'
import {useEffect,useRef,useState} from 'react'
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
const referenceToken=/\[\[(task|person|request|note):([0-9a-f-]{36})\|([^\]]+)\]\]/gi
function toEditorMarkdown(value:string){return value.replace(/\\\\n/g,'\n').replace(referenceToken,(_all,kind,id,label)=>'['+String(label).replaceAll(']','\\\\]')+'](#'+kind+':'+id+')')}
function toStoredMarkdown(value:string){return value.replace(/\[([^\]]+)\]\(#(task|person|request|note):([0-9a-f-]{36})\)/gi,(_all,label,kind,id)=>'[['+kind+':'+id+'|'+String(label).replaceAll(']',' ')+']]')}
function detectReference(editor:any,onTrigger?:Props['onReferenceTrigger']){
 if(!onTrigger)return
 const {$from}=editor.state.selection
 const before=$from.parent.textBetween(0,$from.parentOffset,'\n','\0')
 const match=before.match(/д\.(задачи|сотрудники|заявки)(?:\.([^\s]*))?$/i)
 if(!match){onTrigger(null);return}
 const kind:ReferenceKind=match[1].toLowerCase()==='задачи'?'task':match[1].toLowerCase()==='сотрудники'?'person':'request'
 onTrigger({kind,query:match[2]??'',from:$from.pos-match[0].length,to:$from.pos})
}
export function NotesRichEditor({value,onChange,className,onOpen,onReferenceTrigger,pendingReference,onReferenceInserted}:Props){
 const lastEmittedValue=useRef(value)
 const editor=useEditor({
  immediatelyRender:false,
  extensions:[StarterKit.configure({link:{openOnClick:false},codeBlock:false}),NotesCodeBlock,TaskList,NotesTaskItem.configure({nested:true,a11y:{checkboxLabel:(_node,checked)=>checked?'Отметить как невыполненное':'Отметить как выполненное'}}),Markdown],
  content:toEditorMarkdown(value),
  contentType:'markdown',
  editorProps:{
   attributes:{class:'notes-rich-editor-content',role:'textbox','aria-label':'Текст заметки','data-placeholder':'Запишите мысль…'},
   handleClick:(_view,_pos,event)=>{const anchor=(event.target as HTMLElement).closest('a');const match=anchor?.getAttribute('href')?.match(/^#(task|person|request|note):([0-9a-f-]{36})$/i);if(match){event.preventDefault();onOpen?.(match[1].toLowerCase(),match[2]);return true}return false},
  },
  onUpdate:({editor})=>{const next=toStoredMarkdown(editor.getMarkdown());lastEmittedValue.current=next;onChange(next);detectReference(editor,onReferenceTrigger)},
  onSelectionUpdate:({editor})=>detectReference(editor,onReferenceTrigger),
 })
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
 return <div className={["notes-rich-editor",className].filter(Boolean).join(" ")}>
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
 </div>
}
