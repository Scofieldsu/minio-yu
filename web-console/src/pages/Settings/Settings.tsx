import { useState } from 'react'
import { useTranslation } from 'react-i18next'
import { useQuery } from '@tanstack/react-query'
import { PageHeader } from '@/components/PageHeader'
import { listConfigSubsystems } from '@/api/yu-api'
import { ConfigEditor } from './ConfigEditor'

// 常用子系统，按顺序展示
const ORDERED_SUBSYS = [
  'region',
  'site',
  'storage_class',
  'compression',
  'scanner',
  'api',
  'heal',
  'audit_webhook',
  'audit_kafka',
  'logger_webhook',
  'logger_kafka',
]

export function Settings() {
  const { t } = useTranslation()
  const [selected, setSelected] = useState('region')

  const { data: subsystems, isLoading } = useQuery({
    queryKey: ['config-subsystems'],
    queryFn: listConfigSubsystems,
  })

  if (isLoading) return <div>{t('common.loading')}</div>

  // 优先显示常用子系统，其余按字母排序
  const ordered = ORDERED_SUBSYS.filter((k) => subsystems?.some((s) => s.key === k))
  const rest = (subsystems ?? []).filter((s) => !ORDERED_SUBSYS.includes(s.key)).map((s) => s.key).sort()
  const all = [...ordered, ...rest]

  return (
    <div>
      <PageHeader title={t('settings.title')} />
      <div className="flex gap-4">
        <aside className="w-56 shrink-0 space-y-1">
          <p className="mb-2 text-xs font-medium uppercase text-muted-foreground">{t('settings.subsystem')}</p>
          {all.map((k) => {
            const active = k === selected
            return (
              <button
                key={k}
                className={`block w-full rounded-md px-3 py-2 text-left text-sm transition-colors ${
                  active ? 'bg-primary/10 text-primary font-medium' : 'text-foreground hover:bg-muted'
                }`}
                onClick={() => setSelected(k)}
              >
                {k}
              </button>
            )
          })}
        </aside>
        <main className="flex-1 min-w-0">
          <ConfigEditor key={selected} subSys={selected} />
        </main>
      </div>
    </div>
  )
}
