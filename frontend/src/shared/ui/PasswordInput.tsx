import { useState } from 'react'
import { Eye, EyeOff } from 'lucide-react'

type PasswordInputProps = {
  label: string
  value: string
  onChange: (value: string) => void
  autoComplete?: string
  minLength?: number
  maxLength?: number
  required?: boolean
  hint?: string
  disabled?: boolean
}

export function PasswordInput({label,value,onChange,autoComplete='new-password',minLength=12,maxLength=128,required=true,hint,disabled}:PasswordInputProps){
  const [visible,setVisible]=useState(false)
  return <label className="password-field">
    <span>{label}</span>
    <div className="password-input-wrap">
      <input type={visible?'text':'password'} autoComplete={autoComplete} minLength={minLength} maxLength={maxLength} required={required} value={value} onChange={event=>onChange(event.target.value)} disabled={disabled}/>
      <button type="button" className="password-visibility" onClick={()=>setVisible(current=>!current)} aria-label={visible?'Скрыть пароль':'Показать пароль'} title={visible?'Скрыть пароль':'Показать пароль'}><span className="password-eye">{visible?<EyeOff size={17}/>:<Eye size={17}/>}</span></button>
    </div>
    {hint&&<small>{hint}</small>}
  </label>
}
