import { useTranslation } from 'react-i18next'
import { useQuery } from '@tanstack/react-query'
import { getAdminInfo } from '@/api/console-api'
import { getCapacity } from '@/api/yu-api'
import { formatBytes } from '@/lib/utils'
import './dashboard.css'

export function Dashboard() {
  const { t } = useTranslation()

  const { data: adminInfo } = useQuery({
    queryKey: ['adminInfo'],
    queryFn: getAdminInfo,
    select: (res) => res.data,
  })

  const { data: capacity } = useQuery({
    queryKey: ['capacity'],
    queryFn: () => getCapacity().then((res) => res.data),
  })

  const servers = adminInfo?.servers?.length || 0
  const used = capacity?.used || 0
  const total = capacity?.total || 0
  const usedPercent = total > 0 ? (used / total) * 100 : 0
  const objectCount = adminInfo?.objects || 0
  const bucketCount = adminInfo?.buckets || 0

  return (
    <div className="dashboard">
      <h1 className="page-title">{t('dashboard.title')}</h1>

      <section className="capacity-section">
        <h2 className="section-title">{t('dashboard.capacity')}</h2>
        <div className="capacity-bar">
          <div
            className="capacity-fill"
            style={{ width: `${usedPercent}%` }}
          />
        </div>
        <div className="capacity-labels">
          <span>
            {t('dashboard.used')}: <strong>{formatBytes(used)}</strong>
          </span>
          <span>
            {t('dashboard.total')}: <strong>{formatBytes(total)}</strong>
          </span>
        </div>
      </section>

      <section className="stats-section">
        <div className="stat-card">
          <div className="stat-value">{bucketCount}</div>
          <div className="stat-label">{t('dashboard.buckets')}</div>
        </div>
        <div className="stat-divider" />
        <div className="stat-card">
          <div className="stat-value">{objectCount.toLocaleString()}</div>
          <div className="stat-label">{t('dashboard.objects')}</div>
        </div>
        <div className="stat-divider" />
        <div className="stat-card">
          <div className="stat-value">{servers}</div>
          <div className="stat-label">{t('dashboard.servers')}</div>
        </div>
      </section>
    </div>
  )
}
