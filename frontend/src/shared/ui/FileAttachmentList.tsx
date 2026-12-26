import { useState } from 'react'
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
  const url = URL.createObjectURL(file)
  const previewable = file.type.startsWith('image/') && file.type !== 'image/svg+xml'
    || file.type === 'application/pdf'
  const opened = previewable ? window.open(url, '_blank') : null
  if (opened) {
    opened.opener = null
  } else {
    const link = document.createElement('a')
    link.href = url
    link.download = file.name
    link.rel = 'noopener'
    document.body.appendChild(link)
    link.click()
    link.remove()
  }
  window.setTimeout(() => URL.revokeObjectURL(url), 60_000)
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
    {onAdd && <label className="file-attachment-add"><Paperclip size={14}/><span>{addLabel}</span><input type="file" multiple onChange={event => {
      const input = event.currentTarget
      const files = Array.from(input.files ?? [])
      input.value = ''
      if (files.length) onAdd(files)
    }}/></label>}
  </div>
}
