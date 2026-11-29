import { useState } from 'react'
import { useTranslation } from 'react-i18next'
import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query'
import { ShieldCheck, Plus, Trash2, MoreVertical } from 'lucide-react'
import { PageHeader } from '@/components/PageHeader'
import { EmptyState } from '@/components/EmptyState'
import { Button } from '@/components/ui/button'
import { Badge } from '@/components/ui/badge'
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table'
import { DropdownMenu, DropdownMenuContent, DropdownMenuItem, DropdownMenuSeparator, DropdownMenuTrigger } from '@/components/ui/dropdown-menu'
import { ConfirmDialog } from '@/components/ConfirmDialog'
import { CreateGroupDialog } from './CreateGroupDialog'
import { EditGroupDialog } from './EditGroupDialog'
import { listGroups, deleteGroup } from '@/api/yu-api'
import { errMsg } from '@/lib/errors'
import { toast } from 'sonner'
import type { GroupInfo } from '@/api/types'

export function Groups() {
  const { t } = useTranslation()
  const queryClient = useQueryClient()
  const [createOpen, setCreateOpen] = useState(false)
  const [editTarget, setEditTarget] = useState<GroupInfo | null>(null)
  const [deleteTarget, setDeleteTarget] = useState<string | null>(null)

  const { data: groups, isLoading } = useQuery({
    queryKey: ['groups'],
    queryFn: listGroups,
  })

  const deleteMut = useMutation({
    mutationFn: deleteGroup,
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['groups'] })
      toast.success(t('common.delete'))
      setDeleteTarget(null)
    },
    onError: (err) => toast.error(errMsg(err)),
  })

  if (isLoading) return <div>{t('common.loading')}</div>

  return (
    <div>
      <PageHeader
        title={t('groups.title')}
        action={
          <Button onClick={() => setCreateOpen(true)}>
            <Plus className="w-4 h-4" />
            {t('groups.create')}
          </Button>
        }
      />

      {!groups?.length ? (
        <EmptyState icon={ShieldCheck} title={t('groups.empty')} />
      ) : (
        <Table>
          <TableHeader>
            <TableRow>
              <TableHead>{t('groups.name')}</TableHead>
              <TableHead>{t('groups.members')}</TableHead>
              <TableHead>{t('groups.policy')}</TableHead>
              <TableHead className="w-12"></TableHead>
            </TableRow>
          </TableHeader>
          <TableBody>
            {groups.map((g) => (
              <TableRow key={g.name}>
                <TableCell className="font-id font-medium">{g.name}</TableCell>
                <TableCell>
                  <Badge variant="outline">{g.memberCount}</Badge>
                </TableCell>
                <TableCell>{g.policy || '-'}</TableCell>
                <TableCell>
                  <DropdownMenu>
                    <DropdownMenuTrigger asChild>
                      <Button variant="ghost" size="icon">
                        <MoreVertical className="w-4 h-4" />
                      </Button>
                    </DropdownMenuTrigger>
                    <DropdownMenuContent align="end">
                      <DropdownMenuItem onClick={() => setEditTarget(g)}>
                        {t('common.edit')}
                      </DropdownMenuItem>
                      <DropdownMenuSeparator />
                      <DropdownMenuItem onClick={() => setDeleteTarget(g.name)}>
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

      <CreateGroupDialog open={createOpen} onClose={() => setCreateOpen(false)} />
      {editTarget && <EditGroupDialog group={editTarget} onClose={() => setEditTarget(null)} />}
      <ConfirmDialog
        open={!!deleteTarget}
        title={t('common.delete')}
        message={t('groups.deleteConfirm', { name: deleteTarget })}
        pending={deleteMut.isPending}
        onConfirm={() => deleteTarget && deleteMut.mutate(deleteTarget)}
        onClose={() => setDeleteTarget(null)}
      />
    </div>
  )
}
