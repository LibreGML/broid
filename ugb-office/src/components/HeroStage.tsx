import { AnimatePresence, motion } from "framer-motion";
import { lazy, Suspense, useEffect, useState } from "react";
import { brand, heroChips, heroCopy } from "../data/site";
import { hasWebGL } from "../lib/webgl";
import { CanvasErrorBoundary } from "./CanvasErrorBoundary";
import { DownloadButton } from "./DownloadButton";
import "./HeroStage.css";

const HeroParticleOrb = lazy(() =>
  import("./HeroParticleOrb").then((m) => ({ default: m.HeroParticleOrb })),
);

export function HeroStage() {
  const [idx, setIdx] = useState(0);
  // 能力探测只做一次：WebGL 不可用/被策略禁用时直接走 CSS 降级，
  // 不加载 three 也不挂空画布，避免白屏（#62.4）。
  const [webgl] = useState(() => hasWebGL());

  useEffect(() => {
    const t = window.setInterval(() => {
      setIdx((v) => (v + 1) % heroChips.length);
    }, 2600);
    return () => window.clearInterval(t);
  }, []);

  const chip = heroChips[idx];

  return (
    <section className="hero-stage">
      <div className="shell hero-layout">
        <div className="hero-orb-slot">
          {webgl ? (
            // 画布初始化/上下文丢失都落回同一个降级层，而不是整页白屏。
            <CanvasErrorBoundary fallback={<div className="hero-orb-fallback" aria-hidden />}>
              <Suspense fallback={<div className="hero-orb-fallback" aria-hidden />}>
                <HeroParticleOrb />
              </Suspense>
            </CanvasErrorBoundary>
          ) : (
            <div className="hero-orb-fallback" aria-hidden />
          )}
        </div>

        <div className="hero-inner">
          <motion.p
            className="eyebrow"
            initial={{ opacity: 0, y: 10 }}
            animate={{ opacity: 1, y: 0 }}
            transition={{ duration: 0.6 }}
          >
            {brand.shortName} · Android
          </motion.p>

          <div className="hero-title-row">
            <motion.h1
              className="h-display h1 hero-brand"
              initial={{ opacity: 0, y: 24 }}
              animate={{ opacity: 1, y: 0 }}
              transition={{ duration: 0.7, ease: [0.22, 1, 0.36, 1] }}
            >
              {heroCopy.brand}
            </motion.h1>

            <span className="hero-chip-slot">
              <AnimatePresence mode="wait">
                <motion.span
                  key={chip.text}
                  className={`hero-chip tone-${chip.tone}`}
                  initial={{ opacity: 0, y: 20, rotate: -8, scale: 0.86 }}
                  animate={{ opacity: 1, y: 0, rotate: -4, scale: 1 }}
                  exit={{ opacity: 0, y: -14, rotate: 8, scale: 0.9 }}
                  transition={{ type: "spring", stiffness: 320, damping: 20 }}
                >
                  {chip.text}
                </motion.span>
              </AnimatePresence>
            </span>
          </div>

          <motion.p
            className="hero-line"
            initial={{ opacity: 0, y: 16 }}
            animate={{ opacity: 1, y: 0 }}
            transition={{ delay: 0.15, duration: 0.6 }}
          >
            {heroCopy.line}
          </motion.p>

          <motion.p
            className="lede hero-bio"
            initial={{ opacity: 0, y: 12 }}
            animate={{ opacity: 1, y: 0 }}
            transition={{ delay: 0.25, duration: 0.55 }}
          >
            {heroCopy.bio}
          </motion.p>

          <motion.div
            className="hero-actions"
            initial={{ opacity: 0, y: 12 }}
            animate={{ opacity: 1, y: 0 }}
            transition={{ delay: 0.35, duration: 0.5 }}
          >
            <DownloadButton />
            <a className="btn btn-ghost" href="#devices">
              看真机
            </a>
          </motion.div>
        </div>
      </div>

      <div className="hero-fade" aria-hidden />
    </section>
  );
}
