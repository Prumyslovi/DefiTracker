import { CalendarDays, ChevronLeft, ChevronRight } from 'lucide-react'
import { useEffect, useMemo, useRef, useState, type CSSProperties } from 'react'
import {createPortal} from 'react-dom'
import {TimePicker} from './TimePicker'

type DatePickerProps = {
  value: string
  onChange: (value: string) => void
  min?: string
  max?: string
  placeholder?: string
  disabled?: boolean
  ariaLabel?: string
  time?: string
  onTimeChange?: (value:string)=>void
  minTime?: string
}

const pad=(value:number)=>String(value).padStart(2,'0')
const toKey=(date:Date)=>`${date.getFullYear()}-${pad(date.getMonth()+1)}-${pad(date.getDate())}`
const parse=(value:string)=>{if(!value)return null;const [year,month,day]=value.slice(0,10).split('-').map(Number);if(!year||!month||!day)return null;return new Date(year,month-1,day)}

export function DatePicker({value,onChange,min,max,placeholder='Выберите дату',disabled=false,ariaLabel='Выбрать дату',time,onTimeChange,minTime}:DatePickerProps){
  const [open,setOpen]=useState(false)
  const selected=parse(value)
  const [month,setMonth]=useState(()=>{const date=selected??new Date();return new Date(date.getFullYear(),date.getMonth(),1)})
  const root=useRef<HTMLDivElement>(null)
  const popup=useRef<HTMLDivElement>(null)
  const [position,setPosition]=useState<CSSProperties>({})
  useEffect(()=>{const date=parse(value);if(date)setMonth(new Date(date.getFullYear(),date.getMonth(),1))},[value])
  useEffect(()=>{
    if(!open)return
    const place=()=>{const r=root.current?.getBoundingClientRect();if(!r)return;const width=Math.min(292,window.innerWidth-24),below=window.innerHeight-r.bottom,above=r.top,up=below<340&&above>below;setPosition({position:'fixed',width,left:Math.max(12,Math.min(r.left,window.innerWidth-width-12)),top:up?'auto':r.bottom+7,bottom:up?window.innerHeight-r.top+7:'auto',maxHeight:Math.max(120,(up?above:below)-14),overflowY:'auto',zIndex:1500})}
    place()
    const close=(event:PointerEvent)=>{if(!root.current?.contains(event.target as Node)&&!popup.current?.contains(event.target as Node)&&!(event.target as Element).closest?.('.app-select-popover'))setOpen(false)}
    const key=(event:KeyboardEvent)=>{if(event.key==='Escape'){event.preventDefault();event.stopPropagation();setOpen(false);root.current?.querySelector('button')?.focus()}}
    document.addEventListener('pointerdown',close);document.addEventListener('keydown',key,true);window.addEventListener('resize',place);window.addEventListener('scroll',place,true)
    return()=>{document.removeEventListener('pointerdown',close);document.removeEventListener('keydown',key,true);window.removeEventListener('resize',place);window.removeEventListener('scroll',place,true)}
  },[open])
  const days=useMemo(()=>{const offset=(month.getDay()+6)%7;return Array.from({length:42},(_,index)=>new Date(month.getFullYear(),month.getMonth(),index-offset+1))},[month])
  const label=selected?selected.toLocaleDateString('ru-RU',{day:'2-digit',month:'long',year:'numeric'}):''
  return <div className="app-date-picker" ref={root}>
    <button type="button" className="app-date-trigger" aria-label={ariaLabel} aria-expanded={open} disabled={disabled} onClick={()=>setOpen(current=>!current)}>
      <CalendarDays size={15}/><span className={'full-date'+(value?'':' placeholder')}>{label||placeholder}{time?' · '+time:''}</span><span className={'compact-date'+(value?'':' placeholder')}>{selected?selected.toLocaleDateString('ru-RU'):placeholder}{time?' · '+time:''}</span>
    </button>
    {open&&createPortal(<div ref={popup} style={position} className="app-date-popover" role="dialog" aria-label="Календарь">
      <header><button type="button" className="icon-btn" onClick={()=>setMonth(current=>new Date(current.getFullYear(),current.getMonth()-1,1))} aria-label="Предыдущий месяц"><ChevronLeft size={17}/></button><strong>{month.toLocaleDateString('ru-RU',{month:'long',year:'numeric'})}</strong><button type="button" className="icon-btn" onClick={()=>setMonth(current=>new Date(current.getFullYear(),current.getMonth()+1,1))} aria-label="Следующий месяц"><ChevronRight size={17}/></button></header>
      <div className="app-date-grid">{['Пн','Вт','Ср','Чт','Пт','Сб','Вс'].map(day=><span className="app-date-weekday" key={day}>{day}</span>)}{days.map(day=>{const key=toKey(day),outside=day.getMonth()!==month.getMonth(),blocked=Boolean((min&&key<min)||(max&&key>max));return <button type="button" key={key} disabled={blocked} className={'app-date-day'+(outside?' outside':'')+(key===value?' selected':'')+(key===toKey(new Date())?' today':'')} onClick={()=>{onChange(key);if(!onTimeChange)setOpen(false)}}>{day.getDate()}</button>})}</div>
      {onTimeChange&&<div className="datetime-popover-time"><label>Время</label><TimePicker value={time??'09:00'} min={minTime} disabled={!value} onChange={onTimeChange}/></div>}
      <footer><button type="button" className="text-button" onClick={()=>{onChange('');setOpen(false)}}>Очистить</button><button type="button" className="text-button" disabled={Boolean((min&&toKey(new Date())<min)||(max&&toKey(new Date())>max))} onClick={()=>{onChange(toKey(new Date()));setOpen(false)}}>Сегодня</button>{onTimeChange&&<button type="button" className="button primary" onClick={()=>setOpen(false)}>Готово</button>}</footer>
    </div>,root.current?.closest('.public-helpdesk-shell')??document.body)}
  </div>
}
