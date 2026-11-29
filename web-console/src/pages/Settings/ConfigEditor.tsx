import { useState } from 'react'
import { useTranslation } from 'react-i18next'
import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import { Badge } from '@/components/ui/badge'
import { ConfirmDialog } from '@/components/ConfirmDialog'
import { getConfigSubsys, setConfigSubsys, resetConfigSubsys } from '@/api/yu-api'
import { errMsg } from '@/lib/errors'
import { toast } from 'sonner'
import type { ConfigSubsys } from '@/api/types'

type KVEntry = { key: string; value: string; envOverride?: { name: string; value: string } }

export function ConfigEditor({ subSys }: { subSys: string }) {
  const { t } = useTranslation()
  const { data, isLoading, error } = useQuery({
    queryKey: ['config', subSys],
    queryFn: () => getConfigSubsys(subSys),
  })

  if (isLoading) return <div>{t('common.loading')}</div>
  if (error) return <p className="text-sm text-destructive">{errMsg(error)}</p>
  if (!data) return null

  const targets = data.targets?.length ? data.targets : [{ subSystem: subSys, kv: [] }]
  return (
    <div className="space-y-6">
      <div>
        <h2 className="font-id text-lg font-semibold">{subSys}</h2>
        {data.help.description && <p className="text-sm text-muted-foreground">{data.help.description}</p>}
      </div>
      {targets.map((tg) => (
        <TargetForm key={tg.target ?? '_'} data={data} target={tg.target} kv={tg.kv as KVEntry[]} />
      ))}
    </div>
  )
}

function TargetForm({ data, target, kv }: { data: ConfigSubsys; target?: string; kv: KVEntry[] }) {
  const { t } = useTranslation()
  const qc = useQueryClient()
  const current = Object.fromEntries(kv.map((e) => [e.key, e.value]))
  const envMap = Object.fromEntries(kv.filter((e) => e.envOverride).map((e) => [e.key, e.envOverride!]))
  const [values, setValues] = useState<Record<string, string>>(current)
  const [resetOpen, setResetOpen] = useState(false)

  const changed = Object.fromEntries(
    Object.entries(values).filter(([k, v]) => (current[k] ?? '') !== v),
  )

  const onDone = (r: { restart: boolean }) => {
    qc.invalidateQueries({ queryKey: ['config', data.subSys] })
    if (r.restart) toast.warning(t('settings.restartRequired'))
    else toast.success(t('settings.applied'))
  }

  const saveMut = useMutation({
    mutationFn: () => setConfigSubsys(data.subSys, changed, target),
    onSuccess: onDone,
    onError: (err) => toast.error(errMsg(err)),
  })
  const resetMut = useMutation({
    mutationFn: () => resetConfigSubsys(data.subSys, target),
    onSuccess: (r) => {
      setResetOpen(false)
      onDone(r)
    },
    onError: (err) => toast.error(errMsg(err)),
  })

  return (
    <section className="rounded-lg border p-4 space-y-4">
      {target && (
        <p className="text-sm">
          {t('settings.target')}: <span className="font-id font-medium">{target}</span>
        </p>
      )}
      {data.help.keysHelp.map((h) => {
        const env = envMap[h.key]
        const sensitive = h.type === 'sensitive'
        return (
          <div key={h.key} className="space-y-1">
            <div className="flex items-center gap-2">
              <Label className="font-id">{h.key}</Label>
              {!h.optional && <Badge variant="outline">{t('settings.required')}</Badge>}
              {env && <Badge variant="secondary">{t('settings.envOverride', { name: env.name })}</Badge>}
            </div>
            <Input
              type={sensitive ? 'password' : 'text'}
              placeholder={h.type}
              value={env ? env.value : values[h.key] ?? ''}
              disabled={!!env}
              onChange={(e) => setValues({ ...values, [h.key]: e.target.value })}
            />
            {h.description && <p className="text-xs text-muted-foreground">{h.description}</p>}
          </div>
        )
      })}
      <div className="flex justify-end gap-2">
        <Button variant="outline" onClick={() => setResetOpen(true)}>
          {t('settings.reset')}
        </Button>
        <Button onClick={() => saveMut.mutate()} disabled={!Object.keys(changed).length || saveMut.isPending}>
          {t('settings.apply')}
        </Button>
      </div>
      <ConfirmDialog
        open={resetOpen}
        title={t('settings.reset')}
        message={t('settings.resetConfirm', { name: data.subSys + (target ? ':' + target : '') })}
        pending={resetMut.isPending}
        onConfirm={() => resetMut.mutate()}
        onClose={() => setResetOpen(false)}
      />
    </section>
  )
}
