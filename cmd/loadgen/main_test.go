package main

import (
	"testing"
	"time"
)

func TestSnapshot(t *testing.T) {
	s := &stats{}
	for i := 1; i <= 100; i++ {
		s.add(time.Duration(i)*time.Millisecond, i%10 != 0)
	}
	n, errs, p50, p99 := s.snapshot()
	if n != 100 || errs != 10 || p50 != 50*time.Millisecond || p99 != 99*time.Millisecond {
		t.Errorf("n=%d errs=%d p50=%v p99=%v", n, errs, p50, p99)
	}
	if n, _, _, _ := s.snapshot(); n != 0 {
		t.Error("snapshot deveria zerar a janela")
	}
}
