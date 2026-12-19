package quanttide_core_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	core "github.com/quanttide/quanttide-core-toolkit/packages/go/pkg"
)

var categories = []string{"config", "data", "state", "cache", "log", "runtime"}

func TestDirsCreatedUnderAppName(t *testing.T) {
	// 固定 HOME，避免测试往真实用户目录里建 .config/my-app 这类目录
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	t.Setenv("XDG_RUNTIME_DIR", "")
	store := core.NewStorage("my-app")
	for _, c := range categories {
		path, err := store.Dir(c)
		if err != nil {
			t.Fatalf("%s: %v", c, err)
		}
		if !strings.HasPrefix(path, home) {
			t.Errorf("%s: 应落在临时 HOME 下，得到 %s", c, path)
		}
		if !strings.Contains(path, "my-app") {
			t.Errorf("%s: 路径应含应用名，得到 %s", c, path)
		}
		if _, err := os.Stat(path); err != nil {
			t.Errorf("%s: 目录未创建: %v", c, err)
		}
	}
}

func TestEnvOverride(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("MY_APP_DATA_HOME", dir)
	path, err := core.NewStorage("my-app").DataDir()
	if err != nil {
		t.Fatal(err)
	}
	if path != dir {
		t.Errorf("应取覆写路径 %s，得到 %s", dir, path)
	}
}

func TestEnvKeyNormalizesAppName(t *testing.T) {
	got := core.NewStorage("my-app").EnvKey("data")
	if got != "MY_APP_DATA_HOME" {
		t.Errorf("得到 %s", got)
	}
}

func TestVendorOption(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	store := core.NewStorage("my-app", core.WithVendor("acme"))
	if strings.Contains(store.DefaultDir("data"), "quanttide") {
		t.Errorf("vendor 应换成 acme: %s", filepath.Base(store.DefaultDir("data")))
	}
}
