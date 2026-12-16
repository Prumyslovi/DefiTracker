import { useQuery } from '@tanstack/react-query'
import { api } from '../../api'
import { STATUS_LABELS, type Task } from '../../types'
import { PageHeading } from '../../shared/ui/PageHeading'

export function ArchivePage({onOpen}:{onOpen:(t:Task)=>void}){const q=useQuery({queryKey:['archive'],queryFn:()=>api.tasks(new URLSearchParams({limit:'100',include_archived:'true'}))});const items=q.data?.items.filter(t=>!!t.archived_at)??[];return <div className="page-stack"><PageHeading title="Архив" subtitle="Архивные задачи не отображаются на общей доске"/><section className="panel">{items.map(t=><button className="user-row archive-row" key={t.id} onClick={()=>onOpen(t)}><Archive size={16}/><div><b>{t.title}</b><small>{t.id.slice(0,8)} · {STATUS_LABELS[t.status]}</small></div></button>)}</section></div>}
