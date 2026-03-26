use tauri::{
  menu::{Menu, MenuItem},
  tray::{MouseButton, MouseButtonState, TrayIconBuilder, TrayIconEvent},
  Manager, State, Window, Emitter, PhysicalPosition,
};
use tauri_plugin_store::Store;
use tauri_plugin_notification::NotificationExt;
use serde::{Deserialize, Serialize};
use std::collections::HashMap;
// use tauri_plugin_autostart::AutostartExt;

#[derive(serde::Serialize, serde::Deserialize)]
struct AppSettings {
  dark_mode: bool,
  always_on_top: bool,
  auto_start: bool,
  notifications: bool,
}

// AI-related data structures
#[derive(Serialize, Deserialize, Clone)]
pub struct Event {
  #[serde(rename = "type")]
  pub event_type: String,
  pub source: String,
  pub title: String,
  pub description: String,
  pub metadata: HashMap<String, serde_json::Value>,
  #[serde(rename = "received_at")]
  pub received_at: Option<String>,
}

#[derive(Serialize, Deserialize, Clone)]
pub struct ActionSuggestion {
  pub action: String,
  pub confidence: f64,
  pub reasoning: String,
  pub priority: String,
  #[serde(rename = "draft_reply")]
  pub draft_reply: Option<String>,
}

#[derive(Serialize, Deserialize, Clone)]
pub struct Model {
  pub id: String,
  pub name: String,
  pub size: i64,
  pub available: bool,
  pub provider: String,
}

#[derive(Serialize, Deserialize, Clone)]
pub struct AIConfig {
  pub mode: String,
  #[serde(rename = "privacyMode")]
  pub privacy_mode: bool,
  #[serde(rename = "localModel")]
  pub local_model: String,
}

#[derive(Serialize, Deserialize, Clone)]
pub struct ProviderHealth {
  pub local: String,
  pub cloud: String,
  pub enterprise: String,
}

#[derive(Serialize, Deserialize, Clone)]
pub struct CompletionRequest {
  pub model: String,
  pub messages: Vec<Message>,
  pub temperature: Option<f64>,
  #[serde(rename = "max_tokens")]
  pub max_tokens: Option<i32>,
  pub stream: Option<bool>,
  pub format: Option<String>,
}

#[derive(Serialize, Deserialize, Clone)]
pub struct Message {
  pub role: String,
  pub content: String,
}

#[derive(Serialize, Deserialize, Clone)]
pub struct CompletionResponse {
  pub id: String,
  pub model: String,
  pub content: String,
  pub usage: TokenUsage,
  pub latency: i64,
}

#[derive(Serialize, Deserialize, Clone)]
pub struct TokenUsage {
  #[serde(rename = "prompt_tokens")]
  pub prompt_tokens: i32,
  #[serde(rename = "completion_tokens")]
  pub completion_tokens: i32,
  #[serde(rename = "total_tokens")]
  pub total_tokens: i32,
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

// AI Commands

#[tauri::command]
async fn ai_suggest_actions(event: Event) -> Result<Vec<ActionSuggestion>, String> {
  let client = reqwest::Client::new();
  
  let response = client
    .post("http://localhost:8765/api/v1/ai/suggest-actions")
    .json(&event)
    .send()
    .await
    .map_err(|e| format!("Failed to send request: {}", e))?;
  
  if !response.status().is_success() {
    let error_text = response.text().await.unwrap_or_else(|_| "Unknown error".to_string());
    return Err(format!("API error: {}", error_text));
  }
  
  let result: serde_json::Value = response
    .json()
    .await
    .map_err(|e| format!("Failed to parse response: {}", e))?;
  
  let suggestions: Vec<ActionSuggestion> = serde_json::from_value(
    result["suggestions"].clone()
  ).map_err(|e| format!("Failed to parse suggestions: {}", e))?;
  
  Ok(suggestions)
}

#[tauri::command]
async fn ai_get_models() -> Result<Vec<Model>, String> {
  let client = reqwest::Client::new();
  
  let response = client
    .get("http://localhost:8765/api/v1/ai/models")
    .send()
    .await
    .map_err(|e| format!("Failed to send request: {}", e))?;
  
  if !response.status().is_success() {
    let error_text = response.text().await.unwrap_or_else(|_| "Unknown error".to_string());
    return Err(format!("API error: {}", error_text));
  }
  
  let result: serde_json::Value = response
    .json()
    .await
    .map_err(|e| format!("Failed to parse response: {}", e))?;
  
  let models: Vec<Model> = serde_json::from_value(
    result["models"].clone()
  ).map_err(|e| format!("Failed to parse models: {}", e))?;
  
  Ok(models)
}

#[tauri::command]
async fn ai_pull_model(
  window: Window,
  model: String,
) -> Result<(), String> {
  let client = reqwest::Client::new();
  
  let response = client
    .post("http://localhost:8765/api/v1/ai/models/pull")
    .json(&serde_json::json!({ "model": model }))
    .send()
    .await
    .map_err(|e| format!("Failed to send request: {}", e))?;
  
  if !response.status().is_success() {
    let error_text = response.text().await.unwrap_or_else(|_| "Unknown error".to_string());
    return Err(format!("API error: {}", error_text));
  }
  
  // Emit progress event to window
  let _ = window.emit("ai-model-pull-progress", serde_json::json!({
    "model": model,
    "status": "completed"
  }));
  
  Ok(())
}

#[tauri::command]
async fn ai_health_check() -> Result<ProviderHealth, String> {
  let client = reqwest::Client::new();
  
  let response = client
    .get("http://localhost:8765/api/v1/ai/health")
    .send()
    .await
    .map_err(|e| format!("Failed to send request: {}", e))?;
  
  if !response.status().is_success() {
    let error_text = response.text().await.unwrap_or_else(|_| "Unknown error".to_string());
    return Err(format!("API error: {}", error_text));
  }
  
  let health: ProviderHealth = response
    .json()
    .await
    .map_err(|e| format!("Failed to parse response: {}", e))?;
  
  Ok(health)
}

#[tauri::command]
async fn ai_update_settings(config: AIConfig) -> Result<(), String> {
  let client = reqwest::Client::new();
  
  let response = client
    .put("http://localhost:8765/api/v1/ai/settings")
    .json(&config)
    .send()
    .await
    .map_err(|e| format!("Failed to send request: {}", e))?;
  
  if !response.status().is_success() {
    let error_text = response.text().await.unwrap_or_else(|_| "Unknown error".to_string());
    return Err(format!("API error: {}", error_text));
  }
  
  Ok(())
}

#[tauri::command]
async fn ai_get_settings() -> Result<AIConfig, String> {
  let client = reqwest::Client::new();
  
  let response = client
    .get("http://localhost:8765/api/v1/ai/settings")
    .send()
    .await
    .map_err(|e| format!("Failed to send request: {}", e))?;
  
  if !response.status().is_success() {
    let error_text = response.text().await.unwrap_or_else(|_| "Unknown error".to_string());
    return Err(format!("API error: {}", error_text));
  }
  
  let config: AIConfig = response
    .json()
    .await
    .map_err(|e| format!("Failed to parse response: {}", e))?;
  
  Ok(config)
}

#[tauri::command]
async fn ai_complete(request: CompletionRequest) -> Result<CompletionResponse, String> {
  let client = reqwest::Client::new();
  
  let response = client
    .post("http://localhost:8765/api/v1/ai/complete")
    .json(&request)
    .send()
    .await
    .map_err(|e| format!("Failed to send request: {}", e))?;
  
  if !response.status().is_success() {
    let error_text = response.text().await.unwrap_or_else(|_| "Unknown error".to_string());
    return Err(format!("API error: {}", error_text));
  }
  
  let completion: CompletionResponse = response
    .json()
    .await
    .map_err(|e| format!("Failed to parse response: {}", e))?;
  
  Ok(completion)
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
      send_notification,
      ai_suggest_actions,
      ai_get_models,
      ai_pull_model,
      ai_health_check,
      ai_update_settings,
      ai_get_settings,
      ai_complete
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
                // Position window near tray icon
                if let Ok(Some(rect)) = tray.rect() {
                    // Get window size
                    if let Ok(size) = window.outer_size() {
                      let scale_factor = window.scale_factor().unwrap_or(1.0);
                      let rect_pos: tauri::PhysicalPosition<i32> = rect.position.to_physical(scale_factor);
                      let rect_size: tauri::PhysicalSize<u32> = rect.size.to_physical(scale_factor);

                      // Calculate position based on OS
                      #[cfg(target_os = "macos")]
                      {
                        // macOS: tray is at top, position window below it
                        let x = rect_pos.x - (size.width as i32 / 2) + (rect_size.width as i32 / 2);
                        let y = rect_pos.y + rect_size.height as i32 + 5; // 5px gap
                        let _ = window.set_position(PhysicalPosition::new(x, y));
                      }
                      
                      #[cfg(target_os = "windows")]
                      {
                        // Windows: tray is usually at bottom-right
                        let x = rect_pos.x - size.width as i32 + rect_size.width as i32;
                        let y = rect_pos.y - size.height as i32 - 5; // 5px gap above
                        let _ = window.set_position(PhysicalPosition::new(x, y));
                      }
                      
                      #[cfg(target_os = "linux")]
                      {
                        // Linux: tray position varies, default to top-right
                        let x = rect_pos.x - (size.width as i32 / 2) + (rect_size.width as i32 / 2);
                        let y = rect_pos.y + rect_size.height as i32 + 5;
                        let _ = window.set_position(PhysicalPosition::new(x, y));
                      }
                    }
                }
                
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