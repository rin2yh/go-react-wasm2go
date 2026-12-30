package p33

import (
	base "github.com/rin2yh/go-react-wasm2go/internal/enginedev/base"
	_ "github.com/rin2yh/go-react-wasm2go/internal/enginedev/p32"
	"unsafe"
)

func Fn19(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	if l1 == 0 {
		goto a
	}
	if l2 != 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l1
		*(*int32)(unsafe.Add(a, uint32(l0))) = l2
		return
	}
a:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn388(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aj, b, ak, al, am, an, ao, ap, p, aq, ar, as, w, x, at, y int32
	var au, h, z, av, aw, ax, ay, az, aA, aB, aC, aD, aE, e, l, aF int32
	var aG, A, f, B, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, q int32
	var aS, aT, aU, aV, aW, aX int32
	var c, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, C, a8, a9, ba, D int64
	var bb, bc, bd, be, bf, bg, E, bh, bi, bj, bk, bl, bm, F, G, bn int64
	var bo, bp, bq, br, bs, bt, bu, bv, bw, H, I, J, K, L, N, bx int64
	var by, bz, bA, bB, bC, bD, bE, O, bF, bG, bH, bI, bJ, i, bK, bL int64
	var bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, d, bY, bZ, b0 int64
	var b1, r, b2, b3, P, b4, b5, b6, Q, s, b7, b8, b9, ca, R, S int64
	var T, U, V, cb, cc, cd, W int64
	var ce, cf, j, X, cg, Y, Z, aa, ab, ch, ci, cj, k, ac, ad, t float64
	var ae, g, af, u, ag, n, ah, ck, v, o, ai, cl float64
	aj = m.G0
	b = aj - 2880
	m.G0 = b
	if 33030144 <= uint32(b+816) {
		goto i
	}
	ak = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(ak-(b+816)) < 131073 {
		goto i
	}
	Fn1427(m, b+816)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
i:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = c
	aY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = a1
	Fn1245(m, b+2864, l1, b+672, b+656)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = a3
	an = Fn3786(m, b+640, 46760, 5)
	a = m.M
	if an != 0 {
		goto b
	}
	a4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = a5
	ao = Fn3786(m, b+624, 150792, 8)
	a = m.M
	if ao != 0 {
		goto b
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = a7
	ap = Fn3786(m, b+608, 149984, 6)
	a = m.M
	if ap != 0 {
		goto b
	}
	p = 1
r:
	if p == 0 {
		goto s
	}
	j = base.F64_convert_i32_u(p)
j:
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = j
	X = float64(0)
	if base.F64_gt(j, X)|base.F64_lt(j, X) != 0 {
		goto t
	}
	as = *(*int32)(unsafe.Add(a, _consts[1]))
	w = as + l1
	ba = int64(*(*uint8)(unsafe.Add(a, uint32(w)+uint32(_consts[2]))))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = ba
	cg = *(*float64)(unsafe.Add(a, uint32(w)+uint32(_consts[3])))
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = cg
t:
	D = *(*int64)(unsafe.Add(a, uint32(b)+808))
	if 1 < uint64(D+-1) {
		goto u
	}
	x = *(*int32)(unsafe.Add(a, _consts[1]))
	Y = *(*float64)(unsafe.Add(a, uint32(b)+800))
	Z = float64(0)
	if base.F64_gt(Y, Z)|base.F64_lt(Y, Z) != 1 {
		h = x
		goto c
	}
	e = x
d:
	l = e + l1
	ch = *(*float64)(unsafe.Add(a, uint32(l)+1336))
	ci = *(*float64)(unsafe.Add(a, uint32(l)+1352))
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1360)))
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1344)))
	A = 2
	Fn1511(m, b+2864, A)
	a = m.M
	bD = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = bE
	cj = *(*float64)(unsafe.Add(a, uint32(b)+800))
	f = e + base.I32_trunc_sat_f64_u(cj)
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(aG)
	*(*uint8)(unsafe.Add(a, uint32(f)+17)) = uint8(aF)
	*(*float64)(unsafe.Add(a, uint32(f)+32)) = ci
	*(*float64)(unsafe.Add(a, uint32(f)+24)) = ch
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(A)
	B = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[4])))
	if B != 0 {
		goto v
	}
	aH = Fn3774(m, 164888)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = base.F64_convert_i32_u(aH)
	O = 72
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = O
	bF = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bH
	Fn2020(m, b+2864, b+320, 1068848, b+304)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
w:
	bI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bJ
	Fn372(m, b+2864, b+288)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	k = *(*float64)(unsafe.Add(a, uint32(b)+2864))
	i = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+2864)) = k
	if 1 < uint64(i+-1) {
		goto x
	}
	ac = float64(0)
	if base.F64_gt(k, ac)|base.F64_lt(k, ac) != 1 {
		goto e
	}
	t = k
y:
	ae = float64(0)
	if base.F64_gt(t, ae)|base.F64_lt(t, ae) != 1 {
		goto k
	}
l:
	bW = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bX
	Fn3806(m, b+2864, b+176, 120576, 1261160)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	g = *(*float64)(unsafe.Add(a, uint32(b)+2864))
	d = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+2864)) = g
	if 1 < uint64(d+-1) {
		goto z
	}
	af = float64(0)
	if base.F64_gt(g, af)|base.F64_lt(g, af) == 1 {
		goto m
	}
	P = d
	n = g
A:
	ah = float64(0)
	if base.F64_gt(n, ah)|base.F64_lt(n, ah) == 1 {
		goto n
	}
	s = P
	v = n
B:
	*(*float64)(unsafe.Add(a, uint32(b)+2864)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = s
	if uint64(s+-1) <= 1 {
		o = v
		goto f
	}
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = b8
	aU = Fn3680(m, b+80)
	a = m.M
	if aU != 0 {
		goto o
	}
g:
	W = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = W
	*(*int64)(unsafe.Add(a, uint32(l0))) = W
	m.G0 = b + 2880
	return
a:
	return
b:
	C = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if base.B2i32(C == 0) != 0 {
		j = float64(1)
		goto j
	}
	ce = *(*float64)(unsafe.Add(a, uint32(l3)))
	p = base.B2i32(C == 7) & base.B2i32(base.I32_trunc_sat_f64_u(ce) == 0)
	goto r
s:
	a8 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = a9
	Fn3806(m, b+800, b+592, 3152, 1257848)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(b)+808))
	cf = *(*float64)(unsafe.Add(a, uint32(b)+800))
	j = base.F64_convert_i32_u(base.B2i32(ar != 7) | base.B2i32(base.I32_trunc_sat_f64_u(cf) != 0))
	goto j
c:
	z = h + l1
	av = 2
	*(*uint8)(unsafe.Add(a, uint32(z)+uint32(_consts[2]))) = uint8(av)
	*(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[3]))) = 4607182418800017408
	bd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = be
	aw = Fn3786(m, b+560, 149984, 6)
	a = m.M
	if aw == 0 {
		goto h
	}
	bf = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bg
	Fn3806(m, b+784, b+544, 121432, 1257920)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+792))
	if 1 < uint64(E+-1) {
		goto C
	}
	aa = *(*float64)(unsafe.Add(a, uint32(b)+784))
	ab = float64(0)
	if base.F64_gt(aa, ab)|base.F64_lt(aa, ab) == 1 {
		goto p
	}
h:
	bv = *(*int64)(unsafe.Add(a, _consts[5]))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bv
	bw = *(*int64)(unsafe.Add(a, _consts[6]))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bw
	Fn3806(m, b+2864, b+416, 84560, 1258136)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = H
	Fn3806(m, b+2864, b+400, 84576, 1258208)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = K
	L = 195
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = L
	N = 4684898374552387584
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = J
	bx = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bA
	Fn2469(m, b+2864, b+384, b+368, b+352, b+336)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	bB = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = bC
	e = h
	goto d
u:
	if D == 0 {
		at = *(*int32)(unsafe.Add(a, _consts[1]))
		h = at
		goto c
	}
	bb = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bc
	y = *(*int32)(unsafe.Add(a, _consts[1]))
	au = Fn3680(m, b+576)
	a = m.M
	if au != 0 {
		e = y
		goto d
	}
	h = y
	goto c
p:
	bj = *(*int64)(unsafe.Add(a, _consts[6]))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bj
	bk = *(*int64)(unsafe.Add(a, _consts[5]))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bk
	Fn3806(m, b+768, b+512, 84560, 1257992)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	bl = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bm
	Fn3806(m, b+752, b+496, 84576, 1258064)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	F = 195
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = F
	G = 4684892327238434816
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = F
	bn = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bs
	Fn2469(m, b+2864, b+480, b+464, b+448, b+432)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	bt = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = bu
	e = h
	goto d
C:
	if E == 0 {
		goto h
	}
	bh = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bi
	ay = Fn3680(m, b+528)
	a = m.M
	if ay == 0 {
		goto h
	}
	goto p
v:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(B)
	goto w
k:
	bQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bV
	Fn1035(m, b+2864, l1, b+224, b+208, b+192)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	goto l
D:
	*(*float64)(unsafe.Add(a, uint32(b)+2864)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = i
	bP = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bP
	aM = Fn3680(m, b+256)
	a = m.M
	if aM != 0 {
		goto l
	}
	goto k
e:
	bM = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bN
	Fn3806(m, b+2864, b+240, 121160, 1258280)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	bO = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	if bO&4294967167 == 67 {
		goto E
	}
	ad = float64(0)
F:
	t = ad
	goto y
x:
	if i == 0 {
		goto e
	}
	bK = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bL
	aK = Fn3680(m, b+272)
	a = m.M
	if aK != 0 {
		goto D
	}
	goto e
E:
	ad = float64(1)
	goto F
o:
	b9 = *(*int64)(unsafe.Add(a, _consts[5]))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = b9
	ca = *(*int64)(unsafe.Add(a, _consts[6]))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ca
	Fn3806(m, b+2864, b+64, 84560, 1261376)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = R
	Fn3806(m, b+2864, b+48, 84576, 1261448)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	cl = *(*float64)(unsafe.Add(a, uint32(b)+2864))
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = cl
	T = 4684984686215168000
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = T
	U = 195
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = V
	*(*int64)(unsafe.Add(a, uint32(b))) = T
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = V
	cb = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cd
	Fn2464(m, b+2864, b+32, b+16, b)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	goto g
f:
	ai = float64(0)
	if base.F64_gt(o, ai)|base.F64_lt(o, ai) != 1 {
		goto g
	}
	goto o
n:
	b5 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = b6
	Fn3806(m, b+2864, b+96, 90728, 1261304)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	if base.B2i32(Q == 0) == 0 {
		goto G
	}
	o = float64(0)
	goto f
H:
	*(*float64)(unsafe.Add(a, uint32(b)+2864)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = d
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = b4
	aS = Fn3680(m, b+144)
	a = m.M
	if aS == 0 {
		s = d
		v = g
		goto B
	}
	goto n
m:
	b0 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = b1
	Fn3806(m, b+2864, b+128, 124144, 1261232)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	u = *(*float64)(unsafe.Add(a, uint32(b)+2864))
	r = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = r
	*(*float64)(unsafe.Add(a, uint32(b)+2864)) = u
	if 1 < uint64(r+-1) {
		goto I
	}
	ag = float64(0)
	q = base.F64_gt(u, ag) | base.F64_lt(u, ag) ^ 1
q:
	P = 2
	n = base.F64_convert_i32_u(q)
	goto A
z:
	if d == 0 {
		goto g
	}
	bY = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bZ
	aP = Fn3680(m, b+160)
	a = m.M
	if aP == 0 {
		goto H
	}
	goto m
I:
	if base.B2i32(r == 0) != 0 {
		q = 1
		goto q
	}
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = b3
	aR = Fn3680(m, b+112)
	a = m.M
	q = base.B2i32(aR == 0)
	goto q
G:
	ck = *(*float64)(unsafe.Add(a, uint32(b)+2864))
	o = base.F64_convert_i32_u(base.B2i32(Q != 7) | base.B2i32(base.I32_trunc_sat_f64_u(ck) != 0))
	goto f
}
func Fn576(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var dh, b, di, dj, dk, d, a0, dl, Q, a1, X, dm, dn, do, dp, dq int32
	var dr, Y, ds, dt, du, dv, dw, dx, dy, am, an, Z, ao, dz, a2, ap int32
	var dA, dB, a3, aa, t, aq, dC, dD, dE, a4, ar, dF, dG, dH, dI, dJ int32
	var dK, dL, dM, dN, dO, dP, dQ, a5, a6, dR, dS, dT, as, at, dU, au int32
	var dV, dW, dX, O, dY, e, a7, a8, dZ, av, d0, a9, ba, bb, F, bc int32
	var aw, d1, d2, d3, bd, d4, d5, d6, d7, d8, be, d9, bf, ea, eb, ec int32
	var ed, bg, bh, G, bi, ax, ee, ef, eg, bj, eh, ei, ej, ek, el, bk int32
	var em, bl, en, eo, ep, ay, eq, er, es, az, et, eu, ev, u, ew, ex int32
	var ey, ez, eA, eB, eC, eD, eE, eF, eG, eH, eI, eJ, eK, eL, eM, eN int32
	var aA, eO, eP, eQ, aB, eR, eS, eT, v, eU, eV, eW, eX, eY, eZ, e0 int32
	var e1, e2, e3, e4, e5, e6, e7, e8, e9, fa, fb, aC, fc, fd, fe, aD int32
	var ff, fg, fh, w, fi, fj, fk, fl, fm, fn, fo, fp, fq, fr, fs, ft int32
	var fu, fv, fw, fx, bm, bn, bo, R, bp, ab, fy, fz, fA, fB, fC, fD int32
	var ac, fE, fF, fG, fH, fI, fJ, fK, aE, bq, aF, ad, fL, br, fM, fN int32
	var x, y, aG, aH, fO, fP, fQ, bs, fR, fS, fT, fU, fV, fW, fX, fY int32
	var fZ, aI, f0, f1, f2, f3, f4, P, f5, f, bt, bu, f6, aJ, f7, bv int32
	var bw, bx, H, by, aK, f8, f9, ga, bz, gb, gc, gd, ge, gf, bA, gg int32
	var gh, gi, aL, gj, gk, gl, bB, gm, gn, gp, aM, gq, gr, gs, aN, gt int32
	var gu, gv, z, gw, gx, gy, gz, gA, gB, gC, gD, gE, gF, gG, gH, gI int32
	var gJ, gK, gL, bC, A, gM, gN, gO, gP, gQ, gR, gS, gT, gU, gV, gW int32
	var gX, gY, gZ, g0, g1 int32
	var c, g2, g3, g4, g5, g6, g7, g8, bD, g9, bE, ha, hb, hc, hd, bF int64
	var g, k, l, I, bG, bH, he, hf, hg, hh, hi, hj, bI, hk, hl, hm int64
	var hn, ho, hp, hq, hr, bJ, bK, hs, ht, hu, hv, bL, hw, hx, hy, hz int64
	var hA, hB, hC, hD, hE, hF, hG, B, hH, hI, bM, hJ, hK, hL, hM, hN int64
	var S, bN, hO, hP, hQ, J, hR, hS, hT, hU, hV, hW, hX, hY, hZ, h0 int64
	var h1, h2, h3, h4, h5, h6, h7, h8, bO, bP, h9, bQ, ia, ib, ic, id int64
	var ie, aO, C, ig, ih, ii, ij, ik, il, im, in, io, ip, aP, aQ, iq int64
	var ir, is, it, aR, iu, iv, iw, K, ix, iy, iz, iA, iB, iC, iD, iE int64
	var iF, iG, iH, iI, iJ, iK, iL, iM, iN, iO, bR, bS, iP, bT, iQ, iR int64
	var iS, D, iT, iU, iV, iW, iX, iY, iZ, i0, i1, i2, bU, i3, i4, i5 int64
	var i6, i7, bV, i8, i9, bW, ja, jb, bX, jc, jd, bY, je, jf, jg, jh int64
	var ji, jj, bZ, jk, jl, b0, jm, jn, b1, jo, jp, b2, b3, jq, jr, js int64
	var jt, ju, jv, jw, jx, jy, jz, jA, ae, jB, jC, jD, jE, jF, jG, jH int64
	var b4, jI, jJ, b5, jK, jL, b6, jM, jN, b7, jO, jP, jQ, jR, jS, jT int64
	var b8, jU, jV, b9, jW, jX, ca, jY, jZ, cb, cc, j0, j1, j2, j3, cd int64
	var j4, j5, j6, j7, af, ag, j8, j9, ce, ka, kb, kc, kd, ke, cf, kf int64
	var cg, ch, kg, kh, ki, kj, kk, kl, ci, cj, km, kn, ck, ko, kp, kq int64
	var kr, ks, kt, cl, ku, cm, cn, kv, kw, kx, ky, kz, kA, co, cp, kB int64
	var kC, aS, kD, kE, kF, kG, kH, kI, kJ, kK, kL, kM, kN, kO, kP, kQ int64
	var ah, cq, cr, n, o, s, aT, cs, ct, kR, cu, kS, kT, kU, kV, kW int64
	var kX, h, p, L, cv, cw, kY, kZ, k0, k1, k2, k3, cx, k4, k5, k6 int64
	var k7, cy, cz, aU, aV, k8, k9, la, lb, ai, cA, lc, ld, le, lf, T int64
	var cB, lg, lh, li, lj, lk, ll, N, lm, ln, lo, lp, lq, lr, ls, lt int64
	var lu, lv, lw, lx, ly, lz, lA, lB, lC, lD, lE, cC, cD, lF, cE, lG int64
	var lH, lI, lJ, lK, lL, lM, lN, lO, lP, lQ, lR, cF, lS, lT, cG, lU int64
	var lV, lW, E, lX, lY, lZ, l5, l6, l7, l8, l9, cH, ma, mb, mc, md int64
	var me, cI, mf, cJ, cK, mg, mh, mi, mj, mk, ml, cL, cM, mm, mn, cN int64
	var mo, mp, mq, mr, ms, mt, cO, mu, cP, cQ, mv, mw, mx, my, mz, mA int64
	var cR, cS, mB, mC, aW, mD, mE, mF, mG, mH, mI, mJ, mK, mL, mM, mN int64
	var mO, mP, aj, mQ, cT, i, q, aX int64
	var cU, mR, cV, cW, j, cX, cY, cZ, c0, c1, c2, mS, mT, mU, mV, mW float64
	var c3, mX, U, mY, c4, c5, V, mZ, m0, m1, m2, m3, m4, m5, m6, c6 float64
	var m7, m8, m9, na, nb, nc, nd, c7, ak, al, ne, nf, ng, nh, ni, nj float64
	var nk, aY, c8, r, c9, nl, nm, nn, da, db, dc, dd, no, np, nq, de float64
	var nr, W, ns, df, dg, nt, nu, nv, nw, nx, ny, nz, nA, nB, nC, nD float64
	var nE, aZ float64
	_, _, _, _ = do, dv, fA, fH
	dh = m.G0
	b = dh - 5296
	m.G0 = b
	if 33030144 <= uint32(b+3248) {
		goto J
	}
	di = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(di-(b+3248)) < 131073 {
		goto J
	}
	Fn1427(m, b+3248)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
J:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = c
	dk = 0
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	a0 = d + l1
	cU = *(*float64)(unsafe.Add(a, uint32(a0)+24))
	g2 = int64(*(*uint8)(unsafe.Add(a, uint32(a0)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = g2
	*(*float64)(unsafe.Add(a, uint32(b)+3184)) = cU
	Fn1511(m, b+3168, 2)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = c
	g3 = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = g3
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = g4
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = g5
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = g6
	g7 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = g7
	g8 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = g8
	Fn2469(m, b+3216, b+2288, b+2272, b+2256, b+2240)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	bD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = bD
	g9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3200)) = g9
	bE = bD & 4294967295
	if bE != 7 {
		Y = 0
		goto l
	}
	mR = *(*float64)(unsafe.Add(a, uint32(b)+3200))
	Q = base.I32_trunc_sat_f64_u(mR)
	a1 = d + Q
	X = int32(*(*uint16)(unsafe.Add(a, uint32(a1)+6)))
	if X == 0 {
		Y = Q
		goto l
	}
	ha = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = ha
	hb = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = hb
	dm = Fn1796(m, b+2224)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	if dm != 0 {
		Y = Q
		goto l
	}
	do = 0
	dp = *(*int32)(unsafe.Add(a, _consts[1]))
	dq = *(*int32)(unsafe.Add(a, _consts[7]))
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(dp+dq+X*24)+22)))
	if dr == 0 {
		goto an
	}
	Y = Q
l:
	hc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = hc
	hd = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = hd
	Fn1594(m, b+3184, b+2208)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	cV = *(*float64)(unsafe.Add(a, uint32(b)+3184))
	dt = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(cV))))
	am = dk
	cW = cV
	an = Y
	Z = 65536
	ao = dt
ao:
	dz = *(*int32)(unsafe.Add(a, _consts[8]))
	if ao != 0 {
		goto ap
	}
	bo = am
	c9 = float64(0)
	aT = 195
	cs = 0
aq:
	ct = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = ct
	kR = *(*int64)(unsafe.Add(a, uint32(b)+3216))
	*(*int64)(unsafe.Add(a, uint32(b)+3200)) = kR
	cu = ct & 4294967295
	if cu != 7 {
		ac = 0
		goto m
	}
	nl = *(*float64)(unsafe.Add(a, uint32(b)+3200))
	R = base.I32_trunc_sat_f64_u(nl)
	bp = d + R
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(bp)+6)))
	if ab == 0 {
		ac = R
		goto m
	}
	kS = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = kS
	kT = *(*int64)(unsafe.Add(a, uint32(b)+3216))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = kT
	fy = Fn1796(m, b+672)
	a = m.M
	fz = m.ExcPending
	if fz != 0 {
		goto a
	}
	if fy != 0 {
		ac = R
		goto m
	}
	fA = 0
	fB = *(*int32)(unsafe.Add(a, _consts[1]))
	fC = *(*int32)(unsafe.Add(a, _consts[7]))
	fD = int32(*(*uint8)(unsafe.Add(a, uint32(fB+fC+ab*24)+22)))
	if fD == 0 {
		goto ar
	}
	ac = R
m:
	kU = *(*int64)(unsafe.Add(a, uint32(b)+3216))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = kU
	kV = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = kV
	Fn1594(m, b+2752, b+656)
	a = m.M
	fE = m.ExcPending
	if fE != 0 {
		goto a
	}
	kW = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = kW
	kX = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = kX
	nm = *(*float64)(unsafe.Add(a, uint32(b)+3184))
	fF = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(nm))))
	aE = fF
	bq = bo
	aF = ac
	ad = 65536
as:
	fL = *(*int32)(unsafe.Add(a, _consts[8]))
	if aE == 0 {
		aZ = c9
		aX = aT
		goto at
	}
	br = d + aF
	fM = 0
	fN = *(*int32)(unsafe.Add(a, _consts[9]))
	x = fM
	y = bq + d + 9
	h = aT
	p = cs
	aG = d
au:
	if ad != 65536 {
		goto av
	}
	nn = *(*float64)(unsafe.Add(a, uint32(b)+3184))
	aH = d + base.I32_trunc_sat_f64_u(nn)
	fO = *(*int32)(unsafe.Add(a, uint32(aH)))
	if uint32(fO) <= uint32(x) {
		goto n
	}
	fP = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	if uint32(fP) <= uint32(x) {
		goto n
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	L = *(*int64)(unsafe.Add(a, uint32(aG+fQ)))
	if L == 0 {
		goto n
	}
	if 18444492273895866367 < uint64(L) {
		goto aw
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = L
o:
	kY = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = kY
	kZ = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = kZ
ax:
	fT = int32(*(*uint16)(unsafe.Add(a, uint32(br)+6)))
	if ad == fT {
		goto f
	}
	if cu != 7 {
		goto ay
	}
	fU = *(*int32)(unsafe.Add(a, _consts[8]))
	if fU == fL {
		goto f
	}
ay:
	k0 = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = k0
	k1 = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = k1
	k2 = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = k2
	k3 = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = k3
	Fn1877(m, b+2416, b+640, b+624)
	a = m.M
	fV = m.ExcPending
	if fV != 0 {
		goto a
	}
	cx = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	if 1 < uint64(cx+-1) {
		goto az
	}
	da = *(*float64)(unsafe.Add(a, uint32(b)+2416))
	db = float64(0)
	if base.F64_gt(da, db)|base.F64_lt(da, db) == 1 {
		goto f
	}
	i = h
	q = p
b:
	bC = x + 1
	if aE != bC {
		x = bC
		y = y + 12
		h = i
		p = q
		aG = aG + 8
		goto au
	}
	nE = *(*float64)(unsafe.Add(a, uint32(b)+3232))
	aZ = nE
	aX = i
at:
	if aX&-129 != 67 {
		goto K
	}
	A = base.I32_trunc_sat_f64_u(aZ)
	gM = *(*int32)(unsafe.Add(a, _consts[10]))
	if gM != A {
		goto aA
	}
	gN = 0
	*(*int32)(unsafe.Add(a, _consts[11])) = gN
aA:
	gO = *(*int32)(unsafe.Add(a, _consts[12]))
	if gO != A {
		goto aB
	}
	gP = 0
	*(*int32)(unsafe.Add(a, _consts[13])) = gP
aB:
	gQ = *(*int32)(unsafe.Add(a, _consts[14]))
	if gQ != A {
		goto aC
	}
	gR = 0
	*(*int32)(unsafe.Add(a, _consts[15])) = gR
aC:
	gS = *(*int32)(unsafe.Add(a, _consts[16]))
	if gS != A {
		goto aD
	}
	gT = 0
	*(*int32)(unsafe.Add(a, _consts[17])) = gT
aD:
	gU = *(*int32)(unsafe.Add(a, _consts[18]))
	if gU != A {
		goto aE
	}
	gV = 0
	*(*int32)(unsafe.Add(a, _consts[19])) = gV
aE:
	gW = *(*int32)(unsafe.Add(a, _consts[20]))
	if gW != A {
		goto aF
	}
	gX = 0
	*(*int32)(unsafe.Add(a, _consts[21])) = gX
aF:
	gY = *(*int32)(unsafe.Add(a, _consts[22]))
	if gY != A {
		goto aG
	}
	gZ = 0
	*(*int32)(unsafe.Add(a, _consts[23])) = gZ
aG:
	g0 = *(*int32)(unsafe.Add(a, _consts[24]))
	if g0 != A {
		goto K
	}
	g1 = 0
	*(*int32)(unsafe.Add(a, _consts[25])) = g1
K:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aX
	*(*float64)(unsafe.Add(a, uint32(l0))) = aZ
	m.G0 = b + 5296
	return
a:
	return
an:
	du = int32(*(*uint16)(unsafe.Add(a, uint32(a1))))
	dv = 0
	dw = *(*int32)(unsafe.Add(a, _consts[1]))
	dx = *(*int32)(unsafe.Add(a, _consts[7]))
	dy = *(*int32)(unsafe.Add(a, uint32(dw+dx+X*24)+8))
	am = dy + 8
	cW = cU
	an = Q
	Z = X
	ao = du
	goto ao
ap:
	a2 = d + an
	ap = d + base.I32_trunc_sat_f64_u(cW)
	dA = 0
	dB = *(*int32)(unsafe.Add(a, _consts[9]))
	a3 = dB + 338
	bF = 0
	aa = am
	t = dA
	j = float64(0)
	g = 195
	k = bF
	aq = d
	l = bF
aH:
	if Z != 65536 {
		goto aI
	}
	dC = *(*int32)(unsafe.Add(a, uint32(ap)))
	if uint32(dC) <= uint32(t) {
		goto p
	}
	dD = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	if uint32(dD) <= uint32(t) {
		goto p
	}
	dE = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	I = *(*int64)(unsafe.Add(a, uint32(aq+dE)))
	if I == 0 {
		goto p
	}
	if 18444492273895866367 < uint64(I) {
		goto aJ
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = I
q:
	he = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = he
	hf = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = hf
aK:
	dH = int32(*(*uint16)(unsafe.Add(a, uint32(a2)+6)))
	if Z == dH {
		goto g
	}
	if bE != 7 {
		goto aL
	}
	dI = *(*int32)(unsafe.Add(a, _consts[8]))
	if dI == dz {
		goto g
	}
aL:
	hg = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = hg
	hh = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = hh
	hi = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = hi
	hj = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = hj
	Fn1877(m, b+2736, b+2192, b+2176)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	bI = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	if 1 < uint64(bI+-1) {
		goto aM
	}
	cX = *(*float64)(unsafe.Add(a, uint32(b)+2736))
	cY = float64(0)
	if base.F64_gt(cX, cY)|base.F64_lt(cX, cY) == 1 {
		goto g
	}
	r = j
	n = g
	o = k
	s = l
c:
	bm = aa + 12
	bn = t + 1
	if ao != bn {
		aa = bm
		t = bn
		j = r
		g = n
		k = o
		aq = aq + 8
		l = s
		goto aH
	}
	bo = bm
	c9 = r
	aT = n
	cs = o
	goto aq
p:
	bH = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = bH
	goto q
aI:
	ar = d + aa
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(ar+8))))
	if dF&4 == 0 {
		r = j
		n = g
		o = k
		s = l
		goto c
	}
	bG = int64(*(*uint8)(unsafe.Add(a, uint32(ar+9))))
	if bG == 5 {
		r = j
		n = g
		o = k
		s = l
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = bG
	dG = *(*int32)(unsafe.Add(a, uint32(ar+4)))
	*(*float64)(unsafe.Add(a, uint32(b)+3168)) = base.F64_convert_i32_u(dG)
	goto aK
aJ:
	if I&4398046511104 != 0 {
		a4 = b + 2752
		*(*int64)(unsafe.Add(a, uint32(a4)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(a4))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(I)), float64(2.251799813685248e+15))
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = int64(uint64(I)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2752)) = base.F64_convert_i32_u(base.I32_wrap_i64(I))
	goto q
g:
	hm = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = hm
	hn = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = hn
	ho = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = ho
	hp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = hp
	hq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = hq
	hr = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = hr
	Fn3806(m, b+3088, b+2144, 84000, 1674008)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = bK
	hs = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	ht = *(*int64)(unsafe.Add(a, uint32(l2)))
	hu = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = hu
	hv = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = hv
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = ht
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = hs
	Fn2464(m, b+3136, b+2128, b+2112, b+2096)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	bL = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	if 1 < uint64(bL+-1) {
		goto aN
	}
	cZ = *(*float64)(unsafe.Add(a, uint32(b)+3136))
	c0 = float64(0)
	if base.F64_gt(cZ, c0)|base.F64_lt(cZ, c0) == 1 {
		goto L
	}
	r = j
	n = g
	o = k
	s = l
	goto c
aM:
	if bI == 0 {
		r = j
		n = g
		o = k
		s = l
		goto c
	}
	hk = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = hk
	hl = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = hl
	dK = Fn3680(m, b+2160)
	a = m.M
	if dK == 0 {
		r = j
		n = g
		o = k
		s = l
		goto c
	}
	goto g
L:
	hy = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = hy
	hz = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = hz
	Fn1539(m, b+2720, b+2064)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	hA = *(*int64)(unsafe.Add(a, uint32(b)+3216))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = hA
	hB = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = hB
	hC = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = hC
	hD = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = hD
	Fn1538(m, b+2752, b+2048, b+2032)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	hE = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if hE == 1 {
		a5 = l4
		goto aO
	}
	hF = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = hF
	hG = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = hG
	Fn1523(m, b+2752, b+2016)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	a5 = b + 2752
aO:
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = 1
	c1 = *(*float64)(unsafe.Add(a, uint32(a5)))
	c2 = base.F64_sub(float64(120), base.F64_add(c1, c1))
	*(*float64)(unsafe.Add(a, uint32(b)+3104)) = c2
	B = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	a6 = base.I32_wrap_i64(B)
	if a6 != 72 {
		goto aP
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = 1
	mS = *(*float64)(unsafe.Add(a, uint32(b)+3152))
	dR = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(mS))))
	*(*float64)(unsafe.Add(a, uint32(b)+3088)) = base.F64_convert_i32_u(dR)
	as = b + 3088
M:
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = 1
	mT = *(*float64)(unsafe.Add(a, uint32(as)))
	*(*float64)(unsafe.Add(a, uint32(b)+3120)) = base.F64_add(base.F64_sub(c2, mT), float64(-2))
	at = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if at == 72 {
		goto aQ
	}
	if at != 7 {
		goto aR
	}
	mU = *(*float64)(unsafe.Add(a, uint32(l2)))
	if an != base.I32_trunc_sat_f64_u(mU) {
		goto d
	}
	dU = int32(*(*uint16)(unsafe.Add(a, uint32(a2)+6)))
	if Z != dU {
		goto d
	}
	au = d + aa
	dV = *(*int32)(unsafe.Add(a, uint32(au+4)))
	mV = *(*float64)(unsafe.Add(a, uint32(b)+3152))
	if dV != base.I32_trunc_sat_f64_u(mV) {
		goto d
	}
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(au+9))))
	if a6 != dW {
		goto d
	}
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(au+8))))
	if dX&1 != 0 {
		goto d
	}
	hM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = hM
	hN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = hN
	O = b + 3104
	dY = m.G0
	e = dY - 48
	m.G0 = e
	a7 = *(*int32)(unsafe.Add(a, _consts[1]))
	mW = *(*float64)(unsafe.Add(a, uint32(b+1920)))
	a8 = a7 + base.I32_trunc_sat_f64_u(mW)
	dZ = *(*int32)(unsafe.Add(a, uint32(a8)+12))
	av = a7 + dZ
	d0 = int32(*(*uint16)(unsafe.Add(a, uint32(a8)+6)))
	if d0 != 0 {
		goto aS
	}
	a9 = av + t*20
	c3 = *(*float64)(unsafe.Add(a, uint32(a9)+8))
	S = int64(*(*uint8)(unsafe.Add(a, uint32(a9)+17)))
	if S != 58 {
		goto aT
	}
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = S
	*(*float64)(unsafe.Add(a, uint32(e)+16)) = c3
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = S
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = S
	bN = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = bN
	*(*int64)(unsafe.Add(a, uint32(e))) = bN
	Fn3784(m, e+32, e)
	a = m.M
	hO = *(*int64)(unsafe.Add(a, uint32(e)+40))
	*(*int64)(unsafe.Add(a, uint32(O)+8)) = hO
	hP = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(O))) = hP
N:
	m.G0 = e + 48
aU:
	if l == 6 {
		aO = k
		goto aV
	}
	d8 = 0
	be = Fn3674(m, d8, 6)
	a = m.M
	d9 = *(*int32)(unsafe.Add(a, _consts[1]))
	bf = be + d9
	*(*int32)(unsafe.Add(a, uint32(bf)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(bf))) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+3040)) = base.F64_convert_i32_u(be)
	aO = 6
aV:
	C = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = C
	ig = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = ig
	ih = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = ih
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = C
	ii = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = ii
	ij = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = ij
	ik = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = ik
	il = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = il
	Fn573(m, b+3072, b+1840, l1, b+1824, b+1808, b+1792, b+1776)
	a = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	im = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = im
	in = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = in
	io = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = io
	ip = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = ip
	Fn3806(m, b+2752, b+1760, 84000, 1674080)
	a = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	aP = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = aP
	iq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = iq
	ir = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = ir
	is = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = is
	it = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = it
	Fn2464(m, b+2752, b+1744, b+1728, b+1712)
	a = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	aR = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = aR
	iu = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = iu
	if 1 < uint64(aR+-1) {
		goto aW
	}
	c4 = *(*float64)(unsafe.Add(a, uint32(b)+3104))
	c5 = float64(0)
	if base.F64_gt(c4, c5)|base.F64_lt(c4, c5) == 1 {
		goto O
	}
P:
	j8 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = j8
	j9 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = j9
	Fn567(m, b+2752, b+944)
	a = m.M
	fa = m.ExcPending
	if fa != 0 {
		goto a
	}
	ce = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = ce
	ka = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = ka
	if ce != 1 {
		goto Q
	}
	if B != 1 {
		goto Q
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = 1
	ne = *(*float64)(unsafe.Add(a, uint32(b)+3056))
	nf = *(*float64)(unsafe.Add(a, uint32(b)+3152))
	*(*float64)(unsafe.Add(a, uint32(b)+3024)) = base.F64_add(ne, nf)
r:
	kk = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = kk
	kl = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = kl
aX:
	ci = 4676936535977754624
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = ci
	cj = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = cj
	km = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = km
	kn = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = kn
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = ci
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = cj
	Fn1710(m, b+2752, b+864, b+848)
	a = m.M
	fd = m.ExcPending
	if fd != 0 {
		goto a
	}
	ck = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = ck
	ko = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = ko
	if ck != 1 {
		goto R
	}
	kp = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	if kp != 1 {
		goto R
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = 1
	nh = *(*float64)(unsafe.Add(a, uint32(b)+2992))
	ni = *(*float64)(unsafe.Add(a, uint32(b)+3072))
	*(*float64)(unsafe.Add(a, uint32(b)+2976)) = base.F64_add(nh, ni)
s:
	kz = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = kz
	kA = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = kA
aY:
	co = 4684238942453628928
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = co
	cp = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = cp
	kB = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = kB
	kC = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = kC
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = co
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = cp
	Fn1710(m, b+2752, b+768, b+752)
	a = m.M
	fg = m.ExcPending
	if fg != 0 {
		goto a
	}
	aS = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = aS
	kD = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = kD
	if g&4294967167 != 67 {
		goto aZ
	}
	if aS&4294967167 != 67 {
		goto t
	}
	kE = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = kE
	kF = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = kF
	kG = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = kG
	kH = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = kH
	Fn3780(m, b+2752, b+704, b+688)
	a = m.M
	kI = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = kI
	kJ = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = kJ
S:
	kQ = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = kQ
	ah = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = ah
	aY = *(*float64)(unsafe.Add(a, uint32(b)+3232))
	if ah&-129 != 67 {
		goto T
	}
	w = base.I32_trunc_sat_f64_u(aY)
	fi = *(*int32)(unsafe.Add(a, _consts[10]))
	if fi != w {
		goto a0
	}
	fj = 0
	*(*int32)(unsafe.Add(a, _consts[11])) = fj
a0:
	fk = *(*int32)(unsafe.Add(a, _consts[12]))
	if fk != w {
		goto a1
	}
	fl = 0
	*(*int32)(unsafe.Add(a, _consts[13])) = fl
a1:
	fm = *(*int32)(unsafe.Add(a, _consts[14]))
	if fm != w {
		goto a2
	}
	fn = 0
	*(*int32)(unsafe.Add(a, _consts[15])) = fn
a2:
	fo = *(*int32)(unsafe.Add(a, _consts[16]))
	if fo != w {
		goto a3
	}
	fp = 0
	*(*int32)(unsafe.Add(a, _consts[17])) = fp
a3:
	fq = *(*int32)(unsafe.Add(a, _consts[18]))
	if fq != w {
		goto a4
	}
	fr = 0
	*(*int32)(unsafe.Add(a, _consts[19])) = fr
a4:
	fs = *(*int32)(unsafe.Add(a, _consts[20]))
	if fs != w {
		goto a5
	}
	ft = 0
	*(*int32)(unsafe.Add(a, _consts[21])) = ft
a5:
	fu = *(*int32)(unsafe.Add(a, _consts[22]))
	if fu != w {
		goto a6
	}
	fv = 0
	*(*int32)(unsafe.Add(a, _consts[23])) = fv
a6:
	fw = *(*int32)(unsafe.Add(a, _consts[24]))
	if fw != w {
		goto T
	}
	fx = 0
	*(*int32)(unsafe.Add(a, _consts[25])) = fx
T:
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = ah
	*(*float64)(unsafe.Add(a, uint32(b)+3088)) = aY
	c8 = aY
	cq = ah
	cr = aO
a7:
	r = c8
	n = cq
	o = cr
	s = 6
	goto c
aN:
	if bL == 0 {
		r = j
		n = g
		o = k
		s = l
		goto c
	}
	hw = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = hw
	hx = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = hx
	dN = Fn3680(m, b+2080)
	a = m.M
	if dN == 0 {
		r = j
		n = g
		o = k
		s = l
		goto c
	}
	goto L
aP:
	hH = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = hH
	hI = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = hI
	Fn2465(m, b+2752, b+2000)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	bM = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = bM
	hJ = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = hJ
	if bM == 1 {
		as = b + 3088
		goto M
	}
	hK = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = hK
	hL = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = hL
	Fn1523(m, b+2752, b+1984)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	as = b + 2752
	goto M
h:
	id = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = id
	ie = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = ie
	goto aU
i:
	bP = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = bP
	h9 = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = h9
	if base.I32_wrap_i64(bP) != 0 {
		goto a8
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2704)) = base.F64_convert_i32_u(bc)
	bQ = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = bQ
	ia = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = ia
	Fn2157(m, b+3056, b+1936, F)
	a = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
a8:
	ib = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = ib
	ic = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = ic
	goto h
u:
	bO = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = bO
	goto i
d:
	h3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = h3
	h4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = h4
	h5 = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = h5
	h6 = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = h6
	Fn2471(m, b+2752, b+1904, b+1888)
	a = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	h7 = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = h7
	h8 = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = h8
	goto h
aR:
	if B != 1 {
		goto d
	}
	if at&-129 != 67 {
		goto d
	}
	hX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = hX
	hY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = hY
	hZ = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = hZ
	h0 = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = h0
	Fn1679(m, b+2752, b+1872, b+1856)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	h1 = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = h1
	h2 = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = h2
	goto h
aQ:
	if B != 1 {
		goto d
	}
	U = *(*float64)(unsafe.Add(a, uint32(b)+3152))
	if base.F64_gt(U, float64(-1)) == 0 {
		goto U
	}
	if base.F64_lt(U, float64(4.294967296e+09)) == 0 {
		goto U
	}
	F = base.I32_trunc_sat_f64_u(U)
a9:
	if 2147483646 < uint32(F) {
		goto V
	}
	if base.F64_ne(U, base.F64_convert_i32_u(F)) != 0 {
		goto V
	}
	mY = *(*float64)(unsafe.Add(a, uint32(l2)))
	bc = base.I32_trunc_sat_f64_u(mY)
	aw = d + bc
	d1 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if uint32(d1) <= uint32(F) {
		goto u
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	if uint32(d2) <= uint32(F) {
		goto u
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	J = *(*int64)(unsafe.Add(a, uint32(d+d3+F<<3)))
	if J == 0 {
		goto u
	}
	if 18444492273895866367 < uint64(J) {
		goto ba
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = J
	goto i
aS:
	ba = t << 3
	hQ = int64(*(*uint8)(unsafe.Add(a, uint32(av+t+ba&-64))))
	*(*int64)(unsafe.Add(a, uint32(O)+8)) = hQ
	mX = *(*float64)(unsafe.Add(a, uint32(av+ba+t&-8+8)))
	*(*float64)(unsafe.Add(a, uint32(O))) = mX
	goto N
aT:
	*(*int64)(unsafe.Add(a, uint32(O)+8)) = S
	*(*float64)(unsafe.Add(a, uint32(O))) = c3
	goto N
U:
	if base.F64_gt(U, float64(0)) != 0 {
		goto bb
	}
	bb = 0
bc:
	F = bb
	goto a9
bb:
	bb = -1
	goto bc
V:
	hR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = hR
	hS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = hS
	hT = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = hT
	hU = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = hU
	Fn2471(m, b+2752, b+1968, b+1952)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	hV = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = hV
	hW = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = hW
	goto h
ba:
	if J&4398046511104 != 0 {
		bd = b + 2752
		*(*int64)(unsafe.Add(a, uint32(bd)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(bd))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(J)), float64(2.251799813685248e+15))
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = int64(uint64(J)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2752)) = base.F64_convert_i32_u(base.I32_wrap_i64(J))
	goto i
O:
	bg = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bg != 72 {
		goto bd
	}
	if B != 1 {
		goto v
	}
	V = *(*float64)(unsafe.Add(a, uint32(b)+3152))
	if base.F64_gt(V, float64(-1)) == 0 {
		goto W
	}
	if base.F64_lt(V, float64(4.294967296e+09)) == 0 {
		goto W
	}
	G = base.I32_trunc_sat_f64_u(V)
be:
	if 2147483646 < uint32(G) {
		goto X
	}
	if base.F64_ne(V, base.F64_convert_i32_u(G)) != 0 {
		goto X
	}
	mZ = *(*float64)(unsafe.Add(a, uint32(l3)))
	bi = base.I32_trunc_sat_f64_u(mZ)
	ax = d + bi
	ee = *(*int32)(unsafe.Add(a, uint32(ax)))
	if uint32(ee) <= uint32(G) {
		goto w
	}
	ef = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	if uint32(ef) <= uint32(G) {
		goto w
	}
	eg = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	K = *(*int64)(unsafe.Add(a, uint32(d+eg+G<<3)))
	if K == 0 {
		goto w
	}
	if 18444492273895866367 < uint64(K) {
		goto bf
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = K
x:
	bS = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = bS
	iP = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = iP
	if base.I32_wrap_i64(bS) != 0 {
		goto bg
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2656)) = base.F64_convert_i32_u(bi)
	bT = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = bT
	iQ = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = iQ
	Fn2157(m, b+3024, b+1584, G)
	a = m.M
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
bg:
	iR = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = iR
	iS = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = iS
y:
	if aO == 6 {
		goto bh
	}
	el = 0
	bk = Fn3674(m, el, 6)
	a = m.M
	em = *(*int32)(unsafe.Add(a, _consts[1]))
	bl = bk + em
	*(*int32)(unsafe.Add(a, uint32(bl)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(bl))) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+3040)) = base.F64_convert_i32_u(bk)
bh:
	D = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = D
	iT = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = iT
	iU = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = iU
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = D
	iV = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = iV
	iW = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = iW
	iX = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = iX
	iY = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = iY
	Fn573(m, b+2752, b+1568, l1, b+1552, b+1536, b+1520, b+1504)
	a = m.M
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	iZ = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = iZ
	i0 = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = i0
	i1 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = i1
	i2 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = i2
	Fn567(m, b+2752, b+1488)
	a = m.M
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	bU = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = bU
	i3 = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = i3
	if bU != 1 {
		goto Y
	}
	if B != 1 {
		goto Y
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = 1
	m0 = *(*float64)(unsafe.Add(a, uint32(b)+3024))
	m1 = *(*float64)(unsafe.Add(a, uint32(b)+3152))
	*(*float64)(unsafe.Add(a, uint32(b)+3008)) = base.F64_add(m0, m1)
z:
	ja = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = ja
	jb = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = jb
bi:
	bX = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = bX
	jc = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = jc
	jd = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = jd
	bY = 4676936535977754624
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = bX
	Fn1710(m, b+2976, b+1408, b+1392)
	a = m.M
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	je = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	if je != 1 {
		goto Z
	}
	jf = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	if jf != 1 {
		goto Z
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = 1
	m3 = *(*float64)(unsafe.Add(a, uint32(b)+2976))
	m4 = *(*float64)(unsafe.Add(a, uint32(b)+3072))
	*(*float64)(unsafe.Add(a, uint32(b)+2960)) = base.F64_add(m3, m4)
A:
	jm = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = jm
	jn = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = jn
bj:
	b1 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = b1
	jo = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = jo
	jp = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = jp
	b2 = 4684238942453628928
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = b1
	Fn1710(m, b+2928, b+1312, b+1296)
	a = m.M
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	if g&4294967167 != 67 {
		goto bk
	}
	if b3&4294967167 != 67 {
		goto B
	}
	jq = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = jq
	jr = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = jr
	js = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = js
	jt = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = jt
	Fn3780(m, b+2912, b+1248, b+1232)
	a = m.M
aa:
	jA = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = jA
	ae = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = ae
	c6 = *(*float64)(unsafe.Add(a, uint32(b)+3232))
	if ae&-129 != 67 {
		goto ab
	}
	u = base.I32_trunc_sat_f64_u(c6)
	ew = *(*int32)(unsafe.Add(a, _consts[10]))
	if ew != u {
		goto bl
	}
	ex = 0
	*(*int32)(unsafe.Add(a, _consts[11])) = ex
bl:
	ey = *(*int32)(unsafe.Add(a, _consts[12]))
	if ey != u {
		goto bm
	}
	ez = 0
	*(*int32)(unsafe.Add(a, _consts[13])) = ez
bm:
	eA = *(*int32)(unsafe.Add(a, _consts[14]))
	if eA != u {
		goto bn
	}
	eB = 0
	*(*int32)(unsafe.Add(a, _consts[15])) = eB
bn:
	eC = *(*int32)(unsafe.Add(a, _consts[16]))
	if eC != u {
		goto bo
	}
	eD = 0
	*(*int32)(unsafe.Add(a, _consts[17])) = eD
bo:
	eE = *(*int32)(unsafe.Add(a, _consts[18]))
	if eE != u {
		goto bp
	}
	eF = 0
	*(*int32)(unsafe.Add(a, _consts[19])) = eF
bp:
	eG = *(*int32)(unsafe.Add(a, _consts[20]))
	if eG != u {
		goto bq
	}
	eH = 0
	*(*int32)(unsafe.Add(a, _consts[21])) = eH
bq:
	eI = *(*int32)(unsafe.Add(a, _consts[22]))
	if eI != u {
		goto br
	}
	eJ = 0
	*(*int32)(unsafe.Add(a, _consts[23])) = eJ
br:
	eK = *(*int32)(unsafe.Add(a, _consts[24]))
	if eK != u {
		goto ab
	}
	eL = 0
	*(*int32)(unsafe.Add(a, _consts[25])) = eL
ab:
	jB = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = jB
	jC = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = jC
	Fn568(m, b+2896, b+1216)
	a = m.M
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
	jD = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	if jD != 1 {
		goto ac
	}
	if B != 1 {
		goto ac
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = 1
	m7 = *(*float64)(unsafe.Add(a, uint32(b)+2896))
	m8 = *(*float64)(unsafe.Add(a, uint32(b)+3152))
	*(*float64)(unsafe.Add(a, uint32(b)+2880)) = base.F64_add(m7, m8)
C:
	jK = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = jK
	jL = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = jL
bs:
	b6 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = b6
	jM = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = jM
	jN = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = jN
	b7 = 4676936535977754624
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = b6
	Fn1710(m, b+2848, b+1136, b+1120)
	a = m.M
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
	jO = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	if jO != 1 {
		goto ad
	}
	jP = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	if jP != 1 {
		goto ad
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = 1
	na = *(*float64)(unsafe.Add(a, uint32(b)+2848))
	nb = *(*float64)(unsafe.Add(a, uint32(b)+3120))
	*(*float64)(unsafe.Add(a, uint32(b)+2832)) = base.F64_add(na, nb)
D:
	jW = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = jW
	jX = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = jX
bt:
	ca = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = ca
	jY = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = jY
	jZ = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = jZ
	cb = 4684238942453628928
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = cb
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = cb
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = ca
	Fn1710(m, b+2800, b+1040, b+1024)
	a = m.M
	eS = m.ExcPending
	if eS != 0 {
		goto a
	}
	cc = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	if ae&4294967167 != 67 {
		goto bu
	}
	if cc&4294967167 != 67 {
		goto E
	}
	j0 = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = j0
	j1 = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = j1
	j2 = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = j2
	j3 = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = j3
	Fn3780(m, b+2752, b+976, b+960)
	a = m.M
bv:
	af = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	ak = *(*float64)(unsafe.Add(a, uint32(b)+2752))
	*(*float64)(unsafe.Add(a, uint32(b)+3232)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = af
	if af&-129 != 67 {
		al = ak
		ag = af
		goto ae
	}
	v = base.I32_trunc_sat_f64_u(ak)
	eU = *(*int32)(unsafe.Add(a, _consts[10]))
	if eU != v {
		goto bw
	}
	eV = 0
	*(*int32)(unsafe.Add(a, _consts[11])) = eV
bw:
	eW = *(*int32)(unsafe.Add(a, _consts[12]))
	if eW != v {
		goto bx
	}
	eX = 0
	*(*int32)(unsafe.Add(a, _consts[13])) = eX
bx:
	eY = *(*int32)(unsafe.Add(a, _consts[14]))
	if eY != v {
		goto by
	}
	eZ = 0
	*(*int32)(unsafe.Add(a, _consts[15])) = eZ
by:
	e0 = *(*int32)(unsafe.Add(a, _consts[16]))
	if e0 != v {
		goto bz
	}
	e1 = 0
	*(*int32)(unsafe.Add(a, _consts[17])) = e1
bz:
	e2 = *(*int32)(unsafe.Add(a, _consts[18]))
	if e2 != v {
		goto bA
	}
	e3 = 0
	*(*int32)(unsafe.Add(a, _consts[19])) = e3
bA:
	e4 = *(*int32)(unsafe.Add(a, _consts[20]))
	if e4 != v {
		goto bB
	}
	e5 = 0
	*(*int32)(unsafe.Add(a, _consts[21])) = e5
bB:
	e6 = *(*int32)(unsafe.Add(a, _consts[22]))
	if e6 != v {
		goto bC
	}
	e7 = 0
	*(*int32)(unsafe.Add(a, _consts[23])) = e7
bC:
	e8 = *(*int32)(unsafe.Add(a, _consts[24]))
	if e8 != v {
		goto bD
	}
	e9 = 0
	*(*int32)(unsafe.Add(a, _consts[25])) = e9
bD:
	al = ak
	ag = af
ae:
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = ag
	*(*float64)(unsafe.Add(a, uint32(b)+3088)) = al
	c8 = al
	cq = ag
	cr = 6
	goto a7
aW:
	if aR == 0 {
		goto P
	}
	iv = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = iv
	iw = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = iw
	ed = Fn3680(m, b+1696)
	a = m.M
	if ed == 0 {
		goto P
	}
	goto O
w:
	bR = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = bR
	goto x
v:
	iJ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = iJ
	iK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = iK
	iL = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = iL
	iM = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = iM
	Fn2471(m, b+2752, b+1648, b+1632)
	a = m.M
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	iN = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = iN
	iO = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = iO
	goto y
bd:
	if bg&-129 != 67 {
		goto v
	}
	if B != 1 {
		goto v
	}
	iD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = iD
	iE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = iE
	iF = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = iF
	iG = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = iG
	Fn1679(m, b+2752, b+1680, b+1664)
	a = m.M
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	iH = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = iH
	iI = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = iI
	goto y
W:
	if base.F64_gt(V, float64(0)) != 0 {
		goto bE
	}
	bh = 0
bF:
	G = bh
	goto be
bE:
	bh = -1
	goto bF
X:
	ix = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = ix
	iy = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = iy
	iz = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = iz
	iA = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = iA
	Fn2471(m, b+2752, b+1616, b+1600)
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	iB = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = iB
	iC = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = iC
	goto y
bf:
	if K&4398046511104 != 0 {
		bj = b + 2752
		*(*int64)(unsafe.Add(a, uint32(bj)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(bj))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(K)), float64(2.251799813685248e+15))
		goto x
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = int64(uint64(K)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2752)) = base.F64_convert_i32_u(base.I32_wrap_i64(K))
	goto x
Y:
	i4 = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = i4
	i5 = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = i5
	i6 = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = i6
	i7 = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = i7
	Fn1974(m, b+3008, b+1472, b+1456)
	a = m.M
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(b)+3016))
	if ay < 6 {
		goto z
	}
	m2 = *(*float64)(unsafe.Add(a, uint32(b)+3008))
	if base.B2i32(ay == 7)&base.B2i32(base.I32_trunc_sat_f64_u(m2) == 0) != 0 {
		goto z
	}
	if ay|128 == 195 {
		goto z
	}
	bV = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = bV
	i8 = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = i8
	i9 = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = i9
	bW = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = bW
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = bW
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = bV
	Fn1765(m, b+2992, b+1440, b+1424)
	a = m.M
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	goto bi
Z:
	jg = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = jg
	jh = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = jh
	ji = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = ji
	jj = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = jj
	Fn1974(m, b+2960, b+1376, b+1360)
	a = m.M
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(b)+2968))
	if az < 6 {
		goto A
	}
	m5 = *(*float64)(unsafe.Add(a, uint32(b)+2960))
	if base.B2i32(az == 7)&base.B2i32(base.I32_trunc_sat_f64_u(m5) == 0) != 0 {
		goto A
	}
	if az|128 == 195 {
		goto A
	}
	bZ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = bZ
	jk = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = jk
	jl = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = jl
	b0 = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = b0
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = b0
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = bZ
	Fn1765(m, b+2944, b+1344, b+1328)
	a = m.M
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	goto bj
B:
	ju = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = ju
	jv = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = jv
	jw = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = jw
	jx = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = jx
	Fn1593(m, b+2752, b+1280, b+1264)
	a = m.M
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	jy = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = jy
	jz = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = jz
	goto aa
bk:
	if g != 1 {
		goto B
	}
	if b3 != 1 {
		goto B
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = 1
	m6 = *(*float64)(unsafe.Add(a, uint32(b)+2928))
	*(*float64)(unsafe.Add(a, uint32(b)+2912)) = base.F64_add(j, m6)
	goto aa
ac:
	jE = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = jE
	jF = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = jF
	jG = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = jG
	jH = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = jH
	Fn1974(m, b+2880, b+1200, b+1184)
	a = m.M
	eN = m.ExcPending
	if eN != 0 {
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(b)+2888))
	if aA < 6 {
		goto C
	}
	m9 = *(*float64)(unsafe.Add(a, uint32(b)+2880))
	if base.B2i32(aA == 7)&base.B2i32(base.I32_trunc_sat_f64_u(m9) == 0) != 0 {
		goto C
	}
	if aA|128 == 195 {
		goto C
	}
	b4 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = b4
	jI = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = jI
	jJ = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = jJ
	b5 = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = b5
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = b5
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = b4
	Fn1765(m, b+2864, b+1168, b+1152)
	a = m.M
	eO = m.ExcPending
	if eO != 0 {
		goto a
	}
	goto bs
ad:
	jQ = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = jQ
	jR = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = jR
	jS = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = jS
	jT = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = jT
	Fn1974(m, b+2832, b+1104, b+1088)
	a = m.M
	eQ = m.ExcPending
	if eQ != 0 {
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(b)+2840))
	if aB < 6 {
		goto D
	}
	nc = *(*float64)(unsafe.Add(a, uint32(b)+2832))
	if base.B2i32(aB == 7)&base.B2i32(base.I32_trunc_sat_f64_u(nc) == 0) != 0 {
		goto D
	}
	if aB|128 == 195 {
		goto D
	}
	b8 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = b8
	jU = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = jU
	jV = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = jV
	b9 = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = b9
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = b9
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = b8
	Fn1765(m, b+2816, b+1072, b+1056)
	a = m.M
	eR = m.ExcPending
	if eR != 0 {
		goto a
	}
	goto bt
E:
	j4 = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = j4
	j5 = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = j5
	j6 = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = j6
	j7 = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = j7
	Fn1593(m, b+2752, b+1008, b+992)
	a = m.M
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
	goto bv
bu:
	if ae != 1 {
		goto E
	}
	if cc != 1 {
		goto E
	}
	cd = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = cd
	nd = *(*float64)(unsafe.Add(a, uint32(b)+2800))
	c7 = base.F64_add(c6, nd)
	*(*float64)(unsafe.Add(a, uint32(b)+3232)) = c7
	al = c7
	ag = cd
	goto ae
Q:
	kb = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = kb
	kc = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = kc
	kd = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = kd
	ke = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = ke
	Fn1974(m, b+2752, b+928, b+912)
	a = m.M
	fb = m.ExcPending
	if fb != 0 {
		goto a
	}
	cf = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = cf
	kf = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = kf
	aC = base.I32_wrap_i64(cf)
	if aC < 6 {
		goto r
	}
	ng = *(*float64)(unsafe.Add(a, uint32(b)+3024))
	if base.B2i32(aC == 7)&base.B2i32(base.I32_trunc_sat_f64_u(ng) == 0) != 0 {
		goto r
	}
	if aC|128 == 195 {
		goto r
	}
	cg = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = cg
	ch = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = ch
	kg = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = kg
	kh = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = kh
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = cg
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = ch
	Fn1765(m, b+2752, b+896, b+880)
	a = m.M
	fc = m.ExcPending
	if fc != 0 {
		goto a
	}
	ki = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = ki
	kj = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = kj
	goto aX
R:
	kq = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = kq
	kr = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = kr
	ks = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = ks
	kt = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = kt
	Fn1974(m, b+2752, b+832, b+816)
	a = m.M
	fe = m.ExcPending
	if fe != 0 {
		goto a
	}
	cl = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = cl
	ku = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = ku
	aD = base.I32_wrap_i64(cl)
	if aD < 6 {
		goto s
	}
	nj = *(*float64)(unsafe.Add(a, uint32(b)+2976))
	if base.B2i32(aD == 7)&base.B2i32(base.I32_trunc_sat_f64_u(nj) == 0) != 0 {
		goto s
	}
	if aD|128 == 195 {
		goto s
	}
	cm = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = cm
	cn = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = cn
	kv = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = kv
	kw = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = kw
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = cm
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = cn
	Fn1765(m, b+2752, b+800, b+784)
	a = m.M
	ff = m.ExcPending
	if ff != 0 {
		goto a
	}
	kx = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = kx
	ky = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = ky
	goto aY
t:
	kK = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = kK
	kL = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = kL
	kM = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = kM
	kN = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = kN
	Fn1593(m, b+2752, b+736, b+720)
	a = m.M
	fh = m.ExcPending
	if fh != 0 {
		goto a
	}
	kO = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = kO
	kP = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = kP
	goto S
aZ:
	if g != 1 {
		goto t
	}
	if aS != 1 {
		goto t
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = 1
	nk = *(*float64)(unsafe.Add(a, uint32(b)+2944))
	*(*float64)(unsafe.Add(a, uint32(b)+2928)) = base.F64_add(j, nk)
	goto S
ar:
	fG = int32(*(*uint16)(unsafe.Add(a, uint32(bp))))
	fH = 0
	fI = *(*int32)(unsafe.Add(a, _consts[1]))
	fJ = *(*int32)(unsafe.Add(a, _consts[7]))
	fK = *(*int32)(unsafe.Add(a, uint32(fI+fJ+ab*24)+8))
	aE = fG
	bq = fK + 8
	aF = R
	ad = ab
	goto as
n:
	cw = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = cw
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = cw
	goto o
av:
	fR = int32(*(*uint8)(unsafe.Add(a, uint32(y+-1))))
	if fR&4 == 0 {
		i = h
		q = p
		goto b
	}
	cv = int64(*(*uint8)(unsafe.Add(a, uint32(y))))
	if cv == 5 {
		i = h
		q = p
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = cv
	fS = *(*int32)(unsafe.Add(a, uint32(y+-5)))
	*(*float64)(unsafe.Add(a, uint32(b)+3168)) = base.F64_convert_i32_u(fS)
	goto ax
aw:
	if L&4398046511104 != 0 {
		bs = b + 2752
		*(*int64)(unsafe.Add(a, uint32(bs)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(bs))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(L)), float64(2.251799813685248e+15))
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = int64(uint64(L)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2752)) = base.F64_convert_i32_u(base.I32_wrap_i64(L))
	goto o
f:
	k6 = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = k6
	k7 = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = k7
	cy = *(*int64)(unsafe.Add(a, uint32(b)+3216))
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = cz
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = cy
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = cz
	Fn3806(m, b+2752, b+592, 84000, 1674152)
	a = m.M
	fX = m.ExcPending
	if fX != 0 {
		goto a
	}
	aU = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aU
	k8 = *(*int64)(unsafe.Add(a, uint32(b)+3216))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = k8
	k9 = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = k9
	la = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = la
	lb = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = lb
	Fn2464(m, b+2752, b+576, b+560, b+544)
	a = m.M
	fY = m.ExcPending
	if fY != 0 {
		goto a
	}
	ai = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = ai
	cA = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = cA
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = cA
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = ai
	if 1 < uint64(ai+-1) {
		goto bG
	}
	dc = *(*float64)(unsafe.Add(a, uint32(b)+3136))
	dd = float64(0)
	if base.F64_gt(dc, dd)|base.F64_lt(dc, dd) == 1 {
		goto af
	}
	i = h
	q = p
	goto b
az:
	if cx == 0 {
		i = h
		q = p
		goto b
	}
	k4 = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = k4
	k5 = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = k5
	fW = Fn3680(m, b+608)
	a = m.M
	if fW == 0 {
		i = h
		q = p
		goto b
	}
	goto f
af:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+3224))
	if aI == 72 {
		goto bH
	}
	if aI != 7 {
		goto bI
	}
	no = *(*float64)(unsafe.Add(a, uint32(b)+3216))
	if aF != base.I32_trunc_sat_f64_u(no) {
		goto e
	}
	f0 = int32(*(*uint16)(unsafe.Add(a, uint32(br)+6)))
	if ad != f0 {
		goto e
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(y+-5)))
	np = *(*float64)(unsafe.Add(a, uint32(b)+2784))
	if f1 != base.I32_trunc_sat_f64_u(np) {
		goto e
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(b)+2792))
	f3 = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if f2 != f3 {
		goto e
	}
	f4 = int32(*(*uint8)(unsafe.Add(a, uint32(y+-1))))
	if f4&1 != 0 {
		goto e
	}
	le = *(*int64)(unsafe.Add(a, uint32(b)+3216))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = le
	lf = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = lf
	P = b + 2752
	f5 = m.G0
	f = f5 - 48
	m.G0 = f
	bt = *(*int32)(unsafe.Add(a, _consts[1]))
	nq = *(*float64)(unsafe.Add(a, uint32(b+464)))
	bu = bt + base.I32_trunc_sat_f64_u(nq)
	f6 = *(*int32)(unsafe.Add(a, uint32(bu)+12))
	aJ = bt + f6
	f7 = int32(*(*uint16)(unsafe.Add(a, uint32(bu)+6)))
	if f7 != 0 {
		goto bJ
	}
	bv = aJ + x*20
	de = *(*float64)(unsafe.Add(a, uint32(bv)+8))
	T = int64(*(*uint8)(unsafe.Add(a, uint32(bv)+17)))
	if T != 58 {
		goto bK
	}
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = T
	*(*float64)(unsafe.Add(a, uint32(f)+16)) = de
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = T
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = T
	cB = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = cB
	*(*int64)(unsafe.Add(a, uint32(f))) = cB
	Fn3784(m, f+32, f)
	a = m.M
	lg = *(*int64)(unsafe.Add(a, uint32(f)+40))
	*(*int64)(unsafe.Add(a, uint32(P)+8)) = lg
	lh = *(*int64)(unsafe.Add(a, uint32(f)+32))
	*(*int64)(unsafe.Add(a, uint32(P))) = lh
ag:
	m.G0 = f + 48
	lj = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = lj
	lk = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = lk
bL:
	lN = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = lN
	lO = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = lO
	lP = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if lP == 1 {
		bA = l4
		goto bM
	}
	lQ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = lQ
	lR = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = lR
	Fn1523(m, b+2752, b+384)
	a = m.M
	gf = m.ExcPending
	if gf != 0 {
		goto a
	}
	bA = b + 2752
bM:
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = 1
	df = *(*float64)(unsafe.Add(a, uint32(bA)))
	dg = base.F64_sub(float64(120), base.F64_add(df, df))
	*(*float64)(unsafe.Add(a, uint32(b)+3024)) = dg
	cF = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	if base.I32_wrap_i64(cF) != 72 {
		goto bN
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = 1
	nt = *(*float64)(unsafe.Add(a, uint32(b)+2784))
	gg = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(nt))))
	*(*float64)(unsafe.Add(a, uint32(b)+3008)) = base.F64_convert_i32_u(gg)
	aL = b + 3008
ah:
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = 1
	nu = *(*float64)(unsafe.Add(a, uint32(aL)))
	*(*float64)(unsafe.Add(a, uint32(b)+2992)) = base.F64_add(base.F64_sub(dg, nu), float64(-2))
	if p != 6 {
		gj = 0
		gk = Fn3674(m, gj, 6)
		a = m.M
		gl = *(*int32)(unsafe.Add(a, _consts[1]))
		bB = gk + gl
		*(*int32)(unsafe.Add(a, uint32(bB)+4)) = l1
		*(*int32)(unsafe.Add(a, uint32(bB))) = fN + 338
	}
	E = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = E
	lX = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = lX
	lY = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = lY
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = E
	lZ = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = lZ
	l5 = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = l5
	l6 = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = l6
	l7 = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = l7
	Fn573(m, l2, b+336, l1, b+320, b+304, b+288, b+272)
	a = m.M
	gm = m.ExcPending
	if gm != 0 {
		goto a
	}
	l8 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = l8
	l9 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = l9
	Fn568(m, b+2752, b+256)
	a = m.M
	gn = m.ExcPending
	if gn != 0 {
		goto a
	}
	cH = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = cH
	ma = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = ma
	if cF != 1 {
		goto ai
	}
	if cH != 1 {
		goto ai
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = 1
	nv = *(*float64)(unsafe.Add(a, uint32(b)+2976))
	nw = *(*float64)(unsafe.Add(a, uint32(b)+2784))
	*(*float64)(unsafe.Add(a, uint32(b)+2960)) = base.F64_add(nv, nw)
F:
	mk = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = mk
	ml = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = ml
bO:
	cL = 4676936535977754624
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = cL
	cM = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = cM
	mm = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = mm
	mn = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = mn
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cL
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cM
	Fn1710(m, b+2752, b+176, b+160)
	a = m.M
	gr = m.ExcPending
	if gr != 0 {
		goto a
	}
	cN = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = cN
	mo = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = mo
	if cN != 1 {
		goto aj
	}
	mp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if mp != 1 {
		goto aj
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = 1
	ny = *(*float64)(unsafe.Add(a, uint32(b)+2928))
	nz = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(b)+2912)) = base.F64_add(ny, nz)
G:
	mz = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = mz
	mA = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = mA
bP:
	cR = 4684238942453628928
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = cR
	cS = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = cS
	mB = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = mB
	mC = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = mC
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cR
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cS
	Fn1710(m, b+2752, b+80, b+64)
	a = m.M
	gu = m.ExcPending
	if gu != 0 {
		goto a
	}
	aW = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = aW
	mD = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = mD
	if h&4294967167 != 67 {
		goto bQ
	}
	if aW&4294967167 != 67 {
		goto H
	}
	mE = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = mE
	mF = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = mF
	mG = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b))) = mG
	mH = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = mH
	Fn3780(m, b+2752, b+16, b)
	a = m.M
	mI = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = mI
	mJ = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = mJ
ak:
	aj = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = aj
	mQ = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = mQ
	cT = 6
	if aj&-129 != 67 {
		i = aj
		q = cT
		goto b
	}
	nD = *(*float64)(unsafe.Add(a, uint32(b)+3232))
	z = base.I32_trunc_sat_f64_u(nD)
	gw = *(*int32)(unsafe.Add(a, _consts[10]))
	if gw != z {
		goto bR
	}
	gx = 0
	*(*int32)(unsafe.Add(a, _consts[11])) = gx
bR:
	gy = *(*int32)(unsafe.Add(a, _consts[12]))
	if gy != z {
		goto bS
	}
	gz = 0
	*(*int32)(unsafe.Add(a, _consts[13])) = gz
bS:
	gA = *(*int32)(unsafe.Add(a, _consts[14]))
	if gA != z {
		goto bT
	}
	gB = 0
	*(*int32)(unsafe.Add(a, _consts[15])) = gB
bT:
	gC = *(*int32)(unsafe.Add(a, _consts[16]))
	if gC != z {
		goto bU
	}
	gD = 0
	*(*int32)(unsafe.Add(a, _consts[17])) = gD
bU:
	gE = *(*int32)(unsafe.Add(a, _consts[18]))
	if gE != z {
		goto bV
	}
	gF = 0
	*(*int32)(unsafe.Add(a, _consts[19])) = gF
bV:
	gG = *(*int32)(unsafe.Add(a, _consts[20]))
	if gG != z {
		goto bW
	}
	gH = 0
	*(*int32)(unsafe.Add(a, _consts[21])) = gH
bW:
	gI = *(*int32)(unsafe.Add(a, _consts[22]))
	if gI != z {
		goto bX
	}
	gJ = 0
	*(*int32)(unsafe.Add(a, _consts[23])) = gJ
bX:
	gK = *(*int32)(unsafe.Add(a, _consts[24]))
	if gK != z {
		goto bY
	}
	gL = 0
	*(*int32)(unsafe.Add(a, _consts[25])) = gL
bY:
	i = aj
	q = cT
	goto b
bG:
	if ai == 0 {
		i = h
		q = p
		goto b
	}
	lc = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = lc
	ld = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = ld
	fZ = Fn3680(m, b+528)
	a = m.M
	if fZ == 0 {
		i = h
		q = p
		goto b
	}
	goto af
j:
	lL = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = lL
	lM = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = lM
	goto bL
k:
	cD = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = cD
	lF = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = lF
	if base.I32_wrap_i64(cD) != 0 {
		goto bZ
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2400)) = base.F64_convert_i32_u(by)
	cE = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = cE
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = cE
	lG = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = lG
	Fn2157(m, b+2752, b+480, H)
	a = m.M
	ge = m.ExcPending
	if ge != 0 {
		goto a
	}
	lH = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = lH
	lI = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = lI
bZ:
	lJ = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = lJ
	lK = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = lK
	goto j
I:
	cC = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = cC
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = cC
	goto k
e:
	lz = *(*int64)(unsafe.Add(a, uint32(b)+3216))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = lz
	lA = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = lA
	lB = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = lB
	lC = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = lC
	Fn2471(m, b+2752, b+448, b+432)
	a = m.M
	gd = m.ExcPending
	if gd != 0 {
		goto a
	}
	lD = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = lD
	lE = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = lE
	goto j
bI:
	if aI&-129 != 67 {
		goto e
	}
	ls = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	if ls != 1 {
		goto e
	}
	lt = *(*int64)(unsafe.Add(a, uint32(b)+3216))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = lt
	lu = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = lu
	lv = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = lv
	lw = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = lw
	Fn1679(m, b+2752, b+416, b+400)
	a = m.M
	gc = m.ExcPending
	if gc != 0 {
		goto a
	}
	lx = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = lx
	ly = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = ly
	goto j
bH:
	ll = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	if ll != 1 {
		goto e
	}
	W = *(*float64)(unsafe.Add(a, uint32(b)+2784))
	if base.F64_gt(W, float64(-1)) == 0 {
		goto al
	}
	if base.F64_lt(W, float64(4.294967296e+09)) == 0 {
		goto al
	}
	H = base.I32_trunc_sat_f64_u(W)
b0:
	if 2147483646 < uint32(H) {
		goto am
	}
	if base.F64_ne(W, base.F64_convert_i32_u(H)) != 0 {
		goto am
	}
	ns = *(*float64)(unsafe.Add(a, uint32(b)+3216))
	by = base.I32_trunc_sat_f64_u(ns)
	aK = d + by
	f8 = *(*int32)(unsafe.Add(a, uint32(aK)))
	if uint32(f8) <= uint32(H) {
		goto I
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(aK)+8))
	if uint32(f9) <= uint32(H) {
		goto I
	}
	ga = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	N = *(*int64)(unsafe.Add(a, uint32(d+ga+H<<3)))
	if N == 0 {
		goto I
	}
	if 18444492273895866367 < uint64(N) {
		goto b1
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = N
	goto k
bJ:
	bw = x << 3
	li = int64(*(*uint8)(unsafe.Add(a, uint32(aJ+x+bw&-64))))
	*(*int64)(unsafe.Add(a, uint32(P)+8)) = li
	nr = *(*float64)(unsafe.Add(a, uint32(aJ+bw+x&-8+8)))
	*(*float64)(unsafe.Add(a, uint32(P))) = nr
	goto ag
bK:
	*(*int64)(unsafe.Add(a, uint32(P)+8)) = T
	*(*float64)(unsafe.Add(a, uint32(P))) = de
	goto ag
al:
	if base.F64_gt(W, float64(0)) != 0 {
		goto b2
	}
	bx = 0
b3:
	H = bx
	goto b0
b2:
	bx = -1
	goto b3
am:
	lm = *(*int64)(unsafe.Add(a, uint32(b)+3216))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = lm
	ln = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ln
	lo = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = lo
	lp = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = lp
	Fn2471(m, b+2752, b+512, b+496)
	a = m.M
	gb = m.ExcPending
	if gb != 0 {
		goto a
	}
	lq = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = lq
	lr = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = lr
	goto j
b1:
	if N&4398046511104 != 0 {
		bz = b + 2752
		*(*int64)(unsafe.Add(a, uint32(bz)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(bz))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(N)), float64(2.251799813685248e+15))
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = int64(uint64(N)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2752)) = base.F64_convert_i32_u(base.I32_wrap_i64(N))
	goto k
bN:
	lS = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = lS
	lT = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = lT
	Fn2465(m, b+2752, b+368)
	a = m.M
	gh = m.ExcPending
	if gh != 0 {
		goto a
	}
	cG = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = cG
	lU = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = lU
	if cG == 1 {
		aL = b + 3008
		goto ah
	}
	lV = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = lV
	lW = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = lW
	Fn1523(m, b+2752, b+352)
	a = m.M
	gi = m.ExcPending
	if gi != 0 {
		goto a
	}
	aL = b + 2752
	goto ah
ai:
	mb = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = mb
	mc = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = mc
	md = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = md
	me = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = me
	Fn1974(m, b+2752, b+240, b+224)
	a = m.M
	gp = m.ExcPending
	if gp != 0 {
		goto a
	}
	cI = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = cI
	mf = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = mf
	aM = base.I32_wrap_i64(cI)
	if aM < 6 {
		goto F
	}
	nx = *(*float64)(unsafe.Add(a, uint32(b)+2960))
	if base.B2i32(aM == 7)&base.B2i32(base.I32_trunc_sat_f64_u(nx) == 0) != 0 {
		goto F
	}
	if aM|128 == 195 {
		goto F
	}
	cJ = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = cJ
	cK = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = cK
	mg = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = mg
	mh = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = mh
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cJ
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cK
	Fn1765(m, b+2752, b+208, b+192)
	a = m.M
	gq = m.ExcPending
	if gq != 0 {
		goto a
	}
	mi = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = mi
	mj = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = mj
	goto bO
aj:
	mq = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = mq
	mr = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = mr
	ms = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ms
	mt = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = mt
	Fn1974(m, b+2752, b+144, b+128)
	a = m.M
	gs = m.ExcPending
	if gs != 0 {
		goto a
	}
	cO = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = cO
	mu = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = mu
	aN = base.I32_wrap_i64(cO)
	if aN < 6 {
		goto G
	}
	nA = *(*float64)(unsafe.Add(a, uint32(b)+2912))
	if base.B2i32(aN == 7)&base.B2i32(base.I32_trunc_sat_f64_u(nA) == 0) != 0 {
		goto G
	}
	if aN|128 == 195 {
		goto G
	}
	cP = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = cP
	cQ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = cQ
	mv = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = mv
	mw = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = mw
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cP
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cQ
	Fn1765(m, b+2752, b+112, b+96)
	a = m.M
	gt = m.ExcPending
	if gt != 0 {
		goto a
	}
	mx = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = mx
	my = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = my
	goto bP
H:
	mK = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = mK
	mL = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = mL
	mM = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = mM
	mN = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = mN
	Fn1593(m, b+2752, b+48, b+32)
	a = m.M
	gv = m.ExcPending
	if gv != 0 {
		goto a
	}
	mO = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = mO
	mP = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = mP
	goto ak
bQ:
	if h != 1 {
		goto H
	}
	if aW != 1 {
		goto H
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = 1
	nB = *(*float64)(unsafe.Add(a, uint32(b)+3232))
	nC = *(*float64)(unsafe.Add(a, uint32(b)+2880))
	*(*float64)(unsafe.Add(a, uint32(b)+2864)) = base.F64_add(nB, nC)
	goto ak
}
func Fn1175(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) {
	a := m.M
	var cU, b, cV, cW, cX, B, cY, cZ, c0, W, X, Y, c1, c2, c3, Z int32
	var aa, ab, c4, c5, c6, c7, c8, c9, da, db, dc, ac, ad, ae, dd, de int32
	var df, dg, dh, af, C, i, di, ag, dj, dk, dl, dm, dn, do, dp, dq int32
	var dr, ds, dt, du, ah, ai, aj, dv, dw, dx, dy, dz, dA, v, dB, dC int32
	var dD, dE, dF, dG, dH, dI, dJ, dK, dL, dM, dN, dO, dP, dQ, dR, dS int32
	var dT, dU, dV, dW, dX, dY, ak, al, am, an, dZ, d0, d1, d2, d3, d4 int32
	var d5, d6, d7, d8, d9, ea, D, w, x, ao, ap, eb, aq, ec, ed, ee int32
	var ef, eg, eh, ei, ej, ar, h, ek, as, el, em, en, eo, ep, eq, er int32
	var es, d, E, et, eu, ev, ew, at, au, av, ex, aw, ax, ay, az, F int32
	var aA, ey, G, ez, eA, eB, aB, eC, eD, eE, eF, eG, eH, eI, eJ, eK int32
	var eL, eM, eN, eO, aC, aD, aE, eP, eQ, eR, eS, eT, eU, eV, eW, eX int32
	var eY, H, I, eZ, aF, e0, e1, e2, e3, e4, e5, aG, aH, aI, e6, e7 int32
	var e8, e9, fa, fb int32
	var c, aJ, fc, fd, aK, fe, ff, fg, fh, fi, fj, fk, fl, fm, fn, fo int64
	var aL, aM, fp, fq, fr, fs, ft, aN, fu, fv, fw, fx, fy, fz, fA, fB int64
	var fC, fD, fE, aO, fF, fG, fH, fI, fJ, fK, fL, fM, fN, fO, fP, aP int64
	var aQ, fQ, fR, fS, fT, fU, aR, fV, fW, fX, fY, fZ, f0, f1, aS, aT int64
	var f2, f3, aU, aV, f4, f5, aW, aX, f6, aY, f7, f8, f9, ga, gb, aZ int64
	var a0, a1, a2, gc, gd, ge, gf, a3, a4, gg, gh, gi, gj, a5, a6, a7 int64
	var a8, a9, ba, gk, gl, gm, gn, gp, gq, bb, gr, bc, gs, gt, bd, gu int64
	var gv, gw, be, gx, gy, gz, gA, gB, gC, gD, gE, gF, gG, gH, gI, gJ int64
	var gK, gL, gM, gN, gO, gP, gQ, gR, gS, gT, gU, gV, gW, gX, gY, gZ int64
	var g0, g1, g2, j, bf, g3, g4, g5, g6, g7, g8, g9, ha, hb, hc, bg int64
	var bh, hd, he, hf, hg, hh, hi, hj, hk, hl, hm, hn, ho, hp, hq, hr int64
	var hs, ht, hu, hv, hw, bi, hx, hy, hz, hA, hB, bj, bk, hC, hD, hE int64
	var hF, hG, hH, hI, hJ, hK, hL, hM, bl, hN, hO, hP, hQ, y, bm, hR int64
	var hS, hT, hU, hV, hW, hX, hY, bn, hZ, h0, h1, h2, bo, bp, h3, h4 int64
	var bq, br, h5, h6, bs, bt, h7, h8, bu, bv, bw, bx, h9, ia, by, ib int64
	var ic, id, ie, bz, ig, ih, e, ii, ij, ik, il, f, bA, bB, im, in int64
	var bC, bD, io, J, ip, iq, ir, is, it, iu, bE, iv, iw, ix, iy, iz int64
	var iA, iB, K, bF, iC, iD, iE, bG, iF, iG, iH, iI, iJ, iK, iL, iM int64
	var iN, iO, iP, iQ, iR, iS, iT, bH, bI, iU, iV, iW, iX, iY, iZ, i0 int64
	var i1, i2, i3, i4, i5, i6, i7, i8, i9, ja, jb, bJ, jc, bK, jd, je int64
	var jf, jg, jh, ji, jj, bL, jk, jl, jm, jn, bM, bN, jo, jp, jq, jr int64
	var js, jt, bO, bP, ju, jv, bQ, jw, jx, jy, jz, jA, jB, jC, jD, jE int64
	var jF, jG, jH, jI, jJ, jK, jL, jM, jN, bR, jO, jP, jQ, bS, jR, jS int64
	var bT, bU, jT, jU, jV, jW, jX, bV, jY, jZ, j0, j1, j2, j3, j4, j5 int64
	var j6, j7, j8, j9, ka, kb, kc, kd, ke, bW, bX, kf, kg, bY, bZ, kh int64
	var ki, b0, b1, b2, z, kj, kk, kl, km, kn, ko, kp, kq, b3, b4, kr int64
	var ks, kt, ku, b5, b6, kv, kw, kx, ky, kz, b7, kA, kB, kC, kD, kE int64
	var kF, kG, b8, kH, kI, kJ, kK, kL, kM, kN, kO int64
	var b9, ca, k, cb, L, cc, l, cd, N, ce, kP, n, cf, O, cg, kQ float64
	var kR, o, ch, P, ci, cj, kS, kT, p, ck, Q, cl, cm, cn, co, cp float64
	var cq, cr, u, A, cs, ct, cu, cv, cw, cx, kU, kV, kW, kX, kY, g float64
	var kZ, cy, cz, q, cA, R, cB, r, cC, S, cD, cE, T, cF, k0, k1 float64
	var cG, cH, cI, cJ, cK, k2, cL, cM, s, cN, U, cO, k3, k4, k5, cP float64
	var t, cQ, V, cR, cS, cT float64
	_ = eb
	cU = m.G0
	b = cU - 7520
	m.G0 = b
	if 33030144 <= uint32(b+3344) {
		goto l
	}
	cV = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(cV-(b+3344)) < 131073 {
		goto l
	}
	Fn1427(m, b+3344)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
l:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3200)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = c
	aJ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(aJ+-1) {
		goto C
	}
	b9 = *(*float64)(unsafe.Add(a, uint32(l4)))
	ca = float64(0)
	if base.F64_gt(b9, ca)|base.F64_lt(b9, ca) == 1 {
		goto m
	}
n:
	hE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = hE
	hF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = hF
	Fn429(m, b+5424, l1, b+1520)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	Fn1157(m, b+5424, l1)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	hG = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	if hG == 1 {
		ak = l9
		goto D
	}
	hH = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = hH
	hI = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = hI
	Fn1523(m, b+5424, b+1504)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	ak = b + 5424
D:
	p = *(*float64)(unsafe.Add(a, uint32(ak)))
	if base.F64_lt(base.F64_abs(p), float64(9.223372036854776e+18)) == 0 {
		goto E
	}
	am = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(p))
F:
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = 2
	an = int32(uint32(am)>>29) & 1
	*(*float64)(unsafe.Add(a, uint32(b)+3328)) = base.F64_convert_i32_u(an)
	if an == 0 {
		goto G
	}
	hJ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = hJ
	hK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = hK
	Fn1171(m, b+5424, l1, b+1488)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
G:
	hL = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = hL
	hM = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = hM
	Fn1143(m, b+2960, l1, b+1472)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	bl = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	if 1 < uint64(bl+-1) {
		goto H
	}
	cm = *(*float64)(unsafe.Add(a, uint32(b)+2960))
	cn = float64(0)
	if base.F64_gt(cm, cn)|base.F64_lt(cm, cn) == 1 {
		goto o
	}
p:
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = 37
	g = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+3328)) = g
	es = *(*int32)(unsafe.Add(a, _consts[1]))
	d = es + l1
	E = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[26]))))
	kZ = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[27])))
	*(*float64)(unsafe.Add(a, uint32(b)+3312)) = kZ
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = base.I64_extend_i32_u(E) & 255
	if 1 < uint32((E+-1)&255) {
		goto I
	}
	cy = *(*float64)(unsafe.Add(a, uint32(b)+3312))
	cz = float64(0)
	if base.F64_gt(cy, cz)|base.F64_lt(cy, cz) != 1 {
		goto f
	}
q:
	i0 = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = i0
	i1 = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = i1
	i2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = i2
	i3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = i3
	Fn3806(m, b+3312, b+816, 148232, 1593368)
	a = m.M
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	i4 = *(*int64)(unsafe.Add(a, uint32(b)+3336))
	if i4 == 1 {
		at = b + 3328
		goto J
	}
	i5 = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = i5
	i6 = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = i6
	Fn1523(m, b+5424, b+800)
	a = m.M
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
	at = b + 5424
J:
	q = *(*float64)(unsafe.Add(a, uint32(at)))
	if base.F64_lt(base.F64_abs(q), float64(9.223372036854776e+18)) == 0 {
		goto K
	}
	av = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(q))
L:
	i7 = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	if i7 == 1 {
		aw = b + 3312
		goto M
	}
	i8 = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = i8
	i9 = *(*int64)(unsafe.Add(a, uint32(b)+3312))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = i9
	Fn1523(m, b+7504, b+784)
	a = m.M
	ex = m.ExcPending
	if ex != 0 {
		goto a
	}
	aw = b + 7504
M:
	r = *(*float64)(unsafe.Add(a, uint32(aw)))
	if base.F64_lt(base.F64_abs(r), float64(9.223372036854776e+18)) == 0 {
		goto N
	}
	ay = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(r))
O:
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = 2
	az = ay & av
	if az != 0 {
		goto P
	}
	cE = float64(0)
Q:
	*(*float64)(unsafe.Add(a, uint32(l5))) = cE
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3328)) = g
	F = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[26]))))
	T = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[27])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = T
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = base.I64_extend_i32_u(F) & 255
	aA = 1
	if uint32(aA) < uint32((F+-1)&255) {
		goto R
	}
	cF = float64(0)
	G = base.F64_gt(T, cF) | base.F64_lt(T, cF) ^ 1
r:
	if G == 0 {
		goto S
	}
	if az == 0 {
		goto T
	}
S:
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3312)) = g
	bJ = int64(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[30]))))
	k0 = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[31])))
	*(*float64)(unsafe.Add(a, uint32(b)+3296)) = k0
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bJ
	jc = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = jc
	Fn3806(m, b+5424, b+384, 91560, 1593440)
	a = m.M
	ez = m.ExcPending
	if ez != 0 {
		goto a
	}
	bK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = bK
	jd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = jd
	if base.I32_wrap_i64(bK) != 7 {
		goto U
	}
	k1 = *(*float64)(unsafe.Add(a, uint32(b)+3280))
	if base.I32_trunc_sat_f64_u(k1) == 0 {
		goto V
	}
U:
	je = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = je
	jf = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = jf
	jg = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = jg
	jh = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = jh
	ji = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ji
	jj = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = jj
	Fn980(m, l0, l1, b+368, b+352, b+336)
	a = m.M
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
b:
	m.G0 = b + 7520
	return
a:
	return
m:
	aK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	B = base.I32_wrap_i64(aK)
	if B != 9 {
		goto W
	}
	fe = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = ff
	Fn1996(m, b+3328, b+2672)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
X:
	fk = *(*int64)(unsafe.Add(a, uint32(b)+3336))
	if fk == 1 {
		W = b + 3328
		goto Y
	}
	fl = *(*int64)(unsafe.Add(a, uint32(b)+3336))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = fl
	fm = *(*int64)(unsafe.Add(a, uint32(b)+3328))
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = fm
	Fn1523(m, b+5424, b+2656)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	W = b + 5424
Y:
	k = *(*float64)(unsafe.Add(a, uint32(W)))
	if base.F64_lt(base.F64_abs(k), float64(9.223372036854776e+18)) == 0 {
		goto Z
	}
	Y = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(k))
aa:
	if Y&256 == 0 {
		goto ab
	}
	fn = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = fo
	Fn429(m, b+5424, l1, b+2640)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	if B == 0 {
		goto ac
	}
	aL = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = aL
	aM = 4676900252094038016
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = aM
	fp = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = fq
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = aL
	Fn1777(m, b+3296, b+2624, b+2608, -1554927784)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	fr = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	if fr == 1 {
		Z = b + 3296
		goto ad
	}
	fs = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = ft
	Fn1523(m, b+5424, b+2592)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	Z = b + 5424
ad:
	l = *(*float64)(unsafe.Add(a, uint32(Z)))
	if base.F64_lt(base.F64_abs(l), float64(9.223372036854776e+18)) == 0 {
		goto ae
	}
	ab = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(l))
af:
	aN = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = aN
	*(*float64)(unsafe.Add(a, uint32(b)+3104)) = base.F64_convert_i32_s(ab & -257)
	fu = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = fv
	fw = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = fw
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = aN
	Fn1559(m, b+3312, b+2576, 48512, b+2560, 1590776, 1)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	fx = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = fx
	fy = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = fy
	fz = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = fB
	fC = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = fC
	Fn980(m, l0, l1, b+2544, b+2528, b+2512)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	goto b
C:
	if aJ == 0 {
		goto n
	}
	fc = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = fd
	cX = Fn3680(m, b+2704)
	a = m.M
	if cX == 0 {
		goto n
	}
	goto m
W:
	fg = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = fh
	Fn3806(m, b+5424, b+2688, 48512, 1590704)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	fi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = fj
	goto X
Z:
	if 9218868437227405311 < base.I64_reinterpret_f64(k)&9223372036854775807 {
		X = 0
		goto ag
	}
	cb = float64(4.294967296e+09)
	L = base.F64_copysign(base.F64_sub(k, base.F64_mul(base.F64_trunc(base.F64_mul(k, float64(2.3283064365386963e-10))), cb)), k)
	if base.F64_lt(L, float64(0)) != 0 {
		goto ah
	}
	cc = L
ai:
	X = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cc))
ag:
	Y = X
	goto aa
ah:
	cc = base.F64_add(L, cb)
	goto ai
aj:
	Fn3694(m, 42, 85048)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	Fn3694(m, 42, 85048)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
al:
	Fn3694(m, 42, 85048)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
am:
	Fn3694(m, 42, 85048)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
an:
	Fn3694(m, 42, 85048)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	Fn3694(m, 42, 85048)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	Fn3694(m, 42, 85048)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	Fn3694(m, 42, 85048)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	Fn3694(m, 42, 85048)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	Fn3694(m, 42, 85048)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	fD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = fE
	Fn3806(m, b+5424, b+2496, 149152, 1591208)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	aO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = aO
	fF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = fF
	if base.I32_wrap_i64(aO) != 7 {
		goto as
	}
	kP = *(*float64)(unsafe.Add(a, uint32(b)+3328))
	if base.I32_trunc_sat_f64_u(kP) == 0 {
		goto at
	}
as:
	fG = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = fH
	Fn1161(m, b+5424, l1, b+2480)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	fI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = fI
	fJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = fJ
	fK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = fL
	Fn3806(m, b+3296, b+2464, 146088, 1591280)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(b)+3320))
	if c9 == 0 {
		goto ar
	}
	fM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = fM
	fN = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = fN
	fO = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = fO
	fP = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = fP
	Fn1559(m, b+3280, b+2448, 146088, b+2432, 1591352, 1)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	if B == 0 {
		goto aq
	}
	aP = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = aP
	aQ = 4676900252094038016
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = aQ
	fQ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = fR
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = aP
	Fn1777(m, b+3184, b+2416, b+2400, -1554927784)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	fS = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	if fS == 1 {
		ac = b + 3184
		goto au
	}
	fT = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = fT
	fU = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = fU
	Fn1523(m, b+5424, b+2384)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	ac = b + 5424
au:
	n = *(*float64)(unsafe.Add(a, uint32(ac)))
	if base.F64_lt(base.F64_abs(n), float64(9.223372036854776e+18)) == 0 {
		goto av
	}
	ae = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(n))
aw:
	aR = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = aR
	*(*float64)(unsafe.Add(a, uint32(b)+3072)) = base.F64_convert_i32_s(ae | 128)
	fV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = fV
	fW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = fW
	fX = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = fX
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = aR
	Fn1559(m, b+3264, b+2368, 48512, b+2352, 1591424, 1)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
ae:
	if 9218868437227405311 < base.I64_reinterpret_f64(l)&9223372036854775807 {
		aa = 0
		goto ax
	}
	cd = float64(4.294967296e+09)
	N = base.F64_copysign(base.F64_sub(l, base.F64_mul(base.F64_trunc(base.F64_mul(l, float64(2.3283064365386963e-10))), cd)), l)
	if base.F64_lt(N, float64(0)) != 0 {
		goto ay
	}
	ce = N
az:
	aa = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ce))
ax:
	ab = aa
	goto af
ay:
	ce = base.F64_add(N, cd)
	goto az
at:
	fY = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = fY
	fZ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = fZ
	Fn1161(m, b+5424, l1, b+2336)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	f0 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = f0
	f1 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = f1
	Fn3806(m, b+5424, b+2320, 205672, 1591496)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	aS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = aS
	f2 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = f2
	f3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = f3
	Fn3806(m, b+5424, b+2304, 123240, 1591568)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	aU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = aU
	f4 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = f4
	f5 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = f5
	Fn3806(m, b+5424, b+2288, 90728, 1591640)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	aW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = aW
	af = 2
	Fn1511(m, b+3296, af)
	a = m.M
	C = *(*int32)(unsafe.Add(a, _consts[1]))
	kQ = *(*float64)(unsafe.Add(a, uint32(b)+3296))
	i = C + base.I32_trunc_sat_f64_u(kQ)
	di = 195
	*(*uint8)(unsafe.Add(a, uint32(i)+16)) = uint8(di)
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = 4686335711127797760
	kR = *(*float64)(unsafe.Add(a, uint32(b)+3312))
	*(*float64)(unsafe.Add(a, uint32(i)+32)) = kR
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	*(*uint8)(unsafe.Add(a, uint32(i)+17)) = uint8(f6)
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(af)
	ag = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[32])))
	if ag != 0 {
		goto aA
	}
	dj = Fn3774(m, 217632)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+3056)) = base.F64_convert_i32_u(dj)
	aY = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = aY
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = f7
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = f8
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = f9
	Fn2020(m, b+5424, b+2272, 1084400, b+2256)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
aB:
	ga = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = gb
	if 33030144 <= uint32(b+5424) {
		goto s
	}
	dl = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(dl-(b+5424)) < 131073 {
		goto s
	}
	Fn1427(m, b+5424)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
s:
	aZ = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = aZ
	a0 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = a0
	a1 = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = a1
	a2 = 4626885667169763328
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = aZ
	gc = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = gc
	gd = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = gd
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = a1
	ge = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = ge
	gf = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = gf
	Fn1151(m, b+5392, l1, b+2240, b+2224, b+2208, b+2192)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	do = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	if do == 0 {
		goto ap
	}
	a3 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = a3
	a4 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = a4
	gg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = gg
	gh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = gh
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = a4
	Fn1559(m, b+7472, b+2176, 148216, b+2160, 1589120, 1)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	gi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = gi
	gj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = gj
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = a6
	a7 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = a7
	a8 = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = a8
	a9 = 4619567317775286272
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = a9
	ba = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = a7
	gk = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = gk
	gl = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = gl
	Fn1151(m, b+7472, l1, b+2144, b+2128, b+2112, b+2096)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	dr = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	if dr == 0 {
		goto ao
	}
	gm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = gm
	gn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = gn
	gp = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = gp
	gq = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = gq
	Fn1559(m, b+7504, b+2080, 148216, b+2064, 1368080, 1)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	bb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = bb
	gr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = gr
	if base.I32_wrap_i64(bb) == 0 {
		goto an
	}
	bc = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = bc
	gs = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = gs
	gt = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = gt
	bd = 4676900252094038016
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = bc
	Fn1777(m, b+3184, b+2048, b+2032, -1554927784)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	gu = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	if gu == 1 {
		ah = b + 3184
		goto aC
	}
	gv = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = gv
	gw = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = gw
	Fn1523(m, b+7504, b+2016)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	ah = b + 7504
aC:
	o = *(*float64)(unsafe.Add(a, uint32(ah)))
	if base.F64_lt(base.F64_abs(o), float64(9.223372036854776e+18)) == 0 {
		goto aD
	}
	aj = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(o))
aE:
	*(*float64)(unsafe.Add(a, uint32(b)+3024)) = base.F64_convert_i32_s(aj | 2)
	be = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = be
	gx = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = gx
	gy = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = gy
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = be
	gz = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = gz
	Fn1559(m, b+5424, b+2000, 48512, b+1984, 1591712, 1)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	gA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = gA
	gB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = gB
	dw = *(*int32)(unsafe.Add(a, uint32(b)+3224))
	if dw == 0 {
		goto am
	}
	gC = *(*int64)(unsafe.Add(a, uint32(b)+3216))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = gC
	gD = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = gD
	gE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = gE
	gF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = gF
	Fn1559(m, b+5424, b+1968, 5712, b+1952, 1591784, 1)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	gG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = gG
	gH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = gH
	gI = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = gI
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = gJ
	gK = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = gK
	gL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = gL
	Fn1559(m, b+5424, b+1936, 5712, b+1920, 1591856, 1)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	gM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = gM
	gN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = gN
	gO = *(*int64)(unsafe.Add(a, uint32(b)+3216))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = gO
	gP = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = gP
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = gQ
	gR = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = gR
	Fn1559(m, b+5424, b+1904, 149136, b+1888, 1591928, 1)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	gS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = gS
	gT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = gT
	if aK&4294967295 == 0 {
		goto al
	}
	gU = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = gU
	gV = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = gV
	gW = *(*int64)(unsafe.Add(a, uint32(b)+3216))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = gW
	gX = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = gX
	Fn1559(m, b+5424, b+1872, 146088, b+1856, 1592000, 1)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = 37
	cj = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+3328)) = cj
	v = C + l1
	gY = int64(*(*uint8)(unsafe.Add(a, uint32(v)+uint32(_consts[43]))))
	kS = *(*float64)(unsafe.Add(a, uint32(v)+uint32(_consts[44])))
	gZ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = gZ
	g0 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = g0
	*(*float64)(unsafe.Add(a, uint32(b)+3312)) = kS
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = gY
	g1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = g1
	g2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = g2
	Fn3806(m, b+3280, b+1840, 146088, 1592072)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = j
	bf = 7
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = j
	g3 = *(*int64)(unsafe.Add(a, uint32(b)+3312))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = g3
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = g4
	g5 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = g5
	g6 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = g6
	g7 = *(*int64)(unsafe.Add(a, uint32(b)+3280))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = g7
	g8 = *(*int64)(unsafe.Add(a, uint32(b)+3288))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = g8
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = j
	g9 = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = g9
	ha = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = ha
	Fn2507(m, b+5424, b+1824, b+1808, b+1792, b+1776, b+1760, b+1744)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	hb = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = hb
	hc = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = hc
	Fn3806(m, b+5424, b+1728, 146088, 1592144)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	bg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = bg
	hd = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = hd
	he = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = he
	Fn1172(m, b+3312, l1, b+1712)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	dF = *(*int32)(unsafe.Add(a, uint32(b)+3336))
	if dF == 0 {
		goto ak
	}
	hf = *(*int64)(unsafe.Add(a, uint32(b)+3328))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = hf
	hg = *(*int64)(unsafe.Add(a, uint32(b)+3336))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = hg
	hh = *(*int64)(unsafe.Add(a, uint32(b)+3312))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = hh
	hi = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = hi
	Fn1559(m, b+5424, b+1696, 149152, b+1680, 1592216, 1)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	hj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = hj
	hk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = hk
	hl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = hl
	hm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = hm
	hn = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = hn
	ho = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = ho
	hp = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = hp
	hq = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = hq
	Fn1173(m, b+3312, l1, b+1664, b+1648, b+1632)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	dI = *(*int32)(unsafe.Add(a, uint32(b)+3336))
	if dI == 0 {
		goto aj
	}
	hr = *(*int64)(unsafe.Add(a, uint32(b)+3328))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = hr
	hs = *(*int64)(unsafe.Add(a, uint32(b)+3336))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = hs
	ht = *(*int64)(unsafe.Add(a, uint32(b)+3312))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = ht
	hu = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = hu
	Fn1559(m, b+5424, b+1616, 148232, b+1600, 1592288, 1)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	hv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = hv
	hw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = hw
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3328)) = cj
	bi = int64(*(*uint8)(unsafe.Add(a, uint32(v)+uint32(_consts[45]))))
	kT = *(*float64)(unsafe.Add(a, uint32(v)+uint32(_consts[46])))
	*(*float64)(unsafe.Add(a, uint32(b)+3312)) = kT
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = bi
	hx = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = hx
	hy = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = hy
	hz = *(*int64)(unsafe.Add(a, uint32(b)+3312))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = hz
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = bi
	Fn1559(m, b+5424, b+1584, 149152, b+1568, 1592360, 1)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	hA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = hA
	hB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = hB
	bj = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = bj
	bk = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = bk
	hC = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = hC
	hD = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = hD
	Fn979(m, l0, l1, b+1552, b+1536)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	goto b
av:
	if 9218868437227405311 < base.I64_reinterpret_f64(n)&9223372036854775807 {
		ad = 0
		goto aF
	}
	cf = float64(4.294967296e+09)
	O = base.F64_copysign(base.F64_sub(n, base.F64_mul(base.F64_trunc(base.F64_mul(n, float64(2.3283064365386963e-10))), cf)), n)
	if base.F64_lt(O, float64(0)) != 0 {
		goto aG
	}
	cg = O
aH:
	ad = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cg))
aF:
	ae = ad
	goto aw
aG:
	cg = base.F64_add(O, cf)
	goto aH
aA:
	*(*uint16)(unsafe.Add(a, uint32(i)+6)) = uint16(ag)
	goto aB
aD:
	if 9218868437227405311 < base.I64_reinterpret_f64(o)&9223372036854775807 {
		ai = 0
		goto aI
	}
	ch = float64(4.294967296e+09)
	P = base.F64_copysign(base.F64_sub(o, base.F64_mul(base.F64_trunc(base.F64_mul(o, float64(2.3283064365386963e-10))), ch)), o)
	if base.F64_lt(P, float64(0)) != 0 {
		goto aJ
	}
	ci = P
aK:
	ai = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ci))
aI:
	aj = ai
	goto aE
aJ:
	ci = base.F64_add(P, ch)
	goto aK
E:
	if 9218868437227405311 < base.I64_reinterpret_f64(p)&9223372036854775807 {
		al = 0
		goto aL
	}
	ck = float64(4.294967296e+09)
	Q = base.F64_copysign(base.F64_sub(p, base.F64_mul(base.F64_trunc(base.F64_mul(p, float64(2.3283064365386963e-10))), ck)), p)
	if base.F64_lt(Q, float64(0)) != 0 {
		goto aM
	}
	cl = Q
aN:
	al = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cl))
aL:
	am = al
	goto F
aM:
	cl = base.F64_add(Q, ck)
	goto aN
o:
	hP = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = hP
	hQ = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = hQ
	Fn3806(m, b+5424, b+1440, 161648, 1592720)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = y
	bm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = y
	if 1 < uint64(y+-1) {
		goto aO
	}
	co = *(*float64)(unsafe.Add(a, uint32(b)+3328))
	cp = float64(0)
	if base.F64_gt(co, cp)|base.F64_lt(co, cp) == 1 {
		goto t
	}
g:
	bn = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	if 1 < uint64(bn+-1) {
		goto aP
	}
	cq = *(*float64)(unsafe.Add(a, uint32(b)+3312))
	cr = float64(0)
	if base.F64_gt(cq, cr)|base.F64_lt(cq, cr) == 1 {
		goto u
	}
h:
	bw = *(*int64)(unsafe.Add(a, uint32(b)+3216))
	*(*int64)(unsafe.Add(a, uint32(l5))) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = bx
	*(*int64)(unsafe.Add(a, uint32(l6))) = bw
	*(*int64)(unsafe.Add(a, uint32(l6)+8)) = bx
	*(*float64)(unsafe.Add(a, uint32(b)+3328)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = 37
	h9 = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = h9
	ia = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = ia
	D = *(*int32)(unsafe.Add(a, _consts[1]))
	w = D + l1
	u = *(*float64)(unsafe.Add(a, uint32(w)+uint32(_consts[47])))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(w)+uint32(_consts[48]))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = base.I64_extend_i32_u(x)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = u
	A = *(*float64)(unsafe.Add(a, uint32(b)+3248))
	by = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	if by != 1 {
		goto aQ
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = 2
	ao = base.B2i32(x != 1) | base.F64_ne(A, u)
	*(*float64)(unsafe.Add(a, uint32(b)+3312)) = base.F64_convert_i32_u(ao)
	if ao != 0 {
		goto c
	}
i:
	iM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = iM
	iN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = iN
	iO = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = iO
	iP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = iP
	iQ = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = iQ
	iR = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = iR
	Fn980(m, l0, l1, b+944, b+928, b+912)
	a = m.M
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	goto b
H:
	if bl == 0 {
		goto p
	}
	hN = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = hN
	hO = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = hO
	d1 = Fn3680(m, b+1456)
	a = m.M
	if d1 == 0 {
		goto p
	}
	goto o
t:
	hT = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = hT
	hU = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = hU
	Fn3806(m, b+3296, b+1408, 161648, 1592792)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	hV = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = hV
	hW = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = hW
	Fn3806(m, b+3280, b+1392, 171096, 1592864)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	hX = *(*int64)(unsafe.Add(a, uint32(b)+3288))
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = hX
	hY = *(*int64)(unsafe.Add(a, uint32(b)+3280))
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = hY
	goto g
aO:
	if y == 0 {
		goto g
	}
	hR = *(*int64)(unsafe.Add(a, uint32(b)+3336))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = hR
	hS = *(*int64)(unsafe.Add(a, uint32(b)+3328))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = hS
	d3 = Fn3680(m, b+1424)
	a = m.M
	if d3 == 0 {
		goto g
	}
	goto t
u:
	h1 = *(*int64)(unsafe.Add(a, uint32(b)+3312))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = h1
	h2 = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = h2
	Fn3806(m, b+5424, b+1360, 217744, 1592936)
	a = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	bo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = bo
	h3 = *(*int64)(unsafe.Add(a, uint32(b)+3312))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = h3
	h4 = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = h4
	Fn3806(m, b+5424, b+1344, 217752, 1593008)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	bq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+3200)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = bq
	h5 = *(*int64)(unsafe.Add(a, uint32(b)+3312))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = h5
	h6 = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = h6
	Fn3806(m, b+5424, b+1328, 217760, 1593080)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	bs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = bs
	h7 = *(*int64)(unsafe.Add(a, uint32(b)+3312))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = h7
	h8 = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = h8
	Fn3806(m, b+5424, b+1312, 217768, 1593152)
	a = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	bu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = bu
	goto h
aP:
	if bn == 0 {
		goto h
	}
	hZ = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = hZ
	h0 = *(*int64)(unsafe.Add(a, uint32(b)+3312))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = h0
	d6 = Fn3680(m, b+1376)
	a = m.M
	if d6 == 0 {
		goto h
	}
	goto u
aR:
	Fn3694(m, 42, 85048)
	a = m.M
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aS:
	Fn3694(m, 42, 85048)
	a = m.M
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bz = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	if 1 < uint64(bz+-1) {
		goto aT
	}
	cu = *(*float64)(unsafe.Add(a, uint32(b)+3200))
	cv = float64(0)
	if base.F64_gt(cu, cv)|base.F64_lt(cu, cv) == 1 {
		goto v
	}
w:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = f
	bA = 4686723014098681856
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = bA
	bB = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = f
	Fn1509(m, b+5424, b+1184, b+1168, b+1152, b+1136)
	a = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	im = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = im
	in = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = in
aU:
	bC = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(l5))) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = bC
	io = *(*int64)(unsafe.Add(a, uint32(b)+3216))
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = io
	J = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = J
	if 1 < uint64(J+-1) {
		goto aV
	}
	cw = *(*float64)(unsafe.Add(a, uint32(b)+3216))
	cx = float64(0)
	if base.F64_gt(cw, cx)|base.F64_lt(cw, cx) != 1 {
		goto j
	}
x:
	eg = *(*int32)(unsafe.Add(a, uint32(b)+3288))
	if eg == 0 {
		goto aS
	}
	ir = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = ir
	is = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = is
	it = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = it
	iu = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = iu
	Fn1559(m, b+3184, b+1104, 145392, b+1088, 1593224, 1)
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	bE = int64(*(*uint32)(unsafe.Add(a, uint32(l5)+8)))
	if bE == 0 {
		goto aR
	}
	iv = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = iv
	iw = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = iw
	ix = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = ix
	iy = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = iy
	Fn1559(m, b+5424, b+1072, 176920, b+1056, 1593296, 1)
	a = m.M
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	ej = *(*int32)(unsafe.Add(a, uint32(l6)+8))
	if ej != 0 {
		goto y
	}
	kU = *(*float64)(unsafe.Add(a, uint32(l6)))
	if base.I32_trunc_sat_f64_u(kU) != 0 {
		goto y
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = 0
aW:
	iB = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = iB
	K = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = K
	kV = *(*float64)(unsafe.Add(a, uint32(l5)))
	kW = *(*float64)(unsafe.Add(a, uint32(b)+3248))
	ar = 3
	Fn1511(m, b+3152, ar)
	a = m.M
	kX = *(*float64)(unsafe.Add(a, uint32(b)+3152))
	h = D + base.I32_trunc_sat_f64_u(kX)
	ek = 7
	*(*uint8)(unsafe.Add(a, uint32(h)+17)) = uint8(ek)
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(bE)
	*(*uint8)(unsafe.Add(a, uint32(h)+18)) = uint8(K)
	*(*float64)(unsafe.Add(a, uint32(h)+24)) = kV
	*(*int64)(unsafe.Add(a, uint32(h)+32)) = 0
	*(*float64)(unsafe.Add(a, uint32(h)+40)) = kW
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(ar)
	as = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[49])))
	if as != 0 {
		goto aX
	}
	el = Fn3774(m, 217920)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2832)) = base.F64_convert_i32_u(el)
	bF = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = bF
	iC = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = iC
	iD = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = iD
	iE = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = iE
	Fn2020(m, b+5424, b+1040, 1084472, b+1024)
	a = m.M
	em = m.ExcPending
	if em != 0 {
		goto a
	}
aY:
	if K&4294967167 != 67 {
		goto aZ
	}
	kY = *(*float64)(unsafe.Add(a, uint32(w)+3432))
	*(*float64)(unsafe.Add(a, uint32(b)+3136)) = kY
	bG = int64(*(*uint8)(unsafe.Add(a, uint32(w)+3440)))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = bG
	iF = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = iF
	iG = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = iG
	iH = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = iH
	iI = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = iI
	iJ = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = iJ
	Fn2484(m, b+5424, b+1008, b+992, b+976)
	a = m.M
	en = m.ExcPending
	if en != 0 {
		goto a
	}
aZ:
	iK = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = iK
	iL = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = iL
	Fn237(m, b+5424, l1, b+960)
	a = m.M
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	goto i
aQ:
	ap = base.I32_wrap_i64(by)
	if ap&-129 != 67 {
		goto a0
	}
	if x&127 == 67 {
		goto a1
	}
a0:
	if ap == x {
		goto a2
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = 4607182418800017408
	goto c
a1:
	ib = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = ib
	ic = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = ic
	id = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = id
	ie = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = ie
	aq = Fn3787(m, b+1296, b+1280)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = 2
	if aq != 0 {
		goto a3
	}
	ct = float64(1)
a4:
	*(*float64)(unsafe.Add(a, uint32(b)+3312)) = ct
	if aq != 0 {
		goto i
	}
	goto c
a2:
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = 2
	eb = base.B2i32(base.I32_trunc_sat_f64_u(A) != base.I32_trunc_sat_f64_u(u))
	if base.I32_trunc_sat_f64_u(A) != base.I32_trunc_sat_f64_u(u) {
		goto a5
	}
	cs = float64(0)
a6:
	*(*float64)(unsafe.Add(a, uint32(b)+3312)) = cs
	if base.I32_trunc_sat_f64_u(A) != base.I32_trunc_sat_f64_u(u) {
		goto c
	}
	goto i
a5:
	cs = float64(1)
	goto a6
a3:
	ct = float64(0)
	goto a4
v:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = e
	ii = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = ii
	ij = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = ij
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = e
	Fn1509(m, b+5424, b+1248, b+1232, b+1216, b+1200)
	a = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	ik = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = ik
	il = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = il
	goto aU
aT:
	if bz == 0 {
		goto w
	}
	ig = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = ig
	ih = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = ih
	ec = Fn3680(m, b+1264)
	a = m.M
	if ec == 0 {
		goto w
	}
	goto v
j:
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = 0
	goto x
aV:
	if J == 0 {
		goto j
	}
	ip = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = ip
	iq = *(*int64)(unsafe.Add(a, uint32(b)+3216))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = iq
	ef = Fn3680(m, b+1120)
	a = m.M
	if ef != 0 {
		goto x
	}
	goto j
y:
	iz = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = iz
	iA = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = iA
	goto aW
aX:
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(as)
	goto aY
f:
	bH = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = bH
	bI = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = bI
	iU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = iU
	iV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = iV
	iW = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = iW
	iX = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = iX
	iY = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	iZ = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = iZ
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = iY
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = bI
	Fn1104(m, b+5424, l1, b+880, b+864, b+848, b+832)
	a = m.M
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	goto q
I:
	if E&255 == 0 {
		goto f
	}
	iS = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = iS
	iT = *(*int64)(unsafe.Add(a, uint32(b)+3312))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = iT
	et = Fn3680(m, b+896)
	a = m.M
	if et != 0 {
		goto q
	}
	goto f
K:
	if 9218868437227405311 < base.I64_reinterpret_f64(q)&9223372036854775807 {
		au = 0
		goto a7
	}
	cA = float64(4.294967296e+09)
	R = base.F64_copysign(base.F64_sub(q, base.F64_mul(base.F64_trunc(base.F64_mul(q, float64(2.3283064365386963e-10))), cA)), q)
	if base.F64_lt(R, float64(0)) != 0 {
		goto a8
	}
	cB = R
a9:
	au = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cB))
a7:
	av = au
	goto L
a8:
	cB = base.F64_add(R, cA)
	goto a9
N:
	if 9218868437227405311 < base.I64_reinterpret_f64(r)&9223372036854775807 {
		ax = 0
		goto ba
	}
	cC = float64(4.294967296e+09)
	S = base.F64_copysign(base.F64_sub(r, base.F64_mul(base.F64_trunc(base.F64_mul(r, float64(2.3283064365386963e-10))), cC)), r)
	if base.F64_lt(S, float64(0)) != 0 {
		goto bb
	}
	cD = S
bc:
	ax = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cD))
ba:
	ay = ax
	goto O
bb:
	cD = base.F64_add(S, cC)
	goto bc
P:
	cE = float64(1)
	goto Q
R:
	if F&255 == 0 {
		G = aA
		goto r
	}
	ja = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = ja
	jb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = jb
	ey = Fn3680(m, b+768)
	a = m.M
	G = base.B2i32(ey == 0)
	goto r
d:
	kF = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = kF
	kG = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = kG
	Fn1163(m, b+3312, l1, b+64)
	a = m.M
	e8 = m.ExcPending
	if e8 != 0 {
		goto a
	}
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	if 1 < uint64(b8+-1) {
		goto bd
	}
	cS = *(*float64)(unsafe.Add(a, uint32(b)+3312))
	cT = float64(0)
	if base.F64_gt(cS, cT)|base.F64_lt(cS, cT) != 1 {
		goto e
	}
z:
	kJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = kJ
	kK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = kK
	kL = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = kL
	kM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = kM
	kN = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b))) = kN
	kO = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = kO
	Fn980(m, l0, l1, b+32, b+16, b)
	a = m.M
	fb = m.ExcPending
	if fb != 0 {
		goto a
	}
	goto b
k:
	kd = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = kd
	ke = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = ke
	Fn3806(m, b+5424, b+592, 194936, 1593944)
	a = m.M
	eW = m.ExcPending
	if eW != 0 {
		goto a
	}
	bW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = bX
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = bW
	*(*int64)(unsafe.Add(a, uint32(l2))) = bX
	*(*float64)(unsafe.Add(a, uint32(b)+3328)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = 37
	kf = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = kf
	kg = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = kg
	Fn3806(m, b+5424, b+576, 161648, 1594016)
	a = m.M
	eX = m.ExcPending
	if eX != 0 {
		goto a
	}
	bY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bY
	Fn483(m, b+5424, l1, b+560)
	a = m.M
	eY = m.ExcPending
	if eY != 0 {
		goto a
	}
	kh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = kh
	ki = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = ki
	k3 = *(*float64)(unsafe.Add(a, uint32(b)+3296))
	*(*float64)(unsafe.Add(a, uint32(d)+3752)) = k3
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*uint8)(unsafe.Add(a, uint32(d)+3760)) = uint8(b0)
	if uint32(base.I32_wrap_i64(b0)) < 3 {
		goto be
	}
	Fn3723(m, l1)
	a = m.M
be:
	*(*float64)(unsafe.Add(a, uint32(b)+3328)) = g
	k4 = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(d)+3720)) = k4
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = 37
	b1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+3728)) = uint8(b1)
	if uint32(base.I32_wrap_i64(b1)) < 3 {
		goto bf
	}
	Fn3723(m, l1)
	a = m.M
bf:
	H = 2
	*(*uint8)(unsafe.Add(a, uint32(d)+3600)) = uint8(H)
	*(*int64)(unsafe.Add(a, uint32(d)+3592)) = 4607182418800017408
	b2 = 37
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = b2
	*(*float64)(unsafe.Add(a, uint32(b)+3328)) = g
	I = 7
	*(*uint8)(unsafe.Add(a, uint32(d)+3792)) = uint8(I)
	z = 0
	*(*int64)(unsafe.Add(a, uint32(d)+3784)) = z
	Fn3723(m, l1)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(d)+3648)) = uint8(H)
	*(*int64)(unsafe.Add(a, uint32(d)+3640)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = b2
	*(*float64)(unsafe.Add(a, uint32(b)+3328)) = g
	*(*uint8)(unsafe.Add(a, uint32(d)+3616)) = uint8(I)
	*(*int64)(unsafe.Add(a, uint32(d)+3608)) = z
	Fn3723(m, l1)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(d)+3744)) = uint8(H)
	*(*int64)(unsafe.Add(a, uint32(d)+3736)) = z
	eZ = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if eZ == I {
		goto bg
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = 4607182418800017408
bh:
	kj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = kj
	kk = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = kk
	kl = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = kl
	km = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = km
	Fn411(m, b+5424, l1, b+544, b+528)
	a = m.M
	e0 = m.ExcPending
	if e0 != 0 {
		goto a
	}
bi:
	kn = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = kn
	ko = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = ko
	kp = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = kp
	kq = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = kq
	Fn3806(m, b+5424, b+512, 90728, 1594232)
	a = m.M
	e1 = m.ExcPending
	if e1 != 0 {
		goto a
	}
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = b4
	kr = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = kr
	ks = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ks
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = b3
	Fn1174(m, b+5424, l1, b+496, b+480)
	a = m.M
	e2 = m.ExcPending
	if e2 != 0 {
		goto a
	}
	kt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = kt
	ku = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(l3))) = ku
	e3 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if e3 == 0 {
		goto bj
	}
	b5 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = b5
	b6 = 4676900252094038016
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = b6
	kv = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = kv
	kw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = kw
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = b6
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = b5
	Fn1777(m, b+3168, b+464, b+448, -1554927784)
	a = m.M
	e4 = m.ExcPending
	if e4 != 0 {
		goto a
	}
	kx = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	if kx == 1 {
		aG = b + 3168
		goto bk
	}
	ky = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ky
	kz = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = kz
	Fn1523(m, b+7504, b+432)
	a = m.M
	e5 = m.ExcPending
	if e5 != 0 {
		goto a
	}
	aG = b + 7504
bk:
	t = *(*float64)(unsafe.Add(a, uint32(aG)))
	if base.F64_lt(base.F64_abs(t), float64(9.223372036854776e+18)) == 0 {
		goto bl
	}
	aI = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(t))
bm:
	b7 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = b7
	*(*float64)(unsafe.Add(a, uint32(b)+2720)) = base.F64_convert_i32_s(aI | 134221824)
	kA = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = kA
	kB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = kB
	kC = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = kC
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = b7
	Fn1559(m, b+5424, b+416, 48512, b+400, 1594304, 1)
	a = m.M
	e6 = m.ExcPending
	if e6 != 0 {
		goto a
	}
	kD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = kD
	kE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = kE
	goto b
bn:
	Fn3694(m, 42, 85048)
	a = m.M
	eV = m.ExcPending
	if eV != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bo:
	Fn3694(m, 42, 85048)
	a = m.M
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bp:
	Fn3694(m, 42, 85048)
	a = m.M
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
T:
	jP = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = jP
	jQ = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = jQ
	Fn1163(m, b+5424, l1, b+752)
	a = m.M
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
	bS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	if 1 < uint64(bS+-1) {
		goto bq
	}
	cL = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	cM = float64(0)
	if base.F64_gt(cL, cM)|base.F64_lt(cL, cM) == 1 {
		goto A
	}
	goto k
V:
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3312)) = g
	bL = int64(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[50]))))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = bL
	cG = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[51])))
	*(*float64)(unsafe.Add(a, uint32(l5))) = cG
	if bL != 7 {
		goto br
	}
	if base.I32_trunc_sat_f64_u(cG) == 0 {
		goto d
	}
br:
	jk = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = jk
	jl = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = jl
	jm = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = jm
	jn = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = jn
	Fn286(m, b+3248, l1, b+320, b+304)
	a = m.M
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
	bM = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = bM
	bN = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bM
	jo = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = jo
	jp = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = jp
	aB = Fn3804(m, b+288, b+272)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = 2
	if aB != 0 {
		goto bs
	}
	cH = float64(1)
bt:
	*(*float64)(unsafe.Add(a, uint32(b)+3312)) = cH
	if aB != 0 {
		goto bu
	}
	jq = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = jq
	jr = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = jr
	js = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = js
	jt = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = jt
	Fn3806(m, b+5424, b+256, 160728, 1593584)
	a = m.M
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	bO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = bP
	ju = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ju
	jv = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = jv
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bO
	eD = Fn3804(m, b+240, b+224)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = 2
	if eD != 0 {
		goto bv
	}
	cI = float64(1)
bw:
	*(*float64)(unsafe.Add(a, uint32(b)+3312)) = cI
bu:
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	if 1 < uint64(bQ+-1) {
		goto bx
	}
	cJ = *(*float64)(unsafe.Add(a, uint32(b)+3312))
	cK = float64(0)
	if base.F64_gt(cJ, cK)|base.F64_lt(cJ, cK) == 1 {
		goto B
	}
	goto d
bs:
	cH = float64(0)
	goto bt
bv:
	cI = float64(0)
	goto bw
B:
	eF = *(*int32)(unsafe.Add(a, uint32(l8)+8))
	if eF == 0 {
		goto bp
	}
	jy = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = jy
	jz = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = jz
	jA = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = jA
	jB = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = jB
	Fn1559(m, b+5424, b+192, 160728, b+176, 1593656, 1)
	a = m.M
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	jC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = jC
	jD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = jD
	jE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = jE
	jF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = jF
	jG = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = jG
	jH = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = jH
	Fn1152(m, b+5424, l1, b+160, b+144)
	a = m.M
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
	jI = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = jI
	jJ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = jJ
	jK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = jK
	jL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = jL
	jM = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = jM
	jN = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = jN
	Fn300(m, b+5424, l1, b+128, b+112, b+96)
	a = m.M
	eI = m.ExcPending
	if eI != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+3296)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = 37
	k2 = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[52])))
	*(*float64)(unsafe.Add(a, uint32(b)+2784)) = k2
	bR = int64(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[53]))))
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bR
	jO = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = jO
	Fn3692(m, b+80)
	a = m.M
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bx:
	if bQ == 0 {
		goto d
	}
	jw = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = jw
	jx = *(*int64)(unsafe.Add(a, uint32(b)+3312))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = jx
	eE = Fn3680(m, b+208)
	a = m.M
	if eE == 0 {
		goto d
	}
	goto B
A:
	eM = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if eM == 0 {
		goto bo
	}
	bT = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = bT
	bU = 4676900252094038016
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = bU
	jT = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = jT
	jU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = jU
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bT
	Fn1777(m, b+3168, b+720, b+704, -1554927784)
	a = m.M
	eN = m.ExcPending
	if eN != 0 {
		goto a
	}
	jV = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	if jV == 1 {
		aC = b + 3168
		goto by
	}
	jW = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = jW
	jX = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = jX
	Fn1523(m, b+7504, b+688)
	a = m.M
	eO = m.ExcPending
	if eO != 0 {
		goto a
	}
	aC = b + 7504
by:
	s = *(*float64)(unsafe.Add(a, uint32(aC)))
	if base.F64_lt(base.F64_abs(s), float64(9.223372036854776e+18)) == 0 {
		goto bz
	}
	aE = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(s))
bA:
	bV = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = bV
	*(*float64)(unsafe.Add(a, uint32(b)+2752)) = base.F64_convert_i32_s(aE | 192)
	jY = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = jY
	jZ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = jZ
	j0 = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = j0
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bV
	Fn1559(m, b+5424, b+672, 48512, b+656, 1593728, 1)
	a = m.M
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
	j1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = j1
	j2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = j2
	j3 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = j3
	j4 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = j4
	j5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = j5
	j6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = j6
	Fn3806(m, b+5424, b+640, 146088, 1593800)
	a = m.M
	eQ = m.ExcPending
	if eQ != 0 {
		goto a
	}
	j7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = j7
	j8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = j8
	eR = *(*int32)(unsafe.Add(a, uint32(b)+3320))
	if eR == 0 {
		goto bn
	}
	j9 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = j9
	ka = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = ka
	kb = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = kb
	kc = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = kc
	Fn1559(m, b+5424, b+624, 146088, b+608, 1593872, 1)
	a = m.M
	eS = m.ExcPending
	if eS != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
bq:
	if bS == 0 {
		goto k
	}
	jR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = jR
	jS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = jS
	eL = Fn3680(m, b+736)
	a = m.M
	if eL == 0 {
		goto k
	}
	goto A
bz:
	if 9218868437227405311 < base.I64_reinterpret_f64(s)&9223372036854775807 {
		aD = 0
		goto bB
	}
	cN = float64(4.294967296e+09)
	U = base.F64_copysign(base.F64_sub(s, base.F64_mul(base.F64_trunc(base.F64_mul(s, float64(2.3283064365386963e-10))), cN)), s)
	if base.F64_lt(U, float64(0)) != 0 {
		goto bC
	}
	cO = U
bD:
	aD = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cO))
bB:
	aE = aD
	goto bA
bC:
	cO = base.F64_add(U, cN)
	goto bD
bg:
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = 2
	k5 = *(*float64)(unsafe.Add(a, uint32(l2)))
	aF = base.I32_trunc_sat_f64_u(k5)
	if aF != 0 {
		goto bE
	}
	cP = float64(0)
bF:
	*(*float64)(unsafe.Add(a, uint32(b)+3328)) = cP
	if aF == 0 {
		goto bi
	}
	goto bh
bE:
	cP = float64(1)
	goto bF
bj:
	Fn3694(m, 42, 85048)
	a = m.M
	e7 = m.ExcPending
	if e7 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bl:
	if 9218868437227405311 < base.I64_reinterpret_f64(t)&9223372036854775807 {
		aH = 0
		goto bG
	}
	cQ = float64(4.294967296e+09)
	V = base.F64_copysign(base.F64_sub(t, base.F64_mul(base.F64_trunc(base.F64_mul(t, float64(2.3283064365386963e-10))), cQ)), t)
	if base.F64_lt(V, float64(0)) != 0 {
		goto bH
	}
	cR = V
bI:
	aH = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cR))
bG:
	aI = aH
	goto bm
bH:
	cR = base.F64_add(V, cQ)
	goto bI
e:
	Fn665(m, b+5424, l1)
	a = m.M
	fa = m.ExcPending
	if fa != 0 {
		goto a
	}
	goto z
bd:
	if b8 == 0 {
		goto e
	}
	kH = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = kH
	kI = *(*int64)(unsafe.Add(a, uint32(b)+3312))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = kI
	e9 = Fn3680(m, b+48)
	a = m.M
	if e9 != 0 {
		goto z
	}
	goto e
	goto e
}
func Fn1258(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var cR, b, cS, cT, cU, cV, I, cW, cX, J, cY, cZ, c0, d, c1, c2 int32
	var c3, c4, c5, c6, c7, c8, c9, da, db, dc, dd, de, df, dg, dh, au int32
	var di, dj, dk, dl, dm, dn, do, dp, dq, av, K, dr, ds, L, dt, du int32
	var dv, e, dw, dx, dy, dz, dA, dB, dC, dD, dE, dF, dG, dH, dI, dJ int32
	var dK, dL, dM, dN, N, dO, dP, O, dQ, dR, dS, f, dT, dU, dV, dW int32
	var dX, dY, dZ, d0, d1, d2, d3, d4, d5, d6, d7, d8, d9, aw, ea, eb int32
	var ec, ed, ee, ef, eg, eh, ei, ax, P, ej, ek, Q, el, em, en, g int32
	var eo, ep, eq, er, es, et, eu, ev, ew, ex, ey, ez, eA, eB, eC, eD int32
	var eE, eF, R, eG, eH, S, eI, eJ, eK, h, eL, eM, eN, eO, eP, eQ int32
	var eR, eS, eT, eU, eV, eW, eX, eY, eZ, e0, e1, ay, e2, e3, e4, e5 int32
	var e6, e7, e8, e9, fa, az, T, fb, fc, U, fd, fe, ff, i, fg, fh int32
	var fi, fj, fk, fl, fm, fn, fo, fp, fq, fr, fs, ft, fu, fv, fw, fx int32
	var fy, aA, fz, j, fA, fB, fC, fD, fE, fF, fG, fH, fI, fJ, fK, fL int32
	var fM, fN, fO, fP, V, fQ, fR int32
	var c, fS, fT, fU, fV, fW, aB, fX, fY, aC, fZ, f0, aD, aE, f1, f2 int64
	var aF, f3, f4, aG, f5, f6, aH, f7, f8, aI, f9, ga, gb, gc, gd, ge int64
	var gf, gg, gh, gi, gj, gk, u, aJ, gl, gm, aK, gn, gp, aL, aM, W int64
	var X, aN, aO, gq, gr, gs, gt, gu, gv, aP, aQ, aR, aS, aT, aU, gw int64
	var gx, gy, gz, gA, gB, aV, aW, aX, aY, gC, gD, gE, gF, gG, gH, Y int64
	var gI, aZ, gJ, gK, gL, gM, a0, gN, gO, gP, gQ, gR, gS, gT, a1, a2 int64
	var gU, gV, a3, gW, a4, a5, gX, gY, gZ, g0, g1, g2, a6, a7, g3, g4 int64
	var a8, g5, a9, g6, g7, ba, g8, g9, bb, ha, hb, bc, hc, hd, he, hf int64
	var hg, hh, hi, hj, hk, hl, hm, hn, v, w, ho, hp, k, hq, hr, bd int64
	var hs, ht, hu, be, hv, bf, bg, hw, hx, hy, hz, hA, hB, bh, bi, hC int64
	var hD, bj, hE, bk, bl, hF, hG, hH, hI, hJ, hK, bm, bn, hL, hM, Z int64
	var hN, hO, hP, hQ, hR, hS, hT, hU, hV, hW, hX, hY, hZ, h0, x, bo int64
	var h1, h2, bp, h3, h4, bq, br, aa, ab, bs, bt, h5, h6, h7, h8, h9 int64
	var ia, bu, bv, ac, ad, bw, bx, ib, ic, id, ie, ig, ih, by, bz, bA int64
	var bB, ii, ij, ik, il, im, in, ae, io, ip, iq, ir, is, bC, it, iu int64
	var iv, bD, iw, ix, iy, iz, iA, bE, bF, iB, iC, bG, iD, bH, bI, iE int64
	var iF, iG, iH, iI, iJ, bJ, bK, iK, iL, bL, iM, bM, bN, iN, iO, iP int64
	var iQ, iR, iS, bO, bP, iT, iU, af, iV, iW, iX, iY, iZ, i0, i1, i2 int64
	var i3, i4, i5, i6, i7, i8, y, z, i9, ja, l, jb, jc, bQ, jd, je int64
	var jf, bR, jg, bS, bT, jh, ji, jj, jk, jl, jm, bU, bV, jn, jo, bW int64
	var jp, bX, bY, jq, jr, js, jt, ju, jv, bZ, b0, jw, jx, ag, jy, jz int64
	var jA, jB, jC, jD, jE, jF, jG, jH, jI, jJ, jK, jL, A, b1, jM, jN int64
	var b2, jO, jP, b3, b4, ah, ai, b5, b6, jQ, jR, jS, jT, jU, jV, b7 int64
	var b8, aj, ak, b9, ca, jW, jX, jY, jZ, j0, j1, cb, cc, cd, ce, j2 int64
	var j3, j4, j5, j6, j7, al, j8, j9, ka, kb, kc, cf, kd, ke, kf, cg int64
	var kg, kh, ki, kj, kk, ch, ci, kl, km, cj, kn, ck, cl, ko, kp, kq int64
	var kr, ks, kt, cm, cn, ku, kv, co, kw, cp, cq, kx, ky, kz, kA, kB int64
	var kC, cr, cs, kD, kE, am, kF, kG, kH, kI, kJ, kK, kL, kM, kN, kO int64
	var kP, kQ, kR, kS, B, n, kT, kU, kV, kW, ct, cu, kX, kY, kZ, k0 int64
	var cv, cw, k1, k2, k3, k4, k5, cx, C, cy, k6, k7, cz, k8, k9, cA int64
	var la, lb, cB int64
	var lc, ld, an, le, cC, cD, ao, cE, cF, cG, lf, lg, lh, ap, D, E float64
	var o, p, li, lj, lk, aq, ll, cH, cI, cJ, cK, lm, ln, lo, lp, ar float64
	var F, G, q, r, lq, lr, ls, cL, as, lt, cM, cN, cO, cP, lu, lv float64
	var lw, lx, at, s, t, ly, cQ, lz, H float64
	cR = m.G0
	b = cR - 5376
	m.G0 = b
	if 33030144 <= uint32(b+3328) {
		goto y
	}
	cS = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(cS-(b+3328)) < 131073 {
		goto y
	}
	Fn1427(m, b+3328)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
y:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3200)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = 4687037474424225792
	fS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = fS
	fT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = fT
	Fn3806(m, b+3296, b+2384, 121632, 1643840)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	fU = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	if fU&4294967167 != 67 {
		goto Y
	}
	fV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = fV
	fW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = fW
	Fn3806(m, b+3264, b+1840, 121632, 1643912)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+3272))
	if I < 6 {
		goto f
	}
	lc = *(*float64)(unsafe.Add(a, uint32(b)+3264))
	if base.B2i32(I == 7)&base.B2i32(base.I32_trunc_sat_f64_u(lc) == 0) != 0 {
		goto f
	}
	if I|128 == 195 {
		goto f
	}
	aB = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = aB
	fX = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = fX
	fY = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = fY
	aC = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = aB
	Fn1765(m, b+3248, b+1824, b+1808)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
Z:
	aD = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = aD
	aE = 4687038024180039680
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = aD
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = f2
	Fn1710(m, b+3232, b+1792, b+1776)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+3240))
	if J < 6 {
		goto g
	}
	ld = *(*float64)(unsafe.Add(a, uint32(b)+3232))
	if base.B2i32(J == 7)&base.B2i32(base.I32_trunc_sat_f64_u(ld) == 0) != 0 {
		goto g
	}
	if J|128 == 195 {
		goto g
	}
	aF = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = aF
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = f3
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = f4
	aG = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = aF
	Fn1765(m, b+3216, b+1760, b+1744)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
aa:
	aH = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = aH
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+3216))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = f7
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = f8
	aI = 4681442884384194560
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = aH
	Fn1710(m, b+3200, b+1728, b+1712)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	if f9&4294967167 != 67 {
		goto ab
	}
	ga = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(b)+3312))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = gb
	gc = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = gc
	gd = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = gd
	Fn3780(m, b+3184, b+1664, b+1648)
	a = m.M
ac:
	gk = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = gk
	u = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = u
	an = *(*float64)(unsafe.Add(a, uint32(b)+3312))
	if u&-129 != 67 {
		goto z
	}
	d = base.I32_trunc_sat_f64_u(an)
	c1 = *(*int32)(unsafe.Add(a, _consts[10]))
	if c1 != d {
		goto ad
	}
	c2 = 0
	*(*int32)(unsafe.Add(a, _consts[11])) = c2
ad:
	c3 = *(*int32)(unsafe.Add(a, _consts[12]))
	if c3 != d {
		goto ae
	}
	c4 = 0
	*(*int32)(unsafe.Add(a, _consts[13])) = c4
ae:
	c5 = *(*int32)(unsafe.Add(a, _consts[14]))
	if c5 != d {
		goto af
	}
	c6 = 0
	*(*int32)(unsafe.Add(a, _consts[15])) = c6
af:
	c7 = *(*int32)(unsafe.Add(a, _consts[16]))
	if c7 != d {
		goto ag
	}
	c8 = 0
	*(*int32)(unsafe.Add(a, _consts[17])) = c8
ag:
	c9 = *(*int32)(unsafe.Add(a, _consts[18]))
	if c9 != d {
		goto ah
	}
	da = 0
	*(*int32)(unsafe.Add(a, _consts[19])) = da
ah:
	db = *(*int32)(unsafe.Add(a, _consts[20]))
	if db != d {
		goto ai
	}
	dc = 0
	*(*int32)(unsafe.Add(a, _consts[21])) = dc
ai:
	dd = *(*int32)(unsafe.Add(a, _consts[22]))
	if dd != d {
		goto aj
	}
	de = 0
	*(*int32)(unsafe.Add(a, _consts[23])) = de
aj:
	df = *(*int32)(unsafe.Add(a, _consts[24]))
	if df != d {
		goto z
	}
	dg = 0
	*(*int32)(unsafe.Add(a, _consts[25])) = dg
z:
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = u
	*(*float64)(unsafe.Add(a, uint32(b)+3280)) = an
	k = u
	o = an
	p = float64(1)
ak:
	hq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = hq
	hr = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = hr
	Fn3806(m, b+3024, b+1632, 121080, 1644200)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	bd = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = bd
	hs = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = hs
	if bd&4294967167 != 67 {
		goto al
	}
	ht = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = ht
	hu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = hu
	Fn3806(m, b+3024, b+1088, 121080, 1644272)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	be = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = be
	hv = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = hv
	N = base.I32_wrap_i64(be)
	if N < 6 {
		goto h
	}
	li = *(*float64)(unsafe.Add(a, uint32(b)+3264))
	if base.B2i32(N == 7)&base.B2i32(base.I32_trunc_sat_f64_u(li) == 0) != 0 {
		goto h
	}
	if N|128 == 195 {
		goto h
	}
	bf = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = bf
	bg = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = bg
	hw = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = hw
	hx = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = hx
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = bg
	Fn1765(m, b+3024, b+1072, b+1056)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	hy = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = hy
	hz = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = hz
am:
	bh = 4687039398569574400
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = bh
	bi = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = bi
	hC = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = hC
	hD = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = hD
	Fn1710(m, b+3024, b+1040, b+1024)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	bj = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = bj
	hE = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = hE
	O = base.I32_wrap_i64(bj)
	if O < 6 {
		goto i
	}
	lj = *(*float64)(unsafe.Add(a, uint32(b)+3232))
	if base.B2i32(O == 7)&base.B2i32(base.I32_trunc_sat_f64_u(lj) == 0) != 0 {
		goto i
	}
	if O|128 == 195 {
		goto i
	}
	bk = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = bk
	bl = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = bl
	hF = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = hF
	hG = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = hG
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = bl
	Fn1765(m, b+3024, b+1008, b+992)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	hH = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = hH
	hI = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = hI
an:
	bm = 4681442884384194560
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = bm
	bn = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = bn
	hL = *(*int64)(unsafe.Add(a, uint32(b)+3216))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = hL
	hM = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = hM
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = bn
	Fn1710(m, b+3024, b+976, b+960)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = Z
	hN = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+3200)) = hN
	if k&4294967167 != 67 {
		goto ao
	}
	if Z&4294967167 != 67 {
		goto j
	}
	hO = *(*int64)(unsafe.Add(a, uint32(b)+3312))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = hO
	hP = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = hP
	hQ = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = hQ
	hR = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = hR
	Fn3780(m, b+3024, b+912, b+896)
	a = m.M
	hS = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = hS
	hT = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = hT
A:
	h0 = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = h0
	x = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = x
	aq = *(*float64)(unsafe.Add(a, uint32(b)+3312))
	if x&-129 != 67 {
		goto B
	}
	f = base.I32_trunc_sat_f64_u(aq)
	dT = *(*int32)(unsafe.Add(a, _consts[10]))
	if dT != f {
		goto ap
	}
	dU = 0
	*(*int32)(unsafe.Add(a, _consts[11])) = dU
ap:
	dV = *(*int32)(unsafe.Add(a, _consts[12]))
	if dV != f {
		goto aq
	}
	dW = 0
	*(*int32)(unsafe.Add(a, _consts[13])) = dW
aq:
	dX = *(*int32)(unsafe.Add(a, _consts[14]))
	if dX != f {
		goto ar
	}
	dY = 0
	*(*int32)(unsafe.Add(a, _consts[15])) = dY
ar:
	dZ = *(*int32)(unsafe.Add(a, _consts[16]))
	if dZ != f {
		goto as
	}
	d0 = 0
	*(*int32)(unsafe.Add(a, _consts[17])) = d0
as:
	d1 = *(*int32)(unsafe.Add(a, _consts[18]))
	if d1 != f {
		goto at
	}
	d2 = 0
	*(*int32)(unsafe.Add(a, _consts[19])) = d2
at:
	d3 = *(*int32)(unsafe.Add(a, _consts[20]))
	if d3 != f {
		goto au
	}
	d4 = 0
	*(*int32)(unsafe.Add(a, _consts[21])) = d4
au:
	d5 = *(*int32)(unsafe.Add(a, _consts[22]))
	if d5 != f {
		goto av
	}
	d6 = 0
	*(*int32)(unsafe.Add(a, _consts[23])) = d6
av:
	d7 = *(*int32)(unsafe.Add(a, _consts[24]))
	if d7 != f {
		goto B
	}
	d8 = 0
	*(*int32)(unsafe.Add(a, _consts[25])) = d8
B:
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = x
	*(*float64)(unsafe.Add(a, uint32(b)+3280)) = aq
	l = x
	q = aq
	r = base.F64_add(p, float64(1))
aw:
	jb = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = jb
	jc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = jc
	Fn3806(m, b+3024, b+880, 99472, 1644560)
	a = m.M
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = bQ
	jd = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = jd
	if bQ&4294967167 != 67 {
		goto ax
	}
	je = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = je
	jf = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = jf
	Fn3806(m, b+3024, b+336, 99472, 1644632)
	a = m.M
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
	bR = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = bR
	jg = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = jg
	R = base.I32_wrap_i64(bR)
	if R < 6 {
		goto k
	}
	lq = *(*float64)(unsafe.Add(a, uint32(b)+3264))
	if base.B2i32(R == 7)&base.B2i32(base.I32_trunc_sat_f64_u(lq) == 0) != 0 {
		goto k
	}
	if R|128 == 195 {
		goto k
	}
	bS = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = bS
	bT = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = bT
	jh = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = jh
	ji = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ji
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bT
	Fn1765(m, b+3024, b+320, b+304)
	a = m.M
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	jj = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = jj
	jk = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = jk
ay:
	bU = 4687039948325388288
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = bU
	bV = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = bV
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bV
	jn = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = jn
	jo = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = jo
	Fn1710(m, b+3024, b+288, b+272)
	a = m.M
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
	bW = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = bW
	jp = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = jp
	S = base.I32_wrap_i64(bW)
	if S < 6 {
		goto l
	}
	lr = *(*float64)(unsafe.Add(a, uint32(b)+3232))
	if base.B2i32(S == 7)&base.B2i32(base.I32_trunc_sat_f64_u(lr) == 0) != 0 {
		goto l
	}
	if S|128 == 195 {
		goto l
	}
	bX = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = bX
	bY = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = bY
	jq = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = jq
	jr = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = jr
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bY
	Fn1765(m, b+3024, b+256, b+240)
	a = m.M
	eI = m.ExcPending
	if eI != 0 {
		goto a
	}
	js = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = js
	jt = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = jt
az:
	bZ = 4681442884384194560
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = bZ
	b0 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = b0
	jw = *(*int64)(unsafe.Add(a, uint32(b)+3216))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = jw
	jx = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = jx
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = b0
	Fn1710(m, b+3024, b+224, b+208)
	a = m.M
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = ag
	jy = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+3200)) = jy
	if l&4294967167 != 67 {
		goto aA
	}
	if ag&4294967167 != 67 {
		goto m
	}
	jz = *(*int64)(unsafe.Add(a, uint32(b)+3312))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = jz
	jA = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = jA
	jB = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = jB
	jC = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = jC
	Fn3780(m, b+3024, b+160, b+144)
	a = m.M
	jD = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = jD
	jE = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = jE
C:
	cL = base.F64_add(r, float64(1))
	jL = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = jL
	A = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = A
	as = *(*float64)(unsafe.Add(a, uint32(b)+3312))
	if A&-129 != 67 {
		n = A
		s = as
		t = cL
		goto e
	}
	h = base.I32_trunc_sat_f64_u(as)
	eL = *(*int32)(unsafe.Add(a, _consts[10]))
	if eL != h {
		goto aB
	}
	eM = 0
	*(*int32)(unsafe.Add(a, _consts[11])) = eM
aB:
	eN = *(*int32)(unsafe.Add(a, _consts[12]))
	if eN != h {
		goto aC
	}
	eO = 0
	*(*int32)(unsafe.Add(a, _consts[13])) = eO
aC:
	eP = *(*int32)(unsafe.Add(a, _consts[14]))
	if eP != h {
		goto aD
	}
	eQ = 0
	*(*int32)(unsafe.Add(a, _consts[15])) = eQ
aD:
	eR = *(*int32)(unsafe.Add(a, _consts[16]))
	if eR != h {
		goto aE
	}
	eS = 0
	*(*int32)(unsafe.Add(a, _consts[17])) = eS
aE:
	eT = *(*int32)(unsafe.Add(a, _consts[18]))
	if eT != h {
		goto aF
	}
	eU = 0
	*(*int32)(unsafe.Add(a, _consts[19])) = eU
aF:
	eV = *(*int32)(unsafe.Add(a, _consts[20]))
	if eV != h {
		goto aG
	}
	eW = 0
	*(*int32)(unsafe.Add(a, _consts[21])) = eW
aG:
	eX = *(*int32)(unsafe.Add(a, _consts[22]))
	if eX != h {
		goto aH
	}
	eY = 0
	*(*int32)(unsafe.Add(a, _consts[23])) = eY
aH:
	eZ = *(*int32)(unsafe.Add(a, _consts[24]))
	if eZ != h {
		goto aI
	}
	e0 = 0
	*(*int32)(unsafe.Add(a, _consts[25])) = e0
aI:
	n = A
	s = as
	t = cL
e:
	kT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = kT
	kU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = kU
	Fn2041(m, b+3024, b+128)
	a = m.M
	fw = m.ExcPending
	if fw != 0 {
		goto a
	}
	kV = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = kV
	kW = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = kW
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = 2
	fx = *(*int32)(unsafe.Add(a, _consts[1]))
	ly = *(*float64)(unsafe.Add(a, uint32(b)+3296))
	fy = *(*int32)(unsafe.Add(a, uint32(fx+base.I32_trunc_sat_f64_u(ly))))
	aA = base.F64_lt(t, base.F64_convert_i32_u(fy))
	if aA != 0 {
		goto aJ
	}
	cQ = float64(0)
aK:
	*(*float64)(unsafe.Add(a, uint32(b)+3280)) = cQ
	if aA == 0 {
		C = n
		H = s
		goto aL
	}
	if n&4294967167 != 67 {
		goto aM
	}
	ct = 4684405793343143936
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = ct
	cu = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = cu
	kX = *(*int64)(unsafe.Add(a, uint32(b)+3312))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = kX
	kY = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = kY
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ct
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cu
	Fn3780(m, b+3024, b+80, b+64)
	a = m.M
	kZ = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = kZ
	k0 = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = k0
aN:
	k5 = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = k5
	cx = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = cx
	lz = *(*float64)(unsafe.Add(a, uint32(b)+3312))
	C = cx
	H = lz
aL:
	if C&-129 != 67 {
		goto D
	}
	j = base.I32_trunc_sat_f64_u(H)
	fA = *(*int32)(unsafe.Add(a, _consts[10]))
	if fA != j {
		goto aO
	}
	fB = 0
	*(*int32)(unsafe.Add(a, _consts[11])) = fB
aO:
	fC = *(*int32)(unsafe.Add(a, _consts[12]))
	if fC != j {
		goto aP
	}
	fD = 0
	*(*int32)(unsafe.Add(a, _consts[13])) = fD
aP:
	fE = *(*int32)(unsafe.Add(a, _consts[14]))
	if fE != j {
		goto aQ
	}
	fF = 0
	*(*int32)(unsafe.Add(a, _consts[15])) = fF
aQ:
	fG = *(*int32)(unsafe.Add(a, _consts[16]))
	if fG != j {
		goto aR
	}
	fH = 0
	*(*int32)(unsafe.Add(a, _consts[17])) = fH
aR:
	fI = *(*int32)(unsafe.Add(a, _consts[18]))
	if fI != j {
		goto aS
	}
	fJ = 0
	*(*int32)(unsafe.Add(a, _consts[19])) = fJ
aS:
	fK = *(*int32)(unsafe.Add(a, _consts[20]))
	if fK != j {
		goto aT
	}
	fL = 0
	*(*int32)(unsafe.Add(a, _consts[21])) = fL
aT:
	fM = *(*int32)(unsafe.Add(a, _consts[22]))
	if fM != j {
		goto aU
	}
	fN = 0
	*(*int32)(unsafe.Add(a, _consts[23])) = fN
aU:
	fO = *(*int32)(unsafe.Add(a, _consts[24]))
	if fO != j {
		goto D
	}
	fP = 0
	*(*int32)(unsafe.Add(a, _consts[25])) = fP
D:
	*(*float64)(unsafe.Add(a, uint32(b)+3296)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = C
	V = base.I32_wrap_i64(C)
	if V < 6 {
		goto n
	}
	if base.B2i32(base.I32_trunc_sat_f64_u(H) == 0)&base.B2i32(V == 7) != 0 {
		goto n
	}
	if V|128 == 195 {
		goto n
	}
	cy = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = cy
	k6 = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = k6
	k7 = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = k7
	cz = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = cz
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cz
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cy
	Fn1765(m, b+3280, b+48, b+32)
	a = m.M
	fQ = m.ExcPending
	if fQ != 0 {
		goto a
	}
aV:
	cA = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = cA
	la = *(*int64)(unsafe.Add(a, uint32(b)+3280))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = la
	lb = *(*int64)(unsafe.Add(a, uint32(b)+3288))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = lb
	cB = 4684814261912862720
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = cB
	*(*int64)(unsafe.Add(a, uint32(b))) = cB
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cA
	Fn1710(m, l0, b+16, b)
	a = m.M
	fR = m.ExcPending
	if fR == 0 {
		m.G0 = b + 5376
		return
	}
a:
	return
Y:
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3264)) = base.F64_convert_i32_u(l1)
	dh = *(*int32)(unsafe.Add(a, _consts[1]))
	au = dh + l1
	aJ = int64(*(*uint8)(unsafe.Add(a, uint32(au)+1408)))
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = aJ
	le = *(*float64)(unsafe.Add(a, uint32(au)+1400))
	*(*float64)(unsafe.Add(a, uint32(b)+3248)) = le
	if aJ != 6 {
		goto aW
	}
	gl = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = gl
	gm = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = gm
	Fn1927(m, b+3008, b+2288)
	a = m.M
	aK = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	if 1 < uint64(aK+-1) {
		goto aX
	}
	cC = *(*float64)(unsafe.Add(a, uint32(b)+3008))
	cD = float64(0)
	if base.F64_gt(cC, cD)|base.F64_lt(cC, cD) == 1 {
		goto E
	}
F:
	aV = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+3200)) = aW
	aX = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = aX
	aY = 4683094900604928000
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = aV
	gC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	gD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = gD
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = gC
	Fn2464(m, b+3024, b+2176, b+2160, b+2144)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	gE = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = gE
	gF = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = gF
aY:
	gG = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = gG
	gH = *(*int64)(unsafe.Add(a, uint32(b)+3216))
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = gH
aZ:
	Y = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = Y
	gI = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = gI
	if 1 < uint64(Y+-1) {
		goto a0
	}
	ao = float64(0)
	cE = *(*float64)(unsafe.Add(a, uint32(b)+3232))
	if base.F64_gt(cE, ao)|base.F64_lt(cE, ao) == 1 {
		goto G
	}
	w = 195
	D = float64(226936)
	E = ao
o:
	ho = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = ho
	hp = *(*int64)(unsafe.Add(a, uint32(b)+3216))
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = hp
	k = w
	o = D
	p = E
	goto ak
f:
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = fZ
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = f0
	goto Z
g:
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = f5
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = f6
	goto aa
ab:
	ge = *(*int64)(unsafe.Add(a, uint32(b)+3312))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = ge
	gf = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = gf
	gg = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = gg
	gh = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = gh
	Fn1593(m, b+3024, b+1696, b+1680)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	gi = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = gi
	gj = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = gj
	goto ac
aW:
	aP = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = aP
	Fn3806(m, b+3152, b+2368, 84024, 1698056)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	aR = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = aS
	aT = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = aT
	aU = 4683094900604928000
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = aR
	gw = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = gw
	gx = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = gx
	gy = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	gz = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = gz
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = gy
	Fn2469(m, b+3024, b+2352, b+2336, b+2320, b+2304)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	gA = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = gA
	gB = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = gB
	goto aZ
E:
	aL = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+3200)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = aL
	Fn3806(m, b+3024, b+2256, 84024, 1643984)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	W = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = W
	aN = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = aN
	aO = 4683094900604928000
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = aO
	gq = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = gr
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = W
	gs = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = gs
	gt = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = gt
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = aO
	Fn2469(m, b+3024, b+2240, b+2224, b+2208, b+2192)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	gu = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = gu
	gv = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = gv
	goto aY
aX:
	if aK == 0 {
		goto F
	}
	gn = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = gn
	gp = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = gp
	di = Fn3680(m, b+2272)
	a = m.M
	if di == 0 {
		goto F
	}
	goto E
G:
	gL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = gL
	gM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = gM
	Fn3806(m, b+3024, b+2112, 121632, 1644056)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = a0
	gN = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+3200)) = gN
	if base.I32_wrap_i64(a0) != 7 {
		goto H
	}
	lf = *(*float64)(unsafe.Add(a, uint32(b)+3200))
	if base.I32_trunc_sat_f64_u(lf) != 0 {
		goto H
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = 4648066659167240192
p:
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = g1
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = g2
a1:
	a6 = 4687038024180039680
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = a6
	a7 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = a7
	g3 = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = g3
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = g4
	Fn1710(m, b+3024, b+2000, b+1984)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = a8
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = g5
	L = base.I32_wrap_i64(a8)
	if L < 6 {
		goto q
	}
	lh = *(*float64)(unsafe.Add(a, uint32(b)+3152))
	if base.B2i32(L == 7)&base.B2i32(base.I32_trunc_sat_f64_u(lh) == 0) != 0 {
		goto q
	}
	if L|128 == 195 {
		goto q
	}
	a9 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = a9
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = g6
	g7 = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = g7
	ba = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = a9
	Fn1765(m, b+3136, b+1968, b+1952)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
a2:
	bb = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = bb
	ha = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = ha
	hb = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = hb
	bc = 4681442884384194560
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = bb
	Fn1710(m, b+3120, b+1936, b+1920)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	hc = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	if hc&4294967167 != 67 {
		goto a3
	}
	hd = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = hd
	he = *(*int64)(unsafe.Add(a, uint32(b)+3312))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = he
	hf = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = hf
	hg = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = hg
	Fn3780(m, b+3104, b+1872, b+1856)
	a = m.M
a4:
	hn = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = hn
	v = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = v
	ap = *(*float64)(unsafe.Add(a, uint32(b)+3312))
	if v&-129 != 67 {
		goto I
	}
	e = base.I32_trunc_sat_f64_u(ap)
	dw = *(*int32)(unsafe.Add(a, _consts[10]))
	if dw != e {
		goto a5
	}
	dx = 0
	*(*int32)(unsafe.Add(a, _consts[11])) = dx
a5:
	dy = *(*int32)(unsafe.Add(a, _consts[12]))
	if dy != e {
		goto a6
	}
	dz = 0
	*(*int32)(unsafe.Add(a, _consts[13])) = dz
a6:
	dA = *(*int32)(unsafe.Add(a, _consts[14]))
	if dA != e {
		goto a7
	}
	dB = 0
	*(*int32)(unsafe.Add(a, _consts[15])) = dB
a7:
	dC = *(*int32)(unsafe.Add(a, _consts[16]))
	if dC != e {
		goto a8
	}
	dD = 0
	*(*int32)(unsafe.Add(a, _consts[17])) = dD
a8:
	dE = *(*int32)(unsafe.Add(a, _consts[18]))
	if dE != e {
		goto a9
	}
	dF = 0
	*(*int32)(unsafe.Add(a, _consts[19])) = dF
a9:
	dG = *(*int32)(unsafe.Add(a, _consts[20]))
	if dG != e {
		goto ba
	}
	dH = 0
	*(*int32)(unsafe.Add(a, _consts[21])) = dH
ba:
	dI = *(*int32)(unsafe.Add(a, _consts[22]))
	if dI != e {
		goto bb
	}
	dJ = 0
	*(*int32)(unsafe.Add(a, _consts[23])) = dJ
bb:
	dK = *(*int32)(unsafe.Add(a, _consts[24]))
	if dK != e {
		goto I
	}
	dL = 0
	*(*int32)(unsafe.Add(a, _consts[25])) = dL
I:
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = v
	*(*float64)(unsafe.Add(a, uint32(b)+3216)) = ap
	w = v
	D = ap
	E = float64(1)
	goto o
a0:
	cF = float64(0)
	aZ = 195
	cG = float64(226936)
	if Y == 0 {
		w = aZ
		D = cG
		E = cF
		goto o
	}
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = gJ
	gK = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = gK
	do = Fn3680(m, b+2128)
	a = m.M
	if do == 0 {
		w = aZ
		D = cG
		E = cF
		goto o
	}
	goto G
H:
	gO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = gO
	gP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = gP
	Fn3806(m, b+3168, b+2096, 121632, 1644128)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)+3176))
	switch av {
	case 0:
		goto bc
	case 1:
		goto bd
	case 2:
		goto be
	case 3, 4, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66:
		goto bf
	case 5:
		goto bg
	case 6:
		goto bh
	case 33:
		goto bi
	case 67:
		goto J
	default:
	}
	if av == 195 {
		goto J
	}
bf:
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = 4673071752606121984
b:
	a1 = 4687038573935853568
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = a1
	a2 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = a2
	gU = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = gU
	gV = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = gV
	Fn1709(m, b+3024, b+2064, b+2048)
	a = m.M
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = a3
	gW = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = gW
	K = base.I32_wrap_i64(a3)
	if K < 6 {
		goto p
	}
	lg = *(*float64)(unsafe.Add(a, uint32(b)+3184))
	if base.B2i32(K == 7)&base.B2i32(base.I32_trunc_sat_f64_u(lg) == 0) != 0 {
		goto p
	}
	if K|128 == 195 {
		goto p
	}
	a4 = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = a4
	a5 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = a5
	gX = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = gX
	gY = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = gY
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = a5
	Fn1765(m, b+3024, b+2032, b+2016)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = gZ
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = g0
	goto a1
J:
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = 4658498825491578880
	goto b
bi:
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = gQ
	gR = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = gR
	Fn1896(m, b+3024, b+2080)
	a = m.M
	gS = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = gS
	gT = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = gT
	goto b
bg:
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = 4680518744861048832
	goto b
bh:
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = 4673067354559610880
	goto b
bc:
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = 4647925921678884864
	goto b
be:
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = 4680517645349421056
	goto b
bd:
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = 4641803840935428096
	goto b
q:
	g8 = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = g8
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = g9
	goto a2
a3:
	hh = *(*int64)(unsafe.Add(a, uint32(b)+3312))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = hh
	hi = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = hi
	hj = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = hj
	hk = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = hk
	Fn1593(m, b+3024, b+1904, b+1888)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	hl = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = hl
	hm = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = hm
	goto a4
al:
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3264)) = base.F64_convert_i32_u(l1)
	d9 = *(*int32)(unsafe.Add(a, _consts[1]))
	aw = d9 + l1
	bo = int64(*(*uint8)(unsafe.Add(a, uint32(aw)+1408)))
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = bo
	ll = *(*float64)(unsafe.Add(a, uint32(aw)+1400))
	*(*float64)(unsafe.Add(a, uint32(b)+3248)) = ll
	if bo != 6 {
		goto bj
	}
	h1 = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = h1
	h2 = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = h2
	Fn1927(m, b+2800, b+1536)
	a = m.M
	bp = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	if 1 < uint64(bp+-1) {
		goto bk
	}
	cH = *(*float64)(unsafe.Add(a, uint32(b)+2800))
	cI = float64(0)
	if base.F64_gt(cH, cI)|base.F64_lt(cH, cI) == 1 {
		goto K
	}
L:
	by = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+3200)) = bz
	bA = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = bA
	bB = 4683056967453769728
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = by
	ii = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	ij = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = ij
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = ii
	Fn2464(m, b+3024, b+1424, b+1408, b+1392)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	ik = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = ik
	il = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = il
bl:
	im = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = im
	in = *(*int64)(unsafe.Add(a, uint32(b)+3216))
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = in
bm:
	ae = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = ae
	io = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = io
	if 1 < uint64(ae+-1) {
		goto bn
	}
	cJ = *(*float64)(unsafe.Add(a, uint32(b)+3232))
	cK = float64(0)
	if base.F64_gt(cJ, cK)|base.F64_lt(cJ, cK) == 1 {
		goto M
	}
	z = k
	F = o
	G = p
r:
	i9 = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = i9
	ja = *(*int64)(unsafe.Add(a, uint32(b)+3216))
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = ja
	l = z
	q = F
	r = G
	goto aw
h:
	hA = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = hA
	hB = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = hB
	goto am
i:
	hJ = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = hJ
	hK = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = hK
	goto an
j:
	hU = *(*int64)(unsafe.Add(a, uint32(b)+3312))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = hU
	hV = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = hV
	hW = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = hW
	hX = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = hX
	Fn1593(m, b+3024, b+944, b+928)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	hY = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = hY
	hZ = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = hZ
	goto A
ao:
	if k != 1 {
		goto j
	}
	if Z != 1 {
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = 1
	lk = *(*float64)(unsafe.Add(a, uint32(b)+3200))
	*(*float64)(unsafe.Add(a, uint32(b)+3184)) = base.F64_add(o, lk)
	goto A
bj:
	bu = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = bu
	Fn3806(m, b+3024, b+1616, 84024, 1698128)
	a = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = ac
	bw = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = bw
	bx = 4683056967453769728
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = bx
	ib = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = ib
	ic = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = ic
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = ac
	id = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = id
	ie = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = ie
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = bx
	Fn2469(m, b+3024, b+1600, b+1584, b+1568, b+1552)
	a = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	ig = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = ig
	ih = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = ih
	goto bm
K:
	bq = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+3200)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = bq
	Fn3806(m, b+3024, b+1504, 84024, 1644344)
	a = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = aa
	bs = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = bs
	bt = 4683056967453769728
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = bt
	h5 = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = h5
	h6 = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = h6
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = aa
	h7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = h7
	h8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = h8
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = bt
	Fn2469(m, b+3024, b+1488, b+1472, b+1456, b+1440)
	a = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	h9 = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = h9
	ia = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = ia
	goto bl
bk:
	if bp == 0 {
		goto L
	}
	h3 = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = h3
	h4 = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = h4
	ea = Fn3680(m, b+1520)
	a = m.M
	if ea == 0 {
		goto L
	}
	goto K
M:
	ir = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = ir
	is = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = is
	Fn3806(m, b+3024, b+1360, 121080, 1644416)
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	bC = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = bC
	it = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+3200)) = it
	if base.I32_wrap_i64(bC) != 7 {
		goto N
	}
	lm = *(*float64)(unsafe.Add(a, uint32(b)+3200))
	if base.I32_trunc_sat_f64_u(lm) != 0 {
		goto N
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = 4648066659167240192
s:
	iI = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = iI
	iJ = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = iJ
bo:
	bJ = 4687039398569574400
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = bJ
	bK = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = bK
	iK = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = iK
	iL = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = iL
	Fn1710(m, b+3024, b+1248, b+1232)
	a = m.M
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	bL = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = bL
	iM = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = iM
	Q = base.I32_wrap_i64(bL)
	if Q < 6 {
		goto t
	}
	lo = *(*float64)(unsafe.Add(a, uint32(b)+3152))
	if base.B2i32(Q == 7)&base.B2i32(base.I32_trunc_sat_f64_u(lo) == 0) != 0 {
		goto t
	}
	if Q|128 == 195 {
		goto t
	}
	bM = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = bM
	bN = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = bN
	iN = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = iN
	iO = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = iO
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = bN
	Fn1765(m, b+3024, b+1216, b+1200)
	a = m.M
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	iP = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = iP
	iQ = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = iQ
bp:
	bO = 4681442884384194560
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = bO
	bP = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = bP
	iT = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = iT
	iU = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = iU
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = bP
	Fn1710(m, b+3024, b+1184, b+1168)
	a = m.M
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = af
	iV = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = iV
	if k&4294967167 != 67 {
		goto bq
	}
	if af&4294967167 != 67 {
		goto u
	}
	iW = *(*int64)(unsafe.Add(a, uint32(b)+3312))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = iW
	iX = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = iX
	iY = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = iY
	iZ = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = iZ
	Fn3780(m, b+3024, b+1120, b+1104)
	a = m.M
	i0 = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = i0
	i1 = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = i1
O:
	i8 = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = i8
	y = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = y
	ar = *(*float64)(unsafe.Add(a, uint32(b)+3312))
	if y&-129 != 67 {
		goto P
	}
	g = base.I32_trunc_sat_f64_u(ar)
	eo = *(*int32)(unsafe.Add(a, _consts[10]))
	if eo != g {
		goto br
	}
	ep = 0
	*(*int32)(unsafe.Add(a, _consts[11])) = ep
br:
	eq = *(*int32)(unsafe.Add(a, _consts[12]))
	if eq != g {
		goto bs
	}
	er = 0
	*(*int32)(unsafe.Add(a, _consts[13])) = er
bs:
	es = *(*int32)(unsafe.Add(a, _consts[14]))
	if es != g {
		goto bt
	}
	et = 0
	*(*int32)(unsafe.Add(a, _consts[15])) = et
bt:
	eu = *(*int32)(unsafe.Add(a, _consts[16]))
	if eu != g {
		goto bu
	}
	ev = 0
	*(*int32)(unsafe.Add(a, _consts[17])) = ev
bu:
	ew = *(*int32)(unsafe.Add(a, _consts[18]))
	if ew != g {
		goto bv
	}
	ex = 0
	*(*int32)(unsafe.Add(a, _consts[19])) = ex
bv:
	ey = *(*int32)(unsafe.Add(a, _consts[20]))
	if ey != g {
		goto bw
	}
	ez = 0
	*(*int32)(unsafe.Add(a, _consts[21])) = ez
bw:
	eA = *(*int32)(unsafe.Add(a, _consts[22]))
	if eA != g {
		goto bx
	}
	eB = 0
	*(*int32)(unsafe.Add(a, _consts[23])) = eB
bx:
	eC = *(*int32)(unsafe.Add(a, _consts[24]))
	if eC != g {
		goto P
	}
	eD = 0
	*(*int32)(unsafe.Add(a, _consts[25])) = eD
P:
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = y
	*(*float64)(unsafe.Add(a, uint32(b)+3216)) = ar
	z = y
	F = ar
	G = base.F64_add(p, float64(1))
	goto r
bn:
	if ae == 0 {
		z = k
		F = o
		G = p
		goto r
	}
	ip = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = ip
	iq = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = iq
	eg = Fn3680(m, b+1376)
	a = m.M
	if eg == 0 {
		z = k
		F = o
		G = p
		goto r
	}
	goto M
N:
	iu = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = iu
	iv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = iv
	Fn3806(m, b+3024, b+1344, 121080, 1644488)
	a = m.M
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	bD = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = bD
	iw = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = iw
	ax = base.I32_wrap_i64(bD)
	switch ax {
	case 0:
		goto by
	case 1:
		goto bz
	case 2:
		goto bA
	case 3, 4, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66:
		goto bB
	case 5:
		goto bC
	case 6:
		goto bD
	case 33:
		goto bE
	case 67:
		goto Q
	default:
	}
	if ax == 195 {
		goto Q
	}
bB:
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = 4673071752606121984
c:
	bE = 4687038573935853568
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = bE
	bF = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = bF
	iB = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = iB
	iC = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = iC
	Fn1709(m, b+3024, b+1312, b+1296)
	a = m.M
	bG = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = bG
	iD = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = iD
	P = base.I32_wrap_i64(bG)
	if P < 6 {
		goto s
	}
	ln = *(*float64)(unsafe.Add(a, uint32(b)+3184))
	if base.B2i32(P == 7)&base.B2i32(base.I32_trunc_sat_f64_u(ln) == 0) != 0 {
		goto s
	}
	if P|128 == 195 {
		goto s
	}
	bH = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = bH
	bI = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = bI
	iE = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = iE
	iF = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = iF
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = bI
	Fn1765(m, b+3024, b+1280, b+1264)
	a = m.M
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	iG = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = iG
	iH = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = iH
	goto bo
Q:
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = 4658498825491578880
	goto c
bE:
	ix = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = ix
	iy = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = iy
	Fn1896(m, b+3024, b+1328)
	a = m.M
	iz = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = iz
	iA = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = iA
	goto c
bC:
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = 4680518744861048832
	goto c
bD:
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = 4673067354559610880
	goto c
by:
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = 4647925921678884864
	goto c
bA:
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = 4680517645349421056
	goto c
bz:
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = 4641803840935428096
	goto c
t:
	iR = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = iR
	iS = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = iS
	goto bp
u:
	i2 = *(*int64)(unsafe.Add(a, uint32(b)+3312))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = i2
	i3 = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = i3
	i4 = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = i4
	i5 = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = i5
	Fn1593(m, b+3024, b+1152, b+1136)
	a = m.M
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	i6 = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = i6
	i7 = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = i7
	goto O
bq:
	if k != 1 {
		goto u
	}
	if af != 1 {
		goto u
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = 1
	lp = *(*float64)(unsafe.Add(a, uint32(b)+3120))
	*(*float64)(unsafe.Add(a, uint32(b)+3104)) = base.F64_add(o, lp)
	goto O
ax:
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3264)) = base.F64_convert_i32_u(l1)
	e1 = *(*int32)(unsafe.Add(a, _consts[1]))
	ay = e1 + l1
	b1 = int64(*(*uint8)(unsafe.Add(a, uint32(ay)+1408)))
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = b1
	lt = *(*float64)(unsafe.Add(a, uint32(ay)+1400))
	*(*float64)(unsafe.Add(a, uint32(b)+3248)) = lt
	if b1 != 6 {
		goto bF
	}
	jM = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = jM
	jN = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = jN
	Fn1927(m, b+2592, b+784)
	a = m.M
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	if 1 < uint64(b2+-1) {
		goto bG
	}
	cM = *(*float64)(unsafe.Add(a, uint32(b)+2592))
	cN = float64(0)
	if base.F64_gt(cM, cN)|base.F64_lt(cM, cN) == 1 {
		goto R
	}
S:
	cb = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+3200)) = cc
	cd = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = cd
	ce = 4681572077000458240
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = ce
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = cb
	j2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	j3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = ce
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = cd
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = j3
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = j2
	Fn2464(m, b+3024, b+672, b+656, b+640)
	a = m.M
	e7 = m.ExcPending
	if e7 != 0 {
		goto a
	}
	j4 = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = j4
	j5 = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = j5
bH:
	j6 = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = j6
	j7 = *(*int64)(unsafe.Add(a, uint32(b)+3216))
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = j7
bI:
	al = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = al
	j8 = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = j8
	if 1 < uint64(al+-1) {
		goto bJ
	}
	cO = *(*float64)(unsafe.Add(a, uint32(b)+3232))
	cP = float64(0)
	if base.F64_gt(cO, cP)|base.F64_lt(cO, cP) == 1 {
		goto T
	}
	n = l
	s = q
	t = r
	goto e
k:
	jl = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = jl
	jm = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = jm
	goto ay
l:
	ju = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = ju
	jv = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = jv
	goto az
m:
	jF = *(*int64)(unsafe.Add(a, uint32(b)+3312))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = jF
	jG = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = jG
	jH = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = jH
	jI = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = jI
	Fn1593(m, b+3024, b+192, b+176)
	a = m.M
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
	jJ = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = jJ
	jK = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = jK
	goto C
aA:
	if l != 1 {
		goto m
	}
	if ag != 1 {
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = 1
	ls = *(*float64)(unsafe.Add(a, uint32(b)+3200))
	*(*float64)(unsafe.Add(a, uint32(b)+3184)) = base.F64_add(q, ls)
	goto C
bF:
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = b8
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = b8
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = b7
	Fn3806(m, b+3024, b+864, 84024, 1698200)
	a = m.M
	e5 = m.ExcPending
	if e5 != 0 {
		goto a
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = aj
	b9 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = b9
	ca = 4681572077000458240
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = ca
	jW = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = jW
	jX = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = jX
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = aj
	jY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = jY
	jZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = jZ
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = b9
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = ca
	Fn2469(m, b+3024, b+848, b+832, b+816, b+800)
	a = m.M
	e6 = m.ExcPending
	if e6 != 0 {
		goto a
	}
	j0 = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = j0
	j1 = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = j1
	goto bI
R:
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+3200)) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = b3
	Fn3806(m, b+3024, b+752, 84024, 1644704)
	a = m.M
	e3 = m.ExcPending
	if e3 != 0 {
		goto a
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = ah
	b5 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = b5
	b6 = 4681572077000458240
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = b6
	jQ = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = jQ
	jR = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = jR
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = ah
	jS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = jS
	jT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = jT
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = b5
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = b6
	Fn2469(m, b+3024, b+736, b+720, b+704, b+688)
	a = m.M
	e4 = m.ExcPending
	if e4 != 0 {
		goto a
	}
	jU = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = jU
	jV = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = jV
	goto bH
bG:
	if b2 == 0 {
		goto S
	}
	jO = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = jO
	jP = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = jP
	e2 = Fn3680(m, b+768)
	a = m.M
	if e2 == 0 {
		goto S
	}
	goto R
T:
	kb = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = kb
	kc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = kc
	Fn3806(m, b+3024, b+608, 99472, 1644776)
	a = m.M
	e9 = m.ExcPending
	if e9 != 0 {
		goto a
	}
	cf = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = cf
	kd = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+3200)) = kd
	if base.I32_wrap_i64(cf) != 7 {
		goto U
	}
	lu = *(*float64)(unsafe.Add(a, uint32(b)+3200))
	if base.I32_trunc_sat_f64_u(lu) != 0 {
		goto U
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = 4648066659167240192
v:
	ks = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = ks
	kt = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = kt
bK:
	cm = 4687040772959109120
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = cm
	cn = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = cm
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = cn
	ku = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = ku
	kv = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = kv
	Fn1710(m, b+3024, b+496, b+480)
	a = m.M
	fc = m.ExcPending
	if fc != 0 {
		goto a
	}
	co = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = co
	kw = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = kw
	U = base.I32_wrap_i64(co)
	if U < 6 {
		goto w
	}
	lw = *(*float64)(unsafe.Add(a, uint32(b)+3152))
	if base.B2i32(U == 7)&base.B2i32(base.I32_trunc_sat_f64_u(lw) == 0) != 0 {
		goto w
	}
	if U|128 == 195 {
		goto w
	}
	cp = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = cp
	cq = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = cq
	kx = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = kx
	ky = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ky
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cp
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = cq
	Fn1765(m, b+3024, b+464, b+448)
	a = m.M
	fd = m.ExcPending
	if fd != 0 {
		goto a
	}
	kz = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = kz
	kA = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = kA
bL:
	cr = 4680844750058684416
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = cr
	cs = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = cs
	kD = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = kD
	kE = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = kE
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cr
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = cs
	Fn1710(m, b+3024, b+432, b+416)
	a = m.M
	fe = m.ExcPending
	if fe != 0 {
		goto a
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = am
	kF = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = kF
	if l&4294967167 != 67 {
		goto bM
	}
	if am&4294967167 != 67 {
		goto x
	}
	kG = *(*int64)(unsafe.Add(a, uint32(b)+3312))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = kG
	kH = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = kH
	kI = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = kI
	kJ = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = kJ
	Fn3780(m, b+3024, b+368, b+352)
	a = m.M
	kK = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = kK
	kL = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = kL
V:
	kS = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = kS
	B = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = B
	at = *(*float64)(unsafe.Add(a, uint32(b)+3312))
	if B&-129 != 67 {
		goto W
	}
	i = base.I32_trunc_sat_f64_u(at)
	fg = *(*int32)(unsafe.Add(a, _consts[10]))
	if fg != i {
		goto bN
	}
	fh = 0
	*(*int32)(unsafe.Add(a, _consts[11])) = fh
bN:
	fi = *(*int32)(unsafe.Add(a, _consts[12]))
	if fi != i {
		goto bO
	}
	fj = 0
	*(*int32)(unsafe.Add(a, _consts[13])) = fj
bO:
	fk = *(*int32)(unsafe.Add(a, _consts[14]))
	if fk != i {
		goto bP
	}
	fl = 0
	*(*int32)(unsafe.Add(a, _consts[15])) = fl
bP:
	fm = *(*int32)(unsafe.Add(a, _consts[16]))
	if fm != i {
		goto bQ
	}
	fn = 0
	*(*int32)(unsafe.Add(a, _consts[17])) = fn
bQ:
	fo = *(*int32)(unsafe.Add(a, _consts[18]))
	if fo != i {
		goto bR
	}
	fp = 0
	*(*int32)(unsafe.Add(a, _consts[19])) = fp
bR:
	fq = *(*int32)(unsafe.Add(a, _consts[20]))
	if fq != i {
		goto bS
	}
	fr = 0
	*(*int32)(unsafe.Add(a, _consts[21])) = fr
bS:
	fs = *(*int32)(unsafe.Add(a, _consts[22]))
	if fs != i {
		goto bT
	}
	ft = 0
	*(*int32)(unsafe.Add(a, _consts[23])) = ft
bT:
	fu = *(*int32)(unsafe.Add(a, _consts[24]))
	if fu != i {
		goto W
	}
	fv = 0
	*(*int32)(unsafe.Add(a, _consts[25])) = fv
W:
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = B
	*(*float64)(unsafe.Add(a, uint32(b)+3216)) = at
	n = B
	s = at
	t = base.F64_add(r, float64(1))
	goto e
bJ:
	if al == 0 {
		n = l
		s = q
		t = r
		goto e
	}
	j9 = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = j9
	ka = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = ka
	e8 = Fn3680(m, b+624)
	a = m.M
	if e8 == 0 {
		n = l
		s = q
		t = r
		goto e
	}
	goto T
U:
	ke = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = ke
	kf = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = kf
	Fn3806(m, b+3024, b+592, 99472, 1644848)
	a = m.M
	fa = m.ExcPending
	if fa != 0 {
		goto a
	}
	cg = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = cg
	kg = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = kg
	az = base.I32_wrap_i64(cg)
	switch az {
	case 0:
		goto bU
	case 1:
		goto bV
	case 2:
		goto bW
	case 3, 4, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66:
		goto bX
	case 5:
		goto bY
	case 6:
		goto bZ
	case 33:
		goto b0
	case 67:
		goto X
	default:
	}
	if az == 195 {
		goto X
	}
bX:
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = 4673071752606121984
d:
	ch = 4687038573935853568
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = ch
	ci = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = ci
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = ch
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ci
	kl = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = kl
	km = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = km
	Fn1709(m, b+3024, b+560, b+544)
	a = m.M
	cj = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = cj
	kn = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = kn
	T = base.I32_wrap_i64(cj)
	if T < 6 {
		goto v
	}
	lv = *(*float64)(unsafe.Add(a, uint32(b)+3184))
	if base.B2i32(T == 7)&base.B2i32(base.I32_trunc_sat_f64_u(lv) == 0) != 0 {
		goto v
	}
	if T|128 == 195 {
		goto v
	}
	ck = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = ck
	cl = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = cl
	ko = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = ko
	kp = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = kp
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = ck
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = cl
	Fn1765(m, b+3024, b+528, b+512)
	a = m.M
	fb = m.ExcPending
	if fb != 0 {
		goto a
	}
	kq = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = kq
	kr = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = kr
	goto bK
X:
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = 4658498825491578880
	goto d
b0:
	kh = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = kh
	ki = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ki
	Fn1896(m, b+3024, b+576)
	a = m.M
	kj = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = kj
	kk = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = kk
	goto d
bY:
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = 4680518744861048832
	goto d
bZ:
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = 4673067354559610880
	goto d
bU:
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = 4647925921678884864
	goto d
bW:
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = 4680517645349421056
	goto d
bV:
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = 4641803840935428096
	goto d
w:
	kB = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = kB
	kC = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = kC
	goto bL
x:
	kM = *(*int64)(unsafe.Add(a, uint32(b)+3312))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = kM
	kN = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = kN
	kO = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = kO
	kP = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = kP
	Fn1593(m, b+3024, b+400, b+384)
	a = m.M
	ff = m.ExcPending
	if ff != 0 {
		goto a
	}
	kQ = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = kQ
	kR = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = kR
	goto V
bM:
	if l != 1 {
		goto x
	}
	if am != 1 {
		goto x
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = 1
	lx = *(*float64)(unsafe.Add(a, uint32(b)+3120))
	*(*float64)(unsafe.Add(a, uint32(b)+3104)) = base.F64_add(q, lx)
	goto V
aJ:
	cQ = float64(1)
	goto aK
aM:
	cv = 4684405793343143936
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = cv
	cw = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = cw
	k1 = *(*int64)(unsafe.Add(a, uint32(b)+3312))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = k1
	k2 = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = k2
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cv
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cw
	Fn1593(m, b+3024, b+112, b+96)
	a = m.M
	fz = m.ExcPending
	if fz != 0 {
		goto a
	}
	k3 = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = k3
	k4 = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = k4
	goto aN
n:
	k8 = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = k8
	k9 = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = k9
	goto aV
}
func Fn2055(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	a := m.M
	var ga, k, gb, co, nq, nr, cp, gc, bo, gd, cq, ns, nt, ge, gf, gg int64
	var gh, gi, gj, gk, gl, cr, nu, nv, gm, gn, gp, bp, nw, nx, dK, ny int64
	var nz, gq, cs, bq, dL, gr, gs, gt, l, gu int64
	var nA, b, dM, gv, gw, br, dN, dO, gx, gy, t, v, gz, X, gA, Y int32
	var s, Z, D, dP, bs, d, c, f, g, e, i, j, u, ct, nB, nC int32
	var gB, gC, gD, nD, gE, cu, nE, nF, gF, gG, cv, gH, nG, gI, nH, nI int32
	var bt, bu, ah, gJ, gK, ar, nJ, gL, gM, cw, dQ, nK, gN, gO, P, dR int32
	var cx, dS, nL, gP, dT, dU, nM, gQ, cy, gR, nN, gS, cz, nO, gT, A int32
	var gU, dV, aS, nP, nQ, gV, gW, cA, nR, dW, gX, cB, nS, nT, gY, gZ int32
	var dX, nU, nV, g0, aT, nW, nX, g1, g2, I, cC, g3, g4, g5, g6, g7 int32
	var J, E, g8, dY, dZ, d0, d1, g9, nY, nZ, d2, d3, ha, n0, hb, n1 int32
	var hc, hd, he, hf, hg, hh, hi, hj, n2, n3, hk, hl, hm, cD, n4, n5 int32
	var n6, hn, n7, ho, hp, n8, hq, d4, hr, d5, n9, hs, as, oa, ht, cE int32
	var d6, aU, ob, oc, od, oe, of, og, oh, bv, hu, d7, hv, oi, hw, hx int32
	var hy, hz, hA, oj, ok, ol, om, on, hB, d8, oo, hC, d9, hD, ea, op int32
	var hE, at, oq, hF, cF, eb, aV, or, os, ot, ou, ov, ow, ox, bw, hG int32
	var ec, hH, oy, hI, hJ, hK, hL, hM, oz, hN, oA, oB, hO, hP, hQ, cG int32
	var oC, oD, cH, ed, hR, oE, hS, oF, hT, ee, hU, ef, oG, hV, au, oH int32
	var hW, cI, eg, aW, oI, oJ, oK, oL, oM, oN, oO, bx, hX, eh, hY, oP int32
	var hZ, h0, h1, h2, h3, oQ, ei, oR, oS, h4, oT, oU, h5, h6, h7, by int32
	var ej, oV, h8, ek, h9, el, oW, ia, av, oX, ib, cJ, em, aX, oY, oZ int32
	var o0, o1, o2, o3, o4, bz, ic, en, id, o5, ie, ig, ih, ii, ij, o6 int32
	var ik, o7, o8, il, im, in, cK, io, ip, iq, ir, o9, is, eo, it, ep int32
	var pa, iu, aw, pb, iv, cL, eq, aY, pc, pd, pe, pf, pg, ph, pi, bA int32
	var iw, er, ix, pj, iy, iz, iA, iB, iC, iD, pk, iE, es, iF, et, pl int32
	var iG, ax, pm, iH, cM, eu, aZ, pn, po, pp, pq, pr, ps, pt, bB, iI int32
	var ev, iJ, pu, iK, iL, iM, iN, iO, pv, cN, iP, bC, a0, cO, iQ, pw int32
	var iR, px, iS, ew, iT, ex, py, iU, ay, pz, iV, cP, ey, a1, pA, pB int32
	var pC, pD, pE, pF, pG, bD, iW, ez, iX, pH, iY, iZ, i0, i1, pI, bE int32
	var eA, pJ, i2, pK, i3, eB, i4, eC, pL, i5, az, pM, i6, cQ, eD, a2 int32
	var pN, pO, pP, pQ, pR, pS, pT, bF, i7, eE, i8, pU, i9, ja, jb, jc int32
	var pV, eF, jd, je, pW, pX, bG, bH, ai, jf, jg, eG, jh, ji, cR, jj int32
	var jk, pY, cS, jl, eH, jm, jn, jo, cT, cU, jp, pZ, jq, bI, jr, eI int32
	var aA, bJ, bK, bL, p0, p1, js, jt, K, cV, ju, jv, jw, jx, jy, L int32
	var aj, eJ, eK, eL, jz, p2, p3, eM, eN, p4, jA, a3, bM, bN, eO, bO int32
	var p5, bP, bQ, ak, jB, cW, eP, jC, jD, aB, eQ, eR, p6, jE, a4, jF int32
	var p7, jG, cX, p8, jH, aC, jI, eS, bR, bS, a5, eT, p9, qa, jJ, jK int32
	var al, cY, jL, cZ, jM, jN, eU, qb, jO, jP, bT, a6, jQ, bU, c0, eV int32
	var jR, jS, jT, qc, qd, jU, jV, eW, eX, jW, qe, qf, jX, jY, eY, jZ int32
	var c1, eZ, j0, e0, j1, j2, qg, qh, j3, qi, qj, j4, j5, Q, j6, j7 int32
	var j8, j9, ka, kb, kc, kd, ke, kf, qk, ql, kg, kh, R, ki, kj, kk int32
	var kl, km, kn, ko, kp, kq, kr, qm, ks, qn, qo, a7, qp, kt, qq, qr int32
	var ku, kv, kw, e1, e2, a8, kx, ky, qs, e3, qt, c2, c3, kz, kA, kB int32
	var kC, e4, c4, kD, kE, kF, qu, qv, kG, c5, kH, kI, kJ, e5, kK, kL int32
	var qw, kM, qx, qy, qz, qA, qB, kN, qC, qD, kO, kP, kQ, bV, kR, qE int32
	var e6, aD, kS, c6, bW, a9, kT, kU, ba, bb, kV, qF, qG, kW, kX, aE int32
	var qH, qI, kY, kZ, aF, e7, k0, k1, k2, x, bX, k3, k4, y, bY, qJ int32
	var e8, qK, k5, qL, k6, k7, k8, k9, la, lb, lc, ld, qM, le, e9, fa int32
	var lf, fb, fc, qN, c7, fd, qO, qP, lg, lh, c8, li, fe, qQ, ff, qR int32
	var qS, bZ, qT, fg, qU, lj, qV, lk, ll, lm, ln, lo, lp, lq, lr, qW int32
	var ls, fh, fi, lt, fj, fk, qX, c9, fl, qY, qZ, lu, lv, da, lw, fm int32
	var q0, fn, q1, q2, b0, lx, ly, lz, lA, db, dc, dd, de, fo, lB, fp int32
	var lC, q3, q4, lD, lE, lF, b1, am, an, ao, df, fq, lG, lH, q5, q6 int32
	var lI, lJ, lK, b2, dg, lL, lM, fr, fs, dh, lN, di, ap, aa, bc, q7 int32
	var q8, lO, lP, b3, q9, ra, b4, b5, ft, lQ, ab, ac, ad, fu, dj, lR int32
	var lS, rb, rc, lT, lU, lV, b6, h, q, p, r, bd, be, bf, aq, lW int32
	var lX, lY, w, dk, fv, lZ, dl, l9, ma, mb, fw, dm, mc, md, me, rd int32
	var re, fx, bg, ae, fy, mf, fz, b7, mg, rf, rg, bh, dn, fA, fB, rh int32
	var fC, bi, ri, mh, b8, do, rj, fD, S, fE, mi, dp, mj, mk, ml, fF int32
	var dq, mm, mn, fG, fH, F, fI, rk, mo, rl, mp, mq, rm, mr, rn, aG int32
	var fJ, ms, dr, mt, mu, mv, fK, ds, mw, mx, my, ro, fL, bj, rp, rq int32
	var rr, fM, mz, dt, mA, mB, mC, fN, du, mD, mE, mF, rs, rt, fO, mG int32
	var dv, mH, mI, mJ, fP, dw, mK, mL, dx, mM, mN, mO, ru, mP, fQ, mQ int32
	var fR, rv, mR, aH, rw, mS, dy, fS, bk, rx, ry, rz, rA, rB, rC, rD int32
	var b9, mT, fT, mU, rE, mV, mW, mX, mY, mZ, rF, rG, dz int32
	var dA, rH, n, rI, T, rJ, N, aI, dB, bl, rK, rL, rM, B, rN, fU float64
	var fV, dC, ca, rO, U, rP, O, rQ, dD, bm, rR, cb, m0, rS, cc, m1 float64
	var rT, rU, cd, m2, rV, rW, ce, m3, rX, rY, cf, m4, rZ, cg, m5, r0 float64
	var ch, m6, r1, ci, m7, r2, aJ, dE, bn, m8, fW, C, fX, r3, r4, V float64
	var m9, r5, G, r6, H, na, r7, aK, fY, fZ, f0, nb, f1, aL, aM, f2 float64
	var cj, r8, aN, f3, f4, f5, nc, f6, aO, aP, f7, ck, cl, r9, dF, sa float64
	var sb, nd, af, ne, sc, sd, aQ, aR, se, nf, ng, sf, nh, sg, ni, nj float64
	var sh, nk, dG, cm, f8, si, nl, dH, ag, f9, sj, nm, dI, sk, sl, z float64
	var W, dJ, sm, o, nn, sn, so, sp, sq, no, sr, ss, st, cn, np, su float64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = nH, nJ, nK, oi, oy, oP, o5, pj, pu, pH, pU, pW, pY, p5, qb, qt
	_, _, _, _, _, _, _ = qK, qL, qN, qU, qV, qX, rE
	ga = 0
	nA = m.G0
	b = nA - 224
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ga
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ga
	dM = l5 & 144
	if dM != 0 {
		goto a4
	}
	dA = float64(1)
a5:
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = dA
	rH = *(*float64)(unsafe.Add(a, _consts[54]))
	gv = base.I32_trunc_sat_f64_u(rH)
	gw = 2147483647
	if uint32(gv) < uint32(gw) {
		goto a6
	}
	br = gw
a7:
	dN = l6 << 3
	dO = br + dN
	gx = l7 << 2
	gy = dO + gx
	t = *(*int32)(unsafe.Add(a, _consts[1]))
	if l6 < 1 {
		goto K
	}
	if dN == 0 {
		goto K
	}
	base.MemoryFill(m, t+br, int32(255), dN)
K:
	v = base.I32_trunc_sat_f64_s(dA)
	gz = t + l0
	X = t + br
	gA = 6
	Y = t + dO
	s = t + l1
	Z = s + 4
	D = t + gy
	dP = D + gx
	bs = 0
	d = bs
	c = l8
	n = dA
	k = 1
	f = bs
	g = bs
	e = bs
	i = bs
a:
	j = gz + f
	u = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if 8 < uint32(u) {
		goto a8
	}
	switch u + -1 {
	case 0:
		goto a9
	default:
	case 3:
		goto ba
	}
	if uint32(u) < 7 {
		goto bb
	}
	nH = base.B2i32(u != 7)
	if u != 7 {
		aI = float64(0)
		goto bc
	}
	nI = int32(*(*uint16)(unsafe.Add(a, uint32(j)+6)))
	aI = base.F64_convert_i32_u(nI)
bc:
	bt = int32(*(*uint16)(unsafe.Add(a, uint32(j)+4)))
	bu = int32(*(*uint16)(unsafe.Add(a, uint32(j)+2)))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	if base.F64_gt(aI, float64(-2.147483649e+09)) == 0 {
		goto L
	}
	if base.F64_lt(aI, float64(2.147483648e+09)) == 0 {
		goto L
	}
	ar = base.I32_trunc_sat_f64_s(aI)
bd:
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = base.F64_convert_i32_s(f)
	nJ = base.B2i32(u == 7)
	if u == 7 {
		goto be
	}
	dB = float64(38)
bf:
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = dB
	co = 1
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = co
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = co
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = co
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = co
	nq = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = nq
	nr = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b))) = nr
	Fn3798(m, b+208, b+16, b)
	a = m.M
	bl = *(*float64)(unsafe.Add(a, uint32(b)+208))
	if base.F64_gt(bl, float64(-2.147483649e+09)) == 0 {
		goto M
	}
	if base.F64_lt(bl, float64(2.147483648e+09)) == 0 {
		goto M
	}
	cw = base.I32_trunc_sat_f64_s(bl)
bg:
	dQ = l0 + gA + f
	nK = base.B2i32(bt == 65535)
	if ah != 0 {
		goto N
	}
	if u != 7 {
		goto O
	}
	rK = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.F64_eq(rK, float64(0)) != 0 {
		goto O
	}
	if ar&-1024 == 55296 {
		goto N
	}
O:
	gN = c + bt
	if gN < l2 {
		goto bh
	}
	gO = l2
bi:
	if bt == 65535 {
		goto bj
	}
	P = gO
bk:
	rL = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.F64_eq(rL, float64(0)) != 0 {
		goto bl
	}
	if u == 7 {
		goto bm
	}
	if P <= c {
		A = c
		goto c
	}
	dR = Z + c<<1
	cx = c
bn:
	dS = int32(*(*uint16)(unsafe.Add(a, uint32(dR))))
	if 255 < uint32(dS) {
		A = cx
		goto c
	}
	nL = int32(*(*uint8)(unsafe.Add(a, uint32(t+dQ+int32(uint32(dS)>>3)))))
	if int32(uint32(nL)>>(uint(dS&7)%32))&1 == 0 {
		A = cx
		goto c
	}
	gP = cx + 1
	if P != gP {
		dR = dR + 2
		cx = gP
		goto bn
	}
v:
	A = P
c:
	gU = A - c
	if gU < bu {
		goto bo
	}
	dV = c + bu
bp:
	ab = gU
	ac = A
	W = base.F64_convert_i32_s(dV)
	ad = dV
e:
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = W
	fu = ab
	dj = ac
	dJ = W
	lR = ad
bq:
	if bu <= fu {
		goto br
	}
	h = d
	o = dJ
	l = 1
	q = g
	p = e
	r = i
b:
	if p != 0 {
		goto bs
	}
	dz = -1
w:
	m.G0 = b + 224
	return dz
a4:
	dA = float64(0)
	goto a5
a6:
	br = gv
	goto a7
bt:
	dz = -1
	goto w
N:
	if bt == 65535 {
		goto bu
	}
	dg = bt
bv:
	if dg != 0 {
		goto bw
	}
	fu = 0
	dj = c
	dJ = dB
	lR = c
	goto bq
a8:
	if 19 < uint32(u) {
		goto bx
	}
	switch u + -11 {
	case 0:
		goto by
	case 1:
		goto bz
	case 2:
		goto bA
	case 3:
		goto bB
	case 4:
		goto bC
	case 5:
		goto bD
	case 6:
		goto bE
	case 7:
		goto bF
	case 8:
		goto bG
	default:
	}
	if 10 < base.I32_extend8_s(u) {
		h = d
		o = n
		l = k
		q = g
		p = e
		r = i
		goto b
	}
	pW = base.B2i32(u != 9)
	if u != 9 {
		aJ = float64(0)
		goto bH
	}
	pX = int32(*(*uint16)(unsafe.Add(a, uint32(j)+6)))
	aJ = base.F64_convert_i32_u(pX)
bH:
	bG = int32(*(*uint16)(unsafe.Add(a, uint32(j)+4)))
	bH = int32(*(*uint16)(unsafe.Add(a, uint32(j)+2)))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	if base.F64_gt(aJ, float64(-2.147483649e+09)) == 0 {
		goto P
	}
	if base.F64_lt(aJ, float64(2.147483648e+09)) == 0 {
		goto P
	}
	eG = base.I32_trunc_sat_f64_s(aJ)
bI:
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = base.F64_convert_i32_s(f)
	if u == 9 {
		goto bJ
	}
	dE = float64(6)
bK:
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = dE
	cr = 1
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cr
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cr
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cr
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cr
	nu = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = nu
	nv = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = nv
	Fn3798(m, b+208, b+80, b+64)
	a = m.M
	bn = *(*float64)(unsafe.Add(a, uint32(b)+208))
	if base.F64_gt(bn, float64(-2.147483649e+09)) == 0 {
		goto Q
	}
	if base.F64_lt(bn, float64(2.147483648e+09)) == 0 {
		goto Q
	}
	cR = base.I32_trunc_sat_f64_s(bn)
bL:
	jj = f + l0
	jk = jj + 8
	pY = base.B2i32(bG == 65535)
	m8 = *(*float64)(unsafe.Add(a, uint32(l3)))
	fW = *(*float64)(unsafe.Add(a, uint32(l4)))
	if ai != 0 {
		goto R
	}
	if base.F64_ne(fW, float64(0)) != 0 {
		goto R
	}
	if base.F64_eq(m8, float64(0)) != 0 {
		goto bM
	}
R:
	if bG == 65535 {
		goto bN
	}
	cS = bG
bO:
	if cS != 0 {
		goto bP
	}
	df = c
	f9 = dE
	fq = 0
	lG = c
bQ:
	if bH <= fq {
		goto bR
	}
	h = d
	o = f9
	l = 1
	q = g
	p = e
	r = i
	goto b
ba:
	cu = c - g
	if cu < 0 {
		h = d
		o = n
		l = k
		q = g
		p = e
		r = i
		goto b
	}
	if l2 <= cu {
		h = d
		o = n
		l = k
		q = g
		p = e
		r = i
		goto b
	}
	rJ = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.F64_eq(rJ, float64(0)) != 0 {
		goto bS
	}
	nE = int32(*(*uint16)(unsafe.Add(a, uint32(s+cu<<1)+4)))
	N = base.F64_convert_i32_u(nE)
bT:
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = N
	if base.F64_gt(N, float64(-2.147483649e+09)) == 0 {
		goto S
	}
	if base.F64_lt(N, float64(2.147483648e+09)) == 0 {
		goto S
	}
	cv = base.I32_trunc_sat_f64_s(N)
bU:
	gb = 1
	if 255 < cv {
		h = d
		o = N
		l = gb
		q = g
		p = e
		r = i
		goto b
	}
	gH = 1
	nG = int32(*(*uint8)(unsafe.Add(a, uint32(j+cv>>3+gH))))
	if int32(uint32(nG)>>(uint(cv&7)%32))&gH == 0 {
		h = d
		o = N
		l = gb
		q = g
		p = e
		r = i
		goto b
	}
	if g != 0 {
		goto bV
	}
	gI = 1
bW:
	c = gI + c
	n = N
	k = 1
	f = f + 33
	goto a
a9:
	ct = c - g
	if ct < 0 {
		h = d
		o = n
		l = k
		q = g
		p = e
		r = i
		goto b
	}
	if l2 <= ct {
		h = d
		o = n
		l = k
		q = g
		p = e
		r = i
		goto b
	}
	rI = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.F64_eq(rI, float64(0)) != 0 {
		goto bX
	}
	nB = int32(*(*uint16)(unsafe.Add(a, uint32(s+ct<<1)+4)))
	T = base.F64_convert_i32_u(nB)
bY:
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = T
	if base.F64_gt(T, float64(-2.147483649e+09)) == 0 {
		goto T
	}
	if base.F64_lt(T, float64(2.147483648e+09)) == 0 {
		goto T
	}
	gD = base.I32_trunc_sat_f64_s(T)
bZ:
	nD = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	if gD == nD {
		goto b0
	}
	h = d
	o = T
	l = 1
	q = g
	p = e
	r = i
	goto b
bX:
	nC = int32(*(*uint8)(unsafe.Add(a, uint32(s+ct)+4)))
	T = base.F64_convert_i32_u(nC)
	goto bY
T:
	if base.F64_lt(T, float64(0)) != 0 {
		goto b1
	}
	gB = 2147483647
b2:
	if base.F64_ne(T, T) != 0 {
		goto b3
	}
	gC = gB
b4:
	gD = gC
	goto bZ
b1:
	gB = -2147483648
	goto b2
b3:
	gC = 0
	goto b4
b0:
	if g != 0 {
		goto b5
	}
	gE = 1
b6:
	c = gE + c
	n = T
	k = 1
	f = f + 2
	goto a
b5:
	gE = -1
	goto b6
bS:
	nF = int32(*(*uint8)(unsafe.Add(a, uint32(s+cu)+4)))
	N = base.F64_convert_i32_u(nF)
	goto bT
S:
	if base.F64_lt(N, float64(0)) != 0 {
		goto b7
	}
	gF = 2147483647
b8:
	if base.F64_ne(N, N) != 0 {
		goto b9
	}
	gG = gF
ca:
	cv = gG
	goto bU
b7:
	gF = -2147483648
	goto b8
b9:
	gG = 0
	goto ca
bV:
	gI = -1
	goto bW
bb:
	switch u + -2 {
	case 0:
		goto cb
	case 1:
		goto cc
	default:
	}
	if 1 < uint32((u+-5)&255) {
		goto cd
	}
	aT = c - g
	if aT < 0 {
		h = d
		o = n
		l = k
		q = g
		p = e
		r = i
		goto b
	}
	if l2 <= aT {
		h = d
		o = n
		l = k
		q = g
		p = e
		r = i
		goto b
	}
	rP = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.F64_eq(rP, float64(0)) != 0 {
		goto ce
	}
	nW = int32(*(*uint16)(unsafe.Add(a, uint32(s+aT<<1)+4)))
	O = base.F64_convert_i32_u(nW)
cf:
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = O
	if base.F64_gt(O, float64(-2.147483649e+09)) == 0 {
		goto U
	}
	if base.F64_lt(O, float64(2.147483648e+09)) == 0 {
		goto U
	}
	I = base.I32_trunc_sat_f64_s(O)
cg:
	cC = 1
	rQ = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.F64_eq(rQ, float64(0)) != 0 {
		J = I
		E = cC
		goto g
	}
	if g != 0 {
		goto x
	}
	if uint32(I+-56320) < 4294966272 {
		goto x
	}
	if l2 <= aT+1 {
		goto x
	}
	g3 = 1
	g4 = int32(*(*uint16)(unsafe.Add(a, uint32(s+c<<(uint(g3)%32)+6))))
	if g4&64512 != 56320 {
		J = I
		E = g3
		goto g
	}
	g7 = I<<10 + g4 + -56613888
ch:
	J = g7
	E = 2
g:
	if u == 5 {
		goto ci
	}
	if g != 0 {
		goto cj
	}
	g8 = E
ck:
	hf = g8
	dD = float64(1)
cl:
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = dD
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = base.F64_convert_i32_s(f)
	cq = 1
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cq
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cq
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cq
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cq
	ns = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ns
	nt = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = nt
	hg = hf + c
	Fn3798(m, b+208, b+48, b+32)
	a = m.M
	bm = *(*float64)(unsafe.Add(a, uint32(b)+208))
	if base.F64_gt(bm, float64(-2.147483649e+09)) == 0 {
		goto V
	}
	if base.F64_lt(bm, float64(2.147483648e+09)) == 0 {
		goto V
	}
	c = hg
	n = dD
	k = 1
	f = base.I32_trunc_sat_f64_s(bm)
	goto a
L:
	if base.F64_lt(aI, float64(0)) != 0 {
		goto cm
	}
	gJ = 2147483647
cn:
	if base.F64_ne(aI, aI) != 0 {
		goto co
	}
	gK = gJ
cp:
	ar = gK
	goto bd
cm:
	gJ = -2147483648
	goto cn
co:
	gK = 0
	goto cp
be:
	dB = float64(8)
	goto bf
M:
	if base.F64_lt(bl, float64(0)) != 0 {
		goto cq
	}
	gL = 2147483647
cr:
	if base.F64_ne(bl, bl) != 0 {
		goto cs
	}
	gM = gL
ct:
	cw = gM
	goto bg
cq:
	gL = -2147483648
	goto cr
cs:
	gM = 0
	goto ct
bh:
	gO = gN
	goto bi
bj:
	P = l2
	goto bk
bl:
	if u == 7 {
		goto cu
	}
	if P <= c {
		A = c
		goto c
	}
	cy = c
cv:
	gR = int32(*(*uint8)(unsafe.Add(a, uint32(Z+cy))))
	nN = int32(*(*uint8)(unsafe.Add(a, uint32(t+dQ+int32(uint32(gR)>>3)))))
	if int32(uint32(nN)>>(uint(gR&7)%32))&1 == 0 {
		A = cy
		goto c
	}
	gS = cy + 1
	if P != gS {
		cy = gS
		goto cv
	}
	goto v
bm:
	if P <= c {
		A = c
		goto c
	}
	dT = Z + c<<1
	dU = c
cw:
	nM = int32(*(*uint16)(unsafe.Add(a, uint32(dT))))
	if ar != nM {
		A = dU
		goto c
	}
	gQ = dU + 1
	if P != gQ {
		dT = dT + 2
		dU = gQ
		goto cw
	}
	goto v
cu:
	if 255 < ar {
		A = c
		goto c
	}
	if P <= c {
		A = c
		goto c
	}
	cz = c
cx:
	nO = int32(*(*uint8)(unsafe.Add(a, uint32(Z+cz))))
	if ar != nO {
		A = cz
		goto c
	}
	gT = cz + 1
	if P != gT {
		cz = gT
		goto cx
	}
	goto v
bo:
	dV = A
	goto bp
cc:
	cB = c - g
	if cB < 0 {
		h = d
		o = n
		l = k
		q = g
		p = e
		r = i
		goto b
	}
	if l2 <= cB {
		h = d
		o = n
		l = k
		q = g
		p = e
		r = i
		goto b
	}
	rO = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.F64_eq(rO, float64(0)) != 0 {
		goto cy
	}
	nS = int32(*(*uint16)(unsafe.Add(a, uint32(s+cB<<1)+4)))
	U = base.F64_convert_i32_u(nS)
cz:
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = U
	if base.F64_gt(U, float64(-2.147483649e+09)) == 0 {
		goto W
	}
	if base.F64_lt(U, float64(2.147483648e+09)) == 0 {
		goto W
	}
	dX = base.I32_trunc_sat_f64_s(U)
cA:
	nU = int32(*(*uint16)(unsafe.Add(a, uint32(j)+1)))
	if dX == nU {
		goto X
	}
	nV = int32(*(*uint16)(unsafe.Add(a, uint32(j)+3)))
	if dX == nV {
		goto X
	}
	h = d
	o = U
	l = 1
	q = g
	p = e
	r = i
	goto b
cb:
	aS = c - g
	if aS < 0 {
		h = d
		o = n
		l = k
		q = g
		p = e
		r = i
		goto b
	}
	if l2 <= aS {
		h = d
		o = n
		l = k
		q = g
		p = e
		r = i
		goto b
	}
	rM = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.F64_eq(rM, float64(0)) != 0 {
		goto cB
	}
	nP = int32(*(*uint16)(unsafe.Add(a, uint32(s+aS<<1)+4)))
	B = base.F64_convert_i32_u(nP)
cC:
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = B
	if base.F64_gt(B, float64(-2.147483649e+09)) == 0 {
		goto Y
	}
	if base.F64_lt(B, float64(2.147483648e+09)) == 0 {
		goto Y
	}
	cA = base.I32_trunc_sat_f64_s(B)
cD:
	nR = int32(*(*uint16)(unsafe.Add(a, uint32(j)+1)))
	if cA == nR {
		goto cE
	}
	h = d
	o = B
	l = 1
	q = g
	p = e
	r = i
	goto b
cB:
	nQ = int32(*(*uint8)(unsafe.Add(a, uint32(s+aS)+4)))
	B = base.F64_convert_i32_u(nQ)
	goto cC
Y:
	if base.F64_lt(B, float64(0)) != 0 {
		goto cF
	}
	gV = 2147483647
cG:
	if base.F64_ne(B, B) != 0 {
		goto cH
	}
	gW = gV
cI:
	cA = gW
	goto cD
cF:
	gV = -2147483648
	goto cG
cH:
	gW = 0
	goto cI
cE:
	cp = 1
	if uint32(cA) < 55296 {
		ca = B
		bo = cp
		goto k
	}
	rN = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.F64_eq(rN, float64(0)) != 0 {
		ca = B
		bo = cp
		goto k
	}
	if 56319 < uint32(cA) {
		ca = B
		bo = cp
		goto k
	}
	if l2 <= aS+1 {
		ca = B
		bo = cp
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 2
	dW = int32(*(*uint16)(unsafe.Add(a, uint32(s+aS<<1+6))))
	if 56319 < uint32(dW) {
		goto cJ
	}
	fU = float64(0)
cK:
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = fU
	if uint32(dW) < 56320 {
		dC = fU
		goto cL
	}
	if uint32(dW) < 57344 {
		goto cM
	}
	fV = float64(0)
cN:
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = fV
	dC = fV
cL:
	gc = 2
	if base.F64_ne(dC, float64(0)) != 0 {
		h = d
		o = dC
		l = gc
		q = g
		p = e
		r = i
		goto b
	}
	ca = dC
	bo = gc
k:
	if g != 0 {
		goto cO
	}
	gX = 1
cP:
	c = gX + c
	n = ca
	k = bo
	f = f + 3
	goto a
cJ:
	fU = float64(1)
	goto cK
cM:
	fV = float64(1)
	goto cN
cO:
	gX = -1
	goto cP
cy:
	nT = int32(*(*uint8)(unsafe.Add(a, uint32(s+cB)+4)))
	U = base.F64_convert_i32_u(nT)
	goto cz
W:
	if base.F64_lt(U, float64(0)) != 0 {
		goto cQ
	}
	gY = 2147483647
cR:
	if base.F64_ne(U, U) != 0 {
		goto cS
	}
	gZ = gY
cT:
	dX = gZ
	goto cA
cQ:
	gY = -2147483648
	goto cR
cS:
	gZ = 0
	goto cT
X:
	if g != 0 {
		goto cU
	}
	g0 = 1
cV:
	c = g0 + c
	n = U
	k = 1
	f = f + 5
	goto a
cU:
	g0 = -1
	goto cV
cd:
	if u != 0 {
		h = d
		o = n
		l = k
		q = g
		p = e
		r = i
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[55])) = c
	dz = c
	goto w
ce:
	nX = int32(*(*uint8)(unsafe.Add(a, uint32(s+aT)+4)))
	O = base.F64_convert_i32_u(nX)
	goto cf
U:
	if base.F64_lt(O, float64(0)) != 0 {
		goto cW
	}
	g1 = 2147483647
cX:
	if base.F64_ne(O, O) != 0 {
		goto cY
	}
	g2 = g1
cZ:
	I = g2
	goto cg
cW:
	g1 = -2147483648
	goto cX
cY:
	g2 = 0
	goto cZ
x:
	if c == g {
		J = I
		E = cC
		goto g
	}
	if g == 0 {
		J = I
		E = cC
		goto g
	}
	if uint32(I+-57344) < 4294966272 {
		J = I
		E = cC
		goto g
	}
	g5 = 1
	g6 = int32(*(*uint16)(unsafe.Add(a, uint32(s+aT<<(uint(g5)%32)+2))))
	if g6&64512 != 55296 {
		J = I
		E = g5
		goto g
	}
	g7 = I + g6<<10 + -56613888
	goto ch
ci:
	if J < 256 {
		goto c0
	}
	gd = 1
	dY = int32(*(*uint16)(unsafe.Add(a, uint32(j)+1)))
	if dY == 0 {
		h = d
		o = O
		l = gd
		q = g
		p = e
		r = i
		goto b
	}
	dZ = dY + -1
	d0 = 0
c1:
	d1 = (dZ + d0) >> 1
	g9 = j + 35 + d1<<3
	nY = *(*int32)(unsafe.Add(a, uint32(g9)))
	if nY <= J {
		goto c2
	}
	d2 = d1 + -1
	d3 = d0
c3:
	if d3 <= d2 {
		dZ = d2
		d0 = d3
		goto c1
	}
	h = d
	o = O
	l = gd
	q = g
	p = e
	r = i
	goto b
cj:
	g8 = 0 - E
	goto ck
Z:
	hf = hd
	dD = base.F64_convert_i32_u(he<<3 + 35)
	goto cl
c4:
	if g != 0 {
		goto c5
	}
	hc = E
c6:
	hd = hc
	he = dY
	goto Z
c0:
	ha = 3
	n0 = int32(*(*uint8)(unsafe.Add(a, uint32(j+J>>(uint(ha)%32)+ha))))
	if int32(uint32(n0)>>(uint(J&7)%32))&1 != 0 {
		goto c7
	}
	h = d
	o = O
	l = 1
	q = g
	p = e
	r = i
	goto b
c2:
	nZ = *(*int32)(unsafe.Add(a, uint32(g9)+4))
	if J <= nZ {
		goto c4
	}
	d2 = dZ
	d3 = d1 + 1
	goto c3
c7:
	if g != 0 {
		goto c8
	}
	hb = E
c9:
	n1 = int32(*(*uint16)(unsafe.Add(a, uint32(j)+1)))
	hd = hb
	he = n1
	goto Z
c8:
	hb = 0 - E
	goto c9
c5:
	hc = 0 - E
	goto c6
V:
	if base.F64_lt(bm, float64(0)) != 0 {
		goto da
	}
	hh = 2147483647
db:
	if base.F64_ne(bm, bm) != 0 {
		goto dc
	}
	hi = hh
dd:
	c = hg
	n = dD
	k = 1
	f = hi
	goto a
da:
	hh = -2147483648
	goto db
dc:
	hi = 0
	goto dd
f:
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = ag
	df = am
	f9 = ag
	fq = an
	lG = ao
	goto bQ
aa:
	am = c
	ag = dE
	an = jl
	ao = c
	goto f
bx:
	if u != 32 {
		goto de
	}
	bO = int32(*(*uint16)(unsafe.Add(a, uint32(j)+4)))
	p5 = base.B2i32(bO == 65535)
	fX = *(*float64)(unsafe.Add(a, uint32(l4)))
	bP = int32(*(*uint16)(unsafe.Add(a, uint32(j)+6)))
	bQ = int32(*(*uint16)(unsafe.Add(a, uint32(j)+2)))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	if ak != 0 {
		goto df
	}
	if base.F64_eq(fX, float64(0)) != 0 {
		goto dg
	}
df:
	jB = 0
	if bO == 65535 {
		goto dh
	}
	cW = bO
di:
	if cW != 0 {
		goto dj
	}
	de = c
	f8 = n
	fo = jB
	dL = k
	lB = c
dk:
	if fo < bQ {
		h = d
		o = f8
		l = dL
		q = g
		p = e
		r = i
		goto b
	}
	fp = f + 8
	if fo <= bQ {
		c = de
		n = f8
		k = dL
		f = fp
		goto a
	}
	lC = e + 1
	q3 = *(*int32)(unsafe.Add(a, _consts[56]))
	if lC*20 <= q3 {
		goto dl
	}
	Fn1599(m, b+208, e)
	a = m.M
	q4 = m.ExcPending
	if q4 != 0 {
		goto d
	}
dl:
	si = *(*float64)(unsafe.Add(a, _consts[57]))
	lD = e*20 + base.I32_trunc_sat_f64_u(si)
	lE = 2147483647
	if uint32(lD) < uint32(lE) {
		goto dm
	}
	lF = lE
dn:
	b1 = t + lF
	*(*int32)(unsafe.Add(a, uint32(b1)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(b1)+12)) = de
	*(*int32)(unsafe.Add(a, uint32(b1)+8)) = lB
	*(*int32)(unsafe.Add(a, uint32(b1)+4)) = fp
	nl = float64(0)
	if base.F64_ne(fX, nl) != 0 {
		goto do
	}
	dH = nl
dp:
	*(*int32)(unsafe.Add(a, uint32(b1))) = ak + 1 | base.I32_wrap_i64(base.I64_trunc_sat_f64_s(dH))
	gr = 1
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = gr
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = dH
	c = de
	n = dH
	k = gr
	f = fp
	e = lC
	goto a
bG:
	cN = int32(*(*uint16)(unsafe.Add(a, uint32(j)+1)))
	iP = int32(*(*uint16)(unsafe.Add(a, uint32(j)+3)))
	if uint32(iP) <= uint32(cN) {
		je = d
		goto dq
	}
	bC = d
	a0 = X + cN<<3
	cO = cN << 1
	iQ = iP - cN
dr:
	pw = *(*int32)(unsafe.Add(a, uint32(a0)))
	if pw != -1 {
		goto ds
	}
	bE = bC
dt:
	eA = a0 + 4
	pJ = *(*int32)(unsafe.Add(a, uint32(eA)))
	if pJ != -1 {
		goto du
	}
	eF = bE
dv:
	jd = iQ + -1
	if jd != 0 {
		bC = eF
		a0 = a0 + 8
		cO = cO + 2
		iQ = jd
		goto dr
	}
	je = eF
dq:
	d = je
	f = f + 5
	goto a
bC:
	iC = int32(*(*uint16)(unsafe.Add(a, uint32(j)+1)))
	iD = d + 1
	pk = *(*int32)(unsafe.Add(a, _consts[58]))
	if iD<<3 <= pk {
		goto dw
	}
	iE = b + 208
	es = d << 3
	iF = es + 8
	et = *(*int32)(unsafe.Add(a, _consts[58]))
	if iF <= et {
		goto dx
	}
	if et != 0 {
		goto dy
	}
	cg = float64(4096)
dz:
	if base.F64_gt(cg, float64(-2.147483649e+09)) == 0 {
		goto ab
	}
	if base.F64_lt(cg, float64(2.147483648e+09)) == 0 {
		goto ab
	}
	iG = base.I32_trunc_sat_f64_s(cg)
dA:
	ax = iG
dB:
	if ax < iF {
		ax = ax << 1
		goto dB
	}
	if uint32(ax) < 8193 {
		goto dC
	}
	pm = Fn3696(m, ax, 0)
	a = m.M
	bB = pm
y:
	iI = 2147483647
	if uint32(bB) < uint32(iI) {
		goto dD
	}
	ev = iI
dE:
	m5 = *(*float64)(unsafe.Add(a, _consts[59]))
	if base.F64_eq(m5, float64(0)) != 0 {
		goto ac
	}
	if es == 0 {
		goto ac
	}
	iJ = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryCopy(m, iJ+ev, iJ+base.I32_trunc_sat_f64_u(m5), es)
ac:
	*(*int64)(unsafe.Add(a, _consts[60])) = 195
	pu = 0
	*(*float64)(unsafe.Add(a, _consts[59])) = base.F64_convert_i32_u(ev)
	*(*int32)(unsafe.Add(a, _consts[58])) = ax
dx:
	gj = 0
	*(*int64)(unsafe.Add(a, uint32(iE)+8)) = gj
	*(*int64)(unsafe.Add(a, uint32(iE))) = gj
dw:
	r0 = *(*float64)(unsafe.Add(a, _consts[59]))
	iK = d<<3 + base.I32_trunc_sat_f64_u(r0)
	iL = 2147483647
	if uint32(iK) < uint32(iL) {
		goto dF
	}
	iM = iL
dG:
	iN = t + iM
	*(*int32)(unsafe.Add(a, uint32(iN))) = iC | 65536
	iO = Y + iC<<2
	pv = *(*int32)(unsafe.Add(a, uint32(iO)))
	*(*int32)(unsafe.Add(a, uint32(iN)+4)) = pv
	*(*int32)(unsafe.Add(a, uint32(iO))) = 0
	d = iD
	f = f + 3
	goto a
bE:
	io = int32(*(*uint16)(unsafe.Add(a, uint32(j)+1)))
	ip = Y + io<<2
	iq = *(*int32)(unsafe.Add(a, uint32(ip)))
	ir = d + 1
	o9 = *(*int32)(unsafe.Add(a, _consts[58]))
	if ir<<3 <= o9 {
		goto dH
	}
	is = b + 208
	eo = d << 3
	it = eo + 8
	ep = *(*int32)(unsafe.Add(a, _consts[58]))
	if it <= ep {
		goto dI
	}
	if ep != 0 {
		goto dJ
	}
	cf = float64(4096)
dK:
	if base.F64_gt(cf, float64(-2.147483649e+09)) == 0 {
		goto ad
	}
	if base.F64_lt(cf, float64(2.147483648e+09)) == 0 {
		goto ad
	}
	iu = base.I32_trunc_sat_f64_s(cf)
dL:
	aw = iu
dM:
	if aw < it {
		aw = aw << 1
		goto dM
	}
	if uint32(aw) < 8193 {
		goto dN
	}
	pb = Fn3696(m, aw, 0)
	a = m.M
	bA = pb
z:
	iw = 2147483647
	if uint32(bA) < uint32(iw) {
		goto dO
	}
	er = iw
dP:
	m4 = *(*float64)(unsafe.Add(a, _consts[59]))
	if base.F64_eq(m4, float64(0)) != 0 {
		goto ae
	}
	if eo == 0 {
		goto ae
	}
	ix = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryCopy(m, ix+er, ix+base.I32_trunc_sat_f64_u(m4), eo)
ae:
	*(*int64)(unsafe.Add(a, _consts[60])) = 195
	pj = 0
	*(*float64)(unsafe.Add(a, _consts[59])) = base.F64_convert_i32_u(er)
	*(*int32)(unsafe.Add(a, _consts[58])) = aw
dI:
	gi = 0
	*(*int64)(unsafe.Add(a, uint32(is)+8)) = gi
	*(*int64)(unsafe.Add(a, uint32(is))) = gi
dH:
	rZ = *(*float64)(unsafe.Add(a, _consts[59]))
	iy = d<<3 + base.I32_trunc_sat_f64_u(rZ)
	iz = 2147483647
	if uint32(iy) < uint32(iz) {
		goto dQ
	}
	iA = iz
dR:
	iB = t + iA
	*(*int32)(unsafe.Add(a, uint32(iB)+4)) = iq
	*(*int32)(unsafe.Add(a, uint32(iB))) = io | 65536
	*(*int32)(unsafe.Add(a, uint32(ip))) = iq + 1
	d = ir
	f = f + 3
	goto a
bD:
	cH = int32(*(*uint16)(unsafe.Add(a, uint32(j)+1)))
	ed = cH << 2
	hR = *(*int32)(unsafe.Add(a, uint32(Y+ed)))
	oE = int32(*(*uint16)(unsafe.Add(a, uint32(j)+4)))
	if oE <= hR {
		goto dS
	}
	hS = d + 1
	oF = *(*int32)(unsafe.Add(a, _consts[58]))
	if hS<<3 <= oF {
		goto dT
	}
	hT = b + 208
	ee = d << 3
	hU = ee + 8
	ef = *(*int32)(unsafe.Add(a, _consts[58]))
	if hU <= ef {
		goto dU
	}
	if ef != 0 {
		goto dV
	}
	cd = float64(4096)
dW:
	if base.F64_gt(cd, float64(-2.147483649e+09)) == 0 {
		goto af
	}
	if base.F64_lt(cd, float64(2.147483648e+09)) == 0 {
		goto af
	}
	hV = base.I32_trunc_sat_f64_s(cd)
dX:
	au = hV
dY:
	if au < hU {
		au = au << 1
		goto dY
	}
	if uint32(au) < 8193 {
		goto dZ
	}
	oH = Fn3696(m, au, 0)
	a = m.M
	bx = oH
A:
	hX = 2147483647
	if uint32(bx) < uint32(hX) {
		goto d0
	}
	eh = hX
d1:
	m2 = *(*float64)(unsafe.Add(a, _consts[59]))
	if base.F64_eq(m2, float64(0)) != 0 {
		goto ag
	}
	if ee == 0 {
		goto ag
	}
	hY = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryCopy(m, hY+eh, hY+base.I32_trunc_sat_f64_u(m2), ee)
ag:
	*(*int64)(unsafe.Add(a, _consts[60])) = 195
	oP = 0
	*(*float64)(unsafe.Add(a, _consts[59])) = base.F64_convert_i32_u(eh)
	*(*int32)(unsafe.Add(a, _consts[58])) = au
dU:
	gg = 0
	*(*int64)(unsafe.Add(a, uint32(hT)+8)) = gg
	*(*int64)(unsafe.Add(a, uint32(hT))) = gg
dT:
	rV = *(*float64)(unsafe.Add(a, _consts[59]))
	hZ = d<<3 + base.I32_trunc_sat_f64_u(rV)
	h0 = 2147483647
	if uint32(hZ) < uint32(h0) {
		goto d2
	}
	h1 = h0
d3:
	h2 = t + h1
	*(*int32)(unsafe.Add(a, uint32(h2))) = cH | 131072
	h3 = D + ed
	oQ = *(*int32)(unsafe.Add(a, uint32(h3)))
	*(*int32)(unsafe.Add(a, uint32(h2)+4)) = oQ
	*(*int32)(unsafe.Add(a, uint32(h3))) = c
	d = hS
	f = f + 12
	goto a
bA:
	hB = int32(*(*uint16)(unsafe.Add(a, uint32(j)+1)))
	d8 = d + 1
	oo = *(*int32)(unsafe.Add(a, _consts[58]))
	if d8<<3 <= oo {
		goto d4
	}
	hC = b + 208
	d9 = d << 3
	hD = d9 + 8
	ea = *(*int32)(unsafe.Add(a, _consts[58]))
	if hD <= ea {
		goto d5
	}
	if ea != 0 {
		goto d6
	}
	cc = float64(4096)
d7:
	if base.F64_gt(cc, float64(-2.147483649e+09)) == 0 {
		goto ah
	}
	if base.F64_lt(cc, float64(2.147483648e+09)) == 0 {
		goto ah
	}
	hE = base.I32_trunc_sat_f64_s(cc)
d8:
	at = hE
d9:
	if at < hD {
		at = at << 1
		goto d9
	}
	if uint32(at) < 8193 {
		goto ea
	}
	oq = Fn3696(m, at, 0)
	a = m.M
	bw = oq
B:
	hG = 2147483647
	if uint32(bw) < uint32(hG) {
		goto eb
	}
	ec = hG
ec:
	m1 = *(*float64)(unsafe.Add(a, _consts[59]))
	if base.F64_eq(m1, float64(0)) != 0 {
		goto ai
	}
	if d9 == 0 {
		goto ai
	}
	hH = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryCopy(m, hH+ec, hH+base.I32_trunc_sat_f64_u(m1), d9)
ai:
	*(*int64)(unsafe.Add(a, _consts[60])) = 195
	oy = 0
	*(*float64)(unsafe.Add(a, _consts[59])) = base.F64_convert_i32_u(ec)
	*(*int32)(unsafe.Add(a, _consts[58])) = at
d5:
	gf = 0
	*(*int64)(unsafe.Add(a, uint32(hC)+8)) = gf
	*(*int64)(unsafe.Add(a, uint32(hC))) = gf
d4:
	rT = *(*float64)(unsafe.Add(a, _consts[59]))
	hI = d<<3 + base.I32_trunc_sat_f64_u(rT)
	hJ = 2147483647
	if uint32(hI) < uint32(hJ) {
		goto ed
	}
	hK = hJ
ee:
	hL = t + hK
	*(*int32)(unsafe.Add(a, uint32(hL))) = hB | 131072
	hM = D + hB<<2
	oz = *(*int32)(unsafe.Add(a, uint32(hM)))
	*(*int32)(unsafe.Add(a, uint32(hL)+4)) = oz
	*(*int32)(unsafe.Add(a, uint32(hM))) = c
	hN = e + 1
	oA = *(*int32)(unsafe.Add(a, _consts[56]))
	if hN*20 <= oA {
		goto ef
	}
	Fn1599(m, b+208, e)
	a = m.M
	oB = m.ExcPending
	if oB != 0 {
		goto d
	}
ef:
	rU = *(*float64)(unsafe.Add(a, _consts[57]))
	hO = e*20 + base.I32_trunc_sat_f64_u(rU)
	hP = 2147483647
	if uint32(hO) < uint32(hP) {
		goto eg
	}
	hQ = hP
eh:
	cG = t + hQ
	*(*int32)(unsafe.Add(a, uint32(cG))) = 0
	oC = *(*int32)(unsafe.Add(a, uint32(j)+7))
	*(*int32)(unsafe.Add(a, uint32(cG)+4)) = oC
	*(*int32)(unsafe.Add(a, uint32(cG)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(cG)+16)) = d8
	oD = *(*int32)(unsafe.Add(a, uint32(j)+3))
	d = d8
	f = oD
	e = hN
	goto a
bB:
	ol = int32(*(*uint16)(unsafe.Add(a, uint32(j)+1)))
	om = *(*int32)(unsafe.Add(a, uint32(D+ol<<2)))
	if c == om {
		h = d
		o = n
		l = k
		q = g
		p = e
		r = i
		goto b
	}
	on = *(*int32)(unsafe.Add(a, uint32(j)+3))
	f = on
	goto a
bz:
	ok = *(*int32)(unsafe.Add(a, uint32(j)+1))
	f = ok
	goto a
bF:
	n6 = int32(*(*uint16)(unsafe.Add(a, uint32(j)+1)))
	hn = 1
	n7 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+3)))
	ho = n6<<(uint(hn)%32) + n7
	hp = d + hn
	n8 = *(*int32)(unsafe.Add(a, _consts[58]))
	if hp<<3 <= n8 {
		goto ei
	}
	hq = b + 208
	d4 = d << 3
	hr = d4 + 8
	d5 = *(*int32)(unsafe.Add(a, _consts[58]))
	if hr <= d5 {
		goto ej
	}
	if d5 != 0 {
		goto ek
	}
	cb = float64(4096)
el:
	if base.F64_gt(cb, float64(-2.147483649e+09)) == 0 {
		goto aj
	}
	if base.F64_lt(cb, float64(2.147483648e+09)) == 0 {
		goto aj
	}
	hs = base.I32_trunc_sat_f64_s(cb)
em:
	as = hs
en:
	if as < hr {
		as = as << 1
		goto en
	}
	if uint32(as) < 8193 {
		goto eo
	}
	oa = Fn3696(m, as, 0)
	a = m.M
	bv = oa
C:
	hu = 2147483647
	if uint32(bv) < uint32(hu) {
		goto ep
	}
	d7 = hu
eq:
	m0 = *(*float64)(unsafe.Add(a, _consts[59]))
	if base.F64_eq(m0, float64(0)) != 0 {
		goto ak
	}
	if d4 == 0 {
		goto ak
	}
	hv = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryCopy(m, hv+d7, hv+base.I32_trunc_sat_f64_u(m0), d4)
ak:
	*(*int64)(unsafe.Add(a, _consts[60])) = 195
	oi = 0
	*(*float64)(unsafe.Add(a, _consts[59])) = base.F64_convert_i32_u(d7)
	*(*int32)(unsafe.Add(a, _consts[58])) = as
ej:
	ge = 0
	*(*int64)(unsafe.Add(a, uint32(hq)+8)) = ge
	*(*int64)(unsafe.Add(a, uint32(hq))) = ge
ei:
	rS = *(*float64)(unsafe.Add(a, _consts[59]))
	hw = d<<3 + base.I32_trunc_sat_f64_u(rS)
	hx = 2147483647
	if uint32(hw) < uint32(hx) {
		goto er
	}
	hy = hx
es:
	hz = t + hy
	*(*int32)(unsafe.Add(a, uint32(hz))) = ho
	hA = X + ho<<2
	oj = *(*int32)(unsafe.Add(a, uint32(hA)))
	*(*int32)(unsafe.Add(a, uint32(hz)+4)) = oj
	*(*int32)(unsafe.Add(a, uint32(hA))) = c
	d = hp
	f = f + 4
	goto a
by:
	hj = e + 1
	n2 = *(*int32)(unsafe.Add(a, _consts[56]))
	if hj*20 <= n2 {
		goto et
	}
	Fn1599(m, b+208, e)
	a = m.M
	n3 = m.ExcPending
	if n3 != 0 {
		goto d
	}
et:
	rR = *(*float64)(unsafe.Add(a, _consts[57]))
	hk = e*20 + base.I32_trunc_sat_f64_u(rR)
	hl = 2147483647
	if uint32(hk) < uint32(hl) {
		goto eu
	}
	hm = hl
ev:
	cD = t + hm
	*(*int32)(unsafe.Add(a, uint32(cD))) = 0
	n4 = *(*int32)(unsafe.Add(a, uint32(j)+5))
	*(*int32)(unsafe.Add(a, uint32(cD)+4)) = n4
	*(*int32)(unsafe.Add(a, uint32(cD)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(cD)+16)) = d
	n5 = *(*int32)(unsafe.Add(a, uint32(j)+1))
	f = n5
	e = hj
	goto a
d:
	return 0
eu:
	hm = hk
	goto ev
aj:
	n9 = Fn3683(m, cb)
	a = m.M
	hs = n9
	goto em
ek:
	cb = base.F64_convert_i32_s(d5)
	goto el
eo:
	ht = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(as+7)>>3))+uint32(_consts[61]))))
	cE = int32(*(*uint16)(unsafe.Add(a, uint32(ht<<1)+uint32(_consts[62]))))
	d6 = ht * 12
	aU = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[63])))
	ob = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[64])))
	if uint32(ob) <= uint32(aU) {
		goto ew
	}
	*(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[63]))) = aU + cE
	oc = 0
	od = *(*int32)(unsafe.Add(a, _consts[65]))
	oe = 254
	*(*uint8)(unsafe.Add(a, uint32(od+int32(uint32(aU)>>4)))) = uint8(oe)
	if cE == oc {
		bv = aU
		goto C
	}
	of = 0
	og = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, og+aU, of, cE)
	bv = aU
	goto C
ew:
	oh = Fn3696(m, cE, 0)
	a = m.M
	bv = oh
	goto C
ep:
	d7 = bv
	goto eq
er:
	hy = hw
	goto es
ah:
	op = Fn3683(m, cc)
	a = m.M
	hE = op
	goto d8
d6:
	cc = base.F64_convert_i32_s(ea)
	goto d7
ea:
	hF = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(at+7)>>3))+uint32(_consts[61]))))
	cF = int32(*(*uint16)(unsafe.Add(a, uint32(hF<<1)+uint32(_consts[62]))))
	eb = hF * 12
	aV = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[63])))
	or = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[64])))
	if uint32(or) <= uint32(aV) {
		goto ex
	}
	*(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[63]))) = aV + cF
	os = 0
	ot = *(*int32)(unsafe.Add(a, _consts[65]))
	ou = 254
	*(*uint8)(unsafe.Add(a, uint32(ot+int32(uint32(aV)>>4)))) = uint8(ou)
	if cF == os {
		bw = aV
		goto B
	}
	ov = 0
	ow = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, ow+aV, ov, cF)
	bw = aV
	goto B
ex:
	ox = Fn3696(m, cF, 0)
	a = m.M
	bw = ox
	goto B
eb:
	ec = bw
	goto ec
ed:
	hK = hI
	goto ee
eg:
	hQ = hO
	goto eh
dS:
	ei = *(*int32)(unsafe.Add(a, uint32(j)+8))
	oR = int32(*(*uint16)(unsafe.Add(a, uint32(j)+6)))
	if uint32(oR) <= uint32(hR) {
		f = ei
		goto a
	}
	oS = int32(*(*uint8)(unsafe.Add(a, uint32(j)+3)))
	if oS&255 == 0 {
		goto ey
	}
	h4 = e + 1
	oT = *(*int32)(unsafe.Add(a, _consts[56]))
	if h4*20 <= oT {
		goto ez
	}
	Fn1599(m, b+208, e)
	a = m.M
	oU = m.ExcPending
	if oU != 0 {
		goto d
	}
ez:
	rW = *(*float64)(unsafe.Add(a, _consts[57]))
	h5 = e*20 + base.I32_trunc_sat_f64_u(rW)
	h6 = 2147483647
	if uint32(h5) < uint32(h6) {
		goto eA
	}
	h7 = h6
eB:
	by = t + h7
	*(*int32)(unsafe.Add(a, uint32(by)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(by)+12)) = cH
	*(*int32)(unsafe.Add(a, uint32(by)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(by)+4)) = f + 12
	*(*int32)(unsafe.Add(a, uint32(by))) = 7
	f = ei
	e = h4
	goto a
af:
	oG = Fn3683(m, cd)
	a = m.M
	hV = oG
	goto dX
dV:
	cd = base.F64_convert_i32_s(ef)
	goto dW
dZ:
	hW = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(au+7)>>3))+uint32(_consts[61]))))
	cI = int32(*(*uint16)(unsafe.Add(a, uint32(hW<<1)+uint32(_consts[62]))))
	eg = hW * 12
	aW = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[63])))
	oI = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[64])))
	if uint32(oI) <= uint32(aW) {
		goto eC
	}
	*(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[63]))) = aW + cI
	oJ = 0
	oK = *(*int32)(unsafe.Add(a, _consts[65]))
	oL = 254
	*(*uint8)(unsafe.Add(a, uint32(oK+int32(uint32(aW)>>4)))) = uint8(oL)
	if cI == oJ {
		bx = aW
		goto A
	}
	oM = 0
	oN = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, oN+aW, oM, cI)
	bx = aW
	goto A
eC:
	oO = Fn3696(m, cI, 0)
	a = m.M
	bx = oO
	goto A
d0:
	eh = bx
	goto d1
d2:
	h1 = hZ
	goto d3
ey:
	ej = d + 1
	oV = *(*int32)(unsafe.Add(a, _consts[58]))
	if ej<<3 <= oV {
		goto eD
	}
	h8 = b + 208
	ek = d << 3
	h9 = ek + 8
	el = *(*int32)(unsafe.Add(a, _consts[58]))
	if h9 <= el {
		goto eE
	}
	if el != 0 {
		goto eF
	}
	ce = float64(4096)
eG:
	if base.F64_gt(ce, float64(-2.147483649e+09)) == 0 {
		goto al
	}
	if base.F64_lt(ce, float64(2.147483648e+09)) == 0 {
		goto al
	}
	ia = base.I32_trunc_sat_f64_s(ce)
eH:
	av = ia
eI:
	if av < h9 {
		av = av << 1
		goto eI
	}
	if uint32(av) < 8193 {
		goto eJ
	}
	oX = Fn3696(m, av, 0)
	a = m.M
	bz = oX
D:
	ic = 2147483647
	if uint32(bz) < uint32(ic) {
		goto eK
	}
	en = ic
eL:
	m3 = *(*float64)(unsafe.Add(a, _consts[59]))
	if base.F64_eq(m3, float64(0)) != 0 {
		goto am
	}
	if ek == 0 {
		goto am
	}
	id = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryCopy(m, id+en, id+base.I32_trunc_sat_f64_u(m3), ek)
am:
	*(*int64)(unsafe.Add(a, _consts[60])) = 195
	o5 = 0
	*(*float64)(unsafe.Add(a, _consts[59])) = base.F64_convert_i32_u(en)
	*(*int32)(unsafe.Add(a, _consts[58])) = av
eE:
	gh = 0
	*(*int64)(unsafe.Add(a, uint32(h8)+8)) = gh
	*(*int64)(unsafe.Add(a, uint32(h8))) = gh
eD:
	rX = *(*float64)(unsafe.Add(a, _consts[59]))
	ie = d<<3 + base.I32_trunc_sat_f64_u(rX)
	ig = 2147483647
	if uint32(ie) < uint32(ig) {
		goto eM
	}
	ih = ig
eN:
	ii = t + ih
	*(*int32)(unsafe.Add(a, uint32(ii))) = cH | 131072
	ij = D + ed
	o6 = *(*int32)(unsafe.Add(a, uint32(ij)))
	*(*int32)(unsafe.Add(a, uint32(ii)+4)) = o6
	*(*int32)(unsafe.Add(a, uint32(ij))) = c
	ik = e + 1
	o7 = *(*int32)(unsafe.Add(a, _consts[56]))
	if ik*20 <= o7 {
		goto eO
	}
	Fn1599(m, b+208, e)
	a = m.M
	o8 = m.ExcPending
	if o8 != 0 {
		goto d
	}
eO:
	rY = *(*float64)(unsafe.Add(a, _consts[57]))
	il = e*20 + base.I32_trunc_sat_f64_u(rY)
	im = 2147483647
	if uint32(il) < uint32(im) {
		goto eP
	}
	in = im
eQ:
	cK = t + in
	*(*int32)(unsafe.Add(a, uint32(cK)+16)) = ej
	*(*int32)(unsafe.Add(a, uint32(cK)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(cK)+4)) = ei
	*(*int32)(unsafe.Add(a, uint32(cK))) = 0
	d = ej
	f = f + 12
	e = ik
	goto a
eA:
	h7 = h5
	goto eB
al:
	oW = Fn3683(m, ce)
	a = m.M
	ia = oW
	goto eH
eF:
	ce = base.F64_convert_i32_s(el)
	goto eG
eJ:
	ib = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(av+7)>>3))+uint32(_consts[61]))))
	cJ = int32(*(*uint16)(unsafe.Add(a, uint32(ib<<1)+uint32(_consts[62]))))
	em = ib * 12
	aX = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[63])))
	oY = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[64])))
	if uint32(oY) <= uint32(aX) {
		goto eR
	}
	*(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[63]))) = aX + cJ
	oZ = 0
	o0 = *(*int32)(unsafe.Add(a, _consts[65]))
	o1 = 254
	*(*uint8)(unsafe.Add(a, uint32(o0+int32(uint32(aX)>>4)))) = uint8(o1)
	if cJ == oZ {
		bz = aX
		goto D
	}
	o2 = 0
	o3 = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, o3+aX, o2, cJ)
	bz = aX
	goto D
eR:
	o4 = Fn3696(m, cJ, 0)
	a = m.M
	bz = o4
	goto D
eK:
	en = bz
	goto eL
eM:
	ih = ie
	goto eN
eP:
	in = il
	goto eQ
ad:
	pa = Fn3683(m, cf)
	a = m.M
	iu = pa
	goto dL
dJ:
	cf = base.F64_convert_i32_s(ep)
	goto dK
dN:
	iv = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aw+7)>>3))+uint32(_consts[61]))))
	cL = int32(*(*uint16)(unsafe.Add(a, uint32(iv<<1)+uint32(_consts[62]))))
	eq = iv * 12
	aY = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[63])))
	pc = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[64])))
	if uint32(pc) <= uint32(aY) {
		goto eS
	}
	*(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[63]))) = aY + cL
	pd = 0
	pe = *(*int32)(unsafe.Add(a, _consts[65]))
	pf = 254
	*(*uint8)(unsafe.Add(a, uint32(pe+int32(uint32(aY)>>4)))) = uint8(pf)
	if cL == pd {
		bA = aY
		goto z
	}
	pg = 0
	ph = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, ph+aY, pg, cL)
	bA = aY
	goto z
eS:
	pi = Fn3696(m, cL, 0)
	a = m.M
	bA = pi
	goto z
dO:
	er = bA
	goto dP
dQ:
	iA = iy
	goto dR
ab:
	pl = Fn3683(m, cg)
	a = m.M
	iG = pl
	goto dA
dy:
	cg = base.F64_convert_i32_s(et)
	goto dz
dC:
	iH = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ax+7)>>3))+uint32(_consts[61]))))
	cM = int32(*(*uint16)(unsafe.Add(a, uint32(iH<<1)+uint32(_consts[62]))))
	eu = iH * 12
	aZ = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[63])))
	pn = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[64])))
	if uint32(pn) <= uint32(aZ) {
		goto eT
	}
	*(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[63]))) = aZ + cM
	po = 0
	pp = *(*int32)(unsafe.Add(a, _consts[65]))
	pq = 254
	*(*uint8)(unsafe.Add(a, uint32(pp+int32(uint32(aZ)>>4)))) = uint8(pq)
	if cM == po {
		bB = aZ
		goto y
	}
	pr = 0
	ps = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, ps+aZ, pr, cM)
	bB = aZ
	goto y
eT:
	pt = Fn3696(m, cM, 0)
	a = m.M
	bB = pt
	goto y
dD:
	ev = bB
	goto dE
dF:
	iM = iK
	goto dG
ds:
	iR = bC + 1
	px = *(*int32)(unsafe.Add(a, _consts[58]))
	if iR<<3 <= px {
		goto eU
	}
	iS = b + 208
	ew = bC << 3
	iT = ew + 8
	ex = *(*int32)(unsafe.Add(a, _consts[58]))
	if iT <= ex {
		goto eV
	}
	if ex != 0 {
		goto eW
	}
	ch = float64(4096)
eX:
	if base.F64_gt(ch, float64(-2.147483649e+09)) == 0 {
		goto an
	}
	if base.F64_lt(ch, float64(2.147483648e+09)) == 0 {
		goto an
	}
	iU = base.I32_trunc_sat_f64_s(ch)
eY:
	ay = iU
eZ:
	if ay < iT {
		ay = ay << 1
		goto eZ
	}
	if uint32(ay) < 8193 {
		goto e0
	}
	pz = Fn3696(m, ay, 0)
	a = m.M
	bD = pz
E:
	iW = 2147483647
	if uint32(bD) < uint32(iW) {
		goto e1
	}
	ez = iW
e2:
	m6 = *(*float64)(unsafe.Add(a, _consts[59]))
	if base.F64_eq(m6, float64(0)) != 0 {
		goto ao
	}
	if ew == 0 {
		goto ao
	}
	iX = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryCopy(m, iX+ez, iX+base.I32_trunc_sat_f64_u(m6), ew)
ao:
	*(*int64)(unsafe.Add(a, _consts[60])) = 195
	pH = 0
	*(*float64)(unsafe.Add(a, _consts[59])) = base.F64_convert_i32_u(ez)
	*(*int32)(unsafe.Add(a, _consts[58])) = ay
eV:
	gk = 0
	*(*int64)(unsafe.Add(a, uint32(iS)+8)) = gk
	*(*int64)(unsafe.Add(a, uint32(iS))) = gk
eU:
	r1 = *(*float64)(unsafe.Add(a, _consts[59]))
	iY = bC<<3 + base.I32_trunc_sat_f64_u(r1)
	iZ = 2147483647
	if uint32(iY) < uint32(iZ) {
		goto e3
	}
	i0 = iZ
e4:
	i1 = t + i0
	*(*int32)(unsafe.Add(a, uint32(i1))) = cO
	pI = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(i1)+4)) = pI
	*(*int32)(unsafe.Add(a, uint32(a0))) = -1
	bE = iR
	goto dt
an:
	py = Fn3683(m, ch)
	a = m.M
	iU = py
	goto eY
eW:
	ch = base.F64_convert_i32_s(ex)
	goto eX
e0:
	iV = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ay+7)>>3))+uint32(_consts[61]))))
	cP = int32(*(*uint16)(unsafe.Add(a, uint32(iV<<1)+uint32(_consts[62]))))
	ey = iV * 12
	a1 = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[63])))
	pA = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[64])))
	if uint32(pA) <= uint32(a1) {
		goto e5
	}
	*(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[63]))) = a1 + cP
	pB = 0
	pC = *(*int32)(unsafe.Add(a, _consts[65]))
	pD = 254
	*(*uint8)(unsafe.Add(a, uint32(pC+int32(uint32(a1)>>4)))) = uint8(pD)
	if cP == pB {
		bD = a1
		goto E
	}
	pE = 0
	pF = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, pF+a1, pE, cP)
	bD = a1
	goto E
e5:
	pG = Fn3696(m, cP, 0)
	a = m.M
	bD = pG
	goto E
e1:
	ez = bD
	goto e2
e3:
	i0 = iY
	goto e4
du:
	i2 = bE + 1
	pK = *(*int32)(unsafe.Add(a, _consts[58]))
	if i2<<3 <= pK {
		goto e6
	}
	i3 = b + 208
	eB = bE << 3
	i4 = eB + 8
	eC = *(*int32)(unsafe.Add(a, _consts[58]))
	if i4 <= eC {
		goto e7
	}
	if eC != 0 {
		goto e8
	}
	ci = float64(4096)
e9:
	if base.F64_gt(ci, float64(-2.147483649e+09)) == 0 {
		goto ap
	}
	if base.F64_lt(ci, float64(2.147483648e+09)) == 0 {
		goto ap
	}
	i5 = base.I32_trunc_sat_f64_s(ci)
fa:
	az = i5
fb:
	if az < i4 {
		az = az << 1
		goto fb
	}
	if uint32(az) < 8193 {
		goto fc
	}
	pM = Fn3696(m, az, 0)
	a = m.M
	bF = pM
F:
	i7 = 2147483647
	if uint32(bF) < uint32(i7) {
		goto fd
	}
	eE = i7
fe:
	m7 = *(*float64)(unsafe.Add(a, _consts[59]))
	if base.F64_eq(m7, float64(0)) != 0 {
		goto aq
	}
	if eB == 0 {
		goto aq
	}
	i8 = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryCopy(m, i8+eE, i8+base.I32_trunc_sat_f64_u(m7), eB)
aq:
	*(*int64)(unsafe.Add(a, _consts[60])) = 195
	pU = 0
	*(*float64)(unsafe.Add(a, _consts[59])) = base.F64_convert_i32_u(eE)
	*(*int32)(unsafe.Add(a, _consts[58])) = az
e7:
	gl = 0
	*(*int64)(unsafe.Add(a, uint32(i3)+8)) = gl
	*(*int64)(unsafe.Add(a, uint32(i3))) = gl
e6:
	r2 = *(*float64)(unsafe.Add(a, _consts[59]))
	i9 = bE<<3 + base.I32_trunc_sat_f64_u(r2)
	ja = 2147483647
	if uint32(i9) < uint32(ja) {
		goto ff
	}
	jb = ja
fg:
	jc = t + jb
	*(*int32)(unsafe.Add(a, uint32(jc))) = cO + 1
	pV = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(jc)+4)) = pV
	*(*int32)(unsafe.Add(a, uint32(eA))) = -1
	eF = i2
	goto dv
ap:
	pL = Fn3683(m, ci)
	a = m.M
	i5 = pL
	goto fa
e8:
	ci = base.F64_convert_i32_s(eC)
	goto e9
fc:
	i6 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(az+7)>>3))+uint32(_consts[61]))))
	cQ = int32(*(*uint16)(unsafe.Add(a, uint32(i6<<1)+uint32(_consts[62]))))
	eD = i6 * 12
	a2 = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[63])))
	pN = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[64])))
	if uint32(pN) <= uint32(a2) {
		goto fh
	}
	*(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[63]))) = a2 + cQ
	pO = 0
	pP = *(*int32)(unsafe.Add(a, _consts[65]))
	pQ = 254
	*(*uint8)(unsafe.Add(a, uint32(pP+int32(uint32(a2)>>4)))) = uint8(pQ)
	if cQ == pO {
		bF = a2
		goto F
	}
	pR = 0
	pS = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, pS+a2, pR, cQ)
	bF = a2
	goto F
fh:
	pT = Fn3696(m, cQ, 0)
	a = m.M
	bF = pT
	goto F
fd:
	eE = bF
	goto fe
ff:
	jb = i9
	goto fg
P:
	if base.F64_lt(aJ, float64(0)) != 0 {
		goto fi
	}
	jf = 2147483647
fj:
	if base.F64_ne(aJ, aJ) != 0 {
		goto fk
	}
	jg = jf
fl:
	eG = jg
	goto bI
fi:
	jf = -2147483648
	goto fj
fk:
	jg = 0
	goto fl
bJ:
	dE = base.F64_convert_i32_s(eG<<3 + 40)
	goto bK
Q:
	if base.F64_lt(bn, float64(0)) != 0 {
		goto fm
	}
	jh = 2147483647
fn:
	if base.F64_ne(bn, bn) != 0 {
		goto fo
	}
	ji = jh
fp:
	cR = ji
	goto bL
fm:
	jh = -2147483648
	goto fn
fo:
	ji = 0
	goto fp
fq:
	aA = c
	bJ = eH
	bK = 0
	bL = c
fr:
	if base.F64_eq(m8, float64(0)) != 0 {
		goto fs
	}
	p0 = int32(*(*uint16)(unsafe.Add(a, uint32(s+bJ<<1)+4)))
	C = base.F64_convert_i32_u(p0)
ft:
	if base.F64_gt(C, float64(-2.147483649e+09)) == 0 {
		goto ar
	}
	if base.F64_lt(C, float64(2.147483648e+09)) == 0 {
		goto ar
	}
	K = base.I32_trunc_sat_f64_s(C)
fu:
	cV = 1
	if base.F64_eq(fW, float64(0)) != 0 {
		L = K
		aj = cV
		goto h
	}
	if ai != 0 {
		goto G
	}
	if uint32(K+-56320) < 4294966272 {
		goto G
	}
	if l2 <= bJ+1 {
		goto G
	}
	ju = 1
	jv = int32(*(*uint16)(unsafe.Add(a, uint32(s+aA<<(uint(ju)%32)+6))))
	if jv&64512 != 56320 {
		L = K
		aj = ju
		goto h
	}
	jy = K<<10 + jv + -56613888
fv:
	L = jy
	aj = 2
h:
	if u != 9 {
		goto H
	}
	if L < 256 {
		goto fw
	}
	if jm < 0 {
		am = aA
		ag = C
		an = bK
		ao = bL
		goto f
	}
	eJ = 0
	eK = jm
fx:
	eL = int32(uint32(eK+eJ) >> 1)
	jz = t + jj + 40 + eL<<3
	p2 = *(*int32)(unsafe.Add(a, uint32(jz)))
	if p2 <= L {
		goto fy
	}
	eM = eJ
	eN = eL + -1
fz:
	if eM <= eN {
		eJ = eM
		eK = eN
		goto fx
	}
	am = aA
	ag = C
	an = bK
	ao = bL
	goto f
bM:
	jn = c + bG
	if jn < l2 {
		goto fA
	}
	jo = l2
fB:
	if bG == 65535 {
		goto fC
	}
	cT = jo
fD:
	if u != 9 {
		goto fE
	}
	if cT <= c {
		bI = c
		goto as
	}
	cU = c
fF:
	jp = int32(*(*uint8)(unsafe.Add(a, uint32(Z+cU))))
	pZ = int32(*(*uint8)(unsafe.Add(a, uint32(t+jk+int32(uint32(jp)>>3)))))
	if int32(uint32(pZ)>>(uint(jp&7)%32))&1 == 0 {
		bI = cU
		goto as
	}
	jq = cU + 1
	if cT != jq {
		cU = jq
		goto fF
	}
fE:
	bI = cT
as:
	jr = bI - c
	if jr < bH {
		goto fG
	}
	eI = c + bH
fH:
	am = bI
	ag = base.F64_convert_i32_s(eI)
	an = jr
	ao = eI
	goto f
bP:
	jl = 0
	eH = c - ai
	if eH < jl {
		goto aa
	}
	if l2 <= eH {
		goto aa
	}
	jm = eG + -1
	goto fq
bN:
	cS = 2147483647
	goto bO
fA:
	jo = jn
	goto fB
fC:
	cT = l2
	goto fD
fG:
	eI = bI
	goto fH
fI:
	am = a3
	ag = C
	an = cS
	ao = bN
	goto f
fs:
	p1 = int32(*(*uint8)(unsafe.Add(a, uint32(s+bJ)+4)))
	C = base.F64_convert_i32_u(p1)
	goto ft
ar:
	if base.F64_lt(C, float64(0)) != 0 {
		goto fJ
	}
	js = 2147483647
fK:
	if base.F64_ne(C, C) != 0 {
		goto fL
	}
	jt = js
fM:
	K = jt
	goto fu
fJ:
	js = -2147483648
	goto fK
fL:
	jt = 0
	goto fM
G:
	if aA == ai {
		L = K
		aj = cV
		goto h
	}
	if ai == 0 {
		L = K
		aj = cV
		goto h
	}
	if uint32(K+-57344) < 4294966272 {
		L = K
		aj = cV
		goto h
	}
	jw = 1
	jx = int32(*(*uint16)(unsafe.Add(a, uint32(s+bJ<<(uint(jw)%32)+2))))
	if jx&64512 != 55296 {
		L = K
		aj = jw
		goto h
	}
	jy = K + jx<<10 + -56613888
	goto fv
H:
	if ai != 0 {
		goto fN
	}
	jA = aj
fO:
	a3 = jA + aA
	bM = bK + 1
	if bM == bH {
		goto fP
	}
	bN = bL
fQ:
	if bM == cS {
		goto fI
	}
	eO = a3 - ai
	if eO < 0 {
		am = a3
		ag = C
		an = bM
		ao = bN
		goto f
	}
	if l2 <= eO {
		am = a3
		ag = C
		an = bM
		ao = bN
		goto f
	}
	aA = a3
	bJ = eO
	bK = bM
	bL = bN
	goto fr
fw:
	p4 = int32(*(*uint8)(unsafe.Add(a, uint32(t+jk+L>>3))))
	if int32(uint32(p4)>>(uint(L&7)%32))&1 == 0 {
		am = aA
		ag = C
		an = bK
		ao = bL
		goto f
	}
	goto H
fy:
	p3 = *(*int32)(unsafe.Add(a, uint32(jz)+4))
	if L <= p3 {
		goto H
	}
	eM = eL + 1
	eN = eK
	goto fz
fN:
	jA = 0 - aj
	goto fO
fP:
	bN = a3
	goto fQ
l:
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bq
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = cm
	de = db
	f8 = cm
	fo = dc
	dL = bq
	lB = dd
	goto dk
at:
	db = c
	cm = n
	dc = jB
	bq = k
	dd = c
	goto l
de:
	switch u + -22 {
	case 0, 12:
		goto fR
	default:
	}
	eX = u + -20
	if 19 < uint32(eX) {
		goto au
	}
	jW = int32(1) << (uint(eX) % 32)
	if jW&786435 != 0 {
		goto fS
	}
	if jW&32776 == 0 {
		goto au
	}
	if c != l2 {
		goto fT
	}
	c = l2
	f = f + 1
	goto a
av:
	db = jR
	cm = m9
	dc = jS
	bq = 1
	dd = jT
	goto l
fU:
	bR = c
	bS = eP
	a5 = 1
	eT = c
fV:
	if base.F64_eq(r3, float64(0)) != 0 {
		goto fW
	}
	p9 = int32(*(*uint16)(unsafe.Add(a, uint32(s+bS<<1)+4)))
	V = base.F64_convert_i32_u(p9)
fX:
	if base.F64_gt(V, float64(-2.147483649e+09)) == 0 {
		goto aw
	}
	if base.F64_lt(V, float64(2.147483648e+09)) == 0 {
		goto aw
	}
	al = base.I32_trunc_sat_f64_s(V)
fY:
	cY = 1
	if base.F64_eq(fX, float64(0)) != 0 {
		bT = al
		a6 = cY
		goto m
	}
	if base.B2i32(ak != 0)|base.B2i32(uint32(al+-56320) < 4294966272) != 0 {
		goto ax
	}
	if l2 <= bS+1 {
		goto ax
	}
	jL = bR
	cZ = 56320
	jM = 6
fZ:
	jN = 1
	eU = int32(*(*uint16)(unsafe.Add(a, uint32(s+jL<<(uint(jN)%32)+jM))))
	qb = base.B2i32(eU&64512 == cZ)
	if eU&64512 == cZ {
		goto f0
	}
	jO = jN
f1:
	if eU&64512 == cZ {
		goto f2
	}
	jP = al
f3:
	bT = jP
	a6 = jO
m:
	if bT == bP {
		goto f4
	}
	if ak != 0 {
		goto f5
	}
	jQ = a6
f6:
	bU = jQ + bR
	if bQ == a5 {
		goto f7
	}
	c0 = eT
f8:
	gm = 1
	if cW == a5 {
		goto f9
	}
	eV = bU - ak
	if eV < 0 {
		goto ay
	}
	if l2 <= eV {
		goto ay
	}
	bR = bU
	bS = eV
	a5 = a5 + 1
	eT = c0
	goto fV
dg:
	jC = c + bO
	if jC < l2 {
		goto ga
	}
	jD = l2
gb:
	if bO == 65535 {
		goto gc
	}
	aB = jD
gd:
	r4 = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.F64_eq(r4, float64(0)) != 0 {
		goto ge
	}
	if aB <= c {
		aC = c
		goto n
	}
	eQ = c
	eR = Z + c<<1
gf:
	p6 = int32(*(*uint16)(unsafe.Add(a, uint32(eR))))
	if p6 == bP {
		aC = eQ
		goto n
	}
	jE = eQ + 1
	if aB != jE {
		eQ = jE
		eR = eR + 2
		goto gf
	}
az:
	aC = aB
n:
	jI = aC - c
	if jI < bQ {
		goto gg
	}
	eS = c + bQ
gh:
	jR = aC
	m9 = base.F64_convert_i32_s(eS)
	jS = jI
	jT = eS
	goto av
dj:
	eP = c - ak
	if eP < 0 {
		goto at
	}
	if l2 <= eP {
		goto at
	}
	r3 = *(*float64)(unsafe.Add(a, uint32(l3)))
	goto fU
dh:
	cW = 2147483647
	goto di
ga:
	jD = jC
	goto gb
gc:
	aB = l2
	goto gd
ge:
	if 255 < uint32(bP) {
		goto az
	}
	a4 = c
gi:
	jF = a4 + 4
	if aB < jF {
		goto gj
	}
	p7 = *(*int32)(unsafe.Add(a, uint32(Z+a4)))
	jG = p7 ^ bP*16843009
	if (jG^-1)&(jG+-16843009)&-2139062144 == 0 {
		a4 = jF
		goto gi
	}
gj:
	if aB <= a4 {
		aC = a4
		goto n
	}
	cX = a4
gk:
	p8 = int32(*(*uint8)(unsafe.Add(a, uint32(Z+cX))))
	if bP == p8 {
		aC = cX
		goto n
	}
	jH = cX + 1
	if jH < aB {
		cX = jH
		goto gk
	}
	goto az
gg:
	eS = aC
	goto gh
f4:
	jR = bR
	m9 = V
	jS = a5 + -1
	jT = eT
	goto av
ay:
	db = bU
	cm = V
	dc = a5 + 0
	bq = gm
	dd = c0
	goto l
f9:
	db = bU
	cm = V
	dc = cW
	bq = gm
	dd = c0
	goto l
fW:
	qa = int32(*(*uint8)(unsafe.Add(a, uint32(s+bS)+4)))
	V = base.F64_convert_i32_u(qa)
	goto fX
aw:
	if base.F64_lt(V, float64(0)) != 0 {
		goto gl
	}
	jJ = 2147483647
gm:
	if base.F64_ne(V, V) != 0 {
		goto gn
	}
	jK = jJ
gp:
	al = jK
	goto fY
gl:
	jJ = -2147483648
	goto gm
gn:
	jK = 0
	goto gp
ax:
	if bR == ak {
		bT = al
		a6 = cY
		goto m
	}
	if ak == 0 {
		bT = al
		a6 = cY
		goto m
	}
	if uint32(al+-57344) < 4294966272 {
		bT = al
		a6 = cY
		goto m
	}
	jL = bS
	cZ = 55296
	jM = 2
	goto fZ
f0:
	jO = 2
	goto f1
f2:
	jP = 65536
	goto f3
f5:
	jQ = 0 - a6
	goto f6
f7:
	c0 = bU
	goto f8
o:
	n = dG
	k = 1
	f = f + 1
	goto a
fR:
	if c == 0 {
		c = 0
		f = f + 1
		goto a
	}
	if u != 34 {
		h = d
		o = n
		l = k
		q = g
		p = e
		r = i
		goto b
	}
	r5 = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.F64_eq(r5, float64(0)) != 0 {
		goto gq
	}
	qc = int32(*(*uint16)(unsafe.Add(a, uint32(s+c<<1+2))))
	G = base.F64_convert_i32_u(qc)
gr:
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = G
	if base.F64_gt(G, float64(-2.147483649e+09)) == 0 {
		goto aA
	}
	if base.F64_lt(G, float64(2.147483648e+09)) == 0 {
		goto aA
	}
	eW = base.I32_trunc_sat_f64_s(G)
gs:
	gn = 1
	switch eW + -10 {
	case 0, 3:
		dG = G
		goto o
	case 1, 2:
		h = d
		o = G
		l = gn
		q = g
		p = e
		r = i
		goto b
	default:
	}
	if 2 <= uint32(eW+-8232) {
		h = d
		o = G
		l = gn
		q = g
		p = e
		r = i
		goto b
	}
	dG = G
	goto o
gq:
	qd = int32(*(*uint8)(unsafe.Add(a, uint32(s+c+3))))
	G = base.F64_convert_i32_u(qd)
	goto gr
aA:
	if base.F64_lt(G, float64(0)) != 0 {
		goto gt
	}
	jU = 2147483647
gu:
	if base.F64_ne(G, G) != 0 {
		goto gv
	}
	jV = jU
gw:
	eW = jV
	goto gs
gt:
	jU = -2147483648
	goto gu
gv:
	jV = 0
	goto gw
aB:
	if e6 == 0 {
		f = aD
		goto a
	}
	kS = X + e6<<3
	c6 = *(*int32)(unsafe.Add(a, uint32(kS+-8)))
	if c6 == -1 {
		f = aD
		goto a
	}
	bW = *(*int32)(unsafe.Add(a, uint32(kS+-4)))
	if bW == -1 {
		f = aD
		goto a
	}
	if bW <= c6 {
		f = aD
		goto a
	}
	a9 = bW - c6
	if g != 0 {
		goto gx
	}
	if l2 < a9+c {
		goto gy
	}
	nd = float64(0)
gz:
	af = nd
gA:
	cs = 2
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cs
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = af
	ne = float64(0)
	if base.F64_gt(af, ne)|base.F64_lt(af, ne) != 0 {
		h = d
		o = af
		l = cs
		q = g
		p = e
		r = i
		goto b
	}
	sc = *(*float64)(unsafe.Add(a, uint32(l4)))
	sd = *(*float64)(unsafe.Add(a, uint32(l3)))
	if g != 0 {
		goto gB
	}
	kT = 0
gC:
	kU = c - kT
	ba = c6
	bb = kU
gD:
	kV = base.F64_eq(sd, float64(0))
	if kV != 0 {
		goto gE
	}
	qF = int32(*(*uint16)(unsafe.Add(a, uint32(s+ba<<1)+4)))
	aQ = base.F64_convert_i32_u(qF)
gF:
	if base.F64_gt(aQ, float64(-2.147483649e+09)) == 0 {
		goto aC
	}
	if base.F64_lt(aQ, float64(2.147483648e+09)) == 0 {
		goto aC
	}
	aE = base.I32_trunc_sat_f64_s(aQ)
gG:
	if kV != 0 {
		goto gH
	}
	qH = int32(*(*uint16)(unsafe.Add(a, uint32(s+bb<<1)+4)))
	aR = base.F64_convert_i32_u(qH)
gI:
	if base.F64_gt(aR, float64(-2.147483649e+09)) == 0 {
		goto aD
	}
	if base.F64_lt(aR, float64(2.147483648e+09)) == 0 {
		goto aD
	}
	aF = base.I32_trunc_sat_f64_s(aR)
gJ:
	e7 = 1
	k0 = base.F64_eq(sc, float64(0))
	if k0 == 0 {
		goto gK
	}
	x = aE
	bX = 1
p:
	if k0 != 0 {
		y = aF
		bY = e7
		goto q
	}
	if uint32(aF+-56320) < 4294966272 {
		y = aF
		bY = e7
		goto q
	}
	if l2 <= bb+1 {
		y = aF
		bY = e7
		goto q
	}
	k3 = 1
	k4 = int32(*(*uint16)(unsafe.Add(a, uint32(s+bb<<(uint(k3)%32)+6))))
	if k4&64512 != 56320 {
		y = aF
		bY = k3
		goto q
	}
	y = aF<<10 + k4 + -56613888
	bY = 2
q:
	if uint32(u) < 38 {
		lx = y
		ly = x
		goto gL
	}
	qJ = m.G0
	e8 = qJ - 16
	m.G0 = e8
	Fn1616(m, e8, v)
	a = m.M
	qK = base.B2i32(v == 2)
	if v == 2 {
		goto gM
	}
	k5 = 34167000
gN:
	qL = base.B2i32(v == 1)
	if v == 1 {
		goto gO
	}
	k6 = k5
gP:
	if v != 0 {
		goto gQ
	}
	k7 = 34166952
gR:
	se = *(*float64)(unsafe.Add(a, uint32(k7)))
	k8 = base.I32_trunc_sat_f64_u(se)
	if v == 2 {
		goto gS
	}
	k9 = 34169416
gT:
	if v == 1 {
		goto gU
	}
	la = k9
gV:
	if v != 0 {
		goto gW
	}
	lb = 34169404
gX:
	lc = *(*int32)(unsafe.Add(a, uint32(lb)))
	ld = lc + -1
	if ld < 1 {
		goto gY
	}
	qM = 0
	le = *(*int32)(unsafe.Add(a, _consts[1]))
	e9 = qM
	fa = ld
gZ:
	lf = 1
	fb = int32(uint32(fa+e9+lf) >> (uint(lf) % 32))
	fc = *(*int32)(unsafe.Add(a, uint32(le+k8+fb<<4)))
	qN = base.B2i32(x < fc)
	if x < fc {
		goto g0
	}
	c7 = fb
g1:
	if x < fc {
		goto g2
	}
	fd = fa
g3:
	if c7 < fd {
		e9 = c7
		fa = fd
		goto gZ
	}
	lg = c7 << 4
	lh = le
g4:
	c8 = lh + k8 + lg
	li = *(*int32)(unsafe.Add(a, uint32(c8)))
	if x < li {
		bZ = x
		goto r
	}
	fe = x - li
	nf = base.F64_convert_i32_s(fe)
	qQ = *(*int32)(unsafe.Add(a, uint32(c8)+4))
	ff = *(*int32)(unsafe.Add(a, uint32(c8)+8))
	ng = base.F64_convert_i32_s(ff)
	if fe < 1 {
		goto aE
	}
	if ff < 1 {
		goto aE
	}
	qR = base.I32_rem_u_s(fe, ff)
	nh = base.F64_convert_i32_u(qR)
g5:
	if base.F64_ne(nh, float64(0)) != 0 {
		bZ = x
		goto r
	}
	if base.F64_ge(base.F64_div(nf, ng), base.F64_convert_i32_s(qQ)) != 0 {
		bZ = x
		goto r
	}
	qS = *(*int32)(unsafe.Add(a, uint32(c8)+12))
	bZ = qS + x
r:
	m.G0 = e8 + 16
	qT = m.G0
	fg = qT - 16
	m.G0 = fg
	Fn1616(m, fg, v)
	a = m.M
	qU = base.B2i32(v == 2)
	if v == 2 {
		goto g6
	}
	lj = 34167000
g7:
	qV = base.B2i32(v == 1)
	if v == 1 {
		goto g8
	}
	lk = lj
g9:
	if v != 0 {
		goto ha
	}
	ll = 34166952
hb:
	sg = *(*float64)(unsafe.Add(a, uint32(ll)))
	lm = base.I32_trunc_sat_f64_u(sg)
	if v == 2 {
		goto hc
	}
	ln = 34169416
hd:
	if v == 1 {
		goto he
	}
	lo = ln
hf:
	if v != 0 {
		goto hg
	}
	lp = 34169404
hh:
	lq = *(*int32)(unsafe.Add(a, uint32(lp)))
	lr = lq + -1
	if lr < 1 {
		goto hi
	}
	qW = 0
	ls = *(*int32)(unsafe.Add(a, _consts[1]))
	fh = qW
	fi = lr
hj:
	lt = 1
	fj = int32(uint32(fi+fh+lt) >> (uint(lt) % 32))
	fk = *(*int32)(unsafe.Add(a, uint32(ls+lm+fj<<4)))
	qX = base.B2i32(y < fk)
	if y < fk {
		goto hk
	}
	c9 = fj
hl:
	if y < fk {
		goto hm
	}
	fl = fi
hn:
	if c9 < fl {
		fh = c9
		fi = fl
		goto hj
	}
	lu = c9 << 4
	lv = ls
ho:
	da = lv + lm + lu
	lw = *(*int32)(unsafe.Add(a, uint32(da)))
	if y < lw {
		b0 = y
		goto s
	}
	fm = y - lw
	ni = base.F64_convert_i32_s(fm)
	q0 = *(*int32)(unsafe.Add(a, uint32(da)+4))
	fn = *(*int32)(unsafe.Add(a, uint32(da)+8))
	nj = base.F64_convert_i32_s(fn)
	if fm < 1 {
		goto aF
	}
	if fn < 1 {
		goto aF
	}
	q1 = base.I32_rem_u_s(fm, fn)
	nk = base.F64_convert_i32_u(q1)
hp:
	if base.F64_ne(nk, float64(0)) != 0 {
		b0 = y
		goto s
	}
	if base.F64_ge(base.F64_div(ni, nj), base.F64_convert_i32_s(q0)) != 0 {
		b0 = y
		goto s
	}
	q2 = *(*int32)(unsafe.Add(a, uint32(da)+12))
	b0 = q2 + y
s:
	m.G0 = fg + 16
	lx = b0
	ly = bZ
gL:
	if ly != lx {
		h = d
		o = af
		l = cs
		q = g
		p = e
		r = i
		goto b
	}
	lz = bY + bb
	lA = bX + ba
	if lA < bW {
		ba = lA
		bb = lz
		goto gD
	}
	if lz != kU+a9 {
		h = d
		o = af
		l = cs
		q = g
		p = e
		r = i
		goto b
	}
	if g != 0 {
		goto hq
	}
	c = a9 + c
	n = af
	k = 2
	f = aD
	g = 0
	goto a
au:
	switch u + -24 {
	case 0, 1, 12, 13:
		goto hr
	case 2:
		goto hs
	case 3:
		goto ht
	default:
		h = d
		o = n
		l = k
		q = g
		p = e
		r = i
		goto b
	case 5:
		goto hu
	case 6:
		goto hv
	case 7:
		goto hw
	}
fS:
	jZ = f + 3
	c1 = int32(*(*uint16)(unsafe.Add(a, uint32(j)+1)))
	switch eX {
	case 0, 18:
		e6 = c1
		aD = jZ
		goto aB
	default:
	}
	eZ = jZ + c1<<1
	if c1 == 0 {
		f = eZ
		goto a
	}
	j0 = c1
	e0 = j + 3
hx:
	j1 = int32(*(*uint16)(unsafe.Add(a, uint32(e0))))
	j2 = X + j1<<3
	qg = *(*int32)(unsafe.Add(a, uint32(j2+-8)))
	if qg == -1 {
		goto aG
	}
	qh = *(*int32)(unsafe.Add(a, uint32(j2+-4)))
	if qh == -1 {
		goto aG
	}
	e6 = j1
	aD = eZ
	goto aB
fT:
	if u != 35 {
		h = d
		o = n
		l = k
		q = g
		p = e
		r = i
		goto b
	}
	r6 = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.F64_eq(r6, float64(0)) != 0 {
		goto hy
	}
	qe = int32(*(*uint16)(unsafe.Add(a, uint32(s+c<<1)+4)))
	H = base.F64_convert_i32_u(qe)
hz:
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = H
	if base.F64_gt(H, float64(-2.147483649e+09)) == 0 {
		goto aH
	}
	if base.F64_lt(H, float64(2.147483648e+09)) == 0 {
		goto aH
	}
	eY = base.I32_trunc_sat_f64_s(H)
hA:
	gp = 1
	switch eY + -10 {
	case 0, 3:
		dG = H
		goto o
	case 1, 2:
		h = d
		o = H
		l = gp
		q = g
		p = e
		r = i
		goto b
	default:
	}
	if uint32(eY+-8232) < 2 {
		dG = H
		goto o
	}
	h = d
	o = H
	l = gp
	q = g
	p = e
	r = i
	goto b
hy:
	qf = int32(*(*uint8)(unsafe.Add(a, uint32(s+c)+4)))
	H = base.F64_convert_i32_u(qf)
	goto hz
aH:
	if base.F64_lt(H, float64(0)) != 0 {
		goto hB
	}
	jX = 2147483647
hC:
	if base.F64_ne(H, H) != 0 {
		goto hD
	}
	jY = jX
hE:
	eY = jY
	goto hA
hB:
	jX = -2147483648
	goto hC
hD:
	jY = 0
	goto hE
aG:
	j3 = j0 + -1
	if j3 == 0 {
		f = eZ
		goto a
	}
	j0 = j3
	e0 = e0 + 2
	goto hx
hw:
	qB = int32(*(*uint16)(unsafe.Add(a, uint32(j)+1)))
	kN = e + 1
	qC = *(*int32)(unsafe.Add(a, _consts[56]))
	if kN*20 <= qC {
		goto hF
	}
	Fn1599(m, b+208, e)
	a = m.M
	qD = m.ExcPending
	if qD != 0 {
		goto d
	}
hF:
	sb = *(*float64)(unsafe.Add(a, _consts[57]))
	kO = e*20 + base.I32_trunc_sat_f64_u(sb)
	kP = 2147483647
	if uint32(kO) < uint32(kP) {
		goto hG
	}
	kQ = kP
hH:
	bV = t + kQ
	*(*int32)(unsafe.Add(a, uint32(bV)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(bV)+12)) = qB
	*(*int32)(unsafe.Add(a, uint32(bV)+8)) = c
	kR = 7
	*(*int32)(unsafe.Add(a, uint32(bV)+4)) = f + kR
	*(*int32)(unsafe.Add(a, uint32(bV))) = kR
	qE = *(*int32)(unsafe.Add(a, uint32(j)+3))
	f = qE
	e = kN
	goto a
hv:
	qw = int32(*(*uint16)(unsafe.Add(a, uint32(j)+1)))
	kM = qw << 2
	qx = *(*int32)(unsafe.Add(a, uint32(D+kM)))
	if c != qx {
		goto hI
	}
	qy = *(*int32)(unsafe.Add(a, uint32(Y+kM)))
	qz = int32(*(*uint16)(unsafe.Add(a, uint32(j)+3)))
	if qz < qy {
		h = d
		o = n
		l = k
		q = g
		p = e
		r = i
		goto b
	}
hI:
	qA = *(*int32)(unsafe.Add(a, uint32(j)+5))
	f = qA
	goto a
hu:
	kG = *(*int32)(unsafe.Add(a, uint32(j)+1))
	if g != 0 {
		goto hJ
	}
	c5 = 0
	kH = c + 1
	if l2 <= kH {
		h = d
		o = n
		l = k
		q = c5
		p = e
		r = i
		goto b
	}
	kI = int32(*(*uint16)(unsafe.Add(a, uint32(s+c<<1)+4)))
	if kI&64512 != 55296 {
		h = d
		o = n
		l = k
		q = c5
		p = e
		r = i
		goto b
	}
	kJ = int32(*(*uint16)(unsafe.Add(a, uint32(s+kH<<1)+4)))
	if uint32((kJ+8192)&65535) < 64512 {
		h = d
		o = n
		l = k
		q = c5
		p = e
		r = i
		goto b
	}
	if kJ+kI<<10+-56613888 != kG {
		h = d
		o = n
		l = k
		q = c5
		p = e
		r = i
		goto b
	}
	c = c + 2
	f = f + 5
	g = 0
	goto a
ht:
	e2 = i + -1
	a8 = dP + e2*24
	kx = *(*int32)(unsafe.Add(a, uint32(a8)+8))
	ky = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	qs = *(*int32)(unsafe.Add(a, uint32(a8)+20))
	if qs == 0 {
		goto hK
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(a8)+12))
	if d <= e3 {
		kF = d
		goto hL
	}
	qt = 0
	c2 = *(*int32)(unsafe.Add(a, _consts[1]))
	sa = *(*float64)(unsafe.Add(a, _consts[59]))
	c3 = base.I32_trunc_sat_f64_u(sa) + d<<3 + -8
	kz = d
hM:
	kA = 2147483647
	if uint32(c3) < uint32(kA) {
		goto hN
	}
	kB = kA
hO:
	kC = c2 + kB
	e4 = *(*int32)(unsafe.Add(a, uint32(kC)+4))
	c4 = *(*int32)(unsafe.Add(a, uint32(kC)))
	if 65535 < c4 {
		goto hP
	}
	*(*int32)(unsafe.Add(a, uint32(c2+br+c4<<2))) = e4
aI:
	kE = kz + -1
	if e3 < kE {
		c3 = c3 + -8
		kz = kE
		goto hM
	}
	kF = e3
hL:
	h = kF
	o = n
	l = k
	q = ky
	p = kx
	r = e2
	goto b
hs:
	qn = int32(*(*uint8)(unsafe.Add(a, uint32(j)+2)))
	qo = *(*int32)(unsafe.Add(a, uint32(j)+3))
	a7 = dP + i*24
	qp = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	*(*int32)(unsafe.Add(a, uint32(a7)+20)) = qp
	*(*int32)(unsafe.Add(a, uint32(a7)+16)) = qo
	*(*int32)(unsafe.Add(a, uint32(a7)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(a7)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(a7)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(a7))) = c
	kt = e + 1
	qq = *(*int32)(unsafe.Add(a, _consts[56]))
	if kt*20 <= qq {
		goto hQ
	}
	Fn1599(m, b+208, e)
	a = m.M
	qr = m.ExcPending
	if qr != 0 {
		goto d
	}
hQ:
	r9 = *(*float64)(unsafe.Add(a, _consts[57]))
	ku = e*20 + base.I32_trunc_sat_f64_u(r9)
	kv = 2147483647
	if uint32(ku) < uint32(kv) {
		goto hR
	}
	kw = kv
hS:
	e1 = t + kw
	*(*int32)(unsafe.Add(a, uint32(e1)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(e1)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(e1))) = 3
	gq = 1
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = gq
	if qn&255 != 0 {
		goto hT
	}
	dF = float64(0)
hU:
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = dF
	n = dF
	k = gq
	f = f + 7
	g = base.I32_trunc_sat_f64_s(dF)
	e = kt
	i = i + 1
	goto a
hr:
	na = float64(0)
	if c < 1 {
		cj = na
		goto t
	}
	r7 = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.F64_eq(r7, float64(0)) != 0 {
		goto hV
	}
	qi = int32(*(*uint16)(unsafe.Add(a, uint32(s+c<<1+2))))
	aK = base.F64_convert_i32_u(qi)
hW:
	if base.F64_gt(aK, float64(-2.147483649e+09)) == 0 {
		goto aJ
	}
	if base.F64_lt(aK, float64(2.147483648e+09)) == 0 {
		goto aJ
	}
	Q = base.I32_trunc_sat_f64_s(aK)
hX:
	if Q < 97 {
		goto hY
	}
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 2
	if uint32(Q) < 123 {
		goto hZ
	}
	fY = float64(0)
h0:
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = fY
	j7 = 0
	nb = fY
h1:
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = 2
	if uint32(Q) < 58 {
		goto h2
	}
	f1 = float64(0)
h3:
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = f1
	aL = f1
	j8 = j7
	aM = nb
h4:
	if base.F64_gt(aM, float64(-2.147483649e+09)) == 0 {
		goto aK
	}
	if base.F64_lt(aM, float64(2.147483648e+09)) == 0 {
		goto aK
	}
	kb = base.I32_trunc_sat_f64_s(aM)
h5:
	if base.F64_gt(aL, float64(-2.147483649e+09)) == 0 {
		goto aL
	}
	if base.F64_lt(aL, float64(2.147483648e+09)) == 0 {
		goto aL
	}
	ke = base.I32_trunc_sat_f64_s(aL)
h6:
	kf = kb | (j8 | base.B2i32(Q == 95)) | ke
	f2 = base.F64_convert_i32_s(kf)
	if dM == 0 {
		cj = f2
		goto t
	}
	if kf != 0 {
		cj = f2
		goto t
	}
	if uint32(u) < 36 {
		cj = f2
		goto t
	}
	cj = base.F64_convert_i32_u(base.B2i32(Q == 383) | base.B2i32(Q == 8490))
t:
	if l2 <= c {
		ck = na
		goto u
	}
	r8 = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.F64_eq(r8, float64(0)) != 0 {
		goto h7
	}
	qk = int32(*(*uint16)(unsafe.Add(a, uint32(s+c<<1)+4)))
	aN = base.F64_convert_i32_u(qk)
h8:
	if base.F64_gt(aN, float64(-2.147483649e+09)) == 0 {
		goto aM
	}
	if base.F64_lt(aN, float64(2.147483648e+09)) == 0 {
		goto aM
	}
	R = base.I32_trunc_sat_f64_s(aN)
h9:
	if R < 97 {
		goto ia
	}
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 2
	if uint32(R) < 123 {
		goto ib
	}
	f3 = float64(0)
ic:
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = f3
	kj = 0
	nc = f3
id:
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = 2
	if uint32(R) < 58 {
		goto ie
	}
	f6 = float64(0)
ig:
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = f6
	kk = kj
	aO = f6
	aP = nc
ih:
	if base.F64_gt(aP, float64(-2.147483649e+09)) == 0 {
		goto aN
	}
	if base.F64_lt(aP, float64(2.147483648e+09)) == 0 {
		goto aN
	}
	kn = base.I32_trunc_sat_f64_s(aP)
ii:
	if base.F64_gt(aO, float64(-2.147483649e+09)) == 0 {
		goto aO
	}
	if base.F64_lt(aO, float64(2.147483648e+09)) == 0 {
		goto aO
	}
	kq = base.I32_trunc_sat_f64_s(aO)
ij:
	kr = kn | (kk | base.B2i32(R == 95)) | kq
	f7 = base.F64_convert_i32_s(kr)
	if dM == 0 {
		ck = f7
		goto u
	}
	if kr != 0 {
		ck = f7
		goto u
	}
	if uint32(u) < 36 {
		ck = f7
		goto u
	}
	ck = base.F64_convert_i32_u(base.B2i32(R == 383) | base.B2i32(R == 8490))
u:
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = cj
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = ck
	bp = 2
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bp
	nw = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = nw
	nx = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = nx
	qm = Fn3801(m, b+144, b+128)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bp
	if qm&-3 != 0 {
		goto ik
	}
	cl = float64(1)
il:
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = cl
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_convert_i32_u(base.B2i32(u == 24) | base.B2i32(u == 36))
	dK = 2
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = dK
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dK
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = dK
	ny = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ny
	nz = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = nz
	ks = Fn3801(m, b+112, b+96)
	a = m.M
	if ks != 2 {
		goto im
	}
	h = d
	o = cl
	l = 2
	q = g
	p = e
	r = i
	goto b
hV:
	qj = int32(*(*uint8)(unsafe.Add(a, uint32(s+c+3))))
	aK = base.F64_convert_i32_u(qj)
	goto hW
aJ:
	if base.F64_lt(aK, float64(0)) != 0 {
		goto in
	}
	j4 = 2147483647
io:
	if base.F64_ne(aK, aK) != 0 {
		goto ip
	}
	j5 = j4
iq:
	Q = j5
	goto hX
in:
	j4 = -2147483648
	goto io
ip:
	j5 = 0
	goto iq
hY:
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = 2
	fZ = float64(0)
	if 47 < Q {
		goto ir
	}
	f0 = fZ
is:
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = f0
	j6 = base.B2i32(uint32(Q+-65) < 26)
	if Q < 48 {
		aL = f0
		j8 = j6
		aM = fZ
		goto h4
	}
	j7 = j6
	nb = fZ
	goto h1
hZ:
	fY = float64(1)
	goto h0
ir:
	f0 = float64(1)
	goto is
h2:
	f1 = float64(1)
	goto h3
aK:
	if base.F64_lt(aM, float64(0)) != 0 {
		goto it
	}
	j9 = 2147483647
iu:
	if base.F64_ne(aM, aM) != 0 {
		goto iv
	}
	ka = j9
iw:
	kb = ka
	goto h5
it:
	j9 = -2147483648
	goto iu
iv:
	ka = 0
	goto iw
aL:
	if base.F64_lt(aL, float64(0)) != 0 {
		goto ix
	}
	kc = 2147483647
iy:
	if base.F64_ne(aL, aL) != 0 {
		goto iz
	}
	kd = kc
iA:
	ke = kd
	goto h6
ix:
	kc = -2147483648
	goto iy
iz:
	kd = 0
	goto iA
h7:
	ql = int32(*(*uint8)(unsafe.Add(a, uint32(s+c)+4)))
	aN = base.F64_convert_i32_u(ql)
	goto h8
aM:
	if base.F64_lt(aN, float64(0)) != 0 {
		goto iB
	}
	kg = 2147483647
iC:
	if base.F64_ne(aN, aN) != 0 {
		goto iD
	}
	kh = kg
iE:
	R = kh
	goto h9
iB:
	kg = -2147483648
	goto iC
iD:
	kh = 0
	goto iE
ia:
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = 2
	f4 = float64(0)
	if 47 < R {
		goto iF
	}
	f5 = f4
iG:
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = f5
	ki = base.B2i32(uint32(R+-65) < 26)
	if R < 48 {
		kk = ki
		aO = f5
		aP = f4
		goto ih
	}
	kj = ki
	nc = f4
	goto id
ib:
	f3 = float64(1)
	goto ic
iF:
	f5 = float64(1)
	goto iG
ie:
	f6 = float64(1)
	goto ig
aN:
	if base.F64_lt(aP, float64(0)) != 0 {
		goto iH
	}
	kl = 2147483647
iI:
	if base.F64_ne(aP, aP) != 0 {
		goto iJ
	}
	km = kl
iK:
	kn = km
	goto ii
iH:
	kl = -2147483648
	goto iI
iJ:
	km = 0
	goto iK
aO:
	if base.F64_lt(aO, float64(0)) != 0 {
		goto iL
	}
	ko = 2147483647
iM:
	if base.F64_ne(aO, aO) != 0 {
		goto iN
	}
	kp = ko
iO:
	kq = kp
	goto ij
iL:
	ko = -2147483648
	goto iM
iN:
	kp = 0
	goto iO
ik:
	cl = float64(0)
	goto il
im:
	if ks == 0 {
		h = d
		o = cl
		l = 2
		q = g
		p = e
		r = i
		goto b
	}
	n = cl
	k = 2
	f = f + 1
	goto a
hR:
	kw = ku
	goto hS
hT:
	dF = float64(1)
	goto hU
hK:
	qu = *(*int32)(unsafe.Add(a, uint32(a8)+16))
	qv = *(*int32)(unsafe.Add(a, uint32(a8)))
	c = qv
	f = qu
	g = ky
	e = kx
	i = e2
	goto a
hN:
	kB = c3
	goto hO
hP:
	kD = c4 << 2
	if !(131071 < uint32(c4)) {
		*(*int32)(unsafe.Add(a, uint32(c2+dO+kD)+uint32(_consts[66]))) = e4
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(c2+gy+kD)+uint32(_consts[67]))) = e4
	goto aI
hJ:
	e5 = c + -2
	if e5 < 0 {
		h = d
		o = n
		l = k
		q = g
		p = e
		r = i
		goto b
	}
	kK = int32(*(*uint16)(unsafe.Add(a, uint32(s+e5<<1)+4)))
	if kK&64512 != 55296 {
		h = d
		o = n
		l = k
		q = g
		p = e
		r = i
		goto b
	}
	kL = int32(*(*uint16)(unsafe.Add(a, uint32(s+c<<1+2))))
	if uint32((kL+8192)&65535) < 64512 {
		h = d
		o = n
		l = k
		q = g
		p = e
		r = i
		goto b
	}
	if kL+kK<<10+-56613888 != kG {
		h = d
		o = n
		l = k
		q = g
		p = e
		r = i
		goto b
	}
	c = e5
	f = f + 5
	goto a
hG:
	kQ = kO
	goto hH
gx:
	af = base.F64_convert_i32_u(int32(uint32(c-a9) >> 31))
	goto gA
gy:
	nd = float64(1)
	goto gz
gB:
	kT = a9
	goto gC
gE:
	qG = int32(*(*uint8)(unsafe.Add(a, uint32(s+ba)+4)))
	aQ = base.F64_convert_i32_u(qG)
	goto gF
aC:
	if base.F64_lt(aQ, float64(0)) != 0 {
		goto iP
	}
	kW = 2147483647
iQ:
	if base.F64_ne(aQ, aQ) != 0 {
		goto iR
	}
	kX = kW
iS:
	aE = kX
	goto gG
iP:
	kW = -2147483648
	goto iQ
iR:
	kX = 0
	goto iS
gH:
	qI = int32(*(*uint8)(unsafe.Add(a, uint32(s+bb)+4)))
	aR = base.F64_convert_i32_u(qI)
	goto gI
aD:
	if base.F64_lt(aR, float64(0)) != 0 {
		goto iT
	}
	kY = 2147483647
iU:
	if base.F64_ne(aR, aR) != 0 {
		goto iV
	}
	kZ = kY
iW:
	aF = kZ
	goto gJ
iT:
	kY = -2147483648
	goto iU
iV:
	kZ = 0
	goto iW
gK:
	if !(4294966272 <= uint32(aE+-56320)) {
		x = aE
		bX = 1
		goto p
	}
	if !(ba+1 < bW) {
		x = aE
		bX = 1
		goto p
	}
	k1 = 1
	k2 = int32(*(*uint16)(unsafe.Add(a, uint32(s+ba<<(uint(k1)%32)+6))))
	if k2&64512 != 56320 {
		x = aE
		bX = k1
		goto p
	}
	x = aE<<10 + k2 + -56613888
	bX = 2
	goto p
gM:
	k5 = 34166984
	goto gN
gO:
	k6 = 34166968
	goto gP
gQ:
	k7 = k6
	goto gR
gY:
	if lc == 0 {
		bZ = x
		goto r
	}
	qO = 0
	qP = *(*int32)(unsafe.Add(a, _consts[1]))
	lg = qO
	lh = qP
	goto g4
gS:
	k9 = 34169412
	goto gT
gU:
	la = 34169408
	goto gV
gW:
	lb = la
	goto gX
g0:
	c7 = e9
	goto g1
g2:
	fd = fb + -1
	goto g3
aE:
	sf = Fn3843(m, nf, ng)
	a = m.M
	nh = sf
	goto g5
g6:
	lj = 34166984
	goto g7
g8:
	lk = 34166968
	goto g9
ha:
	ll = lk
	goto hb
hi:
	if lq == 0 {
		b0 = y
		goto s
	}
	qY = 0
	qZ = *(*int32)(unsafe.Add(a, _consts[1]))
	lu = qY
	lv = qZ
	goto ho
hc:
	ln = 34169412
	goto hd
he:
	lo = 34169408
	goto hf
hg:
	lp = lo
	goto hh
hk:
	c9 = fh
	goto hl
hm:
	fl = fj + -1
	goto hn
aF:
	sh = Fn3843(m, ni, nj)
	a = m.M
	nk = sh
	goto hp
hq:
	c = c - a9
	n = af
	k = 2
	f = aD
	goto a
dm:
	lF = lD
	goto dn
do:
	dH = float64(4)
	goto dp
bR:
	if fq <= bH {
		c = df
		n = f9
		k = 1
		f = cR
		goto a
	}
	lH = e + 1
	q5 = *(*int32)(unsafe.Add(a, _consts[56]))
	if lH*20 <= q5 {
		goto iX
	}
	Fn1599(m, b+208, e)
	a = m.M
	q6 = m.ExcPending
	if q6 != 0 {
		goto d
	}
iX:
	sj = *(*float64)(unsafe.Add(a, _consts[57]))
	lI = e*20 + base.I32_trunc_sat_f64_u(sj)
	lJ = 2147483647
	if uint32(lI) < uint32(lJ) {
		goto iY
	}
	lK = lJ
iZ:
	b2 = t + lK
	*(*int32)(unsafe.Add(a, uint32(b2)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(b2)+12)) = df
	*(*int32)(unsafe.Add(a, uint32(b2)+8)) = lG
	*(*int32)(unsafe.Add(a, uint32(b2)+4)) = cR
	nm = float64(0)
	if base.F64_ne(fW, nm) != 0 {
		goto i0
	}
	dI = nm
i1:
	*(*int32)(unsafe.Add(a, uint32(b2))) = ai + 1 | base.I32_wrap_i64(base.I64_trunc_sat_f64_s(dI))
	gs = 1
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = gs
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = dI
	c = df
	n = dI
	k = gs
	f = cR
	e = lH
	goto a
iY:
	lK = lI
	goto iZ
i0:
	dI = float64(4)
	goto i1
bw:
	lL = 0
	lM = c - ah
	if lM < lL {
		goto aP
	}
	if l2 <= lM {
		goto aP
	}
	sk = *(*float64)(unsafe.Add(a, uint32(l4)))
	sl = *(*float64)(unsafe.Add(a, uint32(l3)))
	fr = 1
	fs = -1
	if ah != 0 {
		goto i2
	}
	dh = fr
i3:
	lN = 0
	di = s + gA + (c<<(uint(fr)%32) - ah<<(uint(fr)%32))
	ap = lN
	aa = c
	bc = c
i4:
	if base.F64_eq(sl, float64(0)) != 0 {
		goto i5
	}
	q7 = int32(*(*uint16)(unsafe.Add(a, uint32(di+-2))))
	z = base.F64_convert_i32_u(q7)
i6:
	if base.F64_gt(z, float64(-2.147483649e+09)) == 0 {
		goto aQ
	}
	if base.F64_lt(z, float64(2.147483648e+09)) == 0 {
		goto aQ
	}
	b3 = base.I32_trunc_sat_f64_s(z)
i7:
	if u != 7 {
		goto i8
	}
	if b3 == ar {
		goto i9
	}
	ab = ap
	ac = aa
	W = z
	ad = bc
	goto e
bu:
	dg = 2147483647
	goto bv
aP:
	ab = lL
	ac = c
	W = dB
	ad = c
	goto e
i2:
	dh = fs
	goto i3
ja:
	ab = dg
	ac = b4
	W = z
	ad = b5
	goto e
i5:
	q8 = int32(*(*uint8)(unsafe.Add(a, uint32(s-ah+aa+4))))
	z = base.F64_convert_i32_u(q8)
	goto i6
aQ:
	if base.F64_lt(z, float64(0)) != 0 {
		goto jb
	}
	lO = 2147483647
jc:
	if base.F64_ne(z, z) != 0 {
		goto jd
	}
	lP = lO
je:
	b3 = lP
	goto i7
jb:
	lO = -2147483648
	goto jc
jd:
	lP = 0
	goto je
I:
	b4 = aa + dh
	if bu+fs == ap {
		goto jf
	}
	b5 = bc
jg:
	if dg+fs == ap {
		goto ja
	}
	ft = ap + 1
	lQ = dh - ah + aa
	if lQ < 0 {
		ab = ft
		ac = b4
		W = z
		ad = b5
		goto e
	}
	if l2 <= lQ {
		ab = ft
		ac = b4
		W = z
		ad = b5
		goto e
	}
	di = di + dh<<1
	ap = ft
	aa = b4
	bc = b5
	goto i4
i8:
	if b3 <= 255 {
		goto jh
	}
	ab = ap
	ac = aa
	W = z
	ad = bc
	goto e
i9:
	if base.F64_eq(sk, float64(0))|base.B2i32(uint32(ar+-56320) < 4294966272)|base.B2i32(l2 <= lN-ah+aa+1) != 0 {
		goto I
	}
	q9 = int32(*(*uint16)(unsafe.Add(a, uint32(di))))
	if q9&64512 != 56320 {
		goto I
	}
	ab = ap
	ac = aa
	W = z
	ad = bc
	goto e
jh:
	ra = int32(*(*uint8)(unsafe.Add(a, uint32(t+dQ+b3>>3))))
	if int32(uint32(ra)>>(uint(b3&7)%32))&1 != 0 {
		goto I
	}
	ab = ap
	ac = aa
	W = z
	ad = bc
	goto e
jf:
	b5 = b4
	goto jg
br:
	gt = 1
	if fu <= bu {
		c = dj
		n = dJ
		k = gt
		f = cw
		goto a
	}
	lS = e + 1
	rb = *(*int32)(unsafe.Add(a, _consts[56]))
	if lS*20 <= rb {
		goto ji
	}
	Fn1599(m, b+208, e)
	a = m.M
	rc = m.ExcPending
	if rc != 0 {
		goto d
	}
ji:
	sm = *(*float64)(unsafe.Add(a, _consts[57]))
	lT = e*20 + base.I32_trunc_sat_f64_u(sm)
	lU = 2147483647
	if uint32(lT) < uint32(lU) {
		goto jj
	}
	lV = lU
jk:
	b6 = t + lV
	*(*int32)(unsafe.Add(a, uint32(b6)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(b6)+12)) = dj
	*(*int32)(unsafe.Add(a, uint32(b6)+8)) = lR
	*(*int32)(unsafe.Add(a, uint32(b6)+4)) = cw
	*(*int32)(unsafe.Add(a, uint32(b6))) = ah + 1
	c = dj
	n = dJ
	k = gt
	f = cw
	e = lS
	goto a
jj:
	lV = lT
	goto jk
bs:
	nn = *(*float64)(unsafe.Add(a, uint32(l3)))
	sn = *(*float64)(unsafe.Add(a, uint32(l4)))
	so = *(*float64)(unsafe.Add(a, _consts[57]))
	bd = q
	be = r
	bf = p
aR:
	aq = bf + -1
	lW = aq*20 + base.I32_trunc_sat_f64_u(so)
	lX = 2147483647
	if uint32(lW) < uint32(lX) {
		goto jl
	}
	lY = lX
jm:
	w = t + lY
	dk = *(*int32)(unsafe.Add(a, uint32(w)))
	if dk != 0 {
		goto jn
	}
	fv = *(*int32)(unsafe.Add(a, uint32(w)+16))
	if h <= fv {
		me = h
		goto jo
	}
	sp = *(*float64)(unsafe.Add(a, _consts[59]))
	lZ = h
	dl = base.I32_trunc_sat_f64_u(sp) + h<<3 + -8
jp:
	l9 = 2147483647
	if uint32(dl) < uint32(l9) {
		goto jq
	}
	ma = l9
jr:
	mb = t + ma
	fw = *(*int32)(unsafe.Add(a, uint32(mb)+4))
	dm = *(*int32)(unsafe.Add(a, uint32(mb)))
	if 65535 < dm {
		goto js
	}
	*(*int32)(unsafe.Add(a, uint32(X+dm<<2))) = fw
aS:
	md = lZ + -1
	if fv < md {
		lZ = md
		dl = dl + -8
		goto jp
	}
	me = fv
jo:
	rd = *(*int32)(unsafe.Add(a, uint32(w)+4))
	re = *(*int32)(unsafe.Add(a, uint32(w)+8))
	d = me
	c = re
	n = o
	k = l
	f = rd
	g = bd
	e = aq
	i = be
	goto a
jn:
	fx = dk & 3
	if 1 < uint32(fx+-1) {
		goto jt
	}
	bg = *(*int32)(unsafe.Add(a, uint32(w)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if bg == ae {
		goto aT
	}
	fy = 1
	mf = base.B2i32(fx == fy)
	if fx != fy {
		fG = fy
		fH = mf
		goto aU
	}
	fz = *(*int32)(unsafe.Add(a, uint32(w)+4))
	b7 = gz + fz
ju:
	mg = int32(*(*uint8)(unsafe.Add(a, uint32(b7))))
	if mg == 18 {
		goto jv
	}
	switch mg + -1 {
	case 0:
		goto jw
	case 1:
		goto jx
	default:
	}
	fG = -1
	fH = 1
aU:
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 1
	F = bg + fG
	no = base.F64_convert_i32_s(F)
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = no
	if dk&4 == 0 {
		aG = F
		goto j
	}
	if base.F64_eq(nn, float64(0)) != 0 {
		aG = F
		goto j
	}
	if fH == 0 {
		goto jy
	}
	fI = F + -1
	if fI < 0 {
		aG = F
		goto j
	}
	rk = int32(*(*uint16)(unsafe.Add(a, uint32(s+F<<1)+4)))
	if uint32((rk+8192)&65535) < 64512 {
		goto jz
	}
	mo = fI
jA:
	rl = int32(*(*uint16)(unsafe.Add(a, uint32(s+fI<<1)+4)))
	if rl&64512 != 55296 {
		goto jB
	}
	mp = mo
jC:
	aG = mp
j:
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = aG
	fJ = *(*int32)(unsafe.Add(a, uint32(w)+16))
	if h <= fJ {
		my = h
		goto jD
	}
	sr = *(*float64)(unsafe.Add(a, _consts[59]))
	ms = h
	dr = base.I32_trunc_sat_f64_u(sr) + h<<3 + -8
jE:
	mt = 2147483647
	if uint32(dr) < uint32(mt) {
		goto jF
	}
	mu = mt
jG:
	mv = t + mu
	fK = *(*int32)(unsafe.Add(a, uint32(mv)+4))
	ds = *(*int32)(unsafe.Add(a, uint32(mv)))
	if 65535 < ds {
		goto jH
	}
	*(*int32)(unsafe.Add(a, uint32(X+ds<<2))) = fK
aV:
	mx = ms + -1
	if fJ < mx {
		ms = mx
		dr = dr + -8
		goto jE
	}
	my = fJ
jD:
	ro = *(*int32)(unsafe.Add(a, uint32(w)+4))
	d = my
	c = aG
	n = no
	k = 1
	f = ro
	g = bd
	e = bf
	i = be
	goto a
jl:
	lY = lW
	goto jm
jq:
	ma = dl
	goto jr
js:
	mc = dm << 2
	if !(131071 < uint32(dm)) {
		*(*int32)(unsafe.Add(a, uint32(Y+mc)+uint32(_consts[66]))) = fw
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(D+mc)+uint32(_consts[67]))) = fw
	goto aS
aT:
	if aq != 0 {
		bf = aq
		goto aR
	}
	goto bt
jt:
	if dk != 3 {
		goto jI
	}
	fL = *(*int32)(unsafe.Add(a, uint32(w)+8))
	bj = dP + fL*24
	rp = *(*int32)(unsafe.Add(a, uint32(bj)+20))
	if rp == 0 {
		goto jJ
	}
	rq = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	rr = *(*int32)(unsafe.Add(a, uint32(bj)))
	fM = *(*int32)(unsafe.Add(a, uint32(bj)+12))
	if h <= fM {
		mF = h
		goto jK
	}
	ss = *(*float64)(unsafe.Add(a, _consts[59]))
	mz = h
	dt = base.I32_trunc_sat_f64_u(ss) + h<<3 + -8
jL:
	mA = 2147483647
	if uint32(dt) < uint32(mA) {
		goto jM
	}
	mB = mA
jN:
	mC = t + mB
	fN = *(*int32)(unsafe.Add(a, uint32(mC)+4))
	du = *(*int32)(unsafe.Add(a, uint32(mC)))
	if 65535 < du {
		goto jO
	}
	*(*int32)(unsafe.Add(a, uint32(X+du<<2))) = fN
aW:
	mE = mz + -1
	if fM < mE {
		mz = mE
		dt = dt + -8
		goto jL
	}
	mF = fM
jK:
	rs = *(*int32)(unsafe.Add(a, uint32(bj)+16))
	d = mF
	c = rr
	n = o
	k = l
	f = rs
	g = rq
	e = aq
	i = fL
	goto a
aX:
	if base.F64_eq(sn, float64(0)) != 0 {
		goto aY
	}
	if bh&64512 != 56320 {
		goto aY
	}
	fG = -1
	fH = mf
	goto aU
jx:
	rg = int32(*(*uint16)(unsafe.Add(a, uint32(b7+1))))
	bh = rg
	goto aX
jw:
	rf = int32(*(*uint8)(unsafe.Add(a, uint32(b7+1))))
	bh = rf
	goto aX
jv:
	b7 = b7 + 4
	goto ju
aY:
	dn = bg + -1
	if base.F64_eq(nn, float64(0)) != 0 {
		goto jP
	}
	if dn < ae {
		S = dn
		goto i
	}
	fA = s + 2 + bg<<1
	fB = dn
jQ:
	rh = int32(*(*uint16)(unsafe.Add(a, uint32(fA))))
	if bh == rh {
		S = fB
		goto i
	}
	fC = fB + -1
	if ae <= fC {
		fA = fA + -2
		fB = fC
		goto jQ
	}
	S = fC
i:
	if S < ae {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = S
	fE = *(*int32)(unsafe.Add(a, uint32(w)+16))
	if h <= fE {
		d = h
		c = S
		n = o
		k = l
		f = fz
		g = bd
		e = bf
		i = be
		goto a
	}
	sq = *(*float64)(unsafe.Add(a, _consts[59]))
	mi = h
	dp = base.I32_trunc_sat_f64_u(sq) + h<<3 + -8
jR:
	mj = 2147483647
	if uint32(dp) < uint32(mj) {
		goto jS
	}
	mk = mj
jT:
	ml = t + mk
	fF = *(*int32)(unsafe.Add(a, uint32(ml)+4))
	dq = *(*int32)(unsafe.Add(a, uint32(ml)))
	if 65535 < dq {
		goto jU
	}
	*(*int32)(unsafe.Add(a, uint32(X+dq<<2))) = fF
aZ:
	mn = mi + -1
	if fE < mn {
		mi = mn
		dp = dp + -8
		goto jR
	}
	d = fE
	c = S
	n = o
	k = l
	f = fz
	g = bd
	e = bf
	i = be
	goto a
jP:
	if !(uint32(bh) < 256) {
		S = ae + -1
		goto i
	}
	if bg+-4 < ae {
		b8 = dn
		goto a0
	}
	bi = bg
jV:
	ri = *(*int32)(unsafe.Add(a, uint32(s+bi)))
	mh = ri ^ bh*16843009
	if (mh^-1)&(mh+-16843009)&-2139062144 != 0 {
		goto jW
	}
	if ae <= bi+-8 {
		bi = bi + -4
		goto jV
	}
	b8 = bi + -5
a0:
	if b8 < ae {
		S = b8
		goto i
	}
	do = b8
jX:
	rj = int32(*(*uint8)(unsafe.Add(a, uint32(Z+do))))
	if bh == rj {
		S = do
		goto i
	}
	fD = do + -1
	if ae <= fD {
		do = fD
		goto jX
	}
	S = fD
	goto i
jW:
	b8 = bi + -1
	goto a0
jS:
	mk = dp
	goto jT
jU:
	mm = dq << 2
	if !(131071 < uint32(dq)) {
		*(*int32)(unsafe.Add(a, uint32(Y+mm)+uint32(_consts[66]))) = fF
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(D+mm)+uint32(_consts[67]))) = fF
	goto aZ
jy:
	if l2 <= F {
		aG = F
		goto j
	}
	mq = s + F<<1
	rm = int32(*(*uint16)(unsafe.Add(a, uint32(mq+2))))
	mr = 64512
	rn = int32(*(*uint16)(unsafe.Add(a, uint32(mq)+4)))
	aG = F + base.B2i32(rm&mr == 55296)&base.B2i32(rn&mr == 56320)
	goto j
jz:
	mo = F
	goto jA
jB:
	mp = F
	goto jC
jF:
	mu = dr
	goto jG
jH:
	mw = ds << 2
	if !(131071 < uint32(ds)) {
		*(*int32)(unsafe.Add(a, uint32(Y+mw)+uint32(_consts[66]))) = fK
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(D+mw)+uint32(_consts[67]))) = fK
	goto aV
jI:
	fO = *(*int32)(unsafe.Add(a, uint32(w)+16))
	if fO < h {
		goto jY
	}
	dx = h
jZ:
	mM = *(*int32)(unsafe.Add(a, uint32(w)+12))
	mN = *(*int32)(unsafe.Add(a, uint32(w)+8))
	mO = dx + 1
	ru = *(*int32)(unsafe.Add(a, _consts[58]))
	if mO<<3 <= ru {
		goto j0
	}
	mP = b + 208
	fQ = dx << 3
	mQ = fQ + 8
	fR = *(*int32)(unsafe.Add(a, _consts[58]))
	if mQ <= fR {
		goto j1
	}
	if fR != 0 {
		goto j2
	}
	cn = float64(4096)
j3:
	if base.F64_gt(cn, float64(-2.147483649e+09)) == 0 {
		goto a1
	}
	if base.F64_lt(cn, float64(2.147483648e+09)) == 0 {
		goto a1
	}
	mR = base.I32_trunc_sat_f64_s(cn)
j4:
	aH = mR
j5:
	if aH < mQ {
		aH = aH << 1
		goto j5
	}
	if uint32(aH) < 8193 {
		goto j6
	}
	rw = Fn3696(m, aH, 0)
	a = m.M
	b9 = rw
J:
	mT = 2147483647
	if uint32(b9) < uint32(mT) {
		goto j7
	}
	fT = mT
j8:
	np = *(*float64)(unsafe.Add(a, _consts[59]))
	if base.F64_eq(np, float64(0)) != 0 {
		goto a2
	}
	if fQ == 0 {
		goto a2
	}
	mU = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryCopy(m, mU+fT, mU+base.I32_trunc_sat_f64_u(np), fQ)
a2:
	*(*int64)(unsafe.Add(a, _consts[60])) = 195
	rE = 0
	*(*float64)(unsafe.Add(a, _consts[59])) = base.F64_convert_i32_u(fT)
	*(*int32)(unsafe.Add(a, _consts[58])) = aH
j1:
	gu = 0
	*(*int64)(unsafe.Add(a, uint32(mP)+8)) = gu
	*(*int64)(unsafe.Add(a, uint32(mP))) = gu
j0:
	su = *(*float64)(unsafe.Add(a, _consts[59]))
	mV = dx<<3 + base.I32_trunc_sat_f64_u(su)
	mW = 2147483647
	if uint32(mV) < uint32(mW) {
		goto j9
	}
	mX = mW
ka:
	mY = t + mX
	*(*int32)(unsafe.Add(a, uint32(mY))) = mM + 131072
	mZ = D + mM<<2
	rF = *(*int32)(unsafe.Add(a, uint32(mZ)))
	*(*int32)(unsafe.Add(a, uint32(mY)+4)) = rF
	*(*int32)(unsafe.Add(a, uint32(mZ))) = mN
	rG = *(*int32)(unsafe.Add(a, uint32(w)+4))
	d = mO
	c = mN
	n = o
	k = l
	f = rG
	g = bd
	e = aq
	i = be
	goto a
jJ:
	rt = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	if aq != 0 {
		bd = rt
		be = fL
		bf = aq
		goto aR
	}
	dz = -1
	goto w
jM:
	mB = dt
	goto jN
jO:
	mD = du << 2
	if !(131071 < uint32(du)) {
		*(*int32)(unsafe.Add(a, uint32(Y+mD)+uint32(_consts[66]))) = fN
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(D+mD)+uint32(_consts[67]))) = fN
	goto aW
jY:
	st = *(*float64)(unsafe.Add(a, _consts[59]))
	mG = h
	dv = base.I32_trunc_sat_f64_u(st) + h<<3 + -8
kb:
	mH = 2147483647
	if uint32(dv) < uint32(mH) {
		goto kc
	}
	mI = mH
kd:
	mJ = t + mI
	fP = *(*int32)(unsafe.Add(a, uint32(mJ)+4))
	dw = *(*int32)(unsafe.Add(a, uint32(mJ)))
	if 65535 < dw {
		goto ke
	}
	*(*int32)(unsafe.Add(a, uint32(X+dw<<2))) = fP
a3:
	mL = mG + -1
	if fO < mL {
		mG = mL
		dv = dv + -8
		goto kb
	}
	dx = fO
	goto jZ
kc:
	mI = dv
	goto kd
ke:
	mK = dw << 2
	if !(131071 < uint32(dw)) {
		*(*int32)(unsafe.Add(a, uint32(Y+mK)+uint32(_consts[66]))) = fP
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(D+mK)+uint32(_consts[67]))) = fP
	goto a3
a1:
	rv = Fn3683(m, cn)
	a = m.M
	mR = rv
	goto j4
j2:
	cn = base.F64_convert_i32_s(fR)
	goto j3
j6:
	mS = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aH+7)>>3))+uint32(_consts[61]))))
	dy = int32(*(*uint16)(unsafe.Add(a, uint32(mS<<1)+uint32(_consts[62]))))
	fS = mS * 12
	bk = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[63])))
	rx = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[64])))
	if uint32(rx) <= uint32(bk) {
		goto kf
	}
	*(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[63]))) = bk + dy
	ry = 0
	rz = *(*int32)(unsafe.Add(a, _consts[65]))
	rA = 254
	*(*uint8)(unsafe.Add(a, uint32(rz+int32(uint32(bk)>>4)))) = uint8(rA)
	if dy == ry {
		b9 = bk
		goto J
	}
	rB = 0
	rC = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, rC+bk, rB, dy)
	b9 = bk
	goto J
kf:
	rD = Fn3696(m, dy, 0)
	a = m.M
	b9 = rD
	goto J
j7:
	fT = b9
	goto j8
j9:
	mX = mV
	goto ka
}
func Fn2393(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var bQ, b, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4 int32
	var e, f, g, h, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce, cf, cg int32
	var i, j, k, l, n, ch, ci, cj, ck, cl, cm, cn, co, o, cp, cq int32
	var cr, cs, ct, cu, cv, cw, cx, cy, cz, cA, cB, cC, cD, cE, p, cF int32
	var cG, cH, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU, q int32
	var cV, cW, cX, cY, cZ, c0, c1, c2, r, c3, c4, c5, c6, c7, c8, c9 int32
	var da, db, dc, dd, de, s, df, dg, dh, di, dj, dk, dl, dm, t, dn int32
	var do, dp, dq, dr, ds, dt, du, u, v, dv, dw, dx, dy, dz, dA, dB int32
	var dC, dD, dE, dF, dG, dH, dI, dJ, dK, dL, dM, dN, dO, dP, dQ, dR int32
	var dS, dT, dU, dV, dW, dX, dY, dZ, d0, d1, d2, d3, d4, d5, d6, w int32
	var x, d7, d8, y, z, d9, ea, eb, A, ec, ed, ee, ef, B int32
	var C, D, eg, eh, ei, ej, ek, E, el, em, en, eo, ep, F, eq, er int64
	var es, et, eu, G, ev, ew, ex, ey, ez, H, eA, eB, eC, eD, eE, I int64
	var eF, eG, eH, eI, eJ, J, K, L, N, O, eK, eL, eM, eN, eO, P int64
	var eP, eQ, eR, eS, eT, Q, eU, eV, eW, eX, eY, R, eZ, e0, e1, e2 int64
	var e3, S, T, e4, e5, e6, e7, e8, U, e9, fa, fb, fc, fd, V, W int64
	var X, Y, Z, aa, fe, ff, fg, fh, fi, ab, fj, fk, fl, fm, fn, ac int64
	var fo, fp, fq, fr, fs, ad, ft, fu, fv, fw, fx, ae, af, fy, fz, fA int64
	var fB, fC, ag, fD, fE, fF, fG, fH, ah, fI, fJ, fK, fL, fM, ai, fN int64
	var fO, fP, fQ, fR, aj, fS, fT, fU, fV, fW, ak, fX, fY, fZ, f0, f1 int64
	var al, f2, f3, f4, f5, f6, am, f7, f8, f9, ga, gb, an, ao, gc, gd int64
	var ge, gf, gg, ap, gh, gi, gj, gk, gl, aq, gm, gn, gp, gq, gr, ar int64
	var gs, gt, gu, gv, gw, as, gx, gy, gz, gA, gB, at, gC, gD, gE, gF int64
	var gG, au, gH, gI, gJ, gK, gL, av, gM, gN, gO, gP, gQ, aw, ax, gR int64
	var gS, gT, gU, gV, ay, gW, gX, gY, gZ, g0, az, g1, g2, g3, g4, g5 int64
	var aA, g6, g7, g8, g9, ha, aB, aC, aD, hb, hc, hd, he, hf, aE, hg int64
	var hh, hi, hj, hk, aF, hl, hm, hn, ho, hp, aG, hq, hr, hs, ht, hu int64
	var aH, hv, hw, hx, hy, hz, aI, hA, hB, hC, hD, hE, aJ, aK, hF, hG int64
	var hH, hI, hJ, aL, hK, hL, hM, hN, hO, aM, hP, hQ, hR, hS, hT, aN int64
	var hU, hV, hW, hX, hY, aO, aP, hZ, h0, h1, h2, h3, aQ, h4, h5, h6 int64
	var h7, h8, aR, h9, ia, ib, ic, id, aS, ie, ig, ih, ii, ij, aT, aU int64
	var aV, aW, ik, il, im, in, io, aX, ip, iq, ir, is, it, aY, iu, iv int64
	var iw, ix, iy, aZ, iz, iA, iB, iC, iD, a0, a1, iE, iF, iG, iH, iI int64
	var a2, iJ, iK, iL, iM, iN, a3, iO, iP, iQ, iR, iS, a4, iT, iU, iV int64
	var iW, iX, a5, iY, iZ, i0, i1, i2, a6, i3, i4, i5, i6, i7, a7, i8 int64
	var i9, ja, jb, jc, a8, jd, je, jf, jg, jh, a9, ba, bb, ji, jj, jk int64
	var jl, jm, bc, jn, jo, jp, jq, jr, bd, js, jt, ju, jv, jw, be, jx int64
	var jy, jz, jA, jB, bf, jC, jD, jE, jF, jG, bg, jH, jI, jJ, jK, jL int64
	var bh, jM, jN, jO, jP, jQ, bi, jR, jS, jT, jU, jV, bj, jW, jX, jY int64
	var jZ, j0, bk, j1, j2, j3, j4, j5, bl, j6, j7, j8, j9, ka, bm, kb int64
	var kc, kd, ke, kf int64
	var kg, kh, ki, kj, kk, kl, bn, bo, bp, bq, km, kn, ko, kp, br, kq float64
	var kr, bs, bt, bu, bv, bw, ks, kt, ku, kv, bx, kw, kx, ky, kz, kA float64
	var kB, kC, kD, by, kE, kF, kG, kH, kI, kJ, kK, kL, bz, kM, kN, kO float64
	var kP, bA, bB, kQ, kR, kS, kT, kU, kV, bC, kW, kX, kY, kZ, bD, k0 float64
	var k1, k2, k3, bE, bF, bG, k4, k5, k6, k7, bH, k8, k9, la, lb, lc float64
	var ld, le, lf, bI, bJ, lg, lh, li, lj, lk, ll, lm, ln, bK, bL, lo float64
	var bM, bN, lp, bO, c, bP, lq, lr, d float64
	bQ = m.G0
	b = bQ - 4432
	m.G0 = b
	if 33030144 <= uint32(b+2368) {
		goto R
	}
	bR = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(bR-(b+2368)) < 131073 {
		goto R
	}
	Fn1427(m, b+2368)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto b
	}
R:
	C = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = C
	*(*int64)(unsafe.Add(a, uint32(l0))) = C
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = 4649966615260037120
	D = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = D
	eg = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if eg != D {
		goto aE
	}
	kg = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.F64_ge(kg, float64(768)) != 0 {
		goto S
	}
l:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = 4652794559166676992
	F = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = F
	eq = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if eq != F {
		goto aF
	}
	ki = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.F64_ge(ki, float64(1155)) != 0 {
		goto T
	}
m:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = 4653982031724675072
	H = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = H
	eA = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if eA != H {
		goto aG
	}
	kk = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.F64_ge(kk, float64(1425)) != 0 {
		goto U
	}
d:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = 4654540583631585280
	O = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = O
	eK = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if eK != O {
		goto aH
	}
	km = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.F64_ge(km, float64(1552)) != 0 {
		goto V
	}
n:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = 4654800068375740416
	Q = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = Q
	eU = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if eU != Q {
		goto aI
	}
	ko = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.F64_ge(ko, float64(1611)) != 0 {
		goto W
	}
o:
	br = *(*float64)(unsafe.Add(a, uint32(l1)))
	S = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if S != 1 {
		goto aJ
	}
	if base.F64_ne(br, float64(1648)) != 0 {
		goto p
	}
	c = float64(1)
a:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = c
	bP = float64(0)
	if base.F64_gt(c, bP)|base.F64_lt(c, bP) != 0 {
		goto aK
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = 4696130710463840256
	bl = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = bl
	j6 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if j6 != bl {
		goto aL
	}
	lq = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.F64_ge(lq, float64(917760)) != 0 {
		goto X
	}
	d = float64(0)
Y:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = d
aK:
	m.G0 = b + 4432
	return
b:
	return
S:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = 4650942981585502208
	E = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = E
	el = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if el != E {
		goto aM
	}
	kh = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.F64_le(kh, float64(879)) == 0 {
		goto l
	}
	c = float64(1)
	goto a
aE:
	eh = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = ek
	bT = Fn3800(m, b+2352, b+2336)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto b
	}
	if 1 < uint32(bT) {
		goto l
	}
	goto S
aM:
	em = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = em
	en = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = ep
	bV = Fn3800(m, b+2320, b+2304)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto b
	}
	if 1 <= bV {
		goto l
	}
	c = float64(1)
	goto a
T:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = 4652820947445743616
	G = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = G
	ev = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if ev != G {
		goto aN
	}
	kj = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.F64_le(kj, float64(1161)) == 0 {
		goto m
	}
	c = float64(1)
	goto a
aF:
	er = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = er
	es = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = es
	et = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = eu
	bX = Fn3800(m, b+2288, b+2272)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto b
	}
	if 1 < uint32(bX) {
		goto m
	}
	goto T
aN:
	ew = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = ez
	bZ = Fn3800(m, b+2256, b+2240)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto b
	}
	if 1 <= bZ {
		goto m
	}
	c = float64(1)
	goto a
U:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = 4654219526236274688
	I = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = I
	eF = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if eF != I {
		goto aO
	}
	kl = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.F64_le(kl, float64(1479)) == 0 {
		goto d
	}
aP:
	bn = *(*float64)(unsafe.Add(a, uint32(l1)))
	J = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if J != 1 {
		goto aQ
	}
	e = base.F64_eq(bn, float64(1470))
aR:
	if e != 0 {
		goto d
	}
aS:
	bo = *(*float64)(unsafe.Add(a, uint32(l1)))
	K = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if K != 1 {
		goto aT
	}
	f = base.F64_eq(bo, float64(1472))
aU:
	if f != 0 {
		goto d
	}
aV:
	bp = *(*float64)(unsafe.Add(a, uint32(l1)))
	L = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if L != 1 {
		goto aW
	}
	g = base.F64_eq(bp, float64(1475))
aX:
	if g != 0 {
		goto d
	}
aY:
	bq = *(*float64)(unsafe.Add(a, uint32(l1)))
	N = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if N != 1 {
		goto aZ
	}
	h = base.F64_eq(bq, float64(1478))
a0:
	if h != 0 {
		goto d
	}
	c = float64(1)
	goto a
aG:
	eB = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = eE
	b1 = Fn3800(m, b+2224, b+2208)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto b
	}
	if 1 < uint32(b1) {
		goto d
	}
	goto U
aO:
	eG = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = eJ
	b3 = Fn3800(m, b+2192, b+2176)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto b
	}
	if 0 < b3 {
		goto d
	}
	goto aP
aQ:
	if base.I32_wrap_i64(J) != 1 {
		goto aS
	}
	e = base.B2i32(base.I32_trunc_sat_f64_u(bn) == 1470)
	goto aR
aT:
	if base.I32_wrap_i64(K) != 1 {
		goto aV
	}
	f = base.B2i32(base.I32_trunc_sat_f64_u(bo) == 1472)
	goto aU
aW:
	if base.I32_wrap_i64(L) != 1 {
		goto aY
	}
	g = base.B2i32(base.I32_trunc_sat_f64_u(bp) == 1475)
	goto aX
aZ:
	if base.I32_wrap_i64(N) != 1 {
		c = float64(1)
		goto a
	}
	h = base.B2i32(base.I32_trunc_sat_f64_u(bq) == 1478)
	goto a0
V:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = 4654584564096696320
	P = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = P
	eP = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if eP != P {
		goto a1
	}
	kn = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.F64_le(kn, float64(1562)) == 0 {
		goto n
	}
	c = float64(1)
	goto a
aH:
	eL = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = eO
	b5 = Fn3800(m, b+2160, b+2144)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto b
	}
	if 1 < uint32(b5) {
		goto n
	}
	goto V
a1:
	eQ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = eT
	b7 = Fn3800(m, b+2128, b+2112)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto b
	}
	if 1 <= b7 {
		goto n
	}
	c = float64(1)
	goto a
W:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = 4654888029305962496
	R = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = R
	eZ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if eZ != R {
		goto a2
	}
	kp = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.F64_le(kp, float64(1631)) == 0 {
		goto o
	}
	c = float64(1)
	goto a
aI:
	eV = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = eY
	b9 = Fn3800(m, b+2096, b+2080)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto b
	}
	if 1 < uint32(b9) {
		goto o
	}
	goto W
a2:
	e0 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = e3
	cb = Fn3800(m, b+2064, b+2048)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto b
	}
	if 1 <= cb {
		goto o
	}
	c = float64(1)
	goto a
p:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = 4655411396840783872
	T = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = T
	e4 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if e4 != T {
		goto a3
	}
	kq = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.F64_ge(kq, float64(1750)) != 0 {
		goto Z
	}
c:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = 4657284964654514176
	aa = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = aa
	fe = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if fe != aa {
		goto a4
	}
	ks = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.F64_ge(ks, float64(2304)) != 0 {
		goto aa
	}
q:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = 4657412508003336192
	ac = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = ac
	fo = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if fo != ac {
		goto a5
	}
	ku = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.F64_ge(ku, float64(2362)) != 0 {
		goto ab
	}
f:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = 4657463085538213888
	af = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = af
	fy = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if fy != af {
		goto a6
	}
	kw = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.F64_ge(kw, float64(2385)) != 0 {
		goto ac
	}
r:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = 4657500468933558272
	ah = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = ah
	fI = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if fI != ah {
		goto a7
	}
	ky = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.F64_ge(ky, float64(2402)) != 0 {
		goto ad
	}
s:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = 4657568638654480384
	aj = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = aj
	fS = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if fS != aj {
		goto a8
	}
	kA = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.F64_ge(kA, float64(2433)) != 0 {
		goto ae
	}
t:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = 4657698381026557952
	al = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = al
	f2 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if f2 != al {
		goto a9
	}
	kC = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.F64_ge(kC, float64(2492)) != 0 {
		goto af
	}
g:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = 4657850113631191040
	ao = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = ao
	gc = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if gc != ao {
		goto ba
	}
	kE = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.F64_ge(kE, float64(2561)) != 0 {
		goto ag
	}
u:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = 4657979856003268608
	aq = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = aq
	gm = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if gm != aq {
		goto bb
	}
	kG = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.F64_ge(kG, float64(2620)) != 0 {
		goto ah
	}
v:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = 4658131588607901696
	as = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = as
	gx = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if gx != as {
		goto bc
	}
	kI = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.F64_ge(kI, float64(2689)) != 0 {
		goto ai
	}
w:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = 4658261330979979264
	au = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = au
	gH = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if gH != au {
		goto bd
	}
	kK = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.F64_ge(kK, float64(2748)) != 0 {
		goto aj
	}
h:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = 4658413063584612352
	ax = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = ax
	gR = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if gR != ax {
		goto be
	}
	kM = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.F64_ge(kM, float64(2817)) != 0 {
		goto ak
	}
x:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = 4658542805956689920
	az = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = az
	g1 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if g1 != az {
		goto bf
	}
	kO = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.F64_ge(kO, float64(2876)) != 0 {
		goto al
	}
i:
	bB = *(*float64)(unsafe.Add(a, uint32(l1)))
	aC = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aC != 1 {
		goto bg
	}
	if base.F64_ne(bB, float64(2946)) != 0 {
		goto y
	}
	c = float64(1)
	goto a
aJ:
	if base.I32_wrap_i64(S) != 1 {
		goto p
	}
	if base.I32_trunc_sat_f64_u(br) != 1648 {
		goto p
	}
	c = float64(1)
	goto a
Z:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = 4655512551910539264
	U = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = U
	e9 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if e9 != U {
		goto bh
	}
	kr = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.F64_le(kr, float64(1773)) == 0 {
		goto c
	}
bi:
	bs = *(*float64)(unsafe.Add(a, uint32(l1)))
	V = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if V != 1 {
		goto bj
	}
	i = base.F64_eq(bs, float64(1757))
bk:
	if i != 0 {
		goto c
	}
bl:
	bt = *(*float64)(unsafe.Add(a, uint32(l1)))
	W = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if W != 1 {
		goto bm
	}
	j = base.F64_eq(bt, float64(1758))
bn:
	if j != 0 {
		goto c
	}
bo:
	bu = *(*float64)(unsafe.Add(a, uint32(l1)))
	X = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if X != 1 {
		goto bp
	}
	k = base.F64_eq(bu, float64(1765))
bq:
	if k != 0 {
		goto c
	}
br:
	bv = *(*float64)(unsafe.Add(a, uint32(l1)))
	Y = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if Y != 1 {
		goto bs
	}
	l = base.F64_eq(bv, float64(1766))
bt:
	if l != 0 {
		goto c
	}
bu:
	bw = *(*float64)(unsafe.Add(a, uint32(l1)))
	Z = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if Z != 1 {
		goto bv
	}
	n = base.F64_eq(bw, float64(1769))
bw:
	if n != 0 {
		goto c
	}
	c = float64(1)
	goto a
a3:
	e5 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = e8
	cd = Fn3800(m, b+2032, b+2016)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto b
	}
	if 1 < uint32(cd) {
		goto c
	}
	goto Z
bh:
	fa = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = fd
	cf = Fn3800(m, b+2000, b+1984)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto b
	}
	if 0 < cf {
		goto c
	}
	goto bi
bj:
	if base.I32_wrap_i64(V) != 1 {
		goto bl
	}
	i = base.B2i32(base.I32_trunc_sat_f64_u(bs) == 1757)
	goto bk
bm:
	if base.I32_wrap_i64(W) != 1 {
		goto bo
	}
	j = base.B2i32(base.I32_trunc_sat_f64_u(bt) == 1758)
	goto bn
bp:
	if base.I32_wrap_i64(X) != 1 {
		goto br
	}
	k = base.B2i32(base.I32_trunc_sat_f64_u(bu) == 1765)
	goto bq
bs:
	if base.I32_wrap_i64(Y) != 1 {
		goto bu
	}
	l = base.B2i32(base.I32_trunc_sat_f64_u(bv) == 1766)
	goto bt
bv:
	if base.I32_wrap_i64(Z) != 1 {
		c = float64(1)
		goto a
	}
	n = base.B2i32(base.I32_trunc_sat_f64_u(bw) == 1769)
	goto bw
aa:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = 4657291561724280832
	ab = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = ab
	fj = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if fj != ab {
		goto bx
	}
	kt = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.F64_le(kt, float64(2307)) == 0 {
		goto q
	}
	c = float64(1)
	goto a
a4:
	ff = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = fi
	ch = Fn3800(m, b+1968, b+1952)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto b
	}
	if 1 < uint32(ch) {
		goto q
	}
	goto aa
bx:
	fk = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = fl
	fm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = fn
	cj = Fn3800(m, b+1936, b+1920)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto b
	}
	if 1 <= cj {
		goto q
	}
	c = float64(1)
	goto a
ab:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = 4657458687491702784
	ad = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = ad
	ft = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if ft != ad {
		goto by
	}
	kv = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.F64_le(kv, float64(2383)) == 0 {
		goto f
	}
bz:
	bx = *(*float64)(unsafe.Add(a, uint32(l1)))
	ae = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if ae != 1 {
		goto bA
	}
	o = base.F64_eq(bx, float64(2365))
bB:
	if o != 0 {
		goto f
	}
	c = float64(1)
	goto a
a5:
	fp = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = fs
	cl = Fn3800(m, b+1904, b+1888)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto b
	}
	if 1 < uint32(cl) {
		goto f
	}
	goto ab
by:
	fu = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = fv
	fw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = fx
	cn = Fn3800(m, b+1872, b+1856)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto b
	}
	if 0 < cn {
		goto f
	}
	goto bz
bA:
	if base.I32_wrap_i64(ae) != 1 {
		c = float64(1)
		goto a
	}
	o = base.B2i32(base.I32_trunc_sat_f64_u(bx) == 2365)
	goto bB
ac:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = 4657476279677747200
	ag = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = ag
	fD = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if fD != ag {
		goto bC
	}
	kx = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.F64_le(kx, float64(2391)) == 0 {
		goto r
	}
	c = float64(1)
	goto a
a6:
	fz = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = fB
	fC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = fC
	cp = Fn3800(m, b+1840, b+1824)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto b
	}
	if 1 < uint32(cp) {
		goto r
	}
	goto ac
bC:
	fE = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = fE
	fF = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = fH
	cr = Fn3800(m, b+1808, b+1792)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto b
	}
	if 1 <= cr {
		goto r
	}
	c = float64(1)
	goto a
ad:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = 4657502667956813824
	ai = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = ai
	fN = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if fN != ai {
		goto bD
	}
	kz = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.F64_le(kz, float64(2403)) == 0 {
		goto s
	}
	c = float64(1)
	goto a
a7:
	fJ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = fJ
	fK = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = fL
	fM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = fM
	ct = Fn3800(m, b+1776, b+1760)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto b
	}
	if 1 < uint32(ct) {
		goto s
	}
	goto ad
bD:
	fO = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = fO
	fP = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = fP
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = fR
	cv = Fn3800(m, b+1744, b+1728)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto b
	}
	if 1 <= cv {
		goto s
	}
	c = float64(1)
	goto a
ae:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = 4657573036700991488
	ak = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = ak
	fX = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if fX != ak {
		goto bE
	}
	kB = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.F64_le(kB, float64(2435)) == 0 {
		goto t
	}
	c = float64(1)
	goto a
a8:
	fT = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = fT
	fU = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = fV
	fW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = fW
	cx = Fn3800(m, b+1712, b+1696)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto b
	}
	if 1 < uint32(cx) {
		goto t
	}
	goto ae
bE:
	fY = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = fY
	fZ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = fZ
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = f0
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = f1
	cz = Fn3800(m, b+1680, b+1664)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto b
	}
	if 1 <= cz {
		goto t
	}
	c = float64(1)
	goto a
af:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = 4657757754654457856
	am = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = am
	f7 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if f7 != am {
		goto bF
	}
	kD = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.F64_le(kD, float64(2519)) == 0 {
		goto g
	}
bG:
	by = *(*float64)(unsafe.Add(a, uint32(l1)))
	an = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if an != 1 {
		goto bH
	}
	p = base.F64_eq(by, float64(2493))
bI:
	if p != 0 {
		goto g
	}
	c = float64(1)
	goto a
a9:
	f3 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = f3
	f4 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = f4
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = f5
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = f6
	cB = Fn3800(m, b+1648, b+1632)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto b
	}
	if 1 < uint32(cB) {
		goto g
	}
	goto af
bF:
	f8 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = f8
	f9 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = gb
	cD = Fn3800(m, b+1616, b+1600)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto b
	}
	if 0 < cD {
		goto g
	}
	goto bG
bH:
	if base.I32_wrap_i64(an) != 1 {
		c = float64(1)
		goto a
	}
	p = base.B2i32(base.I32_trunc_sat_f64_u(by) == 2493)
	goto bI
ag:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = 4657854511677702144
	ap = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = ap
	gh = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if gh != ap {
		goto bJ
	}
	kF = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.F64_le(kF, float64(2563)) == 0 {
		goto u
	}
	c = float64(1)
	goto a
ba:
	gd = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = gd
	ge = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = ge
	gf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = gf
	gg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = gg
	cF = Fn3800(m, b+1584, b+1568)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto b
	}
	if 1 < uint32(cF) {
		goto u
	}
	goto ag
bJ:
	gi = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = gi
	gj = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = gj
	gk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = gk
	gl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = gl
	cH = Fn3800(m, b+1552, b+1536)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto b
	}
	if 1 <= cH {
		goto u
	}
	c = float64(1)
	goto a
ah:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = 4658026035491635200
	ar = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = ar
	gs = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if gs != ar {
		goto bK
	}
	kH = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.F64_le(kH, float64(2641)) == 0 {
		goto v
	}
	c = float64(1)
	goto a
bb:
	gn = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = gn
	gp = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = gp
	gq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = gr
	cJ = Fn3800(m, b+1520, b+1504)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto b
	}
	if 1 < uint32(cJ) {
		goto v
	}
	goto ah
bK:
	gt = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = gt
	gu = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = gu
	gv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = gv
	gw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = gw
	cL = Fn3800(m, b+1488, b+1472)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto b
	}
	if 1 <= cL {
		goto v
	}
	c = float64(1)
	goto a
ai:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = 4658135986654412800
	at = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = at
	gC = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if gC != at {
		goto bL
	}
	kJ = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.F64_le(kJ, float64(2691)) == 0 {
		goto w
	}
	c = float64(1)
	goto a
bc:
	gy = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = gz
	gA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = gA
	gB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = gB
	cN = Fn3800(m, b+1456, b+1440)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto b
	}
	if 1 < uint32(cN) {
		goto w
	}
	goto ai
bL:
	gD = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = gD
	gE = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = gE
	gF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = gF
	gG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = gG
	cP = Fn3800(m, b+1424, b+1408)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto b
	}
	if 1 <= cP {
		goto w
	}
	c = float64(1)
	goto a
aj:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = 4658298714375323648
	av = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = av
	gM = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if gM != av {
		goto bM
	}
	kL = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.F64_le(kL, float64(2765)) == 0 {
		goto h
	}
bN:
	bz = *(*float64)(unsafe.Add(a, uint32(l1)))
	aw = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aw != 1 {
		goto bO
	}
	q = base.F64_eq(bz, float64(2749))
bP:
	if q != 0 {
		goto h
	}
	c = float64(1)
	goto a
bd:
	gI = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = gI
	gJ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = gJ
	gK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = gK
	gL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = gL
	cR = Fn3800(m, b+1392, b+1376)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto b
	}
	if 1 < uint32(cR) {
		goto h
	}
	goto aj
bM:
	gN = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = gN
	gO = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = gO
	gP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = gP
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = gQ
	cT = Fn3800(m, b+1360, b+1344)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto b
	}
	if 0 < cT {
		goto h
	}
	goto bN
bO:
	if base.I32_wrap_i64(aw) != 1 {
		c = float64(1)
		goto a
	}
	q = base.B2i32(base.I32_trunc_sat_f64_u(bz) == 2749)
	goto bP
ak:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = 4658417461631123456
	ay = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = ay
	gW = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if gW != ay {
		goto bQ
	}
	kN = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.F64_le(kN, float64(2819)) == 0 {
		goto x
	}
	c = float64(1)
	goto a
be:
	gS = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = gS
	gT = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = gT
	gU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = gU
	gV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = gV
	cV = Fn3800(m, b+1328, b+1312)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto b
	}
	if 1 < uint32(cV) {
		goto x
	}
	goto ak
bQ:
	gX = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = gX
	gY = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = gY
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = gZ
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = g0
	cX = Fn3800(m, b+1296, b+1280)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto b
	}
	if 1 <= cX {
		goto x
	}
	c = float64(1)
	goto a
al:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = 4658602179584589824
	aA = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = aA
	g6 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if g6 != aA {
		goto bR
	}
	kP = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.F64_le(kP, float64(2903)) == 0 {
		goto i
	}
bS:
	bA = *(*float64)(unsafe.Add(a, uint32(l1)))
	aB = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aB != 1 {
		goto bT
	}
	r = base.F64_eq(bA, float64(2877))
bU:
	if r != 0 {
		goto i
	}
	c = float64(1)
	goto a
bf:
	g2 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = g2
	g3 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = g3
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = g4
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = g5
	cZ = Fn3800(m, b+1264, b+1248)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto b
	}
	if 1 < uint32(cZ) {
		goto i
	}
	goto al
bR:
	g7 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = g7
	g8 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = g8
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = g9
	ha = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = ha
	c1 = Fn3800(m, b+1232, b+1216)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto b
	}
	if 0 < c1 {
		goto i
	}
	goto bS
bT:
	if base.I32_wrap_i64(aB) != 1 {
		c = float64(1)
		goto a
	}
	r = base.B2i32(base.I32_trunc_sat_f64_u(bA) == 2877)
	goto bU
y:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = 4658828678979911680
	aD = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = aD
	hb = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if hb != aD {
		goto bV
	}
	kQ = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.F64_ge(kQ, float64(3006)) != 0 {
		goto am
	}
z:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = 4658973814514778112
	aF = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = aF
	hl = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if hl != aF {
		goto bW
	}
	kS = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.F64_ge(kS, float64(3072)) != 0 {
		goto an
	}
A:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = 4659105755910111232
	aH = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = aH
	hv = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if hv != aH {
		goto bX
	}
	kU = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.F64_ge(kU, float64(3132)) != 0 {
		goto ao
	}
j:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = 4659257488514744320
	aK = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = aK
	hF = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if hF != aK {
		goto bY
	}
	kW = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.F64_ge(kW, float64(3201)) != 0 {
		goto ap
	}
B:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = 4659387230886821888
	aM = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = aM
	hP = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if hP != aM {
		goto bZ
	}
	kY = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.F64_ge(kY, float64(3260)) != 0 {
		goto aq
	}
k:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = 4659536764468199424
	aP = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = aP
	hZ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if hZ != aP {
		goto b0
	}
	k0 = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.F64_ge(k0, float64(3328)) != 0 {
		goto ar
	}
C:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = 4659666506840276992
	aR = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = aR
	h9 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if h9 != aR {
		goto b1
	}
	k2 = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.F64_ge(k2, float64(3387)) != 0 {
		goto as
	}
e:
	bG = *(*float64)(unsafe.Add(a, uint32(l1)))
	aV = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aV != 1 {
		goto b2
	}
	if base.F64_ne(bG, float64(3633)) != 0 {
		goto D
	}
	c = float64(1)
	goto a
bg:
	if base.I32_wrap_i64(aC) != 1 {
		goto y
	}
	if base.I32_trunc_sat_f64_u(bB) != 2946 {
		goto y
	}
	c = float64(1)
	goto a
am:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = 4658883654561300480
	aE = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = aE
	hg = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if hg != aE {
		goto b3
	}
	kR = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.F64_le(kR, float64(3031)) == 0 {
		goto z
	}
	c = float64(1)
	goto a
bV:
	hc = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = hc
	hd = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = hd
	he = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = he
	hf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = hf
	c3 = Fn3800(m, b+1200, b+1184)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto b
	}
	if 1 < uint32(c3) {
		goto z
	}
	goto am
b3:
	hh = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = hh
	hi = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = hi
	hj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = hj
	hk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = hk
	c5 = Fn3800(m, b+1168, b+1152)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto b
	}
	if 1 <= c5 {
		goto z
	}
	c = float64(1)
	goto a
an:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = 4658982610607800320
	aG = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = aG
	hq = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if hq != aG {
		goto b4
	}
	kT = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.F64_le(kT, float64(3076)) == 0 {
		goto A
	}
	c = float64(1)
	goto a
bW:
	hm = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = hm
	hn = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = hn
	ho = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = ho
	hp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = hp
	c7 = Fn3800(m, b+1136, b+1120)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto b
	}
	if 1 < uint32(c7) {
		goto A
	}
	goto an
b4:
	hr = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = hr
	hs = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = hs
	ht = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = ht
	hu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = hu
	c9 = Fn3800(m, b+1104, b+1088)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto b
	}
	if 1 <= c9 {
		goto A
	}
	c = float64(1)
	goto a
ao:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = 4659162930514755584
	aI = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = aI
	hA = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if hA != aI {
		goto b5
	}
	kV = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.F64_le(kV, float64(3158)) == 0 {
		goto j
	}
b6:
	bC = *(*float64)(unsafe.Add(a, uint32(l1)))
	aJ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aJ != 1 {
		goto b7
	}
	s = base.F64_eq(bC, float64(3133))
b8:
	if s != 0 {
		goto j
	}
	c = float64(1)
	goto a
bX:
	hw = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = hw
	hx = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = hx
	hy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = hy
	hz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = hz
	db = Fn3800(m, b+1072, b+1056)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto b
	}
	if 1 < uint32(db) {
		goto j
	}
	goto ao
b5:
	hB = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = hB
	hC = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = hC
	hD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = hD
	hE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = hE
	dd = Fn3800(m, b+1040, b+1024)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto b
	}
	if 0 < dd {
		goto j
	}
	goto b6
b7:
	if base.I32_wrap_i64(aJ) != 1 {
		c = float64(1)
		goto a
	}
	s = base.B2i32(base.I32_trunc_sat_f64_u(bC) == 3133)
	goto b8
ap:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = 4659261886561255424
	aL = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = aL
	hK = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if hK != aL {
		goto b9
	}
	kX = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.F64_le(kX, float64(3203)) == 0 {
		goto B
	}
	c = float64(1)
	goto a
bY:
	hG = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = hG
	hH = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = hH
	hI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = hI
	hJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = hJ
	df = Fn3800(m, b+1008, b+992)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto b
	}
	if 1 < uint32(df) {
		goto B
	}
	goto ap
b9:
	hL = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = hL
	hM = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = hM
	hN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = hN
	hO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = hO
	dh = Fn3800(m, b+976, b+960)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto b
	}
	if 1 <= dh {
		goto B
	}
	c = float64(1)
	goto a
aq:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = 4659444405491466240
	aN = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = aN
	hU = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if hU != aN {
		goto ca
	}
	kZ = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.F64_le(kZ, float64(3286)) == 0 {
		goto k
	}
cb:
	bD = *(*float64)(unsafe.Add(a, uint32(l1)))
	aO = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aO != 1 {
		goto cc
	}
	t = base.F64_eq(bD, float64(3261))
cd:
	if t != 0 {
		goto k
	}
	c = float64(1)
	goto a
bZ:
	hQ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = hQ
	hR = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = hR
	hS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = hS
	hT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = hT
	dj = Fn3800(m, b+944, b+928)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto b
	}
	if 1 < uint32(dj) {
		goto k
	}
	goto aq
ca:
	hV = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = hV
	hW = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = hW
	hX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = hX
	hY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = hY
	dl = Fn3800(m, b+912, b+896)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto b
	}
	if 0 < dl {
		goto k
	}
	goto cb
cc:
	if base.I32_wrap_i64(aO) != 1 {
		c = float64(1)
		goto a
	}
	t = base.B2i32(base.I32_trunc_sat_f64_u(bD) == 3261)
	goto cd
ar:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = 4659543361537966080
	aQ = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = aQ
	h4 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if h4 != aQ {
		goto ce
	}
	k1 = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.F64_le(k1, float64(3331)) == 0 {
		goto C
	}
	c = float64(1)
	goto a
b0:
	h0 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = h0
	h1 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = h1
	h2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = h2
	h3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = h3
	dn = Fn3800(m, b+880, b+864)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto b
	}
	if 1 < uint32(dn) {
		goto C
	}
	goto ar
ce:
	h5 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = h5
	h6 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = h6
	h7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = h7
	h8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = h8
	dp = Fn3800(m, b+848, b+832)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto b
	}
	if 1 <= dp {
		goto C
	}
	c = float64(1)
	goto a
as:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = 4659728079491432448
	aS = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = aS
	ie = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if ie != aS {
		goto cf
	}
	k3 = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.F64_le(k3, float64(3415)) == 0 {
		goto e
	}
cg:
	bE = *(*float64)(unsafe.Add(a, uint32(l1)))
	aT = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aT != 1 {
		goto ch
	}
	u = base.F64_eq(bE, float64(3389))
ci:
	if u != 0 {
		goto e
	}
cj:
	bF = *(*float64)(unsafe.Add(a, uint32(l1)))
	aU = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aU != 1 {
		goto ck
	}
	v = base.F64_eq(bF, float64(3406))
cl:
	if v != 0 {
		goto e
	}
	c = float64(1)
	goto a
b1:
	ia = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = ia
	ib = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = ib
	ic = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = ic
	id = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = id
	dr = Fn3800(m, b+816, b+800)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto b
	}
	if 1 < uint32(dr) {
		goto e
	}
	goto as
cf:
	ig = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = ig
	ih = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = ih
	ii = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = ii
	ij = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = ij
	dt = Fn3800(m, b+784, b+768)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto b
	}
	if 0 < dt {
		goto e
	}
	goto cg
ch:
	if base.I32_wrap_i64(aT) != 1 {
		goto cj
	}
	u = base.B2i32(base.I32_trunc_sat_f64_u(bE) == 3389)
	goto ci
ck:
	if base.I32_wrap_i64(aU) != 1 {
		c = float64(1)
		goto a
	}
	v = base.B2i32(base.I32_trunc_sat_f64_u(bF) == 3406)
	goto cl
D:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = 4660214063630909440
	aW = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = aW
	ik = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if ik != aW {
		goto cm
	}
	k4 = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.F64_ge(k4, float64(3636)) != 0 {
		goto at
	}
E:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = 4660255845072764928
	aY = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = aY
	iu = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if iu != aY {
		goto cn
	}
	k6 = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.F64_ge(k6, float64(3655)) != 0 {
		goto au
	}
F:
	bH = *(*float64)(unsafe.Add(a, uint32(l1)))
	a0 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if a0 != 1 {
		goto co
	}
	if base.F64_ne(bH, float64(3761)) != 0 {
		goto G
	}
	c = float64(1)
	goto a
b2:
	if base.I32_wrap_i64(aV) != 1 {
		goto D
	}
	if base.I32_trunc_sat_f64_u(bG) != 3633 {
		goto D
	}
	c = float64(1)
	goto a
at:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = 4660227257770442752
	aX = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = aX
	ip = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if ip != aX {
		goto cp
	}
	k5 = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.F64_le(k5, float64(3642)) == 0 {
		goto E
	}
	c = float64(1)
	goto a
cm:
	il = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = il
	im = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = im
	in = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = in
	io = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = io
	dv = Fn3800(m, b+752, b+736)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto b
	}
	if 1 < uint32(dv) {
		goto E
	}
	goto at
cp:
	iq = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = iq
	ir = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = ir
	is = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = is
	it = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = it
	dx = Fn3800(m, b+720, b+704)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto b
	}
	if 1 <= dx {
		goto E
	}
	c = float64(1)
	goto a
au:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = 4660271238235553792
	aZ = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = aZ
	iz = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if iz != aZ {
		goto cq
	}
	k7 = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.F64_le(k7, float64(3662)) == 0 {
		goto F
	}
	c = float64(1)
	goto a
cn:
	iv = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = iv
	iw = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = iw
	ix = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = ix
	iy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = iy
	dz = Fn3800(m, b+688, b+672)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto b
	}
	if 1 < uint32(dz) {
		goto F
	}
	goto au
cq:
	iA = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = iA
	iB = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = iB
	iC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = iC
	iD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = iD
	dB = Fn3800(m, b+656, b+640)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto b
	}
	if 1 <= dB {
		goto F
	}
	c = float64(1)
	goto a
G:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = 4660495538607620096
	a1 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = a1
	iE = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if iE != a1 {
		goto cr
	}
	k8 = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.F64_ge(k8, float64(3764)) != 0 {
		goto av
	}
H:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = 4660539519072731136
	a3 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = a3
	iO = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if iO != a3 {
		goto cs
	}
	la = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.F64_ge(la, float64(3784)) != 0 {
		goto aw
	}
I:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = 4664233878142058496
	a5 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = a5
	iY = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if iY != a5 {
		goto ct
	}
	lc = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.F64_ge(lc, float64(6832)) != 0 {
		goto ax
	}
J:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = 4665095895258234880
	a7 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = a7
	i8 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if i8 != a7 {
		goto cu
	}
	le = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.F64_ge(le, float64(7616)) != 0 {
		goto ay
	}
K:
	bI = *(*float64)(unsafe.Add(a, uint32(l1)))
	a9 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if a9 != 1 {
		goto cv
	}
	if base.F64_ne(bI, float64(8204)) != 0 {
		goto L
	}
	c = float64(1)
	goto a
co:
	if base.I32_wrap_i64(a0) != 1 {
		goto G
	}
	if base.I32_trunc_sat_f64_u(bH) != 3761 {
		goto G
	}
	c = float64(1)
	goto a
av:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = 4660513130793664512
	a2 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = a2
	iJ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if iJ != a2 {
		goto cw
	}
	k9 = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.F64_le(k9, float64(3772)) == 0 {
		goto H
	}
	c = float64(1)
	goto a
cr:
	iF = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = iF
	iG = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = iG
	iH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = iH
	iI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = iI
	dD = Fn3800(m, b+624, b+608)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto b
	}
	if 1 < uint32(dD) {
		goto H
	}
	goto av
cw:
	iK = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = iK
	iL = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = iL
	iM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = iM
	iN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = iN
	dF = Fn3800(m, b+592, b+576)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto b
	}
	if 1 <= dF {
		goto H
	}
	c = float64(1)
	goto a
aw:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = 4660552713212264448
	a4 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = a4
	iT = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if iT != a4 {
		goto cx
	}
	lb = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.F64_le(lb, float64(3790)) == 0 {
		goto I
	}
	c = float64(1)
	goto a
cs:
	iP = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = iP
	iQ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = iQ
	iR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = iR
	iS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = iS
	dH = Fn3800(m, b+560, b+544)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto b
	}
	if 1 < uint32(dH) {
		goto I
	}
	goto aw
cx:
	iU = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = iU
	iV = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = iV
	iW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = iW
	iX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = iX
	dJ = Fn3800(m, b+528, b+512)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto b
	}
	if 1 <= dJ {
		goto I
	}
	c = float64(1)
	goto a
ax:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = 4664320739560652800
	a6 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = a6
	i3 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if i3 != a6 {
		goto cy
	}
	ld = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.F64_le(ld, float64(6911)) == 0 {
		goto J
	}
	c = float64(1)
	goto a
ct:
	iZ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = iZ
	i0 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = i0
	i1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = i1
	i2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = i2
	dL = Fn3800(m, b+496, b+480)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto b
	}
	if 1 < uint32(dL) {
		goto J
	}
	goto ax
cy:
	i4 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = i4
	i5 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = i5
	i6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = i6
	i7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = i7
	dN = Fn3800(m, b+464, b+448)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto b
	}
	if 1 <= dN {
		goto J
	}
	c = float64(1)
	goto a
ay:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = 4665165164490784768
	a8 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = a8
	jd = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if jd != a8 {
		goto cz
	}
	lf = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.F64_le(lf, float64(7679)) == 0 {
		goto K
	}
	c = float64(1)
	goto a
cu:
	i9 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = i9
	ja = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ja
	jb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = jb
	jc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = jc
	dP = Fn3800(m, b+432, b+416)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto b
	}
	if 1 < uint32(dP) {
		goto K
	}
	goto ay
cz:
	je = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = je
	jf = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = jf
	jg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = jg
	jh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = jh
	dR = Fn3800(m, b+400, b+384)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto b
	}
	if 1 <= dR {
		goto K
	}
	c = float64(1)
	goto a
L:
	bJ = *(*float64)(unsafe.Add(a, uint32(l1)))
	ba = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if ba != 1 {
		goto cA
	}
	if base.F64_ne(bJ, float64(8205)) != 0 {
		goto M
	}
	c = float64(1)
	goto a
cv:
	if base.I32_wrap_i64(a9) != 1 {
		goto L
	}
	if base.I32_trunc_sat_f64_u(bI) != 8204 {
		goto L
	}
	c = float64(1)
	goto a
M:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = 4665843563165122560
	bb = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = bb
	ji = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if ji != bb {
		goto cB
	}
	lg = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.F64_ge(lg, float64(8400)) != 0 {
		goto az
	}
N:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = 4679169644093767680
	bd = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = bd
	js = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if js != bd {
		goto cC
	}
	li = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.F64_ge(li, float64(65024)) != 0 {
		goto aA
	}
O:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = 4679174042140278784
	bf = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = bf
	jC = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if jC != bf {
		goto cD
	}
	lk = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.F64_ge(lk, float64(65056)) != 0 {
		goto aB
	}
P:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = 4683532162635399168
	bh = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = bh
	jM = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if jM != bh {
		goto cE
	}
	lm = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.F64_ge(lm, float64(127995)) != 0 {
		goto aC
	}
Q:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = 4696128786318491648
	bj = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = bj
	jW = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if jW != bj {
		goto cF
	}
	lo = *(*float64)(unsafe.Add(a, uint32(l1)))
	y = base.F64_ge(lo, float64(917536))
	if y != 0 {
		goto aD
	}
	if y != 0 {
		goto cG
	}
	bM = float64(0)
cH:
	c = bM
	goto a
cA:
	if base.I32_wrap_i64(ba) != 1 {
		goto M
	}
	if base.I32_trunc_sat_f64_u(bJ) != 8205 {
		goto M
	}
	c = float64(1)
	goto a
az:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = 4665869401688375296
	bc = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = bc
	jn = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if jn != bc {
		goto cI
	}
	lh = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.F64_le(lh, float64(8447)) == 0 {
		goto N
	}
	c = float64(1)
	goto a
cB:
	jj = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = jj
	jk = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = jk
	jl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = jl
	jm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = jm
	dT = Fn3800(m, b+368, b+352)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto b
	}
	if 1 < uint32(dT) {
		goto N
	}
	goto az
cI:
	jo = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = jo
	jp = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = jp
	jq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = jq
	jr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = jr
	dV = Fn3800(m, b+336, b+320)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto b
	}
	if 1 <= dV {
		goto N
	}
	c = float64(1)
	goto a
aA:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = 4679171705678069760
	be = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = be
	jx = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if jx != be {
		goto cJ
	}
	lj = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.F64_le(lj, float64(65039)) == 0 {
		goto O
	}
	c = float64(1)
	goto a
cC:
	jt = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = jt
	ju = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ju
	jv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = jv
	jw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = jw
	dX = Fn3800(m, b+304, b+288)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto b
	}
	if 1 < uint32(dX) {
		goto O
	}
	goto aA
cJ:
	jy = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = jy
	jz = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = jz
	jA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = jA
	jB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = jB
	dZ = Fn3800(m, b+272, b+256)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto b
	}
	if 1 <= dZ {
		goto O
	}
	c = float64(1)
	goto a
aB:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = 4679176103724580864
	bg = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = bg
	jH = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if jH != bg {
		goto cK
	}
	ll = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.F64_le(ll, float64(65071)) == 0 {
		goto P
	}
	c = float64(1)
	goto a
cD:
	jD = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = jD
	jE = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = jE
	jF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = jF
	jG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = jG
	d1 = Fn3800(m, b+240, b+224)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto b
	}
	if 1 < uint32(d1) {
		goto P
	}
	goto aB
cK:
	jI = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = jI
	jJ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = jJ
	jK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = jK
	jL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = jL
	d3 = Fn3800(m, b+208, b+192)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto b
	}
	if 1 <= d3 {
		goto P
	}
	c = float64(1)
	goto a
aC:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = 4683532437513306112
	bi = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = bi
	jR = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if jR != bi {
		goto cL
	}
	ln = *(*float64)(unsafe.Add(a, uint32(l1)))
	w = base.F64_le(ln, float64(127999))
	if w == 0 {
		goto Q
	}
	if w != 0 {
		goto cM
	}
	bK = float64(0)
cN:
	c = bK
	goto a
cE:
	jN = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = jN
	jO = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = jO
	jP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = jP
	jQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = jQ
	d5 = Fn3800(m, b+176, b+160)
	a = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto b
	}
	if 1 < uint32(d5) {
		goto Q
	}
	goto aC
cL:
	jS = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = jS
	jT = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = jT
	jU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = jU
	jV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = jV
	x = Fn3800(m, b+144, b+128)
	a = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto b
	}
	d8 = base.B2i32(x < 1)
	if d8 == 0 {
		goto Q
	}
	if x < 1 {
		goto cO
	}
	bL = float64(0)
cP:
	c = bL
	goto a
cM:
	bK = float64(1)
	goto cN
cO:
	bL = float64(1)
	goto cP
aD:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = 4696129602362277888
	bk = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = bk
	j1 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if j1 != bk {
		goto cQ
	}
	lp = *(*float64)(unsafe.Add(a, uint32(l1)))
	A = base.F64_le(lp, float64(917631))
cR:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	bO = base.F64_convert_i32_u(A)
	*(*float64)(unsafe.Add(a, uint32(l0))) = bO
	c = bO
	goto a
cF:
	jX = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = jX
	jY = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = jY
	jZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = jZ
	j0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = j0
	z = Fn3800(m, b+112, b+96)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto b
	}
	if uint32(z) <= 1 {
		goto aD
	}
	if uint32(z) < 2 {
		goto cS
	}
	bN = float64(0)
cT:
	c = bN
	goto a
cG:
	bM = float64(1)
	goto cH
cS:
	bN = float64(1)
	goto cT
cQ:
	j2 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = j2
	j3 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = j3
	j4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = j4
	j5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = j5
	ea = Fn3800(m, b+80, b+64)
	a = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto b
	}
	A = base.B2i32(ea < 1)
	goto cR
X:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = 4696132763458207744
	bm = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = bm
	kb = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if kb != bm {
		goto cU
	}
	lr = *(*float64)(unsafe.Add(a, uint32(l1)))
	B = base.F64_le(lr, float64(917999))
cV:
	d = base.F64_convert_i32_u(B)
	goto Y
aL:
	j7 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j7
	j8 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = j8
	j9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = j9
	ka = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ka
	ec = Fn3800(m, b+48, b+32)
	a = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto b
	}
	if uint32(ec) <= 1 {
		goto X
	}
	d = float64(0)
	goto Y
cU:
	kc = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = kc
	kd = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = kd
	ke = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b))) = ke
	kf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = kf
	ee = Fn3800(m, b+16, b)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto b
	}
	B = base.B2i32(ee < 1)
	goto cV
}
