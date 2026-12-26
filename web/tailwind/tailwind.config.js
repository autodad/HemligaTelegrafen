/** @type {import('tailwindcss').Config} */
// OBS: Tailwind tolkar content-globs relativt arbetskatalogen, inte denna
// fil. Vi löser därför sökvägarna absolut från filens plats så att
// `make css` fungerar från valfri katalog.
const path = require('path');

module.exports = {
  content: [
    path.join(__dirname, '..', 'templates', '**', '*.html'),
    path.join(__dirname, '..', 'static', 'js', '**', '*.js'),
    // Gadget-slottarnas koordinat-klasser (left-[..]/top-[..]/w-[..]) står
    // som bokstavliga strängar i Go-koden – annars purgas de ur CSS:n.
    path.join(__dirname, '..', '..', 'internal', 'web', 'gadgetboard.go'),
  ],
  theme: {
    extend: {
      // Färgerna står som variabler i input.css, så att ett tema kan byta dem
      // (themes/<namn>/theme.css) utan att CSS:en byggs om.
      colors: {
        olive: {
          950: 'rgb(var(--olive-950) / <alpha-value>)',
          900: 'rgb(var(--olive-900) / <alpha-value>)',
          850: 'rgb(var(--olive-850) / <alpha-value>)',
          800: 'rgb(var(--olive-800) / <alpha-value>)',
          700: 'rgb(var(--olive-700) / <alpha-value>)',
          600: 'rgb(var(--olive-600) / <alpha-value>)',
          500: 'rgb(var(--olive-500) / <alpha-value>)',
        },
        brass: {
          200: 'rgb(var(--brass-200) / <alpha-value>)',
          300: 'rgb(var(--brass-300) / <alpha-value>)',
          400: 'rgb(var(--brass-400) / <alpha-value>)',
          500: 'rgb(var(--brass-500) / <alpha-value>)',
          600: 'rgb(var(--brass-600) / <alpha-value>)',
          700: 'rgb(var(--brass-700) / <alpha-value>)',
          800: 'rgb(var(--brass-800) / <alpha-value>)',
        },
        phosphor: {
          DEFAULT: 'rgb(var(--phosphor) / <alpha-value>)',
          bright: 'rgb(var(--phosphor-bright) / <alpha-value>)',
          dim: 'rgb(var(--phosphor-dim) / <alpha-value>)',
        },
      },
      boxShadow: {
        glow: '0 0 12px rgb(var(--phosphor) / 0.45)',
        glowAmber: '0 0 14px rgb(var(--glow) / 0.5)',
      },
      fontFamily: {
        mono: ['ui-monospace', 'SFMono-Regular', 'Menlo', 'Consolas', 'monospace'],
      },
    },
  },
  plugins: [],
};

