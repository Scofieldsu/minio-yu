import { useState } from 'react'
import { useTranslation } from 'react-i18next'
import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import { Dialog, DialogContent, DialogHeader, DialogTitle, DialogFooter } from '@/components/ui/dialog'
import { CheckList } from '@/components/CheckList'
import { listUsers, listPolicies, createGroup, attachPolicy } from '@/api/yu-api'
import { errMsg } from '@/lib/errors'
import { toast } from 'sonner'

export function CreateGroupDialog({ open, onClose }: { open: boolean; onClose: () => void }) {
  const { t } = useTranslation()
  const qc = useQueryClient()
  const [name, setName] = useState('')
  const [members, setMembers] = useState<string[]>([])
  const [policies, setPolicies] = useState<string[]>([])

  const users = useQuery({
    queryKey: ['users'],
    queryFn: () => listUsers().then((r) => Object.keys(r.data ?? {})),
    enabled: open,
  })
  const pols = useQuery({
    queryKey: ['policies'],
    queryFn: listPolicies,
    enabled: open,
  })

  const reset = () => {
    setName('')
    setMembers([])
    setPolicies([])
  }

  const mut = useMutation({
    mutationFn: async () => {
      await createGroup(name.trim(), members)
      if (policies.length) await attachPolicy(policies, { group: name.trim() })
    },
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: ['groups'] })
      toast.success(t('groups.created'))
      reset()
      onClose()
    },
    onError: (err) => toast.error(errMsg(err)),
  })

  return (
    <Dialog open={open} onOpenChange={(o) => !o && onClose()}>
      <DialogContent className="max-w-lg">
        <DialogHeader>
          <DialogTitle>{t('groups.create')}</DialogTitle>
        </DialogHeader>
        <div className="space-y-4 py-2">
          <div className="space-y-1">
            <Label>{t('groups.name')}</Label>
            <Input value={name} onChange={(e) => setName(e.target.value)} />
          </div>
          <div className="space-y-1">
            <Label>{t('groups.members')}</Label>
            <CheckList options={users.data ?? []} selected={members} onChange={setMembers} />
          </div>
          <div className="space-y-1">
            <Label>{t('groups.policy')}</Label>
            <CheckList
              options={(pols.data ?? []).map((p) => p.name)}
              selected={policies}
              onChange={setPolicies}
            />
          </div>
        </div>
        <DialogFooter>
          <Button variant="outline" onClick={onClose}>
            {t('common.cancel')}
          </Button>
          <Button onClick={() => mut.mutate()} disabled={!name.trim() || mut.isPending}>
            {t('common.create')}
          </Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  )
}
