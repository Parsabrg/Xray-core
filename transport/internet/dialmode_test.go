package internet

import "testing"

func TestParseDialModeDecoy222(t *testing.T) {
	// the option's own forms are tested in package decoy
	for _, in := range []string{"Decoy222.auto.chatgpt.com", "Decoy222.17.a.b.example.com", "Decoy222.fullhello.md5.chatgpt.com",
		// the forms the app writes
		"Decoy222.auto.www.google.com", "Decoy222.5.www.google.com", "Decoy222.transmitfile.auto.a.com"} {
		if opt, err := parseDialMode(in); err != nil || opt == nil {
			t.Errorf("%s: %+v, %v", in, opt, err)
		}
	}
	for _, bad := range []string{
		"Decoy222", "Decoy222.auto", "Decoy222.auto.", "Decoy222.0.a.com", "Decoy222.256.a.com",
		"Decoy222.embed.auto.a.com", "Decoy222.auto.1.2.3.4", "Decoy222.auto.a.com.", "Decoy222.auto.a b.com",
		// this build knows no other dialMode
		"oob.0", "ttl.1,10", "Decoy222.auto.a.com;oob.0",
	} {
		if _, err := parseDialMode(bad); err == nil {
			t.Errorf("%s must be refused", bad)
		}
	}
	if spoof, err := CheckDialMode(""); spoof || err != nil {
		t.Errorf("empty dialMode: %v, %v", spoof, err)
	}
}
