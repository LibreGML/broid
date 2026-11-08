import { motion, useMotionValue, useSpring } from "framer-motion";
import { useEffect, useRef, useState } from "react";
import "./CursorGlow.css";

const INTERACTIVE =
  "a, button, input, textarea, select, [role='button'], .nav-cta, .case-card, .faq-q, .orbit, .work-card, .hero-orb";

export function CursorGlow() {
  const x = useMotionValue(-200);
  const y = useMotionValue(-200);
  const sx = useSpring(x, { stiffness: 280, damping: 28, mass: 0.35 });
  const sy = useSpring(y, { stiffness: 280, damping: 28, mass: 0.35 });
  const [pressed, setPressed] = useState(false);
  const [hovering, setHovering] = useState(false);
  const [visible, setVisible] = useState(false);
  const hoverRef = useRef(false);

  useEffect(() => {
    const fine = window.matchMedia("(pointer: fine)").matches;
    if (!fine) return;

    document.documentElement.classList.add("ugb-cursor-none");

    let raf = 0;
    let pendingX = -200;
    let pendingY = -200;
    let pendingHover = false;
    let dirty = false;

    const flush = () => {
      raf = 0;
      if (!dirty) return;
      dirty = false;
      x.set(pendingX);
      y.set(pendingY);
      setVisible(true);
      if (hoverRef.current !== pendingHover) {
        hoverRef.current = pendingHover;
        setHovering(pendingHover);
      }
    };

    const onMove = (e: PointerEvent) => {
      pendingX = e.clientX;
      pendingY = e.clientY;
      const t = e.target as Element | null;
      pendingHover = !!(t && typeof t.closest === "function" && t.closest(INTERACTIVE));
      dirty = true;
      if (!raf) raf = requestAnimationFrame(flush);
    };
    const onDown = () => setPressed(true);
    const onUp = () => setPressed(false);
    const onLeave = () => setVisible(false);

    window.addEventListener("pointermove", onMove, { passive: true });
    window.addEventListener("pointerdown", onDown);
    window.addEventListener("pointerup", onUp);
    document.addEventListener("mouseleave", onLeave);
    return () => {
      if (raf) cancelAnimationFrame(raf);
      document.documentElement.classList.remove("ugb-cursor-none");
      window.removeEventListener("pointermove", onMove);
      window.removeEventListener("pointerdown", onDown);
      window.removeEventListener("pointerup", onUp);
      document.removeEventListener("mouseleave", onLeave);
    };
  }, [x, y]);

  const scale = pressed ? 0.72 : hovering ? 1.35 : 1;

  return (
    <>
      <motion.div
        className="cursor-glow"
        aria-hidden
        style={{ translateX: sx, translateY: sy, opacity: visible ? 1 : 0 }}
      />
      <motion.div
        className={`cursor-blob ${hovering ? "is-hover" : ""} ${pressed ? "is-press" : ""}`}
        aria-hidden
        style={{ translateX: sx, translateY: sy, opacity: visible ? 1 : 0 }}
        animate={{ scale }}
        transition={{ type: "spring", stiffness: 420, damping: 22 }}
      >
        <svg viewBox="0 0 106 106" className="cursor-blob-svg">
          <path
            d="M 20.129 4.044 C 20.403 4.275 20.677 4.507 20.952 4.738 C 21.483 5.187 22.013 5.639 22.541 6.093 C 23.421 6.847 24.316 7.581 25.212 8.315 C 27.544 10.227 29.867 12.15 32.159 14.112 C 33.104 14.918 34.069 15.698 35.041 16.472 C 35.926 17.191 36.791 17.934 37.658 18.676 C 38.441 19.346 39.236 20.002 40.041 20.645 C 41.129 21.512 42.186 22.41 43.243 23.315 C 44.026 23.985 44.821 24.641 45.627 25.284 C 46.714 26.15 47.771 27.049 48.828 27.953 C 49.611 28.623 50.406 29.28 51.212 29.923 C 52.3 30.789 53.357 31.688 54.413 32.592 C 55.196 33.262 55.991 33.918 56.797 34.561 C 57.885 35.428 58.942 36.326 59.998 37.231 C 60.782 37.901 61.576 38.557 62.382 39.2 C 63.329 39.954 64.254 40.732 65.174 41.519 C 66.263 42.45 67.367 43.363 68.487 44.256 C 70.11 45.563 71.713 46.893 73.309 48.233 L 73.709 48.566 C 75.711 50.248 77.46 52.159 77.923 54.825 C 78.177 57.84 77.876 60.507 75.903 62.92 C 74.133 64.869 72.196 66.216 69.5 66.412 C 68.125 66.471 66.75 66.462 65.374 66.455 C 64.863 66.457 64.353 66.459 63.843 66.462 C 62.505 66.47 61.167 66.47 59.83 66.468 C 57.691 66.467 55.553 66.473 53.414 66.483 C 52.673 66.485 51.932 66.484 51.191 66.482 C 44.917 66.485 39.379 67.606 34.699 72.159 C 33.652 73.317 32.72 74.571 31.785 75.821 L 31.364 76.381 C 30.606 77.392 29.85 78.405 29.098 79.42 C 27.964 80.947 26.814 82.461 25.663 83.975 C 24.783 85.132 23.911 86.296 23.049 87.467 C 18.941 93.028 18.941 93.028 15.273 93.887 C 12.342 94.215 9.736 93.889 7.305 92.117 C 5.358 90.475 4.043 88.364 3.617 85.831 C 3.568 85.191 3.529 84.555 3.499 83.915 L 3.469 83.333 C 3.436 82.691 3.405 82.048 3.374 81.406 L 3.304 80.02 C 3.241 78.759 3.178 77.498 3.116 76.237 C 3.05 74.893 2.983 73.55 2.915 72.206 C 2.816 70.221 2.717 68.236 2.619 66.251 C 2.437 62.595 2.253 58.939 2.068 55.283 C 1.818 50.347 1.571 45.41 1.328 40.473 C 1.19 37.675 1.051 34.877 0.908 32.08 C 0.78 29.566 0.655 27.051 0.532 24.537 C 0.468 23.227 0.403 21.917 0.335 20.608 C 0.272 19.394 0.213 18.181 0.155 16.967 C 0.134 16.527 0.112 16.087 0.088 15.647 C -0.147 11.27 -0.093 7.308 2.638 3.647 C 7.77 -2.051 14.945 -0.412 20.129 4.044 Z"
            transform="translate(18 6)"
          />
        </svg>
      </motion.div>
    </>
  );
}
