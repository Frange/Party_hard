package game

// ---------------------------------------------------------------------------
// MURREY SE BURLA (v1.9.1, area B). Built-in texts of the taunts: the full-screen one every 3 deaths (taunt_murrey.go), the lines of the
// pause counter and the short laugh when a party is abandoned with Esc. Each phrase is a pair ES / EN. Inside a phrase:
//   {a|b}  -> a for one player, b for two (the {} may hold an empty side: "{|d}")
//   {n}    -> the total of deaths
// Names of other works have ONE letter changed (naming policy): Fornite, Patrulla Canima / Paw Patrul, GTO, Tetros.
// "Insert coint to continue..." stays as the owner wrote it.
// ---------------------------------------------------------------------------

// the causes of the last death (taunt_murrey.go: tauntCauseOf)
const (
	causeOther  = iota // no specific phrase (generic ones only)
	causePolice        // arrested, shot, beaten by guards
	causeZombie
	causeRunover // car, train
	causeTrap
	causeKiller // a special killer (assassin, Terminator...)
	causeAnimal
	causeFire
	causeFall // fell or drowned
	causeN
)

type tauntLine struct {
	cause  int // causeOther: generic
	es, en string
}

var tauntLines = []tauntLine{
	// ---- generic (the owner's own lines first) ----
	{causeOther, "Muerte número {n}... Yo sólo morí una vez, pero no resucité.", "Death number {n}... I only died once, and I never came back."},
	{causeOther, "¿Seguro que {tienes|tenéis} dedos? ¿Cómo es posible que {hayas|hayáis} muerto ya {n} veces?", "Are you sure {you have|you both have} fingers? How is it possible you have already died {n} times?"},
	{causeOther, "He visto abuelitas más sanguinarias que {tú|vosotros}.", "I have seen bloodthirstier grannies than {you|the two of you}."},
	{causeOther, "Como {seas|seáis} igual en el Fornite...", "If {you are|you two are} the same in Fornite..."},
	{causeOther, "En el juego de Patrulla Canima no {puedes|podéis} morir, tal vez es mejor juego para {ti|vosotros}.", "In the Paw Patrul game you can't die, maybe it is a better game for {you|you two}."},
	{causeOther, "Entendería que {murieses|muriéseis} tanto si {jugaras|jugarais} con los ojos cerrados...", "I would understand dying this much if {you were|you two were} playing with your eyes closed..."},
	{causeOther, "¿Otra vez?", "Again?"},
	{causeOther, "Insert coint to continue...", "Insert coint to continue..."},
	{causeOther, "Me estás desesperando.", "{You are|You two are} driving me crazy."},
	{causeOther, "¿{Quieres|Queréis} que {te|os} lo pase yo?", "Do you want me to beat it for you?"},
	{causeOther, "Seguro que sin manos lo hago mejor que {tú|vosotros}.", "I bet I would do better without hands than {you|you two}."},
	{causeOther, "Si {quieres|queréis} activo el modo súper fácil... mentira, no existe.", "If you want, I will turn on super easy mode... just kidding, it does not exist."},
	{causeOther, "Con {tu|vuestro} nivel, en el GTO {te|os} destrozarían.", "With your level, in GTO {you|you two} would get wrecked."},
	{causeOther, "Pásate al Tetros mejor.", "Switch to Tetros instead."},
	{causeOther, "Pero mira que {eres malo|sois malos}...", "Wow, {you are|you two are} really bad..."},
	{causeOther, "Me aburro.", "I am bored."},
	{causeOther, "Pero ¿quién ha dejado jugar a {éste|éstos}?", "Who let {this one|these two} play?"},
	// ---- generic (new) ----
	{causeOther, "{Tu|Vuestra} cuenta de muertes sigue subiendo: {n}. Qué constancia.", "Your death count keeps climbing: {n}. What dedication."},
	{causeOther, "Un consejo: moverse ayuda. Sólo digo.", "A tip: moving around helps. Just saying."},
	{causeOther, "He visto plantas con mejores reflejos.", "I have seen plants with better reflexes."},
	{causeOther, "{Tranquilo|Tranquilos}, morir es gratis. Por ahora.", "Relax, dying is free. For now."},
	{causeOther, "Esa caída tuvo estilo. Cero puntos, pero estilo.", "That fall had style. Zero points, but style."},
	{causeOther, "¿Eso era una estrategia o {lo hiciste|lo hicisteis} sin querer?", "Was that a strategy or did {you|you two} do it by accident?"},
	{causeOther, "¿{Has|Habéis} probado a no morir? Dicen que funciona.", "Have {you|you two} tried not dying? They say it works."},
	{causeOther, "{Te|Os} echaba de menos... aquí abajo, cayendo.", "I missed {you|you two}... down here, falling."},
	{causeOther, "{Mueres|Morís} con una elegancia admirable. Lástima del resultado.", "{You die|You two die} with admirable elegance. Shame about the result."},
	{causeOther, "Llevo la cuenta yo: {n} muertes. {Tú|Vosotros} {tranquilo|tranquilos}.", "I keep count: {n} deaths. {You|You two} just relax."},
	{causeOther, "Si esto fuera un examen, {estarías|estaríais} repitiendo curso.", "If this were an exam, {you would|you two would} be repeating the year."},
	{causeOther, "Qué bien {se te|se os} da perder, de verdad.", "{You are|You two are} so good at losing, really."},
	{causeOther, "Ni un susto de mentira {te|os} sale bien.", "Not even a fake scare works out for {you|you two}."},
	{causeOther, "He encendido una vela por {tu|vuestra} dignidad.", "I lit a candle for your dignity."},
	// ---- by cause ----
	{causePolice, "{Te|Os} pilló la policía. Qué discreción, oye.", "The police got {you|you two}. So discreet, huh."},
	{causePolice, "La policía {te|os} dejó sin fiesta. Y sin libertad.", "The police ended your party. And your freedom."},
	{causePolice, "Vigilar a los polis también era una opción, ¿sabes?", "Watching out for the cops was an option too, you know."},
	{causePolice, "Así que la policía {te|os} pilló... y yo que {te|os} tenía por sigiloso.", "So the police caught {you|you two}... and I thought {you were|you two were} sneaky."},
	{causeZombie, "{Te|Os} comió un zombi. Y eso que van lentos.", "A zombie ate {you|you two}. And they are slow."},
	{causeZombie, "Los zombis tenían hambre, y {tú fuiste|vosotros fuisteis} el menú.", "The zombies were hungry, and {you were|you two were} the menu."},
	{causeZombie, "Un zombi {te|os} pilló. Correr también cuenta como estrategia.", "A zombie got {you|you two}. Running also counts as a strategy."},
	{causeRunover, "{Te|Os} atropelló un coche. Se mira antes de cruzar, ¿no?", "A car ran {you|you two} over. One looks before crossing, right?"},
	{causeRunover, "{Te|Os} arrolló el tráfico. La carretera no es una pista de baile.", "Traffic ran {you|you two} over. The road is not a dance floor."},
	{causeRunover, "Cruzar sin mirar: nivel experto.", "Crossing without looking: expert level."},
	{causeTrap, "Esa trampa era buena. Lástima que {te|os} tocara a {ti|vosotros}.", "That trap was a good one. Too bad it got {you|you two}."},
	{causeTrap, "{Te|Os} mató una trampa. Qué ironía.", "A trap killed {you|you two}. What irony."},
	{causeTrap, "Moraleja: las trampas también muerden.", "Moral of the story: traps bite too."},
	{causeKiller, "{Te|Os} mató un asesino especial. Ese sí que tiene talento.", "A special killer got {you|you two}. THAT one has talent."},
	{causeKiller, "Otro asesino que juega mejor que {tú|vosotros}.", "Another killer who plays better than {you|you two}."},
	{causeKiller, "Un asesino {te|os} dio caza. Y ni {te|os} lo olías.", "A killer hunted {you|you two} down. And {you|you two} never smelled it coming."},
	{causeAnimal, "{Te|Os} mató un animal. Hasta la fauna {te|os} gana.", "An animal got {you|you two}. Even wildlife beats {you|you two}."},
	{causeAnimal, "La naturaleza es sabia, y {te|os} echó de la fiesta.", "Nature is wise, and it threw {you|you two} out of the party."},
	{causeFire, "{Te|Os} achicharraste. Se nota que {no sabes|no sabéis} apagar fuegos.", "{You got|You two got} toasted. Clearly {you do not|you two do not} know how to put out fires."},
	{causeFall, "Mira dónde pisas, que el suelo no perdona.", "Watch your step, the floor is unforgiving."},
	{causeFall, "Al agua, patos. Y {tú|vosotros}.", "Into the water, ducks. And {you|you two}."},
}

// the line of the pause window (pause.go): "Muertes en esta pantalla: N"
var tauntPauseLabel = [2]string{"Muertes en esta pantalla:", "Deaths on this screen:"}

// the short laugh when a party is abandoned with Esc (<= 28 letters: two short lines of the small bubble)
var tauntQuitLines = [][2]string{
	{"¿Ya? Qué poco aguante.", "Already? Such little stamina."},
	{"Huir también es estrategia... mala.", "Running away is a bad strategy."},
	{"Vuelve cuando seas mayor.", "Come back when you grow up."},
	{"La fiesta sigue sin ti.", "The party goes on without you."},
	{"Cobarde... pero con estilo.", "A coward... but with style."},
	{"¿Tan pronto? Ahora venía lo bueno.", "So soon? It was getting good."},
	{"Anda, huye, huye.", "Go on, run away."},
	{"No pasa nada, yo me quedo.", "No worries, I will stay."},
	{"Ya sabía yo que no durabas.", "I knew you would not last."},
	{"Me ofendes. Y eso que soy una calavera.", "I am offended. And I am just a skull."},
}

func init() {
	add := func(p [2]string) {
		if _, ok := langDataEN[p[0]]; !ok {
			langDataEN[p[0]] = p[1]
		}
	}
	add(tauntPauseLabel)
	for _, p := range tauntQuitLines {
		add(p)
	}
}
