import { useEffect, useState } from "react";
import type { FormEvent } from "react";
import { brand, contactCopy, sectionCopy } from "../data/site";
import "./ContactFooter.css";

export function ContactFooter() {
  const [sent, setSent] = useState(false);
  const [typed, setTyped] = useState("");
  const [wordIdx, setWordIdx] = useState(0);
  const [on, setOn] = useState(true);
  const WORDS = contactCopy.typeWords;

  useEffect(() => {
    const word = WORDS[wordIdx];
    let i = 0;
    let dir: 1 | -1 = 1;
    let hold = 0;

    const t = window.setInterval(() => {
      if (dir === 1) {
        i += 1;
        setTyped(word.slice(0, i));
        if (i >= word.length) {
          hold += 1;
          if (hold > 8) {
            dir = -1;
            hold = 0;
          }
        }
      } else {
        i -= 1;
        setTyped(word.slice(0, Math.max(0, i)));
        if (i <= 0) {
          setWordIdx((v) => (v + 1) % WORDS.length);
          dir = 1;
        }
      }
    }, 110);

    const blink = window.setInterval(() => setOn((v) => !v), 480);
    return () => {
      window.clearInterval(t);
      window.clearInterval(blink);
    };
  }, [wordIdx, WORDS]);

  const onSubmit = (e: FormEvent) => {
    e.preventDefault();
    setSent(true);
  };

  return (
    <footer id="contact" className="site-footer">
      <div className="footer-cta shell">
        <p className="eyebrow">{sectionCopy.contactLabel}</p>
        <h2 className="footer-cta-title">{contactCopy.title}</h2>
        <p className="footer-lede">{contactCopy.body}</p>

        <div className="footer-download-bar">
          <a
            className="btn"
            href={brand.downloadUrl}
            target="_blank"
            rel="noreferrer"
          >
            {brand.downloadLabel}
          </a>
        </div>

        <div className="footer-cta-grid footer-cta-grid-solo">
          <div className="footer-contact-side">
            <a className="footer-mail" href={`mailto:${brand.email}`}>
              {brand.email}
            </a>
            <p className="footer-side-note">合作 / 反馈直接发邮件，或填右侧表单。</p>
          </div>

          <form className="footer-form" onSubmit={onSubmit}>
            <label>
              称呼
              <input name="name" required placeholder="怎么称呼你" />
            </label>
            <label>
              邮箱
              <input
                name="email"
                type="email"
                required
                placeholder="方便回复的邮箱"
              />
            </label>
            <label>
              主题
              <input name="subject" placeholder="合作 / 反馈" />
            </label>
            <label>
              留言
              <textarea
                name="message"
                required
                rows={4}
                placeholder="一句话说清楚"
              />
            </label>
            <button className="footer-submit" type="submit">
              {sent ? "已提交" : "发送"}
            </button>
          </form>
        </div>
      </div>

      <div className="shell footer-bottom">
        <p className="footer-type">
          {contactCopy.typePrefix}
          <em>{typed || "\u00A0"}</em>
          <span
            className="footer-type-cursor"
            style={{ opacity: on ? 1 : 0 }}
            aria-hidden
          />
          <span className="footer-type-suffix"> {contactCopy.typeSuffix}</span>
        </p>
        <p>© 2026 {brand.name}</p>
      </div>
    </footer>
  );
}
