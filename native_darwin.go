package main

import (
	"context"
	"strconv"
)

const tool = "m1ddc"

func (n *native) Devices(ctx context.Context) ([]Device, error) {
	raw, e := output(ctx, "/usr/sbin/ioreg", "-p", "IOUSB", "-l", "-w", "0")
	if e != nil {
		return nil, e
	}
	return macUSB(raw)
}
func detect(ctx context.Context) ([]endpoint, error) {
	raw, e := helper(ctx, "display", "list", "all")
	if e == nil {
		if ds := macPanels(raw, true); len(ds) > 0 {
			return ds, nil
		}
	}
	raw, e = helper(ctx, "display", "list")
	return macPanels(raw, false), e
}
func identity(p endpoint) string                 { return id(p.key) }
func capabilities(context.Context, string) []int { return nil }
func readSource(ctx context.Context, key string) (int, error) {
	raw, e := helper(ctx, "display", key, "get", "input")
	if e != nil {
		return 0, e
	}
	val, e := strconv.Atoi(raw)
	if e != nil || !validCode(val) {
		return 0, errUnknown
	}
	return val, nil
}
func writeSource(ctx context.Context, key, value string) error {
	_, e := helper(ctx, "display", key, "set", "input", value)
	return e
}
