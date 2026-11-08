import {
  motion,
  useMotionTemplate,
  useMotionValue,
  useSpring,
  useTransform,
} from "framer-motion";
import { useEffect, useRef } from "react";
import { services } from "../data/site";
import "./ServicesCarousel.css";

const CARD_W = 300;
const GAP = 28;
const STEP = CARD_W + GAP;

export function ServicesCarousel() {
  const wrapRef = useRef<HTMLDivElement>(null);
  const offset = useMotionValue(0);
  const spring = useSpring(offset, { stiffness: 90, damping: 24, mass: 0.55 });
  const loop = services.length * STEP;

  useEffect(() => {
    let raf = 0;
    let last = performance.now();
    let paused = false;

    const tick = (now: number) => {
      const dt = Math.min(32, now - last);
      last = now;
      if (!paused) {
        offset.set(offset.get() - dt * 0.045);
      }
      // normalize
      let v = offset.get();
      while (v <= -loop) v += loop;
      while (v > 0) v -= loop;
      if (v !== offset.get()) offset.set(v);
      raf = requestAnimationFrame(tick);
    };
    raf = requestAnimationFrame(tick);

    const el = wrapRef.current;
    const onEnter = () => {
      paused = true;
    };
    const onLeave = () => {
      paused = false;
    };
    el?.addEventListener("pointerenter", onEnter);
    el?.addEventListener("pointerleave", onLeave);
    return () => {
      cancelAnimationFrame(raf);
      el?.removeEventListener("pointerenter", onEnter);
      el?.removeEventListener("pointerleave", onLeave);
    };
  }, [loop, offset]);

  return (
    <section className="services-section">
      <div className="services-head shell">
        <p className="spaced">What I Do</p>
        <h2 className="section-h">把「一起玩」做成可感知的产品能力。</h2>
      </div>

      <div className="services-glow" aria-hidden />

      <div className="services-stage" ref={wrapRef}>
        <motion.div
          className="services-track"
          style={{ x: spring }}
          drag="x"
          dragElastic={0.08}
          onDrag={(_, info) => {
            offset.set(offset.get() + info.delta.x);
          }}
        >
          {[...services, ...services, ...services].map((s, i) => (
            <ServiceCard key={`${s.title}-${i}`} service={s} index={i} x={spring} />
          ))}
        </motion.div>
      </div>
    </section>
  );
}

function ServiceCard({
  service,
  index,
  x,
}: {
  service: { title: string; body: string };
  index: number;
  x: ReturnType<typeof useSpring>;
}) {
  const ref = useRef<HTMLElement>(null);

  const rotateY = useTransform(x, () => {
    const el = ref.current;
    const stage = el?.parentElement?.parentElement;
    if (!el || !stage) return 0;
    const sr = stage.getBoundingClientRect();
    const cr = el.getBoundingClientRect();
    const center = sr.left + sr.width / 2;
    const card = cr.left + cr.width / 2;
    const dist = (card - center) / (sr.width * 0.42);
    return Math.max(-55, Math.min(55, -dist * 48));
  });

  const scale = useTransform(x, () => {
    const el = ref.current;
    const stage = el?.parentElement?.parentElement;
    if (!el || !stage) return 0.85;
    const sr = stage.getBoundingClientRect();
    const cr = el.getBoundingClientRect();
    const center = sr.left + sr.width / 2;
    const card = cr.left + cr.width / 2;
    const dist = Math.abs(card - center) / (sr.width * 0.5);
    return Math.max(0.72, 1.08 - dist * 0.35);
  });

  const z = useTransform(scale, (v) => Math.round(v * 100));
  const opacity = useTransform(scale, (v) => Math.max(0.35, Math.min(1, (v - 0.7) * 3)));
  const shadow = useMotionTemplate`0 30px 70px rgba(0,0,0,${useTransform(scale, (v) =>
    Math.max(0.12, (v - 0.75) * 0.55),
  )})`;

  return (
    <motion.article
      ref={ref}
      className="service-card-3d"
      style={{
        rotateY,
        scale,
        zIndex: z,
        opacity,
        boxShadow: shadow,
      }}
    >
      <div className="service-card-inner">
        <div className="service-brackets" aria-hidden>
          <span />
          <span />
          <span />
          <span />
          <i>{["◇", "▣", "◎", "✦", "◍", "◐", "▢", "✧"][index % 8]}</i>
        </div>
        <h3>{service.title}</h3>
        <p>{service.body}</p>
      </div>
    </motion.article>
  );
}
