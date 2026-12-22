import { Check, Command, Leaf, Moon, Palette, Sun, Waves, Type } from 'lucide-react'
import { useEffect, useState } from 'react'
import { PageHeading } from '../../shared/ui/PageHeading'

type Theme = 'graphite'|'light'|'ocean'|'forest'|'kraft'|'creme'
const themes: Array<{id:Theme;name:string;description:string;icon:typeof Moon}> = [
 {id:'graphite',name:'Графитовая',description:'Тёмная нейтральная палитра',icon:Moon},
 {id:'light',name:'Светлая',description:'Светлые поверхности и контрастный текст',icon:Sun},
 {id:'ocean',name:'Океан',description:'Тёмно-синяя палитра с голубым акцентом',icon:Waves},
 {id:'forest',name:'Лесная',description:'Тёмная зелёная палитра с мягким акцентом',icon:Leaf},
 {id:'kraft',name:'Крафт',description:'Тёплая бумага, картон и чернильные акценты',icon:Leaf},
 {id:'creme',name:'Крем-брюле',description:'Сливочные поверхности и карамельный акцент',icon:Sun},
]

export function SettingsPage({theme,onThemeChange,shortcutsEnabled,onShortcutsChange}:{
 theme:Theme;onThemeChange:(theme:Theme)=>void
 shortcutsEnabled:boolean;onShortcutsChange:(enabled:boolean)=>void
}) {
 const [fontSize,setFontSize]=useState(()=>{const value=Number(localStorage.getItem('defitracker.font-size')||'14');return Number.isFinite(value)&&value>=14&&value<=20?value:14})
 const [headingSizes,setHeadingSizes]=useState(()=>{try{const saved=JSON.parse(localStorage.getItem('defitracker.heading-sizes')||'{}');return {page:Number(saved.page)||20,section:Number(saved.section)||18,card:Number(saved.card)||16}}catch{return {page:20,section:18,card:16}}})
 useEffect(()=>{document.documentElement.style.setProperty('--ui-font-scale',String(fontSize/14));localStorage.setItem('defitracker.font-size',String(fontSize))},[fontSize])
 useEffect(()=>{document.documentElement.style.setProperty('--heading-page-size',headingSizes.page+'px');document.documentElement.style.setProperty('--heading-section-size',headingSizes.section+'px');document.documentElement.style.setProperty('--heading-card-size',headingSizes.card+'px');localStorage.setItem('defitracker.heading-sizes',JSON.stringify(headingSizes))},[headingSizes])
 const updateHeadingSize=(key:'page'|'section'|'card',value:number)=>setHeadingSizes(current=>({...current,[key]:Math.max(key==='page'?20: key==='section'?16:14,Math.min(key==='page'?30:key==='section'?24:20,Number.isFinite(value)?value:(key==='page'?20:key==='section'?18:16)))}))
 return <div className="page-stack settings-page">
  <PageHeading title="Настройки" subtitle="Внешний вид и поведение рабочего пространства"/>
  <section className="panel settings-panel">
   <div className="panel-heading"><div><h2><Palette size={16}/> Оформление</h2><p className="muted">Тема применяется сразу и сохраняется в этом браузере.</p></div></div>
   <div className="theme-options theme-options-grid" role="radiogroup" aria-label="Цветовая тема">
    {themes.map(item=>{const Icon=item.icon;return <button key={item.id} type="button" role="radio" aria-checked={theme===item.id} className={'theme-option '+(theme===item.id?'selected':'')} onClick={()=>onThemeChange(item.id)}>
      <span className={'theme-preview theme-preview-'+item.id}><i/><i/><i/></span>
      <span className="theme-option-label"><Icon size={16}/>{item.name}{theme===item.id&&<Check size={14}/>}</span>
      <small>{item.description}</small>
    </button>})}
   </div>
  </section>
  <section className="panel settings-panel">
   <div className="panel-heading"><div><h2><Type size={16}/> Размер текста</h2><p className="muted">Настройка масштаба текста интерфейса. Применяется сразу и сохраняется в браузере.</p></div></div>
   <label className="settings-font-size settings-number-size"><span><b>Размер основного текста</b><small className="muted">14–20 px</small></span><input aria-label="Размер основного текста" type="number" min={14} max={20} step={1} value={fontSize} onChange={event=>setFontSize(Math.max(14,Math.min(20,Number(event.target.value)||14)))}/></label>
  </section>
  <section className="panel settings-panel">
   <div className="panel-heading"><div><h2><Type size={16}/> Размеры заголовков</h2><p className="muted">Настройте иерархию текста отдельно для основных заголовков, разделов и карточек.</p></div></div>
   <label className="settings-font-size settings-number-size"><span><b>Заголовок страницы</b><small className="muted">20–30 px</small></span><input aria-label="Заголовок страницы" type="number" min={20} max={30} step={1} value={headingSizes.page} onChange={event=>updateHeadingSize('page',Number(event.target.value))}/></label>
   <label className="settings-font-size settings-number-size"><span><b>Заголовок раздела</b><small className="muted">16–24 px</small></span><input aria-label="Заголовок раздела" type="number" min={16} max={24} step={1} value={headingSizes.section} onChange={event=>updateHeadingSize('section',Number(event.target.value))}/></label>
   <label className="settings-font-size settings-number-size"><span><b>Заголовок карточки</b><small className="muted">14–20 px</small></span><input aria-label="Заголовок карточки" type="number" min={14} max={20} step={1} value={headingSizes.card} onChange={event=>updateHeadingSize('card',Number(event.target.value))}/></label>
  </section>
  <section className="panel settings-panel">
   <div className="panel-heading"><div><h2><Command size={16}/> Горячие клавиши</h2><p className="muted">Быстрые действия с клавиатуры. Можно полностью отключить.</p></div></div>
   <label className="settings-toggle"><span><b>Включить горячие клавиши</b><small>Сочетания работают, когда курсор не находится в поле ввода.</small></span><input type="checkbox" checked={shortcutsEnabled} onChange={event=>onShortcutsChange(event.target.checked)}/></label>
   <div className={'settings-shortcut-list '+(!shortcutsEnabled?'disabled':'')}>
    <div><span>Создать задачу</span><kbd>T</kbd></div>
    <div><span>Открыть глобальный поиск</span><kbd>Ctrl</kbd><kbd>K</kbd></div>
    <div><span>Показать справку</span><kbd>?</kbd></div>
    <div><span>Редактировать открытую задачу</span><kbd>E</kbd></div>
    <div><span>Перейти к комментарию</span><kbd>M</kbd></div>
    <div><span>Закрыть окно</span><kbd>Esc</kbd></div>
    <div><span>Сохранить или отправить комментарий</span><kbd>Ctrl</kbd><kbd>Enter</kbd></div>
   </div>
   <p className="settings-note">На компьютерах с macOS вместо Ctrl используется Command. На телефонах все действия доступны через кнопки интерфейса.</p>
  </section>
  <section className="panel settings-panel">
   <div className="panel-heading"><div><h2>Рабочее пространство</h2><p className="muted">Параметры текущей установки.</p></div></div>
   <div className="settings-info-row"><span>Приложение</span><b>ДефиТрекер</b></div>
   <div className="settings-info-row"><span>Выбранная тема</span><b>{themes.find(item=>item.id===theme)?.name}</b></div>
   <div className="settings-info-row"><span>Горячие клавиши</span><b>{shortcutsEnabled?'Включены':'Отключены'}</b></div>
  </section>
 </div>
}
