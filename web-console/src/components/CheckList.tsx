import { useState } from 'react'
import { useTranslation } from 'react-i18next'
import { Input } from '@/components/ui/input'

interface CheckListProps {
  options: string[]
  selected: string[]
  onChange: (next: string[]) => void
  emptyText?: string
}

// 带搜索的多选列表，用于选择用户 / 策略
export function CheckList({ options, selected, onChange, emptyText }: CheckListProps) {
  const { t } = useTranslation()
  const [q, setQ] = useState('')
  const shown = options.filter((o) => o.toLowerCase().includes(q.toLowerCase()))

  const toggle = (o: string) =>
    onChange(selected.includes(o) ? selected.filter((s) => s !== o) : [...selected, o])

  return (
    <div className="space-y-2">
      <Input placeholder={t('common.search')} value={q} onChange={(e) => setQ(e.target.value)} />
      <div className="max-h-56 overflow-y-auto rounded-md border border-input">
        {shown.length === 0 ? (
          <p className="p-3 text-sm text-muted-foreground">{emptyText ?? t('common.noResults')}</p>
        ) : (
          shown.map((o) => (
            <label
              key={o}
              className="flex cursor-pointer items-center gap-2 px-3 py-2 text-sm hover:bg-muted"
            >
              <input type="checkbox" checked={selected.includes(o)} onChange={() => toggle(o)} />
              <span className="font-id">{o}</span>
            </label>
          ))
        )}
      </div>
      <p className="text-xs text-muted-foreground">
        {t('common.selectedCount', { count: selected.length })}
      </p>
    </div>
  )
}
