import {DatePicker} from './DatePicker'

type DateTimePickerProps={value:string;onChange:(value:string)=>void;min?:string;disabled?:boolean;ariaLabel?:string}

export function DateTimePicker({value,onChange,min,disabled=false,ariaLabel='Дата и время'}:DateTimePickerProps){
  const date=value.slice(0,10)
  const time=value.slice(11,16)||'09:00'
  const minDate=min?.slice(0,10)
  const minTime=min&&date===minDate?min.slice(11,16):undefined
  return <div className="app-datetime-picker">
    <DatePicker value={date} min={minDate} disabled={disabled} ariaLabel={ariaLabel} onChange={next=>onChange(next?next+'T'+time:'')}/>
    <label className="app-time-picker"><span>Время</span><input type="time" value={time} min={minTime} disabled={disabled} onChange={event=>onChange(date?date+'T'+event.target.value:'')}/></label>
  </div>
}
