import { useEffect, useState } from "react";
import { createPortal } from "react-dom";
import "./ClickBurst.css";

/** Gold burst · champagne spark on click */
const SIZE = 72;
const DURATION = 0.45;
const STROKE = 2.2;
const COLORS = ["#f0d9a8", "#d4af7a", "#e8c992", "#f5e6c8"];
const ANGLES = [35, 70, 105, 140, 175, 210, 245, 280];

type Burst = { id: number; x: number; y: number };

export function ClickBurst() {
  const [bursts, setBursts] = useState<Burst[]>([]);

  useEffect(() => {
    const onClick = (e: MouseEvent) => {
      const t = e.target as HTMLElement | null;
      if (t?.closest?.("input, textarea, select, [data-no-click-burst]")) return;

      const id = Date.now() + Math.random();
      setBursts((prev) => [...prev, { id, x: e.clientX, y: e.clientY }]);
      window.setTimeout(() => {
        setBursts((prev) => prev.filter((b) => b.id !== id));
      }, DURATION * 1000 + 80);
    };
    document.addEventListener("click", onClick);
    return () => document.removeEventListener("click", onClick);
  }, []);

  if (typeof document === "undefined") return null;

  return createPortal(
    <div className="click-burst-layer" aria-hidden>
      {bursts.map((b) => (
        <svg
          key={b.id}
          className="click-burst"
          style={{
            left: b.x - SIZE / 2,
            top: b.y - SIZE / 2,
            width: SIZE,
            height: SIZE,
          }}
          viewBox={`0 0 ${SIZE} ${SIZE}`}
        >
          <circle className="click-burst-core" cx={SIZE / 2} cy={SIZE / 2} r={4} />
          {ANGLES.map((deg, i) => {
            const rad = (deg * Math.PI) / 180;
            const cx = SIZE / 2;
            const cy = SIZE / 2;
            const x1 = cx + SIZE * 0.08 * Math.cos(rad);
            const y1 = cy - SIZE * 0.08 * Math.sin(rad);
            const x2 = cx + SIZE * 0.28 * Math.cos(rad);
            const y2 = cy - SIZE * 0.28 * Math.sin(rad);
            const tx = (SIZE / 3.2) * Math.cos(rad);
            const ty = -(SIZE / 3.2) * Math.sin(rad);
            return (
              <line
                key={i}
                className="click-burst-line"
                x1={x1}
                y1={y1}
                x2={x2}
                y2={y2}
                stroke={COLORS[i % COLORS.length]}
                strokeWidth={STROKE}
                strokeLinecap="round"
                style={
                  {
                    "--tx": `${tx}px`,
                    "--ty": `${ty}px`,
                    "--dur": `${DURATION}s`,
                  } as React.CSSProperties
                }
              />
            );
          })}
        </svg>
      ))}
    </div>,
    document.body,
  );
}
