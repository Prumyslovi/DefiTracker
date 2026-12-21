import { Check, Command, Leaf, Moon, Palette, Sun, Waves } from 'lucide-react'
import { PageHeading } from '../../shared/ui/PageHeading'

type Theme = 'graphite'|'light'|'ocean'|'forest'
const themes: Array<{id:Theme;name:string;description:string;icon:typeof Moon}> = [
 {id:'graphite',name:'Графитовая',description:'Тёмная нейтральная палитра',icon:Moon},
 {id:'light',name:'Светлая',description:'Светлые поверхности и контрастный текст',icon:Sun},
 {id:'ocean',name:'Океан',description:'Тёмно-синяя палитра с голубым акцентом',icon:Waves},
 {id:'forest',name:'Лесная',description:'Тёмная зелёная палитра с мягким акцентом',icon:Leaf},
]

export function SettingsPage({theme,onThemeChange,shortcutsEnabled,onShortcutsChange}:{
 theme:Theme;onThemeChange:(theme:Theme)=>void
 shortcutsEnabled:boolean;onShortcutsChange:(enabled:boolean)=>void
}) {
 return <div className="page-stack">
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
