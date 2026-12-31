import {AppSelect} from './AppSelect'
const months=Array.from({length:12},(_,i)=>new Date(2026,i,1).toLocaleDateString('ru-RU',{month:'long'}))
export function MonthPicker({value,onChange,disabled}:{value:string;onChange:(value:string)=>void;disabled?:boolean}){
 const [year,month]=value.split('-')
 const current=new Date().getFullYear()
 const years=Array.from({length:21},(_,i)=>current-10+i)
 if(!years.includes(Number(year)))years.push(Number(year))
 return <div className="app-month-picker"><AppSelect value={month} disabled={disabled} aria-label="Месяц" onChange={e=>onChange(year+'-'+e.target.value)}>{months.map((label,i)=><option key={i} value={String(i+1).padStart(2,'0')}>{label}</option>)}</AppSelect><AppSelect value={year} disabled={disabled} aria-label="Год" onChange={e=>onChange(e.target.value+'-'+month)}>{years.sort((a,b)=>a-b).map(y=><option key={y} value={y}>{y}</option>)}</AppSelect></div>
}
