import { Navigate, Outlet, Link, useLocation } from "react-router-dom"
import { Home, MessageCircle, Trophy, User } from "lucide-react"
import { useEffect, useState } from "react"
import { useWebSocket } from "../contexts/WebSocketContext"
import { API_URL } from "@/lib/api"

const TABS = [
    { to: '/feed', label: 'Стрічка', Icon: Home },
    { to: '/chat', label: 'Чати', Icon: MessageCircle },
    { to: '/leaderboard', label: 'Топ', Icon: Trophy },
    { to: '/profile', label: 'Профіль', Icon: User },
]

export default function ProtectedRoute() {
    const token = localStorage.getItem("token")
    const userId = localStorage.getItem("userId")
    const location = useLocation()

    const [unreadChatCount, setUnreadChatCount] = useState(0)
    const { lastMessage } = useWebSocket()

    // Логіка підрахунку непрочитаних повідомлень для глобального навбару
    useEffect(() => {
        if (!token || !userId) return;
        fetch(`${API_URL}/users/${userId}/chats`, { headers: { "Authorization": `Bearer ${token}` } })
            .then(res => res.json())
            .then((data: any[]) => {
                if (Array.isArray(data)) {
                    const totalUnread = data.reduce((sum, chat) => sum + (chat.unread_count || 0), 0)
                    setUnreadChatCount(totalUnread)
                }
            }).catch(e => console.error(e))
    }, [token, userId])

    useEffect(() => {
        if (lastMessage) {
            if (lastMessage.type === "new_message" || (!lastMessage.type && lastMessage.sender_id)) {
                if (!window.location.pathname.includes(`/chat/${lastMessage.sender_id}`)) {
                    setUnreadChatCount(prev => prev + 1)
                }
            }
        }
    }, [lastMessage])

    // Якщо немає токена - викидаємо на логін
    if (!token) {
        return <Navigate to="/login" replace />
    }

    // ВИДАЛЕНО УМОВУ isDeepChat

    return (
        <>
            {/* Основний контент сторінки. Додаємо відступ знизу, щоб навбар не перекривав текст */}
            <div className="pb-24">
                <Outlet />
            </div>

            {/* Нижня навігація застосунку */}
            <nav aria-label="Розділи" className="fixed bottom-0 left-0 w-full bg-slate-50 dark:bg-slate-950 border-t border-slate-200 dark:border-slate-800 z-[100]" style={{ paddingBottom: 'env(safe-area-inset-bottom)' }}>
                <div className="max-w-md mx-auto px-2 grid grid-cols-4">
                    {TABS.map(({ to, label, Icon }) => {
                        const active = to === '/chat' ? location.pathname.startsWith('/chat') : location.pathname === to
                        return (
                            <Link key={to} to={to} aria-current={active ? 'page' : undefined}
                                  className={`relative flex flex-col items-center gap-1 pt-2.5 pb-2 min-h-[56px] transition-colors ${active ? 'text-slate-950 dark:text-slate-50' : 'text-slate-500 hover:text-slate-800 dark:text-slate-400 dark:hover:text-slate-200'}`}>
                                <span aria-hidden="true" className={`absolute top-0 h-0.5 w-8 rounded-full ${active ? 'bg-indigo-600 dark:bg-indigo-400' : 'bg-transparent'}`} />
                                <span className="relative">
                                    <Icon className="w-6 h-6" strokeWidth={active ? 2 : 1.75} />
                                    {to === '/chat' && unreadChatCount > 0 && (
                                        <span className="absolute -top-1.5 -right-2.5 bg-red-600 text-white text-xs font-medium h-[18px] min-w-[18px] flex items-center justify-center rounded-full px-1 border-2 border-slate-50 dark:border-slate-950">
                                            {unreadChatCount > 99 ? '99+' : unreadChatCount}
                                        </span>
                                    )}
                                </span>
                                <span className="text-xs font-medium">{label}</span>
                            </Link>
                        )
                    })}
                </div>
            </nav>
        </>
    )
}