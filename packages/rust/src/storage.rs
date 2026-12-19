use std::env;
use std::fs;
use std::path::{Path, PathBuf};

/// 六类标准目录。
#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub enum Category {
    Config,
    Data,
    State,
    Cache,
    Log,
    Runtime,
}

impl Category {
    /// 目录类别名，用于环境变量键与路径片段。
    pub fn as_str(&self) -> &'static str {
        match self {
            Category::Config => "config",
            Category::Data => "data",
            Category::State => "state",
            Category::Cache => "cache",
            Category::Log => "log",
            Category::Runtime => "runtime",
        }
    }

    /// 六类目录。
    pub fn all() -> [Category; 6] {
        [
            Category::Config,
            Category::Data,
            Category::State,
            Category::Cache,
            Category::Log,
            Category::Runtime,
        ]
    }
}

/// 某类目录的覆写环境变量名：应用名大写、连字符换下划线，再拼类别。
pub fn env_key(app: &str, category: Category) -> String {
    format!(
        "{}_{}_HOME",
        app.to_uppercase().replace('-', "_"),
        category.as_str().to_uppercase()
    )
}

fn from_env(key: &str) -> Option<String> {
    env::var(key).ok().filter(|v| !v.is_empty())
}

fn home() -> PathBuf {
    from_env("HOME")
        .or_else(|| from_env("USERPROFILE"))
        .map(PathBuf::from)
        .unwrap_or_else(|| PathBuf::from("."))
}

/// 平台默认路径，不含环境变量覆写、也不创建目录。
pub fn default_dir(app: &str, category: Category, vendor: &str) -> PathBuf {
    let home = home();

    if cfg!(windows) {
        let app_data = from_env("APPDATA")
            .map(PathBuf::from)
            .unwrap_or_else(|| home.join("AppData").join("Roaming"));
        let local = from_env("LOCALAPPDATA")
            .map(PathBuf::from)
            .unwrap_or_else(|| home.join("AppData").join("Local"));
        return match category {
            Category::Cache | Category::Log => local.join(vendor).join(app).join(category.as_str()),
            Category::Runtime => app_data.join(vendor).join(app).join("runtime"),
            _ => app_data.join(vendor).join(app),
        };
    }

    if cfg!(target_os = "macos") {
        return match category {
            Category::Cache => home.join("Library").join("Caches").join(vendor).join(app),
            Category::Log => home.join("Library").join("Logs").join(vendor).join(app),
            Category::State => home
                .join("Library")
                .join("Application Support")
                .join(vendor)
                .join(app)
                .join("state"),
            Category::Runtime => home
                .join("Library")
                .join("Caches")
                .join(vendor)
                .join(app)
                .join("runtime"),
            _ => home
                .join("Library")
                .join("Application Support")
                .join(vendor)
                .join(app),
        };
    }

    let xdg = |key: &str, fallback: PathBuf| from_env(key).map(PathBuf::from).unwrap_or(fallback);
    match category {
        Category::Config => xdg("XDG_CONFIG_HOME", home.join(".config")).join(app),
        Category::Data => xdg("XDG_DATA_HOME", home.join(".local").join("share"))
            .join(vendor)
            .join(app),
        Category::State => xdg("XDG_STATE_HOME", home.join(".local").join("state"))
            .join(vendor)
            .join(app),
        Category::Cache => xdg("XDG_CACHE_HOME", home.join(".cache"))
            .join(vendor)
            .join(app),
        Category::Log => xdg("XDG_STATE_HOME", home.join(".local").join("state"))
            .join(vendor)
            .join(app)
            .join("log"),
        Category::Runtime => match from_env("XDG_RUNTIME_DIR") {
            Some(dir) => PathBuf::from(dir).join(vendor).join(app),
            None => xdg("XDG_CACHE_HOME", home.join(".cache"))
                .join(vendor)
                .join(app)
                .join("run"),
        },
    }
}

fn make_dir(path: &Path) -> std::io::Result<PathBuf> {
    fs::create_dir_all(path)?;
    Ok(path.to_path_buf())
}

/// 本地目录：配置、数据、状态、缓存、日志、运行时六个标准目录，
/// 遵循各平台规范（XDG、macOS、Windows），首次取用即创建。
pub struct Storage {
    app: String,
    vendor: String,
}

impl Storage {
    /// 以应用名创建，厂商名默认 `quanttide`。
    pub fn new(app: impl Into<String>) -> Self {
        Self {
            app: app.into(),
            vendor: String::from("quanttide"),
        }
    }

    /// 覆写厂商名（目录层级里的上一级）。
    pub fn with_vendor(mut self, vendor: impl Into<String>) -> Self {
        self.vendor = vendor.into();
        self
    }

    /// 某类目录的覆写环境变量名。
    pub fn env_key(&self, category: Category) -> String {
        env_key(&self.app, category)
    }

    /// 平台默认路径，不读环境变量覆写、不建目录。
    pub fn default_dir(&self, category: Category) -> PathBuf {
        default_dir(&self.app, category, &self.vendor)
    }

    /// 取某类目录：环境变量覆写在先，平台默认在后；取用即创建。
    pub fn dir(&self, category: Category) -> std::io::Result<PathBuf> {
        let path = match from_env(&self.env_key(category)) {
            Some(override_dir) => PathBuf::from(override_dir),
            None => self.default_dir(category),
        };
        make_dir(&path)
    }

    pub fn config_dir(&self) -> std::io::Result<PathBuf> {
        self.dir(Category::Config)
    }
    pub fn data_dir(&self) -> std::io::Result<PathBuf> {
        self.dir(Category::Data)
    }
    pub fn state_dir(&self) -> std::io::Result<PathBuf> {
        self.dir(Category::State)
    }
    pub fn cache_dir(&self) -> std::io::Result<PathBuf> {
        self.dir(Category::Cache)
    }
    pub fn log_dir(&self) -> std::io::Result<PathBuf> {
        self.dir(Category::Log)
    }
    pub fn runtime_dir(&self) -> std::io::Result<PathBuf> {
        self.dir(Category::Runtime)
    }
}
