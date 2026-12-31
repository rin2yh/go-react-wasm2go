package p21

import (
	base "github.com/rin2yh/goreact/internal/engineserver/base"
	_ "github.com/rin2yh/goreact/internal/engineserver/p20"
	"math"
	"unsafe"
)

func Fn48(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32, l12 int32, l13 int32) {
	a := m.M
	var cw, b, cx, cy, al, x, v, G, cz, c, am, cA, an, H, cB, cC int32
	var cD, cE, cF, cG, I, cH, cI, cJ, y, ao, cK, ap, aq, J, z, cL int32
	var cM, cN, cO, A, cP, cQ, B, ar, as, at, cR, cS, cT, au, cU, K int32
	var av, aw, cV, ax, cW, L, ay, az, cX, aA, cY, N, aB, aC, cZ, aD int32
	var c0, O, aE, aF, c1, aG, c2, P, aH, aI, c3, aJ, c4, Q, aK, aL int32
	var c5, aM, c6, R, aN, aO, c7, aP, c8, S, aQ, aR, c9, aS, da, T int32
	var aT, aU, db, aV, dc, U, aW, aX, dd, aY, de, V, aZ, a0, df, dg int32
	var dh, di, dj, dk, dl, dm, a1, a2, a3, W, C, dn, do, dp, w, D int32
	var a4, dq, a5, dr, X, a6, a7, ds, dt, a8, du, dv, dw, dx, dy int32
	var u, a9, dz, ba, t, bb, bc, bd, be, dA, dB, Y, dC, dD, dE, dF int64
	var dG, dH, bf, bg, bh, bi, bj, Z, bk, bl, bm, bn, bo, aa, bp, bq int64
	var br, bs, bt, ab, bu, bv, bw, bx, by, ac, bz, bA, bB, bC, bD, ad int64
	var bE, bF, bG, bH, bI, ae, bJ, bK, bL, bM, bN, af, bO, bP, bQ, bR int64
	var bS, ag, bT, bU, bV, bW, bX, ah, bY, bZ, b0, b1, b2, ai, b3, b4 int64
	var b5, b6, b7, aj, b8, b9, dI, dJ, ca, s, cb, E, dK, dL, dM, dN int64
	var cc, cd, dO, dP, dQ, dR, dS, dT, dU, dV, dW, dX, ce, cf, cg, d int64
	var e, ch, ci, dY, dZ, d0, d1, d2, d3, d4, d5, d6, d7, cj, d8, d9 int64
	var ea, ck, eb, ec, ed, cl, cm, cn, co, cp, F, cq, cr, ee, ef, eg int64
	var eh, ei, ej, ek, el, em, en, eo, ep, eq int64
	var er, es, et, cs, ct, cu, cv, ak, f, g, h, i, j, k, l, n float64
	var o, p, q, eu, r float64
	cw = m.G0
	b = cw - 3152
	m.G0 = b
	if 33030144 <= uint32(b+1104) {
		goto p
	}
	cx = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(cx-(b+1104)) < 131073 {
		goto p
	}
	Fn465(m, b+1104)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
p:
	u = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = u
	al = *(*int32)(unsafe.Add(a, _consts[0]))
	x = al + l1
	a9 = int64(*(*uint8)(unsafe.Add(a, uint32(x)+2896)))
	er = *(*float64)(unsafe.Add(a, uint32(x)+2888))
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = er
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = a9
	dz = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = dz
	v = b + 1008
	G = b + 648
	cz = m.G0
	c = cz - 48
	m.G0 = c
	am = *(*int32)(unsafe.Add(a, uint32(G)+8))
	if am == 6 {
		goto R
	}
	if am != 33 {
		goto S
	}
	cA = 0
	an = *(*int32)(unsafe.Add(a, _consts[0]))
	es = *(*float64)(unsafe.Add(a, uint32(G)))
	H = an + base.I32_trunc_sat_f64_u(es)
	cB = *(*int32)(unsafe.Add(a, uint32(H)))
	if cB == cA {
		goto T
	}
	cC = *(*int32)(unsafe.Add(a, uint32(H)+8))
	if cC != 0 {
		goto U
	}
T:
	ba = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = ba
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = ba
b:
	bc = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = bd
	*(*int64)(unsafe.Add(a, uint32(c))) = bd
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = bc
	Fn1031(m, v, c)
	a = m.M
q:
	m.G0 = c + 48
	be = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	if 1 < uint64(be+-1) {
		goto V
	}
	cs = *(*float64)(unsafe.Add(a, uint32(b)+1008))
	ct = float64(0)
	if base.F64_gt(cs, ct)|base.F64_lt(cs, ct) == 1 {
		goto r
	}
s:
	Fn1983(m, 42, 73352)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
R:
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = 2
	cE = *(*int32)(unsafe.Add(a, _consts[0]))
	et = *(*float64)(unsafe.Add(a, uint32(G)))
	cF = *(*int32)(unsafe.Add(a, uint32(cE+base.I32_trunc_sat_f64_u(et))))
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(cF)+uint32(_consts[1]))))
	*(*float64)(unsafe.Add(a, uint32(v))) = base.F64_convert_i32_u(int32(uint32(cG)>>4) & 1)
	goto q
S:
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(v))) = 0
	goto q
U:
	cD = *(*int32)(unsafe.Add(a, uint32(H)+4))
	t = *(*int64)(unsafe.Add(a, uint32(an+cD)))
	if t == 0 {
		bb = 0
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = bb
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = bb
		goto b
	}
	if !(18444492273895866367 < uint64(t)) {
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = t
		goto b
	}
	if t&4398046511104 != 0 {
		Fn1964(m, c+32, t)
		a = m.M
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = int64(uint64(t)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(t))
	goto b
r:
	ao = b + 1056
	cK = 32
	ap = int32(*(*uint8)(unsafe.Add(a, _consts[3])))
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(ap<<1)+uint32(_consts[4]))))
	J = ap * 12
	z = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[5])))
	cL = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[6])))
	if uint32(cL) <= uint32(z) {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[5]))) = z + aq
	cM = *(*int32)(unsafe.Add(a, _consts[7]))
	cN = 7
	*(*uint8)(unsafe.Add(a, uint32(cM+int32(uint32(z)>>4)))) = uint8(cN)
	A = z
X:
	*(*int64)(unsafe.Add(a, uint32(ao)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(ao))) = base.F64_convert_i32_u(A)
	cP = 0
	cQ = *(*int32)(unsafe.Add(a, _consts[0]))
	B = cQ + A
	*(*uint16)(unsafe.Add(a, uint32(B)+2)) = uint16(cK)
	*(*uint16)(unsafe.Add(a, uint32(B))) = uint16(cP)
	*(*int64)(unsafe.Add(a, uint32(B)+4)) = 65536
	ar = A + 16
	as = 2147483647
	if uint32(ar) < uint32(as) {
		goto Y
	}
	at = as
Z:
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = at
	dC = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = dD
	Fn2092(m, b+1040, b+616, 328, 1143072)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	dE = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = dH
	Fn672(m, b+992, b+600, b+584)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	f = *(*float64)(unsafe.Add(a, uint32(l3)))
	bf = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	bg = bf + -1
	if 3 < uint64(bg) {
		goto c
	}
	switch base.I32_wrap_i64(bg) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto aa
	}
	bh = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(bh) {
		goto ab
	}
	bi = bh
ac:
	Z = bi
t:
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = Z
	g = *(*float64)(unsafe.Add(a, uint32(l4)))
	bk = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	bl = bk + -1
	if 3 < uint64(bl) {
		goto d
	}
	switch base.I32_wrap_i64(bl) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto ad
	}
	bm = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(bm) {
		goto ae
	}
	bn = bm
af:
	aa = bn
u:
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = aa
	h = *(*float64)(unsafe.Add(a, uint32(l5)))
	bp = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	bq = bp + -1
	if 3 < uint64(bq) {
		goto e
	}
	switch base.I32_wrap_i64(bq) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto ag
	}
	br = base.I64_reinterpret_f64(h)
	if 18444492273895866367 < uint64(br) {
		goto ah
	}
	bs = br
ai:
	ab = bs
v:
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = ab
	i = *(*float64)(unsafe.Add(a, uint32(l6)))
	bu = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	bv = bu + -1
	if 3 < uint64(bv) {
		goto f
	}
	switch base.I32_wrap_i64(bv) {
	default:
	case 1, 2:
		goto f
	case 3:
		goto aj
	}
	bw = base.I64_reinterpret_f64(i)
	if 18444492273895866367 < uint64(bw) {
		goto ak
	}
	bx = bw
al:
	ac = bx
w:
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = ac
	j = *(*float64)(unsafe.Add(a, uint32(l7)))
	bz = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	bA = bz + -1
	if 3 < uint64(bA) {
		goto g
	}
	switch base.I32_wrap_i64(bA) {
	default:
	case 1, 2:
		goto g
	case 3:
		goto am
	}
	bB = base.I64_reinterpret_f64(j)
	if 18444492273895866367 < uint64(bB) {
		goto an
	}
	bC = bB
ao:
	ad = bC
x:
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = ad
	k = *(*float64)(unsafe.Add(a, uint32(l8)))
	bE = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	bF = bE + -1
	if 3 < uint64(bF) {
		goto h
	}
	switch base.I32_wrap_i64(bF) {
	default:
	case 1, 2:
		goto h
	case 3:
		goto ap
	}
	bG = base.I64_reinterpret_f64(k)
	if 18444492273895866367 < uint64(bG) {
		goto aq
	}
	bH = bG
ar:
	ae = bH
y:
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = ae
	l = *(*float64)(unsafe.Add(a, uint32(l9)))
	bJ = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	bK = bJ + -1
	if 3 < uint64(bK) {
		goto i
	}
	switch base.I32_wrap_i64(bK) {
	default:
	case 1, 2:
		goto i
	case 3:
		goto as
	}
	bL = base.I64_reinterpret_f64(l)
	if 18444492273895866367 < uint64(bL) {
		goto at
	}
	bM = bL
au:
	af = bM
z:
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = af
	n = *(*float64)(unsafe.Add(a, uint32(l10)))
	bO = *(*int64)(unsafe.Add(a, uint32(l10)+8))
	bP = bO + -1
	if 3 < uint64(bP) {
		goto j
	}
	switch base.I32_wrap_i64(bP) {
	default:
	case 1, 2:
		goto j
	case 3:
		goto av
	}
	bQ = base.I64_reinterpret_f64(n)
	if 18444492273895866367 < uint64(bQ) {
		goto aw
	}
	bR = bQ
ax:
	ag = bR
A:
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = ag
	o = *(*float64)(unsafe.Add(a, uint32(l11)))
	bT = *(*int64)(unsafe.Add(a, uint32(l11)+8))
	bU = bT + -1
	if 3 < uint64(bU) {
		goto k
	}
	switch base.I32_wrap_i64(bU) {
	default:
	case 1, 2:
		goto k
	case 3:
		goto ay
	}
	bV = base.I64_reinterpret_f64(o)
	if 18444492273895866367 < uint64(bV) {
		goto az
	}
	bW = bV
aA:
	ah = bW
B:
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = ah
	p = *(*float64)(unsafe.Add(a, uint32(l12)))
	bY = *(*int64)(unsafe.Add(a, uint32(l12)+8))
	bZ = bY + -1
	if 3 < uint64(bZ) {
		goto l
	}
	switch base.I32_wrap_i64(bZ) {
	default:
	case 1, 2:
		goto l
	case 3:
		goto aB
	}
	b0 = base.I64_reinterpret_f64(p)
	if 18444492273895866367 < uint64(b0) {
		goto aC
	}
	b1 = b0
aD:
	ai = b1
C:
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = ai
	q = *(*float64)(unsafe.Add(a, uint32(l13)))
	b3 = *(*int64)(unsafe.Add(a, uint32(l13)+8))
	b4 = b3 + -1
	if 3 < uint64(b4) {
		goto m
	}
	switch base.I32_wrap_i64(b4) {
	default:
	case 1, 2:
		goto m
	case 3:
		goto aE
	}
	b5 = base.I64_reinterpret_f64(q)
	if 18444492273895866367 < uint64(b5) {
		goto aF
	}
	b6 = b5
aG:
	aj = b6
D:
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = aj
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = b9
	dI = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = dJ
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = b8
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = b9
	Fn1327(m, l3, b+568, b+552, b+536, 11, b+904)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	ca = 1
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = ca
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = s
	cb = 7
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = cb
	E = 2
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = s
	dK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	dL = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = cb
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = dL
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = dK
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = ca
	dM = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = dN
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = s
	Fn49(m, l4, b+520, b+504, b+488, b+472, b+456, b+440)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	dh = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if dh == 0 {
		goto aH
	}
	cc = 2
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = cc
	cd = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = cd
	dO = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = dP
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cd
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cc
	Fn718(m, b+1088, b+424, 88544, b+408, 1143144, 1)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	dQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = dX
	Fn2092(m, b+992, b+392, 100792, 1231272)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	ce = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = cf
	cg = int64(*(*uint8)(unsafe.Add(a, uint32(x)+2912)))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = cg
	eu = *(*float64)(unsafe.Add(a, uint32(x)+2904))
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = eu
	d = 7
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = d
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = e
	ch = 1
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = ch
	ci = -4616189618054758400
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = ci
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = e
	dY = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = dZ
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = e
	d0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = d1
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ch
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ci
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = e
	d2 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = d3
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ce
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = e
	d4 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = d5
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cg
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = d6
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = e
	Fn50(m, b+992, l1, b+376, b+360, b+344, b+328, b+312, b+296, b+280, b+264, b+248, b+232, b+216, b+200, b+184, b+168, b+152)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = d7
	cj = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(l2))) = cj
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cj
	d8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = d8
	Fn51(m, b+992, l1, b+136)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	d9 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ea
	Fn2092(m, b+992, b+120, 87952, 1231344)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	ck = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = ck
	eb = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = eb
	if base.I32_wrap_i64(ck) != 72 {
		goto aI
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, _consts[8])))
	a2 = 72
	a3 = int32(*(*uint16)(unsafe.Add(a, uint32(a1<<1)+uint32(_consts[4]))))
	W = a1 * 12
	C = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[5])))
	dn = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[6])))
	if uint32(dn) <= uint32(C) {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[5]))) = C + a3
	do = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*uint8)(unsafe.Add(a, uint32(do+int32(uint32(C)>>4)))) = uint8(a2)
	w = C
aK:
	D = al + w
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = w + 16
	*(*int32)(unsafe.Add(a, uint32(D))) = 0
	ec = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ed
	a4 = b + 40
	r = *(*float64)(unsafe.Add(a, uint32(a4)))
	cl = *(*int64)(unsafe.Add(a, uint32(a4)+8))
	cm = cl + -1
	if 3 < uint64(cm) {
		goto n
	}
	switch base.I32_wrap_i64(cm) {
	default:
	case 1, 2:
		goto n
	case 3:
		goto aL
	}
	cn = base.I64_reinterpret_f64(r)
	if 18444492273895866367 < uint64(cn) {
		goto aM
	}
	co = cn
aN:
	F = co
E:
	ds = 0
	dt = *(*int32)(unsafe.Add(a, _consts[0]))
	a8 = dt + w
	*(*int32)(unsafe.Add(a, uint32(a8))) = 1
	if F == 0 {
		goto aO
	}
	cq = F
aP:
	*(*int64)(unsafe.Add(a, uint32(a8+ds)+16)) = cq
	*(*int32)(unsafe.Add(a, uint32(D))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+664)) = base.F64_convert_i32_u(w)
	cr = 72
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = cr
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cr
	ee = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = eg
	Fn660(m, b+1072, b+24, b+8)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
aQ:
	ep = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = eq
	m.G0 = b + 3152
	return
V:
	if be == 0 {
		goto s
	}
	dA = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = dB
	I = b + 632
	Y = *(*int64)(unsafe.Add(a, uint32(I)+8))
	if Y != 1 {
		goto aR
	}
	cu = *(*float64)(unsafe.Add(a, uint32(I)))
	cv = float64(0)
	y = base.F64_gt(cu, cv) | base.F64_lt(cu, cv)
o:
	if y == 0 {
		goto s
	}
	goto r
aR:
	ak = *(*float64)(unsafe.Add(a, uint32(I)))
	if Y&-129 == 67 {
		cH = 0
		cI = *(*int32)(unsafe.Add(a, _consts[0]))
		cJ = *(*int32)(unsafe.Add(a, uint32(cI+base.I32_trunc_sat_f64_u(ak))))
		y = base.B2i32(cJ != cH)
		goto o
	}
	if Y == 4 {
		y = base.F64_ne(ak, float64(0))
		goto o
	}
	y = base.B2i32(base.I32_trunc_sat_f64_u(ak) != 0)
	goto o
W:
	cO = Fn1985(m, aq, 7)
	a = m.M
	A = cO
	goto X
Y:
	at = ar
	goto Z
c:
	Z = bf<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto t
aa:
	if base.F64_ge(f, float64(0)) == 0 {
		goto aS
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto c
	}
aS:
	if base.F64_ge(f, float64(2.251799813685248e+15)) == 0 {
		goto F
	}
	if base.F64_lt(f, float64(2.251804108652544e+15)) == 0 {
		goto F
	}
	aw = base.I32_trunc_sat_f64_u(base.F64_add(f, float64(-2.251799813685248e+15)))
aT:
	Z = base.I64_extend_i32_u(aw) | -2212217395085312
	goto t
ab:
	bi = 9221120237041090560
	goto ac
F:
	cT = 0
	au = Fn1963(m, cT, 4)
	a = m.M
	cU = *(*int32)(unsafe.Add(a, _consts[0]))
	K = au + cU
	bj = base.I64_trunc_sat_f64_u(base.F64_abs(f))
	*(*int64)(unsafe.Add(a, uint32(K)+8)) = bj
	*(*int32)(unsafe.Add(a, uint32(K))) = base.F64_lt(f, float64(0))
	if uint64(bj) < 4294967296 {
		goto aU
	}
	av = 2
aV:
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = av
	aw = au
	goto aT
aU:
	av = 1
	goto aV
d:
	aa = bk<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto u
ad:
	if base.F64_ge(g, float64(0)) == 0 {
		goto aW
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto d
	}
aW:
	if base.F64_ge(g, float64(2.251799813685248e+15)) == 0 {
		goto G
	}
	if base.F64_lt(g, float64(2.251804108652544e+15)) == 0 {
		goto G
	}
	az = base.I32_trunc_sat_f64_u(base.F64_add(g, float64(-2.251799813685248e+15)))
aX:
	aa = base.I64_extend_i32_u(az) | -2212217395085312
	goto u
ae:
	bn = 9221120237041090560
	goto af
G:
	cV = 0
	ax = Fn1963(m, cV, 4)
	a = m.M
	cW = *(*int32)(unsafe.Add(a, _consts[0]))
	L = ax + cW
	bo = base.I64_trunc_sat_f64_u(base.F64_abs(g))
	*(*int64)(unsafe.Add(a, uint32(L)+8)) = bo
	*(*int32)(unsafe.Add(a, uint32(L))) = base.F64_lt(g, float64(0))
	if uint64(bo) < 4294967296 {
		goto aY
	}
	ay = 2
aZ:
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = ay
	az = ax
	goto aX
aY:
	ay = 1
	goto aZ
e:
	ab = bp<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(h)) | -2251799813685248
	goto v
ag:
	if base.F64_ge(h, float64(0)) == 0 {
		goto a0
	}
	if base.F64_lt(h, float64(4.294967296e+09)) != 0 {
		goto e
	}
a0:
	if base.F64_ge(h, float64(2.251799813685248e+15)) == 0 {
		goto H
	}
	if base.F64_lt(h, float64(2.251804108652544e+15)) == 0 {
		goto H
	}
	aC = base.I32_trunc_sat_f64_u(base.F64_add(h, float64(-2.251799813685248e+15)))
a1:
	ab = base.I64_extend_i32_u(aC) | -2212217395085312
	goto v
ah:
	bs = 9221120237041090560
	goto ai
H:
	cX = 0
	aA = Fn1963(m, cX, 4)
	a = m.M
	cY = *(*int32)(unsafe.Add(a, _consts[0]))
	N = aA + cY
	bt = base.I64_trunc_sat_f64_u(base.F64_abs(h))
	*(*int64)(unsafe.Add(a, uint32(N)+8)) = bt
	*(*int32)(unsafe.Add(a, uint32(N))) = base.F64_lt(h, float64(0))
	if uint64(bt) < 4294967296 {
		goto a2
	}
	aB = 2
a3:
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = aB
	aC = aA
	goto a1
a2:
	aB = 1
	goto a3
f:
	ac = bu<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(i)) | -2251799813685248
	goto w
aj:
	if base.F64_ge(i, float64(0)) == 0 {
		goto a4
	}
	if base.F64_lt(i, float64(4.294967296e+09)) != 0 {
		goto f
	}
a4:
	if base.F64_ge(i, float64(2.251799813685248e+15)) == 0 {
		goto I
	}
	if base.F64_lt(i, float64(2.251804108652544e+15)) == 0 {
		goto I
	}
	aF = base.I32_trunc_sat_f64_u(base.F64_add(i, float64(-2.251799813685248e+15)))
a5:
	ac = base.I64_extend_i32_u(aF) | -2212217395085312
	goto w
ak:
	bx = 9221120237041090560
	goto al
I:
	cZ = 0
	aD = Fn1963(m, cZ, 4)
	a = m.M
	c0 = *(*int32)(unsafe.Add(a, _consts[0]))
	O = aD + c0
	by = base.I64_trunc_sat_f64_u(base.F64_abs(i))
	*(*int64)(unsafe.Add(a, uint32(O)+8)) = by
	*(*int32)(unsafe.Add(a, uint32(O))) = base.F64_lt(i, float64(0))
	if uint64(by) < 4294967296 {
		goto a6
	}
	aE = 2
a7:
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = aE
	aF = aD
	goto a5
a6:
	aE = 1
	goto a7
g:
	ad = bz<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(j)) | -2251799813685248
	goto x
am:
	if base.F64_ge(j, float64(0)) == 0 {
		goto a8
	}
	if base.F64_lt(j, float64(4.294967296e+09)) != 0 {
		goto g
	}
a8:
	if base.F64_ge(j, float64(2.251799813685248e+15)) == 0 {
		goto J
	}
	if base.F64_lt(j, float64(2.251804108652544e+15)) == 0 {
		goto J
	}
	aI = base.I32_trunc_sat_f64_u(base.F64_add(j, float64(-2.251799813685248e+15)))
a9:
	ad = base.I64_extend_i32_u(aI) | -2212217395085312
	goto x
an:
	bC = 9221120237041090560
	goto ao
J:
	c1 = 0
	aG = Fn1963(m, c1, 4)
	a = m.M
	c2 = *(*int32)(unsafe.Add(a, _consts[0]))
	P = aG + c2
	bD = base.I64_trunc_sat_f64_u(base.F64_abs(j))
	*(*int64)(unsafe.Add(a, uint32(P)+8)) = bD
	*(*int32)(unsafe.Add(a, uint32(P))) = base.F64_lt(j, float64(0))
	if uint64(bD) < 4294967296 {
		goto ba
	}
	aH = 2
bb:
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = aH
	aI = aG
	goto a9
ba:
	aH = 1
	goto bb
h:
	ae = bE<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(k)) | -2251799813685248
	goto y
ap:
	if base.F64_ge(k, float64(0)) == 0 {
		goto bc
	}
	if base.F64_lt(k, float64(4.294967296e+09)) != 0 {
		goto h
	}
bc:
	if base.F64_ge(k, float64(2.251799813685248e+15)) == 0 {
		goto K
	}
	if base.F64_lt(k, float64(2.251804108652544e+15)) == 0 {
		goto K
	}
	aL = base.I32_trunc_sat_f64_u(base.F64_add(k, float64(-2.251799813685248e+15)))
bd:
	ae = base.I64_extend_i32_u(aL) | -2212217395085312
	goto y
aq:
	bH = 9221120237041090560
	goto ar
K:
	c3 = 0
	aJ = Fn1963(m, c3, 4)
	a = m.M
	c4 = *(*int32)(unsafe.Add(a, _consts[0]))
	Q = aJ + c4
	bI = base.I64_trunc_sat_f64_u(base.F64_abs(k))
	*(*int64)(unsafe.Add(a, uint32(Q)+8)) = bI
	*(*int32)(unsafe.Add(a, uint32(Q))) = base.F64_lt(k, float64(0))
	if uint64(bI) < 4294967296 {
		goto be
	}
	aK = 2
bf:
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = aK
	aL = aJ
	goto bd
be:
	aK = 1
	goto bf
i:
	af = bJ<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(l)) | -2251799813685248
	goto z
as:
	if base.F64_ge(l, float64(0)) == 0 {
		goto bg
	}
	if base.F64_lt(l, float64(4.294967296e+09)) != 0 {
		goto i
	}
bg:
	if base.F64_ge(l, float64(2.251799813685248e+15)) == 0 {
		goto L
	}
	if base.F64_lt(l, float64(2.251804108652544e+15)) == 0 {
		goto L
	}
	aO = base.I32_trunc_sat_f64_u(base.F64_add(l, float64(-2.251799813685248e+15)))
bh:
	af = base.I64_extend_i32_u(aO) | -2212217395085312
	goto z
at:
	bM = 9221120237041090560
	goto au
L:
	c5 = 0
	aM = Fn1963(m, c5, 4)
	a = m.M
	c6 = *(*int32)(unsafe.Add(a, _consts[0]))
	R = aM + c6
	bN = base.I64_trunc_sat_f64_u(base.F64_abs(l))
	*(*int64)(unsafe.Add(a, uint32(R)+8)) = bN
	*(*int32)(unsafe.Add(a, uint32(R))) = base.F64_lt(l, float64(0))
	if uint64(bN) < 4294967296 {
		goto bi
	}
	aN = 2
bj:
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = aN
	aO = aM
	goto bh
bi:
	aN = 1
	goto bj
j:
	ag = bO<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(n)) | -2251799813685248
	goto A
av:
	if base.F64_ge(n, float64(0)) == 0 {
		goto bk
	}
	if base.F64_lt(n, float64(4.294967296e+09)) != 0 {
		goto j
	}
bk:
	if base.F64_ge(n, float64(2.251799813685248e+15)) == 0 {
		goto M
	}
	if base.F64_lt(n, float64(2.251804108652544e+15)) == 0 {
		goto M
	}
	aR = base.I32_trunc_sat_f64_u(base.F64_add(n, float64(-2.251799813685248e+15)))
bl:
	ag = base.I64_extend_i32_u(aR) | -2212217395085312
	goto A
aw:
	bR = 9221120237041090560
	goto ax
M:
	c7 = 0
	aP = Fn1963(m, c7, 4)
	a = m.M
	c8 = *(*int32)(unsafe.Add(a, _consts[0]))
	S = aP + c8
	bS = base.I64_trunc_sat_f64_u(base.F64_abs(n))
	*(*int64)(unsafe.Add(a, uint32(S)+8)) = bS
	*(*int32)(unsafe.Add(a, uint32(S))) = base.F64_lt(n, float64(0))
	if uint64(bS) < 4294967296 {
		goto bm
	}
	aQ = 2
bn:
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = aQ
	aR = aP
	goto bl
bm:
	aQ = 1
	goto bn
k:
	ah = bT<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(o)) | -2251799813685248
	goto B
ay:
	if base.F64_ge(o, float64(0)) == 0 {
		goto bo
	}
	if base.F64_lt(o, float64(4.294967296e+09)) != 0 {
		goto k
	}
bo:
	if base.F64_ge(o, float64(2.251799813685248e+15)) == 0 {
		goto N
	}
	if base.F64_lt(o, float64(2.251804108652544e+15)) == 0 {
		goto N
	}
	aU = base.I32_trunc_sat_f64_u(base.F64_add(o, float64(-2.251799813685248e+15)))
bp:
	ah = base.I64_extend_i32_u(aU) | -2212217395085312
	goto B
az:
	bW = 9221120237041090560
	goto aA
N:
	c9 = 0
	aS = Fn1963(m, c9, 4)
	a = m.M
	da = *(*int32)(unsafe.Add(a, _consts[0]))
	T = aS + da
	bX = base.I64_trunc_sat_f64_u(base.F64_abs(o))
	*(*int64)(unsafe.Add(a, uint32(T)+8)) = bX
	*(*int32)(unsafe.Add(a, uint32(T))) = base.F64_lt(o, float64(0))
	if uint64(bX) < 4294967296 {
		goto bq
	}
	aT = 2
br:
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = aT
	aU = aS
	goto bp
bq:
	aT = 1
	goto br
l:
	ai = bY<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(p)) | -2251799813685248
	goto C
aB:
	if base.F64_ge(p, float64(0)) == 0 {
		goto bs
	}
	if base.F64_lt(p, float64(4.294967296e+09)) != 0 {
		goto l
	}
bs:
	if base.F64_ge(p, float64(2.251799813685248e+15)) == 0 {
		goto O
	}
	if base.F64_lt(p, float64(2.251804108652544e+15)) == 0 {
		goto O
	}
	aX = base.I32_trunc_sat_f64_u(base.F64_add(p, float64(-2.251799813685248e+15)))
bt:
	ai = base.I64_extend_i32_u(aX) | -2212217395085312
	goto C
aC:
	b1 = 9221120237041090560
	goto aD
O:
	db = 0
	aV = Fn1963(m, db, 4)
	a = m.M
	dc = *(*int32)(unsafe.Add(a, _consts[0]))
	U = aV + dc
	b2 = base.I64_trunc_sat_f64_u(base.F64_abs(p))
	*(*int64)(unsafe.Add(a, uint32(U)+8)) = b2
	*(*int32)(unsafe.Add(a, uint32(U))) = base.F64_lt(p, float64(0))
	if uint64(b2) < 4294967296 {
		goto bu
	}
	aW = 2
bv:
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = aW
	aX = aV
	goto bt
bu:
	aW = 1
	goto bv
m:
	aj = b3<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(q)) | -2251799813685248
	goto D
aE:
	if base.F64_ge(q, float64(0)) == 0 {
		goto bw
	}
	if base.F64_lt(q, float64(4.294967296e+09)) != 0 {
		goto m
	}
bw:
	if base.F64_ge(q, float64(2.251799813685248e+15)) == 0 {
		goto P
	}
	if base.F64_lt(q, float64(2.251804108652544e+15)) == 0 {
		goto P
	}
	a0 = base.I32_trunc_sat_f64_u(base.F64_add(q, float64(-2.251799813685248e+15)))
bx:
	aj = base.I64_extend_i32_u(a0) | -2212217395085312
	goto D
aF:
	b6 = 9221120237041090560
	goto aG
P:
	dd = 0
	aY = Fn1963(m, dd, 4)
	a = m.M
	de = *(*int32)(unsafe.Add(a, _consts[0]))
	V = aY + de
	b7 = base.I64_trunc_sat_f64_u(base.F64_abs(q))
	*(*int64)(unsafe.Add(a, uint32(V)+8)) = b7
	*(*int32)(unsafe.Add(a, uint32(V))) = base.F64_lt(q, float64(0))
	if uint64(b7) < 4294967296 {
		goto by
	}
	aZ = 2
bz:
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = aZ
	a0 = aY
	goto bx
by:
	aZ = 1
	goto bz
aH:
	Fn1983(m, 42, 72808)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aI:
	eh = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ei
	Fn2092(m, b+1024, b+104, 108416, 1267920)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	ej = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = el
	em = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = em
	en = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = eo
	Fn1291(m, b+1072, b+88, b+72, b+56)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	goto aQ
aJ:
	dp = Fn1985(m, a3, a2)
	a = m.M
	w = dp
	goto aK
n:
	F = cl<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(r)) | -2251799813685248
	goto E
aL:
	if base.F64_ge(r, float64(0)) == 0 {
		goto bA
	}
	if base.F64_lt(r, float64(4.294967296e+09)) != 0 {
		goto n
	}
bA:
	if base.F64_ge(r, float64(2.251799813685248e+15)) == 0 {
		goto Q
	}
	if base.F64_lt(r, float64(2.251804108652544e+15)) == 0 {
		goto Q
	}
	a7 = base.I32_trunc_sat_f64_u(base.F64_add(r, float64(-2.251799813685248e+15)))
bB:
	F = base.I64_extend_i32_u(a7) | -2212217395085312
	goto E
aM:
	co = 9221120237041090560
	goto aN
Q:
	dq = 0
	a5 = Fn1963(m, dq, 4)
	a = m.M
	dr = *(*int32)(unsafe.Add(a, _consts[0]))
	X = a5 + dr
	cp = base.I64_trunc_sat_f64_u(base.F64_abs(r))
	*(*int64)(unsafe.Add(a, uint32(X)+8)) = cp
	*(*int32)(unsafe.Add(a, uint32(X))) = base.F64_lt(r, float64(0))
	if uint64(cp) < 4294967296 {
		goto bC
	}
	a6 = 2
bD:
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = a6
	a7 = a5
	goto bB
bC:
	a6 = 1
	goto bD
aO:
	cq = -2243003720663040
	goto aP
}
func Fn166(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var co, b, cp, cq, aH, T, cr, cs, ct, cu, aI, cv, U, cw, cx, cy int32
	var aJ, cz, aK, aL, V, z, cA, cB, cC, cD, A, cE, cF, B, aM, aN int32
	var aO, aP, e, s, aQ, C, cG, cH, cI, cJ, cK, cL, D, cM, cN, cO int32
	var cP, cQ, cR, cS, aR, W, E, X, cT, aS, Y, aT, aU, Z, aa, ab int32
	var aV, h, i, ac, cU, cV, cW, aW, cX, cY, cZ, c0, c1, c2, ad, c3 int32
	var c4, c5, F, aX, aY, aZ, ae, c6, a0, a1, c7, c8, af, ag, ah, a2 int32
	var a3, a4, a5, ai, t, c9, da, db, dc, q, dd, c, a6, a7, de, aj int32
	var df, a8, a9, ba, l, dg, dh, di, bb, dj, dk, dl, dm, bc, G, dn int32
	var do, dp, bd, H, be, bf, dq, bg, I, dr, J, bh, ds, K, bi, u int32
	var bj, bk, v, ak, dt, al, am, du, bl, bm, bn, dv, bo, bp, dw, dx int32
	var bq, dy, dz, w, dA, br, bs, dB, bt, bu, dC, bv, bw, an, L, dD int32
	var dE, dF, dG, N, dH, dI, O, bx, by, bz, f, dJ, bA, dK, dL, j int32
	var dM, x, ao, bB, ap, dN, dO, dP, aq, ar, as, dQ, dR, bC, bD, dS int32
	var dT, at, au, av, dU int32
	var d, bE, bF, bG, dV, dW, dX, dY, bH, bI, dZ, d0, d1, bJ, d2, d3 int64
	var d4, d5, bK, d6, d7, bL, d8, d9, bM, bN, ea, eb, ec, aw, bO, bP int64
	var ed, ee, bQ, bR, bS, ef, eg, eh, ei, ej, ek, el, bT, n, bU, bV int64
	var em, en, eo, ep, eq, er, bW, es, et, ax, eu, P, bX, ev, ew, ex int64
	var y, bY, ey, ez, eA, o, eB, ay, bZ, eC, eD, az, eE, eF, eG, eH int64
	var eI, eJ, eK, eL, eM, eN, eO, eP, eQ, eR, eS, eT, eU, eV, eW, eX int64
	var eY, eZ, e0, e1, e2, e3, e4, b0, e5, e6, e7, e8, e9, fa, fb, fc int64
	var fd, fe, ff, fg, fh, fi, aA, fj, fk, fl, fm, fn, fo, fp, fq, fr int64
	var fs, ft, aB, b1, fu, fv, fw, fx, fy, fz, fA, fB, b2, b3, fC, b4 int64
	var fD, fE, fF, fG, fH, fI, fJ, fK, fL, fM, fN int64
	var b5, b6, b7, fO, b8, fP, Q, b9, fQ, fR, ca, aC, fS, fT, cb, cc float64
	var fU, fV, cd, ce, cf, cg, aD, r, fW, ch, g, fX, ci, fY, fZ, cj float64
	var f0, aE, f1, f2, f3, p, f4, R, S, k, ck, aF, cl, f5, f6, aG float64
	var f7, cm, f8, f9, cn, ga, gb, gc, gd float64
	_, _ = cI, cP
	co = m.G0
	b = co - 2976
	m.G0 = b
	if 33030144 <= uint32(b+928) {
		goto q
	}
	cp = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(cp-(b+928)) < 131073 {
		goto q
	}
	Fn465(m, b+928)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
q:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = d
	b5 = *(*float64)(unsafe.Add(a, uint32(l6)))
	bE = int64(*(*uint32)(unsafe.Add(a, uint32(l6)+8)))
	if bE == d {
		goto H
	}
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = 4607182418800017408
I:
	T = base.I32_wrap_i64(bE)
	if T < 6 {
		goto h
	}
	if base.B2i32(T == 7)&base.B2i32(base.I32_trunc_sat_f64_u(b5) == 0) != 0 {
		goto h
	}
	if T|128 == 195 {
		goto h
	}
	bF = 195
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = bF
	bG = 4674136079861809152
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = bG
	dV = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = dW
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bF
	Fn651(m, b+896, b+672, b+656)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
J:
	bH = 0
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = bH
	bI = 195
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bI
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = d0
	Fn888(m, b+800, b+640, b+624)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+808))
	fO = *(*float64)(unsafe.Add(a, uint32(b)+800))
	b8 = fO
	bJ = d1
K:
	d2 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = d3
	Fn2092(m, b+912, b+608, 73544, 1244016)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	cu = *(*int32)(unsafe.Add(a, uint32(b)+920))
	if cu == 0 {
		goto L
	}
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = 4607182418800017408
	b9 = float64(1)
M:
	d4 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = d5
	Fn2092(m, b+880, b+592, 73544, 1244088)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+888))
	if U < 6 {
		goto i
	}
	fQ = *(*float64)(unsafe.Add(a, uint32(b)+880))
	if base.B2i32(U == 7)&base.B2i32(base.I32_trunc_sat_f64_u(fQ) == 0) != 0 {
		goto i
	}
	if U|128 == 195 {
		goto i
	}
	bK = 195
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bK
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = d7
	bL = 4674136079861809152
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bK
	Fn651(m, b+864, b+576, b+560)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
N:
	bM = 0
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bM
	bN = 195
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bN
	ea = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = eb
	Fn888(m, b+800, b+544, b+528)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	ec = *(*int64)(unsafe.Add(a, uint32(b)+808))
	fR = *(*float64)(unsafe.Add(a, uint32(b)+800))
	ca = b9
	aC = fR
	aw = ec
O:
	bO = 4679790318407647232
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bO
	bP = 195
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bP
	ed = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ee
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bP
	Fn604(m, b+800, b+512, b+496)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	fS = *(*float64)(unsafe.Add(a, uint32(b)+800))
	if base.F64_eq(fS, float64(0)) != 0 {
		goto P
	}
	aJ = b + 800
	cz = 2
	aK = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
	aL = int32(*(*uint16)(unsafe.Add(a, uint32(aK<<1)+uint32(_consts[4]))))
	V = aK * 12
	z = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[5])))
	cA = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[6])))
	if uint32(cA) <= uint32(z) {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[5]))) = z + aL
	cB = *(*int32)(unsafe.Add(a, _consts[7]))
	cC = 7
	*(*uint8)(unsafe.Add(a, uint32(cB+int32(uint32(z)>>4)))) = uint8(cC)
	A = z
R:
	*(*int64)(unsafe.Add(a, uint32(aJ)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(aJ))) = base.F64_convert_i32_u(A)
	cE = 0
	cF = *(*int32)(unsafe.Add(a, _consts[0]))
	B = cF + A
	*(*uint16)(unsafe.Add(a, uint32(B)+2)) = uint16(cz)
	*(*uint16)(unsafe.Add(a, uint32(B))) = uint16(cE)
	*(*int64)(unsafe.Add(a, uint32(B)+4)) = 65536
	aM = A + 16
	aN = 2147483647
	if uint32(aM) < uint32(aN) {
		goto S
	}
	aO = aN
T:
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = aO
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = bR
	*(*int64)(unsafe.Add(a, uint32(l6)+8)) = bQ
	*(*int64)(unsafe.Add(a, uint32(l6))) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = bS
	ef = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = ef
	aP = 0
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	if base.I32_wrap_i64(bS) != 7 {
		D = aP
		goto j
	}
	fT = *(*float64)(unsafe.Add(a, uint32(b)+912))
	s = base.I32_trunc_sat_f64_u(fT)
	aQ = e + s
	C = int32(*(*uint16)(unsafe.Add(a, uint32(aQ)+6)))
	if C == 0 {
		D = s
		goto j
	}
	eg = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = eh
	cG = Fn706(m, b+480)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	if cG != 0 {
		D = s
		goto j
	}
	cI = 0
	cJ = *(*int32)(unsafe.Add(a, _consts[0]))
	cK = *(*int32)(unsafe.Add(a, _consts[10]))
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(cJ+cK+C*24)+22)))
	if cL == 0 {
		goto U
	}
	D = s
j:
	ei = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ej
	Fn848(m, b+800, b+464)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	ek = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = el
	cb = *(*float64)(unsafe.Add(a, uint32(b)+896))
	cN = *(*int32)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(cb))))
	cc = cb
	aR = aP
	W = D
	E = 65536
	X = cN
V:
	cT = *(*int32)(unsafe.Add(a, _consts[11]))
	if X == 0 {
		w = e
		goto r
	}
	aS = e + W
	bT = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	Y = e + base.I32_trunc_sat_f64_u(cc)
	fU = *(*float64)(unsafe.Add(a, uint32(l6)))
	aT = base.I32_trunc_sat_f64_u(fU)
	aU = e + aT
	fV = *(*float64)(unsafe.Add(a, uint32(l5)))
	Z = base.I32_trunc_sat_f64_u(fV)
	aa = e + Z
	ab = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	aV = base.I32_wrap_i64(bT)
	h = aR + e + 9
	i = 0
	ac = e
W:
	if E != 65536 {
		goto X
	}
	cU = *(*int32)(unsafe.Add(a, uint32(Y)))
	if uint32(cU) <= uint32(i) {
		goto k
	}
	cV = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	if uint32(cV) <= uint32(i) {
		goto k
	}
	cW = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	n = *(*int64)(unsafe.Add(a, uint32(ac+cW)))
	if n == 0 {
		goto k
	}
	if 18444492273895866367 < uint64(n) {
		goto Y
	}
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = n
l:
	em = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = em
	en = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = en
Z:
	cZ = int32(*(*uint16)(unsafe.Add(a, uint32(aS)+6)))
	if E == cZ {
		goto d
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(b)+920))
	if c0 != 7 {
		goto aa
	}
	c1 = *(*int32)(unsafe.Add(a, _consts[11]))
	if c1 == cT {
		goto d
	}
aa:
	eo = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = er
	Fn623(m, b+720, b+448, b+432)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	bW = *(*int64)(unsafe.Add(a, uint32(b)+728))
	if 1 < uint64(bW+-1) {
		goto ab
	}
	cd = *(*float64)(unsafe.Add(a, uint32(b)+720))
	ce = float64(0)
	if base.F64_gt(cd, ce)|base.F64_lt(cd, ce) == 1 {
		goto d
	}
c:
	bq = i + 1
	if X != bq {
		h = h + 12
		i = bq
		ac = ac + 8
		goto W
	}
	w = e
r:
	fs = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ft
	Fn2092(m, b+800, b+64, 73688, 1244160)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	aB = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = aB
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = b1
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = aB
	*(*int64)(unsafe.Add(a, uint32(l5))) = b1
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = base.F64_convert_i32_u(l1)
	br = w + l1
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(br)+16)))
	cm = *(*float64)(unsafe.Add(a, uint32(br)+8))
	fu = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = fv
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = cm
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = base.I64_extend_i32_u(bs) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = aw
	if base.I32_wrap_i64(aB) != 0 {
		goto s
	}
	f8 = *(*float64)(unsafe.Add(a, uint32(l5)))
	if base.I32_trunc_sat_f64_u(f8) != 0 {
		goto s
	}
	bt = 7
	cn = float64(0)
ac:
	fw = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = fx
	bu = b + 800
	dC = 5
	bv = int32(*(*uint8)(unsafe.Add(a, _consts[12])))
	bw = int32(*(*uint16)(unsafe.Add(a, uint32(bv<<1)+uint32(_consts[4]))))
	an = bv * 12
	L = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[5])))
	dD = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[6])))
	if uint32(dD) <= uint32(L) {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[5]))) = L + bw
	dE = *(*int32)(unsafe.Add(a, _consts[7]))
	dF = 7
	*(*uint8)(unsafe.Add(a, uint32(dE+int32(uint32(L)>>4)))) = uint8(dF)
	N = L
ae:
	*(*int64)(unsafe.Add(a, uint32(bu)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(bu))) = base.F64_convert_i32_u(N)
	dH = 0
	dI = *(*int32)(unsafe.Add(a, _consts[0]))
	O = dI + N
	*(*uint16)(unsafe.Add(a, uint32(O)+2)) = uint16(dC)
	*(*uint16)(unsafe.Add(a, uint32(O))) = uint16(dH)
	*(*int64)(unsafe.Add(a, uint32(O)+4)) = 65536
	bx = N + 16
	by = 2147483647
	if uint32(bx) < uint32(by) {
		goto af
	}
	bz = by
ag:
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = bz
	fy = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = fy
	fz = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = fz
	ga = *(*float64)(unsafe.Add(a, uint32(b)+832))
	f = w + base.I32_trunc_sat_f64_u(ga)
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(bs)
	*(*float64)(unsafe.Add(a, uint32(f)+24)) = cm
	gb = *(*float64)(unsafe.Add(a, uint32(b)+880))
	*(*float64)(unsafe.Add(a, uint32(f)+32)) = gb
	fA = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*float64)(unsafe.Add(a, uint32(f)+40)) = aC
	*(*uint8)(unsafe.Add(a, uint32(f)+17)) = uint8(fA)
	*(*float64)(unsafe.Add(a, uint32(f)+48)) = cn
	*(*uint8)(unsafe.Add(a, uint32(f)+18)) = uint8(aw)
	*(*uint8)(unsafe.Add(a, uint32(f)+19)) = uint8(bt)
	gc = *(*float64)(unsafe.Add(a, uint32(b)+848))
	*(*float64)(unsafe.Add(a, uint32(f)+56)) = gc
	fB = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*uint8)(unsafe.Add(a, uint32(f)+20)) = uint8(fB)
	dJ = 5
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(dJ)
	bA = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[13])))
	if bA != 0 {
		goto ah
	}
	dK = 0
	dL = m.G0
	j = dL - 32
	m.G0 = j
	dM = *(*int32)(unsafe.Add(a, _consts[0]))
	x = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[14])))
	ao = Fn2053(m, x, x)
	a = m.M
	bB = x << 3
	if bB == dK {
		goto ai
	}
	ap = *(*int32)(unsafe.Add(a, _consts[0]))
	dN = *(*int32)(unsafe.Add(a, uint32(ap+ao)+4))
	base.MemoryCopy(m, ap+dN, ap+107128, bB)
ai:
	if x < 1 {
		goto aj
	}
	dO = 0
	dP = *(*int32)(unsafe.Add(a, _consts[0]))
	aq = 107128
	ar = dO
	as = dP
ak:
	b2 = *(*int64)(unsafe.Add(a, uint32(as+aq)))
	if b2&-8796093022208 != -1618481116086272 {
		bC = as
		goto al
	}
	dQ = Fn2062(m, base.I32_wrap_i64(b2))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(j)+16)) = base.F64_convert_i32_u(dQ)
	b3 = 72
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = b3
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = b3
	fC = *(*int64)(unsafe.Add(a, uint32(j)+16))
	*(*int64)(unsafe.Add(a, uint32(j))) = fC
	Fn2059(m, ao, ar, j)
	a = m.M
	dR = *(*int32)(unsafe.Add(a, _consts[0]))
	bC = dR
al:
	bD = ar + 1
	if x != bD {
		aq = aq + 8
		ar = bD
		as = bC
		goto ak
	}
aj:
	m.G0 = j + 32
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_u(ao)
	b4 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = b4
	fD = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = fE
	fF = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = fF
	Fn994(m, b+800, b+48, 1063872, b+32)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
am:
	dT = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if dT == 0 {
		goto an
	}
	fG = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = fI
	fJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = fJ
	at = b + 16
	au = *(*int32)(unsafe.Add(a, uint32(at)+8))
	if au < 6 {
		goto t
	}
	if au&2147483519 == 67 {
		goto t
	}
	gd = *(*float64)(unsafe.Add(a, uint32(at)))
	if base.B2i32(au != 7)|base.B2i32(base.I32_trunc_sat_f64_u(gd) != 0) != 0 {
		av = at
		goto ao
	}
t:
	av = b
ao:
	fK = *(*int64)(unsafe.Add(a, uint32(av)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(av)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = fL
ap:
	m.G0 = b + 2976
	return
a:
	return
H:
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = 2
	b6 = float64(0)
	aH = base.I32_trunc_sat_f64_u(b5)
	if aH != 0 {
		goto aq
	}
	b7 = b6
ar:
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = b7
	if aH != 0 {
		goto I
	}
	b8 = b6
	bJ = 7
	goto K
aq:
	b7 = float64(1)
	goto ar
h:
	dX = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = dY
	goto J
L:
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = 2
	fP = *(*float64)(unsafe.Add(a, uint32(b)+912))
	aI = base.I32_trunc_sat_f64_u(fP)
	if aI != 0 {
		goto as
	}
	Q = float64(0)
at:
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = Q
	if aI == 0 {
		ca = Q
		aC = b8
		aw = bJ
		goto O
	}
	b9 = Q
	goto M
as:
	Q = float64(1)
	goto at
i:
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = d9
	goto N
au:
	Fn1983(m, 42, 72808)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
P:
	fq = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(l6)+8)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(l6))) = fr
	dz = *(*int32)(unsafe.Add(a, _consts[0]))
	w = dz
	goto r
Q:
	cD = Fn1985(m, aL, 7)
	a = m.M
	A = cD
	goto R
S:
	aO = aM
	goto T
U:
	cO = int32(*(*uint16)(unsafe.Add(a, uint32(aQ))))
	cP = 0
	cQ = *(*int32)(unsafe.Add(a, _consts[0]))
	cR = *(*int32)(unsafe.Add(a, _consts[10]))
	cS = *(*int32)(unsafe.Add(a, uint32(cQ+cR+C*24)+8))
	cc = ca
	aR = cS + 8
	W = s
	E = C
	X = cO
	goto V
av:
	Fn1983(m, 42, 72808)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bV = 0
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = bV
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = bV
	goto l
X:
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(h+-1))))
	if cX&4 == 0 {
		goto c
	}
	bU = int64(*(*uint8)(unsafe.Add(a, uint32(h))))
	if bU == 5 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = bU
	cY = *(*int32)(unsafe.Add(a, uint32(h+-5)))
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = base.F64_convert_i32_u(cY)
	goto Z
Y:
	if n&4398046511104 != 0 {
		aW = b + 800
		*(*int64)(unsafe.Add(a, uint32(aW)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aW))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(n)), float64(2.251799813685248e+15))
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = int64(uint64(n)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_u(base.I32_wrap_i64(n))
	goto l
d:
	eu = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = eu
	P = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = P
	r = *(*float64)(unsafe.Add(a, uint32(b)+880))
	aX = b + 400
	aY = 73544
	aZ = 3
	bX = *(*int64)(unsafe.Add(a, uint32(aX)+8))
	if bX&-129 == 67 {
		goto aw
	}
	t = 0
m:
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = 2
	if t != 0 {
		goto ax
	}
	ch = float64(1)
ay:
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = ch
	if t != 0 {
		goto c
	}
	ev = int64(*(*uint32)(unsafe.Add(a, uint32(b)+888)))
	g = *(*float64)(unsafe.Add(a, uint32(b)+880))
	if ab == 72 {
		goto az
	}
	if ab != 7 {
		goto aA
	}
	if W != Z {
		goto b
	}
	c9 = int32(*(*uint16)(unsafe.Add(a, uint32(aS)+6)))
	if E != c9 {
		goto b
	}
	da = *(*int32)(unsafe.Add(a, uint32(h+-5)))
	if da != base.I32_trunc_sat_f64_u(r) {
		goto b
	}
	db = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if base.I32_wrap_i64(P) != db {
		goto b
	}
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(h+-1))))
	if dc&1 != 0 {
		goto b
	}
	ew = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ex
	q = b + 848
	dd = m.G0
	c = dd - 48
	m.G0 = c
	a6 = *(*int32)(unsafe.Add(a, _consts[0]))
	fX = *(*float64)(unsafe.Add(a, uint32(b+336)))
	a7 = a6 + base.I32_trunc_sat_f64_u(fX)
	de = *(*int32)(unsafe.Add(a, uint32(a7)+12))
	aj = a6 + de
	df = int32(*(*uint16)(unsafe.Add(a, uint32(a7)+6)))
	if df != 0 {
		goto aB
	}
	a8 = aj + i*20
	ci = *(*float64)(unsafe.Add(a, uint32(a8)+8))
	y = int64(*(*uint8)(unsafe.Add(a, uint32(a8)+17)))
	if y != 58 {
		goto aC
	}
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = y
	*(*float64)(unsafe.Add(a, uint32(c)+16)) = ci
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = y
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = y
	bY = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = bY
	*(*int64)(unsafe.Add(a, uint32(c))) = bY
	Fn2072(m, c+32, c)
	a = m.M
	ey = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(q))) = ez
u:
	m.G0 = c + 48
aD:
	if ev != 1 {
		goto aE
	}
	switch aV + -72 {
	case 0:
		goto aF
	case 1, 2, 3, 4, 5, 6, 7, 8:
		goto aG
	case 9:
		goto aH
	default:
	}
	if aV == 0 {
		goto au
	}
aG:
	fc = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = fh
	Fn650(m, b+800, b+112, b+96, b+80)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
aI:
	fi = *(*int64)(unsafe.Add(a, uint32(b)+808))
	f6 = *(*float64)(unsafe.Add(a, uint32(b)+800))
	aG = f6
	aA = fi
v:
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = aA
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = aG
	goto c
ab:
	if bW == 0 {
		goto c
	}
	es = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = es
	et = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = et
	ad = b + 416
	ax = *(*int64)(unsafe.Add(a, uint32(ad)+8))
	if ax != 1 {
		goto aJ
	}
	cf = *(*float64)(unsafe.Add(a, uint32(ad)))
	cg = float64(0)
	F = base.F64_gt(cf, cg) | base.F64_lt(cf, cg)
n:
	if F == 0 {
		goto c
	}
	goto d
aJ:
	aD = *(*float64)(unsafe.Add(a, uint32(ad)))
	if ax&-129 == 67 {
		c3 = 0
		c4 = *(*int32)(unsafe.Add(a, _consts[0]))
		c5 = *(*int32)(unsafe.Add(a, uint32(c4+base.I32_trunc_sat_f64_u(aD))))
		F = base.B2i32(c5 != c3)
		goto n
	}
	if ax == 4 {
		F = base.F64_ne(aD, float64(0))
		goto n
	}
	F = base.B2i32(base.I32_trunc_sat_f64_u(aD) != 0)
	goto n
aw:
	fW = *(*float64)(unsafe.Add(a, uint32(aX)))
	ae = base.I32_trunc_sat_f64_u(fW)
	if aY == ae {
		t = 1
		goto m
	}
	c6 = 0
	a0 = *(*int32)(unsafe.Add(a, _consts[0]))
	a1 = a0 + ae
	c7 = *(*int32)(unsafe.Add(a, uint32(a1)))
	if c7 != aZ {
		ai = c6
		goto o
	}
	if bX == 195 {
		goto aK
	}
	c8 = Fn2073(m, aY, ae, aZ)
	a = m.M
	t = c8
	goto m
o:
	t = ai
	goto m
aK:
	af = a1 + 4
	ag = a0 + 73548
	ah = 2
aL:
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	a4 = base.B2i32(a2 == a3)
	if a2 != a3 {
		ai = a4
		goto o
	}
	a5 = 1
	if ah != 0 {
		af = af + a5
		ag = ag + a5
		ah = ah + -1
		goto aL
	}
	ai = a4
	goto o
ax:
	ch = float64(0)
	goto ay
e:
	eU = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = eV
	goto aD
b:
	eO = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = eR
	Fn1292(m, b+800, b+320, b+304)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	eS = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = eT
	goto e
aA:
	if ab&-129 != 67 {
		goto b
	}
	if P != 1 {
		goto b
	}
	eI = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = eL
	Fn688(m, b+800, b+288, b+272)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	eM = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = eN
	goto e
az:
	if P != 1 {
		goto b
	}
	if base.F64_gt(r, float64(-1)) == 0 {
		goto w
	}
	if base.F64_lt(r, float64(4.294967296e+09)) == 0 {
		goto w
	}
	l = base.I32_trunc_sat_f64_u(r)
aM:
	if 2147483646 < uint32(l) {
		goto x
	}
	if base.F64_ne(r, base.F64_convert_i32_u(l)) != 0 {
		goto x
	}
	dg = *(*int32)(unsafe.Add(a, uint32(aa)))
	if uint32(dg) <= uint32(l) {
		goto f
	}
	dh = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	if uint32(dh) <= uint32(l) {
		goto f
	}
	di = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	o = *(*int64)(unsafe.Add(a, uint32(e+di+l<<3)))
	if o == 0 {
		goto f
	}
	if 18444492273895866367 < uint64(o) {
		goto aN
	}
	aE = base.F64_reinterpret_i64(o)
	az = 1
y:
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = az
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = aE
	goto e
aB:
	a9 = i << 3
	eA = int64(*(*uint8)(unsafe.Add(a, uint32(aj+i+a9&-64))))
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = eA
	fY = *(*float64)(unsafe.Add(a, uint32(aj+a9+i&-8+8)))
	*(*float64)(unsafe.Add(a, uint32(q))) = fY
	goto u
aC:
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = y
	*(*float64)(unsafe.Add(a, uint32(q))) = ci
	goto u
w:
	if base.F64_gt(r, float64(0)) != 0 {
		goto aO
	}
	ba = 0
aP:
	l = ba
	goto aM
aO:
	ba = -1
	goto aP
x:
	eE = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = eH
	Fn1292(m, b+832, b+384, b+368)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	goto e
f:
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = base.F64_convert_i32_u(Z)
	bZ = 72
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bZ
	eC = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = eC
	Fn1086(m, b+800, b+352, l)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	eD = *(*int64)(unsafe.Add(a, uint32(b)+808))
	f0 = *(*float64)(unsafe.Add(a, uint32(b)+800))
	aE = f0
	az = eD
	goto y
aN:
	if o&4398046511104 == 0 {
		goto aQ
	}
	bb = b + 800
	*(*int64)(unsafe.Add(a, uint32(bb)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(bb))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(o)), float64(2.251799813685248e+15))
	eB = *(*int64)(unsafe.Add(a, uint32(b)+808))
	fZ = *(*float64)(unsafe.Add(a, uint32(b)+800))
	cj = fZ
	ay = eB
aR:
	if base.I32_wrap_i64(ay) != 0 {
		aE = cj
		az = ay
		goto y
	}
	goto f
aQ:
	cj = base.F64_convert_i32_u(base.I32_wrap_i64(o))
	ay = int64(uint64(o)>>43) & 255
	goto aR
aE:
	if bT&4294967295 == 0 {
		goto av
	}
	fj = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = fj
	fk = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = fl
	fm = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = fo
	Fn650(m, b+800, b+256, b+240, b+224)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	fp = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = fp
	f7 = *(*float64)(unsafe.Add(a, uint32(b)+800))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = f7
	goto c
aH:
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+856))
	if b0 != 1 {
		goto aS
	}
	f2 = *(*float64)(unsafe.Add(a, uint32(b)+848))
	p = f2
aT:
	if base.F64_gt(g, float64(-1)) == 0 {
		goto z
	}
	if base.F64_lt(g, float64(4.294967296e+09)) == 0 {
		goto z
	}
	H = base.I32_trunc_sat_f64_u(g)
aU:
	if base.F64_ne(g, base.F64_convert_i32_u(H)) != 0 {
		goto A
	}
	be = *(*int32)(unsafe.Add(a, uint32(aU)))
	if be != -1 {
		bn = be
		goto aV
	}
	e9 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = fa
	bf = b + 192
	dq = 0
	bg = *(*int32)(unsafe.Add(a, _consts[0]))
	f4 = *(*float64)(unsafe.Add(a, uint32(bf)))
	I = bg + base.I32_trunc_sat_f64_u(f4)
	dr = *(*int32)(unsafe.Add(a, uint32(I)+4))
	J = *(*int32)(unsafe.Add(a, uint32(I)+8))
	bh = dr - J + bg
	ds = *(*int32)(unsafe.Add(a, uint32(bh)))
	if ds&2147483647 == 2147483646 {
		bl = dq
		goto B
	}
	R = float64(0)
	K = *(*int32)(unsafe.Add(a, uint32(bh+-4)))
	if K < 0 {
		k = R
		goto g
	}
	bi = *(*int32)(unsafe.Add(a, uint32(I)))
	if -1 < bi {
		am = bi
		goto C
	}
	fb = *(*int64)(unsafe.Add(a, uint32(bf)+8))
	u = base.I32_wrap_i64(fb)
	if 83 <= u {
		goto aW
	}
	v = 1
p:
	ak = *(*int32)(unsafe.Add(a, uint32(I)+12))
	if -1 < ak {
		goto aX
	}
	if K < J {
		k = R
		goto g
	}
	S = base.F64_floor(base.F64_div(base.F64_convert_i32_s(K-J), base.F64_convert_i32_u(v)))
	if base.F64_gt(S, float64(-2.147483649e+09)) == 0 {
		goto D
	}
	if base.F64_lt(S, float64(2.147483648e+09)) == 0 {
		goto D
	}
	al = base.I32_trunc_sat_f64_s(S)
aY:
	if al < 0 {
		k = R
		goto g
	}
	am = al
C:
	k = base.F64_convert_i32_u(am)
g:
	if base.F64_gt(k, float64(-2.147483649e+09)) == 0 {
		goto E
	}
	if base.F64_lt(k, float64(2.147483648e+09)) == 0 {
		goto E
	}
	bm = base.I32_trunc_sat_f64_s(k)
aZ:
	bn = bm
aV:
	if uint32(bn) <= uint32(H) {
		goto A
	}
	dv = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	if base.F64_lt(base.F64_abs(p), float64(9.223372036854776e+18)) == 0 {
		goto a0
	}
	bp = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(p))
a1:
	*(*uint8)(unsafe.Add(a, uint32(e+dv+H)+4)) = uint8(bp)
A:
	f5 = *(*float64)(unsafe.Add(a, uint32(b)+848))
	aG = f5
	aA = b0
	goto v
aF:
	if base.F64_gt(g, float64(-1)) == 0 {
		goto F
	}
	if base.F64_lt(g, float64(4.294967296e+09)) == 0 {
		goto F
	}
	G = base.I32_trunc_sat_f64_u(g)
a2:
	if 2147483646 < uint32(G) {
		goto G
	}
	if base.F64_ne(g, base.F64_convert_i32_u(G)) != 0 {
		goto G
	}
	eW = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = eX
	Fn2059(m, aT, G, b+128)
	a = m.M
	eY = *(*int64)(unsafe.Add(a, uint32(b)+856))
	f1 = *(*float64)(unsafe.Add(a, uint32(b)+848))
	aG = f1
	aA = eY
	goto v
F:
	if base.F64_gt(g, float64(0)) != 0 {
		goto a3
	}
	bc = 0
a4:
	G = bc
	goto a2
a3:
	bc = -1
	goto a4
G:
	eZ = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = e4
	Fn650(m, b+800, b+176, b+160, b+144)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	goto aI
aS:
	do = *(*int32)(unsafe.Add(a, uint32(b)+856))
	if do != 1 {
		goto a5
	}
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = e6
a6:
	f3 = *(*float64)(unsafe.Add(a, uint32(b)+800))
	p = f3
	goto aT
a5:
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = e8
	Fn740(m, b+800, b+208)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	goto a6
z:
	if base.F64_gt(g, float64(0)) != 0 {
		goto a7
	}
	bd = 0
a8:
	H = bd
	goto aU
a7:
	bd = -1
	goto a8
B:
	bm = bl
	goto aZ
aW:
	if !(85 <= uint32(u)) {
		v = 2
		goto p
	}
	if !(87 <= uint32(u)) {
		v = 4
		goto p
	}
	if u == 90 {
		goto a9
	}
	bj = 8
ba:
	if u == 89 {
		goto bb
	}
	bk = bj
bc:
	v = bk
	goto p
a9:
	bj = 4
	goto ba
bb:
	bk = 2
	goto bc
D:
	dt = Fn1972(m, S)
	a = m.M
	al = dt
	goto aY
aX:
	if ak*v+J <= K {
		am = ak
		goto C
	}
	k = R
	goto g
E:
	du = Fn1972(m, k)
	a = m.M
	bl = du
	goto B
a0:
	if 9218868437227405311 < base.I64_reinterpret_f64(p)&9223372036854775807 {
		bo = 0
		goto bd
	}
	ck = float64(4.294967296e+09)
	aF = base.F64_copysign(base.F64_sub(p, base.F64_mul(base.F64_trunc(base.F64_mul(p, float64(2.3283064365386963e-10))), ck)), p)
	if base.F64_lt(aF, float64(0)) != 0 {
		goto be
	}
	cl = aF
bf:
	bo = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cl))
bd:
	bp = bo
	goto a1
be:
	cl = base.F64_add(aF, ck)
	goto bf
s:
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(l5)+8)))
	f9 = *(*float64)(unsafe.Add(a, uint32(l5)))
	bt = dB
	cn = f9
	goto ac
ad:
	dG = Fn1985(m, bw, 7)
	a = m.M
	N = dG
	goto ae
af:
	bz = bx
	goto ag
ah:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(bA)
	goto am
an:
	fM = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fM
	fN = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(l0))) = fN
	goto ap
}
func Fn178(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var dy, b, dz, dA, dB, dC, dD, a1, x, dE, dF, c, a2, aa, dG, dH int32
	var dI, a3, a4, a5, a6, ab, dJ, ac, ad, dK, dL, dM, dN, dO, dP, C int32
	var dQ, dR, a7, y, dS, dT, d, a8, ae, dU, dV, dW, a9, ba, bb, bc int32
	var af, dX, ag, ah, dY, dZ, D, d0, d1, ai, z, d2, d3, e, bd, aj int32
	var d4, d5, d6, be, bf, bg, bh, ak, d7, al, am, d8, d9, ea, eb, ec int32
	var ed, E, ee, ef, bi, bj, bk, bl, an, L, eg, eh, ei, F, N, bm int32
	var ej, bn, ek, ao, bo, bp, el, em, bq, en, br, bs, bt, bu, ap, O int32
	var eo, ep, eq, G, P, bv, er, bw, es, aq, bx, by, et, eu, bz, ev int32
	var ar, bA, ew, bB, bC, as, Q, ex, ey, ez, eA, R, eB, eC, S, bD int32
	var bE, bF, bG, j, eD, eE, bH, eF, eG, o, eH, H, at, bI, au, eI int32
	var eJ, eK, av, aw, ax, eL, eM, bJ, bK, eN, I, ay, eO, i, bL, eP int32
	var bM, az, eQ, eR, eS, eT, eU, eV, aA, eW, eX, eY, T, bN, eZ, bO int32
	var bP, aB, U, e0, e1, e2, e3, V, e4, e5, W, bQ, bR, bS, e6, e7 int32
	var e8, bT, e9, aC, bU, bV, fa, fb, fc, fd, aD, fe, ff, fg, X, fh int32
	var fi, aE, A, fj, fk, f, bW, aF, fl, fm, fn, bX, bY, bZ, b0, aG int32
	var fo, aH, aI, fp, fq, fr, fs, ft, fu, J, fv, fw, b1, B, fx, fy int32
	var g, b2, aJ, fz, fA, fB, b3, b4, b5, b6, aK, fC, aL, aM, fD, fE int32
	var K, fF, fG, fH, fI, fJ, fK, fL, fM, fN int32
	var h, b7, fO, fP, fQ, b8, r, b9, ca, fR, fS, fT, fU, fV, cb, cc int64
	var cd, fW, fX, fY, fZ, ce, s, cf, cg, f0, f1, f2, f3, f4, ch, f5 int64
	var f6, f7, f8, ci, cj, ck, cl, cm, cn, co, f9, ga, cp, t, cq, cr int64
	var gb, gc, gd, ge, gf, cs, ct, gg, gh, gi, gj, gk, gl, gm, cu, cv int64
	var cw, cx, cy, Y, cz, p, cA, gn, gp, gq, gr, gs, cB, cC, cD, cE int64
	var cF, Z, cG, q, cH, gt, gu, gv, cI, cJ, cK, cL, gw, cM, gx, gy int64
	var gz, gA, gB, cN, u, cO, cP, cQ, cR, gC, gD, aN, gE, gF, gG, gH int64
	var gI, gJ, cS, cT, cU, cV, cW, aO, cX, cY, gK, gL, cZ, c0, c1, c2 int64
	var aP, aQ, gM, gN, gO, gP, c3, gQ, gR, aR, gS, gT, c4, gU, gV, c5 int64
	var gW, gX, gY, c6, v, c7, c8, gZ, g0, g1, g2, g3, c9, g4, g5, g6 int64
	var g7, g8, g9, da, w, db, dc, ha, hb, hc, hd, he, dd, hf, hg, hh int64
	var hi, hj, hk, aS, aT, de, df, dg, hl, hm, hn, ho, hp, hq, hr, dh int64
	var hs, ht, di, dj, aU, aV, hu, hv, hw, hx, hy, hz, dk int64
	var hA, hB, hC, hD, hE, hF, dl, aW, hG, hH, hI, aX, dm, k, l, dn float64
	var n, hJ, hK, do, dp, dq, dr, aY, ds, dt, du, dv, aZ, hL, hM, hN float64
	var a0, hO, hP, hQ, dw, dx, hR float64
	dy = m.G0
	b = dy - 3456
	m.G0 = b
	if 33030144 <= uint32(b+1408) {
		goto w
	}
	dz = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(dz-(b+1408)) < 131073 {
		goto w
	}
	Fn465(m, b+1408)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
w:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = h
	dB = Fn1000(m)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1392)) = base.F64_convert_i32_u(dB)
	b7 = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = b7
	fO = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = fO
	Fn2092(m, b+1376, b+896, 73192, 1052568)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+1384))
	switch a1 {
	case 0:
		goto N
	case 1:
		goto O
	case 2:
		goto P
	case 3, 4, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66:
		goto Q
	case 5:
		goto R
	case 6:
		goto S
	case 33:
		goto T
	case 67:
		goto x
	default:
	}
	if a1 == 195 {
		goto x
	}
Q:
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = 4665148671816368128
b:
	fU = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = fV
	a4 = b + 864
	a5 = 7664
	a6 = 6
	cb = *(*int64)(unsafe.Add(a, uint32(a4)+8))
	if cb&-129 == 67 {
		goto U
	}
	C = 0
d:
	if C == 0 {
		goto y
	}
	cc = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = cc
	cd = 4679766129151836160
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = cd
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = cd
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = cc
	Fn608(m, b+1344, b+848, -199021106)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	fW = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = fW
	fX = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = fX
	Fn2092(m, b+1328, b+832, 73240, 1066608)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+1336))
	if a7 != 33 {
		goto V
	}
	fY = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = fY
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = fZ
	y = b + 1184
	dS = 0
	dT = m.G0
	d = dT - 48
	m.G0 = d
	a8 = *(*int32)(unsafe.Add(a, _consts[0]))
	hD = *(*float64)(unsafe.Add(a, uint32(b+816)))
	ae = a8 + base.I32_trunc_sat_f64_u(hD)
	dU = *(*int32)(unsafe.Add(a, uint32(ae)))
	if dU == dS {
		goto W
	}
	dV = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	if dV != 0 {
		goto X
	}
W:
	ce = 0
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = ce
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = ce
e:
	cg = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = cg
	f0 = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = f0
	a9 = base.I32_wrap_i64(cg)
	if a9 == 33 {
		goto Y
	}
	if a9 != 6 {
		goto Z
	}
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(y))) = 4665131079630323712
z:
	m.G0 = d + 48
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = f3
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = f4
	ba = b + 800
	bb = 7648
	bc = 8
	ch = *(*int64)(unsafe.Add(a, uint32(ba)+8))
	if ch&-129 == 67 {
		goto aa
	}
	D = 0
f:
	aW = base.F64_convert_i32_s(D)
ab:
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+1312)) = aW
	if base.F64_eq(aW, float64(0)) != 0 {
		goto y
	}
	ci = 4679766129151836160
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = ci
	cj = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = cj
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = ci
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = cj
	Fn608(m, b+1168, b+784, -199021106)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	ck = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = cl
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = cl
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = ck
	Fn2092(m, b+1168, b+768, 73240, 1066680)
	a = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	cm = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = cm
	co = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	ai = base.I32_wrap_i64(co)
	if ai != 33 {
		goto ac
	}
	f9 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = ga
	z = b + 1136
	d2 = 0
	d3 = m.G0
	e = d3 - 48
	m.G0 = e
	bd = *(*int32)(unsafe.Add(a, _consts[0]))
	hG = *(*float64)(unsafe.Add(a, uint32(b+752)))
	aj = bd + base.I32_trunc_sat_f64_u(hG)
	d4 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if d4 == d2 {
		goto ad
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	if d5 != 0 {
		goto ae
	}
ad:
	cp = 0
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = cp
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = cp
g:
	cr = *(*int64)(unsafe.Add(a, uint32(e)+40))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = cr
	gb = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = gb
	be = base.I32_wrap_i64(cr)
	if be == 33 {
		goto af
	}
	if be != 6 {
		goto ag
	}
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(z))) = 4665131079630323712
A:
	m.G0 = e + 48
	ge = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = ge
	gf = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = gf
	bf = b + 736
	bg = 7664
	bh = 6
	cs = *(*int64)(unsafe.Add(a, uint32(bf)+8))
	if cs&-129 == 67 {
		goto ah
	}
	E = 0
h:
	aX = base.F64_convert_i32_s(E)
ai:
	ct = co & 4294967295
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+1280)) = aX
	dm = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.F64_eq(aX, float64(0)) != 0 {
		goto p
	}
	if ct != 7 {
		goto aj
	}
	if base.I32_trunc_sat_f64_u(dm) == 0 {
		goto p
	}
aj:
	gg = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = gg
	gh = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = gh
	Fn2092(m, b+1168, b+720, 344, 1066752)
	a = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	gi = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	if gi&4294967167 != 67 {
		goto p
	}
	gj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = gj
	gk = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = gk
	Fn2092(m, b+1264, b+704, 344, 1066824)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	bi = *(*int32)(unsafe.Add(a, _consts[0]))
	bj = int32(*(*uint8)(unsafe.Add(a, _consts[8])))
	bk = 72
	bl = int32(*(*uint16)(unsafe.Add(a, uint32(bj<<1)+uint32(_consts[4]))))
	an = bj * 12
	L = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[5])))
	eg = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[6])))
	if uint32(eg) <= uint32(L) {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[5]))) = L + bl
	eh = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*uint8)(unsafe.Add(a, uint32(eh+int32(uint32(L)>>4)))) = uint8(bk)
	F = L
al:
	N = bi + F
	*(*int64)(unsafe.Add(a, uint32(N)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = F + 16
	*(*int32)(unsafe.Add(a, uint32(N))) = 0
	gl = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = gl
	gm = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = gm
	bm = b + 688
	k = *(*float64)(unsafe.Add(a, uint32(bm)))
	cu = *(*int64)(unsafe.Add(a, uint32(bm)+8))
	cv = cu + -1
	if 3 < uint64(cv) {
		goto q
	}
	switch base.I32_wrap_i64(cv) {
	default:
	case 1, 2:
		goto q
	case 3:
		goto am
	}
	cw = base.I64_reinterpret_f64(k)
	if 18444492273895866367 < uint64(cw) {
		goto an
	}
	cx = cw
ao:
	Y = cx
B:
	el = 0
	em = *(*int32)(unsafe.Add(a, _consts[0]))
	bq = em + F
	*(*int32)(unsafe.Add(a, uint32(bq))) = 1
	if Y == 0 {
		goto ap
	}
	cz = Y
aq:
	*(*int64)(unsafe.Add(a, uint32(bq+el)+16)) = cz
	*(*int32)(unsafe.Add(a, uint32(N))) = 1
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = p
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = base.F64_convert_i32_u(F)
	cA = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = cA
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = p
	gn = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = gn
	gp = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = gp
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = cA
	gq = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = gq
	Fn750(m, b+1168, b+672, b+656, b+640, b+624)
	a = m.M
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	ar = bi
ar:
	dn = *(*float64)(unsafe.Add(a, uint32(b)+1168))
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = cI
	*(*float64)(unsafe.Add(a, uint32(b)+1264)) = dn
	bA = b + 1248
	ew = 4
	bB = int32(*(*uint8)(unsafe.Add(a, _consts[15])))
	bC = int32(*(*uint16)(unsafe.Add(a, uint32(bB<<1)+uint32(_consts[4]))))
	as = bB * 12
	Q = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[5])))
	ex = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[6])))
	if uint32(ex) <= uint32(Q) {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[5]))) = Q + bC
	ey = *(*int32)(unsafe.Add(a, _consts[7]))
	ez = 7
	*(*uint8)(unsafe.Add(a, uint32(ey+int32(uint32(Q)>>4)))) = uint8(ez)
	R = Q
at:
	*(*int64)(unsafe.Add(a, uint32(bA)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(bA))) = base.F64_convert_i32_u(R)
	eB = 0
	eC = *(*int32)(unsafe.Add(a, _consts[0]))
	S = eC + R
	*(*uint16)(unsafe.Add(a, uint32(S)+2)) = uint16(ew)
	*(*uint16)(unsafe.Add(a, uint32(S))) = uint16(eB)
	*(*int64)(unsafe.Add(a, uint32(S)+4)) = 65536
	bD = R + 16
	bE = 2147483647
	if uint32(bD) < uint32(bE) {
		goto au
	}
	bF = bE
av:
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = bF
	n = *(*float64)(unsafe.Add(a, uint32(b)+1248))
	bG = base.I32_trunc_sat_f64_u(n)
	j = ar + bG
	*(*uint8)(unsafe.Add(a, uint32(j)+18)) = uint8(cI)
	eD = 514
	*(*uint16)(unsafe.Add(a, uint32(j)+16)) = uint16(eD)
	*(*uint8)(unsafe.Add(a, uint32(j)+19)) = uint8(ct)
	cJ = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(j)+32)) = cJ
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = cJ
	*(*float64)(unsafe.Add(a, uint32(j)+40)) = dn
	*(*float64)(unsafe.Add(a, uint32(j)+48)) = dm
	eE = 4
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(eE)
	bH = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[16])))
	if bH != 0 {
		goto aw
	}
	eF = 0
	eG = m.G0
	o = eG - 32
	m.G0 = o
	eH = *(*int32)(unsafe.Add(a, _consts[0]))
	H = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[17])))
	at = Fn2053(m, H, H)
	a = m.M
	bI = H << 3
	if bI == eF {
		goto ax
	}
	au = *(*int32)(unsafe.Add(a, _consts[0]))
	eI = *(*int32)(unsafe.Add(a, uint32(au+at)+4))
	base.MemoryCopy(m, au+eI, au+73320, bI)
ax:
	if H < 1 {
		goto ay
	}
	eJ = 0
	eK = *(*int32)(unsafe.Add(a, _consts[0]))
	av = 73320
	aw = eJ
	ax = eK
az:
	cK = *(*int64)(unsafe.Add(a, uint32(ax+av)))
	if cK&-8796093022208 != -1618481116086272 {
		bJ = ax
		goto aA
	}
	eL = Fn2062(m, base.I32_wrap_i64(cK))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(o)+16)) = base.F64_convert_i32_u(eL)
	cL = 72
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = cL
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = cL
	gw = *(*int64)(unsafe.Add(a, uint32(o)+16))
	*(*int64)(unsafe.Add(a, uint32(o))) = gw
	Fn2059(m, at, aw, o)
	a = m.M
	eM = *(*int32)(unsafe.Add(a, _consts[0]))
	bJ = eM
aA:
	bK = aw + 1
	if H != bK {
		av = av + 8
		aw = bK
		ax = bJ
		goto az
	}
ay:
	m.G0 = o + 32
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = base.F64_convert_i32_u(at)
	cM = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = cM
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = cM
	gx = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = gx
	gy = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = gz
	Fn994(m, b+1168, b+528, 1052640, b+512)
	a = m.M
	eN = m.ExcPending
	if eN != 0 {
		goto a
	}
aB:
	gA = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = gA
	gB = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = gB
	I = b + 1008
	ay = b + 496
	eO = m.G0
	i = eO - 48
	m.G0 = i
	bL = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	if bL == 6 {
		goto aC
	}
	if bL != 33 {
		goto aD
	}
	eP = 0
	bM = *(*int32)(unsafe.Add(a, _consts[0]))
	hJ = *(*float64)(unsafe.Add(a, uint32(ay)))
	az = bM + base.I32_trunc_sat_f64_u(hJ)
	eQ = *(*int32)(unsafe.Add(a, uint32(az)))
	if eQ == eP {
		goto aE
	}
	eR = *(*int32)(unsafe.Add(a, uint32(az)+8))
	if eR != 0 {
		goto aF
	}
aE:
	cN = 0
	*(*int64)(unsafe.Add(a, uint32(i)+40)) = cN
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = cN
i:
	cP = *(*int64)(unsafe.Add(a, uint32(i)+40))
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(i)+32))
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = cQ
	*(*int64)(unsafe.Add(a, uint32(i))) = cQ
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = cP
	Fn1031(m, I, i)
	a = m.M
C:
	m.G0 = i + 48
	cR = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	if 1 < uint64(cR+-1) {
		goto aG
	}
	do = *(*float64)(unsafe.Add(a, uint32(b)+1008))
	dp = float64(0)
	if base.F64_gt(do, dp)|base.F64_lt(do, dp) == 1 {
		goto D
	}
E:
	Fn1983(m, 42, 73352)
	a = m.M
	fN = m.ExcPending
	if fN != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
x:
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = 4642648265865560064
	goto b
T:
	fP = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = fP
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = fQ
	x = b + 1360
	dE = 0
	dF = m.G0
	c = dF - 48
	m.G0 = c
	a2 = *(*int32)(unsafe.Add(a, _consts[0]))
	hA = *(*float64)(unsafe.Add(a, uint32(b+880)))
	aa = a2 + base.I32_trunc_sat_f64_u(hA)
	dG = *(*int32)(unsafe.Add(a, uint32(aa)))
	if dG == dE {
		goto aH
	}
	dH = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	if dH != 0 {
		goto aI
	}
aH:
	b8 = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = b8
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = b8
j:
	ca = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ca
	fR = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = fR
	a3 = base.I32_wrap_i64(ca)
	if a3 == 33 {
		goto aJ
	}
	if a3 != 6 {
		goto aK
	}
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(x))) = 4665131079630323712
F:
	m.G0 = c + 48
	goto b
R:
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = 4679768328175091712
	goto b
S:
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = 4665131079630323712
	goto b
N:
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = 4657900691166068736
	goto b
P:
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = 4679767228663463936
	goto b
O:
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = 4658340495817179136
	goto b
aI:
	dI = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	r = *(*int64)(unsafe.Add(a, uint32(a2+dI)))
	if r == 0 {
		b9 = 0
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = b9
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = b9
		goto j
	}
	if !(18444492273895866367 < uint64(r)) {
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = r
		goto j
	}
	if r&4398046511104 != 0 {
		Fn1964(m, c+32, r)
		a = m.M
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = int64(uint64(r)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(r))
	goto j
aK:
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(x))) = 4665148671816368128
	goto F
aJ:
	fS = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c))) = fS
	fT = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = fT
	Fn1036(m, c+32, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = 195
	hB = *(*float64)(unsafe.Add(a, uint32(c)+32))
	*(*float64)(unsafe.Add(a, uint32(x))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(hB))
	goto F
c:
	m.G0 = b + 3456
	return
k:
	hs = *(*int64)(unsafe.Add(a, _consts[18]))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = hs
	ht = *(*int64)(unsafe.Add(a, _consts[19]))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ht
	Fn2092(m, b+1392, b+160, 73456, 1067400)
	a = m.M
	fJ = m.ExcPending
	if fJ != 0 {
		goto a
	}
	di = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = dj
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = dj
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = di
	Fn2092(m, b+1168, b+144, 73256, 1067472)
	a = m.M
	fK = m.ExcPending
	if fK != 0 {
		goto a
	}
	aU = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = aU
	hu = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = hu
	hv = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = hv
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aU
	hw = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = hw
	hx = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = hx
	Fn1291(m, b+1168, b+128, b+112, b+96)
	a = m.M
	fL = m.ExcPending
	if fL != 0 {
		goto a
	}
	fM = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if fM == 0 {
		goto aL
	}
	hy = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = hy
	hz = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = hz
	goto c
y:
	gU = *(*int64)(unsafe.Add(a, _consts[19]))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = gU
	gV = *(*int64)(unsafe.Add(a, _consts[18]))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = gV
	Fn2092(m, b+1168, b+272, 73408, 1067040)
	a = m.M
	fi = m.ExcPending
	if fi != 0 {
		goto a
	}
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = c5
	gW = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = gW
	aE = base.I32_wrap_i64(c5)
	if aE != 33 {
		goto aM
	}
	gX = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = gX
	gY = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = gY
	A = b + 944
	fj = 0
	fk = m.G0
	f = fk - 48
	m.G0 = f
	bW = *(*int32)(unsafe.Add(a, _consts[0]))
	hL = *(*float64)(unsafe.Add(a, uint32(b+256)))
	aF = bW + base.I32_trunc_sat_f64_u(hL)
	fl = *(*int32)(unsafe.Add(a, uint32(aF)))
	if fl == fj {
		goto aN
	}
	fm = *(*int32)(unsafe.Add(a, uint32(aF)+8))
	if fm != 0 {
		goto aO
	}
aN:
	c6 = 0
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = c6
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = c6
l:
	c8 = *(*int64)(unsafe.Add(a, uint32(f)+40))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = c8
	gZ = *(*int64)(unsafe.Add(a, uint32(f)+32))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = gZ
	bX = base.I32_wrap_i64(c8)
	if bX == 33 {
		goto aP
	}
	if bX != 6 {
		goto aQ
	}
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(A))) = 4665131079630323712
G:
	m.G0 = f + 48
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = g2
	g3 = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = g3
	bY = b + 240
	bZ = 7664
	b0 = 6
	c9 = *(*int64)(unsafe.Add(a, uint32(bY)+8))
	if c9&-129 == 67 {
		goto aR
	}
	J = 0
m:
	a0 = base.F64_convert_i32_s(J)
aS:
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+1328)) = a0
	if base.F64_eq(a0, float64(0)) != 0 {
		goto k
	}
	g4 = *(*int64)(unsafe.Add(a, _consts[18]))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = g4
	g5 = *(*int64)(unsafe.Add(a, _consts[19]))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = g5
	Fn2092(m, b+1312, b+224, 73408, 1067112)
	a = m.M
	fv = m.ExcPending
	if fv != 0 {
		goto a
	}
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = g6
	g7 = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = g7
	Fn2092(m, b+1280, b+208, 73424, 1067184)
	a = m.M
	fw = m.ExcPending
	if fw != 0 {
		goto a
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+1288))
	if b1 != 33 {
		goto aT
	}
	g8 = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = g8
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = g9
	B = b + 928
	fx = 0
	fy = m.G0
	g = fy - 48
	m.G0 = g
	b2 = *(*int32)(unsafe.Add(a, _consts[0]))
	hO = *(*float64)(unsafe.Add(a, uint32(b+192)))
	aJ = b2 + base.I32_trunc_sat_f64_u(hO)
	fz = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if fz == fx {
		goto aU
	}
	fA = *(*int32)(unsafe.Add(a, uint32(aJ)+8))
	if fA != 0 {
		goto aV
	}
aU:
	da = 0
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = da
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = da
n:
	dc = *(*int64)(unsafe.Add(a, uint32(g)+40))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = dc
	ha = *(*int64)(unsafe.Add(a, uint32(g)+32))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = ha
	b3 = base.I32_wrap_i64(dc)
	if b3 == 33 {
		goto aW
	}
	if b3 != 6 {
		goto aX
	}
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(B))) = 4665131079630323712
H:
	m.G0 = g + 48
	hd = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = hd
	he = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = he
	b4 = b + 176
	b5 = 7648
	b6 = 8
	dd = *(*int64)(unsafe.Add(a, uint32(b4)+8))
	if dd&-129 == 67 {
		goto aY
	}
	K = 0
o:
	dx = base.F64_convert_i32_s(K)
aZ:
	if base.F64_eq(dx, float64(0)) != 0 {
		goto k
	}
	hj = *(*int64)(unsafe.Add(a, _consts[19]))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = hj
	hk = *(*int64)(unsafe.Add(a, _consts[18]))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = hk
	Fn2092(m, b+1168, b+80, 73408, 1067256)
	a = m.M
	fF = m.ExcPending
	if fF != 0 {
		goto a
	}
	aS = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aS
	Fn2092(m, b+1168, b+64, 73424, 1067328)
	a = m.M
	fG = m.ExcPending
	if fG != 0 {
		goto a
	}
	hR = *(*float64)(unsafe.Add(a, uint32(b)+1168))
	*(*float64)(unsafe.Add(a, uint32(b)+1264)) = hR
	de = 4679782621826252800
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = de
	df = 195
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = dg
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = df
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = de
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dg
	hl = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = hl
	hm = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = hm
	hn = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = hn
	ho = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ho
	hp = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = hp
	Fn1298(m, b+1168, b+48, b+32, b+16, b)
	a = m.M
	fH = m.ExcPending
	if fH != 0 {
		goto a
	}
	fI = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if fI == 0 {
		goto a0
	}
	hq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = hq
	hr = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = hr
	goto c
U:
	hC = *(*float64)(unsafe.Add(a, uint32(a4)))
	ab = base.I32_trunc_sat_f64_u(hC)
	if a5 == ab {
		C = 1
		goto d
	}
	dJ = 0
	ac = *(*int32)(unsafe.Add(a, _consts[0]))
	ad = ac + ab
	dK = *(*int32)(unsafe.Add(a, uint32(ad)))
	if dK != a6 {
		goto a1
	}
	if cb == 195 {
		goto a2
	}
	dL = Fn2073(m, a5, ab, a6)
	a = m.M
	C = dL
	goto d
a1:
	C = dJ
	goto d
a2:
	dM = *(*int32)(unsafe.Add(a, uint32(ad+4)))
	dN = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[20])))
	dO = *(*int32)(unsafe.Add(a, uint32(ad+6)))
	dP = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[21])))
	C = base.B2i32(dM == dN) & base.B2i32(dO == dP)
	goto d
V:
	if a7 == 6 {
		goto a3
	}
	dl = float64(0)
a4:
	aW = dl
	goto ab
X:
	dW = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	s = *(*int64)(unsafe.Add(a, uint32(a8+dW)))
	if s == 0 {
		cf = 0
		*(*int64)(unsafe.Add(a, uint32(d)+40)) = cf
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = cf
		goto e
	}
	if !(18444492273895866367 < uint64(s)) {
		*(*int64)(unsafe.Add(a, uint32(d)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = s
		goto e
	}
	if s&4398046511104 != 0 {
		Fn1964(m, d+32, s)
		a = m.M
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = int64(uint64(s)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(s))
	goto e
Z:
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(y))) = 4665148671816368128
	goto z
Y:
	f1 = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(d))) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = f2
	Fn1036(m, d+32, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = 195
	hE = *(*float64)(unsafe.Add(a, uint32(d)+32))
	*(*float64)(unsafe.Add(a, uint32(y))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(hE))
	goto z
aa:
	hF = *(*float64)(unsafe.Add(a, uint32(ba)))
	af = base.I32_trunc_sat_f64_u(hF)
	if bb == af {
		D = 1
		goto f
	}
	dX = 0
	ag = *(*int32)(unsafe.Add(a, _consts[0]))
	ah = ag + af
	dY = *(*int32)(unsafe.Add(a, uint32(ah)))
	if dY != bc {
		goto a5
	}
	if ch == 195 {
		goto a6
	}
	dZ = Fn2073(m, bb, af, bc)
	a = m.M
	D = dZ
	goto f
a5:
	D = dX
	goto f
a6:
	f5 = *(*int64)(unsafe.Add(a, uint32(ah+4)))
	f6 = *(*int64)(unsafe.Add(a, uint32(ag)+uint32(_consts[22])))
	f7 = *(*int64)(unsafe.Add(a, uint32(ah+4)))
	f8 = *(*int64)(unsafe.Add(a, uint32(ag)+uint32(_consts[22])))
	D = base.B2i32(f5 == f6) & base.B2i32(f7 == f8)
	goto f
a3:
	dl = float64(1)
	goto a4
ac:
	aX = base.F64_convert_i32_u(base.B2i32(2 < uint32(ai&-5)) & base.B2i32(ai&-129 != 67))
	goto ai
ae:
	d6 = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	t = *(*int64)(unsafe.Add(a, uint32(bd+d6)))
	if t == 0 {
		cq = 0
		*(*int64)(unsafe.Add(a, uint32(e)+40)) = cq
		*(*int64)(unsafe.Add(a, uint32(e)+32)) = cq
		goto g
	}
	if !(18444492273895866367 < uint64(t)) {
		*(*int64)(unsafe.Add(a, uint32(e)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(e)+32)) = t
		goto g
	}
	if t&4398046511104 != 0 {
		Fn1964(m, e+32, t)
		a = m.M
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = int64(uint64(t)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(t))
	goto g
ag:
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(z))) = 4665148671816368128
	goto A
af:
	gc = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(e))) = gc
	gd = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = gd
	Fn1036(m, e+32, e)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = 195
	hH = *(*float64)(unsafe.Add(a, uint32(e)+32))
	*(*float64)(unsafe.Add(a, uint32(z))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(hH))
	goto A
ah:
	hI = *(*float64)(unsafe.Add(a, uint32(bf)))
	ak = base.I32_trunc_sat_f64_u(hI)
	if bg == ak {
		E = 1
		goto h
	}
	d7 = 0
	al = *(*int32)(unsafe.Add(a, _consts[0]))
	am = al + ak
	d8 = *(*int32)(unsafe.Add(a, uint32(am)))
	if d8 != bh {
		goto a7
	}
	if cs == 195 {
		goto a8
	}
	d9 = Fn2073(m, bg, ak, bh)
	a = m.M
	E = d9
	goto h
a7:
	E = d7
	goto h
a8:
	ea = *(*int32)(unsafe.Add(a, uint32(am+4)))
	eb = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[20])))
	ec = *(*int32)(unsafe.Add(a, uint32(am+6)))
	ed = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[21])))
	E = base.B2i32(ea == eb) & base.B2i32(ec == ed)
	goto h
p:
	br = *(*int32)(unsafe.Add(a, _consts[0]))
	bs = int32(*(*uint8)(unsafe.Add(a, _consts[8])))
	bt = 72
	bu = int32(*(*uint16)(unsafe.Add(a, uint32(bs<<1)+uint32(_consts[4]))))
	ap = bs * 12
	O = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[5])))
	eo = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[6])))
	if uint32(eo) <= uint32(O) {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[5]))) = O + bu
	ep = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*uint8)(unsafe.Add(a, uint32(ep+int32(uint32(O)>>4)))) = uint8(bt)
	G = O
ba:
	P = br + G
	*(*int64)(unsafe.Add(a, uint32(P)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = G + 16
	*(*int32)(unsafe.Add(a, uint32(P))) = 0
	gr = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = gr
	gs = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = gs
	bv = b + 608
	l = *(*float64)(unsafe.Add(a, uint32(bv)))
	cB = *(*int64)(unsafe.Add(a, uint32(bv)+8))
	cC = cB + -1
	if 3 < uint64(cC) {
		goto r
	}
	switch base.I32_wrap_i64(cC) {
	default:
	case 1, 2:
		goto r
	case 3:
		goto bb
	}
	cD = base.I64_reinterpret_f64(l)
	if 18444492273895866367 < uint64(cD) {
		goto bc
	}
	cE = cD
bd:
	Z = cE
I:
	et = 0
	eu = *(*int32)(unsafe.Add(a, _consts[0]))
	bz = eu + G
	*(*int32)(unsafe.Add(a, uint32(bz))) = 1
	if Z == 0 {
		goto be
	}
	cG = Z
bf:
	*(*int64)(unsafe.Add(a, uint32(bz+et)+16)) = cG
	*(*int32)(unsafe.Add(a, uint32(P))) = 1
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = q
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = base.F64_convert_i32_u(G)
	cH = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = cH
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = q
	gt = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	gu = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = cH
	gv = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = gv
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = gu
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = gt
	Fn750(m, b+1168, b+592, b+576, b+560, b+544)
	a = m.M
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	ar = br
	goto ar
ak:
	ei = Fn1985(m, bl, bk)
	a = m.M
	F = ei
	goto al
q:
	Y = cu<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(k)) | -2251799813685248
	goto B
am:
	if base.F64_ge(k, float64(0)) == 0 {
		goto bg
	}
	if base.F64_lt(k, float64(4.294967296e+09)) != 0 {
		goto q
	}
bg:
	if base.F64_ge(k, float64(2.251799813685248e+15)) == 0 {
		goto J
	}
	if base.F64_lt(k, float64(2.251804108652544e+15)) == 0 {
		goto J
	}
	bp = base.I32_trunc_sat_f64_u(base.F64_add(k, float64(-2.251799813685248e+15)))
bh:
	Y = base.I64_extend_i32_u(bp) | -2212217395085312
	goto B
an:
	cx = 9221120237041090560
	goto ao
J:
	ej = 0
	bn = Fn1963(m, ej, 4)
	a = m.M
	ek = *(*int32)(unsafe.Add(a, _consts[0]))
	ao = bn + ek
	cy = base.I64_trunc_sat_f64_u(base.F64_abs(k))
	*(*int64)(unsafe.Add(a, uint32(ao)+8)) = cy
	*(*int32)(unsafe.Add(a, uint32(ao))) = base.F64_lt(k, float64(0))
	if uint64(cy) < 4294967296 {
		goto bi
	}
	bo = 2
bj:
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = bo
	bp = bn
	goto bh
bi:
	bo = 1
	goto bj
ap:
	cz = -2243003720663040
	goto aq
a9:
	eq = Fn1985(m, bu, bt)
	a = m.M
	G = eq
	goto ba
r:
	Z = cB<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(l)) | -2251799813685248
	goto I
bb:
	if base.F64_ge(l, float64(0)) == 0 {
		goto bk
	}
	if base.F64_lt(l, float64(4.294967296e+09)) != 0 {
		goto r
	}
bk:
	if base.F64_ge(l, float64(2.251799813685248e+15)) == 0 {
		goto K
	}
	if base.F64_lt(l, float64(2.251804108652544e+15)) == 0 {
		goto K
	}
	by = base.I32_trunc_sat_f64_u(base.F64_add(l, float64(-2.251799813685248e+15)))
bl:
	Z = base.I64_extend_i32_u(by) | -2212217395085312
	goto I
bc:
	cE = 9221120237041090560
	goto bd
K:
	er = 0
	bw = Fn1963(m, er, 4)
	a = m.M
	es = *(*int32)(unsafe.Add(a, _consts[0]))
	aq = bw + es
	cF = base.I64_trunc_sat_f64_u(base.F64_abs(l))
	*(*int64)(unsafe.Add(a, uint32(aq)+8)) = cF
	*(*int32)(unsafe.Add(a, uint32(aq))) = base.F64_lt(l, float64(0))
	if uint64(cF) < 4294967296 {
		goto bm
	}
	bx = 2
bn:
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = bx
	by = bw
	goto bl
bm:
	bx = 1
	goto bn
be:
	cG = -2243003720663040
	goto bf
as:
	eA = Fn1985(m, bC, 7)
	a = m.M
	R = eA
	goto at
au:
	bF = bD
	goto av
aw:
	*(*uint16)(unsafe.Add(a, uint32(j)+6)) = uint16(bH)
	goto aB
aC:
	*(*int64)(unsafe.Add(a, uint32(I)+8)) = 2
	eT = *(*int32)(unsafe.Add(a, _consts[0]))
	hK = *(*float64)(unsafe.Add(a, uint32(ay)))
	eU = *(*int32)(unsafe.Add(a, uint32(eT+base.I32_trunc_sat_f64_u(hK))))
	eV = int32(*(*uint8)(unsafe.Add(a, uint32(eU)+uint32(_consts[1]))))
	*(*float64)(unsafe.Add(a, uint32(I))) = base.F64_convert_i32_u(int32(uint32(eV)>>4) & 1)
	goto C
aD:
	*(*int64)(unsafe.Add(a, uint32(I)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(I))) = 0
	goto C
aF:
	eS = *(*int32)(unsafe.Add(a, uint32(az)+4))
	u = *(*int64)(unsafe.Add(a, uint32(bM+eS)))
	if u == 0 {
		cO = 0
		*(*int64)(unsafe.Add(a, uint32(i)+40)) = cO
		*(*int64)(unsafe.Add(a, uint32(i)+32)) = cO
		goto i
	}
	if !(18444492273895866367 < uint64(u)) {
		*(*int64)(unsafe.Add(a, uint32(i)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(i)+32)) = u
		goto i
	}
	if u&4398046511104 != 0 {
		Fn1964(m, i+32, u)
		a = m.M
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(i)+40)) = int64(uint64(u)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(i)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(u))
	goto i
D:
	bN = b + 1232
	eZ = 4
	bO = int32(*(*uint8)(unsafe.Add(a, _consts[15])))
	bP = int32(*(*uint16)(unsafe.Add(a, uint32(bO<<1)+uint32(_consts[4]))))
	aB = bO * 12
	U = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[5])))
	e0 = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[6])))
	if uint32(e0) <= uint32(U) {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[5]))) = U + bP
	e1 = *(*int32)(unsafe.Add(a, _consts[7]))
	e2 = 7
	*(*uint8)(unsafe.Add(a, uint32(e1+int32(uint32(U)>>4)))) = uint8(e2)
	V = U
bp:
	*(*int64)(unsafe.Add(a, uint32(bN)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(bN))) = base.F64_convert_i32_u(V)
	e4 = 0
	e5 = *(*int32)(unsafe.Add(a, _consts[0]))
	W = e5 + V
	*(*uint16)(unsafe.Add(a, uint32(W)+2)) = uint16(eZ)
	*(*uint16)(unsafe.Add(a, uint32(W))) = uint16(e4)
	*(*int64)(unsafe.Add(a, uint32(W)+4)) = 65536
	bQ = V + 16
	bR = 2147483647
	if uint32(bQ) < uint32(bR) {
		goto bq
	}
	bS = bR
br:
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = bS
	gE = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = gE
	gF = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = gF
	Fn2092(m, b+1216, b+464, 328, 1066896)
	a = m.M
	e6 = m.ExcPending
	if e6 != 0 {
		goto a
	}
	gG = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = gG
	gH = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = gH
	gI = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = gI
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = gJ
	Fn672(m, b+1168, b+448, b+432)
	a = m.M
	e7 = m.ExcPending
	if e7 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = -536561674281432
	cS = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	cT = cS + -1
	if 3 < uint64(cT) {
		goto s
	}
	switch base.I32_wrap_i64(cT) {
	default:
	case 1, 2:
		goto s
	case 3:
		goto bs
	}
	cU = base.I64_reinterpret_f64(n)
	if 18444492273895866367 < uint64(cU) {
		goto bt
	}
	cV = cU
bu:
	aO = cV
L:
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = aO
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = cY
	gK = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = gK
	gL = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = gL
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cX
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = cY
	Fn1327(m, b+1296, b+416, b+400, b+384, 2, b+992)
	a = m.M
	fa = m.ExcPending
	if fa != 0 {
		goto a
	}
	cZ = 4679766129151836160
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = cZ
	c0 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = c0
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cZ
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = c0
	Fn608(m, b+1168, b+368, -199021106)
	a = m.M
	fb = m.ExcPending
	if fb != 0 {
		goto a
	}
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = c2
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = c2
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = c1
	Fn2092(m, b+1168, b+352, 73384, 1066968)
	a = m.M
	fc = m.ExcPending
	if fc != 0 {
		goto a
	}
	aP = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aP
	gM = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = gM
	gN = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = gN
	gO = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = gO
	gP = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = gP
	Fn1291(m, b+960, b+336, b+320, b+304)
	a = m.M
	fd = m.ExcPending
	if fd != 0 {
		goto a
	}
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+968))
	if 1 < uint64(c3+-1) {
		goto bv
	}
	ds = *(*float64)(unsafe.Add(a, uint32(b)+960))
	dt = float64(0)
	if base.F64_gt(ds, dt)|base.F64_lt(ds, dt) != 1 {
		goto t
	}
	goto k
aG:
	if cR == 0 {
		goto E
	}
	gC = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = gC
	gD = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = gD
	aA = b + 480
	aN = *(*int64)(unsafe.Add(a, uint32(aA)+8))
	if aN != 1 {
		goto bw
	}
	dq = *(*float64)(unsafe.Add(a, uint32(aA)))
	dr = float64(0)
	T = base.F64_gt(dq, dr) | base.F64_lt(dq, dr)
u:
	if T == 0 {
		goto E
	}
	goto D
bw:
	aY = *(*float64)(unsafe.Add(a, uint32(aA)))
	if aN&-129 == 67 {
		eW = 0
		eX = *(*int32)(unsafe.Add(a, _consts[0]))
		eY = *(*int32)(unsafe.Add(a, uint32(eX+base.I32_trunc_sat_f64_u(aY))))
		T = base.B2i32(eY != eW)
		goto u
	}
	if aN == 4 {
		T = base.F64_ne(aY, float64(0))
		goto u
	}
	T = base.B2i32(base.I32_trunc_sat_f64_u(aY) != 0)
	goto u
bo:
	e3 = Fn1985(m, bP, 7)
	a = m.M
	V = e3
	goto bp
bq:
	bS = bQ
	goto br
s:
	aO = cS<<43 | base.I64_extend_i32_u(bG) | -2251799813685248
	goto L
bs:
	if base.F64_ge(n, float64(0)) == 0 {
		goto bx
	}
	if base.F64_lt(n, float64(4.294967296e+09)) != 0 {
		goto s
	}
bx:
	if base.F64_ge(n, float64(2.251799813685248e+15)) == 0 {
		goto M
	}
	if base.F64_lt(n, float64(2.251804108652544e+15)) == 0 {
		goto M
	}
	bV = base.I32_trunc_sat_f64_u(base.F64_add(n, float64(-2.251799813685248e+15)))
by:
	aO = base.I64_extend_i32_u(bV) | -2212217395085312
	goto L
bt:
	cV = 9221120237041090560
	goto bu
M:
	e8 = 0
	bT = Fn1963(m, e8, 4)
	a = m.M
	e9 = *(*int32)(unsafe.Add(a, _consts[0]))
	aC = bT + e9
	cW = base.I64_trunc_sat_f64_u(base.F64_abs(n))
	*(*int64)(unsafe.Add(a, uint32(aC)+8)) = cW
	*(*int32)(unsafe.Add(a, uint32(aC))) = base.F64_lt(n, float64(0))
	if uint64(cW) < 4294967296 {
		goto bz
	}
	bU = 2
bA:
	*(*int32)(unsafe.Add(a, uint32(aC)+4)) = bU
	bV = bT
	goto by
bz:
	bU = 1
	goto bA
t:
	fh = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if fh == 0 {
		goto bB
	}
	gS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gS
	gT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = gT
	goto c
bv:
	if c3 == 0 {
		goto t
	}
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = gQ
	gR = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = gR
	aD = b + 288
	aR = *(*int64)(unsafe.Add(a, uint32(aD)+8))
	if aR != 1 {
		goto bC
	}
	du = *(*float64)(unsafe.Add(a, uint32(aD)))
	dv = float64(0)
	X = base.F64_gt(du, dv) | base.F64_lt(du, dv)
v:
	if X != 0 {
		goto k
	}
	goto t
bC:
	aZ = *(*float64)(unsafe.Add(a, uint32(aD)))
	if aR&-129 == 67 {
		fe = 0
		ff = *(*int32)(unsafe.Add(a, _consts[0]))
		fg = *(*int32)(unsafe.Add(a, uint32(ff+base.I32_trunc_sat_f64_u(aZ))))
		X = base.B2i32(fg != fe)
		goto v
	}
	if aR == 4 {
		X = base.F64_ne(aZ, float64(0))
		goto v
	}
	X = base.B2i32(base.I32_trunc_sat_f64_u(aZ) != 0)
	goto v
bB:
	c4 = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c4
	*(*int64)(unsafe.Add(a, uint32(l0))) = c4
	goto c
aM:
	a0 = base.F64_convert_i32_u(base.B2i32(2 < uint32(aE&-5)) & base.B2i32(aE&-129 != 67))
	goto aS
aO:
	fn = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	v = *(*int64)(unsafe.Add(a, uint32(bW+fn)))
	if v == 0 {
		c7 = 0
		*(*int64)(unsafe.Add(a, uint32(f)+40)) = c7
		*(*int64)(unsafe.Add(a, uint32(f)+32)) = c7
		goto l
	}
	if !(18444492273895866367 < uint64(v)) {
		*(*int64)(unsafe.Add(a, uint32(f)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(f)+32)) = v
		goto l
	}
	if v&4398046511104 != 0 {
		Fn1964(m, f+32, v)
		a = m.M
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = int64(uint64(v)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(f)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(v))
	goto l
aQ:
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(A))) = 4665148671816368128
	goto G
aP:
	g0 = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(f))) = g0
	g1 = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = g1
	Fn1036(m, f+32, f)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = 195
	hM = *(*float64)(unsafe.Add(a, uint32(f)+32))
	*(*float64)(unsafe.Add(a, uint32(A))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(hM))
	goto G
aR:
	hN = *(*float64)(unsafe.Add(a, uint32(bY)))
	aG = base.I32_trunc_sat_f64_u(hN)
	if bZ == aG {
		J = 1
		goto m
	}
	fo = 0
	aH = *(*int32)(unsafe.Add(a, _consts[0]))
	aI = aH + aG
	fp = *(*int32)(unsafe.Add(a, uint32(aI)))
	if fp != b0 {
		goto bD
	}
	if c9 == 195 {
		goto bE
	}
	fq = Fn2073(m, bZ, aG, b0)
	a = m.M
	J = fq
	goto m
bD:
	J = fo
	goto m
bE:
	fr = *(*int32)(unsafe.Add(a, uint32(aI+4)))
	fs = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[20])))
	ft = *(*int32)(unsafe.Add(a, uint32(aI+6)))
	fu = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[21])))
	J = base.B2i32(fr == fs) & base.B2i32(ft == fu)
	goto m
aT:
	if b1 == 6 {
		goto bF
	}
	dw = float64(0)
bG:
	dx = dw
	goto aZ
aV:
	fB = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	w = *(*int64)(unsafe.Add(a, uint32(b2+fB)))
	if w == 0 {
		db = 0
		*(*int64)(unsafe.Add(a, uint32(g)+40)) = db
		*(*int64)(unsafe.Add(a, uint32(g)+32)) = db
		goto n
	}
	if !(18444492273895866367 < uint64(w)) {
		*(*int64)(unsafe.Add(a, uint32(g)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(g)+32)) = w
		goto n
	}
	if w&4398046511104 != 0 {
		Fn1964(m, g+32, w)
		a = m.M
		goto n
	}
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = int64(uint64(w)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(g)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(w))
	goto n
aX:
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(B))) = 4665148671816368128
	goto H
aW:
	hb = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(g))) = hb
	hc = *(*int64)(unsafe.Add(a, uint32(g)+24))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = hc
	Fn1036(m, g+32, g)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = 195
	hP = *(*float64)(unsafe.Add(a, uint32(g)+32))
	*(*float64)(unsafe.Add(a, uint32(B))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(hP))
	goto H
aY:
	hQ = *(*float64)(unsafe.Add(a, uint32(b4)))
	aK = base.I32_trunc_sat_f64_u(hQ)
	if b5 == aK {
		K = 1
		goto o
	}
	fC = 0
	aL = *(*int32)(unsafe.Add(a, _consts[0]))
	aM = aL + aK
	fD = *(*int32)(unsafe.Add(a, uint32(aM)))
	if fD != b6 {
		goto bH
	}
	if dd == 195 {
		goto bI
	}
	fE = Fn2073(m, b5, aK, b6)
	a = m.M
	K = fE
	goto o
bH:
	K = fC
	goto o
bI:
	hf = *(*int64)(unsafe.Add(a, uint32(aM+4)))
	hg = *(*int64)(unsafe.Add(a, uint32(aL)+uint32(_consts[22])))
	hh = *(*int64)(unsafe.Add(a, uint32(aM+4)))
	hi = *(*int64)(unsafe.Add(a, uint32(aL)+uint32(_consts[22])))
	K = base.B2i32(hf == hg) & base.B2i32(hh == hi)
	goto o
bF:
	dw = float64(1)
	goto bG
a0:
	dh = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dh
	*(*int64)(unsafe.Add(a, uint32(l0))) = dh
	goto c
aL:
	dk = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dk
	*(*int64)(unsafe.Add(a, uint32(l0))) = dk
	goto c
}
func Fn238(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var b0, b, b1, b2, b3, as, at, au, av, J, u, b4, b5, b6, p, v int32
	var aw, b7, ax, b8, K, ay, az, b9, ca, aA, cb, cc, cd, ce, e, aB int32
	var q, aC, w, cf, cg, ch, ci, cj, ck, x, cl, cm, cn, co, cp, cq int32
	var cr, aD, L, y, N, cs, aE, aF, O, P, Q, h, i, R, S, ct int32
	var cu, cv, aG, cw, cx, cy, cz, cA, T, cB, cC, cD, z, U, cE, cF int32
	var cG, A, cH, cI, cJ, cK, cL, V, cM, cN, cO, B, cP, cQ, cR, cS int32
	var n, cT, d, aH, aI, cU, W, cV, aJ, aK, aL, j, cW, cX, cY, aM int32
	var cZ, c0, c1, c2, aN, aO, aP, X, c3, Y, Z, c4, c5, r, aQ, aR int32
	var aS, aa, c6, aT, aU, c7, c8, ab, ac, ad, aV, aW, aX, aY, ae, C int32
	var c9, aZ, da, D, db, a0, a1, a2, af, E, dc, dd, de, s, F, a3 int32
	var df, a4, dg, ag, a5, a6, dh, di, a7, dj, dk, dl, dm, dn int32
	var c, G, do, dp, dq, dr, ds, a8, a9, ba, bb, bc, H, bd, be, dt int64
	var du, dv, dw, dx, bf, bg, dy, dz, dA, dB, dC, dD, ah, bh, dE, bi int64
	var bj, dF, dG, dH, dI, dJ, dK, k, bk, bl, dL, dM, dN, dO, dP, dQ int64
	var bm, dR, dS, ai, bn, aj, dT, dU, bo, dV, dW, ak, bp, bq, dX, dY int64
	var br, dZ, d0, d1, d2, d3, bs, bt, d4, d5, d6, d7, d8, d9, ea, eb int64
	var bu, bv, ec, ed, ee, ef, eg, eh, ei, ej, bw, ek, el, al, em, en int64
	var t, bx, eo, ep, eq, er, es, l, et, am, by, eu, ev, an, ew, ex int64
	var ey, ez, eA, eB, eC, eD, eE, eF, eG, eH, eI, eJ, eK, eL, eM, eN int64
	var bz, eO, eP, bA, eQ, eR, eS, eT, eU, eV, bB, eW, eX, eY, eZ, e0 int64
	var e1, e2, e3, e4, e5, e6, e7, e8, e9, fa, fb, fc, bC, bD, bE, bF int64
	var bG, I, bH, bI, fd, fe, ff, fg, fh, bJ, bK, bL, fi, fj, fk, fl int64
	var fm, fn, fo, fp, fq, fr, fs int64
	var ft, f, fu, fv, fw, fx, bM, bN, bO, bP, ao, fy, o, bQ, bR, bS float64
	var bT, ap, fz, bU, bV, bW, bX, aq, fA, bY, fB, fC, bZ, fD, ar, fE float64
	var fF, fG, fH, g, fI float64
	_, _ = ch, co
	b0 = m.G0
	b = b0 - 3184
	m.G0 = b
	if 33030144 <= uint32(b+1136) {
		goto r
	}
	b1 = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(b1-(b+1136)) < 131073 {
		goto r
	}
	Fn465(m, b+1136)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
r:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = c
	G = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = G
	do = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = do
	if G == c {
		goto s
	}
	if G != 7 {
		goto E
	}
	ft = *(*float64)(unsafe.Add(a, uint32(b)+1120))
	if base.I32_trunc_sat_f64_u(ft) == 0 {
		goto s
	}
E:
	dp = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = dq
	Fn226(m, b+1104, l1, b+848)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	if base.I32_wrap_i64(G) != 72 {
		goto F
	}
	as = *(*int32)(unsafe.Add(a, _consts[0]))
	at = int32(*(*uint8)(unsafe.Add(a, _consts[8])))
	au = 72
	av = int32(*(*uint16)(unsafe.Add(a, uint32(at<<1)+uint32(_consts[4]))))
	J = at * 12
	u = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[5])))
	b4 = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[6])))
	if uint32(b4) <= uint32(u) {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[5]))) = u + av
	b5 = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*uint8)(unsafe.Add(a, uint32(b5+int32(uint32(u)>>4)))) = uint8(au)
	p = u
H:
	v = as + p
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = p + 16
	*(*int32)(unsafe.Add(a, uint32(v))) = 0
	dr = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = ds
	aw = b + 768
	f = *(*float64)(unsafe.Add(a, uint32(aw)))
	a8 = *(*int64)(unsafe.Add(a, uint32(aw)+8))
	a9 = a8 + -1
	if 3 < uint64(a9) {
		goto h
	}
	switch base.I32_wrap_i64(a9) {
	default:
	case 1, 2:
		goto h
	case 3:
		goto I
	}
	ba = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(ba) {
		goto J
	}
	bb = ba
K:
	H = bb
t:
	b9 = 0
	ca = *(*int32)(unsafe.Add(a, _consts[0]))
	aA = ca + p
	*(*int32)(unsafe.Add(a, uint32(aA))) = 1
	if H == 0 {
		goto L
	}
	bd = H
M:
	*(*int64)(unsafe.Add(a, uint32(aA+b9)+16)) = bd
	*(*int32)(unsafe.Add(a, uint32(v))) = 1
	be = 72
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = be
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = base.F64_convert_i32_u(p)
	dt = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	du = *(*int64)(unsafe.Add(a, uint32(l2)))
	dv = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = dv
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = du
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = dt
	Fn660(m, b+1088, b+752, b+736)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	e = as
N:
	ah = 7
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = ah
	bh = 0
	*(*int64)(unsafe.Add(a, uint32(l4))) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = ah
	dE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = dE
	bi = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = bi
	aB = 0
	bj = bi & 4294967295
	if bj != ah {
		x = aB
		goto i
	}
	fu = *(*float64)(unsafe.Add(a, uint32(b)+1120))
	q = base.I32_trunc_sat_f64_u(fu)
	aC = e + q
	w = int32(*(*uint16)(unsafe.Add(a, uint32(aC)+6)))
	if w == 0 {
		x = q
		goto i
	}
	dF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = dG
	cf = Fn706(m, b+720)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	if cf != 0 {
		x = q
		goto i
	}
	ch = 0
	ci = *(*int32)(unsafe.Add(a, _consts[0]))
	cj = *(*int32)(unsafe.Add(a, _consts[10]))
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(ci+cj+w*24)+22)))
	if ck == 0 {
		goto O
	}
	x = q
i:
	dH = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = dI
	Fn848(m, b+928, b+704)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = dK
	fv = *(*float64)(unsafe.Add(a, uint32(b)+1104))
	cm = *(*int32)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(fv))))
	aD = aB
	L = x
	y = 65536
	N = cm
P:
	cs = *(*int32)(unsafe.Add(a, _consts[11]))
	if N == 0 {
		goto Q
	}
	aE = e + l1
	aF = e + L
	fw = *(*float64)(unsafe.Add(a, uint32(l3)))
	O = base.I32_trunc_sat_f64_u(fw)
	P = e + O
	Q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	h = aD + e + 9
	i = 0
	R = e
R:
	if y != 65536 {
		goto S
	}
	fx = *(*float64)(unsafe.Add(a, uint32(b)+1104))
	S = e + base.I32_trunc_sat_f64_u(fx)
	ct = *(*int32)(unsafe.Add(a, uint32(S)))
	if uint32(ct) <= uint32(i) {
		goto j
	}
	cu = *(*int32)(unsafe.Add(a, uint32(S)+8))
	if uint32(cu) <= uint32(i) {
		goto j
	}
	cv = *(*int32)(unsafe.Add(a, uint32(S)+4))
	k = *(*int64)(unsafe.Add(a, uint32(R+cv)))
	if k == 0 {
		goto j
	}
	if 18444492273895866367 < uint64(k) {
		goto T
	}
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = k
k:
	dL = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = dM
U:
	cy = int32(*(*uint16)(unsafe.Add(a, uint32(aF)+6)))
	if y == cy {
		goto d
	}
	if bj != 7 {
		goto V
	}
	cz = *(*int32)(unsafe.Add(a, _consts[11]))
	if cz == cs {
		goto d
	}
V:
	dN = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = dQ
	Fn623(m, b+912, b+688, b+672)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	bm = *(*int64)(unsafe.Add(a, uint32(b)+920))
	if 1 < uint64(bm+-1) {
		goto W
	}
	bM = *(*float64)(unsafe.Add(a, uint32(b)+912))
	bN = float64(0)
	if base.F64_gt(bM, bN)|base.F64_lt(bM, bN) == 1 {
		goto d
	}
b:
	aZ = i + 1
	if N != aZ {
		h = h + 12
		i = aZ
		R = R + 8
		goto R
	}
Q:
	e6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = e9
	Fn233(m, b+928, l1, b+176, b+160)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	D = e + l1
	db = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if db != 72 {
		goto X
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = base.F64_convert_i32_u(l1)
	fa = int64(*(*uint8)(unsafe.Add(a, uint32(D)+304)))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = fa
	fH = *(*float64)(unsafe.Add(a, uint32(D)+296))
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = fH
	a0 = int32(*(*uint8)(unsafe.Add(a, _consts[8])))
	a1 = 72
	a2 = int32(*(*uint16)(unsafe.Add(a, uint32(a0<<1)+uint32(_consts[4]))))
	af = a0 * 12
	E = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[5])))
	dc = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[6])))
	if uint32(dc) <= uint32(E) {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[5]))) = E + a2
	dd = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*uint8)(unsafe.Add(a, uint32(dd+int32(uint32(E)>>4)))) = uint8(a1)
	s = E
Z:
	F = e + s
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = s + 16
	*(*int32)(unsafe.Add(a, uint32(F))) = 0
	fb = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = fc
	a3 = b + 80
	g = *(*float64)(unsafe.Add(a, uint32(a3)))
	bC = *(*int64)(unsafe.Add(a, uint32(a3)+8))
	bD = bC + -1
	if 3 < uint64(bD) {
		goto l
	}
	switch base.I32_wrap_i64(bD) {
	default:
	case 1, 2:
		goto l
	case 3:
		goto aa
	}
	bE = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(bE) {
		goto ab
	}
	bF = bE
ac:
	I = bF
u:
	dh = 0
	di = *(*int32)(unsafe.Add(a, _consts[0]))
	a7 = di + s
	*(*int32)(unsafe.Add(a, uint32(a7))) = 1
	if I == 0 {
		goto ad
	}
	bH = I
ae:
	*(*int64)(unsafe.Add(a, uint32(a7+dh)+16)) = bH
	*(*int32)(unsafe.Add(a, uint32(F))) = 1
	bI = 72
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = bI
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = base.F64_convert_i32_u(s)
	fd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	fe = *(*int64)(unsafe.Add(a, uint32(l2)))
	ff = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ff
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = fe
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = fd
	Fn660(m, b+1120, b+64, b+48)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
af:
	fl = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = fl
	fm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = fq
	Fn224(m, b+928, l1, b+32, b+16, b)
	a = m.M
	dm = m.ExcPending
	if dm == 0 {
		fr = *(*int64)(unsafe.Add(a, uint32(l4)+8))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fr
		fs = *(*int64)(unsafe.Add(a, uint32(l4)))
		*(*int64)(unsafe.Add(a, uint32(l0))) = fs
		m.G0 = b + 3184
		return
	}
a:
	return
s:
	Fn1983(m, 42, 73624)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
F:
	dw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = dx
	Fn2092(m, b+1056, b+832, 108416, 1263312)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	bf = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = bf
	dy = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	dz = *(*int64)(unsafe.Add(a, uint32(l2)))
	dA = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = dB
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = dz
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = dy
	Fn1291(m, b+928, b+816, b+800, b+784)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	dC = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = dD
	ce = *(*int32)(unsafe.Add(a, _consts[0]))
	e = ce
	goto N
G:
	b6 = Fn1985(m, av, au)
	a = m.M
	p = b6
	goto H
h:
	H = a8<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto t
I:
	if base.F64_ge(f, float64(0)) == 0 {
		goto ag
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto h
	}
ag:
	if base.F64_ge(f, float64(2.251799813685248e+15)) == 0 {
		goto v
	}
	if base.F64_lt(f, float64(2.251804108652544e+15)) == 0 {
		goto v
	}
	az = base.I32_trunc_sat_f64_u(base.F64_add(f, float64(-2.251799813685248e+15)))
ah:
	H = base.I64_extend_i32_u(az) | -2212217395085312
	goto t
J:
	bb = 9221120237041090560
	goto K
v:
	b7 = 0
	ax = Fn1963(m, b7, 4)
	a = m.M
	b8 = *(*int32)(unsafe.Add(a, _consts[0]))
	K = ax + b8
	bc = base.I64_trunc_sat_f64_u(base.F64_abs(f))
	*(*int64)(unsafe.Add(a, uint32(K)+8)) = bc
	*(*int32)(unsafe.Add(a, uint32(K))) = base.F64_lt(f, float64(0))
	if uint64(bc) < 4294967296 {
		goto ai
	}
	ay = 2
aj:
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = ay
	az = ax
	goto ah
ai:
	ay = 1
	goto aj
L:
	bd = -2243003720663040
	goto M
O:
	cn = int32(*(*uint16)(unsafe.Add(a, uint32(aC))))
	co = 0
	cp = *(*int32)(unsafe.Add(a, _consts[0]))
	cq = *(*int32)(unsafe.Add(a, _consts[10]))
	cr = *(*int32)(unsafe.Add(a, uint32(cp+cq+w*24)+8))
	aD = cr + 8
	L = q
	y = w
	N = cn
	goto P
j:
	bl = 0
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = bl
	goto k
S:
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(h+-1))))
	if cw&4 == 0 {
		goto b
	}
	bk = int64(*(*uint8)(unsafe.Add(a, uint32(h))))
	if bk == 5 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = bk
	cx = *(*int32)(unsafe.Add(a, uint32(h+-5)))
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = base.F64_convert_i32_u(cx)
	goto U
T:
	if k&4398046511104 != 0 {
		aG = b + 928
		*(*int64)(unsafe.Add(a, uint32(aG)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aG))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = int64(uint64(k)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	goto k
d:
	bn = int64(*(*uint8)(unsafe.Add(a, uint32(aE)+176)))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = bn
	fy = *(*float64)(unsafe.Add(a, uint32(aE)+168))
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = fy
	aj = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	o = *(*float64)(unsafe.Add(a, uint32(b)+1088))
	if bn != 6 {
		goto ak
	}
	dT = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = dU
	Fn572(m, b+896, b+560)
	a = m.M
	bo = *(*int64)(unsafe.Add(a, uint32(b)+904))
	if 1 < uint64(bo+-1) {
		goto al
	}
	bQ = *(*float64)(unsafe.Add(a, uint32(b)+896))
	bR = float64(0)
	if base.F64_gt(bQ, bR)|base.F64_lt(bQ, bR) == 1 {
		goto w
	}
x:
	bu = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bu
	ec = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	ed = *(*int64)(unsafe.Add(a, uint32(l3)))
	ee = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ef
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ed
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ec
	Fn1291(m, b+928, b+448, b+432, b+416)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	eg = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = eh
am:
	ei = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = ej
an:
	bw = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	if 1 < uint64(bw+-1) {
		goto ao
	}
	bU = *(*float64)(unsafe.Add(a, uint32(b)+1040))
	bV = float64(0)
	if base.F64_gt(bU, bV)|base.F64_lt(bU, bV) == 1 {
		goto y
	}
	goto b
W:
	if bm == 0 {
		goto b
	}
	dR = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = dS
	T = b + 656
	ai = *(*int64)(unsafe.Add(a, uint32(T)+8))
	if ai != 1 {
		goto ap
	}
	bO = *(*float64)(unsafe.Add(a, uint32(T)))
	bP = float64(0)
	z = base.F64_gt(bO, bP) | base.F64_lt(bO, bP)
m:
	if z == 0 {
		goto b
	}
	goto d
ap:
	ao = *(*float64)(unsafe.Add(a, uint32(T)))
	if ai&-129 == 67 {
		cB = 0
		cC = *(*int32)(unsafe.Add(a, _consts[0]))
		cD = *(*int32)(unsafe.Add(a, uint32(cC+base.I32_trunc_sat_f64_u(ao))))
		z = base.B2i32(cD != cB)
		goto m
	}
	if ai == 4 {
		z = base.F64_ne(ao, float64(0))
		goto m
	}
	z = base.B2i32(base.I32_trunc_sat_f64_u(ao) != 0)
	goto m
ak:
	bs = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bs
	Fn2092(m, b+976, b+640, 72288, 1263384)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	d9 = *(*int64)(unsafe.Add(a, uint32(l3)))
	ea = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = eb
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = d9
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = d8
	Fn1298(m, b+1040, b+624, b+608, b+592, b+576)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	goto an
w:
	bp = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bp
	Fn2092(m, b+928, b+528, 72288, 1170504)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	fz = *(*float64)(unsafe.Add(a, uint32(b)+928))
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = fz
	dX = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = dY
	br = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = br
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = d3
	Fn1298(m, b+1024, b+512, b+496, b+480, b+464)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	goto am
al:
	if bo == 0 {
		goto x
	}
	dV = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = dW
	U = b + 544
	ak = *(*int64)(unsafe.Add(a, uint32(U)+8))
	if ak != 1 {
		goto aq
	}
	bS = *(*float64)(unsafe.Add(a, uint32(U)))
	bT = float64(0)
	A = base.F64_gt(bS, bT) | base.F64_lt(bS, bT)
n:
	if A == 0 {
		goto x
	}
	goto w
aq:
	ap = *(*float64)(unsafe.Add(a, uint32(U)))
	if ak&-129 == 67 {
		cE = 0
		cF = *(*int32)(unsafe.Add(a, _consts[0]))
		cG = *(*int32)(unsafe.Add(a, uint32(cF+base.I32_trunc_sat_f64_u(ap))))
		A = base.B2i32(cG != cE)
		goto n
	}
	if ak == 4 {
		A = base.F64_ne(ap, float64(0))
		goto n
	}
	A = base.B2i32(base.I32_trunc_sat_f64_u(ap) != 0)
	goto n
y:
	if Q == 72 {
		goto ar
	}
	if Q != 7 {
		goto as
	}
	if L != O {
		goto c
	}
	cP = int32(*(*uint16)(unsafe.Add(a, uint32(aF)+6)))
	if y != cP {
		goto c
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(h+-5)))
	if cQ != base.I32_trunc_sat_f64_u(o) {
		goto c
	}
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if base.I32_wrap_i64(aj) != cR {
		goto c
	}
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(h+-1))))
	if cS&1 != 0 {
		goto c
	}
	em = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = em
	en = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = en
	n = b + 928
	cT = m.G0
	d = cT - 48
	m.G0 = d
	aH = *(*int32)(unsafe.Add(a, _consts[0]))
	fA = *(*float64)(unsafe.Add(a, uint32(b+336)))
	aI = aH + base.I32_trunc_sat_f64_u(fA)
	cU = *(*int32)(unsafe.Add(a, uint32(aI)+12))
	W = aH + cU
	cV = int32(*(*uint16)(unsafe.Add(a, uint32(aI)+6)))
	if cV != 0 {
		goto at
	}
	aJ = W + i*20
	bY = *(*float64)(unsafe.Add(a, uint32(aJ)+8))
	t = int64(*(*uint8)(unsafe.Add(a, uint32(aJ)+17)))
	if t != 58 {
		goto au
	}
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = t
	*(*float64)(unsafe.Add(a, uint32(d)+16)) = bY
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = t
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = t
	bx = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = bx
	*(*int64)(unsafe.Add(a, uint32(d))) = bx
	Fn2072(m, d+32, d)
	a = m.M
	eo = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(n))) = ep
z:
	m.G0 = d + 48
	er = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = er
	es = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = es
av:
	bz = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	if bz == 0 {
		goto b
	}
	if bz != 7 {
		goto aw
	}
	fE = *(*float64)(unsafe.Add(a, uint32(b)+1024))
	if base.I32_trunc_sat_f64_u(fE) == 0 {
		goto b
	}
aw:
	eO = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = eP
	aN = b + 256
	aO = 74728
	aP = 8
	bA = *(*int64)(unsafe.Add(a, uint32(aN)+8))
	if bA&-129 == 67 {
		goto ax
	}
	r = 0
e:
	if r != 0 {
		goto ay
	}
	eU = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = eV
	aQ = b + 240
	aR = 86264
	aS = 23
	bB = *(*int64)(unsafe.Add(a, uint32(aQ)+8))
	if bB&-129 == 67 {
		goto az
	}
	C = 0
o:
	if C == 0 {
		goto aA
	}
	eW = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = eX
	goto b
ao:
	if bw == 0 {
		goto b
	}
	ek = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = el
	V = b + 400
	al = *(*int64)(unsafe.Add(a, uint32(V)+8))
	if al != 1 {
		goto aB
	}
	bW = *(*float64)(unsafe.Add(a, uint32(V)))
	bX = float64(0)
	B = base.F64_gt(bW, bX) | base.F64_lt(bW, bX)
p:
	if B == 0 {
		goto b
	}
	goto y
aB:
	aq = *(*float64)(unsafe.Add(a, uint32(V)))
	if al&-129 == 67 {
		cM = 0
		cN = *(*int32)(unsafe.Add(a, _consts[0]))
		cO = *(*int32)(unsafe.Add(a, uint32(cN+base.I32_trunc_sat_f64_u(aq))))
		B = base.B2i32(cO != cM)
		goto p
	}
	if al == 4 {
		B = base.F64_ne(aq, float64(0))
		goto p
	}
	B = base.B2i32(base.I32_trunc_sat_f64_u(aq) != 0)
	goto p
f:
	eM = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = eN
	goto av
c:
	eG = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = eJ
	Fn1292(m, b+928, b+320, b+304)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	eK = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = eL
	goto f
as:
	if Q&-129 != 67 {
		goto c
	}
	if aj != 1 {
		goto c
	}
	eA = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = eD
	Fn688(m, b+928, b+288, b+272)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	eE = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = eF
	goto f
ar:
	if aj != 1 {
		goto c
	}
	if base.F64_gt(o, float64(-1)) == 0 {
		goto A
	}
	if base.F64_lt(o, float64(4.294967296e+09)) == 0 {
		goto A
	}
	j = base.I32_trunc_sat_f64_u(o)
aC:
	if 2147483646 < uint32(j) {
		goto B
	}
	if base.F64_ne(o, base.F64_convert_i32_u(j)) != 0 {
		goto B
	}
	cW = *(*int32)(unsafe.Add(a, uint32(P)))
	if uint32(cW) <= uint32(j) {
		goto g
	}
	cX = *(*int32)(unsafe.Add(a, uint32(P)+8))
	if uint32(cX) <= uint32(j) {
		goto g
	}
	cY = *(*int32)(unsafe.Add(a, uint32(P)+4))
	l = *(*int64)(unsafe.Add(a, uint32(e+cY+j<<3)))
	if l == 0 {
		goto g
	}
	if 18444492273895866367 < uint64(l) {
		goto aD
	}
	an = 1
	ar = base.F64_reinterpret_i64(l)
C:
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = an
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = ar
	goto f
at:
	aK = i << 3
	eq = int64(*(*uint8)(unsafe.Add(a, uint32(W+i+aK&-64))))
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = eq
	fB = *(*float64)(unsafe.Add(a, uint32(W+aK+i&-8+8)))
	*(*float64)(unsafe.Add(a, uint32(n))) = fB
	goto z
au:
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = t
	*(*float64)(unsafe.Add(a, uint32(n))) = bY
	goto z
A:
	if base.F64_gt(o, float64(0)) != 0 {
		goto aE
	}
	aL = 0
aF:
	j = aL
	goto aC
aE:
	aL = -1
	goto aF
B:
	ew = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ez
	Fn1292(m, b+1008, b+384, b+368)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	goto f
g:
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = base.F64_convert_i32_u(O)
	by = 72
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = by
	eu = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = eu
	Fn1086(m, b+928, b+352, j)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	ev = *(*int64)(unsafe.Add(a, uint32(b)+936))
	fD = *(*float64)(unsafe.Add(a, uint32(b)+928))
	an = ev
	ar = fD
	goto C
aD:
	if l&4398046511104 == 0 {
		goto aG
	}
	aM = b + 928
	*(*int64)(unsafe.Add(a, uint32(aM)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(aM))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(l)), float64(2.251799813685248e+15))
	et = *(*int64)(unsafe.Add(a, uint32(b)+936))
	fC = *(*float64)(unsafe.Add(a, uint32(b)+928))
	am = et
	bZ = fC
aH:
	if base.I32_wrap_i64(am) != 0 {
		an = am
		ar = bZ
		goto C
	}
	goto g
aG:
	am = int64(uint64(l)>>43) & 255
	bZ = base.F64_convert_i32_u(base.I32_wrap_i64(l))
	goto aH
ay:
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(l4))) = e5
	goto b
ax:
	fF = *(*float64)(unsafe.Add(a, uint32(aN)))
	X = base.I32_trunc_sat_f64_u(fF)
	if aO == X {
		r = 1
		goto e
	}
	c3 = 0
	Y = *(*int32)(unsafe.Add(a, _consts[0]))
	Z = Y + X
	c4 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if c4 != aP {
		goto aI
	}
	if bA == 195 {
		goto aJ
	}
	c5 = Fn2073(m, aO, X, aP)
	a = m.M
	r = c5
	goto e
aI:
	r = c3
	goto e
aJ:
	eQ = *(*int64)(unsafe.Add(a, uint32(Z+4)))
	eR = *(*int64)(unsafe.Add(a, uint32(Y)+uint32(_consts[23])))
	eS = *(*int64)(unsafe.Add(a, uint32(Z+4)))
	eT = *(*int64)(unsafe.Add(a, uint32(Y)+uint32(_consts[23])))
	r = base.B2i32(eQ == eR) & base.B2i32(eS == eT)
	goto e
aA:
	eY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = e3
	Fn223(m, b+928, l1, b+224, b+208, b+192)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	goto b
az:
	fG = *(*float64)(unsafe.Add(a, uint32(aQ)))
	aa = base.I32_trunc_sat_f64_u(fG)
	if aR == aa {
		C = 1
		goto o
	}
	c6 = 0
	aT = *(*int32)(unsafe.Add(a, _consts[0]))
	aU = aT + aa
	c7 = *(*int32)(unsafe.Add(a, uint32(aU)))
	if c7 != aS {
		ae = c6
		goto q
	}
	if bB == 195 {
		goto aK
	}
	c8 = Fn2073(m, aR, aa, aS)
	a = m.M
	C = c8
	goto o
q:
	C = ae
	goto o
aK:
	ab = aU + 4
	ac = aT + 86268
	ad = 22
aL:
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	aX = base.B2i32(aV == aW)
	if aV != aW {
		ae = aX
		goto q
	}
	aY = 1
	if ad != 0 {
		ab = ab + aY
		ac = ac + aY
		ad = ad + -1
		goto aL
	}
	ae = aX
	goto q
X:
	fg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = fh
	Fn2092(m, b+928, b+144, 108416, 1263456)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = bK
	bL = int64(*(*uint8)(unsafe.Add(a, uint32(D)+304)))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = bL
	fI = *(*float64)(unsafe.Add(a, uint32(D)+296))
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = fI
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bJ
	fi = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	fj = *(*int64)(unsafe.Add(a, uint32(l2)))
	fk = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = fk
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = fj
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = fi
	Fn1291(m, b+1120, b+128, b+112, b+96)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	goto af
Y:
	de = Fn1985(m, a2, a1)
	a = m.M
	s = de
	goto Z
l:
	I = bC<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto u
aa:
	if base.F64_ge(g, float64(0)) == 0 {
		goto aM
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto l
	}
aM:
	if base.F64_ge(g, float64(2.251799813685248e+15)) == 0 {
		goto D
	}
	if base.F64_lt(g, float64(2.251804108652544e+15)) == 0 {
		goto D
	}
	a6 = base.I32_trunc_sat_f64_u(base.F64_add(g, float64(-2.251799813685248e+15)))
aN:
	I = base.I64_extend_i32_u(a6) | -2212217395085312
	goto u
ab:
	bF = 9221120237041090560
	goto ac
D:
	df = 0
	a4 = Fn1963(m, df, 4)
	a = m.M
	dg = *(*int32)(unsafe.Add(a, _consts[0]))
	ag = a4 + dg
	bG = base.I64_trunc_sat_f64_u(base.F64_abs(g))
	*(*int64)(unsafe.Add(a, uint32(ag)+8)) = bG
	*(*int32)(unsafe.Add(a, uint32(ag))) = base.F64_lt(g, float64(0))
	if uint64(bG) < 4294967296 {
		goto aO
	}
	a5 = 2
aP:
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = a5
	a6 = a4
	goto aN
aO:
	a5 = 1
	goto aP
ad:
	bH = -2243003720663040
	goto ae
}
func Fn332(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var aF, b, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, u, v, aQ, aR int32
	var aS, aT, w, x, y, p, k, aU, aV, aW, j, l, z, aX, A, aY int32
	var q, B, C, aZ, a0, D, a1, a2, a3, a4, a5, a6, a7, a8, a9, c int32
	var ba, bb, bc, E, F, G, bd, be, bf, H, I, J, K, bg, bh, bi int32
	var bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw int32
	var g, bx, by, bz, bA, bB, L, N, bC, bD, r, O, bE, bF, bG, bH int64
	var bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, P int64
	var Q, bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8, R, S, T int64
	var U, V, W, X, n, Y, f, Z, aa, ab, b9, d, ca, cb, cc, cd int64
	var ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, ac, ad, co, cp, ae, af int64
	var cq, cr, cs, ct, ag, ah, cu, cv, ai, cw, cx, cy, cz, cA, aj, cB int64
	var cC, cD, ak, al, cE, cF, cG, cH, cI, am, cJ, cK, cL, an, cM, cN int64
	var cO, cP, cQ, ao, cR, cS, cT, cU, cV, cW, cX, cY, cZ, ap, aq, c0 int64
	var c1, ar, as, c2, c3, c4, c5, at, c6, c7, c8, c9, da, db, dc, dd int64
	var de, df, dg, au, dh, di, dj, dk, dl, dm, dn, av, aw, do, dp, dq int64
	var dr, ds, dt, du, dv, dw, dx, dy, ax, ay int64
	var dz, dA, dB, az, aA, e, o, dC, h, aB, s, aC, i, aD, t, aE float64
	var dD, dE, dF, dG, dH float64
	aF = m.G0
	b = aF - 5504
	m.G0 = b
	if 33030144 <= uint32(b+1392) {
		goto e
	}
	aG = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(aG-(b+1392)) < 131073 {
		goto e
	}
	Fn465(m, b+1392)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
e:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = g
	bx = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = by
	Fn2092(m, b+1376, b+1088, 73776, 1117800)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	bz = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	if bz != 1 {
		goto f
	}
	dz = *(*float64)(unsafe.Add(a, uint32(b)+1376))
	if base.F64_ne(dz, float64(2)) != 0 {
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
c:
	m.G0 = b + 5504
	return
a:
	return
l:
	Fn1983(m, 42, 72808)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bA = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = bB
	Fn2092(m, b+3456, b+1072, 88800, 1117872)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = L
	bC = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = bD
	Fn2092(m, b+3456, b+1056, 88568, 1117944)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = r
	O = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = r
	if r != 1 {
		goto g
	}
	dA = *(*float64)(unsafe.Add(a, uint32(b)+1344))
	if base.F64_ne(dA, float64(-1)) != 0 {
		goto g
	}
	bE = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = bH
	Fn2092(m, b+1328, b+1040, 89560, 1118016)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, uint32(b)+1384))
	if aM == 0 {
		goto m
	}
	bI = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = bL
	Fn718(m, b+3456, b+1024, 88568, b+1008, 1118088, 1)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	bM = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	if bM != 1 {
		goto n
	}
	dB = *(*float64)(unsafe.Add(a, uint32(b)+3456))
	if base.F64_eq(dB, float64(-1)) != 0 {
		goto o
	}
n:
	bN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(l5)))
	bT = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = bS
	Fn330(m, l0, l1, b+832, b+816, b+800, b+784)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto c
b:
	ce = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	cj = *(*int64)(unsafe.Add(a, uint32(l5)))
	ck = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = ck
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = cj
	cl = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = cl
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = ci
	Fn330(m, b+3456, l1, b+656, b+640, b+624, b+608)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	cm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = cn
	Fn2092(m, b+3456, b+592, 85840, 1119168)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = ad
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = ac
	*(*int64)(unsafe.Add(a, uint32(l4))) = ad
	co = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = cp
	Fn2092(m, b+3456, b+576, 85864, 1119240)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = af
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = ae
	*(*int64)(unsafe.Add(a, uint32(l2))) = af
	cq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = ct
	Fn2092(m, b+3456, b+560, 89864, 1119312)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = ah
	cu = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = cv
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ag
	Fn143(m, b+3456, l1, b+544, b+528)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = 37
	o = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+1376)) = o
	a9 = *(*int32)(unsafe.Add(a, _consts[0]))
	c = a9 + l1
	ai = int64(*(*uint8)(unsafe.Add(a, uint32(c)+304)))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = ai
	dC = *(*float64)(unsafe.Add(a, uint32(c)+296))
	*(*float64)(unsafe.Add(a, uint32(b)+1328)) = dC
	cw = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = cy
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ai
	Fn143(m, b+3456, l1, b+512, b+496)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	cz = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = cA
	Fn2092(m, b+3456, b+480, 88488, 1119384)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = aj
	cB = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = cB
	if aj == 1 {
		E = b + 1376
		goto p
	}
	cC = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = cD
	Fn773(m, b+3456, b+464)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	E = b + 3456
p:
	h = *(*float64)(unsafe.Add(a, uint32(E)))
	if base.F64_lt(base.F64_abs(h), float64(9.223372036854776e+18)) == 0 {
		goto q
	}
	G = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(h))
r:
	if G&1 != 0 {
		goto s
	}
	bd = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if bd == 0 {
		goto l
	}
	ak = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = ak
	al = 4680817262267990016
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = al
	cE = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = cF
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ak
	Fn662(m, b+1312, b+416, b+400, 2012170045)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	cG = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	if cG == 1 {
		H = b + 1312
		goto t
	}
	cH = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cI
	Fn773(m, b+3440, b+384)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	H = b + 3440
t:
	i = *(*float64)(unsafe.Add(a, uint32(H)))
	if base.F64_lt(base.F64_abs(i), float64(9.223372036854776e+18)) == 0 {
		goto u
	}
	J = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(i))
v:
	am = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = am
	K = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = base.F64_convert_i32_s(J | K)
	cJ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cL
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = am
	Fn718(m, b+3456, b+368, 88488, b+352, 1119456, K)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1312)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = 37
	dD = *(*float64)(unsafe.Add(a, uint32(c)+3672))
	*(*float64)(unsafe.Add(a, uint32(b)+1296)) = dD
	an = int64(*(*uint8)(unsafe.Add(a, uint32(c)+3680)))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = an
	cM = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cO
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = an
	Fn143(m, b+3456, l1, b+336, b+320)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	cP = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = cQ
w:
	cW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cZ
	Fn2092(m, b+3456, b+304, 90336, 1119528)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = aq
	c0 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c1
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ap
	Fn143(m, b+3456, l1, b+288, b+272)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	ar = 4625196817309499392
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = ar
	as = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = as
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = c3
	Fn1304(m, b+3456, b+256, b+240)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = c5
	dF = *(*float64)(unsafe.Add(a, uint32(c)+152))
	*(*float64)(unsafe.Add(a, uint32(b)+3456)) = dF
	at = int64(*(*uint8)(unsafe.Add(a, uint32(c)+160)))
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = at
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = c6
	Fn2092(m, b+3440, b+224, 86240, 1089504)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = dc
	Fn1291(m, b+1344, b+208, b+192, b+176)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	dd = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = dg
	Fn143(m, b+3456, l1, b+160, b+144)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1376)) = o
	au = int64(*(*uint8)(unsafe.Add(a, uint32(c)+3712)))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = au
	dG = *(*float64)(unsafe.Add(a, uint32(c)+3704))
	*(*float64)(unsafe.Add(a, uint32(b)+1328)) = dG
	dh = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dj
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = au
	Fn143(m, b+3456, l1, b+128, b+112)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	dk = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dn
	Fn2092(m, b+3456, b+96, 88640, 1119600)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	av = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = aw
	do = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dp
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = av
	Fn143(m, b+3456, l1, b+80, b+64)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	dq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dt
	Fn143(m, b+3456, l1, b+48, b+32)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1376)) = o
	du = int64(*(*uint8)(unsafe.Add(a, uint32(c)+3728)))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = du
	dH = *(*float64)(unsafe.Add(a, uint32(c)+3720))
	*(*float64)(unsafe.Add(a, uint32(b)+1328)) = dH
	if 33030144 <= uint32(b+3456) {
		goto h
	}
	bt = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(bt-(b+3456)) < 131073 {
		goto h
	}
	Fn465(m, b+3456)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
h:
	dv = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b))) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dy
	Fn143(m, b+3440, l1, b+16, b)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	ax = 2
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = ax
	ay = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(l3))) = ay
	*(*int64)(unsafe.Add(a, uint32(l0))) = ay
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ax
	goto c
o:
	aT = *(*int32)(unsafe.Add(a, _consts[0]))
	w = 72
	x = int32(*(*uint8)(unsafe.Add(a, _consts[8])))
	y = int32(*(*uint16)(unsafe.Add(a, uint32(x<<1)+uint32(_consts[4]))))
	p = x * 12
	k = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[5])))
	aU = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[6])))
	if uint32(aU) <= uint32(k) {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[5]))) = k + y
	aV = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*uint8)(unsafe.Add(a, uint32(aV+int32(uint32(k)>>4)))) = uint8(w)
	j = k
y:
	l = aT + j
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = j + 16
	*(*int32)(unsafe.Add(a, uint32(l))) = 0
	R = 4645603753121021952
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = R
	S = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = R
	z = b + 992
	e = *(*float64)(unsafe.Add(a, uint32(z)))
	T = *(*int64)(unsafe.Add(a, uint32(z)+8))
	U = T + -1
	if 3 < uint64(U) {
		goto d
	}
	switch base.I32_wrap_i64(U) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto z
	}
	V = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(V) {
		goto A
	}
	W = V
B:
	n = W
i:
	aZ = 0
	a0 = *(*int32)(unsafe.Add(a, _consts[0]))
	D = a0 + j
	*(*int32)(unsafe.Add(a, uint32(D))) = 1
	if n == 0 {
		goto C
	}
	Y = n
D:
	*(*int64)(unsafe.Add(a, uint32(D+aZ)+16)) = Y
	*(*int32)(unsafe.Add(a, uint32(l))) = 1
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = f
	Z = 4645603753121021952
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = f
	aa = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = aa
	*(*float64)(unsafe.Add(a, uint32(b)+1216)) = base.F64_convert_i32_u(j)
	ab = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = ab
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = b9
	Fn232(m, b+1312, b+976, b+960, b+944, b+928)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = d
	ca = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = cb
	Fn742(m, b+1200, b+912, b+896, b+880, b+864)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	cc = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = cd
	Fn1981(m, b+848)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	Fn1983(m, 42, 72808)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bV = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bW
	Fn2092(m, b+1328, b+768, 89560, 1119096)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	az = *(*float64)(unsafe.Add(a, uint32(b)+1376))
	P = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	aA = *(*float64)(unsafe.Add(a, uint32(b)+1328))
	Q = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	if Q != 1 {
		goto E
	}
	if P != 1 {
		goto b
	}
	if base.F64_ne(az, aA) != 0 {
		goto b
	}
j:
	b1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(l5)))
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = b8
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = b6
	Fn330(m, l0, l1, b+720, b+704, b+688, b+672)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	goto c
E:
	u = base.I32_wrap_i64(P)
	v = base.I32_wrap_i64(Q)
	if v&-129 != 67 {
		goto F
	}
	if u&-129 == 67 {
		goto G
	}
F:
	if v != u {
		goto b
	}
	if base.I32_trunc_sat_f64_u(az) == base.I32_trunc_sat_f64_u(aA) {
		goto j
	}
	goto b
G:
	bX = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = b0
	aQ = Fn2075(m, b+752, b+736)
	a = m.M
	if aQ == 0 {
		goto b
	}
	goto j
x:
	aW = Fn1985(m, y, w)
	a = m.M
	j = aW
	goto y
d:
	n = T<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(e)) | -2251799813685248
	goto i
z:
	if base.F64_ge(e, float64(0)) == 0 {
		goto H
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		goto d
	}
H:
	if base.F64_ge(e, float64(2.251799813685248e+15)) == 0 {
		goto k
	}
	if base.F64_lt(e, float64(2.251804108652544e+15)) == 0 {
		goto k
	}
	C = base.I32_trunc_sat_f64_u(base.F64_add(e, float64(-2.251799813685248e+15)))
I:
	n = base.I64_extend_i32_u(C) | -2212217395085312
	goto i
A:
	W = 9221120237041090560
	goto B
k:
	aX = 0
	A = Fn1963(m, aX, 4)
	a = m.M
	aY = *(*int32)(unsafe.Add(a, _consts[0]))
	q = A + aY
	X = base.I64_trunc_sat_f64_u(base.F64_abs(e))
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = X
	*(*int32)(unsafe.Add(a, uint32(q))) = base.F64_lt(e, float64(0))
	if uint64(X) < 4294967296 {
		goto J
	}
	B = 2
K:
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = B
	C = A
	goto I
J:
	B = 1
	goto K
C:
	Y = -2243003720663040
	goto D
q:
	if 9218868437227405311 < base.I64_reinterpret_f64(h)&9223372036854775807 {
		F = 0
		goto L
	}
	aB = float64(4.294967296e+09)
	s = base.F64_copysign(base.F64_sub(h, base.F64_mul(base.F64_trunc(base.F64_mul(h, float64(2.3283064365386963e-10))), aB)), h)
	if base.F64_lt(s, float64(0)) != 0 {
		goto M
	}
	aC = s
N:
	F = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aC))
L:
	G = F
	goto r
M:
	aC = base.F64_add(s, aB)
	goto N
s:
	ao = int64(*(*uint8)(unsafe.Add(a, uint32(c)+3696)))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = ao
	dE = *(*float64)(unsafe.Add(a, uint32(c)+3688))
	*(*float64)(unsafe.Add(a, uint32(b)+1312)) = dE
	cR = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cT
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ao
	Fn143(m, b+3456, l1, b+448, b+432)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	cU = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = cV
	goto w
u:
	if 9218868437227405311 < base.I64_reinterpret_f64(i)&9223372036854775807 {
		I = 0
		goto O
	}
	aD = float64(4.294967296e+09)
	t = base.F64_copysign(base.F64_sub(i, base.F64_mul(base.F64_trunc(base.F64_mul(i, float64(2.3283064365386963e-10))), aD)), i)
	if base.F64_lt(t, float64(0)) != 0 {
		goto P
	}
	aE = t
Q:
	I = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aE))
O:
	J = I
	goto v
P:
	aE = base.F64_add(t, aD)
	goto Q
}
func Fn523(m *base.Module) {
	a := m.M
	var gw, b, bs, bt, aI, T, gx, gy, gz, gA, e, gB, bu, gC, bv, gD int32
	var bw, gE, bx, by, aJ, U, gF, gG, gH, gI, V, gJ, gK, W, bz, bA int32
	var bB, gL, f, F, gM, gN, v, gO, O, aK, bC, aL, gP, gQ, gR, aM int32
	var aN, aO, gS, gT, bD, bE, gU, bF, d, bG, gV, bH, bI, bJ, gW, bK int32
	var bL, bM, gX, bN, bO, bP, gY, bQ, bR, bS, gZ, bT, bU, bV, g0, bW int32
	var bX, bY, g1, bZ, b0, b1, g2, b2, b3, b4, g3, b5, b6, b7, g4, b8 int32
	var b9, g5, ca, cb, aP, X, g6, g7, g8, g9, Y, ha, hb, Z, cc, cd int32
	var ce, c, hc, hd, he, hf, w, hg, P, aQ, cf, aR, hh, hi, hj, aS int32
	var aT, aU, hk, hl, cg, ch, hm, hn, ho, hp, x, hq, Q, R, ci, aV int32
	var hr, hs, ht, aW, aX, aY, hu, hv, cj, ck, aa, B, hw, g, cl, aZ int32
	var hx, hy, hz, hA, hB, hC, hD, hE, hF, hG, hH, hI, hJ, cm, hK, cn int32
	var co, hL, hM, hN, hO, hP, cp, cq, a0, ab, hQ, hR, hS, hT, G, hU int32
	var cr, hV, cs, hW, ct, hX, cu, hY, cv, cw, hZ, cx, cy, a1, ac, h0 int32
	var h1, h2, h3, ad, h4, h5, ae, cz, cA, cB, C, h6, cC, h7, h8, y int32
	var h9, S, a2, cD, a3, ia, ib, ic, a4, a5, a6, id, ie, cE, cF, ig int32
	var ih, ii, ij, ik, il, cG, cH, im, cI, in, io, ip, iq, cJ, cK, a7 int32
	var af, ir, is, it, iu, z, cL, iv, ag, iw, cM, cN, a8, ah, ix, iy int32
	var iz, iA, H, cO, iB, ai, cP, iC, cQ, iD, a9, cR, cS, iE, iF, cT int32
	var cU, iG, cV, iH, ba, cW, cX, iI, cY, iJ, cZ, c0, bb, aj, iK, iL int32
	var iM, iN, I, c1, iO, ak, c2, iP, c3, iQ, bc, c4, c5, iR, iS, c6 int32
	var c7, iT, c8, iU, bd, c9, da, iV, db, iW, dc, dd, be, al, iX, iY int32
	var iZ, i0, J, de, i1, am, df, i2, dg, i3, bf, dh, di, i4, i5, dj int32
	var dk, i6, dl, i7, bg, dm, dn, i8, do, dp, dq, dr, bh, an, i9, ja int32
	var jb, jc, K, ds, jd, ao, dt, je, du, jf, bi, dv, dw, jg, jh, dx int32
	var dy, ji, dz, jj, bj, dA, dB, jk, dC, jl, jm, jn, jo, jp, jq, dD int32
	var dE, dF, bk, ap, jr, js, jt, D, aq, dG, ju, dH, jv, bl, dI, dJ int32
	var jw, jx, dK, dL, jy, dM, jz, bm, dN, dO, jA, dP, dQ, jB, dR, jC int32
	var bn, dS, dT, jD, dU, jE, dV, dW, dX, bo, ar, jF, jG, jH, L, as int32
	var dY, jI, dZ, jJ, bp, d0, d1, jK, jL, d2, d3, jM, d4, jN, bq, d5 int32
	var d6, jO, d7, jP int32
	var jQ, d8, d9, ea, eb, ec, jR, ed, jS, jT, jU, jV, h, i, j, k float64
	var l, n, o, p, q, r, s, t, u float64
	var at, ee, ef, jW, eg, jX, jY, jZ, j0, j1, eh, ei, j2, ej, j3, j4 int64
	var j5, j6, j7, ek, el, j8, em, E, en, eo, ep, j9, ka, br, kb, kc int64
	var kd, ke, kf, kg, kh, ki, kj, kk, kl, km, kn, ko, kp, kq, kr, ks int64
	var eq, er, es, kt, et, ku, kv, kw, kx, ky, kz, kA, kB, kC, N, eu int64
	var ev, ew, ex, ey, kD, kE, kF, kG, ez, eA, eB, kH, kI, kJ, eC, eD int64
	var eE, eF, kK, kL, eG, eH, eI, eJ, eK, au, eL, eM, eN, eO, eP, eQ int64
	var eR, eS, av, eT, eU, kM, kN, kO, eV, eW, eX, eY, eZ, aw, e0, e1 int64
	var e2, e3, e4, e5, e6, e7, ax, e8, e9, kP, kQ, kR, fa, fb, fc, fd int64
	var fe, ay, ff, fg, fh, fi, fj, fk, fl, fm, az, fn, fo, kS, kT, kU int64
	var fp, fq, fr, fs, ft, aA, fu, fv, fw, fx, fy, fz, fA, fB, aB, fC int64
	var aC, kV, fD, fE, fF, fG, kW, kX, kY, A, fH, fI, fJ, fK, fL, kZ int64
	var fM, fN, fO, fP, fQ, fR, fS, fT, fU, fV, aD, fW, fX, fY, fZ, f0 int64
	var f1, f2, f3, aE, f4, f5, f6, f7, f8, f9, ga, gb, aF, gc, gd, k0 int64
	var k1, k2, ge, gf, gg, gh, gi, gj, gk, aG, gl, gm, gn, gp, gq, gr int64
	var gs, gt, aH, gu, gv, k3, k4, k5 int64
	_, _, _, _, _, _, _, _, _ = hn, hG, hH, ii, ij, jm, jn, jp, jq
	gw = m.G0
	b = gw - 1376
	m.G0 = b
	bs = int32(*(*uint8)(unsafe.Add(a, _consts[24])))
	bt = int32(*(*uint16)(unsafe.Add(a, uint32(bs<<1)+uint32(_consts[4]))))
	aI = bs * 12
	T = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[5])))
	gx = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[6])))
	if uint32(gx) <= uint32(T) {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[5]))) = T + bt
	gy = *(*int32)(unsafe.Add(a, _consts[7]))
	gz = 37
	*(*uint8)(unsafe.Add(a, uint32(gy+int32(uint32(T)>>4)))) = uint8(gz)
	e = T
R:
	gB = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(gB+e))) = 0
	bu = 0
	gC = *(*int32)(unsafe.Add(a, _consts[0]))
	bv = gC + e + bu
	*(*int64)(unsafe.Add(a, uint32(bv)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(bv)+16)) = uint8(bu)
	gD = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(gD+e)+4)) = 1
	bw = b + 1360
	gE = 4
	bx = int32(*(*uint8)(unsafe.Add(a, _consts[15])))
	by = int32(*(*uint16)(unsafe.Add(a, uint32(bx<<1)+uint32(_consts[4]))))
	aJ = bx * 12
	U = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[5])))
	gF = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[6])))
	if uint32(gF) <= uint32(U) {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[5]))) = U + by
	gG = *(*int32)(unsafe.Add(a, _consts[7]))
	gH = 7
	*(*uint8)(unsafe.Add(a, uint32(gG+int32(uint32(U)>>4)))) = uint8(gH)
	V = U
T:
	*(*int64)(unsafe.Add(a, uint32(bw)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(bw))) = base.F64_convert_i32_u(V)
	gJ = 0
	gK = *(*int32)(unsafe.Add(a, _consts[0]))
	W = gK + V
	*(*uint16)(unsafe.Add(a, uint32(W)+2)) = uint16(gE)
	*(*uint16)(unsafe.Add(a, uint32(W))) = uint16(gJ)
	*(*int64)(unsafe.Add(a, uint32(W)+4)) = 65536
	bz = V + 16
	bA = 2147483647
	if uint32(bz) < uint32(bA) {
		goto U
	}
	bB = bA
V:
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = bB
	gL = 0
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	jQ = *(*float64)(unsafe.Add(a, uint32(b)+1360))
	F = f + base.I32_trunc_sat_f64_u(jQ)
	at = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(F)+32)) = at
	*(*int64)(unsafe.Add(a, uint32(F)+24)) = at
	*(*int64)(unsafe.Add(a, uint32(F)+40)) = at
	*(*int64)(unsafe.Add(a, uint32(F)+48)) = at
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = 33686018
	gM = 4
	*(*uint16)(unsafe.Add(a, uint32(F))) = uint16(gM)
	gN = m.G0
	v = gN - 32
	m.G0 = v
	gO = *(*int32)(unsafe.Add(a, _consts[0]))
	O = *(*int32)(unsafe.Add(a, uint32(gO)+uint32(_consts[25])))
	aK = Fn2053(m, O, O)
	a = m.M
	bC = O << 3
	if bC == gL {
		goto W
	}
	aL = *(*int32)(unsafe.Add(a, _consts[0]))
	gP = *(*int32)(unsafe.Add(a, uint32(aL+aK)+4))
	base.MemoryCopy(m, aL+gP, aL+69264, bC)
W:
	if O < 1 {
		goto X
	}
	gQ = 0
	gR = *(*int32)(unsafe.Add(a, _consts[0]))
	aM = 69264
	aN = gQ
	aO = gR
Y:
	ee = *(*int64)(unsafe.Add(a, uint32(aO+aM)))
	if ee&-8796093022208 != -1618481116086272 {
		bD = aO
		goto Z
	}
	gS = Fn2062(m, base.I32_wrap_i64(ee))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(v)+16)) = base.F64_convert_i32_u(gS)
	ef = 72
	*(*int64)(unsafe.Add(a, uint32(v)+24)) = ef
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = ef
	jW = *(*int64)(unsafe.Add(a, uint32(v)+16))
	*(*int64)(unsafe.Add(a, uint32(v))) = jW
	Fn2059(m, aK, aN, v)
	a = m.M
	gT = *(*int32)(unsafe.Add(a, _consts[0]))
	bD = gT
Z:
	bE = aN + 1
	if O != bE {
		aM = aM + 8
		aN = bE
		aO = bD
		goto Y
	}
X:
	m.G0 = v + 32
	*(*float64)(unsafe.Add(a, uint32(b)+1264)) = base.F64_convert_i32_u(aK)
	eg = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = eg
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = eg
	jX = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = jX
	jY = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = jY
	jZ = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = jZ
	Fn994(m, b+1344, b+784, 1049960, b+768)
	a = m.M
	gU = m.ExcPending
	if gU != 0 {
		goto a
	}
	bF = 0
	j0 = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, _consts[26])) = j0
	j1 = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, _consts[27])) = j1
	d = *(*int32)(unsafe.Add(a, _consts[28]))
	bG = Fn1963(m, bF, 6)
	a = m.M
	gV = *(*int32)(unsafe.Add(a, _consts[0]))
	bH = bG + gV
	*(*int32)(unsafe.Add(a, uint32(bH)+4)) = bF
	*(*int32)(unsafe.Add(a, uint32(bH))) = d + 23
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = 6
	d8 = base.F64_convert_i32_u(bG)
	*(*float64)(unsafe.Add(a, uint32(b)+1360)) = d8
	bI = 0
	bJ = Fn1963(m, bI, 6)
	a = m.M
	gW = *(*int32)(unsafe.Add(a, _consts[0]))
	bK = bJ + gW
	*(*int32)(unsafe.Add(a, uint32(bK)+4)) = bI
	*(*int32)(unsafe.Add(a, uint32(bK))) = d + 28
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = 6
	d9 = base.F64_convert_i32_u(bJ)
	*(*float64)(unsafe.Add(a, uint32(b)+1344)) = d9
	bL = 0
	bM = Fn1963(m, bL, 6)
	a = m.M
	gX = *(*int32)(unsafe.Add(a, _consts[0]))
	bN = bM + gX
	*(*int32)(unsafe.Add(a, uint32(bN)+4)) = bL
	*(*int32)(unsafe.Add(a, uint32(bN))) = d + 29
	bO = 0
	bP = Fn1963(m, bO, 6)
	a = m.M
	gY = *(*int32)(unsafe.Add(a, _consts[0]))
	bQ = bP + gY
	*(*int32)(unsafe.Add(a, uint32(bQ)+4)) = bO
	*(*int32)(unsafe.Add(a, uint32(bQ))) = d + 30
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = 6
	ea = base.F64_convert_i32_u(bP)
	*(*float64)(unsafe.Add(a, uint32(b)+1328)) = ea
	bR = 0
	bS = Fn1963(m, bR, 6)
	a = m.M
	gZ = *(*int32)(unsafe.Add(a, _consts[0]))
	bT = bS + gZ
	*(*int32)(unsafe.Add(a, uint32(bT)+4)) = bR
	*(*int32)(unsafe.Add(a, uint32(bT))) = d + 31
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = 6
	eb = base.F64_convert_i32_u(bS)
	*(*float64)(unsafe.Add(a, uint32(b)+1312)) = eb
	bU = 0
	bV = Fn1963(m, bU, 6)
	a = m.M
	g0 = *(*int32)(unsafe.Add(a, _consts[0]))
	bW = bV + g0
	*(*int32)(unsafe.Add(a, uint32(bW)+4)) = bU
	*(*int32)(unsafe.Add(a, uint32(bW))) = d + 32
	bX = 0
	bY = Fn1963(m, bX, 6)
	a = m.M
	g1 = *(*int32)(unsafe.Add(a, _consts[0]))
	bZ = bY + g1
	*(*int32)(unsafe.Add(a, uint32(bZ)+4)) = bX
	*(*int32)(unsafe.Add(a, uint32(bZ))) = d + 33
	b0 = 0
	b1 = Fn1963(m, b0, 6)
	a = m.M
	g2 = *(*int32)(unsafe.Add(a, _consts[0]))
	b2 = b1 + g2
	*(*int32)(unsafe.Add(a, uint32(b2)+4)) = b0
	*(*int32)(unsafe.Add(a, uint32(b2))) = d + 34
	b3 = 0
	b4 = Fn1963(m, b3, 6)
	a = m.M
	g3 = *(*int32)(unsafe.Add(a, _consts[0]))
	b5 = b4 + g3
	*(*int32)(unsafe.Add(a, uint32(b5)+4)) = b3
	*(*int32)(unsafe.Add(a, uint32(b5))) = d + 36
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = 6
	ec = base.F64_convert_i32_u(b4)
	*(*float64)(unsafe.Add(a, uint32(b)+1296)) = ec
	b6 = 0
	b7 = Fn1963(m, b6, 6)
	a = m.M
	g4 = *(*int32)(unsafe.Add(a, _consts[0]))
	b8 = b7 + g4
	*(*int32)(unsafe.Add(a, uint32(b8)+4)) = b6
	*(*int32)(unsafe.Add(a, uint32(b8))) = d + 37
	b9 = b + 1280
	g5 = 16
	ca = int32(*(*uint8)(unsafe.Add(a, _consts[29])))
	cb = int32(*(*uint16)(unsafe.Add(a, uint32(ca<<1)+uint32(_consts[4]))))
	aP = ca * 12
	X = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[5])))
	g6 = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[6])))
	if uint32(g6) <= uint32(X) {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[5]))) = X + cb
	g7 = *(*int32)(unsafe.Add(a, _consts[7]))
	g8 = 7
	*(*uint8)(unsafe.Add(a, uint32(g7+int32(uint32(X)>>4)))) = uint8(g8)
	Y = X
ab:
	*(*int64)(unsafe.Add(a, uint32(b9)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(b9))) = base.F64_convert_i32_u(Y)
	ha = 0
	hb = *(*int32)(unsafe.Add(a, _consts[0]))
	Z = hb + Y
	*(*uint16)(unsafe.Add(a, uint32(Z)+2)) = uint16(g5)
	*(*uint16)(unsafe.Add(a, uint32(Z))) = uint16(ha)
	*(*int64)(unsafe.Add(a, uint32(Z)+4)) = 65536
	cc = Y + 16
	cd = 2147483647
	if uint32(cc) < uint32(cd) {
		goto ac
	}
	ce = cd
ad:
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = ce
	jR = *(*float64)(unsafe.Add(a, uint32(b)+1280))
	c = f + base.I32_trunc_sat_f64_u(jR)
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = d9
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = d8
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = base.F64_convert_i32_u(bM)
	*(*float64)(unsafe.Add(a, uint32(c)+48)) = ea
	*(*float64)(unsafe.Add(a, uint32(c)+56)) = eb
	*(*float64)(unsafe.Add(a, uint32(c)+64)) = base.F64_convert_i32_u(bV)
	*(*float64)(unsafe.Add(a, uint32(c)+72)) = base.F64_convert_i32_u(bY)
	*(*float64)(unsafe.Add(a, uint32(c)+80)) = base.F64_convert_i32_u(b1)
	*(*float64)(unsafe.Add(a, uint32(c)+96)) = ec
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 434041037028460038
	*(*float64)(unsafe.Add(a, uint32(c)+104)) = base.F64_convert_i32_u(b7)
	hc = 1542
	*(*uint16)(unsafe.Add(a, uint32(c)+88)) = uint16(hc)
	hd = 10
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(hd)
	he = 0
	hf = m.G0
	w = hf - 32
	m.G0 = w
	hg = *(*int32)(unsafe.Add(a, _consts[0]))
	P = *(*int32)(unsafe.Add(a, uint32(hg)+uint32(_consts[30])))
	aQ = Fn2053(m, P, P)
	a = m.M
	cf = P << 3
	if cf == he {
		goto ae
	}
	aR = *(*int32)(unsafe.Add(a, _consts[0]))
	hh = *(*int32)(unsafe.Add(a, uint32(aR+aQ)+4))
	base.MemoryCopy(m, aR+hh, aR+69848, cf)
ae:
	if P < 1 {
		goto af
	}
	hi = 0
	hj = *(*int32)(unsafe.Add(a, _consts[0]))
	aS = 69848
	aT = hi
	aU = hj
ag:
	eh = *(*int64)(unsafe.Add(a, uint32(aU+aS)))
	if eh&-8796093022208 != -1618481116086272 {
		cg = aU
		goto ah
	}
	hk = Fn2062(m, base.I32_wrap_i64(eh))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(w)+16)) = base.F64_convert_i32_u(hk)
	ei = 72
	*(*int64)(unsafe.Add(a, uint32(w)+24)) = ei
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = ei
	j2 = *(*int64)(unsafe.Add(a, uint32(w)+16))
	*(*int64)(unsafe.Add(a, uint32(w))) = j2
	Fn2059(m, aQ, aT, w)
	a = m.M
	hl = *(*int32)(unsafe.Add(a, _consts[0]))
	cg = hl
ah:
	ch = aT + 1
	if P != ch {
		aS = aS + 8
		aT = ch
		aU = cg
		goto ag
	}
af:
	m.G0 = w + 32
	*(*float64)(unsafe.Add(a, uint32(b)+1248)) = base.F64_convert_i32_u(aQ)
	ej = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = ej
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = ej
	j3 = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = j3
	j4 = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = j4
	j5 = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = j5
	Fn994(m, b+1232, b+752, 1049960, b+736)
	a = m.M
	hm = m.ExcPending
	if hm != 0 {
		goto a
	}
	hn = 8
	*(*int64)(unsafe.Add(a, _consts[31])) = 6
	ho = 0
	*(*int64)(unsafe.Add(a, _consts[32])) = 4679682566268125184
	j6 = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, _consts[33])) = j6
	j7 = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, _consts[34])) = j7
	hp = m.G0
	x = hp - 32
	m.G0 = x
	hq = *(*int32)(unsafe.Add(a, _consts[0]))
	Q = *(*int32)(unsafe.Add(a, uint32(hq)+uint32(_consts[35])))
	R = Fn2053(m, Q, Q)
	a = m.M
	ci = Q << 3
	if ci == ho {
		goto ai
	}
	aV = *(*int32)(unsafe.Add(a, _consts[0]))
	hr = *(*int32)(unsafe.Add(a, uint32(aV+R)+4))
	base.MemoryCopy(m, aV+hr, aV+70024, ci)
ai:
	if Q < 1 {
		goto aj
	}
	hs = 0
	ht = *(*int32)(unsafe.Add(a, _consts[0]))
	aW = 70024
	aX = hs
	aY = ht
ak:
	ek = *(*int64)(unsafe.Add(a, uint32(aY+aW)))
	if ek&-8796093022208 != -1618481116086272 {
		cj = aY
		goto al
	}
	hu = Fn2062(m, base.I32_wrap_i64(ek))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(x)+16)) = base.F64_convert_i32_u(hu)
	el = 72
	*(*int64)(unsafe.Add(a, uint32(x)+24)) = el
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = el
	j8 = *(*int64)(unsafe.Add(a, uint32(x)+16))
	*(*int64)(unsafe.Add(a, uint32(x))) = j8
	Fn2059(m, R, aX, x)
	a = m.M
	hv = *(*int32)(unsafe.Add(a, _consts[0]))
	cj = hv
al:
	ck = aX + 1
	if Q != ck {
		aW = aW + 8
		aX = ck
		aY = cj
		goto ak
	}
aj:
	m.G0 = x + 32
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = 72
	ed = base.F64_convert_i32_u(R)
	*(*float64)(unsafe.Add(a, uint32(b)+1360)) = ed
	aa = f + e
	B = 0
am:
	hw = *(*int32)(unsafe.Add(a, uint32(f+R)))
	if hw <= B {
		goto an
	}
	g = b + 1232
	cl = *(*int32)(unsafe.Add(a, _consts[0]))
	aZ = cl + R
	hx = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if uint32(hx) <= uint32(B) {
		goto ao
	}
	hy = *(*int32)(unsafe.Add(a, uint32(aZ)+8))
	if uint32(B) < uint32(hy) {
		goto ap
	}
ao:
	em = 0
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = em
	*(*int64)(unsafe.Add(a, uint32(g))) = em
b:
	eo = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	if base.I32_wrap_i64(eo) != 0 {
		br = eo
		goto aq
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1216)) = ed
	ep = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = ep
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ep
	j9 = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = j9
	Fn1086(m, b+1232, b+144, B)
	a = m.M
	hA = m.ExcPending
	if hA != 0 {
		goto a
	}
	ka = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	br = ka
aq:
	jS = *(*float64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, _consts[36])) = br
	*(*float64)(unsafe.Add(a, uint32(b)+1344)) = jS
	kb = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, _consts[37])) = kb
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = br
	hB = Fn968(m)
	a = m.M
	hC = m.ExcPending
	if hC != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+1328)) = base.F64_convert_i32_u(hB)
	hD = *(*int32)(unsafe.Add(a, _consts[36]))
	if hD != 1 {
		goto ar
	}
	kc = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = kc
	kd = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = kd
	ke = *(*int64)(unsafe.Add(a, _consts[37]))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ke
	kf = *(*int64)(unsafe.Add(a, _consts[36]))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = kf
	Fn647(m, b+1312, b+96, b+80)
	a = m.M
	hE = m.ExcPending
	if hE != 0 {
		goto a
	}
as:
	hG = 0
	km = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, _consts[38])) = km
	hH = 8
	kn = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, _consts[39])) = kn
	jT = *(*float64)(unsafe.Add(a, _consts[38]))
	*(*float64)(unsafe.Add(a, uint32(aa)+8)) = jT
	ko = *(*int64)(unsafe.Add(a, _consts[39]))
	*(*uint8)(unsafe.Add(a, uint32(aa)+16)) = uint8(ko)
	hI = *(*int32)(unsafe.Add(a, _consts[39]))
	if uint32(hI) < 3 {
		goto c
	}
	hJ = 0
	cm = *(*int32)(unsafe.Add(a, _consts[40]))
	if cm == hJ {
		goto c
	}
	if uint32(e) < uint32(cm) {
		goto at
	}
	hK = *(*int32)(unsafe.Add(a, _consts[41]))
	cn = int32(uint32(e) >> 5)
	co = hK + cn&134217472 + cn&224
	kp = *(*int64)(unsafe.Add(a, uint32(co)))
	kq = *(*int64)(unsafe.Add(a, uint32(co)+16))
	if kp&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(e)>>4)))%64))&(kq^-1) == 0 {
		goto c
	}
at:
	hL = *(*int32)(unsafe.Add(a, _consts[42]))
	hM = 1
	*(*uint8)(unsafe.Add(a, uint32(hL+int32(uint32(e)>>9)))) = uint8(hM)
c:
	hN = Fn968(m)
	a = m.M
	hO = m.ExcPending
	if hO != 0 {
		goto a
	}
	kr = *(*int64)(unsafe.Add(a, _consts[37]))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = kr
	ks = *(*int64)(unsafe.Add(a, _consts[36]))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = ks
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+1328)) = base.F64_convert_i32_u(hN)
	jU = *(*float64)(unsafe.Add(a, uint32(aa)+8))
	hP = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+16)))
	cp = int32(*(*uint8)(unsafe.Add(a, _consts[24])))
	cq = int32(*(*uint16)(unsafe.Add(a, uint32(cp<<1)+uint32(_consts[4]))))
	a0 = cp * 12
	ab = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[5])))
	hQ = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[6])))
	if uint32(hQ) <= uint32(ab) {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[5]))) = ab + cq
	hR = *(*int32)(unsafe.Add(a, _consts[7]))
	hS = 37
	*(*uint8)(unsafe.Add(a, uint32(hR+int32(uint32(ab)>>4)))) = uint8(hS)
	G = ab
av:
	hU = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(hU+G))) = e
	cr = 0
	hV = *(*int32)(unsafe.Add(a, _consts[0]))
	cs = hV + G + cr
	*(*int64)(unsafe.Add(a, uint32(cs)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(cs)+16)) = uint8(cr)
	hW = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(hW+G)+4)) = 1
	ct = f + G
	*(*uint8)(unsafe.Add(a, uint32(ct)+16)) = uint8(hP)
	*(*float64)(unsafe.Add(a, uint32(ct)+8)) = jU
	hX = 0
	cu = Fn1963(m, hX, 6)
	a = m.M
	hY = *(*int32)(unsafe.Add(a, _consts[0]))
	cv = cu + hY
	*(*int32)(unsafe.Add(a, uint32(cv)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(cv))) = d + 40
	cw = b + 1296
	hZ = 4
	cx = int32(*(*uint8)(unsafe.Add(a, _consts[15])))
	cy = int32(*(*uint16)(unsafe.Add(a, uint32(cx<<1)+uint32(_consts[4]))))
	a1 = cx * 12
	ac = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[5])))
	h0 = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[6])))
	if uint32(h0) <= uint32(ac) {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[5]))) = ac + cy
	h1 = *(*int32)(unsafe.Add(a, _consts[7]))
	h2 = 7
	*(*uint8)(unsafe.Add(a, uint32(h1+int32(uint32(ac)>>4)))) = uint8(h2)
	ad = ac
ax:
	*(*int64)(unsafe.Add(a, uint32(cw)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(cw))) = base.F64_convert_i32_u(ad)
	h4 = 0
	h5 = *(*int32)(unsafe.Add(a, _consts[0]))
	ae = h5 + ad
	*(*uint16)(unsafe.Add(a, uint32(ae)+2)) = uint16(hZ)
	*(*uint16)(unsafe.Add(a, uint32(ae))) = uint16(h4)
	*(*int64)(unsafe.Add(a, uint32(ae)+4)) = 65536
	cz = ad + 16
	cA = 2147483647
	if uint32(cz) < uint32(cA) {
		goto ay
	}
	cB = cA
az:
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = cB
	jV = *(*float64)(unsafe.Add(a, uint32(b)+1296))
	C = f + base.I32_trunc_sat_f64_u(jV)
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = 33686022
	eq = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(C)+32)) = eq
	*(*float64)(unsafe.Add(a, uint32(C)+24)) = base.F64_convert_i32_u(cu)
	*(*int64)(unsafe.Add(a, uint32(C)+40)) = 0
	*(*int64)(unsafe.Add(a, uint32(C)+48)) = eq
	h6 = 4
	*(*uint16)(unsafe.Add(a, uint32(C))) = uint16(h6)
	cC = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[43])))
	if cC != 0 {
		goto aA
	}
	h7 = 0
	h8 = m.G0
	y = h8 - 32
	m.G0 = y
	h9 = *(*int32)(unsafe.Add(a, _consts[0]))
	S = *(*int32)(unsafe.Add(a, uint32(h9)+uint32(_consts[44])))
	a2 = Fn2053(m, S, S)
	a = m.M
	cD = S << 3
	if cD == h7 {
		goto aB
	}
	a3 = *(*int32)(unsafe.Add(a, _consts[0]))
	ia = *(*int32)(unsafe.Add(a, uint32(a3+a2)+4))
	base.MemoryCopy(m, a3+ia, a3+70072, cD)
aB:
	if S < 1 {
		goto aC
	}
	ib = 0
	ic = *(*int32)(unsafe.Add(a, _consts[0]))
	a4 = 70072
	a5 = ib
	a6 = ic
aD:
	er = *(*int64)(unsafe.Add(a, uint32(a6+a4)))
	if er&-8796093022208 != -1618481116086272 {
		cE = a6
		goto aE
	}
	id = Fn2062(m, base.I32_wrap_i64(er))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(y)+16)) = base.F64_convert_i32_u(id)
	es = 72
	*(*int64)(unsafe.Add(a, uint32(y)+24)) = es
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = es
	kt = *(*int64)(unsafe.Add(a, uint32(y)+16))
	*(*int64)(unsafe.Add(a, uint32(y))) = kt
	Fn2059(m, a2, a5, y)
	a = m.M
	ie = *(*int32)(unsafe.Add(a, _consts[0]))
	cE = ie
aE:
	cF = a5 + 1
	if S != cF {
		a4 = a4 + 8
		a5 = cF
		a6 = cE
		goto aD
	}
aC:
	m.G0 = y + 32
	*(*float64)(unsafe.Add(a, uint32(b)+1200)) = base.F64_convert_i32_u(a2)
	et = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = et
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = et
	ku = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ku
	kv = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = kv
	kw = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = kw
	Fn994(m, b+1232, b+64, 1050400, b+48)
	a = m.M
	ig = m.ExcPending
	if ig != 0 {
		goto a
	}
aF:
	kx = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = kx
	ky = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ky
	kz = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = kz
	kA = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = kA
	kB = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b))) = kB
	kC = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = kC
	Fn663(m, b+1232, b+32, b+16, b)
	a = m.M
	ih = m.ExcPending
	if ih != 0 {
		goto a
	}
	B = B + 1
	goto am
Q:
	gA = Fn1985(m, bt, 37)
	a = m.M
	e = gA
	goto R
S:
	gI = Fn1985(m, by, 7)
	a = m.M
	V = gI
	goto T
U:
	bB = bz
	goto V
a:
	return
aa:
	g9 = Fn1985(m, cb, 7)
	a = m.M
	Y = g9
	goto ab
ac:
	ce = cc
	goto ad
an:
	ii = 8
	N = 6
	*(*int64)(unsafe.Add(a, _consts[45])) = N
	ij = 0
	*(*int64)(unsafe.Add(a, _consts[46])) = 4679684215535566848
	*(*int64)(unsafe.Add(a, _consts[47])) = N
	*(*int64)(unsafe.Add(a, _consts[48])) = 4679685864803008512
	*(*int64)(unsafe.Add(a, _consts[49])) = N
	*(*int64)(unsafe.Add(a, _consts[50])) = 4679686414558822400
	*(*int64)(unsafe.Add(a, _consts[51])) = N
	*(*int64)(unsafe.Add(a, _consts[52])) = 4679686964314636288
	eu = 4682462681418956800
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = eu
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = N
	ev = 4644477853214179328
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = ev
	ew = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = ew
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = eu
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = ev
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = ew
	Fn662(m, b+1344, b+720, b+704, 132808088)
	a = m.M
	ik = m.ExcPending
	if ik != 0 {
		goto a
	}
	ex = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = ex
	ey = 4644477853214179328
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = ey
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = ey
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = ex
	kD = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = kD
	kE = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = kE
	kF = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = kF
	kG = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = kG
	Fn715(m, b+1232, b+688, b+672, b+656, 0)
	a = m.M
	il = m.ExcPending
	if il != 0 {
		goto a
	}
	cG = 0
	cH = Fn1963(m, cG, 6)
	a = m.M
	im = *(*int32)(unsafe.Add(a, _consts[0]))
	cI = cH + im
	*(*int32)(unsafe.Add(a, uint32(cI)+4)) = cG
	*(*int32)(unsafe.Add(a, uint32(cI))) = d + 48
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = base.F64_convert_i32_u(cH)
	ez = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = ez
	eA = 4679517639523958784
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = eA
	eB = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = eB
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = eA
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = ez
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = eB
	kH = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = kH
	kI = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = kI
	kJ = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = kJ
	Fn1026(m, b+1232, b+640, b+624, b+608)
	a = m.M
	in = m.ExcPending
	if in != 0 {
		goto a
	}
	eC = 4679691912116961280
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = eC
	eD = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = eD
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = eC
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = eD
	Fn515(m, b+1232, b+592)
	a = m.M
	io = m.ExcPending
	if io != 0 {
		goto a
	}
	eE = 4679568766814650368
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = eE
	eF = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = eF
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = eE
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = eF
	Fn516(m, b+1232, b+576)
	a = m.M
	ip = m.ExcPending
	if ip != 0 {
		goto a
	}
	iq = 4
	cJ = int32(*(*uint8)(unsafe.Add(a, _consts[53])))
	cK = int32(*(*uint16)(unsafe.Add(a, uint32(cJ<<1)+uint32(_consts[4]))))
	a7 = cJ * 12
	af = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[5])))
	ir = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[6])))
	if uint32(ir) <= uint32(af) {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[5]))) = af + cK
	is = *(*int32)(unsafe.Add(a, _consts[7]))
	it = 72
	*(*uint8)(unsafe.Add(a, uint32(is+int32(uint32(af)>>4)))) = uint8(it)
	z = af
aH:
	cL = 0
	iv = *(*int32)(unsafe.Add(a, _consts[0]))
	ag = iv + z
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = cL
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = iq
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = z + 16
	*(*int32)(unsafe.Add(a, uint32(ag))) = cL
	iw = 2
	cM = int32(*(*uint8)(unsafe.Add(a, _consts[8])))
	cN = int32(*(*uint16)(unsafe.Add(a, uint32(cM<<1)+uint32(_consts[4]))))
	a8 = cM * 12
	ah = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[5])))
	ix = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[6])))
	if uint32(ix) <= uint32(ah) {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[5]))) = ah + cN
	iy = *(*int32)(unsafe.Add(a, _consts[7]))
	iz = 72
	*(*uint8)(unsafe.Add(a, uint32(iy+int32(uint32(ah)>>4)))) = uint8(iz)
	H = ah
aJ:
	cO = 0
	iB = *(*int32)(unsafe.Add(a, _consts[0]))
	ai = iB + H
	*(*int32)(unsafe.Add(a, uint32(ai)+12)) = cO
	*(*int32)(unsafe.Add(a, uint32(ai)+8)) = iw
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = H + 16
	*(*int32)(unsafe.Add(a, uint32(ai))) = cO
	kK = *(*int64)(unsafe.Add(a, _consts[54]))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = kK
	kL = *(*int64)(unsafe.Add(a, _consts[55]))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = kL
	cP = b + 560
	h = *(*float64)(unsafe.Add(a, uint32(cP)))
	eG = *(*int64)(unsafe.Add(a, uint32(cP)+8))
	eH = eG + -1
	if 3 < uint64(eH) {
		goto d
	}
	switch base.I32_wrap_i64(eH) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto aK
	}
	eI = base.I64_reinterpret_f64(h)
	if 18444492273895866367 < uint64(eI) {
		goto aL
	}
	eJ = eI
aM:
	au = eJ
q:
	iE = 0
	iF = *(*int32)(unsafe.Add(a, _consts[0]))
	cT = iF + H
	*(*int32)(unsafe.Add(a, uint32(cT))) = 1
	if au == 0 {
		goto aN
	}
	eL = au
aO:
	*(*int64)(unsafe.Add(a, uint32(cT+iE)+16)) = eL
	eM = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = eM
	eN = 4679500047337914368
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = eN
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = eN
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = eM
	cU = b + 544
	i = *(*float64)(unsafe.Add(a, uint32(cU)))
	eO = *(*int64)(unsafe.Add(a, uint32(cU)+8))
	eP = eO + -1
	if 3 < uint64(eP) {
		goto e
	}
	switch base.I32_wrap_i64(eP) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto aP
	}
	eQ = base.I64_reinterpret_f64(i)
	if 18444492273895866367 < uint64(eQ) {
		goto aQ
	}
	eR = eQ
aR:
	av = eR
r:
	iI = *(*int32)(unsafe.Add(a, _consts[0]))
	cY = iI + H
	*(*int32)(unsafe.Add(a, uint32(cY))) = 2
	if av == 0 {
		goto aS
	}
	eT = av
aT:
	*(*int64)(unsafe.Add(a, uint32(cY+8)+16)) = eT
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = base.F64_convert_i32_u(H)
	eU = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = eU
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = eU
	kM = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = kM
	Fn2059(m, z, 0, b+528)
	a = m.M
	iJ = 2
	cZ = int32(*(*uint8)(unsafe.Add(a, _consts[8])))
	c0 = int32(*(*uint16)(unsafe.Add(a, uint32(cZ<<1)+uint32(_consts[4]))))
	bb = cZ * 12
	aj = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[5])))
	iK = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[6])))
	if uint32(iK) <= uint32(aj) {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[5]))) = aj + c0
	iL = *(*int32)(unsafe.Add(a, _consts[7]))
	iM = 72
	*(*uint8)(unsafe.Add(a, uint32(iL+int32(uint32(aj)>>4)))) = uint8(iM)
	I = aj
aV:
	c1 = 0
	iO = *(*int32)(unsafe.Add(a, _consts[0]))
	ak = iO + I
	*(*int32)(unsafe.Add(a, uint32(ak)+12)) = c1
	*(*int32)(unsafe.Add(a, uint32(ak)+8)) = iJ
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = I + 16
	*(*int32)(unsafe.Add(a, uint32(ak))) = c1
	kN = *(*int64)(unsafe.Add(a, _consts[56]))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = kN
	kO = *(*int64)(unsafe.Add(a, _consts[57]))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = kO
	c2 = b + 512
	j = *(*float64)(unsafe.Add(a, uint32(c2)))
	eV = *(*int64)(unsafe.Add(a, uint32(c2)+8))
	eW = eV + -1
	if 3 < uint64(eW) {
		goto f
	}
	switch base.I32_wrap_i64(eW) {
	default:
	case 1, 2:
		goto f
	case 3:
		goto aW
	}
	eX = base.I64_reinterpret_f64(j)
	if 18444492273895866367 < uint64(eX) {
		goto aX
	}
	eY = eX
aY:
	aw = eY
s:
	iR = 0
	iS = *(*int32)(unsafe.Add(a, _consts[0]))
	c6 = iS + I
	*(*int32)(unsafe.Add(a, uint32(c6))) = 1
	if aw == 0 {
		goto aZ
	}
	e0 = aw
a0:
	*(*int64)(unsafe.Add(a, uint32(c6+iR)+16)) = e0
	e1 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = e1
	e2 = 4679573164861161472
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = e2
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = e2
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = e1
	c7 = b + 496
	k = *(*float64)(unsafe.Add(a, uint32(c7)))
	e3 = *(*int64)(unsafe.Add(a, uint32(c7)+8))
	e4 = e3 + -1
	if 3 < uint64(e4) {
		goto g
	}
	switch base.I32_wrap_i64(e4) {
	default:
	case 1, 2:
		goto g
	case 3:
		goto a1
	}
	e5 = base.I64_reinterpret_f64(k)
	if 18444492273895866367 < uint64(e5) {
		goto a2
	}
	e6 = e5
a3:
	ax = e6
t:
	iV = *(*int32)(unsafe.Add(a, _consts[0]))
	db = iV + I
	*(*int32)(unsafe.Add(a, uint32(db))) = 2
	if ax == 0 {
		goto a4
	}
	e8 = ax
a5:
	*(*int64)(unsafe.Add(a, uint32(db+8)+16)) = e8
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = base.F64_convert_i32_u(I)
	e9 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = e9
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = e9
	kP = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = kP
	Fn2059(m, z, 1, b+480)
	a = m.M
	iW = 2
	dc = int32(*(*uint8)(unsafe.Add(a, _consts[8])))
	dd = int32(*(*uint16)(unsafe.Add(a, uint32(dc<<1)+uint32(_consts[4]))))
	be = dc * 12
	al = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[5])))
	iX = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[6])))
	if uint32(iX) <= uint32(al) {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[5]))) = al + dd
	iY = *(*int32)(unsafe.Add(a, _consts[7]))
	iZ = 72
	*(*uint8)(unsafe.Add(a, uint32(iY+int32(uint32(al)>>4)))) = uint8(iZ)
	J = al
a7:
	de = 0
	i1 = *(*int32)(unsafe.Add(a, _consts[0]))
	am = i1 + J
	*(*int32)(unsafe.Add(a, uint32(am)+12)) = de
	*(*int32)(unsafe.Add(a, uint32(am)+8)) = iW
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = J + 16
	*(*int32)(unsafe.Add(a, uint32(am))) = de
	kQ = *(*int64)(unsafe.Add(a, _consts[58]))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = kQ
	kR = *(*int64)(unsafe.Add(a, _consts[59]))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = kR
	df = b + 464
	l = *(*float64)(unsafe.Add(a, uint32(df)))
	fa = *(*int64)(unsafe.Add(a, uint32(df)+8))
	fb = fa + -1
	if 3 < uint64(fb) {
		goto h
	}
	switch base.I32_wrap_i64(fb) {
	default:
	case 1, 2:
		goto h
	case 3:
		goto a8
	}
	fc = base.I64_reinterpret_f64(l)
	if 18444492273895866367 < uint64(fc) {
		goto a9
	}
	fd = fc
ba:
	ay = fd
u:
	i4 = 0
	i5 = *(*int32)(unsafe.Add(a, _consts[0]))
	dj = i5 + J
	*(*int32)(unsafe.Add(a, uint32(dj))) = 1
	if ay == 0 {
		goto bb
	}
	ff = ay
bc:
	*(*int64)(unsafe.Add(a, uint32(dj+i4)+16)) = ff
	fg = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = fg
	fh = 4679576463396044800
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = fh
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = fh
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = fg
	dk = b + 448
	n = *(*float64)(unsafe.Add(a, uint32(dk)))
	fi = *(*int64)(unsafe.Add(a, uint32(dk)+8))
	fj = fi + -1
	if 3 < uint64(fj) {
		goto i
	}
	switch base.I32_wrap_i64(fj) {
	default:
	case 1, 2:
		goto i
	case 3:
		goto bd
	}
	fk = base.I64_reinterpret_f64(n)
	if 18444492273895866367 < uint64(fk) {
		goto be
	}
	fl = fk
bf:
	az = fl
v:
	i8 = *(*int32)(unsafe.Add(a, _consts[0]))
	do = i8 + J
	*(*int32)(unsafe.Add(a, uint32(do))) = 2
	if az == 0 {
		goto bg
	}
	fn = az
bh:
	*(*int64)(unsafe.Add(a, uint32(do+8)+16)) = fn
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = base.F64_convert_i32_u(J)
	fo = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = fo
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = fo
	kS = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = kS
	dp = 2
	Fn2059(m, z, dp, b+432)
	a = m.M
	dq = int32(*(*uint8)(unsafe.Add(a, _consts[8])))
	dr = int32(*(*uint16)(unsafe.Add(a, uint32(dq<<1)+uint32(_consts[4]))))
	bh = dq * 12
	an = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[5])))
	i9 = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[6])))
	if uint32(i9) <= uint32(an) {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[5]))) = an + dr
	ja = *(*int32)(unsafe.Add(a, _consts[7]))
	jb = 72
	*(*uint8)(unsafe.Add(a, uint32(ja+int32(uint32(an)>>4)))) = uint8(jb)
	K = an
bj:
	ds = 0
	jd = *(*int32)(unsafe.Add(a, _consts[0]))
	ao = jd + K
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = ds
	*(*int32)(unsafe.Add(a, uint32(ao)+8)) = dp
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = K + 16
	*(*int32)(unsafe.Add(a, uint32(ao))) = ds
	kT = *(*int64)(unsafe.Add(a, _consts[60]))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = kT
	kU = *(*int64)(unsafe.Add(a, _consts[61]))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = kU
	dt = b + 416
	o = *(*float64)(unsafe.Add(a, uint32(dt)))
	fp = *(*int64)(unsafe.Add(a, uint32(dt)+8))
	fq = fp + -1
	if 3 < uint64(fq) {
		goto j
	}
	switch base.I32_wrap_i64(fq) {
	default:
	case 1, 2:
		goto j
	case 3:
		goto bk
	}
	fr = base.I64_reinterpret_f64(o)
	if 18444492273895866367 < uint64(fr) {
		goto bl
	}
	fs = fr
bm:
	aA = fs
w:
	jg = 0
	jh = *(*int32)(unsafe.Add(a, _consts[0]))
	dx = jh + K
	*(*int32)(unsafe.Add(a, uint32(dx))) = 1
	if aA == 0 {
		goto bn
	}
	fu = aA
bo:
	*(*int64)(unsafe.Add(a, uint32(dx+jg)+16)) = fu
	fv = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = fv
	fw = 4679577562907672576
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = fw
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = fw
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = fv
	dy = b + 400
	p = *(*float64)(unsafe.Add(a, uint32(dy)))
	fx = *(*int64)(unsafe.Add(a, uint32(dy)+8))
	fy = fx + -1
	if 3 < uint64(fy) {
		goto k
	}
	switch base.I32_wrap_i64(fy) {
	default:
	case 1, 2:
		goto k
	case 3:
		goto bp
	}
	fz = base.I64_reinterpret_f64(p)
	if 18444492273895866367 < uint64(fz) {
		goto bq
	}
	fA = fz
br:
	aB = fA
x:
	jk = *(*int32)(unsafe.Add(a, _consts[0]))
	dC = jk + K
	*(*int32)(unsafe.Add(a, uint32(dC))) = 2
	if aB == 0 {
		goto bs
	}
	fC = aB
bt:
	*(*int64)(unsafe.Add(a, uint32(dC+8)+16)) = fC
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = base.F64_convert_i32_u(K)
	aC = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aC
	kV = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = kV
	Fn2059(m, z, 3, b+384)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1360)) = base.F64_convert_i32_u(z)
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = aC
	fD = 4678802407210090496
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = fD
	fE = 6
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = fE
	fF = 0
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = fF
	fG = 7
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = fG
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = fD
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = fE
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = fF
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = fG
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aC
	kW = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = kW
	Fn744(m, b+1232, b+368, b+352, b+336)
	a = m.M
	jl = m.ExcPending
	if jl != 0 {
		goto a
	}
	jm = 8
	kX = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, _consts[62])) = kX
	jn = 0
	kY = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, _consts[63])) = kY
	A = 0
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = A
	fH = *(*int64)(unsafe.Add(a, _consts[52]))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = fH
	fI = *(*int64)(unsafe.Add(a, _consts[51]))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = fI
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = A
	fJ = 1
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = fJ
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = A
	fK = 2
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = fK
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = fH
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = fI
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = fJ
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = fK
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = A
	Fn1298(m, b+1232, b+320, b+304, b+288, b+272)
	a = m.M
	jo = m.ExcPending
	if jo != 0 {
		goto a
	}
	jp = 8
	fL = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, _consts[64])) = fL
	jq = 0
	kZ = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, _consts[65])) = kZ
	fM = 1
	*(*int64)(unsafe.Add(a, _consts[66])) = fM
	fN = -4616189618054758400
	*(*int64)(unsafe.Add(a, _consts[67])) = fN
	*(*int64)(unsafe.Add(a, _consts[68])) = fM
	*(*int64)(unsafe.Add(a, _consts[69])) = fN
	*(*uint32)(unsafe.Add(a, _consts[70])) = uint32(fL)
	dD = 72
	dE = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
	dF = int32(*(*uint16)(unsafe.Add(a, uint32(dE<<1)+uint32(_consts[4]))))
	bk = dE * 12
	ap = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[5])))
	jr = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[6])))
	if uint32(jr) <= uint32(ap) {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[5]))) = ap + dF
	js = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*uint8)(unsafe.Add(a, uint32(js+int32(uint32(ap)>>4)))) = uint8(dD)
	D = ap
bv:
	aq = f + D
	fO = 3
	*(*int64)(unsafe.Add(a, uint32(aq)+8)) = fO
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = D + 16
	*(*int32)(unsafe.Add(a, uint32(aq))) = 0
	fP = 4679581960954183680
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = fP
	fQ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = fQ
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = fQ
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = fP
	dG = b + 256
	q = *(*float64)(unsafe.Add(a, uint32(dG)))
	fR = *(*int64)(unsafe.Add(a, uint32(dG)+8))
	fS = fR + -1
	if uint64(fO) < uint64(fS) {
		goto l
	}
	switch base.I32_wrap_i64(fS) {
	default:
	case 1, 2:
		goto l
	case 3:
		goto bw
	}
	fT = base.I64_reinterpret_f64(q)
	if 18444492273895866367 < uint64(fT) {
		goto bx
	}
	fU = fT
by:
	aD = fU
y:
	jw = 0
	jx = *(*int32)(unsafe.Add(a, _consts[0]))
	dK = jx + D
	*(*int32)(unsafe.Add(a, uint32(dK))) = 1
	if aD == 0 {
		goto bz
	}
	fW = aD
bA:
	*(*int64)(unsafe.Add(a, uint32(dK+jw)+16)) = fW
	fX = 195
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = fX
	fY = 4679562169744883712
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = fY
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = fY
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = fX
	dL = b + 240
	r = *(*float64)(unsafe.Add(a, uint32(dL)))
	fZ = *(*int64)(unsafe.Add(a, uint32(dL)+8))
	f0 = fZ + -1
	if 3 < uint64(f0) {
		goto m
	}
	switch base.I32_wrap_i64(f0) {
	default:
	case 1, 2:
		goto m
	case 3:
		goto bB
	}
	f1 = base.I64_reinterpret_f64(r)
	if 18444492273895866367 < uint64(f1) {
		goto bC
	}
	f2 = f1
bD:
	aE = f2
z:
	jA = *(*int32)(unsafe.Add(a, _consts[0]))
	dP = jA + D
	*(*int32)(unsafe.Add(a, uint32(dP))) = 2
	if aE == 0 {
		goto bE
	}
	f4 = aE
bF:
	*(*int64)(unsafe.Add(a, uint32(dP+8)+16)) = f4
	f5 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = f5
	f6 = 4679582510709997568
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = f6
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = f6
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = f5
	dQ = b + 224
	s = *(*float64)(unsafe.Add(a, uint32(dQ)))
	f7 = *(*int64)(unsafe.Add(a, uint32(dQ)+8))
	f8 = f7 + -1
	if 3 < uint64(f8) {
		goto n
	}
	switch base.I32_wrap_i64(f8) {
	default:
	case 1, 2:
		goto n
	case 3:
		goto bG
	}
	f9 = base.I64_reinterpret_f64(s)
	if 18444492273895866367 < uint64(f9) {
		goto bH
	}
	ga = f9
bI:
	aF = ga
A:
	jD = *(*int32)(unsafe.Add(a, _consts[0]))
	dU = jD + D
	*(*int32)(unsafe.Add(a, uint32(dU))) = 3
	if aF == 0 {
		goto bJ
	}
	gc = aF
bK:
	*(*int64)(unsafe.Add(a, uint32(dU+16)+16)) = gc
	*(*int32)(unsafe.Add(a, uint32(aq))) = 3
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = base.F64_convert_i32_u(D)
	gd = 72
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = gd
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = gd
	k0 = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = k0
	Fn517(m, b+1232, b+208)
	a = m.M
	jE = m.ExcPending
	if jE != 0 {
		goto a
	}
	k1 = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, _consts[71])) = k1
	k2 = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, _consts[72])) = k2
	dV = 72
	dW = int32(*(*uint8)(unsafe.Add(a, _consts[8])))
	dX = int32(*(*uint16)(unsafe.Add(a, uint32(dW<<1)+uint32(_consts[4]))))
	bo = dW * 12
	ar = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[5])))
	jF = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[6])))
	if uint32(jF) <= uint32(ar) {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[5]))) = ar + dX
	jG = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*uint8)(unsafe.Add(a, uint32(jG+int32(uint32(ar)>>4)))) = uint8(dV)
	L = ar
bM:
	as = f + L
	*(*int64)(unsafe.Add(a, uint32(as)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = L + 16
	*(*int32)(unsafe.Add(a, uint32(as))) = 0
	ge = 4679581960954183680
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = ge
	gf = 195
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = gf
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = gf
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ge
	dY = b + 192
	t = *(*float64)(unsafe.Add(a, uint32(dY)))
	gg = *(*int64)(unsafe.Add(a, uint32(dY)+8))
	gh = gg + -1
	if 3 < uint64(gh) {
		goto o
	}
	switch base.I32_wrap_i64(gh) {
	default:
	case 1, 2:
		goto o
	case 3:
		goto bN
	}
	gi = base.I64_reinterpret_f64(t)
	if 18444492273895866367 < uint64(gi) {
		goto bO
	}
	gj = gi
bP:
	aG = gj
B:
	jK = 0
	jL = *(*int32)(unsafe.Add(a, _consts[0]))
	d2 = jL + L
	*(*int32)(unsafe.Add(a, uint32(d2))) = 1
	if aG == 0 {
		goto bQ
	}
	gl = aG
bR:
	*(*int64)(unsafe.Add(a, uint32(d2+jK)+16)) = gl
	gm = 195
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = gm
	gn = 4679584159977439232
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = gn
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = gn
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = gm
	d3 = b + 176
	u = *(*float64)(unsafe.Add(a, uint32(d3)))
	gp = *(*int64)(unsafe.Add(a, uint32(d3)+8))
	gq = gp + -1
	if 3 < uint64(gq) {
		goto p
	}
	switch base.I32_wrap_i64(gq) {
	default:
	case 1, 2:
		goto p
	case 3:
		goto bS
	}
	gr = base.I64_reinterpret_f64(u)
	if 18444492273895866367 < uint64(gr) {
		goto bT
	}
	gs = gr
bU:
	aH = gs
C:
	jO = *(*int32)(unsafe.Add(a, _consts[0]))
	d7 = jO + L
	*(*int32)(unsafe.Add(a, uint32(d7))) = 2
	if aH == 0 {
		goto bV
	}
	gu = aH
bW:
	*(*int64)(unsafe.Add(a, uint32(d7+8)+16)) = gu
	*(*int32)(unsafe.Add(a, uint32(as))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_u(L)
	gv = 72
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = gv
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = gv
	k3 = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = k3
	Fn517(m, b+1232, b+160)
	a = m.M
	jP = m.ExcPending
	if jP != 0 {
		goto a
	}
	k4 = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, _consts[73])) = k4
	k5 = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, _consts[74])) = k5
	m.G0 = b + 1376
	return
ap:
	hz = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	E = *(*int64)(unsafe.Add(a, uint32(cl+hz+B<<3)))
	if E == 0 {
		en = 0
		*(*int64)(unsafe.Add(a, uint32(g)+8)) = en
		*(*int64)(unsafe.Add(a, uint32(g))) = en
		goto b
	}
	if !(18444492273895866367 < uint64(E)) {
		*(*int64)(unsafe.Add(a, uint32(g)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(g))) = E
		goto b
	}
	if E&4398046511104 != 0 {
		Fn1964(m, g, E)
		a = m.M
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = int64(uint64(E)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(g))) = base.F64_convert_i32_u(base.I32_wrap_i64(E))
	goto b
ar:
	kg = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = kg
	kh = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = kh
	ki = *(*int64)(unsafe.Add(a, _consts[37]))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ki
	kj = *(*int64)(unsafe.Add(a, _consts[36]))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = kj
	Fn647(m, b+1232, b+128, b+112)
	a = m.M
	hF = m.ExcPending
	if hF != 0 {
		goto a
	}
	kk = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = kk
	kl = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = kl
	goto as
au:
	hT = Fn1985(m, cq, 37)
	a = m.M
	G = hT
	goto av
aw:
	h3 = Fn1985(m, cy, 7)
	a = m.M
	ad = h3
	goto ax
ay:
	cB = cz
	goto az
aA:
	*(*uint16)(unsafe.Add(a, uint32(C)+6)) = uint16(cC)
	goto aF
aG:
	iu = Fn1985(m, cK, 72)
	a = m.M
	z = iu
	goto aH
aI:
	iA = Fn1985(m, cN, 72)
	a = m.M
	H = iA
	goto aJ
d:
	au = eG<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(h)) | -2251799813685248
	goto q
aK:
	if base.F64_ge(h, float64(0)) == 0 {
		goto bX
	}
	if base.F64_lt(h, float64(4.294967296e+09)) != 0 {
		goto d
	}
bX:
	if base.F64_ge(h, float64(2.251799813685248e+15)) == 0 {
		goto D
	}
	if base.F64_lt(h, float64(2.251804108652544e+15)) == 0 {
		goto D
	}
	cS = base.I32_trunc_sat_f64_u(base.F64_add(h, float64(-2.251799813685248e+15)))
bY:
	au = base.I64_extend_i32_u(cS) | -2212217395085312
	goto q
aL:
	eJ = 9221120237041090560
	goto aM
D:
	iC = 0
	cQ = Fn1963(m, iC, 4)
	a = m.M
	iD = *(*int32)(unsafe.Add(a, _consts[0]))
	a9 = cQ + iD
	eK = base.I64_trunc_sat_f64_u(base.F64_abs(h))
	*(*int64)(unsafe.Add(a, uint32(a9)+8)) = eK
	*(*int32)(unsafe.Add(a, uint32(a9))) = base.F64_lt(h, float64(0))
	if uint64(eK) < 4294967296 {
		goto bZ
	}
	cR = 2
b0:
	*(*int32)(unsafe.Add(a, uint32(a9)+4)) = cR
	cS = cQ
	goto bY
bZ:
	cR = 1
	goto b0
aN:
	eL = -2243003720663040
	goto aO
e:
	av = eO<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(i)) | -2251799813685248
	goto r
aP:
	if base.F64_ge(i, float64(0)) == 0 {
		goto b1
	}
	if base.F64_lt(i, float64(4.294967296e+09)) != 0 {
		goto e
	}
b1:
	if base.F64_ge(i, float64(2.251799813685248e+15)) == 0 {
		goto E
	}
	if base.F64_lt(i, float64(2.251804108652544e+15)) == 0 {
		goto E
	}
	cX = base.I32_trunc_sat_f64_u(base.F64_add(i, float64(-2.251799813685248e+15)))
b2:
	av = base.I64_extend_i32_u(cX) | -2212217395085312
	goto r
aQ:
	eR = 9221120237041090560
	goto aR
E:
	iG = 0
	cV = Fn1963(m, iG, 4)
	a = m.M
	iH = *(*int32)(unsafe.Add(a, _consts[0]))
	ba = cV + iH
	eS = base.I64_trunc_sat_f64_u(base.F64_abs(i))
	*(*int64)(unsafe.Add(a, uint32(ba)+8)) = eS
	*(*int32)(unsafe.Add(a, uint32(ba))) = base.F64_lt(i, float64(0))
	if uint64(eS) < 4294967296 {
		goto b3
	}
	cW = 2
b4:
	*(*int32)(unsafe.Add(a, uint32(ba)+4)) = cW
	cX = cV
	goto b2
b3:
	cW = 1
	goto b4
aS:
	eT = -2243003720663040
	goto aT
aU:
	iN = Fn1985(m, c0, 72)
	a = m.M
	I = iN
	goto aV
f:
	aw = eV<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(j)) | -2251799813685248
	goto s
aW:
	if base.F64_ge(j, float64(0)) == 0 {
		goto b5
	}
	if base.F64_lt(j, float64(4.294967296e+09)) != 0 {
		goto f
	}
b5:
	if base.F64_ge(j, float64(2.251799813685248e+15)) == 0 {
		goto F
	}
	if base.F64_lt(j, float64(2.251804108652544e+15)) == 0 {
		goto F
	}
	c5 = base.I32_trunc_sat_f64_u(base.F64_add(j, float64(-2.251799813685248e+15)))
b6:
	aw = base.I64_extend_i32_u(c5) | -2212217395085312
	goto s
aX:
	eY = 9221120237041090560
	goto aY
F:
	iP = 0
	c3 = Fn1963(m, iP, 4)
	a = m.M
	iQ = *(*int32)(unsafe.Add(a, _consts[0]))
	bc = c3 + iQ
	eZ = base.I64_trunc_sat_f64_u(base.F64_abs(j))
	*(*int64)(unsafe.Add(a, uint32(bc)+8)) = eZ
	*(*int32)(unsafe.Add(a, uint32(bc))) = base.F64_lt(j, float64(0))
	if uint64(eZ) < 4294967296 {
		goto b7
	}
	c4 = 2
b8:
	*(*int32)(unsafe.Add(a, uint32(bc)+4)) = c4
	c5 = c3
	goto b6
b7:
	c4 = 1
	goto b8
aZ:
	e0 = -2243003720663040
	goto a0
g:
	ax = e3<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(k)) | -2251799813685248
	goto t
a1:
	if base.F64_ge(k, float64(0)) == 0 {
		goto b9
	}
	if base.F64_lt(k, float64(4.294967296e+09)) != 0 {
		goto g
	}
b9:
	if base.F64_ge(k, float64(2.251799813685248e+15)) == 0 {
		goto G
	}
	if base.F64_lt(k, float64(2.251804108652544e+15)) == 0 {
		goto G
	}
	da = base.I32_trunc_sat_f64_u(base.F64_add(k, float64(-2.251799813685248e+15)))
ca:
	ax = base.I64_extend_i32_u(da) | -2212217395085312
	goto t
a2:
	e6 = 9221120237041090560
	goto a3
G:
	iT = 0
	c8 = Fn1963(m, iT, 4)
	a = m.M
	iU = *(*int32)(unsafe.Add(a, _consts[0]))
	bd = c8 + iU
	e7 = base.I64_trunc_sat_f64_u(base.F64_abs(k))
	*(*int64)(unsafe.Add(a, uint32(bd)+8)) = e7
	*(*int32)(unsafe.Add(a, uint32(bd))) = base.F64_lt(k, float64(0))
	if uint64(e7) < 4294967296 {
		goto cb
	}
	c9 = 2
cc:
	*(*int32)(unsafe.Add(a, uint32(bd)+4)) = c9
	da = c8
	goto ca
cb:
	c9 = 1
	goto cc
a4:
	e8 = -2243003720663040
	goto a5
a6:
	i0 = Fn1985(m, dd, 72)
	a = m.M
	J = i0
	goto a7
h:
	ay = fa<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(l)) | -2251799813685248
	goto u
a8:
	if base.F64_ge(l, float64(0)) == 0 {
		goto cd
	}
	if base.F64_lt(l, float64(4.294967296e+09)) != 0 {
		goto h
	}
cd:
	if base.F64_ge(l, float64(2.251799813685248e+15)) == 0 {
		goto H
	}
	if base.F64_lt(l, float64(2.251804108652544e+15)) == 0 {
		goto H
	}
	di = base.I32_trunc_sat_f64_u(base.F64_add(l, float64(-2.251799813685248e+15)))
ce:
	ay = base.I64_extend_i32_u(di) | -2212217395085312
	goto u
a9:
	fd = 9221120237041090560
	goto ba
H:
	i2 = 0
	dg = Fn1963(m, i2, 4)
	a = m.M
	i3 = *(*int32)(unsafe.Add(a, _consts[0]))
	bf = dg + i3
	fe = base.I64_trunc_sat_f64_u(base.F64_abs(l))
	*(*int64)(unsafe.Add(a, uint32(bf)+8)) = fe
	*(*int32)(unsafe.Add(a, uint32(bf))) = base.F64_lt(l, float64(0))
	if uint64(fe) < 4294967296 {
		goto cf
	}
	dh = 2
cg:
	*(*int32)(unsafe.Add(a, uint32(bf)+4)) = dh
	di = dg
	goto ce
cf:
	dh = 1
	goto cg
bb:
	ff = -2243003720663040
	goto bc
i:
	az = fi<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(n)) | -2251799813685248
	goto v
bd:
	if base.F64_ge(n, float64(0)) == 0 {
		goto ch
	}
	if base.F64_lt(n, float64(4.294967296e+09)) != 0 {
		goto i
	}
ch:
	if base.F64_ge(n, float64(2.251799813685248e+15)) == 0 {
		goto I
	}
	if base.F64_lt(n, float64(2.251804108652544e+15)) == 0 {
		goto I
	}
	dn = base.I32_trunc_sat_f64_u(base.F64_add(n, float64(-2.251799813685248e+15)))
ci:
	az = base.I64_extend_i32_u(dn) | -2212217395085312
	goto v
be:
	fl = 9221120237041090560
	goto bf
I:
	i6 = 0
	dl = Fn1963(m, i6, 4)
	a = m.M
	i7 = *(*int32)(unsafe.Add(a, _consts[0]))
	bg = dl + i7
	fm = base.I64_trunc_sat_f64_u(base.F64_abs(n))
	*(*int64)(unsafe.Add(a, uint32(bg)+8)) = fm
	*(*int32)(unsafe.Add(a, uint32(bg))) = base.F64_lt(n, float64(0))
	if uint64(fm) < 4294967296 {
		goto cj
	}
	dm = 2
ck:
	*(*int32)(unsafe.Add(a, uint32(bg)+4)) = dm
	dn = dl
	goto ci
cj:
	dm = 1
	goto ck
bg:
	fn = -2243003720663040
	goto bh
bi:
	jc = Fn1985(m, dr, 72)
	a = m.M
	K = jc
	goto bj
j:
	aA = fp<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(o)) | -2251799813685248
	goto w
bk:
	if base.F64_ge(o, float64(0)) == 0 {
		goto cl
	}
	if base.F64_lt(o, float64(4.294967296e+09)) != 0 {
		goto j
	}
cl:
	if base.F64_ge(o, float64(2.251799813685248e+15)) == 0 {
		goto J
	}
	if base.F64_lt(o, float64(2.251804108652544e+15)) == 0 {
		goto J
	}
	dw = base.I32_trunc_sat_f64_u(base.F64_add(o, float64(-2.251799813685248e+15)))
cm:
	aA = base.I64_extend_i32_u(dw) | -2212217395085312
	goto w
bl:
	fs = 9221120237041090560
	goto bm
J:
	je = 0
	du = Fn1963(m, je, 4)
	a = m.M
	jf = *(*int32)(unsafe.Add(a, _consts[0]))
	bi = du + jf
	ft = base.I64_trunc_sat_f64_u(base.F64_abs(o))
	*(*int64)(unsafe.Add(a, uint32(bi)+8)) = ft
	*(*int32)(unsafe.Add(a, uint32(bi))) = base.F64_lt(o, float64(0))
	if uint64(ft) < 4294967296 {
		goto cn
	}
	dv = 2
co:
	*(*int32)(unsafe.Add(a, uint32(bi)+4)) = dv
	dw = du
	goto cm
cn:
	dv = 1
	goto co
bn:
	fu = -2243003720663040
	goto bo
k:
	aB = fx<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(p)) | -2251799813685248
	goto x
bp:
	if base.F64_ge(p, float64(0)) == 0 {
		goto cp
	}
	if base.F64_lt(p, float64(4.294967296e+09)) != 0 {
		goto k
	}
cp:
	if base.F64_ge(p, float64(2.251799813685248e+15)) == 0 {
		goto K
	}
	if base.F64_lt(p, float64(2.251804108652544e+15)) == 0 {
		goto K
	}
	dB = base.I32_trunc_sat_f64_u(base.F64_add(p, float64(-2.251799813685248e+15)))
cq:
	aB = base.I64_extend_i32_u(dB) | -2212217395085312
	goto x
bq:
	fA = 9221120237041090560
	goto br
K:
	ji = 0
	dz = Fn1963(m, ji, 4)
	a = m.M
	jj = *(*int32)(unsafe.Add(a, _consts[0]))
	bj = dz + jj
	fB = base.I64_trunc_sat_f64_u(base.F64_abs(p))
	*(*int64)(unsafe.Add(a, uint32(bj)+8)) = fB
	*(*int32)(unsafe.Add(a, uint32(bj))) = base.F64_lt(p, float64(0))
	if uint64(fB) < 4294967296 {
		goto cr
	}
	dA = 2
cs:
	*(*int32)(unsafe.Add(a, uint32(bj)+4)) = dA
	dB = dz
	goto cq
cr:
	dA = 1
	goto cs
bs:
	fC = -2243003720663040
	goto bt
bu:
	jt = Fn1985(m, dF, dD)
	a = m.M
	D = jt
	goto bv
l:
	aD = fR<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(q)) | -2251799813685248
	goto y
bw:
	if base.F64_ge(q, float64(0)) == 0 {
		goto ct
	}
	if base.F64_lt(q, float64(4.294967296e+09)) != 0 {
		goto l
	}
ct:
	if base.F64_ge(q, float64(2.251799813685248e+15)) == 0 {
		goto L
	}
	if base.F64_lt(q, float64(2.251804108652544e+15)) == 0 {
		goto L
	}
	dJ = base.I32_trunc_sat_f64_u(base.F64_add(q, float64(-2.251799813685248e+15)))
cu:
	aD = base.I64_extend_i32_u(dJ) | -2212217395085312
	goto y
bx:
	fU = 9221120237041090560
	goto by
L:
	ju = 0
	dH = Fn1963(m, ju, 4)
	a = m.M
	jv = *(*int32)(unsafe.Add(a, _consts[0]))
	bl = dH + jv
	fV = base.I64_trunc_sat_f64_u(base.F64_abs(q))
	*(*int64)(unsafe.Add(a, uint32(bl)+8)) = fV
	*(*int32)(unsafe.Add(a, uint32(bl))) = base.F64_lt(q, float64(0))
	if uint64(fV) < 4294967296 {
		goto cv
	}
	dI = 2
cw:
	*(*int32)(unsafe.Add(a, uint32(bl)+4)) = dI
	dJ = dH
	goto cu
cv:
	dI = 1
	goto cw
bz:
	fW = -2243003720663040
	goto bA
m:
	aE = fZ<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(r)) | -2251799813685248
	goto z
bB:
	if base.F64_ge(r, float64(0)) == 0 {
		goto cx
	}
	if base.F64_lt(r, float64(4.294967296e+09)) != 0 {
		goto m
	}
cx:
	if base.F64_ge(r, float64(2.251799813685248e+15)) == 0 {
		goto M
	}
	if base.F64_lt(r, float64(2.251804108652544e+15)) == 0 {
		goto M
	}
	dO = base.I32_trunc_sat_f64_u(base.F64_add(r, float64(-2.251799813685248e+15)))
cy:
	aE = base.I64_extend_i32_u(dO) | -2212217395085312
	goto z
bC:
	f2 = 9221120237041090560
	goto bD
M:
	jy = 0
	dM = Fn1963(m, jy, 4)
	a = m.M
	jz = *(*int32)(unsafe.Add(a, _consts[0]))
	bm = dM + jz
	f3 = base.I64_trunc_sat_f64_u(base.F64_abs(r))
	*(*int64)(unsafe.Add(a, uint32(bm)+8)) = f3
	*(*int32)(unsafe.Add(a, uint32(bm))) = base.F64_lt(r, float64(0))
	if uint64(f3) < 4294967296 {
		goto cz
	}
	dN = 2
cA:
	*(*int32)(unsafe.Add(a, uint32(bm)+4)) = dN
	dO = dM
	goto cy
cz:
	dN = 1
	goto cA
bE:
	f4 = -2243003720663040
	goto bF
n:
	aF = f7<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(s)) | -2251799813685248
	goto A
bG:
	if base.F64_ge(s, float64(0)) == 0 {
		goto cB
	}
	if base.F64_lt(s, float64(4.294967296e+09)) != 0 {
		goto n
	}
cB:
	if base.F64_ge(s, float64(2.251799813685248e+15)) == 0 {
		goto N
	}
	if base.F64_lt(s, float64(2.251804108652544e+15)) == 0 {
		goto N
	}
	dT = base.I32_trunc_sat_f64_u(base.F64_add(s, float64(-2.251799813685248e+15)))
cC:
	aF = base.I64_extend_i32_u(dT) | -2212217395085312
	goto A
bH:
	ga = 9221120237041090560
	goto bI
N:
	jB = 0
	dR = Fn1963(m, jB, 4)
	a = m.M
	jC = *(*int32)(unsafe.Add(a, _consts[0]))
	bn = dR + jC
	gb = base.I64_trunc_sat_f64_u(base.F64_abs(s))
	*(*int64)(unsafe.Add(a, uint32(bn)+8)) = gb
	*(*int32)(unsafe.Add(a, uint32(bn))) = base.F64_lt(s, float64(0))
	if uint64(gb) < 4294967296 {
		goto cD
	}
	dS = 2
cE:
	*(*int32)(unsafe.Add(a, uint32(bn)+4)) = dS
	dT = dR
	goto cC
cD:
	dS = 1
	goto cE
bJ:
	gc = -2243003720663040
	goto bK
bL:
	jH = Fn1985(m, dX, dV)
	a = m.M
	L = jH
	goto bM
o:
	aG = gg<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(t)) | -2251799813685248
	goto B
bN:
	if base.F64_ge(t, float64(0)) == 0 {
		goto cF
	}
	if base.F64_lt(t, float64(4.294967296e+09)) != 0 {
		goto o
	}
cF:
	if base.F64_ge(t, float64(2.251799813685248e+15)) == 0 {
		goto O
	}
	if base.F64_lt(t, float64(2.251804108652544e+15)) == 0 {
		goto O
	}
	d1 = base.I32_trunc_sat_f64_u(base.F64_add(t, float64(-2.251799813685248e+15)))
cG:
	aG = base.I64_extend_i32_u(d1) | -2212217395085312
	goto B
bO:
	gj = 9221120237041090560
	goto bP
O:
	jI = 0
	dZ = Fn1963(m, jI, 4)
	a = m.M
	jJ = *(*int32)(unsafe.Add(a, _consts[0]))
	bp = dZ + jJ
	gk = base.I64_trunc_sat_f64_u(base.F64_abs(t))
	*(*int64)(unsafe.Add(a, uint32(bp)+8)) = gk
	*(*int32)(unsafe.Add(a, uint32(bp))) = base.F64_lt(t, float64(0))
	if uint64(gk) < 4294967296 {
		goto cH
	}
	d0 = 2
cI:
	*(*int32)(unsafe.Add(a, uint32(bp)+4)) = d0
	d1 = dZ
	goto cG
cH:
	d0 = 1
	goto cI
bQ:
	gl = -2243003720663040
	goto bR
p:
	aH = gp<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(u)) | -2251799813685248
	goto C
bS:
	if base.F64_ge(u, float64(0)) == 0 {
		goto cJ
	}
	if base.F64_lt(u, float64(4.294967296e+09)) != 0 {
		goto p
	}
cJ:
	if base.F64_ge(u, float64(2.251799813685248e+15)) == 0 {
		goto P
	}
	if base.F64_lt(u, float64(2.251804108652544e+15)) == 0 {
		goto P
	}
	d6 = base.I32_trunc_sat_f64_u(base.F64_add(u, float64(-2.251799813685248e+15)))
cK:
	aH = base.I64_extend_i32_u(d6) | -2212217395085312
	goto C
bT:
	gs = 9221120237041090560
	goto bU
P:
	jM = 0
	d4 = Fn1963(m, jM, 4)
	a = m.M
	jN = *(*int32)(unsafe.Add(a, _consts[0]))
	bq = d4 + jN
	gt = base.I64_trunc_sat_f64_u(base.F64_abs(u))
	*(*int64)(unsafe.Add(a, uint32(bq)+8)) = gt
	*(*int32)(unsafe.Add(a, uint32(bq))) = base.F64_lt(u, float64(0))
	if uint64(gt) < 4294967296 {
		goto cL
	}
	d5 = 2
cM:
	*(*int32)(unsafe.Add(a, uint32(bq)+4)) = d5
	d6 = d4
	goto cK
cL:
	d5 = 1
	goto cM
bV:
	gu = -2243003720663040
	goto bW
}
func Fn578(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aL, b, aM, w, V, c, x, W, l, X, aN, Y, Z, y, z, aO int32
	var aa, A, ab, ac, B, C, n, ad, aP, ae, e, D, aQ, af, aR, ag int32
	var ah, aS, ai, o, aT, E, F, p, aj, ak, aU, q, G, r, aV, al int32
	var f, am, an, aW, ao, ap, aX, aq, H, aY, aZ, ar, I, as, at, g int32
	var au, a0, a1, J, K, L, a2, av, a3, h, a4, s, i, t, N, O int32
	var P, aw, ax, a5, a6, Q, d, u, R, S, T, ay, az, a7, a8, U int32
	var a9, ba, bb int32
	var j, aA, bc, k, bd float64
	var be, bf, v, bg, aB, aC, aD, bh, bi, bj, aE, aF, aG, aH, bk, aI int64
	var aJ, bl, bm, bn, bo, aK int64
	aL = m.G0
	b = aL - 224
	m.G0 = b
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aM != 72 {
		goto k
	}
	j = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.F64_gt(j, float64(4.294967295e+09)) != 0 {
		goto l
	}
	be = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bf
	Fn572(m, b+208, b+96)
	a = m.M
	v = *(*int64)(unsafe.Add(a, uint32(b)+216))
	if v == 0 {
		goto a
	}
	aA = *(*float64)(unsafe.Add(a, uint32(b)+208))
	w = base.I32_trunc_sat_f64_u(aA)
	if v != 7 {
		goto m
	}
	if w == 0 {
		goto a
	}
m:
	V = 304
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	x = *(*int32)(unsafe.Add(a, uint32(c)+304))
	W = x + V
	if x < 4 {
		y = V
		z = 374761393
		goto n
	}
	l = 308
	X = 374761393
o:
	aN = *(*int32)(unsafe.Add(a, uint32(c+l)))
	Y = base.I32_rotl(aN*-1028477379+X, int32(17)) * 668265263
	Z = l + 4
	if Z <= W {
		l = Z
		X = Y
		goto o
	}
	y = l + 0
	z = Y
n:
	if y == W {
		A = z
		goto p
	}
	aO = *(*int32)(unsafe.Add(a, uint32(c+y)+4))
	aa = -1
	A = base.I32_rotl(aO&int32(int64(aa<<(uint(x<<3)%32))^int64(aa))*-1028477379+z, int32(17)) * 668265263
p:
	if w == 0 {
		goto a
	}
	ab = (int32(uint32(A)>>15) ^ A) * -2048144777
	ac = (int32(uint32(ab)>>13) ^ ab) * -1028477379
	B = int32(uint32(ac)>>16) ^ ac
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = v
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = aA
	bg = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bg
	Fn712(m, b+208, b+80)
	a = m.M
	C = c + w
	n = *(*int32)(unsafe.Add(a, uint32(C)+12))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(C)+4)))
	if ad&8 != 0 {
		goto q
	}
	aP = *(*int32)(unsafe.Add(a, uint32(C)))
	ae = aP * 20
	if ae < 1 {
		goto a
	}
	e = n
r:
	D = c + e
	aQ = *(*int32)(unsafe.Add(a, uint32(D)))
	if aQ != B {
		goto s
	}
	af = *(*int32)(unsafe.Add(a, uint32(D+4)))
	if af == 304 {
		h = e
		goto b
	}
	aB = int64(*(*uint8)(unsafe.Add(a, uint32(D+18))))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_convert_i32_s(af)
	aC = 4644055640749113344
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aC
	aD = 195
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aB
	bh = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b))) = bh
	aR = Fn2075(m, b+16, b)
	a = m.M
	if aR != 0 {
		h = e
		goto b
	}
s:
	ag = e + 20
	if ag < ae+n {
		e = ag
		goto r
	}
a:
	bd = *(*float64)(unsafe.Add(a, uint32(l1)))
	s = base.I32_trunc_sat_f64_u(bd)
	if base.F64_gt(j, float64(-1)) == 0 {
		goto d
	}
	if base.F64_lt(j, float64(4.294967296e+09)) == 0 {
		goto d
	}
	i = base.I32_trunc_sat_f64_u(j)
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	N = t + s
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	if uint32(O) <= uint32(i) {
		Q = t
		goto e
	}
	P = *(*int32)(unsafe.Add(a, uint32(N)+8))
	if uint32(P) <= uint32(i) {
		Q = t
		goto e
	}
	if uint32(O) < uint32(P) {
		goto t
	}
	aw = P
u:
	ax = (aw - i) << 3
	if ax == 0 {
		goto v
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(N)+4))
	base.MemoryFill(m, t+a5+i<<3, int32(0), ax)
v:
	a6 = *(*int32)(unsafe.Add(a, _consts[0]))
	Q = a6
e:
	*(*int32)(unsafe.Add(a, uint32(Q+s))) = i
f:
	aK = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aK
	*(*int64)(unsafe.Add(a, uint32(l0))) = aK
	m.G0 = b + 224
	return
w:
	Fn1983(m, 42, 4976)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	Fn1983(m, 45, 4952)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	aI = 195
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aI
	aJ = 4644055640749113344
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aJ
	bl = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aI
	bn = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bo
	Fn650(m, b+208, b+144, b+128, b+112)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto c
	}
	goto f
b:
	if h == 0 {
		goto a
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(c+h)+16)))
	if a4&8 == 0 {
		goto w
	}
	goto a
q:
	if ad&32 == 0 {
		goto x
	}
	bi = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bj
	ah = b + 208
	aS = 0
	ai = *(*int32)(unsafe.Add(a, _consts[0]))
	bc = *(*float64)(unsafe.Add(a, uint32(b+64)))
	o = ai + base.I32_trunc_sat_f64_u(bc)
	aT = *(*int32)(unsafe.Add(a, uint32(o)+12))
	E = ai + aT
	F = int32(*(*uint8)(unsafe.Add(a, uint32(E)+19)))
	p = F & 31
	aj = *(*int32)(unsafe.Add(a, uint32(o)))
	ak = int32(1) << (uint(F) % 32)
	if ak < 16 {
		q = aS
		goto g
	}
	if 15 < uint32(p) {
		goto y
	}
	k = base.F64_convert_i32_u(int32(5) << (uint(p) % 32))
z:
	if base.F64_gt(k, float64(-2.147483649e+09)) == 0 {
		goto h
	}
	if base.F64_lt(k, float64(2.147483648e+09)) == 0 {
		goto h
	}
	q = base.I32_trunc_sat_f64_s(k)
g:
	G = int32(int64(E) + int64(int32(20)<<(uint(F)%32)))
	if q == 0 {
		goto A
	}
	base.MemoryFill(m, G, int32(0), q)
A:
	if aj < 1 {
		goto B
	}
	r = 0
C:
	aV = *(*int32)(unsafe.Add(a, uint32(E+r*20)))
	al = aV
D:
	f = al & int32(int64(int32(2)<<(uint(p)%32))+int64(int32(-1)))
	if ak < 32769 {
		goto E
	}
	am = 2
	an = G + int32(uint32(f)>>(uint(am)%32))*20 + f<<(uint(am)%32)&12
	aW = *(*int32)(unsafe.Add(a, uint32(an)))
	if aW != 0 {
		goto i
	}
	ao = r + 1
	*(*int32)(unsafe.Add(a, uint32(an))) = ao
	H = ao
F:
	if H != aj {
		r = H
		goto C
	}
B:
	aE = 0
	*(*int64)(unsafe.Add(a, uint32(ah))) = aE
	*(*int64)(unsafe.Add(a, uint32(ah)+8)) = aE
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	aZ = aY & 223
	*(*uint8)(unsafe.Add(a, uint32(o)+4)) = uint8(aZ)
x:
	ar = c + n
	I = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+19)))
	as = int32(int64(ar) + int64(int32(20)<<(uint(I)%32)))
	at = B
G:
	g = at & int32(int64(int32(2)<<(uint(I)%32))+int64(int32(-1)))
	if int32(1)<<(uint(I)%32) < 32769 {
		goto H
	}
	au = 2
	a0 = *(*int32)(unsafe.Add(a, uint32(as+int32(uint32(g)>>(uint(au)%32))*20+g<<(uint(au)%32)&12)))
	J = a0
I:
	if J == 0 {
		goto a
	}
	K = n + -20 + J*20
	L = c + K
	a2 = *(*int32)(unsafe.Add(a, uint32(L)))
	if a2 != B {
		goto J
	}
	av = *(*int32)(unsafe.Add(a, uint32(L)+4))
	if av == 304 {
		h = K
		goto b
	}
	aF = int64(*(*uint8)(unsafe.Add(a, uint32(L)+18)))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_convert_i32_s(av)
	aG = 4644055640749113344
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aG
	aH = 195
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aF
	bk = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bk
	a3 = Fn2075(m, b+48, b+32)
	a = m.M
	if a3 != 0 {
		h = K
		goto b
	}
J:
	at = g + 1
	goto G
h:
	aU = Fn1972(m, k)
	a = m.M
	q = aU
	goto g
y:
	k = base.F64_convert_i32_s(int32(10) << (uint(p) % 32))
	goto z
K:
	aq = r + 1
	*(*uint16)(unsafe.Add(a, uint32(ap))) = uint16(aq)
	H = aq
	goto F
i:
	al = f + 1
	goto D
E:
	ap = G + f>>3*20 + f<<1&14
	aX = int32(*(*uint16)(unsafe.Add(a, uint32(ap))))
	if aX == 0 {
		goto K
	}
	goto i
H:
	a1 = int32(*(*uint16)(unsafe.Add(a, uint32(as+g>>3*20+g<<1&14))))
	J = a1
	goto I
d:
	if base.F64_gt(j, float64(0)) != 0 {
		goto L
	}
	d = 0
M:
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	R = u + s
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	if uint32(S) <= uint32(d) {
		U = u
		goto j
	}
	T = *(*int32)(unsafe.Add(a, uint32(R)+8))
	if uint32(T) <= uint32(d) {
		U = u
		goto j
	}
	if uint32(S) < uint32(T) {
		goto N
	}
	ay = T
O:
	az = (ay - d) << 3
	if az == 0 {
		goto P
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(R)+4))
	base.MemoryFill(m, u+a7+d<<3, int32(0), az)
P:
	a8 = *(*int32)(unsafe.Add(a, _consts[0]))
	U = a8
j:
	*(*int32)(unsafe.Add(a, uint32(U+s))) = d
	goto f
t:
	aw = O
	goto u
L:
	d = -1
	goto M
N:
	ay = S
	goto O
c:
	return
}
func Fn581(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var d, K, k, bD, bE, bF, bG, af, ag, bH, bI, bJ, bK, ah, bL, bM int64
	var bN, bO, bP, ai, bQ, bR, bS, bT, bU, bV, bW, bX, bY, aj, bZ, b0 int64
	var b1, b2, b3, L, ak, al, b4, b5, b6, b7, b8, b9, ca, am, cb, cc int64
	var cd, an, ao, ap, ce, aq, cf, cg, ch, ci, cj, ck, cl, cm, cn, co int64
	var cp, cq, cr, ar, as, at, cs, ct, cu, au, cv, cw, cx, av, aw, cy int64
	var cz, cA, cB, cC, cD, cE, cF, ax, cG, cH, cI, cJ, cK, l, ay, az int64
	var aA, cL, cM, cN, cO, aB, cP, cQ, cR, cS, cT int64
	var cU, b, N, cV, cW, cX, cY, j, aC, z, n, cZ, c0, c1, c2, i int32
	var c3, h, aD, aE, aF, O, aG, aH, A, B, c4, c5, aI, aJ, aK, c6 int32
	var p, P, c7, c8, aL, aM, Q, w, aN, aO, q, aP, aQ, o, aR, aS int32
	var aT, aU, aV, aW, aX, aY, C, c9, aZ, da, a0, a1, db, a2, a3, dc int32
	var dd, de, a4, df, dg, R, dh, di, dj, S, dk, dl, a5, dm, dn, do int32
	var a6, a7, a8, a9, dp, ba, dq, bb, bc, dr, bd, be, ds, dt, du, bf int32
	var dv, dw, T, dx, dy, dz, U, dA, dB, bg, dC, dD, dE, bh, r, D int32
	var V, W, X, bi, bj, dF, dG, Y, dH, dI, dJ, dK, dL, dM, dN, dO int32
	var dP, dQ, dR, dS, dT, dU, dV, E, Z, dW, dX, dY, bk, dZ, bl, d0 int32
	var d1, d2, e, d3, d4, s, aa, bm, bn, F, G, bo, c, d5, d6, d7 float64
	var t, ab, bp, bq, x, br, bs, ac, bt, f, y, g, d8, d9, ea, eb float64
	var u, v, H, bu, ec, bv, bw, I, bx, ed, by, bz, J, bA, ee, bB float64
	var bC, ad, ae float64
	d = 0
	cU = m.G0
	b = cU - 912
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = d
	K = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if K == d {
		goto k
	}
	d1 = *(*float64)(unsafe.Add(a, uint32(l4)))
	if K != 7 {
		goto A
	}
	d2 = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(d2) == 0 {
		goto k
	}
A:
	N = base.I32_wrap_i64(K)
	if uint32(N+-1) < 2 {
		goto l
	}
	if N == 195 {
		goto l
	}
	if N != 67 {
		goto B
	}
l:
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = k
	bD = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bE
	Fn1124(m, b+704, b+688, b+672, b+656)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
C:
	af = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = ag
	Fn695(m, b+896, b+640)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = 1
	e = *(*float64)(unsafe.Add(a, uint32(b)+896))
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = e
	cX = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if cX != 1 {
		goto D
	}
	d3 = *(*float64)(unsafe.Add(a, uint32(l2)))
	s = d3
E:
	aa = float64(0)
	if base.F64_gt(s, aa)|base.F64_lt(s, aa) != 1 {
		G = aa
		goto m
	}
	if base.F64_eq(base.F64_abs(s), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		F = s
		goto F
	}
	bm = float64(0)
	bn = base.F64_trunc(s)
	if base.F64_eq(bn, bm) != 0 {
		G = bm
		goto m
	}
	F = bn
F:
	if base.F64_lt(F, float64(0)) != 0 {
		goto G
	}
	G = F
m:
	if base.F64_gt(G, e) == 0 {
		c = G
		goto g
	}
	c = e
g:
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	aC = base.I32_trunc_sat_f64_u(d1)
	z = j + aC
	n = *(*int32)(unsafe.Add(a, uint32(z)))
	d5 = *(*float64)(unsafe.Add(a, uint32(l5)))
	cZ = *(*int32)(unsafe.Add(a, uint32(j+base.I32_trunc_sat_f64_u(d5))))
	switch cZ {
	case 0:
		f = float64(0)
		goto n
	case 1:
		goto H
	default:
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if c0 != 1 {
		goto I
	}
	d6 = *(*float64)(unsafe.Add(a, uint32(l3)))
	t = d6
J:
	ab = float64(0)
	if base.F64_gt(t, ab)|base.F64_lt(t, ab) != 1 {
		x = ab
		goto h
	}
	if base.F64_ne(base.F64_abs(t), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto K
	}
	x = t
h:
	br = base.F64_sub(e, c)
	bs = float64(0)
	if base.F64_lt(x, bs) != 0 {
		goto L
	}
	ac = x
M:
	if base.F64_gt(ac, br) != 0 {
		goto N
	}
	bt = ac
O:
	f = bt
n:
	y = base.F64_convert_i32_s(n)
	g = base.F64_sub(base.F64_add(e, y), f)
	if base.F64_gt(g, float64(9.007199254740991e+15)) != 0 {
		goto P
	}
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = f
	ah = 1
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = ah
	bL = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ah
	bN = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bN
	Fn795(m, b+800, b+592, b+576)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	if base.F64_le(g, float64(2.147483647e+09)) == 0 {
		goto d
	}
	bO = int64(*(*uint32)(unsafe.Add(a, uint32(b)+872)))
	if bO != 72 {
		goto d
	}
	bP = int64(*(*uint32)(unsafe.Add(a, uint32(b)+808)))
	if bP != 72 {
		goto d
	}
	d8 = *(*float64)(unsafe.Add(a, uint32(b)+800))
	i = base.I32_trunc_sat_f64_u(d8)
	c3 = *(*int32)(unsafe.Add(a, uint32(j+i)+12))
	if c3 != 0 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = 72
	ai = 1
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = ai
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = e
	d9 = *(*float64)(unsafe.Add(a, uint32(b)+864))
	h = base.I32_trunc_sat_f64_u(d9)
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = base.F64_convert_i32_u(h)
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = c
	aD = base.F64_gt(c, float64(-2.147483649e+09)) & base.F64_lt(c, float64(2.147483648e+09))
	if aD != 1 {
		goto Q
	}
	O = base.I32_trunc_sat_f64_s(c)
R:
	if base.F64_gt(e, float64(-2.147483649e+09)) == 0 {
		goto o
	}
	if base.F64_lt(e, float64(2.147483648e+09)) == 0 {
		goto o
	}
	A = base.I32_trunc_sat_f64_s(e)
S:
	ea = *(*float64)(unsafe.Add(a, uint32(b)+848))
	B = j + base.I32_trunc_sat_f64_u(ea)
	c4 = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if c4 < A {
		goto d
	}
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bR
	Fn658(m, b+896, b+560)
	a = m.M
	eb = *(*float64)(unsafe.Add(a, uint32(b)+896))
	if base.F64_ne(eb, float64(0)) != 0 {
		goto T
	}
	bS = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bT
	Fn679(m, b+896, b+544)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	u = *(*float64)(unsafe.Add(a, uint32(b)+896))
	if base.F64_gt(u, float64(-2.147483649e+09)) == 0 {
		goto p
	}
	if base.F64_lt(u, float64(2.147483648e+09)) == 0 {
		goto p
	}
	aK = base.I32_trunc_sat_f64_s(u)
U:
	if A <= O {
		w = 1
		goto f
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(B)))
	p = O
V:
	P = 0
	if uint32(c6) <= uint32(p) {
		w = P
		goto f
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if uint32(c7) <= uint32(p) {
		w = P
		goto f
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(B)+4))
	bU = *(*int64)(unsafe.Add(a, uint32(j+c8+p<<3)))
	if bU == 0 {
		w = P
		goto f
	}
	aL = 1
	aM = p + aL
	if aM < p {
		goto W
	}
	Q = aM
X:
	if Q < A {
		p = Q
		goto V
	}
	w = aL
f:
	if w&aK == 0 {
		goto d
	}
T:
	if aD == 0 {
		goto Y
	}
	q = base.I32_trunc_sat_f64_s(c)
Z:
	if base.F64_gt(f, float64(-2.147483649e+09)) == 0 {
		goto q
	}
	if base.F64_lt(f, float64(2.147483648e+09)) == 0 {
		goto q
	}
	o = base.I32_trunc_sat_f64_s(f)
aa:
	v = base.F64_sub(base.F64_sub(e, base.F64_convert_i32_s(q)), base.F64_convert_i32_s(o))
	if base.F64_gt(v, float64(-2.147483649e+09)) == 0 {
		goto r
	}
	if base.F64_lt(v, float64(2.147483648e+09)) == 0 {
		goto r
	}
	aT = base.I32_trunc_sat_f64_s(v)
ab:
	if base.F64_gt(g, float64(-2.147483649e+09)) == 0 {
		goto s
	}
	if base.F64_lt(g, float64(2.147483648e+09)) == 0 {
		goto s
	}
	aW = base.I32_trunc_sat_f64_s(g)
ac:
	aX = Fn2058(m, h, aW)
	a = m.M
	aY = 2147483647
	if uint32(aX) < uint32(aY) {
		goto ad
	}
	C = aY
ae:
	if o < 1 {
		goto b
	}
	c9 = Fn2058(m, i, o)
	a = m.M
	aZ = o << 3
	if aZ == 0 {
		goto af
	}
	base.MemoryCopy(m, j+c9, j+C+q<<3, aZ)
af:
	if i == 0 {
		goto b
	}
	da = 0
	a0 = *(*int32)(unsafe.Add(a, _consts[40]))
	if a0 == da {
		goto b
	}
	a1 = int32(uint32(i) >> 4)
	if uint32(i) < uint32(a0) {
		goto ag
	}
	db = *(*int32)(unsafe.Add(a, _consts[41]))
	a2 = int32(uint32(i) >> 5)
	a3 = db + a2&134217472 + a2&224
	bV = *(*int64)(unsafe.Add(a, uint32(a3)))
	bW = *(*int64)(unsafe.Add(a, uint32(a3)+16))
	if bV&(int64(1)<<(uint(base.I64_extend_i32_u(a1))%64))&(bW^-1) == 0 {
		goto ah
	}
ag:
	dc = *(*int32)(unsafe.Add(a, _consts[42]))
	dd = 1
	*(*uint8)(unsafe.Add(a, uint32(dc+int32(uint32(i)>>9)))) = uint8(dd)
ah:
	de = *(*int32)(unsafe.Add(a, _consts[7]))
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(de+a1))))
	if a4 == 72 {
		goto b
	}
	if a4 == 246 {
		goto b
	}
	df = 72
	dg = *(*int32)(unsafe.Add(a, _consts[75]))
	R = int32(uint32(i) >> 13)
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(dg+R))))
	switch dh + -1 {
	case 0:
		goto ai
	case 1:
		goto aj
	default:
	}
b:
	if n == o {
		goto t
	}
	a6 = aT << 3
	if a6 == 0 {
		goto t
	}
	a7 = j + C
	a8 = 3
	base.MemoryCopy(m, a7+(q+n)<<(uint(a8)%32), a7+(o+q)<<(uint(a8)%32), a6)
t:
	if n < 1 {
		goto u
	}
	a9 = 0
	dp = Fn2058(m, aC, a9)
	a = m.M
	ba = n << 3
	if ba == a9 {
		goto u
	}
	base.MemoryCopy(m, j+C+q<<3, j+dp, ba)
u:
	if h == 0 {
		goto c
	}
	dq = 0
	bb = *(*int32)(unsafe.Add(a, _consts[40]))
	if bb == dq {
		goto c
	}
	bc = int32(uint32(h) >> 4)
	if uint32(h) < uint32(bb) {
		goto ak
	}
	dr = *(*int32)(unsafe.Add(a, _consts[41]))
	bd = int32(uint32(h) >> 5)
	be = dr + bd&134217472 + bd&224
	bX = *(*int64)(unsafe.Add(a, uint32(be)))
	bY = *(*int64)(unsafe.Add(a, uint32(be)+16))
	if bX&(int64(1)<<(uint(base.I64_extend_i32_u(bc))%64))&(bY^-1) == 0 {
		goto al
	}
ak:
	ds = *(*int32)(unsafe.Add(a, _consts[42]))
	dt = 1
	*(*uint8)(unsafe.Add(a, uint32(ds+int32(uint32(h)>>9)))) = uint8(dt)
al:
	du = *(*int32)(unsafe.Add(a, _consts[7]))
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(du+bc))))
	if bf == 72 {
		goto c
	}
	if bf == 246 {
		goto c
	}
	dv = 72
	dw = *(*int32)(unsafe.Add(a, _consts[75]))
	T = int32(uint32(h) >> 13)
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(dw+T))))
	switch dx + -1 {
	case 0:
		goto am
	case 1:
		goto an
	default:
	}
c:
	if base.F64_gt(g, float64(-1)) == 0 {
		goto v
	}
	if base.F64_lt(g, float64(4.294967296e+09)) == 0 {
		goto v
	}
	r = base.I32_trunc_sat_f64_u(g)
ao:
	D = *(*int32)(unsafe.Add(a, _consts[0]))
	V = D + h
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	if uint32(W) <= uint32(r) {
		Y = D
		goto w
	}
	X = *(*int32)(unsafe.Add(a, uint32(V)+8))
	if uint32(X) <= uint32(r) {
		Y = D
		goto w
	}
	if uint32(W) < uint32(X) {
		goto ap
	}
	bi = X
aq:
	bj = (bi - r) << 3
	if bj == 0 {
		goto ar
	}
	dF = *(*int32)(unsafe.Add(a, uint32(V)+4))
	base.MemoryFill(m, D+dF+r<<3, int32(0), bj)
ar:
	dG = *(*int32)(unsafe.Add(a, _consts[0]))
	Y = dG
w:
	*(*int32)(unsafe.Add(a, uint32(Y+h))) = r
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(i)
as:
	m.G0 = b + 912
	return
e:
	if n < 1 {
		goto at
	}
	E = 0
	Z = j
	ae = float64(0)
au:
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = cK
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = base.F64_add(c, ae)
	dW = *(*int32)(unsafe.Add(a, uint32(z)))
	if uint32(dW) <= uint32(E) {
		goto i
	}
	dX = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if uint32(dX) <= uint32(E) {
		goto i
	}
	dY = *(*int32)(unsafe.Add(a, uint32(z)+4))
	l = *(*int64)(unsafe.Add(a, uint32(Z+dY)))
	if l == 0 {
		goto i
	}
	if 18444492273895866367 < uint64(l) {
		goto av
	}
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = l
j:
	az = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = aA
	cL = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cO
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = az
	Fn699(m, b+896, b+64, b+48, b+32)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	bl = E + 1
	if n != bl {
		E = bl
		Z = Z + 8
		ae = base.F64_add(ae, float64(1))
		goto au
	}
at:
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = g
	aB = 1
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = aB
	cP = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cQ
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aB
	cR = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b))) = cR
	Fn578(m, b+896, b+16, b)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	cS = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cT
	goto as
x:
	if base.F64_gt(e, g) == 0 {
		goto e
	}
	bC = e
aw:
	ad = base.F64_add(bC, float64(-1))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = ad
	ax = 1
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = ax
	cG = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cH
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ax
	cI = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cI
	Fn791(m, b+896, b+96, b+80)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	if base.F64_gt(ad, g) != 0 {
		bC = ad
		goto aw
	}
	goto e
P:
	Fn1983(m, 42, 39544)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	Fn1983(m, 42, 5024)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	bF = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bG
	goto C
a:
	return
D:
	bH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bI
	Fn740(m, b+896, b+624)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	d4 = *(*float64)(unsafe.Add(a, uint32(b)+896))
	s = d4
	goto E
G:
	bo = base.F64_add(e, F)
	if base.F64_lt(bo, float64(0)) == 0 {
		c = bo
		goto g
	}
	c = float64(0)
	goto g
H:
	f = base.F64_sub(e, c)
	goto n
I:
	bJ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bK
	Fn740(m, b+896, b+608)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	d7 = *(*float64)(unsafe.Add(a, uint32(b)+896))
	t = d7
	goto J
K:
	bp = float64(0)
	bq = base.F64_trunc(t)
	if base.F64_eq(bq, bp) != 0 {
		x = bp
		goto h
	}
	x = bq
	goto h
L:
	ac = bs
	goto M
N:
	bt = br
	goto O
d:
	if base.F64_gt(f, float64(0)) == 0 {
		goto ax
	}
	H = float64(0)
ay:
	bu = base.F64_add(c, H)
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = bu
	aj = 1
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = aj
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = b0
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aj
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = b1
	Fn698(m, b+896, b+528, b+512)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	ec = *(*float64)(unsafe.Add(a, uint32(b)+896))
	if base.F64_eq(ec, float64(0)) != 0 {
		goto az
	}
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = bu
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = b3
	L = 1
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = L
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = H
	ak = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = L
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = b4
	Fn648(m, b+736, b+496, b+480)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ca
	Fn649(m, b+896, b+464, b+448, b+432)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
az:
	bv = base.F64_add(H, float64(1))
	if base.F64_lt(bv, f) != 0 {
		H = bv
		goto ay
	}
ax:
	am = 1
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = am
	cb = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = am
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = f
	cd = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cd
	Fn578(m, b+896, b+416, b+400)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	if base.F64_gt(f, y) == 0 {
		goto aA
	}
	bw = base.F64_sub(e, f)
	if base.F64_lt(c, bw) == 0 {
		goto x
	}
	I = c
aB:
	bx = base.F64_add(f, I)
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = bx
	an = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = ao
	ap = 1
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ap
	ce = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ce
	Fn698(m, b+896, b+240, b+224)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = base.F64_add(I, y)
	ed = *(*float64)(unsafe.Add(a, uint32(b)+896))
	if base.F64_eq(ed, float64(0)) != 0 {
		goto aC
	}
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = bx
	aq = 1
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = aq
	cf = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cg
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aq
	ch = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ch
	Fn648(m, b+720, b+176, b+160)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	ci = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cn
	Fn699(m, b+896, b+144, b+128, b+112)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
aD:
	by = base.F64_add(I, float64(1))
	if base.F64_lt(by, bw) != 0 {
		I = by
		goto aB
	}
	goto x
Q:
	if base.F64_lt(c, float64(0)) != 0 {
		goto aE
	}
	aE = 2147483647
aF:
	if base.F64_ne(c, c) != 0 {
		goto aG
	}
	aF = aE
aH:
	O = aF
	goto R
aE:
	aE = -2147483648
	goto aF
aG:
	aF = 0
	goto aH
o:
	if base.F64_lt(e, float64(0)) != 0 {
		goto aI
	}
	aG = 2147483647
aJ:
	if base.F64_ne(e, e) != 0 {
		goto aK
	}
	aH = aG
aL:
	A = aH
	goto S
aI:
	aG = -2147483648
	goto aJ
aK:
	aH = 0
	goto aL
p:
	if base.F64_lt(u, float64(0)) != 0 {
		goto aM
	}
	aI = 2147483647
aN:
	if base.F64_ne(u, u) != 0 {
		goto aO
	}
	aJ = aI
aP:
	aK = aJ
	goto U
aM:
	aI = -2147483648
	goto aN
aO:
	aJ = 0
	goto aP
W:
	Q = 2147483647
	goto X
Y:
	if base.F64_lt(c, float64(0)) != 0 {
		goto aQ
	}
	aN = 2147483647
aR:
	if base.F64_ne(c, c) != 0 {
		goto aS
	}
	aO = aN
aT:
	q = aO
	goto Z
aQ:
	aN = -2147483648
	goto aR
aS:
	aO = 0
	goto aT
q:
	if base.F64_lt(f, float64(0)) != 0 {
		goto aU
	}
	aP = 2147483647
aV:
	if base.F64_ne(f, f) != 0 {
		goto aW
	}
	aQ = aP
aX:
	o = aQ
	goto aa
aU:
	aP = -2147483648
	goto aV
aW:
	aQ = 0
	goto aX
r:
	if base.F64_lt(v, float64(0)) != 0 {
		goto aY
	}
	aR = 2147483647
aZ:
	if base.F64_ne(v, v) != 0 {
		goto a0
	}
	aS = aR
a1:
	aT = aS
	goto ab
aY:
	aR = -2147483648
	goto aZ
a0:
	aS = 0
	goto a1
s:
	if base.F64_lt(g, float64(0)) != 0 {
		goto a2
	}
	aU = 2147483647
a3:
	if base.F64_ne(g, g) != 0 {
		goto a4
	}
	aV = aU
a5:
	aW = aV
	goto ac
a2:
	aU = -2147483648
	goto a3
a4:
	aV = 0
	goto a5
ad:
	C = aX
	goto ae
y:
	do = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*uint8)(unsafe.Add(a, uint32(do+int32(uint32(i)>>4)))) = uint8(df)
	goto b
aj:
	if i&8191 != 0 {
		goto b
	}
	goto y
ai:
	di = 0
	dj = *(*int32)(unsafe.Add(a, _consts[76]))
	S = dj + R*12
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(S)+2)))
	if dk&8 == di {
		a5 = R
		goto a6
	}
	dl = *(*int32)(unsafe.Add(a, uint32(S)+8))
	a5 = dl
a6:
	dm = int32(*(*uint16)(unsafe.Add(a, uint32(S))))
	dn = base.I32_rem_u_s(i-a5<<13, dm)
	if dn == 0 {
		goto y
	}
	goto b
z:
	dE = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*uint8)(unsafe.Add(a, uint32(dE+int32(uint32(h)>>4)))) = uint8(dv)
	goto c
an:
	if h&8191 != 0 {
		goto c
	}
	goto z
am:
	dy = 0
	dz = *(*int32)(unsafe.Add(a, _consts[76]))
	U = dz + T*12
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(U)+2)))
	if dA&8 == dy {
		bg = T
		goto a7
	}
	dB = *(*int32)(unsafe.Add(a, uint32(U)+8))
	bg = dB
a7:
	dC = int32(*(*uint16)(unsafe.Add(a, uint32(U))))
	dD = base.I32_rem_u_s(h-bg<<13, dC)
	if dD == 0 {
		goto z
	}
	goto c
v:
	if base.F64_gt(g, float64(0)) != 0 {
		goto a8
	}
	bh = 0
a9:
	r = bh
	goto ao
a8:
	bh = -1
	goto a9
ap:
	bi = W
	goto aq
aA:
	if base.F64_lt(f, y) == 0 {
		goto e
	}
	bz = base.F64_sub(e, f)
	if base.F64_gt(bz, c) == 0 {
		goto e
	}
	J = bz
ba:
	bA = base.F64_add(base.F64_add(f, J), float64(-1))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = bA
	ar = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = as
	at = 1
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = at
	cs = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cs
	Fn698(m, b+896, b+384, b+368)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = base.F64_add(base.F64_add(J, y), float64(-1))
	ct = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = cu
	ee = *(*float64)(unsafe.Add(a, uint32(b)+896))
	if base.F64_eq(ee, float64(0)) != 0 {
		goto bb
	}
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = bA
	au = 1
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = au
	cv = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cw
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = au
	cx = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cx
	Fn648(m, b+896, b+320, b+304)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	av = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = aw
	cy = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cB
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = av
	Fn699(m, b+896, b+288, b+272, b+256)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
bc:
	bB = base.F64_add(J, float64(-1))
	if base.F64_gt(bB, c) != 0 {
		J = bB
		goto ba
	}
	goto e
aC:
	co = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cr
	Fn791(m, b+896, b+208, b+192)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	goto aD
bb:
	cC = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cF
	Fn791(m, b+896, b+352, b+336)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	goto bc
i:
	ay = 0
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = ay
	goto j
av:
	if l&4398046511104 != 0 {
		bk = b + 896
		*(*int64)(unsafe.Add(a, uint32(bk)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(bk))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(l)), float64(2.251799813685248e+15))
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = int64(uint64(l)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = base.F64_convert_i32_u(base.I32_wrap_i64(l))
	goto j
}
func Fn715(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var j, cN, b, X, aN, aO, aP, Y, cO, cP, cQ, cR, cS, aQ, Z, aR int32
	var cT, cU, cV, B, aa, aS, l, C, ab, aT, aU, aV, aW, ac, ad, r int32
	var aX, aY, aZ, a0, a1, D, s, ae, a2, a3, a4, af, ag, a5, a6, a7 int32
	var a8, a9, ah, ba, E, bb, cW, bc, ai, F, cX, bd, aj, be, bf, t int32
	var bg, bh, g, e, c, f, G, cY, ak, u, bi, bj, bk, bl, H, bm int32
	var cZ, c0, bn, bo, v, al, c1, bp, c2, bq, br, c3, bs, I, c4, am int32
	var an, J, bt, bu, c5, K, ao, L, c6, bv, w, bw, bx, c7, by, bz int32
	var c8, bA, ap, c9, da, bB, aq, bC, bD, x, bE, db, dc, ar, as, at int32
	var dd, bF, de, n, df, bG, dg, dh, di, au, N, dj, dk, bH, bI, bJ int32
	var bK, bL, O, dl, av, aw, dm, bM, bN, dn, P, bO, do, bP, bQ, dp int32
	var bR, bS, ax, bT, dq, ay, dr, ds, dt, Q, du, dv, dw, dx, dy, dz int32
	var dA, R, dB, o, bU, dC, h, bV, az, bW, S, dD, d, dE, bX, bY int32
	var bZ, dF, aA, dG, dH, dI, T, dJ, aB, b0, dK, dL, dM, dN, dO, dP int32
	var dQ, y, p, b1, b2, dR, b3, b4, b5, dS, b6, b7, dT, b8, b9, dU int32
	var dV, dW, ca, dX, dY, aC, dZ, d0, d1, aD, d2, d3, cb, d4, d5, d6 int32
	var cc, d7, d8, d9, ea int32
	var cd, ce, cf, eb, ec, cg, ch, ci, ed, ee, cj, ck, ef, eg, cl, eh int64
	var ei, cm, cn, U, co, ej, ek, el, em, en, eo, ep, V, eq, er, es int64
	var et, aE, eu, aF, k, cp, ev, ew, ex, ey, cq, cr, ez, eA, cs, eB int64
	var eC, eD, ct, eE, eF, cu, eG, eH, aG, eI, eJ, eK, eL, eM, eN, z int64
	var cv, eO, eP, eQ, cw, cx, eR, eS, cy, eT, eU, aH, eV, eW, aI, eX int64
	var eY, cz int64
	var cA, eZ, cB, aJ, e0, e1, cC, i, aK, e2, A, q, cD, cE, cF, cG float64
	var aL, e3, W, cH, e4, cI, cJ, cK, cL, aM, cM float64
	_ = dO
	j = l4
	cd = 0
	cN = m.G0
	b = cN - 528
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = cd
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	X = base.I32_wrap_i64(ce)
	if X == 7 {
		aF = ce
		goto q
	}
	if X != 36 {
		goto r
	}
	cf = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	cA = *(*float64)(unsafe.Add(a, uint32(l2)))
	eZ = *(*float64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = 0
	aN = *(*int32)(unsafe.Add(a, _consts[0]))
	aO = base.I32_trunc_sat_f64_u(eZ)
	aP = *(*int32)(unsafe.Add(a, uint32(aN+aO)))
	eb = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ec
	Y = Fn793(m, b+432)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto b
	}
	if Y == -1 {
		goto E
	}
	if Y < aP {
		goto F
	}
	cg = 0
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = cg
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = cg
g:
	aJ = *(*float64)(unsafe.Add(a, uint32(b)+496))
	U = *(*int64)(unsafe.Add(a, uint32(b)+504))
	if U == 1 {
		goto G
	}
	aQ = base.I32_trunc_sat_f64_u(aJ)
	Z = base.I32_wrap_i64(U)
	if Z != 0 {
		goto H
	}
	if aQ == 0 {
		goto r
	}
H:
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = aJ
	co = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = co
	ej = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = ej
	aR = base.I32_wrap_i64(co)
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = U
	if Z&-129 != 67 {
		goto s
	}
	if aR&-129 != 67 {
		goto s
	}
	ek = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = el
	em = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = em
	en = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = en
	cT = Fn2075(m, b+320, b+304)
	a = m.M
	if cT != 0 {
		goto j
	}
d:
	Fn1983(m, 42, 4864)
	a = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn1983(m, 42, 4864)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
I:
	Fn1983(m, 42, 4896)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	cz = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cz
	*(*int64)(unsafe.Add(a, uint32(l0))) = cz
	m.G0 = b + 528
	return
q:
	i = *(*float64)(unsafe.Add(a, uint32(l2)))
	k = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	B = base.I32_wrap_i64(k)
	if B == 5 {
		g = 0
		goto t
	}
	aa = base.I32_trunc_sat_f64_u(i)
	aS = 2147483647
	if uint32(aa) < uint32(aS) {
		goto J
	}
	l = aS
K:
	C = *(*int32)(unsafe.Add(a, _consts[0]))
	ab = *(*int32)(unsafe.Add(a, uint32(C+aa)))
	if B != 67 {
		goto L
	}
	aT = 1
	aU = ab << (uint(aT) % 32)
	if aT <= aU {
		goto M
	}
	t = 374761393
k:
	bg = (int32(uint32(t)>>15) ^ t) * -2048144777
	bh = (int32(uint32(bg)>>13) ^ bg) * -1028477379
	g = int32(uint32(bh)>>16) ^ bh
t:
	aK = *(*float64)(unsafe.Add(a, uint32(l1)))
	e = base.I32_trunc_sat_f64_u(aK)
	if e == 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	f = c + e
	G = int32(*(*uint16)(unsafe.Add(a, uint32(f)+6)))
	if G != 0 {
		goto N
	}
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aF
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = aK
	cY = *(*int32)(unsafe.Add(a, uint32(f)))
	ak = cY * 20
	u = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bi = ak + u
	if B != 5 {
		goto O
	}
	if ak < 1 {
		goto a
	}
	bj = base.I32_trunc_sat_f64_u(i)
	bk = 2147483647
	if uint32(bj) < uint32(bk) {
		goto P
	}
	bl = bk
Q:
	H = u
R:
	bm = c + H
	cZ = *(*int32)(unsafe.Add(a, uint32(bm+4)))
	if cZ != bl {
		goto S
	}
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(bm+18))))
	if c0&255 == 5 {
		n = H
		goto f
	}
S:
	bn = H + 20
	if bn < bi {
		H = bn
		goto R
	}
a:
	eD = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = eD
	ct = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ct
	bT = base.I32_wrap_i64(ct)
	if bT == 7 {
		goto u
	}
	if bT != 33 {
		goto T
	}
	eE = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = eF
	Fn782(m, b+512, b+64)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto b
	}
	cu = *(*int64)(unsafe.Add(a, uint32(b)+520))
	if 1 < uint64(cu+-1) {
		goto U
	}
	cD = *(*float64)(unsafe.Add(a, uint32(b)+512))
	cE = float64(0)
	W = base.F64_convert_i32_u(base.F64_gt(cD, cE) | base.F64_lt(cD, cE) ^ 1)
l:
	if base.F64_ne(W, float64(0)) != 0 {
		goto I
	}
V:
	eK = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = eN
	dy = *(*int32)(unsafe.Add(a, _consts[0]))
	dz = Fn710(m, b+16, b, g, j)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto b
	}
	y = dy
	p = dz
v:
	b1 = y + e
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)+12))
	aI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	cM = *(*float64)(unsafe.Add(a, uint32(l3)))
	dR = int32(*(*uint16)(unsafe.Add(a, uint32(b1)+6)))
	if dR != 0 {
		goto W
	}
	b3 = y + b2 + p*20
	*(*uint8)(unsafe.Add(a, uint32(b3)+17)) = uint8(aI)
	*(*float64)(unsafe.Add(a, uint32(b3)+8)) = cM
X:
	if uint32(base.I32_wrap_i64(aI)) < 3 {
		goto c
	}
	if e == 0 {
		goto c
	}
	dS = 0
	b6 = *(*int32)(unsafe.Add(a, _consts[40]))
	if b6 == dS {
		goto c
	}
	b7 = int32(uint32(e) >> 4)
	if uint32(e) < uint32(b6) {
		goto Y
	}
	dT = *(*int32)(unsafe.Add(a, _consts[41]))
	b8 = int32(uint32(e) >> 5)
	b9 = dT + b8&134217472 + b8&224
	eX = *(*int64)(unsafe.Add(a, uint32(b9)))
	eY = *(*int64)(unsafe.Add(a, uint32(b9)+16))
	if eX&(int64(1)<<(uint(base.I64_extend_i32_u(b7))%64))&(eY^-1) == 0 {
		goto Z
	}
Y:
	dU = *(*int32)(unsafe.Add(a, _consts[42]))
	dV = 1
	*(*uint8)(unsafe.Add(a, uint32(dU+int32(uint32(e)>>9)))) = uint8(dV)
Z:
	dW = *(*int32)(unsafe.Add(a, _consts[7]))
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(dW+b7))))
	if ca == 7 {
		goto c
	}
	if ca == 246 {
		goto c
	}
	dX = 7
	dY = *(*int32)(unsafe.Add(a, _consts[75]))
	aC = int32(uint32(e) >> 13)
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(dY+aC))))
	switch dZ + -1 {
	case 0:
		goto aa
	case 1:
		goto ab
	default:
	}
c:
	if j&8 != 0 {
		goto h
	}
	cc = int32(uint32(g)>>3) & 252
	d7 = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[77]))) = int32(int64(d7) | int64(int32(1)<<(uint(g)%32)))
	goto h
r:
	es = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = es
	et = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = et
	Fn653(m, b+512, b+256)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto b
	}
	aE = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = aE
	eu = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(l1))) = eu
	if base.I32_wrap_i64(aE) != 7 {
		goto h
	}
	aF = aE
	goto q
E:
	if base.I32_wrap_i64(cf) != 195 {
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = cf
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = cA
	cR = *(*int32)(unsafe.Add(a, uint32(aN+base.I32_trunc_sat_f64_u(cA))))
	if cR != 6 {
		goto m
	}
	cl = 195
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = cl
	eh = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ei
	cm = 4644055640749113344
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = cm
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cm
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cl
	cS = Fn2075(m, b+352, b+336)
	a = m.M
	if cS == 0 {
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = base.F64_convert_i32_s(aP)
	goto g
b:
	return
F:
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = base.F64_convert_i32_u(aO)
	cB = base.F64_convert_i32_s(Y)
	if X != 195 {
		goto ac
	}
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = cB
	ch = 195
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ch
	ci = 1
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ci
	ed = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ed
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ch
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ci
	ee = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ee
	Fn688(m, b+496, b+384, b+368)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto b
	}
	goto g
ac:
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = cB
	cj = 67
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = cj
	ck = 1
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ck
	ef = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ef
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = cj
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ck
	eg = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = eg
	Fn688(m, b+496, b+416, b+400)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto b
	}
	goto g
m:
	cn = 0
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = cn
	goto g
j:
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = base.F64_convert_i32_s(j)
	if base.I32_wrap_i64(U) == 1 {
		goto ad
	}
	cC = float64(4)
ae:
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = cC
	V = 1
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = V
	eq = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = er
	cU = Fn2088(m, b+288, b+272)
	a = m.M
	switch cU {
	case 0, 2:
		goto d
	default:
		goto h
	}
s:
	if Z != aR {
		goto d
	}
	e1 = *(*float64)(unsafe.Add(a, uint32(b)+512))
	if aQ != base.I32_trunc_sat_f64_u(e1) {
		goto d
	}
	goto j
G:
	eo = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if ep != 1 {
		goto d
	}
	e0 = *(*float64)(unsafe.Add(a, uint32(b)+512))
	if base.F64_ne(aJ, e0) != 0 {
		goto d
	}
	goto j
ad:
	cC = float64(0)
	goto ae
J:
	l = aa
	goto K
L:
	ah = ab + l
	if ab < 4 {
		ai = 374761393
		F = l
		goto af
	}
	ba = 374761393
	E = l
ag:
	bb = E + 4
	cW = *(*int32)(unsafe.Add(a, uint32(C+4+E)))
	bc = base.I32_rotl(cW*-1028477379+ba, int32(17)) * 668265263
	if E+8 <= ah {
		ba = bc
		E = bb
		goto ag
	}
	ai = bc
	F = bb
af:
	if ah == F {
		aj = ai
		goto ah
	}
	cX = *(*int32)(unsafe.Add(a, uint32(C+F)+4))
	bd = -1
	aj = base.I32_rotl(cX&int32(int64(bd<<(uint((ah-F)<<3)%32))^int64(bd))*-1028477379+ai, int32(17)) * 668265263
ah:
	be = (int32(uint32(aj)>>15) ^ aj) * -2048144777
	bf = (int32(uint32(be)>>13) ^ be) * -1028477379
	g = int32(uint32(bf)>>16) ^ bf
	goto t
M:
	aV = aU + l
	aW = 0
	ac = aW
	ad = 374761393
	r = l + 2
	aX = aW
ai:
	aY = int32(*(*uint16)(unsafe.Add(a, uint32(C+r+2))))
	aZ = int32(int64(aY&255<<(uint(ac)%32)) | int64(aX))
	a0 = ac + 8
	if a0 != 32 {
		D = a0
		s = ad
		ae = aZ
		goto aj
	}
	a1 = 0
	D = a1
	s = base.I32_rotl(aZ*-1028477379+ad, int32(17)) * 668265263
	ae = a1
aj:
	a2 = int32(uint32(aY) >> 8)
	if a2 == 0 {
		af = D
		ag = ae
		goto ak
	}
	a3 = int32(int64(a2<<(uint(D)%32)) | int64(ae))
	a4 = D + 8
	if a4 == 32 {
		goto al
	}
	af = a4
	ag = a3
ak:
	if aV <= r {
		goto am
	}
	a7 = af
	a8 = s
	a9 = ag
an:
	ac = a7
	ad = a8
	r = r + 2
	aX = a9
	goto ai
am:
	if af == 0 {
		t = s
		goto k
	}
	t = base.I32_rotl(ag*-1028477379+s, int32(17)) * 668265263
	goto k
al:
	a5 = base.I32_rotl(a3*-1028477379+s, int32(17)) * 668265263
	a6 = 0
	if r < aV {
		a7 = a6
		a8 = a5
		a9 = a6
		goto an
	}
	t = a5
	goto k
i:
	dB = *(*int32)(unsafe.Add(a, _consts[10]))
	o = int32(*(*uint16)(unsafe.Add(a, uint32(f)+6)))
	if o != 0 {
		goto ao
	}
	bU = f + 12
ap:
	dC = *(*int32)(unsafe.Add(a, uint32(bU)))
	h = R + -1
	if o != 0 {
		goto aq
	}
	bV = 20
ar:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(c+dC+h*bV+16))))
	if az&2 != 0 {
		aB = o
		goto n
	}
	if az&5 != j&7 {
		goto e
	}
	if az&8 != 0 {
		aB = o
		goto n
	}
	if j&8 != 0 {
		goto e
	}
	bW = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if o != 0 {
		goto as
	}
	S = b + 512
	dD = m.G0
	d = dD - 48
	m.G0 = d
	dE = *(*int32)(unsafe.Add(a, _consts[0]))
	bX = dE + (bW + h*20)
	cH = *(*float64)(unsafe.Add(a, uint32(bX)+8))
	z = int64(*(*uint8)(unsafe.Add(a, uint32(bX)+17)))
	if z != 58 {
		goto at
	}
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = z
	*(*float64)(unsafe.Add(a, uint32(d)+16)) = cH
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = z
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = z
	cv = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = cv
	*(*int64)(unsafe.Add(a, uint32(d))) = cv
	Fn2072(m, d+32, d)
	a = m.M
	eO = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(S)+8)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(S))) = eP
au:
	m.G0 = d + 48
av:
	cw = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = cx
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cx
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cw
	eR = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = eS
	Fn597(m, b+448, b+128, b+112)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto b
	}
	cy = *(*int64)(unsafe.Add(a, uint32(b)+456))
	if 1 < uint64(cy+-1) {
		goto aw
	}
	cI = *(*float64)(unsafe.Add(a, uint32(b)+448))
	cJ = float64(0)
	if base.F64_gt(cI, cJ)|base.F64_lt(cI, cJ) == 1 {
		goto w
	}
	goto e
ax:
	R = au + 1
	goto i
x:
	if ax != 0 {
		R = ax
		goto i
	}
	goto a
y:
	if base.F64_lt(q, float64(0)) != 0 {
		goto ay
	}
	bR = 2147483647
az:
	if base.F64_ne(q, q) != 0 {
		goto aA
	}
	bS = bR
aB:
	ax = bS
	goto x
N:
	if B != 5 {
		goto aC
	}
	bG = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	if bG == 0 {
		goto a
	}
	dg = 0
	dh = *(*int32)(unsafe.Add(a, _consts[10]))
	di = *(*int32)(unsafe.Add(a, uint32(c+dh+G*24)+8))
	au = dg
	N = di + c + 17
aD:
	dj = *(*int32)(unsafe.Add(a, uint32(N+-5)))
	if dj != base.I32_trunc_sat_f64_u(i) {
		goto aE
	}
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if dk&255 == 5 {
		goto ax
	}
aE:
	bH = au + 1
	if bG != bH {
		au = bH
		N = N + 12
		goto aD
	}
	goto a
f:
	if n == 0 {
		goto a
	}
	df = *(*int32)(unsafe.Add(a, uint32(f)+12))
	q = base.F64_add(base.F64_div(base.F64_convert_i32_s(n-df), float64(20)), float64(1))
	if base.F64_gt(q, float64(-2.147483649e+09)) == 0 {
		goto y
	}
	if base.F64_lt(q, float64(2.147483648e+09)) == 0 {
		goto y
	}
	ax = base.I32_trunc_sat_f64_s(q)
	goto x
O:
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if bo&8 != 0 {
		goto aF
	}
	if ak < 1 {
		goto a
	}
	v = u
aG:
	al = c + v
	c1 = *(*int32)(unsafe.Add(a, uint32(al)))
	if c1 != g {
		goto aH
	}
	bp = *(*int32)(unsafe.Add(a, uint32(al+4)))
	if bp == base.I32_trunc_sat_f64_u(i) {
		n = v
		goto f
	}
	cp = int64(*(*uint8)(unsafe.Add(a, uint32(al+18))))
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = base.F64_convert_i32_s(bp)
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cp
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = cp
	ev = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ew
	c2 = Fn2075(m, b+160, b+144)
	a = m.M
	if c2 != 0 {
		n = v
		goto f
	}
aH:
	bq = v + 20
	if bq < bi {
		v = bq
		goto aG
	}
	goto a
P:
	bl = bj
	goto Q
aF:
	if bo&32 == 0 {
		goto aI
	}
	ex = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ey
	br = b + 512
	c3 = 0
	bs = *(*int32)(unsafe.Add(a, _consts[0]))
	e2 = *(*float64)(unsafe.Add(a, uint32(b+208)))
	I = bs + base.I32_trunc_sat_f64_u(e2)
	c4 = *(*int32)(unsafe.Add(a, uint32(I)+12))
	am = bs + c4
	an = int32(*(*uint8)(unsafe.Add(a, uint32(am)+19)))
	J = an & 31
	bt = *(*int32)(unsafe.Add(a, uint32(I)))
	bu = int32(1) << (uint(an) % 32)
	if bu < 16 {
		K = c3
		goto z
	}
	if 15 < uint32(J) {
		goto aJ
	}
	A = base.F64_convert_i32_u(int32(5) << (uint(J) % 32))
aK:
	if base.F64_gt(A, float64(-2.147483649e+09)) == 0 {
		goto A
	}
	if base.F64_lt(A, float64(2.147483648e+09)) == 0 {
		goto A
	}
	K = base.I32_trunc_sat_f64_s(A)
z:
	ao = int32(int64(am) + int64(int32(20)<<(uint(an)%32)))
	if K == 0 {
		goto aL
	}
	base.MemoryFill(m, ao, int32(0), K)
aL:
	if bt < 1 {
		goto aM
	}
	L = 0
aN:
	c6 = *(*int32)(unsafe.Add(a, uint32(am+L*20)))
	bv = c6
aO:
	w = bv & int32(int64(int32(2)<<(uint(J)%32))+int64(int32(-1)))
	if bu < 32769 {
		goto aP
	}
	bw = 2
	bx = ao + int32(uint32(w)>>(uint(bw)%32))*20 + w<<(uint(bw)%32)&12
	c7 = *(*int32)(unsafe.Add(a, uint32(bx)))
	if c7 != 0 {
		goto B
	}
	by = L + 1
	*(*int32)(unsafe.Add(a, uint32(bx))) = by
	ap = by
aQ:
	if ap != bt {
		L = ap
		goto aN
	}
aM:
	cq = 0
	*(*int64)(unsafe.Add(a, uint32(br))) = cq
	*(*int64)(unsafe.Add(a, uint32(br)+8)) = cq
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(I)+4)))
	da = c9 & 223
	*(*uint8)(unsafe.Add(a, uint32(I)+4)) = uint8(da)
aI:
	bB = c + u
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(bB)+19)))
	bC = int32(int64(bB) + int64(int32(20)<<(uint(aq)%32)))
	bD = g
aR:
	x = bD & int32(int64(int32(2)<<(uint(aq)%32))+int64(int32(-1)))
	if int32(1)<<(uint(aq)%32) < 32769 {
		goto aS
	}
	bE = 2
	db = *(*int32)(unsafe.Add(a, uint32(bC+int32(uint32(x)>>(uint(bE)%32))*20+x<<(uint(bE)%32)&12)))
	ar = db
aT:
	if ar == 0 {
		goto a
	}
	as = u + -20 + ar*20
	at = c + as
	dd = *(*int32)(unsafe.Add(a, uint32(at)))
	if dd != g {
		goto aU
	}
	bF = *(*int32)(unsafe.Add(a, uint32(at)+4))
	if bF == base.I32_trunc_sat_f64_u(i) {
		n = as
		goto f
	}
	cr = int64(*(*uint8)(unsafe.Add(a, uint32(at)+18)))
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = base.F64_convert_i32_s(bF)
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cr
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = cr
	ez = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = eA
	de = Fn2075(m, b+192, b+176)
	a = m.M
	if de != 0 {
		n = as
		goto f
	}
aU:
	bD = x + 1
	goto aR
A:
	c5 = Fn1972(m, A)
	a = m.M
	K = c5
	goto z
aJ:
	A = base.F64_convert_i32_s(int32(10) << (uint(J) % 32))
	goto aK
aV:
	bA = L + 1
	*(*uint16)(unsafe.Add(a, uint32(bz))) = uint16(bA)
	ap = bA
	goto aQ
B:
	bv = w + 1
	goto aO
aP:
	bz = ao + w>>3*20 + w<<1&14
	c8 = int32(*(*uint16)(unsafe.Add(a, uint32(bz))))
	if c8 == 0 {
		goto aV
	}
	goto B
aS:
	dc = int32(*(*uint16)(unsafe.Add(a, uint32(bC+x>>3*20+x<<1&14))))
	ar = dc
	goto aT
aC:
	if G == 1 {
		goto a
	}
	bI = *(*int32)(unsafe.Add(a, _consts[10]))
	bJ = G * 24
	bK = bI + bJ
	bL = c + bK
	O = int32(*(*uint16)(unsafe.Add(a, uint32(bL)+6)))
	if 11 < uint32(O) {
		goto aW
	}
	if O == 0 {
		goto a
	}
	dl = *(*int32)(unsafe.Add(a, uint32(bL)+8))
	av = 0
	aw = c + dl + 8
aX:
	dm = *(*int32)(unsafe.Add(a, uint32(aw)))
	if dm == g {
		goto aY
	}
	bM = av + 1
	if O != bM {
		av = bM
		aw = aw + 12
		goto aX
	}
	goto a
C:
	do = *(*int32)(unsafe.Add(a, uint32(c+bO+bJ)+8))
	bP = c + do + P*12
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	if bQ == base.I32_trunc_sat_f64_u(i) {
		R = P
		goto i
	}
	cs = int64(*(*uint8)(unsafe.Add(a, uint32(bP+5))))
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = base.F64_convert_i32_s(bQ)
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cs
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = cs
	eB = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = eC
	dp = Fn2075(m, b+240, b+224)
	a = m.M
	if dp == 0 {
		goto a
	}
	R = P
	goto i
aY:
	P = av + 1
	bO = bI
	goto C
aW:
	bN = Fn1179(m, bK, O, g)
	a = m.M
	if bN == 0 {
		goto a
	}
	dn = *(*int32)(unsafe.Add(a, _consts[10]))
	P = bN
	bO = dn
	goto C
ay:
	bR = -2147483648
	goto az
aA:
	bS = 0
	goto aB
u:
	dw = *(*int32)(unsafe.Add(a, _consts[0]))
	e3 = *(*float64)(unsafe.Add(a, uint32(b)+496))
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(dw+base.I32_trunc_sat_f64_u(e3))+4)))
	W = base.F64_convert_i32_u(dx & 1)
	goto l
T:
	eI = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = eJ
	Fn653(m, b+496, b+32)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto b
	}
	dv = *(*int32)(unsafe.Add(a, uint32(b)+504))
	if dv != 7 {
		goto V
	}
	goto u
U:
	if base.B2i32(cu == 0) != 0 {
		W = base.F64_convert_i32_u(int32(1))
		goto l
	}
	eG = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = eH
	ay = b + 48
	aG = *(*int64)(unsafe.Add(a, uint32(ay)+8))
	if aG != 1 {
		goto aZ
	}
	cF = *(*float64)(unsafe.Add(a, uint32(ay)))
	cG = float64(0)
	Q = base.F64_gt(cF, cG) | base.F64_lt(cF, cG)
o:
	W = base.F64_convert_i32_u(base.B2i32(Q == 0))
	goto l
aZ:
	aL = *(*float64)(unsafe.Add(a, uint32(ay)))
	if aG&-129 == 67 {
		dr = 0
		ds = *(*int32)(unsafe.Add(a, _consts[0]))
		dt = *(*int32)(unsafe.Add(a, uint32(ds+base.I32_trunc_sat_f64_u(aL))))
		Q = base.B2i32(dt != dr)
		goto o
	}
	if aG == 4 {
		Q = base.F64_ne(aL, float64(0))
		goto o
	}
	Q = base.B2i32(base.I32_trunc_sat_f64_u(aL) != 0)
	goto o
n:
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aF
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = aK
	b0 = aB & 65535
	if b0 == 0 {
		goto a0
	}
	dK = *(*int32)(unsafe.Add(a, _consts[10]))
	dL = *(*int32)(unsafe.Add(a, uint32(c+dK+b0*24)+8))
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(c+dL+h*12+16))))
	if j == dM {
		y = c
		p = h
		goto v
	}
	eV = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = eW
	Fn712(m, b+512, b+80)
	a = m.M
a0:
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if dN&16 == 0 {
		goto a1
	}
	dO = 0
	dP = *(*int32)(unsafe.Add(a, _consts[78]))
	*(*int32)(unsafe.Add(a, _consts[78])) = dP + 1
a1:
	dQ = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*uint8)(unsafe.Add(a, uint32(c+dQ+h*20)+16)) = uint8(j)
	y = c
	p = h
	goto v
ao:
	bU = c + dB + o*24 + 8
	goto ap
aq:
	bV = 12
	goto ar
as:
	bY = c + bW
	bZ = h << 3
	eQ = int64(*(*uint8)(unsafe.Add(a, uint32(bY+h+bZ&-64))))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = eQ
	e4 = *(*float64)(unsafe.Add(a, uint32(bY+bZ+h&-8+8)))
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = e4
	goto av
at:
	*(*int64)(unsafe.Add(a, uint32(S)+8)) = z
	*(*float64)(unsafe.Add(a, uint32(S))) = cH
	goto au
w:
	dJ = int32(*(*uint16)(unsafe.Add(a, uint32(f)+6)))
	aB = dJ
	goto n
aw:
	if cy == 0 {
		goto e
	}
	eT = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = eU
	aA = b + 96
	aH = *(*int64)(unsafe.Add(a, uint32(aA)+8))
	if aH != 1 {
		goto a2
	}
	cK = *(*float64)(unsafe.Add(a, uint32(aA)))
	cL = float64(0)
	T = base.F64_gt(cK, cL) | base.F64_lt(cK, cL)
p:
	if T == 0 {
		goto e
	}
	goto w
a2:
	aM = *(*float64)(unsafe.Add(a, uint32(aA)))
	if aH&-129 == 67 {
		dG = 0
		dH = *(*int32)(unsafe.Add(a, _consts[0]))
		dI = *(*int32)(unsafe.Add(a, uint32(dH+base.I32_trunc_sat_f64_u(aM))))
		T = base.B2i32(dI != dG)
		goto p
	}
	if aH == 4 {
		T = base.F64_ne(aM, float64(0))
		goto p
	}
	T = base.B2i32(base.I32_trunc_sat_f64_u(aM) != 0)
	goto p
W:
	b4 = y + b2
	b5 = p << 3
	*(*float64)(unsafe.Add(a, uint32(b4+b5+p&-8+8))) = cM
	*(*uint8)(unsafe.Add(a, uint32(b4+p+b5&-64))) = uint8(aI)
	goto X
D:
	d6 = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*uint8)(unsafe.Add(a, uint32(d6+int32(uint32(e)>>4)))) = uint8(dX)
	goto c
ab:
	if e&8191 != 0 {
		goto c
	}
	goto D
aa:
	d0 = 0
	d1 = *(*int32)(unsafe.Add(a, _consts[76]))
	aD = d1 + aC*12
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(aD)+2)))
	if d2&8 == d0 {
		cb = aC
		goto a3
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	cb = d3
a3:
	d4 = int32(*(*uint16)(unsafe.Add(a, uint32(aD))))
	d5 = base.I32_rem_u_s(e-cb<<13, d4)
	if d5 == 0 {
		goto D
	}
	goto c
	goto c
}
func Fn761(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, a4, g, fa, fb, fc, fd, fe, ci, ff, fg, fh, cj, ck, fi, fj int64
	var cl, fk, fl, cm, fm, fn, fo, fp, fq, fr, fs, ft, fu, fv, cn, fw int64
	var fx, co, a5, fy, fz, cp, cq, a6, cr, a7, cs, ct, ad, cu, cv, cw int64
	var fA, fB, fC, cx, a8, fD, fE, cy, cz, a9, cA, ba, cB, cC, ae, cD int64
	var cE, cF, fF, cG, cH, cI, fG, cJ, fH, fI, fJ, fK, fL, fM, fN, fO int64
	var fP, fQ, cK, fR, fS, fT, fU, fV, fW, fX, fY, fZ, f0, cL, bb, f1 int64
	var f2, cM, cN, bc, cO, bd, cP, cQ, af, cR, cS, cT, f3, f4, f5, cU int64
	var be, f6, f7, cV, cW, bf, cX, bg, cY, cZ, ag, c0, c1, c2, f8, c3 int64
	var n, c4, f9, ga, gb, gc, gd, c5, ge, gf, gg, gh, c6, bh, gi, gj int64
	var c7, c8, bi, c9, bj, da, db, ah, dc, dd, de, gk, gl, gm, df, bk int64
	var gn, gp, dg, dh, bl, di, bm, dj, dk, ai, dl, dm, dn, gq, do, o int64
	var dp, gr, gs, gt, gu, gv, dq, gw, gx, gy, gz, L int64
	var gA, b, bn, gB, dr, gC, gD, gE, ds, dt, gF, du, aj, gG, ak, al int32
	var dv, N, dw, dx, O, bo, gH, bp, bq, gI, dy, dz, gJ, gK, gL, gM int32
	var c, br, bs, dA, dB, gN, dC, am, gO, an, ao, dD, P, dE, dF, Q int32
	var bt, gP, bu, bv, gQ, dG, f, dH, dI, bw, dJ, dK, bx, by, ap, dL int32
	var aq, ar, dM, gR, dN, dO, bz, as, gS, gT, gU, gV, h, dP, dQ, at int32
	var dR, dS, dT, au, gW, w, R, gX, gY, gZ, bA, g0, av, bB, x, g1 int32
	var g2, g3, g4, g5, bC, g6, g7, g8, g9, dU, aw, bD, y, ha, hb, hc int32
	var hd, he, z, S, hf, hg, hh, bE, hi, ax, bF, A, hj, hk, hl, hm int32
	var hn, bG, ho, hp, hq, hr, T, dV, ay, bH, az, dW, B, hs, bI, ht int32
	var dX, dY, aA, hu, dZ, d0, hv, d1, aB, hw, aC, aD, d2, U, d3, d4 int32
	var V, bJ, hx, bK, bL, hy, d5, bM, hz, bN, aE, C, d6, d7, hA, D int32
	var W, hB, hC, hD, bO, hE, d8, bP, aF, hF, hG, d9, hH, hI, hJ, hK int32
	var ea, eb, bQ, aG, hL, hM, hN, ec, hO, E, X, hP, hQ, hR, bR, hS int32
	var ed, bS, aH, hT, hU, ee, hV, hW, hX, hY, F, ef, eg, bT, p, Y int32
	var eh, q, Z, hZ, h0, h1, ei, h2, ej, bU, aI, ek, el, h3, h4, em int32
	var en, eo, h5, G, aa, h6, h7, h8, bV, h9, ep, bW, aJ, ia, ib, eq int32
	var ic, id, ie, ig, er, es, bX, aK, ih, ii, ij, et, ik, H, ab, il int32
	var im, in, bY, io, eu, bZ, aL, ip, iq, ev, ir, is, it, iu, I, ew int32
	var ex, ey, b0, b1, ez, aM, r, s, b2, eA, b3, aN, aO, aP, iv, eB int32
	var iw, eC, ix, iy, b4, b5, b6, b7, eD, iz, eE, eF, t, u, iA, iB int32
	var iC, eG, iD, eH, b8, v, iE, eI, eJ, b9, ca, eK, aQ, aR, aS, iF int32
	var eL, iG, eM, iH, iI, cb, cc, cd, ce, eN, iJ, eO, eP, eQ, eR int32
	var iK, eS, aT, iL, aU, i, eT, iM, J, cf, eU, eV, aV, eW, eX, d float64
	var eY, iN, aW, iO, aX, j, k, K, cg, eZ, aY, e0, ch, iP, aZ, iQ float64
	var a0, l, e1, a1, e2, e3, e4, e5, a2, iR, e6, e7, e8, a3, iS, iT float64
	var e9, ac float64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = gY, g6, g9, hg, ho, hr, hC, hH, hK, hQ, hV, hY, h7, ic, ig, im
	_, _ = ir, iu
	e = 0
	gA = m.G0
	b = gA - 528
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = e
	a4 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if a4 == e {
		goto u
	}
	if a4 != 7 {
		goto Z
	}
	iK = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(iK) == 0 {
		goto u
	}
Z:
	bn = base.I32_wrap_i64(a4)
	if uint32(bn+-1) < 2 {
		goto v
	}
	if bn == 195 {
		goto v
	}
	if bn != 67 {
		goto aa
	}
v:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = g
	fa = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = fb
	Fn1124(m, b+480, b+320, b+304, b+288)
	a = m.M
	gB = m.ExcPending
	if gB != 0 {
		goto a
	}
ab:
	fe = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = fe
	ci = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ci
	eS = *(*float64)(unsafe.Add(a, uint32(b)+464))
	dr = base.I32_wrap_i64(ci)
	if dr != 72 {
		goto ac
	}
	gC = *(*int32)(unsafe.Add(a, _consts[0]))
	gD = *(*int32)(unsafe.Add(a, uint32(gC+base.I32_trunc_sat_f64_u(eS))))
	d = base.F64_convert_i32_u(gD)
b:
	cm = 195
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = cm
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = 4674799085373358080
	gL = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if gL == 0 {
		goto ad
	}
	fm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if fm&4294967167 != 67 {
		goto ae
	}
	fn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = fo
af:
	fr = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = fs
ad:
	eY = float64(0)
	if base.F64_eq(d, eY) != 0 {
		L = cm
		ac = eY
		goto c
	}
	if base.F64_gt(d, float64(2.147483647e+09)) != 0 {
		goto ag
	}
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	iN = *(*float64)(unsafe.Add(a, uint32(b)+448))
	br = base.I32_trunc_sat_f64_u(iN)
	bs = c + br
	dA = *(*int32)(unsafe.Add(a, uint32(bs)))
	if dA != -1 {
		f = dA
		goto ah
	}
	ft = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = fu
	dB = b + 192
	aW = float64(0)
	gN = 0
	dC = *(*int32)(unsafe.Add(a, _consts[0]))
	iO = *(*float64)(unsafe.Add(a, uint32(dB)))
	am = dC + base.I32_trunc_sat_f64_u(iO)
	gO = *(*int32)(unsafe.Add(a, uint32(am)+4))
	an = *(*int32)(unsafe.Add(a, uint32(am)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(dC+(gO-an)+-4)))
	if ao < gN {
		j = aW
		goto d
	}
	dD = *(*int32)(unsafe.Add(a, uint32(am)))
	if -1 < dD {
		bv = dD
		goto w
	}
	fv = *(*int64)(unsafe.Add(a, uint32(dB)+8))
	P = base.I32_wrap_i64(fv)
	if 83 <= P {
		goto ai
	}
	Q = 1
j:
	bt = *(*int32)(unsafe.Add(a, uint32(am)+12))
	if -1 < bt {
		goto aj
	}
	if ao < an {
		j = aW
		goto d
	}
	aX = base.F64_floor(base.F64_div(base.F64_convert_i32_s(ao-an), base.F64_convert_i32_u(Q)))
	if base.F64_gt(aX, float64(-2.147483649e+09)) == 0 {
		goto x
	}
	if base.F64_lt(aX, float64(2.147483648e+09)) == 0 {
		goto x
	}
	bu = base.I32_trunc_sat_f64_s(aX)
ak:
	if bu < 0 {
		j = aW
		goto d
	}
	bv = bu
w:
	j = base.F64_convert_i32_u(bv)
d:
	if base.F64_gt(j, float64(-2.147483649e+09)) == 0 {
		goto y
	}
	if base.F64_lt(j, float64(2.147483648e+09)) == 0 {
		goto y
	}
	dG = base.I32_trunc_sat_f64_s(j)
al:
	f = dG
ah:
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = 1
	if base.F64_gt(d, float64(1)) != 0 {
		goto am
	}
	k = float64(0)
an:
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = k
	if base.F64_gt(k, float64(-2.147483649e+09)) == 0 {
		goto z
	}
	if base.F64_lt(k, float64(2.147483648e+09)) == 0 {
		goto z
	}
	bw = base.I32_trunc_sat_f64_s(k)
ao:
	cn = int64(*(*uint32)(unsafe.Add(a, uint32(b)+456)))
	if base.F64_gt(d, float64(-2.147483649e+09)) == 0 {
		goto A
	}
	if base.F64_lt(d, float64(2.147483648e+09)) == 0 {
		goto A
	}
	bx = base.I32_trunc_sat_f64_s(d)
ap:
	by = 0
	if by < bx {
		goto aq
	}
	ap = by
ar:
	dL = 4
	if dL < ap {
		goto as
	}
	aq = dL
at:
	if 16777217 <= ap {
		goto au
	}
	ar = aq << 3
	dM = ar + 16
	if uint32(dM) < 8193 {
		goto av
	}
	gR = Fn1985(m, dM, 72)
	a = m.M
	h = gR
B:
	dP = 0
	dQ = *(*int32)(unsafe.Add(a, _consts[0]))
	at = dQ + h
	*(*int32)(unsafe.Add(a, uint32(at)+12)) = dP
	*(*int32)(unsafe.Add(a, uint32(at)+8)) = aq
	dR = h + 16
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = dR
	*(*int32)(unsafe.Add(a, uint32(at))) = by
	if ar == dP {
		goto aw
	}
	base.MemoryFill(m, dQ+dR, int32(0), ar)
aw:
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = base.F64_convert_i32_u(h)
	K = base.F64_mul(d, float64(4))
	if base.F64_gt(K, float64(-2.147483649e+09)) == 0 {
		goto C
	}
	if base.F64_lt(K, float64(2.147483648e+09)) == 0 {
		goto C
	}
	au = base.I32_trunc_sat_f64_s(K)
ax:
	if uint32(au) < 8193 {
		goto ay
	}
	gW = m.G0
	w = gW - 32
	m.G0 = w
	R = au
D:
	gX = *(*int32)(unsafe.Add(a, _consts[40]))
	if gX != 0 {
		goto az
	}
	Fn1987(m)
	a = m.M
	goto D
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = L
	*(*float64)(unsafe.Add(a, uint32(l0))) = ac
	m.G0 = b + 528
	return
aA:
	em = C << 1
	en = em + 6
	if uint32(en) < 8193 {
		goto aB
	}
	eo = 67
	h5 = m.G0
	G = h5 - 32
	m.G0 = G
	aa = en
E:
	h6 = *(*int32)(unsafe.Add(a, _consts[40]))
	if h6 != 0 {
		goto aC
	}
	Fn1987(m)
	a = m.M
	goto E
u:
	Fn1983(m, 42, 5024)
	a = m.M
	h4 = m.ExcPending
	if h4 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	fc = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = fd
	goto ab
a:
	return
ac:
	if 11 < uint32(dr+-80) {
		goto aD
	}
	gE = *(*int32)(unsafe.Add(a, _consts[0]))
	ds = *(*int32)(unsafe.Add(a, uint32(gE+base.I32_trunc_sat_f64_u(eS))))
	if ds != -1 {
		dz = ds
		goto aE
	}
	ff = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = fg
	dt = b + 224
	aT = float64(0)
	gF = 0
	du = *(*int32)(unsafe.Add(a, _consts[0]))
	iL = *(*float64)(unsafe.Add(a, uint32(dt)))
	aj = du + base.I32_trunc_sat_f64_u(iL)
	gG = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	al = *(*int32)(unsafe.Add(a, uint32(du+(gG-ak)+-4)))
	if al < gF {
		i = aT
		goto e
	}
	dv = *(*int32)(unsafe.Add(a, uint32(aj)))
	if -1 < dv {
		bq = dv
		goto F
	}
	fh = *(*int64)(unsafe.Add(a, uint32(dt)+8))
	N = base.I32_wrap_i64(fh)
	if 83 <= N {
		goto aF
	}
	O = 1
k:
	bo = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	if -1 < bo {
		goto aG
	}
	if al < ak {
		i = aT
		goto e
	}
	aU = base.F64_floor(base.F64_div(base.F64_convert_i32_s(al-ak), base.F64_convert_i32_u(O)))
	if base.F64_gt(aU, float64(-2.147483649e+09)) == 0 {
		goto G
	}
	if base.F64_lt(aU, float64(2.147483648e+09)) == 0 {
		goto G
	}
	bp = base.I32_trunc_sat_f64_s(aU)
aH:
	if bp < 0 {
		i = aT
		goto e
	}
	bq = bp
F:
	i = base.F64_convert_i32_u(bq)
e:
	if base.F64_gt(i, float64(-2.147483649e+09)) == 0 {
		goto H
	}
	if base.F64_lt(i, float64(2.147483648e+09)) == 0 {
		goto H
	}
	dy = base.I32_trunc_sat_f64_s(i)
aI:
	dz = dy
aE:
	d = base.F64_convert_i32_s(dz)
	goto b
aD:
	cj = 4644055640749113344
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = cj
	ck = 195
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ck
	fi = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = fj
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cj
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ck
	Fn647(m, b+512, b+272, b+256)
	a = m.M
	gJ = m.ExcPending
	if gJ != 0 {
		goto a
	}
	eT = *(*float64)(unsafe.Add(a, uint32(b)+512))
	cl = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = cl
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = eT
	if base.I32_wrap_i64(cl) == 1 {
		J = eT
		goto aJ
	}
	fk = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = fl
	Fn740(m, b+512, b+240)
	a = m.M
	gK = m.ExcPending
	if gK != 0 {
		goto a
	}
	iM = *(*float64)(unsafe.Add(a, uint32(b)+512))
	J = iM
aJ:
	cf = float64(0)
	if base.F64_gt(J, cf)|base.F64_lt(J, cf) != 1 {
		d = cf
		goto b
	}
	if base.F64_eq(base.F64_abs(J), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		aV = J
		goto aK
	}
	eU = float64(0)
	eV = base.F64_trunc(J)
	if base.F64_eq(eV, eU) != 0 {
		d = eU
		goto b
	}
	aV = eV
aK:
	eW = float64(0)
	if base.F64_le(aV, eW) != 0 {
		d = eW
		goto b
	}
	eX = float64(9.007199254740991e+15)
	if base.F64_gt(aV, eX) != 0 {
		d = eX
		goto b
	}
	d = aV
	goto b
aF:
	if !(85 <= uint32(N)) {
		O = 2
		goto k
	}
	if !(87 <= uint32(N)) {
		O = 4
		goto k
	}
	if N == 90 {
		goto aL
	}
	dw = 8
aM:
	if N == 89 {
		goto aN
	}
	dx = dw
aO:
	O = dx
	goto k
aL:
	dw = 4
	goto aM
aN:
	dx = 2
	goto aO
G:
	gH = Fn1972(m, aU)
	a = m.M
	bp = gH
	goto aH
aG:
	if bo*O+ak <= al {
		bq = bo
		goto F
	}
	i = aT
	goto e
H:
	gI = Fn1972(m, i)
	a = m.M
	dy = gI
	goto aI
ae:
	fp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = fq
	Fn566(m, b+512, b+208)
	a = m.M
	gM = m.ExcPending
	if gM != 0 {
		goto a
	}
	goto af
ag:
	Fn1983(m, 45, 33232)
	a = m.M
	h3 = m.ExcPending
	if h3 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	if !(85 <= uint32(P)) {
		Q = 2
		goto j
	}
	if !(87 <= uint32(P)) {
		Q = 4
		goto j
	}
	if P == 90 {
		goto aP
	}
	dE = 8
aQ:
	if P == 89 {
		goto aR
	}
	dF = dE
aS:
	Q = dF
	goto j
aP:
	dE = 4
	goto aQ
aR:
	dF = 2
	goto aS
x:
	gP = Fn1972(m, aX)
	a = m.M
	bu = gP
	goto ak
aj:
	if bt*Q+an <= ao {
		bv = bt
		goto w
	}
	j = aW
	goto d
y:
	gQ = Fn1972(m, j)
	a = m.M
	dG = gQ
	goto al
am:
	k = base.F64_mul(base.F64_add(d, float64(-1)), base.F64_convert_i32_s(f))
	goto an
z:
	if base.F64_lt(k, float64(0)) != 0 {
		goto aT
	}
	dH = 2147483647
aU:
	if base.F64_ne(k, k) != 0 {
		goto aV
	}
	dI = dH
aW:
	bw = dI
	goto ao
aT:
	dH = -2147483648
	goto aU
aV:
	dI = 0
	goto aW
A:
	if base.F64_lt(d, float64(0)) != 0 {
		goto aX
	}
	dJ = 2147483647
aY:
	if base.F64_ne(d, d) != 0 {
		goto aZ
	}
	dK = dJ
a0:
	bx = dK
	goto ap
aX:
	dJ = -2147483648
	goto aY
aZ:
	dK = 0
	goto a0
aq:
	ap = bx
	goto ar
as:
	aq = ap
	goto at
au:
	Fn2052(m, base.I64_extend_i32_u(aq))
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
av:
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ar+23)>>3))+uint32(_consts[79]))))
	dO = int32(*(*uint16)(unsafe.Add(a, uint32(dN<<1)+uint32(_consts[4]))))
	bz = dN * 12
	as = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[5])))
	gS = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[6])))
	if !(uint32(gS) <= uint32(as)) {
		*(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[5]))) = as + dO
		gT = *(*int32)(unsafe.Add(a, _consts[7]))
		gU = 72
		*(*uint8)(unsafe.Add(a, uint32(gT+int32(uint32(as)>>4)))) = uint8(gU)
		h = as
		goto B
	}
	gV = Fn1985(m, dO, 72)
	a = m.M
	h = gV
	goto B
C:
	if base.F64_lt(K, float64(0)) != 0 {
		goto a1
	}
	dS = 2147483647
a2:
	if base.F64_ne(K, K) != 0 {
		goto a3
	}
	dT = dS
a4:
	au = dT
	goto ax
a1:
	dS = -2147483648
	goto a2
a3:
	dT = 0
	goto a4
f:
	if cn == 195 {
		goto a5
	}
	cg = float64(0)
a6:
	dV = 2147483647
	if uint32(T) < uint32(dV) {
		goto a7
	}
	ay = dV
a8:
	if base.F64_gt(d, float64(0)) == 0 {
		e3 = cg
		C = bw
		goto a9
	}
	bH = 0
	eZ = float64(0)
	aY = cg
	az = bw
ba:
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = eZ
	cG = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cH
	cI = 1
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cI
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cH
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cG
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cI
	fG = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = fG
	dW = bH + 1
	if dW < bH {
		goto bb
	}
	B = dW
bc:
	Fn648(m, b+512, b+176, b+160)
	a = m.M
	hs = m.ExcPending
	if hs != 0 {
		goto a
	}
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+520))
	bI = base.I32_wrap_i64(cJ)
	if bI != 0 {
		goto bd
	}
	bN = 0
	a1 = aY
	aE = az
I:
	*(*int32)(unsafe.Add(a, uint32(c+ay+B<<2+-4))) = bN
	e2 = base.F64_convert_i32_s(B)
	if base.F64_gt(d, e2) != 0 {
		bH = B
		eZ = e2
		aY = a1
		az = aE
		goto ba
	}
	e3 = a1
	C = aE
a9:
	if base.F64_eq(e3, float64(0)) != 0 {
		goto aA
	}
	d6 = C + 6
	if uint32(d6) < 8193 {
		goto be
	}
	d7 = 195
	hA = m.G0
	D = hA - 32
	m.G0 = D
	W = d6
J:
	hB = *(*int32)(unsafe.Add(a, _consts[40]))
	if hB != 0 {
		goto bf
	}
	Fn1987(m)
	a = m.M
	goto J
ay:
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(au+7)>>3))+uint32(_consts[79]))))
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(dU<<1)+uint32(_consts[4]))))
	bD = dU * 12
	y = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[5])))
	ha = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[6])))
	if uint32(ha) <= uint32(y) {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[5]))) = y + aw
	hb = 0
	hc = *(*int32)(unsafe.Add(a, _consts[7]))
	hd = 254
	*(*uint8)(unsafe.Add(a, uint32(hc+int32(uint32(y)>>4)))) = uint8(hd)
	if aw == hb {
		T = y
		goto f
	}
	base.MemoryFill(m, c+y, int32(0), aw)
	T = y
	goto f
bh:
	T = bC
	goto f
bi:
	g6 = 0
	g7 = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*int32)(unsafe.Add(a, uint32(w+16))) = g7
	*(*int32)(unsafe.Add(a, uint32(w))) = R
	fA = *(*int64)(unsafe.Add(a, _consts[81]))
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = int64(uint64(fA) >> 20)
	g8 = *(*int32)(unsafe.Add(a, _consts[82]))
	g9 = Fn1957(m, g8, 33561946, w)
	a = m.M
	Fn1119(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	m.G0 = w + 32
	goto bh
bj:
	*(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[5]))) = x + av
	g2 = *(*int32)(unsafe.Add(a, _consts[7]))
	g3 = -2
	*(*uint8)(unsafe.Add(a, uint32(g2+int32(uint32(x)>>4)))) = uint8(g3)
	if av == 0 {
		bC = x
		goto l
	}
	g4 = 0
	g5 = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, g5+x, g4, av)
	bC = x
	goto l
az:
	gY = 0
	fw = *(*int64)(unsafe.Add(a, _consts[83]))
	fx = *(*int64)(unsafe.Add(a, _consts[84]))
	co = fw + fx
	a5 = int64(*(*uint32)(unsafe.Add(a, _consts[85])))
	fy = *(*int64)(unsafe.Add(a, _consts[86]))
	if fy < 51 {
		a7 = a5
		goto bk
	}
	fz = *(*int64)(unsafe.Add(a, _consts[87]))
	cp = fz << 1
	cq = 134217728
	if cp < cq {
		goto bl
	}
	a6 = cq
bm:
	if a5 < a6 {
		goto bn
	}
	cr = a5
bo:
	a7 = cr
bk:
	cs = 134217728
	ct = int64(*(*uint32)(unsafe.Add(a, _consts[80])))
	if uint64(ct) < uint64(cs) {
		goto bp
	}
	ad = 0
bq:
	cu = 1048576
	if uint64(cu) < uint64(ad) {
		goto br
	}
	cv = cu
bs:
	if uint64(ad) < uint64(a7) {
		goto bt
	}
	cw = a7
bu:
	if co < cw {
		goto bv
	}
	*(*int64)(unsafe.Add(a, _consts[83])) = 0
	Fn2006(m, co)
	a = m.M
bv:
	if uint32(R) < 8193 {
		goto bw
	}
	gZ = Fn2007(m, R, 0)
	a = m.M
	bC = gZ
	goto l
bl:
	a6 = cp
	goto bm
bn:
	cr = a6
	goto bo
bp:
	ad = int64(uint64(cs-ct) >> 2)
	goto bq
br:
	cv = ad
	goto bs
bt:
	cw = cv
	goto bu
bw:
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(R+7)>>3))+uint32(_consts[79]))))
	g0 = Fn2005(m, bA)
	a = m.M
	if g0 == 0 {
		goto bi
	}
	av = int32(*(*uint16)(unsafe.Add(a, uint32(bA<<1)+uint32(_consts[4]))))
	bB = bA * 12
	x = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[5])))
	g1 = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[6])))
	if uint32(g1) <= uint32(x) {
		R = av
		goto D
	}
	goto bj
bg:
	he = m.G0
	z = he - 32
	m.G0 = z
	S = aw
K:
	hf = *(*int32)(unsafe.Add(a, _consts[40]))
	if hf != 0 {
		goto bx
	}
	Fn1987(m)
	a = m.M
	goto K
by:
	T = bG
	goto f
bz:
	ho = 0
	hp = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*int32)(unsafe.Add(a, uint32(z+16))) = hp
	*(*int32)(unsafe.Add(a, uint32(z))) = S
	fF = *(*int64)(unsafe.Add(a, _consts[81]))
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = int64(uint64(fF) >> 20)
	hq = *(*int32)(unsafe.Add(a, _consts[82]))
	hr = Fn1957(m, hq, 33561946, z)
	a = m.M
	Fn1119(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	m.G0 = z + 32
	goto by
bA:
	*(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[5]))) = A + ax
	hk = *(*int32)(unsafe.Add(a, _consts[7]))
	hl = -2
	*(*uint8)(unsafe.Add(a, uint32(hk+int32(uint32(A)>>4)))) = uint8(hl)
	if ax == 0 {
		bG = A
		goto m
	}
	hm = 0
	hn = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, hn+A, hm, ax)
	bG = A
	goto m
bx:
	hg = 0
	fB = *(*int64)(unsafe.Add(a, _consts[83]))
	fC = *(*int64)(unsafe.Add(a, _consts[84]))
	cx = fB + fC
	a8 = int64(*(*uint32)(unsafe.Add(a, _consts[85])))
	fD = *(*int64)(unsafe.Add(a, _consts[86]))
	if fD < 51 {
		ba = a8
		goto bB
	}
	fE = *(*int64)(unsafe.Add(a, _consts[87]))
	cy = fE << 1
	cz = 134217728
	if cy < cz {
		goto bC
	}
	a9 = cz
bD:
	if a8 < a9 {
		goto bE
	}
	cA = a8
bF:
	ba = cA
bB:
	cB = 134217728
	cC = int64(*(*uint32)(unsafe.Add(a, _consts[80])))
	if uint64(cC) < uint64(cB) {
		goto bG
	}
	ae = 0
bH:
	cD = 1048576
	if uint64(cD) < uint64(ae) {
		goto bI
	}
	cE = cD
bJ:
	if uint64(ae) < uint64(ba) {
		goto bK
	}
	cF = ba
bL:
	if cx < cF {
		goto bM
	}
	*(*int64)(unsafe.Add(a, _consts[83])) = 0
	Fn2006(m, cx)
	a = m.M
bM:
	if uint32(S) < 8193 {
		goto bN
	}
	hh = Fn2007(m, S, 0)
	a = m.M
	bG = hh
	goto m
bC:
	a9 = cy
	goto bD
bE:
	cA = a9
	goto bF
bG:
	ae = int64(uint64(cB-cC) >> 2)
	goto bH
bI:
	cE = ae
	goto bJ
bK:
	cF = cE
	goto bL
bN:
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(S+7)>>3))+uint32(_consts[79]))))
	hi = Fn2005(m, bE)
	a = m.M
	if hi == 0 {
		goto bz
	}
	ax = int32(*(*uint16)(unsafe.Add(a, uint32(bE<<1)+uint32(_consts[4]))))
	bF = bE * 12
	A = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[5])))
	hj = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[6])))
	if uint32(hj) <= uint32(A) {
		S = ax
		goto K
	}
	goto bA
a5:
	cg = float64(1)
	goto a6
a7:
	ay = T
	goto a8
bb:
	B = 2147483647
	goto bc
bd:
	e0 = *(*float64)(unsafe.Add(a, uint32(b)+512))
	if base.B2i32(base.I32_trunc_sat_f64_u(e0) != 0)|base.B2i32(bI != 7) == 0 {
		bN = 0
		a1 = aY
		aE = az
		goto I
	}
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = cJ
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = e0
	if bI&-129 != 67 {
		goto bO
	}
	fH = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = fI
bP:
	fL = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = fL
	fM = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = fM
	dX = B + -1
	ch = base.F64_convert_i32_s(dX)
	if 0 < B {
		aA = dX
		goto bQ
	}
	if base.F64_gt(ch, float64(0)) != 0 {
		goto bR
	}
	dY = 0
bS:
	aA = dY
bQ:
	if 2147483646 < uint32(aA) {
		goto L
	}
	if base.F64_ne(ch, base.F64_convert_i32_u(aA)) != 0 {
		goto L
	}
	fN = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = fN
	fO = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = fO
	Fn2059(m, h, aA, b+80)
	a = m.M
	fP = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = fP
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = fQ
bT:
	iP = *(*float64)(unsafe.Add(a, uint32(b)+384))
	dZ = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(iP))))
	if dZ != -1 {
		bM = dZ
		goto bU
	}
	fW = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = fW
	fX = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = fX
	d0 = b + 64
	aZ = float64(0)
	hv = 0
	d1 = *(*int32)(unsafe.Add(a, _consts[0]))
	iQ = *(*float64)(unsafe.Add(a, uint32(d0)))
	aB = d1 + base.I32_trunc_sat_f64_u(iQ)
	hw = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(d1+(hw-aC)+-4)))
	if aD < hv {
		l = aZ
		goto g
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if -1 < d2 {
		bL = d2
		goto M
	}
	fY = *(*int64)(unsafe.Add(a, uint32(d0)+8))
	U = base.I32_wrap_i64(fY)
	if 83 <= U {
		goto bV
	}
	V = 1
n:
	bJ = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	if -1 < bJ {
		goto bW
	}
	if aD < aC {
		l = aZ
		goto g
	}
	a0 = base.F64_floor(base.F64_div(base.F64_convert_i32_s(aD-aC), base.F64_convert_i32_u(V)))
	if base.F64_gt(a0, float64(-2.147483649e+09)) == 0 {
		goto N
	}
	if base.F64_lt(a0, float64(2.147483648e+09)) == 0 {
		goto N
	}
	bK = base.I32_trunc_sat_f64_s(a0)
bX:
	if bK < 0 {
		l = aZ
		goto g
	}
	bL = bK
M:
	l = base.F64_convert_i32_u(bL)
g:
	if base.F64_gt(l, float64(-2.147483649e+09)) == 0 {
		goto O
	}
	if base.F64_lt(l, float64(2.147483648e+09)) == 0 {
		goto O
	}
	d5 = base.I32_trunc_sat_f64_s(l)
bY:
	bM = d5
bU:
	hz = *(*int32)(unsafe.Add(a, uint32(b)+392))
	if hz == 195 {
		goto bZ
	}
	e1 = float64(0)
b0:
	bN = bM
	a1 = e1
	aE = bM + az
	goto I
bO:
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = fJ
	fK = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = fK
	Fn566(m, b+496, b+144)
	a = m.M
	ht = m.ExcPending
	if ht != 0 {
		goto a
	}
	goto bP
bR:
	dY = -1
	goto bS
L:
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = ch
	cK = 1
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cK
	fR = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = fR
	fS = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = fS
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cK
	fT = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = fT
	fU = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = fV
	Fn650(m, b+432, b+128, b+112, b+96)
	a = m.M
	hu = m.ExcPending
	if hu != 0 {
		goto a
	}
	goto bT
bV:
	if !(85 <= uint32(U)) {
		V = 2
		goto n
	}
	if !(87 <= uint32(U)) {
		V = 4
		goto n
	}
	if U == 90 {
		goto b1
	}
	d3 = 8
b2:
	if U == 89 {
		goto b3
	}
	d4 = d3
b4:
	V = d4
	goto n
b1:
	d3 = 4
	goto b2
b3:
	d4 = 2
	goto b4
N:
	hx = Fn1972(m, a0)
	a = m.M
	bK = hx
	goto bX
bW:
	if bJ*V+aC <= aD {
		bL = bJ
		goto M
	}
	l = aZ
	goto g
O:
	hy = Fn1972(m, l)
	a = m.M
	d5 = hy
	goto bY
bZ:
	e1 = aY
	goto b0
o:
	*(*int32)(unsafe.Add(a, uint32(c+F))) = C
	e4 = float64(0)
	e5 = base.F64_convert_i32_u(F)
	c3 = 195
	if base.F64_gt(d, e4) == 0 {
		L = c3
		ac = e5
		goto c
	}
	ef = 2147483647
	if uint32(F) < uint32(ef) {
		goto b5
	}
	eg = ef
b6:
	bT = c + h
	p = 0
	a2 = e4
	Y = eg
b7:
	if p < 1 {
		goto b8
	}
	if f == 0 {
		goto b9
	}
	base.MemoryCopy(m, c+Y+4, bs+4, f)
b9:
	q = p
	Z = Y + f
P:
	if 2147483646 < uint32(q) {
		goto Q
	}
	if base.F64_ne(a2, base.F64_convert_i32_u(q)) != 0 {
		goto Q
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(bT)))
	if uint32(hZ) <= uint32(q) {
		goto p
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(bT)+8))
	if uint32(h0) <= uint32(q) {
		goto p
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(bT)+4))
	n = *(*int64)(unsafe.Add(a, uint32(c+h1+q<<3)))
	if n == 0 {
		goto p
	}
	if 18444492273895866367 < uint64(n) {
		goto ca
	}
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = n
q:
	ge = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ge
	gf = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = gf
cb:
	ej = p + 1
	if ej < p {
		goto cc
	}
	bU = ej
cd:
	aI = *(*int32)(unsafe.Add(a, uint32(c+ay+p<<2)))
	if aI == 0 {
		el = Z
		goto ce
	}
	if aI == 0 {
		goto cf
	}
	ek = 4
	iR = *(*float64)(unsafe.Add(a, uint32(b)+432))
	base.MemoryCopy(m, c+Z+ek, c+base.I32_trunc_sat_f64_u(iR)+ek, aI)
cf:
	el = aI + Z
ce:
	e6 = base.F64_convert_i32_s(bU)
	if base.F64_gt(d, e6) != 0 {
		p = bU
		a2 = e6
		Y = el
		goto b7
	}
	L = c3
	ac = e5
	goto c
be:
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(C+13)>>3))+uint32(_consts[79]))))
	eb = int32(*(*uint16)(unsafe.Add(a, uint32(ea<<1)+uint32(_consts[4]))))
	bQ = ea * 12
	aG = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[5])))
	hL = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[6])))
	if uint32(hL) <= uint32(aG) {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[5]))) = aG + eb
	hM = *(*int32)(unsafe.Add(a, _consts[7]))
	hN = 195
	*(*uint8)(unsafe.Add(a, uint32(hM+int32(uint32(aG)>>4)))) = uint8(hN)
	F = aG
	goto o
ch:
	F = d9
	goto o
ci:
	hH = 0
	hI = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*int32)(unsafe.Add(a, uint32(D+16))) = hI
	*(*int32)(unsafe.Add(a, uint32(D))) = W
	f3 = *(*int64)(unsafe.Add(a, _consts[81]))
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = int64(uint64(f3) >> 20)
	hJ = *(*int32)(unsafe.Add(a, _consts[82]))
	hK = Fn1957(m, hJ, 33561946, D)
	a = m.M
	Fn1119(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
R:
	m.G0 = D + 32
	goto ch
cj:
	*(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[5]))) = aF + d8
	hG = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*uint8)(unsafe.Add(a, uint32(hG+int32(uint32(aF)>>4)))) = uint8(d7)
	d9 = aF
	goto R
bf:
	hC = 0
	fZ = *(*int64)(unsafe.Add(a, _consts[83]))
	f0 = *(*int64)(unsafe.Add(a, _consts[84]))
	cL = fZ + f0
	bb = int64(*(*uint32)(unsafe.Add(a, _consts[85])))
	f1 = *(*int64)(unsafe.Add(a, _consts[86]))
	if f1 < 51 {
		bd = bb
		goto ck
	}
	f2 = *(*int64)(unsafe.Add(a, _consts[87]))
	cM = f2 << 1
	cN = 134217728
	if cM < cN {
		goto cl
	}
	bc = cN
cm:
	if bb < bc {
		goto cn
	}
	cO = bb
co:
	bd = cO
ck:
	cP = 134217728
	cQ = int64(*(*uint32)(unsafe.Add(a, _consts[80])))
	if uint64(cQ) < uint64(cP) {
		goto cp
	}
	af = 0
cq:
	cR = 1048576
	if uint64(cR) < uint64(af) {
		goto cr
	}
	cS = cR
cs:
	if uint64(af) < uint64(bd) {
		goto ct
	}
	cT = bd
cu:
	if cL < cT {
		goto cv
	}
	*(*int64)(unsafe.Add(a, _consts[83])) = 0
	Fn2006(m, cL)
	a = m.M
cv:
	if uint32(W) < 8193 {
		goto cw
	}
	hD = Fn2007(m, W, d7)
	a = m.M
	d9 = hD
	goto R
cl:
	bc = cM
	goto cm
cn:
	cO = bc
	goto co
cp:
	af = int64(uint64(cP-cQ) >> 2)
	goto cq
cr:
	cS = af
	goto cs
ct:
	cT = cS
	goto cu
cw:
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(W+7)>>3))+uint32(_consts[79]))))
	hE = Fn2005(m, bO)
	a = m.M
	if hE == 0 {
		goto ci
	}
	d8 = int32(*(*uint16)(unsafe.Add(a, uint32(bO<<1)+uint32(_consts[4]))))
	bP = bO * 12
	aF = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[5])))
	hF = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[6])))
	if uint32(hF) <= uint32(aF) {
		W = d8
		goto J
	}
	goto cj
cg:
	ec = 195
	hO = m.G0
	E = hO - 32
	m.G0 = E
	X = eb
S:
	hP = *(*int32)(unsafe.Add(a, _consts[40]))
	if hP != 0 {
		goto cx
	}
	Fn1987(m)
	a = m.M
	goto S
cy:
	F = ee
	goto o
cz:
	hV = 0
	hW = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*int32)(unsafe.Add(a, uint32(E+16))) = hW
	*(*int32)(unsafe.Add(a, uint32(E))) = X
	f8 = *(*int64)(unsafe.Add(a, _consts[81]))
	*(*int64)(unsafe.Add(a, uint32(E)+8)) = int64(uint64(f8) >> 20)
	hX = *(*int32)(unsafe.Add(a, _consts[82]))
	hY = Fn1957(m, hX, 33561946, E)
	a = m.M
	Fn1119(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
T:
	m.G0 = E + 32
	goto cy
cA:
	*(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[5]))) = aH + ed
	hU = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*uint8)(unsafe.Add(a, uint32(hU+int32(uint32(aH)>>4)))) = uint8(ec)
	ee = aH
	goto T
cx:
	hQ = 0
	f4 = *(*int64)(unsafe.Add(a, _consts[83]))
	f5 = *(*int64)(unsafe.Add(a, _consts[84]))
	cU = f4 + f5
	be = int64(*(*uint32)(unsafe.Add(a, _consts[85])))
	f6 = *(*int64)(unsafe.Add(a, _consts[86]))
	if f6 < 51 {
		bg = be
		goto cB
	}
	f7 = *(*int64)(unsafe.Add(a, _consts[87]))
	cV = f7 << 1
	cW = 134217728
	if cV < cW {
		goto cC
	}
	bf = cW
cD:
	if be < bf {
		goto cE
	}
	cX = be
cF:
	bg = cX
cB:
	cY = 134217728
	cZ = int64(*(*uint32)(unsafe.Add(a, _consts[80])))
	if uint64(cZ) < uint64(cY) {
		goto cG
	}
	ag = 0
cH:
	c0 = 1048576
	if uint64(c0) < uint64(ag) {
		goto cI
	}
	c1 = c0
cJ:
	if uint64(ag) < uint64(bg) {
		goto cK
	}
	c2 = bg
cL:
	if cU < c2 {
		goto cM
	}
	*(*int64)(unsafe.Add(a, _consts[83])) = 0
	Fn2006(m, cU)
	a = m.M
cM:
	if uint32(X) < 8193 {
		goto cN
	}
	hR = Fn2007(m, X, ec)
	a = m.M
	ee = hR
	goto T
cC:
	bf = cV
	goto cD
cE:
	cX = bf
	goto cF
cG:
	ag = int64(uint64(cY-cZ) >> 2)
	goto cH
cI:
	c1 = ag
	goto cJ
cK:
	c2 = c1
	goto cL
cN:
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(X+7)>>3))+uint32(_consts[79]))))
	hS = Fn2005(m, bR)
	a = m.M
	if hS == 0 {
		goto cz
	}
	ed = int32(*(*uint16)(unsafe.Add(a, uint32(bR<<1)+uint32(_consts[4]))))
	bS = bR * 12
	aH = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[5])))
	hT = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[6])))
	if uint32(hT) <= uint32(aH) {
		X = ed
		goto S
	}
	goto cA
b5:
	eg = F
	goto b6
b8:
	if -1 < p {
		q = 0
		Z = Y
		goto P
	}
	if base.F64_gt(a2, float64(0)) != 0 {
		goto cO
	}
	eh = 0
cP:
	q = eh
	Z = Y
	goto P
cO:
	eh = -1
	goto cP
p:
	c5 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = c5
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = c5
	goto q
Q:
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = a2
	c4 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = c4
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ga
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c4
	gb = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b))) = gb
	Fn647(m, b+512, b+16, b)
	a = m.M
	h2 = m.ExcPending
	if h2 != 0 {
		goto a
	}
	gc = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = gc
	gd = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = gd
	goto cb
ca:
	if n&4398046511104 != 0 {
		ei = b + 512
		*(*int64)(unsafe.Add(a, uint32(ei)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ei))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(n)), float64(2.251799813685248e+15))
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = int64(uint64(n)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = base.F64_convert_i32_u(base.I32_wrap_i64(n))
	goto q
cc:
	bU = 2147483647
	goto cd
r:
	*(*int32)(unsafe.Add(a, uint32(c+I))) = C
	e7 = float64(0)
	e8 = base.F64_convert_i32_u(I)
	do = 67
	if base.F64_gt(d, e7) == 0 {
		L = do
		ac = e8
		goto c
	}
	ew = 2147483647
	if uint32(I) < uint32(ew) {
		goto cQ
	}
	ex = ew
cR:
	ey = f & 3
	b0 = c + h
	b1 = f << 1
	ez = 4
	aM = c + ez
	a3 = e7
	r = 0
	s = ex
cS:
	if r < 1 {
		goto cT
	}
	if cn != 195 {
		goto cU
	}
	if f < 1 {
		goto h
	}
	if uint32(f) < 4 {
		b5 = 0
		goto cV
	}
	b2 = s
	eA = 0
	b3 = br
cW:
	aN = c + b2
	aO = 4
	aP = c + b3
	iv = int32(*(*uint8)(unsafe.Add(a, uint32(aP+aO))))
	*(*uint16)(unsafe.Add(a, uint32(aN+aO))) = uint16(iv)
	eB = 6
	iw = int32(*(*uint8)(unsafe.Add(a, uint32(aP+5))))
	*(*uint16)(unsafe.Add(a, uint32(aN+eB))) = uint16(iw)
	eC = 8
	ix = int32(*(*uint8)(unsafe.Add(a, uint32(aP+eB))))
	*(*uint16)(unsafe.Add(a, uint32(aN+eC))) = uint16(ix)
	iy = int32(*(*uint8)(unsafe.Add(a, uint32(aP+7))))
	*(*uint16)(unsafe.Add(a, uint32(aN+10))) = uint16(iy)
	b4 = eA + aO
	if f&2147483644 != b4 {
		b2 = b2 + eC
		eA = b4
		b3 = b3 + aO
		goto cW
	}
	if ey == 0 {
		goto h
	}
	b5 = b4
cV:
	b6 = aM + br + b5
	b7 = aM + (s + b5<<1)
	eD = ey
cX:
	iz = int32(*(*uint8)(unsafe.Add(a, uint32(b6))))
	*(*uint16)(unsafe.Add(a, uint32(b7))) = uint16(iz)
	eE = eD + -1
	if eE != 0 {
		b6 = b6 + 1
		b7 = b7 + 2
		eD = eE
		goto cX
	}
h:
	t = r
	u = s + b1
U:
	if 2147483646 < uint32(t) {
		goto V
	}
	if base.F64_ne(a3, base.F64_convert_i32_u(t)) != 0 {
		goto V
	}
	iA = *(*int32)(unsafe.Add(a, uint32(b0)))
	if uint32(iA) <= uint32(t) {
		goto s
	}
	iB = *(*int32)(unsafe.Add(a, uint32(b0)+8))
	if uint32(iB) <= uint32(t) {
		goto s
	}
	iC = *(*int32)(unsafe.Add(a, uint32(b0)+4))
	o = *(*int64)(unsafe.Add(a, uint32(c+iC+t<<3)))
	if o == 0 {
		goto s
	}
	if 18444492273895866367 < uint64(o) {
		goto cY
	}
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = o
t:
	gw = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = gw
	gx = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = gx
cZ:
	gy = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = gz
	eH = r + 1
	if eH < r {
		goto c0
	}
	b8 = eH
c1:
	v = *(*int32)(unsafe.Add(a, uint32(c+ay+r<<2)))
	if v == 0 {
		eR = u
		goto c2
	}
	iE = *(*int32)(unsafe.Add(a, uint32(b)+392))
	if iE != 195 {
		goto c3
	}
	if v < 1 {
		goto i
	}
	eI = v & 3
	iS = *(*float64)(unsafe.Add(a, uint32(b)+384))
	eJ = base.I32_trunc_sat_f64_u(iS)
	if uint32(v) < 4 {
		cc = 0
		goto c4
	}
	b9 = eJ
	ca = u
	eK = 0
c5:
	aQ = c + ca
	aR = 4
	aS = c + b9
	iF = int32(*(*uint8)(unsafe.Add(a, uint32(aS+aR))))
	*(*uint16)(unsafe.Add(a, uint32(aQ+aR))) = uint16(iF)
	eL = 6
	iG = int32(*(*uint8)(unsafe.Add(a, uint32(aS+5))))
	*(*uint16)(unsafe.Add(a, uint32(aQ+eL))) = uint16(iG)
	eM = 8
	iH = int32(*(*uint8)(unsafe.Add(a, uint32(aS+eL))))
	*(*uint16)(unsafe.Add(a, uint32(aQ+eM))) = uint16(iH)
	iI = int32(*(*uint8)(unsafe.Add(a, uint32(aS+7))))
	*(*uint16)(unsafe.Add(a, uint32(aQ+10))) = uint16(iI)
	cb = eK + aR
	if v&2147483644 != cb {
		b9 = b9 + aR
		ca = ca + eM
		eK = cb
		goto c5
	}
	if eI == 0 {
		goto i
	}
	cc = cb
c4:
	cd = aM + (cc + eJ)
	ce = aM + (u + cc<<1)
	eN = eI
c6:
	iJ = int32(*(*uint8)(unsafe.Add(a, uint32(cd))))
	*(*uint16)(unsafe.Add(a, uint32(ce))) = uint16(iJ)
	eO = eN + -1
	if eO != 0 {
		cd = cd + 1
		ce = ce + 2
		eN = eO
		goto c6
	}
i:
	eR = v<<1 + u
c2:
	e9 = base.F64_convert_i32_s(b8)
	if base.F64_gt(d, e9) != 0 {
		a3 = e9
		r = b8
		s = eR
		goto cS
	}
	L = do
	ac = e8
	goto c
aB:
	er = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(em+13)>>3))+uint32(_consts[79]))))
	es = int32(*(*uint16)(unsafe.Add(a, uint32(er<<1)+uint32(_consts[4]))))
	bX = er * 12
	aK = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[5])))
	ih = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[6])))
	if uint32(ih) <= uint32(aK) {
		goto c7
	}
	*(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[5]))) = aK + es
	ii = *(*int32)(unsafe.Add(a, _consts[7]))
	ij = 67
	*(*uint8)(unsafe.Add(a, uint32(ii+int32(uint32(aK)>>4)))) = uint8(ij)
	I = aK
	goto r
c8:
	I = eq
	goto r
c9:
	ic = 0
	id = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*int32)(unsafe.Add(a, uint32(G+16))) = id
	*(*int32)(unsafe.Add(a, uint32(G))) = aa
	gk = *(*int64)(unsafe.Add(a, _consts[81]))
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = int64(uint64(gk) >> 20)
	ie = *(*int32)(unsafe.Add(a, _consts[82]))
	ig = Fn1957(m, ie, 33561946, G)
	a = m.M
	Fn1119(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
W:
	m.G0 = G + 32
	goto c8
da:
	*(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[5]))) = aJ + ep
	ib = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*uint8)(unsafe.Add(a, uint32(ib+int32(uint32(aJ)>>4)))) = uint8(eo)
	eq = aJ
	goto W
aC:
	h7 = 0
	gg = *(*int64)(unsafe.Add(a, _consts[83]))
	gh = *(*int64)(unsafe.Add(a, _consts[84]))
	c6 = gg + gh
	bh = int64(*(*uint32)(unsafe.Add(a, _consts[85])))
	gi = *(*int64)(unsafe.Add(a, _consts[86]))
	if gi < 51 {
		bj = bh
		goto db
	}
	gj = *(*int64)(unsafe.Add(a, _consts[87]))
	c7 = gj << 1
	c8 = 134217728
	if c7 < c8 {
		goto dc
	}
	bi = c8
dd:
	if bh < bi {
		goto de
	}
	c9 = bh
df:
	bj = c9
db:
	da = 134217728
	db = int64(*(*uint32)(unsafe.Add(a, _consts[80])))
	if uint64(db) < uint64(da) {
		goto dg
	}
	ah = 0
dh:
	dc = 1048576
	if uint64(dc) < uint64(ah) {
		goto di
	}
	dd = dc
dj:
	if uint64(ah) < uint64(bj) {
		goto dk
	}
	de = bj
dl:
	if c6 < de {
		goto dm
	}
	*(*int64)(unsafe.Add(a, _consts[83])) = 0
	Fn2006(m, c6)
	a = m.M
dm:
	if uint32(aa) < 8193 {
		goto dn
	}
	h8 = Fn2007(m, aa, eo)
	a = m.M
	eq = h8
	goto W
dc:
	bi = c7
	goto dd
de:
	c9 = bi
	goto df
dg:
	ah = int64(uint64(da-db) >> 2)
	goto dh
di:
	dd = ah
	goto dj
dk:
	de = dd
	goto dl
dn:
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aa+7)>>3))+uint32(_consts[79]))))
	h9 = Fn2005(m, bV)
	a = m.M
	if h9 == 0 {
		goto c9
	}
	ep = int32(*(*uint16)(unsafe.Add(a, uint32(bV<<1)+uint32(_consts[4]))))
	bW = bV * 12
	aJ = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[5])))
	ia = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[6])))
	if uint32(ia) <= uint32(aJ) {
		aa = ep
		goto E
	}
	goto da
c7:
	et = 67
	ik = m.G0
	H = ik - 32
	m.G0 = H
	ab = es
X:
	il = *(*int32)(unsafe.Add(a, _consts[40]))
	if il != 0 {
		goto do
	}
	Fn1987(m)
	a = m.M
	goto X
dp:
	I = ev
	goto r
dq:
	ir = 0
	is = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*int32)(unsafe.Add(a, uint32(H+16))) = is
	*(*int32)(unsafe.Add(a, uint32(H))) = ab
	gq = *(*int64)(unsafe.Add(a, _consts[81]))
	*(*int64)(unsafe.Add(a, uint32(H)+8)) = int64(uint64(gq) >> 20)
	it = *(*int32)(unsafe.Add(a, _consts[82]))
	iu = Fn1957(m, it, 33561946, H)
	a = m.M
	Fn1119(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	m.G0 = H + 32
	goto dp
dr:
	*(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[5]))) = aL + eu
	iq = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*uint8)(unsafe.Add(a, uint32(iq+int32(uint32(aL)>>4)))) = uint8(et)
	ev = aL
	goto Y
do:
	im = 0
	gl = *(*int64)(unsafe.Add(a, _consts[83]))
	gm = *(*int64)(unsafe.Add(a, _consts[84]))
	df = gl + gm
	bk = int64(*(*uint32)(unsafe.Add(a, _consts[85])))
	gn = *(*int64)(unsafe.Add(a, _consts[86]))
	if gn < 51 {
		bm = bk
		goto ds
	}
	gp = *(*int64)(unsafe.Add(a, _consts[87]))
	dg = gp << 1
	dh = 134217728
	if dg < dh {
		goto dt
	}
	bl = dh
du:
	if bk < bl {
		goto dv
	}
	di = bk
dw:
	bm = di
ds:
	dj = 134217728
	dk = int64(*(*uint32)(unsafe.Add(a, _consts[80])))
	if uint64(dk) < uint64(dj) {
		goto dx
	}
	ai = 0
dy:
	dl = 1048576
	if uint64(dl) < uint64(ai) {
		goto dz
	}
	dm = dl
dA:
	if uint64(ai) < uint64(bm) {
		goto dB
	}
	dn = bm
dC:
	if df < dn {
		goto dD
	}
	*(*int64)(unsafe.Add(a, _consts[83])) = 0
	Fn2006(m, df)
	a = m.M
dD:
	if uint32(ab) < 8193 {
		goto dE
	}
	in = Fn2007(m, ab, et)
	a = m.M
	ev = in
	goto Y
dt:
	bl = dg
	goto du
dv:
	di = bl
	goto dw
dx:
	ai = int64(uint64(dj-dk) >> 2)
	goto dy
dz:
	dm = ai
	goto dA
dB:
	dn = dm
	goto dC
dE:
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ab+7)>>3))+uint32(_consts[79]))))
	io = Fn2005(m, bY)
	a = m.M
	if io == 0 {
		goto dq
	}
	eu = int32(*(*uint16)(unsafe.Add(a, uint32(bY<<1)+uint32(_consts[4]))))
	bZ = bY * 12
	aL = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[5])))
	ip = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[6])))
	if uint32(ip) <= uint32(aL) {
		ab = eu
		goto X
	}
	goto dr
cQ:
	ex = I
	goto cR
cT:
	if -1 < r {
		t = 0
		u = s
		goto U
	}
	if base.F64_gt(a3, float64(0)) != 0 {
		goto dF
	}
	eF = 0
dG:
	t = eF
	u = s
	goto U
cU:
	if b1 == 0 {
		goto h
	}
	base.MemoryCopy(m, c+s+4, bs+ez, b1)
	goto h
dF:
	eF = -1
	goto dG
s:
	dq = 0
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = dq
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = dq
	goto t
V:
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = a3
	dp = 1
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = dp
	gr = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = gr
	gs = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = gs
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dp
	gt = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = gt
	Fn647(m, b+512, b+48, b+32)
	a = m.M
	iD = m.ExcPending
	if iD != 0 {
		goto a
	}
	gu = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = gu
	gv = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = gv
	goto cZ
cY:
	if o&4398046511104 != 0 {
		eG = b + 512
		*(*int64)(unsafe.Add(a, uint32(eG)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(eG))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(o)), float64(2.251799813685248e+15))
		goto t
	}
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = int64(uint64(o)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = base.F64_convert_i32_u(base.I32_wrap_i64(o))
	goto t
c0:
	b8 = 2147483647
	goto c1
c3:
	eP = v << 1
	if eP == 0 {
		goto i
	}
	eQ = 4
	iT = *(*float64)(unsafe.Add(a, uint32(b)+384))
	base.MemoryCopy(m, c+u+eQ, c+base.I32_trunc_sat_f64_u(iT)+eQ, eP)
	goto i
}
func Fn762(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var c, az, ae, h, bN, bO, bP, bQ, bR, aA, bS, bT, bU, aB, aC, bV int64
	var bW, aD, bX, bY, C, aE, bZ, b0, b1, D, aF, b2, E, b3, b4, af int64
	var aG, b5, b6, b7, b8, aH, b9, ca, cb, aI, aJ, cc, cd, ce, cf, cg int64
	var ch, ci, l, cj, ck, cl, cm, aK, cn, co, cp, F, cq, cr, cs, ct int64
	var cu, cv, aL, cw, cx, cy, cz, cA, cB, cC, cD, cE, cF, cG, cH, cI int64
	var aM, cJ, cK, cL, cM, aN, G, cN, cO, cP, cQ, cR, cS, cT, cU, cV int64
	var cW, cX, cY, cZ, c0, n, c1, c2, c3, c4, aO, c5, c6, c7, aP, c8 int64
	var c9, da, db, dc, aQ, H, dd, de, df, dg, dh, di, dj, dk, dl, dm int64
	var dn, aR, do, dp, aS, I, dq, dr, ds, dt, du, dv, dw, dx, dy, dz int64
	var dA int64
	var dB, b, dC, ag, dD, aT, dE, dF, dG, aU, aV, dH, aW, J, dI, K int32
	var L, aX, u, aY, aZ, v, ah, dJ, ai, aj, dK, a0, a1, dL, dM, dN int32
	var f, a2, dO, dP, dQ, dR, ak, dS, dT, dU, N, al, dV, dW, a3, a4 int32
	var dX, a5, p, am, dY, dZ, d0, a6, d1, a7, O, a8, a9, ba, d2, bb int32
	var P, d3, Q, R, bc, w, bd, be, x, an, d4, ao, ap, d5, bf, bg int32
	var d6, d7, d8, aq, bh, bi, d9, bj, S, ea, T, U, bk, y, bl, bm int32
	var z, ar, eb, as, at, ec, bn, bo, ed, ee, ef, bp, bq, au, V, eg int32
	var eh, ei, av, br, ej, ek, el, em, en, eo, bs, q, bt, bu, W, ep int32
	var eq, er, bv, r, es, et, eu, bw, ev, ew, ex, ey, ez int32
	var eA, bx, X, eB, Y, i, by, eC, s, aw, bz, bA, Z, bB, bC, g float64
	var eD, bD, bE, t, A, bF, bG, bH, ax, bI, B, e, eE, eF, bJ, eG float64
	var aa, eH, ab, j, ay, o, eI, ac, eJ, ad, k, eK, bK, bL, eL, d float64
	var eM, bM float64
	c = 0
	dB = m.G0
	b = dB - 1104
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = c
	dC = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if dC != 0 {
		goto P
	}
	az = 0
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = az
	*(*int64)(unsafe.Add(a, uint32(l3))) = az
P:
	ae = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if ae == 0 {
		goto q
	}
	if ae != 7 {
		goto Q
	}
	eA = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(eA) == 0 {
		goto q
	}
Q:
	ag = base.I32_wrap_i64(ae)
	if uint32(ag+-1) < 2 {
		goto r
	}
	if ag == 195 {
		goto r
	}
	if ag != 67 {
		goto R
	}
r:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = h
	bN = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bO
	Fn1124(m, b+1056, b+800, b+784, b+768)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
S:
	bR = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = bR
	aA = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = aA
	bx = *(*float64)(unsafe.Add(a, uint32(b)+1040))
	aT = base.I32_wrap_i64(aA)
	if aT != 72 {
		goto T
	}
	dE = *(*int32)(unsafe.Add(a, _consts[0]))
	dF = *(*int32)(unsafe.Add(a, uint32(dE+base.I32_trunc_sat_f64_u(bx))))
	g = base.F64_convert_i32_u(dF)
b:
	dN = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if dN != 6 {
		goto U
	}
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	eD = *(*float64)(unsafe.Add(a, uint32(l4)))
	a2 = f + base.I32_trunc_sat_f64_u(eD)
	dO = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = base.F64_convert_i32_s(dO)
	C = 1
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = C
	aE = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = C
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bZ
	bD = float64(0)
	dP = Fn2086(m, b+688, b+672)
	a = m.M
	if base.F64_ne(g, bD) != 0 {
		goto V
	}
	if dP == -1 {
		goto W
	}
V:
	b0 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = b1
	dQ = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = base.F64_convert_i32_s(dQ)
	D = 1
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = D
	aF = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = D
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = b2
	dR = Fn2086(m, b+656, b+640)
	a = m.M
	if dR != -1 {
		B = bD
		goto s
	}
	bE = float64(0)
	E = 2
	t = bE
	A = bE
X:
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = E
	if 1 < uint64(E+-1) {
		goto Y
	}
	bF = float64(0)
	al = base.F64_gt(A, bF) | base.F64_lt(A, bF) ^ 1
t:
	if base.F64_lt(t, g) == 0 {
		goto u
	}
	if al == 0 {
		goto u
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = t
	aG = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = aG
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = b6
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aG
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = b7
	Fn698(m, b+1088, b+48, b+32)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	bI = *(*float64)(unsafe.Add(a, uint32(b)+1088))
	if base.F64_eq(bI, float64(0)) != 0 {
		goto Z
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = t
	aH = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = aH
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ca
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aH
	cb = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b))) = cb
	Fn648(m, l0, b+16, b)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
Z:
	E = b8
	t = base.F64_add(t, float64(1))
	A = bI
	goto X
c:
	m.G0 = b + 1104
	return
aa:
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = 72
	eL = *(*float64)(unsafe.Add(a, uint32(b)+1040))
	bs = base.I32_trunc_sat_f64_u(eL)
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = base.F64_convert_i32_u(bs)
	if base.F64_lt(B, g) == 0 {
		goto c
	}
	q = f + bs
	d = B
ab:
	if base.F64_gt(d, float64(-2.147483649e+09)) == 0 {
		goto v
	}
	if base.F64_lt(d, float64(2.147483648e+09)) == 0 {
		goto v
	}
	W = base.I32_trunc_sat_f64_s(d)
ac:
	ep = *(*int32)(unsafe.Add(a, uint32(q)))
	if uint32(ep) <= uint32(W) {
		goto h
	}
	eq = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if uint32(eq) <= uint32(W) {
		goto h
	}
	er = *(*int32)(unsafe.Add(a, uint32(q)+4))
	cY = *(*int64)(unsafe.Add(a, uint32(f+er+W<<3)))
	if cY == 0 {
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = 1
	cZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = c0
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = d
	if base.F64_gt(d, float64(-1)) == 0 {
		goto w
	}
	if base.F64_lt(d, float64(4.294967296e+09)) == 0 {
		goto w
	}
	r = base.I32_trunc_sat_f64_u(d)
ad:
	if 2147483646 < uint32(r) {
		goto x
	}
	if base.F64_ne(d, base.F64_convert_i32_u(r)) != 0 {
		goto x
	}
	es = *(*int32)(unsafe.Add(a, uint32(q)))
	if uint32(es) <= uint32(r) {
		goto i
	}
	et = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if uint32(et) <= uint32(r) {
		goto i
	}
	eu = *(*int32)(unsafe.Add(a, uint32(q)+4))
	n = *(*int64)(unsafe.Add(a, uint32(f+eu+r<<3)))
	if n == 0 {
		goto i
	}
	if 18444492273895866367 < uint64(n) {
		goto ae
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = n
j:
	do = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = dp
af:
	aS = 1
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = aS
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = d
	I = 0
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = I
	dq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = dr
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = I
	ds = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = dv
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aS
	dw = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = dy
	Fn1922(m, b+1088, b+304, b+288, b+272, b+256, b+240, b+224)
	a = m.M
	ez = m.ExcPending
	if ez != 0 {
		goto a
	}
	dz = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dA
y:
	bM = base.F64_add(d, float64(1))
	if base.F64_lt(bM, g) != 0 {
		d = bM
		goto ab
	}
	goto c
q:
	Fn1983(m, 42, 5024)
	a = m.M
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
R:
	bP = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = bQ
	goto S
a:
	return
T:
	if 11 < uint32(aT+-80) {
		goto ag
	}
	dG = *(*int32)(unsafe.Add(a, _consts[0]))
	aU = *(*int32)(unsafe.Add(a, uint32(dG+base.I32_trunc_sat_f64_u(bx))))
	if aU != -1 {
		a1 = aU
		goto ah
	}
	bS = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bT
	aV = b + 704
	X = float64(0)
	dH = 0
	aW = *(*int32)(unsafe.Add(a, _consts[0]))
	eB = *(*float64)(unsafe.Add(a, uint32(aV)))
	J = aW + base.I32_trunc_sat_f64_u(eB)
	dI = *(*int32)(unsafe.Add(a, uint32(J)+4))
	K = *(*int32)(unsafe.Add(a, uint32(J)+8))
	L = *(*int32)(unsafe.Add(a, uint32(aW+(dI-K)+-4)))
	if L < dH {
		i = X
		goto d
	}
	aX = *(*int32)(unsafe.Add(a, uint32(J)))
	if -1 < aX {
		aj = aX
		goto z
	}
	bU = *(*int64)(unsafe.Add(a, uint32(aV)+8))
	u = base.I32_wrap_i64(bU)
	if 83 <= u {
		goto ai
	}
	v = 1
k:
	ah = *(*int32)(unsafe.Add(a, uint32(J)+12))
	if -1 < ah {
		goto aj
	}
	if L < K {
		i = X
		goto d
	}
	Y = base.F64_floor(base.F64_div(base.F64_convert_i32_s(L-K), base.F64_convert_i32_u(v)))
	if base.F64_gt(Y, float64(-2.147483649e+09)) == 0 {
		goto A
	}
	if base.F64_lt(Y, float64(2.147483648e+09)) == 0 {
		goto A
	}
	ai = base.I32_trunc_sat_f64_s(Y)
ak:
	if ai < 0 {
		i = X
		goto d
	}
	aj = ai
z:
	i = base.F64_convert_i32_u(aj)
d:
	if base.F64_gt(i, float64(-2.147483649e+09)) == 0 {
		goto B
	}
	if base.F64_lt(i, float64(2.147483648e+09)) == 0 {
		goto B
	}
	a0 = base.I32_trunc_sat_f64_s(i)
al:
	a1 = a0
ah:
	g = base.F64_convert_i32_s(a1)
	goto b
ag:
	aB = 4644055640749113344
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = aB
	aC = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = aC
	bV = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = bW
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = aC
	Fn647(m, b+1088, b+752, b+736)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	by = *(*float64)(unsafe.Add(a, uint32(b)+1088))
	aD = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = aD
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = by
	if base.I32_wrap_i64(aD) == 1 {
		s = by
		goto am
	}
	bX = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bY
	Fn740(m, b+1088, b+720)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	eC = *(*float64)(unsafe.Add(a, uint32(b)+1088))
	s = eC
am:
	aw = float64(0)
	if base.F64_gt(s, aw)|base.F64_lt(s, aw) != 1 {
		g = aw
		goto b
	}
	if base.F64_eq(base.F64_abs(s), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		Z = s
		goto an
	}
	bz = float64(0)
	bA = base.F64_trunc(s)
	if base.F64_eq(bA, bz) != 0 {
		g = bz
		goto b
	}
	Z = bA
an:
	bB = float64(0)
	if base.F64_le(Z, bB) != 0 {
		g = bB
		goto b
	}
	bC = float64(9.007199254740991e+15)
	if base.F64_gt(Z, bC) != 0 {
		g = bC
		goto b
	}
	g = Z
	goto b
ai:
	if !(85 <= uint32(u)) {
		v = 2
		goto k
	}
	if !(87 <= uint32(u)) {
		v = 4
		goto k
	}
	if u == 90 {
		goto ao
	}
	aY = 8
ap:
	if u == 89 {
		goto aq
	}
	aZ = aY
ar:
	v = aZ
	goto k
ao:
	aY = 4
	goto ap
aq:
	aZ = 2
	goto ar
A:
	dJ = Fn1972(m, Y)
	a = m.M
	ai = dJ
	goto ak
aj:
	if ah*v+K <= L {
		aj = ah
		goto z
	}
	i = X
	goto d
B:
	dK = Fn1972(m, i)
	a = m.M
	a0 = dK
	goto al
U:
	Fn1983(m, 42, 41808)
	a = m.M
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
W:
	Fn1983(m, 42, 41840)
	a = m.M
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
as:
	Fn1983(m, 42, 41840)
	a = m.M
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	aI = int64(*(*uint32)(unsafe.Add(a, uint32(b)+1048)))
	if aI == 72 {
		goto aa
	}
	if base.F64_lt(B, g) == 0 {
		goto c
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, _consts[88])))
	a4 = base.I32_wrap_i64(aI)
	e = B
at:
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = e
	aJ = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = aJ
	cc = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = cd
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aJ
	ce = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = ce
	Fn698(m, b+1088, b+608, b+592)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	eE = *(*float64)(unsafe.Add(a, uint32(b)+1088))
	if base.F64_eq(eE, float64(0)) != 0 {
		goto au
	}
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = e
	cf = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = ci
	switch a4 + -67 {
	case 0:
		goto C
	case 1, 2, 3, 4, 6, 7, 8, 9, 10, 11, 12, 13:
		goto av
	case 5:
		goto aw
	case 14:
		goto ax
	default:
	}
	if a4 == 195 {
		goto C
	}
av:
	cr = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = cu
	Fn647(m, b+944, b+464, b+448)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
l:
	aN = 1
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = aN
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = e
	G = 0
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = G
	cN = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = cO
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = G
	cP = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = cS
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aN
	cT = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cV
	Fn1922(m, b+1088, b+432, b+416, b+400, b+384, b+368, b+352)
	a = m.M
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	cW = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cX
au:
	bL = base.F64_add(e, float64(1))
	if base.F64_lt(bL, g) != 0 {
		e = bL
		goto at
	}
	goto c
ay:
	if base.F64_eq(A, float64(0)) != 0 {
		goto as
	}
	B = t
	goto s
Y:
	if base.B2i32(E == 0) != 0 {
		al = 1
		goto t
	}
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = b4
	ak = b + 624
	af = *(*int64)(unsafe.Add(a, uint32(ak)+8))
	if af != 1 {
		goto az
	}
	bG = *(*float64)(unsafe.Add(a, uint32(ak)))
	bH = float64(0)
	N = base.F64_gt(bG, bH) | base.F64_lt(bG, bH)
m:
	al = base.B2i32(N == 0)
	goto t
az:
	ax = *(*float64)(unsafe.Add(a, uint32(ak)))
	if af&-129 == 67 {
		dS = 0
		dT = *(*int32)(unsafe.Add(a, _consts[0]))
		dU = *(*int32)(unsafe.Add(a, uint32(dT+base.I32_trunc_sat_f64_u(ax))))
		N = base.B2i32(dU != dS)
		goto m
	}
	if af == 4 {
		N = base.F64_ne(ax, float64(0))
		goto m
	}
	N = base.B2i32(base.I32_trunc_sat_f64_u(ax) != 0)
	goto m
u:
	goto ay
D:
	cL = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = cM
	goto l
e:
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = cK
	goto D
n:
	aM = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = aM
	goto e
C:
	cv = int64(*(*uint32)(unsafe.Add(a, uint32(b)+1048)))
	aL = *(*int64)(unsafe.Add(a, uint32(b)+968))
	o = *(*float64)(unsafe.Add(a, uint32(b)+960))
	eI = *(*float64)(unsafe.Add(a, uint32(b)+1040))
	aq = base.I32_trunc_sat_f64_u(eI)
	bh = *(*int32)(unsafe.Add(a, uint32(f+aq)))
	if bh != -1 {
		bo = bh
		goto aA
	}
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = cx
	bi = b + 560
	ac = float64(0)
	d9 = 0
	bj = *(*int32)(unsafe.Add(a, _consts[0]))
	eJ = *(*float64)(unsafe.Add(a, uint32(bi)))
	S = bj + base.I32_trunc_sat_f64_u(eJ)
	ea = *(*int32)(unsafe.Add(a, uint32(S)+4))
	T = *(*int32)(unsafe.Add(a, uint32(S)+8))
	U = *(*int32)(unsafe.Add(a, uint32(bj+(ea-T)+-4)))
	if U < d9 {
		k = ac
		goto f
	}
	bk = *(*int32)(unsafe.Add(a, uint32(S)))
	if -1 < bk {
		at = bk
		goto E
	}
	cy = *(*int64)(unsafe.Add(a, uint32(bi)+8))
	y = base.I32_wrap_i64(cy)
	if 83 <= y {
		goto aB
	}
	z = 1
o:
	ar = *(*int32)(unsafe.Add(a, uint32(S)+12))
	if -1 < ar {
		goto aC
	}
	if U < T {
		k = ac
		goto f
	}
	ad = base.F64_floor(base.F64_div(base.F64_convert_i32_s(U-T), base.F64_convert_i32_u(z)))
	if base.F64_gt(ad, float64(-2.147483649e+09)) == 0 {
		goto F
	}
	if base.F64_lt(ad, float64(2.147483648e+09)) == 0 {
		goto F
	}
	as = base.I32_trunc_sat_f64_s(ad)
aD:
	if as < 0 {
		k = ac
		goto f
	}
	at = as
E:
	k = base.F64_convert_i32_u(at)
f:
	if base.F64_gt(k, float64(-2.147483649e+09)) == 0 {
		goto G
	}
	if base.F64_lt(k, float64(2.147483648e+09)) == 0 {
		goto G
	}
	bn = base.I32_trunc_sat_f64_s(k)
aE:
	bo = bn
aA:
	if aL == 1 {
		bK = o
		goto aF
	}
	if base.I32_wrap_i64(aL) != 1 {
		goto aG
	}
	cz = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = cA
aH:
	eK = *(*float64)(unsafe.Add(a, uint32(b)+1088))
	bK = eK
aF:
	if (base.F64_lt(o, float64(0))|base.F64_ge(o, base.F64_convert_i32_s(bo))^-1)&base.F64_eq(base.F64_trunc(bK), o) != 0 {
		goto aI
	}
	cD = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = cG
	Fn647(m, b+1088, b+528, b+512)
	a = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
H:
	cH = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = cI
	goto l
ax:
	if base.F64_gt(e, float64(-1)) == 0 {
		goto I
	}
	if base.F64_lt(e, float64(4.294967296e+09)) == 0 {
		goto I
	}
	O = base.I32_trunc_sat_f64_u(e)
aJ:
	aK = 0
	bJ = float64(0)
	if base.F64_ne(e, base.F64_convert_i32_u(O)) != 0 {
		F = aK
		ay = bJ
		goto J
	}
	eG = *(*float64)(unsafe.Add(a, uint32(b)+1040))
	a8 = f + base.I32_trunc_sat_f64_u(eG)
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if a9 != -1 {
		bg = a9
		goto aK
	}
	cn = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = co
	ba = b + 576
	aa = float64(0)
	d2 = 0
	bb = *(*int32)(unsafe.Add(a, _consts[0]))
	eH = *(*float64)(unsafe.Add(a, uint32(ba)))
	P = bb + base.I32_trunc_sat_f64_u(eH)
	d3 = *(*int32)(unsafe.Add(a, uint32(P)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+8))
	R = *(*int32)(unsafe.Add(a, uint32(bb+(d3-Q)+-4)))
	if R < d2 {
		j = aa
		goto g
	}
	bc = *(*int32)(unsafe.Add(a, uint32(P)))
	if -1 < bc {
		ap = bc
		goto K
	}
	cp = *(*int64)(unsafe.Add(a, uint32(ba)+8))
	w = base.I32_wrap_i64(cp)
	if 83 <= w {
		goto aL
	}
	x = 1
p:
	an = *(*int32)(unsafe.Add(a, uint32(P)+12))
	if -1 < an {
		goto aM
	}
	if R < Q {
		j = aa
		goto g
	}
	ab = base.F64_floor(base.F64_div(base.F64_convert_i32_s(R-Q), base.F64_convert_i32_u(x)))
	if base.F64_gt(ab, float64(-2.147483649e+09)) == 0 {
		goto L
	}
	if base.F64_lt(ab, float64(2.147483648e+09)) == 0 {
		goto L
	}
	ao = base.I32_trunc_sat_f64_s(ab)
aN:
	if ao < 0 {
		j = aa
		goto g
	}
	ap = ao
K:
	j = base.F64_convert_i32_u(ap)
g:
	if base.F64_gt(j, float64(-2.147483649e+09)) == 0 {
		goto M
	}
	if base.F64_lt(j, float64(2.147483648e+09)) == 0 {
		goto M
	}
	bf = base.I32_trunc_sat_f64_s(j)
aO:
	bg = bf
aK:
	if uint32(bg) <= uint32(O) {
		F = aK
		ay = bJ
		goto J
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(f+d6+O)+4)))
	F = 1
	ay = base.F64_convert_i32_u(d7)
J:
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = F
	cq = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = cq
	goto l
aw:
	if base.F64_gt(e, float64(-1)) == 0 {
		goto N
	}
	if base.F64_lt(e, float64(4.294967296e+09)) == 0 {
		goto N
	}
	p = base.I32_trunc_sat_f64_u(e)
aP:
	if 2147483646 < uint32(p) {
		goto O
	}
	if base.F64_ne(e, base.F64_convert_i32_u(p)) != 0 {
		goto O
	}
	eF = *(*float64)(unsafe.Add(a, uint32(b)+1040))
	am = f + base.I32_trunc_sat_f64_u(eF)
	dY = *(*int32)(unsafe.Add(a, uint32(am)))
	if uint32(dY) <= uint32(p) {
		goto n
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(am)+8))
	if uint32(dZ) <= uint32(p) {
		goto n
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(am)+4))
	l = *(*int64)(unsafe.Add(a, uint32(f+d0+p<<3)))
	if l == 0 {
		goto n
	}
	if 18444492273895866367 < uint64(l) {
		goto aQ
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = l
	goto e
N:
	if base.F64_gt(e, float64(0)) != 0 {
		goto aR
	}
	a5 = 0
aS:
	p = a5
	goto aP
aR:
	a5 = -1
	goto aS
O:
	cj = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = cm
	Fn647(m, b+928, b+496, b+480)
	a = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	goto D
aQ:
	if l&4398046511104 != 0 {
		a6 = b + 1088
		*(*int64)(unsafe.Add(a, uint32(a6)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(a6))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(l)), float64(2.251799813685248e+15))
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = int64(uint64(l)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = base.F64_convert_i32_u(base.I32_wrap_i64(l))
	goto e
I:
	if base.F64_gt(e, float64(0)) != 0 {
		goto aT
	}
	a7 = 0
aU:
	O = a7
	goto aJ
aT:
	a7 = -1
	goto aU
aL:
	if !(85 <= uint32(w)) {
		x = 2
		goto p
	}
	if !(87 <= uint32(w)) {
		x = 4
		goto p
	}
	if w == 90 {
		goto aV
	}
	bd = 8
aW:
	if w == 89 {
		goto aX
	}
	be = bd
aY:
	x = be
	goto p
aV:
	bd = 4
	goto aW
aX:
	be = 2
	goto aY
L:
	d4 = Fn1972(m, ab)
	a = m.M
	ao = d4
	goto aN
aM:
	if an*x+Q <= R {
		ap = an
		goto K
	}
	j = aa
	goto g
M:
	d5 = Fn1972(m, j)
	a = m.M
	bf = d5
	goto aO
aB:
	if !(85 <= uint32(y)) {
		z = 2
		goto o
	}
	if !(87 <= uint32(y)) {
		z = 4
		goto o
	}
	if y == 90 {
		goto aZ
	}
	bl = 8
a0:
	if y == 89 {
		goto a1
	}
	bm = bl
a2:
	z = bm
	goto o
aZ:
	bl = 4
	goto a0
a1:
	bm = 2
	goto a2
F:
	eb = Fn1972(m, ad)
	a = m.M
	as = eb
	goto aD
aC:
	if ar*z+T <= U {
		at = ar
		goto E
	}
	k = ac
	goto f
G:
	ec = Fn1972(m, k)
	a = m.M
	bn = ec
	goto aE
aG:
	cB = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = cC
	Fn740(m, b+1088, b+544)
	a = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	goto aH
aI:
	if cv == 195 {
		*(*int64)(unsafe.Add(a, uint32(b)+1096)) = 195
		ef = int32(*(*uint8)(unsafe.Add(a, uint32(f+base.I32_trunc_sat_f64_u(base.F64_add(o, base.F64_convert_i32_u(aq))))+4)))
		*(*float64)(unsafe.Add(a, uint32(b)+1088)) = base.F64_convert_i32_u(ef<<3 + 376)
		goto H
	}
	bp = 67
	bq = int32(*(*uint16)(unsafe.Add(a, uint32(a3<<1)+uint32(_consts[4]))))
	au = a3 * 12
	V = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[5])))
	eg = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[6])))
	if uint32(eg) <= uint32(V) {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[5]))) = V + bq
	eh = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*uint8)(unsafe.Add(a, uint32(eh+int32(uint32(V)>>4)))) = uint8(bp)
	av = V
a4:
	br = f + av
	*(*int32)(unsafe.Add(a, uint32(br))) = 1
	ej = int32(*(*uint16)(unsafe.Add(a, uint32(f+base.I32_trunc_sat_f64_u(base.F64_add(base.F64_add(o, o), base.F64_convert_i32_u(aq))))+4)))
	*(*uint16)(unsafe.Add(a, uint32(br)+4)) = uint16(ej)
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = 67
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = base.F64_convert_i32_u(av)
	goto H
a3:
	ei = Fn1985(m, bq, bp)
	a = m.M
	av = ei
	goto a4
v:
	if base.F64_lt(d, float64(0)) != 0 {
		goto a5
	}
	bt = 2147483647
a6:
	if base.F64_ne(d, d) != 0 {
		goto a7
	}
	bu = bt
a8:
	W = bu
	goto ac
a5:
	bt = -2147483648
	goto a6
a7:
	bu = 0
	goto a8
i:
	aR = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = aR
	goto j
h:
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = d
	aO = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = aO
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = c6
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aO
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = c7
	Fn698(m, b+1088, b+208, b+192)
	a = m.M
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
	eM = *(*float64)(unsafe.Add(a, uint32(b)+1088))
	if base.F64_eq(eM, float64(0)) != 0 {
		goto y
	}
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = d
	aP = 1
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = aP
	c8 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = db
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aP
	dc = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = dc
	Fn647(m, b+944, b+176, b+160)
	a = m.M
	ex = m.ExcPending
	if ex != 0 {
		goto a
	}
	aQ = 1
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = aQ
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = d
	H = 0
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = H
	dd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	de = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = de
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = dd
	df = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = di
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aQ
	dj = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dl
	Fn1922(m, b+1088, b+144, b+128, b+112, b+96, b+80, b+64)
	a = m.M
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
	dm = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dn
	goto y
w:
	if base.F64_gt(d, float64(0)) != 0 {
		goto a9
	}
	bv = 0
ba:
	r = bv
	goto ad
a9:
	bv = -1
	goto ba
x:
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c4
	Fn647(m, b+960, b+336, b+320)
	a = m.M
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	goto af
ae:
	if n&4398046511104 != 0 {
		bw = b + 1088
		*(*int64)(unsafe.Add(a, uint32(bw)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(bw))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(n)), float64(2.251799813685248e+15))
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = int64(uint64(n)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = base.F64_convert_i32_u(base.I32_wrap_i64(n))
	goto j
}
func Fn974(m *base.Module) int32 {
	b := m.M
	var a2, a, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg int32
	var bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br int32
	var x, y, z, A, B, c, bs, bt, bu, bv, C, D, E, d, F, bw int64
	var bx, G, H, I, e, J, by, bz, K, L, N, O, f, bA, bB, P int64
	var Q, R, S, g, bC, bD, T, U, V, W, h, bE, bF, X, Y, Z int64
	var aa, i, bG, bH, ab, ac, ad, ae, j, bI, bJ, af, ag, ah, ai, k int64
	var bK, bL, aj, ak, al, am, l, bM, bN, an, ao, ap, aq, n, bO, bP int64
	var ar, as, at, au, o, bQ, bR, av, aw, ax, ay, p, bS, bT, az, aA int64
	var aB, aC, q, bU, bV, aD, aE, aF, aG, r, bW, bX, aH, aI, aJ, aK int64
	var s, bY, bZ, aL, b0, b1, b2, b3, b4, aM, aN, aO, aP, t, b5, b6 int64
	var aQ, aR, aS, aT, u, b7, b8, aU, aV, aW, aX, v, b9, ca, aY, aZ int64
	var a0, a1, w, cb, cc int64
	a2 = m.G0
	a = a2 - 2368
	m.G0 = a
	x = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2360)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+2352)) = x
	a3 = *(*int32)(unsafe.Add(b, _consts[89]))
	if a3 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, _consts[89])) = 1
	y = 4678810103791484928
	*(*int64)(unsafe.Add(b, uint32(a)+2336)) = y
	z = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2344)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+1328)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = z
	Fn653(m, a+2352, a+1328)
	b = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	A = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2328)) = A
	B = 4679401091291414528
	*(*int64)(unsafe.Add(b, uint32(a)+2320)) = B
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2312)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2304)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = c
	bs = *(*int64)(unsafe.Add(b, uint32(a)+2352))
	*(*int64)(unsafe.Add(b, uint32(a)+1312)) = bs
	bt = *(*int64)(unsafe.Add(b, uint32(a)+2360))
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = bt
	bu = *(*int64)(unsafe.Add(b, _consts[90]))
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = bu
	bv = *(*int64)(unsafe.Add(b, _consts[91]))
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = bv
	Fn949(m, a+2288, a+1312, a+1296, a+1280, a+1264, 3)
	b = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	C = 4674239433954820096
	*(*int64)(unsafe.Add(b, uint32(a)+2272)) = C
	D = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2280)) = D
	E = 4679401641047228416
	*(*int64)(unsafe.Add(b, uint32(a)+2256)) = E
	d = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2264)) = d
	F = 4679402190803042304
	*(*int64)(unsafe.Add(b, uint32(a)+2240)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+2248)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = d
	bw = *(*int64)(unsafe.Add(b, uint32(a)+2352))
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = bw
	bx = *(*int64)(unsafe.Add(b, uint32(a)+2360))
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = bx
	Fn949(m, a+2288, a+1248, a+1232, a+1216, a+1200, 3)
	b = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	G = 4677039890070765568
	*(*int64)(unsafe.Add(b, uint32(a)+2224)) = G
	H = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2232)) = H
	I = 4679399991779786752
	*(*int64)(unsafe.Add(b, uint32(a)+2208)) = I
	e = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2216)) = e
	J = 4679400541535600640
	*(*int64)(unsafe.Add(b, uint32(a)+2192)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+2200)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = I
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = e
	by = *(*int64)(unsafe.Add(b, uint32(a)+2352))
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = by
	bz = *(*int64)(unsafe.Add(b, uint32(a)+2360))
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = bz
	Fn949(m, a+2288, a+1184, a+1168, a+1152, a+1136, 3)
	b = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	K = 4677040989582393344
	*(*int64)(unsafe.Add(b, uint32(a)+2176)) = K
	L = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2184)) = L
	N = 4679402740558856192
	*(*int64)(unsafe.Add(b, uint32(a)+2160)) = N
	O = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2168)) = O
	f = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2152)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+2144)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = K
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = L
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = N
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = O
	bA = *(*int64)(unsafe.Add(b, uint32(a)+2352))
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = bA
	bB = *(*int64)(unsafe.Add(b, uint32(a)+2360))
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = bB
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = f
	Fn949(m, a+2288, a+1120, a+1104, a+1088, a+1072, 3)
	b = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	P = 4677043188605648896
	*(*int64)(unsafe.Add(b, uint32(a)+2128)) = P
	Q = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2136)) = Q
	R = 4679403290314670080
	*(*int64)(unsafe.Add(b, uint32(a)+2112)) = R
	S = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2120)) = S
	g = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+2096)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = P
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = R
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = S
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = g
	bC = *(*int64)(unsafe.Add(b, uint32(a)+2352))
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = bC
	bD = *(*int64)(unsafe.Add(b, uint32(a)+2360))
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = bD
	Fn949(m, a+2288, a+1056, a+1040, a+1024, a+1008, 3)
	b = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	T = 4677045387628904448
	*(*int64)(unsafe.Add(b, uint32(a)+2080)) = T
	U = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = U
	V = 4679403840070483968
	*(*int64)(unsafe.Add(b, uint32(a)+2064)) = V
	W = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2072)) = W
	h = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2056)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+2048)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = T
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = U
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = V
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = W
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = h
	bE = *(*int64)(unsafe.Add(b, uint32(a)+2352))
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = bE
	bF = *(*int64)(unsafe.Add(b, uint32(a)+2360))
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = bF
	Fn949(m, a+2288, a+992, a+976, a+960, a+944, 3)
	b = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	X = 4677047586652160000
	*(*int64)(unsafe.Add(b, uint32(a)+2032)) = X
	Y = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2040)) = Y
	Z = 4679413735675133952
	*(*int64)(unsafe.Add(b, uint32(a)+2016)) = Z
	aa = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2024)) = aa
	i = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2008)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+2000)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = X
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = Y
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = Z
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = aa
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = i
	bG = *(*int64)(unsafe.Add(b, uint32(a)+2352))
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = bG
	bH = *(*int64)(unsafe.Add(b, uint32(a)+2360))
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = bH
	Fn949(m, a+2288, a+928, a+912, a+896, a+880, 3)
	b = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	ab = 4677049785675415552
	*(*int64)(unsafe.Add(b, uint32(a)+1984)) = ab
	ac = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1992)) = ac
	ad = 4679395043977461760
	*(*int64)(unsafe.Add(b, uint32(a)+1968)) = ad
	ae = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1976)) = ae
	j = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1960)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+1952)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = ab
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = ac
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = ad
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = ae
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = j
	bI = *(*int64)(unsafe.Add(b, uint32(a)+2352))
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = bI
	bJ = *(*int64)(unsafe.Add(b, uint32(a)+2360))
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = bJ
	Fn949(m, a+2288, a+864, a+848, a+832, a+816, 3)
	b = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	af = 4677050885187043328
	*(*int64)(unsafe.Add(b, uint32(a)+1936)) = af
	ag = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1944)) = ag
	ah = 4679395593733275648
	*(*int64)(unsafe.Add(b, uint32(a)+1920)) = ah
	ai = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1928)) = ai
	k = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1912)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+1904)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = af
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = ag
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = ah
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = ai
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = k
	bK = *(*int64)(unsafe.Add(b, uint32(a)+2352))
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = bK
	bL = *(*int64)(unsafe.Add(b, uint32(a)+2360))
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = bL
	Fn949(m, a+2288, a+800, a+784, a+768, a+752, 3)
	b = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	aj = 4677051984698671104
	*(*int64)(unsafe.Add(b, uint32(a)+1888)) = aj
	ak = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1896)) = ak
	al = 4679396143489089536
	*(*int64)(unsafe.Add(b, uint32(a)+1872)) = al
	am = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1880)) = am
	l = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1864)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+1856)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = aj
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = ak
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = al
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = am
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = l
	bM = *(*int64)(unsafe.Add(b, uint32(a)+2352))
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = bM
	bN = *(*int64)(unsafe.Add(b, uint32(a)+2360))
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = bN
	Fn949(m, a+2288, a+736, a+720, a+704, a+688, 3)
	b = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	an = 4677053084210298880
	*(*int64)(unsafe.Add(b, uint32(a)+1840)) = an
	ao = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1848)) = ao
	ap = 4679396693244903424
	*(*int64)(unsafe.Add(b, uint32(a)+1824)) = ap
	aq = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1832)) = aq
	n = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1816)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+1808)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = an
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = ao
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = ap
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = aq
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = n
	bO = *(*int64)(unsafe.Add(b, uint32(a)+2352))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = bO
	bP = *(*int64)(unsafe.Add(b, uint32(a)+2360))
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = bP
	Fn949(m, a+2288, a+672, a+656, a+640, a+624, 3)
	b = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	ar = 4677054183721926656
	*(*int64)(unsafe.Add(b, uint32(a)+1792)) = ar
	as = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1800)) = as
	at = 4679397243000717312
	*(*int64)(unsafe.Add(b, uint32(a)+1776)) = at
	au = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1784)) = au
	o = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1768)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+1760)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = ar
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = as
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = at
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = au
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = o
	bQ = *(*int64)(unsafe.Add(b, uint32(a)+2352))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = bQ
	bR = *(*int64)(unsafe.Add(b, uint32(a)+2360))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = bR
	Fn949(m, a+2288, a+608, a+592, a+576, a+560, 3)
	b = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	av = 4677055283233554432
	*(*int64)(unsafe.Add(b, uint32(a)+1744)) = av
	aw = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1752)) = aw
	ax = 4679397792756531200
	*(*int64)(unsafe.Add(b, uint32(a)+1728)) = ax
	ay = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1736)) = ay
	p = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1720)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+1712)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = av
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = aw
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = ax
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = ay
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = p
	bS = *(*int64)(unsafe.Add(b, uint32(a)+2352))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = bS
	bT = *(*int64)(unsafe.Add(b, uint32(a)+2360))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = bT
	Fn949(m, a+2288, a+544, a+528, a+512, a+496, 3)
	b = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	az = 4677056382745182208
	*(*int64)(unsafe.Add(b, uint32(a)+1696)) = az
	aA = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = aA
	aB = 4679398342512345088
	*(*int64)(unsafe.Add(b, uint32(a)+1680)) = aB
	aC = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1688)) = aC
	q = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1672)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+1664)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = az
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = aA
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = aB
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = aC
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = q
	bU = *(*int64)(unsafe.Add(b, uint32(a)+2352))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = bU
	bV = *(*int64)(unsafe.Add(b, uint32(a)+2360))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = bV
	Fn949(m, a+2288, a+480, a+464, a+448, a+432, 3)
	b = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	aD = 4677057482256809984
	*(*int64)(unsafe.Add(b, uint32(a)+1648)) = aD
	aE = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1656)) = aE
	aF = 4679398892268158976
	*(*int64)(unsafe.Add(b, uint32(a)+1632)) = aF
	aG = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = aG
	r = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+1616)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = aD
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = aE
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = aF
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = aG
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = r
	bW = *(*int64)(unsafe.Add(b, uint32(a)+2352))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = bW
	bX = *(*int64)(unsafe.Add(b, uint32(a)+2360))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = bX
	Fn949(m, a+2288, a+416, a+400, a+384, a+368, 3)
	b = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	aH = 4677058581768437760
	*(*int64)(unsafe.Add(b, uint32(a)+1600)) = aH
	aI = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1608)) = aI
	aJ = 4679399442023972864
	*(*int64)(unsafe.Add(b, uint32(a)+1584)) = aJ
	aK = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1592)) = aK
	s = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+1568)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = aH
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = aI
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = aJ
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = aK
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = s
	bY = *(*int64)(unsafe.Add(b, uint32(a)+2352))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = bY
	bZ = *(*int64)(unsafe.Add(b, uint32(a)+2360))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = bZ
	Fn949(m, a+2288, a+352, a+336, a+320, a+304, 3)
	b = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = 4644477853214179328
	bl = Fn975(m)
	b = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(b, uint32(a)+1536)) = base.F64_convert_i32_u(bl)
	aL = 7
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = aL
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = aL
	b0 = *(*int64)(unsafe.Add(b, uint32(a)+2352))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = b0
	b1 = *(*int64)(unsafe.Add(b, uint32(a)+2360))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = b1
	b2 = *(*int64)(unsafe.Add(b, uint32(a)+1552))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = b2
	b3 = *(*int64)(unsafe.Add(b, uint32(a)+1560))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = b3
	b4 = *(*int64)(unsafe.Add(b, uint32(a)+1536))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = b4
	Fn715(m, a+2288, a+288, a+272, a+256, 0)
	b = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	aM = 4677059681280065536
	*(*int64)(unsafe.Add(b, uint32(a)+1520)) = aM
	aN = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = aN
	aO = 4679402740558856192
	*(*int64)(unsafe.Add(b, uint32(a)+1504)) = aO
	aP = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = aP
	t = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+1488)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = aM
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = aN
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = aO
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = aP
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = t
	b5 = *(*int64)(unsafe.Add(b, uint32(a)+2352))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = b5
	b6 = *(*int64)(unsafe.Add(b, uint32(a)+2360))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = b6
	Fn949(m, a+2288, a+240, a+224, a+208, a+192, 3)
	b = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	aQ = 4677060780791693312
	*(*int64)(unsafe.Add(b, uint32(a)+1472)) = aQ
	aR = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = aR
	aS = 4679403290314670080
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = aS
	aT = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = aT
	u = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = aQ
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = aR
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = aS
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = aT
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = u
	b7 = *(*int64)(unsafe.Add(b, uint32(a)+2352))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = b7
	b8 = *(*int64)(unsafe.Add(b, uint32(a)+2360))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = b8
	Fn949(m, a+2288, a+176, a+160, a+144, a+128, 3)
	b = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	aU = 4677061880303321088
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = aU
	aV = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = aV
	aW = 4679403840070483968
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = aW
	aX = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = aX
	v = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = aU
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = aV
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = aW
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = aX
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = v
	b9 = *(*int64)(unsafe.Add(b, uint32(a)+2352))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = b9
	ca = *(*int64)(unsafe.Add(b, uint32(a)+2360))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = ca
	Fn949(m, a+2288, a+112, a+96, a+80, a+64, 3)
	b = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	aY = 4677062979814948864
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = aY
	aZ = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = aZ
	a0 = 4679413735675133952
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = a0
	a1 = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = a1
	w = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+1344)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = aY
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = aZ
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = a0
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = a1
	*(*int64)(unsafe.Add(b, uint32(a))) = w
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = w
	cb = *(*int64)(unsafe.Add(b, uint32(a)+2352))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = cb
	cc = *(*int64)(unsafe.Add(b, uint32(a)+2360))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = cc
	Fn949(m, a+2288, a+48, a+32, a+16, a, 3)
	b = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
b:
	m.G0 = a + 2368
	return 62408
a:
	return 0
}
func Fn1034(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, bW, b, aB, P, Q, R, e, d, i, g, aC, bX, aD, aE, aF int32
	var bY, bZ, b0, aG, aH, b1, b2, aI, ai, aj, G, aJ, b3, b4, aK, b5 int32
	var aL, b6, aM, aN, l, n, aO, b7, b8, b9, ca, cb, cc, cd, aP, aQ int32
	var aR, aS, H, ce, c, cf, S, cg, aT, ch, ci, s, t, aU, aV, cj int32
	var ck, h, cl, T, U, ak, aW, al, aX, cm, cn, co, aY, aZ, am, cp int32
	var cq, a0, an, ao, I, a1, cr, cs, a2, ct, a3, cu, a4, a5, z, V int32
	var a6, J, cv, cw, cx, cy, cz, ap, cA, cB, cC, a7, cD, cE, a8, a9 int32
	var cF, cG, ba, aq, ar, K, bb, cH, cI, bc, cJ, bd, cK, be, bf, W int32
	var X, bg, cL, cM, cN, cO, cP, j, k, cQ, bh, L, o, bi, as, cR int32
	var cS, cT, cU, bj, bk, bl, cV, bm, Y, cW, Z, aa, bn, N, bo, bp int32
	var O, at, cX, au, av, cY, aw, bq, ax, br, cZ, c0, c1, c2, c3, u int32
	var c4, c5, c6, bs, bt, ay, bu, bv, c7, az, c8, c9, da, db, dc int32
	var f, A, dd, de, B, df, dg, C, dh, di, dj, dk, dl, bw, dm, bx int64
	var p, dn, do, dp, dq, dr, ds, dt, du, dv, dw, D, by, bz, E, bA int64
	var bB, bC, dx, dy, dz, dA, dB, dC, bD, ab, dD, dE, ac, dF, dG, dH int64
	var dI, dJ, dK, dL, dM, v, dN, dO, bE, bF, bG, ad, dP, dQ, dR, dS int64
	var bH, bI, bJ, bK, bL, w, bM, dT, dU, dV, dW, dX, dY, bN, dZ, d0 int64
	var d1, d2, d3, d4, d5, d6, d7, d8, d9, ea, eb, ec, ed, ee, ef, eg int64
	var eh, ei, ej, q, ae, ek, el, em, bO, bP, bQ, af, en, eo, ep, bR int64
	var eq, bS, er, bT, es, et, eu, aA, ev, ew, bU, x, ex, ey, ez, bV float64
	var eA, ag, eB, ah, r, eC, eD, y float64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = b0, b2, b3, b8, cb, ch, co, cq, cr, cw, cy, cE, cG, cH, cM, cO
	F = 0
	bW = m.G0
	b = bW - 1120
	m.G0 = b
	aB = -1
	P = F
	Q = F
	R = F
	e = F
	d = F
C:
	switch aB + -1 {
	case 0:
		l = P
		n = Q
		aO = R
		goto k
	case 1:
		z = P
		V = Q
		a6 = R
		J = e
		goto l
	case 2:
		W = P
		X = Q
		bg = R
		goto m
	default:
	}
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = f
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	g = i + l1
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(g)+32)))
	if aC != 11 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1108)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1104)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1112)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1116)) = i
	Fn1968(m, l1)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
b:
	bR = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bR
	*(*int64)(unsafe.Add(a, uint32(l0))) = bR
	m.G0 = b + 1120
	return
a:
	c6 = int32(m.ExcTag)
	ep = int64(m.ExcVals[0])
	m.ExcPending = 0
	if c6 == 0 {
		goto E
	}
	m.ExcPending = 1
F:
	return
e:
	bP = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = bQ
	af = 0
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+1104)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1108)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+1112)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+1116)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = af
	en = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = eo
	Fn1291(m, b+720, b+104, b+88, b+72)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	goto b
h:
	bO = 0
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bO
	goto e
i:
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(k)+33)))
	bU = *(*float64)(unsafe.Add(a, uint32(b)+952))
	if cQ != 1 {
		goto G
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = 1
	if base.F64_ne(bU, float64(0)) != 0 {
		goto H
	}
	x = float64(2)
I:
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = x
	bh = *(*int32)(unsafe.Add(a, uint32(b)+1064))
	switch bh + -67 {
	case 0:
		goto n
	case 1, 2, 3, 4, 6, 7, 8, 9, 10, 11, 12, 13:
		goto J
	case 5:
		goto K
	case 14:
		goto L
	default:
	}
	if bh == 195 {
		goto n
	}
J:
	*(*int32)(unsafe.Add(a, uint32(b)+1104)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1108)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1112)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+1116)) = j
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = d5
	Fn647(m, b+608, b+328, b+312)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+616))
	eC = *(*float64)(unsafe.Add(a, uint32(b)+608))
	u = d
	q = d6
	y = eC
c:
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = q
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = y
	ae = 0
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+1104)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+1108)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1112)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+1116)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = q
	ek = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ek
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ae
	el = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = el
	em = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = em
	Fn1291(m, b+576, b+296, b+280, b+264)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	goto b
m:
	if bg != 0 {
		goto M
	}
	bF = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = bG
	ad = 0
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+1104)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1108)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1112)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+1116)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = ad
	dP = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = dQ
	Fn1291(m, b+704, b+520, b+504, b+488)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	cM = 0
	cN = *(*int32)(unsafe.Add(a, _consts[92]))
	*(*int32)(unsafe.Add(a, _consts[92])) = cN + -1
	dR = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = dS
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = 4607182418800017408
	bH = 2
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bH
	ev = *(*float64)(unsafe.Add(a, uint32(b)+704))
	*(*float64)(unsafe.Add(a, uint32(b)+952)) = ev
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = bH
	j = W
	k = X
	goto i
N:
	dN = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = dO
	if aC != 0 {
		goto O
	}
	aA = float64(1)
P:
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = aA
	bE = 2
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = bE
	*(*float64)(unsafe.Add(a, uint32(b)+952)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = bE
	cD = *(*int32)(unsafe.Add(a, uint32(b)+1080))
	if cD != 6 {
		j = i
		k = g
		goto i
	}
	cE = 0
	a8 = *(*int32)(unsafe.Add(a, _consts[92]))
	a9 = a8 + 1
	*(*int32)(unsafe.Add(a, _consts[92])) = a9
	cF = *(*int32)(unsafe.Add(a, _consts[93]))
	if a8 < cF {
		bd = a9
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1108)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1104)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1112)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1116)) = i
	cG = 0
	ba = *(*int32)(unsafe.Add(a, _consts[92]))
	aq = *(*int32)(unsafe.Add(a, _consts[93]))
	if ba <= aq {
		bb = aq
		goto Q
	}
	ar = aq
R:
	if ar != 0 {
		goto S
	}
	K = 8
T:
	if K < ba {
		ar = K
		goto R
	}
	*(*int32)(unsafe.Add(a, _consts[93])) = K
	bb = K
Q:
	cH = 0
	cI = *(*int32)(unsafe.Add(a, _consts[94]))
	bc = Fn461(m, cI, bb*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[94])) = bc
	if bc != 0 {
		goto U
	}
	Fn1119(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	if a6 != 0 {
		goto V
	}
	ac = 0
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+1104)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1108)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+1112)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+1116)) = z
	dF = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dI
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ac
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dK
	Fn1928(m, b+768, b+56, b+40, b+24, b+8)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	cw = 0
	cx = *(*int32)(unsafe.Add(a, _consts[92]))
	*(*int32)(unsafe.Add(a, _consts[92])) = cx + -1
	goto b
d:
	*(*int32)(unsafe.Add(a, uint32(b)+1104)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1108)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1112)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+1116)) = s
	dB = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = dC
	aU = b + 800
	aV = b + 120
	cj = 0
	ck = m.G0
	h = ck - 48
	m.G0 = h
	cl = *(*int32)(unsafe.Add(a, _consts[0]))
	T = Fn2061(m, cj, 2)
	a = m.M
	U = cl + T
	et = *(*float64)(unsafe.Add(a, uint32(aV)))
	*(*float64)(unsafe.Add(a, uint32(U)+24)) = et
	bD = *(*int64)(unsafe.Add(a, uint32(aV)+8))
	*(*uint8)(unsafe.Add(a, uint32(U)+32)) = uint8(bD)
	if uint32(base.I32_wrap_i64(bD)) < 3 {
		goto W
	}
	Fn2012(m, T)
	a = m.M
W:
	ak = 2
	*(*uint8)(unsafe.Add(a, uint32(U)+16)) = uint8(ak)
	*(*int64)(unsafe.Add(a, uint32(U)+8)) = 0
	aW = 0
	al = Fn2053(m, aW, ak)
	a = m.M
	aX = *(*int32)(unsafe.Add(a, _consts[95]))
	cm = Fn2060(m, aX+ak, T)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(h)+32)) = base.F64_convert_i32_u(cm)
	ab = 6
	*(*int64)(unsafe.Add(a, uint32(h)+40)) = ab
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = ab
	dD = *(*int64)(unsafe.Add(a, uint32(h)+32))
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = dD
	Fn2059(m, al, aW, h+16)
	a = m.M
	cn = Fn2060(m, aX+3, T)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(h)+32)) = base.F64_convert_i32_u(cn)
	*(*int64)(unsafe.Add(a, uint32(h)+40)) = ab
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = ab
	dE = *(*int64)(unsafe.Add(a, uint32(h)+32))
	*(*int64)(unsafe.Add(a, uint32(h))) = dE
	Fn2059(m, al, 1, h)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(aU)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(aU))) = base.F64_convert_i32_u(al)
	m.G0 = h + 48
	co = 0
	aY = *(*int32)(unsafe.Add(a, _consts[92]))
	aZ = aY + 1
	*(*int32)(unsafe.Add(a, _consts[92])) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = 72
	eu = *(*float64)(unsafe.Add(a, uint32(b)+800))
	am = base.I32_trunc_sat_f64_u(eu)
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = base.F64_convert_i32_u(am)
	cp = *(*int32)(unsafe.Add(a, _consts[93]))
	if aY < cp {
		a3 = aZ
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1108)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+1104)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1112)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+1116)) = s
	cq = 0
	a0 = *(*int32)(unsafe.Add(a, _consts[92]))
	an = *(*int32)(unsafe.Add(a, _consts[93]))
	if a0 <= an {
		a1 = an
		goto X
	}
	ao = an
Y:
	if ao != 0 {
		goto Z
	}
	I = 8
aa:
	if I < a0 {
		ao = I
		goto Y
	}
	*(*int32)(unsafe.Add(a, _consts[93])) = I
	a1 = I
X:
	cr = 0
	cs = *(*int32)(unsafe.Add(a, _consts[94]))
	a2 = Fn461(m, cs, a1*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[94])) = a2
	if a2 != 0 {
		goto ab
	}
	Fn1119(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	if aO != 0 {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1104)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1108)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1112)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+1116)) = l
	dk = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = dl
	Fn807(m, b+864, b+216)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	b8 = 0
	b9 = *(*int32)(unsafe.Add(a, _consts[92]))
	*(*int32)(unsafe.Add(a, _consts[92])) = b9 + -1
	bS = *(*float64)(unsafe.Add(a, uint32(b)+864))
	*(*float64)(unsafe.Add(a, uint32(b)+1032)) = bS
	bw = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = bw
	ca = *(*int32)(unsafe.Add(a, _consts[96]))
	if ca != 0 {
		bx = bw
		bT = bS
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1108)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1104)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1112)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+1116)) = l
	cb = Fn967(m)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	dm = int64(*(*uint32)(unsafe.Add(a, uint32(b)+1024)))
	er = *(*float64)(unsafe.Add(a, uint32(b)+1032))
	bx = dm
	bT = er
ad:
	if base.I32_wrap_i64(bx) != 6 {
		s = l
		t = n
		goto d
	}
	if base.I32_trunc_sat_f64_u(bT) != 62376 {
		s = l
		t = n
		goto d
	}
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+1104)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1108)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1112)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+1116)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = p
	dn = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = do
	cd = 0
	aP = Fn1032(m, b+200, b+184, cd)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+1104)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1108)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1112)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+1116)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = p
	dp = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = dq
	aQ = 1
	aR = Fn1032(m, b+168, b+152, aQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+1104)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1108)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1112)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+1116)) = l
	dr = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ds
	aS = b + 816
	H = b + 136
	ce = m.G0
	c = ce - 96
	m.G0 = c
	cf = *(*int32)(unsafe.Add(a, _consts[0]))
	es = *(*float64)(unsafe.Add(a, uint32(H)))
	S = cf + base.I32_trunc_sat_f64_u(es)
	*(*uint8)(unsafe.Add(a, uint32(S)+34)) = uint8(aQ)
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(S)+32)))
	switch cg {
	case 0:
		goto ae
	case 1:
		goto af
	default:
	}
	E = *(*int64)(unsafe.Add(a, uint32(S)))
	if 18444492273895866367 < uint64(E) {
		goto ag
	}
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = E
q:
	bA = *(*int64)(unsafe.Add(a, uint32(c)+72))
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(c)+64))
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = bB
	*(*int64)(unsafe.Add(a, uint32(c))) = bB
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = bA
	Fn1091(m, c+64, aR, c)
	a = m.M
r:
	bC = 0
	*(*int64)(unsafe.Add(a, uint32(aS)+8)) = bC
	*(*int64)(unsafe.Add(a, uint32(aS))) = bC
	m.G0 = c + 96
	goto b
D:
	A = *(*int64)(unsafe.Add(a, uint32(g)))
	if 18444492273895866367 < uint64(A) {
		goto ah
	}
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = A
s:
	dd = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = de
	B = *(*int64)(unsafe.Add(a, uint32(g)+8))
	if 18444492273895866367 < uint64(B) {
		goto ai
	}
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = B
t:
	df = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = dg
	C = *(*int64)(unsafe.Add(a, uint32(g)+16))
	if 18444492273895866367 < uint64(C) {
		goto aj
	}
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = C
u:
	dh = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = di
	bY = *(*int32)(unsafe.Add(a, uint32(g)+28))
	if bY != 1 {
		goto N
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+1080))
	if bZ != 6 {
		s = i
		t = g
		goto d
	}
	eq = *(*float64)(unsafe.Add(a, uint32(b)+1072))
	if base.I32_trunc_sat_f64_u(eq) != 67648 {
		s = i
		t = g
		goto d
	}
	dj = int64(*(*uint32)(unsafe.Add(a, uint32(b)+1048)))
	if dj != 32 {
		s = i
		t = g
		goto d
	}
	b0 = 0
	aG = *(*int32)(unsafe.Add(a, _consts[92]))
	aH = aG + 1
	*(*int32)(unsafe.Add(a, _consts[92])) = aH
	b1 = *(*int32)(unsafe.Add(a, _consts[93]))
	if aG < b1 {
		aL = aH
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1108)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1104)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1112)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1116)) = i
	b2 = 0
	aI = *(*int32)(unsafe.Add(a, _consts[92]))
	ai = *(*int32)(unsafe.Add(a, _consts[93]))
	if aI <= ai {
		aJ = ai
		goto ak
	}
	aj = ai
al:
	if aj != 0 {
		goto am
	}
	G = 8
an:
	if G < aI {
		aj = G
		goto al
	}
	*(*int32)(unsafe.Add(a, _consts[93])) = G
	aJ = G
ak:
	b3 = 0
	b4 = *(*int32)(unsafe.Add(a, _consts[94]))
	aK = Fn461(m, b4, aJ*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[94])) = aK
	if aK != 0 {
		goto ao
	}
	Fn1119(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	if A&4398046511104 != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+1108)) = e
		*(*int32)(unsafe.Add(a, uint32(b)+1104)) = d
		*(*int32)(unsafe.Add(a, uint32(b)+1112)) = g
		*(*int32)(unsafe.Add(a, uint32(b)+1116)) = i
		aD = b + 912
		*(*int64)(unsafe.Add(a, uint32(aD)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aD))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(A)), float64(2.251799813685248e+15))
		goto s
	}
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = int64(uint64(A)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = base.F64_convert_i32_u(base.I32_wrap_i64(A))
	goto s
ai:
	if B&4398046511104 != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+1108)) = e
		*(*int32)(unsafe.Add(a, uint32(b)+1104)) = d
		*(*int32)(unsafe.Add(a, uint32(b)+1112)) = g
		*(*int32)(unsafe.Add(a, uint32(b)+1116)) = i
		aE = b + 896
		*(*int64)(unsafe.Add(a, uint32(aE)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aE))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(B)), float64(2.251799813685248e+15))
		goto t
	}
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = int64(uint64(B)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = base.F64_convert_i32_u(base.I32_wrap_i64(B))
	goto t
aj:
	if C&4398046511104 != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+1108)) = e
		*(*int32)(unsafe.Add(a, uint32(b)+1104)) = d
		*(*int32)(unsafe.Add(a, uint32(b)+1112)) = g
		*(*int32)(unsafe.Add(a, uint32(b)+1116)) = i
		aF = b + 880
		*(*int64)(unsafe.Add(a, uint32(aF)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aF))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(C)), float64(2.251799813685248e+15))
		goto u
	}
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = int64(uint64(C)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = base.F64_convert_i32_u(base.I32_wrap_i64(C))
	goto u
v:
	b6 = *(*int32)(unsafe.Add(a, _consts[94]))
	aM = b6 + aL*164 + -164
	aN = b + 540
	if aN == 0 {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(aM)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(aM))) = aN
	l = i
	n = g
	aO = 0
	goto k
ao:
	b5 = *(*int32)(unsafe.Add(a, _consts[92]))
	aL = b5
	goto v
am:
	G = aj << 1
	goto an
ap:
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	ch = 0
	ci = *(*int32)(unsafe.Add(a, _consts[92]))
	*(*int32)(unsafe.Add(a, _consts[92])) = ci + -1
	*(*int32)(unsafe.Add(a, uint32(b)+1104)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1108)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1112)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+1116)) = l
	dx = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = dy
	dz = *(*int64)(unsafe.Add(a, _consts[97]))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = dz
	dA = *(*int64)(unsafe.Add(a, _consts[98]))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = dA
	Fn883(m, b+1088, b+248, b+232)
	a = m.M
	goto b
af:
	D = *(*int64)(unsafe.Add(a, uint32(S)))
	if 18444492273895866367 < uint64(D) {
		goto aq
	}
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = D
w:
	by = *(*int64)(unsafe.Add(a, uint32(c)+72))
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(c)+64))
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = bz
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = bz
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = by
	Fn1091(m, c+64, aP, c+48)
	a = m.M
	goto r
ae:
	dt = *(*int64)(unsafe.Add(a, uint32(H)))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(H)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = du
	aT = c + 80
	Fn1181(m, aT, c+32, aP)
	a = m.M
	dv = *(*int64)(unsafe.Add(a, uint32(H)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(H)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = dw
	Fn1090(m, aT, c+16, aR)
	a = m.M
	goto r
aq:
	if D&4398046511104 != 0 {
		Fn1964(m, c+64, D)
		a = m.M
		goto w
	}
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = int64(uint64(D)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(c)+64)) = base.F64_convert_i32_u(base.I32_wrap_i64(D))
	goto w
ag:
	if E&4398046511104 != 0 {
		Fn1964(m, c+64, E)
		a = m.M
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = int64(uint64(E)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(c)+64)) = base.F64_convert_i32_u(base.I32_wrap_i64(E))
	goto q
p:
	cu = *(*int32)(unsafe.Add(a, _consts[94]))
	a4 = cu + a3*164 + -164
	a5 = b + 540
	if a5 == 0 {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(a4)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(a4))) = a5
	z = s
	V = t
	a6 = 0
	J = am
	goto l
ab:
	ct = *(*int32)(unsafe.Add(a, _consts[92]))
	a3 = ct
	goto p
Z:
	I = ao << 1
	goto aa
ar:
	base.Wasm_trap_unreachable()
	for {
	}
V:
	cy = 0
	cz = *(*int32)(unsafe.Add(a, _consts[92]))
	*(*int32)(unsafe.Add(a, _consts[92])) = cz + -1
	dL = *(*int64)(unsafe.Add(a, _consts[97]))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = dL
	dM = *(*int64)(unsafe.Add(a, _consts[98]))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = dM
	ap = z + J
	cA = *(*int32)(unsafe.Add(a, uint32(ap)))
	if uint32(cA) < 2 {
		goto h
	}
	cB = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	if uint32(cB) <= 1 {
		goto h
	}
	cC = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	v = *(*int64)(unsafe.Add(a, uint32(z+cC)+8))
	if v == 0 {
		goto h
	}
	if !(18444492273895866367 < uint64(v)) {
		*(*int64)(unsafe.Add(a, uint32(b)+760)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+752)) = v
		goto e
	}
	if v&4398046511104 != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+1108)) = J
		*(*int32)(unsafe.Add(a, uint32(b)+1104)) = d
		*(*int32)(unsafe.Add(a, uint32(b)+1112)) = V
		*(*int32)(unsafe.Add(a, uint32(b)+1116)) = z
		a7 = b + 752
		*(*int64)(unsafe.Add(a, uint32(a7)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(a7))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(v)), float64(2.251799813685248e+15))
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = int64(uint64(v)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = base.F64_convert_i32_u(base.I32_wrap_i64(v))
	goto e
O:
	aA = float64(0)
	goto P
o:
	cK = *(*int32)(unsafe.Add(a, _consts[94]))
	be = cK + bd*164 + -164
	bf = b + 540
	if bf == 0 {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(be)+4)) = 3
	*(*int32)(unsafe.Add(a, uint32(be))) = bf
	W = i
	X = g
	bg = 0
	goto m
U:
	cJ = *(*int32)(unsafe.Add(a, _consts[92]))
	bd = cJ
	goto o
S:
	K = ar << 1
	goto T
as:
	base.Wasm_trap_unreachable()
	for {
	}
M:
	cO = 0
	cP = *(*int32)(unsafe.Add(a, _consts[92]))
	*(*int32)(unsafe.Add(a, _consts[92])) = cP + -1
	bI = *(*int64)(unsafe.Add(a, _consts[97]))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = bI
	bJ = *(*int64)(unsafe.Add(a, _consts[98]))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = 0
	bK = 2
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bK
	ew = *(*float64)(unsafe.Add(a, uint32(b)+680))
	*(*float64)(unsafe.Add(a, uint32(b)+952)) = ew
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = bK
	j = W
	k = X
	goto i
n:
	*(*int32)(unsafe.Add(a, uint32(b)+1104)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1108)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1112)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+1116)) = j
	ef = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ei
	Fn688(m, b+624, b+392, b+376)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	ej = *(*int64)(unsafe.Add(a, uint32(b)+632))
	eD = *(*float64)(unsafe.Add(a, uint32(b)+624))
	u = d
	q = ej
	y = eD
	goto c
G:
	if base.F64_eq(bU, float64(0)) != 0 {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1104)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1108)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1112)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+1116)) = j
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ea
	Fn806(m, b+560, b+440, b+424)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	goto b
H:
	x = float64(1)
	goto I
L:
	bV = float64(0)
	bN = 0
	if base.F64_ne(x, base.F64_trunc(x)) != 0 {
		u = d
		q = bN
		y = bV
		goto c
	}
	eA = *(*float64)(unsafe.Add(a, uint32(b)+1056))
	bj = j + base.I32_trunc_sat_f64_u(eA)
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	if bk != -1 {
		bq = bk
		ax = d
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1108)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1104)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1112)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+1116)) = j
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = d0
	bl = b + 408
	ag = float64(0)
	cV = 0
	bm = *(*int32)(unsafe.Add(a, _consts[0]))
	eB = *(*float64)(unsafe.Add(a, uint32(bl)))
	Y = bm + base.I32_trunc_sat_f64_u(eB)
	cW = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(bm+(cW-Z)+-4)))
	if aa < cV {
		r = ag
		goto f
	}
	bn = *(*int32)(unsafe.Add(a, uint32(Y)))
	if -1 < bn {
		av = bn
		goto x
	}
	d1 = *(*int64)(unsafe.Add(a, uint32(bl)+8))
	N = base.I32_wrap_i64(d1)
	if 83 <= N {
		goto av
	}
	O = 1
j:
	at = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	if -1 < at {
		goto aw
	}
	if aa < Z {
		r = ag
		goto f
	}
	ah = base.F64_floor(base.F64_div(base.F64_convert_i32_s(aa-Z), base.F64_convert_i32_u(O)))
	if base.F64_gt(ah, float64(-2.147483649e+09)) == 0 {
		goto y
	}
	if base.F64_lt(ah, float64(2.147483648e+09)) == 0 {
		goto y
	}
	au = base.I32_trunc_sat_f64_s(ah)
ax:
	if au < 0 {
		r = ag
		goto f
	}
	av = au
x:
	r = base.F64_convert_i32_u(av)
f:
	if base.F64_gt(r, float64(-2.147483649e+09)) == 0 {
		goto z
	}
	if base.F64_lt(r, float64(2.147483648e+09)) == 0 {
		goto z
	}
	aw = base.I32_trunc_sat_f64_s(r)
ay:
	bq = aw
	ax = aw
au:
	br = base.I32_trunc_sat_f64_u(x)
	if uint32(bq) <= uint32(br) {
		u = ax
		q = bN
		y = bV
		goto c
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(j+cZ+br)+4)))
	u = ax
	q = 1
	y = base.F64_convert_i32_u(c0)
	goto c
K:
	L = base.I32_trunc_sat_f64_u(x)
	if 2147483646 < uint32(L) {
		goto A
	}
	if base.F64_ne(x, base.F64_convert_i32_u(L)) != 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1104)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1108)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1112)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+1116)) = j
	o = b + 656
	ex = *(*float64)(unsafe.Add(a, uint32(b)+1056))
	bi = *(*int32)(unsafe.Add(a, _consts[0]))
	as = bi + base.I32_trunc_sat_f64_u(ex)
	cR = *(*int32)(unsafe.Add(a, uint32(as)))
	if uint32(cR) <= uint32(L) {
		goto az
	}
	cS = *(*int32)(unsafe.Add(a, uint32(as)+8))
	if uint32(L) < uint32(cS) {
		goto aA
	}
az:
	bL = 0
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = bL
	*(*int64)(unsafe.Add(a, uint32(o))) = bL
g:
	dT = *(*int64)(unsafe.Add(a, uint32(b)+664))
	ey = *(*float64)(unsafe.Add(a, uint32(b)+656))
	u = d
	q = dT
	y = ey
	goto c
A:
	*(*int32)(unsafe.Add(a, uint32(b)+1104)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1108)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1112)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+1116)) = j
	dU = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = dX
	Fn647(m, b+640, b+360, b+344)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	dY = *(*int64)(unsafe.Add(a, uint32(b)+648))
	ez = *(*float64)(unsafe.Add(a, uint32(b)+640))
	u = d
	q = dY
	y = ez
	goto c
aA:
	cT = *(*int32)(unsafe.Add(a, uint32(as)+4))
	w = *(*int64)(unsafe.Add(a, uint32(bi+cT+L<<3)))
	if w == 0 {
		bM = 0
		*(*int64)(unsafe.Add(a, uint32(o)+8)) = bM
		*(*int64)(unsafe.Add(a, uint32(o))) = bM
		goto g
	}
	if !(18444492273895866367 < uint64(w)) {
		*(*int64)(unsafe.Add(a, uint32(o)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(o))) = w
		goto g
	}
	if w&4398046511104 != 0 {
		Fn1964(m, o, w)
		a = m.M
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = int64(uint64(w)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(o))) = base.F64_convert_i32_u(base.I32_wrap_i64(w))
	goto g
av:
	if !(85 <= uint32(N)) {
		O = 2
		goto j
	}
	if !(87 <= uint32(N)) {
		O = 4
		goto j
	}
	if N == 90 {
		goto aB
	}
	bo = 8
aC:
	if N == 89 {
		goto aD
	}
	bp = bo
aE:
	O = bp
	goto j
aB:
	bo = 4
	goto aC
aD:
	bp = 2
	goto aE
y:
	cX = Fn1972(m, ah)
	a = m.M
	au = cX
	goto ax
aw:
	if at*O+Z <= aa {
		av = at
		goto x
	}
	r = ag
	goto f
z:
	cY = Fn1972(m, r)
	a = m.M
	aw = cY
	goto ay
at:
	*(*int32)(unsafe.Add(a, uint32(b)+1104)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1108)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1112)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+1116)) = j
	eb = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ee
	Fn883(m, b+544, b+472, b+456)
	a = m.M
	goto b
E:
	bs = int32(ep)
	m.G0 = b
	bt = *(*int32)(unsafe.Add(a, uint32(bs+4)))
	ay = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = b + 540
	bv = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	if bv == 0 {
		goto B
	}
	if bu == 0 {
		goto B
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if c7 == bu {
		goto aF
	}
	az = 0
aG:
	if az != 0 {
		c8 = *(*int32)(unsafe.Add(a, uint32(b)+1116))
		c9 = *(*int32)(unsafe.Add(a, uint32(b)+1112))
		da = *(*int32)(unsafe.Add(a, uint32(b)+1108))
		db = *(*int32)(unsafe.Add(a, uint32(b)+1104))
		aB = az
		P = c8
		Q = c9
		R = bt
		e = da
		d = db
		goto C
	}
	Fn23(m, ay, bt)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	base.Wasm_trap_unreachable()
	for {
	}
aF:
	az = bv
	goto aG
}
func Fn1177(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var n, an, ao, bv, bw, bx, o, ap, by, bz, bA, aq, bB, p, ar, bC int64
	var bD, bE, bF, bG, as, bH, bI, bJ, bK, bL, bM, bN, bO, q, at, bP int64
	var bQ, bR, bS, bT, au, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3, av int64
	var b4, b5, b6, b7, b8, aw, b9, ca, cb, cc, cd, ce, ax, cf, cg, ch int64
	var ci, cj, ck, cl, ay, az, aA, aB, cm, cn, r, aC, co, cp, cq, cr int64
	var cs, aD, A, ct, aE, cu, cv, cw, cx, cy, aF, cz, cA, cB, cC, cD int64
	var aG, cE, cF, cG, cH, cI, cJ, cK, cL, aH, cM, cN, cO, cP, cQ, cR int64
	var cS, cT, cU, aI, aJ, aK, aL, cV, cW int64
	var cX, b, c, B, C, f, aM, aN, aO, l, aP, S, cY, aQ, h, g int32
	var aR, s, cZ, c0, c1, aS, c2, aT, aU, T, D, c3, c4, c5, c6, E int32
	var c7, aV, F, aW, c8, aX, t, c9, da, db, aY, dc, aZ, u, dd, de int32
	var df, a0, dg, a1, G, dh, a2, H, di, a3, a4, dj, U, V, a5, W int32
	var a6, dk, dl, dm, d, a7, dn, I, J, a8, a9, y, X, ba, bb, Y int32
	var bc, bd, be, z, Z, bf, v, K, aa, ab, ac, bg, bh, do, dp, ad int32
	var e, bi, w, dq, dr, ds, bj, dt, bk, L, bl, du, N, O, ae, bm int32
	var bn, bo, bp, af, dv, dw, dx, dy, ag, bq, P, dz, br, ah, dA, dB int32
	var dC int32
	var dD, dE, i, dF, dG, ai, aj, dH, bs, dI, Q, x, j, dJ, ak, bt float64
	var bu, R, k, al, am float64
	_ = c8
	n = 0
	cX = m.G0
	b = cX - 800
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = n
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	dD = *(*float64)(unsafe.Add(a, uint32(l1)))
	B = base.I32_trunc_sat_f64_u(dD)
	C = *(*int32)(unsafe.Add(a, uint32(c+B)))
	an = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	f = base.I32_wrap_i64(an)
	if uint32(f+-11) < 2 {
		goto H
	}
	switch f + -67 {
	case 0:
		goto I
	case 1, 2, 3, 4:
		goto J
	case 5:
		goto e
	default:
	}
	if f == 195 {
		goto e
	}
J:
	if 4294967283 < uint32(f+-92) {
		goto e
	}
	ck = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cl
	Fn694(m, b+784, b+48)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	ay = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ay
	Fn846(m, b+784, b+32)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	aA = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = aB
	cm = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cn
	*(*int64)(unsafe.Add(a, uint32(b))) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aA
	Fn1177(m, l0, b+16, b)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
f:
	m.G0 = b + 800
	return
I:
	cT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = cU
	Fn694(m, b+784, b+528)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	aI = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aI
	Fn846(m, b+784, b+512)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	aK = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = aL
	cV = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = cW
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aK
	Fn1177(m, l0, b+496, b+480)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	goto f
e:
	dI = *(*float64)(unsafe.Add(a, uint32(l2)))
	d = c + base.I32_trunc_sat_f64_u(dI)
	a7 = *(*int32)(unsafe.Add(a, uint32(d)))
	if a7 != -1 {
		z = a7
		goto q
	}
	Q = float64(0)
	dn = *(*int32)(unsafe.Add(a, uint32(d)+4))
	I = *(*int32)(unsafe.Add(a, uint32(d)+8))
	J = *(*int32)(unsafe.Add(a, uint32(c+(dn-I)+-4)))
	if J < 0 {
		j = Q
		goto b
	}
	if 83 <= uint32(f) {
		goto K
	}
	y = 1
g:
	X = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if -1 < X {
		goto L
	}
	if J < I {
		j = Q
		goto b
	}
	x = base.F64_floor(base.F64_div(base.F64_convert_i32_s(J-I), base.F64_convert_i32_u(y)))
	if base.F64_gt(x, float64(-2.147483649e+09)) == 0 {
		goto r
	}
	if base.F64_lt(x, float64(2.147483648e+09)) == 0 {
		goto r
	}
	Y = base.I32_trunc_sat_f64_s(x)
M:
	if Y < 0 {
		j = Q
		goto b
	}
	bc = Y
N:
	j = base.F64_convert_i32_u(bc)
b:
	if base.F64_gt(j, float64(-2.147483649e+09)) == 0 {
		goto s
	}
	if base.F64_lt(j, float64(2.147483648e+09)) == 0 {
		goto s
	}
	z = base.I32_trunc_sat_f64_s(j)
q:
	Z = z + C
	bf = 0
	if bf < Z {
		goto O
	}
	v = bf
P:
	K = *(*int32)(unsafe.Add(a, _consts[0]))
	aa = K + B
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	if uint32(ab) <= uint32(v) {
		ad = K
		goto t
	}
	ac = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	if uint32(ac) <= uint32(v) {
		ad = K
		goto t
	}
	if uint32(ab) < uint32(ac) {
		goto Q
	}
	bg = ac
R:
	bh = (bg - v) << 3
	if bh == 0 {
		goto S
	}
	do = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	base.MemoryFill(m, K+do+v<<3, int32(0), bh)
S:
	dp = *(*int32)(unsafe.Add(a, _consts[0]))
	ad = dp
t:
	*(*int32)(unsafe.Add(a, uint32(ad+B))) = v
	if z < 1 {
		goto T
	}
	dJ = *(*float64)(unsafe.Add(a, uint32(l1)))
	e = 0
U:
	switch f + -67 {
	case 0:
		goto u
	case 1, 2, 3, 4, 6, 7, 8, 9, 10, 11, 12, 13:
		goto V
	case 5:
		goto W
	case 14:
		goto X
	default:
	}
	if f == 195 {
		goto u
	}
V:
	aE = 1
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aE
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = base.F64_convert_i32_s(e)
	cu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	cv = *(*int64)(unsafe.Add(a, uint32(l2)))
	cw = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cw
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cv
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cu
	Fn647(m, b+784, b+144, b+128)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	cx = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = cy
h:
	ag = e + C
	am = base.F64_convert_i32_s(ag)
	if -1 < ag {
		P = ag
		goto Y
	}
	if base.F64_gt(am, float64(0)) != 0 {
		goto Z
	}
	bq = 0
aa:
	P = bq
Y:
	if 2147483646 < uint32(P) {
		goto v
	}
	if base.F64_ne(am, base.F64_convert_i32_u(P)) != 0 {
		goto v
	}
	cI = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cJ
	Fn2059(m, base.I32_trunc_sat_f64_u(dJ), P, b+64)
	a = m.M
	cK = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = cL
ab:
	br = e + 1
	if br < e {
		goto ac
	}
	ah = br
ad:
	if ah < z {
		e = ah
		goto U
	}
T:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_s(Z)
	goto f
H:
	ao = 72
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = ao
	dE = *(*float64)(unsafe.Add(a, uint32(l2)))
	aM = c + base.I32_trunc_sat_f64_u(dE)
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = base.F64_convert_i32_s(aN)
	aO = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = base.F64_convert_i32_s(aO)
	l = c + aN
	aP = *(*int32)(unsafe.Add(a, uint32(l)))
	if aP == 0 {
		a6 = C
		goto ae
	}
	S = c + aO
	cY = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aQ = aP
	h = C
	g = 0
	i = float64(0)
af:
	bv = *(*int64)(unsafe.Add(a, uint32(c+cY+g<<3)))
	if bv == -1 {
		U = aQ
		V = h
		goto ag
	}
	if an&4294967295 != 11 {
		goto ah
	}
	bw = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bx
	if -1 < g {
		s = g
		goto ai
	}
	if base.F64_gt(i, float64(0)) != 0 {
		goto aj
	}
	aR = 0
ak:
	s = aR
ai:
	if 2147483646 < uint32(s) {
		goto w
	}
	if base.F64_ne(i, base.F64_convert_i32_u(s)) != 0 {
		goto w
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(l)))
	if uint32(cZ) <= uint32(s) {
		goto i
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if uint32(c0) <= uint32(s) {
		goto i
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	o = *(*int64)(unsafe.Add(a, uint32(c+c1+s<<3)))
	if o == 0 {
		goto i
	}
	if 18444492273895866367 < uint64(o) {
		goto al
	}
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = o
j:
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = ca
am:
	aj = base.F64_convert_i32_s(h)
	dH = *(*float64)(unsafe.Add(a, uint32(b)+752))
	if -1 < h {
		H = h
		goto an
	}
	if base.F64_gt(aj, float64(0)) != 0 {
		goto ao
	}
	a2 = 0
ap:
	H = a2
an:
	if 2147483646 < uint32(H) {
		goto x
	}
	if base.F64_ne(aj, base.F64_convert_i32_u(H)) != 0 {
		goto x
	}
	cb = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cc
	Fn2059(m, base.I32_trunc_sat_f64_u(dH), H, b+224)
	a = m.M
	cd = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = ce
k:
	a3 = h + 1
	if a3 < h {
		goto aq
	}
	a4 = a3
ar:
	dj = *(*int32)(unsafe.Add(a, uint32(l)))
	U = dj
	V = a4
ag:
	a5 = g + 1
	if a5 < g {
		goto as
	}
	W = a5
at:
	bs = base.F64_convert_i32_s(W)
	if base.F64_lt(bs, base.F64_convert_i32_u(U)) != 0 {
		aQ = U
		h = V
		g = W
		i = bs
		goto af
	}
	a6 = V
ae:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_s(a6)
	goto f
i:
	aw = 0
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = aw
	goto j
ah:
	aT = int32(*(*uint8)(unsafe.Add(a, _consts[53])))
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(aT<<1)+uint32(_consts[4]))))
	T = aT * 12
	D = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[5])))
	c3 = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[6])))
	if uint32(c3) <= uint32(D) {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[5]))) = D + aU
	c4 = *(*int32)(unsafe.Add(a, _consts[7]))
	c5 = 72
	*(*uint8)(unsafe.Add(a, uint32(c4+int32(uint32(D)>>4)))) = uint8(c5)
	E = D
av:
	c7 = 0
	aV = *(*int32)(unsafe.Add(a, _consts[0]))
	F = aV + E
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = c7
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = 4
	aW = E + 16
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = aW
	*(*int32)(unsafe.Add(a, uint32(F))) = 0
	base.MemoryFill(m, aV+aW, int32(0), int32(32))
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = base.F64_convert_i32_u(E)
	aq = 72
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = aq
	bB = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bB
	c8 = base.B2i32(-1 < g)
	if -1 < g {
		t = g
		goto aw
	}
	if base.F64_gt(i, float64(0)) != 0 {
		goto ax
	}
	aX = 0
ay:
	t = aX
aw:
	if 2147483646 < uint32(t) {
		goto y
	}
	if base.F64_ne(i, base.F64_convert_i32_u(t)) != 0 {
		goto y
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(l)))
	if uint32(c9) <= uint32(t) {
		goto l
	}
	da = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if uint32(da) <= uint32(t) {
		goto l
	}
	db = *(*int32)(unsafe.Add(a, uint32(l)+4))
	p = *(*int64)(unsafe.Add(a, uint32(c+db+t<<3)))
	if p == 0 {
		goto l
	}
	if 18444492273895866367 < uint64(p) {
		goto az
	}
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = p
m:
	bH = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bI
aA:
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bK
	dF = *(*float64)(unsafe.Add(a, uint32(b)+752))
	Fn2059(m, base.I32_trunc_sat_f64_u(dF), 0, b+432)
	a = m.M
	bL = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = bO
	if -1 < g {
		u = g
		goto aB
	}
	if base.F64_gt(i, float64(0)) != 0 {
		goto aC
	}
	aZ = 0
aD:
	u = aZ
aB:
	if 2147483646 < uint32(u) {
		goto z
	}
	if base.F64_ne(i, base.F64_convert_i32_u(u)) != 0 {
		goto z
	}
	dd = *(*int32)(unsafe.Add(a, uint32(S)))
	if uint32(dd) <= uint32(u) {
		goto n
	}
	de = *(*int32)(unsafe.Add(a, uint32(S)+8))
	if uint32(de) <= uint32(u) {
		goto n
	}
	df = *(*int32)(unsafe.Add(a, uint32(S)+4))
	q = *(*int64)(unsafe.Add(a, uint32(c+df+u<<3)))
	if q == 0 {
		goto n
	}
	if 18444492273895866367 < uint64(q) {
		goto aE
	}
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = q
o:
	bU = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bV
aF:
	bW = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bX
	dG = *(*float64)(unsafe.Add(a, uint32(b)+752))
	Fn2059(m, base.I32_trunc_sat_f64_u(dG), 1, b+384)
	a = m.M
	bY = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bZ
	ai = base.F64_convert_i32_s(h)
	if -1 < h {
		G = h
		goto aG
	}
	if base.F64_gt(ai, float64(0)) != 0 {
		goto aH
	}
	a1 = 0
aI:
	G = a1
aG:
	if 2147483646 < uint32(G) {
		goto A
	}
	if base.F64_ne(ai, base.F64_convert_i32_u(G)) != 0 {
		goto A
	}
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = b1
	Fn2059(m, B, G, b+320)
	a = m.M
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = b3
	goto k
aj:
	aR = -1
	goto ak
w:
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = i
	ap = 1
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = ap
	by = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ap
	bA = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bA
	Fn647(m, b+736, b+304, b+288)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	goto am
al:
	if o&4398046511104 != 0 {
		aS = b + 688
		*(*int64)(unsafe.Add(a, uint32(aS)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aS))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(o)), float64(2.251799813685248e+15))
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = int64(uint64(o)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_u(base.I32_wrap_i64(o))
	goto j
a:
	return
au:
	c6 = Fn1985(m, aU, 72)
	a = m.M
	E = c6
	goto av
ax:
	aX = -1
	goto ay
l:
	as = 0
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = as
	goto m
y:
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = i
	ar = 1
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = ar
	bC = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ar
	bE = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bE
	Fn647(m, b+688, b+464, b+448)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	bF = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bG
	goto aA
az:
	if p&4398046511104 != 0 {
		aY = b + 688
		*(*int64)(unsafe.Add(a, uint32(aY)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aY))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(p)), float64(2.251799813685248e+15))
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = int64(uint64(p)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_u(base.I32_wrap_i64(p))
	goto m
aC:
	aZ = -1
	goto aD
n:
	au = 0
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = au
	goto o
z:
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = i
	at = 1
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = at
	bP = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = at
	bR = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bR
	Fn647(m, b+688, b+416, b+400)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	bS = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bT
	goto aF
aE:
	if q&4398046511104 != 0 {
		a0 = b + 688
		*(*int64)(unsafe.Add(a, uint32(a0)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(a0))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(q)), float64(2.251799813685248e+15))
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = int64(uint64(q)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_u(base.I32_wrap_i64(q))
	goto o
aH:
	a1 = -1
	goto aI
A:
	av = 1
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = av
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = ai
	b4 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = b6
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = av
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = b8
	Fn650(m, b+752, b+368, b+352, b+336)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	goto k
ao:
	a2 = -1
	goto ap
x:
	ax = 1
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = ax
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = aj
	cf = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ch
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ax
	ci = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cj
	Fn650(m, b+720, b+272, b+256, b+240)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	goto k
aq:
	a4 = 2147483647
	goto ar
as:
	W = 2147483647
	goto at
K:
	if !(85 <= uint32(f)) {
		y = 2
		goto g
	}
	if !(87 <= uint32(f)) {
		y = 4
		goto g
	}
	if f == 90 {
		goto aJ
	}
	a8 = 8
aK:
	if f == 89 {
		goto aL
	}
	a9 = a8
aM:
	y = a9
	goto g
aJ:
	a8 = 4
	goto aK
aL:
	a9 = 2
	goto aM
r:
	if base.F64_lt(x, float64(0)) != 0 {
		goto aN
	}
	ba = 2147483647
aO:
	if base.F64_ne(x, x) != 0 {
		goto aP
	}
	bb = ba
aQ:
	Y = bb
	goto M
L:
	if X*y+I <= J {
		bc = X
		goto N
	}
	j = Q
	goto b
aN:
	ba = -2147483648
	goto aO
aP:
	bb = 0
	goto aQ
s:
	if base.F64_lt(j, float64(0)) != 0 {
		goto aR
	}
	bd = 2147483647
aS:
	if base.F64_ne(j, j) != 0 {
		goto aT
	}
	be = bd
aU:
	z = be
	goto q
aR:
	bd = -2147483648
	goto aS
aT:
	be = 0
	goto aU
O:
	v = Z
	goto P
Q:
	bg = ab
	goto R
B:
	cG = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = cH
	goto h
c:
	cE = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = cF
	goto B
p:
	aG = 0
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = aG
	goto c
u:
	aF = 1
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aF
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = base.F64_convert_i32_s(e)
	cz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	cA = *(*int64)(unsafe.Add(a, uint32(l2)))
	cB = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cB
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cA
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cz
	Fn688(m, b+784, b+208, b+192)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	cC = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = cD
	goto h
X:
	bt = base.F64_convert_i32_s(e)
	if -1 < e {
		L = e
		goto aV
	}
	if base.F64_gt(bt, float64(0)) != 0 {
		goto aW
	}
	bk = 0
aX:
	L = bk
aV:
	aD = 0
	bu = float64(0)
	if base.F64_ne(bt, base.F64_convert_i32_u(L)) != 0 {
		A = aD
		al = bu
		goto C
	}
	bl = *(*int32)(unsafe.Add(a, uint32(d)))
	if bl != -1 {
		af = bl
		goto D
	}
	R = float64(0)
	du = *(*int32)(unsafe.Add(a, uint32(d)+4))
	N = *(*int32)(unsafe.Add(a, uint32(d)+8))
	O = *(*int32)(unsafe.Add(a, uint32(c+(du-N)+-4)))
	if O < 0 {
		k = R
		goto d
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if -1 < ae {
		goto aY
	}
	if O < N {
		k = R
		goto d
	}
	bm = O - N
	if 0 <= bm {
		bn = bm
		goto E
	}
	k = R
d:
	if base.F64_gt(k, float64(-2.147483649e+09)) == 0 {
		goto F
	}
	if base.F64_lt(k, float64(2.147483648e+09)) == 0 {
		goto F
	}
	af = base.I32_trunc_sat_f64_s(k)
D:
	if uint32(af) <= uint32(L) {
		A = aD
		al = bu
		goto C
	}
	dv = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(c+dv+L)+4)))
	A = 1
	al = base.F64_convert_i32_u(dw)
C:
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = A
	ct = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = ct
	goto h
W:
	ak = base.F64_convert_i32_s(e)
	if -1 < e {
		w = e
		goto aZ
	}
	if base.F64_gt(ak, float64(0)) != 0 {
		goto a0
	}
	bi = 0
a1:
	w = bi
aZ:
	if 2147483646 < uint32(w) {
		goto G
	}
	if base.F64_ne(ak, base.F64_convert_i32_u(w)) != 0 {
		goto G
	}
	dq = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(dq) <= uint32(w) {
		goto p
	}
	dr = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if uint32(dr) <= uint32(w) {
		goto p
	}
	ds = *(*int32)(unsafe.Add(a, uint32(d)+4))
	r = *(*int64)(unsafe.Add(a, uint32(c+ds+w<<3)))
	if r == 0 {
		goto p
	}
	if 18444492273895866367 < uint64(r) {
		goto a2
	}
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = r
	goto c
a0:
	bi = -1
	goto a1
G:
	aC = 1
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aC
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = ak
	co = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	cp = *(*int64)(unsafe.Add(a, uint32(l2)))
	cq = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cq
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cp
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = co
	Fn647(m, b+784, b+176, b+160)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	cr = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = cs
	goto B
a2:
	if r&4398046511104 != 0 {
		bj = b + 784
		*(*int64)(unsafe.Add(a, uint32(bj)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(bj))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(r)), float64(2.251799813685248e+15))
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = int64(uint64(r)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = base.F64_convert_i32_u(base.I32_wrap_i64(r))
	goto c
aW:
	bk = -1
	goto aX
E:
	k = base.F64_convert_i32_u(bn)
	goto d
aY:
	if O < ae+N {
		k = R
		goto d
	}
	bn = ae
	goto E
F:
	if base.F64_lt(k, float64(0)) != 0 {
		goto a3
	}
	bo = 2147483647
a4:
	if base.F64_ne(k, k) != 0 {
		goto a5
	}
	bp = bo
a6:
	af = bp
	goto D
a3:
	bo = -2147483648
	goto a4
a5:
	bp = 0
	goto a6
Z:
	bq = -1
	goto aa
v:
	aH = 1
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aH
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = am
	cM = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	cN = *(*int64)(unsafe.Add(a, uint32(l1)))
	cO = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cO
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aH
	cP = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cQ
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cN
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cM
	Fn650(m, b+784, b+112, b+96, b+80)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	cR = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = cS
	goto ab
ac:
	ah = 2147483647
	goto ad
}
func Fn1282(m *base.Module) {
	a := m.M
	var uP, b, uQ, dK, r9, uR, h8, h9, c, uS, uT, uU, ia, uV, sa, ib int32
	var uW, ic, uX, uY, id, ie, d, uZ, u0, u1, ig, u2, e, u3, dL, sb int32
	var u4, ih, ii, f, u5, u6, u7, ij, u8, g, u9, dM, sc, va, ik, il int32
	var h, vb, vc, vd, im, ve, i, vf, dN, sd, vg, in, io, j, vh, vi int32
	var vj, ip, vk, se, iq, vl, ir, vm, vn, is, it, k, vo, vp, vq, iu int32
	var vr, l, vs, dO, sf, vt, iv, iw, n, vu, vv, vw, ix, vx, o, vy int32
	var dP, sg, vz, iy, iz, p, vA, vB, vC, iA, vD, q, vE, dQ, sh, vF int32
	var iB, iC, r, vG, vH, vI, iD, vJ, s, vK, dR, si, vL, iE, iF, t int32
	var vM, vN, vO, iG, vP, u, vQ, dS, sj, vR, iH, iI, v, vS, vT, vU int32
	var iJ, vV, w, vW, dT, sk, vX, iK, iL, x, vY, vZ, v0, iM, v1, y int32
	var v2, dU, sl, v3, iN, iO, z, v4, v5, v6, iP, v7, A, v8, dV, sm int32
	var v9, iQ, iR, B, wa, wb, wc, iS, wd, C, we, dW, sn, wf, iT, iU int32
	var D, wg, wh, wi, iV, wj, E, wk, dX, so, wl, iW, iX, F, wm, wn int32
	var wo, iY, wp, G, wq, dY, sp, wr, iZ, i0, H, ws, wt, wu, i1, wv int32
	var I, ww, dZ, sq, wx, i2, i3, J, wy, wz, wA, i4, wB, K, wC, d0 int32
	var sr, wD, i5, i6, L, wE, wF, wG, i7, wH, N, wI, d1, ss, wJ, i8 int32
	var i9, O, wK, wL, wM, ja, wN, P, wO, d2, st, wP, jb, jc, Q, wQ int32
	var wR, wS, jd, wT, R, wU, d3, su, wV, je, jf, S, wW, wX, wY, jg int32
	var wZ, T, w0, d4, sv, w1, jh, ji, U, w2, w3, w4, jj, w5, V, w6 int32
	var d5, sw, w7, jk, jl, W, w8, w9, xa, jm, xb, X, xc, d6, sx, xd int32
	var jn, jo, Y, xe, xf, xg, jp, xh, Z, xi, d7, sy, xj, jq, jr, aa int32
	var xk, xl, xm, js, xn, ab, xo, d8, sz, xp, jt, ju, ac, xq, xr, xs int32
	var jv, xt, ad, xu, d9, sA, xv, jw, jx, ae, xw, xx, xy, jy, xz, af int32
	var xA, ea, sB, xB, jz, jA, ag, xC, xD, xE, jB, xF, ah, xG, eb, sC int32
	var xH, jC, jD, ai, xI, xJ, xK, jE, xL, aj, xM, ec, sD, xN, jF, jG int32
	var ak, xO, xP, xQ, jH, xR, al, xS, ed, sE, xT, jI, jJ, am, xU, xV int32
	var xW, jK, xX, an, xY, ee, sF, xZ, jL, jM, ao, x0, x1, x2, jN, x3 int32
	var ap, x4, ef, sG, x5, jO, jP, aq, x6, x7, x8, jQ, x9, ar, ya, eg int32
	var sH, yb, jR, jS, as, yc, yd, ye, jT, yf, at, yg, eh, sI, yh, jU int32
	var jV, au, yi, yj, yk, jW, yl, av, ym, ei, sJ, yn, jX, jY, aw, yo int32
	var yp, yq, jZ, yr, ax, ys, ej, sK, yt, j0, j1, ay, yu, yv, yw, j2 int32
	var yx, az, yy, ek, sL, yz, j3, j4, aA, yA, yB, yC, j5, yD, aB, yE int32
	var el, sM, yF, j6, j7, aC, yG, yH, yI, j8, yJ, aD, yK, em, sN, yL int32
	var j9, ka, aE, yM, yN, yO, kb, yP, aF, yQ, en, sO, yR, kc, kd, aG int32
	var yS, yT, yU, ke, yV, sP, kf, yW, kg, yX, yY, kh, ki, aH, yZ, y0 int32
	var y1, kj, y2, aI, y3, eo, sQ, y4, kk, kl, aJ, y5, y6, y7, km, y8 int32
	var sR, kn, y9, ko, za, zb, kp, kq, aK, zc, zd, ze, kr, zf, aL, zg int32
	var ep, sS, zh, ks, kt, aM, zi, zj, zk, ku, zl, aN, zm, eq, sT, zn int32
	var kv, kw, aO, zo, zp, zq, kx, zr, aP, zs, er, sU, zt, ky, kz, aQ int32
	var zu, zv, zw, kA, zx, aR, zy, es, sV, zz, kB, kC, aS, zA, zB, zC int32
	var kD, zD, aT, zE, et, sW, zF, kE, kF, aU, zG, zH, zI, kG, zJ, aV int32
	var zK, eu, sX, zL, kH, kI, aW, zM, zN, zO, kJ, zP, aX, zQ, ev, sY int32
	var zR, kK, kL, aY, zS, zT, zU, kM, zV, aZ, zW, ew, sZ, zX, kN, kO int32
	var a0, zY, zZ, z0, kP, z1, s0, kQ, z2, kR, z3, z4, kS, kT, a1, z5 int32
	var z6, z7, kU, z8, a2, z9, ex, s1, Aa, kV, kW, a3, Ab, Ac, Ad, kX int32
	var Ae, a4, Af, ey, s2, Ag, kY, kZ, a5, Ah, Ai, Aj, k0, Ak, a6, Al int32
	var ez, s3, Am, k1, k2, a7, An, Ao, Ap, k3, Aq, a8, Ar, eA, s4, As int32
	var k4, k5, a9, At, Au, Av, k6, Aw, ba, Ax, eB, s5, Ay, k7, k8, bb int32
	var Az, AA, AB, k9, AC, bc, AD, eC, s6, AE, la, lb, bd, AF, AG, AH int32
	var lc, AI, be, AJ, eD, s7, AK, ld, le, bf, AL, AM, AN, lf, AO, bg int32
	var AP, eE, s8, AQ, lg, lh, bh, AR, AS, AT, li, AU, s9, lj, AV, lk int32
	var AW, AX, ll, lm, bi, AY, AZ, A0, ln, A1, bj, A2, eF, ta, A3, lo int32
	var lp, bk, A4, A5, A6, lq, A7, bl, A8, eG, tb, A9, lr, ls, bm, Ba int32
	var Bb, Bc, lt, Bd, bn, Be, eH, tc, Bf, lu, lv, bo, Bg, Bh, Bi, lw int32
	var Bj, bp, Bk, eI, td, Bl, lx, ly, bq, Bm, Bn, Bo, lz, Bp, br, Bq int32
	var eJ, te, Br, lA, lB, bs, Bs, Bt, Bu, lC, Bv, bt, Bw, eK, tf, Bx int32
	var lD, lE, bu, By, Bz, BA, lF, BB, bv, BC, eL, tg, BD, lG, lH, bw int32
	var BE, BF, BG, lI, BH, bx, BI, eM, th, BJ, lJ, lK, by, BK, BL, BM int32
	var lL, BN, bz, BO, eN, ti, BP, lM, lN, bA, BQ, BR, BS, lO, BT, bB int32
	var BU, eO, tj, BV, lP, lQ, bC, BW, BX, BY, lR, BZ, bD, B0, eP, tk int32
	var B1, lS, lT, bE, B2, B3, B4, lU, B5, bF, B6, eQ, tl, B7, lV, lW int32
	var bG, B8, B9, Ca, lX, Cb, bH, Cc, eR, tm, Cd, lY, lZ, bI, Ce, Cf int32
	var Cg, l0, Ch, bJ, Ci, eS, tn, Cj, l1, l2, bK, Ck, Cl, Cm, l3, Cn int32
	var bL, Co, eT, to, Cp, l4, l5, bM, Cq, Cr, Cs, l6, Ct, bN, Cu, eU int32
	var tp, Cv, l7, l8, bO, Cw, Cx, Cy, l9, Cz, bP, CA, eV, tq, CB, ma int32
	var mb, bQ, CC, CD, CE, mc, CF, bR, CG, eW, tr, CH, md, me, bS, CI int32
	var CJ, CK, mf, CL, bT, CM, eX, ts, CN, mg, mh, bU, CO, CP, CQ, mi int32
	var CR, bV, CS, eY, tt, CT, mj, mk, bW, CU, CV, CW, ml, CX, bX, CY int32
	var eZ, tu, CZ, mm, mn, bY, C0, C1, C2, mo, C3, bZ, C4, e0, tv, C5 int32
	var mp, mq, b0, C6, C7, C8, mr, C9, b1, Da, e1, tw, Db, ms, mt, b2 int32
	var Dc, Dd, De, mu, Df, tx, mv, Dg, mw, Dh, Di, mx, my, b3, Dj, Dk int32
	var Dl, mz, Dm, ty, mA, Dn, mB, Do, Dp, mC, mD, b4, Dq, Dr, Ds, mE int32
	var Dt, tz, mF, Du, mG, Dv, Dw, mH, mI, b5, Dx, Dy, Dz, mJ, DA, b6 int32
	var DB, e2, tA, DC, mK, mL, b7, DD, DE, DF, mM, DG, b8, DH, e3, tB int32
	var DI, mN, mO, b9, DJ, DK, DL, mP, DM, ca, DN, e4, tC, DO, mQ, mR int32
	var cb, DP, DQ, DR, mS, DS, cc, DT, e5, tD, DU, mT, mU, cd, DV, DW int32
	var DX, mV, DY, ce, DZ, e6, tE, D0, mW, mX, cf, D1, D2, D3, mY, D4 int32
	var tF, mZ, D5, m0, D6, D7, m1, m2, cg, D8, D9, Ea, m3, Eb, ch, Ec int32
	var e7, tG, Ed, m4, m5, ci, Ee, Ef, Eg, m6, Eh, cj, Ei, e8, tH, Ej int32
	var m7, m8, ck, Ek, El, Em, m9, En, cl, Eo, e9, tI, Ep, na, nb, cm int32
	var Eq, Er, Es, nc, Et, cn, Eu, fa, tJ, Ev, nd, ne, co, Ew, Ex, Ey int32
	var nf, Ez, tK, ng, EA, nh, EB, EC, ni, nj, cp, ED, EE, EF, nk, EG int32
	var cq, EH, fb, tL, EI, nl, nm, cr, EJ, EK, EL, nn, EM, cs, EN, fc int32
	var tM, EO, no, np, ct, EP, EQ, ER, nq, ES, cu, ET, fd, tN, EU, nr int32
	var ns, cv, EV, EW, EX, nt, EY, tO, nu, EZ, nv, E0, E1, nw, nx, cw int32
	var E2, E3, E4, ny, E5, cx, E6, fe, tP, E7, nz, nA, cy, E8, E9, Fa int32
	var nB, Fb, tQ, nC, Fc, nD, Fd, Fe, nE, nF, cz, Ff, Fg, Fh, nG, Fi int32
	var tR, nH, Fj, nI, Fk, Fl, nJ, nK, cA, Fm, Fn, Fo, nL, Fp, cB, Fq int32
	var ff, tS, Fr, nM, nN, cC, Fs, Ft, Fu, nO, Fv, tT, nP, Fw, nQ, Fx int32
	var Fy, nR, nS, cD, Fz, FA, FB, nT, FC, tU, nU, FD, nV, FE, FF, nW int32
	var nX, cE, FG, FH, FI, nY, FJ, tV, nZ, FK, n0, FL, FM, n1, n2, cF int32
	var FN, FO, FP, n3, FQ, tW, n4, FR, n5, FS, FT, n6, n7, cG, FU, FV int32
	var FW, n8, FX, tX, n9, FY, oa, FZ, F0, ob, oc, cH, F1, F2, F3, od int32
	var F4, tY, oe, F5, of, F6, F7, og, oh, cI, F8, F9, Ga, oi, Gb, tZ int32
	var oj, Gc, ok, Gd, Ge, ol, om, cJ, Gf, Gg, Gh, on, Gi, t0, oo, Gj int32
	var op, Gk, Gl, oq, or, cK, Gm, Gn, Go, os, Gp, t1, ot, Gq, ou, Gr int32
	var Gs, ov, ow, cL, Gt, Gu, Gv, ox, Gw, t2, oy, Gx, oz, Gy, Gz, oA int32
	var oB, cM, GA, GB, GC, oC, GD, t3, oD, GE, oE, GF, GG, oF, oG, cN int32
	var GH, GI, GJ, oH, GK, t4, oI, GL, oJ, GM, GN, oK, oL, cO, GO, GP int32
	var GQ, oM, GR, t5, oN, GS, oO, GT, GU, oP, oQ, cP, GV, GW, GX, oR int32
	var GY, t6, oS, GZ, oT, G0, G1, oU, oV, cQ, G2, G3, G4, oW, G5, t7 int32
	var oX, G6, oY, G7, G8, oZ, o0, cR, G9, Ha, Hb, o1, Hc, t8, o2, Hd int32
	var o3, He, Hf, o4, o5, cS, Hg, Hh, Hi, o6, Hj, t9, o7, Hk, o8, Hl int32
	var Hm, o9, pa, cT, Hn, Ho, Hp, pb, Hq, ua, pc, Hr, pd, Hs, Ht, pe int32
	var pf, cU, Hu, Hv, Hw, pg, Hx, ub, ph, Hy, pi, Hz, HA, pj, pk, cV int32
	var HB, HC, HD, pl, HE, uc, pm, HF, pn, HG, HH, po, pp, cW, HI, HJ int32
	var HK, pq, HL, ud, pr, HM, ps, HN, HO, pt, pu, cX, HP, HQ, HR, pv int32
	var HS, ue, pw, HT, px, HU, HV, py, pz, cY, HW, HX, HY, pA, HZ, uf int32
	var pB, H0, pC, H1, H2, pD, pE, cZ, H3, H4, H5, pF, H6, ug, pG, H7 int32
	var pH, H8, H9, pI, pJ, c0, Ia, Ib, Ic, pK, Id, uh, pL, Ie, pM, If int32
	var Ig, pN, pO, c1, Ih, Ii, Ij, pP, Ik, ui, pQ, Il, pR, Im, In, pS int32
	var pT, c2, Io, Ip, Iq, pU, Ir, uj, pV, Is, pW, It, Iu, pX, pY, c3 int32
	var Iv, Iw, Ix, pZ, Iy, uk, p0, Iz, p1, IA, IB, p2, p3, c4, IC, ID int32
	var IE, p4, IF, c5, IG, fg, ul, IH, p5, p6, c6, II, IJ, IK, p7, IL int32
	var um, p8, IM, p9, IN, IO, qa, qb, c7, IP, IQ, IR, qc, IS, un, qd int32
	var IT, qe, IU, IV, qf, qg, c8, IW, IX, IY, qh, IZ, uo, qi, I0, qj int32
	var I1, I2, qk, ql, c9, I3, I4, I5, qm, I6, up, qn, I7, qo, I8, I9 int32
	var qp, qq, da, Ja, Jb, Jc, qr, Jd, uq, qs, Je, qt, Jf, Jg, qu, qv int32
	var db, Jh, Ji, Jj, qw, Jk, ur, qx, Jl, qy, Jm, Jn, qz, qA, dc, Jo int32
	var Jp, Jq, qB, Jr, us, qC, Js, qD, Jt, Ju, qE, qF, dd, Jv, Jw, Jx int32
	var qG, Jy, ut, qH, Jz, qI, JA, JB, qJ, qK, de, JC, JD, JE, qL, JF int32
	var uu, qM, JG, qN, JH, JI, qO, qP, df, JJ, JK, JL, qQ, JM, uv, qR int32
	var JN, qS, JO, JP, qT, qU, dg, JQ, JR, JS, qV, JT, uw, qW, JU, qX int32
	var JV, JW, qY, qZ, dh, JX, JY, JZ, q0, J0, ux, q1, J1, q2, J2, J3 int32
	var q3, q4, di, J4, J5, J6, q5, J7, uy, q6, J8, q7, J9, Ka, q8, q9 int32
	var dj, Kb, Kc, Kd, ra, Ke, uz, rb, Kf, rc, Kg, Kh, rd, re, dk, Ki int32
	var Kj, Kk, rf, Kl, uA, rg, Km, rh, Kn, Ko, ri, rj, dl, Kp, Kq, Kr int32
	var rk, Ks, uB, rl, Kt, rm, Ku, Kv, rn, ro, dm, Kw, Kx, Ky, rp, Kz int32
	var uC, rq, KA, rr, KB, KC, rs, rt, dn, KD, KE, KF, ru, KG, uD, rv int32
	var KH, rw, KI, KJ, rx, ry, do, KK, KL, KM, rz, KN, uE, rA, KO, rB int32
	var KP, KQ, rC, rD, dp, KR, KS, KT, rE, KU, dq, KV, fh, uF, KW, rF int32
	var rG, dr, KX, KY, KZ, rH, K0, ds, K1, fi, uG, K2, rI, rJ, dt, K3 int32
	var K4, K5, rK, K6, du, K7, fj, uH, K8, rL, rM, dv, K9, La, Lb, rN int32
	var Lc, dw, Ld, fk, uI, Le, rO, rP, dx, Lf, Lg, Lh, rQ, Li, dy, Lj int32
	var fl, uJ, Lk, rR, rS, dz, Ll, Lm, Ln, rT, Lo, dA, Lp, fm, uK, Lq int32
	var rU, rV, dB, Lr, Ls, Lt, rW, Lu, dC, Lv, fn, uL, Lw, rX, rY, dD int32
	var Lx, Ly, Lz, rZ, LA, dE, LB, fo, uM, LC, r0, r1, dF, LD, LE, LF int32
	var r2, LG, dG, LH, fp, uN, LI, r3, r4, dH, LJ, LK, LL, r5, LM, dI int32
	var LN, fq, uO, LO, r6, r7, dJ, LP, LQ, LR, r8 int32
	var fr, LS, fs, LT, ft, LU, fu, LV, fv, LW, fw, LX, fx, LY, fy, LZ float64
	var fz, L0, fA, L3, fB, L6, fC, L7, fD, L9, fE, Ma, fF, Mb, fG, Mc float64
	var fH, Md, fI, Me, fJ, Mf, fK, Mg, fL, Mh, fM, Mi, fN, Mj, fO, Mk float64
	var fP, Ml, fQ, Mm, fR, Mn, fS, Mo, fT, Mp, fU, Mq, fV, Mr, fW, Ms float64
	var fX, Mt, fY, Mu, fZ, Mv, f0, Mw, f1, Mx, f2, My, f3, Mz, f4, MA float64
	var f5, MB, f6, MC, f7, MD, f8, ME, f9, MF, ga, MG, gb, MH, gc, MI float64
	var gd, MJ, ge, MK, gf, ML, gg, MM, gh, MN, gi, MO, gj, MP, gk, MQ float64
	var gl, MR, gm, MS, gn, MT, gp, MU, gq, MV, gr, MW, gs, MX, gt, MY float64
	var gu, MZ, gv, M0, gw, M1, gx, M2, gy, M3, gz, M4, gA, M5, gB, M6 float64
	var gC, M7, gD, M8, gE, M9, gF, Na, gG, Nb, gH, Nc, gI, Nd, gJ, Ne float64
	var gK, Nf, gL, Ng, gM, Nh, gN, Ni, gO, Nj, gP, Nk, gQ, Nl, gR, Nm float64
	var gS, Nn, gT, No, gU, Np, gV, Nq, gW, Nr, gX, Ns, gY, Nt, gZ, Nu float64
	var g0, Nv, g1, Nw, g2, Nx, g3, Ny, g4, Nz, g5, NA, g6, NB, g7, NC float64
	var g8, ND, g9, NE, ha, NF, hb, NG, hc, NH, hd, NI, he, NJ, hf, NK float64
	var hg, NL, hh, NM, hi, NN, hj, NO, hk, NP, hl, NQ, hm, NR, hn, NS float64
	var ho, NT, hp, NU, hq, NV, hr, NW, hs, NX, ht, NY, hu, NZ, hv, N0 float64
	var hw, N1, hx, N2, hy, N3, hz, N4, hA, N5, hB, N6, hC, N7, hD, N8 float64
	var hE, N9, hF, Oa, hG, Ob, hH, Oc, hI, Od, hJ, Oe, hK, Of, hL, Og float64
	var hM, Oh, hN, Oi, hO, Oj, hP, Ok, hQ, Ol, hR, Om, hS, On, hT, Oo float64
	var hU, Op, hV, Oq, hW, Or, hX, Os, hY, Ot, hZ, Ou, h0, Ov, h1, Ow float64
	var h2, Ox, h3, Oy, h4, Oz, h5, OA, h6, OB, h7, OC float64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = uP, uR, uY, u2, u4, u8, va, ve, vg, vn, vr, vt, vx, vz, vD, vF
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = vJ, vL, vP, vR, vV, vX, v1, v3, v7, v9, wd, wf, wj, wl, wp, wr
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = wv, wx, wB, wD, wH, wJ, wN, wP, wT, wV, wZ, w1, w5, w7, xb, xd
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = xh, xj, xn, xp, xt, xv, xz, xB, xF, xH, xL, xN, xR, xT, xX, xZ
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = x3, x5, x9, yb, yf, yh, yl, yn, yr, yt, yx, yz, yD, yF, yJ, yL
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = yP, yR, yY, y2, y4, zb, zf, zh, zl, zn, zr, zt, zx, zz, zD, zF
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = zJ, zL, zP, zR, zV, zX, z4, z8, Aa, Ae, Ag, Ak, Am, Aq, As, Aw
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = Ay, AC, AE, AI, AK, AO, AQ, AX, A1, A3, A7, A9, Bd, Bf, Bj, Bl
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = Bp, Br, Bv, Bx, BB, BD, BH, BJ, BN, BP, BT, BV, BZ, B1, B5, B7
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = Cb, Cd, Ch, Cj, Cn, Cp, Ct, Cv, Cz, CB, CF, CH, CL, CN, CR, CT
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = CX, CZ, C3, C5, C9, Db, Di, Dp, Dw, DA, DC, DG, DI, DM, DO, DS
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = DU, DY, D0, D7, Eb, Ed, Eh, Ej, En, Ep, Et, Ev, EC, EG, EI, EM
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = EO, ES, EU, E1, E5, E7, Fe, Fl, Fp, Fr, Fy, FF, FM, FT, F0, F7
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = Ge, Gl, Gs, Gz, GG, GN, GU, G1, G8, Hf, Hm, Ht, HA, HH, HO, HV
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = H2, H9, Ig, In, Iu, IB, IF, IH, IO, IV, I2, I9, Jg, Jn, Ju, JB
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = JI, JP, JW, J3, Ka, Kh, Ko, Kv, KC, KJ, KQ, KU, KW, K0, K2, K6
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = K8, Lc, Le, Li, Lk, Lo, Lq, Lu, Lw, LA, LC, LG, LI, LM, LO
	uP = 0
	fr = *(*float64)(unsafe.Add(a, _consts[99]))
	b = *(*int32)(unsafe.Add(a, _consts[100]))
	uQ = *(*int32)(unsafe.Add(a, _consts[101]))
	if uQ != 0 {
		goto dH
	}
	Fn1998(m, fr, b)
	a = m.M
b0:
	uV = 0
	sa = *(*int32)(unsafe.Add(a, _consts[107]))
	if sa == uV {
		goto a
	}
	fs = base.F64_convert_i32_u(sa)
	ib = 7
	uW = *(*int32)(unsafe.Add(a, _consts[101]))
	if uW != 0 {
		goto dI
	}
	Fn1998(m, fs, ib)
	a = m.M
a:
	u2 = 0
	ft = *(*float64)(unsafe.Add(a, _consts[61]))
	e = *(*int32)(unsafe.Add(a, _consts[60]))
	u3 = *(*int32)(unsafe.Add(a, _consts[101]))
	if u3 != 0 {
		goto dJ
	}
	Fn1998(m, ft, e)
	a = m.M
b1:
	u8 = 0
	fu = *(*float64)(unsafe.Add(a, _consts[108]))
	g = *(*int32)(unsafe.Add(a, _consts[109]))
	u9 = *(*int32)(unsafe.Add(a, _consts[101]))
	if u9 != 0 {
		goto dK
	}
	Fn1998(m, fu, g)
	a = m.M
b2:
	ve = 0
	fv = *(*float64)(unsafe.Add(a, _consts[110]))
	i = *(*int32)(unsafe.Add(a, _consts[111]))
	vf = *(*int32)(unsafe.Add(a, _consts[101]))
	if vf != 0 {
		goto dL
	}
	Fn1998(m, fv, i)
	a = m.M
b3:
	vk = 0
	se = *(*int32)(unsafe.Add(a, _consts[112]))
	if se == vk {
		goto b
	}
	fw = base.F64_convert_i32_u(se)
	iq = 7
	vl = *(*int32)(unsafe.Add(a, _consts[101]))
	if vl != 0 {
		goto dM
	}
	Fn1998(m, fw, iq)
	a = m.M
b:
	vr = 0
	fx = *(*float64)(unsafe.Add(a, _consts[19]))
	l = *(*int32)(unsafe.Add(a, _consts[18]))
	vs = *(*int32)(unsafe.Add(a, _consts[101]))
	if vs != 0 {
		goto dN
	}
	Fn1998(m, fx, l)
	a = m.M
b4:
	vx = 0
	fy = *(*float64)(unsafe.Add(a, _consts[113]))
	o = *(*int32)(unsafe.Add(a, _consts[114]))
	vy = *(*int32)(unsafe.Add(a, _consts[101]))
	if vy != 0 {
		goto dO
	}
	Fn1998(m, fy, o)
	a = m.M
b5:
	vD = 0
	fz = *(*float64)(unsafe.Add(a, _consts[115]))
	q = *(*int32)(unsafe.Add(a, _consts[116]))
	vE = *(*int32)(unsafe.Add(a, _consts[101]))
	if vE != 0 {
		goto dP
	}
	Fn1998(m, fz, q)
	a = m.M
b6:
	vJ = 0
	fA = *(*float64)(unsafe.Add(a, _consts[117]))
	s = *(*int32)(unsafe.Add(a, _consts[118]))
	vK = *(*int32)(unsafe.Add(a, _consts[101]))
	if vK != 0 {
		goto dQ
	}
	Fn1998(m, fA, s)
	a = m.M
b7:
	vP = 0
	fB = *(*float64)(unsafe.Add(a, _consts[119]))
	u = *(*int32)(unsafe.Add(a, _consts[120]))
	vQ = *(*int32)(unsafe.Add(a, _consts[101]))
	if vQ != 0 {
		goto dR
	}
	Fn1998(m, fB, u)
	a = m.M
b8:
	vV = 0
	fC = *(*float64)(unsafe.Add(a, _consts[121]))
	w = *(*int32)(unsafe.Add(a, _consts[122]))
	vW = *(*int32)(unsafe.Add(a, _consts[101]))
	if vW != 0 {
		goto dS
	}
	Fn1998(m, fC, w)
	a = m.M
b9:
	v1 = 0
	fD = *(*float64)(unsafe.Add(a, _consts[123]))
	y = *(*int32)(unsafe.Add(a, _consts[124]))
	v2 = *(*int32)(unsafe.Add(a, _consts[101]))
	if v2 != 0 {
		goto dT
	}
	Fn1998(m, fD, y)
	a = m.M
ca:
	v7 = 0
	fE = *(*float64)(unsafe.Add(a, _consts[125]))
	A = *(*int32)(unsafe.Add(a, _consts[126]))
	v8 = *(*int32)(unsafe.Add(a, _consts[101]))
	if v8 != 0 {
		goto dU
	}
	Fn1998(m, fE, A)
	a = m.M
cb:
	wd = 0
	fF = *(*float64)(unsafe.Add(a, _consts[127]))
	C = *(*int32)(unsafe.Add(a, _consts[128]))
	we = *(*int32)(unsafe.Add(a, _consts[101]))
	if we != 0 {
		goto dV
	}
	Fn1998(m, fF, C)
	a = m.M
cc:
	wj = 0
	fG = *(*float64)(unsafe.Add(a, _consts[129]))
	E = *(*int32)(unsafe.Add(a, _consts[130]))
	wk = *(*int32)(unsafe.Add(a, _consts[101]))
	if wk != 0 {
		goto dW
	}
	Fn1998(m, fG, E)
	a = m.M
cd:
	wp = 0
	fH = *(*float64)(unsafe.Add(a, _consts[131]))
	G = *(*int32)(unsafe.Add(a, _consts[132]))
	wq = *(*int32)(unsafe.Add(a, _consts[101]))
	if wq != 0 {
		goto dX
	}
	Fn1998(m, fH, G)
	a = m.M
ce:
	wv = 0
	fI = *(*float64)(unsafe.Add(a, _consts[133]))
	I = *(*int32)(unsafe.Add(a, _consts[134]))
	ww = *(*int32)(unsafe.Add(a, _consts[101]))
	if ww != 0 {
		goto dY
	}
	Fn1998(m, fI, I)
	a = m.M
cf:
	wB = 0
	fJ = *(*float64)(unsafe.Add(a, _consts[135]))
	K = *(*int32)(unsafe.Add(a, _consts[136]))
	wC = *(*int32)(unsafe.Add(a, _consts[101]))
	if wC != 0 {
		goto dZ
	}
	Fn1998(m, fJ, K)
	a = m.M
cg:
	wH = 0
	fK = *(*float64)(unsafe.Add(a, _consts[137]))
	N = *(*int32)(unsafe.Add(a, _consts[138]))
	wI = *(*int32)(unsafe.Add(a, _consts[101]))
	if wI != 0 {
		goto d0
	}
	Fn1998(m, fK, N)
	a = m.M
ch:
	wN = 0
	fL = *(*float64)(unsafe.Add(a, _consts[139]))
	P = *(*int32)(unsafe.Add(a, _consts[140]))
	wO = *(*int32)(unsafe.Add(a, _consts[101]))
	if wO != 0 {
		goto d1
	}
	Fn1998(m, fL, P)
	a = m.M
ci:
	wT = 0
	fM = *(*float64)(unsafe.Add(a, _consts[141]))
	R = *(*int32)(unsafe.Add(a, _consts[142]))
	wU = *(*int32)(unsafe.Add(a, _consts[101]))
	if wU != 0 {
		goto d2
	}
	Fn1998(m, fM, R)
	a = m.M
cj:
	wZ = 0
	fN = *(*float64)(unsafe.Add(a, _consts[143]))
	T = *(*int32)(unsafe.Add(a, _consts[144]))
	w0 = *(*int32)(unsafe.Add(a, _consts[101]))
	if w0 != 0 {
		goto d3
	}
	Fn1998(m, fN, T)
	a = m.M
ck:
	w5 = 0
	fO = *(*float64)(unsafe.Add(a, _consts[55]))
	V = *(*int32)(unsafe.Add(a, _consts[54]))
	w6 = *(*int32)(unsafe.Add(a, _consts[101]))
	if w6 != 0 {
		goto d4
	}
	Fn1998(m, fO, V)
	a = m.M
cl:
	xb = 0
	fP = *(*float64)(unsafe.Add(a, _consts[145]))
	X = *(*int32)(unsafe.Add(a, _consts[146]))
	xc = *(*int32)(unsafe.Add(a, _consts[101]))
	if xc != 0 {
		goto d5
	}
	Fn1998(m, fP, X)
	a = m.M
cm:
	xh = 0
	fQ = *(*float64)(unsafe.Add(a, _consts[147]))
	Z = *(*int32)(unsafe.Add(a, _consts[148]))
	xi = *(*int32)(unsafe.Add(a, _consts[101]))
	if xi != 0 {
		goto d6
	}
	Fn1998(m, fQ, Z)
	a = m.M
cn:
	xn = 0
	fR = *(*float64)(unsafe.Add(a, _consts[149]))
	ab = *(*int32)(unsafe.Add(a, _consts[150]))
	xo = *(*int32)(unsafe.Add(a, _consts[101]))
	if xo != 0 {
		goto d7
	}
	Fn1998(m, fR, ab)
	a = m.M
co:
	xt = 0
	fS = *(*float64)(unsafe.Add(a, _consts[151]))
	ad = *(*int32)(unsafe.Add(a, _consts[152]))
	xu = *(*int32)(unsafe.Add(a, _consts[101]))
	if xu != 0 {
		goto d8
	}
	Fn1998(m, fS, ad)
	a = m.M
cp:
	xz = 0
	fT = *(*float64)(unsafe.Add(a, _consts[153]))
	af = *(*int32)(unsafe.Add(a, _consts[154]))
	xA = *(*int32)(unsafe.Add(a, _consts[101]))
	if xA != 0 {
		goto d9
	}
	Fn1998(m, fT, af)
	a = m.M
cq:
	xF = 0
	fU = *(*float64)(unsafe.Add(a, _consts[155]))
	ah = *(*int32)(unsafe.Add(a, _consts[156]))
	xG = *(*int32)(unsafe.Add(a, _consts[101]))
	if xG != 0 {
		goto ea
	}
	Fn1998(m, fU, ah)
	a = m.M
cr:
	xL = 0
	fV = *(*float64)(unsafe.Add(a, _consts[157]))
	aj = *(*int32)(unsafe.Add(a, _consts[158]))
	xM = *(*int32)(unsafe.Add(a, _consts[101]))
	if xM != 0 {
		goto eb
	}
	Fn1998(m, fV, aj)
	a = m.M
cs:
	xR = 0
	fW = *(*float64)(unsafe.Add(a, _consts[159]))
	al = *(*int32)(unsafe.Add(a, _consts[160]))
	xS = *(*int32)(unsafe.Add(a, _consts[101]))
	if xS != 0 {
		goto ec
	}
	Fn1998(m, fW, al)
	a = m.M
ct:
	xX = 0
	fX = *(*float64)(unsafe.Add(a, _consts[26]))
	an = *(*int32)(unsafe.Add(a, _consts[27]))
	xY = *(*int32)(unsafe.Add(a, _consts[101]))
	if xY != 0 {
		goto ed
	}
	Fn1998(m, fX, an)
	a = m.M
cu:
	x3 = 0
	fY = *(*float64)(unsafe.Add(a, _consts[33]))
	ap = *(*int32)(unsafe.Add(a, _consts[34]))
	x4 = *(*int32)(unsafe.Add(a, _consts[101]))
	if x4 != 0 {
		goto ee
	}
	Fn1998(m, fY, ap)
	a = m.M
cv:
	x9 = 0
	fZ = *(*float64)(unsafe.Add(a, _consts[161]))
	ar = *(*int32)(unsafe.Add(a, _consts[162]))
	ya = *(*int32)(unsafe.Add(a, _consts[101]))
	if ya != 0 {
		goto ef
	}
	Fn1998(m, fZ, ar)
	a = m.M
cw:
	yf = 0
	f0 = *(*float64)(unsafe.Add(a, _consts[52]))
	at = *(*int32)(unsafe.Add(a, _consts[51]))
	yg = *(*int32)(unsafe.Add(a, _consts[101]))
	if yg != 0 {
		goto eg
	}
	Fn1998(m, f0, at)
	a = m.M
cx:
	yl = 0
	f1 = *(*float64)(unsafe.Add(a, _consts[63]))
	av = *(*int32)(unsafe.Add(a, _consts[62]))
	ym = *(*int32)(unsafe.Add(a, _consts[101]))
	if ym != 0 {
		goto eh
	}
	Fn1998(m, f1, av)
	a = m.M
cy:
	yr = 0
	f2 = *(*float64)(unsafe.Add(a, _consts[72]))
	ax = *(*int32)(unsafe.Add(a, _consts[71]))
	ys = *(*int32)(unsafe.Add(a, _consts[101]))
	if ys != 0 {
		goto ei
	}
	Fn1998(m, f2, ax)
	a = m.M
cz:
	yx = 0
	f3 = *(*float64)(unsafe.Add(a, _consts[46]))
	az = *(*int32)(unsafe.Add(a, _consts[45]))
	yy = *(*int32)(unsafe.Add(a, _consts[101]))
	if yy != 0 {
		goto ej
	}
	Fn1998(m, f3, az)
	a = m.M
cA:
	yD = 0
	f4 = *(*float64)(unsafe.Add(a, _consts[32]))
	aB = *(*int32)(unsafe.Add(a, _consts[31]))
	yE = *(*int32)(unsafe.Add(a, _consts[101]))
	if yE != 0 {
		goto ek
	}
	Fn1998(m, f4, aB)
	a = m.M
cB:
	yJ = 0
	f5 = *(*float64)(unsafe.Add(a, _consts[163]))
	aD = *(*int32)(unsafe.Add(a, _consts[164]))
	yK = *(*int32)(unsafe.Add(a, _consts[101]))
	if yK != 0 {
		goto el
	}
	Fn1998(m, f5, aD)
	a = m.M
cC:
	yP = 0
	f6 = *(*float64)(unsafe.Add(a, _consts[165]))
	aF = *(*int32)(unsafe.Add(a, _consts[166]))
	yQ = *(*int32)(unsafe.Add(a, _consts[101]))
	if yQ != 0 {
		goto em
	}
	Fn1998(m, f6, aF)
	a = m.M
cD:
	yV = 0
	sP = *(*int32)(unsafe.Add(a, _consts[167]))
	if sP == yV {
		goto c
	}
	f7 = base.F64_convert_i32_u(sP)
	kf = 7
	yW = *(*int32)(unsafe.Add(a, _consts[101]))
	if yW != 0 {
		goto en
	}
	Fn1998(m, f7, kf)
	a = m.M
c:
	y2 = 0
	f8 = *(*float64)(unsafe.Add(a, _consts[48]))
	aI = *(*int32)(unsafe.Add(a, _consts[47]))
	y3 = *(*int32)(unsafe.Add(a, _consts[101]))
	if y3 != 0 {
		goto eo
	}
	Fn1998(m, f8, aI)
	a = m.M
cE:
	y8 = 0
	sR = *(*int32)(unsafe.Add(a, _consts[168]))
	if sR == y8 {
		goto d
	}
	f9 = base.F64_convert_i32_u(sR)
	kn = 6
	y9 = *(*int32)(unsafe.Add(a, _consts[101]))
	if y9 != 0 {
		goto ep
	}
	Fn1998(m, f9, kn)
	a = m.M
d:
	zf = 0
	ga = *(*float64)(unsafe.Add(a, _consts[50]))
	aL = *(*int32)(unsafe.Add(a, _consts[49]))
	zg = *(*int32)(unsafe.Add(a, _consts[101]))
	if zg != 0 {
		goto eq
	}
	Fn1998(m, ga, aL)
	a = m.M
cF:
	zl = 0
	gb = *(*float64)(unsafe.Add(a, _consts[74]))
	aN = *(*int32)(unsafe.Add(a, _consts[73]))
	zm = *(*int32)(unsafe.Add(a, _consts[101]))
	if zm != 0 {
		goto er
	}
	Fn1998(m, gb, aN)
	a = m.M
cG:
	zr = 0
	gc = *(*float64)(unsafe.Add(a, _consts[169]))
	aP = *(*int32)(unsafe.Add(a, _consts[170]))
	zs = *(*int32)(unsafe.Add(a, _consts[101]))
	if zs != 0 {
		goto es
	}
	Fn1998(m, gc, aP)
	a = m.M
cH:
	zx = 0
	gd = *(*float64)(unsafe.Add(a, _consts[90]))
	aR = *(*int32)(unsafe.Add(a, _consts[91]))
	zy = *(*int32)(unsafe.Add(a, _consts[101]))
	if zy != 0 {
		goto et
	}
	Fn1998(m, gd, aR)
	a = m.M
cI:
	zD = 0
	ge = *(*float64)(unsafe.Add(a, _consts[171]))
	aT = *(*int32)(unsafe.Add(a, _consts[172]))
	zE = *(*int32)(unsafe.Add(a, _consts[101]))
	if zE != 0 {
		goto eu
	}
	Fn1998(m, ge, aT)
	a = m.M
cJ:
	zJ = 0
	gf = *(*float64)(unsafe.Add(a, _consts[173]))
	aV = *(*int32)(unsafe.Add(a, _consts[174]))
	zK = *(*int32)(unsafe.Add(a, _consts[101]))
	if zK != 0 {
		goto ev
	}
	Fn1998(m, gf, aV)
	a = m.M
cK:
	zP = 0
	gg = *(*float64)(unsafe.Add(a, _consts[37]))
	aX = *(*int32)(unsafe.Add(a, _consts[36]))
	zQ = *(*int32)(unsafe.Add(a, _consts[101]))
	if zQ != 0 {
		goto ew
	}
	Fn1998(m, gg, aX)
	a = m.M
cL:
	zV = 0
	gh = *(*float64)(unsafe.Add(a, _consts[38]))
	aZ = *(*int32)(unsafe.Add(a, _consts[39]))
	zW = *(*int32)(unsafe.Add(a, _consts[101]))
	if zW != 0 {
		goto ex
	}
	Fn1998(m, gh, aZ)
	a = m.M
cM:
	z1 = 0
	s0 = *(*int32)(unsafe.Add(a, _consts[175]))
	if s0 == z1 {
		goto e
	}
	gi = base.F64_convert_i32_u(s0)
	kQ = 7
	z2 = *(*int32)(unsafe.Add(a, _consts[101]))
	if z2 != 0 {
		goto ey
	}
	Fn1998(m, gi, kQ)
	a = m.M
e:
	z8 = 0
	gj = *(*float64)(unsafe.Add(a, _consts[176]))
	a2 = *(*int32)(unsafe.Add(a, _consts[177]))
	z9 = *(*int32)(unsafe.Add(a, _consts[101]))
	if z9 != 0 {
		goto ez
	}
	Fn1998(m, gj, a2)
	a = m.M
cN:
	Ae = 0
	gk = *(*float64)(unsafe.Add(a, _consts[67]))
	a4 = *(*int32)(unsafe.Add(a, _consts[66]))
	Af = *(*int32)(unsafe.Add(a, _consts[101]))
	if Af != 0 {
		goto eA
	}
	Fn1998(m, gk, a4)
	a = m.M
cO:
	Ak = 0
	gl = *(*float64)(unsafe.Add(a, _consts[69]))
	a6 = *(*int32)(unsafe.Add(a, _consts[68]))
	Al = *(*int32)(unsafe.Add(a, _consts[101]))
	if Al != 0 {
		goto eB
	}
	Fn1998(m, gl, a6)
	a = m.M
cP:
	Aq = 0
	gm = *(*float64)(unsafe.Add(a, _consts[65]))
	a8 = *(*int32)(unsafe.Add(a, _consts[64]))
	Ar = *(*int32)(unsafe.Add(a, _consts[101]))
	if Ar != 0 {
		goto eC
	}
	Fn1998(m, gm, a8)
	a = m.M
cQ:
	Aw = 0
	gn = *(*float64)(unsafe.Add(a, _consts[57]))
	ba = *(*int32)(unsafe.Add(a, _consts[56]))
	Ax = *(*int32)(unsafe.Add(a, _consts[101]))
	if Ax != 0 {
		goto eD
	}
	Fn1998(m, gn, ba)
	a = m.M
cR:
	AC = 0
	gp = *(*float64)(unsafe.Add(a, _consts[59]))
	bc = *(*int32)(unsafe.Add(a, _consts[58]))
	AD = *(*int32)(unsafe.Add(a, _consts[101]))
	if AD != 0 {
		goto eE
	}
	Fn1998(m, gp, bc)
	a = m.M
cS:
	AI = 0
	gq = *(*float64)(unsafe.Add(a, _consts[178]))
	be = *(*int32)(unsafe.Add(a, _consts[179]))
	AJ = *(*int32)(unsafe.Add(a, _consts[101]))
	if AJ != 0 {
		goto eF
	}
	Fn1998(m, gq, be)
	a = m.M
cT:
	AO = 0
	gr = *(*float64)(unsafe.Add(a, _consts[180]))
	bg = *(*int32)(unsafe.Add(a, _consts[181]))
	AP = *(*int32)(unsafe.Add(a, _consts[101]))
	if AP != 0 {
		goto eG
	}
	Fn1998(m, gr, bg)
	a = m.M
cU:
	AU = 0
	s9 = *(*int32)(unsafe.Add(a, _consts[182]))
	if s9 == AU {
		goto f
	}
	gs = base.F64_convert_i32_u(s9)
	lj = 7
	AV = *(*int32)(unsafe.Add(a, _consts[101]))
	if AV != 0 {
		goto eH
	}
	Fn1998(m, gs, lj)
	a = m.M
f:
	A1 = 0
	gt = *(*float64)(unsafe.Add(a, _consts[183]))
	bj = *(*int32)(unsafe.Add(a, _consts[184]))
	A2 = *(*int32)(unsafe.Add(a, _consts[101]))
	if A2 != 0 {
		goto eI
	}
	Fn1998(m, gt, bj)
	a = m.M
cV:
	A7 = 0
	gu = *(*float64)(unsafe.Add(a, _consts[185]))
	bl = *(*int32)(unsafe.Add(a, _consts[186]))
	A8 = *(*int32)(unsafe.Add(a, _consts[101]))
	if A8 != 0 {
		goto eJ
	}
	Fn1998(m, gu, bl)
	a = m.M
cW:
	Bd = 0
	gv = *(*float64)(unsafe.Add(a, _consts[187]))
	bn = *(*int32)(unsafe.Add(a, _consts[188]))
	Be = *(*int32)(unsafe.Add(a, _consts[101]))
	if Be != 0 {
		goto eK
	}
	Fn1998(m, gv, bn)
	a = m.M
cX:
	Bj = 0
	gw = *(*float64)(unsafe.Add(a, _consts[189]))
	bp = *(*int32)(unsafe.Add(a, _consts[190]))
	Bk = *(*int32)(unsafe.Add(a, _consts[101]))
	if Bk != 0 {
		goto eL
	}
	Fn1998(m, gw, bp)
	a = m.M
cY:
	Bp = 0
	gx = *(*float64)(unsafe.Add(a, _consts[191]))
	br = *(*int32)(unsafe.Add(a, _consts[192]))
	Bq = *(*int32)(unsafe.Add(a, _consts[101]))
	if Bq != 0 {
		goto eM
	}
	Fn1998(m, gx, br)
	a = m.M
cZ:
	Bv = 0
	gy = *(*float64)(unsafe.Add(a, _consts[193]))
	bt = *(*int32)(unsafe.Add(a, _consts[194]))
	Bw = *(*int32)(unsafe.Add(a, _consts[101]))
	if Bw != 0 {
		goto eN
	}
	Fn1998(m, gy, bt)
	a = m.M
c0:
	BB = 0
	gz = *(*float64)(unsafe.Add(a, _consts[195]))
	bv = *(*int32)(unsafe.Add(a, _consts[196]))
	BC = *(*int32)(unsafe.Add(a, _consts[101]))
	if BC != 0 {
		goto eO
	}
	Fn1998(m, gz, bv)
	a = m.M
c1:
	BH = 0
	gA = *(*float64)(unsafe.Add(a, _consts[197]))
	bx = *(*int32)(unsafe.Add(a, _consts[198]))
	BI = *(*int32)(unsafe.Add(a, _consts[101]))
	if BI != 0 {
		goto eP
	}
	Fn1998(m, gA, bx)
	a = m.M
c2:
	BN = 0
	gB = *(*float64)(unsafe.Add(a, _consts[199]))
	bz = *(*int32)(unsafe.Add(a, _consts[200]))
	BO = *(*int32)(unsafe.Add(a, _consts[101]))
	if BO != 0 {
		goto eQ
	}
	Fn1998(m, gB, bz)
	a = m.M
c3:
	BT = 0
	gC = *(*float64)(unsafe.Add(a, _consts[201]))
	bB = *(*int32)(unsafe.Add(a, _consts[202]))
	BU = *(*int32)(unsafe.Add(a, _consts[101]))
	if BU != 0 {
		goto eR
	}
	Fn1998(m, gC, bB)
	a = m.M
c4:
	BZ = 0
	gD = *(*float64)(unsafe.Add(a, _consts[203]))
	bD = *(*int32)(unsafe.Add(a, _consts[204]))
	B0 = *(*int32)(unsafe.Add(a, _consts[101]))
	if B0 != 0 {
		goto eS
	}
	Fn1998(m, gD, bD)
	a = m.M
c5:
	B5 = 0
	gE = *(*float64)(unsafe.Add(a, _consts[205]))
	bF = *(*int32)(unsafe.Add(a, _consts[206]))
	B6 = *(*int32)(unsafe.Add(a, _consts[101]))
	if B6 != 0 {
		goto eT
	}
	Fn1998(m, gE, bF)
	a = m.M
c6:
	Cb = 0
	gF = *(*float64)(unsafe.Add(a, _consts[207]))
	bH = *(*int32)(unsafe.Add(a, _consts[208]))
	Cc = *(*int32)(unsafe.Add(a, _consts[101]))
	if Cc != 0 {
		goto eU
	}
	Fn1998(m, gF, bH)
	a = m.M
c7:
	Ch = 0
	gG = *(*float64)(unsafe.Add(a, _consts[209]))
	bJ = *(*int32)(unsafe.Add(a, _consts[210]))
	Ci = *(*int32)(unsafe.Add(a, _consts[101]))
	if Ci != 0 {
		goto eV
	}
	Fn1998(m, gG, bJ)
	a = m.M
c8:
	Cn = 0
	gH = *(*float64)(unsafe.Add(a, _consts[211]))
	bL = *(*int32)(unsafe.Add(a, _consts[212]))
	Co = *(*int32)(unsafe.Add(a, _consts[101]))
	if Co != 0 {
		goto eW
	}
	Fn1998(m, gH, bL)
	a = m.M
c9:
	Ct = 0
	gI = *(*float64)(unsafe.Add(a, _consts[213]))
	bN = *(*int32)(unsafe.Add(a, _consts[214]))
	Cu = *(*int32)(unsafe.Add(a, _consts[101]))
	if Cu != 0 {
		goto eX
	}
	Fn1998(m, gI, bN)
	a = m.M
da:
	Cz = 0
	gJ = *(*float64)(unsafe.Add(a, _consts[215]))
	bP = *(*int32)(unsafe.Add(a, _consts[216]))
	CA = *(*int32)(unsafe.Add(a, _consts[101]))
	if CA != 0 {
		goto eY
	}
	Fn1998(m, gJ, bP)
	a = m.M
db:
	CF = 0
	gK = *(*float64)(unsafe.Add(a, _consts[217]))
	bR = *(*int32)(unsafe.Add(a, _consts[218]))
	CG = *(*int32)(unsafe.Add(a, _consts[101]))
	if CG != 0 {
		goto eZ
	}
	Fn1998(m, gK, bR)
	a = m.M
dc:
	CL = 0
	gL = *(*float64)(unsafe.Add(a, _consts[219]))
	bT = *(*int32)(unsafe.Add(a, _consts[220]))
	CM = *(*int32)(unsafe.Add(a, _consts[101]))
	if CM != 0 {
		goto e0
	}
	Fn1998(m, gL, bT)
	a = m.M
dd:
	CR = 0
	gM = *(*float64)(unsafe.Add(a, _consts[221]))
	bV = *(*int32)(unsafe.Add(a, _consts[222]))
	CS = *(*int32)(unsafe.Add(a, _consts[101]))
	if CS != 0 {
		goto e1
	}
	Fn1998(m, gM, bV)
	a = m.M
de:
	CX = 0
	gN = *(*float64)(unsafe.Add(a, _consts[223]))
	bX = *(*int32)(unsafe.Add(a, _consts[224]))
	CY = *(*int32)(unsafe.Add(a, _consts[101]))
	if CY != 0 {
		goto e2
	}
	Fn1998(m, gN, bX)
	a = m.M
df:
	C3 = 0
	gO = *(*float64)(unsafe.Add(a, _consts[225]))
	bZ = *(*int32)(unsafe.Add(a, _consts[226]))
	C4 = *(*int32)(unsafe.Add(a, _consts[101]))
	if C4 != 0 {
		goto e3
	}
	Fn1998(m, gO, bZ)
	a = m.M
dg:
	C9 = 0
	gP = *(*float64)(unsafe.Add(a, _consts[227]))
	b1 = *(*int32)(unsafe.Add(a, _consts[228]))
	Da = *(*int32)(unsafe.Add(a, _consts[101]))
	if Da != 0 {
		goto e4
	}
	Fn1998(m, gP, b1)
	a = m.M
dh:
	Df = 0
	tx = *(*int32)(unsafe.Add(a, _consts[229]))
	if tx == Df {
		goto g
	}
	gQ = base.F64_convert_i32_u(tx)
	mv = 7
	Dg = *(*int32)(unsafe.Add(a, _consts[101]))
	if Dg != 0 {
		goto e5
	}
	Fn1998(m, gQ, mv)
	a = m.M
g:
	Dm = 0
	ty = *(*int32)(unsafe.Add(a, _consts[230]))
	if ty == Dm {
		goto h
	}
	gR = base.F64_convert_i32_u(ty)
	mA = 6
	Dn = *(*int32)(unsafe.Add(a, _consts[101]))
	if Dn != 0 {
		goto e6
	}
	Fn1998(m, gR, mA)
	a = m.M
h:
	Dt = 0
	tz = *(*int32)(unsafe.Add(a, _consts[231]))
	if tz == Dt {
		goto i
	}
	gS = base.F64_convert_i32_u(tz)
	mF = 6
	Du = *(*int32)(unsafe.Add(a, _consts[101]))
	if Du != 0 {
		goto e7
	}
	Fn1998(m, gS, mF)
	a = m.M
i:
	DA = 0
	gT = *(*float64)(unsafe.Add(a, _consts[232]))
	b6 = *(*int32)(unsafe.Add(a, _consts[233]))
	DB = *(*int32)(unsafe.Add(a, _consts[101]))
	if DB != 0 {
		goto e8
	}
	Fn1998(m, gT, b6)
	a = m.M
di:
	DG = 0
	gU = *(*float64)(unsafe.Add(a, _consts[234]))
	b8 = *(*int32)(unsafe.Add(a, _consts[235]))
	DH = *(*int32)(unsafe.Add(a, _consts[101]))
	if DH != 0 {
		goto e9
	}
	Fn1998(m, gU, b8)
	a = m.M
dj:
	DM = 0
	gV = *(*float64)(unsafe.Add(a, _consts[236]))
	ca = *(*int32)(unsafe.Add(a, _consts[237]))
	DN = *(*int32)(unsafe.Add(a, _consts[101]))
	if DN != 0 {
		goto fa
	}
	Fn1998(m, gV, ca)
	a = m.M
dk:
	DS = 0
	gW = *(*float64)(unsafe.Add(a, _consts[238]))
	cc = *(*int32)(unsafe.Add(a, _consts[239]))
	DT = *(*int32)(unsafe.Add(a, _consts[101]))
	if DT != 0 {
		goto fb
	}
	Fn1998(m, gW, cc)
	a = m.M
dl:
	DY = 0
	gX = *(*float64)(unsafe.Add(a, _consts[240]))
	ce = *(*int32)(unsafe.Add(a, _consts[241]))
	DZ = *(*int32)(unsafe.Add(a, _consts[101]))
	if DZ != 0 {
		goto fc
	}
	Fn1998(m, gX, ce)
	a = m.M
dm:
	D4 = 0
	tF = *(*int32)(unsafe.Add(a, _consts[96]))
	if tF == D4 {
		goto j
	}
	gY = base.F64_convert_i32_u(tF)
	mZ = 6
	D5 = *(*int32)(unsafe.Add(a, _consts[101]))
	if D5 != 0 {
		goto fd
	}
	Fn1998(m, gY, mZ)
	a = m.M
j:
	Eb = 0
	gZ = *(*float64)(unsafe.Add(a, _consts[242]))
	ch = *(*int32)(unsafe.Add(a, _consts[243]))
	Ec = *(*int32)(unsafe.Add(a, _consts[101]))
	if Ec != 0 {
		goto fe
	}
	Fn1998(m, gZ, ch)
	a = m.M
dn:
	Eh = 0
	g0 = *(*float64)(unsafe.Add(a, _consts[244]))
	cj = *(*int32)(unsafe.Add(a, _consts[245]))
	Ei = *(*int32)(unsafe.Add(a, _consts[101]))
	if Ei != 0 {
		goto ff
	}
	Fn1998(m, g0, cj)
	a = m.M
do:
	En = 0
	g1 = *(*float64)(unsafe.Add(a, _consts[246]))
	cl = *(*int32)(unsafe.Add(a, _consts[247]))
	Eo = *(*int32)(unsafe.Add(a, _consts[101]))
	if Eo != 0 {
		goto fg
	}
	Fn1998(m, g1, cl)
	a = m.M
dp:
	Et = 0
	g2 = *(*float64)(unsafe.Add(a, _consts[248]))
	cn = *(*int32)(unsafe.Add(a, _consts[249]))
	Eu = *(*int32)(unsafe.Add(a, _consts[101]))
	if Eu != 0 {
		goto fh
	}
	Fn1998(m, g2, cn)
	a = m.M
dq:
	Ez = 0
	tK = *(*int32)(unsafe.Add(a, _consts[250]))
	if tK == Ez {
		goto k
	}
	g3 = base.F64_convert_i32_u(tK)
	ng = 7
	EA = *(*int32)(unsafe.Add(a, _consts[101]))
	if EA != 0 {
		goto fi
	}
	Fn1998(m, g3, ng)
	a = m.M
k:
	EG = 0
	g4 = *(*float64)(unsafe.Add(a, _consts[251]))
	cq = *(*int32)(unsafe.Add(a, _consts[252]))
	EH = *(*int32)(unsafe.Add(a, _consts[101]))
	if EH != 0 {
		goto fj
	}
	Fn1998(m, g4, cq)
	a = m.M
dr:
	EM = 0
	g5 = *(*float64)(unsafe.Add(a, _consts[253]))
	cs = *(*int32)(unsafe.Add(a, _consts[254]))
	EN = *(*int32)(unsafe.Add(a, _consts[101]))
	if EN != 0 {
		goto fk
	}
	Fn1998(m, g5, cs)
	a = m.M
ds:
	ES = 0
	g6 = *(*float64)(unsafe.Add(a, _consts[255]))
	cu = *(*int32)(unsafe.Add(a, _consts[256]))
	ET = *(*int32)(unsafe.Add(a, _consts[101]))
	if ET != 0 {
		goto fl
	}
	Fn1998(m, g6, cu)
	a = m.M
dt:
	EY = 0
	tO = *(*int32)(unsafe.Add(a, _consts[257]))
	if tO == EY {
		goto l
	}
	g7 = base.F64_convert_i32_u(tO)
	nu = 6
	EZ = *(*int32)(unsafe.Add(a, _consts[101]))
	if EZ != 0 {
		goto fm
	}
	Fn1998(m, g7, nu)
	a = m.M
l:
	E5 = 0
	g8 = *(*float64)(unsafe.Add(a, _consts[258]))
	cx = *(*int32)(unsafe.Add(a, _consts[259]))
	E6 = *(*int32)(unsafe.Add(a, _consts[101]))
	if E6 != 0 {
		goto fn
	}
	Fn1998(m, g8, cx)
	a = m.M
du:
	Fb = 0
	tQ = *(*int32)(unsafe.Add(a, _consts[260]))
	if tQ == Fb {
		goto m
	}
	g9 = base.F64_convert_i32_u(tQ)
	nC = 6
	Fc = *(*int32)(unsafe.Add(a, _consts[101]))
	if Fc != 0 {
		goto fo
	}
	Fn1998(m, g9, nC)
	a = m.M
m:
	Fi = 0
	tR = *(*int32)(unsafe.Add(a, _consts[261]))
	if tR == Fi {
		goto n
	}
	ha = base.F64_convert_i32_u(tR)
	nH = 7
	Fj = *(*int32)(unsafe.Add(a, _consts[101]))
	if Fj != 0 {
		goto fp
	}
	Fn1998(m, ha, nH)
	a = m.M
n:
	Fp = 0
	hb = *(*float64)(unsafe.Add(a, _consts[262]))
	cB = *(*int32)(unsafe.Add(a, _consts[263]))
	Fq = *(*int32)(unsafe.Add(a, _consts[101]))
	if Fq != 0 {
		goto fq
	}
	Fn1998(m, hb, cB)
	a = m.M
dv:
	Fv = 0
	tT = *(*int32)(unsafe.Add(a, _consts[264]))
	if tT == Fv {
		goto o
	}
	hc = base.F64_convert_i32_u(tT)
	nP = 7
	Fw = *(*int32)(unsafe.Add(a, _consts[101]))
	if Fw != 0 {
		goto fr
	}
	Fn1998(m, hc, nP)
	a = m.M
o:
	FC = 0
	tU = *(*int32)(unsafe.Add(a, _consts[265]))
	if tU == FC {
		goto p
	}
	hd = base.F64_convert_i32_u(tU)
	nU = 7
	FD = *(*int32)(unsafe.Add(a, _consts[101]))
	if FD != 0 {
		goto fs
	}
	Fn1998(m, hd, nU)
	a = m.M
p:
	FJ = 0
	tV = *(*int32)(unsafe.Add(a, _consts[266]))
	if tV == FJ {
		goto q
	}
	he = base.F64_convert_i32_u(tV)
	nZ = 7
	FK = *(*int32)(unsafe.Add(a, _consts[101]))
	if FK != 0 {
		goto ft
	}
	Fn1998(m, he, nZ)
	a = m.M
q:
	FQ = 0
	tW = *(*int32)(unsafe.Add(a, _consts[267]))
	if tW == FQ {
		goto r
	}
	hf = base.F64_convert_i32_u(tW)
	n4 = 7
	FR = *(*int32)(unsafe.Add(a, _consts[101]))
	if FR != 0 {
		goto fu
	}
	Fn1998(m, hf, n4)
	a = m.M
r:
	FX = 0
	tX = *(*int32)(unsafe.Add(a, _consts[268]))
	if tX == FX {
		goto s
	}
	hg = base.F64_convert_i32_u(tX)
	n9 = 7
	FY = *(*int32)(unsafe.Add(a, _consts[101]))
	if FY != 0 {
		goto fv
	}
	Fn1998(m, hg, n9)
	a = m.M
s:
	F4 = 0
	tY = *(*int32)(unsafe.Add(a, _consts[269]))
	if tY == F4 {
		goto t
	}
	hh = base.F64_convert_i32_u(tY)
	oe = 7
	F5 = *(*int32)(unsafe.Add(a, _consts[101]))
	if F5 != 0 {
		goto fw
	}
	Fn1998(m, hh, oe)
	a = m.M
t:
	Gb = 0
	tZ = *(*int32)(unsafe.Add(a, _consts[270]))
	if tZ == Gb {
		goto u
	}
	hi = base.F64_convert_i32_u(tZ)
	oj = 7
	Gc = *(*int32)(unsafe.Add(a, _consts[101]))
	if Gc != 0 {
		goto fx
	}
	Fn1998(m, hi, oj)
	a = m.M
u:
	Gi = 0
	t0 = *(*int32)(unsafe.Add(a, _consts[271]))
	if t0 == Gi {
		goto v
	}
	hj = base.F64_convert_i32_u(t0)
	oo = 7
	Gj = *(*int32)(unsafe.Add(a, _consts[101]))
	if Gj != 0 {
		goto fy
	}
	Fn1998(m, hj, oo)
	a = m.M
v:
	Gp = 0
	t1 = *(*int32)(unsafe.Add(a, _consts[272]))
	if t1 == Gp {
		goto w
	}
	hk = base.F64_convert_i32_u(t1)
	ot = 7
	Gq = *(*int32)(unsafe.Add(a, _consts[101]))
	if Gq != 0 {
		goto fz
	}
	Fn1998(m, hk, ot)
	a = m.M
w:
	Gw = 0
	t2 = *(*int32)(unsafe.Add(a, _consts[273]))
	if t2 == Gw {
		goto x
	}
	hl = base.F64_convert_i32_u(t2)
	oy = 7
	Gx = *(*int32)(unsafe.Add(a, _consts[101]))
	if Gx != 0 {
		goto fA
	}
	Fn1998(m, hl, oy)
	a = m.M
x:
	GD = 0
	t3 = *(*int32)(unsafe.Add(a, _consts[274]))
	if t3 == GD {
		goto y
	}
	hm = base.F64_convert_i32_u(t3)
	oD = 7
	GE = *(*int32)(unsafe.Add(a, _consts[101]))
	if GE != 0 {
		goto fB
	}
	Fn1998(m, hm, oD)
	a = m.M
y:
	GK = 0
	t4 = *(*int32)(unsafe.Add(a, _consts[275]))
	if t4 == GK {
		goto z
	}
	hn = base.F64_convert_i32_u(t4)
	oI = 7
	GL = *(*int32)(unsafe.Add(a, _consts[101]))
	if GL != 0 {
		goto fC
	}
	Fn1998(m, hn, oI)
	a = m.M
z:
	GR = 0
	t5 = *(*int32)(unsafe.Add(a, _consts[276]))
	if t5 == GR {
		goto A
	}
	ho = base.F64_convert_i32_u(t5)
	oN = 7
	GS = *(*int32)(unsafe.Add(a, _consts[101]))
	if GS != 0 {
		goto fD
	}
	Fn1998(m, ho, oN)
	a = m.M
A:
	GY = 0
	t6 = *(*int32)(unsafe.Add(a, _consts[277]))
	if t6 == GY {
		goto B
	}
	hp = base.F64_convert_i32_u(t6)
	oS = 7
	GZ = *(*int32)(unsafe.Add(a, _consts[101]))
	if GZ != 0 {
		goto fE
	}
	Fn1998(m, hp, oS)
	a = m.M
B:
	G5 = 0
	t7 = *(*int32)(unsafe.Add(a, _consts[278]))
	if t7 == G5 {
		goto C
	}
	hq = base.F64_convert_i32_u(t7)
	oX = 7
	G6 = *(*int32)(unsafe.Add(a, _consts[101]))
	if G6 != 0 {
		goto fF
	}
	Fn1998(m, hq, oX)
	a = m.M
C:
	Hc = 0
	t8 = *(*int32)(unsafe.Add(a, _consts[279]))
	if t8 == Hc {
		goto D
	}
	hr = base.F64_convert_i32_u(t8)
	o2 = 7
	Hd = *(*int32)(unsafe.Add(a, _consts[101]))
	if Hd != 0 {
		goto fG
	}
	Fn1998(m, hr, o2)
	a = m.M
D:
	Hj = 0
	t9 = *(*int32)(unsafe.Add(a, _consts[280]))
	if t9 == Hj {
		goto E
	}
	hs = base.F64_convert_i32_u(t9)
	o7 = 7
	Hk = *(*int32)(unsafe.Add(a, _consts[101]))
	if Hk != 0 {
		goto fH
	}
	Fn1998(m, hs, o7)
	a = m.M
E:
	Hq = 0
	ua = *(*int32)(unsafe.Add(a, _consts[281]))
	if ua == Hq {
		goto F
	}
	ht = base.F64_convert_i32_u(ua)
	pc = 7
	Hr = *(*int32)(unsafe.Add(a, _consts[101]))
	if Hr != 0 {
		goto fI
	}
	Fn1998(m, ht, pc)
	a = m.M
F:
	Hx = 0
	ub = *(*int32)(unsafe.Add(a, _consts[282]))
	if ub == Hx {
		goto G
	}
	hu = base.F64_convert_i32_u(ub)
	ph = 7
	Hy = *(*int32)(unsafe.Add(a, _consts[101]))
	if Hy != 0 {
		goto fJ
	}
	Fn1998(m, hu, ph)
	a = m.M
G:
	HE = 0
	uc = *(*int32)(unsafe.Add(a, _consts[283]))
	if uc == HE {
		goto H
	}
	hv = base.F64_convert_i32_u(uc)
	pm = 7
	HF = *(*int32)(unsafe.Add(a, _consts[101]))
	if HF != 0 {
		goto fK
	}
	Fn1998(m, hv, pm)
	a = m.M
H:
	HL = 0
	ud = *(*int32)(unsafe.Add(a, _consts[284]))
	if ud == HL {
		goto I
	}
	hw = base.F64_convert_i32_u(ud)
	pr = 7
	HM = *(*int32)(unsafe.Add(a, _consts[101]))
	if HM != 0 {
		goto fL
	}
	Fn1998(m, hw, pr)
	a = m.M
I:
	HS = 0
	ue = *(*int32)(unsafe.Add(a, _consts[285]))
	if ue == HS {
		goto J
	}
	hx = base.F64_convert_i32_u(ue)
	pw = 7
	HT = *(*int32)(unsafe.Add(a, _consts[101]))
	if HT != 0 {
		goto fM
	}
	Fn1998(m, hx, pw)
	a = m.M
J:
	HZ = 0
	uf = *(*int32)(unsafe.Add(a, _consts[286]))
	if uf == HZ {
		goto K
	}
	hy = base.F64_convert_i32_u(uf)
	pB = 7
	H0 = *(*int32)(unsafe.Add(a, _consts[101]))
	if H0 != 0 {
		goto fN
	}
	Fn1998(m, hy, pB)
	a = m.M
K:
	H6 = 0
	ug = *(*int32)(unsafe.Add(a, _consts[287]))
	if ug == H6 {
		goto L
	}
	hz = base.F64_convert_i32_u(ug)
	pG = 7
	H7 = *(*int32)(unsafe.Add(a, _consts[101]))
	if H7 != 0 {
		goto fO
	}
	Fn1998(m, hz, pG)
	a = m.M
L:
	Id = 0
	uh = *(*int32)(unsafe.Add(a, _consts[288]))
	if uh == Id {
		goto M
	}
	hA = base.F64_convert_i32_u(uh)
	pL = 7
	Ie = *(*int32)(unsafe.Add(a, _consts[101]))
	if Ie != 0 {
		goto fP
	}
	Fn1998(m, hA, pL)
	a = m.M
M:
	Ik = 0
	ui = *(*int32)(unsafe.Add(a, _consts[289]))
	if ui == Ik {
		goto N
	}
	hB = base.F64_convert_i32_u(ui)
	pQ = 7
	Il = *(*int32)(unsafe.Add(a, _consts[101]))
	if Il != 0 {
		goto fQ
	}
	Fn1998(m, hB, pQ)
	a = m.M
N:
	Ir = 0
	uj = *(*int32)(unsafe.Add(a, _consts[290]))
	if uj == Ir {
		goto O
	}
	hC = base.F64_convert_i32_u(uj)
	pV = 7
	Is = *(*int32)(unsafe.Add(a, _consts[101]))
	if Is != 0 {
		goto fR
	}
	Fn1998(m, hC, pV)
	a = m.M
O:
	Iy = 0
	uk = *(*int32)(unsafe.Add(a, _consts[291]))
	if uk == Iy {
		goto P
	}
	hD = base.F64_convert_i32_u(uk)
	p0 = 6
	Iz = *(*int32)(unsafe.Add(a, _consts[101]))
	if Iz != 0 {
		goto fS
	}
	Fn1998(m, hD, p0)
	a = m.M
P:
	IF = 0
	hE = *(*float64)(unsafe.Add(a, _consts[292]))
	c5 = *(*int32)(unsafe.Add(a, _consts[293]))
	IG = *(*int32)(unsafe.Add(a, _consts[101]))
	if IG != 0 {
		goto fT
	}
	Fn1998(m, hE, c5)
	a = m.M
dw:
	IL = 0
	um = *(*int32)(unsafe.Add(a, _consts[294]))
	if um == IL {
		goto Q
	}
	hF = base.F64_convert_i32_u(um)
	p8 = 6
	IM = *(*int32)(unsafe.Add(a, _consts[101]))
	if IM != 0 {
		goto fU
	}
	Fn1998(m, hF, p8)
	a = m.M
Q:
	IS = 0
	un = *(*int32)(unsafe.Add(a, _consts[295]))
	if un == IS {
		goto R
	}
	hG = base.F64_convert_i32_u(un)
	qd = 6
	IT = *(*int32)(unsafe.Add(a, _consts[101]))
	if IT != 0 {
		goto fV
	}
	Fn1998(m, hG, qd)
	a = m.M
R:
	IZ = 0
	uo = *(*int32)(unsafe.Add(a, _consts[296]))
	if uo == IZ {
		goto S
	}
	hH = base.F64_convert_i32_u(uo)
	qi = 6
	I0 = *(*int32)(unsafe.Add(a, _consts[101]))
	if I0 != 0 {
		goto fW
	}
	Fn1998(m, hH, qi)
	a = m.M
S:
	I6 = 0
	up = *(*int32)(unsafe.Add(a, _consts[297]))
	if up == I6 {
		goto T
	}
	hI = base.F64_convert_i32_u(up)
	qn = 6
	I7 = *(*int32)(unsafe.Add(a, _consts[101]))
	if I7 != 0 {
		goto fX
	}
	Fn1998(m, hI, qn)
	a = m.M
T:
	Jd = 0
	uq = *(*int32)(unsafe.Add(a, _consts[298]))
	if uq == Jd {
		goto U
	}
	hJ = base.F64_convert_i32_u(uq)
	qs = 6
	Je = *(*int32)(unsafe.Add(a, _consts[101]))
	if Je != 0 {
		goto fY
	}
	Fn1998(m, hJ, qs)
	a = m.M
U:
	Jk = 0
	ur = *(*int32)(unsafe.Add(a, _consts[299]))
	if ur == Jk {
		goto V
	}
	hK = base.F64_convert_i32_u(ur)
	qx = 6
	Jl = *(*int32)(unsafe.Add(a, _consts[101]))
	if Jl != 0 {
		goto fZ
	}
	Fn1998(m, hK, qx)
	a = m.M
V:
	Jr = 0
	us = *(*int32)(unsafe.Add(a, _consts[300]))
	if us == Jr {
		goto W
	}
	hL = base.F64_convert_i32_u(us)
	qC = 6
	Js = *(*int32)(unsafe.Add(a, _consts[101]))
	if Js != 0 {
		goto f0
	}
	Fn1998(m, hL, qC)
	a = m.M
W:
	Jy = 0
	ut = *(*int32)(unsafe.Add(a, _consts[301]))
	if ut == Jy {
		goto X
	}
	hM = base.F64_convert_i32_u(ut)
	qH = 6
	Jz = *(*int32)(unsafe.Add(a, _consts[101]))
	if Jz != 0 {
		goto f1
	}
	Fn1998(m, hM, qH)
	a = m.M
X:
	JF = 0
	uu = *(*int32)(unsafe.Add(a, _consts[302]))
	if uu == JF {
		goto Y
	}
	hN = base.F64_convert_i32_u(uu)
	qM = 6
	JG = *(*int32)(unsafe.Add(a, _consts[101]))
	if JG != 0 {
		goto f2
	}
	Fn1998(m, hN, qM)
	a = m.M
Y:
	JM = 0
	uv = *(*int32)(unsafe.Add(a, _consts[303]))
	if uv == JM {
		goto Z
	}
	hO = base.F64_convert_i32_u(uv)
	qR = 6
	JN = *(*int32)(unsafe.Add(a, _consts[101]))
	if JN != 0 {
		goto f3
	}
	Fn1998(m, hO, qR)
	a = m.M
Z:
	JT = 0
	uw = *(*int32)(unsafe.Add(a, _consts[304]))
	if uw == JT {
		goto aa
	}
	hP = base.F64_convert_i32_u(uw)
	qW = 6
	JU = *(*int32)(unsafe.Add(a, _consts[101]))
	if JU != 0 {
		goto f4
	}
	Fn1998(m, hP, qW)
	a = m.M
aa:
	J0 = 0
	ux = *(*int32)(unsafe.Add(a, _consts[89]))
	if ux == J0 {
		goto ab
	}
	hQ = base.F64_convert_i32_u(ux)
	q1 = 6
	J1 = *(*int32)(unsafe.Add(a, _consts[101]))
	if J1 != 0 {
		goto f5
	}
	Fn1998(m, hQ, q1)
	a = m.M
ab:
	J7 = 0
	uy = *(*int32)(unsafe.Add(a, _consts[305]))
	if uy == J7 {
		goto ac
	}
	hR = base.F64_convert_i32_u(uy)
	q6 = 6
	J8 = *(*int32)(unsafe.Add(a, _consts[101]))
	if J8 != 0 {
		goto f6
	}
	Fn1998(m, hR, q6)
	a = m.M
ac:
	Ke = 0
	uz = *(*int32)(unsafe.Add(a, _consts[306]))
	if uz == Ke {
		goto ad
	}
	hS = base.F64_convert_i32_u(uz)
	rb = 6
	Kf = *(*int32)(unsafe.Add(a, _consts[101]))
	if Kf != 0 {
		goto f7
	}
	Fn1998(m, hS, rb)
	a = m.M
ad:
	Kl = 0
	uA = *(*int32)(unsafe.Add(a, _consts[307]))
	if uA == Kl {
		goto ae
	}
	hT = base.F64_convert_i32_u(uA)
	rg = 6
	Km = *(*int32)(unsafe.Add(a, _consts[101]))
	if Km != 0 {
		goto f8
	}
	Fn1998(m, hT, rg)
	a = m.M
ae:
	Ks = 0
	uB = *(*int32)(unsafe.Add(a, _consts[308]))
	if uB == Ks {
		goto af
	}
	hU = base.F64_convert_i32_u(uB)
	rl = 6
	Kt = *(*int32)(unsafe.Add(a, _consts[101]))
	if Kt != 0 {
		goto f9
	}
	Fn1998(m, hU, rl)
	a = m.M
af:
	Kz = 0
	uC = *(*int32)(unsafe.Add(a, _consts[309]))
	if uC == Kz {
		goto ag
	}
	hV = base.F64_convert_i32_u(uC)
	rq = 6
	KA = *(*int32)(unsafe.Add(a, _consts[101]))
	if KA != 0 {
		goto ga
	}
	Fn1998(m, hV, rq)
	a = m.M
ag:
	KG = 0
	uD = *(*int32)(unsafe.Add(a, _consts[310]))
	if uD == KG {
		goto ah
	}
	hW = base.F64_convert_i32_u(uD)
	rv = 6
	KH = *(*int32)(unsafe.Add(a, _consts[101]))
	if KH != 0 {
		goto gb
	}
	Fn1998(m, hW, rv)
	a = m.M
ah:
	KN = 0
	uE = *(*int32)(unsafe.Add(a, _consts[311]))
	if uE == KN {
		goto ai
	}
	hX = base.F64_convert_i32_u(uE)
	rA = 6
	KO = *(*int32)(unsafe.Add(a, _consts[101]))
	if KO != 0 {
		goto gc
	}
	Fn1998(m, hX, rA)
	a = m.M
ai:
	KU = 0
	hY = *(*float64)(unsafe.Add(a, _consts[312]))
	dq = *(*int32)(unsafe.Add(a, _consts[313]))
	KV = *(*int32)(unsafe.Add(a, _consts[101]))
	if KV != 0 {
		goto gd
	}
	Fn1998(m, hY, dq)
	a = m.M
dx:
	K0 = 0
	hZ = *(*float64)(unsafe.Add(a, _consts[314]))
	ds = *(*int32)(unsafe.Add(a, _consts[315]))
	K1 = *(*int32)(unsafe.Add(a, _consts[101]))
	if K1 != 0 {
		goto ge
	}
	Fn1998(m, hZ, ds)
	a = m.M
dy:
	K6 = 0
	h0 = *(*float64)(unsafe.Add(a, _consts[316]))
	du = *(*int32)(unsafe.Add(a, _consts[317]))
	K7 = *(*int32)(unsafe.Add(a, _consts[101]))
	if K7 != 0 {
		goto gf
	}
	Fn1998(m, h0, du)
	a = m.M
dz:
	Lc = 0
	h1 = *(*float64)(unsafe.Add(a, _consts[318]))
	dw = *(*int32)(unsafe.Add(a, _consts[319]))
	Ld = *(*int32)(unsafe.Add(a, _consts[101]))
	if Ld != 0 {
		goto gg
	}
	Fn1998(m, h1, dw)
	a = m.M
dA:
	Li = 0
	h2 = *(*float64)(unsafe.Add(a, _consts[320]))
	dy = *(*int32)(unsafe.Add(a, _consts[321]))
	Lj = *(*int32)(unsafe.Add(a, _consts[101]))
	if Lj != 0 {
		goto gh
	}
	Fn1998(m, h2, dy)
	a = m.M
dB:
	Lo = 0
	h3 = *(*float64)(unsafe.Add(a, _consts[322]))
	dA = *(*int32)(unsafe.Add(a, _consts[323]))
	Lp = *(*int32)(unsafe.Add(a, _consts[101]))
	if Lp != 0 {
		goto gi
	}
	Fn1998(m, h3, dA)
	a = m.M
dC:
	Lu = 0
	h4 = *(*float64)(unsafe.Add(a, _consts[324]))
	dC = *(*int32)(unsafe.Add(a, _consts[325]))
	Lv = *(*int32)(unsafe.Add(a, _consts[101]))
	if Lv != 0 {
		goto gj
	}
	Fn1998(m, h4, dC)
	a = m.M
dD:
	LA = 0
	h5 = *(*float64)(unsafe.Add(a, _consts[326]))
	dE = *(*int32)(unsafe.Add(a, _consts[327]))
	LB = *(*int32)(unsafe.Add(a, _consts[101]))
	if LB != 0 {
		goto gk
	}
	Fn1998(m, h5, dE)
	a = m.M
dE:
	LG = 0
	h6 = *(*float64)(unsafe.Add(a, _consts[328]))
	dG = *(*int32)(unsafe.Add(a, _consts[329]))
	LH = *(*int32)(unsafe.Add(a, _consts[101]))
	if LH != 0 {
		goto gl
	}
	Fn1998(m, h6, dG)
	a = m.M
dF:
	LM = 0
	h7 = *(*float64)(unsafe.Add(a, _consts[330]))
	dI = *(*int32)(unsafe.Add(a, _consts[331]))
	LN = *(*int32)(unsafe.Add(a, _consts[101]))
	if LN != 0 {
		goto gm
	}
	Fn1998(m, h7, dI)
	a = m.M
dG:
	return
dH:
	dK = base.I32_trunc_sat_f64_s(fr)
	if dK != 0 {
		goto gn
	}
	if b != 4 {
		goto aj
	}
gn:
	r9 = *(*int32)(unsafe.Add(a, _consts[40]))
	if b&-129 != 67 {
		goto gp
	}
	if uint32(dK) < uint32(r9) {
		goto aj
	}
gp:
	if dK < 1 {
		goto gq
	}
	if !(uint32(dK) < uint32(r9)) {
	}
gq:
	uR = 0
	h8 = *(*int32)(unsafe.Add(a, _consts[102]))
	h9 = *(*int32)(unsafe.Add(a, _consts[103]))
	if h9 != 16 {
		goto gr
	}
	c = h8 << 4
	uS = 0
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[104]))) = uS
	uT = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[105]))) = b
	LS = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[106])))
	*(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[106]))) = fr
	*(*int32)(unsafe.Add(a, _consts[102])) = (h8 + 1) & 15
	Fn1998(m, LS, uT)
	a = m.M
	goto b0
aj:
	goto b0
gr:
	uU = 0
	*(*int32)(unsafe.Add(a, _consts[103])) = h9 + 1
	ia = (h8 + h9) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[104]))) = uU
	*(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[105]))) = b
	*(*float64)(unsafe.Add(a, uint32(ia)+uint32(_consts[106]))) = fr
	goto aj
dI:
	ic = base.I32_trunc_sat_f64_s(fs)
	if ic != 0 {
		goto gs
	}
gt:
	goto a
gs:
	uX = *(*int32)(unsafe.Add(a, _consts[40]))
	if ic < 1 {
		goto gu
	}
	if !(uint32(ic) < uint32(uX)) {
	}
gu:
	uY = 0
	id = *(*int32)(unsafe.Add(a, _consts[102]))
	ie = *(*int32)(unsafe.Add(a, _consts[103]))
	if ie == 16 {
		d = id << 4
		uZ = 0
		*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[104]))) = uZ
		u0 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[105])))
		*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[105]))) = ib
		LT = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[106])))
		*(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[106]))) = fs
		*(*int32)(unsafe.Add(a, _consts[102])) = (id + 1) & 15
		Fn1998(m, LT, u0)
		a = m.M
		goto a
	}
	u1 = 0
	*(*int32)(unsafe.Add(a, _consts[103])) = ie + 1
	ig = (id + ie) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(ig)+uint32(_consts[104]))) = u1
	*(*int32)(unsafe.Add(a, uint32(ig)+uint32(_consts[105]))) = ib
	*(*float64)(unsafe.Add(a, uint32(ig)+uint32(_consts[106]))) = fs
	goto gt
dJ:
	dL = base.I32_trunc_sat_f64_s(ft)
	if dL != 0 {
		goto gv
	}
	if e != 4 {
		goto ak
	}
gv:
	sb = *(*int32)(unsafe.Add(a, _consts[40]))
	if e&-129 != 67 {
		goto gw
	}
	if uint32(dL) < uint32(sb) {
		goto ak
	}
gw:
	if dL < 1 {
		goto gx
	}
	if !(uint32(dL) < uint32(sb)) {
	}
gx:
	u4 = 0
	ih = *(*int32)(unsafe.Add(a, _consts[102]))
	ii = *(*int32)(unsafe.Add(a, _consts[103]))
	if ii != 16 {
		goto gy
	}
	f = ih << 4
	u5 = 0
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[104]))) = u5
	u6 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[105]))) = e
	LU = *(*float64)(unsafe.Add(a, uint32(f)+uint32(_consts[106])))
	*(*float64)(unsafe.Add(a, uint32(f)+uint32(_consts[106]))) = ft
	*(*int32)(unsafe.Add(a, _consts[102])) = (ih + 1) & 15
	Fn1998(m, LU, u6)
	a = m.M
	goto b1
ak:
	goto b1
gy:
	u7 = 0
	*(*int32)(unsafe.Add(a, _consts[103])) = ii + 1
	ij = (ih + ii) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(ij)+uint32(_consts[104]))) = u7
	*(*int32)(unsafe.Add(a, uint32(ij)+uint32(_consts[105]))) = e
	*(*float64)(unsafe.Add(a, uint32(ij)+uint32(_consts[106]))) = ft
	goto ak
dK:
	dM = base.I32_trunc_sat_f64_s(fu)
	if dM != 0 {
		goto gz
	}
	if g != 4 {
		goto al
	}
gz:
	sc = *(*int32)(unsafe.Add(a, _consts[40]))
	if g&-129 != 67 {
		goto gA
	}
	if uint32(dM) < uint32(sc) {
		goto al
	}
gA:
	if dM < 1 {
		goto gB
	}
	if !(uint32(dM) < uint32(sc)) {
	}
gB:
	va = 0
	ik = *(*int32)(unsafe.Add(a, _consts[102]))
	il = *(*int32)(unsafe.Add(a, _consts[103]))
	if il != 16 {
		goto gC
	}
	h = ik << 4
	vb = 0
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[104]))) = vb
	vc = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[105]))) = g
	LV = *(*float64)(unsafe.Add(a, uint32(h)+uint32(_consts[106])))
	*(*float64)(unsafe.Add(a, uint32(h)+uint32(_consts[106]))) = fu
	*(*int32)(unsafe.Add(a, _consts[102])) = (ik + 1) & 15
	Fn1998(m, LV, vc)
	a = m.M
	goto b2
al:
	goto b2
gC:
	vd = 0
	*(*int32)(unsafe.Add(a, _consts[103])) = il + 1
	im = (ik + il) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(im)+uint32(_consts[104]))) = vd
	*(*int32)(unsafe.Add(a, uint32(im)+uint32(_consts[105]))) = g
	*(*float64)(unsafe.Add(a, uint32(im)+uint32(_consts[106]))) = fu
	goto al
dL:
	dN = base.I32_trunc_sat_f64_s(fv)
	if dN != 0 {
		goto gD
	}
	if i != 4 {
		goto am
	}
gD:
	sd = *(*int32)(unsafe.Add(a, _consts[40]))
	if i&-129 != 67 {
		goto gE
	}
	if uint32(dN) < uint32(sd) {
		goto am
	}
gE:
	if dN < 1 {
		goto gF
	}
	if !(uint32(dN) < uint32(sd)) {
	}
gF:
	vg = 0
	in = *(*int32)(unsafe.Add(a, _consts[102]))
	io = *(*int32)(unsafe.Add(a, _consts[103]))
	if io != 16 {
		goto gG
	}
	j = in << 4
	vh = 0
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[104]))) = vh
	vi = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[105]))) = i
	LW = *(*float64)(unsafe.Add(a, uint32(j)+uint32(_consts[106])))
	*(*float64)(unsafe.Add(a, uint32(j)+uint32(_consts[106]))) = fv
	*(*int32)(unsafe.Add(a, _consts[102])) = (in + 1) & 15
	Fn1998(m, LW, vi)
	a = m.M
	goto b3
am:
	goto b3
gG:
	vj = 0
	*(*int32)(unsafe.Add(a, _consts[103])) = io + 1
	ip = (in + io) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(ip)+uint32(_consts[104]))) = vj
	*(*int32)(unsafe.Add(a, uint32(ip)+uint32(_consts[105]))) = i
	*(*float64)(unsafe.Add(a, uint32(ip)+uint32(_consts[106]))) = fv
	goto am
dM:
	ir = base.I32_trunc_sat_f64_s(fw)
	if ir != 0 {
		goto gH
	}
gI:
	goto b
gH:
	vm = *(*int32)(unsafe.Add(a, _consts[40]))
	if ir < 1 {
		goto gJ
	}
	if !(uint32(ir) < uint32(vm)) {
	}
gJ:
	vn = 0
	is = *(*int32)(unsafe.Add(a, _consts[102]))
	it = *(*int32)(unsafe.Add(a, _consts[103]))
	if it == 16 {
		k = is << 4
		vo = 0
		*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[104]))) = vo
		vp = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[105])))
		*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[105]))) = iq
		LX = *(*float64)(unsafe.Add(a, uint32(k)+uint32(_consts[106])))
		*(*float64)(unsafe.Add(a, uint32(k)+uint32(_consts[106]))) = fw
		*(*int32)(unsafe.Add(a, _consts[102])) = (is + 1) & 15
		Fn1998(m, LX, vp)
		a = m.M
		goto b
	}
	vq = 0
	*(*int32)(unsafe.Add(a, _consts[103])) = it + 1
	iu = (is + it) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(iu)+uint32(_consts[104]))) = vq
	*(*int32)(unsafe.Add(a, uint32(iu)+uint32(_consts[105]))) = iq
	*(*float64)(unsafe.Add(a, uint32(iu)+uint32(_consts[106]))) = fw
	goto gI
dN:
	dO = base.I32_trunc_sat_f64_s(fx)
	if dO != 0 {
		goto gK
	}
	if l != 4 {
		goto an
	}
gK:
	sf = *(*int32)(unsafe.Add(a, _consts[40]))
	if l&-129 != 67 {
		goto gL
	}
	if uint32(dO) < uint32(sf) {
		goto an
	}
gL:
	if dO < 1 {
		goto gM
	}
	if !(uint32(dO) < uint32(sf)) {
	}
gM:
	vt = 0
	iv = *(*int32)(unsafe.Add(a, _consts[102]))
	iw = *(*int32)(unsafe.Add(a, _consts[103]))
	if iw != 16 {
		goto gN
	}
	n = iv << 4
	vu = 0
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[104]))) = vu
	vv = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[105]))) = l
	LY = *(*float64)(unsafe.Add(a, uint32(n)+uint32(_consts[106])))
	*(*float64)(unsafe.Add(a, uint32(n)+uint32(_consts[106]))) = fx
	*(*int32)(unsafe.Add(a, _consts[102])) = (iv + 1) & 15
	Fn1998(m, LY, vv)
	a = m.M
	goto b4
an:
	goto b4
gN:
	vw = 0
	*(*int32)(unsafe.Add(a, _consts[103])) = iw + 1
	ix = (iv + iw) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(ix)+uint32(_consts[104]))) = vw
	*(*int32)(unsafe.Add(a, uint32(ix)+uint32(_consts[105]))) = l
	*(*float64)(unsafe.Add(a, uint32(ix)+uint32(_consts[106]))) = fx
	goto an
dO:
	dP = base.I32_trunc_sat_f64_s(fy)
	if dP != 0 {
		goto gO
	}
	if o != 4 {
		goto ao
	}
gO:
	sg = *(*int32)(unsafe.Add(a, _consts[40]))
	if o&-129 != 67 {
		goto gP
	}
	if uint32(dP) < uint32(sg) {
		goto ao
	}
gP:
	if dP < 1 {
		goto gQ
	}
	if !(uint32(dP) < uint32(sg)) {
	}
gQ:
	vz = 0
	iy = *(*int32)(unsafe.Add(a, _consts[102]))
	iz = *(*int32)(unsafe.Add(a, _consts[103]))
	if iz != 16 {
		goto gR
	}
	p = iy << 4
	vA = 0
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[104]))) = vA
	vB = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[105]))) = o
	LZ = *(*float64)(unsafe.Add(a, uint32(p)+uint32(_consts[106])))
	*(*float64)(unsafe.Add(a, uint32(p)+uint32(_consts[106]))) = fy
	*(*int32)(unsafe.Add(a, _consts[102])) = (iy + 1) & 15
	Fn1998(m, LZ, vB)
	a = m.M
	goto b5
ao:
	goto b5
gR:
	vC = 0
	*(*int32)(unsafe.Add(a, _consts[103])) = iz + 1
	iA = (iy + iz) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(iA)+uint32(_consts[104]))) = vC
	*(*int32)(unsafe.Add(a, uint32(iA)+uint32(_consts[105]))) = o
	*(*float64)(unsafe.Add(a, uint32(iA)+uint32(_consts[106]))) = fy
	goto ao
dP:
	dQ = base.I32_trunc_sat_f64_s(fz)
	if dQ != 0 {
		goto gS
	}
	if q != 4 {
		goto ap
	}
gS:
	sh = *(*int32)(unsafe.Add(a, _consts[40]))
	if q&-129 != 67 {
		goto gT
	}
	if uint32(dQ) < uint32(sh) {
		goto ap
	}
gT:
	if dQ < 1 {
		goto gU
	}
	if !(uint32(dQ) < uint32(sh)) {
	}
gU:
	vF = 0
	iB = *(*int32)(unsafe.Add(a, _consts[102]))
	iC = *(*int32)(unsafe.Add(a, _consts[103]))
	if iC != 16 {
		goto gV
	}
	r = iB << 4
	vG = 0
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[104]))) = vG
	vH = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[105]))) = q
	L0 = *(*float64)(unsafe.Add(a, uint32(r)+uint32(_consts[106])))
	*(*float64)(unsafe.Add(a, uint32(r)+uint32(_consts[106]))) = fz
	*(*int32)(unsafe.Add(a, _consts[102])) = (iB + 1) & 15
	Fn1998(m, L0, vH)
	a = m.M
	goto b6
ap:
	goto b6
gV:
	vI = 0
	*(*int32)(unsafe.Add(a, _consts[103])) = iC + 1
	iD = (iB + iC) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(iD)+uint32(_consts[104]))) = vI
	*(*int32)(unsafe.Add(a, uint32(iD)+uint32(_consts[105]))) = q
	*(*float64)(unsafe.Add(a, uint32(iD)+uint32(_consts[106]))) = fz
	goto ap
dQ:
	dR = base.I32_trunc_sat_f64_s(fA)
	if dR != 0 {
		goto gW
	}
	if s != 4 {
		goto aq
	}
gW:
	si = *(*int32)(unsafe.Add(a, _consts[40]))
	if s&-129 != 67 {
		goto gX
	}
	if uint32(dR) < uint32(si) {
		goto aq
	}
gX:
	if dR < 1 {
		goto gY
	}
	if !(uint32(dR) < uint32(si)) {
	}
gY:
	vL = 0
	iE = *(*int32)(unsafe.Add(a, _consts[102]))
	iF = *(*int32)(unsafe.Add(a, _consts[103]))
	if iF != 16 {
		goto gZ
	}
	t = iE << 4
	vM = 0
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[104]))) = vM
	vN = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[105]))) = s
	L3 = *(*float64)(unsafe.Add(a, uint32(t)+uint32(_consts[106])))
	*(*float64)(unsafe.Add(a, uint32(t)+uint32(_consts[106]))) = fA
	*(*int32)(unsafe.Add(a, _consts[102])) = (iE + 1) & 15
	Fn1998(m, L3, vN)
	a = m.M
	goto b7
aq:
	goto b7
gZ:
	vO = 0
	*(*int32)(unsafe.Add(a, _consts[103])) = iF + 1
	iG = (iE + iF) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(iG)+uint32(_consts[104]))) = vO
	*(*int32)(unsafe.Add(a, uint32(iG)+uint32(_consts[105]))) = s
	*(*float64)(unsafe.Add(a, uint32(iG)+uint32(_consts[106]))) = fA
	goto aq
dR:
	dS = base.I32_trunc_sat_f64_s(fB)
	if dS != 0 {
		goto g0
	}
	if u != 4 {
		goto ar
	}
g0:
	sj = *(*int32)(unsafe.Add(a, _consts[40]))
	if u&-129 != 67 {
		goto g1
	}
	if uint32(dS) < uint32(sj) {
		goto ar
	}
g1:
	if dS < 1 {
		goto g2
	}
	if !(uint32(dS) < uint32(sj)) {
	}
g2:
	vR = 0
	iH = *(*int32)(unsafe.Add(a, _consts[102]))
	iI = *(*int32)(unsafe.Add(a, _consts[103]))
	if iI != 16 {
		goto g3
	}
	v = iH << 4
	vS = 0
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[104]))) = vS
	vT = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[105]))) = u
	L6 = *(*float64)(unsafe.Add(a, uint32(v)+uint32(_consts[106])))
	*(*float64)(unsafe.Add(a, uint32(v)+uint32(_consts[106]))) = fB
	*(*int32)(unsafe.Add(a, _consts[102])) = (iH + 1) & 15
	Fn1998(m, L6, vT)
	a = m.M
	goto b8
ar:
	goto b8
g3:
	vU = 0
	*(*int32)(unsafe.Add(a, _consts[103])) = iI + 1
	iJ = (iH + iI) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(iJ)+uint32(_consts[104]))) = vU
	*(*int32)(unsafe.Add(a, uint32(iJ)+uint32(_consts[105]))) = u
	*(*float64)(unsafe.Add(a, uint32(iJ)+uint32(_consts[106]))) = fB
	goto ar
dS:
	dT = base.I32_trunc_sat_f64_s(fC)
	if dT != 0 {
		goto g4
	}
	if w != 4 {
		goto as
	}
g4:
	sk = *(*int32)(unsafe.Add(a, _consts[40]))
	if w&-129 != 67 {
		goto g5
	}
	if uint32(dT) < uint32(sk) {
		goto as
	}
g5:
	if dT < 1 {
		goto g6
	}
	if !(uint32(dT) < uint32(sk)) {
	}
g6:
	vX = 0
	iK = *(*int32)(unsafe.Add(a, _consts[102]))
	iL = *(*int32)(unsafe.Add(a, _consts[103]))
	if iL != 16 {
		goto g7
	}
	x = iK << 4
	vY = 0
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[104]))) = vY
	vZ = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[105]))) = w
	L7 = *(*float64)(unsafe.Add(a, uint32(x)+uint32(_consts[106])))
	*(*float64)(unsafe.Add(a, uint32(x)+uint32(_consts[106]))) = fC
	*(*int32)(unsafe.Add(a, _consts[102])) = (iK + 1) & 15
	Fn1998(m, L7, vZ)
	a = m.M
	goto b9
as:
	goto b9
g7:
	v0 = 0
	*(*int32)(unsafe.Add(a, _consts[103])) = iL + 1
	iM = (iK + iL) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(iM)+uint32(_consts[104]))) = v0
	*(*int32)(unsafe.Add(a, uint32(iM)+uint32(_consts[105]))) = w
	*(*float64)(unsafe.Add(a, uint32(iM)+uint32(_consts[106]))) = fC
	goto as
dT:
	dU = base.I32_trunc_sat_f64_s(fD)
	if dU != 0 {
		goto g8
	}
	if y != 4 {
		goto at
	}
g8:
	sl = *(*int32)(unsafe.Add(a, _consts[40]))
	if y&-129 != 67 {
		goto g9
	}
	if uint32(dU) < uint32(sl) {
		goto at
	}
g9:
	if dU < 1 {
		goto ha
	}
	if !(uint32(dU) < uint32(sl)) {
	}
ha:
	v3 = 0
	iN = *(*int32)(unsafe.Add(a, _consts[102]))
	iO = *(*int32)(unsafe.Add(a, _consts[103]))
	if iO != 16 {
		goto hb
	}
	z = iN << 4
	v4 = 0
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[104]))) = v4
	v5 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[105]))) = y
	L9 = *(*float64)(unsafe.Add(a, uint32(z)+uint32(_consts[106])))
	*(*float64)(unsafe.Add(a, uint32(z)+uint32(_consts[106]))) = fD
	*(*int32)(unsafe.Add(a, _consts[102])) = (iN + 1) & 15
	Fn1998(m, L9, v5)
	a = m.M
	goto ca
at:
	goto ca
hb:
	v6 = 0
	*(*int32)(unsafe.Add(a, _consts[103])) = iO + 1
	iP = (iN + iO) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(iP)+uint32(_consts[104]))) = v6
	*(*int32)(unsafe.Add(a, uint32(iP)+uint32(_consts[105]))) = y
	*(*float64)(unsafe.Add(a, uint32(iP)+uint32(_consts[106]))) = fD
	goto at
dU:
	dV = base.I32_trunc_sat_f64_s(fE)
	if dV != 0 {
		goto hc
	}
	if A != 4 {
		goto au
	}
hc:
	sm = *(*int32)(unsafe.Add(a, _consts[40]))
	if A&-129 != 67 {
		goto hd
	}
	if uint32(dV) < uint32(sm) {
		goto au
	}
hd:
	if dV < 1 {
		goto he
	}
	if !(uint32(dV) < uint32(sm)) {
	}
he:
	v9 = 0
	iQ = *(*int32)(unsafe.Add(a, _consts[102]))
	iR = *(*int32)(unsafe.Add(a, _consts[103]))
	if iR != 16 {
		goto hf
	}
	B = iQ << 4
	wa = 0
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[104]))) = wa
	wb = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[105]))) = A
	Ma = *(*float64)(unsafe.Add(a, uint32(B)+uint32(_consts[106])))
	*(*float64)(unsafe.Add(a, uint32(B)+uint32(_consts[106]))) = fE
	*(*int32)(unsafe.Add(a, _consts[102])) = (iQ + 1) & 15
	Fn1998(m, Ma, wb)
	a = m.M
	goto cb
au:
	goto cb
hf:
	wc = 0
	*(*int32)(unsafe.Add(a, _consts[103])) = iR + 1
	iS = (iQ + iR) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(iS)+uint32(_consts[104]))) = wc
	*(*int32)(unsafe.Add(a, uint32(iS)+uint32(_consts[105]))) = A
	*(*float64)(unsafe.Add(a, uint32(iS)+uint32(_consts[106]))) = fE
	goto au
dV:
	dW = base.I32_trunc_sat_f64_s(fF)
	if dW != 0 {
		goto hg
	}
	if C != 4 {
		goto av
	}
hg:
	sn = *(*int32)(unsafe.Add(a, _consts[40]))
	if C&-129 != 67 {
		goto hh
	}
	if uint32(dW) < uint32(sn) {
		goto av
	}
hh:
	if dW < 1 {
		goto hi
	}
	if !(uint32(dW) < uint32(sn)) {
	}
hi:
	wf = 0
	iT = *(*int32)(unsafe.Add(a, _consts[102]))
	iU = *(*int32)(unsafe.Add(a, _consts[103]))
	if iU != 16 {
		goto hj
	}
	D = iT << 4
	wg = 0
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[104]))) = wg
	wh = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[105]))) = C
	Mb = *(*float64)(unsafe.Add(a, uint32(D)+uint32(_consts[106])))
	*(*float64)(unsafe.Add(a, uint32(D)+uint32(_consts[106]))) = fF
	*(*int32)(unsafe.Add(a, _consts[102])) = (iT + 1) & 15
	Fn1998(m, Mb, wh)
	a = m.M
	goto cc
av:
	goto cc
hj:
	wi = 0
	*(*int32)(unsafe.Add(a, _consts[103])) = iU + 1
	iV = (iT + iU) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(iV)+uint32(_consts[104]))) = wi
	*(*int32)(unsafe.Add(a, uint32(iV)+uint32(_consts[105]))) = C
	*(*float64)(unsafe.Add(a, uint32(iV)+uint32(_consts[106]))) = fF
	goto av
dW:
	dX = base.I32_trunc_sat_f64_s(fG)
	if dX != 0 {
		goto hk
	}
	if E != 4 {
		goto aw
	}
hk:
	so = *(*int32)(unsafe.Add(a, _consts[40]))
	if E&-129 != 67 {
		goto hl
	}
	if uint32(dX) < uint32(so) {
		goto aw
	}
hl:
	if dX < 1 {
		goto hm
	}
	if !(uint32(dX) < uint32(so)) {
	}
hm:
	wl = 0
	iW = *(*int32)(unsafe.Add(a, _consts[102]))
	iX = *(*int32)(unsafe.Add(a, _consts[103]))
	if iX != 16 {
		goto hn
	}
	F = iW << 4
	wm = 0
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[104]))) = wm
	wn = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[105]))) = E
	Mc = *(*float64)(unsafe.Add(a, uint32(F)+uint32(_consts[106])))
	*(*float64)(unsafe.Add(a, uint32(F)+uint32(_consts[106]))) = fG
	*(*int32)(unsafe.Add(a, _consts[102])) = (iW + 1) & 15
	Fn1998(m, Mc, wn)
	a = m.M
	goto cd
aw:
	goto cd
hn:
	wo = 0
	*(*int32)(unsafe.Add(a, _consts[103])) = iX + 1
	iY = (iW + iX) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(iY)+uint32(_consts[104]))) = wo
	*(*int32)(unsafe.Add(a, uint32(iY)+uint32(_consts[105]))) = E
	*(*float64)(unsafe.Add(a, uint32(iY)+uint32(_consts[106]))) = fG
	goto aw
dX:
	dY = base.I32_trunc_sat_f64_s(fH)
	if dY != 0 {
		goto ho
	}
	if G != 4 {
		goto ax
	}
ho:
	sp = *(*int32)(unsafe.Add(a, _consts[40]))
	if G&-129 != 67 {
		goto hp
	}
	if uint32(dY) < uint32(sp) {
		goto ax
	}
hp:
	if dY < 1 {
		goto hq
	}
	if !(uint32(dY) < uint32(sp)) {
	}
hq:
	wr = 0
	iZ = *(*int32)(unsafe.Add(a, _consts[102]))
	i0 = *(*int32)(unsafe.Add(a, _consts[103]))
	if i0 != 16 {
		goto hr
	}
	H = iZ << 4
	ws = 0
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[104]))) = ws
	wt = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[105]))) = G
	Md = *(*float64)(unsafe.Add(a, uint32(H)+uint32(_consts[106])))
	*(*float64)(unsafe.Add(a, uint32(H)+uint32(_consts[106]))) = fH
	*(*int32)(unsafe.Add(a, _consts[102])) = (iZ + 1) & 15
	Fn1998(m, Md, wt)
	a = m.M
	goto ce
ax:
	goto ce
hr:
	wu = 0
	*(*int32)(unsafe.Add(a, _consts[103])) = i0 + 1
	i1 = (iZ + i0) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(i1)+uint32(_consts[104]))) = wu
	*(*int32)(unsafe.Add(a, uint32(i1)+uint32(_consts[105]))) = G
	*(*float64)(unsafe.Add(a, uint32(i1)+uint32(_consts[106]))) = fH
	goto ax
dY:
	dZ = base.I32_trunc_sat_f64_s(fI)
	if dZ != 0 {
		goto hs
	}
	if I != 4 {
		goto ay
	}
hs:
	sq = *(*int32)(unsafe.Add(a, _consts[40]))
	if I&-129 != 67 {
		goto ht
	}
	if uint32(dZ) < uint32(sq) {
		goto ay
	}
ht:
	if dZ < 1 {
		goto hu
	}
	if !(uint32(dZ) < uint32(sq)) {
	}
hu:
	wx = 0
	i2 = *(*int32)(unsafe.Add(a, _consts[102]))
	i3 = *(*int32)(unsafe.Add(a, _consts[103]))
	if i3 != 16 {
		goto hv
	}
	J = i2 << 4
	wy = 0
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[104]))) = wy
	wz = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[105]))) = I
	Me = *(*float64)(unsafe.Add(a, uint32(J)+uint32(_consts[106])))
	*(*float64)(unsafe.Add(a, uint32(J)+uint32(_consts[106]))) = fI
	*(*int32)(unsafe.Add(a, _consts[102])) = (i2 + 1) & 15
	Fn1998(m, Me, wz)
	a = m.M
	goto cf
ay:
	goto cf
hv:
	wA = 0
	*(*int32)(unsafe.Add(a, _consts[103])) = i3 + 1
	i4 = (i2 + i3) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(i4)+uint32(_consts[104]))) = wA
	*(*int32)(unsafe.Add(a, uint32(i4)+uint32(_consts[105]))) = I
	*(*float64)(unsafe.Add(a, uint32(i4)+uint32(_consts[106]))) = fI
	goto ay
dZ:
	d0 = base.I32_trunc_sat_f64_s(fJ)
	if d0 != 0 {
		goto hw
	}
	if K != 4 {
		goto az
	}
hw:
	sr = *(*int32)(unsafe.Add(a, _consts[40]))
	if K&-129 != 67 {
		goto hx
	}
	if uint32(d0) < uint32(sr) {
		goto az
	}
hx:
	if d0 < 1 {
		goto hy
	}
	if !(uint32(d0) < uint32(sr)) {
	}
hy:
	wD = 0
	i5 = *(*int32)(unsafe.Add(a, _consts[102]))
	i6 = *(*int32)(unsafe.Add(a, _consts[103]))
	if i6 != 16 {
		goto hz
	}
	L = i5 << 4
	wE = 0
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[104]))) = wE
	wF = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[105]))) = K
	Mf = *(*float64)(unsafe.Add(a, uint32(L)+uint32(_consts[106])))
	*(*float64)(unsafe.Add(a, uint32(L)+uint32(_consts[106]))) = fJ
	*(*int32)(unsafe.Add(a, _consts[102])) = (i5 + 1) & 15
	Fn1998(m, Mf, wF)
	a = m.M
	goto cg
az:
	goto cg
hz:
	wG = 0
	*(*int32)(unsafe.Add(a, _consts[103])) = i6 + 1
	i7 = (i5 + i6) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(i7)+uint32(_consts[104]))) = wG
	*(*int32)(unsafe.Add(a, uint32(i7)+uint32(_consts[105]))) = K
	*(*float64)(unsafe.Add(a, uint32(i7)+uint32(_consts[106]))) = fJ
	goto az
d0:
	d1 = base.I32_trunc_sat_f64_s(fK)
	if d1 != 0 {
		goto hA
	}
	if N != 4 {
		goto aA
	}
hA:
	ss = *(*int32)(unsafe.Add(a, _consts[40]))
	if N&-129 != 67 {
		goto hB
	}
	if uint32(d1) < uint32(ss) {
		goto aA
	}
hB:
	if d1 < 1 {
		goto hC
	}
	if !(uint32(d1) < uint32(ss)) {
	}
hC:
	wJ = 0
	i8 = *(*int32)(unsafe.Add(a, _consts[102]))
	i9 = *(*int32)(unsafe.Add(a, _consts[103]))
	if i9 != 16 {
		goto hD
	}
	O = i8 << 4
	wK = 0
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[104]))) = wK
	wL = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[105]))) = N
	Mg = *(*float64)(unsafe.Add(a, uint32(O)+uint32(_consts[106])))
	*(*float64)(unsafe.Add(a, uint32(O)+uint32(_consts[106]))) = fK
	*(*int32)(unsafe.Add(a, _consts[102])) = (i8 + 1) & 15
	Fn1998(m, Mg, wL)
	a = m.M
	goto ch
aA:
	goto ch
hD:
	wM = 0
	*(*int32)(unsafe.Add(a, _consts[103])) = i9 + 1
	ja = (i8 + i9) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(ja)+uint32(_consts[104]))) = wM
	*(*int32)(unsafe.Add(a, uint32(ja)+uint32(_consts[105]))) = N
	*(*float64)(unsafe.Add(a, uint32(ja)+uint32(_consts[106]))) = fK
	goto aA
d1:
	d2 = base.I32_trunc_sat_f64_s(fL)
	if d2 != 0 {
		goto hE
	}
	if P != 4 {
		goto aB
	}
hE:
	st = *(*int32)(unsafe.Add(a, _consts[40]))
	if P&-129 != 67 {
		goto hF
	}
	if uint32(d2) < uint32(st) {
		goto aB
	}
hF:
	if d2 < 1 {
		goto hG
	}
	if !(uint32(d2) < uint32(st)) {
	}
hG:
	wP = 0
	jb = *(*int32)(unsafe.Add(a, _consts[102]))
	jc = *(*int32)(unsafe.Add(a, _consts[103]))
	if jc != 16 {
		goto hH
	}
	Q = jb << 4
	wQ = 0
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[104]))) = wQ
	wR = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[105]))) = P
	Mh = *(*float64)(unsafe.Add(a, uint32(Q)+uint32(_consts[106])))
	*(*float64)(unsafe.Add(a, uint32(Q)+uint32(_consts[106]))) = fL
	*(*int32)(unsafe.Add(a, _consts[102])) = (jb + 1) & 15
	Fn1998(m, Mh, wR)
	a = m.M
	goto ci
aB:
	goto ci
hH:
	wS = 0
	*(*int32)(unsafe.Add(a, _consts[103])) = jc + 1
	jd = (jb + jc) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(jd)+uint32(_consts[104]))) = wS
	*(*int32)(unsafe.Add(a, uint32(jd)+uint32(_consts[105]))) = P
	*(*float64)(unsafe.Add(a, uint32(jd)+uint32(_consts[106]))) = fL
	goto aB
d2:
	d3 = base.I32_trunc_sat_f64_s(fM)
	if d3 != 0 {
		goto hI
	}
	if R != 4 {
		goto aC
	}
hI:
	su = *(*int32)(unsafe.Add(a, _consts[40]))
	if R&-129 != 67 {
		goto hJ
	}
	if uint32(d3) < uint32(su) {
		goto aC
	}
hJ:
	if d3 < 1 {
		goto hK
	}
	if !(uint32(d3) < uint32(su)) {
	}
hK:
	wV = 0
	je = *(*int32)(unsafe.Add(a, _consts[102]))
	jf = *(*int32)(unsafe.Add(a, _consts[103]))
	if jf != 16 {
		goto hL
	}
	S = je << 4
	wW = 0
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[104]))) = wW
	wX = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[105]))) = R
	Mi = *(*float64)(unsafe.Add(a, uint32(S)+uint32(_consts[106])))
	*(*float64)(unsafe.Add(a, uint32(S)+uint32(_consts[106]))) = fM
	*(*int32)(unsafe.Add(a, _consts[102])) = (je + 1) & 15
	Fn1998(m, Mi, wX)
	a = m.M
	goto cj
aC:
	goto cj
hL:
	wY = 0
	*(*int32)(unsafe.Add(a, _consts[103])) = jf + 1
	jg = (je + jf) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(jg)+uint32(_consts[104]))) = wY
	*(*int32)(unsafe.Add(a, uint32(jg)+uint32(_consts[105]))) = R
	*(*float64)(unsafe.Add(a, uint32(jg)+uint32(_consts[106]))) = fM
	goto aC
d3:
	d4 = base.I32_trunc_sat_f64_s(fN)
	if d4 != 0 {
		goto hM
	}
	if T != 4 {
		goto aD
	}
hM:
	sv = *(*int32)(unsafe.Add(a, _consts[40]))
	if T&-129 != 67 {
		goto hN
	}
	if uint32(d4) < uint32(sv) {
		goto aD
	}
hN:
	if d4 < 1 {
		goto hO
	}
	if !(uint32(d4) < uint32(sv)) {
	}
hO:
	w1 = 0
	jh = *(*int32)(unsafe.Add(a, _consts[102]))
	ji = *(*int32)(unsafe.Add(a, _consts[103]))
	if ji != 16 {
		goto hP
	}
	U = jh << 4
	w2 = 0
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[104]))) = w2
	w3 = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[105]))) = T
	Mj = *(*float64)(unsafe.Add(a, uint32(U)+uint32(_consts[106])))
	*(*float64)(unsafe.Add(a, uint32(U)+uint32(_consts[106]))) = fN
	*(*int32)(unsafe.Add(a, _consts[102])) = (jh + 1) & 15
	Fn1998(m, Mj, w3)
	a = m.M
	goto ck
aD:
	goto ck
hP:
	w4 = 0
	*(*int32)(unsafe.Add(a, _consts[103])) = ji + 1
	jj = (jh + ji) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(jj)+uint32(_consts[104]))) = w4
	*(*int32)(unsafe.Add(a, uint32(jj)+uint32(_consts[105]))) = T
	*(*float64)(unsafe.Add(a, uint32(jj)+uint32(_consts[106]))) = fN
	goto aD
d4:
	d5 = base.I32_trunc_sat_f64_s(fO)
	if d5 != 0 {
		goto hQ
	}
	if V != 4 {
		goto aE
	}
hQ:
	sw = *(*int32)(unsafe.Add(a, _consts[40]))
	if V&-129 != 67 {
		goto hR
	}
	if uint32(d5) < uint32(sw) {
		goto aE
	}
hR:
	if d5 < 1 {
		goto hS
	}
	if !(uint32(d5) < uint32(sw)) {
	}
hS:
	w7 = 0
	jk = *(*int32)(unsafe.Add(a, _consts[102]))
	jl = *(*int32)(unsafe.Add(a, _consts[103]))
	if jl != 16 {
		goto hT
	}
	W = jk << 4
	w8 = 0
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[104]))) = w8
	w9 = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[105]))) = V
	Mk = *(*float64)(unsafe.Add(a, uint32(W)+uint32(_consts[106])))
	*(*float64)(unsafe.Add(a, uint32(W)+uint32(_consts[106]))) = fO
	*(*int32)(unsafe.Add(a, _consts[102])) = (jk + 1) & 15
	Fn1998(m, Mk, w9)
	a = m.M
	goto cl
aE:
	goto cl
hT:
	xa = 0
	*(*int32)(unsafe.Add(a, _consts[103])) = jl + 1
	jm = (jk + jl) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(jm)+uint32(_consts[104]))) = xa
	*(*int32)(unsafe.Add(a, uint32(jm)+uint32(_consts[105]))) = V
	*(*float64)(unsafe.Add(a, uint32(jm)+uint32(_consts[106]))) = fO
	goto aE
d5:
	d6 = base.I32_trunc_sat_f64_s(fP)
	if d6 != 0 {
		goto hU
	}
	if X != 4 {
		goto aF
	}
hU:
	sx = *(*int32)(unsafe.Add(a, _consts[40]))
	if X&-129 != 67 {
		goto hV
	}
	if uint32(d6) < uint32(sx) {
		goto aF
	}
hV:
	if d6 < 1 {
		goto hW
	}
	if !(uint32(d6) < uint32(sx)) {
	}
hW:
	xd = 0
	jn = *(*int32)(unsafe.Add(a, _consts[102]))
	jo = *(*int32)(unsafe.Add(a, _consts[103]))
	if jo != 16 {
		goto hX
	}
	Y = jn << 4
	xe = 0
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[104]))) = xe
	xf = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[105]))) = X
	Ml = *(*float64)(unsafe.Add(a, uint32(Y)+uint32(_consts[106])))
	*(*float64)(unsafe.Add(a, uint32(Y)+uint32(_consts[106]))) = fP
	*(*int32)(unsafe.Add(a, _consts[102])) = (jn + 1) & 15
	Fn1998(m, Ml, xf)
	a = m.M
	goto cm
aF:
	goto cm
hX:
	xg = 0
	*(*int32)(unsafe.Add(a, _consts[103])) = jo + 1
	jp = (jn + jo) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(jp)+uint32(_consts[104]))) = xg
	*(*int32)(unsafe.Add(a, uint32(jp)+uint32(_consts[105]))) = X
	*(*float64)(unsafe.Add(a, uint32(jp)+uint32(_consts[106]))) = fP
	goto aF
d6:
	d7 = base.I32_trunc_sat_f64_s(fQ)
	if d7 != 0 {
		goto hY
	}
	if Z != 4 {
		goto aG
	}
hY:
	sy = *(*int32)(unsafe.Add(a, _consts[40]))
	if Z&-129 != 67 {
		goto hZ
	}
	if uint32(d7) < uint32(sy) {
		goto aG
	}
hZ:
	if d7 < 1 {
		goto h0
	}
	if !(uint32(d7) < uint32(sy)) {
	}
h0:
	xj = 0
	jq = *(*int32)(unsafe.Add(a, _consts[102]))
	jr = *(*int32)(unsafe.Add(a, _consts[103]))
	if jr != 16 {
		goto h1
	}
	aa = jq << 4
	xk = 0
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[104]))) = xk
	xl = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[105]))) = Z
	Mm = *(*float64)(unsafe.Add(a, uint32(aa)+uint32(_consts[106])))
	*(*float64)(unsafe.Add(a, uint32(aa)+uint32(_consts[106]))) = fQ
	*(*int32)(unsafe.Add(a, _consts[102])) = (jq + 1) & 15
	Fn1998(m, Mm, xl)
	a = m.M
	goto cn
aG:
	goto cn
h1:
	xm = 0
	*(*int32)(unsafe.Add(a, _consts[103])) = jr + 1
	js = (jq + jr) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(js)+uint32(_consts[104]))) = xm
	*(*int32)(unsafe.Add(a, uint32(js)+uint32(_consts[105]))) = Z
	*(*float64)(unsafe.Add(a, uint32(js)+uint32(_consts[106]))) = fQ
	goto aG
d7:
	d8 = base.I32_trunc_sat_f64_s(fR)
	if d8 != 0 {
		goto h2
	}
	if ab != 4 {
		goto aH
	}
h2:
	sz = *(*int32)(unsafe.Add(a, _consts[40]))
	if ab&-129 != 67 {
		goto h3
	}
	if uint32(d8) < uint32(sz) {
		goto aH
	}
h3:
	if d8 < 1 {
		goto h4
	}
	if !(uint32(d8) < uint32(sz)) {
	}
h4:
	xp = 0
	jt = *(*int32)(unsafe.Add(a, _consts[102]))
	ju = *(*int32)(unsafe.Add(a, _consts[103]))
	if ju != 16 {
		goto h5
	}
	ac = jt << 4
	xq = 0
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[104]))) = xq
	xr = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[105]))) = ab
	Mn = *(*float64)(unsafe.Add(a, uint32(ac)+uint32(_consts[106])))
	*(*float64)(unsafe.Add(a, uint32(ac)+uint32(_consts[106]))) = fR
	*(*int32)(unsafe.Add(a, _consts[102])) = (jt + 1) & 15
	Fn1998(m, Mn, xr)
	a = m.M
	goto co
aH:
	goto co
h5:
	xs = 0
	*(*int32)(unsafe.Add(a, _consts[103])) = ju + 1
	jv = (jt + ju) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(jv)+uint32(_consts[104]))) = xs
	*(*int32)(unsafe.Add(a, uint32(jv)+uint32(_consts[105]))) = ab
	*(*float64)(unsafe.Add(a, uint32(jv)+uint32(_consts[106]))) = fR
	goto aH
d8:
	d9 = base.I32_trunc_sat_f64_s(fS)
	if d9 != 0 {
		goto h6
	}
	if ad != 4 {
		goto aI
	}
h6:
	sA = *(*int32)(unsafe.Add(a, _consts[40]))
	if ad&-129 != 67 {
		goto h7
	}
	if uint32(d9) < uint32(sA) {
		goto aI
	}
h7:
	if d9 < 1 {
		goto h8
	}
	if !(uint32(d9) < uint32(sA)) {
	}
h8:
	xv = 0
	jw = *(*int32)(unsafe.Add(a, _consts[102]))
	jx = *(*int32)(unsafe.Add(a, _consts[103]))
	if jx != 16 {
		goto h9
	}
	ae = jw << 4
	xw = 0
	*(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[104]))) = xw
	xx = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[105]))) = ad
	Mo = *(*float64)(unsafe.Add(a, uint32(ae)+uint32(_consts[106])))
	*(*float64)(unsafe.Add(a, uint32(ae)+uint32(_consts[106]))) = fS
	*(*int32)(unsafe.Add(a, _consts[102])) = (jw + 1) & 15
	Fn1998(m, Mo, xx)
	a = m.M
	goto cp
aI:
	goto cp
h9:
	xy = 0
	*(*int32)(unsafe.Add(a, _consts[103])) = jx + 1
	jy = (jw + jx) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(jy)+uint32(_consts[104]))) = xy
	*(*int32)(unsafe.Add(a, uint32(jy)+uint32(_consts[105]))) = ad
	*(*float64)(unsafe.Add(a, uint32(jy)+uint32(_consts[106]))) = fS
	goto aI
d9:
	ea = base.I32_trunc_sat_f64_s(fT)
	if ea != 0 {
		goto ia
	}
	if af != 4 {
		goto aJ
	}
ia:
	sB = *(*int32)(unsafe.Add(a, _consts[40]))
	if af&-129 != 67 {
		goto ib
	}
	if uint32(ea) < uint32(sB) {
		goto aJ
	}
ib:
	if ea < 1 {
		goto ic
	}
	if !(uint32(ea) < uint32(sB)) {
	}
ic:
	xB = 0
	jz = *(*int32)(unsafe.Add(a, _consts[102]))
	jA = *(*int32)(unsafe.Add(a, _consts[103]))
	if jA != 16 {
		goto id
	}
	ag = jz << 4
	xC = 0
	*(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[104]))) = xC
	xD = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[105]))) = af
	Mp = *(*float64)(unsafe.Add(a, uint32(ag)+uint32(_consts[106])))
	*(*float64)(unsafe.Add(a, uint32(ag)+uint32(_consts[106]))) = fT
	*(*int32)(unsafe.Add(a, _consts[102])) = (jz + 1) & 15
	Fn1998(m, Mp, xD)
	a = m.M
	goto cq
aJ:
	goto cq
id:
	xE = 0
	*(*int32)(unsafe.Add(a, _consts[103])) = jA + 1
	jB = (jz + jA) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(jB)+uint32(_consts[104]))) = xE
	*(*int32)(unsafe.Add(a, uint32(jB)+uint32(_consts[105]))) = af
	*(*float64)(unsafe.Add(a, uint32(jB)+uint32(_consts[106]))) = fT
	goto aJ
ea:
	eb = base.I32_trunc_sat_f64_s(fU)
	if eb != 0 {
		goto ie
	}
	if ah != 4 {
		goto aK
	}
ie:
	sC = *(*int32)(unsafe.Add(a, _consts[40]))
	if ah&-129 != 67 {
		goto ig
	}
	if uint32(eb) < uint32(sC) {
		goto aK
	}
ig:
	if eb < 1 {
		goto ih
	}
	if !(uint32(eb) < uint32(sC)) {
	}
ih:
	xH = 0
	jC = *(*int32)(unsafe.Add(a, _consts[102]))
	jD = *(*int32)(unsafe.Add(a, _consts[103]))
	if jD != 16 {
		goto ii
	}
	ai = jC << 4
	xI = 0
	*(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[104]))) = xI
	xJ = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[105]))) = ah
	Mq = *(*float64)(unsafe.Add(a, uint32(ai)+uint32(_consts[106])))
	*(*float64)(unsafe.Add(a, uint32(ai)+uint32(_consts[106]))) = fU
	*(*int32)(unsafe.Add(a, _consts[102])) = (jC + 1) & 15
	Fn1998(m, Mq, xJ)
	a = m.M
	goto cr
aK:
	goto cr
ii:
	xK = 0
	*(*int32)(unsafe.Add(a, _consts[103])) = jD + 1
	jE = (jC + jD) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(jE)+uint32(_consts[104]))) = xK
	*(*int32)(unsafe.Add(a, uint32(jE)+uint32(_consts[105]))) = ah
	*(*float64)(unsafe.Add(a, uint32(jE)+uint32(_consts[106]))) = fU
	goto aK
eb:
	ec = base.I32_trunc_sat_f64_s(fV)
	if ec != 0 {
		goto ij
	}
	if aj != 4 {
		goto aL
	}
ij:
	sD = *(*int32)(unsafe.Add(a, _consts[40]))
	if aj&-129 != 67 {
		goto ik
	}
	if uint32(ec) < uint32(sD) {
		goto aL
	}
ik:
	if ec < 1 {
		goto il
	}
	if !(uint32(ec) < uint32(sD)) {
	}
il:
	xN = 0
	jF = *(*int32)(unsafe.Add(a, _consts[102]))
	jG = *(*int32)(unsafe.Add(a, _consts[103]))
	if jG != 16 {
		goto im
	}
	ak = jF << 4
	xO = 0
	*(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[104]))) = xO
	xP = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[105]))) = aj
	Mr = *(*float64)(unsafe.Add(a, uint32(ak)+uint32(_consts[106])))
	*(*float64)(unsafe.Add(a, uint32(ak)+uint32(_consts[106]))) = fV
	*(*int32)(unsafe.Add(a, _consts[102])) = (jF + 1) & 15
	Fn1998(m, Mr, xP)
	a = m.M
	goto cs
aL:
	goto cs
im:
	xQ = 0
	*(*int32)(unsafe.Add(a, _consts[103])) = jG + 1
	jH = (jF + jG) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(jH)+uint32(_consts[104]))) = xQ
	*(*int32)(unsafe.Add(a, uint32(jH)+uint32(_consts[105]))) = aj
	*(*float64)(unsafe.Add(a, uint32(jH)+uint32(_consts[106]))) = fV
	goto aL
ec:
	ed = base.I32_trunc_sat_f64_s(fW)
	if ed != 0 {
		goto in
	}
	if al != 4 {
		goto aM
	}
in:
	sE = *(*int32)(unsafe.Add(a, _consts[40]))
	if al&-129 != 67 {
		goto io
	}
	if uint32(ed) < uint32(sE) {
		goto aM
	}
io:
	if ed < 1 {
		goto ip
	}
	if !(uint32(ed) < uint32(sE)) {
	}
ip:
	xT = 0
	jI = *(*int32)(unsafe.Add(a, _consts[102]))
	jJ = *(*int32)(unsafe.Add(a, _consts[103]))
	if jJ != 16 {
		goto iq
	}
	am = jI << 4
	xU = 0
	*(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[104]))) = xU
	xV = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[105]))) = al
	Ms = *(*float64)(unsafe.Add(a, uint32(am)+uint32(_consts[106])))
	*(*float64)(unsafe.Add(a, uint32(am)+uint32(_consts[106]))) = fW
	*(*int32)(unsafe.Add(a, _consts[102])) = (jI + 1) & 15
	Fn1998(m, Ms, xV)
	a = m.M
	goto ct
aM:
	goto ct
iq:
	xW = 0
	*(*int32)(unsafe.Add(a, _consts[103])) = jJ + 1
	jK = (jI + jJ) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(jK)+uint32(_consts[104]))) = xW
	*(*int32)(unsafe.Add(a, uint32(jK)+uint32(_consts[105]))) = al
	*(*float64)(unsafe.Add(a, uint32(jK)+uint32(_consts[106]))) = fW
	goto aM
ed:
	ee = base.I32_trunc_sat_f64_s(fX)
	if ee != 0 {
		goto ir
	}
	if an != 4 {
		goto aN
	}
ir:
	sF = *(*int32)(unsafe.Add(a, _consts[40]))
	if an&-129 != 67 {
		goto is
	}
	if uint32(ee) < uint32(sF) {
		goto aN
	}
is:
	if ee < 1 {
		goto it
	}
	if !(uint32(ee) < uint32(sF)) {
	}
it:
	xZ = 0
	jL = *(*int32)(unsafe.Add(a, _consts[102]))
	jM = *(*int32)(unsafe.Add(a, _consts[103]))
	if jM != 16 {
		goto iu
	}
	ao = jL << 4
	x0 = 0
	*(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[104]))) = x0
	x1 = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[105]))) = an
	Mt = *(*float64)(unsafe.Add(a, uint32(ao)+uint32(_consts[106])))
	*(*float64)(unsafe.Add(a, uint32(ao)+uint32(_consts[106]))) = fX
	*(*int32)(unsafe.Add(a, _consts[102])) = (jL + 1) & 15
	Fn1998(m, Mt, x1)
	a = m.M
	goto cu
aN:
	goto cu
iu:
	x2 = 0
	*(*int32)(unsafe.Add(a, _consts[103])) = jM + 1
	jN = (jL + jM) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(jN)+uint32(_consts[104]))) = x2
	*(*int32)(unsafe.Add(a, uint32(jN)+uint32(_consts[105]))) = an
	*(*float64)(unsafe.Add(a, uint32(jN)+uint32(_consts[106]))) = fX
	goto aN
ee:
	ef = base.I32_trunc_sat_f64_s(fY)
	if ef != 0 {
		goto iv
	}
	if ap != 4 {
		goto aO
	}
iv:
	sG = *(*int32)(unsafe.Add(a, _consts[40]))
	if ap&-129 != 67 {
		goto iw
	}
	if uint32(ef) < uint32(sG) {
		goto aO
	}
iw:
	if ef < 1 {
		goto ix
	}
	if !(uint32(ef) < uint32(sG)) {
	}
ix:
	x5 = 0
	jO = *(*int32)(unsafe.Add(a, _consts[102]))
	jP = *(*int32)(unsafe.Add(a, _consts[103]))
	if jP != 16 {
		goto iy
	}
	aq = jO << 4
	x6 = 0
	*(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[104]))) = x6
	x7 = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[105]))) = ap
	Mu = *(*float64)(unsafe.Add(a, uint32(aq)+uint32(_consts[106])))
	*(*float64)(unsafe.Add(a, uint32(aq)+uint32(_consts[106]))) = fY
	*(*int32)(unsafe.Add(a, _consts[102])) = (jO + 1) & 15
	Fn1998(m, Mu, x7)
	a = m.M
	goto cv
aO:
	goto cv
iy:
	x8 = 0
	*(*int32)(unsafe.Add(a, _consts[103])) = jP + 1
	jQ = (jO + jP) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(jQ)+uint32(_consts[104]))) = x8
	*(*int32)(unsafe.Add(a, uint32(jQ)+uint32(_consts[105]))) = ap
	*(*float64)(unsafe.Add(a, uint32(jQ)+uint32(_consts[106]))) = fY
	goto aO
ef:
	eg = base.I32_trunc_sat_f64_s(fZ)
	if eg != 0 {
		goto iz
	}
	if ar != 4 {
		goto aP
	}
iz:
	sH = *(*int32)(unsafe.Add(a, _consts[40]))
	if ar&-129 != 67 {
		goto iA
	}
	if uint32(eg) < uint32(sH) {
		goto aP
	}
iA:
	if eg < 1 {
		goto iB
	}
	if !(uint32(eg) < uint32(sH)) {
	}
iB:
	yb = 0
	jR = *(*int32)(unsafe.Add(a, _consts[102]))
	jS = *(*int32)(unsafe.Add(a, _consts[103]))
	if jS != 16 {
		goto iC
	}
	as = jR << 4
	yc = 0
	*(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[104]))) = yc
	yd = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[105]))) = ar
	Mv = *(*float64)(unsafe.Add(a, uint32(as)+uint32(_consts[106])))
	*(*float64)(unsafe.Add(a, uint32(as)+uint32(_consts[106]))) = fZ
	*(*int32)(unsafe.Add(a, _consts[102])) = (jR + 1) & 15
	Fn1998(m, Mv, yd)
	a = m.M
	goto cw
aP:
	goto cw
iC:
	ye = 0
	*(*int32)(unsafe.Add(a, _consts[103])) = jS + 1
	jT = (jR + jS) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(jT)+uint32(_consts[104]))) = ye
	*(*int32)(unsafe.Add(a, uint32(jT)+uint32(_consts[105]))) = ar
	*(*float64)(unsafe.Add(a, uint32(jT)+uint32(_consts[106]))) = fZ
	goto aP
eg:
	eh = base.I32_trunc_sat_f64_s(f0)
	if eh != 0 {
		goto iD
	}
	if at != 4 {
		goto aQ
	}
iD:
	sI = *(*int32)(unsafe.Add(a, _consts[40]))
	if at&-129 != 67 {
		goto iE
	}
	if uint32(eh) < uint32(sI) {
		goto aQ
	}
iE:
	if eh < 1 {
		goto iF
	}
	if !(uint32(eh) < uint32(sI)) {
	}
iF:
	yh = 0
	jU = *(*int32)(unsafe.Add(a, _consts[102]))
	jV = *(*int32)(unsafe.Add(a, _consts[103]))
	if jV != 16 {
		goto iG
	}
	au = jU << 4
	yi = 0
	*(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[104]))) = yi
	yj = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[105]))) = at
	Mw = *(*float64)(unsafe.Add(a, uint32(au)+uint32(_consts[106])))
	*(*float64)(unsafe.Add(a, uint32(au)+uint32(_consts[106]))) = f0
	*(*int32)(unsafe.Add(a, _consts[102])) = (jU + 1) & 15
	Fn1998(m, Mw, yj)
	a = m.M
	goto cx
aQ:
	goto cx
iG:
	yk = 0
	*(*int32)(unsafe.Add(a, _consts[103])) = jV + 1
	jW = (jU + jV) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(jW)+uint32(_consts[104]))) = yk
	*(*int32)(unsafe.Add(a, uint32(jW)+uint32(_consts[105]))) = at
	*(*float64)(unsafe.Add(a, uint32(jW)+uint32(_consts[106]))) = f0
	goto aQ
eh:
	ei = base.I32_trunc_sat_f64_s(f1)
	if ei != 0 {
		goto iH
	}
	if av != 4 {
		goto aR
	}
iH:
	sJ = *(*int32)(unsafe.Add(a, _consts[40]))
	if av&-129 != 67 {
		goto iI
	}
	if uint32(ei) < uint32(sJ) {
		goto aR
	}
iI:
	if ei < 1 {
		goto iJ
	}
	if !(uint32(ei) < uint32(sJ)) {
	}
iJ:
	yn = 0
	jX = *(*int32)(unsafe.Add(a, _consts[102]))
	jY = *(*int32)(unsafe.Add(a, _consts[103]))
	if jY != 16 {
		goto iK
	}
	aw = jX << 4
	yo = 0
	*(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[104]))) = yo
	yp = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[105]))) = av
	Mx = *(*float64)(unsafe.Add(a, uint32(aw)+uint32(_consts[106])))
	*(*float64)(unsafe.Add(a, uint32(aw)+uint32(_consts[106]))) = f1
	*(*int32)(unsafe.Add(a, _consts[102])) = (jX + 1) & 15
	Fn1998(m, Mx, yp)
	a = m.M
	goto cy
aR:
	goto cy
iK:
	yq = 0
	*(*int32)(unsafe.Add(a, _consts[103])) = jY + 1
	jZ = (jX + jY) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(jZ)+uint32(_consts[104]))) = yq
	*(*int32)(unsafe.Add(a, uint32(jZ)+uint32(_consts[105]))) = av
	*(*float64)(unsafe.Add(a, uint32(jZ)+uint32(_consts[106]))) = f1
	goto aR
ei:
	ej = base.I32_trunc_sat_f64_s(f2)
	if ej != 0 {
		goto iL
	}
	if ax != 4 {
		goto aS
	}
iL:
	sK = *(*int32)(unsafe.Add(a, _consts[40]))
	if ax&-129 != 67 {
		goto iM
	}
	if uint32(ej) < uint32(sK) {
		goto aS
	}
iM:
	if ej < 1 {
		goto iN
	}
	if !(uint32(ej) < uint32(sK)) {
	}
iN:
	yt = 0
	j0 = *(*int32)(unsafe.Add(a, _consts[102]))
	j1 = *(*int32)(unsafe.Add(a, _consts[103]))
	if j1 != 16 {
		goto iO
	}
	ay = j0 << 4
	yu = 0
	*(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[104]))) = yu
	yv = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[105]))) = ax
	My = *(*float64)(unsafe.Add(a, uint32(ay)+uint32(_consts[106])))
	*(*float64)(unsafe.Add(a, uint32(ay)+uint32(_consts[106]))) = f2
	*(*int32)(unsafe.Add(a, _consts[102])) = (j0 + 1) & 15
	Fn1998(m, My, yv)
	a = m.M
	goto cz
aS:
	goto cz
iO:
	yw = 0
	*(*int32)(unsafe.Add(a, _consts[103])) = j1 + 1
	j2 = (j0 + j1) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(j2)+uint32(_consts[104]))) = yw
	*(*int32)(unsafe.Add(a, uint32(j2)+uint32(_consts[105]))) = ax
	*(*float64)(unsafe.Add(a, uint32(j2)+uint32(_consts[106]))) = f2
	goto aS
ej:
	ek = base.I32_trunc_sat_f64_s(f3)
	if ek != 0 {
		goto iP
	}
	if az != 4 {
		goto aT
	}
iP:
	sL = *(*int32)(unsafe.Add(a, _consts[40]))
	if az&-129 != 67 {
		goto iQ
	}
	if uint32(ek) < uint32(sL) {
		goto aT
	}
iQ:
	if ek < 1 {
		goto iR
	}
	if !(uint32(ek) < uint32(sL)) {
	}
iR:
	yz = 0
	j3 = *(*int32)(unsafe.Add(a, _consts[102]))
	j4 = *(*int32)(unsafe.Add(a, _consts[103]))
	if j4 != 16 {
		goto iS
	}
	aA = j3 << 4
	yA = 0
	*(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[104]))) = yA
	yB = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[105]))) = az
	Mz = *(*float64)(unsafe.Add(a, uint32(aA)+uint32(_consts[106])))
	*(*float64)(unsafe.Add(a, uint32(aA)+uint32(_consts[106]))) = f3
	*(*int32)(unsafe.Add(a, _consts[102])) = (j3 + 1) & 15
	Fn1998(m, Mz, yB)
	a = m.M
	goto cA
aT:
	goto cA
iS:
	yC = 0
	*(*int32)(unsafe.Add(a, _consts[103])) = j4 + 1
	j5 = (j3 + j4) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(j5)+uint32(_consts[104]))) = yC
	*(*int32)(unsafe.Add(a, uint32(j5)+uint32(_consts[105]))) = az
	*(*float64)(unsafe.Add(a, uint32(j5)+uint32(_consts[106]))) = f3
	goto aT
ek:
	el = base.I32_trunc_sat_f64_s(f4)
	if el != 0 {
		goto iT
	}
	if aB != 4 {
		goto aU
	}
iT:
	sM = *(*int32)(unsafe.Add(a, _consts[40]))
	if aB&-129 != 67 {
		goto iU
	}
	if uint32(el) < uint32(sM) {
		goto aU
	}
iU:
	if el < 1 {
		goto iV
	}
	if !(uint32(el) < uint32(sM)) {
	}
iV:
	yF = 0
	j6 = *(*int32)(unsafe.Add(a, _consts[102]))
	j7 = *(*int32)(unsafe.Add(a, _consts[103]))
	if j7 != 16 {
		goto iW
	}
	aC = j6 << 4
	yG = 0
	*(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[104]))) = yG
	yH = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[105]))) = aB
	MA = *(*float64)(unsafe.Add(a, uint32(aC)+uint32(_consts[106])))
	*(*float64)(unsafe.Add(a, uint32(aC)+uint32(_consts[106]))) = f4
	*(*int32)(unsafe.Add(a, _consts[102])) = (j6 + 1) & 15
	Fn1998(m, MA, yH)
	a = m.M
	goto cB
aU:
	goto cB
iW:
	yI = 0
	*(*int32)(unsafe.Add(a, _consts[103])) = j7 + 1
	j8 = (j6 + j7) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(j8)+uint32(_consts[104]))) = yI
	*(*int32)(unsafe.Add(a, uint32(j8)+uint32(_consts[105]))) = aB
	*(*float64)(unsafe.Add(a, uint32(j8)+uint32(_consts[106]))) = f4
	goto aU
el:
	em = base.I32_trunc_sat_f64_s(f5)
	if em != 0 {
		goto iX
	}
	if aD != 4 {
		goto aV
	}
iX:
	sN = *(*int32)(unsafe.Add(a, _consts[40]))
	if aD&-129 != 67 {
		goto iY
	}
	if uint32(em) < uint32(sN) {
		goto aV
	}
iY:
	if em < 1 {
		goto iZ
	}
	if !(uint32(em) < uint32(sN)) {
	}
iZ:
	yL = 0
	j9 = *(*int32)(unsafe.Add(a, _consts[102]))
	ka = *(*int32)(unsafe.Add(a, _consts[103]))
	if ka != 16 {
		goto i0
	}
	aE = j9 << 4
	yM = 0
	*(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[104]))) = yM
	yN = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[105]))) = aD
	MB = *(*float64)(unsafe.Add(a, uint32(aE)+uint32(_consts[106])))
	*(*float64)(unsafe.Add(a, uint32(aE)+uint32(_consts[106]))) = f5
	*(*int32)(unsafe.Add(a, _consts[102])) = (j9 + 1) & 15
	Fn1998(m, MB, yN)
	a = m.M
	goto cC
aV:
	goto cC
i0:
	yO = 0
	*(*int32)(unsafe.Add(a, _consts[103])) = ka + 1
	kb = (j9 + ka) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(kb)+uint32(_consts[104]))) = yO
	*(*int32)(unsafe.Add(a, uint32(kb)+uint32(_consts[105]))) = aD
	*(*float64)(unsafe.Add(a, uint32(kb)+uint32(_consts[106]))) = f5
	goto aV
em:
	en = base.I32_trunc_sat_f64_s(f6)
	if en != 0 {
		goto i1
	}
	if aF != 4 {
		goto aW
	}
i1:
	sO = *(*int32)(unsafe.Add(a, _consts[40]))
	if aF&-129 != 67 {
		goto i2
	}
	if uint32(en) < uint32(sO) {
		goto aW
	}
i2:
	if en < 1 {
		goto i3
	}
	if !(uint32(en) < uint32(sO)) {
	}
i3:
	yR = 0
	kc = *(*int32)(unsafe.Add(a, _consts[102]))
	kd = *(*int32)(unsafe.Add(a, _consts[103]))
	if kd != 16 {
		goto i4
	}
	aG = kc << 4
	yS = 0
	*(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[104]))) = yS
	yT = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[105]))) = aF
	MC = *(*float64)(unsafe.Add(a, uint32(aG)+uint32(_consts[106])))
	*(*float64)(unsafe.Add(a, uint32(aG)+uint32(_consts[106]))) = f6
	*(*int32)(unsafe.Add(a, _consts[102])) = (kc + 1) & 15
	Fn1998(m, MC, yT)
	a = m.M
	goto cD
aW:
	goto cD
i4:
	yU = 0
	*(*int32)(unsafe.Add(a, _consts[103])) = kd + 1
	ke = (kc + kd) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(ke)+uint32(_consts[104]))) = yU
	*(*int32)(unsafe.Add(a, uint32(ke)+uint32(_consts[105]))) = aF
	*(*float64)(unsafe.Add(a, uint32(ke)+uint32(_consts[106]))) = f6
	goto aW
en:
	kg = base.I32_trunc_sat_f64_s(f7)
	if kg != 0 {
		goto i5
	}
i6:
	goto c
i5:
	yX = *(*int32)(unsafe.Add(a, _consts[40]))
	if kg < 1 {
		goto i7
	}
	if !(uint32(kg) < uint32(yX)) {
	}
i7:
	yY = 0
	kh = *(*int32)(unsafe.Add(a, _consts[102]))
	ki = *(*int32)(unsafe.Add(a, _consts[103]))
	if ki == 16 {
		aH = kh << 4
		yZ = 0
		*(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[104]))) = yZ
		y0 = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[105])))
		*(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[105]))) = kf
		MD = *(*float64)(unsafe.Add(a, uint32(aH)+uint32(_consts[106])))
		*(*float64)(unsafe.Add(a, uint32(aH)+uint32(_consts[106]))) = f7
		*(*int32)(unsafe.Add(a, _consts[102])) = (kh + 1) & 15
		Fn1998(m, MD, y0)
		a = m.M
		goto c
	}
	y1 = 0
	*(*int32)(unsafe.Add(a, _consts[103])) = ki + 1
	kj = (kh + ki) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(kj)+uint32(_consts[104]))) = y1
	*(*int32)(unsafe.Add(a, uint32(kj)+uint32(_consts[105]))) = kf
	*(*float64)(unsafe.Add(a, uint32(kj)+uint32(_consts[106]))) = f7
	goto i6
eo:
	eo = base.I32_trunc_sat_f64_s(f8)
	if eo != 0 {
		goto i8
	}
	if aI != 4 {
		goto aX
	}
i8:
	sQ = *(*int32)(unsafe.Add(a, _consts[40]))
	if aI&-129 != 67 {
		goto i9
	}
	if uint32(eo) < uint32(sQ) {
		goto aX
	}
i9:
	if eo < 1 {
		goto ja
	}
	if !(uint32(eo) < uint32(sQ)) {
	}
ja:
	y4 = 0
	kk = *(*int32)(unsafe.Add(a, _consts[102]))
	kl = *(*int32)(unsafe.Add(a, _consts[103]))
	if kl != 16 {
		goto jb
	}
	aJ = kk << 4
	y5 = 0
	*(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[104]))) = y5
	y6 = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[105]))) = aI
	ME = *(*float64)(unsafe.Add(a, uint32(aJ)+uint32(_consts[106])))
	*(*float64)(unsafe.Add(a, uint32(aJ)+uint32(_consts[106]))) = f8
	*(*int32)(unsafe.Add(a, _consts[102])) = (kk + 1) & 15
	Fn1998(m, ME, y6)
	a = m.M
	goto cE
aX:
	goto cE
jb:
	y7 = 0
	*(*int32)(unsafe.Add(a, _consts[103])) = kl + 1
	km = (kk + kl) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(km)+uint32(_consts[104]))) = y7
	*(*int32)(unsafe.Add(a, uint32(km)+uint32(_consts[105]))) = aI
	*(*float64)(unsafe.Add(a, uint32(km)+uint32(_consts[106]))) = f8
	goto aX
ep:
	ko = base.I32_trunc_sat_f64_s(f9)
	if ko != 0 {
		goto jc
	}
jd:
	goto d
jc:
	za = *(*int32)(unsafe.Add(a, _consts[40]))
	if ko < 1 {
		goto je
	}
	if !(uint32(ko) < uint32(za)) {
	}
je:
	zb = 0
	kp = *(*int32)(unsafe.Add(a, _consts[102]))
	kq = *(*int32)(unsafe.Add(a, _consts[103]))
	if kq == 16 {
		aK = kp << 4
		zc = 0
		*(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[104]))) = zc
		zd = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[105])))
		*(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[105]))) = kn
		MF = *(*float64)(unsafe.Add(a, uint32(aK)+uint32(_consts[106])))
		*(*float64)(unsafe.Add(a, uint32(aK)+uint32(_consts[106]))) = f9
		*(*int32)(unsafe.Add(a, _consts[102])) = (kp + 1) & 15
		Fn1998(m, MF, zd)
		a = m.M
		goto d
	}
	ze = 0
	*(*int32)(unsafe.Add(a, _consts[103])) = kq + 1
	kr = (kp + kq) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(kr)+uint32(_consts[104]))) = ze
	*(*int32)(unsafe.Add(a, uint32(kr)+uint32(_consts[105]))) = kn
	*(*float64)(unsafe.Add(a, uint32(kr)+uint32(_consts[106]))) = f9
	goto jd
eq:
	ep = base.I32_trunc_sat_f64_s(ga)
	if ep != 0 {
		goto jf
	}
	if aL != 4 {
		goto aY
	}
jf:
	sS = *(*int32)(unsafe.Add(a, _consts[40]))
	if aL&-129 != 67 {
		goto jg
	}
	if uint32(ep) < uint32(sS) {
		goto aY
	}
jg:
	if ep < 1 {
		goto jh
	}
	if !(uint32(ep) < uint32(sS)) {
	}
jh:
	zh = 0
	ks = *(*int32)(unsafe.Add(a, _consts[102]))
	kt = *(*int32)(unsafe.Add(a, _consts[103]))
	if kt != 16 {
		goto ji
	}
	aM = ks << 4
	zi = 0
	*(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[104]))) = zi
	zj = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[105]))) = aL
	MG = *(*float64)(unsafe.Add(a, uint32(aM)+uint32(_consts[106])))
	*(*float64)(unsafe.Add(a, uint32(aM)+uint32(_consts[106]))) = ga
	*(*int32)(unsafe.Add(a, _consts[102])) = (ks + 1) & 15
	Fn1998(m, MG, zj)
	a = m.M
	goto cF
aY:
	goto cF
ji:
	zk = 0
	*(*int32)(unsafe.Add(a, _consts[103])) = kt + 1
	ku = (ks + kt) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(ku)+uint32(_consts[104]))) = zk
	*(*int32)(unsafe.Add(a, uint32(ku)+uint32(_consts[105]))) = aL
	*(*float64)(unsafe.Add(a, uint32(ku)+uint32(_consts[106]))) = ga
	goto aY
er:
	eq = base.I32_trunc_sat_f64_s(gb)
	if eq != 0 {
		goto jj
	}
	if aN != 4 {
		goto aZ
	}
jj:
	sT = *(*int32)(unsafe.Add(a, _consts[40]))
	if aN&-129 != 67 {
		goto jk
	}
	if uint32(eq) < uint32(sT) {
		goto aZ
	}
jk:
	if eq < 1 {
		goto jl
	}
	if !(uint32(eq) < uint32(sT)) {
	}
jl:
	zn = 0
	kv = *(*int32)(unsafe.Add(a, _consts[102]))
	kw = *(*int32)(unsafe.Add(a, _consts[103]))
	if kw != 16 {
		goto jm
	}
	aO = kv << 4
	zo = 0
	*(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[104]))) = zo
	zp = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[105]))) = aN
	MH = *(*float64)(unsafe.Add(a, uint32(aO)+uint32(_consts[106])))
	*(*float64)(unsafe.Add(a, uint32(aO)+uint32(_consts[106]))) = gb
	*(*int32)(unsafe.Add(a, _consts[102])) = (kv + 1) & 15
	Fn1998(m, MH, zp)
	a = m.M
	goto cG
aZ:
	goto cG
jm:
	zq = 0
	*(*int32)(unsafe.Add(a, _consts[103])) = kw + 1
	kx = (kv + kw) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(kx)+uint32(_consts[104]))) = zq
	*(*int32)(unsafe.Add(a, uint32(kx)+uint32(_consts[105]))) = aN
	*(*float64)(unsafe.Add(a, uint32(kx)+uint32(_consts[106]))) = gb
	goto aZ
es:
	er = base.I32_trunc_sat_f64_s(gc)
	if er != 0 {
		goto jn
	}
	if aP != 4 {
		goto a0
	}
jn:
	sU = *(*int32)(unsafe.Add(a, _consts[40]))
	if aP&-129 != 67 {
		goto jo
	}
	if uint32(er) < uint32(sU) {
		goto a0
	}
jo:
	if er < 1 {
		goto jp
	}
	if !(uint32(er) < uint32(sU)) {
	}
jp:
	zt = 0
	ky = *(*int32)(unsafe.Add(a, _consts[102]))
	kz = *(*int32)(unsafe.Add(a, _consts[103]))
	if kz != 16 {
		goto jq
	}
	aQ = ky << 4
	zu = 0
	*(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[104]))) = zu
	zv = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[105]))) = aP
	MI = *(*float64)(unsafe.Add(a, uint32(aQ)+uint32(_consts[106])))
	*(*float64)(unsafe.Add(a, uint32(aQ)+uint32(_consts[106]))) = gc
	*(*int32)(unsafe.Add(a, _consts[102])) = (ky + 1) & 15
	Fn1998(m, MI, zv)
	a = m.M
	goto cH
a0:
	goto cH
jq:
	zw = 0
	*(*int32)(unsafe.Add(a, _consts[103])) = kz + 1
	kA = (ky + kz) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(kA)+uint32(_consts[104]))) = zw
	*(*int32)(unsafe.Add(a, uint32(kA)+uint32(_consts[105]))) = aP
	*(*float64)(unsafe.Add(a, uint32(kA)+uint32(_consts[106]))) = gc
	goto a0
et:
	es = base.I32_trunc_sat_f64_s(gd)
	if es != 0 {
		goto jr
	}
	if aR != 4 {
		goto a1
	}
jr:
	sV = *(*int32)(unsafe.Add(a, _consts[40]))
	if aR&-129 != 67 {
		goto js
	}
	if uint32(es) < uint32(sV) {
		goto a1
	}
js:
	if es < 1 {
		goto jt
	}
	if !(uint32(es) < uint32(sV)) {
	}
jt:
	zz = 0
	kB = *(*int32)(unsafe.Add(a, _consts[102]))
	kC = *(*int32)(unsafe.Add(a, _consts[103]))
	if kC != 16 {
		goto ju
	}
	aS = kB << 4
	zA = 0
	*(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[104]))) = zA
	zB = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[105]))) = aR
	MJ = *(*float64)(unsafe.Add(a, uint32(aS)+uint32(_consts[106])))
	*(*float64)(unsafe.Add(a, uint32(aS)+uint32(_consts[106]))) = gd
	*(*int32)(unsafe.Add(a, _consts[102])) = (kB + 1) & 15
	Fn1998(m, MJ, zB)
	a = m.M
	goto cI
a1:
	goto cI
ju:
	zC = 0
	*(*int32)(unsafe.Add(a, _consts[103])) = kC + 1
	kD = (kB + kC) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(kD)+uint32(_consts[104]))) = zC
	*(*int32)(unsafe.Add(a, uint32(kD)+uint32(_consts[105]))) = aR
	*(*float64)(unsafe.Add(a, uint32(kD)+uint32(_consts[106]))) = gd
	goto a1
eu:
	et = base.I32_trunc_sat_f64_s(ge)
	if et != 0 {
		goto jv
	}
	if aT != 4 {
		goto a2
	}
jv:
	sW = *(*int32)(unsafe.Add(a, _consts[40]))
	if aT&-129 != 67 {
		goto jw
	}
	if uint32(et) < uint32(sW) {
		goto a2
	}
jw:
	if et < 1 {
		goto jx
	}
	if !(uint32(et) < uint32(sW)) {
	}
jx:
	zF = 0
	kE = *(*int32)(unsafe.Add(a, _consts[102]))
	kF = *(*int32)(unsafe.Add(a, _consts[103]))
	if kF != 16 {
		goto jy
	}
	aU = kE << 4
	zG = 0
	*(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[104]))) = zG
	zH = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[105]))) = aT
	MK = *(*float64)(unsafe.Add(a, uint32(aU)+uint32(_consts[106])))
	*(*float64)(unsafe.Add(a, uint32(aU)+uint32(_consts[106]))) = ge
	*(*int32)(unsafe.Add(a, _consts[102])) = (kE + 1) & 15
	Fn1998(m, MK, zH)
	a = m.M
	goto cJ
a2:
	goto cJ
jy:
	zI = 0
	*(*int32)(unsafe.Add(a, _consts[103])) = kF + 1
	kG = (kE + kF) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(kG)+uint32(_consts[104]))) = zI
	*(*int32)(unsafe.Add(a, uint32(kG)+uint32(_consts[105]))) = aT
	*(*float64)(unsafe.Add(a, uint32(kG)+uint32(_consts[106]))) = ge
	goto a2
ev:
	eu = base.I32_trunc_sat_f64_s(gf)
	if eu != 0 {
		goto jz
	}
	if aV != 4 {
		goto a3
	}
jz:
	sX = *(*int32)(unsafe.Add(a, _consts[40]))
	if aV&-129 != 67 {
		goto jA
	}
	if uint32(eu) < uint32(sX) {
		goto a3
	}
jA:
	if eu < 1 {
		goto jB
	}
	if !(uint32(eu) < uint32(sX)) {
	}
jB:
	zL = 0
	kH = *(*int32)(unsafe.Add(a, _consts[102]))
	kI = *(*int32)(unsafe.Add(a, _consts[103]))
	if kI != 16 {
		goto jC
	}
	aW = kH << 4
	zM = 0
	*(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[104]))) = zM
	zN = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[105]))) = aV
	ML = *(*float64)(unsafe.Add(a, uint32(aW)+uint32(_consts[106])))
	*(*float64)(unsafe.Add(a, uint32(aW)+uint32(_consts[106]))) = gf
	*(*int32)(unsafe.Add(a, _consts[102])) = (kH + 1) & 15
	Fn1998(m, ML, zN)
	a = m.M
	goto cK
a3:
	goto cK
jC:
	zO = 0
	*(*int32)(unsafe.Add(a, _consts[103])) = kI + 1
	kJ = (kH + kI) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(kJ)+uint32(_consts[104]))) = zO
	*(*int32)(unsafe.Add(a, uint32(kJ)+uint32(_consts[105]))) = aV
	*(*float64)(unsafe.Add(a, uint32(kJ)+uint32(_consts[106]))) = gf
	goto a3
ew:
	ev = base.I32_trunc_sat_f64_s(gg)
	if ev != 0 {
		goto jD
	}
	if aX != 4 {
		goto a4
	}
jD:
	sY = *(*int32)(unsafe.Add(a, _consts[40]))
	if aX&-129 != 67 {
		goto jE
	}
	if uint32(ev) < uint32(sY) {
		goto a4
	}
jE:
	if ev < 1 {
		goto jF
	}
	if !(uint32(ev) < uint32(sY)) {
	}
jF:
	zR = 0
	kK = *(*int32)(unsafe.Add(a, _consts[102]))
	kL = *(*int32)(unsafe.Add(a, _consts[103]))
	if kL != 16 {
		goto jG
	}
	aY = kK << 4
	zS = 0
	*(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[104]))) = zS
	zT = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[105]))) = aX
	MM = *(*float64)(unsafe.Add(a, uint32(aY)+uint32(_consts[106])))
	*(*float64)(unsafe.Add(a, uint32(aY)+uint32(_consts[106]))) = gg
	*(*int32)(unsafe.Add(a, _consts[102])) = (kK + 1) & 15
	Fn1998(m, MM, zT)
	a = m.M
	goto cL
a4:
	goto cL
jG:
	zU = 0
	*(*int32)(unsafe.Add(a, _consts[103])) = kL + 1
	kM = (kK + kL) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(kM)+uint32(_consts[104]))) = zU
	*(*int32)(unsafe.Add(a, uint32(kM)+uint32(_consts[105]))) = aX
	*(*float64)(unsafe.Add(a, uint32(kM)+uint32(_consts[106]))) = gg
	goto a4
ex:
	ew = base.I32_trunc_sat_f64_s(gh)
	if ew != 0 {
		goto jH
	}
	if aZ != 4 {
		goto a5
	}
jH:
	sZ = *(*int32)(unsafe.Add(a, _consts[40]))
	if aZ&-129 != 67 {
		goto jI
	}
	if uint32(ew) < uint32(sZ) {
		goto a5
	}
jI:
	if ew < 1 {
		goto jJ
	}
	if !(uint32(ew) < uint32(sZ)) {
	}
jJ:
	zX = 0
	kN = *(*int32)(unsafe.Add(a, _consts[102]))
	kO = *(*int32)(unsafe.Add(a, _consts[103]))
	if kO != 16 {
		goto jK
	}
	a0 = kN << 4
	zY = 0
	*(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[104]))) = zY
	zZ = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[105]))) = aZ
	MN = *(*float64)(unsafe.Add(a, uint32(a0)+uint32(_consts[106])))
	*(*float64)(unsafe.Add(a, uint32(a0)+uint32(_consts[106]))) = gh
	*(*int32)(unsafe.Add(a, _consts[102])) = (kN + 1) & 15
	Fn1998(m, MN, zZ)
	a = m.M
	goto cM
a5:
	goto cM
jK:
	z0 = 0
	*(*int32)(unsafe.Add(a, _consts[103])) = kO + 1
	kP = (kN + kO) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(kP)+uint32(_consts[104]))) = z0
	*(*int32)(unsafe.Add(a, uint32(kP)+uint32(_consts[105]))) = aZ
	*(*float64)(unsafe.Add(a, uint32(kP)+uint32(_consts[106]))) = gh
	goto a5
ey:
	kR = base.I32_trunc_sat_f64_s(gi)
	if kR != 0 {
		goto jL
	}
jM:
	goto e
jL:
	z3 = *(*int32)(unsafe.Add(a, _consts[40]))
	if kR < 1 {
		goto jN
	}
	if !(uint32(kR) < uint32(z3)) {
	}
jN:
	z4 = 0
	kS = *(*int32)(unsafe.Add(a, _consts[102]))
	kT = *(*int32)(unsafe.Add(a, _consts[103]))
	if kT == 16 {
		a1 = kS << 4
		z5 = 0
		*(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[104]))) = z5
		z6 = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[105])))
		*(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[105]))) = kQ
		MO = *(*float64)(unsafe.Add(a, uint32(a1)+uint32(_consts[106])))
		*(*float64)(unsafe.Add(a, uint32(a1)+uint32(_consts[106]))) = gi
		*(*int32)(unsafe.Add(a, _consts[102])) = (kS + 1) & 15
		Fn1998(m, MO, z6)
		a = m.M
		goto e
	}
	z7 = 0
	*(*int32)(unsafe.Add(a, _consts[103])) = kT + 1
	kU = (kS + kT) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(kU)+uint32(_consts[104]))) = z7
	*(*int32)(unsafe.Add(a, uint32(kU)+uint32(_consts[105]))) = kQ
	*(*float64)(unsafe.Add(a, uint32(kU)+uint32(_consts[106]))) = gi
	goto jM
ez:
	ex = base.I32_trunc_sat_f64_s(gj)
	if ex != 0 {
		goto jO
	}
	if a2 != 4 {
		goto a6
	}
jO:
	s1 = *(*int32)(unsafe.Add(a, _consts[40]))
	if a2&-129 != 67 {
		goto jP
	}
	if uint32(ex) < uint32(s1) {
		goto a6
	}
jP:
	if ex < 1 {
		goto jQ
	}
	if !(uint32(ex) < uint32(s1)) {
	}
jQ:
	Aa = 0
	kV = *(*int32)(unsafe.Add(a, _consts[102]))
	kW = *(*int32)(unsafe.Add(a, _consts[103]))
	if kW != 16 {
		goto jR
	}
	a3 = kV << 4
	Ab = 0
	*(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[104]))) = Ab
	Ac = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[105]))) = a2
	MP = *(*float64)(unsafe.Add(a, uint32(a3)+uint32(_consts[106])))
	*(*float64)(unsafe.Add(a, uint32(a3)+uint32(_consts[106]))) = gj
	*(*int32)(unsafe.Add(a, _consts[102])) = (kV + 1) & 15
	Fn1998(m, MP, Ac)
	a = m.M
	goto cN
a6:
	goto cN
jR:
	Ad = 0
	*(*int32)(unsafe.Add(a, _consts[103])) = kW + 1
	kX = (kV + kW) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(kX)+uint32(_consts[104]))) = Ad
	*(*int32)(unsafe.Add(a, uint32(kX)+uint32(_consts[105]))) = a2
	*(*float64)(unsafe.Add(a, uint32(kX)+uint32(_consts[106]))) = gj
	goto a6
eA:
	ey = base.I32_trunc_sat_f64_s(gk)
	if ey != 0 {
		goto jS
	}
	if a4 != 4 {
		goto a7
	}
jS:
	s2 = *(*int32)(unsafe.Add(a, _consts[40]))
	if a4&-129 != 67 {
		goto jT
	}
	if uint32(ey) < uint32(s2) {
		goto a7
	}
jT:
	if ey < 1 {
		goto jU
	}
	if !(uint32(ey) < uint32(s2)) {
	}
jU:
	Ag = 0
	kY = *(*int32)(unsafe.Add(a, _consts[102]))
	kZ = *(*int32)(unsafe.Add(a, _consts[103]))
	if kZ != 16 {
		goto jV
	}
	a5 = kY << 4
	Ah = 0
	*(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[104]))) = Ah
	Ai = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[105]))) = a4
	MQ = *(*float64)(unsafe.Add(a, uint32(a5)+uint32(_consts[106])))
	*(*float64)(unsafe.Add(a, uint32(a5)+uint32(_consts[106]))) = gk
	*(*int32)(unsafe.Add(a, _consts[102])) = (kY + 1) & 15
	Fn1998(m, MQ, Ai)
	a = m.M
	goto cO
a7:
	goto cO
jV:
	Aj = 0
	*(*int32)(unsafe.Add(a, _consts[103])) = kZ + 1
	k0 = (kY + kZ) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(k0)+uint32(_consts[104]))) = Aj
	*(*int32)(unsafe.Add(a, uint32(k0)+uint32(_consts[105]))) = a4
	*(*float64)(unsafe.Add(a, uint32(k0)+uint32(_consts[106]))) = gk
	goto a7
eB:
	ez = base.I32_trunc_sat_f64_s(gl)
	if ez != 0 {
		goto jW
	}
	if a6 != 4 {
		goto a8
	}
jW:
	s3 = *(*int32)(unsafe.Add(a, _consts[40]))
	if a6&-129 != 67 {
		goto jX
	}
	if uint32(ez) < uint32(s3) {
		goto a8
	}
jX:
	if ez < 1 {
		goto jY
	}
	if !(uint32(ez) < uint32(s3)) {
	}
jY:
	Am = 0
	k1 = *(*int32)(unsafe.Add(a, _consts[102]))
	k2 = *(*int32)(unsafe.Add(a, _consts[103]))
	if k2 != 16 {
		goto jZ
	}
	a7 = k1 << 4
	An = 0
	*(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[104]))) = An
	Ao = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[105]))) = a6
	MR = *(*float64)(unsafe.Add(a, uint32(a7)+uint32(_consts[106])))
	*(*float64)(unsafe.Add(a, uint32(a7)+uint32(_consts[106]))) = gl
	*(*int32)(unsafe.Add(a, _consts[102])) = (k1 + 1) & 15
	Fn1998(m, MR, Ao)
	a = m.M
	goto cP
a8:
	goto cP
jZ:
	Ap = 0
	*(*int32)(unsafe.Add(a, _consts[103])) = k2 + 1
	k3 = (k1 + k2) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(k3)+uint32(_consts[104]))) = Ap
	*(*int32)(unsafe.Add(a, uint32(k3)+uint32(_consts[105]))) = a6
	*(*float64)(unsafe.Add(a, uint32(k3)+uint32(_consts[106]))) = gl
	goto a8
eC:
	eA = base.I32_trunc_sat_f64_s(gm)
	if eA != 0 {
		goto j0
	}
	if a8 != 4 {
		goto a9
	}
j0:
	s4 = *(*int32)(unsafe.Add(a, _consts[40]))
	if a8&-129 != 67 {
		goto j1
	}
	if uint32(eA) < uint32(s4) {
		goto a9
	}
j1:
	if eA < 1 {
		goto j2
	}
	if !(uint32(eA) < uint32(s4)) {
	}
j2:
	As = 0
	k4 = *(*int32)(unsafe.Add(a, _consts[102]))
	k5 = *(*int32)(unsafe.Add(a, _consts[103]))
	if k5 != 16 {
		goto j3
	}
	a9 = k4 << 4
	At = 0
	*(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[104]))) = At
	Au = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[105]))) = a8
	MS = *(*float64)(unsafe.Add(a, uint32(a9)+uint32(_consts[106])))
	*(*float64)(unsafe.Add(a, uint32(a9)+uint32(_consts[106]))) = gm
	*(*int32)(unsafe.Add(a, _consts[102])) = (k4 + 1) & 15
	Fn1998(m, MS, Au)
	a = m.M
	goto cQ
a9:
	goto cQ
j3:
	Av = 0
	*(*int32)(unsafe.Add(a, _consts[103])) = k5 + 1
	k6 = (k4 + k5) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(k6)+uint32(_consts[104]))) = Av
	*(*int32)(unsafe.Add(a, uint32(k6)+uint32(_consts[105]))) = a8
	*(*float64)(unsafe.Add(a, uint32(k6)+uint32(_consts[106]))) = gm
	goto a9
eD:
	eB = base.I32_trunc_sat_f64_s(gn)
	if eB != 0 {
		goto j4
	}
	if ba != 4 {
		goto ba
	}
j4:
	s5 = *(*int32)(unsafe.Add(a, _consts[40]))
	if ba&-129 != 67 {
		goto j5
	}
	if uint32(eB) < uint32(s5) {
		goto ba
	}
j5:
	if eB < 1 {
		goto j6
	}
	if !(uint32(eB) < uint32(s5)) {
	}
j6:
	Ay = 0
	k7 = *(*int32)(unsafe.Add(a, _consts[102]))
	k8 = *(*int32)(unsafe.Add(a, _consts[103]))
	if k8 != 16 {
		goto j7
	}
	bb = k7 << 4
	Az = 0
	*(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[104]))) = Az
	AA = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[105]))) = ba
	MT = *(*float64)(unsafe.Add(a, uint32(bb)+uint32(_consts[106])))
	*(*float64)(unsafe.Add(a, uint32(bb)+uint32(_consts[106]))) = gn
	*(*int32)(unsafe.Add(a, _consts[102])) = (k7 + 1) & 15
	Fn1998(m, MT, AA)
	a = m.M
	goto cR
ba:
	goto cR
j7:
	AB = 0
	*(*int32)(unsafe.Add(a, _consts[103])) = k8 + 1
	k9 = (k7 + k8) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(k9)+uint32(_consts[104]))) = AB
	*(*int32)(unsafe.Add(a, uint32(k9)+uint32(_consts[105]))) = ba
	*(*float64)(unsafe.Add(a, uint32(k9)+uint32(_consts[106]))) = gn
	goto ba
eE:
	eC = base.I32_trunc_sat_f64_s(gp)
	if eC != 0 {
		goto j8
	}
	if bc != 4 {
		goto bb
	}
j8:
	s6 = *(*int32)(unsafe.Add(a, _consts[40]))
	if bc&-129 != 67 {
		goto j9
	}
	if uint32(eC) < uint32(s6) {
		goto bb
	}
j9:
	if eC < 1 {
		goto ka
	}
	if !(uint32(eC) < uint32(s6)) {
	}
ka:
	AE = 0
	la = *(*int32)(unsafe.Add(a, _consts[102]))
	lb = *(*int32)(unsafe.Add(a, _consts[103]))
	if lb != 16 {
		goto kb
	}
	bd = la << 4
	AF = 0
	*(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[104]))) = AF
	AG = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[105]))) = bc
	MU = *(*float64)(unsafe.Add(a, uint32(bd)+uint32(_consts[106])))
	*(*float64)(unsafe.Add(a, uint32(bd)+uint32(_consts[106]))) = gp
	*(*int32)(unsafe.Add(a, _consts[102])) = (la + 1) & 15
	Fn1998(m, MU, AG)
	a = m.M
	goto cS
bb:
	goto cS
kb:
	AH = 0
	*(*int32)(unsafe.Add(a, _consts[103])) = lb + 1
	lc = (la + lb) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(lc)+uint32(_consts[104]))) = AH
	*(*int32)(unsafe.Add(a, uint32(lc)+uint32(_consts[105]))) = bc
	*(*float64)(unsafe.Add(a, uint32(lc)+uint32(_consts[106]))) = gp
	goto bb
eF:
	eD = base.I32_trunc_sat_f64_s(gq)
	if eD != 0 {
		goto kc
	}
	if be != 4 {
		goto bc
	}
kc:
	s7 = *(*int32)(unsafe.Add(a, _consts[40]))
	if be&-129 != 67 {
		goto kd
	}
	if uint32(eD) < uint32(s7) {
		goto bc
	}
kd:
	if eD < 1 {
		goto ke
	}
	if !(uint32(eD) < uint32(s7)) {
	}
ke:
	AK = 0
	ld = *(*int32)(unsafe.Add(a, _consts[102]))
	le = *(*int32)(unsafe.Add(a, _consts[103]))
	if le != 16 {
		goto kf
	}
	bf = ld << 4
	AL = 0
	*(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[104]))) = AL
	AM = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[105]))) = be
	MV = *(*float64)(unsafe.Add(a, uint32(bf)+uint32(_consts[106])))
	*(*float64)(unsafe.Add(a, uint32(bf)+uint32(_consts[106]))) = gq
	*(*int32)(unsafe.Add(a, _consts[102])) = (ld + 1) & 15
	Fn1998(m, MV, AM)
	a = m.M
	goto cT
bc:
	goto cT
kf:
	AN = 0
	*(*int32)(unsafe.Add(a, _consts[103])) = le + 1
	lf = (ld + le) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(lf)+uint32(_consts[104]))) = AN
	*(*int32)(unsafe.Add(a, uint32(lf)+uint32(_consts[105]))) = be
	*(*float64)(unsafe.Add(a, uint32(lf)+uint32(_consts[106]))) = gq
	goto bc
eG:
	eE = base.I32_trunc_sat_f64_s(gr)
	if eE != 0 {
		goto kg
	}
	if bg != 4 {
		goto bd
	}
kg:
	s8 = *(*int32)(unsafe.Add(a, _consts[40]))
	if bg&-129 != 67 {
		goto kh
	}
	if uint32(eE) < uint32(s8) {
		goto bd
	}
kh:
	if eE < 1 {
		goto ki
	}
	if !(uint32(eE) < uint32(s8)) {
	}
ki:
	AQ = 0
	lg = *(*int32)(unsafe.Add(a, _consts[102]))
	lh = *(*int32)(unsafe.Add(a, _consts[103]))
	if lh != 16 {
		goto kj
	}
	bh = lg << 4
	AR = 0
	*(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[104]))) = AR
	AS = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[105]))) = bg
	MW = *(*float64)(unsafe.Add(a, uint32(bh)+uint32(_consts[106])))
	*(*float64)(unsafe.Add(a, uint32(bh)+uint32(_consts[106]))) = gr
	*(*int32)(unsafe.Add(a, _consts[102])) = (lg + 1) & 15
	Fn1998(m, MW, AS)
	a = m.M
	goto cU
bd:
	goto cU
kj:
	AT = 0
	*(*int32)(unsafe.Add(a, _consts[103])) = lh + 1
	li = (lg + lh) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(li)+uint32(_consts[104]))) = AT
	*(*int32)(unsafe.Add(a, uint32(li)+uint32(_consts[105]))) = bg
	*(*float64)(unsafe.Add(a, uint32(li)+uint32(_consts[106]))) = gr
	goto bd
eH:
	lk = base.I32_trunc_sat_f64_s(gs)
	if lk != 0 {
		goto kk
	}
kl:
	goto f
kk:
	AW = *(*int32)(unsafe.Add(a, _consts[40]))
	if lk < 1 {
		goto km
	}
	if !(uint32(lk) < uint32(AW)) {
	}
km:
	AX = 0
	ll = *(*int32)(unsafe.Add(a, _consts[102]))
	lm = *(*int32)(unsafe.Add(a, _consts[103]))
	if lm == 16 {
		bi = ll << 4
		AY = 0
		*(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[104]))) = AY
		AZ = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[105])))
		*(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[105]))) = lj
		MX = *(*float64)(unsafe.Add(a, uint32(bi)+uint32(_consts[106])))
		*(*float64)(unsafe.Add(a, uint32(bi)+uint32(_consts[106]))) = gs
		*(*int32)(unsafe.Add(a, _consts[102])) = (ll + 1) & 15
		Fn1998(m, MX, AZ)
		a = m.M
		goto f
	}
	A0 = 0
	*(*int32)(unsafe.Add(a, _consts[103])) = lm + 1
	ln = (ll + lm) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(ln)+uint32(_consts[104]))) = A0
	*(*int32)(unsafe.Add(a, uint32(ln)+uint32(_consts[105]))) = lj
	*(*float64)(unsafe.Add(a, uint32(ln)+uint32(_consts[106]))) = gs
	goto kl
eI:
	eF = base.I32_trunc_sat_f64_s(gt)
	if eF != 0 {
		goto kn
	}
	if bj != 4 {
		goto be
	}
kn:
	ta = *(*int32)(unsafe.Add(a, _consts[40]))
	if bj&-129 != 67 {
		goto ko
	}
	if uint32(eF) < uint32(ta) {
		goto be
	}
ko:
	if eF < 1 {
		goto kp
	}
	if !(uint32(eF) < uint32(ta)) {
	}
kp:
	A3 = 0
	lo = *(*int32)(unsafe.Add(a, _consts[102]))
	lp = *(*int32)(unsafe.Add(a, _consts[103]))
	if lp != 16 {
		goto kq
	}
	bk = lo << 4
	A4 = 0
	*(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[104]))) = A4
	A5 = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[105]))) = bj
	MY = *(*float64)(unsafe.Add(a, uint32(bk)+uint32(_consts[106])))
	*(*float64)(unsafe.Add(a, uint32(bk)+uint32(_consts[106]))) = gt
	*(*int32)(unsafe.Add(a, _consts[102])) = (lo + 1) & 15
	Fn1998(m, MY, A5)
	a = m.M
	goto cV
be:
	goto cV
kq:
	A6 = 0
	*(*int32)(unsafe.Add(a, _consts[103])) = lp + 1
	lq = (lo + lp) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(lq)+uint32(_consts[104]))) = A6
	*(*int32)(unsafe.Add(a, uint32(lq)+uint32(_consts[105]))) = bj
	*(*float64)(unsafe.Add(a, uint32(lq)+uint32(_consts[106]))) = gt
	goto be
eJ:
	eG = base.I32_trunc_sat_f64_s(gu)
	if eG != 0 {
		goto kr
	}
	if bl != 4 {
		goto bf
	}
kr:
	tb = *(*int32)(unsafe.Add(a, _consts[40]))
	if bl&-129 != 67 {
		goto ks
	}
	if uint32(eG) < uint32(tb) {
		goto bf
	}
ks:
	if eG < 1 {
		goto kt
	}
	if !(uint32(eG) < uint32(tb)) {
	}
kt:
	A9 = 0
	lr = *(*int32)(unsafe.Add(a, _consts[102]))
	ls = *(*int32)(unsafe.Add(a, _consts[103]))
	if ls != 16 {
		goto ku
	}
	bm = lr << 4
	Ba = 0
	*(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[104]))) = Ba
	Bb = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[105]))) = bl
	MZ = *(*float64)(unsafe.Add(a, uint32(bm)+uint32(_consts[106])))
	*(*float64)(unsafe.Add(a, uint32(bm)+uint32(_consts[106]))) = gu
	*(*int32)(unsafe.Add(a, _consts[102])) = (lr + 1) & 15
	Fn1998(m, MZ, Bb)
	a = m.M
	goto cW
bf:
	goto cW
ku:
	Bc = 0
	*(*int32)(unsafe.Add(a, _consts[103])) = ls + 1
	lt = (lr + ls) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(lt)+uint32(_consts[104]))) = Bc
	*(*int32)(unsafe.Add(a, uint32(lt)+uint32(_consts[105]))) = bl
	*(*float64)(unsafe.Add(a, uint32(lt)+uint32(_consts[106]))) = gu
	goto bf
eK:
	eH = base.I32_trunc_sat_f64_s(gv)
	if eH != 0 {
		goto kv
	}
	if bn != 4 {
		goto bg
	}
kv:
	tc = *(*int32)(unsafe.Add(a, _consts[40]))
	if bn&-129 != 67 {
		goto kw
	}
	if uint32(eH) < uint32(tc) {
		goto bg
	}
kw:
	if eH < 1 {
		goto kx
	}
	if !(uint32(eH) < uint32(tc)) {
	}
kx:
	Bf = 0
	lu = *(*int32)(unsafe.Add(a, _consts[102]))
	lv = *(*int32)(unsafe.Add(a, _consts[103]))
	if lv != 16 {
		goto ky
	}
	bo = lu << 4
	Bg = 0
	*(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[104]))) = Bg
	Bh = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[105]))) = bn
	M0 = *(*float64)(unsafe.Add(a, uint32(bo)+uint32(_consts[106])))
	*(*float64)(unsafe.Add(a, uint32(bo)+uint32(_consts[106]))) = gv
	*(*int32)(unsafe.Add(a, _consts[102])) = (lu + 1) & 15
	Fn1998(m, M0, Bh)
	a = m.M
	goto cX
bg:
	goto cX
ky:
	Bi = 0
	*(*int32)(unsafe.Add(a, _consts[103])) = lv + 1
	lw = (lu + lv) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(lw)+uint32(_consts[104]))) = Bi
	*(*int32)(unsafe.Add(a, uint32(lw)+uint32(_consts[105]))) = bn
	*(*float64)(unsafe.Add(a, uint32(lw)+uint32(_consts[106]))) = gv
	goto bg
eL:
	eI = base.I32_trunc_sat_f64_s(gw)
	if eI != 0 {
		goto kz
	}
	if bp != 4 {
		goto bh
	}
kz:
	td = *(*int32)(unsafe.Add(a, _consts[40]))
	if bp&-129 != 67 {
		goto kA
	}
	if uint32(eI) < uint32(td) {
		goto bh
	}
kA:
	if eI < 1 {
		goto kB
	}
	if !(uint32(eI) < uint32(td)) {
	}
kB:
	Bl = 0
	lx = *(*int32)(unsafe.Add(a, _consts[102]))
	ly = *(*int32)(unsafe.Add(a, _consts[103]))
	if ly != 16 {
		goto kC
	}
	bq = lx << 4
	Bm = 0
	*(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[104]))) = Bm
	Bn = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[105]))) = bp
	M1 = *(*float64)(unsafe.Add(a, uint32(bq)+uint32(_consts[106])))
	*(*float64)(unsafe.Add(a, uint32(bq)+uint32(_consts[106]))) = gw
	*(*int32)(unsafe.Add(a, _consts[102])) = (lx + 1) & 15
	Fn1998(m, M1, Bn)
	a = m.M
	goto cY
bh:
	goto cY
kC:
	Bo = 0
	*(*int32)(unsafe.Add(a, _consts[103])) = ly + 1
	lz = (lx + ly) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(lz)+uint32(_consts[104]))) = Bo
	*(*int32)(unsafe.Add(a, uint32(lz)+uint32(_consts[105]))) = bp
	*(*float64)(unsafe.Add(a, uint32(lz)+uint32(_consts[106]))) = gw
	goto bh
eM:
	eJ = base.I32_trunc_sat_f64_s(gx)
	if eJ != 0 {
		goto kD
	}
	if br != 4 {
		goto bi
	}
kD:
	te = *(*int32)(unsafe.Add(a, _consts[40]))
	if br&-129 != 67 {
		goto kE
	}
	if uint32(eJ) < uint32(te) {
		goto bi
	}
kE:
	if eJ < 1 {
		goto kF
	}
	if !(uint32(eJ) < uint32(te)) {
	}
kF:
	Br = 0
	lA = *(*int32)(unsafe.Add(a, _consts[102]))
	lB = *(*int32)(unsafe.Add(a, _consts[103]))
	if lB != 16 {
		goto kG
	}
	bs = lA << 4
	Bs = 0
	*(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[104]))) = Bs
	Bt = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[105]))) = br
	M2 = *(*float64)(unsafe.Add(a, uint32(bs)+uint32(_consts[106])))
	*(*float64)(unsafe.Add(a, uint32(bs)+uint32(_consts[106]))) = gx
	*(*int32)(unsafe.Add(a, _consts[102])) = (lA + 1) & 15
	Fn1998(m, M2, Bt)
	a = m.M
	goto cZ
bi:
	goto cZ
kG:
	Bu = 0
	*(*int32)(unsafe.Add(a, _consts[103])) = lB + 1
	lC = (lA + lB) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(lC)+uint32(_consts[104]))) = Bu
	*(*int32)(unsafe.Add(a, uint32(lC)+uint32(_consts[105]))) = br
	*(*float64)(unsafe.Add(a, uint32(lC)+uint32(_consts[106]))) = gx
	goto bi
eN:
	eK = base.I32_trunc_sat_f64_s(gy)
	if eK != 0 {
		goto kH
	}
	if bt != 4 {
		goto bj
	}
kH:
	tf = *(*int32)(unsafe.Add(a, _consts[40]))
	if bt&-129 != 67 {
		goto kI
	}
	if uint32(eK) < uint32(tf) {
		goto bj
	}
kI:
	if eK < 1 {
		goto kJ
	}
	if !(uint32(eK) < uint32(tf)) {
	}
kJ:
	Bx = 0
	lD = *(*int32)(unsafe.Add(a, _consts[102]))
	lE = *(*int32)(unsafe.Add(a, _consts[103]))
	if lE != 16 {
		goto kK
	}
	bu = lD << 4
	By = 0
	*(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[104]))) = By
	Bz = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[105]))) = bt
	M3 = *(*float64)(unsafe.Add(a, uint32(bu)+uint32(_consts[106])))
	*(*float64)(unsafe.Add(a, uint32(bu)+uint32(_consts[106]))) = gy
	*(*int32)(unsafe.Add(a, _consts[102])) = (lD + 1) & 15
	Fn1998(m, M3, Bz)
	a = m.M
	goto c0
bj:
	goto c0
kK:
	BA = 0
	*(*int32)(unsafe.Add(a, _consts[103])) = lE + 1
	lF = (lD + lE) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(lF)+uint32(_consts[104]))) = BA
	*(*int32)(unsafe.Add(a, uint32(lF)+uint32(_consts[105]))) = bt
	*(*float64)(unsafe.Add(a, uint32(lF)+uint32(_consts[106]))) = gy
	goto bj
eO:
	eL = base.I32_trunc_sat_f64_s(gz)
	if eL != 0 {
		goto kL
	}
	if bv != 4 {
		goto bk
	}
kL:
	tg = *(*int32)(unsafe.Add(a, _consts[40]))
	if bv&-129 != 67 {
		goto kM
	}
	if uint32(eL) < uint32(tg) {
		goto bk
	}
kM:
	if eL < 1 {
		goto kN
	}
	if !(uint32(eL) < uint32(tg)) {
	}
kN:
	BD = 0
	lG = *(*int32)(unsafe.Add(a, _consts[102]))
	lH = *(*int32)(unsafe.Add(a, _consts[103]))
	if lH != 16 {
		goto kO
	}
	bw = lG << 4
	BE = 0
	*(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[104]))) = BE
	BF = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[105]))) = bv
	M4 = *(*float64)(unsafe.Add(a, uint32(bw)+uint32(_consts[106])))
	*(*float64)(unsafe.Add(a, uint32(bw)+uint32(_consts[106]))) = gz
	*(*int32)(unsafe.Add(a, _consts[102])) = (lG + 1) & 15
	Fn1998(m, M4, BF)
	a = m.M
	goto c1
bk:
	goto c1
kO:
	BG = 0
	*(*int32)(unsafe.Add(a, _consts[103])) = lH + 1
	lI = (lG + lH) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(lI)+uint32(_consts[104]))) = BG
	*(*int32)(unsafe.Add(a, uint32(lI)+uint32(_consts[105]))) = bv
	*(*float64)(unsafe.Add(a, uint32(lI)+uint32(_consts[106]))) = gz
	goto bk
eP:
	eM = base.I32_trunc_sat_f64_s(gA)
	if eM != 0 {
		goto kP
	}
	if bx != 4 {
		goto bl
	}
kP:
	th = *(*int32)(unsafe.Add(a, _consts[40]))
	if bx&-129 != 67 {
		goto kQ
	}
	if uint32(eM) < uint32(th) {
		goto bl
	}
kQ:
	if eM < 1 {
		goto kR
	}
	if !(uint32(eM) < uint32(th)) {
	}
kR:
	BJ = 0
	lJ = *(*int32)(unsafe.Add(a, _consts[102]))
	lK = *(*int32)(unsafe.Add(a, _consts[103]))
	if lK != 16 {
		goto kS
	}
	by = lJ << 4
	BK = 0
	*(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[104]))) = BK
	BL = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[105]))) = bx
	M5 = *(*float64)(unsafe.Add(a, uint32(by)+uint32(_consts[106])))
	*(*float64)(unsafe.Add(a, uint32(by)+uint32(_consts[106]))) = gA
	*(*int32)(unsafe.Add(a, _consts[102])) = (lJ + 1) & 15
	Fn1998(m, M5, BL)
	a = m.M
	goto c2
bl:
	goto c2
kS:
	BM = 0
	*(*int32)(unsafe.Add(a, _consts[103])) = lK + 1
	lL = (lJ + lK) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(lL)+uint32(_consts[104]))) = BM
	*(*int32)(unsafe.Add(a, uint32(lL)+uint32(_consts[105]))) = bx
	*(*float64)(unsafe.Add(a, uint32(lL)+uint32(_consts[106]))) = gA
	goto bl
eQ:
	eN = base.I32_trunc_sat_f64_s(gB)
	if eN != 0 {
		goto kT
	}
	if bz != 4 {
		goto bm
	}
kT:
	ti = *(*int32)(unsafe.Add(a, _consts[40]))
	if bz&-129 != 67 {
		goto kU
	}
	if uint32(eN) < uint32(ti) {
		goto bm
	}
kU:
	if eN < 1 {
		goto kV
	}
	if !(uint32(eN) < uint32(ti)) {
	}
kV:
	BP = 0
	lM = *(*int32)(unsafe.Add(a, _consts[102]))
	lN = *(*int32)(unsafe.Add(a, _consts[103]))
	if lN != 16 {
		goto kW
	}
	bA = lM << 4
	BQ = 0
	*(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[104]))) = BQ
	BR = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[105]))) = bz
	M6 = *(*float64)(unsafe.Add(a, uint32(bA)+uint32(_consts[106])))
	*(*float64)(unsafe.Add(a, uint32(bA)+uint32(_consts[106]))) = gB
	*(*int32)(unsafe.Add(a, _consts[102])) = (lM + 1) & 15
	Fn1998(m, M6, BR)
	a = m.M
	goto c3
bm:
	goto c3
kW:
	BS = 0
	*(*int32)(unsafe.Add(a, _consts[103])) = lN + 1
	lO = (lM + lN) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(lO)+uint32(_consts[104]))) = BS
	*(*int32)(unsafe.Add(a, uint32(lO)+uint32(_consts[105]))) = bz
	*(*float64)(unsafe.Add(a, uint32(lO)+uint32(_consts[106]))) = gB
	goto bm
eR:
	eO = base.I32_trunc_sat_f64_s(gC)
	if eO != 0 {
		goto kX
	}
	if bB != 4 {
		goto bn
	}
kX:
	tj = *(*int32)(unsafe.Add(a, _consts[40]))
	if bB&-129 != 67 {
		goto kY
	}
	if uint32(eO) < uint32(tj) {
		goto bn
	}
kY:
	if eO < 1 {
		goto kZ
	}
	if !(uint32(eO) < uint32(tj)) {
	}
kZ:
	BV = 0
	lP = *(*int32)(unsafe.Add(a, _consts[102]))
	lQ = *(*int32)(unsafe.Add(a, _consts[103]))
	if lQ != 16 {
		goto k0
	}
	bC = lP << 4
	BW = 0
	*(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[104]))) = BW
	BX = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[105]))) = bB
	M7 = *(*float64)(unsafe.Add(a, uint32(bC)+uint32(_consts[106])))
	*(*float64)(unsafe.Add(a, uint32(bC)+uint32(_consts[106]))) = gC
	*(*int32)(unsafe.Add(a, _consts[102])) = (lP + 1) & 15
	Fn1998(m, M7, BX)
	a = m.M
	goto c4
bn:
	goto c4
k0:
	BY = 0
	*(*int32)(unsafe.Add(a, _consts[103])) = lQ + 1
	lR = (lP + lQ) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(lR)+uint32(_consts[104]))) = BY
	*(*int32)(unsafe.Add(a, uint32(lR)+uint32(_consts[105]))) = bB
	*(*float64)(unsafe.Add(a, uint32(lR)+uint32(_consts[106]))) = gC
	goto bn
eS:
	eP = base.I32_trunc_sat_f64_s(gD)
	if eP != 0 {
		goto k1
	}
	if bD != 4 {
		goto bo
	}
k1:
	tk = *(*int32)(unsafe.Add(a, _consts[40]))
	if bD&-129 != 67 {
		goto k2
	}
	if uint32(eP) < uint32(tk) {
		goto bo
	}
k2:
	if eP < 1 {
		goto k3
	}
	if !(uint32(eP) < uint32(tk)) {
	}
k3:
	B1 = 0
	lS = *(*int32)(unsafe.Add(a, _consts[102]))
	lT = *(*int32)(unsafe.Add(a, _consts[103]))
	if lT != 16 {
		goto k4
	}
	bE = lS << 4
	B2 = 0
	*(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[104]))) = B2
	B3 = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[105]))) = bD
	M8 = *(*float64)(unsafe.Add(a, uint32(bE)+uint32(_consts[106])))
	*(*float64)(unsafe.Add(a, uint32(bE)+uint32(_consts[106]))) = gD
	*(*int32)(unsafe.Add(a, _consts[102])) = (lS + 1) & 15
	Fn1998(m, M8, B3)
	a = m.M
	goto c5
bo:
	goto c5
k4:
	B4 = 0
	*(*int32)(unsafe.Add(a, _consts[103])) = lT + 1
	lU = (lS + lT) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(lU)+uint32(_consts[104]))) = B4
	*(*int32)(unsafe.Add(a, uint32(lU)+uint32(_consts[105]))) = bD
	*(*float64)(unsafe.Add(a, uint32(lU)+uint32(_consts[106]))) = gD
	goto bo
eT:
	eQ = base.I32_trunc_sat_f64_s(gE)
	if eQ != 0 {
		goto k5
	}
	if bF != 4 {
		goto bp
	}
k5:
	tl = *(*int32)(unsafe.Add(a, _consts[40]))
	if bF&-129 != 67 {
		goto k6
	}
	if uint32(eQ) < uint32(tl) {
		goto bp
	}
k6:
	if eQ < 1 {
		goto k7
	}
	if !(uint32(eQ) < uint32(tl)) {
	}
k7:
	B7 = 0
	lV = *(*int32)(unsafe.Add(a, _consts[102]))
	lW = *(*int32)(unsafe.Add(a, _consts[103]))
	if lW != 16 {
		goto k8
	}
	bG = lV << 4
	B8 = 0
	*(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[104]))) = B8
	B9 = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[105]))) = bF
	M9 = *(*float64)(unsafe.Add(a, uint32(bG)+uint32(_consts[106])))
	*(*float64)(unsafe.Add(a, uint32(bG)+uint32(_consts[106]))) = gE
	*(*int32)(unsafe.Add(a, _consts[102])) = (lV + 1) & 15
	Fn1998(m, M9, B9)
	a = m.M
	goto c6
bp:
	goto c6
k8:
	Ca = 0
	*(*int32)(unsafe.Add(a, _consts[103])) = lW + 1
	lX = (lV + lW) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(lX)+uint32(_consts[104]))) = Ca
	*(*int32)(unsafe.Add(a, uint32(lX)+uint32(_consts[105]))) = bF
	*(*float64)(unsafe.Add(a, uint32(lX)+uint32(_consts[106]))) = gE
	goto bp
eU:
	eR = base.I32_trunc_sat_f64_s(gF)
	if eR != 0 {
		goto k9
	}
	if bH != 4 {
		goto bq
	}
k9:
	tm = *(*int32)(unsafe.Add(a, _consts[40]))
	if bH&-129 != 67 {
		goto la
	}
	if uint32(eR) < uint32(tm) {
		goto bq
	}
la:
	if eR < 1 {
		goto lb
	}
	if !(uint32(eR) < uint32(tm)) {
	}
lb:
	Cd = 0
	lY = *(*int32)(unsafe.Add(a, _consts[102]))
	lZ = *(*int32)(unsafe.Add(a, _consts[103]))
	if lZ != 16 {
		goto lc
	}
	bI = lY << 4
	Ce = 0
	*(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[104]))) = Ce
	Cf = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[105]))) = bH
	Na = *(*float64)(unsafe.Add(a, uint32(bI)+uint32(_consts[106])))
	*(*float64)(unsafe.Add(a, uint32(bI)+uint32(_consts[106]))) = gF
	*(*int32)(unsafe.Add(a, _consts[102])) = (lY + 1) & 15
	Fn1998(m, Na, Cf)
	a = m.M
	goto c7
bq:
	goto c7
lc:
	Cg = 0
	*(*int32)(unsafe.Add(a, _consts[103])) = lZ + 1
	l0 = (lY + lZ) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[104]))) = Cg
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[105]))) = bH
	*(*float64)(unsafe.Add(a, uint32(l0)+uint32(_consts[106]))) = gF
	goto bq
eV:
	eS = base.I32_trunc_sat_f64_s(gG)
	if eS != 0 {
		goto ld
	}
	if bJ != 4 {
		goto br
	}
ld:
	tn = *(*int32)(unsafe.Add(a, _consts[40]))
	if bJ&-129 != 67 {
		goto le
	}
	if uint32(eS) < uint32(tn) {
		goto br
	}
le:
	if eS < 1 {
		goto lf
	}
	if !(uint32(eS) < uint32(tn)) {
	}
lf:
	Cj = 0
	l1 = *(*int32)(unsafe.Add(a, _consts[102]))
	l2 = *(*int32)(unsafe.Add(a, _consts[103]))
	if l2 != 16 {
		goto lg
	}
	bK = l1 << 4
	Ck = 0
	*(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[104]))) = Ck
	Cl = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[105]))) = bJ
	Nb = *(*float64)(unsafe.Add(a, uint32(bK)+uint32(_consts[106])))
	*(*float64)(unsafe.Add(a, uint32(bK)+uint32(_consts[106]))) = gG
	*(*int32)(unsafe.Add(a, _consts[102])) = (l1 + 1) & 15
	Fn1998(m, Nb, Cl)
	a = m.M
	goto c8
br:
	goto c8
lg:
	Cm = 0
	*(*int32)(unsafe.Add(a, _consts[103])) = l2 + 1
	l3 = (l1 + l2) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(l3)+uint32(_consts[104]))) = Cm
	*(*int32)(unsafe.Add(a, uint32(l3)+uint32(_consts[105]))) = bJ
	*(*float64)(unsafe.Add(a, uint32(l3)+uint32(_consts[106]))) = gG
	goto br
eW:
	eT = base.I32_trunc_sat_f64_s(gH)
	if eT != 0 {
		goto lh
	}
	if bL != 4 {
		goto bs
	}
lh:
	to = *(*int32)(unsafe.Add(a, _consts[40]))
	if bL&-129 != 67 {
		goto li
	}
	if uint32(eT) < uint32(to) {
		goto bs
	}
li:
	if eT < 1 {
		goto lj
	}
	if !(uint32(eT) < uint32(to)) {
	}
lj:
	Cp = 0
	l4 = *(*int32)(unsafe.Add(a, _consts[102]))
	l5 = *(*int32)(unsafe.Add(a, _consts[103]))
	if l5 != 16 {
		goto lk
	}
	bM = l4 << 4
	Cq = 0
	*(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[104]))) = Cq
	Cr = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[105]))) = bL
	Nc = *(*float64)(unsafe.Add(a, uint32(bM)+uint32(_consts[106])))
	*(*float64)(unsafe.Add(a, uint32(bM)+uint32(_consts[106]))) = gH
	*(*int32)(unsafe.Add(a, _consts[102])) = (l4 + 1) & 15
	Fn1998(m, Nc, Cr)
	a = m.M
	goto c9
bs:
	goto c9
lk:
	Cs = 0
	*(*int32)(unsafe.Add(a, _consts[103])) = l5 + 1
	l6 = (l4 + l5) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(l6)+uint32(_consts[104]))) = Cs
	*(*int32)(unsafe.Add(a, uint32(l6)+uint32(_consts[105]))) = bL
	*(*float64)(unsafe.Add(a, uint32(l6)+uint32(_consts[106]))) = gH
	goto bs
eX:
	eU = base.I32_trunc_sat_f64_s(gI)
	if eU != 0 {
		goto ll
	}
	if bN != 4 {
		goto bt
	}
ll:
	tp = *(*int32)(unsafe.Add(a, _consts[40]))
	if bN&-129 != 67 {
		goto lm
	}
	if uint32(eU) < uint32(tp) {
		goto bt
	}
lm:
	if eU < 1 {
		goto ln
	}
	if !(uint32(eU) < uint32(tp)) {
	}
ln:
	Cv = 0
	l7 = *(*int32)(unsafe.Add(a, _consts[102]))
	l8 = *(*int32)(unsafe.Add(a, _consts[103]))
	if l8 != 16 {
		goto lo
	}
	bO = l7 << 4
	Cw = 0
	*(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[104]))) = Cw
	Cx = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[105]))) = bN
	Nd = *(*float64)(unsafe.Add(a, uint32(bO)+uint32(_consts[106])))
	*(*float64)(unsafe.Add(a, uint32(bO)+uint32(_consts[106]))) = gI
	*(*int32)(unsafe.Add(a, _consts[102])) = (l7 + 1) & 15
	Fn1998(m, Nd, Cx)
	a = m.M
	goto da
bt:
	goto da
lo:
	Cy = 0
	*(*int32)(unsafe.Add(a, _consts[103])) = l8 + 1
	l9 = (l7 + l8) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(l9)+uint32(_consts[104]))) = Cy
	*(*int32)(unsafe.Add(a, uint32(l9)+uint32(_consts[105]))) = bN
	*(*float64)(unsafe.Add(a, uint32(l9)+uint32(_consts[106]))) = gI
	goto bt
eY:
	eV = base.I32_trunc_sat_f64_s(gJ)
	if eV != 0 {
		goto lp
	}
	if bP != 4 {
		goto bu
	}
lp:
	tq = *(*int32)(unsafe.Add(a, _consts[40]))
	if bP&-129 != 67 {
		goto lq
	}
	if uint32(eV) < uint32(tq) {
		goto bu
	}
lq:
	if eV < 1 {
		goto lr
	}
	if !(uint32(eV) < uint32(tq)) {
	}
lr:
	CB = 0
	ma = *(*int32)(unsafe.Add(a, _consts[102]))
	mb = *(*int32)(unsafe.Add(a, _consts[103]))
	if mb != 16 {
		goto ls
	}
	bQ = ma << 4
	CC = 0
	*(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[104]))) = CC
	CD = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[105]))) = bP
	Ne = *(*float64)(unsafe.Add(a, uint32(bQ)+uint32(_consts[106])))
	*(*float64)(unsafe.Add(a, uint32(bQ)+uint32(_consts[106]))) = gJ
	*(*int32)(unsafe.Add(a, _consts[102])) = (ma + 1) & 15
	Fn1998(m, Ne, CD)
	a = m.M
	goto db
bu:
	goto db
ls:
	CE = 0
	*(*int32)(unsafe.Add(a, _consts[103])) = mb + 1
	mc = (ma + mb) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(mc)+uint32(_consts[104]))) = CE
	*(*int32)(unsafe.Add(a, uint32(mc)+uint32(_consts[105]))) = bP
	*(*float64)(unsafe.Add(a, uint32(mc)+uint32(_consts[106]))) = gJ
	goto bu
eZ:
	eW = base.I32_trunc_sat_f64_s(gK)
	if eW != 0 {
		goto lt
	}
	if bR != 4 {
		goto bv
	}
lt:
	tr = *(*int32)(unsafe.Add(a, _consts[40]))
	if bR&-129 != 67 {
		goto lu
	}
	if uint32(eW) < uint32(tr) {
		goto bv
	}
lu:
	if eW < 1 {
		goto lv
	}
	if !(uint32(eW) < uint32(tr)) {
	}
lv:
	CH = 0
	md = *(*int32)(unsafe.Add(a, _consts[102]))
	me = *(*int32)(unsafe.Add(a, _consts[103]))
	if me != 16 {
		goto lw
	}
	bS = md << 4
	CI = 0
	*(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[104]))) = CI
	CJ = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[105]))) = bR
	Nf = *(*float64)(unsafe.Add(a, uint32(bS)+uint32(_consts[106])))
	*(*float64)(unsafe.Add(a, uint32(bS)+uint32(_consts[106]))) = gK
	*(*int32)(unsafe.Add(a, _consts[102])) = (md + 1) & 15
	Fn1998(m, Nf, CJ)
	a = m.M
	goto dc
bv:
	goto dc
lw:
	CK = 0
	*(*int32)(unsafe.Add(a, _consts[103])) = me + 1
	mf = (md + me) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(mf)+uint32(_consts[104]))) = CK
	*(*int32)(unsafe.Add(a, uint32(mf)+uint32(_consts[105]))) = bR
	*(*float64)(unsafe.Add(a, uint32(mf)+uint32(_consts[106]))) = gK
	goto bv
e0:
	eX = base.I32_trunc_sat_f64_s(gL)
	if eX != 0 {
		goto lx
	}
	if bT != 4 {
		goto bw
	}
lx:
	ts = *(*int32)(unsafe.Add(a, _consts[40]))
	if bT&-129 != 67 {
		goto ly
	}
	if uint32(eX) < uint32(ts) {
		goto bw
	}
ly:
	if eX < 1 {
		goto lz
	}
	if !(uint32(eX) < uint32(ts)) {
	}
lz:
	CN = 0
	mg = *(*int32)(unsafe.Add(a, _consts[102]))
	mh = *(*int32)(unsafe.Add(a, _consts[103]))
	if mh != 16 {
		goto lA
	}
	bU = mg << 4
	CO = 0
	*(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[104]))) = CO
	CP = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[105]))) = bT
	Ng = *(*float64)(unsafe.Add(a, uint32(bU)+uint32(_consts[106])))
	*(*float64)(unsafe.Add(a, uint32(bU)+uint32(_consts[106]))) = gL
	*(*int32)(unsafe.Add(a, _consts[102])) = (mg + 1) & 15
	Fn1998(m, Ng, CP)
	a = m.M
	goto dd
bw:
	goto dd
lA:
	CQ = 0
	*(*int32)(unsafe.Add(a, _consts[103])) = mh + 1
	mi = (mg + mh) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(mi)+uint32(_consts[104]))) = CQ
	*(*int32)(unsafe.Add(a, uint32(mi)+uint32(_consts[105]))) = bT
	*(*float64)(unsafe.Add(a, uint32(mi)+uint32(_consts[106]))) = gL
	goto bw
e1:
	eY = base.I32_trunc_sat_f64_s(gM)
	if eY != 0 {
		goto lB
	}
	if bV != 4 {
		goto bx
	}
lB:
	tt = *(*int32)(unsafe.Add(a, _consts[40]))
	if bV&-129 != 67 {
		goto lC
	}
	if uint32(eY) < uint32(tt) {
		goto bx
	}
lC:
	if eY < 1 {
		goto lD
	}
	if !(uint32(eY) < uint32(tt)) {
	}
lD:
	CT = 0
	mj = *(*int32)(unsafe.Add(a, _consts[102]))
	mk = *(*int32)(unsafe.Add(a, _consts[103]))
	if mk != 16 {
		goto lE
	}
	bW = mj << 4
	CU = 0
	*(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[104]))) = CU
	CV = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[105]))) = bV
	Nh = *(*float64)(unsafe.Add(a, uint32(bW)+uint32(_consts[106])))
	*(*float64)(unsafe.Add(a, uint32(bW)+uint32(_consts[106]))) = gM
	*(*int32)(unsafe.Add(a, _consts[102])) = (mj + 1) & 15
	Fn1998(m, Nh, CV)
	a = m.M
	goto de
bx:
	goto de
lE:
	CW = 0
	*(*int32)(unsafe.Add(a, _consts[103])) = mk + 1
	ml = (mj + mk) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(ml)+uint32(_consts[104]))) = CW
	*(*int32)(unsafe.Add(a, uint32(ml)+uint32(_consts[105]))) = bV
	*(*float64)(unsafe.Add(a, uint32(ml)+uint32(_consts[106]))) = gM
	goto bx
e2:
	eZ = base.I32_trunc_sat_f64_s(gN)
	if eZ != 0 {
		goto lF
	}
	if bX != 4 {
		goto by
	}
lF:
	tu = *(*int32)(unsafe.Add(a, _consts[40]))
	if bX&-129 != 67 {
		goto lG
	}
	if uint32(eZ) < uint32(tu) {
		goto by
	}
lG:
	if eZ < 1 {
		goto lH
	}
	if !(uint32(eZ) < uint32(tu)) {
	}
lH:
	CZ = 0
	mm = *(*int32)(unsafe.Add(a, _consts[102]))
	mn = *(*int32)(unsafe.Add(a, _consts[103]))
	if mn != 16 {
		goto lI
	}
	bY = mm << 4
	C0 = 0
	*(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[104]))) = C0
	C1 = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[105]))) = bX
	Ni = *(*float64)(unsafe.Add(a, uint32(bY)+uint32(_consts[106])))
	*(*float64)(unsafe.Add(a, uint32(bY)+uint32(_consts[106]))) = gN
	*(*int32)(unsafe.Add(a, _consts[102])) = (mm + 1) & 15
	Fn1998(m, Ni, C1)
	a = m.M
	goto df
by:
	goto df
lI:
	C2 = 0
	*(*int32)(unsafe.Add(a, _consts[103])) = mn + 1
	mo = (mm + mn) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(mo)+uint32(_consts[104]))) = C2
	*(*int32)(unsafe.Add(a, uint32(mo)+uint32(_consts[105]))) = bX
	*(*float64)(unsafe.Add(a, uint32(mo)+uint32(_consts[106]))) = gN
	goto by
e3:
	e0 = base.I32_trunc_sat_f64_s(gO)
	if e0 != 0 {
		goto lJ
	}
	if bZ != 4 {
		goto bz
	}
lJ:
	tv = *(*int32)(unsafe.Add(a, _consts[40]))
	if bZ&-129 != 67 {
		goto lK
	}
	if uint32(e0) < uint32(tv) {
		goto bz
	}
lK:
	if e0 < 1 {
		goto lL
	}
	if !(uint32(e0) < uint32(tv)) {
	}
lL:
	C5 = 0
	mp = *(*int32)(unsafe.Add(a, _consts[102]))
	mq = *(*int32)(unsafe.Add(a, _consts[103]))
	if mq != 16 {
		goto lM
	}
	b0 = mp << 4
	C6 = 0
	*(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[104]))) = C6
	C7 = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[105]))) = bZ
	Nj = *(*float64)(unsafe.Add(a, uint32(b0)+uint32(_consts[106])))
	*(*float64)(unsafe.Add(a, uint32(b0)+uint32(_consts[106]))) = gO
	*(*int32)(unsafe.Add(a, _consts[102])) = (mp + 1) & 15
	Fn1998(m, Nj, C7)
	a = m.M
	goto dg
bz:
	goto dg
lM:
	C8 = 0
	*(*int32)(unsafe.Add(a, _consts[103])) = mq + 1
	mr = (mp + mq) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(mr)+uint32(_consts[104]))) = C8
	*(*int32)(unsafe.Add(a, uint32(mr)+uint32(_consts[105]))) = bZ
	*(*float64)(unsafe.Add(a, uint32(mr)+uint32(_consts[106]))) = gO
	goto bz
e4:
	e1 = base.I32_trunc_sat_f64_s(gP)
	if e1 != 0 {
		goto lN
	}
	if b1 != 4 {
		goto bA
	}
lN:
	tw = *(*int32)(unsafe.Add(a, _consts[40]))
	if b1&-129 != 67 {
		goto lO
	}
	if uint32(e1) < uint32(tw) {
		goto bA
	}
lO:
	if e1 < 1 {
		goto lP
	}
	if !(uint32(e1) < uint32(tw)) {
	}
lP:
	Db = 0
	ms = *(*int32)(unsafe.Add(a, _consts[102]))
	mt = *(*int32)(unsafe.Add(a, _consts[103]))
	if mt != 16 {
		goto lQ
	}
	b2 = ms << 4
	Dc = 0
	*(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[104]))) = Dc
	Dd = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[105]))) = b1
	Nk = *(*float64)(unsafe.Add(a, uint32(b2)+uint32(_consts[106])))
	*(*float64)(unsafe.Add(a, uint32(b2)+uint32(_consts[106]))) = gP
	*(*int32)(unsafe.Add(a, _consts[102])) = (ms + 1) & 15
	Fn1998(m, Nk, Dd)
	a = m.M
	goto dh
bA:
	goto dh
lQ:
	De = 0
	*(*int32)(unsafe.Add(a, _consts[103])) = mt + 1
	mu = (ms + mt) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(mu)+uint32(_consts[104]))) = De
	*(*int32)(unsafe.Add(a, uint32(mu)+uint32(_consts[105]))) = b1
	*(*float64)(unsafe.Add(a, uint32(mu)+uint32(_consts[106]))) = gP
	goto bA
e5:
	mw = base.I32_trunc_sat_f64_s(gQ)
	if mw != 0 {
		goto lR
	}
lS:
	goto g
lR:
	Dh = *(*int32)(unsafe.Add(a, _consts[40]))
	if mw < 1 {
		goto lT
	}
	if !(uint32(mw) < uint32(Dh)) {
	}
lT:
	Di = 0
	mx = *(*int32)(unsafe.Add(a, _consts[102]))
	my = *(*int32)(unsafe.Add(a, _consts[103]))
	if my == 16 {
		b3 = mx << 4
		Dj = 0
		*(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[104]))) = Dj
		Dk = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[105])))
		*(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[105]))) = mv
		Nl = *(*float64)(unsafe.Add(a, uint32(b3)+uint32(_consts[106])))
		*(*float64)(unsafe.Add(a, uint32(b3)+uint32(_consts[106]))) = gQ
		*(*int32)(unsafe.Add(a, _consts[102])) = (mx + 1) & 15
		Fn1998(m, Nl, Dk)
		a = m.M
		goto g
	}
	Dl = 0
	*(*int32)(unsafe.Add(a, _consts[103])) = my + 1
	mz = (mx + my) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(mz)+uint32(_consts[104]))) = Dl
	*(*int32)(unsafe.Add(a, uint32(mz)+uint32(_consts[105]))) = mv
	*(*float64)(unsafe.Add(a, uint32(mz)+uint32(_consts[106]))) = gQ
	goto lS
e6:
	mB = base.I32_trunc_sat_f64_s(gR)
	if mB != 0 {
		goto lU
	}
lV:
	goto h
lU:
	Do = *(*int32)(unsafe.Add(a, _consts[40]))
	if mB < 1 {
		goto lW
	}
	if !(uint32(mB) < uint32(Do)) {
	}
lW:
	Dp = 0
	mC = *(*int32)(unsafe.Add(a, _consts[102]))
	mD = *(*int32)(unsafe.Add(a, _consts[103]))
	if mD == 16 {
		b4 = mC << 4
		Dq = 0
		*(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[104]))) = Dq
		Dr = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[105])))
		*(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[105]))) = mA
		Nm = *(*float64)(unsafe.Add(a, uint32(b4)+uint32(_consts[106])))
		*(*float64)(unsafe.Add(a, uint32(b4)+uint32(_consts[106]))) = gR
		*(*int32)(unsafe.Add(a, _consts[102])) = (mC + 1) & 15
		Fn1998(m, Nm, Dr)
		a = m.M
		goto h
	}
	Ds = 0
	*(*int32)(unsafe.Add(a, _consts[103])) = mD + 1
	mE = (mC + mD) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(mE)+uint32(_consts[104]))) = Ds
	*(*int32)(unsafe.Add(a, uint32(mE)+uint32(_consts[105]))) = mA
	*(*float64)(unsafe.Add(a, uint32(mE)+uint32(_consts[106]))) = gR
	goto lV
e7:
	mG = base.I32_trunc_sat_f64_s(gS)
	if mG != 0 {
		goto lX
	}
lY:
	goto i
lX:
	Dv = *(*int32)(unsafe.Add(a, _consts[40]))
	if mG < 1 {
		goto lZ
	}
	if !(uint32(mG) < uint32(Dv)) {
	}
lZ:
	Dw = 0
	mH = *(*int32)(unsafe.Add(a, _consts[102]))
	mI = *(*int32)(unsafe.Add(a, _consts[103]))
	if mI == 16 {
		b5 = mH << 4
		Dx = 0
		*(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[104]))) = Dx
		Dy = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[105])))
		*(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[105]))) = mF
		Nn = *(*float64)(unsafe.Add(a, uint32(b5)+uint32(_consts[106])))
		*(*float64)(unsafe.Add(a, uint32(b5)+uint32(_consts[106]))) = gS
		*(*int32)(unsafe.Add(a, _consts[102])) = (mH + 1) & 15
		Fn1998(m, Nn, Dy)
		a = m.M
		goto i
	}
	Dz = 0
	*(*int32)(unsafe.Add(a, _consts[103])) = mI + 1
	mJ = (mH + mI) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(mJ)+uint32(_consts[104]))) = Dz
	*(*int32)(unsafe.Add(a, uint32(mJ)+uint32(_consts[105]))) = mF
	*(*float64)(unsafe.Add(a, uint32(mJ)+uint32(_consts[106]))) = gS
	goto lY
e8:
	e2 = base.I32_trunc_sat_f64_s(gT)
	if e2 != 0 {
		goto l0
	}
	if b6 != 4 {
		goto bB
	}
l0:
	tA = *(*int32)(unsafe.Add(a, _consts[40]))
	if b6&-129 != 67 {
		goto l1
	}
	if uint32(e2) < uint32(tA) {
		goto bB
	}
l1:
	if e2 < 1 {
		goto l2
	}
	if !(uint32(e2) < uint32(tA)) {
	}
l2:
	DC = 0
	mK = *(*int32)(unsafe.Add(a, _consts[102]))
	mL = *(*int32)(unsafe.Add(a, _consts[103]))
	if mL != 16 {
		goto l3
	}
	b7 = mK << 4
	DD = 0
	*(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[104]))) = DD
	DE = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[105]))) = b6
	No = *(*float64)(unsafe.Add(a, uint32(b7)+uint32(_consts[106])))
	*(*float64)(unsafe.Add(a, uint32(b7)+uint32(_consts[106]))) = gT
	*(*int32)(unsafe.Add(a, _consts[102])) = (mK + 1) & 15
	Fn1998(m, No, DE)
	a = m.M
	goto di
bB:
	goto di
l3:
	DF = 0
	*(*int32)(unsafe.Add(a, _consts[103])) = mL + 1
	mM = (mK + mL) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(mM)+uint32(_consts[104]))) = DF
	*(*int32)(unsafe.Add(a, uint32(mM)+uint32(_consts[105]))) = b6
	*(*float64)(unsafe.Add(a, uint32(mM)+uint32(_consts[106]))) = gT
	goto bB
e9:
	e3 = base.I32_trunc_sat_f64_s(gU)
	if e3 != 0 {
		goto l4
	}
	if b8 != 4 {
		goto bC
	}
l4:
	tB = *(*int32)(unsafe.Add(a, _consts[40]))
	if b8&-129 != 67 {
		goto l5
	}
	if uint32(e3) < uint32(tB) {
		goto bC
	}
l5:
	if e3 < 1 {
		goto l6
	}
	if !(uint32(e3) < uint32(tB)) {
	}
l6:
	DI = 0
	mN = *(*int32)(unsafe.Add(a, _consts[102]))
	mO = *(*int32)(unsafe.Add(a, _consts[103]))
	if mO != 16 {
		goto l7
	}
	b9 = mN << 4
	DJ = 0
	*(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[104]))) = DJ
	DK = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[105]))) = b8
	Np = *(*float64)(unsafe.Add(a, uint32(b9)+uint32(_consts[106])))
	*(*float64)(unsafe.Add(a, uint32(b9)+uint32(_consts[106]))) = gU
	*(*int32)(unsafe.Add(a, _consts[102])) = (mN + 1) & 15
	Fn1998(m, Np, DK)
	a = m.M
	goto dj
bC:
	goto dj
l7:
	DL = 0
	*(*int32)(unsafe.Add(a, _consts[103])) = mO + 1
	mP = (mN + mO) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(mP)+uint32(_consts[104]))) = DL
	*(*int32)(unsafe.Add(a, uint32(mP)+uint32(_consts[105]))) = b8
	*(*float64)(unsafe.Add(a, uint32(mP)+uint32(_consts[106]))) = gU
	goto bC
fa:
	e4 = base.I32_trunc_sat_f64_s(gV)
	if e4 != 0 {
		goto l8
	}
	if ca != 4 {
		goto bD
	}
l8:
	tC = *(*int32)(unsafe.Add(a, _consts[40]))
	if ca&-129 != 67 {
		goto l9
	}
	if uint32(e4) < uint32(tC) {
		goto bD
	}
l9:
	if e4 < 1 {
		goto ma
	}
	if !(uint32(e4) < uint32(tC)) {
	}
ma:
	DO = 0
	mQ = *(*int32)(unsafe.Add(a, _consts[102]))
	mR = *(*int32)(unsafe.Add(a, _consts[103]))
	if mR != 16 {
		goto mb
	}
	cb = mQ << 4
	DP = 0
	*(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[104]))) = DP
	DQ = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[105]))) = ca
	Nq = *(*float64)(unsafe.Add(a, uint32(cb)+uint32(_consts[106])))
	*(*float64)(unsafe.Add(a, uint32(cb)+uint32(_consts[106]))) = gV
	*(*int32)(unsafe.Add(a, _consts[102])) = (mQ + 1) & 15
	Fn1998(m, Nq, DQ)
	a = m.M
	goto dk
bD:
	goto dk
mb:
	DR = 0
	*(*int32)(unsafe.Add(a, _consts[103])) = mR + 1
	mS = (mQ + mR) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(mS)+uint32(_consts[104]))) = DR
	*(*int32)(unsafe.Add(a, uint32(mS)+uint32(_consts[105]))) = ca
	*(*float64)(unsafe.Add(a, uint32(mS)+uint32(_consts[106]))) = gV
	goto bD
fb:
	e5 = base.I32_trunc_sat_f64_s(gW)
	if e5 != 0 {
		goto mc
	}
	if cc != 4 {
		goto bE
	}
mc:
	tD = *(*int32)(unsafe.Add(a, _consts[40]))
	if cc&-129 != 67 {
		goto md
	}
	if uint32(e5) < uint32(tD) {
		goto bE
	}
md:
	if e5 < 1 {
		goto me
	}
	if !(uint32(e5) < uint32(tD)) {
	}
me:
	DU = 0
	mT = *(*int32)(unsafe.Add(a, _consts[102]))
	mU = *(*int32)(unsafe.Add(a, _consts[103]))
	if mU != 16 {
		goto mf
	}
	cd = mT << 4
	DV = 0
	*(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[104]))) = DV
	DW = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[105]))) = cc
	Nr = *(*float64)(unsafe.Add(a, uint32(cd)+uint32(_consts[106])))
	*(*float64)(unsafe.Add(a, uint32(cd)+uint32(_consts[106]))) = gW
	*(*int32)(unsafe.Add(a, _consts[102])) = (mT + 1) & 15
	Fn1998(m, Nr, DW)
	a = m.M
	goto dl
bE:
	goto dl
mf:
	DX = 0
	*(*int32)(unsafe.Add(a, _consts[103])) = mU + 1
	mV = (mT + mU) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(mV)+uint32(_consts[104]))) = DX
	*(*int32)(unsafe.Add(a, uint32(mV)+uint32(_consts[105]))) = cc
	*(*float64)(unsafe.Add(a, uint32(mV)+uint32(_consts[106]))) = gW
	goto bE
fc:
	e6 = base.I32_trunc_sat_f64_s(gX)
	if e6 != 0 {
		goto mg
	}
	if ce != 4 {
		goto bF
	}
mg:
	tE = *(*int32)(unsafe.Add(a, _consts[40]))
	if ce&-129 != 67 {
		goto mh
	}
	if uint32(e6) < uint32(tE) {
		goto bF
	}
mh:
	if e6 < 1 {
		goto mi
	}
	if !(uint32(e6) < uint32(tE)) {
	}
mi:
	D0 = 0
	mW = *(*int32)(unsafe.Add(a, _consts[102]))
	mX = *(*int32)(unsafe.Add(a, _consts[103]))
	if mX != 16 {
		goto mj
	}
	cf = mW << 4
	D1 = 0
	*(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[104]))) = D1
	D2 = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[105]))) = ce
	Ns = *(*float64)(unsafe.Add(a, uint32(cf)+uint32(_consts[106])))
	*(*float64)(unsafe.Add(a, uint32(cf)+uint32(_consts[106]))) = gX
	*(*int32)(unsafe.Add(a, _consts[102])) = (mW + 1) & 15
	Fn1998(m, Ns, D2)
	a = m.M
	goto dm
bF:
	goto dm
mj:
	D3 = 0
	*(*int32)(unsafe.Add(a, _consts[103])) = mX + 1
	mY = (mW + mX) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(mY)+uint32(_consts[104]))) = D3
	*(*int32)(unsafe.Add(a, uint32(mY)+uint32(_consts[105]))) = ce
	*(*float64)(unsafe.Add(a, uint32(mY)+uint32(_consts[106]))) = gX
	goto bF
fd:
	m0 = base.I32_trunc_sat_f64_s(gY)
	if m0 != 0 {
		goto mk
	}
ml:
	goto j
mk:
	D6 = *(*int32)(unsafe.Add(a, _consts[40]))
	if m0 < 1 {
		goto mm
	}
	if !(uint32(m0) < uint32(D6)) {
	}
mm:
	D7 = 0
	m1 = *(*int32)(unsafe.Add(a, _consts[102]))
	m2 = *(*int32)(unsafe.Add(a, _consts[103]))
	if m2 == 16 {
		cg = m1 << 4
		D8 = 0
		*(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[104]))) = D8
		D9 = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[105])))
		*(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[105]))) = mZ
		Nt = *(*float64)(unsafe.Add(a, uint32(cg)+uint32(_consts[106])))
		*(*float64)(unsafe.Add(a, uint32(cg)+uint32(_consts[106]))) = gY
		*(*int32)(unsafe.Add(a, _consts[102])) = (m1 + 1) & 15
		Fn1998(m, Nt, D9)
		a = m.M
		goto j
	}
	Ea = 0
	*(*int32)(unsafe.Add(a, _consts[103])) = m2 + 1
	m3 = (m1 + m2) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(m3)+uint32(_consts[104]))) = Ea
	*(*int32)(unsafe.Add(a, uint32(m3)+uint32(_consts[105]))) = mZ
	*(*float64)(unsafe.Add(a, uint32(m3)+uint32(_consts[106]))) = gY
	goto ml
fe:
	e7 = base.I32_trunc_sat_f64_s(gZ)
	if e7 != 0 {
		goto mn
	}
	if ch != 4 {
		goto bG
	}
mn:
	tG = *(*int32)(unsafe.Add(a, _consts[40]))
	if ch&-129 != 67 {
		goto mo
	}
	if uint32(e7) < uint32(tG) {
		goto bG
	}
mo:
	if e7 < 1 {
		goto mp
	}
	if !(uint32(e7) < uint32(tG)) {
	}
mp:
	Ed = 0
	m4 = *(*int32)(unsafe.Add(a, _consts[102]))
	m5 = *(*int32)(unsafe.Add(a, _consts[103]))
	if m5 != 16 {
		goto mq
	}
	ci = m4 << 4
	Ee = 0
	*(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[104]))) = Ee
	Ef = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[105]))) = ch
	Nu = *(*float64)(unsafe.Add(a, uint32(ci)+uint32(_consts[106])))
	*(*float64)(unsafe.Add(a, uint32(ci)+uint32(_consts[106]))) = gZ
	*(*int32)(unsafe.Add(a, _consts[102])) = (m4 + 1) & 15
	Fn1998(m, Nu, Ef)
	a = m.M
	goto dn
bG:
	goto dn
mq:
	Eg = 0
	*(*int32)(unsafe.Add(a, _consts[103])) = m5 + 1
	m6 = (m4 + m5) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(m6)+uint32(_consts[104]))) = Eg
	*(*int32)(unsafe.Add(a, uint32(m6)+uint32(_consts[105]))) = ch
	*(*float64)(unsafe.Add(a, uint32(m6)+uint32(_consts[106]))) = gZ
	goto bG
ff:
	e8 = base.I32_trunc_sat_f64_s(g0)
	if e8 != 0 {
		goto mr
	}
	if cj != 4 {
		goto bH
	}
mr:
	tH = *(*int32)(unsafe.Add(a, _consts[40]))
	if cj&-129 != 67 {
		goto ms
	}
	if uint32(e8) < uint32(tH) {
		goto bH
	}
ms:
	if e8 < 1 {
		goto mt
	}
	if !(uint32(e8) < uint32(tH)) {
	}
mt:
	Ej = 0
	m7 = *(*int32)(unsafe.Add(a, _consts[102]))
	m8 = *(*int32)(unsafe.Add(a, _consts[103]))
	if m8 != 16 {
		goto mu
	}
	ck = m7 << 4
	Ek = 0
	*(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[104]))) = Ek
	El = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[105]))) = cj
	Nv = *(*float64)(unsafe.Add(a, uint32(ck)+uint32(_consts[106])))
	*(*float64)(unsafe.Add(a, uint32(ck)+uint32(_consts[106]))) = g0
	*(*int32)(unsafe.Add(a, _consts[102])) = (m7 + 1) & 15
	Fn1998(m, Nv, El)
	a = m.M
	goto do
bH:
	goto do
mu:
	Em = 0
	*(*int32)(unsafe.Add(a, _consts[103])) = m8 + 1
	m9 = (m7 + m8) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(m9)+uint32(_consts[104]))) = Em
	*(*int32)(unsafe.Add(a, uint32(m9)+uint32(_consts[105]))) = cj
	*(*float64)(unsafe.Add(a, uint32(m9)+uint32(_consts[106]))) = g0
	goto bH
fg:
	e9 = base.I32_trunc_sat_f64_s(g1)
	if e9 != 0 {
		goto mv
	}
	if cl != 4 {
		goto bI
	}
mv:
	tI = *(*int32)(unsafe.Add(a, _consts[40]))
	if cl&-129 != 67 {
		goto mw
	}
	if uint32(e9) < uint32(tI) {
		goto bI
	}
mw:
	if e9 < 1 {
		goto mx
	}
	if !(uint32(e9) < uint32(tI)) {
	}
mx:
	Ep = 0
	na = *(*int32)(unsafe.Add(a, _consts[102]))
	nb = *(*int32)(unsafe.Add(a, _consts[103]))
	if nb != 16 {
		goto my
	}
	cm = na << 4
	Eq = 0
	*(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[104]))) = Eq
	Er = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[105]))) = cl
	Nw = *(*float64)(unsafe.Add(a, uint32(cm)+uint32(_consts[106])))
	*(*float64)(unsafe.Add(a, uint32(cm)+uint32(_consts[106]))) = g1
	*(*int32)(unsafe.Add(a, _consts[102])) = (na + 1) & 15
	Fn1998(m, Nw, Er)
	a = m.M
	goto dp
bI:
	goto dp
my:
	Es = 0
	*(*int32)(unsafe.Add(a, _consts[103])) = nb + 1
	nc = (na + nb) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(nc)+uint32(_consts[104]))) = Es
	*(*int32)(unsafe.Add(a, uint32(nc)+uint32(_consts[105]))) = cl
	*(*float64)(unsafe.Add(a, uint32(nc)+uint32(_consts[106]))) = g1
	goto bI
fh:
	fa = base.I32_trunc_sat_f64_s(g2)
	if fa != 0 {
		goto mz
	}
	if cn != 4 {
		goto bJ
	}
mz:
	tJ = *(*int32)(unsafe.Add(a, _consts[40]))
	if cn&-129 != 67 {
		goto mA
	}
	if uint32(fa) < uint32(tJ) {
		goto bJ
	}
mA:
	if fa < 1 {
		goto mB
	}
	if !(uint32(fa) < uint32(tJ)) {
	}
mB:
	Ev = 0
	nd = *(*int32)(unsafe.Add(a, _consts[102]))
	ne = *(*int32)(unsafe.Add(a, _consts[103]))
	if ne != 16 {
		goto mC
	}
	co = nd << 4
	Ew = 0
	*(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[104]))) = Ew
	Ex = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[105]))) = cn
	Nx = *(*float64)(unsafe.Add(a, uint32(co)+uint32(_consts[106])))
	*(*float64)(unsafe.Add(a, uint32(co)+uint32(_consts[106]))) = g2
	*(*int32)(unsafe.Add(a, _consts[102])) = (nd + 1) & 15
	Fn1998(m, Nx, Ex)
	a = m.M
	goto dq
bJ:
	goto dq
mC:
	Ey = 0
	*(*int32)(unsafe.Add(a, _consts[103])) = ne + 1
	nf = (nd + ne) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(nf)+uint32(_consts[104]))) = Ey
	*(*int32)(unsafe.Add(a, uint32(nf)+uint32(_consts[105]))) = cn
	*(*float64)(unsafe.Add(a, uint32(nf)+uint32(_consts[106]))) = g2
	goto bJ
fi:
	nh = base.I32_trunc_sat_f64_s(g3)
	if nh != 0 {
		goto mD
	}
mE:
	goto k
mD:
	EB = *(*int32)(unsafe.Add(a, _consts[40]))
	if nh < 1 {
		goto mF
	}
	if !(uint32(nh) < uint32(EB)) {
	}
mF:
	EC = 0
	ni = *(*int32)(unsafe.Add(a, _consts[102]))
	nj = *(*int32)(unsafe.Add(a, _consts[103]))
	if nj == 16 {
		cp = ni << 4
		ED = 0
		*(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[104]))) = ED
		EE = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[105])))
		*(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[105]))) = ng
		Ny = *(*float64)(unsafe.Add(a, uint32(cp)+uint32(_consts[106])))
		*(*float64)(unsafe.Add(a, uint32(cp)+uint32(_consts[106]))) = g3
		*(*int32)(unsafe.Add(a, _consts[102])) = (ni + 1) & 15
		Fn1998(m, Ny, EE)
		a = m.M
		goto k
	}
	EF = 0
	*(*int32)(unsafe.Add(a, _consts[103])) = nj + 1
	nk = (ni + nj) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(nk)+uint32(_consts[104]))) = EF
	*(*int32)(unsafe.Add(a, uint32(nk)+uint32(_consts[105]))) = ng
	*(*float64)(unsafe.Add(a, uint32(nk)+uint32(_consts[106]))) = g3
	goto mE
fj:
	fb = base.I32_trunc_sat_f64_s(g4)
	if fb != 0 {
		goto mG
	}
	if cq != 4 {
		goto bK
	}
mG:
	tL = *(*int32)(unsafe.Add(a, _consts[40]))
	if cq&-129 != 67 {
		goto mH
	}
	if uint32(fb) < uint32(tL) {
		goto bK
	}
mH:
	if fb < 1 {
		goto mI
	}
	if !(uint32(fb) < uint32(tL)) {
	}
mI:
	EI = 0
	nl = *(*int32)(unsafe.Add(a, _consts[102]))
	nm = *(*int32)(unsafe.Add(a, _consts[103]))
	if nm != 16 {
		goto mJ
	}
	cr = nl << 4
	EJ = 0
	*(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[104]))) = EJ
	EK = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[105]))) = cq
	Nz = *(*float64)(unsafe.Add(a, uint32(cr)+uint32(_consts[106])))
	*(*float64)(unsafe.Add(a, uint32(cr)+uint32(_consts[106]))) = g4
	*(*int32)(unsafe.Add(a, _consts[102])) = (nl + 1) & 15
	Fn1998(m, Nz, EK)
	a = m.M
	goto dr
bK:
	goto dr
mJ:
	EL = 0
	*(*int32)(unsafe.Add(a, _consts[103])) = nm + 1
	nn = (nl + nm) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(nn)+uint32(_consts[104]))) = EL
	*(*int32)(unsafe.Add(a, uint32(nn)+uint32(_consts[105]))) = cq
	*(*float64)(unsafe.Add(a, uint32(nn)+uint32(_consts[106]))) = g4
	goto bK
fk:
	fc = base.I32_trunc_sat_f64_s(g5)
	if fc != 0 {
		goto mK
	}
	if cs != 4 {
		goto bL
	}
mK:
	tM = *(*int32)(unsafe.Add(a, _consts[40]))
	if cs&-129 != 67 {
		goto mL
	}
	if uint32(fc) < uint32(tM) {
		goto bL
	}
mL:
	if fc < 1 {
		goto mM
	}
	if !(uint32(fc) < uint32(tM)) {
	}
mM:
	EO = 0
	no = *(*int32)(unsafe.Add(a, _consts[102]))
	np = *(*int32)(unsafe.Add(a, _consts[103]))
	if np != 16 {
		goto mN
	}
	ct = no << 4
	EP = 0
	*(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[104]))) = EP
	EQ = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[105]))) = cs
	NA = *(*float64)(unsafe.Add(a, uint32(ct)+uint32(_consts[106])))
	*(*float64)(unsafe.Add(a, uint32(ct)+uint32(_consts[106]))) = g5
	*(*int32)(unsafe.Add(a, _consts[102])) = (no + 1) & 15
	Fn1998(m, NA, EQ)
	a = m.M
	goto ds
bL:
	goto ds
mN:
	ER = 0
	*(*int32)(unsafe.Add(a, _consts[103])) = np + 1
	nq = (no + np) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(nq)+uint32(_consts[104]))) = ER
	*(*int32)(unsafe.Add(a, uint32(nq)+uint32(_consts[105]))) = cs
	*(*float64)(unsafe.Add(a, uint32(nq)+uint32(_consts[106]))) = g5
	goto bL
fl:
	fd = base.I32_trunc_sat_f64_s(g6)
	if fd != 0 {
		goto mO
	}
	if cu != 4 {
		goto bM
	}
mO:
	tN = *(*int32)(unsafe.Add(a, _consts[40]))
	if cu&-129 != 67 {
		goto mP
	}
	if uint32(fd) < uint32(tN) {
		goto bM
	}
mP:
	if fd < 1 {
		goto mQ
	}
	if !(uint32(fd) < uint32(tN)) {
	}
mQ:
	EU = 0
	nr = *(*int32)(unsafe.Add(a, _consts[102]))
	ns = *(*int32)(unsafe.Add(a, _consts[103]))
	if ns != 16 {
		goto mR
	}
	cv = nr << 4
	EV = 0
	*(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[104]))) = EV
	EW = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[105]))) = cu
	NB = *(*float64)(unsafe.Add(a, uint32(cv)+uint32(_consts[106])))
	*(*float64)(unsafe.Add(a, uint32(cv)+uint32(_consts[106]))) = g6
	*(*int32)(unsafe.Add(a, _consts[102])) = (nr + 1) & 15
	Fn1998(m, NB, EW)
	a = m.M
	goto dt
bM:
	goto dt
mR:
	EX = 0
	*(*int32)(unsafe.Add(a, _consts[103])) = ns + 1
	nt = (nr + ns) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(nt)+uint32(_consts[104]))) = EX
	*(*int32)(unsafe.Add(a, uint32(nt)+uint32(_consts[105]))) = cu
	*(*float64)(unsafe.Add(a, uint32(nt)+uint32(_consts[106]))) = g6
	goto bM
fm:
	nv = base.I32_trunc_sat_f64_s(g7)
	if nv != 0 {
		goto mS
	}
mT:
	goto l
mS:
	E0 = *(*int32)(unsafe.Add(a, _consts[40]))
	if nv < 1 {
		goto mU
	}
	if !(uint32(nv) < uint32(E0)) {
	}
mU:
	E1 = 0
	nw = *(*int32)(unsafe.Add(a, _consts[102]))
	nx = *(*int32)(unsafe.Add(a, _consts[103]))
	if nx == 16 {
		cw = nw << 4
		E2 = 0
		*(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[104]))) = E2
		E3 = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[105])))
		*(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[105]))) = nu
		NC = *(*float64)(unsafe.Add(a, uint32(cw)+uint32(_consts[106])))
		*(*float64)(unsafe.Add(a, uint32(cw)+uint32(_consts[106]))) = g7
		*(*int32)(unsafe.Add(a, _consts[102])) = (nw + 1) & 15
		Fn1998(m, NC, E3)
		a = m.M
		goto l
	}
	E4 = 0
	*(*int32)(unsafe.Add(a, _consts[103])) = nx + 1
	ny = (nw + nx) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(ny)+uint32(_consts[104]))) = E4
	*(*int32)(unsafe.Add(a, uint32(ny)+uint32(_consts[105]))) = nu
	*(*float64)(unsafe.Add(a, uint32(ny)+uint32(_consts[106]))) = g7
	goto mT
fn:
	fe = base.I32_trunc_sat_f64_s(g8)
	if fe != 0 {
		goto mV
	}
	if cx != 4 {
		goto bN
	}
mV:
	tP = *(*int32)(unsafe.Add(a, _consts[40]))
	if cx&-129 != 67 {
		goto mW
	}
	if uint32(fe) < uint32(tP) {
		goto bN
	}
mW:
	if fe < 1 {
		goto mX
	}
	if !(uint32(fe) < uint32(tP)) {
	}
mX:
	E7 = 0
	nz = *(*int32)(unsafe.Add(a, _consts[102]))
	nA = *(*int32)(unsafe.Add(a, _consts[103]))
	if nA != 16 {
		goto mY
	}
	cy = nz << 4
	E8 = 0
	*(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[104]))) = E8
	E9 = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[105]))) = cx
	ND = *(*float64)(unsafe.Add(a, uint32(cy)+uint32(_consts[106])))
	*(*float64)(unsafe.Add(a, uint32(cy)+uint32(_consts[106]))) = g8
	*(*int32)(unsafe.Add(a, _consts[102])) = (nz + 1) & 15
	Fn1998(m, ND, E9)
	a = m.M
	goto du
bN:
	goto du
mY:
	Fa = 0
	*(*int32)(unsafe.Add(a, _consts[103])) = nA + 1
	nB = (nz + nA) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(nB)+uint32(_consts[104]))) = Fa
	*(*int32)(unsafe.Add(a, uint32(nB)+uint32(_consts[105]))) = cx
	*(*float64)(unsafe.Add(a, uint32(nB)+uint32(_consts[106]))) = g8
	goto bN
fo:
	nD = base.I32_trunc_sat_f64_s(g9)
	if nD != 0 {
		goto mZ
	}
m0:
	goto m
mZ:
	Fd = *(*int32)(unsafe.Add(a, _consts[40]))
	if nD < 1 {
		goto m1
	}
	if !(uint32(nD) < uint32(Fd)) {
	}
m1:
	Fe = 0
	nE = *(*int32)(unsafe.Add(a, _consts[102]))
	nF = *(*int32)(unsafe.Add(a, _consts[103]))
	if nF == 16 {
		cz = nE << 4
		Ff = 0
		*(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[104]))) = Ff
		Fg = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[105])))
		*(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[105]))) = nC
		NE = *(*float64)(unsafe.Add(a, uint32(cz)+uint32(_consts[106])))
		*(*float64)(unsafe.Add(a, uint32(cz)+uint32(_consts[106]))) = g9
		*(*int32)(unsafe.Add(a, _consts[102])) = (nE + 1) & 15
		Fn1998(m, NE, Fg)
		a = m.M
		goto m
	}
	Fh = 0
	*(*int32)(unsafe.Add(a, _consts[103])) = nF + 1
	nG = (nE + nF) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(nG)+uint32(_consts[104]))) = Fh
	*(*int32)(unsafe.Add(a, uint32(nG)+uint32(_consts[105]))) = nC
	*(*float64)(unsafe.Add(a, uint32(nG)+uint32(_consts[106]))) = g9
	goto m0
fp:
	nI = base.I32_trunc_sat_f64_s(ha)
	if nI != 0 {
		goto m2
	}
m3:
	goto n
m2:
	Fk = *(*int32)(unsafe.Add(a, _consts[40]))
	if nI < 1 {
		goto m4
	}
	if !(uint32(nI) < uint32(Fk)) {
	}
m4:
	Fl = 0
	nJ = *(*int32)(unsafe.Add(a, _consts[102]))
	nK = *(*int32)(unsafe.Add(a, _consts[103]))
	if nK == 16 {
		cA = nJ << 4
		Fm = 0
		*(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[104]))) = Fm
		Fn = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[105])))
		*(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[105]))) = nH
		NF = *(*float64)(unsafe.Add(a, uint32(cA)+uint32(_consts[106])))
		*(*float64)(unsafe.Add(a, uint32(cA)+uint32(_consts[106]))) = ha
		*(*int32)(unsafe.Add(a, _consts[102])) = (nJ + 1) & 15
		Fn1998(m, NF, Fn)
		a = m.M
		goto n
	}
	Fo = 0
	*(*int32)(unsafe.Add(a, _consts[103])) = nK + 1
	nL = (nJ + nK) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(nL)+uint32(_consts[104]))) = Fo
	*(*int32)(unsafe.Add(a, uint32(nL)+uint32(_consts[105]))) = nH
	*(*float64)(unsafe.Add(a, uint32(nL)+uint32(_consts[106]))) = ha
	goto m3
fq:
	ff = base.I32_trunc_sat_f64_s(hb)
	if ff != 0 {
		goto m5
	}
	if cB != 4 {
		goto bO
	}
m5:
	tS = *(*int32)(unsafe.Add(a, _consts[40]))
	if cB&-129 != 67 {
		goto m6
	}
	if uint32(ff) < uint32(tS) {
		goto bO
	}
m6:
	if ff < 1 {
		goto m7
	}
	if !(uint32(ff) < uint32(tS)) {
	}
m7:
	Fr = 0
	nM = *(*int32)(unsafe.Add(a, _consts[102]))
	nN = *(*int32)(unsafe.Add(a, _consts[103]))
	if nN != 16 {
		goto m8
	}
	cC = nM << 4
	Fs = 0
	*(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[104]))) = Fs
	Ft = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[105]))) = cB
	NG = *(*float64)(unsafe.Add(a, uint32(cC)+uint32(_consts[106])))
	*(*float64)(unsafe.Add(a, uint32(cC)+uint32(_consts[106]))) = hb
	*(*int32)(unsafe.Add(a, _consts[102])) = (nM + 1) & 15
	Fn1998(m, NG, Ft)
	a = m.M
	goto dv
bO:
	goto dv
m8:
	Fu = 0
	*(*int32)(unsafe.Add(a, _consts[103])) = nN + 1
	nO = (nM + nN) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(nO)+uint32(_consts[104]))) = Fu
	*(*int32)(unsafe.Add(a, uint32(nO)+uint32(_consts[105]))) = cB
	*(*float64)(unsafe.Add(a, uint32(nO)+uint32(_consts[106]))) = hb
	goto bO
fr:
	nQ = base.I32_trunc_sat_f64_s(hc)
	if nQ != 0 {
		goto m9
	}
na:
	goto o
m9:
	Fx = *(*int32)(unsafe.Add(a, _consts[40]))
	if nQ < 1 {
		goto nb
	}
	if !(uint32(nQ) < uint32(Fx)) {
	}
nb:
	Fy = 0
	nR = *(*int32)(unsafe.Add(a, _consts[102]))
	nS = *(*int32)(unsafe.Add(a, _consts[103]))
	if nS == 16 {
		cD = nR << 4
		Fz = 0
		*(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[104]))) = Fz
		FA = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[105])))
		*(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[105]))) = nP
		NH = *(*float64)(unsafe.Add(a, uint32(cD)+uint32(_consts[106])))
		*(*float64)(unsafe.Add(a, uint32(cD)+uint32(_consts[106]))) = hc
		*(*int32)(unsafe.Add(a, _consts[102])) = (nR + 1) & 15
		Fn1998(m, NH, FA)
		a = m.M
		goto o
	}
	FB = 0
	*(*int32)(unsafe.Add(a, _consts[103])) = nS + 1
	nT = (nR + nS) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(nT)+uint32(_consts[104]))) = FB
	*(*int32)(unsafe.Add(a, uint32(nT)+uint32(_consts[105]))) = nP
	*(*float64)(unsafe.Add(a, uint32(nT)+uint32(_consts[106]))) = hc
	goto na
fs:
	nV = base.I32_trunc_sat_f64_s(hd)
	if nV != 0 {
		goto nc
	}
nd:
	goto p
nc:
	FE = *(*int32)(unsafe.Add(a, _consts[40]))
	if nV < 1 {
		goto ne
	}
	if !(uint32(nV) < uint32(FE)) {
	}
ne:
	FF = 0
	nW = *(*int32)(unsafe.Add(a, _consts[102]))
	nX = *(*int32)(unsafe.Add(a, _consts[103]))
	if nX == 16 {
		cE = nW << 4
		FG = 0
		*(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[104]))) = FG
		FH = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[105])))
		*(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[105]))) = nU
		NI = *(*float64)(unsafe.Add(a, uint32(cE)+uint32(_consts[106])))
		*(*float64)(unsafe.Add(a, uint32(cE)+uint32(_consts[106]))) = hd
		*(*int32)(unsafe.Add(a, _consts[102])) = (nW + 1) & 15
		Fn1998(m, NI, FH)
		a = m.M
		goto p
	}
	FI = 0
	*(*int32)(unsafe.Add(a, _consts[103])) = nX + 1
	nY = (nW + nX) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(nY)+uint32(_consts[104]))) = FI
	*(*int32)(unsafe.Add(a, uint32(nY)+uint32(_consts[105]))) = nU
	*(*float64)(unsafe.Add(a, uint32(nY)+uint32(_consts[106]))) = hd
	goto nd
ft:
	n0 = base.I32_trunc_sat_f64_s(he)
	if n0 != 0 {
		goto nf
	}
ng:
	goto q
nf:
	FL = *(*int32)(unsafe.Add(a, _consts[40]))
	if n0 < 1 {
		goto nh
	}
	if !(uint32(n0) < uint32(FL)) {
	}
nh:
	FM = 0
	n1 = *(*int32)(unsafe.Add(a, _consts[102]))
	n2 = *(*int32)(unsafe.Add(a, _consts[103]))
	if n2 == 16 {
		cF = n1 << 4
		FN = 0
		*(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[104]))) = FN
		FO = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[105])))
		*(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[105]))) = nZ
		NJ = *(*float64)(unsafe.Add(a, uint32(cF)+uint32(_consts[106])))
		*(*float64)(unsafe.Add(a, uint32(cF)+uint32(_consts[106]))) = he
		*(*int32)(unsafe.Add(a, _consts[102])) = (n1 + 1) & 15
		Fn1998(m, NJ, FO)
		a = m.M
		goto q
	}
	FP = 0
	*(*int32)(unsafe.Add(a, _consts[103])) = n2 + 1
	n3 = (n1 + n2) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(n3)+uint32(_consts[104]))) = FP
	*(*int32)(unsafe.Add(a, uint32(n3)+uint32(_consts[105]))) = nZ
	*(*float64)(unsafe.Add(a, uint32(n3)+uint32(_consts[106]))) = he
	goto ng
fu:
	n5 = base.I32_trunc_sat_f64_s(hf)
	if n5 != 0 {
		goto ni
	}
nj:
	goto r
ni:
	FS = *(*int32)(unsafe.Add(a, _consts[40]))
	if n5 < 1 {
		goto nk
	}
	if !(uint32(n5) < uint32(FS)) {
	}
nk:
	FT = 0
	n6 = *(*int32)(unsafe.Add(a, _consts[102]))
	n7 = *(*int32)(unsafe.Add(a, _consts[103]))
	if n7 == 16 {
		cG = n6 << 4
		FU = 0
		*(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[104]))) = FU
		FV = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[105])))
		*(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[105]))) = n4
		NK = *(*float64)(unsafe.Add(a, uint32(cG)+uint32(_consts[106])))
		*(*float64)(unsafe.Add(a, uint32(cG)+uint32(_consts[106]))) = hf
		*(*int32)(unsafe.Add(a, _consts[102])) = (n6 + 1) & 15
		Fn1998(m, NK, FV)
		a = m.M
		goto r
	}
	FW = 0
	*(*int32)(unsafe.Add(a, _consts[103])) = n7 + 1
	n8 = (n6 + n7) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(n8)+uint32(_consts[104]))) = FW
	*(*int32)(unsafe.Add(a, uint32(n8)+uint32(_consts[105]))) = n4
	*(*float64)(unsafe.Add(a, uint32(n8)+uint32(_consts[106]))) = hf
	goto nj
fv:
	oa = base.I32_trunc_sat_f64_s(hg)
	if oa != 0 {
		goto nl
	}
nm:
	goto s
nl:
	FZ = *(*int32)(unsafe.Add(a, _consts[40]))
	if oa < 1 {
		goto nn
	}
	if !(uint32(oa) < uint32(FZ)) {
	}
nn:
	F0 = 0
	ob = *(*int32)(unsafe.Add(a, _consts[102]))
	oc = *(*int32)(unsafe.Add(a, _consts[103]))
	if oc == 16 {
		cH = ob << 4
		F1 = 0
		*(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[104]))) = F1
		F2 = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[105])))
		*(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[105]))) = n9
		NL = *(*float64)(unsafe.Add(a, uint32(cH)+uint32(_consts[106])))
		*(*float64)(unsafe.Add(a, uint32(cH)+uint32(_consts[106]))) = hg
		*(*int32)(unsafe.Add(a, _consts[102])) = (ob + 1) & 15
		Fn1998(m, NL, F2)
		a = m.M
		goto s
	}
	F3 = 0
	*(*int32)(unsafe.Add(a, _consts[103])) = oc + 1
	od = (ob + oc) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(od)+uint32(_consts[104]))) = F3
	*(*int32)(unsafe.Add(a, uint32(od)+uint32(_consts[105]))) = n9
	*(*float64)(unsafe.Add(a, uint32(od)+uint32(_consts[106]))) = hg
	goto nm
fw:
	of = base.I32_trunc_sat_f64_s(hh)
	if of != 0 {
		goto no
	}
np:
	goto t
no:
	F6 = *(*int32)(unsafe.Add(a, _consts[40]))
	if of < 1 {
		goto nq
	}
	if !(uint32(of) < uint32(F6)) {
	}
nq:
	F7 = 0
	og = *(*int32)(unsafe.Add(a, _consts[102]))
	oh = *(*int32)(unsafe.Add(a, _consts[103]))
	if oh == 16 {
		cI = og << 4
		F8 = 0
		*(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[104]))) = F8
		F9 = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[105])))
		*(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[105]))) = oe
		NM = *(*float64)(unsafe.Add(a, uint32(cI)+uint32(_consts[106])))
		*(*float64)(unsafe.Add(a, uint32(cI)+uint32(_consts[106]))) = hh
		*(*int32)(unsafe.Add(a, _consts[102])) = (og + 1) & 15
		Fn1998(m, NM, F9)
		a = m.M
		goto t
	}
	Ga = 0
	*(*int32)(unsafe.Add(a, _consts[103])) = oh + 1
	oi = (og + oh) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(oi)+uint32(_consts[104]))) = Ga
	*(*int32)(unsafe.Add(a, uint32(oi)+uint32(_consts[105]))) = oe
	*(*float64)(unsafe.Add(a, uint32(oi)+uint32(_consts[106]))) = hh
	goto np
fx:
	ok = base.I32_trunc_sat_f64_s(hi)
	if ok != 0 {
		goto nr
	}
ns:
	goto u
nr:
	Gd = *(*int32)(unsafe.Add(a, _consts[40]))
	if ok < 1 {
		goto nt
	}
	if !(uint32(ok) < uint32(Gd)) {
	}
nt:
	Ge = 0
	ol = *(*int32)(unsafe.Add(a, _consts[102]))
	om = *(*int32)(unsafe.Add(a, _consts[103]))
	if om == 16 {
		cJ = ol << 4
		Gf = 0
		*(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[104]))) = Gf
		Gg = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[105])))
		*(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[105]))) = oj
		NN = *(*float64)(unsafe.Add(a, uint32(cJ)+uint32(_consts[106])))
		*(*float64)(unsafe.Add(a, uint32(cJ)+uint32(_consts[106]))) = hi
		*(*int32)(unsafe.Add(a, _consts[102])) = (ol + 1) & 15
		Fn1998(m, NN, Gg)
		a = m.M
		goto u
	}
	Gh = 0
	*(*int32)(unsafe.Add(a, _consts[103])) = om + 1
	on = (ol + om) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(on)+uint32(_consts[104]))) = Gh
	*(*int32)(unsafe.Add(a, uint32(on)+uint32(_consts[105]))) = oj
	*(*float64)(unsafe.Add(a, uint32(on)+uint32(_consts[106]))) = hi
	goto ns
fy:
	op = base.I32_trunc_sat_f64_s(hj)
	if op != 0 {
		goto nu
	}
nv:
	goto v
nu:
	Gk = *(*int32)(unsafe.Add(a, _consts[40]))
	if op < 1 {
		goto nw
	}
	if !(uint32(op) < uint32(Gk)) {
	}
nw:
	Gl = 0
	oq = *(*int32)(unsafe.Add(a, _consts[102]))
	or = *(*int32)(unsafe.Add(a, _consts[103]))
	if or == 16 {
		cK = oq << 4
		Gm = 0
		*(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[104]))) = Gm
		Gn = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[105])))
		*(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[105]))) = oo
		NO = *(*float64)(unsafe.Add(a, uint32(cK)+uint32(_consts[106])))
		*(*float64)(unsafe.Add(a, uint32(cK)+uint32(_consts[106]))) = hj
		*(*int32)(unsafe.Add(a, _consts[102])) = (oq + 1) & 15
		Fn1998(m, NO, Gn)
		a = m.M
		goto v
	}
	Go = 0
	*(*int32)(unsafe.Add(a, _consts[103])) = or + 1
	os = (oq + or) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(os)+uint32(_consts[104]))) = Go
	*(*int32)(unsafe.Add(a, uint32(os)+uint32(_consts[105]))) = oo
	*(*float64)(unsafe.Add(a, uint32(os)+uint32(_consts[106]))) = hj
	goto nv
fz:
	ou = base.I32_trunc_sat_f64_s(hk)
	if ou != 0 {
		goto nx
	}
ny:
	goto w
nx:
	Gr = *(*int32)(unsafe.Add(a, _consts[40]))
	if ou < 1 {
		goto nz
	}
	if !(uint32(ou) < uint32(Gr)) {
	}
nz:
	Gs = 0
	ov = *(*int32)(unsafe.Add(a, _consts[102]))
	ow = *(*int32)(unsafe.Add(a, _consts[103]))
	if ow == 16 {
		cL = ov << 4
		Gt = 0
		*(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[104]))) = Gt
		Gu = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[105])))
		*(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[105]))) = ot
		NP = *(*float64)(unsafe.Add(a, uint32(cL)+uint32(_consts[106])))
		*(*float64)(unsafe.Add(a, uint32(cL)+uint32(_consts[106]))) = hk
		*(*int32)(unsafe.Add(a, _consts[102])) = (ov + 1) & 15
		Fn1998(m, NP, Gu)
		a = m.M
		goto w
	}
	Gv = 0
	*(*int32)(unsafe.Add(a, _consts[103])) = ow + 1
	ox = (ov + ow) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(ox)+uint32(_consts[104]))) = Gv
	*(*int32)(unsafe.Add(a, uint32(ox)+uint32(_consts[105]))) = ot
	*(*float64)(unsafe.Add(a, uint32(ox)+uint32(_consts[106]))) = hk
	goto ny
fA:
	oz = base.I32_trunc_sat_f64_s(hl)
	if oz != 0 {
		goto nA
	}
nB:
	goto x
nA:
	Gy = *(*int32)(unsafe.Add(a, _consts[40]))
	if oz < 1 {
		goto nC
	}
	if !(uint32(oz) < uint32(Gy)) {
	}
nC:
	Gz = 0
	oA = *(*int32)(unsafe.Add(a, _consts[102]))
	oB = *(*int32)(unsafe.Add(a, _consts[103]))
	if oB == 16 {
		cM = oA << 4
		GA = 0
		*(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[104]))) = GA
		GB = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[105])))
		*(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[105]))) = oy
		NQ = *(*float64)(unsafe.Add(a, uint32(cM)+uint32(_consts[106])))
		*(*float64)(unsafe.Add(a, uint32(cM)+uint32(_consts[106]))) = hl
		*(*int32)(unsafe.Add(a, _consts[102])) = (oA + 1) & 15
		Fn1998(m, NQ, GB)
		a = m.M
		goto x
	}
	GC = 0
	*(*int32)(unsafe.Add(a, _consts[103])) = oB + 1
	oC = (oA + oB) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(oC)+uint32(_consts[104]))) = GC
	*(*int32)(unsafe.Add(a, uint32(oC)+uint32(_consts[105]))) = oy
	*(*float64)(unsafe.Add(a, uint32(oC)+uint32(_consts[106]))) = hl
	goto nB
fB:
	oE = base.I32_trunc_sat_f64_s(hm)
	if oE != 0 {
		goto nD
	}
nE:
	goto y
nD:
	GF = *(*int32)(unsafe.Add(a, _consts[40]))
	if oE < 1 {
		goto nF
	}
	if !(uint32(oE) < uint32(GF)) {
	}
nF:
	GG = 0
	oF = *(*int32)(unsafe.Add(a, _consts[102]))
	oG = *(*int32)(unsafe.Add(a, _consts[103]))
	if oG == 16 {
		cN = oF << 4
		GH = 0
		*(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[104]))) = GH
		GI = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[105])))
		*(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[105]))) = oD
		NR = *(*float64)(unsafe.Add(a, uint32(cN)+uint32(_consts[106])))
		*(*float64)(unsafe.Add(a, uint32(cN)+uint32(_consts[106]))) = hm
		*(*int32)(unsafe.Add(a, _consts[102])) = (oF + 1) & 15
		Fn1998(m, NR, GI)
		a = m.M
		goto y
	}
	GJ = 0
	*(*int32)(unsafe.Add(a, _consts[103])) = oG + 1
	oH = (oF + oG) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(oH)+uint32(_consts[104]))) = GJ
	*(*int32)(unsafe.Add(a, uint32(oH)+uint32(_consts[105]))) = oD
	*(*float64)(unsafe.Add(a, uint32(oH)+uint32(_consts[106]))) = hm
	goto nE
fC:
	oJ = base.I32_trunc_sat_f64_s(hn)
	if oJ != 0 {
		goto nG
	}
nH:
	goto z
nG:
	GM = *(*int32)(unsafe.Add(a, _consts[40]))
	if oJ < 1 {
		goto nI
	}
	if !(uint32(oJ) < uint32(GM)) {
	}
nI:
	GN = 0
	oK = *(*int32)(unsafe.Add(a, _consts[102]))
	oL = *(*int32)(unsafe.Add(a, _consts[103]))
	if oL == 16 {
		cO = oK << 4
		GO = 0
		*(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[104]))) = GO
		GP = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[105])))
		*(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[105]))) = oI
		NS = *(*float64)(unsafe.Add(a, uint32(cO)+uint32(_consts[106])))
		*(*float64)(unsafe.Add(a, uint32(cO)+uint32(_consts[106]))) = hn
		*(*int32)(unsafe.Add(a, _consts[102])) = (oK + 1) & 15
		Fn1998(m, NS, GP)
		a = m.M
		goto z
	}
	GQ = 0
	*(*int32)(unsafe.Add(a, _consts[103])) = oL + 1
	oM = (oK + oL) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(oM)+uint32(_consts[104]))) = GQ
	*(*int32)(unsafe.Add(a, uint32(oM)+uint32(_consts[105]))) = oI
	*(*float64)(unsafe.Add(a, uint32(oM)+uint32(_consts[106]))) = hn
	goto nH
fD:
	oO = base.I32_trunc_sat_f64_s(ho)
	if oO != 0 {
		goto nJ
	}
nK:
	goto A
nJ:
	GT = *(*int32)(unsafe.Add(a, _consts[40]))
	if oO < 1 {
		goto nL
	}
	if !(uint32(oO) < uint32(GT)) {
	}
nL:
	GU = 0
	oP = *(*int32)(unsafe.Add(a, _consts[102]))
	oQ = *(*int32)(unsafe.Add(a, _consts[103]))
	if oQ == 16 {
		cP = oP << 4
		GV = 0
		*(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[104]))) = GV
		GW = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[105])))
		*(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[105]))) = oN
		NT = *(*float64)(unsafe.Add(a, uint32(cP)+uint32(_consts[106])))
		*(*float64)(unsafe.Add(a, uint32(cP)+uint32(_consts[106]))) = ho
		*(*int32)(unsafe.Add(a, _consts[102])) = (oP + 1) & 15
		Fn1998(m, NT, GW)
		a = m.M
		goto A
	}
	GX = 0
	*(*int32)(unsafe.Add(a, _consts[103])) = oQ + 1
	oR = (oP + oQ) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(oR)+uint32(_consts[104]))) = GX
	*(*int32)(unsafe.Add(a, uint32(oR)+uint32(_consts[105]))) = oN
	*(*float64)(unsafe.Add(a, uint32(oR)+uint32(_consts[106]))) = ho
	goto nK
fE:
	oT = base.I32_trunc_sat_f64_s(hp)
	if oT != 0 {
		goto nM
	}
nN:
	goto B
nM:
	G0 = *(*int32)(unsafe.Add(a, _consts[40]))
	if oT < 1 {
		goto nO
	}
	if !(uint32(oT) < uint32(G0)) {
	}
nO:
	G1 = 0
	oU = *(*int32)(unsafe.Add(a, _consts[102]))
	oV = *(*int32)(unsafe.Add(a, _consts[103]))
	if oV == 16 {
		cQ = oU << 4
		G2 = 0
		*(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[104]))) = G2
		G3 = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[105])))
		*(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[105]))) = oS
		NU = *(*float64)(unsafe.Add(a, uint32(cQ)+uint32(_consts[106])))
		*(*float64)(unsafe.Add(a, uint32(cQ)+uint32(_consts[106]))) = hp
		*(*int32)(unsafe.Add(a, _consts[102])) = (oU + 1) & 15
		Fn1998(m, NU, G3)
		a = m.M
		goto B
	}
	G4 = 0
	*(*int32)(unsafe.Add(a, _consts[103])) = oV + 1
	oW = (oU + oV) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(oW)+uint32(_consts[104]))) = G4
	*(*int32)(unsafe.Add(a, uint32(oW)+uint32(_consts[105]))) = oS
	*(*float64)(unsafe.Add(a, uint32(oW)+uint32(_consts[106]))) = hp
	goto nN
fF:
	oY = base.I32_trunc_sat_f64_s(hq)
	if oY != 0 {
		goto nP
	}
nQ:
	goto C
nP:
	G7 = *(*int32)(unsafe.Add(a, _consts[40]))
	if oY < 1 {
		goto nR
	}
	if !(uint32(oY) < uint32(G7)) {
	}
nR:
	G8 = 0
	oZ = *(*int32)(unsafe.Add(a, _consts[102]))
	o0 = *(*int32)(unsafe.Add(a, _consts[103]))
	if o0 == 16 {
		cR = oZ << 4
		G9 = 0
		*(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[104]))) = G9
		Ha = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[105])))
		*(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[105]))) = oX
		NV = *(*float64)(unsafe.Add(a, uint32(cR)+uint32(_consts[106])))
		*(*float64)(unsafe.Add(a, uint32(cR)+uint32(_consts[106]))) = hq
		*(*int32)(unsafe.Add(a, _consts[102])) = (oZ + 1) & 15
		Fn1998(m, NV, Ha)
		a = m.M
		goto C
	}
	Hb = 0
	*(*int32)(unsafe.Add(a, _consts[103])) = o0 + 1
	o1 = (oZ + o0) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(o1)+uint32(_consts[104]))) = Hb
	*(*int32)(unsafe.Add(a, uint32(o1)+uint32(_consts[105]))) = oX
	*(*float64)(unsafe.Add(a, uint32(o1)+uint32(_consts[106]))) = hq
	goto nQ
fG:
	o3 = base.I32_trunc_sat_f64_s(hr)
	if o3 != 0 {
		goto nS
	}
nT:
	goto D
nS:
	He = *(*int32)(unsafe.Add(a, _consts[40]))
	if o3 < 1 {
		goto nU
	}
	if !(uint32(o3) < uint32(He)) {
	}
nU:
	Hf = 0
	o4 = *(*int32)(unsafe.Add(a, _consts[102]))
	o5 = *(*int32)(unsafe.Add(a, _consts[103]))
	if o5 == 16 {
		cS = o4 << 4
		Hg = 0
		*(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[104]))) = Hg
		Hh = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[105])))
		*(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[105]))) = o2
		NW = *(*float64)(unsafe.Add(a, uint32(cS)+uint32(_consts[106])))
		*(*float64)(unsafe.Add(a, uint32(cS)+uint32(_consts[106]))) = hr
		*(*int32)(unsafe.Add(a, _consts[102])) = (o4 + 1) & 15
		Fn1998(m, NW, Hh)
		a = m.M
		goto D
	}
	Hi = 0
	*(*int32)(unsafe.Add(a, _consts[103])) = o5 + 1
	o6 = (o4 + o5) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(o6)+uint32(_consts[104]))) = Hi
	*(*int32)(unsafe.Add(a, uint32(o6)+uint32(_consts[105]))) = o2
	*(*float64)(unsafe.Add(a, uint32(o6)+uint32(_consts[106]))) = hr
	goto nT
fH:
	o8 = base.I32_trunc_sat_f64_s(hs)
	if o8 != 0 {
		goto nV
	}
nW:
	goto E
nV:
	Hl = *(*int32)(unsafe.Add(a, _consts[40]))
	if o8 < 1 {
		goto nX
	}
	if !(uint32(o8) < uint32(Hl)) {
	}
nX:
	Hm = 0
	o9 = *(*int32)(unsafe.Add(a, _consts[102]))
	pa = *(*int32)(unsafe.Add(a, _consts[103]))
	if pa == 16 {
		cT = o9 << 4
		Hn = 0
		*(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[104]))) = Hn
		Ho = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[105])))
		*(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[105]))) = o7
		NX = *(*float64)(unsafe.Add(a, uint32(cT)+uint32(_consts[106])))
		*(*float64)(unsafe.Add(a, uint32(cT)+uint32(_consts[106]))) = hs
		*(*int32)(unsafe.Add(a, _consts[102])) = (o9 + 1) & 15
		Fn1998(m, NX, Ho)
		a = m.M
		goto E
	}
	Hp = 0
	*(*int32)(unsafe.Add(a, _consts[103])) = pa + 1
	pb = (o9 + pa) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(pb)+uint32(_consts[104]))) = Hp
	*(*int32)(unsafe.Add(a, uint32(pb)+uint32(_consts[105]))) = o7
	*(*float64)(unsafe.Add(a, uint32(pb)+uint32(_consts[106]))) = hs
	goto nW
fI:
	pd = base.I32_trunc_sat_f64_s(ht)
	if pd != 0 {
		goto nY
	}
nZ:
	goto F
nY:
	Hs = *(*int32)(unsafe.Add(a, _consts[40]))
	if pd < 1 {
		goto n0
	}
	if !(uint32(pd) < uint32(Hs)) {
	}
n0:
	Ht = 0
	pe = *(*int32)(unsafe.Add(a, _consts[102]))
	pf = *(*int32)(unsafe.Add(a, _consts[103]))
	if pf == 16 {
		cU = pe << 4
		Hu = 0
		*(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[104]))) = Hu
		Hv = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[105])))
		*(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[105]))) = pc
		NY = *(*float64)(unsafe.Add(a, uint32(cU)+uint32(_consts[106])))
		*(*float64)(unsafe.Add(a, uint32(cU)+uint32(_consts[106]))) = ht
		*(*int32)(unsafe.Add(a, _consts[102])) = (pe + 1) & 15
		Fn1998(m, NY, Hv)
		a = m.M
		goto F
	}
	Hw = 0
	*(*int32)(unsafe.Add(a, _consts[103])) = pf + 1
	pg = (pe + pf) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(pg)+uint32(_consts[104]))) = Hw
	*(*int32)(unsafe.Add(a, uint32(pg)+uint32(_consts[105]))) = pc
	*(*float64)(unsafe.Add(a, uint32(pg)+uint32(_consts[106]))) = ht
	goto nZ
fJ:
	pi = base.I32_trunc_sat_f64_s(hu)
	if pi != 0 {
		goto n1
	}
n2:
	goto G
n1:
	Hz = *(*int32)(unsafe.Add(a, _consts[40]))
	if pi < 1 {
		goto n3
	}
	if !(uint32(pi) < uint32(Hz)) {
	}
n3:
	HA = 0
	pj = *(*int32)(unsafe.Add(a, _consts[102]))
	pk = *(*int32)(unsafe.Add(a, _consts[103]))
	if pk == 16 {
		cV = pj << 4
		HB = 0
		*(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[104]))) = HB
		HC = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[105])))
		*(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[105]))) = ph
		NZ = *(*float64)(unsafe.Add(a, uint32(cV)+uint32(_consts[106])))
		*(*float64)(unsafe.Add(a, uint32(cV)+uint32(_consts[106]))) = hu
		*(*int32)(unsafe.Add(a, _consts[102])) = (pj + 1) & 15
		Fn1998(m, NZ, HC)
		a = m.M
		goto G
	}
	HD = 0
	*(*int32)(unsafe.Add(a, _consts[103])) = pk + 1
	pl = (pj + pk) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(pl)+uint32(_consts[104]))) = HD
	*(*int32)(unsafe.Add(a, uint32(pl)+uint32(_consts[105]))) = ph
	*(*float64)(unsafe.Add(a, uint32(pl)+uint32(_consts[106]))) = hu
	goto n2
fK:
	pn = base.I32_trunc_sat_f64_s(hv)
	if pn != 0 {
		goto n4
	}
n5:
	goto H
n4:
	HG = *(*int32)(unsafe.Add(a, _consts[40]))
	if pn < 1 {
		goto n6
	}
	if !(uint32(pn) < uint32(HG)) {
	}
n6:
	HH = 0
	po = *(*int32)(unsafe.Add(a, _consts[102]))
	pp = *(*int32)(unsafe.Add(a, _consts[103]))
	if pp == 16 {
		cW = po << 4
		HI = 0
		*(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[104]))) = HI
		HJ = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[105])))
		*(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[105]))) = pm
		N0 = *(*float64)(unsafe.Add(a, uint32(cW)+uint32(_consts[106])))
		*(*float64)(unsafe.Add(a, uint32(cW)+uint32(_consts[106]))) = hv
		*(*int32)(unsafe.Add(a, _consts[102])) = (po + 1) & 15
		Fn1998(m, N0, HJ)
		a = m.M
		goto H
	}
	HK = 0
	*(*int32)(unsafe.Add(a, _consts[103])) = pp + 1
	pq = (po + pp) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(pq)+uint32(_consts[104]))) = HK
	*(*int32)(unsafe.Add(a, uint32(pq)+uint32(_consts[105]))) = pm
	*(*float64)(unsafe.Add(a, uint32(pq)+uint32(_consts[106]))) = hv
	goto n5
fL:
	ps = base.I32_trunc_sat_f64_s(hw)
	if ps != 0 {
		goto n7
	}
n8:
	goto I
n7:
	HN = *(*int32)(unsafe.Add(a, _consts[40]))
	if ps < 1 {
		goto n9
	}
	if !(uint32(ps) < uint32(HN)) {
	}
n9:
	HO = 0
	pt = *(*int32)(unsafe.Add(a, _consts[102]))
	pu = *(*int32)(unsafe.Add(a, _consts[103]))
	if pu == 16 {
		cX = pt << 4
		HP = 0
		*(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[104]))) = HP
		HQ = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[105])))
		*(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[105]))) = pr
		N1 = *(*float64)(unsafe.Add(a, uint32(cX)+uint32(_consts[106])))
		*(*float64)(unsafe.Add(a, uint32(cX)+uint32(_consts[106]))) = hw
		*(*int32)(unsafe.Add(a, _consts[102])) = (pt + 1) & 15
		Fn1998(m, N1, HQ)
		a = m.M
		goto I
	}
	HR = 0
	*(*int32)(unsafe.Add(a, _consts[103])) = pu + 1
	pv = (pt + pu) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(pv)+uint32(_consts[104]))) = HR
	*(*int32)(unsafe.Add(a, uint32(pv)+uint32(_consts[105]))) = pr
	*(*float64)(unsafe.Add(a, uint32(pv)+uint32(_consts[106]))) = hw
	goto n8
fM:
	px = base.I32_trunc_sat_f64_s(hx)
	if px != 0 {
		goto oa
	}
ob:
	goto J
oa:
	HU = *(*int32)(unsafe.Add(a, _consts[40]))
	if px < 1 {
		goto oc
	}
	if !(uint32(px) < uint32(HU)) {
	}
oc:
	HV = 0
	py = *(*int32)(unsafe.Add(a, _consts[102]))
	pz = *(*int32)(unsafe.Add(a, _consts[103]))
	if pz == 16 {
		cY = py << 4
		HW = 0
		*(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[104]))) = HW
		HX = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[105])))
		*(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[105]))) = pw
		N2 = *(*float64)(unsafe.Add(a, uint32(cY)+uint32(_consts[106])))
		*(*float64)(unsafe.Add(a, uint32(cY)+uint32(_consts[106]))) = hx
		*(*int32)(unsafe.Add(a, _consts[102])) = (py + 1) & 15
		Fn1998(m, N2, HX)
		a = m.M
		goto J
	}
	HY = 0
	*(*int32)(unsafe.Add(a, _consts[103])) = pz + 1
	pA = (py + pz) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(pA)+uint32(_consts[104]))) = HY
	*(*int32)(unsafe.Add(a, uint32(pA)+uint32(_consts[105]))) = pw
	*(*float64)(unsafe.Add(a, uint32(pA)+uint32(_consts[106]))) = hx
	goto ob
fN:
	pC = base.I32_trunc_sat_f64_s(hy)
	if pC != 0 {
		goto od
	}
oe:
	goto K
od:
	H1 = *(*int32)(unsafe.Add(a, _consts[40]))
	if pC < 1 {
		goto of
	}
	if !(uint32(pC) < uint32(H1)) {
	}
of:
	H2 = 0
	pD = *(*int32)(unsafe.Add(a, _consts[102]))
	pE = *(*int32)(unsafe.Add(a, _consts[103]))
	if pE == 16 {
		cZ = pD << 4
		H3 = 0
		*(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[104]))) = H3
		H4 = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[105])))
		*(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[105]))) = pB
		N3 = *(*float64)(unsafe.Add(a, uint32(cZ)+uint32(_consts[106])))
		*(*float64)(unsafe.Add(a, uint32(cZ)+uint32(_consts[106]))) = hy
		*(*int32)(unsafe.Add(a, _consts[102])) = (pD + 1) & 15
		Fn1998(m, N3, H4)
		a = m.M
		goto K
	}
	H5 = 0
	*(*int32)(unsafe.Add(a, _consts[103])) = pE + 1
	pF = (pD + pE) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(pF)+uint32(_consts[104]))) = H5
	*(*int32)(unsafe.Add(a, uint32(pF)+uint32(_consts[105]))) = pB
	*(*float64)(unsafe.Add(a, uint32(pF)+uint32(_consts[106]))) = hy
	goto oe
fO:
	pH = base.I32_trunc_sat_f64_s(hz)
	if pH != 0 {
		goto og
	}
oh:
	goto L
og:
	H8 = *(*int32)(unsafe.Add(a, _consts[40]))
	if pH < 1 {
		goto oi
	}
	if !(uint32(pH) < uint32(H8)) {
	}
oi:
	H9 = 0
	pI = *(*int32)(unsafe.Add(a, _consts[102]))
	pJ = *(*int32)(unsafe.Add(a, _consts[103]))
	if pJ == 16 {
		c0 = pI << 4
		Ia = 0
		*(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[104]))) = Ia
		Ib = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[105])))
		*(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[105]))) = pG
		N4 = *(*float64)(unsafe.Add(a, uint32(c0)+uint32(_consts[106])))
		*(*float64)(unsafe.Add(a, uint32(c0)+uint32(_consts[106]))) = hz
		*(*int32)(unsafe.Add(a, _consts[102])) = (pI + 1) & 15
		Fn1998(m, N4, Ib)
		a = m.M
		goto L
	}
	Ic = 0
	*(*int32)(unsafe.Add(a, _consts[103])) = pJ + 1
	pK = (pI + pJ) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(pK)+uint32(_consts[104]))) = Ic
	*(*int32)(unsafe.Add(a, uint32(pK)+uint32(_consts[105]))) = pG
	*(*float64)(unsafe.Add(a, uint32(pK)+uint32(_consts[106]))) = hz
	goto oh
fP:
	pM = base.I32_trunc_sat_f64_s(hA)
	if pM != 0 {
		goto oj
	}
ok:
	goto M
oj:
	If = *(*int32)(unsafe.Add(a, _consts[40]))
	if pM < 1 {
		goto ol
	}
	if !(uint32(pM) < uint32(If)) {
	}
ol:
	Ig = 0
	pN = *(*int32)(unsafe.Add(a, _consts[102]))
	pO = *(*int32)(unsafe.Add(a, _consts[103]))
	if pO == 16 {
		c1 = pN << 4
		Ih = 0
		*(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[104]))) = Ih
		Ii = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[105])))
		*(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[105]))) = pL
		N5 = *(*float64)(unsafe.Add(a, uint32(c1)+uint32(_consts[106])))
		*(*float64)(unsafe.Add(a, uint32(c1)+uint32(_consts[106]))) = hA
		*(*int32)(unsafe.Add(a, _consts[102])) = (pN + 1) & 15
		Fn1998(m, N5, Ii)
		a = m.M
		goto M
	}
	Ij = 0
	*(*int32)(unsafe.Add(a, _consts[103])) = pO + 1
	pP = (pN + pO) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(pP)+uint32(_consts[104]))) = Ij
	*(*int32)(unsafe.Add(a, uint32(pP)+uint32(_consts[105]))) = pL
	*(*float64)(unsafe.Add(a, uint32(pP)+uint32(_consts[106]))) = hA
	goto ok
fQ:
	pR = base.I32_trunc_sat_f64_s(hB)
	if pR != 0 {
		goto om
	}
on:
	goto N
om:
	Im = *(*int32)(unsafe.Add(a, _consts[40]))
	if pR < 1 {
		goto oo
	}
	if !(uint32(pR) < uint32(Im)) {
	}
oo:
	In = 0
	pS = *(*int32)(unsafe.Add(a, _consts[102]))
	pT = *(*int32)(unsafe.Add(a, _consts[103]))
	if pT == 16 {
		c2 = pS << 4
		Io = 0
		*(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[104]))) = Io
		Ip = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[105])))
		*(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[105]))) = pQ
		N6 = *(*float64)(unsafe.Add(a, uint32(c2)+uint32(_consts[106])))
		*(*float64)(unsafe.Add(a, uint32(c2)+uint32(_consts[106]))) = hB
		*(*int32)(unsafe.Add(a, _consts[102])) = (pS + 1) & 15
		Fn1998(m, N6, Ip)
		a = m.M
		goto N
	}
	Iq = 0
	*(*int32)(unsafe.Add(a, _consts[103])) = pT + 1
	pU = (pS + pT) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(pU)+uint32(_consts[104]))) = Iq
	*(*int32)(unsafe.Add(a, uint32(pU)+uint32(_consts[105]))) = pQ
	*(*float64)(unsafe.Add(a, uint32(pU)+uint32(_consts[106]))) = hB
	goto on
fR:
	pW = base.I32_trunc_sat_f64_s(hC)
	if pW != 0 {
		goto op
	}
oq:
	goto O
op:
	It = *(*int32)(unsafe.Add(a, _consts[40]))
	if pW < 1 {
		goto or
	}
	if !(uint32(pW) < uint32(It)) {
	}
or:
	Iu = 0
	pX = *(*int32)(unsafe.Add(a, _consts[102]))
	pY = *(*int32)(unsafe.Add(a, _consts[103]))
	if pY == 16 {
		c3 = pX << 4
		Iv = 0
		*(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[104]))) = Iv
		Iw = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[105])))
		*(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[105]))) = pV
		N7 = *(*float64)(unsafe.Add(a, uint32(c3)+uint32(_consts[106])))
		*(*float64)(unsafe.Add(a, uint32(c3)+uint32(_consts[106]))) = hC
		*(*int32)(unsafe.Add(a, _consts[102])) = (pX + 1) & 15
		Fn1998(m, N7, Iw)
		a = m.M
		goto O
	}
	Ix = 0
	*(*int32)(unsafe.Add(a, _consts[103])) = pY + 1
	pZ = (pX + pY) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(pZ)+uint32(_consts[104]))) = Ix
	*(*int32)(unsafe.Add(a, uint32(pZ)+uint32(_consts[105]))) = pV
	*(*float64)(unsafe.Add(a, uint32(pZ)+uint32(_consts[106]))) = hC
	goto oq
fS:
	p1 = base.I32_trunc_sat_f64_s(hD)
	if p1 != 0 {
		goto os
	}
ot:
	goto P
os:
	IA = *(*int32)(unsafe.Add(a, _consts[40]))
	if p1 < 1 {
		goto ou
	}
	if !(uint32(p1) < uint32(IA)) {
	}
ou:
	IB = 0
	p2 = *(*int32)(unsafe.Add(a, _consts[102]))
	p3 = *(*int32)(unsafe.Add(a, _consts[103]))
	if p3 == 16 {
		c4 = p2 << 4
		IC = 0
		*(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[104]))) = IC
		ID = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[105])))
		*(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[105]))) = p0
		N8 = *(*float64)(unsafe.Add(a, uint32(c4)+uint32(_consts[106])))
		*(*float64)(unsafe.Add(a, uint32(c4)+uint32(_consts[106]))) = hD
		*(*int32)(unsafe.Add(a, _consts[102])) = (p2 + 1) & 15
		Fn1998(m, N8, ID)
		a = m.M
		goto P
	}
	IE = 0
	*(*int32)(unsafe.Add(a, _consts[103])) = p3 + 1
	p4 = (p2 + p3) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(p4)+uint32(_consts[104]))) = IE
	*(*int32)(unsafe.Add(a, uint32(p4)+uint32(_consts[105]))) = p0
	*(*float64)(unsafe.Add(a, uint32(p4)+uint32(_consts[106]))) = hD
	goto ot
fT:
	fg = base.I32_trunc_sat_f64_s(hE)
	if fg != 0 {
		goto ov
	}
	if c5 != 4 {
		goto bP
	}
ov:
	ul = *(*int32)(unsafe.Add(a, _consts[40]))
	if c5&-129 != 67 {
		goto ow
	}
	if uint32(fg) < uint32(ul) {
		goto bP
	}
ow:
	if fg < 1 {
		goto ox
	}
	if !(uint32(fg) < uint32(ul)) {
	}
ox:
	IH = 0
	p5 = *(*int32)(unsafe.Add(a, _consts[102]))
	p6 = *(*int32)(unsafe.Add(a, _consts[103]))
	if p6 != 16 {
		goto oy
	}
	c6 = p5 << 4
	II = 0
	*(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[104]))) = II
	IJ = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[105]))) = c5
	N9 = *(*float64)(unsafe.Add(a, uint32(c6)+uint32(_consts[106])))
	*(*float64)(unsafe.Add(a, uint32(c6)+uint32(_consts[106]))) = hE
	*(*int32)(unsafe.Add(a, _consts[102])) = (p5 + 1) & 15
	Fn1998(m, N9, IJ)
	a = m.M
	goto dw
bP:
	goto dw
oy:
	IK = 0
	*(*int32)(unsafe.Add(a, _consts[103])) = p6 + 1
	p7 = (p5 + p6) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(p7)+uint32(_consts[104]))) = IK
	*(*int32)(unsafe.Add(a, uint32(p7)+uint32(_consts[105]))) = c5
	*(*float64)(unsafe.Add(a, uint32(p7)+uint32(_consts[106]))) = hE
	goto bP
fU:
	p9 = base.I32_trunc_sat_f64_s(hF)
	if p9 != 0 {
		goto oz
	}
oA:
	goto Q
oz:
	IN = *(*int32)(unsafe.Add(a, _consts[40]))
	if p9 < 1 {
		goto oB
	}
	if !(uint32(p9) < uint32(IN)) {
	}
oB:
	IO = 0
	qa = *(*int32)(unsafe.Add(a, _consts[102]))
	qb = *(*int32)(unsafe.Add(a, _consts[103]))
	if qb == 16 {
		c7 = qa << 4
		IP = 0
		*(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[104]))) = IP
		IQ = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[105])))
		*(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[105]))) = p8
		Oa = *(*float64)(unsafe.Add(a, uint32(c7)+uint32(_consts[106])))
		*(*float64)(unsafe.Add(a, uint32(c7)+uint32(_consts[106]))) = hF
		*(*int32)(unsafe.Add(a, _consts[102])) = (qa + 1) & 15
		Fn1998(m, Oa, IQ)
		a = m.M
		goto Q
	}
	IR = 0
	*(*int32)(unsafe.Add(a, _consts[103])) = qb + 1
	qc = (qa + qb) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(qc)+uint32(_consts[104]))) = IR
	*(*int32)(unsafe.Add(a, uint32(qc)+uint32(_consts[105]))) = p8
	*(*float64)(unsafe.Add(a, uint32(qc)+uint32(_consts[106]))) = hF
	goto oA
fV:
	qe = base.I32_trunc_sat_f64_s(hG)
	if qe != 0 {
		goto oC
	}
oD:
	goto R
oC:
	IU = *(*int32)(unsafe.Add(a, _consts[40]))
	if qe < 1 {
		goto oE
	}
	if !(uint32(qe) < uint32(IU)) {
	}
oE:
	IV = 0
	qf = *(*int32)(unsafe.Add(a, _consts[102]))
	qg = *(*int32)(unsafe.Add(a, _consts[103]))
	if qg == 16 {
		c8 = qf << 4
		IW = 0
		*(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[104]))) = IW
		IX = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[105])))
		*(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[105]))) = qd
		Ob = *(*float64)(unsafe.Add(a, uint32(c8)+uint32(_consts[106])))
		*(*float64)(unsafe.Add(a, uint32(c8)+uint32(_consts[106]))) = hG
		*(*int32)(unsafe.Add(a, _consts[102])) = (qf + 1) & 15
		Fn1998(m, Ob, IX)
		a = m.M
		goto R
	}
	IY = 0
	*(*int32)(unsafe.Add(a, _consts[103])) = qg + 1
	qh = (qf + qg) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(qh)+uint32(_consts[104]))) = IY
	*(*int32)(unsafe.Add(a, uint32(qh)+uint32(_consts[105]))) = qd
	*(*float64)(unsafe.Add(a, uint32(qh)+uint32(_consts[106]))) = hG
	goto oD
fW:
	qj = base.I32_trunc_sat_f64_s(hH)
	if qj != 0 {
		goto oF
	}
oG:
	goto S
oF:
	I1 = *(*int32)(unsafe.Add(a, _consts[40]))
	if qj < 1 {
		goto oH
	}
	if !(uint32(qj) < uint32(I1)) {
	}
oH:
	I2 = 0
	qk = *(*int32)(unsafe.Add(a, _consts[102]))
	ql = *(*int32)(unsafe.Add(a, _consts[103]))
	if ql == 16 {
		c9 = qk << 4
		I3 = 0
		*(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[104]))) = I3
		I4 = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[105])))
		*(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[105]))) = qi
		Oc = *(*float64)(unsafe.Add(a, uint32(c9)+uint32(_consts[106])))
		*(*float64)(unsafe.Add(a, uint32(c9)+uint32(_consts[106]))) = hH
		*(*int32)(unsafe.Add(a, _consts[102])) = (qk + 1) & 15
		Fn1998(m, Oc, I4)
		a = m.M
		goto S
	}
	I5 = 0
	*(*int32)(unsafe.Add(a, _consts[103])) = ql + 1
	qm = (qk + ql) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(qm)+uint32(_consts[104]))) = I5
	*(*int32)(unsafe.Add(a, uint32(qm)+uint32(_consts[105]))) = qi
	*(*float64)(unsafe.Add(a, uint32(qm)+uint32(_consts[106]))) = hH
	goto oG
fX:
	qo = base.I32_trunc_sat_f64_s(hI)
	if qo != 0 {
		goto oI
	}
oJ:
	goto T
oI:
	I8 = *(*int32)(unsafe.Add(a, _consts[40]))
	if qo < 1 {
		goto oK
	}
	if !(uint32(qo) < uint32(I8)) {
	}
oK:
	I9 = 0
	qp = *(*int32)(unsafe.Add(a, _consts[102]))
	qq = *(*int32)(unsafe.Add(a, _consts[103]))
	if qq == 16 {
		da = qp << 4
		Ja = 0
		*(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[104]))) = Ja
		Jb = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[105])))
		*(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[105]))) = qn
		Od = *(*float64)(unsafe.Add(a, uint32(da)+uint32(_consts[106])))
		*(*float64)(unsafe.Add(a, uint32(da)+uint32(_consts[106]))) = hI
		*(*int32)(unsafe.Add(a, _consts[102])) = (qp + 1) & 15
		Fn1998(m, Od, Jb)
		a = m.M
		goto T
	}
	Jc = 0
	*(*int32)(unsafe.Add(a, _consts[103])) = qq + 1
	qr = (qp + qq) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(qr)+uint32(_consts[104]))) = Jc
	*(*int32)(unsafe.Add(a, uint32(qr)+uint32(_consts[105]))) = qn
	*(*float64)(unsafe.Add(a, uint32(qr)+uint32(_consts[106]))) = hI
	goto oJ
fY:
	qt = base.I32_trunc_sat_f64_s(hJ)
	if qt != 0 {
		goto oL
	}
oM:
	goto U
oL:
	Jf = *(*int32)(unsafe.Add(a, _consts[40]))
	if qt < 1 {
		goto oN
	}
	if !(uint32(qt) < uint32(Jf)) {
	}
oN:
	Jg = 0
	qu = *(*int32)(unsafe.Add(a, _consts[102]))
	qv = *(*int32)(unsafe.Add(a, _consts[103]))
	if qv == 16 {
		db = qu << 4
		Jh = 0
		*(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[104]))) = Jh
		Ji = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[105])))
		*(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[105]))) = qs
		Oe = *(*float64)(unsafe.Add(a, uint32(db)+uint32(_consts[106])))
		*(*float64)(unsafe.Add(a, uint32(db)+uint32(_consts[106]))) = hJ
		*(*int32)(unsafe.Add(a, _consts[102])) = (qu + 1) & 15
		Fn1998(m, Oe, Ji)
		a = m.M
		goto U
	}
	Jj = 0
	*(*int32)(unsafe.Add(a, _consts[103])) = qv + 1
	qw = (qu + qv) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(qw)+uint32(_consts[104]))) = Jj
	*(*int32)(unsafe.Add(a, uint32(qw)+uint32(_consts[105]))) = qs
	*(*float64)(unsafe.Add(a, uint32(qw)+uint32(_consts[106]))) = hJ
	goto oM
fZ:
	qy = base.I32_trunc_sat_f64_s(hK)
	if qy != 0 {
		goto oO
	}
oP:
	goto V
oO:
	Jm = *(*int32)(unsafe.Add(a, _consts[40]))
	if qy < 1 {
		goto oQ
	}
	if !(uint32(qy) < uint32(Jm)) {
	}
oQ:
	Jn = 0
	qz = *(*int32)(unsafe.Add(a, _consts[102]))
	qA = *(*int32)(unsafe.Add(a, _consts[103]))
	if qA == 16 {
		dc = qz << 4
		Jo = 0
		*(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[104]))) = Jo
		Jp = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[105])))
		*(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[105]))) = qx
		Of = *(*float64)(unsafe.Add(a, uint32(dc)+uint32(_consts[106])))
		*(*float64)(unsafe.Add(a, uint32(dc)+uint32(_consts[106]))) = hK
		*(*int32)(unsafe.Add(a, _consts[102])) = (qz + 1) & 15
		Fn1998(m, Of, Jp)
		a = m.M
		goto V
	}
	Jq = 0
	*(*int32)(unsafe.Add(a, _consts[103])) = qA + 1
	qB = (qz + qA) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(qB)+uint32(_consts[104]))) = Jq
	*(*int32)(unsafe.Add(a, uint32(qB)+uint32(_consts[105]))) = qx
	*(*float64)(unsafe.Add(a, uint32(qB)+uint32(_consts[106]))) = hK
	goto oP
f0:
	qD = base.I32_trunc_sat_f64_s(hL)
	if qD != 0 {
		goto oR
	}
oS:
	goto W
oR:
	Jt = *(*int32)(unsafe.Add(a, _consts[40]))
	if qD < 1 {
		goto oT
	}
	if !(uint32(qD) < uint32(Jt)) {
	}
oT:
	Ju = 0
	qE = *(*int32)(unsafe.Add(a, _consts[102]))
	qF = *(*int32)(unsafe.Add(a, _consts[103]))
	if qF == 16 {
		dd = qE << 4
		Jv = 0
		*(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[104]))) = Jv
		Jw = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[105])))
		*(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[105]))) = qC
		Og = *(*float64)(unsafe.Add(a, uint32(dd)+uint32(_consts[106])))
		*(*float64)(unsafe.Add(a, uint32(dd)+uint32(_consts[106]))) = hL
		*(*int32)(unsafe.Add(a, _consts[102])) = (qE + 1) & 15
		Fn1998(m, Og, Jw)
		a = m.M
		goto W
	}
	Jx = 0
	*(*int32)(unsafe.Add(a, _consts[103])) = qF + 1
	qG = (qE + qF) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(qG)+uint32(_consts[104]))) = Jx
	*(*int32)(unsafe.Add(a, uint32(qG)+uint32(_consts[105]))) = qC
	*(*float64)(unsafe.Add(a, uint32(qG)+uint32(_consts[106]))) = hL
	goto oS
f1:
	qI = base.I32_trunc_sat_f64_s(hM)
	if qI != 0 {
		goto oU
	}
oV:
	goto X
oU:
	JA = *(*int32)(unsafe.Add(a, _consts[40]))
	if qI < 1 {
		goto oW
	}
	if !(uint32(qI) < uint32(JA)) {
	}
oW:
	JB = 0
	qJ = *(*int32)(unsafe.Add(a, _consts[102]))
	qK = *(*int32)(unsafe.Add(a, _consts[103]))
	if qK == 16 {
		de = qJ << 4
		JC = 0
		*(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[104]))) = JC
		JD = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[105])))
		*(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[105]))) = qH
		Oh = *(*float64)(unsafe.Add(a, uint32(de)+uint32(_consts[106])))
		*(*float64)(unsafe.Add(a, uint32(de)+uint32(_consts[106]))) = hM
		*(*int32)(unsafe.Add(a, _consts[102])) = (qJ + 1) & 15
		Fn1998(m, Oh, JD)
		a = m.M
		goto X
	}
	JE = 0
	*(*int32)(unsafe.Add(a, _consts[103])) = qK + 1
	qL = (qJ + qK) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(qL)+uint32(_consts[104]))) = JE
	*(*int32)(unsafe.Add(a, uint32(qL)+uint32(_consts[105]))) = qH
	*(*float64)(unsafe.Add(a, uint32(qL)+uint32(_consts[106]))) = hM
	goto oV
f2:
	qN = base.I32_trunc_sat_f64_s(hN)
	if qN != 0 {
		goto oX
	}
oY:
	goto Y
oX:
	JH = *(*int32)(unsafe.Add(a, _consts[40]))
	if qN < 1 {
		goto oZ
	}
	if !(uint32(qN) < uint32(JH)) {
	}
oZ:
	JI = 0
	qO = *(*int32)(unsafe.Add(a, _consts[102]))
	qP = *(*int32)(unsafe.Add(a, _consts[103]))
	if qP == 16 {
		df = qO << 4
		JJ = 0
		*(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[104]))) = JJ
		JK = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[105])))
		*(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[105]))) = qM
		Oi = *(*float64)(unsafe.Add(a, uint32(df)+uint32(_consts[106])))
		*(*float64)(unsafe.Add(a, uint32(df)+uint32(_consts[106]))) = hN
		*(*int32)(unsafe.Add(a, _consts[102])) = (qO + 1) & 15
		Fn1998(m, Oi, JK)
		a = m.M
		goto Y
	}
	JL = 0
	*(*int32)(unsafe.Add(a, _consts[103])) = qP + 1
	qQ = (qO + qP) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(qQ)+uint32(_consts[104]))) = JL
	*(*int32)(unsafe.Add(a, uint32(qQ)+uint32(_consts[105]))) = qM
	*(*float64)(unsafe.Add(a, uint32(qQ)+uint32(_consts[106]))) = hN
	goto oY
f3:
	qS = base.I32_trunc_sat_f64_s(hO)
	if qS != 0 {
		goto o0
	}
o1:
	goto Z
o0:
	JO = *(*int32)(unsafe.Add(a, _consts[40]))
	if qS < 1 {
		goto o2
	}
	if !(uint32(qS) < uint32(JO)) {
	}
o2:
	JP = 0
	qT = *(*int32)(unsafe.Add(a, _consts[102]))
	qU = *(*int32)(unsafe.Add(a, _consts[103]))
	if qU == 16 {
		dg = qT << 4
		JQ = 0
		*(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[104]))) = JQ
		JR = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[105])))
		*(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[105]))) = qR
		Oj = *(*float64)(unsafe.Add(a, uint32(dg)+uint32(_consts[106])))
		*(*float64)(unsafe.Add(a, uint32(dg)+uint32(_consts[106]))) = hO
		*(*int32)(unsafe.Add(a, _consts[102])) = (qT + 1) & 15
		Fn1998(m, Oj, JR)
		a = m.M
		goto Z
	}
	JS = 0
	*(*int32)(unsafe.Add(a, _consts[103])) = qU + 1
	qV = (qT + qU) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(qV)+uint32(_consts[104]))) = JS
	*(*int32)(unsafe.Add(a, uint32(qV)+uint32(_consts[105]))) = qR
	*(*float64)(unsafe.Add(a, uint32(qV)+uint32(_consts[106]))) = hO
	goto o1
f4:
	qX = base.I32_trunc_sat_f64_s(hP)
	if qX != 0 {
		goto o3
	}
o4:
	goto aa
o3:
	JV = *(*int32)(unsafe.Add(a, _consts[40]))
	if qX < 1 {
		goto o5
	}
	if !(uint32(qX) < uint32(JV)) {
	}
o5:
	JW = 0
	qY = *(*int32)(unsafe.Add(a, _consts[102]))
	qZ = *(*int32)(unsafe.Add(a, _consts[103]))
	if qZ == 16 {
		dh = qY << 4
		JX = 0
		*(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[104]))) = JX
		JY = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[105])))
		*(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[105]))) = qW
		Ok = *(*float64)(unsafe.Add(a, uint32(dh)+uint32(_consts[106])))
		*(*float64)(unsafe.Add(a, uint32(dh)+uint32(_consts[106]))) = hP
		*(*int32)(unsafe.Add(a, _consts[102])) = (qY + 1) & 15
		Fn1998(m, Ok, JY)
		a = m.M
		goto aa
	}
	JZ = 0
	*(*int32)(unsafe.Add(a, _consts[103])) = qZ + 1
	q0 = (qY + qZ) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(q0)+uint32(_consts[104]))) = JZ
	*(*int32)(unsafe.Add(a, uint32(q0)+uint32(_consts[105]))) = qW
	*(*float64)(unsafe.Add(a, uint32(q0)+uint32(_consts[106]))) = hP
	goto o4
f5:
	q2 = base.I32_trunc_sat_f64_s(hQ)
	if q2 != 0 {
		goto o6
	}
o7:
	goto ab
o6:
	J2 = *(*int32)(unsafe.Add(a, _consts[40]))
	if q2 < 1 {
		goto o8
	}
	if !(uint32(q2) < uint32(J2)) {
	}
o8:
	J3 = 0
	q3 = *(*int32)(unsafe.Add(a, _consts[102]))
	q4 = *(*int32)(unsafe.Add(a, _consts[103]))
	if q4 == 16 {
		di = q3 << 4
		J4 = 0
		*(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[104]))) = J4
		J5 = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[105])))
		*(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[105]))) = q1
		Ol = *(*float64)(unsafe.Add(a, uint32(di)+uint32(_consts[106])))
		*(*float64)(unsafe.Add(a, uint32(di)+uint32(_consts[106]))) = hQ
		*(*int32)(unsafe.Add(a, _consts[102])) = (q3 + 1) & 15
		Fn1998(m, Ol, J5)
		a = m.M
		goto ab
	}
	J6 = 0
	*(*int32)(unsafe.Add(a, _consts[103])) = q4 + 1
	q5 = (q3 + q4) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(q5)+uint32(_consts[104]))) = J6
	*(*int32)(unsafe.Add(a, uint32(q5)+uint32(_consts[105]))) = q1
	*(*float64)(unsafe.Add(a, uint32(q5)+uint32(_consts[106]))) = hQ
	goto o7
f6:
	q7 = base.I32_trunc_sat_f64_s(hR)
	if q7 != 0 {
		goto o9
	}
pa:
	goto ac
o9:
	J9 = *(*int32)(unsafe.Add(a, _consts[40]))
	if q7 < 1 {
		goto pb
	}
	if !(uint32(q7) < uint32(J9)) {
	}
pb:
	Ka = 0
	q8 = *(*int32)(unsafe.Add(a, _consts[102]))
	q9 = *(*int32)(unsafe.Add(a, _consts[103]))
	if q9 == 16 {
		dj = q8 << 4
		Kb = 0
		*(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[104]))) = Kb
		Kc = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[105])))
		*(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[105]))) = q6
		Om = *(*float64)(unsafe.Add(a, uint32(dj)+uint32(_consts[106])))
		*(*float64)(unsafe.Add(a, uint32(dj)+uint32(_consts[106]))) = hR
		*(*int32)(unsafe.Add(a, _consts[102])) = (q8 + 1) & 15
		Fn1998(m, Om, Kc)
		a = m.M
		goto ac
	}
	Kd = 0
	*(*int32)(unsafe.Add(a, _consts[103])) = q9 + 1
	ra = (q8 + q9) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(ra)+uint32(_consts[104]))) = Kd
	*(*int32)(unsafe.Add(a, uint32(ra)+uint32(_consts[105]))) = q6
	*(*float64)(unsafe.Add(a, uint32(ra)+uint32(_consts[106]))) = hR
	goto pa
f7:
	rc = base.I32_trunc_sat_f64_s(hS)
	if rc != 0 {
		goto pc
	}
pd:
	goto ad
pc:
	Kg = *(*int32)(unsafe.Add(a, _consts[40]))
	if rc < 1 {
		goto pe
	}
	if !(uint32(rc) < uint32(Kg)) {
	}
pe:
	Kh = 0
	rd = *(*int32)(unsafe.Add(a, _consts[102]))
	re = *(*int32)(unsafe.Add(a, _consts[103]))
	if re == 16 {
		dk = rd << 4
		Ki = 0
		*(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[104]))) = Ki
		Kj = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[105])))
		*(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[105]))) = rb
		On = *(*float64)(unsafe.Add(a, uint32(dk)+uint32(_consts[106])))
		*(*float64)(unsafe.Add(a, uint32(dk)+uint32(_consts[106]))) = hS
		*(*int32)(unsafe.Add(a, _consts[102])) = (rd + 1) & 15
		Fn1998(m, On, Kj)
		a = m.M
		goto ad
	}
	Kk = 0
	*(*int32)(unsafe.Add(a, _consts[103])) = re + 1
	rf = (rd + re) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(rf)+uint32(_consts[104]))) = Kk
	*(*int32)(unsafe.Add(a, uint32(rf)+uint32(_consts[105]))) = rb
	*(*float64)(unsafe.Add(a, uint32(rf)+uint32(_consts[106]))) = hS
	goto pd
f8:
	rh = base.I32_trunc_sat_f64_s(hT)
	if rh != 0 {
		goto pf
	}
pg:
	goto ae
pf:
	Kn = *(*int32)(unsafe.Add(a, _consts[40]))
	if rh < 1 {
		goto ph
	}
	if !(uint32(rh) < uint32(Kn)) {
	}
ph:
	Ko = 0
	ri = *(*int32)(unsafe.Add(a, _consts[102]))
	rj = *(*int32)(unsafe.Add(a, _consts[103]))
	if rj == 16 {
		dl = ri << 4
		Kp = 0
		*(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[104]))) = Kp
		Kq = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[105])))
		*(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[105]))) = rg
		Oo = *(*float64)(unsafe.Add(a, uint32(dl)+uint32(_consts[106])))
		*(*float64)(unsafe.Add(a, uint32(dl)+uint32(_consts[106]))) = hT
		*(*int32)(unsafe.Add(a, _consts[102])) = (ri + 1) & 15
		Fn1998(m, Oo, Kq)
		a = m.M
		goto ae
	}
	Kr = 0
	*(*int32)(unsafe.Add(a, _consts[103])) = rj + 1
	rk = (ri + rj) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(rk)+uint32(_consts[104]))) = Kr
	*(*int32)(unsafe.Add(a, uint32(rk)+uint32(_consts[105]))) = rg
	*(*float64)(unsafe.Add(a, uint32(rk)+uint32(_consts[106]))) = hT
	goto pg
f9:
	rm = base.I32_trunc_sat_f64_s(hU)
	if rm != 0 {
		goto pi
	}
pj:
	goto af
pi:
	Ku = *(*int32)(unsafe.Add(a, _consts[40]))
	if rm < 1 {
		goto pk
	}
	if !(uint32(rm) < uint32(Ku)) {
	}
pk:
	Kv = 0
	rn = *(*int32)(unsafe.Add(a, _consts[102]))
	ro = *(*int32)(unsafe.Add(a, _consts[103]))
	if ro == 16 {
		dm = rn << 4
		Kw = 0
		*(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[104]))) = Kw
		Kx = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[105])))
		*(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[105]))) = rl
		Op = *(*float64)(unsafe.Add(a, uint32(dm)+uint32(_consts[106])))
		*(*float64)(unsafe.Add(a, uint32(dm)+uint32(_consts[106]))) = hU
		*(*int32)(unsafe.Add(a, _consts[102])) = (rn + 1) & 15
		Fn1998(m, Op, Kx)
		a = m.M
		goto af
	}
	Ky = 0
	*(*int32)(unsafe.Add(a, _consts[103])) = ro + 1
	rp = (rn + ro) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(rp)+uint32(_consts[104]))) = Ky
	*(*int32)(unsafe.Add(a, uint32(rp)+uint32(_consts[105]))) = rl
	*(*float64)(unsafe.Add(a, uint32(rp)+uint32(_consts[106]))) = hU
	goto pj
ga:
	rr = base.I32_trunc_sat_f64_s(hV)
	if rr != 0 {
		goto pl
	}
pm:
	goto ag
pl:
	KB = *(*int32)(unsafe.Add(a, _consts[40]))
	if rr < 1 {
		goto pn
	}
	if !(uint32(rr) < uint32(KB)) {
	}
pn:
	KC = 0
	rs = *(*int32)(unsafe.Add(a, _consts[102]))
	rt = *(*int32)(unsafe.Add(a, _consts[103]))
	if rt == 16 {
		dn = rs << 4
		KD = 0
		*(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[104]))) = KD
		KE = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[105])))
		*(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[105]))) = rq
		Oq = *(*float64)(unsafe.Add(a, uint32(dn)+uint32(_consts[106])))
		*(*float64)(unsafe.Add(a, uint32(dn)+uint32(_consts[106]))) = hV
		*(*int32)(unsafe.Add(a, _consts[102])) = (rs + 1) & 15
		Fn1998(m, Oq, KE)
		a = m.M
		goto ag
	}
	KF = 0
	*(*int32)(unsafe.Add(a, _consts[103])) = rt + 1
	ru = (rs + rt) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(ru)+uint32(_consts[104]))) = KF
	*(*int32)(unsafe.Add(a, uint32(ru)+uint32(_consts[105]))) = rq
	*(*float64)(unsafe.Add(a, uint32(ru)+uint32(_consts[106]))) = hV
	goto pm
gb:
	rw = base.I32_trunc_sat_f64_s(hW)
	if rw != 0 {
		goto po
	}
pp:
	goto ah
po:
	KI = *(*int32)(unsafe.Add(a, _consts[40]))
	if rw < 1 {
		goto pq
	}
	if !(uint32(rw) < uint32(KI)) {
	}
pq:
	KJ = 0
	rx = *(*int32)(unsafe.Add(a, _consts[102]))
	ry = *(*int32)(unsafe.Add(a, _consts[103]))
	if ry == 16 {
		do = rx << 4
		KK = 0
		*(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[104]))) = KK
		KL = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[105])))
		*(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[105]))) = rv
		Or = *(*float64)(unsafe.Add(a, uint32(do)+uint32(_consts[106])))
		*(*float64)(unsafe.Add(a, uint32(do)+uint32(_consts[106]))) = hW
		*(*int32)(unsafe.Add(a, _consts[102])) = (rx + 1) & 15
		Fn1998(m, Or, KL)
		a = m.M
		goto ah
	}
	KM = 0
	*(*int32)(unsafe.Add(a, _consts[103])) = ry + 1
	rz = (rx + ry) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(rz)+uint32(_consts[104]))) = KM
	*(*int32)(unsafe.Add(a, uint32(rz)+uint32(_consts[105]))) = rv
	*(*float64)(unsafe.Add(a, uint32(rz)+uint32(_consts[106]))) = hW
	goto pp
gc:
	rB = base.I32_trunc_sat_f64_s(hX)
	if rB != 0 {
		goto pr
	}
ps:
	goto ai
pr:
	KP = *(*int32)(unsafe.Add(a, _consts[40]))
	if rB < 1 {
		goto pt
	}
	if !(uint32(rB) < uint32(KP)) {
	}
pt:
	KQ = 0
	rC = *(*int32)(unsafe.Add(a, _consts[102]))
	rD = *(*int32)(unsafe.Add(a, _consts[103]))
	if rD == 16 {
		dp = rC << 4
		KR = 0
		*(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[104]))) = KR
		KS = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[105])))
		*(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[105]))) = rA
		Os = *(*float64)(unsafe.Add(a, uint32(dp)+uint32(_consts[106])))
		*(*float64)(unsafe.Add(a, uint32(dp)+uint32(_consts[106]))) = hX
		*(*int32)(unsafe.Add(a, _consts[102])) = (rC + 1) & 15
		Fn1998(m, Os, KS)
		a = m.M
		goto ai
	}
	KT = 0
	*(*int32)(unsafe.Add(a, _consts[103])) = rD + 1
	rE = (rC + rD) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(rE)+uint32(_consts[104]))) = KT
	*(*int32)(unsafe.Add(a, uint32(rE)+uint32(_consts[105]))) = rA
	*(*float64)(unsafe.Add(a, uint32(rE)+uint32(_consts[106]))) = hX
	goto ps
gd:
	fh = base.I32_trunc_sat_f64_s(hY)
	if fh != 0 {
		goto pu
	}
	if dq != 4 {
		goto bQ
	}
pu:
	uF = *(*int32)(unsafe.Add(a, _consts[40]))
	if dq&-129 != 67 {
		goto pv
	}
	if uint32(fh) < uint32(uF) {
		goto bQ
	}
pv:
	if fh < 1 {
		goto pw
	}
	if !(uint32(fh) < uint32(uF)) {
	}
pw:
	KW = 0
	rF = *(*int32)(unsafe.Add(a, _consts[102]))
	rG = *(*int32)(unsafe.Add(a, _consts[103]))
	if rG != 16 {
		goto px
	}
	dr = rF << 4
	KX = 0
	*(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[104]))) = KX
	KY = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[105]))) = dq
	Ot = *(*float64)(unsafe.Add(a, uint32(dr)+uint32(_consts[106])))
	*(*float64)(unsafe.Add(a, uint32(dr)+uint32(_consts[106]))) = hY
	*(*int32)(unsafe.Add(a, _consts[102])) = (rF + 1) & 15
	Fn1998(m, Ot, KY)
	a = m.M
	goto dx
bQ:
	goto dx
px:
	KZ = 0
	*(*int32)(unsafe.Add(a, _consts[103])) = rG + 1
	rH = (rF + rG) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(rH)+uint32(_consts[104]))) = KZ
	*(*int32)(unsafe.Add(a, uint32(rH)+uint32(_consts[105]))) = dq
	*(*float64)(unsafe.Add(a, uint32(rH)+uint32(_consts[106]))) = hY
	goto bQ
ge:
	fi = base.I32_trunc_sat_f64_s(hZ)
	if fi != 0 {
		goto py
	}
	if ds != 4 {
		goto bR
	}
py:
	uG = *(*int32)(unsafe.Add(a, _consts[40]))
	if ds&-129 != 67 {
		goto pz
	}
	if uint32(fi) < uint32(uG) {
		goto bR
	}
pz:
	if fi < 1 {
		goto pA
	}
	if !(uint32(fi) < uint32(uG)) {
	}
pA:
	K2 = 0
	rI = *(*int32)(unsafe.Add(a, _consts[102]))
	rJ = *(*int32)(unsafe.Add(a, _consts[103]))
	if rJ != 16 {
		goto pB
	}
	dt = rI << 4
	K3 = 0
	*(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[104]))) = K3
	K4 = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[105]))) = ds
	Ou = *(*float64)(unsafe.Add(a, uint32(dt)+uint32(_consts[106])))
	*(*float64)(unsafe.Add(a, uint32(dt)+uint32(_consts[106]))) = hZ
	*(*int32)(unsafe.Add(a, _consts[102])) = (rI + 1) & 15
	Fn1998(m, Ou, K4)
	a = m.M
	goto dy
bR:
	goto dy
pB:
	K5 = 0
	*(*int32)(unsafe.Add(a, _consts[103])) = rJ + 1
	rK = (rI + rJ) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(rK)+uint32(_consts[104]))) = K5
	*(*int32)(unsafe.Add(a, uint32(rK)+uint32(_consts[105]))) = ds
	*(*float64)(unsafe.Add(a, uint32(rK)+uint32(_consts[106]))) = hZ
	goto bR
gf:
	fj = base.I32_trunc_sat_f64_s(h0)
	if fj != 0 {
		goto pC
	}
	if du != 4 {
		goto bS
	}
pC:
	uH = *(*int32)(unsafe.Add(a, _consts[40]))
	if du&-129 != 67 {
		goto pD
	}
	if uint32(fj) < uint32(uH) {
		goto bS
	}
pD:
	if fj < 1 {
		goto pE
	}
	if !(uint32(fj) < uint32(uH)) {
	}
pE:
	K8 = 0
	rL = *(*int32)(unsafe.Add(a, _consts[102]))
	rM = *(*int32)(unsafe.Add(a, _consts[103]))
	if rM != 16 {
		goto pF
	}
	dv = rL << 4
	K9 = 0
	*(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[104]))) = K9
	La = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[105]))) = du
	Ov = *(*float64)(unsafe.Add(a, uint32(dv)+uint32(_consts[106])))
	*(*float64)(unsafe.Add(a, uint32(dv)+uint32(_consts[106]))) = h0
	*(*int32)(unsafe.Add(a, _consts[102])) = (rL + 1) & 15
	Fn1998(m, Ov, La)
	a = m.M
	goto dz
bS:
	goto dz
pF:
	Lb = 0
	*(*int32)(unsafe.Add(a, _consts[103])) = rM + 1
	rN = (rL + rM) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(rN)+uint32(_consts[104]))) = Lb
	*(*int32)(unsafe.Add(a, uint32(rN)+uint32(_consts[105]))) = du
	*(*float64)(unsafe.Add(a, uint32(rN)+uint32(_consts[106]))) = h0
	goto bS
gg:
	fk = base.I32_trunc_sat_f64_s(h1)
	if fk != 0 {
		goto pG
	}
	if dw != 4 {
		goto bT
	}
pG:
	uI = *(*int32)(unsafe.Add(a, _consts[40]))
	if dw&-129 != 67 {
		goto pH
	}
	if uint32(fk) < uint32(uI) {
		goto bT
	}
pH:
	if fk < 1 {
		goto pI
	}
	if !(uint32(fk) < uint32(uI)) {
	}
pI:
	Le = 0
	rO = *(*int32)(unsafe.Add(a, _consts[102]))
	rP = *(*int32)(unsafe.Add(a, _consts[103]))
	if rP != 16 {
		goto pJ
	}
	dx = rO << 4
	Lf = 0
	*(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[104]))) = Lf
	Lg = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[105]))) = dw
	Ow = *(*float64)(unsafe.Add(a, uint32(dx)+uint32(_consts[106])))
	*(*float64)(unsafe.Add(a, uint32(dx)+uint32(_consts[106]))) = h1
	*(*int32)(unsafe.Add(a, _consts[102])) = (rO + 1) & 15
	Fn1998(m, Ow, Lg)
	a = m.M
	goto dA
bT:
	goto dA
pJ:
	Lh = 0
	*(*int32)(unsafe.Add(a, _consts[103])) = rP + 1
	rQ = (rO + rP) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(rQ)+uint32(_consts[104]))) = Lh
	*(*int32)(unsafe.Add(a, uint32(rQ)+uint32(_consts[105]))) = dw
	*(*float64)(unsafe.Add(a, uint32(rQ)+uint32(_consts[106]))) = h1
	goto bT
gh:
	fl = base.I32_trunc_sat_f64_s(h2)
	if fl != 0 {
		goto pK
	}
	if dy != 4 {
		goto bU
	}
pK:
	uJ = *(*int32)(unsafe.Add(a, _consts[40]))
	if dy&-129 != 67 {
		goto pL
	}
	if uint32(fl) < uint32(uJ) {
		goto bU
	}
pL:
	if fl < 1 {
		goto pM
	}
	if !(uint32(fl) < uint32(uJ)) {
	}
pM:
	Lk = 0
	rR = *(*int32)(unsafe.Add(a, _consts[102]))
	rS = *(*int32)(unsafe.Add(a, _consts[103]))
	if rS != 16 {
		goto pN
	}
	dz = rR << 4
	Ll = 0
	*(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[104]))) = Ll
	Lm = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[105]))) = dy
	Ox = *(*float64)(unsafe.Add(a, uint32(dz)+uint32(_consts[106])))
	*(*float64)(unsafe.Add(a, uint32(dz)+uint32(_consts[106]))) = h2
	*(*int32)(unsafe.Add(a, _consts[102])) = (rR + 1) & 15
	Fn1998(m, Ox, Lm)
	a = m.M
	goto dB
bU:
	goto dB
pN:
	Ln = 0
	*(*int32)(unsafe.Add(a, _consts[103])) = rS + 1
	rT = (rR + rS) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(rT)+uint32(_consts[104]))) = Ln
	*(*int32)(unsafe.Add(a, uint32(rT)+uint32(_consts[105]))) = dy
	*(*float64)(unsafe.Add(a, uint32(rT)+uint32(_consts[106]))) = h2
	goto bU
gi:
	fm = base.I32_trunc_sat_f64_s(h3)
	if fm != 0 {
		goto pO
	}
	if dA != 4 {
		goto bV
	}
pO:
	uK = *(*int32)(unsafe.Add(a, _consts[40]))
	if dA&-129 != 67 {
		goto pP
	}
	if uint32(fm) < uint32(uK) {
		goto bV
	}
pP:
	if fm < 1 {
		goto pQ
	}
	if !(uint32(fm) < uint32(uK)) {
	}
pQ:
	Lq = 0
	rU = *(*int32)(unsafe.Add(a, _consts[102]))
	rV = *(*int32)(unsafe.Add(a, _consts[103]))
	if rV != 16 {
		goto pR
	}
	dB = rU << 4
	Lr = 0
	*(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[104]))) = Lr
	Ls = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[105]))) = dA
	Oy = *(*float64)(unsafe.Add(a, uint32(dB)+uint32(_consts[106])))
	*(*float64)(unsafe.Add(a, uint32(dB)+uint32(_consts[106]))) = h3
	*(*int32)(unsafe.Add(a, _consts[102])) = (rU + 1) & 15
	Fn1998(m, Oy, Ls)
	a = m.M
	goto dC
bV:
	goto dC
pR:
	Lt = 0
	*(*int32)(unsafe.Add(a, _consts[103])) = rV + 1
	rW = (rU + rV) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(rW)+uint32(_consts[104]))) = Lt
	*(*int32)(unsafe.Add(a, uint32(rW)+uint32(_consts[105]))) = dA
	*(*float64)(unsafe.Add(a, uint32(rW)+uint32(_consts[106]))) = h3
	goto bV
gj:
	fn = base.I32_trunc_sat_f64_s(h4)
	if fn != 0 {
		goto pS
	}
	if dC != 4 {
		goto bW
	}
pS:
	uL = *(*int32)(unsafe.Add(a, _consts[40]))
	if dC&-129 != 67 {
		goto pT
	}
	if uint32(fn) < uint32(uL) {
		goto bW
	}
pT:
	if fn < 1 {
		goto pU
	}
	if !(uint32(fn) < uint32(uL)) {
	}
pU:
	Lw = 0
	rX = *(*int32)(unsafe.Add(a, _consts[102]))
	rY = *(*int32)(unsafe.Add(a, _consts[103]))
	if rY != 16 {
		goto pV
	}
	dD = rX << 4
	Lx = 0
	*(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[104]))) = Lx
	Ly = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[105]))) = dC
	Oz = *(*float64)(unsafe.Add(a, uint32(dD)+uint32(_consts[106])))
	*(*float64)(unsafe.Add(a, uint32(dD)+uint32(_consts[106]))) = h4
	*(*int32)(unsafe.Add(a, _consts[102])) = (rX + 1) & 15
	Fn1998(m, Oz, Ly)
	a = m.M
	goto dD
bW:
	goto dD
pV:
	Lz = 0
	*(*int32)(unsafe.Add(a, _consts[103])) = rY + 1
	rZ = (rX + rY) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(rZ)+uint32(_consts[104]))) = Lz
	*(*int32)(unsafe.Add(a, uint32(rZ)+uint32(_consts[105]))) = dC
	*(*float64)(unsafe.Add(a, uint32(rZ)+uint32(_consts[106]))) = h4
	goto bW
gk:
	fo = base.I32_trunc_sat_f64_s(h5)
	if fo != 0 {
		goto pW
	}
	if dE != 4 {
		goto bX
	}
pW:
	uM = *(*int32)(unsafe.Add(a, _consts[40]))
	if dE&-129 != 67 {
		goto pX
	}
	if uint32(fo) < uint32(uM) {
		goto bX
	}
pX:
	if fo < 1 {
		goto pY
	}
	if !(uint32(fo) < uint32(uM)) {
	}
pY:
	LC = 0
	r0 = *(*int32)(unsafe.Add(a, _consts[102]))
	r1 = *(*int32)(unsafe.Add(a, _consts[103]))
	if r1 != 16 {
		goto pZ
	}
	dF = r0 << 4
	LD = 0
	*(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[104]))) = LD
	LE = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[105]))) = dE
	OA = *(*float64)(unsafe.Add(a, uint32(dF)+uint32(_consts[106])))
	*(*float64)(unsafe.Add(a, uint32(dF)+uint32(_consts[106]))) = h5
	*(*int32)(unsafe.Add(a, _consts[102])) = (r0 + 1) & 15
	Fn1998(m, OA, LE)
	a = m.M
	goto dE
bX:
	goto dE
pZ:
	LF = 0
	*(*int32)(unsafe.Add(a, _consts[103])) = r1 + 1
	r2 = (r0 + r1) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(r2)+uint32(_consts[104]))) = LF
	*(*int32)(unsafe.Add(a, uint32(r2)+uint32(_consts[105]))) = dE
	*(*float64)(unsafe.Add(a, uint32(r2)+uint32(_consts[106]))) = h5
	goto bX
gl:
	fp = base.I32_trunc_sat_f64_s(h6)
	if fp != 0 {
		goto p0
	}
	if dG != 4 {
		goto bY
	}
p0:
	uN = *(*int32)(unsafe.Add(a, _consts[40]))
	if dG&-129 != 67 {
		goto p1
	}
	if uint32(fp) < uint32(uN) {
		goto bY
	}
p1:
	if fp < 1 {
		goto p2
	}
	if !(uint32(fp) < uint32(uN)) {
	}
p2:
	LI = 0
	r3 = *(*int32)(unsafe.Add(a, _consts[102]))
	r4 = *(*int32)(unsafe.Add(a, _consts[103]))
	if r4 != 16 {
		goto p3
	}
	dH = r3 << 4
	LJ = 0
	*(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[104]))) = LJ
	LK = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[105]))) = dG
	OB = *(*float64)(unsafe.Add(a, uint32(dH)+uint32(_consts[106])))
	*(*float64)(unsafe.Add(a, uint32(dH)+uint32(_consts[106]))) = h6
	*(*int32)(unsafe.Add(a, _consts[102])) = (r3 + 1) & 15
	Fn1998(m, OB, LK)
	a = m.M
	goto dF
bY:
	goto dF
p3:
	LL = 0
	*(*int32)(unsafe.Add(a, _consts[103])) = r4 + 1
	r5 = (r3 + r4) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(r5)+uint32(_consts[104]))) = LL
	*(*int32)(unsafe.Add(a, uint32(r5)+uint32(_consts[105]))) = dG
	*(*float64)(unsafe.Add(a, uint32(r5)+uint32(_consts[106]))) = h6
	goto bY
gm:
	fq = base.I32_trunc_sat_f64_s(h7)
	if fq != 0 {
		goto p4
	}
	if dI != 4 {
		goto bZ
	}
p4:
	uO = *(*int32)(unsafe.Add(a, _consts[40]))
	if dI&-129 != 67 {
		goto p5
	}
	if uint32(fq) < uint32(uO) {
		goto bZ
	}
p5:
	if fq < 1 {
		goto p6
	}
	if !(uint32(fq) < uint32(uO)) {
	}
p6:
	LO = 0
	r6 = *(*int32)(unsafe.Add(a, _consts[102]))
	r7 = *(*int32)(unsafe.Add(a, _consts[103]))
	if r7 != 16 {
		goto p7
	}
	dJ = r6 << 4
	LP = 0
	*(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[104]))) = LP
	LQ = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[105]))) = dI
	OC = *(*float64)(unsafe.Add(a, uint32(dJ)+uint32(_consts[106])))
	*(*float64)(unsafe.Add(a, uint32(dJ)+uint32(_consts[106]))) = h7
	*(*int32)(unsafe.Add(a, _consts[102])) = (r6 + 1) & 15
	Fn1998(m, OC, LQ)
	a = m.M
	goto dG
bZ:
	goto dG
p7:
	LR = 0
	*(*int32)(unsafe.Add(a, _consts[103])) = r7 + 1
	r8 = (r6 + r7) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(r8)+uint32(_consts[104]))) = LR
	*(*int32)(unsafe.Add(a, uint32(r8)+uint32(_consts[105]))) = dI
	*(*float64)(unsafe.Add(a, uint32(r8)+uint32(_consts[106]))) = h7
	goto bZ
}
func Fn2118(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var ah, et, b, bi, bj, bk, bl, B, h, i, C, bm, ai, bn, bo, K int32
	var aj, L, bp, eu, ev, bq, N, br, ak, ew, e, bs, bt, bu, D, al int32
	var O, P, bv, bw, am, an, bx, f, by, ao, bz, bA, bB, bC, d, bD int32
	var Q, R, bE, bF, S, bG, bH, k, bI, bJ, ap, bK, bL, bM, E, bN int32
	var bO, bP, bQ, bR, ex, bS, bT, aq, T, ar, as, bU, bV, F, bW, bX int32
	var bY, bZ, b0, b1, b2, b3, b4, at, au, b5, b6, b7, b8, b9, av, ca int32
	var ey, G, r, cb, cc, v, cd, ce, cf, ez, eA, eB, eC, aw, cg, ch int32
	var ci, cj, ck, ax, cl, cm, eD, cn, co, cp, ay, cq, cr, cs, ct, eE int32
	var az, cu, aA, eF, aB, aC, cv, U, eG, V, W, cw, cx, aD, aE, cy int32
	var l, cz, cA, aF, cB, cC, cD, cE, cF, cG, c, n, aG, cH, aH, eH int32
	var X, Y, Z, cI, eI, eJ, cJ, aa, ab, aI, ac, cK, cL, cM, aJ, t int32
	var cN, ad, aK, cO, ae, cP, cQ, cR, cS, aL, cT, cU, cV, cW, cX, aM int32
	var w, cY, cZ, c0, c1, c2, x, aN, c3, c4, aO, c5, c6, c7, c8, aP int32
	var c9, da, db, dc, dd, aQ, y, de, df, dg, dh, di, aR, z, dj, dk int32
	var dl, dm, H, dn, do, aS, dp, dq int32
	var dr, ds, dt, du, dv, dw, eK, eL, eM, eN, aT, dx, eO, eP, dy, dz float64
	var dA, dB, dC, aU, aV, dD, dE, dF, eQ, dG, dH, eR, aW, aX, dI, eS float64
	var o, aY, s, dJ, A, dK, dL, g, dM, eT, eU, eV, eW, aZ, dN, eX float64
	var eY, dO, a0, j, u, dP, a1, dQ, dR, dS, eZ, e0, e1, e2, e3, e4 float64
	var e5, e6, a2, dT, dU, e7, e8, dV, a3, dW, e9, dX, a4, dY, fa, fb float64
	var fc, fd, dZ, I, d0, fe, a5, d1, ff, fg, fh, fi, a6, d2, d3, fj float64
	var d4, af, d5, d6, fk, d7, a7, d8, fl, fm, fn, fo, d9, ag, ea, a8 float64
	var a9, eb, ba, ec, bb, ed, ee, bc, bd, fp, be, ef, bf, eg, fq, eh float64
	var J, ei, fr, fs float64
	var ej, p, bg, ek, el, em, en, q, bh, eo, ep, eq, er, es int64
	ah = 0
	et = m.G0
	b = et - 560
	m.G0 = b
	bi = l2 + -3
	bj = 24
	bk = base.I32_div_s(base.I32_extend16_s(bi), bj)
	bl = base.I32_extend16_s(int32(uint32(base.I32_extend16_s(bi-bk*bj))>>15) + bk)
	if ah < bl {
		goto r
	}
	B = ah
s:
	h = B*-24 + l2
	i = *(*int32)(unsafe.Add(a, uint32(l4<<2)+uint32(_consts[332])))
	C = l3 + -1
	bm = i + C
	if bm < 0 {
		goto i
	}
	ai = B - C
	if bm == 0 {
		br = ah
		ak = ai
		goto t
	}
	bn = i + l3
	bo = 2
	K = b + 80
	aj = 0
	L = B<<(uint(bo)%32) - l3<<(uint(bo)%32) + 33732528
u:
	dr = float64(0)
	bp = ai + aj
	if bp <= -1 {
		ds = dr
		goto v
	}
	eu = *(*int32)(unsafe.Add(a, uint32(L+-4)))
	ds = base.F64_convert_i32_s(eu)
v:
	*(*float64)(unsafe.Add(a, uint32(K))) = ds
	if bp < -1 {
		dt = dr
		goto w
	}
	ev = *(*int32)(unsafe.Add(a, uint32(L)))
	dt = base.F64_convert_i32_s(ev)
w:
	bq = 8
	*(*float64)(unsafe.Add(a, uint32(K+bq))) = dt
	N = aj + 2
	if bn&-2 != N {
		K = K + 16
		aj = N
		L = L + bq
		goto u
	}
	if bn&1 == 0 {
		goto i
	}
	br = N
	ak = ai + N
t:
	if 0 <= ak {
		goto x
	}
	du = float64(0)
y:
	*(*float64)(unsafe.Add(a, uint32(b+80+br<<3))) = du
i:
	e = h + -24
	bs = 0
	if bs < i {
		goto z
	}
	bt = bs
A:
	bu = 0
	D = bu
	al = l3<<3 + (b + 80) + -16
B:
	dv = float64(0)
	if C != 0 {
		goto C
	}
	an = 0
	dx = dv
D:
	bx = 3
	eO = *(*float64)(unsafe.Add(a, uint32(l0+an<<(uint(bx)%32))))
	eP = *(*float64)(unsafe.Add(a, uint32(b+80+(D+C-an)<<(uint(bx)%32))))
	dy = base.F64_add(dx, base.F64_mul(eO, eP))
E:
	*(*float64)(unsafe.Add(a, uint32(b+400+D<<3))) = dy
	if base.B2i32(D == bt) == 0 {
		D = D + 1
		al = al + 8
		goto B
	}
	f = 24 - h
	by = -998 - h
	if f < by {
		goto F
	}
	ao = by
G:
	ej = 1
	if h < -1051 {
		goto H
	}
	dz = base.F64_reinterpret_i64(int64(uint64(int64(base.Ui64(int64(4503599627370496))>>(uint(base.I64_extend_i32_u(ao+-1))%64))+ej)>>(uint(ej)%64)) & (base.I64_extend_i32_u(base.B2i32(ao == 53)) ^ -1))
I:
	if -999 < h {
		goto J
	}
	dA = dz
K:
	if 1047 < h {
		goto L
	}
	dB = base.F64_reinterpret_i64(base.I64_extend_i32_u(e)<<52 + 4607182418800017408)
M:
	if h < 24 {
		goto N
	}
	dC = dB
O:
	if e == 1 {
		goto P
	}
	bz = 4194303
Q:
	bA = 48 - h
	bB = b + -4
	bC = 2
	d = i
R:
	bD = d << 3
	aU = *(*float64)(unsafe.Add(a, uint32(b+400+bD)))
	if d == 0 {
		o = aU
		goto j
	}
	if d != 1 {
		goto S
	}
	bG = d
	bH = 0
	aX = aU
T:
	dI = base.F64_convert_i32_s(base.I32_trunc_sat_f64_s(base.F64_mul(aX, float64(5.960464477539063e-08))))
	*(*int32)(unsafe.Add(a, uint32(b+bH<<2))) = base.I32_trunc_sat_f64_s(base.F64_add(aX, base.F64_mul(dI, float64(-1.6777216e+07))))
	eS = *(*float64)(unsafe.Add(a, uint32(b+400+bG<<3+-8)))
	o = base.F64_add(eS, dI)
j:
	if base.F64_ne(o, o) != 0 {
		aY = o
		goto e
	}
	p = base.I64_reinterpret_f64(o)
	if 9218868437227405312 <= uint64(p&9223372036854775807) {
		aY = o
		goto e
	}
	bg = p & int64(-9223372036854775807-1)
	ek = p << 1
	el = int64(uint64(ek) >> 53)
	if el == 0 {
		goto U
	}
	k = base.I32_wrap_i64(el)
V:
	if e < 0 {
		goto W
	}
	if e <= 2046-k {
		goto X
	}
	s = base.F64_copysign(math.Float64frombits(uint64(0x7ff0000000000000)), o)
a:
	dJ = base.F64_add(s, base.F64_mul(base.F64_floor(base.F64_mul(s, float64(0.125))), float64(-8)))
	E = base.I32_trunc_sat_f64_s(dJ)
	A = base.F64_sub(dJ, base.F64_convert_i32_s(E))
	bN = base.B2i32(24 < h)
	if bN == 0 {
		goto Y
	}
	bO = b + d<<2 + -4
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = bP >> (uint(bA) % 32)
	bR = bP - bQ<<(uint(bA)%32)
	*(*int32)(unsafe.Add(a, uint32(bO))) = bR
	aq = bQ + E
	T = bR >> (uint(47-h) % 32)
Z:
	if T < 1 {
		g = A
		G = aq
		r = T
		goto c
	}
	ar = aq + 1
	as = T
aa:
	bU = 0
	if d == 1 {
		b5 = bU
		b6 = bU
		goto ab
	}
	bV = 0
	F = b
	bW = bV
	bX = bV
ac:
	bY = *(*int32)(unsafe.Add(a, uint32(F)))
	if bW == 0 {
		goto ad
	}
	bZ = 16777215
ae:
	*(*int32)(unsafe.Add(a, uint32(F))) = bZ - bY
	b0 = 0
af:
	b1 = F + 4
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	if b0 != 0 {
		goto ag
	}
	b3 = 16777215
ah:
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 - b2
	b4 = 0
	at = 1
ai:
	au = bX + 2
	if d&-2 != au {
		F = F + 8
		bW = at
		bX = au
		goto ac
	}
	if d&1 == 0 {
		av = b4
		goto k
	}
	b5 = at
	b6 = au
ab:
	b7 = b + b6<<2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	if b5 == 0 {
		goto aj
	}
	b9 = 16777215
ak:
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 - b8
	av = 0
k:
	if bN == 0 {
		goto al
	}
	ca = b + d<<2 + -4
	ey = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = ey & bz
al:
	if as != 2 {
		g = A
		G = ar
		r = as
		goto c
	}
	dK = base.F64_sub(float64(1), A)
	if av != 0 {
		goto am
	}
	dL = base.F64_sub(dK, dC)
an:
	g = dL
	G = ar
	r = 2
c:
	if base.F64_ne(g, float64(0)) != 0 {
		goto ao
	}
	if d <= i {
		goto l
	}
	cb = d - i
	cc = cb & 3
	if 4294967292 < uint32(i-d) {
		cj = 0
		ck = d
		goto ap
	}
	v = b + -16 + d<<2
	cd = 0
	ce = cb & -4
	cf = d
aq:
	ez = *(*int32)(unsafe.Add(a, uint32(v)))
	eA = *(*int32)(unsafe.Add(a, uint32(v+4)))
	eB = *(*int32)(unsafe.Add(a, uint32(v+8)))
	eC = *(*int32)(unsafe.Add(a, uint32(v+12)))
	aw = ez | (eA | (eB | (eC | cd)))
	cg = -4
	ch = cf + cg
	ci = ce + cg
	if ci != 0 {
		v = v + -16
		cd = aw
		ce = ci
		cf = ch
		goto aq
	}
	if cc == 0 {
		cp = aw
		goto ar
	}
	cj = aw
	ck = ch
ap:
	ax = bB + ck<<2
	cl = cj
	cm = cc
as:
	eD = *(*int32)(unsafe.Add(a, uint32(ax)))
	cn = eD | cl
	co = cm + -1
	if co != 0 {
		ax = ax + -4
		cl = cn
		cm = co
		goto as
	}
	cp = cn
ar:
	if cp == 0 {
		goto l
	}
	ay = b + d<<2 + -4
	cq = d
	cr = e
at:
	cs = cq + -1
	ct = cr + -24
	eE = *(*int32)(unsafe.Add(a, uint32(ay)))
	if eE == 0 {
		ay = ay + -4
		cq = cs
		cr = ct
		goto at
	}
	c = cs
	n = ct
m:
	if n < 0 {
		goto au
	}
	if uint32(n) <= 1023 {
		goto av
	}
	u = math.Float64frombits(uint64(0x7ff0000000000000))
d:
	if c < 0 {
		goto aw
	}
	if c&1 == 0 {
		goto ax
	}
	X = c
	dP = u
ay:
	if c == 0 {
		goto az
	}
	Y = X<<3 + (b + 400) + -8
	Z = X<<2 + b + -4
	cI = X + 1
	a1 = dP
aA:
	dQ = float64(5.960464477539063e-08)
	dR = base.F64_mul(a1, dQ)
	eI = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*float64)(unsafe.Add(a, uint32(Y))) = base.F64_mul(dR, base.F64_convert_i32_s(eI))
	eJ = *(*int32)(unsafe.Add(a, uint32(Z+4)))
	*(*float64)(unsafe.Add(a, uint32(Y+8))) = base.F64_mul(a1, base.F64_convert_i32_s(eJ))
	cJ = cI + -2
	if cJ != 0 {
		Y = Y + -16
		Z = Z + -8
		cI = cJ
		a1 = base.F64_mul(dR, dQ)
		goto aA
	}
az:
	aa = c
	ab = b + 400 + c<<3
aB:
	aI = c - aa
	if i < aI {
		goto aC
	}
	ac = aI
aD:
	if 0 <= ac {
		goto aE
	}
	a3 = float64(0)
n:
	*(*float64)(unsafe.Add(a, uint32(b+240+aI<<3))) = a3
	if 0 < aa {
		aa = aa + -1
		ab = ab + -8
		goto aB
	}
aw:
	switch l4 {
	default:
	case 1, 2:
		goto aF
	case 3:
		goto aG
	}
	if 0 <= c {
		goto aH
	}
	ag = float64(0)
o:
	if r != 0 {
		goto aI
	}
	ea = ag
aJ:
	*(*float64)(unsafe.Add(a, uint32(l1))) = ea
f:
	m.G0 = b + 560
	return G & 7
r:
	B = bl
	goto s
x:
	ew = *(*int32)(unsafe.Add(a, uint32(ak<<2)+uint32(_consts[333])))
	du = base.F64_convert_i32_s(ew)
	goto y
z:
	bt = i
	goto A
C:
	O = al
	P = l0
	bv = 0
	dw = dv
aK:
	eK = *(*float64)(unsafe.Add(a, uint32(P)))
	bw = 8
	eL = *(*float64)(unsafe.Add(a, uint32(O+bw)))
	eM = *(*float64)(unsafe.Add(a, uint32(P+bw)))
	eN = *(*float64)(unsafe.Add(a, uint32(O)))
	aT = base.F64_add(base.F64_add(dw, base.F64_mul(eK, eL)), base.F64_mul(eM, eN))
	am = bv + -2
	if bu-l3&-2 != am {
		O = O + -16
		P = P + 16
		bv = am
		dw = aT
		goto aK
	}
	if l3&1 == 0 {
		dy = aT
		goto E
	}
	an = 0 - am
	dx = aT
	goto D
F:
	ao = f
	goto G
H:
	dz = float64(0)
	goto I
J:
	dA = base.F64_reinterpret_i64(4607182418800017408 - base.I64_extend_i32_u(f)<<52)
	goto K
L:
	dB = math.Float64frombits(uint64(0x7ff0000000000000))
	goto M
N:
	dC = dA
	goto O
P:
	bz = 8388607
	goto Q
ao:
	if base.F64_ne(g, g) != 0 {
		a0 = g
		goto g
	}
	q = base.I64_reinterpret_f64(g)
	if 9218868437227405312 <= uint64(q&9223372036854775807) {
		a0 = g
		goto g
	}
	bh = q & int64(-9223372036854775807-1)
	eo = q << 1
	ep = int64(uint64(eo) >> 53)
	if ep == 0 {
		goto aL
	}
	l = base.I32_wrap_i64(ep)
aM:
	if f < 0 {
		goto aN
	}
	if f <= 2046-l {
		goto aO
	}
	j = base.F64_copysign(math.Float64frombits(uint64(0x7ff0000000000000)), g)
b:
	if base.F64_ge(j, float64(1.6777216e+07)) == 0 {
		goto aP
	}
	cE = d + 1
	cF = 2
	cG = base.I32_trunc_sat_f64_s(base.F64_mul(j, float64(5.960464477539063e-08)))
	*(*int32)(unsafe.Add(a, uint32(b+cE<<(uint(cF)%32)))) = cG
	*(*int32)(unsafe.Add(a, uint32(b+d<<(uint(cF)%32)))) = base.I32_trunc_sat_f64_s(base.F64_add(j, base.F64_mul(base.F64_convert_i32_s(cG), float64(-1.6777216e+07))))
	c = cE
	n = h
	goto m
S:
	Q = b + 384 + bD
	R = b
	bE = 0
	aV = aU
aQ:
	dD = float64(5.960464477539063e-08)
	dE = base.F64_convert_i32_s(base.I32_trunc_sat_f64_s(base.F64_mul(aV, dD)))
	dF = float64(1.6777216e+07)
	*(*int32)(unsafe.Add(a, uint32(R))) = base.I32_trunc_sat_f64_s(base.F64_sub(aV, base.F64_mul(dE, dF)))
	bF = 8
	eQ = *(*float64)(unsafe.Add(a, uint32(Q+bF)))
	dG = base.F64_add(eQ, dE)
	dH = base.F64_convert_i32_s(base.I32_trunc_sat_f64_s(base.F64_mul(dG, dD)))
	*(*int32)(unsafe.Add(a, uint32(R+4))) = base.I32_trunc_sat_f64_s(base.F64_sub(dG, base.F64_mul(dH, dF)))
	eR = *(*float64)(unsafe.Add(a, uint32(Q)))
	aW = base.F64_add(eR, dH)
	S = bE + 2
	if d&-2 != S {
		Q = Q + -16
		R = R + bF
		bE = S
		aV = aW
		goto aQ
	}
	if d&1 == 0 {
		o = aW
		goto j
	}
	bG = d - S
	bH = S
	aX = aW
	goto T
aR:
	s = base.F64_reinterpret_i64(p - base.I64_extend_i32_u(ap)<<52)
	goto a
e:
	s = aY
	goto a
U:
	k = 11 - base.I32_wrap_i64(base.I64_clz(ek))
	goto V
W:
	bJ = 0
	ap = bJ - e
	if bJ-k < e {
		goto aR
	}
	if -52-k <= e {
		goto aS
	}
	s = base.F64_reinterpret_i64(bg)
	goto a
X:
	bI = k + e
	if !(0 < bI) {
		s = base.F64_reinterpret_i64(p<<(uint(base.I64_extend_i32_u(e))%64) | bg)
		goto a
	}
	if !(0 < k) {
		s = base.F64_reinterpret_i64(p<<(uint(base.I64_extend_i32_u(1-k))%64)&4503599627370495 | base.I64_extend_i32_u(bI)<<52 | bg)
		goto a
	}
	s = base.F64_reinterpret_i64(base.I64_extend_i32_u(e)<<52 + p)
	goto a
aS:
	if 0 < k {
		goto aT
	}
	em = 0
aU:
	bK = 1 - (e + k)
	if ap < bK {
		goto aV
	}
	bL = bK
aW:
	bM = bL + -1
	en = 1
	aY = base.F64_copysign(base.F64_reinterpret_i64(int64(uint64(int64(uint64(em|p&4503599627370495)>>(uint(base.I64_extend_i32_u(bM))%64))+en)>>(uint(en)%64))&(base.I64_extend_i32_u(base.B2i32(base.I64_ctz(p) == base.I64_extend_i32_u(bM&63)))^-1)), o)
	goto e
aT:
	em = 4503599627370496
	goto aU
aV:
	bL = ap
	goto aW
Y:
	if e == 0 {
		ex = *(*int32)(unsafe.Add(a, uint32(b+d<<2+-4)))
		aq = E
		T = ex >> 23
		goto Z
	}
	bS = 0
	if base.F64_ge(A, float64(0.5)) == bS {
		g = A
		G = E
		r = bS
		goto c
	}
	bT = E + 1
	if d != 0 {
		ar = bT
		as = 2
		goto aa
	}
	g = base.F64_sub(float64(1), A)
	G = bT
	r = 2
	goto c
ad:
	if bY != 0 {
		bZ = 16777216
		goto ae
	}
	b0 = 1
	goto af
aX:
	b4 = 1
	at = 0
	goto ai
ag:
	if b2 == 0 {
		goto aX
	}
	b3 = 16777216
	goto ah
aY:
	av = 1
	goto k
aj:
	if b8 == 0 {
		goto aY
	}
	b9 = 16777216
	goto ak
am:
	dL = dK
	goto an
l:
	az = bB + i<<(uint(bC)%32)
	cu = d
aZ:
	aA = cu + 1
	eF = *(*int32)(unsafe.Add(a, uint32(az)))
	if eF == 0 {
		az = az + -4
		cu = aA
		goto aZ
	}
	aB = d
	aC = b + 72 + (l3+d)<<3
a0:
	cv = aB + l3
	U = aB + 1
	eG = *(*int32)(unsafe.Add(a, uint32(B<<(uint(bC)%32)+33732520+U<<2)))
	*(*float64)(unsafe.Add(a, uint32(b+80+cv<<3))) = base.F64_convert_i32_s(eG)
	if C != 0 {
		goto a1
	}
	aE = 0
	dN = float64(0)
a2:
	cy = 3
	eX = *(*float64)(unsafe.Add(a, uint32(l0+aE<<(uint(cy)%32))))
	eY = *(*float64)(unsafe.Add(a, uint32(b+80+(cv-aE)<<(uint(cy)%32))))
	dO = base.F64_add(dN, base.F64_mul(eX, eY))
a3:
	*(*float64)(unsafe.Add(a, uint32(b+400+U<<3))) = dO
	if uint32(U) < uint32(aA) {
		aB = U
		aC = aC + 8
		goto a0
	}
	d = aA
	goto R
a1:
	V = aC
	W = l0
	cw = 0
	dM = float64(0)
a4:
	eT = *(*float64)(unsafe.Add(a, uint32(W)))
	cx = 8
	eU = *(*float64)(unsafe.Add(a, uint32(V+cx)))
	eV = *(*float64)(unsafe.Add(a, uint32(W+cx)))
	eW = *(*float64)(unsafe.Add(a, uint32(V)))
	aZ = base.F64_add(base.F64_add(dM, base.F64_mul(eT, eU)), base.F64_mul(eV, eW))
	aD = cw + -2
	if 0-l3&-2 != aD {
		V = V + -16
		W = W + 16
		cw = aD
		dM = aZ
		goto a4
	}
	if l3&1 == 0 {
		dO = aZ
		goto a3
	}
	aE = 0 - aD
	dN = aZ
	goto a2
aP:
	*(*int32)(unsafe.Add(a, uint32(b+d<<2))) = base.I32_trunc_sat_f64_s(j)
	c = d
	n = e
	goto m
a5:
	j = base.F64_reinterpret_i64(q - base.I64_extend_i32_u(aF)<<52)
	goto b
g:
	j = a0
	goto b
aL:
	l = 11 - base.I32_wrap_i64(base.I64_clz(eo))
	goto aM
aN:
	cA = 0
	aF = cA - f
	if cA-l < f {
		goto a5
	}
	if -52-l <= f {
		goto a6
	}
	j = base.F64_reinterpret_i64(bh)
	goto b
aO:
	cz = l + f
	if !(0 < cz) {
		j = base.F64_reinterpret_i64(q<<(uint(base.I64_extend_i32_u(f))%64) | bh)
		goto b
	}
	if !(0 < l) {
		j = base.F64_reinterpret_i64(q<<(uint(base.I64_extend_i32_u(1-l))%64)&4503599627370495 | base.I64_extend_i32_u(cz)<<52 | bh)
		goto b
	}
	j = base.F64_reinterpret_i64(base.I64_extend_i32_u(f)<<52 + q)
	goto b
a6:
	if 0 < l {
		goto a7
	}
	eq = 0
a8:
	cB = 1 - (f + l)
	if aF < cB {
		goto a9
	}
	cC = cB
ba:
	cD = cC + -1
	er = 1
	a0 = base.F64_copysign(base.F64_reinterpret_i64(int64(uint64(int64(uint64(eq|q&4503599627370495)>>(uint(base.I64_extend_i32_u(cD))%64))+er)>>(uint(er)%64))&(base.I64_extend_i32_u(base.B2i32(base.I64_ctz(q) == base.I64_extend_i32_u(cD&63)))^-1)), g)
	goto g
a7:
	eq = 4503599627370496
	goto a8
a9:
	cC = aF
	goto ba
au:
	aG = 0 - n
	if 4294966273 < uint32(n) {
		goto bb
	}
	if 4294966221 <= uint32(n) {
		goto bc
	}
	u = float64(0)
	goto d
av:
	u = base.F64_reinterpret_i64(base.I64_extend_i32_u(n)<<52 + 4607182418800017408)
	goto d
bc:
	cH = -1022 - n
	if aG < cH {
		goto bd
	}
	aH = cH
be:
	es = 1
	u = base.F64_reinterpret_i64(int64(uint64(int64(base.Ui64(int64(4503599627370496))>>(uint(base.I64_extend_i32_u(aH+-1))%64))+es)>>(uint(es)%64)) & (base.I64_extend_i32_u(base.B2i32(aH == 53)) ^ -1))
	goto d
bb:
	u = base.F64_reinterpret_i64(4607182418800017408 - base.I64_extend_i32_u(aG)<<52)
	goto d
bd:
	aH = aG
	goto be
ax:
	eH = *(*int32)(unsafe.Add(a, uint32(b+c<<2)))
	*(*float64)(unsafe.Add(a, uint32(b+400+c<<3))) = base.F64_mul(u, base.F64_convert_i32_s(eH))
	X = c + -1
	dP = base.F64_mul(u, float64(5.960464477539063e-08))
	goto ay
aE:
	cK = ac + 1
	cL = 3
	cM = cK & cL
	if uint32(cL) <= uint32(ac) {
		goto bf
	}
	cO = 0
	dT = float64(0)
bg:
	ae = cO << 3
	cP = cM
	dU = dT
bh:
	e7 = *(*float64)(unsafe.Add(a, uint32(ae)+uint32(_consts[334])))
	e8 = *(*float64)(unsafe.Add(a, uint32(ab+ae)))
	dV = base.F64_add(dU, base.F64_mul(e7, e8))
	cQ = cP + -1
	if cQ != 0 {
		ae = ae + 8
		cP = cQ
		dU = dV
		goto bh
	}
	a3 = dV
	goto n
aC:
	ac = i
	goto aD
bf:
	aJ = 0
	t = aJ
	cN = aJ
	dS = float64(0)
bi:
	eZ = *(*float64)(unsafe.Add(a, uint32(t)+uint32(_consts[334])))
	ad = ab + t
	e0 = *(*float64)(unsafe.Add(a, uint32(ad)))
	e1 = *(*float64)(unsafe.Add(a, uint32(t)+uint32(_consts[335])))
	e2 = *(*float64)(unsafe.Add(a, uint32(ad+8)))
	e3 = *(*float64)(unsafe.Add(a, uint32(t)+uint32(_consts[336])))
	e4 = *(*float64)(unsafe.Add(a, uint32(ad+16)))
	e5 = *(*float64)(unsafe.Add(a, uint32(t)+uint32(_consts[337])))
	e6 = *(*float64)(unsafe.Add(a, uint32(ad+24)))
	a2 = base.F64_add(base.F64_add(base.F64_add(base.F64_add(dS, base.F64_mul(eZ, e0)), base.F64_mul(e1, e2)), base.F64_mul(e3, e4)), base.F64_mul(e5, e6))
	aK = cN + -4
	if aJ-cK&-4 != aK {
		t = t + 32
		cN = aK
		dS = a2
		goto bi
	}
	if cM == 0 {
		a3 = a2
		goto n
	}
	cO = 0 - aK
	dT = a2
	goto bg
aG:
	a8 = float64(0)
	if c < 1 {
		J = a8
		goto h
	}
	dg = b + 240 + c<<3
	a9 = *(*float64)(unsafe.Add(a, uint32(dg)))
	if c&1 != 0 {
		goto bj
	}
	aR = c
	ec = a9
bk:
	if c == 1 {
		J = a8
		goto h
	}
	z = aR<<3 + (b + 240) + -16
	dj = aR + 2
	bb = ec
bl:
	ed = *(*float64)(unsafe.Add(a, uint32(z)))
	dk = z + 8
	ee = *(*float64)(unsafe.Add(a, uint32(dk)))
	bc = base.F64_add(ee, bb)
	bd = base.F64_add(ed, bc)
	*(*float64)(unsafe.Add(a, uint32(z))) = bd
	*(*float64)(unsafe.Add(a, uint32(z+16))) = base.F64_add(bb, base.F64_sub(ee, bc))
	*(*float64)(unsafe.Add(a, uint32(dk))) = base.F64_add(bc, base.F64_sub(ed, bd))
	dl = dj + -2
	if 2 < dl {
		z = z + -16
		dj = dl
		bb = bd
		goto bl
	}
	if c == 1 {
		J = a8
		goto h
	}
	dm = b + 240 + c<<3
	fp = *(*float64)(unsafe.Add(a, uint32(dm)))
	H = dm + -8
	dn = c + 1
	be = fp
bm:
	ef = *(*float64)(unsafe.Add(a, uint32(H)))
	bf = base.F64_add(ef, be)
	*(*float64)(unsafe.Add(a, uint32(H))) = bf
	*(*float64)(unsafe.Add(a, uint32(H+8))) = base.F64_add(be, base.F64_sub(ef, bf))
	do = dn + -1
	if 2 < uint32(do) {
		H = H + -8
		dn = do
		be = bf
		goto bm
	}
	aS = b + 240 + c<<3
	dp = c + 1
	eg = float64(0)
bn:
	fq = *(*float64)(unsafe.Add(a, uint32(aS)))
	eh = base.F64_add(eg, fq)
	dq = dp + -1
	if 2 < uint32(dq) {
		aS = aS + -8
		dp = dq
		eg = eh
		goto bn
	}
	J = eh
h:
	ei = *(*float64)(unsafe.Add(a, uint32(b)+240))
	if r != 0 {
		goto bo
	}
	*(*float64)(unsafe.Add(a, uint32(l1))) = ei
	*(*float64)(unsafe.Add(a, uint32(l1)+16)) = J
	fr = *(*float64)(unsafe.Add(a, uint32(b)+248))
	*(*float64)(unsafe.Add(a, uint32(l1)+8)) = fr
	goto f
aF:
	if 0 <= c {
		goto bp
	}
	I = float64(0)
p:
	if r != 0 {
		goto bq
	}
	d0 = I
br:
	*(*float64)(unsafe.Add(a, uint32(l1))) = d0
	fe = *(*float64)(unsafe.Add(a, uint32(b)+240))
	a5 = base.F64_sub(fe, I)
	c0 = 1
	if c < c0 {
		af = a5
		goto q
	}
	c1 = 3
	c2 = c & c1
	if uint32(c+-1) < uint32(c1) {
		c4 = c0
		d2 = a5
		goto bs
	}
	x = b + 272
	aN = 0
	d1 = a5
bt:
	ff = *(*float64)(unsafe.Add(a, uint32(x+-24)))
	fg = *(*float64)(unsafe.Add(a, uint32(x+-16)))
	fh = *(*float64)(unsafe.Add(a, uint32(x+-8)))
	fi = *(*float64)(unsafe.Add(a, uint32(x)))
	a6 = base.F64_add(base.F64_add(base.F64_add(base.F64_add(d1, ff), fg), fh), fi)
	c3 = aN + 4
	if c&2147483644 != c3 {
		x = x + 32
		aN = c3
		d1 = a6
		goto bt
	}
	if c2 == 0 {
		af = a6
		goto q
	}
	c4 = aN + 5
	d2 = a6
bs:
	aO = b + 240 + c4<<3
	c5 = c2
	d3 = d2
bu:
	fj = *(*float64)(unsafe.Add(a, uint32(aO)))
	d4 = base.F64_add(d3, fj)
	c6 = c5 + -1
	if c6 != 0 {
		aO = aO + 8
		c5 = c6
		d3 = d4
		goto bu
	}
	af = d4
q:
	if r != 0 {
		goto bv
	}
	d5 = af
bw:
	*(*float64)(unsafe.Add(a, uint32(l1)+8)) = d5
	goto f
bp:
	cR = 3
	if c&cR != cR {
		goto bx
	}
	aM = c
	a4 = float64(0)
by:
	if uint32(c) < 3 {
		I = a4
		goto p
	}
	w = aM<<3 + (b + 240) + -24
	cY = aM + 1
	dY = a4
bz:
	fa = *(*float64)(unsafe.Add(a, uint32(w+24)))
	fb = *(*float64)(unsafe.Add(a, uint32(w+16)))
	fc = *(*float64)(unsafe.Add(a, uint32(w+8)))
	fd = *(*float64)(unsafe.Add(a, uint32(w)))
	dZ = base.F64_add(base.F64_add(base.F64_add(base.F64_add(dY, fa), fb), fc), fd)
	cZ = cY + -4
	if cZ != 0 {
		w = w + -32
		cY = cZ
		dY = dZ
		goto bz
	}
	I = dZ
	goto p
bx:
	cS = 3
	aL = b + 240 + c<<(uint(cS)%32)
	cT = c
	cU = (c + 1) & cS
	dW = float64(0)
bA:
	cV = -1
	cW = cT + cV
	e9 = *(*float64)(unsafe.Add(a, uint32(aL)))
	dX = base.F64_add(dW, e9)
	cX = cU + cV
	if cX != 0 {
		aL = aL + -8
		cT = cW
		cU = cX
		dW = dX
		goto bA
	}
	aM = cW
	a4 = dX
	goto by
bq:
	d0 = base.F64_neg(I)
	goto br
bv:
	d5 = base.F64_neg(af)
	goto bw
aH:
	c7 = 3
	if c&c7 != c7 {
		goto bB
	}
	aQ = c
	a7 = float64(0)
bC:
	if uint32(c) < 3 {
		ag = a7
		goto o
	}
	y = aQ<<3 + (b + 240) + -24
	de = aQ + 1
	d8 = a7
bD:
	fl = *(*float64)(unsafe.Add(a, uint32(y+24)))
	fm = *(*float64)(unsafe.Add(a, uint32(y+16)))
	fn = *(*float64)(unsafe.Add(a, uint32(y+8)))
	fo = *(*float64)(unsafe.Add(a, uint32(y)))
	d9 = base.F64_add(base.F64_add(base.F64_add(base.F64_add(d8, fl), fm), fn), fo)
	df = de + -4
	if df != 0 {
		y = y + -32
		de = df
		d8 = d9
		goto bD
	}
	ag = d9
	goto o
bB:
	c8 = 3
	aP = b + 240 + c<<(uint(c8)%32)
	c9 = c
	da = (c + 1) & c8
	d6 = float64(0)
bE:
	db = -1
	dc = c9 + db
	fk = *(*float64)(unsafe.Add(a, uint32(aP)))
	d7 = base.F64_add(d6, fk)
	dd = da + db
	if dd != 0 {
		aP = aP + -8
		c9 = dc
		da = dd
		d6 = d7
		goto bE
	}
	aQ = dc
	a7 = d7
	goto bC
aI:
	ea = base.F64_neg(ag)
	goto aJ
bj:
	dh = c + -1
	di = b + 240 + dh<<3
	eb = *(*float64)(unsafe.Add(a, uint32(di)))
	ba = base.F64_add(eb, a9)
	*(*float64)(unsafe.Add(a, uint32(di))) = ba
	*(*float64)(unsafe.Add(a, uint32(dg))) = base.F64_add(a9, base.F64_sub(eb, ba))
	aR = dh
	ec = ba
	goto bk
bo:
	*(*float64)(unsafe.Add(a, uint32(l1))) = base.F64_neg(ei)
	*(*float64)(unsafe.Add(a, uint32(l1)+16)) = base.F64_neg(J)
	fs = *(*float64)(unsafe.Add(a, uint32(b)+248))
	*(*float64)(unsafe.Add(a, uint32(l1)+8)) = base.F64_neg(fs)
	goto f
}
