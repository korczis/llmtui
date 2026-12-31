package web

import (
	"net"
	"testing"
)

func TestPOC17_NAT64(t *testing.T) {
	for _, a := range []string{"64:ff9b::a9fe:a9fe", "2002:7f00:1::", "169.254.169.254", "::ffff:10.0.0.1"} {
		t.Logf("%s blocked=%v", a, blockedIP(net.ParseIP(a)))
	}
}
