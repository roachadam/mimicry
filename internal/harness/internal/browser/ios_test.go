package browser

import "testing"

// The phone's lock state as devicectl gives it; an answer without one is
// no unlocked phone.
func TestLockedPhone(t *testing.T) {
	for _, c := range []struct {
		out   string
		ready bool
	}{
		{`{"result":{"passcodeRequired":false,"unlockedSinceBoot":true}}`, true},
		{`{"result":{"passcodeRequired":true,"unlockedSinceBoot":true}}`, false},
		{`{"result":{}}`, false},
		{`ERROR: not JSON`, false},
	} {
		if err := lockedPhone([]byte(c.out)); (err == nil) != c.ready {
			t.Errorf("lockedPhone(%s) = %v, want ready %v", c.out, err, c.ready)
		}
	}
}
