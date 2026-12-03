import { SiteNav, FooterDirectory } from "@/components/SiteChrome"

// Каркас публічних сторінок напрямків. Ці сторінки живуть поза
// PublicRoute/ProtectedRoute: PublicRoute відкидає авторизованих на /feed,
// а тут сторінка має відкриватися будь-кому.
export default function PublicShell({ children }: { children: React.ReactNode }) {
    return (
        <div className="lp">
            <SiteNav />
            <main className="lp-page">{children}</main>
            <footer className="lp-simplefoot">
                <div className="wrap lp-wrap">
                    <FooterDirectory />
                </div>
            </footer>
        </div>
    )
}
