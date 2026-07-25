import { useState } from 'react'
import { motion, AnimatePresence } from 'framer-motion'
import { useAuth } from '../auth/AuthContext'
import { Shield, Key, Fingerprint, Lock } from 'lucide-react'

const glowVariants = {
  initial: { opacity: 0, scale: 0.8 },
  animate: { opacity: 0.15, scale: 1.2, transition: { duration: 3, repeat: Infinity, repeatType: 'reverse' as const } },
}

export function LoginPage() {
  const { login, error, loading: authLoading } = useAuth()
  const [username, setUsername] = useState('')
  const [password, setPassword] = useState('')
  const [mfa, setMfa] = useState('')
  const [activeTab, setActiveTab] = useState<'signin' | '2fa'>('signin')

  const handleLogin = async (e: React.FormEvent) => {
    e.preventDefault()
    await login(username, password, mfa)
  }

  return (
    <div className="min-h-screen bg-narad-bg flex items-center justify-center p-4 relative overflow-hidden">
      {/* Animated background glow */}
      <motion.div
        className="absolute w-[600px] h-[600px] rounded-full bg-blue-500/20 blur-[120px] -top-40 -left-40"
        variants={glowVariants} initial="initial" animate="animate"
      />
      <motion.div
        className="absolute w-[400px] h-[400px] rounded-full bg-purple-500/15 blur-[100px] -bottom-20 -right-20"
        variants={glowVariants} initial="initial" animate={{ ...glowVariants.animate, opacity: [0.1, 0.2, 0.1] }}
      />

      <motion.div
        initial={{ opacity: 0, y: 20 }}
        animate={{ opacity: 1, y: 0 }}
        transition={{ duration: 0.6, ease: [0.16, 1, 0.3, 1] }}
        className="w-full max-w-md relative z-10"
      >
        {/* Logo */}
        <motion.div
          initial={{ opacity: 0, scale: 0.8 }}
          animate={{ opacity: 1, scale: 1 }}
          transition={{ delay: 0.2, duration: 0.5 }}
          className="text-center mb-8"
        >
          <motion.div
            whileHover={{ scale: 1.05, rotate: [0, -5, 5, 0] }}
            transition={{ duration: 0.3 }}
            className="inline-flex items-center justify-center w-20 h-20 rounded-2xl bg-gradient-to-br from-blue-600 to-purple-600 mb-4 shadow-lg shadow-blue-500/25"
          >
            <Shield size={36} className="text-white" />
          </motion.div>
          <motion.h1
            initial={{ opacity: 0 }}
            animate={{ opacity: 1 }}
            transition={{ delay: 0.4 }}
            className="text-3xl font-bold text-white tracking-tight"
          >
            Narad Engine
          </motion.h1>
          <motion.p
            initial={{ opacity: 0 }}
            animate={{ opacity: 1 }}
            transition={{ delay: 0.5 }}
            className="text-gray-400 mt-1 text-sm"
          >
            AlgoIQ Universal Connectivity Platform
          </motion.p>
        </motion.div>

        {/* Card */}
        <motion.div
          initial={{ opacity: 0, y: 20 }}
          animate={{ opacity: 1, y: 0 }}
          transition={{ delay: 0.3, duration: 0.5 }}
          className="bg-gray-900/80 backdrop-blur-xl border border-gray-800/50 rounded-2xl p-6 shadow-2xl shadow-black/50"
        >
          {/* Tabs */}
          <div className="flex mb-6 border-b border-gray-800">
            {[
              { id: 'signin' as const, label: 'Sign In', icon: Lock },
              { id: '2fa' as const, label: '2FA Verify', icon: Fingerprint },
            ].map(tab => (
              <button
                key={tab.id}
                onClick={() => setActiveTab(tab.id)}
                className={`flex-1 pb-3 text-sm font-medium flex items-center justify-center gap-2 transition-all relative ${
                  activeTab === tab.id ? 'text-blue-400' : 'text-gray-500 hover:text-gray-300'
                }`}
              >
                <tab.icon size={14} />
                {tab.label}
                {activeTab === tab.id && (
                  <motion.div
                    layoutId="activeTab"
                    className="absolute bottom-0 left-0 right-0 h-0.5 bg-gradient-to-r from-blue-500 to-purple-500 rounded-full"
                  />
                )}
              </button>
            ))}
          </div>

          <AnimatePresence mode="wait">
            <motion.form
              key={activeTab}
              initial={{ opacity: 0, x: activeTab === 'signin' ? -20 : 20 }}
              animate={{ opacity: 1, x: 0 }}
              exit={{ opacity: 0, x: activeTab === 'signin' ? 20 : -20 }}
              transition={{ duration: 0.2 }}
              onSubmit={handleLogin}
              className="space-y-4"
            >
              {/* Username */}
              <motion.div
                initial={{ opacity: 0, y: 10 }}
                animate={{ opacity: 1, y: 0 }}
                transition={{ delay: 0.1 }}
              >
                <label className="block text-xs font-medium text-gray-400 mb-1.5 uppercase tracking-wider">
                  Username
                </label>
                <motion.input
                  whileFocus={{ scale: 1.01 }}
                  type="text"
                  value={username}
                  onChange={e => setUsername(e.target.value.toUpperCase())}
                  placeholder="Enter username"
                  className="w-full px-3 py-2.5 bg-gray-800/50 border border-gray-700/50 rounded-lg text-white text-sm
                    placeholder-gray-500 focus:outline-none focus:border-blue-500 focus:ring-1 focus:ring-blue-500/30
                    transition-all"
                  autoFocus
                />
              </motion.div>

              {/* Password */}
              <motion.div
                initial={{ opacity: 0, y: 10 }}
                animate={{ opacity: 1, y: 0 }}
                transition={{ delay: 0.15 }}
              >
                <label className="block text-xs font-medium text-gray-400 mb-1.5 uppercase tracking-wider">
                  Password
                </label>
                <div className="relative">
                  <motion.input
                    whileFocus={{ scale: 1.01 }}
                    type="password"
                    value={password}
                    onChange={e => setPassword(e.target.value)}
                    placeholder="Enter password"
                    className="w-full px-3 py-2.5 bg-gray-800/50 border border-gray-700/50 rounded-lg text-white text-sm
                      placeholder-gray-500 focus:outline-none focus:border-blue-500 focus:ring-1 focus:ring-blue-500/30
                      transition-all pr-10"
                  />
                  <Key size={14} className="absolute right-3 top-1/2 -translate-y-1/2 text-gray-500" />
                </div>
              </motion.div>

              {/* 2FA Code */}
              <motion.div
                initial={{ opacity: 0, y: 10 }}
                animate={{ opacity: 1, y: 0 }}
                transition={{ delay: 0.2 }}
              >
                <label className="block text-xs font-medium text-gray-400 mb-1.5 uppercase tracking-wider">
                  Two-Factor Authentication Code
                </label>
                <div className="relative">
                  <motion.input
                    whileFocus={{ scale: 1.01 }}
                    type="text"
                    value={mfa}
                    onChange={e => setMfa(e.target.value)}
                    placeholder="••••••"
                    maxLength={6}
                    className="w-full px-3 py-2.5 bg-gray-800/50 border border-gray-700/50 rounded-lg text-white text-sm
                      placeholder-gray-500 focus:outline-none focus:border-purple-500 focus:ring-1 focus:ring-purple-500/30
                      tracking-[0.4em] text-center text-lg font-mono transition-all"
                  />
                  <Fingerprint size={14} className="absolute right-3 top-1/2 -translate-y-1/2 text-gray-500" />
                </div>
              </motion.div>

              {/* Error */}
              <AnimatePresence>
                {error && (
                  <motion.div
                    initial={{ opacity: 0, height: 0 }}
                    animate={{ opacity: 1, height: 'auto' }}
                    exit={{ opacity: 0, height: 0 }}
                    className="bg-red-500/10 border border-red-500/30 rounded-lg px-3 py-2 text-red-400 text-xs overflow-hidden"
                  >
                    {error}
                  </motion.div>
                )}
              </AnimatePresence>

              {/* Submit */}
              <motion.button
                type="submit"
                disabled={authLoading || !username || !password || !mfa}
                whileHover={{ scale: 1.01 }}
                whileTap={{ scale: 0.98 }}
                className="w-full py-2.5 bg-gradient-to-r from-blue-600 to-purple-600 hover:from-blue-500 hover:to-purple-500
                  disabled:from-gray-700 disabled:to-gray-700 disabled:text-gray-500 disabled:cursor-not-allowed
                  text-white font-medium rounded-lg text-sm transition-all flex items-center justify-center gap-2
                  shadow-lg shadow-blue-500/20"
              >
                {authLoading ? (
                  <>
                    <motion.svg
                      animate={{ rotate: 360 }}
                      transition={{ duration: 1, repeat: Infinity, ease: 'linear' }}
                      className="w-4 h-4" viewBox="0 0 24 24"
                    >
                      <circle className="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" strokeWidth="4" fill="none" />
                      <path className="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8v4a4 4 0 00-4 4H4z" />
                    </motion.svg>
                    Authenticating...
                  </>
                ) : (
                  <>
                    <Lock size={14} />
                    Sign In
                  </>
                )}
              </motion.button>
            </motion.form>
          </AnimatePresence>

          {/* Help text */}
          <div className="mt-4 pt-4 border-t border-gray-800/50 text-center">
            <p className="text-xs text-gray-600">
              Protected by Narad Security Engine  •  mTLS 1.3  •  Zero Trust Architecture
            </p>
          </div>
        </motion.div>

        {/* Footer */}
        <motion.p
          initial={{ opacity: 0 }}
          animate={{ opacity: 1 }}
          transition={{ delay: 0.8 }}
          className="text-center text-xs text-gray-600 mt-6"
        >
          AlgoIQ Software Solutions Pvt. Ltd.  •  v1.0.0-rc1
        </motion.p>
      </motion.div>
    </div>
  )
}
