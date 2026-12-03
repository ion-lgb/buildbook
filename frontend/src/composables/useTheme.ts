import { ref } from 'vue'

export type ThemeMode = 'system' | 'light' | 'dark'

const THEME_STORAGE_KEY = 'buildbook_theme'

function readStoredTheme(): ThemeMode {
  try {
    const val = localStorage.getItem(THEME_STORAGE_KEY)
    if (val === 'light' || val === 'dark' || val === 'system') {
      return val
    }
  } catch {
    // Ignore storage errors
  }
  return 'system'
}

const themeMode = ref<ThemeMode>(readStoredTheme())
const isDark = ref(false)
let initialized = false

function applyTheme(mode: ThemeMode) {
  const prefersDark =
    typeof window !== 'undefined' &&
    window.matchMedia &&
    window.matchMedia('(prefers-color-scheme: dark)').matches

  const shouldBeDark = mode === 'dark' || (mode === 'system' && prefersDark)
  isDark.value = shouldBeDark
  if (typeof document !== 'undefined') {
    document.documentElement.classList.toggle('dark', shouldBeDark)
  }
}

function initThemeListener() {
  if (initialized || typeof window === 'undefined') return
  initialized = true
  applyTheme(themeMode.value)

  if (window.matchMedia) {
    const media = window.matchMedia('(prefers-color-scheme: dark)')
    media.addEventListener('change', () => {
      if (themeMode.value === 'system') {
        applyTheme('system')
      }
    })
  }
}

export function useTheme() {
  initThemeListener()

  function setTheme(mode: ThemeMode) {
    themeMode.value = mode
    try {
      localStorage.setItem(THEME_STORAGE_KEY, mode)
    } catch {
      // Ignore storage errors
    }
    applyTheme(mode)
  }

  return {
    themeMode,
    isDark,
    setTheme,
  }
}
