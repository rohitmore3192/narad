/** @type {import('tailwindcss').Config} */
export default {
  content: ["./index.html", "./src/**/*.{js,ts,jsx,tsx}"],
  darkMode: 'class',
  theme: {
    extend: {
      colors: {
        narad: {
          bg: '#0B1220',
          surface: '#111827',
          card: '#172033',
          panel: '#1E293B',
          blue: '#3B82F6',
          purple: '#8B5CF6',
          success: '#22C55E',
          warning: '#F59E0B',
          danger: '#EF4444',
          info: '#06B6D4',
        },
      },
      fontFamily: {
        display: ['Space Grotesk', 'Inter', 'system-ui', 'sans-serif'],
      },
      animation: {
        'pulse-healthy': 'pulse-healthy 2s infinite',
        'flow': 'flow 1s linear infinite',
      },
    },
  },
  plugins: [],
}
