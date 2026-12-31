import type {MeetingLocationType} from '../../types'

const labels:Record<MeetingLocationType,string>={'':'',place:'Место',call:'Звонок',video:'Видеоконференция'}
export function MeetingLocation({meeting}:{meeting:{location_type:MeetingLocationType;location_details:string}}){
 if(!meeting.location_type)return null
 const details=meeting.location_details
 let link=false
 try{const u=new URL(details);link=u.protocol==='https:'||u.protocol==='http:'}catch{/* Текстовое место проведения. */}
 return <div className="meeting-location"><b>Где: {labels[meeting.location_type]}</b>{details&&(link?<a href={details} target="_blank" rel="noopener noreferrer">{details}</a>:<span>{details}</span>)}</div>
}
