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
          100: '#f8f9fa',
          200: '#e9ecef',
          400: '#6c757d',
          500: '#666666',
          700: '#343a40',
          800: '#212529',
          900: '#000000',
        },
        accent: {
          100: '#ff8547',
          300: '#ff6b35',
          500: '#e5522b',
        }
      },
      fontFamily: {
        mono: ['JetBrains Mono', 'Fira Code', 'SF Mono', 'Monaco', 'Cascadia Code', 'Roboto Mono', 'monospace'],
      },
      letterSpacing: {
        tight: '-0.015rem',
        tighter: '-0.0175rem',
        tightest: '-0.02rem',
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