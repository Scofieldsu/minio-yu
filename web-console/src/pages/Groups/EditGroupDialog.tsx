import { useState } from 'react'
import { useTranslation } from 'react-i18next'
import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query'
import { Button } from '@/components/ui/button'
import { Label } from '@/components/ui/label'
import { Dialog, DialogContent, DialogHeader, DialogTitle, DialogFooter } from '@/components/ui/dialog'
import { CheckList } from '@/components/CheckList'
import {
  listUsers,
  listPolicies,
  updateGroupMembers,
  setGroupStatus,
  attachPolicy,
  detachPolicy,
} from '@/api/yu-api'
import { errMsg, splitPolicies } from '@/lib/errors'
import { toast } from 'sonner'
import type { GroupInfo } from '@/api/types'

const diff = (a: string[], b: string[]) => a.filter((x) => !b.includes(x))

export function EditGroupDialog({ group, onClose }: { group: GroupInfo; onClose: () => void }) {
  const { t } = useTranslation()
  const qc = useQueryClient()
  const origMembers = group.members ?? []
  const origPolicies = splitPolicies(group.policy)
  const [members, setMembers] = useState<string[]>(origMembers)
  const [policies, setPolicies] = useState<string[]>(origPolicies)
  const [enabled, setEnabled] = useState(group.status !== 'disabled')

  const users = useQuery({
    queryKey: ['users'],
    queryFn: () => listUsers().then((r) => Object.keys(r.data ?? {})),
  })
  const pols = useQuery({ queryKey: ['policies'], queryFn: listPolicies })

  const mut = useMutation({
    mutationFn: async () => {
      const add = diff(members, origMembers)
      const remove = diff(origMembers, members)
      if (add.length) await updateGroupMembers(group.name, add, false)
      if (remove.length) await updateGroupMembers(group.name, remove, true)

      const attach = diff(policies, origPolicies)
      const detach = diff(origPolicies, policies)
      if (attach.length) await attachPolicy(attach, { group: group.name })
      if (detach.length) await detachPolicy(detach, { group: group.name })

      if (enabled !== (group.status !== 'disabled')) {
        await setGroupStatus(group.name, enabled ? 'enabled' : 'disabled')
      }
    },
    onSuccess: () => {
      toast.success(t('common.save'))
      onClose()
    },
    onError: (err) => toast.error(errMsg(err)),
    // 部分步骤失败时也刷新，避免显示过期数据
    onSettled: () => qc.invalidateQueries({ queryKey: ['groups'] }),
  })

  return (
    <Dialog open onOpenChange={(o) => !o && onClose()}>
      <DialogContent className="max-w-lg">
        <DialogHeader>
          <DialogTitle>
            {t('groups.edit')}: <span className="font-id">{group.name}</span>
          </DialogTitle>
        </DialogHeader>
        <div className="space-y-4 py-2">
          <label className="flex items-center gap-2 text-sm">
            <input type="checkbox" checked={enabled} onChange={(e) => setEnabled(e.target.checked)} />
            {t('groups.enabled')}
          </label>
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
          <Button onClick={() => mut.mutate()} disabled={mut.isPending}>
            {t('common.save')}
          </Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  )
}
