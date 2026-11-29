import { useState } from 'react'
import { useTranslation } from 'react-i18next'
import { useMutation, useQueryClient } from '@tanstack/react-query'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import { Dialog, DialogContent, DialogHeader, DialogTitle, DialogFooter } from '@/components/ui/dialog'
import { savePolicy } from '@/api/yu-api'
import { errMsg } from '@/lib/errors'
import { formatPolicy, POLICY_TEMPLATES, renderTemplate } from './templates'
import { toast } from 'sonner'
import type { PolicyInfo } from '@/api/types'

const EMPTY_DOC = { Version: '2012-10-17', Statement: [] }

export function SavePolicyDialog({
  mode,
  policy,
  onClose,
}: {
  mode: 'create' | 'edit'
  policy?: PolicyInfo
  onClose: () => void
}) {
  const { t } = useTranslation()
  const qc = useQueryClient()
  const [name, setName] = useState(policy?.name ?? '')
  const [doc, setDoc] = useState(formatPolicy(policy?.policy ?? EMPTY_DOC))
  const [bucket, setBucket] = useState('')

  let jsonError = ''
  try {
    JSON.parse(doc)
  } catch (e) {
    jsonError = (e as Error).message
  }

  const mut = useMutation({
    mutationFn: () => savePolicy(name.trim(), JSON.parse(doc), mode === 'create'),
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: ['policies'] })
      toast.success(mode === 'create' ? t('policies.created') : t('common.save'))
      onClose()
    },
    onError: (err) => toast.error(errMsg(err)),
  })

  return (
    <Dialog open onOpenChange={(o) => !o && onClose()}>
      <DialogContent className="max-w-3xl max-h-[90vh] overflow-y-auto">
        <DialogHeader>
          <DialogTitle>{mode === 'create' ? t('policies.create') : t('policies.edit')}</DialogTitle>
        </DialogHeader>
        <div className="space-y-4 py-2">
          <div className="space-y-1">
            <Label>{t('policies.name')}</Label>
            <Input value={name} onChange={(e) => setName(e.target.value)} disabled={mode === 'edit'} />
          </div>
          <div className="flex items-end gap-2">
            <div className="flex-1 space-y-1">
              <Label>{t('policies.templateBucket')}</Label>
              <Input placeholder="my-bucket" value={bucket} onChange={(e) => setBucket(e.target.value)} />
            </div>
            <select
              className="h-9 rounded-md border border-input bg-transparent px-2 text-sm"
              value=""
              onChange={(e) => e.target.value && setDoc(renderTemplate(e.target.value, bucket.trim()))}
            >
              <option value="">{t('policies.fromTemplate')}</option>
              {Object.keys(POLICY_TEMPLATES).map((k) => (
                <option key={k} value={k}>
                  {t(`policies.tpl.${k}`)}
                </option>
              ))}
            </select>
          </div>
          <div className="space-y-1">
            <Label>{t('policies.document')}</Label>
            <textarea
              className="h-80 w-full rounded-md border border-input bg-transparent p-3 font-mono text-xs"
              spellCheck={false}
              value={doc}
              onChange={(e) => setDoc(e.target.value)}
            />
            {jsonError && (
              <p className="text-xs text-destructive">
                {t('policies.invalidJson')}: {jsonError}
              </p>
            )}
          </div>
        </div>
        <DialogFooter>
          <Button variant="outline" onClick={onClose}>
            {t('common.cancel')}
          </Button>
          <Button onClick={() => mut.mutate()} disabled={!name.trim() || !!jsonError || mut.isPending}>
            {mode === 'create' ? t('common.create') : t('common.save')}
          </Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  )
}
