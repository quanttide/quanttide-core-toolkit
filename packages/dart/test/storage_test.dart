import 'dart:io';

import 'package:quanttide_core/quanttide_core.dart';
import 'package:test/test.dart';

void main() {
  test('六类目录都建在应用名下', () {
    // 固定 HOME，避免 CI 上 HOME 缺失时路径落到当前目录、判定看运气
    final home = Directory.systemTemp.createTempSync('core-home-').path;
    final store = LocalStorage('my-app', env: {'HOME': home, 'USERPROFILE': home});
    for (final category in StorageCategory.values) {
      final path = store.dir(category);
      expect(path, contains('my-app'), reason: '${category.name}: $path');
      expect(path, startsWith(home), reason: '${category.name}: $path');
      expect(Directory(path).existsSync(), isTrue, reason: '${category.name}: $path');
    }
  });

  test('环境变量覆写优先', () {
    final override = Directory.systemTemp.createTempSync('quanttide-').path;
    final store = LocalStorage('my-app', env: {'MY_APP_DATA_HOME': override});
    expect(store.dataDir, override);
  });

  test('环境变量名把连字符换成下划线', () {
    expect(envKey('my-app', StorageCategory.data), 'MY_APP_DATA_HOME');
  });

  test('厂商名可覆写', () {
    final store = LocalStorage('my-app', vendor: 'acme', env: {});
    expect(store.defaultDirOf(StorageCategory.data), contains('acme'));
    expect(store.defaultDirOf(StorageCategory.data), isNot(contains('quanttide')));
  });
}
