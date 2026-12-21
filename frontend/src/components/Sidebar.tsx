import { useDownloadsBadge } from "../context/DownloadsContext";
import { CheckIcon } from "./Icons";

export type PageId = "home" | "downloads" | "settings";

interface SidebarProps {
  activePage: PageId;
  onSelectPage: (page: PageId) => void;
}

export function Sidebar({ activePage, onSelectPage }: SidebarProps) {
  const { activeCount, allCompleted } = useDownloadsBadge();

  return (
    <aside className="sidebar">
      <div className="sidebar-brand-slot">
        <button
          type="button"
          className={`sidebar-brand ${
            activePage === "home" ? "sidebar-brand--active" : ""
          }`}
          onClick={() => onSelectPage("home")}
          aria-label="На главную"
        >
          <span className="sidebar-brand-text">PULL HUB</span>
        </button>
      </div>

      <nav className="sidebar-nav" aria-label="Навигация">
        <button
          type="button"
          className={`sidebar-btn ${
            activePage === "downloads" ? "sidebar-btn--active" : ""
          }`}
          onClick={() => onSelectPage("downloads")}
        >
          <span className="sidebar-btn-icon">
            <svg width="20" height="20" viewBox="0 0 24 24" fill="none">
              <rect
                x="3.5"
                y="3.5"
                width="17"
                height="17"
                rx="4.5"
                stroke="currentColor"
                strokeWidth="1.6"
              />
              <path
                d="M12 8V15.5M12 15.5L8.75 12.25M12 15.5L15.25 12.25"
                stroke="currentColor"
                strokeWidth="1.6"
                strokeLinecap="round"
                strokeLinejoin="round"
              />
            </svg>

            {activeCount > 0 && (
              <span
                className="sidebar-badge"
                aria-label={`Активных загрузок: ${activeCount}`}
              >
                {activeCount > 99 ? "99+" : activeCount}
              </span>
            )}

            {allCompleted && (
              <span
                className="sidebar-badge sidebar-badge--done"
                aria-label="Все загрузки завершены"
              >
                <CheckIcon size={10} strokeWidth={1.7} />
              </span>
            )}
          </span>
          <span className="sidebar-btn-label">Загрузки</span>
        </button>

        <button
          type="button"
          className={`sidebar-btn ${
            activePage === "settings" ? "sidebar-btn--active" : ""
          }`}
          onClick={() => onSelectPage("settings")}
        >
          <span className="sidebar-btn-icon">
            <svg width="20" height="20" viewBox="0 0 24 24" fill="none">
              <circle
                cx="12"
                cy="12"
                r="3"
                stroke="currentColor"
                strokeWidth="1.6"
              />
              <path
                d="M19.4 15a1.65 1.65 0 0 0 .33 1.82l.06.06a2 2 0 1 1-2.83 2.83l-.06-.06a1.65 1.65 0 0 0-1.82-.33 1.65 1.65 0 0 0-1 1.51V21a2 2 0 1 1-4 0v-.09a1.65 1.65 0 0 0-1-1.51 1.65 1.65 0 0 0-1.82.33l-.06.06a2 2 0 1 1-2.83-2.83l.06-.06a1.65 1.65 0 0 0 .33-1.82 1.65 1.65 0 0 0-1.51-1H3a2 2 0 1 1 0-4h.09a1.65 1.65 0 0 0 1.51-1 1.65 1.65 0 0 0-.33-1.82l-.06-.06a2 2 0 1 1 2.83-2.83l.06.06a1.65 1.65 0 0 0 1.82.33h.08a1.65 1.65 0 0 0 1-1.51V3a2 2 0 1 1 4 0v.09a1.65 1.65 0 0 0 1 1.51h.08a1.65 1.65 0 0 0 1.82-.33l.06-.06a2 2 0 1 1 2.83 2.83l-.06.06a1.65 1.65 0 0 0-.33 1.82v.08a1.65 1.65 0 0 0 1.51 1H21a2 2 0 1 1 0 4h-.09a1.65 1.65 0 0 0-1.51 1Z"
                stroke="currentColor"
                strokeWidth="1.5"
                strokeLinecap="round"
                strokeLinejoin="round"
              />
            </svg>
          </span>
          <span className="sidebar-btn-label">Настройки</span>
        </button>
      </nav>
    </aside>
  );
}