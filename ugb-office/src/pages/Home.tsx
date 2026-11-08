import { motion } from "framer-motion";
import { ContactFooter } from "../components/ContactFooter";
import { DeviceShowcase } from "../components/DeviceShowcase";
import { FaqAccordion } from "../components/FaqAccordion";
import { HeroStage } from "../components/HeroStage";
import { Ticker } from "../components/Ticker";
import { cases } from "../data/cases";
import {
  about,
  faqs,
  sectionCopy,
  services,
  testimonials,
  tickerSkills,
  tools,
} from "../data/site";
import "./Home.css";

export function Home() {
  const loop = [...testimonials, ...testimonials];

  return (
    <main className="page home">
      <HeroStage />

      <section className="ticker-band" aria-label="能力标签">
        <Ticker items={tickerSkills} speed={28} />
      </section>

      <section className="band about-band" id="about">
        <div className="shell about-stack">
          <p className="eyebrow">{sectionCopy.aboutLabel}</p>
          <h2 className="h-display h2">{about.headline}</h2>
          <p className="lede about-intro">{about.intro}</p>
          <div className="about-stats">
            {about.stats.map((s) => (
              <motion.div
                key={s.label}
                className="about-stat glass-panel"
                whileHover={{ y: -3 }}
              >
                <span>{s.label}</span>
                <strong>{s.value}</strong>
              </motion.div>
            ))}
          </div>
          <div className="hobby-row">
            {about.hobbies.map((h) => (
              <motion.span
                key={h}
                className="chip"
                whileHover={{ y: -2, scale: 1.04 }}
              >
                {h}
              </motion.span>
            ))}
          </div>
        </div>
      </section>

      <DeviceShowcase />

      <section className="band services-band" id="services">
        <div className="shell">
          <p className="eyebrow">{sectionCopy.servicesLabel}</p>
          <h2 className="h-display h2">{sectionCopy.servicesTitle}</h2>
          <div className="service-grid">
            {services.map((s, i) => (
              <motion.article
                key={s.title}
                className="service-card glass-panel"
                initial={{ opacity: 0, y: 24 }}
                whileInView={{ opacity: 1, y: 0 }}
                viewport={{ once: true, margin: "-40px" }}
                transition={{ delay: i * 0.05, duration: 0.45 }}
                whileHover={{ y: -6, scale: 1.01 }}
              >
                <h3>{s.title}</h3>
                <p>{s.body}</p>
              </motion.article>
            ))}
          </div>
        </div>
      </section>

      <section className="band features-deep" id="features">
        <div className="shell features-deep-head">
          <p className="eyebrow">{sectionCopy.worksLabel}</p>
          <h2 className="h-display h2">{sectionCopy.worksTitle}</h2>
          <p className="lede">{sectionCopy.worksSub}</p>
        </div>

        {cases.map((c, i) => (
          <article
            key={c.slug}
            id={c.slug}
            className={`feature-block shell${i % 2 === 1 ? " is-flip" : ""}`}
          >
            <motion.div
              className="feature-block-copy"
              initial={{ opacity: 0, y: 24 }}
              whileInView={{ opacity: 1, y: 0 }}
              viewport={{ once: true, margin: "-60px" }}
              transition={{ duration: 0.5 }}
            >
              <p className="eyebrow">{c.blurb}</p>
              <h3 className="h-display feature-block-title">{c.title}</h3>
              <p className="feature-block-overview">{c.overview}</p>
              <div className="feature-block-cols">
                <div>
                  <p className="feature-col-label">包含</p>
                  <ul className="case-features">
                    {c.features.map((f) => (
                      <li key={f}>{f}</li>
                    ))}
                  </ul>
                </div>
                <div>
                  <p className="feature-col-label">路径</p>
                  <ol className="case-flow">
                    {c.flow.map((step, si) => (
                      <li key={step}>
                        <span>{String(si + 1).padStart(2, "0")}</span>
                        {step}
                      </li>
                    ))}
                  </ol>
                </div>
              </div>
            </motion.div>
            <motion.div
              className="feature-block-device"
              initial={{ opacity: 0, y: 28 }}
              whileInView={{ opacity: 1, y: 0 }}
              viewport={{ once: true, margin: "-60px" }}
              transition={{ duration: 0.55, delay: 0.05 }}
            >
              <img src={c.device} alt={c.title} loading="lazy" />
            </motion.div>
          </article>
        ))}
      </section>

      <section className="band tools-band">
        <div className="shell">
          <p className="eyebrow">{sectionCopy.expertiseLabel}</p>
          <h2 className="h-display h2">{sectionCopy.expertiseTitle}</h2>
          <div className="tools-row">
            {tools.map((t) => (
              <motion.article
                key={t.name}
                className={`tool-card tone-${t.tone}`}
                whileHover={{ y: -4 }}
                transition={{ type: "spring", stiffness: 300, damping: 22 }}
              >
                <h3>{t.name}</h3>
                <p>{t.body}</p>
              </motion.article>
            ))}
          </div>
        </div>
      </section>

      <section className="band testimonials">
        <div className="shell testimonials-head">
          <p className="eyebrow">{sectionCopy.testimonialsLabel}</p>
          <h2 className="h-display h2">{sectionCopy.testimonialsTitle}</h2>
          <p className="lede">{sectionCopy.testimonialsSub}</p>
        </div>
        <div className="testimonial-marquee" aria-label="用户评价">
          <div className="testimonial-track">
            {loop.map((t, i) => (
              <motion.blockquote
                key={`${t.name}-${i}`}
                className="testimonial-card glass-panel"
                whileHover={{ y: -4, scale: 1.015 }}
              >
                <header className="testimonial-who">
                  <img src={t.avatar} alt="" width={40} height={40} />
                  <div>
                    <strong>{t.name}</strong>
                    <span>{t.role}</span>
                  </div>
                </header>
                <p>{t.quote}</p>
              </motion.blockquote>
            ))}
          </div>
        </div>
      </section>

      <section className="band faq-band" id="faq">
        <div className="shell faq-layout">
          <div>
            <p className="eyebrow">{sectionCopy.faqLabel}</p>
            <h2 className="h-display h2">{sectionCopy.faqTitle}</h2>
            <p className="lede">{sectionCopy.faqLede}</p>
          </div>
          <FaqAccordion items={faqs} />
        </div>
      </section>

      <ContactFooter />
    </main>
  );
}
