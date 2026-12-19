use std::cell::RefCell;
use std::collections::HashMap;
use std::path::PathBuf;
use std::sync::atomic::{AtomicUsize, Ordering};

use quanttide_core::{Category, Storage, default_dir_with_env, env_key};

thread_local! {
    /// 每个测试用自己的线程本地环境表，测试之间不互相干扰。
    static ENV: RefCell<HashMap<String, String>> = RefCell::new(HashMap::new());
}

fn test_env(key: &str) -> Option<String> {
    ENV.with(|env| env.borrow().get(key).cloned())
}

fn set_env(pairs: &[(&str, String)]) {
    ENV.with(|env| {
        let mut env = env.borrow_mut();
        for (key, value) in pairs {
            env.insert(key.to_string(), value.clone());
        }
    })
}

/// 每调用一次换一个临时 HOME，测试不碰真实用户目录。
fn temp_home() -> PathBuf {
    static SEQ: AtomicUsize = AtomicUsize::new(0);
    let seq = SEQ.fetch_add(1, Ordering::SeqCst);
    let path = std::env::temp_dir().join(format!("core-home-{}-{seq}", std::process::id()));
    std::fs::create_dir_all(&path).unwrap();
    path
}

#[test]
fn dirs_created_under_app_name() {
    let home = temp_home();
    set_env(&[("HOME", home.to_string_lossy().to_string())]);
    let store = Storage::new("my-app").with_env(test_env);
    for category in Category::all() {
        let path = store.dir(category).unwrap();
        assert!(path.to_string_lossy().contains("my-app"), "{path:?}");
        assert!(path.starts_with(&home), "{path:?}");
        assert!(path.is_dir(), "{path:?}");
    }
}

#[test]
fn env_override_wins() {
    let override_dir = temp_home();
    set_env(&[(
        "MY_APP_DATA_HOME",
        override_dir.to_string_lossy().to_string(),
    )]);
    let store = Storage::new("my-app").with_env(test_env);
    assert_eq!(store.data_dir().unwrap(), override_dir);
}

#[test]
fn env_key_normalizes_app_name() {
    assert_eq!(env_key("my-app", Category::Data), "MY_APP_DATA_HOME");
}

#[test]
fn vendor_can_be_overridden() {
    let home = temp_home();
    set_env(&[("HOME", home.to_string_lossy().to_string())]);
    let path = default_dir_with_env("my-app", Category::Data, "acme", test_env);
    let shown = path.to_string_lossy().to_string();
    assert!(shown.contains("acme"), "{shown}");
    assert!(!shown.contains("quanttide"), "{shown}");
}
