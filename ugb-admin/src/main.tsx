import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { StrictMode } from 'react'
import { createRoot } from 'react-dom/client'
import { BrowserRouter } from 'react-router-dom'
import { AppRoutes } from './app/router'
import { ApiError } from './api/http'
import { ThemeProvider } from './theme/ThemeProvider'
import { initPwa } from './pwa'
import './styles/base.css'

const queryClient = new QueryClient({
  defaultOptions: {
    queries: {
      refetchOnWindowFocus: false,
      staleTime: 15_000,
      // 401/403 已由拦截器处理，重试只会刷屏
      retry: (count, error) =>
        error instanceof ApiError && (error.status === 401 || error.status === 403)
          ? false
          : count < 1,
    },
  },
})

// PWA：注册离线壳 + 原生手感（禁用缩放/长按/下拉刷新）
initPwa()

createRoot(document.getElementById('root')!).render(
  <StrictMode>
    <QueryClientProvider client={queryClient}>
      <ThemeProvider>
        <BrowserRouter basename={import.meta.env.BASE_URL}>
          <AppRoutes />
        </BrowserRouter>
      </ThemeProvider>
    </QueryClientProvider>
  </StrictMode>,
)
