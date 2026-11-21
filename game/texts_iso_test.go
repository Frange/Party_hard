package game

// Los tests nunca leen assets/text del usuario: frases de fábrica (o una carpeta temporal que ellos mismos crean).
func init() { textDirOverride = "-" }
