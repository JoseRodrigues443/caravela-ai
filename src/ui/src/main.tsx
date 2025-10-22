import React from "react";
import ReactDOM from "react-dom/client";
import App from "./App";
import "./index.css";
import { LogicalPosition } from "@tauri-apps/api/dpi";
import { Window } from "@tauri-apps/api/window";

async function setPositionToBottomRight() {
  const appWindow = Window.getCurrent();
  const { width: innerWidth, height: innerHeight } = await appWindow.innerSize();
  const windowWidth = 450;
  const windowHeight = 350;
  const x = innerWidth - windowWidth - 10;
  const y = innerHeight - windowHeight - 10;

  await appWindow.setPosition(new LogicalPosition(x, y));
}

setPositionToBottomRight();

ReactDOM.createRoot(document.getElementById("root")!).render(
  <React.StrictMode>
    <App />
  </React.StrictMode>
);
