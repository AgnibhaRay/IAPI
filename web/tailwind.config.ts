import type { Config } from "tailwindcss";

export default {
  content: [
    "./src/pages/**/*.{js,ts,jsx,tsx,mdx}",
    "./src/components/**/*.{js,ts,jsx,tsx,mdx}",
    "./src/app/**/*.{js,ts,jsx,tsx,mdx}",
  ],
  theme: {
    extend: {
      colors: {
        navy: "#0F2744",
        "navy-mid": "#1A3A5C",
        teal: "#0F766E",
        "teal-200": "#99F6E4",
        slate: "#334155",
        muted: "#64748B",
        line: "#CBD5E1",
        paper: "#F8FAFC",
        amber: "#9A3412",
      },
      fontFamily: {
        sans: ["var(--font-sans)", "system-ui", "sans-serif"],
        serif: ["var(--font-serif)", "Georgia", "serif"],
      },
    },
  },
  plugins: [],
} satisfies Config;
