import { AnimatePresence, motion } from 'framer-motion';
import { Activity, CreditCard, LayoutDashboard, MessageSquare, Sparkles, UserCircle } from 'lucide-react';
import { NavLink, Route, Routes, useLocation } from 'react-router-dom';
import { Shell } from './components/Shell.jsx';
import { AdminPage } from './pages/AdminPage.jsx';
import { ChatPage } from './pages/ChatPage.jsx';
import { HomePage } from './pages/HomePage.jsx';
import { PaymentPage } from './pages/PaymentPage.jsx';
import { UserCenterPage } from './pages/UserCenterPage.jsx';

const navItems = [
  { path: '/', label: '首页', icon: Sparkles },
  { path: '/chat', label: 'AI 聊天', icon: MessageSquare },
  { path: '/user', label: '用户中心', icon: UserCircle },
  { path: '/admin', label: '管理后台', icon: LayoutDashboard },
  { path: '/billing', label: '支付中心', icon: CreditCard },
];

function Navigation() {
  return (
    <header className="fixed left-0 right-0 top-0 z-40 border-b border-line bg-ink/55 backdrop-blur-2xl">
      <div className="mx-auto flex h-16 max-w-7xl items-center justify-between px-4 sm:px-6 lg:px-8">
        <NavLink to="/" className="flex items-center gap-3">
          <span className="relative grid size-9 place-items-center rounded-lg border border-white/10 bg-white/[0.06]">
            <Activity className="size-5 text-cyan" />
            <span className="absolute -right-1 -top-1 size-2.5 rounded-full bg-emerald animate-breath" />
          </span>
          <span className="hidden text-sm font-semibold tracking-wide text-white sm:block">Aurora API</span>
        </NavLink>

        <nav className="flex items-center gap-1 rounded-xl border border-line bg-white/[0.04] p-1">
          {navItems.map(({ path, label, icon: Icon }) => (
            <NavLink
              key={path}
              to={path}
              className={({ isActive }) =>
                `group flex items-center gap-2 rounded-lg px-2.5 py-2 text-xs transition sm:px-3 ${
                  isActive ? 'bg-white text-ink' : 'text-muted hover:bg-white/[0.07] hover:text-white'
                }`
              }
            >
              <Icon className="size-4" />
              <span className="hidden md:inline">{label}</span>
            </NavLink>
          ))}
        </nav>
      </div>
    </header>
  );
}

function AnimatedRoutes() {
  const location = useLocation();

  return (
    <AnimatePresence mode="wait">
      <motion.div
        key={location.pathname}
        initial={{ opacity: 0, y: 18, filter: 'blur(8px)' }}
        animate={{ opacity: 1, y: 0, filter: 'blur(0px)' }}
        exit={{ opacity: 0, y: -12, filter: 'blur(8px)' }}
        transition={{ duration: 0.28, ease: 'easeOut' }}
      >
        <Routes location={location}>
          <Route path="/" element={<HomePage />} />
          <Route path="/chat" element={<ChatPage />} />
          <Route path="/user" element={<UserCenterPage />} />
          <Route path="/admin" element={<AdminPage />} />
          <Route path="/billing" element={<PaymentPage />} />
        </Routes>
      </motion.div>
    </AnimatePresence>
  );
}

export default function App() {
  return (
    <Shell>
      <Navigation />
      <main className="mx-auto max-w-7xl px-4 pb-12 pt-24 sm:px-6 lg:px-8">
        <AnimatedRoutes />
      </main>
    </Shell>
  );
}
