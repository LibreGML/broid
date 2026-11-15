export type DownloadStats = {
  clicks: number;
  counted?: boolean;
};

const API_BASE = "/ugb-api";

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
    return parseStats(body.data);
  } catch {
    return null;
  }
}

export function formatDownloadCount(n: number): string {
  return new Intl.NumberFormat("zh-CN").format(n);
}
