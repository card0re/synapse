import { useEffect, useState } from "react";
import { motion } from "framer-motion";
import { Sun, Moon } from "lucide-react";
import { useLocation } from "react-router-dom";

const initialDark = () => {
    const saved = localStorage.getItem("theme");
    return saved === "dark" || (!saved && window.matchMedia("(prefers-color-scheme: dark)").matches);
};

export default function ThemeToggle() {
    const [isDark, setIsDark] = useState(initialDark);
    const { pathname } = useLocation();
    // Публічні сторінки (лендинг, напрямки) світлі за задумом: тема діє лише в застосунку
    const isPublic = pathname === "/" || pathname.startsWith("/skills");

    useEffect(() => {
        document.documentElement.classList.toggle("dark", isDark && !isPublic);
    }, [isDark, isPublic]);

    const toggleTheme = () => {
        localStorage.setItem("theme", isDark ? "light" : "dark");
        setIsDark(!isDark);
    };

    if (isPublic) return null;

    return (
        <button
            aria-label={isDark ? "Світла тема" : "Темна тема"}
            onClick={toggleTheme}
            // bottom-28, щоб не перекривало навбар
            className="fixed bottom-28 right-6 z-[100] flex h-11 w-11 items-center justify-center rounded-lg bg-slate-950 border border-slate-800 dark:bg-slate-50 dark:border-slate-200 transition-transform active:scale-95"
        >
            <motion.div
                initial={false}
                animate={{ rotate: isDark ? 180 : 0 }}
                transition={{ type: "spring", stiffness: 200, damping: 10 }}
                className="flex items-center justify-center"
            >
                {isDark ? (
                    <Sun className="h-5 w-5 text-slate-950" />
                ) : (
                    <Moon className="h-5 w-5 text-slate-50" />
                )}
            </motion.div>
        </button>
    );
}
