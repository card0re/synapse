// Заглушка аватара: ініціали в SVG data-URI. Раніше тут був ui-avatars.com, і
// ім'я кожного користувача (зокрема дітей) йшло на сторонній сервіс.
export function avatarFallback(name?: string | null): string {
    const initials = (name || "?")
        .trim()
        .split(/\s+/)
        .slice(0, 2)
        .map((w) => w[0]?.toUpperCase() ?? "")
        .join("")
        .replace(/[<>&"']/g, "") || "?"
    const svg = `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 64 64"><rect width="64" height="64" fill="#e1e8fa"/><text x="32" y="33" dy=".35em" text-anchor="middle" font-family="system-ui,sans-serif" font-size="24" font-weight="500" fill="#1a41a8">${initials}</text></svg>`
    return `data:image/svg+xml,${encodeURIComponent(svg)}`
}
