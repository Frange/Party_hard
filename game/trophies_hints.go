package game

// A short HINT for every secret trophy: shown under "???" while it is still hidden. Each entry is
// {vague ES, vague EN, concrete ES, concrete EN}: the vague one points at the kind of action; once the player has
// winsForSharpHint wins in the save (stat "wins", already stored) the concrete one replaces it. Spanish is the key; the
// English text is merged into langDataEN. Conditions live in album.go / trophies3.go and are not touched here.
var secretHints = map[string][4]string{
	"s_lastone":   {"Pista: una derrota muy tonta, justo antes de ganar la fiesta.", "Hint: a very silly defeat, right before winning the party.", "Pista: muere cuando solo te falta 1 invitado por eliminar.", "Hint: die when only 1 guest is left for you to take out."},
	"s_noknife":   {"Pista: gana una fiesta con ingenio, sin sacar el cuchillo.", "Hint: win a party with wit, never drawing the knife.", "Pista: acaba una fiesta sin matar con el cuchillo; veneno y trampas valen.", "Hint: finish a party with no knife kills; poison and traps are fine."},
	"s_shopall":   {"Pista: deja la tienda temblando: que no quede nada por comprar.", "Hint: leave the shop shaking: nothing left to buy.", "Pista: compra absolutamente todo lo que vende la tienda.", "Hint: buy absolutely everything the shop sells."},
	"s_daily":     {"Pista: un desafío especial que aparece cada pocas partidas.", "Hint: a special challenge that shows up every few parties.", "Pista: completa un RETO, el desafío que sale cada 2-3 partidas.", "Hint: complete a CHALLENGE, the one that shows up every 2-3 parties."},
	"s_vipdance":  {"Pista: baila bien pegadito a alguien muy importante.", "Hint: dance really close to somebody very important.", "Pista: baila a un paso de un VIP, en una zona VIP.", "Hint: dance within a step of a VIP, in a VIP area."},
	"s_vip3":      {"Pista: a lo largo de tu carrera, a varios de la alta sociedad les toca caer.", "Hint: over your career, a few of high society have to fall.", "Pista: elimina a 3 VIP en total; se suman entre partidas.", "Hint: take out 3 VIPs in total; they add up across parties."},
	"s_vipfriend": {"Pista: los poderosos se ablandan con ritmo; haz amigos donde no entra cualquiera.", "Hint: the powerful soften up to a beat; make friends where not just anyone gets in.", "Pista: en la zona VIP, baila quieto junto a un VIP, dentro de su zona, unos 3 segundos.", "Hint: in the VIP zone, dance standing still next to a VIP, inside his zone, for 3 seconds."},
	"s_vippass":   {"Pista: hay papeles que no son tuyos y abren zonas restringidas.", "Hint: some papers are not yours and open restricted areas.", "Pista: roba una invitación y entra con ella en una zona VIP.", "Hint: steal an invitation and walk into a VIP area with it."},
	"s_suit3":     {"Pista: un traje que luce más que tú; póntelo varias veces.", "Hint: a suit that outshines you; wear it a few times.", "Pista: usa el traje dorado 3 veces.", "Hint: wear the golden suit 3 times."},
	"s_mine":      {"Pista: una sola trampa bien puesta y varias víctimas a la vez.", "Hint: one well-placed trap and several victims at once.", "Pista: mata a 3 personas con una sola trampa.", "Hint: kill 3 people with a single trap."},
	"s_chain3":    {"Pista: no pares ahora: varias muertes sin tomar aire.", "Hint: don't stop now: several kills without a breather.", "Pista: encadena 3 muertes seguidas, sin pausa entre ellas.", "Hint: chain 3 kills in a row, no pause between them."},
	"s_shop75":    {"Pista: la tienda es tu segunda casa: compra y compra.", "Hint: the shop is your second home: buy and buy.", "Pista: haz 75 compras en total en la tienda.", "Hint: make 75 purchases in total at the shop."},
	"s_dark":      {"Pista: cuando se va la luz, el truco es no portarse mal.", "Hint: when the lights go out, the trick is to behave.", "Pista: aguanta un apagón entero sin matar a nadie.", "Hint: sit through a whole blackout without killing anyone."},
	"s_album15":   {"Pista: colecciona cromos en el álbum; cuantos más, mejor.", "Hint: collect cards for the album; the more, the better.", "Pista: consigue 15 cromos distintos del álbum.", "Hint: get 15 different cards for the album."},
}

const winsForSharpHint = 10

func init() {
	for _, h := range secretHints {
		for _, i := range []int{0, 2} {
			if _, ok := langDataEN[h[i]]; !ok {
				langDataEN[h[i]] = h[i+1]
			}
		}
	}
}

// secretHint: the translated vague hint of a secret trophy ("" if it has none).
func secretHint(id string) string {
	if h, ok := secretHints[id]; ok {
		return tr(h[0])
	}
	return ""
}

// secretHintFor: the hint shown for this save: the concrete one after winsForSharpHint wins, else the vague one.
func (g *Game) secretHintFor(id string) string {
	h, ok := secretHints[id]
	if !ok {
		return ""
	}
	if progressStat(&g.progress, "wins") >= winsForSharpHint {
		return tr(h[2])
	}
	return tr(h[0])
}
