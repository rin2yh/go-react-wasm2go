package p52

import (
	base "github.com/rin2yh/go-react-wasm2go/internal/enginedev/base"
	_ "github.com/rin2yh/go-react-wasm2go/internal/enginedev/p51"
	"math"
	"unsafe"
)

func Fn85(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	Fn1427(m, b+1088)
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
	Fn3723(m, l1)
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
	Fn3806(m, b+1056, b+784, 86328, 1322792)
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
	Fn3806(m, b+3152, b+544, 123240, 1323944)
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
	Fn1523(m, b+3152, b+528)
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
	Fn1523(m, b+3136, b+512)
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
	cd = Fn3680(m, b+416)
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
	cv = Fn3680(m, b+384)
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
	Fn3723(m, l1)
	a = m.M
ag:
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = e
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[26]))) = uint8(aa)
	*(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[25]))) = eL
	if uint32(aa&255) < 3 {
		goto ah
	}
	Fn3723(m, l1)
	a = m.M
ah:
	el = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = el
	em = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = em
	Fn3806(m, b+3152, b+192, 146088, 1324016)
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
	Fn1559(m, b+3152, b+176, 5712, b+160, 1324088, 1)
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
	Fn3694(m, 42, 85048)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
al:
	Fn3694(m, 42, 85048)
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
	Fn3806(m, b+976, b+720, 149152, 1322864)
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
	Fn3806(m, b+944, b+704, 149152, 1322936)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	dq = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = dr
	Fn3806(m, b+928, b+688, 176368, 1323008)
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
	Fn78(m, b+3152, l1, b+592, b+576, b+560)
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
	Fn3806(m, b+3152, b+768, 149152, 1323800)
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
	Fn3806(m, b+960, b+752, 90520, 1323872)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	df = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = dg
	Fn1002(m, b+3152, l1, b+736)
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
	Fn3806(m, b+3152, b+656, 149152, 1323080)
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
	Fn3806(m, b+912, b+640, 176368, 1323152)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	dx = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = dy
	Fn3806(m, b+3152, b+624, 176384, 1323224)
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
	Fn1158(m, b+3152, b+608)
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
	bZ = Fn3680(m, b+672)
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
	b8 = Fn3800(m, b+496, b+480)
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
	cw = Fn3800(m, b+368, b+352)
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
	ca = Fn3680(m, b+464)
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
	cb = Fn3800(m, b+448, b+432)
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
	ce = Fn3680(m, b+400)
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
	cQ = Fn3800(m, b+256, b+240)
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
	Fn3723(m, l1)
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
	cT = Fn3800(m, b+224, b+208)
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
	Fn3723(m, l1)
	a = m.M
	goto h
j:
	Fn3723(m, l1)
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
	Fn3806(m, b+3152, b+144, 149136, 1324160)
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
	Fn3806(m, b+3152, b+128, 5712, 1324232)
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
	as = Fn3674(m, cZ, 6)
	a = m.M
	c0 = *(*int32)(unsafe.Add(a, _consts[1]))
	at = as + c0
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(at))) = bt + 806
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
	Fn602(m, b+3152, b+112, l1, b+96, b+80, b+64)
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
	Fn1559(m, b+3152, b+16, 5712, b, 1325456, 1)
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
	Fn3723(m, l1)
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
	c2 = Fn3787(m, b+48, b+32)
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
	Fn1427(m, b+1280)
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
	Fn1511(m, b+1232, ap)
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
	bj = Fn3774(m, 188600)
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
	Fn2020(m, b+1096, b+736, 1072808, b+720)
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
	Fn3806(m, b+1064, b+640, 147936, 1398392)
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
	Fn3806(m, b+1048, b+624, 148216, 1398464)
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
	Fn3806(m, b+1248, b+608, 148216, 1398536)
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
	Fn3806(m, b+1032, b+592, 158120, 1398608)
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
	Fn3806(m, b+1016, b+576, 85736, 1398680)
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
	Fn3694(m, 42, 85048)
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
	Fn1427(m, b+3360)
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
	Fn1101(m, b+3344, l1, b+160, b+144, b+128, b+112)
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
	Fn492(m, l4, l1, b+96)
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
	Fn3694(m, 42, 85048)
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
	Fn3806(m, b+984, b+528, 158144, 1398824)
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
	Fn2469(m, b+1128, b+512, b+496, b+480, b+464)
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
	Fn1559(m, b+936, b+448, 188392, b+432, 1072880, 1)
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
	Fn1559(m, b+920, b+416, 188416, b+400, 1072952, 1)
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
	Fn2469(m, b+904, b+384, b+368, b+352, b+336)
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
	aD = Fn1423(m, bG, aC*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[47])) = aD
	if aD != 0 {
		goto M
	}
	Fn2089(m)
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
	bm = Fn3680(m, b+688)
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
	Fn1559(m, b+1000, b+560, 85736, b+544, 1398752, 1)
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
	av = Fn1423(m, bz, au*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[47])) = av
	if av != 0 {
		goto R
	}
	Fn2089(m)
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
	Fn1101(m, b+856, l1, b+304, b+288, b+272, b+256)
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
	aI = Fn3804(m, b+240, b+224)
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
	Fn972(m, b+1184, l1)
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
	bO = Fn3680(m, b+320)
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
	Fn1559(m, b+792, b+208, 85736, b+192, 1398896, 1)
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
	Fn3692(m, b+176)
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
func Fn439(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn1427(m, b+1728)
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
	Fn3806(m, b+1712, b+1280, 376, 1633760)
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
	Fn3806(m, b+3776, b+896, 123240, 1634120)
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
	Fn1523(m, b+3776, b+880)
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
	Fn1523(m, b+1424, b+864)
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
	am = int64(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[50]))))
	ep = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[51])))
	*(*float64)(unsafe.Add(a, uint32(b)+1616)) = ep
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = am
	cG = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = cG
	Fn3806(m, b+3776, b+848, 141728, 1634192)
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
	Fn2469(m, b+3776, b+832, b+816, b+800, b+784)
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
	Fn415(m, b+3776, l1, b+416)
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
	Fn1333(m, b+3776, l1, b+400, b+384, b+368, b+352, b+336, b+320)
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
	Fn1427(m, b+3776)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
m:
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[52]))))
	R = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[52]))) = uint8(R)
	et = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[53]))) = 0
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
	o = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[54]))))
	z = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[55])))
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
	Fn1777(m, b+1520, b+144, b+128, -1554927784)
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
	Fn1523(m, b+1424, b+112)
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
	Fn1559(m, b+3776, b+96, 48512, b+80, 1635488, V)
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
	Fn434(m, b+3776, l1, b+64, b+48, b+32, b+16)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	ei = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ej
	Fn3806(m, b+3776, b, 146088, 1635560)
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
	Fn3806(m, b+1696, b+1248, 376, 1633832)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	cb = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = cc
	Fn3806(m, b+1680, b+1232, 86520, 1633904)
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
	Fn1896(m, b+1504, b+1216)
	a = m.M
	cf = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = cg
	bf = Fn3786(m, b+1200, 26696, 8)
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
	bc = Fn3680(m, b+1264)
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
	D = Fn3674(m, bg, 6)
	a = m.M
	bi = *(*int32)(unsafe.Add(a, _consts[1]))
	E = D + bi
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(E))) = bh + 231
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
	aa = int64(*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[56]))))
	ek = *(*float64)(unsafe.Add(a, uint32(k)+uint32(_consts[57])))
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = ek
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = aa
	cn = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = cn
	Fn2471(m, b+1664, b+1104, b+1088)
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
	bk = Fn3680(m, b+1120)
	a = m.M
	if bk != 0 {
		goto q
	}
	goto g
r:
	h = 1
	goto c
h:
	cq = *(*int64)(unsafe.Add(a, _consts[58]))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = cq
	cr = *(*int64)(unsafe.Add(a, _consts[59]))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = cr
	Fn3806(m, b+3776, b+1056, 84560, 1633976)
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
	Fn3806(m, b+3776, b+1040, 84576, 1634048)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	em = *(*float64)(unsafe.Add(a, uint32(b)+3776))
	*(*float64)(unsafe.Add(a, uint32(b)+1600)) = em
	ad = 4686985797377720320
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
	Fn3633(m, b+3776, b+1024, b+1008, b+992, b+976, b+960)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	en = *(*float64)(unsafe.Add(a, uint32(k)+uint32(_consts[57])))
	*(*float64)(unsafe.Add(a, uint32(b)+1584)) = en
	ai = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = ai
	aj = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = aj
	ak = int64(*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[56]))))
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
	Fn2466(m, b+3776, b+944, b+928, b+912)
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
	bn = Fn3680(m, b+1072)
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
	Fn3806(m, b+3776, b+768, 86568, 1634264)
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
	Fn3806(m, b+3776, b+720, 145328, 1634336)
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
	P = Fn3674(m, bC, 6)
	a = m.M
	bE = *(*int32)(unsafe.Add(a, _consts[1]))
	Q = P + bE
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bD + 231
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
	er = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[60])))
	*(*float64)(unsafe.Add(a, uint32(b)+1600)) = er
	au = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = av
	aw = int64(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[61]))))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = au
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = c3
	Fn2471(m, b+3776, b+608, b+592)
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
	bB = Fn3680(m, b+704)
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
	bG = Fn3680(m, b+624)
	a = m.M
	if bG != 0 {
		goto t
	}
	goto i
j:
	es = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[60])))
	*(*float64)(unsafe.Add(a, uint32(b)+1568)) = es
	ax = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = ax
	ay = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = ay
	az = int64(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[61]))))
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
	Fn2466(m, b+3776, b+560, b+544, b+528)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	c9 = *(*int64)(unsafe.Add(a, _consts[58]))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = c9
	da = *(*int64)(unsafe.Add(a, _consts[59]))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = da
	Fn3806(m, b+1552, b+512, 84560, 1634408)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	db = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = dc
	Fn3806(m, b+1536, b+496, 84576, 1634480)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	aA = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = aB
	aC = 4686991844691673088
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
	Fn2469(m, b+3776, b+480, b+464, b+448, b+432)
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
	bI = Fn3680(m, b+576)
	a = m.M
	if bI != 0 {
		goto b
	}
	goto j
H:
	Fn3694(m, 42, 85048)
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
	Fn433(m, b+3776, l1, b+288, b+272, b+256)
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
	Fn1106(m, l0, l1, b+240, b+224, b+208)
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
	bS = Fn3680(m, b+304)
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
	bV = Fn3680(m, b+192)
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
	Fn409(m, b+3776, l1, b+160)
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
	bW = Fn3680(m, b+176)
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
func Fn628(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	Fn1427(m, b+1648)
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
	G = 4686339009662681088
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = G
	Fn1978(m, b+1632, b+1136, 231454210)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	bY = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = bZ
	Fn3806(m, b+1616, b+1120, 206616, 1482272)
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
	Fn2464(m, b+1360, b+1104, b+1088, b+1072)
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
	b8 = *(*int64)(unsafe.Add(a, _consts[59]))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = b8
	b9 = *(*int64)(unsafe.Add(a, _consts[58]))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = b9
	Fn3806(m, b+1568, b+1024, 206640, 1482344)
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
	Fn2464(m, b+1536, b+1008, b+992, b+976)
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
	Fn1801(m, b+1520, b+960, b+944)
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
	Fn2486(m, b+1504, b+928, b+912, b+896)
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
	Fn1765(m, b+1488, b+880, b+864)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
w:
	U = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = U
	V = 4686339834296401920
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = U
	ck = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = cl
	Fn1710(m, b+1584, b+848, b+832)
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
	Fn3806(m, b+3696, b+816, 99032, 1482416)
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
	Fn1559(m, b+3696, b+800, 177336, b+784, 1482488, 1)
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
	Z = 4686003108860395520
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = Z
	aa = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = aa
	Fn1978(m, b+3696, b+720, -1907177079)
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
	Fn2464(m, l4, b+704, b+688, b+672)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	cI = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = cJ
	Fn3806(m, b+3696, b+656, 122544, 1482704)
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
	bd = Fn3786(m, b+640, 206648, 6)
	a = m.M
	if bd == 0 {
		goto m
	}
	cK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = cL
	Fn3806(m, b+3696, b+624, 197448, 1482776)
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
	Fn2475(m, l3, b+608, b+592)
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
	Fn630(m, b+1616, l1, b+512)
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
	aZ = Fn3787(m, b+1056, b+1040)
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
	Fn3694(m, 42, 85048)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
K:
	Fn3694(m, 42, 85048)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
L:
	Fn3694(m, 42, 85048)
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
	Fn3806(m, b+3696, b+496, 99032, 1482992)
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
	aQ = float64(206664)
	if base.F64_ne(aP, float64(1)) != 0 {
		goto O
	}
	aR = float64(177440)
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
	Fn1559(m, b+3696, b+464, 122544, b+448, 1483064, 1)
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
	Fn3806(m, b+3696, b+432, 108896, 1483136)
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
	Fn1765(m, b+3696, b+416, b+400)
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
	ay = 4684445100883836928
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ax
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = d1
	Fn1710(m, b+1456, b+384, b+368)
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
	Fn1559(m, b+3696, b+352, 107960, b+336, 1483208, 1)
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
	Fn3806(m, b+1440, b+320, 108840, 1483280)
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
	Fn1765(m, b+1424, b+304, b+288)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
T:
	aB = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = aB
	aC = 4684445100883836928
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aB
	ed = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ee
	Fn1710(m, b+1408, b+272, b+256)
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
	Fn1559(m, b+1392, b+240, 107912, b+224, 1483352, 1)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	goto m
y:
	Fn3694(m, 42, 85048)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
U:
	Fn3694(m, 42, 85048)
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
	Fn3806(m, b+3696, b+768, 99032, 1482560)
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
	Fn1559(m, b+1600, b+752, 177384, b+736, 1482632, 1)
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
	Fn2465(m, b+3696, b+576)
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
	Fn2465(m, b+3696, b+560)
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
	Fn2157(m, b+3696, b+112, e)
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
	Fn3806(m, b+3696, b+96, 122000, 1482848)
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
	bn = Fn3800(m, b+544, b+528)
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
	Fn1679(m, b+3696, b+176, b+160)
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
	Fn2471(m, b+1552, b+144, b+128)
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
	Fn2471(m, b+3696, b+208, b+192)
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
	Fn3806(m, b+3696, b+48, 121056, 1482920)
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
	C = Fn3800(m, b+80, b+64)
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
	bz = Fn3800(m, b+32, b+16)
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
	bB = Fn3680(m, b)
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
	Fn2465(m, b+3696, b+480)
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
func Fn788(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aV, b, aW, aX, aY, v, w, aZ, a0, a1, g, d, a2, a3, a4, x int32
	var a5, a6, a7, y, a8, a9, ba, z, bb, bc, bd, A, be, bf, bg, B int32
	var bh, bi, bj, bk, C, bl, bm, bn, bo, D, bp, bq, br, E, bs, bt int32
	var bu, F, bv, bw, bx, i, by, bz, bA, bB, bC, bD, bE, bF, j, bG int32
	var k, bH, h, bI, G, l, bJ, bK, n, bL, bM, o, bN, bO, p, bP int32
	var bQ, bR, bS int32
	var e, bT, bU, H, bV, I, bW, bX, bY, J, bZ, b0, K, b1, b2, b3 int64
	var b4, b5, L, N, b6, b7, O, P, b8, b9, Q, R, ca, cb, S, T int64
	var cc, cd, U, V, ce, cf, W, X, cg, ch, Y, Z, ci, cj, aa, ab int64
	var ck, cl, ac, ad, cm, cn, ae, af, co, cp, ag, ah, cq, cr, cs, ct int64
	var q, cu, cv, cw, ai, cx, cy, cz, aj, ak, cA, cB, cC, cD, r, cE int64
	var cF, cG, cH, cI, s, cJ, cK, cL, cM, cN, al, cO, cP, am, cQ, cR int64
	var an, cS, cT, cU, cV, cW, cX, ao, ap, cY, cZ, c0, c1, c2, c3, aq int64
	var ar, c4, c5, as, at, c6, c7, c8, c9, da, db, au, dc, dd, av, de int64
	var df, aw, dg, dh, ax, di, dj, dk, dl, dm, dn, ay, do, dp, az, dq int64
	var dr, aA, ds, dt, aB, f, du, dv, dw, dx, dy, dz int64
	var dA, dB, aC, aD, dC, dD, aE, aF, t, aG, u, aH, aI, aJ, aK, aL float64
	var aM, aN, aO, aP, c, aQ, aR, aS, aT, aU, dE, dF, dG, dH float64
	aV = m.G0
	b = aV - 3632
	m.G0 = b
	if 33030144 <= uint32(b+1584) {
		goto n
	}
	aW = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aW-(b+1584)) < 131073 {
		goto n
	}
	Fn1427(m, b+1584)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto b
	}
n:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = e
	bT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = bU
	Fn3806(m, b+1552, b+1008, 147208, 1200824)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto b
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = H
	bV = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = bV
	if base.I32_wrap_i64(H) != 7 {
		goto o
	}
	dA = *(*float64)(unsafe.Add(a, uint32(b)+1568))
	if base.I32_trunc_sat_f64_u(dA) != 0 {
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
f:
	m.G0 = b + 3632
	return
b:
	return
o:
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1552)) = base.F64_convert_i32_u(l1)
	v = *(*int32)(unsafe.Add(a, _consts[1]))
	w = v + l1
	I = int64(*(*uint8)(unsafe.Add(a, uint32(w)+1232)))
	dB = *(*float64)(unsafe.Add(a, uint32(w)+1224))
	*(*float64)(unsafe.Add(a, uint32(b)+1520)) = dB
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = I
	bW = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = I
	bY = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = bY
	Fn2471(m, b+1504, b+992, b+976)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto b
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	if 1 < uint64(J+-1) {
		goto y
	}
	aC = *(*float64)(unsafe.Add(a, uint32(b)+1504))
	aD = float64(0)
	if base.F64_gt(aC, aD)|base.F64_lt(aC, aD) != 1 {
		goto g
	}
p:
	K = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = K
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = b1
	if base.I32_wrap_i64(K) != 7 {
		goto q
	}
	dC = *(*float64)(unsafe.Add(a, uint32(b)+1536))
	if base.I32_trunc_sat_f64_u(dC) != 0 {
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto f
g:
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = 0
	goto p
y:
	if J == 0 {
		goto g
	}
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = b0
	a0 = Fn3680(m, b+960)
	a = m.M
	if a0 != 0 {
		goto p
	}
	goto g
q:
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = b5
	Fn2471(m, b+1568, b+944, b+928)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if g|128 != 195 {
		c = float64(0)
		goto a
	}
	dD = *(*float64)(unsafe.Add(a, uint32(l3)))
	d = v + base.I32_trunc_sat_f64_u(dD)
	a2 = *(*int32)(unsafe.Add(a, uint32(d)))
	switch a2 + -7 {
	case 0:
		goto z
	default:
		c = float64(0)
	case 2:
		goto A
	case 4:
		goto B
	case 5:
		goto C
	case 6:
		goto D
	case 7:
		goto E
	case 9:
		goto F
	case 11:
		goto G
	case 13:
		goto H
	}
a:
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l2))) = c
	aQ = float64(0)
	if base.F64_gt(c, aQ)|base.F64_lt(c, aQ) != 1 {
		goto I
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto f
c:
	cs = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ct
	Fn3806(m, b+1216, b+560, 120784, 1200896)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto b
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = q
	cu = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = cu
	if 1 < uint64(q+-1) {
		goto J
	}
	aE = *(*float64)(unsafe.Add(a, uint32(b)+1552))
	aF = float64(0)
	i = base.F64_gt(aE, aF) | base.F64_lt(aE, aF) ^ 1
r:
	ai = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = ai
	t = base.F64_convert_i32_u(i)
	*(*float64)(unsafe.Add(a, uint32(b)+1536)) = t
	cx = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = cx
	aG = float64(0)
	if base.F64_gt(t, aG)|base.F64_lt(t, aG) != 0 {
		goto K
	}
	cy = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = cz
	Fn3806(m, b+1216, b+528, 86568, 1200968)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto b
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = ak
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = aj
	*(*int64)(unsafe.Add(a, uint32(l2))) = ak
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = cB
	bz = Fn3786(m, b+512, 101704, 6)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = 2
	u = base.F64_convert_i32_s(bz)
	*(*float64)(unsafe.Add(a, uint32(b)+1488)) = u
	aH = float64(0)
	if base.F64_gt(u, aH)|base.F64_lt(u, aH) != 0 {
		goto L
	}
	cC = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = cD
	bA = Fn3786(m, b+496, 46760, 5)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+1488)) = base.F64_convert_i32_s(bA)
L:
	r = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = r
	cE = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = cE
	if 1 < uint64(r+-1) {
		goto M
	}
	aI = *(*float64)(unsafe.Add(a, uint32(b)+1488))
	aJ = float64(0)
	if base.F64_gt(aI, aJ)|base.F64_lt(aI, aJ) != 1 {
		goto h
	}
s:
	s = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = s
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = cJ
	if 1 < uint64(s+-1) {
		goto N
	}
	aK = *(*float64)(unsafe.Add(a, uint32(b)+1472))
	aL = float64(0)
	if base.F64_gt(aK, aL)|base.F64_lt(aK, aL) != 1 {
		goto i
	}
t:
	al = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	if 1 < uint64(al+-1) {
		goto O
	}
	aM = *(*float64)(unsafe.Add(a, uint32(b)+1456))
	aN = float64(0)
	j = base.F64_gt(aM, aN) | base.F64_lt(aM, aN) ^ 1
u:
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+1536)) = base.F64_convert_i32_u(j)
K:
	am = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	if 1 < uint64(am+-1) {
		goto P
	}
	aO = *(*float64)(unsafe.Add(a, uint32(b)+1536))
	aP = float64(0)
	k = base.F64_gt(aO, aP) | base.F64_lt(aO, aP) ^ 1
v:
	c = base.F64_convert_i32_u(k)
	goto a
C:
	if g != 195 {
		goto Q
	}
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	F = bt
R:
	if F != 111 {
		c = float64(0)
		goto a
	}
	ag = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = ag
	ah = 4684618548843118592
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = ah
	cq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = cr
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = ag
	bv = Fn3787(m, b+912, b+896)
	a = m.M
	if bv == 0 {
		c = float64(0)
		goto a
	}
	goto c
F:
	if g != 195 {
		goto S
	}
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	E = bq
T:
	if E != 111 {
		c = float64(0)
		goto a
	}
	ae = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = ae
	af = 4684617724209397760
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = af
	co = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = cp
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = ae
	bs = Fn3787(m, b+880, b+864)
	a = m.M
	if bs != 0 {
		goto c
	}
	c = float64(0)
	goto a
A:
	if g != 195 {
		goto U
	}
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	D = bn
V:
	if D != 111 {
		c = float64(0)
		goto a
	}
	ac = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = ac
	ad = 4684617174453583872
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = ad
	cm = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = ac
	bp = Fn3787(m, b+848, b+832)
	a = m.M
	if bp != 0 {
		goto c
	}
	c = float64(0)
	goto a
G:
	if g != 195 {
		goto W
	}
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	C = bj
X:
	if C != 111 {
		c = float64(0)
		goto a
	}
	Y = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = Y
	Z = 4684615525186142208
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = Z
	ci = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = cj
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = Y
	bl = Fn3787(m, b+816, b+800)
	a = m.M
	if bl != 0 {
		goto c
	}
	aa = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = aa
	ab = 4684616349819863040
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = ab
	ck = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = cl
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = aa
	bm = Fn3787(m, b+784, b+768)
	a = m.M
	if bm != 0 {
		goto c
	}
	c = float64(0)
	goto a
B:
	if g != 195 {
		goto Y
	}
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	B = bf
Z:
	if B != 111 {
		c = float64(0)
		goto a
	}
	U = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = U
	V = 4684614425674514432
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = V
	ce = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = U
	bh = Fn3787(m, b+752, b+736)
	a = m.M
	if bh != 0 {
		goto c
	}
	W = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = W
	X = 4684614975430328320
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = X
	cg = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = ch
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = W
	bi = Fn3787(m, b+720, b+704)
	a = m.M
	if bi != 0 {
		goto c
	}
	c = float64(0)
	goto a
H:
	if g != 195 {
		goto aa
	}
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	A = bc
ab:
	if A != 111 {
		c = float64(0)
		goto a
	}
	S = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = S
	T = 4684613601040793600
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = T
	cc = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = cd
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = S
	be = Fn3787(m, b+688, b+672)
	a = m.M
	if be != 0 {
		goto c
	}
	c = float64(0)
	goto a
D:
	if g != 195 {
		goto ac
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	z = a9
ad:
	if z != 111 {
		c = float64(0)
		goto a
	}
	Q = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = Q
	R = 4684612776407072768
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = R
	ca = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = cb
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = Q
	bb = Fn3787(m, b+656, b+640)
	a = m.M
	if bb != 0 {
		goto c
	}
	c = float64(0)
	goto a
E:
	if g != 195 {
		goto ae
	}
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	y = a6
af:
	if y != 111 {
		c = float64(0)
		goto a
	}
	O = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = O
	P = 4684611951773351936
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = P
	b8 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = b9
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = O
	a8 = Fn3787(m, b+624, b+608)
	a = m.M
	if a8 != 0 {
		goto c
	}
	c = float64(0)
	goto a
z:
	if g != 195 {
		goto ag
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	x = a3
ah:
	if x != 111 {
		c = float64(0)
		goto a
	}
	L = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = L
	N = 4684379405064077312
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = N
	b6 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = L
	a5 = Fn3787(m, b+592, b+576)
	a = m.M
	if a5 != 0 {
		goto c
	}
	c = float64(0)
	goto a
ag:
	a4 = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	x = a4
	goto ah
ae:
	a7 = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	y = a7
	goto af
ac:
	ba = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	z = ba
	goto ad
aa:
	bd = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	A = bd
	goto ab
Y:
	bg = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	B = bg
	goto Z
W:
	bk = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	C = bk
	goto X
U:
	bo = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	D = bo
	goto V
S:
	br = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	E = br
	goto T
Q:
	bu = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	F = bu
	goto R
J:
	if base.B2i32(q == 0) != 0 {
		i = 1
		goto r
	}
	cv = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = cw
	bx = Fn3680(m, b+544)
	a = m.M
	i = base.B2i32(bx == 0)
	goto r
h:
	cH = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = cI
	bC = Fn3786(m, b+464, 149984, 6)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+1472)) = base.F64_convert_i32_s(bC)
	goto s
M:
	if r == 0 {
		goto h
	}
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = cG
	bB = Fn3680(m, b+480)
	a = m.M
	if bB != 0 {
		goto s
	}
	goto h
i:
	cM = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cN
	bE = Fn3786(m, b+432, 150792, 8)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+1456)) = base.F64_convert_i32_s(bE)
	goto t
N:
	if s == 0 {
		goto i
	}
	cK = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cL
	bD = Fn3680(m, b+448)
	a = m.M
	if bD != 0 {
		goto t
	}
	goto i
O:
	if base.B2i32(al == 0) != 0 {
		j = 1
		goto u
	}
	cO = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cP
	bF = Fn3680(m, b+416)
	a = m.M
	j = base.B2i32(bF == 0)
	goto u
P:
	if base.B2i32(am == 0) != 0 {
		k = 1
		goto v
	}
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cR
	bG = Fn3680(m, b+400)
	a = m.M
	k = base.B2i32(bG == 0)
	goto v
I:
	an = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	if 1 < uint64(an+-1) {
		goto ai
	}
	aR = *(*float64)(unsafe.Add(a, uint32(b)+1568))
	aS = float64(0)
	if base.F64_gt(aR, aS)|base.F64_lt(aR, aS) == 1 {
		goto w
	}
e:
	dy = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dz
	goto f
w:
	h = *(*int32)(unsafe.Add(a, uint32(b)+1576))
	if h == 33 {
		goto aj
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = 2
	bI = base.B2i32(h != 6)
	if h != 6 {
		goto ak
	}
	aT = float64(0)
al:
	*(*float64)(unsafe.Add(a, uint32(b)+1552)) = aT
	if bI == 0 {
		goto e
	}
am:
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 6 {
		goto j
	}
	dE = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.B2i32(l == 7)&base.B2i32(base.I32_trunc_sat_f64_u(dE) == 0) != 0 {
		goto j
	}
	if l|128 == 195 {
		goto j
	}
	ao = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = ao
	ap = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = ap
	cY = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	cZ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cZ
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cY
	Fn1765(m, b+1216, b+336, b+320)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto b
	}
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = c1
an:
	aq = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = aq
	ar = 4684619098598932480
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aq
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c5
	Fn1710(m, b+1520, b+304, b+288)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+1528))
	if n < 6 {
		goto k
	}
	dF = *(*float64)(unsafe.Add(a, uint32(b)+1520))
	if base.B2i32(n == 7)&base.B2i32(base.I32_trunc_sat_f64_u(dF) == 0) != 0 {
		goto k
	}
	if n|128 == 195 {
		goto k
	}
	as = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = as
	at = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = at
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = c7
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = at
	Fn1765(m, b+1216, b+272, b+256)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto b
	}
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = c9
ao:
	au = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = au
	dc = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = dd
	av = 4684619648354746368
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = au
	Fn1710(m, b+1488, b+240, b+224)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto b
	}
	switch h {
	case 0:
		goto ap
	case 1:
		goto aq
	case 2:
		goto ar
	case 3, 4, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66:
		goto as
	case 5:
		goto at
	case 6:
		goto au
	case 33:
		goto av
	case 67:
		goto x
	default:
	}
	if h == 195 {
		goto x
	}
as:
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = 4673071752606121984
d:
	o = *(*int32)(unsafe.Add(a, uint32(b)+1496))
	if o < 6 {
		goto l
	}
	dG = *(*float64)(unsafe.Add(a, uint32(b)+1488))
	if base.B2i32(o == 7)&base.B2i32(base.I32_trunc_sat_f64_u(dG) == 0) != 0 {
		goto l
	}
	if o|128 == 195 {
		goto l
	}
	aw = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = aw
	dg = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = dh
	ax = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aw
	Fn1765(m, b+1456, b+192, b+176)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto b
	}
aw:
	dk = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = dn
	Fn1710(m, b+1440, b+160, b+144)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+1448))
	if p < 6 {
		goto m
	}
	dH = *(*float64)(unsafe.Add(a, uint32(b)+1440))
	if base.B2i32(p == 7)&base.B2i32(base.I32_trunc_sat_f64_u(dH) == 0) != 0 {
		goto m
	}
	if p|128 == 195 {
		goto m
	}
	ay = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = ay
	do = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = dp
	az = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ay
	Fn1765(m, b+1424, b+128, b+112)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto b
	}
ax:
	aA = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = aA
	ds = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dt
	aB = 4684621847378001920
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aA
	Fn1710(m, b+1408, b+96, b+80)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto b
	}
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = f
	du = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dv
	Fn1509(m, b+1072, b+64, b+48, b+32, b+16)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto b
	}
	dw = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b))) = dx
	Fn3692(m, b)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	if an == 0 {
		goto e
	}
	cS = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cT
	bH = Fn3680(m, b+384)
	a = m.M
	if bH == 0 {
		goto e
	}
	goto w
aj:
	cU = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cV
	Fn1896(m, b+1200, b+368)
	a = m.M
	cW = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cX
	G = Fn3786(m, b+352, 26696, 8)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = 2
	if G != 0 {
		goto ay
	}
	aU = float64(1)
az:
	*(*float64)(unsafe.Add(a, uint32(b)+1552)) = aU
	if G != 0 {
		goto e
	}
	goto am
ak:
	aT = float64(1)
	goto al
ay:
	aU = float64(0)
	goto az
j:
	c2 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = c3
	goto an
k:
	da = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = db
	goto ao
x:
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = 4658498825491578880
	goto d
av:
	de = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = df
	Fn1896(m, b+1472, b+208)
	a = m.M
	goto d
at:
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = 4680518744861048832
	goto d
au:
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = 4673067354559610880
	goto d
ap:
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = 4647925921678884864
	goto d
ar:
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = 4680517645349421056
	goto d
aq:
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = 4641803840935428096
	goto d
l:
	di = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = dj
	goto aw
m:
	dq = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = dr
	goto ax
}
func Fn1104(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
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
	Fn1427(m, b+1712)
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
	u = int32(*(*uint8)(unsafe.Add(a, _consts[62])))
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
	Fn3806(m, b+3760, b+1040, 86328, 1519496)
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
	Fn3806(m, b+3760, b+1024, 147936, 1519568)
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
	Fn3806(m, b+3760, b+1008, 159616, 1519640)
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
	Fn3806(m, b+3760, b+992, 86568, 1519712)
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
	Fn3806(m, b+1600, b+976, 150192, 1519784)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	cY = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = cZ
	Fn3806(m, b+1584, b+960, 3152, 1519856)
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
	Fn3806(m, b+1552, b+944, 3152, 1519928)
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
	Fn2469(m, b+1536, b+928, b+912, b+896, b+880)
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
	Fn3806(m, b+3760, b+144, 5712, 1520576)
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
	Fn3694(m, 42, 85048)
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
	a6 = 4686460230819643392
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
	Fn1509(m, b+1296, b+224, b+208, b+192, b+176)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	eD = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = eE
	Fn3692(m, b+160)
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
	a4 = 4686460230819643392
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
	Fn1509(m, b+1408, b+656, b+640, b+624, b+608)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	eB = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = eC
	Fn3692(m, b+592)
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
	Fn1103(m, b+3760, b, b+128, b+112, b+96, b+80)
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
	Fn1777(m, b+1456, b+64, b+48, -1554927784)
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
	Fn1523(m, b+1152, b+32)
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
	Fn1559(m, b+3760, b+16, 48512, b, 1523600, 1)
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
	Fn1523(m, b+3760, b+1104)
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
	Fn1996(m, b+1664, b+1072)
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
	Fn1523(m, b+3760, b+1056)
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
	Fn3806(m, b+3760, b+1120, 48512, 1519352)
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
	Fn1996(m, b+1680, b+1136)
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
	Fn3806(m, b+3760, b+1088, 48512, 1519424)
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
	Fn3806(m, b+3760, b+576, 91560, 1520072)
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
	Fn3806(m, b+3760, b+784, 88560, 1520000)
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
	Fn2464(m, b+3760, b+768, b+752, b+736)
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
	bG = Fn3680(m, b+864)
	a = m.M
	if bG != 0 {
		g = e
		f = d
		goto b
	}
	goto e
Q:
	ae = int32(*(*uint8)(unsafe.Add(a, _consts[63])))
	af = int32(*(*uint16)(unsafe.Add(a, uint32(ae<<1)+uint32(_consts[64]))))
	G = ae * 12
	x = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[65])))
	bQ = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[66])))
	if uint32(bQ) <= uint32(x) {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[65]))) = x + af
	bR = *(*int32)(unsafe.Add(a, _consts[67]))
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
	Fn3768(m, n, 0, b+672)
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
	Fn3806(m, b+1488, b+848, 88560, 1696184)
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
	Fn2464(m, b+3760, b+832, b+816, b+800)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	goto l
S:
	ab = 72
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(u<<1)+uint32(_consts[64]))))
	F = u * 12
	v = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[65])))
	bK = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[66])))
	if uint32(bK) <= uint32(v) {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[65]))) = v + ac
	bL = *(*int32)(unsafe.Add(a, _consts[67]))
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
	Fn3768(m, s, ad, b+720)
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
	Fn1774(m, b+3760, b+704, b+688)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	goto l
V:
	bM = Fn3696(m, ac, ab)
	a = m.M
	s = bM
	goto W
T:
	bT = Fn3696(m, af, 72)
	a = m.M
	n = bT
	goto U
f:
	dI = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = dJ
	Fn3806(m, b+1568, b+528, 147936, 1520144)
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
	Fn3806(m, b+3760, b+512, 149152, 1520216)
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
	Fn3806(m, b+3760, b+496, 149152, 1520288)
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
	Fn3806(m, b+1520, b+480, 149152, 1520360)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	dP = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = dQ
	Fn3806(m, b+3760, b+464, 149152, 1520432)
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
	bW = Fn3787(m, b+560, b+544)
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
	Fn3806(m, b+1472, b+352, 88560, 1520504)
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
	Fn2464(m, b+1504, b+336, b+320, b+304)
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
	b2 = Fn3787(m, b+448, b+432)
	a = m.M
	if b2 != 0 {
		g = e
		f = d
		goto b
	}
	goto c
ac:
	ap = int32(*(*uint8)(unsafe.Add(a, _consts[63])))
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(ap<<1)+uint32(_consts[64]))))
	I = ap * 12
	B = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[65])))
	cc = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[66])))
	if uint32(cc) <= uint32(B) {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[65]))) = B + aq
	cd = *(*int32)(unsafe.Add(a, _consts[67]))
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
	Fn3768(m, o, 0, b+240)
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
	Fn3806(m, b+3760, b+416, 88560, 1696256)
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
	Fn2464(m, b+3760, b+400, b+384, b+368)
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
	an = int32(*(*uint16)(unsafe.Add(a, uint32(u<<1)+uint32(_consts[64]))))
	H = u * 12
	z = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[65])))
	b6 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[66])))
	if uint32(b6) <= uint32(z) {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[65]))) = z + an
	b7 = *(*int32)(unsafe.Add(a, _consts[67]))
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
	Fn3768(m, t, ao, b+288)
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
	Fn1774(m, b+3760, b+272, b+256)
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
	b8 = Fn3696(m, an, am)
	a = m.M
	t = b8
	goto ak
ah:
	cf = Fn3696(m, aq, 72)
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
func Fn1153(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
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
	Fn1427(m, b+1472)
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
	Fn3806(m, b+3536, b+976, 147936, 1458008)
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
	Fn3806(m, b+3536, b+960, 146088, 1458080)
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
	Fn3806(m, b+3536, b+944, 149136, 1458152)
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
	Fn3806(m, b+3536, b+928, 86328, 1458224)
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
	Fn3806(m, b+3536, b+912, 86568, 1458296)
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
	Fn3806(m, b+3536, b+896, 157384, 1458368)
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
	Fn2464(m, b+1408, b+720, b+704, b+688)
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
	Fn2483(m, b+1104, b+672, b+656)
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
	Fn1896(m, b+1088, b+624)
	a = m.M
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = c1
	bN = Fn3786(m, b+608, 26712, 6)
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
	Fn3806(m, b+3536, b+592, 86176, 1458512)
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
	Fn3806(m, b+1312, b+544, 86584, 1458584)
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
	Fn3806(m, b+3536, b+528, 92240, 1458656)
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
	Fn2483(m, b+3536, b+384, b+368)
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
	Fn1559(m, b+1360, b+288, 159784, b+272, 1458872, 1)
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
	Fn1152(m, b+1440, l2, b+240, b+224)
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
	ak = Fn3674(m, b7, 6)
	a = m.M
	b8 = *(*int32)(unsafe.Add(a, _consts[1]))
	al = ak + b8
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(al))) = bq + 443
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
	Fn1153(m, b+3536, b+160, l2, b+144, b+128, b+112, b+96, b+80)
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
	Fn3694(m, 42, 85048)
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
	Fn3806(m, b+3536, b+880, 86520, 1458440)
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
	Fn2483(m, b+1136, b+816, b+800)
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
	Fn2483(m, b+3536, b+768, b+752)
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
	at = 4686190575592931328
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
	Fn1509(m, b+1232, b+64, b+48, b+32, b+16)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b))) = cB
	Fn3692(m, b)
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
	Fn2464(m, b+3536, b+864, b+848, b+832)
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
	bG = Fn3680(m, b+784)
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
	bI = Fn3680(m, b+736)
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
	bM = Fn3680(m, b+640)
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
		bP = Fn3787(m, b+576, b+560)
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
	Fn3806(m, b+1280, b+512, 92256, 1458728)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	dd = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = de
	Fn3806(m, b+1264, b+496, 6328, 1458800)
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
	Fn2464(m, b+3536, b+480, b+464, b+448)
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
	Fn2483(m, b+3536, b+432, b+416)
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
	bW = Fn3680(m, b+400)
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
	bY = Fn3680(m, b+352)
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
	Fn2483(m, b+3536, b+336, b+320)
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
	b0 = Fn3680(m, b+304)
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
	b3 = Fn3680(m, b+256)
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
func Fn1588(m *base.Module, l0 int32, l1 int32) {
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
	bU = int32(*(*uint8)(unsafe.Add(a, _consts[63])))
	bV = int32(*(*uint16)(unsafe.Add(a, uint32(bU<<1)+uint32(_consts[64]))))
	as = bU * 12
	af = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[65])))
	eg = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[66])))
	if uint32(eg) <= uint32(af) {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[65]))) = af + bV
	eh = *(*int32)(unsafe.Add(a, _consts[67]))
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
	Fn1507(m, b+992, b+640)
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
	c8 = *(*int64)(unsafe.Add(a, _consts[68]))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = c8
	c9 = *(*int64)(unsafe.Add(a, _consts[69]))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = c9
	bZ = base.I32_trunc_sat_f64_u(fl)
	Fn3771(m, bZ, 4, g+16)
	a = m.M
	eo = *(*int32)(unsafe.Add(a, _consts[43]))
	ep = *(*int32)(unsafe.Add(a, _consts[70]))
	*(*float64)(unsafe.Add(a, uint32(g)+32)) = base.F64_convert_i32_s(eo - ep)
	a8 = 1
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = a8
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = a8
	da = *(*int64)(unsafe.Add(a, uint32(g)+32))
	*(*int64)(unsafe.Add(a, uint32(g))) = da
	Fn3771(m, bZ, 5, g)
	a = m.M
	db = *(*int64)(unsafe.Add(a, uint32(at)+8))
	*(*int64)(unsafe.Add(a, _consts[68])) = db
	dc = *(*int64)(unsafe.Add(a, uint32(at)))
	*(*int64)(unsafe.Add(a, _consts[69])) = dc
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
	Fn3779(m, b+1040, c, b)
	a = m.M
	i = a2
	k = cH
	h = O
	goto n
G:
	ej = Fn3696(m, bV, 72)
	a = m.M
	c = ej
	goto H
a:
	return
L:
	Fn3694(m, 42, 46192)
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
	fo = *(*float64)(unsafe.Add(a, _consts[69]))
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
	*(*int64)(unsafe.Add(a, _consts[68])) = di
	dj = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, _consts[69])) = dj
	m.G0 = e + 16
	dk = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = dl
	Fn1589(m, b+1040, b+576)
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
	Fn1681(m, b+944, b+608)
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
	ew = Fn3680(m, b+592)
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
		Fn3675(m, e, y)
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
	Fn1759(m, b+1008, b+560, b+544)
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
	Fn1514(m, b+1040, b+528)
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
	Fn2138(m, b+1040, b+224, b+208)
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
	Fn2138(m, b+1040, b+192, b+176)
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
	eQ = Fn3799(m, b+128, b+112)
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
	Fn2138(m, b+1040, b+352, b+336)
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
	Fn2138(m, b+1040, b+320, b+304)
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
	eX = Fn3799(m, b+256, b+240)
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
	Fn1759(m, b+976, b+160, b+144)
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
		Fn3675(m, l, A)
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
	Fn1759(m, b+976, b+288, b+272)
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
		Fn3675(m, n, B)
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
	Fn3771(m, c, ai, b+464)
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
	Fn1764(m, b+976, b+512, b+496, b+480)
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
	e6 = Fn3799(m, b+416, b+400)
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
	fa = Fn3799(m, b+384, b+368)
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
	Fn1759(m, b+1040, b+448, b+432)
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
		Fn3675(m, o, D)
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
		Fn3675(m, p, E)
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
	Fn3771(m, c, aj, b+16)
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
	Fn1759(m, b+1040, b+96, b+80)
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
	Fn1764(m, b+1040, b+64, b+48, b+32)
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
func Fn1839(m *base.Module) int32 {
	b := m.M
	var aS, a, h, aT, i, j, k, f, d, aU, aV, aW, c, g, l, n int32
	var o, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb int32
	var bc, bd, be, bf, bg, bh, bi, bj, bk, bl, p int32
	var q, r, s, t, u, e, bm, v, w, x, y, bn, bo, z, A, B int64
	var C, bp, bq, D, E, F, G, br, bs, H, I, J, K, bt, bu, L int64
	var N, O, P, bv, bw, Q, R, S, T, bx, by, U, V, W, X, bz int64
	var bA, Y, Z, aa, ab, bB, bC, ac, ad, ae, af, bD, bE, ag, ah, ai int64
	var aj, bF, bG, ak, al, am, an, bH, bI, ao, ap, aq, ar, bJ, bK, as int64
	var at, au, av, bL, bM, aw, ax, ay, az, bN, bO, aA, aB, aC, aD, bP int64
	var bQ, aE, aF, aG, aH, bR, bS, aI, aJ, aK, aL, bT, bU, aM, aN, bV int64
	var bW, bX, bY, aO, aP, bZ, b0, b1, b2, aQ, aR, b3, b4, b5, b6 int64
	_ = bh
	aS = m.G0
	a = aS - 1712
	m.G0 = a
	h = *(*int32)(unsafe.Add(b, _consts[71]))
	if h != 0 {
		p = h
		goto b
	}
	aT = *(*int32)(unsafe.Add(b, _consts[1]))
	i = int32(*(*uint8)(unsafe.Add(b, _consts[72])))
	j = 7
	k = int32(*(*uint16)(unsafe.Add(b, uint32(i<<1)+uint32(_consts[64]))))
	f = i * 12
	d = *(*int32)(unsafe.Add(b, uint32(f)+uint32(_consts[65])))
	aU = *(*int32)(unsafe.Add(b, uint32(f)+uint32(_consts[66])))
	if uint32(aU) <= uint32(d) {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(f)+uint32(_consts[65]))) = d + k
	aV = *(*int32)(unsafe.Add(b, _consts[67]))
	*(*uint8)(unsafe.Add(b, uint32(aV+int32(uint32(d)>>4)))) = uint8(j)
	c = d
d:
	g = aT + c
	*(*int32)(unsafe.Add(b, uint32(g)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(g))) = 281474978283520
	l = c + 16
	n = 2147483647
	if uint32(l) < uint32(n) {
		goto e
	}
	o = n
f:
	*(*int32)(unsafe.Add(b, uint32(g)+12)) = o
	*(*int32)(unsafe.Add(b, _consts[71])) = c
	*(*float64)(unsafe.Add(b, uint32(a)+1696)) = base.F64_convert_i32_u(c)
	q = 4678154794861330432
	*(*int64)(unsafe.Add(b, uint32(a)+1680)) = q
	r = 4680224625500618752
	*(*int64)(unsafe.Add(b, uint32(a)+1664)) = r
	s = 7
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = s
	t = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1688)) = t
	u = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1672)) = u
	e = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1648)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+1656)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = u
	bm = *(*int64)(unsafe.Add(b, uint32(a)+1696))
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = bm
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = e
	Fn1814(m, a+1632, a+1008, a+992, a+976, a+960, 3)
	b = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	v = 4678178984117141504
	*(*int64)(unsafe.Add(b, uint32(a)+1616)) = v
	w = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = w
	x = 4680227374279688192
	*(*int64)(unsafe.Add(b, uint32(a)+1600)) = x
	y = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1608)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = y
	bn = *(*int64)(unsafe.Add(b, uint32(a)+1696))
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = bn
	bo = *(*int64)(unsafe.Add(b, uint32(a)+1704))
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = bo
	Fn1811(m, a+1632, a+944, a+928, a+912, 10)
	b = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	z = 4678170188024119296
	*(*int64)(unsafe.Add(b, uint32(a)+1584)) = z
	A = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1592)) = A
	B = 4680224075744804864
	*(*int64)(unsafe.Add(b, uint32(a)+1568)) = B
	C = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = C
	bp = *(*int64)(unsafe.Add(b, uint32(a)+1696))
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = bp
	bq = *(*int64)(unsafe.Add(b, uint32(a)+1704))
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = bq
	Fn1811(m, a+1632, a+896, a+880, a+864, 10)
	b = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	D = 4677274086047481856
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = D
	E = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = E
	F = 4680221326965735424
	*(*int64)(unsafe.Add(b, uint32(a)+1536)) = F
	G = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = G
	br = *(*int64)(unsafe.Add(b, uint32(a)+1696))
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = br
	bs = *(*int64)(unsafe.Add(b, uint32(a)+1704))
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = bs
	Fn1811(m, a+1632, a+848, a+832, a+816, 10)
	b = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	H = 4676977217907982336
	*(*int64)(unsafe.Add(b, uint32(a)+1520)) = H
	I = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = I
	J = 4680218028430852096
	*(*int64)(unsafe.Add(b, uint32(a)+1504)) = J
	K = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = K
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = I
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = K
	bt = *(*int64)(unsafe.Add(b, uint32(a)+1696))
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = bt
	bu = *(*int64)(unsafe.Add(b, uint32(a)+1704))
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = bu
	Fn1811(m, a+1632, a+800, a+784, a+768, 10)
	b = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	L = 4678155894372958208
	*(*int64)(unsafe.Add(b, uint32(a)+1488)) = L
	N = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = N
	O = 4680219127942479872
	*(*int64)(unsafe.Add(b, uint32(a)+1472)) = O
	P = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = P
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = L
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = N
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = O
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = P
	bv = *(*int64)(unsafe.Add(b, uint32(a)+1696))
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = bv
	bw = *(*int64)(unsafe.Add(b, uint32(a)+1704))
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = bw
	Fn1811(m, a+1632, a+752, a+736, a+720, 10)
	b = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	Q = 4678158093396213760
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = Q
	R = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = R
	S = 4680218578186665984
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = S
	T = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = T
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = R
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = S
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = T
	bx = *(*int64)(unsafe.Add(b, uint32(a)+1696))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = bx
	by = *(*int64)(unsafe.Add(b, uint32(a)+1704))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = by
	Fn1811(m, a+1632, a+704, a+688, a+672, 10)
	b = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	U = 4678160292419469312
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = U
	V = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = V
	W = 4680220777209921536
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = W
	X = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = X
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = U
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = V
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = W
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = X
	bz = *(*int64)(unsafe.Add(b, uint32(a)+1696))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = bz
	bA = *(*int64)(unsafe.Add(b, uint32(a)+1704))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = bA
	Fn1811(m, a+1632, a+656, a+640, a+624, 10)
	b = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	Y = 4678181183140397056
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = Y
	Z = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = Z
	aa = 4680220227454107648
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = aa
	ab = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = ab
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = Y
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = Z
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = aa
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = ab
	bB = *(*int64)(unsafe.Add(b, uint32(a)+1696))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = bB
	bC = *(*int64)(unsafe.Add(b, uint32(a)+1704))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = bC
	Fn1811(m, a+1632, a+608, a+592, a+576, 10)
	b = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	ac = 4678277940163641344
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = ac
	ad = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = ad
	ae = 4680226824523874304
	*(*int64)(unsafe.Add(b, uint32(a)+1344)) = ae
	af = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = af
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = ac
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = ad
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = ae
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = af
	bD = *(*int64)(unsafe.Add(b, uint32(a)+1696))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = bD
	bE = *(*int64)(unsafe.Add(b, uint32(a)+1704))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = bE
	Fn1811(m, a+1632, a+560, a+544, a+528, 10)
	b = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	ag = 4678288935279919104
	*(*int64)(unsafe.Add(b, uint32(a)+1328)) = ag
	ah = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = ah
	ai = 4680221876721549312
	*(*int64)(unsafe.Add(b, uint32(a)+1312)) = ai
	aj = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = aj
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = ag
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = ah
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = ai
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = aj
	bF = *(*int64)(unsafe.Add(b, uint32(a)+1696))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = bF
	bG = *(*int64)(unsafe.Add(b, uint32(a)+1704))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = bG
	Fn1811(m, a+1632, a+512, a+496, a+480, 10)
	b = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	ak = 4678298830884569088
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = ak
	al = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = al
	am = 4680219677698293760
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = am
	an = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = an
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = ak
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = al
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = am
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = an
	bH = *(*int64)(unsafe.Add(b, uint32(a)+1696))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = bH
	bI = *(*int64)(unsafe.Add(b, uint32(a)+1704))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = bI
	Fn1811(m, a+1632, a+464, a+448, a+432, 10)
	b = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	ao = 4678309826000846848
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = ao
	ap = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = ap
	aq = 4680225175256432640
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = aq
	ar = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = ar
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = ao
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = ap
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = aq
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = ar
	bJ = *(*int64)(unsafe.Add(b, uint32(a)+1696))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = bJ
	bK = *(*int64)(unsafe.Add(b, uint32(a)+1704))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = bK
	Fn1811(m, a+1632, a+416, a+400, a+384, 10)
	b = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	as = 4678320821117124608
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = as
	at = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = at
	au = 4680222976233177088
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = au
	av = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = av
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = as
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = at
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = au
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = av
	bL = *(*int64)(unsafe.Add(b, uint32(a)+1696))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = bL
	bM = *(*int64)(unsafe.Add(b, uint32(a)+1704))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = bM
	Fn1811(m, a+1632, a+368, a+352, a+336, 10)
	b = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	aw = 4678331816233402368
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = aw
	ax = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = ax
	ay = 4680223525988990976
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = ay
	az = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = az
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = aw
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = ax
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = ay
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = az
	bN = *(*int64)(unsafe.Add(b, uint32(a)+1696))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = bN
	bO = *(*int64)(unsafe.Add(b, uint32(a)+1704))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = bO
	Fn1811(m, a+1632, a+320, a+304, a+288, 10)
	b = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	aA = 4678342811349680128
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = aA
	aB = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = aB
	aC = 4680222426477363200
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = aC
	aD = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = aD
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = aA
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = aB
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = aC
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = aD
	bP = *(*int64)(unsafe.Add(b, uint32(a)+1696))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = bP
	bQ = *(*int64)(unsafe.Add(b, uint32(a)+1704))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = bQ
	Fn1811(m, a+1632, a+272, a+256, a+240, 10)
	b = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	aE = 4658604378607845376
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = aE
	aF = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = aF
	aG = 4680226274768060416
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = aG
	aH = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = aH
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = aE
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = aF
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = aG
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = aH
	bR = *(*int64)(unsafe.Add(b, uint32(a)+1696))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = bR
	bS = *(*int64)(unsafe.Add(b, uint32(a)+1704))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = bS
	Fn1811(m, a+1632, a+224, a+208, a+192, 10)
	b = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	aI = 4677890912070664192
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = aI
	aJ = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = aJ
	aK = 4680225725012246528
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = aK
	aL = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = aL
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = aI
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = aJ
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = aK
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = aL
	bT = *(*int64)(unsafe.Add(b, uint32(a)+1696))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = bT
	bU = *(*int64)(unsafe.Add(b, uint32(a)+1704))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = bU
	Fn1811(m, a+1632, a+176, a+160, a+144, 10)
	b = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	aM = 4680217478675038208
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = aM
	aN = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = aN
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = aM
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = aN
	bV = *(*int64)(unsafe.Add(b, uint32(a)+1696))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = bV
	bW = *(*int64)(unsafe.Add(b, uint32(a)+1704))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = bW
	bX = *(*int64)(unsafe.Add(b, _consts[73]))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = bX
	bY = *(*int64)(unsafe.Add(b, _consts[74]))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = bY
	Fn1811(m, a+1632, a+128, a+112, a+96, 10)
	b = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = 4635329916471083008
	bg = *(*int32)(unsafe.Add(b, _consts[75]))
	if bg != 0 {
		goto g
	}
	bh = Fn1838(m)
	b = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
g:
	aO = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = aO
	aP = 4679808460349505536
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = aP
	bZ = *(*int64)(unsafe.Add(b, uint32(a)+1696))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = bZ
	b0 = *(*int64)(unsafe.Add(b, uint32(a)+1704))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = b0
	b1 = *(*int64)(unsafe.Add(b, uint32(a)+1056))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = b1
	b2 = *(*int64)(unsafe.Add(b, uint32(a)+1064))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = b2
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = aP
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = aO
	Fn1811(m, a+1632, a+80, a+64, a+48, 10)
	b = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	aQ = 4676833181884743680
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = aQ
	aR = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = aR
	*(*int64)(unsafe.Add(b, uint32(a))) = aQ
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = aR
	b3 = *(*int64)(unsafe.Add(b, uint32(a)+1696))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = b3
	b4 = *(*int64)(unsafe.Add(b, uint32(a)+1704))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = b4
	b5 = *(*int64)(unsafe.Add(b, _consts[76]))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = b5
	b6 = *(*int64)(unsafe.Add(b, _consts[77]))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = b6
	Fn1811(m, a+1632, a+32, a+16, a, 2)
	b = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	bl = *(*int32)(unsafe.Add(b, _consts[71]))
	p = bl
b:
	m.G0 = a + 1712
	return p
c:
	aW = Fn3696(m, k, j)
	b = m.M
	c = aW
	goto d
e:
	o = l
	goto f
a:
	return 0
}
func Fn2243(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn1427(m, b+1296)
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
	Fn2465(m, b+3376, b+1104)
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
	Fn2471(m, b+3376, b+992, b+976)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	e6 = *(*float64)(unsafe.Add(a, uint32(b)+3376))
	cy = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	a9 = 0
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	N = int32(*(*uint8)(unsafe.Add(a, _consts[63])))
	O = int32(*(*uint16)(unsafe.Add(a, uint32(N<<1)+uint32(_consts[64]))))
	z = N * 12
	u = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[65])))
	ba = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[66])))
	if uint32(ba) <= uint32(u) {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[65]))) = u + O
	bb = *(*int32)(unsafe.Add(a, _consts[67]))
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
	Fn1511(m, b+3376, R)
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
	S = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[78])))
	if S != 0 {
		goto O
	}
	bf = Fn3774(m, 371072)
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
	Fn2020(m, b+3376, b+960, 1699064, b+944)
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
	Fn1523(m, b+3376, b+928)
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
	Fn2465(m, b+3376, b+560)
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
	Fn1559(m, b+3376, b+16, 371064, b, 1699424, 1)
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
	Fn2471(m, b+1280, b+1056, b+1040)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	cq = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = cr
	Fn2281(m, b+1216, b+1024)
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
	a3 = Fn3800(m, b+1088, b+1072)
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
	a7 = Fn3680(m, b+1008)
	a = m.M
	if a7 != 0 {
		goto s
	}
	goto d
M:
	bd = Fn3696(m, O, 72)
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
	Fn2471(m, b+3376, b+688, b+672)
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
	Fn2282(m, b+1184, b+656)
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
	bt = Fn3800(m, b+720, b+704)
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
	Fn2465(m, b+3376, b+736)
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
	Fn2471(m, b+3376, b+864, b+848)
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
	Fn2242(m, b+3376, b+832)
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
	bk = Fn3800(m, b+896, b+880)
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
	Fn2465(m, b+3376, b+912)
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
	Fn2471(m, b+1232, b+800, b+784)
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
	Fn1559(m, b+3376, b+768, 370912, b+752, 1699136, 1)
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
	bo = Fn3680(m, b+816)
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
	Fn2471(m, b+3376, b+624, b+608)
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
	Fn1559(m, b+3376, b+592, 370832, b+576, 1699208, 1)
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
	bx = Fn3680(m, b+640)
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
	Fn1427(m, b+3376)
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
	Fn2268(m, b+3360, b+240, b+224)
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
	Fn2157(m, b+3376, b+256, j)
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
	Fn2283(m, b+1152, b+400)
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
	Fn2157(m, b+1248, b+416, i)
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
	Fn1679(m, b+3376, b+480, b+464)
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
	bD = Fn3800(m, b+544, b+528)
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
	Fn2471(m, b+3376, b+512, b+496)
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
	Fn2471(m, b+3376, b+448, b+432)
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
	Fn3806(m, b+3376, b+368, 371048, 1699280)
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
	bO = Fn3680(m, b+384)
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
	Fn1679(m, b+3376, b+320, b+304)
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
	Fn2471(m, b+3376, b+288, b+272)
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
	Fn2471(m, b+3376, b+352, b+336)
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
	Fn3806(m, b+3376, b+208, 371048, 1699352)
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
	Fn1427(m, b+3376)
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
	Fn2466(m, b+3344, b+64, b+48, b+32)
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
	Fn2471(m, b+3376, b+160, b+144)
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
	Fn1679(m, b+3376, b+192, b+176)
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
	Fn2471(m, b+3376, b+128, b+112)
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
	Fn2157(m, b+3376, b+96, k)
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
	Fn2465(m, b+3360, b+80)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	goto J
	goto J
}
func Fn2335(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var aE, a, aF, aG, aH, aI, aJ, aK, aL, i, j, aM, aN, aO, aP, aQ int32
	var y, f, z, k, aR, aS, aT, A, aU, aV, aW, aX, B, C, l, aY int32
	var aZ, a0, D, a1, a2, a3, a4, a5, a6, n, a7, a8, a9, ba, bb, bc int32
	var o, bd, be, bf, bg, p, bh, bi, q, bj, bk, bl, bm, bn, bo, bp int32
	var bq, r, br, bs, bt, e, bu, bv, bw, bx, by, bz, bA, bB, bC, bD int32
	var bE, bF, bG, bH, bI, bJ int32
	var c, bK, bL, bM, bN, bO, bP, E, bQ, bR, bS, bT, bU, F, bV, bW int64
	var bX, bY, bZ, g, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb int64
	var cc, cd, ce, cf, G, H, cg, I, ch, ci, cj, h, J, K, ck, cl int64
	var cm, cn, L, N, co, cp, cq, cr, O, P, cs, Q, ct, cu, cv, R int64
	var S, cw, cx, cy, cz, T, cA, U, V, cB, cC, cD, cE, cF, cG, W int64
	var X, cH, cI, s, cJ, Y, cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT int64
	var cU, cV, cW, cX, Z, aa, cY, cZ, ab, c0, ac, ad, c1, c2, c3, c4 int64
	var c5, c6, ae, af, c7, c8, t, c9, ag, da, db, dc, dd, de, df, dg int64
	var dh, di, dj, dk, dl, dm, dn, ah, do, ai, aj, dp, dq, dr, ds, dt int64
	var du, ak, al, dv, dw, am, dx, an, ao, dy, dz, dA, dB, dC, dD, ap int64
	var dE, dF, aq, dG, dH, dI, dJ, ar, dK, dL, dM, dN, dO, u, as, dP int64
	var dQ, dR, dS, dT, dU, dV, dW, dX, at, dY, dZ, v, d0, d1, d2, d3 int64
	var au, d4, av, aw, d5, d6, d7, d8, d9, ea, ax, ay, eb, ec, w, ed int64
	var az, ee, ef, eg, eh, ei, ej, ek, el, em, en, eo, ep, eq, er, aA int64
	var es, d, et, eu, ev, ew, ex, ey, ez, eA, eB, eC, eD, eE, eF, eG float64
	var eH, eI, eJ, aB, x, aC, eK, eL, eM, aD float64
	_ = aM
	aE = m.G0
	a = aE - 3616
	m.G0 = a
	if 33030144 <= uint32(a+1552) {
		goto r
	}
	aF = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(aF-(a+1552)) < 131073 {
		goto r
	}
	Fn1427(m, a+1552)
	b = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
r:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1488)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1472)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1344)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1328)) = c
	bK = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = bK
	bL = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = bL
	Fn2244(m, a+3600, a+1088)
	b = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	bM = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = bM
	bN = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = bN
	Fn2285(m, a+1536, a+1072)
	b = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	bO = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = bO
	bP = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = bP
	Fn3806(m, a+3600, a+1056, 371368, 1707344)
	b = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	es = *(*float64)(unsafe.Add(b, uint32(a)+3600))
	*(*float64)(unsafe.Add(b, uint32(a)+1520)) = es
	E = *(*int64)(unsafe.Add(b, uint32(a)+3608))
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = E
	bQ = *(*int64)(unsafe.Add(b, uint32(a)+1520))
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = bQ
	Fn2245(m, a+1504, a+1040)
	b = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	bR = *(*int64)(unsafe.Add(b, uint32(a)+1504))
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = bR
	bS = *(*int64)(unsafe.Add(b, uint32(a)+1512))
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = bS
	Fn2326(m, a+3600, a+1024)
	b = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(b, _consts[1]))
	j = *(*int32)(unsafe.Add(b, uint32(a)+1512))
	aM = base.B2i32(j != 72)
	d = float64(0)
b:
	if j != 72 {
		goto C
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = 1
	et = *(*float64)(unsafe.Add(b, uint32(a)+1504))
	aN = *(*int32)(unsafe.Add(b, uint32(i+base.I32_trunc_sat_f64_u(et))))
	*(*float64)(unsafe.Add(b, uint32(a)+1488)) = base.F64_convert_i32_u(aN)
D:
	*(*float64)(unsafe.Add(b, uint32(a)+3600)) = d
	F = 1
	*(*int64)(unsafe.Add(b, uint32(a)+3608)) = F
	bV = *(*int64)(unsafe.Add(b, uint32(a)+1496))
	if bV != F {
		goto E
	}
	eu = *(*float64)(unsafe.Add(b, uint32(a)+1488))
	if base.F64_lt(d, eu) != 0 {
		goto s
	}
F:
	dY = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = dY
	dZ = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = dZ
	Fn3806(m, a+3600, a+960, 371376, 1708568)
	b = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	x = *(*float64)(unsafe.Add(b, uint32(a)+3600))
	v = *(*int64)(unsafe.Add(b, uint32(a)+3608))
	*(*int64)(unsafe.Add(b, uint32(a)+3608)) = v
	*(*float64)(unsafe.Add(b, uint32(a)+3600)) = x
	if 1 < uint64(v+-1) {
		goto G
	}
	aC = float64(0)
	if base.F64_gt(x, aC)|base.F64_lt(x, aC) == 1 {
		goto t
	}
c:
	aD = *(*float64)(unsafe.Add(b, uint32(a)+1536))
	aA = *(*int64)(unsafe.Add(b, uint32(a)+1544))
	if aA&-129 != 67 {
		goto u
	}
	e = base.I32_trunc_sat_f64_u(aD)
	bu = *(*int32)(unsafe.Add(b, _consts[9]))
	if bu != e {
		goto H
	}
	bv = 0
	*(*int32)(unsafe.Add(b, _consts[10])) = bv
H:
	bw = *(*int32)(unsafe.Add(b, _consts[11]))
	if bw != e {
		goto I
	}
	bx = 0
	*(*int32)(unsafe.Add(b, _consts[12])) = bx
I:
	by = *(*int32)(unsafe.Add(b, _consts[13]))
	if by != e {
		goto J
	}
	bz = 0
	*(*int32)(unsafe.Add(b, _consts[14])) = bz
J:
	bA = *(*int32)(unsafe.Add(b, _consts[15]))
	if bA != e {
		goto K
	}
	bB = 0
	*(*int32)(unsafe.Add(b, _consts[16])) = bB
K:
	bC = *(*int32)(unsafe.Add(b, _consts[17]))
	if bC != e {
		goto L
	}
	bD = 0
	*(*int32)(unsafe.Add(b, _consts[18])) = bD
L:
	bE = *(*int32)(unsafe.Add(b, _consts[19]))
	if bE != e {
		goto M
	}
	bF = 0
	*(*int32)(unsafe.Add(b, _consts[20])) = bF
M:
	bG = *(*int32)(unsafe.Add(b, _consts[21]))
	if bG != e {
		goto N
	}
	bH = 0
	*(*int32)(unsafe.Add(b, _consts[22])) = bH
N:
	bI = *(*int32)(unsafe.Add(b, _consts[23]))
	if bI != e {
		goto u
	}
	bJ = 0
	*(*int32)(unsafe.Add(b, _consts[24])) = bJ
u:
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = aA
	*(*float64)(unsafe.Add(b, uint32(l0))) = aD
	m.G0 = a + 3616
	return
a:
	return
C:
	bT = *(*int64)(unsafe.Add(b, uint32(a)+1512))
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = bT
	bU = *(*int64)(unsafe.Add(b, uint32(a)+1504))
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = bU
	Fn2465(m, a+1488, a+1008)
	b = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto D
s:
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+1456)) = d
	if j != 72 {
		goto O
	}
	if base.F64_gt(d, float64(-1)) == 0 {
		goto v
	}
	if base.F64_lt(d, float64(4.294967296e+09)) == 0 {
		goto v
	}
	f = base.I32_trunc_sat_f64_u(d)
P:
	if 2147483646 < uint32(f) {
		goto w
	}
	if base.F64_ne(d, base.F64_convert_i32_u(f)) != 0 {
		goto w
	}
	ev = *(*float64)(unsafe.Add(b, uint32(a)+1504))
	z = base.I32_trunc_sat_f64_u(ev)
	k = i + z
	aR = *(*int32)(unsafe.Add(b, uint32(k)))
	if uint32(aR) <= uint32(f) {
		goto d
	}
	aS = *(*int32)(unsafe.Add(b, uint32(k)+8))
	if uint32(aS) <= uint32(f) {
		goto d
	}
	aT = *(*int32)(unsafe.Add(b, uint32(k)+4))
	g = *(*int64)(unsafe.Add(b, uint32(i+aT+f<<3)))
	if g == 0 {
		goto d
	}
	if 18444492273895866367 < uint64(g) {
		goto Q
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3608)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+3600)) = g
e:
	H = *(*int64)(unsafe.Add(b, uint32(a)+3608))
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = H
	cg = *(*int64)(unsafe.Add(b, uint32(a)+3600))
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = cg
	if base.I32_wrap_i64(H) != 0 {
		goto R
	}
	*(*float64)(unsafe.Add(b, uint32(a)+1312)) = base.F64_convert_i32_u(z)
	I = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = I
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = I
	ch = *(*int64)(unsafe.Add(b, uint32(a)+1312))
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = ch
	Fn2157(m, a+1424, a+688, f)
	b = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
R:
	ci = *(*int64)(unsafe.Add(b, uint32(a)+1432))
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = ci
	cj = *(*int64)(unsafe.Add(b, uint32(a)+1424))
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = cj
f:
	B = *(*int32)(unsafe.Add(b, uint32(a)+1448))
	if B != 72 {
		goto S
	}
	ew = *(*float64)(unsafe.Add(b, uint32(a)+1440))
	C = base.I32_trunc_sat_f64_u(ew)
	l = i + C
	aY = *(*int32)(unsafe.Add(b, uint32(l)))
	if uint32(aY) < 2 {
		goto g
	}
	aZ = *(*int32)(unsafe.Add(b, uint32(l)+8))
	if uint32(aZ) <= 1 {
		goto g
	}
	a0 = *(*int32)(unsafe.Add(b, uint32(l)+4))
	h = *(*int64)(unsafe.Add(b, uint32(i+a0)+8))
	if h == 0 {
		goto g
	}
	if 18444492273895866367 < uint64(h) {
		goto T
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3608)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+3600)) = h
h:
	P = *(*int64)(unsafe.Add(b, uint32(a)+3608))
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = P
	cs = *(*int64)(unsafe.Add(b, uint32(a)+3600))
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = cs
	if base.I32_wrap_i64(P) != 0 {
		goto U
	}
	*(*float64)(unsafe.Add(b, uint32(a)+1296)) = base.F64_convert_i32_u(C)
	Q = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = Q
	ct = *(*int64)(unsafe.Add(b, uint32(a)+1296))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = ct
	Fn2157(m, a+1408, a+608, 1)
	b = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
U:
	cu = *(*int64)(unsafe.Add(b, uint32(a)+1416))
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = cu
	cv = *(*int64)(unsafe.Add(b, uint32(a)+1408))
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = cv
x:
	R = *(*int64)(unsafe.Add(b, uint32(a)+1432))
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = R
	S = *(*int64)(unsafe.Add(b, uint32(a)+1424))
	*(*int64)(unsafe.Add(b, uint32(a)+1472)) = S
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = S
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = R
	Fn3806(m, a+1456, a+592, 371144, 1707488)
	b = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	cw = *(*int64)(unsafe.Add(b, uint32(a)+1464))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = cw
	cx = *(*int64)(unsafe.Add(b, uint32(a)+1456))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = cx
	a5 = Fn3786(m, a+576, 371136, 1)
	b = m.M
	if a5 == 0 {
		goto V
	}
	cy = *(*int64)(unsafe.Add(b, uint32(a)+1424))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = cy
	cz = *(*int64)(unsafe.Add(b, uint32(a)+1432))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = cz
	Fn2246(m, a+3600, a+560)
	b = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(b, uint32(a)+3608))
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = T
	cA = *(*int64)(unsafe.Add(b, uint32(a)+3600))
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = cA
	n = base.I32_wrap_i64(T)
	if n < 6 {
		goto i
	}
	ex = *(*float64)(unsafe.Add(b, uint32(a)+1440))
	if base.B2i32(n == 7)&base.B2i32(base.I32_trunc_sat_f64_u(ex) == 0) != 0 {
		goto i
	}
	if n|128 == 195 {
		goto i
	}
	U = 4663679724281659392
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = U
	V = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = V
	cB = *(*int64)(unsafe.Add(b, uint32(a)+1440))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = cB
	cC = *(*int64)(unsafe.Add(b, uint32(a)+1448))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = cC
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = U
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = V
	Fn1765(m, a+3600, a+544, a+528)
	b = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	cD = *(*int64)(unsafe.Add(b, uint32(a)+3608))
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = cD
	cE = *(*int64)(unsafe.Add(b, uint32(a)+3600))
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = cE
W:
	W = 4690118031127347200
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = W
	X = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = X
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = W
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = X
	cH = *(*int64)(unsafe.Add(b, uint32(a)+1424))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = cH
	cI = *(*int64)(unsafe.Add(b, uint32(a)+1432))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = cI
	Fn1710(m, a+3600, a+512, a+496)
	b = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(b, uint32(a)+3608))
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = s
	cJ = *(*int64)(unsafe.Add(b, uint32(a)+3600))
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = cJ
	Y = *(*int64)(unsafe.Add(b, uint32(a)+1544))
	if Y&4294967167 != 67 {
		goto X
	}
	if s&4294967167 != 67 {
		goto j
	}
	cK = *(*int64)(unsafe.Add(b, uint32(a)+1544))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = cK
	cL = *(*int64)(unsafe.Add(b, uint32(a)+1536))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = cL
	cM = *(*int64)(unsafe.Add(b, uint32(a)+1408))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = cM
	cN = *(*int64)(unsafe.Add(b, uint32(a)+1416))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = cN
	Fn3780(m, a+1392, a+448, a+432)
	b = m.M
y:
	cU = *(*int64)(unsafe.Add(b, uint32(a)+1400))
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = cU
	cV = *(*int64)(unsafe.Add(b, uint32(a)+1392))
	*(*int64)(unsafe.Add(b, uint32(a)+1536)) = cV
	d = base.F64_add(d, float64(1))
	goto b
E:
	bW = *(*int64)(unsafe.Add(b, uint32(a)+3608))
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = bW
	bX = *(*int64)(unsafe.Add(b, uint32(a)+3600))
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = bX
	bY = *(*int64)(unsafe.Add(b, uint32(a)+1488))
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = bY
	bZ = *(*int64)(unsafe.Add(b, uint32(a)+1496))
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = bZ
	aP = Fn3800(m, a+992, a+976)
	b = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	if aP != -1 {
		goto F
	}
	goto s
d:
	G = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3608)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+3600)) = G
	goto e
O:
	if j&-129 != 67 {
		goto Y
	}
	b4 = *(*int64)(unsafe.Add(b, uint32(a)+1504))
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = b4
	b5 = *(*int64)(unsafe.Add(b, uint32(a)+1512))
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = b5
	b6 = *(*int64)(unsafe.Add(b, uint32(a)+1456))
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = b6
	b7 = *(*int64)(unsafe.Add(b, uint32(a)+1464))
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = b7
	Fn1679(m, a+3600, a+752, a+736)
	b = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	b8 = *(*int64)(unsafe.Add(b, uint32(a)+3608))
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = b8
	b9 = *(*int64)(unsafe.Add(b, uint32(a)+3600))
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = b9
	goto f
v:
	if base.F64_gt(d, float64(0)) != 0 {
		goto Z
	}
	y = 0
aa:
	f = y
	goto P
Z:
	y = -1
	goto aa
w:
	b0 = *(*int64)(unsafe.Add(b, uint32(a)+1512))
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = b0
	b1 = *(*int64)(unsafe.Add(b, uint32(a)+1504))
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = b1
	b2 = *(*int64)(unsafe.Add(b, uint32(a)+1456))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = b2
	b3 = *(*int64)(unsafe.Add(b, uint32(a)+1464))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = b3
	Fn2471(m, a+1440, a+720, a+704)
	b = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	goto f
Q:
	if g&4398046511104 != 0 {
		A = a + 3600
		*(*int64)(unsafe.Add(b, uint32(A)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(A))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(g)), float64(2.251799813685248e+15))
		goto e
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3608)) = int64(uint64(g)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+3600)) = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto e
Y:
	ca = *(*int64)(unsafe.Add(b, uint32(a)+1504))
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = ca
	cb = *(*int64)(unsafe.Add(b, uint32(a)+1512))
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = cb
	cc = *(*int64)(unsafe.Add(b, uint32(a)+1456))
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = cc
	cd = *(*int64)(unsafe.Add(b, uint32(a)+1464))
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = cd
	Fn2471(m, a+3600, a+784, a+768)
	b = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	ce = *(*int64)(unsafe.Add(b, uint32(a)+3608))
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = ce
	cf = *(*int64)(unsafe.Add(b, uint32(a)+3600))
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = cf
	goto f
g:
	O = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3608)) = O
	*(*int64)(unsafe.Add(b, uint32(a)+3600)) = O
	goto h
S:
	if B&-129 != 67 {
		goto ab
	}
	J = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = J
	K = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = K
	ck = *(*int64)(unsafe.Add(b, uint32(a)+1440))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = ck
	cl = *(*int64)(unsafe.Add(b, uint32(a)+1448))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = cl
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = K
	Fn1679(m, a+3600, a+640, a+624)
	b = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	cm = *(*int64)(unsafe.Add(b, uint32(a)+3608))
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = cm
	cn = *(*int64)(unsafe.Add(b, uint32(a)+3600))
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = cn
	goto x
T:
	if h&4398046511104 != 0 {
		D = a + 3600
		*(*int64)(unsafe.Add(b, uint32(D)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(D))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
		goto h
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3608)) = int64(uint64(h)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+3600)) = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto h
ab:
	L = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = L
	N = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = N
	co = *(*int64)(unsafe.Add(b, uint32(a)+1440))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = co
	cp = *(*int64)(unsafe.Add(b, uint32(a)+1448))
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = cp
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = L
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = N
	Fn2471(m, a+3600, a+672, a+656)
	b = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	cq = *(*int64)(unsafe.Add(b, uint32(a)+3608))
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = cq
	cr = *(*int64)(unsafe.Add(b, uint32(a)+3600))
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = cr
	goto x
V:
	cW = *(*int64)(unsafe.Add(b, uint32(a)+1424))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = cW
	cX = *(*int64)(unsafe.Add(b, uint32(a)+1432))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = cX
	Fn3806(m, a+3600, a+416, 371144, 1707920)
	b = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	Z = *(*int64)(unsafe.Add(b, uint32(a)+3608))
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = Z
	aa = *(*int64)(unsafe.Add(b, uint32(a)+3600))
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = aa
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = aa
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = Z
	bb = Fn3786(m, a+400, 371248, 1)
	b = m.M
	if bb == 0 {
		goto ac
	}
	cY = *(*int64)(unsafe.Add(b, uint32(a)+1424))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = cY
	cZ = *(*int64)(unsafe.Add(b, uint32(a)+1432))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = cZ
	Fn2247(m, a+3600, a+384)
	b = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(b, uint32(a)+3608))
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = ab
	c0 = *(*int64)(unsafe.Add(b, uint32(a)+3600))
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = c0
	o = base.I32_wrap_i64(ab)
	if o < 6 {
		goto k
	}
	eA = *(*float64)(unsafe.Add(b, uint32(a)+1424))
	if base.B2i32(o == 7)&base.B2i32(base.I32_trunc_sat_f64_u(eA) == 0) != 0 {
		goto k
	}
	if o|128 == 195 {
		goto k
	}
	ac = 4663679724281659392
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = ac
	ad = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = ad
	c1 = *(*int64)(unsafe.Add(b, uint32(a)+1424))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = c1
	c2 = *(*int64)(unsafe.Add(b, uint32(a)+1432))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = c2
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = ac
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = ad
	Fn1765(m, a+3600, a+368, a+352)
	b = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	c3 = *(*int64)(unsafe.Add(b, uint32(a)+3608))
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = c3
	c4 = *(*int64)(unsafe.Add(b, uint32(a)+3600))
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = c4
ad:
	ae = 4690118031127347200
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = ae
	af = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = af
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = ae
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = af
	c7 = *(*int64)(unsafe.Add(b, uint32(a)+1408))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = c7
	c8 = *(*int64)(unsafe.Add(b, uint32(a)+1416))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = c8
	Fn1710(m, a+3600, a+336, a+320)
	b = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(b, uint32(a)+3608))
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = t
	c9 = *(*int64)(unsafe.Add(b, uint32(a)+3600))
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = c9
	ag = *(*int64)(unsafe.Add(b, uint32(a)+1544))
	if ag&4294967167 != 67 {
		goto ae
	}
	if t&4294967167 != 67 {
		goto l
	}
	da = *(*int64)(unsafe.Add(b, uint32(a)+1544))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = da
	db = *(*int64)(unsafe.Add(b, uint32(a)+1536))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = db
	dc = *(*int64)(unsafe.Add(b, uint32(a)+1392))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = dc
	dd = *(*int64)(unsafe.Add(b, uint32(a)+1400))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = dd
	Fn3780(m, a+1376, a+272, a+256)
	b = m.M
z:
	dk = *(*int64)(unsafe.Add(b, uint32(a)+1384))
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = dk
	dl = *(*int64)(unsafe.Add(b, uint32(a)+1376))
	*(*int64)(unsafe.Add(b, uint32(a)+1536)) = dl
	d = base.F64_add(d, float64(1))
	goto b
i:
	cF = *(*int64)(unsafe.Add(b, uint32(a)+1448))
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = cF
	cG = *(*int64)(unsafe.Add(b, uint32(a)+1440))
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = cG
	goto W
j:
	cO = *(*int64)(unsafe.Add(b, uint32(a)+1536))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = cO
	cP = *(*int64)(unsafe.Add(b, uint32(a)+1544))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = cP
	cQ = *(*int64)(unsafe.Add(b, uint32(a)+1408))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = cQ
	cR = *(*int64)(unsafe.Add(b, uint32(a)+1416))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = cR
	Fn1593(m, a+3600, a+480, a+464)
	b = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	cS = *(*int64)(unsafe.Add(b, uint32(a)+3608))
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = cS
	cT = *(*int64)(unsafe.Add(b, uint32(a)+3600))
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = cT
	goto y
X:
	if Y != 1 {
		goto j
	}
	if s != 1 {
		goto j
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = 1
	ey = *(*float64)(unsafe.Add(b, uint32(a)+1536))
	ez = *(*float64)(unsafe.Add(b, uint32(a)+1408))
	*(*float64)(unsafe.Add(b, uint32(a)+1392)) = base.F64_add(ey, ez)
	goto y
ac:
	dm = *(*int64)(unsafe.Add(b, uint32(a)+1424))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = dm
	dn = *(*int64)(unsafe.Add(b, uint32(a)+1432))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = dn
	Fn3806(m, a+3600, a+240, 371144, 1708424)
	b = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	ah = *(*int64)(unsafe.Add(b, uint32(a)+3608))
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = ah
	do = *(*int64)(unsafe.Add(b, uint32(a)+3600))
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = do
	p = base.I32_wrap_i64(ah)
	if p < 6 {
		goto m
	}
	eD = *(*float64)(unsafe.Add(b, uint32(a)+1424))
	if base.B2i32(p == 7)&base.B2i32(base.I32_trunc_sat_f64_u(eD) == 0) != 0 {
		goto m
	}
	if p|128 == 195 {
		goto m
	}
	ai = 4663679724281659392
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = ai
	aj = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = aj
	dp = *(*int64)(unsafe.Add(b, uint32(a)+1424))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = dp
	dq = *(*int64)(unsafe.Add(b, uint32(a)+1432))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = dq
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = ai
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = aj
	Fn1765(m, a+3600, a+224, a+208)
	b = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	dr = *(*int64)(unsafe.Add(b, uint32(a)+3608))
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = dr
	ds = *(*int64)(unsafe.Add(b, uint32(a)+3600))
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = ds
af:
	ak = 4690118031127347200
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = ak
	al = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = al
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = ak
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = al
	dv = *(*int64)(unsafe.Add(b, uint32(a)+1408))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = dv
	dw = *(*int64)(unsafe.Add(b, uint32(a)+1416))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = dw
	Fn1710(m, a+3600, a+192, a+176)
	b = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	am = *(*int64)(unsafe.Add(b, uint32(a)+3608))
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = am
	dx = *(*int64)(unsafe.Add(b, uint32(a)+3600))
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = dx
	q = base.I32_wrap_i64(am)
	if q < 6 {
		goto n
	}
	eE = *(*float64)(unsafe.Add(b, uint32(a)+1392))
	if base.B2i32(q == 7)&base.B2i32(base.I32_trunc_sat_f64_u(eE) == 0) != 0 {
		goto n
	}
	if q|128 == 195 {
		goto n
	}
	an = 4663679724281659392
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = an
	ao = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = ao
	dy = *(*int64)(unsafe.Add(b, uint32(a)+1392))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = dy
	dz = *(*int64)(unsafe.Add(b, uint32(a)+1400))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = dz
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = an
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = ao
	Fn1765(m, a+3600, a+160, a+144)
	b = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	dA = *(*int64)(unsafe.Add(b, uint32(a)+3608))
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = dA
	dB = *(*int64)(unsafe.Add(b, uint32(a)+3600))
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = dB
ag:
	ap = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = ap
	dE = *(*int64)(unsafe.Add(b, uint32(a)+1376))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = dE
	dF = *(*int64)(unsafe.Add(b, uint32(a)+1384))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = dF
	aq = 4690118031127347200
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = aq
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = aq
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = ap
	Fn1710(m, a+1360, a+128, a+112)
	b = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	dG = *(*int64)(unsafe.Add(b, uint32(a)+1480))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = dG
	dH = *(*int64)(unsafe.Add(b, uint32(a)+1472))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = dH
	Fn3806(m, a+1344, a+96, 3152, 1708496)
	b = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	dI = *(*int64)(unsafe.Add(b, uint32(a)+1368))
	if dI != 1 {
		goto A
	}
	dJ = *(*int64)(unsafe.Add(b, uint32(a)+1352))
	if dJ != 1 {
		goto A
	}
	ar = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = ar
	eF = *(*float64)(unsafe.Add(b, uint32(a)+1360))
	eG = *(*float64)(unsafe.Add(b, uint32(a)+1344))
	*(*float64)(unsafe.Add(b, uint32(a)+1328)) = base.F64_add(eF, eG)
	u = ar
ah:
	as = *(*int64)(unsafe.Add(b, uint32(a)+1544))
	if as&4294967167 != 67 {
		goto ai
	}
	if u&4294967167 != 67 {
		goto o
	}
	dP = *(*int64)(unsafe.Add(b, uint32(a)+1536))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = dP
	dQ = *(*int64)(unsafe.Add(b, uint32(a)+1544))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = dQ
	dR = *(*int64)(unsafe.Add(b, uint32(a)+1328))
	*(*int64)(unsafe.Add(b, uint32(a))) = dR
	dS = *(*int64)(unsafe.Add(b, uint32(a)+1336))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = dS
	Fn3780(m, a+3600, a+16, a)
	b = m.M
aj:
	dX = *(*int64)(unsafe.Add(b, uint32(a)+3608))
	eJ = *(*float64)(unsafe.Add(b, uint32(a)+3600))
	at = dX
	aB = eJ
ak:
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = at
	*(*float64)(unsafe.Add(b, uint32(a)+1536)) = aB
	d = base.F64_add(d, float64(1))
	goto b
k:
	c5 = *(*int64)(unsafe.Add(b, uint32(a)+1432))
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = c5
	c6 = *(*int64)(unsafe.Add(b, uint32(a)+1424))
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = c6
	goto ad
l:
	de = *(*int64)(unsafe.Add(b, uint32(a)+1536))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = de
	df = *(*int64)(unsafe.Add(b, uint32(a)+1544))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = df
	dg = *(*int64)(unsafe.Add(b, uint32(a)+1392))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = dg
	dh = *(*int64)(unsafe.Add(b, uint32(a)+1400))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = dh
	Fn1593(m, a+3600, a+304, a+288)
	b = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	di = *(*int64)(unsafe.Add(b, uint32(a)+3608))
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = di
	dj = *(*int64)(unsafe.Add(b, uint32(a)+3600))
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = dj
	goto z
ae:
	if ag != 1 {
		goto l
	}
	if t != 1 {
		goto l
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = 1
	eB = *(*float64)(unsafe.Add(b, uint32(a)+1536))
	eC = *(*float64)(unsafe.Add(b, uint32(a)+1392))
	*(*float64)(unsafe.Add(b, uint32(a)+1376)) = base.F64_add(eB, eC)
	goto z
m:
	dt = *(*int64)(unsafe.Add(b, uint32(a)+1432))
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = dt
	du = *(*int64)(unsafe.Add(b, uint32(a)+1424))
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = du
	goto af
n:
	dC = *(*int64)(unsafe.Add(b, uint32(a)+1400))
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = dC
	dD = *(*int64)(unsafe.Add(b, uint32(a)+1392))
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = dD
	goto ag
A:
	dK = *(*int64)(unsafe.Add(b, uint32(a)+1368))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = dK
	dL = *(*int64)(unsafe.Add(b, uint32(a)+1360))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = dL
	dM = *(*int64)(unsafe.Add(b, uint32(a)+1344))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = dM
	dN = *(*int64)(unsafe.Add(b, uint32(a)+1352))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = dN
	Fn1974(m, a+1328, a+80, a+64)
	b = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	dO = *(*int64)(unsafe.Add(b, uint32(a)+1336))
	u = dO
	goto ah
o:
	dT = *(*int64)(unsafe.Add(b, uint32(a)+1536))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = dT
	dU = *(*int64)(unsafe.Add(b, uint32(a)+1544))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = dU
	dV = *(*int64)(unsafe.Add(b, uint32(a)+1328))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = dV
	dW = *(*int64)(unsafe.Add(b, uint32(a)+1336))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = dW
	Fn1593(m, a+3600, a+48, a+32)
	b = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	goto aj
ai:
	if as != 1 {
		goto o
	}
	if u != 1 {
		goto o
	}
	eH = *(*float64)(unsafe.Add(b, uint32(a)+1536))
	eI = *(*float64)(unsafe.Add(b, uint32(a)+1328))
	at = 1
	aB = base.F64_add(eH, eI)
	goto ak
t:
	d2 = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = d2
	d3 = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = d3
	Fn3806(m, a+3600, a+928, 371376, 1708640)
	b = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	au = *(*int64)(unsafe.Add(b, uint32(a)+3608))
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = au
	d4 = *(*int64)(unsafe.Add(b, uint32(a)+3600))
	*(*int64)(unsafe.Add(b, uint32(a)+1488)) = d4
	r = base.I32_wrap_i64(au)
	if r < 6 {
		goto p
	}
	eK = *(*float64)(unsafe.Add(b, uint32(a)+1488))
	if base.B2i32(r == 7)&base.B2i32(base.I32_trunc_sat_f64_u(eK) == 0) != 0 {
		goto p
	}
	if r|128 == 195 {
		goto p
	}
	av = 4663679724281659392
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = av
	aw = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = aw
	d5 = *(*int64)(unsafe.Add(b, uint32(a)+1488))
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = d5
	d6 = *(*int64)(unsafe.Add(b, uint32(a)+1496))
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = d6
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = av
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = aw
	Fn1765(m, a+3600, a+912, a+896)
	b = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	d7 = *(*int64)(unsafe.Add(b, uint32(a)+3608))
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = d7
	d8 = *(*int64)(unsafe.Add(b, uint32(a)+3600))
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = d8
al:
	ax = 4690126689781415936
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = ax
	ay = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = ay
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = ax
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = ay
	eb = *(*int64)(unsafe.Add(b, uint32(a)+1456))
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = eb
	ec = *(*int64)(unsafe.Add(b, uint32(a)+1464))
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = ec
	Fn1710(m, a+3600, a+880, a+864)
	b = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(b, uint32(a)+3608))
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = w
	ed = *(*int64)(unsafe.Add(b, uint32(a)+3600))
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = ed
	az = *(*int64)(unsafe.Add(b, uint32(a)+1544))
	if az&4294967167 != 67 {
		goto am
	}
	if w&4294967167 != 67 {
		goto q
	}
	ee = *(*int64)(unsafe.Add(b, uint32(a)+1536))
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = ee
	ef = *(*int64)(unsafe.Add(b, uint32(a)+1544))
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = ef
	eg = *(*int64)(unsafe.Add(b, uint32(a)+1440))
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = eg
	eh = *(*int64)(unsafe.Add(b, uint32(a)+1448))
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = eh
	Fn3780(m, a+3600, a+816, a+800)
	b = m.M
	ei = *(*int64)(unsafe.Add(b, uint32(a)+3608))
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = ei
	ej = *(*int64)(unsafe.Add(b, uint32(a)+3600))
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = ej
B:
	eq = *(*int64)(unsafe.Add(b, uint32(a)+1432))
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = eq
	er = *(*int64)(unsafe.Add(b, uint32(a)+1424))
	*(*int64)(unsafe.Add(b, uint32(a)+1536)) = er
	goto c
G:
	if v == 0 {
		goto c
	}
	d0 = *(*int64)(unsafe.Add(b, uint32(a)+3608))
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = d0
	d1 = *(*int64)(unsafe.Add(b, uint32(a)+3600))
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = d1
	bp = Fn3680(m, a+944)
	b = m.M
	if bp == 0 {
		goto c
	}
	goto t
p:
	d9 = *(*int64)(unsafe.Add(b, uint32(a)+1496))
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = d9
	ea = *(*int64)(unsafe.Add(b, uint32(a)+1488))
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = ea
	goto al
q:
	ek = *(*int64)(unsafe.Add(b, uint32(a)+1536))
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = ek
	el = *(*int64)(unsafe.Add(b, uint32(a)+1544))
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = el
	em = *(*int64)(unsafe.Add(b, uint32(a)+1440))
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = em
	en = *(*int64)(unsafe.Add(b, uint32(a)+1448))
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = en
	Fn1593(m, a+3600, a+848, a+832)
	b = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	eo = *(*int64)(unsafe.Add(b, uint32(a)+3608))
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = eo
	ep = *(*int64)(unsafe.Add(b, uint32(a)+3600))
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = ep
	goto B
am:
	if az != 1 {
		goto q
	}
	if w != 1 {
		goto q
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = 1
	eL = *(*float64)(unsafe.Add(b, uint32(a)+1536))
	eM = *(*float64)(unsafe.Add(b, uint32(a)+1440))
	*(*float64)(unsafe.Add(b, uint32(a)+1424)) = base.F64_add(eL, eM)
	goto B
}
func Fn2430(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	c = Fn1425(m, b)
	a = m.M
	return c
}
func Fn2501(m *base.Module, l0 int32, l1 int32) {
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
	Fn1427(m, b+1728)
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
	Fn3806(m, b+1680, b+112, 2904, 1725280)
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
	Fn2474(m, b+1632, b+96, b+80)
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
	Fn1782(m, b+1712, b+192)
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
	Fn1756(m, b+1712, b+368)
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
	Fn2074(m, b+1712, b+560)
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
	Fn2131(m, b+1712, b+736)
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
	Fn1939(m, b+1712, b+976)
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
	Fn1867(m, b+1712, b+1168, b+1152)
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
	bL = *(*int32)(unsafe.Add(a, _consts[79]))
	bM = Fn3668(m, bL, 33561868, t)
	a = m.M
	Fn2089(m)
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
	bI = *(*int32)(unsafe.Add(a, _consts[79]))
	bJ = Fn3668(m, bI, 33561868, s)
	a = m.M
	Fn2089(m)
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
	bF = *(*int32)(unsafe.Add(a, _consts[79]))
	bG = Fn3668(m, bF, 33561868, r)
	a = m.M
	Fn2089(m)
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
	bC = *(*int32)(unsafe.Add(a, _consts[79]))
	bD = Fn3668(m, bC, 33561868, q)
	a = m.M
	Fn2089(m)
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
	bz = *(*int32)(unsafe.Add(a, _consts[79]))
	bA = Fn3668(m, bz, 33561868, p)
	a = m.M
	Fn2089(m)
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
	bw = *(*int32)(unsafe.Add(a, _consts[79]))
	bx = Fn3668(m, bw, 33561868, o)
	a = m.M
	Fn2089(m)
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
	bt = *(*int32)(unsafe.Add(a, _consts[79]))
	bu = Fn3668(m, bt, 33561868, n)
	a = m.M
	Fn2089(m)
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
	bq = *(*int32)(unsafe.Add(a, _consts[79]))
	br = Fn3668(m, bq, 33561868, l)
	a = m.M
	Fn2089(m)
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
	Fn3806(m, b+1696, b+1504, 2904, 1722472)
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
	Fn2474(m, b+1632, b+1488, b+1472)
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
	Fn1526(m, l0, b+1344)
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
	Fn1927(m, b+1552, b+1328)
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
	Fn1927(m, b+1568, b+1136)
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
	Fn2009(m, l0, b+944)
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
	Fn2079(m, l0, b+928)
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
	Fn2227(m, l0, b+912)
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
	Fn1927(m, b+1584, b+896)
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
	Fn1927(m, b+1600, b+720)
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
	Fn1669(m, l0, b+544)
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
	Fn1927(m, b+1616, b+528)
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
	Fn1927(m, b+1648, b+352)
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
	Fn1757(m, l0, b+176)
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
	Fn1939(m, l0, b+160)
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
	Fn1867(m, l0, b+144, b+128)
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
	Fn3806(m, b+1696, b+320, 2904, 1722040)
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
	Fn2474(m, b+1632, b+304, b+288)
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
	ao = Fn3680(m, b+336)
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
	if 2646 <= uint32(y) {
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
	at = *(*int32)(unsafe.Add(a, uint32(y<<2)+uint32(_consts[80])))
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
	Fn3806(m, b+1696, b+496, 2904, 1722112)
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
	Fn2474(m, b+1632, b+480, b+464)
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
	av = Fn3680(m, b+512)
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
	if 2646 <= uint32(A) {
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
	aA = *(*int32)(unsafe.Add(a, uint32(A<<2)+uint32(_consts[80])))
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
	Fn3806(m, b+1696, b+688, 2904, 1722184)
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
	Fn2474(m, b+1632, b+672, b+656)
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
	aD = Fn3680(m, b+704)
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
	if 2646 <= uint32(C) {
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
	aI = *(*int32)(unsafe.Add(a, uint32(C<<2)+uint32(_consts[80])))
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
	Fn3806(m, b+1696, b+864, 2904, 1722256)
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
	Fn2474(m, b+1632, b+848, b+832)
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
	aK = Fn3680(m, b+880)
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
	if 2646 <= uint32(E) {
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
	aP = *(*int32)(unsafe.Add(a, uint32(E<<2)+uint32(_consts[80])))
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
	Fn3806(m, b+1696, b+1104, 2904, 1722328)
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
	Fn2474(m, b+1632, b+1088, b+1072)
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
	aU = Fn3680(m, b+1120)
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
	if 2646 <= uint32(G) {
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
	aZ = *(*int32)(unsafe.Add(a, uint32(G<<2)+uint32(_consts[80])))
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
	Fn3806(m, b+1696, b+1296, 2904, 1722400)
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
	Fn2474(m, b+1632, b+1280, b+1264)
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
	a1 = Fn3680(m, b+1312)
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
	if 2646 <= uint32(I) {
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
	a6 = *(*int32)(unsafe.Add(a, uint32(I<<2)+uint32(_consts[80])))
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
	Fn2077(m, b+3824, b+1360)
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
	Fn1936(m, b+1712, b+1376)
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
	if 2646 <= uint32(L) {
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
	bg = *(*int32)(unsafe.Add(a, uint32(L<<2)+uint32(_consts[80])))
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
	if 2646 <= uint32(O) {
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
	bn = *(*int32)(unsafe.Add(a, uint32(O<<2)+uint32(_consts[80])))
	m.T0[bn].(func(*base.Module, int32, int64, int32, int32, int32, int32, int32))(m, b+1632, base.I64_extend_i32_u(N), b+64, b+48, b+32, b+16, b)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	goto j
	goto j
}
