package main

import "math/rand"

// ---------------------------------------------------------------------------
// THE ALIEN VIP of the ESTACIÓN ESPACIAL (v1.7.0, point 16): the galactic ambassador, an invented alien (a big domed
// head, slit eyes, a purple robe with a red cape) drawn by aliens.go. He joins the registry after the 50 of vip.go
// and vipmore.go (this file sorts after vipmore.go, so the order of the others never moves: album keys are ids
// anyway) and the station prefers him (vipPlan). Once killed in his area or helped, his card is won as any other.
// ---------------------------------------------------------------------------

const vipAlienID = "embajador_galactico"

func vipAlienSpec() CharSpec {
	s := alienBuild(rand.New(rand.NewSource(51)), alDome, 0, 3)
	s.Shirt, s.Shirt2, s.Accent, s.Pants = hx(0x4a1a6a), hx(0xe8c040), hx(0xe8c040), hx(0x3a1450)
	s.Cape, s.Body, s.Stature = hx(0xb01828), BodyNormal, 0
	s.Carry, s.CarryCol = HoldTrophy, hx(0x60f0e0) // a glowing crystal
	return s
}

var _ = func() bool {
	vipDefs = append(vipDefs, vipDef{id: vipAlienID, es: "EL EMBAJADOR GALÁCTICO", en: "THE GALACTIC AMBASSADOR",
		cardES: "ALIENÍGENA", cardEN: "ALIEN", rankES: "Enviado estelar", rankEN: "Star envoy",
		behaviour: vbTip, bonus: 1600, hp: 1,
		lines: [][2]string{{"Vengo en son de paz... y de barra libre", "I come in peace... and for the open bar"},
			{"En mi planeta soy un tipo bajito", "On my planet I am a short guy"},
			{"¡Incidente diplomático! ¡Seguridad!", "Diplomatic incident! Security!"}},
		tipES: "Propina intergaláctica", tipEN: "Intergalactic tip",
		spec: vipAlienSpec})
	return true
}()

func init() {
	vipPlan["ESTACIÓN ESPACIAL"] = vipAlienID // the station prefers him (a light preference, vipPick)
}
