import {DatePicker} from './DatePicker'

type DateTimePickerProps={value:string;onChange:(value:string)=>void;min?:string;disabled?:boolean;ariaLabel?:string}

export function DateTimePicker({value,onChange,min,disabled=false,ariaLabel='Дата и время'}:DateTimePickerProps){
 const date=value.slice(0,10)
 const time=value.slice(11,16)||'09:00'
 const minDate=min?.slice(0,10)
 const minTime=min&&date===minDate?min.slice(11,16):undefined
 return <div className="app-datetime-picker">
  <DatePicker value={date} min={minDate} disabled={disabled} ariaLabel={ariaLabel} time={time} minTime={minTime} onTimeChange={next=>onChange(date+'T'+next)} onChange={next=>onChange(next?next+'T'+(next===minDate&&min&&time<min.slice(11,16)?min.slice(11,16):time):'')}/>
 </div>
}
