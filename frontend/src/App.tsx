import { useState } from "react";
import "./styles/theme.css";
import { ConfigProvider } from "./context/ConfigContext";
import { DownloadsProvider } from "./context/DownloadsContext";
import { TitleBar } from "./components/TitleBar";
import { Sidebar, type PageId } from "./components/Sidebar";
import { HomePage } from "./pages/HomePage";
import { DownloadsPage } from "./pages/DownloadsPage";
import { SettingsPage } from "./pages/SettingsPage";

export function App() {
  const [activePage, setActivePage] = useState<PageId>("home");

  return (
    <ConfigProvider>
      <DownloadsProvider>
        <div className="app-shell">
          <Sidebar activePage={activePage} onSelectPage={setActivePage} />

          <div className="content-column">
            <TitleBar />

            <main className="main-content">
              <div
                style={{ display: activePage === "home" ? "contents" : "none" }}
              >
                <HomePage />
              </div>
              {activePage === "downloads" && <DownloadsPage />}
              {activePage === "settings" && <SettingsPage />}
            </main>
          </div>
        </div>
      </DownloadsProvider>
    </ConfigProvider>
  );
}

export default App;