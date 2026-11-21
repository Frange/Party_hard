package game

// ---------------------------------------------------------------------------
// The recipes of the THEMED songs (themesongs.go): three per party, by the ICON of the level (never by its place in the
// list). Every tune is composed by code from its seed; all of it is original (no melody of any existing song).
// The island's first song is built on its old score (themesongs_isla.go); its leitmotif (islaMotif) also opens the
// A sections of the other two.
// ---------------------------------------------------------------------------

// islaMotif: the first four bars of the island's horn theme (genres.go, "isla"), in D major over Bm G D A.
const islaMotif = "F#4:1 B4:2 A4:1 | G4:1 E5:2 D5:1 | F#5:1.5 E5:0.5 D5:1 B4:1 | A4:3 R:1"

// islaMotif68: the same leitmotif in 6/8 (eighths), for the stampede.
const islaMotif68 = "F#4:1.5 B4:3 A4:1.5 | G4:1.5 E5:3 D5:1.5 | F#5:2 E5:1 D5:1.5 B4:1.5 | A4:4.5 R:1.5"

var themeRecipes = map[string][3]thRecipe{
	// FIESTA EN CASA (house)
	"house": {
		{name: "House de salón", bpm: 122, meter: 4, tonic: "A", mode: "minor", progA: "1 6 3 7", progB: "4 5 6 7",
			lead: "saw", busy: 1, comp: "piano", compPat: "stabs", bass: "synbass", bassPat: "octave", groove: "four", seed: 1101},
		{name: "Nu-disco del sofá", bpm: 118, meter: 4, tonic: "F", mode: "dorian", progA: "1 4 1 5", progB: "7 4 2 5",
			lead: "strings", lead2: "epiano", busy: 1, comp: "guitar", compPat: "offbeat", bass: "ebass", bassPat: "octave", groove: "disco", seed: 1102},
		{name: "Garage de cocina", bpm: 130, meter: 4, tonic: "D", mode: "minor", progA: "1 4 7 3", progB: "6 7 1 5",
			lead: "box", busy: 2, comp: "epiano", compPat: "stabs", pad: "softpad", bass: "sub", bassPat: "sync", groove: "garage", seed: 1103},
	},
	// MIAMI BEACH (beach)
	"beach": {
		{name: "Ocean Drive de noche (synthwave)", bpm: 100, meter: 4, tonic: "F#", mode: "minor", progA: "1 6 3 7", progB: "4 6 5 5",
			lead: "sax", lead2: "square", busy: 1, comp: "saw", compPat: "arp16", pad: "pad", bass: "synbass", bassPat: "octave", groove: "drive", seed: 1201},
		{name: "Latin house en la azotea", bpm: 124, meter: 4, tonic: "G", mode: "minor", progA: "1 4 7 3", progB: "6 4 5 1",
			lead: "brass", busy: 2, comp: "piano", compPat: "montuno", bass: "ebass", bassPat: "tumbao", groove: "latin", seed: 1202},
		{name: "Reggaetón de palmeras", bpm: 94, meter: 4, tonic: "C#", mode: "minor", progA: "1 6 3 7", progB: "1 6 4 5",
			lead: "marimba", busy: 2, pad: "softpad", bass: "sub", bassPat: "dembow", groove: "dembow", fx: "Y", seed: 1203},
	},
	// BANCO (neon): suspense jazz
	"neon": {
		{name: "Jazz del atraco", bpm: 126, meter: 4, tonic: "C", mode: "harm", progA: "1 4 1 5", progB: "6 2 5 1",
			lead: "sax", busy: 1, comp: "piano", compPat: "comp", bass: "pizz", bassPat: "walk", groove: "swing", swing: 1, seed: 1301},
		{name: "Bossa de la cámara acorazada", bpm: 128, meter: 4, tonic: "D", mode: "dorian", progA: "1 4 1 4", progB: "3 6 2 5",
			lead: "flute", busy: 1, comp: "guitar", compPat: "bossa", bass: "pizz", bassPat: "halves", groove: "bossa", seed: 1302},
		{name: "Cuenta atrás en la caja fuerte", bpm: 96, meter: 4, tonic: "E", mode: "harm", progA: "1 6 1 5", progB: "4 1 6 5",
			lead: "marimba", lead2: "strings", busy: 1, comp: "pizz", compPat: "arp8", pad: "pad", bass: "ebass", bassPat: "root", groove: "clock", seed: 1303},
	},
	// BARCELONA (ranch)
	"ranch": {
		{name: "Rumba catalana", bpm: 112, meter: 4, tonic: "E", mode: "flamenco", progA: "4 3 2 1", progB: "6 3 2 1",
			lead: "guitar", busy: 2, comp: "guitar", compPat: "rumba", bass: "ebass", bassPat: "tumbao", groove: "palmas", seed: 1401},
		{name: "Sardana de la plaza", bpm: 300, meter: 6, tonic: "F", mode: "major", progA: "1 5 5 1", progB: "4 1 2 5",
			lead: "clarinet", lead2: "flute", busy: 1, comp: "brass", compPat: "oompah", bass: "tuba", bassPat: "jig", groove: "sixeight", seed: 1402},
		{name: "Pop mediterráneo", bpm: 104, meter: 4, tonic: "D", mode: "major", progA: "1 5 6 4", progB: "2 5 3 6",
			lead: "flute", busy: 1, comp: "guitar", compPat: "strum", bass: "ebass", bassPat: "halves", groove: "backbeat", seed: 1403},
	},
	// PLAZA DE TOROS (bull)
	"bull": {
		{name: "Pasodoble de la puerta grande", bpm: 116, meter: 4, tonic: "A", mode: "harm", progA: "1 4 5 1", progB: "6 4 5 5",
			lead: "brass", busy: 2, comp: "guitar", compPat: "oompah", bass: "tuba", bassPat: "oompah", groove: "march", seed: 1501},
		{name: "Bulerías del burladero", bpm: 180, meter: 3, tonic: "E", mode: "flamenco", progA: "4 3 2 1", progB: "1 2 1 2",
			lead: "guitar", busy: 2, comp: "guitar", compPat: "strum", bass: "pizz", bassPat: "oompah", groove: "palmas", seed: 1502},
		{name: "Sevillanas del capote", bpm: 150, meter: 3, tonic: "D", mode: "major", progA: "1 5 5 1", progB: "4 1 5 1",
			lead: "flute", lead2: "mandolin", busy: 1, comp: "guitar", compPat: "strum", bass: "pizz", bassPat: "walk", groove: "jota", seed: 1503},
	},
	// PARÍS (eiffel)
	"eiffel": {
		{name: "Musette de Montmartre", bpm: 168, meter: 3, tonic: "D", mode: "harm", progA: "1 4 5 1", progB: "6 4 5 1",
			lead: "accordion", busy: 2, comp: "guitar", compPat: "oompah", bass: "pizz", bassPat: "oompah", groove: "waltz", seed: 1601},
		{name: "Swing manouche", bpm: 180, meter: 4, tonic: "A", mode: "harm", progA: "1 4 5 1", progB: "6 2 5 1",
			lead: "fiddle", lead2: "accordion", busy: 1, comp: "guitar", compPat: "pompe", bass: "pizz", bassPat: "walk", groove: "swing", swing: 1, seed: 1602},
		{name: "Galop del cabaret", bpm: 160, meter: 4, tonic: "C", mode: "major", progA: "1 5 5 1", progB: "1 4 5 1",
			lead: "strings", lead2: "brass", busy: 2, comp: "piano", compPat: "oompah", bass: "tuba", bassPat: "oompah", groove: "polka", seed: 1603},
	},
	// ALCALÁ DE HENARES (alcala)
	"alcala": {
		{name: "Pasodoble de verbena", bpm: 112, meter: 4, tonic: "F", mode: "major", progA: "1 5 5 1", progB: "4 1 5 1",
			lead: "brass", lead2: "clarinet", busy: 1, comp: "accordion", compPat: "oompah", bass: "tuba", bassPat: "oompah", groove: "march", fx: "Z", seed: 1701},
		{name: "Chotis del organillo", bpm: 96, meter: 4, tonic: "C", mode: "major", progA: "1 1 5 5", progB: "4 1 5 1",
			lead: "organ", busy: 1, comp: "accordion", compPat: "oompah", bass: "pizz", bassPat: "oompah", groove: "waltz", fx: "Z", seed: 1702},
		{name: "Danza cervantina", bpm: 132, meter: 3, tonic: "D", mode: "dorian", progA: "1 7 4 1", progB: "3 7 1 5",
			lead: "flute", busy: 1, comp: "harp", compPat: "arp8", bass: "pizz", bassPat: "root", groove: "jig", fx: "B", seed: 1703},
	},
	// CRUCERO NOCTURNO (boat)
	"boat": {
		{name: "Disco de cubierta", bpm: 116, meter: 4, tonic: "E", mode: "minor", progA: "1 4 7 3", progB: "6 7 4 5",
			lead: "strings", lead2: "brass", busy: 1, comp: "guitar", compPat: "offbeat", bass: "ebass", bassPat: "octave", groove: "disco", fx: "H", seed: 1801},
		{name: "Lounge del capitán", bpm: 100, meter: 4, tonic: "Bb", mode: "major", progA: "1 6 2 5", progB: "4 5 3 6",
			lead: "sax", busy: 1, comp: "epiano", compPat: "halves", bass: "ebass", bassPat: "sync", groove: "backbeat", seed: 1802},
		{name: "Calipso de babor", bpm: 120, meter: 4, tonic: "F", mode: "major", progA: "1 4 5 1", progB: "1 4 2 5",
			lead: "steelpan", busy: 2, comp: "guitar", compPat: "offbeat", bass: "ebass", bassPat: "tumbao", groove: "latin", fx: "H", seed: 1803},
	},
	// PARQUE DE ATRACCIONES (funfair): it will leave the campaign; three simple songs so the rule holds meanwhile
	"funfair": {
		{name: "Chiptune de la noria", bpm: 144, meter: 4, tonic: "C", mode: "major", progA: "1 6 4 5", progB: "4 5 3 6",
			lead: "square", busy: 2, comp: "square", compPat: "arp16", bass: "pizz", bassPat: "oompah", groove: "backbeat", seed: 1901},
		{name: "Vals del tiovivo", bpm: 160, meter: 3, tonic: "F", mode: "major", progA: "1 5 5 1", progB: "4 1 5 1",
			lead: "organ", busy: 1, comp: "celesta", compPat: "oompah", bass: "tuba", bassPat: "oompah", groove: "waltz", seed: 1902},
		{name: "Polka de la montaña rusa", bpm: 150, meter: 4, tonic: "G", mode: "major", progA: "1 5 1 5", progB: "4 1 5 1",
			lead: "square", lead2: "celesta", busy: 2, comp: "square", compPat: "offbeat", bass: "tuba", bassPat: "oompah", groove: "polka", seed: 1903},
	},
	// ESTADIO (stadium)
	"stadium": {
		{name: "Himno de la grada", bpm: 112, meter: 4, tonic: "D", mode: "major", progA: "1 5 6 4", progB: "4 5 1 5",
			lead: "choir", busy: 0, comp: "dist", compPat: "power", bass: "ebass", bassPat: "eighths", groove: "stomp", fx: "O", seed: 2001},
		{name: "Pop de la final", bpm: 120, meter: 4, tonic: "E", mode: "major", progA: "1 6 4 5", progB: "2 5 1 4",
			lead: "saw", busy: 1, comp: "piano", compPat: "halves", bass: "ebass", bassPat: "octave", groove: "backbeat", seed: 2002},
		{name: "Banda de tambores", bpm: 120, meter: 4, tonic: "Bb", mode: "major", progA: "1 4 5 1", progB: "6 2 5 1",
			lead: "brass", busy: 2, bass: "tuba", bassPat: "oompah", groove: "march", fx: "O", seed: 2003},
	},
	// COMISARÍA (festival)
	"festival": {
		{name: "Funk de patrulla", bpm: 104, meter: 4, tonic: "E", mode: "dorian", progA: "1 4 1 4", progB: "6 7 1 5",
			lead: "sax", busy: 1, comp: "guitar", compPat: "stabs", bass: "synbass", bassPat: "sync", groove: "funk", fx: "S", seed: 2101},
		{name: "Sirenas y metales", bpm: 116, meter: 4, tonic: "G", mode: "minor", progA: "1 4 1 7", progB: "6 7 4 5",
			lead: "brass", busy: 2, comp: "epiano", compPat: "stabs", bass: "ebass", bassPat: "octave", groove: "breaks", fx: "S", seed: 2102},
		{name: "Interrogatorio noir", bpm: 84, meter: 4, tonic: "C", mode: "harm", progA: "1 6 4 5", progB: "1 4 6 5",
			lead: "sax", lead2: "piano", busy: 1, pad: "strings", bass: "pizz", bassPat: "walk", groove: "swing", swing: 1, fx: "S", seed: 2103},
	},
	// SKATE PARK (skate)
	"skate": {
		{name: "Punk del bowl", bpm: 176, meter: 4, tonic: "E", mode: "major", progA: "1 4 5 4", progB: "6 4 1 5",
			lead: "saw", busy: 1, comp: "dist", compPat: "power", bass: "ebass", bassPat: "eighths", groove: "punk", seed: 2201},
		{name: "Ska de la rampa", bpm: 160, meter: 4, tonic: "Bb", mode: "major", progA: "1 6 2 5", progB: "4 5 1 6",
			lead: "brass", lead2: "sax", busy: 1, comp: "guitar", compPat: "offbeat", bass: "ebass", bassPat: "walk", groove: "skank", seed: 2202},
		{name: "Surf punk del grind", bpm: 168, meter: 4, tonic: "A", mode: "minor", progA: "1 7 6 5", progB: "4 5 1 1",
			lead: "guitar", busy: 2, comp: "dist", compPat: "power", bass: "ebass", bassPat: "gallop", groove: "rock8", seed: 2203},
	},
	// CEMENTERIO (grave)
	"grave": {
		{name: "Tocata del panteón", bpm: 104, meter: 4, tonic: "D", mode: "harm", progA: "1 5 1 5", progB: "4 1 5 1",
			lead: "organ", busy: 2, pad: "choir", bass: "organ", bassPat: "root", groove: "organ", fx: "B", seed: 2301},
		{name: "Metal de las criptas", bpm: 160, meter: 4, tonic: "E", mode: "phryg", progA: "1 2 1 7", progB: "6 3 2 1",
			lead: "saw", lead2: "organ", busy: 1, comp: "dist", compPat: "chug", bass: "ebass", bassPat: "gallop", groove: "blast", fx: "B", seed: 2302},
		{name: "Vals macabro de los huesos", bpm: 150, meter: 3, tonic: "G", mode: "harm", progA: "1 4 5 1", progB: "6 4 5 5",
			lead: "marimba", lead2: "strings", busy: 2, comp: "pizz", compPat: "oompah", pad: "choir", bass: "tuba", bassPat: "oompah", groove: "waltz", fx: "B", seed: 2303},
	},
	// GUADALAJARA (guadalajara)
	"guadalajara": {
		{name: "Dulzaina y tamboril", bpm: 120, meter: 4, tonic: "Bb", mode: "major", progA: "1 5 5 1", progB: "4 1 5 1",
			lead: "clarinet", busy: 2, comp: "brass", compPat: "oompah", bass: "tuba", bassPat: "oompah", groove: "march", seed: 2401},
		{name: "Jota de la Alcarria", bpm: 192, meter: 3, tonic: "A", mode: "major", progA: "1 5 5 1", progB: "4 1 5 1",
			lead: "mandolin", busy: 2, comp: "guitar", compPat: "strum", bass: "pizz", bassPat: "oompah", groove: "jota", seed: 2402},
		{name: "Pasacalles con miel", bpm: 116, meter: 4, tonic: "Eb", mode: "major", progA: "1 4 5 1", progB: "6 2 5 1",
			lead: "brass", lead2: "flute", busy: 1, comp: "guitar", compPat: "oompah", bass: "tuba", bassPat: "oompah", groove: "polka", seed: 2403},
	},
	// CIRCUITO DE NASHCAR (circuit)
	"circuit": {
		{name: "Rock sureño de boxes", bpm: 132, meter: 4, tonic: "E", mode: "mixo", progA: "1 7 4 1", progB: "4 7 1 5",
			lead: "slide", busy: 1, comp: "dist", compPat: "power", bass: "ebass", bassPat: "boogie", groove: "rock8", fx: "E", seed: 2501},
		{name: "Bluegrass a fondo", bpm: 150, meter: 4, tonic: "G", mode: "major", progA: "1 4 1 5", progB: "4 1 5 1",
			lead: "banjo", lead2: "fiddle", busy: 2, comp: "guitar", compPat: "oompah", bass: "pizz", bassPat: "oompah", groove: "backbeat", seed: 2502},
		{name: "Country-rock de la bandera a cuadros", bpm: 140, meter: 4, tonic: "A", mode: "mixo", progA: "1 1 4 1", progB: "5 4 1 5",
			lead: "dist", busy: 1, comp: "guitar", compPat: "strum", bass: "ebass", bassPat: "eighths", groove: "backbeat", fx: "E", seed: 2503},
	},
	// ESTACIÓN DE ESQUÍ (snow)
	"snow": {
		{name: "Pop alpino", bpm: 124, meter: 4, tonic: "D", mode: "major", progA: "1 4 5 1", progB: "4 1 5 1",
			lead: "accordion", lead2: "flute", busy: 2, comp: "guitar", compPat: "oompah", bass: "tuba", bassPat: "oompah", groove: "polka", seed: 2601},
		{name: "Après-ski schlager", bpm: 132, meter: 4, tonic: "G", mode: "major", progA: "1 6 4 5", progB: "4 5 3 6",
			lead: "saw", busy: 1, comp: "accordion", compPat: "offbeat", bass: "synbass", bassPat: "octave", groove: "four", seed: 2602},
		{name: "Vals del trineo", bpm: 168, meter: 3, tonic: "F", mode: "major", progA: "1 4 5 1", progB: "6 2 5 1",
			lead: "celesta", lead2: "strings", busy: 1, comp: "harp", compPat: "arp8", bass: "pizz", bassPat: "oompah", groove: "sleigh", seed: 2603},
	},
	// ROOFTOP PARTY (roof)
	"roof": {
		{name: "Lo-fi de la tumbona", bpm: 80, meter: 4, tonic: "F", mode: "major", progA: "2 5 1 6", progB: "4 3 2 5",
			lead: "box", busy: 1, comp: "epiano", compPat: "halves", bass: "sub", bassPat: "root", groove: "boombap", swing: 2, seed: 2701},
		{name: "Deep house al atardecer", bpm: 120, meter: 4, tonic: "Ab", mode: "minor", progA: "1 4 7 3", progB: "6 7 4 5",
			lead: "epiano", busy: 1, comp: "piano", compPat: "stabs", pad: "softpad", bass: "sub", bassPat: "sync", groove: "four", seed: 2702},
		{name: "Trap de la piscina", bpm: 140, meter: 4, tonic: "C#", mode: "minor", progA: "1 6 4 5", progB: "1 6 7 5",
			lead: "celesta", busy: 2, pad: "pad", bass: "sub", bassPat: "halves", groove: "halftime", seed: 2703},
	},
	// LAS VEGAS (casino)
	"casino": {
		{name: "Big band del Strip", bpm: 168, meter: 4, tonic: "Bb", mode: "major", progA: "1 6 2 5", progB: "3 6 2 5",
			lead: "brass", lead2: "sax", busy: 1, comp: "piano", compPat: "comp", bass: "pizz", bassPat: "walk", groove: "swing", swing: 1, fx: "D", seed: 2801},
		{name: "Crooner del salón", bpm: 92, meter: 4, tonic: "Eb", mode: "major", progA: "1 6 2 5", progB: "4 5 3 6",
			lead: "clarinet", busy: 0, comp: "epiano", compPat: "comp", pad: "strings", bass: "pizz", bassPat: "walk", groove: "swing", swing: 1, seed: 2802},
		{name: "Mambo de las tragaperras", bpm: 184, meter: 4, tonic: "C", mode: "harm", progA: "1 4 5 1", progB: "6 4 5 1",
			lead: "sax", lead2: "brass", busy: 2, comp: "piano", compPat: "montuno", bass: "ebass", bassPat: "tumbao", groove: "latin", fx: "D", seed: 2803},
	},
	// AUTOPISTA (highway)
	"highway": {
		{name: "Rock de la autopista", bpm: 128, meter: 4, tonic: "A", mode: "major", progA: "1 5 6 4", progB: "4 5 1 5",
			lead: "saw", lead2: "dist", busy: 1, comp: "dist", compPat: "power", bass: "ebass", bassPat: "eighths", groove: "rock8", fx: "A", seed: 2901},
		{name: "Country del camionero", bpm: 124, meter: 4, tonic: "E", mode: "mixo", progA: "1 1 4 1", progB: "5 4 1 5",
			lead: "fiddle", lead2: "sax", busy: 1, comp: "guitar", compPat: "strum", bass: "ebass", bassPat: "oompah", groove: "backbeat", fx: "A", seed: 2902},
		{name: "Synth de carretera", bpm: 118, meter: 4, tonic: "D", mode: "minor", progA: "1 6 3 7", progB: "4 6 7 5",
			lead: "square", lead2: "saw", busy: 1, comp: "saw", compPat: "arp16", pad: "pad", bass: "synbass", bassPat: "octave", groove: "drive", seed: 2903},
	},
	// ITALIA (italy)
	"italy": {
		{name: "Tarantela de la trattoria", bpm: 396, meter: 6, tonic: "D", mode: "harm", progA: "1 5 5 1", progB: "4 1 5 1",
			lead: "mandolin", lead2: "accordion", busy: 2, comp: "guitar", compPat: "oompah", bass: "pizz", bassPat: "oompah", groove: "tarantella", seed: 3001},
		{name: "Ópera bufa de la pasta", bpm: 132, meter: 4, tonic: "F", mode: "major", progA: "1 4 5 1", progB: "2 5 3 6",
			lead: "strings", lead2: "horn", busy: 1, comp: "piano", compPat: "oompah", bass: "pizz", bassPat: "oompah", groove: "organ", seed: 3002},
		{name: "Serenata napolitana", bpm: 96, meter: 4, tonic: "G", mode: "major", progA: "1 4 1 5", progB: "4 1 5 1",
			lead: "fiddle", busy: 0, comp: "mandolin", compPat: "trem", bass: "pizz", bassPat: "halves", groove: "bossa", seed: 3003},
	},
	// ESTACIÓN DE TREN (train)
	"train": {
		{name: "Breakbeat del andén", bpm: 172, meter: 4, tonic: "C", mode: "minor", progA: "1 6 7 5", progB: "4 5 6 7",
			lead: "saw", busy: 1, comp: "piano", compPat: "stabs", bass: "sub", bassPat: "sync", groove: "breaks", fx: "W", seed: 3101},
		{name: "Boogie-woogie de vapor", bpm: 160, meter: 4, tonic: "G", mode: "mixo", progA: "1 1 4 1", progB: "5 4 1 5",
			lead: "piano", busy: 2, bass: "ebass", bassPat: "boogie", groove: "shuffle", fx: "W", seed: 3102},
		{name: "Swing del coche cama", bpm: 176, meter: 4, tonic: "D", mode: "major", progA: "1 6 2 5", progB: "3 6 2 5",
			lead: "clarinet", lead2: "brass", busy: 1, comp: "guitar", compPat: "pompe", bass: "pizz", bassPat: "walk", groove: "swing", swing: 1, fx: "W", seed: 3103},
	},
	// OKTOBERFEZT (cake)
	"cake": {
		{name: "Polka de la carpa", bpm: 132, meter: 4, tonic: "Bb", mode: "major", progA: "1 5 5 1", progB: "4 1 5 1",
			lead: "clarinet", lead2: "brass", busy: 2, comp: "accordion", compPat: "oompah", bass: "tuba", bassPat: "oompah", groove: "polka", seed: 3201},
		{name: "Ländler de las jarras", bpm: 156, meter: 3, tonic: "F", mode: "major", progA: "1 5 5 1", progB: "1 4 5 1",
			lead: "accordion", busy: 1, comp: "guitar", compPat: "oompah", bass: "tuba", bassPat: "oompah", groove: "waltz", seed: 3202},
		{name: "Marcha del brindis", bpm: 108, meter: 4, tonic: "Eb", mode: "major", progA: "1 4 5 1", progB: "6 2 5 1",
			lead: "brass", lead2: "horn", busy: 1, comp: "accordion", compPat: "offbeat", bass: "tuba", bassPat: "oompah", groove: "march", fx: "O", seed: 3203},
	},
	// PISTA DE HOCKEY (hockey)
	"hockey": {
		{name: "Órgano de la carga", bpm: 132, meter: 4, tonic: "C", mode: "major", progA: "1 4 5 1", progB: "1 6 4 5",
			lead: "organ", busy: 2, bass: "ebass", bassPat: "eighths", groove: "stomp", fx: "A", seed: 3301},
		{name: "Rock de la prórroga", bpm: 140, meter: 4, tonic: "D", mode: "major", progA: "1 4 5 4", progB: "6 4 1 5",
			lead: "dist", busy: 1, comp: "dist", compPat: "power", bass: "ebass", bassPat: "eighths", groove: "rock8", fx: "A", seed: 3302},
		{name: "Hard rock de la pulidora", bpm: 152, meter: 4, tonic: "E", mode: "minor", progA: "1 6 7 1", progB: "4 6 7 5",
			lead: "saw", lead2: "organ", busy: 1, comp: "dist", compPat: "chug", bass: "ebass", bassPat: "gallop", groove: "backbeat", fx: "O", seed: 3303},
	},
	// DISCO SETENTERA (disco70)
	"disco70": {
		{name: "Fiebre de los 70", bpm: 118, meter: 4, tonic: "A", mode: "dorian", progA: "1 4 1 4", progB: "7 4 1 5",
			lead: "strings", lead2: "brass", busy: 1, comp: "guitar", compPat: "offbeat", bass: "ebass", bassPat: "octave", groove: "disco", seed: 3401},
		{name: "Funk de pata de elefante", bpm: 104, meter: 4, tonic: "E", mode: "dorian", progA: "1 4 1 4", progB: "2 5 7 4",
			lead: "sax", busy: 1, comp: "guitar", compPat: "stabs", bass: "synbass", bassPat: "sync", groove: "funk", seed: 3402},
		{name: "Soul de Filadelfia", bpm: 112, meter: 4, tonic: "F", mode: "major", progA: "2 5 1 6", progB: "4 5 3 6",
			lead: "brass", lead2: "strings", busy: 1, comp: "epiano", compPat: "halves", bass: "ebass", bassPat: "octave", groove: "disco", seed: 3403},
	},
	// BARCO PIRATA (pirate)
	"pirate": {
		{name: "Saloma del cabrestante", bpm: 288, meter: 6, tonic: "D", mode: "minor", progA: "1 7 1 5", progB: "3 7 1 5",
			lead: "accordion", lead2: "fiddle", busy: 1, comp: "guitar", compPat: "strum", bass: "pizz", bassPat: "jig", groove: "sixeight", fx: "H", seed: 3501},
		{name: "Jiga del contramaestre", bpm: 372, meter: 6, tonic: "G", mode: "major", progA: "1 4 5 1", progB: "1 6 4 5",
			lead: "fiddle", lead2: "flute", busy: 2, comp: "guitar", compPat: "oompah", bass: "pizz", bassPat: "jig", groove: "jig", seed: 3502},
		{name: "¡Al abordaje!", bpm: 140, meter: 4, tonic: "C", mode: "harm", progA: "1 4 6 5", progB: "6 4 5 5",
			lead: "brass", lead2: "choir", busy: 1, comp: "strings", compPat: "arp16", bass: "ebass", bassPat: "gallop", groove: "epic", seed: 3503},
	},
	// ESTACIÓN ESPACIAL (station)
	"station": {
		{name: "Synth cósmico", bpm: 100, meter: 4, tonic: "D", mode: "lyd", progA: "1 2 1 2", progB: "3 2 7 1",
			lead: "celesta", lead2: "choir", busy: 1, comp: "saw", compPat: "arp16", pad: "pad", bass: "synbass", bassPat: "root", groove: "spacey", fx: "U", seed: 3601},
		{name: "Space disco", bpm: 122, meter: 4, tonic: "F", mode: "minor", progA: "1 4 7 3", progB: "6 7 1 5",
			lead: "saw", busy: 1, comp: "square", compPat: "offbeat", bass: "synbass", bassPat: "octave", groove: "disco", fx: "U", seed: 3602},
		{name: "Lounge del platillo volante", bpm: 108, meter: 4, tonic: "A", mode: "harm", progA: "1 6 4 5", progB: "4 1 6 5",
			lead: "theremin", lead2: "celesta", busy: 0, comp: "epiano", compPat: "comp", bass: "pizz", bassPat: "walk", groove: "swing", swing: 1, fx: "U", seed: 3603},
	},
	// ISLA NUBLADA (the secret island; no icon: musicIconOf)
	"jurassic": {
		// the first one is replaced by the old island score with a choir, tribal drums, birds and roars (themesongs_isla.go)
		{name: "La isla (asombro y peligro)", bpm: 72, meter: 4, tonic: "D", mode: "major", progA: "6 4 1 5", progB: "6 6 4 5",
			motif: islaMotif, lead: "horn", busy: 0, pad: "strings", bass: "ebass", bassPat: "halves", groove: "epic", seed: 3701},
		{name: "Selva (tambores, flauta y coro)", bpm: 96, meter: 4, tonic: "D", mode: "major", progA: "6 4 1 5", progB: "6 6 4 5",
			motif: islaMotif, lead: "flute", lead2: "choir", busy: 1, comp: "marimba", compPat: "arp8", pad: "strings", bass: "pizz", bassPat: "halves",
			groove: "tribal", fx: "YR", fxBars: []int{1, 9}, wet: 0.2, seed: 3702},
		{name: "Estampida (6/8)", bpm: 396, meter: 6, tonic: "B", mode: "minor", progA: "1 6 3 7", progB: "1 1 6 5",
			motif: islaMotif68, lead: "horn", lead2: "brass", busy: 1, comp: "strings", compPat: "arp16", pad: "choir", bass: "ebass", bassPat: "gallop",
			groove: "epic", fx: "R", fxBars: []int{8}, wet: 0.16, seed: 3703},
	},
}
