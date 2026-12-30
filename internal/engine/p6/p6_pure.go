package p6

import (
	base "github.com/rin2yh/go-react-wasm2go/internal/engine/base"
	_ "github.com/rin2yh/go-react-wasm2go/internal/engine/p5"
	"unsafe"
)

func Fn16(m *base.Module) {
	a := m.M
	var g, b, h, i, c, e, j, k, f, d, l, n, o, p int32
	g = m.G0
	b = g - 16
	m.G0 = b
	h = int32(*(*uint8)(unsafe.Add(a, _consts[0])))
	if h&1 != 0 {
		goto a
	}
	i = int32(*(*uint8)(unsafe.Add(a, _consts[0])))
	if i&1 != 0 {
		goto a
	}
	c = 3
d:
	e = Fn1078(m, c, b+8)
	a = m.M
	if e == 0 {
		goto e
	}
	if e != 8 {
		goto b
	}
	j = 1
	*(*uint8)(unsafe.Add(a, _consts[0])) = uint8(j)
a:
	m.G0 = b + 16
	return
c:
	Fn1662(m, 70)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn1662(m, 71)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if k != 0 {
		goto f
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+12))
	d = Fn928(m, f+1)
	a = m.M
	if d == 0 {
		goto c
	}
	l = Fn1079(m, c, d, f)
	a = m.M
	if l != 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+12))
	o = 0
	*(*uint8)(unsafe.Add(a, uint32(d+n))) = uint8(o)
	p = Fn1664(m, c, d)
	a = m.M
	if p != 0 {
		goto c
	}
	Fn930(m, d)
	a = m.M
f:
	c = c + 1
	goto d
}
func Fn411(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var cI, b, cJ, cK, cL, cM, cN, az, x, cO, cP, c, aA, T, cQ, cR int32
	var cS, aB, cT, cU, cV, aC, y, cW, cX, d, aD, U, cY, cZ, c0, aE int32
	var c1, c2, c3, V, z, c4, c5, e, aF, W, c6, c7, c8, aG, c9, da int32
	var db, aH, aI, aJ, aK, X, G, dc, dd, de, C, H, aL, df, aM, dg int32
	var Y, aN, aO, dh, di, aP, dj, aQ, aR, aS, aT, Z, I, dk, dl, dm int32
	var D, J, aU, dn, aV, do, aa, aW, aX, dp, dq, aY, dr, ab, aZ, ds int32
	var a0, a1, ac, K, dt, du, dv, dw, L, dx, dy, N, a2, a3, a4, a5 int32
	var j, dz, dA, a6, dB, dC, o, dD, E, ad, a7, ae, dE, dF, dG, af int32
	var ag, ah, dH, dI, a8, a9, dJ, F, ai, dK, i, ba, dL, bb, aj, dM int32
	var dN, dO, dP, dQ, dR, dS, bc, dT, bd, be, ak, O, dU, dV, dW, dX int32
	var P, dY, dZ, Q, bf, bg, bh, d0, d1, d2, bi, d3, al, bj, bk, d4 int32
	var d5, d6, d7, d8, d9, ea, am, A, eb, ec, f, bl, an, ed, ee, ef int32
	var bm, eg, eh, ei, bn, B, ej, ek, g, bo, ao, el, em, en, bp, eo int32
	var ep, eq, er, es, et, eu, ev, ew, ex int32
	var h, bq, ey, ez, eA, br, r, bs, bt, eB, eC, eD, eE, eF, bu, bv int64
	var eG, eH, eI, eJ, bw, s, bx, by, eK, eL, eM, eN, eO, bz, bA, bB int64
	var bC, bD, bE, bF, eP, eQ, bG, t, bH, bI, eR, eS, eT, eU, eV, bJ int64
	var eW, eX, eY, eZ, e0, e1, e2, bK, bL, bM, bN, bO, R, bP, p, bQ int64
	var e3, e4, e5, e6, e7, bR, bS, bT, bU, bV, S, bW, q, bX, e8, e9 int64
	var fa, bY, bZ, b0, b1, fb, b2, fc, fd, fe, ff, fg, b3, u, b4, b5 int64
	var b6, b7, fh, fi, fj, fk, fl, fm, fn, fo, b8, b9, ca, cb, cc, ap int64
	var cd, ce, fp, fq, cf, cg, ch, ci, aq, ar, fr, fs, ft, fu, cj, fv int64
	var fw, fx, fy, ck, fz, fA, cl, fB, fC, fD, cm, v, cn, co, fE, fF int64
	var fG, fH, fI, fJ, fK, fL, fM, fN, fO, cp, w, cq, cr, fP, fQ, fR int64
	var fS, fT, fU, fV, as, at, cs, ct, cu, fW, fX, fY, fZ, f0, f1, f2 int64
	var cv, f3, f4, cw, cx, au, av, f5, f6, f7, f8, f9, ga, cy int64
	var gb, gc, gd, ge, cz, aw, gf, gg, ax, cA, k, l, cB, n, gh, gi float64
	var cC, cD, cE, cF, gj, gk, ay, gl, gm, cG, cH, gn float64
	cI = m.G0
	b = cI - 3456
	m.G0 = b
	if 33030144 <= uint32(b+1408) {
		goto p
	}
	cJ = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(cJ-(b+1408)) < 131073 {
		goto p
	}
	Fn935(m, b+1408)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
p:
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
	cL = Fn1391(m)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1392)) = base.F64_convert_i32_u(cL)
	bq = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = bq
	ey = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = ey
	Fn2643(m, b+1376, b+896, 67944, 1052720)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(b)+1384))
	switch az {
	case 0:
		goto G
	case 1:
		goto H
	case 2:
		goto I
	case 3, 4, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66:
		goto J
	case 5:
		goto K
	case 6:
		goto L
	case 33:
		goto M
	case 67:
		goto q
	default:
	}
	if az == 195 {
		goto q
	}
J:
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = 4665051914793123840
b:
	eE = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = eF
	cT = Fn2624(m, b+864, 7576, 6)
	a = m.M
	if cT == 0 {
		goto r
	}
	bu = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = bu
	bv = 4679405489337925632
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = bu
	Fn1541(m, b+1344, b+848, -199021106)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	eG = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = eH
	Fn2643(m, b+1328, b+832, 67992, 1076120)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(b)+1336))
	if aC != 33 {
		goto N
	}
	eI = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = eJ
	y = b + 1184
	cW = 0
	cX = m.G0
	d = cX - 48
	m.G0 = d
	aD = *(*int32)(unsafe.Add(a, _consts[2]))
	gd = *(*float64)(unsafe.Add(a, uint32(b+816)))
	U = aD + base.I32_trunc_sat_f64_u(gd)
	cY = *(*int32)(unsafe.Add(a, uint32(U)))
	if cY == cW {
		goto O
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(U)+8))
	if cZ != 0 {
		goto P
	}
O:
	bw = 0
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = bw
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = bw
d:
	by = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = by
	eK = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = eK
	aE = base.I32_wrap_i64(by)
	if aE == 33 {
		goto Q
	}
	if aE != 6 {
		goto R
	}
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(y))) = 4665034322607079424
s:
	m.G0 = d + 48
	eN = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = eO
	c1 = Fn2624(m, b+800, 7560, 8)
	a = m.M
	aw = base.F64_convert_i32_s(c1)
S:
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+1312)) = aw
	if base.F64_eq(aw, float64(0)) != 0 {
		goto r
	}
	bz = 4679405489337925632
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = bz
	bA = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bA
	Fn1541(m, b+1168, b+784, -199021106)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	bB = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bB
	Fn2643(m, b+1168, b+768, 67992, 1076192)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	bD = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = bD
	bF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	V = base.I32_wrap_i64(bF)
	if V != 33 {
		goto T
	}
	eP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = eQ
	z = b + 1136
	c4 = 0
	c5 = m.G0
	e = c5 - 48
	m.G0 = e
	aF = *(*int32)(unsafe.Add(a, _consts[2]))
	gf = *(*float64)(unsafe.Add(a, uint32(b+752)))
	W = aF + base.I32_trunc_sat_f64_u(gf)
	c6 = *(*int32)(unsafe.Add(a, uint32(W)))
	if c6 == c4 {
		goto U
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(W)+8))
	if c7 != 0 {
		goto V
	}
U:
	bG = 0
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = bG
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = bG
e:
	bI = *(*int64)(unsafe.Add(a, uint32(e)+40))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = bI
	eR = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = eR
	aG = base.I32_wrap_i64(bI)
	if aG == 33 {
		goto W
	}
	if aG != 6 {
		goto X
	}
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(z))) = 4665034322607079424
t:
	m.G0 = e + 48
	eU = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = eV
	c9 = Fn2624(m, b+736, 7576, 6)
	a = m.M
	ax = base.F64_convert_i32_s(c9)
Y:
	bJ = bF & 4294967295
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+1280)) = ax
	cA = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.F64_eq(ax, float64(0)) != 0 {
		goto k
	}
	if bJ != 7 {
		goto Z
	}
	if base.I32_trunc_sat_f64_u(cA) == 0 {
		goto k
	}
Z:
	eW = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = eX
	Fn2643(m, b+1168, b+720, 344, 1076264)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	eY = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	if eY&4294967167 != 67 {
		goto k
	}
	eZ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = e0
	Fn2643(m, b+1264, b+704, 344, 1076336)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, _consts[2]))
	aI = int32(*(*uint8)(unsafe.Add(a, _consts[3])))
	aJ = 72
	aK = int32(*(*uint16)(unsafe.Add(a, uint32(aI<<1)+uint32(_consts[4]))))
	X = aI * 12
	G = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[5])))
	dc = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[6])))
	if uint32(dc) <= uint32(G) {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[5]))) = G + aK
	dd = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*uint8)(unsafe.Add(a, uint32(dd+int32(uint32(G)>>4)))) = uint8(aJ)
	C = G
ab:
	H = aH + C
	*(*int64)(unsafe.Add(a, uint32(H)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = C + 16
	*(*int32)(unsafe.Add(a, uint32(H))) = 0
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = e2
	aL = b + 688
	k = *(*float64)(unsafe.Add(a, uint32(aL)))
	bK = *(*int64)(unsafe.Add(a, uint32(aL)+8))
	bL = bK + -1
	if 3 < uint64(bL) {
		goto l
	}
	switch base.I32_wrap_i64(bL) {
	default:
	case 1, 2:
		goto l
	case 3:
		goto ac
	}
	bM = base.I64_reinterpret_f64(k)
	if 18444492273895866367 < uint64(bM) {
		goto ad
	}
	bN = bM
ae:
	R = bN
u:
	dh = 0
	di = *(*int32)(unsafe.Add(a, _consts[2]))
	aP = di + C
	*(*int32)(unsafe.Add(a, uint32(aP))) = 1
	if R == 0 {
		goto af
	}
	bP = R
ag:
	*(*int64)(unsafe.Add(a, uint32(aP+dh)+16)) = bP
	*(*int32)(unsafe.Add(a, uint32(H))) = 1
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = p
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = base.F64_convert_i32_u(C)
	bQ = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = p
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = e4
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bQ
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = e5
	Fn1097(m, b+1168, b+672, b+656, b+640, b+624)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	ab = aH
ah:
	cB = *(*float64)(unsafe.Add(a, uint32(b)+1168))
	bY = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = bY
	*(*float64)(unsafe.Add(a, uint32(b)+1264)) = cB
	aZ = b + 1248
	ds = 4
	a0 = int32(*(*uint8)(unsafe.Add(a, _consts[8])))
	a1 = int32(*(*uint16)(unsafe.Add(a, uint32(a0<<1)+uint32(_consts[4]))))
	ac = a0 * 12
	K = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[5])))
	dt = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[6])))
	if uint32(dt) <= uint32(K) {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[5]))) = K + a1
	du = *(*int32)(unsafe.Add(a, _consts[7]))
	dv = 7
	*(*uint8)(unsafe.Add(a, uint32(du+int32(uint32(K)>>4)))) = uint8(dv)
	L = K
aj:
	*(*int64)(unsafe.Add(a, uint32(aZ)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(aZ))) = base.F64_convert_i32_u(L)
	dx = 0
	dy = *(*int32)(unsafe.Add(a, _consts[2]))
	N = dy + L
	*(*uint16)(unsafe.Add(a, uint32(N)+2)) = uint16(ds)
	*(*uint16)(unsafe.Add(a, uint32(N))) = uint16(dx)
	*(*int64)(unsafe.Add(a, uint32(N)+4)) = 65536
	a2 = L + 16
	a3 = 2147483647
	if uint32(a2) < uint32(a3) {
		goto ak
	}
	a4 = a3
al:
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = a4
	n = *(*float64)(unsafe.Add(a, uint32(b)+1248))
	a5 = base.I32_trunc_sat_f64_u(n)
	j = ab + a5
	*(*uint8)(unsafe.Add(a, uint32(j)+18)) = uint8(bY)
	dz = 514
	*(*uint16)(unsafe.Add(a, uint32(j)+16)) = uint16(dz)
	*(*uint8)(unsafe.Add(a, uint32(j)+19)) = uint8(bJ)
	bZ = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(j)+32)) = bZ
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = bZ
	*(*float64)(unsafe.Add(a, uint32(j)+40)) = cB
	*(*float64)(unsafe.Add(a, uint32(j)+48)) = cA
	dA = 4
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(dA)
	a6 = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[9])))
	if a6 != 0 {
		goto am
	}
	dB = 0
	dC = m.G0
	o = dC - 32
	m.G0 = o
	dD = *(*int32)(unsafe.Add(a, _consts[2]))
	E = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[10])))
	ad = Fn2603(m, E, E)
	a = m.M
	a7 = E << 3
	if a7 == dB {
		goto an
	}
	ae = *(*int32)(unsafe.Add(a, _consts[2]))
	dE = *(*int32)(unsafe.Add(a, uint32(ae+ad)+4))
	base.MemoryCopy(m, ae+dE, ae+68072, a7)
an:
	if E < 1 {
		goto ao
	}
	dF = 0
	dG = *(*int32)(unsafe.Add(a, _consts[2]))
	af = 68072
	ag = dF
	ah = dG
ap:
	b0 = *(*int64)(unsafe.Add(a, uint32(ah+af)))
	if b0&-8796093022208 != -1618481116086272 {
		a8 = ah
		goto aq
	}
	dH = Fn2612(m, base.I32_wrap_i64(b0))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(o)+16)) = base.F64_convert_i32_u(dH)
	b1 = 72
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = b1
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = b1
	fb = *(*int64)(unsafe.Add(a, uint32(o)+16))
	*(*int64)(unsafe.Add(a, uint32(o))) = fb
	Fn2609(m, ad, ag, o)
	a = m.M
	dI = *(*int32)(unsafe.Add(a, _consts[2]))
	a8 = dI
aq:
	a9 = ag + 1
	if E != a9 {
		af = af + 8
		ag = a9
		ah = a8
		goto ap
	}
ao:
	m.G0 = o + 32
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = base.F64_convert_i32_u(ad)
	b2 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = b2
	fc = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = fe
	Fn1487(m, b+1168, b+528, 1052792, b+512)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
ar:
	ff = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = fg
	F = b + 1008
	ai = b + 496
	dK = m.G0
	i = dK - 48
	m.G0 = i
	ba = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	if ba == 6 {
		goto as
	}
	if ba != 33 {
		goto at
	}
	dL = 0
	bb = *(*int32)(unsafe.Add(a, _consts[2]))
	gh = *(*float64)(unsafe.Add(a, uint32(ai)))
	aj = bb + base.I32_trunc_sat_f64_u(gh)
	dM = *(*int32)(unsafe.Add(a, uint32(aj)))
	if dM == dL {
		goto au
	}
	dN = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	if dN != 0 {
		goto av
	}
au:
	b3 = 0
	*(*int64)(unsafe.Add(a, uint32(i)+40)) = b3
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = b3
f:
	b5 = *(*int64)(unsafe.Add(a, uint32(i)+40))
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(i)+32))
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = b6
	*(*int64)(unsafe.Add(a, uint32(i))) = b6
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = b5
	Fn1252(m, F, i)
	a = m.M
v:
	m.G0 = i + 48
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	if 1 < uint64(b7+-1) {
		goto aw
	}
	cC = *(*float64)(unsafe.Add(a, uint32(b)+1008))
	cD = float64(0)
	if base.F64_gt(cC, cD)|base.F64_lt(cC, cD) == 1 {
		goto w
	}
x:
	Fn2532(m, 42, 68104)
	a = m.M
	ex = m.ExcPending
	if ex != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
q:
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = 4642648265865560064
	goto b
M:
	ez = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = eA
	x = b + 1360
	cO = 0
	cP = m.G0
	c = cP - 48
	m.G0 = c
	aA = *(*int32)(unsafe.Add(a, _consts[2]))
	gb = *(*float64)(unsafe.Add(a, uint32(b+880)))
	T = aA + base.I32_trunc_sat_f64_u(gb)
	cQ = *(*int32)(unsafe.Add(a, uint32(T)))
	if cQ == cO {
		goto ax
	}
	cR = *(*int32)(unsafe.Add(a, uint32(T)+8))
	if cR != 0 {
		goto ay
	}
ax:
	br = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = br
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = br
g:
	bt = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = bt
	eB = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = eB
	aB = base.I32_wrap_i64(bt)
	if aB == 33 {
		goto az
	}
	if aB != 6 {
		goto aA
	}
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(x))) = 4665034322607079424
y:
	m.G0 = c + 48
	goto b
K:
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = 4679407688361181184
	goto b
L:
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = 4665034322607079424
	goto b
G:
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = 4657900691166068736
	goto b
I:
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = 4679406588849553408
	goto b
H:
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = 4658340495817179136
	goto b
ay:
	cS = *(*int32)(unsafe.Add(a, uint32(T)+4))
	r = *(*int64)(unsafe.Add(a, uint32(aA+cS)))
	if r == 0 {
		bs = 0
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = bs
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = bs
		goto g
	}
	if !(18444492273895866367 < uint64(r)) {
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = r
		goto g
	}
	if r&4398046511104 != 0 {
		Fn2513(m, c+32, r)
		a = m.M
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = int64(uint64(r)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(r))
	goto g
aA:
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(x))) = 4665051914793123840
	goto y
az:
	eC = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c))) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = eD
	Fn1314(m, c+32, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = 195
	gc = *(*float64)(unsafe.Add(a, uint32(c)+32))
	*(*float64)(unsafe.Add(a, uint32(x))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(gc))
	goto y
c:
	m.G0 = b + 3456
	return
h:
	f3 = *(*int64)(unsafe.Add(a, _consts[11]))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = f3
	f4 = *(*int64)(unsafe.Add(a, _consts[12]))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = f4
	Fn2643(m, b+1392, b+160, 68208, 1076912)
	a = m.M
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = cx
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cx
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cw
	Fn2643(m, b+1168, b+144, 68008, 1076984)
	a = m.M
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	au = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = au
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = f5
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = f6
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = au
	f7 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = f7
	f8 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = f8
	Fn1713(m, b+1168, b+128, b+112, b+96)
	a = m.M
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	ew = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ew == 0 {
		goto aB
	}
	f9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ga
	goto c
r:
	fz = *(*int64)(unsafe.Add(a, _consts[12]))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = fz
	fA = *(*int64)(unsafe.Add(a, _consts[11]))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = fA
	Fn2643(m, b+1168, b+272, 68160, 1076552)
	a = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	cl = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = cl
	fB = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = fB
	am = base.I32_wrap_i64(cl)
	if am != 33 {
		goto aC
	}
	fC = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = fC
	fD = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = fD
	A = b + 944
	eb = 0
	ec = m.G0
	f = ec - 48
	m.G0 = f
	bl = *(*int32)(unsafe.Add(a, _consts[2]))
	gj = *(*float64)(unsafe.Add(a, uint32(b+256)))
	an = bl + base.I32_trunc_sat_f64_u(gj)
	ed = *(*int32)(unsafe.Add(a, uint32(an)))
	if ed == eb {
		goto aD
	}
	ee = *(*int32)(unsafe.Add(a, uint32(an)+8))
	if ee != 0 {
		goto aE
	}
aD:
	cm = 0
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = cm
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = cm
i:
	co = *(*int64)(unsafe.Add(a, uint32(f)+40))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = co
	fE = *(*int64)(unsafe.Add(a, uint32(f)+32))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = fE
	bm = base.I32_wrap_i64(co)
	if bm == 33 {
		goto aF
	}
	if bm != 6 {
		goto aG
	}
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(A))) = 4665034322607079424
z:
	m.G0 = f + 48
	fH = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = fI
	eg = Fn2624(m, b+240, 7576, 6)
	a = m.M
	ay = base.F64_convert_i32_s(eg)
aH:
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+1328)) = ay
	if base.F64_eq(ay, float64(0)) != 0 {
		goto h
	}
	fJ = *(*int64)(unsafe.Add(a, _consts[11]))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = fJ
	fK = *(*int64)(unsafe.Add(a, _consts[12]))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = fK
	Fn2643(m, b+1312, b+224, 68160, 1076624)
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	fL = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = fL
	fM = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = fM
	Fn2643(m, b+1280, b+208, 68176, 1076696)
	a = m.M
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	bn = *(*int32)(unsafe.Add(a, uint32(b)+1288))
	if bn != 33 {
		goto aI
	}
	fN = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = fN
	fO = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = fO
	B = b + 928
	ej = 0
	ek = m.G0
	g = ek - 48
	m.G0 = g
	bo = *(*int32)(unsafe.Add(a, _consts[2]))
	gl = *(*float64)(unsafe.Add(a, uint32(b+192)))
	ao = bo + base.I32_trunc_sat_f64_u(gl)
	el = *(*int32)(unsafe.Add(a, uint32(ao)))
	if el == ej {
		goto aJ
	}
	em = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	if em != 0 {
		goto aK
	}
aJ:
	cp = 0
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = cp
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = cp
j:
	cr = *(*int64)(unsafe.Add(a, uint32(g)+40))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = cr
	fP = *(*int64)(unsafe.Add(a, uint32(g)+32))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = fP
	bp = base.I32_wrap_i64(cr)
	if bp == 33 {
		goto aL
	}
	if bp != 6 {
		goto aM
	}
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(B))) = 4665034322607079424
A:
	m.G0 = g + 48
	fS = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = fS
	fT = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = fT
	eo = Fn2624(m, b+176, 7560, 8)
	a = m.M
	cH = base.F64_convert_i32_s(eo)
aN:
	if base.F64_eq(cH, float64(0)) != 0 {
		goto h
	}
	fU = *(*int64)(unsafe.Add(a, _consts[12]))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = fU
	fV = *(*int64)(unsafe.Add(a, _consts[11]))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = fV
	Fn2643(m, b+1168, b+80, 68160, 1076768)
	a = m.M
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	as = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = as
	Fn2643(m, b+1168, b+64, 68176, 1076840)
	a = m.M
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	gn = *(*float64)(unsafe.Add(a, uint32(b)+1168))
	*(*float64)(unsafe.Add(a, uint32(b)+1264)) = gn
	cs = 4679421982012342272
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = cs
	ct = 195
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = cu
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ct
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cs
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cu
	fW = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = fW
	fX = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = fX
	fY = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = fY
	fZ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = fZ
	f0 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = f0
	Fn1720(m, b+1168, b+48, b+32, b+16, b)
	a = m.M
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	es = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if es == 0 {
		goto aO
	}
	f1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = f2
	goto c
N:
	if aC == 6 {
		goto aP
	}
	cz = float64(0)
aQ:
	aw = cz
	goto S
P:
	c0 = *(*int32)(unsafe.Add(a, uint32(U)+4))
	s = *(*int64)(unsafe.Add(a, uint32(aD+c0)))
	if s == 0 {
		bx = 0
		*(*int64)(unsafe.Add(a, uint32(d)+40)) = bx
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = bx
		goto d
	}
	if !(18444492273895866367 < uint64(s)) {
		*(*int64)(unsafe.Add(a, uint32(d)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = s
		goto d
	}
	if s&4398046511104 != 0 {
		Fn2513(m, d+32, s)
		a = m.M
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = int64(uint64(s)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(s))
	goto d
R:
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(y))) = 4665051914793123840
	goto s
Q:
	eL = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(d))) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = eM
	Fn1314(m, d+32, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = 195
	ge = *(*float64)(unsafe.Add(a, uint32(d)+32))
	*(*float64)(unsafe.Add(a, uint32(y))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(ge))
	goto s
aP:
	cz = float64(1)
	goto aQ
T:
	ax = base.F64_convert_i32_u(base.B2i32(2 < uint32(V&-5)) & base.B2i32(V&-129 != 67))
	goto Y
V:
	c8 = *(*int32)(unsafe.Add(a, uint32(W)+4))
	t = *(*int64)(unsafe.Add(a, uint32(aF+c8)))
	if t == 0 {
		bH = 0
		*(*int64)(unsafe.Add(a, uint32(e)+40)) = bH
		*(*int64)(unsafe.Add(a, uint32(e)+32)) = bH
		goto e
	}
	if !(18444492273895866367 < uint64(t)) {
		*(*int64)(unsafe.Add(a, uint32(e)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(e)+32)) = t
		goto e
	}
	if t&4398046511104 != 0 {
		Fn2513(m, e+32, t)
		a = m.M
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = int64(uint64(t)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(t))
	goto e
X:
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(z))) = 4665051914793123840
	goto t
W:
	eS = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(e))) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = eT
	Fn1314(m, e+32, e)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = 195
	gg = *(*float64)(unsafe.Add(a, uint32(e)+32))
	*(*float64)(unsafe.Add(a, uint32(z))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(gg))
	goto t
k:
	aQ = *(*int32)(unsafe.Add(a, _consts[2]))
	aR = int32(*(*uint8)(unsafe.Add(a, _consts[3])))
	aS = 72
	aT = int32(*(*uint16)(unsafe.Add(a, uint32(aR<<1)+uint32(_consts[4]))))
	Z = aR * 12
	I = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[5])))
	dk = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[6])))
	if uint32(dk) <= uint32(I) {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[5]))) = I + aT
	dl = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*uint8)(unsafe.Add(a, uint32(dl+int32(uint32(I)>>4)))) = uint8(aS)
	D = I
aS:
	J = aQ + D
	*(*int64)(unsafe.Add(a, uint32(J)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = D + 16
	*(*int32)(unsafe.Add(a, uint32(J))) = 0
	e6 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = e7
	aU = b + 608
	l = *(*float64)(unsafe.Add(a, uint32(aU)))
	bR = *(*int64)(unsafe.Add(a, uint32(aU)+8))
	bS = bR + -1
	if 3 < uint64(bS) {
		goto m
	}
	switch base.I32_wrap_i64(bS) {
	default:
	case 1, 2:
		goto m
	case 3:
		goto aT
	}
	bT = base.I64_reinterpret_f64(l)
	if 18444492273895866367 < uint64(bT) {
		goto aU
	}
	bU = bT
aV:
	S = bU
B:
	dp = 0
	dq = *(*int32)(unsafe.Add(a, _consts[2]))
	aY = dq + D
	*(*int32)(unsafe.Add(a, uint32(aY))) = 1
	if S == 0 {
		goto aW
	}
	bW = S
aX:
	*(*int64)(unsafe.Add(a, uint32(aY+dp)+16)) = bW
	*(*int32)(unsafe.Add(a, uint32(J))) = 1
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = q
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = base.F64_convert_i32_u(D)
	bX = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = q
	e8 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	e9 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bX
	fa = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = fa
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = e9
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = e8
	Fn1097(m, b+1168, b+592, b+576, b+560, b+544)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	ab = aQ
	goto ah
aa:
	de = Fn2534(m, aK, aJ)
	a = m.M
	C = de
	goto ab
l:
	R = bK<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(k)) | -2251799813685248
	goto u
ac:
	if base.F64_ge(k, float64(0)) == 0 {
		goto aY
	}
	if base.F64_lt(k, float64(4.294967296e+09)) != 0 {
		goto l
	}
aY:
	if base.F64_ge(k, float64(2.251799813685248e+15)) == 0 {
		goto C
	}
	if base.F64_lt(k, float64(2.251804108652544e+15)) == 0 {
		goto C
	}
	aO = base.I32_trunc_sat_f64_u(base.F64_add(k, float64(-2.251799813685248e+15)))
aZ:
	R = base.I64_extend_i32_u(aO) | -2212217395085312
	goto u
ad:
	bN = 9221120237041090560
	goto ae
C:
	df = 0
	aM = Fn2512(m, df, 4)
	a = m.M
	dg = *(*int32)(unsafe.Add(a, _consts[2]))
	Y = aM + dg
	bO = base.I64_trunc_sat_f64_u(base.F64_abs(k))
	*(*int64)(unsafe.Add(a, uint32(Y)+8)) = bO
	*(*int32)(unsafe.Add(a, uint32(Y))) = base.F64_lt(k, float64(0))
	if uint64(bO) < 4294967296 {
		goto a0
	}
	aN = 2
a1:
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = aN
	aO = aM
	goto aZ
a0:
	aN = 1
	goto a1
af:
	bP = -2243003720663040
	goto ag
aR:
	dm = Fn2534(m, aT, aS)
	a = m.M
	D = dm
	goto aS
m:
	S = bR<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(l)) | -2251799813685248
	goto B
aT:
	if base.F64_ge(l, float64(0)) == 0 {
		goto a2
	}
	if base.F64_lt(l, float64(4.294967296e+09)) != 0 {
		goto m
	}
a2:
	if base.F64_ge(l, float64(2.251799813685248e+15)) == 0 {
		goto D
	}
	if base.F64_lt(l, float64(2.251804108652544e+15)) == 0 {
		goto D
	}
	aX = base.I32_trunc_sat_f64_u(base.F64_add(l, float64(-2.251799813685248e+15)))
a3:
	S = base.I64_extend_i32_u(aX) | -2212217395085312
	goto B
aU:
	bU = 9221120237041090560
	goto aV
D:
	dn = 0
	aV = Fn2512(m, dn, 4)
	a = m.M
	do = *(*int32)(unsafe.Add(a, _consts[2]))
	aa = aV + do
	bV = base.I64_trunc_sat_f64_u(base.F64_abs(l))
	*(*int64)(unsafe.Add(a, uint32(aa)+8)) = bV
	*(*int32)(unsafe.Add(a, uint32(aa))) = base.F64_lt(l, float64(0))
	if uint64(bV) < 4294967296 {
		goto a4
	}
	aW = 2
a5:
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = aW
	aX = aV
	goto a3
a4:
	aW = 1
	goto a5
aW:
	bW = -2243003720663040
	goto aX
ai:
	dw = Fn2534(m, a1, 7)
	a = m.M
	L = dw
	goto aj
ak:
	a4 = a2
	goto al
am:
	*(*uint16)(unsafe.Add(a, uint32(j)+6)) = uint16(a6)
	goto ar
as:
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = 2
	dP = *(*int32)(unsafe.Add(a, _consts[2]))
	gi = *(*float64)(unsafe.Add(a, uint32(ai)))
	dQ = *(*int32)(unsafe.Add(a, uint32(dP+base.I32_trunc_sat_f64_u(gi))))
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(dQ)+uint32(_consts[13]))))
	*(*float64)(unsafe.Add(a, uint32(F))) = base.F64_convert_i32_u(int32(uint32(dR)>>4) & 1)
	goto v
at:
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(F))) = 0
	goto v
av:
	dO = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	u = *(*int64)(unsafe.Add(a, uint32(bb+dO)))
	if u == 0 {
		b4 = 0
		*(*int64)(unsafe.Add(a, uint32(i)+40)) = b4
		*(*int64)(unsafe.Add(a, uint32(i)+32)) = b4
		goto f
	}
	if !(18444492273895866367 < uint64(u)) {
		*(*int64)(unsafe.Add(a, uint32(i)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(i)+32)) = u
		goto f
	}
	if u&4398046511104 != 0 {
		Fn2513(m, i+32, u)
		a = m.M
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(i)+40)) = int64(uint64(u)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(i)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(u))
	goto f
w:
	bc = b + 1232
	dT = 4
	bd = int32(*(*uint8)(unsafe.Add(a, _consts[8])))
	be = int32(*(*uint16)(unsafe.Add(a, uint32(bd<<1)+uint32(_consts[4]))))
	ak = bd * 12
	O = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[5])))
	dU = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[6])))
	if uint32(dU) <= uint32(O) {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[5]))) = O + be
	dV = *(*int32)(unsafe.Add(a, _consts[7]))
	dW = 7
	*(*uint8)(unsafe.Add(a, uint32(dV+int32(uint32(O)>>4)))) = uint8(dW)
	P = O
a7:
	*(*int64)(unsafe.Add(a, uint32(bc)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(bc))) = base.F64_convert_i32_u(P)
	dY = 0
	dZ = *(*int32)(unsafe.Add(a, _consts[2]))
	Q = dZ + P
	*(*uint16)(unsafe.Add(a, uint32(Q)+2)) = uint16(dT)
	*(*uint16)(unsafe.Add(a, uint32(Q))) = uint16(dY)
	*(*int64)(unsafe.Add(a, uint32(Q)+4)) = 65536
	bf = P + 16
	bg = 2147483647
	if uint32(bf) < uint32(bg) {
		goto a8
	}
	bh = bg
a9:
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = bh
	fj = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = fj
	fk = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = fk
	Fn2643(m, b+1216, b+464, 328, 1076408)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	fl = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = fl
	fm = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = fo
	Fn1179(m, b+1168, b+448, b+432)
	a = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = -536561674286680
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	b9 = b8 + -1
	if 3 < uint64(b9) {
		goto n
	}
	switch base.I32_wrap_i64(b9) {
	default:
	case 1, 2:
		goto n
	case 3:
		goto ba
	}
	ca = base.I64_reinterpret_f64(n)
	if 18444492273895866367 < uint64(ca) {
		goto bb
	}
	cb = ca
bc:
	ap = cb
E:
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = ap
	cd = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ce
	fp = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = fq
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cd
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ce
	Fn1749(m, b+1296, b+416, b+400, b+384, 2, b+992)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	cf = 4679405489337925632
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = cf
	cg = 195
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = cg
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cg
	Fn1541(m, b+1168, b+368, -199021106)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	ch = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = ci
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ci
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ch
	Fn2643(m, b+1168, b+352, 68136, 1076480)
	a = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	aq = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aq
	fr = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = fu
	Fn1713(m, b+960, b+336, b+320, b+304)
	a = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	cj = *(*int64)(unsafe.Add(a, uint32(b)+968))
	if 1 < uint64(cj+-1) {
		goto bd
	}
	cE = *(*float64)(unsafe.Add(a, uint32(b)+960))
	cF = float64(0)
	if base.F64_gt(cE, cF)|base.F64_lt(cE, cF) != 1 {
		goto o
	}
	goto h
aw:
	if b7 == 0 {
		goto x
	}
	fh = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = fi
	dS = Fn2518(m, b+480)
	a = m.M
	if dS == 0 {
		goto x
	}
	goto w
a6:
	dX = Fn2534(m, be, 7)
	a = m.M
	P = dX
	goto a7
a8:
	bh = bf
	goto a9
n:
	ap = b8<<43 | base.I64_extend_i32_u(a5) | -2251799813685248
	goto E
ba:
	if base.F64_ge(n, float64(0)) == 0 {
		goto be
	}
	if base.F64_lt(n, float64(4.294967296e+09)) != 0 {
		goto n
	}
be:
	if base.F64_ge(n, float64(2.251799813685248e+15)) == 0 {
		goto F
	}
	if base.F64_lt(n, float64(2.251804108652544e+15)) == 0 {
		goto F
	}
	bk = base.I32_trunc_sat_f64_u(base.F64_add(n, float64(-2.251799813685248e+15)))
bf:
	ap = base.I64_extend_i32_u(bk) | -2212217395085312
	goto E
bb:
	cb = 9221120237041090560
	goto bc
F:
	d2 = 0
	bi = Fn2512(m, d2, 4)
	a = m.M
	d3 = *(*int32)(unsafe.Add(a, _consts[2]))
	al = bi + d3
	cc = base.I64_trunc_sat_f64_u(base.F64_abs(n))
	*(*int64)(unsafe.Add(a, uint32(al)+8)) = cc
	*(*int32)(unsafe.Add(a, uint32(al))) = base.F64_lt(n, float64(0))
	if uint64(cc) < 4294967296 {
		goto bg
	}
	bj = 2
bh:
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = bj
	bk = bi
	goto bf
bg:
	bj = 1
	goto bh
o:
	d9 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if d9 == 0 {
		goto bi
	}
	fx = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fx
	fy = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = fy
	goto c
bd:
	if cj == 0 {
		goto o
	}
	fv = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = fv
	fw = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = fw
	d8 = Fn2518(m, b+288)
	a = m.M
	if d8 != 0 {
		goto h
	}
	goto o
bi:
	ck = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ck
	*(*int64)(unsafe.Add(a, uint32(l0))) = ck
	goto c
aC:
	ay = base.F64_convert_i32_u(base.B2i32(2 < uint32(am&-5)) & base.B2i32(am&-129 != 67))
	goto aH
aE:
	ef = *(*int32)(unsafe.Add(a, uint32(an)+4))
	v = *(*int64)(unsafe.Add(a, uint32(bl+ef)))
	if v == 0 {
		cn = 0
		*(*int64)(unsafe.Add(a, uint32(f)+40)) = cn
		*(*int64)(unsafe.Add(a, uint32(f)+32)) = cn
		goto i
	}
	if !(18444492273895866367 < uint64(v)) {
		*(*int64)(unsafe.Add(a, uint32(f)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(f)+32)) = v
		goto i
	}
	if v&4398046511104 != 0 {
		Fn2513(m, f+32, v)
		a = m.M
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = int64(uint64(v)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(f)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(v))
	goto i
aG:
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(A))) = 4665051914793123840
	goto z
aF:
	fF = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(f))) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = fG
	Fn1314(m, f+32, f)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = 195
	gk = *(*float64)(unsafe.Add(a, uint32(f)+32))
	*(*float64)(unsafe.Add(a, uint32(A))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(gk))
	goto z
aI:
	if bn == 6 {
		goto bj
	}
	cG = float64(0)
bk:
	cH = cG
	goto aN
aK:
	en = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	w = *(*int64)(unsafe.Add(a, uint32(bo+en)))
	if w == 0 {
		cq = 0
		*(*int64)(unsafe.Add(a, uint32(g)+40)) = cq
		*(*int64)(unsafe.Add(a, uint32(g)+32)) = cq
		goto j
	}
	if !(18444492273895866367 < uint64(w)) {
		*(*int64)(unsafe.Add(a, uint32(g)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(g)+32)) = w
		goto j
	}
	if w&4398046511104 != 0 {
		Fn2513(m, g+32, w)
		a = m.M
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = int64(uint64(w)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(g)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(w))
	goto j
aM:
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(B))) = 4665051914793123840
	goto A
aL:
	fQ = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(g))) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(g)+24))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = fR
	Fn1314(m, g+32, g)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = 195
	gm = *(*float64)(unsafe.Add(a, uint32(g)+32))
	*(*float64)(unsafe.Add(a, uint32(B))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(gm))
	goto A
bj:
	cG = float64(1)
	goto bk
aO:
	cv = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cv
	*(*int64)(unsafe.Add(a, uint32(l0))) = cv
	goto c
aB:
	cy = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cy
	*(*int64)(unsafe.Add(a, uint32(l0))) = cy
	goto c
}
func Fn790(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var tv, b, tw, tx, ty, tz, tA, fl, fm, tB, fn, fo, tC, bi, aI, tD int32
	var dl, tE, tF, tG, tH, tI, fp, fq, fr, tJ, tK, tL, tM, tN, tO, tP int32
	var tQ, tR, fs, ft, fu, tS, fv, tT, tU, tV, tW, tX, tY, fw, fx, fy int32
	var fz, fA, tZ, d, t0, t1, t2, bO, bj, t3, t4, A, fB, fC, t5, bP int32
	var t6, B, fD, fE, t7, bQ, t8, C, fF, fG, t9, bR, ua, D, fH, fI int32
	var ub, bS, uc, E, fJ, fK, ud, bT, ue, F, fL, fM, uf, bU, ug, G int32
	var fN, fO, uh, bV, ui, H, fP, fQ, uj, bW, uk, I, fR, fS, ul, bX int32
	var um, J, fT, fU, un, bY, uo, K, fV, fW, up, bZ, uq, L, fX, fY int32
	var ur, b0, us, N, fZ, f0, ut, b1, uu, O, f1, f2, uv, b2, uw, P int32
	var f3, f4, ux, b3, uy, Q, f5, f6, uz, b4, uA, R, f7, f8, uB, b5 int32
	var uC, S, f9, ga, uD, b6, bk, aJ, uE, T, gb, gc, uF, b7, bl, aK int32
	var uG, U, gd, ge, uH, b8, uI, uJ, uK, uL, uM, uN, uO, gf, uP, uQ int32
	var e, gg, dm, uR, uS, uT, gh, uU, uV, uW, uX, uY, uZ, u0, u1, u2 int32
	var u3, u4, u5, u6, u7, V, gi, gj, u8, b9, u9, va, vb, vc, vd, ve int32
	var vf, vg, vh, vi, vj, vk, vl, vm, vn, W, gk, gl, vo, bm, gm, vp int32
	var vq, vr, g, vs, vt, vu, vv, vw, vx, gn, vy, gp, gq, vz, vA, vB int32
	var bn, vC, vD, vE, vF, gr, vG, gs, gt, vH, vI, vJ, vK, vL, X, gu int32
	var gv, vM, ca, i, dn, vN, do, vO, vP, vQ, vR, vS, Y, gw, gx, vT int32
	var cb, vU, vV, vW, vX, gy, vY, gz, gA, vZ, v0, v1, v2, v3, gB, v4 int32
	var gC, gD, v5, v6, v7, v8, gE, gF, gG, dp, cc, v9, wa, wb, bo, cd int32
	var wc, gH, wd, dq, gI, gJ, we, wf, gK, wg, wh, wi, wj, wk, Z, gL int32
	var gM, wl, ce, wm, wn, wo, wp, wq, aa, gN, gO, wr, cf, o, dr, ws int32
	var ds, wt, wu, wv, ww, ab, gP, gQ, wx, cg, wy, wz, wA, wB, gR, wC int32
	var gS, gT, wD, wE, wF, wG, gU, wH, gV, gW, wI, wJ, wK, gX, gY, gZ int32
	var dt, ch, wL, wM, wN, bp, ci, wO, g0, wP, du, g1, g2, wQ, wR, g3 int32
	var wS, wT, wU, wV, wW, wX, wY, ac, g4, g5, wZ, cj, g6, w0, w1, w2 int32
	var w3, w4, w5, w6, w7, w8, w9, xa, xb, xc, xd, xe, xf, xg, xh, xi int32
	var xj, xk, xl, xm, xn, xo, xp, g7, xq, xr, xs, xt, xu, g8, g9, ha int32
	var hb, xv, xw, xx, xy, xz, xA, xB, xC, xD, xE, xF, xG, xH, xI, h int32
	var xJ, xK, ad, hc, hd, xL, ck, xM, xN, ae, he, hf, xO, bq, xP, xQ int32
	var xR, xS, xT, xU, af, hg, hh, xV, br, xW, xX, hi, hj, hk, xY, hl int32
	var hm, hn, xZ, x0, ho, hp, dv, cl, x1, x2, x3, x4, cm, x5, x6, cn int32
	var hq, hr, hs, aL, x7, ht, x8, x9, ag, ya, bs, dw, hu, dx, yb, yc int32
	var yd, dy, dz, dA, ye, yf, hv, hw, yg, yh, yi, yj, yk, yl, ym, hx int32
	var hy, hz, yn, hA, hB, hC, hD, yo, yp, yq, yr, ys, yt, yu, ah, hE int32
	var hF, yv, co, yw, hG, hH, dB, cp, yx, yy, yz, yA, cq, yB, yC, cr int32
	var hI, hJ, hK, aM, yD, hL, yE, yF, ai, yG, bt, dC, hM, dD, yH, yI int32
	var yJ, dE, dF, dG, yK, yL, hN, hO, yM, yN, yO, yP, yQ, aj, hP, hQ int32
	var yR, cs, yS, yT, yU, yV, yW, yX, yY, yZ, y0, y1, ak, hR, hS, y2 int32
	var bu, hT, hU, dH, ct, y3, y4, y5, y6, aN, y7, hV, cu, hW, y8, hX int32
	var y9, dI, hY, hZ, za, zb, h0, zc, zd, ze, zf, zg, zh, bv, aO, zi int32
	var al, h1, h2, zj, bw, zk, h3, h4, dJ, cv, zl, zm, zn, zo, cw, zp int32
	var zq, cx, h5, h6, h7, aF, zr, h8, zs, zt, am, zu, bx, dK, h9, dL int32
	var zv, zw, zx, dM, dN, dO, zy, zz, ia, ib, zA, zB, zC, zD, zE, zF int32
	var zG, zH, zI, by, aP, zJ, an, ic, id, zK, cy, zL, ie, ig, ih, ii int32
	var zM, ij, dP, ik, zN, zO, aQ, bz, aR, zP, ao, il, im, zQ, cz, zR int32
	var zS, zT, bA, aS, zU, ap, in, io, zV, cA, zW, zX, zY, ip, iq, ir int32
	var zZ, z0, z1, z2, z3, z4, is, it, iu, dQ, cB, z5, z6, z7, aT, cC int32
	var iv, z8, iw, z9, dR, ix, iy, Aa, Ab, iz, iA, Ac, iB, Ad, dS, iC int32
	var iD, Ae, iE, Af, Ag, Ah, Ai, Aj, Ak, Al, Am, An, Ao, Ap, Aq, Ar int32
	var As, At, Au, Av, Aw, Ax, Ay, Az, AA, AB, AC, AD, AE, aq, iF, iG int32
	var AF, bB, AG, iH, AH, AI, AJ, AK, iI, iJ, iK, AL, aU, AM, AN, ar int32
	var iL, iM, AO, bC, cD, AP, AQ, AR, AS, AT, AU, AV, AW, iN, AX, iO int32
	var iP, AY, AZ, A0, A1, A2, A3, A4, as, iQ, iR, A5, bD, A6, A7, A8 int32
	var iS, iT, iU, A9, Ba, Bb, cE, dT, Bc, Bd, Be, Bf, Bg, Bh, Bi, bE int32
	var Bj, Bk, aV, cF, iV, Bl, Bm, Bn, Bo, Bp, cG, iW, Bq, Br, Bs, Bt int32
	var Bu, cH, iX, Bv, Bw, Bx, By, Bz, BA, BB, BC, iY, BD, iZ, BE, BF int32
	var i0, i1, i2, dU, cI, BG, BH, BI, aG, cJ, i3, BJ, i4, BK, dV, i5 int32
	var i6, BL, BM, i7, i8, BN, i9, BO, dW, ja, jb, BP, jc, jd, BQ, je int32
	var BR, dX, jf, jg, BS, jh, BT, BU, BV, BW, BX, BY, BZ, B0, B1, B2 int32
	var B3, B4, B5, ji, jj, jk, dY, cK, B6, B7, B8, bF, cL, jl, B9, jm int32
	var Ca, dZ, jn, jo, Cb, Cc, jp, Cd, Ce, Cf, Cg, Ch, Ci, Cj, Ck, Cl int32
	var Cm, f, Cn, Co, jq, jr, js, Cp, jt, ju, jv, d0, cM, Cq, Cr, Cs int32
	var Ct, aW, Cu, jw, cN, jx, jy, Cv, jz, Cw, d1, jA, jB, Cx, Cy, jC int32
	var Cz, CA, CB, CC, CD, CE, CF, jD, jE, d2, cO, CG, CH, CI, CJ, cP int32
	var CK, CL, cQ, jF, jG, jH, at, CM, CN, jI, CO, CP, au, CQ, bG, d3 int32
	var jJ, d4, CR, CS, CT, d5, d6, d7, CU, CV, jK, jL, CW, CX, CY, CZ int32
	var C0, C1, C2, C3, C4, C5, jM, jN, jO, C6, bH, aX, C7, av, jP, jQ int32
	var C8, cR, jR, jS, jT, d8, cS, C9, Da, Db, bI, cT, jU, Dc, jV, Dd int32
	var d9, jW, jX, De, Df, jY, Dg, Dh, Di, Dj, Dk, Dl, Dm, Dn, bJ, aY int32
	var Do, aw, jZ, j0, Dp, cU, Dq, Dr, Ds, Dt, Du, ea, eb, Dv, Dw, Dx int32
	var j1, Dy, j2, j3, Dz, DA, DB, DC, j4, DD, j5, j6, DE, DF, DG, DH int32
	var DI, j7, DJ, j8, j9, DK, DL, DM, DN, DO, DP, DQ, DR, DS, DT, DU int32
	var ka, kb, kc, DV, DW, DX, DY, DZ, D0, D1, D2, bK, aZ, D3, ax, kd int32
	var ke, D4, cV, D5, D6, D7 int32
	var c, D8, D9, Ea, Eb, Ec, Ed, kf, kg, Ee, Ef, Eg, Eh, kh, Ei, Ej int64
	var Ek, El, Em, En, Eo, Ep, Eq, Er, Es, Et, Eu, ec, Ev, Ew, Ex, Ey int64
	var Ez, EA, EB, EC, ED, EE, EF, EG, EH, EI, EJ, EK, EL, EM, EN, EO int64
	var ki, EP, EQ, ER, ES, ET, EU, EV, EW, EX, EY, EZ, E0, E1, E2, E3 int64
	var E4, E5, E6, E7, E8, E9, Fa, Fb, Fc, Fd, Fe, kj, kk, Ff, Fg, Fh int64
	var Fi, Fj, Fk, ed, Fl, ee, Fm, Fn, kl, km, Fo, Fp, Fq, Fr, Fs, ef int64
	var Ft, Fu, kn, ko, Fv, Fw, Fx, Fy, Fz, eg, FA, FB, kp, kq, FC, FD int64
	var FE, FF, FG, eh, FH, FI, kr, ks, FJ, FK, FL, FM, FN, ei, FO, FP int64
	var kt, ku, FQ, FR, FS, FT, FU, ej, FV, FW, kv, kw, FX, FY, FZ, F0 int64
	var F1, ek, F2, F3, kx, ky, F4, F5, F6, F7, F8, el, F9, Ga, kz, kA int64
	var Gb, Gc, Gd, Ge, Gf, em, Gg, Gh, kB, kC, Gi, Gj, Gk, Gl, Gm, en int64
	var Gn, Go, kD, kE, Gp, Gq, Gr, Gs, Gt, eo, Gu, Gv, kF, kG, Gw, Gx int64
	var Gy, Gz, GA, ep, GB, GC, kH, kI, GD, GE, GF, GG, GH, eq, GI, GJ int64
	var kJ, kK, GK, GL, GM, GN, GO, er, GP, GQ, kL, kM, GR, GS, GT, GU int64
	var GV, es, GW, GX, kN, kO, GY, GZ, G1, G2, G3, et, G4, G5, kP, kQ int64
	var G6, G7, G8, G9, Ha, eu, Hb, Hc, kR, kS, Hd, He, Hf, Hg, Hh, ev int64
	var Hi, Hj, kT, kU, Hk, Hl, Hm, Hn, Ho, ew, Hp, Hq, kV, kW, Hr, Hs int64
	var Ht, Hu, Hv, ex, Hw, Hx, kX, kY, Hy, Hz, HA, HB, HC, HD, HE, kZ int64
	var k0, HF, HG, k1, k2, HH, HI, k3, k4, HJ, HK, HL, HM, HN, HO, HP int64
	var HQ, k5, aH, k6, k7, HR, HS, HT, HU, HV, HW, HX, k8, HY, HZ, H0 int64
	var H1, H2, H3, H4, H5, k9, la, H6, H7, H8, H9, lb, lc, Ia, Ib, Ic int64
	var Id, Ie, If, Ig, Ih, Ii, Ij, Ik, Il, ld, le, Im, In, lf, lg, Io int64
	var Ip, Iq, Ir, Is, It, Iu, Iv, Iw, Ix, Iy, Iz, IA, IB, IC, ID, lh int64
	var li, IE, IF, lj, IG, IH, II, IJ, IK, IL, IM, lk, ll, IN, IO, lm int64
	var ln, cW, cX, IP, IQ, lo, IR, IS, IT, IU, IV, IW, IX, IY, IZ, I0 int64
	var I1, I2, lp, lq, I3, I4, lr, ls, I5, I6, I7, I8, I9, Ja, lt, lu int64
	var Jb, Jc, Jd, Je, Jf, Jg, Jh, Ji, Jj, Jk, Jl, Jm, Jn, Jo, lv, lw int64
	var Jp, Jq, lx, Jr, Js, Jt, Ju, Jv, Jw, ey, Jx, Jy, Jz, JA, JB, JC int64
	var JD, ly, lz, JE, JF, lA, lB, lC, JG, lD, lE, JH, JI, JJ, JK, JL int64
	var JM, JN, JO, JP, JQ, JR, JS, JT, JU, JV, lF, ez, JW, JX, JY, JZ int64
	var lG, J0, J1, J2, J3, J4, J5, J6, J7, cY, lH, lI, J8, J9, lJ, Ka int64
	var Kb, Kc, Kd, Ke, Kf, Kg, lK, Kh, Ki, Kj, Kk, Kl, lL, lM, Km, Kn int64
	var lN, lO, lP, Ko, Kp, Kq, Kr, Ks, lQ, lR, lS, lT, lU, Kt, Ku, Kv int64
	var Kw, Kx, Ky, Kz, KA, KB, KC, KD, KE, KF, KG, KH, KI, lV, lW, lX int64
	var KJ, KK, lY, lZ, l5, l6, eA, KL, KM, KN, KO, KP, l7, l8, l9, ma int64
	var mb, cZ, mc, ay, md, KQ, KR, KS, KT, KU, KV, KW, me, mf, KX, KY int64
	var mg, mh, mi, mj, KZ, K0, mk, K1, K2, K3, K4, K5, K6, K7, ml, mm int64
	var K8, K9, La, Lb, mn, mo, Lc, Ld, Le, Lf, mp, Lg, Lh, mq, mr, Li int64
	var Lj, ms, Lk, Ll, Lm, Ln, Lo, Lp, Lq, mt, Lr, Ls, Lt, Lu, Lv, Lw int64
	var Lx, mu, mv, mw, Ly, Lz, LA, LB, LC, mx, my, LD, LE, mz, LF, LG int64
	var LH, LI, LJ, LK, LL, LM, LN, LO, LP, LQ, LR, LS, LT, LU, mA, mB int64
	var mC, mD, eB, LV, LW, LX, LY, LZ, mE, mF, mG, mH, mI, c0, mJ, az int64
	var mK, L0, L2, L3, L5, Ma, Mb, Mc, Md, Me, Mf, Mg, Mh, Mi, mL, mM int64
	var mN, mO, Mj, Mk, Ml, Mm, mP, mQ, mR, mS, Mn, Mo, mT, Mp, Mq, Mr int64
	var Ms, Mt, Mu, Mv, mU, a0, mV, Mw, Mx, My, Mz, MA, MB, MC, MD, ME int64
	var MF, MG, MH, MI, mW, mX, MJ, MK, ML, MM, MN, MO, MP, MQ, MR, MS int64
	var MT, MU, mY, mZ, MV, MW, MX, MY, MZ, M0, m0, m1, M1, M2, m2, m3 int64
	var M3, M4, M5, M6, M7, M8, M9, Na, Nb, Nc, m4, m5, Nd, Ne, Nf, Ng int64
	var Nh, Ni, Nj, Nk, Nl, Nm, Nn, No, Np, Nq, m6, m7, Nr, Ns, Nt, Nu int64
	var Nv, Nw, m8, m9, na, nb, Nx, Ny, Nz, NA, NB, NC, ND, NE, nc, nd int64
	var NF, NG, NH, NI, NJ, NK, ne, nf, ng, nh, NL, NM, NN, NO, NP, NQ int64
	var NR, NS, ni, nj, NT, NU, NV, NW, NX, NY, NZ, N0, nk, nl, nm, nn int64
	var N1, N2, no, np, nq, nr, N3, N4, ns, c1, N5, N6, N7, c2, nt, nu int64
	var N8, N9, nv, nw, Oa, Ob, Oc, Od, Oe, nx, Of, Og, Oh, Oi, Oj, Ok int64
	var Ol, Om, On, Oo, Op, Oq, Or, ny, nz, Os, Ot, Ou, Ov, Ow, Ox, nA int64
	var nB, Oy, Oz, nC, nD, OA, OB, OC, OD, OE, OF, OG, OH, OI, OJ, OK int64
	var OL, OM, ON, nE, nF, OO, OP, nG, nH, OQ, OR, OS, OT, OU, OV, OW int64
	var OX, OY, OZ, O0, O1, O2, O3, O4, O5, O6, O7, O8, O9, Pa, Pb, Pc int64
	var Pd, Pe, Pf, Pg, Ph, nI, nJ, Pi, Pj, Pk, Pl, Pm, Pn, Po, Pp, nK int64
	var nL, c3, nM, Pq, Pr, nN, nO, Ps, Pt, nP, Pu, Pv, Pw, Px, Py, nQ int64
	var nR, Pz, PA, nS, PB, PC, PD, PE, PF, nT, PG, PH, PI, PJ, PK, PL int64
	var PM, PN, nU, PO, PP, PQ, PR, PS, PT, nV, PU, PV, PW, PX, PY, PZ int64
	var nW, nX, P0, P1, nY, P2, P3, P4, P5, P6, nZ, P7, P8, n0, P9, Qa int64
	var Qb, Qc, Qd, Qe, n1, Qf, Qg, Qh, n2, n3, n4, n5, Qi, Qj, Qk, Ql int64
	var Qm, Qn, Qo, Qp, Qq, Qr, n6, n7, Qs, n8, Qt, Qu, Qv, Qw, Qx, Qy int64
	var Qz, QA, QB, n9, QC, QD, QE, QF, QG, QH, QI, QJ, QK, oa, QL, QM int64
	var QN, QO, QP, QQ, QR, QS, QT, QU, c4, c5, QV, QW, QX, QY, QZ, Q0 int64
	var ob, oc, Q1, Q2, od, oe, Q3, Q4, of, og, Q5, Q6, oh, Q7, Q8, Q9 int64
	var Ra, Rb, oi, oj, Rc, Rd, ok, ol, Re, om, Rf, Rg, Rh, Ri, Rj, Rk int64
	var Rl, Rm, Rn, Ro, Rp, eC, on, Rq, Rr, oo, Rs, Rt, Ru, Rv, Rw, Rx int64
	var Ry, Rz, RA, RB, RC, RD, RE, RF, RG, RH, RI, op, RJ, RK, RL, RM int64
	var RN, RO, RP, RQ, RR, eD, eE, oq, RS, RT, RU, RV, RW, RX, RY, RZ int64
	var R0, R1, R2, or, R3, R4, R5, R6, R7, R8, R9, os, Sa, ot, ou, ov int64
	var ow, ox, c6, oy, oz, oA, oB, Sb, Sc, Sd, Se, Sf, Sg, oC, Sh, Si int64
	var Sj, Sk, Sl, Sm, Sn, So, oD, oE, oF, oG, Sp, Sq, Sr, Ss, St, Su int64
	var Sv, Sw, oH, oI, Sx, Sy, oJ, oK, oL, oM, oN, Sz, SA, SB, SC, SD int64
	var SE, SF, SG, SH, c7, oO, oP, SI, oQ, SJ, SK, SL, SM, SN, SO, SP int64
	var oR, oS, SQ, SR, eF, eG, eH, SS, ST, SU, oT, oU, oV, oW, SV, SW int64
	var oX, oY, SX, SY, oZ, SZ, S0, S1, S2, S3, S4, S5, S6, o0, S7, S8 int64
	var S9, Ta, Tb, Tc, Td, Te, Tf, o1, o2, Tg, Th, Ti, Tj, o3, Tk, Tl int64
	var Tm, Tn, To, Tp, Tq, o4, o5, o6, o7, Tr, Ts, o8, o9, Tt, Tu, pa int64
	var Tv, Tw, Tx, Ty, Tz, pb, pc, TA, TB, pd, TC, TD, TE, pe, TF, TG int64
	var TH, pf, pg, TI, TJ, TK, TL, TM, TN, TO, TP, TQ, TR, TS, TT, ph int64
	var pi, TU, TV, TW, TX, TY, TZ, T0, T1, pj, pk, T2, T3, T4, T5, pl int64
	var pm, pn, po, pp, pq, pr, c8, ps, T6, T7, pt, pu, pv, pw, px, c9 int64
	var py, aA, pz, pA, pB, T8, pC, pD, j, T9, Ua, Ub, Uc, Ud, Ue, Uf int64
	var Ug, pE, pF, Uh, Ui, Uj, Uk, Ul, Um, Un, Uo, Up, Uq, Ur, Us, pG int64
	var pH, Ut, Uu, pI, Uv, Uw, Ux, Uy, Uz, UA, UB, UC, UD, UE, UF, eI int64
	var UG, UH, UI, pJ, pK, UJ, UK, UL, UM, UN, pL, UO, UP, UQ, pM, pN int64
	var UR, US, UT, UU, pO, pP, pQ, pR, pS, UV, UW, UX, UY, UZ, da, db int64
	var pT, U0, U1, U2, U3, U4, U5, U6, pU, U7, U8, U9, Va, Vb, Vc, Vd int64
	var Ve, Vf, Vg, Vh, Vi, Vj, Vk, Vl, Vm, Vn, Vo, Vp, Vq, pV, pW, pX int64
	var Vr, Vs, eJ, Vt, Vu, Vv, Vw, Vx, Vy, pY, pZ, p0, p1, Vz, VA, VB int64
	var VC, VD, VE, VF, VG, VH, VI, p2, p3, VJ, VK, p4, VL, VM, VN, VO int64
	var VP, p5, p6, VQ, VR, p7, VS, VT, VU, p8, VV, VW, VX, p9, qa, VY int64
	var VZ, qb, qc, V0, V1, V2, V3, V4, V5, V6, V7, V8, V9, qd, qe, qf int64
	var Wa, Wb, Wc, Wd, We, Wf, Wg, Wh, Wi, Wj, Wk, Wl, Wm, Wn, Wo, Wp int64
	var Wq, Wr, qg, dc, Ws, Wt, Wu, Wv, qh, qi, Ww, Wx, Wy, Wz, qj, qk int64
	var WA, WB, WC, WD, WE, WF, WG, WH, WI, WJ, ql, WK, WL, WM, WN, qm int64
	var qn, WO, WP, WQ, WR, qo, qp, WS, WT, WU, WV, WW, WX, WY, WZ, W0 int64
	var W1, qq, W2, W3, W4, W5, qr, qs, W6, W7, W8, W9, Xa, Xb, Xc, Xd int64
	var qt, qu, Xe, Xf, Xg, Xh, Xi, Xj, qv, aB, Xk, Xl, Xm, eK, Xn, Xo int64
	var Xp, Xq, Xr, Xs, Xt, qw, qx, qy, qz, qA, qB, qC, qD, dd, qE, Xu int64
	var Xv, qF, qG, qH, qI, qJ, de, qK, qL, qM, qN, qO, qP, qQ, qR, df int64
	var qS, aC, qT, qU, qV, Xw, qW, qX, k, Xx, Xy, qY, qZ, Xz, XA, XB int64
	var XC, q0, q1, XD, XE, XF, XG, XH, XI, XJ, XK, XL, XM, XN, XO, XP int64
	var XQ, XR, XS, q2, q3, q4, q5, XT, XU, q6, q7, q8, q9, ra, rb, rc int64
	var dg, rd, aD, re, rf, rg, XV, rh, ri, l, XW, XX, XY, XZ, rj, rk int64
	var X0, X1, eL, eM, rl, rm, X2, X3, X4, X5, rn, ro, X6, X7, X8, X9 int64
	var Ya, Yb, Yc, Yd, eN, eO, eP, eQ, rp, Ye, Yf, Yg, Yh, Yi, Yj, Yk int64
	var eR, Yl, rq, Ym, Yn, Yo, Yp, Yq, Yr, rr, Ys, rs, rt, ru, rv, rw int64
	var dh, rx, ry, rz, rA, Yt, Yu, Yv, Yw, Yx, Yy, Yz, rB, rC, YA, YB int64
	var eS, YC, YD, YE, YF, YG, YH, YI, rD, rE, YJ, YK, rF, rG, YL, rH int64
	var YM, YN, YO, YP, YQ, YR, YS, YT, YU, YV, YW, YX, YY, YZ, Y0, Y1 int64
	var Y2, Y3, Y4, Y5, Y6, Y7, Y8, Y9, Za, Zb, Zc, Zd, Ze, Zf, Zg, Zh int64
	var Zi, Zj, Zk, Zl, Zm, Zn, Zo, Zp, rI, Zq, Zr, Zs, Zt, Zu, rJ, rK int64
	var rL, rM, rN, rO, rP, di, rQ, aE, rR, rS, rT, Zv, n, Zw, Zx, Zy int64
	var Zz, ZA, ZB, ZC, ZD, ZE, ZF, ZG, ZH, ZI, ZJ, ZK, ZL, ZM, ZN, ZO int64
	var ZP, ZQ, ZR, ZS, ZT, ZU, ZV, rU, rV, rW, eT, rX, ZW, ZX, ZY, ZZ int64
	var Z0, Z1, Z2, Z3, Z4, Z5, Z6, rY, rZ, Z7, Z8, Z9, aaa, aab, aac, aad int64
	var aae, aaf, aag, r0, r1, r2, aah, aai, aaj, aak, aal, aam, aan, a1, r3, r4 int64
	var aao, aap, aaq, aar, aas, aat, aau, aav, aaw, aax, aay, aaz, aaA, aaB, aaC, r5 int64
	var aaD, aaE, aaF, aaG, aaH, aaI, aaJ, aaK, aaL, aaM, aaN, aaO, aaP, r6, aaQ, aaR int64
	var aaS, aaT, aaU, aaV, aaW, aaX, aaY, aaZ, aa0, aa1, aa2, aa3, aa4, aa5, r7, aa6 int64
	var aa7, aa8, aa9, aba, abb, abc, abd, abe, abf, abg, abh, abi, abj, abk, abl, abm int64
	var abn, abo, abp, abq, abr, abs, r8, r9, abt, abu int64
	var abv, sa, sb, eU, abw, sc, sd, a2, se, eV, sf, sg, sh, abx, si, sj float64
	var a3, sk, eW, sl, a4, sm, eX, sn, eY, bL, aby, abz, abA, abB, abC, abD float64
	var abE, abF, abG, abH, abI, abJ, abK, abL, abM, abN, abO, abP, abQ, abR, abS, abT float64
	var abU, abV, abW, abX, abY, abZ, ab0, ab1, ab2, ab3, ab4, ab5, ab6, ab7, ab8, ab9 float64
	var aca, acb, acc, acd, ace, acf, acg, ach, aci, acj, ack, acl, acm, acn, aco, acp float64
	var acq, acr, acs, act, acu, acv, acw, acx, acy, acz, acA, acB, acC, acD, acE, acF float64
	var acG, acH, acI, acJ, acK, acL, acM, acN, acO, acP, acQ, acR, so, eZ, sp, sq float64
	var sr, acS, acT, acU, acV, ss, st, acW, acX, acY, acZ, ac0, su, sv, e0, ac1 float64
	var ac2, bM, sw, sx, e1, ac3, ac4, ac5, ac6, a5, e2, sy, ac7, sz, sA, ac8 float64
	var ac9, ada, adb, adc, add, ade, sB, sC, p, adf, adg, adh, adi, sD, sE, adj float64
	var adk, adl, adm, e3, e4, sF, adn, sG, sH, ado, adp, adq, adr, ads, adt, sI float64
	var sJ, q, adu, adv, adw, adx, ady, adz, a6, sK, e5, sL, bN, adA, adB, adC float64
	var adD, adE, adF, adG, adH, adI, adJ, adK, adL, adM, adN, adO, adP, sM, a7, sN float64
	var e6, sO, a8, sP, e7, sQ, adQ, adR, adS, adT, a9, sR, e8, sS, ba, sT float64
	var e9, sU, sV, adU, adV, adW, adX, adY, adZ, ad0, ad1, ad2, ad3, ad4, ad5, ad6 float64
	var ad7, ad8, ad9, aea, sW, aeb, r, aec, sX, aed, aee, aef, aeg, aeh, aei, aej float64
	var aek, ael, aem, bb, sY, fa, sZ, aen, s0, s1, aeo, aep, aeq, aer, aes, aet float64
	var aeu, aev, bc, s2, fb, s3, s, t, aew, aex, aey, aez, s4, s5, s6, bd float64
	var s7, fc, s8, aeA, aeB, aeC, aeD, s9, ta, aeE, aeF, tb, fd, aeG, aeH, aeI float64
	var aeJ, be, tc, fe, td, aeK, te, tf, aeL, aeM, ff, fg, tg, fh, th, fi float64
	var ti, tj, tk, u, v, w, aeN, x, bf, aeO, dj, dk, tl, tm, aeP, y float64
	var tn, to, aeQ, aeR, aeS, bg, tp, fj, tq, aeT, aeU, aeV, aeW, z, aeX, aeY float64
	var aeZ, ae0, ae1, ae2, ae3, tr, ts, bh, tt, fk, tu, ae4, ae5, ae6, ae7 float64
	_, _ = t3, Cp
	tv = m.G0
	b = tv - 14864
	m.G0 = b
	if 33030144 <= uint32(b+12800) {
		goto aV
	}
	tw = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(tw-(b+12800)) < 131073 {
		goto aV
	}
	Fn935(m, b+12800)
	a = m.M
	tx = m.ExcPending
	if tx != 0 {
		goto a
	}
aV:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = c
	ty = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ty != 7 {
		goto bN
	}
	abv = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(abv) == 0 {
		goto bO
	}
bN:
	D8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = D8
	D9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = D9
	Fn2643(m, b+12784, b+10224, 87976, 1405016)
	a = m.M
	tz = m.ExcPending
	if tz != 0 {
		goto a
	}
	Ea = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = Ea
	Eb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = Eb
	Ec = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = Ec
	Ed = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = Ed
	Fn2643(m, b+12752, b+10208, 87904, 1405088)
	a = m.M
	tA = m.ExcPending
	if tA != 0 {
		goto a
	}
	sa = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	kf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	sb = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	kg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	if kg != 1 {
		goto bP
	}
	if kf != 1 {
		goto k
	}
	if base.F64_eq(sa, sb) != 0 {
		goto t
	}
k:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = base.F64_convert_i32_u(l1)
	fn = *(*int32)(unsafe.Add(a, _consts[2]))
	fo = fn + l1
	tC = 2
	*(*uint8)(unsafe.Add(a, uint32(fo)+2928)) = uint8(tC)
	*(*int64)(unsafe.Add(a, uint32(fo)+2920)) = 4607182418800017408
	d = fn
f:
	t0 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if t0 == 0 {
		goto bQ
	}
	kj = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = kj
	kk = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = kk
	Ff = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = Ff
	Fg = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = Fg
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = kj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = kk
	Fn1562(m, b+14848, b+9824, 88040, b+9808, 1424528, 1)
	a = m.M
	t1 = m.ExcPending
	if t1 != 0 {
		goto a
	}
	Fh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = Fh
	Fi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = Fi
	Fj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = Fj
	Fk = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = Fk
	Fn2643(m, b+14848, b+9792, 87784, 1424600)
	a = m.M
	t2 = m.ExcPending
	if t2 != 0 {
		goto a
	}
	ed = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = ed
	Fl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = Fl
	bL = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	if ed != 1 {
		goto bR
	}
	if base.F64_eq(bL, float64(16)) != 0 {
		goto aW
	}
	if base.F64_eq(bL, float64(0)) != 0 {
		goto aX
	}
	if base.F64_eq(bL, float64(1)) != 0 {
		goto aY
	}
	if base.F64_ne(bL, float64(3)) != 0 {
		goto u
	}
bS:
	XP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = XP
	XQ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = XQ
	XR = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = XR
	XS = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = XS
	Fn2643(m, b+14848, b+3104, 87856, 1445336)
	a = m.M
	B2 = m.ExcPending
	if B2 != 0 {
		goto a
	}
	q2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = q2
	q3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = q3
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = q3
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = q2
	Fn2643(m, b+14848, b+3088, 72688, 1445408)
	a = m.M
	B3 = m.ExcPending
	if B3 != 0 {
		goto a
	}
	q4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = q4
	q5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = q5
	XT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = XT
	XU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = XU
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = q5
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = q4
	Fn105(m, b+14848, l1, b+3072, b+3056)
	a = m.M
	B4 = m.ExcPending
	if B4 != 0 {
		goto a
	}
	B5 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if B5 != 7 {
		goto aZ
	}
	aeN = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(aeN) != 0 {
		goto aZ
	}
	ji = 72
	jj = int32(*(*uint8)(unsafe.Add(a, _consts[3])))
	jk = int32(*(*uint16)(unsafe.Add(a, uint32(jj<<1)+uint32(_consts[4]))))
	dY = jj * 12
	cK = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[5])))
	B6 = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[6])))
	if uint32(B6) <= uint32(cK) {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[5]))) = cK + jk
	B7 = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*uint8)(unsafe.Add(a, uint32(B7+int32(uint32(cK)>>4)))) = uint8(ji)
	bF = cK
bU:
	cL = d + bF
	*(*int64)(unsafe.Add(a, uint32(cL)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(cL)+4)) = bF + 16
	*(*int32)(unsafe.Add(a, uint32(cL))) = 0
	q6 = 4645515792190799872
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = q6
	q7 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = q7
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = q7
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = q6
	jl = b + 1520
	x = *(*float64)(unsafe.Add(a, uint32(jl)))
	q8 = *(*int64)(unsafe.Add(a, uint32(jl)+8))
	q9 = q8 + -1
	if 3 < uint64(q9) {
		goto v
	}
	switch base.I32_wrap_i64(q9) {
	default:
	case 1, 2:
		goto v
	case 3:
		goto bV
	}
	ra = base.I64_reinterpret_f64(x)
	if 18444492273895866367 < uint64(ra) {
		goto bW
	}
	rb = ra
bX:
	dg = rb
a0:
	Cb = 0
	Cc = *(*int32)(unsafe.Add(a, _consts[2]))
	jp = Cc + bF
	*(*int32)(unsafe.Add(a, uint32(jp))) = 1
	if dg == 0 {
		goto bY
	}
	rd = dg
bZ:
	*(*int64)(unsafe.Add(a, uint32(jp+Cb)+16)) = rd
	*(*int32)(unsafe.Add(a, uint32(cL))) = 1
	aD = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[86]))) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87]))) = aD
	re = 4645515792190799872
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[88]))) = re
	rf = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = rf
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = base.F64_convert_i32_u(bF)
	rg = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = rg
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = rf
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = re
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = rg
	XV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = XV
	Fn798(m, b+14848, b+1504, b+1488, b+1472, b+1456)
	a = m.M
	Cd = m.ExcPending
	if Cd != 0 {
		goto a
	}
	rh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = rh
	ri = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = ri
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = l
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = l
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = l
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = l
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = l
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = rh
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = ri
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = l
	Fn1015(m, b+11552, b+1440, b+1424, b+1408, b+1392)
	a = m.M
	Ce = m.ExcPending
	if Ce != 0 {
		goto a
	}
	XW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[98])))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = XW
	XX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[99])))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = XX
	Fn2530(m, b+1376)
	a = m.M
	Cf = m.ExcPending
	if Cf != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
b:
	m.G0 = b + 14864
	return
t:
	EL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = EL
	EM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = EM
	EN = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = EN
	EO = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[103]))) = EO
	Fn133(m, b+12352, l1, b+10160, b+10144)
	a = m.M
	tM = m.ExcPending
	if tM != 0 {
		goto a
	}
	ki = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[104])))
	if 1 < uint64(ki+-1) {
		goto b0
	}
	si = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[105])))
	sj = float64(0)
	if base.F64_gt(si, sj)|base.F64_lt(si, sj) != 1 {
		goto w
	}
a1:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = base.F64_convert_i32_u(l1)
	tV = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if tV != 9 {
		goto b1
	}
	E6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[106]))) = E6
	E7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107]))) = E7
	Fn1130(m, b+12720, b+10048)
	a = m.M
	tW = m.ExcPending
	if tW != 0 {
		goto a
	}
b2:
	Fc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	if Fc == 1 {
		fw = b + 12720
		goto b3
	}
	Fd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[108]))) = Fd
	Fe = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[109]))) = Fe
	Fn1032(m, b+14848, b+10032)
	a = m.M
	tY = m.ExcPending
	if tY != 0 {
		goto a
	}
	fw = b + 14848
b3:
	a4 = *(*float64)(unsafe.Add(a, uint32(fw)))
	if base.F64_lt(base.F64_abs(a4), float64(9.223372036854776e+18)) == 0 {
		goto b4
	}
	fy = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(a4))
b5:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = 2
	if fy&131072 != 0 {
		goto b6
	}
	eY = float64(0)
b7:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = eY
	fz = *(*int32)(unsafe.Add(a, _consts[2]))
	fA = fz + l1
	tZ = 2
	*(*uint8)(unsafe.Add(a, uint32(fA)+2928)) = uint8(tZ)
	*(*float64)(unsafe.Add(a, uint32(fA)+2920)) = eY
	d = fz
	goto f
bO:
	kh = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = kh
	eU = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = eU
	bi = *(*int32)(unsafe.Add(a, _consts[2]))
	aI = bi + l1
	tD = 2
	*(*uint8)(unsafe.Add(a, uint32(aI)+2928)) = uint8(tD)
	*(*int64)(unsafe.Add(a, uint32(aI)+2920)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = kh
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = eU
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(aI)+2048)))
	abw = *(*float64)(unsafe.Add(a, uint32(aI)+2040))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = abw
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = base.I64_extend_i32_u(dl) & 255
	if 1 < uint32((dl+-1)&255) {
		goto b8
	}
	sc = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	sd = float64(0)
	if base.F64_gt(sc, sd)|base.F64_lt(sc, sd) == 1 {
		goto a2
	}
x:
	ec = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = ec
	Ev = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = Ev
	if 1 < uint64(ec+-1) {
		goto b9
	}
	sg = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	sh = float64(0)
	if base.F64_gt(sg, sh)|base.F64_lt(sg, sh) == 1 {
		goto a3
	}
	d = bi
	goto f
bP:
	fl = base.I32_wrap_i64(kf)
	fm = base.I32_wrap_i64(kg)
	if fm&-129 != 67 {
		goto ca
	}
	if fl&-129 == 67 {
		goto cb
	}
ca:
	if fm != fl {
		goto k
	}
	if base.I32_trunc_sat_f64_u(sa) != base.I32_trunc_sat_f64_u(sb) {
		goto k
	}
	goto t
cb:
	Ee = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[110]))) = Ee
	Ef = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[111]))) = Ef
	Eg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[112]))) = Eg
	Eh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[113]))) = Eh
	tB = Fn2625(m, b+10192, b+10176)
	a = m.M
	if tB != 0 {
		goto t
	}
	goto k
a2:
	tF = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if tF != 9 {
		goto cc
	}
	Ek = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[114]))) = Ek
	El = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[115]))) = El
	Fn1130(m, b+14848, b+9936)
	a = m.M
	tG = m.ExcPending
	if tG != 0 {
		goto a
	}
	Em = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = Em
	En = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = En
cd:
	Es = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	if Es == 1 {
		fp = b + 12736
		goto ce
	}
	Et = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116]))) = Et
	Eu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[117]))) = Eu
	Fn1032(m, b+14848, b+9920)
	a = m.M
	tI = m.ExcPending
	if tI != 0 {
		goto a
	}
	fp = b + 14848
ce:
	a2 = *(*float64)(unsafe.Add(a, uint32(fp)))
	if base.F64_lt(base.F64_abs(a2), float64(9.223372036854776e+18)) == 0 {
		goto cf
	}
	fr = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(a2))
cg:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = base.F64_convert_i32_u(int32(uint32(fr)>>20) & 1)
	goto x
b8:
	if dl&255 == 0 {
		goto x
	}
	Ei = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118]))) = Ei
	Ej = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119]))) = Ej
	tE = Fn2518(m, b+9968)
	a = m.M
	if tE == 0 {
		goto x
	}
	goto a2
cc:
	Eo = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120]))) = Eo
	Ep = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121]))) = Ep
	Fn2643(m, b+14848, b+9952, 32800, 1424384)
	a = m.M
	tH = m.ExcPending
	if tH != 0 {
		goto a
	}
	Eq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = Eq
	Er = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = Er
	goto cd
cf:
	if 9218868437227405311 < base.I64_reinterpret_f64(a2)&9223372036854775807 {
		fq = 0
		goto ch
	}
	se = float64(4.294967296e+09)
	eV = base.F64_copysign(base.F64_sub(a2, base.F64_mul(base.F64_trunc(base.F64_mul(a2, float64(2.3283064365386963e-10))), se)), a2)
	if base.F64_lt(eV, float64(0)) != 0 {
		goto ci
	}
	sf = eV
cj:
	fq = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(sf))
ch:
	fr = fq
	goto cg
ci:
	sf = base.F64_add(eV, se)
	goto cj
a3:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = eU
	Ey = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = Ey
	Ez = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = Ez
	EA = int64(*(*uint8)(unsafe.Add(a, uint32(aI)+1840)))
	abx = *(*float64)(unsafe.Add(a, uint32(aI)+1832))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = abx
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = EA
	EB = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122]))) = EB
	EC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123]))) = EC
	Fn2643(m, b+12672, b+9888, 30856, 1424456)
	a = m.M
	tK = m.ExcPending
	if tK != 0 {
		goto a
	}
	ED = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124]))) = ED
	EE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[125]))) = EE
	EF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[126]))) = EF
	EG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[127]))) = EG
	EH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[128]))) = EH
	EI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[129]))) = EI
	Fn279(m, b+14848, l1, b+9872, b+9856, b+9840)
	a = m.M
	tL = m.ExcPending
	if tL != 0 {
		goto a
	}
	EJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = EJ
	EK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = EK
	d = bi
	goto f
b9:
	if ec == 0 {
		d = bi
		goto f
	}
	Ew = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[130]))) = Ew
	Ex = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[131]))) = Ex
	tJ = Fn2518(m, b+9904)
	a = m.M
	if tJ == 0 {
		d = bi
		goto f
	}
	goto a3
w:
	tO = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if tO != 9 {
		goto ck
	}
	ER = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[132]))) = ER
	ES = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[133]))) = ES
	Fn1130(m, b+12736, b+10096)
	a = m.M
	tP = m.ExcPending
	if tP != 0 {
		goto a
	}
cl:
	EX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	if EX == 1 {
		fs = b + 12736
		goto cm
	}
	EY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[134]))) = EY
	EZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[135]))) = EZ
	Fn1032(m, b+14848, b+10080)
	a = m.M
	tR = m.ExcPending
	if tR != 0 {
		goto a
	}
	fs = b + 14848
cm:
	a3 = *(*float64)(unsafe.Add(a, uint32(fs)))
	if base.F64_lt(base.F64_abs(a3), float64(9.223372036854776e+18)) == 0 {
		goto cn
	}
	fu = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(a3))
co:
	if fu&128 != 0 {
		goto a1
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = base.F64_convert_i32_u(l1)
	tS = *(*int32)(unsafe.Add(a, _consts[2]))
	fv = tS + l1
	tT = 2
	*(*uint8)(unsafe.Add(a, uint32(fv)+2928)) = uint8(tT)
	*(*int64)(unsafe.Add(a, uint32(fv)+2920)) = 0
	E0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[136]))) = E0
	E1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[137]))) = E1
	E2 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[138]))) = E2
	E3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[139]))) = E3
	E4 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[140]))) = E4
	E5 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[141]))) = E5
	Fn70(m, l0, l1, b+10016, b+10000, b+9984)
	a = m.M
	tU = m.ExcPending
	if tU != 0 {
		goto a
	}
	goto b
b0:
	if ki == 0 {
		goto w
	}
	EP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[104])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[142]))) = EP
	EQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[105])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143]))) = EQ
	tN = Fn2518(m, b+10128)
	a = m.M
	if tN != 0 {
		goto a1
	}
	goto w
ck:
	ET = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[144]))) = ET
	EU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[145]))) = EU
	Fn2643(m, b+14848, b+10112, 32800, 1405304)
	a = m.M
	tQ = m.ExcPending
	if tQ != 0 {
		goto a
	}
	EV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = EV
	EW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = EW
	goto cl
cn:
	if 9218868437227405311 < base.I64_reinterpret_f64(a3)&9223372036854775807 {
		ft = 0
		goto cp
	}
	sk = float64(4.294967296e+09)
	eW = base.F64_copysign(base.F64_sub(a3, base.F64_mul(base.F64_trunc(base.F64_mul(a3, float64(2.3283064365386963e-10))), sk)), a3)
	if base.F64_lt(eW, float64(0)) != 0 {
		goto cq
	}
	sl = eW
cr:
	ft = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(sl))
cp:
	fu = ft
	goto co
cq:
	sl = base.F64_add(eW, sk)
	goto cr
b1:
	E8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[146]))) = E8
	E9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[147]))) = E9
	Fn2643(m, b+14848, b+10064, 32800, 1424312)
	a = m.M
	tX = m.ExcPending
	if tX != 0 {
		goto a
	}
	Fa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = Fa
	Fb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = Fb
	goto b2
b4:
	if 9218868437227405311 < base.I64_reinterpret_f64(a4)&9223372036854775807 {
		fx = 0
		goto cs
	}
	sm = float64(4.294967296e+09)
	eX = base.F64_copysign(base.F64_sub(a4, base.F64_mul(base.F64_trunc(base.F64_mul(a4, float64(2.3283064365386963e-10))), sm)), a4)
	if base.F64_lt(eX, float64(0)) != 0 {
		goto ct
	}
	sn = eX
cu:
	fx = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(sn))
cs:
	fy = fx
	goto b5
ct:
	sn = base.F64_add(eX, sm)
	goto cu
b6:
	eY = float64(1)
	goto b7
cv:
	Fn2532(m, 42, 67560)
	a = m.M
	B1 = m.ExcPending
	if B1 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	XN = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = XN
	XO = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = XO
	goto b
y:
	BY = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if BY == 0 {
		goto cv
	}
	qY = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[148]))) = qY
	qZ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[149]))) = qZ
	Xz = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	XA = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = qZ
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = qY
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = XA
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = Xz
	Fn1562(m, b+14848, b+96, 87784, b+80, 1440368, 1)
	a = m.M
	BZ = m.ExcPending
	if BZ != 0 {
		goto a
	}
	XB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = XB
	XC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = XC
	q0 = 7
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = q0
	q1 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = q1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150]))) = q0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151]))) = q1
	XD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = XD
	XE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = XE
	XF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = XF
	XG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = XG
	XH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = XH
	XI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = XI
	XJ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = XJ
	XK = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = XK
	Fn788(m, b+14848, l1, b+64, b+48, b+32, b+16, b)
	a = m.M
	B0 = m.ExcPending
	if B0 != 0 {
		goto a
	}
	XL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = XL
	XM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(l3))) = XM
	goto g
cw:
	Fn2532(m, 42, 67560)
	a = m.M
	BX = m.ExcPending
	if BX != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
cx:
	Fn2532(m, 42, 67560)
	a = m.M
	BW = m.ExcPending
	if BW != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	BB = 0
	BC = *(*int32)(unsafe.Add(a, _consts[152]))
	iY = Fn2512(m, BB, 6)
	a = m.M
	BD = *(*int32)(unsafe.Add(a, _consts[2]))
	iZ = iY + BD
	*(*int32)(unsafe.Add(a, uint32(iZ)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(iZ))) = BC + 147
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = base.F64_convert_i32_u(iY)
	qv = 6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = qv
	aB = 0
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[153]))) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[154]))) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[155]))) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[156]))) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = qv
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aB
	Xk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = Xk
	Xl = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = Xl
	Xm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = Xm
	Fn585(m, b+14848, b+544, l1, b+528, b+512, b+496)
	a = m.M
	BE = m.ExcPending
	if BE != 0 {
		goto a
	}
	eK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = eK
	Xn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = Xn
	if 1 < uint64(eK+-1) {
		goto cy
	}
	tj = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	tk = float64(0)
	if base.F64_gt(tj, tk)|base.F64_lt(tj, tk) != 1 {
		goto z
	}
a4:
	Xs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = Xs
	Xt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(l3))) = Xt
	i0 = 72
	i1 = int32(*(*uint8)(unsafe.Add(a, _consts[157])))
	i2 = int32(*(*uint16)(unsafe.Add(a, uint32(i1<<1)+uint32(_consts[4]))))
	dU = i1 * 12
	cI = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[5])))
	BG = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[6])))
	if uint32(BG) <= uint32(cI) {
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[5]))) = cI + i2
	BH = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*uint8)(unsafe.Add(a, uint32(BH+int32(uint32(cI)>>4)))) = uint8(i0)
	aG = cI
cA:
	cJ = d + aG
	qw = 3
	*(*int64)(unsafe.Add(a, uint32(cJ)+8)) = qw
	*(*int32)(unsafe.Add(a, uint32(cJ)+4)) = aG + 16
	*(*int32)(unsafe.Add(a, uint32(cJ))) = 0
	qx = 4644090825121202176
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158]))) = qx
	qy = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[159]))) = qy
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = qy
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = qx
	i3 = b + 464
	u = *(*float64)(unsafe.Add(a, uint32(i3)))
	qz = *(*int64)(unsafe.Add(a, uint32(i3)+8))
	qA = qz + -1
	if uint64(qw) < uint64(qA) {
		goto A
	}
	switch base.I32_wrap_i64(qA) {
	default:
	case 1, 2:
		goto A
	case 3:
		goto cB
	}
	qB = base.I64_reinterpret_f64(u)
	if 18444492273895866367 < uint64(qB) {
		goto cC
	}
	qC = qB
cD:
	dd = qC
a5:
	BL = 0
	BM = *(*int32)(unsafe.Add(a, _consts[2]))
	i7 = BM + aG
	*(*int32)(unsafe.Add(a, uint32(i7))) = 1
	if dd == 0 {
		goto cE
	}
	qE = dd
cF:
	*(*int64)(unsafe.Add(a, uint32(i7+BL)+16)) = qE
	Xu = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = Xu
	Xv = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = Xv
	i8 = b + 448
	v = *(*float64)(unsafe.Add(a, uint32(i8)))
	qF = *(*int64)(unsafe.Add(a, uint32(i8)+8))
	qG = qF + -1
	if 3 < uint64(qG) {
		goto B
	}
	switch base.I32_wrap_i64(qG) {
	default:
	case 1, 2:
		goto B
	case 3:
		goto cG
	}
	qH = base.I64_reinterpret_f64(v)
	if 18444492273895866367 < uint64(qH) {
		goto cH
	}
	qI = qH
cI:
	de = qI
a6:
	BP = *(*int32)(unsafe.Add(a, _consts[2]))
	jc = BP + aG
	*(*int32)(unsafe.Add(a, uint32(jc))) = 2
	if de == 0 {
		goto cJ
	}
	qK = de
cK:
	*(*int64)(unsafe.Add(a, uint32(jc+8)+16)) = qK
	qL = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[160]))) = qL
	qM = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[161]))) = qM
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = qM
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = qL
	jd = b + 432
	w = *(*float64)(unsafe.Add(a, uint32(jd)))
	qN = *(*int64)(unsafe.Add(a, uint32(jd)+8))
	qO = qN + -1
	if 3 < uint64(qO) {
		goto C
	}
	switch base.I32_wrap_i64(qO) {
	default:
	case 1, 2:
		goto C
	case 3:
		goto cL
	}
	qP = base.I64_reinterpret_f64(w)
	if 18444492273895866367 < uint64(qP) {
		goto cM
	}
	qQ = qP
cN:
	df = qQ
a7:
	BS = *(*int32)(unsafe.Add(a, _consts[2]))
	jh = BS + aG
	*(*int32)(unsafe.Add(a, uint32(jh))) = 3
	if df == 0 {
		goto cO
	}
	qS = df
cP:
	*(*int64)(unsafe.Add(a, uint32(jh+16)+16)) = qS
	*(*int32)(unsafe.Add(a, uint32(cJ))) = 3
	aC = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[162]))) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[163]))) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[164]))) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[165]))) = aC
	qT = 4644090825121202176
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[166]))) = qT
	qU = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[167]))) = qU
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[168]))) = base.F64_convert_i32_u(aG)
	qV = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[169]))) = qV
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = qU
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = qT
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = qV
	Xw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[168])))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = Xw
	Fn798(m, b+14848, b+416, b+400, b+384, b+368)
	a = m.M
	BT = m.ExcPending
	if BT != 0 {
		goto a
	}
	qW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = qW
	qX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = qX
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[170]))) = k
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[171]))) = k
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[172]))) = k
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[173]))) = k
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[174]))) = k
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[175]))) = k
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = qW
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = qX
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = k
	Fn1015(m, b+11696, b+352, b+336, b+320, b+304)
	a = m.M
	BU = m.ExcPending
	if BU != 0 {
		goto a
	}
	Xx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[176])))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = Xx
	Xy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[177])))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = Xy
	Fn2530(m, b+288)
	a = m.M
	BV = m.ExcPending
	if BV != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	Wq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = Wq
	Wr = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = Wr
	Fn2643(m, b+14848, b+992, 68240, 1440944)
	a = m.M
	Bk = m.ExcPending
	if Bk != 0 {
		goto a
	}
	qg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = qg
	dc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = dc
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = dc
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = qg
	ff = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = ff
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = 37
	aV = d + l1
	fg = *(*float64)(unsafe.Add(a, uint32(aV)+296))
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(aV)+304)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = base.I64_extend_i32_u(cF)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = fg
	tg = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	if dc != 1 {
		goto cQ
	}
	if cF != 1 {
		goto h
	}
	if base.F64_ne(tg, fg) != 0 {
		goto h
	}
a8:
	Bm = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Bm == 0 {
		goto cR
	}
	qh = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[178]))) = qh
	qi = 4622382067542392832
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[179]))) = qi
	Ww = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	Wx = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = qi
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = qh
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = Wx
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = Ww
	Fn1562(m, b+14848, b+944, 87784, b+928, 1441016, 1)
	a = m.M
	Bn = m.ExcPending
	if Bn != 0 {
		goto a
	}
	Wy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = Wy
	Wz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = Wz
	qj = 7
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = qj
	qk = 0
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = qk
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[180]))) = qj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[181]))) = qk
	WA = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = WA
	WB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = WB
	WC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = WC
	WD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = WD
	WE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = WE
	WF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = WF
	WG = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = WG
	WH = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = WH
	Fn786(m, b+14848, l1, b+912, b+896, b+880, b+864, b+848)
	a = m.M
	Bo = m.ExcPending
	if Bo != 0 {
		goto a
	}
	WI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = WI
	WJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(l3))) = WJ
	goto g
cS:
	Fn2532(m, 42, 67560)
	a = m.M
	Bj = m.ExcPending
	if Bj != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a9:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
l:
	Wo = *(*int64)(unsafe.Add(a, uint32(bE)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = Wo
	Wp = *(*int64)(unsafe.Add(a, uint32(bE)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = Wp
	goto a9
E:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = base.F64_convert_i32_u(l1)
	cE = d + l1
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(cE)+2048)))
	aeK = *(*float64)(unsafe.Add(a, uint32(cE)+2040))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = aeK
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = base.I64_extend_i32_u(dT) & 255
	if 1 < uint32((dT+-1)&255) {
		goto cT
	}
	te = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	tf = float64(0)
	if base.F64_gt(te, tf)|base.F64_lt(te, tf) != 1 {
		goto F
	}
	bE = b + 12672
	goto l
m:
	Vt = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = Vt
	Vu = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = Vu
	Vv = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = Vv
	Vw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = Vw
	Vx = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[182]))) = Vx
	Vy = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[183]))) = Vy
	Fn2643(m, b+14848, b+8912, 87904, 1451384)
	a = m.M
	A0 = m.ExcPending
	if A0 != 0 {
		goto a
	}
	pY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = pY
	pZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = pZ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[184]))) = pZ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[185]))) = pY
	Fn2643(m, b+14848, b+8896, 69488, 1451456)
	a = m.M
	A1 = m.ExcPending
	if A1 != 0 {
		goto a
	}
	p0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = p0
	p1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = p1
	Vz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	VA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[186]))) = p0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[187]))) = p1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[188]))) = VA
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[189]))) = Vz
	VB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[190]))) = VB
	VC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[191]))) = VC
	VD = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192]))) = VD
	VE = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[193]))) = VE
	Fn131(m, b+14848, l1, b+8880, b+8864, b+8848, b+8832)
	a = m.M
	A2 = m.ExcPending
	if A2 != 0 {
		goto a
	}
	VF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[194]))) = VF
	VG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[195]))) = VG
	VH = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[196]))) = VH
	VI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[197]))) = VI
	Fn137(m, b+14848, l1, b+8816, b+8800)
	a = m.M
	A3 = m.ExcPending
	if A3 != 0 {
		goto a
	}
	p2 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[198]))) = p2
	p3 = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[199]))) = p3
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[200]))) = p2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[201]))) = p3
	VJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[202]))) = VJ
	VK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[203]))) = VK
	A4 = m.G0
	as = A4 - 32
	m.G0 = as
	p4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[201])))
	if p4 != 1 {
		goto cU
	}
	VL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[203])))
	aeG = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[200])))
	aeH = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[202])))
	bD = base.B2i32(VL == 1) & base.F64_eq(aeG, aeH)
G:
	m.G0 = as + 32
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = base.F64_convert_i32_s(bD)
	if bD == 0 {
		goto cV
	}
	A6 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if A6 == 0 {
		goto cW
	}
	p5 = 4674740811257085952
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[204]))) = p5
	p6 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[205]))) = p6
	VQ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[206]))) = VQ
	VR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[207]))) = VR
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[208]))) = p5
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[209]))) = p6
	Fn1170(m, b+14848, b+8752, b+8736, -1554927784)
	a = m.M
	A7 = m.ExcPending
	if A7 != 0 {
		goto a
	}
	p7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = p7
	VS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = VS
	if p7 == 1 {
		iS = b + 12384
		goto cX
	}
	VT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[210]))) = VT
	VU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[211]))) = VU
	Fn1032(m, b+11136, b+8720)
	a = m.M
	A8 = m.ExcPending
	if A8 != 0 {
		goto a
	}
	iS = b + 11136
cX:
	be = *(*float64)(unsafe.Add(a, uint32(iS)))
	if base.F64_lt(base.F64_abs(be), float64(9.223372036854776e+18)) == 0 {
		goto cY
	}
	iU = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(be))
cZ:
	p8 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[212]))) = p8
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[213]))) = base.F64_convert_i32_s(iU | 4194304)
	VV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[214]))) = VV
	VW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[215]))) = VW
	VX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[213])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[216]))) = VX
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[217]))) = p8
	Fn1562(m, b+14848, b+8704, 32800, b+8688, 1451528, 1)
	a = m.M
	A9 = m.ExcPending
	if A9 != 0 {
		goto a
	}
	p9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = p9
	qa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = qa
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = qa
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = p9
cV:
	VY = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[218]))) = VY
	VZ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[219]))) = VZ
	Fn2643(m, b+14848, b+8672, 87840, 1451600)
	a = m.M
	Ba = m.ExcPending
	if Ba != 0 {
		goto a
	}
	qb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = qb
	qc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = qc
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = qb
	*(*int64)(unsafe.Add(a, uint32(l0))) = qc
	goto b
H:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = eJ
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = fd
	goto m
ba:
	AW = 0
	iN = *(*int32)(unsafe.Add(a, _consts[220]))
	if iN == AW {
		goto bb
	}
	if uint32(l1) < uint32(iN) {
		goto c0
	}
	AX = *(*int32)(unsafe.Add(a, _consts[221]))
	iO = int32(uint32(l1) >> 5)
	iP = AX + iO&134217472 + iO&224
	Vr = *(*int64)(unsafe.Add(a, uint32(iP)))
	Vs = *(*int64)(unsafe.Add(a, uint32(iP)+16))
	if Vr&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(Vs^-1) == 0 {
		goto bb
	}
c0:
	AY = *(*int32)(unsafe.Add(a, _consts[222]))
	AZ = 1
	*(*uint8)(unsafe.Add(a, uint32(AY+int32(uint32(l1)>>9)))) = uint8(AZ)
bb:
	fd = tb
	eJ = pX
	goto H
I:
	*(*uint8)(unsafe.Add(a, uint32(g)+2064)) = uint8(bn)
	*(*float64)(unsafe.Add(a, uint32(g)+2056)) = bM
	if uint32(bn&255) < 3 {
		fd = bM
		eJ = ez
		goto H
	}
	tb = bM
	pX = ez
	goto ba
c1:
	Fn2532(m, 42, 67560)
	a = m.M
	AV = m.ExcPending
	if AV != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c2:
	Fn2532(m, 42, 67560)
	a = m.M
	AU = m.ExcPending
	if AU != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	UR = *(*int64)(unsafe.Add(a, uint32(aU)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = UR
	US = *(*int64)(unsafe.Add(a, uint32(aU)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = US
	UT = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[223]))) = UT
	UU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[224]))) = UU
	Fn2643(m, b+14848, b+7952, 87936, 1454912)
	a = m.M
	AM = m.ExcPending
	if AM != 0 {
		goto a
	}
	pO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = pO
	pP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = pP
	pQ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[225]))) = pQ
	pR = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[226]))) = pR
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[227]))) = pQ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[228]))) = pR
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[229]))) = pP
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[230]))) = pO
	AN = m.G0
	ar = AN - 32
	m.G0 = ar
	pS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[228])))
	if pS != 1 {
		goto c3
	}
	UV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[230])))
	aeA = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[227])))
	aeB = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[229])))
	bC = base.B2i32(UV == 1) & base.F64_eq(aeA, aeB)
J:
	m.G0 = ar + 32
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = 2
	if bC != 0 {
		goto c4
	}
	s9 = float64(1)
c5:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = s9
	if bC != 0 {
		goto c6
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = 37
	ta = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = ta
	da = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = da
	db = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = db
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[233]))) = db
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[234]))) = da
	cD = d + l1
	pT = int64(*(*uint8)(unsafe.Add(a, uint32(cD)+3504)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = pT
	aeE = *(*float64)(unsafe.Add(a, uint32(cD)+3496))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = aeE
	U0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = U0
	U1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = U1
	U2 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[237]))) = U2
	U3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[238]))) = U3
	U4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[239]))) = U4
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[240]))) = pT
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[241]))) = da
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[242]))) = db
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[243]))) = db
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[244]))) = da
	U5 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[245]))) = U5
	U6 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[246]))) = U6
	Fn125(m, b+12640, l1, b+7904, b+7888, b+7872, b+7856, b+7840, b+7824)
	a = m.M
	AP = m.ExcPending
	if AP != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = ta
	pU = int64(*(*uint8)(unsafe.Add(a, uint32(cD)+448)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = pU
	aeF = *(*float64)(unsafe.Add(a, uint32(cD)+440))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = aeF
	if pU == 0 {
		goto c1
	}
	U7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[247]))) = U7
	U8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[248]))) = U8
	U9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[249]))) = U9
	Va = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[250]))) = Va
	Fn1562(m, b+14848, b+7808, 69528, b+7792, 1455416, 1)
	a = m.M
	AQ = m.ExcPending
	if AQ != 0 {
		goto a
	}
	Vb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = Vb
	Vc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = Vc
c6:
	Vd = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[251]))) = Vd
	Ve = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[252]))) = Ve
	Vf = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[253]))) = Vf
	Vg = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[254]))) = Vg
	Fn137(m, b+14848, l1, b+7776, b+7760)
	a = m.M
	AR = m.ExcPending
	if AR != 0 {
		goto a
	}
	Vh = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[255]))) = Vh
	Vi = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[256]))) = Vi
	Vj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[257]))) = Vj
	Vk = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[258]))) = Vk
	Vl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[259]))) = Vl
	Vm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[260]))) = Vm
	Vn = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[261]))) = Vn
	Vo = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[262]))) = Vo
	Fn131(m, b+14848, l1, b+7744, b+7728, b+7712, b+7696)
	a = m.M
	AS = m.ExcPending
	if AS != 0 {
		goto a
	}
	Vp = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[263]))) = Vp
	Vq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[264]))) = Vq
	Fn2643(m, b+14848, b+7680, 87840, 1455488)
	a = m.M
	AT = m.ExcPending
	if AT != 0 {
		goto a
	}
	pV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = pV
	pW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = pW
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = pV
	*(*int64)(unsafe.Add(a, uint32(l0))) = pW
	goto b
K:
	pG = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[265]))) = pG
	pH = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[266]))) = pH
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[267]))) = pH
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[268]))) = pG
	Ut = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[269]))) = Ut
	Uu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[270]))) = Uu
	AE = m.G0
	aq = AE - 32
	m.G0 = aq
	pI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[268])))
	if pI != 1 {
		goto c7
	}
	Uv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[270])))
	aew = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[267])))
	aex = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[269])))
	bB = base.B2i32(Uv == 1) & base.F64_eq(aew, aex)
L:
	m.G0 = aq + 32
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = 2
	if bB != 0 {
		goto c8
	}
	s4 = float64(1)
c9:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = s4
	if bB != 0 {
		goto da
	}
	UA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[271]))) = UA
	UB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[272]))) = UB
	UC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[273]))) = UC
	UD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[274]))) = UD
	Fn211(m, b+14848, b+8080, b+8064)
	a = m.M
	AG = m.ExcPending
	if AG != 0 {
		goto a
	}
	UE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = UE
	UF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = UF
da:
	eI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = eI
	UG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = UG
	if 1 < uint64(eI+-1) {
		goto db
	}
	s5 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	s6 = float64(0)
	if base.F64_gt(s5, s6)|base.F64_lt(s5, s6) == 1 {
		goto bc
	}
	aU = b + 12736
	goto i
dc:
	Fn2532(m, 42, 67560)
	a = m.M
	AD = m.ExcPending
	if AD != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
dd:
	Fn2532(m, 42, 67560)
	a = m.M
	AC = m.ExcPending
	if AC != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
de:
	Fn2532(m, 42, 67560)
	a = m.M
	AB = m.ExcPending
	if AB != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
df:
	Fn2532(m, 42, 67560)
	a = m.M
	AA = m.ExcPending
	if AA != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
dg:
	Fn2532(m, 42, 67560)
	a = m.M
	Az = m.ExcPending
	if Az != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
dh:
	Fn2532(m, 42, 67560)
	a = m.M
	Ay = m.ExcPending
	if Ay != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
di:
	Fn2532(m, 42, 67560)
	a = m.M
	Ax = m.ExcPending
	if Ax != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
dj:
	Fn2532(m, 42, 67560)
	a = m.M
	Aw = m.ExcPending
	if Aw != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
dk:
	Fn2532(m, 42, 67560)
	a = m.M
	Av = m.ExcPending
	if Av != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
dl:
	Fn2532(m, 42, 67560)
	a = m.M
	Au = m.ExcPending
	if Au != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
dm:
	Fn2532(m, 42, 67560)
	a = m.M
	At = m.ExcPending
	if At != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
dn:
	Fn2532(m, 42, 67560)
	a = m.M
	As = m.ExcPending
	if As != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
do:
	Fn2532(m, 42, 67560)
	a = m.M
	Ar = m.ExcPending
	if Ar != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
dp:
	Fn2532(m, 42, 67560)
	a = m.M
	Aq = m.ExcPending
	if Aq != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
dq:
	Fn2532(m, 42, 67560)
	a = m.M
	Ap = m.ExcPending
	if Ap != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
dr:
	Fn2532(m, 42, 67560)
	a = m.M
	Ao = m.ExcPending
	if Ao != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ds:
	Fn2532(m, 42, 67560)
	a = m.M
	An = m.ExcPending
	if An != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
dt:
	Fn2532(m, 42, 67560)
	a = m.M
	Am = m.ExcPending
	if Am != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bQ:
	Fn2532(m, 42, 67560)
	a = m.M
	Al = m.ExcPending
	if Al != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aX:
	Ub = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = Ub
	Uc = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = Uc
	Ud = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = Ud
	Ue = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = Ue
	Uf = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = Uf
	Ug = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = Ug
	Fn2643(m, b+14848, b+1216, 68448, 1445048)
	a = m.M
	Ai = m.ExcPending
	if Ai != 0 {
		goto a
	}
	pE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = pE
	pF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = pF
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = pF
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = pE
	Uh = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = Uh
	Ui = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = Ui
	Fn2643(m, b+12704, b+1200, 87904, 1445120)
	a = m.M
	Aj = m.ExcPending
	if Aj != 0 {
		goto a
	}
	Uj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = Uj
	Uk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = Uk
	Ul = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = Ul
	Um = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = Um
	Un = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = Un
	Uo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = Uo
	Up = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = Up
	Uq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = Uq
	Ur = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = Ur
	Us = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = Us
	Fn788(m, l0, l1, b+1184, b+1168, b+1152, b+1136, b+1120)
	a = m.M
	Ak = m.ExcPending
	if Ak != 0 {
		goto a
	}
	goto b
du:
	T2 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = T2
	T3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = T3
	Fn2643(m, b+14848, b+3296, 87784, 1463408)
	a = m.M
	z4 = m.ExcPending
	if z4 != 0 {
		goto a
	}
	T4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = T4
	T5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = T5
	is = 72
	it = int32(*(*uint8)(unsafe.Add(a, _consts[3])))
	iu = int32(*(*uint16)(unsafe.Add(a, uint32(it<<1)+uint32(_consts[4]))))
	dQ = it * 12
	cB = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[5])))
	z5 = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[6])))
	if uint32(z5) <= uint32(cB) {
		goto dv
	}
	*(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[5]))) = cB + iu
	z6 = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*uint8)(unsafe.Add(a, uint32(z6+int32(uint32(cB)>>4)))) = uint8(is)
	aT = cB
dw:
	cC = d + aT
	*(*int64)(unsafe.Add(a, uint32(cC)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(cC)+4)) = aT + 16
	*(*int32)(unsafe.Add(a, uint32(cC))) = 0
	pl = 4639692778610098176
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[275]))) = pl
	pm = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[276]))) = pm
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = pm
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = pl
	iv = b + 3280
	s = *(*float64)(unsafe.Add(a, uint32(iv)))
	pn = *(*int64)(unsafe.Add(a, uint32(iv)+8))
	po = pn + -1
	if 3 < uint64(po) {
		goto M
	}
	switch base.I32_wrap_i64(po) {
	default:
	case 1, 2:
		goto M
	case 3:
		goto dx
	}
	pp = base.I64_reinterpret_f64(s)
	if 18444492273895866367 < uint64(pp) {
		goto dy
	}
	pq = pp
dz:
	c8 = pq
bd:
	Aa = 0
	Ab = *(*int32)(unsafe.Add(a, _consts[2]))
	iz = Ab + aT
	*(*int32)(unsafe.Add(a, uint32(iz))) = 1
	if c8 == 0 {
		goto dA
	}
	ps = c8
dB:
	*(*int64)(unsafe.Add(a, uint32(iz+Aa)+16)) = ps
	T6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = T6
	T7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = T7
	iA = b + 3264
	t = *(*float64)(unsafe.Add(a, uint32(iA)))
	pt = *(*int64)(unsafe.Add(a, uint32(iA)+8))
	pu = pt + -1
	if 3 < uint64(pu) {
		goto N
	}
	switch base.I32_wrap_i64(pu) {
	default:
	case 1, 2:
		goto N
	case 3:
		goto dC
	}
	pv = base.I64_reinterpret_f64(t)
	if 18444492273895866367 < uint64(pv) {
		goto dD
	}
	pw = pv
dE:
	c9 = pw
be:
	Ae = *(*int32)(unsafe.Add(a, _consts[2]))
	iE = Ae + aT
	*(*int32)(unsafe.Add(a, uint32(iE))) = 2
	if c9 == 0 {
		goto dF
	}
	py = c9
dG:
	*(*int64)(unsafe.Add(a, uint32(iE+8)+16)) = py
	*(*int32)(unsafe.Add(a, uint32(cC))) = 2
	aA = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[277]))) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[278]))) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[279]))) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[280]))) = aA
	pz = 4639692778610098176
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[281]))) = pz
	pA = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[282]))) = pA
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[283]))) = base.F64_convert_i32_u(aT)
	pB = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[284]))) = pB
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = pA
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = pz
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = pB
	T8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[283])))
	*(*int64)(unsafe.Add(a, uint32(b)+3200)) = T8
	Fn798(m, b+14848, b+3248, b+3232, b+3216, b+3200)
	a = m.M
	Af = m.ExcPending
	if Af != 0 {
		goto a
	}
	pC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = pC
	pD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = pD
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[285]))) = j
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[286]))) = j
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[287]))) = j
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[288]))) = j
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[289]))) = j
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[290]))) = j
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = pC
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = pD
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = j
	Fn1015(m, b+10288, b+3184, b+3168, b+3152, b+3136)
	a = m.M
	Ag = m.ExcPending
	if Ag != 0 {
		goto a
	}
	T9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[291])))
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = T9
	Ua = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[292])))
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = Ua
	Fn2530(m, b+3120)
	a = m.M
	Ah = m.ExcPending
	if Ah != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
dH:
	Sx = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+4000)) = Sx
	Sy = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+4008)) = Sy
	Fn2643(m, b+14848, b+4000, 87856, 1462472)
	a = m.M
	zh = m.ExcPending
	if zh != 0 {
		goto a
	}
	oJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = oJ
	oK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = oK
	oL = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[293]))) = oL
	oM = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[294]))) = oM
	*(*int64)(unsafe.Add(a, uint32(b)+3984)) = oL
	*(*int64)(unsafe.Add(a, uint32(b)+3992)) = oM
	*(*int64)(unsafe.Add(a, uint32(b)+3968)) = oK
	*(*int64)(unsafe.Add(a, uint32(b)+3976)) = oJ
	bv = b + 3984
	aO = b + 3968
	zi = m.G0
	al = zi - 32
	m.G0 = al
	oN = *(*int64)(unsafe.Add(a, uint32(bv)+8))
	if oN != 1 {
		goto dI
	}
	Sz = *(*int64)(unsafe.Add(a, uint32(aO)+8))
	aed = *(*float64)(unsafe.Add(a, uint32(bv)))
	aee = *(*float64)(unsafe.Add(a, uint32(aO)))
	bw = base.B2i32(Sz == 1) & base.F64_eq(aed, aee)
O:
	m.G0 = al + 32
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = base.F64_convert_i32_s(bw)
	if bw == 0 {
		goto dJ
	}
	SE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = SE
	SF = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = SF
	zk = 4
	h3 = int32(*(*uint8)(unsafe.Add(a, _consts[8])))
	h4 = int32(*(*uint16)(unsafe.Add(a, uint32(h3<<1)+uint32(_consts[4]))))
	dJ = h3 * 12
	cv = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[5])))
	zl = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[6])))
	if uint32(zl) <= uint32(cv) {
		goto dK
	}
	*(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[5]))) = cv + h4
	zm = *(*int32)(unsafe.Add(a, _consts[7]))
	zn = 7
	*(*uint8)(unsafe.Add(a, uint32(zm+int32(uint32(cv)>>4)))) = uint8(zn)
	cw = cv
dL:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = base.F64_convert_i32_u(cw)
	zp = 0
	zq = *(*int32)(unsafe.Add(a, _consts[2]))
	cx = zq + cw
	*(*uint16)(unsafe.Add(a, uint32(cx)+2)) = uint16(zk)
	*(*uint16)(unsafe.Add(a, uint32(cx))) = uint16(zp)
	*(*int64)(unsafe.Add(a, uint32(cx)+4)) = 65536
	h5 = cw + 16
	h6 = 2147483647
	if uint32(h5) < uint32(h6) {
		goto dM
	}
	h7 = h6
dN:
	*(*int32)(unsafe.Add(a, uint32(cx)+12)) = h7
	SG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = SG
	SH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = SH
	aeh = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	aF = d + base.I32_trunc_sat_f64_u(aeh)
	*(*int32)(unsafe.Add(a, uint32(aF)+16)) = 117901063
	c7 = 0
	*(*int64)(unsafe.Add(a, uint32(aF)+32)) = c7
	*(*int64)(unsafe.Add(a, uint32(aF)+24)) = c7
	*(*int64)(unsafe.Add(a, uint32(aF)+40)) = c7
	*(*int64)(unsafe.Add(a, uint32(aF)+48)) = c7
	zr = 4
	*(*uint16)(unsafe.Add(a, uint32(aF))) = uint16(zr)
	h8 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[295])))
	if h8 != 0 {
		goto dO
	}
	zs = 0
	zt = m.G0
	am = zt - 32
	m.G0 = am
	zu = *(*int32)(unsafe.Add(a, _consts[2]))
	bx = *(*int32)(unsafe.Add(a, uint32(zu)+uint32(_consts[296])))
	dK = Fn2603(m, bx, bx)
	a = m.M
	h9 = bx << 3
	if h9 == zs {
		goto dP
	}
	dL = *(*int32)(unsafe.Add(a, _consts[2]))
	zv = *(*int32)(unsafe.Add(a, uint32(dL+dK)+4))
	base.MemoryCopy(m, dL+zv, dL+111880, h9)
dP:
	if bx < 1 {
		goto dQ
	}
	zw = 0
	zx = *(*int32)(unsafe.Add(a, _consts[2]))
	dM = 111880
	dN = zw
	dO = zx
dR:
	oO = *(*int64)(unsafe.Add(a, uint32(dO+dM)))
	if oO&-8796093022208 != -1618481116086272 {
		ia = dO
		goto dS
	}
	zy = Fn2612(m, base.I32_wrap_i64(oO))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(am)+16)) = base.F64_convert_i32_u(zy)
	oP = 72
	*(*int64)(unsafe.Add(a, uint32(am)+24)) = oP
	*(*int64)(unsafe.Add(a, uint32(am)+8)) = oP
	SI = *(*int64)(unsafe.Add(a, uint32(am)+16))
	*(*int64)(unsafe.Add(a, uint32(am))) = SI
	Fn2609(m, dK, dN, am)
	a = m.M
	zz = *(*int32)(unsafe.Add(a, _consts[2]))
	ia = zz
dS:
	ib = dN + 1
	if bx != ib {
		dM = dM + 8
		dN = ib
		dO = ia
		goto dR
	}
dQ:
	m.G0 = am + 32
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[297]))) = base.F64_convert_i32_u(dK)
	oQ = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[298]))) = oQ
	*(*int64)(unsafe.Add(a, uint32(b)+3944)) = oQ
	SJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+3952)) = SJ
	SK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+3960)) = SK
	SL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[297])))
	*(*int64)(unsafe.Add(a, uint32(b)+3936)) = SL
	Fn1487(m, b+14848, b+3952, 1074392, b+3936)
	a = m.M
	zA = m.ExcPending
	if zA != 0 {
		goto a
	}
dT:
	zB = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	if zB == 0 {
		goto de
	}
	SM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+3920)) = SM
	SN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+3928)) = SN
	SO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+3904)) = SO
	SP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+3912)) = SP
	Fn1562(m, b+14848, b+3920, 87856, b+3904, 1462544, 1)
	a = m.M
	zC = m.ExcPending
	if zC != 0 {
		goto a
	}
	oR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = oR
	oS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = oS
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = oS
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = oR
dJ:
	SQ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3888)) = SQ
	SR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3896)) = SR
	Fn2643(m, b+14848, b+3888, 87904, 1462616)
	a = m.M
	zD = m.ExcPending
	if zD != 0 {
		goto a
	}
	eF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = eG
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = eG
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = eF
	*(*int64)(unsafe.Add(a, uint32(b)+3872)) = eG
	*(*int64)(unsafe.Add(a, uint32(b)+3880)) = eF
	Fn2643(m, b+14848, b+3872, 320, 1462688)
	a = m.M
	zE = m.ExcPending
	if zE != 0 {
		goto a
	}
	eH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = eH
	SS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = SS
	if eH == 0 {
		goto P
	}
	if eH != 7 {
		goto dU
	}
	aei = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	if base.I32_trunc_sat_f64_u(aei) == 0 {
		goto P
	}
dU:
	ST = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+3856)) = ST
	SU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+3864)) = SU
	Fn2643(m, b+14848, b+3856, 320, 1462760)
	a = m.M
	zF = m.ExcPending
	if zF != 0 {
		goto a
	}
	oT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = oT
	oU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = oU
	*(*int64)(unsafe.Add(a, uint32(b)+3840)) = oU
	*(*int64)(unsafe.Add(a, uint32(b)+3848)) = oT
	zG = Fn2624(m, b+3840, 98520, 4)
	a = m.M
	if zG != 0 {
		goto P
	}
	zH = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if zH == 0 {
		goto dd
	}
	oV = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[299]))) = oV
	oW = 4674740811257085952
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[300]))) = oW
	SV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3824)) = SV
	SW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3832)) = SW
	*(*int64)(unsafe.Add(a, uint32(b)+3808)) = oW
	*(*int64)(unsafe.Add(a, uint32(b)+3816)) = oV
	Fn1170(m, b+12368, b+3824, b+3808, -1554927784)
	a = m.M
	zI = m.ExcPending
	if zI != 0 {
		goto a
	}
	oX = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[301]))) = oX
	oY = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[302]))) = oY
	*(*int64)(unsafe.Add(a, uint32(b)+3792)) = oY
	*(*int64)(unsafe.Add(a, uint32(b)+3800)) = oX
	SX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3776)) = SX
	SY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3784)) = SY
	by = b + 3792
	aP = b + 3776
	zJ = m.G0
	an = zJ - 32
	m.G0 = an
	oZ = *(*int64)(unsafe.Add(a, uint32(by)+8))
	if oZ != 1 {
		goto dV
	}
	SZ = *(*int64)(unsafe.Add(a, uint32(aP)+8))
	aej = *(*float64)(unsafe.Add(a, uint32(by)))
	aek = *(*float64)(unsafe.Add(a, uint32(aP)))
	cy = base.B2i32(SZ == 1) & base.F64_eq(aej, aek)
Q:
	m.G0 = an + 32
	S4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	if S4 == 1 {
		ie = b + 12368
		goto dW
	}
	S5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = S5
	S6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+3760)) = S6
	Fn1032(m, b+11136, b+3760)
	a = m.M
	zL = m.ExcPending
	if zL != 0 {
		goto a
	}
	ie = b + 11136
dW:
	if cy != 0 {
		goto dX
	}
	ig = 18874368
dY:
	bb = *(*float64)(unsafe.Add(a, uint32(ie)))
	if base.F64_lt(base.F64_abs(bb), float64(9.223372036854776e+18)) == 0 {
		goto dZ
	}
	ii = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bb))
d0:
	o0 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[303]))) = o0
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[304]))) = base.F64_convert_i32_s(ig | ii)
	S7 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3744)) = S7
	S8 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3752)) = S8
	S9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[304])))
	*(*int64)(unsafe.Add(a, uint32(b)+3728)) = S9
	*(*int64)(unsafe.Add(a, uint32(b)+3736)) = o0
	Fn1562(m, b+14848, b+3744, 32800, b+3728, 1462832, 1)
	a = m.M
	zM = m.ExcPending
	if zM != 0 {
		goto a
	}
	Ta = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = Ta
	Tb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = Tb
	aQ = b + 12688
n:
	o1 = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[305]))) = o1
	o2 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[306]))) = o2
	Tg = *(*int64)(unsafe.Add(a, uint32(aQ)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = Tg
	Th = *(*int64)(unsafe.Add(a, uint32(aQ)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = Th
	*(*int64)(unsafe.Add(a, uint32(b)+3680)) = o2
	*(*int64)(unsafe.Add(a, uint32(b)+3688)) = o1
	Ti = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3664)) = Ti
	Tj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = Tj
	bz = b + 3680
	aR = b + 3664
	zP = m.G0
	ao = zP - 32
	m.G0 = ao
	o3 = *(*int64)(unsafe.Add(a, uint32(bz)+8))
	if o3 != 1 {
		goto d1
	}
	Tk = *(*int64)(unsafe.Add(a, uint32(aR)+8))
	aeo = *(*float64)(unsafe.Add(a, uint32(bz)))
	aep = *(*float64)(unsafe.Add(a, uint32(aR)))
	cz = base.B2i32(Tk == 1) & base.F64_eq(aeo, aep)
R:
	m.G0 = ao + 32
	if cz != 0 {
		goto bf
	}
	Tp = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3648)) = Tp
	Tq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = Tq
	Fn2643(m, b+14848, b+3648, 87976, 1462904)
	a = m.M
	zR = m.ExcPending
	if zR != 0 {
		goto a
	}
	o4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = o4
	o5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = o5
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = o5
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = o4
	Fn2643(m, b+14848, b+3632, 320, 1462976)
	a = m.M
	zS = m.ExcPending
	if zS != 0 {
		goto a
	}
	o6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = o6
	o7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = o7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = o7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = o6
	Tr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+3616)) = Tr
	Ts = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = Ts
	Fn2643(m, b+14848, b+3616, 320, 1463048)
	a = m.M
	zT = m.ExcPending
	if zT != 0 {
		goto a
	}
	o8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = o8
	o9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = o9
	Tt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+3600)) = Tt
	Tu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = Tu
	*(*int64)(unsafe.Add(a, uint32(b)+3584)) = o9
	*(*int64)(unsafe.Add(a, uint32(b)+3592)) = o8
	bA = b + 3600
	aS = b + 3584
	zU = m.G0
	ap = zU - 32
	m.G0 = ap
	pa = *(*int64)(unsafe.Add(a, uint32(bA)+8))
	if pa != 1 {
		goto d2
	}
	Tv = *(*int64)(unsafe.Add(a, uint32(aS)+8))
	aes = *(*float64)(unsafe.Add(a, uint32(bA)))
	aet = *(*float64)(unsafe.Add(a, uint32(aS)))
	cA = base.B2i32(Tv == 1) & base.F64_eq(aes, aet)
S:
	m.G0 = ap + 32
	if cA != 0 {
		goto bf
	}
	zW = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if zW == 0 {
		goto dc
	}
	pb = 4674740811257085952
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[307]))) = pb
	pc = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[308]))) = pc
	TA = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = TA
	TB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = TB
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = pb
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = pc
	Fn1170(m, b+14848, b+3536, b+3520, -1554927784)
	a = m.M
	zX = m.ExcPending
	if zX != 0 {
		goto a
	}
	pd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = pd
	TC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = TC
	if pd == 1 {
		ip = b + 12368
		goto d3
	}
	TD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = TD
	TE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = TE
	Fn1032(m, b+11136, b+3504)
	a = m.M
	zY = m.ExcPending
	if zY != 0 {
		goto a
	}
	ip = b + 11136
d3:
	bc = *(*float64)(unsafe.Add(a, uint32(ip)))
	if base.F64_lt(base.F64_abs(bc), float64(9.223372036854776e+18)) == 0 {
		goto d4
	}
	ir = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bc))
d5:
	pe = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[309]))) = pe
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[310]))) = base.F64_convert_i32_s(ir | 4194816)
	TF = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3488)) = TF
	TG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = TG
	TH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[310])))
	*(*int64)(unsafe.Add(a, uint32(b)+3472)) = TH
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = pe
	Fn1562(m, b+14848, b+3488, 32800, b+3472, 1463120, 1)
	a = m.M
	zZ = m.ExcPending
	if zZ != 0 {
		goto a
	}
	pf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = pf
	pg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = pg
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = pg
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = pf
d6:
	TO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = TO
	TP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = TP
	TQ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = TQ
	TR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = TR
	TS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+3456)) = TS
	TT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = TT
	Fn2643(m, b+14848, b+3456, 69488, 1463192)
	a = m.M
	z1 = m.ExcPending
	if z1 != 0 {
		goto a
	}
	ph = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = ph
	pi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = pi
	TU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	TV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = ph
	*(*int64)(unsafe.Add(a, uint32(b)+3408)) = pi
	*(*int64)(unsafe.Add(a, uint32(b)+3440)) = TV
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = TU
	TW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+3424)) = TW
	TX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = TX
	TY = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+3392)) = TY
	TZ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = TZ
	Fn131(m, b+14848, l1, b+3440, b+3424, b+3408, b+3392)
	a = m.M
	z2 = m.ExcPending
	if z2 != 0 {
		goto a
	}
	T0 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3376)) = T0
	T1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = T1
	Fn2643(m, b+14848, b+3376, 87840, 1463264)
	a = m.M
	z3 = m.ExcPending
	if z3 != 0 {
		goto a
	}
	pj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = pj
	pk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = pk
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = pj
	*(*int64)(unsafe.Add(a, uint32(l0))) = pk
	goto b
d7:
	Po = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[311]))) = Po
	Pp = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[312]))) = Pp
	Fn111(m, b+14848, l1, b+5280)
	a = m.M
	xI = m.ExcPending
	if xI != 0 {
		goto a
	}
	nK = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = nK
	bN = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = bN
	h = d + l1
	nL = int64(*(*uint8)(unsafe.Add(a, uint32(h)+2992)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = nK
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = nL
	adA = *(*float64)(unsafe.Add(a, uint32(h)+2984))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = adA
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = bN
	c3 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[313]))) = c3
	nM = int64(*(*uint8)(unsafe.Add(a, uint32(h)+2416)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = nM
	adB = *(*float64)(unsafe.Add(a, uint32(h)+2408))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = adB
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[314]))) = c3
	Pq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[315]))) = Pq
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[316]))) = nL
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[317]))) = nM
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[318]))) = c3
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[319]))) = c3
	Pr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[320]))) = Pr
	Fn1713(m, b+12656, b+5264, b+5248, b+5232)
	a = m.M
	xJ = m.ExcPending
	if xJ != 0 {
		goto a
	}
	nN = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[321]))) = nN
	nO = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[322]))) = nO
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[323]))) = nO
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[324]))) = nN
	Ps = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[325]))) = Ps
	Pt = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[326]))) = Pt
	xK = m.G0
	ad = xK - 32
	m.G0 = ad
	nP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[324])))
	if nP != 1 {
		goto d8
	}
	Pu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[326])))
	adC = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[323])))
	adD = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[325])))
	ck = base.B2i32(Pu == 1) & base.F64_eq(adC, adD)
T:
	m.G0 = ad + 32
	if ck == 0 {
		goto d9
	}
	Fn783(m, b+12640, l1)
	a = m.M
	xM = m.ExcPending
	if xM != 0 {
		goto a
	}
	nQ = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[327]))) = nQ
	nR = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[328]))) = nR
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[329]))) = nR
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[330]))) = nQ
	Pz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[331]))) = Pz
	PA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[332]))) = PA
	xN = m.G0
	ae = xN - 32
	m.G0 = ae
	nS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[330])))
	if nS != 1 {
		goto ea
	}
	PB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[332])))
	adG = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[329])))
	adH = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[331])))
	bq = base.B2i32(PB == 1) & base.F64_eq(adG, adH)
U:
	m.G0 = ae + 32
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = base.F64_convert_i32_s(bq)
	if bq == 0 {
		goto eb
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = bN
	nT = int64(*(*uint8)(unsafe.Add(a, uint32(h)+2400)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = nT
	adK = *(*float64)(unsafe.Add(a, uint32(h)+2392))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = adK
	Fn704(m, b+12608, l1)
	a = m.M
	xP = m.ExcPending
	if xP != 0 {
		goto a
	}
	if nT == 0 {
		goto dk
	}
	PG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[333]))) = PG
	PH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[334]))) = PH
	PI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[335]))) = PI
	PJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[336]))) = PJ
	Fn1562(m, b+14848, b+5152, 99416, b+5136, 1461104, 1)
	a = m.M
	xQ = m.ExcPending
	if xQ != 0 {
		goto a
	}
	PK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = PK
	PL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = PL
	PM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[337]))) = PM
	PN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[338]))) = PN
	Fn2643(m, b+14848, b+5120, 99432, 1461176)
	a = m.M
	xR = m.ExcPending
	if xR != 0 {
		goto a
	}
	nU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = nU
	PO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = PO
	if base.I32_wrap_i64(nU) != 1 {
		goto ec
	}
	PP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = PP
	PQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = PQ
ed:
	PT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = PT
	nV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = nV
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = 1
	adL = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = base.F64_add(adL, float64(1))
	if base.I32_wrap_i64(nV) == 0 {
		goto dj
	}
	PU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[339]))) = PU
	PV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[340]))) = PV
	PW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[341]))) = PW
	PX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[342]))) = PX
	Fn1562(m, b+14848, b+5088, 99432, b+5072, 1461248, 1)
	a = m.M
	xT = m.ExcPending
	if xT != 0 {
		goto a
	}
	PY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = PY
	PZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = PZ
	nW = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[343]))) = nW
	nX = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[344]))) = nX
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[345]))) = nW
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[346]))) = nX
	P0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[347]))) = P0
	P1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[348]))) = P1
	xU = m.G0
	af = xU - 32
	m.G0 = af
	nY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[346])))
	if nY != 1 {
		goto ee
	}
	P2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[348])))
	adM = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[345])))
	adN = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[347])))
	br = base.B2i32(P2 == 1) & base.F64_eq(adM, adN)
V:
	m.G0 = af + 32
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = 2
	if br != 0 {
		goto ef
	}
	sM = float64(1)
eg:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = sM
	if br != 0 {
		goto eh
	}
	nZ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[349]))) = nZ
	P7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[350]))) = P7
	P8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[351]))) = P8
	n0 = 4681566579442319360
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[352]))) = n0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[353]))) = n0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[354]))) = nZ
	Fn1170(m, b+12384, b+5024, b+5008, 1191326280)
	a = m.M
	xW = m.ExcPending
	if xW != 0 {
		goto a
	}
	P9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	if P9 == 1 {
		hi = b + 12384
		goto ei
	}
	Qa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[355]))) = Qa
	Qb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[356]))) = Qb
	Fn1032(m, b+11136, b+4992)
	a = m.M
	xX = m.ExcPending
	if xX != 0 {
		goto a
	}
	hi = b + 11136
ei:
	a7 = *(*float64)(unsafe.Add(a, uint32(hi)))
	if base.F64_lt(base.F64_abs(a7), float64(9.223372036854776e+18)) == 0 {
		goto ej
	}
	hk = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(a7))
ek:
	Qc = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if Qc == 1 {
		hl = l4
		goto el
	}
	Qd = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[357]))) = Qd
	Qe = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[358]))) = Qe
	Fn1032(m, b+10624, b+4976)
	a = m.M
	xY = m.ExcPending
	if xY != 0 {
		goto a
	}
	hl = b + 10624
el:
	a8 = *(*float64)(unsafe.Add(a, uint32(hl)))
	if base.F64_lt(base.F64_abs(a8), float64(9.223372036854776e+18)) == 0 {
		goto em
	}
	hn = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(a8))
en:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[359]))) = base.F64_convert_i32_s(hn | hk)
	n1 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[360]))) = n1
	Qf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[361]))) = Qf
	Qg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[362]))) = Qg
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[363]))) = n1
	Qh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[359])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[364]))) = Qh
	Fn1562(m, b+14848, b+4960, 99392, b+4944, 1461320, 1)
	a = m.M
	xZ = m.ExcPending
	if xZ != 0 {
		goto a
	}
	n2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = n2
	n3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = n3
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = n3
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = n2
eh:
	n4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = n4
	n5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = n5
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = n5
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = n4
eb:
	Qi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = Qi
	Qj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = Qj
	Qk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = Qk
	Ql = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = Ql
	Qm = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = Qm
	Qn = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = Qn
	x0 = 2
	ho = int32(*(*uint8)(unsafe.Add(a, _consts[157])))
	hp = int32(*(*uint16)(unsafe.Add(a, uint32(ho<<1)+uint32(_consts[4]))))
	dv = ho * 12
	cl = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[5])))
	x1 = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[6])))
	if uint32(x1) <= uint32(cl) {
		goto eo
	}
	*(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[5]))) = cl + hp
	x2 = *(*int32)(unsafe.Add(a, _consts[7]))
	x3 = 7
	*(*uint8)(unsafe.Add(a, uint32(x2+int32(uint32(cl)>>4)))) = uint8(x3)
	cm = cl
ep:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = base.F64_convert_i32_u(cm)
	x5 = 0
	x6 = *(*int32)(unsafe.Add(a, _consts[2]))
	cn = x6 + cm
	*(*uint16)(unsafe.Add(a, uint32(cn)+2)) = uint16(x0)
	*(*uint16)(unsafe.Add(a, uint32(cn))) = uint16(x5)
	*(*int64)(unsafe.Add(a, uint32(cn)+4)) = 65536
	hq = cm + 16
	hr = 2147483647
	if uint32(hq) < uint32(hr) {
		goto eq
	}
	hs = hr
er:
	*(*int32)(unsafe.Add(a, uint32(cn)+12)) = hs
	Qo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = Qo
	Qp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = Qp
	adQ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	aL = d + base.I32_trunc_sat_f64_u(adQ)
	adR = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*float64)(unsafe.Add(a, uint32(aL)+24)) = adR
	Qq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*uint8)(unsafe.Add(a, uint32(aL)+16)) = uint8(Qq)
	adS = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*float64)(unsafe.Add(a, uint32(aL)+32)) = adS
	Qr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*uint8)(unsafe.Add(a, uint32(aL)+17)) = uint8(Qr)
	x7 = 2
	*(*uint16)(unsafe.Add(a, uint32(aL))) = uint16(x7)
	ht = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[365])))
	if ht != 0 {
		goto es
	}
	x8 = 0
	x9 = m.G0
	ag = x9 - 32
	m.G0 = ag
	ya = *(*int32)(unsafe.Add(a, _consts[2]))
	bs = *(*int32)(unsafe.Add(a, uint32(ya)+uint32(_consts[366])))
	dw = Fn2603(m, bs, bs)
	a = m.M
	hu = bs << 3
	if hu == x8 {
		goto et
	}
	dx = *(*int32)(unsafe.Add(a, _consts[2]))
	yb = *(*int32)(unsafe.Add(a, uint32(dx+dw)+4))
	base.MemoryCopy(m, dx+yb, dx+111816, hu)
et:
	if bs < 1 {
		goto eu
	}
	yc = 0
	yd = *(*int32)(unsafe.Add(a, _consts[2]))
	dy = 111816
	dz = yc
	dA = yd
ev:
	n6 = *(*int64)(unsafe.Add(a, uint32(dA+dy)))
	if n6&-8796093022208 != -1618481116086272 {
		hv = dA
		goto ew
	}
	ye = Fn2612(m, base.I32_wrap_i64(n6))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(ag)+16)) = base.F64_convert_i32_u(ye)
	n7 = 72
	*(*int64)(unsafe.Add(a, uint32(ag)+24)) = n7
	*(*int64)(unsafe.Add(a, uint32(ag)+8)) = n7
	Qs = *(*int64)(unsafe.Add(a, uint32(ag)+16))
	*(*int64)(unsafe.Add(a, uint32(ag))) = Qs
	Fn2609(m, dw, dz, ag)
	a = m.M
	yf = *(*int32)(unsafe.Add(a, _consts[2]))
	hv = yf
ew:
	hw = dz + 1
	if bs != hw {
		dy = dy + 8
		dz = hw
		dA = hv
		goto ev
	}
eu:
	m.G0 = ag + 32
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[367]))) = base.F64_convert_i32_u(dw)
	n8 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[368]))) = n8
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[369]))) = n8
	Qt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[370]))) = Qt
	Qu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[371]))) = Qu
	Qv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[367])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[372]))) = Qv
	Fn1487(m, b+14848, b+4928, 1074248, b+4912)
	a = m.M
	yg = m.ExcPending
	if yg != 0 {
		goto a
	}
ex:
	yh = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	if yh == 0 {
		goto di
	}
	Qw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[373]))) = Qw
	Qx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[374]))) = Qx
	Qy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[375]))) = Qy
	Qz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[376]))) = Qz
	Fn1562(m, b+14848, b+4896, 87936, b+4880, 1461392, 1)
	a = m.M
	yi = m.ExcPending
	if yi != 0 {
		goto a
	}
	QA = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[377]))) = QA
	QB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[378]))) = QB
	Fn707(m, b+14848, b+4864)
	a = m.M
	yj = m.ExcPending
	if yj != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = bN
	n9 = int64(*(*uint8)(unsafe.Add(a, uint32(h)+2416)))
	adT = *(*float64)(unsafe.Add(a, uint32(h)+2408))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = adT
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = n9
	QC = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[379]))) = QC
	QD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[380]))) = QD
	QE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[381]))) = QE
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[382]))) = n9
	QF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[383]))) = QF
	QG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[384]))) = QG
	Fn59(m, b+14848, l1, b+4848, b+4832, b+4816)
	a = m.M
	yk = m.ExcPending
	if yk != 0 {
		goto a
	}
	QH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = QH
	QI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = QI
ey:
	Sj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = Sj
	Sk = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = Sk
	Sl = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = Sl
	Sm = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = Sm
	Sn = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[385]))) = Sn
	So = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[386]))) = So
	Fn2643(m, b+14848, b+4144, 87904, 1462256)
	a = m.M
	zd = m.ExcPending
	if zd != 0 {
		goto a
	}
	oD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = oD
	oE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = oE
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[387]))) = oE
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[388]))) = oD
	Fn2643(m, b+14848, b+4128, 69488, 1462328)
	a = m.M
	ze = m.ExcPending
	if ze != 0 {
		goto a
	}
	oF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = oF
	oG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = oG
	Sp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	Sq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+4088)) = oF
	*(*int64)(unsafe.Add(a, uint32(b)+4080)) = oG
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[389]))) = Sq
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[390]))) = Sp
	Sr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[391]))) = Sr
	Ss = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[392]))) = Ss
	St = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+4064)) = St
	Su = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = Su
	Fn131(m, b+14848, l1, b+4112, b+4096, b+4080, b+4064)
	a = m.M
	zf = m.ExcPending
	if zf != 0 {
		goto a
	}
	Sv = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+4048)) = Sv
	Sw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+4056)) = Sw
	Fn2643(m, b+14848, b+4048, 87840, 1462400)
	a = m.M
	zg = m.ExcPending
	if zg != 0 {
		goto a
	}
	oH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = oH
	oI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = oI
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = oH
	*(*int64)(unsafe.Add(a, uint32(l0))) = oI
	goto b
ez:
	Pa = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = Pa
	Pb = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = Pb
	Pc = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = Pc
	Pd = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = Pd
	Pe = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = Pe
	Pf = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = Pf
	Pg = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[393]))) = Pg
	Ph = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[394]))) = Ph
	Fn2643(m, b+14848, b+5392, 87904, 1461032)
	a = m.M
	xG = m.ExcPending
	if xG != 0 {
		goto a
	}
	nI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = nI
	nJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = nJ
	Pi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[395]))) = Pi
	Pj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[396]))) = Pj
	Pk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[397]))) = Pk
	Pl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[398]))) = Pl
	Pm = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[399]))) = Pm
	Pn = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[400]))) = Pn
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[401]))) = nJ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[402]))) = nI
	Fn135(m, l0, l1, b+5376, b+5360, b+5344, b+5328)
	a = m.M
	xH = m.ExcPending
	if xH != 0 {
		goto a
	}
	goto b
eA:
	O4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[403]))) = O4
	O5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[404]))) = O5
	O6 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[405]))) = O6
	O7 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[406]))) = O7
	O8 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[407]))) = O8
	O9 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[408]))) = O9
	Fn43(m, l0, l1, b+5472, b+5456, b+5440)
	a = m.M
	xF = m.ExcPending
	if xF != 0 {
		goto a
	}
	goto b
eB:
	OY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[409]))) = OY
	OZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[410]))) = OZ
	O0 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[411]))) = O0
	O1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[412]))) = O1
	O2 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[413]))) = O2
	O3 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[414]))) = O3
	Fn68(m, l0, l1, b+5552, b+5536, b+5520)
	a = m.M
	xE = m.ExcPending
	if xE != 0 {
		goto a
	}
	goto b
eC:
	OI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = OI
	OJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = OJ
	OK = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = OK
	OL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = OL
	OM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[415]))) = OM
	ON = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[416]))) = ON
	Fn2643(m, b+14848, b+5696, 68448, 1457720)
	a = m.M
	xB = m.ExcPending
	if xB != 0 {
		goto a
	}
	nE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = nE
	nF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = nF
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = nF
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = nE
	OO = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[417]))) = OO
	OP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[418]))) = OP
	Fn2643(m, b+14848, b+5680, 87904, 1457792)
	a = m.M
	xC = m.ExcPending
	if xC != 0 {
		goto a
	}
	nG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = nG
	nH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = nH
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[419]))) = nG
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[420]))) = nH
	OQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[421]))) = OQ
	OR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[422]))) = OR
	OS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[423]))) = OS
	OT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[424]))) = OT
	OU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[425]))) = OU
	OV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[426]))) = OV
	OW = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[427]))) = OW
	OX = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[428]))) = OX
	Fn132(m, l0, l1, b+5664, b+5648, b+5632, b+5616, b+5600)
	a = m.M
	xD = m.ExcPending
	if xD != 0 {
		goto a
	}
	goto b
eD:
	Os = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = Os
	Ot = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = Ot
	Ou = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = Ou
	Ov = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = Ov
	Ow = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[429]))) = Ow
	Ox = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[430]))) = Ox
	Fn2643(m, b+14848, b+5840, 68448, 1457576)
	a = m.M
	xy = m.ExcPending
	if xy != 0 {
		goto a
	}
	nA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = nA
	nB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = nB
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = nB
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = nA
	Oy = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[431]))) = Oy
	Oz = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[432]))) = Oz
	Fn2643(m, b+14848, b+5824, 87904, 1457648)
	a = m.M
	xz = m.ExcPending
	if xz != 0 {
		goto a
	}
	nC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = nC
	nD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = nD
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[433]))) = nC
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[434]))) = nD
	OA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[435]))) = OA
	OB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[436]))) = OB
	OC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[437]))) = OC
	OD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[438]))) = OD
	OE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[439]))) = OE
	OF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[440]))) = OF
	OG = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[441]))) = OG
	OH = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[442]))) = OH
	Fn787(m, l0, l1, b+5808, b+5792, b+5776, b+5760, b+5744)
	a = m.M
	xA = m.ExcPending
	if xA != 0 {
		goto a
	}
	goto b
eE:
	NZ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[443]))) = NZ
	N0 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[444]))) = N0
	Fn2643(m, b+14848, b+6208, 68448, 1457144)
	a = m.M
	xl = m.ExcPending
	if xl != 0 {
		goto a
	}
	nk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = nk
	nl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = nl
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[445]))) = nl
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[446]))) = nk
	Fn2643(m, b+14848, b+6192, 69688, 1457216)
	a = m.M
	xm = m.ExcPending
	if xm != 0 {
		goto a
	}
	nm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = nm
	nn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = nn
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = nn
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = nm
	N1 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[447]))) = N1
	N2 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[448]))) = N2
	Fn2643(m, b+14848, b+6176, 87904, 1457288)
	a = m.M
	xn = m.ExcPending
	if xn != 0 {
		goto a
	}
	no = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = no
	np = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = np
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[449]))) = np
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[450]))) = no
	Fn2643(m, b+14848, b+6160, 69488, 1457360)
	a = m.M
	xo = m.ExcPending
	if xo != 0 {
		goto a
	}
	nq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = nq
	nr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = nr
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = nr
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = nq
	N3 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[451]))) = N3
	N4 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[452]))) = N4
	Fn111(m, b+14848, l1, b+6144)
	a = m.M
	xp = m.ExcPending
	if xp != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = base.F64_convert_i32_u(l1)
	g7 = d + l1
	ns = int64(*(*uint8)(unsafe.Add(a, uint32(g7)+2992)))
	adz = *(*float64)(unsafe.Add(a, uint32(g7)+2984))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = adz
	c1 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[453]))) = c1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[454]))) = c1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = ns
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[455]))) = ns
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[456]))) = c1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[457]))) = c1
	N5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[458]))) = N5
	N6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[459]))) = N6
	N7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[460]))) = N7
	Fn1713(m, b+12640, b+6128, b+6112, b+6096)
	a = m.M
	xq = m.ExcPending
	if xq != 0 {
		goto a
	}
	c2 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[461]))) = c2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[462]))) = c2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[463]))) = c2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[464]))) = c2
	nt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = nt
	nu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = nu
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[465]))) = nu
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[466]))) = nt
	N8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[467]))) = N8
	N9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[468]))) = N9
	Fn1713(m, b+12656, b+6080, b+6064, b+6048)
	a = m.M
	xr = m.ExcPending
	if xr != 0 {
		goto a
	}
	xs = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if xs == 0 {
		goto dl
	}
	nv = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[469]))) = nv
	nw = 4674740811257085952
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[470]))) = nw
	Oa = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[471]))) = Oa
	Ob = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[472]))) = Ob
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[473]))) = nw
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[474]))) = nv
	Fn1170(m, b+12384, b+6032, b+6016, -1554927784)
	a = m.M
	xt = m.ExcPending
	if xt != 0 {
		goto a
	}
	Oc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	if Oc == 1 {
		g8 = b + 12384
		goto eF
	}
	Od = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[475]))) = Od
	Oe = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[476]))) = Oe
	Fn1032(m, b+11136, b+6000)
	a = m.M
	xu = m.ExcPending
	if xu != 0 {
		goto a
	}
	g8 = b + 11136
eF:
	a6 = *(*float64)(unsafe.Add(a, uint32(g8)))
	if base.F64_lt(base.F64_abs(a6), float64(9.223372036854776e+18)) == 0 {
		goto eG
	}
	ha = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(a6))
eH:
	nx = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[477]))) = nx
	hb = 1
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[478]))) = base.F64_convert_i32_s(ha | hb)
	Of = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[479]))) = Of
	Og = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[480]))) = Og
	Oh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[478])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[481]))) = Oh
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[482]))) = nx
	Fn1562(m, b+14848, b+5984, 32800, b+5968, 1457432, hb)
	a = m.M
	xv = m.ExcPending
	if xv != 0 {
		goto a
	}
	Oi = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[483]))) = Oi
	Oj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[484]))) = Oj
	Ok = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[485]))) = Ok
	Ol = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[486]))) = Ol
	Om = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[487]))) = Om
	On = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[488]))) = On
	Oo = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[489]))) = Oo
	Op = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[490]))) = Op
	Fn131(m, b+14848, l1, b+5952, b+5936, b+5920, b+5904)
	a = m.M
	xw = m.ExcPending
	if xw != 0 {
		goto a
	}
	Oq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[491]))) = Oq
	Or = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[492]))) = Or
	Fn2643(m, b+14848, b+5888, 87840, 1457504)
	a = m.M
	xx = m.ExcPending
	if xx != 0 {
		goto a
	}
	ny = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = ny
	nz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = nz
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ny
	*(*int64)(unsafe.Add(a, uint32(l0))) = nz
	goto b
eI:
	NT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[493]))) = NT
	NU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[494]))) = NU
	NV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[495]))) = NV
	NW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[496]))) = NW
	NX = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[497]))) = NX
	NY = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[498]))) = NY
	Fn69(m, l0, l1, b+6288, b+6272, b+6256)
	a = m.M
	xk = m.ExcPending
	if xk != 0 {
		goto a
	}
	goto b
eJ:
	NF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = NF
	NG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = NG
	NH = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = NH
	NI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = NI
	NJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[499]))) = NJ
	NK = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[500]))) = NK
	Fn2643(m, b+14848, b+6432, 87904, 1456928)
	a = m.M
	xg = m.ExcPending
	if xg != 0 {
		goto a
	}
	ne = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = ne
	nf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = nf
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[501]))) = nf
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[502]))) = ne
	Fn2643(m, b+14848, b+6416, 69488, 1457000)
	a = m.M
	xh = m.ExcPending
	if xh != 0 {
		goto a
	}
	ng = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = ng
	nh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = nh
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[503]))) = ng
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[504]))) = nh
	NL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[505]))) = NL
	NM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[506]))) = NM
	NN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[507]))) = NN
	NO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[508]))) = NO
	NP = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[509]))) = NP
	NQ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[510]))) = NQ
	Fn131(m, b+14848, l1, b+6400, b+6384, b+6368, b+6352)
	a = m.M
	xi = m.ExcPending
	if xi != 0 {
		goto a
	}
	NR = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[511]))) = NR
	NS = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[512]))) = NS
	Fn2643(m, b+14848, b+6336, 87840, 1457072)
	a = m.M
	xj = m.ExcPending
	if xj != 0 {
		goto a
	}
	ni = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = ni
	nj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = nj
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ni
	*(*int64)(unsafe.Add(a, uint32(l0))) = nj
	goto b
eK:
	Nr = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = Nr
	Ns = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = Ns
	Nt = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = Nt
	Nu = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = Nu
	Nv = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[513]))) = Nv
	Nw = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[514]))) = Nw
	Fn2643(m, b+14848, b+6576, 87904, 1456712)
	a = m.M
	xc = m.ExcPending
	if xc != 0 {
		goto a
	}
	m8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = m8
	m9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = m9
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[515]))) = m9
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[516]))) = m8
	Fn2643(m, b+14848, b+6560, 69488, 1456784)
	a = m.M
	xd = m.ExcPending
	if xd != 0 {
		goto a
	}
	na = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = na
	nb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = nb
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[517]))) = na
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[518]))) = nb
	Nx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[519]))) = Nx
	Ny = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[520]))) = Ny
	Nz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[521]))) = Nz
	NA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[522]))) = NA
	NB = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[523]))) = NB
	NC = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[524]))) = NC
	Fn131(m, b+14848, l1, b+6544, b+6528, b+6512, b+6496)
	a = m.M
	xe = m.ExcPending
	if xe != 0 {
		goto a
	}
	ND = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[525]))) = ND
	NE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[526]))) = NE
	Fn2643(m, b+14848, b+6480, 87840, 1456856)
	a = m.M
	xf = m.ExcPending
	if xf != 0 {
		goto a
	}
	nc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = nc
	nd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = nd
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = nc
	*(*int64)(unsafe.Add(a, uint32(l0))) = nd
	goto b
eL:
	Nb = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[527]))) = Nb
	Nc = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[528]))) = Nc
	Fn2643(m, b+14848, b+6736, 87904, 1456568)
	a = m.M
	w8 = m.ExcPending
	if w8 != 0 {
		goto a
	}
	m4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = m4
	m5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = m5
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = m5
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = m4
	Nd = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[529]))) = Nd
	Ne = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[530]))) = Ne
	Nf = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[531]))) = Nf
	Ng = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[532]))) = Ng
	Fn137(m, b+14848, l1, b+6720, b+6704)
	a = m.M
	w9 = m.ExcPending
	if w9 != 0 {
		goto a
	}
	Nh = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[533]))) = Nh
	Ni = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[534]))) = Ni
	Nj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[535]))) = Nj
	Nk = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[536]))) = Nk
	Nl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[537]))) = Nl
	Nm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[538]))) = Nm
	Nn = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[539]))) = Nn
	No = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[540]))) = No
	Fn131(m, b+14848, l1, b+6688, b+6672, b+6656, b+6640)
	a = m.M
	xa = m.ExcPending
	if xa != 0 {
		goto a
	}
	Np = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[541]))) = Np
	Nq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[542]))) = Nq
	Fn2643(m, b+14848, b+6624, 87840, 1456640)
	a = m.M
	xb = m.ExcPending
	if xb != 0 {
		goto a
	}
	m6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = m6
	m7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = m7
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = m6
	*(*int64)(unsafe.Add(a, uint32(l0))) = m7
	goto b
eM:
	MV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = MV
	MW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = MW
	MX = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = MX
	MY = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = MY
	MZ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[543]))) = MZ
	M0 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[544]))) = M0
	Fn2643(m, b+14848, b+6880, 68448, 1456424)
	a = m.M
	w5 = m.ExcPending
	if w5 != 0 {
		goto a
	}
	m0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = m0
	m1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = m1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = m1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = m0
	M1 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[545]))) = M1
	M2 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[546]))) = M2
	Fn2643(m, b+14848, b+6864, 87904, 1456496)
	a = m.M
	w6 = m.ExcPending
	if w6 != 0 {
		goto a
	}
	m2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = m2
	m3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = m3
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[547]))) = m2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[548]))) = m3
	M3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[549]))) = M3
	M4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[550]))) = M4
	M5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[551]))) = M5
	M6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[552]))) = M6
	M7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[553]))) = M7
	M8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[554]))) = M8
	M9 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[555]))) = M9
	Na = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[556]))) = Na
	Fn786(m, l0, l1, b+6848, b+6832, b+6816, b+6800, b+6784)
	a = m.M
	w7 = m.ExcPending
	if w7 != 0 {
		goto a
	}
	goto b
eN:
	Mf = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = Mf
	Mg = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = Mg
	Mh = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[557]))) = Mh
	Mi = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[558]))) = Mi
	Fn2643(m, b+14848, b+7232, 87856, 1456064)
	a = m.M
	wU = m.ExcPending
	if wU != 0 {
		goto a
	}
	mL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = mL
	mM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = mM
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[559]))) = mM
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[560]))) = mL
	Fn2643(m, b+14848, b+7216, 72688, 1456136)
	a = m.M
	wV = m.ExcPending
	if wV != 0 {
		goto a
	}
	mN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = mN
	mO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = mO
	Mj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[561]))) = Mj
	Mk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[562]))) = Mk
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[563]))) = mO
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[564]))) = mN
	Fn105(m, b+14848, l1, b+7200, b+7184)
	a = m.M
	wW = m.ExcPending
	if wW != 0 {
		goto a
	}
	Ml = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[565]))) = Ml
	Mm = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[566]))) = Mm
	Fn2643(m, b+14848, b+7168, 87904, 1456208)
	a = m.M
	wX = m.ExcPending
	if wX != 0 {
		goto a
	}
	mP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = mP
	mQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = mQ
	mR = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[567]))) = mR
	mS = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[568]))) = mS
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[569]))) = mS
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[570]))) = mR
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = mQ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = mP
	Mn = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[571]))) = Mn
	Mo = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[572]))) = Mo
	wY = m.G0
	ac = wY - 32
	m.G0 = ac
	mT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[570])))
	if mT != 1 {
		goto eO
	}
	Mp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[572])))
	adu = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[569])))
	adv = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[571])))
	cj = base.B2i32(Mp == 1) & base.F64_eq(adu, adv)
W:
	m.G0 = ac + 32
	if cj == 0 {
		goto eP
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = 37
	Mu = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = Mu
	Mv = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = Mv
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = base.F64_convert_i32_u(l1)
	g6 = d + l1
	mU = int64(*(*uint8)(unsafe.Add(a, uint32(g6)+3424)))
	ady = *(*float64)(unsafe.Add(a, uint32(g6)+3416))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = ady
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = mU
	a0 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[573]))) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[574]))) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[575]))) = a0
	mV = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[576]))) = mV
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[577]))) = mU
	Mw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[578]))) = Mw
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[579]))) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[580]))) = a0
	Mx = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	My = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[581]))) = mV
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[582]))) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[583]))) = My
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[584]))) = Mx
	Mz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[585]))) = Mz
	MA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[586]))) = MA
	MB = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[587]))) = MB
	MC = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[588]))) = MC
	Fn2471(m, b+14848, b+7120, b+7104, b+7088, b+7072, b+7056, b+7040)
	a = m.M
	w0 = m.ExcPending
	if w0 != 0 {
		goto a
	}
	MD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = MD
	ME = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = ME
	w1 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	if w1 == 0 {
		goto dm
	}
	MF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[589]))) = MF
	MG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[590]))) = MG
	MH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[591]))) = MH
	MI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[592]))) = MI
	Fn1562(m, b+14848, b+7024, 87840, b+7008, 1456280, 1)
	a = m.M
	w2 = m.ExcPending
	if w2 != 0 {
		goto a
	}
	mW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = mW
	mX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = mX
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = mX
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = mW
eQ:
	MT = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[593]))) = MT
	MU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[594]))) = MU
	Fn2643(m, b+14848, b+6928, 87840, 1456352)
	a = m.M
	w4 = m.ExcPending
	if w4 != 0 {
		goto a
	}
	mY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = mY
	mZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = mZ
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = mY
	*(*int64)(unsafe.Add(a, uint32(l0))) = mZ
	goto b
eR:
	L5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[595]))) = L5
	Ma = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[596]))) = Ma
	Mb = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[597]))) = Mb
	Mc = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[598]))) = Mc
	Md = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[599]))) = Md
	Me = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[600]))) = Me
	Fn44(m, l0, l1, b+7312, b+7296, b+7280)
	a = m.M
	wT = m.ExcPending
	if wT != 0 {
		goto a
	}
	goto b
eS:
	mq = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[601]))) = mq
	mr = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[602]))) = mr
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[603]))) = mr
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[604]))) = mq
	Li = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[605]))) = Li
	Lj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[606]))) = Lj
	wq = m.G0
	aa = wq - 32
	m.G0 = aa
	ms = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[604])))
	if ms != 1 {
		goto eT
	}
	Lk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[606])))
	adj = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[603])))
	adk = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[605])))
	cf = base.B2i32(Lk == 1) & base.F64_eq(adj, adk)
X:
	m.G0 = aa + 32
	if cf == 0 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = 37
	e3 = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = e3
	o = d + l1
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(o)+2048)))
	e4 = *(*float64)(unsafe.Add(a, uint32(o)+2040))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = e4
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = base.I64_extend_i32_u(dr) & 255
	if 1 < uint32((dr+-1)&255) {
		goto eU
	}
	sF = float64(0)
	if base.F64_gt(e4, sF)|base.F64_lt(e4, sF) == 1 {
		goto bg
	}
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
eV:
	lH = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[607]))) = lH
	lI = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[608]))) = lI
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[609]))) = lI
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[610]))) = lH
	J8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[611]))) = J8
	J9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[612]))) = J9
	vL = m.G0
	X = vL - 32
	m.G0 = X
	lJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[610])))
	if lJ != 1 {
		goto eW
	}
	Ka = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[612])))
	ac3 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[609])))
	ac4 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[611])))
	ca = base.B2i32(Ka == 1) & base.F64_eq(ac3, ac4)
Y:
	m.G0 = X + 32
	if ca == 0 {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = 37
	a5 = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = a5
	i = d + l1
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(i)+2048)))
	e2 = *(*float64)(unsafe.Add(a, uint32(i)+2040))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = e2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = base.I64_extend_i32_u(dn) & 255
	if 1 < uint32((dn+-1)&255) {
		goto eX
	}
	sy = float64(0)
	if base.F64_gt(e2, sy)|base.F64_lt(e2, sy) == 1 {
		goto bh
	}
e:
	KT = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[613]))) = KT
	KU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[614]))) = KU
	Fn106(m, b+14848, l1, b+8272)
	a = m.M
	wh = m.ExcPending
	if wh != 0 {
		goto a
	}
	KV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[615]))) = KV
	KW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[616]))) = KW
	Fn2643(m, b+14848, b+8256, 68448, 1454552)
	a = m.M
	wi = m.ExcPending
	if wi != 0 {
		goto a
	}
	me = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = me
	mf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = mf
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = mf
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = me
	KX = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[617]))) = KX
	KY = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[618]))) = KY
	Fn2643(m, b+14848, b+8240, 87904, 1454624)
	a = m.M
	wj = m.ExcPending
	if wj != 0 {
		goto a
	}
	mg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = mg
	mh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = mh
	mi = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[619]))) = mi
	mj = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[620]))) = mj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[621]))) = mj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[622]))) = mi
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = mh
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = mg
	KZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[623]))) = KZ
	K0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[624]))) = K0
	wk = m.G0
	Z = wk - 32
	m.G0 = Z
	mk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[622])))
	if mk != 1 {
		goto eY
	}
	K1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[624])))
	adf = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[621])))
	adg = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[623])))
	ce = base.B2i32(K1 == 1) & base.F64_eq(adf, adg)
Z:
	m.G0 = Z + 32
	if ce != 0 {
		goto eZ
	}
	K6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[625]))) = K6
	K7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[626]))) = K7
	Fn2643(m, b+14848, b+8192, 87976, 1454696)
	a = m.M
	wm = m.ExcPending
	if wm != 0 {
		goto a
	}
	ml = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = ml
	mm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = mm
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = mm
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = ml
e0:
	K8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = K8
	K9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = K9
	La = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[627]))) = La
	Lb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[628]))) = Lb
	Fn2643(m, b+14848, b+8176, 69488, 1454768)
	a = m.M
	wn = m.ExcPending
	if wn != 0 {
		goto a
	}
	mn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = mn
	mo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = mo
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = mo
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = mn
	Lc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[629]))) = Lc
	Ld = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[630]))) = Ld
	Le = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[631]))) = Le
	Lf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[632]))) = Lf
	Fn211(m, b+11024, b+8160, b+8144)
	a = m.M
	wo = m.ExcPending
	if wo != 0 {
		goto a
	}
	mp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[633])))
	if 1 < uint64(mp+-1) {
		goto e1
	}
	sD = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[634])))
	sE = float64(0)
	if base.F64_gt(sD, sE)|base.F64_lt(sD, sE) == 1 {
		goto bi
	}
	goto K
e2:
	Jn = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[635]))) = Jn
	Jo = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[636]))) = Jo
	Fn106(m, b+14848, l1, b+9184)
	a = m.M
	vm = m.ExcPending
	if vm != 0 {
		goto a
	}
	lv = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[637]))) = lv
	lw = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[638]))) = lw
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[639]))) = lv
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[640]))) = lw
	Jp = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[641]))) = Jp
	Jq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[642]))) = Jq
	vn = m.G0
	W = vn - 32
	m.G0 = W
	lx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[640])))
	if lx != 1 {
		goto e3
	}
	Jr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[642])))
	acW = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[639])))
	acX = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[641])))
	bm = base.B2i32(Jr == 1) & base.F64_eq(acW, acX)
aa:
	m.G0 = W + 32
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = base.F64_convert_i32_s(bm)
	if bm == 0 {
		goto e4
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = base.F64_convert_i32_u(l1)
	gm = d + l1
	Jw = int64(*(*uint8)(unsafe.Add(a, uint32(gm)+2048)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = Jw
	ac0 = *(*float64)(unsafe.Add(a, uint32(gm)+2040))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = ac0
e4:
	ey = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = ey
	Jx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = Jx
	if 1 < uint64(ey+-1) {
		goto e5
	}
	su = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	sv = float64(0)
	if base.F64_gt(su, sv)|base.F64_lt(su, sv) == 1 {
		goto bj
	}
	goto m
e6:
	IA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[643]))) = IA
	IB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[644]))) = IB
	IC = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[645]))) = IC
	ID = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[646]))) = ID
	Fn137(m, b+14848, l1, b+9744, b+9728)
	a = m.M
	u6 = m.ExcPending
	if u6 != 0 {
		goto a
	}
	lh = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[647]))) = lh
	li = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[648]))) = li
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[649]))) = lh
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[650]))) = li
	IE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[651]))) = IE
	IF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[652]))) = IF
	u7 = m.G0
	V = u7 - 32
	m.G0 = V
	lj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[650])))
	if lj != 1 {
		goto e7
	}
	IG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[652])))
	acS = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[649])))
	acT = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[651])))
	b9 = base.B2i32(IG == 1) & base.F64_eq(acS, acT)
ab:
	m.G0 = V + 32
	if b9 == 0 {
		goto e8
	}
	IL = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[653]))) = IL
	IM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[654]))) = IM
	Fn2643(m, b+14848, b+9680, 68448, 1450088)
	a = m.M
	u9 = m.ExcPending
	if u9 != 0 {
		goto a
	}
	lk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = lk
	ll = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = ll
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = ll
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = lk
	IN = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[655]))) = IN
	IO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[656]))) = IO
	Fn2643(m, b+14848, b+9664, 87904, 1450160)
	a = m.M
	va = m.ExcPending
	if va != 0 {
		goto a
	}
	lm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = lm
	ln = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = ln
	cW = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[657]))) = cW
	cX = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[658]))) = cX
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[659]))) = cW
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[660]))) = cX
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[661]))) = cW
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[662]))) = cX
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[663]))) = cW
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[664]))) = cX
	IP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[665]))) = IP
	IQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[666]))) = IQ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[667]))) = ln
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[668]))) = lm
	Fn186(m, l4, l1, b+9648, b+9632, b+9616, b+9600)
	a = m.M
	vb = m.ExcPending
	if vb != 0 {
		goto a
	}
	lo = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(lo+-1) {
		goto e9
	}
	ss = *(*float64)(unsafe.Add(a, uint32(l4)))
	st = float64(0)
	if base.F64_gt(ss, st)|base.F64_lt(ss, st) == 1 {
		goto bk
	}
	goto E
aY:
	Ik = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = Ik
	Il = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = Il
	Fn2643(m, b+14848, b+1360, 68448, 1445192)
	a = m.M
	u2 = m.ExcPending
	if u2 != 0 {
		goto a
	}
	ld = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = ld
	le = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = le
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = le
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = ld
	Im = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = Im
	In = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = In
	Fn2643(m, b+14848, b+1344, 87904, 1445264)
	a = m.M
	u3 = m.ExcPending
	if u3 != 0 {
		goto a
	}
	lf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = lf
	lg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = lg
	Io = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = Io
	Ip = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = Ip
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = lg
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = lf
	Fn383(m, b+12640, l1, b+1328, b+1312)
	a = m.M
	u4 = m.ExcPending
	if u4 != 0 {
		goto a
	}
	Iq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = Iq
	Ir = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = Ir
	Is = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = Is
	It = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = It
	Iu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = Iu
	Iv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = Iv
	Iw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = Iw
	Ix = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = Ix
	Iy = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = Iy
	Iz = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = Iz
	Fn138(m, l0, l1, b+1296, b+1280, b+1264, b+1248, b+1232)
	a = m.M
	u5 = m.ExcPending
	if u5 != 0 {
		goto a
	}
	goto b
aW:
	HF = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = HF
	HG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = HG
	Fn2643(m, b+14848, b+1104, 87904, 1424672)
	a = m.M
	uK = m.ExcPending
	if uK != 0 {
		goto a
	}
	k1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = k1
	k2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = k2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = k2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = k1
	HH = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = HH
	HI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = HI
	Fn2643(m, b+14848, b+1088, 87872, 1424744)
	a = m.M
	uL = m.ExcPending
	if uL != 0 {
		goto a
	}
	k3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = k3
	k4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = k4
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = k4
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = k3
	Fn113(m, l2, l1, b+1072)
	a = m.M
	uM = m.ExcPending
	if uM != 0 {
		goto a
	}
	uN = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if uN == 0 {
		goto dt
	}
	HJ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = HJ
	HK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = HK
	HL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = HL
	HM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = HM
	Fn1562(m, b+14848, b+1056, 68448, b+1040, 1424816, 1)
	a = m.M
	uO = m.ExcPending
	if uO != 0 {
		goto a
	}
	HN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = HN
	HO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = HO
	gf = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if gf != 33 {
		goto fa
	}
	HP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = HP
	HQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = HQ
	uP = 0
	uQ = m.G0
	e = uQ - 48
	m.G0 = e
	gg = *(*int32)(unsafe.Add(a, _consts[2]))
	acQ = *(*float64)(unsafe.Add(a, uint32(b+1024)))
	dm = gg + base.I32_trunc_sat_f64_u(acQ)
	uR = *(*int32)(unsafe.Add(a, uint32(dm)))
	if uR == uP {
		goto fb
	}
	uS = *(*int32)(unsafe.Add(a, uint32(dm)+8))
	if uS != 0 {
		goto fc
	}
fb:
	k5 = 0
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = k5
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = k5
o:
	k7 = *(*int64)(unsafe.Add(a, uint32(e)+40))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = k7
	HR = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = HR
	gh = base.I32_wrap_i64(k7)
	if gh == 33 {
		goto fd
	}
	if gh != 6 {
		goto fe
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[669]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[670]))) = 4665034322607079424
bl:
	m.G0 = e + 48
	HU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[669])))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = HU
	HV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[670])))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = HV
	uU = Fn2624(m, b+1008, 7560, 8)
	a = m.M
	eZ = base.F64_convert_i32_s(uU)
ff:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = eZ
	if base.F64_eq(eZ, float64(0)) != 0 {
		goto fg
	}
	HW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = HW
	HX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = HX
	Fn777(m, b+14848, b+272)
	a = m.M
	uV = m.ExcPending
	if uV != 0 {
		goto a
	}
	k8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	if 1 < uint64(k8+-1) {
		goto fh
	}
	sp = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	sq = float64(0)
	if base.F64_gt(sp, sq)|base.F64_lt(sp, sq) == 1 {
		goto bm
	}
	goto y
u:
	ee = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[671]))) = ee
	Fm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[672]))) = Fm
	Fn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[673]))) = Fn
	kl = 4628011567076605952
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[674]))) = kl
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[675]))) = kl
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[676]))) = ee
	t4 = m.G0
	A = t4 - 32
	m.G0 = A
	km = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[673])))
	if km != ee {
		goto fi
	}
	Fo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[676])))
	aby = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[672])))
	abz = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[675])))
	bP = base.B2i32(Fo == 1) & base.F64_eq(aby, abz)
ac:
	m.G0 = A + 32
	if bP != 0 {
		goto e6
	}
	ef = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[677]))) = ef
	Ft = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[678]))) = Ft
	Fu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[679]))) = Fu
	kn = 4628293042053316608
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[680]))) = kn
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[681]))) = kn
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[682]))) = ef
	t6 = m.G0
	B = t6 - 32
	m.G0 = B
	ko = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[679])))
	if ko != ef {
		goto fj
	}
	Fv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[682])))
	abC = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[678])))
	abD = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[681])))
	bQ = base.B2i32(Fv == 1) & base.F64_eq(abC, abD)
ad:
	m.G0 = B + 32
	if bQ != 0 {
		goto e2
	}
	eg = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[683]))) = eg
	FA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[684]))) = FA
	FB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[685]))) = FB
	kp = 4617315517961601024
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[686]))) = kp
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[687]))) = kp
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[688]))) = eg
	t8 = m.G0
	C = t8 - 32
	m.G0 = C
	kq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[685])))
	if kq != eg {
		goto fk
	}
	FC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[688])))
	abG = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[684])))
	abH = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[687])))
	bR = base.B2i32(FC == 1) & base.F64_eq(abG, abH)
ae:
	m.G0 = C + 32
	if bR != 0 {
		goto eV
	}
	eh = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[689]))) = eh
	FH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[690]))) = FH
	FI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[691]))) = FI
	kr = 4618441417868443648
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[692]))) = kr
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[693]))) = kr
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[694]))) = eh
	ua = m.G0
	D = ua - 32
	m.G0 = D
	ks = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[691])))
	if ks != eh {
		goto fl
	}
	FJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[694])))
	abK = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[690])))
	abL = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[693])))
	bS = base.B2i32(FJ == 1) & base.F64_eq(abK, abL)
af:
	m.G0 = D + 32
	if bS != 0 {
		goto eS
	}
	ei = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[695]))) = ei
	FO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[696]))) = FO
	FP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[697]))) = FP
	kt = 4623507967449235456
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[698]))) = kt
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[699]))) = kt
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[700]))) = ei
	uc = m.G0
	E = uc - 32
	m.G0 = E
	ku = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[697])))
	if ku != ei {
		goto fm
	}
	FQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[700])))
	abO = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[696])))
	abP = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[699])))
	bT = base.B2i32(FQ == 1) & base.F64_eq(abO, abP)
ag:
	m.G0 = E + 32
	if bT != 0 {
		goto eR
	}
	ej = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[701]))) = ej
	FV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[702]))) = FV
	FW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[703]))) = FW
	kv = 4616189618054758400
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[704]))) = kv
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[705]))) = kv
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[706]))) = ej
	ue = m.G0
	F = ue - 32
	m.G0 = F
	kw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[703])))
	if kw != ej {
		goto fn
	}
	FX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[706])))
	abS = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[702])))
	abT = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[705])))
	bU = base.B2i32(FX == 1) & base.F64_eq(abS, abT)
ah:
	m.G0 = F + 32
	if bU != 0 {
		goto eN
	}
	ek = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[707]))) = ek
	F2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[708]))) = F2
	F3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[709]))) = F3
	kx = 4622382067542392832
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[710]))) = kx
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[711]))) = kx
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[712]))) = ek
	ug = m.G0
	G = ug - 32
	m.G0 = G
	ky = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[709])))
	if ky != ek {
		goto fo
	}
	F4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[712])))
	abW = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[708])))
	abX = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[711])))
	bV = base.B2i32(F4 == 1) & base.F64_eq(abW, abX)
ai:
	m.G0 = G + 32
	if bV != 0 {
		goto eM
	}
	el = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[713]))) = el
	F9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[714]))) = F9
	Ga = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[715]))) = Ga
	kz = 4619567317775286272
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[716]))) = kz
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[717]))) = kz
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[718]))) = el
	ui = m.G0
	H = ui - 32
	m.G0 = H
	kA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[715])))
	if kA != el {
		goto fp
	}
	Gb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[718])))
	ab0 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[714])))
	ab1 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[717])))
	bW = base.B2i32(Gb == 1) & base.F64_eq(ab0, ab1)
aj:
	m.G0 = H + 32
	if bW != 0 {
		goto eL
	}
	em = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[719]))) = em
	Gg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[720]))) = Gg
	Gh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[721]))) = Gh
	kB = 4620693217682128896
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[722]))) = kB
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[723]))) = kB
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[724]))) = em
	uk = m.G0
	I = uk - 32
	m.G0 = I
	kC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[721])))
	if kC != em {
		goto fq
	}
	Gi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[724])))
	ab4 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[720])))
	ab5 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[723])))
	bX = base.B2i32(Gi == 1) & base.F64_eq(ab4, ab5)
ak:
	m.G0 = I + 32
	if bX != 0 {
		goto eK
	}
	en = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[725]))) = en
	Gn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[726]))) = Gn
	Go = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[727]))) = Go
	kD = 4622945017495814144
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[728]))) = kD
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[729]))) = kD
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[730]))) = en
	um = m.G0
	J = um - 32
	m.G0 = J
	kE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[727])))
	if kE != en {
		goto fr
	}
	Gp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[730])))
	ab8 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[726])))
	ab9 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[729])))
	bY = base.B2i32(Gp == 1) & base.F64_eq(ab8, ab9)
al:
	m.G0 = J + 32
	if bY != 0 {
		goto eJ
	}
	eo = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[731]))) = eo
	Gu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[732]))) = Gu
	Gv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[733]))) = Gv
	kF = 4621819117588971520
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[734]))) = kF
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[735]))) = kF
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[736]))) = eo
	uo = m.G0
	K = uo - 32
	m.G0 = K
	kG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[733])))
	if kG != eo {
		goto fs
	}
	Gw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[736])))
	acc = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[732])))
	acd = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[735])))
	bZ = base.B2i32(Gw == 1) & base.F64_eq(acc, acd)
am:
	m.G0 = K + 32
	if bZ != 0 {
		goto eI
	}
	ep = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[737]))) = ep
	GB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[738]))) = GB
	GC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[739]))) = GC
	kH = 4621256167635550208
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[740]))) = kH
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[741]))) = kH
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[742]))) = ep
	uq = m.G0
	L = uq - 32
	m.G0 = L
	kI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[739])))
	if kI != ep {
		goto ft
	}
	GD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[742])))
	acg = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[738])))
	ach = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[741])))
	b0 = base.B2i32(GD == 1) & base.F64_eq(acg, ach)
an:
	m.G0 = L + 32
	if b0 != 0 {
		goto eE
	}
	eq = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[743]))) = eq
	GI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[744]))) = GI
	GJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[745]))) = GJ
	kJ = 4624070917402656768
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[746]))) = kJ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[747]))) = kJ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[748]))) = eq
	us = m.G0
	N = us - 32
	m.G0 = N
	kK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[745])))
	if kK != eq {
		goto fu
	}
	GK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[748])))
	ack = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[744])))
	acl = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[747])))
	b1 = base.B2i32(GK == 1) & base.F64_eq(ack, acl)
ao:
	m.G0 = N + 32
	if b1 != 0 {
		goto eD
	}
	er = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[749]))) = er
	GP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[750]))) = GP
	GQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[751]))) = GQ
	kL = 4624633867356078080
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[752]))) = kL
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[753]))) = kL
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[754]))) = er
	uu = m.G0
	O = uu - 32
	m.G0 = O
	kM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[751])))
	if kM != er {
		goto fv
	}
	GR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[754])))
	aco = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[750])))
	acp = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[753])))
	b2 = base.B2i32(GR == 1) & base.F64_eq(aco, acp)
ap:
	m.G0 = O + 32
	if b2 != 0 {
		goto eC
	}
	es = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[755]))) = es
	GW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[756]))) = GW
	GX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[757]))) = GX
	kN = 4626041242239631360
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[758]))) = kN
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[759]))) = kN
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[760]))) = es
	uw = m.G0
	P = uw - 32
	m.G0 = P
	kO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[757])))
	if kO != es {
		goto fw
	}
	GY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[760])))
	acs = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[756])))
	act = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[759])))
	b3 = base.B2i32(GY == 1) & base.F64_eq(acs, act)
aq:
	m.G0 = P + 32
	if b3 != 0 {
		goto eB
	}
	et = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[761]))) = et
	G4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[762]))) = G4
	G5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[763]))) = G5
	kP = 4629418941960159232
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[764]))) = kP
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[765]))) = kP
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[766]))) = et
	uy = m.G0
	Q = uy - 32
	m.G0 = Q
	kQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[763])))
	if kQ != et {
		goto fx
	}
	G6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[766])))
	acw = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[762])))
	acx = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[765])))
	b4 = base.B2i32(G6 == 1) & base.F64_eq(acw, acx)
ar:
	m.G0 = Q + 32
	if b4 != 0 {
		goto eA
	}
	eu = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[767]))) = eu
	Hb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[768]))) = Hb
	Hc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[769]))) = Hc
	kR = 4626885667169763328
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[770]))) = kR
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[771]))) = kR
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[772]))) = eu
	uA = m.G0
	R = uA - 32
	m.G0 = R
	kS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[769])))
	if kS != eu {
		goto fy
	}
	Hd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[772])))
	acA = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[768])))
	acB = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[771])))
	b5 = base.B2i32(Hd == 1) & base.F64_eq(acA, acB)
as:
	m.G0 = R + 32
	if b5 != 0 {
		goto ez
	}
	ev = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[773]))) = ev
	Hi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[774]))) = Hi
	Hj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[775]))) = Hj
	kT = 4627448617123184640
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[776]))) = kT
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[777]))) = kT
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[778]))) = ev
	uC = m.G0
	S = uC - 32
	m.G0 = S
	kU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[775])))
	if kU != ev {
		goto fz
	}
	Hk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[778])))
	acE = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[774])))
	acF = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[777])))
	b6 = base.B2i32(Hk == 1) & base.F64_eq(acE, acF)
at:
	m.G0 = S + 32
	if b6 != 0 {
		goto d7
	}
	ew = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[779]))) = ew
	Hp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+4032)) = Hp
	Hq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+4040)) = Hq
	kV = 4629137466983448576
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[780]))) = kV
	*(*int64)(unsafe.Add(a, uint32(b)+4016)) = kV
	*(*int64)(unsafe.Add(a, uint32(b)+4024)) = ew
	bk = b + 4032
	aJ = b + 4016
	uE = m.G0
	T = uE - 32
	m.G0 = T
	kW = *(*int64)(unsafe.Add(a, uint32(bk)+8))
	if kW != ew {
		goto fA
	}
	Hr = *(*int64)(unsafe.Add(a, uint32(aJ)+8))
	acI = *(*float64)(unsafe.Add(a, uint32(bk)))
	acJ = *(*float64)(unsafe.Add(a, uint32(aJ)))
	b7 = base.B2i32(Hr == 1) & base.F64_eq(acI, acJ)
au:
	m.G0 = T + 32
	if b7 != 0 {
		goto dH
	}
	ex = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[781]))) = ex
	Hw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = Hw
	Hx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = Hx
	kX = 4628855992006737920
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[782]))) = kX
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = kX
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = ex
	bl = b + 3360
	aK = b + 3344
	uG = m.G0
	U = uG - 32
	m.G0 = U
	kY = *(*int64)(unsafe.Add(a, uint32(bl)+8))
	if kY != ex {
		goto fB
	}
	Hy = *(*int64)(unsafe.Add(a, uint32(aK)+8))
	acM = *(*float64)(unsafe.Add(a, uint32(bl)))
	acN = *(*float64)(unsafe.Add(a, uint32(aK)))
	b8 = base.B2i32(Hy == 1) & base.F64_eq(acM, acN)
av:
	m.G0 = U + 32
	if b8 == 0 {
		goto du
	}
	HD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = HD
	HE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = HE
	Fn2643(m, b+14848, b+3328, 87904, 1463336)
	a = m.M
	uI = m.ExcPending
	if uI != 0 {
		goto a
	}
	kZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = kZ
	k0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = k0
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = k0
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = kZ
	Fn2530(m, b+3312)
	a = m.M
	uJ = m.ExcPending
	if uJ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bR:
	bO = base.I32_trunc_sat_f64_u(bL)
	bj = base.I32_wrap_i64(ed)
	if bj != 1 {
		goto fC
	}
	if bO == 16 {
		goto aW
	}
fC:
	t3 = base.B2i32(bj != 1)
	if bj != 1 {
		goto fD
	}
	if bO == 0 {
		goto aX
	}
fD:
	if bj != 1 {
		goto fE
	}
	if bO == 1 {
		goto aY
	}
fE:
	if bj != 1 {
		goto u
	}
	if bO == 3 {
		goto bS
	}
	goto u
fi:
	fB = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[676])))
	fC = base.I32_wrap_i64(km)
	if fC&-129 != 67 {
		goto fF
	}
	if fB&-129 == 67 {
		Fp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[673])))
		*(*int64)(unsafe.Add(a, uint32(A)+24)) = Fp
		Fq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[672])))
		*(*int64)(unsafe.Add(a, uint32(A)+16)) = Fq
		Fr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[675])))
		*(*int64)(unsafe.Add(a, uint32(A))) = Fr
		Fs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[676])))
		*(*int64)(unsafe.Add(a, uint32(A)+8)) = Fs
		t5 = Fn2625(m, A+16, A)
		a = m.M
		bP = t5
		goto ac
	}
fF:
	if fC != fB {
		bP = 0
		goto ac
	}
	abA = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[672])))
	abB = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[675])))
	bP = base.B2i32(base.I32_trunc_sat_f64_u(abA) == base.I32_trunc_sat_f64_u(abB))
	goto ac
fj:
	fD = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[682])))
	fE = base.I32_wrap_i64(ko)
	if fE&-129 != 67 {
		goto fG
	}
	if fD&-129 == 67 {
		Fw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[679])))
		*(*int64)(unsafe.Add(a, uint32(B)+24)) = Fw
		Fx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[678])))
		*(*int64)(unsafe.Add(a, uint32(B)+16)) = Fx
		Fy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[681])))
		*(*int64)(unsafe.Add(a, uint32(B))) = Fy
		Fz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[682])))
		*(*int64)(unsafe.Add(a, uint32(B)+8)) = Fz
		t7 = Fn2625(m, B+16, B)
		a = m.M
		bQ = t7
		goto ad
	}
fG:
	if fE != fD {
		bQ = 0
		goto ad
	}
	abE = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[678])))
	abF = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[681])))
	bQ = base.B2i32(base.I32_trunc_sat_f64_u(abE) == base.I32_trunc_sat_f64_u(abF))
	goto ad
fk:
	fF = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[688])))
	fG = base.I32_wrap_i64(kq)
	if fG&-129 != 67 {
		goto fH
	}
	if fF&-129 == 67 {
		FD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[685])))
		*(*int64)(unsafe.Add(a, uint32(C)+24)) = FD
		FE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[684])))
		*(*int64)(unsafe.Add(a, uint32(C)+16)) = FE
		FF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[687])))
		*(*int64)(unsafe.Add(a, uint32(C))) = FF
		FG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[688])))
		*(*int64)(unsafe.Add(a, uint32(C)+8)) = FG
		t9 = Fn2625(m, C+16, C)
		a = m.M
		bR = t9
		goto ae
	}
fH:
	if fG != fF {
		bR = 0
		goto ae
	}
	abI = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[684])))
	abJ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[687])))
	bR = base.B2i32(base.I32_trunc_sat_f64_u(abI) == base.I32_trunc_sat_f64_u(abJ))
	goto ae
fl:
	fH = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[694])))
	fI = base.I32_wrap_i64(ks)
	if fI&-129 != 67 {
		goto fI
	}
	if fH&-129 == 67 {
		FK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[691])))
		*(*int64)(unsafe.Add(a, uint32(D)+24)) = FK
		FL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[690])))
		*(*int64)(unsafe.Add(a, uint32(D)+16)) = FL
		FM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[693])))
		*(*int64)(unsafe.Add(a, uint32(D))) = FM
		FN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[694])))
		*(*int64)(unsafe.Add(a, uint32(D)+8)) = FN
		ub = Fn2625(m, D+16, D)
		a = m.M
		bS = ub
		goto af
	}
fI:
	if fI != fH {
		bS = 0
		goto af
	}
	abM = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[690])))
	abN = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[693])))
	bS = base.B2i32(base.I32_trunc_sat_f64_u(abM) == base.I32_trunc_sat_f64_u(abN))
	goto af
fm:
	fJ = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[700])))
	fK = base.I32_wrap_i64(ku)
	if fK&-129 != 67 {
		goto fJ
	}
	if fJ&-129 == 67 {
		FR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[697])))
		*(*int64)(unsafe.Add(a, uint32(E)+24)) = FR
		FS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[696])))
		*(*int64)(unsafe.Add(a, uint32(E)+16)) = FS
		FT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[699])))
		*(*int64)(unsafe.Add(a, uint32(E))) = FT
		FU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[700])))
		*(*int64)(unsafe.Add(a, uint32(E)+8)) = FU
		ud = Fn2625(m, E+16, E)
		a = m.M
		bT = ud
		goto ag
	}
fJ:
	if fK != fJ {
		bT = 0
		goto ag
	}
	abQ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[696])))
	abR = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[699])))
	bT = base.B2i32(base.I32_trunc_sat_f64_u(abQ) == base.I32_trunc_sat_f64_u(abR))
	goto ag
fn:
	fL = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[706])))
	fM = base.I32_wrap_i64(kw)
	if fM&-129 != 67 {
		goto fK
	}
	if fL&-129 == 67 {
		FY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[703])))
		*(*int64)(unsafe.Add(a, uint32(F)+24)) = FY
		FZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[702])))
		*(*int64)(unsafe.Add(a, uint32(F)+16)) = FZ
		F0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[705])))
		*(*int64)(unsafe.Add(a, uint32(F))) = F0
		F1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[706])))
		*(*int64)(unsafe.Add(a, uint32(F)+8)) = F1
		uf = Fn2625(m, F+16, F)
		a = m.M
		bU = uf
		goto ah
	}
fK:
	if fM != fL {
		bU = 0
		goto ah
	}
	abU = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[702])))
	abV = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[705])))
	bU = base.B2i32(base.I32_trunc_sat_f64_u(abU) == base.I32_trunc_sat_f64_u(abV))
	goto ah
fo:
	fN = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[712])))
	fO = base.I32_wrap_i64(ky)
	if fO&-129 != 67 {
		goto fL
	}
	if fN&-129 == 67 {
		F5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[709])))
		*(*int64)(unsafe.Add(a, uint32(G)+24)) = F5
		F6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[708])))
		*(*int64)(unsafe.Add(a, uint32(G)+16)) = F6
		F7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[711])))
		*(*int64)(unsafe.Add(a, uint32(G))) = F7
		F8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[712])))
		*(*int64)(unsafe.Add(a, uint32(G)+8)) = F8
		uh = Fn2625(m, G+16, G)
		a = m.M
		bV = uh
		goto ai
	}
fL:
	if fO != fN {
		bV = 0
		goto ai
	}
	abY = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[708])))
	abZ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[711])))
	bV = base.B2i32(base.I32_trunc_sat_f64_u(abY) == base.I32_trunc_sat_f64_u(abZ))
	goto ai
fp:
	fP = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[718])))
	fQ = base.I32_wrap_i64(kA)
	if fQ&-129 != 67 {
		goto fM
	}
	if fP&-129 == 67 {
		Gc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[715])))
		*(*int64)(unsafe.Add(a, uint32(H)+24)) = Gc
		Gd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[714])))
		*(*int64)(unsafe.Add(a, uint32(H)+16)) = Gd
		Ge = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[717])))
		*(*int64)(unsafe.Add(a, uint32(H))) = Ge
		Gf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[718])))
		*(*int64)(unsafe.Add(a, uint32(H)+8)) = Gf
		uj = Fn2625(m, H+16, H)
		a = m.M
		bW = uj
		goto aj
	}
fM:
	if fQ != fP {
		bW = 0
		goto aj
	}
	ab2 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[714])))
	ab3 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[717])))
	bW = base.B2i32(base.I32_trunc_sat_f64_u(ab2) == base.I32_trunc_sat_f64_u(ab3))
	goto aj
fq:
	fR = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[724])))
	fS = base.I32_wrap_i64(kC)
	if fS&-129 != 67 {
		goto fN
	}
	if fR&-129 == 67 {
		Gj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[721])))
		*(*int64)(unsafe.Add(a, uint32(I)+24)) = Gj
		Gk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[720])))
		*(*int64)(unsafe.Add(a, uint32(I)+16)) = Gk
		Gl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[723])))
		*(*int64)(unsafe.Add(a, uint32(I))) = Gl
		Gm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[724])))
		*(*int64)(unsafe.Add(a, uint32(I)+8)) = Gm
		ul = Fn2625(m, I+16, I)
		a = m.M
		bX = ul
		goto ak
	}
fN:
	if fS != fR {
		bX = 0
		goto ak
	}
	ab6 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[720])))
	ab7 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[723])))
	bX = base.B2i32(base.I32_trunc_sat_f64_u(ab6) == base.I32_trunc_sat_f64_u(ab7))
	goto ak
fr:
	fT = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[730])))
	fU = base.I32_wrap_i64(kE)
	if fU&-129 != 67 {
		goto fO
	}
	if fT&-129 == 67 {
		Gq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[727])))
		*(*int64)(unsafe.Add(a, uint32(J)+24)) = Gq
		Gr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[726])))
		*(*int64)(unsafe.Add(a, uint32(J)+16)) = Gr
		Gs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[729])))
		*(*int64)(unsafe.Add(a, uint32(J))) = Gs
		Gt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[730])))
		*(*int64)(unsafe.Add(a, uint32(J)+8)) = Gt
		un = Fn2625(m, J+16, J)
		a = m.M
		bY = un
		goto al
	}
fO:
	if fU != fT {
		bY = 0
		goto al
	}
	aca = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[726])))
	acb = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[729])))
	bY = base.B2i32(base.I32_trunc_sat_f64_u(aca) == base.I32_trunc_sat_f64_u(acb))
	goto al
fs:
	fV = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[736])))
	fW = base.I32_wrap_i64(kG)
	if fW&-129 != 67 {
		goto fP
	}
	if fV&-129 == 67 {
		Gx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[733])))
		*(*int64)(unsafe.Add(a, uint32(K)+24)) = Gx
		Gy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[732])))
		*(*int64)(unsafe.Add(a, uint32(K)+16)) = Gy
		Gz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[735])))
		*(*int64)(unsafe.Add(a, uint32(K))) = Gz
		GA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[736])))
		*(*int64)(unsafe.Add(a, uint32(K)+8)) = GA
		up = Fn2625(m, K+16, K)
		a = m.M
		bZ = up
		goto am
	}
fP:
	if fW != fV {
		bZ = 0
		goto am
	}
	ace = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[732])))
	acf = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[735])))
	bZ = base.B2i32(base.I32_trunc_sat_f64_u(ace) == base.I32_trunc_sat_f64_u(acf))
	goto am
ft:
	fX = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[742])))
	fY = base.I32_wrap_i64(kI)
	if fY&-129 != 67 {
		goto fQ
	}
	if fX&-129 == 67 {
		GE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[739])))
		*(*int64)(unsafe.Add(a, uint32(L)+24)) = GE
		GF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[738])))
		*(*int64)(unsafe.Add(a, uint32(L)+16)) = GF
		GG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[741])))
		*(*int64)(unsafe.Add(a, uint32(L))) = GG
		GH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[742])))
		*(*int64)(unsafe.Add(a, uint32(L)+8)) = GH
		ur = Fn2625(m, L+16, L)
		a = m.M
		b0 = ur
		goto an
	}
fQ:
	if fY != fX {
		b0 = 0
		goto an
	}
	aci = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[738])))
	acj = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[741])))
	b0 = base.B2i32(base.I32_trunc_sat_f64_u(aci) == base.I32_trunc_sat_f64_u(acj))
	goto an
fu:
	fZ = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[748])))
	f0 = base.I32_wrap_i64(kK)
	if f0&-129 != 67 {
		goto fR
	}
	if fZ&-129 == 67 {
		GL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[745])))
		*(*int64)(unsafe.Add(a, uint32(N)+24)) = GL
		GM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[744])))
		*(*int64)(unsafe.Add(a, uint32(N)+16)) = GM
		GN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[747])))
		*(*int64)(unsafe.Add(a, uint32(N))) = GN
		GO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[748])))
		*(*int64)(unsafe.Add(a, uint32(N)+8)) = GO
		ut = Fn2625(m, N+16, N)
		a = m.M
		b1 = ut
		goto ao
	}
fR:
	if f0 != fZ {
		b1 = 0
		goto ao
	}
	acm = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[744])))
	acn = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[747])))
	b1 = base.B2i32(base.I32_trunc_sat_f64_u(acm) == base.I32_trunc_sat_f64_u(acn))
	goto ao
fv:
	f1 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[754])))
	f2 = base.I32_wrap_i64(kM)
	if f2&-129 != 67 {
		goto fS
	}
	if f1&-129 == 67 {
		GS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[751])))
		*(*int64)(unsafe.Add(a, uint32(O)+24)) = GS
		GT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[750])))
		*(*int64)(unsafe.Add(a, uint32(O)+16)) = GT
		GU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[753])))
		*(*int64)(unsafe.Add(a, uint32(O))) = GU
		GV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[754])))
		*(*int64)(unsafe.Add(a, uint32(O)+8)) = GV
		uv = Fn2625(m, O+16, O)
		a = m.M
		b2 = uv
		goto ap
	}
fS:
	if f2 != f1 {
		b2 = 0
		goto ap
	}
	acq = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[750])))
	acr = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[753])))
	b2 = base.B2i32(base.I32_trunc_sat_f64_u(acq) == base.I32_trunc_sat_f64_u(acr))
	goto ap
fw:
	f3 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[760])))
	f4 = base.I32_wrap_i64(kO)
	if f4&-129 != 67 {
		goto fT
	}
	if f3&-129 == 67 {
		GZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[757])))
		*(*int64)(unsafe.Add(a, uint32(P)+24)) = GZ
		G1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[756])))
		*(*int64)(unsafe.Add(a, uint32(P)+16)) = G1
		G2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[759])))
		*(*int64)(unsafe.Add(a, uint32(P))) = G2
		G3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[760])))
		*(*int64)(unsafe.Add(a, uint32(P)+8)) = G3
		ux = Fn2625(m, P+16, P)
		a = m.M
		b3 = ux
		goto aq
	}
fT:
	if f4 != f3 {
		b3 = 0
		goto aq
	}
	acu = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[756])))
	acv = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[759])))
	b3 = base.B2i32(base.I32_trunc_sat_f64_u(acu) == base.I32_trunc_sat_f64_u(acv))
	goto aq
fx:
	f5 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[766])))
	f6 = base.I32_wrap_i64(kQ)
	if f6&-129 != 67 {
		goto fU
	}
	if f5&-129 == 67 {
		G7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[763])))
		*(*int64)(unsafe.Add(a, uint32(Q)+24)) = G7
		G8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[762])))
		*(*int64)(unsafe.Add(a, uint32(Q)+16)) = G8
		G9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[765])))
		*(*int64)(unsafe.Add(a, uint32(Q))) = G9
		Ha = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[766])))
		*(*int64)(unsafe.Add(a, uint32(Q)+8)) = Ha
		uz = Fn2625(m, Q+16, Q)
		a = m.M
		b4 = uz
		goto ar
	}
fU:
	if f6 != f5 {
		b4 = 0
		goto ar
	}
	acy = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[762])))
	acz = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[765])))
	b4 = base.B2i32(base.I32_trunc_sat_f64_u(acy) == base.I32_trunc_sat_f64_u(acz))
	goto ar
fy:
	f7 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[772])))
	f8 = base.I32_wrap_i64(kS)
	if f8&-129 != 67 {
		goto fV
	}
	if f7&-129 == 67 {
		He = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[769])))
		*(*int64)(unsafe.Add(a, uint32(R)+24)) = He
		Hf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[768])))
		*(*int64)(unsafe.Add(a, uint32(R)+16)) = Hf
		Hg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[771])))
		*(*int64)(unsafe.Add(a, uint32(R))) = Hg
		Hh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[772])))
		*(*int64)(unsafe.Add(a, uint32(R)+8)) = Hh
		uB = Fn2625(m, R+16, R)
		a = m.M
		b5 = uB
		goto as
	}
fV:
	if f8 != f7 {
		b5 = 0
		goto as
	}
	acC = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[768])))
	acD = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[771])))
	b5 = base.B2i32(base.I32_trunc_sat_f64_u(acC) == base.I32_trunc_sat_f64_u(acD))
	goto as
fz:
	f9 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[778])))
	ga = base.I32_wrap_i64(kU)
	if ga&-129 != 67 {
		goto fW
	}
	if f9&-129 == 67 {
		Hl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[775])))
		*(*int64)(unsafe.Add(a, uint32(S)+24)) = Hl
		Hm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[774])))
		*(*int64)(unsafe.Add(a, uint32(S)+16)) = Hm
		Hn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[777])))
		*(*int64)(unsafe.Add(a, uint32(S))) = Hn
		Ho = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[778])))
		*(*int64)(unsafe.Add(a, uint32(S)+8)) = Ho
		uD = Fn2625(m, S+16, S)
		a = m.M
		b6 = uD
		goto at
	}
fW:
	if ga != f9 {
		b6 = 0
		goto at
	}
	acG = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[774])))
	acH = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[777])))
	b6 = base.B2i32(base.I32_trunc_sat_f64_u(acG) == base.I32_trunc_sat_f64_u(acH))
	goto at
fA:
	gb = *(*int32)(unsafe.Add(a, uint32(aJ)+8))
	gc = base.I32_wrap_i64(kW)
	if gc&-129 != 67 {
		goto fX
	}
	if gb&-129 == 67 {
		Hs = *(*int64)(unsafe.Add(a, uint32(bk)+8))
		*(*int64)(unsafe.Add(a, uint32(T)+24)) = Hs
		Ht = *(*int64)(unsafe.Add(a, uint32(bk)))
		*(*int64)(unsafe.Add(a, uint32(T)+16)) = Ht
		Hu = *(*int64)(unsafe.Add(a, uint32(aJ)))
		*(*int64)(unsafe.Add(a, uint32(T))) = Hu
		Hv = *(*int64)(unsafe.Add(a, uint32(aJ)+8))
		*(*int64)(unsafe.Add(a, uint32(T)+8)) = Hv
		uF = Fn2625(m, T+16, T)
		a = m.M
		b7 = uF
		goto au
	}
fX:
	if gc != gb {
		b7 = 0
		goto au
	}
	acK = *(*float64)(unsafe.Add(a, uint32(bk)))
	acL = *(*float64)(unsafe.Add(a, uint32(aJ)))
	b7 = base.B2i32(base.I32_trunc_sat_f64_u(acK) == base.I32_trunc_sat_f64_u(acL))
	goto au
fB:
	gd = *(*int32)(unsafe.Add(a, uint32(aK)+8))
	ge = base.I32_wrap_i64(kY)
	if ge&-129 != 67 {
		goto fY
	}
	if gd&-129 == 67 {
		Hz = *(*int64)(unsafe.Add(a, uint32(bl)+8))
		*(*int64)(unsafe.Add(a, uint32(U)+24)) = Hz
		HA = *(*int64)(unsafe.Add(a, uint32(bl)))
		*(*int64)(unsafe.Add(a, uint32(U)+16)) = HA
		HB = *(*int64)(unsafe.Add(a, uint32(aK)))
		*(*int64)(unsafe.Add(a, uint32(U))) = HB
		HC = *(*int64)(unsafe.Add(a, uint32(aK)+8))
		*(*int64)(unsafe.Add(a, uint32(U)+8)) = HC
		uH = Fn2625(m, U+16, U)
		a = m.M
		b8 = uH
		goto av
	}
fY:
	if ge != gd {
		b8 = 0
		goto av
	}
	acO = *(*float64)(unsafe.Add(a, uint32(bl)))
	acP = *(*float64)(unsafe.Add(a, uint32(aK)))
	b8 = base.B2i32(base.I32_trunc_sat_f64_u(acO) == base.I32_trunc_sat_f64_u(acP))
	goto av
fa:
	if gf == 6 {
		goto fZ
	}
	so = float64(0)
f0:
	eZ = so
	goto ff
fc:
	uT = *(*int32)(unsafe.Add(a, uint32(dm)+4))
	aH = *(*int64)(unsafe.Add(a, uint32(gg+uT)))
	if aH == 0 {
		k6 = 0
		*(*int64)(unsafe.Add(a, uint32(e)+40)) = k6
		*(*int64)(unsafe.Add(a, uint32(e)+32)) = k6
		goto o
	}
	if !(18444492273895866367 < uint64(aH)) {
		*(*int64)(unsafe.Add(a, uint32(e)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(e)+32)) = aH
		goto o
	}
	if aH&4398046511104 != 0 {
		Fn2513(m, e+32, aH)
		a = m.M
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = int64(uint64(aH)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(aH))
	goto o
fe:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[669]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[670]))) = 4665051914793123840
	goto bl
fd:
	HS = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(e))) = HS
	HT = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = HT
	Fn1314(m, e+32, e)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[669]))) = 195
	acR = *(*float64)(unsafe.Add(a, uint32(e)+32))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[670]))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(acR))
	goto bl
fZ:
	so = float64(1)
	goto f0
fg:
	sr = *(*float64)(unsafe.Add(a, uint32(l2)))
	u1 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	switch u1 {
	case 0:
		goto f1
	default:
		goto D
	case 7:
		goto f2
	}
bm:
	H0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = H0
	H1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = H1
	H2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = H2
	H3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = H3
	Fn383(m, b+14848, l1, b+240, b+224)
	a = m.M
	uX = m.ExcPending
	if uX != 0 {
		goto a
	}
	H4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = H4
	H5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = H5
	uY = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if uY == 0 {
		goto ds
	}
	k9 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[783]))) = k9
	la = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[784]))) = la
	H6 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	H7 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = la
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = k9
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = H7
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = H6
	Fn1562(m, b+14848, b+208, 87784, b+192, 1424888, 1)
	a = m.M
	uZ = m.ExcPending
	if uZ != 0 {
		goto a
	}
	H8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = H8
	H9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = H9
	lb = 7
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = lb
	lc = 0
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = lc
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[785]))) = lb
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[786]))) = lc
	Ia = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = Ia
	Ib = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = Ib
	Ic = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Ic
	Id = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = Id
	Ie = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = Ie
	If = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = If
	Ig = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = Ig
	Ih = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = Ih
	Fn138(m, b+14848, l1, b+176, b+160, b+144, b+128, b+112)
	a = m.M
	u0 = m.ExcPending
	if u0 != 0 {
		goto a
	}
	Ii = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = Ii
	Ij = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(l3))) = Ij
	goto g
fh:
	if k8 == 0 {
		goto y
	}
	HY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = HY
	HZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = HZ
	uW = Fn2518(m, b+256)
	a = m.M
	if uW == 0 {
		goto y
	}
	goto bm
f1:
	if base.I32_trunc_sat_f64_u(sr) != 0 {
		goto D
	}
	goto c
f2:
	if base.I32_trunc_sat_f64_u(sr) == 0 {
		goto c
	}
	goto D
e8:
	IZ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = IZ
	I0 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = I0
	I1 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[787]))) = I1
	I2 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[788]))) = I2
	Fn2643(m, b+14848, b+9376, 68448, 1450592)
	a = m.M
	vf = m.ExcPending
	if vf != 0 {
		goto a
	}
	lp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = lp
	lq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = lq
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = lq
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = lp
	I3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[789]))) = I3
	I4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[790]))) = I4
	Fn2643(m, b+14848, b+9360, 87976, 1450664)
	a = m.M
	vg = m.ExcPending
	if vg != 0 {
		goto a
	}
	lr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = lr
	ls = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = ls
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = ls
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = lr
	I5 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[791]))) = I5
	I6 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[792]))) = I6
	Fn2643(m, b+14848, b+9344, 87904, 1450736)
	a = m.M
	vh = m.ExcPending
	if vh != 0 {
		goto a
	}
	I7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = I7
	I8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = I8
	I9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[793]))) = I9
	Ja = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[794]))) = Ja
	Fn2643(m, b+14848, b+9328, 87936, 1450808)
	a = m.M
	vi = m.ExcPending
	if vi != 0 {
		goto a
	}
	lt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = lt
	lu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = lu
	Jb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[795]))) = Jb
	Jc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[796]))) = Jc
	Jd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[797]))) = Jd
	Je = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[798]))) = Je
	Jf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[799]))) = Jf
	Jg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[800]))) = Jg
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[801]))) = lt
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[802]))) = lu
	Fn186(m, b+14848, l1, b+9312, b+9296, b+9280, b+9264)
	a = m.M
	vj = m.ExcPending
	if vj != 0 {
		goto a
	}
	Jh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = Jh
	Ji = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = Ji
	vk = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	if vk == 0 {
		goto dq
	}
	Jj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[803]))) = Jj
	Jk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[804]))) = Jk
	Jl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[805]))) = Jl
	Jm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[806]))) = Jm
	Fn1562(m, b+14848, b+9248, 87936, b+9232, 1450880, 1)
	a = m.M
	vl = m.ExcPending
	if vl != 0 {
		goto a
	}
	goto a9
e7:
	gi = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[652])))
	gj = base.I32_wrap_i64(lj)
	if gj&-129 != 67 {
		goto f3
	}
	if gi&-129 == 67 {
		IH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[650])))
		*(*int64)(unsafe.Add(a, uint32(V)+24)) = IH
		II = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[649])))
		*(*int64)(unsafe.Add(a, uint32(V)+16)) = II
		IJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[651])))
		*(*int64)(unsafe.Add(a, uint32(V))) = IJ
		IK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[652])))
		*(*int64)(unsafe.Add(a, uint32(V)+8)) = IK
		u8 = Fn2625(m, V+16, V)
		a = m.M
		b9 = u8
		goto ab
	}
f3:
	if gj != gi {
		b9 = 0
		goto ab
	}
	acU = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[649])))
	acV = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[651])))
	b9 = base.B2i32(base.I32_trunc_sat_f64_u(acU) == base.I32_trunc_sat_f64_u(acV))
	goto ab
bk:
	vd = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if vd == 0 {
		goto dr
	}
	IT = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[807]))) = IT
	IU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[808]))) = IU
	IV = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[809]))) = IV
	IW = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[810]))) = IW
	Fn1562(m, b+14848, b+9568, 87936, b+9552, 1450232, 1)
	a = m.M
	ve = m.ExcPending
	if ve != 0 {
		goto a
	}
	IX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = IX
	IY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = IY
	bE = b + 12688
	goto l
e9:
	if lo == 0 {
		goto E
	}
	IR = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[811]))) = IR
	IS = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[812]))) = IS
	vc = Fn2518(m, b+9584)
	a = m.M
	if vc == 0 {
		goto E
	}
	goto bk
e3:
	gk = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[642])))
	gl = base.I32_wrap_i64(lx)
	if gl&-129 != 67 {
		goto f4
	}
	if gk&-129 == 67 {
		Js = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[640])))
		*(*int64)(unsafe.Add(a, uint32(W)+24)) = Js
		Jt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[639])))
		*(*int64)(unsafe.Add(a, uint32(W)+16)) = Jt
		Ju = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[641])))
		*(*int64)(unsafe.Add(a, uint32(W))) = Ju
		Jv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[642])))
		*(*int64)(unsafe.Add(a, uint32(W)+8)) = Jv
		vo = Fn2625(m, W+16, W)
		a = m.M
		bm = vo
		goto aa
	}
f4:
	if gl != gk {
		bm = 0
		goto aa
	}
	acY = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[639])))
	acZ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[641])))
	bm = base.B2i32(base.I32_trunc_sat_f64_u(acY) == base.I32_trunc_sat_f64_u(acZ))
	goto aa
bj:
	JA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = JA
	JB = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = JB
	JC = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[813]))) = JC
	JD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[814]))) = JD
	Fn2643(m, b+14848, b+9120, 68448, 1450952)
	a = m.M
	vq = m.ExcPending
	if vq != 0 {
		goto a
	}
	ly = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = ly
	lz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = lz
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = lz
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = ly
	JE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[815]))) = JE
	JF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[816]))) = JF
	Fn2643(m, b+14848, b+9104, 87904, 1451024)
	a = m.M
	vr = m.ExcPending
	if vr != 0 {
		goto a
	}
	lA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = lA
	lB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = lB
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = 37
	e0 = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = e0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = lA
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = lB
	g = d + l1
	lC = int64(*(*uint8)(unsafe.Add(a, uint32(g)+400)))
	ac1 = *(*float64)(unsafe.Add(a, uint32(g)+392))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = ac1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = lC
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[817]))) = lC
	JG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[818]))) = JG
	Fn2643(m, b+14848, b+9088, 69792, 1451096)
	a = m.M
	vs = m.ExcPending
	if vs != 0 {
		goto a
	}
	lD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = lD
	lE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = lE
	JH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[819]))) = JH
	JI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[820]))) = JI
	JJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[821]))) = JJ
	JK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[822]))) = JK
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[823]))) = lE
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[824]))) = lD
	Fn74(m, b+14848, l1, b+9072, b+9056, b+9040)
	a = m.M
	vt = m.ExcPending
	if vt != 0 {
		goto a
	}
	JL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = JL
	JM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = JM
	vu = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	if vu == 0 {
		goto dp
	}
	JN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[825]))) = JN
	JO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[826]))) = JO
	JP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[827]))) = JP
	JQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[828]))) = JQ
	Fn1562(m, b+12512, b+9024, 87856, b+9008, 1451168, 1)
	a = m.M
	vv = m.ExcPending
	if vv != 0 {
		goto a
	}
	JR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = JR
	JS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = JS
	ac2 = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(g)+2008)) = ac2
	JT = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*uint8)(unsafe.Add(a, uint32(g)+2016)) = uint8(JT)
	vw = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if uint32(vw) < 3 {
		goto aw
	}
	vx = 0
	gn = *(*int32)(unsafe.Add(a, _consts[220]))
	if gn == vx {
		goto aw
	}
	if uint32(l1) < uint32(gn) {
		goto f5
	}
	vy = *(*int32)(unsafe.Add(a, _consts[221]))
	gp = int32(uint32(l1) >> 5)
	gq = vy + gp&134217472 + gp&224
	JU = *(*int64)(unsafe.Add(a, uint32(gq)))
	JV = *(*int64)(unsafe.Add(a, uint32(gq)+16))
	if JU&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(JV^-1) == 0 {
		goto aw
	}
f5:
	vz = *(*int32)(unsafe.Add(a, _consts[222]))
	vA = 1
	*(*uint8)(unsafe.Add(a, uint32(vz+int32(uint32(l1)>>9)))) = uint8(vA)
aw:
	lF = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = lF
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = e0
	vB = 2
	*(*uint8)(unsafe.Add(a, uint32(g)+2032)) = uint8(vB)
	*(*int64)(unsafe.Add(a, uint32(g)+2024)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = lF
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = e0
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2064)))
	bM = *(*float64)(unsafe.Add(a, uint32(g)+2056))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = bM
	ez = base.I64_extend_i32_u(bn) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = ez
	JW = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[829]))) = JW
	JX = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[830]))) = JX
	Fn2643(m, b+12448, b+8992, 68448, 1451240)
	a = m.M
	vC = m.ExcPending
	if vC != 0 {
		goto a
	}
	JY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[831]))) = JY
	JZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[832]))) = JZ
	Fn782(m, b+14848, b+8976)
	a = m.M
	vD = m.ExcPending
	if vD != 0 {
		goto a
	}
	lG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	if 1 < uint64(lG+-1) {
		goto f6
	}
	sw = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	sx = float64(0)
	if base.F64_gt(sw, sx)|base.F64_lt(sw, sx) == 1 {
		goto bn
	}
	goto I
e5:
	if ey == 0 {
		goto m
	}
	Jy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[833]))) = Jy
	Jz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[834]))) = Jz
	vp = Fn2518(m, b+9136)
	a = m.M
	if vp == 0 {
		goto m
	}
	goto bj
bn:
	*(*uint8)(unsafe.Add(a, uint32(g)+2080)) = uint8(bn)
	*(*float64)(unsafe.Add(a, uint32(g)+2072)) = bM
	if uint32(bn&255) < 3 {
		goto ax
	}
	vF = 0
	gr = *(*int32)(unsafe.Add(a, _consts[220]))
	if gr == vF {
		goto ax
	}
	if uint32(l1) < uint32(gr) {
		goto f7
	}
	vG = *(*int32)(unsafe.Add(a, _consts[221]))
	gs = int32(uint32(l1) >> 5)
	gt = vG + gs&134217472 + gs&224
	J2 = *(*int64)(unsafe.Add(a, uint32(gt)))
	J3 = *(*int64)(unsafe.Add(a, uint32(gt)+16))
	if J2&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(J3^-1) == 0 {
		goto ax
	}
f7:
	vH = *(*int32)(unsafe.Add(a, _consts[222]))
	vI = 1
	*(*uint8)(unsafe.Add(a, uint32(vH+int32(uint32(l1)>>9)))) = uint8(vI)
ax:
	J4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[835]))) = J4
	J5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[836]))) = J5
	Fn2643(m, b+12400, b+8944, 93304, 1451312)
	a = m.M
	vJ = m.ExcPending
	if vJ != 0 {
		goto a
	}
	J6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[837]))) = J6
	J7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[838]))) = J7
	Fn658(m, b+12384, b+8928)
	a = m.M
	vK = m.ExcPending
	if vK != 0 {
		goto a
	}
	e1 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	*(*float64)(unsafe.Add(a, uint32(g)+2056)) = e1
	cY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*uint8)(unsafe.Add(a, uint32(g)+2064)) = uint8(cY)
	if uint32(base.I32_wrap_i64(cY)) <= 2 {
		fd = e1
		eJ = cY
		goto H
	}
	tb = e1
	pX = cY
	goto ba
f6:
	if lG == 0 {
		goto I
	}
	J0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[839]))) = J0
	J1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[840]))) = J1
	vE = Fn2518(m, b+8960)
	a = m.M
	if vE == 0 {
		goto I
	}
	goto bn
eW:
	gu = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[612])))
	gv = base.I32_wrap_i64(lJ)
	if gv&-129 != 67 {
		goto f8
	}
	if gu&-129 == 67 {
		Kb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[610])))
		*(*int64)(unsafe.Add(a, uint32(X)+24)) = Kb
		Kc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[609])))
		*(*int64)(unsafe.Add(a, uint32(X)+16)) = Kc
		Kd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[611])))
		*(*int64)(unsafe.Add(a, uint32(X))) = Kd
		Ke = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[612])))
		*(*int64)(unsafe.Add(a, uint32(X)+8)) = Ke
		vM = Fn2625(m, X+16, X)
		a = m.M
		ca = vM
		goto Y
	}
f8:
	if gv != gu {
		ca = 0
		goto Y
	}
	ac5 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[609])))
	ac6 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[611])))
	ca = base.B2i32(base.I32_trunc_sat_f64_u(ac5) == base.I32_trunc_sat_f64_u(ac6))
	goto Y
bh:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = a5
	do = int32(*(*uint8)(unsafe.Add(a, uint32(i)+2064)))
	ac7 = *(*float64)(unsafe.Add(a, uint32(i)+2056))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = ac7
	lK = base.I64_extend_i32_u(do) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = lK
	Kh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = Kh
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = lK
	if 1 < uint32((do+-1)&255) {
		goto f9
	}
	sz = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	sA = float64(0)
	if base.F64_gt(sz, sA)|base.F64_lt(sz, sA) == 1 {
		goto bo
	}
p:
	eA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = eA
	KL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = KL
	if 1 < uint64(eA+-1) {
		goto ga
	}
	sB = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	sC = float64(0)
	if base.F64_gt(sB, sC)|base.F64_lt(sB, sC) != 1 {
		goto ay
	}
	goto e
eX:
	if dn&255 == 0 {
		goto e
	}
	Kf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[841]))) = Kf
	Kg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[842]))) = Kg
	vN = Fn2518(m, b+8592)
	a = m.M
	if vN == 0 {
		goto e
	}
	goto bh
bo:
	Kk = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[843]))) = Kk
	Kl = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[844]))) = Kl
	Fn2643(m, b+14848, b+8560, 68448, 1454264)
	a = m.M
	vP = m.ExcPending
	if vP != 0 {
		goto a
	}
	lL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = lL
	lM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = lM
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = lM
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = lL
	Km = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[845]))) = Km
	Kn = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[846]))) = Kn
	Fn2643(m, b+14848, b+8544, 87904, 1454336)
	a = m.M
	vQ = m.ExcPending
	if vQ != 0 {
		goto a
	}
	lN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = lN
	lO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = lO
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = a5
	lP = int64(*(*uint8)(unsafe.Add(a, uint32(i)+2032)))
	ac8 = *(*float64)(unsafe.Add(a, uint32(i)+2024))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = ac8
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = lP
	Ko = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[847]))) = Ko
	Kp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[848]))) = Kp
	Kq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[849]))) = Kq
	Kr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[850]))) = Kr
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[851]))) = lP
	Ks = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[852]))) = Ks
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[853]))) = lO
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[854]))) = lN
	Fn692(m, b+14848, l1, b+8528, b+8512, b+8496, b+8480)
	a = m.M
	vR = m.ExcPending
	if vR != 0 {
		goto a
	}
	lQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = lQ
	lR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = lR
	lS = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[855]))) = lS
	lT = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[856]))) = lT
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[857]))) = lS
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[858]))) = lT
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[859]))) = lR
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[860]))) = lQ
	vS = m.G0
	Y = vS - 32
	m.G0 = Y
	lU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[858])))
	if lU != 1 {
		goto gb
	}
	Kt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[860])))
	ac9 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[857])))
	ada = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[859])))
	cb = base.B2i32(Kt == 1) & base.F64_eq(ac9, ada)
az:
	m.G0 = Y + 32
	if cb != 0 {
		goto gc
	}
	vU = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if vU == 0 {
		goto do
	}
	Ky = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[861]))) = Ky
	Kz = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[862]))) = Kz
	KA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[863]))) = KA
	KB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[864]))) = KB
	Fn1562(m, b+14848, b+8432, 87856, b+8416, 1454408, 1)
	a = m.M
	vV = m.ExcPending
	if vV != 0 {
		goto a
	}
	KC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = KC
	KD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = KD
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = a5
	add = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(i)+2008)) = add
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = 37
	KE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*uint8)(unsafe.Add(a, uint32(i)+2016)) = uint8(KE)
	vW = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if uint32(vW) < 3 {
		goto aA
	}
	vX = 0
	gy = *(*int32)(unsafe.Add(a, _consts[220]))
	if gy == vX {
		goto aA
	}
	if uint32(l1) < uint32(gy) {
		goto gd
	}
	vY = *(*int32)(unsafe.Add(a, _consts[221]))
	gz = int32(uint32(l1) >> 5)
	gA = vY + gz&134217472 + gz&224
	KF = *(*int64)(unsafe.Add(a, uint32(gA)))
	KG = *(*int64)(unsafe.Add(a, uint32(gA)+16))
	if KF&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(KG^-1) == 0 {
		goto aA
	}
gd:
	vZ = *(*int32)(unsafe.Add(a, _consts[222]))
	v0 = 1
	*(*uint8)(unsafe.Add(a, uint32(vZ+int32(uint32(l1)>>9)))) = uint8(v0)
aA:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = a5
	KH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[865]))) = KH
	KI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[866]))) = KI
	Fn2643(m, b+14848, b+8400, 93304, 1454480)
	a = m.M
	v1 = m.ExcPending
	if v1 != 0 {
		goto a
	}
	lV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = lV
	lW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = lW
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[867]))) = lW
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[868]))) = lV
	Fn658(m, b+12512, b+8384)
	a = m.M
	v2 = m.ExcPending
	if v2 != 0 {
		goto a
	}
	ade = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*float64)(unsafe.Add(a, uint32(i)+2056)) = ade
	lX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*uint8)(unsafe.Add(a, uint32(i)+2064)) = uint8(lX)
	if uint32(base.I32_wrap_i64(lX)) < 3 {
		goto aB
	}
	v3 = 0
	gB = *(*int32)(unsafe.Add(a, _consts[220]))
	if gB == v3 {
		goto aB
	}
	if uint32(l1) < uint32(gB) {
		goto ge
	}
	v4 = *(*int32)(unsafe.Add(a, _consts[221]))
	gC = int32(uint32(l1) >> 5)
	gD = v4 + gC&134217472 + gC&224
	KJ = *(*int64)(unsafe.Add(a, uint32(gD)))
	KK = *(*int64)(unsafe.Add(a, uint32(gD)+16))
	if KJ&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(KK^-1) == 0 {
		goto aB
	}
ge:
	v5 = *(*int32)(unsafe.Add(a, _consts[222]))
	v6 = 1
	*(*uint8)(unsafe.Add(a, uint32(v5+int32(uint32(l1)>>9)))) = uint8(v6)
aB:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = a5
	v7 = 2
	*(*uint8)(unsafe.Add(a, uint32(i)+2032)) = uint8(v7)
	*(*int64)(unsafe.Add(a, uint32(i)+2024)) = 0
	lY = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = lY
	lZ = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = lZ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = lZ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = lY
	goto p
f9:
	if do&255 == 0 {
		goto p
	}
	Ki = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[869]))) = Ki
	Kj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[870]))) = Kj
	vO = Fn2518(m, b+8576)
	a = m.M
	if vO == 0 {
		goto p
	}
	goto bo
gc:
	l5 = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = l5
	l6 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = l6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = l6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = l5
	goto p
gb:
	gw = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[860])))
	gx = base.I32_wrap_i64(lU)
	if gx&-129 != 67 {
		goto gf
	}
	if gw&-129 == 67 {
		Ku = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[858])))
		*(*int64)(unsafe.Add(a, uint32(Y)+24)) = Ku
		Kv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[857])))
		*(*int64)(unsafe.Add(a, uint32(Y)+16)) = Kv
		Kw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[859])))
		*(*int64)(unsafe.Add(a, uint32(Y))) = Kw
		Kx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[860])))
		*(*int64)(unsafe.Add(a, uint32(Y)+8)) = Kx
		vT = Fn2625(m, Y+16, Y)
		a = m.M
		cb = vT
		goto az
	}
gf:
	if gx != gw {
		cb = 0
		goto az
	}
	adb = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[857])))
	adc = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[859])))
	cb = base.B2i32(base.I32_trunc_sat_f64_u(adb) == base.I32_trunc_sat_f64_u(adc))
	goto az
ay:
	gE = int32(*(*uint8)(unsafe.Add(a, _consts[3])))
	gF = 72
	gG = int32(*(*uint16)(unsafe.Add(a, uint32(gE<<1)+uint32(_consts[4]))))
	dp = gE * 12
	cc = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[5])))
	v9 = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[6])))
	if uint32(v9) <= uint32(cc) {
		goto gg
	}
	*(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[5]))) = cc + gG
	wa = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*uint8)(unsafe.Add(a, uint32(wa+int32(uint32(cc)>>4)))) = uint8(gF)
	bo = cc
gh:
	cd = d + bo
	*(*int64)(unsafe.Add(a, uint32(cd)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(cd)+4)) = bo + 16
	*(*int32)(unsafe.Add(a, uint32(cd))) = 0
	KO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[871]))) = KO
	KP = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[872]))) = KP
	p = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[872])))
	l7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[871])))
	l8 = l7 + -1
	if 3 < uint64(l8) {
		goto aC
	}
	switch base.I32_wrap_i64(l8) {
	default:
	case 1, 2:
		goto aC
	case 3:
		goto gi
	}
	l9 = base.I64_reinterpret_f64(p)
	if 18444492273895866367 < uint64(l9) {
		goto gj
	}
	ma = l9
gk:
	cZ = ma
bp:
	we = 0
	wf = *(*int32)(unsafe.Add(a, _consts[2]))
	gK = wf + bo
	*(*int32)(unsafe.Add(a, uint32(gK))) = 1
	if cZ == 0 {
		goto gl
	}
	mc = cZ
gm:
	*(*int64)(unsafe.Add(a, uint32(gK+we)+16)) = mc
	*(*int32)(unsafe.Add(a, uint32(cd))) = 1
	ay = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[873]))) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[874]))) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[875]))) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[876]))) = ay
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[877]))) = base.F64_convert_i32_u(bo)
	md = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[878]))) = md
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[879]))) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[880]))) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[881]))) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[882]))) = ay
	KQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	KR = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[883]))) = md
	KS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[877])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[884]))) = KS
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[885]))) = KR
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[886]))) = KQ
	Fn702(m, b+14848, l1, b+8336, b+8320, b+8304, b+8288)
	a = m.M
	wg = m.ExcPending
	if wg != 0 {
		goto a
	}
	goto e
ga:
	if eA == 0 {
		goto ay
	}
	KM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[887]))) = KM
	KN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[888]))) = KN
	v8 = Fn2518(m, b+8368)
	a = m.M
	if v8 != 0 {
		goto e
	}
	goto ay
gg:
	wb = Fn2534(m, gG, gF)
	a = m.M
	bo = wb
	goto gh
aC:
	cZ = l7<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(p)) | -2251799813685248
	goto bp
gi:
	if base.F64_ge(p, float64(0)) == 0 {
		goto gn
	}
	if base.F64_lt(p, float64(4.294967296e+09)) != 0 {
		goto aC
	}
gn:
	if base.F64_ge(p, float64(2.251799813685248e+15)) == 0 {
		goto bq
	}
	if base.F64_lt(p, float64(2.251804108652544e+15)) == 0 {
		goto bq
	}
	gJ = base.I32_trunc_sat_f64_u(base.F64_add(p, float64(-2.251799813685248e+15)))
gp:
	cZ = base.I64_extend_i32_u(gJ) | -2212217395085312
	goto bp
gj:
	ma = 9221120237041090560
	goto gk
bq:
	wc = 0
	gH = Fn2512(m, wc, 4)
	a = m.M
	wd = *(*int32)(unsafe.Add(a, _consts[2]))
	dq = gH + wd
	mb = base.I64_trunc_sat_f64_u(base.F64_abs(p))
	*(*int64)(unsafe.Add(a, uint32(dq)+8)) = mb
	*(*int32)(unsafe.Add(a, uint32(dq))) = base.F64_lt(p, float64(0))
	if uint64(mb) < 4294967296 {
		goto gq
	}
	gI = 2
gr:
	*(*int32)(unsafe.Add(a, uint32(dq)+4)) = gI
	gJ = gH
	goto gp
gq:
	gI = 1
	goto gr
gl:
	mc = -2243003720663040
	goto gm
eZ:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = 0
	goto e0
eY:
	gL = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[624])))
	gM = base.I32_wrap_i64(mk)
	if gM&-129 != 67 {
		goto gs
	}
	if gL&-129 == 67 {
		K2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[622])))
		*(*int64)(unsafe.Add(a, uint32(Z)+24)) = K2
		K3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[621])))
		*(*int64)(unsafe.Add(a, uint32(Z)+16)) = K3
		K4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[623])))
		*(*int64)(unsafe.Add(a, uint32(Z))) = K4
		K5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[624])))
		*(*int64)(unsafe.Add(a, uint32(Z)+8)) = K5
		wl = Fn2625(m, Z+16, Z)
		a = m.M
		ce = wl
		goto Z
	}
gs:
	if gM != gL {
		ce = 0
		goto Z
	}
	adh = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[621])))
	adi = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[623])))
	ce = base.B2i32(base.I32_trunc_sat_f64_u(adh) == base.I32_trunc_sat_f64_u(adi))
	goto Z
bi:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = 0
	aU = b + 12656
	goto i
e1:
	if mp == 0 {
		goto K
	}
	Lg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[633])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[889]))) = Lg
	Lh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[634])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[890]))) = Lh
	wp = Fn2518(m, b+8128)
	a = m.M
	if wp == 0 {
		goto K
	}
	goto bi
eT:
	gN = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[606])))
	gO = base.I32_wrap_i64(ms)
	if gO&-129 != 67 {
		goto gt
	}
	if gN&-129 == 67 {
		Ll = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[604])))
		*(*int64)(unsafe.Add(a, uint32(aa)+24)) = Ll
		Lm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[603])))
		*(*int64)(unsafe.Add(a, uint32(aa)+16)) = Lm
		Ln = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[605])))
		*(*int64)(unsafe.Add(a, uint32(aa))) = Ln
		Lo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[606])))
		*(*int64)(unsafe.Add(a, uint32(aa)+8)) = Lo
		wr = Fn2625(m, aa+16, aa)
		a = m.M
		cf = wr
		goto X
	}
gt:
	if gO != gN {
		cf = 0
		goto X
	}
	adl = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[603])))
	adm = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[605])))
	cf = base.B2i32(base.I32_trunc_sat_f64_u(adl) == base.I32_trunc_sat_f64_u(adm))
	goto X
bg:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = e3
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(o)+2064)))
	adn = *(*float64)(unsafe.Add(a, uint32(o)+2056))
	*(*float64)(unsafe.Add(a, uint32(l4))) = adn
	mt = base.I64_extend_i32_u(ds) & 255
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = mt
	Lr = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = Lr
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = mt
	if 1 < uint32((ds+-1)&255) {
		goto gu
	}
	sG = *(*float64)(unsafe.Add(a, uint32(l4)))
	sH = float64(0)
	if base.F64_gt(sG, sH)|base.F64_lt(sG, sH) == 1 {
		goto br
	}
q:
	eB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = eB
	LV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = LV
	if 1 < uint64(eB+-1) {
		goto gv
	}
	sI = *(*float64)(unsafe.Add(a, uint32(l2)))
	sJ = float64(0)
	if base.F64_gt(sI, sJ)|base.F64_lt(sI, sJ) != 1 {
		goto aD
	}
	goto d
eU:
	if dr&255 == 0 {
		goto d
	}
	Lp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[891]))) = Lp
	Lq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[892]))) = Lq
	ws = Fn2518(m, b+7600)
	a = m.M
	if ws == 0 {
		goto d
	}
	goto bg
br:
	Lu = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = Lu
	Lv = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = Lv
	Lw = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[893]))) = Lw
	Lx = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[894]))) = Lx
	Fn2643(m, b+14848, b+7568, 87904, 1455920)
	a = m.M
	wu = m.ExcPending
	if wu != 0 {
		goto a
	}
	mu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = mu
	mv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = mv
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = e3
	mw = int64(*(*uint8)(unsafe.Add(a, uint32(o)+2032)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = mw
	ado = *(*float64)(unsafe.Add(a, uint32(o)+2024))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = ado
	Ly = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[895]))) = Ly
	Lz = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[896]))) = Lz
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[897]))) = mv
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[898]))) = mu
	LA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[899]))) = LA
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[900]))) = mw
	Fn693(m, b+14848, l1, b+7552, b+7536, b+7520)
	a = m.M
	wv = m.ExcPending
	if wv != 0 {
		goto a
	}
	LB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = LB
	LC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(l4))) = LC
	mx = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[901]))) = mx
	my = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[902]))) = my
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[903]))) = my
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[904]))) = mx
	LD = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[905]))) = LD
	LE = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[906]))) = LE
	ww = m.G0
	ab = ww - 32
	m.G0 = ab
	mz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[903])))
	if mz != 1 {
		goto gw
	}
	LF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[906])))
	adp = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[904])))
	adq = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[905])))
	cg = base.B2i32(LF == 1) & base.F64_eq(adp, adq)
aE:
	m.G0 = ab + 32
	if cg != 0 {
		goto gx
	}
	wy = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if wy == 0 {
		goto dn
	}
	LK = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[907]))) = LK
	LL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[908]))) = LL
	LM = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[909]))) = LM
	LN = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[910]))) = LN
	Fn1562(m, b+14848, b+7472, 87856, b+7456, 1455992, 1)
	a = m.M
	wz = m.ExcPending
	if wz != 0 {
		goto a
	}
	LO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = LO
	LP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = LP
	adt = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(o)+2008)) = adt
	LQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*uint8)(unsafe.Add(a, uint32(o)+2016)) = uint8(LQ)
	wA = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if uint32(wA) < 3 {
		goto aF
	}
	wB = 0
	gR = *(*int32)(unsafe.Add(a, _consts[220]))
	if gR == wB {
		goto aF
	}
	if uint32(l1) < uint32(gR) {
		goto gy
	}
	wC = *(*int32)(unsafe.Add(a, _consts[221]))
	gS = int32(uint32(l1) >> 5)
	gT = wC + gS&134217472 + gS&224
	LR = *(*int64)(unsafe.Add(a, uint32(gT)))
	LS = *(*int64)(unsafe.Add(a, uint32(gT)+16))
	if LR&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(LS^-1) == 0 {
		goto aF
	}
gy:
	wD = *(*int32)(unsafe.Add(a, _consts[222]))
	wE = 1
	*(*uint8)(unsafe.Add(a, uint32(wD+int32(uint32(l1)>>9)))) = uint8(wE)
aF:
	wF = 7
	*(*uint8)(unsafe.Add(a, uint32(o)+2064)) = uint8(wF)
	*(*int64)(unsafe.Add(a, uint32(o)+2056)) = 0
	wG = 0
	gU = *(*int32)(unsafe.Add(a, _consts[220]))
	if gU == wG {
		goto bs
	}
	if uint32(l1) < uint32(gU) {
		goto gz
	}
	wH = *(*int32)(unsafe.Add(a, _consts[221]))
	gV = int32(uint32(l1) >> 5)
	gW = wH + gV&134217472 + gV&224
	LT = *(*int64)(unsafe.Add(a, uint32(gW)))
	LU = *(*int64)(unsafe.Add(a, uint32(gW)+16))
	if LT&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(LU^-1) == 0 {
		goto bs
	}
gz:
	wI = *(*int32)(unsafe.Add(a, _consts[222]))
	wJ = 1
	*(*uint8)(unsafe.Add(a, uint32(wI+int32(uint32(l1)>>9)))) = uint8(wJ)
bs:
	mA = 2
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = mA
	mB = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(l2))) = mB
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = mB
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = mA
	goto q
gu:
	if ds&255 == 0 {
		goto q
	}
	Ls = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[911]))) = Ls
	Lt = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[912]))) = Lt
	wt = Fn2518(m, b+7584)
	a = m.M
	if wt == 0 {
		goto q
	}
	goto br
gx:
	mC = 2
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = mC
	mD = 0
	*(*int64)(unsafe.Add(a, uint32(l2))) = mD
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = mD
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = mC
	goto q
gw:
	gP = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[906])))
	gQ = base.I32_wrap_i64(mz)
	if gQ&-129 != 67 {
		goto gA
	}
	if gP&-129 == 67 {
		LG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[903])))
		*(*int64)(unsafe.Add(a, uint32(ab)+24)) = LG
		LH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[904])))
		*(*int64)(unsafe.Add(a, uint32(ab)+16)) = LH
		LI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[905])))
		*(*int64)(unsafe.Add(a, uint32(ab))) = LI
		LJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[906])))
		*(*int64)(unsafe.Add(a, uint32(ab)+8)) = LJ
		wx = Fn2625(m, ab+16, ab)
		a = m.M
		cg = wx
		goto aE
	}
gA:
	if gQ != gP {
		cg = 0
		goto aE
	}
	adr = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[904])))
	ads = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[905])))
	cg = base.B2i32(base.I32_trunc_sat_f64_u(adr) == base.I32_trunc_sat_f64_u(ads))
	goto aE
aD:
	gX = int32(*(*uint8)(unsafe.Add(a, _consts[3])))
	gY = 72
	gZ = int32(*(*uint16)(unsafe.Add(a, uint32(gX<<1)+uint32(_consts[4]))))
	dt = gX * 12
	ch = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[5])))
	wL = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[6])))
	if uint32(wL) <= uint32(ch) {
		goto gB
	}
	*(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[5]))) = ch + gZ
	wM = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*uint8)(unsafe.Add(a, uint32(wM+int32(uint32(ch)>>4)))) = uint8(gY)
	bp = ch
gC:
	ci = d + bp
	*(*int64)(unsafe.Add(a, uint32(ci)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(ci)+4)) = bp + 16
	*(*int32)(unsafe.Add(a, uint32(ci))) = 0
	LY = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[913]))) = LY
	LZ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[914]))) = LZ
	q = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[914])))
	mE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[913])))
	mF = mE + -1
	if 3 < uint64(mF) {
		goto aG
	}
	switch base.I32_wrap_i64(mF) {
	default:
	case 1, 2:
		goto aG
	case 3:
		goto gD
	}
	mG = base.I64_reinterpret_f64(q)
	if 18444492273895866367 < uint64(mG) {
		goto gE
	}
	mH = mG
gF:
	c0 = mH
bt:
	wQ = 0
	wR = *(*int32)(unsafe.Add(a, _consts[2]))
	g3 = wR + bp
	*(*int32)(unsafe.Add(a, uint32(g3))) = 1
	if c0 == 0 {
		goto gG
	}
	mJ = c0
gH:
	*(*int64)(unsafe.Add(a, uint32(g3+wQ)+16)) = mJ
	*(*int32)(unsafe.Add(a, uint32(ci))) = 1
	az = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[915]))) = az
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[916]))) = az
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[917]))) = az
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[918]))) = az
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[919]))) = base.F64_convert_i32_u(bp)
	mK = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[920]))) = mK
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[921]))) = az
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[922]))) = az
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[923]))) = az
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[924]))) = az
	L0 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	L2 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[925]))) = mK
	L3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[919])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[926]))) = L3
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[927]))) = L2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[928]))) = L0
	Fn702(m, b+14848, l1, b+7408, b+7392, b+7376, b+7360)
	a = m.M
	wS = m.ExcPending
	if wS != 0 {
		goto a
	}
	goto d
gv:
	if eB == 0 {
		goto aD
	}
	LW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[929]))) = LW
	LX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[930]))) = LX
	wK = Fn2518(m, b+7440)
	a = m.M
	if wK != 0 {
		goto d
	}
	goto aD
gB:
	wN = Fn2534(m, gZ, gY)
	a = m.M
	bp = wN
	goto gC
aG:
	c0 = mE<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(q)) | -2251799813685248
	goto bt
gD:
	if base.F64_ge(q, float64(0)) == 0 {
		goto gI
	}
	if base.F64_lt(q, float64(4.294967296e+09)) != 0 {
		goto aG
	}
gI:
	if base.F64_ge(q, float64(2.251799813685248e+15)) == 0 {
		goto bu
	}
	if base.F64_lt(q, float64(2.251804108652544e+15)) == 0 {
		goto bu
	}
	g2 = base.I32_trunc_sat_f64_u(base.F64_add(q, float64(-2.251799813685248e+15)))
gJ:
	c0 = base.I64_extend_i32_u(g2) | -2212217395085312
	goto bt
gE:
	mH = 9221120237041090560
	goto gF
bu:
	wO = 0
	g0 = Fn2512(m, wO, 4)
	a = m.M
	wP = *(*int32)(unsafe.Add(a, _consts[2]))
	du = g0 + wP
	mI = base.I64_trunc_sat_f64_u(base.F64_abs(q))
	*(*int64)(unsafe.Add(a, uint32(du)+8)) = mI
	*(*int32)(unsafe.Add(a, uint32(du))) = base.F64_lt(q, float64(0))
	if uint64(mI) < 4294967296 {
		goto gK
	}
	g1 = 2
gL:
	*(*int32)(unsafe.Add(a, uint32(du)+4)) = g1
	g2 = g0
	goto gJ
gK:
	g1 = 1
	goto gL
gG:
	mJ = -2243003720663040
	goto gH
eP:
	MJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[931]))) = MJ
	MK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[932]))) = MK
	ML = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[933]))) = ML
	MM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[934]))) = MM
	MN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[935]))) = MN
	MO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[936]))) = MO
	MP = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[937]))) = MP
	MQ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[938]))) = MQ
	Fn131(m, b+14848, l1, b+6992, b+6976, b+6960, b+6944)
	a = m.M
	w3 = m.ExcPending
	if w3 != 0 {
		goto a
	}
	MR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = MR
	MS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = MS
	goto eQ
eO:
	g4 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[572])))
	g5 = base.I32_wrap_i64(mT)
	if g5&-129 != 67 {
		goto gM
	}
	if g4&-129 == 67 {
		Mq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[570])))
		*(*int64)(unsafe.Add(a, uint32(ac)+24)) = Mq
		Mr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[569])))
		*(*int64)(unsafe.Add(a, uint32(ac)+16)) = Mr
		Ms = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[571])))
		*(*int64)(unsafe.Add(a, uint32(ac))) = Ms
		Mt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[572])))
		*(*int64)(unsafe.Add(a, uint32(ac)+8)) = Mt
		wZ = Fn2625(m, ac+16, ac)
		a = m.M
		cj = wZ
		goto W
	}
gM:
	if g5 != g4 {
		cj = 0
		goto W
	}
	adw = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[569])))
	adx = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[571])))
	cj = base.B2i32(base.I32_trunc_sat_f64_u(adw) == base.I32_trunc_sat_f64_u(adx))
	goto W
eG:
	if 9218868437227405311 < base.I64_reinterpret_f64(a6)&9223372036854775807 {
		g9 = 0
		goto gN
	}
	sK = float64(4.294967296e+09)
	e5 = base.F64_copysign(base.F64_sub(a6, base.F64_mul(base.F64_trunc(base.F64_mul(a6, float64(2.3283064365386963e-10))), sK)), a6)
	if base.F64_lt(e5, float64(0)) != 0 {
		goto gO
	}
	sL = e5
gP:
	g9 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(sL))
gN:
	ha = g9
	goto eH
gO:
	sL = base.F64_add(e5, sK)
	goto gP
d9:
	QJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[939]))) = QJ
	QK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[940]))) = QK
	Fn2643(m, b+14848, b+4800, 88040, 1461464)
	a = m.M
	yl = m.ExcPending
	if yl != 0 {
		goto a
	}
	oa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = oa
	QL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = QL
	if oa == 1 {
		hx = b + 12688
		goto gQ
	}
	QM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[941]))) = QM
	QN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[942]))) = QN
	Fn1032(m, b+14848, b+4784)
	a = m.M
	ym = m.ExcPending
	if ym != 0 {
		goto a
	}
	hx = b + 14848
gQ:
	a9 = *(*float64)(unsafe.Add(a, uint32(hx)))
	if base.F64_lt(base.F64_abs(a9), float64(9.223372036854776e+18)) == 0 {
		goto gR
	}
	hz = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(a9))
gS:
	QO = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if QO == 1 {
		hA = l4
		goto gT
	}
	QP = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[943]))) = QP
	QQ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[944]))) = QQ
	Fn1032(m, b+11136, b+4768)
	a = m.M
	yn = m.ExcPending
	if yn != 0 {
		goto a
	}
	hA = b + 11136
gT:
	ba = *(*float64)(unsafe.Add(a, uint32(hA)))
	if base.F64_lt(base.F64_abs(ba), float64(9.223372036854776e+18)) == 0 {
		goto gU
	}
	hC = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ba))
gV:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = 2
	hD = hC & hz
	if hD != 0 {
		goto gW
	}
	sV = float64(0)
gX:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = sV
	if hD == 0 {
		goto gY
	}
	QR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[945]))) = QR
	QS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[946]))) = QS
	QT = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[947]))) = QT
	QU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[948]))) = QU
	Fn118(m, b+14848, b+4752, b+4736)
	a = m.M
	yo = m.ExcPending
	if yo != 0 {
		goto a
	}
	c4 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[949]))) = c4
	c5 = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[950]))) = c5
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[951]))) = c4
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[952]))) = c5
	QV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[953]))) = QV
	QW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[954]))) = QW
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[955]))) = c4
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[956]))) = c5
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[957]))) = c4
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[958]))) = c5
	QX = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[959]))) = QX
	QY = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[960]))) = QY
	Fn633(m, b+14848, l1, b+4720, b+4704, b+4688, b+4672)
	a = m.M
	yp = m.ExcPending
	if yp != 0 {
		goto a
	}
	Fn785(m, b+12672, l1)
	a = m.M
	yq = m.ExcPending
	if yq != 0 {
		goto a
	}
gY:
	QZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[961]))) = QZ
	Q0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[962]))) = Q0
	Fn2643(m, b+14848, b+4656, 87936, 1461536)
	a = m.M
	yr = m.ExcPending
	if yr != 0 {
		goto a
	}
	ob = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = ob
	oc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = oc
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = oc
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = ob
	Q1 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[963]))) = Q1
	Q2 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[964]))) = Q2
	Fn2643(m, b+14848, b+4640, 87936, 1461608)
	a = m.M
	ys = m.ExcPending
	if ys != 0 {
		goto a
	}
	od = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = od
	oe = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = oe
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = oe
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = od
	Q3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[965]))) = Q3
	Q4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[966]))) = Q4
	Fn2643(m, b+14848, b+4624, 109936, 1461680)
	a = m.M
	yt = m.ExcPending
	if yt != 0 {
		goto a
	}
	of = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = of
	og = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = og
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[967]))) = og
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[968]))) = of
	Q5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[969]))) = Q5
	Q6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[970]))) = Q6
	yu = m.G0
	ah = yu - 32
	m.G0 = ah
	oh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[968])))
	if oh != 1 {
		goto gZ
	}
	Q7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[970])))
	adU = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[967])))
	adV = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[969])))
	co = base.B2i32(Q7 == 1) & base.F64_eq(adU, adV)
aH:
	m.G0 = ah + 32
	if co != 0 {
		goto g0
	}
	oi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = oi
	oj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = oj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = oj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = oi
	yw = 2
	hG = int32(*(*uint8)(unsafe.Add(a, _consts[157])))
	hH = int32(*(*uint16)(unsafe.Add(a, uint32(hG<<1)+uint32(_consts[4]))))
	dB = hG * 12
	cp = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[5])))
	yx = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[6])))
	if uint32(yx) <= uint32(cp) {
		goto g1
	}
	*(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[5]))) = cp + hH
	yy = *(*int32)(unsafe.Add(a, _consts[7]))
	yz = 7
	*(*uint8)(unsafe.Add(a, uint32(yy+int32(uint32(cp)>>4)))) = uint8(yz)
	cq = cp
g2:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = base.F64_convert_i32_u(cq)
	yB = 0
	yC = *(*int32)(unsafe.Add(a, _consts[2]))
	cr = yC + cq
	*(*uint16)(unsafe.Add(a, uint32(cr)+2)) = uint16(yw)
	*(*uint16)(unsafe.Add(a, uint32(cr))) = uint16(yB)
	*(*int64)(unsafe.Add(a, uint32(cr)+4)) = 65536
	hI = cq + 16
	hJ = 2147483647
	if uint32(hI) < uint32(hJ) {
		goto g3
	}
	hK = hJ
g4:
	*(*int32)(unsafe.Add(a, uint32(cr)+12)) = hK
	adY = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	aM = d + base.I32_trunc_sat_f64_u(adY)
	adZ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*float64)(unsafe.Add(a, uint32(aM)+24)) = adZ
	Rc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*uint8)(unsafe.Add(a, uint32(aM)+16)) = uint8(Rc)
	ad0 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*float64)(unsafe.Add(a, uint32(aM)+32)) = ad0
	Rd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	*(*uint8)(unsafe.Add(a, uint32(aM)+17)) = uint8(Rd)
	yD = 2
	*(*uint16)(unsafe.Add(a, uint32(aM))) = uint16(yD)
	hL = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[971])))
	if hL != 0 {
		goto g5
	}
	yE = 0
	yF = m.G0
	ai = yF - 32
	m.G0 = ai
	yG = *(*int32)(unsafe.Add(a, _consts[2]))
	bt = *(*int32)(unsafe.Add(a, uint32(yG)+uint32(_consts[972])))
	dC = Fn2603(m, bt, bt)
	a = m.M
	hM = bt << 3
	if hM == yE {
		goto g6
	}
	dD = *(*int32)(unsafe.Add(a, _consts[2]))
	yH = *(*int32)(unsafe.Add(a, uint32(dD+dC)+4))
	base.MemoryCopy(m, dD+yH, dD+111848, hM)
g6:
	if bt < 1 {
		goto g7
	}
	yI = 0
	yJ = *(*int32)(unsafe.Add(a, _consts[2]))
	dE = 111848
	dF = yI
	dG = yJ
g8:
	ok = *(*int64)(unsafe.Add(a, uint32(dG+dE)))
	if ok&-8796093022208 != -1618481116086272 {
		hN = dG
		goto g9
	}
	yK = Fn2612(m, base.I32_wrap_i64(ok))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(ai)+16)) = base.F64_convert_i32_u(yK)
	ol = 72
	*(*int64)(unsafe.Add(a, uint32(ai)+24)) = ol
	*(*int64)(unsafe.Add(a, uint32(ai)+8)) = ol
	Re = *(*int64)(unsafe.Add(a, uint32(ai)+16))
	*(*int64)(unsafe.Add(a, uint32(ai))) = Re
	Fn2609(m, dC, dF, ai)
	a = m.M
	yL = *(*int32)(unsafe.Add(a, _consts[2]))
	hN = yL
g9:
	hO = dF + 1
	if bt != hO {
		dE = dE + 8
		dF = hO
		dG = hN
		goto g8
	}
g7:
	m.G0 = ai + 32
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[973]))) = base.F64_convert_i32_u(dC)
	om = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[974]))) = om
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[975]))) = om
	Rf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[976]))) = Rf
	Rg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[977]))) = Rg
	Rh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[973])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[978]))) = Rh
	Fn1487(m, b+14848, b+4384, 1074320, b+4368)
	a = m.M
	yM = m.ExcPending
	if yM != 0 {
		goto a
	}
ha:
	Ri = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = Ri
	Rj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = Rj
	yN = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if yN == 0 {
		goto dh
	}
	Rk = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[979]))) = Rk
	Rl = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[980]))) = Rl
	Rm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[981]))) = Rm
	Rn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[982]))) = Rn
	Fn1562(m, b+12464, b+4352, 87936, b+4336, 1461752, 1)
	a = m.M
	yO = m.ExcPending
	if yO != 0 {
		goto a
	}
	Ro = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[983]))) = Ro
	Rp = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[984]))) = Rp
	Fn2643(m, b+12448, b+4320, 88040, 1461824)
	a = m.M
	yP = m.ExcPending
	if yP != 0 {
		goto a
	}
	eC = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[985]))) = eC
	on = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[986]))) = on
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[987]))) = on
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[988]))) = eC
	Rq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[989]))) = Rq
	Rr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[990]))) = Rr
	yQ = m.G0
	aj = yQ - 32
	m.G0 = aj
	oo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[988])))
	if oo != eC {
		goto hb
	}
	Rs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[990])))
	ad1 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[987])))
	ad2 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[989])))
	cs = base.B2i32(Rs == 1) & base.F64_eq(ad1, ad2)
aI:
	m.G0 = aj + 32
	if cs == 0 {
		goto hc
	}
	Rx = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = Rx
	Ry = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = Ry
	Rz = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[991]))) = Rz
	RA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[992]))) = RA
	Fn2643(m, b+12416, b+4272, 87960, 1461896)
	a = m.M
	yS = m.ExcPending
	if yS != 0 {
		goto a
	}
	yT = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	if yT == 0 {
		goto dg
	}
	RB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[993]))) = RB
	RC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[994]))) = RC
	RD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[995]))) = RD
	RE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[996]))) = RE
	Fn1562(m, b+12400, b+4256, 88784, b+4240, 1461968, 1)
	a = m.M
	yU = m.ExcPending
	if yU != 0 {
		goto a
	}
	yV = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	if yV == 0 {
		goto df
	}
	RF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[997]))) = RF
	RG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[998]))) = RG
	RH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[999]))) = RH
	RI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1000]))) = RI
	Fn1562(m, b+12384, b+4224, 87936, b+4208, 1462040, 1)
	a = m.M
	yW = m.ExcPending
	if yW != 0 {
		goto a
	}
hc:
	op = int64(*(*uint8)(unsafe.Add(a, uint32(h)+2416)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = op
	ad5 = *(*float64)(unsafe.Add(a, uint32(h)+2408))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = ad5
	RJ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1001]))) = RJ
	RK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1002]))) = RK
	RL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1003]))) = RL
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1004]))) = op
	RM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1005]))) = RM
	RN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1006]))) = RN
	Fn59(m, b+14848, l1, b+4192, b+4176, b+4160)
	a = m.M
	yX = m.ExcPending
	if yX != 0 {
		goto a
	}
	RO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = RO
	RP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = RP
hd:
	Sh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = Sh
	Si = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = Si
	goto ey
d8:
	hc = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[326])))
	hd = base.I32_wrap_i64(nP)
	if hd&-129 != 67 {
		goto he
	}
	if hc&-129 == 67 {
		Pv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[324])))
		*(*int64)(unsafe.Add(a, uint32(ad)+24)) = Pv
		Pw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[323])))
		*(*int64)(unsafe.Add(a, uint32(ad)+16)) = Pw
		Px = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[325])))
		*(*int64)(unsafe.Add(a, uint32(ad))) = Px
		Py = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[326])))
		*(*int64)(unsafe.Add(a, uint32(ad)+8)) = Py
		xL = Fn2625(m, ad+16, ad)
		a = m.M
		ck = xL
		goto T
	}
he:
	if hd != hc {
		ck = 0
		goto T
	}
	adE = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[323])))
	adF = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[325])))
	ck = base.B2i32(base.I32_trunc_sat_f64_u(adE) == base.I32_trunc_sat_f64_u(adF))
	goto T
ea:
	he = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[332])))
	hf = base.I32_wrap_i64(nS)
	if hf&-129 != 67 {
		goto hf
	}
	if he&-129 == 67 {
		PC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[330])))
		*(*int64)(unsafe.Add(a, uint32(ae)+24)) = PC
		PD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[329])))
		*(*int64)(unsafe.Add(a, uint32(ae)+16)) = PD
		PE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[331])))
		*(*int64)(unsafe.Add(a, uint32(ae))) = PE
		PF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[332])))
		*(*int64)(unsafe.Add(a, uint32(ae)+8)) = PF
		xO = Fn2625(m, ae+16, ae)
		a = m.M
		bq = xO
		goto U
	}
hf:
	if hf != he {
		bq = 0
		goto U
	}
	adI = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[329])))
	adJ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[331])))
	bq = base.B2i32(base.I32_trunc_sat_f64_u(adI) == base.I32_trunc_sat_f64_u(adJ))
	goto U
ec:
	PR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1007]))) = PR
	PS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1008]))) = PS
	Fn1020(m, b+14848, b+5104)
	a = m.M
	xS = m.ExcPending
	if xS != 0 {
		goto a
	}
	goto ed
ee:
	hg = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[348])))
	hh = base.I32_wrap_i64(nY)
	if hh&-129 != 67 {
		goto hg
	}
	if hg&-129 == 67 {
		P3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[346])))
		*(*int64)(unsafe.Add(a, uint32(af)+24)) = P3
		P4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[345])))
		*(*int64)(unsafe.Add(a, uint32(af)+16)) = P4
		P5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[347])))
		*(*int64)(unsafe.Add(a, uint32(af))) = P5
		P6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[348])))
		*(*int64)(unsafe.Add(a, uint32(af)+8)) = P6
		xV = Fn2625(m, af+16, af)
		a = m.M
		br = xV
		goto V
	}
hg:
	if hh != hg {
		br = 0
		goto V
	}
	adO = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[345])))
	adP = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[347])))
	br = base.B2i32(base.I32_trunc_sat_f64_u(adO) == base.I32_trunc_sat_f64_u(adP))
	goto V
ef:
	sM = float64(0)
	goto eg
ej:
	if 9218868437227405311 < base.I64_reinterpret_f64(a7)&9223372036854775807 {
		hj = 0
		goto hh
	}
	sN = float64(4.294967296e+09)
	e6 = base.F64_copysign(base.F64_sub(a7, base.F64_mul(base.F64_trunc(base.F64_mul(a7, float64(2.3283064365386963e-10))), sN)), a7)
	if base.F64_lt(e6, float64(0)) != 0 {
		goto hi
	}
	sO = e6
hj:
	hj = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(sO))
hh:
	hk = hj
	goto ek
hi:
	sO = base.F64_add(e6, sN)
	goto hj
em:
	if 9218868437227405311 < base.I64_reinterpret_f64(a8)&9223372036854775807 {
		hm = 0
		goto hk
	}
	sP = float64(4.294967296e+09)
	e7 = base.F64_copysign(base.F64_sub(a8, base.F64_mul(base.F64_trunc(base.F64_mul(a8, float64(2.3283064365386963e-10))), sP)), a8)
	if base.F64_lt(e7, float64(0)) != 0 {
		goto hl
	}
	sQ = e7
hm:
	hm = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(sQ))
hk:
	hn = hm
	goto en
hl:
	sQ = base.F64_add(e7, sP)
	goto hm
eo:
	x4 = Fn2534(m, hp, 7)
	a = m.M
	cm = x4
	goto ep
eq:
	hs = hq
	goto er
es:
	*(*uint16)(unsafe.Add(a, uint32(aL)+6)) = uint16(ht)
	goto ex
gR:
	if 9218868437227405311 < base.I64_reinterpret_f64(a9)&9223372036854775807 {
		hy = 0
		goto hn
	}
	sR = float64(4.294967296e+09)
	e8 = base.F64_copysign(base.F64_sub(a9, base.F64_mul(base.F64_trunc(base.F64_mul(a9, float64(2.3283064365386963e-10))), sR)), a9)
	if base.F64_lt(e8, float64(0)) != 0 {
		goto ho
	}
	sS = e8
hp:
	hy = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(sS))
hn:
	hz = hy
	goto gS
ho:
	sS = base.F64_add(e8, sR)
	goto hp
gU:
	if 9218868437227405311 < base.I64_reinterpret_f64(ba)&9223372036854775807 {
		hB = 0
		goto hq
	}
	sT = float64(4.294967296e+09)
	e9 = base.F64_copysign(base.F64_sub(ba, base.F64_mul(base.F64_trunc(base.F64_mul(ba, float64(2.3283064365386963e-10))), sT)), ba)
	if base.F64_lt(e9, float64(0)) != 0 {
		goto hr
	}
	sU = e9
hs:
	hB = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(sU))
hq:
	hC = hB
	goto gV
hr:
	sU = base.F64_add(e9, sT)
	goto hs
gW:
	sV = float64(1)
	goto gX
g0:
	RQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1009]))) = RQ
	RR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1010]))) = RR
	Fn2643(m, b+14848, b+4576, 69344, 1462112)
	a = m.M
	yY = m.ExcPending
	if yY != 0 {
		goto a
	}
	eD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = eE
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = eE
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = eD
	oq = int64(*(*uint8)(unsafe.Add(a, uint32(h)+2416)))
	ad6 = *(*float64)(unsafe.Add(a, uint32(h)+2408))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = ad6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = oq
	RS = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1011]))) = RS
	RT = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1012]))) = RT
	RU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1013]))) = RU
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1014]))) = oq
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1015]))) = eE
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1016]))) = eD
	Fn59(m, b+14848, l1, b+4560, b+4544, b+4528)
	a = m.M
	yZ = m.ExcPending
	if yZ != 0 {
		goto a
	}
	RV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = RV
	RW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = RW
	RX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1017]))) = RX
	RY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1018]))) = RY
	Fn2643(m, b+12448, b+4512, 69344, 1462184)
	a = m.M
	y0 = m.ExcPending
	if y0 != 0 {
		goto a
	}
	RZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1019]))) = RZ
	R0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1020]))) = R0
	R1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1021]))) = R1
	R2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1022]))) = R2
	y1 = m.G0
	ak = y1 - 32
	m.G0 = ak
	or = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1019])))
	if or != 1 {
		goto ht
	}
	R3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1022])))
	ad7 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1020])))
	ad8 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1021])))
	bu = base.B2i32(R3 == 1) & base.F64_eq(ad7, ad8)
aJ:
	m.G0 = ak + 32
	if bu == 0 {
		goto hu
	}
	if bu != 0 {
		goto hv
	}
	sW = float64(1)
hw:
	sX = sW
	oC = 2
hx:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = oC
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = sX
	goto hd
gZ:
	hE = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[970])))
	hF = base.I32_wrap_i64(oh)
	if hF&-129 != 67 {
		goto hy
	}
	if hE&-129 == 67 {
		Q8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[968])))
		*(*int64)(unsafe.Add(a, uint32(ah)+24)) = Q8
		Q9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[967])))
		*(*int64)(unsafe.Add(a, uint32(ah)+16)) = Q9
		Ra = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[969])))
		*(*int64)(unsafe.Add(a, uint32(ah))) = Ra
		Rb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[970])))
		*(*int64)(unsafe.Add(a, uint32(ah)+8)) = Rb
		yv = Fn2625(m, ah+16, ah)
		a = m.M
		co = yv
		goto aH
	}
hy:
	if hF != hE {
		co = 0
		goto aH
	}
	adW = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[967])))
	adX = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[969])))
	co = base.B2i32(base.I32_trunc_sat_f64_u(adW) == base.I32_trunc_sat_f64_u(adX))
	goto aH
g1:
	yA = Fn2534(m, hH, 7)
	a = m.M
	cq = yA
	goto g2
g3:
	hK = hI
	goto g4
g5:
	*(*uint16)(unsafe.Add(a, uint32(aM)+6)) = uint16(hL)
	goto ha
hb:
	hP = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[990])))
	hQ = base.I32_wrap_i64(oo)
	if hQ&-129 != 67 {
		goto hz
	}
	if hP&-129 == 67 {
		Rt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[988])))
		*(*int64)(unsafe.Add(a, uint32(aj)+24)) = Rt
		Ru = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[987])))
		*(*int64)(unsafe.Add(a, uint32(aj)+16)) = Ru
		Rv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[989])))
		*(*int64)(unsafe.Add(a, uint32(aj))) = Rv
		Rw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[990])))
		*(*int64)(unsafe.Add(a, uint32(aj)+8)) = Rw
		yR = Fn2625(m, aj+16, aj)
		a = m.M
		cs = yR
		goto aI
	}
hz:
	if hQ != hP {
		cs = 0
		goto aI
	}
	ad3 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[987])))
	ad4 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[989])))
	cs = base.B2i32(base.I32_trunc_sat_f64_u(ad3) == base.I32_trunc_sat_f64_u(ad4))
	goto aI
hu:
	R8 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = R8
	R9 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = R9
	hT = int32(*(*uint8)(unsafe.Add(a, _consts[1023])))
	hU = int32(*(*uint16)(unsafe.Add(a, uint32(hT<<1)+uint32(_consts[4]))))
	dH = hT * 12
	ct = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[5])))
	y3 = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[6])))
	if uint32(y3) <= uint32(ct) {
		goto hA
	}
	*(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[5]))) = ct + hU
	y4 = *(*int32)(unsafe.Add(a, _consts[7]))
	y5 = 72
	*(*uint8)(unsafe.Add(a, uint32(y4+int32(uint32(ct)>>4)))) = uint8(y5)
	aN = ct
hB:
	y7 = 0
	hV = *(*int32)(unsafe.Add(a, _consts[2]))
	cu = hV + aN
	*(*int32)(unsafe.Add(a, uint32(cu)+12)) = y7
	*(*int32)(unsafe.Add(a, uint32(cu)+8)) = 4
	hW = aN + 16
	*(*int32)(unsafe.Add(a, uint32(cu)+4)) = hW
	*(*int32)(unsafe.Add(a, uint32(cu))) = 0
	base.MemoryFill(m, hV+hW, int32(0), int32(32))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = 37
	aeb = *(*float64)(unsafe.Add(a, uint32(h)+2408))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1024]))) = aeb
	os = int64(*(*uint8)(unsafe.Add(a, uint32(h)+2416)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1025]))) = os
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1026]))) = os
	Sa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1024])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1027]))) = Sa
	r = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1027])))
	ot = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1026])))
	ou = ot + -1
	if 3 < uint64(ou) {
		goto aK
	}
	switch base.I32_wrap_i64(ou) {
	default:
	case 1, 2:
		goto aK
	case 3:
		goto hC
	}
	ov = base.I64_reinterpret_f64(r)
	if 18444492273895866367 < uint64(ov) {
		goto hD
	}
	ow = ov
hE:
	c6 = ow
bv:
	za = 0
	zb = *(*int32)(unsafe.Add(a, _consts[2]))
	h0 = zb + aN
	*(*int32)(unsafe.Add(a, uint32(h0))) = 1
	if c6 == 0 {
		goto hF
	}
	oy = c6
hG:
	*(*int64)(unsafe.Add(a, uint32(h0+za)+16)) = oy
	*(*int32)(unsafe.Add(a, uint32(d+aN))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = base.F64_convert_i32_u(aN)
	oz = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = oz
	oA = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1028]))) = oA
	oB = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1029]))) = oB
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1030]))) = oz
	Sb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1031]))) = Sb
	Sc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1032]))) = Sc
	Sd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1033]))) = Sd
	Se = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	Sf = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1034]))) = oB
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1035]))) = oA
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1036]))) = Sf
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1037]))) = Se
	Fn465(m, b+14848, l1, b+4448, b+4432, b+4416, b+4400)
	a = m.M
	zc = m.ExcPending
	if zc != 0 {
		goto a
	}
	Sg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	aec = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	sX = aec
	oC = Sg
	goto hx
ht:
	hR = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1022])))
	hS = base.I32_wrap_i64(or)
	if hS&-129 != 67 {
		goto hH
	}
	if hR&-129 == 67 {
		R4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1019])))
		*(*int64)(unsafe.Add(a, uint32(ak)+24)) = R4
		R5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1020])))
		*(*int64)(unsafe.Add(a, uint32(ak)+16)) = R5
		R6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1021])))
		*(*int64)(unsafe.Add(a, uint32(ak))) = R6
		R7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1022])))
		*(*int64)(unsafe.Add(a, uint32(ak)+8)) = R7
		y2 = Fn2625(m, ak+16, ak)
		a = m.M
		bu = y2
		goto aJ
	}
hH:
	if hS != hR {
		bu = 0
		goto aJ
	}
	ad9 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1020])))
	aea = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1021])))
	bu = base.B2i32(base.I32_trunc_sat_f64_u(ad9) == base.I32_trunc_sat_f64_u(aea))
	goto aJ
hv:
	sW = float64(0)
	goto hw
hA:
	y6 = Fn2534(m, hU, 72)
	a = m.M
	aN = y6
	goto hB
aK:
	c6 = ot<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(r)) | -2251799813685248
	goto bv
hC:
	if base.F64_ge(r, float64(0)) == 0 {
		goto hI
	}
	if base.F64_lt(r, float64(4.294967296e+09)) != 0 {
		goto aK
	}
hI:
	if base.F64_ge(r, float64(2.251799813685248e+15)) == 0 {
		goto bw
	}
	if base.F64_lt(r, float64(2.251804108652544e+15)) == 0 {
		goto bw
	}
	hZ = base.I32_trunc_sat_f64_u(base.F64_add(r, float64(-2.251799813685248e+15)))
hJ:
	c6 = base.I64_extend_i32_u(hZ) | -2212217395085312
	goto bv
hD:
	ow = 9221120237041090560
	goto hE
bw:
	y8 = 0
	hX = Fn2512(m, y8, 4)
	a = m.M
	y9 = *(*int32)(unsafe.Add(a, _consts[2]))
	dI = hX + y9
	ox = base.I64_trunc_sat_f64_u(base.F64_abs(r))
	*(*int64)(unsafe.Add(a, uint32(dI)+8)) = ox
	*(*int32)(unsafe.Add(a, uint32(dI))) = base.F64_lt(r, float64(0))
	if uint64(ox) < 4294967296 {
		goto hK
	}
	hY = 2
hL:
	*(*int32)(unsafe.Add(a, uint32(dI)+4)) = hY
	hZ = hX
	goto hJ
hK:
	hY = 1
	goto hL
hF:
	oy = -2243003720663040
	goto hG
dI:
	h1 = *(*int32)(unsafe.Add(a, uint32(aO)+8))
	h2 = base.I32_wrap_i64(oN)
	if h2&-129 != 67 {
		goto hM
	}
	if h1&-129 == 67 {
		SA = *(*int64)(unsafe.Add(a, uint32(bv)+8))
		*(*int64)(unsafe.Add(a, uint32(al)+24)) = SA
		SB = *(*int64)(unsafe.Add(a, uint32(bv)))
		*(*int64)(unsafe.Add(a, uint32(al)+16)) = SB
		SC = *(*int64)(unsafe.Add(a, uint32(aO)))
		*(*int64)(unsafe.Add(a, uint32(al))) = SC
		SD = *(*int64)(unsafe.Add(a, uint32(aO)+8))
		*(*int64)(unsafe.Add(a, uint32(al)+8)) = SD
		zj = Fn2625(m, al+16, al)
		a = m.M
		bw = zj
		goto O
	}
hM:
	if h2 != h1 {
		bw = 0
		goto O
	}
	aef = *(*float64)(unsafe.Add(a, uint32(bv)))
	aeg = *(*float64)(unsafe.Add(a, uint32(aO)))
	bw = base.B2i32(base.I32_trunc_sat_f64_u(aef) == base.I32_trunc_sat_f64_u(aeg))
	goto O
dK:
	zo = Fn2534(m, h4, 7)
	a = m.M
	cw = zo
	goto dL
dM:
	h7 = h5
	goto dN
dO:
	*(*uint16)(unsafe.Add(a, uint32(aF)+6)) = uint16(h8)
	goto dT
P:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = base.F64_convert_i32_u(l1)
	ij = d + l1
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(ij)+2048)))
	aen = *(*float64)(unsafe.Add(a, uint32(ij)+2040))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = aen
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = base.I64_extend_i32_u(dP) & 255
	if 1 < uint32((dP+-1)&255) {
		goto hN
	}
	s0 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	s1 = float64(0)
	if base.F64_gt(s0, s1)|base.F64_lt(s0, s1) == 1 {
		goto bx
	}
	aQ = b + 12672
	goto n
dV:
	ic = *(*int32)(unsafe.Add(a, uint32(aP)+8))
	id = base.I32_wrap_i64(oZ)
	if id&-129 != 67 {
		goto hO
	}
	if ic&-129 == 67 {
		S0 = *(*int64)(unsafe.Add(a, uint32(by)+8))
		*(*int64)(unsafe.Add(a, uint32(an)+24)) = S0
		S1 = *(*int64)(unsafe.Add(a, uint32(by)))
		*(*int64)(unsafe.Add(a, uint32(an)+16)) = S1
		S2 = *(*int64)(unsafe.Add(a, uint32(aP)))
		*(*int64)(unsafe.Add(a, uint32(an))) = S2
		S3 = *(*int64)(unsafe.Add(a, uint32(aP)+8))
		*(*int64)(unsafe.Add(a, uint32(an)+8)) = S3
		zK = Fn2625(m, an+16, an)
		a = m.M
		cy = zK
		goto Q
	}
hO:
	if id != ic {
		cy = 0
		goto Q
	}
	ael = *(*float64)(unsafe.Add(a, uint32(by)))
	aem = *(*float64)(unsafe.Add(a, uint32(aP)))
	cy = base.B2i32(base.I32_trunc_sat_f64_u(ael) == base.I32_trunc_sat_f64_u(aem))
	goto Q
dX:
	ig = 18882560
	goto dY
dZ:
	if 9218868437227405311 < base.I64_reinterpret_f64(bb)&9223372036854775807 {
		ih = 0
		goto hP
	}
	sY = float64(4.294967296e+09)
	fa = base.F64_copysign(base.F64_sub(bb, base.F64_mul(base.F64_trunc(base.F64_mul(bb, float64(2.3283064365386963e-10))), sY)), bb)
	if base.F64_lt(fa, float64(0)) != 0 {
		goto hQ
	}
	sZ = fa
hR:
	ih = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(sZ))
hP:
	ii = ih
	goto d0
hQ:
	sZ = base.F64_add(fa, sY)
	goto hR
bx:
	Te = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3704)) = Te
	Tf = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3696)) = Tf
	Fn780(m, b+12672, l1, b+3696)
	a = m.M
	zO = m.ExcPending
	if zO != 0 {
		goto a
	}
	aQ = b + 12672
	goto n
hN:
	ik = b + 12672
	if dP&255 == 0 {
		aQ = ik
		goto n
	}
	Tc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+3720)) = Tc
	Td = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+3712)) = Td
	zN = Fn2518(m, b+3712)
	a = m.M
	if zN == 0 {
		aQ = ik
		goto n
	}
	goto bx
bf:
	TI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3568)) = TI
	TJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3576)) = TJ
	TK = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3552)) = TK
	TL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = TL
	Fn137(m, b+14848, l1, b+3568, b+3552)
	a = m.M
	z0 = m.ExcPending
	if z0 != 0 {
		goto a
	}
	TM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = TM
	TN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = TN
	goto d6
d1:
	il = *(*int32)(unsafe.Add(a, uint32(aR)+8))
	im = base.I32_wrap_i64(o3)
	if im&-129 != 67 {
		goto hS
	}
	if il&-129 == 67 {
		Tl = *(*int64)(unsafe.Add(a, uint32(bz)+8))
		*(*int64)(unsafe.Add(a, uint32(ao)+24)) = Tl
		Tm = *(*int64)(unsafe.Add(a, uint32(bz)))
		*(*int64)(unsafe.Add(a, uint32(ao)+16)) = Tm
		Tn = *(*int64)(unsafe.Add(a, uint32(aR)))
		*(*int64)(unsafe.Add(a, uint32(ao))) = Tn
		To = *(*int64)(unsafe.Add(a, uint32(aR)+8))
		*(*int64)(unsafe.Add(a, uint32(ao)+8)) = To
		zQ = Fn2625(m, ao+16, ao)
		a = m.M
		cz = zQ
		goto R
	}
hS:
	if im != il {
		cz = 0
		goto R
	}
	aeq = *(*float64)(unsafe.Add(a, uint32(bz)))
	aer = *(*float64)(unsafe.Add(a, uint32(aR)))
	cz = base.B2i32(base.I32_trunc_sat_f64_u(aeq) == base.I32_trunc_sat_f64_u(aer))
	goto R
d2:
	in = *(*int32)(unsafe.Add(a, uint32(aS)+8))
	io = base.I32_wrap_i64(pa)
	if io&-129 != 67 {
		goto hT
	}
	if in&-129 == 67 {
		Tw = *(*int64)(unsafe.Add(a, uint32(bA)+8))
		*(*int64)(unsafe.Add(a, uint32(ap)+24)) = Tw
		Tx = *(*int64)(unsafe.Add(a, uint32(bA)))
		*(*int64)(unsafe.Add(a, uint32(ap)+16)) = Tx
		Ty = *(*int64)(unsafe.Add(a, uint32(aS)))
		*(*int64)(unsafe.Add(a, uint32(ap))) = Ty
		Tz = *(*int64)(unsafe.Add(a, uint32(aS)+8))
		*(*int64)(unsafe.Add(a, uint32(ap)+8)) = Tz
		zV = Fn2625(m, ap+16, ap)
		a = m.M
		cA = zV
		goto S
	}
hT:
	if io != in {
		cA = 0
		goto S
	}
	aeu = *(*float64)(unsafe.Add(a, uint32(bA)))
	aev = *(*float64)(unsafe.Add(a, uint32(aS)))
	cA = base.B2i32(base.I32_trunc_sat_f64_u(aeu) == base.I32_trunc_sat_f64_u(aev))
	goto S
d4:
	if 9218868437227405311 < base.I64_reinterpret_f64(bc)&9223372036854775807 {
		iq = 0
		goto hU
	}
	s2 = float64(4.294967296e+09)
	fb = base.F64_copysign(base.F64_sub(bc, base.F64_mul(base.F64_trunc(base.F64_mul(bc, float64(2.3283064365386963e-10))), s2)), bc)
	if base.F64_lt(fb, float64(0)) != 0 {
		goto hV
	}
	s3 = fb
hW:
	iq = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(s3))
hU:
	ir = iq
	goto d5
hV:
	s3 = base.F64_add(fb, s2)
	goto hW
dv:
	z7 = Fn2534(m, iu, is)
	a = m.M
	aT = z7
	goto dw
M:
	c8 = pn<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(s)) | -2251799813685248
	goto bd
dx:
	if base.F64_ge(s, float64(0)) == 0 {
		goto hX
	}
	if base.F64_lt(s, float64(4.294967296e+09)) != 0 {
		goto M
	}
hX:
	if base.F64_ge(s, float64(2.251799813685248e+15)) == 0 {
		goto by
	}
	if base.F64_lt(s, float64(2.251804108652544e+15)) == 0 {
		goto by
	}
	iy = base.I32_trunc_sat_f64_u(base.F64_add(s, float64(-2.251799813685248e+15)))
hY:
	c8 = base.I64_extend_i32_u(iy) | -2212217395085312
	goto bd
dy:
	pq = 9221120237041090560
	goto dz
by:
	z8 = 0
	iw = Fn2512(m, z8, 4)
	a = m.M
	z9 = *(*int32)(unsafe.Add(a, _consts[2]))
	dR = iw + z9
	pr = base.I64_trunc_sat_f64_u(base.F64_abs(s))
	*(*int64)(unsafe.Add(a, uint32(dR)+8)) = pr
	*(*int32)(unsafe.Add(a, uint32(dR))) = base.F64_lt(s, float64(0))
	if uint64(pr) < 4294967296 {
		goto hZ
	}
	ix = 2
h0:
	*(*int32)(unsafe.Add(a, uint32(dR)+4)) = ix
	iy = iw
	goto hY
hZ:
	ix = 1
	goto h0
dA:
	ps = -2243003720663040
	goto dB
N:
	c9 = pt<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(t)) | -2251799813685248
	goto be
dC:
	if base.F64_ge(t, float64(0)) == 0 {
		goto h1
	}
	if base.F64_lt(t, float64(4.294967296e+09)) != 0 {
		goto N
	}
h1:
	if base.F64_ge(t, float64(2.251799813685248e+15)) == 0 {
		goto bz
	}
	if base.F64_lt(t, float64(2.251804108652544e+15)) == 0 {
		goto bz
	}
	iD = base.I32_trunc_sat_f64_u(base.F64_add(t, float64(-2.251799813685248e+15)))
h2:
	c9 = base.I64_extend_i32_u(iD) | -2212217395085312
	goto be
dD:
	pw = 9221120237041090560
	goto dE
bz:
	Ac = 0
	iB = Fn2512(m, Ac, 4)
	a = m.M
	Ad = *(*int32)(unsafe.Add(a, _consts[2]))
	dS = iB + Ad
	px = base.I64_trunc_sat_f64_u(base.F64_abs(t))
	*(*int64)(unsafe.Add(a, uint32(dS)+8)) = px
	*(*int32)(unsafe.Add(a, uint32(dS))) = base.F64_lt(t, float64(0))
	if uint64(px) < 4294967296 {
		goto h3
	}
	iC = 2
h4:
	*(*int32)(unsafe.Add(a, uint32(dS)+4)) = iC
	iD = iB
	goto h2
h3:
	iC = 1
	goto h4
dF:
	py = -2243003720663040
	goto dG
c7:
	iF = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[270])))
	iG = base.I32_wrap_i64(pI)
	if iG&-129 != 67 {
		goto h5
	}
	if iF&-129 == 67 {
		Uw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[268])))
		*(*int64)(unsafe.Add(a, uint32(aq)+24)) = Uw
		Ux = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[267])))
		*(*int64)(unsafe.Add(a, uint32(aq)+16)) = Ux
		Uy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[269])))
		*(*int64)(unsafe.Add(a, uint32(aq))) = Uy
		Uz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[270])))
		*(*int64)(unsafe.Add(a, uint32(aq)+8)) = Uz
		AF = Fn2625(m, aq+16, aq)
		a = m.M
		bB = AF
		goto L
	}
h5:
	if iG != iF {
		bB = 0
		goto L
	}
	aey = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[267])))
	aez = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[269])))
	bB = base.B2i32(base.I32_trunc_sat_f64_u(aey) == base.I32_trunc_sat_f64_u(aez))
	goto L
c8:
	s4 = float64(0)
	goto c9
bc:
	AI = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if AI == 0 {
		goto c2
	}
	pJ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1038]))) = pJ
	pK = 4674740811257085952
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1039]))) = pK
	UJ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1040]))) = UJ
	UK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1041]))) = UK
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1042]))) = pK
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1043]))) = pJ
	Fn1170(m, b+12384, b+8032, b+8016, -1554927784)
	a = m.M
	AJ = m.ExcPending
	if AJ != 0 {
		goto a
	}
	UL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	if UL == 1 {
		iI = b + 12384
		goto h6
	}
	UM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1044]))) = UM
	UN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1045]))) = UN
	Fn1032(m, b+11136, b+8000)
	a = m.M
	AK = m.ExcPending
	if AK != 0 {
		goto a
	}
	iI = b + 11136
h6:
	bd = *(*float64)(unsafe.Add(a, uint32(iI)))
	if base.F64_lt(base.F64_abs(bd), float64(9.223372036854776e+18)) == 0 {
		goto h7
	}
	iK = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bd))
h8:
	pL = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1046]))) = pL
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1047]))) = base.F64_convert_i32_s(iK | 32)
	UO = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1048]))) = UO
	UP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1049]))) = UP
	UQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1047])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1050]))) = UQ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1051]))) = pL
	Fn1562(m, b+14848, b+7984, 32800, b+7968, 1454840, 1)
	a = m.M
	AL = m.ExcPending
	if AL != 0 {
		goto a
	}
	pM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = pM
	pN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = pN
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = pN
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = pM
	aU = b + 12736
	goto i
db:
	iH = b + 12736
	if eI == 0 {
		aU = iH
		goto i
	}
	UH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1052]))) = UH
	UI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1053]))) = UI
	AH = Fn2518(m, b+8048)
	a = m.M
	if AH == 0 {
		aU = iH
		goto i
	}
	goto bc
h7:
	if 9218868437227405311 < base.I64_reinterpret_f64(bd)&9223372036854775807 {
		iJ = 0
		goto h9
	}
	s7 = float64(4.294967296e+09)
	fc = base.F64_copysign(base.F64_sub(bd, base.F64_mul(base.F64_trunc(base.F64_mul(bd, float64(2.3283064365386963e-10))), s7)), bd)
	if base.F64_lt(fc, float64(0)) != 0 {
		goto ia
	}
	s8 = fc
ib:
	iJ = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(s8))
h9:
	iK = iJ
	goto h8
ia:
	s8 = base.F64_add(fc, s7)
	goto ib
c3:
	iL = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[230])))
	iM = base.I32_wrap_i64(pS)
	if iM&-129 != 67 {
		goto ic
	}
	if iL&-129 == 67 {
		UW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[228])))
		*(*int64)(unsafe.Add(a, uint32(ar)+24)) = UW
		UX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[227])))
		*(*int64)(unsafe.Add(a, uint32(ar)+16)) = UX
		UY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[229])))
		*(*int64)(unsafe.Add(a, uint32(ar))) = UY
		UZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[230])))
		*(*int64)(unsafe.Add(a, uint32(ar)+8)) = UZ
		AO = Fn2625(m, ar+16, ar)
		a = m.M
		bC = AO
		goto J
	}
ic:
	if iM != iL {
		bC = 0
		goto J
	}
	aeC = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[227])))
	aeD = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[229])))
	bC = base.B2i32(base.I32_trunc_sat_f64_u(aeC) == base.I32_trunc_sat_f64_u(aeD))
	goto J
c4:
	s9 = float64(0)
	goto c5
cU:
	iQ = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[203])))
	iR = base.I32_wrap_i64(p4)
	if iR&-129 != 67 {
		goto id
	}
	if iQ&-129 == 67 {
		VM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[201])))
		*(*int64)(unsafe.Add(a, uint32(as)+24)) = VM
		VN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[200])))
		*(*int64)(unsafe.Add(a, uint32(as)+16)) = VN
		VO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[202])))
		*(*int64)(unsafe.Add(a, uint32(as))) = VO
		VP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[203])))
		*(*int64)(unsafe.Add(a, uint32(as)+8)) = VP
		A5 = Fn2625(m, as+16, as)
		a = m.M
		bD = A5
		goto G
	}
id:
	if iR != iQ {
		bD = 0
		goto G
	}
	aeI = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[200])))
	aeJ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[202])))
	bD = base.B2i32(base.I32_trunc_sat_f64_u(aeI) == base.I32_trunc_sat_f64_u(aeJ))
	goto G
cW:
	Fn2532(m, 42, 67560)
	a = m.M
	Bb = m.ExcPending
	if Bb != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
cY:
	if 9218868437227405311 < base.I64_reinterpret_f64(be)&9223372036854775807 {
		iT = 0
		goto ie
	}
	tc = float64(4.294967296e+09)
	fe = base.F64_copysign(base.F64_sub(be, base.F64_mul(base.F64_trunc(base.F64_mul(be, float64(2.3283064365386963e-10))), tc)), be)
	if base.F64_lt(fe, float64(0)) != 0 {
		goto ig
	}
	td = fe
ih:
	iT = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(td))
ie:
	iU = iT
	goto cZ
ig:
	td = base.F64_add(fe, tc)
	goto ih
F:
	V2 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = V2
	V3 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = V3
	V4 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1054]))) = V4
	V5 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1055]))) = V5
	Fn2643(m, b+14848, b+9520, 68448, 1450304)
	a = m.M
	Bd = m.ExcPending
	if Bd != 0 {
		goto a
	}
	V6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = V6
	V7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = V7
	V8 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1056]))) = V8
	V9 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1057]))) = V9
	Fn2643(m, b+14848, b+9504, 87904, 1450376)
	a = m.M
	Be = m.ExcPending
	if Be != 0 {
		goto a
	}
	qd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = qd
	qe = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = qe
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = qe
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = qd
	qf = int64(*(*uint8)(unsafe.Add(a, uint32(cE)+400)))
	aeL = *(*float64)(unsafe.Add(a, uint32(cE)+392))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = aeL
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1058]))) = qf
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = qf
	Wa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1059]))) = Wa
	Fn2643(m, b+12464, b+9488, 69792, 1450448)
	a = m.M
	Bf = m.ExcPending
	if Bf != 0 {
		goto a
	}
	Wb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1060]))) = Wb
	Wc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1061]))) = Wc
	Wd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1062]))) = Wd
	We = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1063]))) = We
	Wf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1064]))) = Wf
	Wg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1065]))) = Wg
	Wh = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1066]))) = Wh
	Wi = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1067]))) = Wi
	Fn397(m, b+12448, l1, b+9472, b+9456, b+9440, b+9424)
	a = m.M
	Bg = m.ExcPending
	if Bg != 0 {
		goto a
	}
	Bh = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	if Bh == 0 {
		goto cS
	}
	Wj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1068]))) = Wj
	Wk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1069]))) = Wk
	Wl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1070]))) = Wl
	Wm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1071]))) = Wm
	Fn1562(m, b+14848, b+9408, 87856, b+9392, 1450520, 1)
	a = m.M
	Bi = m.ExcPending
	if Bi != 0 {
		goto a
	}
	Wn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = Wn
	aeM = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = aeM
	bE = b + 12672
	goto l
cT:
	if dT&255 == 0 {
		goto F
	}
	V0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1072]))) = V0
	V1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1073]))) = V1
	Bc = Fn2518(m, b+9536)
	a = m.M
	if Bc == 0 {
		goto F
	}
	bE = b + 12672
	goto l
h:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = ff
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = 37
	fh = *(*float64)(unsafe.Add(a, uint32(aV)+328))
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(aV)+336)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = base.I64_extend_i32_u(cG)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = fh
	th = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	ql = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	if ql != 1 {
		goto ii
	}
	if cG != 1 {
		goto j
	}
	if base.F64_ne(th, fh) != 0 {
		goto j
	}
bA:
	Br = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Br == 0 {
		goto ij
	}
	qm = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1074]))) = qm
	qn = 4624070917402656768
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1075]))) = qn
	WO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	WP = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = qn
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = qm
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = WP
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = WO
	Fn1562(m, b+14848, b+800, 87784, b+784, 1441376, 1)
	a = m.M
	Bs = m.ExcPending
	if Bs != 0 {
		goto a
	}
	WQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = WQ
	WR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = WR
	qo = 7
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = qo
	qp = 0
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = qp
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1076]))) = qo
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1077]))) = qp
	WS = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = WS
	WT = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = WT
	WU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = WU
	WV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = WV
	WW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = WW
	WX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = WX
	WY = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = WY
	WZ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = WZ
	Fn787(m, b+14848, l1, b+768, b+752, b+736, b+720, b+704)
	a = m.M
	Bt = m.ExcPending
	if Bt != 0 {
		goto a
	}
	W0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = W0
	W1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(l3))) = W1
	goto g
cQ:
	iV = base.I32_wrap_i64(dc)
	if iV&-129 != 67 {
		goto ik
	}
	if cF&127 == 67 {
		goto il
	}
ik:
	if iV != cF {
		goto h
	}
	if base.I32_trunc_sat_f64_u(tg) == base.I32_trunc_sat_f64_u(fg) {
		goto a8
	}
	goto h
il:
	Ws = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = Ws
	Wt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = Wt
	Wu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = Wu
	Wv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = Wv
	Bl = Fn2625(m, b+976, b+960)
	a = m.M
	if Bl == 0 {
		goto h
	}
	goto a8
cR:
	Fn2532(m, 42, 67560)
	a = m.M
	Bp = m.ExcPending
	if Bp != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = ff
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = 37
	fi = *(*float64)(unsafe.Add(a, uint32(aV)+264))
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(aV)+272)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = base.I64_extend_i32_u(cH)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = fi
	ti = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	qq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	if qq != 1 {
		goto im
	}
	if cH != 1 {
		goto c
	}
	if base.F64_eq(ti, fi) != 0 {
		goto aL
	}
	goto c
ii:
	iW = base.I32_wrap_i64(ql)
	if iW&-129 != 67 {
		goto in
	}
	if cG&127 == 67 {
		goto io
	}
in:
	if iW != cG {
		goto j
	}
	if base.I32_trunc_sat_f64_u(th) == base.I32_trunc_sat_f64_u(fh) {
		goto bA
	}
	goto j
io:
	WK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = WK
	WL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = WL
	WM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = WM
	WN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = WN
	Bq = Fn2625(m, b+832, b+816)
	a = m.M
	if Bq == 0 {
		goto j
	}
	goto bA
ij:
	Fn2532(m, 42, 67560)
	a = m.M
	Bu = m.ExcPending
	if Bu != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aL:
	Bw = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Bw == 0 {
		goto cx
	}
	qr = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1078]))) = qr
	qs = 4621819117588971520
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1079]))) = qs
	W6 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = W6
	W7 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = W7
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = qs
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = qr
	Fn1562(m, b+12704, b+656, 87784, b+640, 1443464, 1)
	a = m.M
	Bx = m.ExcPending
	if Bx != 0 {
		goto a
	}
	By = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if By == 0 {
		goto cw
	}
	W8 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = W8
	W9 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = W9
	Xa = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = Xa
	Xb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = Xb
	Fn1562(m, b+14848, b+624, 68448, b+608, 1443536, 1)
	a = m.M
	Bz = m.ExcPending
	if Bz != 0 {
		goto a
	}
	Xc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = Xc
	Xd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = Xd
	qt = 0
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = qt
	qu = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1080]))) = qu
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1081]))) = qt
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = qu
	Xe = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = Xe
	Xf = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = Xf
	Xg = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = Xg
	Xh = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = Xh
	Fn69(m, b+14848, l1, b+592, b+576, b+560)
	a = m.M
	BA = m.ExcPending
	if BA != 0 {
		goto a
	}
	Xi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = Xi
	Xj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(l3))) = Xj
	goto g
im:
	iX = base.I32_wrap_i64(qq)
	if iX&-129 != 67 {
		goto ip
	}
	if cH&127 == 67 {
		goto iq
	}
ip:
	if iX != cH {
		goto c
	}
	if base.I32_trunc_sat_f64_u(ti) == base.I32_trunc_sat_f64_u(fi) {
		goto aL
	}
	goto c
iq:
	W2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = W2
	W3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = W3
	W4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = W4
	W5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = W5
	Bv = Fn2625(m, b+688, b+672)
	a = m.M
	if Bv == 0 {
		goto c
	}
	goto aL
z:
	Xq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = Xq
	Xr = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = Xr
	goto a4
cy:
	if eK == 0 {
		goto z
	}
	Xo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = Xo
	Xp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = Xp
	BF = Fn2518(m, b+480)
	a = m.M
	if BF != 0 {
		goto a4
	}
	goto z
cz:
	BI = Fn2534(m, i2, i0)
	a = m.M
	aG = BI
	goto cA
A:
	dd = qz<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(u)) | -2251799813685248
	goto a5
cB:
	if base.F64_ge(u, float64(0)) == 0 {
		goto ir
	}
	if base.F64_lt(u, float64(4.294967296e+09)) != 0 {
		goto A
	}
ir:
	if base.F64_ge(u, float64(2.251799813685248e+15)) == 0 {
		goto bB
	}
	if base.F64_lt(u, float64(2.251804108652544e+15)) == 0 {
		goto bB
	}
	i6 = base.I32_trunc_sat_f64_u(base.F64_add(u, float64(-2.251799813685248e+15)))
is:
	dd = base.I64_extend_i32_u(i6) | -2212217395085312
	goto a5
cC:
	qC = 9221120237041090560
	goto cD
bB:
	BJ = 0
	i4 = Fn2512(m, BJ, 4)
	a = m.M
	BK = *(*int32)(unsafe.Add(a, _consts[2]))
	dV = i4 + BK
	qD = base.I64_trunc_sat_f64_u(base.F64_abs(u))
	*(*int64)(unsafe.Add(a, uint32(dV)+8)) = qD
	*(*int32)(unsafe.Add(a, uint32(dV))) = base.F64_lt(u, float64(0))
	if uint64(qD) < 4294967296 {
		goto it
	}
	i5 = 2
iu:
	*(*int32)(unsafe.Add(a, uint32(dV)+4)) = i5
	i6 = i4
	goto is
it:
	i5 = 1
	goto iu
cE:
	qE = -2243003720663040
	goto cF
B:
	de = qF<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(v)) | -2251799813685248
	goto a6
cG:
	if base.F64_ge(v, float64(0)) == 0 {
		goto iv
	}
	if base.F64_lt(v, float64(4.294967296e+09)) != 0 {
		goto B
	}
iv:
	if base.F64_ge(v, float64(2.251799813685248e+15)) == 0 {
		goto bC
	}
	if base.F64_lt(v, float64(2.251804108652544e+15)) == 0 {
		goto bC
	}
	jb = base.I32_trunc_sat_f64_u(base.F64_add(v, float64(-2.251799813685248e+15)))
iw:
	de = base.I64_extend_i32_u(jb) | -2212217395085312
	goto a6
cH:
	qI = 9221120237041090560
	goto cI
bC:
	BN = 0
	i9 = Fn2512(m, BN, 4)
	a = m.M
	BO = *(*int32)(unsafe.Add(a, _consts[2]))
	dW = i9 + BO
	qJ = base.I64_trunc_sat_f64_u(base.F64_abs(v))
	*(*int64)(unsafe.Add(a, uint32(dW)+8)) = qJ
	*(*int32)(unsafe.Add(a, uint32(dW))) = base.F64_lt(v, float64(0))
	if uint64(qJ) < 4294967296 {
		goto ix
	}
	ja = 2
iy:
	*(*int32)(unsafe.Add(a, uint32(dW)+4)) = ja
	jb = i9
	goto iw
ix:
	ja = 1
	goto iy
cJ:
	qK = -2243003720663040
	goto cK
C:
	df = qN<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(w)) | -2251799813685248
	goto a7
cL:
	if base.F64_ge(w, float64(0)) == 0 {
		goto iz
	}
	if base.F64_lt(w, float64(4.294967296e+09)) != 0 {
		goto C
	}
iz:
	if base.F64_ge(w, float64(2.251799813685248e+15)) == 0 {
		goto bD
	}
	if base.F64_lt(w, float64(2.251804108652544e+15)) == 0 {
		goto bD
	}
	jg = base.I32_trunc_sat_f64_u(base.F64_add(w, float64(-2.251799813685248e+15)))
iA:
	df = base.I64_extend_i32_u(jg) | -2212217395085312
	goto a7
cM:
	qQ = 9221120237041090560
	goto cN
bD:
	BQ = 0
	je = Fn2512(m, BQ, 4)
	a = m.M
	BR = *(*int32)(unsafe.Add(a, _consts[2]))
	dX = je + BR
	qR = base.I64_trunc_sat_f64_u(base.F64_abs(w))
	*(*int64)(unsafe.Add(a, uint32(dX)+8)) = qR
	*(*int32)(unsafe.Add(a, uint32(dX))) = base.F64_lt(w, float64(0))
	if uint64(qR) < 4294967296 {
		goto iB
	}
	jf = 2
iC:
	*(*int32)(unsafe.Add(a, uint32(dX)+4)) = jf
	jg = je
	goto iA
iB:
	jf = 1
	goto iC
cO:
	qS = -2243003720663040
	goto cP
aZ:
	XY = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = XY
	XZ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = XZ
	Fn2643(m, b+14848, b+3040, 87904, 1445480)
	a = m.M
	Cg = m.ExcPending
	if Cg != 0 {
		goto a
	}
	rj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = rj
	rk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = rk
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = rk
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = rj
	X0 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = X0
	X1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = X1
	Fn2643(m, b+14848, b+3024, 87936, 1445552)
	a = m.M
	Ch = m.ExcPending
	if Ch != 0 {
		goto a
	}
	eL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = eM
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = eM
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = eL
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = eM
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = eL
	Fn2643(m, b+14848, b+3008, 91464, 1445624)
	a = m.M
	Ci = m.ExcPending
	if Ci != 0 {
		goto a
	}
	rl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = rl
	rm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = rm
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = rm
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = rl
	X2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = X2
	X3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = X3
	X4 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = X4
	X5 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = X5
	Fn118(m, b+14848, b+2992, b+2976)
	a = m.M
	Cj = m.ExcPending
	if Cj != 0 {
		goto a
	}
	rn = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1082]))) = rn
	ro = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1083]))) = ro
	X6 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = X6
	X7 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = X7
	X8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = X8
	X9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = X9
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = rn
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = ro
	Ya = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = Ya
	Yb = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = Yb
	Fn633(m, b+14848, l1, b+2960, b+2944, b+2928, b+2912)
	a = m.M
	Ck = m.ExcPending
	if Ck != 0 {
		goto a
	}
	Yc = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = Yc
	Yd = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = Yd
	Fn2643(m, b+14848, b+2896, 87936, 1445696)
	a = m.M
	Cl = m.ExcPending
	if Cl != 0 {
		goto a
	}
	eN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = eO
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = eO
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = eN
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = eO
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = eN
	Fn2643(m, b+14848, b+2880, 69344, 1445768)
	a = m.M
	Cm = m.ExcPending
	if Cm != 0 {
		goto a
	}
	eP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = eQ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = eP
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = eQ
	bf = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = 37
	f = d + l1
	rp = int64(*(*uint8)(unsafe.Add(a, uint32(f)+2416)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = rp
	aeO = *(*float64)(unsafe.Add(a, uint32(f)+2408))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = aeO
	Ye = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = Ye
	Yf = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = Yf
	Yg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = Yg
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = rp
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = eP
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = eQ
	Fn59(m, b+14848, l1, b+2864, b+2848, b+2832)
	a = m.M
	Cn = m.ExcPending
	if Cn != 0 {
		goto a
	}
	Yh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = Yh
	Yi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = Yi
	Yj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = Yj
	Yk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = Yk
	Fn2643(m, b+14848, b+2816, 69344, 1445840)
	a = m.M
	Co = m.ExcPending
	if Co != 0 {
		goto a
	}
	eR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = eR
	Yl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = Yl
	dj = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	dk = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	rq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	if rq != 1 {
		goto iD
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = 2
	jq = base.B2i32(eR != 1) | base.F64_ne(dj, dk)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = base.F64_convert_i32_u(jq)
	if jq != 0 {
		goto r
	}
aM:
	Fn785(m, b+14848, l1)
	a = m.M
	CA = m.ExcPending
	if CA != 0 {
		goto a
	}
	Yy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = Yy
	Yz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = Yz
	Fn2643(m, b+14848, b+2688, 91464, 1445912)
	a = m.M
	CB = m.ExcPending
	if CB != 0 {
		goto a
	}
	rB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = rB
	rC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = rC
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = rC
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = rB
	YA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = YA
	YB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = YB
	Fn2643(m, b+14848, b+2672, 94072, 1445984)
	a = m.M
	CC = m.ExcPending
	if CC != 0 {
		goto a
	}
	eS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = eS
	YC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = YC
	if 1 < uint64(eS+-1) {
		goto iE
	}
	tn = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	to = float64(0)
	if base.F64_gt(tn, to)|base.F64_lt(tn, to) == 1 {
		goto bE
	}
bF:
	Fn58(m, b+14848, l1)
	a = m.M
	D2 = m.ExcPending
	if D2 != 0 {
		goto a
	}
	aa2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = aa2
	aa3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = aa3
	aa4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = aa4
	aa5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = aa5
	bK = b + 1680
	aZ = b + 1664
	D3 = m.G0
	ax = D3 - 32
	m.G0 = ax
	r7 = *(*int64)(unsafe.Add(a, uint32(bK)+8))
	if r7 != 1 {
		goto iF
	}
	aa6 = *(*int64)(unsafe.Add(a, uint32(aZ)+8))
	ae4 = *(*float64)(unsafe.Add(a, uint32(bK)))
	ae5 = *(*float64)(unsafe.Add(a, uint32(aZ)))
	cV = base.B2i32(aa6 == 1) & base.F64_eq(ae4, ae5)
aN:
	m.G0 = ax + 32
	if cV == 0 {
		goto iG
	}
	abb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = abb
	abc = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = abc
	abd = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = abd
	abe = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = abe
	abf = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = abf
	abg = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = abg
	Fn134(m, b+14848, l1, b+1648, b+1632, b+1616)
	a = m.M
	D5 = m.ExcPending
	if D5 != 0 {
		goto a
	}
	abh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = abh
	abi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(l3))) = abi
aO:
	abt = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = abt
	abu = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = abu
	goto b
bT:
	B8 = Fn2534(m, jk, ji)
	a = m.M
	bF = B8
	goto bU
v:
	dg = q8<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(x)) | -2251799813685248
	goto a0
bV:
	if base.F64_ge(x, float64(0)) == 0 {
		goto iH
	}
	if base.F64_lt(x, float64(4.294967296e+09)) != 0 {
		goto v
	}
iH:
	if base.F64_ge(x, float64(2.251799813685248e+15)) == 0 {
		goto bG
	}
	if base.F64_lt(x, float64(2.251804108652544e+15)) == 0 {
		goto bG
	}
	jo = base.I32_trunc_sat_f64_u(base.F64_add(x, float64(-2.251799813685248e+15)))
iI:
	dg = base.I64_extend_i32_u(jo) | -2212217395085312
	goto a0
bW:
	rb = 9221120237041090560
	goto bX
bG:
	B9 = 0
	jm = Fn2512(m, B9, 4)
	a = m.M
	Ca = *(*int32)(unsafe.Add(a, _consts[2]))
	dZ = jm + Ca
	rc = base.I64_trunc_sat_f64_u(base.F64_abs(x))
	*(*int64)(unsafe.Add(a, uint32(dZ)+8)) = rc
	*(*int32)(unsafe.Add(a, uint32(dZ))) = base.F64_lt(x, float64(0))
	if uint64(rc) < 4294967296 {
		goto iJ
	}
	jn = 2
iK:
	*(*int32)(unsafe.Add(a, uint32(dZ)+4)) = jn
	jo = jm
	goto iI
iJ:
	jn = 1
	goto iK
bY:
	rd = -2243003720663040
	goto bZ
r:
	Yq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = Yq
	Yr = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = Yr
	ju = int32(*(*uint8)(unsafe.Add(a, _consts[1023])))
	jv = int32(*(*uint16)(unsafe.Add(a, uint32(ju<<1)+uint32(_consts[4]))))
	d0 = ju * 12
	cM = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[5])))
	Cq = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[6])))
	if uint32(Cq) <= uint32(cM) {
		goto iL
	}
	*(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[5]))) = cM + jv
	Cr = *(*int32)(unsafe.Add(a, _consts[7]))
	Cs = 72
	*(*uint8)(unsafe.Add(a, uint32(Cr+int32(uint32(cM)>>4)))) = uint8(Cs)
	aW = cM
iM:
	Cu = 0
	jw = *(*int32)(unsafe.Add(a, _consts[2]))
	cN = jw + aW
	*(*int32)(unsafe.Add(a, uint32(cN)+12)) = Cu
	*(*int32)(unsafe.Add(a, uint32(cN)+8)) = 4
	jx = aW + 16
	*(*int32)(unsafe.Add(a, uint32(cN)+4)) = jx
	*(*int32)(unsafe.Add(a, uint32(cN))) = 0
	base.MemoryFill(m, jw+jx, int32(0), int32(32))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = 37
	aeP = *(*float64)(unsafe.Add(a, uint32(f)+2408))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1084]))) = aeP
	rr = int64(*(*uint8)(unsafe.Add(a, uint32(f)+2416)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1085]))) = rr
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = rr
	Ys = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1084])))
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = Ys
	jy = b + 2768
	y = *(*float64)(unsafe.Add(a, uint32(jy)))
	rs = *(*int64)(unsafe.Add(a, uint32(jy)+8))
	rt = rs + -1
	if 3 < uint64(rt) {
		goto aP
	}
	switch base.I32_wrap_i64(rt) {
	default:
	case 1, 2:
		goto aP
	case 3:
		goto iN
	}
	ru = base.I64_reinterpret_f64(y)
	if 18444492273895866367 < uint64(ru) {
		goto iO
	}
	rv = ru
iP:
	dh = rv
bH:
	Cx = 0
	Cy = *(*int32)(unsafe.Add(a, _consts[2]))
	jC = Cy + aW
	*(*int32)(unsafe.Add(a, uint32(jC))) = 1
	if dh == 0 {
		goto iQ
	}
	rx = dh
iR:
	*(*int64)(unsafe.Add(a, uint32(jC+Cx)+16)) = rx
	*(*int32)(unsafe.Add(a, uint32(d+aW))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = base.F64_convert_i32_u(aW)
	ry = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = ry
	rz = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1086]))) = rz
	rA = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1087]))) = rA
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = ry
	Yt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = Yt
	Yu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = Yu
	Yv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = Yv
	Yw = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	Yx = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = rz
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = rA
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = Yx
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = Yw
	Fn465(m, b+14848, l1, b+2752, b+2736, b+2720, b+2704)
	a = m.M
	Cz = m.ExcPending
	if Cz != 0 {
		goto a
	}
	goto aM
iD:
	jr = base.I32_wrap_i64(eR)
	js = base.I32_wrap_i64(rq)
	if js&-129 != 67 {
		goto iS
	}
	if jr&-129 == 67 {
		goto iT
	}
iS:
	if js == jr {
		goto iU
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = 4607182418800017408
	goto r
iT:
	Ym = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = Ym
	Yn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = Yn
	Yo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = Yo
	Yp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = Yp
	jt = Fn2625(m, b+2800, b+2784)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = 2
	if jt != 0 {
		goto iV
	}
	tm = float64(1)
iW:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = tm
	if jt != 0 {
		goto aM
	}
	goto r
iU:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = 2
	Cp = base.B2i32(base.I32_trunc_sat_f64_u(dj) != base.I32_trunc_sat_f64_u(dk))
	if base.I32_trunc_sat_f64_u(dj) != base.I32_trunc_sat_f64_u(dk) {
		goto iX
	}
	tl = float64(0)
iY:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = tl
	if base.I32_trunc_sat_f64_u(dj) != base.I32_trunc_sat_f64_u(dk) {
		goto r
	}
	goto aM
iX:
	tl = float64(1)
	goto iY
iV:
	tm = float64(0)
	goto iW
iL:
	Ct = Fn2534(m, jv, 72)
	a = m.M
	aW = Ct
	goto iM
aP:
	dh = rs<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(y)) | -2251799813685248
	goto bH
iN:
	if base.F64_ge(y, float64(0)) == 0 {
		goto iZ
	}
	if base.F64_lt(y, float64(4.294967296e+09)) != 0 {
		goto aP
	}
iZ:
	if base.F64_ge(y, float64(2.251799813685248e+15)) == 0 {
		goto bI
	}
	if base.F64_lt(y, float64(2.251804108652544e+15)) == 0 {
		goto bI
	}
	jB = base.I32_trunc_sat_f64_u(base.F64_add(y, float64(-2.251799813685248e+15)))
i0:
	dh = base.I64_extend_i32_u(jB) | -2212217395085312
	goto bH
iO:
	rv = 9221120237041090560
	goto iP
bI:
	Cv = 0
	jz = Fn2512(m, Cv, 4)
	a = m.M
	Cw = *(*int32)(unsafe.Add(a, _consts[2]))
	d1 = jz + Cw
	rw = base.I64_trunc_sat_f64_u(base.F64_abs(y))
	*(*int64)(unsafe.Add(a, uint32(d1)+8)) = rw
	*(*int32)(unsafe.Add(a, uint32(d1))) = base.F64_lt(y, float64(0))
	if uint64(rw) < 4294967296 {
		goto i1
	}
	jA = 2
i2:
	*(*int32)(unsafe.Add(a, uint32(d1)+4)) = jA
	jB = jz
	goto i0
i1:
	jA = 1
	goto i2
iQ:
	rx = -2243003720663040
	goto iR
s:
	abr = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = abr
	abs = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = abs
	Fn2643(m, b+14848, b+1536, 87840, 1447424)
	a = m.M
	D7 = m.ExcPending
	if D7 != 0 {
		goto a
	}
	r8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = r8
	r9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = r9
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = r8
	*(*int64)(unsafe.Add(a, uint32(l3))) = r9
	goto aO
bE:
	YF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = YF
	YG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = YG
	YH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = YH
	YI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = YI
	Fn2643(m, b+14848, b+2640, 69344, 1446056)
	a = m.M
	CE = m.ExcPending
	if CE != 0 {
		goto a
	}
	rD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = rD
	rE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = rE
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = rE
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = rD
	CF = 3
	jD = int32(*(*uint8)(unsafe.Add(a, _consts[1023])))
	jE = int32(*(*uint16)(unsafe.Add(a, uint32(jD<<1)+uint32(_consts[4]))))
	d2 = jD * 12
	cO = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[5])))
	CG = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[6])))
	if uint32(CG) <= uint32(cO) {
		goto i3
	}
	*(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[5]))) = cO + jE
	CH = *(*int32)(unsafe.Add(a, _consts[7]))
	CI = 7
	*(*uint8)(unsafe.Add(a, uint32(CH+int32(uint32(cO)>>4)))) = uint8(CI)
	cP = cO
i4:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = base.F64_convert_i32_u(cP)
	CK = 0
	CL = *(*int32)(unsafe.Add(a, _consts[2]))
	cQ = CL + cP
	*(*uint16)(unsafe.Add(a, uint32(cQ)+2)) = uint16(CF)
	*(*uint16)(unsafe.Add(a, uint32(cQ))) = uint16(CK)
	*(*int64)(unsafe.Add(a, uint32(cQ)+4)) = 65536
	jF = cP + 16
	jG = 2147483647
	if uint32(jF) < uint32(jG) {
		goto i5
	}
	jH = jG
i6:
	*(*int32)(unsafe.Add(a, uint32(cQ)+12)) = jH
	aeQ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	at = d + base.I32_trunc_sat_f64_u(aeQ)
	aeR = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*float64)(unsafe.Add(a, uint32(at)+24)) = aeR
	YJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(at)+32)) = 0
	*(*uint8)(unsafe.Add(a, uint32(at)+16)) = uint8(YJ)
	CM = 2
	*(*uint8)(unsafe.Add(a, uint32(at)+17)) = uint8(CM)
	aeS = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*float64)(unsafe.Add(a, uint32(at)+40)) = aeS
	YK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*uint8)(unsafe.Add(a, uint32(at)+18)) = uint8(YK)
	CN = 3
	*(*uint16)(unsafe.Add(a, uint32(at))) = uint16(CN)
	jI = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[1088])))
	if jI != 0 {
		goto i7
	}
	CO = 0
	CP = m.G0
	au = CP - 32
	m.G0 = au
	CQ = *(*int32)(unsafe.Add(a, _consts[2]))
	bG = *(*int32)(unsafe.Add(a, uint32(CQ)+uint32(_consts[1089])))
	d3 = Fn2603(m, bG, bG)
	a = m.M
	jJ = bG << 3
	if jJ == CO {
		goto i8
	}
	d4 = *(*int32)(unsafe.Add(a, _consts[2]))
	CR = *(*int32)(unsafe.Add(a, uint32(d4+d3)+4))
	base.MemoryCopy(m, d4+CR, d4+111192, jJ)
i8:
	if bG < 1 {
		goto i9
	}
	CS = 0
	CT = *(*int32)(unsafe.Add(a, _consts[2]))
	d5 = 111192
	d6 = CS
	d7 = CT
ja:
	rF = *(*int64)(unsafe.Add(a, uint32(d7+d5)))
	if rF&-8796093022208 != -1618481116086272 {
		jK = d7
		goto jb
	}
	CU = Fn2612(m, base.I32_wrap_i64(rF))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(au)+16)) = base.F64_convert_i32_u(CU)
	rG = 72
	*(*int64)(unsafe.Add(a, uint32(au)+24)) = rG
	*(*int64)(unsafe.Add(a, uint32(au)+8)) = rG
	YL = *(*int64)(unsafe.Add(a, uint32(au)+16))
	*(*int64)(unsafe.Add(a, uint32(au))) = YL
	Fn2609(m, d3, d6, au)
	a = m.M
	CV = *(*int32)(unsafe.Add(a, _consts[2]))
	jK = CV
jb:
	jL = d6 + 1
	if bG != jL {
		d5 = d5 + 8
		d6 = jL
		d7 = jK
		goto ja
	}
i9:
	m.G0 = au + 32
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1090]))) = base.F64_convert_i32_u(d3)
	rH = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1091]))) = rH
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = rH
	YM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = YM
	YN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = YN
	YO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1090])))
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = YO
	Fn1487(m, b+14848, b+2624, 1073096, b+2608)
	a = m.M
	CW = m.ExcPending
	if CW != 0 {
		goto a
	}
jc:
	YP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = YP
	YQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = YQ
	YR = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = YR
	YS = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = YS
	Fn2643(m, b+12688, b+2592, 87960, 1446128)
	a = m.M
	CX = m.ExcPending
	if CX != 0 {
		goto a
	}
	CY = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	if CY == 0 {
		goto jd
	}
	YT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = YT
	YU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = YU
	YV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = YV
	YW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = YW
	Fn1562(m, b+14848, b+2576, 88784, b+2560, 1446200, 1)
	a = m.M
	CZ = m.ExcPending
	if CZ != 0 {
		goto a
	}
	YX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = YX
	YY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = YY
	C0 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if C0 == 0 {
		goto je
	}
	YZ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = YZ
	Y0 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = Y0
	Y1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = Y1
	Y2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = Y2
	Fn1562(m, b+12576, b+2544, 87936, b+2528, 1446272, 1)
	a = m.M
	C1 = m.ExcPending
	if C1 != 0 {
		goto a
	}
	C2 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if C2 != 9 {
		goto jf
	}
	Y3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = Y3
	Y4 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = Y4
	Fn1130(m, b+12560, b+2496)
	a = m.M
	C3 = m.ExcPending
	if C3 != 0 {
		goto a
	}
jg:
	Y9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	if Y9 == 1 {
		jM = b + 12560
		goto jh
	}
	Za = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = Za
	Zb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = Zb
	Fn1032(m, b+14848, b+2480)
	a = m.M
	C5 = m.ExcPending
	if C5 != 0 {
		goto a
	}
	jM = b + 14848
jh:
	bg = *(*float64)(unsafe.Add(a, uint32(jM)))
	if base.F64_lt(base.F64_abs(bg), float64(9.223372036854776e+18)) == 0 {
		goto ji
	}
	jO = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bg))
jj:
	if jO&256 == 0 {
		goto jk
	}
	Zc = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = Zc
	Zd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = Zd
	Ze = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = Ze
	Zf = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = Zf
	Zg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = Zg
	Zh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = Zh
	Zi = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = Zi
	Zj = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = Zj
	Fn66(m, b+14848, l1, b+2464, b+2448, b+2432, b+2416)
	a = m.M
	C6 = m.ExcPending
	if C6 != 0 {
		goto a
	}
	Zk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = Zk
	Zl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(l3))) = Zl
	goto aO
iE:
	if eS == 0 {
		goto bF
	}
	YD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = YD
	YE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = YE
	CD = Fn2518(m, b+2656)
	a = m.M
	if CD == 0 {
		goto bF
	}
	goto bE
i3:
	CJ = Fn2534(m, jE, 7)
	a = m.M
	cP = CJ
	goto i4
i5:
	jH = jF
	goto i6
i7:
	*(*uint16)(unsafe.Add(a, uint32(at)+6)) = uint16(jI)
	goto jc
jl:
	Fn2532(m, 42, 67560)
	a = m.M
	D1 = m.ExcPending
	if D1 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
jm:
	Fn2532(m, 42, 67560)
	a = m.M
	D0 = m.ExcPending
	if D0 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
je:
	Fn2532(m, 42, 67560)
	a = m.M
	DZ = m.ExcPending
	if DZ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
jd:
	Fn2532(m, 42, 67560)
	a = m.M
	DY = m.ExcPending
	if DY != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
jf:
	Y5 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = Y5
	Y6 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = Y6
	Fn2643(m, b+14848, b+2512, 32800, 1446344)
	a = m.M
	C4 = m.ExcPending
	if C4 != 0 {
		goto a
	}
	Y7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = Y7
	Y8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = Y8
	goto jg
ji:
	if 9218868437227405311 < base.I64_reinterpret_f64(bg)&9223372036854775807 {
		jN = 0
		goto jn
	}
	tp = float64(4.294967296e+09)
	fj = base.F64_copysign(base.F64_sub(bg, base.F64_mul(base.F64_trunc(base.F64_mul(bg, float64(2.3283064365386963e-10))), tp)), bg)
	if base.F64_lt(fj, float64(0)) != 0 {
		goto jo
	}
	tq = fj
jp:
	jN = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(tq))
jn:
	jO = jN
	goto jj
jo:
	tq = base.F64_add(fj, tp)
	goto jp
jk:
	Zm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = Zm
	Zn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = Zn
	Zo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = Zo
	Zp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = Zp
	bH = b + 2400
	aX = b + 2384
	C7 = m.G0
	av = C7 - 32
	m.G0 = av
	rI = *(*int64)(unsafe.Add(a, uint32(bH)+8))
	if rI != 1 {
		goto jq
	}
	Zq = *(*int64)(unsafe.Add(a, uint32(aX)+8))
	aeT = *(*float64)(unsafe.Add(a, uint32(bH)))
	aeU = *(*float64)(unsafe.Add(a, uint32(aX)))
	cR = base.B2i32(Zq == 1) & base.F64_eq(aeT, aeU)
aQ:
	m.G0 = av + 32
	if cR != 0 {
		goto jr
	}
	jR = int32(*(*uint8)(unsafe.Add(a, _consts[3])))
	jS = 72
	jT = int32(*(*uint16)(unsafe.Add(a, uint32(jR<<1)+uint32(_consts[4]))))
	d8 = jR * 12
	cS = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[5])))
	C9 = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[6])))
	if uint32(C9) <= uint32(cS) {
		goto js
	}
	*(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[5]))) = cS + jT
	Da = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*uint8)(unsafe.Add(a, uint32(Da+int32(uint32(cS)>>4)))) = uint8(jS)
	bI = cS
jt:
	cT = d + bI
	*(*int64)(unsafe.Add(a, uint32(cT)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(cT)+4)) = bI + 16
	*(*int32)(unsafe.Add(a, uint32(cT))) = 0
	rJ = 4646166703074443264
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1092]))) = rJ
	rK = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1093]))) = rK
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = rK
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = rJ
	jU = b + 1936
	z = *(*float64)(unsafe.Add(a, uint32(jU)))
	rL = *(*int64)(unsafe.Add(a, uint32(jU)+8))
	rM = rL + -1
	if 3 < uint64(rM) {
		goto aR
	}
	switch base.I32_wrap_i64(rM) {
	default:
	case 1, 2:
		goto aR
	case 3:
		goto ju
	}
	rN = base.I64_reinterpret_f64(z)
	if 18444492273895866367 < uint64(rN) {
		goto jv
	}
	rO = rN
jw:
	di = rO
bJ:
	De = 0
	Df = *(*int32)(unsafe.Add(a, _consts[2]))
	jY = Df + bI
	*(*int32)(unsafe.Add(a, uint32(jY))) = 1
	if di == 0 {
		goto jx
	}
	rQ = di
jy:
	*(*int64)(unsafe.Add(a, uint32(jY+De)+16)) = rQ
	*(*int32)(unsafe.Add(a, uint32(cT))) = 1
	aE = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1094]))) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1095]))) = aE
	rR = 4646166703074443264
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1096]))) = rR
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1097]))) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1098]))) = aE
	rS = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1099]))) = rS
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1100]))) = base.F64_convert_i32_u(bI)
	rT = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1101]))) = rT
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = rS
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = rR
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = rT
	Zv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1100])))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = Zv
	Fn798(m, b+12544, b+1920, b+1904, b+1888, b+1872)
	a = m.M
	Dg = m.ExcPending
	if Dg != 0 {
		goto a
	}
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1102]))) = n
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1103]))) = n
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1104]))) = n
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1105]))) = n
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1106]))) = n
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1107]))) = n
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = n
	Zw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = Zw
	Zx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = Zx
	Fn1015(m, b+12528, b+1856, b+1840, b+1824, b+1808)
	a = m.M
	Dh = m.ExcPending
	if Dh != 0 {
		goto a
	}
	Zy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = Zy
	Zz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = Zz
	ZA = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = ZA
	ZB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = ZB
	Fn238(m, b+12640, l1, b+1792, b+1776)
	a = m.M
	Di = m.ExcPending
	if Di != 0 {
		goto a
	}
	ZC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = ZC
	ZD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = ZD
	Fn703(m, b+14848, l1, b+1760)
	a = m.M
	Dj = m.ExcPending
	if Dj != 0 {
		goto a
	}
	ZE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = ZE
	ZF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = ZF
	ZG = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = ZG
	ZH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = ZH
	ZI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = ZI
	ZJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = ZJ
	ZK = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = ZK
	ZL = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = ZL
	Fn66(m, b+14848, l1, b+1744, b+1728, b+1712, b+1696)
	a = m.M
	Dk = m.ExcPending
	if Dk != 0 {
		goto a
	}
	ZM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = ZM
	ZN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(l3))) = ZN
	goto aO
jr:
	ZO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = ZO
	ZP = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = ZP
	Fn2643(m, b+12544, b+2368, 87856, 1446560)
	a = m.M
	Dl = m.ExcPending
	if Dl != 0 {
		goto a
	}
	ZQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = ZQ
	ZR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = ZR
	Fn2643(m, b+12528, b+2352, 72688, 1446632)
	a = m.M
	Dm = m.ExcPending
	if Dm != 0 {
		goto a
	}
	ZS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = ZS
	ZT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(l2))) = ZT
	ZU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = ZU
	ZV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = ZV
	Fn2643(m, b+14848, b+2336, 72672, 1446704)
	a = m.M
	Dn = m.ExcPending
	if Dn != 0 {
		goto a
	}
	rU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = rU
	rV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = rV
	rW = 4621256167635550208
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1108]))) = rW
	eT = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1109]))) = eT
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = rW
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = eT
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = rV
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = rU
	bJ = b + 2320
	aY = b + 2304
	Do = m.G0
	aw = Do - 32
	m.G0 = aw
	rX = *(*int64)(unsafe.Add(a, uint32(bJ)+8))
	if rX != eT {
		goto jz
	}
	ZW = *(*int64)(unsafe.Add(a, uint32(aY)+8))
	aeX = *(*float64)(unsafe.Add(a, uint32(bJ)))
	aeY = *(*float64)(unsafe.Add(a, uint32(aY)))
	cU = base.B2i32(ZW == 1) & base.F64_eq(aeX, aeY)
aS:
	m.G0 = aw + 32
	if cU == 0 {
		goto jA
	}
	Z1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = Z1
	Z2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = Z2
	Fn2643(m, b+14848, b+2288, 88272, 1446776)
	a = m.M
	Dq = m.ExcPending
	if Dq != 0 {
		goto a
	}
	Z3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = Z3
	Z4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = Z4
	eb = b + 12528
jB:
	aad = *(*int64)(unsafe.Add(a, uint32(eb)+8))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = aad
	aae = *(*int64)(unsafe.Add(a, uint32(eb)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = aae
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = bf
	aaf = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = aaf
	aag = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = aag
	Fn2643(m, b+14848, b+2208, 93304, 1447064)
	a = m.M
	Dv = m.ExcPending
	if Dv != 0 {
		goto a
	}
	r0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = r0
	r1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = r1
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = r1
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = r0
	Fn658(m, b+12512, b+2192)
	a = m.M
	Dw = m.ExcPending
	if Dw != 0 {
		goto a
	}
	ae1 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*float64)(unsafe.Add(a, uint32(f)+2056)) = ae1
	r2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*uint8)(unsafe.Add(a, uint32(f)+2064)) = uint8(r2)
	if uint32(base.I32_wrap_i64(r2)) < 3 {
		goto aT
	}
	Dx = 0
	j1 = *(*int32)(unsafe.Add(a, _consts[220]))
	if j1 == Dx {
		goto aT
	}
	if uint32(l1) < uint32(j1) {
		goto jC
	}
	Dy = *(*int32)(unsafe.Add(a, _consts[221]))
	j2 = int32(uint32(l1) >> 5)
	j3 = Dy + j2&134217472 + j2&224
	aah = *(*int64)(unsafe.Add(a, uint32(j3)))
	aai = *(*int64)(unsafe.Add(a, uint32(j3)+16))
	if aah&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(aai^-1) == 0 {
		goto aT
	}
jC:
	Dz = *(*int32)(unsafe.Add(a, _consts[222]))
	DA = 1
	*(*uint8)(unsafe.Add(a, uint32(Dz+int32(uint32(l1)>>9)))) = uint8(DA)
aT:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = bf
	ae2 = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(f)+2008)) = ae2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = 37
	aaj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*uint8)(unsafe.Add(a, uint32(f)+2016)) = uint8(aaj)
	DB = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if uint32(DB) < 3 {
		goto aU
	}
	DC = 0
	j4 = *(*int32)(unsafe.Add(a, _consts[220]))
	if j4 == DC {
		goto aU
	}
	if uint32(l1) < uint32(j4) {
		goto jD
	}
	DD = *(*int32)(unsafe.Add(a, _consts[221]))
	j5 = int32(uint32(l1) >> 5)
	j6 = DD + j5&134217472 + j5&224
	aak = *(*int64)(unsafe.Add(a, uint32(j6)))
	aal = *(*int64)(unsafe.Add(a, uint32(j6)+16))
	if aak&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(aal^-1) == 0 {
		goto aU
	}
jD:
	DE = *(*int32)(unsafe.Add(a, _consts[222]))
	DF = 1
	*(*uint8)(unsafe.Add(a, uint32(DE+int32(uint32(l1)>>9)))) = uint8(DF)
aU:
	DG = 2
	*(*uint8)(unsafe.Add(a, uint32(f)+2048)) = uint8(DG)
	*(*int64)(unsafe.Add(a, uint32(f)+2040)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = bf
	DH = 7
	*(*uint8)(unsafe.Add(a, uint32(f)+2096)) = uint8(DH)
	*(*int64)(unsafe.Add(a, uint32(f)+2088)) = 0
	DI = 0
	j7 = *(*int32)(unsafe.Add(a, _consts[220]))
	if j7 == DI {
		goto bK
	}
	if uint32(l1) < uint32(j7) {
		goto jE
	}
	DJ = *(*int32)(unsafe.Add(a, _consts[221]))
	j8 = int32(uint32(l1) >> 5)
	j9 = DJ + j8&134217472 + j8&224
	aam = *(*int64)(unsafe.Add(a, uint32(j9)))
	aan = *(*int64)(unsafe.Add(a, uint32(j9)+16))
	if aam&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(aan^-1) == 0 {
		goto bK
	}
jE:
	DK = *(*int32)(unsafe.Add(a, _consts[222]))
	DL = 1
	*(*uint8)(unsafe.Add(a, uint32(DK+int32(uint32(l1)>>9)))) = uint8(DL)
bK:
	DM = 2
	*(*uint8)(unsafe.Add(a, uint32(f)+2032)) = uint8(DM)
	*(*int64)(unsafe.Add(a, uint32(f)+2024)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = bf
	a1 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1110]))) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1111]))) = a1
	r3 = int64(*(*uint8)(unsafe.Add(a, uint32(f)+3408)))
	ae3 = *(*float64)(unsafe.Add(a, uint32(f)+3400))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = ae3
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = r3
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1112]))) = a1
	r4 = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1113]))) = r4
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = r3
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = a1
	aao = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = aao
	aap = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	aaq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = r4
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = aaq
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = aap
	aar = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = aar
	aas = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = aas
	aat = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = aat
	aau = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = aau
	Fn2471(m, b+14848, b+2176, b+2160, b+2144, b+2128, b+2112, b+2096)
	a = m.M
	DN = m.ExcPending
	if DN != 0 {
		goto a
	}
	aav = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = aav
	aaw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(l4))) = aaw
	DO = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if DO == 0 {
		goto jm
	}
	aax = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = aax
	aay = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = aay
	aaz = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = aaz
	aaA = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = aaA
	Fn1562(m, b+14848, b+2080, 87840, b+2064, 1447136, 1)
	a = m.M
	DP = m.ExcPending
	if DP != 0 {
		goto a
	}
	aaB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = aaB
	aaC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = aaC
jF:
	r5 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(r5+-1) {
		goto jG
	}
	tr = *(*float64)(unsafe.Add(a, uint32(l4)))
	ts = float64(0)
	if base.F64_gt(tr, ts)|base.F64_lt(tr, ts) == 1 {
		goto bL
	}
	goto s
jq:
	jP = *(*int32)(unsafe.Add(a, uint32(aX)+8))
	jQ = base.I32_wrap_i64(rI)
	if jQ&-129 != 67 {
		goto jH
	}
	if jP&-129 == 67 {
		Zr = *(*int64)(unsafe.Add(a, uint32(bH)+8))
		*(*int64)(unsafe.Add(a, uint32(av)+24)) = Zr
		Zs = *(*int64)(unsafe.Add(a, uint32(bH)))
		*(*int64)(unsafe.Add(a, uint32(av)+16)) = Zs
		Zt = *(*int64)(unsafe.Add(a, uint32(aX)))
		*(*int64)(unsafe.Add(a, uint32(av))) = Zt
		Zu = *(*int64)(unsafe.Add(a, uint32(aX)+8))
		*(*int64)(unsafe.Add(a, uint32(av)+8)) = Zu
		C8 = Fn2625(m, av+16, av)
		a = m.M
		cR = C8
		goto aQ
	}
jH:
	if jQ != jP {
		cR = 0
		goto aQ
	}
	aeV = *(*float64)(unsafe.Add(a, uint32(bH)))
	aeW = *(*float64)(unsafe.Add(a, uint32(aX)))
	cR = base.B2i32(base.I32_trunc_sat_f64_u(aeV) == base.I32_trunc_sat_f64_u(aeW))
	goto aQ
js:
	Db = Fn2534(m, jT, jS)
	a = m.M
	bI = Db
	goto jt
aR:
	di = rL<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(z)) | -2251799813685248
	goto bJ
ju:
	if base.F64_ge(z, float64(0)) == 0 {
		goto jI
	}
	if base.F64_lt(z, float64(4.294967296e+09)) != 0 {
		goto aR
	}
jI:
	if base.F64_ge(z, float64(2.251799813685248e+15)) == 0 {
		goto bM
	}
	if base.F64_lt(z, float64(2.251804108652544e+15)) == 0 {
		goto bM
	}
	jX = base.I32_trunc_sat_f64_u(base.F64_add(z, float64(-2.251799813685248e+15)))
jJ:
	di = base.I64_extend_i32_u(jX) | -2212217395085312
	goto bJ
jv:
	rO = 9221120237041090560
	goto jw
bM:
	Dc = 0
	jV = Fn2512(m, Dc, 4)
	a = m.M
	Dd = *(*int32)(unsafe.Add(a, _consts[2]))
	d9 = jV + Dd
	rP = base.I64_trunc_sat_f64_u(base.F64_abs(z))
	*(*int64)(unsafe.Add(a, uint32(d9)+8)) = rP
	*(*int32)(unsafe.Add(a, uint32(d9))) = base.F64_lt(z, float64(0))
	if uint64(rP) < 4294967296 {
		goto jK
	}
	jW = 2
jL:
	*(*int32)(unsafe.Add(a, uint32(d9)+4)) = jW
	jX = jV
	goto jJ
jK:
	jW = 1
	goto jL
jx:
	rQ = -2243003720663040
	goto jy
jA:
	Z5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = Z5
	Z6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = Z6
	Fn2643(m, b+14848, b+2272, 94288, 1446848)
	a = m.M
	Dr = m.ExcPending
	if Dr != 0 {
		goto a
	}
	rY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = rY
	rZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = rZ
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = rZ
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = rY
	Ds = Fn2624(m, b+2256, 97000, 4)
	a = m.M
	if Ds == 0 {
		ea = l2
		goto jM
	}
	Z7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = Z7
	Z8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = Z8
	Fn2643(m, b+12496, b+2240, 94816, 1446920)
	a = m.M
	Dt = m.ExcPending
	if Dt != 0 {
		goto a
	}
	Z9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = Z9
	aaa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = aaa
	Fn2643(m, b+12480, b+2224, 88272, 1446992)
	a = m.M
	Du = m.ExcPending
	if Du != 0 {
		goto a
	}
	ea = b + 12480
jM:
	aab = *(*int64)(unsafe.Add(a, uint32(ea)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = aab
	aac = *(*int64)(unsafe.Add(a, uint32(ea)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = aac
	eb = b + 12512
	goto jB
jz:
	jZ = *(*int32)(unsafe.Add(a, uint32(aY)+8))
	j0 = base.I32_wrap_i64(rX)
	if j0&-129 != 67 {
		goto jN
	}
	if jZ&-129 == 67 {
		ZX = *(*int64)(unsafe.Add(a, uint32(bJ)+8))
		*(*int64)(unsafe.Add(a, uint32(aw)+24)) = ZX
		ZY = *(*int64)(unsafe.Add(a, uint32(bJ)))
		*(*int64)(unsafe.Add(a, uint32(aw)+16)) = ZY
		ZZ = *(*int64)(unsafe.Add(a, uint32(aY)))
		*(*int64)(unsafe.Add(a, uint32(aw))) = ZZ
		Z0 = *(*int64)(unsafe.Add(a, uint32(aY)+8))
		*(*int64)(unsafe.Add(a, uint32(aw)+8)) = Z0
		Dp = Fn2625(m, aw+16, aw)
		a = m.M
		cU = Dp
		goto aS
	}
jN:
	if j0 != jZ {
		cU = 0
		goto aS
	}
	aeZ = *(*float64)(unsafe.Add(a, uint32(bJ)))
	ae0 = *(*float64)(unsafe.Add(a, uint32(aY)))
	cU = base.B2i32(base.I32_trunc_sat_f64_u(aeZ) == base.I32_trunc_sat_f64_u(ae0))
	goto aS
bL:
	aaF = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = aaF
	aaG = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = aaG
	DR = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if DR != 9 {
		goto jO
	}
	aaH = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = aaH
	aaI = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = aaI
	Fn1130(m, b+14848, b+2016)
	a = m.M
	DS = m.ExcPending
	if DS != 0 {
		goto a
	}
	aaJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = aaJ
	aaK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = aaK
jP:
	aaP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = aaP
	r6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = r6
	if r6 == 1 {
		ka = b + 12512
		goto jQ
	}
	aaQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = aaQ
	aaR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = aaR
	Fn1032(m, b+14848, b+2000)
	a = m.M
	DU = m.ExcPending
	if DU != 0 {
		goto a
	}
	ka = b + 14848
jQ:
	bh = *(*float64)(unsafe.Add(a, uint32(ka)))
	if base.F64_lt(base.F64_abs(bh), float64(9.223372036854776e+18)) == 0 {
		goto jR
	}
	kc = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bh))
jS:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = base.F64_convert_i32_s(kc&-134221827 | 134221824)
	DV = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	if DV == 0 {
		goto jl
	}
	aaS = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = aaS
	aaT = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = aaT
	aaU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = aaU
	aaV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = aaV
	Fn1562(m, b+14848, b+1984, 32800, b+1968, 1447280, 1)
	a = m.M
	DW = m.ExcPending
	if DW != 0 {
		goto a
	}
	aaW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = aaW
	aaX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = aaX
	aaY = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = aaY
	aaZ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = aaZ
	Fn2643(m, b+12464, b+1952, 87808, 1447352)
	a = m.M
	DX = m.ExcPending
	if DX != 0 {
		goto a
	}
	aa0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = aa0
	aa1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(l4))) = aa1
	goto jF
jG:
	if r5 == 0 {
		goto s
	}
	aaD = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = aaD
	aaE = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = aaE
	DQ = Fn2518(m, b+2048)
	a = m.M
	if DQ == 0 {
		goto s
	}
	goto bL
jO:
	aaL = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = aaL
	aaM = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = aaM
	Fn2643(m, b+14848, b+2032, 32800, 1447208)
	a = m.M
	DT = m.ExcPending
	if DT != 0 {
		goto a
	}
	aaN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = aaN
	aaO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = aaO
	goto jP
jR:
	if 9218868437227405311 < base.I64_reinterpret_f64(bh)&9223372036854775807 {
		kb = 0
		goto jT
	}
	tt = float64(4.294967296e+09)
	fk = base.F64_copysign(base.F64_sub(bh, base.F64_mul(base.F64_trunc(base.F64_mul(bh, float64(2.3283064365386963e-10))), tt)), bh)
	if base.F64_lt(fk, float64(0)) != 0 {
		goto jU
	}
	tu = fk
jV:
	kb = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(tu))
jT:
	kc = kb
	goto jS
jU:
	tu = base.F64_add(fk, tt)
	goto jV
iG:
	abj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = abj
	abk = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = abk
	abl = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = abl
	abm = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = abm
	abn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = abn
	abo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = abo
	abp = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = abp
	abq = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = abq
	Fn131(m, b+14848, l1, b+1600, b+1584, b+1568, b+1552)
	a = m.M
	D6 = m.ExcPending
	if D6 != 0 {
		goto a
	}
	goto s
iF:
	kd = *(*int32)(unsafe.Add(a, uint32(aZ)+8))
	ke = base.I32_wrap_i64(r7)
	if ke&-129 != 67 {
		goto jW
	}
	if kd&-129 == 67 {
		aa7 = *(*int64)(unsafe.Add(a, uint32(bK)+8))
		*(*int64)(unsafe.Add(a, uint32(ax)+24)) = aa7
		aa8 = *(*int64)(unsafe.Add(a, uint32(bK)))
		*(*int64)(unsafe.Add(a, uint32(ax)+16)) = aa8
		aa9 = *(*int64)(unsafe.Add(a, uint32(aZ)))
		*(*int64)(unsafe.Add(a, uint32(ax))) = aa9
		aba = *(*int64)(unsafe.Add(a, uint32(aZ)+8))
		*(*int64)(unsafe.Add(a, uint32(ax)+8)) = aba
		D4 = Fn2625(m, ax+16, ax)
		a = m.M
		cV = D4
		goto aN
	}
jW:
	if ke != kd {
		cV = 0
		goto aN
	}
	ae6 = *(*float64)(unsafe.Add(a, uint32(bK)))
	ae7 = *(*float64)(unsafe.Add(a, uint32(aZ)))
	cV = base.B2i32(base.I32_trunc_sat_f64_u(ae6) == base.I32_trunc_sat_f64_u(ae7))
	goto aN
}
func Fn795(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var f, b, g, h, i, j, k, l int32
	var n, o, p, q, r, s, t, u, v, w, x, y, c, d, e int64
	var z float64
	f = m.G0
	b = f - 2160
	m.G0 = b
	if 33030144 <= uint32(b+112) {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(g-(b+112)) < 131073 {
		goto b
	}
	Fn935(m, b+112)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
b:
	n = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = o
	Fn2643(m, b+96, b+64, 87840, 1151216)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l4))) = q
c:
	j = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if j != 7 {
		goto d
	}
	z = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.I32_trunc_sat_f64_u(z) == 0 {
		goto e
	}
d:
	r = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = w
	Fn796(m, b+80, l1, b+48, b+32, b+16)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = x
	y = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = y
	Fn2643(m, b+80, b, 87808, 1151288)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		c = *(*int64)(unsafe.Add(a, uint32(b)+88))
		*(*int64)(unsafe.Add(a, uint32(b)+104)) = c
		d = *(*int64)(unsafe.Add(a, uint32(b)+80))
		*(*int64)(unsafe.Add(a, uint32(b)+96)) = d
		*(*int64)(unsafe.Add(a, uint32(l4)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(l4))) = d
		goto c
	}
a:
	return
e:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(l0))) = e
	m.G0 = b + 2160
	return
}
func Fn796(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var R, fp, b, b6, X, b7, h, i, A, ax, ay, az, aY, fq, fr, fs int32
	var p, bh, v, w, ft, fu, b8, Y, fv, fw, k, b9, bi, fx, fy, fz int32
	var ca, fA, fB, cb, cc, fC, fD, cd, bj, bk, aA, ce, fE, fF, cf, fG int32
	var cg, fH, ch, ci, Z, aa, ab, S, cj, fI, fJ, fK, fL, fM, fN, e int32
	var f, g, c, fO, aZ, fP, aB, ac, fQ, B, ck, cl, fR, a0, aC, ad int32
	var fS, C, cm, cn, fT, a1, aD, ae, fU, D, co, cp, fV, a2, aE, af int32
	var fW, E, cq, cr, fX, a3, aF, ag, fY, F, cs, ct, fZ, a4, aG, ah int32
	var f0, G, cu, cv, f1, a5, aH, ai, f2, H, cw, cx, f3, a6, aI, aj int32
	var f4, I, cy, cz, f5, a7, aJ, ak, f6, J, cA, cB, f7, a8, aK, al int32
	var f8, K, cC, cD, f9, a9, aL, am, ga, L, cE, cF, gb, ba, gc, bl int32
	var gd, ge, gf, gg, gh, gi, gj, gk, gl, gm, gn, bm, gp, gq, gr, cG int32
	var cH, gs, gt, gu, gv, gw, gx, cI, gy, cJ, cK, gz, gA, gB, gC, gD int32
	var gE, gF, gG, gH, cL, gI, cM, cN, gJ, gK, gL, cO, gM, cP, cQ, gN int32
	var gO, bn, gP, gQ, gR, gS, cR, gT, bo, gU, x, y, cS, gV, cT, gW int32
	var cU, cV, gX, gY, gZ, g0, cW, g1, cX, cY, g2, g3, g4, cZ, g5, c0 int32
	var c1, g6, g7, g8, bp, g9, ha, c2, c3, hb, hc, c4, bq, br, aM, c5 int32
	var hd, he, c6, hf, c7, hg, c8, c9, n, o, s, t, u, q, da, hh int32
	var aN, an, hi, N, db, dc, hj, bb, dd, hk, hl, hm, hn, ho, bc, hp int32
	var hq, hr, hs, ht, hu, hv, hw, hx, aO, ao, hy, O, de, df, hz, aP int32
	var bs, hA, hB, aQ, ap, hC, P, dg, dh, hD, bd, di, hE, hF, hG, hH int32
	var hI, be, hJ, hK, hL, dj, dk, hM, hN, hO, dl, hP, dm, dn, hQ, hR int32
	var hS, hT, hU, do, hV, dp, dq, hW, hX, hY, dr, hZ, ds, dt, h0, h1 int32
	var h2, bt, h3, h4, h5, bu, h6, h7, h8, h9, du, aq, ia, ib, l, dv int32
	var bv, ic, id, ie, dw, ig, ih, ii, ij, aR, ik, il, aS, ar, im, Q int32
	var dx, dy, in, bf, io, ip, iq, bw, ir, is, it, iu, dz, iv, dA, dB int32
	var iw, ix, iy, iz, dC, iA, dD, dE, iB, iC, iD, iE, iF, dF, dG, iG int32
	var iH, dH, bx, by, aT, dI, iI, iJ, dJ, iK, dK, iL, dL, dM, as, at int32
	var aU, aV, aW, T, dN, iM, iN, iO, iP, iQ, iR, iS, iT, iU, iV, iW int32
	var bz, iX, bA, iY, iZ, i0, i1, i2, i3, dO, dP, bB, dQ, dR, i4, bC int32
	var i5, i6, i7, i8, i9, ja, jb int32
	var aX, bD, z, dS, jc, jd, je, dT, bE, au, jf, jg, d, av, jh, ji float64
	var jj, jk, jl, jm, jn, jo, jp, jq, jr, js, jt, ju, jv, jw, jx, jy float64
	var jz, jA, jB, jC, jD, jE, jF, jG, jH, jI, jJ, jK, jL, jM, jN, jO float64
	var jP, jQ, jR, jS, jT, jU, jV, jW, jX, jY, jZ, dU, dV, bF, dW, j0 float64
	var j1, dX, dY, j2, j3, j4, bG, dZ, j5, j6, j7, d0, d1, j8, d2, j9 float64
	var ka, bH, d3, r, kb, kc, kd, ke, kf, kg, d4, kh, ki, kj, kk, kl float64
	var d5, bI, d6, km, kn, ko, kp, kq, kr, ks, kt, ku, kv, d7, d8, kw float64
	var d9, ea, kx, ky, eb, ec, kz, ed, ee, ef, kA, kB, kC, kD, bJ, kE float64
	var eg, eh, kF, kG, aw, kH, ei, ej, bK, ek, el, em, kI float64
	var j, kJ, kK, en, kL, kM, kN, eo, U, ep, eq, kO, kP, kQ, kR, kS int64
	var kT, kU, kV, bL, bM, er, kW, kX, kY, kZ, k0, k1, k2, V, bN, es int64
	var k3, k4, et, k5, k6, k7, k8, k9, bO, eu, la, lb, ev, lc, ld, le int64
	var lf, lg, bP, ew, lh, li, ex, lj, lk, ll, lm, ln, bQ, ey, lo, lp int64
	var ez, lq, lr, ls, lt, lu, bR, eA, lv, lw, eB, lx, ly, lz, lA, lB int64
	var bS, eC, lC, lD, eD, lE, lF, lG, lH, lI, bT, eE, lJ, lK, eF, lL int64
	var lM, lN, lO, lP, bU, eG, lQ, lR, eH, lS, lT, lU, lV, lW, bV, eI int64
	var lX, lY, eJ, lZ, l5, l6, l7, l8, bW, eK, l9, ma, eL, mb, mc, md int64
	var me, mf, bX, eM, mg, mh, eN, mi, mj, mk, ml, mm, mn, mo, mp, mq int64
	var mr, ms, mt, mu, mv, mw, mx, my, mz, mA, mB, mC, mD, mE, mF, mG int64
	var bY, mH, mI, mJ, mK, eO, eP, mL, mM, mN, mO, mP, eQ, mQ, mR, mS int64
	var mT, mU, mV, mW, mX, mY, mZ, m0, m1, m2, m3, m4, m5, m6, m7, m8 int64
	var eR, m9, na, nb, nc, nd, ne, nf, ng, nh, ni, nj, nk, nl, eS, eT int64
	var nm, nn, no, np, nq, nr, ns, nt, nu, nv, nw, nx, ny, nz, nA, nB int64
	var nC, nD, nE, nF, nG, nH, nI, nJ, nK, nL, nM, nN, nO, nP, nQ, nR int64
	var nS, nT, nU, nV, nW, nX, nY, eU, nZ, bZ, eV, n0, n1, eW, n2, n3 int64
	var n4, n5, n6, n7, n8, n9, oa, ob, oc, od, b0, oe, of, og, oh, oi int64
	var b1, b2, oj, ok, ol, om, on, oo, op, oq, or, os, ot, ou, ov, ow int64
	var ox, oy, eX, eY, eZ, oz, e0, oA, oB, oC, oD, oE, oF, oG, oH, oI int64
	var oJ, b3, e1, oK, oL, e2, oM, oN, oO, oP, oQ, oR, oS, oT, oU, oV int64
	var oW, oX, oY, oZ, o0, o1, o2, o3, e3, e4, o4, o5, o6, o7, o8, o9 int64
	var pa, pb, pc, pd, e5, e6, b4, pe, pf, pg, ph, pi, pj, pk, pl, pm int64
	var pn, po, pp, pq, pr, ps, pt, pu, pv, pw, px, py, pz, pA, pB, pC int64
	var pD, pE, pF, pG, pH, pI, pJ, pK, pL, pM, pN, pO, e7, e8, pP, pQ int64
	var e9, W, fa, fb, pR, pS, pT, pU, pV, pW, fc, pX, pY, pZ, p0, p1 int64
	var p2, p3, p4, p5, p6, p7, p8, p9, qa, qb, qc, qd, qe, fd, qf, qg int64
	var qh, qi, qj, fe, ff, qk, ql, fg, qm, qn, qo, qp, qq, qr, qs, qt int64
	var qu, qv, qw, qx, qy, qz, qA, qB, qC, qD, qE, qF, qG, qH, qI, qJ int64
	var qK, qL, qM, fh, qN, qO, qP, qQ, qR, qS, qT, qU, qV, qW, qX, qY int64
	var qZ, q0, q1, q2, q3, fi, q4, q5, q6, q7, q8, q9, ra, rb, rc, rd int64
	var re, rf, rg, rh, ri, rj, rk, rl, rm, bg, fj, rn, ro, rp, rq, b5 int64
	var rr, rs, rt, ru, rv, rw, rx, fk, fl, fm, fn, ry, rz, rA, rB, rC int64
	var fo int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = fB, fD, fE, fK, fM, fP, ha, hc, hd, ht, hv, iF, iH, iI, iQ, iS
	R = 0
	fp = m.G0
	b = fp - 8192
	m.G0 = b
	b6 = 33030144
	X = b + 3960
	b7 = -1
	h = R
	i = R
	A = R
	ax = R
	ay = R
	az = R
	aX = float64(0)
	aY = R
ay:
	switch b7 + -1 {
	case 0:
		Z = A
		aa = ax
		ab = ay
		S = az
		au = aX
		cj = aY
		goto O
	case 1:
		n = h
		o = i
		s = A
		t = ax
		u = ay
		q = az
		r = aX
		da = aY
		goto P
	case 2:
		as = h
		at = i
		aU = A
		aV = ax
		aW = ay
		T = az
		aw = aX
		dN = aY
		goto Q
	default:
	}
	if uint32(b6) <= uint32(b+3968) {
		goto R
	}
	fq = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(fq-(b+3968)) < 131073 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1114]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[629]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[630]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1115]))) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[627]))) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1116]))) = az
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[628]))) = aX
	Fn935(m, b+3968)
	a = m.M
	fr = m.ExcPending
	if fr != 0 {
		goto a
	}
R:
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3960)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+3952)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+3944)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+3936)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+3928)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+3920)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+3912)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+3904)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+3896)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+3888)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+3880)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+3872)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+3864)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+3856)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+3848)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+3840)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+3832)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+3824)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+3816)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+3808)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+3800)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+3792)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+3784)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+3776)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+3760)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+3752)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+3744)) = j
	fs = *(*int32)(unsafe.Add(a, _consts[2]))
	p = fs + l1
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(p)+576)))
	bD = *(*float64)(unsafe.Add(a, uint32(p)+568))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[473]))) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[474]))) = base.I64_extend_i32_u(bh) & 255
	v = p + 576
	w = p + 568
	z = base.F64_convert_i32_u(l1)
	if 1 < uint32((bh+-1)&255) {
		goto az
	}
	dS = float64(0)
	if base.F64_gt(bD, dS)|base.F64_lt(bD, dS) == 1 {
		goto S
	}
	e = A
	f = v
	g = w
	c = p
	d = z
c:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[629]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1114]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[630]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1115]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[627]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1116]))) = c
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[628]))) = d
	k1 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = k1
	k2 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = k2
	Fn2643(m, b+3680, b+2616, 87784, 1145672)
	a = m.M
	fO = m.ExcPending
	if fO != 0 {
		goto a
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	*(*int64)(unsafe.Add(a, uint32(b)+3880)) = V
	av = *(*float64)(unsafe.Add(a, uint32(b)+3680))
	*(*float64)(unsafe.Add(a, uint32(b)+3872)) = av
	if V != 1 {
		goto aA
	}
	if base.F64_eq(av, float64(26)) != 0 {
		goto T
	}
	if base.F64_eq(av, float64(27)) != 0 {
		goto U
	}
	if base.F64_eq(av, float64(5)) != 0 {
		goto V
	}
	if base.F64_ne(av, float64(6)) != 0 {
		goto g
	}
W:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[629]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1114]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[630]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1115]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[627]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1116]))) = c
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[628]))) = d
	nG = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = nG
	nH = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = nH
	Fn2643(m, b+3264, b+1096, 87784, 1184408)
	a = m.M
	gS = m.ExcPending
	if gS != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3960)) = 2
	nI = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	j8 = *(*float64)(unsafe.Add(a, uint32(b)+3264))
	cR = base.B2i32(nI == 1) & base.F64_eq(j8, float64(6))
	*(*float64)(unsafe.Add(a, uint32(b)+3952)) = base.F64_convert_i32_u(cR)
	if cR != 1 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[629]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1114]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[630]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1115]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[627]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1116]))) = c
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[628]))) = d
	nJ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = nJ
	nK = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = nK
	Fn856(m, b+3248, l1, b+1080)
	a = m.M
	gT = m.ExcPending
	if gT != 0 {
		goto a
	}
aB:
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4080)))
	gU = 7
	*(*uint8)(unsafe.Add(a, uint32(c)+4080)) = uint8(gU)
	d2 = *(*float64)(unsafe.Add(a, uint32(c)+4072))
	*(*int64)(unsafe.Add(a, uint32(c)+4072)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[630]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1115]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[627]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1116]))) = c
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[628]))) = d
	*(*float64)(unsafe.Add(a, uint32(b)+3792)) = d2
	x = c + 4080
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[629]))) = x
	y = c + 4072
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1114]))) = y
	*(*int64)(unsafe.Add(a, uint32(b)+3800)) = base.I64_extend_i32_u(bo) & 255
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[391]))))
	j9 = *(*float64)(unsafe.Add(a, uint32(c)+4088))
	gV = 0
	cT = *(*int32)(unsafe.Add(a, _consts[220]))
	if cT == gV {
		goto X
	}
	if uint32(l1) < uint32(cT) {
		goto aC
	}
	gW = *(*int32)(unsafe.Add(a, _consts[221]))
	cU = int32(uint32(l1) >> 5)
	cV = gW + cU&134217472 + cU&224
	nL = *(*int64)(unsafe.Add(a, uint32(cV)))
	nM = *(*int64)(unsafe.Add(a, uint32(cV)+16))
	if nL&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(nM^-1) == 0 {
		goto X
	}
aC:
	gX = *(*int32)(unsafe.Add(a, _consts[222]))
	gY = 1
	*(*uint8)(unsafe.Add(a, uint32(gX+int32(uint32(l1)>>9)))) = uint8(gY)
X:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[629]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1114]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[630]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1115]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[627]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1116]))) = c
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[628]))) = d
	nN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = nN
	nO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = nO
	nP = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = nP
	nQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = nQ
	nR = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = nR
	nS = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = nS
	Fn795(m, b+3232, l1, b+1064, b+1048, b+1032)
	a = m.M
	gZ = m.ExcPending
	if gZ != 0 {
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(bo)
	*(*float64)(unsafe.Add(a, uint32(y))) = d2
	if uint32(bo&255) < 3 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1114]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[629]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[630]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1115]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[627]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1116]))) = c
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[628]))) = d
	g0 = 0
	cW = *(*int32)(unsafe.Add(a, _consts[220]))
	if cW == g0 {
		goto h
	}
	if uint32(l1) < uint32(cW) {
		goto aD
	}
	g1 = *(*int32)(unsafe.Add(a, _consts[221]))
	cX = int32(uint32(l1) >> 5)
	cY = g1 + cX&134217472 + cX&224
	nT = *(*int64)(unsafe.Add(a, uint32(cY)))
	nU = *(*int64)(unsafe.Add(a, uint32(cY)+16))
	if nT&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(nU^-1) == 0 {
		goto h
	}
aD:
	g2 = *(*int32)(unsafe.Add(a, _consts[222]))
	g3 = 1
	*(*uint8)(unsafe.Add(a, uint32(g2+int32(uint32(l1)>>9)))) = uint8(g3)
h:
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[391]))) = uint8(cS)
	*(*float64)(unsafe.Add(a, uint32(c)+4088)) = j9
	if uint32(cS&255) < 3 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1114]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[629]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[630]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1115]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[627]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1116]))) = c
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[628]))) = d
	g4 = 0
	cZ = *(*int32)(unsafe.Add(a, _consts[220]))
	if cZ == g4 {
		goto i
	}
	if uint32(l1) < uint32(cZ) {
		goto aE
	}
	g5 = *(*int32)(unsafe.Add(a, _consts[221]))
	c0 = int32(uint32(l1) >> 5)
	c1 = g5 + c0&134217472 + c0&224
	nV = *(*int64)(unsafe.Add(a, uint32(c1)))
	nW = *(*int64)(unsafe.Add(a, uint32(c1)+16))
	if nV&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(nW^-1) == 0 {
		goto i
	}
aE:
	g6 = *(*int32)(unsafe.Add(a, _consts[222]))
	g7 = 1
	*(*uint8)(unsafe.Add(a, uint32(g6+int32(uint32(l1)>>9)))) = uint8(g7)
i:
	g8 = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if g8 != 7 {
		goto aF
	}
	ka = *(*float64)(unsafe.Add(a, uint32(y)))
	if base.I32_trunc_sat_f64_u(ka) == 0 {
		goto b
	}
aF:
	*(*int64)(unsafe.Add(a, uint32(b)+3960)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3952)) = d
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[391]))))
	bH = *(*float64)(unsafe.Add(a, uint32(c)+4088))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[890]))) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[889]))) = base.I64_extend_i32_u(bp) & 255
	if 1 < uint32((bp+-1)&255) {
		goto aG
	}
	d3 = float64(0)
	if base.F64_gt(bH, d3)|base.F64_lt(bH, d3) == 1 {
		goto Y
	}
Z:
	iF = 0
	dF = *(*int32)(unsafe.Add(a, _consts[1117]))
	dG = dF + 1
	*(*int32)(unsafe.Add(a, _consts[1117])) = dG
	iG = *(*int32)(unsafe.Add(a, _consts[1118]))
	if dF < iG {
		dK = dG
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1114]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[629]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[630]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1115]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[627]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1116]))) = c
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[628]))) = d
	iH = 0
	dH = *(*int32)(unsafe.Add(a, _consts[1117]))
	bx = *(*int32)(unsafe.Add(a, _consts[1118]))
	if dH <= bx {
		dI = bx
		goto aH
	}
	by = bx
aI:
	if by != 0 {
		goto aJ
	}
	aT = 8
aK:
	if aT < dH {
		by = aT
		goto aI
	}
	*(*int32)(unsafe.Add(a, _consts[1118])) = aT
	dI = aT
aH:
	iI = 0
	iJ = *(*int32)(unsafe.Add(a, _consts[1119]))
	dJ = Fn931(m, iJ, dI*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[1119])) = dJ
	if dJ != 0 {
		goto aL
	}
	Fn1334(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aM:
	fo = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fo
	*(*int64)(unsafe.Add(a, uint32(l0))) = fo
	m.G0 = b + 8192
	return
b:
	goto aM
a:
	i3 = int32(m.ExcTag)
	rC = int64(m.ExcVals[0])
	m.ExcPending = 0
	if i3 == 0 {
		goto aN
	}
	m.ExcPending = 1
aO:
	return
j:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[629]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1114]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[630]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1115]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[627]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1116]))) = c
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[628]))) = d
	rl = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = rl
	rm = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = rm
	Fn2643(m, b+3408, b+152, 87856, 1151648)
	a = m.M
	iV = m.ExcPending
	if iV != 0 {
		goto a
	}
	bg = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+3944)) = bg
	fj = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+3936)) = fj
	*(*int64)(unsafe.Add(a, uint32(b)+3920)) = fj
	*(*int64)(unsafe.Add(a, uint32(b)+3928)) = bg
	if 1 < uint64(bg+-1) {
		goto aP
	}
	ei = *(*float64)(unsafe.Add(a, uint32(b)+3936))
	ej = float64(0)
	if base.F64_gt(ei, ej)|base.F64_lt(ei, ej) == 1 {
		goto ab
	}
k:
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+3928))
	*(*int64)(unsafe.Add(a, uint32(b)+3912)) = b5
	rr = *(*int64)(unsafe.Add(a, uint32(b)+3920))
	*(*int64)(unsafe.Add(a, uint32(b)+3904)) = rr
	if 1 < uint64(b5+-1) {
		goto aQ
	}
	el = *(*float64)(unsafe.Add(a, uint32(b)+3920))
	em = float64(0)
	if base.F64_gt(el, em)|base.F64_lt(el, em) == 1 {
		goto ac
	}
	goto b
Q:
	if dN != 0 {
		goto aR
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3944)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3936)) = aw
	fi = int64(*(*uint8)(unsafe.Add(a, uint32(at))))
	*(*int64)(unsafe.Add(a, uint32(b)+3928)) = fi
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[629]))) = at
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[630]))) = aU
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1115]))) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[627]))) = aW
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1116]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1114]))) = as
	kH = *(*float64)(unsafe.Add(a, uint32(as)))
	*(*float64)(unsafe.Add(a, uint32(b)+3920)) = kH
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[628]))) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = fi
	q4 = *(*int64)(unsafe.Add(a, uint32(b)+3920))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = q4
	Fn2643(m, b+3904, b+696, 91768, 1184984)
	a = m.M
	iM = m.ExcPending
	if iM != 0 {
		goto a
	}
	q5 = *(*int64)(unsafe.Add(a, uint32(b)+3912))
	*(*int64)(unsafe.Add(a, uint32(b)+3896)) = q5
	q6 = *(*int64)(unsafe.Add(a, uint32(b)+3904))
	*(*int64)(unsafe.Add(a, uint32(b)+3888)) = q6
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[629]))) = at
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1114]))) = as
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[630]))) = aU
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1115]))) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[627]))) = aW
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1116]))) = T
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[628]))) = aw
	q7 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = q7
	q8 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = q8
	Fn2643(m, b+3856, b+680, 87856, 1185056)
	a = m.M
	iN = m.ExcPending
	if iN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[629]))) = at
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1114]))) = as
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[630]))) = aU
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1115]))) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[627]))) = aW
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1116]))) = T
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[628]))) = aw
	q9 = *(*int64)(unsafe.Add(a, uint32(b)+3912))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = q9
	ra = *(*int64)(unsafe.Add(a, uint32(b)+3904))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = ra
	rb = *(*int64)(unsafe.Add(a, uint32(b)+3920))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = rb
	rc = *(*int64)(unsafe.Add(a, uint32(b)+3928))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = rc
	rd = *(*int64)(unsafe.Add(a, uint32(b)+3856))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = rd
	re = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = re
	Fn1713(m, b+3168, b+664, b+648, b+632)
	a = m.M
	iO = m.ExcPending
	if iO != 0 {
		goto a
	}
	iP = 2
	*(*uint8)(unsafe.Add(a, uint32(T)+912)) = uint8(iP)
	*(*int64)(unsafe.Add(a, uint32(T)+904)) = 4607182418800017408
	iQ = 0
	iR = *(*int32)(unsafe.Add(a, _consts[1117]))
	*(*int32)(unsafe.Add(a, _consts[1117])) = iR + -1
	goto b
l:
	*(*int64)(unsafe.Add(a, uint32(b)+3912)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3904)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[629]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1114]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[630]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1115]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[627]))) = g
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[628]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1116]))) = c
	qX = int64(*(*uint8)(unsafe.Add(a, uint32(c)+4080)))
	*(*int64)(unsafe.Add(a, uint32(b)+3896)) = qX
	kG = *(*float64)(unsafe.Add(a, uint32(c)+4072))
	*(*float64)(unsafe.Add(a, uint32(b)+3888)) = kG
	qY = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = qY
	qZ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = qZ
	Fn2643(m, b+3856, b+2328, 87856, 1190168)
	a = m.M
	iD = m.ExcPending
	if iD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1114]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[629]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[630]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1115]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[627]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1116]))) = c
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[628]))) = d
	q0 = *(*int64)(unsafe.Add(a, uint32(b)+3896))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = q0
	q1 = *(*int64)(unsafe.Add(a, uint32(b)+3888))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = q1
	q2 = *(*int64)(unsafe.Add(a, uint32(b)+3856))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = q2
	q3 = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = q3
	Fn899(m, b+3920, l1, b+2312, b+2296)
	a = m.M
	iE = m.ExcPending
	if iE != 0 {
		goto a
	}
	goto b
m:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[629]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1114]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[630]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1115]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[627]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1116]))) = c
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[628]))) = d
	qP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = qP
	qQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = qQ
	qR = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = qR
	qS = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = qS
	qT = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = qT
	qU = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = qU
	Fn795(m, b+2864, l1, b+1496, b+1480, b+1464)
	a = m.M
	iy = m.ExcPending
	if iy != 0 {
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+4016)) = uint8(aR)
	*(*float64)(unsafe.Add(a, uint32(c)+4008)) = ed
	if uint32(aR&255) < 3 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1114]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[629]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[630]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1115]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[627]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1116]))) = c
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[628]))) = d
	iz = 0
	dC = *(*int32)(unsafe.Add(a, _consts[220]))
	if dC == iz {
		goto ad
	}
	if uint32(l1) < uint32(dC) {
		goto aS
	}
	iA = *(*int32)(unsafe.Add(a, _consts[221]))
	dD = int32(uint32(l1) >> 5)
	dE = iA + dD&134217472 + dD&224
	qV = *(*int64)(unsafe.Add(a, uint32(dE)))
	qW = *(*int64)(unsafe.Add(a, uint32(dE)+16))
	if qV&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(qW^-1) == 0 {
		goto ad
	}
aS:
	iB = *(*int32)(unsafe.Add(a, _consts[222]))
	iC = 1
	*(*uint8)(unsafe.Add(a, uint32(iB+int32(uint32(l1)>>9)))) = uint8(iC)
ad:
	goto b
ae:
	fh = *(*int64)(unsafe.Add(a, uint32(b)+3944))
	*(*uint8)(unsafe.Add(a, uint32(c)+4016)) = uint8(fh)
	kF = *(*float64)(unsafe.Add(a, uint32(b)+3936))
	*(*float64)(unsafe.Add(a, uint32(c)+4008)) = kF
	if uint32(base.I32_wrap_i64(fh)) < 3 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1114]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[629]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[630]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1115]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[627]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1116]))) = c
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[628]))) = d
	iu = 0
	dz = *(*int32)(unsafe.Add(a, _consts[220]))
	if dz == iu {
		goto af
	}
	if uint32(l1) < uint32(dz) {
		goto aT
	}
	iv = *(*int32)(unsafe.Add(a, _consts[221]))
	dA = int32(uint32(l1) >> 5)
	dB = iv + dA&134217472 + dA&224
	qN = *(*int64)(unsafe.Add(a, uint32(dB)))
	qO = *(*int64)(unsafe.Add(a, uint32(dB)+16))
	if qN&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(qO^-1) == 0 {
		goto af
	}
aT:
	iw = *(*int32)(unsafe.Add(a, _consts[222]))
	ix = 1
	*(*uint8)(unsafe.Add(a, uint32(iw+int32(uint32(l1)>>9)))) = uint8(ix)
af:
	goto m
aU:
	kE = *(*float64)(unsafe.Add(a, uint32(c)+4008))
	*(*float64)(unsafe.Add(a, uint32(b)+3952)) = kE
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4016)))
	*(*int64)(unsafe.Add(a, uint32(b)+3960)) = base.I64_extend_i32_u(bw) & 255
	if 1 < uint32((bw+-1)&255) {
		goto aV
	}
	eg = *(*float64)(unsafe.Add(a, uint32(b)+3952))
	eh = float64(0)
	if base.F64_gt(eg, eh)|base.F64_lt(eg, eh) != 1 {
		goto n
	}
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[629]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1114]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[630]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1115]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[627]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1116]))) = c
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[628]))) = d
	qH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = qH
	qI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = qI
	qJ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = qJ
	qK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = qK
	qL = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = qL
	qM = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = qM
	Fn795(m, b+2800, l1, b+1256, b+1240, b+1224)
	a = m.M
	it = m.ExcPending
	if it != 0 {
		goto a
	}
	goto b
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[629]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1114]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[630]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1115]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[627]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1116]))) = c
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[628]))) = d
	qr = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = qr
	qs = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = qs
	qt = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = qt
	qu = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = qu
	Fn207(m, b+2848, l1, b+1416, b+1400)
	a = m.M
	ip = m.ExcPending
	if ip != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[629]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1114]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[630]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1115]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[627]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1116]))) = c
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[628]))) = d
	qv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = qv
	qw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = qw
	qx = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = qx
	qy = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = qy
	qz = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = qz
	qA = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = qA
	Fn795(m, b+2832, l1, b+1384, b+1368, b+1352)
	a = m.M
	iq = m.ExcPending
	if iq != 0 {
		goto a
	}
	goto b
aX:
	ed = *(*float64)(unsafe.Add(a, uint32(c)+4008))
	*(*float64)(unsafe.Add(a, uint32(b)+3792)) = ed
	*(*int64)(unsafe.Add(a, uint32(b)+3960)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3952)) = d
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4016)))
	fd = base.I64_extend_i32_u(aR) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+3800)) = fd
	qf = *(*int64)(unsafe.Add(a, uint32(b)+3792))
	*(*int64)(unsafe.Add(a, uint32(b)+3936)) = qf
	*(*int64)(unsafe.Add(a, uint32(b)+3944)) = fd
	if 1 < uint32((aR+-1)&255) {
		goto aY
	}
	ee = *(*float64)(unsafe.Add(a, uint32(b)+3792))
	ef = float64(0)
	if base.F64_gt(ee, ef)|base.F64_lt(ee, ef) != 1 {
		goto o
	}
	goto ae
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[629]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1114]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[630]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1115]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[627]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1116]))) = c
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[628]))) = d
	p9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = p9
	qa = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = qa
	qb = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = qb
	qc = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = qc
	qd = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = qd
	qe = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = qe
	Fn795(m, b+2896, l1, b+1640, b+1624, b+1608)
	a = m.M
	ij = m.ExcPending
	if ij != 0 {
		goto a
	}
	goto b
a0:
	kw = *(*float64)(unsafe.Add(a, uint32(c)+4008))
	*(*float64)(unsafe.Add(a, uint32(b)+3952)) = kw
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4016)))
	*(*int64)(unsafe.Add(a, uint32(b)+3960)) = base.I64_extend_i32_u(bu) & 255
	if 1 < uint32((bu+-1)&255) {
		goto a1
	}
	d9 = *(*float64)(unsafe.Add(a, uint32(b)+3952))
	ea = float64(0)
	if base.F64_gt(d9, ea)|base.F64_lt(d9, ea) != 1 {
		goto p
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[629]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1114]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[630]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1115]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[627]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1116]))) = c
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[628]))) = d
	p3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = p3
	p4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = p4
	p5 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = p5
	p6 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = p6
	p7 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = p7
	p8 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = p8
	Fn795(m, b+2912, l1, b+1720, b+1704, b+1688)
	a = m.M
	ii = m.ExcPending
	if ii != 0 {
		goto a
	}
	goto b
d:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[629]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1114]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[630]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1115]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[627]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1116]))) = c
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[628]))) = d
	pr = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = pr
	ps = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = ps
	pt = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = pt
	pu = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = pu
	Fn525(m, b+3008, l1, float64(2), b+2040, b+2024)
	a = m.M
	h2 = m.ExcPending
	if h2 != 0 {
		goto a
	}
	kv = *(*float64)(unsafe.Add(a, uint32(c)+4008))
	*(*float64)(unsafe.Add(a, uint32(b)+3952)) = kv
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4016)))
	*(*int64)(unsafe.Add(a, uint32(b)+3960)) = base.I64_extend_i32_u(bt) & 255
	if 1 < uint32((bt+-1)&255) {
		goto a2
	}
	d7 = *(*float64)(unsafe.Add(a, uint32(b)+3952))
	d8 = float64(0)
	if base.F64_gt(d7, d8)|base.F64_lt(d7, d8) != 1 {
		goto r
	}
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[629]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1114]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[630]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1115]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[627]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1116]))) = c
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[628]))) = d
	pB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = pB
	pC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = pC
	pD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = pD
	pE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = pE
	pF = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = pF
	pG = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = pG
	Fn795(m, b+2976, l1, b+1960, b+1944, b+1928)
	a = m.M
	h5 = m.ExcPending
	if h5 != 0 {
		goto a
	}
	goto b
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[629]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1114]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[630]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1115]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[627]))) = g
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[628]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1116]))) = c
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[391]))))
	ks = *(*float64)(unsafe.Add(a, uint32(c)+4088))
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4080)))
	kt = *(*float64)(unsafe.Add(a, uint32(c)+4072))
	pc = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = pc
	pd = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = pd
	Fn2643(m, b+3056, b+2248, 87856, 1190240)
	a = m.M
	hM = m.ExcPending
	if hM != 0 {
		goto a
	}
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+3960)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+3952)) = e6
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[629]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1114]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[630]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1115]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[627]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1116]))) = c
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[628]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = e5
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = e6
	Fn2643(m, b+3040, b+2232, 72688, 1190312)
	a = m.M
	hN = m.ExcPending
	if hN != 0 {
		goto a
	}
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+3944)) = b4
	pe = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+3936)) = pe
	ku = *(*float64)(unsafe.Add(a, uint32(b)+3936))
	*(*float64)(unsafe.Add(a, uint32(c)+4072)) = ku
	*(*uint8)(unsafe.Add(a, uint32(c)+4080)) = uint8(b4)
	if uint32(base.I32_wrap_i64(b4)) < 3 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1114]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[629]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[630]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1115]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[627]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1116]))) = c
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[628]))) = d
	hO = 0
	dl = *(*int32)(unsafe.Add(a, _consts[220]))
	if dl == hO {
		goto s
	}
	if uint32(l1) < uint32(dl) {
		goto a4
	}
	hP = *(*int32)(unsafe.Add(a, _consts[221]))
	dm = int32(uint32(l1) >> 5)
	dn = hP + dm&134217472 + dm&224
	pf = *(*int64)(unsafe.Add(a, uint32(dn)))
	pg = *(*int64)(unsafe.Add(a, uint32(dn)+16))
	if pf&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(pg^-1) == 0 {
		goto s
	}
a4:
	hQ = *(*int32)(unsafe.Add(a, _consts[222]))
	hR = 1
	*(*uint8)(unsafe.Add(a, uint32(hQ+int32(uint32(l1)>>9)))) = uint8(hR)
s:
	hS = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[391]))) = uint8(hS)
	*(*int64)(unsafe.Add(a, uint32(c)+4088)) = 4607182418800017408
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[629]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1114]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[630]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1115]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[627]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1116]))) = c
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[628]))) = d
	ph = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = ph
	pi = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = pi
	pj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = pj
	pk = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = pk
	pl = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = pl
	pm = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = pm
	Fn795(m, b+3024, l1, b+2216, b+2200, b+2184)
	a = m.M
	hT = m.ExcPending
	if hT != 0 {
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+4080)) = uint8(dk)
	*(*float64)(unsafe.Add(a, uint32(c)+4072)) = kt
	if uint32(dk&255) < 3 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1114]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[629]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[630]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1115]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[627]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1116]))) = c
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[628]))) = d
	hU = 0
	do = *(*int32)(unsafe.Add(a, _consts[220]))
	if do == hU {
		goto t
	}
	if uint32(l1) < uint32(do) {
		goto a5
	}
	hV = *(*int32)(unsafe.Add(a, _consts[221]))
	dp = int32(uint32(l1) >> 5)
	dq = hV + dp&134217472 + dp&224
	pn = *(*int64)(unsafe.Add(a, uint32(dq)))
	po = *(*int64)(unsafe.Add(a, uint32(dq)+16))
	if pn&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(po^-1) == 0 {
		goto t
	}
a5:
	hW = *(*int32)(unsafe.Add(a, _consts[222]))
	hX = 1
	*(*uint8)(unsafe.Add(a, uint32(hW+int32(uint32(l1)>>9)))) = uint8(hX)
t:
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[391]))) = uint8(dj)
	*(*float64)(unsafe.Add(a, uint32(c)+4088)) = ks
	if uint32(dj&255) < 3 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1114]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[629]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[630]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1115]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[627]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1116]))) = c
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[628]))) = d
	hY = 0
	dr = *(*int32)(unsafe.Add(a, _consts[220]))
	if dr == hY {
		goto ai
	}
	if uint32(l1) < uint32(dr) {
		goto a6
	}
	hZ = *(*int32)(unsafe.Add(a, _consts[221]))
	ds = int32(uint32(l1) >> 5)
	dt = hZ + ds&134217472 + ds&224
	pp = *(*int64)(unsafe.Add(a, uint32(dt)))
	pq = *(*int64)(unsafe.Add(a, uint32(dt)+16))
	if pp&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(pq^-1) == 0 {
		goto ai
	}
a6:
	h0 = *(*int32)(unsafe.Add(a, _consts[222]))
	h1 = 1
	*(*uint8)(unsafe.Add(a, uint32(h0+int32(uint32(l1)>>9)))) = uint8(h1)
ai:
	goto b
a7:
	eX = 7
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = eX
	eY = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = eY
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[629]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1114]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[630]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1115]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[627]))) = g
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[628]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1116]))) = c
	eZ = int64(*(*uint8)(unsafe.Add(a, uint32(c)+4080)))
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = eZ
	kh = *(*float64)(unsafe.Add(a, uint32(c)+4072))
	*(*float64)(unsafe.Add(a, uint32(b)+3120)) = kh
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = eX
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = eY
	oz = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = oz
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = eZ
	aO = b + 2568
	ao = b + 2552
	hy = m.G0
	O = hy - 32
	m.G0 = O
	e0 = *(*int64)(unsafe.Add(a, uint32(aO)+8))
	if e0 != 1 {
		goto a8
	}
	oA = *(*int64)(unsafe.Add(a, uint32(ao)+8))
	ki = *(*float64)(unsafe.Add(a, uint32(aO)))
	kj = *(*float64)(unsafe.Add(a, uint32(ao)))
	aP = base.B2i32(oA == 1) & base.F64_eq(ki, kj)
u:
	m.G0 = O + 32
	*(*int64)(unsafe.Add(a, uint32(b)+3960)) = 2
	if aP != 0 {
		goto a9
	}
	d5 = float64(1)
ba:
	*(*float64)(unsafe.Add(a, uint32(b)+3952)) = d5
	if aP != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3944)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3936)) = d
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[391]))))
	bI = *(*float64)(unsafe.Add(a, uint32(c)+4088))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[631]))) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[632]))) = base.I64_extend_i32_u(bs) & 255
	if 1 < uint32((bs+-1)&255) {
		goto bb
	}
	d6 = float64(0)
	if base.F64_gt(bI, d6)|base.F64_lt(bI, d6) == 1 {
		goto aj
	}
	goto l
P:
	if da != 0 {
		goto bc
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3944)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3936)) = r
	eU = int64(*(*uint8)(unsafe.Add(a, uint32(o))))
	*(*int64)(unsafe.Add(a, uint32(b)+3928)) = eU
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[629]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[630]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1115]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[627]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1116]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1114]))) = n
	kb = *(*float64)(unsafe.Add(a, uint32(n)))
	*(*float64)(unsafe.Add(a, uint32(b)+3920)) = kb
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[628]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = eU
	nZ = *(*int64)(unsafe.Add(a, uint32(b)+3920))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = nZ
	Fn2643(m, b+3904, b+952, 72672, 1184480)
	a = m.M
	hh = m.ExcPending
	if hh != 0 {
		goto a
	}
	bZ = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = bZ
	eV = 4621256167635550208
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = eV
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[629]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1114]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[630]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1115]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[627]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1116]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[628]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = eV
	n0 = *(*int64)(unsafe.Add(a, uint32(b)+3904))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = n0
	n1 = *(*int64)(unsafe.Add(a, uint32(b)+3912))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = n1
	aN = b + 936
	an = b + 920
	hi = m.G0
	N = hi - 32
	m.G0 = N
	eW = *(*int64)(unsafe.Add(a, uint32(aN)+8))
	if eW != bZ {
		goto bd
	}
	n2 = *(*int64)(unsafe.Add(a, uint32(an)+8))
	kc = *(*float64)(unsafe.Add(a, uint32(aN)))
	kd = *(*float64)(unsafe.Add(a, uint32(an)))
	bb = base.B2i32(n2 == 1) & base.F64_eq(kc, kd)
v:
	m.G0 = N + 32
	*(*int64)(unsafe.Add(a, uint32(b)+3864)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3856)) = r
	n7 = int64(*(*uint8)(unsafe.Add(a, uint32(o))))
	*(*int64)(unsafe.Add(a, uint32(b)+3848)) = n7
	kg = *(*float64)(unsafe.Add(a, uint32(n)))
	*(*float64)(unsafe.Add(a, uint32(b)+3840)) = kg
	if bb == 0 {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1114]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[629]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[630]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1115]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[627]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1116]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[628]))) = r
	dd = b + 3824
	n8 = *(*int64)(unsafe.Add(a, uint32(b)+3848))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = n8
	n9 = *(*int64)(unsafe.Add(a, uint32(b)+3840))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = n9
	Fn2643(m, dd, b+904, 88272, 1184552)
	a = m.M
	hk = m.ExcPending
	if hk != 0 {
		goto a
	}
	bc = dd
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[629]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1114]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[630]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1115]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[627]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1116]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[628]))) = r
	b1 = *(*int64)(unsafe.Add(a, uint32(bc)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3896)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(bc)))
	*(*int64)(unsafe.Add(a, uint32(b)+3888)) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+3856)) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+3864)) = b1
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = b1
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = b2
	Fn2643(m, b+3840, b+824, 91768, 1184840)
	a = m.M
	hp = m.ExcPending
	if hp != 0 {
		goto a
	}
	oj = *(*int64)(unsafe.Add(a, uint32(b)+3848))
	*(*int64)(unsafe.Add(a, uint32(b)+3832)) = oj
	ok = *(*int64)(unsafe.Add(a, uint32(b)+3840))
	*(*int64)(unsafe.Add(a, uint32(b)+3824)) = ok
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[629]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1114]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[630]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1115]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[627]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1116]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[628]))) = r
	ol = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = ol
	om = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = om
	Fn2643(m, b+3808, b+808, 87856, 1184912)
	a = m.M
	hq = m.ExcPending
	if hq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[629]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1114]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[630]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1115]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[627]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1116]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[628]))) = r
	on = *(*int64)(unsafe.Add(a, uint32(b)+3848))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = on
	oo = *(*int64)(unsafe.Add(a, uint32(b)+3840))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = oo
	op = *(*int64)(unsafe.Add(a, uint32(b)+3888))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = op
	oq = *(*int64)(unsafe.Add(a, uint32(b)+3896))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = oq
	or = *(*int64)(unsafe.Add(a, uint32(b)+3808))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = or
	os = *(*int64)(unsafe.Add(a, uint32(b)+3816))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = os
	Fn1713(m, b+3200, b+792, b+776, b+760)
	a = m.M
	hr = m.ExcPending
	if hr != 0 {
		goto a
	}
	hs = 2
	*(*uint8)(unsafe.Add(a, uint32(q)+912)) = uint8(hs)
	*(*int64)(unsafe.Add(a, uint32(q)+904)) = 4607182418800017408
	ht = 0
	hu = *(*int32)(unsafe.Add(a, _consts[1117]))
	*(*int32)(unsafe.Add(a, _consts[1117])) = hu + -1
	goto b
O:
	if cj != 0 {
		goto bf
	}
	kT = int64(*(*uint8)(unsafe.Add(a, uint32(aa))))
	*(*int64)(unsafe.Add(a, uint32(Z))) = kT
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[627]))) = ab
	jf = *(*float64)(unsafe.Add(a, uint32(ab)))
	*(*float64)(unsafe.Add(a, uint32(b)+3952)) = jf
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[629]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1114]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[630]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1115]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1116]))) = S
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[628]))) = au
	kU = *(*int64)(unsafe.Add(a, uint32(b)+3960))
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = kU
	kV = *(*int64)(unsafe.Add(a, uint32(b)+3952))
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = kV
	Fn2643(m, b+3712, b+2696, 90840, 1145600)
	a = m.M
	fI = m.ExcPending
	if fI != 0 {
		goto a
	}
	bL = *(*int64)(unsafe.Add(a, uint32(b)+3720))
	*(*int64)(unsafe.Add(a, uint32(b)+3944)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+3712))
	*(*int64)(unsafe.Add(a, uint32(b)+3936)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+3920)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+3928)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+3912)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3904)) = au
	er = int64(*(*uint8)(unsafe.Add(a, uint32(S)+592)))
	*(*int64)(unsafe.Add(a, uint32(b)+3896)) = er
	jg = *(*float64)(unsafe.Add(a, uint32(S)+584))
	*(*float64)(unsafe.Add(a, uint32(b)+3888)) = jg
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[629]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1114]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[630]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1115]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[627]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1116]))) = S
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[628]))) = au
	kW = *(*int64)(unsafe.Add(a, uint32(b)+3952))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = kW
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = bM
	kX = *(*int64)(unsafe.Add(a, uint32(b)+3960))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = kX
	kY = *(*int64)(unsafe.Add(a, uint32(b)+3888))
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = kY
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = er
	kZ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = kZ
	k0 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = k0
	Fn1720(m, b+3696, b+2680, b+2664, b+2648, b+2632)
	a = m.M
	fJ = m.ExcPending
	if fJ != 0 {
		goto a
	}
	fK = 0
	fL = *(*int32)(unsafe.Add(a, _consts[1117]))
	*(*int32)(unsafe.Add(a, _consts[1117])) = fL + -1
	e = Z
	f = aa
	g = ab
	c = S
	d = au
	goto c
S:
	en = int64(*(*uint8)(unsafe.Add(a, uint32(v))))
	*(*int64)(unsafe.Add(a, uint32(b)+3960)) = en
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[629]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1114]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[630]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1115]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1116]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[627]))) = w
	jc = *(*float64)(unsafe.Add(a, uint32(w)))
	*(*float64)(unsafe.Add(a, uint32(b)+3952)) = jc
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[628]))) = z
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = en
	kL = *(*int64)(unsafe.Add(a, uint32(b)+3952))
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = kL
	Fn2643(m, b+3936, b+2744, 90840, 1145528)
	a = m.M
	fu = m.ExcPending
	if fu != 0 {
		goto a
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+3944))
	if b8 != 33 {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1114]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[629]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[630]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1115]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[627]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1116]))) = p
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[628]))) = z
	kM = *(*int64)(unsafe.Add(a, uint32(b)+3944))
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = kM
	kN = *(*int64)(unsafe.Add(a, uint32(b)+3936))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = kN
	Y = b + 3728
	fv = 0
	fw = m.G0
	k = fw - 48
	m.G0 = k
	b9 = *(*int32)(unsafe.Add(a, _consts[2]))
	jd = *(*float64)(unsafe.Add(a, uint32(b+2728)))
	bi = b9 + base.I32_trunc_sat_f64_u(jd)
	fx = *(*int32)(unsafe.Add(a, uint32(bi)))
	if fx == fv {
		goto bh
	}
	fy = *(*int32)(unsafe.Add(a, uint32(bi)+8))
	if fy != 0 {
		goto bi
	}
bh:
	eo = 0
	*(*int64)(unsafe.Add(a, uint32(k)+40)) = eo
	*(*int64)(unsafe.Add(a, uint32(k)+32)) = eo
e:
	eq = *(*int64)(unsafe.Add(a, uint32(k)+40))
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = eq
	kO = *(*int64)(unsafe.Add(a, uint32(k)+32))
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = kO
	ca = base.I32_wrap_i64(eq)
	if ca == 33 {
		goto bj
	}
	if ca != 6 {
		goto bk
	}
	*(*int64)(unsafe.Add(a, uint32(Y)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(Y))) = 4665034322607079424
al:
	m.G0 = k + 48
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1114]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[629]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[630]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1115]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[627]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1116]))) = p
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[628]))) = z
	kR = *(*int64)(unsafe.Add(a, uint32(b)+3736))
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = kR
	kS = *(*int64)(unsafe.Add(a, uint32(b)+3728))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = kS
	fA = Fn2624(m, b+2712, 7560, 8)
	a = m.M
	bE = base.F64_convert_i32_s(fA)
bl:
	*(*int64)(unsafe.Add(a, uint32(b)+3928)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+3920)) = bE
	if base.F64_ne(bE, float64(0)) != 0 {
		goto bm
	}
	e = X
	f = v
	g = w
	c = p
	d = z
	goto c
az:
	if bh&255 == 0 {
		e = A
		f = v
		g = w
		c = p
		d = z
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1114]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[629]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[630]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1115]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[627]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1116]))) = p
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[628]))) = z
	kJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[474])))
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = kJ
	kK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[473])))
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = kK
	ft = Fn2518(m, b+2760)
	a = m.M
	if ft == 0 {
		e = A
		f = v
		g = w
		c = p
		d = z
		goto c
	}
	goto S
bg:
	if b8 == 6 {
		goto bn
	}
	dT = float64(0)
bo:
	bE = dT
	goto bl
bi:
	fz = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	U = *(*int64)(unsafe.Add(a, uint32(b9+fz)))
	if U == 0 {
		ep = 0
		*(*int64)(unsafe.Add(a, uint32(k)+40)) = ep
		*(*int64)(unsafe.Add(a, uint32(k)+32)) = ep
		goto e
	}
	if !(18444492273895866367 < uint64(U)) {
		*(*int64)(unsafe.Add(a, uint32(k)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(k)+32)) = U
		goto e
	}
	if U&4398046511104 != 0 {
		Fn2513(m, k+32, U)
		a = m.M
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(k)+40)) = int64(uint64(U)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(k)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(U))
	goto e
bk:
	*(*int64)(unsafe.Add(a, uint32(Y)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(Y))) = 4665051914793123840
	goto al
bj:
	kP = *(*int64)(unsafe.Add(a, uint32(k)+16))
	*(*int64)(unsafe.Add(a, uint32(k))) = kP
	kQ = *(*int64)(unsafe.Add(a, uint32(k)+24))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = kQ
	Fn1314(m, k+32, k)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(Y)+8)) = 195
	je = *(*float64)(unsafe.Add(a, uint32(k)+32))
	*(*float64)(unsafe.Add(a, uint32(Y))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(je))
	goto al
bn:
	dT = float64(1)
	goto bo
bm:
	fB = 0
	cb = *(*int32)(unsafe.Add(a, _consts[1117]))
	cc = cb + 1
	*(*int32)(unsafe.Add(a, _consts[1117])) = cc
	fC = *(*int32)(unsafe.Add(a, _consts[1118]))
	if cb < fC {
		cg = cc
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1114]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[629]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[630]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1115]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[627]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1116]))) = p
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[628]))) = z
	fD = 0
	cd = *(*int32)(unsafe.Add(a, _consts[1117]))
	bj = *(*int32)(unsafe.Add(a, _consts[1118]))
	if cd <= bj {
		ce = bj
		goto bp
	}
	bk = bj
bq:
	if bk != 0 {
		goto br
	}
	aA = 8
bs:
	if aA < cd {
		bk = aA
		goto bq
	}
	*(*int32)(unsafe.Add(a, _consts[1118])) = aA
	ce = aA
bp:
	fE = 0
	fF = *(*int32)(unsafe.Add(a, _consts[1119]))
	cf = Fn931(m, fF, ce*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[1119])) = cf
	if cf != 0 {
		goto bt
	}
	Fn1334(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
am:
	fH = *(*int32)(unsafe.Add(a, _consts[1119]))
	ch = fH + cg*164 + -164
	ci = b + 2780
	if ci == 0 {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(ch)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(ch))) = ci
	Z = X
	aa = v
	ab = w
	S = p
	au = z
	cj = 0
	goto O
bt:
	fG = *(*int32)(unsafe.Add(a, _consts[1117]))
	cg = fG
	goto am
br:
	aA = bk << 1
	goto bs
bu:
	base.Wasm_trap_unreachable()
	for {
	}
bf:
	fM = 0
	fN = *(*int32)(unsafe.Add(a, _consts[1117]))
	*(*int32)(unsafe.Add(a, _consts[1117])) = fN + -1
	e = Z
	f = aa
	g = ab
	c = S
	d = au
	goto c
V:
	j7 = *(*float64)(unsafe.Add(a, uint32(c)+4008))
	*(*float64)(unsafe.Add(a, uint32(b)+3952)) = j7
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4016)))
	*(*int64)(unsafe.Add(a, uint32(b)+3960)) = base.I64_extend_i32_u(bn) & 255
	if 1 < uint32((bn+-1)&255) {
		goto bv
	}
	d0 = *(*float64)(unsafe.Add(a, uint32(b)+3952))
	d1 = float64(0)
	if base.F64_gt(d0, d1)|base.F64_lt(d0, d1) != 1 {
		goto w
	}
an:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[629]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1114]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[630]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1115]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[627]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1116]))) = c
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[628]))) = d
	nE = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = nE
	nF = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = nF
	Fn856(m, b+3280, l1, b+1112)
	a = m.M
	gR = m.ExcPending
	if gR != 0 {
		goto a
	}
	goto W
U:
	j1 = *(*float64)(unsafe.Add(a, uint32(c)+4008))
	*(*float64)(unsafe.Add(a, uint32(b)+3952)) = j1
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4016)))
	*(*int64)(unsafe.Add(a, uint32(b)+3960)) = base.I64_extend_i32_u(bm) & 255
	if 1 < uint32((bm+-1)&255) {
		goto bw
	}
	dX = *(*float64)(unsafe.Add(a, uint32(b)+3952))
	dY = float64(0)
	if base.F64_gt(dX, dY)|base.F64_lt(dX, dY) != 1 {
		goto x
	}
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[629]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1114]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[630]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1115]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[627]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1116]))) = c
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[628]))) = d
	m0 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = m0
	m1 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = m1
	Fn856(m, b+3376, l1, b+568)
	a = m.M
	gr = m.ExcPending
	if gr != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[629]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1114]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[630]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1115]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[627]))) = g
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[628]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1116]))) = c
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[391]))))
	j2 = *(*float64)(unsafe.Add(a, uint32(c)+4088))
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4080)))
	j3 = *(*float64)(unsafe.Add(a, uint32(c)+4072))
	m2 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = m2
	m3 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = m3
	Fn2643(m, b+3360, b+552, 68448, 1154096)
	a = m.M
	gs = m.ExcPending
	if gs != 0 {
		goto a
	}
	j4 = *(*float64)(unsafe.Add(a, uint32(b)+3360))
	m4 = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[464]))) = m4
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[463]))) = j4
	if uint32(b6) <= uint32(b+6080) {
		goto ap
	}
	gt = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(gt-(b+6080)) < 131073 {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1114]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[629]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[630]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1115]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[627]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1116]))) = c
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[628]))) = d
	Fn935(m, b+6080)
	a = m.M
	gu = m.ExcPending
	if gu != 0 {
		goto a
	}
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1114]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[629]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[630]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1115]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[627]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1116]))) = c
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[628]))) = d
	m5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[464])))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = m5
	m6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[463])))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = m6
	gv = Fn2624(m, b+536, 88264, 4)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+3960)) = 2
	bG = base.F64_convert_i32_s(gv)
	*(*float64)(unsafe.Add(a, uint32(b)+3952)) = bG
	dZ = float64(0)
	if base.F64_gt(bG, dZ)|base.F64_lt(bG, dZ) != 1 {
		goto bx
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3944)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3936)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[629]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1114]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[630]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1115]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[627]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1116]))) = c
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[628]))) = d
	m7 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = m7
	m8 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = m8
	Fn2643(m, b+3920, b+520, 87856, 1154168)
	a = m.M
	gw = m.ExcPending
	if gw != 0 {
		goto a
	}
	j5 = *(*float64)(unsafe.Add(a, uint32(b)+3920))
	*(*float64)(unsafe.Add(a, uint32(c)+4072)) = j5
	eR = *(*int64)(unsafe.Add(a, uint32(b)+3928))
	*(*uint8)(unsafe.Add(a, uint32(c)+4080)) = uint8(eR)
	if uint32(base.I32_wrap_i64(eR)) < 3 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1114]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[629]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[630]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1115]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[627]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1116]))) = c
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[628]))) = d
	gx = 0
	cI = *(*int32)(unsafe.Add(a, _consts[220]))
	if cI == gx {
		goto y
	}
	if uint32(l1) < uint32(cI) {
		goto by
	}
	gy = *(*int32)(unsafe.Add(a, _consts[221]))
	cJ = int32(uint32(l1) >> 5)
	cK = gy + cJ&134217472 + cJ&224
	m9 = *(*int64)(unsafe.Add(a, uint32(cK)))
	na = *(*int64)(unsafe.Add(a, uint32(cK)+16))
	if m9&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(na^-1) == 0 {
		goto y
	}
by:
	gz = *(*int32)(unsafe.Add(a, _consts[222]))
	gA = 1
	*(*uint8)(unsafe.Add(a, uint32(gz+int32(uint32(l1)>>9)))) = uint8(gA)
y:
	gB = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[391]))) = uint8(gB)
	*(*int64)(unsafe.Add(a, uint32(c)+4088)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3912)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3904)) = d
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[629]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1114]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[630]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1115]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[627]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1116]))) = c
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[628]))) = d
	nb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = nb
	nc = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = nc
	nd = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = nd
	ne = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = ne
	nf = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = nf
	ng = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = ng
	Fn795(m, b+3344, l1, b+504, b+488, b+472)
	a = m.M
	gC = m.ExcPending
	if gC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[629]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1114]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[630]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1115]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[627]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1116]))) = c
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[628]))) = d
	nh = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = nh
	ni = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ni
	Fn2643(m, b+3328, b+456, 87856, 1184192)
	a = m.M
	gD = m.ExcPending
	if gD != 0 {
		goto a
	}
	nj = *(*int64)(unsafe.Add(a, uint32(b)+3336))
	*(*int64)(unsafe.Add(a, uint32(b)+3960)) = nj
	j6 = *(*float64)(unsafe.Add(a, uint32(b)+3328))
	*(*float64)(unsafe.Add(a, uint32(b)+3952)) = j6
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[629]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1114]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[630]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1115]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[627]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1116]))) = c
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[628]))) = d
	nk = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = nk
	nl = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = nl
	Fn2643(m, b+3312, b+440, 68448, 1184264)
	a = m.M
	gE = m.ExcPending
	if gE != 0 {
		goto a
	}
	eS = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	*(*int64)(unsafe.Add(a, uint32(b)+3944)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(b)+3312))
	*(*int64)(unsafe.Add(a, uint32(b)+3936)) = eT
	*(*int64)(unsafe.Add(a, uint32(b)+3920)) = eT
	*(*int64)(unsafe.Add(a, uint32(b)+3928)) = eS
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[629]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1114]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[630]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1115]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[627]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1116]))) = c
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[628]))) = d
	nm = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = nm
	nn = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = nn
	Fn2643(m, b+3904, b+424, 87976, 1184336)
	a = m.M
	gF = m.ExcPending
	if gF != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[629]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1114]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[630]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1115]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[627]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1116]))) = c
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[628]))) = d
	no = *(*int64)(unsafe.Add(a, uint32(b)+3960))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = no
	np = *(*int64)(unsafe.Add(a, uint32(b)+3952))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = np
	nq = *(*int64)(unsafe.Add(a, uint32(b)+3936))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = nq
	nr = *(*int64)(unsafe.Add(a, uint32(b)+3944))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = nr
	ns = *(*int64)(unsafe.Add(a, uint32(b)+3904))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ns
	nt = *(*int64)(unsafe.Add(a, uint32(b)+3912))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = nt
	Fn901(m, b+3296, l1, b+408, b+392, b+376)
	a = m.M
	gG = m.ExcPending
	if gG != 0 {
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+4080)) = uint8(cH)
	*(*float64)(unsafe.Add(a, uint32(c)+4072)) = j3
	if uint32(cH&255) < 3 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1114]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[629]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[630]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1115]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[627]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1116]))) = c
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[628]))) = d
	gH = 0
	cL = *(*int32)(unsafe.Add(a, _consts[220]))
	if cL == gH {
		goto z
	}
	if uint32(l1) < uint32(cL) {
		goto bz
	}
	gI = *(*int32)(unsafe.Add(a, _consts[221]))
	cM = int32(uint32(l1) >> 5)
	cN = gI + cM&134217472 + cM&224
	nu = *(*int64)(unsafe.Add(a, uint32(cN)))
	nv = *(*int64)(unsafe.Add(a, uint32(cN)+16))
	if nu&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(nv^-1) == 0 {
		goto z
	}
bz:
	gJ = *(*int32)(unsafe.Add(a, _consts[222]))
	gK = 1
	*(*uint8)(unsafe.Add(a, uint32(gJ+int32(uint32(l1)>>9)))) = uint8(gK)
z:
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[391]))) = uint8(cG)
	*(*float64)(unsafe.Add(a, uint32(c)+4088)) = j2
	if uint32(cG&255) < 3 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1114]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[629]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[630]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1115]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[627]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1116]))) = c
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[628]))) = d
	gL = 0
	cO = *(*int32)(unsafe.Add(a, _consts[220]))
	if cO == gL {
		goto aq
	}
	if uint32(l1) < uint32(cO) {
		goto bA
	}
	gM = *(*int32)(unsafe.Add(a, _consts[221]))
	cP = int32(uint32(l1) >> 5)
	cQ = gM + cP&134217472 + cP&224
	nw = *(*int64)(unsafe.Add(a, uint32(cQ)))
	nx = *(*int64)(unsafe.Add(a, uint32(cQ)+16))
	if nw&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(nx^-1) == 0 {
		goto aq
	}
bA:
	gN = *(*int32)(unsafe.Add(a, _consts[222]))
	gO = 1
	*(*uint8)(unsafe.Add(a, uint32(gN+int32(uint32(l1)>>9)))) = uint8(gO)
aq:
	goto b
T:
	jZ = *(*float64)(unsafe.Add(a, uint32(c)+4008))
	*(*float64)(unsafe.Add(a, uint32(b)+3952)) = jZ
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4016)))
	*(*int64)(unsafe.Add(a, uint32(b)+3960)) = base.I64_extend_i32_u(bl) & 255
	if 1 < uint32((bl+-1)&255) {
		goto bB
	}
	dU = *(*float64)(unsafe.Add(a, uint32(b)+3952))
	dV = float64(0)
	if base.F64_gt(dU, dV)|base.F64_lt(dU, dV) != 1 {
		goto A
	}
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[629]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1114]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[630]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1115]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[627]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1116]))) = c
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[628]))) = d
	mz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = mz
	mA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = mA
	mB = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = mB
	mC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = mC
	mD = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = mD
	mE = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = mE
	Fn795(m, b+3472, l1, b+312, b+296, b+280)
	a = m.M
	gf = m.ExcPending
	if gf != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[629]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1114]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[630]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1115]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[627]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1116]))) = c
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[628]))) = d
	mF = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = mF
	mG = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = mG
	Fn2643(m, b+3456, b+264, 87936, 1151360)
	a = m.M
	gg = m.ExcPending
	if gg != 0 {
		goto a
	}
	bF = *(*float64)(unsafe.Add(a, uint32(b)+3456))
	bY = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[472]))) = bY
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[471]))) = bF
	if 1 < uint64(bY+-1) {
		goto bC
	}
	dW = float64(0)
	if base.F64_gt(bF, dW)|base.F64_lt(bF, dW) == 1 {
		goto as
	}
	goto j
g:
	bN = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = bN
	es = 4625759767262920704
	*(*int64)(unsafe.Add(a, uint32(b)+3664)) = es
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[629]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1114]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[630]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1115]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[627]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1116]))) = c
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[628]))) = d
	k3 = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = k3
	k4 = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = k4
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = es
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = bN
	aB = b + 2600
	ac = b + 2584
	fQ = m.G0
	B = fQ - 32
	m.G0 = B
	et = *(*int64)(unsafe.Add(a, uint32(aB)+8))
	if et != bN {
		goto bD
	}
	k5 = *(*int64)(unsafe.Add(a, uint32(ac)+8))
	jh = *(*float64)(unsafe.Add(a, uint32(aB)))
	ji = *(*float64)(unsafe.Add(a, uint32(ac)))
	a0 = base.B2i32(k5 == 1) & base.F64_eq(jh, ji)
B:
	m.G0 = B + 32
	if a0 != 0 {
		goto a7
	}
	bO = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = bO
	eu = 4616189618054758400
	*(*int64)(unsafe.Add(a, uint32(b)+3648)) = eu
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[629]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1114]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[630]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1115]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[627]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1116]))) = c
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[628]))) = d
	la = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = la
	lb = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = lb
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = eu
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = bO
	aC = b + 2280
	ad = b + 2264
	fS = m.G0
	C = fS - 32
	m.G0 = C
	ev = *(*int64)(unsafe.Add(a, uint32(aC)+8))
	if ev != bO {
		goto bE
	}
	lc = *(*int64)(unsafe.Add(a, uint32(ad)+8))
	jl = *(*float64)(unsafe.Add(a, uint32(aC)))
	jm = *(*float64)(unsafe.Add(a, uint32(ad)))
	a1 = base.B2i32(lc == 1) & base.F64_eq(jl, jm)
C:
	m.G0 = C + 32
	if a1 != 0 {
		goto a3
	}
	bP = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = bP
	ew = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = ew
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[629]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1114]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[630]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1115]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[627]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1116]))) = c
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[628]))) = d
	lh = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = lh
	li = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = li
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = ew
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = bP
	aD = b + 2168
	ae = b + 2152
	fU = m.G0
	D = fU - 32
	m.G0 = D
	ex = *(*int64)(unsafe.Add(a, uint32(aD)+8))
	if ex != bP {
		goto bF
	}
	lj = *(*int64)(unsafe.Add(a, uint32(ae)+8))
	jp = *(*float64)(unsafe.Add(a, uint32(aD)))
	jq = *(*float64)(unsafe.Add(a, uint32(ae)))
	a2 = base.B2i32(lj == 1) & base.F64_eq(jp, jq)
D:
	m.G0 = D + 32
	if a2 != 0 {
		goto d
	}
	bQ = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = bQ
	ey = 4622382067542392832
	*(*int64)(unsafe.Add(a, uint32(b)+3616)) = ey
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[629]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1114]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[630]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1115]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[627]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1116]))) = c
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[628]))) = d
	lo = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = lo
	lp = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = lp
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = ey
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = bQ
	aE = b + 2136
	af = b + 2120
	fW = m.G0
	E = fW - 32
	m.G0 = E
	ez = *(*int64)(unsafe.Add(a, uint32(aE)+8))
	if ez != bQ {
		goto bG
	}
	lq = *(*int64)(unsafe.Add(a, uint32(af)+8))
	jt = *(*float64)(unsafe.Add(a, uint32(aE)))
	ju = *(*float64)(unsafe.Add(a, uint32(af)))
	a3 = base.B2i32(lq == 1) & base.F64_eq(jt, ju)
E:
	m.G0 = E + 32
	if a3 != 0 {
		goto d
	}
	bR = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = bR
	eA = 4624070917402656768
	*(*int64)(unsafe.Add(a, uint32(b)+3600)) = eA
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[629]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1114]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[630]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1115]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[627]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1116]))) = c
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[628]))) = d
	lv = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = lv
	lw = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = lw
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = eA
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = bR
	aF = b + 2104
	ag = b + 2088
	fY = m.G0
	F = fY - 32
	m.G0 = F
	eB = *(*int64)(unsafe.Add(a, uint32(aF)+8))
	if eB != bR {
		goto bH
	}
	lx = *(*int64)(unsafe.Add(a, uint32(ag)+8))
	jx = *(*float64)(unsafe.Add(a, uint32(aF)))
	jy = *(*float64)(unsafe.Add(a, uint32(ag)))
	a4 = base.B2i32(lx == 1) & base.F64_eq(jx, jy)
F:
	m.G0 = F + 32
	if a4 != 0 {
		goto d
	}
	bS = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3592)) = bS
	eC = 4624633867356078080
	*(*int64)(unsafe.Add(a, uint32(b)+3584)) = eC
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[629]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1114]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[630]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1115]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[627]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1116]))) = c
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[628]))) = d
	lC = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = lC
	lD = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = lD
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = eC
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = bS
	aG = b + 2072
	ah = b + 2056
	f0 = m.G0
	G = f0 - 32
	m.G0 = G
	eD = *(*int64)(unsafe.Add(a, uint32(aG)+8))
	if eD != bS {
		goto bI
	}
	lE = *(*int64)(unsafe.Add(a, uint32(ah)+8))
	jB = *(*float64)(unsafe.Add(a, uint32(aG)))
	jC = *(*float64)(unsafe.Add(a, uint32(ah)))
	a5 = base.B2i32(lE == 1) & base.F64_eq(jB, jC)
G:
	m.G0 = G + 32
	if a5 != 0 {
		goto d
	}
	bT = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3576)) = bT
	eE = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+3568)) = eE
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[629]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1114]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[630]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1115]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[627]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1116]))) = c
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[628]))) = d
	lJ = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = lJ
	lK = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = lK
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = eE
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = bT
	aH = b + 1912
	ai = b + 1896
	f2 = m.G0
	H = f2 - 32
	m.G0 = H
	eF = *(*int64)(unsafe.Add(a, uint32(aH)+8))
	if eF != bT {
		goto bJ
	}
	lL = *(*int64)(unsafe.Add(a, uint32(ai)+8))
	jF = *(*float64)(unsafe.Add(a, uint32(aH)))
	jG = *(*float64)(unsafe.Add(a, uint32(ai)))
	a6 = base.B2i32(lL == 1) & base.F64_eq(jF, jG)
H:
	m.G0 = H + 32
	if a6 != 0 {
		goto a0
	}
	bU = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = bU
	eG = 4626604192193052672
	*(*int64)(unsafe.Add(a, uint32(b)+3552)) = eG
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[629]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1114]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[630]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1115]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[627]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1116]))) = c
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[628]))) = d
	lQ = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = lQ
	lR = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = lR
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = eG
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = bU
	aI = b + 1672
	aj = b + 1656
	f4 = m.G0
	I = f4 - 32
	m.G0 = I
	eH = *(*int64)(unsafe.Add(a, uint32(aI)+8))
	if eH != bU {
		goto bK
	}
	lS = *(*int64)(unsafe.Add(a, uint32(aj)+8))
	jJ = *(*float64)(unsafe.Add(a, uint32(aI)))
	jK = *(*float64)(unsafe.Add(a, uint32(aj)))
	a7 = base.B2i32(lS == 1) & base.F64_eq(jJ, jK)
I:
	m.G0 = I + 32
	if a7 != 0 {
		goto aZ
	}
	bV = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = bV
	eI = 4626885667169763328
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = eI
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[629]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1114]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[630]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1115]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[627]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1116]))) = c
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[628]))) = d
	lX = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = lX
	lY = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = lY
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = eI
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = bV
	aJ = b + 1592
	ak = b + 1576
	f6 = m.G0
	J = f6 - 32
	m.G0 = J
	eJ = *(*int64)(unsafe.Add(a, uint32(aJ)+8))
	if eJ != bV {
		goto bL
	}
	lZ = *(*int64)(unsafe.Add(a, uint32(ak)+8))
	jN = *(*float64)(unsafe.Add(a, uint32(aJ)))
	jO = *(*float64)(unsafe.Add(a, uint32(ak)))
	a8 = base.B2i32(lZ == 1) & base.F64_eq(jN, jO)
J:
	m.G0 = J + 32
	if a8 != 0 {
		goto aX
	}
	bW = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = bW
	eK = 4629137466983448576
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = eK
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[629]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1114]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[630]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1115]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[627]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1116]))) = c
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[628]))) = d
	l9 = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = l9
	ma = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = ma
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = eK
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = bW
	aK = b + 1448
	al = b + 1432
	f8 = m.G0
	K = f8 - 32
	m.G0 = K
	eL = *(*int64)(unsafe.Add(a, uint32(aK)+8))
	if eL != bW {
		goto bM
	}
	mb = *(*int64)(unsafe.Add(a, uint32(al)+8))
	jR = *(*float64)(unsafe.Add(a, uint32(aK)))
	jS = *(*float64)(unsafe.Add(a, uint32(al)))
	a9 = base.B2i32(mb == 1) & base.F64_eq(jR, jS)
K:
	m.G0 = K + 32
	if a9 != 0 {
		goto aW
	}
	bX = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = bX
	eM = 4619567317775286272
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = eM
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[629]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1114]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[630]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1115]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[627]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1116]))) = c
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[628]))) = d
	mg = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = mg
	mh = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = mh
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = eM
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = bX
	aL = b + 1336
	am = b + 1320
	ga = m.G0
	L = ga - 32
	m.G0 = L
	eN = *(*int64)(unsafe.Add(a, uint32(aL)+8))
	if eN != bX {
		goto bN
	}
	mi = *(*int64)(unsafe.Add(a, uint32(am)+8))
	jV = *(*float64)(unsafe.Add(a, uint32(aL)))
	jW = *(*float64)(unsafe.Add(a, uint32(am)))
	ba = base.B2i32(mi == 1) & base.F64_eq(jV, jW)
L:
	m.G0 = L + 32
	if ba != 0 {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[629]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1114]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[630]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1115]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[627]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1116]))) = c
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[628]))) = d
	mn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = mn
	mo = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = mo
	mp = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = mp
	mq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = mq
	mr = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = mr
	ms = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = ms
	Fn795(m, b+2784, l1, b+1208, b+1192, b+1176)
	a = m.M
	gc = m.ExcPending
	if gc != 0 {
		goto a
	}
	goto b
aA:
	aZ = base.I32_trunc_sat_f64_u(av)
	fP = base.B2i32(base.I32_wrap_i64(V) != 1)
	if base.I32_wrap_i64(V) != 1 {
		goto bO
	}
	if aZ == 26 {
		goto T
	}
bO:
	if base.I32_wrap_i64(V) != 1 {
		goto bP
	}
	if aZ == 27 {
		goto U
	}
bP:
	if base.I32_wrap_i64(V) != 1 {
		goto bQ
	}
	if aZ == 5 {
		goto V
	}
bQ:
	if base.I32_wrap_i64(V) != 1 {
		goto g
	}
	if aZ == 6 {
		goto W
	}
	goto g
bD:
	ck = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	cl = base.I32_wrap_i64(et)
	if cl&-129 != 67 {
		goto bR
	}
	if ck&-129 == 67 {
		k6 = *(*int64)(unsafe.Add(a, uint32(aB)+8))
		*(*int64)(unsafe.Add(a, uint32(B)+24)) = k6
		k7 = *(*int64)(unsafe.Add(a, uint32(aB)))
		*(*int64)(unsafe.Add(a, uint32(B)+16)) = k7
		k8 = *(*int64)(unsafe.Add(a, uint32(ac)))
		*(*int64)(unsafe.Add(a, uint32(B))) = k8
		k9 = *(*int64)(unsafe.Add(a, uint32(ac)+8))
		*(*int64)(unsafe.Add(a, uint32(B)+8)) = k9
		fR = Fn2625(m, B+16, B)
		a = m.M
		a0 = fR
		goto B
	}
bR:
	if cl != ck {
		a0 = 0
		goto B
	}
	jj = *(*float64)(unsafe.Add(a, uint32(aB)))
	jk = *(*float64)(unsafe.Add(a, uint32(ac)))
	a0 = base.B2i32(base.I32_trunc_sat_f64_u(jj) == base.I32_trunc_sat_f64_u(jk))
	goto B
bE:
	cm = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	cn = base.I32_wrap_i64(ev)
	if cn&-129 != 67 {
		goto bS
	}
	if cm&-129 == 67 {
		ld = *(*int64)(unsafe.Add(a, uint32(aC)+8))
		*(*int64)(unsafe.Add(a, uint32(C)+24)) = ld
		le = *(*int64)(unsafe.Add(a, uint32(aC)))
		*(*int64)(unsafe.Add(a, uint32(C)+16)) = le
		lf = *(*int64)(unsafe.Add(a, uint32(ad)))
		*(*int64)(unsafe.Add(a, uint32(C))) = lf
		lg = *(*int64)(unsafe.Add(a, uint32(ad)+8))
		*(*int64)(unsafe.Add(a, uint32(C)+8)) = lg
		fT = Fn2625(m, C+16, C)
		a = m.M
		a1 = fT
		goto C
	}
bS:
	if cn != cm {
		a1 = 0
		goto C
	}
	jn = *(*float64)(unsafe.Add(a, uint32(aC)))
	jo = *(*float64)(unsafe.Add(a, uint32(ad)))
	a1 = base.B2i32(base.I32_trunc_sat_f64_u(jn) == base.I32_trunc_sat_f64_u(jo))
	goto C
bF:
	co = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	cp = base.I32_wrap_i64(ex)
	if cp&-129 != 67 {
		goto bT
	}
	if co&-129 == 67 {
		lk = *(*int64)(unsafe.Add(a, uint32(aD)+8))
		*(*int64)(unsafe.Add(a, uint32(D)+24)) = lk
		ll = *(*int64)(unsafe.Add(a, uint32(aD)))
		*(*int64)(unsafe.Add(a, uint32(D)+16)) = ll
		lm = *(*int64)(unsafe.Add(a, uint32(ae)))
		*(*int64)(unsafe.Add(a, uint32(D))) = lm
		ln = *(*int64)(unsafe.Add(a, uint32(ae)+8))
		*(*int64)(unsafe.Add(a, uint32(D)+8)) = ln
		fV = Fn2625(m, D+16, D)
		a = m.M
		a2 = fV
		goto D
	}
bT:
	if cp != co {
		a2 = 0
		goto D
	}
	jr = *(*float64)(unsafe.Add(a, uint32(aD)))
	js = *(*float64)(unsafe.Add(a, uint32(ae)))
	a2 = base.B2i32(base.I32_trunc_sat_f64_u(jr) == base.I32_trunc_sat_f64_u(js))
	goto D
bG:
	cq = *(*int32)(unsafe.Add(a, uint32(af)+8))
	cr = base.I32_wrap_i64(ez)
	if cr&-129 != 67 {
		goto bU
	}
	if cq&-129 == 67 {
		lr = *(*int64)(unsafe.Add(a, uint32(aE)+8))
		*(*int64)(unsafe.Add(a, uint32(E)+24)) = lr
		ls = *(*int64)(unsafe.Add(a, uint32(aE)))
		*(*int64)(unsafe.Add(a, uint32(E)+16)) = ls
		lt = *(*int64)(unsafe.Add(a, uint32(af)))
		*(*int64)(unsafe.Add(a, uint32(E))) = lt
		lu = *(*int64)(unsafe.Add(a, uint32(af)+8))
		*(*int64)(unsafe.Add(a, uint32(E)+8)) = lu
		fX = Fn2625(m, E+16, E)
		a = m.M
		a3 = fX
		goto E
	}
bU:
	if cr != cq {
		a3 = 0
		goto E
	}
	jv = *(*float64)(unsafe.Add(a, uint32(aE)))
	jw = *(*float64)(unsafe.Add(a, uint32(af)))
	a3 = base.B2i32(base.I32_trunc_sat_f64_u(jv) == base.I32_trunc_sat_f64_u(jw))
	goto E
bH:
	cs = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	ct = base.I32_wrap_i64(eB)
	if ct&-129 != 67 {
		goto bV
	}
	if cs&-129 == 67 {
		ly = *(*int64)(unsafe.Add(a, uint32(aF)+8))
		*(*int64)(unsafe.Add(a, uint32(F)+24)) = ly
		lz = *(*int64)(unsafe.Add(a, uint32(aF)))
		*(*int64)(unsafe.Add(a, uint32(F)+16)) = lz
		lA = *(*int64)(unsafe.Add(a, uint32(ag)))
		*(*int64)(unsafe.Add(a, uint32(F))) = lA
		lB = *(*int64)(unsafe.Add(a, uint32(ag)+8))
		*(*int64)(unsafe.Add(a, uint32(F)+8)) = lB
		fZ = Fn2625(m, F+16, F)
		a = m.M
		a4 = fZ
		goto F
	}
bV:
	if ct != cs {
		a4 = 0
		goto F
	}
	jz = *(*float64)(unsafe.Add(a, uint32(aF)))
	jA = *(*float64)(unsafe.Add(a, uint32(ag)))
	a4 = base.B2i32(base.I32_trunc_sat_f64_u(jz) == base.I32_trunc_sat_f64_u(jA))
	goto F
bI:
	cu = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	cv = base.I32_wrap_i64(eD)
	if cv&-129 != 67 {
		goto bW
	}
	if cu&-129 == 67 {
		lF = *(*int64)(unsafe.Add(a, uint32(aG)+8))
		*(*int64)(unsafe.Add(a, uint32(G)+24)) = lF
		lG = *(*int64)(unsafe.Add(a, uint32(aG)))
		*(*int64)(unsafe.Add(a, uint32(G)+16)) = lG
		lH = *(*int64)(unsafe.Add(a, uint32(ah)))
		*(*int64)(unsafe.Add(a, uint32(G))) = lH
		lI = *(*int64)(unsafe.Add(a, uint32(ah)+8))
		*(*int64)(unsafe.Add(a, uint32(G)+8)) = lI
		f1 = Fn2625(m, G+16, G)
		a = m.M
		a5 = f1
		goto G
	}
bW:
	if cv != cu {
		a5 = 0
		goto G
	}
	jD = *(*float64)(unsafe.Add(a, uint32(aG)))
	jE = *(*float64)(unsafe.Add(a, uint32(ah)))
	a5 = base.B2i32(base.I32_trunc_sat_f64_u(jD) == base.I32_trunc_sat_f64_u(jE))
	goto G
bJ:
	cw = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	cx = base.I32_wrap_i64(eF)
	if cx&-129 != 67 {
		goto bX
	}
	if cw&-129 == 67 {
		lM = *(*int64)(unsafe.Add(a, uint32(aH)+8))
		*(*int64)(unsafe.Add(a, uint32(H)+24)) = lM
		lN = *(*int64)(unsafe.Add(a, uint32(aH)))
		*(*int64)(unsafe.Add(a, uint32(H)+16)) = lN
		lO = *(*int64)(unsafe.Add(a, uint32(ai)))
		*(*int64)(unsafe.Add(a, uint32(H))) = lO
		lP = *(*int64)(unsafe.Add(a, uint32(ai)+8))
		*(*int64)(unsafe.Add(a, uint32(H)+8)) = lP
		f3 = Fn2625(m, H+16, H)
		a = m.M
		a6 = f3
		goto H
	}
bX:
	if cx != cw {
		a6 = 0
		goto H
	}
	jH = *(*float64)(unsafe.Add(a, uint32(aH)))
	jI = *(*float64)(unsafe.Add(a, uint32(ai)))
	a6 = base.B2i32(base.I32_trunc_sat_f64_u(jH) == base.I32_trunc_sat_f64_u(jI))
	goto H
bK:
	cy = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	cz = base.I32_wrap_i64(eH)
	if cz&-129 != 67 {
		goto bY
	}
	if cy&-129 == 67 {
		lT = *(*int64)(unsafe.Add(a, uint32(aI)+8))
		*(*int64)(unsafe.Add(a, uint32(I)+24)) = lT
		lU = *(*int64)(unsafe.Add(a, uint32(aI)))
		*(*int64)(unsafe.Add(a, uint32(I)+16)) = lU
		lV = *(*int64)(unsafe.Add(a, uint32(aj)))
		*(*int64)(unsafe.Add(a, uint32(I))) = lV
		lW = *(*int64)(unsafe.Add(a, uint32(aj)+8))
		*(*int64)(unsafe.Add(a, uint32(I)+8)) = lW
		f5 = Fn2625(m, I+16, I)
		a = m.M
		a7 = f5
		goto I
	}
bY:
	if cz != cy {
		a7 = 0
		goto I
	}
	jL = *(*float64)(unsafe.Add(a, uint32(aI)))
	jM = *(*float64)(unsafe.Add(a, uint32(aj)))
	a7 = base.B2i32(base.I32_trunc_sat_f64_u(jL) == base.I32_trunc_sat_f64_u(jM))
	goto I
bL:
	cA = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	cB = base.I32_wrap_i64(eJ)
	if cB&-129 != 67 {
		goto bZ
	}
	if cA&-129 == 67 {
		l5 = *(*int64)(unsafe.Add(a, uint32(aJ)+8))
		*(*int64)(unsafe.Add(a, uint32(J)+24)) = l5
		l6 = *(*int64)(unsafe.Add(a, uint32(aJ)))
		*(*int64)(unsafe.Add(a, uint32(J)+16)) = l6
		l7 = *(*int64)(unsafe.Add(a, uint32(ak)))
		*(*int64)(unsafe.Add(a, uint32(J))) = l7
		l8 = *(*int64)(unsafe.Add(a, uint32(ak)+8))
		*(*int64)(unsafe.Add(a, uint32(J)+8)) = l8
		f7 = Fn2625(m, J+16, J)
		a = m.M
		a8 = f7
		goto J
	}
bZ:
	if cB != cA {
		a8 = 0
		goto J
	}
	jP = *(*float64)(unsafe.Add(a, uint32(aJ)))
	jQ = *(*float64)(unsafe.Add(a, uint32(ak)))
	a8 = base.B2i32(base.I32_trunc_sat_f64_u(jP) == base.I32_trunc_sat_f64_u(jQ))
	goto J
bM:
	cC = *(*int32)(unsafe.Add(a, uint32(al)+8))
	cD = base.I32_wrap_i64(eL)
	if cD&-129 != 67 {
		goto b0
	}
	if cC&-129 == 67 {
		mc = *(*int64)(unsafe.Add(a, uint32(aK)+8))
		*(*int64)(unsafe.Add(a, uint32(K)+24)) = mc
		md = *(*int64)(unsafe.Add(a, uint32(aK)))
		*(*int64)(unsafe.Add(a, uint32(K)+16)) = md
		me = *(*int64)(unsafe.Add(a, uint32(al)))
		*(*int64)(unsafe.Add(a, uint32(K))) = me
		mf = *(*int64)(unsafe.Add(a, uint32(al)+8))
		*(*int64)(unsafe.Add(a, uint32(K)+8)) = mf
		f9 = Fn2625(m, K+16, K)
		a = m.M
		a9 = f9
		goto K
	}
b0:
	if cD != cC {
		a9 = 0
		goto K
	}
	jT = *(*float64)(unsafe.Add(a, uint32(aK)))
	jU = *(*float64)(unsafe.Add(a, uint32(al)))
	a9 = base.B2i32(base.I32_trunc_sat_f64_u(jT) == base.I32_trunc_sat_f64_u(jU))
	goto K
bN:
	cE = *(*int32)(unsafe.Add(a, uint32(am)+8))
	cF = base.I32_wrap_i64(eN)
	if cF&-129 != 67 {
		goto b1
	}
	if cE&-129 == 67 {
		mj = *(*int64)(unsafe.Add(a, uint32(aL)+8))
		*(*int64)(unsafe.Add(a, uint32(L)+24)) = mj
		mk = *(*int64)(unsafe.Add(a, uint32(aL)))
		*(*int64)(unsafe.Add(a, uint32(L)+16)) = mk
		ml = *(*int64)(unsafe.Add(a, uint32(am)))
		*(*int64)(unsafe.Add(a, uint32(L))) = ml
		mm = *(*int64)(unsafe.Add(a, uint32(am)+8))
		*(*int64)(unsafe.Add(a, uint32(L)+8)) = mm
		gb = Fn2625(m, L+16, L)
		a = m.M
		ba = gb
		goto L
	}
b1:
	if cF != cE {
		ba = 0
		goto L
	}
	jX = *(*float64)(unsafe.Add(a, uint32(aL)))
	jY = *(*float64)(unsafe.Add(a, uint32(am)))
	ba = base.B2i32(base.I32_trunc_sat_f64_u(jX) == base.I32_trunc_sat_f64_u(jY))
	goto L
A:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[629]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1114]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[630]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1115]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[627]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1116]))) = c
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[628]))) = d
	mv = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = mv
	mw = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = mw
	mx = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = mx
	my = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = my
	Fn207(m, b+3488, l1, b+344, b+328)
	a = m.M
	ge = m.ExcPending
	if ge != 0 {
		goto a
	}
	goto ar
bB:
	if bl&255 == 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1114]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[629]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[630]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1115]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[627]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1116]))) = c
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[628]))) = d
	mt = *(*int64)(unsafe.Add(a, uint32(b)+3960))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = mt
	mu = *(*int64)(unsafe.Add(a, uint32(b)+3952))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = mu
	gd = Fn2518(m, b+360)
	a = m.M
	if gd != 0 {
		goto ar
	}
	goto A
as:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[629]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1114]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[630]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1115]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[627]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1116]))) = c
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[628]))) = d
	mJ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = mJ
	mK = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = mK
	Fn2643(m, b+3440, b+232, 87936, 1151432)
	a = m.M
	gi = m.ExcPending
	if gi != 0 {
		goto a
	}
	eO = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+3944)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+3936)) = eP
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[629]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1114]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[630]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1115]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[627]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1116]))) = c
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[628]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = eO
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = eP
	Fn2643(m, b+3920, b+216, 68920, 1151504)
	a = m.M
	gj = m.ExcPending
	if gj != 0 {
		goto a
	}
	gk = *(*int32)(unsafe.Add(a, uint32(b)+3928))
	if gk != 1 {
		goto b2
	}
	mL = *(*int64)(unsafe.Add(a, uint32(b)+3928))
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = mL
	mM = *(*int64)(unsafe.Add(a, uint32(b)+3920))
	*(*int64)(unsafe.Add(a, uint32(b)+3424)) = mM
b3:
	mP = *(*int64)(unsafe.Add(a, uint32(b)+3936))
	*(*int64)(unsafe.Add(a, uint32(b)+3904)) = mP
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+3944))
	*(*int64)(unsafe.Add(a, uint32(b)+3912)) = eQ
	*(*int64)(unsafe.Add(a, uint32(b)+3896)) = 1
	j0 = *(*float64)(unsafe.Add(a, uint32(b)+3424))
	*(*float64)(unsafe.Add(a, uint32(b)+3888)) = base.F64_add(j0, float64(-1))
	if base.I32_wrap_i64(eQ) != 0 {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1114]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[629]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[630]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1115]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[627]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1116]))) = c
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[628]))) = d
	Fn2532(m, 42, 67560)
	a = m.M
	gm = m.ExcPending
	if gm != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bC:
	if bY == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1114]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[629]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[630]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1115]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[627]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1116]))) = c
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[628]))) = d
	mH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[472])))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = mH
	mI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[471])))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = mI
	gh = Fn2518(m, b+248)
	a = m.M
	if gh == 0 {
		goto j
	}
	goto as
b2:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1114]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[629]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[630]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1115]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[627]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1116]))) = c
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[628]))) = d
	mN = *(*int64)(unsafe.Add(a, uint32(b)+3928))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = mN
	mO = *(*int64)(unsafe.Add(a, uint32(b)+3920))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = mO
	Fn1020(m, b+3424, b+200)
	a = m.M
	gl = m.ExcPending
	if gl != 0 {
		goto a
	}
	goto b3
b4:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1114]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[629]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[630]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1115]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[627]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1116]))) = c
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[628]))) = d
	mQ = *(*int64)(unsafe.Add(a, uint32(b)+3944))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = mQ
	mR = *(*int64)(unsafe.Add(a, uint32(b)+3936))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = mR
	mS = *(*int64)(unsafe.Add(a, uint32(b)+3888))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = mS
	mT = *(*int64)(unsafe.Add(a, uint32(b)+3896))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = mT
	Fn1562(m, b+3856, b+184, 68920, b+168, 1151576, 1)
	a = m.M
	gn = m.ExcPending
	if gn != 0 {
		goto a
	}
	goto b
x:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[629]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1114]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[630]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1115]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[627]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1116]))) = c
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[628]))) = d
	mW = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = mW
	mX = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = mX
	mY = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = mY
	mZ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = mZ
	Fn207(m, b+3392, l1, b+600, b+584)
	a = m.M
	gq = m.ExcPending
	if gq != 0 {
		goto a
	}
	goto ao
bw:
	if bm&255 == 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1114]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[629]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[630]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1115]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[627]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1116]))) = c
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[628]))) = d
	mU = *(*int64)(unsafe.Add(a, uint32(b)+3960))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = mU
	mV = *(*int64)(unsafe.Add(a, uint32(b)+3952))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = mV
	gp = Fn2518(m, b+616)
	a = m.M
	if gp != 0 {
		goto ao
	}
	goto x
w:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1114]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[629]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[630]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1115]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[627]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1116]))) = c
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[628]))) = d
	nA = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = nA
	nB = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = nB
	nC = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = nC
	nD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = nD
	Fn207(m, b+3952, l1, b+1144, b+1128)
	a = m.M
	gQ = m.ExcPending
	if gQ != 0 {
		goto a
	}
	goto an
bv:
	if bn&255 == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1114]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[629]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[630]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1115]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[627]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1116]))) = c
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[628]))) = d
	ny = *(*int64)(unsafe.Add(a, uint32(b)+3960))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = ny
	nz = *(*int64)(unsafe.Add(a, uint32(b)+3952))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = nz
	gP = Fn2518(m, b+1160)
	a = m.M
	if gP != 0 {
		goto an
	}
	goto w
Y:
	ha = 0
	c2 = *(*int32)(unsafe.Add(a, _consts[1117]))
	c3 = c2 + 1
	*(*int32)(unsafe.Add(a, _consts[1117])) = c3
	hb = *(*int32)(unsafe.Add(a, _consts[1118]))
	if c2 < hb {
		c7 = c3
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1114]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[629]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[630]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1115]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[627]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1116]))) = c
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[628]))) = d
	hc = 0
	c4 = *(*int32)(unsafe.Add(a, _consts[1117]))
	bq = *(*int32)(unsafe.Add(a, _consts[1118]))
	if c4 <= bq {
		c5 = bq
		goto b5
	}
	br = bq
b6:
	if br != 0 {
		goto b7
	}
	aM = 8
b8:
	if aM < c4 {
		br = aM
		goto b6
	}
	*(*int32)(unsafe.Add(a, _consts[1118])) = aM
	c5 = aM
b5:
	hd = 0
	he = *(*int32)(unsafe.Add(a, _consts[1119]))
	c6 = Fn931(m, he, c5*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[1119])) = c6
	if c6 != 0 {
		goto b9
	}
	Fn1334(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aG:
	if bp&255 == 0 {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1114]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[629]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[630]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1115]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[627]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1116]))) = c
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[628]))) = d
	nX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[889])))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = nX
	nY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[890])))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = nY
	g9 = Fn2518(m, b+1016)
	a = m.M
	if g9 == 0 {
		goto Z
	}
	goto Y
at:
	hg = *(*int32)(unsafe.Add(a, _consts[1119]))
	c8 = hg + c7*164 + -164
	c9 = b + 2780
	if c9 == 0 {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(c8)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(c8))) = c9
	n = y
	o = x
	s = e
	t = f
	u = g
	q = c
	r = d
	da = 0
	goto P
b9:
	hf = *(*int32)(unsafe.Add(a, _consts[1117]))
	c7 = hf
	goto at
b7:
	aM = br << 1
	goto b8
ca:
	base.Wasm_trap_unreachable()
	for {
	}
bc:
	hv = 0
	hw = *(*int32)(unsafe.Add(a, _consts[1117]))
	*(*int32)(unsafe.Add(a, _consts[1117])) = hw + -1
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[629]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1114]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[630]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1115]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[627]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1116]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[628]))) = r
	ot = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = ot
	ou = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = ou
	ov = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	ow = *(*int64)(unsafe.Add(a, uint32(l3)))
	ox = *(*int64)(unsafe.Add(a, _consts[1120]))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = ox
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = ow
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = ov
	oy = *(*int64)(unsafe.Add(a, _consts[1121]))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = oy
	Fn731(m, b+3184, l1, b+1000, b+984, b+968)
	a = m.M
	hx = m.ExcPending
	if hx != 0 {
		goto a
	}
	goto b
bd:
	db = *(*int32)(unsafe.Add(a, uint32(an)+8))
	dc = base.I32_wrap_i64(eW)
	if dc&-129 != 67 {
		goto cb
	}
	if db&-129 == 67 {
		n3 = *(*int64)(unsafe.Add(a, uint32(aN)+8))
		*(*int64)(unsafe.Add(a, uint32(N)+24)) = n3
		n4 = *(*int64)(unsafe.Add(a, uint32(aN)))
		*(*int64)(unsafe.Add(a, uint32(N)+16)) = n4
		n5 = *(*int64)(unsafe.Add(a, uint32(an)))
		*(*int64)(unsafe.Add(a, uint32(N))) = n5
		n6 = *(*int64)(unsafe.Add(a, uint32(an)+8))
		*(*int64)(unsafe.Add(a, uint32(N)+8)) = n6
		hj = Fn2625(m, N+16, N)
		a = m.M
		bb = hj
		goto v
	}
cb:
	if dc != db {
		bb = 0
		goto v
	}
	ke = *(*float64)(unsafe.Add(a, uint32(aN)))
	kf = *(*float64)(unsafe.Add(a, uint32(an)))
	bb = base.B2i32(base.I32_trunc_sat_f64_u(ke) == base.I32_trunc_sat_f64_u(kf))
	goto v
be:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1114]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[629]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[630]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1115]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[627]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1116]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[628]))) = r
	oa = *(*int64)(unsafe.Add(a, uint32(b)+3848))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = oa
	ob = *(*int64)(unsafe.Add(a, uint32(b)+3840))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = ob
	Fn2643(m, b+3824, b+888, 94288, 1184624)
	a = m.M
	hl = m.ExcPending
	if hl != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1114]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[629]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[630]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1115]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[627]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1116]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[628]))) = r
	oc = *(*int64)(unsafe.Add(a, uint32(b)+3832))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = oc
	od = *(*int64)(unsafe.Add(a, uint32(b)+3824))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = od
	hm = Fn2624(m, b+872, 97000, 4)
	a = m.M
	b0 = int64(*(*uint8)(unsafe.Add(a, uint32(o))))
	d4 = *(*float64)(unsafe.Add(a, uint32(n)))
	if hm == 0 {
		goto cc
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3784)) = b0
	*(*float64)(unsafe.Add(a, uint32(b)+3776)) = d4
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[629]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1114]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[630]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1115]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[627]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1116]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[628]))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = b0
	oe = *(*int64)(unsafe.Add(a, uint32(b)+3776))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = oe
	Fn2643(m, b+3760, b+856, 94816, 1184696)
	a = m.M
	hn = m.ExcPending
	if hn != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1114]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[629]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[630]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1115]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[627]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1116]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[628]))) = r
	of = *(*int64)(unsafe.Add(a, uint32(b)+3768))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = of
	og = *(*int64)(unsafe.Add(a, uint32(b)+3760))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = og
	Fn2643(m, b+3744, b+840, 88272, 1184768)
	a = m.M
	ho = m.ExcPending
	if ho != 0 {
		goto a
	}
	oh = *(*int64)(unsafe.Add(a, uint32(b)+3752))
	*(*int64)(unsafe.Add(a, uint32(b)+3816)) = oh
	oi = *(*int64)(unsafe.Add(a, uint32(b)+3744))
	*(*int64)(unsafe.Add(a, uint32(b)+3808)) = oi
	bc = b + 3808
	goto ak
cc:
	*(*int64)(unsafe.Add(a, uint32(b)+3816)) = b0
	*(*float64)(unsafe.Add(a, uint32(b)+3808)) = d4
	bc = b + 3808
	goto ak
a8:
	de = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	df = base.I32_wrap_i64(e0)
	if df&-129 != 67 {
		goto cd
	}
	if de&-129 == 67 {
		oB = *(*int64)(unsafe.Add(a, uint32(aO)+8))
		*(*int64)(unsafe.Add(a, uint32(O)+24)) = oB
		oC = *(*int64)(unsafe.Add(a, uint32(aO)))
		*(*int64)(unsafe.Add(a, uint32(O)+16)) = oC
		oD = *(*int64)(unsafe.Add(a, uint32(ao)))
		*(*int64)(unsafe.Add(a, uint32(O))) = oD
		oE = *(*int64)(unsafe.Add(a, uint32(ao)+8))
		*(*int64)(unsafe.Add(a, uint32(O)+8)) = oE
		hz = Fn2625(m, O+16, O)
		a = m.M
		aP = hz
		goto u
	}
cd:
	if df != de {
		aP = 0
		goto u
	}
	kk = *(*float64)(unsafe.Add(a, uint32(aO)))
	kl = *(*float64)(unsafe.Add(a, uint32(ao)))
	aP = base.B2i32(base.I32_trunc_sat_f64_u(kk) == base.I32_trunc_sat_f64_u(kl))
	goto u
a9:
	d5 = float64(0)
	goto ba
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1116]))) = c
	oH = int64(*(*uint8)(unsafe.Add(a, uint32(c)+4080)))
	km = *(*float64)(unsafe.Add(a, uint32(c)+4072))
	*(*float64)(unsafe.Add(a, uint32(l2))) = km
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = oH
	*(*int64)(unsafe.Add(a, uint32(b)+3912)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3904)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[629]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1114]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[630]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1115]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[627]))) = g
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[628]))) = d
	oI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = oI
	oJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = oJ
	Fn2643(m, b+3888, b+2520, 72672, 1189736)
	a = m.M
	hB = m.ExcPending
	if hB != 0 {
		goto a
	}
	b3 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = b3
	e1 = 4621256167635550208
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = e1
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[629]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1114]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[630]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1115]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[627]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1116]))) = c
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[628]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = b3
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = e1
	oK = *(*int64)(unsafe.Add(a, uint32(b)+3888))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = oK
	oL = *(*int64)(unsafe.Add(a, uint32(b)+3896))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = oL
	aQ = b + 2504
	ap = b + 2488
	hC = m.G0
	P = hC - 32
	m.G0 = P
	e2 = *(*int64)(unsafe.Add(a, uint32(aQ)+8))
	if e2 != b3 {
		goto ce
	}
	oM = *(*int64)(unsafe.Add(a, uint32(ap)+8))
	kn = *(*float64)(unsafe.Add(a, uint32(aQ)))
	ko = *(*float64)(unsafe.Add(a, uint32(ap)))
	bd = base.B2i32(oM == 1) & base.F64_eq(kn, ko)
M:
	m.G0 = P + 32
	if bd == 0 {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1114]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[629]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[630]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1115]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[627]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1116]))) = c
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[628]))) = d
	di = b + 3840
	oR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = oR
	oS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = oS
	Fn2643(m, di, b+2472, 88272, 1189808)
	a = m.M
	hE = m.ExcPending
	if hE != 0 {
		goto a
	}
	be = di
au:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[629]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1114]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[630]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1115]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[627]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1116]))) = c
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[628]))) = d
	e3 = *(*int64)(unsafe.Add(a, uint32(be)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3864)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(be)))
	*(*int64)(unsafe.Add(a, uint32(b)+3856)) = e4
	*(*int64)(unsafe.Add(a, uint32(b)+3840)) = e4
	*(*int64)(unsafe.Add(a, uint32(b)+3848)) = e3
	o4 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = o4
	o5 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = o5
	Fn2643(m, b+3824, b+2392, 87856, 1190096)
	a = m.M
	hJ = m.ExcPending
	if hJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[629]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1114]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[630]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1115]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[627]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1116]))) = c
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[628]))) = d
	o6 = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = o6
	o7 = *(*int64)(unsafe.Add(a, uint32(b)+3856))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = o7
	o8 = *(*int64)(unsafe.Add(a, uint32(b)+3824))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = o8
	o9 = *(*int64)(unsafe.Add(a, uint32(b)+3832))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = o9
	Fn899(m, b+3072, l1, b+2376, b+2360)
	a = m.M
	hK = m.ExcPending
	if hK != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[629]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1114]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[630]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1115]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[627]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1116]))) = c
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[628]))) = d
	pa = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = pa
	pb = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = pb
	Fn644(m, b+3920, l1, b+2344)
	a = m.M
	hL = m.ExcPending
	if hL != 0 {
		goto a
	}
	goto b
bb:
	if bs&255 == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1114]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[629]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[630]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1115]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[627]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1116]))) = c
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[628]))) = d
	oF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[632])))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = oF
	oG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[631])))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = oG
	hA = Fn2518(m, b+2536)
	a = m.M
	if hA == 0 {
		goto l
	}
	goto aj
ce:
	dg = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	dh = base.I32_wrap_i64(e2)
	if dh&-129 != 67 {
		goto cg
	}
	if dg&-129 == 67 {
		oN = *(*int64)(unsafe.Add(a, uint32(aQ)+8))
		*(*int64)(unsafe.Add(a, uint32(P)+24)) = oN
		oO = *(*int64)(unsafe.Add(a, uint32(aQ)))
		*(*int64)(unsafe.Add(a, uint32(P)+16)) = oO
		oP = *(*int64)(unsafe.Add(a, uint32(ap)))
		*(*int64)(unsafe.Add(a, uint32(P))) = oP
		oQ = *(*int64)(unsafe.Add(a, uint32(ap)+8))
		*(*int64)(unsafe.Add(a, uint32(P)+8)) = oQ
		hD = Fn2625(m, P+16, P)
		a = m.M
		bd = hD
		goto M
	}
cg:
	if dh != dg {
		bd = 0
		goto M
	}
	kp = *(*float64)(unsafe.Add(a, uint32(aQ)))
	kq = *(*float64)(unsafe.Add(a, uint32(ap)))
	bd = base.B2i32(base.I32_trunc_sat_f64_u(kp) == base.I32_trunc_sat_f64_u(kq))
	goto M
cf:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1114]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[629]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[630]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1115]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[627]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1116]))) = c
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[628]))) = d
	oT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = oT
	oU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = oU
	Fn2643(m, b+3840, b+2456, 94288, 1189880)
	a = m.M
	hF = m.ExcPending
	if hF != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1114]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[629]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[630]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1115]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[627]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1116]))) = c
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[628]))) = d
	oV = *(*int64)(unsafe.Add(a, uint32(b)+3848))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = oV
	oW = *(*int64)(unsafe.Add(a, uint32(b)+3840))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = oW
	hG = Fn2624(m, b+2440, 97000, 4)
	a = m.M
	if hG == 0 {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1114]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[629]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[630]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1115]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[627]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1116]))) = c
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[628]))) = d
	oX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = oX
	oY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = oY
	Fn2643(m, b+3808, b+2424, 94816, 1189952)
	a = m.M
	hH = m.ExcPending
	if hH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[629]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1114]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[630]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1115]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[627]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1116]))) = c
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[628]))) = d
	oZ = *(*int64)(unsafe.Add(a, uint32(b)+3816))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = oZ
	o0 = *(*int64)(unsafe.Add(a, uint32(b)+3808))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = o0
	Fn2643(m, b+3088, b+2408, 88272, 1190024)
	a = m.M
	hI = m.ExcPending
	if hI != 0 {
		goto a
	}
	o1 = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+3832)) = o1
	kr = *(*float64)(unsafe.Add(a, uint32(b)+3088))
	*(*float64)(unsafe.Add(a, uint32(b)+3824)) = kr
	be = b + 3824
	goto au
ch:
	o2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3832)) = o2
	o3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3824)) = o3
	be = b + 3824
	goto au
r:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[629]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1114]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[630]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1115]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[627]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1116]))) = c
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[628]))) = d
	px = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = px
	py = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = py
	pz = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = pz
	pA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = pA
	Fn525(m, b+2992, l1, float64(4), b+1992, b+1976)
	a = m.M
	h4 = m.ExcPending
	if h4 != 0 {
		goto a
	}
	goto ah
a2:
	if bt&255 == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1114]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[629]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[630]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1115]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[627]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1116]))) = c
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[628]))) = d
	pv = *(*int64)(unsafe.Add(a, uint32(b)+3960))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = pv
	pw = *(*int64)(unsafe.Add(a, uint32(b)+3952))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = pw
	h3 = Fn2518(m, b+2008)
	a = m.M
	if h3 != 0 {
		goto ah
	}
	goto r
p:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[629]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1114]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[630]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1115]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[627]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1116]))) = c
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[628]))) = d
	pJ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = pJ
	pK = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = pK
	pL = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = pL
	pM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = pM
	Fn207(m, b+2960, l1, b+1864, b+1848)
	a = m.M
	h7 = m.ExcPending
	if h7 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[629]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1114]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[630]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1115]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[627]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1116]))) = c
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[628]))) = d
	pN = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = pN
	pO = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = pO
	Fn2643(m, b+2944, b+1832, 87856, 1191032)
	a = m.M
	h8 = m.ExcPending
	if h8 != 0 {
		goto a
	}
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+3944)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+3936)) = e8
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[629]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1114]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[630]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1115]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[627]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1116]))) = c
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[628]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = e7
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = e8
	Fn2643(m, b+3920, b+1816, 97232, 1191104)
	a = m.M
	h9 = m.ExcPending
	if h9 != 0 {
		goto a
	}
	du = *(*int32)(unsafe.Add(a, uint32(b)+3928))
	if du != 33 {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1114]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[629]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[630]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1115]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[627]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1116]))) = c
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[628]))) = d
	pP = *(*int64)(unsafe.Add(a, uint32(b)+3928))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = pP
	pQ = *(*int64)(unsafe.Add(a, uint32(b)+3920))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = pQ
	aq = b + 2928
	ia = 0
	ib = m.G0
	l = ib - 48
	m.G0 = l
	dv = *(*int32)(unsafe.Add(a, _consts[2]))
	kx = *(*float64)(unsafe.Add(a, uint32(b+1800)))
	bv = dv + base.I32_trunc_sat_f64_u(kx)
	ic = *(*int32)(unsafe.Add(a, uint32(bv)))
	if ic == ia {
		goto cj
	}
	id = *(*int32)(unsafe.Add(a, uint32(bv)+8))
	if id != 0 {
		goto ck
	}
cj:
	e9 = 0
	*(*int64)(unsafe.Add(a, uint32(l)+40)) = e9
	*(*int64)(unsafe.Add(a, uint32(l)+32)) = e9
f:
	fb = *(*int64)(unsafe.Add(a, uint32(l)+40))
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = fb
	pR = *(*int64)(unsafe.Add(a, uint32(l)+32))
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = pR
	dw = base.I32_wrap_i64(fb)
	if dw == 33 {
		goto cl
	}
	if dw != 6 {
		goto cm
	}
	*(*int64)(unsafe.Add(a, uint32(aq)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(aq))) = 4665034322607079424
av:
	m.G0 = l + 48
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1114]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[629]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[630]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1115]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[627]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1116]))) = c
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[628]))) = d
	pU = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = pU
	pV = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = pV
	ig = Fn2624(m, b+1784, 7560, 8)
	a = m.M
	ec = base.F64_convert_i32_s(ig)
cn:
	*(*float64)(unsafe.Add(a, uint32(b)+3904)) = ec
	pW = *(*int64)(unsafe.Add(a, uint32(b)+3904))
	*(*int64)(unsafe.Add(a, uint32(b)+3888)) = pW
	fc = 2
	*(*int64)(unsafe.Add(a, uint32(b)+3912)) = fc
	*(*int64)(unsafe.Add(a, uint32(b)+3896)) = fc
	kz = *(*float64)(unsafe.Add(a, uint32(b)+3888))
	if base.F64_eq(kz, float64(0)) != 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1114]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[629]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[630]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1115]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[627]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1116]))) = c
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[628]))) = d
	pX = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = pX
	pY = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = pY
	pZ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	p0 = *(*int64)(unsafe.Add(a, uint32(l3)))
	p1 = *(*int64)(unsafe.Add(a, uint32(b)+3944))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = p1
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = p0
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = pZ
	p2 = *(*int64)(unsafe.Add(a, uint32(b)+3936))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = p2
	Fn852(m, b+3888, l1, b+1768, b+1752, b+1736)
	a = m.M
	ih = m.ExcPending
	if ih != 0 {
		goto a
	}
	goto q
a1:
	if bu&255 == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1114]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[629]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[630]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1115]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[627]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1116]))) = c
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[628]))) = d
	pH = *(*int64)(unsafe.Add(a, uint32(b)+3960))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = pH
	pI = *(*int64)(unsafe.Add(a, uint32(b)+3952))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = pI
	h6 = Fn2518(m, b+1880)
	a = m.M
	if h6 != 0 {
		goto q
	}
	goto p
ci:
	if du == 6 {
		goto co
	}
	eb = float64(0)
cp:
	ec = eb
	goto cn
ck:
	ie = *(*int32)(unsafe.Add(a, uint32(bv)+4))
	W = *(*int64)(unsafe.Add(a, uint32(dv+ie)))
	if W == 0 {
		fa = 0
		*(*int64)(unsafe.Add(a, uint32(l)+40)) = fa
		*(*int64)(unsafe.Add(a, uint32(l)+32)) = fa
		goto f
	}
	if !(18444492273895866367 < uint64(W)) {
		*(*int64)(unsafe.Add(a, uint32(l)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(l)+32)) = W
		goto f
	}
	if W&4398046511104 != 0 {
		Fn2513(m, l+32, W)
		a = m.M
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(l)+40)) = int64(uint64(W)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(l)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(W))
	goto f
cm:
	*(*int64)(unsafe.Add(a, uint32(aq)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(aq))) = 4665051914793123840
	goto av
cl:
	pS = *(*int64)(unsafe.Add(a, uint32(l)+16))
	*(*int64)(unsafe.Add(a, uint32(l))) = pS
	pT = *(*int64)(unsafe.Add(a, uint32(l)+24))
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = pT
	Fn1314(m, l+32, l)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(aq)+8)) = 195
	ky = *(*float64)(unsafe.Add(a, uint32(l)+32))
	*(*float64)(unsafe.Add(a, uint32(aq))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(ky))
	goto av
co:
	eb = float64(1)
	goto cp
o:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1114]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[629]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[630]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1115]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[627]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1116]))) = c
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[628]))) = d
	qi = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = qi
	qj = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = qj
	Fn2643(m, b+3920, b+1544, 87936, 1191680)
	a = m.M
	il = m.ExcPending
	if il != 0 {
		goto a
	}
	fe = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = fe
	ff = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = ff
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[629]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1114]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[630]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1115]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[627]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1116]))) = c
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[628]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = fe
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = ff
	qk = *(*int64)(unsafe.Add(a, uint32(b)+3920))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = qk
	ql = *(*int64)(unsafe.Add(a, uint32(b)+3928))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = ql
	aS = b + 1528
	ar = b + 1512
	im = m.G0
	Q = im - 32
	m.G0 = Q
	fg = *(*int64)(unsafe.Add(a, uint32(aS)+8))
	if fg != 1 {
		goto cq
	}
	qm = *(*int64)(unsafe.Add(a, uint32(ar)+8))
	kA = *(*float64)(unsafe.Add(a, uint32(aS)))
	kB = *(*float64)(unsafe.Add(a, uint32(ar)))
	bf = base.B2i32(qm == 1) & base.F64_eq(kA, kB)
N:
	m.G0 = Q + 32
	io = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+4016)) = uint8(io)
	if bf != 0 {
		goto cr
	}
	bJ = float64(1)
cs:
	*(*float64)(unsafe.Add(a, uint32(c)+4008)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+3944)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+3936)) = bJ
	goto m
aY:
	if aR&255 == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1114]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[629]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[630]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1115]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[627]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1116]))) = c
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[628]))) = d
	qg = *(*int64)(unsafe.Add(a, uint32(b)+3800))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = qg
	qh = *(*int64)(unsafe.Add(a, uint32(b)+3792))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = qh
	ik = Fn2518(m, b+1560)
	a = m.M
	if ik != 0 {
		goto ae
	}
	goto o
cq:
	dx = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	dy = base.I32_wrap_i64(fg)
	if dy&-129 != 67 {
		goto ct
	}
	if dx&-129 == 67 {
		qn = *(*int64)(unsafe.Add(a, uint32(aS)+8))
		*(*int64)(unsafe.Add(a, uint32(Q)+24)) = qn
		qo = *(*int64)(unsafe.Add(a, uint32(aS)))
		*(*int64)(unsafe.Add(a, uint32(Q)+16)) = qo
		qp = *(*int64)(unsafe.Add(a, uint32(ar)))
		*(*int64)(unsafe.Add(a, uint32(Q))) = qp
		qq = *(*int64)(unsafe.Add(a, uint32(ar)+8))
		*(*int64)(unsafe.Add(a, uint32(Q)+8)) = qq
		in = Fn2625(m, Q+16, Q)
		a = m.M
		bf = in
		goto N
	}
ct:
	if dy != dx {
		bf = 0
		goto N
	}
	kC = *(*float64)(unsafe.Add(a, uint32(aS)))
	kD = *(*float64)(unsafe.Add(a, uint32(ar)))
	bf = base.B2i32(base.I32_trunc_sat_f64_u(kC) == base.I32_trunc_sat_f64_u(kD))
	goto N
cr:
	bJ = float64(0)
	goto cs
n:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[629]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1114]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[630]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1115]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[627]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1116]))) = c
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[628]))) = d
	qD = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = qD
	qE = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = qE
	qF = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = qF
	qG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = qG
	Fn207(m, b+2816, l1, b+1288, b+1272)
	a = m.M
	is = m.ExcPending
	if is != 0 {
		goto a
	}
	goto ag
aV:
	if bw&255 == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1114]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[629]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[630]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1115]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[627]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1116]))) = c
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[628]))) = d
	qB = *(*int64)(unsafe.Add(a, uint32(b)+3960))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = qB
	qC = *(*int64)(unsafe.Add(a, uint32(b)+3952))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = qC
	ir = Fn2518(m, b+1304)
	a = m.M
	if ir != 0 {
		goto ag
	}
	goto n
aa:
	iL = *(*int32)(unsafe.Add(a, _consts[1119]))
	dL = iL + dK*164 + -164
	dM = b + 2780
	if dM == 0 {
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(dL)+4)) = 3
	*(*int32)(unsafe.Add(a, uint32(dL))) = dM
	as = y
	at = x
	aU = e
	aV = f
	aW = g
	T = c
	aw = d
	dN = 0
	goto Q
aL:
	iK = *(*int32)(unsafe.Add(a, _consts[1117]))
	dK = iK
	goto aa
aJ:
	aT = by << 1
	goto aK
cu:
	base.Wasm_trap_unreachable()
	for {
	}
aR:
	iS = 0
	iT = *(*int32)(unsafe.Add(a, _consts[1117]))
	*(*int32)(unsafe.Add(a, _consts[1117])) = iT + -1
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[629]))) = at
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1114]))) = as
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[630]))) = aU
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1115]))) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[627]))) = aW
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1116]))) = T
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[628]))) = aw
	rf = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = rf
	rg = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = rg
	rh = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	ri = *(*int64)(unsafe.Add(a, uint32(l3)))
	rj = *(*int64)(unsafe.Add(a, _consts[1120]))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = rj
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = ri
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = rh
	rk = *(*int64)(unsafe.Add(a, _consts[1121]))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = rk
	Fn731(m, b+3152, l1, b+744, b+728, b+712)
	a = m.M
	iU = m.ExcPending
	if iU != 0 {
		goto a
	}
	goto b
ab:
	*(*int64)(unsafe.Add(a, uint32(b)+3912)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3904)) = d
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4016)))
	bK = *(*float64)(unsafe.Add(a, uint32(c)+4008))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[467]))) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[468]))) = base.I64_extend_i32_u(bz) & 255
	if 1 < uint32((bz+-1)&255) {
		goto cv
	}
	ek = float64(0)
	bA = base.F64_gt(bK, ek) | base.F64_lt(bK, ek) ^ 1
aw:
	*(*int64)(unsafe.Add(a, uint32(b)+3928)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+3920)) = base.F64_convert_i32_u(bA)
	goto k
aP:
	if bg == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1114]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[629]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[630]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1115]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[627]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1116]))) = c
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[628]))) = d
	rn = *(*int64)(unsafe.Add(a, uint32(b)+3944))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = rn
	ro = *(*int64)(unsafe.Add(a, uint32(b)+3936))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ro
	iW = Fn2518(m, b+136)
	a = m.M
	if iW == 0 {
		goto k
	}
	goto ab
cv:
	if bz&255 == 0 {
		bA = 1
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1114]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[629]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[630]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1115]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[627]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1116]))) = c
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[628]))) = d
	rp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[468])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = rp
	rq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[467])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = rq
	iX = Fn2518(m, b+120)
	a = m.M
	bA = base.B2i32(iX == 0)
	goto aw
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1114]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[629]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[630]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1115]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[627]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1116]))) = c
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[628]))) = d
	ru = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ru
	rv = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = rv
	Fn2643(m, b+3888, b+88, 87856, 1151720)
	a = m.M
	iZ = m.ExcPending
	if iZ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1114]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[629]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[630]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1115]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[627]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1116]))) = c
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[628]))) = d
	rw = *(*int64)(unsafe.Add(a, uint32(b)+3896))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = rw
	rx = *(*int64)(unsafe.Add(a, uint32(b)+3888))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = rx
	Fn2643(m, b+3856, b+72, 91752, 1151792)
	a = m.M
	i0 = m.ExcPending
	if i0 != 0 {
		goto a
	}
	fk = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	*(*int64)(unsafe.Add(a, uint32(b)+3848)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(b)+3856))
	*(*int64)(unsafe.Add(a, uint32(b)+3840)) = fl
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[629]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1114]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[630]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1115]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[627]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1116]))) = c
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[628]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = fk
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = fl
	Fn2643(m, b+3824, b+56, 91768, 1151864)
	a = m.M
	i1 = m.ExcPending
	if i1 != 0 {
		goto a
	}
	fm = *(*int64)(unsafe.Add(a, uint32(b)+3832))
	*(*int64)(unsafe.Add(a, uint32(b)+3816)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(b)+3824))
	*(*int64)(unsafe.Add(a, uint32(b)+3808)) = fn
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[629]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1114]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[630]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1115]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[627]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1116]))) = c
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[628]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = fm
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = fn
	ry = *(*int64)(unsafe.Add(a, uint32(b)+3856))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ry
	rz = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = rz
	rA = *(*int64)(unsafe.Add(a, uint32(b)+3888))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = rA
	rB = *(*int64)(unsafe.Add(a, uint32(b)+3896))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = rB
	Fn1713(m, b+3904, b+40, b+24, b+8)
	a = m.M
	i2 = m.ExcPending
	if i2 != 0 {
		goto a
	}
	goto b
aQ:
	if b5 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1114]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[629]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[630]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1115]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[627]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1116]))) = c
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[628]))) = d
	rs = *(*int64)(unsafe.Add(a, uint32(b)+3928))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = rs
	rt = *(*int64)(unsafe.Add(a, uint32(b)+3920))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = rt
	iY = Fn2518(m, b+104)
	a = m.M
	if iY == 0 {
		goto b
	}
	goto ac
aN:
	dO = int32(rC)
	m.G0 = b
	dP = *(*int32)(unsafe.Add(a, uint32(dO+4)))
	bB = *(*int32)(unsafe.Add(a, uint32(dO)))
	dQ = b + 2780
	dR = *(*int32)(unsafe.Add(a, uint32(bB)+4))
	if dR == 0 {
		goto ax
	}
	if dQ == 0 {
		goto ax
	}
	i4 = *(*int32)(unsafe.Add(a, uint32(bB)))
	if i4 == dQ {
		goto cw
	}
	bC = 0
cx:
	if bC != 0 {
		kI = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[628])))
		i5 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1116])))
		i6 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[627])))
		i7 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1115])))
		i8 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[630])))
		i9 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1114])))
		ja = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[629])))
		b7 = bC
		h = i9
		i = ja
		A = i8
		ax = i7
		ay = i6
		az = i5
		aX = kI
		aY = dP
		goto ay
	}
	Fn21(m, bB, dP)
	a = m.M
	jb = m.ExcPending
	if jb != 0 {
		goto aO
	}
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	base.Wasm_trap_unreachable()
	for {
	}
cw:
	bC = dR
	goto cx
}
