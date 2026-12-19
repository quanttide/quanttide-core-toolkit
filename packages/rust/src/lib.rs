//! 量潮核心标准库：跨平台本地目录。六类目录对齐 Python 包的 `LocalStorage`。

mod storage;

pub use storage::{Category, GetEnv, Storage, default_dir, default_dir_with_env, env_key};
