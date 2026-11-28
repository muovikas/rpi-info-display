package main

import "testing"

func TestFirstAddress(t *testing.T) {
	out := "192.168.1.20    STREAM homeassistant.local\n192.168.1.20    DGRAM  \n"
	if ip, err := firstAddress(out); err != nil || ip != "192.168.1.20" {
		t.Errorf("firstAddress = %q, %v", ip, err)
	}
	for _, bad := range []string{"", "   \n", "not-an-ip STREAM x"} {
		if _, err := firstAddress(bad); err == nil {
			t.Errorf("firstAddress(%q) should fail", bad)
		}
	}
}
