import 'dart:io';

/// 六类标准目录。
enum StorageCategory { config, data, state, cache, log, runtime }

/// 某类目录的覆写环境变量名：应用名大写、连字符换下划线，再拼类别。
String envKey(String app, StorageCategory category) =>
    '${app.toUpperCase().replaceAll('-', '_')}_${category.name.toUpperCase()}_HOME';

/// 平台默认路径，不含环境变量覆写、也不创建目录。
String defaultDir(
  String app,
  StorageCategory category, {
  String vendor = 'quanttide',
  Map<String, String>? providedEnv,
}) {
  final env = providedEnv ?? Platform.environment;
  final home = env['HOME'] ?? env['USERPROFILE'] ?? '.';

  if (Platform.isWindows) {
    final appData = env['APPDATA'] ?? '$home\\AppData\\Roaming';
    final local = env['LOCALAPPDATA'] ?? '$home\\AppData\\Local';
    switch (category) {
      case StorageCategory.cache:
      case StorageCategory.log:
        return '$local\\$vendor\\$app\\${category.name}';
      case StorageCategory.runtime:
        return '$appData\\$vendor\\$app\\runtime';
      default:
        return '$appData\\$vendor\\$app';
    }
  }

  if (Platform.isMacOS) {
    switch (category) {
      case StorageCategory.cache:
        return '$home/Library/Caches/$vendor/$app';
      case StorageCategory.log:
        return '$home/Library/Logs/$vendor/$app';
      case StorageCategory.state:
        return '$home/Library/Application Support/$vendor/$app/state';
      case StorageCategory.runtime:
        return '$home/Library/Caches/$vendor/$app/runtime';
      default:
        return '$home/Library/Application Support/$vendor/$app';
    }
  }

  String xdg(String key, String fallback) => env[key] ?? fallback;
  switch (category) {
    case StorageCategory.config:
      return '${xdg('XDG_CONFIG_HOME', '$home/.config')}/$app';
    case StorageCategory.data:
      return '${xdg('XDG_DATA_HOME', '$home/.local/share')}/$vendor/$app';
    case StorageCategory.state:
      return '${xdg('XDG_STATE_HOME', '$home/.local/state')}/$vendor/$app';
    case StorageCategory.cache:
      return '${xdg('XDG_CACHE_HOME', '$home/.cache')}/$vendor/$app';
    case StorageCategory.log:
      return '${xdg('XDG_STATE_HOME', '$home/.local/state')}/$vendor/$app/log';
    case StorageCategory.runtime:
      final runtime = env['XDG_RUNTIME_DIR'];
      if (runtime != null && runtime.isNotEmpty) return '$runtime/$vendor/$app';
      return '${xdg('XDG_CACHE_HOME', '$home/.cache')}/$vendor/$app/run';
  }
}

String _makeDir(String path) {
  final dir = Directory(path);
  dir.createSync(recursive: true);
  return dir.path;
}

/// 本地目录：配置、数据、状态、缓存、日志、运行时六个标准目录，
/// 遵循各平台规范（XDG、macOS、Windows），首次取用即创建。
class LocalStorage {
  LocalStorage(this.app, {this.vendor = 'quanttide', Map<String, String>? env})
      : _env = env ?? Platform.environment;

  final String app;
  final String vendor;
  final Map<String, String> _env;

  /// 平台默认路径，不读覆写键（XDG_* 等平台约定仍读）、不建目录。
  String defaultDirOf(StorageCategory category) =>
      defaultDir(app, category, vendor: vendor, providedEnv: _env);

  /// 取某类目录：环境变量覆写在先，平台默认在后；取用即创建。
  String dir(StorageCategory category) {
    final override = _env[envKey(app, category)];
    return _makeDir(override ?? defaultDirOf(category));
  }

  String get configDir => dir(StorageCategory.config);
  String get dataDir => dir(StorageCategory.data);
  String get stateDir => dir(StorageCategory.state);
  String get cacheDir => dir(StorageCategory.cache);
  String get logDir => dir(StorageCategory.log);
  String get runtimeDir => dir(StorageCategory.runtime);
}
