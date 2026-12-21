package conf_test

import (
	"runtime"
	"testing"

	. "github.com/xtls/xray-core/infra/conf"
)

func TestSocketConfigDecoy222(t *testing.T) {
	_, err := (&SocketConfig{DialMode: "Decoy222.auto.www.example.com"}).Build()
	switch runtime.GOOS {
	case "linux", "android", "windows":
		if err != nil {
			t.Fatalf("refused on %s: %v", runtime.GOOS, err)
		}
	default:
		if err == nil {
			t.Fatalf("accepted on %s", runtime.GOOS)
		}
	}
	if _, err := (&SocketConfig{DialMode: "Decoy222.nope"}).Build(); err == nil {
		t.Fatal("a malformed dialMode was accepted")
	}
}
