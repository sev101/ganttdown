/** @type {import('tailwindcss').Config} */
module.exports = {
  content: [
    './src/**/*.{js,ts,jsx,tsx,mdx}',
  ],
  theme: {
    extend: {
      colors: {
        base: {
          50: '#ffffff',
          100: '#EEEEEE',
          200: '#CCCCCC',
          400: '#6A7282',
          500: '#6A7282',
          700: '#1a1a1a',
          800: '#020202',
          900: '#020202',
        },
        accent: {
          100: '#f5a97a',
          300: '#EF6F2E',
          500: '#d65a22',
        }
      },
      fontFamily: {
        sans: ['var(--font-geist-sans)', 'system-ui', '-apple-system', 'sans-serif'],
        mono: ['var(--font-geist-mono)', 'SF Mono', 'Monaco', 'Roboto Mono', 'monospace'],
      },
      letterSpacing: {
        tight: '-0.015em',
        tighter: '-0.02em',
        tightest: '-0.03em',
      },
      animation: {
        'slide-pattern': 'slidePattern 2000ms linear infinite',
        'delayed-fade-in': 'delayedFadeIn 100ms ease-out forwards',
        'progress-slide': 'progressSlide 2s linear infinite',
      },
      keyframes: {
        slidePattern: {
          '0%': { transform: 'translateX(-100%)' },
          '50%': { transform: 'translateX(0%)' },
          '100%': { transform: 'translateX(100%)' },
        },
        delayedFadeIn: {
          '0%': { opacity: '0' },
          '100%': { opacity: '1' },
        },
        progressSlide: {
          '0%': { transform: 'translateX(-100%)' },
          '50%': { transform: 'translateX(0%)' },
          '100%': { transform: 'translateX(100%)' },
        },
      },
    },
  },
  plugins: [],
};
