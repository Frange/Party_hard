package game

// the 12x12 picture of EL INFIERNO in the party list: a horned devil head over lava
func init() {
	pixIcons["hell"] = pixIcon{[12]string{
		"nnnnnnnnnnnn",
		"nbbnnnnnnbbn",
		"nbrbnnnnbrbn",
		"nnrrrrrrrrnn",
		"nnrrrrrrrrnn",
		"nnryyrryyrnn",
		"nnrrrrrrrrnn",
		"nnrkwkwkwrnn",
		"nnnrrkkrrnnn",
		"nnnnrddrnnnn",
		"oOoOoOoOoOoO",
		"OoOoOoOoOoOo",
	}, map[byte]uint32{'n': 0x1a0608, 'b': 0xe8dcb4, 'r': 0xc8281c, 'y': 0xfff060, 'k': 0x2a0608, 'w': 0xf8f2e0, 'd': 0x560c0e, 'o': 0xff8a1c, 'O': 0xc02a10}}
}
