import { useState } from 'react'
import { useTranslation } from 'react-i18next'
import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query'
import { Users as UsersIcon, Plus, UserX, UserCheck, Trash2, MoreVertical } from 'lucide-react'
import { listUsers, createUser, deleteUser, setUserStatus } from '@/api/yu-api'
import { PageHeader } from '@/components/PageHeader'
import { EmptyState } from '@/components/EmptyState'
import { Button } from '@/components/ui/button'
import { Badge } from '@/components/ui/badge'
import { Dialog, DialogContent, DialogHeader, DialogTitle, DialogFooter } from '@/components/ui/dialog'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table'
import { DropdownMenu, DropdownMenuContent, DropdownMenuItem, DropdownMenuSeparator, DropdownMenuTrigger } from '@/components/ui/dropdown-menu'
import { toast } from 'sonner'

export function Users() {
  const { t } = useTranslation()
  const queryClient = useQueryClient()
  const [createOpen, setCreateOpen] = useState(false)
  const [deleteTarget, setDeleteTarget] = useState<string | null>(null)
  const [accessKey, setAccessKey] = useState('')
  const [secretKey, setSecretKey] = useState('')

  const { data: users, isLoading } = useQuery({
    queryKey: ['users'],
    queryFn: () => listUsers().then((res) => Object.entries(res.data).map(([k, v]: any) => ({ accessKey: k, ...v }))),
  })

  const createMutation = useMutation({
    mutationFn: ({ accessKey, secretKey }: any) => createUser(accessKey, secretKey),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['users'] })
      toast.success(t('users.create'))
      setCreateOpen(false)
      setAccessKey('')
      setSecretKey('')
    },
    onError: (err: any) => {
      toast.error(err.response?.data?.error || t('errors.action', { msg: err.message }))
    },
  })

  const deleteMutation = useMutation({
    mutationFn: deleteUser,
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['users'] })
      toast.success(t('common.delete'))
      setDeleteTarget(null)
    },
    onError: (err: any) => {
      toast.error(err.response?.data?.error || t('errors.action', { msg: err.message }))
    },
  })

  const toggleStatus = useMutation({
    mutationFn: ({ accessKey, status }: any) => setUserStatus(accessKey, status),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['users'] })
      toast.success(t('common.save'))
    },
    onError: (err: any) => {
      toast.error(err.response?.data?.error || t('errors.action', { msg: err.message }))
    },
  })

  if (isLoading) return <div>{t('common.loading')}</div>

  return (
    <div>
      <PageHeader
        title={t('users.title')}
        action={
          <Button onClick={() => setCreateOpen(true)}>
            <Plus className="w-4 h-4" />
            {t('users.create')}
          </Button>
        }
      />

      {!users?.length ? (
        <EmptyState icon={UsersIcon} title={t('users.empty')} />
      ) : (
        <Table>
          <TableHeader>
            <TableRow>
              <TableHead>{t('users.accessKey')}</TableHead>
              <TableHead>{t('users.status')}</TableHead>
              <TableHead className="w-12"></TableHead>
            </TableRow>
          </TableHeader>
          <TableBody>
            {users.map((u: any) => (
              <TableRow key={u.accessKey}>
                <TableCell className="font-id font-medium">{u.accessKey}</TableCell>
                <TableCell>
                  <Badge variant={u.status === 'enabled' ? 'default' : 'secondary'}>
                    {t('users.' + u.status)}
                  </Badge>
                </TableCell>
                <TableCell>
                  <DropdownMenu>
                    <DropdownMenuTrigger asChild>
                      <Button variant="ghost" size="icon">
                        <MoreVertical className="w-4 h-4" />
                      </Button>
                    </DropdownMenuTrigger>
                    <DropdownMenuContent align="end">
                      {u.status === 'enabled' ? (
                        <DropdownMenuItem onClick={() => toggleStatus.mutate({ accessKey: u.accessKey, status: 'disabled' })}>
                          <UserX className="w-4 h-4" />
                          {t('users.disable')}
                        </DropdownMenuItem>
                      ) : (
                        <DropdownMenuItem onClick={() => toggleStatus.mutate({ accessKey: u.accessKey, status: 'enabled' })}>
                          <UserCheck className="w-4 h-4" />
                          {t('users.enable')}
                        </DropdownMenuItem>
                      )}
                      <DropdownMenuSeparator />
                      <DropdownMenuItem destructive onClick={() => setDeleteTarget(u.accessKey)}>
                        <Trash2 className="w-4 h-4" />
                        {t('common.delete')}
                      </DropdownMenuItem>
                    </DropdownMenuContent>
                  </DropdownMenu>
                </TableCell>
              </TableRow>
            ))}
          </TableBody>
        </Table>
      )}

      <Dialog open={createOpen} onOpenChange={setCreateOpen}>
        <DialogContent>
          <DialogHeader><DialogTitle>{t('users.create')}</DialogTitle></DialogHeader>
          <div className="py-4 space-y-4">
            <div>
              <Label>{t('users.accessKey')}</Label>
              <Input value={accessKey} onChange={(e) => setAccessKey(e.target.value)} />
            </div>
            <div>
              <Label>{t('users.secretKey')}</Label>
              <Input type="password" value={secretKey} onChange={(e) => setSecretKey(e.target.value)} />
            </div>
          </div>
          <DialogFooter>
            <Button variant="outline" onClick={() => setCreateOpen(false)}>{t('common.cancel')}</Button>
            <Button onClick={() => { if (accessKey.trim() && secretKey.trim()) createMutation.mutate({ accessKey: accessKey.trim(), secretKey: secretKey.trim() }) }} disabled={createMutation.isPending}>
              {t('common.create')}
            </Button>
          </DialogFooter>
        </DialogContent>
      </Dialog>

      <Dialog open={!!deleteTarget} onOpenChange={() => setDeleteTarget(null)}>
        <DialogContent>
          <DialogHeader><DialogTitle>{t('common.delete')}</DialogTitle></DialogHeader>
          <p>{t('users.deleteConfirm', { name: deleteTarget })}</p>
          <DialogFooter>
            <Button variant="outline" onClick={() => setDeleteTarget(null)}>{t('common.cancel')}</Button>
            <Button variant="destructive" onClick={() => { if (deleteTarget) deleteMutation.mutate(deleteTarget) }} disabled={deleteMutation.isPending}>
              {t('common.delete')}
            </Button>
          </DialogFooter>
        </DialogContent>
      </Dialog>
    </div>
  )
}
