import { FileText, Paperclip, X } from 'lucide-react'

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
}

function formatSize(bytes: number): string {
  if (bytes < 1024) return bytes + ' Б'
  if (bytes < 1024 * 1024) return (bytes / 1024).toLocaleString('ru-RU', { maximumFractionDigits: 1 }) + ' КБ'
  return (bytes / (1024 * 1024)).toLocaleString('ru-RU', { maximumFractionDigits: 1 }) + ' МБ'
}

export function FileAttachmentList({
  items = [],
  selectedFiles = [],
  onOpen,
  onRemove,
  onAdd,
  onRemoveSelected,
  addLabel = 'Добавить файлы',
}: FileAttachmentListProps) {
  return <div className="file-attachment-manager">
    {items.map(item => <div className="file-attachment-row" key={item.id}>
      <button type="button" className="file-attachment-open" disabled={!onOpen} onClick={() => onOpen?.(item)} title="Открыть файл">
        <FileText size={15}/>
        <span><b>{item.name}</b><small>{formatSize(item.size_bytes)}</small></span>
      </button>
      {onRemove && <button type="button" className="file-attachment-remove" onClick={() => onRemove(item)} title="Удалить файл" aria-label={'Удалить файл ' + item.name}><X size={14}/></button>}
    </div>)}
    {selectedFiles.map((file, index) => <div className="file-attachment-row is-selected" key={file.name + '-' + file.size + '-' + index}>
      <span className="file-attachment-open"><FileText size={15}/><span><b>{file.name}</b><small>{formatSize(file.size)}</small></span></span>
      {onRemoveSelected && <button type="button" className="file-attachment-remove" onClick={() => onRemoveSelected(index)} title="Убрать выбранный файл" aria-label={'Убрать файл ' + file.name}><X size={14}/></button>}
    </div>)}
    {items.length === 0 && selectedFiles.length === 0 && !onAdd && <span className="muted">Файлы не прикреплены.</span>}
    {onAdd && <label className="file-attachment-add"><Paperclip size={14}/><span>{addLabel}</span><input type="file" multiple onChange={event => {
      const input = event.currentTarget
      const files = Array.from(input.files ?? [])
      input.value = ''
      if (files.length) onAdd(files)
    }}/></label>}
  </div>
}
