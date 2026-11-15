import { useCallback, useEffect, useState } from "react";
import { brand } from "../data/site";
import {
  fetchDownloadStats,
  formatDownloadCount,
  recordDownloadClick,
} from "../lib/downloadStats";
import "./DownloadButton.css";

type Props = {
  className?: string;
  ghost?: boolean;
  showCount?: boolean;
};

export function DownloadButton({
  className = "",
  ghost = false,
  showCount = true,
}: Props) {
  const [clicks, setClicks] = useState<number | null>(null);

  useEffect(() => {
    const ctrl = new AbortController();
    let alive = true;

    const pull = async () => {
      const stats = await fetchDownloadStats(ctrl.signal);
      if (alive && stats != null) setClicks(stats.clicks);
    };

    void pull();
    const timer = window.setInterval(() => {
      void pull();
    }, 5000);

    return () => {
      alive = false;
      ctrl.abort();
      window.clearInterval(timer);
    };
  }, []);

  const onClick = useCallback(() => {
    // 不做本地乐观 +1：同 IP 重复点击服务端不会增加，必须以回写为准。
    void recordDownloadClick().then((stats) => {
      if (stats != null) setClicks(stats.clicks);
    });
  }, []);

  const btnClass = ["btn", ghost ? "btn-ghost" : "", className]
    .filter(Boolean)
    .join(" ");

  return (
    <div className="download-cta">
      <a
        className={btnClass}
        href={brand.downloadUrl}
        target="_blank"
        rel="noreferrer"
        onClick={onClick}
      >
        {brand.downloadLabel}
      </a>
      {showCount ? (
        <p className="download-count" aria-live="polite">
          {clicks == null
            ? "下载次数加载中…"
            : `已下载 ${formatDownloadCount(clicks)} 次`}
        </p>
      ) : null}
    </div>
  );
}
