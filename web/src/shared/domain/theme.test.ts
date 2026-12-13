import { describe, expect, it } from 'vitest'
import { applyTheme, readStoredTheme, storeTheme, THEME_STORAGE_KEY, toggleTheme, toTheme } from './theme'

const refusingStorage = {
  getItem: () => {
    throw new Error('storage disabled')
  },
  setItem: () => {
    throw new Error('storage disabled')
  },
}

describe('toTheme', () => {
  it.each([
    ['dark', 'dark'],
    ['light', 'light'],
    ['sepia', 'light'],
    ['', 'light'],
    [null, 'light'],
  ])('maps %s to %s', (stored, expected) => {
    expect(toTheme(stored)).toBe(expected)
  })
})

describe('toggleTheme', () => {
  it('switches between dark and light', () => {
    expect(toggleTheme('dark')).toBe('light')
    expect(toggleTheme('light')).toBe('dark')
  })
})

describe('theme storage', () => {
  it('reads back what was stored', () => {
    storeTheme(window.localStorage, 'dark')
    expect(window.localStorage.getItem(THEME_STORAGE_KEY)).toBe('dark')
    expect(readStoredTheme(window.localStorage)).toBe('dark')
    window.localStorage.removeItem(THEME_STORAGE_KEY)
  })

  it('falls back to light when nothing is stored', () => {
    expect(readStoredTheme(window.localStorage)).toBe('light')
  })

  it('survives a browser that refuses storage', () => {
    expect(readStoredTheme(refusingStorage)).toBe('light')
    expect(() => storeTheme(refusingStorage, 'dark')).not.toThrow()
  })
})

describe('applyTheme', () => {
  it('adds the dark class only for the dark theme', () => {
    const root = document.createElement('html')
    applyTheme(root, 'dark')
    expect(root.classList.contains('dark')).toBe(true)
    applyTheme(root, 'light')
    expect(root.classList.contains('dark')).toBe(false)
  })
})
