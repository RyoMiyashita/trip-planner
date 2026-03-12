import { Link } from "react-router-dom";
import styles from "./Header.module.css";

export default function Header() {
  return (
    <header className={styles.header}>
      <div className={styles.inner}>
        <Link to="/" className={styles.logo}>
          <svg
            width="24"
            height="24"
            viewBox="0 0 24 24"
            fill="none"
            stroke="currentColor"
            strokeWidth="2"
            strokeLinecap="round"
            strokeLinejoin="round"
            role="img"
            aria-labelledby="trip-planner-logo-title"
          >
            <title id="trip-planner-logo-title">Trip Planner logo</title>
            <circle cx="12" cy="10" r="3" />
            <path d="M12 2a8 8 0 0 0-8 8c0 5.25 8 14 8 14s8-8.75 8-14a8 8 0 0 0-8-8z" />
          </svg>
          <span>Trip Planner</span>
        </Link>
        <nav className={styles.nav}>
          <Link to="/plans" className={styles.navLink}>
            プランを探す
          </Link>
          <Link to="/features" className={styles.navLink}>
            機能
          </Link>
        </nav>
        <div className={styles.actions}>
          <button type="button" className={styles.btnLogin}>
            ログイン
          </button>
          <button type="button" className={styles.btnSignup}>
            無料で始める
          </button>
        </div>
      </div>
    </header>
  );
}
