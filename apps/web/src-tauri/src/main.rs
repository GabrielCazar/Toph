#![cfg_attr(not(debug_assertions), windows_subsystem = "windows")]

use std::{
    net::TcpStream,
    path::PathBuf,
    process::{Child, Command},
    sync::Mutex,
    thread,
    time::Duration,
};
use tauri::{Manager, RunEvent};

struct ApiProcess(Mutex<Child>);

fn api_binary<R: tauri::Runtime>(app: &tauri::App<R>) -> Result<PathBuf, Box<dyn std::error::Error>> {
    if let Some(path) = std::env::var_os("NOTAS_API_BIN") {
        return Ok(PathBuf::from(path));
    }
    let binary = if cfg!(target_os = "windows") {
        "resources/notas-api.exe"
    } else {
        "resources/notas-api"
    };
    Ok(app.path().resource_dir()?.join(binary))
}

fn wait_for_api(child: &mut Child) -> Result<(), Box<dyn std::error::Error>> {
    for _ in 0..100 {
        if TcpStream::connect(("127.0.0.1", 8080)).is_ok() {
            return Ok(());
        }
        if let Some(status) = child.try_wait()? {
            return Err(format!("Notas API stopped during startup: {status}").into());
        }
        thread::sleep(Duration::from_millis(50));
    }
    Err("Notas API did not start listening on 127.0.0.1:8080".into())
}

fn main() {
    let app = tauri::Builder::default()
        .setup(|app| {
            let mut api = Command::new(api_binary(app)?).spawn()?;
            wait_for_api(&mut api)?;
            app.manage(ApiProcess(Mutex::new(api)));
            Ok(())
        })
        .build(tauri::generate_context!())
        .expect("could not start Notas desktop");

    app.run(|handle, event| {
        if matches!(event, RunEvent::Exit) {
            if let Some(api) = handle.try_state::<ApiProcess>() {
                if let Ok(mut child) = api.0.lock() {
                    let _ = child.kill();
                    let _ = child.wait();
                }
            }
        }
    });
}
