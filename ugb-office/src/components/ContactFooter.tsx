import { useEffect, useRef, useState } from "react";
import type { FormEvent } from "react";
import { brand, contactCopy, sectionCopy } from "../data/site";
import { submitContact } from "../lib/downloadStats";
import { DownloadButton } from "./DownloadButton";
import "./ContactFooter.css";

type SubmitState =
  | { kind: "idle" }
  | { kind: "submitting" }
  | { kind: "ok"; text: string }
  | { kind: "duplicate"; text: string }
  | { kind: "error"; text: string };

export function ContactFooter() {
  // 表单真的提交到服务端（#62.1）；不能一点就显示「已提交」而什么都没发出去。
  const [submitState, setSubmitState] = useState<SubmitState>({ kind: "idle" });
  const formRef = useRef<HTMLFormElement>(null);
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

  const onSubmit = async (e: FormEvent<HTMLFormElement>) => {
    e.preventDefault();
    // 提交中不再接收第二次提交：连点只发一条。
    if (submitState.kind === "submitting") return;
    const data = new FormData(e.currentTarget);
    setSubmitState({ kind: "submitting" });
    const result = await submitContact({
      name: String(data.get("name") ?? ""),
      email: String(data.get("email") ?? ""),
      subject: String(data.get("subject") ?? ""),
      message: String(data.get("message") ?? ""),
    });
    if (result.status === "ok") {
      // 成功后清空输入，避免用户以为还要再点一次。
      formRef.current?.reset();
      setSubmitState({ kind: "ok", text: "已提交，我们会尽快回复到你的邮箱。" });
    } else if (result.status === "duplicate") {
      setSubmitState({ kind: "duplicate", text: "这份内容刚刚已提交过，请勿重复提交。" });
    } else {
      // 失败保留已填内容，用户可以直接重试或改发邮件。
      setSubmitState({ kind: "error", text: result.message });
    }
  };

  return (
    <footer id="contact" className="site-footer">
      <div className="footer-cta shell">
        <p className="eyebrow">{sectionCopy.contactLabel}</p>
        <h2 className="footer-cta-title">{contactCopy.title}</h2>
        <p className="footer-lede">{contactCopy.body}</p>

        <div className="footer-download-bar">
          <DownloadButton />
        </div>

        <div className="footer-cta-grid footer-cta-grid-solo">
          <div className="footer-contact-side">
            <a className="footer-mail" href={`mailto:${brand.email}`}>
              {brand.email}
            </a>
            <p className="footer-side-note">合作 / 反馈直接发邮件，或填右侧表单。</p>
          </div>

          <form className="footer-form" ref={formRef} onSubmit={onSubmit}>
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
            <button
              className="footer-submit"
              type="submit"
              disabled={submitState.kind === "submitting"}
            >
              {submitState.kind === "submitting" ? "发送中…" : "发送"}
            </button>
            {submitState.kind === "ok" ||
            submitState.kind === "duplicate" ||
            submitState.kind === "error" ? (
              <p
                className={`footer-form-feedback footer-form-feedback-${submitState.kind}`}
                role="status"
              >
                {submitState.text}
              </p>
            ) : null}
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
