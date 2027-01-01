package p52

import (
	base "github.com/rin2yh/goreact/internal/enginedev/base"
	_ "github.com/rin2yh/goreact/internal/enginedev/p51"
	"math"
	"unsafe"
)

func Fn45(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var bp, b, bq, br, bs, c, Z, bt, z, bu, f, bv, bw, bx, by, bz int32
	var bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, aa, bM, ab, bN int32
	var bO, p, bP, bQ, bR, bS, bT, bU, bV, ac, bW, bX, bY, bZ, b0, b1 int32
	var b2, b3, b4, ad, b5, ae, af, ag, b6, ah, ai, b7, aj, ak, b8, b9 int32
	var al, ca, cb, cc, am, cd, A, an, ce, ao, g, cf, cg, ch, ci, cj int32
	var ck, cl, cm, cn, co, cp, cq, cr, cs, ct, cu, cv, cw, cx, h, cy int32
	var cz, cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO int32
	var cP, cQ, cR, cS, cT, cU, cV, ap, cW, aq, ar, B, C, cX, cY, cZ int32
	var as, c0, at, c1, au, c2, c3, av, D, aw, c4, E, c5, c6 int32
	var d, k, c7, c8, c9, ax, da, ay, az, db, dc, i, dd, de, aA, aB int64
	var df, dg, aC, dh, di, dj, dk, dl, dm, dn, do, dp, dq, dr, F, ds int64
	var dt, du, dv, dw, aD, aE, dx, dy, G, dz, dA, dB, dC, aF, dD, aG int64
	var dE, dF, dG, dH, aH, aI, dI, dJ, dK, dL, H, dM, dN, dO, aJ, aK int64
	var dP, dQ, dR, dS, v, dT, dU, aL, dV, dW, aM, aN, dX, dY, dZ, d0 int64
	var d1, d2, d3, d4, I, aO, d5, d6, d7, d8, d9, ea, eb, ec, J, aP int64
	var ed, ee, ef, eg, K, aQ, eh, ei, ej, ek, el, em, L, aR, N, en int64
	var eo, ep, eq, er, es, et, eu, aS, O, w, ev, aT, aU, ew, ex, aV int64
	var aW, l, j, ey, ez, eA, eB, eC, eD, eE, eF, aX, P, aY, aZ, eG int64
	var eH, eI, eJ, Q, t, a0 int64
	var a1, e, R, eK, a2, eL, eM, n, eN, eO, a3, eP, a4, a5, a6, a7 float64
	var q, a8, S, a9, eQ, o, ba, T, bb, eR, bc, bd, be, bf, bg, U float64
	var x, bh, r, bi, y, s, bj, eS, eT, bk, eU, V, W, bl, bm, bn float64
	var u, bo, eV, X, Y float64
	_ = bP
	bp = m.G0
	b = bp - 3168
	m.G0 = b
	if 33030144 <= uint32(b+1088) {
		goto n
	}
	bq = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(bq-(b+1088)) < 131073 {
		goto n
	}
	Fn1437(m, b+1088)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
n:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = d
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
	bs = *(*int32)(unsafe.Add(a, _consts[1]))
	c = bs + l1
	a1 = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[2])))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[3]))))
	if Z != 7 {
		goto B
	}
	if base.I32_trunc_sat_f64_u(a1) == 0 {
		goto C
	}
B:
	bt = *(*int32)(unsafe.Add(a, _consts[4]))
	e = base.F64_convert_i32_u(l1)
	R = a1
	z = Z
	k = 0
o:
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = e
	eK = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[5]))) = -4615739258092021350
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = 37
	c7 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[6]))))
	bu = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[6]))) = uint8(bu)
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = R
	c8 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = c9
	ax = base.I64_extend_i32_u(z) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = ax
	da = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = da
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = c7
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = eK
	a2 = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[7])))
	ay = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[8]))))
	if ay&127 != 67 {
		goto p
	}
	f = base.I32_trunc_sat_f64_u(a2)
	bv = *(*int32)(unsafe.Add(a, _consts[9]))
	if bv != f {
		goto D
	}
	bw = 0
	*(*int32)(unsafe.Add(a, _consts[10])) = bw
D:
	bx = *(*int32)(unsafe.Add(a, _consts[11]))
	if bx != f {
		goto E
	}
	by = 0
	*(*int32)(unsafe.Add(a, _consts[12])) = by
E:
	bz = *(*int32)(unsafe.Add(a, _consts[13]))
	if bz != f {
		goto F
	}
	bA = 0
	*(*int32)(unsafe.Add(a, _consts[14])) = bA
F:
	bB = *(*int32)(unsafe.Add(a, _consts[15]))
	if bB != f {
		goto G
	}
	bC = 0
	*(*int32)(unsafe.Add(a, _consts[16])) = bC
G:
	bD = *(*int32)(unsafe.Add(a, _consts[17]))
	if bD != f {
		goto H
	}
	bE = 0
	*(*int32)(unsafe.Add(a, _consts[18])) = bE
H:
	bF = *(*int32)(unsafe.Add(a, _consts[19]))
	if bF != f {
		goto I
	}
	bG = 0
	*(*int32)(unsafe.Add(a, _consts[20])) = bG
I:
	bH = *(*int32)(unsafe.Add(a, _consts[21]))
	if bH != f {
		goto J
	}
	bI = 0
	*(*int32)(unsafe.Add(a, _consts[22])) = bI
J:
	bJ = *(*int32)(unsafe.Add(a, _consts[23]))
	if bJ != f {
		goto p
	}
	bK = 0
	*(*int32)(unsafe.Add(a, _consts[24])) = bK
p:
	bL = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[8]))) = uint8(bL)
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[7]))) = int64(-9223372036854775807 - 1)
	eL = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[25])))
	az = 0
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[25]))) = az
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[26]))))
	bM = 7
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[26]))) = uint8(bM)
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = ay
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = a2
	Fn3743(m, l1)
	a = m.M
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[27]))))
	bN = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[27]))) = uint8(bN)
	eM = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[28]))) = az
	db = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = dc
	Fn3826(m, b+1056, b+784, 86328, 1317320)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	n = *(*float64)(unsafe.Add(a, uint32(b)+1056))
	i = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	if i != 1 {
		goto K
	}
	if base.F64_eq(n, float64(0)) != 0 {
		goto c
	}
	if base.F64_eq(n, float64(11)) != 0 {
		goto c
	}
	if base.F64_eq(n, float64(15)) != 0 {
		goto c
	}
	if base.F64_eq(n, float64(23)) != 0 {
		goto f
	}
	if base.F64_eq(n, float64(22)) != 0 {
		goto f
	}
	if base.F64_eq(n, float64(24)) != 0 {
		goto q
	}
b:
	dB = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = dC
	Fn3826(m, b+3152, b+544, 122232, 1318472)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	aF = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = aF
	dD = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = dD
	aG = 37
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = aG
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = e
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3376)))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = aG
	a7 = *(*float64)(unsafe.Add(a, uint32(c)+3368))
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = a7
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = base.I64_extend_i32_u(ad) & 255
	if aF == 1 {
		ae = b + 1056
		goto L
	}
	dE = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = dF
	Fn1533(m, b+3152, b+528)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	ae = b + 3152
L:
	q = *(*float64)(unsafe.Add(a, uint32(ae)))
	if base.F64_lt(base.F64_abs(q), float64(9.223372036854776e+18)) == 0 {
		goto M
	}
	ag = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(q))
N:
	if ad&255 == 1 {
		o = a7
		goto O
	}
	dG = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = dH
	Fn1533(m, b+3136, b+512)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	eQ = *(*float64)(unsafe.Add(a, uint32(b)+3136))
	o = eQ
O:
	if base.F64_lt(base.F64_abs(o), float64(9.223372036854776e+18)) == 0 {
		goto P
	}
	ai = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(o))
Q:
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3424)))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = 2
	aj = 1
	eR = *(*float64)(unsafe.Add(a, uint32(c)+3416))
	ak = base.B2i32(b7 != aj) | base.F64_ne(eR, base.F64_convert_i32_s(ai&ag))
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = base.F64_convert_i32_u(ak)
	if ak != aj {
		goto R
	}
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = 37
	bc = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[5])))
	aH = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[6]))))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = aH
	*(*float64)(unsafe.Add(a, uint32(b)+3152)) = bc
	aI = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = aI
	if aH != aI {
		goto S
	}
	al = base.F64_ge(bc, float64(0))
T:
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = base.F64_convert_i32_u(al)
R:
	H = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = H
	dM = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = dM
	if 1 < uint64(H+-1) {
		goto U
	}
	bd = *(*float64)(unsafe.Add(a, uint32(b)+928))
	be = float64(0)
	if base.F64_gt(bd, be)|base.F64_lt(bd, be) == 1 {
		goto r
	}
s:
	U = *(*float64)(unsafe.Add(a, uint32(b)+912))
	v = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = v
	*(*float64)(unsafe.Add(a, uint32(b)+3152)) = U
	if uint64(v+-1) < 2 {
		x = U
		goto t
	}
	if v == 0 {
		goto i
	}
	dT = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = dU
	cd = Fn3700(m, b+416)
	a = m.M
	if cd != 0 {
		goto u
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = v
	*(*float64)(unsafe.Add(a, uint32(b)+3152)) = U
V:
	dX = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = dY
	cv = Fn3700(m, b+384)
	a = m.M
	if cv == 0 {
		goto i
	}
W:
	d3 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[6]))))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = d3
	eS = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[5])))
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = eS
	d4 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[29]))))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = d4
	eT = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[30])))
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = eT
	bk = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[7])))
	I = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[8]))))
	if I&127 != 67 {
		goto v
	}
	h = base.I32_trunc_sat_f64_u(bk)
	cy = *(*int32)(unsafe.Add(a, _consts[9]))
	if cy != h {
		goto X
	}
	cz = 0
	*(*int32)(unsafe.Add(a, _consts[10])) = cz
X:
	cA = *(*int32)(unsafe.Add(a, _consts[11]))
	if cA != h {
		goto Y
	}
	cB = 0
	*(*int32)(unsafe.Add(a, _consts[12])) = cB
Y:
	cC = *(*int32)(unsafe.Add(a, _consts[13]))
	if cC != h {
		goto Z
	}
	cD = 0
	*(*int32)(unsafe.Add(a, _consts[14])) = cD
Z:
	cE = *(*int32)(unsafe.Add(a, _consts[15]))
	if cE != h {
		goto aa
	}
	cF = 0
	*(*int32)(unsafe.Add(a, _consts[16])) = cF
aa:
	cG = *(*int32)(unsafe.Add(a, _consts[17]))
	if cG != h {
		goto ab
	}
	cH = 0
	*(*int32)(unsafe.Add(a, _consts[18])) = cH
ab:
	cI = *(*int32)(unsafe.Add(a, _consts[19]))
	if cI != h {
		goto ac
	}
	cJ = 0
	*(*int32)(unsafe.Add(a, _consts[20])) = cJ
ac:
	cK = *(*int32)(unsafe.Add(a, _consts[21]))
	if cK != h {
		goto ad
	}
	cL = 0
	*(*int32)(unsafe.Add(a, _consts[22])) = cL
ad:
	cM = *(*int32)(unsafe.Add(a, _consts[23]))
	if cM != h {
		goto v
	}
	cN = 0
	*(*int32)(unsafe.Add(a, _consts[24])) = cN
v:
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = I
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = bk
	aO = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[26]))))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = aO
	eU = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[25])))
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = eU
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = eb
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aO
	ec = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ec
	Fn362(m, b+3152, l1, b+336, b+320, b+304, b+288, b+272)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
i:
	V = *(*float64)(unsafe.Add(a, uint32(b)+1008))
	J = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = 0
	aP = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = aP
	if J != aP {
		goto ae
	}
	if base.F64_ge(V, float64(0)) == 0 {
		goto g
	}
	cP = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[6]))) = uint8(cP)
	*(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[5]))) = V
g:
	W = *(*float64)(unsafe.Add(a, uint32(b)+992))
	K = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = 0
	aQ = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = aQ
	if K != aQ {
		goto af
	}
	if base.F64_ge(W, float64(0)) == 0 {
		goto h
	}
	cS = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[8]))) = uint8(cS)
	*(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[7]))) = W
h:
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = e
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[27]))) = uint8(ab)
	*(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[28]))) = eM
	if uint32(ab&255) < 3 {
		goto ag
	}
	Fn3743(m, l1)
	a = m.M
ag:
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = e
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[26]))) = uint8(aa)
	*(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[25]))) = eL
	if uint32(aa&255) < 3 {
		goto ah
	}
	Fn3743(m, l1)
	a = m.M
ah:
	el = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = el
	em = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = em
	Fn3826(m, b+3152, b+192, 145080, 1318544)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = L
	aR = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = L
	bl = *(*float64)(unsafe.Add(a, uint32(b)+1040))
	N = L & 4294967295
	if N != 7 {
		goto ai
	}
	if base.I32_trunc_sat_f64_u(bl) == 0 {
		goto aj
	}
ai:
	ap = base.I32_wrap_i64(N)
	if ap == 0 {
		goto ak
	}
	en = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = eq
	Fn1569(m, b+3152, b+176, 5712, b+160, 1318616, 1)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	er = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = er
	es = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = es
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = e
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[3]))) = uint8(N)
	*(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[2]))) = bl
	if 3 <= uint32(ap) {
		Q = k
		goto j
	}
	t = k
k:
	Y = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[2])))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[3]))))
	if E != 7 {
		R = Y
		z = E
		k = t
		goto o
	}
	if base.I32_trunc_sat_f64_u(Y) != 0 {
		R = Y
		z = E
		k = t
		goto o
	}
C:
	a0 = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a0
	*(*int64)(unsafe.Add(a, uint32(l0))) = a0
	m.G0 = b + 3168
	return
a:
	return
ak:
	Fn3714(m, 42, 85048)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
al:
	Fn3714(m, 42, 85048)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	dm = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = dn
	Fn3826(m, b+976, b+720, 148144, 1317392)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	bV = *(*int32)(unsafe.Add(a, uint32(b)+984))
	if bV == 7 {
		goto am
	}
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = 4607182418800017408
an:
	do = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = dp
	Fn3826(m, b+944, b+704, 148144, 1317464)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	dq = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = dr
	Fn3826(m, b+928, b+688, 175368, 1317536)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = 2
	bY = *(*int32)(unsafe.Add(a, uint32(b)+936))
	eP = *(*float64)(unsafe.Add(a, uint32(b)+928))
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = base.F64_convert_i32_u(base.B2i32(bY != 7) | base.B2i32(base.I32_trunc_sat_f64_u(eP) != 0))
ao:
	F = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = F
	ds = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = ds
	if 1 < uint64(F+-1) {
		goto ap
	}
	a4 = *(*float64)(unsafe.Add(a, uint32(b)+960))
	a5 = float64(0)
	if base.F64_gt(a4, a5)|base.F64_lt(a4, a5) == 1 {
		goto w
	}
	goto b
c:
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = e
	aC = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[31]))))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = aC
	eN = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[32])))
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = eN
	dh = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	dk = *(*int64)(unsafe.Add(a, uint32(l3)))
	dl = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = dl
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = dk
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = dj
	Fn38(m, b+3152, l1, b+592, b+576, b+560)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	goto b
q:
	dd = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = de
	Fn3826(m, b+3152, b+768, 148144, 1318328)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	aA = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = aA
	Fn3826(m, b+960, b+752, 90520, 1318400)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	df = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = dg
	Fn1194(m, b+3152, l1, b+736)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	goto b
K:
	p = base.I32_trunc_sat_f64_u(n)
	bP = base.B2i32(base.I32_wrap_i64(i) != 1)
	if base.I32_wrap_i64(i) != 1 {
		goto aq
	}
	if p == 0 {
		goto c
	}
aq:
	if base.I32_wrap_i64(i) != 1 {
		goto ar
	}
	if p == 11 {
		goto c
	}
ar:
	if base.I32_wrap_i64(i) != 1 {
		goto as
	}
	if p == 15 {
		goto c
	}
as:
	if base.I32_wrap_i64(i) != 1 {
		goto at
	}
	if p == 23 {
		goto f
	}
at:
	if base.I32_wrap_i64(i) != 1 {
		goto au
	}
	if p == 22 {
		goto f
	}
au:
	if base.I32_wrap_i64(i) != 1 {
		goto b
	}
	if p != 24 {
		goto b
	}
	goto q
am:
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = 2
	eO = *(*float64)(unsafe.Add(a, uint32(b)+976))
	ac = base.I32_trunc_sat_f64_u(eO)
	if ac != 0 {
		goto av
	}
	a3 = float64(0)
aw:
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = a3
	if ac == 0 {
		goto ao
	}
	goto an
av:
	a3 = float64(1)
	goto aw
w:
	dv = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = dw
	Fn3826(m, b+3152, b+656, 148144, 1317608)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	aD = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = aD
	Fn3826(m, b+912, b+640, 175368, 1317680)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	dx = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = dy
	Fn3826(m, b+3152, b+624, 175384, 1317752)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = G
	a6 = *(*float64)(unsafe.Add(a, uint32(b)+3152))
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = a6
	if G == 0 {
		goto b
	}
	if G != 7 {
		goto ax
	}
	if base.I32_trunc_sat_f64_u(a6) == 0 {
		goto b
	}
ax:
	dz = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = dA
	Fn1302(m, b+3152, b+608)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	goto b
ap:
	if F == 0 {
		goto b
	}
	dt = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = du
	bZ = Fn3700(m, b+672)
	a = m.M
	if bZ == 0 {
		goto b
	}
	goto w
M:
	if 9218868437227405311 < base.I64_reinterpret_f64(q)&9223372036854775807 {
		af = 0
		goto ay
	}
	a8 = float64(4.294967296e+09)
	S = base.F64_copysign(base.F64_sub(q, base.F64_mul(base.F64_trunc(base.F64_mul(q, float64(2.3283064365386963e-10))), a8)), q)
	if base.F64_lt(S, float64(0)) != 0 {
		goto az
	}
	a9 = S
aA:
	af = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(a9))
ay:
	ag = af
	goto N
az:
	a9 = base.F64_add(S, a8)
	goto aA
P:
	if 9218868437227405311 < base.I64_reinterpret_f64(o)&9223372036854775807 {
		ah = 0
		goto aB
	}
	ba = float64(4.294967296e+09)
	T = base.F64_copysign(base.F64_sub(o, base.F64_mul(base.F64_trunc(base.F64_mul(o, float64(2.3283064365386963e-10))), ba)), o)
	if base.F64_lt(T, float64(0)) != 0 {
		goto aC
	}
	bb = T
aD:
	ah = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bb))
aB:
	ai = ah
	goto Q
aC:
	bb = base.F64_add(T, ba)
	goto aD
S:
	dI = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = dL
	b8 = Fn3820(m, b+496, b+480)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	al = base.B2i32(b8 < 1)
	goto T
d:
	bj = float64(0)
	if base.F64_gt(s, bj)|base.F64_lt(s, bj) != 1 {
		goto i
	}
	goto W
x:
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = d2
	cw = Fn3820(m, b+368, b+352)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	s = base.F64_convert_i32_u(base.B2i32(cw == -1))
	goto d
u:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[27]))))
	r = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[28])))
	*(*float64)(unsafe.Add(a, uint32(b)+3152)) = r
	aL = base.I64_extend_i32_u(A) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = aL
	if 1 < uint32((A+-1)&255) {
		goto aE
	}
	bi = float64(0)
	if base.F64_gt(r, bi)|base.F64_lt(r, bi) != 1 {
		goto l
	}
	s = r
	goto d
t:
	bh = float64(0)
	if base.F64_gt(x, bh)|base.F64_lt(x, bh) != 1 {
		s = x
		goto d
	}
	goto u
r:
	bf = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[30])))
	aJ = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[29]))))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = aJ
	*(*float64)(unsafe.Add(a, uint32(b)+3152)) = bf
	aK = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = aK
	if aJ != aK {
		goto aF
	}
	am = base.F64_ge(bf, float64(0))
aG:
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = 2
	bg = base.F64_convert_i32_u(am)
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = bg
	x = bg
	goto t
U:
	if H == 0 {
		goto s
	}
	dN = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = dO
	ca = Fn3700(m, b+464)
	a = m.M
	if ca == 0 {
		goto s
	}
	goto r
aF:
	dP = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = dS
	cb = Fn3820(m, b+448, b+432)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	am = base.B2i32(cb < 1)
	goto aG
aH:
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = aL
	*(*float64)(unsafe.Add(a, uint32(b)+3152)) = r
	if uint32(an) < 3 {
		s = r
		goto d
	}
	goto V
l:
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = e
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[8]))))
	aM = base.I64_extend_i32_u(ao)
	aN = aM & 255
	y = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[7])))
	if aM&127 != 67 {
		goto aI
	}
	g = base.I32_trunc_sat_f64_u(y)
	cf = *(*int32)(unsafe.Add(a, _consts[9]))
	if cf != g {
		goto aJ
	}
	cg = 0
	*(*int32)(unsafe.Add(a, _consts[10])) = cg
aJ:
	ch = *(*int32)(unsafe.Add(a, _consts[11]))
	if ch != g {
		goto aK
	}
	ci = 0
	*(*int32)(unsafe.Add(a, _consts[12])) = ci
aK:
	cj = *(*int32)(unsafe.Add(a, _consts[13]))
	if cj != g {
		goto aL
	}
	ck = 0
	*(*int32)(unsafe.Add(a, _consts[14])) = ck
aL:
	cl = *(*int32)(unsafe.Add(a, _consts[15]))
	if cl != g {
		goto aM
	}
	cm = 0
	*(*int32)(unsafe.Add(a, _consts[16])) = cm
aM:
	cn = *(*int32)(unsafe.Add(a, _consts[17]))
	if cn != g {
		goto aN
	}
	co = 0
	*(*int32)(unsafe.Add(a, _consts[18])) = co
aN:
	cp = *(*int32)(unsafe.Add(a, _consts[19]))
	if cp != g {
		goto aO
	}
	cq = 0
	*(*int32)(unsafe.Add(a, _consts[20])) = cq
aO:
	cr = *(*int32)(unsafe.Add(a, _consts[21]))
	if cr != g {
		goto aP
	}
	cs = 0
	*(*int32)(unsafe.Add(a, _consts[22])) = cs
aP:
	ct = *(*int32)(unsafe.Add(a, _consts[23]))
	if ct != g {
		goto aQ
	}
	cu = 0
	*(*int32)(unsafe.Add(a, _consts[24])) = cu
aQ:
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = 4587366580439587226
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = aN
	*(*float64)(unsafe.Add(a, uint32(b)+3152)) = y
	goto x
aE:
	an = A & 255
	if an == 0 {
		goto l
	}
	dV = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = dW
	ce = Fn3700(m, b+400)
	a = m.M
	if ce != 0 {
		goto aH
	}
	goto l
aI:
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = 4587366580439587226
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = aN
	*(*float64)(unsafe.Add(a, uint32(b)+3152)) = y
	if ao&255 != 1 {
		goto x
	}
	s = base.F64_convert_i32_u(base.F64_gt(y, float64(0.05)))
	goto d
ae:
	ed = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = eg
	cQ = Fn3820(m, b+256, b+240)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	if 0 < cQ {
		goto g
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[6]))) = uint8(J)
	*(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[5]))) = V
	if uint32(base.I32_wrap_i64(J)) < 3 {
		goto g
	}
	Fn3743(m, l1)
	a = m.M
	goto g
af:
	eh = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ek
	cT = Fn3820(m, b+224, b+208)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	if 0 < cT {
		goto h
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[8]))) = uint8(K)
	*(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[7]))) = W
	if uint32(base.I32_wrap_i64(K)) < 3 {
		goto h
	}
	Fn3743(m, l1)
	a = m.M
	goto h
j:
	Fn3743(m, l1)
	a = m.M
	t = Q
	goto k
aj:
	et = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = eu
	bm = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[2])))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[3]))))
	if aq != 7 {
		goto aR
	}
	if base.I32_trunc_sat_f64_u(bm) == 0 {
		aZ = k
		goto y
	}
aR:
	bn = *(*float64)(unsafe.Add(a, uint32(l2)))
	aS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	ar = base.I32_wrap_i64(aS)
	u = bm
	B = aq
	O = k
	C = base.B2i32(k == 6)
z:
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = e
	w = base.I64_extend_i32_u(B) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = w
	ev = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ev
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = w
	Fn3826(m, b+3152, b+144, 148128, 1318688)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	aT = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = aT
	ew = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ex
	Fn3826(m, b+3152, b+128, 5712, 1318760)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	aV = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = aV
	if C&1 != 0 {
		l = O
		goto aS
	}
	cZ = 0
	as = Fn3694(m, cZ, 6)
	a = m.M
	c0 = *(*int32)(unsafe.Add(a, _consts[1]))
	at = as + c0
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(at))) = bt + 784
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = base.F64_convert_i32_u(as)
	l = 6
aS:
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = j
	ey = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ez
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = j
	eA = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = eB
	Fn581(m, b+3152, b+112, l1, b+96, b+80, b+64)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	if w != 1 {
		goto aT
	}
	if aS != 1 {
		goto e
	}
	if base.F64_ne(u, bn) != 0 {
		goto e
	}
m:
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[2]))) = 0
	aX = 37
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = aX
	c3 = 7
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[3]))) = uint8(c3)
	Q = l
	goto j
A:
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = e
	aw = base.I32_wrap_i64(P)
	if aw == 0 {
		goto al
	}
	eG = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b))) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = eJ
	Fn1569(m, b+3152, b+16, 5712, b, 1319984, 1)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = e
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[3]))) = uint8(P)
	*(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[2]))) = bo
	if uint32(aw) < 3 {
		t = l
		goto k
	}
	Q = l
	goto j
y:
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = e
	t = aZ
	goto k
aU:
	aZ = l
	goto y
e:
	bo = *(*float64)(unsafe.Add(a, uint32(b)+1008))
	P = int64(*(*uint32)(unsafe.Add(a, uint32(b)+1016)))
	if P != 7 {
		goto A
	}
	if base.I32_trunc_sat_f64_u(bo) != 0 {
		goto A
	}
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = e
	eV = *(*float64)(unsafe.Add(a, uint32(b)+992))
	*(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[2]))) = eV
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = 37
	aY = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[3]))) = uint8(aY)
	if uint32(base.I32_wrap_i64(aY)) < 3 {
		goto aV
	}
	Fn3743(m, l1)
	a = m.M
aV:
	X = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[2])))
	av = 1
	D = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[3]))))
	if D != 7 {
		u = X
		B = D
		O = l
		C = av
		goto z
	}
	if base.I32_trunc_sat_f64_u(X) != 0 {
		u = X
		B = D
		O = l
		C = av
		goto z
	}
	goto aU
aT:
	au = base.I32_wrap_i64(w)
	if au&127 != 67 {
		goto aW
	}
	if ar&-129 == 67 {
		goto aX
	}
aW:
	if au != ar {
		goto e
	}
	if base.I32_trunc_sat_f64_u(u) == base.I32_trunc_sat_f64_u(bn) {
		goto m
	}
	goto e
aX:
	eC = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = eF
	c2 = Fn3807(m, b+48, b+32)
	a = m.M
	if c2 == 0 {
		goto e
	}
	goto m
	goto m
}
func Fn307(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var u, bc, b, an, f, ao, g, d, h, i, j, K, ab, bd, be, bf int32
	var ap, ac, l, bg, bh, bi, aq, bj, bk, bl, bm, bn, bo, bp, bq, br int32
	var n, L, N, O, bs, R, bt, bu, bv, ar, as, bw, bx, at, ad, ae int32
	var P, au, by, bz, av, bA, aw, bB, ax, ay, S, T, U, V, W, X int32
	var az, af, bC, aA, bD, bE, aB, ag, ah, Q, aC, bF, bG, aD, bH, aE int32
	var bI, aF, aG, o, p, s, t, e, q, aH, bJ, bK, bL, bM, bN, bO int32
	var bP, aI, bQ, bR, bS, bT, bU, bV, v, B, w, x, C, y, bW, bX int32
	var bY, bZ, b0, D, E, F, G, H, I, b1, b2, b3, b4, b5, b6, b7 int32
	var b8, aJ, aK, ai, aL, aM, b9, aj, ca, cb, cc, cd, ce, cf, cg int32
	var k, ch, ci, cj, aN, aO, aP, ck, cl, cm, z, cn, co, cp, cq, Y float64
	var r, cr, aQ, aR, cs, ct, A, cu, J, cv, cw float64
	var c, cx, cy, cz, cA, aS, cB, cC, cD, cE, cF, cG, cH, aT, cI, cJ int64
	var cK, cL, cM, cN, cO, cP, aU, cQ, cR, cS, cT, cU, cV, cW, cX, ak int64
	var aV, aW, cY, cZ, aX, c0, c1, c2, c3, c4, c5, c6, al, am, Z, aY int64
	var aZ, c7, c8, a0, a1, c9, da, db, dc, dd, de, df, aa, dg, dh, di int64
	var dj, dk, dl, a2, dm, dn, a3, a4, do, dp, dq, dr, ds, dt, a5, a6 int64
	var a7, du, a8, a9, ba, bb, dv, dw, dx, dy, dz, dA, dB, dC, dD, dE int64
	var dF, dG, dH, dI, dJ, dK, dL, dM, dN, dO, dP, dQ, dR, dS, dT, dU int64
	var dV, dW, dX, dY, dZ int64
	_, _, _, _, _, _, _, _ = bx, by, bC, bE, bF, bR, bT, bU
	u = 0
	bc = m.G0
	b = bc - 5456
	m.G0 = b
	an = 33030144
	f = b + 1256
	ao = -1
	g = u
	d = u
	h = u
	i = u
	j = u
	k = float64(0)
	K = u
	ab = u
s:
	switch ao + -1 {
	case 0:
		S = g
		T = d
		U = h
		V = i
		W = j
		Y = k
		X = K
		az = ab
		goto f
	case 1:
		o = g
		p = d
		s = h
		t = i
		e = j
		r = k
		q = K
		aH = ab
		goto g
	default:
	}
	if uint32(an) <= uint32(b+1280) {
		goto h
	}
	bd = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(bd-(b+1280)) < 131073 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = K
	Fn1437(m, b+1280)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
h:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = c
	bf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+1180)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = c
	ch = *(*float64)(unsafe.Add(a, uint32(l5)))
	cx = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	cy = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = cz
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = K
	ap = 7
	Fn1521(m, b+1232, ap)
	a = m.M
	ac = *(*int32)(unsafe.Add(a, _consts[1]))
	ci = *(*float64)(unsafe.Add(a, uint32(b)+1232))
	l = ac + base.I32_trunc_sat_f64_u(ci)
	*(*int64)(unsafe.Add(a, uint32(l)+32)) = c
	*(*uint8)(unsafe.Add(a, uint32(l)+16)) = uint8(cx)
	*(*float64)(unsafe.Add(a, uint32(l)+24)) = ch
	*(*int64)(unsafe.Add(a, uint32(l)+40)) = c
	bg = 1793
	*(*uint16)(unsafe.Add(a, uint32(l)+17)) = uint16(bg)
	cj = *(*float64)(unsafe.Add(a, uint32(b)+1248))
	*(*float64)(unsafe.Add(a, uint32(l)+48)) = cj
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*uint8)(unsafe.Add(a, uint32(l)+19)) = uint8(cA)
	bh = 2
	*(*uint8)(unsafe.Add(a, uint32(l)+20)) = uint8(bh)
	bi = 1799
	*(*uint16)(unsafe.Add(a, uint32(l)+21)) = uint16(bi)
	*(*int64)(unsafe.Add(a, uint32(l)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(l)+64)) = c
	*(*int64)(unsafe.Add(a, uint32(l)+72)) = c
	*(*uint16)(unsafe.Add(a, uint32(l))) = uint16(ap)
	aq = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[40])))
	if aq != 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = f
	bj = Fn3794(m, 187600)
	a = m.M
	aS = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = aS
	*(*float64)(unsafe.Add(a, uint32(b)+1112)) = base.F64_convert_i32_u(bj)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = f
	cB = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = cD
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = aS
	Fn2030(m, b+1096, b+736, 1071656, b+720)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
u:
	cE = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = cF
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = f
	cG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = cH
	Fn297(m, b+3328, l1, b+704)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	aT = *(*int64)(unsafe.Add(a, uint32(b)+3336))
	if 1 < uint64(aT+-1) {
		goto v
	}
	aN = *(*float64)(unsafe.Add(a, uint32(b)+3328))
	aO = float64(0)
	if base.F64_gt(aN, aO)|base.F64_lt(aN, aO) == 1 {
		goto i
	}
j:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = f
	cO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = cP
	Fn3826(m, b+1064, b+640, 146928, 1392920)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	aU = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = aU
	aP = *(*float64)(unsafe.Add(a, uint32(b)+1064))
	*(*float64)(unsafe.Add(a, uint32(b)+1216)) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = f
	cQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = cR
	Fn3826(m, b+1048, b+624, 147208, 1392992)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	cS = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	if cS != 1 {
		goto b
	}
	ck = *(*float64)(unsafe.Add(a, uint32(b)+1048))
	if base.F64_ne(ck, float64(0)) != 0 {
		goto b
	}
	if base.I32_wrap_i64(aU) != 7 {
		goto w
	}
	if base.I32_trunc_sat_f64_u(aP) == 0 {
		goto x
	}
w:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = f
	cT = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = cU
	Fn3826(m, b+1248, b+608, 147208, 1393064)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	cV = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	if cV != 1 {
		goto b
	}
	cl = *(*float64)(unsafe.Add(a, uint32(b)+1248))
	if base.F64_ne(cl, float64(0)) != 0 {
		goto b
	}
x:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = f
	cW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = cX
	Fn3826(m, b+1032, b+592, 157120, 1393136)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = ak
	aV = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = ak
	if base.I32_wrap_i64(ak) != 7 {
		goto y
	}
	cm = *(*float64)(unsafe.Add(a, uint32(b)+1216))
	if base.I32_trunc_sat_f64_u(cm) == 0 {
		goto b
	}
y:
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = 37
	z = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+1248)) = z
	n = ac + l1
	aW = int64(*(*uint8)(unsafe.Add(a, uint32(n)+912)))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = aW
	cn = *(*float64)(unsafe.Add(a, uint32(n)+904))
	*(*float64)(unsafe.Add(a, uint32(b)+1232)) = cn
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = f
	L = b + 1240
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = n
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = z
	N = n + 912
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = N
	O = n + 904
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = O
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aW
	cY = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = cY
	Fn3826(m, b+1016, b+576, 85736, 1393208)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1248)) = z
	co = *(*float64)(unsafe.Add(a, uint32(b)+1016))
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	aX = int64(*(*uint8)(unsafe.Add(a, uint32(n)+912)))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = aX
	cp = *(*float64)(unsafe.Add(a, uint32(n)+904))
	*(*float64)(unsafe.Add(a, uint32(b)+1232)) = cp
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = cZ
	*(*float64)(unsafe.Add(a, uint32(b)+1200)) = co
	c0 = int64(*(*uint8)(unsafe.Add(a, uint32(n)+uint32(_consts[41]))))
	cq = *(*float64)(unsafe.Add(a, uint32(n)+uint32(_consts[42])))
	*(*float64)(unsafe.Add(a, uint32(b)+1184)) = cq
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = c0
	R = b + 1192
	if aX != 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = n
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = f
	Fn3714(m, 42, 85048)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
k:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	m.G0 = b + 5456
	return
A:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	goto d
B:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto d
l:
	goto B
a:
	b8 = int32(m.ExcTag)
	dZ = int64(m.ExcVals[0])
	m.ExcPending = 0
	if b8 == 0 {
		goto C
	}
	m.ExcPending = 1
D:
	return
m:
	if uint32(an) <= uint32(b+3360) {
		goto n
	}
	b1 = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(b1-(b+3360)) < 131073 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = H
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = I
	Fn1437(m, b+3360)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
n:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = H
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = I
	dD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = dK
	Fn894(m, b+3344, l1, b+160, b+144, b+128, b+112)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = H
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = I
	dL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dM
	Fn471(m, l4, l1, b+96)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if b5 != 7 {
		goto E
	}
	cv = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.I32_trunc_sat_f64_u(cv) == 0 {
		goto l
	}
E:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = H
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = I
	dN = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dS
	Fn300(m, b+776, l1, b+80, b+64, b+48)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = H
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = I
	dT = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b))) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dY
	Fn305(m, b+760, l1, b+32, b+16, b)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	goto A
b:
	D = g
	E = d
	F = h
	G = i
	H = j
	J = k
	I = f
	goto m
e:
	*(*int64)(unsafe.Add(a, uint32(y))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1248)) = A
	bb = int64(*(*uint8)(unsafe.Add(a, uint32(w))))
	*(*int64)(unsafe.Add(a, uint32(v))) = bb
	cu = *(*float64)(unsafe.Add(a, uint32(x)))
	*(*float64)(unsafe.Add(a, uint32(b)+1232)) = cu
	if bb != 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = C
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = y
	Fn3714(m, 42, 85048)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	goto k
c:
	bU = 0
	bV = *(*int32)(unsafe.Add(a, _consts[43]))
	*(*int32)(unsafe.Add(a, _consts[43])) = bV + -2
	v = o
	B = p
	w = s
	x = t
	C = e
	A = r
	y = q
	goto e
G:
	bT = 0
	*(*int32)(unsafe.Add(a, _consts[43])) = af + -1
	a9 = *(*int64)(unsafe.Add(a, _consts[44]))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = a9
	ba = *(*int64)(unsafe.Add(a, _consts[45]))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+1180)) = 1
	v = S
	B = T
	w = U
	x = V
	C = W
	A = Y
	y = X
	goto e
g:
	if aH != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = e
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = q
	c5 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = c6
	Fn3826(m, b+984, b+528, 157144, 1393352)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = am
	Z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = t
	aY = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = e
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = q
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = am
	c7 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = c8
	Fn2479(m, b+1128, b+512, b+496, b+480, b+464)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	a0 = 2
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = a0
	a1 = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = e
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = q
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = da
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = a0
	Fn1569(m, b+936, b+448, 187392, b+432, 1071728, 1)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = e
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = q
	db = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = de
	Fn1569(m, b+920, b+416, 187416, b+400, 1071800, 1)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(q))) = 37
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = e
	df = int64(*(*uint8)(unsafe.Add(a, uint32(e)+2592)))
	*(*int64)(unsafe.Add(a, uint32(o))) = df
	*(*float64)(unsafe.Add(a, uint32(b)+1248)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = q
	cr = *(*float64)(unsafe.Add(a, uint32(e)+2584))
	*(*float64)(unsafe.Add(a, uint32(b)+1232)) = cr
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = r
	aa = 0
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = aa
	dg = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = dh
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aa
	di = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = dl
	Fn2479(m, b+904, b+384, b+368, b+352, b+336)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+912))
	if 1 < uint64(a2+-1) {
		goto H
	}
	aQ = *(*float64)(unsafe.Add(a, uint32(b)+904))
	aR = float64(0)
	if base.F64_gt(aQ, aR)|base.F64_lt(aQ, aR) == 1 {
		goto o
	}
	goto c
f:
	af = *(*int32)(unsafe.Add(a, _consts[43]))
	if az != 0 {
		goto G
	}
	bC = 0
	aA = af + 1
	*(*int32)(unsafe.Add(a, _consts[43])) = aA
	bD = *(*int32)(unsafe.Add(a, _consts[46]))
	if af < bD {
		aE = aA
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = W
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = X
	bE = 0
	aB = *(*int32)(unsafe.Add(a, _consts[43]))
	ag = *(*int32)(unsafe.Add(a, _consts[46]))
	if aB <= ag {
		aC = ag
		goto I
	}
	ah = ag
J:
	if ah != 0 {
		goto K
	}
	Q = 8
L:
	if Q < aB {
		ah = Q
		goto J
	}
	*(*int32)(unsafe.Add(a, _consts[46])) = Q
	aC = Q
I:
	bF = 0
	bG = *(*int32)(unsafe.Add(a, _consts[47]))
	aD = Fn1433(m, bG, aC*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[47])) = aD
	if aD != 0 {
		goto M
	}
	Fn2099(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	*(*uint16)(unsafe.Add(a, uint32(l)+6)) = uint16(aq)
	goto u
i:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = f
	cK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = cN
	Fn304(m, b+1080, l1, b+672, b+656)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	goto l
v:
	if aT == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = j
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = f
	cI = *(*int64)(unsafe.Add(a, uint32(b)+3336))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+3328))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = cJ
	bm = Fn3700(m, b+688)
	a = m.M
	if bm == 0 {
		goto j
	}
	goto i
z:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = n
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = f
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = c4
	Fn1569(m, b+1000, b+560, 85736, b+544, 1393280, 1)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	bv = 0
	ar = *(*int32)(unsafe.Add(a, _consts[43]))
	as = ar + 1
	*(*int32)(unsafe.Add(a, _consts[43])) = as
	*(*int32)(unsafe.Add(a, uint32(b)+1180)) = bv
	bw = *(*int32)(unsafe.Add(a, _consts[46]))
	if ar < bw {
		aw = as
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = n
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = f
	bx = 0
	at = *(*int32)(unsafe.Add(a, _consts[43]))
	ad = *(*int32)(unsafe.Add(a, _consts[46]))
	if at <= ad {
		au = ad
		goto N
	}
	ae = ad
O:
	if ae != 0 {
		goto P
	}
	P = 8
Q:
	if P < at {
		ae = P
		goto O
	}
	*(*int32)(unsafe.Add(a, _consts[46])) = P
	au = P
N:
	by = 0
	bz = *(*int32)(unsafe.Add(a, _consts[47]))
	av = Fn1433(m, bz, au*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[47])) = av
	if av != 0 {
		goto R
	}
	Fn2099(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	bB = *(*int32)(unsafe.Add(a, _consts[47]))
	ax = bB + aw*164 + -164
	ay = b + 756
	if ay == 0 {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(ax)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(ax))) = ay
	S = L
	T = R
	U = N
	V = O
	W = n
	Y = z
	X = f
	az = 0
	goto f
R:
	bA = *(*int32)(unsafe.Add(a, _consts[43]))
	aw = bA
	goto q
P:
	P = ae << 1
	goto Q
S:
	base.Wasm_trap_unreachable()
	for {
	}
p:
	bI = *(*int32)(unsafe.Add(a, _consts[47]))
	aF = bI + aE*164 + -164
	aG = b + 756
	if aG == 0 {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(aF)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(aF))) = aG
	o = S
	p = T
	s = U
	t = V
	e = W
	r = Y
	q = X
	aH = 0
	goto g
M:
	bH = *(*int32)(unsafe.Add(a, _consts[43]))
	aE = bH
	goto p
K:
	Q = ah << 1
	goto L
T:
	base.Wasm_trap_unreachable()
	for {
	}
o:
	a3 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = a3
	a4 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = e
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = q
	do = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	dr = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = dr
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = dq
	ds = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = dt
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = a4
	Fn894(m, b+856, l1, b+304, b+288, b+272, b+256)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	a5 = 7
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = a5
	a6 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = t
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = e
	a7 = int64(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[48]))))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = a7
	cs = *(*float64)(unsafe.Add(a, uint32(e)+uint32(_consts[49])))
	*(*float64)(unsafe.Add(a, uint32(b)+824)) = cs
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = a6
	du = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = du
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = a7
	aI = Fn3824(m, b+240, b+224)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(p))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+1184)) = base.F64_convert_i32_s(aI)
	if aI == 0 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = e
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = q
	Fn960(m, b+1184, l1)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
U:
	bR = 0
	bS = *(*int32)(unsafe.Add(a, _consts[43]))
	*(*int32)(unsafe.Add(a, _consts[43])) = bS + -2
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = 0
	a8 = 2
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = a8
	ct = *(*float64)(unsafe.Add(a, uint32(b)+984))
	*(*float64)(unsafe.Add(a, uint32(b)+1160)) = ct
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = a8
	*(*int32)(unsafe.Add(a, uint32(b)+1180)) = 2
	v = o
	B = p
	w = s
	x = t
	C = e
	A = r
	y = q
	goto e
H:
	if a2 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = e
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = q
	dm = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = dn
	bO = Fn3700(m, b+320)
	a = m.M
	if bO == 0 {
		goto c
	}
	goto o
F:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = C
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = y
	dv = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = dy
	Fn1569(m, b+792, b+208, 85736, b+192, 1393424, 1)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	bY = *(*int32)(unsafe.Add(a, uint32(b)+1180))
	if bY != 1 {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = C
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = y
	dz = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = dA
	Fn3712(m, b+176)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	goto k
V:
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+1180))
	if b0 != 2 {
		D = v
		E = B
		F = w
		G = x
		H = C
		J = A
		I = y
		goto m
	}
	dB = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dC
	goto d
C:
	aJ = int32(dZ)
	m.G0 = b
	aK = *(*int32)(unsafe.Add(a, uint32(aJ+4)))
	ai = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = b + 756
	aM = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	if aM == 0 {
		goto r
	}
	if aL == 0 {
		goto r
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if b9 == aL {
		goto W
	}
	aj = 0
X:
	if aj != 0 {
		ca = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
		cw = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
		cb = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
		cc = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
		cd = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
		ce = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
		cf = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
		ao = aj
		g = ce
		d = cf
		h = cd
		i = cc
		j = cb
		k = cw
		K = ca
		ab = aK
		goto s
	}
	Fn21(m, ai, aK)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto D
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	base.Wasm_trap_unreachable()
	for {
	}
W:
	aj = aM
	goto X
}
func Fn332(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var x, b, y, z, A, B, g, h, C, i, j, k, D, l, n, E int32
	var F, G, H int32
	var o, I, J, K, L, N, O, P, Q, R, S, T, U, V, W, X int64
	var Y, Z, aa, ab, p, q, r int64
	var s, d, t, e, u, ac, c, v, f, w, ad float64
	x = m.G0
	b = x - 2256
	m.G0 = b
	if 33030144 <= uint32(b+208) {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(y-(b+208)) < 131073 {
		goto b
	}
	Fn1437(m, b+208)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
b:
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = o
	I = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = J
	Fn3826(m, b+192, b+112, 147848, 1508048)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, _consts[1]))
	g = B + l1
	s = *(*float64)(unsafe.Add(a, uint32(g)+uint32(_consts[50])))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = s
	h = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[51]))))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = base.I64_extend_i32_u(h) & 255
	K = *(*int64)(unsafe.Add(a, uint32(b)+200))
	if K == 1 {
		i = b + 192
		goto d
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = N
	Fn1533(m, b+144, b+96)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	i = b + 144
d:
	d = *(*float64)(unsafe.Add(a, uint32(i)))
	if base.F64_lt(base.F64_abs(d), float64(9.223372036854776e+18)) == 0 {
		goto e
	}
	k = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(d))
f:
	if h&255 == 1 {
		c = s
		goto g
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = P
	Fn1533(m, b+128, b+80)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	ac = *(*float64)(unsafe.Add(a, uint32(b)+128))
	c = ac
g:
	if base.F64_lt(base.F64_abs(c), float64(9.223372036854776e+18)) == 0 {
		goto h
	}
	n = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(c))
i:
	if n&k == 0 {
		goto c
	}
	Q = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = R
	Fn3826(m, b+160, b+64, 145080, 1508120)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l2))) = T
j:
	F = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if F != 7 {
		goto k
	}
	ad = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(ad) == 0 {
		goto c
	}
k:
	U = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Z
	Fn333(m, b+144, l1, b+48, b+32, b+16)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	aa = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ab
	Fn3826(m, b+144, b, 148128, 1508192)
	a = m.M
	H = m.ExcPending
	if H == 0 {
		p = *(*int64)(unsafe.Add(a, uint32(b)+152))
		*(*int64)(unsafe.Add(a, uint32(b)+168)) = p
		q = *(*int64)(unsafe.Add(a, uint32(b)+144))
		*(*int64)(unsafe.Add(a, uint32(b)+160)) = q
		*(*int64)(unsafe.Add(a, uint32(l2)+8)) = p
		*(*int64)(unsafe.Add(a, uint32(l2))) = q
		goto j
	}
a:
	return
e:
	if 9218868437227405311 < base.I64_reinterpret_f64(d)&9223372036854775807 {
		j = 0
		goto l
	}
	t = float64(4.294967296e+09)
	e = base.F64_copysign(base.F64_sub(d, base.F64_mul(base.F64_trunc(base.F64_mul(d, float64(2.3283064365386963e-10))), t)), d)
	if base.F64_lt(e, float64(0)) != 0 {
		goto m
	}
	u = e
n:
	j = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(u))
l:
	k = j
	goto f
m:
	u = base.F64_add(e, t)
	goto n
h:
	if 9218868437227405311 < base.I64_reinterpret_f64(c)&9223372036854775807 {
		l = 0
		goto o
	}
	v = float64(4.294967296e+09)
	f = base.F64_copysign(base.F64_sub(c, base.F64_mul(base.F64_trunc(base.F64_mul(c, float64(2.3283064365386963e-10))), v)), c)
	if base.F64_lt(f, float64(0)) != 0 {
		goto p
	}
	w = f
q:
	l = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(w))
o:
	n = l
	goto i
p:
	w = base.F64_add(f, v)
	goto q
c:
	r = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = r
	*(*int64)(unsafe.Add(a, uint32(l0))) = r
	m.G0 = b + 2256
	return
}
func Fn333(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var a7, b, a8, a9, ba, s, h, bb, bc, bd, be, bf, bg, bh, bi, bj int32
	var bk, t, G, bl, H, I, J, bm, K, L, N, bn, bo, bp, bq, br int32
	var bs, bt, O, P, Q, bu, bv, bw, bx, by, bz, R, S, bA, T, U int32
	var V, bB, W, X, Y, bC, bD, Z, aa, ab, bE, bF, bG, bH, bI, bJ int32
	var bK, bL, i, u, bM, bN, bO, bP, bQ, bR, bS, d, ac, bT, ad, ae int32
	var af, bU, ag, ah, bV, bW, bX, bY, bZ, ai, b0, b1, b2, b3, b4, j int32
	var aj, b5, b6, b7, b8 int32
	var c, b9, ca, ak, al, cb, cc, am, an, cd, ce, ao, cf, cg, ch, ci int64
	var cj, ck, cl, cm, cn, co, cp, cq, cr, cs, ct, cu, cv, cw, cx, cy int64
	var cz, cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO int64
	var cP, cQ, cR, cS, ap, cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3 int64
	var c4, c5, c6, c7, c8, c9, da, db, dc, dd, de, df, aq, dg, dh, di int64
	var dj, dk, dl, dm, dn, ar, as, do, dp, dq, dr, at, au, ds, dt, du int64
	var dv, av, aw, dw, dx, dy, dz, dA, dB, dC, dD, dE, dF, dG, dH, dI int64
	var dJ, dK, dL, dM, dN, dO, dP, dQ, dR, dS, dT, dU, dV, dW, v, dX int64
	var dY, dZ, d0, d1, w, ax, ay, az, d2, d3, aA, aB, aC, d4, aD, k int64
	var aE, aF, aG, aH, d5, d6, d7, d8, d9, ea, eb, ec, ed, ee, ef, aI int64
	var eg, eh, ei, ej, ek, el, aJ, em, en, eo, ep, eq, er, aK int64
	var r, aL, l, aM, x, aN, es, e, aO, y, aP, et, eu, n, aQ, z float64
	var aR, ev, aS, o, aT, A, aU, ew, f, aV, B, aW, p, aX, C, aY float64
	var ex, aZ, a0, a1, q, a2, D, a3, ey, g, a4, E, a5, ez, a6, eA float64
	var eB, eC, F, eD, eE float64
	_, _ = bb, bc
	a7 = m.G0
	b = a7 - 3712
	m.G0 = b
	if 33030144 <= uint32(b+1664) {
		goto f
	}
	a8 = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(a8-(b+1664)) < 131073 {
		goto f
	}
	Fn1437(m, b+1664)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
f:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = c
	b9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = ca
	Fn3826(m, b+1648, b+1248, 86328, 1507976)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	r = *(*float64)(unsafe.Add(a, uint32(b)+1648))
	ak = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	if ak != 1 {
		goto k
	}
	if base.F64_eq(r, float64(26)) != 0 {
		goto g
	}
	if base.F64_eq(r, float64(5)) != 0 {
		goto h
	}
	if base.F64_eq(r, float64(3)) != 0 {
		goto d
	}
	if base.F64_ne(r, float64(4)) != 0 {
		goto e
	}
d:
	aI = 37
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = aI
	F = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+1632)) = F
	b4 = *(*int32)(unsafe.Add(a, _consts[1]))
	j = b4 + l1
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[52]))))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = aI
	eD = *(*float64)(unsafe.Add(a, uint32(j)+uint32(_consts[53])))
	*(*float64)(unsafe.Add(a, uint32(b)+1632)) = F
	eg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = eh
	Fn3826(m, b+1616, b+544, 146200, 1514888)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	ei = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = ej
	Fn3826(m, b+1600, b+528, 95008, 1514960)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	ek = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = el
	Fn335(m, b+1584, b+512)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	eE = *(*float64)(unsafe.Add(a, uint32(b)+1584))
	*(*float64)(unsafe.Add(a, uint32(j)+uint32(_consts[53]))) = eE
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[52]))) = uint8(aJ)
	if uint32(base.I32_wrap_i64(aJ)) < 3 {
		goto l
	}
	Fn3743(m, l1)
	a = m.M
l:
	em = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = em
	en = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = er
	Fn332(m, b+1424, l1, b+496, b+480, b+464)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1632)) = F
	*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[52]))) = uint8(aj)
	*(*float64)(unsafe.Add(a, uint32(j)+uint32(_consts[53]))) = eD
	if uint32(aj&255) < 3 {
		goto b
	}
	Fn3743(m, l1)
	a = m.M
b:
	aK = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aK
	*(*int64)(unsafe.Add(a, uint32(l0))) = aK
	m.G0 = b + 3712
	return
a:
	return
m:
	bP = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bP != 9 {
		goto n
	}
	dK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = dL
	Fn2006(m, b+1632, b+912)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
o:
	bS = *(*int32)(unsafe.Add(a, _consts[1]))
	d = bS + l1
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[51]))))
	a1 = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[50])))
	*(*float64)(unsafe.Add(a, uint32(b)+1600)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = base.I64_extend_i32_u(ac) & 255
	dO = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	if dO == 1 {
		ad = b + 1632
		goto p
	}
	dP = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = dQ
	Fn1533(m, b+1424, b+896)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	ad = b + 1424
p:
	q = *(*float64)(unsafe.Add(a, uint32(ad)))
	if base.F64_lt(base.F64_abs(q), float64(9.223372036854776e+18)) == 0 {
		goto q
	}
	af = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(q))
r:
	if ac&255 == 1 {
		g = a1
		goto s
	}
	dR = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = dS
	Fn1533(m, b+1408, b+880)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	ey = *(*float64)(unsafe.Add(a, uint32(b)+1408))
	g = ey
s:
	if base.F64_lt(base.F64_abs(g), float64(9.223372036854776e+18)) == 0 {
		goto t
	}
	ah = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(g))
u:
	if ah&af == 0 {
		goto c
	}
	dT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = dU
	Fn3826(m, b+1584, b+864, 158616, 1515320)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	dV = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = dW
	Fn3826(m, b+1568, b+848, 368, 1515392)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = v
	dX = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = dX
	if v == 0 {
		goto c
	}
	if v != 7 {
		goto v
	}
	ez = *(*float64)(unsafe.Add(a, uint32(b)+1488))
	if base.I32_trunc_sat_f64_u(ez) == 0 {
		goto c
	}
v:
	dY = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = dZ
	bX = Fn3806(m, b+832, 161216, 4)
	a = m.M
	if bX != 0 {
		goto c
	}
	d0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = d1
	Fn3826(m, b+1424, b+816, 146200, 1515464)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = w
	ax = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = ax
	if base.I32_wrap_i64(w) == 0 {
		goto w
	}
	ay = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = ay
	az = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = az
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = d3
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = az
	Fn1569(m, b+1424, b+800, 176320, b+784, 1515536, 1)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	a6 = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+1584)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = 37
	eA = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[54])))
	*(*float64)(unsafe.Add(a, uint32(b)+1312)) = eA
	aA = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = aA
	aB = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = aB
	aC = int64(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[55]))))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = aC
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = d4
	ai = Fn3824(m, b+768, b+752)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+1568)) = base.F64_convert_i32_s(ai)
	if ai == 0 {
		goto i
	}
	aD = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = aD
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = k
	aE = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = k
	aF = 4679804062302994432
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = k
	Fn1522(m, b+1552, b+736, b+720, b+704)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	eB = *(*float64)(unsafe.Add(a, uint32(b)+1552))
	*(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[54]))) = eB
	aG = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[55]))) = uint8(aG)
	if uint32(base.I32_wrap_i64(aG)) < 3 {
		goto i
	}
	Fn3743(m, l1)
	a = m.M
i:
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1584)) = a6
	aH = int64(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[55]))))
	eC = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[54])))
	*(*float64)(unsafe.Add(a, uint32(b)+1568)) = eC
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aH
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = d9
	Fn2494(m, b+1424, b+688, b+672, b+656)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
c:
	ea = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = ef
	Fn332(m, b+1424, l1, b+640, b+624, b+608)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	goto b
x:
	dm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = dn
	Fn3826(m, b+1632, b+1200, 148144, 1515032)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	ar = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = ar
	as = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = ar
	do = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = dp
	bG = Fn3824(m, b+1184, b+1168)
	a = m.M
	if bG == 0 {
		goto b
	}
	dq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = dr
	Fn3826(m, b+1600, b+1152, 146928, 1515104)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	at = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = at
	au = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = at
	ds = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = dt
	bI = Fn3824(m, b+1136, b+1120)
	a = m.M
	if bI != 0 {
		goto j
	}
	du = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = dv
	Fn3826(m, b+1584, b+1104, 148144, 1515176)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	av = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = av
	aw = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = av
	dw = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = dx
	bK = Fn3824(m, b+1088, b+1072)
	a = m.M
	if bK != 0 {
		goto j
	}
	aZ = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+1568)) = aZ
	bL = *(*int32)(unsafe.Add(a, _consts[1]))
	i = bL + l1
	a0 = *(*float64)(unsafe.Add(a, uint32(i)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[50]))) = 4715268809856909312
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = 37
	u = int32(*(*uint8)(unsafe.Add(a, uint32(i)+uint32(_consts[51]))))
	bM = 1
	*(*uint8)(unsafe.Add(a, uint32(i)+uint32(_consts[51]))) = uint8(bM)
	*(*float64)(unsafe.Add(a, uint32(b)+1488)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = base.I64_extend_i32_u(u)
	dy = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = dD
	Fn332(m, b+1424, l1, b+1008, b+992, b+976)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1552)) = aZ
	*(*uint8)(unsafe.Add(a, uint32(i)+uint32(_consts[51]))) = uint8(u)
	*(*float64)(unsafe.Add(a, uint32(i)+uint32(_consts[50]))) = a0
	if uint32(u) < 3 {
		goto b
	}
	Fn3743(m, l1)
	a = m.M
	goto b
h:
	cZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = c4
	Fn332(m, b+1424, l1, b+448, b+432, b+416)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	bw = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bw != 9 {
		goto y
	}
	c5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = c6
	Fn2006(m, b+1632, b+384)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
z:
	bz = *(*int32)(unsafe.Add(a, _consts[1]))
	R = bz + l1
	S = int32(*(*uint8)(unsafe.Add(a, uint32(R)+uint32(_consts[51]))))
	aS = *(*float64)(unsafe.Add(a, uint32(R)+uint32(_consts[50])))
	*(*float64)(unsafe.Add(a, uint32(b)+1600)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = base.I64_extend_i32_u(S) & 255
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	if c9 == 1 {
		T = b + 1632
		goto A
	}
	da = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = db
	Fn1533(m, b+1424, b+368)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	T = b + 1424
A:
	o = *(*float64)(unsafe.Add(a, uint32(T)))
	if base.F64_lt(base.F64_abs(o), float64(9.223372036854776e+18)) == 0 {
		goto B
	}
	V = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(o))
C:
	if S&255 == 1 {
		f = aS
		goto D
	}
	dc = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = dd
	Fn1533(m, b+1408, b+352)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	ew = *(*float64)(unsafe.Add(a, uint32(b)+1408))
	f = ew
D:
	if base.F64_lt(base.F64_abs(f), float64(9.223372036854776e+18)) == 0 {
		goto E
	}
	X = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(f))
F:
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = 1
	Y = X & V
	*(*float64)(unsafe.Add(a, uint32(b)+1584)) = base.F64_convert_i32_s(Y)
	if Y == 0 {
		goto b
	}
	de = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = de
	df = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = df
	Fn3826(m, b+1568, b+336, 146200, 1514816)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	aq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if aq == 1 {
		Z = l3
		goto G
	}
	dg = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = dh
	Fn1533(m, b+1424, b+320)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	Z = b + 1424
G:
	p = *(*float64)(unsafe.Add(a, uint32(Z)))
	if base.F64_lt(base.F64_abs(p), float64(9.223372036854776e+18)) == 0 {
		goto H
	}
	ab = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(p))
I:
	if aq != 1 {
		goto b
	}
	ex = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.F64_ne(ex, base.F64_convert_i32_u(ab&335544128)) != 0 {
		goto b
	}
	di = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = dl
	Fn1270(m, b+1424, l1, b+304, b+288)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	goto b
g:
	cl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cq
	Fn332(m, b+1424, l1, b+272, b+256, b+240)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	bh = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bh != 9 {
		goto J
	}
	cr = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cs
	Fn2006(m, b+1632, b+208)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
K:
	bk = *(*int32)(unsafe.Add(a, _consts[1]))
	t = bk + l1
	G = int32(*(*uint8)(unsafe.Add(a, uint32(t)+uint32(_consts[51]))))
	aL = *(*float64)(unsafe.Add(a, uint32(t)+uint32(_consts[50])))
	*(*float64)(unsafe.Add(a, uint32(b)+1600)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = base.I64_extend_i32_u(G) & 255
	cv = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	if cv == 1 {
		H = b + 1632
		goto L
	}
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cx
	Fn1533(m, b+1424, b+192)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	H = b + 1424
L:
	l = *(*float64)(unsafe.Add(a, uint32(H)))
	if base.F64_lt(base.F64_abs(l), float64(9.223372036854776e+18)) == 0 {
		goto M
	}
	J = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(l))
N:
	if G&255 == 1 {
		e = aL
		goto O
	}
	cy = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cz
	Fn1533(m, b+1408, b+176)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	es = *(*float64)(unsafe.Add(a, uint32(b)+1408))
	e = es
O:
	if base.F64_lt(base.F64_abs(e), float64(9.223372036854776e+18)) == 0 {
		goto P
	}
	L = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(e))
Q:
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = 1
	N = L & J
	*(*float64)(unsafe.Add(a, uint32(b)+1584)) = base.F64_convert_i32_s(N)
	if N == 0 {
		goto b
	}
	cA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cB
	Fn3826(m, b+1568, b+160, 148144, 1508336)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	bo = *(*int32)(unsafe.Add(a, uint32(b)+1576))
	if bo != 7 {
		goto R
	}
	et = *(*float64)(unsafe.Add(a, uint32(b)+1568))
	if base.I32_trunc_sat_f64_u(et) == 0 {
		goto S
	}
R:
	cC = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = cD
	cE = int64(*(*uint8)(unsafe.Add(a, uint32(t)+uint32(_consts[52]))))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = cE
	eu = *(*float64)(unsafe.Add(a, uint32(t)+uint32(_consts[53])))
	*(*float64)(unsafe.Add(a, uint32(b)+1536)) = eu
	cF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cG
	Fn3826(m, b+1520, b+144, 148144, 1513664)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	cH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cI
	Fn3826(m, b+1504, b+128, 158616, 1513736)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	cJ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cQ
	Fn334(m, b+1424, l1, b+112, b+96, b+80, b+64)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	goto b
e:
	al = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = al
	cb = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = cc
	am = 4626885667169763328
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = al
	bd = Fn3824(m, b+1232, b+1216)
	a = m.M
	if bd != 0 {
		goto x
	}
	an = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = an
	cd = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = ce
	ao = 4629137466983448576
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = an
	be = Fn3824(m, b+960, b+944)
	a = m.M
	if be != 0 {
		goto m
	}
	cf = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ck
	Fn332(m, b+1424, l1, b+592, b+576, b+560)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	goto b
k:
	s = base.I32_trunc_sat_f64_u(r)
	h = base.I32_wrap_i64(ak)
	bb = base.B2i32(h != 1)
	if h != 1 {
		goto T
	}
	if s == 26 {
		goto g
	}
T:
	if h != 1 {
		goto U
	}
	if s == 5 {
		goto h
	}
U:
	bc = base.B2i32(h != 1)
	if h != 1 {
		goto V
	}
	if s == 3 {
		goto d
	}
V:
	if h != 1 {
		goto e
	}
	if s == 4 {
		goto d
	}
	goto e
J:
	ct = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cu
	Fn3826(m, b+1632, b+224, 48512, 1508264)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	goto K
M:
	if 9218868437227405311 < base.I64_reinterpret_f64(l)&9223372036854775807 {
		I = 0
		goto W
	}
	aM = float64(4.294967296e+09)
	x = base.F64_copysign(base.F64_sub(l, base.F64_mul(base.F64_trunc(base.F64_mul(l, float64(2.3283064365386963e-10))), aM)), l)
	if base.F64_lt(x, float64(0)) != 0 {
		goto X
	}
	aN = x
Y:
	I = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aN))
W:
	J = I
	goto N
X:
	aN = base.F64_add(x, aM)
	goto Y
P:
	if 9218868437227405311 < base.I64_reinterpret_f64(e)&9223372036854775807 {
		K = 0
		goto Z
	}
	aO = float64(4.294967296e+09)
	y = base.F64_copysign(base.F64_sub(e, base.F64_mul(base.F64_trunc(base.F64_mul(e, float64(2.3283064365386963e-10))), aO)), e)
	if base.F64_lt(y, float64(0)) != 0 {
		goto aa
	}
	aP = y
ab:
	K = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aP))
Z:
	L = K
	goto Q
aa:
	aP = base.F64_add(y, aO)
	goto ab
S:
	cR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cS
	Fn3826(m, b+1552, b+48, 146200, 1513808)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	ap = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if ap == 1 {
		O = l3
		goto ac
	}
	cT = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cU
	Fn1533(m, b+1424, b+32)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	O = b + 1424
ac:
	n = *(*float64)(unsafe.Add(a, uint32(O)))
	if base.F64_lt(base.F64_abs(n), float64(9.223372036854776e+18)) == 0 {
		goto ad
	}
	Q = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(n))
ae:
	if ap != 1 {
		goto b
	}
	ev = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.F64_ne(ev, base.F64_convert_i32_u(Q&335544128)) != 0 {
		goto b
	}
	cV = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b))) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cY
	Fn1270(m, b+1424, l1, b+16, b)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	goto b
ad:
	if 9218868437227405311 < base.I64_reinterpret_f64(n)&9223372036854775807 {
		P = 0
		goto af
	}
	aQ = float64(4.294967296e+09)
	z = base.F64_copysign(base.F64_sub(n, base.F64_mul(base.F64_trunc(base.F64_mul(n, float64(2.3283064365386963e-10))), aQ)), n)
	if base.F64_lt(z, float64(0)) != 0 {
		goto ag
	}
	aR = z
ah:
	P = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aR))
af:
	Q = P
	goto ae
ag:
	aR = base.F64_add(z, aQ)
	goto ah
y:
	c7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = c8
	Fn3826(m, b+1632, b+400, 48512, 1514744)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	goto z
B:
	if 9218868437227405311 < base.I64_reinterpret_f64(o)&9223372036854775807 {
		U = 0
		goto ai
	}
	aT = float64(4.294967296e+09)
	A = base.F64_copysign(base.F64_sub(o, base.F64_mul(base.F64_trunc(base.F64_mul(o, float64(2.3283064365386963e-10))), aT)), o)
	if base.F64_lt(A, float64(0)) != 0 {
		goto aj
	}
	aU = A
ak:
	U = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aU))
ai:
	V = U
	goto C
aj:
	aU = base.F64_add(A, aT)
	goto ak
E:
	if 9218868437227405311 < base.I64_reinterpret_f64(f)&9223372036854775807 {
		W = 0
		goto al
	}
	aV = float64(4.294967296e+09)
	B = base.F64_copysign(base.F64_sub(f, base.F64_mul(base.F64_trunc(base.F64_mul(f, float64(2.3283064365386963e-10))), aV)), f)
	if base.F64_lt(B, float64(0)) != 0 {
		goto am
	}
	aW = B
an:
	W = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aW))
al:
	X = W
	goto F
am:
	aW = base.F64_add(B, aV)
	goto an
H:
	if 9218868437227405311 < base.I64_reinterpret_f64(p)&9223372036854775807 {
		aa = 0
		goto ao
	}
	aX = float64(4.294967296e+09)
	C = base.F64_copysign(base.F64_sub(p, base.F64_mul(base.F64_trunc(base.F64_mul(p, float64(2.3283064365386963e-10))), aX)), p)
	if base.F64_lt(C, float64(0)) != 0 {
		goto ap
	}
	aY = C
aq:
	aa = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aY))
ao:
	ab = aa
	goto I
ap:
	aY = base.F64_add(C, aX)
	goto aq
j:
	dE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = dJ
	Fn332(m, b+1584, l1, b+1056, b+1040, b+1024)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	goto b
n:
	dM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = dN
	Fn3826(m, b+1632, b+928, 48512, 1515248)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	goto o
q:
	if 9218868437227405311 < base.I64_reinterpret_f64(q)&9223372036854775807 {
		ae = 0
		goto ar
	}
	a2 = float64(4.294967296e+09)
	D = base.F64_copysign(base.F64_sub(q, base.F64_mul(base.F64_trunc(base.F64_mul(q, float64(2.3283064365386963e-10))), a2)), q)
	if base.F64_lt(D, float64(0)) != 0 {
		goto as
	}
	a3 = D
at:
	ae = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(a3))
ar:
	af = ae
	goto r
as:
	a3 = base.F64_add(D, a2)
	goto at
t:
	if 9218868437227405311 < base.I64_reinterpret_f64(g)&9223372036854775807 {
		ag = 0
		goto au
	}
	a4 = float64(4.294967296e+09)
	E = base.F64_copysign(base.F64_sub(g, base.F64_mul(base.F64_trunc(base.F64_mul(g, float64(2.3283064365386963e-10))), a4)), g)
	if base.F64_lt(E, float64(0)) != 0 {
		goto av
	}
	a5 = E
aw:
	ag = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(a5))
au:
	ah = ag
	goto u
av:
	a5 = base.F64_add(E, a4)
	goto aw
w:
	Fn3714(m, 42, 85048)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn418(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var a8, b, a9, ba, bb, B, bc, bd, be, C, bf, bg, bh, D, bi, E int32
	var bj, bk, bl, k, bm, F, bn, bo, bp, bq, br, h, bs, bt, d, G int32
	var bu, H, I, J, bv, K, L, N, bw, bx, O, by, bz, bA, bB, bC int32
	var bD, P, bE, Q, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ int32
	var bR, R, o, bS, bT, bU, p, bV, bW, bX, bY, bZ, b0, S, T, U int32
	var V, b1, b2, b3, b4 int32
	var c, b5, b6, W, b7, b8, b9, ca, cb, cc, cd, ce, cf, cg, X, e int64
	var ch, ci, cj, q, ck, cl, cm, Y, Z, aa, cn, ab, co, cp, cq, cr int64
	var ac, cs, ad, ae, af, ct, cu, cv, ag, ah, ai, aj, ak, cw, cx, cy int64
	var cz, cA, al, cB, cC, cD, cE, cF, am, cG, an, ao, ap, cH, cI, cJ int64
	var cK, cL, aq, cM, cN, cO, cP, ar, as, cQ, cR, cS, cT, l, cU, cV int64
	var cW, f, cX, cY, cZ, c0, at, c1, c2, au, av, aw, c3, r, c4, c5 int64
	var ax, ay, az, c6, c7, c8, c9, da, db, dc, aA, aB, aC, aD, dd, de int64
	var df, dg, dh, di, dj, dk, dl, dm, dn, do, dp, dq, n, dr, ds, dt int64
	var du, dv, dw, dx, dy, dz, dA, dB, dC, dD, dE, dF, dG, dH, dI, dJ int64
	var dK, dL, dM, dN, dO, dP, dQ, dR, dS, dT, dU, s, dV, dW, dX, dY int64
	var dZ, aE, aF, d0, d1, d2, d3, d4, aG, d5, d6, d7, d8, d9, ea, eb int64
	var ec, ed, ee, ef, eg, eh, ei, ej, aH, aI int64
	var aJ, aK, aL, t, aM, aN, ek, aO, aP, el, em, en, u, aQ, i, aR float64
	var v, aS, eo, g, aT, w, aU, ep, eq, aV, aW, x, aX, aY, aZ, er float64
	var y, a0, es, et, z, a1, eu, a2, a3, a4, a5, j, a6, A, a7 float64
	a8 = m.G0
	b = a8 - 5824
	m.G0 = b
	if 33030144 <= uint32(b+1728) {
		goto k
	}
	a9 = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(a9-(b+1728)) < 131073 {
		goto k
	}
	Fn1437(m, b+1728)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
k:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = c
	b5 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = b6
	Fn3826(m, b+1712, b+1280, 376, 1634984)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	W = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	if 1 < uint64(W+-1) {
		goto u
	}
	aJ = *(*float64)(unsafe.Add(a, uint32(b)+1712))
	aK = float64(0)
	if base.F64_gt(aJ, aK)|base.F64_lt(aJ, aK) == 1 {
		goto l
	}
	h = 0
c:
	cz = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = cA
	Fn3826(m, b+3776, b+896, 122232, 1635344)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+3784))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = al
	cB = *(*int64)(unsafe.Add(a, uint32(b)+3776))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = cB
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = 37
	u = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+1696)) = u
	bt = *(*int32)(unsafe.Add(a, _consts[1]))
	d = bt + l1
	G = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3344)))
	aQ = *(*float64)(unsafe.Add(a, uint32(d)+3336))
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = base.I64_extend_i32_u(G) & 255
	if al == 1 {
		H = b + 1712
		goto v
	}
	cC = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = cD
	Fn1533(m, b+3776, b+880)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	H = b + 3776
v:
	i = *(*float64)(unsafe.Add(a, uint32(H)))
	if base.F64_lt(base.F64_abs(i), float64(9.223372036854776e+18)) == 0 {
		goto w
	}
	J = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(i))
x:
	if G&255 == 1 {
		g = aQ
		goto y
	}
	cE = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = cF
	Fn1533(m, b+1424, b+864)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	eo = *(*float64)(unsafe.Add(a, uint32(b)+1424))
	g = eo
y:
	if base.F64_lt(base.F64_abs(g), float64(9.223372036854776e+18)) == 0 {
		goto z
	}
	L = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(g))
A:
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = 1
	N = L & J
	*(*float64)(unsafe.Add(a, uint32(b)+1664)) = base.F64_convert_i32_s(N)
	if N == 0 {
		goto B
	}
	am = int64(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[56]))))
	ep = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[57])))
	*(*float64)(unsafe.Add(a, uint32(b)+1616)) = ep
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = am
	cG = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = cG
	Fn3826(m, b+3776, b+848, 140720, 1635416)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	eq = *(*float64)(unsafe.Add(a, uint32(b)+3776))
	*(*float64)(unsafe.Add(a, uint32(b)+1600)) = eq
	an = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+3784))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = ao
	ap = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = ao
	cH = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	cL = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = cL
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = cK
	Fn2479(m, b+3776, b+832, b+816, b+800, b+784)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
B:
	aV = *(*float64)(unsafe.Add(a, uint32(l2)))
	aq = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	if aq == 7 {
		goto C
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = 0
b:
	dh = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = di
	Fn394(m, b+3776, l1, b+416)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	dj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = dq
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = n
	dr = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = dy
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = n
	dz = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = dA
	Fn1343(m, b+3776, l1, b+400, b+384, b+368, b+352, b+336, b+320)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	dB = *(*int64)(unsafe.Add(a, uint32(b)+3784))
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(b)+3776))
	*(*int64)(unsafe.Add(a, uint32(l4))) = dC
	if 33030144 <= uint32(b+3776) {
		goto m
	}
	bP = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(bP-(b+3776)) < 131073 {
		goto m
	}
	Fn1437(m, b+3776)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
m:
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[58]))))
	R = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[58]))) = uint8(R)
	et = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[59]))) = 0
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l5))) = base.F64_convert_i32_u(base.B2i32(bR != R) | base.F64_ne(et, float64(0)))
	if aq != 7 {
		goto D
	}
	if base.I32_trunc_sat_f64_u(aV) == 0 {
		goto n
	}
D:
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1712)) = u
	o = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[60]))))
	z = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[61])))
	*(*float64)(unsafe.Add(a, uint32(b)+3776)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+3784)) = base.I64_extend_i32_u(o) & 255
	if 1 < uint32((o+-1)&255) {
		goto E
	}
	a1 = float64(0)
	if base.F64_gt(z, a1)|base.F64_lt(z, a1) != 1 {
		goto d
	}
n:
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1712)) = u
	p = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3600)))
	eu = *(*float64)(unsafe.Add(a, uint32(d)+3592))
	*(*float64)(unsafe.Add(a, uint32(b)+1696)) = eu
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = base.I64_extend_i32_u(p) & 255
	if 1 < uint32((p+-1)&255) {
		goto F
	}
	a2 = *(*float64)(unsafe.Add(a, uint32(b)+1696))
	a3 = float64(0)
	if base.F64_gt(a2, a3)|base.F64_lt(a2, a3) == 1 {
		goto o
	}
e:
	s = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = s
	dV = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = dV
	if 1 < uint64(s+-1) {
		goto G
	}
	a4 = *(*float64)(unsafe.Add(a, uint32(b)+1696))
	a5 = float64(0)
	if base.F64_gt(a4, a5)|base.F64_lt(a4, a5) == 1 {
		goto p
	}
f:
	bY = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bY == 0 {
		goto H
	}
	aE = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = aE
	aF = 4676900252094038016
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = aF
	d0 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = d1
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aE
	Fn1787(m, b+1520, b+144, b+128, -1554927784)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	if d2 == 1 {
		S = b + 1520
		goto I
	}
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = d4
	Fn1533(m, b+1424, b+112)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	S = b + 1424
I:
	j = *(*float64)(unsafe.Add(a, uint32(S)))
	if base.F64_lt(base.F64_abs(j), float64(9.223372036854776e+18)) == 0 {
		goto J
	}
	U = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(j))
K:
	aG = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = aG
	V = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1296)) = base.F64_convert_i32_s(U | V)
	d5 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = d7
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aG
	Fn1569(m, b+3776, b+96, 48512, b+80, 1636712, V)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+3784))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+3776))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = eh
	Fn413(m, b+3776, l1, b+64, b+48, b+32, b+16)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	ei = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ej
	Fn3826(m, b+3776, b, 145080, 1636784)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	aH = *(*int64)(unsafe.Add(a, uint32(b)+3784))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+3776))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = aI
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aH
	*(*int64)(unsafe.Add(a, uint32(l0))) = aI
L:
	m.G0 = b + 5824
	return
a:
	return
l:
	b9 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = ca
	Fn3826(m, b+1696, b+1248, 376, 1635056)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	cb = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = cc
	Fn3826(m, b+1680, b+1232, 86520, 1635128)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+1688))
	if C != 33 {
		goto M
	}
	cd = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = ce
	Fn1906(m, b+1504, b+1216)
	a = m.M
	cf = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = cg
	bf = Fn3806(m, b+1200, 26696, 8)
	a = m.M
	t = base.F64_convert_i32_s(bf)
N:
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+1664)) = t
	if base.F64_ne(t, float64(0)) != 0 {
		goto O
	}
	h = 0
	goto c
u:
	B = 0
	if W == 0 {
		h = B
		goto c
	}
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = b8
	bc = Fn3700(m, b+1264)
	a = m.M
	if bc == 0 {
		h = B
		goto c
	}
	goto l
M:
	if C == 6 {
		goto P
	}
	aL = float64(0)
Q:
	t = aL
	goto N
P:
	aL = float64(1)
	goto Q
O:
	bg = 0
	bh = *(*int32)(unsafe.Add(a, _consts[4]))
	D = Fn3694(m, bg, 6)
	a = m.M
	bi = *(*int32)(unsafe.Add(a, _consts[1]))
	E = D + bi
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(E))) = bh + 209
	*(*float64)(unsafe.Add(a, uint32(b)+1632)) = base.F64_convert_i32_u(D)
	X = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = X
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = e
	ch = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = cj
	Fn355(m, b+3776, b+1184, l1, b+1168, b+1152, b+1136)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+3784))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = q
	ck = *(*int64)(unsafe.Add(a, uint32(b)+3776))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = ck
	if 1 < uint64(q+-1) {
		goto R
	}
	aM = *(*float64)(unsafe.Add(a, uint32(b)+1696))
	aN = float64(0)
	if base.F64_gt(aM, aN)|base.F64_lt(aM, aN) != 1 {
		goto g
	}
q:
	Y = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = 37
	Z = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*float64)(unsafe.Add(a, uint32(b)+1696)) = base.F64_convert_i32_u(l1)
	bl = *(*int32)(unsafe.Add(a, _consts[1]))
	k = bl + l1
	aa = int64(*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[62]))))
	ek = *(*float64)(unsafe.Add(a, uint32(k)+uint32(_consts[63])))
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = ek
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = aa
	cn = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = cn
	Fn2481(m, b+1664, b+1104, b+1088)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	if 1 < uint64(ab+-1) {
		goto S
	}
	F = 1
	aO = *(*float64)(unsafe.Add(a, uint32(b)+1664))
	aP = float64(0)
	if base.F64_gt(aO, aP)|base.F64_lt(aO, aP) != F {
		goto h
	}
	h = F
	goto c
g:
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = 4681024520209825792
	goto q
R:
	if q == 0 {
		goto g
	}
	cl = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = cm
	bk = Fn3700(m, b+1120)
	a = m.M
	if bk != 0 {
		goto q
	}
	goto g
r:
	h = 1
	goto c
h:
	cq = *(*int64)(unsafe.Add(a, _consts[64]))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = cq
	cr = *(*int64)(unsafe.Add(a, _consts[65]))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = cr
	Fn3826(m, b+3776, b+1056, 84560, 1635200)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	el = *(*float64)(unsafe.Add(a, uint32(b)+3776))
	*(*float64)(unsafe.Add(a, uint32(b)+1616)) = el
	ac = *(*int64)(unsafe.Add(a, uint32(b)+3784))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = ac
	cs = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = cs
	Fn3826(m, b+3776, b+1040, 84576, 1635272)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	em = *(*float64)(unsafe.Add(a, uint32(b)+3776))
	*(*float64)(unsafe.Add(a, uint32(b)+1600)) = em
	ad = 4686989095912603648
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = ad
	ae = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+3784))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = af
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = cv
	ag = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = ah
	Fn3653(m, b+3776, b+1024, b+1008, b+992, b+976, b+960)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	en = *(*float64)(unsafe.Add(a, uint32(k)+uint32(_consts[63])))
	*(*float64)(unsafe.Add(a, uint32(b)+1584)) = en
	ai = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = ai
	aj = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = aj
	ak = int64(*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[62]))))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = ak
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = cx
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = aj
	cy = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = cy
	Fn2476(m, b+3776, b+944, b+928, b+912)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	goto r
S:
	if ab == 0 {
		goto h
	}
	co = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = cp
	bn = Fn3700(m, b+1072)
	a = m.M
	if bn != 0 {
		goto r
	}
	goto h
w:
	if 9218868437227405311 < base.I64_reinterpret_f64(i)&9223372036854775807 {
		I = 0
		goto T
	}
	aR = float64(4.294967296e+09)
	v = base.F64_copysign(base.F64_sub(i, base.F64_mul(base.F64_trunc(base.F64_mul(i, float64(2.3283064365386963e-10))), aR)), i)
	if base.F64_lt(v, float64(0)) != 0 {
		goto U
	}
	aS = v
V:
	I = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aS))
T:
	J = I
	goto x
U:
	aS = base.F64_add(v, aR)
	goto V
z:
	if 9218868437227405311 < base.I64_reinterpret_f64(g)&9223372036854775807 {
		K = 0
		goto W
	}
	aT = float64(4.294967296e+09)
	w = base.F64_copysign(base.F64_sub(g, base.F64_mul(base.F64_trunc(base.F64_mul(g, float64(2.3283064365386963e-10))), aT)), g)
	if base.F64_lt(w, float64(0)) != 0 {
		goto X
	}
	aU = w
Y:
	K = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aU))
W:
	L = K
	goto A
X:
	aU = base.F64_add(w, aT)
	goto Y
C:
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = 2
	O = base.I32_trunc_sat_f64_u(aV)
	if O != 0 {
		goto Z
	}
	aW = float64(1)
aa:
	*(*float64)(unsafe.Add(a, uint32(b)+1712)) = aW
	if O != 0 {
		goto b
	}
	cM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = cP
	Fn3826(m, b+3776, b+768, 86568, 1635488)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	ar = *(*int64)(unsafe.Add(a, uint32(b)+3784))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+3776))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = as
	cQ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = cR
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = ar
	Fn363(m, b+3776, l1, b+752, b+736)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	cS = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = cT
	Fn3826(m, b+3776, b+720, 144320, 1635560)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(a, uint32(b)+3784))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = l
	cU = *(*int64)(unsafe.Add(a, uint32(b)+3776))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = cU
	x = *(*float64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+3784)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+3776)) = x
	if 1 < uint64(l+-1) {
		goto ab
	}
	aX = float64(0)
	if base.F64_gt(x, aX)|base.F64_lt(x, aX) == 1 {
		goto s
	}
	goto b
Z:
	aW = float64(0)
	goto aa
s:
	if h != 0 {
		goto ac
	}
	bC = 0
	bD = *(*int32)(unsafe.Add(a, _consts[4]))
	P = Fn3694(m, bC, 6)
	a = m.M
	bE = *(*int32)(unsafe.Add(a, _consts[1]))
	Q = P + bE
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bD + 209
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1632)) = base.F64_convert_i32_u(P)
ac:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = f
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = cY
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = f
	cZ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = c0
	Fn355(m, b+1616, b+688, l1, b+672, b+656, b+640)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	at = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	if 1 < uint64(at+-1) {
		goto ad
	}
	aY = *(*float64)(unsafe.Add(a, uint32(b)+1616))
	aZ = float64(0)
	if base.F64_gt(aY, aZ)|base.F64_lt(aY, aZ) != 1 {
		goto i
	}
t:
	er = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[66])))
	*(*float64)(unsafe.Add(a, uint32(b)+1600)) = er
	au = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = av
	aw = int64(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[67]))))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = au
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = c3
	Fn2481(m, b+3776, b+608, b+592)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	y = *(*float64)(unsafe.Add(a, uint32(b)+3776))
	r = *(*int64)(unsafe.Add(a, uint32(b)+3784))
	*(*int64)(unsafe.Add(a, uint32(b)+3784)) = r
	*(*float64)(unsafe.Add(a, uint32(b)+3776)) = y
	if 1 < uint64(r+-1) {
		goto ae
	}
	a0 = float64(0)
	if base.F64_gt(y, a0)|base.F64_lt(y, a0) != 1 {
		goto j
	}
	goto b
ab:
	if l == 0 {
		goto b
	}
	cV = *(*int64)(unsafe.Add(a, uint32(b)+3784))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+3776))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = cW
	bB = Fn3700(m, b+704)
	a = m.M
	if bB == 0 {
		goto b
	}
	goto s
i:
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = 4681024520209825792
	goto t
ad:
	if at == 0 {
		goto i
	}
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = c2
	bG = Fn3700(m, b+624)
	a = m.M
	if bG != 0 {
		goto t
	}
	goto i
j:
	es = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[66])))
	*(*float64)(unsafe.Add(a, uint32(b)+1568)) = es
	ax = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = ax
	ay = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = ay
	az = int64(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[67]))))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = az
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = c7
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ay
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = c8
	Fn2476(m, b+3776, b+560, b+544, b+528)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	c9 = *(*int64)(unsafe.Add(a, _consts[64]))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = c9
	da = *(*int64)(unsafe.Add(a, _consts[65]))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = da
	Fn3826(m, b+1552, b+512, 84560, 1635632)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	db = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = dc
	Fn3826(m, b+1536, b+496, 84576, 1635704)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	aA = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = aB
	aC = 4686995143226556416
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = aC
	aD = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aA
	dd = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = dg
	Fn2479(m, b+3776, b+480, b+464, b+448, b+432)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	goto b
ae:
	if r == 0 {
		goto j
	}
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+3784))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+3776))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = c5
	bI = Fn3700(m, b+576)
	a = m.M
	if bI != 0 {
		goto b
	}
	goto j
H:
	Fn3714(m, 42, 85048)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	dF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = dK
	Fn412(m, b+3776, l1, b+288, b+272, b+256)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	dL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = dQ
	Fn1151(m, l0, l1, b+240, b+224, b+208)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	goto L
E:
	if o&255 == 0 {
		goto d
	}
	dD = *(*int64)(unsafe.Add(a, uint32(b)+3784))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(b)+3776))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = dE
	bS = Fn3700(m, b+304)
	a = m.M
	if bS != 0 {
		goto n
	}
	goto d
o:
	dT = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = dU
	goto e
F:
	if p&255 == 0 {
		goto e
	}
	dR = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = dS
	bV = Fn3700(m, b+192)
	a = m.M
	if bV == 0 {
		goto e
	}
	goto o
p:
	dY = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = dZ
	Fn388(m, b+3776, l1, b+160)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	goto f
G:
	if s == 0 {
		goto f
	}
	dW = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = dX
	bW = Fn3700(m, b+176)
	a = m.M
	if bW == 0 {
		goto f
	}
	goto p
J:
	if 9218868437227405311 < base.I64_reinterpret_f64(j)&9223372036854775807 {
		T = 0
		goto af
	}
	a6 = float64(4.294967296e+09)
	A = base.F64_copysign(base.F64_sub(j, base.F64_mul(base.F64_trunc(base.F64_mul(j, float64(2.3283064365386963e-10))), a6)), j)
	if base.F64_lt(A, float64(0)) != 0 {
		goto ag
	}
	a7 = A
ah:
	T = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(a7))
af:
	U = T
	goto K
ag:
	a7 = base.F64_add(A, a6)
	goto ah
}
func Fn609(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var aT, b, aU, aV, aW, aX, aY, u, v, aZ, a0, a1, a2, a3, n, a4 int32
	var a5, a6, a7, w, a8, a9, ba, bb, bc, bd, be, bf, bg, bh, bi, bj int32
	var x, o, h, bk, bl, bm, bn, bo, y, e, z, p, bp, bq, br, A int32
	var bs, bt, bu, bv, bw, B, C, bx, by, bz, bA, D, bB, bC, bD, bE int32
	var bF, bG, bH, bI, bJ, E, bK, bL, bM, q, bN, bO, bP, bQ, bR, r int32
	var bS, bT, bU, bV, bW, bX int32
	var c, F, G, bY, bZ, H, I, b0, b1, b2, b3, J, K, b4, b5, b6 int64
	var b7, b8, b9, i, L, N, ca, cb, j, O, P, Q, R, cc, cd, ce int64
	var cf, S, cg, ch, T, ci, cj, U, V, ck, cl, cm, cn, co, cp, cq int64
	var cr, W, cs, ct, cu, cv, cw, cx, cy, X, cz, cA, Y, cB, cC, cD int64
	var cE, cF, Z, aa, ab, ac, k, cG, cH, cI, cJ, ad, ae, cK, cL, af int64
	var ag, cM, cN, s, cO, cP, ah, cQ, cR, cS, cT, cU, cV, cW, cX, cY int64
	var cZ, c0, f, c1, c2, c3, c4, c5, c6, c7, c8, c9, da, db, dc, dd int64
	var de, df, dg, ai, aj, dh, ak, di, dj, dk, dl, dm, al, am, an, dn int64
	var ao, do, dp, dq, dr, ds, dt, ap, du, aq, dv, dw, dx, dy, t, dz int64
	var dA, dB, dC, dD, dE, dF, ar, as, dG, dH, at, dI, dJ, dK, dL, dM int64
	var dN, dO, dP, dQ, dR, dS, au, dT, av, aw, dU, dV, dW, dX, dY, dZ int64
	var ax, ay, d0, d1, d2, d3, d4, d5, d6, d7, d8, az, d9, ea, aA, eb int64
	var ec, aB, aC, ed, ee, ef, eg, eh, ei, aD int64
	var aE, aF, ej, ek, el, aG, em, aH, aI, d, g, en, eo, ep, eq, er float64
	var aJ, aK, aL, es, aM, aN, l, et, aO, eu, aP, aQ, aR, aS, ev, ew float64
	_ = bk
	aT = m.G0
	b = aT - 3712
	m.G0 = b
	if 33030144 <= uint32(b+1648) {
		goto k
	}
	aU = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aU-(b+1648)) < 131073 {
		goto k
	}
	Fn1437(m, b+1648)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
k:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = c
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
	F = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = F
	G = 4686342308197564416
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = G
	Fn1988(m, b+1632, b+1136, 231454210)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	bY = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = bZ
	Fn3826(m, b+1616, b+1120, 206712, 1483496)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = I
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = b3
	Fn2474(m, b+1360, b+1104, b+1088, b+1072)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	J = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	aE = *(*float64)(unsafe.Add(a, uint32(l3)))
	aF = *(*float64)(unsafe.Add(a, uint32(b)+1360))
	K = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	if K != 1 {
		goto v
	}
	if J != 1 {
		goto b
	}
	if base.F64_eq(aF, aE) != 0 {
		goto c
	}
b:
	b8 = *(*int64)(unsafe.Add(a, _consts[65]))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = b8
	b9 = *(*int64)(unsafe.Add(a, _consts[64]))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = b9
	Fn3826(m, b+1568, b+1024, 206736, 1483568)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = i
	L = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = N
	ca = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = cb
	Fn2474(m, b+1536, b+1008, b+992, b+976)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	j = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = j
	O = 4680690268674981888
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = j
	P = 4680776030581948416
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = j
	Fn1811(m, b+1520, b+960, b+944)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	Q = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = Q
	R = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = Q
	cc = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = cf
	Fn2496(m, b+1504, b+928, b+912, b+896)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+1512))
	if n < 6 {
		goto d
	}
	ej = *(*float64)(unsafe.Add(a, uint32(b)+1504))
	if base.B2i32(n == 7)&base.B2i32(base.I32_trunc_sat_f64_u(ej) == 0) != 0 {
		goto d
	}
	if n|128 == 195 {
		goto d
	}
	S = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = S
	cg = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = ch
	T = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = S
	Fn1775(m, b+1488, b+880, b+864)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
w:
	U = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = U
	V = 4686343132831285248
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = U
	ck = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = cl
	Fn1720(m, b+1584, b+848, b+832)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
x:
	co = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(l3))) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = cr
	Fn3826(m, b+3696, b+816, 97048, 1483640)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	W = *(*int64)(unsafe.Add(a, uint32(b)+3704))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = W
	cs = *(*int64)(unsafe.Add(a, uint32(b)+3696))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = cs
	if base.I32_wrap_i64(W) == 0 {
		goto y
	}
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = cw
	Fn1569(m, b+3696, b+800, 176336, b+784, 1483712, 1)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	cx = *(*int64)(unsafe.Add(a, uint32(b)+3704))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+3696))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = cy
	X = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if X != 0 {
		goto z
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = 0
l:
	Z = 4685968749122027520
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = Z
	aa = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = aa
	Fn1988(m, b+3696, b+720, -1907177079)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+3704))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+3696))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = ac
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = ab
	cG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = cH
	Fn2474(m, l4, b+704, b+688, b+672)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	cI = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = cJ
	Fn3826(m, b+3696, b+656, 121520, 1483928)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	ad = *(*int64)(unsafe.Add(a, uint32(b)+3704))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+3696))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = ad
	bd = Fn3806(m, b+640, 206744, 6)
	a = m.M
	if bd == 0 {
		goto m
	}
	cK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = cL
	Fn3826(m, b+3696, b+624, 196448, 1484000)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+3704))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+3696))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = af
	cM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = cN
	Fn2485(m, l3, b+608, b+592)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	s = int64(*(*uint32)(unsafe.Add(a, uint32(l3)+8)))
	if s != 72 {
		goto A
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = 1
	bg = 0
	bh = *(*int32)(unsafe.Add(a, _consts[1]))
	el = *(*float64)(unsafe.Add(a, uint32(l3)))
	bi = *(*int32)(unsafe.Add(a, uint32(bh+base.I32_trunc_sat_f64_u(el))))
	aG = base.F64_convert_i32_u(bi)
	*(*float64)(unsafe.Add(a, uint32(b)+1616)) = aG
	aH = aG
	x = bg
B:
	if x != 0 {
		goto C
	}
	if base.F64_eq(aH, float64(1)) != 0 {
		goto n
	}
C:
	o = *(*int32)(unsafe.Add(a, _consts[1]))
	h = base.I32_wrap_i64(s)
	bk = base.B2i32(h != 72)
	aI = float64(0)
	d = aI
	g = aI
D:
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1600)) = d
	if h != 72 {
		goto E
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = 1
	en = *(*float64)(unsafe.Add(a, uint32(l3)))
	bl = *(*int32)(unsafe.Add(a, uint32(o+base.I32_trunc_sat_f64_u(en))))
	*(*float64)(unsafe.Add(a, uint32(b)+1584)) = base.F64_convert_i32_u(bl)
F:
	cV = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	if cV != 1 {
		goto o
	}
	cW = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	if cW != 1 {
		goto o
	}
	eo = *(*float64)(unsafe.Add(a, uint32(b)+1600))
	ep = *(*float64)(unsafe.Add(a, uint32(b)+1584))
	if base.F64_lt(eo, ep) != 0 {
		goto p
	}
G:
	if base.F64_eq(g, float64(1)) != 0 {
		goto n
	}
	dC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = dD
	Fn611(m, b+1616, l1, b+512)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
m:
	aD = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aD
	*(*int64)(unsafe.Add(a, uint32(l0))) = aD
	m.G0 = b + 3712
	return
a:
	return
c:
	cm = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = cn
	goto x
v:
	u = base.I32_wrap_i64(J)
	v = base.I32_wrap_i64(K)
	if v&-129 != 67 {
		goto H
	}
	if u&-129 == 67 {
		goto I
	}
H:
	if v != u {
		goto b
	}
	if base.I32_trunc_sat_f64_u(aF) != base.I32_trunc_sat_f64_u(aE) {
		goto b
	}
	goto c
I:
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = b7
	aZ = Fn3807(m, b+1056, b+1040)
	a = m.M
	if aZ != 0 {
		goto c
	}
	goto b
d:
	ci = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = cj
	goto w
J:
	Fn3714(m, 42, 85048)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
K:
	Fn3714(m, 42, 85048)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
L:
	Fn3714(m, 42, 85048)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	dE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = dF
	Fn3826(m, b+3696, b+496, 97048, 1484216)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	ar = *(*int64)(unsafe.Add(a, uint32(b)+3704))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+3696))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = ar
	if s != 72 {
		goto M
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = 1
	bG = 0
	bH = *(*int32)(unsafe.Add(a, _consts[1]))
	et = *(*float64)(unsafe.Add(a, uint32(l3)))
	bI = *(*int32)(unsafe.Add(a, uint32(bH+base.I32_trunc_sat_f64_u(et))))
	aO = base.F64_convert_i32_u(bI)
	*(*float64)(unsafe.Add(a, uint32(b)+1568)) = aO
	aP = aO
	E = bG
N:
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = 195
	aQ = float64(206760)
	if base.F64_ne(aP, float64(1)) != 0 {
		goto O
	}
	aR = float64(176440)
P:
	if E != 0 {
		goto Q
	}
	aS = aR
R:
	*(*float64)(unsafe.Add(a, uint32(b)+1552)) = aS
	bK = *(*int32)(unsafe.Add(a, uint32(b)+1592))
	if bK == 0 {
		goto L
	}
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = dM
	Fn1569(m, b+3696, b+464, 121520, b+448, 1484288, 1)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	dN = *(*int64)(unsafe.Add(a, uint32(b)+3704))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(b)+3696))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = dS
	Fn3826(m, b+3696, b+432, 107872, 1484360)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	au = *(*int64)(unsafe.Add(a, uint32(b)+3704))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = au
	dT = *(*int64)(unsafe.Add(a, uint32(b)+3696))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = dT
	q = base.I32_wrap_i64(au)
	if q < 6 {
		goto e
	}
	ev = *(*float64)(unsafe.Add(a, uint32(b)+1504))
	if base.B2i32(q == 7)&base.B2i32(base.I32_trunc_sat_f64_u(ev) == 0) != 0 {
		goto e
	}
	if q|128 == 195 {
		goto e
	}
	av = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = av
	aw = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = aw
	dU = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = dV
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aw
	Fn1775(m, b+3696, b+416, b+400)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	dW = *(*int64)(unsafe.Add(a, uint32(b)+3704))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(b)+3696))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = dX
S:
	ax = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = ax
	ay = 4684410741145468928
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ax
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = d1
	Fn1720(m, b+1456, b+384, b+368)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	bP = *(*int32)(unsafe.Add(a, uint32(b)+1528))
	if bP == 0 {
		goto K
	}
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = d5
	Fn1569(m, b+3696, b+352, 106936, b+336, 1484432, 1)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	d6 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = d7
	d8 = int64(*(*uint32)(unsafe.Add(a, uint32(b)+1608)))
	Fn3826(m, b+1440, b+320, 107816, 1484504)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+1448))
	if r < 6 {
		goto f
	}
	ew = *(*float64)(unsafe.Add(a, uint32(b)+1440))
	if base.B2i32(r == 7)&base.B2i32(base.I32_trunc_sat_f64_u(ew) == 0) != 0 {
		goto f
	}
	if r|128 == 195 {
		goto f
	}
	az = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = az
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ea
	aA = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = az
	Fn1775(m, b+1424, b+304, b+288)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
T:
	aB = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = aB
	aC = 4684410741145468928
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aB
	ed = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ee
	Fn1720(m, b+1408, b+272, b+256)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	if d8 == 0 {
		goto J
	}
	ef = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ei
	Fn1569(m, b+1392, b+240, 106888, b+224, 1484576, 1)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	goto m
y:
	Fn3714(m, 42, 85048)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
U:
	Fn3714(m, 42, 85048)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = 2
	ek = *(*float64)(unsafe.Add(a, uint32(l4)))
	w = base.B2i32(X != 7) | base.B2i32(base.I32_trunc_sat_f64_u(ek) != 0)
	*(*float64)(unsafe.Add(a, uint32(b)+1632)) = base.F64_convert_i32_u(w)
	if w != 1 {
		goto l
	}
	cz = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = cA
	Fn3826(m, b+3696, b+768, 97048, 1483784)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	Y = *(*int64)(unsafe.Add(a, uint32(b)+3704))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = Y
	cB = *(*int64)(unsafe.Add(a, uint32(b)+3696))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = cB
	if base.I32_wrap_i64(Y) == 0 {
		goto U
	}
	cC = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = cF
	Fn1569(m, b+1600, b+752, 176384, b+736, 1483856, 1)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	goto l
A:
	cO = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = cP
	Fn2475(m, b+3696, b+576)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+3704))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = ah
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+3696))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = cQ
	em = *(*float64)(unsafe.Add(a, uint32(b)+1616))
	aH = em
	x = base.B2i32(ah != 1)
	goto B
E:
	cR = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = cS
	Fn2475(m, b+3696, b+560)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	cT = *(*int64)(unsafe.Add(a, uint32(b)+3704))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+3696))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = cU
	goto F
p:
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1568)) = d
	if h != 72 {
		goto V
	}
	if base.F64_gt(d, float64(-1)) == 0 {
		goto q
	}
	if base.F64_lt(d, float64(4.294967296e+09)) == 0 {
		goto q
	}
	e = base.I32_trunc_sat_f64_u(d)
W:
	if 2147483646 < uint32(e) {
		goto r
	}
	if base.F64_ne(d, base.F64_convert_i32_u(e)) != 0 {
		goto r
	}
	eq = *(*float64)(unsafe.Add(a, uint32(l3)))
	z = base.I32_trunc_sat_f64_u(eq)
	p = o + z
	bp = *(*int32)(unsafe.Add(a, uint32(p)))
	if uint32(bp) <= uint32(e) {
		goto g
	}
	bq = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if uint32(bq) <= uint32(e) {
		goto g
	}
	br = *(*int32)(unsafe.Add(a, uint32(p)+4))
	f = *(*int64)(unsafe.Add(a, uint32(o+br+e<<3)))
	if f == 0 {
		goto g
	}
	if 18444492273895866367 < uint64(f) {
		goto X
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3704)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3696)) = f
h:
	aj = *(*int64)(unsafe.Add(a, uint32(b)+3704))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = aj
	dh = *(*int64)(unsafe.Add(a, uint32(b)+3696))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = dh
	if base.I32_wrap_i64(aj) != 0 {
		goto Y
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1216)) = base.F64_convert_i32_u(z)
	ak = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ak
	di = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = di
	Fn2167(m, b+3696, b+112, e)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	dj = *(*int64)(unsafe.Add(a, uint32(b)+3704))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+3696))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = dk
Y:
	dl = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = dm
i:
	al = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = al
	Fn3826(m, b+3696, b+96, 120976, 1484072)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+3704))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = an
	dn = *(*int64)(unsafe.Add(a, uint32(b)+3696))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = dn
	*(*int64)(unsafe.Add(a, uint32(b)+3696)) = 0
	ao = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3704)) = ao
	if an != ao {
		goto Z
	}
	er = *(*float64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = 2
	aJ = float64(0)
	B = base.F64_gt(er, aJ)
	if B != 0 {
		goto aa
	}
	aK = aJ
ab:
	*(*float64)(unsafe.Add(a, uint32(b)+1552)) = aK
	if B != 0 {
		goto s
	}
t:
	t = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = t
	dz = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = dz
	if 1 < uint64(t+-1) {
		goto ac
	}
	aM = *(*float64)(unsafe.Add(a, uint32(b)+1552))
	aN = float64(0)
	if base.F64_gt(aM, aN)|base.F64_lt(aM, aN) == 1 {
		goto u
	}
	l = g
j:
	d = base.F64_add(d, float64(1))
	g = l
	goto D
o:
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = c0
	bn = Fn3820(m, b+544, b+528)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	if bn != -1 {
		goto G
	}
	goto p
g:
	ai = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3704)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+3696)) = ai
	goto h
V:
	if h&-129 != 67 {
		goto ad
	}
	c5 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = c8
	Fn1689(m, b+3696, b+176, b+160)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+3704))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+3696))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = da
	goto i
q:
	if base.F64_gt(d, float64(0)) != 0 {
		goto ae
	}
	y = 0
af:
	e = y
	goto W
ae:
	y = -1
	goto af
r:
	c1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = c4
	Fn2481(m, b+1552, b+144, b+128)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	goto i
X:
	if f&4398046511104 != 0 {
		A = b + 3696
		*(*int64)(unsafe.Add(a, uint32(A)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(A))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(f)), float64(2.251799813685248e+15))
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3704)) = int64(uint64(f)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3696)) = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	goto h
ad:
	db = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = de
	Fn2481(m, b+3696, b+208, b+192)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	df = *(*int64)(unsafe.Add(a, uint32(b)+3704))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+3696))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = dg
	goto i
s:
	ds = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dt
	Fn3826(m, b+3696, b+48, 120032, 1484144)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+3704))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = ap
	du = *(*int64)(unsafe.Add(a, uint32(b)+3696))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = du
	*(*int64)(unsafe.Add(a, uint32(b)+3696)) = 0
	aq = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3704)) = aq
	if ap != aq {
		goto ag
	}
	es = *(*float64)(unsafe.Add(a, uint32(b)+1536))
	D = base.F64_gt(es, float64(0))
ah:
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+1552)) = base.F64_convert_i32_u(D)
	goto t
Z:
	do = *(*int64)(unsafe.Add(a, uint32(b)+3704))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(b)+3696))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dr
	C = Fn3820(m, b+80, b+64)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = 2
	if C == -1 {
		goto ai
	}
	aL = float64(0)
aj:
	*(*float64)(unsafe.Add(a, uint32(b)+1552)) = aL
	if C != -1 {
		goto t
	}
	goto s
aa:
	aK = float64(1)
	goto ab
ai:
	aL = float64(1)
	goto aj
ag:
	dv = *(*int64)(unsafe.Add(a, uint32(b)+3704))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(b)+3696))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dy
	bz = Fn3820(m, b+32, b+16)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	D = base.B2i32(bz == -1)
	goto ah
u:
	l = base.F64_add(g, float64(1))
	goto j
ac:
	if t == 0 {
		l = g
		goto j
	}
	dA = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b))) = dB
	bB = Fn3700(m, b)
	a = m.M
	if bB == 0 {
		l = g
		goto j
	}
	goto u
M:
	dG = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = dH
	Fn2475(m, b+3696, b+480)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	at = *(*int64)(unsafe.Add(a, uint32(b)+3704))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = at
	dI = *(*int64)(unsafe.Add(a, uint32(b)+3696))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = dI
	eu = *(*float64)(unsafe.Add(a, uint32(b)+1568))
	aP = eu
	E = base.B2i32(at != 1)
	goto N
O:
	aR = aQ
	goto P
Q:
	aS = aQ
	goto R
e:
	dY = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = dZ
	goto S
f:
	eb = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = ec
	goto T
}
func Fn1147(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var bp, b, bq, br, l, h, u, bs, bt, U, bu, V, W, X, bv, bw int32
	var bx, Y, Z, aa, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ int32
	var ab, ac, F, v, bK, bL, bM, s, w, ad, bN, bO, bP, ae, af, G int32
	var x, bQ, bR, bS, bT, n, bU, ag, y, ah, bV, ai, aj, bW, bX, bY int32
	var bZ, b0, b1, ak, al, b2, b3, b4, b5, am, an, H, z, b6, b7, b8 int32
	var t, A, ao, b9, ca, cb, ap, aq, I, B, cc, cd, ce, cf, o, cg int32
	var ar, C, as, ch, at, ci, cj, ck, cl, au, av, aw, cm, cn, co, cp int32
	var cq, cr int32
	var c, ax, cs, ct, d, ay, cu, cv, cw, cx, cy, cz, cA, cB, cC, cD int64
	var cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN, az, cO, cP, cQ, J, aA int64
	var cR, cS, K, aB, cT, cU, aC, aD, cV, cW, cX, cY, cZ, c0, c1, c2 int64
	var c3, D, c4, c5, c6, c7, c8, c9, aE, da, db, dc, dd, aF, de, df int64
	var dg, dh, di, dj, dk, aG, dl, dm, dn, do, dp, dq, dr, aH, aI, ds int64
	var dt, du, dv, dw, dx, dy, L, dz, dA, dB, aJ, dC, N, dD, aK, dE int64
	var dF, dG, dH, dI, dJ, aL, dK, dL, dM, aM, aN, aO, aP, dN, dO, dP int64
	var dQ, O, aQ, dR, dS, dT, dU, dV, dW, dX, dY, aR, aS, aT, dZ, d0 int64
	var d1, d2, d3, d4, aU, d5, d6, d7, d8, d9, ea, eb, ec, ed, aV, aW int64
	var ee, ef, eg, eh, aX, ei, aY, f, ej, ek, aZ, a0, el, em, en, eo int64
	var ep, eq, er, es, a1, a2, et, eu, ev, ew, ex, a3, ey, ez, eA, i int64
	var a4, a5, eB, eC, j, a6, a7, eD, eE int64
	var P, a8, e, k, eF, a9, ba, p, bb, Q, bc, q, bd, R, be, E float64
	var eG, eH, eI, eJ, bf, bg, eK, eL, bh, eM, bi, bj, eN, S, bk, eO float64
	var eP, eQ, eR, eS, bl, g, bm, r, bn, T, bo float64
	bp = m.G0
	b = bp - 3776
	m.G0 = b
	if 33030144 <= uint32(b+1712) {
		goto g
	}
	bq = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(bq-(b+1712)) < 131073 {
		goto g
	}
	Fn1437(m, b+1712)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
g:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = c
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
	ax = 7
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = ax
	*(*int64)(unsafe.Add(a, uint32(l2))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = c
	cs = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = ct
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	h = l + l1
	u = int32(*(*uint8)(unsafe.Add(a, _consts[68])))
	P = base.F64_convert_i32_u(l1)
	a8 = float64(0)
	e = a8
	d = ax
	k = a8
m:
	ay = int64(*(*uint32)(unsafe.Add(a, uint32(b)+1704)))
	if ay != 7 {
		goto n
	}
	eF = *(*float64)(unsafe.Add(a, uint32(b)+1696))
	if base.I32_trunc_sat_f64_u(eF) == 0 {
		goto h
	}
	a9 = float64(0)
	if base.F64_gt(k, a9)|base.F64_lt(k, a9) != 1 {
		goto i
	}
	E = k
d:
	cM = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = cN
	Fn3826(m, b+3760, b+1040, 86328, 1520720)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	az = *(*int64)(unsafe.Add(a, uint32(b)+3768))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = az
	cO = *(*int64)(unsafe.Add(a, uint32(b)+3760))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = cO
	if az != 1 {
		goto j
	}
	eG = *(*float64)(unsafe.Add(a, uint32(b)+1680))
	if base.F64_ne(eG, float64(10)) != 0 {
		goto j
	}
	cP = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = cQ
	Fn3826(m, b+3760, b+1024, 146928, 1520792)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+3768))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = J
	aA = *(*int64)(unsafe.Add(a, uint32(b)+3760))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = aA
	if base.I32_wrap_i64(J) != 7 {
		goto o
	}
	eH = *(*float64)(unsafe.Add(a, uint32(b)+1648))
	if base.I32_trunc_sat_f64_u(eH) == 0 {
		goto p
	}
o:
	cR = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = cS
	Fn3826(m, b+3760, b+1008, 158616, 1520864)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	K = *(*int64)(unsafe.Add(a, uint32(b)+3768))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = K
	aB = *(*int64)(unsafe.Add(a, uint32(b)+3760))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = aB
	if base.I32_wrap_i64(K) != 7 {
		goto q
	}
	eI = *(*float64)(unsafe.Add(a, uint32(b)+1648))
	if base.I32_trunc_sat_f64_u(eI) == 0 {
		g = e
		f = d
		goto b
	}
q:
	cT = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = cU
	Fn3826(m, b+3760, b+992, 86568, 1520936)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+3760))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+3768))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = aD
	*(*float64)(unsafe.Add(a, uint32(b)+1664)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = 37
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = aD
	eJ = *(*float64)(unsafe.Add(a, uint32(h)+2584))
	cV = int64(*(*uint8)(unsafe.Add(a, uint32(h)+2592)))
	cW = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = cX
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = cV
	*(*float64)(unsafe.Add(a, uint32(b)+1616)) = eJ
	Fn3826(m, b+1600, b+976, 149184, 1521008)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	cY = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = cZ
	Fn3826(m, b+1584, b+960, 3152, 1521080)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = c3
	Fn3826(m, b+1552, b+944, 3152, 1521152)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	D = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = D
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = c9
	Fn2479(m, b+1536, b+928, b+912, b+896, b+880)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	aE = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	if 1 < uint64(aE+-1) {
		goto r
	}
	bf = *(*float64)(unsafe.Add(a, uint32(b)+1536))
	bg = float64(0)
	if base.F64_gt(bf, bg)|base.F64_lt(bf, bg) != 1 {
		goto e
	}
	g = e
	f = d
b:
	ej = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ek
	Fn3826(m, b+3760, b+144, 5712, 1521800)
	a = m.M
	ch = m.ExcPending
	if ch == 0 {
		aZ = *(*int64)(unsafe.Add(a, uint32(b)+3768))
		*(*int64)(unsafe.Add(a, uint32(b)+1688)) = aZ
		a0 = *(*int64)(unsafe.Add(a, uint32(b)+3760))
		*(*int64)(unsafe.Add(a, uint32(b)+1680)) = a0
		*(*int64)(unsafe.Add(a, uint32(b)+1696)) = a0
		*(*int64)(unsafe.Add(a, uint32(b)+1704)) = aZ
		e = g
		d = f
		k = E
		goto m
	}
a:
	return
s:
	Fn3714(m, 42, 85048)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = j
	a6 = 4686463529354526720
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = a6
	a7 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = j
	Fn1519(m, b+1296, b+224, b+208, b+192, b+176)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	eD = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = eE
	Fn3712(m, b+160)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = i
	a4 = 4686463529354526720
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = a4
	a5 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = i
	Fn1519(m, b+1408, b+656, b+640, b+624, b+608)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	eB = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = eC
	Fn3712(m, b+592)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	if d == 7 {
		goto u
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = 4607182418800017408
v:
	el = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = el
	em = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = em
	en = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = er
	es = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = es
	Fn1146(m, b+3760, b, b+128, b+112, b+96, b+80)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
w:
	cj = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cj == 0 {
		goto s
	}
	a1 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = a1
	a2 = 4676900252094038016
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = a2
	et = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = eu
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a1
	Fn1787(m, b+1456, b+64, b+48, -1554927784)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	ev = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	if ev == 1 {
		au = b + 1456
		goto x
	}
	ew = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ex
	Fn1533(m, b+1152, b+32)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	au = b + 1152
x:
	r = *(*float64)(unsafe.Add(a, uint32(au)))
	if base.F64_lt(base.F64_abs(r), float64(9.223372036854776e+18)) == 0 {
		goto y
	}
	aw = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(r))
z:
	a3 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = a3
	*(*float64)(unsafe.Add(a, uint32(b)+1168)) = base.F64_convert_i32_s(aw | 262144)
	ey = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b))) = eA
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a3
	Fn1569(m, b+3760, b+16, 48512, b, 1524824, 1)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(base.B2i32(d != 7) | base.B2i32(base.I32_trunc_sat_f64_u(e) != 0))
	m.G0 = b + 3776
	return
k:
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	if cA == 1 {
		V = b + 1680
		goto A
	}
	cB = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = cC
	Fn1533(m, b+3760, b+1104)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	V = b + 3760
A:
	p = *(*float64)(unsafe.Add(a, uint32(V)))
	if base.F64_lt(base.F64_abs(p), float64(9.223372036854776e+18)) == 0 {
		goto B
	}
	X = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(p))
C:
	if X&524288 != 0 {
		E = float64(1)
		goto d
	}
	if U == 0 {
		goto D
	}
	cD = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = cE
	Fn2006(m, b+1664, b+1072)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
E:
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	if cJ == 1 {
		Y = b + 1664
		goto F
	}
	cK = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = cL
	Fn1533(m, b+3760, b+1056)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	Y = b + 3760
F:
	q = *(*float64)(unsafe.Add(a, uint32(Y)))
	if base.F64_lt(base.F64_abs(q), float64(9.223372036854776e+18)) == 0 {
		goto G
	}
	aa = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(q))
H:
	if aa&262144 != 0 {
		goto h
	}
	E = k
	goto d
i:
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = cx
	Fn3826(m, b+3760, b+1120, 48512, 1520576)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	cy = *(*int64)(unsafe.Add(a, uint32(b)+3768))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+3760))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = cz
	U = 0
	goto k
n:
	ba = float64(0)
	if base.F64_gt(k, ba)|base.F64_lt(k, ba) == 1 {
		E = k
		goto d
	}
	if ay != 9 {
		goto i
	}
	cu = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = cv
	Fn2006(m, b+1680, b+1136)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	U = 1
	goto k
B:
	if 9218868437227405311 < base.I64_reinterpret_f64(p)&9223372036854775807 {
		W = 0
		goto I
	}
	bb = float64(4.294967296e+09)
	Q = base.F64_copysign(base.F64_sub(p, base.F64_mul(base.F64_trunc(base.F64_mul(p, float64(2.3283064365386963e-10))), bb)), p)
	if base.F64_lt(Q, float64(0)) != 0 {
		goto J
	}
	bc = Q
K:
	W = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bc))
I:
	X = W
	goto C
J:
	bc = base.F64_add(Q, bb)
	goto K
D:
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = cG
	Fn3826(m, b+3760, b+1088, 48512, 1520648)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	cH = *(*int64)(unsafe.Add(a, uint32(b)+3768))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+3760))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = cI
	goto E
G:
	if 9218868437227405311 < base.I64_reinterpret_f64(q)&9223372036854775807 {
		Z = 0
		goto L
	}
	bd = float64(4.294967296e+09)
	R = base.F64_copysign(base.F64_sub(q, base.F64_mul(base.F64_trunc(base.F64_mul(q, float64(2.3283064365386963e-10))), bd)), q)
	if base.F64_lt(R, float64(0)) != 0 {
		goto M
	}
	be = R
N:
	Z = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(be))
L:
	aa = Z
	goto H
M:
	be = base.F64_add(R, bd)
	goto N
j:
	dA = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = dB
	aJ = int64(*(*uint8)(unsafe.Add(a, uint32(h)+672)))
	eM = *(*float64)(unsafe.Add(a, uint32(h)+664))
	*(*float64)(unsafe.Add(a, uint32(b)+1600)) = eM
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1616)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aJ
	dC = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = dC
	Fn3826(m, b+3760, b+576, 91560, 1521296)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+3768))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = N
	dD = *(*int64)(unsafe.Add(a, uint32(b)+3760))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = dD
	bi = *(*float64)(unsafe.Add(a, uint32(b)+1696))
	bj = *(*float64)(unsafe.Add(a, uint32(b)+1584))
	aK = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	if aK != 1 {
		goto O
	}
	if N != 1 {
		g = e
		f = d
		goto b
	}
	if base.F64_eq(bi, bj) != 0 {
		goto f
	}
	g = e
	f = d
	goto b
e:
	if d != 7 {
		goto P
	}
	if base.I32_trunc_sat_f64_u(e) == 0 {
		goto Q
	}
P:
	if d != 72 {
		goto R
	}
	bH = *(*int32)(unsafe.Add(a, uint32(l+base.I32_trunc_sat_f64_u(e))+12))
	if bH == 0 {
		goto S
	}
	dc = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = dd
	Fn3826(m, b+3760, b+784, 88560, 1521224)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	eK = *(*float64)(unsafe.Add(a, uint32(b)+3760))
	*(*float64)(unsafe.Add(a, uint32(b)+1504)) = eK
	aF = *(*int64)(unsafe.Add(a, uint32(b)+3768))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = aF
	de = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = de
	df = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	dg = *(*int64)(unsafe.Add(a, uint32(l2)))
	dh = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = di
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = dg
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = df
	Fn2474(m, b+3760, b+768, b+752, b+736)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
l:
	eL = *(*float64)(unsafe.Add(a, uint32(b)+3760))
	dw = *(*int64)(unsafe.Add(a, uint32(b)+3768))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = dw
	*(*float64)(unsafe.Add(a, uint32(b)+1520)) = eL
	g = e
	f = d
	goto b
r:
	if aE == 0 {
		goto e
	}
	da = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = db
	bG = Fn3700(m, b+864)
	a = m.M
	if bG != 0 {
		g = e
		f = d
		goto b
	}
	goto e
Q:
	ae = int32(*(*uint8)(unsafe.Add(a, _consts[69])))
	af = int32(*(*uint16)(unsafe.Add(a, uint32(ae<<1)+uint32(_consts[70]))))
	G = ae * 12
	x = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[71])))
	bQ = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[72])))
	if uint32(bQ) <= uint32(x) {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[71]))) = x + af
	bR = *(*int32)(unsafe.Add(a, _consts[73]))
	bS = 72
	*(*uint8)(unsafe.Add(a, uint32(bR+int32(uint32(x)>>4)))) = uint8(bS)
	n = x
U:
	bU = 0
	ag = *(*int32)(unsafe.Add(a, _consts[1]))
	y = ag + n
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = bU
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = 4
	ah = n + 16
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = ah
	*(*int32)(unsafe.Add(a, uint32(y))) = 0
	base.MemoryFill(m, ag+ah, int32(0), int32(32))
	dx = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = dy
	Fn3788(m, n, 0, b+672)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l+n))) = 1
	bh = base.F64_convert_i32_u(n)
	*(*float64)(unsafe.Add(a, uint32(l2))) = bh
	L = 72
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = L
	dz = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = dz
	g = bh
	f = L
	goto b
R:
	do = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = dr
	Fn3826(m, b+1488, b+848, 88560, 1697480)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	aH = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = aH
	ds = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	dt = *(*int64)(unsafe.Add(a, uint32(l2)))
	du = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = dv
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = dt
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = ds
	Fn2474(m, b+3760, b+832, b+816, b+800)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	goto l
S:
	ab = 72
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(u<<1)+uint32(_consts[70]))))
	F = u * 12
	v = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[71])))
	bK = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[72])))
	if uint32(bK) <= uint32(v) {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[71]))) = v + ac
	bL = *(*int32)(unsafe.Add(a, _consts[73]))
	*(*uint8)(unsafe.Add(a, uint32(bL+int32(uint32(v)>>4)))) = uint8(ab)
	s = v
W:
	w = l + s
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = s + 16
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(w))) = ad
	dj = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = dk
	Fn3788(m, s, ad, b+720)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w))) = 1
	aG = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = aG
	*(*float64)(unsafe.Add(a, uint32(b)+1312)) = base.F64_convert_i32_u(s)
	dl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	dm = *(*int64)(unsafe.Add(a, uint32(l2)))
	dn = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = dn
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = dm
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = dl
	Fn1784(m, b+3760, b+704, b+688)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	goto l
V:
	bM = Fn3716(m, ac, ab)
	a = m.M
	s = bM
	goto W
T:
	bT = Fn3716(m, af, 72)
	a = m.M
	n = bT
	goto U
f:
	dI = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = dJ
	Fn3826(m, b+1568, b+528, 146928, 1521368)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	aL = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = aL
	dK = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = dK
	if base.I32_wrap_i64(aL) != 7 {
		goto X
	}
	eN = *(*float64)(unsafe.Add(a, uint32(b)+1648))
	if base.I32_trunc_sat_f64_u(eN) == 0 {
		goto t
	}
X:
	dL = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = dM
	Fn3826(m, b+3760, b+512, 148144, 1521440)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+3768))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+3760))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aM
	Fn3826(m, b+3760, b+496, 148144, 1521512)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	aO = *(*int64)(unsafe.Add(a, uint32(b)+3768))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+3760))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = aO
	dN = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = dO
	Fn3826(m, b+1520, b+480, 148144, 1521584)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	dP = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = dQ
	Fn3826(m, b+3760, b+464, 148144, 1521656)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	S = *(*float64)(unsafe.Add(a, uint32(b)+3760))
	O = *(*int64)(unsafe.Add(a, uint32(b)+3768))
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = O
	*(*float64)(unsafe.Add(a, uint32(b)+3760)) = S
	bk = *(*float64)(unsafe.Add(a, uint32(b)+1552))
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	if aQ != 1 {
		goto Y
	}
	if O != 1 {
		goto c
	}
	if base.F64_ne(bk, S) != 0 {
		goto c
	}
	g = e
	f = d
	goto b
O:
	ai = base.I32_wrap_i64(N)
	aj = base.I32_wrap_i64(aK)
	if aj&-129 != 67 {
		goto Z
	}
	if ai&-129 == 67 {
		goto aa
	}
Z:
	if aj != ai {
		g = e
		f = d
		goto b
	}
	if base.I32_trunc_sat_f64_u(bi) == base.I32_trunc_sat_f64_u(bj) {
		goto f
	}
	g = e
	f = d
	goto b
aa:
	dE = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = dH
	bW = Fn3807(m, b+560, b+544)
	a = m.M
	if bW == 0 {
		g = e
		f = d
		goto b
	}
	goto f
c:
	if d != 7 {
		goto ab
	}
	if base.I32_trunc_sat_f64_u(e) == 0 {
		goto ac
	}
ab:
	if d != 72 {
		goto ad
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(l+base.I32_trunc_sat_f64_u(e))+12))
	if b3 == 0 {
		goto ae
	}
	dV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = dY
	Fn3826(m, b+1472, b+352, 88560, 1521728)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	aR = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = aS
	eO = *(*float64)(unsafe.Add(a, uint32(h)+648))
	aT = int64(*(*uint8)(unsafe.Add(a, uint32(h)+656)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = aT
	*(*float64)(unsafe.Add(a, uint32(b)+1440)) = eO
	dZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = d0
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aT
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = d1
	Fn2474(m, b+1504, b+336, b+320, b+304)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	g = e
	f = d
	goto b
Y:
	ak = base.I32_wrap_i64(O)
	al = base.I32_wrap_i64(aQ)
	if al&-129 != 67 {
		goto af
	}
	if ak&-129 == 67 {
		goto ag
	}
af:
	if al != ak {
		goto c
	}
	if base.I32_trunc_sat_f64_u(bk) != base.I32_trunc_sat_f64_u(S) {
		goto c
	}
	g = e
	f = d
	goto b
ag:
	dR = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(b)+3760))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(b)+3768))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = dU
	b2 = Fn3807(m, b+448, b+432)
	a = m.M
	if b2 != 0 {
		g = e
		f = d
		goto b
	}
	goto c
ac:
	ap = int32(*(*uint8)(unsafe.Add(a, _consts[69])))
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(ap<<1)+uint32(_consts[70]))))
	I = ap * 12
	B = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[71])))
	cc = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[72])))
	if uint32(cc) <= uint32(B) {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[71]))) = B + aq
	cd = *(*int32)(unsafe.Add(a, _consts[73]))
	ce = 72
	*(*uint8)(unsafe.Add(a, uint32(cd+int32(uint32(B)>>4)))) = uint8(ce)
	o = B
ai:
	cg = 0
	ar = *(*int32)(unsafe.Add(a, _consts[1]))
	C = ar + o
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = cg
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = 4
	as = o + 16
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = as
	*(*int32)(unsafe.Add(a, uint32(C))) = 0
	base.MemoryFill(m, ar+as, int32(0), int32(32))
	eS = *(*float64)(unsafe.Add(a, uint32(h)+648))
	*(*float64)(unsafe.Add(a, uint32(b)+1200)) = eS
	aX = int64(*(*uint8)(unsafe.Add(a, uint32(h)+656)))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aX
	ei = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ei
	Fn3788(m, o, 0, b+240)
	a = m.M
	aY = 72
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = aY
	bl = base.F64_convert_i32_u(o)
	*(*float64)(unsafe.Add(a, uint32(l2))) = bl
	*(*int32)(unsafe.Add(a, uint32(l+o))) = 1
	g = bl
	f = aY
	goto b
ad:
	ea = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ed
	Fn3826(m, b+3760, b+416, 88560, 1697552)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	eQ = *(*float64)(unsafe.Add(a, uint32(b)+3760))
	*(*float64)(unsafe.Add(a, uint32(b)+1440)) = eQ
	aV = *(*int64)(unsafe.Add(a, uint32(b)+3768))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = aV
	eR = *(*float64)(unsafe.Add(a, uint32(h)+648))
	*(*float64)(unsafe.Add(a, uint32(b)+1424)) = eR
	aW = int64(*(*uint8)(unsafe.Add(a, uint32(h)+656)))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = aW
	ee = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ee
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aV
	ef = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = eh
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aW
	Fn2474(m, b+3760, b+400, b+384, b+368)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	g = e
	f = d
	goto b
ae:
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1488)) = P
	d2 = int64(*(*uint8)(unsafe.Add(a, uint32(h)+656)))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = d2
	eP = *(*float64)(unsafe.Add(a, uint32(h)+648))
	*(*float64)(unsafe.Add(a, uint32(b)+1472)) = eP
	am = 72
	an = int32(*(*uint16)(unsafe.Add(a, uint32(u<<1)+uint32(_consts[70]))))
	H = u * 12
	z = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[71])))
	b6 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[72])))
	if uint32(b6) <= uint32(z) {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[71]))) = z + an
	b7 = *(*int32)(unsafe.Add(a, _consts[73]))
	*(*uint8)(unsafe.Add(a, uint32(b7+int32(uint32(z)>>4)))) = uint8(am)
	t = z
ak:
	A = l + t
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = t + 16
	ao = 0
	*(*int32)(unsafe.Add(a, uint32(A))) = ao
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = d4
	Fn3788(m, t, ao, b+288)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A))) = 1
	aU = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = aU
	*(*float64)(unsafe.Add(a, uint32(b)+1216)) = base.F64_convert_i32_u(t)
	d5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	d6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = d7
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = d6
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = d5
	Fn1784(m, b+3760, b+272, b+256)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+3768))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+3760))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = d9
	g = e
	f = d
	goto b
aj:
	b8 = Fn3716(m, an, am)
	a = m.M
	t = b8
	goto ak
ah:
	cf = Fn3716(m, aq, 72)
	a = m.M
	o = cf
	goto ai
u:
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = 2
	at = base.I32_trunc_sat_f64_u(e)
	if at != 0 {
		goto al
	}
	bm = float64(0)
am:
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = bm
	if at == 0 {
		goto w
	}
	goto v
al:
	bm = float64(1)
	goto am
y:
	if 9218868437227405311 < base.I64_reinterpret_f64(r)&9223372036854775807 {
		av = 0
		goto an
	}
	bn = float64(4.294967296e+09)
	T = base.F64_copysign(base.F64_sub(r, base.F64_mul(base.F64_trunc(base.F64_mul(r, float64(2.3283064365386963e-10))), bn)), r)
	if base.F64_lt(T, float64(0)) != 0 {
		goto ao
	}
	bo = T
ap:
	av = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bo))
an:
	aw = av
	goto z
ao:
	bo = base.F64_add(T, bn)
	goto ap
}
func Fn1160(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var Z, a, aa, ab, ac, ad, ae, g, d, af, ag, h, ah, ai, aj, ak int32
	var i, al, am, an, ao, ap, aq, ar, as, at, j, au, av, aw, k, ax int32
	var ay, az, aA, aB, aC, l, aD, aE int32
	var c, n, aF, aG, o, p, q, aH, aI, r, aJ, aK, s, t, u, aL int64
	var aM, aN, aO, v, aP, aQ, w, aR, aS, aT, aU, aV, aW, x, aX, aY int64
	var y, aZ, a0, z, a1, a2, A, B, C, a3, a4, a5, a6, a7, a8, a9 int64
	var ba, e, D, E, bb, bc, F, bd, be, G, H, I, J, K, L, N int64
	var bf, bg, O, bh, bi, P, bj, bk, Q, R, bl, bm, S, bn, bo, bp int64
	var bq, br, bs, T, bt, bu, U, bv, bw, V, bx, by, W, bz, bA, bB int64
	var bC, bD, X, bE, bF, bG, bH, bI, bJ, bK, bL, bM int64
	var bN, Y, f, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0 float64
	var b1 float64
	_ = af
	Z = m.G0
	a = Z - 3168
	m.G0 = a
	if 33030144 <= uint32(a+1120) {
		goto g
	}
	aa = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(aa-(a+1120)) < 131073 {
		goto g
	}
	Fn1437(m, a+1120)
	b = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
g:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = c
	n = int64(*(*uint32)(unsafe.Add(b, uint32(l1)+8)))
	if n != 72 {
		goto r
	}
	ac = *(*int32)(unsafe.Add(b, _consts[1]))
	bN = *(*float64)(unsafe.Add(b, uint32(l1)))
	ad = *(*int32)(unsafe.Add(b, uint32(ac+base.I32_trunc_sat_f64_u(bN))))
	f = base.F64_convert_i32_u(ad)
s:
	if base.F64_eq(f, float64(0)) != 0 {
		goto h
	}
	if base.F64_eq(f, float64(1)) != 0 {
		goto i
	}
	if base.F64_eq(f, float64(2)) != 0 {
		goto j
	}
k:
	e = 1
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = e
	D = 0
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = D
	E = -4616189618054758400
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = e
	bb = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = bb
	bc = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = bc
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = e
	Fn2477(m, a+1104, a+672, a+656, a+640)
	b = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = *(*int32)(unsafe.Add(b, uint32(a)+1112))
	if aq != 72 {
		goto t
	}
	F = 195
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = F
	bd = *(*int64)(unsafe.Add(b, uint32(a)+1104))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = bd
	be = *(*int64)(unsafe.Add(b, uint32(a)+1112))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = be
	G = 4680844200302870528
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = F
	Fn1670(m, a+1088, a+560, a+544)
	b = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
u:
	j = *(*int32)(unsafe.Add(b, uint32(a)+1096))
	if j < 6 {
		goto c
	}
	bU = *(*float64)(unsafe.Add(b, uint32(a)+1088))
	if base.B2i32(j == 7)&base.B2i32(base.I32_trunc_sat_f64_u(bU) == 0) != 0 {
		goto c
	}
	if j|128 == 195 {
		goto c
	}
	O = 195
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = O
	bh = *(*int64)(unsafe.Add(b, uint32(a)+1088))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = bh
	bi = *(*int64)(unsafe.Add(b, uint32(a)+1096))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = bi
	P = 4663679724281659392
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = P
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = P
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = O
	Fn1775(m, a+1072, a+528, a+512)
	b = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
v:
	Q = 4680844200302870528
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = Q
	R = 195
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = R
	bl = *(*int64)(unsafe.Add(b, uint32(a)+1072))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = bl
	bm = *(*int64)(unsafe.Add(b, uint32(a)+1080))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = bm
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = R
	Fn1720(m, a+944, a+496, a+480)
	b = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(b, uint32(a)+952))
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = S
	bn = *(*int64)(unsafe.Add(b, uint32(a)+944))
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = bn
	if S != 1 {
		goto l
	}
	bo = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	if bo != 1 {
		goto l
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = 1
	bV = *(*float64)(unsafe.Add(b, uint32(a)+1056))
	bW = *(*float64)(unsafe.Add(b, uint32(l2)))
	*(*float64)(unsafe.Add(b, uint32(a)+1040)) = base.F64_add(bV, bW)
d:
	bv = *(*int64)(unsafe.Add(b, uint32(a)+1048))
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = bv
	bw = *(*int64)(unsafe.Add(b, uint32(a)+1040))
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = bw
w:
	V = 195
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = V
	bx = *(*int64)(unsafe.Add(b, uint32(a)+1024))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = bx
	by = *(*int64)(unsafe.Add(b, uint32(a)+1032))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = by
	W = 4677078372977737728
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = W
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = W
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = V
	Fn1720(m, a+1008, a+400, a+384)
	b = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if n != 72 {
		goto x
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = 1
	az = *(*int32)(unsafe.Add(b, _consts[1]))
	bY = *(*float64)(unsafe.Add(b, uint32(l1)))
	aA = *(*int32)(unsafe.Add(b, uint32(az+base.I32_trunc_sat_f64_u(bY))))
	*(*float64)(unsafe.Add(b, uint32(a)+992)) = base.F64_convert_i32_u(aA)
	l = a + 992
m:
	X = 1
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = X
	bZ = *(*float64)(unsafe.Add(b, uint32(l)))
	*(*float64)(unsafe.Add(b, uint32(a)+976)) = base.F64_add(bZ, float64(-1))
	bE = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = bE
	bF = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = bF
	bG = *(*int64)(unsafe.Add(b, uint32(a)+976))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = bG
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = X
	Fn2481(m, a+960, a+336, a+320)
	b = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	bH = *(*int64)(unsafe.Add(b, uint32(a)+1016))
	if bH != 1 {
		goto n
	}
	bI = *(*int64)(unsafe.Add(b, uint32(a)+968))
	if bI != 1 {
		goto n
	}
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = 1
	b0 = *(*float64)(unsafe.Add(b, uint32(a)+1008))
	b1 = *(*float64)(unsafe.Add(b, uint32(a)+960))
	*(*float64)(unsafe.Add(b, uint32(l0))) = base.F64_add(b0, b1)
b:
	m.G0 = a + 3168
	return
a:
	return
o:
	v = 195
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = v
	aP = *(*int64)(unsafe.Add(b, uint32(a)+1088))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = aP
	aQ = *(*int64)(unsafe.Add(b, uint32(a)+1096))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = aQ
	w = 4677078372977737728
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = v
	Fn1720(m, a+1072, a+208, a+192)
	b = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	aR = *(*int64)(unsafe.Add(b, uint32(a)+1080))
	if aR != 1 {
		goto p
	}
	aS = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	if aS != 1 {
		goto p
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = 1
	bP = *(*float64)(unsafe.Add(b, uint32(a)+1072))
	bQ = *(*float64)(unsafe.Add(b, uint32(l2)))
	*(*float64)(unsafe.Add(b, uint32(a)+1056)) = base.F64_add(bP, bQ)
e:
	aZ = *(*int64)(unsafe.Add(b, uint32(a)+1064))
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = aZ
	a0 = *(*int64)(unsafe.Add(b, uint32(a)+1056))
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = a0
y:
	z = 195
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = z
	a1 = *(*int64)(unsafe.Add(b, uint32(a)+1040))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = a1
	a2 = *(*int64)(unsafe.Add(b, uint32(a)+1048))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = a2
	A = 4677078372977737728
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = z
	Fn1720(m, a+1024, a+112, a+96)
	b = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	B = 1
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = B
	C = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = C
	a3 = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = a3
	a4 = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = a4
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = B
	Fn2481(m, a+1008, a+80, a+64)
	b = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	a5 = *(*int64)(unsafe.Add(b, uint32(a)+1032))
	if a5 != 1 {
		goto q
	}
	a6 = *(*int64)(unsafe.Add(b, uint32(a)+1016))
	if a6 != 1 {
		goto q
	}
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = 1
	bS = *(*float64)(unsafe.Add(b, uint32(a)+1024))
	bT = *(*float64)(unsafe.Add(b, uint32(a)+1008))
	*(*float64)(unsafe.Add(b, uint32(l0))) = base.F64_add(bS, bT)
	goto b
f:
	aN = *(*int64)(unsafe.Add(b, uint32(a)+1112))
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = aN
	aO = *(*int64)(unsafe.Add(b, uint32(a)+1104))
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = aO
	goto o
i:
	t = 1
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = t
	u = 0
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = u
	aL = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = aL
	aM = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = aM
	*(*int64)(unsafe.Add(b, uint32(a))) = u
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = t
	Fn2481(m, l0, a+16, a)
	b = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto b
h:
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(b, uint32(l0))) = 0
	goto b
j:
	p = 1
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = p
	q = 0
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = q
	aH = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = aH
	aI = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = aI
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = p
	Fn2481(m, a+1104, a+272, a+256)
	b = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(b, uint32(a)+1112))
	if h < 6 {
		goto f
	}
	bO = *(*float64)(unsafe.Add(b, uint32(a)+1104))
	if base.B2i32(h == 7)&base.B2i32(base.I32_trunc_sat_f64_u(bO) == 0) != 0 {
		goto f
	}
	if h|128 == 195 {
		goto f
	}
	r = 195
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = r
	aJ = *(*int64)(unsafe.Add(b, uint32(a)+1104))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = aJ
	aK = *(*int64)(unsafe.Add(b, uint32(a)+1112))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = aK
	s = 4663679724281659392
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = r
	Fn1775(m, a+1088, a+240, a+224)
	b = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto o
z:
	g = base.I32_trunc_sat_f64_u(Y)
	d = base.I32_wrap_i64(o)
	af = base.B2i32(d != 1)
	if d != 1 {
		goto A
	}
	if g == 0 {
		goto h
	}
A:
	if d != 1 {
		goto B
	}
	if g == 1 {
		goto i
	}
B:
	if d != 1 {
		goto k
	}
	if g != 2 {
		goto k
	}
	goto j
r:
	aF = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = aF
	aG = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = aG
	Fn2475(m, a+944, a+688)
	b = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	Y = *(*float64)(unsafe.Add(b, uint32(a)+944))
	o = *(*int64)(unsafe.Add(b, uint32(a)+952))
	if o != 1 {
		goto z
	}
	f = Y
	goto s
p:
	aT = *(*int64)(unsafe.Add(b, uint32(a)+1080))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = aT
	aU = *(*int64)(unsafe.Add(b, uint32(a)+1072))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = aU
	aV = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = aV
	aW = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = aW
	Fn1984(m, a+1056, a+176, a+160)
	b = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(b, uint32(a)+1064))
	if i < 6 {
		goto e
	}
	bR = *(*float64)(unsafe.Add(b, uint32(a)+1056))
	if base.B2i32(i == 7)&base.B2i32(base.I32_trunc_sat_f64_u(bR) == 0) != 0 {
		goto e
	}
	if i|128 == 195 {
		goto e
	}
	x = 195
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = x
	aX = *(*int64)(unsafe.Add(b, uint32(a)+1056))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = aX
	aY = *(*int64)(unsafe.Add(b, uint32(a)+1064))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = aY
	y = 4663679724281659392
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = x
	Fn1775(m, a+1040, a+144, a+128)
	b = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto y
q:
	a7 = *(*int64)(unsafe.Add(b, uint32(a)+1032))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = a7
	a8 = *(*int64)(unsafe.Add(b, uint32(a)+1024))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = a8
	a9 = *(*int64)(unsafe.Add(b, uint32(a)+1008))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = a9
	ba = *(*int64)(unsafe.Add(b, uint32(a)+1016))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = ba
	Fn1984(m, l0, a+48, a+32)
	b = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto b
t:
	H = *(*int64)(unsafe.Add(b, uint32(a)+1112))
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = H
	I = *(*int64)(unsafe.Add(b, uint32(a)+1104))
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = I
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = I
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = H
	Fn3826(m, a+1056, a+624, 48888, 1689056)
	b = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	J = 4680844200302870528
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = J
	K = 195
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = K
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = K
	L = *(*int64)(unsafe.Add(b, uint32(a)+1064))
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = L
	N = *(*int64)(unsafe.Add(b, uint32(a)+1056))
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = N
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = N
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = L
	bf = *(*int64)(unsafe.Add(b, uint32(a)+1104))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = bf
	bg = *(*int64)(unsafe.Add(b, uint32(a)+1112))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = bg
	Fn2474(m, a+1088, a+608, a+592, a+576)
	b = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto u
c:
	bj = *(*int64)(unsafe.Add(b, uint32(a)+1096))
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = bj
	bk = *(*int64)(unsafe.Add(b, uint32(a)+1088))
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = bk
	goto v
l:
	bp = *(*int64)(unsafe.Add(b, uint32(a)+1064))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = bp
	bq = *(*int64)(unsafe.Add(b, uint32(a)+1056))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = bq
	br = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = br
	bs = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = bs
	Fn1984(m, a+1040, a+464, a+448)
	b = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(b, uint32(a)+1048))
	if k < 6 {
		goto d
	}
	bX = *(*float64)(unsafe.Add(b, uint32(a)+1040))
	if base.B2i32(k == 7)&base.B2i32(base.I32_trunc_sat_f64_u(bX) == 0) != 0 {
		goto d
	}
	if k|128 == 195 {
		goto d
	}
	T = 195
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = T
	bt = *(*int64)(unsafe.Add(b, uint32(a)+1040))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = bt
	bu = *(*int64)(unsafe.Add(b, uint32(a)+1048))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = bu
	U = 4663679724281659392
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = U
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = U
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = T
	Fn1775(m, a+1024, a+432, a+416)
	b = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto w
x:
	bz = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = bz
	bA = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = bA
	Fn2475(m, a+992, a+368)
	b = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	bB = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	if bB == 1 {
		l = a + 992
		goto m
	}
	bC = *(*int64)(unsafe.Add(b, uint32(a)+1000))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = bC
	bD = *(*int64)(unsafe.Add(b, uint32(a)+992))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = bD
	Fn1533(m, a+944, a+352)
	b = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	l = a + 944
	goto m
n:
	bJ = *(*int64)(unsafe.Add(b, uint32(a)+1016))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = bJ
	bK = *(*int64)(unsafe.Add(b, uint32(a)+1008))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = bK
	bL = *(*int64)(unsafe.Add(b, uint32(a)+960))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = bL
	bM = *(*int64)(unsafe.Add(b, uint32(a)+968))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = bM
	Fn1984(m, l0, a+304, a+288)
	b = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn1297(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var bm, b, bn, bo, bp, bq, br, f, bs, bt, bu, bv, bw, bx, by, s int32
	var bz, bA, bB, bC, ab, bD, bE, bF, bG, bH, ac, bI, ad, t, N, O int32
	var bJ, bK, bL, bM, P, bN, bO, B, ae, bP, C, bQ, bR, af, bS, bT int32
	var bU, bV, bW, ag, bX, bY, ah, bZ, b0, b1, b2, b3, ai, b4, b5, b6 int32
	var aj, b7, ak, b8, al, b9, ca, cb int32
	var c, Q, cc, cd, am, ce, cf, an, cg, ch, ao, ci, cj, e, ck, cl int64
	var cm, cn, co, ap, aq, R, ar, cp, cq, cr, cs, ct, cu, cv, u, n int64
	var D, cw, cx, cy, as, cz, d, at, au, cA, cB, cC, cD, cE, cF, av int64
	var cG, cH, aw, ax, cI, cJ, cK, cL, v, cM, cN, ay, az, aA, o, cO int64
	var E, cP, cQ, cR, cS, cT, cU, cV, aB, cW, cX, aC, aD, cY, cZ, c0 int64
	var c1, c2, c3, S, c4, c5, c6, c7, T, c8, c9, aE, aF, da, db, dc int64
	var dd, de, F, df, dg, dh, di, aG, dj, dk, dl, dm, dn, w, do, dp int64
	var aH, j, U, dq, dr, ds, x, dt, du, aI, dv, dw, dx, dy, G, V int64
	var dz, dA, dB, aJ, aK, dC, dD, aL, dE, dF, aM, aN, dG, dH, aO, aP int64
	var dI, dJ, dK, dL, g, dM, dN, dO, dP, dQ, dR, dS, dT, aQ, dU, dV int64
	var aR int64
	var aS, aT, aU, aV, h, dW, W, aW, dX, H, I, dY, dZ, aX, aY, aZ float64
	var p, a0, a1, a2, y, i, J, a3, d0, a4, a5, X, Y, Z, K, a6 float64
	var d1, d2, q, a7, a8, k, l, r, d3, a9, ba, bb, z, bc, bd, d4 float64
	var d5, L, be, bf, bg, bh, aa, bi, bj, d6, bk, A, bl float64
	_, _, _ = bp, by, bz
	bm = m.G0
	b = bm - 3552
	m.G0 = b
	if 33030144 <= uint32(b+1472) {
		goto l
	}
	bn = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(bn-(b+1472)) < 131073 {
		goto l
	}
	Fn1437(m, b+1472)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
l:
	c = 0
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
	bp = 0
	bq = *(*int32)(unsafe.Add(a, _consts[4]))
	br = *(*int32)(unsafe.Add(a, _consts[1]))
	f = br + l2
	aS = base.F64_convert_i32_u(l2)
	Q = c
A:
	cc = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = cd
	Fn3826(m, b+3536, b+976, 146928, 1452536)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = am
	aT = *(*float64)(unsafe.Add(a, uint32(b)+3536))
	*(*float64)(unsafe.Add(a, uint32(b)+1440)) = aT
	ce = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = cf
	Fn3826(m, b+3536, b+960, 145080, 1452608)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = an
	aU = *(*float64)(unsafe.Add(a, uint32(b)+3536))
	*(*float64)(unsafe.Add(a, uint32(b)+1424)) = aU
	cg = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = ch
	Fn3826(m, b+3536, b+944, 148128, 1452680)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	ao = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	aV = *(*float64)(unsafe.Add(a, uint32(b)+3536))
	ci = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = cj
	Fn3826(m, b+3536, b+928, 86328, 1452752)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	e = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = e
	h = *(*float64)(unsafe.Add(a, uint32(b)+3536))
	*(*float64)(unsafe.Add(a, uint32(b)+1408)) = h
	ck = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = cl
	Fn3826(m, b+3536, b+912, 86568, 1452824)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	cm = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = cm
	dW = *(*float64)(unsafe.Add(a, uint32(b)+3536))
	*(*float64)(unsafe.Add(a, uint32(b)+1392)) = dW
	cn = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = co
	Fn3826(m, b+3536, b+896, 156384, 1452896)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	ap = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = ap
	aq = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = aq
	R = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	W = *(*float64)(unsafe.Add(a, uint32(b)+3536))
	by = base.B2i32(e != 1)
	if e != 1 {
		goto B
	}
	if base.F64_eq(h, float64(0)) != 0 {
		goto d
	}
	if base.F64_eq(h, float64(1)) != 0 {
		goto d
	}
	if base.F64_eq(h, float64(15)) != 0 {
		goto m
	}
	if base.F64_eq(h, float64(14)) != 0 {
		goto e
	}
	if base.F64_eq(h, float64(11)) != 0 {
		goto n
	}
C:
	H = float64(0)
	u = 7
f:
	I = *(*float64)(unsafe.Add(a, uint32(f)+120))
	n = int64(*(*uint8)(unsafe.Add(a, uint32(f)+128)))
	if n != 7 {
		goto D
	}
	if base.I32_trunc_sat_f64_u(I) == 0 {
		goto E
	}
D:
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = 0
	bB = *(*int32)(unsafe.Add(a, uint32(b)+1384))
	if bB != 7 {
		goto o
	}
	dY = *(*float64)(unsafe.Add(a, uint32(b)+1376))
	if base.I32_trunc_sat_f64_u(dY) != 0 {
		goto o
	}
	N = 1
p:
	i = float64(0)
	J = base.F64_convert_i32_u(base.B2i32(base.I32_wrap_i64(u) == 7) & base.B2i32(base.I32_trunc_sat_f64_u(H) == 0))
	O = N
F:
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+1360)) = J
	a3 = float64(0)
	if base.F64_gt(J, a3)|base.F64_lt(J, a3) != 0 {
		r = i
		goto q
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1344)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = n
	E = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = E
	cP = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = cR
	Fn2474(m, b+1408, b+720, b+704, b+688)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	bK = *(*int32)(unsafe.Add(a, uint32(b)+1416))
	if bK != 0 {
		goto G
	}
	d0 = *(*float64)(unsafe.Add(a, uint32(b)+1408))
	if base.I32_trunc_sat_f64_u(d0) == 0 {
		goto g
	}
G:
	cS = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = cV
	Fn2493(m, b+1104, b+672, b+656)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	aB = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	if 1 < uint64(aB+-1) {
		goto H
	}
	a4 = *(*float64)(unsafe.Add(a, uint32(b)+1104))
	a5 = float64(0)
	if base.F64_gt(a4, a5)|base.F64_lt(a4, a5) == 1 {
		goto r
	}
g:
	P = base.I32_wrap_i64(u)
	if P != 33 {
		goto I
	}
	cY = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = cZ
	Fn1906(m, b+1088, b+624)
	a = m.M
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = c1
	bN = Fn3806(m, b+608, 26712, 6)
	a = m.M
	X = base.F64_convert_i32_s(bN)
J:
	if base.F64_eq(X, float64(0)) != 0 {
		K = X
		goto K
	}
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = c3
	Fn3826(m, b+3536, b+592, 86176, 1453040)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1312)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = 37
	Y = *(*float64)(unsafe.Add(a, uint32(b)+3536))
	Z = *(*float64)(unsafe.Add(a, uint32(f)+472))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(f)+480)))
	S = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = S
	*(*float64)(unsafe.Add(a, uint32(b)+3520)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = base.I64_extend_i32_u(B)
	*(*float64)(unsafe.Add(a, uint32(b)+3536)) = Z
	if S != 1 {
		goto L
	}
	C = base.B2i32(B == 1) & base.F64_eq(Y, Z)
h:
	K = base.F64_convert_i32_s(C)
K:
	T = 2
	a6 = float64(0)
	if base.F64_gt(K, a6)|base.F64_lt(K, a6) != 1 {
		k = i
		l = K
		j = T
		goto b
	}
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = c9
	Fn3826(m, b+1312, b+544, 86584, 1453112)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	aE = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aE
	Fn3826(m, b+3536, b+528, 92240, 1453184)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	da = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	d1 = *(*float64)(unsafe.Add(a, uint32(b)+3536))
	af = base.B2i32(da == 1) & base.F64_eq(d1, float64(1))
	if af == 1 {
		goto M
	}
	k = i
	l = base.F64_convert_i32_u(af)
	j = T
b:
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = j
	*(*float64)(unsafe.Add(a, uint32(b)+1328)) = l
	r = k
q:
	U = int64(*(*uint8)(unsafe.Add(a, uint32(f)+3312)))
	if U == 7 {
		goto N
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = 2
	d3 = *(*float64)(unsafe.Add(a, uint32(f)+3304))
	bb = d3
O:
	*(*float64)(unsafe.Add(a, uint32(b)+1328)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1344)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = U
	dq = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ds
	Fn2493(m, b+3536, b+384, b+368)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	z = *(*float64)(unsafe.Add(a, uint32(b)+3536))
	x = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = x
	*(*float64)(unsafe.Add(a, uint32(b)+3536)) = z
	if 1 < uint64(x+-1) {
		goto P
	}
	bc = float64(0)
	if base.F64_gt(z, bc)|base.F64_lt(z, bc) != 1 {
		goto i
	}
	G = x
	L = z
j:
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = G
	*(*float64)(unsafe.Add(a, uint32(b)+1360)) = L
Q:
	V = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = V
	dz = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = dz
	if 1 < uint64(V+-1) {
		goto R
	}
	be = *(*float64)(unsafe.Add(a, uint32(b)+1360))
	bf = float64(0)
	if base.F64_gt(be, bf)|base.F64_lt(be, bf) == 1 {
		goto s
	}
t:
	bg = float64(0)
	if base.F64_gt(r, bg)|base.F64_lt(r, bg) != 1 {
		aa = r
		goto S
	}
	bh = r
T:
	b1 = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if b1 == 0 {
		goto U
	}
	aJ = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = aJ
	aK = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = aK
	dC = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = dD
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aJ
	Fn1569(m, b+1360, b+288, 158784, b+272, 1453400, 1)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	aa = bh
S:
	aL = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	if 1 < uint64(aL+-1) {
		goto V
	}
	bi = *(*float64)(unsafe.Add(a, uint32(b)+1392))
	bj = float64(0)
	ai = base.F64_gt(bi, bj) | base.F64_lt(bi, bj) ^ 1
W:
	if O&ai != 0 {
		goto k
	}
X:
	aM = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = aM
	aN = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = aN
	dG = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = dH
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aM
	Fn1296(m, b+1440, l2, b+240, b+224)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+1448))
	if b5 != 7 {
		goto Y
	}
	d6 = *(*float64)(unsafe.Add(a, uint32(b)+1440))
	if base.I32_trunc_sat_f64_u(d6) == 0 {
		goto k
	}
Y:
	aO = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = aO
	aP = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = aP
	dI = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	dL = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = dL
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = dK
	Fn300(m, b+3536, l2, b+208, b+192, b+176)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
k:
	if base.I32_wrap_i64(an) != 7 {
		A = aa
		goto u
	}
	aj = base.I32_trunc_sat_f64_u(aU)
	if aj != 0 {
		A = aa
		goto u
	}
	if aj != 0 {
		goto Z
	}
	bk = float64(1)
aa:
	A = bk
u:
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+1360)) = A
	bl = float64(0)
	if base.F64_gt(A, bl)|base.F64_lt(A, bl) != 0 {
		aQ = Q
		goto ab
	}
	if Q == 6 {
		goto ac
	}
	b7 = 0
	ak = Fn3694(m, b7, 6)
	a = m.M
	b8 = *(*int32)(unsafe.Add(a, _consts[1]))
	al = ak + b8
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(al))) = bq + 421
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1248)) = base.F64_convert_i32_u(ak)
ac:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = g
	dM = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = dP
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = g
	dQ = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dT
	Fn1297(m, b+3536, b+160, l2, b+144, b+128, b+112, b+96, b+80)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	aQ = 6
ab:
	if base.I32_wrap_i64(ao) != 7 {
		goto ad
	}
	if base.I32_trunc_sat_f64_u(aV) == 0 {
		goto ae
	}
ad:
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = ao
	*(*float64)(unsafe.Add(a, uint32(l5))) = aV
	Q = aQ
	goto A
a:
	return
U:
	Fn3714(m, 42, 85048)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	ca = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ca == 0 {
		goto af
	}
	dU = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dV
ag:
	m.G0 = b + 3552
	return
v:
	H = W
	u = R
	goto f
e:
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = R
	*(*float64)(unsafe.Add(a, uint32(b)+1456)) = W
	goto v
m:
	cu = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = cv
	goto e
d:
	cs = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = ct
	goto C
n:
	cp = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = cq
	Fn3826(m, b+3536, b+880, 86520, 1452968)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = R
	*(*float64)(unsafe.Add(a, uint32(b)+1456)) = W
	cr = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = cr
	dX = *(*float64)(unsafe.Add(a, uint32(b)+3536))
	*(*float64)(unsafe.Add(a, uint32(b)+1376)) = dX
	goto v
B:
	s = base.I32_trunc_sat_f64_u(h)
	bz = base.B2i32(base.I32_wrap_i64(e) != 1)
	if base.I32_wrap_i64(e) != 1 {
		goto ah
	}
	if s == 0 {
		goto d
	}
ah:
	if base.I32_wrap_i64(e) != 1 {
		goto ai
	}
	if s == 1 {
		goto d
	}
ai:
	if base.I32_wrap_i64(e) != 1 {
		goto aj
	}
	if s == 15 {
		goto m
	}
aj:
	if base.I32_wrap_i64(e) != 1 {
		goto ak
	}
	if s == 14 {
		goto e
	}
ak:
	aW = float64(0)
	ar = 7
	if base.I32_wrap_i64(e) != 1 {
		H = aW
		u = ar
		goto f
	}
	if s != 11 {
		H = aW
		u = ar
		goto f
	}
	goto n
w:
	cC = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = cF
	Fn2493(m, b+1136, b+816, b+800)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	av = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	if 1 < uint64(av+-1) {
		goto al
	}
	aY = *(*float64)(unsafe.Add(a, uint32(b)+1136))
	aZ = float64(0)
	if base.F64_gt(aY, aZ)|base.F64_lt(aY, aZ) == 1 {
		goto x
	}
y:
	cI = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = cL
	Fn2493(m, b+3536, b+768, b+752)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	p = *(*float64)(unsafe.Add(a, uint32(b)+3536))
	v = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = v
	*(*float64)(unsafe.Add(a, uint32(b)+3536)) = p
	if 1 < uint64(v+-1) {
		goto am
	}
	ac = 1
	a0 = float64(0)
	if base.F64_gt(p, a0)|base.F64_lt(p, a0) != ac {
		o = v
		y = p
		t = ac
		goto c
	}
an:
	ad = 0
	a1 = float64(1)
	ay = 2
	if e != 1 {
		o = ay
		y = a1
		t = ad
		goto c
	}
	if base.F64_ne(h, float64(1)) != 0 {
		o = ay
		y = a1
		t = ad
		goto c
	}
	az = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = az
	aA = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = az
ao:
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = 2
	a2 = float64(1)
	i = a2
	J = a2
	O = 1
	goto F
E:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = d
	at = 4686156215854563328
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = at
	au = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d
	Fn1519(m, b+1232, b+64, b+48, b+32, b+16)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b))) = cB
	Fn3712(m, b)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	*(*float64)(unsafe.Add(a, uint32(b)+1360)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = n
	D = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = D
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = cy
	Fn2474(m, b+3536, b+864, b+848, b+832)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	as = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = as
	cz = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = cz
	if base.I32_wrap_i64(as) != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+1344)) = 4607182418800017408
		goto w
	}
	dZ = *(*float64)(unsafe.Add(a, uint32(b)+1376))
	ab = base.I32_trunc_sat_f64_u(dZ)
	if ab != 0 {
		goto ap
	}
	aX = float64(0)
aq:
	*(*float64)(unsafe.Add(a, uint32(b)+1344)) = aX
	if ab != 0 {
		goto w
	}
	N = 1
	goto p
ap:
	aX = float64(1)
	goto aq
c:
	*(*float64)(unsafe.Add(a, uint32(b)+1328)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = o
	cO = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = cO
	N = t
	goto p
x:
	aw = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = aw
	ax = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = ax
	goto ao
al:
	if av == 0 {
		goto y
	}
	cG = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = cH
	bG = Fn3700(m, b+784)
	a = m.M
	if bG == 0 {
		goto y
	}
	goto x
am:
	if v == 0 {
		o = 0
		y = p
		t = 1
		goto c
	}
	cM = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = cN
	bI = Fn3700(m, b+736)
	a = m.M
	if bI != 0 {
		goto an
	}
	o = v
	y = p
	t = 1
	goto c
r:
	aC = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = aC
	aD = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = aC
	r = float64(1)
	goto q
H:
	if aB == 0 {
		goto g
	}
	cW = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = cX
	bM = Fn3700(m, b+640)
	a = m.M
	if bM == 0 {
		goto g
	}
	goto r
I:
	X = base.F64_convert_i32_u(base.B2i32(2 < uint32(P&-5)) & base.B2i32(P&-129 != 67))
	goto J
L:
	ae = base.I32_wrap_i64(S)
	if ae&-129 != 67 {
		goto ar
	}
	if B&127 == 67 {
		c4 = *(*int64)(unsafe.Add(a, uint32(b)+3528))
		*(*int64)(unsafe.Add(a, uint32(b)+584)) = c4
		c5 = *(*int64)(unsafe.Add(a, uint32(b)+3520))
		*(*int64)(unsafe.Add(a, uint32(b)+576)) = c5
		c6 = *(*int64)(unsafe.Add(a, uint32(b)+3536))
		*(*int64)(unsafe.Add(a, uint32(b)+560)) = c6
		c7 = *(*int64)(unsafe.Add(a, uint32(b)+3544))
		*(*int64)(unsafe.Add(a, uint32(b)+568)) = c7
		bP = Fn3807(m, b+576, b+560)
		a = m.M
		C = bP
		goto h
	}
ar:
	if ae != B {
		C = 0
		goto h
	}
	C = base.B2i32(base.I32_trunc_sat_f64_u(Y) == base.I32_trunc_sat_f64_u(Z))
	goto h
M:
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = n
	*(*float64)(unsafe.Add(a, uint32(b)+1296)) = I
	db = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = dc
	Fn3826(m, b+1280, b+512, 92256, 1453256)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	dd = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = de
	Fn3826(m, b+1264, b+496, 6328, 1453328)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	F = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = F
	df = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = di
	Fn2474(m, b+3536, b+480, b+464, b+448)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	aG = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = aG
	dj = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = dj
	if base.I32_wrap_i64(aG) != 0 {
		goto as
	}
	d2 = *(*float64)(unsafe.Add(a, uint32(b)+1408))
	if base.I32_trunc_sat_f64_u(d2) == 0 {
		k = i
		l = float64(0)
		j = T
		goto b
	}
as:
	dk = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = dn
	Fn2493(m, b+3536, b+432, b+416)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	q = *(*float64)(unsafe.Add(a, uint32(b)+3536))
	w = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = w
	*(*float64)(unsafe.Add(a, uint32(b)+3536)) = q
	if 1 < uint64(w+-1) {
		goto at
	}
	a7 = float64(0)
	if base.F64_gt(q, a7)|base.F64_lt(q, a7) != 1 {
		k = i
		l = q
		j = w
		goto b
	}
au:
	aH = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = 4607182418800017408
	a8 = float64(1)
	k = a8
	l = a8
	j = aH
	goto b
at:
	if w == 0 {
		k = i
		l = q
		j = 0
		goto b
	}
	do = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = dp
	bW = Fn3700(m, b+400)
	a = m.M
	if bW == 0 {
		k = i
		l = q
		j = w
		goto b
	}
	goto au
N:
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = 2
	a9 = *(*float64)(unsafe.Add(a, uint32(f)+3304))
	ag = base.I32_trunc_sat_f64_u(a9)
	if ag != 0 {
		goto av
	}
	ba = float64(0)
aw:
	*(*float64)(unsafe.Add(a, uint32(b)+1360)) = ba
	if ag == 0 {
		goto Q
	}
	bb = a9
	goto O
av:
	ba = float64(1)
	goto aw
i:
	if base.I32_wrap_i64(am) != 7 {
		goto z
	}
	ah = base.I32_trunc_sat_f64_u(aT)
	if ah != 0 {
		goto z
	}
	if ah != 0 {
		goto ax
	}
	bd = float64(0)
ay:
	G = 2
	L = bd
	goto j
P:
	if x == 0 {
		goto i
	}
	dt = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = du
	bY = Fn3700(m, b+352)
	a = m.M
	if bY != 0 {
		G = x
		L = z
		goto j
	}
	goto i
z:
	aI = int64(*(*uint8)(unsafe.Add(a, uint32(f)+3312)))
	d4 = *(*float64)(unsafe.Add(a, uint32(f)+3304))
	*(*float64)(unsafe.Add(a, uint32(b)+1312)) = d4
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aI
	dv = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = dx
	Fn2493(m, b+3536, b+336, b+320)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	dy = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	d5 = *(*float64)(unsafe.Add(a, uint32(b)+3536))
	G = dy
	L = d5
	goto j
ax:
	bd = float64(1)
	goto ay
s:
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = 4607182418800017408
	bh = float64(1)
	goto T
R:
	if V == 0 {
		goto t
	}
	dA = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = dB
	b0 = Fn3700(m, b+304)
	a = m.M
	if b0 == 0 {
		goto t
	}
	goto s
V:
	if aL != 0 {
		goto az
	}
	if O == 0 {
		goto X
	}
	goto k
az:
	dE = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = dF
	b3 = Fn3700(m, b+256)
	a = m.M
	ai = base.B2i32(b3 == 0)
	goto W
Z:
	bk = float64(0)
	goto aa
af:
	aR = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aR
	*(*int64)(unsafe.Add(a, uint32(l0))) = aR
	goto ag
}
func Fn1598(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var r, a4, a5, c3, a6, a7, c4, c5, c6, c7, c8, c9, a8, da, db, dc int64
	var w, dd, de, x, a9, ba, df, dg, dh, bb, y, bc, di, dj, dk, dl int64
	var bd, z, be, dm, dn, bf, do, dp, dq, bg, dr, ds, dt, du, aq, bh int64
	var ad, bi, V, bj, bk, bl, A, bm, bn, dv, dw, dx, bo, dy, dz, bp int64
	var bq, ae, br, W, bs, bt, bu, B, bv, bw, dA, dB, dC, bx, dD, dE int64
	var by, bz, dF, dG, dH, dI, dJ, dK, dL, dM, dN, dO, C, dP, dQ, dR int64
	var dS, dT, dU, bA, dV, dW, bB, D, bC, bD, bE, bF, bG, bH, E, bI int64
	var bJ, bK, bL, bM, bN, dX, dY, bO, ar, F, bP, dZ, d0, d1, d2, d3 int64
	var bQ, d4, d5, bR, bS, d6, d7, d8, d9, ea, eb, ec, ed, bT, ee int64
	var ef, b, bU, bV, as, af, eg, eh, ei, ej, c, ek, bW, ag, bX, el int32
	var at, em, en, bY, g, bZ, eo, ep, au, b0, s, f, av, aw, k, h int32
	var b1, eq, er, b2, es, et, eu, ev, b3, ew, ex, ey, e, b4, ax, ez int32
	var eA, eB, eC, eD, eE, b5, b6, j, eF, eG, eH, b7, eI, b8, b9, eJ int32
	var ca, cb, cc, cd, ce, cf, cg, d, eK, eL, l, ch, ay, eM, eN, eO int32
	var eP, eQ, eR, eS, n, ci, az, eT, eU, eV, eW, eX, ah, cj, ai, eY int32
	var N, t, aA, eZ, e0, e1, ck, e2, G, o, cl, aB, e3, e4, e5, e6 int32
	var p, cm, aC, e7, e8, e9, fa, O, aD, cn, co, cp, cq, H, cr, cs int32
	var ct, fb, cu, X, I, cv, P, fc, fd, fe, cw, ff, cx, cy, cz, cA int32
	var aj, cB, fg, ak, cC, aE, fh, cD, cE, Q, al, aF, aG, aH, cF, cG int32
	var fi, fj, aI, cH, fk int32
	var fl, fm, fn, i, cI, cJ, fo, R, cK, fp, am, cL, aJ, cM, aK, J float64
	var cN, aL, cO, aM, K, fq, fr, cP, cQ, cR, u, Y, cS, S, fs, ft float64
	var aN, fu, fv, aO, aP, Z, aQ, aR, v, aa, cT, cU, T, q, cV, aS float64
	var cW, cX, aT, L, aU, ab, an, ao, ac, cY, aV, U, aW, cZ, ap, aX float64
	var c0, c1, aY, aZ, a0, a1, c2, a2, a3 float64
	_, _, _ = em, ex, eC
	r = 0
	ef = m.G0
	b = ef - 1056
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = r
	bU = int32(*(*uint8)(unsafe.Add(a, _consts[69])))
	bV = int32(*(*uint16)(unsafe.Add(a, uint32(bU<<1)+uint32(_consts[70]))))
	as = bU * 12
	af = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[71])))
	eg = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[72])))
	if uint32(eg) <= uint32(af) {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[71]))) = af + bV
	eh = *(*int32)(unsafe.Add(a, _consts[73]))
	ei = 72
	*(*uint8)(unsafe.Add(a, uint32(eh+int32(uint32(af)>>4)))) = uint8(ei)
	c = af
H:
	ek = 0
	bW = *(*int32)(unsafe.Add(a, _consts[1]))
	ag = bW + c
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = ek
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = 4
	bX = c + 16
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = bX
	*(*int32)(unsafe.Add(a, uint32(ag))) = 0
	base.MemoryFill(m, bW+bX, int32(0), int32(32))
	a4 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = a4
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = base.F64_convert_i32_u(c)
	a5 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = a5
	c3 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = c3
	a6 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = a6
	a7 = a5 & 4294967295
	if a7 == a6 {
		au = 0
		goto I
	}
	c4 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = c5
	Fn1517(m, b+992, b+640)
	a = m.M
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = c7
	at = b + 624
	em = 0
	en = m.G0
	bY = 48
	g = en - bY
	m.G0 = g
	fl = *(*float64)(unsafe.Add(a, uint32(at)))
	c8 = *(*int64)(unsafe.Add(a, _consts[74]))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = c8
	c9 = *(*int64)(unsafe.Add(a, _consts[75]))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = c9
	bZ = base.I32_trunc_sat_f64_u(fl)
	Fn3791(m, bZ, 4, g+16)
	a = m.M
	eo = *(*int32)(unsafe.Add(a, _consts[43]))
	ep = *(*int32)(unsafe.Add(a, _consts[76]))
	*(*float64)(unsafe.Add(a, uint32(g)+32)) = base.F64_convert_i32_s(eo - ep)
	a8 = 1
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = a8
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = a8
	da = *(*int64)(unsafe.Add(a, uint32(g)+32))
	*(*int64)(unsafe.Add(a, uint32(g))) = da
	Fn3791(m, bZ, 5, g)
	a = m.M
	db = *(*int64)(unsafe.Add(a, uint32(at)+8))
	*(*int64)(unsafe.Add(a, _consts[74])) = db
	dc = *(*int64)(unsafe.Add(a, uint32(at)))
	*(*int64)(unsafe.Add(a, _consts[75])) = dc
	m.G0 = g + bY
	fm = *(*float64)(unsafe.Add(a, uint32(b)+992))
	au = base.I32_trunc_sat_f64_u(fm)
I:
	b0 = 0
	s = *(*int32)(unsafe.Add(a, _consts[1]))
	f = s + c
	av = s + au
	fn = *(*float64)(unsafe.Add(a, uint32(b)+1008))
	aw = s + base.I32_trunc_sat_f64_u(fn)
	i = float64(0)
	k = b0
	h = b0
n:
	if a7 != 72 {
		goto J
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if b1 <= h {
		goto o
	}
	if uint32(b1) <= uint32(h) {
		goto p
	}
	eq = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	if uint32(eq) <= uint32(h) {
		goto p
	}
	er = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	w = *(*int64)(unsafe.Add(a, uint32(s+er+h<<3)))
	if w == 0 {
		goto p
	}
	if 18444492273895866367 < uint64(w) {
		goto K
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = w
q:
	dX = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = dY
	O = h + 1
r:
	bO = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = bO
	ar = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = ar
	if base.I32_wrap_i64(ar) != 1 {
		goto L
	}
	aD = 4
	q = *(*float64)(unsafe.Add(a, uint32(b)+976))
	if base.F64_ne(q, q) != 0 {
		H = aD
		goto c
	}
	if base.F64_ne(q, math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto M
	}
	if k == 3 {
		H = aD
		goto c
	}
	cn = 4
	if k == cn {
		goto N
	}
	co = 2
O:
	H = co
c:
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = 2
	cV = float64(0)
	if base.F64_eq(q, cV) != 0 {
		goto P
	}
	aS = cV
Q:
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = aS
	if base.F64_ne(q, float64(0)) != 0 {
		L = aS
		goto R
	}
	cW = float64(1)
	cX = float64(0)
	if base.F64_lt(base.F64_div(cW, q), cX) != 0 {
		goto S
	}
	aT = cX
T:
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = aT
	L = aT
R:
	if base.F64_gt(L, float64(-2.147483649e+09)) == 0 {
		goto y
	}
	if base.F64_lt(L, float64(2.147483648e+09)) == 0 {
		goto y
	}
	ct = base.I32_trunc_sat_f64_s(L)
U:
	if ct|base.B2i32(1 < H) != 0 {
		k = H
		h = O
		goto n
	}
	fb = *(*int32)(unsafe.Add(a, uint32(f)))
	if fb != 0 {
		goto V
	}
	Q = 0
	a2 = i
	a3 = q
W:
	al = *(*int32)(unsafe.Add(a, _consts[1]))
	aF = al + c
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	if uint32(aG) <= uint32(Q) {
		aI = al
		goto z
	}
	aH = *(*int32)(unsafe.Add(a, uint32(aF)+8))
	if uint32(aH) <= uint32(Q) {
		aI = al
		goto z
	}
	if uint32(aG) < uint32(aH) {
		goto X
	}
	cF = aH
Y:
	cG = (cF - Q) << 3
	if cG == 0 {
		goto Z
	}
	fi = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	base.MemoryFill(m, al+fi+Q<<3, int32(0), cG)
Z:
	fj = *(*int32)(unsafe.Add(a, _consts[1]))
	aI = fj
z:
	*(*int32)(unsafe.Add(a, uint32(aI+c))) = Q
	cH = 1
	if base.F64_eq(a3, float64(0)) != 0 {
		i = a2
		k = cH
		h = O
		goto n
	}
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = a3
	bT = 1
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bT
	ee = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b))) = ee
	Fn3799(m, b+1040, c, b)
	a = m.M
	i = a2
	k = cH
	h = O
	goto n
G:
	ej = Fn3716(m, bV, 72)
	a = m.M
	c = ej
	goto H
a:
	return
L:
	Fn3714(m, 42, 46192)
	a = m.M
	fk = m.ExcPending
	if fk != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	bN = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = bN
	goto q
o:
	dh = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	if dh != 0 {
		goto aa
	}
	if au == 0 {
		goto ab
	}
aa:
	ex = 0
	ey = m.G0
	e = ey - 16
	m.G0 = e
	b4 = *(*int32)(unsafe.Add(a, _consts[1]))
	fo = *(*float64)(unsafe.Add(a, _consts[75]))
	ax = b4 + base.I32_trunc_sat_f64_u(fo)
	ez = *(*int32)(unsafe.Add(a, uint32(ax)))
	if uint32(ez) < 5 {
		goto ac
	}
	eA = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	if 4 < uint32(eA) {
		goto ad
	}
ac:
	bb = 0
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = bb
	*(*int64)(unsafe.Add(a, uint32(e))) = bb
g:
	eC = 0
	di = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, _consts[74])) = di
	dj = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, _consts[75])) = dj
	m.G0 = e + 16
	dk = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = dl
	Fn1599(m, b+1040, b+576)
	a = m.M
	eD = m.ExcPending
	if eD != 0 {
		goto a
	}
ab:
	switch k {
	case 0:
		goto ae
	default:
	case 2:
		goto af
	case 3:
		goto ag
	case 4:
		goto ah
	}
	eE = *(*int32)(unsafe.Add(a, uint32(f)))
	R = base.F64_add(base.F64_convert_i32_u(eE), float64(-1))
	if base.F64_gt(R, float64(-2.147483649e+09)) == 0 {
		goto A
	}
	if base.F64_lt(R, float64(2.147483648e+09)) == 0 {
		goto A
	}
	j = base.I32_trunc_sat_f64_s(R)
ai:
	cK = float64(0)
	if base.F64_eq(i, cK) != 0 {
		N = j
		Z = cK
		goto h
	}
	if j < 0 {
		am = float64(0)
		goto aj
	}
	if j == 2147483647 {
		goto ak
	}
	eF = *(*int32)(unsafe.Add(a, uint32(f)))
	if uint32(eF) <= uint32(j) {
		goto al
	}
	eG = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if uint32(j) < uint32(eG) {
		goto am
	}
al:
	bd = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = bd
i:
	dm = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = dn
an:
	fp = *(*float64)(unsafe.Add(a, uint32(b)+1008))
	am = fp
aj:
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = i
	cL = float64(0)
	b8 = base.F64_gt(i, cL)
	if b8 != 0 {
		goto ao
	}
	aJ = cL
ap:
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = aJ
	if b8 == 0 {
		J = aJ
		goto aq
	}
	cM = float64(0)
	if base.F64_gt(am, cM) != 0 {
		goto ar
	}
	aK = cM
as:
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = aK
	J = aK
aq:
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = 2
	cN = float64(0)
	b9 = base.F64_lt(i, cN)
	if b9 != 0 {
		goto at
	}
	aL = cN
au:
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = aL
	if b9 == 0 {
		K = aL
		goto av
	}
	cO = float64(0)
	if base.F64_lt(am, cO) != 0 {
		goto aw
	}
	aM = cO
ax:
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = aM
	K = aM
av:
	bg = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	if bg != 1 {
		goto ay
	}
	fq = *(*float64)(unsafe.Add(a, uint32(b)+1008))
	cP = fq
az:
	if base.F64_gt(J, float64(-2.147483649e+09)) == 0 {
		goto B
	}
	if base.F64_lt(J, float64(2.147483648e+09)) == 0 {
		goto B
	}
	cc = base.I32_trunc_sat_f64_s(J)
aA:
	if base.F64_gt(K, float64(-2.147483649e+09)) == 0 {
		goto C
	}
	if base.F64_lt(K, float64(2.147483648e+09)) == 0 {
		goto C
	}
	cf = base.I32_trunc_sat_f64_s(K)
aB:
	if cc|base.F64_gt(base.F64_abs(cP), float64(1))|cf == 0 {
		goto aC
	}
	if base.F64_gt(i, float64(0)) == 0 {
		goto aD
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0))) = 9218868437227405312
b:
	m.G0 = b + 1056
	return
J:
	dd = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = de
	Fn1691(m, b+944, b+608)
	a = m.M
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	et = *(*int32)(unsafe.Add(a, uint32(av)))
	if uint32(et) < 3 {
		goto s
	}
	eu = *(*int32)(unsafe.Add(a, uint32(av)+8))
	if uint32(eu) <= 2 {
		goto s
	}
	ev = *(*int32)(unsafe.Add(a, uint32(av)+4))
	x = *(*int64)(unsafe.Add(a, uint32(s+ev)+16))
	if x == 0 {
		goto s
	}
	if 18444492273895866367 < uint64(x) {
		goto aE
	}
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = x
t:
	ba = *(*int64)(unsafe.Add(a, uint32(b)+920))
	if 1 < uint64(ba+-1) {
		goto aF
	}
	cI = *(*float64)(unsafe.Add(a, uint32(b)+912))
	cJ = float64(0)
	if base.F64_gt(cI, cJ)|base.F64_lt(cI, cJ) != 1 {
		O = h
		goto r
	}
	goto o
K:
	if w&4398046511104 != 0 {
		b2 = b + 1040
		*(*int64)(unsafe.Add(a, uint32(b2)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(b2))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(w)), float64(2.251799813685248e+15))
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = int64(uint64(w)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = base.F64_convert_i32_u(base.I32_wrap_i64(w))
	goto q
s:
	a9 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = a9
	goto t
aE:
	if x&4398046511104 != 0 {
		b3 = b + 912
		*(*int64)(unsafe.Add(a, uint32(b3)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(b3))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(x)), float64(2.251799813685248e+15))
		goto t
	}
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = int64(uint64(x)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = base.F64_convert_i32_u(base.I32_wrap_i64(x))
	goto t
aF:
	if ba == 0 {
		O = h
		goto r
	}
	df = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = dg
	ew = Fn3700(m, b+592)
	a = m.M
	if ew == 0 {
		O = h
		goto r
	}
	goto o
ad:
	eB = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	y = *(*int64)(unsafe.Add(a, uint32(b4+eB)+32))
	if y == 0 {
		bc = 0
		*(*int64)(unsafe.Add(a, uint32(e)+8)) = bc
		*(*int64)(unsafe.Add(a, uint32(e))) = bc
		goto g
	}
	if !(18444492273895866367 < uint64(y)) {
		*(*int64)(unsafe.Add(a, uint32(e)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(e))) = y
		goto g
	}
	if y&4398046511104 != 0 {
		Fn3695(m, e, y)
		a = m.M
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = int64(uint64(y)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(e))) = base.F64_convert_i32_u(base.I32_wrap_i64(y))
	goto g
ah:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0))) = 9221120237041090560
	goto b
ag:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0))) = -4503599627370496
	goto b
af:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0))) = 9218868437227405312
	goto b
ae:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0))) = int64(-9223372036854775807 - 1)
	goto b
A:
	if base.F64_lt(R, float64(0)) != 0 {
		goto aG
	}
	b5 = 2147483647
aH:
	if base.F64_ne(R, R) != 0 {
		goto aI
	}
	b6 = b5
aJ:
	j = b6
	goto ai
aG:
	b5 = -2147483648
	goto aH
aI:
	b6 = 0
	goto aJ
h:
	if 0 <= N {
		goto aK
	}
	T = Z
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l0))) = T
	goto b
ak:
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = base.F64_convert_i32_u(j)
	bf = 1
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = bf
	do = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = dp
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bf
	dq = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = dq
	Fn1769(m, b+1008, b+560, b+544)
	a = m.M
	eI = m.ExcPending
	if eI != 0 {
		goto a
	}
	goto an
am:
	eH = *(*int32)(unsafe.Add(a, uint32(f)+4))
	z = *(*int64)(unsafe.Add(a, uint32(s+eH+j<<3)))
	if z == 0 {
		be = 0
		*(*int64)(unsafe.Add(a, uint32(b)+1048)) = be
		*(*int64)(unsafe.Add(a, uint32(b)+1040)) = be
		goto i
	}
	if !(18444492273895866367 < uint64(z)) {
		*(*int64)(unsafe.Add(a, uint32(b)+1048)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+1040)) = z
		goto i
	}
	if z&4398046511104 != 0 {
		b7 = b + 1040
		*(*int64)(unsafe.Add(a, uint32(b7)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(b7))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(z)), float64(2.251799813685248e+15))
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = int64(uint64(z)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = base.F64_convert_i32_u(base.I32_wrap_i64(z))
	goto i
ao:
	aJ = float64(1)
	goto ap
ar:
	aK = float64(1)
	goto as
at:
	aL = float64(1)
	goto au
aw:
	aM = float64(1)
	goto ax
ay:
	if base.I32_wrap_i64(bg) != 1 {
		goto aL
	}
	dr = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = ds
aM:
	fr = *(*float64)(unsafe.Add(a, uint32(b)+1040))
	cP = fr
	goto az
aL:
	dt = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = du
	Fn1524(m, b+1040, b+528)
	a = m.M
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	goto aM
B:
	if base.F64_lt(J, float64(0)) != 0 {
		goto aN
	}
	ca = 2147483647
aO:
	if base.F64_ne(J, J) != 0 {
		goto aP
	}
	cb = ca
aQ:
	cc = cb
	goto aA
aN:
	ca = -2147483648
	goto aO
aP:
	cb = 0
	goto aQ
C:
	if base.F64_lt(K, float64(0)) != 0 {
		goto aR
	}
	cd = 2147483647
aS:
	if base.F64_ne(K, K) != 0 {
		goto aT
	}
	ce = cd
aU:
	cf = ce
	goto aB
aR:
	cd = -2147483648
	goto aS
aT:
	ce = 0
	goto aU
aC:
	cg = -2147483648
	if j == cg {
		goto aV
	}
	d = j + -1
aW:
	aq = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = aq
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = i
	cQ = base.F64_mul(i, float64(8.98846567431158e+307))
	cR = base.F64_mul(am, float64(0.5))
	u = base.F64_add(cQ, cR)
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = u
	Y = base.F64_add(u, u)
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = Y
	cS = base.F64_sub(cR, base.F64_sub(u, cQ))
	S = base.F64_add(cS, cS)
	if base.F64_ne(base.F64_abs(Y), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto aX
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = u
	if base.F64_gt(u, float64(0)) == 0 {
		goto aY
	}
	bh = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = bh
	ad = 1
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = ad
	bi = 4652209618980700160
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ad
	Fn2148(m, b+1040, b+224, b+208)
	a = m.M
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
	fs = *(*float64)(unsafe.Add(a, uint32(b)+1040))
	if base.F64_ne(u, fs) != 0 {
		goto j
	}
	V = 1
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = V
	bj = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = V
	bk = 4651743426050523136
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = V
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = S
	Fn2148(m, b+1040, b+192, b+176)
	a = m.M
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
	ft = *(*float64)(unsafe.Add(a, uint32(b)+1040))
	if base.F64_ne(S, base.F64_neg(ft)) != 0 {
		goto j
	}
	if d < 0 {
		goto j
	}
	aN = base.F64_convert_i32_u(d)
	if base.F64_ne(aN, aN) != 0 {
		goto aZ
	}
	l = b + 976
	ch = *(*int32)(unsafe.Add(a, _consts[1]))
	ay = ch + c
	eM = *(*int32)(unsafe.Add(a, uint32(ay)))
	if uint32(eM) <= uint32(d) {
		goto a0
	}
	eN = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	if uint32(d) < uint32(eN) {
		goto a1
	}
a0:
	bl = 0
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = bl
	*(*int64)(unsafe.Add(a, uint32(l))) = bl
e:
	bo = 1
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bo
	dy = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = dz
	bp = 0
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bo
	eQ = Fn3819(m, b+128, b+112)
	a = m.M
	if eQ != -1 {
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0))) = 9218868437227405311
	goto b
aD:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0))) = -4503599627370496
	goto b
aV:
	d = cg
	goto aW
aX:
	if base.F64_ne(S, float64(0)) != 0 {
		goto a2
	}
	N = d
	Z = Y
	goto h
aY:
	bq = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bq
	ae = 1
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = ae
	br = 4652209618980700160
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ae
	Fn2148(m, b+1040, b+352, b+336)
	a = m.M
	eR = m.ExcPending
	if eR != 0 {
		goto a
	}
	fu = *(*float64)(unsafe.Add(a, uint32(b)+1040))
	if base.F64_ne(u, base.F64_neg(fu)) != 0 {
		goto k
	}
	W = 1
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = W
	bs = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = W
	bt = 4651743426050523136
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = W
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = S
	Fn2148(m, b+1040, b+320, b+304)
	a = m.M
	eS = m.ExcPending
	if eS != 0 {
		goto a
	}
	fv = *(*float64)(unsafe.Add(a, uint32(b)+1040))
	if base.F64_ne(S, fv) != 0 {
		goto k
	}
	if d < 0 {
		goto k
	}
	aO = base.F64_convert_i32_u(d)
	if base.F64_ne(aO, aO) != 0 {
		goto a3
	}
	n = b + 976
	ci = *(*int32)(unsafe.Add(a, _consts[1]))
	az = ci + c
	eT = *(*int32)(unsafe.Add(a, uint32(az)))
	if uint32(eT) <= uint32(d) {
		goto a4
	}
	eU = *(*int32)(unsafe.Add(a, uint32(az)+8))
	if uint32(d) < uint32(eU) {
		goto a5
	}
a4:
	bu = 0
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = bu
	*(*int64)(unsafe.Add(a, uint32(n))) = bu
f:
	bx = 1
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bx
	dD = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = dE
	by = 0
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bx
	eX = Fn3819(m, b+256, b+240)
	a = m.M
	if eX != 1 {
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0))) = -4503599627370497
	goto b
j:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0))) = 9218868437227405312
	goto b
aZ:
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = aN
	bn = 1
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = bn
	dv = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = dw
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bn
	dx = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = dx
	Fn1769(m, b+976, b+160, b+144)
	a = m.M
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
	goto e
a1:
	eO = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	A = *(*int64)(unsafe.Add(a, uint32(ch+eO+d<<3)))
	if A == 0 {
		bm = 0
		*(*int64)(unsafe.Add(a, uint32(l)+8)) = bm
		*(*int64)(unsafe.Add(a, uint32(l))) = bm
		goto e
	}
	if !(18444492273895866367 < uint64(A)) {
		*(*int64)(unsafe.Add(a, uint32(l)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(l))) = A
		goto e
	}
	if A&4398046511104 != 0 {
		Fn3695(m, l, A)
		a = m.M
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = int64(uint64(A)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(l))) = base.F64_convert_i32_u(base.I32_wrap_i64(A))
	goto e
k:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0))) = -4503599627370496
	goto b
a3:
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = aO
	bw = 1
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bw
	dA = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = dB
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bw
	dC = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = dC
	Fn1769(m, b+976, b+288, b+272)
	a = m.M
	eW = m.ExcPending
	if eW != 0 {
		goto a
	}
	goto f
a5:
	eV = *(*int32)(unsafe.Add(a, uint32(az)+4))
	B = *(*int64)(unsafe.Add(a, uint32(ci+eV+d<<3)))
	if B == 0 {
		bv = 0
		*(*int64)(unsafe.Add(a, uint32(n)+8)) = bv
		*(*int64)(unsafe.Add(a, uint32(n))) = bv
		goto f
	}
	if !(18444492273895866367 < uint64(B)) {
		*(*int64)(unsafe.Add(a, uint32(n)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(n))) = B
		goto f
	}
	if B&4398046511104 != 0 {
		Fn3695(m, n, B)
		a = m.M
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = int64(uint64(B)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(n))) = base.F64_convert_i32_u(base.I32_wrap_i64(B))
	goto f
a2:
	bz = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = bz
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = S
	ah = d + 1
	aP = base.F64_convert_i32_s(ah)
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = aP
	if -2 < d {
		ai = ah
		goto a6
	}
	if base.F64_gt(aP, float64(0)) != 0 {
		goto a7
	}
	cj = 0
a8:
	ai = cj
a6:
	if 2147483646 < uint32(ai) {
		goto D
	}
	if base.F64_ne(aP, base.F64_convert_i32_u(ai)) != 0 {
		goto D
	}
	dF = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = dG
	Fn3791(m, c, ai, b+464)
	a = m.M
	dH = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = dI
	N = ah
	Z = Y
	goto h
a7:
	cj = -1
	goto a8
D:
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = dO
	Fn1774(m, b+976, b+512, b+496, b+480)
	a = m.M
	eY = m.ExcPending
	if eY != 0 {
		goto a
	}
	N = ah
	Z = Y
	goto h
aK:
	t = N
	aA = s + N<<3
	aQ = Z
a9:
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = base.F64_convert_i32_u(t)
	if 2147483646 < uint32(t) {
		goto ba
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(f)))
	if uint32(eZ) <= uint32(t) {
		goto u
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if uint32(e0) <= uint32(t) {
		goto u
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	C = *(*int64)(unsafe.Add(a, uint32(aA+e1)))
	if C == 0 {
		goto u
	}
	if 18444492273895866367 < uint64(C) {
		goto bb
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = C
v:
	dV = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = dW
bc:
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = 1
	aR = *(*float64)(unsafe.Add(a, uint32(b)+992))
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = aR
	G = t + -1
	v = base.F64_add(aQ, aR)
	aa = base.F64_sub(aR, base.F64_sub(v, aQ))
	if t == 0 {
		goto bd
	}
	if base.F64_eq(aa, float64(0)) != 0 {
		t = G
		aA = aA + -8
		aQ = v
		goto a9
	}
bd:
	if t+0 < 1 {
		T = v
		goto d
	}
	if base.F64_lt(aa, float64(0)) == 0 {
		goto be
	}
	o = b + 1040
	cl = *(*int32)(unsafe.Add(a, _consts[1]))
	aB = cl + c
	e3 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if uint32(e3) <= uint32(G) {
		goto bf
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	if uint32(G) < uint32(e4) {
		goto bg
	}
bf:
	bB = 0
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = bB
	*(*int64)(unsafe.Add(a, uint32(o))) = bB
l:
	bD = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = bE
	bF = 0
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bF
	bG = 1
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bD
	e6 = Fn3819(m, b+416, b+400)
	a = m.M
	if e6 == -1 {
		goto bh
	}
be:
	if base.F64_gt(aa, float64(0)) == 0 {
		T = v
		goto d
	}
	p = b + 1040
	cm = *(*int32)(unsafe.Add(a, _consts[1]))
	aC = cm + c
	e7 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if uint32(e7) <= uint32(G) {
		goto bi
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	if uint32(G) < uint32(e8) {
		goto bj
	}
bi:
	bH = 0
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = bH
	*(*int64)(unsafe.Add(a, uint32(p))) = bH
m:
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = bK
	bL = 0
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bL
	bM = 1
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bJ
	fa = Fn3819(m, b+384, b+368)
	a = m.M
	if fa != 1 {
		T = v
		goto d
	}
bh:
	cT = base.F64_add(aa, aa)
	cU = base.F64_add(v, cT)
	if base.F64_ne(cT, base.F64_sub(cU, v)) != 0 {
		T = v
		goto d
	}
	T = cU
	goto d
u:
	bA = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = bA
	goto v
ba:
	dP = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = dS
	Fn1769(m, b+1040, b+448, b+432)
	a = m.M
	e2 = m.ExcPending
	if e2 != 0 {
		goto a
	}
	dT = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = dU
	goto bc
bb:
	if C&4398046511104 != 0 {
		ck = b + 1040
		*(*int64)(unsafe.Add(a, uint32(ck)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ck))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(C)), float64(2.251799813685248e+15))
		goto v
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = int64(uint64(C)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = base.F64_convert_i32_u(base.I32_wrap_i64(C))
	goto v
bg:
	e5 = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	D = *(*int64)(unsafe.Add(a, uint32(cl+e5+G<<3)))
	if D == 0 {
		bC = 0
		*(*int64)(unsafe.Add(a, uint32(o)+8)) = bC
		*(*int64)(unsafe.Add(a, uint32(o))) = bC
		goto l
	}
	if !(18444492273895866367 < uint64(D)) {
		*(*int64)(unsafe.Add(a, uint32(o)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(o))) = D
		goto l
	}
	if D&4398046511104 != 0 {
		Fn3695(m, o, D)
		a = m.M
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = int64(uint64(D)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(o))) = base.F64_convert_i32_u(base.I32_wrap_i64(D))
	goto l
bj:
	e9 = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	E = *(*int64)(unsafe.Add(a, uint32(cm+e9+G<<3)))
	if E == 0 {
		bI = 0
		*(*int64)(unsafe.Add(a, uint32(p)+8)) = bI
		*(*int64)(unsafe.Add(a, uint32(p))) = bI
		goto m
	}
	if !(18444492273895866367 < uint64(E)) {
		*(*int64)(unsafe.Add(a, uint32(p)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(p))) = E
		goto m
	}
	if E&4398046511104 != 0 {
		Fn3695(m, p, E)
		a = m.M
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = int64(uint64(E)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(p))) = base.F64_convert_i32_u(base.I32_wrap_i64(E))
	goto m
M:
	if base.F64_eq(q, math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto bk
	}
	H = k
	goto c
N:
	co = cn
	goto O
bk:
	if k == 2 {
		H = aD
		goto c
	}
	cp = 4
	if k == cp {
		goto bl
	}
	cq = 3
bm:
	H = cq
	goto c
bl:
	cq = cp
	goto bm
P:
	aS = float64(1)
	goto Q
S:
	aT = cW
	goto T
y:
	if base.F64_lt(L, float64(0)) != 0 {
		goto bn
	}
	cr = 2147483647
bo:
	if base.F64_ne(L, L) != 0 {
		goto bp
	}
	cs = cr
bq:
	ct = cs
	goto U
bn:
	cr = -2147483648
	goto bo
bp:
	cs = 0
	goto bq
V:
	cu = 0
	X = cu
	aU = i
	I = cu
	ab = q
	an = float64(0)
br:
	if -1 < X {
		P = X
		goto bs
	}
	if base.F64_gt(an, float64(0)) != 0 {
		goto bt
	}
	cv = 0
bu:
	P = cv
bs:
	if 2147483646 < uint32(P) {
		goto E
	}
	if base.F64_ne(an, base.F64_convert_i32_u(P)) != 0 {
		goto E
	}
	fc = *(*int32)(unsafe.Add(a, uint32(f)))
	if uint32(fc) <= uint32(P) {
		goto w
	}
	fd = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if uint32(fd) <= uint32(P) {
		goto w
	}
	fe = *(*int32)(unsafe.Add(a, uint32(f)+4))
	F = *(*int64)(unsafe.Add(a, uint32(s+fe+P<<3)))
	if F == 0 {
		goto w
	}
	if 18444492273895866367 < uint64(F) {
		goto bv
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = F
x:
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = d5
bw:
	bR = 1
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = bR
	ao = *(*float64)(unsafe.Add(a, uint32(b)+944))
	ac = base.F64_add(ab, ao)
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = ac
	cY = base.F64_abs(ab)
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = cY
	cx = base.F64_lt(cY, base.F64_abs(ao))
	if cx != 0 {
		goto bx
	}
	aV = ab
by:
	if cx != 0 {
		goto bz
	}
	U = ao
bA:
	if base.F64_eq(base.F64_abs(ac), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto bB
	}
	aY = aU
	aZ = ac
	a0 = base.F64_sub(U, base.F64_sub(ac, aV))
bC:
	if base.F64_eq(a0, float64(0)) != 0 {
		ak = I
		goto bD
	}
	bS = 1
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = bS
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = a0
	a1 = base.F64_convert_i32_s(I)
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = a1
	cz = I + 1
	if -1 < I {
		aj = I
		goto bE
	}
	if base.F64_gt(a1, float64(0)) != 0 {
		goto bF
	}
	cA = 0
bG:
	aj = cA
bE:
	if cz < I {
		goto bH
	}
	cB = cz
bI:
	if 2147483646 < uint32(aj) {
		goto F
	}
	if base.F64_ne(a1, base.F64_convert_i32_u(aj)) != 0 {
		goto F
	}
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d7
	Fn3791(m, c, aj, b+16)
	a = m.M
bJ:
	ak = cB
bD:
	cC = X + 1
	if cC < X {
		goto bK
	}
	aE = cC
bL:
	c2 = base.F64_convert_i32_s(aE)
	fh = *(*int32)(unsafe.Add(a, uint32(f)))
	if base.F64_lt(c2, base.F64_convert_i32_u(fh)) != 0 {
		X = aE
		aU = aY
		I = ak
		ab = aZ
		an = c2
		goto br
	}
	cD = 0
	if cD < ak {
		goto bM
	}
	cE = cD
bN:
	Q = cE
	a2 = aY
	a3 = aZ
	goto W
bt:
	cv = -1
	goto bu
w:
	bQ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = bQ
	goto x
E:
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = an
	bP = 1
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = bP
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = d0
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bP
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = d1
	Fn1769(m, b+1040, b+96, b+80)
	a = m.M
	ff = m.ExcPending
	if ff != 0 {
		goto a
	}
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = d3
	goto bw
bv:
	if F&4398046511104 != 0 {
		cw = b + 1040
		*(*int64)(unsafe.Add(a, uint32(cw)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(cw))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(F)), float64(2.251799813685248e+15))
		goto x
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = int64(uint64(F)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = base.F64_convert_i32_u(base.I32_wrap_i64(F))
	goto x
bx:
	aV = ao
	goto by
bz:
	U = ab
	goto bA
bB:
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = 1
	if base.F64_lt(ac, float64(0)) != 0 {
		goto bO
	}
	aW = float64(1)
bP:
	cZ = base.F64_mul(aW, float64(-8.98846567431158e+307))
	ap = base.F64_add(cZ, base.F64_add(cZ, aV))
	cy = base.F64_lt(base.F64_abs(ap), base.F64_abs(U))
	if cy != 0 {
		goto bQ
	}
	aX = U
bR:
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = aX
	c0 = base.F64_add(U, ap)
	if cy != 0 {
		goto bS
	}
	c1 = ap
bT:
	aY = base.F64_add(aU, aW)
	aZ = c0
	a0 = base.F64_sub(aX, base.F64_sub(c0, c1))
	goto bC
bO:
	aW = float64(-1)
	goto bP
bQ:
	aX = ap
	goto bR
bS:
	c1 = U
	goto bT
bF:
	cA = -1
	goto bG
bH:
	cB = 2147483647
	goto bI
F:
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ed
	Fn1774(m, b+1040, b+64, b+48, b+32)
	a = m.M
	fg = m.ExcPending
	if fg != 0 {
		goto a
	}
	goto bJ
bK:
	aE = 2147483647
	goto bL
bM:
	cE = ak
	goto bN
X:
	cF = aG
	goto Y
}
func Fn1618(m *base.Module) int32 {
	a := m.M
	var aD, aE, b, T, c, U, e, d, V, aF, i, aG, k, aH, aI, W int32
	var X, A, aJ, Y, l, aK, aL, aM, Z, aN, aO, aP, aa, aQ, j, n int32
	var B, C, D, ab, ac, aR, aS, E, f, o, F, G, H, ad, ae, aT int32
	var aU, I, aV, J, af, ag, p, aW, aX, aY, ah, aZ, q, ai, a0, aj int32
	var a1, a2, ak, a3, a4, al, r, K, a5, a6, s, am, a7, L, a8, an int32
	var a9, ba, ao, ap, N, bb, aq, t, bc, bd, be, ar, bf, as, u, bg int32
	var bh, bi, at, bj, bk, au, g, v, O, P, Q, av, aw, bl, bm, R int32
	var ax, ay, S int32
	var w, x, bn, az, bo, aA, bp, bq, br, bs, bt int64
	var bu, bv, aB, bw, y, bx, by, bz, aC, h, bA, bB, bC, bD, z float64
	_, _, _, _, _, _, _ = aG, aM, aY, a0, a8, be, bi
	aD = 0
	aE = m.G0
	b = aE - 192
	m.G0 = b
	T = *(*int32)(unsafe.Add(a, _consts[77]))
	*(*int32)(unsafe.Add(a, _consts[77])) = T + 1
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = 72
	w = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = w
	bu = *(*float64)(unsafe.Add(a, _consts[78]))
	c = base.I32_trunc_sat_f64_u(bu)
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = base.F64_convert_i32_u(c)
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = base.F64_convert_i32_s(T)
	x = 1
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = x
	bn = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bn
	U = b + 176
	Fn3799(m, U, c, b+80)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = x
	Fn3799(m, U, c, b+64)
	a = m.M
	e = Fn1617(m, 9, aD)
	a = m.M
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	V = *(*int32)(unsafe.Add(a, _consts[79]))
	aF = *(*int32)(unsafe.Add(a, _consts[80]))
	if aF <= V {
		goto c
	}
	i = V
n:
	aG = 0
	bv = *(*float64)(unsafe.Add(a, _consts[81]))
	k = d + base.I32_trunc_sat_f64_u(bv)
	aB = *(*float64)(unsafe.Add(a, _consts[82]))
	if base.F64_eq(aB, float64(0)) != 0 {
		goto o
	}
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(k+i<<1)+4)))
	W = aH
p:
	X = W & 65535
	if X == 41 {
		goto d
	}
	if X == 124 {
		goto d
	}
	A = Fn1763(m)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	bw = *(*float64)(unsafe.Add(a, _consts[83]))
	Y = base.I32_trunc_sat_f64_u(bw)
	l = d + e*24 + Y
	aK = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if aK != -1 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = A
r:
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = A
	aM = 0
	Z = *(*int32)(unsafe.Add(a, _consts[79]))
	aN = *(*int32)(unsafe.Add(a, _consts[80]))
	if Z < aN {
		i = Z
		goto n
	}
c:
	aQ = *(*int32)(unsafe.Add(a, uint32(d+c)))
	y = base.F64_add(base.F64_convert_i32_u(aQ), float64(-2))
	if base.F64_gt(y, float64(-1)) == 0 {
		goto e
	}
	if base.F64_lt(y, float64(4.294967296e+09)) == 0 {
		goto e
	}
	j = base.I32_trunc_sat_f64_u(y)
	n = *(*int32)(unsafe.Add(a, _consts[1]))
	B = n + c
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	if uint32(C) <= uint32(j) {
		E = n
		goto f
	}
	D = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if uint32(D) <= uint32(j) {
		E = n
		goto f
	}
	if uint32(C) < uint32(D) {
		goto s
	}
	ab = D
t:
	ac = (ab - j) << 3
	if ac == 0 {
		goto u
	}
	aR = *(*int32)(unsafe.Add(a, uint32(B)+4))
	base.MemoryFill(m, n+aR+j<<3, int32(0), ac)
u:
	aS = *(*int32)(unsafe.Add(a, _consts[1]))
	E = aS
f:
	*(*int32)(unsafe.Add(a, uint32(E+c))) = j
	S = e
g:
	m.G0 = b + 192
	return S
v:
	aV = 0
	J = Fn1617(m, 8, aV)
	a = m.M
	af = d + J*24
	bx = *(*float64)(unsafe.Add(a, _consts[83]))
	ag = base.I32_trunc_sat_f64_u(bx)
	p = af + ag
	aW = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if aW != -1 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = e
x:
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = e
	aY = 0
	ah = *(*int32)(unsafe.Add(a, _consts[79]))
	aZ = *(*int32)(unsafe.Add(a, _consts[80]))
	if aZ <= ah {
		goto h
	}
	q = ah
	ai = 0
y:
	a0 = 0
	by = *(*float64)(unsafe.Add(a, _consts[81]))
	aj = d + base.I32_trunc_sat_f64_u(by)
	bz = *(*float64)(unsafe.Add(a, _consts[82]))
	if base.F64_eq(bz, float64(0)) != 0 {
		goto z
	}
	a1 = int32(*(*uint16)(unsafe.Add(a, uint32(aj+q<<1)+4)))
	ak = a1
A:
	if ak != 124 {
		goto h
	}
	a3 = 0
	*(*int32)(unsafe.Add(a, _consts[79])) = q + 1
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = 1
	a4 = *(*int32)(unsafe.Add(a, uint32(d+c)))
	aC = float64(-1)
	h = base.F64_add(base.F64_convert_i32_u(a4), aC)
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = h
	if base.F64_gt(h, aC) == a3 {
		goto i
	}
	if base.F64_lt(h, float64(4.294967296e+09)) == 0 {
		goto i
	}
	r = base.I32_trunc_sat_f64_u(h)
B:
	K = ai + 1
	if 2147483646 < uint32(r) {
		goto j
	}
	if base.F64_ne(h, base.F64_convert_i32_u(r)) != 0 {
		goto j
	}
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = base.F64_convert_i32_u(K)
	az = 1
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = az
	bo = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b))) = bo
	Fn3791(m, c, r, b)
	a = m.M
C:
	a6 = 0
	s = Fn1617(m, 9, a6)
	a = m.M
	am = *(*int32)(unsafe.Add(a, _consts[79]))
	a7 = *(*int32)(unsafe.Add(a, _consts[80]))
	if a7 <= am {
		goto b
	}
	L = am
D:
	a8 = 0
	bA = *(*float64)(unsafe.Add(a, _consts[81]))
	an = d + base.I32_trunc_sat_f64_u(bA)
	bB = *(*float64)(unsafe.Add(a, _consts[82]))
	if base.F64_eq(bB, float64(0)) != 0 {
		goto E
	}
	a9 = int32(*(*uint16)(unsafe.Add(a, uint32(an+L<<1)+4)))
	ao = a9
F:
	ap = ao & 65535
	if ap == 41 {
		goto b
	}
	if ap == 124 {
		goto b
	}
	N = Fn1763(m)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	bC = *(*float64)(unsafe.Add(a, _consts[83]))
	aq = base.I32_trunc_sat_f64_u(bC)
	t = d + s*24 + aq
	bc = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if bc != -1 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = N
H:
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = N
	be = 0
	ar = *(*int32)(unsafe.Add(a, _consts[79]))
	bf = *(*int32)(unsafe.Add(a, _consts[80]))
	if ar < bf {
		L = ar
		goto D
	}
b:
	bD = *(*float64)(unsafe.Add(a, _consts[83]))
	as = base.I32_trunc_sat_f64_u(bD)
	u = af + as
	bg = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if bg != -1 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = s
J:
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = s
	bi = 0
	at = *(*int32)(unsafe.Add(a, _consts[79]))
	bj = *(*int32)(unsafe.Add(a, _consts[80]))
	if at < bj {
		q = at
		ai = K
		goto y
	}
h:
	bk = *(*int32)(unsafe.Add(a, uint32(d+c)))
	z = base.F64_add(base.F64_convert_i32_u(bk), float64(-2))
	if base.F64_gt(z, float64(-1)) == 0 {
		goto k
	}
	if base.F64_lt(z, float64(4.294967296e+09)) == 0 {
		goto k
	}
	g = base.I32_trunc_sat_f64_u(z)
K:
	v = *(*int32)(unsafe.Add(a, _consts[1]))
	O = v + c
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	if uint32(P) <= uint32(g) {
		R = v
		goto l
	}
	Q = *(*int32)(unsafe.Add(a, uint32(O)+8))
	if uint32(Q) <= uint32(g) {
		R = v
		goto l
	}
	if uint32(P) < uint32(Q) {
		goto L
	}
	av = Q
M:
	aw = (av - g) << 3
	if aw == 0 {
		goto N
	}
	bl = *(*int32)(unsafe.Add(a, uint32(O)+4))
	base.MemoryFill(m, v+bl+g<<3, int32(0), aw)
N:
	bm = *(*int32)(unsafe.Add(a, _consts[1]))
	R = bm
l:
	*(*int32)(unsafe.Add(a, uint32(R+c))) = g
	ax = Fn1749(m, J)
	a = m.M
	if ax == -1 {
		goto O
	}
	ay = ax
P:
	S = ay
	goto g
Q:
	if base.F64_eq(aB, float64(0)) != 0 {
		goto R
	}
	aO = int32(*(*uint16)(unsafe.Add(a, uint32(k+i<<1)+4)))
	aa = aO
S:
	if aa == 124 {
		goto v
	}
	goto c
o:
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(k+i)+4)))
	W = aI
	goto p
d:
	goto Q
a:
	return 0
q:
	aL = *(*int32)(unsafe.Add(a, uint32(l)+20))
	*(*int32)(unsafe.Add(a, uint32(d+aL*24+Y)+16)) = A
	goto r
R:
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(k+i)+4)))
	aa = aP
	goto S
e:
	if base.F64_gt(y, float64(0)) != 0 {
		goto T
	}
	f = 0
U:
	o = *(*int32)(unsafe.Add(a, _consts[1]))
	F = o + c
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	if uint32(G) <= uint32(f) {
		I = o
		goto m
	}
	H = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if uint32(H) <= uint32(f) {
		I = o
		goto m
	}
	if uint32(G) < uint32(H) {
		goto V
	}
	ad = H
W:
	ae = (ad - f) << 3
	if ae == 0 {
		goto X
	}
	aT = *(*int32)(unsafe.Add(a, uint32(F)+4))
	base.MemoryFill(m, o+aT+f<<3, int32(0), ae)
X:
	aU = *(*int32)(unsafe.Add(a, _consts[1]))
	I = aU
m:
	*(*int32)(unsafe.Add(a, uint32(I+c))) = f
	S = e
	goto g
s:
	ab = C
	goto t
T:
	f = -1
	goto U
V:
	ad = G
	goto W
w:
	aX = *(*int32)(unsafe.Add(a, uint32(p)+20))
	*(*int32)(unsafe.Add(a, uint32(d+aX*24+ag)+16)) = e
	goto x
z:
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(aj+q)+4)))
	ak = a2
	goto A
i:
	if base.F64_gt(h, float64(0)) != 0 {
		goto Y
	}
	al = 0
Z:
	r = al
	goto B
Y:
	al = -1
	goto Z
j:
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = base.F64_convert_i32_u(K)
	aA = 1
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aA
	bp = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aA
	bt = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bt
	Fn1774(m, b+176, b+48, b+32, b+16)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	goto C
E:
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(an+L)+4)))
	ao = ba
	goto F
G:
	bd = *(*int32)(unsafe.Add(a, uint32(t)+20))
	*(*int32)(unsafe.Add(a, uint32(d+bd*24+aq)+16)) = N
	goto H
I:
	bh = *(*int32)(unsafe.Add(a, uint32(u)+20))
	*(*int32)(unsafe.Add(a, uint32(d+bh*24+as)+16)) = s
	goto J
k:
	if base.F64_gt(z, float64(0)) != 0 {
		goto aa
	}
	au = 0
ab:
	g = au
	goto K
aa:
	au = -1
	goto ab
L:
	av = P
	goto M
O:
	ay = J
	goto P
}
func Fn1654(m *base.Module, l0 int32) {
	m.Wasi_snapshot_preview1.Proc_exit(m, l0)
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1763(m *base.Module) int32 {
	a := m.M
	var ef, eg, b, l, c, g, eh, ei, ej, ek, el, em, T, ax, bg, en int32
	var bh, eo, U, ep, eq, er, es, et, eu, V, bi, bj, ev, ew, ex, ey int32
	var ez, eA, W, eB, eC, bk, eD, eE, bl, eF, bm, f, n, eG, bn, eH int32
	var eI, ay, X, az, eJ, bo, Y, eK, eL, eM, B, eN, eO, eP, eQ, eR int32
	var eS, eT, eU, bp, bq, eV, eW, Z, eX, eY, eZ, e0, e1, e2, e3, br int32
	var aa, bs, aA, aB, e4, bt, ab, e5, e6, e7, C, e8, e9, fa, fb, fc int32
	var fd, fe, ff, bu, bv, fg, fh, aC, fi, fj, bw, bx, aD, fk, by, ac int32
	var fl, fm, fn, u, fo, fp, fq, fr, fs, ft, fu, fv, bz, bA, fw, fx int32
	var ad, bB, i, D, E, fy, fz, ae, o, p, fA, fB, bC, bD, bE, bF int32
	var af, j, bG, bH, bI, bJ, bK, aE, fC, ag, fD, fE, bL, bM, fF, aF int32
	var fG, bN, ah, fH, F, fI, fJ, fK, fL, fM, fN, fO, fP, bO, bP, fQ int32
	var fR, fS, aG, fT, fU, fV, bQ, bR, fW, fX, fY, bS, fZ, f0, f1, f2 int32
	var f3, f4, aH, f5, f6, f7, f8, f9, ga, gb, d, bT, bU, aI, gc, bV int32
	var q, gd, bW, ai, aJ, v, ge, gf, gg, gh, gi, gj, gk, G, bX, aK int32
	var gl, gm, bY, bZ, gn, gp, H, gq, b0, b1, b2, gr, b3, b4, b5, aL int32
	var gs, b6, r, gt, b7, aj, aM, w, gu, gv, gw, gx, gy, gz, gA, I int32
	var b8, aN, gB, gC, b9, ca, gD, gE, gF, cb, cc, cd, gG, ce, cf, cg int32
	var aO, gH, ch, s, gI, ci, ak, aP, x, gJ, gK, gL, gM, gN, gO, gP int32
	var J, cj, aQ, gQ, gR, ck, cl, gS, gT, gU, cm, cn, co, gV, gW, cp int32
	var gX, aR, aS, cq, y, aT, cr, gY, cs, K, ct, cu, cv, cw, cx, cy int32
	var cz, gZ, cA, cB, aU, cC, cD, cE, cF, cG, aV, g0, al, am, cH, an int32
	var z, cI, aW, aX, cJ, cK, cL, g1, cM, cN, cO, cP, cQ, cR, cS, cT int32
	var L, cU, aY, aZ, g2, g3, ao, a0, g4, cV, ap, a1, a2, cW, cX, cY int32
	var g5, g6, cZ, c0, c1, c2, c3, g7, g8, c4, aq, c5, c6, a3, ar, a4 int32
	var g9, ha, hb, c7, c8, c9, da, hc, hd, db, dc, a5, dd, de, df, he int32
	var dg, dh, hf, hg, hh, hi, di, hj, hk, hl, hm, hn, ho, k, a6, hp int32
	var hq, a7, a8, hr, hs, ht, hu, hv, hw, a9, dj, h, N, hx, hy, ba int32
	var hz, hA, hB, as, at, hC, dk, dl, dm, dn, hD, hE, bb, hF, do, dp int32
	var hG, hH, hI, dq, dr, ds, hJ, dt, du, hK, hL, hM, hN, hO, hP, hQ int32
	var hR, hS, hT, hU, t, hV, au, hW, dv, dw, dx, bc, hX, dy, av, hY int32
	var hZ, h0, O, h1, h2, dz, h3, h4, dA, h5, h6, e, h7 int32
	var dB, h8, h9, dC, dD, ia, ib, dE, dF, dG, dH, dI, dJ, dK, dL, dM int64
	var dN, dO, dP, dQ, dR, dS, dT, dU, dV, dW, dX, dY, dZ, d0, d1, d2 int64
	var d3, d4, d5 int64
	var ic, id, ie, ig, ih, ii, aw, d6, d7, bd, ij, ik, il, im, in, io float64
	var ip, iq, ir, is, it, iu, iv, iw, ix, iy, A, be, d8, d9, P, iz float64
	var iA, iB, iC, iD, Q, ea, iE, R, eb, iF, S, ec, iG, iH, iI, iJ float64
	var bf, ed, ee, iK, iL, iM, iN, iO, iP, iQ, iR, iS, iT, iU, iV, iW float64
	var iX, iY, iZ, i0, i1 float64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = ef, eh, ek, ep, es, eC, eE, eG, eM, eP, eS, eY, e1, e7, fa, fd
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = fh, fn, fq, ft, fC, fE, fH, fK, fN, fU, fV, gb, gn, gp, gr, gD
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = gE, gG, gS, gT, gV, gX, g0, g5, g7, g9, hc, hj, hm, hr, hu, hx
	_, _, _ = hB, h0, h2
	ef = 0
	dB = 0
	eg = m.G0
	b = eg - 464
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = dB
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = dB
	l = *(*int32)(unsafe.Add(a, _consts[84]))
	c = *(*int32)(unsafe.Add(a, _consts[79]))
	g = *(*int32)(unsafe.Add(a, _consts[80]))
	if g <= c {
		T = -1
		goto j
	}
	ic = *(*float64)(unsafe.Add(a, _consts[82]))
	if base.F64_eq(ic, float64(0)) != 0 {
		goto Q
	}
	eh = 0
	ei = *(*int32)(unsafe.Add(a, _consts[1]))
	id = *(*float64)(unsafe.Add(a, _consts[81]))
	ej = int32(*(*uint16)(unsafe.Add(a, uint32(ei+base.I32_trunc_sat_f64_u(id)+c<<1)+4)))
	T = ej
j:
	ax = l & 144
	bg = l << 2 & 16
	switch T + -36 {
	case 0:
		goto R
	default:
	case 4:
		goto S
	case 6, 7, 27:
		goto T
	case 10:
		goto U
	case 55:
		goto V
	case 56:
		goto W
	case 58:
		goto X
	case 87:
		goto Y
	}
	if ax == 0 {
		goto k
	}
	if T&-33 == 93 {
		goto Z
	}
k:
	di = *(*int32)(unsafe.Add(a, _consts[80]))
	if di <= c {
		k = -1
		goto l
	}
	iO = *(*float64)(unsafe.Add(a, _consts[82]))
	if base.F64_eq(iO, float64(0)) != 0 {
		goto aa
	}
	hj = 0
	hk = *(*int32)(unsafe.Add(a, _consts[1]))
	iP = *(*float64)(unsafe.Add(a, _consts[81]))
	hl = int32(*(*uint16)(unsafe.Add(a, uint32(hk+base.I32_trunc_sat_f64_u(iP)+c<<1)+4)))
	k = hl
l:
	a6 = 1
	*(*int32)(unsafe.Add(a, _consts[85])) = a6
	if k&-1024 != 55296 {
		h = k
		N = a6
		goto d
	}
	hp = 0
	hq = *(*int32)(unsafe.Add(a, _consts[84]))
	if hq&144 == hp {
		h = k
		N = a6
		goto d
	}
	a7 = 1
	a8 = c + a7
	if di <= a8 {
		h = k
		N = a7
		goto d
	}
	iR = *(*float64)(unsafe.Add(a, _consts[82]))
	if base.F64_eq(iR, float64(0)) != 0 {
		goto ab
	}
	hr = 0
	hs = *(*int32)(unsafe.Add(a, _consts[1]))
	iS = *(*float64)(unsafe.Add(a, _consts[81]))
	ht = int32(*(*uint16)(unsafe.Add(a, uint32(hs+base.I32_trunc_sat_f64_u(iS)+a8<<1)+4)))
	a9 = ht
ac:
	if a9&64512 != 56320 {
		h = k
		N = a7
		goto d
	}
	dj = 2
	*(*int32)(unsafe.Add(a, _consts[85])) = dj
	h = k<<10 + a9 + -56613888
	N = dj
d:
	hx = 0
	*(*int32)(unsafe.Add(a, _consts[79])) = N + c
	hy = m.G0
	ba = hy - 16
	m.G0 = ba
	hz = int32(*(*uint8)(unsafe.Add(a, _consts[84])))
	if hz&2 != 0 {
		goto ad
	}
	hA = *(*int32)(unsafe.Add(a, _consts[1]))
	ds = hA
ae:
	hJ = 0
	dt = Fn1617(m, 1, hJ)
	a = m.M
	iX = *(*float64)(unsafe.Add(a, _consts[83]))
	*(*int32)(unsafe.Add(a, uint32(ds+dt*24+base.I32_trunc_sat_f64_u(iX))+4)) = h
	du = dt
af:
	m.G0 = ba + 16
	hK = Fn1761(m, du)
	a = m.M
	hL = m.ExcPending
	if hL != 0 {
		goto a
	}
	e = hK
b:
	m.G0 = b + 464
	return e
Q:
	ek = 0
	el = *(*int32)(unsafe.Add(a, _consts[1]))
	ie = *(*float64)(unsafe.Add(a, _consts[81]))
	em = int32(*(*uint8)(unsafe.Add(a, uint32(el+base.I32_trunc_sat_f64_u(ie)+c)+4)))
	T = em
	goto j
m:
	d4 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = d4
	d5 = 4676438457210372096
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = d5
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = d5
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = d4
	Fn1728(m, O, b+144)
	a = m.M
	h7 = m.ExcPending
	if h7 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	hW = 0
	*(*int32)(unsafe.Add(a, _consts[79])) = W
	dv = *(*int32)(unsafe.Add(a, _consts[86]))
	*(*int32)(unsafe.Add(a, _consts[86])) = dv + 1
	dw = Fn1617(m, 6, hW)
	a = m.M
	dx = au + dw*24
	iY = *(*float64)(unsafe.Add(a, _consts[83]))
	*(*int32)(unsafe.Add(a, uint32(dx+base.I32_trunc_sat_f64_u(iY))+4)) = dv
	bc = Fn1618(m)
	a = m.M
	hX = m.ExcPending
	if hX != 0 {
		goto a
	}
	iZ = *(*float64)(unsafe.Add(a, _consts[83]))
	dy = base.I32_trunc_sat_f64_u(iZ)
	av = dx + dy
	hY = *(*int32)(unsafe.Add(a, uint32(av)+12))
	if hY != -1 {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(av)+12)) = bc
ah:
	*(*int32)(unsafe.Add(a, uint32(av)+20)) = bc
	h0 = 0
	O = *(*int32)(unsafe.Add(a, _consts[79]))
	h1 = *(*int32)(unsafe.Add(a, _consts[80]))
	if h1 <= O {
		goto m
	}
	h2 = 0
	i0 = *(*float64)(unsafe.Add(a, _consts[81]))
	dz = au + base.I32_trunc_sat_f64_u(i0)
	i1 = *(*float64)(unsafe.Add(a, _consts[82]))
	if base.F64_eq(i1, float64(0)) != 0 {
		goto ai
	}
	h3 = int32(*(*uint16)(unsafe.Add(a, uint32(dz+O<<1)+4)))
	dA = h3
aj:
	if dA != 41 {
		goto m
	}
	*(*int32)(unsafe.Add(a, _consts[79])) = O + 1
	h5 = Fn1761(m, dw)
	a = m.M
	h6 = m.ExcPending
	if h6 != 0 {
		goto a
	}
	e = h5
	goto b
c:
	d2 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = d2
	d3 = 4676448352815022080
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = d3
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d2
	Fn1728(m, t, b+16)
	a = m.M
	hV = m.ExcPending
	if hV != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	d0 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = d0
	d1 = 4676493432791760896
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = d1
	*(*int64)(unsafe.Add(a, uint32(b))) = d1
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = d0
	Fn1728(m, c, b)
	a = m.M
	hU = m.ExcPending
	if hU != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	dY = 195
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = dY
	dZ = 4676487935233622016
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = dZ
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = dZ
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = dY
	Fn1728(m, c, b+224)
	a = m.M
	hT = m.ExcPending
	if hT != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
al:
	dW = 195
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = dW
	dX = 4676493432791760896
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = dX
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = dX
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = dW
	Fn1728(m, c, b+208)
	a = m.M
	hS = m.ExcPending
	if hS != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	dU = 195
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = dU
	dV = 4676438457210372096
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = dV
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dV
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dU
	Fn1728(m, ah, b+32)
	a = m.M
	hR = m.ExcPending
	if hR != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
am:
	dS = 195
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = dS
	dT = 4676459347931299840
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = dT
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dT
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dS
	Fn1728(m, aE, b+48)
	a = m.M
	hQ = m.ExcPending
	if hQ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
an:
	dQ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = dQ
	dR = 4676452750861533184
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = dR
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dR
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dQ
	Fn1728(m, j, b+64)
	a = m.M
	hP = m.ExcPending
	if hP != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	dO = 195
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = dO
	dP = 4676438457210372096
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = dP
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dP
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dO
	Fn1728(m, u, b+96)
	a = m.M
	hO = m.ExcPending
	if hO != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	dM = 195
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = dM
	dN = 4676438457210372096
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = dN
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dN
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = dM
	Fn1728(m, aA, b+128)
	a = m.M
	hN = m.ExcPending
	if hN != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	dK = 195
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = dK
	dL = 4676438457210372096
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = dL
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dL
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dK
	Fn1728(m, X, b+80)
	a = m.M
	hM = m.ExcPending
	if hM != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	if ax != 0 {
		goto al
	}
	Fn1762(m, b+448)
	a = m.M
	hi = m.ExcPending
	if hi != 0 {
		goto a
	}
	iN = *(*float64)(unsafe.Add(a, uint32(b)+448))
	if base.F64_ne(iN, float64(0)) != 0 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, _consts[79])) = c
	goto k
T:
	dI = 195
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = dI
	dJ = 4676487935233622016
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = dJ
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = dJ
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = dI
	Fn1728(m, c, b+192)
	a = m.M
	hh = m.ExcPending
	if hh != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
U:
	f7 = 0
	*(*int32)(unsafe.Add(a, _consts[79])) = c + 1
	if l&8 == f7 {
		goto ao
	}
	f8 = Fn1617(m, 3, 0)
	a = m.M
	f9 = Fn1761(m, f8)
	a = m.M
	ga = m.ExcPending
	if ga != 0 {
		goto a
	}
	e = f9
	goto b
V:
	fS = 0
	*(*int32)(unsafe.Add(a, _consts[79])) = c + 1
	if l&128 == fS {
		goto ap
	}
	aG = Fn1758(m)
	a = m.M
	fT = m.ExcPending
	if fT != 0 {
		goto a
	}
	dC = 0
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = dC
	dD = 1
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = dD
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = dD
	fU = 0
	ia = *(*int64)(unsafe.Add(a, _consts[87]))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ia
	fV = 8
	ib = *(*int64)(unsafe.Add(a, _consts[88]))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ib
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = dC
	iD = *(*float64)(unsafe.Add(a, _consts[87]))
	dE = int64(*(*uint32)(unsafe.Add(a, _consts[88])))
	bQ = Fn3821(m, b+176, b+160)
	a = m.M
	if bQ != 2 {
		bS = bQ
		goto aq
	}
	if dE == 2 {
		goto s
	}
	if dE&4294967167 != 67 {
		goto s
	}
	bR = base.I32_trunc_sat_f64_u(iD)
	if bR == 0 {
		aH = aG
		goto f
	}
	fW = 0
	fX = *(*int32)(unsafe.Add(a, _consts[1]))
	fY = *(*int32)(unsafe.Add(a, uint32(fX+bR)))
	bS = base.B2i32(fY == fW)
aq:
	if bS != 0 {
		aH = aG
		goto f
	}
s:
	fZ = Fn1628(m, aG)
	a = m.M
	f0 = m.ExcPending
	if f0 != 0 {
		goto a
	}
	f1 = Fn1761(m, fZ)
	a = m.M
	f2 = m.ExcPending
	if f2 != 0 {
		goto a
	}
	e = f1
	goto b
S:
	W = c + 1
	if W < g {
		goto ar
	}
	eB = *(*int32)(unsafe.Add(a, _consts[1]))
	au = eB
	goto n
W:
	U = c + 1
	if g <= U {
		V = -1
		goto t
	}
	ig = *(*float64)(unsafe.Add(a, _consts[82]))
	if base.F64_eq(ig, float64(0)) != 0 {
		goto as
	}
	ep = 0
	eq = *(*int32)(unsafe.Add(a, _consts[1]))
	ih = *(*float64)(unsafe.Add(a, _consts[81]))
	er = int32(*(*uint16)(unsafe.Add(a, uint32(eq+base.I32_trunc_sat_f64_u(ih)+U<<1)+4)))
	V = er
t:
	bi = l << 3 & 16
	if V == 66 {
		goto at
	}
	if V != 98 {
		goto au
	}
	bj = 2
	*(*int32)(unsafe.Add(a, _consts[79])) = c + bj
	ev = Fn1617(m, 4, bi|bj)
	a = m.M
	e = ev
	goto b
R:
	bh = 1
	*(*int32)(unsafe.Add(a, _consts[79])) = c + bh
	eo = Fn1617(m, 4, bg|bh)
	a = m.M
	e = eo
	goto b
X:
	*(*int32)(unsafe.Add(a, _consts[79])) = c + 1
	en = Fn1617(m, 4, bg)
	a = m.M
	e = en
	goto b
as:
	es = 0
	et = *(*int32)(unsafe.Add(a, _consts[1]))
	ii = *(*float64)(unsafe.Add(a, _consts[81]))
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(et+base.I32_trunc_sat_f64_u(ii)+U)+4)))
	V = eu
	goto t
au:
	*(*int32)(unsafe.Add(a, _consts[79])) = U
	ex = Fn1752(m)
	a = m.M
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
	ez = Fn1761(m, ex)
	a = m.M
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
	e = ez
	goto b
at:
	*(*int32)(unsafe.Add(a, _consts[79])) = c + 2
	ew = Fn1617(m, 4, bi|3)
	a = m.M
	e = ew
	goto b
a:
	return 0
ar:
	aw = *(*float64)(unsafe.Add(a, _consts[82]))
	if base.F64_eq(aw, float64(0)) != 0 {
		goto av
	}
	eC = 0
	bk = *(*int32)(unsafe.Add(a, _consts[1]))
	d6 = *(*float64)(unsafe.Add(a, _consts[81]))
	eD = int32(*(*uint16)(unsafe.Add(a, uint32(bk+base.I32_trunc_sat_f64_u(d6)+W<<1)+4)))
	bm = eD
	f = bk
	bd = d6
aw:
	if bm != 63 {
		au = f
		goto n
	}
	n = c + 2
	eG = base.B2i32(g <= n)
	if g <= n {
		goto ax
	}
	bn = f + base.I32_trunc_sat_f64_u(bd)
	if base.F64_eq(aw, float64(0)) != 0 {
		goto ay
	}
	eH = int32(*(*uint16)(unsafe.Add(a, uint32(bn+n<<1)+4)))
	ay = eH
az:
	switch ay + -33 {
	case 0, 28:
		goto aA
	default:
	case 27:
		goto aB
	}
ax:
	if g <= n {
		t = c
		goto c
	}
	ad = f + base.I32_trunc_sat_f64_u(bd)
	bB = 0
	i = n
	D = bB
	E = bB
	A = float64(0)
aC:
	if base.F64_ne(aw, float64(0)) != 0 {
		goto aD
	}
	fy = int32(*(*uint8)(unsafe.Add(a, uint32(ad+i)+4)))
	ae = fy
aE:
	o = 8
	switch ae + -105 {
	case 0:
		bE = i
		d8 = A
		goto u
	case 1, 2, 3, 5, 6, 7, 8, 9:
		goto aF
	case 4:
		bF = i
		d9 = A
		goto v
	case 10:
		af = i
		j = o
		P = A
		goto e
	default:
	}
	if ae == 58 {
		goto aG
	}
aF:
	if base.F64_ne(A, float64(0)) != 0 {
		t = o
		goto c
	}
	if ae != 45 {
		t = o
		goto c
	}
	p = i + 1
	if g <= p {
		t = o
		goto c
	}
	if base.F64_eq(aw, float64(0)) != 0 {
		goto aH
	}
	fA = int32(*(*uint16)(unsafe.Add(a, uint32(ad+p<<1)+4)))
	bC = fA
aI:
	be = float64(1)
	bD = bC & 65535
	switch bD + -105 {
	case 0:
		bE = p
		d8 = be
		goto u
	case 1, 2, 3, 5, 6, 7, 8, 9:
		t = o
		goto c
	case 4:
		bF = p
		d9 = be
		goto v
	case 10:
		af = p
		j = o
		P = be
		goto e
	default:
	}
	if bD == 58 {
		goto aJ
	}
	t = o
	goto c
av:
	eE = 0
	bl = *(*int32)(unsafe.Add(a, _consts[1]))
	d7 = *(*float64)(unsafe.Add(a, _consts[81]))
	eF = int32(*(*uint8)(unsafe.Add(a, uint32(bl+base.I32_trunc_sat_f64_u(d7)+W)+4)))
	bm = eF
	f = bl
	bd = d7
	goto aw
ay:
	eI = int32(*(*uint8)(unsafe.Add(a, uint32(bn+n)+4)))
	ay = eI
	goto az
aB:
	Z = c + 3
	if g <= Z {
		goto w
	}
	eX = *(*int32)(unsafe.Add(a, _consts[80]))
	if eX <= Z {
		br = -1
		goto x
	}
	in = *(*float64)(unsafe.Add(a, _consts[82]))
	if base.F64_eq(in, float64(0)) != 0 {
		goto aK
	}
	eY = 0
	eZ = *(*int32)(unsafe.Add(a, _consts[1]))
	io = *(*float64)(unsafe.Add(a, _consts[81]))
	e0 = int32(*(*uint16)(unsafe.Add(a, uint32(eZ+base.I32_trunc_sat_f64_u(io)+Z<<1)+4)))
	aa = e0
aL:
	if aa == 61 {
		goto aM
	}
	if aa != 33 {
		goto w
	}
aM:
	*(*int32)(unsafe.Add(a, _consts[79])) = c + 4
	if aa == 33 {
		goto aN
	}
	bs = 2
aO:
	aA = Fn1617(m, 7, bs)
	a = m.M
	aB = Fn1618(m)
	a = m.M
	e4 = m.ExcPending
	if e4 != 0 {
		goto a
	}
	iq = *(*float64)(unsafe.Add(a, _consts[83]))
	bt = base.I32_trunc_sat_f64_u(iq)
	ab = f + aA*24 + bt
	e5 = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	if e5 != -1 {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = aB
aQ:
	*(*int32)(unsafe.Add(a, uint32(ab)+20)) = aB
	e7 = 0
	C = *(*int32)(unsafe.Add(a, _consts[79]))
	e8 = *(*int32)(unsafe.Add(a, _consts[80]))
	if e8 <= C {
		goto q
	}
	e9 = *(*int32)(unsafe.Add(a, _consts[80]))
	if e9 <= C {
		bu = -1
		goto y
	}
	ir = *(*float64)(unsafe.Add(a, _consts[82]))
	if base.F64_eq(ir, float64(0)) != 0 {
		goto aR
	}
	fa = 0
	fb = *(*int32)(unsafe.Add(a, _consts[1]))
	is = *(*float64)(unsafe.Add(a, _consts[81]))
	fc = int32(*(*uint16)(unsafe.Add(a, uint32(fb+base.I32_trunc_sat_f64_u(is)+C<<1)+4)))
	bv = fc
aS:
	if bv != 41 {
		goto q
	}
	*(*int32)(unsafe.Add(a, _consts[79])) = C + 1
	e = aA
	goto b
aA:
	*(*int32)(unsafe.Add(a, _consts[79])) = c + 3
	X = Fn1617(m, 7, base.B2i32(ay == 33))
	a = m.M
	az = Fn1618(m)
	a = m.M
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	ij = *(*float64)(unsafe.Add(a, _consts[83]))
	bo = base.I32_trunc_sat_f64_u(ij)
	Y = f + X*24 + bo
	eK = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	if eK != -1 {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = az
aU:
	*(*int32)(unsafe.Add(a, uint32(Y)+20)) = az
	eM = 0
	B = *(*int32)(unsafe.Add(a, _consts[79]))
	eN = *(*int32)(unsafe.Add(a, _consts[80]))
	if eN <= B {
		goto r
	}
	eO = *(*int32)(unsafe.Add(a, _consts[80]))
	if eO <= B {
		bp = -1
		goto z
	}
	ik = *(*float64)(unsafe.Add(a, _consts[82]))
	if base.F64_eq(ik, float64(0)) != 0 {
		goto aV
	}
	eP = 0
	eQ = *(*int32)(unsafe.Add(a, _consts[1]))
	il = *(*float64)(unsafe.Add(a, _consts[81]))
	eR = int32(*(*uint16)(unsafe.Add(a, uint32(eQ+base.I32_trunc_sat_f64_u(il)+B<<1)+4)))
	bq = eR
aW:
	if bq != 41 {
		goto r
	}
	*(*int32)(unsafe.Add(a, _consts[79])) = B + 1
	if ax != 0 {
		e = X
		goto b
	}
	eV = Fn1761(m, X)
	a = m.M
	eW = m.ExcPending
	if eW != 0 {
		goto a
	}
	e = eV
	goto b
aT:
	eL = *(*int32)(unsafe.Add(a, uint32(Y)+20))
	*(*int32)(unsafe.Add(a, uint32(f+eL*24+bo)+16)) = az
	goto aU
z:
	bq = bp
	goto aW
aV:
	eS = 0
	eT = *(*int32)(unsafe.Add(a, _consts[1]))
	im = *(*float64)(unsafe.Add(a, _consts[81]))
	eU = int32(*(*uint8)(unsafe.Add(a, uint32(eT+base.I32_trunc_sat_f64_u(im)+B)+4)))
	bp = eU
	goto z
w:
	*(*int32)(unsafe.Add(a, _consts[79])) = n
	Fn1753(m, b+432)
	a = m.M
	fg = m.ExcPending
	if fg != 0 {
		goto a
	}
	fh = 0
	aC = *(*int32)(unsafe.Add(a, _consts[86]))
	*(*int32)(unsafe.Add(a, _consts[86])) = aC + 1
	h8 = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = h8
	h9 = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = h9
	Fn1727(m, b+448, b+112, aC)
	a = m.M
	fi = m.ExcPending
	if fi != 0 {
		goto a
	}
	fj = 0
	bw = Fn1617(m, 6, fj)
	a = m.M
	bx = f + bw*24
	iu = *(*float64)(unsafe.Add(a, _consts[83]))
	*(*int32)(unsafe.Add(a, uint32(bx+base.I32_trunc_sat_f64_u(iu))+4)) = aC
	aD = Fn1618(m)
	a = m.M
	fk = m.ExcPending
	if fk != 0 {
		goto a
	}
	iv = *(*float64)(unsafe.Add(a, _consts[83]))
	by = base.I32_trunc_sat_f64_u(iv)
	ac = bx + by
	fl = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	if fl != -1 {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = aD
aY:
	*(*int32)(unsafe.Add(a, uint32(ac)+20)) = aD
	fn = 0
	u = *(*int32)(unsafe.Add(a, _consts[79]))
	fo = *(*int32)(unsafe.Add(a, _consts[80]))
	if fo <= u {
		goto p
	}
	fp = *(*int32)(unsafe.Add(a, _consts[80]))
	if fp <= u {
		bz = -1
		goto A
	}
	iw = *(*float64)(unsafe.Add(a, _consts[82]))
	if base.F64_eq(iw, float64(0)) != 0 {
		goto aZ
	}
	fq = 0
	fr = *(*int32)(unsafe.Add(a, _consts[1]))
	ix = *(*float64)(unsafe.Add(a, _consts[81]))
	fs = int32(*(*uint16)(unsafe.Add(a, uint32(fr+base.I32_trunc_sat_f64_u(ix)+u<<1)+4)))
	bA = fs
a0:
	if bA != 41 {
		goto p
	}
	*(*int32)(unsafe.Add(a, _consts[79])) = u + 1
	fw = Fn1761(m, bw)
	a = m.M
	fx = m.ExcPending
	if fx != 0 {
		goto a
	}
	e = fw
	goto b
x:
	aa = br
	goto aL
aK:
	e1 = 0
	e2 = *(*int32)(unsafe.Add(a, _consts[1]))
	ip = *(*float64)(unsafe.Add(a, _consts[81]))
	e3 = int32(*(*uint8)(unsafe.Add(a, uint32(e2+base.I32_trunc_sat_f64_u(ip)+Z)+4)))
	br = e3
	goto x
aN:
	bs = 3
	goto aO
aP:
	e6 = *(*int32)(unsafe.Add(a, uint32(ab)+20))
	*(*int32)(unsafe.Add(a, uint32(f+e6*24+bt)+16)) = aB
	goto aQ
y:
	bv = bu
	goto aS
aR:
	fd = 0
	fe = *(*int32)(unsafe.Add(a, _consts[1]))
	it = *(*float64)(unsafe.Add(a, _consts[81]))
	ff = int32(*(*uint8)(unsafe.Add(a, uint32(fe+base.I32_trunc_sat_f64_u(it)+C)+4)))
	bu = ff
	goto y
aX:
	fm = *(*int32)(unsafe.Add(a, uint32(ac)+20))
	*(*int32)(unsafe.Add(a, uint32(f+fm*24+by)+16)) = aD
	goto aY
A:
	bA = bz
	goto a0
aZ:
	ft = 0
	fu = *(*int32)(unsafe.Add(a, _consts[1]))
	iy = *(*float64)(unsafe.Add(a, _consts[81]))
	fv = int32(*(*uint8)(unsafe.Add(a, uint32(fu+base.I32_trunc_sat_f64_u(iy)+u)+4)))
	bz = fv
	goto A
B:
	if aE != 0 {
		goto C
	}
	if E != 0 {
		goto C
	}
	if D == 0 {
		goto am
	}
C:
	fC = 0
	*(*int32)(unsafe.Add(a, _consts[79])) = bK + 1
	*(*int32)(unsafe.Add(a, _consts[84])) = (l | E) & (D ^ -1)
	ag = Fn1618(m)
	a = m.M
	fD = m.ExcPending
	if fD != 0 {
		goto a
	}
	fE = 0
	*(*int32)(unsafe.Add(a, _consts[84])) = l
	iz = *(*float64)(unsafe.Add(a, _consts[83]))
	bL = base.I32_trunc_sat_f64_u(iz)
	bM = f + ag*24 + bL
	fF = int32(*(*uint8)(unsafe.Add(a, uint32(bM))))
	if fF != 9 {
		ah = ag
		goto D
	}
	aF = *(*int32)(unsafe.Add(a, uint32(bM)+12))
	if aF == -1 {
		ah = ag
		goto D
	}
	fG = *(*int32)(unsafe.Add(a, uint32(f+aF*24+bL)+16))
	if fG == -1 {
		goto a1
	}
	bN = ag
a2:
	ah = bN
D:
	fH = 0
	F = *(*int32)(unsafe.Add(a, _consts[79]))
	fI = *(*int32)(unsafe.Add(a, _consts[80]))
	if fI <= F {
		goto o
	}
	fJ = *(*int32)(unsafe.Add(a, _consts[80]))
	if fJ <= F {
		bO = -1
		goto E
	}
	iA = *(*float64)(unsafe.Add(a, _consts[82]))
	if base.F64_eq(iA, float64(0)) != 0 {
		goto a3
	}
	fK = 0
	fL = *(*int32)(unsafe.Add(a, _consts[1]))
	iB = *(*float64)(unsafe.Add(a, _consts[81]))
	fM = int32(*(*uint16)(unsafe.Add(a, uint32(fL+base.I32_trunc_sat_f64_u(iB)+F<<1)+4)))
	bP = fM
a4:
	if bP != 41 {
		goto o
	}
	*(*int32)(unsafe.Add(a, _consts[79])) = F + 1
	fQ = Fn1761(m, ah)
	a = m.M
	fR = m.ExcPending
	if fR != 0 {
		goto a
	}
	e = fQ
	goto b
aJ:
	bK = p
	aE = 0
	goto B
aG:
	bK = i
	aE = base.F64_eq(A, float64(0))
	goto B
aD:
	fz = int32(*(*uint16)(unsafe.Add(a, uint32(ad+i<<1)+4)))
	ae = fz
	goto aE
e:
	if j&(D|E) != 0 {
		goto an
	}
	bG = base.F64_ne(P, float64(0))
	if bG != 0 {
		goto a5
	}
	bH = 0
a6:
	if bG != 0 {
		goto a7
	}
	bI = j
a8:
	bJ = af + 1
	if bJ < g {
		i = bJ
		D = bH | D
		E = bI | E
		A = P
		goto aC
	}
	t = j
	goto c
v:
	af = bF
	j = 4
	P = d9
	goto e
u:
	af = bE
	j = 2
	P = d8
	goto e
aH:
	fB = int32(*(*uint8)(unsafe.Add(a, uint32(ad+p)+4)))
	bC = fB
	goto aI
a5:
	bH = j
	goto a6
a7:
	bI = 0
	goto a8
a1:
	bN = aF
	goto a2
E:
	bP = bO
	goto a4
a3:
	fN = 0
	fO = *(*int32)(unsafe.Add(a, _consts[1]))
	iC = *(*float64)(unsafe.Add(a, _consts[81]))
	fP = int32(*(*uint8)(unsafe.Add(a, uint32(fO+base.I32_trunc_sat_f64_u(iC)+F)+4)))
	bO = fP
	goto E
f:
	f5 = Fn1761(m, aH)
	a = m.M
	f6 = m.ExcPending
	if f6 != 0 {
		goto a
	}
	e = f5
	goto b
ap:
	f3 = Fn1754(m)
	a = m.M
	f4 = m.ExcPending
	if f4 != 0 {
		goto a
	}
	aH = f3
	goto f
ao:
	gb = 0
	d = *(*int32)(unsafe.Add(a, _consts[89]))
	bT = b + 448
	bU = (d + 1) << 3
	aI = *(*int32)(unsafe.Add(a, _consts[90]))
	if bU <= aI {
		goto a9
	}
	if aI != 0 {
		goto ba
	}
	Q = float64(4096)
bb:
	if base.F64_gt(Q, float64(-2.147483649e+09)) == 0 {
		goto F
	}
	if base.F64_lt(Q, float64(2.147483648e+09)) == 0 {
		goto F
	}
	bV = base.I32_trunc_sat_f64_s(Q)
bc:
	q = bV
bd:
	if q < bU {
		q = q << 1
		goto bd
	}
	if uint32(q) < 8193 {
		goto be
	}
	gd = Fn3716(m, q, 0)
	a = m.M
	G = gd
g:
	bX = 2147483647
	if uint32(G) < uint32(bX) {
		goto bf
	}
	aK = bX
bg:
	ea = *(*float64)(unsafe.Add(a, _consts[91]))
	if base.F64_eq(ea, float64(0)) != 0 {
		goto G
	}
	gl = 0
	gm = *(*int32)(unsafe.Add(a, _consts[89]))
	bY = gm << 3
	if bY == gl {
		goto G
	}
	bZ = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryCopy(m, bZ+aK, bZ+base.I32_trunc_sat_f64_u(ea), bY)
G:
	*(*int64)(unsafe.Add(a, _consts[92])) = 195
	gn = 0
	*(*float64)(unsafe.Add(a, _consts[91])) = base.F64_convert_i32_u(aK)
	*(*int32)(unsafe.Add(a, _consts[90])) = q
a9:
	dF = 0
	*(*int64)(unsafe.Add(a, uint32(bT)+8)) = dF
	*(*int64)(unsafe.Add(a, uint32(bT))) = dF
	gp = 0
	H = *(*int32)(unsafe.Add(a, _consts[1]))
	gq = *(*int32)(unsafe.Add(a, _consts[89]))
	iE = *(*float64)(unsafe.Add(a, _consts[91]))
	b0 = gq<<3 + base.I32_trunc_sat_f64_u(iE)
	b1 = 2147483647
	if uint32(b0) < uint32(b1) {
		goto bh
	}
	b2 = b1
bi:
	*(*int64)(unsafe.Add(a, uint32(H+b2))) = 42949672970
	gr = 0
	b3 = *(*int32)(unsafe.Add(a, _consts[89]))
	*(*int32)(unsafe.Add(a, _consts[89])) = b3 + 1
	b4 = b + 448
	b5 = (b3 + 2) << 3
	aL = *(*int32)(unsafe.Add(a, _consts[90]))
	if b5 <= aL {
		goto bj
	}
	if aL != 0 {
		goto bk
	}
	R = float64(4096)
bl:
	if base.F64_gt(R, float64(-2.147483649e+09)) == 0 {
		goto H
	}
	if base.F64_lt(R, float64(2.147483648e+09)) == 0 {
		goto H
	}
	b6 = base.I32_trunc_sat_f64_s(R)
bm:
	r = b6
bn:
	if r < b5 {
		r = r << 1
		goto bn
	}
	if uint32(r) < 8193 {
		goto bo
	}
	gt = Fn3716(m, r, 0)
	a = m.M
	I = gt
h:
	b8 = 2147483647
	if uint32(I) < uint32(b8) {
		goto bp
	}
	aN = b8
bq:
	eb = *(*float64)(unsafe.Add(a, _consts[91]))
	if base.F64_eq(eb, float64(0)) != 0 {
		goto I
	}
	gB = 0
	gC = *(*int32)(unsafe.Add(a, _consts[89]))
	b9 = gC << 3
	if b9 == gB {
		goto I
	}
	ca = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryCopy(m, ca+aN, ca+base.I32_trunc_sat_f64_u(eb), b9)
I:
	*(*int64)(unsafe.Add(a, _consts[92])) = 195
	gD = 0
	*(*float64)(unsafe.Add(a, _consts[91])) = base.F64_convert_i32_u(aN)
	*(*int32)(unsafe.Add(a, _consts[90])) = r
bj:
	dG = 0
	*(*int64)(unsafe.Add(a, uint32(b4)+8)) = dG
	*(*int64)(unsafe.Add(a, uint32(b4))) = dG
	gE = 0
	gF = *(*int32)(unsafe.Add(a, _consts[89]))
	iF = *(*float64)(unsafe.Add(a, _consts[91]))
	cb = gF<<3 + base.I32_trunc_sat_f64_u(iF)
	cc = 2147483647
	if uint32(cb) < uint32(cc) {
		goto br
	}
	cd = cc
bs:
	*(*int64)(unsafe.Add(a, uint32(H+cd))) = 55834574861
	gG = 0
	ce = *(*int32)(unsafe.Add(a, _consts[89]))
	*(*int32)(unsafe.Add(a, _consts[89])) = ce + 1
	cf = b + 448
	cg = (ce + 2) << 3
	aO = *(*int32)(unsafe.Add(a, _consts[90]))
	if cg <= aO {
		goto bt
	}
	if aO != 0 {
		goto bu
	}
	S = float64(4096)
bv:
	if base.F64_gt(S, float64(-2.147483649e+09)) == 0 {
		goto J
	}
	if base.F64_lt(S, float64(2.147483648e+09)) == 0 {
		goto J
	}
	ch = base.I32_trunc_sat_f64_s(S)
bw:
	s = ch
bx:
	if s < cg {
		s = s << 1
		goto bx
	}
	if uint32(s) < 8193 {
		goto by
	}
	gI = Fn3716(m, s, 0)
	a = m.M
	J = gI
i:
	cj = 2147483647
	if uint32(J) < uint32(cj) {
		goto bz
	}
	aQ = cj
bA:
	ec = *(*float64)(unsafe.Add(a, _consts[91]))
	if base.F64_eq(ec, float64(0)) != 0 {
		goto K
	}
	gQ = 0
	gR = *(*int32)(unsafe.Add(a, _consts[89]))
	ck = gR << 3
	if ck == gQ {
		goto K
	}
	cl = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryCopy(m, cl+aQ, cl+base.I32_trunc_sat_f64_u(ec), ck)
K:
	*(*int64)(unsafe.Add(a, _consts[92])) = 195
	gS = 0
	*(*float64)(unsafe.Add(a, _consts[91])) = base.F64_convert_i32_u(aQ)
	*(*int32)(unsafe.Add(a, _consts[90])) = s
bt:
	dH = 0
	*(*int64)(unsafe.Add(a, uint32(cf)+8)) = dH
	*(*int64)(unsafe.Add(a, uint32(cf))) = dH
	gT = 0
	gU = *(*int32)(unsafe.Add(a, _consts[89]))
	iG = *(*float64)(unsafe.Add(a, _consts[91]))
	cm = gU<<3 + base.I32_trunc_sat_f64_u(iG)
	cn = 2147483647
	if uint32(cm) < uint32(cn) {
		goto bB
	}
	co = cn
bC:
	*(*int64)(unsafe.Add(a, uint32(H+co))) = 35360465756200
	gV = 0
	gW = *(*int32)(unsafe.Add(a, _consts[89]))
	*(*int32)(unsafe.Add(a, _consts[89])) = gW + 1
	cp = 3 + d
	gX = 0
	aR = *(*int32)(unsafe.Add(a, _consts[1]))
	iH = *(*float64)(unsafe.Add(a, _consts[91]))
	aS = base.I32_trunc_sat_f64_u(iH)
	cq = aR + aS
	y = d + 1
bD:
	aT = y << 3
	cr = cq + aT
	gY = *(*int32)(unsafe.Add(a, uint32(cr)+4))
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	if y <= d {
		aU = aT
		goto L
	}
	K = aT
	ct = y + -1
bE:
	cu = cq + K
	cv = *(*int32)(unsafe.Add(a, uint32(cu+-8)))
	if cv <= cs {
		aU = K
		goto L
	}
	cw = aS + K
	cx = 2147483647
	if uint32(cw) < uint32(cx) {
		goto bF
	}
	cy = cx
bG:
	cz = aR + cy
	gZ = *(*int32)(unsafe.Add(a, uint32(cu+-4)))
	*(*int32)(unsafe.Add(a, uint32(cz)+4)) = gZ
	*(*int32)(unsafe.Add(a, uint32(cz))) = cv
	cA = K + -8
	cB = ct + -1
	if d <= cB {
		K = cA
		ct = cB
		goto bE
	}
	aU = cA
L:
	cC = aU + aS
	cD = 2147483647
	if uint32(cC) < uint32(cD) {
		goto bH
	}
	cE = cD
bI:
	cF = aR + cE
	*(*int32)(unsafe.Add(a, uint32(cF)+4)) = gY
	*(*int32)(unsafe.Add(a, uint32(cF))) = cs
	cG = y + 1
	if cG < y {
		goto bJ
	}
	aV = cG
bK:
	if aV < cp {
		y = aV
		goto bD
	}
	g0 = 0
	al = *(*int32)(unsafe.Add(a, _consts[1]))
	iI = *(*float64)(unsafe.Add(a, _consts[91]))
	am = base.I32_trunc_sat_f64_u(iI)
	cH = al + am
	an = al + (am + d<<3)
	z = d
	cI = d
bL:
	aW = z << 3
	aX = *(*int32)(unsafe.Add(a, uint32(an+4)))
	cJ = *(*int32)(unsafe.Add(a, uint32(an)))
	if z <= d {
		goto M
	}
	cK = *(*int32)(unsafe.Add(a, uint32(cH+aW+-4)))
	if cK+1 < cJ {
		goto M
	}
	if aX <= cK {
		L = z
		goto N
	}
	cL = aW + -8
	g1 = *(*int32)(unsafe.Add(a, uint32(cH+cL)))
	cM = cL + am
	cN = 2147483647
	if uint32(cM) < uint32(cN) {
		goto bM
	}
	cO = cN
bN:
	cP = al + cO
	*(*int32)(unsafe.Add(a, uint32(cP)+4)) = aX
	*(*int32)(unsafe.Add(a, uint32(cP))) = g1
	L = z
N:
	cU = cI + 1
	if cU < cp {
		an = an + 8
		z = L
		cI = cU
		goto bL
	}
	*(*int32)(unsafe.Add(a, _consts[89])) = L
	aY = L - d
	aZ = 1114111
	g2 = 0
	g3 = m.G0
	ao = g3 - 16
	m.G0 = ao
	a0 = *(*int32)(unsafe.Add(a, _consts[89]))
	if aY < 1 {
		ar = g2
		a4 = a0
		goto O
	}
	g4 = 0
	cV = *(*int32)(unsafe.Add(a, _consts[1]))
	iJ = *(*float64)(unsafe.Add(a, _consts[91]))
	ap = cV + d<<3
	a1 = d + 1
	a2 = g4
	cW = a0
	bf = iJ
bO:
	cX = base.I32_trunc_sat_f64_u(bf)
	cY = *(*int32)(unsafe.Add(a, uint32(ap+cX)))
	if cY <= a2 {
		aq = cW
		ee = bf
		c5 = cX
		goto bP
	}
	Fn1619(m, ao, 1)
	a = m.M
	g5 = 0
	g6 = *(*int32)(unsafe.Add(a, _consts[89]))
	ed = *(*float64)(unsafe.Add(a, _consts[91]))
	cZ = base.I32_trunc_sat_f64_u(ed)
	c0 = g6<<3 + cZ
	c1 = 2147483647
	if uint32(c0) < uint32(c1) {
		goto bQ
	}
	c2 = c1
bR:
	c3 = cV + c2
	*(*int32)(unsafe.Add(a, uint32(c3)+4)) = cY + -1
	*(*int32)(unsafe.Add(a, uint32(c3))) = a2
	g7 = 0
	g8 = *(*int32)(unsafe.Add(a, _consts[89]))
	c4 = g8 + 1
	*(*int32)(unsafe.Add(a, _consts[89])) = c4
	aq = c4
	ee = ed
	c5 = cZ
bP:
	c6 = *(*int32)(unsafe.Add(a, uint32(ap+c5+4)))
	a3 = c6 + 1
	if aZ <= c6 {
		ar = a3
		a4 = aq
		goto O
	}
	if a1 < aY+d {
		ap = ap + 8
		a1 = a1 + 1
		a2 = a3
		cW = aq
		bf = ee
		goto bO
	}
	ar = a3
	a4 = aq
O:
	if aZ < ar {
		dc = a4
		goto bS
	}
	Fn1619(m, ao, 1)
	a = m.M
	g9 = 0
	ha = *(*int32)(unsafe.Add(a, _consts[1]))
	hb = *(*int32)(unsafe.Add(a, _consts[89]))
	iK = *(*float64)(unsafe.Add(a, _consts[91]))
	c7 = hb<<3 + base.I32_trunc_sat_f64_u(iK)
	c8 = 2147483647
	if uint32(c7) < uint32(c8) {
		goto bT
	}
	c9 = c8
bU:
	da = ha + c9
	*(*int32)(unsafe.Add(a, uint32(da)+4)) = aZ
	*(*int32)(unsafe.Add(a, uint32(da))) = ar
	hc = 0
	hd = *(*int32)(unsafe.Add(a, _consts[89]))
	db = hd + 1
	*(*int32)(unsafe.Add(a, _consts[89])) = db
	dc = db
bS:
	m.G0 = ao + 16
	a5 = dc - a0
	dd = a5 << 3
	if dd == 0 {
		goto bV
	}
	iL = *(*float64)(unsafe.Add(a, _consts[91]))
	de = H + base.I32_trunc_sat_f64_u(iL)
	df = 3
	base.MemoryCopy(m, de+d<<(uint(df)%32), de+(aY+d)<<(uint(df)%32), dd)
bV:
	he = 0
	*(*int32)(unsafe.Add(a, _consts[89])) = a5 + d
	dg = Fn1617(m, 2, he)
	a = m.M
	iM = *(*float64)(unsafe.Add(a, _consts[83]))
	dh = H + dg*24 + base.I32_trunc_sat_f64_u(iM)
	*(*int32)(unsafe.Add(a, uint32(dh)+8)) = a5
	*(*int32)(unsafe.Add(a, uint32(dh)+4)) = d
	hf = Fn1761(m, dg)
	a = m.M
	hg = m.ExcPending
	if hg != 0 {
		goto a
	}
	e = hf
	goto b
F:
	gc = Fn3703(m, Q)
	a = m.M
	bV = gc
	goto bc
ba:
	Q = base.F64_convert_i32_s(aI)
	goto bb
be:
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(q+7)>>3))+uint32(_consts[93]))))
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(bW<<1)+uint32(_consts[70]))))
	aJ = bW * 12
	v = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[71])))
	ge = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[72])))
	if uint32(ge) <= uint32(v) {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[71]))) = v + ai
	gf = 0
	gg = *(*int32)(unsafe.Add(a, _consts[73]))
	gh = 254
	*(*uint8)(unsafe.Add(a, uint32(gg+int32(uint32(v)>>4)))) = uint8(gh)
	if ai == gf {
		G = v
		goto g
	}
	gi = 0
	gj = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, gj+v, gi, ai)
	G = v
	goto g
bW:
	gk = Fn3716(m, ai, 0)
	a = m.M
	G = gk
	goto g
bf:
	aK = G
	goto bg
bh:
	b2 = b0
	goto bi
H:
	gs = Fn3703(m, R)
	a = m.M
	b6 = gs
	goto bm
bk:
	R = base.F64_convert_i32_s(aL)
	goto bl
bo:
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(r+7)>>3))+uint32(_consts[93]))))
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(b7<<1)+uint32(_consts[70]))))
	aM = b7 * 12
	w = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[71])))
	gu = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[72])))
	if uint32(gu) <= uint32(w) {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[71]))) = w + aj
	gv = 0
	gw = *(*int32)(unsafe.Add(a, _consts[73]))
	gx = 254
	*(*uint8)(unsafe.Add(a, uint32(gw+int32(uint32(w)>>4)))) = uint8(gx)
	if aj == gv {
		I = w
		goto h
	}
	gy = 0
	gz = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, gz+w, gy, aj)
	I = w
	goto h
bX:
	gA = Fn3716(m, aj, 0)
	a = m.M
	I = gA
	goto h
bp:
	aN = I
	goto bq
br:
	cd = cb
	goto bs
J:
	gH = Fn3703(m, S)
	a = m.M
	ch = gH
	goto bw
bu:
	S = base.F64_convert_i32_s(aO)
	goto bv
by:
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(s+7)>>3))+uint32(_consts[93]))))
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(ci<<1)+uint32(_consts[70]))))
	aP = ci * 12
	x = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[71])))
	gJ = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[72])))
	if uint32(gJ) <= uint32(x) {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[71]))) = x + ak
	gK = 0
	gL = *(*int32)(unsafe.Add(a, _consts[73]))
	gM = 254
	*(*uint8)(unsafe.Add(a, uint32(gL+int32(uint32(x)>>4)))) = uint8(gM)
	if ak == gK {
		J = x
		goto i
	}
	gN = 0
	gO = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, gO+x, gN, ak)
	J = x
	goto i
bY:
	gP = Fn3716(m, ak, 0)
	a = m.M
	J = gP
	goto i
bz:
	aQ = J
	goto bA
bB:
	co = cm
	goto bC
bF:
	cy = cw
	goto bG
bH:
	cE = cC
	goto bI
bJ:
	aV = 2147483647
	goto bK
M:
	cQ = aW + am
	cR = 2147483647
	if uint32(cQ) < uint32(cR) {
		goto bZ
	}
	cS = cR
b0:
	cT = al + cS
	*(*int32)(unsafe.Add(a, uint32(cT)+4)) = aX
	*(*int32)(unsafe.Add(a, uint32(cT))) = cJ
	L = z + 1
	goto N
bM:
	cO = cM
	goto bN
bZ:
	cS = cQ
	goto b0
bQ:
	c2 = c0
	goto bR
bT:
	c9 = c7
	goto bU
aa:
	hm = 0
	hn = *(*int32)(unsafe.Add(a, _consts[1]))
	iQ = *(*float64)(unsafe.Add(a, _consts[81]))
	ho = int32(*(*uint8)(unsafe.Add(a, uint32(hn+base.I32_trunc_sat_f64_u(iQ)+c)+4)))
	k = ho
	goto l
ab:
	hu = 0
	hv = *(*int32)(unsafe.Add(a, _consts[1]))
	iT = *(*float64)(unsafe.Add(a, _consts[81]))
	hw = int32(*(*uint8)(unsafe.Add(a, uint32(hv+base.I32_trunc_sat_f64_u(iT)+a8)+4)))
	a9 = hw
	goto ac
ad:
	hB = 0
	as = *(*int32)(unsafe.Add(a, _consts[89]))
	Fn1619(m, ba, 1)
	a = m.M
	at = *(*int32)(unsafe.Add(a, _consts[1]))
	hC = *(*int32)(unsafe.Add(a, _consts[89]))
	iU = *(*float64)(unsafe.Add(a, _consts[91]))
	dk = hC<<3 + base.I32_trunc_sat_f64_u(iU)
	dl = 2147483647
	if uint32(dk) < uint32(dl) {
		goto b1
	}
	dm = dl
b2:
	dn = at + dm
	*(*int32)(unsafe.Add(a, uint32(dn)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(dn))) = h
	hD = 0
	hE = *(*int32)(unsafe.Add(a, _consts[89]))
	bb = 1
	*(*int32)(unsafe.Add(a, _consts[89])) = hE + bb
	hF = *(*int32)(unsafe.Add(a, _consts[84]))
	do = Fn1732(m, as, bb, base.B2i32(hF&144 == hD))
	a = m.M
	if bb < do {
		goto P
	}
	iV = *(*float64)(unsafe.Add(a, _consts[91]))
	dp = at + base.I32_trunc_sat_f64_u(iV) + as<<3
	hG = *(*int32)(unsafe.Add(a, uint32(dp)))
	if hG != h {
		goto P
	}
	hH = *(*int32)(unsafe.Add(a, uint32(dp)+4))
	if hH == h {
		goto b3
	}
P:
	hI = 0
	dq = Fn1617(m, 2, hI)
	a = m.M
	iW = *(*float64)(unsafe.Add(a, _consts[83]))
	dr = at + dq*24 + base.I32_trunc_sat_f64_u(iW)
	*(*int32)(unsafe.Add(a, uint32(dr)+8)) = do
	*(*int32)(unsafe.Add(a, uint32(dr)+4)) = as
	du = dq
	goto af
b1:
	dm = dk
	goto b2
b3:
	*(*int32)(unsafe.Add(a, _consts[89])) = as
	ds = at
	goto ae
ag:
	hZ = *(*int32)(unsafe.Add(a, uint32(av)+20))
	*(*int32)(unsafe.Add(a, uint32(au+hZ*24+dy)+16)) = bc
	goto ah
ai:
	h4 = int32(*(*uint8)(unsafe.Add(a, uint32(dz+O)+4)))
	dA = h4
	goto aj
}
func Fn2253(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aX, b, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, d, N int32
	var O, z, u, ba, bb, bc, bd, s, be, P, v, Q, R, e, S, bf int32
	var bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv int32
	var bw, bx, by, bz, f, bA, bB, bC, bD, bE, bF, bG, bH, T, i, U int32
	var A, bI, bJ, bK, V, bL, bM, bN, bO, bP, bQ, W, j, X, B, bR int32
	var bS, bT, Y, bU, bV, bW, bX, bY, bZ, b0, b1, b2, Z, k, aa, C int32
	var b3, b4, b5, ab, b6, b7, b8, b9, ca, cb, cc, cd, ce int32
	var g, D, w, cf, cg, ch, E, ci, cj, ck, cl, cm, cn, co, cp, cq int64
	var cr, ac, cs, ct, cu, cv, cw, cx, cy, cz, cA, F, ad, cB, cC, cD int64
	var cE, cF, cG, cH, cI, cJ, cK, cL, ae, af, cM, cN, cO, cP, cQ, cR int64
	var cS, cT, ag, ah, ai, cU, cV, aj, ak, cW, cX, cY, cZ, c0, c1, c2 int64
	var c3, c4, c5, al, am, c6, c7, c8, c9, da, db, dc, dd, an, ao, ap int64
	var de, df, aq, ar, dg, dh, di, dj, as, at, dk, dl, dm, dn, au, av int64
	var do, dp, dq, dr, ds, dt, du, dv, dw, dx, dy, dz, dA, dB, dC, dD int64
	var l, dE, dF, dG, dH, dI, dJ, aw, ax, dK, ay, dL, dM, dN, dO, dP int64
	var az, dQ, dR, dS, dT, dU, dV, n, dW, dX, dY, dZ, d0, d1, d2, d3 int64
	var d4, d5, d6, d7, d8, d9, ea, eb, ec, ed, ee, ef, eg, eh, ei, ej int64
	var aA, aB, ek, aC, el, em, en, eo, ep, eq, er, es, et, eu, ev, ew int64
	var ex, ey, G, ez, o, eA, H, aD, eB, eC, I, eD, eE, eF, eG, eH int64
	var eI, eJ, eK, eL, eM, eN, eO, eP, eQ, eR, eS, eT, eU, eV, aE, eW int64
	var eX, eY, eZ, e0, e1, e2, e3 int64
	var J, e4, e5, K, aF, aG, e6, e7, e8, aH, h, e9, aI, aJ, aK, aL float64
	var fa, aM, p, fb, t, aN, x, aO, y, aP, aQ, fc, aR, q, c, aS float64
	var fd, fe, aT, aU, ff, fg, r, aV, fh, fi, aW, fj, L, fk float64
	_, _, _ = bA, bB, bQ
	aX = m.G0
	b = aX - 5424
	m.G0 = b
	if 33030144 <= uint32(b+1296) {
		goto o
	}
	aY = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aY-(b+1296)) < 131073 {
		goto o
	}
	Fn1437(m, b+1296)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
o:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = g
	D = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	J = *(*float64)(unsafe.Add(a, uint32(l2)))
	w = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+8)))
	if w != 72 {
		goto K
	}
	a0 = *(*int32)(unsafe.Add(a, _consts[1]))
	e4 = *(*float64)(unsafe.Add(a, uint32(l1)))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0+base.I32_trunc_sat_f64_u(e4))))
	K = base.F64_convert_i32_u(a1)
	E = 1
L:
	*(*float64)(unsafe.Add(a, uint32(b)+3360)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = E
	*(*float64)(unsafe.Add(a, uint32(b)+3376)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = D
	if D != 1 {
		goto p
	}
	if E != 1 {
		goto p
	}
	if base.F64_ge(J, K) == 0 {
		goto q
	}
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
r:
	m.G0 = b + 5424
	return
a:
	return
K:
	cf = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = cg
	Fn2475(m, b+3376, b+1104)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	ch = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	e5 = *(*float64)(unsafe.Add(a, uint32(b)+3376))
	K = e5
	E = ch
	goto L
s:
	cu = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = cx
	Fn2481(m, b+3376, b+992, b+976)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	e6 = *(*float64)(unsafe.Add(a, uint32(b)+3376))
	cy = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	a9 = 0
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	N = int32(*(*uint8)(unsafe.Add(a, _consts[69])))
	O = int32(*(*uint16)(unsafe.Add(a, uint32(N<<1)+uint32(_consts[70]))))
	z = N * 12
	u = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[71])))
	ba = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[72])))
	if uint32(ba) <= uint32(u) {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[71]))) = u + O
	bb = *(*int32)(unsafe.Add(a, _consts[73]))
	bc = 72
	*(*uint8)(unsafe.Add(a, uint32(bb+int32(uint32(u)>>4)))) = uint8(bc)
	s = u
N:
	be = 0
	P = *(*int32)(unsafe.Add(a, _consts[1]))
	v = P + s
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = be
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = 4
	Q = s + 16
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(v))) = a9
	base.MemoryFill(m, P+Q, int32(0), int32(32))
	*(*int32)(unsafe.Add(a, uint32(d+s))) = 0
	R = 5
	Fn1521(m, b+3376, R)
	a = m.M
	cz = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = cA
	e7 = *(*float64)(unsafe.Add(a, uint32(b)+1280))
	e = d + base.I32_trunc_sat_f64_u(e7)
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(cy)
	*(*int32)(unsafe.Add(a, uint32(e)+17)) = 21545923
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = e6
	F = 0
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = F
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = F
	*(*float64)(unsafe.Add(a, uint32(e)+48)) = base.F64_convert_i32_u(s)
	*(*int64)(unsafe.Add(a, uint32(e)+56)) = F
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(R)
	S = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[94])))
	if S != 0 {
		goto O
	}
	bf = Fn3794(m, 371248)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1200)) = base.F64_convert_i32_u(bf)
	ad = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = ad
	cB = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = cD
	Fn2030(m, b+3376, b+960, 1700360, b+944)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
P:
	cE = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = cF
	if base.I32_wrap_i64(D) == 1 {
		aH = J
		goto Q
	}
	cG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = cH
	Fn1533(m, b+3376, b+928)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	cI = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(l2))) = cJ
	e8 = *(*float64)(unsafe.Add(a, uint32(l2)))
	aH = e8
Q:
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = 1
	h = base.F64_add(aH, float64(1))
	*(*float64)(unsafe.Add(a, uint32(l2))) = h
	if w != 72 {
		goto R
	}
	e9 = *(*float64)(unsafe.Add(a, uint32(l1)))
	bi = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(e9))))
	aJ = base.F64_convert_i32_u(bi)
S:
	if base.F64_lt(h, aJ) != 0 {
		goto t
	}
	p = h
e:
	if w != 72 {
		t = p
		goto u
	}
	fb = *(*float64)(unsafe.Add(a, uint32(l1)))
	br = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(fb))))
	x = p
	aO = base.F64_convert_i32_u(br)
T:
	if base.F64_lt(x, aO) != 0 {
		y = x
		goto v
	}
	q = x
b:
	f = base.I32_wrap_i64(w)
	bA = base.B2i32(33030144 <= uint32(b+3376))
	bB = base.B2i32(f&-129 != 67)
	c = q
U:
	if f == 72 {
		goto V
	}
	dm = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = dn
	Fn2475(m, b+3376, b+560)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	aS = *(*float64)(unsafe.Add(a, uint32(b)+3376))
	au = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*float64)(unsafe.Add(a, uint32(b)+3360)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = au
	*(*float64)(unsafe.Add(a, uint32(b)+3376)) = aS
	av = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = av
	if au != av {
		goto W
	}
	if base.F64_lt(c, aS) != 0 {
		goto w
	}
c:
	ee = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = eh
	Fn1569(m, b+3376, b+16, 371240, b, 1700720, 1)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	ei = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ej
	goto r
q:
	cm = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = cp
	Fn2481(m, b+1280, b+1056, b+1040)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	cq = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = cr
	Fn2291(m, b+1216, b+1024)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	if 1 < uint64(ac+-1) {
		goto X
	}
	aF = *(*float64)(unsafe.Add(a, uint32(b)+1216))
	aG = float64(0)
	if base.F64_gt(aF, aG)|base.F64_lt(aF, aG) != 1 {
		goto d
	}
	goto s
p:
	ci = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = cl
	a3 = Fn3820(m, b+1088, b+1072)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	if uint32(a3) < 2 {
		goto d
	}
	goto q
X:
	if ac == 0 {
		goto d
	}
	cs = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = ct
	a7 = Fn3700(m, b+1008)
	a = m.M
	if a7 != 0 {
		goto s
	}
	goto d
M:
	bd = Fn3716(m, O, 72)
	a = m.M
	s = bd
	goto N
O:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(S)
	goto P
v:
	da = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = da
	db = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = dd
	Fn2481(m, b+3376, b+688, b+672)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = an
	Fn2292(m, b+1184, b+656)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	if 1 < uint64(ap+-1) {
		goto Y
	}
	aP = *(*float64)(unsafe.Add(a, uint32(b)+1184))
	aQ = float64(0)
	if base.F64_gt(aP, aQ)|base.F64_lt(aP, aQ) == 1 {
		goto x
	}
	q = y
	goto b
Z:
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = c9
	bt = Fn3820(m, b+720, b+704)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	if bt != -1 {
		q = t
		goto b
	}
	y = t
	goto v
u:
	c4 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = c5
	Fn2475(m, b+3376, b+736)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	aN = *(*float64)(unsafe.Add(a, uint32(b)+3376))
	al = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*float64)(unsafe.Add(a, uint32(b)+3360)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = al
	*(*float64)(unsafe.Add(a, uint32(b)+3376)) = aN
	am = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = am
	if al != am {
		goto Z
	}
	x = t
	aO = aN
	goto T
t:
	cQ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = cT
	Fn2481(m, b+3376, b+864, b+848)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = ag
	Fn2252(m, b+3376, b+832)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	ai = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	if 1 < uint64(ai+-1) {
		goto aa
	}
	aK = *(*float64)(unsafe.Add(a, uint32(b)+3376))
	aL = float64(0)
	if base.F64_gt(aK, aL)|base.F64_lt(aK, aL) == 1 {
		goto y
	}
	p = h
	goto e
ab:
	cM = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = cP
	bk = Fn3820(m, b+896, b+880)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	if bk != -1 {
		t = h
		goto u
	}
	goto t
R:
	cK = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = cL
	Fn2475(m, b+3376, b+912)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	aI = *(*float64)(unsafe.Add(a, uint32(b)+3376))
	ae = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*float64)(unsafe.Add(a, uint32(b)+3360)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = ae
	*(*float64)(unsafe.Add(a, uint32(b)+3376)) = aI
	af = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = af
	if ae != af {
		goto ab
	}
	aJ = aI
	goto S
y:
	aj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = 1
	ak = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = ak
	fa = *(*float64)(unsafe.Add(a, uint32(b)+1248))
	aM = base.F64_add(fa, float64(1))
	*(*float64)(unsafe.Add(a, uint32(l2))) = aM
	cW = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = cX
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = aj
	cY = *(*int64)(unsafe.Add(a, uint32(l1)))
	cZ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = cZ
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = cY
	Fn2481(m, b+1232, b+800, b+784)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = c3
	Fn1569(m, b+3376, b+768, 371088, b+752, 1700432, 1)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	p = aM
	goto e
aa:
	if ai == 0 {
		p = h
		goto e
	}
	cU = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = cV
	bo = Fn3700(m, b+816)
	a = m.M
	if bo == 0 {
		p = h
		goto e
	}
	goto y
x:
	aq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = 1
	ar = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = ar
	fc = *(*float64)(unsafe.Add(a, uint32(b)+1248))
	aR = base.F64_add(fc, float64(1))
	*(*float64)(unsafe.Add(a, uint32(l2))) = aR
	dg = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = dh
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = aq
	di = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = dj
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aq
	Fn2481(m, b+3376, b+624, b+608)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	as = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = at
	dk = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = dl
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = as
	Fn1569(m, b+3376, b+592, 371008, b+576, 1700504, 1)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	q = aR
	goto b
Y:
	if ap == 0 {
		q = y
		goto b
	}
	de = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = df
	bx = Fn3700(m, b+640)
	a = m.M
	if bx == 0 {
		q = y
		goto b
	}
	goto x
f:
	if 33030144 <= uint32(b+3376) {
		goto z
	}
	bZ = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(bZ-(b+3376)) < 131073 {
		goto z
	}
	Fn1437(m, b+3376)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
z:
	eq = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = er
	es = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = es
	et = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = et
	Fn2278(m, b+3360, b+240, b+224)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	eu = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	if eu != 1 {
		goto ac
	}
	fg = *(*float64)(unsafe.Add(a, uint32(b)+3360))
	if base.F64_eq(fg, float64(-1)) != 0 {
		goto ad
	}
ac:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto r
g:
	aB = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = aB
	ek = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = ek
	if base.I32_wrap_i64(aB) != 0 {
		goto ae
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = base.F64_convert_i32_u(X)
	aC = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aC
	el = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = el
	Fn2167(m, b+3376, b+256, j)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	em = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = em
	en = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = en
ae:
	eo = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = ep
	goto f
j:
	aA = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+3376)) = aA
	goto g
h:
	dO = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = dP
	Fn2293(m, b+1152, b+400)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	az = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	if 1 < uint64(az+-1) {
		goto af
	}
	aT = *(*float64)(unsafe.Add(a, uint32(b)+1152))
	aU = float64(0)
	if base.F64_gt(aT, aU)|base.F64_lt(aT, aU) == 1 {
		goto A
	}
	goto c
V:
	fd = *(*float64)(unsafe.Add(a, uint32(l1)))
	bH = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(fd))))
	if base.F64_lt(c, base.F64_convert_i32_u(bH)) == 0 {
		goto c
	}
	if base.F64_gt(c, float64(-1)) == 0 {
		goto B
	}
	if base.F64_lt(c, float64(4.294967296e+09)) == 0 {
		goto B
	}
	i = base.I32_trunc_sat_f64_u(c)
ag:
	if 2147483646 < uint32(i) {
		goto C
	}
	if base.F64_ne(c, base.F64_convert_i32_u(i)) != 0 {
		goto C
	}
	fe = *(*float64)(unsafe.Add(a, uint32(l1)))
	U = base.I32_trunc_sat_f64_u(fe)
	A = d + U
	bI = *(*int32)(unsafe.Add(a, uint32(A)))
	if uint32(bI) <= uint32(i) {
		goto k
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if uint32(bJ) <= uint32(i) {
		goto k
	}
	bK = *(*int32)(unsafe.Add(a, uint32(A)+4))
	l = *(*int64)(unsafe.Add(a, uint32(d+bK+i<<3)))
	if l == 0 {
		goto k
	}
	if 18444492273895866367 < uint64(l) {
		goto ah
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3376)) = l
l:
	ax = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = ax
	dK = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = dK
	if base.I32_wrap_i64(ax) != 0 {
		goto ai
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1168)) = base.F64_convert_i32_u(U)
	ay = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ay
	dL = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = dL
	Fn2167(m, b+1248, b+416, i)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
ai:
	dM = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = dN
	goto h
w:
	if f&-129 != 67 {
		goto aj
	}
	ds = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = dv
	Fn1689(m, b+3376, b+480, b+464)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	dw = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = dx
	goto h
W:
	do = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = dr
	bD = Fn3820(m, b+544, b+528)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	if bD != -1 {
		goto c
	}
	goto w
aj:
	dy = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = dB
	Fn2481(m, b+3376, b+512, b+496)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	dC = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = dD
	goto h
B:
	if base.F64_gt(c, float64(0)) != 0 {
		goto ak
	}
	T = 0
al:
	i = T
	goto ag
ak:
	T = -1
	goto al
k:
	aw = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+3376)) = aw
	goto l
C:
	dE = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = dH
	Fn2481(m, b+3376, b+448, b+432)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	dI = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = dJ
	goto h
ah:
	if l&4398046511104 != 0 {
		V = b + 3376
		*(*int64)(unsafe.Add(a, uint32(V)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(V))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(l)), float64(2.251799813685248e+15))
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = int64(uint64(l)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3376)) = base.F64_convert_i32_u(base.I32_wrap_i64(l))
	goto l
A:
	dS = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = dT
	Fn3826(m, b+3376, b+368, 371224, 1700576)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	dU = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = dV
	bQ = base.B2i32(f != 72)
	if f != 72 {
		goto am
	}
	if base.F64_gt(c, float64(-1)) == 0 {
		goto D
	}
	if base.F64_lt(c, float64(4.294967296e+09)) == 0 {
		goto D
	}
	j = base.I32_trunc_sat_f64_u(c)
an:
	if 2147483646 < uint32(j) {
		goto E
	}
	if base.F64_ne(c, base.F64_convert_i32_u(j)) != 0 {
		goto E
	}
	ff = *(*float64)(unsafe.Add(a, uint32(l1)))
	X = base.I32_trunc_sat_f64_u(ff)
	B = d + X
	bR = *(*int32)(unsafe.Add(a, uint32(B)))
	if uint32(bR) <= uint32(j) {
		goto j
	}
	bS = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if uint32(bS) <= uint32(j) {
		goto j
	}
	bT = *(*int32)(unsafe.Add(a, uint32(B)+4))
	n = *(*int64)(unsafe.Add(a, uint32(d+bT+j<<3)))
	if n == 0 {
		goto j
	}
	if 18444492273895866367 < uint64(n) {
		goto ao
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3376)) = n
	goto g
af:
	if az == 0 {
		goto c
	}
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = dR
	bO = Fn3700(m, b+384)
	a = m.M
	if bO == 0 {
		goto c
	}
	goto A
am:
	if f&-129 != 67 {
		goto ap
	}
	d2 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = d5
	Fn1689(m, b+3376, b+320, b+304)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = d7
	goto f
D:
	if base.F64_gt(c, float64(0)) != 0 {
		goto aq
	}
	W = 0
ar:
	j = W
	goto an
aq:
	W = -1
	goto ar
E:
	dW = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = dZ
	Fn2481(m, b+3376, b+288, b+272)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = d1
	goto f
ao:
	if n&4398046511104 != 0 {
		Y = b + 3376
		*(*int64)(unsafe.Add(a, uint32(Y)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(Y))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(n)), float64(2.251799813685248e+15))
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = int64(uint64(n)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3376)) = base.F64_convert_i32_u(base.I32_wrap_i64(n))
	goto g
ap:
	d8 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = eb
	Fn2481(m, b+3376, b+352, b+336)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	ec = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = ed
	goto f
ad:
	ev = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ew
	Fn3826(m, b+3376, b+208, 371224, 1700648)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	ex = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = ey
	G = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = 1
	ez = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = ez
	r = *(*float64)(unsafe.Add(a, uint32(b)+1248))
	aV = base.F64_add(r, float64(1))
	*(*float64)(unsafe.Add(a, uint32(l2))) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = G
	if f != 72 {
		goto as
	}
	if G != 1 {
		goto m
	}
	if base.F64_gt(r, float64(-1)) == 0 {
		goto F
	}
	if base.F64_lt(r, float64(4.294967296e+09)) == 0 {
		goto F
	}
	k = base.I32_trunc_sat_f64_u(r)
at:
	if 2147483646 < uint32(k) {
		goto G
	}
	if base.F64_ne(r, base.F64_convert_i32_u(k)) != 0 {
		goto G
	}
	fh = *(*float64)(unsafe.Add(a, uint32(l1)))
	aa = base.I32_trunc_sat_f64_u(fh)
	C = d + aa
	b3 = *(*int32)(unsafe.Add(a, uint32(C)))
	if uint32(b3) <= uint32(k) {
		goto i
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if uint32(b4) <= uint32(k) {
		goto i
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	o = *(*int64)(unsafe.Add(a, uint32(d+b5+k<<3)))
	if o == 0 {
		goto i
	}
	if 18444492273895866367 < uint64(o) {
		goto au
	}
	I = 1
	L = base.F64_reinterpret_i64(o)
H:
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = I
	*(*float64)(unsafe.Add(a, uint32(b)+1232)) = L
n:
	eV = int64(*(*uint32)(unsafe.Add(a, uint32(b)+1288)))
	fk = *(*float64)(unsafe.Add(a, uint32(b)+1280))
	if 33030144 <= uint32(b+3376) {
		goto I
	}
	ca = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(ca-(b+3376)) < 131073 {
		goto I
	}
	Fn1437(m, b+3376)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
I:
	aE = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = aE
	if eV != 72 {
		goto av
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = 1
	cc = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(fk))))
	*(*float64)(unsafe.Add(a, uint32(b)+3360)) = base.F64_convert_i32_u(cc)
J:
	eY = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = e3
	Fn2476(m, b+3344, b+64, b+48, b+32)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	c = aV
	goto U
m:
	eP = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = eS
	Fn2481(m, b+3376, b+160, b+144)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	eT = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = eU
	goto n
as:
	if f&-129 != 67 {
		goto m
	}
	if G != 1 {
		goto m
	}
	eJ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = eM
	Fn1689(m, b+3376, b+192, b+176)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	eN = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = eO
	goto n
F:
	if base.F64_gt(r, float64(0)) != 0 {
		goto aw
	}
	Z = 0
ax:
	k = Z
	goto at
aw:
	Z = -1
	goto ax
G:
	eD = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = eG
	Fn2481(m, b+3376, b+128, b+112)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	eH = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = eI
	goto n
i:
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = base.F64_convert_i32_u(aa)
	aD = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aD
	eB = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = eB
	Fn2167(m, b+3376, b+96, k)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	eC = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	fj = *(*float64)(unsafe.Add(a, uint32(b)+3376))
	I = eC
	L = fj
	goto H
au:
	if o&4398046511104 == 0 {
		goto ay
	}
	ab = b + 3376
	*(*int64)(unsafe.Add(a, uint32(ab)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(ab))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(o)), float64(2.251799813685248e+15))
	eA = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	fi = *(*float64)(unsafe.Add(a, uint32(b)+3376))
	H = eA
	aW = fi
az:
	if base.I32_wrap_i64(H) != 0 {
		I = H
		L = aW
		goto H
	}
	goto i
ay:
	H = int64(uint64(o)>>43) & 255
	aW = base.F64_convert_i32_u(base.I32_wrap_i64(o))
	goto az
av:
	eW = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = eX
	Fn2475(m, b+3360, b+80)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	goto J
	goto J
}
func Fn2511(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var ai, b, aj, ak, w, al, am, an, ao, ap, aq, ar, as, x, y, at int32
	var au, av, aw, ax, ay, az, z, A, aA, aB, aC, aD, aE, aF, aG, aH int32
	var B, C, aI, aJ, aK, aL, aM, aN, aO, D, E, aP, aQ, aR, aS, aT int32
	var aU, aV, aW, aX, aY, F, G, aZ, a0, a1, a2, a3, a4, a5, H, I int32
	var a6, a7, a8, a9, ba, bb, J, bc, bd, be, bf, K, L, bg, bh, bi int32
	var bj, bk, bl, bm, N, O, bn, bo, bp, l, bq, br, bs, n, bt, bu int32
	var bv, o, bw, bx, by, p, bz, bA, bB, q, bC, bD, bE, r, bF, bG int32
	var bH, s, bI, bJ, bK, t, bL, bM, P, bN, bO, bP, bQ, bR, bS int32
	var k, u, bT, bU, bV, bW, bX, bY, bZ, b0, Q, b1, b2, b3, b4, b5 int64
	var b6, b7, b8, c, b9, ca, cb, cc, cd, ce, R, cf, cg, ch, ci, cj int64
	var ck, cl, cm, d, cn, co, cp, cq, cr, cs, ct, cu, S, cv, cw, cx int64
	var cy, cz, cA, cB, cC, e, cD, cE, cF, cG, cH, cI, T, cJ, cK, cL int64
	var cM, cN, cO, cP, cQ, f, cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0 int64
	var c1, c2, c3, c4, U, c5, c6, c7, c8, c9, da, db, dc, g, dd, de int64
	var df, dg, dh, di, V, dj, dk, dl, dm, dn, do, dp, dq, h, dr, ds int64
	var dt, du, dv, dw, dx, dy, dz, dA, dB, dC, dD, dE, dF, dG, i, dH int64
	var dI, dJ, dK, dL, dM, dN, dO, dP, dQ, dR, dS, dT, dU, j, dV, dW int64
	var dX, dY, dZ, d0, d1, d2, v, d3, d4, d5, d6, d7, d8, d9, ea, eb int64
	var ec, ed, ee, ef, eg, eh, ei, ej, ek, el, em, en, eo, ep, eq int64
	var W, X, er, Y, Z, es, aa, ab, et, ac, ad, eu, ae, af, ev, ag float64
	var ah, ew, ex, ey, ez, eA float64
	_, _, _, _, _, _, _, _ = br, bu, bx, bA, bD, bG, bJ, bM
	ai = m.G0
	b = ai - 3840
	m.G0 = b
	if 33030144 <= uint32(b+1728) {
		goto i
	}
	aj = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aj-(b+1728)) < 131073 {
		goto i
	}
	Fn1437(m, b+1728)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
i:
	k = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = k
	*(*int64)(unsafe.Add(a, uint32(l0))) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = k
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	switch w + -1 {
	case 0:
		goto w
	case 1:
		goto x
	case 2, 3, 6, 7, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 28, 32, 35, 36, 37, 38, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 67, 68, 69, 70:
		goto y
	case 4:
		goto z
	case 5:
		goto A
	case 8:
		goto B
	case 9:
		goto C
	case 10:
		goto D
	case 11:
		goto E
	case 27:
		goto F
	case 29:
		goto G
	case 30:
		goto H
	case 31:
		goto I
	case 33:
		goto J
	case 34:
		goto K
	case 39:
		goto L
	case 66:
		goto M
	case 71:
		goto N
	default:
	}
	if w == 195 {
		goto O
	}
y:
	dP = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dQ
	Fn3826(m, b+1680, b+112, 2904, 1726576)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	bk = *(*int32)(unsafe.Add(a, uint32(b)+1688))
	if bk == 6 {
		goto P
	}
	dR = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dU
	Fn2484(m, b+1632, b+96, b+80)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
j:
	dX = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dY
b:
	m.G0 = b + 3840
	return
a:
	return
k:
	ep = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(l0))) = eq
	goto b
c:
	en = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = eo
	Fn1792(m, b+1712, b+192)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	goto k
l:
	el = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = el
	em = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(l0))) = em
	goto b
d:
	ej = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ek
	Fn1766(m, b+1712, b+368)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	goto l
m:
	eh = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ei
	goto b
e:
	ef = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = eg
	Fn2084(m, b+1712, b+560)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	goto m
n:
	ed = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ee
	goto b
f:
	eb = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = ec
	Fn2141(m, b+1712, b+736)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	goto n
o:
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ea
	goto b
g:
	d7 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = d8
	Fn1949(m, b+1712, b+976)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	goto o
p:
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(l0))) = d6
	goto b
h:
	v = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = v
	d3 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = d4
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = v
	Fn1877(m, b+1712, b+1168, b+1152)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	goto p
O:
	dZ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = d0
	P = b + 1520
	d1 = *(*int64)(unsafe.Add(a, uint32(P)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(P)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = d2
	goto b
Q:
	bK = m.G0
	t = bK - 16
	m.G0 = t
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = 33561488
	*(*int32)(unsafe.Add(a, uint32(t))) = 33561850
	bL = *(*int32)(unsafe.Add(a, _consts[95]))
	bM = Fn3688(m, bL, 33561868, t)
	a = m.M
	Fn2099(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
R:
	bH = m.G0
	s = bH - 16
	m.G0 = s
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = 33561488
	*(*int32)(unsafe.Add(a, uint32(s))) = 33561850
	bI = *(*int32)(unsafe.Add(a, _consts[95]))
	bJ = Fn3688(m, bI, 33561868, s)
	a = m.M
	Fn2099(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
S:
	bE = m.G0
	r = bE - 16
	m.G0 = r
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = 33561488
	*(*int32)(unsafe.Add(a, uint32(r))) = 33561850
	bF = *(*int32)(unsafe.Add(a, _consts[95]))
	bG = Fn3688(m, bF, 33561868, r)
	a = m.M
	Fn2099(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
T:
	bB = m.G0
	q = bB - 16
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = 33561488
	*(*int32)(unsafe.Add(a, uint32(q))) = 33561850
	bC = *(*int32)(unsafe.Add(a, _consts[95]))
	bD = Fn3688(m, bC, 33561868, q)
	a = m.M
	Fn2099(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
U:
	by = m.G0
	p = by - 16
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = 33561488
	*(*int32)(unsafe.Add(a, uint32(p))) = 33561850
	bz = *(*int32)(unsafe.Add(a, _consts[95]))
	bA = Fn3688(m, bz, 33561868, p)
	a = m.M
	Fn2099(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
V:
	bv = m.G0
	o = bv - 16
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = 33561488
	*(*int32)(unsafe.Add(a, uint32(o))) = 33561850
	bw = *(*int32)(unsafe.Add(a, _consts[95]))
	bx = Fn3688(m, bw, 33561868, o)
	a = m.M
	Fn2099(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
W:
	bs = m.G0
	n = bs - 16
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = 33561488
	*(*int32)(unsafe.Add(a, uint32(n))) = 33561850
	bt = *(*int32)(unsafe.Add(a, _consts[95]))
	bu = Fn3688(m, bt, 33561868, n)
	a = m.M
	Fn2099(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
X:
	bp = m.G0
	l = bp - 16
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = 33561488
	*(*int32)(unsafe.Add(a, uint32(l))) = 33561850
	bq = *(*int32)(unsafe.Add(a, _consts[95]))
	br = Fn3688(m, bq, 33561868, l)
	a = m.M
	Fn2099(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
N:
	bb = 0
	J = *(*int32)(unsafe.Add(a, _consts[1]))
	ey = *(*float64)(unsafe.Add(a, uint32(l1)))
	bc = *(*int32)(unsafe.Add(a, uint32(J+base.I32_trunc_sat_f64_u(ey))+12))
	if bc == bb {
		goto Y
	}
	dB = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = dC
	Fn3826(m, b+1696, b+1504, 2904, 1723768)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	be = *(*int32)(unsafe.Add(a, uint32(b)+1704))
	if be == 6 {
		goto Z
	}
	dD = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = dG
	Fn2484(m, b+1632, b+1488, b+1472)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
aa:
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = dK
ab:
	dN = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dO
	goto b
M:
	a9 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if a9 != 36 {
		goto ac
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3832)) = 67
	ex = *(*float64)(unsafe.Add(a, uint32(l1)))
	*(*float64)(unsafe.Add(a, uint32(b)+3824)) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(ex))
ad:
	dz = *(*int64)(unsafe.Add(a, uint32(b)+3832))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(b)+3824))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dA
	goto b
L:
	dv = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = dw
	Fn1536(m, l0, b+1344)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	goto b
K:
	dh = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = di
	Fn1937(m, b+1552, b+1328)
	a = m.M
	V = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	if 1 < uint64(V+-1) {
		goto ae
	}
	ag = *(*float64)(unsafe.Add(a, uint32(b)+1552))
	ah = float64(0)
	if base.F64_gt(ag, ah)|base.F64_lt(ag, ah) == 1 {
		goto q
	}
	goto h
J:
	c3 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = c4
	Fn1937(m, b+1568, b+1136)
	a = m.M
	U = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	if 1 < uint64(U+-1) {
		goto af
	}
	ae = *(*float64)(unsafe.Add(a, uint32(b)+1568))
	af = float64(0)
	if base.F64_gt(ae, af)|base.F64_lt(ae, af) == 1 {
		goto r
	}
	goto g
I:
	c1 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = c2
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4676925540861476864
	goto b
H:
	cZ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = c0
	Fn2019(m, l0, b+944)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	goto b
G:
	cX = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = cY
	Fn2089(m, l0, b+928)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	goto b
F:
	cV = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = cW
	Fn2237(m, l0, b+912)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	goto b
E:
	cH = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = cI
	Fn1937(m, b+1584, b+896)
	a = m.M
	T = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	if 1 < uint64(T+-1) {
		goto ag
	}
	ac = *(*float64)(unsafe.Add(a, uint32(b)+1584))
	ad = float64(0)
	if base.F64_gt(ac, ad)|base.F64_lt(ac, ad) == 1 {
		goto s
	}
	goto f
D:
	ct = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = cu
	Fn1937(m, b+1600, b+720)
	a = m.M
	S = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	if 1 < uint64(S+-1) {
		goto ah
	}
	aa = *(*float64)(unsafe.Add(a, uint32(b)+1600))
	ab = float64(0)
	if base.F64_gt(aa, ab)|base.F64_lt(aa, ab) == 1 {
		goto t
	}
	goto e
C:
	cr = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = cs
	Fn1679(m, l0, b+544)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto b
B:
	cd = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = ce
	Fn1937(m, b+1616, b+528)
	a = m.M
	R = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	if 1 < uint64(R+-1) {
		goto ai
	}
	Y = *(*float64)(unsafe.Add(a, uint32(b)+1616))
	Z = float64(0)
	if base.F64_gt(Y, Z)|base.F64_lt(Y, Z) == 1 {
		goto u
	}
	goto d
A:
	bZ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = b0
	Fn1937(m, b+1648, b+352)
	a = m.M
	Q = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	if 1 < uint64(Q+-1) {
		goto aj
	}
	W = *(*float64)(unsafe.Add(a, uint32(b)+1648))
	X = float64(0)
	if base.F64_gt(W, X)|base.F64_lt(W, X) == 1 {
		goto v
	}
	goto c
z:
	bX = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bY
	Fn1767(m, l0, b+176)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto b
x:
	bV = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bW
	Fn1949(m, l0, b+160)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto b
w:
	u = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = u
	bT = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = u
	Fn1877(m, l0, b+144, b+128)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto b
v:
	b3 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = b4
	Fn3826(m, b+1696, b+320, 2904, 1723336)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)+1704))
	if aq == 6 {
		goto ak
	}
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = b8
	Fn2484(m, b+1632, b+304, b+288)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
al:
	cb = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = cc
	goto k
aj:
	if Q == 0 {
		goto c
	}
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = b2
	ao = Fn3700(m, b+336)
	a = m.M
	if ao == 0 {
		goto c
	}
	goto v
ak:
	as = *(*int32)(unsafe.Add(a, _consts[1]))
	er = *(*float64)(unsafe.Add(a, uint32(b)+1696))
	x = base.I32_trunc_sat_f64_u(er)
	y = *(*int32)(unsafe.Add(a, uint32(as+x)))
	if 2656 <= uint32(y) {
		goto X
	}
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3832)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3824)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3808)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3816)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3792)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3800)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3776)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3784)) = c
	b9 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ca
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = c
	at = *(*int32)(unsafe.Add(a, uint32(y<<2)+uint32(_consts[96])))
	m.T0[at].(func(*base.Module, int32, int64, int32, int32, int32, int32, int32))(m, b+1632, base.I64_extend_i32_u(x), b+272, b+256, b+240, b+224, b+208)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto al
u:
	ch = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = ci
	Fn3826(m, b+1696, b+496, 2904, 1723408)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(b)+1704))
	if ax == 6 {
		goto am
	}
	cj = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = cm
	Fn2484(m, b+1632, b+480, b+464)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
an:
	cp = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = cq
	goto l
ai:
	if R == 0 {
		goto d
	}
	cf = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = cg
	av = Fn3700(m, b+512)
	a = m.M
	if av == 0 {
		goto d
	}
	goto u
am:
	az = *(*int32)(unsafe.Add(a, _consts[1]))
	es = *(*float64)(unsafe.Add(a, uint32(b)+1696))
	z = base.I32_trunc_sat_f64_u(es)
	A = *(*int32)(unsafe.Add(a, uint32(az+z)))
	if 2656 <= uint32(A) {
		goto W
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3832)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3824)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3808)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3816)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3792)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3800)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3776)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3784)) = d
	cn = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = co
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = d
	aA = *(*int32)(unsafe.Add(a, uint32(A<<2)+uint32(_consts[96])))
	m.T0[aA].(func(*base.Module, int32, int64, int32, int32, int32, int32, int32))(m, b+1632, base.I64_extend_i32_u(z), b+448, b+432, b+416, b+400, b+384)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto an
t:
	cx = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = cy
	Fn3826(m, b+1696, b+688, 2904, 1723480)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(b)+1704))
	if aF == 6 {
		goto ao
	}
	cz = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = cC
	Fn2484(m, b+1632, b+672, b+656)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
ap:
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = cG
	goto m
ah:
	if S == 0 {
		goto e
	}
	cv = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = cw
	aD = Fn3700(m, b+704)
	a = m.M
	if aD == 0 {
		goto e
	}
	goto t
ao:
	aH = *(*int32)(unsafe.Add(a, _consts[1]))
	et = *(*float64)(unsafe.Add(a, uint32(b)+1696))
	B = base.I32_trunc_sat_f64_u(et)
	C = *(*int32)(unsafe.Add(a, uint32(aH+B)))
	if 2656 <= uint32(C) {
		goto V
	}
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3832)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+3824)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+3808)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+3816)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+3792)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+3800)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+3776)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+3784)) = e
	cD = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = cE
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = e
	aI = *(*int32)(unsafe.Add(a, uint32(C<<2)+uint32(_consts[96])))
	m.T0[aI].(func(*base.Module, int32, int64, int32, int32, int32, int32, int32))(m, b+1632, base.I64_extend_i32_u(B), b+640, b+624, b+608, b+592, b+576)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto ap
s:
	cL = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = cM
	Fn3826(m, b+1696, b+864, 2904, 1723552)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, uint32(b)+1704))
	if aM == 6 {
		goto aq
	}
	cN = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = cQ
	Fn2484(m, b+1632, b+848, b+832)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
ar:
	cT = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = cU
	goto n
ag:
	if T == 0 {
		goto f
	}
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = cK
	aK = Fn3700(m, b+880)
	a = m.M
	if aK == 0 {
		goto f
	}
	goto s
aq:
	aO = *(*int32)(unsafe.Add(a, _consts[1]))
	eu = *(*float64)(unsafe.Add(a, uint32(b)+1696))
	D = base.I32_trunc_sat_f64_u(eu)
	E = *(*int32)(unsafe.Add(a, uint32(aO+D)))
	if 2656 <= uint32(E) {
		goto U
	}
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3832)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3824)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3808)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3816)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3792)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3800)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3776)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3784)) = f
	cR = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = cS
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = f
	aP = *(*int32)(unsafe.Add(a, uint32(E<<2)+uint32(_consts[96])))
	m.T0[aP].(func(*base.Module, int32, int64, int32, int32, int32, int32, int32))(m, b+1632, base.I64_extend_i32_u(D), b+816, b+800, b+784, b+768, b+752)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	goto ar
r:
	c7 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = c8
	Fn3826(m, b+1696, b+1104, 2904, 1723624)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	aW = *(*int32)(unsafe.Add(a, uint32(b)+1704))
	if aW == 6 {
		goto as
	}
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = da
	db = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = dc
	Fn2484(m, b+1632, b+1088, b+1072)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
at:
	df = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = dg
	goto o
af:
	if U == 0 {
		goto g
	}
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = c6
	aU = Fn3700(m, b+1120)
	a = m.M
	if aU == 0 {
		goto g
	}
	goto r
as:
	aY = *(*int32)(unsafe.Add(a, _consts[1]))
	ev = *(*float64)(unsafe.Add(a, uint32(b)+1696))
	F = base.I32_trunc_sat_f64_u(ev)
	G = *(*int32)(unsafe.Add(a, uint32(aY+F)))
	if 2656 <= uint32(G) {
		goto T
	}
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3832)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+3824)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+3808)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+3816)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+3792)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+3800)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+3776)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+3784)) = g
	dd = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = de
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = g
	aZ = *(*int32)(unsafe.Add(a, uint32(G<<2)+uint32(_consts[96])))
	m.T0[aZ].(func(*base.Module, int32, int64, int32, int32, int32, int32, int32))(m, b+1632, base.I64_extend_i32_u(F), b+1056, b+1040, b+1024, b+1008, b+992)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	goto at
q:
	dl = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = dm
	Fn3826(m, b+1696, b+1296, 2904, 1723696)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+1704))
	if a3 == 6 {
		goto au
	}
	dn = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = dq
	Fn2484(m, b+1632, b+1280, b+1264)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
av:
	dt = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = du
	goto p
ae:
	if V == 0 {
		goto h
	}
	dj = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = dk
	a1 = Fn3700(m, b+1312)
	a = m.M
	if a1 == 0 {
		goto h
	}
	goto q
au:
	a5 = *(*int32)(unsafe.Add(a, _consts[1]))
	ew = *(*float64)(unsafe.Add(a, uint32(b)+1696))
	H = base.I32_trunc_sat_f64_u(ew)
	I = *(*int32)(unsafe.Add(a, uint32(a5+H)))
	if 2656 <= uint32(I) {
		goto S
	}
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3832)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+3824)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+3808)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+3816)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+3792)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+3800)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+3776)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+3784)) = h
	dr = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = ds
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = h
	a6 = *(*int32)(unsafe.Add(a, uint32(I<<2)+uint32(_consts[96])))
	m.T0[a6].(func(*base.Module, int32, int64, int32, int32, int32, int32, int32))(m, b+1632, base.I64_extend_i32_u(H), b+1248, b+1232, b+1216, b+1200, b+1184)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	goto av
ac:
	dx = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = dy
	Fn2087(m, b+3824, b+1360)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	goto ad
Y:
	dL = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = dM
	Fn1946(m, b+1712, b+1376)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	goto ab
Z:
	ez = *(*float64)(unsafe.Add(a, uint32(b)+1696))
	K = base.I32_trunc_sat_f64_u(ez)
	L = *(*int32)(unsafe.Add(a, uint32(J+K)))
	if 2656 <= uint32(L) {
		goto R
	}
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3832)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+3824)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+3808)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+3816)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+3792)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+3800)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+3776)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+3784)) = i
	dH = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = dI
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = i
	bg = *(*int32)(unsafe.Add(a, uint32(L<<2)+uint32(_consts[96])))
	m.T0[bg].(func(*base.Module, int32, int64, int32, int32, int32, int32, int32))(m, b+1632, base.I64_extend_i32_u(K), b+1456, b+1440, b+1424, b+1408, b+1392)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	goto aa
P:
	bm = *(*int32)(unsafe.Add(a, _consts[1]))
	eA = *(*float64)(unsafe.Add(a, uint32(b)+1680))
	N = base.I32_trunc_sat_f64_u(eA)
	O = *(*int32)(unsafe.Add(a, uint32(bm+N)))
	if 2656 <= uint32(O) {
		goto Q
	}
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3832)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+3824)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+3808)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+3816)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+3792)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+3800)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+3776)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+3784)) = j
	dV = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dW
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(b))) = j
	bn = *(*int32)(unsafe.Add(a, uint32(O<<2)+uint32(_consts[96])))
	m.T0[bn].(func(*base.Module, int32, int64, int32, int32, int32, int32, int32))(m, b+1632, base.I64_extend_i32_u(N), b+64, b+48, b+32, b+16, b)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	goto j
	goto j
}
