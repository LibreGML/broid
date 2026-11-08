import { AnimatePresence, motion } from "framer-motion";
import { useState } from "react";
import "./FaqAccordion.css";

export function FaqAccordion({
  items,
}: {
  items: { q: string; a: string }[];
}) {
  const [open, setOpen] = useState(0);
  return (
    <div className="faq">
      {items.map((item, i) => {
        const active = open === i;
        return (
          <div key={item.q} className={`faq-item ${active ? "is-open" : ""}`}>
            <button
              type="button"
              className="faq-q"
              aria-expanded={active}
              onClick={() => setOpen(active ? -1 : i)}
            >
              <span>{item.q}</span>
              <motion.i
                animate={{ rotate: active ? 45 : 0 }}
                transition={{ duration: 0.25 }}
              >
                +
              </motion.i>
            </button>
            <AnimatePresence initial={false}>
              {active && (
                <motion.div
                  className="faq-a"
                  initial={{ height: 0, opacity: 0 }}
                  animate={{ height: "auto", opacity: 1 }}
                  exit={{ height: 0, opacity: 0 }}
                  transition={{ duration: 0.28, ease: [0.22, 1, 0.36, 1] }}
                >
                  <p>{item.a}</p>
                </motion.div>
              )}
            </AnimatePresence>
          </div>
        );
      })}
    </div>
  );
}
