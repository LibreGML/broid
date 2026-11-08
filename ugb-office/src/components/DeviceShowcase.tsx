import {
  animate,
  motion,
  useMotionValue,
  type PanInfo,
} from "framer-motion";
import { useEffect, useRef, useState } from "react";
import { brand, deviceShots, sectionCopy } from "../data/site";
import "./DeviceShowcase.css";

export function DeviceShowcase() {
  const shots = deviceShots;
  const [index, setIndex] = useState(0);
  const [slideW, setSlideW] = useState(280);
  const viewportRef = useRef<HTMLDivElement>(null);
  const x = useMotionValue(0);

  useEffect(() => {
    const measure = () => {
      const el = viewportRef.current;
      if (!el) return;
      const w = Math.min(280, Math.max(188, Math.round(el.clientWidth * 0.48)));
      setSlideW(w);
    };
    measure();
    const ro = new ResizeObserver(measure);
    if (viewportRef.current) ro.observe(viewportRef.current);
    window.addEventListener("resize", measure);
    return () => {
      ro.disconnect();
      window.removeEventListener("resize", measure);
    };
  }, []);

  const gap = 36;
  const step = slideW + gap;

  useEffect(() => {
    const el = viewportRef.current;
    if (!el) return;
    const centerOffset = (el.clientWidth - slideW) / 2;
    animate(x, centerOffset - index * step, {
      type: "spring",
      stiffness: 260,
      damping: 30,
      mass: 0.9,
    });
  }, [index, slideW, step, x]);

  const go = (i: number) => {
    setIndex(Math.max(0, Math.min(shots.length - 1, i)));
  };

  const onDragEnd = (_: unknown, info: PanInfo) => {
    const el = viewportRef.current;
    if (!el) return;
    const centerOffset = (el.clientWidth - slideW) / 2;
    const projected = x.get() + info.velocity.x * 0.16;
    const raw = (centerOffset - projected) / step;
    go(Math.round(raw));
  };

  const active = shots[index];

  return (
    <section className="band device-showcase" id="devices">
      <div className="shell device-showcase-head">
        <p className="eyebrow">{sectionCopy.devicesLabel}</p>
        <h2 className="h-display h2">{sectionCopy.devicesTitle}</h2>
        <p className="lede device-showcase-sub">{sectionCopy.devicesSub}</p>
      </div>

      <div className="device-stage">
        <div className="device-carousel shell">
          <button
            type="button"
            className="device-nav device-nav-prev"
            aria-label="上一台"
            onClick={() => go(index - 1)}
            disabled={index <= 0}
          >
            ‹
          </button>

          <div className="device-viewport" ref={viewportRef}>
            <motion.div
              className="device-track"
              style={{ x, gap }}
              drag="x"
              dragConstraints={{
                left: -((shots.length - 1) * step + 100),
                right: 100,
              }}
              dragElastic={0.1}
              onDragEnd={onDragEnd}
            >
              {shots.map((shot, i) => {
                const on = i === index;
                return (
                  <motion.figure
                    key={shot.id}
                    className={`device-slide${on ? " is-active" : ""}`}
                    style={{ width: slideW }}
                    animate={{
                      scale: on ? 1 : 0.9,
                      opacity: on ? 1 : 0.4,
                      y: on ? 0 : 18,
                    }}
                    transition={{ type: "spring", stiffness: 240, damping: 26 }}
                    onClick={() => go(i)}
                  >
                    <div className="device-shot-frame">
                      <img
                        src={shot.device}
                        alt={shot.title}
                        draggable={false}
                        loading={Math.abs(i - index) <= 1 ? "eager" : "lazy"}
                      />
                    </div>
                  </motion.figure>
                );
              })}
            </motion.div>
          </div>

          <button
            type="button"
            className="device-nav device-nav-next"
            aria-label="下一台"
            onClick={() => go(index + 1)}
            disabled={index >= shots.length - 1}
          >
            ›
          </button>
        </div>

        <div className="shell device-caption">
          <motion.strong
            key={active.id + "-t"}
            initial={{ opacity: 0, y: 8 }}
            animate={{ opacity: 1, y: 0 }}
            transition={{ duration: 0.35 }}
          >
            {active.title}
          </motion.strong>
          <motion.span
            key={active.id + "-c"}
            initial={{ opacity: 0 }}
            animate={{ opacity: 1 }}
            transition={{ duration: 0.4, delay: 0.05 }}
          >
            {active.caption}
          </motion.span>
          <div className="device-dots" role="tablist" aria-label="设备页">
            {shots.map((s, i) => (
              <button
                key={s.id}
                type="button"
                role="tab"
                aria-selected={i === index}
                className={i === index ? "is-on" : ""}
                onClick={() => go(i)}
              />
            ))}
          </div>
        </div>
      </div>

      <div className="shell device-showcase-cta">
        <a
          className="btn"
          href={brand.downloadUrl}
          target="_blank"
          rel="noreferrer"
        >
          {brand.downloadLabel}
        </a>
      </div>
    </section>
  );
}
