package p30

import (
	base "github.com/rin2yh/go-react-wasm2go/wasm2go-spa/go/engine/base"
	_ "github.com/rin2yh/go-react-wasm2go/wasm2go-spa/go/engine/p29"
	"math"
	"unsafe"
)

func Fn306(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var c, ac, bd, be, bf, bg, bh, ad, bi, bj, ae, af, bk, bl, bm, bn int64
	var ag, bo, bp, ah, g, ai, aj, bq, br, bs, bt, bu, ak, bv, bw, al int64
	var h, am, an, bx, by, bz, bA, bB, ao, ap, bC, bD, bE, bF, bG, bH int64
	var bI, bJ, aq, ar, bK, bL, bM, bN, i, bO, bP, bQ, bR, bS, bT, bU int64
	var bV, bW, bX, bY, bZ, b0, b1, b2, b3, as, at, b4, au, b5, b6, b7 int64
	var b8, b9, av, ca, cb, aw, cc, cd, ax, ay, az, aA, ce, cf, cg, ch int64
	var ci, cj, aB, aC, aD, aE, ck, cl, cm, cn, co, cp, cq, cr, cs, ct int64
	var cu, cv, A, cw, cx, cy, B, j, cz, cA, cB, cC, cD, cE, cF, cG int64
	var cH, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, aF, aG, cR, aH, cS, cT int64
	var cU, cV, cW, k, cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8 int64
	var c9, da, db, dc, dd, de, aI, aJ, df, aK, dg, dh, di, z, dj, dk int64
	var dl, dm, dn, do, aL, dp, dq, aM, aN, dr, ds, dt, du, dv, dw, aO int64
	var aP, dx, dy, dz, dA int64
	var dB, b, f, p, dC, dD, dE, C, D, E, t, q, dF, dG, d, aQ int32
	var F, dH, dI, dJ, aR, dK, G, u, aS, r, dL, dM, e, aT, H, dN int32
	var dO, dP, aU, aV, I, dQ, J, K, L, dR, dS, aW, v, aX, dT, dU int32
	var N, O, P, Q, R, aY, S, T, aZ, l, dV, dW, dX, a0, dY, dZ int32
	var d0, d1, d2, d3, d4, d5, d6, d7, d8, a1, n, d9, ea, eb, a2, ec int32
	var ed, ee, ef, w, a3, o, eg, eh, ei, a4, ej, ek, el, em, en, eo int32
	var ep, U, V, W, eq, er, X, Y, Z int32
	var es, a5, a6, et, eu, ev, ew, ex, ey, a7, ez, eA, eB, eC, eD, s float64
	var eE, a8, a9, aa, ba, eF, x, y, bb, bc, eG, eH, ab, eI float64
	c = 0
	dB = m.G0
	b = dB - 1424
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = c
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	p = f + l1
	ac = int64(*(*uint8)(unsafe.Add(a, uint32(p)+1456)))
	es = *(*float64)(unsafe.Add(a, uint32(p)+1448))
	*(*float64)(unsafe.Add(a, uint32(b)+1392)) = es
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = c
	bd = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = c
	be = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = bh
	Fn1689(m, b+1232, b+992, b+976, b+960, b+944)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	ad = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	if 1 < uint64(ad+-1) {
		goto P
	}
	a5 = *(*float64)(unsafe.Add(a, uint32(b)+1232))
	a6 = float64(0)
	if base.F64_gt(a5, a6)|base.F64_lt(a5, a6) == 1 {
		goto q
	}
r:
	ag = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	t = base.I32_wrap_i64(ag)
	if t != 33 {
		goto Q
	}
	bo = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = bp
	q = b + 1184
	dF = 0
	dG = m.G0
	d = dG - 48
	m.G0 = d
	aQ = *(*int32)(unsafe.Add(a, _consts[0]))
	eu = *(*float64)(unsafe.Add(a, uint32(b+880)))
	F = aQ + base.I32_trunc_sat_f64_u(eu)
	dH = *(*int32)(unsafe.Add(a, uint32(F)))
	if dH == dF {
		goto R
	}
	dI = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if dI != 0 {
		goto S
	}
R:
	ah = 0
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = ah
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = ah
e:
	aj = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = aj
	bq = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = bq
	aR = base.I32_wrap_i64(aj)
	if aR == 33 {
		goto T
	}
	if aR != 6 {
		goto U
	}
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(q))) = 4665034322607079424
s:
	m.G0 = d + 48
	bt = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = bu
	dK = Fn2593(m, b+864, 7576, 6)
	a = m.M
	if dK != 0 {
		goto t
	}
c:
	dQ = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if dQ == 0 {
		goto V
	}
	ao = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = ao
	ap = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ao
	bC = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bD
	J = b + 16
	K = *(*int32)(unsafe.Add(a, uint32(J)+8))
	if K < 6 {
		goto u
	}
	if K&2147483519 == 67 {
		goto u
	}
	eA = *(*float64)(unsafe.Add(a, uint32(J)))
	if base.B2i32(K != 7)|base.B2i32(base.I32_trunc_sat_f64_u(eA) != 0) != 0 {
		L = J
		goto W
	}
u:
	L = b
W:
	bE = *(*int64)(unsafe.Add(a, uint32(L)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(L)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bF
b:
	m.G0 = b + 1424
	return
a:
	return
q:
	dE = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if dE == 0 {
		goto X
	}
	ae = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = ae
	af = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = ae
	bk = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = bl
	C = b + 912
	D = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if D < 6 {
		goto v
	}
	if D&2147483519 == 67 {
		goto v
	}
	et = *(*float64)(unsafe.Add(a, uint32(C)))
	if base.B2i32(D != 7)|base.B2i32(base.I32_trunc_sat_f64_u(et) != 0) != 0 {
		E = C
		goto Y
	}
v:
	E = b + 896
Y:
	bm = *(*int64)(unsafe.Add(a, uint32(E)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(E)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bn
	goto b
P:
	if ad == 0 {
		goto r
	}
	bi = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = bj
	dD = Fn2487(m, b+928)
	a = m.M
	if dD == 0 {
		goto r
	}
	goto q
X:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	goto b
w:
	bG = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = bH
	Fn1486(m, b+1376, b+816)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	bI = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = bJ
	Fn1486(m, b+1360, b+800)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	eB = *(*float64)(unsafe.Add(a, uint32(b)+1376))
	aW = base.I32_trunc_sat_f64_u(eB)
	v = f + aW
	aX = *(*int32)(unsafe.Add(a, uint32(v)))
	eC = *(*float64)(unsafe.Add(a, uint32(b)+1360))
	dT = *(*int32)(unsafe.Add(a, uint32(f+base.I32_trunc_sat_f64_u(eC))))
	if aX == dT {
		goto Z
	}
	dU = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if dU == 0 {
		goto aa
	}
	aq = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = aq
	ar = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = aq
	bK = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bL
	N = b + 784
	O = *(*int32)(unsafe.Add(a, uint32(N)+8))
	if O < 6 {
		goto x
	}
	if O&2147483519 == 67 {
		goto x
	}
	eD = *(*float64)(unsafe.Add(a, uint32(N)))
	if base.B2i32(O != 7)|base.B2i32(base.I32_trunc_sat_f64_u(eD) != 0) != 0 {
		P = N
		goto ab
	}
x:
	P = b + 768
ab:
	bM = *(*int64)(unsafe.Add(a, uint32(P)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(P)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bN
	goto b
t:
	ew = *(*float64)(unsafe.Add(a, uint32(l4)))
	G = base.I32_trunc_sat_f64_u(ew)
	if ag&4294967295 != 7 {
		goto ac
	}
	if G == 0 {
		goto c
	}
ac:
	ak = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	u = base.I32_wrap_i64(ak)
	if u == 33 {
		goto ad
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = 2
	aS = base.B2i32(uint32(u&-5) < 3) | base.B2i32(u&-129 == 67)
	*(*float64)(unsafe.Add(a, uint32(b)+1392)) = base.F64_convert_i32_u(aS)
	if aS == 0 {
		goto y
	}
	goto c
Q:
	if uint32(t&-5) < 3 {
		goto c
	}
	if t&-129 == 67 {
		goto c
	}
	goto t
S:
	dJ = *(*int32)(unsafe.Add(a, uint32(F)+4))
	g = *(*int64)(unsafe.Add(a, uint32(aQ+dJ)))
	if g == 0 {
		ai = 0
		*(*int64)(unsafe.Add(a, uint32(d)+40)) = ai
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = ai
		goto e
	}
	if !(18444492273895866367 < uint64(g)) {
		*(*int64)(unsafe.Add(a, uint32(d)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = g
		goto e
	}
	if g&4398046511104 != 0 {
		Fn2482(m, d+32, g)
		a = m.M
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = int64(uint64(g)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto e
U:
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(q))) = 4665051914793123840
	goto s
T:
	br = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(d))) = br
	bs = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = bs
	Fn1283(m, d+32, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = 195
	ev = *(*float64)(unsafe.Add(a, uint32(d)+32))
	*(*float64)(unsafe.Add(a, uint32(q))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(ev))
	goto s
y:
	ez = *(*float64)(unsafe.Add(a, uint32(l5)))
	I = base.I32_trunc_sat_f64_u(ez)
	if ak&4294967295 != 7 {
		goto w
	}
	if I != 0 {
		goto w
	}
	goto c
ad:
	bv = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = bw
	r = b + 1168
	dL = 0
	dM = m.G0
	e = dM - 48
	m.G0 = e
	aT = *(*int32)(unsafe.Add(a, _consts[0]))
	ex = *(*float64)(unsafe.Add(a, uint32(b+848)))
	H = aT + base.I32_trunc_sat_f64_u(ex)
	dN = *(*int32)(unsafe.Add(a, uint32(H)))
	if dN == dL {
		goto ae
	}
	dO = *(*int32)(unsafe.Add(a, uint32(H)+8))
	if dO != 0 {
		goto af
	}
ae:
	al = 0
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = al
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = al
f:
	an = *(*int64)(unsafe.Add(a, uint32(e)+40))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = an
	bx = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = bx
	aU = base.I32_wrap_i64(an)
	if aU == 33 {
		goto ag
	}
	if aU != 6 {
		goto ah
	}
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(r))) = 4665034322607079424
z:
	m.G0 = e + 48
	bA = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = bB
	aV = Fn2593(m, b+832, 7576, 6)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = 2
	if aV != 0 {
		goto ai
	}
	a7 = float64(1)
aj:
	*(*float64)(unsafe.Add(a, uint32(b)+1392)) = a7
	if aV == 0 {
		goto c
	}
	goto y
af:
	dP = *(*int32)(unsafe.Add(a, uint32(H)+4))
	h = *(*int64)(unsafe.Add(a, uint32(aT+dP)))
	if h == 0 {
		am = 0
		*(*int64)(unsafe.Add(a, uint32(e)+40)) = am
		*(*int64)(unsafe.Add(a, uint32(e)+32)) = am
		goto f
	}
	if !(18444492273895866367 < uint64(h)) {
		*(*int64)(unsafe.Add(a, uint32(e)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(e)+32)) = h
		goto f
	}
	if h&4398046511104 != 0 {
		Fn2482(m, e+32, h)
		a = m.M
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = int64(uint64(h)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto f
ah:
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(r))) = 4665051914793123840
	goto z
ag:
	by = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(e))) = by
	bz = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = bz
	Fn1283(m, e+32, e)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = 195
	ey = *(*float64)(unsafe.Add(a, uint32(e)+32))
	*(*float64)(unsafe.Add(a, uint32(r))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(ey))
	goto z
ai:
	a7 = float64(0)
	goto aj
V:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
Z:
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = 0
	if aX == 0 {
		goto A
	}
	Q = f + I
	R = f + G
	aY = *(*int32)(unsafe.Add(a, uint32(b)+1384))
	S = -129
	T = 67
	s = float64(0)
ak:
	if aY != 72 {
		goto al
	}
	if base.F64_gt(s, float64(-1)) == 0 {
		goto B
	}
	if base.F64_lt(s, float64(4.294967296e+09)) == 0 {
		goto B
	}
	l = base.I32_trunc_sat_f64_u(s)
am:
	if 2147483646 < uint32(l) {
		goto C
	}
	if base.F64_ne(s, base.F64_convert_i32_u(l)) != 0 {
		goto C
	}
	dV = *(*int32)(unsafe.Add(a, uint32(v)))
	if uint32(dV) <= uint32(l) {
		goto g
	}
	dW = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if uint32(dW) <= uint32(l) {
		goto g
	}
	dX = *(*int32)(unsafe.Add(a, uint32(v)+4))
	i = *(*int64)(unsafe.Add(a, uint32(f+dX+l<<3)))
	if i == 0 {
		goto g
	}
	if 18444492273895866367 < uint64(i) {
		goto an
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = i
h:
	at = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = at
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = b4
	if base.I32_wrap_i64(at) != 0 {
		goto ao
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = base.F64_convert_i32_u(aW)
	au = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = au
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = b5
	Fn1583(m, b+1328, b+656, l)
	a = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
ao:
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = b7
i:
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = 37
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*float64)(unsafe.Add(a, uint32(b)+1392)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = b8
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = b9
	av = int64(*(*uint8)(unsafe.Add(a, uint32(p)+848)))
	eE = *(*float64)(unsafe.Add(a, uint32(p)+840))
	*(*float64)(unsafe.Add(a, uint32(b)+1328)) = eE
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = av
	if av != 6 {
		goto ap
	}
	ca = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = cb
	Fn1507(m, b+1104, b+560)
	a = m.M
	aw = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	if 1 < uint64(aw+-1) {
		goto aq
	}
	a8 = *(*float64)(unsafe.Add(a, uint32(b)+1104))
	a9 = float64(0)
	if base.F64_gt(a8, a9)|base.F64_lt(a8, a9) == 1 {
		goto D
	}
E:
	cq = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	ct = *(*int64)(unsafe.Add(a, uint32(l5)))
	cu = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = cv
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ct
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = cs
	Fn1682(m, b+1408, b+448, b+432, b+416)
	a = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
F:
	A = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	aa = *(*float64)(unsafe.Add(a, uint32(b)+1408))
	*(*float64)(unsafe.Add(a, uint32(b)+1408)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = A
	if 1 < uint64(A+-1) {
		goto ar
	}
	ba = float64(0)
	if base.F64_gt(aa, ba)|base.F64_lt(aa, ba) == 1 {
		goto G
	}
d:
	ep = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ep == 0 {
		goto as
	}
	aM = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = aM
	aN = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aM
	dr = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ds
	U = b + 80
	V = *(*int32)(unsafe.Add(a, uint32(U)+8))
	if V < 6 {
		goto H
	}
	if V&2147483519 == 67 {
		goto H
	}
	eG = *(*float64)(unsafe.Add(a, uint32(U)))
	if base.B2i32(V != 7)|base.B2i32(base.I32_trunc_sat_f64_u(eG) != 0) != 0 {
		W = U
		goto at
	}
H:
	W = b + 64
at:
	dt = *(*int64)(unsafe.Add(a, uint32(W)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(W)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = du
	goto b
aa:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
A:
	er = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if er == 0 {
		goto au
	}
	aO = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = aO
	aP = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aO
	dx = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dy
	X = b + 48
	Y = *(*int32)(unsafe.Add(a, uint32(X)+8))
	if Y < 6 {
		goto I
	}
	if Y&2147483519 == 67 {
		goto I
	}
	eI = *(*float64)(unsafe.Add(a, uint32(X)))
	if base.B2i32(Y != 7)|base.B2i32(base.I32_trunc_sat_f64_u(eI) != 0) != 0 {
		Z = X
		goto av
	}
I:
	Z = b + 32
av:
	dz = *(*int64)(unsafe.Add(a, uint32(Z)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(Z)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dA
	goto b
g:
	as = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = as
	goto h
al:
	if aY&S != T {
		goto aw
	}
	bS = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bV
	Fn1086(m, b+1408, b+720, b+704)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	bW = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = bX
	goto i
B:
	if base.F64_gt(s, float64(0)) != 0 {
		goto ax
	}
	aZ = 0
ay:
	l = aZ
	goto am
ax:
	aZ = -1
	goto ay
C:
	bO = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bR
	Fn1683(m, b+1392, b+688, b+672)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	goto i
an:
	if i&4398046511104 != 0 {
		a0 = b + 1408
		*(*int64)(unsafe.Add(a, uint32(a0)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(a0))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = int64(uint64(i)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1408)) = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto h
aw:
	bY = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = b1
	Fn1683(m, b+1408, b+752, b+736)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = b3
	goto i
ap:
	aB = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = aB
	Fn2612(m, b+1264, b+640, 67040, 1470248)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	aD = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = aE
	ck = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = cl
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = aD
	cm = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = cp
	Fn1689(m, b+1408, b+624, b+608, b+592, b+576)
	a = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	goto F
D:
	ax = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ax
	Fn2612(m, b+1296, b+528, 67040, 1172672)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	az = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = aA
	ce = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = az
	cg = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = cj
	Fn1689(m, b+1408, b+512, b+496, b+480, b+464)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	goto F
aq:
	if aw == 0 {
		goto E
	}
	cc = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = cd
	d2 = Fn2487(m, b+544)
	a = m.M
	if d2 == 0 {
		goto E
	}
	goto D
J:
	dv = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = dw
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = 1
	eH = *(*float64)(unsafe.Add(a, uint32(b)+1392))
	ab = base.F64_add(eH, float64(1))
	*(*float64)(unsafe.Add(a, uint32(b)+1360)) = ab
	eq = *(*int32)(unsafe.Add(a, uint32(v)))
	if base.F64_lt(ab, base.F64_convert_i32_u(eq)) != 0 {
		s = ab
		goto ak
	}
	goto A
G:
	cy = int64(*(*uint8)(unsafe.Add(a, uint32(p)+1456)))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = cy
	eF = *(*float64)(unsafe.Add(a, uint32(p)+1448))
	*(*float64)(unsafe.Add(a, uint32(b)+1312)) = eF
	B = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	if t != 72 {
		goto az
	}
	if B != 1 {
		goto j
	}
	x = *(*float64)(unsafe.Add(a, uint32(b)+1344))
	if base.F64_gt(x, float64(-1)) == 0 {
		goto K
	}
	if base.F64_lt(x, float64(4.294967296e+09)) == 0 {
		goto K
	}
	n = base.I32_trunc_sat_f64_u(x)
aA:
	if 2147483646 < uint32(n) {
		goto L
	}
	if base.F64_ne(x, base.F64_convert_i32_u(n)) != 0 {
		goto L
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(R)))
	if uint32(d9) <= uint32(n) {
		goto k
	}
	ea = *(*int32)(unsafe.Add(a, uint32(R)+8))
	if uint32(ea) <= uint32(n) {
		goto k
	}
	eb = *(*int32)(unsafe.Add(a, uint32(R)+4))
	j = *(*int64)(unsafe.Add(a, uint32(f+eb+n<<3)))
	if j == 0 {
		goto k
	}
	if 18444492273895866367 < uint64(j) {
		goto aB
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = j
l:
	aG = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = aG
	cR = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = cR
	if base.I32_wrap_i64(aG) != 0 {
		goto aC
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = base.F64_convert_i32_u(G)
	aH = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aH
	cS = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cS
	Fn1583(m, b+1280, b+288, n)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
aC:
	cT = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = cU
	w = 1
m:
	cV = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = cW
	if u != 72 {
		goto aD
	}
	if w == 0 {
		goto M
	}
	y = *(*float64)(unsafe.Add(a, uint32(b)+1344))
	if base.F64_gt(y, float64(-1)) == 0 {
		goto N
	}
	if base.F64_lt(y, float64(4.294967296e+09)) == 0 {
		goto N
	}
	o = base.I32_trunc_sat_f64_u(y)
aE:
	if 2147483646 < uint32(o) {
		goto O
	}
	if base.F64_ne(y, base.F64_convert_i32_u(o)) != 0 {
		goto O
	}
	eg = *(*int32)(unsafe.Add(a, uint32(Q)))
	if uint32(eg) <= uint32(o) {
		goto n
	}
	eh = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	if uint32(eh) <= uint32(o) {
		goto n
	}
	ei = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	k = *(*int64)(unsafe.Add(a, uint32(f+ei+o<<3)))
	if k == 0 {
		goto n
	}
	if 18444492273895866367 < uint64(k) {
		goto aF
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = k
o:
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = aJ
	df = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = df
	if base.I32_wrap_i64(aJ) != 0 {
		goto aG
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = base.F64_convert_i32_u(I)
	aK = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aK
	dg = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = dg
	Fn1583(m, b+1248, b+176, o)
	a = m.M
	em = m.ExcPending
	if em != 0 {
		goto a
	}
aG:
	dh = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = di
p:
	z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = z
	dj = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = dk
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = z
	dl = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = do
	Fn1689(m, b+1056, b+160, b+144, b+128, b+112)
	a = m.M
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	aL = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	if 1 < uint64(aL+-1) {
		goto aH
	}
	bb = *(*float64)(unsafe.Add(a, uint32(b)+1056))
	bc = float64(0)
	if base.F64_gt(bb, bc)|base.F64_lt(bb, bc) != 1 {
		goto d
	}
	goto J
ar:
	if A == 0 {
		goto d
	}
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cx
	d8 = Fn2487(m, b+400)
	a = m.M
	if d8 == 0 {
		goto d
	}
	goto G
k:
	aF = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = aF
	goto l
j:
	cL = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cO
	Fn1683(m, b+1408, b+352, b+336)
	a = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	cP = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = cQ
	w = base.B2i32(B == 1)
	goto m
az:
	if t&S != T {
		goto j
	}
	if B != 1 {
		goto j
	}
	cF = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cI
	Fn1086(m, b+1408, b+384, b+368)
	a = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = cK
	w = 1
	goto m
K:
	if base.F64_gt(x, float64(0)) != 0 {
		goto aI
	}
	a1 = 0
aJ:
	n = a1
	goto aA
aI:
	a1 = -1
	goto aJ
L:
	cz = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cC
	Fn1683(m, b+1408, b+320, b+304)
	a = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	cD = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = cE
	w = 1
	goto m
aB:
	if j&4398046511104 != 0 {
		a2 = b + 1408
		*(*int64)(unsafe.Add(a, uint32(a2)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(a2))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(j)), float64(2.251799813685248e+15))
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = int64(uint64(j)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1408)) = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	goto l
n:
	aI = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = aI
	goto o
M:
	c9 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = dc
	Fn1683(m, b+1408, b+240, b+224)
	a = m.M
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	dd = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = de
	goto p
aD:
	if base.B2i32(u&S == T)&w != 1 {
		goto M
	}
	c3 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = c6
	Fn1086(m, b+1408, b+272, b+256)
	a = m.M
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = c8
	goto p
N:
	if base.F64_gt(y, float64(0)) != 0 {
		goto aK
	}
	a3 = 0
aL:
	o = a3
	goto aE
aK:
	a3 = -1
	goto aL
O:
	cX = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = c0
	Fn1683(m, b+1408, b+208, b+192)
	a = m.M
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = c2
	goto p
aF:
	if k&4398046511104 != 0 {
		a4 = b + 1408
		*(*int64)(unsafe.Add(a, uint32(a4)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(a4))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = int64(uint64(k)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1408)) = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	goto o
aH:
	if aL == 0 {
		goto d
	}
	dp = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dq
	eo = Fn2487(m, b+96)
	a = m.M
	if eo != 0 {
		goto J
	}
	goto d
as:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
au:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	goto b
}
func Fn387(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var c, J, K, bD, L, N, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN int64
	var O, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, y, bY, bZ, b0, b1 int64
	var b2, b3, b4, b5, b6, P, b7, b8, b9, ca, Q, R, cb, cc, cd, ce int64
	var z, cf, cg, S, T, U, V, ch, ci, cj, ck, cl, cm, cn, co, A int64
	var cp, cq, cr, W, X, cs, ct, cu, cv, cw, cx, cy, cz, cA, Y, cB int64
	var cC, cD, cE, k, cF, cG, cH, cI, cJ, Z, cK, cL, cM, aa, cN, cO int64
	var cP, cQ, cR, cS, cT, cU, ab, ac, ad, ae, cV, cW, B, cX, cY, cZ int64
	var af, ag, ah, c0, c1, c2, ai, aj, c3, c4, c5, c6, c7, c8, l, ak int64
	var al, am, c9, da, db, dc, dd, de, df, an, ao, ap, aq, ar, dg, dh int64
	var di, dj, dk, as, at, au, av, aw, ax, ay, dl, dm, dn, do, dp, az int64
	var aA, dq, dr, ds, dt, du, aB, dv, dw, dx, dy, dz, dA, dB, dC, dD int64
	var dE, dF, dG, dH, dI, dJ, dK, dL, aC, dM, dN, dO, aD, aE, dP, dQ int64
	var dR, dS, dT, dU, aF int64
	var dV, b, e, aG, aH, C, n, dW, dX, dY, dZ, d, d0, o, aI, aJ int32
	var d1, aK, d2, aL, aM, d3, f, d4, aN, d5, d6, aO, aP, D, d7, d8 int32
	var d9, ea, eb, ec, ed, ee, ef, eg, aQ, eh, aR, aS, E, p, ei, ej int32
	var ek, el, q, em, en, r, aT, aU, aV, j, eo, ep, aW, eq, er, es int32
	var et, aX, eu, aY, aZ, ev, ew, ex, ey, ez, eA, eB, a0, a1, a2, eC int32
	var a3, a4, F, s, eD, eE, eF, eG, t, eH, eI, u, a5, a6, a7, h int32
	var eJ, eK, a8, eL, eM, eN, eO, a9, ba, eP, eQ, eR, eS, eT, eU, bb int32
	var eV, bc, bd, eW, eX, eY, be, eZ, e0, e1, G, e2, e3, e4, e5, e6 int32
	var e7, e8, e9, fa, fb, fc, fd, fe, ff, fg, bf, bg, bh, fh, fi, bi int32
	var fj, bj, bk, H, v, fk, fl, fm, fn, w, fo, fp, x, bl, bm, bn int32
	var g, fq, fr, fs, bo, ft, fu, fv, fw, fx, fy int32
	var fz, fA, bp, bq, br, bs, bt, bu, bv, bw, fB, fC, bx, by, fD, fE float64
	var fF, fG, fH, bz, bA, fI, fJ, i, bB, I, bC, fK, fL, fM float64
	c = 0
	dV = m.G0
	b = dV - 1664
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = c
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	aG = int32(*(*uint8)(unsafe.Add(a, _consts[1])))
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(aG<<1)+uint32(_consts[2]))))
	C = aG * 12
	n = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[3])))
	dW = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[4])))
	if uint32(dW) <= uint32(n) {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[3]))) = n + aH
	dX = *(*int32)(unsafe.Add(a, _consts[5]))
	dY = 37
	*(*uint8)(unsafe.Add(a, uint32(dX+int32(uint32(n)>>4)))) = uint8(dY)
	d = n
o:
	d0 = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(d0+d))) = l1
	o = d + 32
	aI = 0
p:
	aJ = 0
	d1 = *(*int32)(unsafe.Add(a, _consts[0]))
	aK = d1 + o
	*(*uint8)(unsafe.Add(a, uint32(aK+-16))) = uint8(aJ)
	J = 0
	*(*int64)(unsafe.Add(a, uint32(aK+-24))) = J
	d2 = *(*int32)(unsafe.Add(a, _consts[0]))
	aL = d2 + o
	*(*uint8)(unsafe.Add(a, uint32(aL))) = uint8(aJ)
	*(*int64)(unsafe.Add(a, uint32(aL+-8))) = J
	aM = aI + 2
	if 2 != aM {
		o = o + 32
		aI = aM
		goto p
	}
	d3 = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(d3+d)+4)) = 2
	f = e + d
	d4 = *(*int32)(unsafe.Add(a, uint32(f)))
	aN = e + d4
	K = int64(*(*uint8)(unsafe.Add(a, uint32(aN)+uint32(_consts[6]))))
	fz = *(*float64)(unsafe.Add(a, uint32(aN)+uint32(_consts[7])))
	*(*float64)(unsafe.Add(a, uint32(b)+1584)) = fz
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = K
	bD = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = bD
	Fn2612(m, b+1568, b+1168, 67856, 1304432)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = N
	bE = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = L
	bG = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = bL
	Fn2439(m, b+1648, b+1152, b+1136, b+1120, b+1104, b+1088)
	a = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*float64)(unsafe.Add(a, uint32(b)+1600)) = base.F64_convert_i32_u(aO)
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = 37
	aP = e + aO
	fA = *(*float64)(unsafe.Add(a, uint32(aP)+uint32(_consts[8])))
	*(*float64)(unsafe.Add(a, uint32(b)+1536)) = fA
	D = int32(*(*uint8)(unsafe.Add(a, uint32(aP)+uint32(_consts[9]))))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = base.I64_extend_i32_u(D) & 255
	if 1 < uint32((D+-1)&255) {
		goto q
	}
	bp = *(*float64)(unsafe.Add(a, uint32(b)+1536))
	bq = float64(0)
	if base.F64_gt(bp, bq)|base.F64_lt(bp, bq) == 1 {
		goto h
	}
b:
	fx = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if fx == 0 {
		goto r
	}
	dT = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dU
s:
	m.G0 = b + 1664
	return
n:
	dZ = Fn2503(m, aH, 37)
	a = m.M
	d = dZ
	goto o
a:
	return
t:
	Fn2501(m, 42, 67560)
	a = m.M
	fy = m.ExcPending
	if fy != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	O = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(O+-1) {
		goto u
	}
	br = *(*float64)(unsafe.Add(a, uint32(l4)))
	bs = float64(0)
	if base.F64_gt(br, bs)|base.F64_lt(br, bs) == 1 {
		goto i
	}
	goto b
q:
	if D&255 == 0 {
		goto b
	}
	bM = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = bN
	d7 = Fn2487(m, b+1072)
	a = m.M
	if d7 == 0 {
		goto b
	}
	goto h
i:
	d9 = *(*int32)(unsafe.Add(a, uint32(f)))
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = bR
	Fn155(m, b+1600, d9, b+1040)
	a = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	bS = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = bT
	Fn2612(m, b+1584, b+1024, 104456, 1304504)
	a = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	bU = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = bV
	ec = *(*int32)(unsafe.Add(a, uint32(f)))
	bW = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = bX
	Fn167(m, b+1504, ec, b+1008)
	a = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = y
	bY = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = bY
	if 1 < uint64(y+-1) {
		goto v
	}
	bt = *(*float64)(unsafe.Add(a, uint32(l5)))
	bu = float64(0)
	if base.F64_gt(bt, bu)|base.F64_lt(bt, bu) != 1 {
		goto c
	}
j:
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(l5))) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = b6
	Fn1680(m, b+1488, b+976, b+960)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	P = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	if 1 < uint64(P+-1) {
		goto w
	}
	bv = *(*float64)(unsafe.Add(a, uint32(b)+1488))
	bw = float64(0)
	if base.F64_gt(bv, bw)|base.F64_lt(bv, bw) != 1 {
		goto d
	}
	goto b
u:
	if O == 0 {
		goto b
	}
	bO = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = bP
	d8 = Fn2487(m, b+1056)
	a = m.M
	if d8 == 0 {
		goto b
	}
	goto i
c:
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = 4674111890605998080
	goto j
v:
	if y == 0 {
		goto c
	}
	bZ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = b0
	ee = Fn2487(m, b+992)
	a = m.M
	if ee != 0 {
		goto j
	}
	goto c
d:
	aQ = b + 1648
	eh = 2
	aR = int32(*(*uint8)(unsafe.Add(a, _consts[1])))
	aS = int32(*(*uint16)(unsafe.Add(a, uint32(aR<<1)+uint32(_consts[2]))))
	E = aR * 12
	p = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[3])))
	ei = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[4])))
	if uint32(ei) <= uint32(p) {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[3]))) = p + aS
	ej = *(*int32)(unsafe.Add(a, _consts[5]))
	ek = 7
	*(*uint8)(unsafe.Add(a, uint32(ej+int32(uint32(p)>>4)))) = uint8(ek)
	q = p
y:
	*(*int64)(unsafe.Add(a, uint32(aQ)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(aQ))) = base.F64_convert_i32_u(q)
	em = 0
	en = *(*int32)(unsafe.Add(a, _consts[0]))
	r = en + q
	*(*uint16)(unsafe.Add(a, uint32(r)+2)) = uint16(eh)
	*(*uint16)(unsafe.Add(a, uint32(r))) = uint16(em)
	*(*int64)(unsafe.Add(a, uint32(r)+4)) = 65536
	aT = q + 16
	aU = 2147483647
	if uint32(aT) < uint32(aU) {
		goto z
	}
	aV = aU
A:
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = aV
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = ca
	fB = *(*float64)(unsafe.Add(a, uint32(b)+1600))
	j = e + base.I32_trunc_sat_f64_u(fB)
	eo = 1793
	*(*uint16)(unsafe.Add(a, uint32(j)+16)) = uint16(eo)
	Q = 0
	*(*int64)(unsafe.Add(a, uint32(j)+32)) = Q
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = Q
	ep = 2
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(ep)
	aW = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[10])))
	if aW != 0 {
		goto B
	}
	eq = Fn2581(m, 104616)
	a = m.M
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1376)) = base.F64_convert_i32_u(eq)
	R = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = R
	cb = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = cd
	Fn1456(m, b+1648, b+928, 1067552, b+912)
	a = m.M
	es = m.ExcPending
	if es != 0 {
		goto a
	}
C:
	ce = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	z = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*uint8)(unsafe.Add(a, uint32(f)+32)) = uint8(z)
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = ce
	fC = *(*float64)(unsafe.Add(a, uint32(b)+1472))
	*(*float64)(unsafe.Add(a, uint32(f)+24)) = fC
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = z
	if uint32(base.I32_wrap_i64(z)) < 3 {
		goto e
	}
	et = 0
	aX = *(*int32)(unsafe.Add(a, _consts[11]))
	if aX == et {
		goto e
	}
	if uint32(d) < uint32(aX) {
		goto D
	}
	eu = *(*int32)(unsafe.Add(a, _consts[12]))
	aY = int32(uint32(d) >> 5)
	aZ = eu + aY&134217472 + aY&224
	cf = *(*int64)(unsafe.Add(a, uint32(aZ)))
	cg = *(*int64)(unsafe.Add(a, uint32(aZ)+16))
	if cf&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(d)>>4)))%64))&(cg^-1) == 0 {
		goto e
	}
D:
	ev = *(*int32)(unsafe.Add(a, _consts[13]))
	ew = 1
	*(*uint8)(unsafe.Add(a, uint32(ev+int32(uint32(d)>>9)))) = uint8(ew)
e:
	S = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = S
	Fn2612(m, b+1648, b+896, 97888, 1304576)
	a = m.M
	ex = m.ExcPending
	if ex != 0 {
		goto a
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = U
	ch = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = ci
	Fn168(m, b+1552, b+880)
	a = m.M
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
	cj = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = co
	Fn1682(m, b+1648, b+864, b+848, b+832)
	a = m.M
	ez = m.ExcPending
	if ez != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = A
	cp = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = cp
	if 1 < uint64(A+-1) {
		goto E
	}
	bx = *(*float64)(unsafe.Add(a, uint32(b)+1488))
	by = float64(0)
	if base.F64_gt(bx, by)|base.F64_lt(bx, by) == 1 {
		goto k
	}
l:
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = 37
	a0 = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*float64)(unsafe.Add(a, uint32(b)+1456)) = base.F64_convert_i32_u(a0)
	a1 = e + a0
	cu = int64(*(*uint8)(unsafe.Add(a, uint32(a1)+1136)))
	fD = *(*float64)(unsafe.Add(a, uint32(a1)+1128))
	*(*float64)(unsafe.Add(a, uint32(b)+1440)) = fD
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = cy
	a2 = b + 1392
	eC = 3
	a3 = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	a4 = int32(*(*uint16)(unsafe.Add(a, uint32(a3<<1)+uint32(_consts[2]))))
	F = a3 * 12
	s = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[3])))
	eD = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[4])))
	if uint32(eD) <= uint32(s) {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[3]))) = s + a4
	eE = *(*int32)(unsafe.Add(a, _consts[5]))
	eF = 7
	*(*uint8)(unsafe.Add(a, uint32(eE+int32(uint32(s)>>4)))) = uint8(eF)
	t = s
G:
	*(*int64)(unsafe.Add(a, uint32(a2)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(a2))) = base.F64_convert_i32_u(t)
	eH = 0
	eI = *(*int32)(unsafe.Add(a, _consts[0]))
	u = eI + t
	*(*uint16)(unsafe.Add(a, uint32(u)+2)) = uint16(eC)
	*(*uint16)(unsafe.Add(a, uint32(u))) = uint16(eH)
	*(*int64)(unsafe.Add(a, uint32(u)+4)) = 65536
	a5 = t + 16
	a6 = 2147483647
	if uint32(a5) < uint32(a6) {
		goto H
	}
	a7 = a6
I:
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = a7
	fE = *(*float64)(unsafe.Add(a, uint32(b)+1392))
	h = e + base.I32_trunc_sat_f64_u(fE)
	eJ = 195
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(eJ)
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = 4680797471058690048
	fF = *(*float64)(unsafe.Add(a, uint32(b)+1424))
	*(*float64)(unsafe.Add(a, uint32(h)+32)) = fF
	cz = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*uint8)(unsafe.Add(a, uint32(h)+17)) = uint8(cz)
	fG = *(*float64)(unsafe.Add(a, uint32(b)+1408))
	*(*float64)(unsafe.Add(a, uint32(h)+40)) = fG
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*uint8)(unsafe.Add(a, uint32(h)+18)) = uint8(cA)
	eK = 3
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(eK)
	a8 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[15])))
	if a8 != 0 {
		goto J
	}
	eL = Fn2581(m, 104648)
	a = m.M
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1344)) = base.F64_convert_i32_u(eL)
	Y = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = Y
	cB = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = cD
	Fn1456(m, b+1648, b+768, 1067696, b+752)
	a = m.M
	eN = m.ExcPending
	if eN != 0 {
		goto a
	}
K:
	cE = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = cE
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = k
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = cF
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = k
	cG = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = cJ
	Fn1689(m, l4, b+736, b+720, b+704, b+688)
	a = m.M
	eO = m.ExcPending
	if eO != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = 37
	a9 = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*float64)(unsafe.Add(a, uint32(b)+1456)) = base.F64_convert_i32_u(a9)
	ba = e + a9
	Z = int64(*(*uint8)(unsafe.Add(a, uint32(ba)+uint32(_consts[16]))))
	fH = *(*float64)(unsafe.Add(a, uint32(ba)+uint32(_consts[17])))
	*(*float64)(unsafe.Add(a, uint32(b)+1440)) = fH
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = Z
	cK = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = cM
	Fn1680(m, l6, b+672, b+656)
	a = m.M
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
	aa = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	if 1 < uint64(aa+-1) {
		goto L
	}
	bz = *(*float64)(unsafe.Add(a, uint32(l6)))
	bA = float64(0)
	if base.F64_gt(bz, bA)|base.F64_lt(bz, bA) == 1 {
		goto m
	}
f:
	cT = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = cU
	Fn2612(m, b+1440, b+592, 69736, 1304648)
	a = m.M
	eS = m.ExcPending
	if eS != 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = ac
	ad = 4680792523256365056
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = ad
	ae = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ab
	cV = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = cW
	Fn1682(m, b+1648, b+576, b+560, b+544)
	a = m.M
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = B
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = cX
	fI = *(*float64)(unsafe.Add(a, uint32(b)+1488))
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(B)
	*(*float64)(unsafe.Add(a, uint32(f)+8)) = fI
	if uint32(base.I32_wrap_i64(B)) < 3 {
		goto g
	}
	eU = 0
	bb = *(*int32)(unsafe.Add(a, _consts[11]))
	if bb == eU {
		goto g
	}
	if uint32(d) < uint32(bb) {
		goto M
	}
	eV = *(*int32)(unsafe.Add(a, _consts[12]))
	bc = int32(uint32(d) >> 5)
	bd = eV + bc&134217472 + bc&224
	cY = *(*int64)(unsafe.Add(a, uint32(bd)))
	cZ = *(*int64)(unsafe.Add(a, uint32(bd)+16))
	if cY&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(d)>>4)))%64))&(cZ^-1) == 0 {
		goto g
	}
M:
	eW = *(*int32)(unsafe.Add(a, _consts[13]))
	eX = 1
	*(*uint8)(unsafe.Add(a, uint32(eW+int32(uint32(d)>>9)))) = uint8(eX)
g:
	eY = *(*int32)(unsafe.Add(a, uint32(f)))
	be = e + eY
	fJ = *(*float64)(unsafe.Add(a, uint32(be)+776))
	*(*float64)(unsafe.Add(a, uint32(b)+1648)) = fJ
	af = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = af
	ag = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = ag
	ah = int64(*(*uint8)(unsafe.Add(a, uint32(be)+784)))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = ah
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = c1
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ag
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = c2
	Fn1685(m, b+1616, b+528, b+512, b+496)
	a = m.M
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
	ai = 4680792523256365056
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = ai
	aj = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = aj
	e0 = *(*int32)(unsafe.Add(a, uint32(f)))
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = c4
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aj
	c5 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = c6
	Fn283(m, b+1648, e0, b+480, b+464, b+448)
	a = m.M
	e1 = m.ExcPending
	if e1 != 0 {
		goto a
	}
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = c8
	G = *(*int32)(unsafe.Add(a, _consts[18]))
	e2 = Fn2579(m, G+801, d)
	a = m.M
	e3 = m.ExcPending
	if e3 != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1440)) = base.F64_convert_i32_u(e2)
	l = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = l
	ak = 4678152595838074880
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = l
	al = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = al
	am = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = l
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = c9
	Fn1366(m, b+1424, b+432, b+416, b+400)
	a = m.M
	e4 = m.ExcPending
	if e4 != 0 {
		goto a
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(b)+1464))
	if e5 == 0 {
		goto t
	}
	da = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = dd
	Fn1531(m, b+1408, b+384, 98312, b+368, 1304864, 1)
	a = m.M
	e6 = m.ExcPending
	if e6 != 0 {
		goto a
	}
	de = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = df
	Fn2612(m, b+1648, b+352, 82112, 1304936)
	a = m.M
	e7 = m.ExcPending
	if e7 != 0 {
		goto a
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = an
	e8 = Fn2579(m, G+802, d)
	a = m.M
	e9 = m.ExcPending
	if e9 != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1408)) = base.F64_convert_i32_u(e8)
	ap = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = ap
	aq = 4681447282430705664
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = aq
	ar = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ap
	dg = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = dk
	Fn1689(m, b+1648, b+336, b+320, b+304, b+288)
	a = m.M
	fa = m.ExcPending
	if fa != 0 {
		goto a
	}
	as = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = at
	Fn2612(m, b+1648, b+272, 82112, 1305080)
	a = m.M
	fb = m.ExcPending
	if fb != 0 {
		goto a
	}
	au = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = au
	fc = Fn2579(m, G+803, d)
	a = m.M
	fd = m.ExcPending
	if fd != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1408)) = base.F64_convert_i32_u(fc)
	aw = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = aw
	ax = 4679409887384436736
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = ax
	ay = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aw
	dl = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = dp
	Fn1689(m, b+1648, b+256, b+240, b+224, b+208)
	a = m.M
	fe = m.ExcPending
	if fe != 0 {
		goto a
	}
	az = 4681489063872561152
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = az
	aA = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aA
	dq = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = dr
	Fn1139(m, b+1456, b+192, b+176, 775144822)
	a = m.M
	ff = m.ExcPending
	if ff != 0 {
		goto a
	}
	ds = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	if ds == 1 {
		bf = b + 1456
		goto N
	}
	dt = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = du
	Fn1001(m, b+1648, b+160)
	a = m.M
	fg = m.ExcPending
	if fg != 0 {
		goto a
	}
	bf = b + 1648
N:
	i = *(*float64)(unsafe.Add(a, uint32(bf)))
	if base.F64_lt(base.F64_abs(i), float64(9.223372036854776e+18)) == 0 {
		goto O
	}
	bh = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(i))
P:
	*(*float64)(unsafe.Add(a, uint32(b)+1200)) = base.F64_convert_i32_s(bh | 4)
	aB = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = aB
	dv = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = dw
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aB
	dx = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dx
	Fn1531(m, b+1632, b+144, 98264, b+128, 1067768, 1)
	a = m.M
	fh = m.ExcPending
	if fh != 0 {
		goto a
	}
	dy = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	dB = *(*int64)(unsafe.Add(a, uint32(l5)))
	dC = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dD
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dB
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dA
	Fn586(m, b+1648, b+112, b+96, b+80)
	a = m.M
	fi = m.ExcPending
	if fi != 0 {
		goto a
	}
Q:
	dE = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = dH
	bi = b + 1648
	fj = 4
	bj = int32(*(*uint8)(unsafe.Add(a, _consts[19])))
	bk = int32(*(*uint16)(unsafe.Add(a, uint32(bj<<1)+uint32(_consts[2]))))
	H = bj * 12
	v = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[3])))
	fk = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[4])))
	if uint32(fk) <= uint32(v) {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[3]))) = v + bk
	fl = *(*int32)(unsafe.Add(a, _consts[5]))
	fm = 7
	*(*uint8)(unsafe.Add(a, uint32(fl+int32(uint32(v)>>4)))) = uint8(fm)
	w = v
S:
	*(*int64)(unsafe.Add(a, uint32(bi)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(bi))) = base.F64_convert_i32_u(w)
	fo = 0
	fp = *(*int32)(unsafe.Add(a, _consts[0]))
	x = fp + w
	*(*uint16)(unsafe.Add(a, uint32(x)+2)) = uint16(fj)
	*(*uint16)(unsafe.Add(a, uint32(x))) = uint16(fo)
	*(*int64)(unsafe.Add(a, uint32(x)+4)) = 65536
	bl = w + 16
	bm = 2147483647
	if uint32(bl) < uint32(bm) {
		goto T
	}
	bn = bm
U:
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = bn
	dI = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = dJ
	fK = *(*float64)(unsafe.Add(a, uint32(b)+1568))
	g = e + base.I32_trunc_sat_f64_u(fK)
	fq = 195
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(fq)
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = 4680797471058690048
	fL = *(*float64)(unsafe.Add(a, uint32(b)+1600))
	*(*float64)(unsafe.Add(a, uint32(g)+32)) = fL
	dK = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = 4607182418800017408
	*(*uint8)(unsafe.Add(a, uint32(g)+17)) = uint8(dK)
	fr = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+18)) = uint8(fr)
	fM = *(*float64)(unsafe.Add(a, uint32(b)+1584))
	*(*float64)(unsafe.Add(a, uint32(g)+48)) = fM
	dL = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*uint8)(unsafe.Add(a, uint32(g)+19)) = uint8(dL)
	fs = 4
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(fs)
	bo = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[20])))
	if bo != 0 {
		goto V
	}
	ft = Fn2581(m, 104688)
	a = m.M
	fu = m.ExcPending
	if fu != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1184)) = base.F64_convert_i32_u(ft)
	aC = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aC
	dM = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dO
	Fn1456(m, b+1648, b+64, 1067840, b+48)
	a = m.M
	fv = m.ExcPending
	if fv != 0 {
		goto a
	}
W:
	aD = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = aE
	dP = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dS
	*(*int64)(unsafe.Add(a, uint32(b))) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aD
	Fn1687(m, b+1648, b+32, b+16, b)
	a = m.M
	fw = m.ExcPending
	if fw != 0 {
		goto a
	}
	goto b
w:
	if P == 0 {
		goto d
	}
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = b8
	eg = Fn2487(m, b+944)
	a = m.M
	if eg != 0 {
		goto b
	}
	goto d
x:
	el = Fn2503(m, aS, 7)
	a = m.M
	q = el
	goto y
z:
	aV = aT
	goto A
B:
	*(*uint16)(unsafe.Add(a, uint32(j)+6)) = uint16(aW)
	goto C
k:
	W = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = W
	X = 4617315517961601024
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = X
	cs = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = ct
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = W
	Fn1531(m, b+1648, b+800, 98264, b+784, 1067624, 1)
	a = m.M
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
	goto Q
E:
	if A == 0 {
		goto l
	}
	cq = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = cr
	eA = Fn2487(m, b+816)
	a = m.M
	if eA == 0 {
		goto l
	}
	goto k
F:
	eG = Fn2503(m, a4, 7)
	a = m.M
	t = eG
	goto G
H:
	a7 = a5
	goto I
J:
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(a8)
	goto K
m:
	cP = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = cS
	Fn170(m, b+1648, b+624, b+608)
	a = m.M
	eR = m.ExcPending
	if eR != 0 {
		goto a
	}
	goto f
L:
	if aa == 0 {
		goto f
	}
	cN = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = cO
	eQ = Fn2487(m, b+640)
	a = m.M
	if eQ == 0 {
		goto f
	}
	goto m
O:
	if 9218868437227405311 < base.I64_reinterpret_f64(i)&9223372036854775807 {
		bg = 0
		goto X
	}
	bB = float64(4.294967296e+09)
	I = base.F64_copysign(base.F64_sub(i, base.F64_mul(base.F64_trunc(base.F64_mul(i, float64(2.3283064365386963e-10))), bB)), i)
	if base.F64_lt(I, float64(0)) != 0 {
		goto Y
	}
	bC = I
Z:
	bg = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bC))
X:
	bh = bg
	goto P
Y:
	bC = base.F64_add(I, bB)
	goto Z
R:
	fn = Fn2503(m, bk, 7)
	a = m.M
	w = fn
	goto S
T:
	bn = bl
	goto U
V:
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(bo)
	goto W
r:
	aF = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aF
	*(*int64)(unsafe.Add(a, uint32(l0))) = aF
	goto s
}
func Fn416(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var c, P, Q, bD, bE, bF, bG, bH, e, bI, bJ, R, bK, bL, bM, bN int64
	var bO, S, T, bP, bQ, U, bR, bS, bT, bU, bV, V, bW, bX, bY, bZ int64
	var b0, b1, b2, b3, z, W, X, b4, b5, Y, b6, b7, b8, b9, ca, Z int64
	var cb, cc, cd, ce, cf, A, cg, ch, aa, ab, ac, ci, cj, ck, cl, cm int64
	var cn, co, ad, cp, cq, cr, cs, ct, cu, cv, cw, cx, ae, af, cy, cz int64
	var cA, cB, cC, ag, ah, cD, cE, cF, cG, ai, aj, cH, cI, cJ, cK, cL int64
	var cM, cN, cO, cP, cQ, cR, cS, ak, al, am, r, cT, cU, cV, an, cW int64
	var cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8, ao, c9, da, db int64
	var dc, dd, ap, aq, de, df, dg, dh, di, dj, dk, dl, ar, dm, dn, do int64
	var dp, dq, dr, ds, dt, du, dv, dw, dx, dy, dz, dA, dB, dC, dD, dE int64
	var dF, dG int64
	var dH, b, dI, dJ, dK, as, at, au, dL, av, aw, ax, dM, dN, dO, dP int32
	var dQ, ay, az, aA, dR, aB, aC, aD, dS, dT, dU, dV, dW, aE, aF, aG int32
	var dX, dY, aH, aI, aJ, dZ, d0, aK, d1, d2, aL, aM, aN, d3, aO, aP int32
	var aQ, d4, d5, aR, d6, d7, d8, aS, aT, aU, d9, ea, eb, ec, ed, s int32
	var aV, ee, ef, aW, eg, eh, aX, aY, aZ, B, t, ei, ej, ek, el, f int32
	var em, a0, u, a1, en, eo, ep, eq, er, es, v, et, w, a2, eu, ev int32
	var ew, ex, ey, a3, a4, a5, ez, eA, eB, eC, eD int32
	var g, a6, C, a7, h, a8, D, a9, ba, i, bb, E, bc, j, bd, F float64
	var be, bf, bg, d, k, bh, G, bi, l, bj, H, bk, eE, bl, n, bm float64
	var I, bn, o, bo, J, bp, eF, eG, bq, x, br, p, bs, K, bt, bu float64
	var L, bv, N, bw, bx, eH, by, eI, y, bz, eJ, eK, bA, q, bB, O float64
	var bC float64
	_ = dX
	c = 0
	dH = m.G0
	b = dH - 1376
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = c
	dI = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if dI == 0 {
		goto h
	}
	P = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = P
	Q = 4680786475942412288
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = Q
	bD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = P
	Fn1139(m, l0, b+944, b+928, -1595575382)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	bF = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if bF == 1 {
		as = l0
		goto i
	}
	bG = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = bH
	Fn1001(m, b+1104, b+912)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	as = b + 1104
i:
	g = *(*float64)(unsafe.Add(a, uint32(as)))
	if base.F64_lt(base.F64_abs(g), float64(9.223372036854776e+18)) == 0 {
		goto j
	}
	au = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(g))
k:
	e = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if e == 1 {
		av = l4
		goto l
	}
	bI = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = bJ
	Fn1001(m, b+1088, b+896)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	av = b + 1088
l:
	h = *(*float64)(unsafe.Add(a, uint32(av)))
	if base.F64_lt(base.F64_abs(h), float64(9.223372036854776e+18)) == 0 {
		goto m
	}
	ax = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(h))
n:
	R = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = R
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = base.F64_convert_i32_s(ax | au)
	bK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = R
	Fn1531(m, b+1136, b+880, 88040, b+864, 1140056, 1)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	bN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = bO
	Fn2612(m, b+1136, b+848, 87824, 1140128)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = S
	ba = *(*float64)(unsafe.Add(a, uint32(b)+1136))
	*(*float64)(unsafe.Add(a, uint32(b)+1360)) = ba
	switch base.I32_wrap_i64(S) {
	case 0:
		goto o
	default:
	case 7:
		goto p
	}
q:
	T = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = T
	bP = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = bQ
	U = 4680786475942412288
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = T
	Fn1139(m, b+1312, b+832, b+816, -1595575382)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	bR = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	if bR == 1 {
		ay = b + 1312
		goto r
	}
	bS = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = bT
	Fn1001(m, b+1104, b+800)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	ay = b + 1104
r:
	i = *(*float64)(unsafe.Add(a, uint32(ay)))
	if base.F64_lt(base.F64_abs(i), float64(9.223372036854776e+18)) == 0 {
		goto s
	}
	aA = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(i))
t:
	if e == 1 {
		aB = l4
		goto u
	}
	bU = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = bV
	Fn1001(m, b+1088, b+784)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	aB = b + 1088
u:
	j = *(*float64)(unsafe.Add(a, uint32(aB)))
	if base.F64_lt(base.F64_abs(j), float64(9.223372036854776e+18)) == 0 {
		goto v
	}
	aD = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(j))
w:
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = base.F64_convert_i32_s(aD | aA)
	V = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = V
	bW = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = V
	bY = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bY
	Fn1531(m, b+1136, b+768, 88040, b+752, 1140200, 1)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(l0))) = b0
x:
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = 0
	b1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = b2
	Fn2612(m, b+1136, b+736, 4488, 1140272)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	bf = *(*float64)(unsafe.Add(a, uint32(b)+1136))
	*(*float64)(unsafe.Add(a, uint32(b)+1328)) = bf
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	bg = bf
	z = b3
	d = float64(0)
y:
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = z
	switch base.I32_wrap_i64(z) {
	case 0:
		goto z
	default:
	case 7:
		goto A
	}
B:
	W = 4680785376430784512
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = W
	X = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = X
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = b5
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = X
	Fn1139(m, b+1136, b+288, b+272, 652843861)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	Y = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = Y
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = b6
	if Y == 1 {
		aE = b + 1312
		goto C
	}
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = b8
	Fn1001(m, b+1104, b+256)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	aE = b + 1104
C:
	k = *(*float64)(unsafe.Add(a, uint32(aE)))
	if base.F64_lt(base.F64_abs(k), float64(9.223372036854776e+18)) == 0 {
		goto D
	}
	aG = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(k))
E:
	dX = base.B2i32(e == 1)
	if e == 1 {
		aH = l4
		goto F
	}
	b9 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ca
	Fn1001(m, b+1088, b+240)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	aH = b + 1088
F:
	l = *(*float64)(unsafe.Add(a, uint32(aH)))
	if base.F64_lt(base.F64_abs(l), float64(9.223372036854776e+18)) == 0 {
		goto G
	}
	aJ = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(l))
H:
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = base.F64_convert_i32_s(aJ | aG)
	Z = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = Z
	cb = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = Z
	cd = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cd
	Fn1531(m, b+1136, b+224, 88024, b+208, 1140344, 1)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	ce = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cf
	Fn2612(m, b+1136, b+192, 87824, 1140416)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = A
	cg = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cg
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = A
	ch = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = ch
	aa = A & 4294967295
	if aa != 7 {
		goto I
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = 2
	eE = *(*float64)(unsafe.Add(a, uint32(b)+1360))
	aK = base.I32_trunc_sat_f64_u(eE)
	if aK != 0 {
		goto J
	}
	bl = float64(0)
K:
	*(*float64)(unsafe.Add(a, uint32(b)+1312)) = bl
	if aK != 0 {
		goto c
	}
L:
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cu
	Fn2612(m, b+1136, b+80, 87784, 1140560)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = 2
	cv = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	eG = *(*float64)(unsafe.Add(a, uint32(b)+1136))
	aR = base.B2i32(cv == 1) & base.F64_eq(eG, float64(22))
	*(*float64)(unsafe.Add(a, uint32(b)+1296)) = base.F64_convert_i32_u(aR)
	if aR != 1 {
		bw = d
		goto M
	}
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cx
	Fn2612(m, b+1136, b+64, 87856, 1140632)
	a = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	bq = *(*float64)(unsafe.Add(a, uint32(b)+1136))
	ae = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = ae
	*(*float64)(unsafe.Add(a, uint32(l2))) = bq
	af = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = af
	x = base.F64_convert_i32_u(base.B2i32(base.I32_wrap_i64(ae) == 7) & base.B2i32(base.I32_trunc_sat_f64_u(bq) == 0))
	*(*float64)(unsafe.Add(a, uint32(b)+1280)) = x
	br = float64(0)
	if base.F64_gt(x, br)|base.F64_lt(x, br) != 0 {
		L = x
		ah = af
		goto N
	}
	cy = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cz
	Fn2612(m, b+1264, b+48, 90656, 1140704)
	a = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	if cA == 1 {
		aS = b + 1264
		goto O
	}
	cB = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cC
	Fn1001(m, b+1136, b+32)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	aS = b + 1136
O:
	p = *(*float64)(unsafe.Add(a, uint32(aS)))
	if base.F64_lt(base.F64_abs(p), float64(9.223372036854776e+18)) == 0 {
		goto P
	}
	aU = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(p))
Q:
	ag = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = ag
	bu = base.F64_convert_i32_u(aU & 1)
	*(*float64)(unsafe.Add(a, uint32(b)+1280)) = bu
	L = bu
	ah = ag
N:
	cD = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = cE
	if 1 < uint64(ah+-1) {
		goto R
	}
	bv = float64(0)
	if base.F64_gt(L, bv)|base.F64_lt(L, bv) != 1 {
		goto d
	}
	N = d
e:
	cH = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = cI
	bw = N
M:
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(l2))) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b))) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cM
	Fn2612(m, b+1136, b, 4488, 1140776)
	a = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	bx = *(*float64)(unsafe.Add(a, uint32(b)+1136))
	*(*float64)(unsafe.Add(a, uint32(b)+1328)) = bx
	cN = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	bg = bx
	z = cN
	d = bw
	goto y
S:
	Fn2501(m, 42, 67560)
	a = m.M
	eD = m.ExcPending
	if eD != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
T:
	Fn2501(m, 42, 67560)
	a = m.M
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn2501(m, 42, 67560)
	a = m.M
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
j:
	if 9218868437227405311 < base.I64_reinterpret_f64(g)&9223372036854775807 {
		at = 0
		goto U
	}
	a6 = float64(4.294967296e+09)
	C = base.F64_copysign(base.F64_sub(g, base.F64_mul(base.F64_trunc(base.F64_mul(g, float64(2.3283064365386963e-10))), a6)), g)
	if base.F64_lt(C, float64(0)) != 0 {
		goto V
	}
	a7 = C
W:
	at = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(a7))
U:
	au = at
	goto k
V:
	a7 = base.F64_add(C, a6)
	goto W
m:
	if 9218868437227405311 < base.I64_reinterpret_f64(h)&9223372036854775807 {
		aw = 0
		goto X
	}
	a8 = float64(4.294967296e+09)
	D = base.F64_copysign(base.F64_sub(h, base.F64_mul(base.F64_trunc(base.F64_mul(h, float64(2.3283064365386963e-10))), a8)), h)
	if base.F64_lt(D, float64(0)) != 0 {
		goto Y
	}
	a9 = D
Z:
	aw = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(a9))
X:
	ax = aw
	goto n
Y:
	a9 = base.F64_add(D, a8)
	goto Z
p:
	if base.I32_trunc_sat_f64_u(ba) == 0 {
		goto x
	}
	goto q
o:
	Fn2501(m, 42, 67560)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	if 9218868437227405311 < base.I64_reinterpret_f64(i)&9223372036854775807 {
		az = 0
		goto aa
	}
	bb = float64(4.294967296e+09)
	E = base.F64_copysign(base.F64_sub(i, base.F64_mul(base.F64_trunc(base.F64_mul(i, float64(2.3283064365386963e-10))), bb)), i)
	if base.F64_lt(E, float64(0)) != 0 {
		goto ab
	}
	bc = E
ac:
	az = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bc))
aa:
	aA = az
	goto t
ab:
	bc = base.F64_add(E, bb)
	goto ac
v:
	if 9218868437227405311 < base.I64_reinterpret_f64(j)&9223372036854775807 {
		aC = 0
		goto ad
	}
	bd = float64(4.294967296e+09)
	F = base.F64_copysign(base.F64_sub(j, base.F64_mul(base.F64_trunc(base.F64_mul(j, float64(2.3283064365386963e-10))), bd)), j)
	if base.F64_lt(F, float64(0)) != 0 {
		goto ae
	}
	be = F
af:
	aC = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(be))
ad:
	aD = aC
	goto w
ae:
	be = base.F64_add(F, bd)
	goto af
ag:
	cO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = cP
	Fn2612(m, b+1136, b+720, 87784, 1140848)
	a = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	if cQ != 1 {
		goto f
	}
	eH = *(*float64)(unsafe.Add(a, uint32(b)+1136))
	if base.F64_ne(eH, float64(3)) != 0 {
		goto f
	}
	cR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = cS
	Fn2612(m, b+1136, b+704, 87856, 1140920)
	a = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = ak
	by = float64(0)
	if base.F64_gt(d, by)|base.F64_lt(d, by) != 1 {
		y = d
		goto ah
	}
	ed = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	eI = *(*float64)(unsafe.Add(a, uint32(l3)))
	y = base.F64_convert_i32_u(base.B2i32(ed != 7) | base.B2i32(base.I32_trunc_sat_f64_u(eI) != 0))
ah:
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+1296)) = y
	bz = float64(0)
	if base.F64_gt(y, bz)|base.F64_lt(y, bz) != 1 {
		goto ai
	}
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	aV = s + l1
	eJ = *(*float64)(unsafe.Add(a, uint32(aV)+632))
	*(*float64)(unsafe.Add(a, uint32(b)+1280)) = eJ
	am = int64(*(*uint8)(unsafe.Add(a, uint32(aV)+640)))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = am
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = r
	cT = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = cV
	Fn1682(m, b+1136, b+688, b+672, b+656)
	a = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = an
	cW = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = cW
	if an == 1 {
		aW = b + 1264
		goto aj
	}
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = cY
	Fn1001(m, b+1136, b+640)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	aW = b + 1136
aj:
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = 1
	eK = *(*float64)(unsafe.Add(a, uint32(aW)))
	*(*float64)(unsafe.Add(a, uint32(b)+1344)) = base.F64_sub(float64(31), eK)
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = c0
	Fn2612(m, b+1248, b+624, 90672, 1140992)
	a = m.M
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = c4
	Fn1683(m, b+1360, b+608, b+592)
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	bA = *(*float64)(unsafe.Add(a, uint32(b)+1360))
	aX = *(*int32)(unsafe.Add(a, uint32(b)+1368))
	if aX == 72 {
		goto ak
	}
	if aX != 7 {
		goto g
	}
	if base.I32_trunc_sat_f64_u(bA) != 0 {
		goto g
	}
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = c6
	aY = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	aZ = int32(*(*uint16)(unsafe.Add(a, uint32(aY<<1)+uint32(_consts[2]))))
	B = aY * 12
	t = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[3])))
	ei = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[4])))
	if uint32(ei) <= uint32(t) {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[3]))) = t + aZ
	ej = *(*int32)(unsafe.Add(a, _consts[5]))
	ek = 72
	*(*uint8)(unsafe.Add(a, uint32(ej+int32(uint32(t)>>4)))) = uint8(ek)
	f = t
am:
	em = 0
	a0 = *(*int32)(unsafe.Add(a, _consts[0]))
	u = a0 + f
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = em
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = 4
	a1 = f + 16
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = a1
	*(*int32)(unsafe.Add(a, uint32(u))) = 0
	base.MemoryFill(m, a0+a1, int32(0), int32(32))
	c7 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = c8
	Fn2575(m, f, 0, b+464)
	a = m.M
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(s+f))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1200)) = base.F64_convert_i32_u(f)
	ao = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ao
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = dd
	Fn1685(m, b+1136, b+448, b+432, b+416)
	a = m.M
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
b:
	dx = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = dy
	if e == 1 {
		a3 = l4
		goto an
	}
	dz = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = dA
	Fn1001(m, b+1136, b+336)
	a = m.M
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
	a3 = b + 1136
an:
	q = *(*float64)(unsafe.Add(a, uint32(a3)))
	if base.F64_lt(base.F64_abs(q), float64(9.223372036854776e+18)) == 0 {
		goto ao
	}
	a5 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(q))
ap:
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1216)) = base.F64_convert_i32_s(a5 | 536870912)
	ez = *(*int32)(unsafe.Add(a, uint32(b)+1240))
	if ez == 0 {
		goto S
	}
	dB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = dE
	Fn1531(m, b+1200, b+320, 90368, b+304, 1141136, 1)
	a = m.M
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
ai:
	dF = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dG
aq:
	m.G0 = b + 1376
	return
A:
	if base.I32_trunc_sat_f64_u(bg) == 0 {
		goto ag
	}
	goto B
z:
	Fn2501(m, 42, 67560)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	if 9218868437227405311 < base.I64_reinterpret_f64(k)&9223372036854775807 {
		aF = 0
		goto ar
	}
	bh = float64(4.294967296e+09)
	G = base.F64_copysign(base.F64_sub(k, base.F64_mul(base.F64_trunc(base.F64_mul(k, float64(2.3283064365386963e-10))), bh)), k)
	if base.F64_lt(G, float64(0)) != 0 {
		goto as
	}
	bi = G
at:
	aF = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bi))
ar:
	aG = aF
	goto E
as:
	bi = base.F64_add(G, bh)
	goto at
G:
	if 9218868437227405311 < base.I64_reinterpret_f64(l)&9223372036854775807 {
		aI = 0
		goto au
	}
	bj = float64(4.294967296e+09)
	H = base.F64_copysign(base.F64_sub(l, base.F64_mul(base.F64_trunc(base.F64_mul(l, float64(2.3283064365386963e-10))), bj)), l)
	if base.F64_lt(H, float64(0)) != 0 {
		goto av
	}
	bk = H
aw:
	aI = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bk))
au:
	aJ = aI
	goto H
av:
	bk = base.F64_add(H, bj)
	goto aw
c:
	ab = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = ab
	ac = 4680785376430784512
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = ac
	ci = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cj
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ab
	Fn1139(m, b+1296, b+176, b+160, 652843861)
	a = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	ck = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	if ck == 1 {
		aL = b + 1296
		goto ax
	}
	cl = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cm
	Fn1001(m, b+1104, b+144)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	aL = b + 1104
ax:
	n = *(*float64)(unsafe.Add(a, uint32(aL)))
	if base.F64_lt(base.F64_abs(n), float64(9.223372036854776e+18)) == 0 {
		goto ay
	}
	aN = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(n))
az:
	if e == 1 {
		aO = l4
		goto aA
	}
	cn = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = co
	Fn1001(m, b+1088, b+128)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	aO = b + 1088
aA:
	o = *(*float64)(unsafe.Add(a, uint32(aO)))
	if base.F64_lt(base.F64_abs(o), float64(9.223372036854776e+18)) == 0 {
		goto aB
	}
	aQ = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(o))
aC:
	ad = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = ad
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = base.F64_convert_i32_s(aQ | aN)
	cp = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cr
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ad
	Fn1531(m, b+1136, b+112, 88024, b+96, 1140488, 1)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	cs = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = cs
	eF = *(*float64)(unsafe.Add(a, uint32(b)+1136))
	*(*float64)(unsafe.Add(a, uint32(b)+1312)) = eF
	goto L
I:
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = 4607182418800017408
	if aa == 0 {
		goto T
	}
	goto c
J:
	bl = float64(1)
	goto K
ay:
	if 9218868437227405311 < base.I64_reinterpret_f64(n)&9223372036854775807 {
		aM = 0
		goto aD
	}
	bm = float64(4.294967296e+09)
	I = base.F64_copysign(base.F64_sub(n, base.F64_mul(base.F64_trunc(base.F64_mul(n, float64(2.3283064365386963e-10))), bm)), n)
	if base.F64_lt(I, float64(0)) != 0 {
		goto aE
	}
	bn = I
aF:
	aM = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bn))
aD:
	aN = aM
	goto az
aE:
	bn = base.F64_add(I, bm)
	goto aF
aB:
	if 9218868437227405311 < base.I64_reinterpret_f64(o)&9223372036854775807 {
		aP = 0
		goto aG
	}
	bo = float64(4.294967296e+09)
	J = base.F64_copysign(base.F64_sub(o, base.F64_mul(base.F64_trunc(base.F64_mul(o, float64(2.3283064365386963e-10))), bo)), o)
	if base.F64_lt(J, float64(0)) != 0 {
		goto aH
	}
	bp = J
aI:
	aP = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bp))
aG:
	aQ = aP
	goto aC
aH:
	bp = base.F64_add(J, bo)
	goto aI
P:
	if 9218868437227405311 < base.I64_reinterpret_f64(p)&9223372036854775807 {
		aT = 0
		goto aJ
	}
	bs = float64(4.294967296e+09)
	K = base.F64_copysign(base.F64_sub(p, base.F64_mul(base.F64_trunc(base.F64_mul(p, float64(2.3283064365386963e-10))), bs)), p)
	if base.F64_lt(K, float64(0)) != 0 {
		goto aK
	}
	bt = K
aL:
	aT = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bt))
aJ:
	aU = aT
	goto Q
aK:
	bt = base.F64_add(K, bs)
	goto aL
d:
	ai = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = ai
	aj = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = ai
	N = float64(1)
	goto e
R:
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cG
	d9 = Fn2487(m, b+16)
	a = m.M
	if d9 != 0 {
		N = d
		goto e
	}
	goto d
f:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto aq
g:
	dp = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = dq
	Fn2612(m, b+1168, b+400, 68512, 1468880)
	a = m.M
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
	dr = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = dw
	Fn1682(m, b+1232, b+384, b+368, b+352)
	a = m.M
	ex = m.ExcPending
	if ex != 0 {
		goto a
	}
	goto b
ak:
	ep = *(*int32)(unsafe.Add(a, uint32(s+base.I32_trunc_sat_f64_u(bA))+12))
	if ep == 0 {
		goto aM
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ap
	Fn2612(m, b+1184, b+576, 68512, 1141064)
	a = m.M
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	de = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = dj
	Fn1682(m, b+1216, b+560, b+544, b+528)
	a = m.M
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	goto b
al:
	el = Fn2503(m, aZ, 72)
	a = m.M
	f = el
	goto am
aM:
	es = int32(*(*uint8)(unsafe.Add(a, _consts[21])))
	v = Fn2481(m, es, 72)
	a = m.M
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	w = s + v
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = v + 16
	a2 = 0
	*(*int32)(unsafe.Add(a, uint32(w))) = a2
	dk = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = dl
	Fn2575(m, v, a2, b+512)
	a = m.M
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = base.F64_convert_i32_u(v)
	ar = 72
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ar
	dm = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = do
	Fn1136(m, b+1216, b+496, b+480)
	a = m.M
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	goto b
ao:
	if 9218868437227405311 < base.I64_reinterpret_f64(q)&9223372036854775807 {
		a4 = 0
		goto aN
	}
	bB = float64(4.294967296e+09)
	O = base.F64_copysign(base.F64_sub(q, base.F64_mul(base.F64_trunc(base.F64_mul(q, float64(2.3283064365386963e-10))), bB)), q)
	if base.F64_lt(O, float64(0)) != 0 {
		goto aO
	}
	bC = O
aP:
	a4 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bC))
aN:
	a5 = a4
	goto ap
aO:
	bC = base.F64_add(O, bB)
	goto aP
}
func Fn666(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, G, aV, aW, aX, aY, aZ, l, H, I, j, a0, a1, a2, a3, a4 int64
	var a5, a6, k, J, a7, a8, a9, ba, bb, bc, bd, be, n, K, L, bf int64
	var bg, bh, bi, bj, bk, N, O, bl, bm, P, Q, bn, bo, bp, bq, br int64
	var bs, R, bt, bu, S, bv, bw, bx, by, bz, bA, T, bB, bC, bD, bE int64
	var U, V, W, bF, bG, X, bH, Y, Z, bI, bJ, bK, bL, bM, bN, aa int64
	var ab, bO, bP, o, bQ, ac, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0 int64
	var b1, b2, b3, b4, b5, ad, b6, b7, ae, af, b8, b9, ag, ca, cb, ah int64
	var cc, cd, ce, cf, ai, p, aj, ak, cg, ch, ci, cj, ck, cl, al, am int64
	var cm, cn, an, co, ao, cp, cq, ap, cr, cs, aq, ar, ct, cu, cv, cw int64
	var as, at, cx, cy, cz, cA, cB, cC, cD, cE, au, cF, cG, av, cH, cI int64
	var aw, cJ, cK, ax, ay, cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV int64
	var cW, cX, cY int64
	var cZ, b, c0, c1, d, c2, q, c3, az, c4, c5, aA, aB, aC, c6, aD int32
	var aE, aF, c7, c8, e, c9, da, db, dc, dd, de, df, dg, dh, di, dj int32
	var dk, dl, dm, dn, do, r, dp, dq, s, dr, ds, dt, du, dv, aG, dw int32
	var t, dx, dy, dz, dA, dB, dC, f, dD, dE, dF, dG, dH, dI, dJ, dK int32
	var dL, dM, dN, dO, dP, dQ, dR, dS, u, dT, dU, v, dV, dW, dX, dY int32
	var w, dZ, d0, g, d1, d2, d3, d4, d5, d6, d7, d8, d9, ea, eb, ec int32
	var ed, ee, ef, eg, eh, ei, ej, x, y, z, ek int32
	var el, aH, A, aI, em, aJ, en, h, aK, B, aL, eo, i, aM, C, aN float64
	var ep, D, eq, er, es, et, E, aO, aP, aQ, aR, eu, ev, ew, ex, aS float64
	var aT, F, ey, ez, eA, eB, aU, eC float64
	c = 0
	cZ = m.G0
	b = cZ - 1456
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = c
	Fn631(m, b+1424, l1)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	c1 = *(*int32)(unsafe.Add(a, _consts[0]))
	d = c1 + l1
	G = int64(*(*uint8)(unsafe.Add(a, uint32(d)+2400)))
	el = *(*float64)(unsafe.Add(a, uint32(d)+2392))
	*(*float64)(unsafe.Add(a, uint32(b)+1376)) = el
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = G
	aV = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = aV
	Fn2612(m, b+1360, b+896, 99096, 1265408)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	aW = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = 37
	aH = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+1392)) = aH
	q = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2048)))
	A = *(*float64)(unsafe.Add(a, uint32(d)+2040))
	*(*float64)(unsafe.Add(a, uint32(b)+1440)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = base.I64_extend_i32_u(q) & 255
	if 1 < uint32((q+-1)&255) {
		goto s
	}
	aI = float64(0)
	if base.F64_gt(A, aI)|base.F64_lt(A, aI) == 1 {
		goto i
	}
j:
	ah = int64(*(*uint8)(unsafe.Add(a, uint32(d)+3264)))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = ah
	ex = *(*float64)(unsafe.Add(a, uint32(d)+3256))
	*(*float64)(unsafe.Add(a, uint32(b)+1376)) = ex
	if ah != 1 {
		goto t
	}
	cc = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = cd
u:
	ai = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = ai
	aS = *(*float64)(unsafe.Add(a, uint32(b)+1440))
	aT = base.F64_add(aS, float64(1))
	*(*float64)(unsafe.Add(a, uint32(b)+1360)) = aT
	dC = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+3264)) = uint8(dC)
	*(*float64)(unsafe.Add(a, uint32(d)+3256)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = ai
	*(*float64)(unsafe.Add(a, uint32(b)+1344)) = aS
	F = *(*float64)(unsafe.Add(a, uint32(b)+1408))
	p = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	if p&-129 != 67 {
		goto k
	}
	f = base.I32_trunc_sat_f64_u(F)
	dD = *(*int32)(unsafe.Add(a, _consts[22]))
	if dD != f {
		goto v
	}
	dE = 0
	*(*int32)(unsafe.Add(a, _consts[23])) = dE
v:
	dF = *(*int32)(unsafe.Add(a, _consts[24]))
	if dF != f {
		goto w
	}
	dG = 0
	*(*int32)(unsafe.Add(a, _consts[25])) = dG
w:
	dH = *(*int32)(unsafe.Add(a, _consts[26]))
	if dH != f {
		goto x
	}
	dI = 0
	*(*int32)(unsafe.Add(a, _consts[27])) = dI
x:
	dJ = *(*int32)(unsafe.Add(a, _consts[28]))
	if dJ != f {
		goto y
	}
	dK = 0
	*(*int32)(unsafe.Add(a, _consts[29])) = dK
y:
	dL = *(*int32)(unsafe.Add(a, _consts[30]))
	if dL != f {
		goto z
	}
	dM = 0
	*(*int32)(unsafe.Add(a, _consts[31])) = dM
z:
	dN = *(*int32)(unsafe.Add(a, _consts[32]))
	if dN != f {
		goto A
	}
	dO = 0
	*(*int32)(unsafe.Add(a, _consts[33])) = dO
A:
	dP = *(*int32)(unsafe.Add(a, _consts[34]))
	if dP != f {
		goto B
	}
	dQ = 0
	*(*int32)(unsafe.Add(a, _consts[35])) = dQ
B:
	dR = *(*int32)(unsafe.Add(a, _consts[36]))
	if dR != f {
		goto k
	}
	dS = 0
	*(*int32)(unsafe.Add(a, _consts[37])) = dS
k:
	*(*float64)(unsafe.Add(a, uint32(b)+1360)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = p
	u = base.I32_wrap_i64(p)
	if u < 6 {
		goto b
	}
	if base.B2i32(base.I32_trunc_sat_f64_u(F) == 0)&base.B2i32(u == 7) != 0 {
		goto b
	}
	if u|128 == 195 {
		goto b
	}
	aj = 4674111890605998080
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = aj
	ak = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = ak
	cg = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ch
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ak
	Fn1127(m, b+1440, b+304, b+288)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	ci = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = cj
C:
	al = 4681547887744647168
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = al
	am = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = am
	cm = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cn
	Fn1168(m, b+1440, b+272, b+256)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = an
	co = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = co
	v = base.I32_wrap_i64(an)
	if v < 6 {
		goto c
	}
	ey = *(*float64)(unsafe.Add(a, uint32(b)+1296))
	if base.B2i32(v == 7)&base.B2i32(base.I32_trunc_sat_f64_u(ey) == 0) != 0 {
		goto c
	}
	if v|128 == 195 {
		goto c
	}
	ao = 195
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = ao
	cp = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cq
	ap = 4674111890605998080
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ao
	Fn1127(m, b+1280, b+240, b+224)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
D:
	aq = 4681618806244638720
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = aq
	ar = 195
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = ar
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cu
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ar
	Fn1168(m, b+1440, b+208, b+192)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	cv = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = cw
	as = 4629700416936869888
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = as
	at = 1
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = at
	cx = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cy
	Fn1408(m, b+1248, b+176, b+160)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	cz = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	if cz != 1 {
		goto l
	}
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	if cA != 1 {
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = 1
	ez = *(*float64)(unsafe.Add(a, uint32(b)+1264))
	eA = *(*float64)(unsafe.Add(a, uint32(b)+1248))
	*(*float64)(unsafe.Add(a, uint32(b)+1232)) = base.F64_add(ez, eA)
d:
	cH = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = cI
E:
	aw = 195
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = aw
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cK
	ax = 4681547887744647168
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aw
	Fn1168(m, b+1408, b+80, b+64)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
F:
	aU = *(*float64)(unsafe.Add(a, uint32(b)+1408))
	ay = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	if ay&-129 != 67 {
		goto m
	}
	g = base.I32_trunc_sat_f64_u(aU)
	d1 = *(*int32)(unsafe.Add(a, _consts[22]))
	if d1 != g {
		goto G
	}
	d2 = 0
	*(*int32)(unsafe.Add(a, _consts[23])) = d2
G:
	d3 = *(*int32)(unsafe.Add(a, _consts[24]))
	if d3 != g {
		goto H
	}
	d4 = 0
	*(*int32)(unsafe.Add(a, _consts[25])) = d4
H:
	d5 = *(*int32)(unsafe.Add(a, _consts[26]))
	if d5 != g {
		goto I
	}
	d6 = 0
	*(*int32)(unsafe.Add(a, _consts[27])) = d6
I:
	d7 = *(*int32)(unsafe.Add(a, _consts[28]))
	if d7 != g {
		goto J
	}
	d8 = 0
	*(*int32)(unsafe.Add(a, _consts[29])) = d8
J:
	d9 = *(*int32)(unsafe.Add(a, _consts[30]))
	if d9 != g {
		goto K
	}
	ea = 0
	*(*int32)(unsafe.Add(a, _consts[31])) = ea
K:
	eb = *(*int32)(unsafe.Add(a, _consts[32]))
	if eb != g {
		goto L
	}
	ec = 0
	*(*int32)(unsafe.Add(a, _consts[33])) = ec
L:
	ed = *(*int32)(unsafe.Add(a, _consts[34]))
	if ed != g {
		goto M
	}
	ee = 0
	*(*int32)(unsafe.Add(a, _consts[35])) = ee
M:
	ef = *(*int32)(unsafe.Add(a, _consts[36]))
	if ef != g {
		goto m
	}
	eg = 0
	*(*int32)(unsafe.Add(a, _consts[37])) = eg
m:
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = ay
	*(*float64)(unsafe.Add(a, uint32(b)+1392)) = aU
	eh = *(*int32)(unsafe.Add(a, uint32(b)+1432))
	if eh == 0 {
		goto N
	}
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cO
	Fn1531(m, b+1440, b+48, 87936, b+32, 1265480, 1)
	a = m.M
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	cP = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = cQ
	ej = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ej == 0 {
		goto O
	}
	cR = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cU
	x = b + 16
	y = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if y < 6 {
		goto n
	}
	if y&2147483519 == 67 {
		goto n
	}
	eC = *(*float64)(unsafe.Add(a, uint32(x)))
	if base.B2i32(y != 7)|base.B2i32(base.I32_trunc_sat_f64_u(eC) != 0) != 0 {
		z = x
		goto P
	}
n:
	z = b
P:
	cV = *(*int64)(unsafe.Add(a, uint32(z)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(z)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cW
Q:
	m.G0 = b + 1456
	return
a:
	return
i:
	em = *(*float64)(unsafe.Add(a, uint32(d)+1896))
	*(*float64)(unsafe.Add(a, uint32(b)+1328)) = em
	az = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1920)))
	l = int64(*(*uint8)(unsafe.Add(a, uint32(d)+1904)))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = 37
	aJ = *(*float64)(unsafe.Add(a, uint32(d)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+1360)) = aH
	H = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = H
	*(*float64)(unsafe.Add(a, uint32(b)+1344)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = base.I64_extend_i32_u(az) & 255
	I = int64(*(*uint8)(unsafe.Add(a, uint32(d)+640)))
	en = *(*float64)(unsafe.Add(a, uint32(d)+632))
	*(*float64)(unsafe.Add(a, uint32(b)+1312)) = en
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = I
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = j
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = H
	Fn1682(m, b+1296, b+864, b+848, b+832)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	if a1 == 1 {
		aA = b + 1376
		goto R
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = a3
	Fn1001(m, b+1440, b+816)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	aA = b + 1440
R:
	h = *(*float64)(unsafe.Add(a, uint32(aA)))
	if base.F64_lt(base.F64_abs(h), float64(9.223372036854776e+18)) == 0 {
		goto S
	}
	aC = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(h))
T:
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	if a4 == 1 {
		aD = b + 1296
		goto U
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = a6
	Fn1001(m, b+1184, b+800)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	aD = b + 1184
U:
	eo = *(*float64)(unsafe.Add(a, uint32(aD)))
	i = base.F64_add(base.F64_sub(float64(32), eo), float64(-1))
	if base.F64_lt(base.F64_abs(i), float64(9.223372036854776e+18)) == 0 {
		goto V
	}
	aF = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(i))
W:
	*(*float64)(unsafe.Add(a, uint32(b)+1280)) = base.F64_convert_i32_s(aC & base.I32_rotl(int32(-2), aF))
	k = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = k
	J = 4629700416936869888
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = k
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = a7
	Fn1408(m, b+1264, b+784, b+768)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	if a8 != 1 {
		goto o
	}
	if az&255 != 1 {
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = 1
	ep = *(*float64)(unsafe.Add(a, uint32(b)+1264))
	*(*float64)(unsafe.Add(a, uint32(b)+1344)) = base.F64_add(aJ, ep)
X:
	D = *(*float64)(unsafe.Add(a, uint32(b)+1408))
	n = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	if n&-129 != 67 {
		goto p
	}
	e = base.I32_trunc_sat_f64_u(D)
	c9 = *(*int32)(unsafe.Add(a, _consts[22]))
	if c9 != e {
		goto Y
	}
	da = 0
	*(*int32)(unsafe.Add(a, _consts[23])) = da
Y:
	db = *(*int32)(unsafe.Add(a, _consts[24]))
	if db != e {
		goto Z
	}
	dc = 0
	*(*int32)(unsafe.Add(a, _consts[25])) = dc
Z:
	dd = *(*int32)(unsafe.Add(a, _consts[26]))
	if dd != e {
		goto aa
	}
	de = 0
	*(*int32)(unsafe.Add(a, _consts[27])) = de
aa:
	df = *(*int32)(unsafe.Add(a, _consts[28]))
	if df != e {
		goto ab
	}
	dg = 0
	*(*int32)(unsafe.Add(a, _consts[29])) = dg
ab:
	dh = *(*int32)(unsafe.Add(a, _consts[30]))
	if dh != e {
		goto ac
	}
	di = 0
	*(*int32)(unsafe.Add(a, _consts[31])) = di
ac:
	dj = *(*int32)(unsafe.Add(a, _consts[32]))
	if dj != e {
		goto ad
	}
	dk = 0
	*(*int32)(unsafe.Add(a, _consts[33])) = dk
ad:
	dl = *(*int32)(unsafe.Add(a, _consts[34]))
	if dl != e {
		goto ae
	}
	dm = 0
	*(*int32)(unsafe.Add(a, _consts[35])) = dm
ae:
	dn = *(*int32)(unsafe.Add(a, _consts[36]))
	if dn != e {
		goto p
	}
	do = 0
	*(*int32)(unsafe.Add(a, _consts[37])) = do
p:
	*(*float64)(unsafe.Add(a, uint32(b)+1376)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = n
	r = base.I32_wrap_i64(n)
	if r < 6 {
		goto e
	}
	if base.B2i32(base.I32_trunc_sat_f64_u(D) == 0)&base.B2i32(r == 7) != 0 {
		goto e
	}
	if r|128 == 195 {
		goto e
	}
	K = 4674111890605998080
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = K
	L = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = L
	bf = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = L
	Fn1127(m, b+1440, b+720, b+704)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	bh = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = bi
af:
	N = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = N
	O = 4681547887744647168
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = N
	bl = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bm
	Fn1168(m, b+1312, b+688, b+672)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+1320))
	if s < 6 {
		goto f
	}
	eq = *(*float64)(unsafe.Add(a, uint32(b)+1312))
	if base.B2i32(s == 7)&base.B2i32(base.I32_trunc_sat_f64_u(eq) == 0) != 0 {
		goto f
	}
	if s|128 == 195 {
		goto f
	}
	P = 4674111890605998080
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = P
	Q = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = Q
	bn = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = Q
	Fn1127(m, b+1440, b+656, b+640)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	bp = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = bq
ag:
	R = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = R
	bt = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bu
	S = 4681618256488824832
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = R
	Fn1168(m, b+1280, b+624, b+608)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	bv = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	if bv != 1 {
		goto q
	}
	bw = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	if bw != 1 {
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = 1
	er = *(*float64)(unsafe.Add(a, uint32(b)+1280))
	es = *(*float64)(unsafe.Add(a, uint32(b)+1344))
	*(*float64)(unsafe.Add(a, uint32(b)+1408)) = base.F64_add(er, es)
ah:
	T = int64(*(*uint8)(unsafe.Add(a, uint32(d)+2960)))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = T
	et = *(*float64)(unsafe.Add(a, uint32(d)+2952))
	*(*float64)(unsafe.Add(a, uint32(b)+1376)) = et
	if T != 1 {
		goto ai
	}
	bB = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = bC
aj:
	U = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = U
	E = *(*float64)(unsafe.Add(a, uint32(b)+1440))
	aO = float64(1)
	aP = base.F64_add(E, aO)
	*(*float64)(unsafe.Add(a, uint32(b)+1360)) = aP
	dv = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+2960)) = uint8(dv)
	*(*float64)(unsafe.Add(a, uint32(d)+2952)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = U
	*(*float64)(unsafe.Add(a, uint32(b)+1344)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = 2
	aQ = float64(0)
	aG = base.F64_gt(E, aQ)
	if aG != 0 {
		goto ak
	}
	aR = aQ
al:
	*(*float64)(unsafe.Add(a, uint32(b)+1376)) = aR
	if aG == 0 {
		goto am
	}
	V = 4629700416936869888
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = V
	W = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = W
	bF = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = W
	Fn1408(m, b+1440, b+544, b+528)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = X
	bH = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = bH
	t = base.I32_wrap_i64(X)
	if t < 6 {
		goto g
	}
	eu = *(*float64)(unsafe.Add(a, uint32(b)+1360))
	if base.B2i32(t == 7)&base.B2i32(base.I32_trunc_sat_f64_u(eu) == 0) != 0 {
		goto g
	}
	if t|128 == 195 {
		goto g
	}
	Y = 4674111890605998080
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = Y
	Z = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = Z
	bI = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = Z
	Fn1127(m, b+1440, b+512, b+496)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	bK = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = bL
an:
	aa = 4679397792756531200
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = aa
	ab = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ab
	bO = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bP
	Fn1168(m, b+1440, b+480, b+464)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = o
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = bQ
	ac = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	if ac&4294967167 != 67 {
		goto ao
	}
	if o&4294967167 != 67 {
		goto h
	}
	bR = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bU
	Fn2587(m, b+1440, b+416, b+400)
	a = m.M
	bV = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = bW
r:
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = b4
am:
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	if b5&4294967167 != 67 {
		goto ap
	}
	ad = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = ad
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = b7
	ae = 4681547887744647168
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ad
	Fn2587(m, b+1376, b+352, b+336)
	a = m.M
aq:
	ca = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = cb
	goto F
s:
	if q&255 == 0 {
		goto j
	}
	aY = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = aZ
	c3 = Fn2487(m, b+880)
	a = m.M
	if c3 == 0 {
		goto j
	}
	goto i
S:
	if 9218868437227405311 < base.I64_reinterpret_f64(h)&9223372036854775807 {
		aB = 0
		goto ar
	}
	aK = float64(4.294967296e+09)
	B = base.F64_copysign(base.F64_sub(h, base.F64_mul(base.F64_trunc(base.F64_mul(h, float64(2.3283064365386963e-10))), aK)), h)
	if base.F64_lt(B, float64(0)) != 0 {
		goto as
	}
	aL = B
at:
	aB = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aL))
ar:
	aC = aB
	goto T
as:
	aL = base.F64_add(B, aK)
	goto at
V:
	if 9218868437227405311 < base.I64_reinterpret_f64(i)&9223372036854775807 {
		aE = 0
		goto au
	}
	aM = float64(4.294967296e+09)
	C = base.F64_copysign(base.F64_sub(i, base.F64_mul(base.F64_trunc(base.F64_mul(i, float64(2.3283064365386963e-10))), aM)), i)
	if base.F64_lt(C, float64(0)) != 0 {
		goto av
	}
	aN = C
aw:
	aE = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aN))
au:
	aF = aE
	goto W
av:
	aN = base.F64_add(C, aM)
	goto aw
o:
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bc
	Fn1501(m, b+1440, b+752, b+736)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	bd = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = be
	goto X
e:
	bj = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = bk
	goto af
f:
	br = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = bs
	goto ag
q:
	bx = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bA
	Fn1501(m, b+1408, b+592, b+576)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	goto ah
ai:
	bD = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bE
	Fn989(m, b+1440, b+560)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	goto aj
ak:
	aR = aO
	goto al
g:
	bM = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = bN
	goto an
h:
	bX = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = b0
	Fn1004(m, b+1440, b+448, b+432)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = b2
	goto r
ao:
	if ac != 1 {
		goto h
	}
	if o != 1 {
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = 1
	ev = *(*float64)(unsafe.Add(a, uint32(b)+1408))
	ew = *(*float64)(unsafe.Add(a, uint32(b)+1296))
	*(*float64)(unsafe.Add(a, uint32(b)+1280)) = base.F64_add(ev, ew)
	goto r
ap:
	af = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = af
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = b9
	ag = 4681547887744647168
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = af
	Fn1004(m, b+1376, b+384, b+368)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	goto aq
t:
	ce = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cf
	Fn989(m, b+1440, b+320)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	goto u
b:
	ck = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = cl
	goto C
c:
	cr = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = cs
	goto D
l:
	cB = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cE
	Fn1501(m, b+1232, b+144, b+128)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+1240))
	if w < 6 {
		goto d
	}
	eB = *(*float64)(unsafe.Add(a, uint32(b)+1232))
	if base.B2i32(w == 7)&base.B2i32(base.I32_trunc_sat_f64_u(eB) == 0) != 0 {
		goto d
	}
	if w|128 == 195 {
		goto d
	}
	au = 195
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = au
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cG
	av = 4674111890605998080
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = au
	Fn1127(m, b+1216, b+112, b+96)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	goto E
N:
	Fn2501(m, 42, 67560)
	a = m.M
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
O:
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cY
	goto Q
}
func Fn718(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var c, aZ, a0, N, a1, a2, z, a3, a4, A, a5, O, B, P, Q, a6 int64
	var a7, a8, a9, R, S, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk int64
	var bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw, bx, by, bz, bA int64
	var bB, bC, bD, bE, bF, T, U, V, o, bG, bH, bI, bJ, bK, bL, bM int64
	var bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, W, b0, X int64
	var Y, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, Z, ce int64
	var p, aa, cf, cg, ch, ci, ab, ac, ad, cj, ck, cl, cm, cn, co, cp int64
	var cq, cr, cs, ct, cu, ae, cv, cw, cx, cy, cz, cA, cB, cC, cD, cE int64
	var cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, af, cT int64
	var ag, i, ah, ai, aj, ak, cU, cV, cW, cX, cY, cZ, al, am, c0, c1 int64
	var an, ao, ap, aq, c2, C, ar, as, c3, c4, c5, c6, c7, c8, c9, da int64
	var db, dc, dd, de, at, au, h, av, aw, ax, df, f, dg, dh, di, dj int64
	var dk, b, dl, dm, D, e, q, ay, dn, do, dp, dq, dr, ds, dt, du int32
	var dv, dw, dx, dy, dz, dA, dB, dC, dD, dE, dF, dG, dH, dI, dJ, dK int32
	var az, dL, aA, aB, E, r, dM, dN, dO, dP, s, dQ, dR, t, aC, aD int32
	var aE, g, dS, aF, dT, dU, dV, dW, dX, dY, dZ, d0, d1, d2, d3, d4 int32
	var k, F, d5, d, aG, d6, aH, G, d7, d8, d9, ea, eb, ec, ed, aI int32
	var ee, aJ, aK, H, u, ef, eg, eh, ei, v, ej, ek, w, aL, aM, aN int32
	var el, em, en, eo, ep, I, J, K, eq, er, es, et, eu, aO, aP, aQ int32
	var L, x, ev, ew, ex, l, y, aR, ey, ez, eA, eB int32
	var aS, aT, j, eC, eD, eE, eF, aU, aV, aW, eG, eH, eI, eJ, eK, eL float64
	var eM, eN, eO, eP, eQ, eR, eS, eT, eU, eV, eW, eX, aX, aY, n, eY float64
	_ = dG
	c = 0
	dk = m.G0
	b = dk - 1568
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = c
	aZ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = a0
	Fn676(m, b+1552, b+1096)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	if 1 < uint64(N+-1) {
		goto o
	}
	aS = *(*float64)(unsafe.Add(a, uint32(b)+1552))
	aT = float64(0)
	if base.F64_gt(aS, aT)|base.F64_lt(aS, aT) == 1 {
		goto e
	}
f:
	eu = *(*int32)(unsafe.Add(a, _consts[0]))
	aO = 72
	aP = int32(*(*uint8)(unsafe.Add(a, _consts[21])))
	aQ = int32(*(*uint16)(unsafe.Add(a, uint32(aP<<1)+uint32(_consts[2]))))
	L = aP * 12
	x = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[3])))
	ev = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[4])))
	if uint32(ev) <= uint32(x) {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[3]))) = x + aQ
	ew = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*uint8)(unsafe.Add(a, uint32(ew+int32(uint32(x)>>4)))) = uint8(aO)
	l = x
q:
	y = eu + l
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = l + 16
	aR = 0
	*(*int32)(unsafe.Add(a, uint32(y))) = aR
	at = 4643967679818891264
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = at
	au = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = at
	Fn2574(m, l, aR, b+152)
	a = m.M
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = 1
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = h
	av = 4643967679818891264
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = h
	aw = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = aw
	*(*float64)(unsafe.Add(a, uint32(b)+1264)) = base.F64_convert_i32_u(l)
	ax = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ax
	df = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = df
	Fn776(m, b+1520, b+136, b+120, b+104, b+88)
	a = m.M
	ez = m.ExcPending
	if ez != 0 {
		goto a
	}
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = f
	dg = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dh
	Fn984(m, b+1248, b+72, b+56, b+40, b+24)
	a = m.M
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
	di = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dj
	Fn2499(m, b+8)
	a = m.M
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
e:
	j = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+1520)) = j
	z = 37
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = z
	D = *(*int32)(unsafe.Add(a, _consts[0]))
	e = D + l1
	eC = *(*float64)(unsafe.Add(a, uint32(e)+uint32(_consts[38])))
	a3 = int64(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[39]))))
	*(*float64)(unsafe.Add(a, uint32(b)+1520)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = z
	eD = *(*float64)(unsafe.Add(a, uint32(e)+uint32(_consts[40])))
	a4 = int64(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[41]))))
	*(*float64)(unsafe.Add(a, uint32(b)+1520)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = 2
	A = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = a3
	*(*float64)(unsafe.Add(a, uint32(b)+1472)) = eC
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = a4
	*(*float64)(unsafe.Add(a, uint32(b)+1456)) = eD
	eE = *(*float64)(unsafe.Add(a, uint32(e)+uint32(_consts[42])))
	a5 = int64(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[43]))))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = a5
	*(*float64)(unsafe.Add(a, uint32(b)+1440)) = eE
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = A
	O = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = O
	eF = *(*float64)(unsafe.Add(a, uint32(l6)))
	q = base.I32_trunc_sat_f64_u(eF)
	B = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	P = B & 4294967295
	if P == O {
		goto r
	}
	ay = base.B2i32(q != 0)
s:
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+1520)) = base.F64_convert_i32_u((base.B2i32(P != 0) | ay) & 1)
t:
	Q = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	if 1 < uint64(Q+-1) {
		goto u
	}
	aV = *(*float64)(unsafe.Add(a, uint32(b)+1520))
	aW = float64(0)
	if base.F64_gt(aV, aW)|base.F64_lt(aV, aW) == 1 {
		goto g
	}
b:
	bA = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = bD
	if B == 0 {
		goto h
	}
	if B != 7 {
		goto v
	}
	if q == 0 {
		goto h
	}
v:
	bE = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = bF
w:
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1376)) = j
	T = int64(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[44]))))
	eQ = *(*float64)(unsafe.Add(a, uint32(e)+uint32(_consts[45])))
	*(*float64)(unsafe.Add(a, uint32(b)+1360)) = eQ
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = T
	U = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = U
	V = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = V
	o = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = o
	bG = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = o
	bI = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = T
	bY = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bY
	Fn713(m, b+1552, l1, b+872, b+856, b+840, b+824, b+808, b+792, b+776, b+760, b+744, b+728, b+712, b+696)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = bZ
	W = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(l5))) = W
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = W
	b0 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = b0
	X = 0
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = X
	Y = 7
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = X
	dG = Fn2487(m, b+680)
	a = m.M
	b1 = int64(*(*uint8)(unsafe.Add(a, uint32(e)+3456)))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = b1
	eR = *(*float64)(unsafe.Add(a, uint32(e)+3448))
	*(*float64)(unsafe.Add(a, uint32(b)+1408)) = eR
	dH = *(*int32)(unsafe.Add(a, uint32(b)+1528))
	if dH == 0 {
		goto x
	}
	b2 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = b5
	Fn1531(m, b+1552, b+664, 67600, b+648, 1316096, 1)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = b9
	Fn2612(m, b+1520, b+632, 69792, 1316168)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	ca = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(l6)+8)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(l6))) = cb
	Fn693(m, b+1504, l1)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	cc = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = cd
	Fn679(m, b+1552, b+616)
	a = m.M
	Z = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = Z
	ce = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = ce
	eS = *(*float64)(unsafe.Add(a, uint32(b)+1504))
	az = b + 1152
	dL = 5
	aA = int32(*(*uint8)(unsafe.Add(a, _consts[46])))
	aB = int32(*(*uint16)(unsafe.Add(a, uint32(aA<<1)+uint32(_consts[2]))))
	E = aA * 12
	r = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[3])))
	dM = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[4])))
	if uint32(dM) <= uint32(r) {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[3]))) = r + aB
	dN = *(*int32)(unsafe.Add(a, _consts[5]))
	dO = 7
	*(*uint8)(unsafe.Add(a, uint32(dN+int32(uint32(r)>>4)))) = uint8(dO)
	s = r
z:
	*(*int64)(unsafe.Add(a, uint32(az)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(az))) = base.F64_convert_i32_u(s)
	dQ = 0
	dR = *(*int32)(unsafe.Add(a, _consts[0]))
	t = dR + s
	*(*uint16)(unsafe.Add(a, uint32(t)+2)) = uint16(dL)
	*(*uint16)(unsafe.Add(a, uint32(t))) = uint16(dQ)
	*(*int64)(unsafe.Add(a, uint32(t)+4)) = 65536
	aC = s + 16
	aD = 2147483647
	if uint32(aC) < uint32(aD) {
		goto A
	}
	aE = aD
B:
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = aE
	eT = *(*float64)(unsafe.Add(a, uint32(b)+1152))
	g = D + base.I32_trunc_sat_f64_u(eT)
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(Z)
	*(*int32)(unsafe.Add(a, uint32(g)+17)) = 117901057
	*(*float64)(unsafe.Add(a, uint32(g)+24)) = eS
	p = 0
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = p
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = p
	*(*int64)(unsafe.Add(a, uint32(g)+48)) = p
	*(*int64)(unsafe.Add(a, uint32(g)+56)) = p
	dS = 5
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(dS)
	aF = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[47])))
	if aF != 0 {
		goto C
	}
	dT = Fn2581(m, 91408)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1552)) = base.F64_convert_i32_u(dT)
	aa = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = aa
	cf = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ch
	Fn1456(m, b+1536, b+600, 1059992, b+584)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
D:
	ci = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = ci
	ab = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = ab
	if base.I32_wrap_i64(ab) == 0 {
		goto E
	}
	ac = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = ac
	ad = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = ad
	cj = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = ck
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = ad
	Fn1531(m, b+1552, b+568, 71024, b+552, 1316240, 1)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	cl = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = cs
	Fn688(m, b+1552, l1, b+536, b+520, b+504)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	ct = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = cu
	Fn2612(m, b+1552, b+488, 69792, 1316312)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = ae
	cv = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = cv
	if base.I32_wrap_i64(ae) == 0 {
		goto F
	}
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = cz
	Fn1531(m, b+1408, b+472, 88040, b+456, 1316384, 1)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	cA = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cD
	Fn677(m, b+1552, b+440, b+424)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	cE = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cF
	Fn699(m, b+1552, l1, b+408)
	a = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1408)) = j
	cG = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = cH
	cI = int64(*(*uint8)(unsafe.Add(a, uint32(e)+752)))
	eU = *(*float64)(unsafe.Add(a, uint32(e)+744))
	*(*float64)(unsafe.Add(a, uint32(b)+1392)) = eU
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cK
	Fn2612(m, b+1376, b+392, 69792, 1316456)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	cL = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cQ
	Fn1685(m, b+1552, b+376, b+360, b+344)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	cR = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cS
	Fn281(m, b+1552, l1, b+328)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1520)) = j
	af = int64(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[48]))))
	eV = *(*float64)(unsafe.Add(a, uint32(e)+uint32(_consts[49])))
	*(*float64)(unsafe.Add(a, uint32(b)+1408)) = eV
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = af
	cT = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cT
	k = b + 1120
	F = b + 312
	d5 = m.G0
	d = d5 - 48
	m.G0 = d
	aG = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if aG == 6 {
		goto G
	}
	if aG != 33 {
		goto H
	}
	d6 = 0
	aH = *(*int32)(unsafe.Add(a, _consts[0]))
	eW = *(*float64)(unsafe.Add(a, uint32(F)))
	G = aH + base.I32_trunc_sat_f64_u(eW)
	d7 = *(*int32)(unsafe.Add(a, uint32(G)))
	if d7 == d6 {
		goto I
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(G)+8))
	if d8 != 0 {
		goto J
	}
I:
	ag = 0
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = ag
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = ag
c:
	ai = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = aj
	*(*int64)(unsafe.Add(a, uint32(d))) = aj
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = ai
	Fn1221(m, k, d)
	a = m.M
i:
	m.G0 = d + 48
	ak = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	if 1 < uint64(ak+-1) {
		goto K
	}
	aX = *(*float64)(unsafe.Add(a, uint32(b)+1120))
	aY = float64(0)
	if base.F64_gt(aX, aY)|base.F64_lt(aX, aY) == 1 {
		goto j
	}
k:
	Fn2501(m, 42, 68104)
	a = m.M
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	if N == 0 {
		goto f
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = a2
	dm = Fn2487(m, b+1080)
	a = m.M
	if dm == 0 {
		goto f
	}
	goto e
r:
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = 2
	if q != 0 {
		goto L
	}
	aU = float64(0)
M:
	*(*float64)(unsafe.Add(a, uint32(b)+1520)) = aU
	if q == 0 {
		goto t
	}
	ay = 1
	goto s
L:
	aU = float64(1)
	goto M
g:
	a8 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = a9
	Fn2612(m, b+1392, b+1048, 105632, 1315304)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	dp = *(*int32)(unsafe.Add(a, uint32(b)+1400))
	if dp == 2 {
		goto N
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = 0
l:
	ba = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = bb
	Fn2612(m, b+1360, b+1032, 99096, 1315376)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	dr = *(*int32)(unsafe.Add(a, uint32(b)+1368))
	if dr != 0 {
		goto O
	}
	eH = *(*float64)(unsafe.Add(a, uint32(b)+1360))
	if base.I32_trunc_sat_f64_u(eH) == 0 {
		goto P
	}
O:
	bc = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = bd
	Fn2612(m, b+1552, b+1016, 99096, 1315448)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	be = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = be
	eI = *(*float64)(unsafe.Add(a, uint32(b)+1552))
	*(*float64)(unsafe.Add(a, uint32(b)+1488)) = eI
P:
	bf = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = bg
	Fn2612(m, b+1552, b+1000, 91504, 1315520)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	du = *(*int32)(unsafe.Add(a, uint32(b)+1560))
	if du != 0 {
		goto Q
	}
	eJ = *(*float64)(unsafe.Add(a, uint32(b)+1552))
	if base.I32_trunc_sat_f64_u(eJ) == 0 {
		goto R
	}
Q:
	bh = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = bi
	Fn2612(m, b+1552, b+984, 91504, 1315592)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	bj = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = bj
	eK = *(*float64)(unsafe.Add(a, uint32(b)+1552))
	*(*float64)(unsafe.Add(a, uint32(b)+1472)) = eK
R:
	bk = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = bl
	Fn2612(m, b+1552, b+968, 91648, 1315664)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	dx = *(*int32)(unsafe.Add(a, uint32(b)+1560))
	if dx != 0 {
		goto S
	}
	eL = *(*float64)(unsafe.Add(a, uint32(b)+1552))
	if base.I32_trunc_sat_f64_u(eL) == 0 {
		goto T
	}
S:
	bm = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = bn
	Fn2612(m, b+1552, b+952, 91648, 1315736)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	bo = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = bo
	eM = *(*float64)(unsafe.Add(a, uint32(b)+1552))
	*(*float64)(unsafe.Add(a, uint32(b)+1456)) = eM
T:
	bp = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = bq
	Fn2612(m, b+1552, b+936, 99488, 1315808)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	dA = *(*int32)(unsafe.Add(a, uint32(b)+1560))
	if dA != 0 {
		goto U
	}
	eN = *(*float64)(unsafe.Add(a, uint32(b)+1552))
	if base.I32_trunc_sat_f64_u(eN) == 0 {
		goto V
	}
U:
	br = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = bs
	Fn2612(m, b+1552, b+920, 99488, 1315880)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	bt = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = bt
	eO = *(*float64)(unsafe.Add(a, uint32(b)+1552))
	*(*float64)(unsafe.Add(a, uint32(b)+1440)) = eO
V:
	bu = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = bv
	Fn2612(m, b+1552, b+904, 100160, 1315952)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	dD = *(*int32)(unsafe.Add(a, uint32(b)+1560))
	if dD != 0 {
		goto W
	}
	eP = *(*float64)(unsafe.Add(a, uint32(b)+1552))
	if base.I32_trunc_sat_f64_u(eP) == 0 {
		goto b
	}
W:
	bw = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = bx
	Fn2612(m, b+1344, b+888, 100160, 1316024)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	by = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = bz
	goto b
u:
	if Q == 0 {
		goto b
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = a7
	dn = Fn2487(m, b+1064)
	a = m.M
	if dn == 0 {
		goto b
	}
	goto g
N:
	eG = *(*float64)(unsafe.Add(a, uint32(b)+1392))
	if base.I32_trunc_sat_f64_u(eG) != 1 {
		goto l
	}
	R = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = R
	S = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = R
	goto l
h:
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = 0
	goto w
F:
	Fn2501(m, 42, 67560)
	a = m.M
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
E:
	Fn2501(m, 42, 67560)
	a = m.M
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	Fn2501(m, 42, 67560)
	a = m.M
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	dP = Fn2503(m, aB, 7)
	a = m.M
	s = dP
	goto z
A:
	aE = aC
	goto B
C:
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(aF)
	goto D
G:
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 2
	ea = *(*int32)(unsafe.Add(a, _consts[0]))
	eX = *(*float64)(unsafe.Add(a, uint32(F)))
	eb = *(*int32)(unsafe.Add(a, uint32(ea+base.I32_trunc_sat_f64_u(eX))))
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(eb)+uint32(_consts[50]))))
	*(*float64)(unsafe.Add(a, uint32(k))) = base.F64_convert_i32_u(int32(uint32(ec)>>4) & 1)
	goto i
H:
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(k))) = 0
	goto i
J:
	d9 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	i = *(*int64)(unsafe.Add(a, uint32(aH+d9)))
	if i == 0 {
		ah = 0
		*(*int64)(unsafe.Add(a, uint32(d)+40)) = ah
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = ah
		goto c
	}
	if !(18444492273895866367 < uint64(i)) {
		*(*int64)(unsafe.Add(a, uint32(d)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = i
		goto c
	}
	if i&4398046511104 != 0 {
		Fn2482(m, d+32, i)
		a = m.M
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = int64(uint64(i)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto c
j:
	aI = b + 1552
	ee = 2
	aJ = int32(*(*uint8)(unsafe.Add(a, _consts[1])))
	aK = int32(*(*uint16)(unsafe.Add(a, uint32(aJ<<1)+uint32(_consts[2]))))
	H = aJ * 12
	u = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[3])))
	ef = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[4])))
	if uint32(ef) <= uint32(u) {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[3]))) = u + aK
	eg = *(*int32)(unsafe.Add(a, _consts[5]))
	eh = 7
	*(*uint8)(unsafe.Add(a, uint32(eg+int32(uint32(u)>>4)))) = uint8(eh)
	v = u
Y:
	*(*int64)(unsafe.Add(a, uint32(aI)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(aI))) = base.F64_convert_i32_u(v)
	ej = 0
	ek = *(*int32)(unsafe.Add(a, _consts[0]))
	w = ek + v
	*(*uint16)(unsafe.Add(a, uint32(w)+2)) = uint16(ee)
	*(*uint16)(unsafe.Add(a, uint32(w))) = uint16(ej)
	*(*int64)(unsafe.Add(a, uint32(w)+4)) = 65536
	aL = v + 16
	aM = 2147483647
	if uint32(aL) < uint32(aM) {
		goto Z
	}
	aN = aM
aa:
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = aN
	cW = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cZ
	Fn2612(m, b+1552, b+280, 328, 1316528)
	a = m.M
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = am
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = c1
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = al
	Fn1148(m, b+1552, b+264, b+248)
	a = m.M
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	n = *(*float64)(unsafe.Add(a, uint32(l5)))
	an = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	ao = an + -1
	if 3 < uint64(ao) {
		goto d
	}
	switch base.I32_wrap_i64(ao) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto ab
	}
	ap = base.I64_reinterpret_f64(n)
	if 18444492273895866367 < uint64(ap) {
		goto ac
	}
	aq = ap
ad:
	C = aq
m:
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = C
	ar = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = as
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = c4
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = as
	Fn1718(m, b+1552, b+232, b+216, b+200, 1, b+1112)
	a = m.M
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = c6
	ep = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ep == 0 {
		goto ae
	}
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = da
	I = b + 184
	J = *(*int32)(unsafe.Add(a, uint32(I)+8))
	if J < 6 {
		goto n
	}
	if J&2147483519 == 67 {
		goto n
	}
	eY = *(*float64)(unsafe.Add(a, uint32(I)))
	if base.B2i32(J != 7)|base.B2i32(base.I32_trunc_sat_f64_u(eY) != 0) != 0 {
		K = I
		goto af
	}
n:
	K = b + 168
af:
	db = *(*int64)(unsafe.Add(a, uint32(K)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(K)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dc
ag:
	m.G0 = b + 1568
	return
K:
	if ak == 0 {
		goto k
	}
	cU = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cV
	ed = Fn2487(m, b+296)
	a = m.M
	if ed == 0 {
		goto k
	}
	goto j
X:
	ei = Fn2503(m, aK, 7)
	a = m.M
	v = ei
	goto Y
Z:
	aN = aL
	goto aa
d:
	C = an<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(n)) | -2251799813685248
	goto m
ab:
	if base.F64_ge(n, float64(0)) == 0 {
		goto ah
	}
	if base.F64_lt(n, float64(4.294967296e+09)) != 0 {
		goto d
	}
ah:
	c2 = Fn2603(m, n)
	a = m.M
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	C = c2
	goto m
ac:
	aq = 9221120237041090560
	goto ad
ae:
	dd = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(l0))) = de
	goto ag
p:
	ex = Fn2503(m, aQ, aO)
	a = m.M
	l = ex
	goto q
}
func Fn764(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var f, bf, bg, bh, bi, bj, bk, aa, ab, ac, ad, bl, bm, ae, af, ag int64
	var bn, ah, bo, bp, bq, br, ai, i, aj, ak, bs, bt, bu, bv, bw, bx int64
	var al, by, bz, bA, v, bB, bC, bD, r, am, bE, bF, bG, j, bH, G int64
	var an, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, H int64
	var bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb int64
	var cc, cd, ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, co, cp, cq, cr int64
	var cs, ct, cu, cv, cw, cx, cy, cz, cA, cB, cC, cD, cE, cF, cG, cH int64
	var cI, cJ, cK, cL, cM, cN, ao, cO, cP, ap, w, cQ, cR, cS, cT, aq int64
	var ar, cU, cV, as, x, at, cW, cX, au, av, cY, cZ, aw, c0, c1, c2 int64
	var ax, c3, c4, c5, c6, c7, c8, l, n, ay, az, c9, da, db, dc, dd int64
	var de, df, dg, dh, di, y, dj, dk, dl, dm, dn, do, dp, dq, dr, ds int64
	var dt, du, dv, dw, dx, dy, aA, aB int64
	var dz, b, dA, dB, dC, aC, dD, aD, aE, I, z, dE, dF, dG, dH, A int32
	var dI, dJ, B, aF, aG, aH, aI, e, s, aJ, C, dK, dL, dM, dN, dO int32
	var dP, D, dQ, aK, dR, dS, dT, dU, dV, dW, aL, J, aM, E, K, dX int32
	var aN, L, aO, g, h, N, dY, dZ, d0, aP, d1, d2, d3, d4, d5, d6 int32
	var d7, O, d8, d9, ea, eb, o, ec, c, aQ, aR, ed, P, ee, aS, aT int32
	var aU, k, aV, Q, ef, eg, eh, aW, ei, ej, ek, el, em, aX, F, en int32
	var eo, ep, eq, aY, er, es, R, et, eu, d, ev, ew, ex, S, ey, ez int32
	var eA, T, eB, U, eC, eD, eE, eF, eG, eH, eI, eJ, aZ, a0, a1, a2 int32
	var eK, eL, eM, eN, eO, eP, eQ, eR, eS int32
	var eT, eU, eV, eW, a3, a4, p, t, eX, eY, a5, eZ, e0, e1, a6, e2 float64
	var V, e3, e4, W, X, a7, Y, u, a8, a9, ba, bb, bc, e5, q, bd float64
	var Z, be, e6, e7, e8 float64
	_, _ = dM, dT
	f = 0
	dz = m.G0
	b = dz - 1408
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = f
	bf = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = bg
	Fn2612(m, b+1296, b+1120, 69848, 1441088)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	bh = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(l4))) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = bk
	Fn2612(m, b+1392, b+1104, 68440, 1441160)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = aa
	ac = 4679439574198386688
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = ac
	ad = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = ad
	bl = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = ad
	Fn1090(m, b+1392, b+1088, b+1072)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	eT = *(*float64)(unsafe.Add(a, uint32(b)+1392))
	if base.F64_eq(eT, float64(0)) != 0 {
		goto x
	}
	aC = b + 1392
	dD = 2
	aD = int32(*(*uint8)(unsafe.Add(a, _consts[1])))
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(aD<<1)+uint32(_consts[2]))))
	I = aD * 12
	z = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[3])))
	dE = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[4])))
	if uint32(dE) <= uint32(z) {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[3]))) = z + aE
	dF = *(*int32)(unsafe.Add(a, _consts[5]))
	dG = 7
	*(*uint8)(unsafe.Add(a, uint32(dF+int32(uint32(z)>>4)))) = uint8(dG)
	A = z
z:
	*(*int64)(unsafe.Add(a, uint32(aC)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(aC))) = base.F64_convert_i32_u(A)
	dI = 0
	dJ = *(*int32)(unsafe.Add(a, _consts[0]))
	B = dJ + A
	*(*uint16)(unsafe.Add(a, uint32(B)+2)) = uint16(dD)
	*(*uint16)(unsafe.Add(a, uint32(B))) = uint16(dI)
	*(*int64)(unsafe.Add(a, uint32(B)+4)) = 65536
	aF = A + 16
	aG = 2147483647
	if uint32(aF) < uint32(aG) {
		goto A
	}
	aH = aG
B:
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = aH
	ae = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = ae
	ag = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = ag
	bn = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = bn
	aI = 0
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	ah = ag & 4294967295
	if ah != 7 {
		D = aI
		goto h
	}
	eU = *(*float64)(unsafe.Add(a, uint32(b)+1296))
	s = base.I32_trunc_sat_f64_u(eU)
	aJ = e + s
	C = int32(*(*uint16)(unsafe.Add(a, uint32(aJ)+6)))
	if C == 0 {
		D = s
		goto h
	}
	bo = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = bp
	dK = Fn1158(m, b+1056)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	if dK != 0 {
		D = s
		goto h
	}
	dM = 0
	dN = *(*int32)(unsafe.Add(a, _consts[0]))
	dO = *(*int32)(unsafe.Add(a, _consts[51]))
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(dN+dO+C*24)+22)))
	if dP == 0 {
		goto C
	}
	D = s
h:
	bq = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = br
	Fn1005(m, b+1392, b+1040)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	eV = *(*float64)(unsafe.Add(a, uint32(b)+1392))
	aK = base.I32_trunc_sat_f64_u(eV)
	dR = *(*int32)(unsafe.Add(a, uint32(e+aK)))
	aL = aI
	J = D
	aM = aK
	E = 65536
	K = dR
D:
	dX = *(*int32)(unsafe.Add(a, _consts[52]))
	if K == 0 {
		R = e
		goto l
	}
	ai = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	aN = e + J
	L = e + aM
	eW = *(*float64)(unsafe.Add(a, uint32(b)+1264))
	aO = base.I32_wrap_i64(ai)
	g = aL + e + 9
	h = 0
	N = e
E:
	if E != 65536 {
		goto F
	}
	dY = *(*int32)(unsafe.Add(a, uint32(L)))
	if uint32(dY) <= uint32(h) {
		goto i
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(L)+8))
	if uint32(dZ) <= uint32(h) {
		goto i
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(L)+4))
	i = *(*int64)(unsafe.Add(a, uint32(N+d0)))
	if i == 0 {
		goto i
	}
	if 18444492273895866367 < uint64(i) {
		goto G
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = i
j:
	bs = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = bt
H:
	d3 = int32(*(*uint16)(unsafe.Add(a, uint32(aN)+6)))
	if E == d3 {
		goto d
	}
	if ah != 7 {
		goto I
	}
	d4 = *(*int32)(unsafe.Add(a, _consts[52]))
	if d4 == dX {
		goto d
	}
I:
	bu = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = bx
	Fn1523(m, b+1184, b+1024, b+1008)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	if 1 < uint64(al+-1) {
		goto J
	}
	a3 = *(*float64)(unsafe.Add(a, uint32(b)+1184))
	a4 = float64(0)
	if base.F64_gt(a3, a4)|base.F64_lt(a3, a4) == 1 {
		goto d
	}
b:
	aY = h + 1
	if K != aY {
		g = g + 12
		h = aY
		N = N + 8
		goto E
	}
	R = e
l:
	cm = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = cn
	Fn103(m, b+1392, l1, b+672)
	a = m.M
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	co = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	cu = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = cv
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = ct
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = cz
	Fn115(m, l5, l1, b+656, b+640, b+624, b+608, b+592, b+576)
	a = m.M
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	d = R + l1
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2960)))
	ew = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+2960)) = uint8(ew)
	e3 = *(*float64)(unsafe.Add(a, uint32(d)+2952))
	*(*int64)(unsafe.Add(a, uint32(d)+2952)) = 0
	ex = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ex != 7 {
		goto m
	}
	e4 = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(e4) != 0 {
		goto m
	}
	Y = base.F64_convert_i32_u(l1)
n:
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1296)) = Y
	T = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2048)))
	u = *(*float64)(unsafe.Add(a, uint32(d)+2040))
	*(*float64)(unsafe.Add(a, uint32(b)+1392)) = u
	ao = base.I64_extend_i32_u(T) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = ao
	if 1 < uint32((T+-1)&255) {
		goto K
	}
	a8 = float64(0)
	U = base.F64_gt(u, a8) | base.F64_lt(u, a8) ^ 1
L:
	if U != 0 {
		goto M
	}
	a9 = base.F64_convert_i32_u(base.B2i32(ev != 1) | base.F64_ne(e3, float64(0)))
N:
	if U != 0 {
		goto O
	}
	ap = 2
P:
	w = ap
	ba = a9
Q:
	*(*float64)(unsafe.Add(a, uint32(b)+1248)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = w
	if 1 < uint64(w+-1) {
		goto R
	}
	bb = *(*float64)(unsafe.Add(a, uint32(b)+1248))
	bc = float64(0)
	if base.F64_gt(bb, bc)|base.F64_lt(bb, bc) == 1 {
		goto o
	}
e:
	eH = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if eH == 0 {
		goto S
	}
	au = 4674740811257085952
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = au
	av = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = av
	cY = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cZ
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = av
	Fn1139(m, b+1392, b+320, b+304, -1554927784)
	a = m.M
	eI = m.ExcPending
	if eI != 0 {
		goto a
	}
	aw = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = aw
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = c0
	if aw == 1 {
		aZ = b + 1216
		goto T
	}
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c2
	Fn1001(m, b+1376, b+288)
	a = m.M
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	aZ = b + 1376
T:
	q = *(*float64)(unsafe.Add(a, uint32(aZ)))
	if base.F64_lt(base.F64_abs(q), float64(9.223372036854776e+18)) == 0 {
		goto U
	}
	a1 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(q))
V:
	ax = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = ax
	a2 = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = base.F64_convert_i32_s(a1 | a2)
	c3 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = c5
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ax
	Fn1531(m, b+1392, b+272, 32800, b+256, 1441232, a2)
	a = m.M
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = c7
	c8 = int64(*(*uint32)(unsafe.Add(a, uint32(l3)+8)))
	e6 = *(*float64)(unsafe.Add(a, uint32(l2)))
	eL = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = l
	if eL != 7 {
		goto p
	}
	if base.I32_trunc_sat_f64_u(e6) != 0 {
		goto p
	}
	e7 = *(*float64)(unsafe.Add(a, uint32(d)+3400))
	*(*float64)(unsafe.Add(a, uint32(b)+1376)) = e7
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = n
	ay = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = ay
	az = int64(*(*uint8)(unsafe.Add(a, uint32(d)+3408)))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = n
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	db = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = db
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = da
	dc = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = de
	df = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = df
	Fn2440(m, b+1392, b+128, b+112, b+96, b+80, b+64, b+48)
	a = m.M
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
q:
	if c8 == 0 {
		goto W
	}
	dt = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dw
	Fn1531(m, b+1312, b+32, 87840, b+16, 1404224, 1)
	a = m.M
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
	dx = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dy
	Fn2612(m, b+1392, b, 87840, 1441304)
	a = m.M
	eQ = m.ExcPending
	if eQ != 0 {
		goto a
	}
	aA = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = aB
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aA
	*(*int64)(unsafe.Add(a, uint32(l0))) = aB
X:
	m.G0 = b + 1408
	return
a:
	return
x:
	ck = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = cl
	es = *(*int32)(unsafe.Add(a, _consts[0]))
	R = es
	goto l
y:
	dH = Fn2503(m, aE, 7)
	a = m.M
	A = dH
	goto z
A:
	aH = aF
	goto B
C:
	dS = int32(*(*uint16)(unsafe.Add(a, uint32(aJ))))
	dT = 0
	dU = *(*int32)(unsafe.Add(a, _consts[0]))
	dV = *(*int32)(unsafe.Add(a, _consts[51]))
	dW = *(*int32)(unsafe.Add(a, uint32(dU+dV+C*24)+8))
	aL = dW + 8
	J = s
	aM = 0
	E = C
	K = dS
	goto D
Y:
	Fn2501(m, 42, 67560)
	a = m.M
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	ak = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = ak
	goto j
F:
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(g+-1))))
	if d1&4 == 0 {
		goto b
	}
	aj = int64(*(*uint8)(unsafe.Add(a, uint32(g))))
	if aj == 5 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = aj
	d2 = *(*int32)(unsafe.Add(a, uint32(g+-5)))
	*(*float64)(unsafe.Add(a, uint32(b)+1248)) = base.F64_convert_i32_u(d2)
	goto H
G:
	if i&4398046511104 != 0 {
		aP = b + 1392
		*(*int64)(unsafe.Add(a, uint32(aP)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aP))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = int64(uint64(i)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1392)) = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto j
d:
	bA = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = bA
	v = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = v
	p = *(*float64)(unsafe.Add(a, uint32(b)+1248))
	d7 = Fn2593(m, b+976, 68440, 3)
	a = m.M
	if d7 != 0 {
		goto b
	}
	bB = int64(*(*uint32)(unsafe.Add(a, uint32(b)+1256)))
	t = *(*float64)(unsafe.Add(a, uint32(b)+1248))
	O = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if O == 72 {
		goto Z
	}
	if O != 7 {
		goto aa
	}
	eX = *(*float64)(unsafe.Add(a, uint32(l5)))
	if J != base.I32_trunc_sat_f64_u(eX) {
		goto c
	}
	d8 = int32(*(*uint16)(unsafe.Add(a, uint32(aN)+6)))
	if E != d8 {
		goto c
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(g+-5)))
	if d9 != base.I32_trunc_sat_f64_u(p) {
		goto c
	}
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if base.I32_wrap_i64(v) != ea {
		goto c
	}
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(g+-1))))
	if eb&1 != 0 {
		goto c
	}
	bC = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = bD
	o = b + 1232
	ec = m.G0
	c = ec - 48
	m.G0 = c
	aQ = *(*int32)(unsafe.Add(a, _consts[0]))
	eY = *(*float64)(unsafe.Add(a, uint32(b+912)))
	aR = aQ + base.I32_trunc_sat_f64_u(eY)
	ed = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	P = aQ + ed
	ee = int32(*(*uint16)(unsafe.Add(a, uint32(aR)+6)))
	if ee != 0 {
		goto ab
	}
	aS = P + h*20
	a5 = *(*float64)(unsafe.Add(a, uint32(aS)+8))
	r = int64(*(*uint8)(unsafe.Add(a, uint32(aS)+17)))
	if r != 58 {
		goto ac
	}
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = r
	*(*float64)(unsafe.Add(a, uint32(c)+16)) = a5
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = r
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = r
	am = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = am
	*(*int64)(unsafe.Add(a, uint32(c))) = am
	Fn2591(m, c+32, c)
	a = m.M
	bE = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(o))) = bF
r:
	m.G0 = c + 48
ad:
	if bB != 1 {
		goto ae
	}
	if aO == 72 {
		goto af
	}
	if aO != 0 {
		goto ag
	}
	Fn2501(m, 42, 67560)
	a = m.M
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
J:
	if al == 0 {
		goto b
	}
	by = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = bz
	d6 = Fn2487(m, b+992)
	a = m.M
	if d6 == 0 {
		goto b
	}
	goto d
k:
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = H
	*(*float64)(unsafe.Add(a, uint32(b)+1232)) = V
	goto ad
f:
	bV = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	e2 = *(*float64)(unsafe.Add(a, uint32(b)+1392))
	H = bV
	V = e2
	goto k
c:
	bR = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = bU
	Fn1683(m, b+1392, b+896, b+880)
	a = m.M
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	goto f
aa:
	if O&-129 != 67 {
		goto c
	}
	if v != 1 {
		goto c
	}
	bN = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = bQ
	Fn1086(m, b+1392, b+864, b+848)
	a = m.M
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	goto f
Z:
	if v != 1 {
		goto c
	}
	if base.F64_gt(p, float64(-1)) == 0 {
		goto s
	}
	if base.F64_lt(p, float64(4.294967296e+09)) == 0 {
		goto s
	}
	k = base.I32_trunc_sat_f64_u(p)
ah:
	if 2147483646 < uint32(k) {
		goto t
	}
	if base.F64_ne(p, base.F64_convert_i32_u(k)) != 0 {
		goto t
	}
	e0 = *(*float64)(unsafe.Add(a, uint32(l5)))
	aV = base.I32_trunc_sat_f64_u(e0)
	Q = e + aV
	ef = *(*int32)(unsafe.Add(a, uint32(Q)))
	if uint32(ef) <= uint32(k) {
		goto g
	}
	eg = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	if uint32(eg) <= uint32(k) {
		goto g
	}
	eh = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	j = *(*int64)(unsafe.Add(a, uint32(e+eh+k<<3)))
	if j == 0 {
		goto g
	}
	if 18444492273895866367 < uint64(j) {
		goto ai
	}
	H = 1
	V = base.F64_reinterpret_i64(j)
	goto k
ab:
	aT = h << 3
	bG = int64(*(*uint8)(unsafe.Add(a, uint32(P+h+aT&-64))))
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = bG
	eZ = *(*float64)(unsafe.Add(a, uint32(P+aT+h&-8+8)))
	*(*float64)(unsafe.Add(a, uint32(o))) = eZ
	goto r
ac:
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = r
	*(*float64)(unsafe.Add(a, uint32(o))) = a5
	goto r
s:
	if base.F64_gt(p, float64(0)) != 0 {
		goto aj
	}
	aU = 0
ak:
	k = aU
	goto ah
aj:
	aU = -1
	goto ak
t:
	bJ = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = bM
	Fn1683(m, b+1392, b+960, b+944)
	a = m.M
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	goto f
g:
	*(*float64)(unsafe.Add(a, uint32(b)+1168)) = base.F64_convert_i32_u(aV)
	an = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = an
	bI = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = bI
	Fn1583(m, b+1392, b+928, k)
	a = m.M
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	goto f
ai:
	if j&4398046511104 == 0 {
		goto al
	}
	aW = b + 1392
	*(*int64)(unsafe.Add(a, uint32(aW)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(aW))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(j)), float64(2.251799813685248e+15))
	bH = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	e1 = *(*float64)(unsafe.Add(a, uint32(b)+1392))
	G = bH
	a6 = e1
am:
	if base.I32_wrap_i64(G) != 0 {
		H = G
		V = a6
		goto k
	}
	goto g
al:
	G = int64(uint64(j)>>43) & 255
	a6 = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	goto am
ae:
	if ai&4294967295 == 0 {
		goto Y
	}
	cc = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = ch
	Fn1126(m, b+1392, b+832, b+816, b+800)
	a = m.M
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	ci = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = cj
	goto b
ag:
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = cb
	Fn1126(m, b+1392, b+720, b+704, b+688)
	a = m.M
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	goto b
af:
	if base.F64_gt(t, float64(-1)) == 0 {
		goto u
	}
	if base.F64_lt(t, float64(4.294967296e+09)) == 0 {
		goto u
	}
	F = base.I32_trunc_sat_f64_u(t)
an:
	if 2147483646 < uint32(F) {
		goto v
	}
	if base.F64_ne(t, base.F64_convert_i32_u(F)) != 0 {
		goto v
	}
	bW = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bX
	Fn2578(m, base.I32_trunc_sat_f64_u(eW), F, b+736)
	a = m.M
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	bY = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = bZ
	goto b
u:
	if base.F64_gt(t, float64(0)) != 0 {
		goto ao
	}
	aX = 0
ap:
	F = aX
	goto an
ao:
	aX = -1
	goto ap
v:
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = b5
	Fn1126(m, b+1216, b+784, b+768, b+752)
	a = m.M
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	goto b
W:
	Fn2501(m, 42, 67560)
	a = m.M
	eS = m.ExcPending
	if eS != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
S:
	Fn2501(m, 42, 67560)
	a = m.M
	eR = m.ExcPending
	if eR != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = 37
	W = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+1296)) = W
	S = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2928)))
	X = *(*float64)(unsafe.Add(a, uint32(d)+2920))
	*(*float64)(unsafe.Add(a, uint32(b)+1392)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = base.I64_extend_i32_u(S) & 255
	if 1 < uint32((S+-1)&255) {
		goto aq
	}
	a7 = float64(0)
	if base.F64_gt(X, a7)|base.F64_lt(X, a7) == 1 {
		Y = W
		goto n
	}
w:
	cC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = cH
	Fn318(m, b+1392, b+544, b+528, b+512)
	a = m.M
	ez = m.ExcPending
	if ez != 0 {
		goto a
	}
	cI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = cN
	Fn124(m, l0, l1, b+496, b+480, b+464)
	a = m.M
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
	goto X
aq:
	if S&255 == 0 {
		goto w
	}
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = cB
	ey = Fn2487(m, b+560)
	a = m.M
	if ey != 0 {
		Y = W
		goto n
	}
	goto w
K:
	if T&255 == 0 {
		w = 0
		ba = u
		goto Q
	}
	cO = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cP
	eB = Fn2487(m, b+448)
	a = m.M
	U = base.B2i32(eB == 0)
	goto L
M:
	a9 = u
	goto N
O:
	ap = ao
	goto P
o:
	cS = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = cT
	Fn2612(m, b+1392, b+416, 4488, 1404008)
	a = m.M
	eD = m.ExcPending
	if eD != 0 {
		goto a
	}
	eE = *(*int32)(unsafe.Add(a, uint32(b)+1400))
	if eE != 7 {
		goto ar
	}
	e5 = *(*float64)(unsafe.Add(a, uint32(b)+1392))
	if base.I32_trunc_sat_f64_u(e5) == 0 {
		goto e
	}
ar:
	aq = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = aq
	ar = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = ar
	cU = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cV
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aq
	Fn494(m, b+1376, l1, b+400, b+384)
	a = m.M
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
	as = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = as
	x = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = x
	at = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = x
	cW = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cX
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = x
	Fn268(m, b+1376, l1, b+368, b+352, b+336)
	a = m.M
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	goto e
R:
	if w == 0 {
		goto e
	}
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cR
	eC = Fn2487(m, b+432)
	a = m.M
	if eC == 0 {
		goto e
	}
	goto o
U:
	if 9218868437227405311 < base.I64_reinterpret_f64(q)&9223372036854775807 {
		a0 = 0
		goto as
	}
	bd = float64(4.294967296e+09)
	Z = base.F64_copysign(base.F64_sub(q, base.F64_mul(base.F64_trunc(base.F64_mul(q, float64(2.3283064365386963e-10))), bd)), q)
	if base.F64_lt(Z, float64(0)) != 0 {
		goto at
	}
	be = Z
au:
	a0 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(be))
as:
	a1 = a0
	goto V
at:
	be = base.F64_add(Z, bd)
	goto au
p:
	dg = int64(*(*uint8)(unsafe.Add(a, uint32(d)+3424)))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = dg
	e8 = *(*float64)(unsafe.Add(a, uint32(d)+3416))
	*(*float64)(unsafe.Add(a, uint32(b)+1376)) = e8
	dh = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = di
	Fn2612(m, b+1360, b+240, 87840, 1404152)
	a = m.M
	eN = m.ExcPending
	if eN != 0 {
		goto a
	}
	y = 0
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = y
	dj = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	dm = *(*int64)(unsafe.Add(a, uint32(l3)))
	dn = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = do
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = dm
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = dl
	dp = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ds
	Fn2440(m, b+1392, b+224, b+208, b+192, b+176, b+160, b+144)
	a = m.M
	eO = m.ExcPending
	if eO != 0 {
		goto a
	}
	goto q
	goto q
}
func Fn845(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var g, aj, ak, cJ, cK, al, cL, cM, am, cN, cO, cP, cQ, an, cR, cS int64
	var cT, cU, ao, ap, cV, cW, cX, cY, aq, cZ, c0, c1, ar, c2, c3, c4 int64
	var c5, P, c6, c7, as, j, at, au, c8, c9, da, db, dc, dd, de, df int64
	var dg, av, dh, di, dj, dk, Q, dl, dm, dn, do, dp, aw, ax, dq, dr int64
	var ay, ds, dt, R, du, dv, dw, dx, dy, S, T, dz, dA, az, k, aA int64
	var aB, dB, dC, dD, dE, dF, dG, dH, dI, dJ, aC, dK, aD, aE, aF, aG int64
	var dL, dM, dN, o, dO, dP, dQ, dR, aH, dS, aI, l, aJ, aK, aL, aM int64
	var dT, dU, dV, dW, dX, dY, aN, aO, dZ, d0, aP, aQ, aR, aS, aT, d1 int64
	var U, aU, aV, aW, aX, d2, V, aY, aZ, d3, d4, d5, d6, x, d7, d8 int64
	var d9, ea, eb, ec, a0, ed, ee, ef, eg, eh, ei, ej, a1, ek, el, em int64
	var en, eo, ep, eq, er, es, et, eu, ev, ew, a2, ex, ey, ez, eA, eB int64
	var eC, eD, eE, eF, eG, eH, a3 int64
	var eI, b, i, eJ, a4, a5, W, y, eK, eL, eM, eN, c, eO, z, a6 int32
	var a7, eP, a8, eQ, a9, ba, eR, d, eS, bb, eT, bc, bd, eU, eV, eW int32
	var be, eX, bf, bg, eY, eZ, e0, bh, e1, bi, bj, e2, e3, e4, e5, e6 int32
	var bk, bl, e7, bm, bn, e8, e9, fa, fb, X, p, fc, fd, e, bo, Y int32
	var fe, ff, fg, bp, fh, fi, fj, bq, br, bs, bt, fk, bu, fl, bv, bw int32
	var fm, fn, bx, by, fo, bz, fp, bA, fq, bB, bC, fr, fs, ft, A, fu int32
	var bD, bE, fv, fw, fx, fy, fz, Z, q, fA, fB, f, bF, aa, fC, fD int32
	var fE, bG, fF, fG, fH, fI, bH, bI, fJ, bJ, fK, bK, bL, fL, fM, fN int32
	var fO, bM, fP, bN, bO, fQ, fR, bP, bQ, u, ab, fS, h, bR, fT, bS int32
	var ac, fU, fV, fW, fX, fY, fZ, f0, bT, f1, bU, bV, ad, B, f2, f3 int32
	var f4, f5, C, f6, f7, D, bW, bX, bY, f8, f9, ga, gb, gc, ae, gd int32
	var bZ, ge, b0, b1, gf, gg, b2, b3, b4, af, E, gh, gi, gj, gk, r int32
	var gl, b5, F, b6, gm, gn, gp, b7, gq, b8, b9, ag, G, gr, gs, gt int32
	var gu, H, gv, gw, I, ca, cb, cc, n, gx, gy, cd, gz, gA, gB, gC int32
	var ce, gD, cf, cg, ah, J, gE, gF, gG, gH, K, gI, gJ, L, ch, ci int32
	var cj, s, gK, gL, ck, gM, gN, gO, gP, gQ, gR, gS, N, gT, O, cl int32
	var gU, gV, gW, gX, gY, gZ int32
	var g0, g1, g2, cm, cn, co, cp, g3, cq, cr, g4, g5, g6, cs, ct, g7 float64
	var cu, g8, cv, cw, cx, g9, ha, cy, cz, cA, cB, ai, hb, hc, hd, cC float64
	var cD, he, hf, t, cE, hg, hh, hi, cF, cG, v, w, cH, hj, cI, hk float64
	var hl, hm float64
	g = 0
	eI = m.G0
	b = eI - 1120
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = g
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	eJ = 12
	a4 = int32(*(*uint8)(unsafe.Add(a, _consts[53])))
	a5 = int32(*(*uint16)(unsafe.Add(a, uint32(a4<<1)+uint32(_consts[2]))))
	W = a4 * eJ
	y = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[3])))
	eK = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[4])))
	if uint32(eK) <= uint32(y) {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[3]))) = y + a5
	eL = *(*int32)(unsafe.Add(a, _consts[5]))
	eM = 37
	*(*uint8)(unsafe.Add(a, uint32(eL+int32(uint32(y)>>4)))) = uint8(eM)
	c = y
N:
	eO = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(eO+c))) = l1
	z = c + 32
	a6 = 0
O:
	a7 = 0
	eP = *(*int32)(unsafe.Add(a, _consts[0]))
	a8 = eP + z
	*(*uint8)(unsafe.Add(a, uint32(a8+-16))) = uint8(a7)
	aj = 0
	*(*int64)(unsafe.Add(a, uint32(a8+-24))) = aj
	eQ = *(*int32)(unsafe.Add(a, _consts[0]))
	a9 = eQ + z
	*(*uint8)(unsafe.Add(a, uint32(a9))) = uint8(a7)
	*(*int64)(unsafe.Add(a, uint32(a9+-8))) = aj
	ba = a6 + 2
	if 6 != ba {
		z = z + 32
		a6 = ba
		goto O
	}
	eR = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(eR+c)+4)) = 6
	d = i + c
	g0 = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*float64)(unsafe.Add(a, uint32(d)+56)) = g0
	ak = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+64)) = uint8(ak)
	if uint32(base.I32_wrap_i64(ak)) < 3 {
		goto g
	}
	eS = 0
	bb = *(*int32)(unsafe.Add(a, _consts[11]))
	if bb == eS {
		goto g
	}
	if uint32(c) < uint32(bb) {
		goto P
	}
	eT = *(*int32)(unsafe.Add(a, _consts[12]))
	bc = int32(uint32(c) >> 5)
	bd = eT + bc&134217472 + bc&224
	cJ = *(*int64)(unsafe.Add(a, uint32(bd)))
	cK = *(*int64)(unsafe.Add(a, uint32(bd)+16))
	if cJ&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(cK^-1) == 0 {
		goto g
	}
P:
	eU = *(*int32)(unsafe.Add(a, _consts[13]))
	eV = 1
	*(*uint8)(unsafe.Add(a, uint32(eU+int32(uint32(c)>>9)))) = uint8(eV)
g:
	g1 = *(*float64)(unsafe.Add(a, uint32(l5)))
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = g1
	al = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(al)
	if uint32(base.I32_wrap_i64(al)) < 3 {
		goto h
	}
	eW = 0
	be = *(*int32)(unsafe.Add(a, _consts[11]))
	if be == eW {
		goto h
	}
	if uint32(c) < uint32(be) {
		goto Q
	}
	eX = *(*int32)(unsafe.Add(a, _consts[12]))
	bf = int32(uint32(c) >> 5)
	bg = eX + bf&134217472 + bf&224
	cL = *(*int64)(unsafe.Add(a, uint32(bg)))
	cM = *(*int64)(unsafe.Add(a, uint32(bg)+16))
	if cL&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(cM^-1) == 0 {
		goto h
	}
Q:
	eY = *(*int32)(unsafe.Add(a, _consts[13]))
	eZ = 1
	*(*uint8)(unsafe.Add(a, uint32(eY+int32(uint32(c)>>9)))) = uint8(eZ)
h:
	g2 = *(*float64)(unsafe.Add(a, uint32(l6)))
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = g2
	am = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+32)) = uint8(am)
	if uint32(base.I32_wrap_i64(am)) < 3 {
		goto i
	}
	e0 = 0
	bh = *(*int32)(unsafe.Add(a, _consts[11]))
	if bh == e0 {
		goto i
	}
	if uint32(c) < uint32(bh) {
		goto R
	}
	e1 = *(*int32)(unsafe.Add(a, _consts[12]))
	bi = int32(uint32(c) >> 5)
	bj = e1 + bi&134217472 + bi&224
	cN = *(*int64)(unsafe.Add(a, uint32(bj)))
	cO = *(*int64)(unsafe.Add(a, uint32(bj)+16))
	if cN&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(cO^-1) == 0 {
		goto i
	}
R:
	e2 = *(*int32)(unsafe.Add(a, _consts[13]))
	e3 = 1
	*(*uint8)(unsafe.Add(a, uint32(e2+int32(uint32(c)>>9)))) = uint8(e3)
i:
	cP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = cQ
	e4 = Fn2593(m, b+792, 89384, 6)
	a = m.M
	if e4 == 0 {
		goto b
	}
	an = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(an+-1) {
		goto S
	}
	cm = *(*float64)(unsafe.Add(a, uint32(l4)))
	cn = float64(0)
	if base.F64_gt(cm, cn)|base.F64_lt(cm, cn) == 1 {
		goto t
	}
b:
	a3 = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a3
	*(*int64)(unsafe.Add(a, uint32(l0))) = a3
	m.G0 = b + 1120
	return
M:
	eN = Fn2503(m, a5, 37)
	a = m.M
	c = eN
	goto N
j:
	Fn2501(m, 42, 68104)
	a = m.M
	gZ = m.ExcPending
	if gZ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	Fn2501(m, 42, 68376)
	a = m.M
	gY = m.ExcPending
	if gY != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	cT = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = cU
	Fn2612(m, b+1072, b+760, 87856, 1175768)
	a = m.M
	e6 = m.ExcPending
	if e6 != 0 {
		goto a
	}
	ao = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	co = *(*float64)(unsafe.Add(a, uint32(l6)))
	cp = *(*float64)(unsafe.Add(a, uint32(b)+1072))
	ap = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	if ap != 1 {
		goto T
	}
	if ao != 1 {
		goto b
	}
	if base.F64_eq(cp, co) != 0 {
		goto k
	}
	goto b
S:
	if an == 0 {
		goto b
	}
	cR = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = cS
	e5 = Fn2487(m, b+776)
	a = m.M
	if e5 == 0 {
		goto b
	}
	goto t
a:
	return
k:
	bm = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = base.F64_convert_i32_u(bm)
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = 37
	bn = i + bm
	g3 = *(*float64)(unsafe.Add(a, uint32(bn)+696))
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = g3
	aq = int64(*(*uint8)(unsafe.Add(a, uint32(bn)+704)))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = aq
	cZ = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	c0 = *(*int64)(unsafe.Add(a, uint32(l6)))
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = c1
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = c0
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = cZ
	Fn1683(m, b+1040, b+712, b+696)
	a = m.M
	e8 = m.ExcPending
	if e8 != 0 {
		goto a
	}
	ar = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	if 1 < uint64(ar+-1) {
		goto U
	}
	cq = *(*float64)(unsafe.Add(a, uint32(b)+1040))
	cr = float64(0)
	if base.F64_gt(cq, cr)|base.F64_lt(cq, cr) != 1 {
		goto l
	}
v:
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = c5
	Fn2612(m, b+1024, b+664, 73920, 1175840)
	a = m.M
	fa = m.ExcPending
	if fa != 0 {
		goto a
	}
	P = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	if P == 0 {
		goto m
	}
	fb = *(*int32)(unsafe.Add(a, uint32(d)))
	if P != 7 {
		goto V
	}
	g4 = *(*float64)(unsafe.Add(a, uint32(b)+1024))
	if base.I32_trunc_sat_f64_u(g4) == 0 {
		goto m
	}
V:
	X = base.I32_wrap_i64(P)
	switch X + -2 {
	case 0, 3:
		goto m
	case 1, 2:
		goto w
	default:
	}
	if X != 33 {
		goto w
	}
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = c7
	p = b + 1088
	fc = 0
	fd = m.G0
	e = fd - 48
	m.G0 = e
	bo = *(*int32)(unsafe.Add(a, _consts[0]))
	g5 = *(*float64)(unsafe.Add(a, uint32(b+648)))
	Y = bo + base.I32_trunc_sat_f64_u(g5)
	fe = *(*int32)(unsafe.Add(a, uint32(Y)))
	if fe == fc {
		goto W
	}
	ff = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	if ff != 0 {
		goto X
	}
W:
	as = 0
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = as
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = as
c:
	au = *(*int64)(unsafe.Add(a, uint32(e)+40))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = au
	c8 = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = c8
	bp = base.I32_wrap_i64(au)
	if bp == 33 {
		goto Y
	}
	if bp != 6 {
		goto Z
	}
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(p))) = 4665034322607079424
x:
	m.G0 = e + 48
	db = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = dc
	fh = Fn2593(m, b+632, 7560, 8)
	a = m.M
	ct = base.F64_convert_i32_s(fh)
aa:
	if base.F64_eq(ct, float64(0)) != 0 {
		goto ab
	}
	dd = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = de
ac:
	g7 = *(*float64)(unsafe.Add(a, uint32(b)+1104))
	av = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*uint8)(unsafe.Add(a, uint32(d)+80)) = uint8(av)
	*(*float64)(unsafe.Add(a, uint32(d)+72)) = g7
	bq = d + 80
	br = d + 72
	if uint32(base.I32_wrap_i64(av)) < 3 {
		bx = bq
		by = br
		goto ad
	}
	bs = bq
	bt = br
ae:
	fk = 0
	bu = *(*int32)(unsafe.Add(a, _consts[11]))
	if bu == fk {
		goto y
	}
	if uint32(c) < uint32(bu) {
		goto af
	}
	fl = *(*int32)(unsafe.Add(a, _consts[12]))
	bv = int32(uint32(c) >> 5)
	bw = fl + bv&134217472 + bv&224
	dh = *(*int64)(unsafe.Add(a, uint32(bw)))
	di = *(*int64)(unsafe.Add(a, uint32(bw)+16))
	if dh&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(di^-1) == 0 {
		goto y
	}
af:
	fm = *(*int32)(unsafe.Add(a, _consts[13]))
	fn = 1
	*(*uint8)(unsafe.Add(a, uint32(fm+int32(uint32(c)>>9)))) = uint8(fn)
y:
	bx = bs
	by = bt
ad:
	dj = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = dk
	Fn2612(m, b+1104, b+600, 85280, 1175912)
	a = m.M
	fo = m.ExcPending
	if fo != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = Q
	dl = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = dl
	cu = *(*float64)(unsafe.Add(a, uint32(b)+1072))
	*(*uint8)(unsafe.Add(a, uint32(d)+48)) = uint8(Q)
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = cu
	bz = base.I32_wrap_i64(Q)
	if uint32(bz) < 3 {
		A = bz
		cv = cu
		goto ag
	}
	fp = 0
	bA = *(*int32)(unsafe.Add(a, _consts[11]))
	if bA == fp {
		goto z
	}
	if uint32(c) < uint32(bA) {
		goto ah
	}
	fq = *(*int32)(unsafe.Add(a, _consts[12]))
	bB = int32(uint32(c) >> 5)
	bC = fq + bB&134217472 + bB&224
	dm = *(*int64)(unsafe.Add(a, uint32(bC)))
	dn = *(*int64)(unsafe.Add(a, uint32(bC)+16))
	if dm&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(dn^-1) == 0 {
		goto z
	}
ah:
	fr = *(*int32)(unsafe.Add(a, _consts[13]))
	fs = 1
	*(*uint8)(unsafe.Add(a, uint32(fr+int32(uint32(c)>>9)))) = uint8(fs)
z:
	ft = int32(*(*uint8)(unsafe.Add(a, uint32(d)+48)))
	g8 = *(*float64)(unsafe.Add(a, uint32(d)+40))
	A = ft
	cv = g8
ag:
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = cv
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = base.I64_extend_i32_u(A) & 255
	if 1 < uint32((A+-1)&255) {
		goto ai
	}
	cw = *(*float64)(unsafe.Add(a, uint32(b)+1072))
	cx = float64(0)
	if base.F64_gt(cw, cx)|base.F64_lt(cw, cx) == 1 {
		goto A
	}
d:
	bP = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = base.F64_convert_i32_u(bP)
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = 37
	bQ = i + bP
	hg = *(*float64)(unsafe.Add(a, uint32(bQ)+1368))
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = hg
	aH = int64(*(*uint8)(unsafe.Add(a, uint32(bQ)+1376)))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aH
	dS = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = dS
	u = b + 896
	ab = b + 376
	fS = m.G0
	h = fS - 48
	m.G0 = h
	bR = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	if bR == 6 {
		goto aj
	}
	if bR != 33 {
		goto ak
	}
	fT = 0
	bS = *(*int32)(unsafe.Add(a, _consts[0]))
	hh = *(*float64)(unsafe.Add(a, uint32(ab)))
	ac = bS + base.I32_trunc_sat_f64_u(hh)
	fU = *(*int32)(unsafe.Add(a, uint32(ac)))
	if fU == fT {
		goto al
	}
	fV = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	if fV != 0 {
		goto am
	}
al:
	aI = 0
	*(*int64)(unsafe.Add(a, uint32(h)+40)) = aI
	*(*int64)(unsafe.Add(a, uint32(h)+32)) = aI
e:
	aK = *(*int64)(unsafe.Add(a, uint32(h)+40))
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(h)+32))
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = aL
	*(*int64)(unsafe.Add(a, uint32(h))) = aL
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = aK
	Fn1221(m, u, h)
	a = m.M
B:
	m.G0 = h + 48
	aM = *(*int64)(unsafe.Add(a, uint32(b)+904))
	if 1 < uint64(aM+-1) {
		goto an
	}
	cF = *(*float64)(unsafe.Add(a, uint32(b)+896))
	cG = float64(0)
	if base.F64_gt(cF, cG)|base.F64_lt(cF, cG) == 1 {
		goto C
	}
	goto j
T:
	bk = base.I32_wrap_i64(ao)
	bl = base.I32_wrap_i64(ap)
	if bl&-129 != 67 {
		goto ao
	}
	if bk&-129 == 67 {
		goto ap
	}
ao:
	if bl != bk {
		goto b
	}
	if base.I32_trunc_sat_f64_u(cp) == base.I32_trunc_sat_f64_u(co) {
		goto k
	}
	goto b
ap:
	cV = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = cY
	e7 = Fn2594(m, b+744, b+728)
	a = m.M
	if e7 == 0 {
		goto b
	}
	goto k
l:
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = 0
	goto v
U:
	if ar == 0 {
		goto l
	}
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = c3
	e9 = Fn2487(m, b+680)
	a = m.M
	if e9 != 0 {
		goto v
	}
	goto l
ab:
	df = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = dg
	Fn825(m, b+1104, fb, b+616)
	a = m.M
	fj = m.ExcPending
	if fj != 0 {
		goto a
	}
	goto ac
m:
	fi = 7
	*(*uint8)(unsafe.Add(a, uint32(d)+80)) = uint8(fi)
	*(*int64)(unsafe.Add(a, uint32(d)+72)) = 0
	bs = d + 80
	bt = d + 72
	goto ae
w:
	if X == 6 {
		goto aq
	}
	cs = float64(0)
ar:
	ct = cs
	goto aa
X:
	fg = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	j = *(*int64)(unsafe.Add(a, uint32(bo+fg)))
	if j == 0 {
		at = 0
		*(*int64)(unsafe.Add(a, uint32(e)+40)) = at
		*(*int64)(unsafe.Add(a, uint32(e)+32)) = at
		goto c
	}
	if !(18444492273895866367 < uint64(j)) {
		*(*int64)(unsafe.Add(a, uint32(e)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(e)+32)) = j
		goto c
	}
	if j&4398046511104 != 0 {
		Fn2482(m, e+32, j)
		a = m.M
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = int64(uint64(j)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	goto c
Z:
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(p))) = 4665051914793123840
	goto x
Y:
	c9 = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(e))) = c9
	da = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = da
	Fn1283(m, e+32, e)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = 195
	g6 = *(*float64)(unsafe.Add(a, uint32(e)+32))
	*(*float64)(unsafe.Add(a, uint32(p))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(g6))
	goto x
aq:
	cs = float64(1)
	goto ar
A:
	aw = int64(*(*uint8)(unsafe.Add(a, uint32(d)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = 37
	g9 = *(*float64)(unsafe.Add(a, uint32(d)+40))
	bD = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = base.F64_convert_i32_u(bD)
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = g9
	bE = i + bD
	ax = int64(*(*uint8)(unsafe.Add(a, uint32(bE)+704)))
	ha = *(*float64)(unsafe.Add(a, uint32(bE)+696))
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = ha
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = aw
	dq = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = dq
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = ax
	dr = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = dr
	Fn1683(m, b+1008, b+568, b+552)
	a = m.M
	fv = m.ExcPending
	if fv != 0 {
		goto a
	}
	ay = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	if 1 < uint64(ay+-1) {
		goto as
	}
	cy = *(*float64)(unsafe.Add(a, uint32(b)+1008))
	cz = float64(0)
	if base.F64_gt(cy, cz)|base.F64_lt(cy, cz) != 1 {
		goto n
	}
D:
	R = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = R
	du = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(l3))) = du
	if 1 < uint64(R+-1) {
		goto at
	}
	cA = *(*float64)(unsafe.Add(a, uint32(b)+1008))
	cB = float64(0)
	if base.F64_gt(cA, cB)|base.F64_lt(cA, cB) == 1 {
		goto E
	}
F:
	aC = int64(*(*uint8)(unsafe.Add(a, uint32(d)+48)))
	he = *(*float64)(unsafe.Add(a, uint32(d)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = he
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aC
	dK = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = dK
	Fn2612(m, b+976, b+440, 95928, 1176056)
	a = m.M
	fH = m.ExcPending
	if fH != 0 {
		goto a
	}
	aD = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = aE
	aF = 4681110831872606208
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = aF
	aG = 195
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aD
	dL = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = dM
	Fn1682(m, b+1104, b+424, b+408, b+392)
	a = m.M
	fI = m.ExcPending
	if fI != 0 {
		goto a
	}
G:
	dN = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	hf = *(*float64)(unsafe.Add(a, uint32(b)+1104))
	o = dN
	t = hf
o:
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = o
	*(*float64)(unsafe.Add(a, uint32(l3))) = t
	bH = base.I32_wrap_i64(o)
	if bH == 7 {
		goto au
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = 4607182418800017408
av:
	*(*uint8)(unsafe.Add(a, uint32(bx))) = uint8(o)
	*(*float64)(unsafe.Add(a, uint32(by))) = t
	if uint32(bH) < 3 {
		goto p
	}
	fJ = 0
	bJ = *(*int32)(unsafe.Add(a, _consts[11]))
	if bJ == fJ {
		goto p
	}
	if uint32(c) < uint32(bJ) {
		goto aw
	}
	fK = *(*int32)(unsafe.Add(a, _consts[12]))
	bK = int32(uint32(c) >> 5)
	bL = fK + bK&134217472 + bK&224
	dO = *(*int64)(unsafe.Add(a, uint32(bL)))
	dP = *(*int64)(unsafe.Add(a, uint32(bL)+16))
	if dO&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(dP^-1) == 0 {
		goto p
	}
aw:
	fL = *(*int32)(unsafe.Add(a, _consts[13]))
	fM = 1
	*(*uint8)(unsafe.Add(a, uint32(fL+int32(uint32(c)>>9)))) = uint8(fM)
p:
	fN = 7
	*(*uint8)(unsafe.Add(a, uint32(d)+48)) = uint8(fN)
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = 0
	fO = 0
	bM = *(*int32)(unsafe.Add(a, _consts[11]))
	if bM == fO {
		goto H
	}
	if uint32(c) < uint32(bM) {
		goto ax
	}
	fP = *(*int32)(unsafe.Add(a, _consts[12]))
	bN = int32(uint32(c) >> 5)
	bO = fP + bN&134217472 + bN&224
	dQ = *(*int64)(unsafe.Add(a, uint32(bO)))
	dR = *(*int64)(unsafe.Add(a, uint32(bO)+16))
	if dQ&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(dR^-1) == 0 {
		goto H
	}
ax:
	fQ = *(*int32)(unsafe.Add(a, _consts[13]))
	fR = 1
	*(*uint8)(unsafe.Add(a, uint32(fQ+int32(uint32(c)>>9)))) = uint8(fR)
H:
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = 0
	goto d
ai:
	if A&255 == 0 {
		goto d
	}
	do = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = dp
	fu = Fn2487(m, b+584)
	a = m.M
	if fu == 0 {
		goto d
	}
	goto A
n:
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = 0
	goto D
as:
	if ay == 0 {
		goto n
	}
	ds = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = dt
	fw = Fn2487(m, b+536)
	a = m.M
	if fw != 0 {
		goto D
	}
	goto n
E:
	dx = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = dy
	Fn2612(m, b+992, b+504, 92760, 1175984)
	a = m.M
	fy = m.ExcPending
	if fy != 0 {
		goto a
	}
	ai = float64(0)
	S = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	if base.B2i32(S == 0) == 0 {
		goto ay
	}
	o = 7
	t = ai
	goto o
at:
	if R == 0 {
		goto F
	}
	dv = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = dw
	fx = Fn2487(m, b+520)
	a = m.M
	if fx == 0 {
		goto F
	}
	goto E
ay:
	fz = *(*int32)(unsafe.Add(a, uint32(d)))
	T = 7
	if S != T {
		goto az
	}
	hb = *(*float64)(unsafe.Add(a, uint32(b)+992))
	if base.I32_trunc_sat_f64_u(hb) == 0 {
		o = T
		t = ai
		goto o
	}
az:
	Z = base.I32_wrap_i64(S)
	switch Z + -2 {
	case 0, 3:
		o = T
		t = ai
		goto o
	case 1, 2:
		goto I
	default:
	}
	if Z != 33 {
		goto I
	}
	dz = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = dA
	q = b + 1088
	fA = 0
	fB = m.G0
	f = fB - 48
	m.G0 = f
	bF = *(*int32)(unsafe.Add(a, _consts[0]))
	hc = *(*float64)(unsafe.Add(a, uint32(b+488)))
	aa = bF + base.I32_trunc_sat_f64_u(hc)
	fC = *(*int32)(unsafe.Add(a, uint32(aa)))
	if fC == fA {
		goto aA
	}
	fD = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	if fD != 0 {
		goto aB
	}
aA:
	az = 0
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = az
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = az
f:
	aB = *(*int64)(unsafe.Add(a, uint32(f)+40))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = aB
	dB = *(*int64)(unsafe.Add(a, uint32(f)+32))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = dB
	bG = base.I32_wrap_i64(aB)
	if bG == 33 {
		goto aC
	}
	if bG != 6 {
		goto aD
	}
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(q))) = 4665034322607079424
J:
	m.G0 = f + 48
	dE = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = dF
	fF = Fn2593(m, b+472, 7560, 8)
	a = m.M
	cD = base.F64_convert_i32_s(fF)
aE:
	if base.F64_eq(cD, float64(0)) != 0 {
		goto aF
	}
	dG = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = dH
	goto G
I:
	if Z == 6 {
		goto aG
	}
	cC = float64(0)
aH:
	cD = cC
	goto aE
aB:
	fE = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	k = *(*int64)(unsafe.Add(a, uint32(bF+fE)))
	if k == 0 {
		aA = 0
		*(*int64)(unsafe.Add(a, uint32(f)+40)) = aA
		*(*int64)(unsafe.Add(a, uint32(f)+32)) = aA
		goto f
	}
	if !(18444492273895866367 < uint64(k)) {
		*(*int64)(unsafe.Add(a, uint32(f)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(f)+32)) = k
		goto f
	}
	if k&4398046511104 != 0 {
		Fn2482(m, f+32, k)
		a = m.M
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = int64(uint64(k)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(f)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	goto f
aD:
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(q))) = 4665051914793123840
	goto J
aC:
	dC = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(f))) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = dD
	Fn1283(m, f+32, f)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = 195
	hd = *(*float64)(unsafe.Add(a, uint32(f)+32))
	*(*float64)(unsafe.Add(a, uint32(q))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(hd))
	goto J
aG:
	cC = float64(1)
	goto aH
aF:
	dI = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = dJ
	Fn825(m, b+1104, fz, b+456)
	a = m.M
	fG = m.ExcPending
	if fG != 0 {
		goto a
	}
	goto G
au:
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = 2
	bI = base.I32_trunc_sat_f64_u(t)
	if bI != 0 {
		goto aI
	}
	cE = float64(0)
aJ:
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = cE
	if bI == 0 {
		goto d
	}
	goto av
aI:
	cE = float64(1)
	goto aJ
aj:
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = 2
	fX = *(*int32)(unsafe.Add(a, _consts[0]))
	hi = *(*float64)(unsafe.Add(a, uint32(ab)))
	fY = *(*int32)(unsafe.Add(a, uint32(fX+base.I32_trunc_sat_f64_u(hi))))
	fZ = int32(*(*uint8)(unsafe.Add(a, uint32(fY)+uint32(_consts[50]))))
	*(*float64)(unsafe.Add(a, uint32(u))) = base.F64_convert_i32_u(int32(uint32(fZ)>>4) & 1)
	goto B
ak:
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(u))) = 0
	goto B
am:
	fW = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	l = *(*int64)(unsafe.Add(a, uint32(bS+fW)))
	if l == 0 {
		aJ = 0
		*(*int64)(unsafe.Add(a, uint32(h)+40)) = aJ
		*(*int64)(unsafe.Add(a, uint32(h)+32)) = aJ
		goto e
	}
	if !(18444492273895866367 < uint64(l)) {
		*(*int64)(unsafe.Add(a, uint32(h)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(h)+32)) = l
		goto e
	}
	if l&4398046511104 != 0 {
		Fn2482(m, h+32, l)
		a = m.M
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(h)+40)) = int64(uint64(l)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(h)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(l))
	goto e
C:
	bT = b + 1104
	f1 = 4
	bU = int32(*(*uint8)(unsafe.Add(a, _consts[19])))
	bV = int32(*(*uint16)(unsafe.Add(a, uint32(bU<<1)+uint32(_consts[2]))))
	ad = bU * 12
	B = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[3])))
	f2 = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[4])))
	if uint32(f2) <= uint32(B) {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[3]))) = B + bV
	f3 = *(*int32)(unsafe.Add(a, _consts[5]))
	f4 = 7
	*(*uint8)(unsafe.Add(a, uint32(f3+int32(uint32(B)>>4)))) = uint8(f4)
	C = B
aL:
	*(*int64)(unsafe.Add(a, uint32(bT)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(bT))) = base.F64_convert_i32_u(C)
	f6 = 0
	f7 = *(*int32)(unsafe.Add(a, _consts[0]))
	D = f7 + C
	*(*uint16)(unsafe.Add(a, uint32(D)+2)) = uint16(f1)
	*(*uint16)(unsafe.Add(a, uint32(D))) = uint16(f6)
	*(*int64)(unsafe.Add(a, uint32(D)+4)) = 65536
	bW = C + 16
	bX = 2147483647
	if uint32(bW) < uint32(bX) {
		goto aM
	}
	bY = bX
aN:
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = bY
	dV = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = dY
	Fn2612(m, b+1104, b+344, 328, 1176128)
	a = m.M
	f8 = m.ExcPending
	if f8 != 0 {
		goto a
	}
	aN = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = aO
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = d0
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aN
	Fn1148(m, b+1104, b+328, b+312)
	a = m.M
	f9 = m.ExcPending
	if f9 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = -2190227162529792
	aP = -536561674280768
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = aP
	v = *(*float64)(unsafe.Add(a, uint32(l5)))
	aQ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	aR = aQ + -1
	if 3 < uint64(aR) {
		goto q
	}
	switch base.I32_wrap_i64(aR) {
	default:
	case 1, 2:
		goto q
	case 3:
		goto aO
	}
	aS = base.I64_reinterpret_f64(v)
	if 18444492273895866367 < uint64(aS) {
		goto aP
	}
	aT = aS
aQ:
	U = aT
K:
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = U
	w = *(*float64)(unsafe.Add(a, uint32(l6)))
	aU = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	aV = aU + -1
	if 3 < uint64(aV) {
		goto r
	}
	switch base.I32_wrap_i64(aV) {
	default:
	case 1, 2:
		goto r
	case 3:
		goto aR
	}
	aW = base.I64_reinterpret_f64(w)
	if 18444492273895866367 < uint64(aW) {
		goto aS
	}
	aX = aW
aT:
	V = aX
L:
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = V
	aY = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aZ
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = d4
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aZ
	Fn1718(m, b+1104, b+296, b+280, b+264, 5, b+856)
	a = m.M
	gc = m.ExcPending
	if gc != 0 {
		goto a
	}
	cH = *(*float64)(unsafe.Add(a, uint32(b)+1104))
	ae = *(*int32)(unsafe.Add(a, uint32(b)+1112))
	*(*uint8)(unsafe.Add(a, uint32(d)+96)) = uint8(ae)
	*(*float64)(unsafe.Add(a, uint32(d)+88)) = cH
	if uint32(ae) < 3 {
		goto s
	}
	gd = 0
	bZ = *(*int32)(unsafe.Add(a, _consts[11]))
	if bZ == gd {
		goto s
	}
	if uint32(c) < uint32(bZ) {
		goto aU
	}
	ge = *(*int32)(unsafe.Add(a, _consts[12]))
	b0 = int32(uint32(c) >> 5)
	b1 = ge + b0&134217472 + b0&224
	d5 = *(*int64)(unsafe.Add(a, uint32(b1)))
	d6 = *(*int64)(unsafe.Add(a, uint32(b1)+16))
	if d5&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(d6^-1) == 0 {
		goto s
	}
aU:
	gf = *(*int32)(unsafe.Add(a, _consts[13]))
	gg = 1
	*(*uint8)(unsafe.Add(a, uint32(gf+int32(uint32(c)>>9)))) = uint8(gg)
s:
	x = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = x
	d7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = d7
	if x == 0 {
		goto u
	}
	hj = *(*float64)(unsafe.Add(a, uint32(b)+1072))
	b2 = base.I32_trunc_sat_f64_u(hj)
	if x != 7 {
		goto aV
	}
	if b2 == 0 {
		goto u
	}
aV:
	b3 = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	b4 = int32(*(*uint16)(unsafe.Add(a, uint32(b3<<1)+uint32(_consts[2]))))
	af = b3 * 12
	E = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[3])))
	gh = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[4])))
	if uint32(gh) <= uint32(E) {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[3]))) = E + b4
	gi = *(*int32)(unsafe.Add(a, _consts[5]))
	gj = 72
	*(*uint8)(unsafe.Add(a, uint32(gi+int32(uint32(E)>>4)))) = uint8(gj)
	r = E
aX:
	gl = 0
	b5 = *(*int32)(unsafe.Add(a, _consts[0]))
	F = b5 + r
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = gl
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = 4
	b6 = r + 16
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = b6
	*(*int32)(unsafe.Add(a, uint32(F))) = 0
	base.MemoryFill(m, b5+b6, int32(0), int32(32))
	gm = *(*int32)(unsafe.Add(a, _consts[18]))
	gn = Fn2579(m, gm+686, c)
	a = m.M
	gp = m.ExcPending
	if gp != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = 6
	cI = base.F64_convert_i32_u(gn)
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = cI
	d8 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = d9
	b7 = b + 1104
	gq = 3
	b8 = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	b9 = int32(*(*uint16)(unsafe.Add(a, uint32(b8<<1)+uint32(_consts[2]))))
	ag = b8 * 12
	G = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[3])))
	gr = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[4])))
	if uint32(gr) <= uint32(G) {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[3]))) = G + b9
	gs = *(*int32)(unsafe.Add(a, _consts[5]))
	gt = 7
	*(*uint8)(unsafe.Add(a, uint32(gs+int32(uint32(G)>>4)))) = uint8(gt)
	H = G
aZ:
	*(*int64)(unsafe.Add(a, uint32(b7)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(b7))) = base.F64_convert_i32_u(H)
	gv = 0
	gw = *(*int32)(unsafe.Add(a, _consts[0]))
	I = gw + H
	*(*uint16)(unsafe.Add(a, uint32(I)+2)) = uint16(gq)
	*(*uint16)(unsafe.Add(a, uint32(I))) = uint16(gv)
	*(*int64)(unsafe.Add(a, uint32(I)+4)) = 65536
	ca = H + 16
	cb = 2147483647
	if uint32(ca) < uint32(cb) {
		goto a0
	}
	cc = cb
a1:
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = cc
	ea = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = eb
	hk = *(*float64)(unsafe.Add(a, uint32(b)+1008))
	n = i + base.I32_trunc_sat_f64_u(hk)
	*(*float64)(unsafe.Add(a, uint32(n)+32)) = cI
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = 0
	gx = 1543
	*(*uint16)(unsafe.Add(a, uint32(n)+16)) = uint16(gx)
	hl = *(*float64)(unsafe.Add(a, uint32(b)+1024))
	*(*float64)(unsafe.Add(a, uint32(n)+40)) = hl
	ec = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*uint8)(unsafe.Add(a, uint32(n)+18)) = uint8(ec)
	gy = 3
	*(*uint16)(unsafe.Add(a, uint32(n))) = uint16(gy)
	cd = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[54])))
	if cd != 0 {
		goto a2
	}
	gz = Fn2581(m, 96320)
	a = m.M
	gA = m.ExcPending
	if gA != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+840)) = base.F64_convert_i32_u(gz)
	a0 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = a0
	ed = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ef
	Fn1456(m, b+1104, b+248, 1062512, b+232)
	a = m.M
	gB = m.ExcPending
	if gB != 0 {
		goto a
	}
a3:
	eg = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = eh
	Fn2578(m, r, 0, b+216)
	a = m.M
	gC = m.ExcPending
	if gC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i+r))) = 1
	ce = b + 1104
	gD = 2
	cf = int32(*(*uint8)(unsafe.Add(a, _consts[1])))
	cg = int32(*(*uint16)(unsafe.Add(a, uint32(cf<<1)+uint32(_consts[2]))))
	ah = cf * 12
	J = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[3])))
	gE = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[4])))
	if uint32(gE) <= uint32(J) {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[3]))) = J + cg
	gF = *(*int32)(unsafe.Add(a, _consts[5]))
	gG = 7
	*(*uint8)(unsafe.Add(a, uint32(gF+int32(uint32(J)>>4)))) = uint8(gG)
	K = J
a5:
	*(*int64)(unsafe.Add(a, uint32(ce)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(ce))) = base.F64_convert_i32_u(K)
	gI = 0
	gJ = *(*int32)(unsafe.Add(a, _consts[0]))
	L = gJ + K
	*(*uint16)(unsafe.Add(a, uint32(L)+2)) = uint16(gD)
	*(*uint16)(unsafe.Add(a, uint32(L))) = uint16(gI)
	*(*int64)(unsafe.Add(a, uint32(L)+4)) = 65536
	ch = K + 16
	ci = 2147483647
	if uint32(ch) < uint32(ci) {
		goto a6
	}
	cj = ci
a7:
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = cj
	ei = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = ej
	hm = *(*float64)(unsafe.Add(a, uint32(b)+992))
	s = i + base.I32_trunc_sat_f64_u(hm)
	*(*uint8)(unsafe.Add(a, uint32(s)+16)) = uint8(ae)
	gK = 72
	*(*uint8)(unsafe.Add(a, uint32(s)+17)) = uint8(gK)
	*(*float64)(unsafe.Add(a, uint32(s)+32)) = base.F64_convert_i32_u(r)
	*(*float64)(unsafe.Add(a, uint32(s)+24)) = cH
	gL = 2
	*(*uint16)(unsafe.Add(a, uint32(s))) = uint16(gL)
	ck = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[55])))
	if ck != 0 {
		goto a8
	}
	gM = Fn2581(m, 96360)
	a = m.M
	gN = m.ExcPending
	if gN != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+824)) = base.F64_convert_i32_u(gM)
	a1 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = a1
	ek = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = el
	em = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = em
	Fn1456(m, b+1104, b+200, 1062584, b+184)
	a = m.M
	gO = m.ExcPending
	if gO != 0 {
		goto a
	}
a9:
	if base.I32_wrap_i64(x) != 72 {
		goto ba
	}
	gP = *(*int32)(unsafe.Add(a, uint32(i+b2)+12))
	if gP == 0 {
		goto bb
	}
	en = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = eo
	Fn2612(m, b+944, b+104, 68512, 1177928)
	a = m.M
	gQ = m.ExcPending
	if gQ != 0 {
		goto a
	}
	ep = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	es = *(*int64)(unsafe.Add(a, uint32(l2)))
	et = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = eu
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = es
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = er
	Fn1682(m, b+960, b+88, b+72, b+56)
	a = m.M
	gR = m.ExcPending
	if gR != 0 {
		goto a
	}
	goto b
an:
	if aM == 0 {
		goto j
	}
	dT = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = dU
	f0 = Fn2487(m, b+360)
	a = m.M
	if f0 == 0 {
		goto j
	}
	goto C
aK:
	f5 = Fn2503(m, bV, 7)
	a = m.M
	C = f5
	goto aL
aM:
	bY = bW
	goto aN
q:
	U = aQ<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(v)) | -2251799813685248
	goto K
aO:
	if base.F64_ge(v, float64(0)) == 0 {
		goto bc
	}
	if base.F64_lt(v, float64(4.294967296e+09)) != 0 {
		goto q
	}
bc:
	d1 = Fn2603(m, v)
	a = m.M
	ga = m.ExcPending
	if ga != 0 {
		goto a
	}
	U = d1
	goto K
aP:
	aT = 9221120237041090560
	goto aQ
r:
	V = aU<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(w)) | -2251799813685248
	goto L
aR:
	if base.F64_ge(w, float64(0)) == 0 {
		goto bd
	}
	if base.F64_lt(w, float64(4.294967296e+09)) != 0 {
		goto r
	}
bd:
	d2 = Fn2603(m, w)
	a = m.M
	gb = m.ExcPending
	if gb != 0 {
		goto a
	}
	V = d2
	goto L
aS:
	aX = 9221120237041090560
	goto aT
aW:
	gk = Fn2503(m, b4, 72)
	a = m.M
	r = gk
	goto aX
aY:
	gu = Fn2503(m, b9, 7)
	a = m.M
	H = gu
	goto aZ
a0:
	cc = ca
	goto a1
a2:
	*(*uint16)(unsafe.Add(a, uint32(n)+6)) = uint16(cd)
	goto a3
a4:
	gH = Fn2503(m, cg, 7)
	a = m.M
	K = gH
	goto a5
a6:
	cj = ch
	goto a7
a8:
	*(*uint16)(unsafe.Add(a, uint32(s)+6)) = uint16(ck)
	goto a9
ba:
	eA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = eB
	Fn2612(m, b+928, b+168, 68512, 1470680)
	a = m.M
	gW = m.ExcPending
	if gW != 0 {
		goto a
	}
	eC = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	eF = *(*int64)(unsafe.Add(a, uint32(l2)))
	eG = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = eH
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = eF
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = eE
	Fn1682(m, b+1104, b+152, b+136, b+120)
	a = m.M
	gX = m.ExcPending
	if gX != 0 {
		goto a
	}
	goto b
bb:
	gS = int32(*(*uint8)(unsafe.Add(a, _consts[21])))
	N = Fn2481(m, gS, 72)
	a = m.M
	gT = m.ExcPending
	if gT != 0 {
		goto a
	}
	O = i + N
	*(*int64)(unsafe.Add(a, uint32(O)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = N + 16
	cl = 0
	*(*int32)(unsafe.Add(a, uint32(O))) = cl
	ev = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ew
	Fn2575(m, N, cl, b+40)
	a = m.M
	gU = m.ExcPending
	if gU != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = 1
	a2 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = a2
	*(*float64)(unsafe.Add(a, uint32(b)+808)) = base.F64_convert_i32_u(N)
	ex = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	ey = *(*int64)(unsafe.Add(a, uint32(l2)))
	ez = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ez
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ey
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ex
	Fn1136(m, b+960, b+24, b+8)
	a = m.M
	gV = m.ExcPending
	if gV != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn1013(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var dk, dl, b, c, e, dm, a2, a3, Q, F, a4, ao, a5, a6, dn, u int32
	var G, do, dp, dq, ap, dr, a7, aq, R, ds, dt, a8, du, dv, dw, dx int32
	var a9, ba, ar, S, dy, dz, dA, bb, dB, v, H, dC, dD, dE, as, dF int32
	var bc, at, T, dG, dH, bd, dI, dJ, dK, dL, I, U, dM, be, bf, bg int32
	var dN, bh, d, bi, V, dO, dP, bj, dQ, bk, bl, bm, bn, au, av, bo int32
	var bp, aw, W, dR, dS, dT, dU, w, dV, bq, X, br, dW, dX, dY, dZ int32
	var d0, d1, d2, bs, d3, bt, d4, d5, d6, bu, d7, d8, d9, ea, eb, bv int32
	var bw, ax, bx, x, ay, by, bz, bA, bB, az, bC, J, aA, bD, bE, bF int32
	var bG, Y, aB, K, bH, bI, bJ, aC, aD, bK, bL, bM, bN, bO, aE, Z int32
	var bP, bQ, ec, bR, aa, aF, ed, bS, aG, bT, bU, L, bV, bW, j, bX int32
	var h, ab, aH, aI, y, bY, bZ, b0, b1, ac, b2, ee, ef, b3, b4, N int32
	var aJ, eg, b5, eh, b6, aK, aL, ad, b7, b8, b9, ae, aM, af, ei, ca int32
	var O, cb, cc, ej, cd, ce, ek, cf, aN, el, em, cg, aO, ch, ci, P int32
	var cj, en, eo, aP, aQ, aR, ep, ck, eq, z, er, cl, es, et, ag, cm int32
	var eu, ev, cn, co, cp, cq, cr, ah, ew, aS, aT, ex, cs, ct, ey, cu int32
	var cv, ez, cw, cx, eA, cy, cz, cA, eB, eC, eD, cB, eE, eF, eG, cC int32
	var cD int32
	var i, eH, eI, cE, aU, eJ, eK, cF, cG, aV, cH, aW, cI, cJ, ai, cK int64
	var cL, cM, eL, eM, eN, cN, aX, eO, eP, cO, cP, aY, cQ, aZ, cR, cS int64
	var aj, cT, cU, cV, eQ, ak, cW, eR, k, cX, eS, eT, eU, cY, eV, eW int64
	var cZ, eX, c0, eY, c1, al, eZ, e0, e1, c2, am, e2, e3, e4, e5, e6 int64
	var e7, e8, l, c3, e9, fa, fb, fc, fd, n, c4, fe, ff, fg, c5, fh int64
	var c6, fi, fj, fk, c7, o, fl, a0, p, c8, fm, f, A, c9, fn, fo int64
	var da, fp, fq, db, fr, fs, q, dc, ft, fu, fv, dd, fw, fx, an, fy int64
	var fz, fA, fB, de, fC, fD, fE, fF, fG, fH, fI, fJ int64
	var r, df, s, B, fK, fL, dg, dh, fM, C, a1, di, fN, g, D, fO float64
	var t, E, dj float64
	_, _, _, _, _, _ = dp, du, dx, dD, dI, dL
	dk = 0
	i = 0
	dl = m.G0
	b = dl - 784
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = 1
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	e = c + l1
	dm = *(*int32)(unsafe.Add(a, uint32(e)))
	r = base.F64_mul(base.F64_convert_i32_u(dm), float64(0.5))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = r
	if base.F64_gt(r, float64(-2.147483649e+09)) == dk {
		goto p
	}
	if base.F64_lt(r, float64(2.147483648e+09)) == 0 {
		goto p
	}
	Q = base.I32_trunc_sat_f64_s(r)
E:
	if 8 < Q {
		goto F
	}
	F = Q
G:
	a4 = 9
	if F < a4 {
		goto H
	}
	ao = F * a4
I:
	a5 = ao + 16
	if uint32(a5) < 8193 {
		goto J
	}
	a6 = 7
	dn = m.G0
	u = dn - 32
	m.G0 = u
	G = a5
q:
	do = *(*int32)(unsafe.Add(a, _consts[11]))
	if do != 0 {
		goto K
	}
	Fn2505(m)
	a = m.M
	goto q
p:
	if base.F64_lt(r, float64(0)) != 0 {
		goto L
	}
	a2 = 2147483647
M:
	if base.F64_ne(r, r) != 0 {
		goto N
	}
	a3 = a2
O:
	Q = a3
	goto E
L:
	a2 = -2147483648
	goto M
N:
	a3 = 0
	goto O
f:
	U = c + I
	*(*uint16)(unsafe.Add(a, uint32(U)+2)) = uint16(F)
	dM = 0
	*(*uint16)(unsafe.Add(a, uint32(U))) = uint16(dM)
	*(*int64)(unsafe.Add(a, uint32(U)+4)) = 65536
	be = I + 16
	bf = 2147483647
	if uint32(be) < uint32(bf) {
		goto P
	}
	bg = bf
Q:
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = bg
	df = base.F64_convert_i32_u(I)
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = df
	ak = 7
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = ak
	cW = 0
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = cW
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = cW
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ak
	eR = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = eR
	Fn1148(m, b+768, b+496, b+480)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto b
	}
	bh = *(*int32)(unsafe.Add(a, uint32(e)))
	if bh == 0 {
		goto R
	}
	d = 0
	s = float64(0)
	bi = bh
S:
	V = d | 1
	if d == 2147483646 {
		goto T
	}
	if uint32(bi) <= uint32(V) {
		goto g
	}
	dO = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(dO) <= uint32(V) {
		goto g
	}
	dP = *(*int32)(unsafe.Add(a, uint32(e)+4))
	k = *(*int64)(unsafe.Add(a, uint32(c+dP+V<<3)))
	if k == 0 {
		goto g
	}
	if 18444492273895866367 < uint64(k) {
		goto U
	}
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = k
h:
	eV = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = eW
V:
	B = *(*float64)(unsafe.Add(a, uint32(b)+688))
	if base.F64_gt(B, float64(-2.147483649e+09)) == 0 {
		goto r
	}
	if base.F64_lt(B, float64(2.147483648e+09)) == 0 {
		goto r
	}
	bm = base.I32_trunc_sat_f64_s(B)
W:
	bn = c + l2 + bm<<3
	au = *(*int32)(unsafe.Add(a, uint32(bn)))
	if au == -1 {
		goto s
	}
	av = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	if av == -1 {
		goto s
	}
	fK = *(*float64)(unsafe.Add(a, uint32(l5)))
	if base.F64_eq(fK, float64(0)) != 0 {
		goto X
	}
	bo = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	bp = int32(*(*uint16)(unsafe.Add(a, uint32(bo<<1)+uint32(_consts[2]))))
	aw = bo * 12
	W = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[3])))
	dR = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[4])))
	if uint32(dR) <= uint32(W) {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[3]))) = W + bp
	dS = *(*int32)(unsafe.Add(a, _consts[5]))
	dT = 72
	*(*uint8)(unsafe.Add(a, uint32(dS+int32(uint32(W)>>4)))) = uint8(dT)
	w = W
Z:
	dV = 0
	bq = *(*int32)(unsafe.Add(a, _consts[0]))
	X = bq + w
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = dV
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = 4
	br = w + 16
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = br
	*(*int32)(unsafe.Add(a, uint32(X))) = 0
	base.MemoryFill(m, bq+br, int32(0), int32(32))
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = base.F64_convert_i32_s(au)
	cZ = 1
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = cZ
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cZ
	eX = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = eX
	Fn2586(m, b+768, w, b+96)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto b
	}
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = base.F64_convert_i32_s(av)
	c0 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = c0
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c0
	eY = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = eY
	Fn2586(m, b+768, w, b+80)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = base.F64_convert_i32_u(w)
aa:
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = e8
	if base.F64_ne(s, base.F64_convert_i32_u(d)) != 0 {
		goto ab
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(d0) <= uint32(d) {
		goto i
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(d1) <= uint32(d) {
		goto i
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	l = *(*int64)(unsafe.Add(a, uint32(c+d2+d<<3)))
	if l == 0 {
		goto i
	}
	if 18444492273895866367 < uint64(l) {
		goto ac
	}
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = l
j:
	fC = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = fC
	fD = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = fD
ad:
	fE = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = fE
	fF = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b))) = fI
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = fJ
	Fn1516(m, b+768, b+32, b+16, b, 14)
	a = m.M
	eG = m.ExcPending
	if eG != 0 {
		goto b
	}
c:
	cC = d + 2
	dj = base.F64_convert_i32_u(cC)
	cD = *(*int32)(unsafe.Add(a, uint32(e)))
	if base.F64_lt(dj, base.F64_convert_i32_u(cD)) != 0 {
		d = cC
		s = dj
		bi = cD
		goto S
	}
R:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(l0))) = df
	m.G0 = b + 784
	return
J:
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ao+23)>>3))+uint32(_consts[56]))))
	ba = int32(*(*uint16)(unsafe.Add(a, uint32(a9<<1)+uint32(_consts[2]))))
	ar = a9 * 12
	S = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[3])))
	dy = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[4])))
	if uint32(dy) <= uint32(S) {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[3]))) = S + ba
	dz = *(*int32)(unsafe.Add(a, _consts[5]))
	dA = 7
	*(*uint8)(unsafe.Add(a, uint32(dz+int32(uint32(S)>>4)))) = uint8(dA)
	I = S
	goto f
F:
	F = (Q + 7) & 2147483640
	goto G
H:
	ao = F<<3 + 8
	goto I
af:
	I = a8
	goto f
ag:
	du = 0
	dv = *(*int32)(unsafe.Add(a, _consts[57]))
	*(*int32)(unsafe.Add(a, uint32(u+16))) = dv
	*(*int32)(unsafe.Add(a, uint32(u))) = G
	eL = *(*int64)(unsafe.Add(a, _consts[58]))
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = int64(uint64(eL) >> 20)
	dw = *(*int32)(unsafe.Add(a, _consts[59]))
	dx = Fn2475(m, dw, 16784746, u)
	a = m.M
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	m.G0 = u + 32
	goto af
ah:
	*(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[3]))) = R + a7
	dt = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*uint8)(unsafe.Add(a, uint32(dt+int32(uint32(R)>>4)))) = uint8(a6)
	a8 = R
	goto t
K:
	dp = 0
	eH = *(*int64)(unsafe.Add(a, _consts[60]))
	eI = *(*int64)(unsafe.Add(a, _consts[61]))
	cE = eH + eI
	aU = int64(*(*uint32)(unsafe.Add(a, _consts[62])))
	eJ = *(*int64)(unsafe.Add(a, _consts[63]))
	if eJ < 51 {
		aW = aU
		goto ai
	}
	eK = *(*int64)(unsafe.Add(a, _consts[64]))
	cF = eK << 1
	cG = 134217728
	if cF < cG {
		goto aj
	}
	aV = cG
ak:
	if aU < aV {
		goto al
	}
	cH = aU
am:
	aW = cH
ai:
	cI = 134217728
	cJ = int64(*(*uint32)(unsafe.Add(a, _consts[57])))
	if uint64(cJ) < uint64(cI) {
		goto an
	}
	ai = 0
ao:
	cK = 1048576
	if uint64(cK) < uint64(ai) {
		goto ap
	}
	cL = cK
aq:
	if uint64(ai) < uint64(aW) {
		goto ar
	}
	cM = aW
as:
	if cE < cM {
		goto at
	}
	*(*int64)(unsafe.Add(a, _consts[60])) = 0
	Fn2524(m, cE)
	a = m.M
at:
	if uint32(G) < 8193 {
		goto au
	}
	dq = Fn2525(m, G, a6)
	a = m.M
	a8 = dq
	goto t
aj:
	aV = cF
	goto ak
al:
	cH = aV
	goto am
an:
	ai = int64(uint64(cI-cJ) >> 2)
	goto ao
ap:
	cL = ai
	goto aq
ar:
	cM = cL
	goto as
au:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(G+7)>>3))+uint32(_consts[56]))))
	dr = Fn2523(m, ap)
	a = m.M
	if dr == 0 {
		goto ag
	}
	a7 = int32(*(*uint16)(unsafe.Add(a, uint32(ap<<1)+uint32(_consts[2]))))
	aq = ap * 12
	R = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[3])))
	ds = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[4])))
	if uint32(ds) <= uint32(R) {
		G = a7
		goto q
	}
	goto ah
ae:
	bb = 7
	dB = m.G0
	v = dB - 32
	m.G0 = v
	H = ba
u:
	dC = *(*int32)(unsafe.Add(a, _consts[11]))
	if dC != 0 {
		goto av
	}
	Fn2505(m)
	a = m.M
	goto u
aw:
	I = bd
	goto f
ax:
	dI = 0
	dJ = *(*int32)(unsafe.Add(a, _consts[57]))
	*(*int32)(unsafe.Add(a, uint32(v+16))) = dJ
	*(*int32)(unsafe.Add(a, uint32(v))) = H
	eQ = *(*int64)(unsafe.Add(a, _consts[58]))
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = int64(uint64(eQ) >> 20)
	dK = *(*int32)(unsafe.Add(a, _consts[59]))
	dL = Fn2475(m, dK, 16784746, v)
	a = m.M
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	m.G0 = v + 32
	goto aw
ay:
	*(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[3]))) = T + bc
	dH = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*uint8)(unsafe.Add(a, uint32(dH+int32(uint32(T)>>4)))) = uint8(bb)
	bd = T
	goto v
av:
	dD = 0
	eM = *(*int64)(unsafe.Add(a, _consts[60]))
	eN = *(*int64)(unsafe.Add(a, _consts[61]))
	cN = eM + eN
	aX = int64(*(*uint32)(unsafe.Add(a, _consts[62])))
	eO = *(*int64)(unsafe.Add(a, _consts[63]))
	if eO < 51 {
		aZ = aX
		goto az
	}
	eP = *(*int64)(unsafe.Add(a, _consts[64]))
	cO = eP << 1
	cP = 134217728
	if cO < cP {
		goto aA
	}
	aY = cP
aB:
	if aX < aY {
		goto aC
	}
	cQ = aX
aD:
	aZ = cQ
az:
	cR = 134217728
	cS = int64(*(*uint32)(unsafe.Add(a, _consts[57])))
	if uint64(cS) < uint64(cR) {
		goto aE
	}
	aj = 0
aF:
	cT = 1048576
	if uint64(cT) < uint64(aj) {
		goto aG
	}
	cU = cT
aH:
	if uint64(aj) < uint64(aZ) {
		goto aI
	}
	cV = aZ
aJ:
	if cN < cV {
		goto aK
	}
	*(*int64)(unsafe.Add(a, _consts[60])) = 0
	Fn2524(m, cN)
	a = m.M
aK:
	if uint32(H) < 8193 {
		goto aL
	}
	dE = Fn2525(m, H, bb)
	a = m.M
	bd = dE
	goto v
aA:
	aY = cO
	goto aB
aC:
	cQ = aY
	goto aD
aE:
	aj = int64(uint64(cR-cS) >> 2)
	goto aF
aG:
	cU = aj
	goto aH
aI:
	cV = cU
	goto aJ
aL:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(H+7)>>3))+uint32(_consts[56]))))
	dF = Fn2523(m, as)
	a = m.M
	if dF == 0 {
		goto ax
	}
	bc = int32(*(*uint16)(unsafe.Add(a, uint32(as<<1)+uint32(_consts[2]))))
	at = as * 12
	T = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[3])))
	dG = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[4])))
	if uint32(dG) <= uint32(T) {
		H = bc
		goto u
	}
	goto ay
P:
	bg = be
	goto Q
b:
	return
g:
	cY = 0
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = cY
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = cY
	goto h
T:
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = base.F64_convert_i32_u(V)
	cX = 1
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = cX
	eS = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = eT
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = cX
	eU = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = eU
	Fn1121(m, b+688, b+464, b+448)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto b
	}
	goto V
U:
	if k&4398046511104 != 0 {
		bj = b + 768
		*(*int64)(unsafe.Add(a, uint32(bj)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(bj))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = int64(uint64(k)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	goto h
r:
	if base.F64_lt(B, float64(0)) != 0 {
		goto aM
	}
	bk = 2147483647
aN:
	if base.F64_ne(B, B) != 0 {
		goto aO
	}
	bl = bk
aP:
	bm = bl
	goto W
aM:
	bk = -2147483648
	goto aN
aO:
	bl = 0
	goto aP
i:
	de = 0
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = de
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = de
	goto j
s:
	fc = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = fd
	bt = base.F64_ne(s, base.F64_convert_i32_u(d))
	if bt != 0 {
		goto aQ
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(d4) <= uint32(d) {
		goto k
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(d5) <= uint32(d) {
		goto k
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	n = *(*int64)(unsafe.Add(a, uint32(c+d6+d<<3)))
	if n == 0 {
		goto k
	}
	if 18444492273895866367 < uint64(n) {
		goto aR
	}
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = n
l:
	o = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = o
	fl = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = fl
	C = *(*float64)(unsafe.Add(a, uint32(b)+656))
	a1 = float64(0)
	a0 = 0
	d9 = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(d9) <= uint32(d) {
		f = o
		g = C
		D = a1
		A = a0
		goto d
	}
	ea = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(ea) <= uint32(d) {
		f = o
		g = C
		D = a1
		A = a0
		goto d
	}
	eb = *(*int32)(unsafe.Add(a, uint32(e)+4))
	p = *(*int64)(unsafe.Add(a, uint32(c+eb+d<<3)))
	if p == 0 {
		f = o
		g = C
		D = a1
		A = a0
		goto d
	}
	if 18444492273895866367 < uint64(p) {
		goto aS
	}
	f = o
	g = C
	D = base.F64_reinterpret_i64(p)
	A = 1
d:
	bw = base.I32_wrap_i64(A)
	if bw == 5 {
		j = 0
		goto w
	}
	ax = base.I32_trunc_sat_f64_u(D)
	bx = 2147483647
	if uint32(ax) < uint32(bx) {
		goto aT
	}
	x = bx
aU:
	ay = *(*int32)(unsafe.Add(a, uint32(c+ax)))
	if bw != 67 {
		goto aV
	}
	by = 1
	bz = ay << (uint(by) % 32)
	if by <= bz {
		goto aW
	}
	L = 374761393
m:
	bV = (int32(uint32(L)>>15) ^ L) * -2048144777
	bW = (int32(uint32(bV)>>13) ^ bV) * -1028477379
	j = int32(uint32(bW)>>16) ^ bW
w:
	fO = *(*float64)(unsafe.Add(a, uint32(b)+688))
	bX = base.I32_trunc_sat_f64_u(fO)
	if bX == 0 {
		goto a
	}
	h = c + bX
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(h)+6)))
	if ab != 0 {
		goto aX
	}
	aH = *(*int32)(unsafe.Add(a, uint32(h)))
	aI = aH * 20
	y = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bY = aI + y
	if base.I32_wrap_i64(f) != 5 {
		goto aY
	}
	if aI < 1 {
		goto a
	}
	bZ = base.I32_trunc_sat_f64_u(g)
	b0 = 2147483647
	if uint32(bZ) < uint32(b0) {
		goto aZ
	}
	b1 = b0
a0:
	ac = y
a1:
	b2 = c + ac
	ee = *(*int32)(unsafe.Add(a, uint32(b2+4)))
	if ee != b1 {
		goto a2
	}
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(b2+18))))
	if ef&255 == 5 {
		z = ac
		goto e
	}
a2:
	b3 = ac + 20
	if b3 < bY {
		ac = b3
		goto a1
	}
a:
	if bt != 0 {
		goto a3
	}
	eB = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(eB) <= uint32(d) {
		goto n
	}
	eC = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(eC) <= uint32(d) {
		goto n
	}
	eD = *(*int32)(unsafe.Add(a, uint32(e)+4))
	q = *(*int64)(unsafe.Add(a, uint32(c+eD+d<<3)))
	if q == 0 {
		goto n
	}
	if 18444492273895866367 < uint64(q) {
		goto a4
	}
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = q
o:
	fw = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = fx
a5:
	an = 0
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = an
	fy = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = fy
	fz = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = fB
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = an
	Fn1516(m, b+768, b+240, b+224, b+208, 14)
	a = m.M
	eF = m.ExcPending
	if eF != 0 {
		goto b
	}
	goto c
X:
	fL = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = 0
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(fL))
	dg = base.F64_convert_i32_s(av)
	dh = base.F64_convert_i32_s(au)
	if l4 != 195 {
		goto a6
	}
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = dh
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = dg
	c1 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = c1
	al = 1
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = al
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = eZ
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = c1
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = al
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = e1
	Fn1562(m, b+592, b+144, b+128, b+112)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto b
	}
a7:
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = e6
	goto aa
Y:
	dU = Fn2503(m, bp, 72)
	a = m.M
	w = dU
	goto Z
a6:
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = dh
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = dg
	c2 = 67
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = c2
	am = 1
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = am
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = e2
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = c2
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = am
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = e4
	Fn1111(m, b+592, b+192, b+176, b+160)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto b
	}
	goto a7
ab:
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = s
	c3 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = c3
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = fa
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c3
	fb = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = fb
	Fn1121(m, b+656, b+64, b+48)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto b
	}
	goto ad
ac:
	if l&4398046511104 != 0 {
		bs = b + 768
		*(*int64)(unsafe.Add(a, uint32(bs)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(bs))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(l)), float64(2.251799813685248e+15))
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = int64(uint64(l)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = base.F64_convert_i32_u(base.I32_wrap_i64(l))
	goto j
x:
	fm = *(*int64)(unsafe.Add(a, uint32(b)+776))
	fN = *(*float64)(unsafe.Add(a, uint32(b)+768))
	f = c8
	g = di
	D = fN
	A = fm
	goto d
k:
	c7 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = c7
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = c7
	goto l
aQ:
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = s
	c4 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = c4
	fe = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ff
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = c4
	fg = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = fg
	Fn1121(m, b+768, b+432, b+416)
	a = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto b
	}
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = s
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = c5
	fh = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = fh
	c6 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = c6
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = c6
	fi = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = fj
	fk = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = fk
	fM = *(*float64)(unsafe.Add(a, uint32(b)+656))
	Fn1121(m, b+768, b+400, b+384)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto b
	}
	c8 = c5
	di = fM
	goto x
aR:
	if n&4398046511104 != 0 {
		bu = b + 768
		*(*int64)(unsafe.Add(a, uint32(bu)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(bu))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(n)), float64(2.251799813685248e+15))
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = int64(uint64(n)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = base.F64_convert_i32_u(base.I32_wrap_i64(n))
	goto l
aS:
	if p&4398046511104 != 0 {
		bv = b + 768
		*(*int64)(unsafe.Add(a, uint32(bv)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(bv))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(p)), float64(2.251799813685248e+15))
		c8 = o
		di = C
		goto x
	}
	f = o
	g = C
	D = base.F64_convert_i32_u(base.I32_wrap_i64(p))
	A = int64(uint64(p)>>43) & 255
	goto d
aT:
	x = ax
	goto aU
aV:
	aE = ay + x
	if ay < 4 {
		aa = x
		aF = 374761393
		goto a8
	}
	Z = x
	bP = 374761393
a9:
	bQ = Z + 4
	ec = *(*int32)(unsafe.Add(a, uint32(c+4+Z)))
	bR = base.I32_rotl(ec*-1028477379+bP, int32(17)) * 668265263
	if Z+8 <= aE {
		Z = bQ
		bP = bR
		goto a9
	}
	aa = bQ
	aF = bR
a8:
	if aE == aa {
		aG = aF
		goto ba
	}
	ed = *(*int32)(unsafe.Add(a, uint32(c+aa)+4))
	bS = -1
	aG = base.I32_rotl(ed&int32(int64(bS<<(uint((aE-aa)<<3)%32))^int64(bS))*-1028477379+aF, int32(17)) * 668265263
ba:
	bT = (int32(uint32(aG)>>15) ^ aG) * -2048144777
	bU = (int32(uint32(bT)>>13) ^ bT) * -1028477379
	j = int32(uint32(bU)>>16) ^ bU
	goto w
aW:
	bA = bz + x
	bB = 0
	az = bB
	bC = bB
	J = x + 2
	aA = 374761393
bb:
	bD = int32(*(*uint16)(unsafe.Add(a, uint32(c+J+2))))
	bE = int32(int64(bD&255<<(uint(az)%32)) | int64(bC))
	bF = az + 8
	if bF != 32 {
		Y = bF
		aB = bE
		K = aA
		goto bc
	}
	bG = 0
	Y = bG
	aB = bG
	K = base.I32_rotl(bE*-1028477379+aA, int32(17)) * 668265263
bc:
	bH = int32(uint32(bD) >> 8)
	if bH == 0 {
		aC = Y
		aD = aB
		goto bd
	}
	bI = int32(int64(bH<<(uint(Y)%32)) | int64(aB))
	bJ = Y + 8
	if bJ == 32 {
		goto be
	}
	aC = bJ
	aD = bI
bd:
	if bA <= J {
		goto bf
	}
	bM = aC
	bN = aD
	bO = K
bg:
	az = bM
	bC = bN
	J = J + 2
	aA = bO
	goto bb
bf:
	if aC == 0 {
		L = K
		goto m
	}
	L = base.I32_rotl(aD*-1028477379+K, int32(17)) * 668265263
	goto m
be:
	bK = base.I32_rotl(bI*-1028477379+K, int32(17)) * 668265263
	bL = 0
	if J < bA {
		bM = bL
		bN = bL
		bO = bK
		goto bg
	}
	L = bK
	goto m
y:
	if cA != 0 {
		goto c
	}
	goto a
z:
	if base.F64_lt(E, float64(0)) != 0 {
		goto bh
	}
	cy = 2147483647
bi:
	if base.F64_ne(E, E) != 0 {
		goto bj
	}
	cz = cy
bk:
	cA = cz
	goto y
aX:
	if base.I32_wrap_i64(f) != 5 {
		goto bl
	}
	cl = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	if cl == 0 {
		goto a
	}
	es = *(*int32)(unsafe.Add(a, _consts[51]))
	et = *(*int32)(unsafe.Add(a, uint32(c+es+ab*24)+8))
	ag = c + 17 + et
	cm = cl
bm:
	eu = *(*int32)(unsafe.Add(a, uint32(ag+-5)))
	if eu != base.I32_trunc_sat_f64_u(g) {
		goto bn
	}
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	if ev&255 == 5 {
		goto c
	}
bn:
	cn = cm + -1
	if cn == 0 {
		goto a
	}
	ag = ag + 12
	cm = cn
	goto bm
e:
	if z == 0 {
		goto a
	}
	er = *(*int32)(unsafe.Add(a, uint32(h)+12))
	E = base.F64_add(base.F64_div(base.F64_convert_i32_s(z-er), float64(20)), float64(1))
	if base.F64_gt(E, float64(-2.147483649e+09)) == 0 {
		goto z
	}
	if base.F64_lt(E, float64(2.147483648e+09)) == 0 {
		goto z
	}
	cA = base.I32_trunc_sat_f64_s(E)
	goto y
aY:
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if b4&8 != 0 {
		goto bo
	}
	if aI < 1 {
		goto a
	}
	N = y
bp:
	aJ = c + N
	eg = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if eg != j {
		goto bq
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(aJ+4)))
	if b5 == base.I32_trunc_sat_f64_u(g) {
		z = N
		goto e
	}
	c9 = int64(*(*uint8)(unsafe.Add(a, uint32(aJ+18))))
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = base.F64_convert_i32_s(b5)
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c9
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = c9
	fn = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = fo
	eh = Fn2594(m, b+304, b+288)
	a = m.M
	if eh != 0 {
		z = N
		goto e
	}
bq:
	b6 = N + 20
	if b6 < bY {
		N = b6
		goto bp
	}
	goto a
aZ:
	b1 = bZ
	goto a0
bo:
	if b4&32 == 0 {
		goto br
	}
	aK = c + y
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(aK)+19)))
	ad = aL & 31
	b7 = int32(1) << (uint(aL) % 32)
	if b7 < 16 {
		ae = 0
		goto A
	}
	if 15 < uint32(ad) {
		goto bs
	}
	t = base.F64_convert_i32_u(int32(5) << (uint(ad) % 32))
bt:
	if base.F64_gt(t, float64(-2.147483649e+09)) == 0 {
		goto B
	}
	if base.F64_lt(t, float64(2.147483648e+09)) == 0 {
		goto B
	}
	ae = base.I32_trunc_sat_f64_s(t)
A:
	aM = int32(int64(aK) + int64(int32(20)<<(uint(aL)%32)))
	if ae == 0 {
		goto bu
	}
	base.MemoryFill(m, aM, int32(0), ae)
bu:
	if aH < 1 {
		goto bv
	}
	af = 0
bw:
	ei = *(*int32)(unsafe.Add(a, uint32(aK+af*20)))
	ca = ei
bx:
	O = ca & int32(int64(int32(2)<<(uint(ad)%32))+int64(int32(-1)))
	if b7 < 32769 {
		goto by
	}
	cb = 2
	cc = aM + int32(uint32(O)>>(uint(cb)%32))*20 + O<<(uint(cb)%32)&12
	ej = *(*int32)(unsafe.Add(a, uint32(cc)))
	if ej != 0 {
		goto C
	}
	cd = af + 1
	*(*int32)(unsafe.Add(a, uint32(cc))) = cd
	aN = cd
bz:
	if aN != aH {
		af = aN
		goto bw
	}
bv:
	el = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	em = el & 223
	*(*uint8)(unsafe.Add(a, uint32(h)+4)) = uint8(em)
br:
	cg = c + y
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(cg)+19)))
	ch = int32(int64(cg) + int64(int32(20)<<(uint(aO)%32)))
	ci = j
bA:
	P = ci & int32(int64(int32(2)<<(uint(aO)%32))+int64(int32(-1)))
	if int32(1)<<(uint(aO)%32) < 32769 {
		goto bB
	}
	cj = 2
	en = *(*int32)(unsafe.Add(a, uint32(ch+int32(uint32(P)>>(uint(cj)%32))*20+P<<(uint(cj)%32)&12)))
	aP = en
bC:
	if aP == 0 {
		goto a
	}
	aQ = y + -20 + aP*20
	aR = c + aQ
	ep = *(*int32)(unsafe.Add(a, uint32(aR)))
	if ep != j {
		goto bD
	}
	ck = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	if ck == base.I32_trunc_sat_f64_u(g) {
		z = aQ
		goto e
	}
	da = int64(*(*uint8)(unsafe.Add(a, uint32(aR)+18)))
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = base.F64_convert_i32_s(ck)
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = da
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = da
	fp = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = fq
	eq = Fn2594(m, b+336, b+320)
	a = m.M
	if eq != 0 {
		z = aQ
		goto e
	}
bD:
	ci = P + 1
	goto bA
B:
	if base.F64_lt(t, float64(0)) != 0 {
		goto bE
	}
	b8 = 2147483647
bF:
	if base.F64_ne(t, t) != 0 {
		goto bG
	}
	b9 = b8
bH:
	ae = b9
	goto A
bs:
	t = base.F64_convert_i32_s(int32(10) << (uint(ad) % 32))
	goto bt
bE:
	b8 = -2147483648
	goto bF
bG:
	b9 = 0
	goto bH
bI:
	cf = af + 1
	*(*uint16)(unsafe.Add(a, uint32(ce))) = uint16(cf)
	aN = cf
	goto bz
C:
	ca = O + 1
	goto bx
by:
	ce = aM + O>>3*20 + O<<1&14
	ek = int32(*(*uint16)(unsafe.Add(a, uint32(ce))))
	if ek == 0 {
		goto bI
	}
	goto C
bB:
	eo = int32(*(*uint16)(unsafe.Add(a, uint32(ch+P>>3*20+P<<1&14))))
	aP = eo
	goto bC
bl:
	if ab == 1 {
		goto a
	}
	co = *(*int32)(unsafe.Add(a, _consts[51]))
	cp = ab * 24
	cq = co + cp
	cr = c + cq
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(cr)+6)))
	if 11 < uint32(ah) {
		goto bJ
	}
	if ah == 0 {
		goto a
	}
	ew = *(*int32)(unsafe.Add(a, uint32(cr)+8))
	aS = c + ew + 8
	aT = 0
bK:
	ex = *(*int32)(unsafe.Add(a, uint32(aS)))
	if ex == j {
		goto bL
	}
	cs = aT + 1
	if ah != cs {
		aS = aS + 12
		aT = cs
		goto bK
	}
	goto a
D:
	ez = *(*int32)(unsafe.Add(a, uint32(c+cv+cp)+8))
	cw = c + ez + cu*12
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	if cx == base.I32_trunc_sat_f64_u(g) {
		goto c
	}
	db = int64(*(*uint8)(unsafe.Add(a, uint32(cw+5))))
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = base.F64_convert_i32_s(cx)
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = db
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = db
	fr = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = fs
	eA = Fn2594(m, b+368, b+352)
	a = m.M
	if eA == 0 {
		goto a
	}
	goto c
bL:
	cu = aT + 1
	cv = co
	goto D
bJ:
	ct = Fn1585(m, cq, ah, j)
	a = m.M
	if ct == 0 {
		goto a
	}
	ey = *(*int32)(unsafe.Add(a, _consts[51]))
	cu = ct
	cv = ey
	goto D
bh:
	cy = -2147483648
	goto bi
bj:
	cz = 0
	goto bk
n:
	dd = 0
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = dd
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = dd
	goto o
a3:
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = s
	dc = 1
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = dc
	ft = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = fu
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = dc
	fv = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = fv
	Fn1121(m, b+640, b+272, b+256)
	a = m.M
	eE = m.ExcPending
	if eE != 0 {
		goto b
	}
	goto a5
a4:
	if q&4398046511104 != 0 {
		cB = b + 768
		*(*int64)(unsafe.Add(a, uint32(cB)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(cB))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(q)), float64(2.251799813685248e+15))
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = int64(uint64(q)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = base.F64_convert_i32_u(base.I32_wrap_i64(q))
	goto o
}
func Fn1014(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var j, c6, c7, c8, c9, da, db, a9, aB, dc, dd, ba, bb, aC, bc, aD int64
	var bd, be, T, bf, bg, bh, de, df, dg, bi, aE, dh, di, bj, bk, aF int64
	var bl, aG, bm, bn, U, bo, bp, bq, dj, dk, dl, dm, dn, do, dp, dq int64
	var dr, ds, br, dt, du, dv, dw, dx, dy, dz, dA, bs, dB, bt, V, dC int64
	var dD, dE, bu, W, dF, dG, dH, bv, bw, dI, dJ, bx, X, dK, dL, dM int64
	var by, Y, dN, dO, dP, bz, bA, Z, dQ, dR, bB, bC, bD, bE, dS, dT int64
	var bF, bG, dU, dV, dW, dX, dY, dZ, bH, bI, bJ, d0, d1, bK, bL, d2 int64
	var d3, d4, d5, bM, d6, bN, d7, bO, d8, bP, d9, bQ, ea, bR, eb, aa int64
	var ec, ed, bS, bT, bU, ee, ef, bV, bW, eg, eh, ei, ej, bX, bY, ek int64
	var el, em, en, eo, ep int64
	var eq, b, r, s, e, bZ, g, h, aH, b0, J, t, u, b1, v, aI int32
	var er, b2, b3, ab, b4, aJ, b5, b6, b7, o, es, w, K, et, eu, ev int32
	var aK, ew, ac, aL, x, ex, ey, ez, eA, eB, aM, eC, eD, eE, eF, b8 int32
	var ad, aN, y, eG, eH, eI, eJ, eK, z, L, eL, eM, eN, aO, eO, ae int32
	var aP, A, eP, eQ, eR, eS, eT, aQ, eU, eV, eW, eX, N, eY, b9, ca int32
	var aR, cb, eZ, cc, cd, e0, aS, d, ce, cf, aT, cg, O, B, c, aU int32
	var aV, e1, ch, p, e2, ci, P, e3, C, af, cj, e4, ck, aW, aX, aY int32
	var e5, cl, D, Q, aZ, e6, e7, cm, cn, a0, co, f, cp, e8, E, e9 int32
	var fa, cq, R, ag, F, fb, fc, cr, fd, a1, ah, fe, ai, aj, cs, ak int32
	var al, ct, ff, cu, cv, a2, am, fg, fh, fi, fj, G, cw, cx, an, cy int32
	var fk, fl, fm, ao, cz, cA, cB, fn, fo, fp, fq, cC, fr, fs, ft, ap int32
	var fu, fv, a3, aq, cD, ar, as, cE, fw, cF, cG, a4, at, fx, fy, fz int32
	var fA, k, cH, cI, au, cJ, cK, cL, a5, av, fB, fC, fD, fE, H, fF int32
	var cM, aw, cN, fG, fH, fI, cO, ax, cP, cQ, cR, cS, a6, ay, fJ, fK int32
	var fL, fM, I, fN, cT, az, cU, fO, fP, fQ, fR, cV, fS, fT, fU, fV int32
	var fW, fX, cW, cX, fY, l, cY, cZ, a7, c0, c1, c2, fZ, n, f0, S float64
	var i, q, c3, a8, aA, f1, c4, c5, f2, f3 float64
	_, _, _, _, _, _, _ = eu, eC, eF, eM, eU, eX, eY
	j = 0
	eq = m.G0
	b = eq - 1120
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = j
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	fW = *(*float64)(unsafe.Add(a, uint32(l1)))
	s = r + base.I32_trunc_sat_f64_u(fW)
	e = int32(*(*uint16)(unsafe.Add(a, uint32(s)+6)))
	bZ = *(*int32)(unsafe.Add(a, uint32(s)+12))
	g = int32(*(*uint16)(unsafe.Add(a, uint32(s)+4)))
	fX = *(*float64)(unsafe.Add(a, uint32(l2)))
	h = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = 2
	if h == 67 {
		goto w
	}
	cW = float64(0)
x:
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = cW
	aH = base.I32_trunc_sat_f64_u(fX)
	b0 = 2147483647
	if uint32(aH) < uint32(b0) {
		goto y
	}
	J = b0
z:
	t = r + J
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = 2
	b1 = g & 144
	if b1 != 0 {
		goto A
	}
	cX = float64(0)
B:
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = cX
	if b1 == 0 {
		goto C
	}
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = c7
C:
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = c9
	v = r + bZ
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(v)+4)))
	er = int32(*(*uint8)(unsafe.Add(a, uint32(v)+3)))
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(v)+2)))
	b3 = int32(*(*uint16)(unsafe.Add(a, uint32(v))))
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(v)+6)))
	b4 = (ab+e)<<3 + 1536
	aJ = *(*int32)(unsafe.Add(a, _consts[65]))
	if aJ < b4 {
		goto D
	}
	fY = *(*float64)(unsafe.Add(a, _consts[66]))
	cZ = fY
E:
	*(*int32)(unsafe.Add(a, _consts[67])) = base.I32_trunc_sat_f64_u(cZ)
	if u < l4+b3 {
		goto b
	}
	aR = bZ + 40
	if g&32 == 0 {
		goto F
	}
	dk = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = dn
	cb = Fn1587(m, aR, J, u, b+800, b+784, g, e, ab, l4)
	a = m.M
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
	if cb == -1 {
		goto b
	}
	ag = l4
	F = cb
k:
	fb = 0
	*(*int32)(unsafe.Add(a, _consts[68])) = ag
	if g&33 == fb {
		cr = ag
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = F
	fc = *(*int32)(unsafe.Add(a, _consts[68]))
	cr = fc
G:
	dx = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = dA
	Fn1015(m, b+1104, b+704, b+688, cr, F, e)
	a = m.M
	fd = m.ExcPending
	if fd != 0 {
		goto a
	}
	switch l3 + -1 {
	case 0:
		goto H
	case 1:
		goto I
	default:
	}
	a1 = 0
	ah = *(*int32)(unsafe.Add(a, _consts[67]))
	fe = *(*int32)(unsafe.Add(a, _consts[68]))
	ai = e + 1
	if a1 < ai {
		goto J
	}
	aj = a1
K:
	cs = 4
	if cs < aj {
		goto L
	}
	ak = cs
M:
	if 16777217 <= aj {
		goto N
	}
	al = ak << 3
	ct = al + 16
	if uint32(ct) < 8193 {
		goto O
	}
	ff = Fn2503(m, ct, 72)
	a = m.M
	G = ff
l:
	cw = 0
	cx = *(*int32)(unsafe.Add(a, _consts[0]))
	an = cx + G
	*(*int32)(unsafe.Add(a, uint32(an)+12)) = cw
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = ak
	cy = G + 16
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = cy
	*(*int32)(unsafe.Add(a, uint32(an))) = a1
	if al == cw {
		goto P
	}
	base.MemoryFill(m, cx+cy, int32(0), al)
P:
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = base.F64_convert_i32_u(G)
	bs = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = bs
	dB = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = dB
	c3 = base.F64_convert_i32_u(aH)
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = c3
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = 0
	a8 = base.F64_convert_i32_s(F)
	aA = base.F64_convert_i32_s(fe)
	if h != 195 {
		goto Q
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = aA
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = a8
	bt = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = bt
	V = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = V
	dC = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = dC
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = V
	dD = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = dE
	Fn1562(m, b+944, b+624, b+608, b+592)
	a = m.M
	fk = m.ExcPending
	if fk != 0 {
		goto a
	}
R:
	bv = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bw
	f1 = *(*float64)(unsafe.Add(a, uint32(b)+1024))
	Fn2586(m, b+1104, base.I32_trunc_sat_f64_u(f1), b+576)
	a = m.M
	fm = m.ExcPending
	if fm != 0 {
		goto a
	}
	if e == 0 {
		goto S
	}
	ao = r + ah
	cz = e
T:
	cA = *(*int32)(unsafe.Add(a, uint32(ao)))
	if cA == -1 {
		goto m
	}
	cB = *(*int32)(unsafe.Add(a, uint32(ao+4)))
	if cB == -1 {
		goto m
	}
	dI = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = dJ
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = c3
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = 0
	c4 = base.F64_convert_i32_s(cB)
	c5 = base.F64_convert_i32_s(cA)
	if h != 195 {
		goto U
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = c5
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = c4
	bx = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = bx
	X = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = X
	dK = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = dK
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = X
	dL = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = dM
	Fn1562(m, b+944, b+496, b+480, b+464)
	a = m.M
	fn = m.ExcPending
	if fn != 0 {
		goto a
	}
V:
	bz = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bA
	f2 = *(*float64)(unsafe.Add(a, uint32(b)+1024))
	Fn2586(m, b+1104, base.I32_trunc_sat_f64_u(f2), b+448)
	a = m.M
	fp = m.ExcPending
	if fp != 0 {
		goto a
	}
W:
	cC = cz + -1
	if cC != 0 {
		ao = ao + 8
		cz = cC
		goto T
	}
S:
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = dR
	Fn1129(m, b+1104, b+432)
	a = m.M
	fr = m.ExcPending
	if fr != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = aA
	f3 = *(*float64)(unsafe.Add(a, uint32(b)+1104))
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(f3))
	bB = 7
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = bB
	bC = 4674210846652497920
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = bC
	bD = 195
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = bD
	bE = 1
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bE
	dS = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = dT
	Fn1312(m, b+1104, b+416, b+400, b+384, 14)
	a = m.M
	fs = m.ExcPending
	if fs != 0 {
		goto a
	}
	bF = 4674215244699009024
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = bF
	bG = 195
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bG
	dU = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = dX
	Fn1312(m, b+1104, b+368, b+352, b+336, 14)
	a = m.M
	ft = m.ExcPending
	if ft != 0 {
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(s)+16))
	dY = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = dZ
	if ap != 0 {
		goto X
	}
	bH = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = bH
Y:
	bK = 195
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = bK
	bL = 4674219642745520128
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = bL
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = d3
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bK
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = d5
	Fn1312(m, b+1104, b+288, b+272, b+256, 14)
	a = m.M
	fv = m.ExcPending
	if fv != 0 {
		goto a
	}
	if g&64 == 0 {
		goto Z
	}
	a3 = 0
	if a3 < ai {
		goto aa
	}
	aq = a3
ab:
	cD = 4
	if cD < aq {
		goto ac
	}
	ar = cD
ad:
	if 16777217 <= aq {
		goto ae
	}
	as = ar << 3
	cE = as + 16
	if uint32(cE) < 8193 {
		goto af
	}
	fw = Fn2503(m, cE, 72)
	a = m.M
	k = fw
n:
	cH = 0
	cI = *(*int32)(unsafe.Add(a, _consts[0]))
	au = cI + k
	*(*int32)(unsafe.Add(a, uint32(au)+12)) = cH
	*(*int32)(unsafe.Add(a, uint32(au)+8)) = ar
	cJ = k + 16
	*(*int32)(unsafe.Add(a, uint32(au)+4)) = cJ
	*(*int32)(unsafe.Add(a, uint32(au))) = a3
	if as == cH {
		goto ag
	}
	base.MemoryFill(m, cI+cJ, int32(0), as)
ag:
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = base.F64_convert_i32_u(k)
	cK = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	cL = int32(*(*uint16)(unsafe.Add(a, uint32(cK<<1)+uint32(_consts[2]))))
	a5 = cK * 12
	av = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[3])))
	fB = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[4])))
	if uint32(fB) <= uint32(av) {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[3]))) = av + cL
	fC = *(*int32)(unsafe.Add(a, _consts[5]))
	fD = 72
	*(*uint8)(unsafe.Add(a, uint32(fC+int32(uint32(av)>>4)))) = uint8(fD)
	H = av
ai:
	fF = 0
	cM = *(*int32)(unsafe.Add(a, _consts[0]))
	aw = cM + H
	*(*int32)(unsafe.Add(a, uint32(aw)+12)) = fF
	*(*int32)(unsafe.Add(a, uint32(aw)+8)) = 4
	cN = H + 16
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = cN
	*(*int32)(unsafe.Add(a, uint32(aw))) = 0
	base.MemoryFill(m, cM+cN, int32(0), int32(32))
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = aA
	bM = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bM
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = d6
	Fn2586(m, b+1104, H, b+240)
	a = m.M
	fG = m.ExcPending
	if fG != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = a8
	bN = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bN
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d7
	Fn2586(m, b+1104, H, b+224)
	a = m.M
	fH = m.ExcPending
	if fH != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = base.F64_convert_i32_u(H)
	bO = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bO
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = d8
	Fn2586(m, b+1104, k, b+208)
	a = m.M
	fI = m.ExcPending
	if fI != 0 {
		goto a
	}
	if e == 0 {
		goto aj
	}
	cO = e
	ax = r + ah
ak:
	cP = *(*int32)(unsafe.Add(a, uint32(ax)))
	if cP == -1 {
		goto o
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(ax+4)))
	if cQ == -1 {
		goto o
	}
	cR = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	cS = int32(*(*uint16)(unsafe.Add(a, uint32(cR<<1)+uint32(_consts[2]))))
	a6 = cR * 12
	ay = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[3])))
	fJ = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[4])))
	if uint32(fJ) <= uint32(ay) {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[3]))) = ay + cS
	fK = *(*int32)(unsafe.Add(a, _consts[5]))
	fL = 72
	*(*uint8)(unsafe.Add(a, uint32(fK+int32(uint32(ay)>>4)))) = uint8(fL)
	I = ay
am:
	fN = 0
	cT = *(*int32)(unsafe.Add(a, _consts[0]))
	az = cT + I
	*(*int32)(unsafe.Add(a, uint32(az)+12)) = fN
	*(*int32)(unsafe.Add(a, uint32(az)+8)) = 4
	cU = I + 16
	*(*int32)(unsafe.Add(a, uint32(az)+4)) = cU
	*(*int32)(unsafe.Add(a, uint32(az))) = 0
	base.MemoryFill(m, cT+cU, int32(0), int32(32))
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = base.F64_convert_i32_s(cP)
	bP = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bP
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = d9
	Fn2586(m, b+1104, I, b+176)
	a = m.M
	fO = m.ExcPending
	if fO != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = base.F64_convert_i32_s(cQ)
	bQ = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bQ
	ea = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ea
	Fn2586(m, b+1104, I, b+160)
	a = m.M
	fP = m.ExcPending
	if fP != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = base.F64_convert_i32_u(I)
	bR = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bR
	eb = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = eb
	Fn2586(m, b+1104, k, b+144)
	a = m.M
	fQ = m.ExcPending
	if fQ != 0 {
		goto a
	}
an:
	cV = cO + -1
	if cV != 0 {
		cO = cV
		ax = ax + 8
		goto ak
	}
aj:
	ec = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ed
	Fn1129(m, b+1024, b+128)
	a = m.M
	fS = m.ExcPending
	if fS != 0 {
		goto a
	}
	if ap != 0 {
		goto ao
	}
	bS = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = bS
p:
	bV = 195
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = bV
	bW = 4674219642745520128
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = bW
	eg = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = eh
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bW
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bV
	ei = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ej
	Fn1312(m, b+1104, b+80, b+64, b+48, 14)
	a = m.M
	fU = m.ExcPending
	if fU != 0 {
		goto a
	}
	bX = 4674224040792031232
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = bX
	bY = 195
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bY
	ek = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = el
	em = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b))) = em
	en = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = en
	Fn1312(m, b+1104, b+32, b+16, b, 14)
	a = m.M
	fV = m.ExcPending
	if fV != 0 {
		goto a
	}
Z:
	eo = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ep
d:
	m.G0 = b + 1120
	return
w:
	cW = float64(1)
	goto x
y:
	J = aH
	goto z
A:
	cX = float64(1)
	goto B
D:
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = 1
	if aJ != 0 {
		goto ap
	}
	l = float64(1024)
aq:
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = l
	if base.F64_gt(l, float64(-2.147483649e+09)) == 0 {
		goto q
	}
	if base.F64_lt(l, float64(2.147483648e+09)) == 0 {
		goto q
	}
	b7 = base.I32_trunc_sat_f64_s(l)
ar:
	o = b7
as:
	if o < b4 {
		o = o << 1
		goto as
	}
	if uint32(o) < 8193 {
		goto at
	}
	es = m.G0
	w = es - 32
	m.G0 = w
	K = o
r:
	et = *(*int32)(unsafe.Add(a, _consts[11]))
	if et != 0 {
		goto au
	}
	Fn2505(m)
	a = m.M
	goto r
ap:
	l = base.F64_convert_i32_s(aJ)
	goto aq
q:
	if base.F64_lt(l, float64(0)) != 0 {
		goto av
	}
	b5 = 2147483647
aw:
	if base.F64_ne(l, l) != 0 {
		goto ax
	}
	b6 = b5
ay:
	b7 = b6
	goto ar
av:
	b5 = -2147483648
	goto aw
ax:
	b6 = 0
	goto ay
e:
	*(*int64)(unsafe.Add(a, _consts[69])) = 195
	eY = 0
	*(*int32)(unsafe.Add(a, _consts[65])) = o
	b9 = 2147483647
	if uint32(N) < uint32(b9) {
		goto az
	}
	ca = b9
aA:
	cY = base.F64_convert_i32_u(ca)
	*(*float64)(unsafe.Add(a, _consts[66])) = cY
	cZ = cY
	goto E
at:
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(o+7)>>3))+uint32(_consts[56]))))
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(b8<<1)+uint32(_consts[2]))))
	aN = b8 * 12
	y = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[3])))
	eG = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[4])))
	if uint32(eG) <= uint32(y) {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[3]))) = y + ad
	eH = 0
	eI = *(*int32)(unsafe.Add(a, _consts[5]))
	eJ = 254
	*(*uint8)(unsafe.Add(a, uint32(eI+int32(uint32(y)>>4)))) = uint8(eJ)
	if ad == eH {
		N = y
		goto e
	}
	base.MemoryFill(m, r+y, int32(0), ad)
	N = y
	goto e
aC:
	N = aM
	goto e
aD:
	eC = 0
	eD = *(*int32)(unsafe.Add(a, _consts[57]))
	*(*int32)(unsafe.Add(a, uint32(w+16))) = eD
	*(*int32)(unsafe.Add(a, uint32(w))) = K
	de = *(*int64)(unsafe.Add(a, _consts[58]))
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = int64(uint64(de) >> 20)
	eE = *(*int32)(unsafe.Add(a, _consts[59]))
	eF = Fn2475(m, eE, 16784746, w)
	a = m.M
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	m.G0 = w + 32
	goto aC
aE:
	*(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[3]))) = x + ac
	ey = *(*int32)(unsafe.Add(a, _consts[5]))
	ez = -2
	*(*uint8)(unsafe.Add(a, uint32(ey+int32(uint32(x)>>4)))) = uint8(ez)
	if ac == 0 {
		aM = x
		goto h
	}
	eA = 0
	eB = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, eB+x, eA, ac)
	aM = x
	goto h
au:
	eu = 0
	da = *(*int64)(unsafe.Add(a, _consts[60]))
	db = *(*int64)(unsafe.Add(a, _consts[61]))
	a9 = da + db
	aB = int64(*(*uint32)(unsafe.Add(a, _consts[62])))
	dc = *(*int64)(unsafe.Add(a, _consts[63]))
	if dc < 51 {
		aD = aB
		goto aF
	}
	dd = *(*int64)(unsafe.Add(a, _consts[64]))
	ba = dd << 1
	bb = 134217728
	if ba < bb {
		goto aG
	}
	aC = bb
aH:
	if aB < aC {
		goto aI
	}
	bc = aB
aJ:
	aD = bc
aF:
	bd = 134217728
	be = int64(*(*uint32)(unsafe.Add(a, _consts[57])))
	if uint64(be) < uint64(bd) {
		goto aK
	}
	T = 0
aL:
	bf = 1048576
	if uint64(bf) < uint64(T) {
		goto aM
	}
	bg = bf
aN:
	if uint64(T) < uint64(aD) {
		goto aO
	}
	bh = aD
aP:
	if a9 < bh {
		goto aQ
	}
	*(*int64)(unsafe.Add(a, _consts[60])) = 0
	Fn2524(m, a9)
	a = m.M
aQ:
	if uint32(K) < 8193 {
		goto aR
	}
	ev = Fn2525(m, K, 0)
	a = m.M
	aM = ev
	goto h
aG:
	aC = ba
	goto aH
aI:
	bc = aC
	goto aJ
aK:
	T = int64(uint64(bd-be) >> 2)
	goto aL
aM:
	bg = T
	goto aN
aO:
	bh = bg
	goto aP
aR:
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(K+7)>>3))+uint32(_consts[56]))))
	ew = Fn2523(m, aK)
	a = m.M
	if ew == 0 {
		goto aD
	}
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(aK<<1)+uint32(_consts[2]))))
	aL = aK * 12
	x = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[3])))
	ex = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[4])))
	if uint32(ex) <= uint32(x) {
		K = ac
		goto r
	}
	goto aE
aB:
	eK = m.G0
	z = eK - 32
	m.G0 = z
	L = ad
s:
	eL = *(*int32)(unsafe.Add(a, _consts[11]))
	if eL != 0 {
		goto aS
	}
	Fn2505(m)
	a = m.M
	goto s
aT:
	N = aQ
	goto e
aU:
	eU = 0
	eV = *(*int32)(unsafe.Add(a, _consts[57]))
	*(*int32)(unsafe.Add(a, uint32(z+16))) = eV
	*(*int32)(unsafe.Add(a, uint32(z))) = L
	dj = *(*int64)(unsafe.Add(a, _consts[58]))
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = int64(uint64(dj) >> 20)
	eW = *(*int32)(unsafe.Add(a, _consts[59]))
	eX = Fn2475(m, eW, 16784746, z)
	a = m.M
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	m.G0 = z + 32
	goto aT
aV:
	*(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[3]))) = A + ae
	eQ = *(*int32)(unsafe.Add(a, _consts[5]))
	eR = -2
	*(*uint8)(unsafe.Add(a, uint32(eQ+int32(uint32(A)>>4)))) = uint8(eR)
	if ae == 0 {
		aQ = A
		goto i
	}
	eS = 0
	eT = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, eT+A, eS, ae)
	aQ = A
	goto i
aS:
	eM = 0
	df = *(*int64)(unsafe.Add(a, _consts[60]))
	dg = *(*int64)(unsafe.Add(a, _consts[61]))
	bi = df + dg
	aE = int64(*(*uint32)(unsafe.Add(a, _consts[62])))
	dh = *(*int64)(unsafe.Add(a, _consts[63]))
	if dh < 51 {
		aG = aE
		goto aW
	}
	di = *(*int64)(unsafe.Add(a, _consts[64]))
	bj = di << 1
	bk = 134217728
	if bj < bk {
		goto aX
	}
	aF = bk
aY:
	if aE < aF {
		goto aZ
	}
	bl = aE
a0:
	aG = bl
aW:
	bm = 134217728
	bn = int64(*(*uint32)(unsafe.Add(a, _consts[57])))
	if uint64(bn) < uint64(bm) {
		goto a1
	}
	U = 0
a2:
	bo = 1048576
	if uint64(bo) < uint64(U) {
		goto a3
	}
	bp = bo
a4:
	if uint64(U) < uint64(aG) {
		goto a5
	}
	bq = aG
a6:
	if bi < bq {
		goto a7
	}
	*(*int64)(unsafe.Add(a, _consts[60])) = 0
	Fn2524(m, bi)
	a = m.M
a7:
	if uint32(L) < 8193 {
		goto a8
	}
	eN = Fn2525(m, L, 0)
	a = m.M
	aQ = eN
	goto i
aX:
	aF = bj
	goto aY
aZ:
	bl = aF
	goto a0
a1:
	U = int64(uint64(bm-bn) >> 2)
	goto a2
a3:
	bp = U
	goto a4
a5:
	bq = bp
	goto a6
a8:
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(L+7)>>3))+uint32(_consts[56]))))
	eO = Fn2523(m, aO)
	a = m.M
	if eO == 0 {
		goto aU
	}
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(aO<<1)+uint32(_consts[2]))))
	aP = aO * 12
	A = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[3])))
	eP = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[4])))
	if uint32(eP) <= uint32(A) {
		L = ae
		goto s
	}
	goto aV
az:
	ca = N
	goto aA
b:
	if g&33 == 0 {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = 0
a9:
	switch l3 + -1 {
	case 0:
		goto ba
	case 1:
		goto bb
	default:
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto d
F:
	if g&4 != 0 {
		goto t
	}
	if b2&255 != 1 {
		goto t
	}
	if l4 != 0 {
		goto b
	}
	do = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = dr
	cc = 0
	cd = Fn1587(m, aR, J, u, b+736, b+720, g, e, ab, cc)
	a = m.M
	e0 = m.ExcPending
	if e0 != 0 {
		goto a
	}
	if cd != -1 {
		ag = cc
		F = cd
		goto k
	}
	goto b
a:
	return
t:
	aS = b2 & 255
	if aS != 2 {
		goto bc
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = 1
	n = float64(2)
bd:
	d = u - b3
	if base.F64_gt(n, float64(-2.147483649e+09)) == 0 {
		goto u
	}
	if base.F64_lt(n, float64(2.147483648e+09)) == 0 {
		goto u
	}
	aT = base.I32_trunc_sat_f64_s(n)
be:
	if d < l4 {
		goto b
	}
	cg = v + 8
	O = t + 4
	B = d + 1
	f0 = *(*float64)(unsafe.Add(a, uint32(b)+1040))
	c = l4
	S = n
bf:
	switch aT + -2 {
	case 0:
		goto bg
	case 1:
		goto bh
	default:
	}
	if aT != 1 {
		f = c
		q = S
		goto c
	}
	if c == 0 {
		f = c
		q = S
		goto c
	}
	if d < c {
		goto b
	}
	Q = c
	aZ = t + 2 + c<<1
bi:
	if h != 67 {
		goto bj
	}
	e6 = int32(*(*uint16)(unsafe.Add(a, uint32(aZ))))
	i = base.F64_convert_i32_u(e6)
bk:
	if base.F64_gt(i, float64(-2.147483649e+09)) == 0 {
		goto v
	}
	if base.F64_lt(i, float64(2.147483648e+09)) == 0 {
		goto v
	}
	a0 = base.I32_trunc_sat_f64_s(i)
bl:
	switch a0 + -10 {
	case 0, 3:
		f = Q
		q = i
		goto c
	case 1, 2:
		goto bm
	default:
	}
	if uint32(a0+-8232) < 2 {
		f = Q
		q = i
		goto c
	}
bm:
	co = Q + 1
	if B != co {
		Q = co
		aZ = aZ + 2
		goto bi
	}
	goto b
bc:
	if aS == 1 {
		goto bn
	}
	a7 = float64(0)
bo:
	if er&255 != 0 {
		goto bp
	}
	c0 = float64(3)
bq:
	if h == 67 {
		goto br
	}
	c1 = float64(3)
bs:
	if aS == 3 {
		goto bt
	}
	c2 = a7
bu:
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = c2
	ds = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = ds
	br = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = br
	fZ = *(*float64)(unsafe.Add(a, uint32(b)+1024))
	n = fZ
	goto bd
bn:
	a7 = float64(1)
	goto bo
bp:
	c0 = a7
	goto bq
br:
	c1 = c0
	goto bs
bt:
	c2 = c1
	goto bu
u:
	if base.F64_lt(n, float64(0)) != 0 {
		goto bv
	}
	ce = 2147483647
bw:
	if base.F64_ne(n, n) != 0 {
		goto bx
	}
	cf = ce
by:
	aT = cf
	goto be
bv:
	ce = -2147483648
	goto bw
bx:
	cf = 0
	goto by
c:
	dt = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = dw
	cp = Fn1587(m, aR, J, u, b+768, b+752, g, e, ab, f)
	a = m.M
	e8 = m.ExcPending
	if e8 != 0 {
		goto a
	}
	if cp == -1 {
		goto bz
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = q
	ag = f
	F = cp
	goto k
bh:
	if h == 67 {
		goto bA
	}
	if d < c {
		D = c
		goto f
	}
	af = c
bB:
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(O+af))))
	e4 = int32(*(*uint8)(unsafe.Add(a, uint32(cg+int32(uint32(cj)>>3)))))
	if int32(uint32(e4)>>(uint(cj&7)%32))&1 != 0 {
		D = af
		goto f
	}
	ck = af + 1
	if B != ck {
		af = ck
		goto bB
	}
bC:
	D = B
f:
	if d < D {
		goto b
	}
	f = D
	q = S
	goto c
bg:
	if h != 67 {
		goto bD
	}
	if d < c {
		C = c
		goto g
	}
	aU = c
	aV = O + c<<1
bE:
	e1 = int32(*(*uint16)(unsafe.Add(a, uint32(aV))))
	if e1 == aI {
		C = aU
		goto g
	}
	ch = aU + 1
	if B != ch {
		aU = ch
		aV = aV + 2
		goto bE
	}
bF:
	C = B
g:
	if C <= d {
		f = C
		q = S
		goto c
	}
	goto b
bD:
	p = c
bG:
	if d < p+3 {
		goto bH
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(O+p)))
	ci = e2 ^ aI*16843009
	if (ci^-1)&(ci+-16843009)&-2139062144 == 0 {
		p = p + 4
		goto bG
	}
bH:
	if !(p <= d) {
		C = p
		goto g
	}
	P = p
bI:
	e3 = int32(*(*uint8)(unsafe.Add(a, uint32(O+P))))
	if aI == e3 {
		C = P
		goto g
	}
	if P < d {
		P = P + 1
		goto bI
	}
	goto bF
bA:
	if d < c {
		D = c
		goto f
	}
	aW = c
	aX = O + c<<1
bJ:
	aY = int32(*(*uint16)(unsafe.Add(a, uint32(aX))))
	if 255 < uint32(aY) {
		goto bK
	}
	e5 = int32(*(*uint8)(unsafe.Add(a, uint32(cg+int32(uint32(aY)>>3)))))
	if int32(uint32(e5)>>(uint(aY&7)%32))&1 != 0 {
		D = aW
		goto f
	}
bK:
	cl = aW + 1
	if B != cl {
		aW = cl
		aX = aX + 2
		goto bJ
	}
	goto bC
bj:
	e7 = int32(*(*uint8)(unsafe.Add(a, uint32(t+3+Q))))
	i = base.F64_convert_i32_u(e7)
	goto bk
v:
	if base.F64_lt(i, float64(0)) != 0 {
		goto bL
	}
	cm = 2147483647
bM:
	if base.F64_ne(i, i) != 0 {
		goto bN
	}
	cn = cm
bO:
	a0 = cn
	goto bl
bL:
	cm = -2147483648
	goto bM
bN:
	cn = 0
	goto bO
bz:
	E = f + 1
	if base.F64_ne(f0, float64(0)) != 0 {
		goto bP
	}
	R = E
j:
	if R <= d {
		c = R
		S = q
		goto bf
	}
	goto b
bP:
	if !(E < u) {
		R = E
		goto j
	}
	e9 = int32(*(*uint16)(unsafe.Add(a, uint32(t+E<<1)+4)))
	if e9&64512 != 56320 {
		R = E
		goto j
	}
	fa = int32(*(*uint16)(unsafe.Add(a, uint32(t+f<<1)+4)))
	if fa&64512 == 55296 {
		goto bQ
	}
	cq = E
bR:
	R = cq
	goto j
bQ:
	cq = f + 2
	goto bR
bb:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0))) = -4616189618054758400
	goto d
ba:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto d
I:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_s(F)
	goto d
H:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	goto d
J:
	aj = ai
	goto K
L:
	ak = aj
	goto M
N:
	Fn2571(m, base.I64_extend_i32_u(ak))
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
O:
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(al+23)>>3))+uint32(_consts[56]))))
	cv = int32(*(*uint16)(unsafe.Add(a, uint32(cu<<1)+uint32(_consts[2]))))
	a2 = cu * 12
	am = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[3])))
	fg = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[4])))
	if !(uint32(fg) <= uint32(am)) {
		*(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[3]))) = am + cv
		fh = *(*int32)(unsafe.Add(a, _consts[5]))
		fi = 72
		*(*uint8)(unsafe.Add(a, uint32(fh+int32(uint32(am)>>4)))) = uint8(fi)
		G = am
		goto l
	}
	fj = Fn2503(m, cv, 72)
	a = m.M
	G = fj
	goto l
Q:
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = aA
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = a8
	bu = 67
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = bu
	W = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = W
	dF = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = dF
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = W
	dG = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = dH
	Fn1111(m, b+944, b+672, b+656, b+640)
	a = m.M
	fl = m.ExcPending
	if fl != 0 {
		goto a
	}
	goto R
m:
	Z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = Z
	Fn2586(m, b+1104, G, b+560)
	a = m.M
	fq = m.ExcPending
	if fq != 0 {
		goto a
	}
	goto W
U:
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = c5
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = c4
	by = 67
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = by
	Y = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = Y
	dN = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = dN
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = Y
	dO = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = dP
	Fn1111(m, b+944, b+544, b+528, b+512)
	a = m.M
	fo = m.ExcPending
	if fo != 0 {
		goto a
	}
	goto V
X:
	bI = 2
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = bI
	bJ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = bJ
	d0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = d1
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bI
	Fn1013(m, b+1008, ap, ah, b+320, h, b+304)
	a = m.M
	fu = m.ExcPending
	if fu != 0 {
		goto a
	}
	goto Y
aa:
	aq = ai
	goto ab
ac:
	ar = aq
	goto ad
ae:
	Fn2571(m, base.I64_extend_i32_u(ar))
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
af:
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(as+23)>>3))+uint32(_consts[56]))))
	cG = int32(*(*uint16)(unsafe.Add(a, uint32(cF<<1)+uint32(_consts[2]))))
	a4 = cF * 12
	at = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[3])))
	fx = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[4])))
	if !(uint32(fx) <= uint32(at)) {
		*(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[3]))) = at + cG
		fy = *(*int32)(unsafe.Add(a, _consts[5]))
		fz = 72
		*(*uint8)(unsafe.Add(a, uint32(fy+int32(uint32(at)>>4)))) = uint8(fz)
		k = at
		goto n
	}
	fA = Fn2503(m, cG, 72)
	a = m.M
	k = fA
	goto n
ah:
	fE = Fn2503(m, cL, 72)
	a = m.M
	H = fE
	goto ai
o:
	aa = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aa
	Fn2586(m, b+1104, k, b+192)
	a = m.M
	fR = m.ExcPending
	if fR != 0 {
		goto a
	}
	goto an
al:
	fM = Fn2503(m, cS, 72)
	a = m.M
	I = fM
	goto am
ao:
	bT = 2
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = bT
	bU = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = bU
	ee = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ef
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bT
	Fn1013(m, b+1008, ap, ah, b+112, h, b+96)
	a = m.M
	fT = m.ExcPending
	if fT != 0 {
		goto a
	}
	goto p
	goto p
}
func Fn1056(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, Z, aa, ab, bG, bH, ac, bI, ad, bJ, bK, ae, af, bL, bM, bN int64
	var bO, bP, bQ, bR, bS, ag, ah, ai, bT, bU, aj, j, ak, al, bV, am int64
	var bW, bX, an, bY, bZ, b0, b1, b2, b3, b4, ao, b5, ap, k, aq, ar int64
	var b6, b7, b8, b9, ca, as, l, at, au, cb, cc, cd, ce, cf, av, n int64
	var aw, ax, cg, ch, ci, cj, ck, ay, o, az, aA, cl, cm, cn, co, cp int64
	var aB, p, aC, aD, cq, cr, cs, ct, cu, aE, q, aF, aG, cv, cw, cx int64
	var cy, cz, aH, r, aI, aJ, cA, cB, cC, cD, cE, N, cF, aK, x, cG int64
	var cH, cI, aL, s, cJ, cK, cL, f, cM, cN, O, cO, cP, P, cQ, cR int64
	var cS, cT, cU, cV, cW, cX, aM, cY, aN, cZ, c0, aO, aP, c1, c2, c3 int64
	var c4, c5, c6 int64
	var c7, b, c8, Q, c9, E, da, aQ, db, dc, dd, de, df, R, aR, dg int32
	var e, c, t, S, dh, F, di, aS, dj, dk, dl, dm, aT, dn, do, dp int32
	var dq, dr, ds, dt, aU, du, dv, dw, dx, aV, dy, dz, dA, dB, aW, dC int32
	var dD, dE, dF, aX, dG, dH, dI, dJ, aY, dK, dL, dM, dN, aZ, dO, dP int32
	var dQ, dR, a0, dS, G, u, dT, g, a1, dU, T, a2, a3, U, a4, a5 int32
	var dV, dW, dX, h, dY, dZ, a6, d0, d1, a7, d2, d3, a8, d4, d5, a9 int32
	var d6, d7, d8, V, ba, d9 int32
	var bb, bc, ea, eb, ec, ed, ee, ef, bd, v, eg, H, I, be, J, bf float64
	var bg, bh, W, bi, bj, eh, y, z, A, B, C, bk, bl, D, bm, ei float64
	var X, bn, bo, i, bp, bq, br, K, L, ej, ek, bs, bt, bu, el, em float64
	var bv, bw, bx, by, Y, bz, w, bA, en, bB, eo, bC, bD, bE, bF, ep float64
	var eq float64
	_ = dU
	d = 0
	c7 = m.G0
	b = c7 - 784
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = d
	c8 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if c8 != 0 {
		goto u
	}
	Q = b + 768
	c9 = m.G0
	E = c9 - 16
	m.G0 = E
	da = *(*int32)(unsafe.Add(a, _consts[70]))
	aQ = Fn1044(m, da, 1, E+8)
	a = m.M
	if aQ == 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, _consts[71])) = aQ
w:
	m.G0 = E + 16
	bH = *(*int64)(unsafe.Add(a, uint32(b)+768))
	db = *(*int32)(unsafe.Add(a, uint32(b)+776))
	dc = base.I32_div_s(db, int32(1000000))
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = base.F64_add(base.F64_mul(base.F64_convert_i64_s(bH), float64(1000)), base.F64_convert_i32_s(dc))
	ac = 1
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ac
	bI = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bI
	Fn1057(m, b+688, b+80)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	ad = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if 1 < uint64(ad+-1) {
		goto x
	}
	bb = *(*float64)(unsafe.Add(a, uint32(l1)))
	bc = float64(0)
	if base.F64_gt(bb, bc)|base.F64_lt(bb, bc) == 1 {
		goto p
	}
b:
	bR = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bS
y:
	m.G0 = b + 784
	return
u:
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	ec = *(*float64)(unsafe.Add(a, uint32(l3)))
	c = e + base.I32_trunc_sat_f64_u(ec)
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	switch t {
	case 0:
		goto z
	case 1:
		goto A
	default:
	}
	ds = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ds != 0 {
		goto B
	}
	ap = 0
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = ap
e:
	ar = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = ar
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = b6
	if base.I32_wrap_i64(ar) != 1 {
		goto C
	}
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = b8
D:
	v = *(*float64)(unsafe.Add(a, uint32(b)+768))
	dv = *(*int32)(unsafe.Add(a, uint32(c)))
	if uint32(dv) < 2 {
		goto E
	}
	dw = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 1 < uint32(dw) {
		goto F
	}
E:
	as = 0
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = as
f:
	au = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = au
	cb = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = cb
	if base.I32_wrap_i64(au) != 1 {
		goto G
	}
	cc = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = cd
H:
	eg = *(*float64)(unsafe.Add(a, uint32(b)+768))
	H = float64(0)
	if t < 3 {
		y = float64(1)
		z = H
		A = H
		B = H
		C = H
		goto g
	}
	dz = *(*int32)(unsafe.Add(a, uint32(c)))
	if uint32(dz) < 3 {
		goto I
	}
	dA = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 2 < uint32(dA) {
		goto J
	}
I:
	av = 0
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = av
h:
	ax = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = ax
	cg = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = cg
	if base.I32_wrap_i64(ax) != 1 {
		goto K
	}
	ch = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = ci
L:
	I = *(*float64)(unsafe.Add(a, uint32(b)+768))
	if t != 3 {
		goto M
	}
	be = float64(0)
	bf = be
	bg = be
N:
	bh = float64(0)
	y = I
	z = bf
	A = bg
	B = bh
	C = bh
g:
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = v
	N = 1
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = N
	cF = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cF
	G = b + 768
	u = b + 368
	dT = m.G0
	g = dT - 32
	m.G0 = g
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = 2
	aK = int64(*(*uint32)(unsafe.Add(a, uint32(u)+8)))
	if aK == N {
		goto O
	}
	bk = float64(0)
P:
	*(*float64)(unsafe.Add(a, uint32(G))) = bk
	if aK != 1 {
		goto Q
	}
	bl = *(*float64)(unsafe.Add(a, uint32(u)))
	x = *(*int64)(unsafe.Add(a, uint32(u)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = x
	cG = *(*int64)(unsafe.Add(a, uint32(u)))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(u)))
	*(*int64)(unsafe.Add(a, uint32(g))) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(u)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = cI
	a1 = Fn2607(m, g+16, g)
	a = m.M
	if a1 != 2 {
		h = a1
		goto c
	}
	dU = base.B2i32(base.I32_wrap_i64(x) == 2)
	if base.I32_wrap_i64(x) == 2 {
		goto R
	}
	D = bl
S:
	if base.I32_wrap_i64(x) == 2 {
		goto T
	}
	aL = x
U:
	T = base.I32_wrap_i64(aL)
	a2 = T & -129
	if a2 != 67 {
		goto q
	}
	if T != 1 {
		goto q
	}
	if base.F64_eq(D, float64(0)) != 0 {
		goto V
	}
	h = 0
c:
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = 2
	if h != 0 {
		goto W
	}
	bm = float64(1)
X:
	*(*float64)(unsafe.Add(a, uint32(G))) = bm
Q:
	m.G0 = g + 32
	ei = *(*float64)(unsafe.Add(a, uint32(b)+768))
	if base.F64_ne(ei, float64(0)) != 0 {
		br = math.Float64frombits(uint64(0x7ff8000000000000))
		goto Y
	}
	X = float64(0)
	if base.F64_gt(v, X)|base.F64_lt(v, X) != 1 {
		i = X
		goto n
	}
	if base.F64_ne(base.F64_abs(v), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto Z
	}
	i = v
n:
	if base.F64_le(i, float64(99)) != 0 {
		goto aa
	}
	bp = i
ab:
	if base.F64_ge(i, float64(0)) != 0 {
		goto ac
	}
	bq = i
ad:
	br = bq
Y:
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = br
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = eg
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = y
	s = 1
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = s
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cL
	Fn1060(m, b+768, b+352, b+336, b+320)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = A
	*(*float64)(unsafe.Add(a, uint32(b)+624)) = B
	f = 1
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+592)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = f
	cM = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cN
	K = *(*float64)(unsafe.Add(a, uint32(b)+768))
	O = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = f
	cO = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cO
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = f
	cP = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cP
	Fn1628(m, b+768, b+304, b+288, b+272, b+256)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	P = *(*int64)(unsafe.Add(a, uint32(b)+776))
	L = *(*float64)(unsafe.Add(a, uint32(b)+768))
	a6 = 1
	if base.I32_wrap_i64(O) != a6 {
		a7 = a6
		goto ae
	}
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = O
	if O != 1 {
		goto af
	}
	bs = K
	bt = K
ag:
	bu = base.F64_sub(bt, bs)
	a7 = base.F64_ne(bu, bu)
ae:
	if base.I32_wrap_i64(P) != 1 {
		a8 = 1
		goto ah
	}
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = P
	if P != 1 {
		goto ai
	}
	bv = L
	bw = L
aj:
	bx = base.F64_sub(bw, bv)
	a8 = base.F64_ne(bx, bx)
ah:
	by = math.Float64frombits(uint64(0x7ff8000000000000))
	if a8|a7 != 0 {
		w = by
		goto r
	}
	Y = base.F64_add(base.F64_mul(K, float64(8.64e+07)), L)
	bz = base.F64_sub(Y, Y)
	if base.F64_ne(bz, bz) != 0 {
		w = math.Float64frombits(uint64(0x7ff8000000000000))
		goto r
	}
	w = Y
r:
	bA = base.F64_sub(w, w)
	if base.F64_ne(bA, bA) != 0 {
		bB = by
		goto ak
	}
	en = Fn2496(m, w, 0)
	a = m.M
	bB = base.F64_sub(w, en)
ak:
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = bB
	aM = 1
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aM
	cY = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cY
	Fn1040(m, b+768, b+176)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
al:
	eo = *(*float64)(unsafe.Add(a, uint32(b)+768))
	bC = eo
am:
	d5 = int32(*(*uint8)(unsafe.Add(a, _consts[72])))
	a9 = Fn2481(m, d5, 10)
	a = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(e+a9))) = bC
	bD = base.F64_convert_i32_u(a9)
	aN = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if 1 < uint64(aN+-1) {
		goto an
	}
	bE = *(*float64)(unsafe.Add(a, uint32(l1)))
	bF = float64(0)
	if base.F64_gt(bE, bF)|base.F64_lt(bE, bF) == 1 {
		goto o
	}
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 10
	*(*float64)(unsafe.Add(a, uint32(l0))) = bD
	goto y
v:
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = 0
	Z = *(*int64)(unsafe.Add(a, uint32(E)+8))
	aa = 1000000000
	ab = base.I64_div_u_s(Z, aa)
	*(*int64)(unsafe.Add(a, uint32(Q))) = ab
	bG = Z - ab*aa
	*(*uint32)(unsafe.Add(a, uint32(Q)+8)) = uint32(bG)
	goto w
a:
	return
p:
	ea = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(ea) == 57568 {
		goto b
	}
	ae = 4644477853214179328
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = ae
	af = 195
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = af
	bL = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = af
	Fn1139(m, b+768, b+48, b+32, 132808088)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+776))
	if R&-129 == 67 {
		goto b
	}
	if R < 6 {
		goto b
	}
	eb = *(*float64)(unsafe.Add(a, uint32(b)+768))
	aR = 0
	if base.B2i32(R != 7)|base.B2i32(base.I32_trunc_sat_f64_u(eb) != aR) == aR {
		goto b
	}
	bN = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b))) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bQ
	Fn1148(m, b+736, b+16, b)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	goto b
x:
	if ad == 0 {
		goto b
	}
	bJ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bK
	de = Fn2487(m, b+64)
	a = m.M
	if de == 0 {
		goto b
	}
	goto p
A:
	dl = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if dl != 0 {
		goto ao
	}
	aj = 0
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = aj
i:
	al = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = al
	bV = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bV
	if base.I32_wrap_i64(al) != 10 {
		goto ap
	}
	ed = *(*float64)(unsafe.Add(a, uint32(b)+704))
	ee = *(*float64)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(ed))))
	bd = ee
aq:
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = bd
	ao = 1
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ao
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = b5
	Fn1040(m, b+768, b+496)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	goto al
z:
	S = b + 768
	dh = m.G0
	F = dh - 16
	m.G0 = F
	di = *(*int32)(unsafe.Add(a, _consts[70]))
	aS = Fn1044(m, di, 1, F+8)
	a = m.M
	if aS == 0 {
		goto ar
	}
	*(*int32)(unsafe.Add(a, _consts[71])) = aS
as:
	m.G0 = F + 16
	bU = *(*int64)(unsafe.Add(a, uint32(b)+768))
	dj = *(*int32)(unsafe.Add(a, uint32(b)+776))
	dk = base.I32_div_s(dj, int32(1000000))
	bC = base.F64_add(base.F64_mul(base.F64_convert_i64_s(bU), float64(1000)), base.F64_convert_i32_s(dk))
	goto am
ar:
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = 0
	ag = *(*int64)(unsafe.Add(a, uint32(F)+8))
	ah = 1000000000
	ai = base.I64_div_u_s(ag, ah)
	*(*int64)(unsafe.Add(a, uint32(S))) = ai
	bT = ag - ai*ah
	*(*uint32)(unsafe.Add(a, uint32(S)+8)) = uint32(bT)
	goto as
ao:
	dm = *(*int32)(unsafe.Add(a, uint32(c)+4))
	j = *(*int64)(unsafe.Add(a, uint32(e+dm)))
	if j == 0 {
		ak = 0
		*(*int64)(unsafe.Add(a, uint32(b)+776)) = ak
		*(*int64)(unsafe.Add(a, uint32(b)+768)) = ak
		goto i
	}
	if !(18444492273895866367 < uint64(j)) {
		*(*int64)(unsafe.Add(a, uint32(b)+776)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+768)) = j
		goto i
	}
	if j&4398046511104 != 0 {
		aT = b + 768
		*(*int64)(unsafe.Add(a, uint32(aT)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aT))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(j)), float64(2.251799813685248e+15))
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = int64(uint64(j)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	goto i
ap:
	am = 195
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = am
	bW = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bX
	an = 4674111890605998080
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = am
	Fn1127(m, b+672, b+560, b+544)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	bY = *(*int64)(unsafe.Add(a, uint32(b)+680))
	if bY&4294967167 != 67 {
		goto at
	}
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = b0
	Fn1058(m, b+768, b+512)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
s:
	ef = *(*float64)(unsafe.Add(a, uint32(b)+768))
	bd = ef
	goto aq
at:
	dp = *(*int32)(unsafe.Add(a, uint32(b)+680))
	if dp == 1 {
		b1 = *(*int64)(unsafe.Add(a, uint32(b)+680))
		*(*int64)(unsafe.Add(a, uint32(b)+776)) = b1
		b2 = *(*int64)(unsafe.Add(a, uint32(b)+672))
		*(*int64)(unsafe.Add(a, uint32(b)+768)) = b2
		goto s
	}
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = b4
	Fn989(m, b+768, b+528)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	goto s
B:
	dt = *(*int32)(unsafe.Add(a, uint32(c)+4))
	k = *(*int64)(unsafe.Add(a, uint32(e+dt)))
	if k == 0 {
		aq = 0
		*(*int64)(unsafe.Add(a, uint32(b)+776)) = aq
		*(*int64)(unsafe.Add(a, uint32(b)+768)) = aq
		goto e
	}
	if !(18444492273895866367 < uint64(k)) {
		*(*int64)(unsafe.Add(a, uint32(b)+776)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+768)) = k
		goto e
	}
	if k&4398046511104 != 0 {
		aU = b + 768
		*(*int64)(unsafe.Add(a, uint32(aU)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aU))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = int64(uint64(k)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	goto e
C:
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = ca
	Fn989(m, b+768, b+480)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	goto D
F:
	dx = *(*int32)(unsafe.Add(a, uint32(c)+4))
	l = *(*int64)(unsafe.Add(a, uint32(e+dx)+8))
	if l == 0 {
		at = 0
		*(*int64)(unsafe.Add(a, uint32(b)+776)) = at
		*(*int64)(unsafe.Add(a, uint32(b)+768)) = at
		goto f
	}
	if !(18444492273895866367 < uint64(l)) {
		*(*int64)(unsafe.Add(a, uint32(b)+776)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+768)) = l
		goto f
	}
	if l&4398046511104 != 0 {
		aV = b + 768
		*(*int64)(unsafe.Add(a, uint32(aV)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aV))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(l)), float64(2.251799813685248e+15))
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = int64(uint64(l)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = base.F64_convert_i32_u(base.I32_wrap_i64(l))
	goto f
G:
	ce = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = cf
	Fn989(m, b+768, b+464)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	goto H
J:
	dB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	n = *(*int64)(unsafe.Add(a, uint32(e+dB)+16))
	if n == 0 {
		aw = 0
		*(*int64)(unsafe.Add(a, uint32(b)+776)) = aw
		*(*int64)(unsafe.Add(a, uint32(b)+768)) = aw
		goto h
	}
	if !(18444492273895866367 < uint64(n)) {
		*(*int64)(unsafe.Add(a, uint32(b)+776)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+768)) = n
		goto h
	}
	if n&4398046511104 != 0 {
		aW = b + 768
		*(*int64)(unsafe.Add(a, uint32(aW)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aW))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(n)), float64(2.251799813685248e+15))
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = int64(uint64(n)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = base.F64_convert_i32_u(base.I32_wrap_i64(n))
	goto h
K:
	cj = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ck
	Fn989(m, b+768, b+448)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	goto L
au:
	dH = *(*int32)(unsafe.Add(a, uint32(c)))
	if uint32(dH) < 5 {
		goto av
	}
	dI = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 4 < uint32(dI) {
		goto aw
	}
av:
	aB = 0
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = aB
j:
	aD = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = aD
	cq = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = cq
	if base.I32_wrap_i64(aD) != 1 {
		goto ax
	}
	cr = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = cs
ay:
	W = *(*float64)(unsafe.Add(a, uint32(b)+768))
	if t != 5 {
		goto az
	}
	bi = float64(0)
	y = I
	z = bi
	A = J
	B = W
	C = bi
	goto g
M:
	dD = *(*int32)(unsafe.Add(a, uint32(c)))
	if uint32(dD) < 4 {
		goto aA
	}
	dE = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 3 < uint32(dE) {
		goto aB
	}
aA:
	ay = 0
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = ay
k:
	aA = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = aA
	cl = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = cl
	if base.I32_wrap_i64(aA) != 1 {
		goto aC
	}
	cm = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = cn
aD:
	J = *(*float64)(unsafe.Add(a, uint32(b)+768))
	if 5 <= uint32(t) {
		goto au
	}
	bf = float64(0)
	bg = J
	goto N
aB:
	dF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	o = *(*int64)(unsafe.Add(a, uint32(e+dF)+24))
	if o == 0 {
		az = 0
		*(*int64)(unsafe.Add(a, uint32(b)+776)) = az
		*(*int64)(unsafe.Add(a, uint32(b)+768)) = az
		goto k
	}
	if !(18444492273895866367 < uint64(o)) {
		*(*int64)(unsafe.Add(a, uint32(b)+776)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+768)) = o
		goto k
	}
	if o&4398046511104 != 0 {
		aX = b + 768
		*(*int64)(unsafe.Add(a, uint32(aX)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aX))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(o)), float64(2.251799813685248e+15))
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = int64(uint64(o)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = base.F64_convert_i32_u(base.I32_wrap_i64(o))
	goto k
aC:
	co = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cp
	Fn989(m, b+768, b+432)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	goto aD
aw:
	dJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	p = *(*int64)(unsafe.Add(a, uint32(e+dJ)+32))
	if p == 0 {
		aC = 0
		*(*int64)(unsafe.Add(a, uint32(b)+776)) = aC
		*(*int64)(unsafe.Add(a, uint32(b)+768)) = aC
		goto j
	}
	if !(18444492273895866367 < uint64(p)) {
		*(*int64)(unsafe.Add(a, uint32(b)+776)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+768)) = p
		goto j
	}
	if p&4398046511104 != 0 {
		aY = b + 768
		*(*int64)(unsafe.Add(a, uint32(aY)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aY))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(p)), float64(2.251799813685248e+15))
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = int64(uint64(p)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = base.F64_convert_i32_u(base.I32_wrap_i64(p))
	goto j
ax:
	ct = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cu
	Fn989(m, b+768, b+416)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	goto ay
az:
	dL = *(*int32)(unsafe.Add(a, uint32(c)))
	if uint32(dL) < 6 {
		goto aE
	}
	dM = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 5 < uint32(dM) {
		goto aF
	}
aE:
	aE = 0
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = aE
l:
	aG = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = aG
	cv = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = cv
	if base.I32_wrap_i64(aG) != 1 {
		goto aG
	}
	cw = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = cx
aH:
	bj = *(*float64)(unsafe.Add(a, uint32(b)+768))
	if 7 <= uint32(t) {
		goto aI
	}
	y = I
	z = bj
	A = J
	B = W
	C = float64(0)
	goto g
aF:
	dN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	q = *(*int64)(unsafe.Add(a, uint32(e+dN)+40))
	if q == 0 {
		aF = 0
		*(*int64)(unsafe.Add(a, uint32(b)+776)) = aF
		*(*int64)(unsafe.Add(a, uint32(b)+768)) = aF
		goto l
	}
	if !(18444492273895866367 < uint64(q)) {
		*(*int64)(unsafe.Add(a, uint32(b)+776)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+768)) = q
		goto l
	}
	if q&4398046511104 != 0 {
		aZ = b + 768
		*(*int64)(unsafe.Add(a, uint32(aZ)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aZ))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(q)), float64(2.251799813685248e+15))
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = int64(uint64(q)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = base.F64_convert_i32_u(base.I32_wrap_i64(q))
	goto l
aG:
	cy = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cz
	Fn989(m, b+768, b+400)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	goto aH
aI:
	dP = *(*int32)(unsafe.Add(a, uint32(c)))
	if uint32(dP) < 7 {
		goto aJ
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 6 < uint32(dQ) {
		goto aK
	}
aJ:
	aH = 0
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = aH
m:
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = aJ
	cA = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = cA
	if base.I32_wrap_i64(aJ) != 1 {
		goto aL
	}
	cB = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = cC
aM:
	eh = *(*float64)(unsafe.Add(a, uint32(b)+768))
	y = I
	z = bj
	A = J
	B = W
	C = eh
	goto g
aK:
	dR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	r = *(*int64)(unsafe.Add(a, uint32(e+dR)+48))
	if r == 0 {
		aI = 0
		*(*int64)(unsafe.Add(a, uint32(b)+776)) = aI
		*(*int64)(unsafe.Add(a, uint32(b)+768)) = aI
		goto m
	}
	if !(18444492273895866367 < uint64(r)) {
		*(*int64)(unsafe.Add(a, uint32(b)+776)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+768)) = r
		goto m
	}
	if r&4398046511104 != 0 {
		a0 = b + 768
		*(*int64)(unsafe.Add(a, uint32(a0)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(a0))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(r)), float64(2.251799813685248e+15))
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = int64(uint64(r)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = base.F64_convert_i32_u(base.I32_wrap_i64(r))
	goto m
aL:
	cD = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cE
	Fn989(m, b+768, b+384)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	goto aM
O:
	bk = float64(1)
	goto P
R:
	D = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(bl))
	goto S
t:
	dV = 0
	dW = *(*int32)(unsafe.Add(a, _consts[0]))
	dX = *(*int32)(unsafe.Add(a, uint32(dW+a5)))
	h = base.B2i32(dX == dV)
	goto c
q:
	U = 0
	if T != 1 {
		h = U
		goto c
	}
	if a2 != 67 {
		h = U
		goto c
	}
	if base.F64_ne(D, float64(0)) != 0 {
		h = U
		goto c
	}
	a4 = base.I32_trunc_sat_f64_u(D)
	if a4 != 0 {
		a5 = a4
		goto t
	}
	h = 1
	goto c
T:
	aL = 1
	goto U
V:
	a3 = base.I32_trunc_sat_f64_u(D)
	if a3 != 0 {
		a5 = a3
		goto t
	}
	h = 1
	goto c
W:
	bm = float64(0)
	goto X
Z:
	bn = float64(0)
	bo = base.F64_trunc(v)
	if base.F64_eq(bo, bn) != 0 {
		i = bn
		goto n
	}
	i = bo
	goto n
aa:
	bp = base.F64_add(i, float64(1900))
	goto ab
ac:
	bq = bp
	goto ad
af:
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cR
	Fn1001(m, b+768, b+240)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	cS = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cT
	ej = *(*float64)(unsafe.Add(a, uint32(b)+768))
	Fn1001(m, b+752, b+224)
	a = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	ek = *(*float64)(unsafe.Add(a, uint32(b)+752))
	bs = ek
	bt = ej
	goto ag
ai:
	cU = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cV
	Fn1001(m, b+768, b+208)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	cW = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cX
	el = *(*float64)(unsafe.Add(a, uint32(b)+768))
	Fn1001(m, b+752, b+192)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	em = *(*float64)(unsafe.Add(a, uint32(b)+752))
	bv = em
	bw = el
	goto aj
o:
	ep = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(ep) == 57568 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = 10
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = bD
	aO = 4644477853214179328
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = aO
	aP = 195
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = aP
	c1 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = c2
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aP
	Fn1139(m, b+768, b+144, b+128, 132808088)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+776))
	if V&-129 == 67 {
		goto d
	}
	if V < 6 {
		goto d
	}
	eq = *(*float64)(unsafe.Add(a, uint32(b)+768))
	ba = 0
	if base.B2i32(V != 7)|base.B2i32(base.I32_trunc_sat_f64_u(eq) != ba) == ba {
		goto d
	}
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c6
	Fn1148(m, b+736, b+112, b+96)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	goto d
an:
	if aN == 0 {
		goto d
	}
	cZ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = c0
	d7 = Fn2487(m, b+160)
	a = m.M
	if d7 == 0 {
		goto d
	}
	goto o
	goto o
}
func Fn1146(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var at, cO, b, a7, a8, au, W, cP, cQ, cR, cS, o, cT, a9, X, ba int32
	var bb, bc, av, Y, cU, cV, cW, cX, e, cY, bd, Z, be, f, aw, ax int32
	var cZ, bf, aa, bg, bh, k, r, c0, c1, c2, bi, bj, ab, bk, c3, c4 int32
	var J, bl, ay, x, c5, bm, ac, c6, ad, ae, bn, bo, bp, K, az, bq int32
	var br, aA, aB, bs, bt, aC, y, bu, bv, af, bw, c7, c8, aD, bx, p int32
	var c9, by, z, bz, bA, ag, bB, da, db, aE, bC, d, dc, dd, de, bD int32
	var aF, L, aG, df, dg, dh, bE, di, dj, bF, c, l, dk, dl, dm, s int32
	var aH, bG, aI, bH, A, aJ, dn, do, dp, bI, dq, bJ, bK, bL, bM, aK int32
	var ah, g, B, N, dr, bN, ds, dt, bO, bP, bQ, du, dv, bR, dw, bS int32
	var dx, O, dy, bT, bU, ai, bV, dz, dA, q, P, bW, dB, Q, aL, bX int32
	var C, aM, aj, dC, dD, dE, bY, dF, bZ, ak, b0, dG, dH, aN, b1, al int32
	var b2, n, aO, am, R, dI, b3, dJ, dK, b4, b5, b6, dL, dM, b7, dN int32
	var b8, dO, dP, dQ, b9, ca, an, cb, dR, dS, S, cc, T, h, aP, cd int32
	var aQ, aR, ce, cf, cg, dT, dU, dV, aS, dW, ch, ci, cj, ck, cl, ao int32
	var cm, dX, dY, D, cn, E, co, F, ap, aT, aU, aV, cp, cq, dZ, d0 int32
	var aW int32
	var i, d1, cr, d2, cs, d3, d4, d5, d6, d7, ct, d8, cu, d9, ea, eb int64
	var ec, ed, cv, ee, cw, ef, eg, eh, ei, ej, ek, el, em, en, t, cx int64
	var cy, cz, aq, eo, ep, cA, u, cB, eq, er, cC, es, et, eu, ev, ew int64
	var cD, ex, ey, cE, ez, cF, eA, eB, eC, eD, eE, eF, eG, v, cG, cH int64
	var cI, ar, eH, eI, eJ, eK, eL, eM, eN, eO, cJ, eP, eQ, eR, eS, eT int64
	var eU, eV, eW, eX, eY, eZ, e0, cK, cL, e1, e2, e3, e4, e5, e6, e7 int64
	var e8, e9, fa int64
	var cM, fb, aX, aY, as, fc, G, j, U, aZ, fd, V, a0, fe, ff, a1 float64
	var fg, w, H, a2, cN, a3, I, a4, fh, a5, a6 float64
	at = 0
	i = 0
	cO = m.G0
	b = cO - 912
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = i
	a7 = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	a8 = int32(*(*uint16)(unsafe.Add(a, uint32(a7<<1)+uint32(_consts[2]))))
	au = a7 * 12
	W = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[3])))
	cP = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[4])))
	if uint32(cP) <= uint32(W) {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[3]))) = W + a8
	cQ = *(*int32)(unsafe.Add(a, _consts[5]))
	cR = 72
	*(*uint8)(unsafe.Add(a, uint32(cQ+int32(uint32(W)>>4)))) = uint8(cR)
	o = W
G:
	cT = 0
	a9 = *(*int32)(unsafe.Add(a, _consts[0]))
	X = a9 + o
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = cT
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = 4
	ba = o + 16
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = ba
	*(*int32)(unsafe.Add(a, uint32(X))) = at
	base.MemoryFill(m, a9+ba, int32(0), int32(32))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = 72
	cM = base.F64_convert_i32_u(o)
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = cM
	bb = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	bc = int32(*(*uint16)(unsafe.Add(a, uint32(bb<<1)+uint32(_consts[2]))))
	av = bb * 12
	Y = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[3])))
	cU = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[4])))
	if uint32(cU) <= uint32(Y) {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[3]))) = Y + bc
	cV = *(*int32)(unsafe.Add(a, _consts[5]))
	cW = 72
	*(*uint8)(unsafe.Add(a, uint32(cV+int32(uint32(Y)>>4)))) = uint8(cW)
	e = Y
I:
	cY = 0
	bd = *(*int32)(unsafe.Add(a, _consts[0]))
	Z = bd + e
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = cY
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = 4
	be = e + 16
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = be
	*(*int32)(unsafe.Add(a, uint32(Z))) = 0
	base.MemoryFill(m, bd+be, int32(0), int32(32))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = base.F64_convert_i32_u(e)
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aw = l2 & 1
	ax = aw & int32(uint32(l2^-1)>>3)
	if ax == 0 {
		x = at
		goto q
	}
	if f != 72 {
		x = at
		goto q
	}
	cZ = 0
	bf = *(*int32)(unsafe.Add(a, _consts[0]))
	fb = *(*float64)(unsafe.Add(a, uint32(l1)))
	aa = bf + base.I32_trunc_sat_f64_u(fb)
	bg = *(*int32)(unsafe.Add(a, uint32(aa)))
	if bg < 1 {
		p = cZ
		goto b
	}
	bh = 0
	k = bh
	r = bh
J:
	c0 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if uint32(c0) <= uint32(r) {
		J = k
		goto h
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	if uint32(c1) <= uint32(r) {
		J = k
		goto h
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	d1 = *(*int64)(unsafe.Add(a, uint32(bf+c2+r<<3)))
	if d1 == 0 {
		J = k
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = 1
	aX = base.F64_convert_i32_s(k)
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = aX
	bi = k + 1
	if -1 < k {
		ab = k
		goto K
	}
	if base.F64_gt(aX, float64(0)) != 0 {
		goto L
	}
	bj = 0
M:
	ab = bj
K:
	if bi < k {
		goto N
	}
	bk = bi
O:
	aY = base.F64_convert_i32_s(r)
	if 2147483646 < uint32(ab) {
		goto r
	}
	if base.F64_ne(aX, base.F64_convert_i32_u(ab)) != 0 {
		goto r
	}
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = aY
	cr = 1
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = cr
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = cr
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = d2
	Fn2578(m, e, ab, b+544)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = aY
P:
	J = bk
h:
	bl = r + 1
	if bl < r {
		goto Q
	}
	ay = bl
R:
	if ay < bg {
		k = J
		r = ay
		goto J
	}
	x = J
q:
	if ax == 0 {
		p = x
		goto b
	}
	if uint32(f+-92) < 4294967284 {
		p = x
		goto b
	}
	as = float64(0)
	c5 = 0
	bm = *(*int32)(unsafe.Add(a, _consts[0]))
	fc = *(*float64)(unsafe.Add(a, uint32(l1)))
	ac = bm + base.I32_trunc_sat_f64_u(fc)
	c6 = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(bm+(c6-ad)+-4)))
	if ae < c5 {
		j = as
		goto c
	}
	bn = *(*int32)(unsafe.Add(a, uint32(ac)))
	if -1 < bn {
		aB = bn
		goto s
	}
	if 83 <= uint32(f) {
		goto S
	}
	K = 1
i:
	az = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	if -1 < az {
		goto T
	}
	if ae < ad {
		j = as
		goto c
	}
	G = base.F64_floor(base.F64_div(base.F64_convert_i32_s(ae-ad), base.F64_convert_i32_u(K)))
	if base.F64_gt(G, float64(-2.147483649e+09)) == 0 {
		goto t
	}
	if base.F64_lt(G, float64(2.147483648e+09)) == 0 {
		goto t
	}
	aA = base.I32_trunc_sat_f64_s(G)
U:
	if aA < 0 {
		j = as
		goto c
	}
	aB = aA
s:
	j = base.F64_convert_i32_u(aB)
c:
	if base.F64_gt(j, float64(-2.147483649e+09)) == 0 {
		goto u
	}
	if base.F64_lt(j, float64(2.147483648e+09)) == 0 {
		goto u
	}
	aC = base.I32_trunc_sat_f64_s(j)
V:
	if aC < 1 {
		p = x
		goto b
	}
	y = x
	bu = aC
	U = float64(0)
W:
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = 1
	aZ = base.F64_convert_i32_s(y)
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = aZ
	if -1 < y {
		af = y
		goto X
	}
	if base.F64_gt(aZ, float64(0)) != 0 {
		goto Y
	}
	bv = 0
Z:
	af = bv
X:
	bw = y + 1
	if 2147483646 < uint32(af) {
		goto v
	}
	if base.F64_ne(aZ, base.F64_convert_i32_u(af)) != 0 {
		goto v
	}
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = U
	ct = 1
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = ct
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ct
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = d8
	Fn2578(m, e, af, b+480)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = U
aa:
	if bw < y {
		goto ab
	}
	aD = bw
ac:
	bx = bu + -1
	if bx != 0 {
		y = aD
		bu = bx
		U = base.F64_add(U, float64(1))
		goto W
	}
	p = aD
b:
	if aw == 0 {
		d = p
		goto j
	}
	if base.B2i32(f == 36)|base.B2i32(f&-129 == 67) == 0 {
		d = p
		goto j
	}
	c9 = *(*int32)(unsafe.Add(a, _consts[0]))
	fd = *(*float64)(unsafe.Add(a, uint32(l1)))
	by = *(*int32)(unsafe.Add(a, uint32(c9+base.I32_trunc_sat_f64_u(fd))))
	if by < 1 {
		d = p
		goto j
	}
	z = p
	bz = by
	V = float64(0)
ad:
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = 1
	a0 = base.F64_convert_i32_s(z)
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = a0
	if -1 < z {
		ag = z
		goto ae
	}
	if base.F64_gt(a0, float64(0)) != 0 {
		goto af
	}
	bA = 0
ag:
	ag = bA
ae:
	bB = z + 1
	if 2147483646 < uint32(ag) {
		goto w
	}
	if base.F64_ne(a0, base.F64_convert_i32_u(ag)) != 0 {
		goto w
	}
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = V
	cv = 1
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = cv
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = cv
	ee = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ee
	Fn2578(m, e, ag, b+416)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = V
ah:
	if bB < z {
		goto ai
	}
	aE = bB
aj:
	bC = bz + -1
	if bC != 0 {
		z = aE
		bz = bC
		V = base.F64_add(V, float64(1))
		goto ad
	}
	d = aE
j:
	ek = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = el
	Fn1129(m, b+688, b+400)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	dd = *(*int32)(unsafe.Add(a, uint32(b)+696))
	if dd == 7 {
		goto ak
	}
	if d < 1 {
		E = d
		goto d
	}
	de = 0
	bD = *(*int32)(unsafe.Add(a, _consts[0]))
	aF = bD + e
	L = de
	aG = bD
al:
	em = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = em
	en = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = en
	df = *(*int32)(unsafe.Add(a, uint32(aF)))
	if uint32(df) <= uint32(L) {
		goto k
	}
	dg = *(*int32)(unsafe.Add(a, uint32(aF)+8))
	if uint32(dg) <= uint32(L) {
		goto k
	}
	dh = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	t = *(*int64)(unsafe.Add(a, uint32(aG+dh)))
	if t == 0 {
		goto k
	}
	if 18444492273895866367 < uint64(t) {
		goto am
	}
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = t
l:
	cy = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = cz
	aq = 0
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cz
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = cy
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aq
	Fn1408(m, b+816, b+384, b+368)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	eo = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ep
	fe = *(*float64)(unsafe.Add(a, uint32(b)+864))
	Fn2578(m, base.I32_trunc_sat_f64_u(fe), L, b+352)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	bF = L + 1
	if d != bF {
		L = bF
		aG = aG + 8
		goto al
	}
	E = d
d:
	co = 0
	if co < E {
		goto an
	}
	F = co
ao:
	ap = *(*int32)(unsafe.Add(a, _consts[0]))
	aT = ap + o
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	if uint32(aU) <= uint32(F) {
		aW = ap
		goto x
	}
	aV = *(*int32)(unsafe.Add(a, uint32(aT)+8))
	if uint32(aV) <= uint32(F) {
		aW = ap
		goto x
	}
	if uint32(aU) < uint32(aV) {
		goto ap
	}
	cp = aV
aq:
	cq = (cp - F) << 3
	if cq == 0 {
		goto ar
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	base.MemoryFill(m, ap+dZ+F<<3, int32(0), cq)
ar:
	d0 = *(*int32)(unsafe.Add(a, _consts[0]))
	aW = d0
x:
	*(*int32)(unsafe.Add(a, uint32(aW+o))) = F
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(l0))) = cM
	m.G0 = b + 912
	return
F:
	cS = Fn2503(m, a8, 72)
	a = m.M
	o = cS
	goto G
H:
	cX = Fn2503(m, bc, 72)
	a = m.M
	e = cX
	goto I
L:
	bj = -1
	goto M
N:
	bk = 2147483647
	goto O
r:
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = aY
	cs = 1
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = cs
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = d6
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = cs
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = d7
	Fn1126(m, b+848, b+592, b+576, b+560)
	a = m.M
	c4 = m.ExcPending
	if c4 == 0 {
		goto P
	}
a:
	return
Q:
	ay = 2147483647
	goto R
S:
	if !(85 <= uint32(f)) {
		K = 2
		goto i
	}
	if !(87 <= uint32(f)) {
		K = 4
		goto i
	}
	if f == 90 {
		goto as
	}
	bo = 8
at:
	if f == 89 {
		goto au
	}
	bp = bo
av:
	K = bp
	goto i
as:
	bo = 4
	goto at
au:
	bp = 2
	goto av
t:
	if base.F64_lt(G, float64(0)) != 0 {
		goto aw
	}
	bq = 2147483647
ax:
	if base.F64_ne(G, G) != 0 {
		goto ay
	}
	br = bq
az:
	aA = br
	goto U
T:
	if az*K+ad <= ae {
		aB = az
		goto s
	}
	j = as
	goto c
aw:
	bq = -2147483648
	goto ax
ay:
	br = 0
	goto az
u:
	if base.F64_lt(j, float64(0)) != 0 {
		goto aA
	}
	bs = 2147483647
aB:
	if base.F64_ne(j, j) != 0 {
		goto aC
	}
	bt = bs
aD:
	aC = bt
	goto V
aA:
	bs = -2147483648
	goto aB
aC:
	bt = 0
	goto aD
Y:
	bv = -1
	goto Z
v:
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = U
	cu = 1
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = cu
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ec
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = cu
	ed = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = ed
	Fn1126(m, b+848, b+528, b+512, b+496)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	goto aa
ab:
	aD = 2147483647
	goto ac
af:
	bA = -1
	goto ag
w:
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = V
	cw = 1
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = cw
	ef = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ei
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = cw
	ej = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ej
	Fn1126(m, b+848, b+464, b+448, b+432)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	goto ah
ai:
	aE = 2147483647
	goto aj
ak:
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	ff = *(*float64)(unsafe.Add(a, uint32(b)+688))
	l = c + base.I32_trunc_sat_f64_u(ff)
	dk = int32(*(*uint16)(unsafe.Add(a, uint32(l)+6)))
	if dk != 0 {
		goto aE
	}
	dl = *(*int32)(unsafe.Add(a, uint32(l)))
	s = dl
aF:
	aH = int32(uint32(l2)>>2) & 1
	if ax != 0 {
		goto aG
	}
	Q = d
m:
	if 1 <= Q {
		goto aH
	}
	al = 0
aI:
	if aw == 0 {
		T = al
		goto y
	}
	if s < 1 {
		T = al
		goto y
	}
	b2 = l + 12
	n = al
	aO = c + 8
	am = 0
aJ:
	R = int32(*(*uint16)(unsafe.Add(a, uint32(l)+6)))
	if R != 0 {
		goto aK
	}
	dI = *(*int32)(unsafe.Add(a, uint32(b2)))
	b3 = c + dI + am*20
	b5 = b3 + 18
	b6 = b3
aL:
	cJ = int64(*(*uint8)(unsafe.Add(a, uint32(b5))))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = cJ
	dL = *(*int32)(unsafe.Add(a, uint32(b6)+4))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = base.F64_convert_i32_s(dL)
	if cJ == 5 {
		S = n
		goto n
	}
	if aH == 0 {
		goto aM
	}
	dM = *(*int32)(unsafe.Add(a, _consts[51]))
	if R != 0 {
		goto aN
	}
	b7 = b2
aO:
	dN = *(*int32)(unsafe.Add(a, uint32(b7)))
	if R != 0 {
		goto aP
	}
	b8 = 20
aQ:
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(c+dN+am*b8+16))))
	if dO&4 == 0 {
		S = n
		goto n
	}
aM:
	eP = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = eQ
	dP = Fn1083(m, b+128)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	if dP != -1 {
		S = n
		goto n
	}
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = 1
	a5 = base.F64_convert_i32_s(n)
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = a5
	b9 = n + 1
	if -1 < n {
		an = n
		goto aR
	}
	if base.F64_gt(a5, float64(0)) != 0 {
		goto aS
	}
	ca = 0
aT:
	an = ca
aR:
	if b9 < n {
		goto aU
	}
	cb = b9
aV:
	if 2147483646 < uint32(an) {
		goto z
	}
	if base.F64_ne(a5, base.F64_convert_i32_u(an)) != 0 {
		goto z
	}
	eR = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = eS
	Fn2578(m, o, an, b+64)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	eT = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = eU
aW:
	S = cb
n:
	cc = am + 1
	if s != cc {
		n = S
		aO = aO + 12
		am = cc
		goto aJ
	}
	T = S
y:
	if l2&2 == 0 {
		E = T
		goto d
	}
	if s < 1 {
		E = T
		goto d
	}
	h = T
	aP = 0
	cd = s
	aQ = c
	aR = c + 18
aX:
	ce = int32(*(*uint16)(unsafe.Add(a, uint32(l)+6)))
	if ce != 0 {
		goto aY
	}
	cf = *(*int32)(unsafe.Add(a, uint32(l)+12))
	cg = aR + cf
	cK = int64(*(*uint8)(unsafe.Add(a, uint32(cg))))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = cK
	dT = *(*int32)(unsafe.Add(a, uint32(cg+-14)))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = base.F64_convert_i32_s(dT)
	if cK != 5 {
		D = h
		goto e
	}
	ch = c + cf + aP*20
aZ:
	ci = 16
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(ch+ci))))
	if cj&ci != 0 {
		D = h
		goto e
	}
	if aH == 0 {
		goto a0
	}
	if cj&4 == 0 {
		D = h
		goto e
	}
a0:
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = 1
	a6 = base.F64_convert_i32_s(h)
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = a6
	ck = h + 1
	if -1 < h {
		ao = h
		goto a1
	}
	if base.F64_gt(a6, float64(0)) != 0 {
		goto a2
	}
	cl = 0
a3:
	ao = cl
a1:
	if ck < h {
		goto a4
	}
	cm = ck
a5:
	if 2147483646 < uint32(ao) {
		goto A
	}
	if base.F64_ne(a6, base.F64_convert_i32_u(ao)) != 0 {
		goto A
	}
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b))) = e2
	Fn2578(m, o, ao, b)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = e4
a6:
	D = cm
e:
	cn = cd + -1
	if cn != 0 {
		h = D
		aP = aP + 1
		cd = cn
		aQ = aQ + 12
		aR = aR + 20
		goto aX
	}
	E = D
	goto d
k:
	cx = 0
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = cx
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = cx
	goto l
am:
	if t&4398046511104 != 0 {
		bE = b + 688
		*(*int64)(unsafe.Add(a, uint32(bE)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(bE))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(t)), float64(2.251799813685248e+15))
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = int64(uint64(t)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_u(base.I32_wrap_i64(t))
	goto l
aE:
	dm = int32(*(*uint16)(unsafe.Add(a, uint32(l))))
	s = dm
	goto aF
aG:
	if d != 0 {
		goto a7
	}
	w = float64(0)
a8:
	if base.F64_gt(w, float64(-2.147483649e+09)) == 0 {
		goto B
	}
	if base.F64_lt(w, float64(2.147483648e+09)) == 0 {
		goto B
	}
	bL = base.I32_trunc_sat_f64_s(w)
a9:
	if 1 <= s {
		goto ba
	}
	Q = d
	goto m
a7:
	bG = -1
	aI = d + bG
	a1 = base.F64_convert_i32_s(aI)
	if bG < aI {
		A = aI
		goto bb
	}
	if base.F64_gt(a1, float64(0)) != 0 {
		goto bc
	}
	bH = 0
bd:
	A = bH
bb:
	if 2147483646 < uint32(A) {
		goto C
	}
	if base.F64_ne(a1, base.F64_convert_i32_u(A)) != 0 {
		goto C
	}
	aJ = c + e
	dn = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if uint32(dn) <= uint32(A) {
		goto be
	}
	do = *(*int32)(unsafe.Add(a, uint32(aJ)+8))
	if uint32(A) < uint32(do) {
		goto bf
	}
be:
	cA = 0
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = cA
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = cA
f:
	eq = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = er
bg:
	ev = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = ew
	fg = *(*float64)(unsafe.Add(a, uint32(b)+864))
	w = fg
	goto a8
bc:
	bH = -1
	goto bd
C:
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = a1
	cC = 1
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = cC
	es = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = es
	et = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = et
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cC
	eu = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = eu
	Fn1121(m, b+848, b+336, b+320)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	goto bg
bf:
	dp = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	u = *(*int64)(unsafe.Add(a, uint32(c+dp+A<<3)))
	if u == 0 {
		cB = 0
		*(*int64)(unsafe.Add(a, uint32(b)+696)) = cB
		*(*int64)(unsafe.Add(a, uint32(b)+688)) = cB
		goto f
	}
	if !(18444492273895866367 < uint64(u)) {
		*(*int64)(unsafe.Add(a, uint32(b)+696)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+688)) = u
		goto f
	}
	if u&4398046511104 != 0 {
		bI = b + 688
		*(*int64)(unsafe.Add(a, uint32(bI)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(bI))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(u)), float64(2.251799813685248e+15))
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = int64(uint64(u)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_u(base.I32_wrap_i64(u))
	goto f
B:
	if base.F64_lt(w, float64(0)) != 0 {
		goto bh
	}
	bJ = 2147483647
bi:
	if base.F64_ne(w, w) != 0 {
		goto bj
	}
	bK = bJ
bk:
	bL = bK
	goto a9
bh:
	bJ = -2147483648
	goto bi
bj:
	bK = 0
	goto bk
ba:
	bM = l + 12
	aK = c + 8
	H = float64(1)
	ah = 0
	g = d
	B = bL
bl:
	N = int32(*(*uint16)(unsafe.Add(a, uint32(l)+6)))
	if N != 0 {
		goto bm
	}
	dr = *(*int32)(unsafe.Add(a, uint32(bM)))
	bN = c + dr + ah*20
	bP = bN + 18
	bQ = bN
bn:
	cD = int64(*(*uint8)(unsafe.Add(a, uint32(bP))))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = cD
	du = *(*int32)(unsafe.Add(a, uint32(bQ)+4))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = base.F64_convert_i32_s(du)
	if cD == 5 {
		I = H
		q = g
		P = B
		goto g
	}
	if aH == 0 {
		goto bo
	}
	dv = *(*int32)(unsafe.Add(a, _consts[51]))
	if N != 0 {
		goto bp
	}
	bR = bM
bq:
	dw = *(*int32)(unsafe.Add(a, uint32(bR)))
	if N != 0 {
		goto br
	}
	bS = 20
bs:
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(c+dw+ah*bS+16))))
	if dx&4 == 0 {
		I = H
		q = g
		P = B
		goto g
	}
bo:
	ex = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ey
	O = Fn1083(m, b+304)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	if O == -1 {
		I = H
		q = g
		P = B
		goto g
	}
	if base.B2i32(f == 36)&base.B2i32(O < d) != 0 {
		I = H
		q = g
		P = B
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = 1
	a2 = base.F64_convert_i32_s(g)
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = a2
	bT = g + 1
	if -1 < g {
		ai = g
		goto bt
	}
	if base.F64_gt(a2, float64(0)) != 0 {
		goto bu
	}
	bU = 0
bv:
	ai = bU
bt:
	if bT < g {
		goto bw
	}
	bV = bT
bx:
	if O < B {
		goto by
	}
	cN = H
bz:
	a3 = base.F64_convert_i32_s(O)
	if 2147483646 < uint32(ai) {
		goto D
	}
	if base.F64_ne(a2, base.F64_convert_i32_u(ai)) != 0 {
		goto D
	}
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = a3
	cE = 1
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = cE
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cE
	ez = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ez
	Fn2578(m, e, ai, b+240)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = a3
bA:
	I = cN
	q = bV
	P = O
g:
	bW = ah + 1
	if s != bW {
		aK = aK + 12
		H = I
		ah = bW
		g = q
		B = P
		goto bl
	}
	if base.F64_ne(I, float64(0)) != 0 {
		Q = q
		goto m
	}
	dB = *(*int32)(unsafe.Add(a, uint32(c+e)+4))
	Fn887(m, c+dB, q, 8, 3)
	a = m.M
	Q = q
	goto m
bm:
	ds = *(*int32)(unsafe.Add(a, _consts[51]))
	dt = *(*int32)(unsafe.Add(a, uint32(c+ds+N*24)+8))
	bO = aK + dt
	bP = bO + 9
	bQ = bO
	goto bn
bp:
	bR = c + dv + N*24 + 8
	goto bq
br:
	bS = 12
	goto bs
bu:
	bU = -1
	goto bv
bw:
	bV = 2147483647
	goto bx
by:
	cN = float64(0)
	goto bz
D:
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = a3
	cF = 1
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = cF
	eA = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = eD
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cF
	eE = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = eE
	Fn1126(m, b+848, b+288, b+272, b+256)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	goto bA
aH:
	aL = c + e
	bX = 0
	C = bX
	aM = c
	aj = bX
bB:
	eF = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = eG
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = 1
	a4 = base.F64_convert_i32_s(C)
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = a4
	dC = *(*int32)(unsafe.Add(a, uint32(aL)))
	if uint32(dC) <= uint32(aj) {
		goto o
	}
	dD = *(*int32)(unsafe.Add(a, uint32(aL)+8))
	if uint32(dD) <= uint32(aj) {
		goto o
	}
	dE = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	v = *(*int64)(unsafe.Add(a, uint32(aM+dE)))
	if v == 0 {
		goto o
	}
	if 18444492273895866367 < uint64(v) {
		goto bC
	}
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = v
p:
	cH = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = cI
	ar = 0
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cI
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cH
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ar
	Fn1408(m, b+800, b+224, b+208)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	fh = *(*float64)(unsafe.Add(a, uint32(b)+864))
	if -1 < C {
		ak = C
		goto bD
	}
	if base.F64_gt(a4, float64(0)) != 0 {
		goto bE
	}
	bZ = 0
bF:
	ak = bZ
bD:
	b0 = C + 1
	if 2147483646 < uint32(ak) {
		goto E
	}
	if base.F64_ne(a4, base.F64_convert_i32_u(ak)) != 0 {
		goto E
	}
	eH = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = eI
	Fn2578(m, base.I32_trunc_sat_f64_u(fh), ak, b+144)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
bG:
	if b0 < C {
		goto bH
	}
	aN = b0
bI:
	b1 = aj + 1
	if Q != b1 {
		C = aN
		aM = aM + 8
		aj = b1
		goto bB
	}
	al = aN
	goto aI
o:
	cG = 0
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = cG
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = cG
	goto p
bC:
	if v&4398046511104 != 0 {
		bY = b + 688
		*(*int64)(unsafe.Add(a, uint32(bY)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(bY))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(v)), float64(2.251799813685248e+15))
		goto p
	}
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = int64(uint64(v)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_u(base.I32_wrap_i64(v))
	goto p
bE:
	bZ = -1
	goto bF
E:
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = eO
	Fn1126(m, b+688, b+192, b+176, b+160)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	goto bG
bH:
	aN = 2147483647
	goto bI
aK:
	dJ = *(*int32)(unsafe.Add(a, _consts[51]))
	dK = *(*int32)(unsafe.Add(a, uint32(c+dJ+R*24)+8))
	b4 = aO + dK
	b5 = b4 + 9
	b6 = b4
	goto aL
aN:
	b7 = c + dM + R*24 + 8
	goto aO
aP:
	b8 = 12
	goto aQ
aS:
	ca = -1
	goto aT
aU:
	cb = 2147483647
	goto aV
z:
	eV = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = e0
	Fn1126(m, b+848, b+112, b+96, b+80)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	goto aW
aY:
	dU = *(*int32)(unsafe.Add(a, _consts[51]))
	dV = *(*int32)(unsafe.Add(a, uint32(c+dU+ce*24)+8))
	aS = aQ + dV
	cL = int64(*(*uint8)(unsafe.Add(a, uint32(aS+17))))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = cL
	dW = *(*int32)(unsafe.Add(a, uint32(aS+12)))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = base.F64_convert_i32_s(dW)
	if cL != 5 {
		D = h
		goto e
	}
	ch = aS
	goto aZ
a2:
	cl = -1
	goto a3
a4:
	cm = 2147483647
	goto a5
A:
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = fa
	Fn1126(m, b+848, b+48, b+32, b+16)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	goto a6
an:
	F = E
	goto ao
ap:
	cp = aU
	goto aq
}
func Fn1212(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, ab, az, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, aA, ce int64
	var cf, aB, ac, aC, cg, ch, ci, cj, ck, cl, aD, cm, cn, co, cp, cq int64
	var cr, cs, ct, cu, aE, aF, cv, cw, cx, cy, cz, cA, cB, aG, aH, ad int64
	var cC, cD, cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO, aI, cP, cQ int64
	var aJ, cR, cS, cT, cU, cV, cW, ae, aK, cX, cY, cZ, c0, c1, c2, c3 int64
	var c4, c5, c6, aL, aM, c7, c8, c9, da, db, dc, dd, de, df, dg, dh int64
	var di, dj, dk, dl, dm, aN, dn, do, aO, dp, aP, dq, dr, ds, dt, du int64
	var dv, dw, dx, dy, dz, aQ, w, dA, dB, dC, aR, x, dD, dE, dF, aS int64
	var aT, dG, dH, dI, dJ, dK, dL, aU, y, dM, dN, dO, aV, z, dP, dQ int64
	var dR, aW, aX int64
	var dS, b, af, aY, dT, dU, dV, aZ, dW, dX, dY, dZ, d0, ag, d1, a0 int32
	var d2, a1, a2, ah, A, d3, d4, d5, d6, B, d7, a3, C, a4, d8, d9 int32
	var ea, eb, ec, ed, ee, ef, eg, a5, a6, ai, D, eh, ei, ej, ek, e int32
	var el, a7, E, a8, a9, em, en, h, F, aj, G, ba, eo, H, I, bb int32
	var bc, r, ak, bd, be, al, bf, bg, bh, f, bi, ep, eq, er, J, am int32
	var es, bj, et, eu, ev, ew, bk, K, ex, s, bl, bm, bn, ey, bo, ez int32
	var eA, bp, bq, eB, eC, br, bs, eD, bt, eE, eF, eG, eH, bu, L, eI int32
	var t, bv, bw, bx, eJ, by, eK, eL, bz, bA, eM, eN, bB, bC, eO, eP int32
	var eQ, bD, bE, N, eR, O, eS, eT, bF, an, u, ao, eU, eV, eW int32
	var bG, eX, eY, eZ, ap, bH, aq, bI, ar, bJ, v, bK, bL, e0, P, as float64
	var bM, bN, at, bO, au, av, Q, e1, R, l, d, e2, S, aw, bP, i float64
	var e3, e4, bQ, T, n, e5, e6, U, bR, bS, V, e7, j, e8, e9, fa float64
	var o, ax, bT, bU, W, bV, bW, p, g, bX, X, q, fb, fc, Y, bY float64
	var bZ, Z, fd, k, fe, b0, ff, b1, ay, fg, aa, b2 float64
	c = 0
	dS = m.G0
	b = dS - 1168
	m.G0 = b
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
	ab = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	af = base.I32_wrap_i64(ab)
	if af&-129 == 67 {
		goto f
	}
	if af < 6 {
		goto f
	}
	az = ab & 4294967295
	bG = *(*float64)(unsafe.Add(a, uint32(l1)))
	aY = base.I32_trunc_sat_f64_u(bG)
	if base.B2i32(az == 7)&base.B2i32(aY == 0) != 0 {
		goto f
	}
	b3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if b3&4294967167 != 67 {
		goto G
	}
	b4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = b5
H:
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = cb
	Fn1537(m, b+1072, b+880)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	dV = *(*int32)(unsafe.Add(a, uint32(b)+1080))
	if dV != 6 {
		goto b
	}
	if af != 9 {
		goto b
	}
	eX = *(*float64)(unsafe.Add(a, uint32(b)+1072))
	if base.I32_trunc_sat_f64_u(eX) != 57656 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = ab
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = bG
	if az != 9 {
		goto b
	}
	cc = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = cd
	Fn1507(m, b+1152, b+864)
	a = m.M
	eY = *(*float64)(unsafe.Add(a, uint32(b)+1152))
	aZ = base.I32_trunc_sat_f64_u(eY)
	if aZ == 0 {
		goto I
	}
	dW = *(*int32)(unsafe.Add(a, _consts[0]))
	dX = int32(*(*uint16)(unsafe.Add(a, uint32(dW+aZ))))
	if dX != 0 {
		goto b
	}
I:
	aA = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = aA
	ce = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = cf
	aB = 4674180060326920192
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = aA
	Fn1164(m, b+1136, b+848, b+832)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(b)+1144))
	if dZ != 6 {
		goto b
	}
	eZ = *(*float64)(unsafe.Add(a, uint32(b)+1136))
	if base.I32_trunc_sat_f64_u(eZ) != 62872 {
		goto b
	}
	d0 = *(*int32)(unsafe.Add(a, _consts[0]))
	ag = d0 + aY
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+4)))
	if d1&32 != 0 {
		goto b
	}
	ap = *(*float64)(unsafe.Add(a, uint32(l3)))
	ac = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	aC = ac & 4294967295
	if aC != 0 {
		goto J
	}
	a0 = base.I32_trunc_sat_f64_u(ap)
	if a0 != 0 {
		goto K
	}
	v = float64(4.294967295e+09)
g:
	a1 = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	a2 = int32(*(*uint16)(unsafe.Add(a, uint32(a1<<1)+uint32(_consts[2]))))
	ah = a1 * 12
	A = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[3])))
	d3 = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[4])))
	if uint32(d3) <= uint32(A) {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[3]))) = A + a2
	d4 = *(*int32)(unsafe.Add(a, _consts[5]))
	d5 = 72
	*(*uint8)(unsafe.Add(a, uint32(d4+int32(uint32(A)>>4)))) = uint8(d5)
	B = A
M:
	d7 = 0
	a3 = *(*int32)(unsafe.Add(a, _consts[0]))
	C = a3 + B
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = d7
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = 4
	a4 = B + 16
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = a4
	*(*int32)(unsafe.Add(a, uint32(C))) = 0
	base.MemoryFill(m, a3+a4, int32(0), int32(32))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = base.F64_convert_i32_u(B)
	if base.F64_ne(v, float64(0)) != 0 {
		goto N
	}
	ck = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cl
n:
	m.G0 = b + 1168
	return
c:
	*(*float64)(unsafe.Add(a, uint32(l0))) = P
	goto n
h:
	h = *(*int32)(unsafe.Add(a, uint32(b)+1096))
	F = *(*int32)(unsafe.Add(a, _consts[0]))
	e1 = *(*float64)(unsafe.Add(a, uint32(b)+1088))
	aj = base.I32_trunc_sat_f64_u(e1)
	G = F + aj
	ba = *(*int32)(unsafe.Add(a, uint32(G)))
	if ba != -1 {
		f = ba
		goto o
	}
	R = float64(0)
	eo = *(*int32)(unsafe.Add(a, uint32(G)+4))
	H = *(*int32)(unsafe.Add(a, uint32(G)+8))
	I = *(*int32)(unsafe.Add(a, uint32(F+(eo-H)+-4)))
	if I < 0 {
		d = R
		goto d
	}
	if 83 <= h {
		goto O
	}
	r = 1
i:
	ak = *(*int32)(unsafe.Add(a, uint32(G)+12))
	if -1 < ak {
		goto P
	}
	if I < H {
		d = R
		goto d
	}
	l = base.F64_floor(base.F64_div(base.F64_convert_i32_s(I-H), base.F64_convert_i32_u(r)))
	if base.F64_gt(l, float64(-2.147483649e+09)) == 0 {
		goto p
	}
	if base.F64_lt(l, float64(2.147483648e+09)) == 0 {
		goto p
	}
	al = base.I32_trunc_sat_f64_s(l)
Q:
	if al < 0 {
		d = R
		goto d
	}
	bf = al
R:
	d = base.F64_convert_i32_u(bf)
d:
	if base.F64_gt(d, float64(-2.147483649e+09)) == 0 {
		goto q
	}
	if base.F64_lt(d, float64(2.147483648e+09)) == 0 {
		goto q
	}
	f = base.I32_trunc_sat_f64_s(d)
o:
	if f == 0 {
		goto S
	}
	bi = 0
	if bi < f {
		goto T
	}
	ao = bi
	aa = base.F64_convert_i32_s(f)
r:
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = P
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = base.F64_convert_i32_u(aj)
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = 0
	b2 = base.F64_convert_i32_s(ao)
	if h != 195 {
		goto U
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = b2
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = aa
	aU = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = aU
	y = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = y
	dM = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = dM
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = y
	dN = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = dO
	Fn1562(m, b+1104, b+176, b+160, b+144)
	a = m.M
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
s:
	aW = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aX
	Fn2586(m, b+1152, e, b+128)
	a = m.M
	eW = m.ExcPending
	if eW != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	goto c
t:
	bN = *(*float64)(unsafe.Add(a, uint32(b)+1152))
	if 9218868437227405312 <= base.I64_reinterpret_f64(bN)&9223372036854775807 {
		goto V
	}
	at = base.F64_trunc(bN)
	bO = float64(4.294967296e+09)
	au = base.F64_copysign(base.F64_sub(at, base.F64_mul(base.F64_trunc(base.F64_mul(at, float64(2.3283064365386963e-10))), bO)), at)
	if base.F64_lt(au, float64(0)) != 0 {
		goto W
	}
	av = au
X:
	if base.F64_ne(av, float64(0)) != 0 {
		Q = av
		goto h
	}
V:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	goto c
u:
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = c0
	Fn989(m, b+1152, b+624)
	a = m.M
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	goto t
f:
	Fn2501(m, 42, 37352)
	a = m.M
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
G:
	b6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = b7
	Fn982(m, b+1152, b+896)
	a = m.M
	dT = m.ExcPending
	if dT == 0 {
		goto H
	}
a:
	return
b:
	aE = 195
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = aE
	aF = 4674740811257085952
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = aF
	cv = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = cw
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = aE
	Fn1164(m, b+1040, b+816, b+800)
	a = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	cx = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	if cx&4294967167 != 67 {
		goto Y
	}
	cy = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = cz
Z:
	aG = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = aG
	Fn1093(m, b+1152, b+768, 117)
	a = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	ad = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = ad
	cC = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = cC
	if 1 < uint64(ad+-1) {
		goto aa
	}
	bK = *(*float64)(unsafe.Add(a, uint32(b)+1040))
	bL = float64(0)
	if base.F64_gt(bK, bL)|base.F64_lt(bK, bL) != 1 {
		goto j
	}
v:
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = cM
	Fn1093(m, b+1152, b+720, 121)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	e0 = *(*float64)(unsafe.Add(a, uint32(b)+1152))
	if base.F64_eq(e0, float64(0)) != 0 {
		goto ab
	}
	cN = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = cO
ac:
	cR = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	cU = *(*int64)(unsafe.Add(a, uint32(l1)))
	cV = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = cW
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = cU
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = cT
	Fn1022(m, b+992, b+672, b+656, b+640)
	a = m.M
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	a6 = int32(*(*uint16)(unsafe.Add(a, uint32(a5<<1)+uint32(_consts[2]))))
	ai = a5 * 12
	D = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[3])))
	eh = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[4])))
	if uint32(eh) <= uint32(D) {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[3]))) = D + a6
	ei = *(*int32)(unsafe.Add(a, _consts[5]))
	ej = 72
	*(*uint8)(unsafe.Add(a, uint32(ei+int32(uint32(D)>>4)))) = uint8(ej)
	e = D
ae:
	el = 0
	a7 = *(*int32)(unsafe.Add(a, _consts[0]))
	E = a7 + e
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = el
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = 4
	a8 = e + 16
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = a8
	*(*int32)(unsafe.Add(a, uint32(E))) = 0
	base.MemoryFill(m, a7+a8, int32(0), int32(32))
	P = base.F64_convert_i32_u(e)
	as = *(*float64)(unsafe.Add(a, uint32(l3)))
	ae = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	aK = ae & 4294967295
	if aK != 0 {
		goto af
	}
	bM = float64(4.294967295e+09)
	a9 = base.I32_trunc_sat_f64_u(as)
	if a9 == 0 {
		Q = bM
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = ae
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = as
	if a9 == 0 {
		Q = bM
		goto h
	}
	goto u
w:
	bH = *(*float64)(unsafe.Add(a, uint32(b)+1152))
	if base.I64_reinterpret_f64(bH)&9223372036854775807 <= 9218868437227405311 {
		goto ag
	}
	v = float64(0)
	goto g
x:
	ci = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cj
	Fn989(m, b+1152, b+64)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	goto w
J:
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = ac
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = ap
	if aC != 1 {
		goto x
	}
	cg = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = ch
	goto w
K:
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = ac
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = ap
	if a0 != 0 {
		goto x
	}
	v = float64(4.294967295e+09)
	goto g
ag:
	aq = base.F64_trunc(bH)
	bI = float64(4.294967296e+09)
	ar = base.F64_copysign(base.F64_sub(aq, base.F64_mul(base.F64_trunc(base.F64_mul(aq, float64(2.3283064365386963e-10))), bI)), aq)
	if base.F64_lt(ar, float64(0)) != 0 {
		goto ah
	}
	bJ = ar
ai:
	v = bJ
	goto g
ah:
	bJ = base.F64_add(ar, bI)
	goto ai
L:
	d6 = Fn2503(m, a2, 72)
	a = m.M
	B = d6
	goto M
N:
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = v
	aD = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = aD
	d8 = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	cm = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	cp = *(*int64)(unsafe.Add(a, uint32(l1)))
	cq = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cq
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aD
	cr = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b))) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cs
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cp
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = co
	Fn1031(m, b+1152, b+48, b+32, b+16, b)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = d8
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cu
	goto n
Y:
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = cB
	Fn982(m, b+1152, b+784)
	a = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	goto Z
j:
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = cG
	Fn1093(m, b+1152, b+736, 118)
	a = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	cH = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = cI
	goto v
aa:
	if ad == 0 {
		goto j
	}
	cD = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = cE
	ed = Fn2487(m, b+752)
	a = m.M
	if ed != 0 {
		goto v
	}
	goto j
ab:
	aI = 195
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = aI
	cP = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = cQ
	aJ = 4678036047605530624
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aI
	Fn1167(m, b+1040, b+704, b+688)
	a = m.M
	goto ac
ad:
	ek = Fn2503(m, a6, 72)
	a = m.M
	e = ek
	goto ae
af:
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = ae
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = as
	if aK != 1 {
		goto u
	}
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = cY
	goto t
W:
	av = base.F64_add(au, bO)
	goto X
O:
	if !(85 <= uint32(h)) {
		r = 2
		goto i
	}
	if !(87 <= uint32(h)) {
		r = 4
		goto i
	}
	if h == 90 {
		goto aj
	}
	bb = 8
ak:
	if h == 89 {
		goto al
	}
	bc = bb
am:
	r = bc
	goto i
aj:
	bb = 4
	goto ak
al:
	bc = 2
	goto am
p:
	if base.F64_lt(l, float64(0)) != 0 {
		goto an
	}
	bd = 2147483647
ao:
	if base.F64_ne(l, l) != 0 {
		goto ap
	}
	be = bd
aq:
	al = be
	goto Q
P:
	if ak*r+H <= I {
		bf = ak
		goto R
	}
	d = R
	goto d
an:
	bd = -2147483648
	goto ao
ap:
	be = 0
	goto aq
q:
	if base.F64_lt(d, float64(0)) != 0 {
		goto ar
	}
	bg = 2147483647
as:
	if base.F64_ne(d, d) != 0 {
		goto at
	}
	bh = bg
au:
	f = bh
	goto o
ar:
	bg = -2147483648
	goto as
at:
	bh = 0
	goto au
T:
	S = base.F64_convert_i32_u(f)
	J = 0
av:
	aw = base.F64_convert_i32_s(J)
	bP = *(*float64)(unsafe.Add(a, uint32(b)+1008))
	am = J
aw:
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = 1
	i = base.F64_convert_i32_s(am)
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = i
	es = *(*int32)(unsafe.Add(a, uint32(b)+1000))
	if es != 9 {
		goto y
	}
	e3 = *(*float64)(unsafe.Add(a, uint32(b)+992))
	bj = F + base.I32_trunc_sat_f64_u(e3)
	et = int32(*(*uint8)(unsafe.Add(a, uint32(bj)+20)))
	if et != 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(bj)+8)) = am
ax:
	db = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = de
	Fn1536(m, b+976, b+560, b+544)
	a = m.M
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	ew = *(*int32)(unsafe.Add(a, uint32(b)+984))
	if ew != 7 {
		goto z
	}
	e4 = *(*float64)(unsafe.Add(a, uint32(b)+976))
	if base.I32_trunc_sat_f64_u(e4) != 0 {
		goto z
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = i
	if base.F64_ne(bP, float64(0)) != 0 {
		goto ay
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = 1
	bQ = base.F64_add(i, float64(1))
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = bQ
	j = bQ
az:
	if base.F64_gt(j, float64(-2.147483649e+09)) == 0 {
		goto A
	}
	if base.F64_lt(j, float64(2.147483648e+09)) == 0 {
		goto A
	}
	u = base.I32_trunc_sat_f64_s(j)
k:
	if u < f {
		am = u
		goto aw
	}
	ao = J
	aa = S
	goto r
S:
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c4
	Fn1536(m, b+912, b+112, b+96)
	a = m.M
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	eq = *(*int32)(unsafe.Add(a, uint32(b)+920))
	if eq != 7 {
		goto aA
	}
	e2 = *(*float64)(unsafe.Add(a, uint32(b)+912))
	if base.I32_trunc_sat_f64_u(e2) == 0 {
		goto aB
	}
aA:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	goto c
aB:
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c6
	Fn2586(m, b+1152, e, b+80)
	a = m.M
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	goto c
y:
	aL = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = aL
	aM = 4643774165772402688
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = aM
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = c8
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aL
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = da
	Fn1126(m, b+1136, b+608, b+592, b+576)
	a = m.M
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	goto ax
z:
	eD = *(*int32)(unsafe.Add(a, uint32(b)+1000))
	if eD != 9 {
		goto B
	}
	e8 = *(*float64)(unsafe.Add(a, uint32(b)+992))
	bt = F + base.I32_trunc_sat_f64_u(e8)
	eE = int32(*(*uint8)(unsafe.Add(a, uint32(bt)+20)))
	if eE != 0 {
		goto B
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = 1
	eF = *(*int32)(unsafe.Add(a, uint32(bt)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = base.F64_convert_i32_s(eF)
aC:
	dp = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = dp
	aP = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = aP
	if base.I32_wrap_i64(aP) != 1 {
		goto aD
	}
	e9 = *(*float64)(unsafe.Add(a, uint32(b)+1040))
	o = e9
aE:
	ax = float64(0)
	if base.F64_gt(o, ax)|base.F64_lt(o, ax) != 1 {
		p = ax
		goto e
	}
	if base.F64_eq(base.F64_abs(o), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		W = o
		goto aF
	}
	bT = float64(0)
	bU = base.F64_trunc(o)
	if base.F64_eq(bU, bT) != 0 {
		p = bT
		goto e
	}
	W = bU
aF:
	bV = float64(0)
	if base.F64_le(W, bV) != 0 {
		p = bV
		goto e
	}
	bW = float64(9.007199254740991e+15)
	if base.F64_gt(W, bW) != 0 {
		p = bW
		goto e
	}
	p = W
e:
	if base.F64_gt(p, S) != 0 {
		goto aG
	}
	g = p
aH:
	if base.F64_ne(g, aw) != 0 {
		goto aI
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = i
	if base.F64_ne(bP, float64(0)) != 0 {
		goto aJ
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = 1
	bX = base.F64_add(i, float64(1))
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = bX
	k = bX
aK:
	if base.F64_gt(k, float64(-2.147483649e+09)) == 0 {
		goto C
	}
	if base.F64_lt(k, float64(2.147483648e+09)) == 0 {
		goto C
	}
	u = base.I32_trunc_sat_f64_s(k)
	goto k
ay:
	df = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = dk
	bk = b + 1136
	K = b + 272
	ex = m.G0
	s = ex - 16
	m.G0 = s
	T = *(*float64)(unsafe.Add(a, uint32(b+256)))
	n = base.F64_add(T, float64(1))
	e5 = *(*float64)(unsafe.Add(a, uint32(b+240)))
	if base.F64_eq(e5, float64(0)) != 0 {
		V = n
		goto l
	}
	bl = *(*int32)(unsafe.Add(a, _consts[0]))
	e6 = *(*float64)(unsafe.Add(a, uint32(K)))
	bm = base.I32_trunc_sat_f64_u(e6)
	bn = *(*int32)(unsafe.Add(a, uint32(bl+bm)))
	if bn != -1 {
		bo = bn
		goto aL
	}
	dl = *(*int64)(unsafe.Add(a, uint32(K)+8))
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(K)))
	*(*int64)(unsafe.Add(a, uint32(s))) = dm
	ey = Fn1067(m, s)
	a = m.M
	bo = ey
aL:
	if base.F64_ge(n, base.F64_convert_i32_s(bo)) != 0 {
		V = n
		goto l
	}
	ez = *(*int32)(unsafe.Add(a, uint32(K)+8))
	if ez != 67 {
		V = n
		goto l
	}
	U = base.F64_add(base.F64_add(T, T), base.F64_convert_i32_u(bm))
	if base.F64_gt(U, float64(-2.147483649e+09)) == 0 {
		goto D
	}
	if base.F64_lt(U, float64(2.147483648e+09)) == 0 {
		goto D
	}
	bp = base.I32_trunc_sat_f64_s(U)
aM:
	bq = bl + bp
	eB = int32(*(*uint16)(unsafe.Add(a, uint32(bq)+6)))
	if uint32((eB+8192)&65535) < 64512 {
		goto aN
	}
	bR = base.F64_add(T, float64(2))
aO:
	eC = int32(*(*uint16)(unsafe.Add(a, uint32(bq)+4)))
	if eC&64512 != 55296 {
		goto aP
	}
	bS = bR
aQ:
	V = bS
l:
	*(*int64)(unsafe.Add(a, uint32(bk)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(bk))) = V
	m.G0 = s + 16
	e7 = *(*float64)(unsafe.Add(a, uint32(b)+1136))
	j = e7
	goto az
D:
	eA = Fn2490(m, U)
	a = m.M
	bp = eA
	goto aM
aN:
	bR = n
	goto aO
aP:
	bS = n
	goto aQ
A:
	if base.F64_lt(j, float64(0)) != 0 {
		goto aR
	}
	br = 2147483647
aS:
	if base.F64_ne(j, j) != 0 {
		goto aT
	}
	bs = br
aU:
	u = bs
	goto k
aR:
	br = -2147483648
	goto aS
aT:
	bs = 0
	goto aU
B:
	aN = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = aN
	dn = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = do
	aO = 4643774165772402688
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aN
	Fn1121(m, b+1136, b+528, b+512)
	a = m.M
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	goto aC
aD:
	dq = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = dr
	Fn989(m, b+1152, b+496)
	a = m.M
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
	fa = *(*float64)(unsafe.Add(a, uint32(b)+1152))
	o = fa
	goto aE
aI:
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = P
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = base.F64_convert_i32_u(aj)
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = 0
	if h != 195 {
		goto aV
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = aw
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = i
	aQ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = aQ
	w = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = w
	dA = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = dA
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = w
	dB = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = dC
	Fn1562(m, b+1104, b+432, b+416, b+400)
	a = m.M
	eO = m.ExcPending
	if eO != 0 {
		goto a
	}
aW:
	aS = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aT
	Fn2586(m, b+1152, e, b+384)
	a = m.M
	eQ = m.ExcPending
	if eQ != 0 {
		goto a
	}
	fe = *(*float64)(unsafe.Add(a, uint32(b)+1152))
	if base.F64_ne(Q, base.F64_trunc(fe)) != 0 {
		goto aX
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	goto c
aG:
	g = S
	goto aH
aJ:
	ds = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = dx
	bu = b + 1136
	L = b + 320
	eI = m.G0
	t = eI - 16
	m.G0 = t
	X = *(*float64)(unsafe.Add(a, uint32(b+304)))
	q = base.F64_add(X, float64(1))
	fb = *(*float64)(unsafe.Add(a, uint32(b+288)))
	if base.F64_eq(fb, float64(0)) != 0 {
		Z = q
		goto m
	}
	bv = *(*int32)(unsafe.Add(a, _consts[0]))
	fc = *(*float64)(unsafe.Add(a, uint32(L)))
	bw = base.I32_trunc_sat_f64_u(fc)
	bx = *(*int32)(unsafe.Add(a, uint32(bv+bw)))
	if bx != -1 {
		by = bx
		goto aY
	}
	dy = *(*int64)(unsafe.Add(a, uint32(L)+8))
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(L)))
	*(*int64)(unsafe.Add(a, uint32(t))) = dz
	eJ = Fn1067(m, t)
	a = m.M
	by = eJ
aY:
	if base.F64_ge(q, base.F64_convert_i32_s(by)) != 0 {
		Z = q
		goto m
	}
	eK = *(*int32)(unsafe.Add(a, uint32(L)+8))
	if eK != 67 {
		Z = q
		goto m
	}
	Y = base.F64_add(base.F64_add(X, X), base.F64_convert_i32_u(bw))
	if base.F64_gt(Y, float64(-2.147483649e+09)) == 0 {
		goto E
	}
	if base.F64_lt(Y, float64(2.147483648e+09)) == 0 {
		goto E
	}
	bz = base.I32_trunc_sat_f64_s(Y)
aZ:
	bA = bv + bz
	eM = int32(*(*uint16)(unsafe.Add(a, uint32(bA)+6)))
	if uint32((eM+8192)&65535) < 64512 {
		goto a0
	}
	bY = base.F64_add(X, float64(2))
a1:
	eN = int32(*(*uint16)(unsafe.Add(a, uint32(bA)+4)))
	if eN&64512 != 55296 {
		goto a2
	}
	bZ = bY
a3:
	Z = bZ
m:
	*(*int64)(unsafe.Add(a, uint32(bu)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(bu))) = Z
	m.G0 = t + 16
	fd = *(*float64)(unsafe.Add(a, uint32(b)+1136))
	k = fd
	goto aK
E:
	eL = Fn2490(m, Y)
	a = m.M
	bz = eL
	goto aZ
a0:
	bY = q
	goto a1
a2:
	bZ = q
	goto a3
C:
	if base.F64_lt(k, float64(0)) != 0 {
		goto a4
	}
	bB = 2147483647
a5:
	if base.F64_ne(k, k) != 0 {
		goto a6
	}
	bC = bB
a7:
	u = bC
	goto k
a4:
	bB = -2147483648
	goto a5
a6:
	bC = 0
	goto a7
aV:
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = aw
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = i
	aR = 67
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = aR
	x = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = x
	dD = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = dD
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = x
	dE = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = dF
	Fn1111(m, b+1104, b+480, b+464, b+448)
	a = m.M
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
	goto aW
aX:
	if base.F64_gt(g, float64(-2.147483649e+09)) == 0 {
		goto F
	}
	if base.F64_lt(g, float64(2.147483648e+09)) == 0 {
		goto F
	}
	N = base.I32_trunc_sat_f64_s(g)
a8:
	dG = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = dH
	Fn1122(m, b+1152, b+368)
	a = m.M
	eR = m.ExcPending
	if eR != 0 {
		goto a
	}
	b0 = float64(0)
	ff = *(*float64)(unsafe.Add(a, uint32(b)+1152))
	b1 = base.F64_add(ff, float64(-1))
	if base.F64_lt(b1, b0) != 0 {
		goto a9
	}
	ay = b1
ba:
	if base.F64_ge(ay, float64(1)) == 0 {
		goto bb
	}
	O = 1
bc:
	dI = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = dJ
	Fn1592(m, b+960, b+352, O)
	a = m.M
	eS = m.ExcPending
	if eS != 0 {
		goto a
	}
	dK = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = dL
	Fn2586(m, b+1152, e, b+336)
	a = m.M
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
	fg = *(*float64)(unsafe.Add(a, uint32(b)+1152))
	if base.F64_eq(Q, base.F64_trunc(fg)) != 0 {
		goto bd
	}
	bF = O + 1
	if bF < O {
		goto be
	}
	an = bF
bf:
	if base.F64_ge(ay, base.F64_convert_i32_s(an)) != 0 {
		O = an
		goto bc
	}
bb:
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = P
	if f <= N {
		ao = N
		aa = S
		goto r
	}
	J = N
	goto av
F:
	if base.F64_lt(g, float64(0)) != 0 {
		goto bg
	}
	bD = 2147483647
bh:
	if base.F64_ne(g, g) != 0 {
		goto bi
	}
	bE = bD
bj:
	N = bE
	goto a8
bg:
	bD = -2147483648
	goto bh
bi:
	bE = 0
	goto bj
bd:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	goto c
a9:
	ay = b0
	goto ba
be:
	an = 2147483647
	goto bf
U:
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = b2
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = aa
	aV = 67
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = aV
	z = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = z
	dP = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = dP
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = z
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = dR
	Fn1111(m, b+1104, b+224, b+208, b+192)
	a = m.M
	eV = m.ExcPending
	if eV != 0 {
		goto a
	}
	goto s
	goto s
}
func Fn1244(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var g, R, aE, aF, cw, cx, cy, r, cz, cA, cB, cC, f, cD, S, cE int64
	var aG, T, cF, cG, cH, cI, cJ, cK, cL, cM, aH, cN, cO, aI, aJ, cP int64
	var cQ, aK, aL, cR, cS, aM, cT, cU, aN, aO, cV, cW, cX, aP, cY, cZ int64
	var aQ, c0, c1, aR, c2, c3, aS, c4, c5, c6, c7, c8, U, aT, c9, da int64
	var db, dc, dd, de, V, df, B, dg, dh, di, dj, aU, dk, dl, aV, dm int64
	var dn, do, aW, aX, aY, aZ, dp, dq, dr, ds, dt, du, dv, dw, dx, W int64
	var a0, a1, dy, dz, dA, dB, dC, dD, dE, dF int64
	var dG, b, dH, a2, dI, a3, X, a4, l, C, Y, a5, a6, a7, a8, Z int32
	var s, a9, aa, ba, bb, bc, bd, D, ab, t, be, bf, bg, ac, ad, bh int32
	var bi, bj, bk, bl, ae, bm, E, bn, dJ, bo, af, F, dK, bp, ag, bq int32
	var br, u, bs, bt, j, c, G, ah, dL, bu, ai, dM, dN, dO, dP, dQ int32
	var dR, dS, bv, d, v, aj, ak, n, bw, bx, by, bz, H, bA, dT, dU int32
	var bB, bC, w, al, dV, bD, dW, bE, am, an, I, bF, bG, bH, J, ao int32
	var K, dX, bI, x, bJ, bK, dY, bL, bM, dZ, bN, ap, d0, d1, bO, aq int32
	var bP, bQ, y, bR, d2, d3, ar, as, at, d4, bS, d5, o, d6, bT, d7 int32
	var d8, d9, L, au, ea, eb, bU, bV, bW, bX, bY, N, ec, av, aw, ed int32
	var bZ, b0, ee, O, b1, ef, b2, b3, eg, b4, b5, ax, ay, eh, z, b6 int32
	var b7, b8, b9, ca, ei, ej, cb, cc, ek, cd, ce, cf, el, cg, em, en int32
	var eo, ch, ep, eq, az, ci, aA, er, es, et, eu, A, ev, aB, ew, p int32
	var cj, ck, cl, cm, ex, ey, ez, h, eA, eB, aC, eC, e, eD, eE, cn int32
	var co, cp, cq, eF, eG, eH int32
	var aD, eI, P, eJ, eK, cr, cs, ct, eL, cu, i, k, q, eM, eN, cv float64
	var eO, Q, eP, eQ, eR, eS, eT, eU float64
	g = 0
	dG = m.G0
	b = dG - 848
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = g
	aD = *(*float64)(unsafe.Add(a, uint32(l2)))
	R = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if base.I32_wrap_i64(R) != 7 {
		P = aD
		r = R
		goto k
	}
	if base.I32_trunc_sat_f64_u(aD) == 0 {
		P = aD
		r = R
		goto k
	}
	aE = 195
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = aE
	aF = 4642648265865560064
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = aF
	cw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = cx
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = aE
	Fn1127(m, b+816, b+640, b+624)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	eI = *(*float64)(unsafe.Add(a, uint32(b)+816))
	cy = *(*int64)(unsafe.Add(a, uint32(b)+824))
	P = eI
	r = cy
k:
	a2 = base.I32_wrap_i64(r)
	if a2 != 5 {
		goto x
	}
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = r
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = P
l:
	f = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = f
	cD = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(l2))) = cD
	a3 = base.I32_wrap_i64(f)
	if a3 == 5 {
		j = 0
		goto m
	}
	eJ = *(*float64)(unsafe.Add(a, uint32(l2)))
	X = base.I32_trunc_sat_f64_u(eJ)
	a4 = 2147483647
	if uint32(X) < uint32(a4) {
		goto y
	}
	l = a4
z:
	C = *(*int32)(unsafe.Add(a, _consts[0]))
	Y = *(*int32)(unsafe.Add(a, uint32(C+X)))
	if a3 != 67 {
		goto A
	}
	a5 = 1
	a6 = Y << (uint(a5) % 32)
	if a5 <= a6 {
		goto B
	}
	u = 374761393
g:
	bs = (int32(uint32(u)>>15) ^ u) * -2048144777
	bt = (int32(uint32(bs)>>13) ^ bs) * -1028477379
	j = int32(uint32(bt)>>16) ^ bt
m:
	S = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = S
	cE = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = cE
	if S == 0 {
		goto e
	}
	aG = f & 4294967295
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	eK = *(*float64)(unsafe.Add(a, uint32(b)+784))
	cr = eK
	T = S
C:
	G = base.I32_trunc_sat_f64_u(cr)
	if T != 7 {
		goto D
	}
	if G == 0 {
		goto e
	}
D:
	ah = base.I32_wrap_i64(T)
	switch ah + -33 {
	case 0:
		goto E
	default:
	case 3:
		goto F
	}
G:
	cV = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = cW
	Fn1129(m, b+832, b+416)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	cu = *(*float64)(unsafe.Add(a, uint32(b)+832))
	bv = base.I32_trunc_sat_f64_u(cu)
	if bv == 0 {
		goto b
	}
	cX = *(*int64)(unsafe.Add(a, uint32(b)+840))
	i = *(*float64)(unsafe.Add(a, uint32(l2)))
	d = c + bv
	v = int32(*(*uint16)(unsafe.Add(a, uint32(d)+6)))
	if v != 0 {
		goto H
	}
	aj = *(*int32)(unsafe.Add(a, uint32(d)))
	ak = aj * 20
	n = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bw = ak + n
	if aG != 5 {
		goto I
	}
	if ak < 1 {
		goto b
	}
	bx = base.I32_trunc_sat_f64_u(i)
	by = 2147483647
	if uint32(bx) < uint32(by) {
		goto J
	}
	bz = by
K:
	H = n
L:
	bA = c + H
	dT = *(*int32)(unsafe.Add(a, uint32(bA+4)))
	if dT != bz {
		goto M
	}
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(bA+18))))
	if dU&255 == 5 {
		o = H
		goto d
	}
M:
	bB = H + 20
	if bB < bw {
		H = bB
		goto L
	}
b:
	U = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = U
	aT = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = aT
	cg = base.I32_wrap_i64(U)
	if cg == 7 {
		goto n
	}
	if cg != 33 {
		goto N
	}
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = da
	Fn1131(m, b+816, b+256)
	a = m.M
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	db = *(*int64)(unsafe.Add(a, uint32(b)+824))
	eM = *(*float64)(unsafe.Add(a, uint32(b)+816))
	cv = eM
	V = db
O:
	if base.I32_wrap_i64(V) != 0 {
		Q = cv
		B = V
		goto P
	}
Q:
	Fn1412(m, b+832, ah)
	a = m.M
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	df = *(*int64)(unsafe.Add(a, uint32(b)+840))
	eO = *(*float64)(unsafe.Add(a, uint32(b)+832))
	Q = eO
	B = df
P:
	if base.I32_trunc_sat_f64_u(Q) == G {
		goto e
	}
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = B
	if B != 0 {
		cr = Q
		T = B
		goto C
	}
e:
	az = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if az&-129 == 67 {
		goto o
	}
	if az < 6 {
		goto o
	}
	eP = *(*float64)(unsafe.Add(a, uint32(l4)))
	ci = 0
	if base.B2i32(az == 7)&base.B2i32(base.I32_trunc_sat_f64_u(eP) == ci) == ci {
		goto R
	}
o:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
c:
	m.G0 = b + 848
	return
a:
	return
x:
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = r
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = P
	if a2&-129 == 67 {
		cz = *(*int64)(unsafe.Add(a, uint32(b)+840))
		*(*int64)(unsafe.Add(a, uint32(b)+824)) = cz
		cA = *(*int64)(unsafe.Add(a, uint32(b)+832))
		*(*int64)(unsafe.Add(a, uint32(b)+816)) = cA
		goto l
	}
	cB = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = cC
	Fn982(m, b+816, b+608)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	goto l
y:
	l = X
	goto z
A:
	ae = l + Y
	if Y < 4 {
		af = 374761393
		F = l
		goto S
	}
	bm = 374761393
	E = l
T:
	bn = E + 4
	dJ = *(*int32)(unsafe.Add(a, uint32(C+4+E)))
	bo = base.I32_rotl(dJ*-1028477379+bm, int32(17)) * 668265263
	if E+8 <= ae {
		bm = bo
		E = bn
		goto T
	}
	af = bo
	F = bn
S:
	if ae == F {
		ag = af
		goto U
	}
	dK = *(*int32)(unsafe.Add(a, uint32(C+F)+4))
	bp = -1
	ag = base.I32_rotl(dK&int32(int64(bp<<(uint((ae-F)<<3)%32))^int64(bp))*-1028477379+af, int32(17)) * 668265263
U:
	bq = (int32(uint32(ag)>>15) ^ ag) * -2048144777
	br = (int32(uint32(bq)>>13) ^ bq) * -1028477379
	j = int32(uint32(br)>>16) ^ br
	goto m
B:
	a7 = a6 + l
	a8 = 0
	Z = a8
	s = l + 2
	a9 = a8
	aa = 374761393
V:
	ba = int32(*(*uint16)(unsafe.Add(a, uint32(C+s+2))))
	bb = int32(int64(ba&255<<(uint(Z)%32)) | int64(a9))
	bc = Z + 8
	if bc != 32 {
		D = bc
		ab = bb
		t = aa
		goto W
	}
	bd = 0
	D = bd
	ab = bd
	t = base.I32_rotl(bb*-1028477379+aa, int32(17)) * 668265263
W:
	be = int32(uint32(ba) >> 8)
	if be == 0 {
		ac = D
		ad = ab
		goto X
	}
	bf = int32(int64(be<<(uint(D)%32)) | int64(ab))
	bg = D + 8
	if bg == 32 {
		goto Y
	}
	ac = bg
	ad = bf
X:
	if a7 <= s {
		goto Z
	}
	bj = ac
	bk = ad
	bl = t
aa:
	Z = bj
	s = s + 2
	a9 = bk
	aa = bl
	goto V
Z:
	if ac == 0 {
		u = t
		goto g
	}
	u = base.I32_rotl(ad*-1028477379+t, int32(17)) * 668265263
	goto g
Y:
	bh = base.I32_rotl(bf*-1028477379+t, int32(17)) * 668265263
	bi = 0
	if s < a7 {
		bj = bi
		bk = bi
		bl = bh
		goto aa
	}
	u = bh
	goto g
h:
	Fn2501(m, 42, 37512)
	a = m.M
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
F:
	aH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	cs = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = 0
	bu = *(*int32)(unsafe.Add(a, uint32(c+G)))
	cN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = cO
	ai = Fn1083(m, b+592)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	if ai == -1 {
		goto ab
	}
	if bu <= ai {
		goto f
	}
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_u(G)
	ct = base.F64_convert_i32_s(ai)
	if ah != 195 {
		goto ac
	}
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = ct
	aI = 195
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = aI
	aJ = 1
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = aJ
	cP = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = cP
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aJ
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = cQ
	Fn1086(m, b+720, b+544, b+528)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
i:
	dR = *(*int32)(unsafe.Add(a, uint32(b)+728))
	if dR != 0 {
		goto ad
	}
	eL = *(*float64)(unsafe.Add(a, uint32(b)+720))
	if base.I32_trunc_sat_f64_u(eL) == 0 {
		goto G
	}
ad:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto c
E:
	cF = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = cM
	Fn1132(m, l0, b+480, b+464, b+448, b+432)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	goto c
f:
	aO = 0
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = aO
	goto i
ab:
	if base.I32_wrap_i64(aH) != 195 {
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = aH
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = cs
	dP = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(cs))))
	if dP != 6 {
		goto f
	}
	aM = 195
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = aM
	cT = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = cU
	aN = 4644055640749113344
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aM
	dQ = Fn2594(m, b+512, b+496)
	a = m.M
	if dQ == 0 {
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = base.F64_convert_i32_s(bu)
	goto i
ac:
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = ct
	aK = 67
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = aK
	aL = 1
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = aL
	cR = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = cR
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aL
	cS = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = cS
	Fn1086(m, b+720, b+576, b+560)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	goto i
p:
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = cX
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = cu
	b7 = b6 & 65535
	if b7 != 0 {
		goto ae
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	b9 = z * 20
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(c+b8+b9+16))))
	if ca&1 == 0 {
		cc = ca
		goto q
	}
	cd = b9 + 8
	ce = b8
af:
	cf = *(*int32)(unsafe.Add(a, uint32(c+cd+ce)+4))
	if cf != 0 {
		goto ag
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto c
j:
	eh = int32(*(*uint16)(unsafe.Add(a, uint32(d)+6)))
	z = ay + -1
	b6 = eh
	goto p
r:
	if ax == 0 {
		goto b
	}
	ay = ax
	goto j
s:
	if base.F64_lt(q, float64(0)) != 0 {
		goto ah
	}
	b4 = 2147483647
ai:
	if base.F64_ne(q, q) != 0 {
		goto aj
	}
	b5 = b4
ak:
	ax = b5
	goto r
H:
	if aG != 5 {
		goto al
	}
	bT = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	if bT == 0 {
		goto b
	}
	d7 = 0
	d8 = *(*int32)(unsafe.Add(a, _consts[51]))
	d9 = *(*int32)(unsafe.Add(a, uint32(c+d8+v*24)+8))
	L = c + 17 + d9
	au = d7
am:
	ea = *(*int32)(unsafe.Add(a, uint32(L+-5)))
	if ea != base.I32_trunc_sat_f64_u(i) {
		goto an
	}
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if eb&255 == 5 {
		z = au
		b6 = v
		goto p
	}
an:
	bU = au + 1
	if bT != bU {
		L = L + 12
		au = bU
		goto am
	}
	goto b
d:
	if o == 0 {
		goto b
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	q = base.F64_add(base.F64_div(base.F64_convert_i32_s(o-d6), float64(20)), float64(1))
	if base.F64_gt(q, float64(-2.147483649e+09)) == 0 {
		goto s
	}
	if base.F64_lt(q, float64(2.147483648e+09)) == 0 {
		goto s
	}
	ax = base.I32_trunc_sat_f64_s(q)
	goto r
I:
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if bC&8 != 0 {
		goto ao
	}
	if ak < 1 {
		goto b
	}
	w = n
ap:
	al = c + w
	dV = *(*int32)(unsafe.Add(a, uint32(al)))
	if dV != j {
		goto aq
	}
	bD = *(*int32)(unsafe.Add(a, uint32(al+4)))
	if bD == base.I32_trunc_sat_f64_u(i) {
		o = w
		goto d
	}
	aP = int64(*(*uint8)(unsafe.Add(a, uint32(al+18))))
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = base.F64_convert_i32_s(bD)
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = aP
	cY = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cZ
	dW = Fn2594(m, b+336, b+320)
	a = m.M
	if dW != 0 {
		o = w
		goto d
	}
aq:
	bE = w + 20
	if bE < bw {
		w = bE
		goto ap
	}
	goto b
J:
	bz = bx
	goto K
ao:
	if bC&32 == 0 {
		goto ar
	}
	am = c + n
	an = int32(*(*uint8)(unsafe.Add(a, uint32(am)+19)))
	I = an & 31
	bF = int32(1) << (uint(an) % 32)
	if bF < 16 {
		J = 0
		goto t
	}
	if 15 < uint32(I) {
		goto as
	}
	k = base.F64_convert_i32_u(int32(5) << (uint(I) % 32))
at:
	if base.F64_gt(k, float64(-2.147483649e+09)) == 0 {
		goto u
	}
	if base.F64_lt(k, float64(2.147483648e+09)) == 0 {
		goto u
	}
	J = base.I32_trunc_sat_f64_s(k)
t:
	ao = int32(int64(am) + int64(int32(20)<<(uint(an)%32)))
	if J == 0 {
		goto au
	}
	base.MemoryFill(m, ao, int32(0), J)
au:
	if aj < 1 {
		goto av
	}
	K = 0
aw:
	dX = *(*int32)(unsafe.Add(a, uint32(am+K*20)))
	bI = dX
ax:
	x = bI & int32(int64(int32(2)<<(uint(I)%32))+int64(int32(-1)))
	if bF < 32769 {
		goto ay
	}
	bJ = 2
	bK = ao + int32(uint32(x)>>(uint(bJ)%32))*20 + x<<(uint(bJ)%32)&12
	dY = *(*int32)(unsafe.Add(a, uint32(bK)))
	if dY != 0 {
		goto v
	}
	bL = K + 1
	*(*int32)(unsafe.Add(a, uint32(bK))) = bL
	ap = bL
az:
	if ap != aj {
		K = ap
		goto aw
	}
av:
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	d1 = d0 & 223
	*(*uint8)(unsafe.Add(a, uint32(d)+4)) = uint8(d1)
ar:
	bO = c + n
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(bO)+19)))
	bP = int32(int64(bO) + int64(int32(20)<<(uint(aq)%32)))
	bQ = j
aA:
	y = bQ & int32(int64(int32(2)<<(uint(aq)%32))+int64(int32(-1)))
	if int32(1)<<(uint(aq)%32) < 32769 {
		goto aB
	}
	bR = 2
	d2 = *(*int32)(unsafe.Add(a, uint32(bP+int32(uint32(y)>>(uint(bR)%32))*20+y<<(uint(bR)%32)&12)))
	ar = d2
aC:
	if ar == 0 {
		goto b
	}
	as = n + -20 + ar*20
	at = c + as
	d4 = *(*int32)(unsafe.Add(a, uint32(at)))
	if d4 != j {
		goto aD
	}
	bS = *(*int32)(unsafe.Add(a, uint32(at)+4))
	if bS == base.I32_trunc_sat_f64_u(i) {
		o = as
		goto d
	}
	aQ = int64(*(*uint8)(unsafe.Add(a, uint32(at)+18)))
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = base.F64_convert_i32_s(bS)
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = aQ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = c1
	d5 = Fn2594(m, b+368, b+352)
	a = m.M
	if d5 != 0 {
		o = as
		goto d
	}
aD:
	bQ = y + 1
	goto aA
u:
	if base.F64_lt(k, float64(0)) != 0 {
		goto aE
	}
	bG = 2147483647
aF:
	if base.F64_ne(k, k) != 0 {
		goto aG
	}
	bH = bG
aH:
	J = bH
	goto t
as:
	k = base.F64_convert_i32_s(int32(10) << (uint(I) % 32))
	goto at
aE:
	bG = -2147483648
	goto aF
aG:
	bH = 0
	goto aH
aI:
	bN = K + 1
	*(*uint16)(unsafe.Add(a, uint32(bM))) = uint16(bN)
	ap = bN
	goto az
v:
	bI = x + 1
	goto ax
ay:
	bM = ao + x>>3*20 + x<<1&14
	dZ = int32(*(*uint16)(unsafe.Add(a, uint32(bM))))
	if dZ == 0 {
		goto aI
	}
	goto v
aB:
	d3 = int32(*(*uint16)(unsafe.Add(a, uint32(bP+y>>3*20+y<<1&14))))
	ar = d3
	goto aC
al:
	if v == 1 {
		goto b
	}
	bV = *(*int32)(unsafe.Add(a, _consts[51]))
	bW = v * 24
	bX = bV + bW
	bY = c + bX
	N = int32(*(*uint16)(unsafe.Add(a, uint32(bY)+6)))
	if 11 < uint32(N) {
		goto aJ
	}
	if N == 0 {
		goto b
	}
	ec = *(*int32)(unsafe.Add(a, uint32(bY)+8))
	av = c + ec + 8
	aw = 0
aK:
	ed = *(*int32)(unsafe.Add(a, uint32(av)))
	if ed == j {
		goto aL
	}
	bZ = aw + 1
	if N != bZ {
		av = av + 12
		aw = bZ
		goto aK
	}
	goto b
w:
	ef = *(*int32)(unsafe.Add(a, uint32(c+b1+bW)+8))
	b2 = c + ef + O*12
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	if b3 == base.I32_trunc_sat_f64_u(i) {
		ay = O
		goto j
	}
	aR = int64(*(*uint8)(unsafe.Add(a, uint32(b2+5))))
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = base.F64_convert_i32_s(b3)
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = aR
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = c3
	eg = Fn2594(m, b+400, b+384)
	a = m.M
	if eg == 0 {
		goto b
	}
	ay = O
	goto j
aL:
	O = aw + 1
	b1 = bV
	goto w
aJ:
	b0 = Fn1585(m, bX, N, j)
	a = m.M
	if b0 == 0 {
		goto b
	}
	ee = *(*int32)(unsafe.Add(a, _consts[51]))
	O = b0
	b1 = ee
	goto w
ah:
	b4 = -2147483648
	goto ai
aj:
	b5 = 0
	goto ak
aM:
	ek = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cd = z<<3 + z&-8 + 8
	ce = ek
	goto af
q:
	if cc&8 != 0 {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto c
ae:
	ei = *(*int32)(unsafe.Add(a, _consts[51]))
	ej = *(*int32)(unsafe.Add(a, uint32(c+ei+b7*24)+8))
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(c+ej+z*12+16))))
	if cb&1 != 0 {
		goto aM
	}
	cc = cb
	goto q
ag:
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = base.F64_convert_i32_u(cf)
	aS = 6
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aS
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = c8
	Fn1682(m, b+832, b+304, b+288, b+272)
	a = m.M
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	goto c
n:
	eN = *(*float64)(unsafe.Add(a, uint32(b)+832))
	ch = c + base.I32_trunc_sat_f64_u(eN)
	de = int64(*(*uint8)(unsafe.Add(a, uint32(ch)+5)))
	ep = *(*int32)(unsafe.Add(a, uint32(ch)+8))
	cv = base.F64_convert_i32_s(ep)
	V = de
	goto O
N:
	dc = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = dd
	Fn1129(m, b+832, b+240)
	a = m.M
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	eo = *(*int32)(unsafe.Add(a, uint32(b)+840))
	if eo != 7 {
		goto Q
	}
	goto n
R:
	aA = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if aA&-129 == 67 {
		goto h
	}
	if aA < 6 {
		goto h
	}
	eQ = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.B2i32(aA == 7)&base.B2i32(base.I32_trunc_sat_f64_u(eQ) == 0) != 0 {
		goto h
	}
	dg = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = dj
	Fn1141(m, b+752, b+224, b+208)
	a = m.M
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	es = *(*int32)(unsafe.Add(a, uint32(b)+760))
	if es != 0 {
		goto aN
	}
	eR = *(*float64)(unsafe.Add(a, uint32(b)+752))
	if base.I32_trunc_sat_f64_u(eR) == 0 {
		goto aO
	}
aN:
	aU = 195
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = aU
	dk = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = dl
	aV = 4663574171165392896
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aU
	Fn1139(m, b+768, b+192, b+176, 1217607948)
	a = m.M
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	eu = *(*int32)(unsafe.Add(a, uint32(b)+776))
	if eu != 2 {
		goto aP
	}
	eS = *(*float64)(unsafe.Add(a, uint32(b)+768))
	if base.I32_trunc_sat_f64_u(eS) == 1 {
		goto aQ
	}
aP:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto c
aO:
	eU = *(*float64)(unsafe.Add(a, uint32(l3)))
	dx = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	eA = 7
	eB = int32(*(*uint8)(unsafe.Add(a, _consts[19])))
	aC = Fn2481(m, eB, eA)
	a = m.M
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	e = h + aC
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 281474976972804
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(dx)
	eD = 2
	*(*uint8)(unsafe.Add(a, uint32(e)+17)) = uint8(eD)
	eE = 514
	*(*uint16)(unsafe.Add(a, uint32(e)+18)) = uint16(eE)
	cn = aC + 16
	co = 2147483647
	if uint32(cn) < uint32(co) {
		goto aR
	}
	cp = co
aS:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = cp
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = eU
	W = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = W
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = W
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = base.F64_convert_i32_u(aC)
	cq = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[73])))
	if cq != 0 {
		goto aT
	}
	*(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[74]))) = -536561674348424
	*(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[75]))) = -536561674348440
	*(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[76]))) = -536561674348456
	*(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[77]))) = -536561674350296
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[78]))) = 4
	*(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[79]))) = 4506210967486468
	a0 = 4697256953968066560
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = a0
	a1 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a1
	dy = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dz
	Fn1456(m, b+832, b+64, 1049064, b+48)
	a = m.M
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
aU:
	dA = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b))) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dF
	Fn1239(m, l0, b+32, b+16, b)
	a = m.M
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	goto c
aQ:
	dm = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = dn
	eT = *(*float64)(unsafe.Add(a, uint32(l3)))
	do = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	A = *(*int32)(unsafe.Add(a, _consts[0]))
	ev = int32(*(*uint8)(unsafe.Add(a, _consts[1])))
	aB = Fn2481(m, ev, 7)
	a = m.M
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
	p = A + aB
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(p))) = 281474976841729
	*(*uint8)(unsafe.Add(a, uint32(p)+16)) = uint8(do)
	cj = aB + 16
	ck = 2147483647
	if uint32(cj) < uint32(ck) {
		goto aV
	}
	cl = ck
aW:
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = cl
	*(*float64)(unsafe.Add(a, uint32(p)+24)) = eT
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = base.F64_convert_i32_u(aB)
	cm = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[80])))
	if cm != 0 {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[81]))) = 2
	*(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[82]))) = 4506073528532992
	aW = 4661551069770285056
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = aW
	aX = 195
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aX
	Fn2574(m, 1049136, 0, b+160)
	a = m.M
	ex = m.ExcPending
	if ex != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[82]))) = 1
	aY = 4697256816529113088
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = aY
	aZ = 72
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aZ
	dp = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = dq
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aY
	Fn1456(m, b+832, b+144, 1048992, b+128)
	a = m.M
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
aY:
	dr = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dw
	Fn1239(m, l0, b+112, b+96, b+80)
	a = m.M
	ez = m.ExcPending
	if ez != 0 {
		goto a
	}
	goto c
aV:
	cl = cj
	goto aW
aX:
	*(*uint16)(unsafe.Add(a, uint32(p)+6)) = uint16(cm)
	goto aY
aR:
	cp = cn
	goto aS
aT:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(cq)
	goto aU
}
func Fn1349(m *base.Module) int32 {
	b := m.M
	var u, a, g, v, w, x, c, y, f, h, i, j, z, A, B, C int32
	var D, E, F, G, H, I, k int32
	var l, n, o, d, J, p, e, q, K, L, r, N, O, P, s, t int64
	var Q, R, S, T int64
	_ = F
	u = m.G0
	a = u - 320
	m.G0 = a
	g = *(*int32)(unsafe.Add(b, _consts[83]))
	if g != 0 {
		k = g
		goto b
	}
	v = *(*int32)(unsafe.Add(b, _consts[0]))
	w = 7
	x = int32(*(*uint8)(unsafe.Add(b, _consts[19])))
	c = Fn2481(m, x, w)
	b = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	f = v + c
	*(*int32)(unsafe.Add(b, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(f))) = 281474976972800
	h = c + 16
	i = 2147483647
	if uint32(h) < uint32(i) {
		goto c
	}
	j = i
d:
	*(*int32)(unsafe.Add(b, uint32(f)+12)) = j
	*(*int32)(unsafe.Add(b, _consts[83])) = c
	*(*float64)(unsafe.Add(b, uint32(a)+304)) = base.F64_convert_i32_u(c)
	l = 4644337115725824000
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = l
	n = 4675977761838333952
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = n
	o = 7
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = o
	d = 195
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = d
	J = *(*int64)(unsafe.Add(b, uint32(a)+304))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = n
	Fn1312(m, a+256, a+160, a+144, a+128, 10)
	b = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	p = 4644759328190889984
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = p
	e = 195
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = e
	q = 0
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = e
	K = *(*int64)(unsafe.Add(b, uint32(a)+304))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = K
	L = *(*int64)(unsafe.Add(b, uint32(a)+312))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = L
	Fn1312(m, a+256, a+112, a+96, a+80, 10)
	b = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = Fn1313(m)
	b = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(b, uint32(a)+208)) = base.F64_convert_i32_u(B)
	r = 7
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = r
	N = *(*int64)(unsafe.Add(b, uint32(a)+304))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = N
	O = *(*int64)(unsafe.Add(b, uint32(a)+312))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = O
	P = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = P
	Fn1148(m, a+256, a+64, a+48)
	b = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = 4625196817309499392
	E = *(*int32)(unsafe.Add(b, _consts[84]))
	if E != 0 {
		goto e
	}
	F = Fn1348(m)
	b = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
e:
	s = 6
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = s
	t = 4678163590954352640
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = t
	Q = *(*int64)(unsafe.Add(b, uint32(a)+304))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = Q
	R = *(*int64)(unsafe.Add(b, uint32(a)+312))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = R
	S = *(*int64)(unsafe.Add(b, uint32(a)+192))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = S
	T = *(*int64)(unsafe.Add(b, uint32(a)+200))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = T
	*(*int64)(unsafe.Add(b, uint32(a))) = t
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = s
	Fn1312(m, a+256, a+32, a+16, a, 10)
	b = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(b, _consts[83]))
	k = I
b:
	m.G0 = a + 320
	return k
a:
	return 0
c:
	j = h
	goto d
}
