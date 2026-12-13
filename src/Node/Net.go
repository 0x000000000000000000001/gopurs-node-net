package net

import "net/netip"

func IsIPImpl(s string) int64 {
	addr, err := netip.ParseAddr(s)
	if err != nil {
		return 0
	}
	if addr.Is4() {
		return 4
	}
	return 6
}

func IsIPv4(s string) bool {
	return IsIPImpl(s) == 4
}

func IsIPv6(s string) bool {
	return IsIPImpl(s) == 6
}
