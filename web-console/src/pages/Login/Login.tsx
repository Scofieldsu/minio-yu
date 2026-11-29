import { useState } from 'react'
import { useNavigate } from 'react-router-dom'
import { useTranslation } from 'react-i18next'
import { login } from '@/api/console-api'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import { ErasureCodingGrid } from './ErasureCodingGrid'
import './login.css'

export function Login() {
  const { t } = useTranslation()
  const navigate = useNavigate()
  const [accessKey, setAccessKey] = useState('')
  const [secretKey, setSecretKey] = useState('')
  const [error, setError] = useState('')
  const [loading, setLoading] = useState(false)

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault()
    setError('')
    setLoading(true)
    try {
      await login({ accessKey, secretKey })
      navigate('/dashboard')
    } catch {
      setError(t('login.loginFailed'))
    } finally {
      setLoading(false)
    }
  }

  return (
    <div className="login-container">
      <div className="login-left">
        <ErasureCodingGrid />
      </div>
      <div className="login-right">
        <div className="login-form-wrapper">
          <h1 className="login-title">{t('login.title')}</h1>
          <p className="login-subtitle">{t('login.subtitle')}</p>

          <form onSubmit={handleSubmit} className="login-form">
            <div className="form-field">
              <Label htmlFor="accessKey">{t('login.accessKey')}</Label>
              <Input
                id="accessKey"
                type="text"
                value={accessKey}
                onChange={(e) => setAccessKey(e.target.value)}
                required
              />
            </div>
            <div className="form-field">
              <Label htmlFor="secretKey">{t('login.secretKey')}</Label>
              <Input
                id="secretKey"
                type="password"
                value={secretKey}
                onChange={(e) => setSecretKey(e.target.value)}
                required
              />
            </div>
            {error && <p className="error-text">{error}</p>}
            <Button type="submit" disabled={loading} className="w-full">
              {loading ? t('common.loading') : t('login.loginButton')}
            </Button>
          </form>
        </div>
      </div>
    </div>
  )
}
