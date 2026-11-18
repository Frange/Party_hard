package main

// ---------------------------------------------------------------------------
// Texts and per-party tables of the BANCO (bank.go), merged from init(). The party keeps the internal icon "neon" of
// the party it replaced (saves, medals, editor key), so every table keyed by the icon uses it; the neon entries that no
// longer fit a bank (karaoke, pogo, musical chairs, hen/stag party, photo booth, poker) were removed from the tables
// of the party events (pe_*.go), the layout plan, the mirror ball and the dance-pad floor (floorstyle.go: checker now).
// The venue lines (venuelines.go), the hint (levelhint.go), the genre (genres.go: jazz), the type of party
// (partytypes.go) and the news (here) are the bank's. Music: a user mp3 named "03_..." still plays here.
// ---------------------------------------------------------------------------

func init() {
	partyTypeOfTitle[bankTitle] = "Aniversario del banco"
	genreOfTitle[bankTitle] = "jazz"
	genLabels["bank"] = "Banco" // the editor's name of the generator
	ptPlaces = append(ptPlaces,
		ptNoun{es: "caja fuerte", fem: true, en: "vault", theme: bankIcon},
		ptNoun{es: "ventanilla", fem: true, en: "teller window", theme: bankIcon},
		ptNoun{es: "cajero automático", en: "cash machine", theme: bankIcon},
	)
	paperLevelBank[bankIcon] = bankNews()
	for k, v := range map[string]string{
		bankTitle: "BANK",
		"Aniversario del banco: clientes, cajeros y dos VIP bajo llave.": "Bank anniversary: clients, tellers and two VIPs under lock.",
		"Aniversario del banco":                         "Bank anniversary",
		"Banco: dos VIP duermen en la caja fuerte":      "Bank: two VIPs sleep in the vault",
		"Arcos y guardias: la cámara tiene dos puertas": "Arches and guards: the vault has two doors",
		"Atraco VIP":                                      "VIP heist",
		"Elimina a los 2 VIP de la caja fuerte":           "Eliminate the 2 VIPs in the vault",
		"Arcos de seguridad y guardias por todo el banco": "Security arches and guards all over the bank",
		"La cámara tiene dos puertas: usa la otra":        "The vault has two doors: use the other one",
		"Banco": "Bank",
	} {
		if _, ok := langDataEN[k]; !ok {
			langDataEN[k] = v
		}
	}
	for _, l := range venueLines[bankIcon] {
		if _, ok := langDataEN[l.es]; !ok {
			langDataEN[l.es] = l.en
		}
	}
	for _, p := range paperLevelBank[bankIcon] {
		if _, ok := langDataEN[p.es]; !ok {
			langDataEN[p.es] = p.en
		}
	}
}

func bankNews() []paperLevelTpl {
	return []paperLevelTpl{
		plv("dead", "ESQUELAS", "{V} {C} en el vestíbulo del banco. Se había saltado la cola.", "{V} {C} in the bank lobby. Had skipped the queue."),
		plv("dead", "SUCESOS", "{V} {C} junto a los cajeros. Nadie vio nada; las cámaras, tampoco.", "{V} {C} by the cash machines. Nobody saw a thing; neither did the cameras."),
		plv("dead:knife", "POLICÍA", "Apuñalan a {V} a la entrada del banco. El arco de seguridad pitó tarde.", "{V} stabbed at the bank entrance. The security arch beeped too late."),
		plv("dead:poison", "GASTRONOMÍA", "{V} bebió el café de la sala de espera. Estaba a plazo fijo.", "{V} drank the waiting room coffee. It was fixed term."),
		plv("dead:fire", "SUCESOS", "{V} acabó chamuscad{V.o} junto a la caja. Los billetes, a salvo.", "{V} got singed by the till. The banknotes are safe."),
		plv("famousdead", "FAMOSOS", "{V} vino a abrir una cuenta. Cerró otra cosa.", "{V} came to open an account. Closed something else."),
		plv("famous", "FAMOSOS", "{F} posó con un lingote de chocolate. Los guardias contaron las barras.", "{F} posed with a chocolate bar of gold. The guards counted the bars."),
		plv("famous", "SOCIEDAD", "{F} pidió un préstamo para pagar la fiesta. Se lo denegaron en el acto.", "{F} asked for a loan to pay for the party. Denied on the spot."),
		plv("guest", "TESTIGOS", "{G} jura que solo vino a sacar dinero. Y no sacó nada.", "{G} swears to have come only to withdraw cash. Withdrew nothing."),
		plv("vip", "ESCÁNDALO", "{^I} exigió ver su caja de seguridad con orquesta. Se la abrieron a medias.", "{^I} demanded to see the safe deposit box with an orchestra. Opened halfway."),
		plv("vipdead", "ESQUELAS", "{^I} murió junto a su caja fuerte. Quedan dudas sobre los intereses.", "{^I} died by the vault. Questions remain about the interest."),
		plv("police", "POLICÍA", "La policía rodea el banco. Dentro, los guardias piden que se dé prisa.", "The police surround the bank. Inside, the guards ask them to hurry."),
		plv("calm", "SOCIEDAD", "Aniversario sin incidentes. El director dice que es el mejor balance del año.", "An anniversary with no incidents. The manager calls it the best balance of the year."),
		plv("", "TIEMPO", "Noche clara sobre la plaza del banco. El reloj de la fachada da la hora exacta.", "A clear night over the bank square. The facade clock tells the exact time."),
		plv("", "SUCESOS", "El arco de seguridad pita a todo el que lleva llaves. Y a uno que llevaba un cuchillo.", "The security arch beeps at everyone carrying keys. And at one carrying a knife."),
		plv("", "OPINIÓN", "¿Quién guarda el dinero de los que guardan el dinero? Columna de opinión.", "Who keeps the money of those who keep the money? An opinion column."),
		plv("", "ANUNCIOS", "Se regala bolígrafo con cadena. La cadena, atada al mostrador.", "Free pen with chain. The chain is tied to the counter."),
		plv("", "CULTURA", "Exposición de monedas antiguas en el vestíbulo. Faltan tres, por lo visto.", "Exhibition of old coins in the lobby. Three are missing, apparently."),
		plv("", "MÚSICA", "El DJ pincha jazz suave entre las ventanillas. Los clientes hacen cola bailando.", "The DJ plays smooth jazz between the tellers. Clients queue while dancing."),
		plv("", "OBJETOS PERDIDOS", "Encontrado un maletín vacío junto a la cámara. Nadie lo reclama.", "An empty briefcase was found by the vault. Nobody claims it."),
		plv("", "VECINOS", "Los vecinos del banco piden que no suene la alarma en el brindis. Suena igual.", "The bank's neighbours ask that the alarm not ring during the toast. It rings anyway."),
		plv("", "DEPORTES", "Carrera de carritos de monedas por el vestíbulo. Gana el de recepción.", "Coin trolley race through the lobby. The reception one wins."),
		plv("", "SALUD", "Un empleado se cansa de contar billetes y pide contar ovejas.", "A clerk gets tired of counting notes and asks to count sheep."),
		plv("", "TESTIGOS", "Un testigo afirma que los guardias de la cámara no parpadean. Hay discusión.", "A witness says the vault guards never blink. There is some debate."),
		plv("", "ÚLTIMA HORA", "Se atasca la puerta de la cámara y el director se queda fuera. Muy fuera.", "The vault door jams and the manager is locked out. Far out."),
		plv("", "MISTERIO", "Desaparece el lingote del escaparate. Sospechosos: todos los que sonríen.", "The gold bar vanishes from the display. Suspects: everyone who smiles."),
		plv("", "CARTAS", "«Fui a pedir una hipoteca y acabé bailando la conga entre cajeros.»", "\"I went to ask for a mortgage and ended up in a conga line between tellers.\""),
		plv("", "GASTRONOMÍA", "Tarta del aniversario con forma de caja fuerte. Nadie sabe la combinación.", "Anniversary cake shaped like a vault. Nobody knows the combination."),
		plv("", "ESCÁNDALO", "Un invitado intenta pagar el bufé con puntos del banco. Casi cuela.", "A guest tries to pay for the buffet with bank points. It almost works."),
		plv("", "TURISMO", "Visitas guiadas al banco: lo más fotografiado es la rueda de la cámara.", "Guided tours of the bank: the most photographed thing is the vault wheel."),
		plv("", "FAUNA", "Una paloma se cuela en el vestíbulo y se lleva una moneda. Sin cola.", "A pigeon slips into the lobby and takes a coin. Skipped the queue."),
	}
}
