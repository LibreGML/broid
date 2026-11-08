import { motion, useInView } from "framer-motion";
import {
  useEffect,
  useMemo,
  useRef,
  useState,
  type CSSProperties,
  type ElementType,
} from "react";
import "./RevealText.css";

type Mode = "chars" | "words";

type RevealTextProps = {
  text: string;
  as?: ElementType;
  className?: string;
  style?: CSSProperties;
  mode?: Mode;
  yFrom?: number;
  blurFrom?: number;
  /** @deprecated kept for call-site compat */
  drive?: "scroll" | "view";
  stagger?: number;
  duration?: number;
  /** Play on mount (hero / above-the-fold) — avoids whileInView miss */
  immediate?: boolean;
};

function splitTokens(text: string, mode: Mode): string[] {
  if (mode === "words") {
    return text.split(/(\s+)/).filter((t) => t.length > 0);
  }
  return Array.from(text);
}

/**
 * LTR cascade: starts when in view (or immediate), then plays through.
 * Uses useInView + animate so first-screen text never sticks on blurred "hidden".
 */
export function RevealText({
  text,
  as: Tag = "span",
  className,
  style,
  mode = "chars",
  yFrom = 14,
  blurFrom = 10,
  stagger,
  duration = 0.48,
  immediate = false,
}: RevealTextProps) {
  const effectiveMode: Mode =
    mode === "words" && !/\s/.test(text.trim()) ? "chars" : mode;

  const tokens = useMemo(
    () => splitTokens(text, effectiveMode),
    [text, effectiveMode],
  );

  const rootRef = useRef<HTMLElement | null>(null);
  const inView = useInView(rootRef, {
    once: true,
    amount: 0.2,
    margin: "0px 0px -4% 0px",
  });
  const [played, setPlayed] = useState(immediate);

  useEffect(() => {
    if (immediate || inView) setPlayed(true);
  }, [immediate, inView]);

  // Safety: if already on screen at mount, IntersectionObserver can miss a frame
  useEffect(() => {
    if (immediate || played) return;
    const el = rootRef.current;
    if (!el) return;
    const check = () => {
      const r = el.getBoundingClientRect();
      const vh = window.innerHeight || 1;
      if (r.top < vh * 0.92 && r.bottom > vh * 0.08) setPlayed(true);
    };
    check();
    const id = window.requestAnimationFrame(check);
    return () => window.cancelAnimationFrame(id);
  }, [immediate, played]);

  const step =
    stagger ??
    (effectiveMode === "chars"
      ? Math.min(0.028, 0.52 / Math.max(tokens.length, 1))
      : Math.min(0.045, 0.65 / Math.max(tokens.length, 1)));

  const yEnter = effectiveMode === "chars" ? yFrom : Math.min(yFrom, 10);
  // Never leave a permanent soft filter on body copy
  const blurEnter = Math.min(
    effectiveMode === "chars" ? blurFrom : Math.min(blurFrom, 4),
    8,
  );

  return (
    <Tag
      ref={rootRef as never}
      className={`reveal-text${className ? ` ${className}` : ""}`}
      style={style}
      aria-label={text}
    >
      <motion.span
        className="reveal-text-visual"
        aria-hidden
        initial="hidden"
        animate={played ? "show" : "hidden"}
        variants={{
          hidden: {},
          show: {
            transition: {
              staggerChildren: step,
              delayChildren: immediate ? 0.08 : 0.02,
            },
          },
        }}
      >
        {tokens.map((token, i) => {
          const isSpace = /^\s+$/.test(token);
          return (
            <motion.span
              key={`${i}-${token}`}
              className={`reveal-glyph${isSpace ? " is-space" : ""}`}
              variants={{
                hidden: {
                  opacity: 0.14,
                  y: yEnter,
                  filter: blurEnter > 0 ? `blur(${blurEnter}px)` : "none",
                },
                show: {
                  opacity: 1,
                  y: 0,
                  filter: "none",
                  transition: {
                    duration,
                    ease: [0.22, 1, 0.36, 1],
                  },
                },
              }}
            >
              {isSpace ? "\u00A0" : token}
            </motion.span>
          );
        })}
      </motion.span>
    </Tag>
  );
}
