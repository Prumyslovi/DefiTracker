import {AppSelect} from './AppSelect'
const pad=(n:number)=>String(n).padStart(2,'0')
export function TimePicker({value,onChange,min,disabled=false}:{value:string;onChange:(value:string)=>void;min?:string;disabled?:boolean}){
 const [hour='09',minute='00']=value.split(':')
 const minimum=min??'00:00'
 const allowed=(h:string,m:string)=>h+':'+m>=minimum
 return <div className="app-time-fields">
  <AppSelect aria-label="Часы" disabled={disabled} value={hour} onChange={e=>onChange(e.target.value+':'+(allowed(e.target.value,minute)?minute:minimum.slice(3,5)))}>{Array.from({length:24},(_,i)=><option key={i} value={pad(i)} disabled={!allowed(pad(i),'59')}>{pad(i)}</option>)}</AppSelect>
  <span aria-hidden="true">:</span>
  <AppSelect aria-label="Минуты" disabled={disabled} value={minute} onChange={e=>onChange(hour+':'+e.target.value)}>{Array.from({length:60},(_,i)=><option key={i} value={pad(i)} disabled={!allowed(hour,pad(i))}>{pad(i)}</option>)}</AppSelect>
 </div>
}
