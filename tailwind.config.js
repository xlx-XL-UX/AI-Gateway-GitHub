import typography from '@tailwindcss/typography';

/** @type {import('tailwindcss').Config} */
export default {
  content: ['./index.html', './src/**/*.{js,jsx}'],
  theme: {
    extend: {
      colors: {
        ink: '#05070d',
        panel: 'rgba(12, 17, 28, 0.62)',
        line: 'rgba(148, 163, 184, 0.16)',
        muted: '#8b98ad',
        frost: 'rgba(255, 255, 255, 0.07)',
        cyan: '#6ee7f9',
        violet: '#a78bfa',
        emerald: '#34d399',
      },
      boxShadow: {
        glow: '0 0 50px rgba(110, 231, 249, 0.16)',
        panel: '0 24px 90px rgba(0, 0, 0, 0.38)',
      },
      fontFamily: {
        sans: ['Inter', 'ui-sans-serif', 'system-ui', 'Segoe UI', 'sans-serif'],
        mono: ['JetBrains Mono', 'SFMono-Regular', 'Consolas', 'monospace'],
      },
      animation: {
        breath: 'breath 3s ease-in-out infinite',
        drift: 'drift 18s linear infinite',
      },
      keyframes: {
        breath: {
          '0%, 100%': { opacity: 0.45, transform: 'scale(1)' },
          '50%': { opacity: 1, transform: 'scale(1.08)' },
        },
        drift: {
          from: { transform: 'translate3d(0, 0, 0)' },
          to: { transform: 'translate3d(-80px, 80px, 0)' },
        },
      },
    },
  },
  plugins: [typography],
};
