import { motion } from "framer-motion";
import { bento, craftPrinciples, tools } from "../data/site";
import { RevealText } from "./RevealText";
import "./BentoExpertise.css";

export function BentoExpertise() {
  return (
    <section className="expertise" id="expertise">
      <div className="expertise-dark">
        <div className="shell">
          <RevealText text="Expertise" as="p" className="spaced reveal-label expertise-label" />
          <RevealText
            text="我们擅长把复杂社交做成顺手体验。"
            as="h2"
            className="section-h expertise-title"
            yFrom={16}
          />

          <div className="tool-row">
            {tools.map((t, i) => (
              <motion.article
                key={t.name}
                className={`tool-card tone-${t.tone}`}
                initial={{ opacity: 0, y: 28 }}
                whileInView={{ opacity: 1, y: 0 }}
                viewport={{ once: true }}
                transition={{ delay: i * 0.08, duration: 0.55 }}
                whileHover={{ y: -4 }}
              >
                <div className="tool-badge" aria-hidden>
                  {t.name.slice(0, 1)}
                </div>
                <h3>{t.name}</h3>
                <p>{t.body}</p>
              </motion.article>
            ))}
          </div>
        </div>
      </div>

      <div className="bento-wrap">
        <div className="bento-glow" aria-hidden />
        <div className="shell bento-grid">
          <article className="bento-card bento-portrait">
            <img src={bento.portrait} alt="" className="portrait-img" />
            <div className="portrait-fade">
              <p>游个伴</p>
              <strong>一起玩的人</strong>
            </div>
          </article>

          <article className="bento-card bento-craft">
            <h3>Design Thinking & Craft</h3>
            <div className="craft-icons">
              {craftPrinciples.slice(0, 6).map((p) => (
                <div key={p}>
                  <i />
                  <span>{p}</span>
                </div>
              ))}
            </div>
          </article>

          <article className="bento-card bento-quote">
            <h3>Craftmanship</h3>
            <p>不为炫技而设计。为表达、解题与简化而设计。</p>
          </article>

          <article className="bento-card bento-exp">
            <p className="mini">{bento.experience.label}</p>
            <div className="exp-badge">
              <img src={bento.laurel} alt="" />
            </div>
            <h3>{bento.experience.title}</h3>
            <p>{bento.experience.body}</p>
          </article>

          <article className="bento-card bento-collab">
            <p className="mini">{bento.collab.label}</p>
            <h3>{bento.collab.title}</h3>
            <p>{bento.collab.body}</p>
            <div className="cursors">
              {bento.collab.cursors.map((c) => (
                <span key={c.name} className={`c-${c.tone}`}>
                  {c.name}
                </span>
              ))}
            </div>
          </article>

          <article className="bento-card bento-ship">
            <div className="ship-value">{bento.shipped.value}</div>
            <p className="mini">{bento.shipped.label}</p>
            <p>{bento.shipped.body}</p>
          </article>

          <article className="bento-card bento-lang">
            <h3>Languages</h3>
            <ul>
              {bento.languages.map((l) => (
                <li key={l.name}>
                  <div>
                    <span>{l.name}</span>
                    <strong>{l.level}%</strong>
                  </div>
                  <i style={{ width: `${l.level}%` }} />
                </li>
              ))}
            </ul>
          </article>

          <article className="bento-card bento-process">
            <h3>MY DESIGN PROCESS</h3>
            <ol>
              {bento.process.map((step) => (
                <li key={step}>
                  <i />
                  <span>{step}</span>
                </li>
              ))}
            </ol>
          </article>
        </div>
      </div>
    </section>
  );
}

