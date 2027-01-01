package p23

import (
	base "github.com/rin2yh/goreact/internal/engineserver/base"
	_ "github.com/rin2yh/goreact/internal/engineserver/p22"
	"math"
	"unsafe"
)

func Fn53(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var ag, b, ah, ai, o, w, aj, ak, x, n, y, al, am, an, ao, z int32
	var i, ap, aq, ar, A, as, at, au, av, B, aw, ax, ay, az, aA, aB int32
	var aC, aD, e, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ int32
	var aR, aS, aT, C, aU, aV, aW, aX, aY, D, k, aZ, f, a0, E, p int32
	var a1, a2, g, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf int32
	var bg, bh, bi, F, bj, bk, bl, bm, bn, G, l, bo, h, bp, H, q int32
	var bq int32
	var c, br, bs, r, bt, bu, I, J, bv, bw, bx, by, j, bz, bA, bB int64
	var bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, K, L, bP int64
	var N, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4 int64
	var b5, b6, b7, b8, O, P, b9, ca, cb, cc, cd, ce, cf, cg, ch, ci int64
	var cj, ck, Q, R, cl, cm, cn, co, s, S, cp, cq, cr, cs, ct, cu int64
	var cv, cw, T, U, cx, cy, cz, cA, cB, cC, cD, cE, V, cF, cG, cH int64
	var cI, cJ, cK, cL, cM, W, X, cN, cO, cP, cQ, t, Y, cR, cS, cT int64
	var cU, cV, cW, cX, cY, Z, aa, cZ, c0, c1, c2, c3, c4, c5, c6, ab int64
	var c7, c8, c9, da, db, dc, dd, de, ac int64
	var df, ad, d, ae, af, dg, dh, di, u, dj, dk, v, dl, dm float64
	ag = m.G0
	b = ag - 2960
	m.G0 = b
	if 33030144 <= uint32(b+880) {
		goto h
	}
	ah = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(ah-(b+880)) < 131073 {
		goto h
	}
	Fn474(m, b+880)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
h:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = c
	o = *(*int32)(unsafe.Add(a, _consts[1]))
	w = o + l1
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(w)+3232)))
	if aj != 7 {
		goto t
	}
	df = *(*float64)(unsafe.Add(a, uint32(w)+3224))
	if base.I32_trunc_sat_f64_u(df) == 0 {
		goto b
	}
t:
	br = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bs
	Fn2110(m, b+2944, b+672, 88664, 1173384)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	ad = *(*float64)(unsafe.Add(a, uint32(b)+2944))
	r = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = r
	*(*float64)(unsafe.Add(a, uint32(l4))) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = 0
	x = base.I32_trunc_sat_f64_u(ad)
	n = o + x
	y = base.I32_wrap_i64(r)
	d = float64(0)
u:
	if r&4294967295 != 72 {
		goto v
	}
	al = *(*int32)(unsafe.Add(a, uint32(n)))
	af = base.F64_convert_i32_u(al)
w:
	if base.F64_lt(d, af) != 0 {
		goto i
	}
x:
	aB = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	switch aB {
	case 0:
		goto y
	default:
	case 7:
		goto z
	}
A:
	W = 4680790324233109504
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = W
	X = 195
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = X
	cN = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = cO
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = X
	Fn1097(m, b+2944, b+416, b+400, -381565839, 1173672)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	cP = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = cQ
	v = *(*float64)(unsafe.Add(a, uint32(b)+864))
	t = *(*int64)(unsafe.Add(a, uint32(b)+872))
	if t&-129 != 67 {
		goto j
	}
	g = base.I32_trunc_sat_f64_u(v)
	a3 = *(*int32)(unsafe.Add(a, _consts[2]))
	if a3 != g {
		goto B
	}
	a4 = 0
	*(*int32)(unsafe.Add(a, _consts[3])) = a4
B:
	a5 = *(*int32)(unsafe.Add(a, _consts[4]))
	if a5 != g {
		goto C
	}
	a6 = 0
	*(*int32)(unsafe.Add(a, _consts[5])) = a6
C:
	a7 = *(*int32)(unsafe.Add(a, _consts[6]))
	if a7 != g {
		goto D
	}
	a8 = 0
	*(*int32)(unsafe.Add(a, _consts[7])) = a8
D:
	a9 = *(*int32)(unsafe.Add(a, _consts[8]))
	if a9 != g {
		goto E
	}
	ba = 0
	*(*int32)(unsafe.Add(a, _consts[9])) = ba
E:
	bb = *(*int32)(unsafe.Add(a, _consts[10]))
	if bb != g {
		goto F
	}
	bc = 0
	*(*int32)(unsafe.Add(a, _consts[11])) = bc
F:
	bd = *(*int32)(unsafe.Add(a, _consts[12]))
	if bd != g {
		goto G
	}
	be = 0
	*(*int32)(unsafe.Add(a, _consts[13])) = be
G:
	bf = *(*int32)(unsafe.Add(a, _consts[14]))
	if bf != g {
		goto H
	}
	bg = 0
	*(*int32)(unsafe.Add(a, _consts[15])) = bg
H:
	bh = *(*int32)(unsafe.Add(a, _consts[16]))
	if bh != g {
		goto j
	}
	bi = 0
	*(*int32)(unsafe.Add(a, _consts[17])) = bi
j:
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = t
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = v
	Y = *(*int64)(unsafe.Add(a, uint32(b)+808))
	F = base.I32_wrap_i64(Y)
	switch F + -58 {
	case 0, 9:
		goto I
	case 1, 2, 3, 4, 5, 6, 7, 8:
		goto k
	default:
	}
	if F != 195 {
		goto k
	}
I:
	cR = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cU
	Fn644(m, b+768, b+384, b+368)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
l:
	bl = *(*int32)(unsafe.Add(a, uint32(b)+776))
	if bl != 58 {
		goto J
	}
	Z = 195
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = Z
	aa = 4680790324233109504
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = aa
	cZ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	c0 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = Z
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = c2
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c0
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cZ
	Fn638(m, b+2944, b+288, b+272, -381565839, b+256, 1)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
m:
	ab = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	dm = *(*float64)(unsafe.Add(a, uint32(b)+2944))
	*(*float64)(unsafe.Add(a, uint32(b)+2944)) = dm
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = ab
	if base.I32_wrap_i64(ab) != 58 {
		goto b
	}
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = c8
	G = b + 2928
	l = b + 240
	bo = m.G0
	h = bo - 32
	m.G0 = h
	bp = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if bp != 58 {
		q = l
		goto K
	}
	c9 = *(*int64)(unsafe.Add(a, uint32(l)+8))
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = da
	db = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(h))) = db
	dc = *(*int64)(unsafe.Add(a, uint32(l)+8))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = dc
	H = h + 16
	Fn2090(m, H, h)
	a = m.M
	q = H
K:
	dd = *(*int64)(unsafe.Add(a, uint32(q)+8))
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(G))) = de
	m.G0 = h + 32
b:
	ac = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ac
	*(*int64)(unsafe.Add(a, uint32(l0))) = ac
	m.G0 = b + 2960
	return
a:
	return
L:
	Fn2001(m, 42, 72808)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = d
	if y != 72 {
		goto M
	}
	if base.F64_gt(d, float64(-1)) == 0 {
		goto n
	}
	if base.F64_lt(d, float64(4.294967296e+09)) == 0 {
		goto n
	}
	i = base.I32_trunc_sat_f64_u(d)
N:
	if 2147483646 < uint32(i) {
		goto o
	}
	if base.F64_ne(d, base.F64_convert_i32_u(i)) != 0 {
		goto o
	}
	ap = *(*int32)(unsafe.Add(a, uint32(n)))
	if uint32(ap) <= uint32(i) {
		goto c
	}
	aq = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if uint32(aq) <= uint32(i) {
		goto c
	}
	ar = *(*int32)(unsafe.Add(a, uint32(n)+4))
	j = *(*int64)(unsafe.Add(a, uint32(o+ar+i<<3)))
	if j == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(j) {
		goto O
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = j
d:
	L = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = L
	bP = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = bP
	if base.I32_wrap_i64(L) != 0 {
		goto P
	}
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = base.F64_convert_i32_u(x)
	N = 72
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = N
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bQ
	Fn1095(m, b+816, b+128, i)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
P:
	bR = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = bS
e:
	B = *(*int32)(unsafe.Add(a, uint32(b)+840))
	switch B + -13 {
	case 0:
		goto Q
	case 1:
		goto R
	default:
	}
	if B == 81 {
		goto S
	}
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = b2
	Fn2110(m, b+2944, b+64, 88160, 1173456)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = b4
f:
	O = *(*int64)(unsafe.Add(a, uint32(b)+824))
	P = *(*int64)(unsafe.Add(a, uint32(b)+872))
	if P&4294967167 != 67 {
		goto T
	}
	if O&4294967167 != 67 {
		goto g
	}
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b))) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cc
	Fn2086(m, b+800, b+16, b)
	a = m.M
p:
	cj = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = ck
	d = base.F64_add(d, float64(1))
	goto u
U:
	bv = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = by
	an = Fn2105(m, b+640, b+624)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if an != -1 {
		goto x
	}
	goto i
v:
	bt = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bu
	Fn1308(m, b+2944, b+656)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	ae = *(*float64)(unsafe.Add(a, uint32(b)+2944))
	I = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*float64)(unsafe.Add(a, uint32(b)+2928)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = I
	*(*float64)(unsafe.Add(a, uint32(b)+2944)) = ae
	J = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = J
	if I != J {
		goto U
	}
	af = ae
	goto w
c:
	K = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = K
	goto d
M:
	if y&-129 != 67 {
		goto V
	}
	bD = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bG
	Fn697(m, b+2944, b+192, b+176)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	bH = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = bI
	goto e
n:
	if base.F64_gt(d, float64(0)) != 0 {
		goto W
	}
	z = 0
X:
	i = z
	goto N
W:
	z = -1
	goto X
o:
	bz = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bC
	Fn1301(m, b+832, b+160, b+144)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto e
O:
	if j&4398046511104 != 0 {
		A = b + 2944
		*(*int64)(unsafe.Add(a, uint32(A)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(A))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(j)), float64(2.251799813685248e+15))
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = int64(uint64(j)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2944)) = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	goto d
V:
	bJ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bM
	Fn1301(m, b+2944, b+224, b+208)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	bN = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = bO
	goto e
R:
	bX = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bY
	Fn1053(m, b+2944, b+96)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = b0
	goto f
Q:
	bT = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bU
	Fn1070(m, b+2944, b+80)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	bV = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = bW
	goto f
S:
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = b6
	Fn736(m, b+2944, b+112)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = b8
	goto f
g:
	cd = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cg
	Fn856(m, b+2944, b+48, b+32)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	ch = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = ci
	goto p
T:
	if P != 1 {
		goto g
	}
	if O != 1 {
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = 1
	dg = *(*float64)(unsafe.Add(a, uint32(b)+864))
	dh = *(*float64)(unsafe.Add(a, uint32(b)+816))
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_add(dg, dh)
	goto p
y:
	Fn2001(m, 42, 72808)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	di = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.I32_trunc_sat_f64_u(di) != 0 {
		goto A
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aC == 0 {
		goto L
	}
	Q = 4680790324233109504
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = Q
	R = 195
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = R
	cl = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = cm
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = R
	Fn1097(m, b+2944, b+608, b+592, -381565839, 1173528)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	cn = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = co
	u = *(*float64)(unsafe.Add(a, uint32(b)+864))
	s = *(*int64)(unsafe.Add(a, uint32(b)+872))
	if s&-129 != 67 {
		goto q
	}
	e = base.I32_trunc_sat_f64_u(u)
	aE = *(*int32)(unsafe.Add(a, _consts[2]))
	if aE != e {
		goto Y
	}
	aF = 0
	*(*int32)(unsafe.Add(a, _consts[3])) = aF
Y:
	aG = *(*int32)(unsafe.Add(a, _consts[4]))
	if aG != e {
		goto Z
	}
	aH = 0
	*(*int32)(unsafe.Add(a, _consts[5])) = aH
Z:
	aI = *(*int32)(unsafe.Add(a, _consts[6]))
	if aI != e {
		goto aa
	}
	aJ = 0
	*(*int32)(unsafe.Add(a, _consts[7])) = aJ
aa:
	aK = *(*int32)(unsafe.Add(a, _consts[8]))
	if aK != e {
		goto ab
	}
	aL = 0
	*(*int32)(unsafe.Add(a, _consts[9])) = aL
ab:
	aM = *(*int32)(unsafe.Add(a, _consts[10]))
	if aM != e {
		goto ac
	}
	aN = 0
	*(*int32)(unsafe.Add(a, _consts[11])) = aN
ac:
	aO = *(*int32)(unsafe.Add(a, _consts[12]))
	if aO != e {
		goto ad
	}
	aP = 0
	*(*int32)(unsafe.Add(a, _consts[13])) = aP
ad:
	aQ = *(*int32)(unsafe.Add(a, _consts[14]))
	if aQ != e {
		goto ae
	}
	aR = 0
	*(*int32)(unsafe.Add(a, _consts[15])) = aR
ae:
	aS = *(*int32)(unsafe.Add(a, _consts[16]))
	if aS != e {
		goto q
	}
	aT = 0
	*(*int32)(unsafe.Add(a, _consts[17])) = aT
q:
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = s
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = u
	S = *(*int64)(unsafe.Add(a, uint32(b)+808))
	C = base.I32_wrap_i64(S)
	switch C + -58 {
	case 0, 9:
		goto af
	case 1, 2, 3, 4, 5, 6, 7, 8:
		goto r
	default:
	}
	if C != 195 {
		goto r
	}
af:
	cp = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = cs
	Fn644(m, b+768, b+576, b+560)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
s:
	aW = *(*int32)(unsafe.Add(a, uint32(b)+776))
	if aW != 58 {
		goto ag
	}
	T = 195
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = T
	U = 4680790324233109504
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = U
	cx = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	cy = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = T
	cz = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = cA
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = cy
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = cx
	Fn638(m, b+2944, b+480, b+464, -381565839, b+448, 1)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
ah:
	V = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	dk = *(*float64)(unsafe.Add(a, uint32(b)+2944))
	*(*float64)(unsafe.Add(a, uint32(b)+2944)) = dk
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = V
	if base.I32_wrap_i64(V) != 58 {
		goto b
	}
	cF = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cG
	D = b + 2928
	k = b + 432
	aZ = m.G0
	f = aZ - 32
	m.G0 = f
	a0 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if a0 != 58 {
		p = k
		goto ai
	}
	cH = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(f))) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = cK
	E = f + 16
	Fn2090(m, E, f)
	a = m.M
	p = E
ai:
	cL = *(*int64)(unsafe.Add(a, uint32(p)+8))
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(D))) = cM
	m.G0 = f + 32
	goto b
r:
	if s != 1 {
		goto aj
	}
	if S == 1 {
		*(*int64)(unsafe.Add(a, uint32(b)+776)) = 1
		dj = *(*float64)(unsafe.Add(a, uint32(b)+800))
		*(*float64)(unsafe.Add(a, uint32(b)+768)) = base.F64_add(u, dj)
		goto s
	}
aj:
	ct = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = cw
	Fn611(m, b+768, b+544, b+528)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	goto s
ag:
	cB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = cE
	Fn727(m, b+2944, b+512, 88096, b+496, 1173600, 1)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	goto ah
k:
	if t != 1 {
		goto ak
	}
	if Y == 1 {
		*(*int64)(unsafe.Add(a, uint32(b)+776)) = 1
		dl = *(*float64)(unsafe.Add(a, uint32(b)+800))
		*(*float64)(unsafe.Add(a, uint32(b)+768)) = base.F64_add(v, dl)
		goto l
	}
ak:
	cV = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cY
	Fn611(m, b+768, b+352, b+336)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	goto l
J:
	c3 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c6
	Fn727(m, b+2944, b+320, 88096, b+304, 1173744, 1)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	goto m
	goto m
}
func Fn56(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var L, b, N, O, P, Q, R, S, T, U, V, W, X, Y, Z, k int32
	var l, n, i, f, aa, ab, ac, e, g, o, ad, p, ae, j, q, r int32
	var af, ag, s, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at int32
	var au, av, aw, ax, ay, az int32
	var c, aA, aB, t, u, aC, aD, aE, aF, aG, v, aH, aI, aJ, aK, w int64
	var x, y, z, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, A, aV, aW int64
	var aX, B, C, D, E, F, h, G, H, aY, aZ, a0, a1, a2, a3, a4 int64
	var a5, a6, a7, a8, a9, ba, bb, bc, I, J, bd, be, bf, bg, bh, bi int64
	var bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw, bx, by int64
	var bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO int64
	var bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4 int64
	var b5, b6, b7, b8, b9, ca, cb, cc, cd, ce, cf, cg, ch int64
	var ci, cj, K, d, ck float64
	L = m.G0
	b = L - 3152
	m.G0 = b
	if 33030144 <= uint32(b+1104) {
		goto c
	}
	N = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(N-(b+1104)) < 131073 {
		goto c
	}
	Fn474(m, b+1104)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = c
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
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = c
	aA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = aB
	Fn2110(m, b+1072, b+752, 89536, 1219824)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = u
	aC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	aD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = aC
	Fn2110(m, b+1040, b+736, 88664, 1219896)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+1048))
	if R != 72 {
		goto f
	}
	S = *(*int32)(unsafe.Add(a, _consts[1]))
	ci = *(*float64)(unsafe.Add(a, uint32(b)+1040))
	T = *(*int32)(unsafe.Add(a, uint32(S+base.I32_trunc_sat_f64_u(ci))))
	v = 1
	K = base.F64_convert_i32_u(T)
g:
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = v
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = K
	aH = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = aI
	Fn2110(m, b+1008, b+704, 101272, 1219968)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = aK
	Fn2110(m, b+992, b+688, 88600, 1220040)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	w = 7
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = w
	x = 0
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = x
	y = 2
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = y
	z = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = z
	aL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = w
	aP = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = z
	Fn46(m, b+1056, b+672, b+656, b+640, b+624, b+608, b+592)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	aT = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aU
	Fn2110(m, b+832, b+576, 74728, 1220112)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = A
	aV = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = aV
	if base.I32_wrap_i64(A) != 72 {
		goto h
	}
	Z = *(*int32)(unsafe.Add(a, _consts[1]))
	k = int32(*(*uint8)(unsafe.Add(a, _consts[18])))
	l = 72
	n = int32(*(*uint16)(unsafe.Add(a, uint32(k<<1)+uint32(_consts[19]))))
	i = k * 12
	f = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[20])))
	aa = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[21])))
	if uint32(aa) <= uint32(f) {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[20]))) = f + n
	ab = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*uint8)(unsafe.Add(a, uint32(ab+int32(uint32(f)>>4)))) = uint8(l)
	e = f
j:
	g = Z + e
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = e + 16
	*(*int32)(unsafe.Add(a, uint32(g))) = 0
	aW = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aX
	o = b + 496
	d = *(*float64)(unsafe.Add(a, uint32(o)))
	B = *(*int64)(unsafe.Add(a, uint32(o)+8))
	C = B + -1
	if 3 < uint64(C) {
		goto b
	}
	switch base.I32_wrap_i64(C) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto k
	}
	D = base.I64_reinterpret_f64(d)
	if 18444492273895866367 < uint64(D) {
		goto l
	}
	E = D
m:
	h = E
d:
	af = 0
	ag = *(*int32)(unsafe.Add(a, _consts[1]))
	s = ag + e
	*(*int32)(unsafe.Add(a, uint32(s))) = 1
	if h == 0 {
		goto n
	}
	G = h
o:
	*(*int64)(unsafe.Add(a, uint32(s+af)+16)) = G
	*(*int32)(unsafe.Add(a, uint32(g))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = base.F64_convert_i32_u(e)
	H = 72
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = H
	aY = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = a0
	Fn669(m, b+832, b+480, b+464)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = a2
p:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+1096))
	if ak != 0 {
		goto q
	}
	Fn2001(m, 42, 72808)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
f:
	aE = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = aF
	Fn1308(m, b+832, b+720)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	aG = *(*int64)(unsafe.Add(a, uint32(b)+840))
	cj = *(*float64)(unsafe.Add(a, uint32(b)+832))
	v = aG
	K = cj
	goto g
h:
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = a4
	Fn2110(m, b+976, b+560, 108584, 1267920)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ba
	Fn1300(m, b+832, b+544, b+528, b+512)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	bb = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = bc
	goto p
i:
	ac = Fn2003(m, n, l)
	a = m.M
	e = ac
	goto j
b:
	h = B<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(d)) | -2251799813685248
	goto d
k:
	if base.F64_ge(d, float64(0)) == 0 {
		goto r
	}
	if base.F64_lt(d, float64(4.294967296e+09)) != 0 {
		goto b
	}
r:
	if base.F64_ge(d, float64(2.251799813685248e+15)) == 0 {
		goto e
	}
	if base.F64_lt(d, float64(2.251804108652544e+15)) == 0 {
		goto e
	}
	r = base.I32_trunc_sat_f64_u(base.F64_add(d, float64(-2.251799813685248e+15)))
s:
	h = base.I64_extend_i32_u(r) | -2212217395085312
	goto d
l:
	E = 9221120237041090560
	goto m
e:
	ad = 0
	p = Fn1981(m, ad, 4)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, _consts[1]))
	j = p + ae
	F = base.I64_trunc_sat_f64_u(base.F64_abs(d))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(j))) = base.F64_lt(d, float64(0))
	if uint64(F) < 4294967296 {
		goto t
	}
	q = 2
u:
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = q
	r = p
	goto s
t:
	q = 1
	goto u
n:
	G = -2243003720663040
	goto o
q:
	I = 0
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = I
	J = 2
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = J
	bd = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = J
	Fn727(m, b+832, b+448, 88600, b+432, 1220184, 1)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	bf = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bk
	Fn2110(m, b+832, b+416, 101248, 1220256)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	bl = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = bl
	ck = *(*float64)(unsafe.Add(a, uint32(b)+832))
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = ck
	bm = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bn
	Fn2110(m, b+832, b+400, 101336, 1220328)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	bo = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = br
	Fn2110(m, b+832, b+384, 89512, 1220400)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	bs = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bv
	Fn2110(m, b+832, b+368, 103352, 1220472)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	bw = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bz
	Fn2110(m, b+960, b+352, 103376, 1220544)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	bA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bB
	Fn2110(m, b+944, b+336, 104104, 1220616)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	bC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bD
	Fn2110(m, b+928, b+320, 101296, 1220688)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	bE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bF
	Fn2110(m, b+912, b+304, 101272, 1220760)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	bG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bH
	Fn2110(m, b+896, b+288, 72848, 1220832)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	bI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bJ
	Fn2110(m, b+880, b+272, 99960, 1220904)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	bK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bL
	Fn2110(m, b+864, b+256, 88680, 1220976)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	bM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bN
	Fn2110(m, b+848, b+240, 101312, 1221048)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	bO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	bR = *(*int64)(unsafe.Add(a, uint32(l4)))
	bS = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bQ
	bU = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b))) = ch
	Fn47(m, l0, l1, b+224, b+208, b+192, b+176, b+160, b+144, b+128, b+112, b+96, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	m.G0 = b + 3152
	return
}
func Fn75(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var cB, b, cC, cD, i, aJ, aK, V, E, cE, cF, cG, cH, g, cI, F int32
	var aL, aM, cJ, aN, cK, aO, aP, cL, n, v, cM, aQ, cN, aR, aS, cO int32
	var cP, W, cQ, cR, cS, G, w, cT, cU, c, aT, X, cV, cW, cX, aU int32
	var aV, aW, aX, Y, cY, Z, aa, cZ, c0, c1, c2, c3, c4, A, x, c5 int32
	var c6, d, aY, ab, c7, c8, c9, aZ, a0, a1, a2, ac, da, ad, ae, db int32
	var dc, B, dd, a3, de, df, af, dg, dh, a4, j, a5, di, dj, dk, dl int32
	var a6, ag, f, a7, dm, dn, a8, do, dp, ah, dq, dr, ds, a9, ai, dt int32
	var du, dv, H, k, I, dw, ba, dx, bb, bc, dy, dz, dA, bd, aj, dB int32
	var dC, dD, J, dE, dF, dG, dH, dI, ak, dJ, dK, dL, K, be, dM, dN int32
	var bf, bg, bh, al, L, dO, dP, dQ, dR, y, dS, bi, dT, bj, dU, bk int32
	var dV, bl, dW, bm, bn, bo, dX, bp, bq, am, dY, dZ, d0, C, d1, d2 int32
	var N, br, d3, bs, bt, an, O, d4, d5, d6, d7, P, d8, d9, Q, bu int32
	var bv, bw, z, ea, eb, bx, ec, ed, o, ee, D, ao, by, ap, ef, eg int32
	var eh, aq, ar, as, ei, ej, bz, bA, ek, el, em, en, h, bB, at, eo int32
	var ep, eq, er, es int32
	var e, bC, bD, et, eu, bE, ev, ew, au, ex, ey, bF, q, bG, bH, ez int64
	var eA, eB, eC, eD, bI, eE, eF, bJ, r, bK, bL, eG, eH, eI, eJ, eK int64
	var bM, eL, eM, eN, eO, R, bN, eP, eQ, eR, bO, bP, eS, eT, eU, eV int64
	var eW, eX, bQ, eY, eZ, e0, s, e1, av, bR, e2, e3, bS, e4, e5, aw int64
	var t, bT, bU, e6, e7, ax, p, e8, e9, bV, fa, fb, bW, fc, fd, ay int64
	var bX, bY, fe, ff, fg, fh, fi, fj, fk, fl, fm, fn, bZ, fo, fp, fq int64
	var fr, fs, ft, fu, b0, b1, fv, fw, fx, fy, az, fz, fA, aA, b2, fB int64
	var fC, fD, fE, fF, fG, fH, S, b3, fI, fJ, fK, fL, fM, b4, fN, fO int64
	var aB, fP, fQ, b5, b6, fR, b7, fS, fT, fU, T, fV, fW, fX, fY, fZ int64
	var f0, f1, f2, f3, b8, u, b9, f4, f5, f6, f7, f8, f9 int64
	var ga, ca, cb, cc, cd, aC, gb, gc, gd, ce, ge, gf, gg, cf, cg, gh float64
	var gi, gj, gk, ch, gl, ci, aD, gm, cj, ck, cl, cm, aE, l, gn, cn float64
	var co, cp, cq, aF, gp, aG, cr, cs, ct, aH, cu, gq, gr, cv, cw, cx float64
	var cy, cz, aI, cA, gs, U, gt, gu, gv float64
	_, _, _ = dg, em, er
	cB = m.G0
	b = cB - 3088
	m.G0 = b
	if 33030144 <= uint32(b+1024) {
		goto x
	}
	cC = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(cC-(b+1024)) < 131073 {
		goto x
	}
	Fn474(m, b+1024)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
x:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = e
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	aJ = int32(*(*uint8)(unsafe.Add(a, _consts[23])))
	aK = int32(*(*uint16)(unsafe.Add(a, uint32(aJ<<1)+uint32(_consts[19]))))
	V = aJ * 12
	E = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[20])))
	cE = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[21])))
	if uint32(cE) <= uint32(E) {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[20]))) = E + aK
	cF = *(*int32)(unsafe.Add(a, _consts[22]))
	cG = 37
	*(*uint8)(unsafe.Add(a, uint32(cF+int32(uint32(E)>>4)))) = uint8(cG)
	g = E
I:
	cI = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(cI+g))) = l1
	F = g + 32
	aL = 0
J:
	aM = 0
	cJ = *(*int32)(unsafe.Add(a, _consts[1]))
	aN = cJ + F
	*(*uint8)(unsafe.Add(a, uint32(aN+-16))) = uint8(aM)
	bC = 0
	*(*int64)(unsafe.Add(a, uint32(aN+-24))) = bC
	cK = *(*int32)(unsafe.Add(a, _consts[1]))
	aO = cK + F
	*(*uint8)(unsafe.Add(a, uint32(aO))) = uint8(aM)
	*(*int64)(unsafe.Add(a, uint32(aO+-8))) = bC
	aP = aL + 2
	if 2 != aP {
		F = F + 32
		aL = aP
		goto J
	}
	cL = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(cL+g)+4)) = 2
	n = i + g
	ga = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(n)+24)) = ga
	bD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*uint8)(unsafe.Add(a, uint32(n)+32)) = uint8(bD)
	v = base.I32_wrap_i64(bD)
	if uint32(v) < 3 {
		goto k
	}
	cM = 0
	aQ = *(*int32)(unsafe.Add(a, _consts[24]))
	if aQ == cM {
		goto k
	}
	if uint32(g) < uint32(aQ) {
		goto K
	}
	cN = *(*int32)(unsafe.Add(a, _consts[25]))
	aR = int32(uint32(g) >> 5)
	aS = cN + aR&134217472 + aR&224
	et = *(*int64)(unsafe.Add(a, uint32(aS)))
	eu = *(*int64)(unsafe.Add(a, uint32(aS)+16))
	if et&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(g)>>4)))%64))&(eu^-1) == 0 {
		goto k
	}
K:
	cO = *(*int32)(unsafe.Add(a, _consts[26]))
	cP = 1
	*(*uint8)(unsafe.Add(a, uint32(cO+int32(uint32(g)>>9)))) = uint8(cP)
k:
	bE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if 1 < uint64(bE+-1) {
		goto L
	}
	ca = *(*float64)(unsafe.Add(a, uint32(l3)))
	cb = float64(0)
	if base.F64_gt(ca, cb)|base.F64_lt(ca, cb) == 1 {
		goto y
	}
l:
	if v != 33 {
		goto M
	}
	eE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = eF
	x = b + 832
	c5 = 0
	c6 = m.G0
	d = c6 - 48
	m.G0 = d
	aY = *(*int32)(unsafe.Add(a, _consts[1]))
	ge = *(*float64)(unsafe.Add(a, uint32(b+656)))
	ab = aY + base.I32_trunc_sat_f64_u(ge)
	c7 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if c7 == c5 {
		goto N
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	if c8 != 0 {
		goto O
	}
N:
	bJ = 0
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = bJ
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = bJ
c:
	bL = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = bL
	eG = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = eG
	aZ = base.I32_wrap_i64(bL)
	if aZ == 33 {
		goto P
	}
	if aZ != 6 {
		goto Q
	}
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(x))) = 4665131079630323712
z:
	m.G0 = d + 48
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = eK
	a0 = b + 640
	a1 = 7648
	a2 = 8
	bM = *(*int64)(unsafe.Add(a, uint32(a0)+8))
	if bM&-129 == 67 {
		goto R
	}
	B = 0
d:
	cg = base.F64_convert_i32_s(B)
S:
	if base.F64_eq(cg, float64(0)) != 0 {
		goto m
	}
T:
	dd = *(*int32)(unsafe.Add(a, uint32(n)))
	a3 = i + dd
	gh = *(*float64)(unsafe.Add(a, uint32(a3)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = gh
	R = 0
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = R
	bN = int64(*(*uint8)(unsafe.Add(a, uint32(a3)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = R
	eP = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = eR
	Fn1300(m, b+992, b+624, b+608, b+592)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	bO = 0
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = bO
	bP = int64(*(*uint32)(unsafe.Add(a, uint32(b)+1000)))
	if bP == 72 {
		goto U
	}
	eS = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = eT
	Fn703(m, b+976, b+576)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	eU = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = eV
	af = b + 560
	dg = 0
	dh = m.G0
	a4 = 48
	j = dh - a4
	m.G0 = j
	gi = *(*float64)(unsafe.Add(a, uint32(af)))
	eW = *(*int64)(unsafe.Add(a, _consts[27]))
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = eW
	eX = *(*int64)(unsafe.Add(a, _consts[28]))
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = eX
	a5 = base.I32_trunc_sat_f64_u(gi)
	Fn2077(m, a5, 4, j+16)
	a = m.M
	di = *(*int32)(unsafe.Add(a, _consts[29]))
	dj = *(*int32)(unsafe.Add(a, _consts[30]))
	*(*float64)(unsafe.Add(a, uint32(j)+32)) = base.F64_convert_i32_s(di - dj)
	bQ = 1
	*(*int64)(unsafe.Add(a, uint32(j)+40)) = bQ
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = bQ
	eY = *(*int64)(unsafe.Add(a, uint32(j)+32))
	*(*int64)(unsafe.Add(a, uint32(j))) = eY
	Fn2077(m, a5, 5, j)
	a = m.M
	eZ = *(*int64)(unsafe.Add(a, uint32(af)+8))
	*(*int64)(unsafe.Add(a, _consts[27])) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(af)))
	*(*int64)(unsafe.Add(a, _consts[28])) = e0
	m.G0 = j + a4
U:
	dk = 0
	dl = *(*int32)(unsafe.Add(a, _consts[31]))
	gj = *(*float64)(unsafe.Add(a, uint32(b)+992))
	a6 = base.I32_trunc_sat_f64_u(gj)
	ag = i + a6
	f = dk
b:
	if bP != 72 {
		goto V
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if a7 <= f {
		goto n
	}
	if uint32(a7) <= uint32(f) {
		goto e
	}
	dm = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	if uint32(dm) <= uint32(f) {
		goto e
	}
	dn = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	s = *(*int64)(unsafe.Add(a, uint32(i+dn+f<<3)))
	if s == 0 {
		goto e
	}
	if 18444492273895866367 < uint64(s) {
		goto W
	}
	p = 1
	k = f + 1
	l = base.F64_reinterpret_i64(s)
f:
	*(*uint8)(unsafe.Add(a, uint32(n)+16)) = uint8(p)
	*(*float64)(unsafe.Add(a, uint32(n)+8)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = p
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = l
	I = base.I32_wrap_i64(p)
	if uint32(I) < 3 {
		goto o
	}
	dw = 0
	ba = *(*int32)(unsafe.Add(a, _consts[24]))
	if ba == dw {
		goto o
	}
	if uint32(g) < uint32(ba) {
		goto X
	}
	dx = *(*int32)(unsafe.Add(a, _consts[25]))
	bb = int32(uint32(g) >> 5)
	bc = dx + bb&134217472 + bb&224
	e8 = *(*int64)(unsafe.Add(a, uint32(bc)))
	e9 = *(*int64)(unsafe.Add(a, uint32(bc)+16))
	if e8&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(g)>>4)))%64))&(e9^-1) == 0 {
		goto o
	}
X:
	dy = *(*int32)(unsafe.Add(a, _consts[26]))
	dz = 1
	*(*uint8)(unsafe.Add(a, uint32(dy+int32(uint32(g)>>9)))) = uint8(dz)
o:
	dA = *(*int32)(unsafe.Add(a, uint32(n)))
	bd = i + dA
	bV = int64(*(*uint8)(unsafe.Add(a, uint32(bd)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = bV
	gn = *(*float64)(unsafe.Add(a, uint32(bd)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = gn
	if bV != 6 {
		goto Y
	}
	fa = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = fb
	Fn581(m, b+768, b+400)
	a = m.M
	bW = *(*int64)(unsafe.Add(a, uint32(b)+776))
	if 1 < uint64(bW+-1) {
		goto Z
	}
	cn = *(*float64)(unsafe.Add(a, uint32(b)+768))
	co = float64(0)
	if base.F64_gt(cn, co)|base.F64_lt(cn, co) == 1 {
		goto A
	}
B:
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = b1
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = b1
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = b0
	fv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	fw = *(*int64)(unsafe.Add(a, uint32(l2)))
	fx = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = fx
	fy = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = fy
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = fw
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = fv
	Fn1300(m, b+3072, b+288, b+272, b+256)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
C:
	az = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	aG = *(*float64)(unsafe.Add(a, uint32(b)+3072))
	*(*float64)(unsafe.Add(a, uint32(b)+3072)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = az
	if 1 < uint64(az+-1) {
		goto aa
	}
	cr = float64(0)
	if base.F64_gt(aG, cr)|base.F64_lt(aG, cr) == 1 {
		f = k
		goto b
	}
D:
	b2 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	cu = *(*float64)(unsafe.Add(a, uint32(l4)))
	if p != 1 {
		goto ab
	}
	if b2 != 1 {
		goto g
	}
	if base.F64_eq(l, cu) != 0 {
		f = k
		goto b
	}
g:
	dN = *(*int32)(unsafe.Add(a, uint32(n)))
	bf = i + dN
	fF = int64(*(*uint8)(unsafe.Add(a, uint32(bf)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = fF
	gq = *(*float64)(unsafe.Add(a, uint32(bf)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = gq
	fG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = fH
	bg = int32(*(*uint8)(unsafe.Add(a, _consts[32])))
	bh = int32(*(*uint16)(unsafe.Add(a, uint32(bg<<1)+uint32(_consts[19]))))
	al = bg * 12
	L = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[20])))
	dO = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[21])))
	if uint32(dO) <= uint32(L) {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[20]))) = L + bh
	dP = *(*int32)(unsafe.Add(a, _consts[22]))
	dQ = 37
	*(*uint8)(unsafe.Add(a, uint32(dP+int32(uint32(L)>>4)))) = uint8(dQ)
	y = L
ad:
	dS = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(dS+y))) = g
	bi = 0
	dT = *(*int32)(unsafe.Add(a, _consts[1]))
	bj = dT + y + bi
	*(*int64)(unsafe.Add(a, uint32(bj)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(bj)+16)) = uint8(bi)
	dU = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(dU+y)+4)) = 1
	bk = i + y
	*(*uint8)(unsafe.Add(a, uint32(bk)+16)) = uint8(I)
	*(*float64)(unsafe.Add(a, uint32(bk)+8)) = l
	dV = 0
	bl = Fn1981(m, dV, 6)
	a = m.M
	dW = *(*int32)(unsafe.Add(a, _consts[1]))
	bm = bl + dW
	*(*int32)(unsafe.Add(a, uint32(bm)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(bm))) = dl + 5
	bn = *(*int32)(unsafe.Add(a, uint32(n)))
	bo = i + bn
	gr = *(*float64)(unsafe.Add(a, uint32(bo)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = gr
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = 37
	S = 0
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = S
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = base.F64_convert_i32_u(bn)
	b3 = int64(*(*uint8)(unsafe.Add(a, uint32(bo)+64)))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = b3
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = b3
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = S
	fI = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = fI
	fJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = fJ
	fK = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = fL
	fM = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = fM
	Fn1307(m, l5, b+192, b+176, b+160, b+144)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	b4 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if 1 < uint64(b4+-1) {
		goto ae
	}
	cv = *(*float64)(unsafe.Add(a, uint32(l5)))
	cw = float64(0)
	bp = base.F64_gt(cv, cw) | base.F64_lt(cv, cw)
	if bp != 0 {
		goto E
	}
	if bp != 0 {
		goto af
	}
	cx = float64(1)
ag:
	U = cx
	N = 2
p:
	br = b + 864
	d3 = 2
	bs = int32(*(*uint8)(unsafe.Add(a, _consts[23])))
	bt = int32(*(*uint16)(unsafe.Add(a, uint32(bs<<1)+uint32(_consts[19]))))
	an = bs * 12
	O = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[20])))
	d4 = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[21])))
	if uint32(d4) <= uint32(O) {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[20]))) = O + bt
	d5 = *(*int32)(unsafe.Add(a, _consts[22]))
	d6 = 7
	*(*uint8)(unsafe.Add(a, uint32(d5+int32(uint32(O)>>4)))) = uint8(d6)
	P = O
ai:
	*(*int64)(unsafe.Add(a, uint32(br)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(br))) = base.F64_convert_i32_u(P)
	d8 = 0
	d9 = *(*int32)(unsafe.Add(a, _consts[1]))
	Q = d9 + P
	*(*uint16)(unsafe.Add(a, uint32(Q)+2)) = uint16(d3)
	*(*uint16)(unsafe.Add(a, uint32(Q))) = uint16(d8)
	*(*int64)(unsafe.Add(a, uint32(Q)+4)) = 65536
	bu = P + 16
	bv = 2147483647
	if uint32(bu) < uint32(bv) {
		goto aj
	}
	bw = bv
ak:
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = bw
	gt = *(*float64)(unsafe.Add(a, uint32(b)+864))
	z = i + base.I32_trunc_sat_f64_u(gt)
	ea = 6
	*(*uint8)(unsafe.Add(a, uint32(z)+16)) = uint8(ea)
	*(*uint8)(unsafe.Add(a, uint32(z)+17)) = uint8(N)
	*(*float64)(unsafe.Add(a, uint32(z)+32)) = U
	*(*float64)(unsafe.Add(a, uint32(z)+24)) = base.F64_convert_i32_u(bl)
	eb = 2
	*(*uint16)(unsafe.Add(a, uint32(z))) = uint16(eb)
	bx = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[33])))
	if bx != 0 {
		goto al
	}
	ec = 0
	ed = m.G0
	o = ed - 32
	m.G0 = o
	ee = *(*int32)(unsafe.Add(a, _consts[1]))
	D = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[34])))
	ao = Fn2071(m, D, D)
	a = m.M
	by = D << 3
	if by == ec {
		goto am
	}
	ap = *(*int32)(unsafe.Add(a, _consts[1]))
	ef = *(*int32)(unsafe.Add(a, uint32(ap+ao)+4))
	base.MemoryCopy(m, ap+ef, ap+72312, by)
am:
	if D < 1 {
		goto an
	}
	eg = 0
	eh = *(*int32)(unsafe.Add(a, _consts[1]))
	aq = 72312
	ar = eg
	as = eh
ao:
	b5 = *(*int64)(unsafe.Add(a, uint32(as+aq)))
	if b5&-8796093022208 != -1618481116086272 {
		bz = as
		goto ap
	}
	ei = Fn2080(m, base.I32_wrap_i64(b5))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(o)+16)) = base.F64_convert_i32_u(ei)
	b6 = 72
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = b6
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = b6
	fR = *(*int64)(unsafe.Add(a, uint32(o)+16))
	*(*int64)(unsafe.Add(a, uint32(o))) = fR
	Fn2077(m, ao, ar, o)
	a = m.M
	ej = *(*int32)(unsafe.Add(a, _consts[1]))
	bz = ej
ap:
	bA = ar + 1
	if D != bA {
		aq = aq + 8
		ar = bA
		as = bz
		goto ao
	}
an:
	m.G0 = o + 32
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = base.F64_convert_i32_u(ao)
	b7 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = b7
	fS = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = fS
	fT = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = fT
	fU = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = fU
	Fn1003(m, b+3072, b+96, 1052136, b+80)
	a = m.M
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
aq:
	T = 0
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = T
	fV = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = fV
	fW = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = fW
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = T
	fX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = fX
	fY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = fY
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = fZ
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = f0
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b))) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = f2
	Fn1939(m, b+3072, b+64, b+48, b+32, b+16, b)
	a = m.M
	el = m.ExcPending
	if el == 0 {
		f = k
		goto b
	}
a:
	return
H:
	cH = Fn2003(m, aK, 37)
	a = m.M
	g = cH
	goto I
m:
	f8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = f8
	f9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = f9
	m.G0 = b + 3088
	return
y:
	if v != 33 {
		goto ar
	}
	ex = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = ey
	w = b + 848
	cT = 0
	cU = m.G0
	c = cU - 48
	m.G0 = c
	aT = *(*int32)(unsafe.Add(a, _consts[1]))
	gb = *(*float64)(unsafe.Add(a, uint32(b+688)))
	X = aT + base.I32_trunc_sat_f64_u(gb)
	cV = *(*int32)(unsafe.Add(a, uint32(X)))
	if cV == cT {
		goto as
	}
	cW = *(*int32)(unsafe.Add(a, uint32(X)+8))
	if cW != 0 {
		goto at
	}
as:
	bF = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = bF
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = bF
h:
	bH = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = bH
	ez = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ez
	aU = base.I32_wrap_i64(bH)
	if aU == 33 {
		goto au
	}
	if aU != 6 {
		goto av
	}
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(w))) = 4665131079630323712
F:
	m.G0 = c + 48
	eC = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = eD
	aV = b + 672
	aW = 7664
	aX = 6
	bI = *(*int64)(unsafe.Add(a, uint32(aV)+8))
	if bI&-129 == 67 {
		goto aw
	}
	A = 0
i:
	ce = base.F64_convert_i32_s(A)
ax:
	if base.F64_ne(ce, float64(0)) != 0 {
		goto T
	}
	goto l
L:
	if bE == 0 {
		goto l
	}
	ev = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = ew
	W = b + 704
	au = *(*int64)(unsafe.Add(a, uint32(W)+8))
	if au != 1 {
		goto ay
	}
	cc = *(*float64)(unsafe.Add(a, uint32(W)))
	cd = float64(0)
	G = base.F64_gt(cc, cd) | base.F64_lt(cc, cd)
q:
	if G == 0 {
		goto l
	}
	goto y
ay:
	aC = *(*float64)(unsafe.Add(a, uint32(W)))
	if au&-129 == 67 {
		cQ = 0
		cR = *(*int32)(unsafe.Add(a, _consts[1]))
		cS = *(*int32)(unsafe.Add(a, uint32(cR+base.I32_trunc_sat_f64_u(aC))))
		G = base.B2i32(cS != cQ)
		goto q
	}
	if au == 4 {
		G = base.F64_ne(aC, float64(0))
		goto q
	}
	G = base.B2i32(base.I32_trunc_sat_f64_u(aC) != 0)
	goto q
ar:
	ce = base.F64_convert_i32_u(base.B2i32(2 < uint32(v&-5)) & base.B2i32(v&-129 != 67))
	goto ax
at:
	cX = *(*int32)(unsafe.Add(a, uint32(X)+4))
	q = *(*int64)(unsafe.Add(a, uint32(aT+cX)))
	if q == 0 {
		bG = 0
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = bG
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = bG
		goto h
	}
	if !(18444492273895866367 < uint64(q)) {
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = q
		goto h
	}
	if q&4398046511104 != 0 {
		Fn1982(m, c+32, q)
		a = m.M
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = int64(uint64(q)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(q))
	goto h
av:
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(w))) = 4665148671816368128
	goto F
au:
	eA = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c))) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = eB
	Fn1045(m, c+32, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = 195
	gc = *(*float64)(unsafe.Add(a, uint32(c)+32))
	*(*float64)(unsafe.Add(a, uint32(w))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(gc))
	goto F
aw:
	gd = *(*float64)(unsafe.Add(a, uint32(aV)))
	Y = base.I32_trunc_sat_f64_u(gd)
	if aW == Y {
		A = 1
		goto i
	}
	cY = 0
	Z = *(*int32)(unsafe.Add(a, _consts[1]))
	aa = Z + Y
	cZ = *(*int32)(unsafe.Add(a, uint32(aa)))
	if cZ != aX {
		goto az
	}
	if bI == 195 {
		goto aA
	}
	c0 = Fn2091(m, aW, Y, aX)
	a = m.M
	A = c0
	goto i
az:
	A = cY
	goto i
aA:
	c1 = *(*int32)(unsafe.Add(a, uint32(aa+4)))
	c2 = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[35])))
	c3 = *(*int32)(unsafe.Add(a, uint32(aa+6)))
	c4 = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[36])))
	A = base.B2i32(c1 == c2) & base.B2i32(c3 == c4)
	goto i
M:
	if v == 6 {
		goto aB
	}
	cf = float64(0)
aC:
	cg = cf
	goto S
O:
	c9 = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	r = *(*int64)(unsafe.Add(a, uint32(aY+c9)))
	if r == 0 {
		bK = 0
		*(*int64)(unsafe.Add(a, uint32(d)+40)) = bK
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = bK
		goto c
	}
	if !(18444492273895866367 < uint64(r)) {
		*(*int64)(unsafe.Add(a, uint32(d)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = r
		goto c
	}
	if r&4398046511104 != 0 {
		Fn1982(m, d+32, r)
		a = m.M
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = int64(uint64(r)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(r))
	goto c
Q:
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(x))) = 4665148671816368128
	goto z
P:
	eH = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(d))) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = eI
	Fn1045(m, d+32, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = 195
	gf = *(*float64)(unsafe.Add(a, uint32(d)+32))
	*(*float64)(unsafe.Add(a, uint32(x))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(gf))
	goto z
R:
	gg = *(*float64)(unsafe.Add(a, uint32(a0)))
	ac = base.I32_trunc_sat_f64_u(gg)
	if a1 == ac {
		B = 1
		goto d
	}
	da = 0
	ad = *(*int32)(unsafe.Add(a, _consts[1]))
	ae = ad + ac
	db = *(*int32)(unsafe.Add(a, uint32(ae)))
	if db != a2 {
		goto aD
	}
	if bM == 195 {
		goto aE
	}
	dc = Fn2091(m, a1, ac, a2)
	a = m.M
	B = dc
	goto d
aD:
	B = da
	goto d
aE:
	eL = *(*int64)(unsafe.Add(a, uint32(ae+4)))
	eM = *(*int64)(unsafe.Add(a, uint32(ad)+uint32(_consts[37])))
	eN = *(*int64)(unsafe.Add(a, uint32(ae+4)))
	eO = *(*int64)(unsafe.Add(a, uint32(ad)+uint32(_consts[37])))
	B = base.B2i32(eL == eM) & base.B2i32(eN == eO)
	goto d
aB:
	cf = float64(1)
	goto aC
n:
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+984))
	if f3 != 0 {
		goto aF
	}
	gu = *(*float64)(unsafe.Add(a, uint32(b)+976))
	if base.I32_trunc_sat_f64_u(gu) == 0 {
		goto m
	}
aF:
	em = 0
	en = m.G0
	h = en - 16
	m.G0 = h
	bB = *(*int32)(unsafe.Add(a, _consts[1]))
	gv = *(*float64)(unsafe.Add(a, _consts[28]))
	at = bB + base.I32_trunc_sat_f64_u(gv)
	eo = *(*int32)(unsafe.Add(a, uint32(at)))
	if uint32(eo) < 5 {
		goto aG
	}
	ep = *(*int32)(unsafe.Add(a, uint32(at)+8))
	if 4 < uint32(ep) {
		goto aH
	}
aG:
	b8 = 0
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = b8
	*(*int64)(unsafe.Add(a, uint32(h))) = b8
j:
	er = 0
	f4 = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, _consts[27])) = f4
	f5 = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, _consts[28])) = f5
	m.G0 = h + 16
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = f6
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = f7
	Fn850(m, b+3072, b+512)
	a = m.M
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	goto m
V:
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = e5
	Fn1135(m, b+3072, b+544)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	aw = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	aD = *(*float64)(unsafe.Add(a, uint32(b)+3072))
	gm = *(*float64)(unsafe.Add(a, uint32(b)+976))
	ah = i + base.I32_trunc_sat_f64_u(gm)
	dq = *(*int32)(unsafe.Add(a, uint32(ah)))
	if uint32(dq) < 3 {
		goto r
	}
	dr = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	if uint32(dr) <= 2 {
		goto r
	}
	ds = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	t = *(*int64)(unsafe.Add(a, uint32(i+ds)+16))
	if t == 0 {
		goto r
	}
	if 18444492273895866367 < uint64(t) {
		goto aI
	}
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = t
s:
	bU = *(*int64)(unsafe.Add(a, uint32(b)+792))
	if 1 < uint64(bU+-1) {
		goto aJ
	}
	cj = *(*float64)(unsafe.Add(a, uint32(b)+784))
	ck = float64(0)
	if base.F64_gt(cj, ck)|base.F64_lt(cj, ck) != 1 {
		p = aw
		k = f
		l = aD
		goto f
	}
	goto n
G:
	p = bS
	k = f + 1
	l = ci
	goto f
e:
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_u(a6)
	bR = 72
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bR
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = e2
	Fn1095(m, b+3072, b+496, f)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	gl = *(*float64)(unsafe.Add(a, uint32(b)+3072))
	bS = e3
	ci = gl
	goto G
W:
	if s&4398046511104 == 0 {
		goto aK
	}
	a8 = b + 3072
	*(*int64)(unsafe.Add(a, uint32(a8)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(a8))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(s)), float64(2.251799813685248e+15))
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	gk = *(*float64)(unsafe.Add(a, uint32(b)+3072))
	av = e1
	ch = gk
aL:
	if base.I32_wrap_i64(av) != 0 {
		bS = av
		ci = ch
		goto G
	}
	goto e
aK:
	av = int64(uint64(s)>>43) & 255
	ch = base.F64_convert_i32_u(base.I32_wrap_i64(s))
	goto aL
r:
	bT = 0
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = bT
	goto s
aI:
	if t&4398046511104 != 0 {
		a9 = b + 784
		*(*int64)(unsafe.Add(a, uint32(a9)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(a9))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(t)), float64(2.251799813685248e+15))
		goto s
	}
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = int64(uint64(t)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = base.F64_convert_i32_u(base.I32_wrap_i64(t))
	goto s
aJ:
	if bU == 0 {
		p = aw
		k = f
		l = aD
		goto f
	}
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = e7
	ai = b + 528
	ax = *(*int64)(unsafe.Add(a, uint32(ai)+8))
	if ax != 1 {
		goto aM
	}
	cl = *(*float64)(unsafe.Add(a, uint32(ai)))
	cm = float64(0)
	H = base.F64_gt(cl, cm) | base.F64_lt(cl, cm)
t:
	if H != 0 {
		goto n
	}
	p = aw
	k = f
	l = aD
	goto f
aM:
	aE = *(*float64)(unsafe.Add(a, uint32(ai)))
	if ax&-129 == 67 {
		dt = 0
		du = *(*int32)(unsafe.Add(a, _consts[1]))
		dv = *(*int32)(unsafe.Add(a, uint32(du+base.I32_trunc_sat_f64_u(aE))))
		H = base.B2i32(dv != dt)
		goto t
	}
	if ax == 4 {
		H = base.F64_ne(aE, float64(0))
		goto t
	}
	H = base.B2i32(base.I32_trunc_sat_f64_u(aE) != 0)
	goto t
Y:
	fm = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = fn
	Fn2110(m, b+3072, b+480, 72288, 1251072)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	gp = *(*float64)(unsafe.Add(a, uint32(b)+3072))
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = gp
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bZ
	fo = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = fu
	Fn1307(m, b+3072, b+464, b+448, b+432, b+416)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	goto C
A:
	bX = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bX
	Fn2110(m, b+912, b+368, 72288, 1065384)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	fe = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	fj = *(*int64)(unsafe.Add(a, uint32(l2)))
	fk = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = fl
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = fj
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = fi
	Fn1307(m, b+3072, b+352, b+336, b+320, b+304)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	goto C
Z:
	if bW == 0 {
		goto B
	}
	fc = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = fd
	aj = b + 384
	ay = *(*int64)(unsafe.Add(a, uint32(aj)+8))
	if ay != 1 {
		goto aN
	}
	cp = *(*float64)(unsafe.Add(a, uint32(aj)))
	cq = float64(0)
	J = base.F64_gt(cp, cq) | base.F64_lt(cp, cq)
u:
	if J == 0 {
		goto B
	}
	goto A
aN:
	aF = *(*float64)(unsafe.Add(a, uint32(aj)))
	if ay&-129 == 67 {
		dB = 0
		dC = *(*int32)(unsafe.Add(a, _consts[1]))
		dD = *(*int32)(unsafe.Add(a, uint32(dC+base.I32_trunc_sat_f64_u(aF))))
		J = base.B2i32(dD != dB)
		goto u
	}
	if ay == 4 {
		J = base.F64_ne(aF, float64(0))
		goto u
	}
	J = base.B2i32(base.I32_trunc_sat_f64_u(aF) != 0)
	goto u
aa:
	if az == 0 {
		goto D
	}
	fz = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = fA
	ak = b + 240
	aA = *(*int64)(unsafe.Add(a, uint32(ak)+8))
	if aA != 1 {
		goto aO
	}
	cs = *(*float64)(unsafe.Add(a, uint32(ak)))
	ct = float64(0)
	K = base.F64_gt(cs, ct) | base.F64_lt(cs, ct)
v:
	if K != 0 {
		f = k
		goto b
	}
	goto D
aO:
	aH = *(*float64)(unsafe.Add(a, uint32(ak)))
	if aA&-129 == 67 {
		dJ = 0
		dK = *(*int32)(unsafe.Add(a, _consts[1]))
		dL = *(*int32)(unsafe.Add(a, uint32(dK+base.I32_trunc_sat_f64_u(aH))))
		K = base.B2i32(dL != dJ)
		goto v
	}
	if aA == 4 {
		K = base.F64_ne(aH, float64(0))
		goto v
	}
	K = base.B2i32(base.I32_trunc_sat_f64_u(aH) != 0)
	goto v
ab:
	be = base.I32_wrap_i64(b2)
	if I&-129 != 67 {
		goto aP
	}
	if be&-129 == 67 {
		goto aQ
	}
aP:
	if I != be {
		goto g
	}
	if base.I32_trunc_sat_f64_u(l) == base.I32_trunc_sat_f64_u(cu) {
		f = k
		goto b
	}
	goto g
aQ:
	fB = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = fB
	fC = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = fC
	fD = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = fE
	dM = Fn2093(m, b+224, b+208)
	a = m.M
	if dM != 0 {
		f = k
		goto b
	}
	goto g
ac:
	dR = Fn2003(m, bh, 37)
	a = m.M
	y = dR
	goto ad
E:
	fP = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = fP
	fQ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = fQ
	Fn2110(m, b+3072, b+112, 6248, 1065456)
	a = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3080)))
	gs = *(*float64)(unsafe.Add(a, uint32(b)+3072))
	U = gs
	N = d2
	goto p
ae:
	bq = 2
	if base.B2i32(b4 == 0) == 0 {
		goto aR
	}
	U = float64(1)
	N = bq
	goto p
af:
	cx = float64(0)
	goto ag
aR:
	fN = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = fN
	fO = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = fO
	am = b + 128
	aB = *(*int64)(unsafe.Add(a, uint32(am)+8))
	if aB != 1 {
		goto aS
	}
	cy = *(*float64)(unsafe.Add(a, uint32(am)))
	cz = float64(0)
	C = base.F64_gt(cy, cz) | base.F64_lt(cy, cz)
w:
	if C != 0 {
		goto E
	}
	if C != 0 {
		goto aT
	}
	cA = float64(1)
aU:
	U = cA
	N = bq
	goto p
aS:
	aI = *(*float64)(unsafe.Add(a, uint32(am)))
	if aB&-129 == 67 {
		dY = 0
		dZ = *(*int32)(unsafe.Add(a, _consts[1]))
		d0 = *(*int32)(unsafe.Add(a, uint32(dZ+base.I32_trunc_sat_f64_u(aI))))
		C = base.B2i32(d0 != dY)
		goto w
	}
	if aB == 4 {
		C = base.F64_ne(aI, float64(0))
		goto w
	}
	C = base.B2i32(base.I32_trunc_sat_f64_u(aI) != 0)
	goto w
aT:
	cA = float64(0)
	goto aU
ah:
	d7 = Fn2003(m, bt, 7)
	a = m.M
	P = d7
	goto ai
aj:
	bw = bu
	goto ak
al:
	*(*uint16)(unsafe.Add(a, uint32(z)+6)) = uint16(bx)
	goto aq
aH:
	eq = *(*int32)(unsafe.Add(a, uint32(at)+4))
	u = *(*int64)(unsafe.Add(a, uint32(bB+eq)+32))
	if u == 0 {
		b9 = 0
		*(*int64)(unsafe.Add(a, uint32(h)+8)) = b9
		*(*int64)(unsafe.Add(a, uint32(h))) = b9
		goto j
	}
	if !(18444492273895866367 < uint64(u)) {
		*(*int64)(unsafe.Add(a, uint32(h)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(h))) = u
		goto j
	}
	if u&4398046511104 != 0 {
		Fn1982(m, h, u)
		a = m.M
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = int64(uint64(u)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(h))) = base.F64_convert_i32_u(base.I32_wrap_i64(u))
	goto j
}
func Fn100(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var a7, b, a8, a9, ba, o, e, bb, W, bc, X, Y, bd, be, bf, bg int32
	var Z, bh, aa, ab, bi, bj, ac, bk, A, p, bl, B, q, r, s, bm int32
	var ad, ae, bn, bo, bp, bq, br, bs, bt, bu, bv, af, i, bw, bx, by int32
	var ag, bz, bA, bB, bC, ah, j, bD, bE, bF, ai, bG, bH, bI, bJ, bK int32
	var C, bL, bM, bN, t, bO, bP, D, E, F, bQ, bR, aj, ak, G, u int32
	var bS, bT, bU, bV, n, al, bW, v, am, bX, an, bY, H, ao, ap, bZ int32
	var b0, aq, ar, b1, as, b2, I, at, au, b3, av, b4, b5, J, K, L int32
	var b6 int32
	var c, aw, b7, b8, ax, b9, ca, ay, N, O, cb, az, aA, cc, cd, aB int64
	var aC, ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, aD, co, cp, cq, cr int64
	var cs, ct, k, cu, cv, cw, cx, cy, cz, cA, cB, cC, cD, cE, cF, cG int64
	var cH, cI, cJ, aE, aF, cK, aG, cL, cM, cN, cO, cP, l, cQ, P, aH int64
	var cR, cS, Q, cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5 int64
	var c6, c7, c8, w, c9, da, db, dc, dd, de, aI, df, dg, R, aJ, aK int64
	var dh, di, dj, dk, dl, dm, dn, do, dp, dq, dr, ds, x, dt, du, dv int64
	var dw, aL, dx, dy, aM, aN, aO, aP, aQ, y, aR, dz, dA, aS, aT, aU int64
	var aV, aW, z, aX, dB, dC, dD, dE, dF, dG, dH, dI, dJ, dK, dL, dM int64
	var dN, dO, aY, S, aZ, a0, dP, d, dQ, dR, dS, dT, dU, a1, dV, T float64
	var U, a2, a3, a4, a5, V, f, a6, dW, dX, g, h, dY float64
	_, _ = bm, br
	a7 = m.G0
	b = a7 - 2976
	m.G0 = b
	if 33030144 <= uint32(b+912) {
		goto o
	}
	a8 = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(a8-(b+912)) < 131073 {
		goto o
	}
	Fn474(m, b+912)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
o:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = c
	Fn98(m, b+896, l1)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, _consts[1]))
	e = o + l1
	dN = *(*float64)(unsafe.Add(a, uint32(b)+896))
	*(*float64)(unsafe.Add(a, uint32(e)+2360)) = dN
	aw = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*uint8)(unsafe.Add(a, uint32(e)+2368)) = uint8(aw)
	if uint32(base.I32_wrap_i64(aw)) < 3 {
		goto e
	}
	bb = 0
	W = *(*int32)(unsafe.Add(a, _consts[24]))
	if W == bb {
		goto e
	}
	if uint32(l1) < uint32(W) {
		goto F
	}
	bc = *(*int32)(unsafe.Add(a, _consts[25]))
	X = int32(uint32(l1) >> 5)
	Y = bc + X&134217472 + X&224
	b7 = *(*int64)(unsafe.Add(a, uint32(Y)))
	b8 = *(*int64)(unsafe.Add(a, uint32(Y)+16))
	if b7&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(b8^-1) == 0 {
		goto e
	}
F:
	bd = *(*int32)(unsafe.Add(a, _consts[26]))
	be = 1
	*(*uint8)(unsafe.Add(a, uint32(bd+int32(uint32(l1)>>9)))) = uint8(be)
e:
	Fn259(m, b+896, l1)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	dO = *(*float64)(unsafe.Add(a, uint32(b)+896))
	*(*float64)(unsafe.Add(a, uint32(e)+2392)) = dO
	ax = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*uint8)(unsafe.Add(a, uint32(e)+2400)) = uint8(ax)
	if uint32(base.I32_wrap_i64(ax)) < 3 {
		goto f
	}
	bg = 0
	Z = *(*int32)(unsafe.Add(a, _consts[24]))
	if Z == bg {
		goto f
	}
	if uint32(l1) < uint32(Z) {
		goto G
	}
	bh = *(*int32)(unsafe.Add(a, _consts[25]))
	aa = int32(uint32(l1) >> 5)
	ab = bh + aa&134217472 + aa&224
	b9 = *(*int64)(unsafe.Add(a, uint32(ab)))
	ca = *(*int64)(unsafe.Add(a, uint32(ab)+16))
	if b9&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(ca^-1) == 0 {
		goto f
	}
G:
	bi = *(*int32)(unsafe.Add(a, _consts[26]))
	bj = 1
	*(*uint8)(unsafe.Add(a, uint32(bi+int32(uint32(l1)>>9)))) = uint8(bj)
f:
	ay = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	aY = *(*float64)(unsafe.Add(a, uint32(l5)))
	ac = base.I32_wrap_i64(ay) | base.I32_trunc_sat_f64_u(aY)
	if ac != 0 {
		goto H
	}
	N = 7
I:
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = N
	if ac != 0 {
		goto J
	}
	S = float64(0)
K:
	*(*float64)(unsafe.Add(a, uint32(l5))) = S
	aZ = *(*float64)(unsafe.Add(a, uint32(e)+2392))
	O = int64(*(*uint8)(unsafe.Add(a, uint32(e)+2400)))
	if O != 7 {
		goto L
	}
	if base.I32_trunc_sat_f64_u(aZ) == 0 {
		goto c
	}
L:
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = O
	cb = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = cb
	Fn2110(m, b+2960, b+624, 99784, 1137456)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	az = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = az
	a0 = *(*float64)(unsafe.Add(a, uint32(b)+2960))
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = a0
	if base.I32_wrap_i64(az) != 7 {
		goto M
	}
	if base.I32_trunc_sat_f64_u(a0) == 0 {
		goto c
	}
M:
	A = base.I32_trunc_sat_f64_u(S)
	p = base.I32_wrap_i64(N)
	if p != 7 {
		goto N
	}
	if A == 0 {
		goto c
	}
N:
	aA = 1
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = aA
	cc = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = cd
	aB = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aA
	Fn1301(m, b+848, b+608, b+592)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	dP = *(*float64)(unsafe.Add(a, uint32(b)+848))
	B = base.I32_trunc_sat_f64_u(dP)
	aC = int64(*(*uint32)(unsafe.Add(a, uint32(b)+856)))
	if aC != 7 {
		goto p
	}
	if B != 0 {
		goto p
	}
	f = float64(0)
b:
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = f
	a6 = float64(0)
	if base.F64_gt(f, a6)|base.F64_lt(f, a6) != 1 {
		goto c
	}
	aJ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = aJ
	aK = 1
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = aK
	dh = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = di
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aK
	Fn1301(m, b+2960, b+176, b+160)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	dj = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = dk
	bP = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bP == 0 {
		goto O
	}
	dl = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = do
	D = b + 144
	E = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if E < 6 {
		goto q
	}
	if E&2147483519 == 67 {
		goto q
	}
	dW = *(*float64)(unsafe.Add(a, uint32(D)))
	if base.B2i32(E != 7)|base.B2i32(base.I32_trunc_sat_f64_u(dW) != 0) != 0 {
		F = D
		goto P
	}
q:
	F = b + 128
P:
	dp = *(*int64)(unsafe.Add(a, uint32(F)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(F)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dq
g:
	m.G0 = b + 2976
	return
a:
	return
H:
	N = ay
	goto I
J:
	S = aY
	goto K
Q:
	Fn2001(m, 42, 72808)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	x = 0
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = x
	dt = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = du
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = x
	Fn1311(m, b+2960, b+112, b+96)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	dv = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(l4))) = dw
	aL = int64(*(*uint8)(unsafe.Add(a, uint32(e)+2400)))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = aL
	dX = *(*float64)(unsafe.Add(a, uint32(e)+2392))
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = dX
	bR = 2
	aj = int32(*(*uint8)(unsafe.Add(a, _consts[18])))
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(aj<<1)+uint32(_consts[19]))))
	G = aj * 12
	u = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[20])))
	bS = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[21])))
	if uint32(bS) <= uint32(u) {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[20]))) = u + ak
	bT = *(*int32)(unsafe.Add(a, _consts[22]))
	bU = 72
	*(*uint8)(unsafe.Add(a, uint32(bT+int32(uint32(u)>>4)))) = uint8(bU)
	n = u
S:
	al = 0
	bW = *(*int32)(unsafe.Add(a, _consts[1]))
	v = bW + n
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = al
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = bR
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = n + 16
	*(*int32)(unsafe.Add(a, uint32(v))) = al
	dx = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dy
	am = b + 80
	g = *(*float64)(unsafe.Add(a, uint32(am)))
	aM = *(*int64)(unsafe.Add(a, uint32(am)+8))
	aN = aM + -1
	if 3 < uint64(aN) {
		goto h
	}
	switch base.I32_wrap_i64(aN) {
	default:
	case 1, 2:
		goto h
	case 3:
		goto T
	}
	aO = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(aO) {
		goto U
	}
	aP = aO
V:
	y = aP
r:
	bZ = 0
	b0 = *(*int32)(unsafe.Add(a, _consts[1]))
	aq = b0 + n
	*(*int32)(unsafe.Add(a, uint32(aq))) = 1
	if y == 0 {
		goto W
	}
	aR = y
X:
	*(*int64)(unsafe.Add(a, uint32(aq+bZ)+16)) = aR
	dz = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dA
	ar = b + 64
	h = *(*float64)(unsafe.Add(a, uint32(ar)))
	aS = *(*int64)(unsafe.Add(a, uint32(ar)+8))
	aT = aS + -1
	if 3 < uint64(aT) {
		goto i
	}
	switch base.I32_wrap_i64(aT) {
	default:
	case 1, 2:
		goto i
	case 3:
		goto Y
	}
	aU = base.I64_reinterpret_f64(h)
	if 18444492273895866367 < uint64(aU) {
		goto Z
	}
	aV = aU
aa:
	z = aV
s:
	b3 = *(*int32)(unsafe.Add(a, _consts[1]))
	av = b3 + n
	*(*int32)(unsafe.Add(a, uint32(av))) = 2
	if z == 0 {
		goto ab
	}
	aX = z
ac:
	*(*int64)(unsafe.Add(a, uint32(av+8)+16)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = base.F64_convert_i32_u(n)
	if aL == 0 {
		goto Q
	}
	dB = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dE
	Fn727(m, b+2960, b+48, 99784, b+32, 1137528, 1)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if b5 == 0 {
		goto ad
	}
	dF = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dI
	J = b + 16
	K = *(*int32)(unsafe.Add(a, uint32(J)+8))
	if K < 6 {
		goto t
	}
	if K&2147483519 == 67 {
		goto t
	}
	dY = *(*float64)(unsafe.Add(a, uint32(J)))
	if base.B2i32(K != 7)|base.B2i32(base.I32_trunc_sat_f64_u(dY) != 0) != 0 {
		L = J
		goto ae
	}
t:
	L = b
ae:
	dJ = *(*int64)(unsafe.Add(a, uint32(L)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(L)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dK
	goto g
p:
	q = o + B
	r = o + A
	s = base.I32_wrap_i64(aC)
	bm = base.B2i32(s != 72)
	ad = -129
	ae = 67
	d = float64(0)
af:
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = d
	if s != 72 {
		goto ag
	}
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = 1
	bn = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = base.F64_convert_i32_u(bn)
ah:
	cg = *(*int64)(unsafe.Add(a, uint32(b)+904))
	if cg != 1 {
		goto u
	}
	ch = *(*int64)(unsafe.Add(a, uint32(b)+872))
	if ch != 1 {
		goto u
	}
	dQ = *(*float64)(unsafe.Add(a, uint32(b)+896))
	dR = *(*float64)(unsafe.Add(a, uint32(b)+864))
	if base.F64_lt(dQ, dR) != 0 {
		goto v
	}
	f = float64(1)
	goto b
ag:
	ce = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = cf
	Fn1308(m, b+864, b+576)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	goto ah
v:
	br = base.B2i32(p != 72)
	if p != 72 {
		goto ai
	}
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = 1
	bs = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = base.F64_convert_i32_u(bs)
aj:
	*(*float64)(unsafe.Add(a, uint32(b)+2960)) = d
	aD = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = aD
	co = *(*int64)(unsafe.Add(a, uint32(b)+840))
	if co != aD {
		goto ak
	}
	dS = *(*float64)(unsafe.Add(a, uint32(b)+832))
	if base.F64_lt(d, dS) != 0 {
		goto w
	}
	f = float64(1)
	goto b
u:
	ci = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = cl
	bp = Fn2105(m, b+560, b+544)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	if bp == -1 {
		goto v
	}
	f = float64(1)
	goto b
ai:
	cm = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = cn
	Fn1308(m, b+832, b+528)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	goto aj
w:
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = d
	ct = int64(*(*uint8)(unsafe.Add(a, uint32(e)+2576)))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = ct
	dT = *(*float64)(unsafe.Add(a, uint32(e)+2568))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = dT
	if p != 72 {
		goto al
	}
	if base.F64_gt(d, float64(-1)) == 0 {
		goto x
	}
	if base.F64_lt(d, float64(4.294967296e+09)) == 0 {
		goto x
	}
	i = base.I32_trunc_sat_f64_u(d)
am:
	if 2147483646 < uint32(i) {
		goto y
	}
	if base.F64_ne(d, base.F64_convert_i32_u(i)) != 0 {
		goto y
	}
	bw = *(*int32)(unsafe.Add(a, uint32(r)))
	if uint32(bw) <= uint32(i) {
		goto j
	}
	bx = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if uint32(bx) <= uint32(i) {
		goto j
	}
	by = *(*int32)(unsafe.Add(a, uint32(r)+4))
	k = *(*int64)(unsafe.Add(a, uint32(o+by+i<<3)))
	if k == 0 {
		goto j
	}
	if 18444492273895866367 < uint64(k) {
		goto an
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = k
k:
	aF = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = aF
	cK = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = cK
	if base.I32_wrap_i64(aF) != 0 {
		goto ao
	}
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = base.F64_convert_i32_u(A)
	aG = 72
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aG
	cL = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cL
	Fn1095(m, b+784, b+384, i)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
ao:
	cM = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = cN
l:
	cO = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = cP
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = d
	if s != 72 {
		goto ap
	}
	if base.F64_gt(d, float64(-1)) == 0 {
		goto z
	}
	if base.F64_lt(d, float64(4.294967296e+09)) == 0 {
		goto z
	}
	j = base.I32_trunc_sat_f64_u(d)
aq:
	if 2147483646 < uint32(j) {
		goto A
	}
	if base.F64_ne(d, base.F64_convert_i32_u(j)) != 0 {
		goto A
	}
	bD = *(*int32)(unsafe.Add(a, uint32(q)))
	if uint32(bD) <= uint32(j) {
		goto d
	}
	bE = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if uint32(bE) <= uint32(j) {
		goto d
	}
	bF = *(*int32)(unsafe.Add(a, uint32(q)+4))
	l = *(*int64)(unsafe.Add(a, uint32(o+bF+j<<3)))
	if l == 0 {
		goto d
	}
	if 18444492273895866367 < uint64(l) {
		goto ar
	}
	Q = 1
	T = base.F64_reinterpret_i64(l)
B:
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = Q
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = T
m:
	w = 0
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = w
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = da
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = w
	db = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = de
	Fn1307(m, b+688, b+256, b+240, b+224, b+208)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	aI = *(*int64)(unsafe.Add(a, uint32(b)+696))
	if 1 < uint64(aI+-1) {
		goto as
	}
	U = float64(0)
	a2 = *(*float64)(unsafe.Add(a, uint32(b)+688))
	if base.F64_gt(a2, U)|base.F64_lt(a2, U) == 1 {
		goto C
	}
	f = U
	goto b
ak:
	cp = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = cs
	bu = Fn2105(m, b+512, b+496)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	if bu == -1 {
		goto w
	}
	f = float64(1)
	goto b
j:
	aE = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = aE
	goto k
al:
	if p&ad != ae {
		goto at
	}
	cy = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = cB
	Fn697(m, b+2960, b+448, b+432)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	cC = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = cD
	goto l
x:
	if base.F64_gt(d, float64(0)) != 0 {
		goto au
	}
	af = 0
av:
	i = af
	goto am
au:
	af = -1
	goto av
y:
	cu = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cx
	Fn1301(m, b+800, b+416, b+400)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	goto l
an:
	if k&4398046511104 != 0 {
		ag = b + 2960
		*(*int64)(unsafe.Add(a, uint32(ag)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ag))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = int64(uint64(k)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2960)) = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	goto k
at:
	cE = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = cH
	Fn1301(m, b+2960, b+480, b+464)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	cI = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = cJ
	goto l
ap:
	if s&ad != ae {
		goto aw
	}
	cX = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c0
	Fn697(m, b+2960, b+336, b+320)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = c2
	goto m
z:
	if base.F64_gt(d, float64(0)) != 0 {
		goto ax
	}
	ah = 0
ay:
	j = ah
	goto aq
ax:
	ah = -1
	goto ay
A:
	cT = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cW
	Fn1301(m, b+752, b+304, b+288)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	goto m
d:
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = base.F64_convert_i32_u(B)
	aH = 72
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aH
	cR = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cR
	Fn1095(m, b+2960, b+272, j)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	cS = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	dV = *(*float64)(unsafe.Add(a, uint32(b)+2960))
	Q = cS
	T = dV
	goto B
ar:
	if l&4398046511104 == 0 {
		goto az
	}
	ai = b + 2960
	*(*int64)(unsafe.Add(a, uint32(ai)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(ai))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(l)), float64(2.251799813685248e+15))
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	dU = *(*float64)(unsafe.Add(a, uint32(b)+2960))
	P = cQ
	a1 = dU
aA:
	if base.I32_wrap_i64(P) != 0 {
		Q = P
		T = a1
		goto B
	}
	goto d
az:
	P = int64(uint64(l)>>43) & 255
	a1 = base.F64_convert_i32_u(base.I32_wrap_i64(l))
	goto aA
aw:
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = c6
	Fn1301(m, b+2960, b+368, b+352)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = c8
	goto m
C:
	d = base.F64_add(d, float64(1))
	goto af
as:
	a3 = float64(0)
	if aI == 0 {
		f = a3
		goto b
	}
	df = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = dg
	C = b + 192
	R = *(*int64)(unsafe.Add(a, uint32(C)+8))
	if R != 1 {
		goto aB
	}
	a4 = *(*float64)(unsafe.Add(a, uint32(C)))
	a5 = float64(0)
	t = base.F64_gt(a4, a5) | base.F64_lt(a4, a5)
n:
	if t == 0 {
		f = a3
		goto b
	}
	goto C
aB:
	V = *(*float64)(unsafe.Add(a, uint32(C)))
	if R&-129 == 67 {
		bL = 0
		bM = *(*int32)(unsafe.Add(a, _consts[1]))
		bN = *(*int32)(unsafe.Add(a, uint32(bM+base.I32_trunc_sat_f64_u(V))))
		t = base.B2i32(bN != bL)
		goto n
	}
	if R == 4 {
		t = base.F64_ne(V, float64(0))
		goto n
	}
	t = base.B2i32(base.I32_trunc_sat_f64_u(V) != 0)
	goto n
O:
	dr = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ds
	goto g
R:
	bV = Fn2003(m, ak, 72)
	a = m.M
	n = bV
	goto S
h:
	y = aM<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto r
T:
	if base.F64_ge(g, float64(0)) == 0 {
		goto aC
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto h
	}
aC:
	if base.F64_ge(g, float64(2.251799813685248e+15)) == 0 {
		goto D
	}
	if base.F64_lt(g, float64(2.251804108652544e+15)) == 0 {
		goto D
	}
	ap = base.I32_trunc_sat_f64_u(base.F64_add(g, float64(-2.251799813685248e+15)))
aD:
	y = base.I64_extend_i32_u(ap) | -2212217395085312
	goto r
U:
	aP = 9221120237041090560
	goto V
D:
	bX = 0
	an = Fn1981(m, bX, 4)
	a = m.M
	bY = *(*int32)(unsafe.Add(a, _consts[1]))
	H = an + bY
	aQ = base.I64_trunc_sat_f64_u(base.F64_abs(g))
	*(*int64)(unsafe.Add(a, uint32(H)+8)) = aQ
	*(*int32)(unsafe.Add(a, uint32(H))) = base.F64_lt(g, float64(0))
	if uint64(aQ) < 4294967296 {
		goto aE
	}
	ao = 2
aF:
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = ao
	ap = an
	goto aD
aE:
	ao = 1
	goto aF
W:
	aR = -2243003720663040
	goto X
i:
	z = aS<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(h)) | -2251799813685248
	goto s
Y:
	if base.F64_ge(h, float64(0)) == 0 {
		goto aG
	}
	if base.F64_lt(h, float64(4.294967296e+09)) != 0 {
		goto i
	}
aG:
	if base.F64_ge(h, float64(2.251799813685248e+15)) == 0 {
		goto E
	}
	if base.F64_lt(h, float64(2.251804108652544e+15)) == 0 {
		goto E
	}
	au = base.I32_trunc_sat_f64_u(base.F64_add(h, float64(-2.251799813685248e+15)))
aH:
	z = base.I64_extend_i32_u(au) | -2212217395085312
	goto s
Z:
	aV = 9221120237041090560
	goto aa
E:
	b1 = 0
	as = Fn1981(m, b1, 4)
	a = m.M
	b2 = *(*int32)(unsafe.Add(a, _consts[1]))
	I = as + b2
	aW = base.I64_trunc_sat_f64_u(base.F64_abs(h))
	*(*int64)(unsafe.Add(a, uint32(I)+8)) = aW
	*(*int32)(unsafe.Add(a, uint32(I))) = base.F64_lt(h, float64(0))
	if uint64(aW) < 4294967296 {
		goto aI
	}
	at = 2
aJ:
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = at
	au = as
	goto aH
aI:
	at = 1
	goto aJ
ab:
	aX = -2243003720663040
	goto ac
ad:
	dL = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dM
	goto g
}
func Fn143(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var an, b, ao, ap, j, aq, ar, n, o, d, as, at, au, v, av, aw int32
	var ax, ay, w, g, az, aA, aB, x, aC, aD, aE, aF, aG, aH, aI, p int32
	var aJ, aK, e, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX int32
	var aY, aZ, a0, a1, q, a2, a3, a4, r, s, t int32
	var c, y, z, a5, a6, a7, a8, A, B, a9, ba, C, h, D, E, bb int64
	var F, bc, G, H, I, J, K, L, N, O, bd, be, bf, bg, bh, bi int64
	var bj, bk, bl, bm, bn, bo, i, bp, bq, br, bs, bt, bu, P, Q, bv int64
	var R, bw, bx, by, bz, bA, bB, bC, S, T, U, V, W, X, bD, bE int64
	var bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, Y, Z, bP, bQ, bR, bS int64
	var bT, bU, aa, ab, bV, bW, ac, bX, ad, ae, bY, bZ, b0, b1, b2, b3 int64
	var af, ag, b4, b5, b6, b7, k, b8, b9, ca, cb, cc, ah, cd, ai, ce int64
	var cf, aj, cg, ch, ak, ci, cj, al, ck, cl, cm, cn, co, cp, cq, cr int64
	var cs, ct, cu, cv, f, cw, cx, u, am, cy, cz, l, cA, cB, cC float64
	an = m.G0
	b = an - 3008
	m.G0 = b
	if 33030144 <= uint32(b+960) {
		goto k
	}
	ao = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(ao-(b+960)) < 131073 {
		goto k
	}
	Fn474(m, b+960)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
k:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = c
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 6 {
		goto d
	}
	cs = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.B2i32(j == 7)&base.B2i32(base.I32_trunc_sat_f64_u(cs) == 0) != 0 {
		goto d
	}
	if j|128 == 195 {
		goto d
	}
	y = 195
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = y
	z = 4674136079861809152
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = z
	a5 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = y
	Fn660(m, b+928, b+592, b+576)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
r:
	A = 195
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = A
	B = 4679955794907627520
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = A
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ba
	Fn897(m, b+944, b+560, b+544)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, _consts[1]))
	ct = *(*float64)(unsafe.Add(a, uint32(l4)))
	o = base.I32_trunc_sat_f64_u(ct)
	d = n + o
	as = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(as) < 2 {
		goto s
	}
	at = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 1 < uint32(at) {
		goto t
	}
	C = 0
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = C
b:
	E = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = E
	bb = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = bb
	if base.I32_wrap_i64(E) != 0 {
		goto u
	}
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = base.F64_convert_i32_u(o)
	F = 72
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = F
	bc = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bc
	Fn1095(m, b+912, b+528, 1)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
u:
	G = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = G
	Fn1245(m, b+768, b+512)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = J
	K = 4679957993930883072
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = K
	L = 195
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = I
	Fn896(m, b+896, b+496, b+480)
	a = m.M
	N = *(*int64)(unsafe.Add(a, uint32(b)+904))
	O = *(*int64)(unsafe.Add(a, uint32(b)+952))
	if O&4294967167 != 67 {
		goto v
	}
	if N&4294967167 != 67 {
		goto e
	}
	bd = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bg
	Fn2086(m, b+880, b+432, b+416)
	a = m.M
l:
	bn = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = bo
	ay = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(ay) < 3 {
		am = float64(2)
		goto w
	}
	f = float64(2)
x:
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = f
	if base.F64_gt(f, float64(-1)) == 0 {
		goto m
	}
	if base.F64_lt(f, float64(4.294967296e+09)) == 0 {
		goto m
	}
	g = base.I32_trunc_sat_f64_u(f)
y:
	if 2147483646 < uint32(g) {
		goto n
	}
	if base.F64_ne(f, base.F64_convert_i32_u(g)) != 0 {
		goto n
	}
	az = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(az) <= uint32(g) {
		goto f
	}
	aA = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if uint32(aA) <= uint32(g) {
		goto f
	}
	aB = *(*int32)(unsafe.Add(a, uint32(d)+4))
	i = *(*int64)(unsafe.Add(a, uint32(n+aB+g<<3)))
	if i == 0 {
		goto f
	}
	if 18444492273895866367 < uint64(i) {
		goto z
	}
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = i
g:
	Q = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = Q
	bv = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = bv
	if base.I32_wrap_i64(Q) != 0 {
		goto A
	}
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = base.F64_convert_i32_u(o)
	R = 72
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = R
	bw = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bw
	Fn1095(m, b+768, b+368, g)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	bx = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = by
A:
	bz = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = bA
B:
	bB = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bC
	Fn1245(m, b+768, b+352)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = T
	U = 4679959093442510848
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = U
	V = 195
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = S
	Fn896(m, b+864, b+336, b+320)
	a = m.M
	W = *(*int64)(unsafe.Add(a, uint32(b)+872))
	X = *(*int64)(unsafe.Add(a, uint32(b)+952))
	if X&4294967167 != 67 {
		goto C
	}
	if W&4294967167 != 67 {
		goto h
	}
	bD = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bG
	Fn2086(m, b+848, b+272, b+256)
	a = m.M
o:
	bN = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = bO
	u = base.F64_add(f, float64(1))
	aG = *(*int32)(unsafe.Add(a, uint32(d)))
	if base.F64_lt(u, base.F64_convert_i32_u(aG)) != 0 {
		f = u
		goto x
	}
	am = u
w:
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = am
s:
	if j < 6 {
		goto i
	}
	cy = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.B2i32(j == 7)&base.B2i32(base.I32_trunc_sat_f64_u(cy) == 0) != 0 {
		goto i
	}
	if j|128 == 195 {
		goto i
	}
	Y = 195
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = Y
	Z = 4674136079861809152
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = Z
	bP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	bQ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bP
	Fn660(m, b+768, b+240, b+224)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	bR = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = bS
D:
	aa = 4679960192954138624
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = aa
	ab = 195
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ab
	bV = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bW
	Fn897(m, b+768, b+208, b+192)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = ac
	bX = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = bX
	p = base.I32_wrap_i64(ac)
	if p < 6 {
		goto j
	}
	cz = *(*float64)(unsafe.Add(a, uint32(b)+912))
	if base.B2i32(p == 7)&base.B2i32(base.I32_trunc_sat_f64_u(cz) == 0) != 0 {
		goto j
	}
	if p|128 == 195 {
		goto j
	}
	ad = 4674136079861809152
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = ad
	ae = 195
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = ae
	bY = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ae
	Fn660(m, b+768, b+176, b+160)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = b1
E:
	af = 4679962391977394176
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = af
	ag = 195
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = ag
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = b5
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ag
	Fn897(m, b+768, b+144, b+128)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = b7
	l = *(*float64)(unsafe.Add(a, uint32(b)+944))
	k = *(*int64)(unsafe.Add(a, uint32(b)+952))
	if k&-129 != 67 {
		goto F
	}
	e = base.I32_trunc_sat_f64_u(l)
	aL = *(*int32)(unsafe.Add(a, _consts[2]))
	if aL != e {
		goto G
	}
	aM = 0
	*(*int32)(unsafe.Add(a, _consts[3])) = aM
G:
	aN = *(*int32)(unsafe.Add(a, _consts[4]))
	if aN != e {
		goto H
	}
	aO = 0
	*(*int32)(unsafe.Add(a, _consts[5])) = aO
H:
	aP = *(*int32)(unsafe.Add(a, _consts[6]))
	if aP != e {
		goto I
	}
	aQ = 0
	*(*int32)(unsafe.Add(a, _consts[7])) = aQ
I:
	aR = *(*int32)(unsafe.Add(a, _consts[8]))
	if aR != e {
		goto J
	}
	aS = 0
	*(*int32)(unsafe.Add(a, _consts[9])) = aS
J:
	aT = *(*int32)(unsafe.Add(a, _consts[10]))
	if aT != e {
		goto K
	}
	aU = 0
	*(*int32)(unsafe.Add(a, _consts[11])) = aU
K:
	aV = *(*int32)(unsafe.Add(a, _consts[12]))
	if aV != e {
		goto L
	}
	aW = 0
	*(*int32)(unsafe.Add(a, _consts[13])) = aW
L:
	aX = *(*int32)(unsafe.Add(a, _consts[14]))
	if aX != e {
		goto M
	}
	aY = 0
	*(*int32)(unsafe.Add(a, _consts[15])) = aY
M:
	aZ = *(*int32)(unsafe.Add(a, _consts[16]))
	if aZ != e {
		goto N
	}
	a0 = 0
	*(*int32)(unsafe.Add(a, _consts[17])) = a0
N:
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = l
p:
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cc
	Fn611(m, b+768, b+112, b+96)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = ah
	cd = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = cd
	q = base.I32_wrap_i64(ah)
	if q < 6 {
		goto c
	}
	cB = *(*float64)(unsafe.Add(a, uint32(b)+848))
	if base.B2i32(q == 7)&base.B2i32(base.I32_trunc_sat_f64_u(cB) == 0) != 0 {
		goto c
	}
	if q|128 == 195 {
		goto c
	}
	ai = 195
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = ai
	ce = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cf
	aj = 4674136079861809152
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ai
	Fn660(m, b+832, b+80, b+64)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
O:
	ak = 195
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = ak
	ci = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cj
	al = 4679963491489021952
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ak
	Fn897(m, b+816, b+48, b+32)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if a4 == 0 {
		goto P
	}
	ck = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cn
	r = b + 16
	s = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if s < 6 {
		goto q
	}
	if s&2147483519 == 67 {
		goto q
	}
	cC = *(*float64)(unsafe.Add(a, uint32(r)))
	if base.B2i32(s != 7)|base.B2i32(base.I32_trunc_sat_f64_u(cC) != 0) != 0 {
		t = r
		goto Q
	}
q:
	t = b
Q:
	co = *(*int64)(unsafe.Add(a, uint32(t)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(t)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cp
R:
	m.G0 = b + 3008
	return
a:
	return
d:
	a7 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = a8
	goto r
t:
	au = *(*int32)(unsafe.Add(a, uint32(d)+4))
	h = *(*int64)(unsafe.Add(a, uint32(n+au)+8))
	if h == 0 {
		D = 0
		*(*int64)(unsafe.Add(a, uint32(b)+776)) = D
		*(*int64)(unsafe.Add(a, uint32(b)+768)) = D
		goto b
	}
	if !(18444492273895866367 < uint64(h)) {
		*(*int64)(unsafe.Add(a, uint32(b)+776)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+768)) = h
		goto b
	}
	if h&4398046511104 != 0 {
		v = b + 768
		*(*int64)(unsafe.Add(a, uint32(v)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(v))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = int64(uint64(h)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto b
e:
	bh = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bk
	Fn856(m, b+768, b+464, b+448)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	bl = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = bm
	goto l
v:
	if O != 1 {
		goto e
	}
	if N != 1 {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = 1
	cu = *(*float64)(unsafe.Add(a, uint32(b)+944))
	cv = *(*float64)(unsafe.Add(a, uint32(b)+896))
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = base.F64_add(cu, cv)
	goto l
m:
	if base.F64_gt(f, float64(0)) != 0 {
		goto S
	}
	w = 0
T:
	g = w
	goto y
S:
	w = -1
	goto T
f:
	P = 0
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = P
	goto g
n:
	bp = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bs
	Fn656(m, b+768, b+400, b+384)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	bt = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = bu
	goto B
z:
	if i&4398046511104 != 0 {
		x = b + 768
		*(*int64)(unsafe.Add(a, uint32(x)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(x))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = int64(uint64(i)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto g
h:
	bH = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bK
	Fn856(m, b+768, b+304, b+288)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	bL = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = bM
	goto o
C:
	if X != 1 {
		goto h
	}
	if W != 1 {
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = 1
	cw = *(*float64)(unsafe.Add(a, uint32(b)+944))
	cx = *(*float64)(unsafe.Add(a, uint32(b)+864))
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = base.F64_add(cw, cx)
	goto o
i:
	bT = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = bU
	goto D
j:
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = b3
	goto E
c:
	cg = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = ch
	goto O
F:
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = k
	if k != 1 {
		goto p
	}
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+888))
	if b8 != 1 {
		goto p
	}
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = 1
	cA = *(*float64)(unsafe.Add(a, uint32(b)+880))
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = base.F64_add(l, cA)
	goto c
P:
	cq = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cr
	goto R
}
func Fn240(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var an, b, ao, ap, j, aq, ar, n, o, d, as, at, au, v, av, aw int32
	var ax, ay, w, g, az, aA, aB, x, aC, aD, aE, aF, aG, aH, aI, p int32
	var aJ, aK, e, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX int32
	var aY, aZ, a0, a1, q, a2, a3, a4, r, s, t int32
	var c, y, z, a5, a6, a7, a8, A, B, a9, ba, C, h, D, E, bb int64
	var F, bc, G, H, I, J, K, L, N, O, bd, be, bf, bg, bh, bi int64
	var bj, bk, bl, bm, bn, bo, i, bp, bq, br, bs, bt, bu, P, Q, bv int64
	var R, bw, bx, by, bz, bA, bB, bC, S, T, U, V, W, X, bD, bE int64
	var bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, Y, Z, bP, bQ, bR, bS int64
	var bT, bU, aa, ab, bV, bW, ac, bX, ad, ae, bY, bZ, b0, b1, b2, b3 int64
	var af, ag, b4, b5, b6, b7, k, b8, b9, ca, cb, cc, ah, cd, ai, ce int64
	var cf, aj, cg, ch, ak, ci, cj, al, ck, cl, cm, cn, co, cp, cq, cr int64
	var cs, ct, cu, cv, f, cw, cx, u, am, cy, cz, l, cA, cB, cC float64
	an = m.G0
	b = an - 3008
	m.G0 = b
	if 33030144 <= uint32(b+960) {
		goto k
	}
	ao = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(ao-(b+960)) < 131073 {
		goto k
	}
	Fn474(m, b+960)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
k:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = c
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 6 {
		goto d
	}
	cs = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.B2i32(j == 7)&base.B2i32(base.I32_trunc_sat_f64_u(cs) == 0) != 0 {
		goto d
	}
	if j|128 == 195 {
		goto d
	}
	y = 195
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = y
	z = 4674136079861809152
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = z
	a5 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = y
	Fn660(m, b+928, b+592, b+576)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
r:
	A = 195
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = A
	B = 4679955794907627520
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = A
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ba
	Fn897(m, b+944, b+560, b+544)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, _consts[1]))
	ct = *(*float64)(unsafe.Add(a, uint32(l4)))
	o = base.I32_trunc_sat_f64_u(ct)
	d = n + o
	as = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(as) < 2 {
		goto s
	}
	at = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 1 < uint32(at) {
		goto t
	}
	C = 0
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = C
b:
	E = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = E
	bb = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = bb
	if base.I32_wrap_i64(E) != 0 {
		goto u
	}
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = base.F64_convert_i32_u(o)
	F = 72
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = F
	bc = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bc
	Fn1095(m, b+912, b+528, 1)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
u:
	G = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = G
	Fn1245(m, b+768, b+512)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = J
	K = 4679957993930883072
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = K
	L = 195
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = I
	Fn896(m, b+896, b+496, b+480)
	a = m.M
	N = *(*int64)(unsafe.Add(a, uint32(b)+904))
	O = *(*int64)(unsafe.Add(a, uint32(b)+952))
	if O&4294967167 != 67 {
		goto v
	}
	if N&4294967167 != 67 {
		goto e
	}
	bd = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bg
	Fn2086(m, b+880, b+432, b+416)
	a = m.M
l:
	bn = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = bo
	ay = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(ay) < 3 {
		am = float64(2)
		goto w
	}
	f = float64(2)
x:
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = f
	if base.F64_gt(f, float64(-1)) == 0 {
		goto m
	}
	if base.F64_lt(f, float64(4.294967296e+09)) == 0 {
		goto m
	}
	g = base.I32_trunc_sat_f64_u(f)
y:
	if 2147483646 < uint32(g) {
		goto n
	}
	if base.F64_ne(f, base.F64_convert_i32_u(g)) != 0 {
		goto n
	}
	az = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(az) <= uint32(g) {
		goto f
	}
	aA = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if uint32(aA) <= uint32(g) {
		goto f
	}
	aB = *(*int32)(unsafe.Add(a, uint32(d)+4))
	i = *(*int64)(unsafe.Add(a, uint32(n+aB+g<<3)))
	if i == 0 {
		goto f
	}
	if 18444492273895866367 < uint64(i) {
		goto z
	}
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = i
g:
	Q = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = Q
	bv = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = bv
	if base.I32_wrap_i64(Q) != 0 {
		goto A
	}
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = base.F64_convert_i32_u(o)
	R = 72
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = R
	bw = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bw
	Fn1095(m, b+768, b+368, g)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	bx = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = by
A:
	bz = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = bA
B:
	bB = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bC
	Fn1245(m, b+768, b+352)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = T
	U = 4679959093442510848
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = U
	V = 195
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = S
	Fn896(m, b+864, b+336, b+320)
	a = m.M
	W = *(*int64)(unsafe.Add(a, uint32(b)+872))
	X = *(*int64)(unsafe.Add(a, uint32(b)+952))
	if X&4294967167 != 67 {
		goto C
	}
	if W&4294967167 != 67 {
		goto h
	}
	bD = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bG
	Fn2086(m, b+848, b+272, b+256)
	a = m.M
o:
	bN = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = bO
	u = base.F64_add(f, float64(1))
	aG = *(*int32)(unsafe.Add(a, uint32(d)))
	if base.F64_lt(u, base.F64_convert_i32_u(aG)) != 0 {
		f = u
		goto x
	}
	am = u
w:
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = am
s:
	if j < 6 {
		goto i
	}
	cy = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.B2i32(j == 7)&base.B2i32(base.I32_trunc_sat_f64_u(cy) == 0) != 0 {
		goto i
	}
	if j|128 == 195 {
		goto i
	}
	Y = 195
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = Y
	Z = 4674136079861809152
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = Z
	bP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	bQ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bP
	Fn660(m, b+768, b+240, b+224)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	bR = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = bS
D:
	aa = 4679960192954138624
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = aa
	ab = 195
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ab
	bV = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bW
	Fn897(m, b+768, b+208, b+192)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = ac
	bX = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = bX
	p = base.I32_wrap_i64(ac)
	if p < 6 {
		goto j
	}
	cz = *(*float64)(unsafe.Add(a, uint32(b)+912))
	if base.B2i32(p == 7)&base.B2i32(base.I32_trunc_sat_f64_u(cz) == 0) != 0 {
		goto j
	}
	if p|128 == 195 {
		goto j
	}
	ad = 4674136079861809152
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = ad
	ae = 195
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = ae
	bY = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ae
	Fn660(m, b+768, b+176, b+160)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = b1
E:
	af = 4679962391977394176
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = af
	ag = 195
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = ag
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = b5
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ag
	Fn897(m, b+768, b+144, b+128)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = b7
	l = *(*float64)(unsafe.Add(a, uint32(b)+944))
	k = *(*int64)(unsafe.Add(a, uint32(b)+952))
	if k&-129 != 67 {
		goto F
	}
	e = base.I32_trunc_sat_f64_u(l)
	aL = *(*int32)(unsafe.Add(a, _consts[2]))
	if aL != e {
		goto G
	}
	aM = 0
	*(*int32)(unsafe.Add(a, _consts[3])) = aM
G:
	aN = *(*int32)(unsafe.Add(a, _consts[4]))
	if aN != e {
		goto H
	}
	aO = 0
	*(*int32)(unsafe.Add(a, _consts[5])) = aO
H:
	aP = *(*int32)(unsafe.Add(a, _consts[6]))
	if aP != e {
		goto I
	}
	aQ = 0
	*(*int32)(unsafe.Add(a, _consts[7])) = aQ
I:
	aR = *(*int32)(unsafe.Add(a, _consts[8]))
	if aR != e {
		goto J
	}
	aS = 0
	*(*int32)(unsafe.Add(a, _consts[9])) = aS
J:
	aT = *(*int32)(unsafe.Add(a, _consts[10]))
	if aT != e {
		goto K
	}
	aU = 0
	*(*int32)(unsafe.Add(a, _consts[11])) = aU
K:
	aV = *(*int32)(unsafe.Add(a, _consts[12]))
	if aV != e {
		goto L
	}
	aW = 0
	*(*int32)(unsafe.Add(a, _consts[13])) = aW
L:
	aX = *(*int32)(unsafe.Add(a, _consts[14]))
	if aX != e {
		goto M
	}
	aY = 0
	*(*int32)(unsafe.Add(a, _consts[15])) = aY
M:
	aZ = *(*int32)(unsafe.Add(a, _consts[16]))
	if aZ != e {
		goto N
	}
	a0 = 0
	*(*int32)(unsafe.Add(a, _consts[17])) = a0
N:
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = l
p:
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cc
	Fn611(m, b+768, b+112, b+96)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = ah
	cd = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = cd
	q = base.I32_wrap_i64(ah)
	if q < 6 {
		goto c
	}
	cB = *(*float64)(unsafe.Add(a, uint32(b)+848))
	if base.B2i32(q == 7)&base.B2i32(base.I32_trunc_sat_f64_u(cB) == 0) != 0 {
		goto c
	}
	if q|128 == 195 {
		goto c
	}
	ai = 195
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = ai
	ce = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cf
	aj = 4674136079861809152
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ai
	Fn660(m, b+832, b+80, b+64)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
O:
	ak = 195
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = ak
	ci = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cj
	al = 4679963491489021952
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ak
	Fn897(m, b+816, b+48, b+32)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if a4 == 0 {
		goto P
	}
	ck = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cn
	r = b + 16
	s = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if s < 6 {
		goto q
	}
	if s&2147483519 == 67 {
		goto q
	}
	cC = *(*float64)(unsafe.Add(a, uint32(r)))
	if base.B2i32(s != 7)|base.B2i32(base.I32_trunc_sat_f64_u(cC) != 0) != 0 {
		t = r
		goto Q
	}
q:
	t = b
Q:
	co = *(*int64)(unsafe.Add(a, uint32(t)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(t)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cp
R:
	m.G0 = b + 3008
	return
a:
	return
d:
	a7 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = a8
	goto r
t:
	au = *(*int32)(unsafe.Add(a, uint32(d)+4))
	h = *(*int64)(unsafe.Add(a, uint32(n+au)+8))
	if h == 0 {
		D = 0
		*(*int64)(unsafe.Add(a, uint32(b)+776)) = D
		*(*int64)(unsafe.Add(a, uint32(b)+768)) = D
		goto b
	}
	if !(18444492273895866367 < uint64(h)) {
		*(*int64)(unsafe.Add(a, uint32(b)+776)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+768)) = h
		goto b
	}
	if h&4398046511104 != 0 {
		v = b + 768
		*(*int64)(unsafe.Add(a, uint32(v)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(v))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = int64(uint64(h)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto b
e:
	bh = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bk
	Fn856(m, b+768, b+464, b+448)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	bl = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = bm
	goto l
v:
	if O != 1 {
		goto e
	}
	if N != 1 {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = 1
	cu = *(*float64)(unsafe.Add(a, uint32(b)+944))
	cv = *(*float64)(unsafe.Add(a, uint32(b)+896))
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = base.F64_add(cu, cv)
	goto l
m:
	if base.F64_gt(f, float64(0)) != 0 {
		goto S
	}
	w = 0
T:
	g = w
	goto y
S:
	w = -1
	goto T
f:
	P = 0
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = P
	goto g
n:
	bp = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bs
	Fn656(m, b+768, b+400, b+384)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	bt = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = bu
	goto B
z:
	if i&4398046511104 != 0 {
		x = b + 768
		*(*int64)(unsafe.Add(a, uint32(x)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(x))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = int64(uint64(i)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto g
h:
	bH = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bK
	Fn856(m, b+768, b+304, b+288)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	bL = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = bM
	goto o
C:
	if X != 1 {
		goto h
	}
	if W != 1 {
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = 1
	cw = *(*float64)(unsafe.Add(a, uint32(b)+944))
	cx = *(*float64)(unsafe.Add(a, uint32(b)+864))
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = base.F64_add(cw, cx)
	goto o
i:
	bT = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = bU
	goto D
j:
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = b3
	goto E
c:
	cg = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = ch
	goto O
F:
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = k
	if k != 1 {
		goto p
	}
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+888))
	if b8 != 1 {
		goto p
	}
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = 1
	cA = *(*float64)(unsafe.Add(a, uint32(b)+880))
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = base.F64_add(l, cA)
	goto c
P:
	cq = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cr
	goto R
}
func Fn257(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aU, b, aV, aW, h, J, K, L, t, i, aX, aY, aZ, j, k, a0 int32
	var N, u, a1, a2, a3, l, a4, a5, a6, a7, a8, v, a9, ba, bb, n int32
	var bc, O, bd, P, Q, w, o, be, bf, bg, bh, p, bi, bj, q, R int32
	var S, T, r, bk, U, bl, bm, d, bn, g, x, V, y, bo, bp, bq int32
	var z, A, B, br, bs, W, X, bt, bu, bv, bw, bx, C, by, bz, bA int32
	var bB, bC, bD, bE, bF int32
	var c, D, e, Y, Z, bG, aa, bH, bI, ab, bJ, bK, E, ac, ad, ae int64
	var af, ag, ah, bL, bM, bN, bO, ai, aj, ak, al, bP, bQ, bR, bS, bT int64
	var bU, am, an, ao, ap, bV, bW, bX, bY, aq, bZ, b0, F, b1, b2, b3 int64
	var b4, b5, ar, as, b6, at, b7, b8, b9, ca, cb, au, f, cc, cd, ce int64
	var cf, cg, ch, G, av, aw, ci, cj, ax, ay, az, ck, cl, cm, cn, aA int64
	var co, cp, aB, cq, cr, aC, aD, cs, ct, cu, cv, aE, aF, cw, cx, aG int64
	var cy, cz, cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK, aH, cL, cM int64
	var aI, aJ, s, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW, aK, aL, cX int64
	var cY, cZ, c0 int64
	var c1, aM, aN, aO, aP, H, aQ, aR, aS, aT, I, c2, c3, c4, c5, c6 float64
	var c7, c8, c9, da float64
	aU = m.G0
	b = aU - 3328
	m.G0 = b
	if 33030144 <= uint32(b+1280) {
		goto e
	}
	aV = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aV-(b+1280)) < 131073 {
		goto e
	}
	Fn474(m, b+1280)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
e:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = c
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	J = int32(*(*uint8)(unsafe.Add(a, _consts[18])))
	K = 72
	L = int32(*(*uint16)(unsafe.Add(a, uint32(J<<1)+uint32(_consts[19]))))
	t = J * 12
	i = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[20])))
	aX = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[21])))
	if uint32(aX) <= uint32(i) {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[20]))) = i + L
	aY = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*uint8)(unsafe.Add(a, uint32(aY+int32(uint32(i)>>4)))) = uint8(K)
	j = i
n:
	k = h + j
	D = 4648524056004395008
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = D
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = j + 16
	*(*int32)(unsafe.Add(a, uint32(k))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = D
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = base.F64_convert_i32_u(j)
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = e
	Y = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = Y
	Z = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = D
	bG = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bG
	Fn240(m, b+1264, b+784, b+768, b+752, b+736)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1248)) = base.F64_convert_i32_u(l1)
	N = h + l1
	aa = int64(*(*uint8)(unsafe.Add(a, uint32(N)+176)))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = aa
	c1 = *(*float64)(unsafe.Add(a, uint32(N)+168))
	*(*float64)(unsafe.Add(a, uint32(b)+1232)) = c1
	if aa != 6 {
		goto o
	}
	bH = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bI
	Fn581(m, b+1040, b+640)
	a = m.M
	ab = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	if 1 < uint64(ab+-1) {
		goto p
	}
	aM = *(*float64)(unsafe.Add(a, uint32(b)+1040))
	aN = float64(0)
	if base.F64_gt(aM, aN)|base.F64_lt(aM, aN) == 1 {
		goto f
	}
g:
	am = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = an
	ao = 4662791318886416384
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = ao
	ap = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = am
	bV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bW
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bV
	Fn1300(m, b+1200, b+528, b+512, b+496)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
q:
	bX = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = bY
r:
	aq = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	if 1 < uint64(aq+-1) {
		goto s
	}
	aQ = *(*float64)(unsafe.Add(a, uint32(b)+1216))
	aR = float64(0)
	if base.F64_gt(aQ, aR)|base.F64_lt(aQ, aR) == 1 {
		goto h
	}
i:
	au = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = au
t:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = f
	cc = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cf
	Fn751(m, l0, b+416, b+400, b+384, b+368)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	cg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ch
	Fn2110(m, b+960, b+352, 104120, 1205712)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = G
	av = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = av
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = G
	*(*int64)(unsafe.Add(a, uint32(l2))) = av
	if base.I32_wrap_i64(G) != 0 {
		goto u
	}
	c4 = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(c4) == 0 {
		goto v
	}
u:
	aw = 195
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = aw
	ci = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cj
	ax = 4680989885593550848
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aw
	Fn1314(m, b+1136, b+336, b+320)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	ay = 195
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = ay
	az = 4644337115725824000
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = az
	ck = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	cn = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cm
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = az
	Fn671(m, b+1248, b+304, b+288, -2059810993)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+1256))
	if C < 6 {
		goto b
	}
	c5 = *(*float64)(unsafe.Add(a, uint32(b)+1248))
	if base.B2i32(C == 7)&base.B2i32(base.I32_trunc_sat_f64_u(c5) == 0) != 0 {
		goto b
	}
	if C|128 == 195 {
		goto b
	}
	aA = 195
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = aA
	co = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cp
	aB = 4674136079861809152
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aA
	Fn660(m, b+1232, b+272, b+256)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
w:
	aC = 4674789189768708096
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = aC
	aD = 195
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = aD
	cs = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ct
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aD
	Fn897(m, b+960, b+240, b+224)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	cu = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = cv
	aE = 4644759328190889984
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = aE
	aF = 195
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = aF
	cw = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cx
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aF
	Fn671(m, b+960, b+208, b+192, 1841185875)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	aG = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = aG
	cy = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	if cz != 1 {
		goto j
	}
	if aG != 1 {
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = 1
	c6 = *(*float64)(unsafe.Add(a, uint32(b)+1216))
	c7 = *(*float64)(unsafe.Add(a, uint32(b)+1200))
	*(*float64)(unsafe.Add(a, uint32(b)+1184)) = base.F64_add(c6, c7)
x:
	cG = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	if cG != 1 {
		goto k
	}
	c8 = *(*float64)(unsafe.Add(a, uint32(b)+1136))
	if base.F64_ne(c8, float64(-1)) != 0 {
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = 0
l:
	cR = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cU
	Fn611(m, b+960, b+112, b+96)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	cV = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = cW
y:
	aK = 195
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = aK
	aL = 4681891485128327168
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = aL
	cX = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cY
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aK
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c0
	Fn674(m, b+960, b+80, b+64, b+48, 1970251400)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
z:
	m.G0 = b + 3328
	return
a:
	return
m:
	aZ = Fn2003(m, L, K)
	a = m.M
	j = aZ
	goto n
o:
	ai = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = ai
	Fn2110(m, b+1120, b+720, 72288, 1266912)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	ak = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = ak
	al = 4662791318886416384
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = al
	bP = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bT
	Fn1307(m, b+1216, b+704, b+688, b+672, b+656)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	goto r
f:
	ac = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = ac
	Fn2110(m, b+1168, b+608, 72288, 1205568)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	ae = 4662791318886416384
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = ae
	af = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = ah
	bL = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bN
	Fn1307(m, b+1200, b+592, b+576, b+560, b+544)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	goto q
p:
	if ab == 0 {
		goto g
	}
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bK
	u = b + 624
	E = *(*int64)(unsafe.Add(a, uint32(u)+8))
	if E != 1 {
		goto A
	}
	aO = *(*float64)(unsafe.Add(a, uint32(u)))
	aP = float64(0)
	l = base.F64_gt(aO, aP) | base.F64_lt(aO, aP)
c:
	if l == 0 {
		goto g
	}
	goto f
A:
	H = *(*float64)(unsafe.Add(a, uint32(u)))
	if E&-129 == 67 {
		a1 = 0
		a2 = *(*int32)(unsafe.Add(a, _consts[1]))
		a3 = *(*int32)(unsafe.Add(a, uint32(a2+base.I32_trunc_sat_f64_u(H))))
		l = base.B2i32(a3 != a1)
		goto c
	}
	if E == 4 {
		l = base.F64_ne(H, float64(0))
		goto c
	}
	l = base.B2i32(base.I32_trunc_sat_f64_u(H) != 0)
	goto c
h:
	b1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = b2
	Fn2110(m, b+1184, b+464, 5520, 1205640)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = b4
	O = b + 1152
	bd = 2
	P = int32(*(*uint8)(unsafe.Add(a, _consts[23])))
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(P<<1)+uint32(_consts[19]))))
	w = P * 12
	o = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[20])))
	be = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[21])))
	if uint32(be) <= uint32(o) {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[20]))) = o + Q
	bf = *(*int32)(unsafe.Add(a, _consts[22]))
	bg = 7
	*(*uint8)(unsafe.Add(a, uint32(bf+int32(uint32(o)>>4)))) = uint8(bg)
	p = o
C:
	*(*int64)(unsafe.Add(a, uint32(O)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(O))) = base.F64_convert_i32_u(p)
	bi = 0
	bj = *(*int32)(unsafe.Add(a, _consts[1]))
	q = bj + p
	*(*uint16)(unsafe.Add(a, uint32(q)+2)) = uint16(bd)
	*(*uint16)(unsafe.Add(a, uint32(q))) = uint16(bi)
	*(*int64)(unsafe.Add(a, uint32(q)+4)) = 65536
	R = p + 16
	S = 2147483647
	if uint32(R) < uint32(S) {
		goto D
	}
	T = S
E:
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = T
	c2 = *(*float64)(unsafe.Add(a, uint32(b)+1152))
	r = h + base.I32_trunc_sat_f64_u(c2)
	c3 = *(*float64)(unsafe.Add(a, uint32(b)+1168))
	*(*float64)(unsafe.Add(a, uint32(r)+24)) = c3
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*uint8)(unsafe.Add(a, uint32(r)+16)) = uint8(b5)
	bk = 1
	*(*uint16)(unsafe.Add(a, uint32(r))) = uint16(bk)
	U = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[38])))
	if U != 0 {
		goto F
	}
	bl = 0
	bm = m.G0
	d = bm - 32
	m.G0 = d
	bn = *(*int32)(unsafe.Add(a, _consts[1]))
	g = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[39])))
	x = Fn2071(m, g, g)
	a = m.M
	V = g << 3
	if V == bl {
		goto G
	}
	y = *(*int32)(unsafe.Add(a, _consts[1]))
	bo = *(*int32)(unsafe.Add(a, uint32(y+x)+4))
	base.MemoryCopy(m, y+bo, y+104880, V)
G:
	if g < 1 {
		goto H
	}
	bp = 0
	bq = *(*int32)(unsafe.Add(a, _consts[1]))
	z = 104880
	A = bp
	B = bq
I:
	ar = *(*int64)(unsafe.Add(a, uint32(B+z)))
	if ar&-8796093022208 != -1618481116086272 {
		W = B
		goto J
	}
	br = Fn2080(m, base.I32_wrap_i64(ar))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(d)+16)) = base.F64_convert_i32_u(br)
	as = 72
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = as
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = as
	b6 = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(d))) = b6
	Fn2077(m, x, A, d)
	a = m.M
	bs = *(*int32)(unsafe.Add(a, _consts[1]))
	W = bs
J:
	X = A + 1
	if g != X {
		z = z + 8
		A = X
		B = W
		goto I
	}
H:
	m.G0 = d + 32
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = base.F64_convert_i32_u(x)
	at = 72
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = at
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = b9
	Fn1003(m, b+960, b+448, 1060992, b+432)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
K:
	ca = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = cb
	goto t
s:
	if aq == 0 {
		goto i
	}
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = b0
	v = b + 480
	F = *(*int64)(unsafe.Add(a, uint32(v)+8))
	if F != 1 {
		goto L
	}
	aS = *(*float64)(unsafe.Add(a, uint32(v)))
	aT = float64(0)
	n = base.F64_gt(aS, aT) | base.F64_lt(aS, aT)
d:
	if n == 0 {
		goto i
	}
	goto h
L:
	I = *(*float64)(unsafe.Add(a, uint32(v)))
	if F&-129 == 67 {
		a9 = 0
		ba = *(*int32)(unsafe.Add(a, _consts[1]))
		bb = *(*int32)(unsafe.Add(a, uint32(ba+base.I32_trunc_sat_f64_u(I))))
		n = base.B2i32(bb != a9)
		goto d
	}
	if F == 4 {
		n = base.F64_ne(I, float64(0))
		goto d
	}
	n = base.B2i32(base.I32_trunc_sat_f64_u(I) != 0)
	goto d
B:
	bh = Fn2003(m, Q, 7)
	a = m.M
	p = bh
	goto C
D:
	T = R
	goto E
F:
	*(*uint16)(unsafe.Add(a, uint32(r)+6)) = uint16(U)
	goto K
v:
	aI = 4681891485128327168
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = aI
	aJ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = aJ
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = s
	cN = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cQ
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = s
	Fn674(m, b+960, b+32, b+16, b, 1970251400)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	goto z
b:
	cq = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = cr
	goto w
j:
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cD
	Fn611(m, b+960, b+176, b+160)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	cE = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = cF
	goto x
k:
	cH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cK
	Fn1329(m, b+960, b+144, b+128)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	aH = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = aH
	cL = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	if cM != 1 {
		goto l
	}
	if aH != 1 {
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = 1
	c9 = *(*float64)(unsafe.Add(a, uint32(b)+1184))
	da = *(*float64)(unsafe.Add(a, uint32(b)+1168))
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = base.F64_add(c9, da)
	goto y
}
func Fn309(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var cc, b, cd, ce, D, av, aw, U, E, cf, cg, ch, ci, f, cj, F int32
	var ax, ay, ck, az, cl, aA, aB, cm, o, cn, aC, co, aD, aE, cp, cq int32
	var cr, V, cs, ct, cu, G, cv, cw, cx, s, t, cy, cz, c, aF, W int32
	var cA, cB, cC, aG, aH, aI, aJ, X, cD, Y, Z, cE, cF, cG, cH, cI int32
	var cJ, y, cK, aK, aL, H, aM, cL, I, cM, aa, cN, cO, cP, J, cQ int32
	var cR, cS, aN, aO, aP, ab, K, cT, cU, cV, L, N, cW, cX, u, cY int32
	var cZ, d, aQ, ac, c0, c1, c2, aR, aS, aT, aU, ad, c3, ae, af, c4 int32
	var c5, c6, c7, c8, c9, z, A, v, da, k, aV, aW, db, O, dc, aX int32
	var w, dd, de, e, aY, ag, df, dg, dh, aZ, a0, a1, a2, ah, di, ai int32
	var aj, dj, dk, B, a3, a4, a5, ak, P, dl, dm, dn, C, Q, a6, do int32
	var a7, dp, al, a8, a9, dq, dr, ba, ds, dt, du, dv, dw, bb, dx, bc int32
	var bd, dy, dz, dA, be, bf, dB, bg, dC, dD, bh, dE, bi, dF, dG, dH int32
	var g, bj, am, dI, dJ, dK, dL, bk, dM, dN, an, dO, dP, dQ, dR, dS int64
	var dT, dU, dV, bl, dW, dX, bm, p, bn, bo, dY, dZ, d0, d1, d2, bp int64
	var bq, d3, d4, br, d5, d6, d7, d8, bs, bt, d9, ea, eb, ec, bu, ed int64
	var ee, ao, ef, eg, eh, ei, ap, l, bv, bw, ej, h, ek, el, em, en int64
	var eo, bx, q, by, bz, ep, eq, er, es, et, bA, bB, bC, eu, ev, bD int64
	var ew, ex, ey, ez, eA, eB, eC, bE, eD, eE, eF, bF, r, bG, bH, eG int64
	var eH, eI, eJ, eK, bI, eL, eM, eN, eO, bJ, bK, bL, bM, bN, bO, bP int64
	var R, bQ, n, bR, bS, bT, eP, i, eQ, eR, eS, eT, eU, eV, eW, bU int64
	var eX, eY, eZ, e0, e1, e2, e3, e4, x, bV, e5, e6, bW, e7, e8, e9 int64
	var bX, fa, bY int64
	var fb, bZ, b0, b1, b2, aq, fc, fd, fe, ff, fg, S, fh, T, b3, ar float64
	var b4, b5, b6, b7, b8, as, fi, fj, fk, fl, fm, at, fn, fo, fp, fq float64
	var fr, fs, ft, b9, au, j, fu, ca, cb float64
	cc = m.G0
	b = cc - 3184
	m.G0 = b
	if 33030144 <= uint32(b+1120) {
		goto r
	}
	cd = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(cd-(b+1120)) < 131073 {
		goto r
	}
	Fn474(m, b+1120)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
r:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = g
	D = *(*int32)(unsafe.Add(a, _consts[1]))
	av = int32(*(*uint8)(unsafe.Add(a, _consts[23])))
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(av<<1)+uint32(_consts[19]))))
	U = av * 12
	E = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[20])))
	cf = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[21])))
	if uint32(cf) <= uint32(E) {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[20]))) = E + aw
	cg = *(*int32)(unsafe.Add(a, _consts[22]))
	ch = 37
	*(*uint8)(unsafe.Add(a, uint32(cg+int32(uint32(E)>>4)))) = uint8(ch)
	f = E
C:
	cj = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(cj+f))) = l1
	F = f + 32
	ax = 0
D:
	ay = 0
	ck = *(*int32)(unsafe.Add(a, _consts[1]))
	az = ck + F
	*(*uint8)(unsafe.Add(a, uint32(az+-16))) = uint8(ay)
	bj = 0
	*(*int64)(unsafe.Add(a, uint32(az+-24))) = bj
	cl = *(*int32)(unsafe.Add(a, _consts[1]))
	aA = cl + F
	*(*uint8)(unsafe.Add(a, uint32(aA))) = uint8(ay)
	*(*int64)(unsafe.Add(a, uint32(aA+-8))) = bj
	aB = ax + 2
	if 2 != aB {
		F = F + 32
		ax = aB
		goto D
	}
	cm = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(cm+f)+4)) = 2
	o = D + f
	fb = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(o)+8)) = fb
	am = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(o)+16)) = uint8(am)
	if uint32(base.I32_wrap_i64(am)) < 3 {
		goto j
	}
	cn = 0
	aC = *(*int32)(unsafe.Add(a, _consts[24]))
	if aC == cn {
		goto j
	}
	if uint32(f) < uint32(aC) {
		goto E
	}
	co = *(*int32)(unsafe.Add(a, _consts[25]))
	aD = int32(uint32(f) >> 5)
	aE = co + aD&134217472 + aD&224
	dI = *(*int64)(unsafe.Add(a, uint32(aE)))
	dJ = *(*int64)(unsafe.Add(a, uint32(aE)+16))
	if dI&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(f)>>4)))%64))&(dJ^-1) == 0 {
		goto j
	}
E:
	cp = *(*int32)(unsafe.Add(a, _consts[26]))
	cq = 1
	*(*uint8)(unsafe.Add(a, uint32(cp+int32(uint32(f)>>9)))) = uint8(cq)
j:
	dK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = dL
	Fn2110(m, b+1104, b+688, 100776, 1234512)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	bk = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	if 1 < uint64(bk+-1) {
		goto F
	}
	bZ = *(*float64)(unsafe.Add(a, uint32(b)+1104))
	b0 = float64(0)
	if base.F64_gt(bZ, b0)|base.F64_lt(bZ, b0) != 1 {
		goto k
	}
b:
	bY = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bY
	*(*int64)(unsafe.Add(a, uint32(l0))) = bY
	m.G0 = b + 3184
	return
a:
	return
B:
	ci = Fn2003(m, aw, 37)
	a = m.M
	f = ci
	goto C
s:
	Fn2001(m, 42, 73624)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	dO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = dP
	Fn2110(m, b+1088, b+656, 73776, 1234584)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	if dQ != 1 {
		goto G
	}
	fc = *(*float64)(unsafe.Add(a, uint32(b)+1088))
	if base.F64_eq(fc, float64(11)) != 0 {
		goto H
	}
G:
	dR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = dS
	Fn2110(m, b+3168, b+640, 73776, 1234656)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	dT = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	if dT != 1 {
		goto b
	}
	fd = *(*float64)(unsafe.Add(a, uint32(b)+3168))
	if base.F64_ne(fd, float64(10)) != 0 {
		goto b
	}
H:
	dU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = dV
	Fn305(m, b+3168, b+624)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	bl = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	s = base.I32_wrap_i64(bl)
	if s != 33 {
		goto I
	}
	dW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = dX
	t = b + 1008
	cy = 0
	cz = m.G0
	c = cz - 48
	m.G0 = c
	aF = *(*int32)(unsafe.Add(a, _consts[1]))
	fe = *(*float64)(unsafe.Add(a, uint32(b+608)))
	W = aF + base.I32_trunc_sat_f64_u(fe)
	cA = *(*int32)(unsafe.Add(a, uint32(W)))
	if cA == cy {
		goto J
	}
	cB = *(*int32)(unsafe.Add(a, uint32(W)+8))
	if cB != 0 {
		goto K
	}
J:
	bm = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = bm
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = bm
c:
	bo = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = bo
	dY = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = dY
	aG = base.I32_wrap_i64(bo)
	if aG == 33 {
		goto L
	}
	if aG != 6 {
		goto M
	}
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(t))) = 4665131079630323712
t:
	m.G0 = c + 48
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = d2
	aH = b + 592
	aI = 7664
	aJ = 6
	bp = *(*int64)(unsafe.Add(a, uint32(aH)+8))
	if bp&-129 == 67 {
		goto N
	}
	y = 0
d:
	S = base.F64_convert_i32_s(y)
O:
	bq = bl & 4294967295
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = S
	if base.F64_eq(S, float64(0)) != 0 {
		T = S
		goto P
	}
	fh = *(*float64)(unsafe.Add(a, uint32(l3)))
	T = base.F64_convert_i32_u(base.B2i32(bq != 7) | base.B2i32(base.I32_trunc_sat_f64_u(fh) != 0))
P:
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = T
	b3 = float64(0)
	if base.F64_gt(T, b3)|base.F64_lt(T, b3) != 1 {
		goto Q
	}
	d3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = d4
	Fn2110(m, b+1056, b+576, 73488, 1234728)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = base.F64_convert_i32_u(aK)
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = 37
	aL = D + aK
	ar = *(*float64)(unsafe.Add(a, uint32(aL)+2344))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(aL)+2352)))
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = base.I64_extend_i32_u(H)
	*(*float64)(unsafe.Add(a, uint32(b)+3168)) = ar
	b4 = *(*float64)(unsafe.Add(a, uint32(b)+1056))
	br = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	if br != 1 {
		goto R
	}
	I = base.B2i32(H == 1) & base.F64_eq(b4, ar)
l:
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = base.F64_convert_i32_s(I)
Q:
	if am&4294967295 == 0 {
		goto S
	}
	bs = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = bs
	bt = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = bt
	d9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ea
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bt
	Fn727(m, b+3168, b+528, 100776, b+512, 1234800, 1)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	eb = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = ec
	bu = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	if 1 < uint64(bu+-1) {
		goto T
	}
	b5 = *(*float64)(unsafe.Add(a, uint32(b)+1072))
	b6 = float64(0)
	if base.F64_gt(b5, b6)|base.F64_lt(b5, b6) == 1 {
		goto u
	}
v:
	if bq != 0 {
		goto w
	}
	fi = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.I32_trunc_sat_f64_u(fi) != 0 {
		goto w
	}
	aN = int32(*(*uint8)(unsafe.Add(a, _consts[18])))
	aO = 72
	aP = int32(*(*uint16)(unsafe.Add(a, uint32(aN<<1)+uint32(_consts[19]))))
	ab = aN * 12
	K = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[20])))
	cT = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[21])))
	if uint32(cT) <= uint32(K) {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[20]))) = K + aP
	cU = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*uint8)(unsafe.Add(a, uint32(cU+int32(uint32(K)>>4)))) = uint8(aO)
	L = K
V:
	N = D + L
	ap = 4646307440562798592
	*(*int64)(unsafe.Add(a, uint32(N)+16)) = ap
	*(*int64)(unsafe.Add(a, uint32(N)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = L + 16
	*(*int32)(unsafe.Add(a, uint32(N))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = ap
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = base.F64_convert_i32_u(L)
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = l
	bv = 1
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = bv
	bw = 72
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ap
	ej = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ej
	Fn240(m, b+1072, b+208, b+192, b+176, b+160)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = h
	ek = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = el
	Fn751(m, b+3168, b+144, b+128, b+112, b+96)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	em = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	fj = *(*float64)(unsafe.Add(a, uint32(b)+3168))
	bU = em
	ca = fj
W:
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = bU
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = ca
X:
	eX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = e0
	Fn727(m, b+3168, b+80, 100760, b+64, 1234944, 1)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = e4
	Fn2110(m, b+3168, b+48, 100792, 1235016)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = x
	bV = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = bV
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = bV
	cb = *(*float64)(unsafe.Add(a, uint32(b)+1024))
	*(*float64)(unsafe.Add(a, uint32(o)+24)) = cb
	*(*uint8)(unsafe.Add(a, uint32(o)+32)) = uint8(x)
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = x
	if uint32(base.I32_wrap_i64(x)) < 3 {
		goto Y
	}
	dw = 0
	bb = *(*int32)(unsafe.Add(a, _consts[24]))
	if bb == dw {
		goto e
	}
	if uint32(f) < uint32(bb) {
		goto Z
	}
	dx = *(*int32)(unsafe.Add(a, _consts[25]))
	bc = int32(uint32(f) >> 5)
	bd = dx + bc&134217472 + bc&224
	e5 = *(*int64)(unsafe.Add(a, uint32(bd)))
	e6 = *(*int64)(unsafe.Add(a, uint32(bd)+16))
	if e5&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(f)>>4)))%64))&(e6^-1) == 0 {
		goto e
	}
Z:
	dy = *(*int32)(unsafe.Add(a, _consts[26]))
	dz = 1
	*(*uint8)(unsafe.Add(a, uint32(dy+int32(uint32(f)>>9)))) = uint8(dz)
e:
	if x != 7 {
		goto aa
	}
	if base.I32_trunc_sat_f64_u(cb) == 0 {
		goto s
	}
aa:
	dA = 0
	be = *(*int32)(unsafe.Add(a, _consts[31]))
	bf = Fn1981(m, dA, 6)
	a = m.M
	dB = *(*int32)(unsafe.Add(a, _consts[1]))
	bg = bf + dB
	*(*int32)(unsafe.Add(a, uint32(bg)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(bg))) = be + 333
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = base.F64_convert_i32_u(bf)
	bW = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = bW
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bW
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = e9
	Fn1324(m, b+3168, b+32, b+16)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	dD = 0
	bh = Fn1981(m, dD, 6)
	a = m.M
	dE = *(*int32)(unsafe.Add(a, _consts[1]))
	bi = bh + dE
	*(*int32)(unsafe.Add(a, uint32(bi)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(bi))) = be + 334
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = base.F64_convert_i32_u(bh)
	bX = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = bX
	dF = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bX
	fa = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b))) = fa
	Fn292(m, b+3168, dF, b)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	goto b
F:
	if bk == 0 {
		goto k
	}
	dM = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = dN
	V = b + 672
	an = *(*int64)(unsafe.Add(a, uint32(V)+8))
	if an != 1 {
		goto ab
	}
	b1 = *(*float64)(unsafe.Add(a, uint32(V)))
	b2 = float64(0)
	G = base.F64_gt(b1, b2) | base.F64_lt(b1, b2)
m:
	if G != 0 {
		goto b
	}
	goto k
ab:
	aq = *(*float64)(unsafe.Add(a, uint32(V)))
	if an&-129 == 67 {
		cs = 0
		ct = *(*int32)(unsafe.Add(a, _consts[1]))
		cu = *(*int32)(unsafe.Add(a, uint32(ct+base.I32_trunc_sat_f64_u(aq))))
		G = base.B2i32(cu != cs)
		goto m
	}
	if an == 4 {
		G = base.F64_ne(aq, float64(0))
		goto m
	}
	G = base.B2i32(base.I32_trunc_sat_f64_u(aq) != 0)
	goto m
I:
	S = base.F64_convert_i32_u(base.B2i32(2 < uint32(s&-5)) & base.B2i32(s&-129 != 67))
	goto O
K:
	cC = *(*int32)(unsafe.Add(a, uint32(W)+4))
	p = *(*int64)(unsafe.Add(a, uint32(aF+cC)))
	if p == 0 {
		bn = 0
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = bn
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = bn
		goto c
	}
	if !(18444492273895866367 < uint64(p)) {
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = p
		goto c
	}
	if p&4398046511104 != 0 {
		Fn1982(m, c+32, p)
		a = m.M
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = int64(uint64(p)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(p))
	goto c
M:
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(t))) = 4665148671816368128
	goto t
L:
	dZ = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c))) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = d0
	Fn1045(m, c+32, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = 195
	ff = *(*float64)(unsafe.Add(a, uint32(c)+32))
	*(*float64)(unsafe.Add(a, uint32(t))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(ff))
	goto t
N:
	fg = *(*float64)(unsafe.Add(a, uint32(aH)))
	X = base.I32_trunc_sat_f64_u(fg)
	if aI == X {
		y = 1
		goto d
	}
	cD = 0
	Y = *(*int32)(unsafe.Add(a, _consts[1]))
	Z = Y + X
	cE = *(*int32)(unsafe.Add(a, uint32(Z)))
	if cE != aJ {
		goto ac
	}
	if bp == 195 {
		goto ad
	}
	cF = Fn2091(m, aI, X, aJ)
	a = m.M
	y = cF
	goto d
ac:
	y = cD
	goto d
ad:
	cG = *(*int32)(unsafe.Add(a, uint32(Z+4)))
	cH = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[35])))
	cI = *(*int32)(unsafe.Add(a, uint32(Z+6)))
	cJ = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[36])))
	y = base.B2i32(cG == cH) & base.B2i32(cI == cJ)
	goto d
R:
	aM = base.I32_wrap_i64(br)
	if aM&-129 != 67 {
		goto ae
	}
	if H&127 == 67 {
		d5 = *(*int64)(unsafe.Add(a, uint32(b)+1064))
		*(*int64)(unsafe.Add(a, uint32(b)+568)) = d5
		d6 = *(*int64)(unsafe.Add(a, uint32(b)+1056))
		*(*int64)(unsafe.Add(a, uint32(b)+560)) = d6
		d7 = *(*int64)(unsafe.Add(a, uint32(b)+3168))
		*(*int64)(unsafe.Add(a, uint32(b)+544)) = d7
		d8 = *(*int64)(unsafe.Add(a, uint32(b)+3176))
		*(*int64)(unsafe.Add(a, uint32(b)+552)) = d8
		cL = Fn2093(m, b+560, b+544)
		a = m.M
		I = cL
		goto l
	}
ae:
	if aM != H {
		I = 0
		goto l
	}
	I = base.B2i32(base.I32_trunc_sat_f64_u(b4) == base.I32_trunc_sat_f64_u(ar))
	goto l
S:
	Fn2001(m, 42, 72808)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	cQ = *(*int32)(unsafe.Add(a, uint32(o)))
	ef = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = eg
	Fn256(m, b+3168, cQ, b+480)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	eh = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = ei
	goto X
T:
	if bu == 0 {
		goto v
	}
	ed = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = ee
	aa = b + 496
	ao = *(*int64)(unsafe.Add(a, uint32(aa)+8))
	if ao != 1 {
		goto af
	}
	b7 = *(*float64)(unsafe.Add(a, uint32(aa)))
	b8 = float64(0)
	J = base.F64_gt(b7, b8) | base.F64_lt(b7, b8)
n:
	if J == 0 {
		goto v
	}
	goto u
af:
	as = *(*float64)(unsafe.Add(a, uint32(aa)))
	if ao&-129 == 67 {
		cN = 0
		cO = *(*int32)(unsafe.Add(a, _consts[1]))
		cP = *(*int32)(unsafe.Add(a, uint32(cO+base.I32_trunc_sat_f64_u(as))))
		J = base.B2i32(cP != cN)
		goto n
	}
	if ao == 4 {
		J = base.F64_ne(as, float64(0))
		goto n
	}
	J = base.B2i32(base.I32_trunc_sat_f64_u(as) != 0)
	goto n
w:
	if s != 33 {
		goto ag
	}
	en = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = eo
	u = b + 864
	cY = 0
	cZ = m.G0
	d = cZ - 48
	m.G0 = d
	aQ = *(*int32)(unsafe.Add(a, _consts[1]))
	fk = *(*float64)(unsafe.Add(a, uint32(b+464)))
	ac = aQ + base.I32_trunc_sat_f64_u(fk)
	c0 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if c0 == cY {
		goto ah
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	if c1 != 0 {
		goto ai
	}
ah:
	bx = 0
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = bx
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = bx
f:
	bz = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = bz
	ep = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = ep
	aR = base.I32_wrap_i64(bz)
	if aR == 33 {
		goto aj
	}
	if aR != 6 {
		goto ak
	}
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(u))) = 4665131079630323712
x:
	m.G0 = d + 48
	es = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = es
	et = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = et
	aS = b + 448
	aT = 7664
	aU = 6
	bA = *(*int64)(unsafe.Add(a, uint32(aS)+8))
	if bA&-129 == 67 {
		goto al
	}
	z = 0
g:
	at = base.F64_convert_i32_s(z)
am:
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = at
	if base.F64_eq(at, float64(0)) != 0 {
		goto o
	}
	bB = 7
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = bB
	bC = 0
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bB
	eu = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ev
	A = b + 432
	v = b + 416
	da = m.G0
	k = da - 32
	m.G0 = k
	bD = *(*int64)(unsafe.Add(a, uint32(A)+8))
	if bD != 1 {
		goto an
	}
	ew = *(*int64)(unsafe.Add(a, uint32(v)+8))
	fn = *(*float64)(unsafe.Add(a, uint32(A)))
	fo = *(*float64)(unsafe.Add(a, uint32(v)))
	O = base.B2i32(ew == 1) & base.F64_eq(fn, fo)
p:
	m.G0 = k + 32
	if O != 0 {
		goto o
	}
	eB = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = eC
	Fn2110(m, b+3168, b+400, 31320, 1234872)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	bE = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = bE
	eD = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = eD
	aX = base.I32_wrap_i64(bE)
	if aX != 33 {
		goto ao
	}
	eE = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = eF
	w = b + 832
	dd = 0
	de = m.G0
	e = de - 48
	m.G0 = e
	aY = *(*int32)(unsafe.Add(a, _consts[1]))
	fr = *(*float64)(unsafe.Add(a, uint32(b+384)))
	ag = aY + base.I32_trunc_sat_f64_u(fr)
	df = *(*int32)(unsafe.Add(a, uint32(ag)))
	if df == dd {
		goto ap
	}
	dg = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	if dg != 0 {
		goto aq
	}
ap:
	bF = 0
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = bF
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = bF
h:
	bH = *(*int64)(unsafe.Add(a, uint32(e)+40))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = bH
	eG = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = eG
	aZ = base.I32_wrap_i64(bH)
	if aZ == 33 {
		goto ar
	}
	if aZ != 6 {
		goto as
	}
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(w))) = 4665131079630323712
y:
	m.G0 = e + 48
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = eK
	a0 = b + 368
	a1 = 7648
	a2 = 8
	bI = *(*int64)(unsafe.Add(a, uint32(a0)+8))
	if bI&-129 == 67 {
		goto at
	}
	B = 0
i:
	au = base.F64_convert_i32_s(B)
au:
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = au
	if base.F64_eq(au, float64(0)) != 0 {
		goto o
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, _consts[18])))
	a4 = 72
	a5 = int32(*(*uint16)(unsafe.Add(a, uint32(a3<<1)+uint32(_consts[19]))))
	ak = a3 * 12
	P = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[20])))
	dl = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[21])))
	if uint32(dl) <= uint32(P) {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[20]))) = P + a5
	dm = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*uint8)(unsafe.Add(a, uint32(dm+int32(uint32(P)>>4)))) = uint8(a4)
	C = P
aw:
	Q = D + C
	*(*int64)(unsafe.Add(a, uint32(Q)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = C + 16
	*(*int32)(unsafe.Add(a, uint32(Q))) = 0
	bJ = 4647873145120751616
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = bJ
	bK = 1
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bJ
	a6 = b + 352
	j = *(*float64)(unsafe.Add(a, uint32(a6)))
	bL = *(*int64)(unsafe.Add(a, uint32(a6)+8))
	bM = bL + -1
	if 3 < uint64(bM) {
		goto q
	}
	switch base.I32_wrap_i64(bM) {
	default:
	case 1, 2:
		goto q
	case 3:
		goto ax
	}
	bN = base.I64_reinterpret_f64(j)
	if 18444492273895866367 < uint64(bN) {
		goto ay
	}
	bO = bN
az:
	R = bO
z:
	dq = 0
	dr = *(*int32)(unsafe.Add(a, _consts[1]))
	ba = dr + C
	*(*int32)(unsafe.Add(a, uint32(ba))) = 1
	if R == 0 {
		goto aA
	}
	bQ = R
aB:
	*(*int64)(unsafe.Add(a, uint32(ba+dq)+16)) = bQ
	*(*int32)(unsafe.Add(a, uint32(Q))) = 1
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = n
	bR = 4647873145120751616
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = n
	bS = 1
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bS
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = base.F64_convert_i32_u(C)
	bT = 72
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bT
	eP = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = eP
	Fn240(m, b+1040, b+336, b+320, b+304, b+288)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = i
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = eR
	Fn751(m, b+3168, b+272, b+256, b+240, b+224)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	eS = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = eT
aC:
	eW = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	fu = *(*float64)(unsafe.Add(a, uint32(b)+1056))
	bU = eW
	ca = fu
	goto W
U:
	cV = Fn2003(m, aP, aO)
	a = m.M
	L = cV
	goto V
ag:
	at = base.F64_convert_i32_u(base.B2i32(2 < uint32(s&-5)) & base.B2i32(s&-129 != 67))
	goto am
ai:
	c2 = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	q = *(*int64)(unsafe.Add(a, uint32(aQ+c2)))
	if q == 0 {
		by = 0
		*(*int64)(unsafe.Add(a, uint32(d)+40)) = by
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = by
		goto f
	}
	if !(18444492273895866367 < uint64(q)) {
		*(*int64)(unsafe.Add(a, uint32(d)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = q
		goto f
	}
	if q&4398046511104 != 0 {
		Fn1982(m, d+32, q)
		a = m.M
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = int64(uint64(q)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(q))
	goto f
ak:
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(u))) = 4665148671816368128
	goto x
aj:
	eq = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(d))) = eq
	er = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = er
	Fn1045(m, d+32, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = 195
	fl = *(*float64)(unsafe.Add(a, uint32(d)+32))
	*(*float64)(unsafe.Add(a, uint32(u))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(fl))
	goto x
al:
	fm = *(*float64)(unsafe.Add(a, uint32(aS)))
	ad = base.I32_trunc_sat_f64_u(fm)
	if aT == ad {
		z = 1
		goto g
	}
	c3 = 0
	ae = *(*int32)(unsafe.Add(a, _consts[1]))
	af = ae + ad
	c4 = *(*int32)(unsafe.Add(a, uint32(af)))
	if c4 != aU {
		goto aD
	}
	if bA == 195 {
		goto aE
	}
	c5 = Fn2091(m, aT, ad, aU)
	a = m.M
	z = c5
	goto g
aD:
	z = c3
	goto g
aE:
	c6 = *(*int32)(unsafe.Add(a, uint32(af+4)))
	c7 = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[35])))
	c8 = *(*int32)(unsafe.Add(a, uint32(af+6)))
	c9 = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[36])))
	z = base.B2i32(c6 == c7) & base.B2i32(c8 == c9)
	goto g
o:
	eU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = eV
	goto aC
an:
	aV = *(*int32)(unsafe.Add(a, uint32(v)+8))
	aW = base.I32_wrap_i64(bD)
	if aW&-129 != 67 {
		goto aF
	}
	if aV&-129 == 67 {
		ex = *(*int64)(unsafe.Add(a, uint32(A)+8))
		*(*int64)(unsafe.Add(a, uint32(k)+24)) = ex
		ey = *(*int64)(unsafe.Add(a, uint32(A)))
		*(*int64)(unsafe.Add(a, uint32(k)+16)) = ey
		ez = *(*int64)(unsafe.Add(a, uint32(v)))
		*(*int64)(unsafe.Add(a, uint32(k))) = ez
		eA = *(*int64)(unsafe.Add(a, uint32(v)+8))
		*(*int64)(unsafe.Add(a, uint32(k)+8)) = eA
		db = Fn2093(m, k+16, k)
		a = m.M
		O = db
		goto p
	}
aF:
	if aW != aV {
		O = 0
		goto p
	}
	fp = *(*float64)(unsafe.Add(a, uint32(A)))
	fq = *(*float64)(unsafe.Add(a, uint32(v)))
	O = base.B2i32(base.I32_trunc_sat_f64_u(fp) == base.I32_trunc_sat_f64_u(fq))
	goto p
ao:
	if aX == 6 {
		goto aG
	}
	b9 = float64(0)
aH:
	au = b9
	goto au
aq:
	dh = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	r = *(*int64)(unsafe.Add(a, uint32(aY+dh)))
	if r == 0 {
		bG = 0
		*(*int64)(unsafe.Add(a, uint32(e)+40)) = bG
		*(*int64)(unsafe.Add(a, uint32(e)+32)) = bG
		goto h
	}
	if !(18444492273895866367 < uint64(r)) {
		*(*int64)(unsafe.Add(a, uint32(e)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(e)+32)) = r
		goto h
	}
	if r&4398046511104 != 0 {
		Fn1982(m, e+32, r)
		a = m.M
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = int64(uint64(r)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(r))
	goto h
as:
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(w))) = 4665148671816368128
	goto y
ar:
	eH = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(e))) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = eI
	Fn1045(m, e+32, e)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = 195
	fs = *(*float64)(unsafe.Add(a, uint32(e)+32))
	*(*float64)(unsafe.Add(a, uint32(w))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(fs))
	goto y
at:
	ft = *(*float64)(unsafe.Add(a, uint32(a0)))
	ah = base.I32_trunc_sat_f64_u(ft)
	if a1 == ah {
		B = 1
		goto i
	}
	di = 0
	ai = *(*int32)(unsafe.Add(a, _consts[1]))
	aj = ai + ah
	dj = *(*int32)(unsafe.Add(a, uint32(aj)))
	if dj != a2 {
		goto aI
	}
	if bI == 195 {
		goto aJ
	}
	dk = Fn2091(m, a1, ah, a2)
	a = m.M
	B = dk
	goto i
aI:
	B = di
	goto i
aJ:
	eL = *(*int64)(unsafe.Add(a, uint32(aj+4)))
	eM = *(*int64)(unsafe.Add(a, uint32(ai)+uint32(_consts[37])))
	eN = *(*int64)(unsafe.Add(a, uint32(aj+4)))
	eO = *(*int64)(unsafe.Add(a, uint32(ai)+uint32(_consts[37])))
	B = base.B2i32(eL == eM) & base.B2i32(eN == eO)
	goto i
aG:
	b9 = float64(1)
	goto aH
av:
	dn = Fn2003(m, a5, a4)
	a = m.M
	C = dn
	goto aw
q:
	R = bL<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(j)) | -2251799813685248
	goto z
ax:
	if base.F64_ge(j, float64(0)) == 0 {
		goto aK
	}
	if base.F64_lt(j, float64(4.294967296e+09)) != 0 {
		goto q
	}
aK:
	if base.F64_ge(j, float64(2.251799813685248e+15)) == 0 {
		goto A
	}
	if base.F64_lt(j, float64(2.251804108652544e+15)) == 0 {
		goto A
	}
	a9 = base.I32_trunc_sat_f64_u(base.F64_add(j, float64(-2.251799813685248e+15)))
aL:
	R = base.I64_extend_i32_u(a9) | -2212217395085312
	goto z
ay:
	bO = 9221120237041090560
	goto az
A:
	do = 0
	a7 = Fn1981(m, do, 4)
	a = m.M
	dp = *(*int32)(unsafe.Add(a, _consts[1]))
	al = a7 + dp
	bP = base.I64_trunc_sat_f64_u(base.F64_abs(j))
	*(*int64)(unsafe.Add(a, uint32(al)+8)) = bP
	*(*int32)(unsafe.Add(a, uint32(al))) = base.F64_lt(j, float64(0))
	if uint64(bP) < 4294967296 {
		goto aM
	}
	a8 = 2
aN:
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = a8
	a9 = a7
	goto aL
aM:
	a8 = 1
	goto aN
aA:
	bQ = -2243003720663040
	goto aB
Y:
	if x == 0 {
		goto s
	}
	goto e
	goto e
}
func Fn368(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var bn, b, bo, bp, j, d, A, B, bq, br, bs, n, C, bt, bu, bv int32
	var o, bw, bx, D, by, bz, bA, p, bB, bC, bD, E, bE, bF, bG, q int32
	var bH, bI, ah, bJ, bK, ai, bL, aj, ak, F, r, bM, bN, bO, bP, s int32
	var bQ, bR, t, al, am, an, f, ao, ap, bS, bT, e, bU, k, G, aq int32
	var H, bV, bW, bX, I, J, K, bY, bZ, ar, as, b0, b1, L, b2, b3 int32
	var b4, u, b5, b6, at, au, b7, b8, b9, ca, N, cb, cc, cd, v, av int32
	var ce, cf, cg, aw, ax, O, w, ch, ci, cj, ck, l, cl, ay, x, az int32
	var cm, cn, co, cp, cq, cr, cs int32
	var c, ct, cu, P, cv, g, cw, cx, cy, Q, cz, cA, cB, cC, cD, cE int64
	var aA, cF, cG, R, cH, cI, aB, cJ, cK, cL, cM, cN, cO, cP, aC, cQ int64
	var cR, S, cS, cT, aD, aE, cU, cV, aF, cW, h, aG, cX, cY, aH, aI int64
	var aJ, aK, cZ, c0, c1, c2, aL, aM, c3, aN, c4, c5, c6, c7, c8, y int64
	var c9, da, db, dc, dd, de, df, dg, T, dh, di, dj, dk, dl, dm, dn int64
	var do, dp, dq, dr, ds, dt, du, dv, z, dw, dx, dy, U, aO, dz, aP int64
	var aQ, dA, dB, aR, aS, aT, aU, aV, aW, aX, dC, dD, dE, dF, dG, dH int64
	var dI, dJ, dK, dL, dM, dN, dO, aY, dP, V, W, dQ, dR, dS, dT, dU int64
	var dV, dW, dX, aZ int64
	var X, a0, Y, a1, a2, Z, dY, aa, a3, a4, a5, a6, ab, dZ, d0, a7 float64
	var a8, a9, ba, ac, d1, bb, bc, bd, be, ad, i, d2, d3, d4, bf, bg float64
	var bh, ae, d5, bi, bj, af, bk, bl, bm, ag, d6, d7 float64
	bn = m.G0
	b = bn - 3136
	m.G0 = b
	if 33030144 <= uint32(b+1072) {
		goto j
	}
	bo = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(bo-(b+1072)) < 131073 {
		goto j
	}
	Fn474(m, b+1072)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
j:
	c = 0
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
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = c
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	d = j + l1
	A = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1792)))
	X = *(*float64)(unsafe.Add(a, uint32(d)+1784))
	*(*float64)(unsafe.Add(a, uint32(b)+3120)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = base.I64_extend_i32_u(A) & 255
	a0 = base.F64_convert_i32_u(l1)
	if 1 < uint32((A+-1)&255) {
		goto u
	}
	Y = float64(0)
	if base.F64_gt(X, Y)|base.F64_lt(X, Y) == 1 {
		goto k
	}
	aa = Y
	g = 7
l:
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = g
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = cw
	if 1 < uint64(g+-1) {
		goto v
	}
	a3 = *(*float64)(unsafe.Add(a, uint32(b)+1040))
	a4 = float64(0)
	if base.F64_gt(a3, a4)|base.F64_lt(a3, a4) == 1 {
		goto m
	}
n:
	aY = int64(*(*uint8)(unsafe.Add(a, uint32(d)+1840)))
	d7 = *(*float64)(unsafe.Add(a, uint32(d)+1832))
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = d7
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aY
	dP = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dP
	Fn2110(m, b+3120, b+64, 76232, 1133568)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = V
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dR
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = V
	dS = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b))) = dV
	Fn1307(m, b+3120, b+48, b+32, b+16, b)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
b:
	cs = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if cs == 0 {
		goto w
	}
	dW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dX
x:
	m.G0 = b + 3136
	return
a:
	return
o:
	aa = float64(0)
	g = 7
	goto l
k:
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = a0
	cv = int64(*(*uint8)(unsafe.Add(a, uint32(d)+1792)))
	dY = *(*float64)(unsafe.Add(a, uint32(d)+1784))
	aa = dY
	g = cv
	goto l
u:
	if A&255 == 0 {
		goto o
	}
	ct = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = cu
	B = b + 768
	P = *(*int64)(unsafe.Add(a, uint32(B)+8))
	if P != 1 {
		goto y
	}
	a1 = *(*float64)(unsafe.Add(a, uint32(B)))
	a2 = float64(0)
	n = base.F64_gt(a1, a2) | base.F64_lt(a1, a2)
d:
	if n == 0 {
		goto o
	}
	goto k
y:
	Z = *(*float64)(unsafe.Add(a, uint32(B)))
	if P&-129 == 67 {
		bq = 0
		br = *(*int32)(unsafe.Add(a, _consts[1]))
		bs = *(*int32)(unsafe.Add(a, uint32(br+base.I32_trunc_sat_f64_u(Z))))
		n = base.B2i32(bs != bq)
		goto d
	}
	if P == 4 {
		n = base.F64_ne(Z, float64(0))
		goto d
	}
	n = base.B2i32(base.I32_trunc_sat_f64_u(Z) != 0)
	goto d
m:
	cz = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = cA
	Fn2110(m, b+3120, b+736, 85840, 1132488)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	cB = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = cB
	dZ = *(*float64)(unsafe.Add(a, uint32(b)+3120))
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = dZ
	cC = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = cD
	Fn2110(m, b+3120, b+720, 85864, 1132560)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	cE = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = cE
	d0 = *(*float64)(unsafe.Add(a, uint32(b)+3120))
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = d0
	aA = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(aA+-1) {
		goto z
	}
	a7 = *(*float64)(unsafe.Add(a, uint32(l4)))
	a8 = float64(0)
	if base.F64_gt(a7, a8)|base.F64_lt(a7, a8) == 1 {
		goto p
	}
	goto b
v:
	if g == 0 {
		goto n
	}
	cx = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = cy
	C = b + 752
	Q = *(*int64)(unsafe.Add(a, uint32(C)+8))
	if Q != 1 {
		goto A
	}
	a5 = *(*float64)(unsafe.Add(a, uint32(C)))
	a6 = float64(0)
	o = base.F64_gt(a5, a6) | base.F64_lt(a5, a6)
e:
	if o == 0 {
		goto n
	}
	goto m
A:
	ab = *(*float64)(unsafe.Add(a, uint32(C)))
	if Q&-129 == 67 {
		bt = 0
		bu = *(*int32)(unsafe.Add(a, _consts[1]))
		bv = *(*int32)(unsafe.Add(a, uint32(bu+base.I32_trunc_sat_f64_u(ab))))
		o = base.B2i32(bv != bt)
		goto e
	}
	if Q == 4 {
		o = base.F64_ne(ab, float64(0))
		goto e
	}
	o = base.B2i32(base.I32_trunc_sat_f64_u(ab) != 0)
	goto e
p:
	cH = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = cI
	Fn2110(m, b+3120, b+688, 91176, 1132632)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	d1 = *(*float64)(unsafe.Add(a, uint32(b)+3120))
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = d1
	aB = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = aB
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = cJ
	Fn2110(m, b+960, b+672, 72264, 1256616)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	cK = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = cP
	Fn1300(m, b+1040, b+656, b+640, b+624)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	if 1 < uint64(aC+-1) {
		goto B
	}
	bb = *(*float64)(unsafe.Add(a, uint32(b)+1040))
	bc = float64(0)
	if base.F64_gt(bb, bc)|base.F64_lt(bb, bc) == 1 {
		goto q
	}
r:
	aF = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = aF
C:
	cW = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = cW
	h = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = h
	i = *(*float64)(unsafe.Add(a, uint32(b)+976))
	ah = base.I32_trunc_sat_f64_u(i)
	aG = h & 4294967295
	if aG != 7 {
		goto D
	}
	if ah == 0 {
		goto b
	}
D:
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = cY
	Fn2110(m, b+3120, b+544, 91176, 1132776)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	aH = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = aI
	aJ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = aJ
	aK = 7
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aH
	cZ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	c0 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = c0
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = cZ
	Fn1303(m, b+3120, b+528, b+512, b+496)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = a0
	c1 = int64(*(*uint8)(unsafe.Add(a, uint32(d)+896)))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = c1
	d2 = *(*float64)(unsafe.Add(a, uint32(d)+888))
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = d2
	d3 = *(*float64)(unsafe.Add(a, uint32(l4)))
	c2 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	ai = b + 944
	bL = 2
	aj = int32(*(*uint8)(unsafe.Add(a, _consts[23])))
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(aj<<1)+uint32(_consts[19]))))
	F = aj * 12
	r = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[20])))
	bM = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[21])))
	if uint32(bM) <= uint32(r) {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[20]))) = r + ak
	bN = *(*int32)(unsafe.Add(a, _consts[22]))
	bO = 7
	*(*uint8)(unsafe.Add(a, uint32(bN+int32(uint32(r)>>4)))) = uint8(bO)
	s = r
F:
	*(*int64)(unsafe.Add(a, uint32(ai)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(ai))) = base.F64_convert_i32_u(s)
	bQ = 0
	bR = *(*int32)(unsafe.Add(a, _consts[1]))
	t = bR + s
	*(*uint16)(unsafe.Add(a, uint32(t)+2)) = uint16(bL)
	*(*uint16)(unsafe.Add(a, uint32(t))) = uint16(bQ)
	*(*int64)(unsafe.Add(a, uint32(t)+4)) = 65536
	al = s + 16
	am = 2147483647
	if uint32(al) < uint32(am) {
		goto G
	}
	an = am
H:
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = an
	d4 = *(*float64)(unsafe.Add(a, uint32(b)+944))
	f = j + base.I32_trunc_sat_f64_u(d4)
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(c2)
	ao = 2
	*(*uint8)(unsafe.Add(a, uint32(f)+17)) = uint8(ao)
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = 4607182418800017408
	*(*float64)(unsafe.Add(a, uint32(f)+24)) = d3
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(ao)
	ap = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[40])))
	if ap != 0 {
		goto I
	}
	bS = 0
	bT = m.G0
	e = bT - 32
	m.G0 = e
	bU = *(*int32)(unsafe.Add(a, _consts[1]))
	k = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[41])))
	G = Fn2071(m, k, k)
	a = m.M
	aq = k << 3
	if aq == bS {
		goto J
	}
	H = *(*int32)(unsafe.Add(a, _consts[1]))
	bV = *(*int32)(unsafe.Add(a, uint32(H+G)+4))
	base.MemoryCopy(m, H+bV, H+91464, aq)
J:
	if k < 1 {
		goto K
	}
	bW = 0
	bX = *(*int32)(unsafe.Add(a, _consts[1]))
	I = 91464
	J = bW
	K = bX
L:
	aL = *(*int64)(unsafe.Add(a, uint32(K+I)))
	if aL&-8796093022208 != -1618481116086272 {
		ar = K
		goto M
	}
	bY = Fn2080(m, base.I32_wrap_i64(aL))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(e)+16)) = base.F64_convert_i32_u(bY)
	aM = 72
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = aM
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = aM
	c3 = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(e))) = c3
	Fn2077(m, G, J, e)
	a = m.M
	bZ = *(*int32)(unsafe.Add(a, _consts[1]))
	ar = bZ
M:
	as = J + 1
	if k != as {
		I = I + 8
		J = as
		K = ar
		goto L
	}
K:
	m.G0 = e + 32
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = base.F64_convert_i32_u(G)
	aN = 72
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aN
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = c6
	Fn1003(m, b+3120, b+480, 1055880, b+464)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
N:
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = c8
	y = 0
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = y
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = da
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = y
	db = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = dc
	Fn1307(m, b+3120, b+448, b+432, b+416, b+400)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	dd = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(l5))) = de
	*(*float64)(unsafe.Add(a, uint32(b)+3120)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = h
	if 1 < uint64(h+-1) {
		goto O
	}
	bf = float64(0)
	if base.F64_gt(i, bf)|base.F64_lt(i, bf) == 0 {
		af = i
		goto P
	}
Q:
	if aG != 72 {
		goto R
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(j+ah)))
	at = 1
	bi = base.F64_convert_i32_u(b5)
S:
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = 2
	au = at & base.F64_eq(bi, float64(2))
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = base.F64_convert_i32_u(au)
	if au != 1 {
		goto T
	}
	dk = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = dn
	Fn369(m, b+928, b+352, b+336)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
T:
	do = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = dp
	Fn2110(m, b+912, b+320, 91080, 1133136)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	dq = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = dr
	Fn2110(m, b+896, b+304, 88456, 1133208)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	ds = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = dv
	Fn1298(m, b+3120, b+288, b+272)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = z
	dw = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(l4))) = dw
	bj = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = z
	*(*float64)(unsafe.Add(a, uint32(b)+3120)) = bj
	if 1 < uint64(z+-1) {
		goto U
	}
	af = bj
P:
	bk = float64(0)
	if base.F64_gt(af, bk)|base.F64_lt(af, bk) == 1 {
		goto s
	}
c:
	aw = int32(*(*uint8)(unsafe.Add(a, _consts[42])))
	ax = int32(*(*uint16)(unsafe.Add(a, uint32(aw<<1)+uint32(_consts[19]))))
	O = aw * 12
	w = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[20])))
	ch = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[21])))
	if uint32(ch) <= uint32(w) {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[20]))) = w + ax
	ci = *(*int32)(unsafe.Add(a, _consts[22]))
	cj = 72
	*(*uint8)(unsafe.Add(a, uint32(ci+int32(uint32(w)>>4)))) = uint8(cj)
	l = w
W:
	cl = 0
	ay = *(*int32)(unsafe.Add(a, _consts[1]))
	x = ay + l
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = cl
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = 4
	az = l + 16
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = az
	*(*int32)(unsafe.Add(a, uint32(x))) = 0
	base.MemoryFill(m, ay+az, int32(0), int32(32))
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(l4))) = base.F64_convert_i32_u(l)
	*(*int32)(unsafe.Add(a, uint32(j+l))) = 0
	dD = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = dE
	Fn2110(m, b+928, b+160, 88456, 1133352)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	dF = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = dI
	Fn1320(m, b+3120, b+144, b+128)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	dJ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dM
	Fn233(m, b+3120, l1, b+112, b+96)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	dN = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dO
	Fn299(m, b+3120, l1, b+80)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	goto b
z:
	if aA == 0 {
		goto b
	}
	cF = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = cG
	D = b + 704
	R = *(*int64)(unsafe.Add(a, uint32(D)+8))
	if R != 1 {
		goto X
	}
	a9 = *(*float64)(unsafe.Add(a, uint32(D)))
	ba = float64(0)
	p = base.F64_gt(a9, ba) | base.F64_lt(a9, ba)
f:
	if p == 0 {
		goto b
	}
	goto p
X:
	ac = *(*float64)(unsafe.Add(a, uint32(D)))
	if R&-129 == 67 {
		by = 0
		bz = *(*int32)(unsafe.Add(a, _consts[1]))
		bA = *(*int32)(unsafe.Add(a, uint32(bz+base.I32_trunc_sat_f64_u(ac))))
		p = base.B2i32(bA != by)
		goto f
	}
	if R == 4 {
		p = base.F64_ne(ac, float64(0))
		goto f
	}
	p = base.B2i32(base.I32_trunc_sat_f64_u(ac) != 0)
	goto f
q:
	cS = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = cT
	Fn2110(m, b+3120, b+592, 91176, 1132704)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	aD = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aD
	cU = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = cV
	Fn1301(m, b+1024, b+576, b+560)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	goto C
B:
	if aC == 0 {
		goto r
	}
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = cR
	E = b + 608
	S = *(*int64)(unsafe.Add(a, uint32(E)+8))
	if S != 1 {
		goto Y
	}
	bd = *(*float64)(unsafe.Add(a, uint32(E)))
	be = float64(0)
	q = base.F64_gt(bd, be) | base.F64_lt(bd, be)
g:
	if q == 0 {
		goto r
	}
	goto q
Y:
	ad = *(*float64)(unsafe.Add(a, uint32(E)))
	if S&-129 == 67 {
		bE = 0
		bF = *(*int32)(unsafe.Add(a, _consts[1]))
		bG = *(*int32)(unsafe.Add(a, uint32(bF+base.I32_trunc_sat_f64_u(ad))))
		q = base.B2i32(bG != bE)
		goto g
	}
	if S == 4 {
		q = base.F64_ne(ad, float64(0))
		goto g
	}
	q = base.B2i32(base.I32_trunc_sat_f64_u(ad) != 0)
	goto g
E:
	bP = Fn2003(m, ak, 7)
	a = m.M
	s = bP
	goto F
G:
	an = al
	goto H
I:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(ap)
	goto N
s:
	aO = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = aO
	dz = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = dz
	av = base.I32_wrap_i64(aO)
	if av == 72 {
		goto Z
	}
	if av == 0 {
		goto aa
	}
	aP = 1
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = aP
	aQ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = aQ
	dA = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	dB = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = dB
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = dA
	Fn727(m, b+3120, b+192, 304, b+176, 1133280, 1)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	aR = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = aR
	goto c
t:
	dx = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = dy
	N = b + 256
	U = *(*int64)(unsafe.Add(a, uint32(N)+8))
	if U != 1 {
		goto ab
	}
	bl = *(*float64)(unsafe.Add(a, uint32(N)))
	bm = float64(0)
	v = base.F64_gt(bl, bm) | base.F64_lt(bl, bm)
h:
	if v == 0 {
		goto c
	}
	goto s
U:
	if z == 0 {
		goto c
	}
	goto t
O:
	if h == 0 {
		goto c
	}
	df = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = dg
	L = b + 384
	T = *(*int64)(unsafe.Add(a, uint32(L)+8))
	if T != 1 {
		goto ac
	}
	bg = *(*float64)(unsafe.Add(a, uint32(L)))
	bh = float64(0)
	u = base.F64_gt(bg, bh) | base.F64_lt(bg, bh)
i:
	if u != 0 {
		goto Q
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+3120)) = i
	goto t
ac:
	ae = *(*float64)(unsafe.Add(a, uint32(L)))
	if T&-129 == 67 {
		b2 = 0
		b3 = *(*int32)(unsafe.Add(a, _consts[1]))
		b4 = *(*int32)(unsafe.Add(a, uint32(b3+base.I32_trunc_sat_f64_u(ae))))
		u = base.B2i32(b4 != b2)
		goto i
	}
	if T == 4 {
		u = base.F64_ne(ae, float64(0))
		goto i
	}
	u = base.B2i32(base.I32_trunc_sat_f64_u(ae) != 0)
	goto i
R:
	dh = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = di
	Fn1308(m, b+3120, b+368)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	dj = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	d5 = *(*float64)(unsafe.Add(a, uint32(b)+3120))
	at = base.B2i32(dj == 1)
	bi = d5
	goto S
ab:
	ag = *(*float64)(unsafe.Add(a, uint32(N)))
	if U&-129 == 67 {
		cb = 0
		cc = *(*int32)(unsafe.Add(a, _consts[1]))
		cd = *(*int32)(unsafe.Add(a, uint32(cc+base.I32_trunc_sat_f64_u(ag))))
		v = base.B2i32(cd != cb)
		goto h
	}
	if U == 4 {
		v = base.F64_ne(ag, float64(0))
		goto h
	}
	v = base.B2i32(base.I32_trunc_sat_f64_u(ag) != 0)
	goto h
aa:
	Fn2001(m, 42, 72808)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	d6 = *(*float64)(unsafe.Add(a, uint32(b)+928))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(d6))
	aT = 72
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = aT
	aU = 0
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = aU
	aV = 1
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = aV
	aW = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = aW
	aX = 2
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aX
	dC = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = dC
	Fn709(m, b+3120, b+240, b+224, b+208)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = 0
	goto c
V:
	ck = Fn2003(m, ax, 72)
	a = m.M
	l = ck
	goto W
w:
	aZ = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aZ
	*(*int64)(unsafe.Add(a, uint32(l0))) = aZ
	goto x
}
func Fn503(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var bh, b, bi, bj, bk, bl, v, bm, bn, bo, k, P, Q, bp, R, S int32
	var bq, br, bs, bt, bu, bv, T, g, bw, bx, c, U, w, by, bz, bA int32
	var V, W, X, Y, x, bB, y, z, bC, bD, i, bE, bF, A, bG, bH int32
	var bI, l, bJ, bK, Z, bL, aa, ab, B, n, bM, bN, bO, bP, o, bQ int32
	var bR, p, ac, ad, ae, af, h, bS, ag, bT, bU, e, bV, j, C, ah int32
	var D, bW, bX, bY, E, F, G, bZ, b0, ai, aj, b1, b2, H, b3, b4 int32
	var b5, q, b6, b7, b8, b9, ca, cb, cc, cd, ce, cf int32
	var d, cg, ch, ci, cj, ak, ck, cl, I, al, am, cm, cn, co, cp, an int64
	var ao, cq, cr, cs, ct, ap, cu, cv, cw, cx, cy, cz, cA, cB, cC, cD int64
	var cE, cF, cG, cH, cI, cJ, cK, cL, aq, f, ar, as, cM, cN, cO, cP int64
	var cQ, at, cR, cS, cT, cU, au, r, cV, cW, cX, cY, cZ, s, c0, c1 int64
	var c2, c3, c4, c5, av, c6, c7, J, aw, ax, c8, c9, ay, az, aA, da int64
	var db, dc, dd, de, df, aB, aC, dg, aD, dh, di, dj, dk, dl, aE, aF int64
	var dm, dn, aG, do, dp, K, dq, dr, ds, dt, aH, aI, du, dv, aJ, aK int64
	var t, dw, dx, dy, dz, dA, dB, dC, dD, dE, dF, aL, aM, dG, dH, aN int64
	var aO, u, dI, dJ, aP, aQ, dK, dL, dM, dN, aR, aS, dO, dP, aT, aU int64
	var dQ, dR, dS, dT, aV, aW, dU, dV, aX, aY, dW, dX, dY, dZ int64
	var aZ, a0, a1, a2, L, a3, a4, a5, a6, d0, d1, d2, a7, a8, a9, ba float64
	var bb, bc, N, d3, d4, d5, bd, be, bf, bg, O float64
	_, _ = bt, bu
	bh = m.G0
	b = bh - 3264
	m.G0 = b
	if 33030144 <= uint32(b+1200) {
		goto l
	}
	bi = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(bi-(b+1200)) < 131073 {
		goto l
	}
	Fn474(m, b+1200)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
l:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = d
	bk = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bk == 5 {
		goto g
	}
	cg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = cj
	Fn488(m, b+3248, b+832, b+816)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	if 1 < uint64(ak+-1) {
		goto r
	}
	aZ = *(*float64)(unsafe.Add(a, uint32(b)+3248))
	a0 = float64(0)
	if base.F64_gt(aZ, a0)|base.F64_lt(aZ, a0) == 1 {
		goto g
	}
m:
	bt = 0
	cA = *(*int64)(unsafe.Add(a, _consts[47]))
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = cA
	bu = 8
	cB = *(*int64)(unsafe.Add(a, _consts[48]))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = cB
	cC = *(*int64)(unsafe.Add(a, _consts[49]))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = cC
	cD = *(*int64)(unsafe.Add(a, _consts[50]))
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	cF = *(*int64)(unsafe.Add(a, uint32(l2)))
	cG = *(*int64)(unsafe.Add(a, _consts[44]))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = cG
	cH = *(*int64)(unsafe.Add(a, _consts[43]))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = cH
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = cF
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = cE
	Fn656(m, b+1152, b+784, b+768)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = cJ
	T = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if T != 33 {
		goto s
	}
	cK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = cL
	g = b + 1072
	bw = 0
	bx = m.G0
	c = bx - 48
	m.G0 = c
	U = *(*int32)(unsafe.Add(a, _consts[1]))
	d0 = *(*float64)(unsafe.Add(a, uint32(b+752)))
	w = U + base.I32_trunc_sat_f64_u(d0)
	by = *(*int32)(unsafe.Add(a, uint32(w)))
	if by == bw {
		goto t
	}
	bz = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if bz != 0 {
		goto u
	}
t:
	aq = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = aq
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = aq
e:
	as = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = as
	cM = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = cM
	V = base.I32_wrap_i64(as)
	if V == 33 {
		goto v
	}
	if V != 6 {
		goto w
	}
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(g))) = 4665131079630323712
n:
	m.G0 = c + 48
	cP = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = cQ
	W = b + 736
	X = 69528
	Y = 8
	at = *(*int64)(unsafe.Add(a, uint32(W)+8))
	if at&-129 == 67 {
		goto x
	}
	i = 0
f:
	a8 = base.F64_convert_i32_s(i)
y:
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = a8
	au = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = au
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = r
	cV = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = cW
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = r
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = cY
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = au
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = cZ
	Fn1307(m, b+1104, b+720, b+704, b+688, b+672)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = s
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = c5
	Fn1307(m, b+1168, b+656, b+640, b+624, b+608)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	av = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	if 1 < uint64(av+-1) {
		goto z
	}
	a9 = *(*float64)(unsafe.Add(a, uint32(b)+1168))
	ba = float64(0)
	if base.F64_gt(a9, ba)|base.F64_lt(a9, ba) != 1 {
		goto h
	}
A:
	ax = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = ax
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = c9
	ay = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ax
	Fn1301(m, b+1184, b+576, b+560)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	az = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = az
	aA = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = az
	da = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = db
	Fn1301(m, b+3248, b+544, b+528)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	Z = b + 992
	bL = 2
	aa = int32(*(*uint8)(unsafe.Add(a, _consts[23])))
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(aa<<1)+uint32(_consts[19]))))
	B = aa * 12
	n = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[20])))
	bM = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[21])))
	if uint32(bM) <= uint32(n) {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[20]))) = n + ab
	bN = *(*int32)(unsafe.Add(a, _consts[22]))
	bO = 7
	*(*uint8)(unsafe.Add(a, uint32(bN+int32(uint32(n)>>4)))) = uint8(bO)
	o = n
C:
	*(*int64)(unsafe.Add(a, uint32(Z)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(Z))) = base.F64_convert_i32_u(o)
	bQ = 0
	bR = *(*int32)(unsafe.Add(a, _consts[1]))
	p = bR + o
	*(*uint16)(unsafe.Add(a, uint32(p)+2)) = uint16(bL)
	*(*uint16)(unsafe.Add(a, uint32(p))) = uint16(bQ)
	*(*int64)(unsafe.Add(a, uint32(p)+4)) = 65536
	ac = o + 16
	ad = 2147483647
	if uint32(ac) < uint32(ad) {
		goto D
	}
	ae = ad
E:
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = ae
	dc = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = dd
	af = *(*int32)(unsafe.Add(a, _consts[1]))
	d3 = *(*float64)(unsafe.Add(a, uint32(b)+1152))
	h = af + base.I32_trunc_sat_f64_u(d3)
	d4 = *(*float64)(unsafe.Add(a, uint32(b)+1184))
	*(*float64)(unsafe.Add(a, uint32(h)+24)) = d4
	de = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(de)
	d5 = *(*float64)(unsafe.Add(a, uint32(b)+3248))
	*(*float64)(unsafe.Add(a, uint32(h)+32)) = d5
	df = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*uint8)(unsafe.Add(a, uint32(h)+17)) = uint8(df)
	bS = 2
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(bS)
	ag = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[51])))
	if ag != 0 {
		goto F
	}
	bT = 0
	bU = m.G0
	e = bU - 32
	m.G0 = e
	bV = *(*int32)(unsafe.Add(a, _consts[1]))
	j = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[52])))
	C = Fn2071(m, j, j)
	a = m.M
	ah = j << 3
	if ah == bT {
		goto G
	}
	D = *(*int32)(unsafe.Add(a, _consts[1]))
	bW = *(*int32)(unsafe.Add(a, uint32(D+C)+4))
	base.MemoryCopy(m, D+bW, D+69616, ah)
G:
	if j < 1 {
		goto H
	}
	bX = 0
	bY = *(*int32)(unsafe.Add(a, _consts[1]))
	E = 69616
	F = bX
	G = bY
I:
	aB = *(*int64)(unsafe.Add(a, uint32(G+E)))
	if aB&-8796093022208 != -1618481116086272 {
		ai = G
		goto J
	}
	bZ = Fn2080(m, base.I32_wrap_i64(aB))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(e)+16)) = base.F64_convert_i32_u(bZ)
	aC = 72
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = aC
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = aC
	dg = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(e))) = dg
	Fn2077(m, C, F, e)
	a = m.M
	b0 = *(*int32)(unsafe.Add(a, _consts[1]))
	ai = b0
J:
	aj = F + 1
	if j != aj {
		E = E + 8
		F = aj
		G = ai
		goto I
	}
H:
	m.G0 = e + 32
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = base.F64_convert_i32_u(C)
	aD = 72
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aD
	dh = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = dj
	Fn1003(m, b+992, b+512, 1050040, b+496)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
K:
	dk = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = dl
	aE = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = aE
	aF = 1
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = aF
	dm = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = dn
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aF
	Fn1301(m, b+960, b+480, b+464)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	aG = *(*int64)(unsafe.Add(a, uint32(b)+968))
	if 1 < uint64(aG+-1) {
		goto L
	}
	bd = *(*float64)(unsafe.Add(a, uint32(b)+960))
	be = float64(0)
	if base.F64_gt(bd, be)|base.F64_lt(bd, be) == 1 {
		goto o
	}
p:
	dM = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = dN
	aR = 4613937818241073152
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = aR
	aS = 1
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = aS
	dO = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = dP
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aS
	Fn1301(m, b+992, b+208, b+192)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	aT = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = aU
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = dR
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aT
	Fn727(m, b+992, b+176, 4392, b+160, 1050256, 1)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	dS = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = dT
	aV = 4616189618054758400
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = aV
	aW = 1
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aW
	dU = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = dV
	Fn1301(m, b+992, b+144, b+128)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	aX = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = aY
	dW = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = dX
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aX
	Fn727(m, b+992, b+112, 6232, b+96, 1050328, 1)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
M:
	dY = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dZ
q:
	m.G0 = b + 3264
	return
a:
	return
g:
	a3 = *(*float64)(unsafe.Add(a, uint32(l3)))
	al = *(*int64)(unsafe.Add(a, _consts[43]))
	a4 = *(*float64)(unsafe.Add(a, _consts[44]))
	am = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if am != 1 {
		goto N
	}
	if al != 1 {
		goto b
	}
	if base.F64_ne(a3, a4) != 0 {
		goto b
	}
c:
	ap = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = ap
O:
	cy = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cz
	goto q
r:
	if ak == 0 {
		goto m
	}
	ck = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = cl
	v = b + 800
	I = *(*int64)(unsafe.Add(a, uint32(v)+8))
	if I != 1 {
		goto P
	}
	a1 = *(*float64)(unsafe.Add(a, uint32(v)))
	a2 = float64(0)
	k = base.F64_gt(a1, a2) | base.F64_lt(a1, a2)
i:
	if k == 0 {
		goto m
	}
	goto g
P:
	L = *(*float64)(unsafe.Add(a, uint32(v)))
	if I&-129 == 67 {
		bm = 0
		bn = *(*int32)(unsafe.Add(a, _consts[1]))
		bo = *(*int32)(unsafe.Add(a, uint32(bn+base.I32_trunc_sat_f64_u(L))))
		k = base.B2i32(bo != bm)
		goto i
	}
	if I == 4 {
		k = base.F64_ne(L, float64(0))
		goto i
	}
	k = base.B2i32(base.I32_trunc_sat_f64_u(L) != 0)
	goto i
d:
	cu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cx
	Fn673(m, b+1184, b+16, b)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	goto O
b:
	a5 = *(*float64)(unsafe.Add(a, uint32(l3)))
	an = *(*int64)(unsafe.Add(a, _consts[45]))
	a6 = *(*float64)(unsafe.Add(a, _consts[46]))
	ao = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if ao != 1 {
		goto Q
	}
	if an != 1 {
		goto d
	}
	if base.F64_ne(a5, a6) != 0 {
		goto d
	}
	goto c
N:
	P = base.I32_wrap_i64(al)
	Q = base.I32_wrap_i64(am)
	if Q&-129 != 67 {
		goto R
	}
	if P&-129 == 67 {
		goto S
	}
R:
	if Q != P {
		goto b
	}
	if base.I32_trunc_sat_f64_u(a3) != base.I32_trunc_sat_f64_u(a4) {
		goto b
	}
	goto c
S:
	cm = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cn
	co = *(*int64)(unsafe.Add(a, _consts[44]))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = co
	cp = *(*int64)(unsafe.Add(a, _consts[43]))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cp
	bp = Fn2093(m, b+80, b+64)
	a = m.M
	if bp != 0 {
		goto c
	}
	goto b
Q:
	R = base.I32_wrap_i64(an)
	S = base.I32_wrap_i64(ao)
	if S&-129 != 67 {
		goto T
	}
	if R&-129 == 67 {
		goto U
	}
T:
	if S != R {
		goto d
	}
	if base.I32_trunc_sat_f64_u(a5) == base.I32_trunc_sat_f64_u(a6) {
		goto c
	}
	goto d
U:
	cq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cr
	bq = 0
	cs = *(*int64)(unsafe.Add(a, _consts[46]))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cs
	ct = *(*int64)(unsafe.Add(a, _consts[45]))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ct
	br = Fn2093(m, b+48, b+32)
	a = m.M
	if br == bq {
		goto d
	}
	goto c
s:
	if T == 6 {
		goto V
	}
	a7 = float64(0)
W:
	a8 = a7
	goto y
u:
	bA = *(*int32)(unsafe.Add(a, uint32(w)+4))
	f = *(*int64)(unsafe.Add(a, uint32(U+bA)))
	if f == 0 {
		ar = 0
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = ar
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = ar
		goto e
	}
	if !(18444492273895866367 < uint64(f)) {
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = f
		goto e
	}
	if f&4398046511104 != 0 {
		Fn1982(m, c+32, f)
		a = m.M
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = int64(uint64(f)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	goto e
w:
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(g))) = 4665148671816368128
	goto n
v:
	cN = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c))) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = cO
	Fn1045(m, c+32, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 195
	d1 = *(*float64)(unsafe.Add(a, uint32(c)+32))
	*(*float64)(unsafe.Add(a, uint32(g))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(d1))
	goto n
x:
	d2 = *(*float64)(unsafe.Add(a, uint32(W)))
	x = base.I32_trunc_sat_f64_u(d2)
	if X == x {
		i = 1
		goto f
	}
	bB = 0
	y = *(*int32)(unsafe.Add(a, _consts[1]))
	z = y + x
	bC = *(*int32)(unsafe.Add(a, uint32(z)))
	if bC != Y {
		goto X
	}
	if at == 195 {
		goto Y
	}
	bD = Fn2091(m, X, x, Y)
	a = m.M
	i = bD
	goto f
X:
	i = bB
	goto f
Y:
	cR = *(*int64)(unsafe.Add(a, uint32(z+4)))
	cS = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[53])))
	cT = *(*int64)(unsafe.Add(a, uint32(z+4)))
	cU = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[53])))
	i = base.B2i32(cR == cS) & base.B2i32(cT == cU)
	goto f
V:
	a7 = float64(1)
	goto W
h:
	aw = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aw
	*(*int64)(unsafe.Add(a, uint32(l0))) = aw
	goto q
z:
	if av == 0 {
		goto h
	}
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = c7
	A = b + 592
	J = *(*int64)(unsafe.Add(a, uint32(A)+8))
	if J != 1 {
		goto Z
	}
	bb = *(*float64)(unsafe.Add(a, uint32(A)))
	bc = float64(0)
	l = base.F64_gt(bb, bc) | base.F64_lt(bb, bc)
j:
	if l != 0 {
		goto A
	}
	goto h
Z:
	N = *(*float64)(unsafe.Add(a, uint32(A)))
	if J&-129 == 67 {
		bG = 0
		bH = *(*int32)(unsafe.Add(a, _consts[1]))
		bI = *(*int32)(unsafe.Add(a, uint32(bH+base.I32_trunc_sat_f64_u(N))))
		l = base.B2i32(bI != bG)
		goto j
	}
	if J == 4 {
		l = base.F64_ne(N, float64(0))
		goto j
	}
	l = base.B2i32(base.I32_trunc_sat_f64_u(N) != 0)
	goto j
B:
	bP = Fn2003(m, ab, 7)
	a = m.M
	o = bP
	goto C
D:
	ae = ac
	goto E
F:
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(ag)
	goto K
o:
	dq = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = dr
	ds = *(*int64)(unsafe.Add(a, _consts[54]))
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = ds
	dt = *(*int64)(unsafe.Add(a, _consts[55]))
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = dt
	aH = 4613937818241073152
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = aH
	aI = 1
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = aI
	du = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = dv
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aI
	Fn1301(m, b+992, b+432, b+416)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = aK
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = t
	dw = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = dx
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aJ
	Fn1300(m, b+1136, b+400, b+384, b+368)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	dy = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = dB
	Fn727(m, b+992, b+352, 69064, b+336, 1050112, 1)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	dC = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = dD
	dE = *(*int64)(unsafe.Add(a, _consts[54]))
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = dE
	dF = *(*int64)(unsafe.Add(a, _consts[55]))
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = dF
	aL = 4616189618054758400
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = aL
	aM = 1
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aM
	dG = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = dH
	Fn1301(m, b+992, b+320, b+304)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	aN = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = aO
	u = 0
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = u
	dI = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = dJ
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aO
	Fn1300(m, b+992, b+288, b+272, b+256)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	aP = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = aQ
	dK = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = dL
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aP
	Fn727(m, b+992, b+240, 69056, b+224, 1050184, 1)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	goto M
L:
	if aG == 0 {
		goto p
	}
	do = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = dp
	H = b + 448
	K = *(*int64)(unsafe.Add(a, uint32(H)+8))
	if K != 1 {
		goto aa
	}
	bf = *(*float64)(unsafe.Add(a, uint32(H)))
	bg = float64(0)
	q = base.F64_gt(bf, bg) | base.F64_lt(bf, bg)
k:
	if q == 0 {
		goto p
	}
	goto o
aa:
	O = *(*float64)(unsafe.Add(a, uint32(H)))
	if K&-129 == 67 {
		b3 = 0
		b4 = *(*int32)(unsafe.Add(a, _consts[1]))
		b5 = *(*int32)(unsafe.Add(a, uint32(b4+base.I32_trunc_sat_f64_u(O))))
		q = base.B2i32(b5 != b3)
		goto k
	}
	if K == 4 {
		q = base.F64_ne(O, float64(0))
		goto k
	}
	q = base.B2i32(base.I32_trunc_sat_f64_u(O) != 0)
	goto k
}
func Fn562(m *base.Module, l0 int32) {
	m.Wasi_snapshot_preview1.Proc_exit(m, l0)
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn662(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, D, cI, cJ, cK, cL, aN, X, cM, cN, aO, aP, Y, aQ, Z, aR int64
	var aS, E, aT, aU, aV, cO, t, cP, cQ, aW, aa, cR, cS, aX, aY, ab int64
	var aZ, ac, a0, a1, F, a2, a3, a4, cT, cU, cV, a5, ad, cW, cX, a6 int64
	var a7, ae, a8, af, a9, ba, G, bb, bc, bd, cY, be, bf, bg, bh, ag int64
	var bi, bj, bk, cZ, c0, c1, H, bl, c2, c3, c4, c5, c6, bm, i, bn int64
	var bo, bp, bq, br, bs, c7, c8, c9, bt, bu, da, db, dc, dd, k, bv int64
	var de, bw, bx, df, dg, dh, di, by, bz, bA, dj, dk, dl, bB, bC, bD int64
	var dm, dn, do, bE, bF, bG, dp, dq, dr, u, ds, dt, du, dv int64
	var dw, b, e, dx, dy, bH, dz, bI, dA, dB, dC, l, v, dD, dE, dF int32
	var ah, dG, I, ai, n, dH, dI, dJ, dK, dL, J, dM, dN, dO, dP, dQ int32
	var aj, dR, dS, c, bJ, ak, bK, dT, K, dU, bL, al, bM, am, bN, dV int32
	var dW, bO, bP, bQ, bR, L, an, bS, dX, N, dY, dZ, d0, d1, d2, bT int32
	var bU, ao, ap, aq, d3, o, w, d4, d5, d6, ar, d7, O, as, p, d8 int32
	var d9, ea, eb, ec, at, ed, ee, ef, eg, bV, P, au, q, eh, ei, ej int32
	var ek, el, r, x, em, en, eo, av, ep, Q, aw, s, eq, er, es, et int32
	var eu, ax, ev, ew, ex, ey, y, bW, z, ez, bX, eA, bY, bZ, j, b0 int32
	var R, eB, eC, eD, b1, eE, eF, b2, eG, eH, b3, eI, eJ, b4, b5, ay int32
	var S, eK, eL, b6, eM, b7, eN, b8, b9, ca, az, T, eO, eP, eQ, h int32
	var A, cb, cc, cd, eR, eS, ce, aA, cf, eT, eU, cg, eV, aB, ch, ci int32
	var B, cj, ck, cl, cm, eW, cn, eX, eY, eZ, e0, co, e1, e2, C, aC int32
	var e3, d, cp, e4, cq, aD, e5, e6, e7, e8, e9, fa, cr, cs, ct, aE int32
	var U, fb, fc, fd, V, aF, cu, cv, cw, fe, ff, cx, fg, cy, fh, fi int32
	var fj, fk, fl, fm, fn, fo, fp, fq, cz, cA, fr, aG, aH, cB, fs, ft int32
	var fu, aI, aJ, cC, cD, aK, cE, fv, cF, cG, cH, fw int32
	var fx, fy, fz, aL, f, W, fA, fB, fC, fD, fE, aM float64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _ = dE, dM, dP, d0, d5, ed, eg, en, ev, ey, eB, eR, fm, fs
	g = 0
	dw = m.G0
	b = dw - 656
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = g
	D = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	e = base.I32_wrap_i64(D)
	if e != 7 {
		goto y
	}
	cI = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cJ
c:
	m.G0 = b + 656
	return
y:
	if e < 6 {
		goto z
	}
	if e != 72 {
		goto j
	}
	dx = 0
	dy = *(*int32)(unsafe.Add(a, _consts[1]))
	fx = *(*float64)(unsafe.Add(a, uint32(l1)))
	bH = *(*int32)(unsafe.Add(a, uint32(dy+base.I32_trunc_sat_f64_u(fx))+12))
	if bH == dx {
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_s(bH)
	goto c
z:
	du = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dv
	goto c
j:
	dz = 0
	bI = *(*int32)(unsafe.Add(a, _consts[56]))
	if bI == dz {
		goto A
	}
	dA = *(*int32)(unsafe.Add(a, _consts[1]))
	c = dA
	bJ = bI
B:
	ak = *(*int32)(unsafe.Add(a, _consts[57]))
	bK = *(*int32)(unsafe.Add(a, uint32(c+bJ)))
	if bK < 1 {
		K = ak
		goto k
	}
	if ak != 0 {
		K = ak
		goto k
	}
	Fn1189(m, b+640)
	a = m.M
	dT = *(*int32)(unsafe.Add(a, _consts[57]))
	K = dT
k:
	if K != 0 {
		goto C
	}
	dU = *(*int32)(unsafe.Add(a, _consts[56]))
	ao = dU
l:
	ap = *(*int32)(unsafe.Add(a, uint32(c+ao)+4))
	if bK < ap {
		goto m
	}
	aq = ap << 5
	if uint32(aq) < 8192 {
		goto D
	}
	d3 = m.G0
	o = d3 - 32
	m.G0 = o
	w = aq | 8
n:
	d4 = *(*int32)(unsafe.Add(a, _consts[24]))
	if d4 != 0 {
		goto E
	}
	Fn2005(m)
	a = m.M
	goto n
A:
	dB = 0
	dC = m.G0
	l = dC - 32
	m.G0 = l
	v = 16384
o:
	dD = *(*int32)(unsafe.Add(a, _consts[24]))
	if dD != 0 {
		goto F
	}
	Fn2005(m)
	a = m.M
	goto o
G:
	*(*int32)(unsafe.Add(a, _consts[56])) = J
	dQ = 0
	aj = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(J+aj))) = dQ
	dR = *(*int32)(unsafe.Add(a, _consts[56]))
	*(*int32)(unsafe.Add(a, uint32(aj+dR)+4)) = 1023
	dS = *(*int32)(unsafe.Add(a, _consts[56]))
	c = aj
	bJ = dS
	goto B
H:
	dM = 0
	dN = *(*int32)(unsafe.Add(a, _consts[58]))
	*(*int32)(unsafe.Add(a, uint32(l+16))) = dN
	*(*int32)(unsafe.Add(a, uint32(l))) = v
	cO = *(*int64)(unsafe.Add(a, _consts[59]))
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = int64(uint64(cO) >> 20)
	dO = *(*int32)(unsafe.Add(a, _consts[60]))
	dP = Fn1975(m, dO, 33561946, l)
	a = m.M
	Fn1128(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	m.G0 = l + 32
	goto G
I:
	*(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[20]))) = n + I
	dI = *(*int32)(unsafe.Add(a, _consts[22]))
	dJ = -2
	*(*uint8)(unsafe.Add(a, uint32(dI+int32(uint32(n)>>4)))) = uint8(dJ)
	if I == 0 {
		J = n
		goto f
	}
	dK = 0
	dL = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, dL+n, dK, I)
	J = n
	goto f
F:
	dE = 0
	cK = *(*int64)(unsafe.Add(a, _consts[61]))
	cL = *(*int64)(unsafe.Add(a, _consts[62]))
	aN = cK + cL
	X = int64(*(*uint32)(unsafe.Add(a, _consts[63])))
	cM = *(*int64)(unsafe.Add(a, _consts[64]))
	if cM < 51 {
		Z = X
		goto J
	}
	cN = *(*int64)(unsafe.Add(a, _consts[65]))
	aO = cN << 1
	aP = 134217728
	if aO < aP {
		goto K
	}
	Y = aP
L:
	if X < Y {
		goto M
	}
	aQ = X
N:
	Z = aQ
J:
	aR = 134217728
	aS = int64(*(*uint32)(unsafe.Add(a, _consts[58])))
	if uint64(aS) < uint64(aR) {
		goto O
	}
	E = 0
P:
	aT = 1048576
	if uint64(aT) < uint64(E) {
		goto Q
	}
	aU = aT
R:
	if uint64(E) < uint64(Z) {
		goto S
	}
	aV = Z
T:
	if aN < aV {
		goto U
	}
	*(*int64)(unsafe.Add(a, _consts[61])) = 0
	Fn2024(m, aN)
	a = m.M
U:
	if uint32(v) < 8193 {
		goto V
	}
	dF = Fn2025(m, v, dB)
	a = m.M
	J = dF
	goto f
K:
	Y = aO
	goto L
M:
	aQ = Y
	goto N
O:
	E = int64(uint64(aR-aS) >> 2)
	goto P
Q:
	aU = E
	goto R
S:
	aV = aU
	goto T
V:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(v+7)>>3))+uint32(_consts[66]))))
	dG = Fn2023(m, ah)
	a = m.M
	if dG == 0 {
		goto H
	}
	I = int32(*(*uint16)(unsafe.Add(a, uint32(ah<<1)+uint32(_consts[19]))))
	ai = ah * 12
	n = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[20])))
	dH = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[21])))
	if uint32(dH) <= uint32(n) {
		v = I
		goto o
	}
	goto I
C:
	bL = *(*int32)(unsafe.Add(a, _consts[56]))
	fy = *(*float64)(unsafe.Add(a, uint32(l1)))
	al = base.I32_trunc_sat_f64_u(fy)
	bM = 2147483647
	if uint32(al) < uint32(bM) {
		goto W
	}
	am = bM
X:
	bN = (int32(uint32(am)>>16) ^ am) * 2146121005
	dV = 0
	dW = *(*int32)(unsafe.Add(a, _consts[67]))
	bO = (int32(uint32(bN)>>15) ^ e ^ bN) & (dW + -1)
	bP = *(*int32)(unsafe.Add(a, uint32(c+K+bO<<2)))
	if bP == dV {
		ao = bL
		goto l
	}
	bQ = bO
	bR = bP
	L = bL
Y:
	an = c + L + bR<<4
	t = *(*int64)(unsafe.Add(a, uint32(an+-8)))
	if 18444492273895866367 < uint64(t) {
		goto Z
	}
	N = L
	aL = base.F64_reinterpret_i64(t)
p:
	if base.I32_trunc_sat_f64_u(aL) != al {
		goto q
	}
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(an+4))))
	if e != dY {
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	dZ = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_s(dZ)
	goto c
W:
	am = al
	goto X
aa:
	ao = N
	goto l
Z:
	if t&4398046511104 != 0 {
		bS = b + 640
		*(*int64)(unsafe.Add(a, uint32(bS)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(bS))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(t)), float64(2.251799813685248e+15))
		dX = *(*int32)(unsafe.Add(a, _consts[56]))
		fz = *(*float64)(unsafe.Add(a, uint32(b)+640))
		N = dX
		aL = fz
		goto p
	}
	N = L
	aL = base.F64_convert_i32_u(base.I32_wrap_i64(t))
	goto p
q:
	d0 = 0
	d1 = *(*int32)(unsafe.Add(a, _consts[57]))
	d2 = *(*int32)(unsafe.Add(a, _consts[67]))
	bT = (d2 + -1) & (bQ + 1)
	bU = *(*int32)(unsafe.Add(a, uint32(c+d1+bT<<2)))
	if bU != 0 {
		bQ = bT
		bR = bU
		L = N
		goto Y
	}
	goto aa
m:
	f = *(*float64)(unsafe.Add(a, uint32(l1)))
	b8 = 7
	b9 = int32(*(*uint8)(unsafe.Add(a, _consts[68])))
	ca = int32(*(*uint16)(unsafe.Add(a, uint32(b9<<1)+uint32(_consts[19]))))
	az = b9 * 12
	T = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[20])))
	eO = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[21])))
	if uint32(eO) <= uint32(T) {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[20]))) = T + ca
	eP = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*uint8)(unsafe.Add(a, uint32(eP+int32(uint32(T)>>4)))) = uint8(b8)
	h = T
ac:
	A = c + h
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(A))) = 281474976972800
	cb = h + 16
	cc = 2147483647
	if uint32(cb) < uint32(cc) {
		goto ad
	}
	cd = cc
ae:
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = cd
	eR = 0
	eS = *(*int32)(unsafe.Add(a, _consts[56]))
	ce = c + eS
	aA = *(*int32)(unsafe.Add(a, uint32(ce)))
	cf = aA + 1
	*(*int32)(unsafe.Add(a, uint32(ce))) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = 7
	W = base.F64_convert_i32_u(h)
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = W
	eT = *(*int32)(unsafe.Add(a, _consts[56]))
	be = D + -1
	if 3 < uint64(be) {
		goto g
	}
	switch base.I32_wrap_i64(be) {
	default:
	case 1, 2:
		goto g
	case 3:
		goto af
	}
	bf = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(bf) {
		goto ag
	}
	bg = bf
ah:
	ag = bg
r:
	B = c + eT + aA<<4 + 8
	*(*int64)(unsafe.Add(a, uint32(B))) = ag
	if -1 < h {
		cl = h
		goto ai
	}
	if base.F64_lt(W, float64(0)) != 0 {
		goto aj
	}
	cj = 2147483647
ak:
	if base.F64_ne(W, W) != 0 {
		goto al
	}
	ck = cj
am:
	cl = ck
ai:
	*(*uint8)(unsafe.Add(a, uint32(B)+12)) = uint8(D)
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = cl
	cm = int32(uint32(e)>>3) & 28
	eW = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[69]))) = int32(int64(eW) | int64(int32(1)<<(uint(e)%32)))
	if e != 6 {
		goto an
	}
	cn = c + base.I32_trunc_sat_f64_u(f)
	eX = *(*int32)(unsafe.Add(a, uint32(cn)))
	eY = int32(*(*uint16)(unsafe.Add(a, uint32(eX<<1)+uint32(_consts[70]))))
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = base.F64_convert_i32_u(eY)
	bi = 1
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bi
	bj = 4644055640749113344
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bj
	bk = 195
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bk
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = c0
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bi
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = c1
	Fn955(m, b+640, b+240, b+224, b+208, 2)
	a = m.M
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(cn)))
	co = 2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0<<(uint(co)%32))+uint32(_consts[71])))
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = base.F64_convert_i32_u(e1)
	H = 195
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = H
	bl = 4644337115725824000
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = H
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = c3
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = H
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = c4
	Fn955(m, b+640, b+192, b+176, b+160, co)
	a = m.M
	e2 = m.ExcPending
	if e2 != 0 {
		goto a
	}
	c5 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = c6
	C = b + 640
	aC = b + 144
	e3 = m.G0
	d = e3 - 48
	m.G0 = d
	cp = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	if cp == 6 {
		goto ao
	}
	if cp != 33 {
		goto ap
	}
	e4 = 0
	cq = *(*int32)(unsafe.Add(a, _consts[1]))
	fA = *(*float64)(unsafe.Add(a, uint32(aC)))
	aD = cq + base.I32_trunc_sat_f64_u(fA)
	e5 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if e5 == e4 {
		goto aq
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	if e6 != 0 {
		goto ar
	}
aq:
	bm = 0
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = bm
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = bm
d:
	bo = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = bp
	*(*int64)(unsafe.Add(a, uint32(d))) = bp
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = bo
	Fn1040(m, C, d)
	a = m.M
s:
	m.G0 = d + 48
	fC = *(*float64)(unsafe.Add(a, uint32(b)+640))
	if base.F64_eq(fC, float64(0)) != 0 {
		goto b
	}
	cr = int32(*(*uint8)(unsafe.Add(a, _consts[18])))
	cs = 7
	ct = int32(*(*uint16)(unsafe.Add(a, uint32(cr<<1)+uint32(_consts[19]))))
	aE = cr * 12
	U = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[20])))
	fb = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[21])))
	if uint32(fb) <= uint32(U) {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[20]))) = U + ct
	fc = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*uint8)(unsafe.Add(a, uint32(fc+int32(uint32(U)>>4)))) = uint8(cs)
	V = U
at:
	aF = c + V
	*(*int32)(unsafe.Add(a, uint32(aF)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(aF))) = 281474976776192
	cu = V + 16
	cv = 2147483647
	if uint32(cu) < uint32(cv) {
		goto au
	}
	cw = cv
av:
	*(*int32)(unsafe.Add(a, uint32(aF)+12)) = cw
	bq = 4644477853214179328
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bq
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = base.F64_convert_i32_u(V)
	br = 7
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = br
	bs = 195
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = br
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = c8
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bq
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c9
	Fn955(m, b+640, b+128, b+112, b+96, 8)
	a = m.M
	fe = m.ExcPending
	if fe != 0 {
		goto a
	}
	bt = 4625196817309499392
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bt
	bu = 195
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bu
	da = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dd
	Fn955(m, b+640, b+80, b+64, b+48, 10)
	a = m.M
	ff = m.ExcPending
	if ff != 0 {
		goto a
	}
b:
	fm = base.B2i32(e == 36)
	if e == 36 {
		goto aw
	}
	if e&2147483519 != 67 {
		goto ax
	}
aw:
	fn = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(f))))
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = base.F64_convert_i32_s(fn)
	bE = 4644055640749113344
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bE
	bF = 195
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bF
	bG = 1
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bG
	dp = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dq
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bG
	dr = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b))) = dr
	Fn955(m, b+640, b+32, b+16, b, 0)
	a = m.M
	fo = m.ExcPending
	if fo != 0 {
		goto a
	}
	if e == 36 {
		goto t
	}
	fp = int32(*(*uint8)(unsafe.Add(a, uint32(A)+4)))
	fq = fp | 1
	*(*uint8)(unsafe.Add(a, uint32(A)+4)) = uint8(fq)
ax:
	if e != 72 {
		goto t
	}
	cz = 2147483647
	if uint32(h) < uint32(cz) {
		goto ay
	}
	cA = cz
az:
	*(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(f))+12)) = cA
t:
	fr = 0
	aG = *(*int32)(unsafe.Add(a, _consts[57]))
	if aG == fr {
		goto aA
	}
	aH = *(*int32)(unsafe.Add(a, _consts[67]))
	if aA<<2+8 <= aH*3 {
		goto aB
	}
aA:
	Fn1189(m, b+640)
	a = m.M
aC:
	ds = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dt
	goto c
e:
	bW = 2147483647
	if uint32(y) < uint32(bW) {
		goto aD
	}
	z = bW
aE:
	ez = 0
	bX = *(*int32)(unsafe.Add(a, _consts[56]))
	eA = *(*int32)(unsafe.Add(a, uint32(c+bX)))
	bY = eA << 4
	if bY < ez {
		b7 = bX
		goto aF
	}
	bZ = int32(uint32(bY) >> 2)
	if uint32(bZ|1) < 3 {
		ay = 0
		goto aG
	}
	j = 0
	b0 = bZ
aH:
	R = c + z + j
	eB = 0
	eC = *(*int32)(unsafe.Add(a, _consts[56]))
	eD = *(*int32)(unsafe.Add(a, uint32(c+(j+eC))))
	*(*int32)(unsafe.Add(a, uint32(R))) = eD
	b1 = 4
	eE = *(*int32)(unsafe.Add(a, _consts[56]))
	eF = *(*int32)(unsafe.Add(a, uint32(c+(j+eE)+b1)))
	*(*int32)(unsafe.Add(a, uint32(R+b1))) = eF
	b2 = 8
	eG = *(*int32)(unsafe.Add(a, _consts[56]))
	eH = *(*int32)(unsafe.Add(a, uint32(c+(j+eG)+b2)))
	*(*int32)(unsafe.Add(a, uint32(R+b2))) = eH
	b3 = 12
	eI = *(*int32)(unsafe.Add(a, _consts[56]))
	eJ = *(*int32)(unsafe.Add(a, uint32(c+(j+eI)+b3)))
	*(*int32)(unsafe.Add(a, uint32(R+b3))) = eJ
	b4 = j + 16
	b5 = b0 + -4
	if b5 != 0 {
		j = b4
		b0 = b5
		goto aH
	}
	ay = b4
aG:
	S = 0
aI:
	eK = *(*int32)(unsafe.Add(a, _consts[56]))
	eL = *(*int32)(unsafe.Add(a, uint32(c+ay+(S+eK))))
	*(*int32)(unsafe.Add(a, uint32(c+(ay+z)+S))) = eL
	b6 = S + 4
	if b6 != 8 {
		S = b6
		goto aI
	}
	eM = *(*int32)(unsafe.Add(a, _consts[56]))
	b7 = eM
aF:
	eN = 0
	*(*int32)(unsafe.Add(a, uint32(c+b7))) = eN
	*(*int32)(unsafe.Add(a, _consts[56])) = z
	*(*int32)(unsafe.Add(a, uint32(c+z)+4)) = ap << 1
	goto m
D:
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aq)>>3))+uint32(_consts[72]))))
	P = int32(*(*uint16)(unsafe.Add(a, uint32(bV<<1)+uint32(_consts[19]))))
	au = bV * 12
	q = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[20])))
	eh = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[21])))
	if uint32(eh) <= uint32(q) {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[20]))) = q + P
	ei = 0
	ej = *(*int32)(unsafe.Add(a, _consts[22]))
	ek = 254
	*(*uint8)(unsafe.Add(a, uint32(ej+int32(uint32(q)>>4)))) = uint8(ek)
	if P == ei {
		y = q
		goto e
	}
	base.MemoryFill(m, c+q, int32(0), P)
	y = q
	goto e
aK:
	y = at
	goto e
aL:
	ed = 0
	ee = *(*int32)(unsafe.Add(a, _consts[58]))
	*(*int32)(unsafe.Add(a, uint32(o+16))) = ee
	*(*int32)(unsafe.Add(a, uint32(o))) = w
	cT = *(*int64)(unsafe.Add(a, _consts[59]))
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = int64(uint64(cT) >> 20)
	ef = *(*int32)(unsafe.Add(a, _consts[60]))
	eg = Fn1975(m, ef, 33561946, o)
	a = m.M
	Fn1128(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	m.G0 = o + 32
	goto aK
aM:
	*(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[20]))) = p + O
	d9 = *(*int32)(unsafe.Add(a, _consts[22]))
	ea = -2
	*(*uint8)(unsafe.Add(a, uint32(d9+int32(uint32(p)>>4)))) = uint8(ea)
	if O == 0 {
		at = p
		goto h
	}
	eb = 0
	ec = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, ec+p, eb, O)
	at = p
	goto h
E:
	d5 = 0
	cP = *(*int64)(unsafe.Add(a, _consts[61]))
	cQ = *(*int64)(unsafe.Add(a, _consts[62]))
	aW = cP + cQ
	aa = int64(*(*uint32)(unsafe.Add(a, _consts[63])))
	cR = *(*int64)(unsafe.Add(a, _consts[64]))
	if cR < 51 {
		ac = aa
		goto aN
	}
	cS = *(*int64)(unsafe.Add(a, _consts[65]))
	aX = cS << 1
	aY = 134217728
	if aX < aY {
		goto aO
	}
	ab = aY
aP:
	if aa < ab {
		goto aQ
	}
	aZ = aa
aR:
	ac = aZ
aN:
	a0 = 134217728
	a1 = int64(*(*uint32)(unsafe.Add(a, _consts[58])))
	if uint64(a1) < uint64(a0) {
		goto aS
	}
	F = 0
aT:
	a2 = 1048576
	if uint64(a2) < uint64(F) {
		goto aU
	}
	a3 = a2
aV:
	if uint64(F) < uint64(ac) {
		goto aW
	}
	a4 = ac
aX:
	if aW < a4 {
		goto aY
	}
	*(*int64)(unsafe.Add(a, _consts[61])) = 0
	Fn2024(m, aW)
	a = m.M
aY:
	if uint32(w) < 8193 {
		goto aZ
	}
	d6 = Fn2025(m, w, 0)
	a = m.M
	at = d6
	goto h
aO:
	ab = aX
	goto aP
aQ:
	aZ = ab
	goto aR
aS:
	F = int64(uint64(a0-a1) >> 2)
	goto aT
aU:
	a3 = F
	goto aV
aW:
	a4 = a3
	goto aX
aZ:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(w+7)>>3))+uint32(_consts[66]))))
	d7 = Fn2023(m, ar)
	a = m.M
	if d7 == 0 {
		goto aL
	}
	O = int32(*(*uint16)(unsafe.Add(a, uint32(ar<<1)+uint32(_consts[19]))))
	as = ar * 12
	p = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[20])))
	d8 = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[21])))
	if uint32(d8) <= uint32(p) {
		w = O
		goto n
	}
	goto aM
aJ:
	el = m.G0
	r = el - 32
	m.G0 = r
	x = P
u:
	em = *(*int32)(unsafe.Add(a, _consts[24]))
	if em != 0 {
		goto a0
	}
	Fn2005(m)
	a = m.M
	goto u
a1:
	y = ax
	goto e
a2:
	ev = 0
	ew = *(*int32)(unsafe.Add(a, _consts[58]))
	*(*int32)(unsafe.Add(a, uint32(r+16))) = ew
	*(*int32)(unsafe.Add(a, uint32(r))) = x
	cY = *(*int64)(unsafe.Add(a, _consts[59]))
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = int64(uint64(cY) >> 20)
	ex = *(*int32)(unsafe.Add(a, _consts[60]))
	ey = Fn1975(m, ex, 33561946, r)
	a = m.M
	Fn1128(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	m.G0 = r + 32
	goto a1
a3:
	*(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[20]))) = s + Q
	er = *(*int32)(unsafe.Add(a, _consts[22]))
	es = -2
	*(*uint8)(unsafe.Add(a, uint32(er+int32(uint32(s)>>4)))) = uint8(es)
	if Q == 0 {
		ax = s
		goto i
	}
	et = 0
	eu = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, eu+s, et, Q)
	ax = s
	goto i
a0:
	en = 0
	cU = *(*int64)(unsafe.Add(a, _consts[61]))
	cV = *(*int64)(unsafe.Add(a, _consts[62]))
	a5 = cU + cV
	ad = int64(*(*uint32)(unsafe.Add(a, _consts[63])))
	cW = *(*int64)(unsafe.Add(a, _consts[64]))
	if cW < 51 {
		af = ad
		goto a4
	}
	cX = *(*int64)(unsafe.Add(a, _consts[65]))
	a6 = cX << 1
	a7 = 134217728
	if a6 < a7 {
		goto a5
	}
	ae = a7
a6:
	if ad < ae {
		goto a7
	}
	a8 = ad
a8:
	af = a8
a4:
	a9 = 134217728
	ba = int64(*(*uint32)(unsafe.Add(a, _consts[58])))
	if uint64(ba) < uint64(a9) {
		goto a9
	}
	G = 0
ba:
	bb = 1048576
	if uint64(bb) < uint64(G) {
		goto bb
	}
	bc = bb
bc:
	if uint64(G) < uint64(af) {
		goto bd
	}
	bd = af
be:
	if a5 < bd {
		goto bf
	}
	*(*int64)(unsafe.Add(a, _consts[61])) = 0
	Fn2024(m, a5)
	a = m.M
bf:
	if uint32(x) < 8193 {
		goto bg
	}
	eo = Fn2025(m, x, 0)
	a = m.M
	ax = eo
	goto i
a5:
	ae = a6
	goto a6
a7:
	a8 = ae
	goto a8
a9:
	G = int64(uint64(a9-ba) >> 2)
	goto ba
bb:
	bc = G
	goto bc
bd:
	bd = bc
	goto be
bg:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(x+7)>>3))+uint32(_consts[66]))))
	ep = Fn2023(m, av)
	a = m.M
	if ep == 0 {
		goto a2
	}
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(av<<1)+uint32(_consts[19]))))
	aw = av * 12
	s = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[20])))
	eq = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[21])))
	if uint32(eq) <= uint32(s) {
		x = Q
		goto u
	}
	goto a3
aD:
	z = y
	goto aE
ab:
	eQ = Fn2003(m, ca, b8)
	a = m.M
	h = eQ
	goto ac
ad:
	cd = cb
	goto ae
g:
	ag = D<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto r
af:
	if base.F64_ge(f, float64(0)) == 0 {
		goto bh
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto g
	}
bh:
	if base.F64_ge(f, float64(2.251799813685248e+15)) == 0 {
		goto v
	}
	if base.F64_lt(f, float64(2.251804108652544e+15)) == 0 {
		goto v
	}
	ci = base.I32_trunc_sat_f64_u(base.F64_add(f, float64(-2.251799813685248e+15)))
bi:
	ag = base.I64_extend_i32_u(ci) | -2212217395085312
	goto r
ag:
	bg = 9221120237041090560
	goto ah
v:
	eU = 0
	cg = Fn1981(m, eU, 4)
	a = m.M
	eV = *(*int32)(unsafe.Add(a, _consts[1]))
	aB = cg + eV
	bh = base.I64_trunc_sat_f64_u(base.F64_abs(f))
	*(*int64)(unsafe.Add(a, uint32(aB)+8)) = bh
	*(*int32)(unsafe.Add(a, uint32(aB))) = base.F64_lt(f, float64(0))
	if uint64(bh) < 4294967296 {
		goto bj
	}
	ch = 2
bk:
	*(*int32)(unsafe.Add(a, uint32(aB)+4)) = ch
	ci = cg
	goto bi
bj:
	ch = 1
	goto bk
aj:
	cj = -2147483648
	goto ak
al:
	ck = 0
	goto am
an:
	if 8 < uint32(e+-40) {
		goto bl
	}
	k = *(*int64)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(f))))
	if 18444492273895866367 < uint64(k) {
		goto bm
	}
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = k
w:
	bv = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bv
	de = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = de
	if base.I32_wrap_i64(bv) != 0 {
		goto bn
	}
	fD = *(*float64)(unsafe.Add(a, uint32(b)+576))
	if base.I32_trunc_sat_f64_u(fD) == 0 {
		goto b
	}
bn:
	bw = 195
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bw
	bx = 4644759328190889984
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bx
	df = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = dg
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bw
	dh = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = di
	Fn955(m, b+640, b+288, b+272, b+256, 10)
	a = m.M
	fg = m.ExcPending
	if fg == 0 {
		goto b
	}
a:
	return
ao:
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = 2
	e8 = *(*int32)(unsafe.Add(a, _consts[1]))
	fB = *(*float64)(unsafe.Add(a, uint32(aC)))
	e9 = *(*int32)(unsafe.Add(a, uint32(e8+base.I32_trunc_sat_f64_u(fB))))
	fa = int32(*(*uint8)(unsafe.Add(a, uint32(e9)+uint32(_consts[73]))))
	*(*float64)(unsafe.Add(a, uint32(C))) = base.F64_convert_i32_u(int32(uint32(fa)>>4) & 1)
	goto s
ap:
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(C))) = 0
	goto s
ar:
	e7 = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	i = *(*int64)(unsafe.Add(a, uint32(cq+e7)))
	if i == 0 {
		bn = 0
		*(*int64)(unsafe.Add(a, uint32(d)+40)) = bn
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = bn
		goto d
	}
	if !(18444492273895866367 < uint64(i)) {
		*(*int64)(unsafe.Add(a, uint32(d)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = i
		goto d
	}
	if i&4398046511104 != 0 {
		Fn1982(m, d+32, i)
		a = m.M
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = int64(uint64(i)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto d
as:
	fd = Fn2003(m, ct, cs)
	a = m.M
	V = fd
	goto at
au:
	cw = cu
	goto av
bl:
	if e != 9 {
		goto bo
	}
	cy = c + base.I32_trunc_sat_f64_u(f)
	fh = *(*int32)(unsafe.Add(a, uint32(cy)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = base.F64_convert_i32_s(fh)
	by = 4643774165772402688
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = by
	bz = 195
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bz
	bA = 1
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bA
	dj = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = dk
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bA
	dl = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = dl
	Fn955(m, b+640, b+336, b+320, b+304, 8)
	a = m.M
	fi = m.ExcPending
	if fi != 0 {
		goto a
	}
	fj = 1
	*(*uint8)(unsafe.Add(a, uint32(cy)+20)) = uint8(fj)
	goto b
bm:
	if k&4398046511104 != 0 {
		cx = b + 640
		*(*int64)(unsafe.Add(a, uint32(cx)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(cx))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
		goto w
	}
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = int64(uint64(k)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	goto w
bo:
	if e != 72 {
		goto b
	}
	fk = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(f))))
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = base.F64_convert_i32_s(fk)
	bB = 4644055640749113344
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bB
	bC = 195
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bC
	bD = 1
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bD
	dm = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = dn
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bD
	do = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = do
	Fn955(m, b+640, b+384, b+368, b+352, 8)
	a = m.M
	fl = m.ExcPending
	if fl != 0 {
		goto a
	}
	goto b
ay:
	cA = h
	goto az
aB:
	u = *(*int64)(unsafe.Add(a, uint32(B)))
	if 18444492273895866367 < uint64(u) {
		goto bp
	}
	aI = aG
	aJ = aH
	aM = base.F64_reinterpret_i64(u)
x:
	cC = base.I32_trunc_sat_f64_u(aM)
	cD = 2147483647
	if uint32(cC) < uint32(cD) {
		goto bq
	}
	aK = cD
br:
	cE = (int32(uint32(aK)>>16) ^ aK) * 2146121005
	fv = int32(*(*uint8)(unsafe.Add(a, uint32(B)+12)))
	cF = int32(uint32(cE)>>15) ^ fv ^ cE
bs:
	cG = cF & (aJ + -1)
	cH = c + aI + cG<<2
	fw = *(*int32)(unsafe.Add(a, uint32(cH)))
	if fw != 0 {
		cF = cG + 1
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(cH))) = cf
	goto aC
bp:
	if u&4398046511104 != 0 {
		cB = b + 640
		*(*int64)(unsafe.Add(a, uint32(cB)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(cB))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(u)), float64(2.251799813685248e+15))
		fs = 0
		ft = *(*int32)(unsafe.Add(a, _consts[57]))
		fu = *(*int32)(unsafe.Add(a, _consts[67]))
		fE = *(*float64)(unsafe.Add(a, uint32(b)+640))
		aI = ft
		aJ = fu
		aM = fE
		goto x
	}
	aI = aG
	aJ = aH
	aM = base.F64_convert_i32_u(base.I32_wrap_i64(u))
	goto x
bq:
	aK = cC
	goto br
}
func Fn768(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, an, U, f, bo, bp, bq, br, bs, ao, bt, bu, bv, ap, aq, bw int64
	var bx, ar, by, bz, as, at, bA, bB, bC, bD, bE, n, bF, bG, bH, bI int64
	var au, bJ, bK, bL, z, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW int64
	var bX, bY, bZ, b0, av, b1, b2, b3, b4, aw, b5, b6, b7, b8, b9, ca int64
	var cb, cc, cd, ce, o, ax, cf, cg, ch, ay, ci, cj, ck, A, cl, az int64
	var cm, cn, co, cp, cq, cr, cs, ct, cu, cv, cw, cx, cy, cz, cA, aA int64
	var cB, cC, aB, cD, cE, cF, cG, cH, cI, cJ, cK, cL, aC int64
	var cM, b, cN, V, cO, aD, cP, cQ, cR, aE, aF, cS, aG, B, cT, C int32
	var D, aH, t, aI, aJ, u, W, cU, X, Y, cV, aK, aL, cW, cX, cY int32
	var aM, g, aN, cZ, aO, p, Z, c0, c1, c2, aP, c3, aQ, E, aR, aS int32
	var aT, c4, aU, F, c5, G, H, aV, v, aW, aX, w, aa, c6, ab, ac int32
	var c7, aY, aZ, c8, c9, da, ad, a0, a1, db, a2, I, dc, J, K, a3 int32
	var x, a4, a5, y, ae, dd, af, ag, de, a6, a7, df, dg, a8, a9, ah int32
	var L, dh, di, dj, ai, ba, dk, dl, dm, dn, bb, do, aj, q, h, dp int32
	var dq, dr, bc, r, ds, dt, du, bd, dv, dw, dx, dy, dz, dA, dB, be int32
	var ak int32
	var dC, bf, N, dD, O, i, bg, dE, s, al, bh, bi, P, bj, bk, e float64
	var c, dF, dG, bl, dH, Q, dI, R, j, am, dJ, S, dK, T, k, bm float64
	var dL, l, dM, dN, bn float64
	d = 0
	cM = m.G0
	b = cM - 864
	m.G0 = b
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
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = d
	cN = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cN != 0 {
		goto L
	}
	an = 0
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = an
	*(*int64)(unsafe.Add(a, uint32(l3))) = an
L:
	U = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if U == 0 {
		goto p
	}
	if U != 7 {
		goto M
	}
	dC = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(dC) == 0 {
		goto p
	}
M:
	V = base.I32_wrap_i64(U)
	if uint32(V+-1) < 2 {
		goto q
	}
	if V == 195 {
		goto q
	}
	if V != 67 {
		goto N
	}
q:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = f
	bo = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bp
	Fn1133(m, b+800, b+592, b+576, b+560)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
O:
	bs = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = bs
	ao = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = ao
	bf = *(*float64)(unsafe.Add(a, uint32(b)+784))
	aD = base.I32_wrap_i64(ao)
	if aD != 72 {
		goto P
	}
	cP = *(*int32)(unsafe.Add(a, _consts[1]))
	cQ = *(*int32)(unsafe.Add(a, uint32(cP+base.I32_trunc_sat_f64_u(bf))))
	e = base.F64_convert_i32_u(cQ)
b:
	cY = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if cY != 6 {
		goto Q
	}
	as = int64(*(*uint32)(unsafe.Add(a, uint32(b)+792)))
	if as == 72 {
		goto R
	}
	if base.F64_gt(e, float64(0)) == 0 {
		goto g
	}
	aM = int32(*(*uint8)(unsafe.Add(a, _consts[72])))
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	aN = base.I32_wrap_i64(as)
	c = float64(0)
S:
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = c
	at = 1
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = at
	bA = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = at
	bC = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bC
	Fn707(m, b+832, b+480, b+464)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	dF = *(*float64)(unsafe.Add(a, uint32(b)+832))
	if base.F64_eq(dF, float64(0)) != 0 {
		goto T
	}
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = c
	bD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bE
	switch aN + -67 {
	case 0:
		goto r
	case 1, 2, 3, 4, 6, 7, 8, 9, 10, 11, 12, 13:
		goto U
	case 5:
		goto V
	case 14:
		goto W
	default:
	}
	if aN == 195 {
		goto r
	}
U:
	bN = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bQ
	Fn656(m, b+688, b+352, b+336)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
h:
	aw = 1
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = aw
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = c
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	b8 = *(*int64)(unsafe.Add(a, uint32(l3)))
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cb
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = b8
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = b7
	cc = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cd
	Fn1939(m, b+736, b+320, b+304, b+288, b+272, b+256)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
T:
	bm = base.F64_add(c, float64(1))
	if base.F64_lt(bm, e) != 0 {
		c = bm
		goto S
	}
g:
	aC = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aC
	*(*int64)(unsafe.Add(a, uint32(l0))) = aC
	m.G0 = b + 864
	return
R:
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = 72
	dL = *(*float64)(unsafe.Add(a, uint32(b)+784))
	bb = base.I32_trunc_sat_f64_u(dL)
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = base.F64_convert_i32_u(bb)
	if base.F64_gt(e, float64(0)) == 0 {
		goto g
	}
	do = 0
	aj = *(*int32)(unsafe.Add(a, _consts[1]))
	q = aj + bb
	h = do
	l = float64(0)
X:
	dp = *(*int32)(unsafe.Add(a, uint32(q)))
	if uint32(dp) <= uint32(h) {
		goto i
	}
	dq = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if uint32(dq) <= uint32(h) {
		goto i
	}
	dr = *(*int32)(unsafe.Add(a, uint32(q)+4))
	ce = *(*int64)(unsafe.Add(a, uint32(aj+dr+h<<3)))
	if ce == 0 {
		goto i
	}
	if -1 < h {
		r = h
		goto Y
	}
	if base.F64_gt(l, float64(0)) != 0 {
		goto Z
	}
	bc = 0
aa:
	r = bc
Y:
	if 2147483646 < uint32(r) {
		goto s
	}
	if base.F64_ne(l, base.F64_convert_i32_u(r)) != 0 {
		goto s
	}
	ds = *(*int32)(unsafe.Add(a, uint32(q)))
	if uint32(ds) <= uint32(r) {
		goto j
	}
	dt = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if uint32(dt) <= uint32(r) {
		goto j
	}
	du = *(*int32)(unsafe.Add(a, uint32(q)+4))
	o = *(*int64)(unsafe.Add(a, uint32(aj+du+r<<3)))
	if o == 0 {
		goto j
	}
	if 18444492273895866367 < uint64(o) {
		goto ab
	}
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = o
k:
	cB = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = cC
ac:
	aB = 1
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = aB
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = l
	cD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cJ
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aB
	cK = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cL
	Fn1939(m, b+752, b+208, b+192, b+176, b+160, b+144)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
t:
	be = h + 1
	if be < h {
		goto ad
	}
	ak = be
ae:
	bn = base.F64_convert_i32_s(ak)
	if base.F64_gt(e, bn) != 0 {
		h = ak
		l = bn
		goto X
	}
	goto g
p:
	Fn2001(m, 42, 5024)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
N:
	bq = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = br
	goto O
a:
	return
P:
	if 11 < uint32(aD+-80) {
		goto af
	}
	cR = *(*int32)(unsafe.Add(a, _consts[1]))
	aE = *(*int32)(unsafe.Add(a, uint32(cR+base.I32_trunc_sat_f64_u(bf))))
	if aE != -1 {
		aL = aE
		goto ag
	}
	bt = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bu
	aF = b + 496
	N = float64(0)
	cS = 0
	aG = *(*int32)(unsafe.Add(a, _consts[1]))
	dD = *(*float64)(unsafe.Add(a, uint32(aF)))
	B = aG + base.I32_trunc_sat_f64_u(dD)
	cT = *(*int32)(unsafe.Add(a, uint32(B)+4))
	C = *(*int32)(unsafe.Add(a, uint32(B)+8))
	D = *(*int32)(unsafe.Add(a, uint32(aG+(cT-C)+-4)))
	if D < cS {
		i = N
		goto c
	}
	aH = *(*int32)(unsafe.Add(a, uint32(B)))
	if -1 < aH {
		Y = aH
		goto u
	}
	bv = *(*int64)(unsafe.Add(a, uint32(aF)+8))
	t = base.I32_wrap_i64(bv)
	if 83 <= t {
		goto ah
	}
	u = 1
l:
	W = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if -1 < W {
		goto ai
	}
	if D < C {
		i = N
		goto c
	}
	O = base.F64_floor(base.F64_div(base.F64_convert_i32_s(D-C), base.F64_convert_i32_u(u)))
	if base.F64_gt(O, float64(-2.147483649e+09)) == 0 {
		goto v
	}
	if base.F64_lt(O, float64(2.147483648e+09)) == 0 {
		goto v
	}
	X = base.I32_trunc_sat_f64_s(O)
aj:
	if X < 0 {
		i = N
		goto c
	}
	Y = X
u:
	i = base.F64_convert_i32_u(Y)
c:
	if base.F64_gt(i, float64(-2.147483649e+09)) == 0 {
		goto w
	}
	if base.F64_lt(i, float64(2.147483648e+09)) == 0 {
		goto w
	}
	aK = base.I32_trunc_sat_f64_s(i)
ak:
	aL = aK
ag:
	e = base.F64_convert_i32_s(aL)
	goto b
af:
	ap = 4644055640749113344
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = ap
	aq = 195
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = aq
	bw = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aq
	Fn656(m, b+832, b+544, b+528)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	bg = *(*float64)(unsafe.Add(a, uint32(b)+832))
	ar = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = ar
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = bg
	if base.I32_wrap_i64(ar) == 1 {
		s = bg
		goto al
	}
	by = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bz
	Fn749(m, b+832, b+512)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	dE = *(*float64)(unsafe.Add(a, uint32(b)+832))
	s = dE
al:
	al = float64(0)
	if base.F64_gt(s, al)|base.F64_lt(s, al) != 1 {
		e = al
		goto b
	}
	if base.F64_eq(base.F64_abs(s), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		P = s
		goto am
	}
	bh = float64(0)
	bi = base.F64_trunc(s)
	if base.F64_eq(bi, bh) != 0 {
		e = bh
		goto b
	}
	P = bi
am:
	bj = float64(0)
	if base.F64_le(P, bj) != 0 {
		e = bj
		goto b
	}
	bk = float64(9.007199254740991e+15)
	if base.F64_gt(P, bk) != 0 {
		e = bk
		goto b
	}
	e = P
	goto b
ah:
	if !(85 <= uint32(t)) {
		u = 2
		goto l
	}
	if !(87 <= uint32(t)) {
		u = 4
		goto l
	}
	if t == 90 {
		goto an
	}
	aI = 8
ao:
	if t == 89 {
		goto ap
	}
	aJ = aI
aq:
	u = aJ
	goto l
an:
	aI = 4
	goto ao
ap:
	aJ = 2
	goto aq
v:
	cU = Fn1990(m, O)
	a = m.M
	X = cU
	goto aj
ai:
	if W*u+C <= D {
		Y = W
		goto u
	}
	i = N
	goto c
w:
	cV = Fn1990(m, i)
	a = m.M
	aK = cV
	goto ak
Q:
	Fn2001(m, 42, 38464)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = b4
	goto h
d:
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = b2
	goto x
m:
	av = 0
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = av
	goto d
r:
	bR = int64(*(*uint32)(unsafe.Add(a, uint32(b)+792)))
	dJ = *(*float64)(unsafe.Add(a, uint32(b)+784))
	ad = base.I32_trunc_sat_f64_u(dJ)
	a0 = *(*int32)(unsafe.Add(a, uint32(g+ad)))
	if a0 != -1 {
		a7 = a0
		goto ar
	}
	bS = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bT
	a1 = b + 432
	S = float64(0)
	db = 0
	a2 = *(*int32)(unsafe.Add(a, _consts[1]))
	dK = *(*float64)(unsafe.Add(a, uint32(a1)))
	I = a2 + base.I32_trunc_sat_f64_u(dK)
	dc = *(*int32)(unsafe.Add(a, uint32(I)+4))
	J = *(*int32)(unsafe.Add(a, uint32(I)+8))
	K = *(*int32)(unsafe.Add(a, uint32(a2+(dc-J)+-4)))
	if K < db {
		k = S
		goto e
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(I)))
	if -1 < a3 {
		ag = a3
		goto y
	}
	bU = *(*int64)(unsafe.Add(a, uint32(a1)+8))
	x = base.I32_wrap_i64(bU)
	if 83 <= x {
		goto as
	}
	y = 1
n:
	ae = *(*int32)(unsafe.Add(a, uint32(I)+12))
	if -1 < ae {
		goto at
	}
	if K < J {
		k = S
		goto e
	}
	T = base.F64_floor(base.F64_div(base.F64_convert_i32_s(K-J), base.F64_convert_i32_u(y)))
	if base.F64_gt(T, float64(-2.147483649e+09)) == 0 {
		goto z
	}
	if base.F64_lt(T, float64(2.147483648e+09)) == 0 {
		goto z
	}
	af = base.I32_trunc_sat_f64_s(T)
au:
	if af < 0 {
		k = S
		goto e
	}
	ag = af
y:
	k = base.F64_convert_i32_u(ag)
e:
	if base.F64_gt(k, float64(-2.147483649e+09)) == 0 {
		goto A
	}
	if base.F64_lt(k, float64(2.147483648e+09)) == 0 {
		goto A
	}
	a6 = base.I32_trunc_sat_f64_s(k)
av:
	a7 = a6
ar:
	if base.F64_lt(c, float64(0)) != 0 {
		goto B
	}
	if base.F64_ge(c, base.F64_convert_i32_s(a7)) != 0 {
		goto B
	}
	if base.F64_eq(base.F64_trunc(c), c) != 0 {
		goto aw
	}
B:
	bV = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bY
	Fn656(m, b+832, b+416, b+400)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
C:
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = b0
	goto h
W:
	if base.F64_gt(c, float64(-1)) == 0 {
		goto D
	}
	if base.F64_lt(c, float64(4.294967296e+09)) == 0 {
		goto D
	}
	E = base.I32_trunc_sat_f64_u(c)
ax:
	au = 0
	bl = float64(0)
	if base.F64_ne(c, base.F64_convert_i32_u(E)) != 0 {
		z = au
		am = bl
		goto E
	}
	dH = *(*float64)(unsafe.Add(a, uint32(b)+784))
	aR = g + base.I32_trunc_sat_f64_u(dH)
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	if aS != -1 {
		aZ = aS
		goto ay
	}
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bK
	aT = b + 448
	Q = float64(0)
	c4 = 0
	aU = *(*int32)(unsafe.Add(a, _consts[1]))
	dI = *(*float64)(unsafe.Add(a, uint32(aT)))
	F = aU + base.I32_trunc_sat_f64_u(dI)
	c5 = *(*int32)(unsafe.Add(a, uint32(F)+4))
	G = *(*int32)(unsafe.Add(a, uint32(F)+8))
	H = *(*int32)(unsafe.Add(a, uint32(aU+(c5-G)+-4)))
	if H < c4 {
		j = Q
		goto f
	}
	aV = *(*int32)(unsafe.Add(a, uint32(F)))
	if -1 < aV {
		ac = aV
		goto F
	}
	bL = *(*int64)(unsafe.Add(a, uint32(aT)+8))
	v = base.I32_wrap_i64(bL)
	if 83 <= v {
		goto az
	}
	w = 1
o:
	aa = *(*int32)(unsafe.Add(a, uint32(F)+12))
	if -1 < aa {
		goto aA
	}
	if H < G {
		j = Q
		goto f
	}
	R = base.F64_floor(base.F64_div(base.F64_convert_i32_s(H-G), base.F64_convert_i32_u(w)))
	if base.F64_gt(R, float64(-2.147483649e+09)) == 0 {
		goto G
	}
	if base.F64_lt(R, float64(2.147483648e+09)) == 0 {
		goto G
	}
	ab = base.I32_trunc_sat_f64_s(R)
aB:
	if ab < 0 {
		j = Q
		goto f
	}
	ac = ab
F:
	j = base.F64_convert_i32_u(ac)
f:
	if base.F64_gt(j, float64(-2.147483649e+09)) == 0 {
		goto H
	}
	if base.F64_lt(j, float64(2.147483648e+09)) == 0 {
		goto H
	}
	aY = base.I32_trunc_sat_f64_s(j)
aC:
	aZ = aY
ay:
	if uint32(aZ) <= uint32(E) {
		z = au
		am = bl
		goto E
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(g+c8+E)+4)))
	z = 1
	am = base.F64_convert_i32_u(c9)
E:
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = z
	bM = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bM
	goto h
V:
	if base.F64_gt(c, float64(-1)) == 0 {
		goto I
	}
	if base.F64_lt(c, float64(4.294967296e+09)) == 0 {
		goto I
	}
	p = base.I32_trunc_sat_f64_u(c)
aD:
	if 2147483646 < uint32(p) {
		goto J
	}
	if base.F64_ne(c, base.F64_convert_i32_u(p)) != 0 {
		goto J
	}
	dG = *(*float64)(unsafe.Add(a, uint32(b)+784))
	Z = g + base.I32_trunc_sat_f64_u(dG)
	c0 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if uint32(c0) <= uint32(p) {
		goto m
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	if uint32(c1) <= uint32(p) {
		goto m
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	n = *(*int64)(unsafe.Add(a, uint32(g+c2+p<<3)))
	if n == 0 {
		goto m
	}
	if 18444492273895866367 < uint64(n) {
		goto aE
	}
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = n
	goto d
I:
	if base.F64_gt(c, float64(0)) != 0 {
		goto aF
	}
	aO = 0
aG:
	p = aO
	goto aD
aF:
	aO = -1
	goto aG
J:
	bF = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bI
	Fn656(m, b+672, b+384, b+368)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	goto x
aE:
	if n&4398046511104 != 0 {
		aP = b + 832
		*(*int64)(unsafe.Add(a, uint32(aP)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aP))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(n)), float64(2.251799813685248e+15))
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = int64(uint64(n)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = base.F64_convert_i32_u(base.I32_wrap_i64(n))
	goto d
D:
	if base.F64_gt(c, float64(0)) != 0 {
		goto aH
	}
	aQ = 0
aI:
	E = aQ
	goto ax
aH:
	aQ = -1
	goto aI
az:
	if !(85 <= uint32(v)) {
		w = 2
		goto o
	}
	if !(87 <= uint32(v)) {
		w = 4
		goto o
	}
	if v == 90 {
		goto aJ
	}
	aW = 8
aK:
	if v == 89 {
		goto aL
	}
	aX = aW
aM:
	w = aX
	goto o
aJ:
	aW = 4
	goto aK
aL:
	aX = 2
	goto aM
G:
	c6 = Fn1990(m, R)
	a = m.M
	ab = c6
	goto aB
aA:
	if aa*w+G <= H {
		ac = aa
		goto F
	}
	j = Q
	goto f
H:
	c7 = Fn1990(m, j)
	a = m.M
	aY = c7
	goto aC
as:
	if !(85 <= uint32(x)) {
		y = 2
		goto n
	}
	if !(87 <= uint32(x)) {
		y = 4
		goto n
	}
	if x == 90 {
		goto aN
	}
	a4 = 8
aO:
	if x == 89 {
		goto aP
	}
	a5 = a4
aQ:
	y = a5
	goto n
aN:
	a4 = 4
	goto aO
aP:
	a5 = 2
	goto aQ
z:
	dd = Fn1990(m, T)
	a = m.M
	af = dd
	goto au
at:
	if ae*y+J <= K {
		ag = ae
		goto y
	}
	k = S
	goto e
A:
	de = Fn1990(m, k)
	a = m.M
	a6 = de
	goto av
aw:
	if bR == 195 {
		*(*int64)(unsafe.Add(a, uint32(b)+840)) = 195
		dg = int32(*(*uint8)(unsafe.Add(a, uint32(g+base.I32_trunc_sat_f64_u(base.F64_add(c, base.F64_convert_i32_u(ad))))+4)))
		*(*float64)(unsafe.Add(a, uint32(b)+832)) = base.F64_convert_i32_u(dg<<3 + 376)
		goto C
	}
	a8 = 67
	a9 = int32(*(*uint16)(unsafe.Add(a, uint32(aM<<1)+uint32(_consts[19]))))
	ah = aM * 12
	L = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[20])))
	dh = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[21])))
	if uint32(dh) <= uint32(L) {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[20]))) = L + a9
	di = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*uint8)(unsafe.Add(a, uint32(di+int32(uint32(L)>>4)))) = uint8(a8)
	ai = L
aS:
	ba = g + ai
	*(*int32)(unsafe.Add(a, uint32(ba))) = 1
	dk = int32(*(*uint16)(unsafe.Add(a, uint32(g+base.I32_trunc_sat_f64_u(base.F64_add(base.F64_add(c, c), base.F64_convert_i32_u(ad))))+4)))
	*(*uint16)(unsafe.Add(a, uint32(ba)+4)) = uint16(dk)
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = 67
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = base.F64_convert_i32_u(ai)
	goto C
aR:
	dj = Fn2003(m, a9, a8)
	a = m.M
	ai = dj
	goto aS
j:
	aA = 0
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = aA
	goto k
i:
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = l
	ay = 1
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = ay
	ci = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cj
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ay
	ck = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ck
	Fn707(m, b+832, b+128, b+112)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	dM = *(*float64)(unsafe.Add(a, uint32(b)+832))
	if base.F64_eq(dM, float64(0)) != 0 {
		goto t
	}
	A = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = A
	cl = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = cl
	if A == 0 {
		goto K
	}
	if A != 7 {
		goto aT
	}
	dN = *(*float64)(unsafe.Add(a, uint32(b)+752))
	if base.I32_trunc_sat_f64_u(dN) == 0 {
		goto K
	}
aT:
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = l
	az = 1
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = az
	cm = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = az
	co = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = co
	Fn656(m, b+832, b+96, b+80)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	cp = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = cq
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = l
	if base.I32_wrap_i64(A) != 6 {
		goto aU
	}
	cr = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b))) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cA
	Fn1939(m, b+688, b+64, b+48, b+32, b+16, b)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	goto t
Z:
	bc = -1
	goto aa
s:
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = l
	ax = 1
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = ax
	cf = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cg
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ax
	ch = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ch
	Fn656(m, b+720, b+240, b+224)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	goto ac
ab:
	if o&4398046511104 != 0 {
		bd = b + 832
		*(*int64)(unsafe.Add(a, uint32(bd)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(bd))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(o)), float64(2.251799813685248e+15))
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = int64(uint64(o)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = base.F64_convert_i32_u(base.I32_wrap_i64(o))
	goto k
aU:
	Fn2001(m, 42, 38496)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
K:
	Fn2001(m, 42, 38568)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	ak = 2147483647
	goto ae
}
func Fn772(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, av, X, f, bG, bH, bI, bJ, bK, aw, bL, bM, bN, ax, ay, bO int64
	var bP, az, bQ, bR, aA, aB, bS, bT, bU, bV, bW, l, bX, bY, bZ, b0 int64
	var aC, b1, b2, b3, A, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce int64
	var cf, cg, ch, ci, aD, cj, ck, cl, cm, aE, cn, co, cp, cq, cr, cs int64
	var ct, cu, cv, aF, cw, cx, Y, cy, n, aG, cz, cA, cB, aH, cC, cD int64
	var cE, aI, cF, cG, cH, aJ, cI, cJ, cK, cL, aK, cM, cN, cO, cP, cQ int64
	var cR, cS, cT, cU, Z, cV, B, cW int64
	var cX, b, cY, aa, cZ, aL, c0, c1, c2, aM, aN, c3, aO, C, c4, D int32
	var E, aP, u, aQ, aR, v, ab, c5, ac, ad, c6, aS, aT, c7, c8, c9 int32
	var aU, g, aV, da, aW, q, ae, db, dc, dd, aX, de, aY, F, aZ, a0 int32
	var a1, df, a2, G, dg, H, I, a3, w, a4, a5, x, af, dh, ag, ah int32
	var di, a6, a7, dj, dk, dl, ai, a8, a9, dm, ba, J, dn, K, L, bb int32
	var y, bc, bd, z, aj, do, ak, al, dp, be, bf, dq, dr, bg, bh, am int32
	var N, ds, dt, du, an, bi, dv, dw, ao, dx, dy, dz, O, dA, dB, bj int32
	var dC, ap, r, h, dD, dE, dF, bk, s, dG, dH, dI, bl, dJ, dK, dL int32
	var dM, dN, dO, dP, P, bm, aq int32
	var dQ, bn, Q, dR, R, i, bo, dS, t, ar, bp, bq, S, br, bs, e float64
	var bt, c, dT, dU, bu, dV, T, dW, U, j, as, dX, V, dY, W, k float64
	var bv, bw, bx, by, at, bz, dZ, bA, o, d0, bB, bC, bD, bE, au, bF float64
	var p float64
	d = 0
	cX = m.G0
	b = cX - 832
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = d
	cY = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cY != 0 {
		goto O
	}
	av = 0
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = av
	*(*int64)(unsafe.Add(a, uint32(l3))) = av
O:
	X = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if X == 0 {
		goto t
	}
	if X != 7 {
		goto P
	}
	dQ = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(dQ) == 0 {
		goto t
	}
P:
	aa = base.I32_wrap_i64(X)
	if uint32(aa+-1) < 2 {
		goto u
	}
	if aa == 195 {
		goto u
	}
	if aa != 67 {
		goto Q
	}
u:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = f
	bG = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bH
	Fn1133(m, b+768, b+544, b+528, b+512)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
R:
	bK = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bK
	aw = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = aw
	bn = *(*float64)(unsafe.Add(a, uint32(b)+752))
	aL = base.I32_wrap_i64(aw)
	if aL != 72 {
		goto S
	}
	c0 = *(*int32)(unsafe.Add(a, _consts[1]))
	c1 = *(*int32)(unsafe.Add(a, uint32(c0+base.I32_trunc_sat_f64_u(bn))))
	e = base.F64_convert_i32_u(c1)
b:
	c9 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if c9 != 6 {
		goto T
	}
	aA = int64(*(*uint32)(unsafe.Add(a, uint32(b)+760)))
	if aA == 72 {
		goto U
	}
	bt = float64(0)
	if base.F64_gt(e, bt) == 0 {
		p = bt
		goto c
	}
	aU = int32(*(*uint8)(unsafe.Add(a, _consts[72])))
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	aV = base.I32_wrap_i64(aA)
	c = float64(0)
V:
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = c
	aB = 1
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = aB
	bS = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aB
	bU = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bU
	Fn707(m, b+800, b+432, b+416)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	dT = *(*float64)(unsafe.Add(a, uint32(b)+800))
	if base.F64_eq(dT, float64(0)) != 0 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = c
	bV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bW
	switch aV + -67 {
	case 0:
		goto v
	case 1, 2, 3, 4, 6, 7, 8, 9, 10, 11, 12, 13:
		goto W
	case 5:
		goto X
	case 14:
		goto Y
	default:
	}
	if aV == 195 {
		goto v
	}
W:
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = b8
	Fn656(m, b+640, b+304, b+288)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
j:
	aE = 1
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = aE
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = c
	cn = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	cq = *(*int64)(unsafe.Add(a, uint32(l3)))
	cr = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ct
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cq
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cp
	cu = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cv
	Fn1939(m, b+688, b+272, b+256, b+240, b+224, b+208)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	aF = *(*int64)(unsafe.Add(a, uint32(b)+696))
	if 1 < uint64(aF+-1) {
		goto Z
	}
	bv = *(*float64)(unsafe.Add(a, uint32(b)+688))
	bw = float64(0)
	if base.F64_gt(bv, bw)|base.F64_lt(bv, bw) != 1 {
		goto d
	}
	p = float64(1)
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = p
	m.G0 = b + 832
	return
w:
	p = float64(0)
	goto c
U:
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = 72
	dZ = *(*float64)(unsafe.Add(a, uint32(b)+752))
	bj = base.I32_trunc_sat_f64_u(dZ)
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = base.F64_convert_i32_u(bj)
	bA = float64(0)
	if base.F64_gt(e, bA) == 0 {
		p = bA
		goto c
	}
	dC = 0
	ap = *(*int32)(unsafe.Add(a, _consts[1]))
	r = ap + bj
	h = dC
	o = float64(0)
aa:
	dD = *(*int32)(unsafe.Add(a, uint32(r)))
	if uint32(dD) <= uint32(h) {
		goto k
	}
	dE = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if uint32(dE) <= uint32(h) {
		goto k
	}
	dF = *(*int32)(unsafe.Add(a, uint32(r)+4))
	cy = *(*int64)(unsafe.Add(a, uint32(ap+dF+h<<3)))
	if cy == 0 {
		goto k
	}
	if -1 < h {
		s = h
		goto ab
	}
	if base.F64_gt(o, float64(0)) != 0 {
		goto ac
	}
	bk = 0
ad:
	s = bk
ab:
	if 2147483646 < uint32(s) {
		goto x
	}
	if base.F64_ne(o, base.F64_convert_i32_u(s)) != 0 {
		goto x
	}
	dG = *(*int32)(unsafe.Add(a, uint32(r)))
	if uint32(dG) <= uint32(s) {
		goto l
	}
	dH = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if uint32(dH) <= uint32(s) {
		goto l
	}
	dI = *(*int32)(unsafe.Add(a, uint32(r)+4))
	n = *(*int64)(unsafe.Add(a, uint32(ap+dI+s<<3)))
	if n == 0 {
		goto l
	}
	if 18444492273895866367 < uint64(n) {
		goto ae
	}
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = n
m:
	cI = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = cJ
af:
	cK = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = cL
ag:
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = o
	aK = 1
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aK
	cM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cS
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aK
	cT = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cU
	Fn1939(m, b+800, b+80, b+64, b+48, b+32, b+16)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = Z
	cV = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = cV
	if 1 < uint64(Z+-1) {
		goto ah
	}
	bB = *(*float64)(unsafe.Add(a, uint32(b)+704))
	bC = float64(0)
	if base.F64_gt(bB, bC)|base.F64_lt(bB, bC) != 1 {
		goto e
	}
	p = float64(1)
	goto c
t:
	Fn2001(m, 42, 5024)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	bI = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bJ
	goto R
a:
	return
S:
	if 11 < uint32(aL+-80) {
		goto ai
	}
	c2 = *(*int32)(unsafe.Add(a, _consts[1]))
	aM = *(*int32)(unsafe.Add(a, uint32(c2+base.I32_trunc_sat_f64_u(bn))))
	if aM != -1 {
		aT = aM
		goto aj
	}
	bL = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bM
	aN = b + 448
	Q = float64(0)
	c3 = 0
	aO = *(*int32)(unsafe.Add(a, _consts[1]))
	dR = *(*float64)(unsafe.Add(a, uint32(aN)))
	C = aO + base.I32_trunc_sat_f64_u(dR)
	c4 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	D = *(*int32)(unsafe.Add(a, uint32(C)+8))
	E = *(*int32)(unsafe.Add(a, uint32(aO+(c4-D)+-4)))
	if E < c3 {
		i = Q
		goto f
	}
	aP = *(*int32)(unsafe.Add(a, uint32(C)))
	if -1 < aP {
		ad = aP
		goto y
	}
	bN = *(*int64)(unsafe.Add(a, uint32(aN)+8))
	u = base.I32_wrap_i64(bN)
	if 83 <= u {
		goto ak
	}
	v = 1
n:
	ab = *(*int32)(unsafe.Add(a, uint32(C)+12))
	if -1 < ab {
		goto al
	}
	if E < D {
		i = Q
		goto f
	}
	R = base.F64_floor(base.F64_div(base.F64_convert_i32_s(E-D), base.F64_convert_i32_u(v)))
	if base.F64_gt(R, float64(-2.147483649e+09)) == 0 {
		goto z
	}
	if base.F64_lt(R, float64(2.147483648e+09)) == 0 {
		goto z
	}
	ac = base.I32_trunc_sat_f64_s(R)
am:
	if ac < 0 {
		i = Q
		goto f
	}
	ad = ac
y:
	i = base.F64_convert_i32_u(ad)
f:
	if base.F64_gt(i, float64(-2.147483649e+09)) == 0 {
		goto A
	}
	if base.F64_lt(i, float64(2.147483648e+09)) == 0 {
		goto A
	}
	aS = base.I32_trunc_sat_f64_s(i)
an:
	aT = aS
aj:
	e = base.F64_convert_i32_s(aT)
	goto b
ai:
	ax = 4644055640749113344
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = ax
	ay = 195
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = ay
	bO = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ay
	Fn656(m, b+800, b+496, b+480)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	bo = *(*float64)(unsafe.Add(a, uint32(b)+800))
	az = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = az
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = bo
	if base.I32_wrap_i64(az) == 1 {
		t = bo
		goto ao
	}
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bR
	Fn749(m, b+800, b+464)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	dS = *(*float64)(unsafe.Add(a, uint32(b)+800))
	t = dS
ao:
	ar = float64(0)
	if base.F64_gt(t, ar)|base.F64_lt(t, ar) != 1 {
		e = ar
		goto b
	}
	if base.F64_eq(base.F64_abs(t), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		S = t
		goto ap
	}
	bp = float64(0)
	bq = base.F64_trunc(t)
	if base.F64_eq(bq, bp) != 0 {
		e = bp
		goto b
	}
	S = bq
ap:
	br = float64(0)
	if base.F64_le(S, br) != 0 {
		e = br
		goto b
	}
	bs = float64(9.007199254740991e+15)
	if base.F64_gt(S, bs) != 0 {
		e = bs
		goto b
	}
	e = S
	goto b
ak:
	if !(85 <= uint32(u)) {
		v = 2
		goto n
	}
	if !(87 <= uint32(u)) {
		v = 4
		goto n
	}
	if u == 90 {
		goto aq
	}
	aQ = 8
ar:
	if u == 89 {
		goto as
	}
	aR = aQ
at:
	v = aR
	goto n
aq:
	aQ = 4
	goto ar
as:
	aR = 2
	goto at
z:
	c5 = Fn1990(m, R)
	a = m.M
	ac = c5
	goto am
al:
	if ab*v+D <= E {
		ad = ab
		goto y
	}
	i = Q
	goto f
A:
	c6 = Fn1990(m, i)
	a = m.M
	aS = c6
	goto an
T:
	Fn2001(m, 42, 5800)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bz = base.F64_add(c, float64(1))
	if base.F64_lt(bz, e) != 0 {
		c = bz
		goto V
	}
	goto w
B:
	cl = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = cm
	goto j
g:
	cj = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = ck
	goto B
o:
	aD = 0
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = aD
	goto g
v:
	b9 = int64(*(*uint32)(unsafe.Add(a, uint32(b)+760)))
	dX = *(*float64)(unsafe.Add(a, uint32(b)+752))
	ai = base.I32_trunc_sat_f64_u(dX)
	a8 = *(*int32)(unsafe.Add(a, uint32(g+ai)))
	if a8 != -1 {
		bf = a8
		goto au
	}
	ca = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cb
	a9 = b + 384
	V = float64(0)
	dm = 0
	ba = *(*int32)(unsafe.Add(a, _consts[1]))
	dY = *(*float64)(unsafe.Add(a, uint32(a9)))
	J = ba + base.I32_trunc_sat_f64_u(dY)
	dn = *(*int32)(unsafe.Add(a, uint32(J)+4))
	K = *(*int32)(unsafe.Add(a, uint32(J)+8))
	L = *(*int32)(unsafe.Add(a, uint32(ba+(dn-K)+-4)))
	if L < dm {
		k = V
		goto h
	}
	bb = *(*int32)(unsafe.Add(a, uint32(J)))
	if -1 < bb {
		al = bb
		goto C
	}
	cc = *(*int64)(unsafe.Add(a, uint32(a9)+8))
	y = base.I32_wrap_i64(cc)
	if 83 <= y {
		goto av
	}
	z = 1
p:
	aj = *(*int32)(unsafe.Add(a, uint32(J)+12))
	if -1 < aj {
		goto aw
	}
	if L < K {
		k = V
		goto h
	}
	W = base.F64_floor(base.F64_div(base.F64_convert_i32_s(L-K), base.F64_convert_i32_u(z)))
	if base.F64_gt(W, float64(-2.147483649e+09)) == 0 {
		goto D
	}
	if base.F64_lt(W, float64(2.147483648e+09)) == 0 {
		goto D
	}
	ak = base.I32_trunc_sat_f64_s(W)
ax:
	if ak < 0 {
		k = V
		goto h
	}
	al = ak
C:
	k = base.F64_convert_i32_u(al)
h:
	if base.F64_gt(k, float64(-2.147483649e+09)) == 0 {
		goto E
	}
	if base.F64_lt(k, float64(2.147483648e+09)) == 0 {
		goto E
	}
	be = base.I32_trunc_sat_f64_s(k)
ay:
	bf = be
au:
	if base.F64_lt(c, float64(0)) != 0 {
		goto F
	}
	if base.F64_ge(c, base.F64_convert_i32_s(bf)) != 0 {
		goto F
	}
	if base.F64_eq(base.F64_trunc(c), c) != 0 {
		goto az
	}
F:
	cd = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cg
	Fn656(m, b+800, b+368, b+352)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
G:
	ch = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = ci
	goto j
Y:
	if base.F64_gt(c, float64(-1)) == 0 {
		goto H
	}
	if base.F64_lt(c, float64(4.294967296e+09)) == 0 {
		goto H
	}
	F = base.I32_trunc_sat_f64_u(c)
aA:
	aC = 0
	bu = float64(0)
	if base.F64_ne(c, base.F64_convert_i32_u(F)) != 0 {
		A = aC
		as = bu
		goto I
	}
	dV = *(*float64)(unsafe.Add(a, uint32(b)+752))
	aZ = g + base.I32_trunc_sat_f64_u(dV)
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if a0 != -1 {
		a7 = a0
		goto aB
	}
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = b2
	a1 = b + 400
	T = float64(0)
	df = 0
	a2 = *(*int32)(unsafe.Add(a, _consts[1]))
	dW = *(*float64)(unsafe.Add(a, uint32(a1)))
	G = a2 + base.I32_trunc_sat_f64_u(dW)
	dg = *(*int32)(unsafe.Add(a, uint32(G)+4))
	H = *(*int32)(unsafe.Add(a, uint32(G)+8))
	I = *(*int32)(unsafe.Add(a, uint32(a2+(dg-H)+-4)))
	if I < df {
		j = T
		goto i
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(G)))
	if -1 < a3 {
		ah = a3
		goto J
	}
	b3 = *(*int64)(unsafe.Add(a, uint32(a1)+8))
	w = base.I32_wrap_i64(b3)
	if 83 <= w {
		goto aC
	}
	x = 1
q:
	af = *(*int32)(unsafe.Add(a, uint32(G)+12))
	if -1 < af {
		goto aD
	}
	if I < H {
		j = T
		goto i
	}
	U = base.F64_floor(base.F64_div(base.F64_convert_i32_s(I-H), base.F64_convert_i32_u(x)))
	if base.F64_gt(U, float64(-2.147483649e+09)) == 0 {
		goto K
	}
	if base.F64_lt(U, float64(2.147483648e+09)) == 0 {
		goto K
	}
	ag = base.I32_trunc_sat_f64_s(U)
aE:
	if ag < 0 {
		j = T
		goto i
	}
	ah = ag
J:
	j = base.F64_convert_i32_u(ah)
i:
	if base.F64_gt(j, float64(-2.147483649e+09)) == 0 {
		goto L
	}
	if base.F64_lt(j, float64(2.147483648e+09)) == 0 {
		goto L
	}
	a6 = base.I32_trunc_sat_f64_s(j)
aF:
	a7 = a6
aB:
	if uint32(a7) <= uint32(F) {
		A = aC
		as = bu
		goto I
	}
	dj = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(g+dj+F)+4)))
	A = 1
	as = base.F64_convert_i32_u(dk)
I:
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = A
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = b4
	goto j
X:
	if base.F64_gt(c, float64(-1)) == 0 {
		goto M
	}
	if base.F64_lt(c, float64(4.294967296e+09)) == 0 {
		goto M
	}
	q = base.I32_trunc_sat_f64_u(c)
aG:
	if 2147483646 < uint32(q) {
		goto N
	}
	if base.F64_ne(c, base.F64_convert_i32_u(q)) != 0 {
		goto N
	}
	dU = *(*float64)(unsafe.Add(a, uint32(b)+752))
	ae = g + base.I32_trunc_sat_f64_u(dU)
	db = *(*int32)(unsafe.Add(a, uint32(ae)))
	if uint32(db) <= uint32(q) {
		goto o
	}
	dc = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	if uint32(dc) <= uint32(q) {
		goto o
	}
	dd = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	l = *(*int64)(unsafe.Add(a, uint32(g+dd+q<<3)))
	if l == 0 {
		goto o
	}
	if 18444492273895866367 < uint64(l) {
		goto aH
	}
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = l
	goto g
M:
	if base.F64_gt(c, float64(0)) != 0 {
		goto aI
	}
	aW = 0
aJ:
	q = aW
	goto aG
aI:
	aW = -1
	goto aJ
N:
	bX = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = b0
	Fn656(m, b+624, b+336, b+320)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	goto B
aH:
	if l&4398046511104 != 0 {
		aX = b + 800
		*(*int64)(unsafe.Add(a, uint32(aX)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aX))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(l)), float64(2.251799813685248e+15))
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = int64(uint64(l)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_u(base.I32_wrap_i64(l))
	goto g
H:
	if base.F64_gt(c, float64(0)) != 0 {
		goto aK
	}
	aY = 0
aL:
	F = aY
	goto aA
aK:
	aY = -1
	goto aL
aC:
	if !(85 <= uint32(w)) {
		x = 2
		goto q
	}
	if !(87 <= uint32(w)) {
		x = 4
		goto q
	}
	if w == 90 {
		goto aM
	}
	a4 = 8
aN:
	if w == 89 {
		goto aO
	}
	a5 = a4
aP:
	x = a5
	goto q
aM:
	a4 = 4
	goto aN
aO:
	a5 = 2
	goto aP
K:
	dh = Fn1990(m, U)
	a = m.M
	ag = dh
	goto aE
aD:
	if af*x+H <= I {
		ah = af
		goto J
	}
	j = T
	goto i
L:
	di = Fn1990(m, j)
	a = m.M
	a6 = di
	goto aF
av:
	if !(85 <= uint32(y)) {
		z = 2
		goto p
	}
	if !(87 <= uint32(y)) {
		z = 4
		goto p
	}
	if y == 90 {
		goto aQ
	}
	bc = 8
aR:
	if y == 89 {
		goto aS
	}
	bd = bc
aT:
	z = bd
	goto p
aQ:
	bc = 4
	goto aR
aS:
	bd = 2
	goto aT
D:
	do = Fn1990(m, W)
	a = m.M
	ak = do
	goto ax
aw:
	if aj*z+K <= L {
		al = aj
		goto C
	}
	k = V
	goto h
E:
	dp = Fn1990(m, k)
	a = m.M
	be = dp
	goto ay
az:
	if b9 == 195 {
		*(*int64)(unsafe.Add(a, uint32(b)+808)) = 195
		dr = int32(*(*uint8)(unsafe.Add(a, uint32(g+base.I32_trunc_sat_f64_u(base.F64_add(c, base.F64_convert_i32_u(ai))))+4)))
		*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_u(dr<<3 + 376)
		goto G
	}
	bg = 67
	bh = int32(*(*uint16)(unsafe.Add(a, uint32(aU<<1)+uint32(_consts[19]))))
	am = aU * 12
	N = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[20])))
	ds = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[21])))
	if uint32(ds) <= uint32(N) {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[20]))) = N + bh
	dt = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*uint8)(unsafe.Add(a, uint32(dt+int32(uint32(N)>>4)))) = uint8(bg)
	an = N
aV:
	bi = g + an
	*(*int32)(unsafe.Add(a, uint32(bi))) = 1
	dv = int32(*(*uint16)(unsafe.Add(a, uint32(g+base.I32_trunc_sat_f64_u(base.F64_add(base.F64_add(c, c), base.F64_convert_i32_u(ai))))+4)))
	*(*uint16)(unsafe.Add(a, uint32(bi)+4)) = uint16(dv)
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = 67
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_u(an)
	goto G
aU:
	du = Fn2003(m, bh, bg)
	a = m.M
	an = du
	goto aV
Z:
	if aF == 0 {
		goto d
	}
	cw = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cx
	ao = b + 192
	Y = *(*int64)(unsafe.Add(a, uint32(ao)+8))
	if Y != 1 {
		goto aW
	}
	bx = *(*float64)(unsafe.Add(a, uint32(ao)))
	by = float64(0)
	O = base.F64_gt(bx, by) | base.F64_lt(bx, by)
r:
	if O == 0 {
		goto d
	}
	p = float64(1)
	goto c
aW:
	at = *(*float64)(unsafe.Add(a, uint32(ao)))
	if Y&-129 == 67 {
		dx = 0
		dy = *(*int32)(unsafe.Add(a, _consts[1]))
		dz = *(*int32)(unsafe.Add(a, uint32(dy+base.I32_trunc_sat_f64_u(at))))
		O = base.B2i32(dz != dx)
		goto r
	}
	if Y == 4 {
		O = base.F64_ne(at, float64(0))
		goto r
	}
	O = base.B2i32(base.I32_trunc_sat_f64_u(at) != 0)
	goto r
e:
	bm = h + 1
	if bm < h {
		goto aX
	}
	aq = bm
aY:
	bF = base.F64_convert_i32_s(aq)
	if base.F64_gt(e, bF) != 0 {
		h = aq
		o = bF
		goto aa
	}
	goto w
l:
	aJ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = aJ
	goto m
k:
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = o
	aH = 1
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aH
	cC = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cD
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aH
	cE = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cE
	Fn707(m, b+800, b+144, b+128)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	d0 = *(*float64)(unsafe.Add(a, uint32(b)+800))
	if base.F64_eq(d0, float64(0)) != 0 {
		goto e
	}
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = o
	aI = 1
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aI
	cF = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cG
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aI
	cH = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cH
	Fn656(m, b+720, b+112, b+96)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	goto ag
ac:
	bk = -1
	goto ad
x:
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = o
	aG = 1
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aG
	cz = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cA
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aG
	cB = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cB
	Fn656(m, b+704, b+176, b+160)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	goto af
ae:
	if n&4398046511104 != 0 {
		bl = b + 800
		*(*int64)(unsafe.Add(a, uint32(bl)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(bl))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(n)), float64(2.251799813685248e+15))
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = int64(uint64(n)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_u(base.I32_wrap_i64(n))
	goto m
ah:
	if Z == 0 {
		goto e
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = B
	cW = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b))) = cW
	if B != 1 {
		goto aZ
	}
	bD = *(*float64)(unsafe.Add(a, uint32(b)))
	bE = float64(0)
	P = base.F64_gt(bD, bE) | base.F64_lt(bD, bE)
s:
	if P == 0 {
		goto e
	}
	p = float64(1)
	goto c
aZ:
	au = *(*float64)(unsafe.Add(a, uint32(b)))
	if B&-129 == 67 {
		dN = 0
		dO = *(*int32)(unsafe.Add(a, _consts[1]))
		dP = *(*int32)(unsafe.Add(a, uint32(dO+base.I32_trunc_sat_f64_u(au))))
		P = base.B2i32(dP != dN)
		goto s
	}
	if B == 4 {
		P = base.F64_ne(au, float64(0))
		goto s
	}
	P = base.B2i32(base.I32_trunc_sat_f64_u(au) != 0)
	goto s
aX:
	aq = 2147483647
	goto aY
}
func Fn801(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b0, b, W, f, b1, aD, b2, b3, b4, b5, aE, b6, b7, b8, aF, b9 int32
	var aG, C, ca, D, E, aH, l, aI, aJ, n, X, cb, Y, Z, cc, aK int32
	var cd, ce, aL, cf, g, cg, aM, F, ch, ci, cj, aN, aa, ck, cl, cm int32
	var cn, co, cp, cq, cr, cs, aO, ab, aP, k, G, ac, aQ, aR, aS, aT int32
	var aU, ad, o, ae, aV, aW, aX, aY, af, H, p, aZ, a0, a1, ag, ah int32
	var a2, a3, a4, a5, a6, ai, I, a7, a8, ct, a9, J, aj, cu, ba, ak int32
	var bb, bc, q, bd, be, r, bf, h, al, cv, am, s, bg, bh, bi, bj int32
	var K, bk, cw, cx, bl, bm, t, an, cy, bn, cz, bo, bp, cA, bq, L int32
	var cB, ao, ap, N, br, bs, cC, O, aq, P, cD, bt, u, bu, bv, cE int32
	var bw, bx, cF, by, ar, cG, cH, bz, as, bA, bB, v, bC, cI, cJ, at int32
	var au, av, cK, bD, cL, i, d, cM, cN, cO, j, bE, cP, cQ, cR, bF int32
	var cS, bG, cT, cU, cV, cW, cX, cY int32
	var cZ, c0, c1, c2, aw, bH, bI, c3, c4, c5, w, c6, c7, c8, c9, bJ int64
	var bK, da, db, ax, bL, bM, dc, dd, de, x, df, dg, dh, di, bN, dj int64
	var dk, dl, ay, dm, dn, do, dp, dq, az, bO, bP, dr, ds, dt, y, du int64
	var dv, dw, dx, bQ, bR, dy, dz, dA, dB, dC, dD, dE, bS, dF, dG, dH int64
	var dI, dJ, z, bT, dK, bU, dL, dM, dN, dO, bV, bW, dP, dQ, bX, bY int64
	var dR, aA, dS, Q, dT, aB, dU, R, S, dV, c, T, dW, U, e, aC float64
	var dX, V, dY, dZ, bZ, A, d0, B, d1 float64
	_ = cP
	b0 = m.G0
	b = b0 - 512
	m.G0 = b
	cZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = c2
	dR = *(*float64)(unsafe.Add(a, uint32(b)+384))
	W = base.I32_trunc_sat_f64_u(dR)
	if W == 0 {
		goto B
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+392))
	if f != 33 {
		goto C
	}
	aA = *(*float64)(unsafe.Add(a, uint32(l2)))
	aw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if base.I32_wrap_i64(aw) != 7 {
		Q = aA
		w = aw
		goto k
	}
	if base.I32_trunc_sat_f64_u(aA) == 0 {
		Q = aA
		w = aw
		goto k
	}
	bH = 195
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bH
	bI = 4642648265865560064
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bI
	c3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c4
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bH
	Fn660(m, b+480, b+64, b+48)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	dS = *(*float64)(unsafe.Add(a, uint32(b)+480))
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+488))
	Q = dS
	w = c5
k:
	aD = base.I32_wrap_i64(w)
	if aD != 5 {
		goto D
	}
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = w
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = Q
l:
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bK
	da = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = da
	db = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = db
	*(*int64)(unsafe.Add(a, uint32(b))) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bJ
	Fn675(m, b+496, b+16, b)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	dT = *(*float64)(unsafe.Add(a, uint32(b)+496))
	if base.F64_ne(dT, float64(0)) != 0 {
		goto b
	}
	Fn2001(m, 42, 51424)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
E:
	Fn2001(m, 42, 3216)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	m.G0 = b + 512
	return
m:
	dG = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = dJ
	aO = *(*int32)(unsafe.Add(a, uint32(b)+408))
	if aO == 5 {
		r = 0
		goto n
	}
	dZ = *(*float64)(unsafe.Add(a, uint32(b)+400))
	ab = base.I32_trunc_sat_f64_u(dZ)
	aP = 2147483647
	if uint32(ab) < uint32(aP) {
		goto F
	}
	k = aP
G:
	G = *(*int32)(unsafe.Add(a, _consts[1]))
	ac = *(*int32)(unsafe.Add(a, uint32(G+ab)))
	if aO != 67 {
		goto H
	}
	aQ = 1
	aR = ac << (uint(aQ) % 32)
	if aQ <= aR {
		goto I
	}
	q = 374761393
f:
	bd = (int32(uint32(q)>>15) ^ q) * -2048144777
	be = (int32(uint32(bd)>>13) ^ bd) * -1028477379
	r = int32(uint32(be)>>16) ^ be
n:
	bZ = *(*float64)(unsafe.Add(a, uint32(b)+448))
	bf = base.I32_trunc_sat_f64_u(bZ)
	if bf == 0 {
		goto b
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+440))
	A = *(*float64)(unsafe.Add(a, uint32(b)+432))
	bT = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bT
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = bZ
	dK = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = dK
	Fn721(m, b+496, b+192)
	a = m.M
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	al = h + bf
	cv = *(*int32)(unsafe.Add(a, uint32(al)))
	am = cv * 20
	s = *(*int32)(unsafe.Add(a, uint32(al)+12))
	bg = am + s
	if base.I32_wrap_i64(z) != 5 {
		goto J
	}
	if am < 1 {
		goto b
	}
	bh = base.I32_trunc_sat_f64_u(A)
	bi = 2147483647
	if uint32(bh) < uint32(bi) {
		goto K
	}
	bj = bi
L:
	K = s
M:
	bk = h + K
	cw = *(*int32)(unsafe.Add(a, uint32(bk+4)))
	if cw != bj {
		goto N
	}
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(bk+18))))
	if cx&255 == 5 {
		i = K
		goto d
	}
N:
	bl = K + 20
	if bl < bg {
		K = bl
		goto M
	}
	goto b
c:
	dD = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = dE
	Fn662(m, b+496, b+208)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	bS = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bS
	dF = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = dF
	if base.I32_wrap_i64(bS) != 7 {
		goto b
	}
	goto m
g:
	dz = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = dC
	Fn960(m, b+416, b+368, b+352)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	cq = *(*int32)(unsafe.Add(a, uint32(b)+424))
	if cq != 0 {
		goto O
	}
	dY = *(*float64)(unsafe.Add(a, uint32(b)+416))
	if base.I32_trunc_sat_f64_u(dY) == 0 {
		goto c
	}
O:
	Fn2001(m, 42, 3216)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	Fn2001(m, 42, 3136)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	if 11 < uint32(f+-80) {
		goto P
	}
	aB = *(*float64)(unsafe.Add(a, uint32(l2)))
	ax = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if base.I32_wrap_i64(ax) != 7 {
		R = aB
		x = ax
		goto o
	}
	if base.I32_trunc_sat_f64_u(aB) == 0 {
		R = aB
		x = ax
		goto o
	}
	bL = 195
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bL
	bM = 4642648265865560064
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bM
	dc = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = dd
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bL
	Fn660(m, b+480, b+272, b+256)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	dU = *(*float64)(unsafe.Add(a, uint32(b)+480))
	de = *(*int64)(unsafe.Add(a, uint32(b)+488))
	R = dU
	x = de
o:
	aE = base.I32_wrap_i64(x)
	if aE != 5 {
		goto Q
	}
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = x
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = R
p:
	bN = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bN
	dj = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = dj
	if bN&4294967167 != 67 {
		goto c
	}
	dk = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = dl
	Fn615(m, b+496, b+224)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	ay = *(*int64)(unsafe.Add(a, uint32(b)+504))
	if base.I32_wrap_i64(ay) != 1 {
		goto c
	}
	S = *(*float64)(unsafe.Add(a, uint32(b)+496))
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ay
	if ay == 1 {
		c = S
		goto R
	}
	dm = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dn
	Fn782(m, b+496, b+96)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	dV = *(*float64)(unsafe.Add(a, uint32(b)+496))
	c = dV
R:
	if base.F64_gt(c, float64(0)) == 0 {
		goto q
	}
	if base.F64_le(c, float64(2.147483647e+09)) == 0 {
		goto q
	}
	if base.F64_eq(base.F64_sub(c, base.F64_trunc(c)), float64(0)) != 0 {
		goto h
	}
	if base.F64_eq(c, base.F64_convert_i32_s(base.I32_trunc_sat_f64_s(c))) != 0 {
		goto h
	}
	goto b
a:
	return
D:
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = w
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = Q
	if aD&-129 == 67 {
		c6 = *(*int64)(unsafe.Add(a, uint32(b)+504))
		*(*int64)(unsafe.Add(a, uint32(b)+488)) = c6
		c7 = *(*int64)(unsafe.Add(a, uint32(b)+496))
		*(*int64)(unsafe.Add(a, uint32(b)+480)) = c7
		goto l
	}
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c9
	Fn575(m, b+480, b+32)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	goto l
P:
	if 66 < f {
		goto S
	}
	if f == 7 {
		goto m
	}
	if f != 36 {
		goto c
	}
	goto g
Q:
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = x
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = R
	if aE&-129 == 67 {
		df = *(*int64)(unsafe.Add(a, uint32(b)+504))
		*(*int64)(unsafe.Add(a, uint32(b)+488)) = df
		dg = *(*int64)(unsafe.Add(a, uint32(b)+496))
		*(*int64)(unsafe.Add(a, uint32(b)+480)) = dg
		goto p
	}
	dh = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = di
	Fn575(m, b+480, b+240)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	goto p
h:
	do = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dp
	aF = b + 80
	T = float64(0)
	b9 = 0
	aG = *(*int32)(unsafe.Add(a, _consts[1]))
	dW = *(*float64)(unsafe.Add(a, uint32(aF)))
	C = aG + base.I32_trunc_sat_f64_u(dW)
	ca = *(*int32)(unsafe.Add(a, uint32(C)+4))
	D = *(*int32)(unsafe.Add(a, uint32(C)+8))
	E = *(*int32)(unsafe.Add(a, uint32(aG+(ca-D)+-4)))
	if E < b9 {
		e = T
		goto e
	}
	aH = *(*int32)(unsafe.Add(a, uint32(C)))
	if -1 < aH {
		Z = aH
		goto r
	}
	dq = *(*int64)(unsafe.Add(a, uint32(aF)+8))
	l = base.I32_wrap_i64(dq)
	if 83 <= l {
		goto T
	}
	n = 1
i:
	X = *(*int32)(unsafe.Add(a, uint32(C)+12))
	if -1 < X {
		goto U
	}
	if E < D {
		e = T
		goto e
	}
	U = base.F64_floor(base.F64_div(base.F64_convert_i32_s(E-D), base.F64_convert_i32_u(n)))
	if base.F64_gt(U, float64(-2.147483649e+09)) == 0 {
		goto s
	}
	if base.F64_lt(U, float64(2.147483648e+09)) == 0 {
		goto s
	}
	Y = base.I32_trunc_sat_f64_s(U)
V:
	if Y < 0 {
		e = T
		goto e
	}
	Z = Y
r:
	e = base.F64_convert_i32_u(Z)
e:
	if base.F64_gt(e, float64(-2.147483649e+09)) == 0 {
		goto t
	}
	if base.F64_lt(e, float64(2.147483648e+09)) == 0 {
		goto t
	}
	aK = base.I32_trunc_sat_f64_s(e)
W:
	if base.F64_ge(S, float64(0)) == 0 {
		goto b
	}
	if base.F64_lt(S, base.F64_convert_i32_s(aK)) == 0 {
		goto b
	}
	Fn2001(m, 42, 3176)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	if base.F64_ne(base.F64_sub(c, base.F64_trunc(c)), float64(0)) != 0 {
		goto b
	}
	goto h
T:
	if !(85 <= uint32(l)) {
		n = 2
		goto i
	}
	if !(87 <= uint32(l)) {
		n = 4
		goto i
	}
	if l == 90 {
		goto X
	}
	aI = 8
Y:
	if l == 89 {
		goto Z
	}
	aJ = aI
aa:
	n = aJ
	goto i
X:
	aI = 4
	goto Y
Z:
	aJ = 2
	goto aa
s:
	cb = Fn1990(m, U)
	a = m.M
	Y = cb
	goto V
U:
	if X*n+D <= E {
		Z = X
		goto r
	}
	e = T
	goto e
t:
	cc = Fn1990(m, e)
	a = m.M
	aK = cc
	goto W
S:
	switch f + -67 {
	case 0:
		goto g
	case 1, 2, 3, 4:
		goto c
	case 5:
		goto ab
	default:
	}
	if f == 195 {
		goto g
	}
	goto c
ab:
	aC = *(*float64)(unsafe.Add(a, uint32(l2)))
	az = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if base.I32_wrap_i64(az) != 7 {
		V = aC
		y = az
		goto u
	}
	if base.I32_trunc_sat_f64_u(aC) == 0 {
		V = aC
		y = az
		goto u
	}
	bO = 195
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bO
	bP = 4642648265865560064
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bP
	dr = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ds
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bO
	Fn660(m, b+480, b+336, b+320)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	dX = *(*float64)(unsafe.Add(a, uint32(b)+480))
	dt = *(*int64)(unsafe.Add(a, uint32(b)+488))
	V = dX
	y = dt
u:
	aL = base.I32_wrap_i64(y)
	if aL != 5 {
		goto ac
	}
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = y
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = V
v:
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bQ
	g = Fn802(m, b+288)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	if g == -1 {
		goto c
	}
	aM = *(*int32)(unsafe.Add(a, _consts[1]))
	F = aM + W
	ch = *(*int32)(unsafe.Add(a, uint32(F)))
	if uint32(ch) <= uint32(g) {
		goto j
	}
	ci = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if uint32(ci) <= uint32(g) {
		goto j
	}
	cj = *(*int32)(unsafe.Add(a, uint32(F)+4))
	dy = *(*int64)(unsafe.Add(a, uint32(aM+cj+g<<3)))
	if dy == 0 {
		goto j
	}
	aN = *(*int32)(unsafe.Add(a, _consts[1]))
	aa = aN + W
	ck = *(*int32)(unsafe.Add(a, uint32(aa)))
	if uint32(ck) <= uint32(g) {
		goto w
	}
	cl = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	if uint32(cl) <= uint32(g) {
		goto w
	}
	cm = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	*(*int64)(unsafe.Add(a, uint32(aN+cm+g<<3))) = 0
w:
	goto b
ac:
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = y
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = V
	if aL&-129 == 67 {
		du = *(*int64)(unsafe.Add(a, uint32(b)+504))
		*(*int64)(unsafe.Add(a, uint32(b)+488)) = du
		dv = *(*int64)(unsafe.Add(a, uint32(b)+496))
		*(*int64)(unsafe.Add(a, uint32(b)+480)) = dv
		goto v
	}
	dw = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = dx
	Fn575(m, b+480, b+304)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	goto v
j:
	cn = *(*int32)(unsafe.Add(a, uint32(F)+12))
	if cn != 0 {
		goto c
	}
	goto b
F:
	k = ab
	goto G
H:
	ai = k + ac
	if ac < 4 {
		J = k
		aj = 374761393
		goto ad
	}
	I = k
	a7 = 374761393
ae:
	a8 = I + 4
	ct = *(*int32)(unsafe.Add(a, uint32(G+4+I)))
	a9 = base.I32_rotl(ct*-1028477379+a7, int32(17)) * 668265263
	if I+8 <= ai {
		I = a8
		a7 = a9
		goto ae
	}
	J = a8
	aj = a9
ad:
	if ai == J {
		ak = aj
		goto af
	}
	cu = *(*int32)(unsafe.Add(a, uint32(G+J)+4))
	ba = -1
	ak = base.I32_rotl(cu&int32(int64(ba<<(uint((ai-J)<<3)%32))^int64(ba))*-1028477379+aj, int32(17)) * 668265263
af:
	bb = (int32(uint32(ak)>>15) ^ ak) * -2048144777
	bc = (int32(uint32(bb)>>13) ^ bb) * -1028477379
	r = int32(uint32(bc)>>16) ^ bc
	goto n
I:
	aS = aR + k
	aT = 0
	aU = aT
	ad = aT
	o = k + 2
	ae = 374761393
ag:
	aV = int32(*(*uint16)(unsafe.Add(a, uint32(G+o+2))))
	aW = int32(int64(aV&255<<(uint(ad)%32)) | int64(aU))
	aX = ad + 8
	if aX != 32 {
		af = aW
		H = aX
		p = ae
		goto ah
	}
	aY = 0
	af = aY
	H = aY
	p = base.I32_rotl(aW*-1028477379+ae, int32(17)) * 668265263
ah:
	aZ = int32(uint32(aV) >> 8)
	if aZ == 0 {
		ag = af
		ah = H
		goto ai
	}
	a0 = int32(int64(aZ<<(uint(H)%32)) | int64(af))
	a1 = H + 8
	if a1 == 32 {
		goto aj
	}
	ag = a0
	ah = a1
ai:
	if aS <= o {
		goto ak
	}
	a4 = ag
	a5 = ah
	a6 = p
al:
	aU = a4
	ad = a5
	o = o + 2
	ae = a6
	goto ag
ak:
	if ah == 0 {
		q = p
		goto f
	}
	q = base.I32_rotl(ag*-1028477379+p, int32(17)) * 668265263
	goto f
aj:
	a2 = base.I32_rotl(a0*-1028477379+p, int32(17)) * 668265263
	a3 = 0
	if o < aS {
		a4 = a3
		a5 = a3
		a6 = a2
		goto al
	}
	q = a2
	goto f
d:
	if i == 0 {
		goto b
	}
	d = h + i
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if cM&2 == 0 {
		goto E
	}
	cN = 0
	cO = *(*int32)(unsafe.Add(a, _consts[74]))
	*(*int32)(unsafe.Add(a, _consts[74])) = cO + 1
	d1 = *(*float64)(unsafe.Add(a, uint32(b)+384))
	j = h + base.I32_trunc_sat_f64_u(d1)
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if bE&16 == cN {
		bF = bE
		goto am
	}
	cP = 0
	cQ = *(*int32)(unsafe.Add(a, _consts[75]))
	*(*int32)(unsafe.Add(a, _consts[75])) = cQ + 1
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	bF = cR
am:
	if bF&8 != 0 {
		goto x
	}
	cS = *(*int32)(unsafe.Add(a, uint32(j)))
	bG = cS + -1
	cT = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if i != bG*20+cT {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(d)+15)) = 0
	bX = 0
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = bX
	*(*int64)(unsafe.Add(a, uint32(d))) = bX
	*(*int32)(unsafe.Add(a, uint32(j))) = bG
	goto b
J:
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(al)+4)))
	if bm&8 != 0 {
		goto an
	}
	if am < 1 {
		goto b
	}
	t = s
ao:
	an = h + t
	cy = *(*int32)(unsafe.Add(a, uint32(an)))
	if cy != r {
		goto ap
	}
	bn = *(*int32)(unsafe.Add(a, uint32(an+4)))
	if bn == base.I32_trunc_sat_f64_u(A) {
		i = t
		goto d
	}
	bU = int64(*(*uint8)(unsafe.Add(a, uint32(an+18))))
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = A
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = base.F64_convert_i32_s(bn)
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bU
	dL = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dM
	cz = Fn2093(m, b+128, b+112)
	a = m.M
	if cz != 0 {
		i = t
		goto d
	}
ap:
	bo = t + 20
	if bo < bg {
		t = bo
		goto ao
	}
	goto b
K:
	bj = bh
	goto L
an:
	if bm&32 == 0 {
		goto aq
	}
	dN = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = dO
	bp = b + 496
	cA = 0
	bq = *(*int32)(unsafe.Add(a, _consts[1]))
	d0 = *(*float64)(unsafe.Add(a, uint32(b+176)))
	L = bq + base.I32_trunc_sat_f64_u(d0)
	cB = *(*int32)(unsafe.Add(a, uint32(L)+12))
	ao = bq + cB
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+19)))
	N = ap & 31
	br = *(*int32)(unsafe.Add(a, uint32(L)))
	bs = int32(1) << (uint(ap) % 32)
	if bs < 16 {
		O = cA
		goto y
	}
	if 15 < uint32(N) {
		goto ar
	}
	B = base.F64_convert_i32_u(int32(5) << (uint(N) % 32))
as:
	if base.F64_gt(B, float64(-2.147483649e+09)) == 0 {
		goto z
	}
	if base.F64_lt(B, float64(2.147483648e+09)) == 0 {
		goto z
	}
	O = base.I32_trunc_sat_f64_s(B)
y:
	aq = int32(int64(ao) + int64(int32(20)<<(uint(ap)%32)))
	if O == 0 {
		goto at
	}
	base.MemoryFill(m, aq, int32(0), O)
at:
	if br < 1 {
		goto au
	}
	P = 0
av:
	cD = *(*int32)(unsafe.Add(a, uint32(ao+P*20)))
	bt = cD
aw:
	u = bt & int32(int64(int32(2)<<(uint(N)%32))+int64(int32(-1)))
	if bs < 32769 {
		goto ax
	}
	bu = 2
	bv = aq + int32(uint32(u)>>(uint(bu)%32))*20 + u<<(uint(bu)%32)&12
	cE = *(*int32)(unsafe.Add(a, uint32(bv)))
	if cE != 0 {
		goto A
	}
	bw = P + 1
	*(*int32)(unsafe.Add(a, uint32(bv))) = bw
	ar = bw
ay:
	if ar != br {
		P = ar
		goto av
	}
au:
	bV = 0
	*(*int64)(unsafe.Add(a, uint32(bp))) = bV
	*(*int64)(unsafe.Add(a, uint32(bp)+8)) = bV
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(L)+4)))
	cH = cG & 223
	*(*uint8)(unsafe.Add(a, uint32(L)+4)) = uint8(cH)
aq:
	bz = h + s
	as = int32(*(*uint8)(unsafe.Add(a, uint32(bz)+19)))
	bA = int32(int64(bz) + int64(int32(20)<<(uint(as)%32)))
	bB = r
az:
	v = bB & int32(int64(int32(2)<<(uint(as)%32))+int64(int32(-1)))
	if int32(1)<<(uint(as)%32) < 32769 {
		goto aA
	}
	bC = 2
	cI = *(*int32)(unsafe.Add(a, uint32(bA+int32(uint32(v)>>(uint(bC)%32))*20+v<<(uint(bC)%32)&12)))
	at = cI
aB:
	if at == 0 {
		goto b
	}
	au = s + -20 + at*20
	av = h + au
	cK = *(*int32)(unsafe.Add(a, uint32(av)))
	if cK != r {
		goto aC
	}
	bD = *(*int32)(unsafe.Add(a, uint32(av)+4))
	if bD == base.I32_trunc_sat_f64_u(A) {
		i = au
		goto d
	}
	bW = int64(*(*uint8)(unsafe.Add(a, uint32(av)+18)))
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = A
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = base.F64_convert_i32_s(bD)
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bW
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bW
	dP = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = dQ
	cL = Fn2093(m, b+160, b+144)
	a = m.M
	if cL != 0 {
		i = au
		goto d
	}
aC:
	bB = v + 1
	goto az
z:
	cC = Fn1990(m, B)
	a = m.M
	O = cC
	goto y
ar:
	B = base.F64_convert_i32_s(int32(10) << (uint(N) % 32))
	goto as
aD:
	by = P + 1
	*(*uint16)(unsafe.Add(a, uint32(bx))) = uint16(by)
	ar = by
	goto ay
A:
	bt = u + 1
	goto aw
ax:
	bx = aq + u>>3*20 + u<<1&14
	cF = int32(*(*uint16)(unsafe.Add(a, uint32(bx))))
	if cF == 0 {
		goto aD
	}
	goto A
aA:
	cJ = int32(*(*uint16)(unsafe.Add(a, uint32(bA+v>>3*20+v<<1&14))))
	at = cJ
	goto aB
x:
	bY = 0
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = bY
	*(*int64)(unsafe.Add(a, uint32(d))) = bY
	cU = 5
	*(*uint8)(unsafe.Add(a, uint32(d)+18)) = uint8(cU)
	cV = 16
	*(*uint16)(unsafe.Add(a, uint32(d)+16)) = uint16(cV)
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	cX = cW | 128
	*(*uint8)(unsafe.Add(a, uint32(j)+4)) = uint8(cX)
	goto b
}
func Fn873(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d1, d2, b, c, aZ, p, b4, d3, ag, ah, L, b5, b6, N, a0, b7 int32
	var b8, a1, b9, ca, cb, g, ai, a2, cc, cd, a3, a4, a5, O, ce, d4 int32
	var aj, ak, P, cf, cg, Q, a6, ch, ci, a7, cj, ck, cl, q, a8, cm int32
	var d5, r, R, d6, d7, d8, a9, d9, al, ba, s, ea, eb, ec, ed, ee int32
	var bb, ef, eg, eh, ei, cn, am, bc, t, ej, ek, el, em, en, u, S int32
	var eo, ep, eq, bd, er, an, be, v, es, et, eu, ev, ew, bf, ex, ey int32
	var ez, eA, ao, co, cp, ap, bg, bh, aq, cq, cr, cs, ct, j, w, h int32
	var x, eB, cu, cv, d, eC, bi, bj, cw, bk, k, cx, eD, y, T, eE int32
	var eF, eG, bl, eH, ar, bm, z, eI, eJ, eK, eL, eM, bn, eN, eO, eP int32
	var eQ, cy, as, bo, A, eR, eS, eT, eU, eV, B, U, eW, eX, eY, bp int32
	var eZ, at, bq, C, e0, e1, e2, e3, e4, br, e5, e6, e7, e8, V, cz int32
	var au, cA, bs, av, cB, e9, fa, W, X, Y, cC, cD, aw, ax, ay, az int32
	var aA, bt, bu, bv, bw, cE, aB, Z, bx, fb, fc, i, fd, fe, ff, fg int32
	var fh, fi, fj, fk, fl, fm, fn, fo, fp, fq, fr, fs, by, aC, cF, ft int32
	var D, aa, fu, fv, fw, bz, fx, aD, bA, E, fy, fz, fA, fB, fC, bB int32
	var fD, fE, fF, fG, cG, aE, bC, F, fH, fI, fJ, fK, fL, G, ab, fM int32
	var fN, fO, bD, fP, aF, bE, H, fQ, fR, fS, fT, fU, bF, fV, fW, fX int32
	var fY, ac, cH, aG, cI, aH, cJ, cK int32
	var fZ, aI, I, e, f0, f1, aJ, J, f, l, aK, cL, cM, bG, ad, K float64
	var cN, cO, f2, f3, f4, ae, cP, cQ, f5, n, cR, aL, aM, bH, bI, cS float64
	var cT, cU, f6, cV float64
	var bJ, f7, f8, cW, f9, cX, ga, gb, cY, bK, gc, gd, cZ, c0, bL, c1 int64
	var bM, c2, c3, aN, c4, c5, c6, ge, gf, gg, c7, bN, gh, gi, c8, c9 int64
	var bO, da, bP, db, dc, aO, dd, de, df, gj, dg, o, gk, gl, gm, gn int64
	var gp, gq, dh, bQ, gr, gs, di, dj, bR, dk, bS, dl, dm, aP, dn, do int64
	var dp, gt, gu, gv, dq, bT, gw, gx, dr, ds, bU, dt, bV, du, dv, aQ int64
	var dw, dx, dy, gy, dz, aR, gz, gA, gB, dA, aS, gC, gD, gE, dB, dC int64
	var gF, bW, dD, gG, gH, gI, af, gJ, gK, gL, gM, gN, gO, aT, bX, gP int64
	var gQ, aU, dE, aV, gR, gS, gT, dF, aW, gU, gV, gW, dG, dH, gX, dI int64
	var gY, gZ, dJ, bY, g0, g1, dK, dL, bZ, dM, b0, dN, dO, aX, dP, dQ int64
	var dR, g2, g3, g4, dS, b1, g5, g6, dT, dU, b2, dV, b3, dW, dX, aY int64
	var dY, dZ, d0, g7 int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = d7, ef, ei, ep, ex, eA, eF, eN, eQ, eX, e5, e8, fv, fD, fG, fN
	_, _ = fV, fY
	d1 = 0
	d2 = m.G0
	b = d2 - 432
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	fZ = *(*float64)(unsafe.Add(a, uint32(l2)))
	aZ = base.I32_trunc_sat_f64_u(fZ)
	p = c + aZ
	b4 = *(*int32)(unsafe.Add(a, uint32(p)))
	if b4 != -1 {
		g = b4
		goto r
	}
	aI = float64(0)
	d3 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(p)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(c+(d3-ag)+-4)))
	if ah < 0 {
		e = aI
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if 83 <= L {
		goto N
	}
	N = 1
h:
	a0 = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if -1 < a0 {
		goto O
	}
	if ah < ag {
		e = aI
		goto b
	}
	I = base.F64_floor(base.F64_div(base.F64_convert_i32_s(ah-ag), base.F64_convert_i32_u(N)))
	if base.F64_gt(I, float64(-2.147483649e+09)) == 0 {
		goto s
	}
	if base.F64_lt(I, float64(2.147483648e+09)) == 0 {
		goto s
	}
	a1 = base.I32_trunc_sat_f64_s(I)
P:
	if a1 < 0 {
		e = aI
		goto b
	}
	b9 = a1
Q:
	e = base.F64_convert_i32_u(b9)
b:
	if base.F64_gt(e, float64(-2.147483649e+09)) == 0 {
		goto t
	}
	if base.F64_lt(e, float64(2.147483648e+09)) == 0 {
		goto t
	}
	g = base.I32_trunc_sat_f64_s(e)
r:
	bJ = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	f0 = *(*float64)(unsafe.Add(a, uint32(l1)))
	ai = c + base.I32_trunc_sat_f64_u(f0)
	a2 = int32(*(*uint16)(unsafe.Add(a, uint32(ai)+4)))
	if a2&33 != 32 {
		a4 = d1
		goto u
	}
	cc = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	cd = 0
	if cd < cc {
		goto R
	}
	a3 = cd
S:
	if a3 <= g {
		a4 = a3
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(ai)+8)) = 0
	f7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = f7
	f8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = f8
i:
	m.G0 = b + 432
	return
N:
	if !(85 <= uint32(L)) {
		N = 2
		goto h
	}
	if !(87 <= uint32(L)) {
		N = 4
		goto h
	}
	if L == 90 {
		goto T
	}
	b5 = 8
U:
	if L == 89 {
		goto V
	}
	b6 = b5
W:
	N = b6
	goto h
T:
	b5 = 4
	goto U
V:
	b6 = 2
	goto W
s:
	if base.F64_lt(I, float64(0)) != 0 {
		goto X
	}
	b7 = 2147483647
Y:
	if base.F64_ne(I, I) != 0 {
		goto Z
	}
	b8 = b7
aa:
	a1 = b8
	goto P
O:
	if a0*N+ag <= ah {
		b9 = a0
		goto Q
	}
	e = aI
	goto b
X:
	b7 = -2147483648
	goto Y
Z:
	b8 = 0
	goto aa
t:
	if base.F64_lt(e, float64(0)) != 0 {
		goto ab
	}
	ca = 2147483647
ac:
	if base.F64_ne(e, e) != 0 {
		goto ad
	}
	cb = ca
ae:
	g = cb
	goto r
ab:
	ca = -2147483648
	goto ac
ad:
	cb = 0
	goto ae
u:
	cW = 195
	f9 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	cX = f9 & 4294967295
	a5 = base.B2i32(bJ == cW) & base.B2i32(cX == cW)
	f1 = *(*float64)(unsafe.Add(a, uint32(l3)))
	O = c + base.I32_trunc_sat_f64_u(f1)
	ce = *(*int32)(unsafe.Add(a, uint32(O)))
	if ce != -1 {
		q = ce
		goto v
	}
	aJ = float64(0)
	d4 = *(*int32)(unsafe.Add(a, uint32(O)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(O)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(c+(d4-aj)+-4)))
	if ak < 0 {
		f = aJ
		goto c
	}
	P = base.I32_wrap_i64(cX)
	if 83 <= P {
		goto af
	}
	Q = 1
j:
	a6 = *(*int32)(unsafe.Add(a, uint32(O)+12))
	if -1 < a6 {
		goto ag
	}
	if ak < aj {
		f = aJ
		goto c
	}
	J = base.F64_floor(base.F64_div(base.F64_convert_i32_s(ak-aj), base.F64_convert_i32_u(Q)))
	if base.F64_gt(J, float64(-2.147483649e+09)) == 0 {
		goto w
	}
	if base.F64_lt(J, float64(2.147483648e+09)) == 0 {
		goto w
	}
	a7 = base.I32_trunc_sat_f64_s(J)
ah:
	if a7 < 0 {
		f = aJ
		goto c
	}
	cj = a7
ai:
	f = base.F64_convert_i32_u(cj)
c:
	if base.F64_gt(f, float64(-2.147483649e+09)) == 0 {
		goto x
	}
	if base.F64_lt(f, float64(2.147483648e+09)) == 0 {
		goto x
	}
	q = base.I32_trunc_sat_f64_s(f)
v:
	a8 = q + g
	if a5 == 0 {
		l = float64(0)
		goto y
	}
	cm = a8 + 24
	if uint32(cm) < 8193 {
		goto aj
	}
	d5 = m.G0
	r = d5 - 32
	m.G0 = r
	R = cm
z:
	d6 = *(*int32)(unsafe.Add(a, _consts[24]))
	if d6 != 0 {
		goto ak
	}
	Fn2005(m)
	a = m.M
	goto z
R:
	a3 = cc
	goto S
af:
	if !(85 <= uint32(P)) {
		Q = 2
		goto j
	}
	if !(87 <= uint32(P)) {
		Q = 4
		goto j
	}
	if P == 90 {
		goto al
	}
	cf = 8
am:
	if P == 89 {
		goto an
	}
	cg = cf
ao:
	Q = cg
	goto j
al:
	cf = 4
	goto am
an:
	cg = 2
	goto ao
w:
	if base.F64_lt(J, float64(0)) != 0 {
		goto ap
	}
	ch = 2147483647
aq:
	if base.F64_ne(J, J) != 0 {
		goto ar
	}
	ci = ch
as:
	a7 = ci
	goto ah
ag:
	if a6*Q+aj <= ak {
		cj = a6
		goto ai
	}
	f = aJ
	goto c
ap:
	ch = -2147483648
	goto aq
ar:
	ci = 0
	goto as
x:
	if base.F64_lt(f, float64(0)) != 0 {
		goto at
	}
	ck = 2147483647
au:
	if base.F64_ne(f, f) != 0 {
		goto av
	}
	cl = ck
aw:
	q = cl
	goto v
at:
	ck = -2147483648
	goto au
av:
	cl = 0
	goto aw
y:
	if base.F64_gt(l, float64(-2.147483649e+09)) == 0 {
		goto A
	}
	if base.F64_lt(l, float64(2.147483648e+09)) == 0 {
		goto A
	}
	ap = base.I32_trunc_sat_f64_s(l)
ax:
	bg = a2 & 1
	bh = a8 + 16
	if a4 <= g {
		goto ay
	}
	aq = 0
	aK = float64(0)
	dg = 195
	if bg != 0 {
		ax = bh
		ay = aq
		aL = aK
		aT = dg
		az = aq
		aA = ap
		aM = aK
		goto d
	}
	bt = bh
	bu = aq
	bH = aK
	bX = dg
	bv = aq
	bw = ap
	bI = aK
B:
	if base.F64_ne(bH, float64(0)) != 0 {
		cE = bt
		aB = bu
		aU = bX
		Z = bv
		bx = bw
		cS = bI
		goto C
	}
	gP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gP
	gQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = gQ
	goto i
e:
	l = base.F64_convert_i32_u(ao)
	goto y
aj:
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(a8+31)>>3))+uint32(_consts[66]))))
	am = int32(*(*uint16)(unsafe.Add(a, uint32(cn<<1)+uint32(_consts[19]))))
	bc = cn * 12
	t = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[20])))
	ej = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[21])))
	if uint32(ej) <= uint32(t) {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[20]))) = t + am
	ek = 0
	el = *(*int32)(unsafe.Add(a, _consts[22]))
	em = 254
	*(*uint8)(unsafe.Add(a, uint32(el+int32(uint32(t)>>4)))) = uint8(em)
	if am == ek {
		ao = t
		goto e
	}
	base.MemoryFill(m, c+t, int32(0), am)
	ao = t
	goto e
aA:
	ao = bb
	goto e
aB:
	ef = 0
	eg = *(*int32)(unsafe.Add(a, _consts[58]))
	*(*int32)(unsafe.Add(a, uint32(r+16))) = eg
	*(*int32)(unsafe.Add(a, uint32(r))) = R
	ge = *(*int64)(unsafe.Add(a, _consts[59]))
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = int64(uint64(ge) >> 20)
	eh = *(*int32)(unsafe.Add(a, _consts[60]))
	ei = Fn1975(m, eh, 33561946, r)
	a = m.M
	Fn1128(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	m.G0 = r + 32
	goto aA
aC:
	*(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[20]))) = s + al
	eb = *(*int32)(unsafe.Add(a, _consts[22]))
	ec = -2
	*(*uint8)(unsafe.Add(a, uint32(eb+int32(uint32(s)>>4)))) = uint8(ec)
	if al == 0 {
		bb = s
		goto k
	}
	ed = 0
	ee = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, ee+s, ed, al)
	bb = s
	goto k
ak:
	d7 = 0
	ga = *(*int64)(unsafe.Add(a, _consts[61]))
	gb = *(*int64)(unsafe.Add(a, _consts[62]))
	cY = ga + gb
	bK = int64(*(*uint32)(unsafe.Add(a, _consts[63])))
	gc = *(*int64)(unsafe.Add(a, _consts[64]))
	if gc < 51 {
		bM = bK
		goto aD
	}
	gd = *(*int64)(unsafe.Add(a, _consts[65]))
	cZ = gd << 1
	c0 = 134217728
	if cZ < c0 {
		goto aE
	}
	bL = c0
aF:
	if bK < bL {
		goto aG
	}
	c1 = bK
aH:
	bM = c1
aD:
	c2 = 134217728
	c3 = int64(*(*uint32)(unsafe.Add(a, _consts[58])))
	if uint64(c3) < uint64(c2) {
		goto aI
	}
	aN = 0
aJ:
	c4 = 1048576
	if uint64(c4) < uint64(aN) {
		goto aK
	}
	c5 = c4
aL:
	if uint64(aN) < uint64(bM) {
		goto aM
	}
	c6 = bM
aN:
	if cY < c6 {
		goto aO
	}
	*(*int64)(unsafe.Add(a, _consts[61])) = 0
	Fn2024(m, cY)
	a = m.M
aO:
	if uint32(R) < 8193 {
		goto aP
	}
	d8 = Fn2025(m, R, 0)
	a = m.M
	bb = d8
	goto k
aE:
	bL = cZ
	goto aF
aG:
	c1 = bL
	goto aH
aI:
	aN = int64(uint64(c2-c3) >> 2)
	goto aJ
aK:
	c5 = aN
	goto aL
aM:
	c6 = c5
	goto aN
aP:
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(R+7)>>3))+uint32(_consts[66]))))
	d9 = Fn2023(m, a9)
	a = m.M
	if d9 == 0 {
		goto aB
	}
	al = int32(*(*uint16)(unsafe.Add(a, uint32(a9<<1)+uint32(_consts[19]))))
	ba = a9 * 12
	s = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[20])))
	ea = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[21])))
	if uint32(ea) <= uint32(s) {
		R = al
		goto z
	}
	goto aC
az:
	en = m.G0
	u = en - 32
	m.G0 = u
	S = am
D:
	eo = *(*int32)(unsafe.Add(a, _consts[24]))
	if eo != 0 {
		goto aQ
	}
	Fn2005(m)
	a = m.M
	goto D
aR:
	ao = bf
	goto e
aS:
	ex = 0
	ey = *(*int32)(unsafe.Add(a, _consts[58]))
	*(*int32)(unsafe.Add(a, uint32(u+16))) = ey
	*(*int32)(unsafe.Add(a, uint32(u))) = S
	gj = *(*int64)(unsafe.Add(a, _consts[59]))
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = int64(uint64(gj) >> 20)
	ez = *(*int32)(unsafe.Add(a, _consts[60]))
	eA = Fn1975(m, ez, 33561946, u)
	a = m.M
	Fn1128(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	m.G0 = u + 32
	goto aR
aT:
	*(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[20]))) = v + an
	et = *(*int32)(unsafe.Add(a, _consts[22]))
	eu = -2
	*(*uint8)(unsafe.Add(a, uint32(et+int32(uint32(v)>>4)))) = uint8(eu)
	if an == 0 {
		bf = v
		goto l
	}
	ev = 0
	ew = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, ew+v, ev, an)
	bf = v
	goto l
aQ:
	ep = 0
	gf = *(*int64)(unsafe.Add(a, _consts[61]))
	gg = *(*int64)(unsafe.Add(a, _consts[62]))
	c7 = gf + gg
	bN = int64(*(*uint32)(unsafe.Add(a, _consts[63])))
	gh = *(*int64)(unsafe.Add(a, _consts[64]))
	if gh < 51 {
		bP = bN
		goto aU
	}
	gi = *(*int64)(unsafe.Add(a, _consts[65]))
	c8 = gi << 1
	c9 = 134217728
	if c8 < c9 {
		goto aV
	}
	bO = c9
aW:
	if bN < bO {
		goto aX
	}
	da = bN
aY:
	bP = da
aU:
	db = 134217728
	dc = int64(*(*uint32)(unsafe.Add(a, _consts[58])))
	if uint64(dc) < uint64(db) {
		goto aZ
	}
	aO = 0
a0:
	dd = 1048576
	if uint64(dd) < uint64(aO) {
		goto a1
	}
	de = dd
a2:
	if uint64(aO) < uint64(bP) {
		goto a3
	}
	df = bP
a4:
	if c7 < df {
		goto a5
	}
	*(*int64)(unsafe.Add(a, _consts[61])) = 0
	Fn2024(m, c7)
	a = m.M
a5:
	if uint32(S) < 8193 {
		goto a6
	}
	eq = Fn2025(m, S, 0)
	a = m.M
	bf = eq
	goto l
aV:
	bO = c8
	goto aW
aX:
	da = bO
	goto aY
aZ:
	aO = int64(uint64(db-dc) >> 2)
	goto a0
a1:
	de = aO
	goto a2
a3:
	df = de
	goto a4
a6:
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(S+7)>>3))+uint32(_consts[66]))))
	er = Fn2023(m, bd)
	a = m.M
	if er == 0 {
		goto aS
	}
	an = int32(*(*uint16)(unsafe.Add(a, uint32(bd<<1)+uint32(_consts[19]))))
	be = bd * 12
	v = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[20])))
	es = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[21])))
	if uint32(es) <= uint32(v) {
		S = an
		goto D
	}
	goto aT
A:
	if base.F64_lt(l, float64(0)) != 0 {
		goto a7
	}
	co = 2147483647
a8:
	if base.F64_ne(l, l) != 0 {
		goto a9
	}
	cp = co
ba:
	ap = cp
	goto ax
a7:
	co = -2147483648
	goto a8
a9:
	cp = 0
	goto ba
C:
	if a5 != 0 {
		goto bb
	}
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = base.F64_convert_i32_u(aZ)
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = 0
	cT = base.F64_convert_i32_s(g)
	cU = base.F64_convert_i32_s(aB)
	if bJ != 195 {
		goto bc
	}
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = cU
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = cT
	dE = 195
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = dE
	aV = 1
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aV
	gR = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = gR
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dE
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aV
	gS = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = gS
	gT = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = gT
	Fn1154(m, b+368, b+64, b+48, b+32)
	a = m.M
	fb = m.ExcPending
	if fb != 0 {
		goto a
	}
bd:
	f6 = *(*float64)(unsafe.Add(a, uint32(b)+368))
	dG = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = cS
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = dG
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = f6
	dH = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = dH
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dH
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dG
	gX = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b))) = gX
	Fn2086(m, b+384, b+16, b)
	a = m.M
	cV = *(*float64)(unsafe.Add(a, uint32(b)+384))
	dI = *(*int64)(unsafe.Add(a, uint32(b)+392))
	if dI&-129 != 67 {
		goto E
	}
	i = base.I32_trunc_sat_f64_u(cV)
	fd = *(*int32)(unsafe.Add(a, _consts[2]))
	if fd != i {
		goto be
	}
	fe = 0
	*(*int32)(unsafe.Add(a, _consts[3])) = fe
be:
	ff = *(*int32)(unsafe.Add(a, _consts[4]))
	if ff != i {
		goto bf
	}
	fg = 0
	*(*int32)(unsafe.Add(a, _consts[5])) = fg
bf:
	fh = *(*int32)(unsafe.Add(a, _consts[6]))
	if fh != i {
		goto bg
	}
	fi = 0
	*(*int32)(unsafe.Add(a, _consts[7])) = fi
bg:
	fj = *(*int32)(unsafe.Add(a, _consts[8]))
	if fj != i {
		goto bh
	}
	fk = 0
	*(*int32)(unsafe.Add(a, _consts[9])) = fk
bh:
	fl = *(*int32)(unsafe.Add(a, _consts[10]))
	if fl != i {
		goto bi
	}
	fm = 0
	*(*int32)(unsafe.Add(a, _consts[11])) = fm
bi:
	fn = *(*int32)(unsafe.Add(a, _consts[12]))
	if fn != i {
		goto bj
	}
	fo = 0
	*(*int32)(unsafe.Add(a, _consts[13])) = fo
bj:
	fp = *(*int32)(unsafe.Add(a, _consts[14]))
	if fp != i {
		goto bk
	}
	fq = 0
	*(*int32)(unsafe.Add(a, _consts[15])) = fq
bk:
	fr = *(*int32)(unsafe.Add(a, _consts[16]))
	if fr != i {
		goto E
	}
	fs = 0
	*(*int32)(unsafe.Add(a, _consts[17])) = fs
E:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dI
	*(*float64)(unsafe.Add(a, uint32(l0))) = cV
	goto i
d:
	*(*int32)(unsafe.Add(a, uint32(ai)+8)) = 0
	bt = ax
	bu = ay
	bH = aL
	bX = aT
	bv = az
	bw = aA
	bI = aM
	goto B
ay:
	cq = a2 & 144
	if cq != 0 {
		goto bl
	}
	cL = float64(0)
bm:
	cr = 4
	cM = float64(0)
	cs = 0
	ct = a4
	j = bh
	bG = cM
	o = 195
	w = cs
	h = cs
	x = ap
	ad = cM
bn:
	gk = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = gk
	gl = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = gl
	gm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = gm
	gn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = gn
	Fn866(m, b+416, b+352, b+336, 2, ct)
	a = m.M
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
	K = *(*float64)(unsafe.Add(a, uint32(b)+416))
	if base.F64_gt(K, float64(-2.147483649e+09)) == 0 {
		goto F
	}
	if base.F64_lt(K, float64(2.147483648e+09)) == 0 {
		goto F
	}
	d = base.I32_trunc_sat_f64_s(K)
bo:
	if d != -1 {
		goto bp
	}
	if bg != 0 {
		ax = j
		ay = w
		aL = bG
		aT = o
		az = h
		aA = x
		aM = ad
		goto d
	}
	bt = j
	bu = w
	bH = bG
	bX = o
	bv = h
	bw = x
	bI = ad
	goto B
bl:
	cL = float64(1)
	goto bm
bq:
	ax = W
	ay = d
	aL = cR
	aT = af
	az = X
	aA = Y
	aM = ae
	goto d
a:
	return
F:
	if base.F64_lt(K, float64(0)) != 0 {
		goto br
	}
	cu = 2147483647
bs:
	if base.F64_ne(K, K) != 0 {
		goto bt
	}
	cv = cu
bu:
	d = cv
	goto bo
br:
	cu = -2147483648
	goto bs
bt:
	cv = 0
	goto bu
bp:
	eC = 0
	bi = *(*int32)(unsafe.Add(a, _consts[76]))
	if a5 == eC {
		goto bv
	}
	bj = bi - w
	cw = bj + h
	bk = cw + q
	if j < bk {
		goto bw
	}
	bs = j
	av = x
G:
	cB = c + av + 4
	if bj == 0 {
		goto bx
	}
	base.MemoryCopy(m, cB+h, p+cr+w, bj)
bx:
	if q == 0 {
		goto by
	}
	base.MemoryCopy(m, cB+cw, O+cr, q)
by:
	W = bs
	af = o
	X = bk
	Y = av
	ae = ad
bz:
	if bg == 0 {
		cE = W
		aB = d
		aU = af
		Z = X
		bx = Y
		cS = ae
		goto C
	}
	if d != bi {
		aw = d
		goto m
	}
	if d < g {
		goto bA
	}
	ax = W
	ay = d
	aL = float64(1)
	aT = af
	az = X
	aA = Y
	aM = ae
	goto d
bv:
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = base.F64_convert_i32_u(aZ)
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = 0
	cN = base.F64_convert_i32_s(bi)
	cO = base.F64_convert_i32_s(w)
	if bJ != 195 {
		goto bB
	}
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = cO
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = cN
	dz = 195
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = dz
	aR = 1
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aR
	gz = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = gz
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = dz
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aR
	gA = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = gA
	gB = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = gB
	Fn1154(m, b+368, b+272, b+256, b+240)
	a = m.M
	e9 = m.ExcPending
	if e9 != 0 {
		goto a
	}
bC:
	f2 = *(*float64)(unsafe.Add(a, uint32(b)+368))
	dB = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = dB
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = f2
	dC = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = dC
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = dC
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = dB
	gF = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = gF
	Fn2086(m, b+384, b+224, b+208)
	a = m.M
	bW = *(*int64)(unsafe.Add(a, uint32(b)+392))
	f3 = *(*float64)(unsafe.Add(a, uint32(b)+384))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = f3
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bW
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bW
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bW
	dD = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = dD
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = dD
	gG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = gG
	gH = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = gH
	Fn2086(m, b+400, b+192, b+176)
	a = m.M
	f4 = *(*float64)(unsafe.Add(a, uint32(b)+400))
	gI = *(*int64)(unsafe.Add(a, uint32(b)+408))
	W = j
	af = gI
	X = h
	Y = x
	ae = f4
	goto bz
bw:
	k = j
bD:
	if k < bk {
		k = k << 1
		goto bD
	}
	cx = k + 8
	if uint32(cx) < 8193 {
		goto bE
	}
	eD = m.G0
	y = eD - 32
	m.G0 = y
	T = cx
H:
	eE = *(*int32)(unsafe.Add(a, _consts[24]))
	if eE != 0 {
		goto bF
	}
	Fn2005(m)
	a = m.M
	goto H
f:
	cz = 2147483647
	if uint32(V) < uint32(cz) {
		goto bG
	}
	au = cz
bH:
	if h == 0 {
		bs = k
		av = au
		goto G
	}
	cA = 4
	base.MemoryCopy(m, c+au+cA, c+x+cA, h)
	bs = k
	av = au
	goto G
bE:
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(k+15)>>3))+uint32(_consts[66]))))
	as = int32(*(*uint16)(unsafe.Add(a, uint32(cy<<1)+uint32(_consts[19]))))
	bo = cy * 12
	A = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[20])))
	eR = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[21])))
	if uint32(eR) <= uint32(A) {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[20]))) = A + as
	eS = 0
	eT = *(*int32)(unsafe.Add(a, _consts[22]))
	eU = 254
	*(*uint8)(unsafe.Add(a, uint32(eT+int32(uint32(A)>>4)))) = uint8(eU)
	if as == eS {
		V = A
		goto f
	}
	base.MemoryFill(m, c+A, int32(0), as)
	V = A
	goto f
bJ:
	V = bn
	goto f
bK:
	eN = 0
	eO = *(*int32)(unsafe.Add(a, _consts[58]))
	*(*int32)(unsafe.Add(a, uint32(y+16))) = eO
	*(*int32)(unsafe.Add(a, uint32(y))) = T
	gt = *(*int64)(unsafe.Add(a, _consts[59]))
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = int64(uint64(gt) >> 20)
	eP = *(*int32)(unsafe.Add(a, _consts[60]))
	eQ = Fn1975(m, eP, 33561946, y)
	a = m.M
	Fn1128(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	m.G0 = y + 32
	goto bJ
bL:
	*(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[20]))) = z + ar
	eJ = *(*int32)(unsafe.Add(a, _consts[22]))
	eK = -2
	*(*uint8)(unsafe.Add(a, uint32(eJ+int32(uint32(z)>>4)))) = uint8(eK)
	if ar == 0 {
		bn = z
		goto n
	}
	eL = 0
	eM = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, eM+z, eL, ar)
	bn = z
	goto n
bF:
	eF = 0
	gp = *(*int64)(unsafe.Add(a, _consts[61]))
	gq = *(*int64)(unsafe.Add(a, _consts[62]))
	dh = gp + gq
	bQ = int64(*(*uint32)(unsafe.Add(a, _consts[63])))
	gr = *(*int64)(unsafe.Add(a, _consts[64]))
	if gr < 51 {
		bS = bQ
		goto bM
	}
	gs = *(*int64)(unsafe.Add(a, _consts[65]))
	di = gs << 1
	dj = 134217728
	if di < dj {
		goto bN
	}
	bR = dj
bO:
	if bQ < bR {
		goto bP
	}
	dk = bQ
bQ:
	bS = dk
bM:
	dl = 134217728
	dm = int64(*(*uint32)(unsafe.Add(a, _consts[58])))
	if uint64(dm) < uint64(dl) {
		goto bR
	}
	aP = 0
bS:
	dn = 1048576
	if uint64(dn) < uint64(aP) {
		goto bT
	}
	do = dn
bU:
	if uint64(aP) < uint64(bS) {
		goto bV
	}
	dp = bS
bW:
	if dh < dp {
		goto bX
	}
	*(*int64)(unsafe.Add(a, _consts[61])) = 0
	Fn2024(m, dh)
	a = m.M
bX:
	if uint32(T) < 8193 {
		goto bY
	}
	eG = Fn2025(m, T, 0)
	a = m.M
	bn = eG
	goto n
bN:
	bR = di
	goto bO
bP:
	dk = bR
	goto bQ
bR:
	aP = int64(uint64(dl-dm) >> 2)
	goto bS
bT:
	do = aP
	goto bU
bV:
	dp = do
	goto bW
bY:
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(T+7)>>3))+uint32(_consts[66]))))
	eH = Fn2023(m, bl)
	a = m.M
	if eH == 0 {
		goto bK
	}
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(bl<<1)+uint32(_consts[19]))))
	bm = bl * 12
	z = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[20])))
	eI = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[21])))
	if uint32(eI) <= uint32(z) {
		T = ar
		goto H
	}
	goto bL
bI:
	eV = m.G0
	B = eV - 32
	m.G0 = B
	U = as
I:
	eW = *(*int32)(unsafe.Add(a, _consts[24]))
	if eW != 0 {
		goto bZ
	}
	Fn2005(m)
	a = m.M
	goto I
b0:
	V = br
	goto f
b1:
	e5 = 0
	e6 = *(*int32)(unsafe.Add(a, _consts[58]))
	*(*int32)(unsafe.Add(a, uint32(B+16))) = e6
	*(*int32)(unsafe.Add(a, uint32(B))) = U
	gy = *(*int64)(unsafe.Add(a, _consts[59]))
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = int64(uint64(gy) >> 20)
	e7 = *(*int32)(unsafe.Add(a, _consts[60]))
	e8 = Fn1975(m, e7, 33561946, B)
	a = m.M
	Fn1128(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	m.G0 = B + 32
	goto b0
b2:
	*(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[20]))) = C + at
	e1 = *(*int32)(unsafe.Add(a, _consts[22]))
	e2 = -2
	*(*uint8)(unsafe.Add(a, uint32(e1+int32(uint32(C)>>4)))) = uint8(e2)
	if at == 0 {
		br = C
		goto o
	}
	e3 = 0
	e4 = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, e4+C, e3, at)
	br = C
	goto o
bZ:
	eX = 0
	gu = *(*int64)(unsafe.Add(a, _consts[61]))
	gv = *(*int64)(unsafe.Add(a, _consts[62]))
	dq = gu + gv
	bT = int64(*(*uint32)(unsafe.Add(a, _consts[63])))
	gw = *(*int64)(unsafe.Add(a, _consts[64]))
	if gw < 51 {
		bV = bT
		goto b3
	}
	gx = *(*int64)(unsafe.Add(a, _consts[65]))
	dr = gx << 1
	ds = 134217728
	if dr < ds {
		goto b4
	}
	bU = ds
b5:
	if bT < bU {
		goto b6
	}
	dt = bT
b7:
	bV = dt
b3:
	du = 134217728
	dv = int64(*(*uint32)(unsafe.Add(a, _consts[58])))
	if uint64(dv) < uint64(du) {
		goto b8
	}
	aQ = 0
b9:
	dw = 1048576
	if uint64(dw) < uint64(aQ) {
		goto ca
	}
	dx = dw
cb:
	if uint64(aQ) < uint64(bV) {
		goto cc
	}
	dy = bV
cd:
	if dq < dy {
		goto ce
	}
	*(*int64)(unsafe.Add(a, _consts[61])) = 0
	Fn2024(m, dq)
	a = m.M
ce:
	if uint32(U) < 8193 {
		goto cf
	}
	eY = Fn2025(m, U, 0)
	a = m.M
	br = eY
	goto o
b4:
	bU = dr
	goto b5
b6:
	dt = bU
	goto b7
b8:
	aQ = int64(uint64(du-dv) >> 2)
	goto b9
ca:
	dx = aQ
	goto cb
cc:
	dy = dx
	goto cd
cf:
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(U+7)>>3))+uint32(_consts[66]))))
	eZ = Fn2023(m, bp)
	a = m.M
	if eZ == 0 {
		goto b1
	}
	at = int32(*(*uint16)(unsafe.Add(a, uint32(bp<<1)+uint32(_consts[19]))))
	bq = bp * 12
	C = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[20])))
	e0 = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[21])))
	if uint32(e0) <= uint32(C) {
		U = at
		goto I
	}
	goto b2
bG:
	au = V
	goto bH
bB:
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = cO
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = cN
	dA = 67
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = dA
	aS = 1
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aS
	gC = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = gC
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = dA
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aS
	gD = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = gD
	gE = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = gE
	Fn1195(m, b+368, b+320, b+304, b+288)
	a = m.M
	fa = m.ExcPending
	if fa != 0 {
		goto a
	}
	goto bC
m:
	cR = float64(1)
	if aw <= g {
		ct = aw
		j = W
		bG = cR
		o = af
		w = d
		h = X
		x = Y
		ad = ae
		goto bn
	}
	goto bq
bA:
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = 1
	cP = base.F64_convert_i32_s(d)
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = cP
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = cL
	if cq != 0 {
		goto cg
	}
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = 1
	cQ = base.F64_add(cP, float64(1))
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = cQ
	n = cQ
ch:
	if base.F64_gt(n, float64(-2.147483649e+09)) == 0 {
		goto J
	}
	if base.F64_lt(n, float64(2.147483648e+09)) == 0 {
		goto J
	}
	aw = base.I32_trunc_sat_f64_s(n)
	goto m
cg:
	gJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = gJ
	gK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = gK
	gL = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = gL
	gM = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = gM
	gN = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = gN
	gO = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = gO
	Fn1101(m, b+384, b+160, b+144, b+128)
	a = m.M
	f5 = *(*float64)(unsafe.Add(a, uint32(b)+384))
	n = f5
	goto ch
J:
	if base.F64_lt(n, float64(0)) != 0 {
		goto ci
	}
	cC = 2147483647
cj:
	if base.F64_ne(n, n) != 0 {
		goto ck
	}
	cD = cC
cl:
	aw = cD
	goto m
ci:
	cC = -2147483648
	goto cj
ck:
	cD = 0
	goto cl
bb:
	by = g - aB
	aC = Z + by
	if cE < aC {
		goto cm
	}
	aH = bx
K:
	cJ = c + aH
	if by == 0 {
		goto cn
	}
	cK = 4
	base.MemoryCopy(m, cJ+Z+cK, p+aB+cK, by)
cn:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_s(aH)
	*(*int32)(unsafe.Add(a, uint32(cJ))) = aC
	goto i
bc:
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = cU
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = cT
	dF = 67
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = dF
	aW = 1
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aW
	gU = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = gU
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = dF
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aW
	gV = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = gV
	gW = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = gW
	Fn1195(m, b+368, b+112, b+96, b+80)
	a = m.M
	fc = m.ExcPending
	if fc != 0 {
		goto a
	}
	goto bd
cm:
	cF = aC + 8
	if uint32(cF) < 8193 {
		goto co
	}
	ft = m.G0
	D = ft - 32
	m.G0 = D
	aa = cF
L:
	fu = *(*int32)(unsafe.Add(a, _consts[24]))
	if fu != 0 {
		goto cp
	}
	Fn2005(m)
	a = m.M
	goto L
g:
	cH = 2147483647
	if uint32(ac) < uint32(cH) {
		goto cq
	}
	aG = cH
cr:
	if Z == 0 {
		aH = aG
		goto K
	}
	cI = 4
	base.MemoryCopy(m, c+aG+cI, c+bx+cI, Z)
	aH = aG
	goto K
co:
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aC+15)>>3))+uint32(_consts[66]))))
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(cG<<1)+uint32(_consts[19]))))
	bC = cG * 12
	F = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[20])))
	fH = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[21])))
	if uint32(fH) <= uint32(F) {
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[20]))) = F + aE
	fI = 0
	fJ = *(*int32)(unsafe.Add(a, _consts[22]))
	fK = 254
	*(*uint8)(unsafe.Add(a, uint32(fJ+int32(uint32(F)>>4)))) = uint8(fK)
	if aE == fI {
		ac = F
		goto g
	}
	base.MemoryFill(m, c+F, int32(0), aE)
	ac = F
	goto g
ct:
	ac = bB
	goto g
cu:
	fD = 0
	fE = *(*int32)(unsafe.Add(a, _consts[58]))
	*(*int32)(unsafe.Add(a, uint32(D+16))) = fE
	*(*int32)(unsafe.Add(a, uint32(D))) = aa
	g2 = *(*int64)(unsafe.Add(a, _consts[59]))
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = int64(uint64(g2) >> 20)
	fF = *(*int32)(unsafe.Add(a, _consts[60]))
	fG = Fn1975(m, fF, 33561946, D)
	a = m.M
	Fn1128(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	m.G0 = D + 32
	goto ct
cv:
	*(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[20]))) = E + aD
	fz = *(*int32)(unsafe.Add(a, _consts[22]))
	fA = -2
	*(*uint8)(unsafe.Add(a, uint32(fz+int32(uint32(E)>>4)))) = uint8(fA)
	if aD == 0 {
		bB = E
		goto p
	}
	fB = 0
	fC = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, fC+E, fB, aD)
	bB = E
	goto p
cp:
	fv = 0
	gY = *(*int64)(unsafe.Add(a, _consts[61]))
	gZ = *(*int64)(unsafe.Add(a, _consts[62]))
	dJ = gY + gZ
	bY = int64(*(*uint32)(unsafe.Add(a, _consts[63])))
	g0 = *(*int64)(unsafe.Add(a, _consts[64]))
	if g0 < 51 {
		b0 = bY
		goto cw
	}
	g1 = *(*int64)(unsafe.Add(a, _consts[65]))
	dK = g1 << 1
	dL = 134217728
	if dK < dL {
		goto cx
	}
	bZ = dL
cy:
	if bY < bZ {
		goto cz
	}
	dM = bY
cA:
	b0 = dM
cw:
	dN = 134217728
	dO = int64(*(*uint32)(unsafe.Add(a, _consts[58])))
	if uint64(dO) < uint64(dN) {
		goto cB
	}
	aX = 0
cC:
	dP = 1048576
	if uint64(dP) < uint64(aX) {
		goto cD
	}
	dQ = dP
cE:
	if uint64(aX) < uint64(b0) {
		goto cF
	}
	dR = b0
cG:
	if dJ < dR {
		goto cH
	}
	*(*int64)(unsafe.Add(a, _consts[61])) = 0
	Fn2024(m, dJ)
	a = m.M
cH:
	if uint32(aa) < 8193 {
		goto cI
	}
	fw = Fn2025(m, aa, 0)
	a = m.M
	bB = fw
	goto p
cx:
	bZ = dK
	goto cy
cz:
	dM = bZ
	goto cA
cB:
	aX = int64(uint64(dN-dO) >> 2)
	goto cC
cD:
	dQ = aX
	goto cE
cF:
	dR = dQ
	goto cG
cI:
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aa+7)>>3))+uint32(_consts[66]))))
	fx = Fn2023(m, bz)
	a = m.M
	if fx == 0 {
		goto cu
	}
	aD = int32(*(*uint16)(unsafe.Add(a, uint32(bz<<1)+uint32(_consts[19]))))
	bA = bz * 12
	E = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[20])))
	fy = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[21])))
	if uint32(fy) <= uint32(E) {
		aa = aD
		goto L
	}
	goto cv
cs:
	fL = m.G0
	G = fL - 32
	m.G0 = G
	ab = aE
M:
	fM = *(*int32)(unsafe.Add(a, _consts[24]))
	if fM != 0 {
		goto cJ
	}
	Fn2005(m)
	a = m.M
	goto M
cK:
	ac = bF
	goto g
cL:
	fV = 0
	fW = *(*int32)(unsafe.Add(a, _consts[58]))
	*(*int32)(unsafe.Add(a, uint32(G+16))) = fW
	*(*int32)(unsafe.Add(a, uint32(G))) = ab
	g7 = *(*int64)(unsafe.Add(a, _consts[59]))
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = int64(uint64(g7) >> 20)
	fX = *(*int32)(unsafe.Add(a, _consts[60]))
	fY = Fn1975(m, fX, 33561946, G)
	a = m.M
	Fn1128(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	m.G0 = G + 32
	goto cK
cM:
	*(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[20]))) = H + aF
	fR = *(*int32)(unsafe.Add(a, _consts[22]))
	fS = -2
	*(*uint8)(unsafe.Add(a, uint32(fR+int32(uint32(H)>>4)))) = uint8(fS)
	if aF == 0 {
		bF = H
		goto q
	}
	fT = 0
	fU = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, fU+H, fT, aF)
	bF = H
	goto q
cJ:
	fN = 0
	g3 = *(*int64)(unsafe.Add(a, _consts[61]))
	g4 = *(*int64)(unsafe.Add(a, _consts[62]))
	dS = g3 + g4
	b1 = int64(*(*uint32)(unsafe.Add(a, _consts[63])))
	g5 = *(*int64)(unsafe.Add(a, _consts[64]))
	if g5 < 51 {
		b3 = b1
		goto cN
	}
	g6 = *(*int64)(unsafe.Add(a, _consts[65]))
	dT = g6 << 1
	dU = 134217728
	if dT < dU {
		goto cO
	}
	b2 = dU
cP:
	if b1 < b2 {
		goto cQ
	}
	dV = b1
cR:
	b3 = dV
cN:
	dW = 134217728
	dX = int64(*(*uint32)(unsafe.Add(a, _consts[58])))
	if uint64(dX) < uint64(dW) {
		goto cS
	}
	aY = 0
cT:
	dY = 1048576
	if uint64(dY) < uint64(aY) {
		goto cU
	}
	dZ = dY
cV:
	if uint64(aY) < uint64(b3) {
		goto cW
	}
	d0 = b3
cX:
	if dS < d0 {
		goto cY
	}
	*(*int64)(unsafe.Add(a, _consts[61])) = 0
	Fn2024(m, dS)
	a = m.M
cY:
	if uint32(ab) < 8193 {
		goto cZ
	}
	fO = Fn2025(m, ab, 0)
	a = m.M
	bF = fO
	goto q
cO:
	b2 = dT
	goto cP
cQ:
	dV = b2
	goto cR
cS:
	aY = int64(uint64(dW-dX) >> 2)
	goto cT
cU:
	dZ = aY
	goto cV
cW:
	d0 = dZ
	goto cX
cZ:
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ab+7)>>3))+uint32(_consts[66]))))
	fP = Fn2023(m, bD)
	a = m.M
	if fP == 0 {
		goto cL
	}
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(bD<<1)+uint32(_consts[19]))))
	bE = bD * 12
	H = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[20])))
	fQ = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[21])))
	if uint32(fQ) <= uint32(H) {
		ab = aF
		goto M
	}
	goto cM
cq:
	aG = ac
	goto cr
}
func Fn958(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var t, cs, b, aE, ct, cu, cv, aF, D, W, aG, n, E, X, aH, aI int32
	var aJ, aK, Y, aL, Z, u, aM, aN, aO, aP, F, aa, v, aQ, aR, aS int32
	var ab, ac, aT, aU, aV, aW, aX, cw, ad, G, aY, aZ, cx, a0, H, ae int32
	var cy, a1, af, a2, a3, w, a4, a5, i, c, e, o, I, cz, ag, x int32
	var a6, a7, a8, a9, J, ba, cA, cB, bb, bc, y, ah, cC, bd, cD, be int32
	var bf, cE, bg, K, cF, ai, aj, L, bh, bi, cG, N, ak, O, cH, bj int32
	var z, bk, bl, cI, bm, bn, cJ, bo, al, cK, cL, bp, am, bq, br, A int32
	var bs, cM, cN, an, ao, ap, cO, bt, cP, p, cQ, bu, bv, bw, cR, cS int32
	var cT, P, aq, cU, cV, bx, by, bz, bA, bB, bC, Q, cW, ar, as, cX int32
	var bD, bE, cY, R, bF, cZ, bG, bH, c0, bI, d, bJ, bK, S, bL, bM int32
	var T, bN, c1, at, c2, c3, c4, U, c5, c6, c7, c8, c9, da, db, dc int32
	var f, dd, B, q, bO, de, j, bP, au, bQ, bR, bS, df, dg, dh, di int32
	var dj, dk, dl, dm, dn, g, k, r, do, dp, dq, bT, dr, bU, bV, bW int32
	var bX, ds, dt, bY, du, dv, dw, bZ, b0, b1, b2, b3, dx, dy, dz, b4 int32
	var b5, dA, b6, b7, dB, dC, dD, b8, dE, dF, av, dG, dH, dI, aw, dJ int32
	var dK, b9, dL, dM, dN, dO, dP, ca, cb, dQ, cc, cd, dR, dS, dT, ce int32
	var dU, dV, ax, dW, dX, dY, ay, dZ, d0, cf, d1, d2, d3, d4, d5 int32
	var cg, d6, d7, d8, d9, ea, eb, az, ec, aA, l, ch, ed, ee, ef, eg int64
	var ci, cj, eh, ei, ck, ej, ek, el, cl, em, en, cm, eo, ep, aB, eq int64
	var er, es, et, eu, ev, ew, ex, ey, ez, eA, eB, cn int64
	var eC, h, aC, eD, C, s, eE, eF, co, cp, cq, cr, aD, eG, V float64
	_, _, _ = dc, dl, dp
	t = l5
	cs = m.G0
	b = cs - 320
	m.G0 = b
	cg = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	aE = base.I32_wrap_i64(cg)
	if aE == 7 {
		aA = cg
		goto v
	}
	if aE != 36 {
		goto w
	}
	d6 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d9
	Fn960(m, b+256, b+240, b+224)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto c
	}
	cu = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if cu != 0 {
		goto k
	}
	eC = *(*float64)(unsafe.Add(a, uint32(b)+256))
	if base.I32_trunc_sat_f64_u(eC) != 0 {
		goto k
	}
w:
	ea = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = eb
	Fn662(m, b+304, b+208)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto c
	}
	az = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = az
	ec = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(l1))) = ec
	if base.I32_wrap_i64(az) != 7 {
		goto b
	}
	aA = az
v:
	h = *(*float64)(unsafe.Add(a, uint32(l2)))
	aF = 0
	l = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	D = base.I32_wrap_i64(l)
	if D == 5 {
		i = aF
		goto l
	}
	W = base.I32_trunc_sat_f64_u(h)
	aG = 2147483647
	if uint32(W) < uint32(aG) {
		goto x
	}
	n = aG
y:
	E = *(*int32)(unsafe.Add(a, _consts[1]))
	X = *(*int32)(unsafe.Add(a, uint32(E+W)))
	if D != 67 {
		goto z
	}
	aH = 1
	aI = X << (uint(aH) % 32)
	if aH <= aI {
		goto A
	}
	w = 374761393
h:
	a4 = (int32(uint32(w)>>15) ^ w) * -2048144777
	a5 = (int32(uint32(a4)>>13) ^ a4) * -1028477379
	i = int32(uint32(a5)>>16) ^ a5
l:
	aC = *(*float64)(unsafe.Add(a, uint32(l1)))
	c = base.I32_trunc_sat_f64_u(aC)
	if c == 0 {
		d = aF
		goto a
	}
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	o = e + c
	I = int32(*(*uint16)(unsafe.Add(a, uint32(o)+6)))
	if I != 0 {
		goto B
	}
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aA
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = aC
	cz = *(*int32)(unsafe.Add(a, uint32(o)))
	ag = cz * 20
	x = *(*int32)(unsafe.Add(a, uint32(o)+12))
	a6 = ag + x
	if D != 5 {
		goto C
	}
	if ag < 1 {
		goto f
	}
	a7 = base.I32_trunc_sat_f64_u(h)
	a8 = 2147483647
	if uint32(a7) < uint32(a8) {
		goto D
	}
	a9 = a8
E:
	J = x
F:
	ba = e + J
	cA = *(*int32)(unsafe.Add(a, uint32(ba+4)))
	if cA != a9 {
		goto G
	}
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(ba+18))))
	if cB&255 == 5 {
		p = J
		goto e
	}
G:
	bb = J + 20
	if bb < a6 {
		J = bb
		goto F
	}
f:
	d = 0
a:
	eE = *(*float64)(unsafe.Add(a, uint32(l4)))
	bJ = base.I32_trunc_sat_f64_u(eE)
	bK = 2147483647
	if uint32(bJ) < uint32(bK) {
		goto H
	}
	S = bK
I:
	eF = *(*float64)(unsafe.Add(a, uint32(l3)))
	bL = base.I32_trunc_sat_f64_u(eF)
	bM = 2147483647
	if uint32(bL) < uint32(bM) {
		goto J
	}
	T = bM
K:
	if d != 0 {
		goto L
	}
	el = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = el
	cl = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cl
	bN = base.I32_wrap_i64(cl)
	if bN == 7 {
		goto m
	}
	if bN != 33 {
		goto M
	}
	em = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = em
	en = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = en
	Fn791(m, b+304, b+64)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto c
	}
	cm = *(*int64)(unsafe.Add(a, uint32(b)+312))
	if 1 < uint64(cm+-1) {
		goto N
	}
	co = *(*float64)(unsafe.Add(a, uint32(b)+304))
	cp = float64(0)
	V = base.F64_convert_i32_u(base.F64_gt(co, cp) | base.F64_lt(co, cp) ^ 1)
i:
	if base.F64_ne(V, float64(0)) != 0 {
		goto O
	}
P:
	es = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = es
	et = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ev
	c9 = *(*int32)(unsafe.Add(a, _consts[1]))
	da = Fn719(m, b+16, b, i, t)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto c
	}
	g = c9
	k = da
n:
	r = g + c
	do = int32(*(*uint8)(unsafe.Add(a, uint32(r)+4)))
	if do&16 == 0 {
		goto Q
	}
	dp = 0
	dq = *(*int32)(unsafe.Add(a, _consts[75]))
	*(*int32)(unsafe.Add(a, _consts[75])) = dq + 1
Q:
	bT = *(*int32)(unsafe.Add(a, uint32(r)+12))
	dr = int32(*(*uint16)(unsafe.Add(a, uint32(r)+6)))
	if dr != 0 {
		goto R
	}
	bU = g + k*20 + bT
	*(*int32)(unsafe.Add(a, uint32(bU+12))) = S
	*(*int32)(unsafe.Add(a, uint32(bU+8))) = T
S:
	du = *(*int32)(unsafe.Add(a, uint32(r)+12))
	bZ = g + du
	b0 = 20
T:
	b1 = *(*int32)(unsafe.Add(a, uint32(bZ+b0*k)))
	b2 = 3
	b3 = int32(uint32(b1)>>(uint(b2)%32)) & 252
	dx = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[77]))) = int32(int64(int32(1)<<(uint(b1)%32)) | int64(dx))
	dy = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if uint32(dy) < uint32(b2) {
		goto d
	}
	if c == 0 {
		goto d
	}
	dz = 0
	b4 = *(*int32)(unsafe.Add(a, _consts[24]))
	if b4 == dz {
		goto d
	}
	b5 = int32(uint32(c) >> 4)
	if uint32(c) < uint32(b4) {
		goto U
	}
	dA = *(*int32)(unsafe.Add(a, _consts[25]))
	b6 = int32(uint32(c) >> 5)
	b7 = dA + b6&134217472 + b6&224
	ey = *(*int64)(unsafe.Add(a, uint32(b7)))
	ez = *(*int64)(unsafe.Add(a, uint32(b7)+16))
	if ey&(int64(1)<<(uint(base.I64_extend_i32_u(b5))%64))&(ez^-1) == 0 {
		goto V
	}
U:
	dB = *(*int32)(unsafe.Add(a, _consts[26]))
	dC = 1
	*(*uint8)(unsafe.Add(a, uint32(dB+int32(uint32(c)>>9)))) = uint8(dC)
V:
	dD = *(*int32)(unsafe.Add(a, _consts[22]))
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(dD+b5))))
	if b8 == 7 {
		goto d
	}
	if b8 == 246 {
		goto d
	}
	dE = 7
	dF = *(*int32)(unsafe.Add(a, _consts[78]))
	av = int32(uint32(c) >> 13)
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(dF+av))))
	switch dG + -1 {
	case 0:
		goto W
	case 1:
		goto X
	default:
	}
d:
	dO = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if uint32(dO) < 3 {
		goto b
	}
	if c == 0 {
		goto b
	}
	dP = 0
	ca = *(*int32)(unsafe.Add(a, _consts[24]))
	if ca == dP {
		goto b
	}
	cb = int32(uint32(c) >> 4)
	if uint32(c) < uint32(ca) {
		goto Y
	}
	dQ = *(*int32)(unsafe.Add(a, _consts[25]))
	cc = int32(uint32(c) >> 5)
	cd = dQ + cc&134217472 + cc&224
	eA = *(*int64)(unsafe.Add(a, uint32(cd)))
	eB = *(*int64)(unsafe.Add(a, uint32(cd)+16))
	if eA&(int64(1)<<(uint(base.I64_extend_i32_u(cb))%64))&(eB^-1) == 0 {
		goto Z
	}
Y:
	dR = *(*int32)(unsafe.Add(a, _consts[26]))
	dS = 1
	*(*uint8)(unsafe.Add(a, uint32(dR+int32(uint32(c)>>9)))) = uint8(dS)
Z:
	dT = *(*int32)(unsafe.Add(a, _consts[22]))
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(dT+cb))))
	if ce == 7 {
		goto b
	}
	if ce == 246 {
		goto b
	}
	dU = 7
	dV = *(*int32)(unsafe.Add(a, _consts[78]))
	ax = int32(uint32(c) >> 13)
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(dV+ax))))
	switch dW + -1 {
	case 0:
		goto aa
	case 1:
		goto ab
	default:
	}
b:
	cn = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cn
	*(*int64)(unsafe.Add(a, uint32(l0))) = cn
	m.G0 = b + 320
	return
g:
	Fn2001(m, 42, 6840)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
O:
	Fn2001(m, 42, 6872)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	ad = X + n
	if X < 4 {
		H = n
		ae = 374761393
		goto ac
	}
	G = n
	aY = 374761393
ad:
	aZ = G + 4
	cx = *(*int32)(unsafe.Add(a, uint32(E+4+G)))
	a0 = base.I32_rotl(cx*-1028477379+aY, int32(17)) * 668265263
	if G+8 <= ad {
		G = aZ
		aY = a0
		goto ad
	}
	H = aZ
	ae = a0
ac:
	if ad == H {
		af = ae
		goto ae
	}
	cy = *(*int32)(unsafe.Add(a, uint32(E+H)+4))
	a1 = -1
	af = base.I32_rotl(cy&int32(int64(a1<<(uint((ad-H)<<3)%32))^int64(a1))*-1028477379+ae, int32(17)) * 668265263
ae:
	a2 = (int32(uint32(af)>>15) ^ af) * -2048144777
	a3 = (int32(uint32(a2)>>13) ^ a2) * -1028477379
	i = int32(uint32(a3)>>16) ^ a3
	goto l
k:
	Fn2001(m, 42, 6840)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	return
x:
	n = W
	goto y
A:
	aJ = aI + n
	aK = 0
	Y = aK
	aL = aK
	Z = 374761393
	u = n + 2
af:
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(E+u+2))))
	aN = int32(int64(aM&255<<(uint(Y)%32)) | int64(aL))
	aO = Y + 8
	if aO != 32 {
		F = aO
		aa = aN
		v = Z
		goto ag
	}
	aP = 0
	F = aP
	aa = aP
	v = base.I32_rotl(aN*-1028477379+Z, int32(17)) * 668265263
ag:
	aQ = int32(uint32(aM) >> 8)
	if aQ == 0 {
		ab = F
		ac = aa
		goto ah
	}
	aR = int32(int64(aQ<<(uint(F)%32)) | int64(aa))
	aS = F + 8
	if aS == 32 {
		goto ai
	}
	ab = aS
	ac = aR
ah:
	if aJ <= u {
		goto aj
	}
	aV = ab
	aW = ac
	aX = v
ak:
	Y = aV
	aL = aW
	Z = aX
	u = u + 2
	goto af
aj:
	if ab == 0 {
		w = v
		goto h
	}
	w = base.I32_rotl(ac*-1028477379+v, int32(17)) * 668265263
	goto h
ai:
	aT = base.I32_rotl(aR*-1028477379+v, int32(17)) * 668265263
	aU = 0
	if u < aJ {
		aV = aU
		aW = aU
		aX = aT
		goto ak
	}
	w = aT
	goto h
B:
	if D != 5 {
		goto al
	}
	bw = int32(*(*uint16)(unsafe.Add(a, uint32(o))))
	if bw != 0 {
		goto am
	}
	d = 0
	goto a
e:
	if p != 0 {
		goto an
	}
	d = 0
	goto a
C:
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	if bc&8 != 0 {
		goto ao
	}
	if ag < 1 {
		goto f
	}
	y = x
ap:
	ah = e + y
	cC = *(*int32)(unsafe.Add(a, uint32(ah)))
	if cC != i {
		goto aq
	}
	bd = *(*int32)(unsafe.Add(a, uint32(ah+4)))
	if bd == base.I32_trunc_sat_f64_u(h) {
		p = y
		goto e
	}
	ch = int64(*(*uint8)(unsafe.Add(a, uint32(ah+18))))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = base.F64_convert_i32_s(bd)
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ch
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ch
	ed = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ee
	cD = Fn2093(m, b+112, b+96)
	a = m.M
	if cD != 0 {
		p = y
		goto e
	}
aq:
	be = y + 20
	if be < a6 {
		y = be
		goto ap
	}
	goto f
D:
	a9 = a7
	goto E
ao:
	if bc&32 == 0 {
		goto ar
	}
	ef = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = eg
	bf = b + 304
	cE = 0
	bg = *(*int32)(unsafe.Add(a, _consts[1]))
	eD = *(*float64)(unsafe.Add(a, uint32(b+160)))
	K = bg + base.I32_trunc_sat_f64_u(eD)
	cF = *(*int32)(unsafe.Add(a, uint32(K)+12))
	ai = bg + cF
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+19)))
	L = aj & 31
	bh = *(*int32)(unsafe.Add(a, uint32(K)))
	bi = int32(1) << (uint(aj) % 32)
	if bi < 16 {
		N = cE
		goto o
	}
	if 15 < uint32(L) {
		goto as
	}
	C = base.F64_convert_i32_u(int32(5) << (uint(L) % 32))
at:
	if base.F64_gt(C, float64(-2.147483649e+09)) == 0 {
		goto p
	}
	if base.F64_lt(C, float64(2.147483648e+09)) == 0 {
		goto p
	}
	N = base.I32_trunc_sat_f64_s(C)
o:
	ak = int32(int64(ai) + int64(int32(20)<<(uint(aj)%32)))
	if N == 0 {
		goto au
	}
	base.MemoryFill(m, ak, int32(0), N)
au:
	if bh < 1 {
		goto av
	}
	O = 0
aw:
	cH = *(*int32)(unsafe.Add(a, uint32(ai+O*20)))
	bj = cH
ax:
	z = bj & int32(int64(int32(2)<<(uint(L)%32))+int64(int32(-1)))
	if bi < 32769 {
		goto ay
	}
	bk = 2
	bl = ak + int32(uint32(z)>>(uint(bk)%32))*20 + z<<(uint(bk)%32)&12
	cI = *(*int32)(unsafe.Add(a, uint32(bl)))
	if cI != 0 {
		goto q
	}
	bm = O + 1
	*(*int32)(unsafe.Add(a, uint32(bl))) = bm
	al = bm
az:
	if al != bh {
		O = al
		goto aw
	}
av:
	ci = 0
	*(*int64)(unsafe.Add(a, uint32(bf))) = ci
	*(*int64)(unsafe.Add(a, uint32(bf)+8)) = ci
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(K)+4)))
	cL = cK & 223
	*(*uint8)(unsafe.Add(a, uint32(K)+4)) = uint8(cL)
ar:
	bp = e + x
	am = int32(*(*uint8)(unsafe.Add(a, uint32(bp)+19)))
	bq = int32(int64(bp) + int64(int32(20)<<(uint(am)%32)))
	br = i
aA:
	A = br & int32(int64(int32(2)<<(uint(am)%32))+int64(int32(-1)))
	if int32(1)<<(uint(am)%32) < 32769 {
		goto aB
	}
	bs = 2
	cM = *(*int32)(unsafe.Add(a, uint32(bq+int32(uint32(A)>>(uint(bs)%32))*20+A<<(uint(bs)%32)&12)))
	an = cM
aC:
	if an == 0 {
		goto f
	}
	ao = x + -20 + an*20
	ap = e + ao
	cO = *(*int32)(unsafe.Add(a, uint32(ap)))
	if cO != i {
		goto aD
	}
	bt = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	if bt == base.I32_trunc_sat_f64_u(h) {
		p = ao
		goto e
	}
	cj = int64(*(*uint8)(unsafe.Add(a, uint32(ap)+18)))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = base.F64_convert_i32_s(bt)
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cj
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cj
	eh = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ei
	cP = Fn2093(m, b+144, b+128)
	a = m.M
	if cP != 0 {
		p = ao
		goto e
	}
aD:
	br = A + 1
	goto aA
p:
	cG = Fn1990(m, C)
	a = m.M
	N = cG
	goto o
as:
	C = base.F64_convert_i32_s(int32(10) << (uint(L) % 32))
	goto at
aE:
	bo = O + 1
	*(*uint16)(unsafe.Add(a, uint32(bn))) = uint16(bo)
	al = bo
	goto az
q:
	bj = z + 1
	goto ax
ay:
	bn = ak + z>>3*20 + z<<1&14
	cJ = int32(*(*uint16)(unsafe.Add(a, uint32(bn))))
	if cJ == 0 {
		goto aE
	}
	goto q
aB:
	cN = int32(*(*uint16)(unsafe.Add(a, uint32(bq+A>>3*20+A<<1&14))))
	an = cN
	goto aC
an:
	cQ = *(*int32)(unsafe.Add(a, uint32(o)+12))
	s = base.F64_add(base.F64_div(base.F64_convert_i32_s(p-cQ), float64(20)), float64(1))
	if base.F64_gt(s, float64(-2.147483649e+09)) == 0 {
		goto aF
	}
	if base.F64_lt(s, float64(2.147483648e+09)) != 0 {
		d = base.I32_trunc_sat_f64_s(s)
		goto a
	}
aF:
	if base.F64_lt(s, float64(0)) != 0 {
		goto aG
	}
	bu = 2147483647
aH:
	if base.F64_ne(s, s) != 0 {
		goto aI
	}
	bv = bu
aJ:
	d = bv
	goto a
aG:
	bu = -2147483648
	goto aH
aI:
	bv = 0
	goto aJ
aK:
	d = aq + 1
	goto a
al:
	if I != 1 {
		goto aL
	}
	d = 0
	goto a
am:
	cR = 0
	cS = *(*int32)(unsafe.Add(a, _consts[79]))
	cT = *(*int32)(unsafe.Add(a, uint32(e+cS+I*24)+8))
	P = cT + e + 17
	aq = cR
aM:
	cU = *(*int32)(unsafe.Add(a, uint32(P+-5)))
	if cU != base.I32_trunc_sat_f64_u(h) {
		goto aN
	}
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if cV&255 == 5 {
		goto aK
	}
aN:
	bx = aq + 1
	if bw != bx {
		P = P + 12
		aq = bx
		goto aM
	}
	d = 0
	goto a
aL:
	by = 0
	bz = *(*int32)(unsafe.Add(a, _consts[79]))
	bA = I * 24
	bB = bz + bA
	bC = e + bB
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(bC)+6)))
	if 11 < uint32(Q) {
		goto aO
	}
	if Q == 0 {
		d = by
		goto a
	}
	cW = *(*int32)(unsafe.Add(a, uint32(bC)+8))
	ar = e + cW + 8
	as = 0
aP:
	cX = *(*int32)(unsafe.Add(a, uint32(ar)))
	if cX == i {
		goto aQ
	}
	bD = as + 1
	if Q != bD {
		ar = ar + 12
		as = bD
		goto aP
	}
	d = 0
	goto a
r:
	cZ = *(*int32)(unsafe.Add(a, uint32(e+bF+bA)+8))
	bG = e + cZ + R*12
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	if bH != base.I32_trunc_sat_f64_u(h) {
		goto aR
	}
	d = R
	goto a
aQ:
	R = as + 1
	bF = bz
	goto r
aO:
	bE = Fn1188(m, bB, Q, i)
	a = m.M
	if bE == 0 {
		d = by
		goto a
	}
	cY = *(*int32)(unsafe.Add(a, _consts[79]))
	R = bE
	bF = cY
	goto r
aR:
	ck = int64(*(*uint8)(unsafe.Add(a, uint32(bG+5))))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = base.F64_convert_i32_s(bH)
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ck
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ck
	ej = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ek
	c0 = Fn2093(m, b+192, b+176)
	a = m.M
	if c0 != 0 {
		goto aS
	}
	bI = 0
aT:
	d = bI
	goto a
aS:
	bI = R
	goto aT
H:
	S = bJ
	goto I
J:
	T = bL
	goto K
L:
	dc = 0
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	dd = *(*int32)(unsafe.Add(a, _consts[79]))
	B = f + c
	q = int32(*(*uint16)(unsafe.Add(a, uint32(B)+6)))
	if q != 0 {
		goto aU
	}
	bO = B + 12
aV:
	de = *(*int32)(unsafe.Add(a, uint32(bO)))
	j = d + -1
	if q != 0 {
		goto aW
	}
	bP = 20
aX:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(f+de+j*bP+16))))
	if au&2 != 0 {
		goto s
	}
	if au&5 != t&7 {
		goto g
	}
	if au&8 != 0 {
		goto s
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if q != 0 {
		goto aY
	}
	bR = j*20 + 8
aZ:
	bS = bR + f
	df = *(*int32)(unsafe.Add(a, uint32(bS+bQ)+4))
	if df != S {
		goto g
	}
	dg = *(*int32)(unsafe.Add(a, uint32(bS+bQ)))
	if dg != T {
		goto g
	}
	if t&8 != 0 {
		goto g
	}
s:
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aA
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = aC
	if q == 0 {
		goto a0
	}
	dh = *(*int32)(unsafe.Add(a, _consts[79]))
	di = *(*int32)(unsafe.Add(a, uint32(f+dh+q*24)+8))
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(f+di+j*12+16))))
	if t == dj {
		g = f
		k = j
		goto n
	}
	ew = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ex
	Fn721(m, b+304, b+80)
	a = m.M
a0:
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(B)+4)))
	if dk&16 == 0 {
		goto a1
	}
	dl = 0
	dm = *(*int32)(unsafe.Add(a, _consts[75]))
	*(*int32)(unsafe.Add(a, _consts[75])) = dm + 1
a1:
	dn = *(*int32)(unsafe.Add(a, uint32(B)+12))
	*(*uint8)(unsafe.Add(a, uint32(f+dn+j*20)+16)) = uint8(t)
	g = f
	k = j
	goto n
m:
	c7 = *(*int32)(unsafe.Add(a, _consts[1]))
	eG = *(*float64)(unsafe.Add(a, uint32(b)+288))
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(c7+base.I32_trunc_sat_f64_u(eG))+4)))
	V = base.F64_convert_i32_u(c8 & 1)
	goto i
M:
	eq = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = er
	Fn662(m, b+288, b+32)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto c
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if c6 != 7 {
		goto P
	}
	goto m
N:
	if base.B2i32(cm == 0) != 0 {
		V = base.F64_convert_i32_u(int32(1))
		goto i
	}
	eo = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ep
	at = b + 48
	aB = *(*int64)(unsafe.Add(a, uint32(at)+8))
	if aB != 1 {
		goto a2
	}
	cq = *(*float64)(unsafe.Add(a, uint32(at)))
	cr = float64(0)
	U = base.F64_gt(cq, cr) | base.F64_lt(cq, cr)
j:
	V = base.F64_convert_i32_u(base.B2i32(U == 0))
	goto i
a2:
	aD = *(*float64)(unsafe.Add(a, uint32(at)))
	if aB&-129 == 67 {
		c2 = 0
		c3 = *(*int32)(unsafe.Add(a, _consts[1]))
		c4 = *(*int32)(unsafe.Add(a, uint32(c3+base.I32_trunc_sat_f64_u(aD))))
		U = base.B2i32(c4 != c2)
		goto j
	}
	if aB == 4 {
		U = base.F64_ne(aD, float64(0))
		goto j
	}
	U = base.B2i32(base.I32_trunc_sat_f64_u(aD) != 0)
	goto j
aU:
	bO = f + dd + q*24 + 8
	goto aV
aW:
	bP = 12
	goto aX
aY:
	bR = j<<3 + j&-8 + 8
	goto aZ
a3:
	dv = *(*int32)(unsafe.Add(a, _consts[79]))
	dw = *(*int32)(unsafe.Add(a, uint32(g+dv+bY*24)+8))
	bZ = g + dw + 8
	b0 = bV
	goto T
R:
	bV = 12
	bW = k << 3
	bX = g + bW + k&-8 + bT
	*(*int32)(unsafe.Add(a, uint32(bX+bV))) = S
	*(*int32)(unsafe.Add(a, uint32(bX+8))) = T
	ds = *(*int32)(unsafe.Add(a, uint32(r)+12))
	dt = 255
	*(*uint8)(unsafe.Add(a, uint32(g+ds+k+bW&-64))) = uint8(dt)
	bY = int32(*(*uint16)(unsafe.Add(a, uint32(r)+6)))
	if bY != 0 {
		goto a3
	}
	goto S
t:
	dN = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*uint8)(unsafe.Add(a, uint32(dN+int32(uint32(c)>>4)))) = uint8(dE)
	goto d
X:
	if c&8191 != 0 {
		goto d
	}
	goto t
W:
	dH = 0
	dI = *(*int32)(unsafe.Add(a, _consts[80]))
	aw = dI + av*12
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(aw)+2)))
	if dJ&8 == dH {
		b9 = av
		goto a4
	}
	dK = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	b9 = dK
a4:
	dL = int32(*(*uint16)(unsafe.Add(a, uint32(aw))))
	dM = base.I32_rem_u_s(c-b9<<13, dL)
	if dM == 0 {
		goto t
	}
	goto d
u:
	d3 = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*uint8)(unsafe.Add(a, uint32(d3+int32(uint32(c)>>4)))) = uint8(dU)
	goto b
ab:
	if c&8191 != 0 {
		goto b
	}
	goto u
aa:
	dX = 0
	dY = *(*int32)(unsafe.Add(a, _consts[80]))
	ay = dY + ax*12
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(ay)+2)))
	if dZ&8 == dX {
		cf = ax
		goto a5
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	cf = d0
a5:
	d1 = int32(*(*uint16)(unsafe.Add(a, uint32(ay))))
	d2 = base.I32_rem_u_s(c-cf<<13, d1)
	if d2 == 0 {
		goto u
	}
	goto b
	goto b
}
func Fn1162(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var v, a5, b, ad, d, e, f, g, h, i, w, ae, J, af, a6, a7 int32
	var a8, a9, K, ag, ba, bb, ah, L, D, ai, aj, bc, c, B, bd, be int32
	var ak, N, l, O, bf, bg, P, bh, bi, bj, al, bk, bl, am, Q, bm int32
	var bn, bo, E, bp, R, an, p, q, n, r, s, t, u, S, ao, bq int32
	var br, bs, bt, ap, bu, bv, bw, F, bx, aq, ar, by, bz, as, T, U int32
	var C, at, bA, bB, au, bC, av, bD, aw, ax, bE, bF, bG, bH, bI, bJ int32
	var bK, bL, ay, az, V, aA, aB, bM, W, bN, bO, bP, bQ, bR, bS, bT int32
	var bU int32
	var j, bV, bW, bX, X, aC, aD, aE, aF, aG, aH, x, aI, bY, aJ, aK float64
	var aL, aM, aN, Y, G, aO, o, aP, aQ, aR, aS, Z, bZ float64
	var k, b0, b1, aT, aU, aV, b2, b3, b4, b5, b6, b7, aW, b8, b9, ca int64
	var cb, aX, aa, aY, cc, cd, ce, cf, cg, y, z, aZ, a0, a1, a2, ab int64
	var ch, ci, cj, ac, ck, cl, A, a3, cm, cn, a4, H, co, cp, cq, I int64
	var cr, cs, ct, cu, cv, cw, cx, cy, cz, cA, cB, cC, cD, cE, cF, cG int64
	var cH, cI, cJ int64
	_, _, _, _, _ = bx, bz, bA, bF, bH
	v = 0
	a5 = m.G0
	b = a5 - 576
	m.G0 = b
	ad = -1
	j = float64(0)
	d = v
	e = v
	f = v
	g = v
	h = v
	i = v
	w = v
	ae = v
v:
	if ad != 1 {
		goto w
	}
	an = 1
	aO = j
	p = d
	q = e
	n = f
	r = g
	s = h
	t = i
	u = w
x:
	S = an
	o = aO
	ao = ae
l:
	switch S {
	case 0:
		goto y
	default:
	}
	if ao != 0 {
		goto z
	}
	cp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = cq
	*(*int64)(unsafe.Add(a, uint32(q))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+392)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = u
	I = 0
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = I
	*(*float64)(unsafe.Add(a, uint32(b)+536)) = o
	cr = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cs
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = I
	ct = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cy
	Fn1939(m, b+296, b+96, b+80, b+64, b+48, b+32)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	bF = 0
	bG = *(*int32)(unsafe.Add(a, _consts[29]))
	*(*int32)(unsafe.Add(a, _consts[29])) = bG + -1
	cz = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = cA
	S = 0
	o = base.F64_add(o, float64(1))
	goto l
b:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	cI = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cJ
	m.G0 = b + 576
	return
m:
	goto A
a:
	bL = int32(m.ExcTag)
	cH = int64(m.ExcVals[0])
	m.ExcPending = 0
	if bL == 0 {
		goto B
	}
	m.ExcPending = 1
C:
	return
c:
	R = l + N
	an = 0
	aO = G
	p = b + 432
	q = b + 400
	n = b + 320
	r = R + 4
	s = R + 8
	t = R
	u = l
	goto x
d:
	ab = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ab
	ch = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ch
	if 1 < uint64(ab+-1) {
		goto D
	}
	aJ = *(*float64)(unsafe.Add(a, uint32(b)+424))
	aK = float64(0)
	if base.F64_gt(aJ, aK)|base.F64_lt(aJ, aK) == 1 {
		goto n
	}
	G = float64(1)
	goto c
f:
	a2 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = a2
	goto d
e:
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = a1
	G = float64(0)
	goto c
o:
	aZ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aZ
	goto e
w:
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = k
	J = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if J&-129 == 67 {
		goto p
	}
	if J < 6 {
		goto p
	}
	bV = *(*float64)(unsafe.Add(a, uint32(l1)))
	af = 0
	if base.B2i32(J == 7)&base.B2i32(base.I32_trunc_sat_f64_u(bV) == af) == af {
		goto E
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+536)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = w
	Fn2001(m, 42, 44560)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	goto b
E:
	a7 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if a7 == 6 {
		goto F
	}
	*(*float64)(unsafe.Add(a, uint32(b)+536)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = w
	b0 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = b1
	Fn806(m, b+472, b+240)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+536)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = w
	Fn2001(m, 42, 44600)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	goto b
F:
	bW = *(*float64)(unsafe.Add(a, uint32(l3)))
	bX = *(*float64)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aT = 0
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aT
	if K&-129 == 67 {
		goto q
	}
	if K < 6 {
		goto q
	}
	ag = 0
	if base.B2i32(K == 7)&base.B2i32(base.I32_trunc_sat_f64_u(bX) == ag) == ag {
		goto G
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+536)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = w
	Fn2001(m, 42, 44648)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	goto b
G:
	aU = 195
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aU
	aV = 4661348759630774272
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aV
	*(*float64)(unsafe.Add(a, uint32(b)+536)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = w
	b2 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = b3
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aU
	Fn671(m, b+520, b+224, b+208, 1083501751)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+536)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = w
	b4 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = b7
	ah = b + 488
	L = b + 192
	D = b + 176
	ai = 1
	aj = 0
	aW = 0
	bc = m.G0
	c = bc - 96
	m.G0 = c
	B = Fn2071(m, aj, 6)
	a = m.M
	b8 = *(*int64)(unsafe.Add(a, uint32(L)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(L)))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = b9
	Fn2077(m, B, aj, c+48)
	a = m.M
	ca = *(*int64)(unsafe.Add(a, uint32(D)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(D)))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = cb
	Fn2077(m, B, ai, c+32)
	a = m.M
	aX = 2
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = aX
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = aW
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aW
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aX
	Fn2077(m, B, 2, c+16)
	a = m.M
	aa = int64(*(*uint32)(unsafe.Add(a, uint32(D)+8)))
	X = *(*float64)(unsafe.Add(a, uint32(D)))
	bd = *(*int32)(unsafe.Add(a, uint32(L)+8))
	switch bd + -53 {
	case 0:
		goto H
	case 1:
		goto I
	case 2:
		goto J
	default:
		x = float64(0)
	}
g:
	if base.F64_gt(x, float64(-2.147483649e+09)) == 0 {
		goto r
	}
	if base.F64_lt(x, float64(2.147483648e+09)) == 0 {
		goto r
	}
	ak = base.I32_trunc_sat_f64_s(x)
K:
	if ak&1 != 0 {
		goto L
	}
	aI = base.F64_convert_i32_s(ai)
M:
	*(*float64)(unsafe.Add(a, uint32(c)+80)) = aI
	aY = 1
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = aY
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = aY
	cc = *(*int64)(unsafe.Add(a, uint32(c)+80))
	*(*int64)(unsafe.Add(a, uint32(c))) = cc
	Fn2077(m, B, 3, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(ah)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(ah))) = base.F64_convert_i32_u(B)
	m.G0 = c + 96
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = 72
	bY = *(*float64)(unsafe.Add(a, uint32(b)+488))
	N = base.I32_trunc_sat_f64_u(bY)
	*(*float64)(unsafe.Add(a, uint32(b)+456)) = base.F64_convert_i32_u(N)
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	O = l + base.I32_trunc_sat_f64_u(bW)
	bf = *(*int32)(unsafe.Add(a, uint32(O)))
	if bf != 0 {
		goto N
	}
	*(*float64)(unsafe.Add(a, uint32(b)+536)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = l
	cd = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ce
	Fn1135(m, b+360, b+160)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	cf = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = cg
	P = l + N
	bh = *(*int32)(unsafe.Add(a, uint32(P)))
	if uint32(bh) < 3 {
		goto f
	}
	bi = *(*int32)(unsafe.Add(a, uint32(P)+8))
	if uint32(bi) <= 2 {
		goto f
	}
	bj = *(*int32)(unsafe.Add(a, uint32(P)+4))
	y = *(*int64)(unsafe.Add(a, uint32(l+bj)+16))
	if y == 0 {
		goto f
	}
	if 18444492273895866367 < uint64(y) {
		goto O
	}
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = y
	goto d
H:
	if base.I32_trunc_sat_f64_u(X) == 63800 {
		goto P
	}
	aG = float64(0)
Q:
	if aa == 6 {
		goto R
	}
	aH = float64(0)
S:
	x = aH
	goto g
J:
	if base.I32_trunc_sat_f64_u(X) == 63848 {
		goto T
	}
	aE = float64(0)
U:
	if aa == 6 {
		goto V
	}
	aF = float64(0)
W:
	x = aF
	goto g
I:
	if base.I32_trunc_sat_f64_u(X) == 63832 {
		goto X
	}
	aC = float64(0)
Y:
	if aa == 6 {
		goto Z
	}
	aD = float64(0)
aa:
	x = aD
	goto g
X:
	aC = float64(1)
	goto Y
Z:
	aD = aC
	goto aa
T:
	aE = float64(1)
	goto U
V:
	aF = aE
	goto W
P:
	aG = float64(1)
	goto Q
R:
	aH = aG
	goto S
r:
	be = Fn1990(m, x)
	a = m.M
	ak = be
	goto K
L:
	aI = float64(4)
	goto M
N:
	bk = *(*int32)(unsafe.Add(a, uint32(O)+8))
	if bk == 0 {
		goto o
	}
	bl = *(*int32)(unsafe.Add(a, uint32(O)+4))
	z = *(*int64)(unsafe.Add(a, uint32(l+bl)))
	if z == 0 {
		goto o
	}
	if 18444492273895866367 < uint64(z) {
		goto ab
	}
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = z
	goto e
O:
	if y&4398046511104 != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+548)) = d
		*(*float64)(unsafe.Add(a, uint32(b)+536)) = j
		*(*int32)(unsafe.Add(a, uint32(b)+552)) = e
		*(*int32)(unsafe.Add(a, uint32(b)+556)) = f
		*(*int32)(unsafe.Add(a, uint32(b)+560)) = g
		*(*int32)(unsafe.Add(a, uint32(b)+564)) = h
		*(*int32)(unsafe.Add(a, uint32(b)+568)) = i
		*(*int32)(unsafe.Add(a, uint32(b)+572)) = l
		al = b + 344
		*(*int64)(unsafe.Add(a, uint32(al)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(al))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(y)), float64(2.251799813685248e+15))
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = int64(uint64(y)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+344)) = base.F64_convert_i32_u(base.I32_wrap_i64(y))
	goto d
ab:
	if z&4398046511104 != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+548)) = d
		*(*float64)(unsafe.Add(a, uint32(b)+536)) = j
		*(*int32)(unsafe.Add(a, uint32(b)+552)) = e
		*(*int32)(unsafe.Add(a, uint32(b)+556)) = f
		*(*int32)(unsafe.Add(a, uint32(b)+560)) = g
		*(*int32)(unsafe.Add(a, uint32(b)+564)) = h
		*(*int32)(unsafe.Add(a, uint32(b)+568)) = i
		*(*int32)(unsafe.Add(a, uint32(b)+572)) = l
		am = b + 328
		*(*int64)(unsafe.Add(a, uint32(am)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(am))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(z)), float64(2.251799813685248e+15))
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = int64(uint64(z)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+328)) = base.F64_convert_i32_u(base.I32_wrap_i64(z))
	goto e
n:
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+536)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = l
	Fn2001(m, 42, 50176)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	goto b
D:
	aL = float64(1)
	if ab == 0 {
		G = aL
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+536)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = l
	ci = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cj
	Q = b + 144
	ac = *(*int64)(unsafe.Add(a, uint32(Q)+8))
	if ac != 1 {
		goto ac
	}
	aM = *(*float64)(unsafe.Add(a, uint32(Q)))
	aN = float64(0)
	E = base.F64_gt(aM, aN) | base.F64_lt(aM, aN)
h:
	if E == 0 {
		G = aL
		goto c
	}
	goto n
ac:
	Y = *(*float64)(unsafe.Add(a, uint32(Q)))
	if ac&-129 == 67 {
		bm = 0
		bn = *(*int32)(unsafe.Add(a, _consts[1]))
		bo = *(*int32)(unsafe.Add(a, uint32(bn+base.I32_trunc_sat_f64_u(Y))))
		E = base.B2i32(bo != bm)
		goto h
	}
	if ac == 4 {
		E = base.F64_ne(Y, float64(0))
		goto h
	}
	E = base.B2i32(base.I32_trunc_sat_f64_u(Y) != 0)
	goto h
y:
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = p
	*(*float64)(unsafe.Add(a, uint32(b)+536)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = u
	ck = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cl
	Fn1135(m, b+408, b+16)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	br = *(*int32)(unsafe.Add(a, uint32(t)))
	if uint32(br) < 3 {
		goto s
	}
	bs = *(*int32)(unsafe.Add(a, uint32(s)))
	if uint32(bs) <= 2 {
		goto s
	}
	bt = *(*int32)(unsafe.Add(a, uint32(r)))
	A = *(*int64)(unsafe.Add(a, uint32(u+bt)+16))
	if A != 0 {
		goto ad
	}
s:
	a3 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = a3
i:
	cm = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = cn
	a4 = *(*int64)(unsafe.Add(a, uint32(p)))
	if 1 < uint64(a4+-1) {
		goto ae
	}
	aP = *(*float64)(unsafe.Add(a, uint32(b)+424))
	aQ = float64(0)
	if base.F64_gt(aP, aQ)|base.F64_lt(aP, aQ) != 1 {
		goto j
	}
	goto m
ad:
	if !(18444492273895866367 < uint64(A)) {
		*(*int64)(unsafe.Add(a, uint32(n))) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+312)) = A
		goto i
	}
	if A&4398046511104 != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+548)) = p
		*(*float64)(unsafe.Add(a, uint32(b)+536)) = o
		*(*int32)(unsafe.Add(a, uint32(b)+552)) = q
		*(*int32)(unsafe.Add(a, uint32(b)+556)) = n
		*(*int32)(unsafe.Add(a, uint32(b)+560)) = r
		*(*int32)(unsafe.Add(a, uint32(b)+564)) = s
		*(*int32)(unsafe.Add(a, uint32(b)+568)) = t
		*(*int32)(unsafe.Add(a, uint32(b)+572)) = u
		ap = b + 312
		*(*int64)(unsafe.Add(a, uint32(ap)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ap))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(A)), float64(2.251799813685248e+15))
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(n))) = int64(uint64(A)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+312)) = base.F64_convert_i32_u(base.I32_wrap_i64(A))
	goto i
j:
	bx = 0
	aq = *(*int32)(unsafe.Add(a, _consts[29]))
	ar = aq + 1
	*(*int32)(unsafe.Add(a, _consts[29])) = ar
	by = *(*int32)(unsafe.Add(a, _consts[81]))
	if aq < by {
		av = ar
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = p
	*(*float64)(unsafe.Add(a, uint32(b)+536)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = u
	bz = 0
	as = *(*int32)(unsafe.Add(a, _consts[29]))
	T = *(*int32)(unsafe.Add(a, _consts[81]))
	if as <= T {
		at = T
		goto af
	}
	U = T
ag:
	if U != 0 {
		goto ah
	}
	C = 8
ai:
	if C < as {
		U = C
		goto ag
	}
	*(*int32)(unsafe.Add(a, _consts[81])) = C
	at = C
af:
	bA = 0
	bB = *(*int32)(unsafe.Add(a, _consts[82]))
	au = Fn470(m, bB, at*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[82])) = au
	if au != 0 {
		goto aj
	}
	Fn1128(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	if a4 == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = p
	*(*float64)(unsafe.Add(a, uint32(b)+536)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = u
	H = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = H
	co = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b))) = co
	if H != 1 {
		goto ak
	}
	aR = *(*float64)(unsafe.Add(a, uint32(b)))
	aS = float64(0)
	F = base.F64_gt(aR, aS) | base.F64_lt(aR, aS)
k:
	if F != 0 {
		goto m
	}
	goto j
ak:
	Z = *(*float64)(unsafe.Add(a, uint32(b)))
	if H&-129 == 67 {
		bu = 0
		bv = *(*int32)(unsafe.Add(a, _consts[1]))
		bw = *(*int32)(unsafe.Add(a, uint32(bv+base.I32_trunc_sat_f64_u(Z))))
		F = base.B2i32(bw != bu)
		goto k
	}
	if H == 4 {
		F = base.F64_ne(Z, float64(0))
		goto k
	}
	F = base.B2i32(base.I32_trunc_sat_f64_u(Z) != 0)
	goto k
t:
	bD = *(*int32)(unsafe.Add(a, _consts[82]))
	aw = bD + av*164 + -164
	ax = b + 260
	if ax == 0 {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(aw))) = ax
	S = 1
	ao = 0
	goto l
aj:
	bC = *(*int32)(unsafe.Add(a, _consts[29]))
	av = bC
	goto t
ah:
	C = U << 1
	goto ai
al:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	bH = 0
	bI = *(*int32)(unsafe.Add(a, _consts[29]))
	*(*int32)(unsafe.Add(a, _consts[29])) = bI + -1
	cB = *(*int64)(unsafe.Add(a, _consts[83]))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cB
	cC = *(*int64)(unsafe.Add(a, _consts[84]))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cC
	*(*float64)(unsafe.Add(a, uint32(b)+536)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = u
	cD = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cE
	Fn1161(m, b+264, b+128)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+536)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = u
	cF = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cG
	Fn1999(m, b+112)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	goto b
B:
	ay = int32(cH)
	m.G0 = b
	az = *(*int32)(unsafe.Add(a, uint32(ay+4)))
	V = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = b + 260
	aB = *(*int32)(unsafe.Add(a, uint32(V)+4))
	if aB == 0 {
		goto u
	}
	if aA == 0 {
		goto u
	}
	bM = *(*int32)(unsafe.Add(a, uint32(V)))
	if bM == aA {
		goto am
	}
	W = 0
an:
	if W != 0 {
		bN = *(*int32)(unsafe.Add(a, uint32(b)+572))
		bO = *(*int32)(unsafe.Add(a, uint32(b)+568))
		bP = *(*int32)(unsafe.Add(a, uint32(b)+564))
		bQ = *(*int32)(unsafe.Add(a, uint32(b)+560))
		bR = *(*int32)(unsafe.Add(a, uint32(b)+556))
		bS = *(*int32)(unsafe.Add(a, uint32(b)+552))
		bT = *(*int32)(unsafe.Add(a, uint32(b)+548))
		bZ = *(*float64)(unsafe.Add(a, uint32(b)+536))
		ad = W
		j = bZ
		d = bT
		e = bS
		f = bR
		g = bQ
		h = bP
		i = bO
		w = bN
		ae = az
		goto v
	}
	Fn23(m, V, az)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto C
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	base.Wasm_trap_unreachable()
	for {
	}
am:
	W = aB
	goto an
}
func Fn1321(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ac, b, ad, ae, A, r, af, ag, ah, i, ai, aj, ak, al, B, C int32
	var am, an, s, ao, ap, aq, j, ar, as, at, au, D, E, av, aw, ax int32
	var F, ay, az, aA, aB, G, H, aC, aD, aE, t, aF, aG, aH, k, aI int32
	var aJ, aK, aL, I, J, aM, aN, aO, aP, aQ, aR, K, L, aS, aT, aU int32
	var l, aV, aW, aX, n, aY, aZ, a0, o, a1, a2, a3, p, a4, a5, a6 int32
	var q, a7, a8, a9, ba, bb int32
	var c, bc, bd, N, be, bf, u, bg, bh, bi, bj, bk, bl, bm, bn, bo int64
	var bp, d, bq, br, bs, bt, bu, bv, bw, bx, by, bz, O, bA, bB, v int64
	var bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, e, bM, bN, bO, bP, bQ int64
	var bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3, f, b4, b5 int64
	var b6, b7, b8, b9, ca, cb, cc, cd, ce, cf, cg, ch, ci, cj, ck, cl int64
	var P, cm, cn, w, co, cp, cq, cr, cs, ct, cu, cv, cw, cx, g, cy int64
	var cz, cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO int64
	var cP, h, cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3 int64
	var c4, c5, c6, c7, c8, c9, da, db, dc, dd, de, df, dg, dh, di, dj int64
	var dk, dl int64
	var Q, R, S, T, x, dm, U, V, W, X, y, dn, do, dp, Y, Z float64
	var aa, ab, z, dq, dr float64
	_, _, _, _, _ = aW, aZ, a2, a5, a8
	ac = m.G0
	b = ac - 3280
	m.G0 = b
	if 33030144 <= uint32(b+1200) {
		goto i
	}
	ad = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(ad-(b+1200)) < 131073 {
		goto i
	}
	Fn474(m, b+1200)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
i:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = c
	A = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	switch A + -11 {
	case 0:
		goto p
	case 1:
		goto q
	default:
	}
	switch A + -72 {
	case 0:
		goto r
	default:
	case 9:
		goto s
	}
	cG = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cH
	Fn2110(m, b+1152, b+144, 112216, 1273680)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(b)+1160))
	if aP == 6 {
		goto t
	}
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cP
	Fn1306(m, b+1120, b+128, b+112, b+96, b+80)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
j:
	cW = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cX
b:
	m.G0 = b + 3280
	return
a:
	return
k:
	dk = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dl
	goto b
c:
	de = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = de
	df = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = dj
	Fn1227(m, b+1184, b+192, b+176, b+160)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	goto k
l:
	dc = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dd
	goto b
d:
	c6 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = da
	db = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = db
	Fn1164(m, b+1184, b+432, b+416, b+400)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	goto l
m:
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(l0))) = c5
	goto b
e:
	cY = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = c3
	Fn1241(m, b+1184, b+880, b+864, b+848)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	goto m
u:
	a6 = m.G0
	q = a6 - 16
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = 33561408
	*(*int32)(unsafe.Add(a, uint32(q))) = 33561770
	a7 = *(*int32)(unsafe.Add(a, _consts[60]))
	a8 = Fn1975(m, a7, 33561788, q)
	a = m.M
	Fn1128(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	a3 = m.G0
	p = a3 - 16
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = 33561408
	*(*int32)(unsafe.Add(a, uint32(p))) = 33561770
	a4 = *(*int32)(unsafe.Add(a, _consts[60]))
	a5 = Fn1975(m, a4, 33561788, p)
	a = m.M
	Fn1128(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	a0 = m.G0
	o = a0 - 16
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = 33561408
	*(*int32)(unsafe.Add(a, uint32(o))) = 33561770
	a1 = *(*int32)(unsafe.Add(a, _consts[60]))
	a2 = Fn1975(m, a1, 33561788, o)
	a = m.M
	Fn1128(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	aX = m.G0
	n = aX - 16
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = 33561408
	*(*int32)(unsafe.Add(a, uint32(n))) = 33561770
	aY = *(*int32)(unsafe.Add(a, _consts[60]))
	aZ = Fn1975(m, aY, 33561788, n)
	a = m.M
	Fn1128(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	aU = m.G0
	l = aU - 16
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = 33561408
	*(*int32)(unsafe.Add(a, uint32(l))) = 33561770
	aV = *(*int32)(unsafe.Add(a, _consts[60]))
	aW = Fn1975(m, aV, 33561788, l)
	a = m.M
	Fn1128(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	ck = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = cl
	Fn581(m, b+1088, b+1072)
	a = m.M
	P = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	if 1 < uint64(P+-1) {
		goto z
	}
	Y = *(*float64)(unsafe.Add(a, uint32(b)+1088))
	Z = float64(0)
	if base.F64_gt(Y, Z)|base.F64_lt(Y, Z) == 1 {
		goto n
	}
	goto e
r:
	ax = 0
	F = *(*int32)(unsafe.Add(a, _consts[1]))
	do = *(*float64)(unsafe.Add(a, uint32(l1)))
	ay = *(*int32)(unsafe.Add(a, uint32(F+base.I32_trunc_sat_f64_u(do))+12))
	if ay == ax {
		goto A
	}
	bU = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = bV
	Fn2110(m, b+1168, b+832, 112216, 1271736)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(b)+1176))
	if aA == 6 {
		goto B
	}
	bW = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = b3
	Fn1306(m, b+1120, b+816, b+800, b+784, b+768)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
C:
	ca = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = cb
D:
	ci = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cj
	goto b
q:
	by = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bz
	Fn581(m, b+1104, b+624)
	a = m.M
	O = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	if 1 < uint64(O+-1) {
		goto E
	}
	U = *(*float64)(unsafe.Add(a, uint32(b)+1104))
	V = float64(0)
	if base.F64_gt(U, V)|base.F64_lt(U, V) == 1 {
		goto o
	}
	goto d
p:
	bc = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bd
	Fn581(m, b+1136, b+384)
	a = m.M
	N = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	if 1 < uint64(N+-1) {
		goto F
	}
	Q = *(*float64)(unsafe.Add(a, uint32(b)+1136))
	R = float64(0)
	if base.F64_gt(Q, R)|base.F64_lt(Q, R) != 1 {
		goto c
	}
G:
	bg = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bh
	Fn2110(m, b+1168, b+352, 112216, 1271592)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(b)+1176))
	if aj == 6 {
		goto H
	}
	bi = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bp
	Fn1306(m, b+1120, b+336, b+320, b+304, b+288)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
I:
	bw = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = bx
	goto k
F:
	if N == 0 {
		goto c
	}
	be = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bf
	r = b + 368
	u = *(*int64)(unsafe.Add(a, uint32(r)+8))
	if u != 1 {
		goto J
	}
	S = *(*float64)(unsafe.Add(a, uint32(r)))
	T = float64(0)
	i = base.F64_gt(S, T) | base.F64_lt(S, T)
f:
	if i == 0 {
		goto c
	}
	goto G
J:
	x = *(*float64)(unsafe.Add(a, uint32(r)))
	if u&-129 == 67 {
		af = 0
		ag = *(*int32)(unsafe.Add(a, _consts[1]))
		ah = *(*int32)(unsafe.Add(a, uint32(ag+base.I32_trunc_sat_f64_u(x))))
		i = base.B2i32(ah != af)
		goto f
	}
	if u == 4 {
		i = base.F64_ne(x, float64(0))
		goto f
	}
	i = base.B2i32(base.I32_trunc_sat_f64_u(x) != 0)
	goto f
H:
	al = *(*int32)(unsafe.Add(a, _consts[1]))
	dm = *(*float64)(unsafe.Add(a, uint32(b)+1168))
	B = base.I32_trunc_sat_f64_u(dm)
	C = *(*int32)(unsafe.Add(a, uint32(al+B)))
	if 1431 <= uint32(C) {
		goto y
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = d
	bq = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = d
	am = *(*int32)(unsafe.Add(a, uint32(C<<2)+uint32(_consts[85])))
	m.T0[am].(func(*base.Module, int32, int64, int32, int32, int32, int32, int32))(m, b+1120, base.I64_extend_i32_u(B)|8589934592, b+272, b+256, b+240, b+224, b+208)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto I
o:
	bC = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bD
	Fn2110(m, b+1168, b+592, 112216, 1271664)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(b)+1176))
	if as == 6 {
		goto K
	}
	bE = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bL
	Fn1306(m, b+1120, b+576, b+560, b+544, b+528)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
L:
	bS = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = bT
	goto l
E:
	if O == 0 {
		goto d
	}
	bA = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bB
	s = b + 608
	v = *(*int64)(unsafe.Add(a, uint32(s)+8))
	if v != 1 {
		goto M
	}
	W = *(*float64)(unsafe.Add(a, uint32(s)))
	X = float64(0)
	j = base.F64_gt(W, X) | base.F64_lt(W, X)
g:
	if j == 0 {
		goto d
	}
	goto o
M:
	y = *(*float64)(unsafe.Add(a, uint32(s)))
	if v&-129 == 67 {
		ao = 0
		ap = *(*int32)(unsafe.Add(a, _consts[1]))
		aq = *(*int32)(unsafe.Add(a, uint32(ap+base.I32_trunc_sat_f64_u(y))))
		j = base.B2i32(aq != ao)
		goto g
	}
	if v == 4 {
		j = base.F64_ne(y, float64(0))
		goto g
	}
	j = base.B2i32(base.I32_trunc_sat_f64_u(y) != 0)
	goto g
K:
	au = *(*int32)(unsafe.Add(a, _consts[1]))
	dn = *(*float64)(unsafe.Add(a, uint32(b)+1168))
	D = base.I32_trunc_sat_f64_u(dn)
	E = *(*int32)(unsafe.Add(a, uint32(au+D)))
	if 1431 <= uint32(E) {
		goto x
	}
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = e
	bM = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = e
	av = *(*int32)(unsafe.Add(a, uint32(E<<2)+uint32(_consts[85])))
	m.T0[av].(func(*base.Module, int32, int64, int32, int32, int32, int32, int32))(m, b+1120, base.I64_extend_i32_u(D)|8589934592, b+512, b+496, b+480, b+464, b+448)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto L
A:
	cc = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = ch
	Fn768(m, b+1184, b+672, b+656, b+640)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto D
B:
	dp = *(*float64)(unsafe.Add(a, uint32(b)+1168))
	G = base.I32_trunc_sat_f64_u(dp)
	H = *(*int32)(unsafe.Add(a, uint32(F+G)))
	if 1431 <= uint32(H) {
		goto w
	}
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = f
	b4 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = b9
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = f
	aC = *(*int32)(unsafe.Add(a, uint32(H<<2)+uint32(_consts[85])))
	m.T0[aC].(func(*base.Module, int32, int64, int32, int32, int32, int32, int32))(m, b+1120, base.I64_extend_i32_u(G)|8589934592, b+752, b+736, b+720, b+704, b+688)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto C
n:
	co = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = cp
	Fn2110(m, b+1168, b+1040, 112216, 1271808)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+1176))
	if aJ == 6 {
		goto N
	}
	cq = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = cx
	Fn1306(m, b+1120, b+1024, b+1008, b+992, b+976)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
O:
	cE = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = cF
	goto m
z:
	if P == 0 {
		goto e
	}
	cm = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = cn
	t = b + 1056
	w = *(*int64)(unsafe.Add(a, uint32(t)+8))
	if w != 1 {
		goto P
	}
	aa = *(*float64)(unsafe.Add(a, uint32(t)))
	ab = float64(0)
	k = base.F64_gt(aa, ab) | base.F64_lt(aa, ab)
h:
	if k == 0 {
		goto e
	}
	goto n
P:
	z = *(*float64)(unsafe.Add(a, uint32(t)))
	if w&-129 == 67 {
		aF = 0
		aG = *(*int32)(unsafe.Add(a, _consts[1]))
		aH = *(*int32)(unsafe.Add(a, uint32(aG+base.I32_trunc_sat_f64_u(z))))
		k = base.B2i32(aH != aF)
		goto h
	}
	if w == 4 {
		k = base.F64_ne(z, float64(0))
		goto h
	}
	k = base.B2i32(base.I32_trunc_sat_f64_u(z) != 0)
	goto h
N:
	aL = *(*int32)(unsafe.Add(a, _consts[1]))
	dq = *(*float64)(unsafe.Add(a, uint32(b)+1168))
	I = base.I32_trunc_sat_f64_u(dq)
	J = *(*int32)(unsafe.Add(a, uint32(aL+I)))
	if 1431 <= uint32(J) {
		goto v
	}
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = g
	cy = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = cD
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = g
	aM = *(*int32)(unsafe.Add(a, uint32(J<<2)+uint32(_consts[85])))
	m.T0[aM].(func(*base.Module, int32, int64, int32, int32, int32, int32, int32))(m, b+1120, base.I64_extend_i32_u(I)|8589934592, b+960, b+944, b+928, b+912, b+896)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	goto O
t:
	aR = *(*int32)(unsafe.Add(a, _consts[1]))
	dr = *(*float64)(unsafe.Add(a, uint32(b)+1152))
	K = base.I32_trunc_sat_f64_u(dr)
	L = *(*int32)(unsafe.Add(a, uint32(aR+K)))
	if 1431 <= uint32(L) {
		goto u
	}
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = h
	cQ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cV
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(b))) = h
	aS = *(*int32)(unsafe.Add(a, uint32(L<<2)+uint32(_consts[85])))
	m.T0[aS].(func(*base.Module, int32, int64, int32, int32, int32, int32, int32))(m, b+1120, base.I64_extend_i32_u(K)|8589934592, b+64, b+48, b+32, b+16, b)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn1324(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ag, b, ah, ai, E, v, aj, ak, al, i, am, an, ao, ap, F, G int32
	var aq, ar, w, as, at, au, j, av, aw, ax, ay, H, I, az, aA, aB int32
	var J, aC, aD, aE, aF, K, L, aG, aH, aI, x, aJ, aK, aL, k, aM int32
	var aN, aO, aP, N, O, aQ, aR, aS, aT, aU, aV, P, Q, aW, aX, aY int32
	var l, aZ, a0, a1, n, a2, a3, a4, o, a5, a6, a7, p, a8, a9, ba int32
	var q, bb, bc, bd, be, bf int32
	var h, bg, bh, R, bi, bj, y, bk, bl, bm, bn, bo, bp, bq, br, c int64
	var bs, bt, bu, bv, bw, bx, by, bz, S, bA, bB, z, bC, bD, bE, bF int64
	var bG, bH, bI, bJ, d, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU int64
	var bV, bW, bX, e, bY, bZ, b0, b1, b2, b3, r, b4, b5, b6, b7, b8 int64
	var b9, ca, cb, T, cc, cd, A, ce, cf, cg, ch, ci, cj, ck, cl, f int64
	var cm, cn, co, cp, cq, cr, cs, ct, cu, cv, cw, cx, cy, cz, g, cA int64
	var cB, cC, cD, cE, cF, s, cG, cH, cI, cJ, cK, cL, t, cM, cN, cO int64
	var cP, cQ, cR, u, cS, cT, cU, cV, cW, cX int64
	var U, V, W, X, B, cY, Y, Z, aa, ab, C, cZ, c0, c1, ac, ad float64
	var ae, af, D, c2, c3 float64
	_, _, _, _, _ = a0, a3, a6, a9, bc
	ag = m.G0
	b = ag - 3280
	m.G0 = b
	if 33030144 <= uint32(b+1184) {
		goto i
	}
	ah = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(ah-(b+1184)) < 131073 {
		goto i
	}
	Fn474(m, b+1184)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
i:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(l0))) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = h
	E = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	switch E + -11 {
	case 0:
		goto p
	case 1:
		goto q
	default:
	}
	switch E + -72 {
	case 0:
		goto r
	default:
	case 9:
		goto s
	}
	cs = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ct
	Fn2110(m, b+1136, b+128, 112216, 1273896)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(b)+1144))
	if aT == 6 {
		goto t
	}
	cu = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cz
	Fn1299(m, b+1104, b+112, b+96, b+80)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
j:
	cE = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cF
b:
	m.G0 = b + 3280
	return
a:
	return
k:
	cW = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cX
	goto b
c:
	u = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = u
	cS = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cV
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = u
	Fn1227(m, b+1168, b+176, b+160, b+144)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	goto k
l:
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cR
	goto b
d:
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = t
	cM = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = cP
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = t
	Fn1164(m, b+1168, b+400, b+384, b+368)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	goto l
m:
	cK = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cL
	goto b
e:
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = s
	cG = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = cJ
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = s
	Fn1241(m, b+1168, b+816, b+800, b+784)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	goto m
u:
	ba = m.G0
	q = ba - 16
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = 33561408
	*(*int32)(unsafe.Add(a, uint32(q))) = 33561770
	bb = *(*int32)(unsafe.Add(a, _consts[60]))
	bc = Fn1975(m, bb, 33561788, q)
	a = m.M
	Fn1128(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	a7 = m.G0
	p = a7 - 16
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = 33561408
	*(*int32)(unsafe.Add(a, uint32(p))) = 33561770
	a8 = *(*int32)(unsafe.Add(a, _consts[60]))
	a9 = Fn1975(m, a8, 33561788, p)
	a = m.M
	Fn1128(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	a4 = m.G0
	o = a4 - 16
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = 33561408
	*(*int32)(unsafe.Add(a, uint32(o))) = 33561770
	a5 = *(*int32)(unsafe.Add(a, _consts[60]))
	a6 = Fn1975(m, a5, 33561788, o)
	a = m.M
	Fn1128(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	a1 = m.G0
	n = a1 - 16
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = 33561408
	*(*int32)(unsafe.Add(a, uint32(n))) = 33561770
	a2 = *(*int32)(unsafe.Add(a, _consts[60]))
	a3 = Fn1975(m, a2, 33561788, n)
	a = m.M
	Fn1128(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	aY = m.G0
	l = aY - 16
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = 33561408
	*(*int32)(unsafe.Add(a, uint32(l))) = 33561770
	aZ = *(*int32)(unsafe.Add(a, _consts[60]))
	a0 = Fn1975(m, aZ, 33561788, l)
	a = m.M
	Fn1128(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	ca = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = cb
	Fn581(m, b+1024, b+992)
	a = m.M
	T = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	if 1 < uint64(T+-1) {
		goto z
	}
	ac = *(*float64)(unsafe.Add(a, uint32(b)+1024))
	ad = float64(0)
	if base.F64_gt(ac, ad)|base.F64_lt(ac, ad) == 1 {
		goto n
	}
	goto e
r:
	aB = 0
	J = *(*int32)(unsafe.Add(a, _consts[1]))
	c0 = *(*float64)(unsafe.Add(a, uint32(l1)))
	aC = *(*int32)(unsafe.Add(a, uint32(J+base.I32_trunc_sat_f64_u(c0))+12))
	if aC == aB {
		goto A
	}
	bQ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bR
	Fn2110(m, b+1152, b+768, 112216, 1272024)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(b)+1160))
	if aE == 6 {
		goto B
	}
	bS = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bX
	Fn1299(m, b+1104, b+752, b+736, b+720)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
C:
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = b3
D:
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(l0))) = b9
	goto b
q:
	by = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bz
	Fn581(m, b+1072, b+576)
	a = m.M
	S = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	if 1 < uint64(S+-1) {
		goto E
	}
	Y = *(*float64)(unsafe.Add(a, uint32(b)+1072))
	Z = float64(0)
	if base.F64_gt(Y, Z)|base.F64_lt(Y, Z) == 1 {
		goto o
	}
	goto d
p:
	bg = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bh
	Fn581(m, b+1120, b+352)
	a = m.M
	R = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	if 1 < uint64(R+-1) {
		goto F
	}
	U = *(*float64)(unsafe.Add(a, uint32(b)+1120))
	V = float64(0)
	if base.F64_gt(U, V)|base.F64_lt(U, V) != 1 {
		goto c
	}
G:
	bk = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bl
	Fn2110(m, b+1152, b+320, 112216, 1271880)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(b)+1160))
	if an == 6 {
		goto H
	}
	bm = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = br
	Fn1299(m, b+1104, b+304, b+288, b+272)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
I:
	bw = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = bx
	goto k
F:
	if R == 0 {
		goto c
	}
	bi = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bj
	v = b + 336
	y = *(*int64)(unsafe.Add(a, uint32(v)+8))
	if y != 1 {
		goto J
	}
	W = *(*float64)(unsafe.Add(a, uint32(v)))
	X = float64(0)
	i = base.F64_gt(W, X) | base.F64_lt(W, X)
f:
	if i == 0 {
		goto c
	}
	goto G
J:
	B = *(*float64)(unsafe.Add(a, uint32(v)))
	if y&-129 == 67 {
		aj = 0
		ak = *(*int32)(unsafe.Add(a, _consts[1]))
		al = *(*int32)(unsafe.Add(a, uint32(ak+base.I32_trunc_sat_f64_u(B))))
		i = base.B2i32(al != aj)
		goto f
	}
	if y == 4 {
		i = base.F64_ne(B, float64(0))
		goto f
	}
	i = base.B2i32(base.I32_trunc_sat_f64_u(B) != 0)
	goto f
H:
	ap = *(*int32)(unsafe.Add(a, _consts[1]))
	cY = *(*float64)(unsafe.Add(a, uint32(b)+1152))
	F = base.I32_trunc_sat_f64_u(cY)
	G = *(*int32)(unsafe.Add(a, uint32(ap+F)))
	if 1431 <= uint32(G) {
		goto y
	}
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = c
	bs = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = c
	aq = *(*int32)(unsafe.Add(a, uint32(G<<2)+uint32(_consts[85])))
	m.T0[aq].(func(*base.Module, int32, int64, int32, int32, int32, int32, int32))(m, b+1104, base.I64_extend_i32_u(F)|4294967296, b+256, b+240, b+224, b+208, b+192)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto I
o:
	bC = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bD
	Fn2110(m, b+1152, b+544, 112216, 1271952)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(b)+1160))
	if aw == 6 {
		goto K
	}
	bE = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bJ
	Fn1299(m, b+1104, b+528, b+512, b+496)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
L:
	bO = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = bP
	goto l
E:
	if S == 0 {
		goto d
	}
	bA = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bB
	w = b + 560
	z = *(*int64)(unsafe.Add(a, uint32(w)+8))
	if z != 1 {
		goto M
	}
	aa = *(*float64)(unsafe.Add(a, uint32(w)))
	ab = float64(0)
	j = base.F64_gt(aa, ab) | base.F64_lt(aa, ab)
g:
	if j == 0 {
		goto d
	}
	goto o
M:
	C = *(*float64)(unsafe.Add(a, uint32(w)))
	if z&-129 == 67 {
		as = 0
		at = *(*int32)(unsafe.Add(a, _consts[1]))
		au = *(*int32)(unsafe.Add(a, uint32(at+base.I32_trunc_sat_f64_u(C))))
		j = base.B2i32(au != as)
		goto g
	}
	if z == 4 {
		j = base.F64_ne(C, float64(0))
		goto g
	}
	j = base.B2i32(base.I32_trunc_sat_f64_u(C) != 0)
	goto g
K:
	ay = *(*int32)(unsafe.Add(a, _consts[1]))
	cZ = *(*float64)(unsafe.Add(a, uint32(b)+1152))
	H = base.I32_trunc_sat_f64_u(cZ)
	I = *(*int32)(unsafe.Add(a, uint32(ay+H)))
	if 1431 <= uint32(I) {
		goto x
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = d
	bK = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = d
	az = *(*int32)(unsafe.Add(a, uint32(I<<2)+uint32(_consts[85])))
	m.T0[az].(func(*base.Module, int32, int64, int32, int32, int32, int32, int32))(m, b+1104, base.I64_extend_i32_u(H)|4294967296, b+480, b+464, b+448, b+432, b+416)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto L
A:
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = r
	b4 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = r
	Fn768(m, b+1168, b+624, b+608, b+592)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto D
B:
	c1 = *(*float64)(unsafe.Add(a, uint32(b)+1152))
	K = base.I32_trunc_sat_f64_u(c1)
	L = *(*int32)(unsafe.Add(a, uint32(J+K)))
	if 1431 <= uint32(L) {
		goto w
	}
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = e
	bY = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = b1
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = e
	aG = *(*int32)(unsafe.Add(a, uint32(L<<2)+uint32(_consts[85])))
	m.T0[aG].(func(*base.Module, int32, int64, int32, int32, int32, int32, int32))(m, b+1104, base.I64_extend_i32_u(K)|4294967296, b+704, b+688, b+672, b+656, b+640)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto C
n:
	ce = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = cf
	Fn2110(m, b+1152, b+960, 112216, 1272096)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(b)+1160))
	if aN == 6 {
		goto N
	}
	cg = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = cl
	Fn1299(m, b+1104, b+944, b+928, b+912)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
O:
	cq = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = cr
	goto m
z:
	if T == 0 {
		goto e
	}
	cc = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = cd
	x = b + 976
	A = *(*int64)(unsafe.Add(a, uint32(x)+8))
	if A != 1 {
		goto P
	}
	ae = *(*float64)(unsafe.Add(a, uint32(x)))
	af = float64(0)
	k = base.F64_gt(ae, af) | base.F64_lt(ae, af)
h:
	if k == 0 {
		goto e
	}
	goto n
P:
	D = *(*float64)(unsafe.Add(a, uint32(x)))
	if A&-129 == 67 {
		aJ = 0
		aK = *(*int32)(unsafe.Add(a, _consts[1]))
		aL = *(*int32)(unsafe.Add(a, uint32(aK+base.I32_trunc_sat_f64_u(D))))
		k = base.B2i32(aL != aJ)
		goto h
	}
	if A == 4 {
		k = base.F64_ne(D, float64(0))
		goto h
	}
	k = base.B2i32(base.I32_trunc_sat_f64_u(D) != 0)
	goto h
N:
	aP = *(*int32)(unsafe.Add(a, _consts[1]))
	c2 = *(*float64)(unsafe.Add(a, uint32(b)+1152))
	N = base.I32_trunc_sat_f64_u(c2)
	O = *(*int32)(unsafe.Add(a, uint32(aP+N)))
	if 1431 <= uint32(O) {
		goto v
	}
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = f
	cm = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = cp
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = f
	aQ = *(*int32)(unsafe.Add(a, uint32(O<<2)+uint32(_consts[85])))
	m.T0[aQ].(func(*base.Module, int32, int64, int32, int32, int32, int32, int32))(m, b+1104, base.I64_extend_i32_u(N)|4294967296, b+896, b+880, b+864, b+848, b+832)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	goto O
t:
	aV = *(*int32)(unsafe.Add(a, _consts[1]))
	c3 = *(*float64)(unsafe.Add(a, uint32(b)+1136))
	P = base.I32_trunc_sat_f64_u(c3)
	Q = *(*int32)(unsafe.Add(a, uint32(aV+P)))
	if 1431 <= uint32(Q) {
		goto u
	}
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = g
	cA = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cD
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(b))) = g
	aW = *(*int32)(unsafe.Add(a, uint32(Q<<2)+uint32(_consts[85])))
	m.T0[aW].(func(*base.Module, int32, int64, int32, int32, int32, int32, int32))(m, b+1104, base.I64_extend_i32_u(P)|4294967296, b+64, b+48, b+32, b+16, b)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	goto j
	goto j
}
