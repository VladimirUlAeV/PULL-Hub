import { Window } from "@wailsio/runtime";

export function TitleBar() {
  return (
    <header className="titlebar">
      <div className="titlebar-controls">
        <button
          type="button"
          className="titlebar-btn"
          aria-label="Свернуть"
          onClick={() => {
            void Window.Minimise();
          }}
        >
          <svg width="12" height="12" viewBox="0 0 12 12" fill="none">
            <path d="M2 6H10" stroke="currentColor" strokeWidth="1.2" strokeLinecap="round" />
          </svg>
        </button>

        <button
          type="button"
          className="titlebar-btn"
          aria-label="Развернуть"
          onClick={() => {
            void Window.ToggleMaximise();
          }}
        >
          <svg width="11" height="11" viewBox="0 0 12 12" fill="none">
            <rect
              x="2"
              y="2"
              width="8"
              height="8"
              rx="1.5"
              stroke="currentColor"
              strokeWidth="1.2"
            />
          </svg>
        </button>

        <button
          type="button"
          className="titlebar-btn titlebar-btn--close"
          aria-label="Закрыть"
          onClick={() => {
            void Window.Close();
          }}
        >
          <svg width="12" height="12" viewBox="0 0 12 12" fill="none">
            <path
              d="M2.5 2.5L9.5 9.5M9.5 2.5L2.5 9.5"
              stroke="currentColor"
              strokeWidth="1.2"
              strokeLinecap="round"
            />
          </svg>
        </button>
      </div>
    </header>
  );
}