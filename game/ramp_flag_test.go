package game

import "testing"

// Under go test the guest ramp of the first rows (ramp.go), the police ceiling by row (police_rowcap.go) and the
// one-time tips (tips.go) stay off unless a test asks for them: hundreds of tests load the first party as "a normal
// party" (its crowd of 45-60, every police group the test unlocked, a message bar with only what the test put
// there). The tests of the three rules switch them on (rampInTests, copRowCapInTests, tipsInTests).
func init() { rampTestsOff, copRowCapTestsOff, tipsTestsOff = true, true, true }

// rampInTests: this test plays with the guest ramp on (put back when it ends).
func rampInTests(t *testing.T) {
	t.Helper()
	prev, prevVet := rampTestsOff, rampVeteran
	rampTestsOff = false
	t.Cleanup(func() { rampTestsOff, rampVeteran = prev, prevVet })
}

// copRowCapInTests: this test plays with the police ceiling by row on (put back when it ends, and the ceiling of the
// party in progress cleared).
func copRowCapInTests(t *testing.T) {
	t.Helper()
	prev, prevCap := copRowCapTestsOff, copRowCap
	copRowCapTestsOff = false
	t.Cleanup(func() { copRowCapTestsOff, copRowCap = prev, prevCap })
}

// tipsInTests: this test plays with the one-time tips on (put back when it ends).
func tipsInTests(t *testing.T) {
	t.Helper()
	prev := tipsTestsOff
	tipsTestsOff = false
	t.Cleanup(func() { tipsTestsOff = prev })
}
