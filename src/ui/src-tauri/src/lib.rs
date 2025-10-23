use tauri::{
  menu::{Menu, MenuItem},
  tray::{MouseButton, MouseButtonState, TrayIconBuilder, TrayIconEvent},
  Manager, State,
};
use tauri_plugin_store::Store;
use tauri_plugin_notification::NotificationExt;
// use tauri_plugin_autostart::AutostartExt;

#[derive(serde::Serialize, serde::Deserialize)]
struct AppSettings {
  dark_mode: bool,
  always_on_top: bool,
  auto_start: bool,
  notifications: bool,
}

#[tauri::command]
async fn get_settings(store: State<'_, Store<tauri::Wry>>) -> Result<AppSettings, String> {
  let settings = store.get("settings");
  
  match settings {
    Some(value) => {
      serde_json::from_value(value)
        .map_err(|e| format!("Failed to parse settings: {}", e))
    },
    None => Ok(AppSettings {
      dark_mode: true,
      always_on_top: true,
      auto_start: false,
      notifications: true,
    }),
  }
}

#[tauri::command]
async fn update_settings(
  store: State<'_, Store<tauri::Wry>>,
  settings: AppSettings,
) -> Result<(), String> {
  let value = serde_json::to_value(settings)
    .map_err(|e| format!("Failed to serialize settings: {}", e))?;
  
  store.set("settings", value);
  
  Ok(())
}

#[tauri::command]
async fn toggle_always_on_top(
  window: tauri::WebviewWindow,
  store: State<'_, Store<tauri::Wry>>,
) -> Result<bool, String> {
  let current_settings = get_settings(store.clone()).await?;
  let new_always_on_top = !current_settings.always_on_top;
  
  window.set_always_on_top(new_always_on_top)
    .map_err(|e| format!("Failed to set always on top: {}", e))?;
  
  let updated_settings = AppSettings {
    always_on_top: new_always_on_top,
    ..current_settings
  };
  
  update_settings(store, updated_settings).await?;
  
  Ok(new_always_on_top)
}

#[tauri::command]
async fn toggle_auto_start(
  _app: tauri::AppHandle,
  store: State<'_, Store<tauri::Wry>>,
) -> Result<bool, String> {
  let current_settings = get_settings(store.clone()).await?;
  let new_auto_start = !current_settings.auto_start;
  
  // TODO: Implement autostart functionality when plugin API is stable
  // if new_auto_start {
  //   app.autostart().enable()
  //     .map_err(|e| format!("Failed to enable autostart: {}", e))?;
  // } else {
  //   app.autostart().disable()
  //     .map_err(|e| format!("Failed to disable autostart: {}", e))?;
  // }
  
  let updated_settings = AppSettings {
    auto_start: new_auto_start,
    ..current_settings
  };
  
  update_settings(store, updated_settings).await?;
  
  Ok(new_auto_start)
}

#[tauri::command]
async fn send_notification(
  app: tauri::AppHandle,
  title: String,
  body: String,
) -> Result<(), String> {
  app.notification()
    .builder()
    .title(title)
    .body(body)
    .show()
    .map_err(|e| format!("Failed to send notification: {}", e))?;
  
  Ok(())
}

#[cfg_attr(mobile, tauri::mobile_entry_point)]
pub fn run() {
  tauri::Builder::default()
    .plugin(tauri_plugin_store::Builder::default().build())
    .plugin(tauri_plugin_notification::init())
    // .plugin(tauri_plugin_autostart::init(tauri_plugin_autostart::MacosLauncher::LaunchAgent, None))
    .invoke_handler(tauri::generate_handler![
      get_settings,
      update_settings,
      toggle_always_on_top,
      toggle_auto_start,
      send_notification
    ])
    .setup(|app| {
      if cfg!(debug_assertions) {
        app.handle().plugin(
          tauri_plugin_log::Builder::default()
            .level(log::LevelFilter::Info)
            .build(),
        )?;
      }

      // Create system tray menu
      let quit_item = MenuItem::with_id(app, "quit", "Quit", true, None::<&str>)?;
      let show_item = MenuItem::with_id(app, "show", "Show Caravela AI", true, None::<&str>)?;
      let menu = Menu::with_items(app, &[&show_item, &quit_item])?;

      // Build the system tray
      let _tray = TrayIconBuilder::with_id("main")
        .menu(&menu)
        .show_menu_on_left_click(false)
        .on_menu_event(|app, event| match event.id.as_ref() {
          "quit" => {
            app.exit(0);
          }
          "show" => {
            if let Some(window) = app.get_webview_window("main") {
              let _ = window.show();
              let _ = window.set_focus();
            }
          }
          _ => {}
        })
        .on_tray_icon_event(|tray, event| {
          if let TrayIconEvent::Click {
            button: MouseButton::Left,
            button_state: MouseButtonState::Up,
            ..
          } = event
          {
            let app = tray.app_handle();
            if let Some(window) = app.get_webview_window("main") {
              if window.is_visible().unwrap_or(false) {
                let _ = window.hide();
              } else {
                let _ = window.show();
                let _ = window.set_focus();
              }
            }
          }
        })
        .build(app)?;

      Ok(())
    })
    .run(tauri::generate_context!())
    .expect("error while running tauri application");
}
