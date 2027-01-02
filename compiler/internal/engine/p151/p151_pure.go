package p151

import (
	base "github.com/rin2yh/goreact/compiler/internal/engine/base"
	_ "github.com/rin2yh/goreact/compiler/internal/engine/p150"
	"math"
	"unsafe"
)

func Fn490(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var bC, b, R, S, bD, bE, bF, bG, bH, T, U, bI, bJ, V, B, C int32
	var p, W, bK, bL, X, bM, Y, bN, Z, aa, ab, bO, bP, bQ, bR, bS int32
	var bT, bU, bV, bW, bX, n, bY, bZ, b0, t, b1, b2, b3, D, ac, e int32
	var b4, b5, ad, b6, b7, b8, b9, u, ca, cb, cc, E, ae, f, cd, ce int32
	var af, cf, cg, ch, v, w, ag, ci, cj, ck, F, x, cl, cm, cn, G int32
	var ah, g, co, cp, ai, cq, cr, cs, H, ct, aj, cu, cv, cw, cx, cy int32
	var ak, cz, cA, cB, cC, cD, cE, al, I, cF, cG, cH, cI, cJ, cK, cL int32
	var cM, cN, cO, q, y, cP, h, am, cQ, cR, cS, cT, cU, cV, cW, cX int32
	var cY, cZ, c0, c1, c2, an, ao, J, ap, aq, c3, K, c4 int32
	var c, d, c5, c6, ar, as, c7, c8, c9, da, L, db, at, au, av, i int64
	var dc, dd, de, df, aw, dg, ax, ay, dh, di, dj, az, dk, aA, dl, dm int64
	var aB, dn, do, dp, dq, dr, ds, dt, du, dv, dw, dx, dy, dz, aC, dA int64
	var N, dB, dC, dD, aD, dE, dF, dG, dH, dI, aE, dJ, dK, dL, dM, dN int64
	var dO, dP, dQ, aF, dR, aG, dS, dT, aH, dU, dV, dW, dX, dY, dZ, d0 int64
	var d1, d2, d3, r, aI, d4, d5, aJ, aK, z, A, aL, aM, d6, d7, d8 int64
	var d9, aN, aO, ea, eb, ec, ed, ee, ef, aP, aQ, eg, eh, aR, ei, ej int64
	var aS, ek, el, aT, aU, aV, j, em, en, o, eo, ep, eq, er, es, et int64
	var eu, aW, aX, aY, aZ, a0, a1, ev, ew, ex, ey, ez, eA, eB, eC, a2 int64
	var eD, eE, eF, eG, eH, a3, eI, eJ, eK, eL, eM, a4, a5, a6, k, eN int64
	var eO, eP, eQ, a7, a8, eR, eS, eT, eU, eV, a9, ba, bb, eW, eX, eY int64
	var eZ, e0, e1, bc, e2, e3, e4, e5, e6, e7, e8, e9, bd, be, bf, bg int64
	var bh, O, P, bi, bj, fa, fb, bk, bl, bm, bn, l, fc, fd, fe, ff int64
	var fg, bo, bp, bq, fh, fi, fj, fk, br, bs, fl, fm, fn, Q, bt, fo float64
	var fp, fq, fr, fs, bu, bv, ft, fu, bw, bx, by, bz, fv, fw, fx, bA float64
	var bB, s float64
	_, _, _, _, _ = bH, bJ, bK, bU, cY
	bC = m.G0
	b = bC - 4640
	m.G0 = b
	R = -1
	c = 0
	S = 0
x:
	if R == 1 {
		ab = S
		goto l
	}
	if 33030144 <= uint32(b+2528) {
		goto m
	}
	bD = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(bD-(b+2528)) < 131073 {
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = c
	Fn8678(m, b+2528)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
m:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = c
	c5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = c6
	Fn10157(m, b+2496, b+1312, 3152, 5575992)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	ar = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = ar
	as = 4683504468686274560
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = c
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = c8
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = ar
	Fn9888(m, b+2512, b+1296, b+1280)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	bH = 0
	T = *(*int32)(unsafe.Add(a, _consts[2]))
	U = T + 1
	*(*int32)(unsafe.Add(a, _consts[2])) = U
	bI = *(*int32)(unsafe.Add(a, _consts[3]))
	if T < bI {
		Y = U
		goto n
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = c
	bJ = 0
	V = *(*int32)(unsafe.Add(a, _consts[2]))
	B = *(*int32)(unsafe.Add(a, _consts[3]))
	if V <= B {
		W = B
		goto y
	}
	C = B
z:
	if C != 0 {
		goto A
	}
	p = 8
B:
	if p < V {
		C = p
		goto z
	}
	*(*int32)(unsafe.Add(a, _consts[3])) = p
	W = p
y:
	bK = 0
	bL = *(*int32)(unsafe.Add(a, _consts[4]))
	X = Fn8674(m, bL, W*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[4])) = X
	if X != 0 {
		goto C
	}
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
D:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	goto D
c:
	goto E
a:
	c2 = int32(m.ExcTag)
	fe = int64(m.ExcVals[0])
	m.ExcPending = 0
	if c2 == 0 {
		goto F
	}
	m.ExcPending = 1
G:
	return
l:
	if ab != 0 {
		goto H
	}
	bO = *(*int32)(unsafe.Add(a, uint32(b)+2520))
	if bO != 72 {
		goto I
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = 1
	bP = *(*int32)(unsafe.Add(a, _consts[5]))
	fg = *(*float64)(unsafe.Add(a, uint32(b)+2512))
	bQ = *(*int32)(unsafe.Add(a, uint32(bP+base.I32_trunc_sat_f64_u(fg))))
	bo = base.F64_convert_i32_u(bQ)
	*(*float64)(unsafe.Add(a, uint32(b)+2496)) = bo
	bq = bo
J:
	if base.F64_ne(bq, float64(2)) != 0 {
		goto e
	}
K:
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = d3
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = r
	aI = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = aI
	H = base.I32_wrap_i64(aI)
	if uint32(H+-80) < 12 {
		A = r
		goto f
	}
	if H == 72 {
		A = r
		goto f
	}
	if H == 195 {
		A = r
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = c
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = d5
	Fn9115(m, b+2128, b+736)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = aK
	Fn10116(m, b+720)
	a = m.M
	fu = *(*float64)(unsafe.Add(a, uint32(b)+2496))
	aj = base.I32_trunc_sat_f64_u(fu)
	z = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	cu = base.B2i32(z&4294967295 != 0)
	if z&4294967295 != 0 {
		goto o
	}
	if aj != 0 {
		goto o
	}
	A = z
f:
	aL = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = aL
	aM = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = c
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = d7
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = aL
	Fn9878(m, b+2448, b+672, b+656)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = d9
	aN = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = aN
	aO = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = c
	ea = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = eb
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = aN
	Fn9878(m, b+2080, b+640, b+624)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	ec = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = ed
	ak = 0
	aR = A
L:
	if aR != 0 {
		goto M
	}
	if ak == 0 {
		goto N
	}
M:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = c
	Fn10117(m)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = c
	ei = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = ej
	Fn9116(m, b+2048, b+608)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
N:
	aS = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	if 1 < uint64(aS+-1) {
		goto O
	}
	bw = *(*float64)(unsafe.Add(a, uint32(b)+2432))
	bx = float64(0)
	if base.F64_gt(bw, bx)|base.F64_lt(bw, bx) != 1 {
		goto g
	}
P:
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = o
	eo = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ep
	Fn9068(m, b+2416, b+576, b+560, b+544)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	eq = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	if eq&4294967167 != 67 {
		goto Q
	}
	er = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = er
	es = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = es
R:
	aW = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = aX
	aY = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = aY
	aZ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = c
	Fn10143(m, b+1904, 3, b+1856)
	a = m.M
	by = *(*float64)(unsafe.Add(a, uint32(b)+1904))
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	bz = *(*float64)(unsafe.Add(a, uint32(b)+2432))
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	if a1 != 1 {
		goto S
	}
	if a0 != 1 {
		goto b
	}
	if base.F64_ne(by, bz) != 0 {
		goto b
	}
h:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = 0
	a2 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = a2
	eD = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	if eD != a2 {
		goto T
	}
	fv = *(*float64)(unsafe.Add(a, uint32(b)+2416))
	if base.F64_lt(fv, float64(0)) == 0 {
		goto p
	}
i:
	a4 = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = a4
	a5 = 4680768883756367872
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = a5
	a6 = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = a6
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = k
	Fn9118(m, b+1760, b+224, b+208, b+192, b+176)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = c
	eN = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = eO
	Fn10015(m, b+160)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	goto c
n:
	bN = *(*int32)(unsafe.Add(a, _consts[4]))
	Z = bN + Y*164 + -164
	aa = b + 1332
	if aa == 0 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(Z))) = aa
	ab = 0
	goto l
C:
	bM = *(*int32)(unsafe.Add(a, _consts[2]))
	Y = bM
	goto n
A:
	p = C << 1
	goto B
U:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bl = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = bl
	bm = 4680768883756367872
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = bm
	bn = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = bn
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = l
	Fn9118(m, b+1840, b+144, b+128, b+112, b+96)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = c
	fc = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = fd
	Fn10015(m, b+80)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	goto c
d:
	bk = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bk
	*(*int64)(unsafe.Add(a, uint32(l0))) = bk
	m.G0 = b + 4640
	return
H:
	bU = 0
	bV = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = bV + -1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = c
	de = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = de
	df = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = df
	Fn10157(m, b+1544, b+1264, 710344, 5576208)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	aw = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = aw
	dg = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = dg
	if base.I32_wrap_i64(aw) != 72 {
		goto V
	}
	bX = 0
	n = *(*int32)(unsafe.Add(a, _consts[5]))
	fh = *(*float64)(unsafe.Add(a, uint32(b)+2496))
	bY = *(*int32)(unsafe.Add(a, uint32(n+base.I32_trunc_sat_f64_u(fh))+12))
	if bY == bX {
		goto W
	}
	ax = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = ay
	Fn10157(m, b+2384, b+1104, 111680, 5576280)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = c
	dh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = di
	Fn10157(m, b+1528, b+1088, 3152, 5576352)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = c
	dj = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	fi = *(*float64)(unsafe.Add(a, uint32(b)+1528))
	t = n + l1
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(t)+16)))
	az = int64(*(*uint8)(unsafe.Add(a, uint32(t)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = az
	fj = *(*float64)(unsafe.Add(a, uint32(t)+8))
	fk = *(*float64)(unsafe.Add(a, uint32(t)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+2336)) = fk
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = az
	dk = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = dk
	Fn10157(m, b+2320, b+1072, 721672, 5576424)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	aA = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	if 1 < uint64(aA+-1) {
		goto X
	}
	br = *(*float64)(unsafe.Add(a, uint32(b)+2320))
	bs = float64(0)
	D = base.F64_gt(br, bs) | base.F64_lt(br, bs) ^ 1
q:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = c
	ac = 5
	Fn9120(m, b+2304, ac)
	a = m.M
	fl = *(*float64)(unsafe.Add(a, uint32(b)+2304))
	e = n + base.I32_trunc_sat_f64_u(fl)
	*(*uint8)(unsafe.Add(a, uint32(e)+19)) = uint8(b1)
	b4 = 50115
	*(*uint16)(unsafe.Add(a, uint32(e)+16)) = uint16(b4)
	*(*uint8)(unsafe.Add(a, uint32(e)+18)) = uint8(dj)
	b5 = 2
	*(*uint8)(unsafe.Add(a, uint32(e)+20)) = uint8(b5)
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = 4694449144868110336
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 4694691106145697792
	*(*float64)(unsafe.Add(a, uint32(e)+40)) = fi
	*(*float64)(unsafe.Add(a, uint32(e)+48)) = fj
	*(*float64)(unsafe.Add(a, uint32(e)+56)) = base.F64_convert_i32_u(D)
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(ac)
	ad = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[8])))
	if ad != 0 {
		goto Y
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = c
	b6 = Fn10115(m, 752208)
	a = m.M
	aB = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = aB
	*(*float64)(unsafe.Add(a, uint32(b)+1512)) = base.F64_convert_i32_u(b6)
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = c
	dn = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = dp
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = aB
	Fn9394(m, b+1496, b+1040, 2496912, b+1024)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
Z:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = c
	dq = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = dv
	Fn9870(m, b+1480, b+1008, b+992, b+976)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	goto d
e:
	at = 6
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = at
	au = 4680768883756367872
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = au
	av = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = av
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = i
	Fn9118(m, b+2208, b+816, b+800, b+784, b+768)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = c
	dc = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = dd
	Fn10015(m, b+752)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	goto c
aa:
	if base.I32_wrap_i64(L) != 1 {
		goto e
	}
	if base.I32_trunc_sat_f64_u(bp) == 2 {
		goto K
	}
	goto e
I:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = c
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = da
	Fn9872(m, b+2224, b+832)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = L
	db = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = db
	bp = *(*float64)(unsafe.Add(a, uint32(b)+2496))
	if L != 1 {
		goto aa
	}
	bq = bp
	goto J
V:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = c
	dM = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = dN
	Fn10157(m, b+2304, b+1248, 111680, 6302112)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = c
	dO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = dP
	Fn10157(m, b+1384, b+1232, 3152, 6302184)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = c
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	fq = *(*float64)(unsafe.Add(a, uint32(b)+1384))
	F = *(*int32)(unsafe.Add(a, _consts[5]))
	x = F + l1
	aF = int64(*(*uint8)(unsafe.Add(a, uint32(x)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = aF
	fr = *(*float64)(unsafe.Add(a, uint32(x)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+2288)) = fr
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(x)+16)))
	fs = *(*float64)(unsafe.Add(a, uint32(x)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = aF
	dR = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = dR
	Fn10157(m, b+2272, b+1216, 721672, 6302256)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	aG = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	if 1 < uint64(aG+-1) {
		goto ab
	}
	bu = *(*float64)(unsafe.Add(a, uint32(b)+2272))
	bv = float64(0)
	G = base.F64_gt(bu, bv) | base.F64_lt(bu, bv) ^ 1
r:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = c
	ah = 5
	Fn9120(m, b+2256, ah)
	a = m.M
	ft = *(*float64)(unsafe.Add(a, uint32(b)+2256))
	g = F + base.I32_trunc_sat_f64_u(ft)
	*(*uint8)(unsafe.Add(a, uint32(g)+19)) = uint8(cl)
	co = 50115
	*(*uint16)(unsafe.Add(a, uint32(g)+16)) = uint16(co)
	*(*uint8)(unsafe.Add(a, uint32(g)+18)) = uint8(dQ)
	cp = 2
	*(*uint8)(unsafe.Add(a, uint32(g)+20)) = uint8(cp)
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = 4694449144868110336
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = 4694691106145697792
	*(*float64)(unsafe.Add(a, uint32(g)+40)) = fq
	*(*float64)(unsafe.Add(a, uint32(g)+48)) = fs
	*(*float64)(unsafe.Add(a, uint32(g)+56)) = base.F64_convert_i32_u(G)
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(ah)
	ai = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[9])))
	if ai != 0 {
		goto ac
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = c
	cq = Fn10115(m, 907656)
	a = m.M
	aH = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = aH
	*(*float64)(unsafe.Add(a, uint32(b)+1368)) = base.F64_convert_i32_u(cq)
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = c
	dU = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = dW
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = aH
	Fn9394(m, b+1352, b+1184, 5576640, b+1168)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
ad:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = c
	dX = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = d2
	Fn9870(m, b+1336, b+1152, b+1136, b+1120)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	goto d
W:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = c
	dw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = dx
	Fn10157(m, b+2400, b+960, 3152, 5576496)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	dy = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = dz
	u = n + l1
	aC = int64(*(*uint8)(unsafe.Add(a, uint32(u)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = aC
	fm = *(*float64)(unsafe.Add(a, uint32(u)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+2352)) = fm
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = c
	fn = *(*float64)(unsafe.Add(a, uint32(u)+8))
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(u)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = aC
	dA = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = dA
	Fn10157(m, b+1464, b+944, 721672, 5576568)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	Q = *(*float64)(unsafe.Add(a, uint32(b)+1464))
	N = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = N
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = Q
	if 1 < uint64(N+-1) {
		goto ae
	}
	bt = float64(0)
	E = base.F64_gt(Q, bt) | base.F64_lt(Q, bt) ^ 1
s:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = c
	ae = 5
	Fn9120(m, b+2336, ae)
	a = m.M
	fo = *(*float64)(unsafe.Add(a, uint32(b)+2336))
	f = n + base.I32_trunc_sat_f64_u(fo)
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = 4694449144868110336
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 4694691106145697792
	cd = 50115
	*(*uint16)(unsafe.Add(a, uint32(f)+16)) = uint16(cd)
	fp = *(*float64)(unsafe.Add(a, uint32(b)+2384))
	*(*float64)(unsafe.Add(a, uint32(f)+40)) = fp
	dD = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*uint8)(unsafe.Add(a, uint32(f)+19)) = uint8(ca)
	*(*uint8)(unsafe.Add(a, uint32(f)+18)) = uint8(dD)
	ce = 2
	*(*uint8)(unsafe.Add(a, uint32(f)+20)) = uint8(ce)
	*(*float64)(unsafe.Add(a, uint32(f)+48)) = fn
	*(*float64)(unsafe.Add(a, uint32(f)+56)) = base.F64_convert_i32_u(E)
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(ae)
	af = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[12])))
	if af != 0 {
		goto af
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = c
	cf = Fn10115(m, 752264)
	a = m.M
	aD = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = aD
	*(*float64)(unsafe.Add(a, uint32(b)+1448)) = base.F64_convert_i32_u(cf)
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = c
	dE = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = dG
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = aD
	Fn9394(m, b+1432, b+912, 2496984, b+896)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
ag:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = c
	ch = int32(*(*uint8)(unsafe.Add(a, _consts[13])))
	v = Fn10049(m, ch, 72)
	a = m.M
	w = n + v
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = v + 16
	ag = 0
	*(*int32)(unsafe.Add(a, uint32(w))) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = c
	dH = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = dI
	Fn10109(m, v, ag, b+880)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w))) = 1
	aE = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = c
	*(*float64)(unsafe.Add(a, uint32(b)+1400)) = base.F64_convert_i32_u(v)
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = dL
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = aE
	Fn9301(m, b+1416, b+864, b+848)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	goto d
X:
	if base.B2i32(aA == 0) != 0 {
		D = 1
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = c
	dl = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = dm
	b3 = Fn10003(m, b+1056)
	a = m.M
	D = base.B2i32(b3 == 0)
	goto q
Y:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(ad)
	goto Z
ae:
	if base.B2i32(N == 0) != 0 {
		E = 1
		goto s
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = c
	dB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = dC
	cc = Fn10003(m, b+928)
	a = m.M
	E = base.B2i32(cc == 0)
	goto s
af:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(af)
	goto ag
ab:
	if base.B2i32(aG == 0) != 0 {
		G = 1
		goto r
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = c
	dS = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = dT
	cn = Fn10003(m, b+1200)
	a = m.M
	G = base.B2i32(cn == 0)
	goto r
ac:
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(ai)
	goto ad
o:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = c
	ee = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = ef
	Fn9207(m, b+2112, b+704)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	aP = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = c
	eg = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = eh
	Fn9207(m, b+2432, b+688)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	ak = cu&base.B2i32(aj == 0) ^ 1
	aR = z
	goto L
g:
	aT = 6
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = aT
	aU = 4680768883756367872
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = aU
	aV = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = aV
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = j
	Fn9118(m, b+2032, b+64, b+48, b+32, b+16)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = c
	em = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = em
	en = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b))) = en
	Fn10015(m, b)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	goto c
O:
	if aS == 0 {
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = c
	ek = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = el
	cA = Fn10003(m, b+592)
	a = m.M
	if cA != 0 {
		goto P
	}
	goto g
Q:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = c
	et = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = eu
	Fn9072(m, b+1920, b+528)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	goto R
S:
	al = base.I32_wrap_i64(a0)
	I = base.I32_wrap_i64(a1)
	if I&-129 != 67 {
		goto ah
	}
	if al&-129 == 67 {
		goto ai
	}
ah:
	if I != al {
		goto b
	}
	if I != 4 {
		goto aj
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = c
	ev = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ey
	cF = Fn10146(m, b+512, b+496)
	a = m.M
	if cF != 0 {
		goto b
	}
	goto h
aj:
	if base.I32_trunc_sat_f64_u(by) != base.I32_trunc_sat_f64_u(bz) {
		goto b
	}
	goto h
ai:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = c
	ez = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = eC
	cG = Fn10130(m, b+480, b+464)
	a = m.M
	if cG != 0 {
		goto h
	}
	goto b
t:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = c
	eP = *(*int64)(unsafe.Add(a, _consts[14]))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = eP
	eQ = *(*int64)(unsafe.Add(a, _consts[15]))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = eQ
	Fn10157(m, b+1680, b+384, 751616, 5576064)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = a7
	eR = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	if eR&4294967167 != 67 {
		goto ak
	}
	eS = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = eT
al:
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = ba
	bb = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = 4694707530100637696
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = 4672774884466622464
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = c
	Fn10143(m, b+2400, 3, b+1616)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = c
	eW = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = eX
	q = b + 1600
	y = b + 352
	cP = m.G0
	h = cP - 48
	m.G0 = h
	am = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if am == 6 {
		goto am
	}
	if am != 33 {
		goto an
	}
	eY = *(*int64)(unsafe.Add(a, uint32(y)+8))
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(y)))
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = eZ
	Fn8721(m, h+32, h+16)
	a = m.M
	e0 = *(*int64)(unsafe.Add(a, uint32(h)+40))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(h)+32))
	*(*int64)(unsafe.Add(a, uint32(h))) = e1
	Fn8779(m, q, h)
	a = m.M
u:
	m.G0 = h + 48
	bc = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	if 1 < uint64(bc+-1) {
		goto ao
	}
	bA = *(*float64)(unsafe.Add(a, uint32(b)+1600))
	bB = float64(0)
	if base.F64_gt(bA, bB)|base.F64_lt(bA, bB) != 1 {
		goto j
	}
ap:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = c
	Fn9120(m, b+2384, 4)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = c
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = e5
	Fn10157(m, b+2368, b+320, 376, 5576136)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = c
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = e9
	Fn9306(m, b+1584, b+304, b+288)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	s = *(*float64)(unsafe.Add(a, uint32(b)+2400))
	bd = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	be = bd + -1
	if 3 < uint64(be) {
		goto k
	}
	switch base.I32_wrap_i64(be) {
	default:
	case 1, 2:
		goto k
	case 3:
		goto aq
	}
	bf = base.I64_reinterpret_f64(s)
	if 18444492273895866367 < uint64(bf) {
		goto ar
	}
	bg = bf
as:
	O = c
	P = bg
v:
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = O
	bi = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bj
	fa = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = fb
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bi
	Fn9895(m, b+1560, b+272, b+256, b+240, 1, b+1576)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	cY = 0
	cZ = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = cZ + -1
	goto d
p:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = 4638707616191610880
	a3 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = a3
	eI = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	if eI != a3 {
		goto at
	}
	fw = *(*float64)(unsafe.Add(a, uint32(b)+2416))
	if base.F64_gt(fw, float64(128)) != 0 {
		goto i
	}
	goto t
T:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = c
	eE = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = eH
	cH = Fn10149(m, b+448, b+432)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	if cH == -1 {
		goto i
	}
	goto p
at:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = c
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = eM
	cJ = Fn10149(m, b+416, b+400)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	if cJ != 1 {
		goto t
	}
	goto i
ak:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = c
	eU = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = eV
	Fn9072(m, b+1664, b+368)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	goto al
am:
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = 2
	cQ = *(*int32)(unsafe.Add(a, _consts[5]))
	fx = *(*float64)(unsafe.Add(a, uint32(y)))
	cR = *(*int32)(unsafe.Add(a, uint32(cQ+base.I32_trunc_sat_f64_u(fx))))
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(cR)+uint32(_consts[18]))))
	*(*float64)(unsafe.Add(a, uint32(q))) = base.F64_convert_i32_u(int32(uint32(cS)>>4) & 1)
	goto u
an:
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(q))) = 0
	goto u
j:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = c
	Fn10017(m, 42, 243456)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	goto c
ao:
	if bc == 0 {
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = c
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = e3
	cT = Fn10003(m, b+336)
	a = m.M
	if cT != 0 {
		goto ap
	}
	goto j
k:
	O = c
	P = bd<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(s)) | -2251799813685248
	goto v
aq:
	if base.F64_ge(s, float64(0)) == 0 {
		goto au
	}
	if base.F64_lt(s, float64(4.294967296e+09)) != 0 {
		goto k
	}
au:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = c
	bh = Fn9997(m, s)
	a = m.M
	O = bh
	P = bh
	goto v
ar:
	bg = 9221120237041090560
	goto as
F:
	an = int32(fe)
	m.G0 = b
	ao = *(*int32)(unsafe.Add(a, uint32(an+4)))
	J = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = b + 1332
	aq = *(*int32)(unsafe.Add(a, uint32(J)+4))
	if aq == 0 {
		goto w
	}
	if ap == 0 {
		goto w
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(J)))
	if c3 == ap {
		goto av
	}
	K = 0
aw:
	if K != 0 {
		ff = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
		R = K
		c = ff
		S = ao
		goto x
	}
	Fn66(m, J, ao)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto G
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	base.Wasm_trap_unreachable()
	for {
	}
av:
	K = aq
	goto aw
}
func Fn2612(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var A, bc, b, d, t, T, U, e, f, u, v, w, x, V, W, X int32
	var Y, Z, aa, bd, L, be, ab, ac, bf, bg, H, bh, bi, ad, bj, bk int32
	var bl, y, z, l, bm, bn, ae, bo, bp, bq, br, bs, af, bt, bu, bv int32
	var bw, B, bx, by, bz, bA, bB, bC, bD, bE, ag, ah, ai, aj, bF, bG int32
	var ak, N, O, F, al, bH, bI, am, bJ, an, bK, ao, ap, n, o, p int32
	var k, i, g, q, aq, bL, ar, I, bM, as, bN, bO, bP, bQ, bR, bS int32
	var bT, bU, bV, bW, J, bX, at, bY, bZ, b0, b1, b2, b3, b4, au, av int32
	var b5, b6, aw, b7, ax, ay, P, az, aA, b8, Q, b9, ca, cb, cc, cd int32
	var ce, cf, cg, R, ch, aB, aC, ci, aD, aE, aF, G, cj, aG, ck, aH int32
	var aI, cl, cm int32
	var C, c, D, cn, co, cp, cq, cr, cs, j, ct, cu, cv, S, aJ, cw int64
	var cx, aK, cy, cz, aL, cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK int64
	var cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX, aM, cY, aN int64
	var aO, cZ, c0, c1, c2, aP, c3, c4, aQ, c5, c6, c7, aR, c8, aS, aT int64
	var c9, da, db, dc, dd, de, df, dg, dh, di, r, dj, dk, aU, dl, dm int64
	var aV, dn, do, dp, dq, dr, ds, dt, du, dv, dw, dx, dy, dz, dA, dB int64
	var dC, dD, dE, dF, dG, dH, dI, dJ, dK, dL, dM, dN, dO, dP, dQ, dR int64
	var dS, dT, dU, dV, dW, aW, dX, dY, dZ, aX, K, d0, d1, d2, d3, d4 int64
	var d5, d6, d7, d8, d9, ea, eb, ec, ed, ee, ef, eg, eh, aY, aZ, ei int64
	var ej, ek, el, em, en, a0 int64
	var E, h, eo, a1, a2, ep, a3, a4, eq, a5, a6, er, es, s, a7, a8 float64
	var a9, et, ba, eu, ev, ew, ex, bb float64
	_, _, _, _, _ = bi, bG, bH, bU, b2
	A = 0
	bc = m.G0
	b = bc - 1280
	m.G0 = b
	d = l1 + 140
	t = l1 + 64
	T = -1
	U = A
	e = A
	f = A
	u = A
	v = A
	w = A
	x = A
	C = 0
	E = float64(0)
	V = A
x:
	if T == 1 {
		n = U
		o = e
		p = f
		k = u
		i = v
		g = w
		q = x
		r = C
		s = E
		aq = V
		goto f
	}
	c = 0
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
	W = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	if W != 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1232)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1236)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1240)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+1244)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+1248)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+1252)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = C
	*(*float64)(unsafe.Add(a, uint32(b)+1264)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+1276)) = d
	X = 0
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+132))
	if X < Y {
		goto z
	}
	Z = 4
A:
	aa = Fn10106(m, X, Z)
	a = m.M
	bd = *(*int32)(unsafe.Add(a, uint32(l1)+132))
	if bd < 1 {
		goto B
	}
	L = 0
C:
	be = *(*int32)(unsafe.Add(a, uint32(l1)+128))
	D = *(*int64)(unsafe.Add(a, uint32(l1+168+be+L<<3)))
	if 18444492273895866367 < uint64(D) {
		goto D
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = D
g:
	*(*int32)(unsafe.Add(a, uint32(b)+1232)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1236)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1240)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+1244)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+1248)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+1252)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = C
	*(*float64)(unsafe.Add(a, uint32(b)+1264)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+1276)) = d
	cn = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = co
	Fn10120(m, b+992, aa, b+424)
	a = m.M
	ac = L + 1
	bf = *(*int32)(unsafe.Add(a, uint32(l1)+132))
	if ac < bf {
		L = ac
		goto C
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b)+1232)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1236)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1240)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+1244)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+1248)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+1252)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = C
	*(*float64)(unsafe.Add(a, uint32(b)+1264)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+1276)) = d
	ee = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = ef
	b6 = *(*int32)(unsafe.Add(a, uint32(l1)+124))
	aw = Fn10114(m, b6, 2)
	a = m.M
	aY = 37
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = aY
	R = *(*int32)(unsafe.Add(a, _consts[5]))
	ch = *(*int32)(unsafe.Add(a, uint32(R+aw)))
	aB = *(*int32)(unsafe.Add(a, uint32(R+ch)))
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = base.F64_convert_i32_u(aB)
	aC = R + aB
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(aC)+64)))
	ex = *(*float64)(unsafe.Add(a, uint32(aC)+56))
	*(*float64)(unsafe.Add(a, uint32(l1)+64)) = ex
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+1200)) = base.F64_convert_i32_u(aa)
	aD = d
	aE = 1
	aF = ci
	aZ = aY
	bb = base.F64_convert_i32_u(aw)
E:
	*(*int32)(unsafe.Add(a, uint32(aD))) = aE
	*(*int64)(unsafe.Add(a, uint32(l1)+192)) = aZ
	*(*float64)(unsafe.Add(a, uint32(l1)+184)) = bb
	*(*int64)(unsafe.Add(a, uint32(l1)+72)) = base.I64_extend_i32_u(aF) & 255
	ei = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(l1)+168)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(l1)+176)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(l1)+208)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(l1)+200)) = el
	G = *(*int32)(unsafe.Add(a, uint32(l1)+116))
	if G == 0 {
		goto c
	}
	cj = 0
	aG = *(*int32)(unsafe.Add(a, _consts[19]))
	if aG == cj {
		goto c
	}
	if uint32(G) < uint32(aG) {
		goto F
	}
	ck = *(*int32)(unsafe.Add(a, _consts[20]))
	aH = int32(uint32(G) >> 5)
	aI = ck + aH&134217472 + aH&224
	em = *(*int64)(unsafe.Add(a, uint32(aI)))
	en = *(*int64)(unsafe.Add(a, uint32(aI)+16))
	if em&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(G)>>4)))%64))&(en^-1) == 0 {
		goto c
	}
F:
	cl = *(*int32)(unsafe.Add(a, _consts[21]))
	cm = 1
	*(*uint8)(unsafe.Add(a, uint32(cl+int32(uint32(G)>>9)))) = uint8(cm)
c:
	a0 = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a0
	*(*int64)(unsafe.Add(a, uint32(l0))) = a0
h:
	m.G0 = b + 1280
	return
a:
	b7 = int32(m.ExcTag)
	eg = int64(m.ExcVals[0])
	m.ExcPending = 0
	if b7 == 0 {
		goto G
	}
	m.ExcPending = 1
H:
	return
b:
	base.Wasm_trap_unreachable()
	for {
	}
f:
	if aq != 0 {
		goto I
	}
	bL = *(*int32)(unsafe.Add(a, uint32(k)))
	ar = g + bL
	I = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+32)))
	a7 = *(*float64)(unsafe.Add(a, uint32(ar)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = base.I64_extend_i32_u(I)
	if I == 0 {
		goto J
	}
	if I != 7 {
		goto i
	}
	if base.I32_trunc_sat_f64_u(a7) != 0 {
		goto i
	}
J:
	*(*int32)(unsafe.Add(a, uint32(b)+1236)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+1232)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+1240)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+1244)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1248)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1252)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = r
	*(*float64)(unsafe.Add(a, uint32(b)+1264)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+1276)) = n
	Fn10017(m, 42, 97192)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	goto b
y:
	cp = *(*int64)(unsafe.Add(a, uint32(l1)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(l1)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(l1)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(l1)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = cs
	j = *(*int64)(unsafe.Add(a, uint32(l1)+192))
	h = *(*float64)(unsafe.Add(a, uint32(l1)+184))
	switch W + -1 {
	case 0:
		goto K
	case 1:
		goto L
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1236)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1232)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1240)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+1244)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+1248)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+1252)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = j
	*(*float64)(unsafe.Add(a, uint32(b)+1264)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+1276)) = d
	bg = m.G0
	H = bg - 16
	m.G0 = H
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = 33554495
	*(*int32)(unsafe.Add(a, uint32(H))) = 33554836
	bh = *(*int32)(unsafe.Add(a, _consts[22]))
	bi = Fn9991(m, bh, 33554854, H)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
z:
	Z = Y
	goto A
D:
	if D&4398046511104 != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+1236)) = f
		*(*int32)(unsafe.Add(a, uint32(b)+1232)) = e
		*(*int32)(unsafe.Add(a, uint32(b)+1240)) = u
		*(*int32)(unsafe.Add(a, uint32(b)+1244)) = v
		*(*int32)(unsafe.Add(a, uint32(b)+1248)) = w
		*(*int32)(unsafe.Add(a, uint32(b)+1252)) = x
		*(*int64)(unsafe.Add(a, uint32(b)+1256)) = C
		*(*float64)(unsafe.Add(a, uint32(b)+1264)) = E
		*(*int32)(unsafe.Add(a, uint32(b)+1276)) = d
		ab = b + 1008
		*(*int64)(unsafe.Add(a, uint32(ab)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ab))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(D)), float64(2.251799813685248e+15))
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = int64(uint64(D)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = base.F64_convert_i32_u(base.I32_wrap_i64(D))
	goto g
j:
	bE = 0
	*(*uint8)(unsafe.Add(a, uint32(l)+16)) = uint8(bE)
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 0
	ag = *(*int32)(unsafe.Add(a, _consts[2]))
	ah = ag + 1
	*(*int32)(unsafe.Add(a, _consts[2])) = ah
	ai = l + 16
	aj = l + 8
	bF = *(*int32)(unsafe.Add(a, _consts[3]))
	if ag < bF {
		an = ah
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1236)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+1232)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+1240)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+1244)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+1248)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+1252)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = j
	*(*float64)(unsafe.Add(a, uint32(b)+1264)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+1276)) = d
	bG = 0
	ak = *(*int32)(unsafe.Add(a, _consts[2]))
	N = *(*int32)(unsafe.Add(a, _consts[3]))
	if ak <= N {
		al = N
		goto M
	}
	O = N
N:
	if O != 0 {
		goto O
	}
	F = 8
P:
	if F < ak {
		O = F
		goto N
	}
	*(*int32)(unsafe.Add(a, _consts[3])) = F
	al = F
M:
	bH = 0
	bI = *(*int32)(unsafe.Add(a, _consts[4]))
	am = Fn8674(m, bI, al*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[4])) = am
	if am != 0 {
		goto Q
	}
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	dh = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(l0))) = di
	goto h
m:
	df = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = dg
	goto l
d:
	*(*int32)(unsafe.Add(a, uint32(b)+1236)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1232)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1240)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+1244)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+1248)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+1252)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = j
	*(*float64)(unsafe.Add(a, uint32(b)+1264)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+1276)) = d
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = de
	Fn9870(m, b+1120, b+472, b+456, b+440)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	goto m
L:
	af = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+140)) = af
	bt = *(*int32)(unsafe.Add(a, uint32(l1)+144))
	if bt == af {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+144)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+1232)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1236)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1240)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+1244)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+1248)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+1252)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = j
	*(*float64)(unsafe.Add(a, uint32(b)+1264)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+1276)) = d
	cW = *(*int64)(unsafe.Add(a, uint32(l1)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(l1)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = cX
	Fn10015(m, b+840)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	goto b
K:
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+140)) = ad
	bj = *(*int32)(unsafe.Add(a, uint32(l1)+144))
	if bj == ad {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+144)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+1232)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1236)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1240)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+1244)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+1248)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = j
	*(*float64)(unsafe.Add(a, uint32(b)+1264)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+1276)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1252)) = t
	ct = *(*int64)(unsafe.Add(a, uint32(t)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(t)))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = cu
	Fn10015(m, b+696)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	goto b
S:
	cv = *(*int64)(unsafe.Add(a, uint32(t)))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = cv
	bl = 0
	*(*int32)(unsafe.Add(a, _consts[23])) = bl
	S = *(*int64)(unsafe.Add(a, uint32(t)+8))
	y = *(*int32)(unsafe.Add(a, _consts[5]))
	z = base.I32_trunc_sat_f64_u(h)
	l = y + z
	eo = *(*float64)(unsafe.Add(a, uint32(b)+1184))
	*(*float64)(unsafe.Add(a, uint32(l)+24)) = eo
	*(*uint8)(unsafe.Add(a, uint32(l)+32)) = uint8(S)
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = S
	if uint32(base.I32_wrap_i64(S)) < 3 {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1236)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1232)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1240)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+1244)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+1248)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+1252)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = j
	*(*float64)(unsafe.Add(a, uint32(b)+1264)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+1276)) = d
	Fn10056(m, z)
	a = m.M
T:
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	if 1 < uint64(aJ+-1) {
		goto U
	}
	a1 = *(*float64)(unsafe.Add(a, uint32(b)+1184))
	a2 = float64(0)
	if base.F64_gt(a1, a2)|base.F64_lt(a1, a2) == 1 {
		goto j
	}
n:
	bn = *(*int32)(unsafe.Add(a, uint32(l)))
	ae = y + bn
	aK = int64(*(*uint8)(unsafe.Add(a, uint32(ae)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = aK
	ep = *(*float64)(unsafe.Add(a, uint32(ae)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = ep
	if aK != 6 {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1236)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1232)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1240)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+1244)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+1248)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+1252)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = j
	*(*float64)(unsafe.Add(a, uint32(b)+1264)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+1276)) = d
	cy = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = cz
	Fn8778(m, b+976, b+584)
	a = m.M
	aL = *(*int64)(unsafe.Add(a, uint32(b)+984))
	if 1 < uint64(aL+-1) {
		goto W
	}
	a3 = *(*float64)(unsafe.Add(a, uint32(b)+976))
	a4 = float64(0)
	if base.F64_gt(a3, a4)|base.F64_lt(a3, a4) == 1 {
		goto o
	}
	goto d
U:
	if aJ == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1236)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1232)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1240)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+1244)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+1248)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+1252)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = j
	*(*float64)(unsafe.Add(a, uint32(b)+1264)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+1276)) = d
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = cx
	bm = Fn10003(m, b+680)
	a = m.M
	if bm != 0 {
		goto j
	}
	goto n
V:
	*(*int32)(unsafe.Add(a, uint32(b)+1236)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1232)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1240)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+1244)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+1248)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+1252)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = j
	*(*float64)(unsafe.Add(a, uint32(b)+1264)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+1276)) = d
	cM = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = cN
	Fn10157(m, b+1056, b+664, 96720, 6243216)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1236)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1232)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1240)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+1244)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+1248)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+1252)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = j
	*(*float64)(unsafe.Add(a, uint32(b)+1264)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+1276)) = d
	cO = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = cV
	Fn9876(m, b+1136, b+648, b+632, b+616, b+600)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	goto l
o:
	*(*int32)(unsafe.Add(a, uint32(b)+1236)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1232)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1240)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+1244)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+1248)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+1252)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = j
	*(*float64)(unsafe.Add(a, uint32(b)+1264)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+1276)) = d
	cC = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = cD
	Fn10157(m, b+1088, b+552, 96720, 4335720)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1236)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1232)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1240)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+1244)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+1248)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+1252)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = j
	*(*float64)(unsafe.Add(a, uint32(b)+1264)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+1276)) = d
	cE = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = cL
	Fn9876(m, b+1120, b+536, b+520, b+504, b+488)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	goto m
W:
	if aL == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1236)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1232)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1240)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+1244)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+1248)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+1252)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = j
	*(*float64)(unsafe.Add(a, uint32(b)+1264)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+1276)) = d
	cA = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = cB
	bo = Fn10003(m, b+568)
	a = m.M
	if bo == 0 {
		goto d
	}
	goto o
R:
	*(*int32)(unsafe.Add(a, uint32(b)+1232)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1236)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1240)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+1244)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+1248)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+1252)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+1276)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+1264)) = h
	bv = 0
	*(*int32)(unsafe.Add(a, _consts[23])) = bv
	bw = *(*int32)(unsafe.Add(a, _consts[5]))
	B = bw + base.I32_trunc_sat_f64_u(h)
	aM = int64(*(*uint8)(unsafe.Add(a, uint32(B)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = aM
	eq = *(*float64)(unsafe.Add(a, uint32(B)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1168)) = eq
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = aM
	cY = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = cY
	Fn10157(m, b+1024, b+824, 96544, 6243360)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	aN = 195
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = aN
	aO = 4692049185862582272
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+1232)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1236)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1240)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+1244)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+1248)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+1252)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = j
	*(*float64)(unsafe.Add(a, uint32(b)+1264)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+1276)) = d
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = c2
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = aN
	Fn9870(m, b+1152, b+808, b+792, b+776)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	aP = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	if 1 < uint64(aP+-1) {
		goto X
	}
	a5 = *(*float64)(unsafe.Add(a, uint32(b)+1152))
	a6 = float64(0)
	if base.F64_gt(a5, a6)|base.F64_lt(a5, a6) == 1 {
		goto p
	}
q:
	aR = int64(*(*uint8)(unsafe.Add(a, uint32(B)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = aR
	es = *(*float64)(unsafe.Add(a, uint32(B)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1168)) = es
	*(*int32)(unsafe.Add(a, uint32(b)+1232)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1236)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1240)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+1244)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+1248)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+1252)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = j
	*(*float64)(unsafe.Add(a, uint32(b)+1264)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+1276)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = aR
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = c8
	Fn10157(m, b+864, b+712, 3152, 4335936)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	aS = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = aT
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aS
	*(*int64)(unsafe.Add(a, uint32(l0))) = aT
	goto h
p:
	*(*int32)(unsafe.Add(a, uint32(b)+1232)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1236)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1240)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+1244)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+1248)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+1252)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = j
	*(*float64)(unsafe.Add(a, uint32(b)+1264)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+1276)) = d
	aQ = int64(*(*uint8)(unsafe.Add(a, uint32(B)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = aQ
	er = *(*float64)(unsafe.Add(a, uint32(B)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = er
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = aQ
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = c5
	Fn10157(m, b+1120, b+744, 483448, 4335864)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1236)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1232)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1240)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+1244)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+1248)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+1252)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = j
	*(*float64)(unsafe.Add(a, uint32(b)+1264)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+1276)) = d
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = c7
	Fn10015(m, b+728)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	goto b
X:
	if aP == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1236)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1232)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1240)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+1244)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+1248)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+1252)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = j
	*(*float64)(unsafe.Add(a, uint32(b)+1264)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+1276)) = d
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = c4
	bz = Fn10003(m, b+760)
	a = m.M
	if bz == 0 {
		goto q
	}
	goto p
k:
	bK = *(*int32)(unsafe.Add(a, _consts[4]))
	ao = bK + an*164 + -164
	ap = b + 860
	if ap == 0 {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(ao))) = ap
	n = d
	o = ai
	p = aj
	k = l
	i = z
	g = y
	q = t
	r = j
	s = h
	aq = 0
	goto f
Q:
	bJ = *(*int32)(unsafe.Add(a, _consts[2]))
	an = bJ
	goto k
O:
	F = O << 1
	goto P
Y:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = 37
	b4 = *(*int32)(unsafe.Add(a, uint32(k)))
	au = *(*int32)(unsafe.Add(a, uint32(g+b4)))
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = base.F64_convert_i32_u(au)
	av = g + au
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(av)+80)))
	ev = *(*float64)(unsafe.Add(a, uint32(av)+72))
	*(*float64)(unsafe.Add(a, uint32(q))) = ev
	aD = n
	aE = 2
	aF = b5
	aZ = r
	bb = s
	goto E
s:
	b2 = 0
	b3 = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b3 + -1
	goto r
t:
	ec = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = ed
	goto s
e:
	*(*int32)(unsafe.Add(a, uint32(b)+1236)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+1232)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+1240)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+1244)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1248)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1252)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = r
	*(*float64)(unsafe.Add(a, uint32(b)+1264)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+1276)) = n
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = eb
	Fn9933(m, b+1056, b+72, b+56, b+40, b+24, b+8)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	goto t
I:
	bU = 0
	bV = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = bV + -1
	dR = *(*int64)(unsafe.Add(a, _consts[24]))
	if dR != 38 {
		goto u
	}
	et = *(*float64)(unsafe.Add(a, _consts[25]))
	if base.I32_trunc_sat_f64_u(et) != 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1236)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+1232)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+1240)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+1244)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1248)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1252)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = r
	*(*float64)(unsafe.Add(a, uint32(b)+1264)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+1276)) = n
	dS = *(*int64)(unsafe.Add(a, _consts[24]))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = dS
	dT = *(*int64)(unsafe.Add(a, _consts[25]))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = dT
	Fn10015(m, b+344)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	goto b
i:
	dj = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = dk
	*(*int32)(unsafe.Add(a, uint32(b)+1232)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+1236)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+1240)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+1244)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1248)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1252)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = r
	*(*float64)(unsafe.Add(a, uint32(b)+1264)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+1276)) = n
	as = *(*int32)(unsafe.Add(a, _consts[26]))
	bN = Fn10113(m, as+4094, i)
	a = m.M
	aU = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = aU
	*(*int32)(unsafe.Add(a, uint32(b)+1232)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+1236)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+1240)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+1244)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1248)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1252)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = r
	*(*float64)(unsafe.Add(a, uint32(b)+1264)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+1276)) = n
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = base.F64_convert_i32_u(bN)
	bO = Fn10113(m, as+4095, i)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = aU
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = base.F64_convert_i32_u(bO)
	if I != 6 {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1236)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+1232)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+1240)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+1244)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1248)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1252)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = r
	*(*float64)(unsafe.Add(a, uint32(b)+1264)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+1276)) = n
	dl = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = dm
	Fn8778(m, b+960, b+216)
	a = m.M
	aV = *(*int64)(unsafe.Add(a, uint32(b)+968))
	if 1 < uint64(aV+-1) {
		goto aa
	}
	a8 = *(*float64)(unsafe.Add(a, uint32(b)+960))
	a9 = float64(0)
	if base.F64_gt(a8, a9)|base.F64_lt(a8, a9) == 1 {
		goto v
	}
	goto e
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+1236)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+1232)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+1240)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+1244)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1248)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1252)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = r
	*(*float64)(unsafe.Add(a, uint32(b)+1264)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+1276)) = n
	dD = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = dE
	Fn10157(m, b+1024, b+328, 96720, 6243288)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1236)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+1232)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+1240)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+1244)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1248)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1252)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = r
	*(*float64)(unsafe.Add(a, uint32(b)+1264)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+1276)) = n
	dF = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = dQ
	Fn9924(m, b+1072, b+312, b+296, b+280, b+264, b+248, b+232)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	goto s
v:
	*(*int32)(unsafe.Add(a, uint32(b)+1236)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+1232)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+1240)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+1244)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1248)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1252)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = r
	*(*float64)(unsafe.Add(a, uint32(b)+1264)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+1276)) = n
	dp = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = dq
	Fn10157(m, b+1040, b+184, 96720, 4335792)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1236)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+1232)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+1240)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+1244)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1248)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1252)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = r
	*(*float64)(unsafe.Add(a, uint32(b)+1264)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+1276)) = n
	dr = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dC
	Fn9924(m, b+1056, b+168, b+152, b+136, b+120, b+104, b+88)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	goto t
aa:
	if aV == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1236)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+1232)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+1240)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+1244)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1248)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1252)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = r
	*(*float64)(unsafe.Add(a, uint32(b)+1264)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+1276)) = n
	dn = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = do
	bP = Fn10003(m, b+200)
	a = m.M
	if bP == 0 {
		goto e
	}
	goto v
u:
	*(*int32)(unsafe.Add(a, uint32(b)+1232)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+1236)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+1240)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+1244)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1248)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1252)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = r
	*(*float64)(unsafe.Add(a, uint32(b)+1264)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+1276)) = n
	dU = *(*int64)(unsafe.Add(a, _consts[24]))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = dU
	dV = *(*int64)(unsafe.Add(a, _consts[25]))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = dV
	Fn9120(m, b+1152, 2)
	a = m.M
	ba = *(*float64)(unsafe.Add(a, uint32(b)+1152))
	J = g + base.I32_trunc_sat_f64_u(ba)
	eu = *(*float64)(unsafe.Add(a, uint32(b)+1168))
	*(*float64)(unsafe.Add(a, uint32(J)+24)) = eu
	dW = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*uint8)(unsafe.Add(a, uint32(J)+16)) = uint8(dW)
	bX = 1
	*(*uint16)(unsafe.Add(a, uint32(J))) = uint16(bX)
	at = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[27])))
	if at != 0 {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1236)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+1232)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+1240)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+1244)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1248)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1252)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = r
	*(*float64)(unsafe.Add(a, uint32(b)+1264)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+1276)) = n
	bY = Fn10115(m, 483480)
	a = m.M
	aW = 72
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = aW
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = base.F64_convert_i32_u(bY)
	*(*int32)(unsafe.Add(a, uint32(b)+1232)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+1236)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+1240)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+1244)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1248)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1252)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = r
	*(*float64)(unsafe.Add(a, uint32(b)+1264)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+1276)) = n
	dX = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = dZ
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aW
	Fn9394(m, b+928, b+408, 2294952, b+392)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
ac:
	*(*float64)(unsafe.Add(a, uint32(p))) = ba
	aX = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(aX)
	if uint32(base.I32_wrap_i64(aX)) < 3 {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1236)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+1232)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+1240)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+1244)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1248)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1252)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = r
	*(*float64)(unsafe.Add(a, uint32(b)+1264)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+1276)) = n
	Fn10056(m, i)
	a = m.M
ad:
	K = 0
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+1232)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+1236)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+1240)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+1244)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1248)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1252)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = r
	*(*float64)(unsafe.Add(a, uint32(b)+1264)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+1276)) = n
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = d1
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = K
	Fn9881(m, b+896, b+376, b+360)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	goto r
ab:
	*(*uint16)(unsafe.Add(a, uint32(J)+6)) = uint16(at)
	goto ac
G:
	ax = int32(eg)
	m.G0 = b
	ay = *(*int32)(unsafe.Add(a, uint32(ax+4)))
	P = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = b + 860
	aA = *(*int32)(unsafe.Add(a, uint32(P)+4))
	if aA == 0 {
		goto w
	}
	if az == 0 {
		goto w
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(P)))
	if b8 == az {
		goto ae
	}
	Q = 0
af:
	if Q != 0 {
		b9 = *(*int32)(unsafe.Add(a, uint32(b)+1276))
		ew = *(*float64)(unsafe.Add(a, uint32(b)+1264))
		eh = *(*int64)(unsafe.Add(a, uint32(b)+1256))
		ca = *(*int32)(unsafe.Add(a, uint32(b)+1252))
		cb = *(*int32)(unsafe.Add(a, uint32(b)+1248))
		cc = *(*int32)(unsafe.Add(a, uint32(b)+1244))
		cd = *(*int32)(unsafe.Add(a, uint32(b)+1240))
		ce = *(*int32)(unsafe.Add(a, uint32(b)+1236))
		cf = *(*int32)(unsafe.Add(a, uint32(b)+1232))
		T = Q
		U = b9
		e = cf
		f = ce
		u = cd
		v = cc
		w = cb
		x = ca
		C = eh
		E = ew
		V = ay
		goto x
	}
	Fn66(m, P, ay)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto H
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	Q = aA
	goto af
}
func Fn4375(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var b9, b, ca, cb, ab, c, g, cc, h, B, cd, ac, ad, ae, ce, cf int32
	var e, cg, af, ch, ag, C, ci, cj, ah, ai, ck, aj, D, cl, cm, ak int32
	var al, cn, am, E, co, cp, an, ao, cq, cr, ap, i, cs, j, F, ct int32
	var aq, ar, as, cu, cv, at, cw, au, k, cx, l, G, cy, av, aw, ax int32
	var cz, cA, cB, cC, cD, ay, cE, cF, cG, az, n, cH, o, H, cI, aA int32
	var aB, aC, cJ, cK, cL, aD, aE, cM, aF, I, cN, cO, aG, p, cP, q int32
	var J, cQ, aH, aI, aJ, cR, cS, aK, r, cT, s, K, cU, aL, aM, aN int32
	var cV, cW, cX, aO, t, cY, u, L, cZ, aP, aQ, aR, c0, aS, v, c1 int32
	var w, N, c2, aT, aU, aV, c3, c4, c5, c6, aW, c7, c8, c9, da, db int32
	var dc, dd, aX, de, df, dg, dh, di, dj, dk, dl, dm, dn, do, aY, x int32
	var dp, y, O, dq, aZ, a0, a1, dr, ds int32
	var d, dt, du, dv, dw, a2, a3, dx, dy, a4, dz, a5, a6, dA, dB, dC int64
	var dD, dE, dF, dG, dH, dI, dJ, a7, a8, dK, P, dL, a9, dM, dN, dO int64
	var dP, dQ, dR, dS, dT, dU, dV, ba, bb, dW, bc, bd, dX, dY, dZ, d0 int64
	var d1, d2, d3, d4, be, bf, z, d5, d6, d7, bg, d8, d9, ea, eb, ec int64
	var ed, bh, bi, ee, ef, A, eg, eh, ei, ej, bj, bk, ek, el, em, en int64
	var eo, ep, bl, bm, eq, er, es, et, eu, ev, ew, ex, ey, ez, eA, eB int64
	var eC, eD, Q, R, bn, bo, eE, eF, bp, bq, eG, eH, eI, eJ, br, bs int64
	var eK, S, eL, bt, eM, eN, eO, eP, eQ, eR, eS, eT, eU, eV, eW, eX int64
	var T, U, eY, eZ, e0, e1, bu, e2, e3, e4, e5, bv, bw, bx, e6, e7 int64
	var e8, e9, fa, fb, fc, fd, fe, ff, fg, fh, by, bz, fi, bA, fj, fk int64
	var bB, fl, fm, fn, fo, fp, V, fq, fr, fs, ft, fu, bC, bD, W, bE int64
	var fv, fw, bF, bG, fx, fy, fz, fA, fB, fC, fD, fE, fF, fG, fH, fI int64
	var fJ, fK, X, Y, bH, bI, fL, fM, bJ, fN, bK, bL, bM, bN, fO, fP int64
	var fQ, fR, bO, bP, fS, fT, fU, fV, fW, fX, fY, fZ, bQ, bR, f0, f1 int64
	var bS int64
	var f2, f3, f, f4, bT, bU, f5, bV, bW, f6, bX, bY, f7, bZ, b0, f8 float64
	var f9, Z, ga, gb, gc, gd, ge, gf, gg, b1, b2, gh, gi, b3, gj, gk float64
	var b4, b5, gl, gm, gn, gp, gq, aa, gr, b6, b7, b8, gs, gt, gu, gv float64
	var gw float64
	_ = cw
	b9 = m.G0
	b = b9 - 3728
	m.G0 = b
	if 33030144 <= uint32(b+1680) {
		goto l
	}
	ca = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(ca-(b+1680)) < 131073 {
		goto l
	}
	Fn8678(m, b+1680)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
l:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = d
	ab = 0
	c = *(*int32)(unsafe.Add(a, _consts[5]))
	f2 = *(*float64)(unsafe.Add(a, uint32(l2)))
	dt = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dt == 7 {
		goto F
	}
	g = ab
G:
	if g == 0 {
		h = ab
		goto H
	}
	cc = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = cc
H:
	if h == 0 {
		goto m
	}
	B = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[28])))
	if int32(uint32(B)>>16) != h {
		goto m
	}
	cd = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	ac = c + cd
	ad = B & 65535
	ae = ad << 3
	du = int64(*(*uint8)(unsafe.Add(a, uint32(ac+ad+ae&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = du
	f3 = *(*float64)(unsafe.Add(a, uint32(ac+ae+B&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1456)) = f3
I:
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = a2
	dx = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = dy
	Fn9881(m, b+1664, b+1264, b+1248)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = 37
	f = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+1632)) = f
	e = c + l1
	cg = *(*int32)(unsafe.Add(a, uint32(e)))
	af = c + cg
	a4 = int64(*(*uint8)(unsafe.Add(a, uint32(af)+320)))
	f4 = *(*float64)(unsafe.Add(a, uint32(af)+312))
	*(*float64)(unsafe.Add(a, uint32(b)+1600)) = f4
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = a4
	dz = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = dz
	Fn10157(m, b+1584, b+1232, 246024, 3270984)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	bT = *(*float64)(unsafe.Add(a, uint32(b)+1664))
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	bU = *(*float64)(unsafe.Add(a, uint32(b)+1584))
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	if a6 != 1 {
		goto J
	}
	if a5 != 1 {
		goto f
	}
	if base.F64_eq(bT, bU) != 0 {
		goto h
	}
f:
	dI = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = dJ
	a7 = 37
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = a7
	*(*float64)(unsafe.Add(a, uint32(b)+1632)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = a7
	ah = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*float64)(unsafe.Add(a, uint32(b)+1616)) = base.F64_convert_i32_u(ah)
	ai = c + ah
	a8 = int64(*(*uint8)(unsafe.Add(a, uint32(ai)+320)))
	f5 = *(*float64)(unsafe.Add(a, uint32(ai)+312))
	*(*float64)(unsafe.Add(a, uint32(b)+1600)) = f5
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = a8
	dK = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = dK
	Fn10157(m, b+1456, b+1104, 245992, 3271128)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	P = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = P
	dL = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = dL
	bV = *(*float64)(unsafe.Add(a, uint32(b)+1664))
	bW = *(*float64)(unsafe.Add(a, uint32(b)+1584))
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	if a9 != 1 {
		goto K
	}
	if P != 1 {
		goto e
	}
	if base.F64_ne(bV, bW) != 0 {
		goto e
	}
c:
	be = 37
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = be
	*(*float64)(unsafe.Add(a, uint32(b)+1568)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = be
	an = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*float64)(unsafe.Add(a, uint32(b)+1552)) = base.F64_convert_i32_u(an)
	ao = c + an
	bf = int64(*(*uint8)(unsafe.Add(a, uint32(ao)+480)))
	f7 = *(*float64)(unsafe.Add(a, uint32(ao)+472))
	*(*float64)(unsafe.Add(a, uint32(b)+1536)) = f7
	z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = z
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = d7
	Fn9870(m, b+1440, b+944, b+928, b+912)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	bg = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	if 1 < uint64(bg+-1) {
		goto L
	}
	bZ = *(*float64)(unsafe.Add(a, uint32(b)+1440))
	b0 = float64(0)
	if base.F64_gt(bZ, b0)|base.F64_lt(bZ, b0) == 1 {
		goto n
	}
o:
	Z = *(*float64)(unsafe.Add(a, uint32(l3)))
	A = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if A != 1 {
		goto M
	}
	if base.F64_eq(Z, float64(62)) != 0 {
		goto p
	}
	if base.F64_ne(Z, float64(34)) != 0 {
		goto k
	}
q:
	eI = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = eJ
	*(*float64)(unsafe.Add(a, uint32(b)+1552)) = f
	aD = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*float64)(unsafe.Add(a, uint32(b)+1536)) = base.F64_convert_i32_u(aD)
	br = 37
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = br
	aE = c + aD
	gg = *(*float64)(unsafe.Add(a, uint32(aE)+312))
	*(*float64)(unsafe.Add(a, uint32(b)+1520)) = gg
	bs = int64(*(*uint8)(unsafe.Add(a, uint32(aE)+320)))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = bs
	eK = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = eK
	Fn10157(m, b+1456, b+800, 245992, 3271632)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = S
	eL = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = eL
	b1 = *(*float64)(unsafe.Add(a, uint32(b)+1664))
	b2 = *(*float64)(unsafe.Add(a, uint32(b)+1504))
	bt = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	if bt != 1 {
		goto N
	}
	if S != 1 {
		goto b
	}
	if base.F64_eq(b1, b2) != 0 {
		goto i
	}
b:
	b3 = *(*float64)(unsafe.Add(a, uint32(l3)))
	bu = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if bu != 1 {
		goto O
	}
	if base.F64_eq(b3, float64(60)) != 0 {
		goto r
	}
d:
	bJ = int64(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	gu = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1632)) = gu
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bJ
	fN = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = fN
	Fn10157(m, b+1456, b+112, 376, 3272424)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	bK = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bK
	Fn8763(m, b+1312, b+96)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	bM = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = bM
	bN = 4688296415238029312
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bM
	fO = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = fO
	fP = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = fP
	fQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = fR
	Fn9218(m, b+1456, b+80, b+64, b+48)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	bO = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bO
	fS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = fS
	fT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = fT
	fU = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = fV
	Fn9870(m, b+1456, b+32, b+16, b)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
g:
	bS = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bS
	*(*int64)(unsafe.Add(a, uint32(l0))) = bS
	m.G0 = b + 3728
	return
a:
	return
F:
	g = base.I32_trunc_sat_f64_u(f2)
	goto G
m:
	dv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = dw
	Fn9162(m, b+1456, b+1280, 264592, 3270912)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	goto I
h:
	aY = 0
	gv = *(*float64)(unsafe.Add(a, uint32(l2)))
	fW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if fW == 7 {
		goto P
	}
	x = aY
Q:
	if x == 0 {
		y = aY
		goto R
	}
	dp = int32(*(*uint16)(unsafe.Add(a, uint32(c+x)+6)))
	y = dp
R:
	if y == 0 {
		goto s
	}
	O = *(*int32)(unsafe.Add(a, uint32(c+y<<2&28)+uint32(_consts[29])))
	if int32(uint32(O)>>16) != y {
		goto s
	}
	dq = *(*int32)(unsafe.Add(a, uint32(c+x)+12))
	aZ = c + dq
	a0 = O & 65535
	a1 = a0 << 3
	fX = int64(*(*uint8)(unsafe.Add(a, uint32(aZ+a0+a1&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = fX
	gw = *(*float64)(unsafe.Add(a, uint32(aZ+a1+O&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1456)) = gw
t:
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = bQ
	f0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = f0
	f1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = f1
	Fn9881(m, b+1456, b+1136, b+1120)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	goto g
J:
	ag = base.I32_wrap_i64(a5)
	C = base.I32_wrap_i64(a6)
	if C&-129 != 67 {
		goto S
	}
	if ag&-129 == 67 {
		goto T
	}
S:
	if C != ag {
		goto f
	}
	if C != 4 {
		goto U
	}
	dA = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = dD
	ci = Fn10146(m, b+1216, b+1200)
	a = m.M
	if ci == 0 {
		goto h
	}
	goto f
U:
	if base.I32_trunc_sat_f64_u(bT) == base.I32_trunc_sat_f64_u(bU) {
		goto h
	}
	goto f
T:
	dE = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = dH
	cj = Fn10130(m, b+1184, b+1168)
	a = m.M
	if cj == 0 {
		goto f
	}
	goto h
V:
	Fn10017(m, 42, 96824)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
W:
	Fn10017(m, 42, 96824)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	dU = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = dV
	*(*float64)(unsafe.Add(a, uint32(b)+1552)) = f
	ak = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*float64)(unsafe.Add(a, uint32(b)+1536)) = base.F64_convert_i32_u(ak)
	ba = 37
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = ba
	al = c + ak
	f6 = *(*float64)(unsafe.Add(a, uint32(al)+312))
	*(*float64)(unsafe.Add(a, uint32(b)+1520)) = f6
	bb = int64(*(*uint8)(unsafe.Add(a, uint32(al)+320)))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = bb
	dW = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = dW
	Fn10157(m, b+1504, b+1024, 246008, 3271200)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	bX = *(*float64)(unsafe.Add(a, uint32(b)+1664))
	bc = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	bY = *(*float64)(unsafe.Add(a, uint32(b)+1504))
	bd = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	if bd != 1 {
		goto X
	}
	if bc != 1 {
		goto b
	}
	if base.F64_eq(bX, bY) != 0 {
		goto c
	}
	goto b
K:
	aj = base.I32_wrap_i64(P)
	D = base.I32_wrap_i64(a9)
	if D&-129 != 67 {
		goto Y
	}
	if aj&-129 == 67 {
		goto Z
	}
Y:
	if D != aj {
		goto e
	}
	if D != 4 {
		goto aa
	}
	dM = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = dP
	cl = Fn10146(m, b+1088, b+1072)
	a = m.M
	if cl != 0 {
		goto e
	}
	goto c
Z:
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = dT
	cm = Fn10130(m, b+1056, b+1040)
	a = m.M
	if cm != 0 {
		goto c
	}
	goto e
aa:
	if base.I32_trunc_sat_f64_u(bV) != base.I32_trunc_sat_f64_u(bW) {
		goto e
	}
	goto c
X:
	am = base.I32_wrap_i64(bc)
	E = base.I32_wrap_i64(bd)
	if E&-129 != 67 {
		goto ab
	}
	if am&-129 == 67 {
		goto ac
	}
ab:
	if E != am {
		goto b
	}
	if E != 4 {
		goto ad
	}
	dX = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = d0
	co = Fn10146(m, b+1008, b+992)
	a = m.M
	if co == 0 {
		goto c
	}
	goto b
ad:
	if base.I32_trunc_sat_f64_u(bX) != base.I32_trunc_sat_f64_u(bY) {
		goto b
	}
	goto c
ac:
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = d4
	cp = Fn10130(m, b+976, b+960)
	a = m.M
	if cp == 0 {
		goto b
	}
	goto c
n:
	ap = 0
	f8 = *(*float64)(unsafe.Add(a, uint32(l2)))
	ea = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ea == 7 {
		goto ae
	}
	i = ap
af:
	if i == 0 {
		j = ap
		goto ag
	}
	cs = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = cs
ag:
	if j == 0 {
		goto u
	}
	F = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[30])))
	if int32(uint32(F)>>16) != j {
		goto u
	}
	ct = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	aq = c + ct
	ar = F & 65535
	as = ar << 3
	eb = int64(*(*uint8)(unsafe.Add(a, uint32(aq+ar+as&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = eb
	f9 = *(*float64)(unsafe.Add(a, uint32(aq+as+F&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1456)) = f9
ah:
	bh = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = bh
	ee = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = ef
	Fn9881(m, b+1456, b+864, b+848)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	goto g
L:
	if bg == 0 {
		goto o
	}
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = d9
	cr = Fn10003(m, b+896)
	a = m.M
	if cr == 0 {
		goto o
	}
	goto n
ae:
	i = base.I32_trunc_sat_f64_u(f8)
	goto af
u:
	ec = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = ed
	Fn9162(m, b+1456, b+880, 289016, 3271272)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	goto ah
k:
	bp = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = bp
	bq = 4630685579355357184
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = bq
	eG = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = eH
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = bp
	cL = Fn10154(m, b+832, b+816)
	a = m.M
	if cL == 0 {
		goto b
	}
	goto q
v:
	if base.I32_wrap_i64(A) != 1 {
		goto k
	}
	if at == 34 {
		goto q
	}
	goto k
p:
	au = 0
	ga = *(*float64)(unsafe.Add(a, uint32(l2)))
	eg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if eg == 7 {
		goto ai
	}
	k = au
aj:
	if k == 0 {
		l = au
		goto ak
	}
	cx = int32(*(*uint16)(unsafe.Add(a, uint32(c+k)+6)))
	l = cx
ak:
	if l == 0 {
		goto w
	}
	G = *(*int32)(unsafe.Add(a, uint32(c+l<<2&28)+uint32(_consts[31])))
	if int32(uint32(G)>>16) != l {
		goto w
	}
	cy = *(*int32)(unsafe.Add(a, uint32(c+k)+12))
	av = c + cy
	aw = G & 65535
	ax = aw << 3
	eh = int64(*(*uint8)(unsafe.Add(a, uint32(av+aw+ax&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = eh
	gb = *(*float64)(unsafe.Add(a, uint32(av+ax+G&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1456)) = gb
al:
	bj = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bj
	Fn10157(m, b+1536, b+640, 125312, 3271416)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	ek = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = el
	Fn9067(m, b+1552, b+624)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	em = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = em
	en = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = ep
	cC = *(*int32)(unsafe.Add(a, uint32(b)+1560))
	if cC != 4 {
		goto am
	}
	bl = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = bl
	bm = 4683343939988619264
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bl
	Fn9085(m, b+1488, b+608)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	eq = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	ay = base.B2i32(eq == 1)
an:
	er = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	if er != 1 {
		goto x
	}
	if ay == 0 {
		goto x
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = 1
	gc = *(*float64)(unsafe.Add(a, uint32(b)+1504))
	gd = *(*float64)(unsafe.Add(a, uint32(b)+1488))
	*(*float64)(unsafe.Add(a, uint32(b)+1472)) = base.F64_add(gc, gd)
ao:
	cF = *(*int32)(unsafe.Add(a, uint32(b)+1528))
	if cF == 0 {
		goto W
	}
	ew = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ez
	Fn9166(m, b+1456, b+560, 125312, b+544, 3271488, 1)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	az = 0
	ge = *(*float64)(unsafe.Add(a, uint32(l2)))
	eA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if eA == 7 {
		goto ap
	}
	n = az
aq:
	if n == 0 {
		o = az
		goto ar
	}
	cH = int32(*(*uint16)(unsafe.Add(a, uint32(c+n)+6)))
	o = cH
ar:
	if o == 0 {
		goto y
	}
	H = *(*int32)(unsafe.Add(a, uint32(c+o<<2&28)+uint32(_consts[32])))
	if int32(uint32(H)>>16) != o {
		goto y
	}
	cI = *(*int32)(unsafe.Add(a, uint32(c+n)+12))
	aA = c + cI
	aB = H & 65535
	aC = aB << 3
	eB = int64(*(*uint8)(unsafe.Add(a, uint32(aA+aB+aC&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = eB
	gf = *(*float64)(unsafe.Add(a, uint32(aA+aC+H&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1456)) = gf
as:
	Q = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = Q
	bn = 4639305750517121024
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = bn
	bo = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = R
	eE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = eF
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bn
	Fn9870(m, b+1456, b+512, b+496, b+480)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	goto g
M:
	at = base.I32_trunc_sat_f64_u(Z)
	cw = base.B2i32(base.I32_wrap_i64(A) != 1)
	if base.I32_wrap_i64(A) != 1 {
		goto v
	}
	if at != 62 {
		goto v
	}
	goto p
ai:
	k = base.I32_trunc_sat_f64_u(ga)
	goto aj
w:
	ei = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = ej
	Fn9162(m, b+1456, b+656, 245536, 3271344)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	goto al
am:
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = 4607182418800017408
	ay = 1
	goto an
x:
	es = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = es
	et = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ev
	Fn9558(m, b+1472, b+592, b+576)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	goto ao
ap:
	n = base.I32_trunc_sat_f64_u(ge)
	goto aq
y:
	eC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = eD
	Fn9162(m, b+1456, b+528, 264992, 3271560)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	goto as
i:
	aG = 0
	gh = *(*float64)(unsafe.Add(a, uint32(l2)))
	eU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if eU == 7 {
		goto at
	}
	p = aG
au:
	if p == 0 {
		q = aG
		goto av
	}
	cP = int32(*(*uint16)(unsafe.Add(a, uint32(c+p)+6)))
	q = cP
av:
	if q == 0 {
		goto z
	}
	J = *(*int32)(unsafe.Add(a, uint32(c+q<<2&28)+uint32(_consts[33])))
	if int32(uint32(J)>>16) != q {
		goto z
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(c+p)+12))
	aH = c + cQ
	aI = J & 65535
	aJ = aI << 3
	eV = int64(*(*uint8)(unsafe.Add(a, uint32(aH+aI+aJ&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = eV
	gi = *(*float64)(unsafe.Add(a, uint32(aH+aJ+J&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1456)) = gi
aw:
	T = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = U
	eY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = e1
	Fn9870(m, b+1456, b+704, b+688, b+672)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	goto g
N:
	aF = base.I32_wrap_i64(S)
	I = base.I32_wrap_i64(bt)
	if I&-129 != 67 {
		goto ax
	}
	if aF&-129 == 67 {
		goto ay
	}
ax:
	if I != aF {
		goto b
	}
	if I != 4 {
		goto az
	}
	eM = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = eP
	cN = Fn10146(m, b+784, b+768)
	a = m.M
	if cN == 0 {
		goto i
	}
	goto b
ay:
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = eT
	cO = Fn10130(m, b+752, b+736)
	a = m.M
	if cO == 0 {
		goto b
	}
	goto i
az:
	if base.I32_trunc_sat_f64_u(b1) == base.I32_trunc_sat_f64_u(b2) {
		goto i
	}
	goto b
at:
	p = base.I32_trunc_sat_f64_u(gh)
	goto au
z:
	eW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = eX
	Fn9162(m, b+1456, b+720, 288992, 3271704)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	goto aw
r:
	aK = 0
	gj = *(*float64)(unsafe.Add(a, uint32(l2)))
	e2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if e2 == 7 {
		goto aA
	}
	r = aK
aB:
	if r == 0 {
		s = aK
		goto aC
	}
	cT = int32(*(*uint16)(unsafe.Add(a, uint32(c+r)+6)))
	s = cT
aC:
	if s == 0 {
		goto A
	}
	K = *(*int32)(unsafe.Add(a, uint32(c+s<<2&28)+uint32(_consts[34])))
	if int32(uint32(K)>>16) != s {
		goto A
	}
	cU = *(*int32)(unsafe.Add(a, uint32(c+r)+12))
	aL = c + cU
	aM = K & 65535
	aN = aM << 3
	e3 = int64(*(*uint8)(unsafe.Add(a, uint32(aL+aM+aN&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = e3
	gk = *(*float64)(unsafe.Add(a, uint32(aL+aN+K&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1456)) = gk
aD:
	bv = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bv
	Fn10157(m, b+1632, b+448, 263568, 3271848)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	bx = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	if 1 < uint64(bx+-1) {
		goto aE
	}
	b4 = *(*float64)(unsafe.Add(a, uint32(b)+1632))
	b5 = float64(0)
	if base.F64_gt(b4, b5)|base.F64_lt(b4, b5) != 1 {
		goto d
	}
aF:
	aO = 0
	gl = *(*float64)(unsafe.Add(a, uint32(l2)))
	e8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if e8 == 7 {
		goto aG
	}
	t = aO
aH:
	if t == 0 {
		u = aO
		goto aI
	}
	cY = int32(*(*uint16)(unsafe.Add(a, uint32(c+t)+6)))
	u = cY
aI:
	if u == 0 {
		goto B
	}
	L = *(*int32)(unsafe.Add(a, uint32(c+u<<2&28)+uint32(_consts[35])))
	if int32(uint32(L)>>16) != u {
		goto B
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(c+t)+12))
	aP = c + cZ
	aQ = L & 65535
	aR = aQ << 3
	e9 = int64(*(*uint8)(unsafe.Add(a, uint32(aP+aQ+aR&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = e9
	gm = *(*float64)(unsafe.Add(a, uint32(aP+aR+L&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1456)) = gm
aJ:
	fc = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = fd
	aS = 0
	gn = *(*float64)(unsafe.Add(a, uint32(l2)))
	fe = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if fe == 7 {
		goto aK
	}
	v = aS
aL:
	if v == 0 {
		w = aS
		goto aM
	}
	c1 = int32(*(*uint16)(unsafe.Add(a, uint32(c+v)+6)))
	w = c1
aM:
	if w == 0 {
		goto C
	}
	N = *(*int32)(unsafe.Add(a, uint32(c+w<<2&28)+uint32(_consts[36])))
	if int32(uint32(N)>>16) != w {
		goto C
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(c+v)+12))
	aT = c + c2
	aU = N & 65535
	aV = aU << 3
	ff = int64(*(*uint8)(unsafe.Add(a, uint32(aT+aU+aV&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = ff
	gp = *(*float64)(unsafe.Add(a, uint32(aT+aV+N&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1456)) = gp
aN:
	by = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = by
	Fn10157(m, b+1616, b+384, 125312, 3272064)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	fi = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	if fi != 1 {
		goto aO
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = 1
	gq = *(*float64)(unsafe.Add(a, uint32(b)+1616))
	*(*float64)(unsafe.Add(a, uint32(b)+1600)) = base.F64_add(gq, float64(1))
aP:
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+1656))
	if c6 != 195 {
		goto j
	}
	fl = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	if fl != 1 {
		goto j
	}
	aa = *(*float64)(unsafe.Add(a, uint32(b)+1600))
	if base.F64_ge(aa, float64(0)) == 0 {
		goto j
	}
	gr = *(*float64)(unsafe.Add(a, uint32(b)+1648))
	aW = c + base.I32_trunc_sat_f64_u(gr)
	c7 = *(*int32)(unsafe.Add(a, uint32(aW)))
	if base.F64_lt(aa, base.F64_convert_i32_s(c7)) == 0 {
		goto j
	}
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(aW+base.I32_trunc_sat_f64_u(aa))+4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = 1
	b6 = base.F64_convert_i32_u(c8)
	*(*float64)(unsafe.Add(a, uint32(b)+1584)) = b6
	b8 = b6
aQ:
	if base.F64_eq(b8, float64(33)) != 0 {
		goto d
	}
D:
	fr = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = fs
	Fn10155(m, b+1648, b+304, 245536, 3272136, 1)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	ft = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = fu
	Fn10157(m, b+1456, b+288, 125312, 3272208)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	bC = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bC
	Fn9067(m, b+1456, b+272)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	W = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = W
	bE = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = bE
	fv = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = fv
	fw = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = fw
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = W
	if base.I32_wrap_i64(W) != 4 {
		goto aR
	}
	bF = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = bF
	bG = 4683343939988619264
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bF
	Fn9085(m, b+1568, b+256)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	fx = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	aX = base.B2i32(fx == 1)
aS:
	fy = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	if fy != 1 {
		goto E
	}
	if aX == 0 {
		goto E
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = 1
	gs = *(*float64)(unsafe.Add(a, uint32(b)+1584))
	gt = *(*float64)(unsafe.Add(a, uint32(b)+1568))
	*(*float64)(unsafe.Add(a, uint32(b)+1552)) = base.F64_add(gs, gt)
aT:
	df = *(*int32)(unsafe.Add(a, uint32(b)+1608))
	if df == 0 {
		goto V
	}
	fD = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = fE
	fF = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = fG
	Fn9166(m, b+1536, b+208, 125312, b+192, 3272280, 1)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	fH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = fI
	fJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = fJ
	fK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = fK
	Fn10155(m, b+1456, b+176, 264992, 3272352, 1)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = Y
	bH = 4639270566145032192
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = X
	bI = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = X
	fL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	fM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = fM
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = fL
	Fn9870(m, b+1456, b+160, b+144, b+128)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	goto g
O:
	if base.I32_wrap_i64(bu) != 1 {
		goto d
	}
	if base.I32_trunc_sat_f64_u(b3) != 60 {
		goto d
	}
	goto r
aA:
	r = base.I32_trunc_sat_f64_u(gj)
	goto aB
A:
	e4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = e5
	Fn9162(m, b+1456, b+464, 245536, 3271776)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	goto aD
aE:
	if bx == 0 {
		goto d
	}
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = e7
	cX = Fn10003(m, b+432)
	a = m.M
	if cX == 0 {
		goto d
	}
	goto aF
aG:
	t = base.I32_trunc_sat_f64_u(gl)
	goto aH
B:
	fa = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = fb
	Fn9162(m, b+1456, b+416, 45304, 3271920)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	goto aJ
aK:
	v = base.I32_trunc_sat_f64_u(gn)
	goto aL
C:
	fg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = fh
	Fn9162(m, b+1456, b+400, 245536, 3271992)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	goto aN
aO:
	bA = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = bA
	fj = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = fj
	fk = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = fk
	bB = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bA
	Fn9558(m, b+1600, b+368, b+352)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	goto aP
aU:
	if base.I32_wrap_i64(V) != 1 {
		goto D
	}
	if base.I32_trunc_sat_f64_u(b7) == 33 {
		goto d
	}
	goto D
j:
	fm = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = fp
	Fn9869(m, b+1456, b+336, b+320)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = V
	fq = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = fq
	b7 = *(*float64)(unsafe.Add(a, uint32(b)+1584))
	if V != 1 {
		goto aU
	}
	b8 = b7
	goto aQ
aR:
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = 4607182418800017408
	aX = 1
	goto aS
E:
	fz = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = fB
	fC = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = fC
	Fn9558(m, b+1552, b+240, b+224)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	goto aT
P:
	x = base.I32_trunc_sat_f64_u(gv)
	goto Q
s:
	fY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = fY
	fZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = fZ
	Fn9162(m, b+1456, b+1152, 288920, 3271056)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	goto t
	goto t
}
func Fn5217(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var cD, b, cE, cF, cG, cH, ad, d, f, cI, g, N, cJ, ae, af, ag int32
	var cK, cL, cM, ah, h, cN, i, O, cO, ai, aj, ak, cP, cQ, cR, al int32
	var j, cS, k, P, cT, am, an, ao, cU, cV, cW, ap, l, cX, n, Q int32
	var cY, aq, ar, as, cZ, c0, at, o, c1, p, R, c2, au, av, aw, c3 int32
	var c4, ax, q, c5, r, S, c6, ay, az, aA, c7, c8, aB, c, s, c9 int32
	var t, T, da, aC, aD, aE, db, dc, dd, aF, u, de, v, U, df, aG int32
	var aH, aI, dg, dh, di, aJ, w, dj, x, V, dk, aK, aL, aM, dl, dm int32
	var dn, aN, y, do, z, W, dp, aO, aP, aQ, dq, dr, ds, aR, A, dt int32
	var B, X, du, aS, aT, aU, dv, aV, dw, aW, C, dx, D, Y, dy, aX int32
	var aY, aZ, dz, dA, dB, a0, E, dC, F, Z, dD, a1, a2, a3, dE, dF int32
	var dG, a4, G, dH, H, aa, dI, a5, a6, a7, dJ, dK, dL, a8, I, dM int32
	var J, ab, dN, a9, ba, bb, dO, dP, bc, bd, be, K, dQ, L, ac, dR int32
	var bf, bg, bh, dS, dT, dU, dV, dW, dX, dY, dZ, d0 int32
	var e, bi, bj, d1, d2, bk, d3, d4, d5, d6, d7, d8, bl, bm, d9, ea int64
	var bn, eb, ec, ed, ee, ef, eg, bo, bp, eh, ei, bq, ej, ek, el, em int64
	var en, eo, ep, eq, br, bs, bt, bu, er, es, bv, et, eu, ev, ew, ex int64
	var ey, bw, bx, ez, eA, eB, eC, eD, eE, by, bz, bA, bB, bC, bD, eF int64
	var eG, eH, eI, eJ, eK, eL, eM, bE, bF, eN, eO, eP, eQ, eR, eS, eT int64
	var eU, bG, bH, bI, bJ, eV, eW, bK, eX, eY, eZ, e0, e1, e2, bL, bM int64
	var e3, e4, bN, e5, e6, e7, e8, e9, fa, fb, fc, bO, bP, bQ, bR, fd int64
	var fe, bS, ff, fg, fh, fi, fj, fk, bT, bU, bV, bW, fl, fm, bX, fn int64
	var fo, fp, fq, fr, fs, ft, fu, bY, fv, fw, fx, fy, fz, bZ, b0, fA int64
	var fB, fC, fD, fE, fF, fG, fH, fI, fJ, fK, fL, fM, fN, b1, b2, b3 int64
	var b4, fO, fP, b5, fQ, fR, fS, fT, fU, fV, b6, b7, b8, b9, ca, cb int64
	var fW, fX, fY, fZ, f0, f1, f2, f3, f4, f5, cc, cd, f6, f7, f8, f9 int64
	var ga, gb, gc, gd, ce, cf, cg, ch, ge, gf, ci, gg, gh, gi, gj, gk int64
	var gl, gm, gn, gp, gq, cj int64
	var ck, cl, gr, gs, cm, cn, gt, gu, co, gv, gw, cp, cq, gx, gy, gz float64
	var gA, gB, gC, gD, gE, cr, cs, gF, gG, ct, cu, gH, gI, cv, cw, gJ float64
	var gK, cx, cy, gL, gM, gN, gO, gP, gQ, gR, cz, cA, gS, gT, gU, gV float64
	var gW, gX, cB, cC float64
	cD = m.G0
	b = cD - 3824
	m.G0 = b
	if 33030144 <= uint32(b+1776) {
		goto j
	}
	cE = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(cE-(b+1776)) < 131073 {
		goto j
	}
	Fn8678(m, b+1776)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
j:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = e
	bi = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = bi
	bj = 4635048441494372352
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = bj
	d1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = d2
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = bj
	Fn9906(m, b+1600, b+1248, b+1232)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	bk = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	if 1 < uint64(bk+-1) {
		goto I
	}
	ck = *(*float64)(unsafe.Add(a, uint32(b)+1600))
	cl = float64(0)
	if base.F64_gt(ck, cl)|base.F64_lt(ck, cl) == 1 {
		goto k
	}
l:
	eP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = eQ
	aB = 0
	c = *(*int32)(unsafe.Add(a, _consts[5]))
	gD = *(*float64)(unsafe.Add(a, uint32(l2)))
	eR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if eR == 7 {
		goto J
	}
	s = aB
K:
	if s == 0 {
		t = aB
		goto L
	}
	c9 = int32(*(*uint16)(unsafe.Add(a, uint32(c+s)+6)))
	t = c9
L:
	if t == 0 {
		goto m
	}
	T = *(*int32)(unsafe.Add(a, uint32(c+t<<2&28)+uint32(_consts[37])))
	if int32(uint32(T)>>16) != t {
		goto m
	}
	da = *(*int32)(unsafe.Add(a, uint32(c+s)+12))
	aC = c + da
	aD = T & 65535
	aE = aD << 3
	eS = int64(*(*uint8)(unsafe.Add(a, uint32(aC+aD+aE&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = eS
	gE = *(*float64)(unsafe.Add(a, uint32(aC+aE+T&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1568)) = gE
M:
	bG = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = bH
	bI = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = bI
	bJ = 4636385447633747968
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bG
	eV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	eW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = eW
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = eV
	Fn9870(m, b+1456, b+784, b+768, b+752)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	bK = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	if 1 < uint64(bK+-1) {
		goto N
	}
	cr = *(*float64)(unsafe.Add(a, uint32(b)+1456))
	cs = float64(0)
	if base.F64_gt(cr, cs)|base.F64_lt(cr, cs) == 1 {
		goto n
	}
d:
	bc = 0
	bd = Fn10106(m, bc, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+bd))) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+1760)) = base.F64_convert_i32_u(bd)
O:
	f8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = f8
	f9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = f9
	be = 0
	gW = *(*float64)(unsafe.Add(a, uint32(l2)))
	ga = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ga == 7 {
		goto P
	}
	K = be
Q:
	if K == 0 {
		L = be
		goto R
	}
	dQ = int32(*(*uint16)(unsafe.Add(a, uint32(c+K)+6)))
	L = dQ
R:
	if L == 0 {
		goto o
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c+L<<2&28)+uint32(_consts[38])))
	if int32(uint32(ac)>>16) != L {
		goto o
	}
	dR = *(*int32)(unsafe.Add(a, uint32(c+K)+12))
	bf = c + dR
	bg = ac & 65535
	bh = bg << 3
	gb = int64(*(*uint8)(unsafe.Add(a, uint32(bf+bg+bh&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = gb
	gX = *(*float64)(unsafe.Add(a, uint32(bf+bh+ac&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1568)) = gX
S:
	ce = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = cf
	cg = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = cg
	ch = 4688824455697268736
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = ch
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ce
	ge = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	gf = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ch
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cg
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = gf
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ge
	Fn9870(m, b+1280, b+112, b+96, b+80)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	ci = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	if 1 < uint64(ci+-1) {
		goto T
	}
	cB = *(*float64)(unsafe.Add(a, uint32(b)+1280))
	cC = float64(0)
	if base.F64_gt(cB, cC)|base.F64_lt(cB, cC) != 1 {
		goto b
	}
U:
	dV = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if dV == 0 {
		goto V
	}
	gi = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = gi
	gj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = gj
	gk = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = gk
	gl = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = gl
	Fn9166(m, b+1744, b+48, 146424, b+32, 3479640, 1)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
f:
	cj = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cj
	*(*int64)(unsafe.Add(a, uint32(l0))) = cj
	m.G0 = b + 3824
	return
a:
	return
W:
	Fn10017(m, 42, 96824)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	dY = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if dY == 0 {
		goto W
	}
	gm = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = gm
	gn = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = gn
	gp = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b))) = gp
	gq = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = gq
	Fn9166(m, b+1744, b+16, 146384, b, 3479712, 1)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	goto f
k:
	ad = 0
	d = *(*int32)(unsafe.Add(a, _consts[5]))
	gr = *(*float64)(unsafe.Add(a, uint32(l2)))
	d5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if d5 == 7 {
		goto X
	}
	f = ad
Y:
	if f == 0 {
		g = ad
		goto Z
	}
	cI = int32(*(*uint16)(unsafe.Add(a, uint32(d+f)+6)))
	g = cI
Z:
	if g == 0 {
		goto p
	}
	N = *(*int32)(unsafe.Add(a, uint32(d+g<<2&28)+uint32(_consts[39])))
	if int32(uint32(N)>>16) != g {
		goto p
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(d+f)+12))
	ae = d + cJ
	af = N & 65535
	ag = af << 3
	d6 = int64(*(*uint8)(unsafe.Add(a, uint32(ae+af+ag&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = d6
	gs = *(*float64)(unsafe.Add(a, uint32(ae+ag+N&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1568)) = gs
aa:
	bl = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = bl
	d9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = ea
	Fn9881(m, b+1552, b+1184, b+1168)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	bn = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	if 1 < uint64(bn+-1) {
		goto ab
	}
	cm = *(*float64)(unsafe.Add(a, uint32(b)+1552))
	cn = float64(0)
	if base.F64_gt(cm, cn)|base.F64_lt(cm, cn) == 1 {
		goto q
	}
c:
	ej = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = ek
	Fn9907(m, b+1568, b+1088)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	el = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = el
	em = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = em
	al = 0
	gv = *(*float64)(unsafe.Add(a, uint32(l2)))
	en = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if en == 7 {
		goto ac
	}
	j = al
ad:
	if j == 0 {
		k = al
		goto ae
	}
	cS = int32(*(*uint16)(unsafe.Add(a, uint32(d+j)+6)))
	k = cS
ae:
	if k == 0 {
		goto r
	}
	P = *(*int32)(unsafe.Add(a, uint32(d+k<<2&28)+uint32(_consts[40])))
	if int32(uint32(P)>>16) != k {
		goto r
	}
	cT = *(*int32)(unsafe.Add(a, uint32(d+j)+12))
	am = d + cT
	an = P & 65535
	ao = an << 3
	eo = int64(*(*uint8)(unsafe.Add(a, uint32(am+an+ao&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = eo
	gw = *(*float64)(unsafe.Add(a, uint32(am+ao+P&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1568)) = gw
af:
	br = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = bs
	bt = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = bt
	bu = 4688837649836802048
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = br
	er = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	es = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = es
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = er
	Fn9870(m, b+1520, b+1056, b+1040, b+1024)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	bv = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	if 1 < uint64(bv+-1) {
		goto ag
	}
	cp = *(*float64)(unsafe.Add(a, uint32(b)+1520))
	cq = float64(0)
	if base.F64_gt(cp, cq)|base.F64_lt(cp, cq) == 1 {
		goto s
	}
t:
	ax = 0
	gB = *(*float64)(unsafe.Add(a, uint32(l2)))
	eJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if eJ == 7 {
		goto ah
	}
	q = ax
ai:
	if q == 0 {
		r = ax
		goto aj
	}
	c5 = int32(*(*uint16)(unsafe.Add(a, uint32(d+q)+6)))
	r = c5
aj:
	if r == 0 {
		goto u
	}
	S = *(*int32)(unsafe.Add(a, uint32(d+r<<2&28)+uint32(_consts[41])))
	if int32(uint32(S)>>16) != r {
		goto u
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(d+q)+12))
	ay = d + c6
	az = S & 65535
	aA = az << 3
	eK = int64(*(*uint8)(unsafe.Add(a, uint32(ay+az+aA&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = eK
	gC = *(*float64)(unsafe.Add(a, uint32(ay+aA+S&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1568)) = gC
ak:
	bE = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = bE
	eN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = eO
	Fn9881(m, b+1760, b+832, b+816)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	goto b
I:
	if bk == 0 {
		goto l
	}
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = d4
	cH = Fn10003(m, b+1216)
	a = m.M
	if cH == 0 {
		goto l
	}
	goto k
X:
	f = base.I32_trunc_sat_f64_u(gr)
	goto Y
p:
	d7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = d8
	Fn9162(m, b+1568, b+1200, 267976, 3478344)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	goto aa
q:
	ah = 0
	gt = *(*float64)(unsafe.Add(a, uint32(l2)))
	ed = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ed == 7 {
		goto al
	}
	h = ah
am:
	if h == 0 {
		i = ah
		goto an
	}
	cN = int32(*(*uint16)(unsafe.Add(a, uint32(d+h)+6)))
	i = cN
an:
	if i == 0 {
		goto v
	}
	O = *(*int32)(unsafe.Add(a, uint32(d+i<<2&28)+uint32(_consts[42])))
	if int32(uint32(O)>>16) != i {
		goto v
	}
	cO = *(*int32)(unsafe.Add(a, uint32(d+h)+12))
	ai = d + cO
	aj = O & 65535
	ak = aj << 3
	ee = int64(*(*uint8)(unsafe.Add(a, uint32(ai+aj+ak&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = ee
	gu = *(*float64)(unsafe.Add(a, uint32(ai+ak+O&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1568)) = gu
ao:
	bo = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = bo
	eh = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = ei
	Fn9881(m, b+1536, b+1120, b+1104)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	co = *(*float64)(unsafe.Add(a, uint32(b)+1536))
	bq = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	if bq != 1 {
		goto ap
	}
	if base.F64_ne(co, float64(40)) != 0 {
		goto c
	}
	goto f
ab:
	if bn == 0 {
		goto c
	}
	eb = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = ec
	cM = Fn10003(m, b+1152)
	a = m.M
	if cM == 0 {
		goto c
	}
	goto q
al:
	h = base.I32_trunc_sat_f64_u(gt)
	goto am
v:
	ef = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = eg
	Fn9162(m, b+1568, b+1136, 264792, 3478416)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	goto ao
ap:
	if base.I32_wrap_i64(bq) != 1 {
		goto c
	}
	if base.I32_trunc_sat_f64_u(co) == 40 {
		goto f
	}
	goto c
ac:
	j = base.I32_trunc_sat_f64_u(gv)
	goto ad
r:
	ep = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = eq
	Fn9162(m, b+1568, b+1072, 245184, 3478488)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	goto af
s:
	ap = 0
	gx = *(*float64)(unsafe.Add(a, uint32(l2)))
	ev = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ev == 7 {
		goto aq
	}
	l = ap
ar:
	if l == 0 {
		n = ap
		goto as
	}
	cX = int32(*(*uint16)(unsafe.Add(a, uint32(d+l)+6)))
	n = cX
as:
	if n == 0 {
		goto w
	}
	Q = *(*int32)(unsafe.Add(a, uint32(d+n<<2&28)+uint32(_consts[43])))
	if int32(uint32(Q)>>16) != n {
		goto w
	}
	cY = *(*int32)(unsafe.Add(a, uint32(d+l)+12))
	aq = d + cY
	ar = Q & 65535
	as = ar << 3
	ew = int64(*(*uint8)(unsafe.Add(a, uint32(aq+ar+as&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = ew
	gy = *(*float64)(unsafe.Add(a, uint32(aq+as+Q&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1568)) = gy
at:
	bw = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = bw
	ez = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = eA
	Fn9881(m, b+1760, b+976, b+960)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	at = 0
	gz = *(*float64)(unsafe.Add(a, uint32(l2)))
	eB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if eB == 7 {
		goto au
	}
	o = at
av:
	if o == 0 {
		p = at
		goto aw
	}
	c1 = int32(*(*uint16)(unsafe.Add(a, uint32(d+o)+6)))
	p = c1
aw:
	if p == 0 {
		goto x
	}
	R = *(*int32)(unsafe.Add(a, uint32(d+p<<2&28)+uint32(_consts[44])))
	if int32(uint32(R)>>16) != p {
		goto x
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(d+o)+12))
	au = d + c2
	av = R & 65535
	aw = av << 3
	eC = int64(*(*uint8)(unsafe.Add(a, uint32(au+av+aw&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = eC
	gA = *(*float64)(unsafe.Add(a, uint32(au+aw+R&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1568)) = gA
ax:
	by = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = bz
	bA = 4688838062153662464
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = bA
	bB = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = bB
	bC = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = bC
	bD = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = bz
	eF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = eI
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = bD
	Fn9933(m, b+1568, b+928, b+912, b+896, b+880, b+864)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	goto b
ag:
	if bv == 0 {
		goto t
	}
	et = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = eu
	cW = Fn10003(m, b+1008)
	a = m.M
	if cW == 0 {
		goto t
	}
	goto s
aq:
	l = base.I32_trunc_sat_f64_u(gx)
	goto ar
w:
	ex = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = ey
	Fn9162(m, b+1568, b+992, 296456, 3478560)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	goto at
au:
	o = base.I32_trunc_sat_f64_u(gz)
	goto av
x:
	eD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = eE
	Fn9162(m, b+1568, b+944, 267784, 3478632)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	goto ax
ah:
	q = base.I32_trunc_sat_f64_u(gB)
	goto ai
u:
	eL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = eM
	Fn9162(m, b+1568, b+848, 296400, 3478704)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	goto ak
J:
	s = base.I32_trunc_sat_f64_u(gD)
	goto K
m:
	eT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = eU
	Fn9162(m, b+1568, b+800, 267832, 3478776)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	goto M
n:
	aF = 0
	gF = *(*float64)(unsafe.Add(a, uint32(l2)))
	eZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if eZ == 7 {
		goto ay
	}
	u = aF
az:
	if u == 0 {
		v = aF
		goto aA
	}
	de = int32(*(*uint16)(unsafe.Add(a, uint32(c+u)+6)))
	v = de
aA:
	if v == 0 {
		goto y
	}
	U = *(*int32)(unsafe.Add(a, uint32(c+v<<2&28)+uint32(_consts[45])))
	if int32(uint32(U)>>16) != v {
		goto y
	}
	df = *(*int32)(unsafe.Add(a, uint32(c+u)+12))
	aG = c + df
	aH = U & 65535
	aI = aH << 3
	e0 = int64(*(*uint8)(unsafe.Add(a, uint32(aG+aH+aI&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = e0
	gG = *(*float64)(unsafe.Add(a, uint32(aG+aI+U&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1568)) = gG
aB:
	bL = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bL
	e3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = e4
	Fn9881(m, b+1424, b+704, b+688)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	bN = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	if 1 < uint64(bN+-1) {
		goto aC
	}
	ct = *(*float64)(unsafe.Add(a, uint32(b)+1424))
	cu = float64(0)
	if base.F64_gt(ct, cu)|base.F64_lt(ct, cu) == 1 {
		goto d
	}
z:
	e7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = e8
	aJ = 0
	gH = *(*float64)(unsafe.Add(a, uint32(l2)))
	e9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if e9 == 7 {
		goto aD
	}
	w = aJ
aE:
	if w == 0 {
		x = aJ
		goto aF
	}
	dj = int32(*(*uint16)(unsafe.Add(a, uint32(c+w)+6)))
	x = dj
aF:
	if x == 0 {
		goto A
	}
	V = *(*int32)(unsafe.Add(a, uint32(c+x<<2&28)+uint32(_consts[46])))
	if int32(uint32(V)>>16) != x {
		goto A
	}
	dk = *(*int32)(unsafe.Add(a, uint32(c+w)+12))
	aK = c + dk
	aL = V & 65535
	aM = aL << 3
	fa = int64(*(*uint8)(unsafe.Add(a, uint32(aK+aL+aM&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = fa
	gI = *(*float64)(unsafe.Add(a, uint32(aK+aM+V&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1568)) = gI
aG:
	bO = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = bP
	bQ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = bQ
	bR = 4688838611909476352
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bO
	fd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	fe = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = fe
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = fd
	Fn9870(m, b+1408, b+640, b+624, b+608)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	bS = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	if 1 < uint64(bS+-1) {
		goto aH
	}
	cv = *(*float64)(unsafe.Add(a, uint32(b)+1408))
	cw = float64(0)
	if base.F64_gt(cv, cw)|base.F64_lt(cv, cw) != 1 {
		goto g
	}
e:
	fI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = fI
	fJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = fJ
	a0 = 0
	gQ = *(*float64)(unsafe.Add(a, uint32(l2)))
	fK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if fK == 7 {
		goto aI
	}
	E = a0
aJ:
	if E == 0 {
		F = a0
		goto aK
	}
	dC = int32(*(*uint16)(unsafe.Add(a, uint32(c+E)+6)))
	F = dC
aK:
	if F == 0 {
		goto B
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c+F<<2&28)+uint32(_consts[47])))
	if int32(uint32(Z)>>16) != F {
		goto B
	}
	dD = *(*int32)(unsafe.Add(a, uint32(c+E)+12))
	a1 = c + dD
	a2 = Z & 65535
	a3 = a2 << 3
	fL = int64(*(*uint8)(unsafe.Add(a, uint32(a1+a2+a3&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = fL
	gR = *(*float64)(unsafe.Add(a, uint32(a1+a3+Z&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1568)) = gR
aL:
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = b2
	b3 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = b3
	b4 = 4688824455697268736
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = b1
	fO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	fP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = b3
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = fP
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = fO
	Fn9870(m, b+1344, b+352, b+336, b+320)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	if 1 < uint64(b5+-1) {
		goto aM
	}
	cz = *(*float64)(unsafe.Add(a, uint32(b)+1344))
	cA = float64(0)
	if base.F64_gt(cz, cA)|base.F64_lt(cz, cA) != 1 {
		goto h
	}
C:
	f0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = f0
	f1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = f1
	Fn9907(m, b+1568, b+192)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	a8 = 0
	gU = *(*float64)(unsafe.Add(a, uint32(l2)))
	f2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if f2 == 7 {
		goto aN
	}
	I = a8
aO:
	if I == 0 {
		J = a8
		goto aP
	}
	dM = int32(*(*uint16)(unsafe.Add(a, uint32(c+I)+6)))
	J = dM
aP:
	if J == 0 {
		goto D
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c+J<<2&28)+uint32(_consts[48])))
	if int32(uint32(ab)>>16) != J {
		goto D
	}
	dN = *(*int32)(unsafe.Add(a, uint32(c+I)+12))
	a9 = c + dN
	ba = ab & 65535
	bb = ba << 3
	f3 = int64(*(*uint8)(unsafe.Add(a, uint32(a9+ba+bb&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = f3
	gV = *(*float64)(unsafe.Add(a, uint32(a9+bb+ab&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1568)) = gV
aQ:
	cc = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = cd
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cd
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cc
	f6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = f6
	f7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = f7
	Fn9881(m, b+1760, b+160, b+144)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	goto O
N:
	if bK == 0 {
		goto d
	}
	eX = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = eY
	dd = Fn10003(m, b+736)
	a = m.M
	if dd == 0 {
		goto d
	}
	goto n
ay:
	u = base.I32_trunc_sat_f64_u(gF)
	goto az
y:
	e1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = e2
	Fn9162(m, b+1568, b+720, 267976, 3478848)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	goto aB
aC:
	if bN == 0 {
		goto z
	}
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = e6
	di = Fn10003(m, b+672)
	a = m.M
	if di != 0 {
		goto d
	}
	goto z
aD:
	w = base.I32_trunc_sat_f64_u(gH)
	goto aE
A:
	fb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = fc
	Fn9162(m, b+1568, b+656, 245184, 3478920)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	goto aG
g:
	aN = 0
	gJ = *(*float64)(unsafe.Add(a, uint32(l2)))
	fh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if fh == 7 {
		goto aR
	}
	y = aN
aS:
	if y == 0 {
		z = aN
		goto aT
	}
	do = int32(*(*uint16)(unsafe.Add(a, uint32(c+y)+6)))
	z = do
aT:
	if z == 0 {
		goto E
	}
	W = *(*int32)(unsafe.Add(a, uint32(c+z<<2&28)+uint32(_consts[49])))
	if int32(uint32(W)>>16) != z {
		goto E
	}
	dp = *(*int32)(unsafe.Add(a, uint32(c+y)+12))
	aO = c + dp
	aP = W & 65535
	aQ = aP << 3
	fi = int64(*(*uint8)(unsafe.Add(a, uint32(aO+aP+aQ&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = fi
	gK = *(*float64)(unsafe.Add(a, uint32(aO+aQ+W&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1568)) = gK
aU:
	bT = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = bU
	bV = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = bV
	bW = 4688824455697268736
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = bW
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bT
	fl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	fm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bW
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bV
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = fm
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = fl
	Fn9870(m, b+1376, b+560, b+544, b+528)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	bX = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	if 1 < uint64(bX+-1) {
		goto aV
	}
	cx = *(*float64)(unsafe.Add(a, uint32(b)+1376))
	cy = float64(0)
	if base.F64_gt(cx, cy)|base.F64_lt(cx, cy) != 1 {
		goto i
	}
	goto e
aH:
	if bS == 0 {
		goto g
	}
	ff = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = fg
	dn = Fn10003(m, b+592)
	a = m.M
	if dn != 0 {
		goto e
	}
	goto g
aR:
	y = base.I32_trunc_sat_f64_u(gJ)
	goto aS
E:
	fj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = fj
	fk = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = fk
	Fn9162(m, b+1568, b+576, 245184, 3478992)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	goto aU
i:
	aR = 0
	gL = *(*float64)(unsafe.Add(a, uint32(l2)))
	fp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if fp == 7 {
		goto aW
	}
	A = aR
aX:
	if A == 0 {
		B = aR
		goto aY
	}
	dt = int32(*(*uint16)(unsafe.Add(a, uint32(c+A)+6)))
	B = dt
aY:
	if B == 0 {
		goto F
	}
	X = *(*int32)(unsafe.Add(a, uint32(c+B<<2&28)+uint32(_consts[50])))
	if int32(uint32(X)>>16) != B {
		goto F
	}
	du = *(*int32)(unsafe.Add(a, uint32(c+A)+12))
	aS = c + du
	aT = X & 65535
	aU = aT << 3
	fq = int64(*(*uint8)(unsafe.Add(a, uint32(aS+aT+aU&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = fq
	gM = *(*float64)(unsafe.Add(a, uint32(aS+aU+X&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1568)) = gM
aZ:
	ft = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = fu
	aV = c + l1
	gN = *(*float64)(unsafe.Add(a, uint32(aV)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+1664)) = gN
	bY = int64(*(*uint8)(unsafe.Add(a, uint32(aV)+144)))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bY
	fv = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = fv
	Fn10157(m, b+1648, b+480, 235152, 3479136)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	aW = 0
	gO = *(*float64)(unsafe.Add(a, uint32(l2)))
	fw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if fw == 7 {
		goto a0
	}
	C = aW
a1:
	if C == 0 {
		D = aW
		goto a2
	}
	dx = int32(*(*uint16)(unsafe.Add(a, uint32(c+C)+6)))
	D = dx
a2:
	if D == 0 {
		goto G
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c+D<<2&28)+uint32(_consts[51])))
	if int32(uint32(Y)>>16) != D {
		goto G
	}
	dy = *(*int32)(unsafe.Add(a, uint32(c+C)+12))
	aX = c + dy
	aY = Y & 65535
	aZ = aY << 3
	fx = int64(*(*uint8)(unsafe.Add(a, uint32(aX+aY+aZ&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = fx
	gP = *(*float64)(unsafe.Add(a, uint32(aX+aZ+Y&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1568)) = gP
a3:
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = b0
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = b0
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bZ
	Fn10157(m, b+1616, b+448, 262944, 3479280)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	fA = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = fB
	fC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	fD = *(*int64)(unsafe.Add(a, uint32(l2)))
	fE = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = fE
	fF = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = fH
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = fD
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = fC
	Fn9876(m, b+1568, b+432, b+416, b+400, b+384)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	goto e
aV:
	if bX == 0 {
		goto i
	}
	fn = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = fo
	ds = Fn10003(m, b+512)
	a = m.M
	if ds != 0 {
		goto e
	}
	goto i
aW:
	A = base.I32_trunc_sat_f64_u(gL)
	goto aX
F:
	fr = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = fs
	Fn9162(m, b+1568, b+496, 245448, 3479064)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	goto aZ
a0:
	C = base.I32_trunc_sat_f64_u(gO)
	goto a1
G:
	fy = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = fy
	fz = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = fz
	Fn9162(m, b+1568, b+464, 245536, 3479208)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	goto a3
aI:
	E = base.I32_trunc_sat_f64_u(gQ)
	goto aJ
B:
	fM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = fM
	fN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = fN
	Fn9162(m, b+1568, b+368, 245184, 3479352)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	goto aL
h:
	a4 = 0
	gS = *(*float64)(unsafe.Add(a, uint32(l2)))
	fS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if fS == 7 {
		goto a4
	}
	G = a4
a5:
	if G == 0 {
		H = a4
		goto a6
	}
	dH = int32(*(*uint16)(unsafe.Add(a, uint32(c+G)+6)))
	H = dH
a6:
	if H == 0 {
		goto H
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c+H<<2&28)+uint32(_consts[52])))
	if int32(uint32(aa)>>16) != H {
		goto H
	}
	dI = *(*int32)(unsafe.Add(a, uint32(c+G)+12))
	a5 = c + dI
	a6 = aa & 65535
	a7 = a6 << 3
	fT = int64(*(*uint8)(unsafe.Add(a, uint32(a5+a6+a7&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = fT
	gT = *(*float64)(unsafe.Add(a, uint32(a5+a7+aa&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1568)) = gT
a7:
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = b7
	b8 = 4688839161665290240
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = b8
	b9 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = b9
	ca = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = ca
	cb = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = cb
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = b6
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = b7
	fW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = fW
	fX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = fX
	fY = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = fY
	fZ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = fZ
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = b8
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = b9
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ca
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cb
	Fn9933(m, b+1568, b+272, b+256, b+240, b+224, b+208)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	goto C
aM:
	if b5 == 0 {
		goto h
	}
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = fR
	dG = Fn10003(m, b+304)
	a = m.M
	if dG != 0 {
		goto C
	}
	goto h
a4:
	G = base.I32_trunc_sat_f64_u(gS)
	goto a5
H:
	fU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = fV
	Fn9162(m, b+1568, b+288, 267784, 3479424)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	goto a7
aN:
	I = base.I32_trunc_sat_f64_u(gU)
	goto aO
D:
	f4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = f4
	f5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = f5
	Fn9162(m, b+1568, b+176, 296400, 3479496)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	goto aQ
P:
	K = base.I32_trunc_sat_f64_u(gW)
	goto Q
o:
	gc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = gc
	gd = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = gd
	Fn9162(m, b+1568, b+128, 245184, 3479568)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	goto S
T:
	if ci == 0 {
		goto b
	}
	gg = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = gg
	gh = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = gh
	dU = Fn10003(m, b+64)
	a = m.M
	if dU == 0 {
		goto b
	}
	goto U
V:
	Fn10017(m, 42, 96824)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5330(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var bW, b, bX, bY, y, bZ, b0, b1, b2, b3, ai, v, b4, o, h, p int32
	var q, aj, b5, z, b6, i, j, k, l, b7, ak, al, b8, b9, ca, Q int32
	var cb, A, cc, am, cd, ce, d, r, e, f, R, cf, an, B, cg, C int32
	var S, ch, ao, ap, aq, ci, cj, ar, as, ck, cl, at, D, cm, E, T int32
	var cn, au, av, aw, co, cp, cq, cr, cs, ct, cu, ax, ay, az, s, aA int32
	var cv, cw, cx, cy, cz, cA, cB, cC, cD, aB, U, cE, cF, cG, cH, cI int32
	var cJ, cK, cL, cM, aC, aD, t, aE, cN, cO, aF, u, aG, cP, cQ, F int32
	var cR, aH, cS, cT, cU, V, cV, cW, cX, G, cY, aI, w, H, cZ, g int32
	var aJ, c0, c1, c2, c3, c4, c5, c6, c7 int32
	var c, aK, W, c8, c9, da, X, db, dc, aL, dd, de, df, dg, dh, aM int64
	var I, di, dj, dk, dl, dm, dn, do, dp, dq, aN, aO, dr, ds, J, dt int64
	var du, dv, aP, Y, dw, dx, dy, dz, aQ, aR, aS, aT, aU, dA, dB, dC int64
	var dD, dE, dF, dG, dH, dI, aV, dJ, dK, dL, dM, dN, dO, Z, dP, dQ int64
	var dR, x, dS, dT, dU, aW, K, dV, aX, aY, dW, dX, dY, dZ, d0, aZ int64
	var a0, a1, d1, d2, d3, d4, a2, d5, d6, d7, d8, a3, a4, d9, ea, a5 int64
	var eb, ec, ed, L, a6, a7, ee, ef, a8, eg, eh, a9, ei, ej, ek, el int64
	var em, ba, en, eo, ep, bb, bc, eq, er, es, et, eu, ev, ew, ex, bd int64
	var be, ey, bf, bg, ez, eA, bh, eB, bi, bj, eC, bk, eD, eE, bl, eF int64
	var bm, eG, eH, eI, eJ, eK, aa, eL, eM, eN, eO, eP, bn, eQ, eR, eS int64
	var eT, eU, eV, eW, bo, eX, eY, eZ, N, e0, e1, e2, e3, e4, e5, e6 int64
	var e7, bp, e8, bq, br, e9, fa, fb, fc, fd, fe, bs, bt, ff, fg, ab int64
	var fh, bu, fi, fj, fk, fl, fm, fn, fo, fp, fq, fr, fs, ft, fu, fv int64
	var O, fw, fx, fy, fz, fA, fB, bv, fC, fD, fE, fF, bw, bx, fG, fH int64
	var by, bz, bA, fI, ac, fJ, fK, fL, fM, fN, fO int64
	var bB, fP, bC, fQ, P, bD, bE, bF, fR, ad, bG, bH, ae, bI, fS, fT float64
	var fU, bJ, af, bK, fV, fW, fX, ag, fY, fZ, f0, f1, f2, f3, f4, f5 float64
	var f6, bL, bM, bN, f7, bO, bP, f8, f9, bQ, bR, ga, gb, gc, bS, gd float64
	var bT, ge, gf, ah, gg, gh, gi, gj, gk, gl, n, gm, bU, bV float64
	_ = cx
	bW = m.G0
	b = bW - 3920
	m.G0 = b
	if 33030144 <= uint32(b+1856) {
		goto l
	}
	bX = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(bX-(b+1856)) < 131073 {
		goto l
	}
	Fn8678(m, b+1856)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
l:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = c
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
	y = Fn10114(m, l1, 1)
	a = m.M
	bZ = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if bZ != 0 {
		goto y
	}
	b0 = *(*int32)(unsafe.Add(a, _consts[55]))
	if b0 != 0 {
		bB = float64(87896)
		goto z
	}
	b1 = Fn9380(m)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	bB = base.F64_convert_i32_u(b1)
z:
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = 6
	*(*float64)(unsafe.Add(a, uint32(l5))) = bB
y:
	aK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if aK == 0 {
		goto A
	}
	if aK != 7 {
		goto m
	}
	fP = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.I32_trunc_sat_f64_u(fP) != 0 {
		goto m
	}
A:
	b3 = 0
	ai = *(*int32)(unsafe.Add(a, _consts[5]))
	v = ai + y
	*(*uint8)(unsafe.Add(a, uint32(v)+16)) = uint8(b3)
	W = 0
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = W
	i = ai
	j = v
	k = v + 16
	l = v + 8
e:
	aL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if 1 < uint64(aL+-1) {
		goto B
	}
	bE = *(*float64)(unsafe.Add(a, uint32(l3)))
	bF = float64(0)
	if base.F64_gt(bE, bF)|base.F64_lt(bE, bF) == 1 {
		goto n
	}
	d = i
	r = j
	e = k
	f = l
c:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	af = *(*float64)(unsafe.Add(a, uint32(f)))
	*(*float64)(unsafe.Add(a, uint32(b)+3904)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+3912)) = base.I64_extend_i32_u(R) & 255
	if 1 < uint32((R+-1)&255) {
		goto C
	}
	bK = float64(0)
	if base.F64_gt(af, bK)|base.F64_lt(af, bK) == 1 {
		goto o
	}
f:
	n = *(*float64)(unsafe.Add(a, uint32(l4)))
	O = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if O&-129 != 67 {
		goto D
	}
	G = -32
E:
	cY = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[53])))
	if cY != base.I32_trunc_sat_f64_u(n) {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[54]))) = 0
F:
	aI = G + 4
	if aI != 0 {
		G = aI
		goto E
	}
D:
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = O
	*(*float64)(unsafe.Add(a, uint32(b)+1824)) = n
	fw = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = fx
	w = b + 1184
	H = b + 120
	cZ = m.G0
	g = cZ - 48
	m.G0 = g
	aJ = *(*int32)(unsafe.Add(a, uint32(H)+8))
	if aJ == 6 {
		goto G
	}
	if aJ != 33 {
		goto H
	}
	fy = *(*int64)(unsafe.Add(a, uint32(H)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = fy
	fz = *(*int64)(unsafe.Add(a, uint32(H)))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = fz
	Fn8721(m, g+32, g+16)
	a = m.M
	fA = *(*int64)(unsafe.Add(a, uint32(g)+40))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(g)+32))
	*(*int64)(unsafe.Add(a, uint32(g))) = fB
	Fn8779(m, w, g)
	a = m.M
p:
	m.G0 = g + 48
	bv = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	if 1 < uint64(bv+-1) {
		goto I
	}
	bU = *(*float64)(unsafe.Add(a, uint32(b)+1184))
	bV = float64(0)
	if base.F64_gt(bU, bV)|base.F64_lt(bU, bV) == 1 {
		goto q
	}
r:
	Fn10017(m, 42, 243456)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
m:
	c8 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = c9
	Fn10157(m, b+1824, b+1160, 128032, 4328520)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	da = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	o = *(*int32)(unsafe.Add(a, _consts[5]))
	h = o + y
	X = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(X)
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = da
	bC = *(*float64)(unsafe.Add(a, uint32(b)+1840))
	*(*float64)(unsafe.Add(a, uint32(h)+8)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = X
	p = h + 16
	q = h + 8
	aj = base.I32_wrap_i64(X)
	if uint32(aj) < 3 {
		P = bC
		z = aj
		goto J
	}
	Fn10056(m, y)
	a = m.M
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	fQ = *(*float64)(unsafe.Add(a, uint32(q)))
	P = fQ
	z = b5
J:
	*(*float64)(unsafe.Add(a, uint32(b)+3904)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+3912)) = base.I64_extend_i32_u(z) & 255
	if 1 < uint32((z+-1)&255) {
		goto K
	}
	bD = float64(0)
	if base.F64_gt(P, bD)|base.F64_lt(P, bD) != 1 {
		i = o
		j = h
		k = p
		l = q
		goto e
	}
	d = o
	r = h
	e = p
	f = q
	goto c
K:
	if z&255 == 0 {
		i = o
		j = h
		k = p
		l = q
		goto e
	}
	db = *(*int64)(unsafe.Add(a, uint32(b)+3912))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(b)+3904))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = dc
	b6 = Fn10003(m, b+1144)
	a = m.M
	if b6 != 0 {
		d = o
		r = h
		e = p
		f = q
		goto c
	}
	i = o
	j = h
	k = p
	l = q
	goto e
n:
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = 37
	ak = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*float64)(unsafe.Add(a, uint32(b)+1840)) = base.F64_convert_i32_u(ak)
	al = i + ak
	df = int64(*(*uint8)(unsafe.Add(a, uint32(al)+128)))
	fR = *(*float64)(unsafe.Add(a, uint32(al)+120))
	*(*float64)(unsafe.Add(a, uint32(b)+1824)) = fR
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = dh
	b8 = *(*int32)(unsafe.Add(a, _consts[26]))
	b9 = Fn10113(m, b8+4027, y)
	a = m.M
	aM = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = aM
	*(*float64)(unsafe.Add(a, uint32(b)+1792)) = base.F64_convert_i32_u(b9)
	I = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = I
	di = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = dl
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = aM
	dm = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = dm
	Fn9876(m, b+3904, b+1112, b+1096, b+1080, b+1064)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = 4691999295522471936
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	ad = *(*float64)(unsafe.Add(a, uint32(l)))
	*(*float64)(unsafe.Add(a, uint32(b)+3904)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+3912)) = base.I64_extend_i32_u(Q) & 255
	if 1 < uint32((Q+-1)&255) {
		goto L
	}
	bG = float64(0)
	if base.F64_gt(ad, bG)|base.F64_lt(ad, bG) != 1 {
		goto g
	}
M:
	aN = 4692000532473053184
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = aN
	aO = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = aO
	dr = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = ds
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = aO
	Fn10122(m, b+3904, b+1032, b+1016)
	a = m.M
	J = *(*int64)(unsafe.Add(a, uint32(b)+3912))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = J
	dt = *(*int64)(unsafe.Add(a, uint32(b)+3904))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = dv
	bH = *(*float64)(unsafe.Add(a, uint32(b)+1776))
	if J&-129 != 67 {
		bI = bH
		Y = J
		goto N
	}
	ae = bH
	aP = J
O:
	A = -32
P:
	cc = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[53])))
	if cc != base.I32_trunc_sat_f64_u(ae) {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[54]))) = 0
Q:
	am = A + 4
	if am != 0 {
		A = am
		goto P
	}
	bI = ae
	Y = aP
N:
	*(*float64)(unsafe.Add(a, uint32(b)+1824)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = Y
	if Y&4294967167 != 67 {
		goto R
	}
	dw = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+3912)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+3904)) = dx
S:
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+3912))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+3904))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = aR
	aS = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = 4687606746569506816
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = 4662254757212061696
	Fn10143(m, b+1792, 3, b+1360)
	a = m.M
	aT = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	aU = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	if aU&4294967167 != 67 {
		goto T
	}
	if aT&4294967167 != 67 {
		goto h
	}
	dA = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = dD
	Fn10122(m, b+3904, b+952, b+936)
	a = m.M
U:
	dI = *(*int64)(unsafe.Add(a, uint32(b)+3912))
	fU = *(*float64)(unsafe.Add(a, uint32(b)+3904))
	bJ = fU
	aV = dI
V:
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = aV
	*(*float64)(unsafe.Add(a, uint32(l4))) = bJ
	d = i
	r = j
	e = k
	f = l
	goto c
B:
	if aL == 0 {
		d = i
		r = j
		e = k
		f = l
		goto c
	}
	dd = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = de
	b7 = Fn10003(m, b+1128)
	a = m.M
	if b7 == 0 {
		d = i
		r = j
		e = k
		f = l
		goto c
	}
	goto n
g:
	dp = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = dq
	ae = float64(480544)
	aP = 195
	goto O
L:
	if Q&255 == 0 {
		goto g
	}
	dn = *(*int64)(unsafe.Add(a, uint32(b)+3912))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(b)+3904))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = do
	cb = Fn10003(m, b+1048)
	a = m.M
	if cb != 0 {
		goto M
	}
	goto g
R:
	dy = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = dz
	Fn9072(m, b+3904, b+1000)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	goto S
h:
	dE = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = dH
	Fn9559(m, b+3904, b+984, b+968)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	goto U
T:
	if aU != 1 {
		goto h
	}
	if aT != 1 {
		goto h
	}
	fS = *(*float64)(unsafe.Add(a, uint32(b)+1840))
	fT = *(*float64)(unsafe.Add(a, uint32(b)+1792))
	bJ = base.F64_add(fS, fT)
	aV = 1
	goto V
o:
	an = 0
	fV = *(*float64)(unsafe.Add(a, uint32(l2)))
	dL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dL == 7 {
		goto W
	}
	B = an
X:
	if B == 0 {
		C = an
		goto Y
	}
	cg = int32(*(*uint16)(unsafe.Add(a, uint32(d+B)+6)))
	C = cg
Y:
	if C == 0 {
		goto s
	}
	S = *(*int32)(unsafe.Add(a, uint32(d+C<<2&28)+uint32(_consts[56])))
	if int32(uint32(S)>>16) != C {
		goto s
	}
	ch = *(*int32)(unsafe.Add(a, uint32(d+B)+12))
	ao = d + ch
	ap = S & 65535
	aq = ap << 3
	dM = int64(*(*uint8)(unsafe.Add(a, uint32(ao+ap+aq&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3912)) = dM
	fW = *(*float64)(unsafe.Add(a, uint32(ao+aq+S&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3904)) = fW
Z:
	Z = *(*int64)(unsafe.Add(a, uint32(b)+3912))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = Z
	dP = *(*int64)(unsafe.Add(a, uint32(b)+3904))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = dP
	if Z == 0 {
		goto t
	}
	if Z != 7 {
		goto aa
	}
	fX = *(*float64)(unsafe.Add(a, uint32(b)+1840))
	if base.I32_trunc_sat_f64_u(fX) == 0 {
		goto t
	}
aa:
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = dR
	Fn10157(m, b+3904, b+888, 316072, 4328880)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+3912))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = x
	dS = *(*int64)(unsafe.Add(a, uint32(b)+3904))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = dU
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = 37
	ag = *(*float64)(unsafe.Add(a, uint32(b)+1824))
	ar = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*float64)(unsafe.Add(a, uint32(b)+1824)) = base.F64_convert_i32_u(ar)
	as = d + ar
	aW = int64(*(*uint8)(unsafe.Add(a, uint32(as)+48)))
	fY = *(*float64)(unsafe.Add(a, uint32(as)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+1808)) = fY
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = aW
	K = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = aW
	dV = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = dV
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = K
	Fn9881(m, b+3904, b+872, b+856)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	aX = *(*int64)(unsafe.Add(a, uint32(b)+3912))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+3904))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = aX
	Fn10157(m, b+3904, b+840, 315992, 4328952)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	dW = *(*int64)(unsafe.Add(a, uint32(b)+3912))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = dW
	fZ = *(*float64)(unsafe.Add(a, uint32(b)+3904))
	*(*float64)(unsafe.Add(a, uint32(b)+1760)) = fZ
	at = 0
	f0 = *(*float64)(unsafe.Add(a, uint32(l2)))
	dX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dX == 7 {
		goto ab
	}
	D = at
ac:
	if D == 0 {
		E = at
		goto ad
	}
	cm = int32(*(*uint16)(unsafe.Add(a, uint32(d+D)+6)))
	E = cm
ad:
	if E == 0 {
		goto u
	}
	T = *(*int32)(unsafe.Add(a, uint32(d+E<<2&28)+uint32(_consts[57])))
	if int32(uint32(T)>>16) != E {
		goto u
	}
	cn = *(*int32)(unsafe.Add(a, uint32(d+D)+12))
	au = d + cn
	av = T & 65535
	aw = av << 3
	dY = int64(*(*uint8)(unsafe.Add(a, uint32(au+av+aw&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+3912)) = dY
	f1 = *(*float64)(unsafe.Add(a, uint32(au+aw+T&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3904)) = f1
ae:
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+3912))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+3904))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = aZ
	a1 = int64(*(*uint8)(unsafe.Add(a, uint32(e))))
	f2 = *(*float64)(unsafe.Add(a, uint32(f)))
	*(*float64)(unsafe.Add(a, uint32(b)+1712)) = f2
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = a1
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = d1
	Fn10157(m, b+1696, b+808, 128016, 4329096)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = d3
	Fn10157(m, b+3904, b+792, 222232, 4329168)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+3912))
	f3 = *(*float64)(unsafe.Add(a, uint32(b)+3904))
	a2 = int64(*(*uint8)(unsafe.Add(a, uint32(e))))
	f4 = *(*float64)(unsafe.Add(a, uint32(f)))
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = f4
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = a2
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = d5
	Fn10157(m, b+1664, b+776, 128016, 4329240)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = d7
	Fn10157(m, b+1648, b+760, 222240, 4329312)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	if d8 != 1 {
		goto af
	}
	f5 = *(*float64)(unsafe.Add(a, uint32(b)+1648))
	ax = 1
	bL = base.F64_add(f5, float64(1))
ag:
	ay = base.I32_trunc_sat_f64_u(ag)
	az = 2
	Fn9120(m, b+1632, az)
	a = m.M
	bM = *(*float64)(unsafe.Add(a, uint32(b)+1632))
	s = d + base.I32_trunc_sat_f64_u(bM)
	*(*uint8)(unsafe.Add(a, uint32(s)+16)) = uint8(d4)
	*(*uint8)(unsafe.Add(a, uint32(s)+17)) = uint8(ax)
	*(*float64)(unsafe.Add(a, uint32(s)+32)) = bL
	*(*float64)(unsafe.Add(a, uint32(s)+24)) = f3
	*(*uint16)(unsafe.Add(a, uint32(s))) = uint16(az)
	aA = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[58])))
	if aA != 0 {
		goto ah
	}
	cv = Fn10115(m, 480656)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1312)) = base.F64_convert_i32_u(cv)
	a5 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = a5
	eb = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = ed
	Fn9394(m, b+3904, b+712, 2293512, b+696)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
ai:
	if ay != 0 {
		goto aj
	}
	bN = float64(1)
ak:
	L = 0
	cx = base.B2i32(x == L)
	if ay != 0 {
		goto al
	}
	a6 = 2
am:
	a7 = int64(*(*uint8)(unsafe.Add(a, uint32(e))))
	f7 = *(*float64)(unsafe.Add(a, uint32(f)))
	*(*float64)(unsafe.Add(a, uint32(b)+1616)) = f7
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = a7
	ee = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	Fn10157(m, b+1600, b+680, 128040, 4329384)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	if 1 < uint64(a8+-1) {
		goto an
	}
	bO = *(*float64)(unsafe.Add(a, uint32(b)+1600))
	bP = float64(0)
	if base.F64_gt(bO, bP)|base.F64_lt(bO, bP) == 1 {
		goto v
	}
b:
	bd = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = bd
ao:
	if x == L {
		goto ap
	}
	ah = ag
aq:
	if x == L {
		goto ar
	}
	aa = x
as:
	eL = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = eM
	aF = 2
	Fn9120(m, b+3904, aF)
	a = m.M
	eN = *(*int64)(unsafe.Add(a, uint32(b)+3904))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(b)+3912))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = eO
	gg = *(*float64)(unsafe.Add(a, uint32(b)+1552))
	u = d + base.I32_trunc_sat_f64_u(gg)
	*(*uint8)(unsafe.Add(a, uint32(u)+16)) = uint8(ef)
	*(*float64)(unsafe.Add(a, uint32(u)+24)) = bM
	gh = *(*float64)(unsafe.Add(a, uint32(b)+1568))
	*(*float64)(unsafe.Add(a, uint32(u)+32)) = gh
	eP = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*uint8)(unsafe.Add(a, uint32(u)+17)) = uint8(eP)
	*(*uint16)(unsafe.Add(a, uint32(u))) = uint16(aF)
	aG = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[59])))
	if aG != 0 {
		goto at
	}
	cP = Fn10115(m, 480720)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1264)) = base.F64_convert_i32_u(cP)
	bn = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bn
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = eS
	Fn9394(m, b+3904, b+392, 2293656, b+376)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
au:
	eT = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = eU
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = aa
	*(*float64)(unsafe.Add(a, uint32(b)+1520)) = ah
	Fn9120(m, b+3904, 2)
	a = m.M
	eV = *(*int64)(unsafe.Add(a, uint32(b)+3904))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(b)+3912))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = eW
	gi = *(*float64)(unsafe.Add(a, uint32(b)+1504))
	F = d + base.I32_trunc_sat_f64_u(gi)
	*(*uint8)(unsafe.Add(a, uint32(F)+16)) = uint8(aa)
	*(*float64)(unsafe.Add(a, uint32(F)+24)) = ah
	cR = 1
	*(*uint16)(unsafe.Add(a, uint32(F))) = uint16(cR)
	aH = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[60])))
	if aH != 0 {
		goto av
	}
	cS = Fn10115(m, 480752)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1248)) = base.F64_convert_i32_u(cS)
	bo = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bo
	eX = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = eZ
	Fn9394(m, b+3904, b+360, 2293728, b+344)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
aw:
	N = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = N
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = e1
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = N
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = e7
	Fn9933(m, b+3904, b+328, b+312, b+296, b+280, b+264)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	bp = *(*int64)(unsafe.Add(a, uint32(b)+3912))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = bp
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+3904))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = e8
	V = base.I32_wrap_i64(bp)
	if V < 6 {
		goto i
	}
	gj = *(*float64)(unsafe.Add(a, uint32(b)+1488))
	if base.B2i32(V == 7)&base.B2i32(base.I32_trunc_sat_f64_u(gj) == 0) != 0 {
		goto i
	}
	if V|128 == 195 {
		goto i
	}
	bq = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = bq
	br = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = br
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = fa
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = br
	Fn9293(m, b+3904, b+248, b+232)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	fb = *(*int64)(unsafe.Add(a, uint32(b)+3912))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(b)+3904))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = fc
ax:
	bs = 4681420894151639040
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = bs
	bt = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bt
	ff = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = fg
	Fn9233(m, b+3904, b+216, b+200)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+3912))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = ab
	fh = *(*int64)(unsafe.Add(a, uint32(b)+3904))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = fh
	bu = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	if bu&4294967167 != 67 {
		goto ay
	}
	if ab&4294967167 != 67 {
		goto j
	}
	fi = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = fj
	fk = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = fl
	Fn10122(m, b+3904, b+152, b+136)
	a = m.M
	fm = *(*int64)(unsafe.Add(a, uint32(b)+3912))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(b)+3904))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = fn
w:
	fu = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(l4))) = fv
	goto f
C:
	if R&255 == 0 {
		goto f
	}
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+3912))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(b)+3904))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = dK
	cf = Fn10003(m, b+920)
	a = m.M
	if cf == 0 {
		goto f
	}
	goto o
W:
	B = base.I32_trunc_sat_f64_u(fV)
	goto X
s:
	dN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = dO
	Fn9162(m, b+3904, b+904, 455032, 4328808)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	goto Z
d:
	be = int64(*(*uint8)(unsafe.Add(a, uint32(e))))
	ga = *(*float64)(unsafe.Add(a, uint32(f)))
	*(*float64)(unsafe.Add(a, uint32(b)+1568)) = ga
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = be
	ey = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ey
	Fn10157(m, b+3904, b+520, 128040, 4329744)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	bf = *(*int64)(unsafe.Add(a, uint32(b)+3912))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+3904))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bf
	Fn10157(m, b+1536, b+504, 222232, 4329816)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	ez = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = eA
	bh = int64(*(*uint8)(unsafe.Add(a, uint32(e))))
	gb = *(*float64)(unsafe.Add(a, uint32(f)))
	*(*float64)(unsafe.Add(a, uint32(b)+1504)) = gb
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bh
	eB = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = eB
	Fn10157(m, b+3904, b+488, 128040, 4329888)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	bi = *(*int64)(unsafe.Add(a, uint32(b)+3912))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+3904))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bi
	Fn10157(m, b+1472, b+472, 222240, 4329960)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	eC = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	if eC != 1 {
		goto az
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = 1
	gc = *(*float64)(unsafe.Add(a, uint32(b)+1472))
	bS = base.F64_add(gc, float64(1))
	*(*float64)(unsafe.Add(a, uint32(b)+1456)) = bS
	aC = 1
	bT = bS
aA:
	aD = 2
	Fn9120(m, b+1440, aD)
	a = m.M
	ge = *(*float64)(unsafe.Add(a, uint32(b)+1440))
	t = d + base.I32_trunc_sat_f64_u(ge)
	gf = *(*float64)(unsafe.Add(a, uint32(b)+1520))
	*(*float64)(unsafe.Add(a, uint32(t)+24)) = gf
	eF = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*uint8)(unsafe.Add(a, uint32(t)+16)) = uint8(eF)
	*(*uint8)(unsafe.Add(a, uint32(t)+17)) = uint8(aC)
	*(*float64)(unsafe.Add(a, uint32(t)+32)) = bT
	*(*uint16)(unsafe.Add(a, uint32(t))) = uint16(aD)
	aE = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[61])))
	if aE != 0 {
		goto aB
	}
	cN = Fn10115(m, 480688)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1280)) = base.F64_convert_i32_u(cN)
	bm = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bm
	eG = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = eI
	Fn9394(m, b+3904, b+424, 2293584, b+408)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
aC:
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = eK
	goto ao
t:
	Fn10017(m, 42, 96968)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	D = base.I32_trunc_sat_f64_u(f0)
	goto ac
u:
	dZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = d0
	Fn9162(m, b+3904, b+824, 125304, 4329024)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	goto ae
af:
	a3 = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = a3
	a4 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = a4
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = ea
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = a4
	Fn9558(m, b+3904, b+744, b+728)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3912)))
	f6 = *(*float64)(unsafe.Add(a, uint32(b)+3904))
	ax = cu
	bL = f6
	goto ag
ah:
	*(*uint16)(unsafe.Add(a, uint32(s)+6)) = uint16(aA)
	goto ai
aj:
	bN = ag
	goto ak
al:
	a6 = L
	goto am
v:
	a9 = int64(*(*uint8)(unsafe.Add(a, uint32(e))))
	f8 = *(*float64)(unsafe.Add(a, uint32(f)))
	*(*float64)(unsafe.Add(a, uint32(b)+1584)) = f8
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = a9
	ei = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = ei
	Fn10157(m, b+1568, b+648, 128016, 4329456)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	ej = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = ek
	Fn10157(m, b+1552, b+632, 222232, 4329528)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	el = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = el
	em = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = em
	ba = int64(*(*uint8)(unsafe.Add(a, uint32(e))))
	f9 = *(*float64)(unsafe.Add(a, uint32(f)))
	*(*float64)(unsafe.Add(a, uint32(b)+1520)) = f9
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = ba
	en = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = en
	Fn10157(m, b+1504, b+616, 128040, 4329600)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	eo = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = ep
	Fn10157(m, b+1488, b+600, 222232, 4329672)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	bQ = *(*float64)(unsafe.Add(a, uint32(b)+1552))
	bb = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	bR = *(*float64)(unsafe.Add(a, uint32(b)+1488))
	bc = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	if bc != 1 {
		goto aD
	}
	if bb != 1 {
		goto b
	}
	if base.F64_eq(bQ, bR) != 0 {
		goto d
	}
	goto b
an:
	if a8 == 0 {
		goto b
	}
	eg = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = eh
	cz = Fn10003(m, b+664)
	a = m.M
	if cz == 0 {
		goto b
	}
	goto v
aD:
	aB = base.I32_wrap_i64(bb)
	U = base.I32_wrap_i64(bc)
	if U&-129 != 67 {
		goto aE
	}
	if aB&-129 == 67 {
		goto aF
	}
aE:
	if U != aB {
		goto b
	}
	if U != 4 {
		goto aG
	}
	eq = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = er
	es = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = es
	et = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = et
	cE = Fn10146(m, b+584, b+568)
	a = m.M
	if cE == 0 {
		goto d
	}
	goto b
aG:
	if base.I32_trunc_sat_f64_u(bQ) == base.I32_trunc_sat_f64_u(bR) {
		goto d
	}
	goto b
aF:
	eu = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = ex
	cF = Fn10130(m, b+552, b+536)
	a = m.M
	if cF == 0 {
		goto b
	}
	goto d
az:
	bk = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = bk
	eD = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = eE
	bl = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bk
	Fn9558(m, b+1456, b+456, b+440)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1464)))
	gd = *(*float64)(unsafe.Add(a, uint32(b)+1456))
	aC = cM
	bT = gd
	goto aA
aB:
	*(*uint16)(unsafe.Add(a, uint32(t)+6)) = uint16(aE)
	goto aC
ap:
	ah = bN
	goto aq
ar:
	aa = a6
	goto as
at:
	*(*uint16)(unsafe.Add(a, uint32(u)+6)) = uint16(aG)
	goto au
av:
	*(*uint16)(unsafe.Add(a, uint32(F)+6)) = uint16(aH)
	goto aw
i:
	fd = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = fe
	goto ax
j:
	fo = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = fr
	Fn9559(m, b+3904, b+184, b+168)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	fs = *(*int64)(unsafe.Add(a, uint32(b)+3912))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(b)+3904))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = ft
	goto w
ay:
	if bu != 1 {
		goto j
	}
	if ab != 1 {
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = 1
	gk = *(*float64)(unsafe.Add(a, uint32(b)+1840))
	gl = *(*float64)(unsafe.Add(a, uint32(b)+1456))
	*(*float64)(unsafe.Add(a, uint32(b)+1440)) = base.F64_add(gk, gl)
	goto w
G:
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = 2
	c0 = *(*int32)(unsafe.Add(a, _consts[5]))
	gm = *(*float64)(unsafe.Add(a, uint32(H)))
	c1 = *(*int32)(unsafe.Add(a, uint32(c0+base.I32_trunc_sat_f64_u(gm))))
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(c1)+uint32(_consts[18]))))
	*(*float64)(unsafe.Add(a, uint32(w))) = base.F64_convert_i32_u(int32(uint32(c2)>>4) & 1)
	goto p
H:
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(w))) = 0
	goto p
q:
	Fn9120(m, b+1808, 4)
	a = m.M
	fE = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = fE
	fF = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = fF
	Fn10157(m, b+3904, b+88, 376, 4330032)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	bw = *(*int64)(unsafe.Add(a, uint32(b)+3912))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+3904))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = bx
	fG = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = fH
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bw
	Fn9306(m, b+3904, b+72, b+56)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	by = O + -1
	if 3 < uint64(by) {
		goto k
	}
	switch base.I32_wrap_i64(by) {
	default:
	case 1, 2:
		goto k
	case 3:
		goto aH
	}
	bz = base.I64_reinterpret_f64(n)
	if 18444492273895866367 < uint64(bz) {
		goto aI
	}
	bA = bz
aJ:
	ac = bA
x:
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = ac
	fJ = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = fJ
	fK = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = fL
	fM = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = fM
	fN = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = fN
	fO = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = fO
	Fn9895(m, l0, b+40, b+24, b+8, 1, b+1176)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	m.G0 = b + 3920
	return
I:
	if bv == 0 {
		goto r
	}
	fC = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = fC
	fD = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = fD
	c3 = Fn10003(m, b+104)
	a = m.M
	if c3 == 0 {
		goto r
	}
	goto q
k:
	ac = O<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(n)) | -2251799813685248
	goto x
aH:
	if base.F64_ge(n, float64(0)) == 0 {
		goto aK
	}
	if base.F64_lt(n, float64(4.294967296e+09)) != 0 {
		goto k
	}
aK:
	fI = Fn9997(m, n)
	a = m.M
	ac = fI
	goto x
aI:
	bA = 9221120237041090560
	goto aJ
}
func Fn7834(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var b4, b, b5, b6, aL, aM, b7, b8, b9, j, aN, q, x, ca, e, aO int32
	var cb, cc, cd, ce, cf, cg, ch, aP, aQ, aR, aS, ci, aT, aU, aV, cj int32
	var ck, cl, cm, cn, co, cp, y, cq, aW, cr, cs, z, ct, aX, cu, cv int32
	var cw, cx, cy, cz, cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK, aY int32
	var aZ, ad, A, cL, cM, cN, cO, g, a0, cP, B, C, cQ, a1, D, cR int32
	var a2, E, cS, a3, F, cT, a4, G, cU, a5, cV, a6, a7, ae, H, cW int32
	var cX, cY, cZ, h, a8, c0, I, J, c1, a9, K, c2, ba, L, c3, bb int32
	var N, c4, bc, af, O, c5, bd, ag, c6, c7, c8, P, Q, be, c9, da int32
	var db, dc, bf, dd, de, df, dg, dh, di, dj, dk, R, S, bg, dl, dm int32
	var dn, do, dp, dq, dr, ds, dt, du, dv int32
	var c, ah, dw, dx, dy, ai, bh, dz, dA, dB, dC, dD, bi, dE, dF, dG int64
	var dH, dI, dJ, dK, dL, bj, bk, bl, bm, dM, aj, bn, bo, dN, dO, i int64
	var T, ak, al, am, an, bp, dP, dQ, bq, br, r, k, l, n, o, dR int64
	var dS, dT, dU, dV, dW, dX, dY, bs, dZ, d0, d1, d2, bt, d3, d4, d5 int64
	var d6, d7, d8, d9, ea, eb, ec, ed, d, ee, ef, eg, eh, ei, ej, ek int64
	var el, bu, em, en, eo, ep, eq, er, bv, es, et, eu, ev, ew, ex, ey int64
	var ez, eA, eB, eC, eD, eE, eF, eG, eH, eI, eJ, bw, eK, eL, eM, eN int64
	var eO, eP, eQ, eR, eS, eT, eU, eV, eW, eX, eY, eZ, e0, e1, bx, e2 int64
	var e3, e4, e5, e6, e7, e8, e9, fa, fb, fc, fd, fe, ff, fg, fh, fi int64
	var fj, by, fk, fl, fm, fn, fo, fp, bz, fq, fr, fs, ft, fu, fv, fw int64
	var fx, fy, fz, fA, fB, fC, fD, fE, U, fF, V, fG, W, fH, X, fI int64
	var fJ, Y, fK, Z, fL, aa, fM, fN, ao, ap, aq, ar, bA, bB, bC, bD int64
	var bE, bF, fO, fP, fQ, fR, fS, fT, fU, fV, bG, fW, fX, fY, fZ, f0 int64
	var f1, f2, bH, bI, as, f3, f4, f5, bJ, bK, f6, f7, f8, f9, ga, gb int64
	var gc, gd, ge, gf, gg, bL, bM, bN, bO, bP, bQ, gh, gi, gj, gk, gl int64
	var gm, bR, gn, gp, gq, gr, gs, gt, bS, bT, gu, gv, gw, gx, gy, gz int64
	var gA, gB, gC, gD, gE, gF, bU, gG, gH, gI, gJ, gK, gL, gM, gN, gO int64
	var gP int64
	var gQ, gR, at, gS, gT, bV, bW, s, ab, au, av, aw, ax, p, t, u float64
	var v, ac, w, gU, gV, gW, f, bX, ay, az, bY, bZ, gX, gY, gZ, b0 float64
	var b1, g0, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, g1, g2, b2 float64
	var g3, b3 float64
	_ = cp
	b4 = m.G0
	b = b4 - 4160
	m.G0 = b
	if 33030144 <= uint32(b+2080) {
		goto h
	}
	b5 = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(b5-(b+2080)) < 131073 {
		goto h
	}
	Fn8678(m, b+2080)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
h:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = c
	ah = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if ah == c {
		goto i
	}
	gQ = *(*float64)(unsafe.Add(a, uint32(l4)))
	aL = base.I32_trunc_sat_f64_u(gQ)
	if ah != 7 {
		goto E
	}
	if aL == 0 {
		goto i
	}
E:
	if base.I32_wrap_i64(ah) != 72 {
		goto F
	}
	aM = *(*int32)(unsafe.Add(a, _consts[5]))
	b7 = *(*int32)(unsafe.Add(a, uint32(aM+aL)))
	j = aM
	at = base.F64_convert_i32_u(b7)
	ai = 1
G:
	aN = j + l1
	bh = int64(*(*uint8)(unsafe.Add(a, uint32(aN)+304)))
	gS = *(*float64)(unsafe.Add(a, uint32(aN)+296))
	*(*float64)(unsafe.Add(a, uint32(b)+2048)) = gS
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = bh
	dz = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = dz
	q = b + 1808
	x = b + 1496
	ca = m.G0
	e = ca - 48
	m.G0 = e
	aO = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if aO == 6 {
		goto H
	}
	if aO != 33 {
		goto I
	}
	dA = *(*int64)(unsafe.Add(a, uint32(x)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(x)))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = dB
	Fn8721(m, e+32, e+16)
	a = m.M
	dC = *(*int64)(unsafe.Add(a, uint32(e)+40))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(e))) = dD
	Fn8779(m, q, e)
	a = m.M
j:
	m.G0 = e + 48
	bi = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	if 1 < uint64(bi+-1) {
		goto J
	}
	bV = *(*float64)(unsafe.Add(a, uint32(b)+1808))
	bW = float64(0)
	if base.F64_gt(bV, bW)|base.F64_lt(bV, bW) == 1 {
		goto k
	}
l:
	Fn10017(m, 42, 243456)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
i:
	Fn10017(m, 42, 96968)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
F:
	dw = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = dx
	Fn9872(m, b+4144, b+1512)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	dy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	gR = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	b9 = *(*int32)(unsafe.Add(a, _consts[5]))
	j = b9
	at = gR
	ai = dy
	goto G
H:
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = 2
	cb = *(*int32)(unsafe.Add(a, _consts[5]))
	gT = *(*float64)(unsafe.Add(a, uint32(x)))
	cc = *(*int32)(unsafe.Add(a, uint32(cb+base.I32_trunc_sat_f64_u(gT))))
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(cc)+uint32(_consts[18]))))
	*(*float64)(unsafe.Add(a, uint32(q))) = base.F64_convert_i32_u(int32(uint32(cd)>>4) & 1)
	goto j
I:
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(q))) = 0
	goto j
k:
	Fn9120(m, b+2032, 4)
	a = m.M
	dG = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = dH
	Fn10157(m, b+2016, b+1464, 376, 3744888)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	dI = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = dL
	Fn9306(m, b+4144, b+1448, b+1432)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	s = *(*float64)(unsafe.Add(a, uint32(l4)))
	bj = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	bk = bj + -1
	if 3 < uint64(bk) {
		goto b
	}
	switch base.I32_wrap_i64(bk) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto K
	}
	bl = base.I64_reinterpret_f64(s)
	if 18444492273895866367 < uint64(bl) {
		goto L
	}
	bm = bl
M:
	aj = bm
m:
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = aj
	bn = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = bo
	dN = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = dO
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = bo
	Fn9895(m, b+2064, b+1416, b+1400, b+1384, 1, b+1800)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	aP = 0
	aQ = Fn10106(m, aP, 2)
	a = m.M
	aR = j + aQ
	*(*int32)(unsafe.Add(a, uint32(aR))) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = 72
	i = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = i
	T = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = T
	*(*float64)(unsafe.Add(a, uint32(b)+2000)) = base.F64_convert_i32_u(aQ)
	aS = int32(*(*uint8)(unsafe.Add(a, _consts[13])))
	ab = float64(0)
	au = ab
	ak = i
	av = ab
	al = i
	aw = ab
	am = i
	ax = ab
	an = i
n:
	bp = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = bp
	dP = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = dQ
	bq = 4687712299685773312
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = bp
	Fn9879(m, b+1904, b+1368, b+1352)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	aT = 0
	aU = Fn10106(m, aT, 2)
	a = m.M
	aV = j + aU
	*(*int32)(unsafe.Add(a, uint32(aV))) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = 72
	br = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = 0
	*(*float64)(unsafe.Add(a, uint32(b)+1888)) = base.F64_convert_i32_u(aU)
	r = br
	p = au
	k = ak
	t = av
	l = al
	u = aw
	n = am
	v = ax
	o = an
	ac = float64(0)
	w = float64(1)
N:
	dR = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = dS
	Fn10157(m, b+2048, b+1336, 125312, 3745032)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	dT = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	if dT != 1 {
		goto o
	}
	dU = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	if dU != 1 {
		goto o
	}
	gU = *(*float64)(unsafe.Add(a, uint32(b)+2048))
	gV = *(*float64)(unsafe.Add(a, uint32(b)+1904))
	if base.F64_lt(gU, gV) != 0 {
		goto p
	}
O:
	b2 = float64(0)
	if base.F64_gt(w, b2)|base.F64_lt(w, b2) != 0 {
		goto P
	}
	gf = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = gf
	gg = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = gg
	Fn7835(m, b+4144, l1, b+1288)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
P:
	di = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	if di == 0 {
		goto Q
	}
	bL = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = bM
	bN = 4682411004372451328
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = bN
	bO = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = bO
	Fn9303(m, b+4144, b+1272, b+1256, -378767545)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	bP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = bP
	gh = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = gh
	gi = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = gi
	gj = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = gj
	gk = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = gk
	Fn9870(m, b+4144, b+1240, b+1224, b+1208)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
R:
	gr = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = gr
	gs = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = gs
	gt = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	if gt != 1 {
		goto S
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = 1
	g3 = *(*float64)(unsafe.Add(a, uint32(b)+1904))
	*(*float64)(unsafe.Add(a, uint32(b)+2032)) = base.F64_add(g3, float64(1))
T:
	dn = *(*int32)(unsafe.Add(a, uint32(b)+2056))
	if dn == 0 {
		goto U
	}
	gy = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = gz
	gA = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = gA
	gB = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = gB
	Fn9166(m, b+4144, b+1112, 125312, b+1096, 3745464, 1)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	gC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = gC
	gD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = gD
	gE = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = gE
	gF = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = gF
	Fn10157(m, b+4144, b+1080, 125312, 3744960)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	b3 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	bU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = bU
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = b3
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = ai
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = at
	if bU != 1 {
		goto q
	}
	if ai != 1 {
		goto q
	}
	if base.F64_le(b3, at) != 0 {
		au = p
		ak = k
		av = t
		al = l
		aw = u
		am = n
		ax = v
		an = o
		goto n
	}
V:
	ds = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ds == 0 {
		goto W
	}
	gK = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = gK
	gL = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = gL
	gM = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = gM
	gN = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = gN
	Fn10004(m, l0, b+1032, b+1016)
	a = m.M
X:
	m.G0 = b + 4160
	return
J:
	if bi == 0 {
		goto l
	}
	dE = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = dF
	ce = Fn10003(m, b+1480)
	a = m.M
	if ce == 0 {
		goto l
	}
	goto k
b:
	aj = bj<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(s)) | -2251799813685248
	goto m
K:
	if base.F64_ge(s, float64(0)) == 0 {
		goto Y
	}
	if base.F64_lt(s, float64(4.294967296e+09)) != 0 {
		goto b
	}
Y:
	dM = Fn9997(m, s)
	a = m.M
	aj = dM
	goto m
L:
	bm = 9221120237041090560
	goto M
U:
	Fn10017(m, 42, 96824)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	Fn10017(m, 42, 96824)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	bs = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = bs
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = d0
	Fn7828(m, b+2032, l1, b+1000)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = d2
	Fn7829(m, b+2016, b+984)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	bt = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	if r&4294967167 != 67 {
		goto aa
	}
	if bt&4294967167 != 67 {
		goto c
	}
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = d6
	Fn10122(m, b+1856, b+936, b+920)
	a = m.M
r:
	ed = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = ed
	d = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = d
	f = *(*float64)(unsafe.Add(a, uint32(b)+1984))
	cp = base.B2i32(d&-129 != 67)
	if d&-129 != 67 {
		goto ab
	}
	y = -32
ac:
	cq = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[53])))
	if cq != base.I32_trunc_sat_f64_u(f) {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[54]))) = 0
ad:
	aW = y + 4
	if aW != 0 {
		y = aW
		goto ac
	}
ab:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = d
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = f
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = r
	if r != 1 {
		goto s
	}
	if d != 1 {
		goto s
	}
	if base.F64_lt(f, ac) != 0 {
		goto ae
	}
	bX = w
af:
	az = bX
t:
	ei = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = el
	Fn7830(m, b+4144, l1, b+872, b+856)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	bu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	if 1 < uint64(bu+-1) {
		goto ag
	}
	bY = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	bZ = float64(0)
	if base.F64_gt(bY, bZ)|base.F64_lt(bY, bZ) == 1 {
		goto u
	}
v:
	af = Fn10106(m, 0, 2)
	a = m.M
	if d&-129 != 67 {
		goto ah
	}
	O = -32
ai:
	c5 = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[53])))
	if c5 != base.I32_trunc_sat_f64_u(f) {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[54]))) = 0
aj:
	bd = O + 4
	if bd != 0 {
		O = bd
		goto ai
	}
ah:
	*(*float64)(unsafe.Add(a, uint32(b)+1624)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = d
	fN = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = fN
	Fn10112(m, af, 0, b+248)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j+af))) = 1
	ag = af
	aH = p
	ao = k
	aI = t
	ap = l
	aJ = u
	aq = n
	aK = v
	ar = o
w:
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+1872)) = base.F64_convert_i32_u(ag)
	c6 = *(*int32)(unsafe.Add(a, uint32(aV)+12))
	if c6 == 0 {
		goto ak
	}
	bA = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = bB
	bC = 4682411004372451328
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = bC
	bD = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bD
	Fn9303(m, b+4144, b+232, b+216, -378767545)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	bE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bE
	fO = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = fO
	fP = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = fP
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = fR
	Fn9870(m, b+4144, b+200, b+184, b+168)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	fS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = fS
	fT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = fT
al:
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = f2
	Fn10157(m, b+4144, b+104, 125312, 3745248)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	bH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bH
	Fn9067(m, b+4144, b+88)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	as = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = as
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = f3
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = f4
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = f5
	g1 = *(*float64)(unsafe.Add(a, uint32(b)+2032))
	if base.I32_wrap_i64(as) != 4 {
		goto am
	}
	bJ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = bJ
	bK = 4683343939988619264
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bJ
	Fn9085(m, b+1840, b+72)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	bf = base.B2i32(f6 == 1)
an:
	if as != 1 {
		goto x
	}
	if bf == 0 {
		goto x
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = 1
	g2 = *(*float64)(unsafe.Add(a, uint32(b)+1840))
	*(*float64)(unsafe.Add(a, uint32(b)+1824)) = base.F64_add(g1, g2)
ao:
	de = *(*int32)(unsafe.Add(a, uint32(b)+1864))
	if de == 0 {
		goto Z
	}
	gb = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = gb
	gc = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = gc
	gd = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = gd
	ge = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ge
	Fn9166(m, b+4144, b+24, 125312, b+8, 3745320, 1)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	r = d
	p = aH
	k = ao
	t = aI
	l = ap
	u = aJ
	n = aq
	v = aK
	o = ar
	ac = f
	w = az
	goto N
o:
	dV = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = dY
	ck = Fn10149(m, b+1320, b+1304)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	if ck != -1 {
		goto O
	}
	goto p
c:
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = ea
	Fn9559(m, b+4144, b+968, b+952)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	eb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = ec
	goto r
aa:
	if r != 1 {
		goto c
	}
	if bt != 1 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = 1
	gW = *(*float64)(unsafe.Add(a, uint32(b)+2016))
	*(*float64)(unsafe.Add(a, uint32(b)+1856)) = base.F64_add(ac, gW)
	goto r
s:
	ee = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = eh
	cr = Fn10149(m, b+904, b+888)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	if cr == -1 {
		goto ap
	}
	ay = w
aq:
	if d&-129 != 67 {
		az = ay
		goto t
	}
	z = -32
ar:
	ct = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[53])))
	if ct != base.I32_trunc_sat_f64_u(f) {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[54]))) = 0
as:
	aX = z + 4
	if aX != 0 {
		z = aX
		goto ar
	}
	az = ay
	goto t
ae:
	bX = float64(0)
	goto af
ap:
	ay = float64(0)
	goto aq
u:
	eo = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = ep
	Fn7828(m, b+2032, l1, b+824)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	eq = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = er
	Fn7829(m, b+2016, b+808)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	bv = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	if o&4294967167 != 67 {
		goto at
	}
	if bv&4294967167 != 67 {
		goto d
	}
	es = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = es
	et = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = ev
	Fn10122(m, b+4144, b+760, b+744)
	a = m.M
	ew = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = ex
y:
	eE = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = eH
	Fn7828(m, b+2032, l1, b+728)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	eI = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = eJ
	Fn7829(m, b+2016, b+712)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	bw = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	if n&4294967167 != 67 {
		goto au
	}
	if bw&4294967167 != 67 {
		goto e
	}
	eK = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = eN
	Fn10122(m, b+4144, b+664, b+648)
	a = m.M
	eO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = eP
z:
	eW = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = eZ
	Fn7828(m, b+2032, l1, b+632)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = e1
	Fn7829(m, b+2016, b+616)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	bx = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	if l&4294967167 != 67 {
		goto av
	}
	if bx&4294967167 != 67 {
		goto f
	}
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = e5
	Fn10122(m, b+4144, b+568, b+552)
	a = m.M
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = e7
A:
	fe = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = fj
	Fn7830(m, b+4144, l1, b+536, b+520)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	by = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	if 1 < uint64(by+-1) {
		goto aw
	}
	b0 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	b1 = float64(0)
	if base.F64_gt(b0, b1)|base.F64_lt(b0, b1) == 1 {
		goto B
	}
C:
	cV = 4
	a6 = int32(*(*uint8)(unsafe.Add(a, _consts[66])))
	a7 = int32(*(*uint16)(unsafe.Add(a, uint32(a6<<1)+uint32(_consts[67]))))
	ae = a6 * 12
	H = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[68])))
	cW = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[69])))
	if uint32(cW) <= uint32(H) {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[68]))) = H + a7
	cX = *(*int32)(unsafe.Add(a, _consts[70]))
	cY = 72
	*(*uint8)(unsafe.Add(a, uint32(cX+int32(uint32(H)>>4)))) = uint8(cY)
	h = H
ay:
	a8 = 0
	c0 = *(*int32)(unsafe.Add(a, _consts[5]))
	I = c0 + h
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = a8
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = cV
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = h + 16
	*(*int32)(unsafe.Add(a, uint32(I))) = a8
	if d&-129 != 67 {
		goto az
	}
	J = -32
aA:
	c1 = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[53])))
	if c1 != base.I32_trunc_sat_f64_u(f) {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[54]))) = 0
aB:
	a9 = J + 4
	if a9 != 0 {
		J = a9
		goto aA
	}
az:
	*(*float64)(unsafe.Add(a, uint32(b)+1688)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = d
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = fJ
	Fn10112(m, h, 0, b+312)
	a = m.M
	aE = *(*float64)(unsafe.Add(a, uint32(b)+1968))
	Y = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	if Y&-129 != 67 {
		goto aC
	}
	K = -32
aD:
	c2 = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[53])))
	if c2 != base.I32_trunc_sat_f64_u(aE) {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[54]))) = 0
aE:
	ba = K + 4
	if ba != 0 {
		K = ba
		goto aD
	}
aC:
	*(*float64)(unsafe.Add(a, uint32(b)+1672)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = Y
	fK = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = fK
	Fn10112(m, h, 1, b+296)
	a = m.M
	aF = *(*float64)(unsafe.Add(a, uint32(b)+1952))
	Z = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	if Z&-129 != 67 {
		goto aF
	}
	L = -32
aG:
	c3 = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[53])))
	if c3 != base.I32_trunc_sat_f64_u(aF) {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[54]))) = 0
aH:
	bb = L + 4
	if bb != 0 {
		L = bb
		goto aG
	}
aF:
	*(*float64)(unsafe.Add(a, uint32(b)+1656)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = Z
	fL = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = fL
	Fn10112(m, h, 2, b+280)
	a = m.M
	aG = *(*float64)(unsafe.Add(a, uint32(b)+1936))
	aa = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	if aa&-129 != 67 {
		goto aI
	}
	N = -32
aJ:
	c4 = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[53])))
	if c4 != base.I32_trunc_sat_f64_u(aG) {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[54]))) = 0
aK:
	bc = N + 4
	if bc != 0 {
		N = bc
		goto aJ
	}
aI:
	*(*float64)(unsafe.Add(a, uint32(b)+1640)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aa
	fM = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = fM
	Fn10112(m, h, 3, b+264)
	a = m.M
	ag = h
	aH = p
	ao = k
	aI = aG
	ap = aa
	aJ = aF
	aq = Z
	aK = aE
	ar = Y
	goto w
ag:
	if bu == 0 {
		goto v
	}
	em = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = em
	en = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = en
	cv = Fn10003(m, b+840)
	a = m.M
	if cv == 0 {
		goto v
	}
	goto u
d:
	ey = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = eB
	Fn9559(m, b+4144, b+792, b+776)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	eC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = eD
	goto y
at:
	if o != 1 {
		goto d
	}
	if bv != 1 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = 1
	gX = *(*float64)(unsafe.Add(a, uint32(b)+2016))
	*(*float64)(unsafe.Add(a, uint32(b)+1856)) = base.F64_add(v, gX)
	goto y
e:
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = eT
	Fn9559(m, b+4144, b+696, b+680)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	eU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = eV
	goto z
au:
	if n != 1 {
		goto e
	}
	if bw != 1 {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = 1
	gY = *(*float64)(unsafe.Add(a, uint32(b)+2016))
	*(*float64)(unsafe.Add(a, uint32(b)+1856)) = base.F64_add(u, gY)
	goto z
f:
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = fb
	Fn9559(m, b+4144, b+600, b+584)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	fc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = fd
	goto A
av:
	if l != 1 {
		goto f
	}
	if bx != 1 {
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = 1
	gZ = *(*float64)(unsafe.Add(a, uint32(b)+2016))
	*(*float64)(unsafe.Add(a, uint32(b)+1856)) = base.F64_add(t, gZ)
	goto A
B:
	fm = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = fn
	Fn7828(m, b+2032, l1, b+488)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	fo = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = fp
	Fn7829(m, b+2016, b+472)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	bz = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	if k&4294967167 != 67 {
		goto aL
	}
	if bz&4294967167 != 67 {
		goto g
	}
	fq = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ft
	Fn10122(m, b+4144, b+424, b+408)
	a = m.M
	fu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = fv
D:
	fC = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = fC
	fD = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = fD
	cK = 5
	aY = int32(*(*uint8)(unsafe.Add(a, _consts[71])))
	aZ = int32(*(*uint16)(unsafe.Add(a, uint32(aY<<1)+uint32(_consts[67]))))
	ad = aY * 12
	A = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[68])))
	cL = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[69])))
	if uint32(cL) <= uint32(A) {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[68]))) = A + aZ
	cM = *(*int32)(unsafe.Add(a, _consts[70]))
	cN = 72
	*(*uint8)(unsafe.Add(a, uint32(cM+int32(uint32(A)>>4)))) = uint8(cN)
	g = A
aN:
	a0 = 0
	cP = *(*int32)(unsafe.Add(a, _consts[5]))
	B = cP + g
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = a0
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = cK
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = g + 16
	*(*int32)(unsafe.Add(a, uint32(B))) = a0
	if d&-129 != 67 {
		goto aO
	}
	C = -32
aP:
	cQ = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[53])))
	if cQ != base.I32_trunc_sat_f64_u(f) {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[54]))) = 0
aQ:
	a1 = C + 4
	if a1 != 0 {
		C = a1
		goto aP
	}
aO:
	*(*float64)(unsafe.Add(a, uint32(b)+1768)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = d
	fE = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = fE
	Fn10112(m, g, 0, b+392)
	a = m.M
	aA = *(*float64)(unsafe.Add(a, uint32(b)+1968))
	U = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	if U&-129 != 67 {
		goto aR
	}
	D = -32
aS:
	cR = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[53])))
	if cR != base.I32_trunc_sat_f64_u(aA) {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[54]))) = 0
aT:
	a2 = D + 4
	if a2 != 0 {
		D = a2
		goto aS
	}
aR:
	*(*float64)(unsafe.Add(a, uint32(b)+1752)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = U
	fF = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = fF
	Fn10112(m, g, 1, b+376)
	a = m.M
	aB = *(*float64)(unsafe.Add(a, uint32(b)+1952))
	V = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	if V&-129 != 67 {
		goto aU
	}
	E = -32
aV:
	cS = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[53])))
	if cS != base.I32_trunc_sat_f64_u(aB) {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[54]))) = 0
aW:
	a3 = E + 4
	if a3 != 0 {
		E = a3
		goto aV
	}
aU:
	*(*float64)(unsafe.Add(a, uint32(b)+1736)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = V
	fG = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = fG
	Fn10112(m, g, 2, b+360)
	a = m.M
	aC = *(*float64)(unsafe.Add(a, uint32(b)+1936))
	W = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	if W&-129 != 67 {
		goto aX
	}
	F = -32
aY:
	cT = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[53])))
	if cT != base.I32_trunc_sat_f64_u(aC) {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[54]))) = 0
aZ:
	a4 = F + 4
	if a4 != 0 {
		F = a4
		goto aY
	}
aX:
	*(*float64)(unsafe.Add(a, uint32(b)+1720)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = W
	fH = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = fH
	Fn10112(m, g, 3, b+344)
	a = m.M
	aD = *(*float64)(unsafe.Add(a, uint32(b)+1920))
	X = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	if X&-129 != 67 {
		goto a0
	}
	G = -32
a1:
	cU = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[53])))
	if cU != base.I32_trunc_sat_f64_u(aD) {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[54]))) = 0
a2:
	a5 = G + 4
	if a5 != 0 {
		G = a5
		goto a1
	}
a0:
	*(*float64)(unsafe.Add(a, uint32(b)+1704)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = X
	fI = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = fI
	Fn10112(m, g, 4, b+328)
	a = m.M
	ag = g
	aH = aD
	ao = X
	aI = aC
	ap = W
	aJ = aB
	aq = V
	aK = aA
	ar = U
	goto w
aw:
	if by == 0 {
		goto C
	}
	fk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = fl
	cG = Fn10003(m, b+504)
	a = m.M
	if cG == 0 {
		goto C
	}
	goto B
g:
	fw = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = fx
	fy = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = fy
	fz = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = fz
	Fn9559(m, b+4144, b+456, b+440)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	fA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = fB
	goto D
aL:
	if k != 1 {
		goto g
	}
	if bz != 1 {
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = 1
	g0 = *(*float64)(unsafe.Add(a, uint32(b)+2016))
	*(*float64)(unsafe.Add(a, uint32(b)+1856)) = base.F64_add(p, g0)
	goto D
aM:
	cO = Fn10019(m, aZ, 72)
	a = m.M
	g = cO
	goto aN
ax:
	cZ = Fn10019(m, a7, 72)
	a = m.M
	h = cZ
	goto ay
ak:
	P = Fn10049(m, aS, 72)
	a = m.M
	Q = j + P
	*(*int64)(unsafe.Add(a, uint32(Q)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = P + 16
	be = 0
	*(*int32)(unsafe.Add(a, uint32(Q))) = be
	fU = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = fV
	Fn10109(m, P, be, b+152)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Q))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1592)) = base.F64_convert_i32_u(P)
	bG = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bG
	fW = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = fW
	fX = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = fX
	fY = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = fY
	Fn9301(m, b+4144, b+136, b+120)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = fZ
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = f0
	goto al
am:
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = 4607182418800017408
	bf = 1
	goto an
x:
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = f7
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = f8
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ga
	Fn9558(m, b+1824, b+56, b+40)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	goto ao
Q:
	R = Fn10049(m, aS, 72)
	a = m.M
	S = j + R
	*(*int64)(unsafe.Add(a, uint32(S)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = R + 16
	bg = 0
	*(*int32)(unsafe.Add(a, uint32(S))) = bg
	gl = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = gl
	gm = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = gm
	Fn10109(m, R, bg, b+1192)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(S))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1544)) = base.F64_convert_i32_u(R)
	bR = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = bR
	gn = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = gn
	gp = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = gp
	gq = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = gq
	Fn9301(m, b+4144, b+1176, b+1160)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	goto R
S:
	bS = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = bS
	bT = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = bT
	gu = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = gu
	gv = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = gv
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = bT
	Fn9558(m, b+4144, b+1144, b+1128)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	gw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = gw
	gx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = gx
	goto T
q:
	gG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = gG
	gH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = gH
	gI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = gI
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = gJ
	dq = Fn10149(m, b+1064, b+1048)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	if dq < 1 {
		au = p
		ak = k
		av = t
		al = l
		aw = u
		am = n
		ax = v
		an = o
		goto n
	}
	goto V
W:
	gO = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gO
	gP = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(l0))) = gP
	goto X
}
func Fn8628(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var be, b, bf, bg, d, N, o, i, r, O, P, E, bh, bi, bj, bk int32
	var bl, bm, Q, s, R, S, F, bn, bo, T, G, q, U, bp, bq, V int32
	var br, W, bs, bt, bu, bv, bw, bx, t, u, X, by, bz, Y, j, bA int32
	var bB, bC, Z, bD, bE, bF, bG, aa, H, ab, p, bH, ac, bI, bJ, bK int32
	var bL, bM, bN, bO, bP, bQ, bR, ad, I, ae, bS, bT, bU, bV, bW, bX int32
	var bY, v, w, af, bZ, b0, b1, b2, b3, b4, b5, ag, ah, b6, b7, b8 int32
	var b9, ai, e, ca, aj, cb, cc, cd, ak, f, ce, al, cf, cg, ch, x int32
	var y, am, ci, cj, an, g, ck, ao, cl, cm, cn, co, cp, cq, cr, cs int32
	var ct, cu, cv, cw, cx, cy, cz, cA, cB int32
	var c, ap, aq, cC, cD, cE, cF, cG, cH, ar, as, at, au, av, aw, ax int64
	var ay, cI, cJ, cK, cL, k, cM, J, az, cN, cO, h, cP, cQ, cR, cS int64
	var cT, aA, cU, cV, cW, cX, aB, aC, aD, aE, cY, cZ, c0, c1, c2, c3 int64
	var c4, c5, aF, c6, c7, c8, c9, da, aG, aH, db, dc, l, dd, de, df int64
	var dg, dh, di, dj, dk, dl, dm, dn, do, dp, dq, dr, ds, aI, aJ, dt int64
	var aK, du, dv, dw, dx, dy, dz, aL, dA, dB, dC, dD, dE, dF, dG, dH int64
	var dI, dJ, dK, aM, dL, dM, dN, dO, dP, z, dQ, A, dR, B, dS, dT int64
	var dU, dV, dW, dX, aN, aO, aP, aQ, dY, dZ, d0, d1, d2, d3, d4, d5 int64
	var d6, d7, d8, d9, ea, eb, ec, ed, ee, ef, aR, eg, eh, ei, ej, ek int64
	var el, em, en, eo, ep, eq, er, es, et, eu, ev, ew, ex, ey, ez, eA int64
	var eB, eC, eD, eE, aS, eF, aT, aU, aV, aW, eG, eH, eI, eJ, eK, eL int64
	var eM, eN, eO, eP, eQ, aX, eR, eS, eT, eU, eV, eW, eX, eY, eZ, e0 int64
	var e1, e2, e3, e4, e5, e6, e7, e8, e9, fa, aY, fb, fc, fd, fe, ff int64
	var aZ, fg, fh, fi, fj, fk, fl, fm, fn, fo, a0, fp, fq, fr, fs, ft int64
	var fu, fv, fw, fx, fy, fz, fA, fB, fC, fD, a1, fE, fF, fG, fH, a2 int64
	var fI, fJ, fK, C, fL, D, fM, fN, fO, fP, fQ, fR, a3, a4, fS, fT int64
	var fU, fV, fW int64
	var K, fX, a5, fY, fZ, a6, f0, L, n, a7, a8, a9, f1, f2, ba, f3 float64
	var f4, f5, f6, f7, f8, f9, ga, gb, gc, gd, ge, gf, gg, gh, gi, bb float64
	var bc, bd, gj, gk float64
	be = m.G0
	b = be - 3984
	m.G0 = b
	if 33030144 <= uint32(b+1936) {
		goto j
	}
	bf = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(bf-(b+1936)) < 131073 {
		goto j
	}
	Fn8678(m, b+1936)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
j:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = c
	d = *(*int32)(unsafe.Add(a, _consts[5]))
	N = 3
	o = Fn10114(m, l1, N)
	a = m.M
	i = d + o
	K = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(i)+40)) = K
	ap = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*uint8)(unsafe.Add(a, uint32(i)+48)) = uint8(ap)
	r = base.I32_wrap_i64(ap)
	if uint32(r) < uint32(N) {
		goto t
	}
	Fn10056(m, o)
	a = m.M
t:
	fX = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*float64)(unsafe.Add(a, uint32(i)+8)) = fX
	aq = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*uint8)(unsafe.Add(a, uint32(i)+16)) = uint8(aq)
	if uint32(base.I32_wrap_i64(aq)) < 3 {
		goto u
	}
	Fn10056(m, o)
	a = m.M
u:
	O = 0
	P = Fn10106(m, O, 2)
	a = m.M
	E = d + P
	*(*int32)(unsafe.Add(a, uint32(E))) = O
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = 72
	a5 = base.F64_convert_i32_u(P)
	*(*float64)(unsafe.Add(a, uint32(b)+1920)) = a5
	cC = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = cD
	Fn10157(m, b+1888, b+1376, 753904, 5592912)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	cE = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = cH
	Fn10157(m, b+1632, b+1360, 724624, 5592984)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	ar = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = ar
	Fn10157(m, b+1856, b+1344, 721928, 5593056)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	at = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = at
	Fn10157(m, b+1632, b+1328, 722080, 5593128)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	av = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = av
	Fn10157(m, b+1632, b+1312, 97528, 5593200)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	ax = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = ax
	cI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = cJ
	Fn9551(m, b+1632, b+1296)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	cK = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = cL
	fY = *(*float64)(unsafe.Add(a, uint32(b)+1888))
	Q = base.I32_trunc_sat_f64_u(fY)
	s = d + Q
	R = *(*int32)(unsafe.Add(a, uint32(s)))
	if R < 1 {
		goto v
	}
	S = base.I32_trunc_sat_f64_u(K)
	F = d + S
	bn = 0
	bo = *(*int32)(unsafe.Add(a, _consts[26]))
	T = int32(*(*uint8)(unsafe.Add(a, _consts[13])))
	G = d
	q = bn
	U = R
w:
	if uint32(U) <= uint32(q) {
		goto c
	}
	bp = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if uint32(bp) <= uint32(q) {
		goto c
	}
	bq = *(*int32)(unsafe.Add(a, uint32(s)+4))
	k = *(*int64)(unsafe.Add(a, uint32(G+bq)))
	if k == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(k) {
		goto x
	}
	h = 1
	L = base.F64_reinterpret_i64(k)
k:
	*(*float64)(unsafe.Add(a, uint32(b)+1856)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = h
	cP = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*uint8)(unsafe.Add(a, uint32(i)+32)) = uint8(h)
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = cP
	n = *(*float64)(unsafe.Add(a, uint32(b)+1824))
	*(*float64)(unsafe.Add(a, uint32(i)+24)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = h
	W = base.I32_wrap_i64(h)
	if uint32(W) < 3 {
		goto y
	}
	Fn10056(m, o)
	a = m.M
y:
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = cT
	Fn9886(m, b+1600, b+1264, b+1248)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	aA = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	if 1 < uint64(aA+-1) {
		goto z
	}
	a7 = *(*float64)(unsafe.Add(a, uint32(b)+1600))
	a8 = float64(0)
	if base.F64_gt(a7, a8)|base.F64_lt(a7, a8) != 1 {
		goto d
	}
b:
	ag = q + 1
	ah = *(*int32)(unsafe.Add(a, uint32(s)))
	if ag < ah {
		G = G + 8
		q = ag
		U = ah
		goto w
	}
v:
	b6 = *(*int32)(unsafe.Add(a, uint32(E)))
	if b6 == 0 {
		goto l
	}
	eD = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = eE
	Fn10157(m, b+1632, b+448, 710344, 5593416)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	aS = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = aS
	eF = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = eF
	if base.I32_wrap_i64(aS) != 72 {
		goto A
	}
	f6 = *(*float64)(unsafe.Add(a, uint32(b)+1888))
	b8 = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(f6))+12))
	if b8 == 0 {
		goto B
	}
	aT = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aT
	Fn10157(m, b+1632, b+336, 111680, 5593488)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	aV = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = aV
	eG = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = eL
	ai = 4
	Fn9120(m, b+1632, ai)
	a = m.M
	eM = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = eN
	f7 = *(*float64)(unsafe.Add(a, uint32(b)+1696))
	e = d + base.I32_trunc_sat_f64_u(f7)
	ca = 195
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(ca)
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 4694725259725635584
	f8 = *(*float64)(unsafe.Add(a, uint32(b)+1744))
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = f8
	eO = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*uint8)(unsafe.Add(a, uint32(e)+17)) = uint8(eO)
	f9 = *(*float64)(unsafe.Add(a, uint32(b)+1728))
	*(*float64)(unsafe.Add(a, uint32(e)+40)) = f9
	eP = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*uint8)(unsafe.Add(a, uint32(e)+18)) = uint8(eP)
	ga = *(*float64)(unsafe.Add(a, uint32(b)+1712))
	*(*float64)(unsafe.Add(a, uint32(e)+48)) = ga
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*uint8)(unsafe.Add(a, uint32(e)+19)) = uint8(eQ)
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(ai)
	aj = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[72])))
	if aj != 0 {
		goto C
	}
	cb = Fn10115(m, 754168)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1472)) = base.F64_convert_i32_u(cb)
	aX = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aX
	eR = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = eT
	Fn9394(m, b+1632, b+320, 2499720, b+304)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
D:
	eU = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = eZ
	Fn9870(m, b+1632, b+288, b+272, b+256)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
E:
	gf = *(*float64)(unsafe.Add(a, uint32(b)+1632))
	fj = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = fj
	*(*float64)(unsafe.Add(a, uint32(b)+1856)) = gf
l:
	co = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if co != 72 {
		goto F
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = 1
	gi = *(*float64)(unsafe.Add(a, uint32(l2)))
	cp = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(gi))))
	*(*float64)(unsafe.Add(a, uint32(b)+1888)) = base.F64_convert_i32_u(cp)
G:
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	if 1 < uint64(a1+-1) {
		goto H
	}
	bb = *(*float64)(unsafe.Add(a, uint32(b)+1888))
	bc = float64(0)
	if base.F64_gt(bb, bc)|base.F64_lt(bb, bc) != 1 {
		goto e
	}
I:
	cs = *(*int32)(unsafe.Add(a, _consts[73]))
	if cs != 0 {
		bd = float64(87832)
		goto J
	}
	ct = Fn9365(m)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	bd = base.F64_convert_i32_u(ct)
J:
	*(*float64)(unsafe.Add(a, uint32(b)+1408)) = bd
	a2 = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = a2
	fI = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = fI
	fJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = fJ
	fK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = fK
	Fn8940(m, b+1632, b+128, b+112)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = C
	fL = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = fL
	if C == 0 {
		goto K
	}
	if C != 7 {
		goto m
	}
	gj = *(*float64)(unsafe.Add(a, uint32(b)+1888))
	if base.I32_trunc_sat_f64_u(gj) != 0 {
		goto m
	}
K:
	Fn10017(m, 42, 97192)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
c:
	*(*float64)(unsafe.Add(a, uint32(b)+1616)) = base.F64_convert_i32_u(Q)
	az = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = az
	cN = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = cN
	Fn9424(m, b+1632, b+1280, q)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	cO = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	f0 = *(*float64)(unsafe.Add(a, uint32(b)+1632))
	h = cO
	L = f0
	goto k
x:
	if k&4398046511104 == 0 {
		goto L
	}
	V = b + 1632
	*(*int64)(unsafe.Add(a, uint32(V)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(V))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
	cM = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	fZ = *(*float64)(unsafe.Add(a, uint32(b)+1632))
	J = cM
	a6 = fZ
M:
	if base.I32_wrap_i64(J) != 0 {
		h = J
		L = a6
		goto k
	}
	goto c
L:
	J = int64(uint64(k)>>43) & 255
	a6 = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	goto M
d:
	cW = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = cX
	bu = Fn10129(m, b+1216, 306992, 5)
	a = m.M
	if bu == 0 {
		goto N
	}
	bv = *(*int32)(unsafe.Add(a, uint32(E)+12))
	if bv == 0 {
		goto O
	}
	aB = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = aC
	aD = 4682411004372451328
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = aD
	aE = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = aE
	Fn9303(m, b+1776, b+1200, b+1184, -378767545)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	cY = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = c3
	Fn9870(m, b+1808, b+1168, b+1152, b+1136)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	goto b
z:
	if aA == 0 {
		goto d
	}
	cU = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = cV
	bt = Fn10003(m, b+1232)
	a = m.M
	if bt != 0 {
		goto b
	}
	goto d
N:
	aG = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = aG
	Fn10157(m, b+1792, b+1072, 455464, 5593272)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	db = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = dc
	if r != 72 {
		goto P
	}
	if h != 1 {
		goto f
	}
	if base.F64_gt(n, float64(-1)) == 0 {
		goto n
	}
	if base.F64_lt(n, float64(4.294967296e+09)) == 0 {
		goto n
	}
	j = base.I32_trunc_sat_f64_u(n)
Q:
	if 2147483646 < uint32(j) {
		goto o
	}
	if base.F64_ne(n, base.F64_convert_i32_u(j)) != 0 {
		goto o
	}
	bA = *(*int32)(unsafe.Add(a, uint32(F)))
	if uint32(bA) <= uint32(j) {
		goto g
	}
	bB = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if uint32(bB) <= uint32(j) {
		goto g
	}
	bC = *(*int32)(unsafe.Add(a, uint32(F)+4))
	l = *(*int64)(unsafe.Add(a, uint32(d+bC+j<<3)))
	if l == 0 {
		goto g
	}
	if 18444492273895866367 < uint64(l) {
		goto R
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = l
h:
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = aJ
	dt = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = dt
	if base.I32_wrap_i64(aJ) != 0 {
		goto S
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1552)) = base.F64_convert_i32_u(S)
	aK = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = aK
	du = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = du
	Fn9424(m, b+1728, b+960, j)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
S:
	dv = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = dw
i:
	dx = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = dy
	aa = 0
	H = 2
	ab = Fn10106(m, aa, H)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+ab))) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = 72
	a9 = base.F64_convert_i32_u(ab)
	*(*float64)(unsafe.Add(a, uint32(b)+1712)) = a9
	Fn9120(m, b+1696, H)
	a = m.M
	f1 = *(*float64)(unsafe.Add(a, uint32(b)+1696))
	p = d + base.I32_trunc_sat_f64_u(f1)
	f2 = *(*float64)(unsafe.Add(a, uint32(b)+1728))
	*(*float64)(unsafe.Add(a, uint32(p)+24)) = f2
	dz = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*uint8)(unsafe.Add(a, uint32(p)+16)) = uint8(dz)
	bH = 72
	*(*uint8)(unsafe.Add(a, uint32(p)+17)) = uint8(bH)
	*(*float64)(unsafe.Add(a, uint32(p)+32)) = a9
	*(*uint16)(unsafe.Add(a, uint32(p))) = uint16(H)
	ac = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[74])))
	if ac != 0 {
		goto T
	}
	bI = Fn10115(m, 754112)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1536)) = base.F64_convert_i32_u(bI)
	aL = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = aL
	dA = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = dC
	Fn9394(m, b+1632, b+944, 2499648, b+928)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
U:
	dD = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = dK
	Fn9876(m, b+1760, b+912, b+896, b+880, b+864)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	bL = *(*int32)(unsafe.Add(a, uint32(b)+1768))
	if bL != 33 {
		goto V
	}
	bM = *(*int32)(unsafe.Add(a, _consts[73]))
	if bM != 0 {
		ba = float64(87832)
		goto W
	}
	bN = Fn9365(m)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	ba = base.F64_convert_i32_u(bN)
W:
	*(*float64)(unsafe.Add(a, uint32(b)+1520)) = ba
	aM = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = aM
	dL = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = dM
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = aM
	dN = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = dN
	Fn9164(m, b+1632, b+832, b+816)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
X:
	f3 = *(*float64)(unsafe.Add(a, uint32(b)+1632))
	if base.F64_eq(f3, float64(0)) != 0 {
		goto Y
	}
	z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = z
	dQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = dQ
	if z == 0 {
		goto p
	}
	f4 = *(*float64)(unsafe.Add(a, uint32(b)+1808))
	ad = base.I32_trunc_sat_f64_u(f4)
	if z != 7 {
		goto Z
	}
	if ad == 0 {
		goto p
	}
Z:
	A = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = A
	dR = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = dR
	if A == 0 {
		goto q
	}
	if A != 7 {
		goto aa
	}
	f5 = *(*float64)(unsafe.Add(a, uint32(b)+1792))
	if base.I32_trunc_sat_f64_u(f5) == 0 {
		goto q
	}
aa:
	I = Fn10114(m, o, 1)
	a = m.M
	ae = d + I
	*(*uint8)(unsafe.Add(a, uint32(ae)+16)) = uint8(W)
	*(*float64)(unsafe.Add(a, uint32(ae)+8)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1776)) = base.F64_convert_i32_u(I)
	bS = Fn10113(m, bo+6244, I)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1744)) = base.F64_convert_i32_u(bS)
	if base.I32_wrap_i64(A) != 32 {
		goto ab
	}
	B = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = B
	dS = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = dV
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = B
	Fn8768(m, b+1632, b+672, b+656, b+640)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	dW = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = dX
ac:
	if base.I32_wrap_i64(z) != 72 {
		goto ad
	}
	bW = *(*int32)(unsafe.Add(a, uint32(d+ad)+12))
	if bW == 0 {
		goto ae
	}
	d4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = d5
	Fn10157(m, b+1680, b+560, 111680, 5593344)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	d9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	ea = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = eb
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = d9
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = d8
	Fn9870(m, b+1632, b+544, b+528, b+512)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	ec = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = ed
af:
	el = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = el
	em = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = em
	goto b
O:
	t = Fn10049(m, T, 72)
	a = m.M
	u = d + t
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = t + 16
	X = 0
	*(*int32)(unsafe.Add(a, uint32(u))) = X
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = c5
	Fn10109(m, t, X, b+1120)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1568)) = base.F64_convert_i32_u(t)
	aF = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = aF
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = c8
	Fn9301(m, b+1632, b+1104, b+1088)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = da
	goto b
g:
	aI = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = aI
	goto h
f:
	dn = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = dq
	Fn9878(m, b+1632, b+1024, b+1008)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	dr = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = ds
	goto i
P:
	if h != 1 {
		goto f
	}
	if r&-129 != 67 {
		goto f
	}
	dh = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = dk
	Fn9060(m, b+1632, b+1056, b+1040)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	dl = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = dm
	goto i
n:
	if base.F64_gt(n, float64(0)) != 0 {
		goto ag
	}
	Y = 0
ah:
	j = Y
	goto Q
ag:
	Y = -1
	goto ah
o:
	dd = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = dg
	Fn9878(m, b+1744, b+992, b+976)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	goto i
R:
	if l&4398046511104 != 0 {
		Z = b + 1632
		*(*int64)(unsafe.Add(a, uint32(Z)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(Z))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(l)), float64(2.251799813685248e+15))
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = int64(uint64(l)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1632)) = base.F64_convert_i32_u(base.I32_wrap_i64(l))
	goto h
T:
	*(*uint16)(unsafe.Add(a, uint32(p)+6)) = uint16(ac)
	goto U
V:
	dO = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = dP
	bQ = *(*int32)(unsafe.Add(a, _consts[75]))
	Fn9034(m, b+1632, b+848, 32, bQ)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	goto X
q:
	Fn10017(m, 42, 97192)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	Fn10017(m, 42, 97192)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	b2 = *(*int32)(unsafe.Add(a, uint32(i)))
	ev = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	ey = *(*int64)(unsafe.Add(a, uint32(l4)))
	ez = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = eA
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = ey
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = ex
	eB = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = eC
	Fn8627(m, b+1632, b2, b+800, b+784, b+768, b+752)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	goto b
ab:
	aN = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = aN
	Fn10157(m, b+1632, b+736, 54560, 6304848)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	aP = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = aP
	dY = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = d1
	Fn9870(m, b+1632, b+720, b+704, b+688)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = d3
	goto ac
ad:
	en = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = eo
	Fn10157(m, b+1664, b+624, 111680, 6304920)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	ep = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	es = *(*int64)(unsafe.Add(a, uint32(l2)))
	et = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = eu
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = es
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = er
	Fn9870(m, b+1712, b+608, b+592, b+576)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	goto b
ae:
	v = Fn10049(m, T, 72)
	a = m.M
	w = d + v
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = v + 16
	af = 0
	*(*int32)(unsafe.Add(a, uint32(w))) = af
	ee = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = ef
	Fn10109(m, v, af, b+496)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w))) = 1
	aR = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = aR
	*(*float64)(unsafe.Add(a, uint32(b)+1488)) = base.F64_convert_i32_u(v)
	eg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	eh = *(*int64)(unsafe.Add(a, uint32(l2)))
	ei = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ei
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = eh
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = eg
	Fn9301(m, b+1632, b+480, b+464)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	ej = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = ek
	goto af
A:
	fk = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = fl
	Fn10157(m, b+1632, b+432, 111680, 6304992)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	fm = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = fn
	gg = *(*float64)(unsafe.Add(a, uint32(l7)))
	fo = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	an = 4
	Fn9120(m, b+1648, an)
	a = m.M
	gh = *(*float64)(unsafe.Add(a, uint32(b)+1648))
	g = d + base.I32_trunc_sat_f64_u(gh)
	*(*uint8)(unsafe.Add(a, uint32(g)+18)) = uint8(r)
	ck = 18627
	*(*uint16)(unsafe.Add(a, uint32(g)+16)) = uint16(ck)
	*(*uint8)(unsafe.Add(a, uint32(g)+19)) = uint8(fo)
	*(*float64)(unsafe.Add(a, uint32(g)+32)) = a5
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = 4694725259725635584
	*(*float64)(unsafe.Add(a, uint32(g)+40)) = K
	*(*float64)(unsafe.Add(a, uint32(g)+48)) = gg
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(an)
	ao = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[76])))
	if ao != 0 {
		goto ai
	}
	cl = Fn10115(m, 908384)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1424)) = base.F64_convert_i32_u(cl)
	a0 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = a0
	fp = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = fr
	Fn9394(m, b+1632, b+416, 5593560, b+400)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
aj:
	fs = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = fv
	fw = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = fx
	Fn9870(m, b+1632, b+384, b+368, b+352)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	fy = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = fy
	fz = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = fz
	goto l
B:
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = e5
	ak = 4
	Fn9120(m, b+1632, ak)
	a = m.M
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = e7
	gb = *(*float64)(unsafe.Add(a, uint32(b)+1744))
	f = d + base.I32_trunc_sat_f64_u(gb)
	ce = 195
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(ce)
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 4694725259725635584
	gc = *(*float64)(unsafe.Add(a, uint32(b)+1808))
	*(*float64)(unsafe.Add(a, uint32(f)+32)) = gc
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*uint8)(unsafe.Add(a, uint32(f)+17)) = uint8(e8)
	gd = *(*float64)(unsafe.Add(a, uint32(b)+1792))
	*(*float64)(unsafe.Add(a, uint32(f)+40)) = gd
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*uint8)(unsafe.Add(a, uint32(f)+18)) = uint8(e9)
	ge = *(*float64)(unsafe.Add(a, uint32(b)+1776))
	*(*float64)(unsafe.Add(a, uint32(f)+48)) = ge
	fa = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*uint8)(unsafe.Add(a, uint32(f)+19)) = uint8(fa)
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(ak)
	al = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[77])))
	if al != 0 {
		goto ak
	}
	cf = Fn10115(m, 754216)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1456)) = base.F64_convert_i32_u(cf)
	aY = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aY
	fb = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = fd
	Fn9394(m, b+1632, b+240, 2499792, b+224)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
al:
	ch = int32(*(*uint8)(unsafe.Add(a, _consts[13])))
	x = Fn10049(m, ch, 72)
	a = m.M
	y = d + x
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = x + 16
	am = 0
	*(*int32)(unsafe.Add(a, uint32(y))) = am
	fe = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ff
	Fn10109(m, x, am, b+208)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1440)) = base.F64_convert_i32_u(x)
	aZ = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aZ
	fg = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = fi
	Fn9301(m, b+1632, b+192, b+176)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	goto E
C:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(aj)
	goto D
ak:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(al)
	goto al
ai:
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(ao)
	goto aj
F:
	fA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = fB
	Fn9872(m, b+1632, b+160)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	fC = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = fC
	fD = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = fD
	goto G
r:
	m.G0 = b + 3984
	return
e:
	fG = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = fH
	goto r
H:
	if a1 == 0 {
		goto e
	}
	fE = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = fE
	fF = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = fF
	cr = Fn10003(m, b+144)
	a = m.M
	if cr != 0 {
		goto I
	}
	goto e
m:
	cx = *(*int32)(unsafe.Add(a, _consts[26]))
	cy = Fn10113(m, cx+6245, o)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1856)) = base.F64_convert_i32_u(cy)
	if base.I32_wrap_i64(C) != 32 {
		goto am
	}
	D = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = D
	fM = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = fM
	fN = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = fN
	fO = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = fO
	fP = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = fP
	*(*int64)(unsafe.Add(a, uint32(b))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = D
	Fn8768(m, b+1632, b+32, b+16, b)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
s:
	gk = *(*float64)(unsafe.Add(a, uint32(b)+1632))
	fW = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fW
	*(*float64)(unsafe.Add(a, uint32(l0))) = gk
	goto r
am:
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = fR
	Fn10157(m, b+1632, b+96, 54560, 6305064)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a3
	fS = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = fS
	fT = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = fT
	fU = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = fV
	Fn9870(m, b+1632, b+80, b+64, b+48)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	goto s
	goto s
}
func Fn8818(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var g, ch, fn, fo, al, ci, fp, fq, cj, ck, fr, fs, ft, am, cl, fu int64
	var fv, fw, fx, fy, an, a8, o, cm, fz, fA, cn, fB, fC, co, fD, fE int64
	var fF, fG, fH, fI, fJ, fK, a9, ba, cp, cq, cr, fL, fM, fN, fO, fP int64
	var fQ, fR, fS, fT, fU, fV, fW, fX, fY, fZ, f0, f1, f2, cs, f3, f4 int64
	var f5, ct, f6, cu, cv, f7, f8, ao, cw, cx, f9, ga, gb, gc, ap, cy int64
	var cz, gd, ge, gf, gg, aq, cA, cB, gh, gi, gj, gk, ar, cC, cD, gl int64
	var gm, gn, gp, cE, cF, cG, cH, cI, gq, cJ, cK, gr, gs, gt, gu, gv int64
	var gw, cL, cM, gx, gy, gz, gA, gB, gC, as, gD, cN, gE, gF, gG, gH int64
	var cO, cP, gI, gJ, gK, gL, gM, gN, gO, gP, cQ, gQ, gR, gS, gT, cR int64
	var gU, gV, gW, gX, gY, gZ, g0, g1, cS, g2, g3, g4, g5, g6, g7, g8 int64
	var g9, ha, hb, hc, cT, hd, he, hf, hg, cU, hh, hi int64
	var hj, c, hk, bb, cV, e, hl, at, h, cW, cX, cY, hm, hn, t, ho int32
	var au, bc, cZ, u, bd, c0, c1, c2, c3, be, c4, bf, R, c5, c6, c7 int32
	var c8, av, bg, S, c9, da, db, bh, bi, dc, dd, de, df, dg, bj, aw int32
	var dh, di, hp, dj, ax, bk, hq, dk, bl, dl, dm, T, dn, do, n, ay int32
	var bm, bn, v, dp, dq, dr, ds, az, dt, hr, hs, du, dv, U, bo, ht int32
	var dw, hu, dx, bp, bq, aA, dy, dz, dA, aB, br, aC, hv, dB, V, dC int32
	var dD, hw, dE, dF, hx, dG, bs, hy, hz, dH, bt, dI, dJ, W, dK, hA int32
	var hB, bu, bv, bw, hC, dL, hD, w, hE, dM, hF, hG, aD, dN, hH, hI int32
	var dO, dP, dQ, dR, dS, x, hJ, bx, by, hK, dT, y, bz, dU, dV, aE int32
	var aF, bA, hL, dW, aG, bB, z, hM, hN, hO, hP, hQ, X, dX, aH, bC int32
	var hR, dY, dZ, d0, d1, hS, bD, d2, d3, d4, d5, d6, d7, d8, hT, d9 int32
	var ea, eb, bE, hU, ec, ed, hV, ee, ef, hW, eg, eh, ei, hX, hY, bF int32
	var bG, Y, bH, bI, p, f, q, d, b, hZ, h0, h1, h2, bJ, h3, h4 int32
	var ej, ek, el, aI, Z, h5, aJ, aa, em, h6, h7, ab, h8, h9, ia, ib int32
	var ic, en, eo, aK, ep, id, aL, aM, ac, eq, er, ad, bK, es, et, bL int32
	var eu, ev, ew, bM, ie, ig, ih, bN, bO, ex, ey, ez, ii, ij, eA, A int32
	var ik, il, im, ae, aN, eB, in, aO, aP, eC, aQ, bP, eD, eE, bQ, eF int32
	var eG, eH, bR, eI, eJ, aR, eK, io, B, af, ip, iq, ir, bS, is, aS int32
	var bT, C, it, iu, iv, iw, ix, bU, iy, iz, iA, iB, eL, aT, bV, D int32
	var iC, iD, iE, iF, iG, E, ag, iH, iI, iJ, bW, iK, aU, bX, F, iL int32
	var iM, iN, iO, iP, bY, iQ, iR, iS, iT, ah, eM, bZ, b0, eN, iU, iV int32
	var iW, eO, iX, eP, eQ, b1, eR, aV, iY, iZ, i0, b2, aW, aX, i1, aY int32
	var b3, eS, eT, eU, eV, aZ, i2, G, ai, i3, i4, i5, b4, i6, a0, b5 int32
	var H, i7, i8, i9, ja, jb, b6, jc, jd, je, jf, eW, a1, b7, I, jg int32
	var jh, ji, jj, jk, J, aj, jl, jm, jn, b8, jo, a2, b9, K, jp, jq int32
	var jr, js, jt, ca, ju, jv, jw, jx, ak, eX, eY, cb, eZ, e0, e1, e2 int32
	var e3, jy, e4, e5, e6, e7, cc, jz, e8, e9, a3, i, r, L, fa, cd float64
	var fb, jA, jB, N, ce, fc, fd, a4, jC, a5, O, j, jD, a6, jE, jF float64
	var fe, ff, fg, a7, P, k, s, l, fh, fi, fj, cf, fk, Q, fl, cg float64
	var fm float64
	_, _, _, _, _, _, _, _, _, _, _, _, _ = hX, iq, iy, iB, iI, iQ, iT, i4, jc, jf, jm, ju, jx
	g = 0
	hj = m.G0
	c = hj - 1216
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(c)+1160)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+1152)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+1120)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+1128)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+1144)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+1136)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+1112)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+1104)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+1096)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+1088)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+1080)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+1072)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+1064)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+1056)) = g
	ch = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	if ch == 6 {
		p = l0
		f = l1
		q = l2
		d = l3
		b = c
		cq = g
		fb = float64(0)
		cr = ch
		goto Y
	}
	fn = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(c)+816)) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+824)) = fo
	Fn8719(m, c+1200, c+816)
	a = m.M
	hk = m.ExcPending
	if hk != 0 {
		goto a
	}
	e3 = float64(0)
	al = 0
	jy = *(*float64)(unsafe.Add(a, uint32(c)+1200))
	if base.F64_eq(jy, e3) != 0 {
		bF = l0
		bG = l1
		Y = l2
		bH = l3
		bI = c
		a9 = al
		cd = e3
		ba = al
		goto t
	}
	bb = 0
	cV = Fn10106(m, bb, bb)
	a = m.M
	e = *(*int32)(unsafe.Add(a, _consts[5]))
	hl = int32(*(*uint8)(unsafe.Add(a, _consts[78])))
	at = Fn10049(m, hl, 7)
	a = m.M
	h = e + at
	*(*int64)(unsafe.Add(a, uint32(h))) = 281474976841728
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = bb
	cW = at + 16
	cX = 2147483647
	if uint32(cW) < uint32(cX) {
		goto Z
	}
	cY = cX
aa:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = cY
	ci = 7
	*(*int64)(unsafe.Add(a, uint32(c)+1160)) = ci
	e4 = base.F64_convert_i32_u(at)
	*(*float64)(unsafe.Add(a, uint32(c)+1152)) = e4
	*(*int64)(unsafe.Add(a, uint32(c)+1144)) = ci
	*(*float64)(unsafe.Add(a, uint32(c)+1136)) = e4
	fp = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(c)+800)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+808)) = fq
	Fn9188(m, c+1200, c+800)
	a = m.M
	hm = m.ExcPending
	if hm != 0 {
		goto a
	}
	e5 = float64(0)
	e6 = base.F64_convert_i32_u(cV)
	cj = 72
	e7 = *(*float64)(unsafe.Add(a, uint32(c)+1200))
	if base.F64_gt(e7, e5) == 0 {
		bF = l0
		bG = l1
		Y = l2
		bH = l3
		bI = c
		a9 = cj
		cd = e6
		ba = al
		goto t
	}
	cc = e5
ab:
	ck = 1
	*(*int64)(unsafe.Add(a, uint32(c)+1144)) = ck
	*(*float64)(unsafe.Add(a, uint32(c)+1136)) = cc
	fr = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(c)+784)) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+792)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(c)+1136))
	*(*int64)(unsafe.Add(a, uint32(c)+768)) = ft
	*(*int64)(unsafe.Add(a, uint32(c)+776)) = ck
	Fn9193(m, c+1200, c+784, c+768)
	a = m.M
	hn = m.ExcPending
	if hn != 0 {
		goto a
	}
	am = 0
	*(*int64)(unsafe.Add(a, uint32(c)+1120)) = am
	*(*int64)(unsafe.Add(a, uint32(c)+1128)) = am
	jz = *(*float64)(unsafe.Add(a, uint32(c)+1200))
	e8 = float64(0)
	cl = *(*int64)(unsafe.Add(a, uint32(c)+1208))
	t = base.I32_wrap_i64(cl)
	if 66 < t {
		goto ac
	}
	if uint32(t+-35) < 2 {
		goto e
	}
	if t == 1 {
		goto e
	}
	a3 = e8
	a8 = am
u:
	if base.I32_trunc_sat_f64_u(a3) == 0 {
		goto c
	}
	i = a3
	o = a8
ad:
	au = base.I32_wrap_i64(o)
	if au == 5 {
		n = 0
		goto v
	}
	bc = base.I32_trunc_sat_f64_u(i)
	cZ = 2147483647
	if uint32(bc) < uint32(cZ) {
		goto ae
	}
	u = cZ
af:
	bd = *(*int32)(unsafe.Add(a, uint32(e+bc)))
	if au != 67 {
		goto ag
	}
	c0 = 1
	c1 = bd << (uint(c0) % 32)
	if c0 <= c1 {
		goto ah
	}
	T = 374761393
j:
	dn = (int32(uint32(T)>>15) ^ T) * -2048144777
	do = (int32(uint32(dn)>>13) ^ dn) * -1028477379
	n = int32(uint32(do)>>16) ^ do
v:
	if at == 0 {
		goto b
	}
	ay = int32(*(*uint16)(unsafe.Add(a, uint32(h)+6)))
	if ay != 0 {
		goto ai
	}
	bm = *(*int32)(unsafe.Add(a, uint32(h)))
	bn = bm * 20
	v = *(*int32)(unsafe.Add(a, uint32(h)+12))
	dp = bn + v
	if au != 5 {
		goto aj
	}
	if bn < 1 {
		goto b
	}
	dq = base.I32_trunc_sat_f64_u(i)
	dr = 2147483647
	if uint32(dq) < uint32(dr) {
		goto ak
	}
	ds = dr
al:
	az = v
am:
	dt = e + az
	hr = *(*int32)(unsafe.Add(a, uint32(dt+4)))
	if hr != ds {
		goto an
	}
	hs = int32(*(*uint8)(unsafe.Add(a, uint32(dt+18))))
	if hs&255 == 5 {
		w = az
		goto d
	}
an:
	du = az + 20
	if du < dp {
		az = du
		goto am
	}
b:
	fF = *(*int64)(unsafe.Add(a, uint32(c)+1160))
	*(*int64)(unsafe.Add(a, uint32(c)+648)) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(c)+1152))
	*(*int64)(unsafe.Add(a, uint32(c)+640)) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(c)+1120))
	*(*int64)(unsafe.Add(a, uint32(c)+624)) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(c)+1128))
	*(*int64)(unsafe.Add(a, uint32(c)+632)) = fI
	hX = Fn9137(m, c+640, c+624, n, 14)
	a = m.M
	hY = m.ExcPending
	if hY != 0 {
		goto a
	}
	fJ = *(*int64)(unsafe.Add(a, uint32(c)+1120))
	*(*int64)(unsafe.Add(a, uint32(c)+608)) = fJ
	fK = *(*int64)(unsafe.Add(a, uint32(c)+1128))
	*(*int64)(unsafe.Add(a, uint32(c)+616)) = fK
	Fn10120(m, c+1200, cV, c+608)
	a = m.M
c:
	fa = base.F64_add(cc, float64(1))
	if base.F64_lt(fa, e7) != 0 {
		cc = fa
		goto ab
	}
	bF = l0
	bG = l1
	Y = l2
	bH = l3
	bI = c
	a9 = cj
	cd = e6
	ba = al
t:
	cp = 0
	*(*int64)(unsafe.Add(a, uint32(Y)+8)) = cp
	*(*int64)(unsafe.Add(a, uint32(Y))) = cp
	p = bF
	f = bG
	q = Y
	d = bH
	b = bI
	cq = a9
	fb = cd
	cr = ba
Y:
	hZ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	switch hZ + -35 {
	case 0:
		goto ao
	case 1:
		goto ap
	default:
	}
w:
	fY = *(*int64)(unsafe.Add(a, uint32(d)+8))
	bJ = base.I32_wrap_i64(fY)
	if bJ != 1 {
		goto aq
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if h3 != 1 {
		goto ar
	}
	jA = *(*float64)(unsafe.Add(a, uint32(d)))
	N = jA
as:
	ce = float64(0)
	if base.F64_gt(N, ce)|base.F64_lt(N, ce) != 1 {
		a4 = ce
		goto k
	}
	if base.F64_ne(base.F64_abs(N), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto at
	}
	a4 = N
k:
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = a4
	ej = 0
	ek = *(*int32)(unsafe.Add(a, _consts[5]))
	el = int32(*(*uint8)(unsafe.Add(a, _consts[13])))
	aI = Fn10049(m, el, 72)
	a = m.M
	Z = ek + aI
	*(*int64)(unsafe.Add(a, uint32(Z)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = aI + 16
	*(*int32)(unsafe.Add(a, uint32(Z))) = ej
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = f2
	Fn10109(m, aI, ej, b+352)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Z))) = 2
	*(*int64)(unsafe.Add(a, uint32(Z)+24)) = 4621819117588971520
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = base.F64_convert_i32_u(aI)
	cs = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = cs
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cs
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = f3
	Fn8762(m, b+1104, b+336)
	a = m.M
	h5 = m.ExcPending
	if h5 != 0 {
		goto a
	}
	aJ = Fn10049(m, el, 72)
	a = m.M
	aa = ek + aJ
	*(*int64)(unsafe.Add(a, uint32(aa)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = aJ + 16
	em = 0
	*(*int32)(unsafe.Add(a, uint32(aa))) = em
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = f4
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = f5
	Fn10109(m, aJ, em, b+320)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aa))) = 2
	*(*int64)(unsafe.Add(a, uint32(aa)+24)) = -2243003720663040
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = base.F64_convert_i32_u(aJ)
	ct = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = ct
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ct
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = f6
	Fn8761(m, b+1088, b+304)
	a = m.M
	h6 = m.ExcPending
	if h6 != 0 {
		goto a
	}
	cu = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = cu
	cv = 4676634170280116224
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = cv
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cv
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cu
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = f7
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = f8
	Fn8883(m, d, b+288, b+272)
	a = m.M
	h7 = m.ExcPending
	if h7 != 0 {
		goto a
	}
x:
	jC = *(*float64)(unsafe.Add(a, uint32(d)))
	en = base.I32_trunc_sat_f64_u(jC)
	cF = int64(*(*uint32)(unsafe.Add(a, uint32(d)+8)))
	if cF != 0 {
		goto au
	}
	if en == 0 {
		goto y
	}
au:
	eo = *(*int32)(unsafe.Add(a, _consts[5]))
	aK = eo + en
	ep = *(*int32)(unsafe.Add(a, uint32(aK)))
	if ep != -1 {
		bM = ep
		goto z
	}
	a5 = float64(0)
	id = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(eo+(id-aL)+-4)))
	if aM < 0 {
		j = a5
		goto f
	}
	ac = base.I32_wrap_i64(cF)
	if 83 <= ac {
		goto av
	}
	ad = 1
l:
	bK = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	if -1 < bK {
		goto aw
	}
	if aM < aL {
		j = a5
		goto f
	}
	O = base.F64_floor(base.F64_div(base.F64_convert_i32_s(aM-aL), base.F64_convert_i32_u(ad)))
	if base.F64_gt(O, float64(-2.147483649e+09)) == 0 {
		goto A
	}
	if base.F64_lt(O, float64(2.147483648e+09)) == 0 {
		goto A
	}
	bL = base.I32_trunc_sat_f64_s(O)
ax:
	if bL < 0 {
		j = a5
		goto f
	}
	eu = bL
ay:
	j = base.F64_convert_i32_u(eu)
f:
	if base.F64_gt(j, float64(-2.147483649e+09)) == 0 {
		goto B
	}
	if base.F64_lt(j, float64(2.147483648e+09)) == 0 {
		goto B
	}
	bM = base.I32_trunc_sat_f64_s(j)
z:
	if bM != 0 {
		goto y
	}
	cG = 0
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = cG
	*(*int64)(unsafe.Add(a, uint32(d))) = cG
y:
	cH = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = cH
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = cH
	if base.I32_wrap_i64(cr) != 0 {
		goto az
	}
	jD = *(*float64)(unsafe.Add(a, uint32(q)))
	if base.I32_trunc_sat_f64_u(jD) == 0 {
		goto aA
	}
az:
	ie = 0
	ig = *(*int32)(unsafe.Add(a, _consts[5]))
	ih = int32(*(*uint8)(unsafe.Add(a, _consts[78])))
	bN = Fn10049(m, ih, 7)
	a = m.M
	bO = ig + bN
	*(*int64)(unsafe.Add(a, uint32(bO))) = 281474976841728
	*(*int32)(unsafe.Add(a, uint32(bO)+8)) = ie
	ex = bN + 16
	ey = 2147483647
	if uint32(ex) < uint32(ey) {
		goto aB
	}
	ez = ey
aC:
	*(*int32)(unsafe.Add(a, uint32(bO)+12)) = ez
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = base.F64_convert_i32_u(bN)
	cI = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = cI
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = cI
	gq = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = gq
	cJ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = cJ
	cK = 0
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = cK
	gr = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = gr
	gs = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = gs
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cK
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cJ
	gt = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = gt
	gu = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = gu
	Fn9292(m, b+1200, b+256, b+240, b+224)
	a = m.M
	ii = m.ExcPending
	if ii != 0 {
		goto a
	}
	gv = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = gv
	gw = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = gw
aA:
	cL = 195
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = cL
	cM = 0
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = cM
	gx = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = gx
	gy = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = gy
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cM
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cL
	gz = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = gz
	gA = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = gA
	gB = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = gB
	gC = *(*int64)(unsafe.Add(a, uint32(q)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = gC
	Fn9152(m, b+1200, b+208, b+192, b+176, b+160)
	a = m.M
	ij = m.ExcPending
	if ij != 0 {
		goto a
	}
	as = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = as
	gD = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(f))) = gD
	a6 = *(*float64)(unsafe.Add(a, uint32(f)))
	eA = base.I32_trunc_sat_f64_u(a6)
	A = base.I32_wrap_i64(as)
	if A != 0 {
		goto C
	}
	if eA != 0 {
		goto C
	}
	cN = 0
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = cN
	*(*int64)(unsafe.Add(a, uint32(p))) = cN
m:
	m.G0 = b + 1216
	return
a:
	return
Z:
	cY = cW
	goto aa
e:
	*(*int64)(unsafe.Add(a, uint32(c)+1208)) = cl
	*(*float64)(unsafe.Add(a, uint32(c)+1200)) = jz
	if t&-129 != 67 {
		goto aD
	}
	fu = *(*int64)(unsafe.Add(a, uint32(c)+1208))
	*(*int64)(unsafe.Add(a, uint32(c)+1192)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(c)+1200))
	*(*int64)(unsafe.Add(a, uint32(c)+1184)) = fv
aE:
	fy = *(*int64)(unsafe.Add(a, uint32(c)+1184))
	*(*int64)(unsafe.Add(a, uint32(c)+1120)) = fy
	an = *(*int64)(unsafe.Add(a, uint32(c)+1192))
	*(*int64)(unsafe.Add(a, uint32(c)+1128)) = an
	e9 = *(*float64)(unsafe.Add(a, uint32(c)+1120))
	if base.I32_wrap_i64(an) != 0 {
		i = e9
		o = an
		goto ad
	}
	a3 = e9
	a8 = an
	goto u
ac:
	if t == 195 {
		goto e
	}
	if t != 67 {
		a3 = e8
		a8 = am
		goto u
	}
	goto e
aD:
	fw = *(*int64)(unsafe.Add(a, uint32(c)+1208))
	*(*int64)(unsafe.Add(a, uint32(c)+760)) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(c)+1200))
	*(*int64)(unsafe.Add(a, uint32(c)+752)) = fx
	Fn9072(m, c+1184, c+752)
	a = m.M
	ho = m.ExcPending
	if ho != 0 {
		goto a
	}
	goto aE
ae:
	u = bc
	goto af
ag:
	bj = bd + u
	if bd < 4 {
		ax = u
		bk = 374761393
		goto aF
	}
	aw = u
	dh = 374761393
aG:
	di = aw + 4
	hp = *(*int32)(unsafe.Add(a, uint32(e+4+aw)))
	dj = base.I32_rotl(hp*-1028477379+dh, int32(17)) * 668265263
	if aw+8 <= bj {
		aw = di
		dh = dj
		goto aG
	}
	ax = di
	bk = dj
aF:
	if bj == ax {
		bl = bk
		goto aH
	}
	hq = *(*int32)(unsafe.Add(a, uint32(e+ax)+4))
	dk = -1
	bl = base.I32_rotl(hq&int32(int64(dk<<(uint((bj-ax)<<3)%32))^int64(dk))*-1028477379+bk, int32(17)) * 668265263
aH:
	dl = (int32(uint32(bl)>>15) ^ bl) * -2048144777
	dm = (int32(uint32(dl)>>13) ^ dl) * -1028477379
	n = int32(uint32(dm)>>16) ^ dm
	goto v
ah:
	c2 = c1 + u
	c3 = 0
	be = c3
	c4 = c3
	bf = 374761393
	R = u + 2
aI:
	c5 = int32(*(*uint16)(unsafe.Add(a, uint32(e+R+2))))
	c6 = int32(int64(c5&255<<(uint(be)%32)) | int64(c4))
	c7 = be + 8
	if c7 != 32 {
		av = c7
		bg = c6
		S = bf
		goto aJ
	}
	c8 = 0
	av = c8
	bg = c8
	S = base.I32_rotl(c6*-1028477379+bf, int32(17)) * 668265263
aJ:
	c9 = int32(uint32(c5) >> 8)
	if c9 == 0 {
		bh = av
		bi = bg
		goto aK
	}
	da = int32(int64(c9<<(uint(av)%32)) | int64(bg))
	db = av + 8
	if db == 32 {
		goto aL
	}
	bh = db
	bi = da
aK:
	if c2 <= R {
		goto aM
	}
	de = bh
	df = bi
	dg = S
aN:
	be = de
	c4 = df
	bf = dg
	R = R + 2
	goto aI
aM:
	if bh == 0 {
		T = S
		goto j
	}
	T = base.I32_rotl(bi*-1028477379+S, int32(17)) * 668265263
	goto j
aL:
	dc = base.I32_rotl(da*-1028477379+S, int32(17)) * 668265263
	dd = 0
	if R < c2 {
		de = dd
		df = dd
		dg = dc
		goto aN
	}
	T = dc
	goto j
D:
	if ei != 0 {
		goto c
	}
	goto b
E:
	if base.F64_lt(L, float64(0)) != 0 {
		goto aO
	}
	eg = 2147483647
aP:
	if base.F64_ne(L, L) != 0 {
		goto aQ
	}
	eh = eg
aR:
	ei = eh
	goto D
ai:
	if au != 5 {
		goto aS
	}
	dM = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	if dM == 0 {
		goto b
	}
	hF = *(*int32)(unsafe.Add(a, _consts[79]))
	hG = *(*int32)(unsafe.Add(a, uint32(e+hF+ay*24)+8))
	aD = e + 17 + hG
	dN = dM
aT:
	hH = *(*int32)(unsafe.Add(a, uint32(aD+-5)))
	if hH != base.I32_trunc_sat_f64_u(i) {
		goto aU
	}
	hI = int32(*(*uint8)(unsafe.Add(a, uint32(aD))))
	if hI&255 == 5 {
		goto c
	}
aU:
	dO = dN + -1
	if dO == 0 {
		goto b
	}
	aD = aD + 12
	dN = dO
	goto aT
d:
	if w == 0 {
		goto b
	}
	hE = *(*int32)(unsafe.Add(a, uint32(h)+12))
	L = base.F64_add(base.F64_div(base.F64_convert_i32_s(w-hE), float64(20)), float64(1))
	if base.F64_gt(L, float64(-2.147483649e+09)) == 0 {
		goto E
	}
	if base.F64_lt(L, float64(2.147483648e+09)) == 0 {
		goto E
	}
	ei = base.I32_trunc_sat_f64_s(L)
	goto D
aj:
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if dv&8 != 0 {
		goto aV
	}
	if bn < 1 {
		goto b
	}
	U = v
aW:
	bo = e + U
	ht = *(*int32)(unsafe.Add(a, uint32(bo)))
	if ht != n {
		goto aX
	}
	dw = *(*int32)(unsafe.Add(a, uint32(bo+4)))
	if dw == base.I32_trunc_sat_f64_u(i) {
		w = U
		goto d
	}
	cm = int64(*(*uint8)(unsafe.Add(a, uint32(bo+18))))
	*(*float64)(unsafe.Add(a, uint32(c)+1184)) = i
	*(*float64)(unsafe.Add(a, uint32(c)+1200)) = base.F64_convert_i32_s(dw)
	*(*int64)(unsafe.Add(a, uint32(c)+680)) = o
	*(*int64)(unsafe.Add(a, uint32(c)+664)) = cm
	*(*int64)(unsafe.Add(a, uint32(c)+1192)) = o
	*(*int64)(unsafe.Add(a, uint32(c)+1208)) = cm
	fz = *(*int64)(unsafe.Add(a, uint32(c)+1184))
	*(*int64)(unsafe.Add(a, uint32(c)+672)) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(c)+1200))
	*(*int64)(unsafe.Add(a, uint32(c)+656)) = fA
	hu = Fn10130(m, c+672, c+656)
	a = m.M
	if hu != 0 {
		w = U
		goto d
	}
aX:
	dx = U + 20
	if dx < dp {
		U = dx
		goto aW
	}
	goto b
ak:
	ds = dq
	goto al
aV:
	if dv&32 == 0 {
		goto aY
	}
	bp = e + v
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(bp)+19)))
	aA = bq & 31
	dy = int32(1) << (uint(bq) % 32)
	if dy < 16 {
		aB = 0
		goto F
	}
	if 15 < uint32(aA) {
		goto aZ
	}
	r = base.F64_convert_i32_u(int32(5) << (uint(aA) % 32))
a0:
	if base.F64_gt(r, float64(-2.147483649e+09)) == 0 {
		goto G
	}
	if base.F64_lt(r, float64(2.147483648e+09)) == 0 {
		goto G
	}
	aB = base.I32_trunc_sat_f64_s(r)
F:
	br = int32(int64(bp) + int64(int32(20)<<(uint(bq)%32)))
	if aB == 0 {
		goto a1
	}
	base.MemoryFill(m, br, int32(0), aB)
a1:
	if bm < 1 {
		goto a2
	}
	aC = 0
a3:
	hv = *(*int32)(unsafe.Add(a, uint32(bp+aC*20)))
	dB = hv
a4:
	V = dB & int32(int64(int32(2)<<(uint(aA)%32))+int64(int32(-1)))
	if dy < 32769 {
		goto a5
	}
	dC = 2
	dD = br + int32(uint32(V)>>(uint(dC)%32))*20 + V<<(uint(dC)%32)&12
	hw = *(*int32)(unsafe.Add(a, uint32(dD)))
	if hw != 0 {
		goto H
	}
	dE = aC + 1
	*(*int32)(unsafe.Add(a, uint32(dD))) = dE
	bs = dE
a6:
	if bs != bm {
		aC = bs
		goto a3
	}
a2:
	hy = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	hz = hy & 223
	*(*uint8)(unsafe.Add(a, uint32(h)+4)) = uint8(hz)
aY:
	dH = e + v
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(dH)+19)))
	dI = int32(int64(dH) + int64(int32(20)<<(uint(bt)%32)))
	dJ = n
a7:
	W = dJ & int32(int64(int32(2)<<(uint(bt)%32))+int64(int32(-1)))
	if int32(1)<<(uint(bt)%32) < 32769 {
		goto a8
	}
	dK = 2
	hA = *(*int32)(unsafe.Add(a, uint32(dI+int32(uint32(W)>>(uint(dK)%32))*20+W<<(uint(dK)%32)&12)))
	bu = hA
a9:
	if bu == 0 {
		goto b
	}
	bv = v + -20 + bu*20
	bw = e + bv
	hC = *(*int32)(unsafe.Add(a, uint32(bw)))
	if hC != n {
		goto ba
	}
	dL = *(*int32)(unsafe.Add(a, uint32(bw)+4))
	if dL == base.I32_trunc_sat_f64_u(i) {
		w = bv
		goto d
	}
	cn = int64(*(*uint8)(unsafe.Add(a, uint32(bw)+18)))
	*(*float64)(unsafe.Add(a, uint32(c)+1184)) = i
	*(*float64)(unsafe.Add(a, uint32(c)+1200)) = base.F64_convert_i32_s(dL)
	*(*int64)(unsafe.Add(a, uint32(c)+712)) = o
	*(*int64)(unsafe.Add(a, uint32(c)+696)) = cn
	*(*int64)(unsafe.Add(a, uint32(c)+1192)) = o
	*(*int64)(unsafe.Add(a, uint32(c)+1208)) = cn
	fB = *(*int64)(unsafe.Add(a, uint32(c)+1184))
	*(*int64)(unsafe.Add(a, uint32(c)+704)) = fB
	fC = *(*int64)(unsafe.Add(a, uint32(c)+1200))
	*(*int64)(unsafe.Add(a, uint32(c)+688)) = fC
	hD = Fn10130(m, c+704, c+688)
	a = m.M
	if hD != 0 {
		w = bv
		goto d
	}
ba:
	dJ = W + 1
	goto a7
G:
	if base.F64_lt(r, float64(0)) != 0 {
		goto bb
	}
	dz = 2147483647
bc:
	if base.F64_ne(r, r) != 0 {
		goto bd
	}
	dA = dz
be:
	aB = dA
	goto F
aZ:
	r = base.F64_convert_i32_s(int32(10) << (uint(aA) % 32))
	goto a0
bb:
	dz = -2147483648
	goto bc
bd:
	dA = 0
	goto be
bf:
	dG = aC + 1
	*(*uint16)(unsafe.Add(a, uint32(dF))) = uint16(dG)
	bs = dG
	goto a6
H:
	dB = V + 1
	goto a4
a5:
	dF = br + V>>3*20 + V<<1&14
	hx = int32(*(*uint16)(unsafe.Add(a, uint32(dF))))
	if hx == 0 {
		goto bf
	}
	goto H
a8:
	hB = int32(*(*uint16)(unsafe.Add(a, uint32(dI+W>>3*20+W<<1&14))))
	bu = hB
	goto a9
aS:
	if ay == 1 {
		goto b
	}
	dP = *(*int32)(unsafe.Add(a, _consts[79]))
	dQ = ay * 24
	dR = dP + dQ
	dS = e + dR
	x = int32(*(*uint16)(unsafe.Add(a, uint32(dS)+6)))
	if 11 < uint32(x) {
		goto bg
	}
	if x == 0 {
		goto b
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(dS)+8))
	bx = e + hJ + 8
	by = 0
bh:
	hK = *(*int32)(unsafe.Add(a, uint32(bx)))
	if hK == n {
		goto bi
	}
	dT = by + 1
	if x != dT {
		bx = bx + 12
		by = dT
		goto bh
	}
	goto b
I:
	hV = *(*int32)(unsafe.Add(a, uint32(e+ed+dQ)+8))
	ee = e + hV + ec*12
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	if ef == base.I32_trunc_sat_f64_u(i) {
		goto c
	}
	co = int64(*(*uint8)(unsafe.Add(a, uint32(ee+5))))
	*(*float64)(unsafe.Add(a, uint32(c)+1184)) = i
	*(*float64)(unsafe.Add(a, uint32(c)+1200)) = base.F64_convert_i32_s(ef)
	*(*int64)(unsafe.Add(a, uint32(c)+744)) = o
	*(*int64)(unsafe.Add(a, uint32(c)+728)) = co
	*(*int64)(unsafe.Add(a, uint32(c)+1192)) = o
	*(*int64)(unsafe.Add(a, uint32(c)+1208)) = co
	fD = *(*int64)(unsafe.Add(a, uint32(c)+1184))
	*(*int64)(unsafe.Add(a, uint32(c)+736)) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(c)+1200))
	*(*int64)(unsafe.Add(a, uint32(c)+720)) = fE
	hW = Fn10130(m, c+736, c+720)
	a = m.M
	if hW == 0 {
		goto b
	}
	goto c
bi:
	ec = by + 1
	ed = dP
	goto I
bg:
	y = *(*int32)(unsafe.Add(a, _consts[5]))
	bz = y + dR
	dU = *(*int32)(unsafe.Add(a, uint32(bz)+12))
	dV = *(*int32)(unsafe.Add(a, uint32(bz)+8))
	aE = 32
bj:
	aF = aE << 1
	if aE < x<<1 {
		aE = aF
		goto bj
	}
	bA = aE + -1
	if dU != 0 {
		d2 = dU
		goto bk
	}
	if uint32(aF) < 8193 {
		goto bl
	}
	hL = Fn10019(m, aF, 0)
	a = m.M
	X = hL
n:
	dX = 2147483647
	if uint32(X) < uint32(dX) {
		goto bm
	}
	aH = dX
bn:
	if x < 1 {
		goto bo
	}
	bC = 0
bp:
	hR = *(*int32)(unsafe.Add(a, uint32(y+dV+8+bC*12)))
	dY = hR
bq:
	dZ = dY & bA
	d0 = 1
	d1 = y + aH + dZ<<(uint(d0)%32)
	hS = int32(*(*uint16)(unsafe.Add(a, uint32(d1))))
	if hS != 0 {
		dY = dZ + d0
		goto bq
	}
	bD = bC + 1
	*(*uint16)(unsafe.Add(a, uint32(d1))) = uint16(bD)
	if bD < x {
		bC = bD
		goto bp
	}
bo:
	*(*int32)(unsafe.Add(a, uint32(bz)+12)) = aH
	d2 = aH
bk:
	d3 = y + d2
	d4 = n & bA
	d5 = int32(*(*uint16)(unsafe.Add(a, uint32(d3+d4<<1))))
	if d5 == 0 {
		goto J
	}
	d6 = d5
	d7 = d4
br:
	d8 = d6 & 65535
	hT = *(*int32)(unsafe.Add(a, uint32(y+dV+-4+d8*12)))
	if hT == n {
		goto bs
	}
	d9 = 1
	ea = (d7 + d9) & bA
	eb = int32(*(*uint16)(unsafe.Add(a, uint32(d3+ea<<(uint(d9)%32)))))
	if eb == 0 {
		goto J
	}
	d6 = eb
	d7 = ea
	goto br
K:
	if bE == 0 {
		goto b
	}
	hU = *(*int32)(unsafe.Add(a, _consts[79]))
	ec = bE
	ed = hU
	goto I
bl:
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aF)>>3))+uint32(_consts[80]))))
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(dW<<1)+uint32(_consts[67]))))
	bB = dW * 12
	z = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[68])))
	hM = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[69])))
	if uint32(hM) <= uint32(z) {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[68]))) = z + aG
	hN = 0
	hO = *(*int32)(unsafe.Add(a, _consts[70]))
	hP = 254
	*(*uint8)(unsafe.Add(a, uint32(hO+int32(uint32(z)>>4)))) = uint8(hP)
	if aG == hN {
		X = z
		goto n
	}
	base.MemoryFill(m, y+z, int32(0), aG)
	X = z
	goto n
bt:
	hQ = Fn10019(m, aG, 0)
	a = m.M
	X = hQ
	goto n
bm:
	aH = X
	goto bn
J:
	bE = 0
	goto K
bs:
	bE = d8
	goto K
aO:
	eg = -2147483648
	goto aP
aQ:
	eh = 0
	goto aR
ap:
	fR = *(*int64)(unsafe.Add(a, uint32(d)+8))
	if fR&4294967167 != 67 {
		goto bu
	}
	fS = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = fS
	fT = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = fT
bv:
	fW = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = fW
	fX = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(d))) = fX
	goto w
ao:
	h0 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if h0 != 1 {
		goto bw
	}
	fL = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = fL
	fM = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = fM
bx:
	fP = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = fP
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(d))) = fQ
	goto w
bw:
	fN = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = fN
	fO = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = fO
	Fn9062(m, b+1200, b+576)
	a = m.M
	h1 = m.ExcPending
	if h1 != 0 {
		goto a
	}
	goto bx
bu:
	fU = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = fV
	Fn9072(m, b+1200, b+592)
	a = m.M
	h2 = m.ExcPending
	if h2 != 0 {
		goto a
	}
	goto bv
aq:
	if bJ&-129 != 67 {
		goto by
	}
	ab = bJ & 255
	if 80 < ab {
		goto bz
	}
	if ab == 67 {
		goto bA
	}
	if ab != 72 {
		goto L
	}
	ao = 1
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = ao
	cw = 0
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = cw
	cx = 4621819117588971520
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = cx
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = ao
	f9 = *(*int64)(unsafe.Add(a, uint32(d)+8))
	ga = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = cw
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = cx
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = ga
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = f9
	Fn8738(m, b+1200, b+560, b+544, b+528)
	a = m.M
	h8 = m.ExcPending
	if h8 != 0 {
		goto a
	}
	gb = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = gb
	gc = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = gc
o:
	gn = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = gn
	gp = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(d))) = gp
	goto x
ar:
	fZ = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = fZ
	f0 = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = f0
	Fn9062(m, b+1200, b+368)
	a = m.M
	h4 = m.ExcPending
	if h4 != 0 {
		goto a
	}
	jB = *(*float64)(unsafe.Add(a, uint32(b)+1200))
	N = jB
	goto as
at:
	fc = float64(0)
	fd = base.F64_trunc(N)
	if base.F64_eq(fd, fc) != 0 {
		a4 = fc
		goto k
	}
	a4 = fd
	goto k
by:
	cE = 0
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = cE
	*(*int64)(unsafe.Add(a, uint32(d))) = cE
	goto x
bA:
	ar = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = ar
	cC = 0
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = cC
	cD = 4621819117588971520
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = cD
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = ar
	gl = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = gl
	gm = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = gm
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = cC
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = cD
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ar
	Fn9617(m, b+1136, b+512, b+496, b+480)
	a = m.M
	ic = m.ExcPending
	if ic != 0 {
		goto a
	}
	goto o
L:
	Fn10017(m, 42, 46584)
	a = m.M
	ib = m.ExcPending
	if ib != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bz:
	if ab == 81 {
		goto bB
	}
	if ab != 195 {
		goto L
	}
	ap = 1
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = ap
	cy = 0
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = cy
	cz = 4621819117588971520
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = cz
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = ap
	gd = *(*int64)(unsafe.Add(a, uint32(d)+8))
	ge = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cy
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cz
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ge
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = gd
	Fn9528(m, b+1200, b+464, b+448, b+432)
	a = m.M
	h9 = m.ExcPending
	if h9 != 0 {
		goto a
	}
	gf = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = gf
	gg = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = gg
	goto o
bB:
	aq = 1
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = aq
	cA = 0
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = cA
	cB = 4621819117588971520
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = cB
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = aq
	gh = *(*int64)(unsafe.Add(a, uint32(d)+8))
	gi = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cA
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cB
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = gi
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = gh
	Fn9180(m, b+1200, b+416, b+400, b+384)
	a = m.M
	ia = m.ExcPending
	if ia != 0 {
		goto a
	}
	gj = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = gj
	gk = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = gk
	goto o
av:
	if !(85 <= uint32(ac)) {
		ad = 2
		goto l
	}
	if !(87 <= uint32(ac)) {
		ad = 4
		goto l
	}
	if ac == 90 {
		goto bC
	}
	eq = 8
bD:
	if ac == 89 {
		goto bE
	}
	er = eq
bF:
	ad = er
	goto l
bC:
	eq = 4
	goto bD
bE:
	er = 2
	goto bF
A:
	if base.F64_lt(O, float64(0)) != 0 {
		goto bG
	}
	es = 2147483647
bH:
	if base.F64_ne(O, O) != 0 {
		goto bI
	}
	et = es
bJ:
	bL = et
	goto ax
aw:
	if bK*ad+aL <= aM {
		eu = bK
		goto ay
	}
	j = a5
	goto f
bG:
	es = -2147483648
	goto bH
bI:
	et = 0
	goto bJ
B:
	if base.F64_lt(j, float64(0)) != 0 {
		goto bK
	}
	ev = 2147483647
bL:
	if base.F64_ne(j, j) != 0 {
		goto bM
	}
	ew = ev
bN:
	bM = ew
	goto z
bK:
	ev = -2147483648
	goto bL
bM:
	ew = 0
	goto bN
aB:
	ez = ex
	goto aC
C:
	if A != 1 {
		goto bO
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1168)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = as
	if as != 1 {
		goto bP
	}
	fe = a6
	ff = a6
bQ:
	fg = base.F64_sub(ff, fe)
	if base.F64_ne(fg, fg) != 0 {
		goto bR
	}
	cO = 1
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = cO
	cP = 4621819117588971520
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = cP
	gI = *(*int64)(unsafe.Add(a, uint32(f)+8))
	gJ = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(b))) = cP
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cO
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = gJ
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = gI
	Fn9422(m, b+1200, b+16, b)
	a = m.M
	im = m.ExcPending
	if im != 0 {
		goto a
	}
	gK = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = gK
	gL = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = gL
bS:
	gM = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = gM
	gN = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(p))) = gN
	goto m
bO:
	if A&-129 != 67 {
		goto bT
	}
	ae = *(*int32)(unsafe.Add(a, _consts[5]))
	aN = ae + eA
	eB = *(*int32)(unsafe.Add(a, uint32(aN)))
	if eB != -1 {
		bR = eB
		goto M
	}
	a7 = float64(0)
	in = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+8))
	aP = *(*int32)(unsafe.Add(a, uint32(ae+(in-aO)+-4)))
	if aP < 0 {
		k = a7
		goto g
	}
	if 83 <= uint32(A) {
		goto bU
	}
	aQ = 1
N:
	bP = *(*int32)(unsafe.Add(a, uint32(aN)+12))
	if -1 < bP {
		goto bV
	}
	if aP < aO {
		k = a7
		goto g
	}
	P = base.F64_floor(base.F64_div(base.F64_convert_i32_s(aP-aO), base.F64_convert_i32_u(aQ)))
	if base.F64_gt(P, float64(-2.147483649e+09)) == 0 {
		goto O
	}
	if base.F64_lt(P, float64(2.147483648e+09)) == 0 {
		goto O
	}
	bQ = base.I32_trunc_sat_f64_s(P)
bW:
	if bQ < 0 {
		k = a7
		goto g
	}
	eF = bQ
bX:
	k = base.F64_convert_i32_u(eF)
g:
	if base.F64_gt(k, float64(-2.147483649e+09)) == 0 {
		goto P
	}
	if base.F64_lt(k, float64(2.147483648e+09)) == 0 {
		goto P
	}
	bR = base.I32_trunc_sat_f64_s(k)
M:
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = 1
	s = base.F64_add(base.F64_convert_i32_s(bR), float64(2))
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = s
	if base.F64_gt(s, float64(-2.147483649e+09)) == 0 {
		goto Q
	}
	if base.F64_lt(s, float64(2.147483648e+09)) == 0 {
		goto Q
	}
	aR = base.I32_trunc_sat_f64_s(s)
bY:
	eK = aR + 12
	if uint32(eK) < 8193 {
		goto bZ
	}
	io = m.G0
	B = io - 32
	m.G0 = B
	af = eK
R:
	ip = *(*int32)(unsafe.Add(a, _consts[19]))
	if ip != 0 {
		goto b0
	}
	Fn10023(m)
	a = m.M
	goto R
bP:
	gE = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = gE
	gF = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = gF
	Fn9067(m, b+1200, b+48)
	a = m.M
	ik = m.ExcPending
	if ik != 0 {
		goto a
	}
	gG = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = gG
	gH = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = gH
	jE = *(*float64)(unsafe.Add(a, uint32(b)+1200))
	Fn9067(m, b+1184, b+32)
	a = m.M
	il = m.ExcPending
	if il != 0 {
		goto a
	}
	jF = *(*float64)(unsafe.Add(a, uint32(b)+1184))
	fe = jF
	ff = jE
	goto bQ
bR:
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = 4648066659167240192
	goto bS
S:
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = 1
	aX = aW + b2
	i1 = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	l = base.F64_convert_i32_s(aY)
	fh = base.F64_mul(l, float64(4))
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = fh
	b3 = *(*int32)(unsafe.Add(a, uint32(aX)+8))
	fi = base.F64_abs(l)
	if base.F64_lt(fh, base.F64_convert_i32_s(i1)) == 0 {
		cb = b2
		goto T
	}
	if base.F64_lt(fi, float64(9.223372036854776e+18)) != 0 {
		eT = aY
		goto b1
	}
	if 9218868437227405311 < base.I64_reinterpret_f64(l)&9223372036854775807 {
		eS = 0
		goto b2
	}
	fj = float64(4.294967296e+09)
	cf = base.F64_copysign(base.F64_sub(l, base.F64_mul(base.F64_trunc(base.F64_mul(l, float64(2.3283064365386963e-10))), fj)), l)
	if base.F64_lt(cf, float64(0)) != 0 {
		goto b3
	}
	fk = cf
b4:
	eS = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(fk))
b2:
	eT = eS
b1:
	Q = base.F64_add(base.F64_convert_i32_s(eT<<(uint(b3)%32)), float64(6))
	if base.F64_gt(Q, float64(-2.147483649e+09)) == 0 {
		goto U
	}
	if base.F64_lt(Q, float64(2.147483648e+09)) == 0 {
		goto U
	}
	aZ = base.I32_trunc_sat_f64_s(Q)
b5:
	if uint32(aZ) < 8193 {
		goto b6
	}
	i2 = m.G0
	G = i2 - 32
	m.G0 = G
	ai = aZ
V:
	i3 = *(*int32)(unsafe.Add(a, _consts[19]))
	if i3 != 0 {
		goto b7
	}
	Fn10023(m)
	a = m.M
	goto V
bT:
	iW = 0
	eO = *(*int32)(unsafe.Add(a, _consts[5]))
	iX = int32(*(*uint8)(unsafe.Add(a, _consts[81])))
	eP = Fn10049(m, iX, iW)
	a = m.M
	eQ = 2147483647
	if uint32(eP) < uint32(eQ) {
		goto b8
	}
	b1 = eQ
b9:
	eR = eO + b1
	aV = 0
	*(*int32)(unsafe.Add(a, uint32(eR)+8)) = aV
	*(*int64)(unsafe.Add(a, uint32(eR))) = 2147483648000
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = cq
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = fb
	gY = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = gY
	gZ = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = gZ
	g0 = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = g0
	g1 = *(*int64)(unsafe.Add(a, uint32(q)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = g1
	iY = Fn10106(m, aV, aV)
	a = m.M
	cS = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = cS
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = base.F64_convert_i32_u(iY)
	g2 = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = g2
	g3 = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = g3
	g4 = *(*int64)(unsafe.Add(a, uint32(q)+8))
	g5 = *(*int64)(unsafe.Add(a, uint32(q)))
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = g6
	g7 = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = g7
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = g5
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = g4
	g8 = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = g8
	g9 = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = g9
	ha = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ha
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cS
	iZ = Fn9154(m, b1, b+144, b+128, b+112, aV, b+96, b+80)
	a = m.M
	i0 = m.ExcPending
	if i0 != 0 {
		goto a
	}
	b2 = iZ
	aW = eO
	goto S
bU:
	if !(85 <= uint32(A)) {
		aQ = 2
		goto N
	}
	if uint32(A) < 87 {
		goto ca
	}
	eC = 8
cb:
	aQ = eC
	goto N
ca:
	eC = 4
	goto cb
O:
	if base.F64_lt(P, float64(0)) != 0 {
		goto cc
	}
	eD = 2147483647
cd:
	if base.F64_ne(P, P) != 0 {
		goto ce
	}
	eE = eD
cf:
	bQ = eE
	goto bW
bV:
	if bP*aQ+aO <= aP {
		eF = bP
		goto bX
	}
	k = a7
	goto g
cc:
	eD = -2147483648
	goto cd
ce:
	eE = 0
	goto cf
P:
	if base.F64_lt(k, float64(0)) != 0 {
		goto cg
	}
	eG = 2147483647
ch:
	if base.F64_ne(k, k) != 0 {
		goto ci
	}
	eH = eG
cj:
	bR = eH
	goto M
cg:
	eG = -2147483648
	goto ch
ci:
	eH = 0
	goto cj
Q:
	if base.F64_lt(s, float64(0)) != 0 {
		goto ck
	}
	eI = 2147483647
cl:
	if base.F64_ne(s, s) != 0 {
		goto cm
	}
	eJ = eI
cn:
	aR = eJ
	goto bY
ck:
	eI = -2147483648
	goto cl
cm:
	eJ = 0
	goto cn
h:
	eM = 2147483647
	if uint32(ah) < uint32(eM) {
		goto co
	}
	bZ = eM
cp:
	b0 = ae + bZ
	eN = 0
	*(*int32)(unsafe.Add(a, uint32(b0)+8)) = eN
	*(*int32)(unsafe.Add(a, uint32(b0)+4)) = aR
	*(*int32)(unsafe.Add(a, uint32(b0))) = eN
	gW = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = gW
	gX = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = gX
	iU = Fn9215(m, bZ, b+64)
	a = m.M
	iV = m.ExcPending
	if iV != 0 {
		goto a
	}
	b2 = iU
	aW = ae
	goto S
bZ:
	eL = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aR+19)>>3))+uint32(_consts[80]))))
	aT = int32(*(*uint16)(unsafe.Add(a, uint32(eL<<1)+uint32(_consts[67]))))
	bV = eL * 12
	D = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[68])))
	iC = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[69])))
	if uint32(iC) <= uint32(D) {
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[68]))) = D + aT
	iD = 0
	iE = *(*int32)(unsafe.Add(a, _consts[70]))
	iF = 254
	*(*uint8)(unsafe.Add(a, uint32(iE+int32(uint32(D)>>4)))) = uint8(iF)
	if aT == iD {
		ah = D
		goto h
	}
	base.MemoryFill(m, ae+D, int32(0), aT)
	ah = D
	goto h
cr:
	ah = bU
	goto h
cs:
	iy = 0
	iz = *(*int32)(unsafe.Add(a, _consts[82]))
	*(*int32)(unsafe.Add(a, uint32(B+16))) = iz
	*(*int32)(unsafe.Add(a, uint32(B))) = af
	gR = *(*int64)(unsafe.Add(a, _consts[83]))
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = int64(uint64(gR) >> 20)
	iA = *(*int32)(unsafe.Add(a, _consts[22]))
	iB = Fn9991(m, iA, 33555012, B)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	m.G0 = B + 32
	goto cr
ct:
	*(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[68]))) = C + aS
	iu = *(*int32)(unsafe.Add(a, _consts[70]))
	iv = -2
	*(*uint8)(unsafe.Add(a, uint32(iu+int32(uint32(C)>>4)))) = uint8(iv)
	if aS == 0 {
		bU = C
		goto p
	}
	iw = 0
	ix = *(*int32)(unsafe.Add(a, _consts[5]))
	base.MemoryFill(m, ix+C, iw, aS)
	bU = C
	goto p
b0:
	iq = 0
	gO = *(*int64)(unsafe.Add(a, _consts[84]))
	gP = *(*int64)(unsafe.Add(a, _consts[85]))
	cQ = gO + gP
	gQ = Fn10050(m)
	a = m.M
	if cQ < gQ {
		goto cu
	}
	*(*int64)(unsafe.Add(a, _consts[84])) = 0
	Fn10051(m, cQ)
	a = m.M
cu:
	if !(uint32(af) < 8193) {
		ir = Fn10052(m, af, 0)
		a = m.M
		bU = ir
		goto p
	}
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(af+7)>>3))+uint32(_consts[80]))))
	is = Fn10048(m, bS)
	a = m.M
	if is == 0 {
		goto cs
	}
	aS = int32(*(*uint16)(unsafe.Add(a, uint32(bS<<1)+uint32(_consts[67]))))
	bT = bS * 12
	C = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[68])))
	it = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[69])))
	if uint32(it) <= uint32(C) {
		af = aS
		goto R
	}
	goto ct
cq:
	iG = m.G0
	E = iG - 32
	m.G0 = E
	ag = aT
W:
	iH = *(*int32)(unsafe.Add(a, _consts[19]))
	if iH != 0 {
		goto cv
	}
	Fn10023(m)
	a = m.M
	goto W
cw:
	ah = bY
	goto h
cx:
	iQ = 0
	iR = *(*int32)(unsafe.Add(a, _consts[82]))
	*(*int32)(unsafe.Add(a, uint32(E+16))) = iR
	*(*int32)(unsafe.Add(a, uint32(E))) = ag
	gV = *(*int64)(unsafe.Add(a, _consts[83]))
	*(*int64)(unsafe.Add(a, uint32(E)+8)) = int64(uint64(gV) >> 20)
	iS = *(*int32)(unsafe.Add(a, _consts[22]))
	iT = Fn9991(m, iS, 33555012, E)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	m.G0 = E + 32
	goto cw
cy:
	*(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[68]))) = F + aU
	iM = *(*int32)(unsafe.Add(a, _consts[70]))
	iN = -2
	*(*uint8)(unsafe.Add(a, uint32(iM+int32(uint32(F)>>4)))) = uint8(iN)
	if aU == 0 {
		bY = F
		goto q
	}
	iO = 0
	iP = *(*int32)(unsafe.Add(a, _consts[5]))
	base.MemoryFill(m, iP+F, iO, aU)
	bY = F
	goto q
cv:
	iI = 0
	gS = *(*int64)(unsafe.Add(a, _consts[84]))
	gT = *(*int64)(unsafe.Add(a, _consts[85]))
	cR = gS + gT
	gU = Fn10050(m)
	a = m.M
	if cR < gU {
		goto cz
	}
	*(*int64)(unsafe.Add(a, _consts[84])) = 0
	Fn10051(m, cR)
	a = m.M
cz:
	if !(uint32(ag) < 8193) {
		iJ = Fn10052(m, ag, 0)
		a = m.M
		bY = iJ
		goto q
	}
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ag+7)>>3))+uint32(_consts[80]))))
	iK = Fn10048(m, bW)
	a = m.M
	if iK == 0 {
		goto cx
	}
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(bW<<1)+uint32(_consts[67]))))
	bX = bW * 12
	F = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[68])))
	iL = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[69])))
	if uint32(iL) <= uint32(F) {
		ag = aU
		goto W
	}
	goto cy
co:
	bZ = ah
	goto cp
b8:
	b1 = eP
	goto b9
T:
	if base.F64_lt(fi, float64(9.223372036854776e+18)) != 0 {
		e0 = aY
		goto cA
	}
	if 9218868437227405311 < base.I64_reinterpret_f64(l)&9223372036854775807 {
		eZ = 0
		goto cB
	}
	fl = float64(4.294967296e+09)
	cg = base.F64_copysign(base.F64_sub(l, base.F64_mul(base.F64_trunc(base.F64_mul(l, float64(2.3283064365386963e-10))), fl)), l)
	if base.F64_lt(cg, float64(0)) != 0 {
		goto cC
	}
	fm = cg
cD:
	eZ = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(fm))
cB:
	e0 = eZ
cA:
	e1 = aW + cb
	e2 = e0 << (uint(b3) % 32)
	if e2 == 0 {
		goto cE
	}
	base.MemoryCopy(m, e1+4, aX+12, e2)
cE:
	*(*float64)(unsafe.Add(a, uint32(p))) = base.F64_convert_i32_s(cb)
	*(*int32)(unsafe.Add(a, uint32(e1))) = aY
	if b3 == 0 {
		goto cF
	}
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = 67
	goto m
b3:
	fk = base.F64_add(cf, fj)
	goto b4
U:
	if base.F64_lt(Q, float64(0)) != 0 {
		goto cG
	}
	eU = 2147483647
cH:
	if base.F64_ne(Q, Q) != 0 {
		goto cI
	}
	eV = eU
cJ:
	aZ = eV
	goto b5
cG:
	eU = -2147483648
	goto cH
cI:
	eV = 0
	goto cJ
i:
	eX = 2147483647
	if uint32(ak) < uint32(eX) {
		goto cK
	}
	eY = eX
cL:
	cb = eY
	goto T
b6:
	eW = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aZ+7)>>3))+uint32(_consts[80]))))
	a1 = int32(*(*uint16)(unsafe.Add(a, uint32(eW<<1)+uint32(_consts[67]))))
	b7 = eW * 12
	I = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[68])))
	jg = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[69])))
	if uint32(jg) <= uint32(I) {
		goto cM
	}
	*(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[68]))) = I + a1
	jh = 0
	ji = *(*int32)(unsafe.Add(a, _consts[70]))
	jj = 254
	*(*uint8)(unsafe.Add(a, uint32(ji+int32(uint32(I)>>4)))) = uint8(jj)
	if a1 == jh {
		ak = I
		goto i
	}
	base.MemoryFill(m, aW+I, int32(0), a1)
	ak = I
	goto i
cN:
	ak = b6
	goto i
cO:
	jc = 0
	jd = *(*int32)(unsafe.Add(a, _consts[82]))
	*(*int32)(unsafe.Add(a, uint32(G+16))) = jd
	*(*int32)(unsafe.Add(a, uint32(G))) = ai
	he = *(*int64)(unsafe.Add(a, _consts[83]))
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = int64(uint64(he) >> 20)
	je = *(*int32)(unsafe.Add(a, _consts[22]))
	jf = Fn9991(m, je, 33555012, G)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	m.G0 = G + 32
	goto cN
cP:
	*(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[68]))) = H + a0
	i8 = *(*int32)(unsafe.Add(a, _consts[70]))
	i9 = -2
	*(*uint8)(unsafe.Add(a, uint32(i8+int32(uint32(H)>>4)))) = uint8(i9)
	if a0 == 0 {
		b6 = H
		goto r
	}
	ja = 0
	jb = *(*int32)(unsafe.Add(a, _consts[5]))
	base.MemoryFill(m, jb+H, ja, a0)
	b6 = H
	goto r
b7:
	i4 = 0
	hb = *(*int64)(unsafe.Add(a, _consts[84]))
	hc = *(*int64)(unsafe.Add(a, _consts[85]))
	cT = hb + hc
	hd = Fn10050(m)
	a = m.M
	if cT < hd {
		goto cQ
	}
	*(*int64)(unsafe.Add(a, _consts[84])) = 0
	Fn10051(m, cT)
	a = m.M
cQ:
	if !(uint32(ai) < 8193) {
		i5 = Fn10052(m, ai, 0)
		a = m.M
		b6 = i5
		goto r
	}
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ai+7)>>3))+uint32(_consts[80]))))
	i6 = Fn10048(m, b4)
	a = m.M
	if i6 == 0 {
		goto cO
	}
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32(b4<<1)+uint32(_consts[67]))))
	b5 = b4 * 12
	H = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[68])))
	i7 = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[69])))
	if uint32(i7) <= uint32(H) {
		ai = a0
		goto V
	}
	goto cP
cM:
	jk = m.G0
	J = jk - 32
	m.G0 = J
	aj = a1
X:
	jl = *(*int32)(unsafe.Add(a, _consts[19]))
	if jl != 0 {
		goto cR
	}
	Fn10023(m)
	a = m.M
	goto X
cS:
	ak = ca
	goto i
cT:
	ju = 0
	jv = *(*int32)(unsafe.Add(a, _consts[82]))
	*(*int32)(unsafe.Add(a, uint32(J+16))) = jv
	*(*int32)(unsafe.Add(a, uint32(J))) = aj
	hi = *(*int64)(unsafe.Add(a, _consts[83]))
	*(*int64)(unsafe.Add(a, uint32(J)+8)) = int64(uint64(hi) >> 20)
	jw = *(*int32)(unsafe.Add(a, _consts[22]))
	jx = Fn9991(m, jw, 33555012, J)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	m.G0 = J + 32
	goto cS
cU:
	*(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[68]))) = K + a2
	jq = *(*int32)(unsafe.Add(a, _consts[70]))
	jr = -2
	*(*uint8)(unsafe.Add(a, uint32(jq+int32(uint32(K)>>4)))) = uint8(jr)
	if a2 == 0 {
		ca = K
		goto s
	}
	js = 0
	jt = *(*int32)(unsafe.Add(a, _consts[5]))
	base.MemoryFill(m, jt+K, js, a2)
	ca = K
	goto s
cR:
	jm = 0
	hf = *(*int64)(unsafe.Add(a, _consts[84]))
	hg = *(*int64)(unsafe.Add(a, _consts[85]))
	cU = hf + hg
	hh = Fn10050(m)
	a = m.M
	if cU < hh {
		goto cV
	}
	*(*int64)(unsafe.Add(a, _consts[84])) = 0
	Fn10051(m, cU)
	a = m.M
cV:
	if !(uint32(aj) < 8193) {
		jn = Fn10052(m, aj, 0)
		a = m.M
		ca = jn
		goto s
	}
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aj+7)>>3))+uint32(_consts[80]))))
	jo = Fn10048(m, b8)
	a = m.M
	if jo == 0 {
		goto cT
	}
	a2 = int32(*(*uint16)(unsafe.Add(a, uint32(b8<<1)+uint32(_consts[67]))))
	b9 = b8 * 12
	K = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[68])))
	jp = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[69])))
	if uint32(jp) <= uint32(K) {
		aj = a2
		goto X
	}
	goto cU
cK:
	eY = ak
	goto cL
cC:
	fm = base.F64_add(cg, fl)
	goto cD
cF:
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = 195
	goto m
}
func Fn9601(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, ao, aX, cL, cM, cN, cO, cP, cQ, aY, ap, cR, cS, cT, cU, cV int64
	var cW, cX, cY, cZ, aZ, c0, c1, a0, c2, c3, a1, a2, c4, c5, a3, c6 int64
	var c7, c8, c9, da, db, a4, a5, dc, dd, de, df, dg, dh, di, a6, a7 int64
	var dj, dk, aq, dl, dm, dn, do, dp, dq, dr, ds, ar, a8, a9, dt, du int64
	var dv, dw, dx, dy, dz, dA, dB, dC, dD, dE, dF, dG, dH, dI, dJ, dK int64
	var ba, dL, dM, dN, dO, dP, dQ, dR, dS, dT, dU, dV, dW, dX, dY, dZ int64
	var d0, d1, d2, d3, d4, d5, d6, bb, bc, d7, d8, z, j, bd, d9, ea int64
	var eb, ec, ed, be, ee, ef, bf, bg, eg, eh, bh, ei, ej, ek, el, em int64
	var en, eo, bi, bj, ep, eq, bk, er, es, et, eu, ev, L, ew, ex, ey int64
	var ez, eA, as, eB, bl, eC, eD, bm, eE, eF, eG, eH, k, bn, eI, eJ int64
	var eK, bo, eL, eM, eN, eO, bp, eP, eQ, eR, eS, eT, i, eU, eV, eW int64
	var eX, bq, eY, eZ, e0, e1, e2, e3, e4, e5, e6, e7, e8, e9, fa, fb int64
	var fc, br, fd, fe, ff, fg, bs, at, au, fh, bt, N, A, fi, fj, fk int64
	var fl, fm, fn, bu, fo, av int64
	var fp, b, aw, bv, fq, l, e, O, bw, fr, P, Q, bx, by, B, ax int32
	var bz, bA, ay, bB, bC, bD, C, fs, R, bE, ft, fu, fv, bF, S, fw int32
	var bG, bH, fx, bI, fy, n, fz, fA, fB, fC, fD, fE, fF, bJ, bK, az int32
	var bL, fG, aA, fH, fI, fJ, fK, fL, T, bM, fM, U, V, D, bN, bO int32
	var E, aB, bP, bQ, aC, bR, bS, bT, aD, fN, fO, bU, W, fP, F, bV int32
	var bW, bX, fQ, bY, fR, fS, bZ, b0, fT, fU, fV, X, aE, b1, o, Y int32
	var b2, p, fW, fX, fY, b3, fZ, f0, f1, f2, f3, f4, aF, Z, f5, f6 int32
	var b4, aG, f7, b5, b6, b7, b8, G, aH, H, b9, q, f8, f9, ga, ca int32
	var gb, cb, aI, cc, gc, gd, ge, gf, cd, ce, cf, gg, cg, ch, ci, gh int32
	var cj, aa, ck, gi, ab, ac, I, cl, cm, J, aJ, cn, co, aK, cp, cq int32
	var cr, aL, cs, ct, ad, cu, aM, aN, gj, ae, gk, cv, gl int32
	var cw, gm, af, r, f, gn, gp, gq, cx, aO, cy, cz, gr, cA, ag, aP float64
	var gs, gt, ah, s, g, gu, ai, t, gv, gw, aj, cB, cC, ak, cD, aQ float64
	var aR, gx, cE, gy, gz, u, v, aS, cF, cG, K, cH, aT, aU, gA, cI float64
	var d, w, al, gB, cJ, gC, gD, gE, cK, gF, am, x, h, y, an, aV float64
	var gG, aW float64
	c = 0
	fp = m.G0
	b = fp - 1568
	m.G0 = b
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
	ao = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	aw = base.I32_wrap_i64(ao)
	if aw&-129 == 67 {
		goto f
	}
	if aw < 6 {
		goto f
	}
	aX = ao & 4294967295
	cw = *(*float64)(unsafe.Add(a, uint32(l1)))
	bv = base.I32_trunc_sat_f64_u(cw)
	if base.B2i32(aX == 7)&base.B2i32(bv == 0) != 0 {
		goto f
	}
	cL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cL&4294967167 != 67 {
		goto Q
	}
	cM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = cN
R:
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = cQ
	aY = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = aY
	l = base.I32_wrap_i64(aY)
	e = *(*int32)(unsafe.Add(a, _consts[5]))
	gm = *(*float64)(unsafe.Add(a, uint32(b)+1488))
	O = e + base.I32_trunc_sat_f64_u(gm)
	bw = *(*int32)(unsafe.Add(a, uint32(O)))
	if bw != -1 {
		C = bw
		goto s
	}
	af = float64(0)
	fr = *(*int32)(unsafe.Add(a, uint32(O)+4))
	P = *(*int32)(unsafe.Add(a, uint32(O)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(e+(fr-P)+-4)))
	if Q < 0 {
		f = af
		goto c
	}
	if 83 <= l {
		goto S
	}
	B = 1
g:
	ax = *(*int32)(unsafe.Add(a, uint32(O)+12))
	if -1 < ax {
		goto T
	}
	if Q < P {
		f = af
		goto c
	}
	r = base.F64_floor(base.F64_div(base.F64_convert_i32_s(Q-P), base.F64_convert_i32_u(B)))
	if base.F64_gt(r, float64(-2.147483649e+09)) == 0 {
		goto t
	}
	if base.F64_lt(r, float64(2.147483648e+09)) == 0 {
		goto t
	}
	ay = base.I32_trunc_sat_f64_s(r)
U:
	if ay < 0 {
		f = af
		goto c
	}
	bB = ay
V:
	f = base.F64_convert_i32_u(bB)
c:
	if base.F64_gt(f, float64(-2.147483649e+09)) == 0 {
		goto u
	}
	if base.F64_lt(f, float64(2.147483648e+09)) == 0 {
		goto u
	}
	C = base.I32_trunc_sat_f64_s(f)
s:
	ap = int64(*(*uint32)(unsafe.Add(a, uint32(l3)+8)))
	if ap == 6 {
		goto W
	}
	cR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if cR&4294967167 != 67 {
		goto X
	}
	cS = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = cT
Y:
	cW = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(l3))) = cX
W:
	R = 0
	if aw != 9 {
		n = R
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = ao
	*(*float64)(unsafe.Add(a, uint32(b)+1504)) = cw
	if aX != 9 {
		n = R
		goto b
	}
	cY = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = cZ
	Fn8778(m, b+1552, b+1104)
	a = m.M
	gn = *(*float64)(unsafe.Add(a, uint32(b)+1552))
	bE = base.I32_trunc_sat_f64_u(gn)
	if bE == 0 {
		goto Z
	}
	ft = int32(*(*uint16)(unsafe.Add(a, uint32(e+bE))))
	if ft != 0 {
		n = R
		goto b
	}
Z:
	aZ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = aZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = c1
	a0 = 4676441755745255424
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = aZ
	Fn8791(m, b+1536, b+1088, b+1072)
	a = m.M
	fu = m.ExcPending
	if fu != 0 {
		goto a
	}
	fv = *(*int32)(unsafe.Add(a, uint32(b)+1544))
	gp = *(*float64)(unsafe.Add(a, uint32(b)+1536))
	bF = base.I32_trunc_sat_f64_u(gp)
	S = base.B2i32(fv == 6) & base.B2i32(bF == 94680)
	if ap == 6 {
		goto h
	}
	if S == 0 {
		goto h
	}
	c2 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = c3
	Fn9226(m, b+1280, b+1056, 36)
	a = m.M
	fw = m.ExcPending
	if fw != 0 {
		goto a
	}
	a1 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = a1
	a2 = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = a2
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = c5
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = a1
	gq = *(*float64)(unsafe.Add(a, uint32(b)+1280))
	a3 = int64(*(*uint32)(unsafe.Add(a, uint32(b)+1288)))
	bG = Fn10151(m, b+1040, b+1024)
	a = m.M
	if bG != 2 {
		bI = bG
		goto aa
	}
	if a3 == 2 {
		goto v
	}
	if a3&4294967167 != 67 {
		goto v
	}
	bH = base.I32_trunc_sat_f64_u(gq)
	if bH == 0 {
		goto ab
	}
	fx = *(*int32)(unsafe.Add(a, uint32(e+bH)))
	bI = base.B2i32(fx == 0)
aa:
	if bI == 0 {
		goto h
	}
ab:
	c6 = *(*int64)(unsafe.Add(a, uint32(l1)))
	c7 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c8
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c7
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c6
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = da
	db = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = db
	Fn9578(m, l0, b+32, b+16, b)
	a = m.M
	fy = m.ExcPending
	if fy != 0 {
		goto a
	}
w:
	m.G0 = b + 1568
	return
ac:
	Fn10017(m, 42, 73008)
	a = m.M
	gl = m.ExcPending
	if gl != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bL = base.F64_eq(aP, float64(0))
	if bL != 0 {
		goto ad
	}
	a8 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = a8
	a9 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = a9
	dt = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = du
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = a8
	Fn9575(m, b+1552, b+896, b+880)
	a = m.M
	fG = m.ExcPending
	if fG != 0 {
		goto a
	}
ad:
	aA = Fn10106(m, 0, 4)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+1440)) = base.F64_convert_i32_u(aA)
x:
	if az == 0 {
		goto ae
	}
	dv = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = dy
	Fn9568(m, b+1552, b+832, b+816, 0)
	a = m.M
	fH = m.ExcPending
	if fH != 0 {
		goto a
	}
	dz = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = dA
af:
	fJ = *(*int32)(unsafe.Add(a, uint32(b)+1464))
	if fJ != 7 {
		goto ag
	}
	gs = *(*float64)(unsafe.Add(a, uint32(b)+1456))
	if base.I32_trunc_sat_f64_u(gs) == 0 {
		goto y
	}
ag:
	dH = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = dI
	Fn10120(m, b+1552, aA, b+800)
	a = m.M
	if bL != 0 {
		goto y
	}
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = dK
	Fn9564(m, b+1552, b+784, 0)
	a = m.M
	fK = m.ExcPending
	if fK != 0 {
		goto a
	}
	ba = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = ba
	dL = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = dL
	if ba&4294967167 != 67 {
		goto ah
	}
	dM = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = dN
ai:
	gt = *(*float64)(unsafe.Add(a, uint32(b)+1552))
	T = e + base.I32_trunc_sat_f64_u(gt)
	bM = *(*int32)(unsafe.Add(a, uint32(T)))
	if bM != -1 {
		aD = bM
		goto z
	}
	ah = float64(0)
	fM = *(*int32)(unsafe.Add(a, uint32(T)+4))
	U = *(*int32)(unsafe.Add(a, uint32(T)+8))
	V = *(*int32)(unsafe.Add(a, uint32(e+(fM-U)+-4)))
	if V < 0 {
		g = ah
		goto d
	}
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	D = base.I32_wrap_i64(dQ)
	if 83 <= D {
		goto aj
	}
	E = 1
j:
	aB = *(*int32)(unsafe.Add(a, uint32(T)+12))
	if -1 < aB {
		goto ak
	}
	if V < U {
		g = ah
		goto d
	}
	s = base.F64_floor(base.F64_div(base.F64_convert_i32_s(V-U), base.F64_convert_i32_u(E)))
	if base.F64_gt(s, float64(-2.147483649e+09)) == 0 {
		goto A
	}
	if base.F64_lt(s, float64(2.147483648e+09)) == 0 {
		goto A
	}
	aC = base.I32_trunc_sat_f64_s(s)
al:
	if aC < 0 {
		g = ah
		goto d
	}
	bR = aC
am:
	g = base.F64_convert_i32_u(bR)
d:
	if base.F64_gt(g, float64(-2.147483649e+09)) == 0 {
		goto B
	}
	if base.F64_lt(g, float64(2.147483648e+09)) == 0 {
		goto B
	}
	aD = base.I32_trunc_sat_f64_s(g)
z:
	if aD != 0 {
		goto x
	}
	dR = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = dW
	Fn9574(m, b+1408, b+752)
	a = m.M
	fN = m.ExcPending
	if fN != 0 {
		goto a
	}
	dX = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = dY
	Fn9570(m, b+1392, b+736)
	a = m.M
	fO = m.ExcPending
	if fO != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = ar
	*(*float64)(unsafe.Add(a, uint32(b)+1552)) = ag
	if base.F64_ne(ag, float64(0)) != 0 {
		goto an
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = 1
	gu = *(*float64)(unsafe.Add(a, uint32(b)+1392))
	*(*float64)(unsafe.Add(a, uint32(b)+1536)) = base.F64_add(gu, float64(1))
ao:
	bb = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = bc
	d7 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = d8
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bc
	Fn9575(m, b+1552, b+672, b+656)
	a = m.M
	fV = m.ExcPending
	if fV != 0 {
		goto a
	}
	goto x
C:
	bK = int32(*(*uint16)(unsafe.Add(a, uint32(e+bv)+4)))
	if bK&144 != 0 {
		goto ap
	}
	cA = float64(0)
aq:
	ar = 2
	ag = cA
	aP = base.F64_convert_i32_u(bK & 1)
	az = bJ
	goto i
f:
	Fn10017(m, 42, 51176)
	a = m.M
	fF = m.ExcPending
	if fF != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	cO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = cP
	Fn9072(m, b+1552, b+1136)
	a = m.M
	fq = m.ExcPending
	if fq == 0 {
		goto R
	}
a:
	return
S:
	if !(85 <= uint32(l)) {
		B = 2
		goto g
	}
	if !(87 <= uint32(l)) {
		B = 4
		goto g
	}
	if l == 90 {
		goto ar
	}
	bx = 8
as:
	if l == 89 {
		goto at
	}
	by = bx
au:
	B = by
	goto g
ar:
	bx = 4
	goto as
at:
	by = 2
	goto au
t:
	if base.F64_lt(r, float64(0)) != 0 {
		goto av
	}
	bz = 2147483647
aw:
	if base.F64_ne(r, r) != 0 {
		goto ax
	}
	bA = bz
ay:
	ay = bA
	goto U
T:
	if ax*B+P <= Q {
		bB = ax
		goto V
	}
	f = af
	goto c
av:
	bz = -2147483648
	goto aw
ax:
	bA = 0
	goto ay
u:
	if base.F64_lt(f, float64(0)) != 0 {
		goto az
	}
	bC = 2147483647
aA:
	if base.F64_ne(f, f) != 0 {
		goto aB
	}
	bD = bC
aC:
	C = bD
	goto s
az:
	bC = -2147483648
	goto aA
aB:
	bD = 0
	goto aC
X:
	cU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = cV
	Fn9072(m, b+1552, b+1120)
	a = m.M
	fs = m.ExcPending
	if fs != 0 {
		goto a
	}
	goto Y
b:
	a4 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = a4
	a5 = 4676596786884771840
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = a5
	dc = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = dd
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = a4
	Fn8791(m, b+1456, b+1008, b+992)
	a = m.M
	fz = m.ExcPending
	if fz != 0 {
		goto a
	}
	de = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	if de&4294967167 != 67 {
		goto aD
	}
	df = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = dg
aE:
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = a6
	Fn9226(m, b+1552, b+960, 103)
	a = m.M
	fB = m.ExcPending
	if fB != 0 {
		goto a
	}
	cx = float64(0)
	aO = *(*float64)(unsafe.Add(a, uint32(b)+1552))
	if base.F64_ne(aO, cx) != 0 {
		goto aF
	}
	ar = 2
	ag = cx
	aP = aO
	az = n
	goto i
v:
	if bF == 94680 {
		bJ = S
		goto C
	}
	n = S
	goto b
h:
	if S == 0 {
		n = R
		goto b
	}
	bJ = 1
	goto C
aD:
	dh = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = di
	Fn9072(m, b+1552, b+976)
	a = m.M
	fA = m.ExcPending
	if fA != 0 {
		goto a
	}
	goto aE
aF:
	dj = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = dk
	Fn9226(m, b+1552, b+944, 117)
	a = m.M
	fC = m.ExcPending
	if fC != 0 {
		goto a
	}
	aq = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = aq
	dl = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = dl
	if 1 < uint64(aq+-1) {
		goto aG
	}
	cy = *(*float64)(unsafe.Add(a, uint32(b)+1456))
	cz = float64(0)
	if base.F64_gt(cy, cz)|base.F64_lt(cy, cz) != 1 {
		goto k
	}
D:
	ds = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	gr = *(*float64)(unsafe.Add(a, uint32(b)+1456))
	ar = ds
	ag = gr
	aP = aO
	az = n
	goto i
k:
	do = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = dp
	Fn9226(m, b+1552, b+912, 118)
	a = m.M
	fE = m.ExcPending
	if fE != 0 {
		goto a
	}
	dq = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = dr
	goto D
aG:
	if aq == 0 {
		goto k
	}
	dm = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = dn
	fD = Fn10003(m, b+928)
	a = m.M
	if fD != 0 {
		goto D
	}
	goto k
ap:
	cA = float64(1)
	goto aq
aH:
	X = e + aA
	aE = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1 <= aE {
		goto aI
	}
	A = 195
	aN = 0
	aV = float64(0)
aJ:
	if aE != 0 {
		goto aK
	}
	fi = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(l0))) = fj
	goto w
ae:
	dB = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = dE
	Fn9580(m, b+1552, b+864, b+848)
	a = m.M
	fI = m.ExcPending
	if fI != 0 {
		goto a
	}
	dF = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = dG
	goto af
y:
	goto aH
ah:
	dO = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = dP
	Fn9072(m, b+1552, b+768)
	a = m.M
	fL = m.ExcPending
	if fL != 0 {
		goto a
	}
	goto ai
aj:
	if !(85 <= uint32(D)) {
		E = 2
		goto j
	}
	if !(87 <= uint32(D)) {
		E = 4
		goto j
	}
	if D == 90 {
		goto aL
	}
	bN = 8
aM:
	if D == 89 {
		goto aN
	}
	bO = bN
aO:
	E = bO
	goto j
aL:
	bN = 4
	goto aM
aN:
	bO = 2
	goto aO
A:
	if base.F64_lt(s, float64(0)) != 0 {
		goto aP
	}
	bP = 2147483647
aQ:
	if base.F64_ne(s, s) != 0 {
		goto aR
	}
	bQ = bP
aS:
	aC = bQ
	goto al
ak:
	if aB*E+U <= V {
		bR = aB
		goto am
	}
	g = ah
	goto d
aP:
	bP = -2147483648
	goto aQ
aR:
	bQ = 0
	goto aS
B:
	if base.F64_lt(g, float64(0)) != 0 {
		goto aT
	}
	bS = 2147483647
aU:
	if base.F64_ne(g, g) != 0 {
		goto aV
	}
	bT = bS
aW:
	aD = bT
	goto z
aT:
	bS = -2147483648
	goto aU
aV:
	bT = 0
	goto aW
an:
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = d4
	bU = b + 1536
	W = b + 720
	fP = m.G0
	F = fP - 16
	m.G0 = F
	ai = *(*float64)(unsafe.Add(a, uint32(b+704)))
	t = base.F64_add(ai, float64(1))
	gv = *(*float64)(unsafe.Add(a, uint32(b+688)))
	if base.F64_eq(gv, float64(0)) != 0 {
		ak = t
		goto l
	}
	bV = *(*int32)(unsafe.Add(a, _consts[5]))
	gw = *(*float64)(unsafe.Add(a, uint32(W)))
	bW = base.I32_trunc_sat_f64_u(gw)
	bX = *(*int32)(unsafe.Add(a, uint32(bV+bW)))
	if bX != -1 {
		bY = bX
		goto aX
	}
	d5 = *(*int64)(unsafe.Add(a, uint32(W)+8))
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(W)))
	*(*int64)(unsafe.Add(a, uint32(F))) = d6
	fQ = Fn9182(m, F)
	a = m.M
	bY = fQ
aX:
	if base.F64_ge(t, base.F64_convert_i32_s(bY)) != 0 {
		ak = t
		goto l
	}
	fR = *(*int32)(unsafe.Add(a, uint32(W)+8))
	if fR != 67 {
		ak = t
		goto l
	}
	aj = base.F64_add(base.F64_add(ai, ai), base.F64_convert_i32_u(bW))
	if base.F64_gt(aj, float64(-2.147483649e+09)) == 0 {
		goto E
	}
	if base.F64_lt(aj, float64(2.147483648e+09)) == 0 {
		goto E
	}
	bZ = base.I32_trunc_sat_f64_s(aj)
aY:
	b0 = bV + bZ
	fT = int32(*(*uint16)(unsafe.Add(a, uint32(b0)+6)))
	if uint32((fT+8192)&65535) < 64512 {
		goto aZ
	}
	cB = base.F64_add(ai, float64(2))
a0:
	fU = int32(*(*uint16)(unsafe.Add(a, uint32(b0)+4)))
	if fU&64512 != 55296 {
		goto a1
	}
	cC = cB
a2:
	ak = cC
l:
	*(*int64)(unsafe.Add(a, uint32(bU)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(bU))) = ak
	m.G0 = F + 16
	goto ao
E:
	fS = Fn10005(m, aj)
	a = m.M
	bZ = fS
	goto aY
aZ:
	cB = t
	goto a0
a1:
	cC = t
	goto a2
aI:
	cD = base.F64_convert_i32_s(C)
	b1 = 0
	o = b1
	z = 195
	Y = b1
	aQ = float64(0)
a3:
	aR = base.F64_convert_i32_s(o)
	if -1 < o {
		p = o
		goto a4
	}
	if base.F64_gt(aR, float64(0)) != 0 {
		goto a5
	}
	b2 = 0
a6:
	p = b2
a4:
	if 2147483646 < uint32(p) {
		goto F
	}
	if base.F64_ne(aR, base.F64_convert_i32_u(p)) != 0 {
		goto F
	}
	fW = *(*int32)(unsafe.Add(a, uint32(X)))
	if uint32(fW) <= uint32(p) {
		goto m
	}
	fX = *(*int32)(unsafe.Add(a, uint32(X)+8))
	if uint32(fX) <= uint32(p) {
		goto m
	}
	fY = *(*int32)(unsafe.Add(a, uint32(X)+4))
	j = *(*int64)(unsafe.Add(a, uint32(e+fY+p<<3)))
	if j == 0 {
		goto m
	}
	if 18444492273895866367 < uint64(j) {
		goto a7
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = j
n:
	ee = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = ef
a8:
	bf = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bf
	Fn9188(m, b+1552, b+608)
	a = m.M
	f0 = m.ExcPending
	if f0 != 0 {
		goto a
	}
	eg = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = eh
	gx = *(*float64)(unsafe.Add(a, uint32(b)+1552))
	Fn9564(m, b+1552, b+592, 0)
	a = m.M
	f1 = m.ExcPending
	if f1 != 0 {
		goto a
	}
	bh = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = bh
	ei = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = ei
	cE = base.F64_add(gx, float64(-1))
	if bh&4294967167 != 67 {
		goto a9
	}
	ej = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = ek
ba:
	en = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = eo
	bi = 4676457148908044288
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = bi
	bj = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = bj
	ep = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = eq
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bj
	Fn9290(m, b+1552, b+560, b+544)
	a = m.M
	f3 = m.ExcPending
	if f3 != 0 {
		goto a
	}
	bk = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = bk
	er = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = er
	if base.I32_wrap_i64(bk) != 1 {
		goto bb
	}
	gy = *(*float64)(unsafe.Add(a, uint32(b)+1456))
	u = gy
bc:
	if base.F64_lt(cE, float64(0)) != 0 {
		goto bd
	}
	v = cE
be:
	aS = float64(0)
	if base.F64_gt(u, aS)|base.F64_lt(u, aS) != 1 {
		K = aS
		goto o
	}
	if base.F64_ne(base.F64_abs(u), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto bf
	}
	K = u
o:
	aF = Fn10106(m, 0, 4)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+1328)) = base.F64_convert_i32_u(aF)
	cH = float64(0)
	if base.F64_lt(K, cH) != 0 {
		goto bg
	}
	aT = K
bh:
	if base.F64_ge(v, float64(1)) == 0 {
		goto bi
	}
	Z = 1
bj:
	eu = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ev
	Fn9564(m, b+1552, b+512, Z)
	a = m.M
	f5 = m.ExcPending
	if f5 != 0 {
		goto a
	}
	aU = *(*float64)(unsafe.Add(a, uint32(b)+1552))
	L = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	if base.I32_wrap_i64(L) != 0 {
		goto bk
	}
	if base.I32_trunc_sat_f64_u(aU) == 0 {
		as = L
		cI = aU
		goto bl
	}
bk:
	*(*float64)(unsafe.Add(a, uint32(b)+1552)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = L
	if L&4294967167 != 67 {
		goto bm
	}
	ew = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = ex
bn:
	gA = *(*float64)(unsafe.Add(a, uint32(b)+1536))
	eA = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	as = eA
	cI = gA
bl:
	*(*float64)(unsafe.Add(a, uint32(b)+1536)) = cI
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = as
	eB = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = eB
	Fn10120(m, b+1552, aF, b+480)
	a = m.M
	b4 = Z + 1
	if b4 < Z {
		goto bo
	}
	aG = b4
bp:
	if base.F64_ge(v, base.F64_convert_i32_s(aG)) != 0 {
		Z = aG
		goto bj
	}
bi:
	if base.F64_gt(aT, cD) != 0 {
		goto bq
	}
	d = aT
br:
	bl = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = bl
	eC = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = eD
	bm = 4676461546954555392
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bl
	Fn9290(m, b+1312, b+464, b+448)
	a = m.M
	f7 = m.ExcPending
	if f7 != 0 {
		goto a
	}
	if ap != 6 {
		goto bs
	}
	w = base.F64_add(v, float64(4))
	if base.F64_gt(w, float64(-2.147483649e+09)) == 0 {
		goto G
	}
	if base.F64_lt(w, float64(2.147483648e+09)) == 0 {
		goto G
	}
	b7 = base.I32_trunc_sat_f64_s(w)
bt:
	b8 = 0
	G = Fn10106(m, b8, b7)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+1296)) = base.F64_convert_i32_u(G)
	eE = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = eF
	Fn10120(m, b+1552, G, b+432)
	a = m.M
	if base.F64_gt(v, float64(0)) == b8 {
		goto bu
	}
	aH = e + aF
	H = 0
	al = float64(0)
bv:
	eG = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = eH
	if -1 < H {
		q = H
		goto bw
	}
	if base.F64_gt(al, float64(0)) != 0 {
		goto bx
	}
	b9 = 0
by:
	q = b9
bw:
	if 2147483646 < uint32(q) {
		goto H
	}
	if base.F64_ne(al, base.F64_convert_i32_u(q)) != 0 {
		goto H
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if uint32(f8) <= uint32(q) {
		goto p
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	if uint32(f9) <= uint32(q) {
		goto p
	}
	ga = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	k = *(*int64)(unsafe.Add(a, uint32(e+ga+q<<3)))
	if k == 0 {
		goto p
	}
	if 18444492273895866367 < uint64(k) {
		goto bz
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = k
q:
	eL = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = eM
bA:
	eN = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = eO
	gB = *(*float64)(unsafe.Add(a, uint32(b)+1456))
	Fn10120(m, b+1552, base.I32_trunc_sat_f64_u(gB), b+384)
	a = m.M
	cb = H + 1
	if cb < H {
		goto bB
	}
	aI = cb
bC:
	cJ = base.F64_convert_i32_s(aI)
	if base.F64_gt(v, cJ) != 0 {
		H = aI
		al = cJ
		goto bv
	}
bu:
	*(*float64)(unsafe.Add(a, uint32(b)+1456)) = d
	bp = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bp
	eP = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = eP
	cc = b + 1552
	Fn10120(m, cc, G, b+368)
	a = m.M
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = eR
	Fn10120(m, cc, G, b+352)
	a = m.M
	gc = *(*int32)(unsafe.Add(a, uint32(b)+1320))
	if gc != 0 {
		goto bD
	}
	gC = *(*float64)(unsafe.Add(a, uint32(b)+1312))
	if base.I32_trunc_sat_f64_u(gC) == 0 {
		goto bE
	}
bD:
	eS = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = eT
	Fn10120(m, b+1552, G, b+336)
	a = m.M
bE:
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = i
	eU = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = eV
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = i
	eW = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = eX
	Fn9894(m, b+1552, b+320, b+304, b+288, b+272)
	a = m.M
	gd = m.ExcPending
	if gd != 0 {
		goto a
	}
	bq = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = bq
	eY = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = eY
	if bq&4294967167 != 67 {
		goto bF
	}
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = e0
I:
	br = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	gE = *(*float64)(unsafe.Add(a, uint32(b)+1552))
	if base.F64_ge(d, base.F64_convert_i32_s(Y)) == 0 {
		N = z
		ad = Y
		an = aQ
		goto J
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1456)) = d
	if base.F64_gt(d, float64(-2.147483649e+09)) == 0 {
		goto K
	}
	if base.F64_lt(d, float64(2.147483648e+09)) == 0 {
		goto K
	}
	ci = base.I32_trunc_sat_f64_s(d)
bG:
	fd = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = fe
	Fn9565(m, b+1424, b+160, l, Y, ci)
	a = m.M
	gh = m.ExcPending
	if gh != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1552)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = z
	ff = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = fg
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = z
	bs = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bs
	cj = b + 1536
	Fn10122(m, cj, b+144, b+128)
	a = m.M
	at = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = au
	*(*float64)(unsafe.Add(a, uint32(b)+1552)) = gE
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = br
	fh = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = fh
	Fn10122(m, cj, b+112, b+96)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1456)) = d
	cK = *(*float64)(unsafe.Add(a, uint32(b)+1536))
	bt = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	gF = *(*float64)(unsafe.Add(a, uint32(b)+1344))
	aa = e + base.I32_trunc_sat_f64_u(gF)
	ck = *(*int32)(unsafe.Add(a, uint32(aa)))
	if ck != -1 {
		aL = ck
		goto L
	}
	am = float64(0)
	gi = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(e+(gi-ab)+-4)))
	if ac < 0 {
		h = am
		goto e
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+1352))
	if 83 <= I {
		goto bH
	}
	J = 1
r:
	aJ = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	if -1 < aJ {
		goto bI
	}
	if ac < ab {
		h = am
		goto e
	}
	x = base.F64_floor(base.F64_div(base.F64_convert_i32_s(ac-ab), base.F64_convert_i32_u(J)))
	if base.F64_gt(x, float64(-2.147483649e+09)) == 0 {
		goto M
	}
	if base.F64_lt(x, float64(2.147483648e+09)) == 0 {
		goto M
	}
	aK = base.I32_trunc_sat_f64_s(x)
bJ:
	if aK < 0 {
		h = am
		goto e
	}
	cp = aK
bK:
	h = base.F64_convert_i32_u(cp)
e:
	if base.F64_gt(h, float64(-2.147483649e+09)) == 0 {
		goto N
	}
	if base.F64_lt(h, float64(2.147483648e+09)) == 0 {
		goto N
	}
	aL = base.I32_trunc_sat_f64_s(h)
L:
	y = base.F64_add(d, base.F64_convert_i32_s(aL))
	if base.F64_gt(y, float64(-2.147483649e+09)) == 0 {
		goto O
	}
	if base.F64_lt(y, float64(2.147483648e+09)) == 0 {
		goto O
	}
	N = bt
	ad = base.I32_trunc_sat_f64_s(y)
	an = cK
J:
	cu = o + 1
	if cu < o {
		goto bL
	}
	aM = cu
bM:
	if aM < aE {
		o = aM
		z = N
		Y = ad
		aQ = an
		goto a3
	}
	A = N
	aN = ad
	aV = an
	goto aJ
a5:
	b2 = -1
	goto a6
m:
	be = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = be
	goto n
F:
	*(*float64)(unsafe.Add(a, uint32(b)+1232)) = aR
	bd = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = bd
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = ea
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bd
	eb = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = eb
	Fn9290(m, b+1552, b+640, b+624)
	a = m.M
	fZ = m.ExcPending
	if fZ != 0 {
		goto a
	}
	ec = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = ed
	goto a8
a7:
	if j&4398046511104 != 0 {
		b3 = b + 1552
		*(*int64)(unsafe.Add(a, uint32(b3)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(b3))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(j)), float64(2.251799813685248e+15))
		goto n
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = int64(uint64(j)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1552)) = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	goto n
a9:
	el = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = el
	em = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = em
	Fn9072(m, b+1552, b+576)
	a = m.M
	f2 = m.ExcPending
	if f2 != 0 {
		goto a
	}
	goto ba
bb:
	es = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = es
	et = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = et
	Fn9062(m, b+1552, b+528)
	a = m.M
	f4 = m.ExcPending
	if f4 != 0 {
		goto a
	}
	gz = *(*float64)(unsafe.Add(a, uint32(b)+1552))
	u = gz
	goto bc
bd:
	v = float64(0)
	goto be
bf:
	cF = float64(0)
	cG = base.F64_trunc(u)
	if base.F64_eq(cG, cF) != 0 {
		K = cF
		goto o
	}
	K = cG
	goto o
bg:
	aT = cH
	goto bh
bm:
	ey = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = ez
	Fn9072(m, b+1536, b+496)
	a = m.M
	f6 = m.ExcPending
	if f6 != 0 {
		goto a
	}
	goto bn
bo:
	aG = 2147483647
	goto bp
bq:
	d = cD
	goto br
bs:
	gf = *(*int32)(unsafe.Add(a, uint32(b)+1320))
	if gf != 7 {
		goto bN
	}
	gD = *(*float64)(unsafe.Add(a, uint32(b)+1312))
	if base.I32_trunc_sat_f64_u(gD) == 0 {
		goto ac
	}
bN:
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1456)) = d
	if base.F64_gt(d, float64(-2.147483649e+09)) == 0 {
		goto P
	}
	if base.F64_lt(d, float64(2.147483648e+09)) == 0 {
		goto P
	}
	cf = base.I32_trunc_sat_f64_s(d)
bO:
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = fc
	Fn9262(m, b+1552, b+240, b+224, cf, b+208, b+192, b+176)
	a = m.M
	gg = m.ExcPending
	if gg != 0 {
		goto a
	}
	goto I
G:
	if base.F64_lt(w, float64(0)) != 0 {
		goto bP
	}
	b5 = 2147483647
bQ:
	if base.F64_ne(w, w) != 0 {
		goto bR
	}
	b6 = b5
bS:
	b7 = b6
	goto bt
bP:
	b5 = -2147483648
	goto bQ
bR:
	b6 = 0
	goto bS
bx:
	b9 = -1
	goto by
p:
	bo = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = bo
	goto q
H:
	*(*float64)(unsafe.Add(a, uint32(b)+1184)) = al
	bn = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = bn
	eI = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = eJ
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bn
	eK = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = eK
	Fn9290(m, b+1424, b+416, b+400)
	a = m.M
	gb = m.ExcPending
	if gb != 0 {
		goto a
	}
	goto bA
bz:
	if k&4398046511104 != 0 {
		ca = b + 1552
		*(*int64)(unsafe.Add(a, uint32(ca)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ca))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = int64(uint64(k)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1552)) = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	goto q
bB:
	aI = 2147483647
	goto bC
bF:
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = e2
	Fn9072(m, b+1552, b+256)
	a = m.M
	ge = m.ExcPending
	if ge != 0 {
		goto a
	}
	goto I
P:
	if base.F64_lt(d, float64(0)) != 0 {
		goto bT
	}
	cd = 2147483647
bU:
	if base.F64_ne(d, d) != 0 {
		goto bV
	}
	ce = cd
bW:
	cf = ce
	goto bO
bT:
	cd = -2147483648
	goto bU
bV:
	ce = 0
	goto bW
K:
	if base.F64_lt(d, float64(0)) != 0 {
		goto bX
	}
	cg = 2147483647
bY:
	if base.F64_ne(d, d) != 0 {
		goto bZ
	}
	ch = cg
b0:
	ci = ch
	goto bG
bX:
	cg = -2147483648
	goto bY
bZ:
	ch = 0
	goto b0
bH:
	if !(85 <= uint32(I)) {
		J = 2
		goto r
	}
	if !(87 <= uint32(I)) {
		J = 4
		goto r
	}
	if I == 90 {
		goto b1
	}
	cl = 8
b2:
	if I == 89 {
		goto b3
	}
	cm = cl
b4:
	J = cm
	goto r
b1:
	cl = 4
	goto b2
b3:
	cm = 2
	goto b4
M:
	if base.F64_lt(x, float64(0)) != 0 {
		goto b5
	}
	cn = 2147483647
b6:
	if base.F64_ne(x, x) != 0 {
		goto b7
	}
	co = cn
b8:
	aK = co
	goto bJ
bI:
	if aJ*J+ab <= ac {
		cp = aJ
		goto bK
	}
	h = am
	goto e
b5:
	cn = -2147483648
	goto b6
b7:
	co = 0
	goto b8
N:
	if base.F64_lt(h, float64(0)) != 0 {
		goto b9
	}
	cq = 2147483647
ca:
	if base.F64_ne(h, h) != 0 {
		goto cb
	}
	cr = cq
cc:
	aL = cr
	goto L
b9:
	cq = -2147483648
	goto ca
cb:
	cr = 0
	goto cc
O:
	if base.F64_lt(y, float64(0)) != 0 {
		goto cd
	}
	cs = 2147483647
ce:
	if base.F64_ne(y, y) != 0 {
		goto cf
	}
	ct = cs
cg:
	N = bt
	ad = ct
	an = cK
	goto J
cd:
	cs = -2147483648
	goto ce
cf:
	ct = 0
	goto cg
bL:
	aM = 2147483647
	goto bM
aK:
	if C <= aN {
		av = A
		aW = aV
		goto ch
	}
	fk = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = fl
	Fn9565(m, b+1456, b+80, l, aN, C)
	a = m.M
	gj = m.ExcPending
	if gj != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1552)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = A
	fm = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = fn
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = A
	bu = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bu
	Fn10122(m, b+1536, b+64, b+48)
	a = m.M
	gG = *(*float64)(unsafe.Add(a, uint32(b)+1536))
	fo = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	av = fo
	aW = gG
ch:
	if av&-129 != 67 {
		goto ci
	}
	ae = -32
cj:
	gk = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[53])))
	if gk != base.I32_trunc_sat_f64_u(aW) {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[54]))) = 0
ck:
	cv = ae + 4
	if cv != 0 {
		ae = cv
		goto cj
	}
ci:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = av
	*(*float64)(unsafe.Add(a, uint32(l0))) = aW
	goto w
}
func Fn9728(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, b, o, p, q, r, s, t, e, f, c, u, g, v, w, x int32
	var h, i, y, z, d, A, B, C, D, E, j, F, G, H, k, l int64
	var I, J, K, L int64
	var N, O float64
	_, _ = r, s
	n = m.G0
	b = n - 2304
	m.G0 = b
	if 33030144 <= uint32(b+256) {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(o-(b+256)) < 131073 {
		goto b
	}
	Fn8678(m, b+256)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
b:
	h = 4698051454198349824
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = h
	i = 195
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = i
	y = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = i
	Fn9677(m, b+240, b+144, b+128)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = d
	r = 0
	A = *(*int64)(unsafe.Add(a, _consts[86]))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = A
	s = 8
	B = *(*int64)(unsafe.Add(a, _consts[87]))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = B
	C = *(*int64)(unsafe.Add(a, _consts[88]))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = C
	D = *(*int64)(unsafe.Add(a, _consts[89]))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = D
	N = *(*float64)(unsafe.Add(a, uint32(b)+240))
	E = *(*int64)(unsafe.Add(a, uint32(b)+248))
	Fn9870(m, l0, b+112, b+96, b+80)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	e = 2
	Fn9120(m, b+240, e)
	a = m.M
	f = *(*int32)(unsafe.Add(a, _consts[5]))
	O = *(*float64)(unsafe.Add(a, uint32(b)+240))
	c = f + base.I32_trunc_sat_f64_u(O)
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(E)
	u = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(u)
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = 0
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = N
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(e)
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[90])))
	if g != 0 {
		goto c
	}
	v = Fn10115(m, 1234440)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = base.F64_convert_i32_u(v)
	j = 72
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j
	F = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = H
	Fn9394(m, b+176, b+64, 6332568, b+48)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
d:
	k = 195
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = k
	l = 4698052519350239232
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = l
	I = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
	K = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b))) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = L
	Fn9676(m, b+176, b+32, b+16, b)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		m.G0 = b + 2304
		return
	}
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(g)
	goto d
}
