import Header from "@/components/Header";
import styles from "./TopPage.module.css";

const features = [
  {
    icon: "🤖",
    title: "AI がプランを提案",
    description:
      "行き先、日程、予算を伝えるだけで旅程を自動生成。雨天時の代替案も提案します。",
  },
  {
    icon: "👥",
    title: "グループで共有",
    description:
      "作成したプランをメンバーと共有。チャットで相談しながらリアルタイムに調整できます。",
  },
  {
    icon: "📸",
    title: "写真・アルバム",
    description:
      "旅行中の写真・動画をまとめてアップロード。旅が終わったらアルバムとして振り返れます。",
  },
  {
    icon: "🗺️",
    title: "プランを再利用",
    description:
      "人気の公開プランを複製して自分たち向けにカスタマイズ。ゼロから考える手間を省きます。",
  },
];

export default function TopPage() {
  return (
    <div className={styles.page}>
      <Header />

      {/* Hero */}
      <section className={styles.hero}>
        <div className={styles.heroInner}>
          <span className={styles.badge}>旅行計画をもっとかんたんに</span>
          <h1 className={styles.heroTitle}>
            AI と一緒に、
            <br />
            最高の旅をつくろう
          </h1>
          <p className={styles.heroSubtitle}>
            プラン作成から共有・当日の進行・思い出の保存まで、
            <br className={styles.br} />
            旅のすべてをひとつのアプリで完結させます。
          </p>
          <div className={styles.heroActions}>
            <button type="button" className={styles.btnPrimary}>
              無料で始める
            </button>
            <button type="button" className={styles.btnSecondary}>
              プランを探す
            </button>
          </div>
        </div>
        <div className={styles.heroVisual}>
          <div className={styles.heroCard}>
            <div className={styles.cardHeader}>
              <span
                className={styles.cardDot}
                style={{ background: "#ef4444" }}
              />
              <span
                className={styles.cardDot}
                style={{ background: "#f59e0b" }}
              />
              <span
                className={styles.cardDot}
                style={{ background: "#22c55e" }}
              />
            </div>
            <div className={styles.cardBody}>
              <p className={styles.cardLabel}>AI プラン生成中...</p>
              <div className={styles.cardItem}>📍 京都・大阪 3泊4日</div>
              <div className={styles.cardItem}>🗓️ 4月10日(木) 〜 13日(日)</div>
              <div className={styles.cardItem}>👥 友人 4人</div>
              <div className={styles.cardItem}>💰 予算 60,000円 / 人</div>
              <div className={styles.cardDivider} />
              <div className={styles.cardSchedule}>
                <div className={styles.scheduleRow}>
                  <span className={styles.scheduleTime}>09:00</span>
                  <span className={styles.scheduleEvent}>
                    東京駅 → 京都駅（新幹線）
                  </span>
                </div>
                <div className={styles.scheduleRow}>
                  <span className={styles.scheduleTime}>12:30</span>
                  <span className={styles.scheduleEvent}>錦市場でランチ</span>
                </div>
                <div className={styles.scheduleRow}>
                  <span className={styles.scheduleTime}>14:00</span>
                  <span className={styles.scheduleEvent}>伏見稲荷大社</span>
                </div>
              </div>
            </div>
          </div>
        </div>
      </section>

      {/* Features */}
      <section className={styles.features}>
        <div className={styles.sectionInner}>
          <h2 className={styles.sectionTitle}>Trip Planner でできること</h2>
          <p className={styles.sectionSubtitle}>
            旅行の「考える」から「思い出にする」まで、すべてをサポートします。
          </p>
          <div className={styles.featureGrid}>
            {features.map((f) => (
              <div key={f.title} className={styles.featureCard}>
                <span className={styles.featureIcon}>{f.icon}</span>
                <h3 className={styles.featureTitle}>{f.title}</h3>
                <p className={styles.featureDesc}>{f.description}</p>
              </div>
            ))}
          </div>
        </div>
      </section>

      {/* CTA */}
      <section className={styles.cta}>
        <div className={styles.sectionInner}>
          <h2 className={styles.ctaTitle}>さっそく旅行プランを作ってみよう</h2>
          <p className={styles.ctaSubtitle}>
            無料で利用できます。アカウント登録ですぐに始められます。
          </p>
          <button type="button" className={styles.btnPrimary}>
            無料で始める →
          </button>
        </div>
      </section>

      {/* Footer */}
      <footer className={styles.footer}>
        <p>© 2026 Trip Planner. All rights reserved.</p>
      </footer>
    </div>
  );
}
