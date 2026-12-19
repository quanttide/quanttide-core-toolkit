use quanttide_core::{Category, Storage, default_dir, env_key};

fn temp_dir(prefix: &str) -> std::path::PathBuf {
    let path = std::env::temp_dir().join(format!("{prefix}-{}", std::process::id()));
    std::fs::create_dir_all(&path).unwrap();
    path
}

#[test]
fn dirs_created_under_app_name() {
    let store = Storage::new("my-app");
    for category in Category::all() {
        let path = store.dir(category).unwrap();
        assert!(path.to_string_lossy().contains("my-app"), "{path:?}");
        assert!(path.is_dir(), "{path:?}");
    }
}

#[test]
fn env_override_wins() {
    let dir = temp_dir("quanttide-core-data");
    // SAFETY: 测试单线程环境下设置进程级环境变量
    unsafe { std::env::set_var("MY_APP_DATA_HOME", &dir) };
    let path = Storage::new("my-app").data_dir().unwrap();
    assert_eq!(path, dir);
    unsafe { std::env::remove_var("MY_APP_DATA_HOME") };
}

#[test]
fn env_key_normalizes_app_name() {
    assert_eq!(env_key("my-app", Category::Data), "MY_APP_DATA_HOME");
}

#[test]
fn vendor_can_be_overridden() {
    let path = default_dir("my-app", Category::Data, "acme");
    let shown = path.to_string_lossy().to_string();
    assert!(shown.contains("acme"), "{shown}");
    assert!(!shown.contains("quanttide"), "{shown}");
}
