/**
 * 管理端路由冒烟：在已登录的浏览器上下文里由 CDP 注入执行，
 * 或本地：node scripts/admin/smoke-routes.mjs（需已登录 cookie，一般用浏览器侧执行）。
 *
 * 本文件导出路径清单，供浏览器 Runtime.evaluate 加载。
 */
export const CRITICAL = [
  '/dashboard',
  '/finance/dashboard',
  '/users',
  '/users/sessions',
  '/finance/welfare-pool',
  '/cs/inbox',
  '/cs/config',
  '/system/health',
  '/system/roles',
  '/system/staff',
]

/** 在页面里执行：遍历 paths，记录白屏 / React 错误 */
export const SMOKE_FN = String.raw`
async function smokeAdminRoutes(paths) {
  const base = (document.querySelector('base')?.href) || (location.origin + '/ugb-admin/');
  const errs = [];
  const onErr = (e) => errs.push({ type: 'error', msg: String(e.message || e.error), path: location.pathname });
  const onRej = (e) => errs.push({ type: 'rej', msg: String(e.reason && (e.reason.message || e.reason)), path: location.pathname });
  window.addEventListener('error', onErr);
  window.addEventListener('unhandledrejection', onRej);
  const results = [];
  for (const p of paths) {
    const beforeErrs = errs.length;
    history.pushState({}, '', new URL(p.replace(/^\//, ''), base).pathname);
    window.dispatchEvent(new PopStateEvent('popstate'));
    await new Promise((r) => setTimeout(r, 700));
    const root = document.getElementById('root');
    const blank = !root || root.childElementCount === 0 || !(root.innerText || '').trim();
    const pageOk = !!document.querySelector('.page, .dt, .login, .cs, .route-fallback');
    const newErrs = errs.slice(beforeErrs);
    results.push({
      path: p,
      blank,
      pageOk,
      textLen: (root?.innerText || '').length,
      errors: newErrs.map((e) => e.msg).slice(0, 3),
      ok: !blank && pageOk && newErrs.length === 0,
    });
  }
  window.removeEventListener('error', onErr);
  window.removeEventListener('unhandledrejection', onRej);
  return {
    passed: results.filter((r) => r.ok).length,
    failed: results.filter((r) => !r.ok),
    total: results.length,
    results,
  };
}
`