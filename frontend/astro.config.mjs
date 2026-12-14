import { defineConfig } from 'astro/config';
import tailwindcss from '@tailwindcss/vite';

export default defineConfig({
  site: 'https://tenteskonstantinidis.gr',
  vite: {
    plugins: [tailwindcss()],
  },
});
