import { useState } from 'react'
import { useTranslation } from 'react-i18next'
import { useMutation, useQueryClient } from '@tanstack/react-query'
import { Copy } from 'lucide-react'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import { Dialog, DialogContent, DialogHeader, DialogTitle, DialogFooter } from '@/components/ui/dialog'
import { createAccessKey } from '@/api/yu-api'
import { errMsg } from '@/lib/errors'
import { toast } from 'sonner'
import type { CreateAccessKeyResponse } from '@/api/types'

export function CreateAccessKeyDialog({
  users,
  defaultUser,
  onClose,
}: {
  users: string[]
  defaultUser?: string
  onClose: () => void
}) {
  const { t } = useTranslation()
  const qc = useQueryClient()
  const [user, setUser] = useState(defaultUser ?? '')
  const [name, setName] = useState('')
  const [creds, setCreds] = useState<CreateAccessKeyResponse | null>(null)

  const mut = useMutation({
    mutationFn: () => createAccessKey({ targetUser: user || undefined, name: name.trim() || undefined }),
    onSuccess: (r) => {
      qc.invalidateQueries({ queryKey: ['access-keys'] })
      setCreds(r)
    },
    onError: (err) => toast.error(errMsg(err)),
  })

  const copy = (s: string) => {
    navigator.clipboard.writeText(s)
    toast.success(t('accessKeys.copied'))
  }

  if (creds) {
    return (
      <Dialog open onOpenChange={(o) => !o && onClose()}>
        <DialogContent>
          <DialogHeader>
            <DialogTitle>{t('accessKeys.created')}</DialogTitle>
          </DialogHeader>
          <div className="space-y-3 py-2">
            <p className="text-sm text-destructive">{t('accessKeys.saveSecret')}</p>
            <div className="space-y-1">
              <Label>Access Key</Label>
              <div className="flex items-center gap-2">
                <code className="flex-1 rounded border bg-muted p-2 text-sm">{creds.accessKey}</code>
                <Button variant="outline" size="icon" onClick={() => copy(creds.accessKey)}>
                  <Copy className="w-4 h-4" />
                </Button>
              </div>
            </div>
            <div className="space-y-1">
              <Label>Secret Key</Label>
              <div className="flex items-center gap-2">
                <code className="flex-1 rounded border bg-muted p-2 text-xs font-mono break-all">
                  {creds.secretKey}
                </code>
                <Button variant="outline" size="icon" onClick={() => copy(creds.secretKey)}>
                  <Copy className="w-4 h-4" />
                </Button>
              </div>
            </div>
          </div>
          <DialogFooter>
            <Button onClick={onClose}>{t('common.confirm')}</Button>
          </DialogFooter>
        </DialogContent>
      </Dialog>
    )
  }

  return (
    <Dialog open onOpenChange={(o) => !o && onClose()}>
      <DialogContent>
        <DialogHeader>
          <DialogTitle>{t('accessKeys.create')}</DialogTitle>
        </DialogHeader>
        <div className="space-y-4 py-2">
          <div className="space-y-1">
            <Label>{t('accessKeys.user')}</Label>
            <select
              className="h-9 w-full rounded-md border border-input bg-transparent px-2"
              value={user}
              onChange={(e) => setUser(e.target.value)}
            >
              <option value="">{t('accessKeys.currentUser')}</option>
              {users.map((u) => (
                <option key={u} value={u}>
                  {u}
                </option>
              ))}
            </select>
          </div>
          <div className="space-y-1">
            <Label>{t('accessKeys.name')}</Label>
            <Input placeholder={t('accessKeys.namePlaceholder')} value={name} onChange={(e) => setName(e.target.value)} />
          </div>
        </div>
        <DialogFooter>
          <Button variant="outline" onClick={onClose}>
            {t('common.cancel')}
          </Button>
          <Button onClick={() => mut.mutate()} disabled={mut.isPending}>
            {t('common.create')}
          </Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  )
}
