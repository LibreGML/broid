import { useCallback, useSyncExternalStore } from "react";
import { brand } from "../data/site";
import {
  formatDownloadCount,
  getDownloadStats,
  recordDownloadClick,
  subscribeDownloadStats,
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
  // 共享轮询（#62.2）：首屏、页脚、下载区三个按钮共用一次 5s 轮询，
  // 页面不可见时自动停表；不再是每个按钮各起一个 setInterval。
  const stats = useSyncExternalStore(
    subscribeDownloadStats,
    getDownloadStats,
    getDownloadStats,
  );

  const onClick = useCallback(() => {
    // 不做本地乐观 +1：同 IP 重复点击服务端不会增加，必须以回写为准。
    void recordDownloadClick();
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
          {stats == null
            ? "下载次数加载中…"
            : `已下载 ${formatDownloadCount(stats.clicks)} 次`}
        </p>
      ) : null}
    </div>
  );
}
