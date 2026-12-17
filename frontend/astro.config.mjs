import { defineConfig } from 'astro/config';
import tailwindcss from '@tailwindcss/vite';

export default defineConfig({
  site: 'https://tenteskonstantinidis.gr',
  // Κρύβει τη γραμμή Audit / Inspect / Settings που εμφανίζεται κάτω στη σελίδα σε dev mode.
  devToolbar: { enabled: false },
  vite: {
    plugins: [tailwindcss()],
  },
});
