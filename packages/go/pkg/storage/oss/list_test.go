package oss

import (
	"errors"
	"strconv"
	"sync/atomic"
	"testing"
	"time"
)

func TestFetchAllPreservesOrder(t *testing.T) {
	keys := make([]string, 0, 64)
	for i := 0; i < 64; i++ {
		keys = append(keys, "k"+strconv.Itoa(i))
	}
	out, err := fetchAll(keys, 8, func(key string) ([]byte, error) {
		// 让后面的键先返回，验证结果仍按 keys 顺序落位
		if len(key) == 2 {
			time.Sleep(5 * time.Millisecond)
		}
		return []byte(key), nil
	})
	if err != nil {
		t.Fatalf("fetchAll 失败: %v", err)
	}
	if len(out) != len(keys) {
		t.Fatalf("结果数 %d，期望 %d", len(out), len(keys))
	}
	for i, raw := range out {
		if string(raw) != keys[i] {
			t.Fatalf("第 %d 项 = %q，期望 %q", i, raw, keys[i])
		}
	}
}

func TestFetchAllReturnsError(t *testing.T) {
	keys := []string{"a", "b", "c"}
	boom := errors.New("读取失败")
	_, err := fetchAll(keys, 3, func(key string) ([]byte, error) {
		if key == "b" {
			return nil, boom
		}
		return []byte(key), nil
	})
	if !errors.Is(err, boom) {
		t.Fatalf("err = %v，期望 %v", err, boom)
	}
}

func TestFetchAllEmpty(t *testing.T) {
	out, err := fetchAll(nil, 4, func(string) ([]byte, error) {
		t.Fatal("空 keys 不应调用 fetch")
		return nil, nil
	})
	if err != nil {
		t.Fatalf("空 keys 报错: %v", err)
	}
	if out == nil || len(out) != 0 {
		t.Fatalf("空 keys 应返回空切片，得到 %#v", out)
	}
}

func TestFetchAllBoundedConcurrency(t *testing.T) {
	keys := make([]string, 0, 32)
	for i := 0; i < 32; i++ {
		keys = append(keys, strconv.Itoa(i))
	}
	var active, peak atomic.Int32
	_, err := fetchAll(keys, 4, func(string) ([]byte, error) {
		now := active.Add(1)
		for {
			p := peak.Load()
			if now <= p || peak.CompareAndSwap(p, now) {
				break
			}
		}
		time.Sleep(5 * time.Millisecond)
		active.Add(-1)
		return []byte("ok"), nil
	})
	if err != nil {
		t.Fatalf("fetchAll 失败: %v", err)
	}
	if p := peak.Load(); p > 4 {
		t.Fatalf("并发峰值 %d，超过上限 4", p)
	}
	if p := peak.Load(); p < 2 {
		t.Fatalf("并发峰值 %d，未实际并发", p)
	}
}
