const pen = {
    50: '#f0f3fc', 100: '#e1e8fa', 200: '#c9d5f7', 300: '#a3b8f2', 400: '#7f9cee',
    500: '#3a66de', 600: '#1f4fcc', 700: '#1a41a8', 800: '#16357f', 900: '#142b63', 950: '#0d1b3e',
}
const ink = {
    50: '#f4f4ef', 100: '#e9e9e2', 200: '#dadad2', 300: '#c3c4be', 400: '#9497a0',
    500: '#737885', 600: '#596070', 700: '#3d424d', 800: '#262a33', 900: '#1c1f26', 950: '#15181f',
}

// Охра: рейтинг, «сейф», попередження. Приглушена, як олівцева позначка на полях
const ochre = {
    50: '#f7f4ec', 100: '#efe8d6', 200: '#e2d5b3', 300: '#d3bd85', 400: '#c9a04a',
    500: '#b8862a', 600: '#976c1d', 700: '#7a5618', 800: '#5f4315', 900: '#3d2c10', 950: '#241a09',
}

/** @type {import('tailwindcss').Config} */
export default {
    darkMode: ["class"],
    content: [
        "./index.html",
        "./src/**/*.{js,ts,jsx,tsx}",
    ],
    theme: {
        extend: {
            fontFamily: {
                // Geist Variable з @fontsource: кирилиця локально, без Google Fonts
                sans: ['"Geist Variable"', 'ui-sans-serif', 'system-ui', 'sans-serif'],
                display: ['"Geist Variable"', 'ui-sans-serif', 'system-ui', 'sans-serif'],
            },
            colors: {
                // Палітра шкільного зошита: папір, чорнило, синя кулькова ручка.
                // indigo/violet/purple перевизначені тут, щоб усі сторінки застосунку
                // перейшли на неї без правок сотень класів.
                slate: ink,
                indigo: pen, violet: pen, purple: pen,
                amber: ochre, yellow: ochre, orange: ochre,
                border: "hsl(var(--border))",
                input: "hsl(var(--input))",
                ring: "hsl(var(--ring))",
                background: "hsl(var(--background))",
                foreground: "hsl(var(--foreground))",
                primary: {
                    DEFAULT: "hsl(var(--primary))",
                    foreground: "hsl(var(--primary-foreground))",
                },
                secondary: {
                    DEFAULT: "hsl(var(--secondary))",
                    foreground: "hsl(var(--secondary-foreground))",
                },
                destructive: {
                    DEFAULT: "hsl(var(--destructive))",
                    foreground: "hsl(var(--destructive-foreground))",
                },
                muted: {
                    DEFAULT: "hsl(var(--muted))",
                    foreground: "hsl(var(--muted-foreground))",
                },
                accent: {
                    DEFAULT: "hsl(var(--accent))",
                    foreground: "hsl(var(--accent-foreground))",
                },
                popover: {
                    DEFAULT: "hsl(var(--popover))",
                    foreground: "hsl(var(--popover-foreground))",
                },
                card: {
                    DEFAULT: "hsl(var(--card))",
                    foreground: "hsl(var(--card-foreground))",
                },
            },
            // Один набір ваг: 400 текст, 500 підписи й кнопки, 600 заголовки
            fontWeight: { bold: '600', extrabold: '600', black: '600' },
            // Площини розділяє тонка лінія, а не тінь чи розмиття
            boxShadow: { sm: 'none', DEFAULT: 'none', md: 'none', lg: 'none', xl: 'none', '2xl': 'none', inner: 'none' },
            backdropBlur: { none: '0', sm: '0', DEFAULT: '0', md: '0', lg: '0', xl: '0', '2xl': '0', '3xl': '0' },
            borderRadius: {
                lg: "var(--radius)",
                md: "calc(var(--radius) - 2px)",
                sm: "calc(var(--radius) - 4px)",
            },
        },
    },
    plugins: [],
}