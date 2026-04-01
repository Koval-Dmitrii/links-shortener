import { useState, useCallback } from 'react';
import { motion, AnimatePresence } from 'framer-motion';
import { shortenUrl } from './lib/api';

function CopyIcon() {
  return (
    <svg className="w-5 h-5" fill="none" viewBox="0 0 24 24" stroke="currentColor">
      <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M8 16H6a2 2 0 01-2-2V6a2 2 0 012-2h8a2 2 0 012 2v2m-6 12h8a2 2 0 002-2v-8a2 2 0 00-2-2h-8a2 2 0 00-2 2v8a2 2 0 002 2z" />
    </svg>
  );
}

function CheckIcon() {
  return (
    <svg className="w-5 h-5" fill="none" viewBox="0 0 24 24" stroke="currentColor">
      <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M5 13l4 4L19 7" />
    </svg>
  );
}

function CloseIcon() {
  return (
    <svg className="w-5 h-5" fill="none" viewBox="0 0 24 24" stroke="currentColor">
      <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M6 18L18 6M6 6l12 12" />
    </svg>
  );
}

function DecorativeBlob({ className }: { className: string }) {
  return (
    <motion.div
      className={`absolute rounded-full blur-3xl opacity-20 ${className}`}
      animate={{
        scale: [1, 1.1, 1],
        opacity: [0.15, 0.25, 0.15],
      }}
      transition={{
        duration: 6,
        repeat: Infinity,
        ease: 'easeInOut',
      }}
    />
  );
}

function App() {
  const [url, setUrl] = useState('');
  const [shortUrl, setShortUrl] = useState<string | null>(null);
  const [error, setError] = useState<string | null>(null);
  const [loading, setLoading] = useState(false);
  const [copied, setCopied] = useState(false);
  const [showApiDocs, setShowApiDocs] = useState(false);

  const handleSubmit = useCallback(async (e: React.FormEvent) => {
    e.preventDefault();
    
    if (!url.trim()) {
      setError('Пожалуйста, введите ссылку');
      return;
    }

    setLoading(true);
    setError(null);
    setShortUrl(null);

    try {
      const result = await shortenUrl(url);
      setShortUrl(result.short_url);
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Произошла ошибка');
    } finally {
      setLoading(false);
    }
  }, [url]);

  const handleCopy = useCallback(async () => {
    if (!shortUrl) return;
    
    try {
      await navigator.clipboard.writeText(shortUrl);
      setCopied(true);
      setTimeout(() => setCopied(false), 2000);
    } catch {
      const input = document.createElement('input');
      input.value = shortUrl;
      document.body.appendChild(input);
      input.select();
      document.execCommand('copy');
      document.body.removeChild(input);
      setCopied(true);
      setTimeout(() => setCopied(false), 2000);
    }
  }, [shortUrl]);

  const handleReset = useCallback(() => {
    setUrl('');
    setShortUrl(null);
    setError(null);
  }, []);

  return (
    <div className="min-h-screen flex flex-col bg-gradient-to-b from-slate-50 via-white to-slate-50 relative overflow-hidden">
      {/* Decorative blobs */}
      <DecorativeBlob className="top-20 -left-32 w-96 h-96 bg-blue-400" />
      <DecorativeBlob className="bottom-0 -right-32 w-96 h-96 bg-blue-300" />
      
      {/* Main layout */}
      <main className="relative z-10 flex-1">
        <div className="grid grid-cols-1 lg:grid-cols-2 gap-12 px-6 py-12 md:py-20 max-w-7xl mx-auto">
          {/* Left side: Hero content */}
          <motion.div
            initial={{ opacity: 0, y: 20 }}
            animate={{ opacity: 1, y: 0 }}
            transition={{ duration: 0.6 }}
            className="flex flex-col justify-center space-y-8"
          >
            <div className="space-y-6">
              <h1 className="text-5xl lg:text-6xl font-bold text-gray-900 leading-tight">
                Короткие ссылки для всех
              </h1>
              
              <p className="text-lg text-gray-600 leading-relaxed max-w-md">
                Преобразуйте длинные URL в компактные коды. Поделитесь в социальных сетях, мессенджерах и письмах — без громоздких адресов.
              </p>
            </div>

            {/* Features list */}
            <div className="space-y-4">
              {[
                { icon: '⚡', title: 'Мгновенно', desc: 'Одна ссылка — один код' },
                { icon: '🔗', title: 'Компактно', desc: 'Короче в несколько раз' },
                { icon: '♾️', title: 'Надёжно', desc: 'Защищено криптографией' }
              ].map((item, i) => (
                <motion.div
                  key={i}
                  initial={{ opacity: 0, x: -20 }}
                  animate={{ opacity: 1, x: 0 }}
                  transition={{ delay: 0.2 + i * 0.1 }}
                  className="flex items-start gap-4"
                >
                  <span className="text-2xl">{item.icon}</span>
                  <div>
                    <div className="font-semibold text-gray-900">{item.title}</div>
                    <div className="text-sm text-gray-500">{item.desc}</div>
                  </div>
                </motion.div>
              ))}
            </div>
          </motion.div>

          {/* Right side: Form card */}
          <motion.div
            initial={{ opacity: 0, scale: 0.95 }}
            animate={{ opacity: 1, scale: 1 }}
            transition={{ delay: 0.2 }}
            className="flex flex-col justify-center"
          >
            <div className="relative">
              <div className="absolute -inset-1 bg-gradient-to-r from-blue-200 to-blue-100 rounded-3xl blur-2xl opacity-30" />
              
              <div className="relative bg-white/80 backdrop-blur-xl rounded-3xl shadow-2xl border border-blue-100/50 p-8 md:p-10">
                <h2 className="text-2xl font-bold text-gray-900 mb-2">Создать короткую ссылку</h2>
                <p className="text-gray-500 text-sm mb-8">Вставьте длинную ссылку, получите короткую</p>
                
                <form onSubmit={handleSubmit} className="space-y-4">
                  <div className="space-y-2">
                    <label className="block text-sm font-medium text-gray-700">Ваша ссылка</label>
                    <input
                      type="url"
                      value={url}
                      onChange={(e) => setUrl(e.target.value)}
                      placeholder="https://example.com/very/long/url"
                      className="w-full px-5 py-3 border border-gray-200 rounded-xl focus:outline-none focus:ring-2 focus:ring-blue-500 focus:border-transparent transition-all text-gray-900 placeholder-gray-400 bg-white"
                      disabled={loading}
                    />
                  </div>

                  <button
                    type="submit"
                    disabled={loading}
                    className="w-full px-6 py-3 bg-gradient-to-r from-blue-600 to-blue-500 text-white font-semibold rounded-xl hover:shadow-lg hover:shadow-blue-500/30 transition-all disabled:opacity-50 disabled:cursor-not-allowed flex items-center justify-center gap-2"
                  >
                    {loading ? (
                      <>
                        <svg className="animate-spin h-5 w-5" viewBox="0 0 24 24">
                          <circle className="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" strokeWidth="4" fill="none" />
                          <path className="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4zm2 5.291A7.962 7.962 0 014 12H0c0 3.042 1.135 5.824 3 7.938l3-2.647z" />
                        </svg>
                        <span>Создаём...</span>
                      </>
                    ) : (
                      <>
                        <span>⚡</span>
                        <span>Сократить ссылку</span>
                      </>
                    )}
                  </button>
                </form>

                <AnimatePresence>
                  {error && (
                    <motion.div
                      initial={{ opacity: 0, height: 0 }}
                      animate={{ opacity: 1, height: 'auto' }}
                      exit={{ opacity: 0, height: 0 }}
                      className="mt-4 p-4 bg-red-50 border border-red-200 rounded-xl text-red-600 text-sm flex items-start gap-3"
                    >
                      <span className="text-lg">⚠️</span>
                      <span>{error}</span>
                    </motion.div>
                  )}
                </AnimatePresence>

                <AnimatePresence>
                  {shortUrl && (
                    <motion.div
                      initial={{ opacity: 0, height: 0 }}
                      animate={{ opacity: 1, height: 'auto' }}
                      exit={{ opacity: 0, height: 0 }}
                      className="mt-6 space-y-4"
                    >
                      <div className="p-4 bg-gradient-to-br from-green-50 to-emerald-50 border border-green-100 rounded-xl">
                        <p className="text-xs font-semibold text-green-600 uppercase tracking-wide mb-3">✓ Готово!</p>
                        <div className="flex items-center gap-3 mb-3">
                          <a
                            href={shortUrl}
                            target="_blank"
                            rel="noopener noreferrer"
                            className="flex-1 font-mono text-blue-600 font-semibold hover:underline break-all text-sm md:text-base"
                          >
                            {shortUrl}
                          </a>
                        </div>
                        <button
                          onClick={handleCopy}
                          className="w-full flex items-center justify-center gap-2 px-4 py-2 bg-white border border-green-200 rounded-lg hover:bg-green-50 transition-colors text-gray-700 font-medium"
                        >
                          {copied ? (
                            <>
                              <CheckIcon />
                              <span>Скопировано в буфер!</span>
                            </>
                          ) : (
                            <>
                              <CopyIcon />
                              <span>Копировать ссылку</span>
                            </>
                          )}
                        </button>
                      </div>
                      <button
                        onClick={handleReset}
                        className="w-full text-blue-600 hover:text-blue-700 font-medium py-2 transition-colors"
                      >
                        ↻ Сократить ещё одну ссылку
                      </button>
                    </motion.div>
                  )}
                </AnimatePresence>
              </div>
            </div>
          </motion.div>
        </div>
      </main>

      {/* Footer - always at bottom */}
      <footer className="relative z-10 border-t border-gray-200/50 bg-white/70 backdrop-blur-sm">
        <div className="max-w-7xl mx-auto px-6 py-4 flex items-center justify-between">
          <p className="text-gray-400 text-sm">Links Shortener — Go + PostgreSQL</p>
          <button
            onClick={() => setShowApiDocs(true)}
            className="text-gray-500 hover:text-gray-700 transition-colors text-sm"
          >
            API
          </button>
        </div>
      </footer>

      {/* API Docs Slide-in Panel */}
      <AnimatePresence>
        {showApiDocs && (
          <>
            <motion.div
              initial={{ opacity: 0 }}
              animate={{ opacity: 1 }}
              exit={{ opacity: 0 }}
              transition={{ duration: 0.2 }}
              className="fixed inset-0 z-40 bg-black/30"
              onClick={() => setShowApiDocs(false)}
            />
            <motion.div
              initial={{ x: '100%' }}
              animate={{ x: 0 }}
              exit={{ x: '100%' }}
              transition={{ type: 'spring', damping: 30, stiffness: 300 }}
              className="fixed top-0 right-0 bottom-0 z-50 w-full max-w-md bg-white shadow-2xl flex flex-col"
            >
              {/* Header */}
              <div className="flex items-center justify-between px-6 py-4 border-b border-gray-100">
                <h3 className="text-lg font-semibold text-gray-900">API</h3>
                <button
                  onClick={() => setShowApiDocs(false)}
                  className="p-2 text-gray-400 hover:text-gray-600 hover:bg-gray-100 rounded-lg transition-colors"
                >
                  <CloseIcon />
                </button>
              </div>

              {/* Content */}
              <div className="flex-1 overflow-y-auto p-6 space-y-6">
                <div className="space-y-3">
                  <h4 className="font-medium text-gray-900">Создать ссылку</h4>
                  <div className="bg-gray-900 text-gray-100 rounded-lg p-4 font-mono text-xs overflow-x-auto">
                    <pre>{`POST /api/v1/shorten
Content-Type: application/json

{"url": "https://example.com/..."}

→ {"code": "abc123", "short_url": "..."}`}</pre>
                  </div>
                </div>

                <div className="space-y-3">
                  <h4 className="font-medium text-gray-900">Получить оригинал</h4>
                  <div className="bg-gray-900 text-gray-100 rounded-lg p-4 font-mono text-xs overflow-x-auto">
                    <pre>{`GET /api/v1/resolve?code=abc123

→ {"url": "https://example.com/..."}`}</pre>
                  </div>
                </div>

                <div className="space-y-3">
                  <h4 className="font-medium text-gray-900">cURL</h4>
                  <div className="bg-gray-900 text-gray-100 rounded-lg p-4 font-mono text-xs overflow-x-auto">
                    <pre>{`curl -X POST http://localhost:8080/api/v1/shorten \\
  -H "Content-Type: application/json" \\
  -d '{"url":"https://example.com"}'`}</pre>
                  </div>
                </div>

                <div className="text-xs text-gray-500 pt-4 border-t border-gray-100">
                  Редирект: <code className="bg-gray-100 px-1.5 py-0.5 rounded">GET /{'{code}'}</code> → 302 на оригинальный URL
                </div>
              </div>
            </motion.div>
          </>
        )}
      </AnimatePresence>
    </div>
  );
}

export default App;
