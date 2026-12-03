import { useState } from "react"
import { Link, useLocation } from "react-router-dom"
import { Menu, X } from "lucide-react"
import "@/landing.css"

export function Arrow() {
    return (
        <svg width="16" height="16" viewBox="0 0 16 16" fill="none" aria-hidden="true">
            <path d="M3 8h9.5M8.5 4l4 4-4 4" stroke="currentColor" strokeWidth="1.6" strokeLinecap="round" strokeLinejoin="round" />
        </svg>
    )
}

const LINKS: [string, string][] = [
    ["Напрямки", "/skills"],
    ["Як це працює", "/#yak-pracuye"],
    ["Безпека", "/#bezpeka"],
    ["Питання", "/#faq"],
]

function NavLink({ label, to, className }: { label: string; to: string; className?: string }) {
    const { pathname } = useLocation()
    // Якорі лендингу — звичайні <a>: React Router не прокручує до hash
    return to.includes("#") ? (
        <a href={to} className={className}>{label}</a>
    ) : (
        <Link to={to} className={className} aria-current={pathname === to ? "page" : undefined}>{label}</Link>
    )
}

export function SiteNav() {
    const [open, setOpen] = useState(false)

    return (
        <>
            <header className="nav lp-nav">
                <div className="wrap lp-wrap">
                    <Link to="/" className="nav__logo lp-wordmark" aria-label="Synapse, на головну">synapse</Link>
                    <nav className="lp-nav__links" aria-label="Розділи">
                        {LINKS.map(([label, to]) => <NavLink key={to} label={label} to={to} className="lp-link" />)}
                    </nav>
                    <div className="nav__actions lp-nav__end">
                        <Link to="/login" className="lp-link lp-nav__signin" style={{ fontSize: 15, fontWeight: 500 }}>Увійти</Link>
                        <Link to="/register" className="btn lp-btn lp-btn--primary">Створити акаунт</Link>
                        <button
                            type="button"
                            className="nav__toggle lp-nav__toggle"
                            aria-expanded={open}
                            aria-controls="lp-sheet"
                            aria-label={open ? "Закрити меню" : "Відкрити меню"}
                            onClick={() => setOpen((o) => !o)}
                        >
                            {open ? <X size={20} /> : <Menu size={20} />}
                        </button>
                    </div>
                </div>
            </header>
            <div id="lp-sheet" className="lp-sheet" data-open={open} onClick={() => setOpen(false)}>
                {LINKS.map(([label, to]) => <NavLink key={to} label={label} to={to} />)}
                <Link to="/login">Увійти</Link>
                <Link to="/register" className="btn lp-btn lp-btn--primary">Створити акаунт</Link>
            </div>
        </>
    )
}

export function FooterDirectory() {
    return (
        <div className="lp-foot">
            <div className="lp-foot__brand">
                <Link to="/" className="lp-wordmark">synapse</Link>
                <p className="lp-soft">Освітня ініціатива з Ірпеня. Учні навчають одне одного онлайн і рахують час, а не гроші.</p>
            </div>
            <div className="lp-foot__col">
                <h3>Платформа</h3>
                <ul>
                    <li><Link to="/skills" className="lp-link">Напрямки</Link></li>
                    <li><a href="/#yak-pracuye" className="lp-link">Як це працює</a></li>
                    <li><a href="/#faq" className="lp-link">Питання</a></li>
                </ul>
            </div>
            <div className="lp-foot__col">
                <h3>Акаунт</h3>
                <ul>
                    <li><Link to="/login" className="lp-link">Увійти</Link></li>
                    <li><Link to="/register" className="lp-link">Реєстрація</Link></li>
                </ul>
            </div>
            <div className="lp-foot__col">
                <h3>Документи</h3>
                <ul>
                    <li><Link to="/terms" className="lp-link">Правила</Link></li>
                    <li><Link to="/privacy" className="lp-link">Конфіденційність</Link></li>
                </ul>
            </div>
            <p className="lp-foot__legal">© {new Date().getFullYear()} Освітня ініціатива Synapse, Ірпінь</p>
        </div>
    )
}
