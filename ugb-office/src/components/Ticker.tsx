import "./Ticker.css";

export function Ticker({ items, speed = 28 }: { items: string[]; speed?: number }) {
  const loop = [...items, ...items];
  return (
    <div className="ticker" aria-hidden>
      <div className="ticker-track" style={{ animationDuration: `${speed}s` }}>
        {loop.map((item, i) => (
          <span key={`${item}-${i}`} className="ticker-item">
            <i className="ticker-dot" />
            {item}
          </span>
        ))}
      </div>
    </div>
  );
}
