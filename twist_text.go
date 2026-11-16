package main

// twistTexts: the lines of the level twists (twist*.go), ES -> EN. Merged into langDataEN without overwriting.
var twistTexts = map[string]string{
	"¡Gravedad cero!":                 "Zero gravity!",
	"Vuelve la gravedad.":             "Gravity is back.",
	"¡Sube la marea!":                 "The tide is coming in!",
	"El mar se ha llevado un cuerpo.": "The sea took a body away.",
	"¡Mar picado! El barco se mece.":  "Rough sea! The ship is rocking.",
}

func init() {
	for k, v := range twistTexts {
		if _, ok := langDataEN[k]; !ok {
			langDataEN[k] = v
		}
	}
}
