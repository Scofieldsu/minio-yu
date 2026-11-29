import { useState } from 'react'
import { useTranslation } from 'react-i18next'
import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query'
import { Folder, Plus, Trash2 } from 'lucide-react'
import { listBuckets, createBucket, deleteBucket } from '@/api/console-api'
import { PageHeader } from '@/components/PageHeader'
import { EmptyState } from '@/components/EmptyState'
import { Button } from '@/components/ui/button'
import { Dialog, DialogContent, DialogHeader, DialogTitle, DialogFooter } from '@/components/ui/dialog'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from '@/components/ui/table'
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu'
import { formatDate } from '@/lib/utils'
import { toast } from 'sonner'
import { MoreVertical } from 'lucide-react'

export function Buckets() {
  const { t } = useTranslation()
  const queryClient = useQueryClient()
  const [createOpen, setCreateOpen] = useState(false)
  const [deleteTarget, setDeleteTarget] = useState<string | null>(null)
  const [bucketName, setBucketName] = useState('')

  const { data: buckets, isLoading } = useQuery({
    queryKey: ['buckets'],
    queryFn: () => listBuckets().then((res) => res.data.buckets || []),
  })

  const createMutation = useMutation({
    mutationFn: createBucket,
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['buckets'] })
      toast.success(t('buckets.createBucket') + ' ' + bucketName)
      setCreateOpen(false)
      setBucketName('')
    },
    onError: (err: any) => {
      toast.error(err.response?.data?.error || t('errors.action', { msg: err.message }))
    },
  })

  const deleteMutation = useMutation({
    mutationFn: deleteBucket,
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['buckets'] })
      toast.success(t('buckets.deleteBucket') + ' ' + deleteTarget)
      setDeleteTarget(null)
    },
    onError: (err: any) => {
      toast.error(err.response?.data?.error || t('errors.action', { msg: err.message }))
    },
  })

  const handleCreate = () => {
    if (!bucketName.trim()) return
    createMutation.mutate(bucketName.trim())
  }

  const handleDelete = () => {
    if (deleteTarget) deleteMutation.mutate(deleteTarget)
  }

  if (isLoading) return <div>{t('common.loading')}</div>

  return (
    <div>
      <PageHeader
        title={t('buckets.title')}
        action={
          <Button onClick={() => setCreateOpen(true)}>
            <Plus className="w-4 h-4" />
            {t('buckets.createBucket')}
          </Button>
        }
      />

      {!buckets?.length ? (
        <EmptyState
          icon={Folder}
          title={t('common.noData')}
          action={
            <Button onClick={() => setCreateOpen(true)}>
              <Plus className="w-4 h-4" />
              {t('buckets.createBucket')}
            </Button>
          }
        />
      ) : (
        <Table>
          <TableHeader>
            <TableRow>
              <TableHead>{t('buckets.name')}</TableHead>
              <TableHead>{t('buckets.createdAt')}</TableHead>
              <TableHead className="w-12"></TableHead>
            </TableRow>
          </TableHeader>
          <TableBody>
            {buckets.map((b: any) => (
              <TableRow key={b.name}>
                <TableCell className="font-id font-medium">{b.name}</TableCell>
                <TableCell>{b.creation_date ? formatDate(b.creation_date) : '-'}</TableCell>
                <TableCell>
                  <DropdownMenu>
                    <DropdownMenuTrigger asChild>
                      <Button variant="ghost" size="icon">
                        <MoreVertical className="w-4 h-4" />
                      </Button>
                    </DropdownMenuTrigger>
                    <DropdownMenuContent align="end">
                      <DropdownMenuItem destructive onClick={() => setDeleteTarget(b.name)}>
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
          <DialogHeader>
            <DialogTitle>{t('buckets.createBucket')}</DialogTitle>
          </DialogHeader>
          <div className="py-4">
            <Label htmlFor="bucketName">{t('buckets.bucketName')}</Label>
            <Input
              id="bucketName"
              value={bucketName}
              onChange={(e) => setBucketName(e.target.value)}
              placeholder="my-bucket"
            />
          </div>
          <DialogFooter>
            <Button variant="outline" onClick={() => setCreateOpen(false)}>
              {t('common.cancel')}
            </Button>
            <Button onClick={handleCreate} disabled={createMutation.isPending}>
              {t('common.create')}
            </Button>
          </DialogFooter>
        </DialogContent>
      </Dialog>

      <Dialog open={!!deleteTarget} onOpenChange={() => setDeleteTarget(null)}>
        <DialogContent>
          <DialogHeader>
            <DialogTitle>{t('buckets.deleteBucket')}</DialogTitle>
          </DialogHeader>
          <p>{t('buckets.deleteConfirm', { name: deleteTarget })}</p>
          <DialogFooter>
            <Button variant="outline" onClick={() => setDeleteTarget(null)}>
              {t('common.cancel')}
            </Button>
            <Button variant="destructive" onClick={handleDelete} disabled={deleteMutation.isPending}>
              {t('common.delete')}
            </Button>
          </DialogFooter>
        </DialogContent>
      </Dialog>
    </div>
  )
}
