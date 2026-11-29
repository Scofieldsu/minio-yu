import { useState } from 'react'
import { useTranslation } from 'react-i18next'
import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query'
import { KeyRound, Plus, Trash2, MoreVertical } from 'lucide-react'
import { PageHeader } from '@/components/PageHeader'
import { EmptyState } from '@/components/EmptyState'
import { Button } from '@/components/ui/button'
import { Badge } from '@/components/ui/badge'
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table'
import { DropdownMenu, DropdownMenuContent, DropdownMenuItem, DropdownMenuSeparator, DropdownMenuTrigger } from '@/components/ui/dropdown-menu'
import { ConfirmDialog } from '@/components/ConfirmDialog'
import { CreateAccessKeyDialog } from './CreateAccessKeyDialog'
import { listUsers, listAccessKeys, updateAccessKey, deleteAccessKey } from '@/api/yu-api'
import { errMsg } from '@/lib/errors'
import { toast } from 'sonner'

export function AccessKeys() {
  const { t } = useTranslation()
  const qc = useQueryClient()
  const [user, setUser] = useState('')
  const [createOpen, setCreateOpen] = useState(false)
  const [deleteTarget, setDeleteTarget] = useState<string | null>(null)

  const users = useQuery({
    queryKey: ['users'],
    queryFn: () => listUsers().then((r) => Object.keys(r.data ?? {})),
  })
  const { data: keys, isLoading } = useQuery({
    queryKey: ['access-keys', user],
    queryFn: () => listAccessKeys(user || undefined),
  })

  const invalidate = () => qc.invalidateQueries({ queryKey: ['access-keys'] })

  const statusMut = useMutation({
    mutationFn: ({ key, on }: { key: string; on: boolean }) =>
      updateAccessKey(key, { newStatus: on ? 'on' : 'off' }),
    onSuccess: () => {
      invalidate()
      toast.success(t('common.save'))
    },
    onError: (err) => toast.error(errMsg(err)),
  })

  const deleteMut = useMutation({
    mutationFn: deleteAccessKey,
    onSuccess: () => {
      invalidate()
      toast.success(t('common.delete'))
      setDeleteTarget(null)
    },
    onError: (err) => toast.error(errMsg(err)),
  })

  return (
    <div>
      <PageHeader
        title={t('accessKeys.title')}
        action={
          <Button onClick={() => setCreateOpen(true)}>
            <Plus className="w-4 h-4" />
            {t('accessKeys.create')}
          </Button>
        }
      />

      <div className="mb-4 flex items-center gap-2 text-sm">
        <span className="text-muted-foreground">{t('accessKeys.filterUser')}</span>
        <select
          className="h-9 rounded-md border border-input bg-transparent px-2"
          value={user}
          onChange={(e) => setUser(e.target.value)}
        >
          <option value="">{t('accessKeys.currentUser')}</option>
          {(users.data ?? []).map((u) => (
            <option key={u} value={u}>
              {u}
            </option>
          ))}
        </select>
      </div>

      {isLoading ? (
        <div>{t('common.loading')}</div>
      ) : !keys?.length ? (
        <EmptyState icon={KeyRound} title={t('accessKeys.empty')} />
      ) : (
        <Table>
          <TableHeader>
            <TableRow>
              <TableHead>{t('accessKeys.accessKey')}</TableHead>
              <TableHead>{t('accessKeys.name')}</TableHead>
              <TableHead>{t('accessKeys.parentUser')}</TableHead>
              <TableHead>{t('accessKeys.status')}</TableHead>
              <TableHead>{t('accessKeys.expiration')}</TableHead>
              <TableHead className="w-12"></TableHead>
            </TableRow>
          </TableHeader>
          <TableBody>
            {keys.map((k) => {
              const on = k.accountStatus === 'on'
              const exp = k.expiration ? new Date(k.expiration) : null
              // madmin 用 1970 年的哨兵值表示永不过期
              const hasExp = exp && exp.getFullYear() > 1970
              return (
                <TableRow key={k.accessKey}>
                  <TableCell className="font-id font-medium">{k.accessKey}</TableCell>
                  <TableCell>{k.name || '-'}</TableCell>
                  <TableCell className="font-id">{k.parentUser}</TableCell>
                  <TableCell>
                    <Badge variant={on ? 'default' : 'secondary'}>
                      {on ? t('users.enabled') : t('users.disabled')}
                    </Badge>
                  </TableCell>
                  <TableCell>{hasExp ? exp!.toLocaleString() : t('accessKeys.never')}</TableCell>
                  <TableCell>
                    <DropdownMenu>
                      <DropdownMenuTrigger asChild>
                        <Button variant="ghost" size="icon">
                          <MoreVertical className="w-4 h-4" />
                        </Button>
                      </DropdownMenuTrigger>
                      <DropdownMenuContent align="end">
                        <DropdownMenuItem onClick={() => statusMut.mutate({ key: k.accessKey, on: !on })}>
                          {on ? t('users.disable') : t('users.enable')}
                        </DropdownMenuItem>
                        <DropdownMenuSeparator />
                        <DropdownMenuItem onClick={() => setDeleteTarget(k.accessKey)}>
                          <Trash2 className="w-4 h-4" />
                          {t('common.delete')}
                        </DropdownMenuItem>
                      </DropdownMenuContent>
                    </DropdownMenu>
                  </TableCell>
                </TableRow>
              )
            })}
          </TableBody>
        </Table>
      )}

      {createOpen && (
        <CreateAccessKeyDialog users={users.data ?? []} defaultUser={user} onClose={() => setCreateOpen(false)} />
      )}
      <ConfirmDialog
        open={!!deleteTarget}
        title={t('common.delete')}
        message={t('accessKeys.deleteConfirm', { name: deleteTarget })}
        pending={deleteMut.isPending}
        onConfirm={() => deleteTarget && deleteMut.mutate(deleteTarget)}
        onClose={() => setDeleteTarget(null)}
      />
    </div>
  )
}
