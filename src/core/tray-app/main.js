const { app, BrowserWindow, Tray, nativeImage } = require('electron');
const path = require('path');

let tray = null;
let window = null;

function createWindow() {
  window = new BrowserWindow({
    width: 380,
    height: 600,
    show: false,
    frame: false,
    resizable: false,
    transparent: true,
    skipTaskbar: true,
    webPreferences: {
      nodeIntegration: true,
      contextIsolation: false
    }
  });

  window.loadFile('index.html');

  // Hide when loses focus
  window.on('blur', () => {
    if (!window.webContents.isDevToolsOpened()) {
      window.hide();
    }
  });
}

function createTray() {
  // Simple placeholder icon - replace with actual icon later
  const icon = nativeImage.createFromDataURL(
    'data:image/png;base64,iVBORw0KGgoAAAANSUhEUgAAACAAAAAgCAYAAABzenr0AAAAAXNSR0IArs4c6QAAAVlJREFUWEftl7FKA0EQhv9ZEhARrCy0sbOxsbQQbHwBn8DGVxD7dBY+gY2lWNlY2NnZWAgWihYWCkKC3MqcXJbLZXdvL5fCU918M/vtzOzuAPNeNOccdgBW/wOYOgcqwBeBqU/BSgB4AHYB3Cq7BOBK+T0AcN/lJAM4APCkbPtKxgmABRWzBmATwI2yLQIoHQAJTfleAFhWsWcANgB8KFsCoHAAJDRl+wlgRfneAKRqcwOkK/fIPGo+r5gqJGXj5ReAbRVL+UoAeG68R5uH4rWvkSpIrwl9z/RMnkB6DqNAUgB2SHoRRqLvY+6c86GfKL8O4EvZlpUsFEipYycRqyL+pV1TFfRuSNeknhWMSxXSIHM3JIrOYqN6gREgbEDYgLABf7+FMZcCW8f3kv9XW8f3cqeA/B2f2j+SdwS+p9E/f+6+S8/fIYTTd6r9I+EeqfUH3z59MD8fWzoAAAAASUVORK5CYII='
  );
  
  tray = new Tray(icon);
  tray.setToolTip('Work Dashboard');

  tray.on('click', () => {
    toggleWindow();
  });
}

function toggleWindow() {
  if (window.isVisible()) {
    window.hide();
  } else {
    showWindow();
  }
}

function showWindow() {
  const position = getWindowPosition();
  window.setPosition(position.x, position.y, false);
  window.show();
  window.focus();
}

function getWindowPosition() {
  const windowBounds = window.getBounds();
  const trayBounds = tray.getBounds();

  // Position window below tray icon
  const x = Math.round(trayBounds.x + (trayBounds.width / 2) - (windowBounds.width / 2));
  const y = Math.round(trayBounds.y + trayBounds.height + 4);

  return { x, y };
}

app.whenReady().then(() => {
  createTray();
  createWindow();
});

app.on('window-all-closed', (e) => {
  e.preventDefault();
});

app.on('before-quit', () => {
  window.removeAllListeners('close');
  window.close();
});

