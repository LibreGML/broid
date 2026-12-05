export type DownloadStats = {
  clicks: number;
  counted?: boolean;
};

// 统计只走站点网关：/ugb-api 反代到服务端 /api/ugb/office/*（#62.3）。
// 读接口限流 120 次/分钟/IP，写接口 30 次/分钟/IP 且按唯一 IP 去重；
// 两者都不需要登录，官网是公开页面，统计也不含任何用户数据，
// 因此显式 credentials: "omit"，不把管理端 Cookie 带进公开接口。
const API_BASE = "/ugb-api";
const POLL_INTERVAL_MS = 5000;

type Envelope<T> = {
  data?: T;
  error?: { message?: string };
};

function parseStats(payload: unknown): DownloadStats | null {
  if (!payload || typeof payload !== "object") return null;
  const raw = payload as { clicks?: unknown; counted?: unknown };
  let clicks: number | null = null;
  if (typeof raw.clicks === "number" && Number.isFinite(raw.clicks) && raw.clicks >= 0) {
    clicks = Math.floor(raw.clicks);
  } else if (typeof raw.clicks === "string" && /^\d+$/.test(raw.clicks)) {
    clicks = Number(raw.clicks);
  }
  if (clicks == null) return null;
  return {
    clicks,
    counted: raw.counted === true,
  };
}

export async function fetchDownloadStats(
  signal?: AbortSignal,
): Promise<DownloadStats | null> {
  try {
    const res = await fetch(`${API_BASE}/api/ugb/office/download-stats`, {
      method: "GET",
      credentials: "omit",
      cache: "no-store",
      signal,
    });
    if (!res.ok) return null;
    const body = (await res.json()) as Envelope<DownloadStats>;
    return parseStats(body.data);
  } catch {
    return null;
  }
}

// ---- 共享轮询：三个下载入口只跑一次轮询（#62.2）----
// 每个按钮各自 setInterval 时，同一页面就有 3 条请求叠加，服务端限流被自己人打满。
// 这里把「谁在轮询」收口到一个订阅表：第一个订阅者启动，最后一个退订时停止，
// 并且只在页面可见时轮询；切到后台标签页停表，回来先补一次再继续。

type Listener = (stats: DownloadStats | null) => void;

const listeners = new Set<Listener>();
let current: DownloadStats | null = null;
let pollTimer: number | null = null;
let pollCtrl: AbortController | null = null;
let inflight: Promise<void> | null = null;

function notify() {
  for (const listener of listeners) listener(current);
}

function pull(): Promise<void> {
  // 同一时刻只允许一条在途请求：共享轮询不能因为多入口订阅而并发翻倍。
  if (inflight) return inflight;
  const ctrl = new AbortController();
  pollCtrl = ctrl;
  inflight = (async () => {
    const stats = await fetchDownloadStats(ctrl.signal);
    if (stats) {
      current = stats;
      notify();
    }
  })().finally(() => {
    inflight = null;
    if (pollCtrl === ctrl) pollCtrl = null;
  });
  return inflight;
}

function startTimer() {
  if (pollTimer != null) return;
  pollTimer = window.setInterval(() => {
    void pull();
  }, POLL_INTERVAL_MS);
}

function stopTimer() {
  if (pollTimer == null) return;
  window.clearInterval(pollTimer);
  pollTimer = null;
}

function pageVisible() {
  return typeof document === "undefined" || document.visibilityState === "visible";
}

function syncTimer() {
  if (listeners.size > 0 && pageVisible()) startTimer();
  else stopTimer();
}

function onVisibilityChange() {
  if (!pageVisible()) {
    stopTimer();
    return;
  }
  if (listeners.size === 0) return;
  void pull();
  startTimer();
}

/** 订阅共享下载统计；返回退订函数。多入口订阅共用一次轮询。 */
export function subscribeDownloadStats(listener: Listener): () => void {
  listeners.add(listener);
  if (listeners.size === 1) {
    document.addEventListener("visibilitychange", onVisibilityChange);
    // 首次挂载立即拉一次，避免空等一个轮询周期。
    void pull();
  }
  syncTimer();
  return () => {
    listeners.delete(listener);
    if (listeners.size === 0) {
      document.removeEventListener("visibilitychange", onVisibilityChange);
      stopTimer();
      // 最后一个订阅走了就放弃在途请求，别让已卸载的页面继续占服务端限额。
      pollCtrl?.abort();
      pollCtrl = null;
    }
  };
}

/** 当前共享快照（useSyncExternalStore 用）；未拉到数据前为 null。 */
export function getDownloadStats(): DownloadStats | null {
  return current;
}

export async function recordDownloadClick(): Promise<DownloadStats | null> {
  try {
    const res = await fetch(`${API_BASE}/api/ugb/office/download-click`, {
      method: "POST",
      credentials: "omit",
      cache: "no-store",
      keepalive: true,
      headers: { "Content-Type": "application/json" },
      body: "{}",
    });
    if (!res.ok) return null;
    const body = (await res.json()) as Envelope<DownloadStats>;
    const stats = parseStats(body.data);
    if (stats) {
      // 计数是服务端去重后的结果，直接回写共享快照，三个入口同时更新。
      current = stats;
      notify();
    }
    return stats;
  } catch {
    return null;
  }
}

export type ContactPayload = {
  name: string;
  email: string;
  subject?: string;
  message: string;
};

export type ContactResult =
  | { status: "ok" }
  | { status: "duplicate" }
  | { status: "error"; message: string };

/** 官网联系表单提交；成功、重复提交、失败三种结果分别反馈（#62.1）。 */
export async function submitContact(payload: ContactPayload): Promise<ContactResult> {
  try {
    const res = await fetch(`${API_BASE}/api/ugb/office/contact`, {
      method: "POST",
      credentials: "omit",
      cache: "no-store",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({
        name: payload.name,
        email: payload.email,
        subject: payload.subject ?? "",
        message: payload.message,
      }),
    });
    const body = (await res.json().catch(() => null)) as Envelope<{ duplicate?: boolean }> | null;
    if (!res.ok) {
      return {
        status: "error",
        message: body?.error?.message || "提交失败，请稍后重试",
      };
    }
    return body?.data?.duplicate ? { status: "duplicate" } : { status: "ok" };
  } catch {
    return { status: "error", message: "网络异常，请稍后重试或直接发邮件" };
  }
}

export function formatDownloadCount(n: number): string {
  return new Intl.NumberFormat("zh-CN").format(n);
}
