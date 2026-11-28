package game

import (
	"hash/fnv"
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
)

// ---------------------------------------------------------------------------
// v1.5.0: one pixel-art icon (24x24, no antialias) per trophy, procedural and SPECIFIC: every trophy is a small
// funny scene built from a library of motifs (trophyMotifs, ascii art with a fixed palette) laid on a tile coloured
// by category, with a dark outline drawn around the whole scene. "Do it N times" series share the frame colour
// (bronze, silver, gold, diamond) and carry their number in a corner badge. A trophy not won yet is the grey
// silhouette of its scene with a small padlock; a secret one not won is a "?" (all the same). The trophies screen
// draws it at x2, the detail window at x8.
// ---------------------------------------------------------------------------

const trophyIconSize = 24

// palette of the motifs ('.' = empty)
var trophyInk = map[byte]uint32{
	'k': 0x1a1420, 'x': 0x0e0e14, 'w': 0xf4f0f0, 'l': 0xc8ccd8, 'e': 0x8a90a0, 'E': 0x4a4e5a,
	'r': 0xe03a3a, 'R': 0x8a1a20, 'o': 0xf08a20, 'y': 0xf4d040, 'Y': 0xb08a20, 'g': 0x50c050,
	'G': 0x2a7a30, 'b': 0x4a7af0, 'B': 0x1a2a6a, 'c': 0x60d0f0, 'p': 0xf090c0, 'P': 0x9050d0,
	's': 0xf0c090, 'S': 0xc08860, 'n': 0x9a6030, 'N': 0x5a3418, 'm': 0x8ac070, 'v': 0x6a3aa0,
}

// trophyMotifs: the library (rows may have different lengths)
var trophyMotifs = map[string][]string{
	// --- weapons and crime ---
	"knife": {
		"..........ww",
		".........wlw",
		"........wle.",
		".......wle..",
		"......wle...",
		".....wle....",
		"....rle.....",
		"..YYrr......",
		"...YY.......",
		"..nNY.......",
		".nN.........",
		"nN..........",
	},
	"knifedown": {
		".N.",
		".n.",
		".n.",
		"YYY",
		".w.",
		".w.",
		".l.",
	},
	"cleaver": {
		"eeeeeeeee......",
		"elllllllennnnnn",
		"elkllllllnNnNnn",
		"ellllllllnnnnnn",
		"ellllllle......",
		"wwwwwwwrw......",
		".r...r.........",
		".....r.........",
	},
	"ham": {
		"..pppp...",
		".prrrrp..",
		"prrRrrrp.",
		"prrrrRrp.",
		".prrrrp..",
		"..ppppww.",
		"......ww.",
		".....w.w.",
	},
	"drop":  {".r.", "rrr", "rrr", ".r."},
	"gdrop": {".m.", "mmm", "mmm", ".m."},
	"cdrop": {".c.", "ccc", "ccc", ".c."},
	"scythe": {
		"lllllll....",
		"..lllllll..",
		"......llln.",
		"........nn.",
		".........n.",
		".........n.",
		".........n.",
		".........n.",
		".........n.",
		".........n.",
		".........n.",
		".........n.",
		".........n.",
		".........n.",
	},
	"reaper": {
		"....vvvv....",
		"...vvvvvv...",
		"..vvxxxxvv..",
		"..vxrxxrxv..",
		"..vxxxxxxv..",
		"..vvxwwxvv..",
		".vvvvvvvvvv.",
		".vvvvvvvvvvv",
		"vvvvvvvvvvvv",
		"vvvPvvvvPvvv",
		"vvvvvvvvvvvv",
		"vv.vvv.vvv.v",
	},
	"bomb": {
		"........o.o",
		".......o.y.",
		"......nn.o.",
		".....n.....",
		"..xxxxx....",
		".xxxxxxx...",
		"xxwxxxxxx..",
		"xwxxxxxxx..",
		"xxxxxxxxx..",
		"xxxxxxxxx..",
		".xxxxxxx...",
		"..xxxxx....",
	},
	"mine": {
		"....rr....",
		"...rwwr...",
		"..EEEEEE..",
		".EeeeeeeE.",
		"EeeEeeEeeE",
		"EEEEEEEEEE",
	},
	"chain": {
		".ll...ll...ll.",
		"l..l.l..l.l..l",
		"l..lel..lel..l",
		".ll...ll...ll.",
	},
	"cuffs": {
		".lll...lll.",
		"l...l.l...l",
		"l...lll...l",
		"l...l.l...l",
		".lll...lll.",
	},
	"poison": {
		"...nn....",
		"...ll....",
		"...ll....",
		"..gmmg...",
		".gmmmmg..",
		"gmwwwmmg.",
		"gmwkwmmg.",
		"gmwwwmmg.",
		"gmmkmmmg.",
		".gmmmmg..",
		"..gggg...",
	},
	"spray": {
		"..ll.cc.",
		"..ll..c.",
		".llll.c.",
		".yyyy...",
		".yyyy...",
		".ywwy...",
		".ywky...",
		".ywwy...",
		".yyyy...",
		".yyyy...",
		".YYYY...",
	},
	"swatter": {
		"rrrrr.",
		"rkrkr.",
		"rrrrr.",
		"rkrkr.",
		"rrrrr.",
		"..n...",
		"..n...",
		"..n...",
		"..n...",
	},
	"bug": {
		"m...m",
		".mmm.",
		"mrmrm",
		".mmm.",
		"m.m.m",
	},
	"scissors": {
		"l.....l",
		".l...l.",
		"..l.l..",
		"...l...",
		"..r.r..",
		".r...r.",
		"r.r.r.r",
		".r...r.",
	},
	"phone": {
		".rrrrrrrrr.",
		"rrrrrrrrrrr",
		"rr.......rr",
		"...rrrrr...",
		"..rrwwwrr..",
		".rrwkwkwrr.",
		".rrwwwwwrr.",
		".rrrrrrrrr.",
	},
	"cord": {
		"r.r.r.",
		".r.r.r",
	},
	"wrench": {
		"..l.l",
		"..lll",
		".lll.",
		"lll..",
		"ll...",
	},
	"bandage": {"pwp", "wpw", "pwp"},
	"fist": {
		".ssssss.",
		"sSsSsSss",
		"ssssssss",
		"sSsSsSss",
		"ssssssss",
		".sssssss",
		"..ssssss",
		"..bbbbbb",
		"..bbbbbb",
	},
	// --- faces and people ---
	"face": {
		"..ssssss..",
		".ssssssss.",
		"ssssssssss",
		"ssksssskss",
		"ssksssskss",
		"ssssssssss",
		"sSssssssSs",
		"sssrrrrsss",
		".ssssssss.",
		"..ssssss..",
	},
	"zombie": {
		"..mmmmmm..",
		".mmmmmmmm.",
		"mmmmmmmmmm",
		"mmwmmmmwmm",
		"mmrmmmmkmm",
		"mmmmmmmmmm",
		"mGmmmmmmGm",
		"mmmkwkwmmm",
		".mmmmmmmm.",
		"..mmmmmm..",
	},
	"skull": {
		"..wwwwwwww..",
		".wwwwwwwwww.",
		"wwwwwwwwwwww",
		"wwkkkwwkkkww",
		"wwkkkwwkkkww",
		"wwwwwkkwwwww",
		".wwwwwwwwww.",
		"..wkwkwkww..",
		"..wwwwwwww..",
	},
	"skullxs": {
		".www.",
		"wkwkw",
		"wwwww",
		".kwk.",
	},
	"hockey": {
		"..wwwwww..",
		".wwrwwrww.",
		"wwwwwwwwww",
		"wxxwwwxxww",
		"wxxwwwxxww",
		"wwwkwwkwww",
		"wwkwwkwwkw",
		".wwwkwwww.",
		"..wwwwww..",
	},
	"xeyes": {
		"k.k...k.k",
		".k.....k.",
		"k.k...k.k",
	},
	"tophat": {
		"..xxxxxx..",
		"..xxxxxx..",
		"..xxxxxx..",
		"..xxxxxx..",
		"..rrrrrr..",
		"xxxxxxxxxx",
	},
	"partyhat": {
		"...y...",
		"...r...",
		"..ryr..",
		"..yry..",
		".ryryr.",
		".yryry.",
		"rrrrrrr",
	},
	"bowtie": {"rr..rr", "rrrrrr", "rr..rr"},
	"shades": {
		"xxxxxxxxxx",
		"xxxx..xxxx",
		".xx....xx.",
	},
	"moustache": {
		".eeeeee.",
		"eee..eee",
		"e......e",
	},
	"bmoustache": {
		".NNNNNN.",
		"NNN..NNN",
		"N......N",
	},
	"eyepatch": {
		"xxxxxxxxxx",
		".xxx......",
		".xxx......",
	},
	"halo": {".yyyyyy.", "y......y", ".yyyyyy."},
	"crown": {
		"y...y...y",
		"yy.yyy.yy",
		"yyyyyyyyy",
		"yryybyyry",
		"yyyyyyyyy",
	},
	"crownxs": {"y.y.y", "yyyyy", "yyryy"},
	"copcap": {
		"..BBBBBBBB..",
		".BBBBBBBBBB.",
		"BBBBByyBBBBB",
		"BBBBByyBBBBB",
		"xxxxxxxxxxxx",
		"..xxxxxxxx..",
	},
	"guardcap": {
		"..EEEEEE..",
		".EEEEEEEE.",
		"EEEEyyEEEE",
		"xxxxxxxxxx",
		"..xxxxxx..",
	},
	"fbi": { // a man in black: hair, shades, tie
		"..xxxxxx..",
		".xxxxxxxx.",
		"xsssssssxx",
		"ssssssssss",
		"xxxxxxxxxx",
		"xxxxssxxxx",
		"ssssssssss",
		"sssskkssss",
		".ssssssss.",
		"..ssssss..",
		"xxxxwwxxxx",
		"xxxxwrxxxx",
		"xxxxxrxxxx",
	},
	"soldier": {
		"...GGGGGG...",
		"..GGGGGNGG..",
		".GGNGGGGGGG.",
		"GGGGGGGGGGGG",
		"..ssssssss..",
		"..skssssks..",
		"..ssssssss..",
		"..GsGsGsGs..",
		"..ssskksss..",
		"...ssssss...",
		"..GGGGGGGG..",
	},
	"swat": {
		"..xxxxxxxx..",
		".xxxxxxxxxx.",
		"xxxxxxxxxxxx",
		"xxcccccccxxx",
		"xxcwcccccxxx",
		"xxxxxxxxxxxx",
		"xxEEEEEEEExx",
		".xEkEkEkEEx.",
		"..xxxxxxxx..",
		"..wwwwwww...",
	},
	"ranger": {
		"...rrrrrr...",
		"..rrrrrrrr..",
		".rrrwwwwrrr.",
		".rrxxxxxxrr.",
		".rxxxxxxxxr.",
		".rrrxxxxrrr.",
		".rrrrxxrrrr.",
		"..rrrrrrrr..",
		"..wwwwwwww..",
		".rrrrwwrrrr.",
	},
	"oldface": {
		"..llllll..",
		".lssssssl.",
		"lssssssssl",
		"ssksssskss",
		"ssssssssss",
		"sSssssssSs",
		"ssssssssss",
		".ssssssss.",
		"..ssssss..",
	},
	"ghost": {
		"..wwwww..",
		".wwwwwww.",
		"wwwwwwwww",
		"wwxwwwxww",
		"wwxwwwxww",
		"wwwwwwwww",
		"wwwwkwwww",
		"wwwwwwwww",
		"wwwwwwwww",
		"w.ww.ww.w",
	},
	"nosign": {
		"...rrrrrr...",
		".rrr....rrr.",
		".rrr.....rr.",
		"rr.rr.....rr",
		"rr..rr....rr",
		"rr...rr...rr",
		"rr....rr..rr",
		"rr.....rr.rr",
		".rr.....rrr.",
		".rrr....rrr.",
		"...rrrrrr...",
	},
	"body": { // somebody lying on the floor, x eyes
		"..ssss..........",
		".sksks..........",
		".ssksssbbbbbbbb..",
		".skssksbbbbbbbbll",
		"..ssss.bbbbbbbbll",
		"........BBBBBBBB.",
	},
	// --- party, dance, music ---
	"cake": {
		"..y...y...y...",
		"..w...w...w...",
		"..w...w...w...",
		"pppppppppppppp",
		"pwwpwwwpwwwpwp",
		"wwwwwwwwwwwwww",
		"nnnnnnnnnnnnnn",
		"rrrrrrrrrrrrrr",
		"nnnnnnnnnnnnnn",
		"NNNNNNNNNNNNNN",
	},
	"confetti": {
		"r.....b......y",
		"...y......g...",
		".........p....",
		"g......r......",
		"....b.......r.",
		"..............",
		".p..........g.",
	},
	"bottle": {
		"..nn..",
		"......",
		"..ww..",
		".wwww.",
		"..GG..",
		"..GG..",
		"..GG..",
		".GGGG.",
		"GGyyGG",
		"GGyyGG",
		"GGGGGG",
		"GGGGGG",
		".GGGG.",
	},
	"glass": {
		"l....l",
		"lyyyyl",
		"lywyyl",
		".lyyl.",
		"..ll..",
		"..ll..",
		".llll.",
	},
	"cup": {
		"..yyyyyyyyyy..",
		"yyyyyyyyyyyyyy",
		"y.yyyyyyyyyy.y",
		"y.yywyyyyyyy.y",
		"y.yywyyyyyyy.y",
		".yyyyyyyyyyyy.",
		"..yyyyyyyyyy..",
		"....yyyyyy....",
		"......yy......",
		"......yy......",
		".....yyyy.....",
		"....YYYYYY....",
		"...YYYYYYYY...",
	},
	"medal": {
		"rr....bb",
		".rr..bb.",
		"..rrbb..",
		"..yyyy..",
		".yyyyyy.",
		"yyyYYyyy",
		"yyYyyyyy",
		"yyyyyyyy",
		".yyyyyy.",
		"..yyyy..",
	},
	"discoball": {
		"....ll....",
		"..wclwcl..",
		".lwclwclw.",
		"wclwclwclw",
		"lwclwclwcl",
		"clwclwclwc",
		"wclwclwclw",
		".clwclwcl.",
		"..lwclwc..",
		"....cl....",
	},
	"note": {
		"...yyyy",
		"...y..y",
		"...y..y",
		".yyy.yy",
		"yyyyyyy",
		".yy....",
	},
	"sneaker": {
		"..wwww......",
		"..wrrw......",
		"..wrrrw.....",
		".wrrrrrww...",
		"wrrrrrrrrww.",
		"wwwwwwwwwwww",
		"llllllllllll",
	},
	"wing": {
		"..wwww",
		".wwlww",
		"wwlww.",
		"wlww..",
	},
	"vinyl": {
		"...xxxxxx...",
		".xxxxxxxxxx.",
		".xxEEEEEExx.",
		"xxEyyyyyyExx",
		"xxEyyrryyExx",
		"xxEyyrryyExx",
		"xxEyyyyyyExx",
		".xxEEEEEExx.",
		".xxxxxxxxxx.",
		"...xxxxxx...",
	},
	"moon": {
		"...yyyy..",
		".yyyy....",
		"yyyy.....",
		"yyy......",
		"yyy......",
		"yyyy.....",
		".yyyy....",
		"...yyyy..",
	},
	"star": {
		"...y...",
		"..yyy..",
		"yyyyyyy",
		".yyyyy.",
		"..yyy..",
		".yy.yy.",
	},
	"starxs":  {".y.", "yyy", ".y."},
	"sparkle": {".w.", "www", ".w."},
	"zzz": {
		"wwww...",
		"..w....",
		".w.....",
		"wwww.ww",
		"......w",
		".....ww",
	},
	"popcorn": {
		".wyw.wy.",
		"wywwywyw",
		"rwrwrwrw",
		"rwrwrwrw",
		".rwrwrw.",
		".rwrwrw.",
		"..rwrw..",
	},
	"eye": {
		"..wwwww..",
		".wwbbbww.",
		"wwbbxbbww",
		".wwbbbww.",
		"..wwwww..",
	},
	// --- police and vehicles ---
	"patrol": {
		".....rb.........",
		"....wwwwwww.....",
		"...wcccwcccw....",
		"BBBBBBBBBBBBBBBB",
		"BwwwwwwwwwwwwwyB",
		"BBBBBBBBBBBBBBBB",
		".xxx.......xxx..",
		".xex.......xex..",
	},
	"heli": {
		"llllllllllllll.....",
		"......l............",
		"....BBBBBB.........",
		"...BcccBBBBBBBBBBB.",
		"..BccccBBBB....BBB.",
		"..BBBBBBBB.........",
		"...BBBBBB..........",
		"..l....l...........",
		".llllllllll........",
	},
	"ambulance": {
		"....r...........",
		"wwwwwwwwwww.....",
		"wwwwrwwwwwwcc...",
		"wwwrrrwwwwwccc..",
		"wwwwrwwwwwwwwww.",
		"rrrrrrrrrrrrrrrr",
		"wwwwwwwwwwwwwwww",
		".xxx.......xxx..",
		".xex.......xex..",
	},
	"ufo": {
		"....cccc....",
		"...cwccccc..",
		"..llllllll..",
		"llllllllllll",
		"lylylylylyly",
		".llllllllll.",
		"...yyyyyy...",
	},
	"beam": {
		"...yyyyyy...",
		"..yywyyyyy..",
		"..yyyyywyy..",
		".yywyyyyyyy.",
	},
	"cow": {
		"ww........",
		".wwwwwwww.",
		"wxwwxxwwkw",
		"wwxxwwwwww",
		"wwwwwwxxpp",
		".w.w..w.w.",
	},
	"trex": {
		"...gggggggg.",
		"..ggggggggggg",
		"..ggwkgggggggg",
		"..gggggggggggg",
		"..ggggggwwwwww",
		"..gggggg......",
		"..gggggwwwwww.",
		"..ggggggggggg.",
		".gggggggg.....",
		"ggggggggg.....",
		"gGgGgggg......",
	},
	// --- animals ---
	"pig": {
		".pp.....pp.",
		"ppppppppppp",
		"ppkppppkppp",
		"ppppRRRpppp",
		"pppRkRkRppp",
		"ppppRRRpppp",
		".ppppppppp.",
		"..ppppppp..",
	},
	"cat": {
		"x.......x",
		"xx.....xx",
		"xxxxxxxxx",
		"xyxxxxxyx",
		"xyxxxxxyx",
		"xxxxpxxxx",
		"exxxxxxxe",
		".xxxxxxx.",
	},
	"dog": {
		"nn......nn",
		"nNnnnnnnNn",
		"nNnnnnnnNn",
		".nnknnknn.",
		".nnnnnnnn.",
		".nnwxxwnn.",
		"..nwwwwn..",
		"...wppw...",
	},
	"cone": {
		"w..........w",
		"ww........ww",
		".ww......ww.",
		"..ww....ww..",
		"...wwwwww...",
	},
	"bone": {"w...w", ".www.", "w...w"},
	"duck": {
		"..yyy....",
		".yykyo...",
		".yyyyoo..",
		"..yyy....",
		"yyyyyyy..",
		"yyyyyyyy.",
		".yyyyyy..",
	},
	"target": {
		"...rrrrr...",
		".rr..r..rr.",
		".r...r...r.",
		"r....r....r",
		"rrrrr.rrrrr",
		"r....r....r",
		".r...r...r.",
		".rr..r..rr.",
		"...rrrrr...",
	},
	"moose": {
		"N.N......N.N",
		"NNN......NNN",
		".NNN....NNN.",
		"...nnnnnn...",
		"..nnknnknn..",
		"...nnnnnn...",
		"...nnnnnn...",
		"...nNnnNn...",
		"....nnnn....",
	},
	"plaque": {
		"..nnnnnnnn..",
		".nNNNNNNNNn.",
		"nNNNNNNNNNNn",
		".nNNNNNNNNn.",
		"..nnnnnnnn..",
	},
	"safarihat": {
		"...yyyyyy...",
		"..yyyyyyyy..",
		"..NNNNNNNN..",
		"yyyyyyyyyyyy",
	},
	"paw": {
		"n.n.n",
		".....",
		".nnn.",
		"nnnnn",
		".n.n.",
	},
	"binocs": {
		"xx.xx",
		"xc.xc",
		"xxxxx",
	},
	// --- things ---
	"stopwatch": {
		"....www....",
		".....w.....",
		"..lllllll..",
		".lwwwwwwwl.",
		"lwwwwkwwwwl",
		"lwwwwkwwwwl",
		"lwwwwkkkwwl",
		"lwwwwwwwwwl",
		"lwwwwwwwwwl",
		".lwwwwwwwl.",
		"..lllllll..",
	},
	"speed": {"cccc", "....", ".ccc", "....", "cccc"},
	"snail": {
		".....nnnn.......",
		"...nnNNNNnn.....",
		"..nNnnnnnNn.....",
		"..nNnNNNnNn..s.s",
		"..nNnNnnnNn..s.s",
		"..nNnnnnNNn.sss.",
		"...nNNNNNn.ssssk",
		"ssssssssssssssss",
		".ssssssssssssss.",
	},
	"headband": {"rrrrrr"},
	"box": {
		"nnnnnnnnnnnnnn",
		"NnnnnnnnnnnnnN",
		"nnnnnnnnnnnnnn",
		"nnnxxxnnxxxnnn",
		"nnnxwxnnxwxnnn",
		"nnnnnnnnnnnnnn",
		"nnnnnnnnnnnnnn",
		"nnnnnNNNNnnnnn",
		"nnnnnnnnnnnnnn",
	},
	"piggy": {
		"......yy....",
		".pp...yy....",
		"pppppppppp..",
		"ppkppppppppp",
		"ppppppppppppRR",
		"pppppppppppRkR",
		"ppppppppppppRR",
		".pppppppppp.",
		".pp.pp.pp.pp",
	},
	"moneybag": {
		"...gggg...",
		"....gg....",
		"..gggggg..",
		".gggyyggg.",
		"gggyggggg.",
		"ggggyyggg.",
		"gggggggyg.",
		"gggyyyygg.",
		"ggggyyggg.",
		".gggggggg.",
		"..ggggggg.",
	},
	"monocle": {".yyy", "y..y", ".yyy", "...y", "...y"},
	"cart": {
		"xx..............",
		".x.............",
		"..xwwwwwwwwwwx..",
		"..xwrwbwywgwwx..",
		"..xwwwwwwwwwwx..",
		"...xxxxxxxxxx...",
		"....x......x....",
		"...xex....xex...",
	},
	"bags": {
		"..r..r....b..b.",
		".r....r..b....b",
		"pppppppp.bbbbbb",
		"pppppppp.bbbbbb",
		"ppwppwpp.bbybbb",
		"pppppppp.bbbbbb",
		"pppppppp.bbbbbb",
		"pppppppp.bbbbbb",
	},
	"pad": {
		".EEEEEEEEEEEE.",
		"EEEEEEEEEEEEEE",
		"EEwEEEEEEEErEE",
		"EwwwEEEEEEyEbE",
		"EEwEEEEEEEEgEE",
		"EEEEEEEEEEEEEE",
		"EEEE......EEEE",
		".EE........EE.",
	},
	"tomb": {
		"..llllll..",
		".llllllll.",
		"llllllllll",
		"llekeleekl",
		"llekeleell",
		"lleeleelel",
		"llllllllll",
		"llllllllll",
		"llllllllll",
		"GGGGGGGGGG",
	},
	"banana": {
		".......yN",
		"y.....yy.",
		"yy..yyy..",
		".yyyyy...",
		"..yy.yy..",
	},
	"suitcase": {
		"....nnnn....",
		"....n..n....",
		"nnnnnnnnnnnn",
		"nnrrnnnnbbnn",
		"nnrrnnnnbbnn",
		"NNNNNNNNNNNN",
		"nnnnyynnnnnn",
		"nnnnyynnggnn",
		"nnnnnnnnggnn",
		"nnnnnnnnnnnn",
	},
	"globe": {
		"...bbbbbb...",
		".bbggbbbbbb.",
		".bgggbbbggb.",
		"bbggggbbggbb",
		"bbbgggbbbgbb",
		"bbbbggbbbbbb",
		"bbbbgbbbgggb",
		"bbbbbbbbggbb",
		".bbbbbbbbbb.",
		".bbbbbbbbbb.",
		"...bbbbbb...",
	},
	"plane": {
		"....w....",
		"....ww...",
		"wwwwwwwww",
		"....ww...",
		"...w.....",
	},
	"scooter": {
		"..........xx",
		"..........x.",
		"..........x.",
		"..........x.",
		"..........x.",
		"..........x.",
		".ccccccccccx",
		"xex......xex",
		".x........x.",
	},
	"cushion": {
		"....pp....",
		"..pppppp..",
		".pppppppp.",
		"pppppppppp",
		"ppwppppppp",
		"pppppppppp",
		".pppppppp.",
		"..pppppp..",
	},
	"puff": {".l.l.", "l.l.l", ".l.l."},
	"skatehalf": {
		"rrrrrrr...",
		"rrrrrrrr..",
		".xe..xe...",
	},
	"skatehalf2": {
		"..rrrrrrr",
		".rrrrrrrr",
		"..xe..xe.",
	},
	"crack": {"y.", ".y", "y.", ".y"},
	"extinguisher": {
		"..xxx...",
		"..xxxxxx",
		".rrrr..x",
		"rrrrrr..",
		"rrrrrr..",
		"rwwwwr..",
		"rwkkwr..",
		"rwwwwr..",
		"rrrrrr..",
		"rrrrrr..",
		".rrrr...",
	},
	"flame": {
		"..o.....",
		"..oo..o.",
		".oyo.oo.",
		".oyyooy.",
		"oyyyyyyo",
		"oyywwyyo",
		".oyyyyo.",
	},
	"bulb": {
		"..eeeee..",
		".eeeeeee.",
		"eeewewe e",
		"eeeeeeeee",
		"eeeeeeeee",
		".eeeeeee.",
		"..eeeee..",
		"...lll...",
		"...EEE...",
		"...lll...",
		"....E....",
	},
	"ticket": {
		"yyyyyyyyyyyyyy",
		"yYYYYYYYYYYYyy",
		".yyrryyryyrrry",
		"yyyrryyryyryyy",
		".yyrrryryyrryy",
		"yyyyyyyyyyyyyy",
	},
	"mask": {
		".xxxxxxxxxx.",
		"xxwwxxxxwwxx",
		"xxwwxxxxwwxx",
		".xxx....xxx.",
	},
	"suit": {
		"..yyy..yyy..",
		".yyyyywyyyyy",
		"yyyyywrwyyyy",
		"yyyyyywyyyyy",
		"yyyyywrwyyyy",
		"yyYyyywyyyYy",
		"yyYyyyyyyyYy",
		"yyyyyyyyyyyy",
		"yyyyy..yyyyy",
	},
	"card": {
		"bbbbbbbbbbbbbb",
		"xxxxxxxxxxxxxx",
		"bbbbbbbbbbbbbb",
		"bbyybbbbbbbbbb",
		"bbyybbbwwwwwbb",
		"bbbbbbbbbbbbbb",
	},
	"album": {
		"..PPPPPPPPPPP",
		".PPPPPPPPPPPPw",
		"PPwwwwPwwwwPPw",
		"PPwrrwPwbbwPPw",
		"PPwwwwPwwwwPPw",
		"PPwggwPwyywPPw",
		"PPwwwwPwwwwPPw",
		"PPPPPPPPPPPPPw",
		".wwwwwwwwwwwww",
	},
	"tag": {
		"...rrrrrrrrr",
		"..rrrrrrrrrr",
		".rrwrrwwrwrr",
		"rrrrrwrrwrwr",
		".rrwrrwrrwrr",
		"..rrrrrrrrrr",
		"...rrrrrrrrr",
	},
	"notebook": {
		"lwwwwwwwwwww",
		"lwbbbbbbbbbw",
		"lwwwwwwwwwww",
		"lwbbbbbbwwww",
		"lwwwwwwwwwgw",
		"lwbbbbbwwggw",
		"lwwwwwwggwww",
		"lwbbbbwgwwww",
		"lwwwwwwwwwww",
		"llllllllllll",
	},
	"coffin": {
		".NNN.",
		"NnnnN",
		"NnwnN",
		"NwwwN",
		"NnwnN",
		"NnnnN",
		".NnN.",
	},
	"flag": {
		"xwxwxw",
		"wxwxwx",
		"xwxwxw",
		"wxwxwx",
		"n.....",
		"n.....",
		"n.....",
		"n.....",
		"n.....",
	},
	"heart": {
		".rr.rr.",
		"rrrrrrr",
		"rrwrrrr",
		".rrrrr.",
		"..rrr..",
		"...r...",
	},
	"question": {
		"..wwww..",
		".ww..ww.",
		"......ww",
		".....ww.",
		"....ww..",
		"...ww...",
		"...ww...",
		"........",
		"...ww...",
		"...ww...",
	},
	"padlock": {
		".llll.",
		".l..l.",
		".l..l.",
		"llllll",
		"llkkll",
		"llkkll",
		"llllll",
	},
}

// a layer of an icon: motif m with its top left corner at x, y
type tLayer struct {
	m    string
	x, y int
}

// an icon: its scene, the corner badge (a number) and the frame tier (0 none, 1 bronze, 2 silver, 3 gold,
// 4 diamond)
type tIcon struct {
	layers []tLayer
	badge  string
	tier   int
}

func tl(m string, x, y int) tLayer { return tLayer{m, x, y} }

// trophyIcons: trophy id -> its own scene (every trophy has one; tests check it)
var trophyIcons = map[string]tIcon{
	// kills: a series with the number and a metal frame
	"t_first": {[]tLayer{tl("knife", 6, 6), tl("partyhat", 14, 1), tl("drop", 6, 17)}, "1", 1},
	"t_k25":   {[]tLayer{tl("cake", 5, 9), tl("knifedown", 15, 4)}, "25", 1},
	"t_k100":  {[]tLayer{tl("skull", 6, 8), tl("partyhat", 9, 1), tl("moustache", 8, 15)}, "100", 2},
	"t_k500":  {[]tLayer{tl("cleaver", 3, 3), tl("ham", 8, 12)}, "500", 3},
	"t_k2000": {[]tLayer{tl("scythe", 10, 2), tl("reaper", 3, 7), tl("crownxs", 6, 4)}, "2K", 4},
	// parties won
	"t_w1":   {[]tLayer{tl("confetti", 4, 3), tl("partyhat", 8, 9)}, "1", 1},
	"t_w5":   {[]tLayer{tl("bottle", 4, 5), tl("glass", 13, 11), tl("confetti", 5, 2)}, "5", 1},
	"t_w15":  {[]tLayer{tl("face", 7, 9), tl("tophat", 7, 3), tl("bmoustache", 8, 16), tl("bowtie", 9, 19)}, "15", 2},
	"t_w40":  {[]tLayer{tl("oldface", 7, 7), tl("eyepatch", 7, 10), tl("moustache", 8, 13), tl("partyhat", 9, 1)}, "25", 3},
	"t_w100": {[]tLayer{tl("cup", 5, 7), tl("shades", 7, 8), tl("sparkle", 2, 3), tl("sparkle", 19, 4)}, "26", 4},
	// police and stars
	"t_nopolice": {[]tLayer{tl("copcap", 3, 11), tl("zzz", 13, 3)}, "", 0},
	"t_fast":     {[]tLayer{tl("stopwatch", 9, 5), tl("speed", 3, 9), tl("cdrop", 19, 4)}, "", 0},
	"t_long":     {[]tLayer{tl("snail", 3, 9), tl("headband", 14, 11), tl("cdrop", 18, 6)}, "", 0},
	"t_s4":       {[]tLayer{tl("starxs", 3, 3), tl("starxs", 8, 3), tl("starxs", 13, 3), tl("starxs", 18, 3), tl("patrol", 4, 11)}, "", 0},
	"t_s5":       {[]tLayer{tl("starxs", 2, 2), tl("starxs", 6, 2), tl("starxs", 10, 2), tl("starxs", 14, 2), tl("starxs", 18, 2), tl("heli", 3, 9)}, "", 0},
	// special killers
	"t_ki1": {[]tLayer{tl("hockey", 7, 6), tl("xeyes", 7, 9), tl("bandage", 14, 6)}, "1", 1},
	"t_ki5": {[]tLayer{tl("zombie", 7, 7), tl("bandage", 8, 8), tl("bandage", 13, 14)}, "5", 2},
	// the law grows
	"t_cop1": {[]tLayer{tl("fbi", 7, 3), tl("cuffs", 3, 17)}, "", 0},
	"t_cop2": {[]tLayer{tl("soldier", 6, 6), tl("starxs", 3, 3), tl("starxs", 18, 3)}, "", 0},
	"t_cop3": {[]tLayer{tl("swat", 6, 6), tl("starxs", 3, 3)}, "", 0},
	"t_cop4": {[]tLayer{tl("ranger", 6, 6), tl("sparkle", 3, 4), tl("sparkle", 18, 15)}, "", 0},
	// dance, hide, poison, traps
	"t_d20":  {[]tLayer{tl("sneaker", 7, 11), tl("wing", 3, 8), tl("note", 14, 3)}, "20", 1},
	"t_d100": {[]tLayer{tl("discoball", 7, 9), tl("crown", 7, 4), tl("note", 2, 13)}, "100", 3},
	"t_h10":  {[]tLayer{tl("box", 5, 9), tl("cdrop", 18, 5)}, "10", 1},
	"t_p5":   {[]tLayer{tl("poison", 7, 5), tl("gdrop", 16, 15), tl("skullxs", 3, 17)}, "5", 1},
	"t_tr5":  {[]tLayer{tl("bomb", 5, 7), tl("bmoustache", 6, 15)}, "5", 1},
	// animals
	"t_a10": {[]tLayer{tl("paw", 4, 14), tl("paw", 9, 17), tl("safarihat", 6, 5), tl("binocs", 9, 10)}, "10", 1},
	"t_a50": {[]tLayer{tl("plaque", 6, 16), tl("moose", 6, 6)}, "50", 3},
	"t_g10": {[]tLayer{tl("fist", 3, 11), tl("guardcap", 11, 3), tl("starxs", 11, 10)}, "10", 1},
	// events
	"t_e5":    {[]tLayer{tl("popcorn", 6, 12), tl("eye", 3, 3), tl("eye", 12, 3)}, "5", 1},
	"t_ufo":   {[]tLayer{tl("ufo", 6, 3), tl("beam", 6, 11), tl("cow", 7, 16)}, "", 0},
	"t_rex":   {[]tLayer{tl("trex", 4, 8), tl("partyhat", 6, 1)}, "", 0},
	"t_ghost": {[]tLayer{tl("ghost", 7, 6), tl("nosign", 5, 5)}, "", 0},
	// money and shop
	"t_m10k":    {[]tLayer{tl("piggy", 4, 9), tl("drop", 18, 3)}, "10K", 1},
	"t_m100k":   {[]tLayer{tl("moneybag", 6, 7), tl("tophat", 6, 1), tl("monocle", 12, 10)}, "100K", 3},
	"t_b5":      {[]tLayer{tl("cart", 3, 8)}, "5", 1},
	"t_b30":     {[]tLayer{tl("bags", 4, 8), tl("sparkle", 2, 3), tl("sparkle", 17, 3)}, "30", 2},
	"t_p10":     {[]tLayer{tl("pad", 5, 9), tl("starxs", 4, 3), tl("starxs", 17, 4)}, "10", 1},
	"t_dead10":  {[]tLayer{tl("tomb", 4, 6), tl("banana", 13, 14)}, "10", 1},
	"t_world8":  {[]tLayer{tl("suitcase", 6, 8), tl("plane", 9, 2)}, "8", 2},
	"t_world15": {[]tLayer{tl("globe", 6, 7), tl("partyhat", 10, 1), tl("plane", 2, 17)}, "15", 3},
	"t_pts3k":   {[]tLayer{tl("moon", 7, 5), tl("shades", 7, 7), tl("starxs", 17, 4), tl("starxs", 4, 17)}, "3K", 2},
	"t_pts8k":   {[]tLayer{tl("vinyl", 6, 7), tl("star", 14, 3)}, "6K", 3},
	// the three pests
	"t_sam":   {[]tLayer{tl("scooter", 5, 11), tl("skullxs", 13, 5)}, "5", 1},
	"t_cesar": {[]tLayer{tl("cushion", 7, 10), tl("puff", 4, 5), tl("puff", 15, 5)}, "5", 1},
	"t_diego": {[]tLayer{tl("skatehalf", 2, 12), tl("skatehalf2", 12, 10), tl("crack", 11, 7)}, "5", 1},
	// farm and pets
	"t_pig":  {[]tLayer{tl("pig", 6, 10), tl("crown", 7, 5)}, "15", 2},
	"t_cat":  {[]tLayer{tl("cat", 7, 10), tl("halo", 7, 6), tl("wing", 2, 11)}, "20", 2},
	"t_dog":  {[]tLayer{tl("dog", 7, 10), tl("cone", 6, 13), tl("bone", 2, 4)}, "30", 2},
	"t_bird": {[]tLayer{tl("target", 5, 5), tl("duck", 7, 8)}, "40", 3},
	// phones, ambulance, fire
	"t_cut10":    {[]tLayer{tl("phone", 3, 12), tl("cord", 14, 8), tl("scissors", 15, 2)}, "10", 1},
	"t_medic":    {[]tLayer{tl("ambulance", 4, 8), tl("heart", 15, 2)}, "2", 1},
	"t_jailhelp": {[]tLayer{tl("cuffs", 3, 12), tl("chain", 5, 3)}, "2", 1},
	"t_pyro":     {[]tLayer{tl("extinguisher", 4, 8), tl("flame", 13, 13), tl("cdrop", 13, 6)}, "", 0},
	"t_kenny":    {[]tLayer{tl("tomb", 4, 6), tl("skullxs", 13, 4), tl("starxs", 3, 3)}, "15", 2},
	"t_tech3":    {[]tLayer{tl("phone", 4, 10), tl("bandage", 9, 11), tl("wrench", 15, 4)}, "3", 1},
	// secrets
	"s_vipdance":  {[]tLayer{tl("crown", 4, 5), tl("note", 14, 3), tl("sneaker", 6, 13)}, "", 0},
	"s_vip3":      {[]tLayer{tl("crown", 7, 11), tl("knife", 6, 2), tl("drop", 15, 17)}, "3", 1},
	"s_vipfriend": {[]tLayer{tl("crown", 4, 4), tl("heart", 13, 4), tl("moneybag", 7, 11)}, "", 0},
	"s_vippass":   {[]tLayer{tl("ticket", 5, 13), tl("mask", 6, 5)}, "", 0},
	"s_suit3":     {[]tLayer{tl("suit", 6, 9), tl("sparkle", 3, 4), tl("sparkle", 18, 5), tl("sparkle", 18, 17)}, "3", 2},
	"s_mine":      {[]tLayer{tl("mine", 7, 15), tl("skullxs", 3, 4), tl("skullxs", 10, 2), tl("skullxs", 17, 4)}, "3", 2},
	"s_chain3":    {[]tLayer{tl("chain", 5, 13), tl("knife", 7, 2)}, "3", 1},
	"s_shop75":    {[]tLayer{tl("card", 5, 11), tl("flame", 8, 4)}, "75", 3},
	"s_dark":      {[]tLayer{tl("bulb", 7, 5), tl("halo", 7, 2), tl("zzz", 15, 13)}, "", 0},
	"s_album15":   {[]tLayer{tl("album", 5, 7), tl("star", 15, 2)}, "15", 2},
	"s_lastone":   {[]tLayer{tl("flag", 16, 3), tl("body", 2, 14)}, "", 0},
	"s_noknife":   {[]tLayer{tl("knife", 6, 7), tl("halo", 13, 3), tl("shades", 9, 11)}, "", 0},
	"s_shopall":   {[]tLayer{tl("tag", 6, 6), tl("cart", 3, 13)}, "", 0},
	"s_daily":     {[]tLayer{tl("notebook", 4, 6), tl("coffin", 16, 12)}, "", 0},
	// the medals and the legend
	"t_goldall": {[]tLayer{tl("medal", 3, 8), tl("medal", 13, 8), tl("medal", 8, 4)}, "26", 3},
	"t_all":     {[]tLayer{tl("cup", 5, 8), tl("crown", 7, 2), tl("confetti", 4, 1)}, "", 4},
}

// trophyIconFallback: the scene of a trophy missing from the table (never in the shipped list: tests).
var trophyIconFallback = tIcon{layers: []tLayer{tl("medal", 8, 7)}}

func trophyIconOf(t Trophy) (tIcon, bool) {
	ic, ok := trophyIcons[t.id]
	if !ok {
		return trophyIconFallback, false
	}
	return ic, true
}

// trophyTile: the tile colour by category (what the trophy counts)
func trophyTile(t Trophy) uint32 {
	if t.optional() { // the optional 2-player section: teal tile (trophies_opt.go)
		return 0x0c3434
	}
	switch {
	case t.id == legendTrophy || t.id == medalTrophy:
		return 0x4a3a10
	case len(t.id) > 2 && t.id[:2] == "s_":
		return 0x3a1440
	case len(t.reward.id) > 7 && t.reward.id[:7] == "police:":
		return 0x142a5a
	case len(t.stat) > 3 && (t.stat[:3] == "an_" || t.stat[:3] == "ev_"):
		if t.stat[:3] == "an_" {
			return 0x3a2a1a
		}
		return 0x102a3a
	case len(t.stat) > 5 && t.stat[:5] == "kill_":
		return 0x2a3040
	}
	switch t.stat {
	case "kills":
		return 0x5a1418
	case "wins", "distinct", "best", "played", "rows25", "rows26":
		return 0x4a3a10
	case "nopolice", "stars", "guards", "fast", "long":
		return 0x142a4a
	case "killers", "pyros":
		return 0x2a1a3a
	case "animals":
		return 0x3a2a1a
	case "events":
		return 0x102a3a
	case "earned":
		return 0x143a1a
	case "bought":
		return 0x3a143a
	}
	return 0x20243a
}

var trophyTierCol = []uint32{0, 0xc07a40, 0xd0d8e8, 0xf4d040, 0x80f0f0}

// tiny 3x5 font for the badge
var trophyDigits = map[rune][5]string{
	'0': {"###", "#.#", "#.#", "#.#", "###"}, '1': {".#.", "##.", ".#.", ".#.", "###"},
	'2': {"###", "..#", "###", "#..", "###"}, '3': {"###", "..#", ".##", "..#", "###"},
	'4': {"#.#", "#.#", "###", "..#", "..#"}, '5': {"###", "#..", "###", "..#", "###"},
	'6': {"###", "#..", "###", "#.#", "###"}, '7': {"###", "..#", ".#.", ".#.", ".#."},
	'8': {"###", "#.#", "###", "#.#", "###"}, '9': {"###", "#.#", "###", "..#", "###"},
	'K': {"#.#", "#.#", "##.", "#.#", "#.#"},
}

func trophyHash(id string) uint32 {
	h := fnv.New32a()
	h.Write([]byte(id))
	return h.Sum32()
}

// trophyScene draws the scene of ic on a transparent 24x24 buffer, outlined in dark.
func trophyScene(ic tIcon) *pixBuf {
	b := newPix(trophyIconSize, trophyIconSize)
	for _, ly := range ic.layers {
		for y, row := range trophyMotifs[ly.m] {
			for x := 0; x < len(row); x++ {
				if c, ok := trophyInk[row[x]]; ok {
					b.set(ly.x+x, ly.y+y, rgb(c))
				}
			}
		}
	}
	return b.outlined(rgb(0x0a0810))
}

// trophyIconBuf draws the icon of t (colour) or its silhouette (locked) in a 24x24 buffer.
func trophyIconBuf(t Trophy, locked, secret bool) *pixBuf {
	b := newPix(trophyIconSize, trophyIconSize)
	ic, _ := trophyIconOf(t)
	n := trophyIconSize
	tile := rgb(trophyTile(t))
	edge := shade(tile, 1.9)
	if ic.tier > 0 {
		edge = rgb(trophyTierCol[ic.tier])
	}
	if t.optional() {
		edge = colTrophyOpt
	}
	if locked {
		tile, edge = rgb(0x23262e), rgb(0x3a3e48)
	}
	b.rect(0, 0, n, n, tile)
	b.rect(0, 0, n, 1, edge)
	b.rect(0, n-1, n, 1, edge)
	b.rect(0, 0, 1, n, edge)
	b.rect(n-1, 0, 1, n, edge)
	if !locked && ic.tier >= 3 { // gold and diamond: a double frame
		in := shade(edge, 0.6)
		b.rect(1, 1, n-2, 1, in)
		b.rect(1, n-2, n-2, 1, in)
		b.rect(1, 1, 1, n-2, in)
		b.rect(n-2, 1, 1, n-2, in)
	}
	for _, p := range [][2]int{{0, 0}, {n - 1, 0}, {0, n - 1}, {n - 1, n - 1}} { // cut corners
		b.set(p[0], p[1], color.RGBA{})
	}
	if locked && secret {
		q := tIcon{layers: []tLayer{tl("question", 8, 6)}}
		blitTrophy(b, trophyScene(q), func(c color.RGBA) color.RGBA {
			if c.R < 0x20 {
				return rgb(0x15171c)
			}
			return rgb(0x6a6e7a)
		})
		return b
	}
	sc := trophyScene(ic)
	if locked {
		blitTrophy(b, sc, func(c color.RGBA) color.RGBA {
			if c == rgb(0x0a0810) {
				return rgb(0x2e3139)
			}
			return rgb(0x4a4e5a)
		})
	} else {
		blitTrophy(b, sc, nil)
	}
	if ic.badge != "" {
		trophyBadge(b, ic, locked)
	}
	if locked {
		pl := trophyScene(tIcon{layers: []tLayer{tl("padlock", 16, 1)}})
		blitTrophy(b, pl, nil)
	}
	return b
}

// blitTrophy copies the opaque pixels of src over dst (recoloured by f when given).
func blitTrophy(dst, src *pixBuf, f func(color.RGBA) color.RGBA) {
	for y := 0; y < src.h; y++ {
		for x := 0; x < src.w; x++ {
			c := src.get(x, y)
			if c.A == 0 {
				continue
			}
			if f != nil {
				c = f(c)
			}
			dst.set(x, y, c)
		}
	}
}

// trophyBadge: the number in the bottom right corner, on a dark plate with the frame colour.
func trophyBadge(b *pixBuf, ic tIcon, locked bool) {
	w := len([]rune(ic.badge))*4 + 1
	x0, y0 := trophyIconSize-2-w, trophyIconSize-9
	plate, ink := rgb(0x0a0810), rgb(0xf4f0f0)
	if ic.tier > 0 {
		ink = rgb(trophyTierCol[ic.tier])
	}
	if locked {
		plate, ink = rgb(0x2e3139), rgb(0x5a5e6a)
	}
	b.rect(x0, y0, w, 7, plate)
	for i, r := range ic.badge {
		g := trophyDigits[r]
		for yy, row := range g {
			for xx := 0; xx < 3; xx++ {
				if row[xx] == '#' {
					b.set(x0+1+i*4+xx, y0+1+yy, ink)
				}
			}
		}
	}
}

var trophyIconCache = map[string]*ebiten.Image{}

// trophyIconImg: the cached icon (state: won, locked, secret).
func trophyIconImg(t Trophy, locked, secret bool) *ebiten.Image {
	key := t.id
	if locked {
		key += "|L"
		if secret {
			key += "S"
		}
	}
	if im, ok := trophyIconCache[key]; ok {
		return im
	}
	im := trophyIconBuf(t, locked, secret).img()
	trophyIconCache[key] = im
	return im
}

// drawTrophyIcon draws the icon at x, y with whole-pixel scale k (24k px).
func (g *Game) drawTrophyIcon(dst *ebiten.Image, t Trophy, x, y, k float64) {
	done := g.trophyDone(t)
	im := trophyIconImg(t, !done, g.secretHidden(t))
	op := &ebiten.DrawImageOptions{}
	op.GeoM.Scale(k, k)
	op.GeoM.Translate(x, y)
	dst.DrawImage(im, op)
}
