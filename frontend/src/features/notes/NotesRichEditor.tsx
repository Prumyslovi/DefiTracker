import {useEffect} from 'react'
import {EditorContent,useEditor} from '@tiptap/react'
import StarterKit from '@tiptap/starter-kit'
import Underline from '@tiptap/extension-underline'
import {Markdown} from '@tiptap/markdown'
import {Bold,Underline as UnderlineIcon,List,ListOrdered} from 'lucide-react'

type Props={value:string;onChange:(value:string)=>void}
export function NotesRichEditor({value,onChange}:Props){
 const editor=useEditor({
  immediatelyRender:false,
  extensions:[StarterKit,Underline,Markdown],
  content:value,
  contentType:'markdown',
  editorProps:{attributes:{class:'notes-rich-editor-content',role:'textbox','aria-label':'Текст заметки','data-placeholder':'Запишите мысль…'}},
  onUpdate:({editor})=>onChange(editor.getMarkdown()),
 })
 useEffect(()=>{
  if(!editor)return
  const current=editor.getMarkdown()
  if(current!==value)editor.commands.setContent(value,{contentType:'markdown',emitUpdate:false})
 },[editor,value])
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
