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
      colors: {
        olive: {
          950: '#11140e',
          900: '#191e14',
          850: '#1f2619',
          800: '#27301e',
          700: '#3a452d',
          600: '#4d5a3a',
          500: '#6b7a4f',
        },
        brass: {
          200: '#f7e3bd',
          300: '#f0d19a',
          400: '#e4bd77',
          500: '#d2a24e',
          600: '#b07f2c',
          700: '#865f1e',
          800: '#5c3f14',
        },
        phosphor: {
          DEFAULT: '#8ef58a',
          bright: '#c8ffc0',
          dim: '#3f6b3a',
        },
      },
      boxShadow: {
        glow: '0 0 12px rgba(142, 245, 138, 0.45)',
        glowAmber: '0 0 14px rgba(255, 184, 77, 0.5)',
      },
      fontFamily: {
        mono: ['ui-monospace', 'SFMono-Regular', 'Menlo', 'Consolas', 'monospace'],
      },
    },
  },
  plugins: [],
};

