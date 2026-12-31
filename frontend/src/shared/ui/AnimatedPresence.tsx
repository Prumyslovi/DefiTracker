import {useEffect,useRef,useState,type ReactNode} from 'react'
import {modalExitDelay} from '../lib/motion'

// Сохраняет содержимое на время завершения анимации, затем удаляет его из разметки.
export function AnimatedPresence({active,children}:{active:boolean;children:ReactNode}){
 const [mounted,setMounted]=useState(active)
 const previous=useRef(children)
 if(active&&children)previous.current=children
 useEffect(()=>{
  if(active){setMounted(true);return}
  if(!mounted)return
  const timer=window.setTimeout(()=>setMounted(false),modalExitDelay())
  return()=>window.clearTimeout(timer)
 },[active,mounted])
 if(!mounted)return null
 return <div className={'presence-layer'+(active?'':' is-closing')} aria-hidden={active?undefined:true} inert={!active}>{active?children:previous.current}</div>
}
