import type { ReactNode } from 'react'

export function PageHeading({title,subtitle,action}:{title:string;subtitle?:string;action?:ReactNode}){return <div className="page-heading"><div><div className="eyebrow">DEFITRACKER / WORKSPACE</div><h1>{title}</h1>{subtitle&&<p className="muted">{subtitle}</p>}</div>{action}</div>}
