import type { Config } from 'tailwindcss'
import defaultTheme from 'tailwindcss/defaultTheme'

export default {
  content: [
    './app/**/*.{vue,js,ts,jsx,tsx}',
    './app/components/**/*.{vue,js,ts}',
    './app/pages/**/*.{vue,js,ts}',
    './app/layouts/**/*.{vue,js,ts}',
    './app/composables/**/*.{ts,js}',
  ],
  theme: {
    fontFamily: {
      display: ['"Playfair Display"', ...defaultTheme.fontFamily.serif],
      body: ['"Hanken Grotesk"', ...defaultTheme.fontFamily.sans],
      sans: ['"Hanken Grotesk"', ...defaultTheme.fontFamily.sans],
      mono: ['"JetBrains Mono"', ...defaultTheme.fontFamily.mono],
    },
    borderRadius: {
      none: '0',
      xs: '2px',
      sm: '4px',
      DEFAULT: '6px',
      md: '8px',
      lg: '12px',
      xl: '16px',
      '2xl': '20px',
      '3xl': '24px',
      full: '9999px',
    },
    extend: {
      colors: {
        // Natural Fiber Surface System
        surface: '#fbf9f5',
        'surface-dim': '#e6dfd3',
        'surface-bright': '#fbf9f5',
        'surface-container-lowest': '#ffffff',
        'surface-container-low': '#f5f1e9',
        'surface-container': '#ede8de',
        'surface-container-high': '#e4dec8',
        'surface-container-highest': '#dad2c0',
        'on-surface': '#1c1e1b',
        'on-surface-variant': '#5a625c',
        'inverse-surface': '#2c2e2b',
        'inverse-on-surface': '#f5f1e9',
        outline: '#d6cfc4',
        'outline-variant': '#e5dfd5',
        background: '#fbf9f5',

        // Primary Brand: Deep Forest Pine
        primary: {
          DEFAULT: '#1b3b2b',
          container: '#2c5543',
          subtle: '#ebf2ee',
        },
        'on-primary': '#ffffff',
        'primary-container': '#2c5543',
        'on-primary-container': '#a3c9b6',
        'primary-subtle': '#ebf2ee',

        // Secondary Brand: Warm Terracotta / Burnt Henna
        secondary: {
          DEFAULT: '#a85226',
          container: '#be6030',
          subtle: '#fdf2eb',
        },
        'on-secondary': '#ffffff',
        'secondary-container': '#be6030',
        'secondary-subtle': '#fdf2eb',
        'on-secondary-container': '#723314',

        // Tertiary: Deep Indigo Slate
        tertiary: {
          DEFAULT: '#2d4b5a',
          container: '#3e6477',
          subtle: '#edf5f9',
        },
        'on-tertiary': '#ffffff',
        'tertiary-container': '#3e6477',
        'tertiary-subtle': '#edf5f9',

        // Semantic Colors
        success: {
          DEFAULT: '#2d6a4f',
          subtle: '#eaf5ee',
        },
        'on-success': '#ffffff',
        'success-subtle': '#eaf5ee',

        warning: {
          DEFAULT: '#b4691b',
          subtle: '#fef6e9',
        },
        'on-warning': '#ffffff',
        'warning-subtle': '#fef6e9',

        error: {
          DEFAULT: '#9e2a2b',
          subtle: '#fceeee',
        },
        'on-error': '#ffffff',
        'error-subtle': '#fceeee',

        info: {
          DEFAULT: '#2b5b75',
          subtle: '#edf5f9',
        },
        'on-info': '#ffffff',
        'info-subtle': '#edf5f9',

        // Brand Heritage Aliases
        'burnt-henna': '#a85226',
        'deep-indigo': '#1b3b2b',
        'sage-thread': '#2d6a4f',
      },

      spacing: {
        xs: '4px',
        sm: '8px',
        md: '16px',
        lg: '24px',
        xl: '32px',
        '2xl': '48px',
        '3xl': '80px',
        '4xl': '120px',
        gutter: '24px',
        'margin-mobile': '16px',
        'margin-desktop': '64px',
      },

      maxWidth: {
        content: '1280px',
        readable: '1280px',
      },

      boxShadow: {
        none: 'none',
        subtle: '0 1px 2px 0 rgba(28, 30, 27, 0.04)',
        ambient: '0 4px 20px -2px rgba(45, 38, 30, 0.06), 0 2px 6px -1px rgba(45, 38, 30, 0.04)',
        'ambient-lg': '0 12px 32px -4px rgba(45, 38, 30, 0.08), 0 4px 12px -2px rgba(45, 38, 30, 0.05)',
        elevated: '0 20px 40px -8px rgba(45, 38, 30, 0.12)',
      },
    },
  },
  plugins: [],
} satisfies Config
