package oss_test

import (
	"testing"

	"github.com/quanttide/quanttide-core-toolkit/packages/go/pkg/storage"
	_ "github.com/quanttide/quanttide-core-toolkit/packages/go/pkg/storage/oss"
)

// oss 驱动缺桶名或缺凭据当场报错，不等到第一次读写。
func TestConfigValidation(t *testing.T) {
	cases := []storage.Config{
		{Driver: "oss"},
		{Driver: "oss", Path: "bucket"},
		{Driver: "oss", Path: "bucket", AccessKeyID: "ak"},
	}
	for _, c := range cases {
		if _, err := storage.New(c); err == nil {
			t.Errorf("%+v 应报错", c)
		}
	}
}
