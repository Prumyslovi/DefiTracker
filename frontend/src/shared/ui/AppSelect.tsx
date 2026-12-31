import {Children,isValidElement,useEffect,useId,useRef,useState,type ReactNode,type CSSProperties,type ReactElement} from 'react'
import {createPortal} from 'react-dom'
import {Check,ChevronDown,Search} from 'lucide-react'

type OptionProps={value?:string|number;disabled?:boolean;children?:ReactNode;style?:CSSProperties}
type Props={value:string|number;onChange:(event:{target:{value:string}})=>void;children:ReactNode;disabled?:boolean;required?:boolean;id?:string;className?:string;title?:string;'aria-label'?:string}
function optionText(node:ReactNode):string{
 if(typeof node==='string'||typeof node==='number')return String(node)
 if(Array.isArray(node))return node.map(optionText).join('')
 if(isValidElement<{children?:ReactNode}>(node))return optionText(node.props.children)
 return ''
}

// Единый выпадающий список. Внутренние option задают данные, а не стандартный браузерный список.
export function AppSelect({value,onChange,children,disabled,required,id,className='',title,'aria-label':ariaLabel}:Props){
 const options=Children.toArray(children).filter((node):node is ReactElement<OptionProps>=>isValidElement<OptionProps>(node)&&node.type==='option').map(node=>({value:String(node.props.value??optionText(node.props.children)),label:optionText(node.props.children),disabled:node.props.disabled,style:node.props.style}))
 const [open,setOpen]=useState(false),[search,setSearch]=useState('')
 const [position,setPosition]=useState<CSSProperties>({})
 const button=useRef<HTMLButtonElement>(null),popup=useRef<HTMLDivElement>(null)
 const listId=useId()
 const selected=options.find(option=>option.value===String(value))
 const visible=options.filter(option=>option.label.toLocaleLowerCase('ru-RU').includes(search.trim().toLocaleLowerCase('ru-RU')))
 const close=()=>{setOpen(false);setSearch('')}
 useEffect(()=>{
  if(!open)return
  const place=()=>{
   const r=button.current?.getBoundingClientRect();if(!r)return
   const width=Math.min(Math.max(r.width,220),window.innerWidth-24)
   const below=Math.max(0,window.innerHeight-r.bottom),above=Math.max(0,r.top)
   const up=below<240&&above>below
   const available=Math.max(90,Math.min(360,window.innerHeight-24,(up?above:below)-17))
   const top=Math.max(12,Math.min(up?r.top-available-5:r.bottom+5,window.innerHeight-available-12))
   setPosition({position:'fixed',left:Math.max(12,Math.min(r.left,window.innerWidth-width-12)),width,top,bottom:'auto',maxHeight:available})
  }
  place()
  const outside=(event:PointerEvent)=>{if(!button.current?.contains(event.target as Node)&&!popup.current?.contains(event.target as Node))close()}
  const key=(event:KeyboardEvent)=>{if(event.key==='Escape'){event.preventDefault();event.stopPropagation();close();button.current?.focus()}}
  document.addEventListener('pointerdown',outside);document.addEventListener('keydown',key,true)
  window.addEventListener('resize',place);window.addEventListener('scroll',place,true)
  return ()=>{document.removeEventListener('pointerdown',outside);document.removeEventListener('keydown',key,true);window.removeEventListener('resize',place);window.removeEventListener('scroll',place,true)}
 },[open])
 return <div className={'app-select '+className}>
  <button ref={button} id={id} type="button" className="app-date-trigger app-select-trigger" aria-label={ariaLabel??title??selected?.label??'Выбрать значение'} aria-haspopup="listbox" aria-expanded={open} aria-controls={open?listId:undefined} aria-required={required} disabled={disabled} title={title} onClick={()=>open?close():setOpen(true)}><span className={selected?.value?'':'placeholder'}>{selected?.label??'Выберите значение'}</span><ChevronDown size={15}/></button>
  {open&&createPortal(<div ref={popup} className="app-select-popover" style={position} onKeyDown={event=>{
   if(event.key==='ArrowDown'||event.key==='ArrowUp'){
    event.preventDefault();const buttons=Array.from(popup.current?.querySelectorAll<HTMLButtonElement>('button:not(:disabled)')??[])
    const index=buttons.indexOf(document.activeElement as HTMLButtonElement)
    buttons[(index+(event.key==='ArrowDown'?1:buttons.length-1))%buttons.length]?.focus()
   }
  }}><label className="app-select-search"><Search size={15}/><input autoFocus aria-label="Поиск вариантов" value={search} onChange={event=>setSearch(event.target.value)} placeholder="Поиск…"/></label>
   <div id={listId} role="listbox" className="app-select-options">{visible.map((option,index)=><button type="button" key={option.value+'-'+index} role="option" aria-selected={String(value)===option.value} disabled={option.disabled} style={option.style} onClick={()=>{onChange({target:{value:option.value}});close();button.current?.focus()}}><span>{option.label}</span>{String(value)===option.value&&<Check size={15}/>}</button>)}{!visible.length&&<p className="muted">Ничего не найдено</p>}</div>
  </div>,button.current?.closest('.public-helpdesk-shell')??document.body)}
 </div>
}
