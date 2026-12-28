package main

import (
	"context"
	"sync"
)

type simulation struct {
	sync.Mutex
	present bool
	source  int
	writes  []int
}

func (s *simulation) toggle() { s.Lock(); defer s.Unlock(); s.present = !s.present }
func (s *simulation) Devices(context.Context) ([]Device, error) {
	s.Lock()
	defer s.Unlock()
	ds := []Device{{ID: "audio", Name: "USB Audio"}}
	if s.present {
		ds = append(ds, Device{ID: "receiver", Name: "USB Receiver"})
	}
	return ds, nil
}
func (s *simulation) Displays(context.Context) ([]Display, error) {
	s.Lock()
	defer s.Unlock()
	return []Display{{"panel", "Studio 27″", s.source, []int{15, 16, 17, 18}}}, nil
}
func (s *simulation) Read(_ context.Context, _ string) (int, error) {
	s.Lock()
	defer s.Unlock()
	return s.source, nil
}
func (s *simulation) Write(ctx context.Context, _ string, n int) error {
	s.Lock()
	defer s.Unlock()
	if ctx.Err() != nil {
		return ctx.Err()
	}
	s.source = n
	s.writes = append(s.writes, n)
	return nil
}
