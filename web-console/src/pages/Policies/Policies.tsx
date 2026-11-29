import { useState } from 'react'
import { useTranslation } from 'react-i18next'
import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query'
import { ScrollText, Plus, Trash2, MoreVertical } from 'lucide-react'
import { PageHeader } from '@/components/PageHeader'
import { EmptyState } from '@/components/EmptyState'
import { Button } from '@/components/ui/button'
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table'
import { DropdownMenu, DropdownMenuContent, DropdownMenuItem, DropdownMenuSeparator, DropdownMenuTrigger } from '@/components/ui/dropdown-menu'
import { ConfirmDialog } from '@/components/ConfirmDialog'
import { SavePolicyDialog } from './SavePolicyDialog'
import { AttachPolicyDialog } from './AttachPolicyDialog'
import { listPolicies, deletePolicy } from '@/api/yu-api'
import { errMsg } from '@/lib/errors'
import { toast } from 'sonner'
import type { PolicyInfo } from '@/api/types'

const BUILTIN = ['readonly', 'readwrite', 'writeonly', 'consoleAdmin', 'diagnostics']

export function Policies() {
  const { t } = useTranslation()
  const qc = useQueryClient()
  const [createOpen, setCreateOpen] = useState(false)
  const [editTarget, setEditTarget] = useState<PolicyInfo | null>(null)
  const [attachTarget, setAttachTarget] = useState<string | null>(null)
  const [deleteTarget, setDeleteTarget] = useState<string | null>(null)

  const { data: policies, isLoading } = useQuery({ queryKey: ['policies'], queryFn: listPolicies })

  const deleteMut = useMutation({
    mutationFn: deletePolicy,
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: ['policies'] })
      toast.success(t('common.delete'))
      setDeleteTarget(null)
    },
    onError: (err) => toast.error(errMsg(err)),
  })

  if (isLoading) return <div>{t('common.loading')}</div>

  return (
    <div>
      <PageHeader
        title={t('policies.title')}
        action={
          <Button onClick={() => setCreateOpen(true)}>
            <Plus className="w-4 h-4" />
            {t('policies.create')}
          </Button>
        }
      />

      {!policies?.length ? (
        <EmptyState icon={ScrollText} title={t('policies.empty')} />
      ) : (
        <Table>
          <TableHeader>
            <TableRow>
              <TableHead>{t('policies.name')}</TableHead>
              <TableHead>{t('policies.type')}</TableHead>
              <TableHead className="w-12"></TableHead>
            </TableRow>
          </TableHeader>
          <TableBody>
            {policies.map((p) => (
              <TableRow key={p.name}>
                <TableCell className="font-id font-medium">{p.name}</TableCell>
                <TableCell>{BUILTIN.includes(p.name) ? t('policies.builtin') : t('policies.custom')}</TableCell>
                <TableCell>
                  <DropdownMenu>
                    <DropdownMenuTrigger asChild>
                      <Button variant="ghost" size="icon">
                        <MoreVertical className="w-4 h-4" />
                      </Button>
                    </DropdownMenuTrigger>
                    <DropdownMenuContent align="end">
                      {!BUILTIN.includes(p.name) && (
                        <DropdownMenuItem onClick={() => setEditTarget(p)}>
                          {t('common.edit')}
                        </DropdownMenuItem>
                      )}
                      <DropdownMenuItem onClick={() => setAttachTarget(p.name)}>
                        {t('policies.attach')}
                      </DropdownMenuItem>
                      {!BUILTIN.includes(p.name) && (
                        <>
                          <DropdownMenuSeparator />
                          <DropdownMenuItem onClick={() => setDeleteTarget(p.name)}>
                            <Trash2 className="w-4 h-4" />
                            {t('common.delete')}
                          </DropdownMenuItem>
                        </>
                      )}
                    </DropdownMenuContent>
                  </DropdownMenu>
                </TableCell>
              </TableRow>
            ))}
          </TableBody>
        </Table>
      )}

      {createOpen && <SavePolicyDialog mode="create" onClose={() => setCreateOpen(false)} />}
      {editTarget && (
        <SavePolicyDialog mode="edit" policy={editTarget} onClose={() => setEditTarget(null)} />
      )}
      {attachTarget && <AttachPolicyDialog policyName={attachTarget} onClose={() => setAttachTarget(null)} />}
      <ConfirmDialog
        open={!!deleteTarget}
        title={t('common.delete')}
        message={t('policies.deleteConfirm', { name: deleteTarget })}
        pending={deleteMut.isPending}
        onConfirm={() => deleteTarget && deleteMut.mutate(deleteTarget)}
        onClose={() => setDeleteTarget(null)}
      />
    </div>
  )
}
