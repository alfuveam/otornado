/** @type {import('tailwindcss').Config} */
module.exports = {
  content: [
    "./components/**/*.{js,vue,ts}",
    "./layouts/**/*.vue",
    "./pages/**/*.vue",
    "./plugins/**/*.{js,ts}",
    "./app.vue",
    "./error.vue"
  ],
  theme: {
    extend: {
      colors: {
        'background-dark': '#1e2128',
        'surface-dark': '#2a2d35',
        'primary-blue': '#3b82f6',
      }
    },
  },
  plugins: [],
}
