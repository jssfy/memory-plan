import { useState } from 'react';
import { useAuth } from './hooks/useAuth';
import { PricingPage } from './pages/PricingPage';
import { DashboardPage } from './pages/DashboardPage';
import { AuthModal } from './components/ui/AuthModal';
import { LayoutDashboard, CreditCard, LogOut, LogIn } from 'lucide-react';

type Page = 'pricing' | 'dashboard';

export default function App() {
  const { user, isAuthenticated, login, register, logout } = useAuth();
  const [page, setPage] = useState<Page>('pricing');
  const [showAuth, setShowAuth] = useState(false);

  return (
    <div className="min-h-screen bg-gray-50">
      {/* Navigation */}
      <nav className="border-b border-gray-200 bg-white">
        <div className="mx-auto flex max-w-7xl items-center justify-between px-4 py-4 sm:px-6 lg:px-8">
          <div className="flex items-center gap-8">
            <h1
              className="cursor-pointer text-xl font-bold text-gray-900"
              onClick={() => setPage('pricing')}
            >
              MemoryPlan
            </h1>
            <div className="hidden items-center gap-1 sm:flex">
              <button
                onClick={() => setPage('pricing')}
                className={`flex items-center gap-1.5 rounded-lg px-3 py-2 text-sm font-medium transition-colors ${
                  page === 'pricing'
                    ? 'bg-gray-100 text-gray-900'
                    : 'text-gray-500 hover:text-gray-700'
                }`}
              >
                <CreditCard size={16} />
                Pricing
              </button>
              {isAuthenticated && (
                <button
                  onClick={() => setPage('dashboard')}
                  className={`flex items-center gap-1.5 rounded-lg px-3 py-2 text-sm font-medium transition-colors ${
                    page === 'dashboard'
                      ? 'bg-gray-100 text-gray-900'
                      : 'text-gray-500 hover:text-gray-700'
                  }`}
                >
                  <LayoutDashboard size={16} />
                  Dashboard
                </button>
              )}
            </div>
          </div>

          <div className="flex items-center gap-3">
            {isAuthenticated ? (
              <>
                <span className="text-sm text-gray-600">{user?.email}</span>
                <button
                  onClick={logout}
                  className="flex items-center gap-1.5 rounded-lg border border-gray-300 px-3 py-2 text-sm font-medium text-gray-700 hover:bg-gray-50"
                >
                  <LogOut size={16} />
                  Sign out
                </button>
              </>
            ) : (
              <button
                onClick={() => setShowAuth(true)}
                className="flex items-center gap-1.5 rounded-lg bg-gray-900 px-4 py-2 text-sm font-medium text-white hover:bg-gray-800"
              >
                <LogIn size={16} />
                Sign in
              </button>
            )}
          </div>
        </div>
      </nav>

      {/* Page Content */}
      {page === 'pricing' && (
        <PricingPage
          isAuthenticated={isAuthenticated}
          onNeedAuth={() => setShowAuth(true)}
          onSubscribed={() => setPage('dashboard')}
        />
      )}
      {page === 'dashboard' && user && (
        <DashboardPage user={user} onNavigatePricing={() => setPage('pricing')} />
      )}

      {/* Auth Modal */}
      {showAuth && (
        <AuthModal
          onClose={() => setShowAuth(false)}
          onLogin={async (email, password) => { await login(email, password); }}
          onRegister={async (email, password, name) => { await register(email, password, name); }}
        />
      )}
    </div>
  );
}
