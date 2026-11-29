import { createBrowserRouter, Navigate } from 'react-router-dom'
import { Login } from '@/pages/Login/Login'
import { AppLayout } from '@/components/layout/AppLayout'
import { Dashboard } from '@/pages/Dashboard/Dashboard'
import { Buckets } from '@/pages/Buckets/Buckets'
import { Users } from '@/pages/Users/Users'
import { Groups } from '@/pages/Groups/Groups'
import { Policies } from '@/pages/Policies/Policies'
import { AccessKeys } from '@/pages/AccessKeys/AccessKeys'
import { Settings } from '@/pages/Settings/Settings'

export const router = createBrowserRouter([
  { path: '/login', element: <Login /> },
  {
    path: '/',
    element: <AppLayout />,
    children: [
      { index: true, element: <Navigate to="/dashboard" replace /> },
      { path: 'dashboard', element: <Dashboard /> },
      { path: 'buckets', element: <Buckets /> },
      { path: 'users', element: <Users /> },
      { path: 'groups', element: <Groups /> },
      { path: 'policies', element: <Policies /> },
      { path: 'access-keys', element: <AccessKeys /> },
      { path: 'settings', element: <Settings /> },
    ],
  },
])
