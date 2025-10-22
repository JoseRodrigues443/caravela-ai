import React from "react";
import ReactDOM from "react-dom/client";
import App from "./App";
import "./index.css";

// Extend Window interface for Tauri
declare global {
  interface Window {
    __TAURI__?: any;
  }
}

// Only run window positioning in Tauri environment
async function setPositionToBottomRight() {
  try {
    // Check if we're in Tauri environment
    if (typeof window !== 'undefined' && window.__TAURI__) {
      const { LogicalPosition } = await import("@tauri-apps/api/dpi");
      const { Window } = await import("@tauri-apps/api/window");
      
      const appWindow = Window.getCurrent();
      const { width: innerWidth, height: innerHeight } = await appWindow.innerSize();
      const windowWidth = 450;
      const windowHeight = 350;
      const x = innerWidth - windowWidth - 10;
      const y = innerHeight - windowHeight - 10;

      await appWindow.setPosition(new LogicalPosition(x, y));
    }
  } catch (error) {
    console.log('Window positioning not available in browser mode');
  }
}

setPositionToBottomRight();

ReactDOM.createRoot(document.getElementById("root")!).render(
  <React.StrictMode>
    <App />
  </React.StrictMode>
);
