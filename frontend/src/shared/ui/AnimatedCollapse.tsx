import {useEffect,useRef,useState,type ReactNode} from 'react'
import {modalExitDelay} from '../lib/motion'

// Во время сворачивания сохраняем содержимое, затем освобождаем его.
export function AnimatedCollapse({active,children}:{active:boolean;children:ReactNode}){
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
 return <div className={'animated-collapse'+(active?'':' is-closing')} aria-hidden={active?undefined:true} inert={!active}><div className="animated-collapse-content">{active?children:previous.current}</div></div>
}
