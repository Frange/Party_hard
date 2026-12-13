package game

import (
	"fmt"
	"image/color"
	"math"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
)

// ---------------------------------------------------------------------------
// Trophies (the first tab of OBJETIVOS, see album.go): a few dozen goals (see trophyList). Each one unlocks something that cannot be bought in the
// shop (it shows up there, locked, until the trophy is won).
// ---------------------------------------------------------------------------

type trophyReward struct {
	tab      int // shop list the reward lives in
	id, name string
	slot     string // wearable slot, if any
	fx       func(*CharSpec)
	arg      string // preset slug (characters, killers)
	hold     int    // weapon
	desc     string
}

type Trophy struct {
	id, name, how string
	stat          string
	need          int
	reward        trophyReward
}

func wr(tab int, id, name, slot string, fx func(*CharSpec), desc string) trophyReward {
	return trophyReward{tab: tab, id: id, name: name, slot: slot, fx: fx, desc: desc}
}
func chr(slug, name, desc string) trophyReward {
	return trophyReward{tab: shopChars, id: "skin:" + slug, name: name, arg: slug, desc: desc}
}
func kil(slug, name, desc string) trophyReward {
	return trophyReward{tab: shopKillers, id: "killer:" + slug, name: name, arg: slug, desc: desc}
}
func wep(id, name string, hold int, desc string) trophyReward {
	return trophyReward{tab: shopWeapons, id: "kw:" + id, name: name, slot: "kweapon", hold: hold, desc: desc}
}
func evr(id, name, desc string) trophyReward {
	return trophyReward{tab: -1, id: id, name: name, desc: desc}
}
func uniR(slot, id, name string, fx func(*CharSpec), desc string) trophyReward {
	return trophyReward{tab: shopUniforms, id: id, name: name, slot: slot, fx: fx, desc: desc}
}

var trophyList = []Trophy{
	{"t_first", "Primera sangre", "Mata a una persona.", "kills", 1, wr(shopAccess, "hat:tr_novato", "Gorro de novato", "hat", func(s *CharSpec) { s.Hat, s.HatCol = HatBeanie, hx(0xa01818) }, "Un gorro rojo para quien acaba de estrenarse. Todavía huele a nuevo.")},
	{"t_k25", "Cuarto de siglo", "Mata a 25 personas en total.", "kills", 25, wr(shopOutfits, "out:tr_25", "Camiseta '25 y contando'", "outfit", func(s *CharSpec) { s.Top, s.Shirt, s.Shirt2, s.Pattern = TopTee, hx(0x14141a), hx(0xc02a2a), 3 }, "Presume de cifras con estilo.")},
	{"t_k100", "Centenario", "Mata a 100 personas en total.", "kills", 100, wr(shopAccess, "cape:tr_100", "Capa del cazador", "cape", func(s *CharSpec) { s.Cape = hx(0x8a1a1a) }, "Granate oscuro, como los recuerdos de la fiesta.")},
	{"t_k500", "Carnicero", "Mata a 500 personas en total.", "kills", 500, wr(shopAccess, "mask:tr_500", "Máscara del verdugo", "mask", func(s *CharSpec) { s.Mask, s.MaskKind = hx(0x8a2020), MaskHockey }, "Una máscara roja que te hace parecer más simpático.")},
	{"t_k2000", "Leyenda negra", "Mata a 2000 personas en total.", "kills", 2000, chr("tr_verdugo", "El Verdugo", "Capucha, hacha y mucho aguante. Llega a la fiesta con su propia horca.")},
	{"t_w1", "Fiesta terminada", "Completa 1 fiesta.", "wins", 1, wr(shopAccess, "hat:tr_papel", "Corona de papel", "hat", func(s *CharSpec) { s.Hat, s.HatCol = HatPartyCone, hx(0xe8c040) }, "Para el rey de una fiesta que ya no tiene invitados.")},
	{"t_w5", "Fiestero", "Completa 5 fiestas.", "wins", 5, wr(shopOutfits, "out:tr_smoking", "Smoking de anfitrión", "outfit", func(s *CharSpec) {
		s.Top, s.Shirt, s.Shirt2, s.Pants, s.Accent = TopSuit, hx(0x0e0e12), hx(0xf4f4f8), hx(0x0e0e12), hx(0xd02828)
	}, "Elegante para recibir a quien llega... y despedirlo.")},
	{"t_w15", "Anfitrión", "Completa 15 fiestas.", "wins", 15, chr("tr_rey_fiesta", "El Rey de la Fiesta", "Corona dorada, capa roja y una copa siempre llena. Dice que la fiesta es suya.")},
	{"t_w40", "Veterano", "Completa 25 fiestas distintas.", "rows25", 25, wep("katana", "Katana de leyenda", HoldMachete, "Una hoja con historia: ha cortado más fiestas que cebollas.")},
	{"t_w100", "Imbatible", "Completa las 26 fiestas.", "rows26", 26, wr(shopOutfits, "out:tr_campeon", "Armadura de campeón", "outfit", func(s *CharSpec) {
		s.Top, s.Shirt, s.Shirt2, s.Pants = TopArmor, hx(0xe8c040), hx(0xe8c040), hx(0x8a6a20)
	}, "Dorada, pesada y totalmente innecesaria. Perfecta.")},
	{"t_nopolice", "Sin testigos", "Completa una fiesta sin que nadie llame a la policía.", "nopolice", 1, wr(shopAccess, "hat:tr_seda", "Capucha de seda", "hat", func(s *CharSpec) { s.Hat, s.HatCol = HatNinja, hx(0x2a2a3a) }, "Tan silenciosa que ni tú te oyes.")},
	{"t_fast", "Velocista", "Completa una fiesta en menos de 3 minutos.", "fast", 1, wr(shopAccess, "shoe:tr_turbo", "Zapatillas turbo", "shoes", func(s *CharSpec) { s.Shoes = hx(0xe8e8f0) }, "Con alas pintadas a los lados. Aún no hacen que vueles.")},
	{"t_long", "Maratón", "Completa una fiesta tras más de 10 minutos.", "long", 1, wep("honor", "Cetro de honor", HoldTrophy, "Para quien tiene paciencia. Se sostiene con las dos manos.")},
	{"t_s4", "Cuatro estrellas", "Llega a 4 estrellas de criminalidad.", "stars", 4, uniR("cop", "cop:tr_gala", "Local · uniforme de gala", func(s *CharSpec) {
		s.Shirt, s.Pants, s.HatCol, s.Accent = hx(0xf0f0f4), hx(0x1a2a5a), hx(0xf0f0f4), hx(0xe8c040)
	}, "Guantes blancos y botones dorados. Detienen igual de mal, pero con clase.")},
	{"t_s5", "Cinco estrellas", "Llega a 5 estrellas de criminalidad.", "stars", 5, uniR("swat", "swat:tr_plata", "SWAT · élite plateado", func(s *CharSpec) {
		s.Shirt, s.Shirt2, s.Pants, s.HatCol, s.Accent = hx(0xc8ccd8), hx(0xc8ccd8), hx(0x6a6e78), hx(0xc8ccd8), hx(0xc8ccd8)
	}, "El mejor uniforme para sorprender a la Interpol.")},
	{"t_ki1", "Cazador de asesinos", "Derrota a un asesino especial.", "killers", 1, kil("tr_k_sombra", "La Sombra", "Un asesino que solo se ve cuando ya es tarde. Muy discreto.")},
	{"t_ki5", "Matamonstruos", "Derrota a 5 asesinos especiales.", "killers", 5, wep("guadana", "Guadaña", HoldMachete, "Una hoja curva de la que huyen hasta los asesinos más duros.")},
	// police types: not bought any more, they arrive as the body count grows (see policeUnlocks)
	{"t_cop1", "Llamada al FBI", "Mata a 500 personas en total: el FBI te ficha.", "kills", 500, evr("police:1", "Policía: FBI", "Molder y Skully, de la fiesta 6 a la 10.")},
	{"t_cop2", "El ejército toma la calle", "Mata a 1000 personas en total: el ejército te ficha.", "kills", 1000, evr("police:2", "Policía: Ejército", "Soldados con casco y fusiles, de la fiesta 11 a la 15.")},
	{"t_cop3", "Operación SWAT", "Mata a 1500 personas en total: el SWAT te ficha.", "kills", 1500, evr("police:3", "Policía: SWAT", "Entran por la ventana, de la fiesta 16 a la 20.")},
	{"t_cop4", "Rangers al rescate", "Mata a 2000 personas en total: te fichan los Pawer Rangers.", "kills", 2000, evr("police:4", "Policía: Pawer Rangers", "Cinco colores y una coreografía, desde la fiesta 21.")},
	{"t_d20", "Pies ligeros", "Baila 20 veces.", "dance", 20, wr(shopOutfits, "out:tr_disco", "Traje disco brillante", "outfit", func(s *CharSpec) {
		s.Top, s.Shirt, s.Shirt2, s.Pants, s.Pattern = TopSuit, hx(0xf0c030), hx(0xe83a8a), hx(0xf0c030), 3
	}, "Brilla más que la bola de la discoteca.")},
	{"t_d100", "Rey de la pista", "Baila 100 veces.", "dance", 100, chr("tr_bailarina_disco", "La Bailarina de Discoteca", "Lentejuelas, botas altas y un sentido del ritmo capaz de despertar a un muerto.")},
	{"t_h10", "Escondido", "Escóndete 10 veces.", "hide", 10, wr(shopAccess, "hat:tr_caja", "Caja de cartón sospechosa", "hat", func(s *CharSpec) { s.Hat, s.HatCol = HatHardhat, hx(0x8a6a3a) }, "Se supone que nadie sospecha de una caja que camina.")},
	{"t_p5", "Envenenador", "Mata a 5 personas con veneno.", "poison", 5, wr(shopAccess, "mask:tr_gas", "Máscara de gas", "mask", func(s *CharSpec) { s.Mask, s.MaskKind = hx(0x5a7a4a), MaskPlain }, "Para no respirar lo que sirves en el ponche.")},
	{"t_tr5", "Artificiero", "Mata a 5 personas con trampas.", "traps", 5, wr(shopOutfits, "out:tr_mono", "Mono de artificiero", "outfit", func(s *CharSpec) {
		s.Top, s.Shirt, s.Shirt2, s.Pants = TopLong, hx(0xf08a20), hx(0xf08a20), hx(0xf08a20)
	}, "Naranja intenso, para que te vean (y salgan corriendo).")},
	{"t_a10", "Cazador", "Mata a 10 animales.", "animals", 10, wr(shopAccess, "hat:tr_safari", "Sombrero de safari", "hat", func(s *CharSpec) { s.Hat, s.HatCol = HatCowboy, hx(0xc8b070) }, "Huele a pólvora, a selva y a dignidad perdida.")},
	{"t_a50", "Gran cazador", "Mata a 50 animales.", "animals", 50, chr("tr_cazador_safari", "El Gran Cazador", "Un cazador de safari que se ha perdido hasta la fiesta. Ve animales hasta en los bocadillos.")},
	{"t_g10", "Mano dura", "Mata a 10 guardias.", "guards", 10, uniR("army", "army:tr_gala", "Ejército · de gala", func(s *CharSpec) {
		s.Shirt, s.Shirt2, s.Pants, s.HatCol, s.Accent = hx(0x2a3a22), hx(0xe8c040), hx(0x1a2a14), hx(0x2a3a22), hx(0xe8c040)
	}, "Medallas por cada uniforme que no se mancha.")},
	{"t_e5", "Testigo ocular", "Presencia 5 sucesos especiales.", "events", 5, wr(shopAccess, "haircol:tr_arco", "Pelo arcoíris", "haircol", func(s *CharSpec) { s.Hair = hx(0xe83aa8) }, "Colores para quien lo ha visto todo.")},
	{"t_ufo", "Contactos", "Presencia el paso de un ovni.", "ev_1", 1, chr("tr_marciano", "El Marciano", "Un alienígena verde con corbata. Viene en misión de paz... y a por las patatas.")},
	{"t_rex", "Era cretácica", "Presencia la llegada del T-Rex.", "ev_16", 1, chr("tr_paleontologo", "La Paleontóloga", "Con casco y pico. Sabe lo que es un dinosaurio y lo demuestra gritando.")},
	{"t_ghost", "¿A quién llamarán?", "Presencia la llegada de los Ghostbusterz.", "ev_15", 1, wep("protones", "Aspiradora de protones", HoldVacuum, "Una mochila con un tubo. No atrapa fantasmas, pero deja el suelo limpio.")},
	{"t_m10k", "Primeros ahorros", "Gana 10000 puntos en total.", "earned", 10000, wr(shopOutfits, "out:tr_rapero", "Chaqueta de rapero dorada", "outfit", func(s *CharSpec) {
		s.Top, s.Shirt, s.Shirt2, s.Pants = TopHoodie, hx(0xe8c040), hx(0xe8c040), hx(0x1a1a22)
	}, "Con cadena imaginaria y muchas ínfulas.")},
	{"t_m100k", "Multimillonario", "Gana 100000 puntos en total.", "earned", 100000, chr("tr_multimillonario", "El Multimillonario", "Esmoquin, puro y un fajo de billetes que no es suyo. Le gusta pagar... por todo.")},
	{"t_b5", "Cliente habitual", "Haz 5 compras en la tienda.", "bought", 5, wr(shopAccess, "hat:tr_copa", "Chistera dorada", "hat", func(s *CharSpec) { s.Hat, s.HatCol = HatTopHat, hx(0xe8c040) }, "Una prueba de que en esta tienda se gasta con gusto.")},
	{"t_b30", "Compulsivo", "Haz 30 compras en la tienda.", "bought", 30, kil("tr_k_vendedor", "El Vendedor de Seguros", "Con traje barato y una sonrisa perfecta. No te dejará salir sin contratar algo.")},
	{"t_p10", "Aficionado", "Juega 10 fiestas.", "played", 10, wr(shopAccess, "shoe:tr_calle", "Zapatillas de callejero", "shoes", func(s *CharSpec) { s.Shoes = hx(0x8a5a2a) }, "Muy gastadas, pero ahora son tuyas.")},
	{"t_dead10", "Mala suerte", "Muere 10 veces.", "deaths", 10, wr(shopOutfits, "out:tr_fantasma", "Sábana de fantasma", "outfit", func(s *CharSpec) {
		s.Top, s.Shirt, s.Shirt2, s.Pants = TopRobe, hx(0xf4f4f8), hx(0xf4f4f8), hx(0xf4f4f8)
	}, "Para que se te vea tan blanco como te sientes.")},
	{"t_world8", "Viajero", "Completa 8 fiestas distintas.", "distinct", 8, wr(shopAccess, "cape:tr_viajero", "Capa de viajero", "cape", func(s *CharSpec) { s.Cape = hx(0x2a6a8a) }, "Con polvo de ocho lugares distintos.")},
	{"t_world15", "Trotamundos", "Completa las 15 fiestas de la campaña.", "distinct", 15, uniR("rangers", "rangers:tr_oro", "Rangers · platino", func(s *CharSpec) { s.Shirt, s.Shirt2, s.HatCol = hx(0xe8e8f4), hx(0xe8e8f4), hx(0xe8e8f4) }, "Reservado a quien ha visto todo el planeta de fiestas.")},
	{"t_pts3k", "Buena noche", "Consigue 3000 puntos en una fiesta.", "best", 3000, chr("tr_rockero_leyenda", "El Rockero Legendario", "Cuero, guitarra y una melena de años de fiestas. Su solo no se puede parar.")},
	{"t_pts8k", "Noche de récord", "Consigue 6500 puntos en una fiesta.", "best", 6500, kil("tr_k_dios_oscuro", "El Dios Oscuro", "Un ser de otra dimensión que se aburre en su trono y viene a divertirse a tu costa.")},
	{"t_sam", "Cazapatinetes", "Mata a KaiserJabali 5 veces (se escapa rápido: ve por la espalda).", "kill_sam_sam", 5, evr("ev:scooters", "Suceso: Desfile de patinetes", "Una fila de niños en patinete cruza la fiesta a toda velocidad y la gente se aparta. Sale de vez en cuando.")},
	{"t_cesar", "Cazatravesuras", "Mata a PixelKing 5 veces.", "kill_cesar", 5, evr("ev:prank", "Suceso: Lluvia de globos de agua", "Globos de agua caen sobre la fiesta y empapan a quien pillen debajo. Sale de vez en cuando.")},
	{"t_diego", "Cazaskaters", "Mata a MuppetNotFound 5 veces.", "kill_diego", 5, evr("ev:skate", "Suceso: Exhibición de skate", "Una pandilla de skaters cruza la fiesta haciendo saltos. Sale de vez en cuando.")},
	{"t_pig", "Granjero furioso", "Mata a 15 cerdos (compra antes los Cerdos en la tienda, en Animales).", "an_pig", 15, wr(shopAccess, "hat:tr_cerdo", "Gorro de cerdo", "hat", func(s *CharSpec) { s.Hat, s.HatCol = HatPig, hx(0xf0a0b4) }, "Orejas caídas y morro rosa. Dicen que te hace oler a beicon.")},
	{"t_cat", "Séptima vida", "Mata a 20 gatos.", "an_cat", 20, wr(shopAccess, "hat:tr_gato", "Gorro de gato", "hat", func(s *CharSpec) { s.Hat, s.HatCol = HatCat, hx(0x7a7a86) }, "Con orejas puntiagudas. Te cae bien todo el mundo salvo los ratones.")},
	{"t_dog", "Enemigo del perro", "Mata a 30 perros.", "an_dog", 30, wr(shopAccess, "hat:tr_perro", "Gorro de perro", "hat", func(s *CharSpec) { s.Hat, s.HatCol = HatDog, hx(0xa8703a) }, "Orejas largas y hocico negro. Mueve la cola solo en tu imaginación.")},
	{"t_bird", "Cazapájaros", "Mata a 40 pájaros, gallinas o patos.", "an_bird", 40, wr(shopAccess, "hat:tr_pajaro", "Gorro de pájaro", "hat", func(s *CharSpec) { s.Hat, s.HatCol = HatBird, hx(0x60c0e8) }, "Cresta de plumas de colores y pico naranja. Pía sin que lo notes.")},
	{"t_cut10", "Cortacables", "Corta el cable de 10 teléfonos.", "cuts", 10, wr(shopOutfits, "out:tr_tecnico", "Mono de técnico", "outfit", func(s *CharSpec) {
		s.Top, s.Shirt, s.Shirt2, s.Pants = TopLong, hx(0xf0c820), hx(0xf08a20), hx(0x2a3a5a)
	}, "Amarillo y con muchos bolsillos. Con él nadie te pregunta qué haces junto al teléfono.")},
	{"t_medic", "Equipo médico", "Cura 2 veces a tu compañero llamando a la ambulancia desde la cabina amarilla.", "revives", 2, wr(shopOutfits, "out:tr_medico", "Bata de médico", "outfit", func(s *CharSpec) {
		s.Top, s.Shirt, s.Shirt2, s.Pants = TopLong, hx(0xf4f4f8), hx(0xf4f4f8), hx(0x3a8ab0)
	}, "Blanca y con estetoscopio imaginario. Confía en mí, soy casi médico.")},
	{"t_jailhelp", "Cómplice de fuga", "Ayuda 2 veces a tu compañero a escapar de la policía.", "jail_helps", 2, wr(shopAccess, "hat:tr_complice", "Gorra de cómplice", "hat", func(s *CharSpec) { s.Hat, s.HatCol = HatCap, hx(0x3a3a46) }, "Gris cárcel y con ganzúa en el ala. Nadie sospecha de quien lleva gorra.")},
	{"t_pyro", "Bombero honorario", "Mata a un pirómano.", "pyros", 1, wr(shopAccess, "hat:tr_bombero", "Casco de bombero honorario", "hat", func(s *CharSpec) { s.Hat, s.HatCol = HatHardhat, hx(0xd02a2a) }, "Rojo brillante. Apaga lo que quieras, menos tu ego.")},
	{"t_tech3", "Servicio técnico", "Consigue que los técnicos arreglen 3 teléfonos que tú cortaste.", "techs", 3, wr(shopAccess, "hat:tr_casco_tec", "Casco de técnico", "hat", func(s *CharSpec) { s.Hat, s.HatCol = HatHardhat, hx(0xf0c820) }, "Un casco amarillo de la furgoneta. Todavía huele a cable quemado.")},
	{"t_kenny", "Pobre Keny", "Mata a Keny 15 veces.", "kill_kenny", 15, wr(shopOutfits, "out:tr_parka", "Parka naranja", "outfit", func(s *CharSpec) {
		s.Top, s.Shirt, s.Shirt2, s.Pants = TopHoodie, hx(0xe8821e), hx(0xe8821e), hx(0x3a3a46)
	}, "Con la capucha tan apretada que nadie te entiende. Tú, al menos, vuelves.")},
}

// reward presets
func init() {
	for _, e := range []presetEntry{
		def("tr_verdugo", maskc(0x14141a, MaskPlain), tops(TopVest, 0x2a2a30, 0x2a2a30), pantsc(0x14141a), shoesc(0x14141a), bodyc(BodyGiant), stat(-3), carryc(HoldMachete)),
		def("tr_rey_fiesta", hatc(HatCrown, 0xe8c040), beardc(BeardFull), hairc(0xd8d0c0, HairLong), tops(TopRobe, 0xa01830, 0xe8c040), capec(0xa01830), carryc(HoldBeer), bodyc(BodyFat)),
		def("tr_bailarina_disco", fem(), hairc(0xe83a8a, HairBeehive), tops(TopDress, 0xf0c030, 0xe83a8a), patn(3), shoesc(0xf0c030), bodyc(BodySlim), stat(1)),
		def("tr_cazador_safari", hatc(HatCowboy, 0xc8b070), beardc(BeardMustache), tops(TopVest, 0x8a7a4a, 0xe8d8a0), pantsc(0x6a5a3a), shoesc(0x4a3a2a), bodyc(BodyBig)),
		def("tr_marciano", skinc(0x60c040), hairs(HairBald), hatc(HatAntenna, 0x60c040), glass(GlassBig), tops(TopSuit, 0x2a2a3a, 0xf4f4f8), accentc(0xe83a8a), pantsc(0x2a2a3a), headc(HeadBig), stat(1)),
		def("tr_paleontologo", fem(), hatc(HatHardhat, 0xe8c830), hairc(0x8a5a2a, HairPony), glass(GlassRound), tops(TopVest, 0xc8b070, 0xe8d8a0), pantsc(0x6a5a3a), shoesc(0x4a3a2a)),
		def("tr_multimillonario", hairc(0x3a3a3a, HairComb), beardc(BeardMustache), hatc(HatTopHat, 0x14141a), tops(TopSuit, 0x14141a, 0xf4f4f8), accentc(0xe8c040), pantsc(0x14141a), shoesc(0xe8c040), carryc(HoldBriefcase), bodyc(BodyFat)),
		def("tr_rockero_leyenda", hairc(0x3a2a1a, HairLong), beardc(BeardStubble), glass(GlassShades), tops(TopVest, 0x14141a, 0x14141a), pantsc(0x14141a), shoesc(0x14141a), carryc(HoldGuitar), bodyc(BodyBig)),
	} {
		starPresets = append(starPresets, e)
		shopOnly[e.Name] = true
	}
	for _, e := range []presetEntry{
		def("tr_k_sombra", maskc(0x0e0e12, MaskPlain), tops(TopRobe, 0x0e0e12, 0x0e0e12), weaponc(HoldKnife), stat(-2)),
		def("tr_k_rey_calavera", maskc(0xf0f0e0, MaskSkull), hatc(HatCrown, 0xe8c040), tops(TopRobe, 0x2a1a3a, 0xe8c040), capec(0x6a1030), weaponc(HoldMachete), bodyc(BodyGiant), stat(-3)),
		def("tr_k_vendedor", hairc(0x3a3a3a, HairComb), tops(TopSuit, 0x6a6e78, 0xf4f4f8), accentc(0x2a4ab8), pantsc(0x6a6e78), weaponc(HoldBriefcase), maskc(0xe8d8c0, MaskPlain)),
		def("tr_k_dios_oscuro", maskc(0x1a0a2a, MaskSkull), hatc(HatHorns, 0x6a2a8a), tops(TopRobe, 0x2a0a3a, 0x6a2a8a), capec(0x2a0a3a), weaponc(HoldTorch), bodyc(BodyGiant), stat(-4)),
	} {
		killerPresets = append(killerPresets, e)
	}
	for k, v := range map[string]string{
		"tr_k_sombra": "La Sombra", "tr_k_rey_calavera": "El Rey Calavera", "tr_k_vendedor": "El Vendedor de Seguros", "tr_k_dios_oscuro": "El Dios Oscuro",
		"tr_verdugo": "El Verdugo", "tr_rey_fiesta": "El Rey de la Fiesta", "tr_bailarina_disco": "La Bailarina de Discoteca", "tr_cazador_safari": "El Gran Cazador",
		"tr_marciano": "El Marciano", "tr_paleontologo": "La Paleontóloga", "tr_multimillonario": "El Multimillonario", "tr_rockero_leyenda": "El Rockero Legendario",
	} {
		displayNameOverrides[k] = v
	}
}

// registerTrophyRewards puts every reward in its shop list, locked.
func registerTrophyRewards() {
	for i, t := range trophyList {
		r := t.reward
		if r.tab < 0 {
			continue // an event, not a shop item
		}
		it := shopItem{id: r.id, name: r.name, desc: r.desc, price: 1<<20 + i, slot: r.slot, arg: r.arg, trophy: t.id}
		if r.fx != nil {
			wearFx[r.id] = r.fx
		}
		if r.hold != 0 {
			weaponHold[r.id] = r.hold
		}
		funnyDesc[r.id] = r.desc
		shopCatalog[r.tab] = append(shopCatalog[r.tab], it)
	}
	// the last trophy brings a whole golden wardrobe too
	for i, r := range legendExtras() {
		it := shopItem{id: r.id, name: r.name, desc: r.desc, price: 1<<20 + 500 + i, slot: r.slot, arg: r.arg, trophy: legendTrophy}
		if r.fx != nil {
			wearFx[r.id] = r.fx
		}
		if r.hold != 0 {
			weaponHold[r.id] = r.hold
		}
		funnyDesc[r.id] = r.desc
		shopCatalog[r.tab] = append(shopCatalog[r.tab], it)
	}
}

// ---- stats ----------------------------------------------------------------

func (g *Game) stat(k string, n int) {
	if g.progress.Stats == nil {
		g.progress.Stats = map[string]int{}
	}
	g.progress.Stats[k] += n
	g.trophyDirty = true
}

func (g *Game) statMax(k string, n int) {
	if g.progress.Stats == nil {
		g.progress.Stats = map[string]int{}
	}
	if n > g.progress.Stats[k] {
		g.progress.Stats[k] = n
		g.trophyDirty = true
	}
}

// checkTrophies grants any trophy whose goal has been reached.
func (g *Game) checkTrophies() {
	if !g.trophyDirty {
		return
	}
	g.trophyDirty = false
	g.repairTrophyRewards()
	// The first check of the session (newGame) only catches up with what the saved stats already reached: it is
	// granted without a toast (it used to pop up in the menu just for opening the game). A trophy is announced once
	// per session at most, and never when it was already won (2026-11-12).
	quiet := g.trophyQuiet
	g.trophyQuiet = false
	granted := 0
	for _, t := range trophyList {
		reached := progressStat(&g.progress, t.stat) >= t.need
		if t.id == legendTrophy {
			reached = g.othersDone()
		}
		if t.id == "s_shopall" { // everything the shop sells is owned (trophies3.go)
			reached = shopAllBought()
		}
		if t.id == "s_album15" { // DISTINCT cards kept in the progress, not a counter that may be stale
			reached = g.albumCount() >= t.need
		}
		if t.id == medalTrophy { // gold in every party of the list as it is now (medals.go)
			reached = g.medalAllGold()
		}
		if g.progress.Trophies[t.id] || !reached {
			continue
		}
		if g.progress.Trophies == nil {
			g.progress.Trophies = map[string]bool{}
		}
		g.progress.Trophies[t.id] = true
		granted++
		if !g.hasOwned(t.reward.id) { // somebody who bought it before keeps a single entry
			g.progress.Owned = append(g.progress.Owned, t.reward.id)
		}
		if t.id == legendTrophy {
			for _, r := range legendExtras() {
				g.progress.Owned = append(g.progress.Owned, r.id)
			}
		}
		g.syncShop()
		g.applyShop()
		if !quiet && !g.trophyToasted[t.id] {
			g.toasts = append(g.toasts, trophyToast{name: trophyPopupName(t), reward: t.reward.name, secret: secretTrophy[t.id], opt: t.optional()})
			g.snd.Play("win")
		}
		if g.trophyToasted == nil {
			g.trophyToasted = map[string]bool{}
		}
		g.trophyToasted[t.id] = true
		saveProgress(g.progress)
	}
	g.checkAllTrophiesFx(granted, quiet)
}

// repairTrophyRewards: v1.9.1. The reward of a trophy (a killer or a character) is only handed out at the moment the trophy is
// won. A save whose trophy was won before that reward existed (the owner: "Mina perfecta" done, but El Rey Calavera never in
// Owned, so his ASESINOS card stayed "???" for good) kept the trophy and never got the prize. Every won trophy now makes sure
// its killer / character reward is owned (nothing is removed, nothing is announced).
func (g *Game) repairTrophyRewards() {
	fix := charKillsPromote(&g.progress) // kills counted with the old need of 5 (goalchars.go)
	for _, t := range trophyList {
		if !g.progress.Trophies[t.id] || (t.reward.tab != shopKillers && t.reward.tab != shopChars) || t.reward.id == "" || g.hasOwned(t.reward.id) {
			continue
		}
		g.progress.Owned = append(g.progress.Owned, t.reward.id)
		fix = true
	}
	if fix {
		g.syncShop()
		g.applyShop()
		saveProgress(g.progress)
	}
}

// trophyToast is the pop-up that slides in from the top when a trophy is won.
type trophyToast struct {
	name, reward string
	t            float64
	secret       bool
	opt          bool // an optional 2-player trophy (trophies_opt.go): teal medal and heading
	medal        int  // the objective of the level (levelobjectives.go): medalGold = its toast, 0 = a trophy
	objFail      bool // ...the "failed" toast instead of the "met" one
	lvl          *Level
	reto         int  // a RETO card of the party (reto.go): bank index + 1, 0 = not a RETO
	retoDone     bool // ...the "met" card instead of the start one
	secretGuest  int  // the secret guest found (secretguest.go): his points, 0 = not that card; name = his name
	done100      bool // the save reached 100 % COMPLETED (debugprize.go): the pop-up "¡100 % COMPLETADO! Vuelve al menú"
}

const (
	medalToastW = 300.0 // the medal toast: smaller than the trophy pill (2026-11-12)
	medalToastH = 46.0
	toastLife   = 5.0
	toastSeenT  = 1.5 // a toast already on screen this long is not shown again after a pause (hint, newspaper)
)

// toastHeld: the pop-ups wait (queued in g.toasts) while the level hint plate or the newspaper front page is on.
func (g *Game) toastHeld() bool {
	return g.levelHintActive() || g.mode == ModeLevelDone
}

func (g *Game) updateToasts(dt float64) {
	// a medal belongs to its party: one still waiting when the party is over (or another one began) is dropped
	for len(g.toasts) > 0 && (g.toasts[0].medal > 0 || g.toasts[0].reto > 0 || g.toasts[0].secretGuest > 0) && (g.toasts[0].lvl != g.lvl || g.mode != ModePlay) {
		g.toasts = g.toasts[1:]
	}
	if len(g.toasts) == 0 {
		return
	}
	if g.toastHeld() {
		if g.toasts[0].t > toastSeenT { // already read: it does not come back after the pause (it looked repeated)
			g.toasts = g.toasts[1:]
		}
		return
	}
	if !(g.mode == ModePlay && g.bar.kind == barToast && g.barPaused()) { // a player under the bar (msgbar.go)
		g.toasts[0].t += dt
	}
	if g.toasts[0].t > toastLifeOf(g.toasts[0]) && (g.bar.kind != barToast || g.centreRead()) {
		g.toasts = g.toasts[1:]
	}
}

// trophyPill: a toast that is a trophy (not an objective / RETO / secret guest card): it drops from the top of the screen.
func trophyPill(tt trophyToast) bool { return tt.medal == 0 && tt.reto == 0 && tt.secretGuest == 0 }

func (g *Game) drawToast(dst *ebiten.Image) {
	// a RECORD pop-up goes with the trophy ones (records_toast.go)
	defer g.drawRecordToast(dst)
	if g.mode == ModeLevelDone && g.done100Res > 0 { // the 100 % found on the result screen (debugprize.go)
		g.drawToastItem(dst, trophyToast{done100: true, t: g.done100Res})
		return
	}
	if len(g.toasts) == 0 || g.toastHeld() {
		return
	}
	g.drawToastItem(dst, g.toasts[0])
}

// drawToastItem draws one pop-up (the first of the queue, or the 100 % notification of the result screen).
func (g *Game) drawToastItem(dst *ebiten.Image, tt trophyToast) {
	if g.mode == ModePlay && (!trophyPill(tt) || g.bandOn()) { // in a party the cards go to the message bar at the bottom (msgbar.go); the TROPHY slides from the top again (2026-11-18)
		return
	}
	if trophyPill(tt) && (g.mode == ModeTrophies || g.trophyOv) { // over the OBJETIVOS panel the pill would hide its header: it goes to the free left column
		g.drawToastSide(dst, tt)
		return
	}
	w, h := 400.0, 64.0
	if tt.medal > 0 { // the objective toast is not a trophy: the medal pill, as wide as its text needs
		w, h = g.objToastW(tt), medalToastH
	}
	if tt.reto > 0 { // the RETO card (reto.go): the medal pill, as wide as its text needs
		w, h = g.retoToastW(tt), medalToastH
	}
	if tt.secretGuest > 0 { // the secret guest card (secretguest.go): the same pill
		w, h = g.secretToastW(tt), medalToastH
	}
	slide := 1.0
	life := toastLifeOf(tt)
	switch {
	case tt.t < 0.45:
		slide = tt.t / 0.45
	case tt.t > life-0.45:
		slide = (life - tt.t) / 0.45
	}
	slide = slide * slide * (3 - 2*slide) // ease in/out
	x := math.Round(screenW/2 - w/2)
	y := math.Round(-h - 6 + (h+22)*slide)
	// dark rounded pill with a soft edge
	fillRect(dst, x-2, y-2, w+4, h+4, rgba(0xffffff, 40))
	fillRect(dst, x+8, y, w-16, h, rgb(0x14161e))
	fillRect(dst, x, y+8, w, h-16, rgb(0x14161e))
	filledEllipse(dst, x+10, y+10, 10, 10, rgb(0x14161e))
	filledEllipse(dst, x+w-10, y+10, 10, 10, rgb(0x14161e))
	filledEllipse(dst, x+10, y+h-10, 10, 10, rgb(0x14161e))
	filledEllipse(dst, x+w-10, y+h-10, 10, 10, rgb(0x14161e))
	if tt.done100 {
		g.drawDone100Toast(dst, x, y, w, h)
		return
	}
	if tt.reto > 0 {
		g.drawRetoToast(dst, tt, x, y, h)
		return
	}
	if tt.secretGuest > 0 {
		g.drawSecretToast(dst, tt, x, y, h)
		return
	}
	if tt.medal > 0 { // the objective of the level met / failed (levelobjectives.go): two lines
		g.drawObjToast(dst, tt, x, y, h)
		return
	}
	// the gold cup in a circle (teal for an optional 2-player trophy)
	cx, cy := x+36, y+h/2
	filledEllipse(dst, cx, cy, 24, 24, rgb(0x2a2c3a))
	filledEllipse(dst, cx, cy, 20, 20, trophyToastCol(tt))
	cup := rgb(0x6a4a10)
	if tt.opt {
		cup = rgb(0x06302e)
	}
	fillRect(dst, cx-9, cy-11, 18, 10, cup)
	filledEllipse(dst, cx, cy-1, 9, 8, cup)
	fillRect(dst, cx-2, cy+5, 4, 5, cup)
	fillRect(dst, cx-7, cy+9, 14, 3, cup)
	fillRect(dst, cx-13, cy-10, 4, 6, cup)
	fillRect(dst, cx+9, cy-10, 4, 6, cup)
	head := "¡Trofeo desbloqueado!"
	if tt.secret {
		head = "¡Trofeo secreto desbloqueado!"
	}
	if tt.opt {
		head = "¡Trofeo opcional desbloqueado!"
	}
	g.drawText(dst, head, x+72, y+9, trophyToastHead(tt), 1)
	g.drawText(dst, tt.name, x+72, y+24, rgb(0xf4f6ff), 1.6)
	g.drawText(dst, "Premio: "+tt.reward, x+72, y+46, trophyToastCol(tt), 1)
}

func (g *Game) trophyDone(t Trophy) bool { return g.progress.Trophies[t.id] }

// trophyCount: the trophies won that COUNT (the optional 2-player ones have their own counter, trophyOptCount).
func (g *Game) trophyCount() int {
	n := 0
	for _, t := range trophyList {
		if !t.optional() && g.trophyDone(t) {
			n++
		}
	}
	return n
}

// ---- screen ---------------------------------------------------------------

// v1.5.0: the trophies are a grid of icons (trophyicons.go): trophyCols per row, trophyGridRows rows in view.
// trophyScroll is the index of the first item in view (always a multiple of trophyCols).
const (
	trophyCols     = 7
	trophyGridRows = 4
	trophyRows     = trophyCols * trophyGridRows // items in view
	trophyCellW    = 88.0
	trophyCellH    = 70.0
	trophyCellGap  = 8.0
	trophyGridX    = 246.0
	trophyGridY    = 123.0
	trophyGridW    = trophyCols*trophyCellW + (trophyCols-1)*trophyCellGap
	trophyGridH    = trophyGridRows*trophyCellH + (trophyGridRows-1)*trophyCellGap
	trophyInfoY    = trophyGridY + trophyGridH + 12
)

func trophyCellXY(i int) (float64, float64) {
	return trophyGridX + float64(i%trophyCols)*(trophyCellW+trophyCellGap), trophyGridY + float64(i/trophyCols)*(trophyCellH+trophyCellGap)
}

// trophyKeepVisible scrolls the grid by whole rows so that the selection is in view.
func (g *Game) trophyKeepVisible() {
	row, first := trophySlotOf(g.trophySel, trophyMainInView())/trophyCols, g.trophyScroll/trophyCols
	if row < first {
		first = row
	}
	if row >= first+trophyGridRows {
		first = row - trophyGridRows + 1
	}
	g.trophyScroll = first * trophyCols
}

func (g *Game) updateTrophies() {
	g.time += 1.0 / 60
	if g.updateGoalDetail() { // the detail window is open: it takes every input (goal_detail.go)
		return
	}
	g.updateTrophyList()
	if actBack.just() {
		g.mode = ModeMenu
	}
}

// updateTrophyList moves the selection over the grid (keys, wheel, mouse); shared by the screen and the in-game window.
func (g *Game) updateTrophyList() {
	if g.updateAlbumTabs() { // the album page has its own cursor (album.go)
		return
	}
	n, nMain := len(trophyList), trophyMainInView()
	click := g.mouseMenu(func(mx, my float64) int {
		for i := 0; i < trophyRows; i++ {
			x, y := trophyCellXY(i)
			if idx := trophyIdxAt(g.trophyScroll+i, nMain, n); idx >= 0 && mx >= x && mx <= x+trophyCellW && my >= y && my <= y+trophyCellH {
				return idx
			}
		}
		return -1
	}, &g.trophySel)
	defer func() { // the detail window of the trophy (goal_detail.go), once the cursor has moved
		if click || goalDetailAsk() {
			g.openGoalDetail()
		}
	}()
	if _, wy := menuWheel(); wy != 0 {
		g.trophySel = trophyRowMove(g.trophySel, nMain, n, -int(wy), false)
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyPageDown) {
		g.trophySel = trophyRowMove(g.trophySel, nMain, n, trophyGridRows, false)
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyPageUp) {
		g.trophySel = trophyRowMove(g.trophySel, nMain, n, -trophyGridRows, false)
	}
	if actDown.just() {
		g.trophySel = trophyRowMove(g.trophySel, nMain, n, 1, true)
	}
	if actUp.just() {
		g.trophySel = trophyRowMove(g.trophySel, nMain, n, -1, true)
	}
	if actLeft.just() && g.trophySel > 0 {
		g.trophySel--
	}
	if actRight.just() && g.trophySel < n-1 { // (the last column of a row does not get here: album.go changes the tab)
		g.trophySel++
	}
	g.trophyKeepVisible()
}

// trophyView: the trophies in the order of the list: the ones still to win first, the won ones at the bottom
// (catalogue order inside each group). trophySel / trophyScroll index this list.
func (g *Game) trophyView() []Trophy {
	out := make([]Trophy, 0, len(trophyList))
	var done, optTodo, optDone []Trophy
	for _, t := range trophyList {
		switch {
		case t.optional() && g.trophyDone(t):
			optDone = append(optDone, t)
		case t.optional():
			optTodo = append(optTodo, t)
		case g.trophyDone(t):
			done = append(done, t)
		default:
			out = append(out, t)
		}
	}
	out = append(append(out, done...), optTodo...) // the optional 2-player section goes last (trophies_opt.go)
	return append(out, optDone...)
}

func (g *Game) drawTrophies(dst *ebiten.Image) {
	g.drawBedroom(dst)
	g.drawLogo(dst, logoSideCX, 30)
	g.drawTrophyPanel(dst)
	g.drawGoalDetail(dst)
}

// drawTrophyPanel is the list of trophies with the detail card (the screen and the in-game window).
func (g *Game) drawTrophyPanel(dst *ebiten.Image) {
	fillRect(dst, 230, 56, 700, 440, rgba(0x05070e, 228))
	fillRect(dst, 230, 56, 700, 1, rgba(0x6a4ab0, 160))
	fillRect(dst, 230, 495, 700, 1, rgba(0x6a4ab0, 160))
	g.drawTabs(dst)
	if g.trophyTab == tabCareer {
		g.drawCareer(dst)
		return
	}
	if g.trophyTab != tabTrophies {
		g.drawAlbumPanel(dst)
		return
	}
	head := g.trophyHeadCount()
	g.drawText(dst, head, g.goalCountX(head), goalHeadY, rgb(0xf0e060), 1.6)
	view := g.trophyView()
	nMain, hdr := trophyMainInView(), trophyHeaderRow(trophyMainInView(), len(view))
	for i := 0; i < trophyRows; i++ {
		slot := g.trophyScroll + i
		if hdr >= 0 && slot/trophyCols == hdr { // the heading row of the optional section
			if slot%trophyCols == 0 {
				_, hy := trophyCellXY(i)
				g.drawTrophyOptHeader(dst, hy)
			}
			continue
		}
		idx := trophyIdxAt(slot, nMain, len(view))
		if idx < 0 {
			continue
		}
		t := view[idx]
		x, y := trophyCellXY(i)
		bg := rgba(0x120c24, 220)
		if t.optional() {
			bg = rgba(0x08201f, 230)
		}
		if idx == g.trophySel {
			bg = rgba(0x3a2a6a, 235)
			if t.optional() {
				bg = rgba(0x0e4a46, 240)
			}
		}
		fillRect(dst, x, y, trophyCellW, trophyCellH, bg)
		if t.optional() {
			drawTrophyOptFrame(dst, x, y, idx == g.trophySel)
		} else if idx == g.trophySel {
			fillRect(dst, x, y, trophyCellW, 2, rgb(0xff6a8a))
			fillRect(dst, x, y+trophyCellH-2, trophyCellW, 2, rgb(0xff6a8a))
			fillRect(dst, x, y, 2, trophyCellH, rgb(0xff6a8a))
			fillRect(dst, x+trophyCellW-2, y, 2, trophyCellH, rgb(0xff6a8a))
		}
		g.drawTrophyIcon(dst, t, x+(trophyCellW-2*trophyIconSize)/2, y+6, 2)
		if tag, tc := g.trophyTag(t); tag != "" {
			g.drawTextC(dst, tag, x+trophyCellW/2, y+trophyCellH-15, tc, 1)
		}
	}
	// the selected trophy: name, how to win it and the prize
	t := view[clampI(g.trophySel, 0, len(view)-1)]
	tag, tc := g.trophyTag(t)
	pos := trophyPosLabel(g.trophySel+1, len(view))
	g.drawText(dst, pos, 910-math.Ceil(g.textW(pos, 1)), trophyInfoY+4, rgb(0x6a6680), 1)
	if g.secretHidden(t) {
		g.drawText(dst, "???  Trofeo secreto", trophyGridX, trophyInfoY, rgb(0xf4f0ff), 1.3)
		if h := g.secretHintFor(t.id); h != "" { // a hint that does not give the condition away (trophies_hints.go)
			g.drawText(dst, h, trophyGridX, trophyInfoY+22, rgb(0xb8b0d0), 1)
		} else {
			g.drawText(dst, "Trofeo secreto: se descubre jugando.", trophyGridX, trophyInfoY+22, rgb(0xb8b0d0), 1)
		}
	} else {
		g.drawText(dst, t.name, trophyGridX, trophyInfoY, rgb(0xf4f0ff), 1.3)
		g.drawText(dst, tag, trophyGridX+g.textW(t.name, 1.3)+16, trophyInfoY+2, tc, 1)
		if t.optional() { // the section of the trophy, in its colour, after the state
			g.drawText(dst, tr("OPCIONALES")+" · 2J", trophyGridX+g.textW(t.name, 1.3)+16+g.textW(tag, 1)+16, trophyInfoY+2, colTrophyOpt, 1)
		}
		g.drawText(dst, tr("Cómo conseguirlo: ")+tr(howHint(t.how)), trophyGridX, trophyInfoY+22, rgb(0xb8b0d0), 1)
	}
	g.drawText(dst, "Los premios se usan desde la TIENDA, en su lista (marcados con TROFEO).", trophyGridX, trophyInfoY+40, rgb(0x8a86a0), 1)
}

// trophyTag: the small state text of a trophy (CONSEGUIDO / progress), "" for a secret one still hidden.
func (g *Game) trophyTag(t Trophy) (string, color.RGBA) {
	switch {
	case g.trophyDone(t):
		return "CONSEGUIDO", rgb(0x70e090)
	case t.need > 1 && !secretTrophy[t.id]:
		return fmt.Sprintf("%d/%d", minI(progressStat(&g.progress, t.stat), t.need), t.need), rgb(0x6a6680)
	}
	return "", rgb(0x6a6680)
}

var _ = strings.ToLower

// hasOwned reports whether the saved purchases already contain id.
func (g *Game) hasOwned(id string) bool {
	for _, o := range g.progress.Owned {
		if o == id {
			return true
		}
	}
	return false
}

// policeNeed is how many kills unlock each police type (0 = always available).
func policeNeed(id string) int {
	for _, t := range trophyList {
		if t.reward.id == id && t.stat == "kills" {
			return t.need
		}
	}
	return 0
}

// Toast beside the OBJETIVOS panel (the trophies screen and the in-game window): the left column, under the logo and
// above the ATRÁS button, 16 px from the screen edge and from the panel (which starts at x = 230). It slides in from the
// left and stacks its lines: the cup and the heading, the name, the prize (all fitted to the width).
const (
	toastSideX = 16.0
	toastSideY = 140.0
	toastSideW = 198.0
	toastSideH = 106.0
)

func (g *Game) drawToastSide(dst *ebiten.Image, tt trophyToast) {
	slide := 1.0
	life := toastLifeOf(tt)
	switch {
	case tt.t < 0.45:
		slide = tt.t / 0.45
	case tt.t > life-0.45:
		slide = (life - tt.t) / 0.45
	}
	slide = slide * slide * (3 - 2*slide)
	w, h := toastSideW, toastSideH
	x := math.Round(toastSideX - (w+toastSideX+6)*(1-slide))
	y := toastSideY
	fillRect(dst, x-2, y-2, w+4, h+4, rgba(0xffffff, 40))
	fillRect(dst, x+8, y, w-16, h, rgb(0x14161e))
	fillRect(dst, x, y+8, w, h-16, rgb(0x14161e))
	filledEllipse(dst, x+10, y+10, 10, 10, rgb(0x14161e))
	filledEllipse(dst, x+w-10, y+10, 10, 10, rgb(0x14161e))
	filledEllipse(dst, x+10, y+h-10, 10, 10, rgb(0x14161e))
	filledEllipse(dst, x+w-10, y+h-10, 10, 10, rgb(0x14161e))
	if tt.done100 { // beside the OBJETIVOS panel: the medal, the heading and the hint, fitted to the column
		cx, cy := x+34, y+34
		filledEllipse(dst, cx, cy, 24, 24, rgb(0x2a2c3a))
		filledEllipse(dst, cx, cy, 20, 20, rgb(0xe8c040))
		g.drawTextC(dst, "100", cx, cy-7, rgb(0x5a3a08), 1.6)
		for i, l := range g.wrapLines(tr(done100Head), w-72, 2) {
			g.drawText(dst, l, x+66, y+20+float64(i)*14, rgb(0xffe070), 1)
		}
		for i, l := range g.wrapLines(tr(done100Sub), w-24, 2) {
			g.drawText(dst, l, x+12, y+66+float64(i)*14, rgb(0xb8b0d0), 1)
		}
		return
	}
	cx, cy := x+34, y+34
	filledEllipse(dst, cx, cy, 24, 24, rgb(0x2a2c3a))
	filledEllipse(dst, cx, cy, 20, 20, trophyToastCol(tt))
	cup := rgb(0x6a4a10)
	if tt.opt {
		cup = rgb(0x06302e)
	}
	fillRect(dst, cx-9, cy-11, 18, 10, cup)
	filledEllipse(dst, cx, cy-1, 9, 8, cup)
	fillRect(dst, cx-2, cy+5, 4, 5, cup)
	fillRect(dst, cx-7, cy+9, 14, 3, cup)
	fillRect(dst, cx-13, cy-10, 4, 6, cup)
	fillRect(dst, cx+9, cy-10, 4, 6, cup)
	head := "¡Trofeo desbloqueado!"
	if tt.secret {
		head = "¡Trofeo secreto desbloqueado!"
	}
	if tt.opt {
		head = "¡Trofeo opcional desbloqueado!"
	}
	lines := g.wrapLines(tr(head), w-72, 2)
	for i, l := range lines {
		g.drawText(dst, l, x+66, y+20+float64(i)*14, trophyToastHead(tt), 1)
	}
	if g.textW(tt.name, 1.6) > w-24 { // a long pop-up message (trophyPopupMsg) is never cut: it wraps to 2 lines
		for i, l := range g.wrapLines(tr(tt.name), w-24, 2) {
			g.drawText(dst, l, x+12, y+60+float64(i)*14, rgb(0xf4f6ff), 1)
		}
		g.drawText(dst, g.fitText("Premio: "+tt.reward, 1, w-24), x+12, y+88, trophyToastCol(tt), 1)
		return
	}
	g.drawText(dst, g.fitText(tt.name, 1.6, w-24), x+12, y+66, rgb(0xf4f6ff), 1.6)
	g.drawText(dst, g.fitText("Premio: "+tt.reward, 1, w-24), x+12, y+88, trophyToastCol(tt), 1)
}

// trophyPopupMsg: a trophy whose pop-up says its own message instead of its name (v1.9.1: killing Keny 15 times).
var trophyPopupMsg = map[string]string{"t_kenny": "Oh Dios mío, ¡ has matado a Keny !"}

func trophyPopupName(t Trophy) string {
	if m, ok := trophyPopupMsg[t.id]; ok {
		return m
	}
	return t.name
}
