import { create } from 'zustand'
import { persist, createJSONStorage } from 'zustand/middleware'
import { DEFAULT_THEME, THEMES, type ThemeId, type ThemeMode } from './schemes'

export const THEME_STORAGE_KEY = 'ugb-admin-theme'

export type ModePreference = ThemeMode | 'system'

/** 旧主题 → 新主题；老用户的 localStorage 里仍是这些 id，必须迁移，否则会落在不存在的主题上 */
const LEGACY_THEME_MAP: Record<string, ThemeId> = {
  aurora: 'mist',
  ocean: 'jing',
  verdant: 'jade',
}

const VALID_THEMES = new Set<string>(THEMES.map((t) => t.id))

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

function normalizeThemeId(raw: unknown): ThemeId {
  if (typeof raw !== 'string') return DEFAULT_THEME
  if (VALID_THEMES.has(raw)) return raw as ThemeId
  return LEGACY_THEME_MAP[raw] ?? DEFAULT_THEME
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
      version: 2,
      storage: createJSONStorage(() => localStorage),
      // 旧版本（aurora/ocean/verdant）在此收敛到新主题，配色切换后不会残留失效 id
      migrate: (persisted, version) => {
        const state = (persisted ?? {}) as Partial<ThemeState>
        if (version < 2) {
          state.themeId = normalizeThemeId(state.themeId)
        }
        return state as ThemeState
      },
      // 即便 version 已是最新，也兜底校验一次主题 id
      onRehydrateStorage: () => (state) => {
        if (state) {
          const next = normalizeThemeId(state.themeId)
          if (next !== state.themeId) state.setTheme(next)
        }
      },
    },
  ),
)

export { normalizeThemeId }
