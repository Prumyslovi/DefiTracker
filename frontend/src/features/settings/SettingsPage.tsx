import { Moon, Sun } from 'lucide-react'
import { PageHeading } from '../../shared/ui/PageHeading'

type Theme='dark'|'light'
export function SettingsPage({theme,onThemeChange}:{theme:Theme;onThemeChange:(theme:Theme)=>void}){
 return <div className="page-stack"><PageHeading title="Настройки" subtitle="Внешний вид и поведение рабочего пространства"/>
 <section className="panel settings-panel"><div className="panel-heading"><div><h2>Оформление</h2><p className="muted">Выберите тему интерфейса. Настройка сохраняется в этом браузере.</p></div></div>
 <div className="theme-options" role="radiogroup" aria-label="Тема интерфейса">
  <button type="button" role="radio" aria-checked={theme==='dark'} className={'theme-option '+(theme==='dark'?'selected':'')} onClick={()=>onThemeChange('dark')}><span className="theme-preview theme-preview-dark"><i/><i/><i/></span><span className="theme-option-label"><Moon size={16}/>Тёмная</span><small>Графитовая палитра, меньше яркости</small></button>
  <button type="button" role="radio" aria-checked={theme==='light'} className={'theme-option '+(theme==='light'?'selected':'')} onClick={()=>onThemeChange('light')}><span className="theme-preview theme-preview-light"><i/><i/><i/></span><span className="theme-option-label"><Sun size={16}/>Светлая</span><small>Светлый фон и контрастные панели</small></button>
 </div><p className="settings-note">Выбранная тема применяется сразу ко всем разделам приложения.</p></section>
 <section className="panel settings-panel"><div className="panel-heading"><div><h2>Рабочее пространство</h2><p className="muted">Дополнительные параметры появятся здесь по мере подключения модулей.</p></div></div><div className="settings-info-row"><span>Версия интерфейса</span><b>DefiTracker · Web</b></div><div className="settings-info-row"><span>Тема</span><b>{theme==='dark'?'Тёмная':'Светлая'}</b></div></section>
 </div>
}
