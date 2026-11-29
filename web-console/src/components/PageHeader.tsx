import type { ReactNode } from 'react'
import { Button } from '@/components/ui/button'

interface PageHeaderProps {
  title: string
  action?: ReactNode
}

export function PageHeader({ title, action }: PageHeaderProps) {
  return (
    <header className="flex items-center justify-between mb-6">
      <h1 className="text-2xl font-semibold">{title}</h1>
      {action && <div>{action}</div>}
    </header>
  )
}

interface PageHeaderActionProps {
  onClick: () => void
  children: ReactNode
}

export function PageHeaderAction({ onClick, children }: PageHeaderActionProps) {
  return <Button onClick={onClick}>{children}</Button>
}
