import { useState } from 'react'
import { isPreviewableAttachment, openAttachmentBlob } from '../lib/attachments'
import { FileText, Paperclip, X, ChevronDown, ChevronUp } from 'lucide-react'

export interface FileAttachment {
  id: string
  name: string
  media_type: string
  size_bytes: number
}

interface FileAttachmentListProps {
  items?: FileAttachment[]
  selectedFiles?: File[]
  onOpen?: (item: FileAttachment) => void
  onRemove?: (item: FileAttachment) => void
  onAdd?: (files: File[]) => void
  onRemoveSelected?: (index: number) => void
  addLabel?: string
  maxVisible?: number
}

function formatSize(bytes: number): string {
  if (bytes < 1024) return bytes + ' Б'
  if (bytes < 1024 * 1024) return (bytes / 1024).toLocaleString('ru-RU', { maximumFractionDigits: 1 }) + ' КБ'
  return (bytes / (1024 * 1024)).toLocaleString('ru-RU', { maximumFractionDigits: 1 }) + ' МБ'
}

function previewSelectedFile(file: File) {
  const popup = isPreviewableAttachment(file.type) ? window.open('about:blank', '_blank') : null
  openAttachmentBlob(file, file.name, file.type, popup)
}

export function FileAttachmentList({
  items = [],
  selectedFiles = [],
  onOpen,
  onRemove,
  onAdd,
  onRemoveSelected,
  addLabel = 'Добавить файлы',
  maxVisible = 4,
}: FileAttachmentListProps) {
  const [expanded, setExpanded] = useState(false)
  const [duplicateNotice, setDuplicateNotice] = useState(false)
  const visibleItems = expanded ? items : items.slice(0, maxVisible)
  const selectedLimit = expanded ? selectedFiles.length : Math.max(0, maxVisible - visibleItems.length)
  const visibleSelectedFiles = selectedFiles.slice(0, selectedLimit)
  const hiddenCount = items.length + selectedFiles.length - visibleItems.length - visibleSelectedFiles.length

  return <div className="file-attachment-manager">
    {visibleItems.map(item => <div className="file-attachment-row" key={item.id}>
      <button type="button" className="file-attachment-open" disabled={!onOpen} onClick={() => onOpen?.(item)} title="Открыть файл">
        <FileText size={15}/>
        <span><b>{item.name}</b><small>{formatSize(item.size_bytes)}</small></span>
      </button>
      {onRemove && <button type="button" className="file-attachment-remove" onClick={() => onRemove(item)} title="Удалить файл" aria-label={'Удалить файл ' + item.name}><X size={14}/></button>}
    </div>)}
    {visibleSelectedFiles.map((file, index) => <div className="file-attachment-row is-selected" key={file.name + '-' + file.size + '-' + index}>
      <button type="button" className="file-attachment-open" onClick={() => previewSelectedFile(file)} title="Предпросмотр выбранного файла">
        <FileText size={15}/>
        <span><b>{file.name}</b><small>{formatSize(file.size)}</small></span>
      </button>
      {onRemoveSelected && <button type="button" className="file-attachment-remove" onClick={() => onRemoveSelected(index)} title="Убрать выбранный файл" aria-label={'Убрать файл ' + file.name}><X size={14}/></button>}
    </div>)}
    {hiddenCount > 0 && <button type="button" className="file-attachment-overflow" onClick={() => setExpanded(true)}><span>+{hiddenCount} файлов</span><ChevronDown size={13}/></button>}
    {expanded && hiddenCount === 0 && items.length + selectedFiles.length > maxVisible && <button type="button" className="file-attachment-overflow" onClick={() => setExpanded(false)}><span>Свернуть список</span><ChevronUp size={13}/></button>}
    {items.length === 0 && selectedFiles.length === 0 && !onAdd && <span className="muted">Файлы не прикреплены.</span>}
    {duplicateNotice && <p className="form-error file-attachment-duplicate" role="status">Файл уже приложен.</p>}
    {onAdd && <label className="file-attachment-add"><Paperclip size={14}/><span>{addLabel}</span><input type="file" multiple onChange={event => {
      const input = event.currentTarget
      const files = Array.from(input.files ?? [])
      input.value = ''
      const existing = new Set([...items.map(item => item.name + ':' + item.size_bytes), ...selectedFiles.map(file => file.name + ':' + file.size)])
      const accepted: File[] = []
      let duplicate = false
      for (const file of files) {
        const key = file.name + ':' + file.size
        if (existing.has(key)) { duplicate = true; continue }
        existing.add(key); accepted.push(file)
      }
      setDuplicateNotice(duplicate)
      if (duplicate) window.dispatchEvent(new CustomEvent('defitracker:toast',{detail:{message:'Файл уже приложен.'}}))
      if (accepted.length) onAdd(accepted)
    }}/></label>}
  </div>
}
