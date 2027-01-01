// QR-Codes erzeugen (Byte-Modus, Fehlerkorrektur M, Versionen 1–10). Ohne Windows, damit prüfbar.
package main

// qrBlocks je Version: Prüfwörter je Block, Zahl und Länge der kurzen und der langen Blöcke.
var qrBlocks = [10]struct{ ec, n1, d1, n2, d2 int }{
	{10, 1, 16, 0, 0}, {16, 1, 28, 0, 0}, {26, 1, 44, 0, 0}, {18, 2, 32, 0, 0}, {24, 2, 43, 0, 0},
	{16, 4, 27, 0, 0}, {18, 4, 31, 0, 0}, {22, 2, 38, 2, 39}, {22, 3, 36, 2, 37}, {26, 4, 43, 1, 44},
}

var qrAlign = [10][]int{nil, {6, 18}, {6, 22}, {6, 26}, {6, 30}, {6, 34}, {6, 22, 38}, {6, 24, 42}, {6, 26, 46}, {6, 28, 50}}

// gfMul multipliziert in GF(256) mit dem Polynom 0x11D.
func gfMul(a, b byte) (r byte) {
	for ; b > 0; b >>= 1 {
		if b&1 != 0 {
			r ^= a
		}
		high := a & 0x80
		a <<= 1
		if high != 0 {
			a ^= 0x1D
		}
	}
	return r
}

// qrParity: die n Reed-Solomon-Prüfwörter zu data.
func qrParity(data []byte, n int) []byte {
	gen := []byte{1}
	root := byte(1)
	for range make([]struct{}, n) {
		next := make([]byte, len(gen)+1)
		for i, g := range gen {
			next[i] ^= g
			next[i+1] ^= gfMul(g, root)
		}
		gen, root = next, gfMul(root, 2)
	}
	rest := make([]byte, n)
	for _, d := range data {
		f := d ^ rest[0]
		copy(rest, rest[1:])
		rest[n-1] = 0
		for i := range rest {
			rest[i] ^= gfMul(gen[i+1], f)
		}
	}
	return rest
}

// qrWords: Daten, aufgefüllt, in Blöcke geteilt und mit Prüfwörtern verschränkt.
func qrWords(text []byte, version int) []byte {
	b := qrBlocks[version-1]
	size := b.n1*b.d1 + b.n2*b.d2
	var bits []bool
	add := func(v, n int) {
		for i := n - 1; i >= 0; i-- {
			bits = append(bits, v>>i&1 == 1)
		}
	}
	add(4, 4) // Byte-Modus
	if version < 10 {
		add(len(text), 8)
	} else {
		add(len(text), 16)
	}
	for _, c := range text {
		add(int(c), 8)
	}
	add(0, min(4, size*8-len(bits)))
	for len(bits)%8 != 0 {
		add(0, 1)
	}
	for pad := 0xEC; len(bits) < size*8; pad ^= 0xEC ^ 0x11 {
		add(pad, 8)
	}
	data := make([]byte, size)
	for i, on := range bits {
		if on {
			data[i/8] |= 0x80 >> (i % 8)
		}
	}
	var blocks, checks [][]byte
	for i := range b.n1 + b.n2 {
		n := b.d1
		if i >= b.n1 {
			n = b.d2
		}
		blocks = append(blocks, data[:n])
		checks = append(checks, qrParity(data[:n], b.ec))
		data = data[n:]
	}
	var out []byte
	for i := range max(b.d1, b.d2) {
		for _, block := range blocks {
			if i < len(block) {
				out = append(out, block[i])
			}
		}
	}
	for i := range b.ec {
		for _, check := range checks {
			out = append(out, check[i])
		}
	}
	return out
}

// qrCode: die Felder (true: dunkel) ohne Rand; nil, wenn der Text zu lang ist.
func qrCode(text string) [][]bool {
	version := 0
	for v, b := range qrBlocks {
		head := 2
		if v == 9 {
			head = 3
		}
		if len(text)+head <= b.n1*b.d1+b.n2*b.d2 {
			version = v + 1
			break
		}
	}
	if version == 0 {
		return nil
	}
	size := 17 + 4*version
	dark := make([][]bool, size)
	fixed := make([][]bool, size) // Muster, die keine Daten tragen
	for i := range dark {
		dark[i], fixed[i] = make([]bool, size), make([]bool, size)
	}
	set := func(x, y int, on bool) {
		if x >= 0 && y >= 0 && x < size && y < size {
			dark[y][x], fixed[y][x] = on, true
		}
	}
	for i := range size { // Taktlinien
		set(i, 6, i%2 == 0)
		set(6, i, i%2 == 0)
	}
	for _, p := range [][2]int{{3, 3}, {size - 4, 3}, {3, size - 4}} { // Suchmuster mit Trennrand
		for dy := -4; dy <= 4; dy++ {
			for dx := -4; dx <= 4; dx++ {
				d := max(dx, -dx, dy, -dy)
				set(p[0]+dx, p[1]+dy, d != 2 && d != 4)
			}
		}
	}
	align := qrAlign[version-1]
	for i, cy := range align {
		for j, cx := range align {
			last := len(align) - 1
			if i == 0 && j == 0 || i == 0 && j == last || i == last && j == 0 {
				continue
			}
			for dy := -2; dy <= 2; dy++ {
				for dx := -2; dx <= 2; dx++ {
					set(cx+dx, cy+dy, max(dx, -dx, dy, -dy) != 1)
				}
			}
		}
	}
	if version >= 7 {
		rem := version
		for range 12 {
			rem = rem<<1 ^ (rem>>11)*0x1F25
		}
		bits := version<<12 | rem
		for i := range 18 {
			on := bits>>i&1 == 1
			set(size-11+i%3, i/3, on)
			set(i/3, size-11+i%3, on)
		}
	}
	format := func(mask int) {
		data := mask // Fehlerkorrektur M hat die Bits 00
		rem := data
		for range 10 {
			rem = rem<<1 ^ (rem>>9)*0x537
		}
		bits := (data<<10 | rem) ^ 0x5412
		bit := func(i int) bool { return bits>>i&1 == 1 }
		for i := range 6 {
			set(8, i, bit(i))
		}
		set(8, 7, bit(6))
		set(8, 8, bit(7))
		set(7, 8, bit(8))
		for i := 9; i < 15; i++ {
			set(14-i, 8, bit(i))
		}
		for i := range 8 {
			set(size-1-i, 8, bit(i))
		}
		for i := 8; i < 15; i++ {
			set(8, size-15+i, bit(i))
		}
		set(8, size-8, true)
	}
	format(0) // Platz freihalten

	words := qrWords([]byte(text), version)
	i := 0
	for right := size - 1; right >= 1; right -= 2 {
		if right == 6 {
			right = 5
		}
		for v := range size {
			for j := range 2 {
				x, y := right-j, v
				if (right+1)&2 == 0 {
					y = size - 1 - v
				}
				if !fixed[y][x] && i < len(words)*8 {
					dark[y][x] = words[i/8]>>(7-i%8)&1 == 1
					i++
				}
			}
		}
	}

	masks := []func(x, y int) bool{
		func(x, y int) bool { return (x+y)%2 == 0 },
		func(x, y int) bool { return y%2 == 0 },
		func(x, y int) bool { return x%3 == 0 },
		func(x, y int) bool { return (x+y)%3 == 0 },
		func(x, y int) bool { return (x/3+y/2)%2 == 0 },
		func(x, y int) bool { return x*y%2+x*y%3 == 0 },
		func(x, y int) bool { return (x*y%2+x*y%3)%2 == 0 },
		func(x, y int) bool { return ((x+y)%2+x*y%3)%2 == 0 },
	}
	apply := func(m int) {
		for y := range size {
			for x := range size {
				if !fixed[y][x] && masks[m](x, y) {
					dark[y][x] = !dark[y][x]
				}
			}
		}
		format(m)
	}
	best, score := 0, -1
	for m := range masks {
		apply(m)
		if p := qrPenalty(dark); score < 0 || p < score {
			best, score = m, p
		}
		apply(m) // zweimal kippen stellt die Daten wieder her
	}
	apply(best)
	return dark
}

// qrPenalty: je höher, desto schlechter liest ein Scanner das Muster.
func qrPenalty(d [][]bool) (p int) {
	n := len(d)
	total := 0
	for _, flip := range []bool{false, true} {
		at := func(a, b int) bool {
			if flip {
				return d[b][a]
			}
			return d[a][b]
		}
		for a := range n {
			run, window := 0, 0
			for b := range n {
				on := at(a, b)
				if b > 0 && on == at(a, b-1) {
					run++
				} else {
					run = 1
				}
				if run == 5 {
					p += 3
				} else if run > 5 {
					p++
				}
				window = window << 1 & 0x7FF
				if on {
					window |= 1
				}
				if b >= 10 && (window == 0x5D0 || window == 0x05D) { // sieht aus wie ein Suchmuster
					p += 40
				}
			}
		}
	}
	for y := range n {
		for x := range n {
			if d[y][x] {
				total++
			}
			if x > 0 && y > 0 && d[y][x] == d[y-1][x] && d[y][x] == d[y][x-1] && d[y][x] == d[y-1][x-1] {
				p += 3
			}
		}
	}
	off := total*20 - n*n*10
	return p + max(off, -off)/(n*n)*10
}
