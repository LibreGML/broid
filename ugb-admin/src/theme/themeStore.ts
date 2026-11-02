import { create } from 'zustand'
import { persist, createJSONStorage } from 'zustand/middleware'
import { DEFAULT_THEME, type ThemeId, type ThemeMode } from './schemes'

export const THEME_STORAGE_KEY = 'ugb-admin-theme'

export type ModePreference = ThemeMode | 'system'

type ThemeState = {
  themeId: ThemeId
  mode: ModePreference
  navCollapsed: boolean
  denseTable: boolean
  setTheme: (id: ThemeId) => void
  setMode: (mode: ModePreference) => void
  toggleMode: () => void
  toggleNav: () => void
  setDenseTable: (v: boolean) => void
}

export function systemMode(): ThemeMode {
  if (typeof window === 'undefined') return 'light'
  return window.matchMedia('(prefers-color-scheme: dark)').matches ? 'dark' : 'light'
}

export const useThemeStore = create<ThemeState>()(
  persist(
    (set, get) => ({
      themeId: DEFAULT_THEME,
      mode: 'system',
      navCollapsed: false,
      denseTable: false,
      setTheme: (themeId) => set({ themeId }),
      setMode: (mode) => set({ mode }),
      toggleMode: () => {
        const current = get().mode === 'system' ? systemMode() : (get().mode as ThemeMode)
        set({ mode: current === 'dark' ? 'light' : 'dark' })
      },
      toggleNav: () => set({ navCollapsed: !get().navCollapsed }),
      setDenseTable: (denseTable) => set({ denseTable }),
    }),
    {
      name: THEME_STORAGE_KEY,
      storage: createJSONStorage(() => localStorage),
    },
  ),
)
