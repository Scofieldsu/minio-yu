import { useState } from 'react'
import { useTranslation } from 'react-i18next'
import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query'
import { Button } from '@/components/ui/button'
import { Label } from '@/components/ui/label'
import { Dialog, DialogContent, DialogHeader, DialogTitle, DialogFooter } from '@/components/ui/dialog'
import { CheckList } from '@/components/CheckList'
import { listUsers, listGroups, attachPolicy } from '@/api/yu-api'
import { errMsg } from '@/lib/errors'
import { toast } from 'sonner'

export function AttachPolicyDialog({ policyName, onClose }: { policyName: string; onClose: () => void }) {
  const { t } = useTranslation()
  const qc = useQueryClient()
  const [targetType, setTargetType] = useState<'user' | 'group'>('user')
  const [selected, setSelected] = useState<string[]>([])

  const users = useQuery({
    queryKey: ['users'],
    queryFn: () => listUsers().then((r) => Object.keys(r.data ?? {})),
    enabled: targetType === 'user',
  })
  const groups = useQuery({
    queryKey: ['groups'],
    queryFn: () => listGroups().then((gs) => gs.map((g) => g.name)),
    enabled: targetType === 'group',
  })

  const mut = useMutation({
    mutationFn: async () => {
      for (const name of selected) {
        await attachPolicy([policyName], targetType === 'user' ? { user: name } : { group: name })
      }
    },
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: ['users'] })
      qc.invalidateQueries({ queryKey: ['groups'] })
      toast.success(t('policies.attached'))
      onClose()
    },
    onError: (err) => toast.error(errMsg(err)),
  })

  const options = targetType === 'user' ? users.data ?? [] : groups.data ?? []

  return (
    <Dialog open onOpenChange={(o) => !o && onClose()}>
      <DialogContent className="max-w-lg">
        <DialogHeader>
          <DialogTitle>
            {t('policies.attach')}: <span className="font-id">{policyName}</span>
          </DialogTitle>
        </DialogHeader>
        <div className="space-y-4 py-2">
          <div className="flex gap-4">
            <label className="flex items-center gap-2 text-sm">
              <input
                type="radio"
                checked={targetType === 'user'}
                onChange={() => {
                  setTargetType('user')
                  setSelected([])
                }}
              />
              {t('policies.user')}
            </label>
            <label className="flex items-center gap-2 text-sm">
              <input
                type="radio"
                checked={targetType === 'group'}
                onChange={() => {
                  setTargetType('group')
                  setSelected([])
                }}
              />
              {t('policies.group')}
            </label>
          </div>
          <div className="space-y-1">
            <Label>{t('policies.target')}</Label>
            <CheckList options={options} selected={selected} onChange={setSelected} />
          </div>
        </div>
        <DialogFooter>
          <Button variant="outline" onClick={onClose}>
            {t('common.cancel')}
          </Button>
          <Button onClick={() => mut.mutate()} disabled={!selected.length || mut.isPending}>
            {t('policies.attach')}
          </Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  )
}
