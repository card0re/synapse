import { BrowserRouter as Router, Routes, Route, Navigate } from "react-router-dom"
import { Toaster } from "react-hot-toast"

import ProtectedRoute from "./components/ProtectedRoute"
import PublicRoute from "./components/PublicRoute"

import Login from "./pages/Login"
import Profile from "./pages/Profile"
import Admin from "./pages/Admin"
import Feed from "./pages/Feed"
import Register from "./pages/Register"
import PublicProfile from "./pages/PublicProfile"
import Landing from "./pages/Landing"
import ThemeToggle from "./components/ThemeToggle"
import Chat from './pages/Chat'
import Terms from "./pages/Terms"
import Privacy from "./pages/Privacy"
import Leaderboard from "./pages/Leaderboard"
import Premium from "./pages/Premium";
import SkillsIndex from "./pages/SkillsIndex"
import SkillCategory from "./pages/SkillCategory"
import { WebSocketProvider } from "./contexts/WebSocketContext"

export default function App() {
    return (
        <WebSocketProvider>
            <Router>
                <div className="min-h-screen text-slate-900 dark:text-slate-100 font-sans transition-colors duration-300 relative overflow-x-hidden">

                    <div className="fixed inset-0 pointer-events-none z-0 bg-slate-50 dark:bg-slate-950" />

                    {/* 👇 ОСНОВНИЙ КОНТЕНТ 👇 */}
                    <div className="relative z-10 flex flex-col min-h-screen">

                        <ThemeToggle/>

                        <Toaster
                            position="top-center"
                            reverseOrder={false}
                            toastOptions={{
                                className: 'dark:bg-slate-800 dark:text-white',
                                duration: 4000,
                            }}
                        />

                        <Routes>
                            {/* Публічні сторінки (без навбару) */}
                            <Route element={<PublicRoute />}>
                                <Route path="/" element={<Landing />} />
                                <Route path="/login" element={<Login />} />
                                <Route path="/register" element={<Register />} />
                            </Route>

                            {/* Сторінки напрямків — поза обома guard'ами: PublicRoute
                                відкидає авторизованих на /feed, а ці сторінки мають
                                відкриватися будь-кому, зокрема з пошуку. */}
                            <Route path="/skills" element={<SkillsIndex />} />
                            <Route path="/skills/:slug" element={<SkillCategory />} />
                            <Route path="/terms" element={<Terms />} />
                            <Route path="/privacy" element={<Privacy />} />

                            {/* Захищені сторінки (з нижнім навбаром) */}
                            <Route element={<ProtectedRoute />}>
                                <Route path="/feed" element={<Feed />} />
                                <Route path="/profile" element={<Profile />} />
                                <Route path="/chat" element={<Chat />} />
                                <Route path="/chat/:partnerId" element={<Chat />} />
                                <Route path="/user/:id" element={<PublicProfile />} />
                                <Route path="/admin" element={<Admin />} />
                                <Route path="/leaderboard" element={<Leaderboard />} />
                                <Route path="/premium" element={<Premium />} />
                            </Route>

                            <Route path="*" element={<Navigate to="/" replace />} />
                        </Routes>
                    </div>
                </div>
            </Router>
        </WebSocketProvider>
    )
}