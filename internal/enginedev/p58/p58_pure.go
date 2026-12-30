package p58

import (
	base "github.com/rin2yh/go-react-wasm2go/internal/enginedev/base"
	_ "github.com/rin2yh/go-react-wasm2go/internal/enginedev/p57"
	"math"
	"unsafe"
)

func Fn260(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aN, b, aO, aP, aQ, e, aR, aS, c, aT, aU, aV, aW, aX, aY, aZ int32
	var a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf int32
	var bg, bh, bi, bj, bk, bl, bm, bn, bo, w, bp, bq, L, N, O, br int32
	var bs, bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH int32
	var bI, P, bJ, Q, R, S, bK, T, U, bL, bM, bN, bO, bP, bQ, i int32
	var bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6 int32
	var b7, b8, b9, j, ca, cb, cc, cd, ce, cf, cg, ch, ci, cj, ck, cl int32
	var cm, cn, co, cp, cq, k, cr, cs, ct, cu, cv, cw, cx, cy, cz, cA int32
	var cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK, l, cL, cM, cN, cO, cP int32
	var cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0, V, n, c1, c2, c3 int32
	var c4, c5, c6, c7, c8, c9, da, db, dc, dd, de, df, dg, dh, di, W int32
	var X, Y, dj, g, dk, dl, dm, dn, do, dp, dq, dr, ds, dt, du, dv int32
	var dw, dx, dy, dz, dA, dB, dC, dD, dE, dF, dG, dH, dI, dJ, dK, dL int32
	var dM, dN, dO, dP, dQ, dR, dS, dT, dU, dV, dW, dX, o, dY, dZ, d0 int32
	var d1, d2, d3, d4, d5, d6, d7, d8, d9, ea, eb, ec, ed, x, ee int32
	var d, ef, eg, eh, ei, ej, ek, p, Z, aa, el, em, ab, en, eo, ep int64
	var ac, eq, er, es, et, eu, ad, ev, ae, ew, ex, ey, ez, eA, eB, eC int64
	var eD, eE, eF, eG, eH, y, af, eI, ag, z, eJ, eK, A, eL, eM, eN int64
	var eO, eP, eQ, eR, eS, eT, eU, eV, ah, eW, eX, eY, ai, eZ, e0, aj int64
	var B, e1, e2, C, e3, e4, e5, e6, e7, e8, e9, fa, fb, fc, fd, ak int64
	var fe, ff, fg, D, fh, fi, fj, fk, fl, fm, fn, fo, f, al, E, am int64
	var fp, fq, an, fr, fs, ft, ao, fu, fv, fw, ap, aq, fx, fy, fz, ar int64
	var as, fA, fB, fC, at, au, fD, fE, fF, av, fG, fH, fI, fJ, F, aw int64
	var G, ax int64
	var q, s, t, ay, H, az, aA, u, aB, I, aC, fK, r, aD, J, aE float64
	var fL, fM, fN, fO, fP, fQ, fR, fS, fT, aF, h, aG, v, aH, K, aI float64
	var aJ, aK, aL, aM float64
	_ = cK
	aN = m.G0
	b = aN - 3008
	m.G0 = b
	if 33030144 <= uint32(b+960) {
		goto h
	}
	aO = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aO-(b+960)) < 131073 {
		goto h
	}
	Fn1427(m, b+960)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
h:
	d = 0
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
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = d
	aQ = *(*int32)(unsafe.Add(a, _consts[1]))
	e = aQ + l1
	q = base.F64_convert_i32_u(l1)
i:
	ef = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = eg
	Fn3806(m, b+928, b+656, 147936, 1532528)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	eh = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = ek
	Fn32(m, b+944, l1, b+640, b+624)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	s = *(*float64)(unsafe.Add(a, uint32(b)+944))
	c = base.I32_trunc_sat_f64_u(s)
	p = *(*int64)(unsafe.Add(a, uint32(b)+952))
	Z = p & -129
	if Z != 67 {
		goto v
	}
	aT = *(*int32)(unsafe.Add(a, _consts[2]))
	if aT != c {
		goto w
	}
	aU = 0
	*(*int32)(unsafe.Add(a, _consts[3])) = aU
w:
	aV = *(*int32)(unsafe.Add(a, _consts[4]))
	if aV != c {
		goto x
	}
	aW = 0
	*(*int32)(unsafe.Add(a, _consts[5])) = aW
x:
	aX = *(*int32)(unsafe.Add(a, _consts[6]))
	if aX != c {
		goto y
	}
	aY = 0
	*(*int32)(unsafe.Add(a, _consts[7])) = aY
y:
	aZ = *(*int32)(unsafe.Add(a, _consts[8]))
	if aZ != c {
		goto z
	}
	a0 = 0
	*(*int32)(unsafe.Add(a, _consts[9])) = a0
z:
	a1 = *(*int32)(unsafe.Add(a, _consts[10]))
	if a1 != c {
		goto A
	}
	a2 = 0
	*(*int32)(unsafe.Add(a, _consts[11])) = a2
A:
	a3 = *(*int32)(unsafe.Add(a, _consts[12]))
	if a3 != c {
		goto B
	}
	a4 = 0
	*(*int32)(unsafe.Add(a, _consts[13])) = a4
B:
	a5 = *(*int32)(unsafe.Add(a, _consts[14]))
	if a5 != c {
		goto C
	}
	a6 = 0
	*(*int32)(unsafe.Add(a, _consts[15])) = a6
C:
	a7 = *(*int32)(unsafe.Add(a, _consts[16]))
	if a7 != c {
		goto D
	}
	a8 = 0
	*(*int32)(unsafe.Add(a, _consts[17])) = a8
D:
	a9 = *(*int32)(unsafe.Add(a, _consts[2]))
	if a9 != c {
		goto E
	}
	ba = 0
	*(*int32)(unsafe.Add(a, _consts[3])) = ba
E:
	bb = *(*int32)(unsafe.Add(a, _consts[4]))
	if bb != c {
		goto F
	}
	bc = 0
	*(*int32)(unsafe.Add(a, _consts[5])) = bc
F:
	bd = *(*int32)(unsafe.Add(a, _consts[6]))
	if bd != c {
		goto G
	}
	be = 0
	*(*int32)(unsafe.Add(a, _consts[7])) = be
G:
	bf = *(*int32)(unsafe.Add(a, _consts[8]))
	if bf != c {
		goto H
	}
	bg = 0
	*(*int32)(unsafe.Add(a, _consts[9])) = bg
H:
	bh = *(*int32)(unsafe.Add(a, _consts[10]))
	if bh != c {
		goto I
	}
	bi = 0
	*(*int32)(unsafe.Add(a, _consts[11])) = bi
I:
	bj = *(*int32)(unsafe.Add(a, _consts[12]))
	if bj != c {
		goto J
	}
	bk = 0
	*(*int32)(unsafe.Add(a, _consts[13])) = bk
J:
	bl = *(*int32)(unsafe.Add(a, _consts[14]))
	if bl != c {
		goto K
	}
	bm = 0
	*(*int32)(unsafe.Add(a, _consts[15])) = bm
K:
	bn = *(*int32)(unsafe.Add(a, _consts[16]))
	if bn != c {
		goto c
	}
	bo = 0
	*(*int32)(unsafe.Add(a, _consts[17])) = bo
c:
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = p
	w = base.I32_wrap_i64(p)
	if w == 0 {
		goto L
	}
	aa = 195
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = aa
	el = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = el
	em = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = em
	ab = 4676900252094038016
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aa
	Fn1777(m, b+896, b+64, b+48, -1554927784)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	en = *(*int64)(unsafe.Add(a, uint32(b)+904))
	if en == 1 {
		L = b + 896
		goto M
	}
	eo = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ep
	Fn1523(m, b+752, b+32)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	L = b + 752
M:
	t = *(*float64)(unsafe.Add(a, uint32(L)))
	if base.F64_lt(base.F64_abs(t), float64(9.223372036854776e+18)) == 0 {
		goto N
	}
	O = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(t))
O:
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = base.F64_convert_i32_u(O & 32767)
	ac = 1
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = ac
	eq = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = er
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ac
	es = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b))) = es
	Fn1559(m, b+912, b+16, 48512, b, 1532600, 1)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = q
	if Z != 67 {
		goto P
	}
	bs = *(*int32)(unsafe.Add(a, _consts[2]))
	if bs != c {
		goto Q
	}
	bt = 0
	*(*int32)(unsafe.Add(a, _consts[3])) = bt
Q:
	bu = *(*int32)(unsafe.Add(a, _consts[4]))
	if bu != c {
		goto R
	}
	bv = 0
	*(*int32)(unsafe.Add(a, _consts[5])) = bv
R:
	bw = *(*int32)(unsafe.Add(a, _consts[6]))
	if bw != c {
		goto S
	}
	bx = 0
	*(*int32)(unsafe.Add(a, _consts[7])) = bx
S:
	by = *(*int32)(unsafe.Add(a, _consts[8]))
	if by != c {
		goto T
	}
	bz = 0
	*(*int32)(unsafe.Add(a, _consts[9])) = bz
T:
	bA = *(*int32)(unsafe.Add(a, _consts[10]))
	if bA != c {
		goto U
	}
	bB = 0
	*(*int32)(unsafe.Add(a, _consts[11])) = bB
U:
	bC = *(*int32)(unsafe.Add(a, _consts[12]))
	if bC != c {
		goto V
	}
	bD = 0
	*(*int32)(unsafe.Add(a, _consts[13])) = bD
V:
	bE = *(*int32)(unsafe.Add(a, _consts[14]))
	if bE != c {
		goto W
	}
	bF = 0
	*(*int32)(unsafe.Add(a, _consts[15])) = bF
W:
	bG = *(*int32)(unsafe.Add(a, _consts[16]))
	if bG != c {
		goto X
	}
	bH = 0
	*(*int32)(unsafe.Add(a, _consts[17])) = bH
X:
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = s
	*(*float64)(unsafe.Add(a, uint32(e)+uint32(_consts[18]))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = p
	*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[19]))) = uint8(w)
d:
	Fn3723(m, l1)
	a = m.M
j:
	ax = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ax
	*(*int64)(unsafe.Add(a, uint32(l0))) = ax
	m.G0 = b + 3008
	return
a:
	return
Y:
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = q
	x = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[20]))))
	aM = *(*float64)(unsafe.Add(a, uint32(e)+uint32(_consts[21])))
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = aM
	*(*float64)(unsafe.Add(a, uint32(e)+uint32(_consts[22]))) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = base.I64_extend_i32_u(x)
	*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[23]))) = uint8(x)
	if uint32(x) < 3 {
		goto Z
	}
	Fn3723(m, l1)
	a = m.M
Z:
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = q
	*(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[18]))) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = 37
	ee = 7
	*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[19]))) = uint8(ee)
	goto d
e:
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = q
	if f&-129 != 67 {
		goto k
	}
	o = base.I32_trunc_sat_f64_u(h)
	dY = *(*int32)(unsafe.Add(a, _consts[2]))
	if dY != o {
		goto aa
	}
	dZ = 0
	*(*int32)(unsafe.Add(a, _consts[3])) = dZ
aa:
	d0 = *(*int32)(unsafe.Add(a, _consts[4]))
	if d0 != o {
		goto ab
	}
	d1 = 0
	*(*int32)(unsafe.Add(a, _consts[5])) = d1
ab:
	d2 = *(*int32)(unsafe.Add(a, _consts[6]))
	if d2 != o {
		goto ac
	}
	d3 = 0
	*(*int32)(unsafe.Add(a, _consts[7])) = d3
ac:
	d4 = *(*int32)(unsafe.Add(a, _consts[8]))
	if d4 != o {
		goto ad
	}
	d5 = 0
	*(*int32)(unsafe.Add(a, _consts[9])) = d5
ad:
	d6 = *(*int32)(unsafe.Add(a, _consts[10]))
	if d6 != o {
		goto ae
	}
	d7 = 0
	*(*int32)(unsafe.Add(a, _consts[11])) = d7
ae:
	d8 = *(*int32)(unsafe.Add(a, _consts[12]))
	if d8 != o {
		goto af
	}
	d9 = 0
	*(*int32)(unsafe.Add(a, _consts[13])) = d9
af:
	ea = *(*int32)(unsafe.Add(a, _consts[14]))
	if ea != o {
		goto ag
	}
	eb = 0
	*(*int32)(unsafe.Add(a, _consts[15])) = eb
ag:
	ec = *(*int32)(unsafe.Add(a, _consts[16]))
	if ec != o {
		goto k
	}
	ed = 0
	*(*int32)(unsafe.Add(a, _consts[17])) = ed
k:
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = f
	*(*float64)(unsafe.Add(a, uint32(l2))) = h
	*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[19]))) = uint8(f)
	*(*float64)(unsafe.Add(a, uint32(e)+uint32(_consts[18]))) = h
	if uint32(base.I32_wrap_i64(f)) < 3 {
		goto ah
	}
	Fn3723(m, l1)
	a = m.M
ah:
	if E != 7 {
		goto i
	}
	if base.I32_trunc_sat_f64_u(h) != 0 {
		goto i
	}
	goto Y
ai:
	Fn3694(m, 42, 85048)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	Fn3694(m, 42, 85048)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
L:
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
	et = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = eu
	Fn3806(m, b+752, b+608, 123240, 1532672)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	ad = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = ad
	ev = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = ev
	ae = 37
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = ae
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = ae
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = q
	P = int32(*(*uint8)(unsafe.Add(a, uint32(e)+3376)))
	aA = *(*float64)(unsafe.Add(a, uint32(e)+3368))
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = base.I64_extend_i32_u(P) & 255
	if ad == 1 {
		Q = b + 928
		goto al
	}
	ew = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = ex
	Fn1523(m, b+752, b+592)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	Q = b + 752
al:
	u = *(*float64)(unsafe.Add(a, uint32(Q)))
	if base.F64_lt(base.F64_abs(u), float64(9.223372036854776e+18)) == 0 {
		goto am
	}
	S = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(u))
an:
	if P&255 == 1 {
		r = aA
		goto ao
	}
	ey = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = ez
	Fn1523(m, b+736, b+576)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	fK = *(*float64)(unsafe.Add(a, uint32(b)+736))
	r = fK
ao:
	if base.F64_lt(base.F64_abs(r), float64(9.223372036854776e+18)) == 0 {
		goto ap
	}
	U = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(r))
aq:
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(e)+3424)))
	if bL != 1 {
		goto ar
	}
	fL = *(*float64)(unsafe.Add(a, uint32(e)+3416))
	if base.F64_eq(fL, base.F64_convert_i32_s(U&S)) != 0 {
		goto l
	}
ar:
	eA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = eB
	Fn242(m, b+752, l1, b+560)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	eC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = eD
	Fn3806(m, b+864, b+544, 159568, 1532816)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	eE = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = eH
	Fn3806(m, b+752, b+528, 146088, 1532888)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = y
	af = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = af
	if base.I32_wrap_i64(y) == 7 {
		goto as
	}
	eI = *(*int64)(unsafe.Add(a, uint32(b)+952))
	z = eI
at:
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = eK
	Fn3806(m, b+752, b+512, 159568, 1532960)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = A
	eL = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = eL
	if z&4294967167 == 67 {
		goto au
	}
	if z != 1 {
		goto f
	}
	if A != 1 {
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = 1
	fN = *(*float64)(unsafe.Add(a, uint32(b)+944))
	fO = *(*float64)(unsafe.Add(a, uint32(b)+864))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = base.F64_add(fN, fO)
m:
	ah = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = ah
	eW = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = eW
	if ah&-129 != 67 {
		goto n
	}
	fP = *(*float64)(unsafe.Add(a, uint32(b)+944))
	i = base.I32_trunc_sat_f64_u(fP)
	bR = *(*int32)(unsafe.Add(a, _consts[2]))
	if bR != i {
		goto av
	}
	bS = 0
	*(*int32)(unsafe.Add(a, _consts[3])) = bS
av:
	bT = *(*int32)(unsafe.Add(a, _consts[4]))
	if bT != i {
		goto aw
	}
	bU = 0
	*(*int32)(unsafe.Add(a, _consts[5])) = bU
aw:
	bV = *(*int32)(unsafe.Add(a, _consts[6]))
	if bV != i {
		goto ax
	}
	bW = 0
	*(*int32)(unsafe.Add(a, _consts[7])) = bW
ax:
	bX = *(*int32)(unsafe.Add(a, _consts[8]))
	if bX != i {
		goto ay
	}
	bY = 0
	*(*int32)(unsafe.Add(a, _consts[9])) = bY
ay:
	bZ = *(*int32)(unsafe.Add(a, _consts[10]))
	if bZ != i {
		goto az
	}
	b0 = 0
	*(*int32)(unsafe.Add(a, _consts[11])) = b0
az:
	b1 = *(*int32)(unsafe.Add(a, _consts[12]))
	if b1 != i {
		goto aA
	}
	b2 = 0
	*(*int32)(unsafe.Add(a, _consts[13])) = b2
aA:
	b3 = *(*int32)(unsafe.Add(a, _consts[14]))
	if b3 != i {
		goto aB
	}
	b4 = 0
	*(*int32)(unsafe.Add(a, _consts[15])) = b4
aB:
	b5 = *(*int32)(unsafe.Add(a, _consts[16]))
	if b5 != i {
		goto n
	}
	b6 = 0
	*(*int32)(unsafe.Add(a, _consts[17])) = b6
n:
	eX = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = eY
	Fn3806(m, b+816, b+432, 149136, 1533032)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
aC:
	ai = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = ai
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = eZ
	if base.I32_wrap_i64(ai) == 7 {
		goto aD
	}
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+952))
	B = e0
aE:
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = e2
	Fn3806(m, b+752, b+416, 159568, 1532960)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = C
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = e3
	if B&4294967167 != 67 {
		goto aF
	}
	if C&4294967167 != 67 {
		goto g
	}
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = e7
	Fn3780(m, b+832, b+368, b+352)
	a = m.M
o:
	ak = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = ak
	fe = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = fe
	if ak&-129 != 67 {
		goto p
	}
	fT = *(*float64)(unsafe.Add(a, uint32(b)+944))
	j = base.I32_trunc_sat_f64_u(fT)
	ca = *(*int32)(unsafe.Add(a, _consts[2]))
	if ca != j {
		goto aG
	}
	cb = 0
	*(*int32)(unsafe.Add(a, _consts[3])) = cb
aG:
	cc = *(*int32)(unsafe.Add(a, _consts[4]))
	if cc != j {
		goto aH
	}
	cd = 0
	*(*int32)(unsafe.Add(a, _consts[5])) = cd
aH:
	ce = *(*int32)(unsafe.Add(a, _consts[6]))
	if ce != j {
		goto aI
	}
	cf = 0
	*(*int32)(unsafe.Add(a, _consts[7])) = cf
aI:
	cg = *(*int32)(unsafe.Add(a, _consts[8]))
	if cg != j {
		goto aJ
	}
	ch = 0
	*(*int32)(unsafe.Add(a, _consts[9])) = ch
aJ:
	ci = *(*int32)(unsafe.Add(a, _consts[10]))
	if ci != j {
		goto aK
	}
	cj = 0
	*(*int32)(unsafe.Add(a, _consts[11])) = cj
aK:
	ck = *(*int32)(unsafe.Add(a, _consts[12]))
	if ck != j {
		goto aL
	}
	cl = 0
	*(*int32)(unsafe.Add(a, _consts[13])) = cl
aL:
	cm = *(*int32)(unsafe.Add(a, _consts[14]))
	if cm != j {
		goto aM
	}
	cn = 0
	*(*int32)(unsafe.Add(a, _consts[15])) = cn
aM:
	co = *(*int32)(unsafe.Add(a, _consts[16]))
	if co != j {
		goto p
	}
	cp = 0
	*(*int32)(unsafe.Add(a, _consts[17])) = cp
p:
	ff = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = fg
	Fn3806(m, b+816, b+336, 149136, 1533032)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	goto aC
v:
	if base.I32_wrap_i64(p) != 7 {
		goto c
	}
	if c == 0 {
		goto ak
	}
	goto c
N:
	if 9218868437227405311 < base.I64_reinterpret_f64(t)&9223372036854775807 {
		N = 0
		goto aN
	}
	ay = float64(4.294967296e+09)
	H = base.F64_copysign(base.F64_sub(t, base.F64_mul(base.F64_trunc(base.F64_mul(t, float64(2.3283064365386963e-10))), ay)), t)
	if base.F64_lt(H, float64(0)) != 0 {
		goto aO
	}
	az = H
aP:
	N = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(az))
aN:
	O = N
	goto O
aO:
	az = base.F64_add(H, ay)
	goto aP
P:
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = p
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = s
	*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[19]))) = uint8(p)
	*(*float64)(unsafe.Add(a, uint32(e)+uint32(_consts[18]))) = s
	if 2 < uint32(w) {
		goto d
	}
	goto j
am:
	if 9218868437227405311 < base.I64_reinterpret_f64(u)&9223372036854775807 {
		R = 0
		goto aQ
	}
	aB = float64(4.294967296e+09)
	I = base.F64_copysign(base.F64_sub(u, base.F64_mul(base.F64_trunc(base.F64_mul(u, float64(2.3283064365386963e-10))), aB)), u)
	if base.F64_lt(I, float64(0)) != 0 {
		goto aR
	}
	aC = I
aS:
	R = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aC))
aQ:
	S = R
	goto an
aR:
	aC = base.F64_add(I, aB)
	goto aS
ap:
	if 9218868437227405311 < base.I64_reinterpret_f64(r)&9223372036854775807 {
		T = 0
		goto aT
	}
	aD = float64(4.294967296e+09)
	J = base.F64_copysign(base.F64_sub(r, base.F64_mul(base.F64_trunc(base.F64_mul(r, float64(2.3283064365386963e-10))), aD)), r)
	if base.F64_lt(J, float64(0)) != 0 {
		goto aU
	}
	aE = J
aV:
	T = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aE))
aT:
	U = T
	goto aq
aU:
	aE = base.F64_add(J, aD)
	goto aV
l:
	fn = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = fo
	Fn3806(m, b+752, b+288, 5712, 1533176)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	f = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = f
	al = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = f
	h = *(*float64)(unsafe.Add(a, uint32(b)+944))
	cK = base.B2i32(f&-129 != 67)
	if f&-129 != 67 {
		goto q
	}
	l = base.I32_trunc_sat_f64_u(h)
	cL = *(*int32)(unsafe.Add(a, _consts[2]))
	if cL != l {
		goto aW
	}
	cM = 0
	*(*int32)(unsafe.Add(a, _consts[3])) = cM
aW:
	cN = *(*int32)(unsafe.Add(a, _consts[4]))
	if cN != l {
		goto aX
	}
	cO = 0
	*(*int32)(unsafe.Add(a, _consts[5])) = cO
aX:
	cP = *(*int32)(unsafe.Add(a, _consts[6]))
	if cP != l {
		goto aY
	}
	cQ = 0
	*(*int32)(unsafe.Add(a, _consts[7])) = cQ
aY:
	cR = *(*int32)(unsafe.Add(a, _consts[8]))
	if cR != l {
		goto aZ
	}
	cS = 0
	*(*int32)(unsafe.Add(a, _consts[9])) = cS
aZ:
	cT = *(*int32)(unsafe.Add(a, _consts[10]))
	if cT != l {
		goto a0
	}
	cU = 0
	*(*int32)(unsafe.Add(a, _consts[11])) = cU
a0:
	cV = *(*int32)(unsafe.Add(a, _consts[12]))
	if cV != l {
		goto a1
	}
	cW = 0
	*(*int32)(unsafe.Add(a, _consts[13])) = cW
a1:
	cX = *(*int32)(unsafe.Add(a, _consts[14]))
	if cX != l {
		goto a2
	}
	cY = 0
	*(*int32)(unsafe.Add(a, _consts[15])) = cY
a2:
	cZ = *(*int32)(unsafe.Add(a, _consts[16]))
	if cZ != l {
		goto q
	}
	c0 = 0
	*(*int32)(unsafe.Add(a, _consts[17])) = c0
q:
	E = f & 4294967295
	if E == 7 {
		goto a3
	}
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = 4607182418800017408
a4:
	if f&-129 != 67 {
		goto r
	}
	n = base.I32_trunc_sat_f64_u(h)
	c1 = *(*int32)(unsafe.Add(a, _consts[2]))
	if c1 != n {
		goto a5
	}
	c2 = 0
	*(*int32)(unsafe.Add(a, _consts[3])) = c2
a5:
	c3 = *(*int32)(unsafe.Add(a, _consts[4]))
	if c3 != n {
		goto a6
	}
	c4 = 0
	*(*int32)(unsafe.Add(a, _consts[5])) = c4
a6:
	c5 = *(*int32)(unsafe.Add(a, _consts[6]))
	if c5 != n {
		goto a7
	}
	c6 = 0
	*(*int32)(unsafe.Add(a, _consts[7])) = c6
a7:
	c7 = *(*int32)(unsafe.Add(a, _consts[8]))
	if c7 != n {
		goto a8
	}
	c8 = 0
	*(*int32)(unsafe.Add(a, _consts[9])) = c8
a8:
	c9 = *(*int32)(unsafe.Add(a, _consts[10]))
	if c9 != n {
		goto a9
	}
	da = 0
	*(*int32)(unsafe.Add(a, _consts[11])) = da
a9:
	db = *(*int32)(unsafe.Add(a, _consts[12]))
	if db != n {
		goto ba
	}
	dc = 0
	*(*int32)(unsafe.Add(a, _consts[13])) = dc
ba:
	dd = *(*int32)(unsafe.Add(a, _consts[14]))
	if dd != n {
		goto bb
	}
	de = 0
	*(*int32)(unsafe.Add(a, _consts[15])) = de
bb:
	df = *(*int32)(unsafe.Add(a, _consts[16]))
	if df != n {
		goto r
	}
	dg = 0
	*(*int32)(unsafe.Add(a, _consts[17])) = dg
r:
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = h
	if E == 0 {
		goto ai
	}
	am = 195
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = am
	fp = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = fq
	an = 4676900252094038016
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = am
	Fn1777(m, b+800, b+272, b+256, -1554927784)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	fr = *(*int64)(unsafe.Add(a, uint32(b)+808))
	if fr == 1 {
		W = b + 800
		goto bc
	}
	fs = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ft
	Fn1523(m, b+752, b+240)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	W = b + 752
bc:
	v = *(*float64)(unsafe.Add(a, uint32(W)))
	if base.F64_lt(base.F64_abs(v), float64(9.223372036854776e+18)) == 0 {
		goto bd
	}
	Y = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(v))
be:
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = base.F64_convert_i32_s(Y | 32768)
	ao = 1
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = ao
	fu = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = fv
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ao
	fw = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = fw
	Fn1559(m, b+896, b+224, 48512, b+208, 1533248, 1)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	if f&-129 != 67 {
		goto bf
	}
	g = base.I32_trunc_sat_f64_u(h)
	dk = *(*int32)(unsafe.Add(a, _consts[2]))
	if dk != g {
		goto bg
	}
	dl = 0
	*(*int32)(unsafe.Add(a, _consts[3])) = dl
bg:
	dm = *(*int32)(unsafe.Add(a, _consts[4]))
	if dm != g {
		goto bh
	}
	dn = 0
	*(*int32)(unsafe.Add(a, _consts[5])) = dn
bh:
	do = *(*int32)(unsafe.Add(a, _consts[6]))
	if do != g {
		goto bi
	}
	dp = 0
	*(*int32)(unsafe.Add(a, _consts[7])) = dp
bi:
	dq = *(*int32)(unsafe.Add(a, _consts[8]))
	if dq != g {
		goto bj
	}
	dr = 0
	*(*int32)(unsafe.Add(a, _consts[9])) = dr
bj:
	ds = *(*int32)(unsafe.Add(a, _consts[10]))
	if ds != g {
		goto bk
	}
	dt = 0
	*(*int32)(unsafe.Add(a, _consts[11])) = dt
bk:
	du = *(*int32)(unsafe.Add(a, _consts[12]))
	if du != g {
		goto bl
	}
	dv = 0
	*(*int32)(unsafe.Add(a, _consts[13])) = dv
bl:
	dw = *(*int32)(unsafe.Add(a, _consts[14]))
	if dw != g {
		goto bm
	}
	dx = 0
	*(*int32)(unsafe.Add(a, _consts[15])) = dx
bm:
	dy = *(*int32)(unsafe.Add(a, _consts[16]))
	if dy != g {
		goto bn
	}
	dz = 0
	*(*int32)(unsafe.Add(a, _consts[17])) = dz
bn:
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = f
	ap = 0
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = ap
	aq = 1
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aq
	fx = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = fx
	Fn1559(m, b+752, b+160, 148856, b+144, 1533320, 1)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	fy = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = fy
	fz = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = fz
	dB = *(*int32)(unsafe.Add(a, _consts[2]))
	if dB != g {
		goto bo
	}
	dC = 0
	*(*int32)(unsafe.Add(a, _consts[3])) = dC
bo:
	dD = *(*int32)(unsafe.Add(a, _consts[4]))
	if dD != g {
		goto bp
	}
	dE = 0
	*(*int32)(unsafe.Add(a, _consts[5])) = dE
bp:
	dF = *(*int32)(unsafe.Add(a, _consts[6]))
	if dF != g {
		goto bq
	}
	dG = 0
	*(*int32)(unsafe.Add(a, _consts[7])) = dG
bq:
	dH = *(*int32)(unsafe.Add(a, _consts[8]))
	if dH != g {
		goto br
	}
	dI = 0
	*(*int32)(unsafe.Add(a, _consts[9])) = dI
br:
	dJ = *(*int32)(unsafe.Add(a, _consts[10]))
	if dJ != g {
		goto bs
	}
	dK = 0
	*(*int32)(unsafe.Add(a, _consts[11])) = dK
bs:
	dL = *(*int32)(unsafe.Add(a, _consts[12]))
	if dL != g {
		goto bt
	}
	dM = 0
	*(*int32)(unsafe.Add(a, _consts[13])) = dM
bt:
	dN = *(*int32)(unsafe.Add(a, _consts[14]))
	if dN != g {
		goto bu
	}
	dO = 0
	*(*int32)(unsafe.Add(a, _consts[15])) = dO
bu:
	dP = *(*int32)(unsafe.Add(a, _consts[16]))
	if dP != g {
		goto s
	}
	dQ = 0
	*(*int32)(unsafe.Add(a, _consts[17])) = dQ
s:
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = f
	at = 0
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = at
	au = 7
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = au
	fD = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = fD
	Fn1559(m, b+752, b+128, 148912, b+112, 1533392, 1)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	fE = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = fE
	fF = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = fF
bv:
	av = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if 1 < uint64(av+-1) {
		goto bw
	}
	aJ = *(*float64)(unsafe.Add(a, uint32(l3)))
	aK = float64(0)
	if base.F64_gt(aJ, aK)|base.F64_lt(aJ, aK) != 1 {
		goto b
	}
	goto e
t:
	aF = *(*float64)(unsafe.Add(a, uint32(b)+944))
	if D&-129 != 67 {
		goto u
	}
	k = base.I32_trunc_sat_f64_u(aF)
	cr = *(*int32)(unsafe.Add(a, _consts[2]))
	if cr != k {
		goto bx
	}
	cs = 0
	*(*int32)(unsafe.Add(a, _consts[3])) = cs
bx:
	ct = *(*int32)(unsafe.Add(a, _consts[4]))
	if ct != k {
		goto by
	}
	cu = 0
	*(*int32)(unsafe.Add(a, _consts[5])) = cu
by:
	cv = *(*int32)(unsafe.Add(a, _consts[6]))
	if cv != k {
		goto bz
	}
	cw = 0
	*(*int32)(unsafe.Add(a, _consts[7])) = cw
bz:
	cx = *(*int32)(unsafe.Add(a, _consts[8]))
	if cx != k {
		goto bA
	}
	cy = 0
	*(*int32)(unsafe.Add(a, _consts[9])) = cy
bA:
	cz = *(*int32)(unsafe.Add(a, _consts[10]))
	if cz != k {
		goto bB
	}
	cA = 0
	*(*int32)(unsafe.Add(a, _consts[11])) = cA
bB:
	cB = *(*int32)(unsafe.Add(a, _consts[12]))
	if cB != k {
		goto bC
	}
	cC = 0
	*(*int32)(unsafe.Add(a, _consts[13])) = cC
bC:
	cD = *(*int32)(unsafe.Add(a, _consts[14]))
	if cD != k {
		goto bD
	}
	cE = 0
	*(*int32)(unsafe.Add(a, _consts[15])) = cE
bD:
	cF = *(*int32)(unsafe.Add(a, _consts[16]))
	if cF != k {
		goto u
	}
	cG = 0
	*(*int32)(unsafe.Add(a, _consts[17])) = cG
u:
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = D
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = aF
	cH = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if cH == 0 {
		goto aj
	}
	fh = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = fj
	fk = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = fk
	Fn1559(m, b+752, b+320, 159568, b+304, 1533104, 1)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	fl = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = fl
	fm = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = fm
	goto l
as:
	ag = *(*int64)(unsafe.Add(a, uint32(b)+952))
	fM = *(*float64)(unsafe.Add(a, uint32(b)+848))
	if base.I32_trunc_sat_f64_u(fM) == 0 {
		D = ag
		goto t
	}
	z = ag
	goto at
bE:
	eS = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = eV
	Fn3780(m, b+832, b+464, b+448)
	a = m.M
	goto m
f:
	eM = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = eP
	Fn1593(m, b+752, b+496, b+480)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = eR
	goto m
au:
	if A&4294967167 == 67 {
		goto bE
	}
	goto f
aD:
	aj = *(*int64)(unsafe.Add(a, uint32(b)+952))
	fQ = *(*float64)(unsafe.Add(a, uint32(b)+848))
	if base.I32_trunc_sat_f64_u(fQ) == 0 {
		D = aj
		goto t
	}
	B = aj
	goto aE
g:
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = fb
	Fn1593(m, b+752, b+400, b+384)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	fc = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = fd
	goto o
aF:
	if B != 1 {
		goto g
	}
	if C != 1 {
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = 1
	fR = *(*float64)(unsafe.Add(a, uint32(b)+944))
	fS = *(*float64)(unsafe.Add(a, uint32(b)+864))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = base.F64_add(fR, fS)
	goto o
a3:
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = 2
	V = base.I32_trunc_sat_f64_u(h)
	if V != 0 {
		goto bF
	}
	aG = float64(0)
bG:
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = aG
	if V == 0 {
		goto bv
	}
	goto a4
bF:
	aG = float64(1)
	goto bG
bd:
	if 9218868437227405311 < base.I64_reinterpret_f64(v)&9223372036854775807 {
		X = 0
		goto bH
	}
	aH = float64(4.294967296e+09)
	K = base.F64_copysign(base.F64_sub(v, base.F64_mul(base.F64_trunc(base.F64_mul(v, float64(2.3283064365386963e-10))), aH)), v)
	if base.F64_lt(K, float64(0)) != 0 {
		goto bI
	}
	aI = K
bJ:
	X = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(aI))
bH:
	Y = X
	goto be
bI:
	aI = base.F64_add(K, aH)
	goto bJ
bf:
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = f
	ar = 0
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = ar
	as = 1
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = as
	fA = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = fA
	Fn1559(m, b+752, b+192, 148856, b+176, 1533320, 1)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	fB = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = fB
	fC = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = fC
	goto s
b:
	fI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = fI
	fJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = fJ
	Fn3806(m, b+752, b+80, 149136, 1533464)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = F
	aw = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = aw
	*(*int64)(unsafe.Add(a, uint32(l2))) = aw
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = F
	aL = *(*float64)(unsafe.Add(a, uint32(l2)))
	G = F & 4294967295
	if G != 7 {
		goto bK
	}
	if base.I32_trunc_sat_f64_u(aL) == 0 {
		goto e
	}
bK:
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = q
	*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[19]))) = uint8(G)
	*(*float64)(unsafe.Add(a, uint32(e)+uint32(_consts[18]))) = aL
	if uint32(base.I32_wrap_i64(G)) <= 2 {
		goto j
	}
	goto d
bw:
	if av == 0 {
		goto b
	}
	fG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = fH
	dT = Fn3680(m, b+96)
	a = m.M
	if dT != 0 {
		goto e
	}
	goto b
	goto b
}
func Fn341(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var as, b, at, au, o, d, p, av, aw, ax, q, ay, az, r, aA, aB int32
	var e, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ int32
	var aR, aS, s, aT, aU, aV, aW, t, aX, aY, aZ, f, a0, a1, a2, a3 int32
	var a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg, bh, g, bi int32
	var bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw, bx, by int32
	var z, h, A, bz, bA, bB, i, bC, bD, bE, bF, bG, bH, bI, bJ, bK int32
	var bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0 int32
	var b1, b2 int32
	var c, b3, b4, B, C, b5, b6, b7, b8, D, E, F, b9, ca, cb, cc int64
	var G, H, cd, ce, I, cf, cg, J, ch, ci, K, cj, ck, L, l, cl int64
	var cm, cn, co, cp, N, cq, cr, O, cs, ct, P, Q, cu, cv, cw, cx int64
	var u, R, S, T, cy, cz, cA, cB, cC, cD, U, V, cE, cF, W, cG int64
	var X, Y, cH, cI, cJ, cK, cL, cM, Z, cN, cO, aa, ab, ac, cP, cQ int64
	var cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3, j, v, c4 int64
	var c5, c6, w, c7, c8, c9, da, db, dc, dd, ad, de, df, dg, dh, di int64
	var dj, dk, dl, dm, dn, do, dp, ae, af, dq, dr, ds, dt, ag, ah, du int64
	var dv, dw, dx, ai, aj, ak, dy, dz, dA, dB, dC, dD, dE, dF, dG, dH int64
	var dI, dJ, dK, al int64
	var x, y, am, an, ao, dL, dM, n, dN, dO, ap, dP, dQ, dR, dS, k float64
	var aq, ar, dT, dU, dV, dW, dX, dY, dZ float64
	as = m.G0
	b = as - 5488
	m.G0 = b
	if 33030144 <= uint32(b+1344) {
		goto i
	}
	at = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(at-(b+1344)) < 131073 {
		goto i
	}
	Fn1427(m, b+1344)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
i:
	c = 0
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
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = c
	x = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+1312)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = 37
	o = *(*int32)(unsafe.Add(a, _consts[1]))
	d = o + l1
	p = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[24]))))
	y = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[25])))
	*(*float64)(unsafe.Add(a, uint32(b)+1328)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = base.I64_extend_i32_u(p) & 255
	if 1 < uint32((p+-1)&255) {
		goto r
	}
	am = float64(0)
	if base.F64_gt(y, am)|base.F64_lt(y, am) == 1 {
		goto j
	}
b:
	al = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = al
	*(*int64)(unsafe.Add(a, uint32(l0))) = al
	m.G0 = b + 5488
	return
a:
	return
j:
	B = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if B&4294967167 != 67 {
		goto b
	}
	C = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if 1 < uint64(C+-1) {
		goto s
	}
	an = *(*float64)(unsafe.Add(a, uint32(l3)))
	ao = float64(0)
	if base.F64_gt(an, ao)|base.F64_lt(an, ao) == 1 {
		goto k
	}
	goto b
r:
	if p&255 == 0 {
		goto b
	}
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = b4
	av = Fn3680(m, b+864)
	a = m.M
	if av == 0 {
		goto b
	}
	goto j
k:
	b7 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = b8
	Fn330(m, b+1296, l1, b+832)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	q = base.I32_wrap_i64(D)
	if q < 6 {
		goto d
	}
	dL = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.B2i32(q == 7)&base.B2i32(base.I32_trunc_sat_f64_u(dL) == 0) != 0 {
		goto d
	}
	if q|128 == 195 {
		goto d
	}
	E = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = E
	F = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = F
	b9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = ca
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = E
	Fn1765(m, b+1312, b+816, b+800)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
t:
	G = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = G
	H = 4686054511028994048
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = G
	cd = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = ce
	Fn1710(m, b+1280, b+784, b+768)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+1288))
	if r < 6 {
		goto e
	}
	dM = *(*float64)(unsafe.Add(a, uint32(b)+1280))
	if base.B2i32(r == 7)&base.B2i32(base.I32_trunc_sat_f64_u(dM) == 0) != 0 {
		goto e
	}
	if r|128 == 195 {
		goto e
	}
	I = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = I
	cf = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = cg
	J = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = I
	Fn1765(m, b+1264, b+752, b+736)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
u:
	K = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = K
	cj = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = ck
	L = 4686055060784807936
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = K
	Fn1710(m, b+1248, b+720, b+704)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	n = *(*float64)(unsafe.Add(a, uint32(b)+1296))
	l = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	if l&-129 != 67 {
		goto v
	}
	e = base.I32_trunc_sat_f64_u(n)
	aC = *(*int32)(unsafe.Add(a, _consts[2]))
	if aC != e {
		goto w
	}
	aD = 0
	*(*int32)(unsafe.Add(a, _consts[3])) = aD
w:
	aE = *(*int32)(unsafe.Add(a, _consts[4]))
	if aE != e {
		goto x
	}
	aF = 0
	*(*int32)(unsafe.Add(a, _consts[5])) = aF
x:
	aG = *(*int32)(unsafe.Add(a, _consts[6]))
	if aG != e {
		goto y
	}
	aH = 0
	*(*int32)(unsafe.Add(a, _consts[7])) = aH
y:
	aI = *(*int32)(unsafe.Add(a, _consts[8]))
	if aI != e {
		goto z
	}
	aJ = 0
	*(*int32)(unsafe.Add(a, _consts[9])) = aJ
z:
	aK = *(*int32)(unsafe.Add(a, _consts[10]))
	if aK != e {
		goto A
	}
	aL = 0
	*(*int32)(unsafe.Add(a, _consts[11])) = aL
A:
	aM = *(*int32)(unsafe.Add(a, _consts[12]))
	if aM != e {
		goto B
	}
	aN = 0
	*(*int32)(unsafe.Add(a, _consts[13])) = aN
B:
	aO = *(*int32)(unsafe.Add(a, _consts[14]))
	if aO != e {
		goto C
	}
	aP = 0
	*(*int32)(unsafe.Add(a, _consts[15])) = aP
C:
	aQ = *(*int32)(unsafe.Add(a, _consts[16]))
	if aQ != e {
		goto D
	}
	aR = 0
	*(*int32)(unsafe.Add(a, _consts[17])) = aR
D:
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+1232)) = n
l:
	cm = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = cp
	Fn1974(m, b+1216, b+688, b+672)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+1224))
	if s < 6 {
		goto c
	}
	dO = *(*float64)(unsafe.Add(a, uint32(b)+1216))
	if base.B2i32(s == 7)&base.B2i32(base.I32_trunc_sat_f64_u(dO) == 0) != 0 {
		goto c
	}
	if s|128 == 195 {
		goto c
	}
	N = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = N
	cq = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = cr
	O = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = N
	Fn1765(m, b+1200, b+656, b+640)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
E:
	P = 4685113054197710848
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = P
	Q = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = Q
	cu = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = cv
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = Q
	Fn1710(m, b+3440, b+624, b+608)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	cw = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = cx
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = 2
	u = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	R = u & 4294967167
	if R == 67 {
		goto F
	}
	ap = float64(0)
G:
	*(*float64)(unsafe.Add(a, uint32(b)+1312)) = ap
	if R != 67 {
		goto H
	}
	if (base.I32_wrap_i64(u)|128)&255 == 195 {
		goto I
	}
	S = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = S
	T = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = T
	cy = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	cz = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = cz
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = cy
	Fn1765(m, b+3440, b+592, b+576)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	cA = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = cB
J:
	U = 4686055610540621824
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = U
	V = 195
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = V
	cE = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = cF
	Fn1710(m, b+3440, b+560, b+544)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	W = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = W
	cG = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = cG
	t = base.I32_wrap_i64(W)
	if t < 6 {
		goto f
	}
	dP = *(*float64)(unsafe.Add(a, uint32(b)+1264))
	if base.B2i32(t == 7)&base.B2i32(base.I32_trunc_sat_f64_u(dP) == 0) != 0 {
		goto f
	}
	if t|128 == 195 {
		goto f
	}
	X = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = X
	Y = 195
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = Y
	cH = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = cI
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = Y
	Fn1765(m, b+3440, b+528, b+512)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = cK
K:
	Z = 195
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = Z
	cN = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = cO
	aa = 4685113054197710848
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = Z
	Fn1710(m, b+1232, b+496, b+480)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	ac = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	if ac&4294967167 != 67 {
		goto L
	}
	if ab&4294967167 != 67 {
		goto g
	}
	cP = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = cS
	Fn3780(m, b+3440, b+432, b+416)
	a = m.M
	cT = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = cU
m:
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = c2
H:
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1312)) = x
	c3 = int64(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[26]))))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = c3
	dS = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[27])))
	*(*float64)(unsafe.Add(a, uint32(b)+1280)) = dS
	k = *(*float64)(unsafe.Add(a, uint32(b)+1296))
	j = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	v = j & -129
	if v != 67 {
		goto n
	}
	f = base.I32_trunc_sat_f64_u(k)
	a0 = *(*int32)(unsafe.Add(a, _consts[2]))
	if a0 != f {
		goto M
	}
	a1 = 0
	*(*int32)(unsafe.Add(a, _consts[3])) = a1
M:
	a2 = *(*int32)(unsafe.Add(a, _consts[4]))
	if a2 != f {
		goto N
	}
	a3 = 0
	*(*int32)(unsafe.Add(a, _consts[5])) = a3
N:
	a4 = *(*int32)(unsafe.Add(a, _consts[6]))
	if a4 != f {
		goto O
	}
	a5 = 0
	*(*int32)(unsafe.Add(a, _consts[7])) = a5
O:
	a6 = *(*int32)(unsafe.Add(a, _consts[8]))
	if a6 != f {
		goto P
	}
	a7 = 0
	*(*int32)(unsafe.Add(a, _consts[9])) = a7
P:
	a8 = *(*int32)(unsafe.Add(a, _consts[10]))
	if a8 != f {
		goto Q
	}
	a9 = 0
	*(*int32)(unsafe.Add(a, _consts[11])) = a9
Q:
	ba = *(*int32)(unsafe.Add(a, _consts[12]))
	if ba != f {
		goto R
	}
	bb = 0
	*(*int32)(unsafe.Add(a, _consts[13])) = bb
R:
	bc = *(*int32)(unsafe.Add(a, _consts[14]))
	if bc != f {
		goto S
	}
	bd = 0
	*(*int32)(unsafe.Add(a, _consts[15])) = bd
S:
	be = *(*int32)(unsafe.Add(a, _consts[16]))
	if be != f {
		goto n
	}
	bf = 0
	*(*int32)(unsafe.Add(a, _consts[17])) = bf
n:
	*(*float64)(unsafe.Add(a, uint32(b)+1264)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = j
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = c5
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = j
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = c6
	Fn2483(m, b+3440, b+400, b+384)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = w
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = c7
	if 1 < uint64(w+-1) {
		goto T
	}
	aq = *(*float64)(unsafe.Add(a, uint32(b)+1248))
	ar = float64(0)
	if base.F64_gt(aq, ar)|base.F64_lt(aq, ar) != 1 {
		goto h
	}
	goto b
s:
	if C == 0 {
		goto b
	}
	b5 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = b6
	aw = Fn3680(m, b+848)
	a = m.M
	if aw == 0 {
		goto b
	}
	goto k
d:
	cb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = cc
	goto t
e:
	ch = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = ci
	goto u
c:
	cs = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = ct
	goto E
v:
	*(*float64)(unsafe.Add(a, uint32(b)+1232)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = l
	if l != 1 {
		goto l
	}
	cl = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	if cl != 1 {
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = 1
	dN = *(*float64)(unsafe.Add(a, uint32(b)+1248))
	*(*float64)(unsafe.Add(a, uint32(b)+1216)) = base.F64_add(n, dN)
	goto c
F:
	ap = float64(1)
	goto G
I:
	cC = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = cD
	goto J
f:
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = cM
	goto K
g:
	cV = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = cY
	Fn1593(m, b+3440, b+464, b+448)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = c0
	goto m
L:
	if ac != 1 {
		goto g
	}
	if ab != 1 {
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = 1
	dQ = *(*float64)(unsafe.Add(a, uint32(b)+1296))
	dR = *(*float64)(unsafe.Add(a, uint32(b)+1232))
	*(*float64)(unsafe.Add(a, uint32(b)+1216)) = base.F64_add(dQ, dR)
	goto m
h:
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1232)) = x
	da = int64(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[26]))))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = da
	dT = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[27])))
	*(*float64)(unsafe.Add(a, uint32(b)+1216)) = dT
	if v != 67 {
		goto o
	}
	g = base.I32_trunc_sat_f64_u(k)
	bi = *(*int32)(unsafe.Add(a, _consts[2]))
	if bi != g {
		goto U
	}
	bj = 0
	*(*int32)(unsafe.Add(a, _consts[3])) = bj
U:
	bk = *(*int32)(unsafe.Add(a, _consts[4]))
	if bk != g {
		goto V
	}
	bl = 0
	*(*int32)(unsafe.Add(a, _consts[5])) = bl
V:
	bm = *(*int32)(unsafe.Add(a, _consts[6]))
	if bm != g {
		goto W
	}
	bn = 0
	*(*int32)(unsafe.Add(a, _consts[7])) = bn
W:
	bo = *(*int32)(unsafe.Add(a, _consts[8]))
	if bo != g {
		goto X
	}
	bp = 0
	*(*int32)(unsafe.Add(a, _consts[9])) = bp
X:
	bq = *(*int32)(unsafe.Add(a, _consts[10]))
	if bq != g {
		goto Y
	}
	br = 0
	*(*int32)(unsafe.Add(a, _consts[11])) = br
Y:
	bs = *(*int32)(unsafe.Add(a, _consts[12]))
	if bs != g {
		goto Z
	}
	bt = 0
	*(*int32)(unsafe.Add(a, _consts[13])) = bt
Z:
	bu = *(*int32)(unsafe.Add(a, _consts[14]))
	if bu != g {
		goto aa
	}
	bv = 0
	*(*int32)(unsafe.Add(a, _consts[15])) = bv
aa:
	bw = *(*int32)(unsafe.Add(a, _consts[16]))
	if bw != g {
		goto o
	}
	bx = 0
	*(*int32)(unsafe.Add(a, _consts[17])) = bx
o:
	*(*float64)(unsafe.Add(a, uint32(b)+1200)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = j
	db = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = dc
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = j
	dd = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = dd
	Fn2492(m, b+3440, b+352, b+336)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	dU = *(*float64)(unsafe.Add(a, uint32(l3)))
	dV = *(*float64)(unsafe.Add(a, uint32(l4)))
	dW = *(*float64)(unsafe.Add(a, uint32(l2)))
	z = 3
	Fn1511(m, b+1184, z)
	a = m.M
	dX = *(*float64)(unsafe.Add(a, uint32(b)+1184))
	h = o + base.I32_trunc_sat_f64_u(dX)
	*(*uint8)(unsafe.Add(a, uint32(h)+17)) = uint8(u)
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(D)
	*(*uint8)(unsafe.Add(a, uint32(h)+18)) = uint8(B)
	*(*float64)(unsafe.Add(a, uint32(h)+24)) = dW
	*(*float64)(unsafe.Add(a, uint32(h)+32)) = dV
	*(*float64)(unsafe.Add(a, uint32(h)+40)) = dU
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(z)
	A = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[28])))
	if A != 0 {
		goto ab
	}
	bz = Fn3774(m, 198384)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = base.F64_convert_i32_u(bz)
	ad = 72
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ad
	de = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = dg
	Fn2020(m, b+3440, b+320, 1076768, b+304)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
ac:
	dh = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = di
	Fn3806(m, b+1168, b+288, 170760, 1446128)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	if v != 67 {
		goto p
	}
	i = base.I32_trunc_sat_f64_u(k)
	bC = *(*int32)(unsafe.Add(a, _consts[2]))
	if bC != i {
		goto ad
	}
	bD = 0
	*(*int32)(unsafe.Add(a, _consts[3])) = bD
ad:
	bE = *(*int32)(unsafe.Add(a, _consts[4]))
	if bE != i {
		goto ae
	}
	bF = 0
	*(*int32)(unsafe.Add(a, _consts[5])) = bF
ae:
	bG = *(*int32)(unsafe.Add(a, _consts[6]))
	if bG != i {
		goto af
	}
	bH = 0
	*(*int32)(unsafe.Add(a, _consts[7])) = bH
af:
	bI = *(*int32)(unsafe.Add(a, _consts[8]))
	if bI != i {
		goto ag
	}
	bJ = 0
	*(*int32)(unsafe.Add(a, _consts[9])) = bJ
ag:
	bK = *(*int32)(unsafe.Add(a, _consts[10]))
	if bK != i {
		goto ah
	}
	bL = 0
	*(*int32)(unsafe.Add(a, _consts[11])) = bL
ah:
	bM = *(*int32)(unsafe.Add(a, _consts[12]))
	if bM != i {
		goto ai
	}
	bN = 0
	*(*int32)(unsafe.Add(a, _consts[13])) = bN
ai:
	bO = *(*int32)(unsafe.Add(a, _consts[14]))
	if bO != i {
		goto aj
	}
	bP = 0
	*(*int32)(unsafe.Add(a, _consts[15])) = bP
aj:
	bQ = *(*int32)(unsafe.Add(a, _consts[16]))
	if bQ != i {
		goto p
	}
	bR = 0
	*(*int32)(unsafe.Add(a, _consts[17])) = bR
p:
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = j
	dj = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = dm
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = j
	dn = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = dn
	Fn2464(m, b+912, b+272, b+256, b+240)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	bT = *(*int32)(unsafe.Add(a, uint32(b)+920))
	if bT != 7 {
		goto b
	}
	dY = *(*float64)(unsafe.Add(a, uint32(b)+912))
	if base.I32_trunc_sat_f64_u(dY) != 0 {
		goto b
	}
	do = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = dp
	Fn3806(m, b+1136, b+224, 91008, 1446200)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	ae = 195
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = ae
	af = 4684388750912913408
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ae
	dq = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = dt
	Fn2464(m, l3, b+208, b+192, b+176)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	ag = 195
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = ag
	ah = 4684388750912913408
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = ah
	du = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = dv
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ag
	dw = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = dx
	Fn55(m, b+3440, l1, b+160, b+144, b+128)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	if 33030144 <= uint32(b+3440) {
		goto q
	}
	bX = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(bX-(b+3440)) < 131073 {
		goto q
	}
	Fn1427(m, b+3440)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
q:
	ai = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+3408)) = ai
	aj = 2
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = aj
	dZ = *(*float64)(unsafe.Add(a, uint32(d)+1304))
	*(*float64)(unsafe.Add(a, uint32(b)+3424)) = dZ
	ak = int64(*(*uint8)(unsafe.Add(a, uint32(d)+1312)))
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = ak
	dy = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dA
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aj
	Fn2466(m, b+3392, b+112, b+96, b+80)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	dB = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dC
	Fn3806(m, b+1120, b+64, 148928, 1446272)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	dD = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dE
	Fn3806(m, b+1104, b+48, 162680, 1446344)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	dF = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dK
	Fn2464(m, b+3440, b+32, b+16, b)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	goto b
T:
	if w == 0 {
		goto h
	}
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = c9
	bh = Fn3680(m, b+368)
	a = m.M
	if bh != 0 {
		goto b
	}
	goto h
ab:
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(A)
	goto ac
}
func Fn344(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var aF, b, aG, aH, f, q, r, k, h, aI, aJ, aK, aL, d, aM, s int32
	var aN, t, aO, e, aP, l, aQ, aR, n, aS, aT, aU, aV, aW, u, aX int32
	var aY, aZ, v, a0, a1, a2, a3, w, x, a4, a5, y, a6, a7, a8, a9 int32
	var ba, z, A, B, o, i, bb, bc, bd, g, j, C, be, bf, bg, bh int32
	var bi, bj, bk, bl, bm, D, bn, bo, bp, bq, br, bs, bt, E, F, bu int32
	var G, bv, bw, bx, H, by, I, bz, bA, bB, bC int32
	var c, p, bD, bE, bF, bG, J, K, bH, bI, bJ, bK, L, N, bL, bM int64
	var O, bN, bO, P, bP, bQ, Q, R, bR, bS, S, bT, bU, bV, bW, bX int64
	var bY, T, bZ, b0, U, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, V int64
	var W, cb, cc, cd, ce, cf, cg, X, Y, Z, ch, ci, cj, ck, cl, aa int64
	var cm, cn, co, ab, cp, cq, ac, ad, ae, af, cr, cs, ct, cu, cv, cw int64
	var cx, cy, ag, ah, cz, cA, cB, cC, cD, cE, cF, cG, ai, aj, ak, cH int64
	var cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV, al, am int64
	var cW, cX, cY, cZ, an, ao, ap, c0, c1, c2, c3, c4, aq, ar, as, at int64
	var c5, c6, c7, c8, c9, da, db, dc, dd, de, df, dg, dh, di, au, av int64
	var aw, dj, dk, dl, dm, dn, do, dp, dq, dr, ds, dt, ax, ay, az, du int64
	var dv, dw, dx, dy, aA int64
	var dz, dA, dB, aB, aC, dC, dD, dE, dF, dG, aD, aE, dH float64
	aF = m.G0
	b = aF - 5712
	m.G0 = b
	if 33030144 <= uint32(b+1568) {
		goto d
	}
	aG = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aG-(b+1568)) < 131073 {
		goto d
	}
	Fn1427(m, b+1568)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
d:
	c = 0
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
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	q = int32(*(*uint8)(unsafe.Add(a, _consts[29])))
	r = int32(*(*uint16)(unsafe.Add(a, uint32(q<<1)+uint32(_consts[30]))))
	k = q * 12
	h = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[31])))
	aI = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[32])))
	if uint32(aI) <= uint32(h) {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[31]))) = h + r
	aJ = *(*int32)(unsafe.Add(a, _consts[33]))
	aK = 37
	*(*uint8)(unsafe.Add(a, uint32(aJ+int32(uint32(h)>>4)))) = uint8(aK)
	d = h
k:
	aM = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(aM+d))) = l1
	s = 0
	aN = *(*int32)(unsafe.Add(a, _consts[1]))
	t = aN + d + s
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(t)+16)) = uint8(s)
	aO = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(aO+d)+4)) = 1
	e = f + d
	dz = *(*float64)(unsafe.Add(a, uint32(l5)))
	*(*float64)(unsafe.Add(a, uint32(e)+8)) = dz
	p = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(p)
	if uint32(base.I32_wrap_i64(p)) < 3 {
		goto l
	}
	Fn3723(m, d)
	a = m.M
l:
	bD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = bG
	Fn3806(m, b+1536, b+1056, 170760, 1642904)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 6 {
		goto b
	}
	dA = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.B2i32(l == 7)&base.B2i32(base.I32_trunc_sat_f64_u(dA) == 0) != 0 {
		goto b
	}
	if l|128 == 195 {
		goto b
	}
	J = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = J
	K = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = K
	bH = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = J
	Fn1765(m, b+1520, b+1040, b+1024)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
m:
	L = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = L
	N = 4687035550278877184
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = L
	bL = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = bM
	Fn1710(m, b+1504, b+1008, b+992)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+1512))
	if n < 6 {
		goto c
	}
	dB = *(*float64)(unsafe.Add(a, uint32(b)+1504))
	if base.B2i32(n == 7)&base.B2i32(base.I32_trunc_sat_f64_u(dB) == 0) != 0 {
		goto c
	}
	if n|128 == 195 {
		goto c
	}
	O = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = O
	bN = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = bO
	P = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = O
	Fn1765(m, b+1488, b+976, b+960)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
n:
	Q = p & 4294967295
	R = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = R
	bR = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = bS
	S = 4672651739164311552
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = R
	Fn1710(m, b+1472, b+944, b+928)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	bT = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bW = *(*int64)(unsafe.Add(a, uint32(l2)))
	bX = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = bW
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = bV
	Fn2464(m, l3, b+912, b+896, b+880)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if 1 < uint64(T+-1) {
		goto o
	}
	aB = *(*float64)(unsafe.Add(a, uint32(l3)))
	aC = float64(0)
	if base.F64_gt(aB, aC)|base.F64_lt(aB, aC) == 1 {
		goto e
	}
f:
	b9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = ca
	Fn3806(m, b+1456, b+784, 91008, 1643048)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	V = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = V
	W = 4684388750912913408
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = W
	cb = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	ce = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = ce
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = cd
	Fn2464(m, b+3664, b+768, b+752, b+736)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	cf = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+3664))
	*(*int64)(unsafe.Add(a, uint32(l3))) = cg
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = 37
	X = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = X
	Y = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = Y
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*float64)(unsafe.Add(a, uint32(b)+1440)) = base.F64_convert_i32_u(w)
	x = f + w
	Z = int64(*(*uint8)(unsafe.Add(a, uint32(x)+1328)))
	dF = *(*float64)(unsafe.Add(a, uint32(x)+1320))
	*(*float64)(unsafe.Add(a, uint32(b)+1424)) = dF
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = Z
	ch = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = cj
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = Y
	Fn2466(m, b+3664, b+720, b+704, b+688)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	ck = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = cl
	a5 = *(*int32)(unsafe.Add(a, uint32(e)))
	y = f + a5
	aa = int64(*(*uint8)(unsafe.Add(a, uint32(y)+uint32(_consts[34]))))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = aa
	dG = *(*float64)(unsafe.Add(a, uint32(y)+uint32(_consts[35])))
	*(*float64)(unsafe.Add(a, uint32(b)+1392)) = dG
	cm = int64(*(*uint32)(unsafe.Add(a, uint32(l3)+8)))
	if aa != 6 {
		goto p
	}
	cn = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = co
	Fn1927(m, b+1184, b+592)
	a = m.M
	ab = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	if 1 < uint64(ab+-1) {
		goto q
	}
	aD = *(*float64)(unsafe.Add(a, uint32(b)+1184))
	aE = float64(0)
	if base.F64_gt(aD, aE)|base.F64_lt(aD, aE) == 1 {
		goto g
	}
h:
	z = int32(*(*uint8)(unsafe.Add(a, _consts[36])))
	A = 72
	B = int32(*(*uint16)(unsafe.Add(a, uint32(z<<1)+uint32(_consts[30]))))
	o = z * 12
	i = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[31])))
	bb = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[32])))
	if uint32(bb) <= uint32(i) {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[31]))) = i + B
	bc = *(*int32)(unsafe.Add(a, _consts[33]))
	*(*uint8)(unsafe.Add(a, uint32(bc+int32(uint32(i)>>4)))) = uint8(A)
	g = i
s:
	j = f + g
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = g + 16
	C = 0
	*(*int32)(unsafe.Add(a, uint32(j))) = C
	cF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = cG
	Fn3768(m, g, C, b+480)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j))) = 1
	ai = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = ai
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = base.F64_convert_i32_u(g)
	aj = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = aj
	ak = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ak
	cH = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = cI
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ai
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cJ
	Fn1776(m, b+1360, b+464, b+448, b+432)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
t:
	cK = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = cL
u:
	if cm == 0 {
		goto v
	}
	cM = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cP
	Fn1559(m, b+3664, b+416, 171232, b+400, 1643192, 1)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+3664))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = cR
	bg = *(*int32)(unsafe.Add(a, uint32(b)+1416))
	if bg == 0 {
		goto w
	}
	cS = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cV
	Fn1559(m, b+1344, b+384, 171216, b+368, 1643264, 1)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	al = 4684388750912913408
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = al
	am = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = am
	bi = *(*int32)(unsafe.Add(a, uint32(e)))
	cW = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cX
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = am
	cY = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cZ
	Fn55(m, b+3664, bi, b+352, b+336, b+320)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	bk = *(*int32)(unsafe.Add(a, uint32(e)))
	if 33030144 <= uint32(b+3664) {
		goto i
	}
	bl = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(bl-(b+3664)) < 131073 {
		goto i
	}
	Fn1427(m, b+3664)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
i:
	an = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = an
	ao = 2
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = ao
	D = f + bk
	dH = *(*float64)(unsafe.Add(a, uint32(D)+1304))
	*(*float64)(unsafe.Add(a, uint32(b)+3648)) = dH
	ap = int64(*(*uint8)(unsafe.Add(a, uint32(D)+1312)))
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = ap
	c0 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c2
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ao
	Fn2466(m, b+3616, b+304, b+288, b+272)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	c3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = c4
	Fn3806(m, b+3664, b+256, 148928, 1643336)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	aq = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+3664))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aq
	Fn3806(m, b+3664, b+240, 162680, 1643408)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	as = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+3664))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = as
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = c8
	Fn2464(m, b+3664, b+224, b+208, b+192)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
x:
	if Q == 0 {
		goto y
	}
	c9 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = da
	db = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = dc
	Fn1559(m, b+1552, b+176, 100296, b+160, 1643480, 1)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	dd = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = de
	df = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = dg
	Fn3806(m, b+3664, b+144, 135304, 1643552)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	dh = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+3664))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = di
	bt = 0
	E = *(*int32)(unsafe.Add(a, _consts[37]))
	F = Fn3674(m, bt, 6)
	a = m.M
	bu = *(*int32)(unsafe.Add(a, _consts[1]))
	G = F + bu
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(G))) = E + 1061
	au = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = au
	av = 4685000079377956864
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = av
	aw = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = aw
	*(*float64)(unsafe.Add(a, uint32(b)+1520)) = base.F64_convert_i32_u(F)
	dj = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	dm = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aw
	dn = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dn
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dm
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = dl
	Fn2469(m, b+3664, b+128, b+112, b+96, b+80)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	do = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dr
	Fn3806(m, b+3664, b+64, 135304, 1643696)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	ds = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(b)+3664))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = dt
	bx = 0
	H = Fn3674(m, bx, 6)
	a = m.M
	by = *(*int32)(unsafe.Add(a, _consts[1]))
	I = H + by
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(I))) = E + 1062
	ax = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = ax
	ay = 4680548431674998784
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = ay
	az = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = az
	*(*float64)(unsafe.Add(a, uint32(b)+1520)) = base.F64_convert_i32_u(H)
	du = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	dx = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = az
	dy = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b))) = dy
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dx
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dw
	Fn2469(m, b+3664, b+48, b+32, b+16, b)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
z:
	aA = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aA
	*(*int64)(unsafe.Add(a, uint32(l0))) = aA
	m.G0 = b + 5712
	return
a:
	return
j:
	aL = Fn3696(m, r, 37)
	a = m.M
	d = aL
	goto k
b:
	bJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = bK
	goto m
c:
	bP = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = bQ
	goto n
y:
	Fn3694(m, 42, 85048)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	Fn3694(m, 42, 85048)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	Fn3694(m, 42, 85048)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aW = *(*int32)(unsafe.Add(a, uint32(e)))
	u = f + aW
	U = int64(*(*uint8)(unsafe.Add(a, uint32(u)+1328)))
	dC = *(*float64)(unsafe.Add(a, uint32(u)+1320))
	*(*float64)(unsafe.Add(a, uint32(b)+1456)) = dC
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = U
	b1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	b2 = *(*int64)(unsafe.Add(a, uint32(l3)))
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = b3
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = b1
	Fn2471(m, b+1232, b+848, b+832)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, uint32(b)+1240))
	if aY != 2 {
		goto A
	}
	dD = *(*float64)(unsafe.Add(a, uint32(b)+1232))
	if base.I32_trunc_sat_f64_u(dD) == 1 {
		goto x
	}
A:
	aZ = *(*int32)(unsafe.Add(a, uint32(e)))
	v = f + aZ
	b4 = int64(*(*uint8)(unsafe.Add(a, uint32(v)+uint32(_consts[38]))))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = b4
	dE = *(*float64)(unsafe.Add(a, uint32(v)+uint32(_consts[39])))
	*(*float64)(unsafe.Add(a, uint32(b)+1440)) = dE
	if Q == 0 {
		goto B
	}
	b5 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = b8
	Fn1559(m, b+1424, b+816, 171160, b+800, 1642976, 1)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	goto z
o:
	if T == 0 {
		goto f
	}
	bZ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = b0
	aV = Fn3680(m, b+864)
	a = m.M
	if aV == 0 {
		goto f
	}
	goto e
B:
	Fn3694(m, 42, 85048)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	cx = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = cy
	Fn3806(m, b+1312, b+672, 86128, 1697984)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	ag = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = ag
	ah = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = ag
	cz = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = cE
	Fn2469(m, b+1376, b+656, b+640, b+624, b+608)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	goto u
g:
	ac = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ac
	Fn3806(m, b+1328, b+560, 86128, 1643120)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	ae = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = ae
	af = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ae
	cr = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = cw
	Fn2469(m, b+1360, b+544, b+528, b+512, b+496)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	goto t
q:
	if ab == 0 {
		goto h
	}
	cp = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = cq
	a6 = Fn3680(m, b+576)
	a = m.M
	if a6 == 0 {
		goto h
	}
	goto g
r:
	bd = Fn3696(m, B, A)
	a = m.M
	g = bd
	goto s
}
func Fn346(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var av, a, aw, ax, ay, az, e, aA, aB, aC, aD, aE, aF, z, aG, aH int32
	var aI, aJ, A, f, B, C, o, aK, aL, aM, D, aN, aO, aP, p, aQ int32
	var E, q, r, F, aR, aS, aT, aU, G, g, H, s, aV, aW, aX, I int32
	var aY, aZ, a0, a1, a2, a3, J, a4, K, a5, a6, a7, a8, a9, ba, bb int32
	var bc, n, bd, be, bf int32
	var c, bg, bh, bi, bj, L, N, O, bk, bl, bm, bn, bo, P, Q, bp int64
	var bq, br, bs, bt, bu, bv, bw, bx, by, bz, bA, bB, R, S, h, T int64
	var U, bC, V, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP int64
	var bQ, i, W, bR, bS, bT, t, bU, bV, bW, bX, bY, j, bZ, b0, b1 int64
	var b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce, X, Y, cf int64
	var Z, cg, ch, ci, cj, ck, aa, ab, ac, ad, u, cl, cm, cn, co, cp int64
	var cq, cr, ae, cs, ct, cu, cv, af, cw, cx, cy, cz, ag, cA, ah, ai int64
	var cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO, cP, cQ int64
	var cR, cS, cT, v, w, aj, ak, cU, cV, cW, cX, cY, cZ, c0, c1, c2 int64
	var c3, al int64
	var c4, c5, x, am, an, c6, c7, ao, ap, l, c8, c9, k, aq, d, da float64
	var db, y, dc, dd, ar, as, at, au, de, df float64
	_ = aQ
	av = m.G0
	a = av - 3024
	m.G0 = a
	if 33030144 <= uint32(a+960) {
		goto k
	}
	aw = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(aw-(a+960)) < 131073 {
		goto k
	}
	Fn1427(m, a+960)
	b = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
k:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = c
	bg = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = bg
	bh = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = bh
	bi = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = bi
	bj = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = bj
	Fn3806(m, a+3008, a+736, 155976, 1273904)
	b = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	c4 = *(*float64)(unsafe.Add(b, uint32(a)+3008))
	*(*float64)(unsafe.Add(b, uint32(a)+912)) = c4
	L = 4685116352732594176
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = L
	N = 195
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = N
	O = *(*int64)(unsafe.Add(b, uint32(a)+3016))
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = O
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = O
	bk = *(*int64)(unsafe.Add(b, uint32(a)+912))
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = bk
	bl = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	bm = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = L
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = N
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = bm
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = bl
	Fn2464(m, a+944, a+720, a+704, a+688)
	b = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(b, uint32(a)+952))
	if e != 72 {
		goto x
	}
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = 1
	aA = *(*int32)(unsafe.Add(b, _consts[1]))
	c5 = *(*float64)(unsafe.Add(b, uint32(a)+944))
	aB = *(*int32)(unsafe.Add(b, uint32(aA+base.I32_trunc_sat_f64_u(c5))))
	*(*float64)(unsafe.Add(b, uint32(a)+928)) = base.F64_convert_i32_u(aB)
y:
	P = *(*int64)(unsafe.Add(b, uint32(a)+936))
	if 1 < uint64(P+-1) {
		goto z
	}
	x = float64(0)
	am = *(*float64)(unsafe.Add(b, uint32(a)+928))
	if base.F64_gt(am, x)|base.F64_lt(am, x) == 1 {
		goto l
	}
	k = x
	i = 7
e:
	W = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = i
	p = *(*int32)(unsafe.Add(b, _consts[1]))
	aq = *(*float64)(unsafe.Add(b, uint32(l2)))
	*(*float64)(unsafe.Add(b, uint32(a)+848)) = k
	aQ = base.B2i32(e != 72)
	E = base.I32_wrap_i64(i)
	q = -129
	r = 67
	F = base.I32_wrap_i64(W)
	d = float64(0)
m:
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+928)) = d
	if e != 72 {
		goto A
	}
	da = *(*float64)(unsafe.Add(b, uint32(a)+944))
	aR = *(*int32)(unsafe.Add(b, uint32(p+base.I32_trunc_sat_f64_u(da))))
	t = 1
	y = base.F64_convert_i32_u(aR)
B:
	*(*int64)(unsafe.Add(b, uint32(a)+3016)) = t
	*(*float64)(unsafe.Add(b, uint32(a)+3008)) = y
	bU = *(*int64)(unsafe.Add(b, uint32(a)+936))
	if bU != 1 {
		goto n
	}
	if t != 1 {
		goto n
	}
	dc = *(*float64)(unsafe.Add(b, uint32(a)+928))
	if base.F64_lt(dc, y) != 0 {
		goto o
	}
b:
	af = *(*int64)(unsafe.Add(b, uint32(a)+856))
	if 1 < uint64(af+-1) {
		goto C
	}
	at = *(*float64)(unsafe.Add(b, uint32(a)+848))
	au = float64(0)
	if base.F64_gt(at, au)|base.F64_lt(at, au) == 1 {
		goto f
	}
p:
	cN = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = cN
	cO = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = cO
	Fn3806(m, a+3008, a+112, 96928, 1274336)
	b = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	cP = *(*int64)(unsafe.Add(b, uint32(a)+3016))
	if cP != 1 {
		n = l3
		goto q
	}
	df = *(*float64)(unsafe.Add(b, uint32(a)+3008))
	if base.F64_ne(df, float64(9)) != 0 {
		n = l3
		goto q
	}
	cQ = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = cQ
	cR = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = cR
	Fn3806(m, a+3008, a+96, 148928, 1274408)
	b = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	cS = *(*int64)(unsafe.Add(b, uint32(a)+3016))
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = cS
	cT = *(*int64)(unsafe.Add(b, uint32(a)+3008))
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = cT
	n = a + 896
q:
	v = *(*int64)(unsafe.Add(b, uint32(n)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = v
	w = *(*int64)(unsafe.Add(b, uint32(n)))
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = v
	Fn3806(m, a+3008, a+80, 162664, 1274480)
	b = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	aj = *(*int64)(unsafe.Add(b, uint32(a)+3016))
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = aj
	ak = *(*int64)(unsafe.Add(b, uint32(a)+3008))
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = ak
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = ak
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = aj
	cU = *(*int64)(unsafe.Add(b, uint32(a)+912))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = cU
	cV = *(*int64)(unsafe.Add(b, uint32(a)+920))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = cV
	Fn3806(m, a+800, a+64, 150808, 1274552)
	b = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	cW = *(*int64)(unsafe.Add(b, uint32(a)+912))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = cW
	cX = *(*int64)(unsafe.Add(b, uint32(a)+888))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = cX
	cY = *(*int64)(unsafe.Add(b, uint32(a)+880))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = cY
	cZ = *(*int64)(unsafe.Add(b, uint32(a)+920))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = cZ
	c0 = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	c1 = *(*int64)(unsafe.Add(b, uint32(l1)))
	c2 = *(*int64)(unsafe.Add(b, uint32(a)+808))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = c2
	c3 = *(*int64)(unsafe.Add(b, uint32(a)+800))
	*(*int64)(unsafe.Add(b, uint32(a))) = c3
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = c1
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = c0
	Fn2469(m, a+3008, a+48, a+32, a+16, a)
	b = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
D:
	al = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = al
	*(*int64)(unsafe.Add(b, uint32(l0))) = al
	m.G0 = a + 3024
	return
a:
	return
x:
	bn = *(*int64)(unsafe.Add(b, uint32(a)+952))
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = bn
	bo = *(*int64)(unsafe.Add(b, uint32(a)+944))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = bo
	Fn2465(m, a+928, a+672)
	b = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto y
l:
	if e == 72 {
		goto E
	}
	br = *(*int64)(unsafe.Add(b, uint32(a)+952))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = br
	bs = *(*int64)(unsafe.Add(b, uint32(a)+944))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = bs
	Fn2465(m, a+912, a+640)
	b = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	bt = *(*int64)(unsafe.Add(b, uint32(a)+920))
	if bt == 1 {
		z = a + 912
		goto F
	}
	bu = *(*int64)(unsafe.Add(b, uint32(a)+920))
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = bu
	bv = *(*int64)(unsafe.Add(b, uint32(a)+912))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = bv
	Fn1523(m, a+3008, a+624)
	b = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	z = a + 3008
F:
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = 1
	c6 = *(*float64)(unsafe.Add(b, uint32(z)))
	*(*float64)(unsafe.Add(b, uint32(a)+896)) = base.F64_add(c6, float64(-1))
	if e&-129 != 67 {
		goto G
	}
	bw = *(*int64)(unsafe.Add(b, uint32(a)+944))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = bw
	bx = *(*int64)(unsafe.Add(b, uint32(a)+952))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = bx
	by = *(*int64)(unsafe.Add(b, uint32(a)+896))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = by
	bz = *(*int64)(unsafe.Add(b, uint32(a)+904))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = bz
	Fn1679(m, a+3008, a+576, a+560)
	b = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	bA = *(*int64)(unsafe.Add(b, uint32(a)+3016))
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = bA
	bB = *(*int64)(unsafe.Add(b, uint32(a)+3008))
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = bB
g:
	bQ = *(*int64)(unsafe.Add(b, uint32(a)+888))
	c9 = *(*float64)(unsafe.Add(b, uint32(a)+880))
	k = c9
	i = bQ
	goto e
z:
	an = float64(0)
	Q = 7
	if P == 0 {
		k = an
		i = Q
		goto e
	}
	bp = *(*int64)(unsafe.Add(b, uint32(a)+936))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = bp
	bq = *(*int64)(unsafe.Add(b, uint32(a)+928))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = bq
	aD = Fn3680(m, a+656)
	b = m.M
	if aD == 0 {
		k = an
		i = Q
		goto e
	}
	goto l
G:
	bK = *(*int64)(unsafe.Add(b, uint32(a)+944))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = bK
	bL = *(*int64)(unsafe.Add(b, uint32(a)+952))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = bL
	bM = *(*int64)(unsafe.Add(b, uint32(a)+896))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = bM
	bN = *(*int64)(unsafe.Add(b, uint32(a)+904))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = bN
	Fn2471(m, a+3008, a+608, a+592)
	b = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	bO = *(*int64)(unsafe.Add(b, uint32(a)+3016))
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = bO
	bP = *(*int64)(unsafe.Add(b, uint32(a)+3008))
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = bP
	goto g
E:
	R = 1
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = R
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = R
	aH = 0
	aI = *(*int32)(unsafe.Add(b, _consts[1]))
	c7 = *(*float64)(unsafe.Add(b, uint32(a)+944))
	aJ = *(*int32)(unsafe.Add(b, uint32(aI+base.I32_trunc_sat_f64_u(c7))))
	ao = base.F64_convert_i32_u(aJ)
	*(*float64)(unsafe.Add(b, uint32(a)+912)) = ao
	ap = float64(-1)
	l = base.F64_add(ao, ap)
	*(*float64)(unsafe.Add(b, uint32(a)+896)) = l
	if base.F64_gt(l, ap) == aH {
		goto r
	}
	if base.F64_lt(l, float64(4.294967296e+09)) == 0 {
		goto r
	}
	f = base.I32_trunc_sat_f64_u(l)
H:
	if 2147483646 < uint32(f) {
		goto s
	}
	if base.F64_ne(l, base.F64_convert_i32_u(f)) != 0 {
		goto s
	}
	B = *(*int32)(unsafe.Add(b, _consts[1]))
	c8 = *(*float64)(unsafe.Add(b, uint32(a)+944))
	C = base.I32_trunc_sat_f64_u(c8)
	o = B + C
	aK = *(*int32)(unsafe.Add(b, uint32(o)))
	if uint32(aK) <= uint32(f) {
		goto I
	}
	aL = *(*int32)(unsafe.Add(b, uint32(o)+8))
	if uint32(f) < uint32(aL) {
		goto J
	}
I:
	S = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3016)) = S
	*(*int64)(unsafe.Add(b, uint32(a)+3008)) = S
d:
	U = *(*int64)(unsafe.Add(b, uint32(a)+3016))
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = U
	bC = *(*int64)(unsafe.Add(b, uint32(a)+3008))
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = bC
	if base.I32_wrap_i64(U) != 0 {
		goto K
	}
	*(*float64)(unsafe.Add(b, uint32(a)+768)) = base.F64_convert_i32_u(C)
	V = 72
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = V
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = V
	bD = *(*int64)(unsafe.Add(b, uint32(a)+768))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = bD
	Fn2157(m, a+864, a+512, f)
	b = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
K:
	bE = *(*int64)(unsafe.Add(b, uint32(a)+872))
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = bE
	bF = *(*int64)(unsafe.Add(b, uint32(a)+864))
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = bF
	goto g
r:
	if base.F64_gt(l, float64(0)) != 0 {
		goto L
	}
	A = 0
M:
	f = A
	goto H
L:
	A = -1
	goto M
s:
	bG = *(*int64)(unsafe.Add(b, uint32(a)+952))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = bG
	bH = *(*int64)(unsafe.Add(b, uint32(a)+944))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = bH
	bI = *(*int64)(unsafe.Add(b, uint32(a)+896))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = bI
	bJ = *(*int64)(unsafe.Add(b, uint32(a)+904))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = bJ
	Fn2471(m, a+880, a+544, a+528)
	b = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto g
J:
	aM = *(*int32)(unsafe.Add(b, uint32(o)+4))
	h = *(*int64)(unsafe.Add(b, uint32(B+aM+f<<3)))
	if h == 0 {
		T = 0
		*(*int64)(unsafe.Add(b, uint32(a)+3016)) = T
		*(*int64)(unsafe.Add(b, uint32(a)+3008)) = T
		goto d
	}
	if !(18444492273895866367 < uint64(h)) {
		*(*int64)(unsafe.Add(b, uint32(a)+3016)) = 1
		*(*int64)(unsafe.Add(b, uint32(a)+3008)) = h
		goto d
	}
	if h&4398046511104 != 0 {
		D = a + 3008
		*(*int64)(unsafe.Add(b, uint32(D)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(D))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
		goto d
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3016)) = int64(uint64(h)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+3008)) = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto d
A:
	bR = *(*int64)(unsafe.Add(b, uint32(a)+944))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = bR
	bS = *(*int64)(unsafe.Add(b, uint32(a)+952))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = bS
	Fn2465(m, a+3008, a+496)
	b = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	bT = *(*int64)(unsafe.Add(b, uint32(a)+3016))
	db = *(*float64)(unsafe.Add(b, uint32(a)+3008))
	t = bT
	y = db
	goto B
o:
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+912)) = d
	if e != 72 {
		goto N
	}
	if base.F64_gt(d, float64(-1)) == 0 {
		goto t
	}
	if base.F64_lt(d, float64(4.294967296e+09)) == 0 {
		goto t
	}
	g = base.I32_trunc_sat_f64_u(d)
O:
	if 2147483646 < uint32(g) {
		goto u
	}
	if base.F64_ne(d, base.F64_convert_i32_u(g)) != 0 {
		goto u
	}
	dd = *(*float64)(unsafe.Add(b, uint32(a)+944))
	H = base.I32_trunc_sat_f64_u(dd)
	s = p + H
	aV = *(*int32)(unsafe.Add(b, uint32(s)))
	if uint32(aV) <= uint32(g) {
		goto h
	}
	aW = *(*int32)(unsafe.Add(b, uint32(s)+8))
	if uint32(aW) <= uint32(g) {
		goto h
	}
	aX = *(*int32)(unsafe.Add(b, uint32(s)+4))
	j = *(*int64)(unsafe.Add(b, uint32(p+aX+g<<3)))
	if j == 0 {
		goto h
	}
	if 18444492273895866367 < uint64(j) {
		goto P
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3016)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+3008)) = j
i:
	Y = *(*int64)(unsafe.Add(b, uint32(a)+3016))
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = Y
	cf = *(*int64)(unsafe.Add(b, uint32(a)+3008))
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = cf
	if base.I32_wrap_i64(Y) != 0 {
		goto Q
	}
	*(*float64)(unsafe.Add(b, uint32(a)+752)) = base.F64_convert_i32_u(H)
	Z = 72
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = Z
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = Z
	cg = *(*int64)(unsafe.Add(b, uint32(a)+752))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = cg
	Fn2157(m, a+3008, a+352, g)
	b = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	ch = *(*int64)(unsafe.Add(b, uint32(a)+3016))
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = ch
	ci = *(*int64)(unsafe.Add(b, uint32(a)+3008))
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = ci
Q:
	cj = *(*int64)(unsafe.Add(b, uint32(a)+888))
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = cj
	ck = *(*int64)(unsafe.Add(b, uint32(a)+880))
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = ck
j:
	aa = *(*int64)(unsafe.Add(b, uint32(a)+904))
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = aa
	ab = *(*int64)(unsafe.Add(b, uint32(a)+896))
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = ab
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = ab
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = aa
	Fn3806(m, a+3008, a+336, 171096, 1273976)
	b = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	ac = *(*int64)(unsafe.Add(b, uint32(a)+3016))
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = ac
	ad = *(*int64)(unsafe.Add(b, uint32(a)+3008))
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = ad
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = ad
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = ac
	Fn3806(m, a+3008, a+320, 99472, 1274048)
	b = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(b, uint32(a)+3016))
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = u
	cl = *(*int64)(unsafe.Add(b, uint32(a)+3008))
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = cl
	ar = *(*float64)(unsafe.Add(b, uint32(a)+896))
	if u != 1 {
		goto R
	}
	if W != 1 {
		goto c
	}
	if base.F64_ne(ar, aq) != 0 {
		goto c
	}
v:
	cq = *(*int64)(unsafe.Add(b, uint32(a)+840))
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = cq
	cr = *(*int64)(unsafe.Add(b, uint32(a)+832))
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = cr
	d = base.F64_add(d, float64(1))
	goto m
n:
	bV = *(*int64)(unsafe.Add(b, uint32(a)+936))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = bV
	bW = *(*int64)(unsafe.Add(b, uint32(a)+928))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = bW
	bX = *(*int64)(unsafe.Add(b, uint32(a)+3008))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = bX
	bY = *(*int64)(unsafe.Add(b, uint32(a)+3016))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = bY
	aT = Fn3800(m, a+480, a+464)
	b = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if aT != -1 {
		goto b
	}
	goto o
h:
	X = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3016)) = X
	*(*int64)(unsafe.Add(b, uint32(a)+3008)) = X
	goto i
N:
	if e&q != r {
		goto S
	}
	b3 = *(*int64)(unsafe.Add(b, uint32(a)+944))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = b3
	b4 = *(*int64)(unsafe.Add(b, uint32(a)+952))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = b4
	b5 = *(*int64)(unsafe.Add(b, uint32(a)+912))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = b5
	b6 = *(*int64)(unsafe.Add(b, uint32(a)+920))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = b6
	Fn1679(m, a+3008, a+416, a+400)
	b = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	b7 = *(*int64)(unsafe.Add(b, uint32(a)+3016))
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = b7
	b8 = *(*int64)(unsafe.Add(b, uint32(a)+3008))
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = b8
	goto j
t:
	if base.F64_gt(d, float64(0)) != 0 {
		goto T
	}
	G = 0
U:
	g = G
	goto O
T:
	G = -1
	goto U
u:
	bZ = *(*int64)(unsafe.Add(b, uint32(a)+952))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = bZ
	b0 = *(*int64)(unsafe.Add(b, uint32(a)+944))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = b0
	b1 = *(*int64)(unsafe.Add(b, uint32(a)+912))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = b1
	b2 = *(*int64)(unsafe.Add(b, uint32(a)+920))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = b2
	Fn2471(m, a+896, a+384, a+368)
	b = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	goto j
P:
	if j&4398046511104 != 0 {
		I = a + 3008
		*(*int64)(unsafe.Add(b, uint32(I)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(I))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(j)), float64(2.251799813685248e+15))
		goto i
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3016)) = int64(uint64(j)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+3008)) = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	goto i
S:
	b9 = *(*int64)(unsafe.Add(b, uint32(a)+944))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = b9
	ca = *(*int64)(unsafe.Add(b, uint32(a)+952))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = ca
	cb = *(*int64)(unsafe.Add(b, uint32(a)+912))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = cb
	cc = *(*int64)(unsafe.Add(b, uint32(a)+920))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = cc
	Fn2471(m, a+3008, a+448, a+432)
	b = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	cd = *(*int64)(unsafe.Add(b, uint32(a)+3016))
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = cd
	ce = *(*int64)(unsafe.Add(b, uint32(a)+3008))
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = ce
	goto j
c:
	*(*int64)(unsafe.Add(b, uint32(a)+3016)) = i
	*(*float64)(unsafe.Add(b, uint32(a)+3008)) = k
	as = *(*float64)(unsafe.Add(b, uint32(a)+848))
	ae = *(*int64)(unsafe.Add(b, uint32(a)+856))
	if ae != 1 {
		goto V
	}
	if i != 1 {
		goto b
	}
	if base.F64_ne(as, k) != 0 {
		goto b
	}
w:
	d = base.F64_add(d, float64(1))
	goto m
R:
	J = base.I32_wrap_i64(u)
	if J&-129 != 67 {
		goto W
	}
	if F&q == r {
		goto X
	}
W:
	if J != F {
		goto c
	}
	if base.I32_trunc_sat_f64_u(ar) == base.I32_trunc_sat_f64_u(aq) {
		goto v
	}
	goto c
X:
	cm = *(*int64)(unsafe.Add(b, uint32(a)+904))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = cm
	cn = *(*int64)(unsafe.Add(b, uint32(a)+896))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = cn
	co = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = co
	cp = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = cp
	a4 = Fn3787(m, a+304, a+288)
	b = m.M
	if a4 == 0 {
		goto c
	}
	goto v
V:
	K = base.I32_wrap_i64(ae)
	if K&-129 != 67 {
		goto Y
	}
	if E&q == r {
		goto Z
	}
Y:
	if K != E {
		goto b
	}
	if base.I32_trunc_sat_f64_u(as) != base.I32_trunc_sat_f64_u(k) {
		goto b
	}
	goto w
Z:
	cs = *(*int64)(unsafe.Add(b, uint32(a)+856))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = cs
	ct = *(*int64)(unsafe.Add(b, uint32(a)+848))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = ct
	cu = *(*int64)(unsafe.Add(b, uint32(a)+3008))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = cu
	cv = *(*int64)(unsafe.Add(b, uint32(a)+3016))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = cv
	a5 = Fn3787(m, a+272, a+256)
	b = m.M
	if a5 == 0 {
		goto b
	}
	goto w
f:
	cy = *(*int64)(unsafe.Add(b, uint32(a)+848))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = cy
	cz = *(*int64)(unsafe.Add(b, uint32(a)+856))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = cz
	Fn3806(m, a+3008, a+224, 149176, 1274120)
	b = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	de = *(*float64)(unsafe.Add(b, uint32(a)+3008))
	*(*float64)(unsafe.Add(b, uint32(a)+912)) = de
	ag = *(*int64)(unsafe.Add(b, uint32(a)+3016))
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = ag
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = ag
	cA = *(*int64)(unsafe.Add(b, uint32(a)+912))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = cA
	Fn3806(m, a+3008, a+208, 162664, 1274192)
	b = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	ah = *(*int64)(unsafe.Add(b, uint32(a)+3016))
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = ah
	ai = *(*int64)(unsafe.Add(b, uint32(a)+3008))
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = ai
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = ai
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = ah
	cB = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	cC = *(*int64)(unsafe.Add(b, uint32(l1)))
	cD = *(*int64)(unsafe.Add(b, uint32(a)+848))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = cD
	cE = *(*int64)(unsafe.Add(b, uint32(a)+856))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = cE
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = cC
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = cB
	Fn3806(m, a+816, a+192, 161648, 1274264)
	b = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	cF = *(*int64)(unsafe.Add(b, uint32(a)+912))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = cF
	cG = *(*int64)(unsafe.Add(b, uint32(a)+904))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = cG
	cH = *(*int64)(unsafe.Add(b, uint32(a)+896))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = cH
	cI = *(*int64)(unsafe.Add(b, uint32(a)+920))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = cI
	cJ = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	cK = *(*int64)(unsafe.Add(b, uint32(l1)))
	cL = *(*int64)(unsafe.Add(b, uint32(a)+824))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = cL
	cM = *(*int64)(unsafe.Add(b, uint32(a)+816))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = cM
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = cK
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = cJ
	Fn2469(m, a+3008, a+176, a+160, a+144, a+128)
	b = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	goto D
C:
	if af == 0 {
		goto p
	}
	cw = *(*int64)(unsafe.Add(b, uint32(a)+856))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = cw
	cx = *(*int64)(unsafe.Add(b, uint32(a)+848))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = cx
	a6 = Fn3680(m, a+240)
	b = m.M
	if a6 == 0 {
		goto p
	}
	goto f
	goto f
}
func Fn386(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var a3, b, a4, a5, a6, a7, d, Z, aa, I, w, a8, a9, ba, bb, s int32
	var bc, ab, x, ac, J, l, bd, ad, ae, be, bf, bg, bh, af, K, ag int32
	var bi, bj, bk, ah, bl, bm, ai, e, aj, bn, bo, ak, al, L, y, bp int32
	var bq, br, t, z, am, bs, bt, bu, an, bv, bw, ao, f, ap, bx, by int32
	var bz, bA, bB, aq, ar, N, A, bC, bD, bE, u, B, as, bF, bG, bH int32
	var bI, bJ, bK, at, n, au, bL, bM, bN, av, o, bO, aw, bP, bQ, ax int32
	var ay, O, C, bR, bS, bT, v, D, az, aA, bU, bV, aB, p, bW, aC int32
	var bX, bY, bZ int32
	var c, b0, b1, b2, aD, b3, b4, E, F, g, aE, b5, b6, b7, b8, b9 int64
	var ca, P, cb, cc, Q, cd, ce, cf, aF, cg, ch, ci, cj, aG, ck, cl int64
	var cm, cn, co, cp, R, aH, cq, cr, cs, ct, cu, cv, cw, aI, cx, cy int64
	var cz, cA, cB, S, cC, cD, cE, cF, cG, cH, cI, T, aJ, cJ, cK, cL int64
	var cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX, aK, cY, cZ, c0 int64
	var c1, c2, aL, aM, c3, c4, c5, c6, q, U, i, c7, c8, c9, da, db int64
	var dc, dd, de, df, aN, dg, dh, di, dj, dk, dl, dm, dn, do, dp, dq int64
	var dr, aO, ds, dt, du, dv, dw, aP, dx, dy, dz, dA, dB, dC, aQ, dD int64
	var dE, dF, dG, dH, dI, dJ, dK, dL, aR int64
	var dM, V, aS, dN, dO, G, H, h, aT, W, X, Y, aU, aV, j, aW float64
	var aX, aY, aZ, dP, a0, a1, a2, dQ, r, k, dR, dS, dT, dU, dV, dW float64
	var dX, dY, dZ float64
	_ = bd
	a3 = m.G0
	b = a3 - 5152
	m.G0 = b
	if 33030144 <= uint32(b+1024) {
		goto h
	}
	a4 = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(a4-(b+1024)) < 131073 {
		goto h
	}
	Fn1427(m, b+1024)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
h:
	c = 0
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
	b0 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = b1
	Fn3806(m, b+3104, b+720, 135496, 1202768)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = b2
	dM = *(*float64)(unsafe.Add(a, uint32(b)+3104))
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = dM
	a7 = 0
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	Z = int32(*(*uint8)(unsafe.Add(a, _consts[40])))
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(Z<<1)+uint32(_consts[30]))))
	I = Z * 12
	w = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[31])))
	a8 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[32])))
	if uint32(a8) <= uint32(w) {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[31]))) = w + aa
	a9 = *(*int32)(unsafe.Add(a, _consts[33]))
	ba = 72
	*(*uint8)(unsafe.Add(a, uint32(a9+int32(uint32(w)>>4)))) = uint8(ba)
	s = w
q:
	bc = 0
	ab = *(*int32)(unsafe.Add(a, _consts[1]))
	x = ab + s
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = bc
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = 4
	ac = s + 16
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(x))) = a7
	base.MemoryFill(m, ab+ac, int32(0), int32(32))
	J = d + s
	*(*int32)(unsafe.Add(a, uint32(J))) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = 72
	V = base.F64_convert_i32_u(s)
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = V
	l = int32(*(*uint8)(unsafe.Add(a, _consts[36])))
	aS = *(*float64)(unsafe.Add(a, uint32(l4)))
	aD = int64(*(*uint32)(unsafe.Add(a, uint32(l4)+8)))
	if aD != 7 {
		goto r
	}
	if base.I32_trunc_sat_f64_u(aS) == 0 {
		goto s
	}
r:
	b3 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	dN = *(*float64)(unsafe.Add(a, uint32(l4)))
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+984))
	dO = *(*float64)(unsafe.Add(a, uint32(b)+976))
	bd = base.B2i32(33030144 <= uint32(b+3104))
	G = aS
	E = aD
	F = b3
	H = dN
	g = b4
	h = dO
i:
	aE = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	aT = *(*float64)(unsafe.Add(a, uint32(l5)))
	if F != 1 {
		goto t
	}
	if aE != 1 {
		goto e
	}
	if base.F64_ne(H, aT) != 0 {
		goto e
	}
	i = g
	k = h
b:
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = k
s:
	bH = *(*int32)(unsafe.Add(a, uint32(J)))
	if bH == 0 {
		goto f
	}
	bI = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bI != 72 {
		goto u
	}
	dR = *(*float64)(unsafe.Add(a, uint32(l2)))
	bJ = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(dR))+12))
	if bJ == 0 {
		goto v
	}
	c7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = c8
	Fn3806(m, b+3104, b+160, 88560, 1203200)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = c9
	dS = *(*float64)(unsafe.Add(a, uint32(b)+3104))
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = dS
	da = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = dd
	at = 2
	Fn1511(m, b+912, at)
	a = m.M
	dT = *(*float64)(unsafe.Add(a, uint32(b)+912))
	n = d + base.I32_trunc_sat_f64_u(dT)
	dU = *(*float64)(unsafe.Add(a, uint32(b)+944))
	*(*float64)(unsafe.Add(a, uint32(n)+24)) = dU
	de = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*uint8)(unsafe.Add(a, uint32(n)+16)) = uint8(de)
	dV = *(*float64)(unsafe.Add(a, uint32(b)+928))
	*(*float64)(unsafe.Add(a, uint32(n)+32)) = dV
	df = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*uint8)(unsafe.Add(a, uint32(n)+17)) = uint8(df)
	*(*uint16)(unsafe.Add(a, uint32(n))) = uint16(at)
	au = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[41])))
	if au != 0 {
		goto w
	}
	bL = Fn3774(m, 157016)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = base.F64_convert_i32_u(bL)
	aN = 72
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aN
	dg = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = di
	Fn2020(m, b+3104, b+144, 1065536, b+128)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
x:
	dj = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	dm = *(*int64)(unsafe.Add(a, uint32(l2)))
	dn = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = do
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dm
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dl
	Fn2464(m, b+3104, b+112, b+96, b+80)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
f:
	aR = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aR
	*(*int64)(unsafe.Add(a, uint32(l0))) = aR
	m.G0 = b + 5152
	return
a:
	return
p:
	bb = Fn3696(m, aa, 72)
	a = m.M
	s = bb
	goto q
y:
	i = U
	k = j
	goto b
e:
	b9 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = ca
	Fn3806(m, b+3104, b+672, 147936, 1202840)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	W = *(*float64)(unsafe.Add(a, uint32(b)+3104))
	P = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	cb = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = cc
	Fn3806(m, b+3104, b+656, 147208, 1202912)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	Q = int64(*(*uint32)(unsafe.Add(a, uint32(b)+3112)))
	X = *(*float64)(unsafe.Add(a, uint32(b)+3104))
	cd = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = ce
	Fn3806(m, b+3104, b+640, 86328, 1202984)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	cf = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	Y = *(*float64)(unsafe.Add(a, uint32(b)+3104))
	af = base.I32_trunc_sat_f64_u(W)
	K = base.I32_wrap_i64(P)
	if K != 7 {
		goto z
	}
	if af == 0 {
		goto c
	}
z:
	*(*float64)(unsafe.Add(a, uint32(b)+3104)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = P
	aF = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	aU = *(*float64)(unsafe.Add(a, uint32(l5)))
	if P != 1 {
		goto A
	}
	if aF != 1 {
		goto c
	}
	if base.F64_ne(W, aU) != 0 {
		goto c
	}
	i = g
	k = h
	goto b
t:
	ad = base.I32_wrap_i64(aE)
	ae = base.I32_wrap_i64(F)
	if ae&-129 != 67 {
		goto B
	}
	if ad&-129 == 67 {
		goto C
	}
B:
	if ae != ad {
		goto e
	}
	if base.I32_trunc_sat_f64_u(H) != base.I32_trunc_sat_f64_u(aT) {
		goto e
	}
	i = g
	k = h
	goto b
C:
	b5 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = b8
	be = Fn3787(m, b+704, b+688)
	a = m.M
	if be != 0 {
		i = g
		k = h
		goto b
	}
	goto e
c:
	aV = float64(1)
	if cf != 1 {
		j = aV
		goto j
	}
	if base.F64_ne(Y, float64(5))&base.F64_ne(Y, float64(26))&base.F64_ne(Y, float64(27)) != 0 {
		j = aV
		goto j
	}
	j = base.F64_convert_i32_u(base.B2i32(Q == 7) & base.B2i32(base.I32_trunc_sat_f64_u(X) == 0))
j:
	aW = float64(0)
	if base.F64_gt(j, aW)|base.F64_lt(j, aW) != 0 {
		goto d
	}
	aG = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	if 1 < uint64(aG+-1) {
		goto D
	}
	aX = *(*float64)(unsafe.Add(a, uint32(l6)))
	aY = float64(0)
	if base.F64_gt(aX, aY)|base.F64_lt(aX, aY) == 1 {
		goto k
	}
l:
	S = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = S
	cC = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = cC
	if 1 < uint64(S+-1) {
		goto E
	}
	a0 = *(*float64)(unsafe.Add(a, uint32(l6)))
	a1 = float64(0)
	if base.F64_gt(a0, a1)|base.F64_lt(a0, a1) != 1 {
		goto g
	}
d:
	c5 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = c6
	Fn3806(m, b+3104, b+272, 5712, 1203128)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	r = *(*float64)(unsafe.Add(a, uint32(b)+3104))
	q = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = q
	*(*float64)(unsafe.Add(a, uint32(l4))) = r
	U = 2
	if base.I32_wrap_i64(q) != 7 {
		G = r
		E = q
		F = q
		H = r
		g = U
		h = j
		goto i
	}
	if base.I32_trunc_sat_f64_u(r) != 0 {
		G = r
		E = q
		F = q
		H = r
		g = U
		h = j
		goto i
	}
	goto y
A:
	ag = base.I32_wrap_i64(aF)
	if K&-129 != 67 {
		goto F
	}
	if ag&-129 == 67 {
		goto G
	}
F:
	if K != ag {
		goto c
	}
	if af != base.I32_trunc_sat_f64_u(aU) {
		goto c
	}
	i = g
	k = h
	goto b
G:
	cg = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = cj
	bi = Fn3787(m, b+624, b+608)
	a = m.M
	if bi != 0 {
		i = g
		k = h
		goto b
	}
	goto c
k:
	cm = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = cp
	Fn788(m, b+3104, l1, b+576, b+560)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	if R != 0 {
		goto H
	}
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = 0
	goto d
D:
	if aG == 0 {
		goto l
	}
	ck = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = cl
	bj = Fn3680(m, b+592)
	a = m.M
	if bj == 0 {
		goto l
	}
	goto k
H:
	aZ = *(*float64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = 2
	ah = base.B2i32(R != 7) | base.B2i32(base.I32_trunc_sat_f64_u(aZ) != 0)
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = base.F64_convert_i32_u(ah)
	if ah != 1 {
		goto d
	}
	if 33030144 <= uint32(b+3104) {
		goto m
	}
	bl = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(bl-(b+3104)) < 131073 {
		goto m
	}
	Fn1427(m, b+3104)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
m:
	ai = 3
	Fn1511(m, b+832, ai)
	a = m.M
	dP = *(*float64)(unsafe.Add(a, uint32(b)+832))
	e = d + base.I32_trunc_sat_f64_u(dP)
	*(*uint8)(unsafe.Add(a, uint32(e)+17)) = uint8(R)
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(E)
	*(*uint8)(unsafe.Add(a, uint32(e)+18)) = uint8(Q)
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = G
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = aZ
	*(*float64)(unsafe.Add(a, uint32(e)+40)) = X
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(ai)
	aj = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[42])))
	if aj != 0 {
		goto I
	}
	bn = Fn3774(m, 156664)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+3088)) = base.F64_convert_i32_u(bn)
	aH = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aH
	cq = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = cs
	Fn2020(m, b+3072, b+544, 1065320, b+528)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
J:
	ct = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = cu
	ak = 72
	al = int32(*(*uint16)(unsafe.Add(a, uint32(l<<1)+uint32(_consts[30]))))
	L = l * 12
	y = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[31])))
	bp = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[32])))
	if uint32(bp) <= uint32(y) {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[31]))) = y + al
	bq = *(*int32)(unsafe.Add(a, _consts[33]))
	*(*uint8)(unsafe.Add(a, uint32(bq+int32(uint32(y)>>4)))) = uint8(ak)
	t = y
L:
	z = d + t
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = t + 16
	am = 0
	*(*int32)(unsafe.Add(a, uint32(z))) = am
	cv = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = cw
	Fn3768(m, t, am, b+512)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = base.F64_convert_i32_u(t)
	aI = 72
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aI
	cx = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = cz
	Fn1937(m, b+928, b+496, b+480)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	cA = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = cB
	goto d
I:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(aj)
	goto J
K:
	br = Fn3696(m, al, ak)
	a = m.M
	t = br
	goto L
g:
	cF = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = cI
	Fn788(m, b+3104, l1, b+448, b+432)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	if T != 0 {
		goto M
	}
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = 0
n:
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = c4
	goto d
E:
	if S == 0 {
		goto g
	}
	cD = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = cE
	bt = Fn3680(m, b+464)
	a = m.M
	if bt != 0 {
		goto d
	}
	goto g
M:
	a2 = *(*float64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = 2
	an = base.B2i32(T != 7) | base.B2i32(base.I32_trunc_sat_f64_u(a2) != 0)
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = base.F64_convert_i32_u(an)
	if an != 1 {
		goto n
	}
	if 33030144 <= uint32(b+3104) {
		goto o
	}
	bv = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(bv-(b+3104)) < 131073 {
		goto o
	}
	Fn1427(m, b+3104)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
o:
	ao = 3
	Fn1511(m, b+832, ao)
	a = m.M
	dQ = *(*float64)(unsafe.Add(a, uint32(b)+832))
	f = d + base.I32_trunc_sat_f64_u(dQ)
	*(*uint8)(unsafe.Add(a, uint32(f)+17)) = uint8(T)
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(E)
	*(*uint8)(unsafe.Add(a, uint32(f)+18)) = uint8(Q)
	*(*float64)(unsafe.Add(a, uint32(f)+24)) = G
	*(*float64)(unsafe.Add(a, uint32(f)+32)) = a2
	*(*float64)(unsafe.Add(a, uint32(f)+40)) = X
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(ao)
	ap = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[42])))
	if ap != 0 {
		goto N
	}
	bx = Fn3774(m, 156664)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+3088)) = base.F64_convert_i32_u(bx)
	aJ = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aJ
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cL
	Fn2020(m, b+3072, b+416, 1065320, b+400)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
O:
	cM = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = cN
	bz = *(*int32)(unsafe.Add(a, uint32(J)+12))
	if bz == 0 {
		goto P
	}
	cO = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cP
	Fn3806(m, b+880, b+384, 88560, 1203056)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cV
	Fn2464(m, b+896, b+368, b+352, b+336)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
Q:
	aL = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = aL
	goto n
N:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(ap)
	goto O
P:
	aq = 72
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(l<<1)+uint32(_consts[30]))))
	N = l * 12
	A = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[31])))
	bC = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[32])))
	if uint32(bC) <= uint32(A) {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[31]))) = A + ar
	bD = *(*int32)(unsafe.Add(a, _consts[33]))
	*(*uint8)(unsafe.Add(a, uint32(bD+int32(uint32(A)>>4)))) = uint8(aq)
	u = A
S:
	B = d + u
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = u + 16
	as = 0
	*(*int32)(unsafe.Add(a, uint32(B))) = as
	cW = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cX
	Fn3768(m, u, as, b+320)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_u(u)
	aK = 72
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aK
	cY = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c0
	Fn1774(m, b+3104, b+304, b+288)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = c2
	goto Q
R:
	bE = Fn3696(m, ar, aq)
	a = m.M
	u = bE
	goto S
u:
	dA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = dB
	Fn3806(m, b+864, b+256, 88560, 1676168)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	dY = *(*float64)(unsafe.Add(a, uint32(l3)))
	dC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	aB = 2
	Fn1511(m, b+848, aB)
	a = m.M
	dZ = *(*float64)(unsafe.Add(a, uint32(b)+848))
	p = d + base.I32_trunc_sat_f64_u(dZ)
	*(*uint8)(unsafe.Add(a, uint32(p)+16)) = uint8(dC)
	bW = 72
	*(*uint8)(unsafe.Add(a, uint32(p)+17)) = uint8(bW)
	*(*float64)(unsafe.Add(a, uint32(p)+32)) = V
	*(*float64)(unsafe.Add(a, uint32(p)+24)) = dY
	*(*uint16)(unsafe.Add(a, uint32(p))) = uint16(aB)
	aC = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[43])))
	if aC != 0 {
		goto T
	}
	bX = Fn3774(m, 229272)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = base.F64_convert_i32_u(bX)
	aQ = 72
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aQ
	dD = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = dF
	Fn2020(m, b+3104, b+240, 1203272, b+224)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
U:
	dG = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	dJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	dK = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = dL
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = dJ
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = dI
	Fn2464(m, b+3104, b+208, b+192, b+176)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	goto f
v:
	dp = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = dq
	av = 2
	Fn1511(m, b+960, av)
	a = m.M
	dW = *(*float64)(unsafe.Add(a, uint32(b)+960))
	o = d + base.I32_trunc_sat_f64_u(dW)
	dr = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*uint8)(unsafe.Add(a, uint32(o)+16)) = uint8(dr)
	bO = 72
	*(*uint8)(unsafe.Add(a, uint32(o)+17)) = uint8(bO)
	dX = *(*float64)(unsafe.Add(a, uint32(b)+976))
	*(*float64)(unsafe.Add(a, uint32(o)+24)) = dX
	*(*float64)(unsafe.Add(a, uint32(o)+32)) = V
	*(*uint16)(unsafe.Add(a, uint32(o))) = uint16(av)
	aw = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[44])))
	if aw != 0 {
		goto V
	}
	bP = Fn3774(m, 157048)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = base.F64_convert_i32_u(bP)
	aO = 72
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aO
	ds = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = du
	Fn2020(m, b+3104, b+64, 1065608, b+48)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
W:
	ax = 72
	ay = int32(*(*uint16)(unsafe.Add(a, uint32(l<<1)+uint32(_consts[30]))))
	O = l * 12
	C = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[31])))
	bR = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[32])))
	if uint32(bR) <= uint32(C) {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[31]))) = C + ay
	bS = *(*int32)(unsafe.Add(a, _consts[33]))
	*(*uint8)(unsafe.Add(a, uint32(bS+int32(uint32(C)>>4)))) = uint8(ax)
	v = C
Y:
	D = d + v
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = 2
	az = 16
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = v + az
	aA = 0
	*(*int32)(unsafe.Add(a, uint32(D))) = aA
	dv = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dw
	Fn3768(m, v, aA, b+32)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D))) = 1
	aP = 72
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = aP
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = base.F64_convert_i32_u(v)
	dx = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	dy = *(*int64)(unsafe.Add(a, uint32(l2)))
	dz = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b))) = dz
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dy
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dx
	Fn1774(m, b+3104, b+az, b)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	goto f
w:
	*(*uint16)(unsafe.Add(a, uint32(n)+6)) = uint16(au)
	goto x
V:
	*(*uint16)(unsafe.Add(a, uint32(o)+6)) = uint16(aw)
	goto W
X:
	bT = Fn3696(m, ay, ax)
	a = m.M
	v = bT
	goto Y
T:
	*(*uint16)(unsafe.Add(a, uint32(p)+6)) = uint16(aC)
	goto U
}
func Fn1020(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var aB, b, aC, aD, aE, F, G, l, g, aF, aG, aH, aI, d, aJ, h int32
	var H, I, aK, J, aL, K, L, aM, e, aN, N, aO, O, aP, aQ, aR int32
	var aS, aT, aU, aV, aW, aX, aY, P, aZ, Q, a0, a1, a2, a3, R, a4 int32
	var S, T, a5, U, a6, V, a7, W, a8, a9, ba, bb, bc, bd, be, X int32
	var bf, bg, bh, bi, Y, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, n int32
	var o, p, bt, bu, bv, bw, bx, by, bz, bA int32
	var c, Z, q, bB, bC, bD, aa, bE, bF, r, bG, ab, ac, bH, bI, bJ int64
	var bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, i, ad, ae int64
	var af, bX, bY, bZ, b0, b1, b2, b3, s, t, j, k, b4, b5, b6, b7 int64
	var b8, b9, ca, cb, cc, cd, ce, cf, cg, ch, ci, cj, ck, cl, f, ag int64
	var cm, cn, u, ah, ai, co, cp, cq, cr, cs, ct, cu, aj, ak, al, cv int64
	var cw, cx, cy, cz, cA, cB, cC, cD, cE, cF, cG, am, cH, cI, cJ, v int64
	var an, cK, cL, w, x, y, z, ao, ap, cM, cN, cO, cP, cQ, cR, aq int64
	var ar, cS, cT, A, cU, cV, cW, cX, cY, B, C, D, E, as, at, cZ int64
	var c0, c1, c2, c3, c4, c5, c6, c7, c8, c9, da, db, dc, dd, de, df int64
	var dg, au, av, dh, di int64
	var dj, dk, dl, aw, dm, ax, dn, do, dp, ay, az, aA, dq float64
	aB = m.G0
	b = aB - 3312
	m.G0 = b
	if 33030144 <= uint32(b+1264) {
		goto e
	}
	aC = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aC-(b+1264)) < 131073 {
		goto e
	}
	Fn1427(m, b+1264)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
e:
	c = 0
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
	aE = *(*int32)(unsafe.Add(a, _consts[1]))
	F = int32(*(*uint8)(unsafe.Add(a, _consts[45])))
	G = int32(*(*uint16)(unsafe.Add(a, uint32(F<<1)+uint32(_consts[30]))))
	l = F * 12
	g = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[31])))
	aF = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[32])))
	if uint32(aF) <= uint32(g) {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[31]))) = g + G
	aG = *(*int32)(unsafe.Add(a, _consts[33]))
	aH = 37
	*(*uint8)(unsafe.Add(a, uint32(aG+int32(uint32(g)>>4)))) = uint8(aH)
	d = g
m:
	aJ = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(aJ+d))) = l1
	h = d + 32
	H = 0
n:
	I = 0
	aK = *(*int32)(unsafe.Add(a, _consts[1]))
	J = aK + h
	*(*uint8)(unsafe.Add(a, uint32(J+-16))) = uint8(I)
	Z = 0
	*(*int64)(unsafe.Add(a, uint32(J+-24))) = Z
	aL = *(*int32)(unsafe.Add(a, _consts[1]))
	K = aL + h
	*(*uint8)(unsafe.Add(a, uint32(K))) = uint8(I)
	*(*int64)(unsafe.Add(a, uint32(K+-8))) = Z
	L = H + 2
	if 4 != L {
		h = h + 32
		H = L
		goto n
	}
	aM = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(aM+d)+4)) = 4
	e = aE + d
	dj = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*float64)(unsafe.Add(a, uint32(e)+40)) = dj
	q = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*uint8)(unsafe.Add(a, uint32(e)+48)) = uint8(q)
	if uint32(base.I32_wrap_i64(q)) < 3 {
		goto o
	}
	Fn3723(m, d)
	a = m.M
o:
	bB = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = bC
	Fn3806(m, b+1248, b+896, 92240, 1109672)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	bD = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	if bD != 1 {
		goto c
	}
	dk = *(*float64)(unsafe.Add(a, uint32(b)+1248))
	if base.F64_ne(dk, float64(-1)) != 0 {
		goto c
	}
	N = 7
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(N)
	aa = 0
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = aa
	Fn3723(m, d)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(e)+32)) = uint8(N)
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = aa
	Fn3723(m, d)
	a = m.M
	bE = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = bF
	Fn3806(m, b+1216, b+880, 92304, 1109744)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = r
	bG = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = bG
	if r != 0 {
		goto p
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = 0
f:
	b2 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = b3
	Fn3806(m, b+1024, b+656, 92256, 1110176)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = t
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = s
	Fn2475(m, b+1072, b+640, b+624)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	aw = *(*float64)(unsafe.Add(a, uint32(b)+1072))
	*(*float64)(unsafe.Add(a, uint32(e)+56)) = aw
	k = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*uint8)(unsafe.Add(a, uint32(e)+64)) = uint8(k)
	R = base.I32_wrap_i64(k)
	if uint32(R) < 3 {
		goto q
	}
	Fn3723(m, d)
	a = m.M
r:
	if k != 7 {
		goto s
	}
	if base.I32_trunc_sat_f64_u(aw) == 0 {
		goto g
	}
s:
	a4 = 0
	S = *(*int32)(unsafe.Add(a, _consts[37]))
	T = Fn3674(m, a4, 6)
	a = m.M
	a5 = *(*int32)(unsafe.Add(a, _consts[1]))
	U = T + a5
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(U))) = S + 43
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1216)) = base.F64_convert_i32_u(T)
	a6 = 0
	V = Fn3674(m, a6, 6)
	a = m.M
	a7 = *(*int32)(unsafe.Add(a, _consts[1]))
	W = V + a7
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(W))) = S + 44
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1200)) = base.F64_convert_i32_u(V)
	if R != 32 {
		goto t
	}
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = b9
	Fn1899(m, b+1184, b+528, b+512, b+496)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
u:
	ck = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = cl
	Fn3806(m, b+1024, b+480, 92304, 1112552)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	f = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = f
	ag = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = ag
	if f == 0 {
		goto d
	}
	if f != 7 {
		goto v
	}
	dm = *(*float64)(unsafe.Add(a, uint32(b)+1232))
	if base.I32_trunc_sat_f64_u(dm) == 0 {
		goto d
	}
v:
	cm = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = cn
	Fn3806(m, b+1024, b+464, 84520, 1112624)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = u
	ah = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = 2
	ai = u & 4294967167
	if ai == 67 {
		goto w
	}
	ax = float64(0)
x:
	*(*float64)(unsafe.Add(a, uint32(b)+1216)) = ax
	if ai != 67 {
		goto d
	}
	if base.I32_wrap_i64(f) == 0 {
		goto y
	}
	co = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = cr
	Fn1559(m, b+1200, b+448, 368, b+432, 1112696, 1)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
d:
	cs = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ct
	Fn3806(m, b+1024, b+416, 92240, 1112768)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	cu = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = cu
	aj = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = 2
	dn = *(*float64)(unsafe.Add(a, uint32(b)+1216))
	X = base.B2i32(aj == 1) & base.F64_eq(dn, float64(-1))
	*(*float64)(unsafe.Add(a, uint32(b)+1200)) = base.F64_convert_i32_u(X)
	if X != 1 {
		goto c
	}
	if q&4294967295 == 0 {
		goto z
	}
	ak = 1
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = ak
	al = 0
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = al
	cv = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	cw = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cw
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cv
	Fn1559(m, b+1024, b+400, 92240, b+384, 1112840, 1)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	cx = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cC
	Fn1559(m, b+1024, b+368, 92256, b+352, 1112912, 1)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	cD = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = cE
c:
	cF = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cG
	Fn3806(m, b+1024, b+336, 92240, 1112984)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = am
	cH = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = cH
	if am != 1 {
		goto h
	}
	do = *(*float64)(unsafe.Add(a, uint32(b)+1248))
	if base.F64_ne(do, float64(1)) != 0 {
		goto h
	}
	cI = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cJ
	Fn3806(m, b+1024, b+320, 92256, 1113056)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = v
	an = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = an
	if base.I32_wrap_i64(v) == 0 {
		goto A
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = 0
i:
	aq = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = aq
	ar = 195
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = ar
	cS = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cT
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ar
	Fn1878(m, b+1024, b+208, b+192)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = A
	cU = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = cU
	if 1 < uint64(A+-1) {
		goto B
	}
	az = *(*float64)(unsafe.Add(a, uint32(b)+1184))
	aA = float64(0)
	if base.F64_gt(az, aA)|base.F64_lt(az, aA) != 1 {
		goto b
	}
j:
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c6
	Fn3806(m, b+1024, b+64, 6328, 1113416)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = c8
	bs = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bs == 0 {
		goto C
	}
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = da
	db = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dc
	n = b + 48
	o = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if o < 6 {
		goto k
	}
	if o&2147483519 == 67 {
		goto k
	}
	dq = *(*float64)(unsafe.Add(a, uint32(n)))
	if base.B2i32(o != 7)|base.B2i32(base.I32_trunc_sat_f64_u(dq) != 0) != 0 {
		p = n
		goto D
	}
k:
	p = b + 32
D:
	dd = *(*int64)(unsafe.Add(a, uint32(p)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = de
E:
	m.G0 = b + 3312
	return
a:
	return
l:
	aI = Fn3696(m, G, 37)
	a = m.M
	d = aI
	goto m
z:
	Fn3694(m, 42, 85048)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	Fn3694(m, 42, 85048)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn3694(m, 42, 87936)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
F:
	Fn3694(m, 42, 85048)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
G:
	Fn3694(m, 42, 85048)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
H:
	Fn3694(m, 42, 85048)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = 2
	dl = *(*float64)(unsafe.Add(a, uint32(b)+1232))
	O = base.B2i32(r != 7) | base.B2i32(base.I32_trunc_sat_f64_u(dl) != 0)
	*(*float64)(unsafe.Add(a, uint32(b)+1216)) = base.F64_convert_i32_u(O)
	if O != 1 {
		goto f
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = ab
	bH = *(*int64)(unsafe.Add(a, _consts[46]))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = bH
	bI = *(*int64)(unsafe.Add(a, _consts[47]))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = bI
	Fn3806(m, b+1168, b+864, 92344, 1109816)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = bK
	Fn3806(m, b+1152, b+848, 92360, 1109888)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	bL = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = bO
	Fn2475(m, b+1136, b+832, b+816)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	aS = *(*int32)(unsafe.Add(a, uint32(b)+1192))
	if aS == 0 {
		goto H
	}
	bP = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bS
	Fn1559(m, b+1120, b+800, 92336, b+784, 1109960, 1)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	aU = *(*int32)(unsafe.Add(a, uint32(b)+1208))
	if aU == 0 {
		goto G
	}
	bT = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = bW
	Fn1559(m, b+1024, b+768, 92320, b+752, 1110032, 1)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	aW = *(*int32)(unsafe.Add(a, uint32(b)+1240))
	aX = 0
	aY = *(*int32)(unsafe.Add(a, _consts[37]))
	P = Fn3674(m, aX, 6)
	a = m.M
	aZ = *(*int32)(unsafe.Add(a, _consts[1]))
	Q = P + aZ
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(Q))) = aY + 42
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = base.F64_convert_i32_u(P)
	i = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = i
	ad = 4679805711570436096
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = i
	ae = 0
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = ae
	af = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = i
	bX = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bX
	Fn1862(m, b+1088, b+736, b+720, b+704)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	if aW == 0 {
		goto F
	}
	bY = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = b1
	Fn1559(m, b+1024, b+688, 3152, b+672, 1110104, 1)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	goto f
q:
	if k == 0 {
		goto g
	}
	goto r
t:
	ca = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = cb
	Fn3806(m, b+1040, b+608, 47120, 1670696)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	cc = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = cj
	Fn2469(m, b+1184, b+592, b+576, b+560, b+544)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	goto u
w:
	ax = float64(1)
	goto x
C:
	dh = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(l0))) = di
	goto E
h:
	df = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dg
	Fn3806(m, b+1024, b+16, 92256, 1113488)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	au = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = av
	*(*int64)(unsafe.Add(a, uint32(b))) = av
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = au
	Fn3692(m, b)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = 2
	dp = *(*float64)(unsafe.Add(a, uint32(b)+1232))
	Y = base.I32_trunc_sat_f64_u(dp)
	if Y != 0 {
		goto I
	}
	ay = float64(1)
J:
	*(*float64)(unsafe.Add(a, uint32(b)+1200)) = ay
	if Y != 0 {
		goto i
	}
	cK = *(*int64)(unsafe.Add(a, _consts[46]))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cK
	cL = *(*int64)(unsafe.Add(a, _consts[47]))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cL
	Fn3806(m, b+1024, b+304, 84560, 1113128)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = w
	Fn3806(m, b+1024, b+288, 84576, 1113200)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = y
	ao = 4681083893837725696
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = ao
	ap = 195
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = y
	cM = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cP
	Fn2469(m, b+1024, b+272, b+256, b+240, b+224)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = cR
	goto i
I:
	ay = float64(0)
	goto J
b:
	cX = *(*int64)(unsafe.Add(a, _consts[46]))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cX
	cY = *(*int64)(unsafe.Add(a, _consts[47]))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cY
	Fn3806(m, b+1024, b+160, 84560, 1113272)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = B
	Fn3806(m, b+1024, b+144, 84576, 1113344)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = D
	as = 4681099287000514560
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = as
	at = 195
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = D
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c2
	Fn2469(m, b+1024, b+128, b+112, b+96, b+80)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = c4
	goto j
B:
	if A == 0 {
		goto b
	}
	cV = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cW
	bn = Fn3680(m, b+176)
	a = m.M
	if bn != 0 {
		goto j
	}
	goto b
	goto b
}
func Fn1485(m *base.Module) {
	a := m.M
	var em, b, aD, aE, ai, F, en, eo, ep, eq, s, er, aF, es, aG, et int32
	var aH, e, x, eu, ev, aI, d, aJ, ew, aK, aL, aM, ex, aN, aO, aP int32
	var ey, aQ, aR, aS, ez, aT, aU, aV, eA, aW, aX, aY, eB, aZ, a0, a1 int32
	var eC, a2, a3, a4, eD, a5, a6, a7, eE, a8, a9, ba, eF, bb, bc, c int32
	var eG, eH, eI, eJ, eK, aj, G, t, eL, f, bd, ak, eM, eN, eO, eP int32
	var eQ, eR, eS, eT, eU, eV, eW, eX, eY, eZ, e0, be, bf, al, H, e1 int32
	var e2, e3, e4, y, e5, bg, e6, bh, e7, bi, e8, bj, e9, bk, bl, u int32
	var bm, fa, fb, fc, fd, fe, ff, fg, bn, bo, fh, bp, fi, fj, fk, fl int32
	var bq, br, am, I, fm, fn, fo, fp, q, bs, fq, J, fr, bt, bu, an int32
	var K, fs, ft, fu, fv, z, bv, fw, L, fx, bw, fy, bx, fz, ao, by int32
	var bz, fA, bA, fB, bB, bC, ap, N, fC, fD, fE, fF, A, bD, fG, O int32
	var fH, bE, fI, bF, fJ, aq, bG, bH, fK, bI, fL, bJ, bK, ar, P, fM int32
	var fN, fO, fP, B, bL, fQ, Q, fR, bM, fS, bN, fT, as, bO, bP, fU int32
	var bQ, bR, bS, bT, at, R, fV, fW, fX, fY, C, bU, fZ, S, f0, bV int32
	var f1, bW, f2, au, bX, bY, f3, bZ, f4, f5, f6, f7, f8, f9, b0, b1 int32
	var b2, av, T, ga, gb, gc, v, U, b3, gd, b4, ge, aw, b5, b6, gf int32
	var gg, b7, b8, gh, b9, gi, ax, ca, cb, gj, cc, cd, gk, ce, gl, ay int32
	var cf, cg, gm, ch, gn, ci, cj, ck, az, V, gp, gq, gr, D, W, cl int32
	var gs, cm, gt, aA, cn, co, gu, gv, cp, cq, gw, cr, gx, aB, cs, ct int32
	var gy, cu, gz int32
	var gA, cv, cw, cx, cy, cz, gB, cA, gC, gD, gE, gF, g, h, i, j float64
	var k, l, n, o, p float64
	var X, cB, gG, gH, gI, gJ, gK, cC, gL, gM, gN, gO, gP, cD, w, cE int64
	var cF, cG, gQ, gR, aC, gS, gT, gU, gV, gW, gX, gY, gZ, g0, g1, g2 int64
	var g3, g4, g5, g6, g7, cH, cI, g8, g9, ha, hb, hc, hd, he, hf, hg int64
	var E, cJ, cK, cL, cM, cN, hh, hi, hj, hk, cO, cP, cQ, hl, hm, hn int64
	var cR, cS, cT, cU, ho, hp, cV, cW, cX, cY, cZ, c0, c1, Y, c2, c3 int64
	var hq, hr, hs, c4, c5, c6, c7, c8, c9, da, Z, db, dc, ht, hu, hv int64
	var dd, de, df, dg, dh, di, dj, aa, dk, dl, hw, hx, hy, dm, dn, do int64
	var dp, dq, dr, ds, ab, dt, ac, hz, du, dv, dw, dx, hA, hB, hC, r int64
	var dy, dz, dA, dB, dC, hD, dD, dE, dF, dG, dH, dI, dJ, dK, dL, dM int64
	var ad, dN, dO, dP, dQ, dR, dS, dT, dU, ae, dV, dW, dX, dY, dZ, d0 int64
	var d1, d2, af, d3, d4, hE, hF, hG, d5, d6, d7, d8, d9, ea, eb, ag int64
	var ec, ed, ee, ef, eg, eh, ei, ej, ah, ek, el, hH, hI, hJ int64
	_, _, _, _, _, _, _, _, _ = eJ, eV, eW, fd, fe, f5, f6, f8, f9
	em = m.G0
	b = em - 1376
	m.G0 = b
	aD = int32(*(*uint8)(unsafe.Add(a, _consts[29])))
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(aD<<1)+uint32(_consts[30]))))
	ai = aD * 12
	F = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[31])))
	en = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[32])))
	if uint32(en) <= uint32(F) {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[31]))) = F + aE
	eo = *(*int32)(unsafe.Add(a, _consts[33]))
	ep = 37
	*(*uint8)(unsafe.Add(a, uint32(eo+int32(uint32(F)>>4)))) = uint8(ep)
	s = F
E:
	er = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(er+s))) = 0
	aF = 0
	es = *(*int32)(unsafe.Add(a, _consts[1]))
	aG = es + s + aF
	*(*int64)(unsafe.Add(a, uint32(aG)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(aG)+16)) = uint8(aF)
	et = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(et+s)+4)) = 1
	aH = 4
	Fn1511(m, b+1360, aH)
	a = m.M
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	gA = *(*float64)(unsafe.Add(a, uint32(b)+1360))
	x = e + base.I32_trunc_sat_f64_u(gA)
	X = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(x)+32)) = X
	*(*int64)(unsafe.Add(a, uint32(x)+24)) = X
	*(*int64)(unsafe.Add(a, uint32(x)+40)) = X
	*(*int64)(unsafe.Add(a, uint32(x)+48)) = X
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = 33686018
	*(*uint16)(unsafe.Add(a, uint32(x))) = uint16(aH)
	eu = Fn3774(m, 80952)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1264)) = base.F64_convert_i32_u(eu)
	cB = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = cB
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = cB
	gG = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = gG
	gH = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = gH
	gI = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = gI
	Fn2020(m, b+1344, b+784, 1049752, b+768)
	a = m.M
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	aI = 0
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, _consts[48])) = gJ
	gK = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, _consts[49])) = gK
	d = *(*int32)(unsafe.Add(a, _consts[50]))
	aJ = Fn3674(m, aI, 6)
	a = m.M
	ew = *(*int32)(unsafe.Add(a, _consts[1]))
	aK = aJ + ew
	*(*int32)(unsafe.Add(a, uint32(aK)+4)) = aI
	*(*int32)(unsafe.Add(a, uint32(aK))) = d + 23
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = 6
	cv = base.F64_convert_i32_u(aJ)
	*(*float64)(unsafe.Add(a, uint32(b)+1360)) = cv
	aL = 0
	aM = Fn3674(m, aL, 6)
	a = m.M
	ex = *(*int32)(unsafe.Add(a, _consts[1]))
	aN = aM + ex
	*(*int32)(unsafe.Add(a, uint32(aN)+4)) = aL
	*(*int32)(unsafe.Add(a, uint32(aN))) = d + 28
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = 6
	cw = base.F64_convert_i32_u(aM)
	*(*float64)(unsafe.Add(a, uint32(b)+1344)) = cw
	aO = 0
	aP = Fn3674(m, aO, 6)
	a = m.M
	ey = *(*int32)(unsafe.Add(a, _consts[1]))
	aQ = aP + ey
	*(*int32)(unsafe.Add(a, uint32(aQ)+4)) = aO
	*(*int32)(unsafe.Add(a, uint32(aQ))) = d + 29
	aR = 0
	aS = Fn3674(m, aR, 6)
	a = m.M
	ez = *(*int32)(unsafe.Add(a, _consts[1]))
	aT = aS + ez
	*(*int32)(unsafe.Add(a, uint32(aT)+4)) = aR
	*(*int32)(unsafe.Add(a, uint32(aT))) = d + 30
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = 6
	cx = base.F64_convert_i32_u(aS)
	*(*float64)(unsafe.Add(a, uint32(b)+1328)) = cx
	aU = 0
	aV = Fn3674(m, aU, 6)
	a = m.M
	eA = *(*int32)(unsafe.Add(a, _consts[1]))
	aW = aV + eA
	*(*int32)(unsafe.Add(a, uint32(aW)+4)) = aU
	*(*int32)(unsafe.Add(a, uint32(aW))) = d + 31
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = 6
	cy = base.F64_convert_i32_u(aV)
	*(*float64)(unsafe.Add(a, uint32(b)+1312)) = cy
	aX = 0
	aY = Fn3674(m, aX, 6)
	a = m.M
	eB = *(*int32)(unsafe.Add(a, _consts[1]))
	aZ = aY + eB
	*(*int32)(unsafe.Add(a, uint32(aZ)+4)) = aX
	*(*int32)(unsafe.Add(a, uint32(aZ))) = d + 32
	a0 = 0
	a1 = Fn3674(m, a0, 6)
	a = m.M
	eC = *(*int32)(unsafe.Add(a, _consts[1]))
	a2 = a1 + eC
	*(*int32)(unsafe.Add(a, uint32(a2)+4)) = a0
	*(*int32)(unsafe.Add(a, uint32(a2))) = d + 33
	a3 = 0
	a4 = Fn3674(m, a3, 6)
	a = m.M
	eD = *(*int32)(unsafe.Add(a, _consts[1]))
	a5 = a4 + eD
	*(*int32)(unsafe.Add(a, uint32(a5)+4)) = a3
	*(*int32)(unsafe.Add(a, uint32(a5))) = d + 34
	a6 = 0
	a7 = Fn3674(m, a6, 6)
	a = m.M
	eE = *(*int32)(unsafe.Add(a, _consts[1]))
	a8 = a7 + eE
	*(*int32)(unsafe.Add(a, uint32(a8)+4)) = a6
	*(*int32)(unsafe.Add(a, uint32(a8))) = d + 36
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = 6
	cz = base.F64_convert_i32_u(a7)
	*(*float64)(unsafe.Add(a, uint32(b)+1296)) = cz
	a9 = 0
	ba = Fn3674(m, a9, 6)
	a = m.M
	eF = *(*int32)(unsafe.Add(a, _consts[1]))
	bb = ba + eF
	*(*int32)(unsafe.Add(a, uint32(bb)+4)) = a9
	*(*int32)(unsafe.Add(a, uint32(bb))) = d + 37
	bc = 10
	Fn1511(m, b+1280, bc)
	a = m.M
	gB = *(*float64)(unsafe.Add(a, uint32(b)+1280))
	c = e + base.I32_trunc_sat_f64_u(gB)
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = cw
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = cv
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = base.F64_convert_i32_u(aP)
	*(*float64)(unsafe.Add(a, uint32(c)+48)) = cx
	*(*float64)(unsafe.Add(a, uint32(c)+56)) = cy
	*(*float64)(unsafe.Add(a, uint32(c)+64)) = base.F64_convert_i32_u(aY)
	*(*float64)(unsafe.Add(a, uint32(c)+72)) = base.F64_convert_i32_u(a1)
	*(*float64)(unsafe.Add(a, uint32(c)+80)) = base.F64_convert_i32_u(a4)
	*(*float64)(unsafe.Add(a, uint32(c)+96)) = cz
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 434041037028460038
	*(*float64)(unsafe.Add(a, uint32(c)+104)) = base.F64_convert_i32_u(ba)
	eG = 1542
	*(*uint16)(unsafe.Add(a, uint32(c)+88)) = uint16(eG)
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(bc)
	eH = Fn3774(m, 81560)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1248)) = base.F64_convert_i32_u(eH)
	cC = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = cC
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = cC
	gL = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = gL
	gM = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = gM
	gN = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = gN
	Fn2020(m, b+1232, b+752, 1049752, b+736)
	a = m.M
	eI = m.ExcPending
	if eI != 0 {
		goto a
	}
	eJ = 8
	*(*int64)(unsafe.Add(a, _consts[51])) = 6
	eK = 0
	*(*int64)(unsafe.Add(a, _consts[52])) = 4680489058047098880
	gO = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, _consts[53])) = gO
	gP = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, _consts[54])) = gP
	aj = Fn3774(m, 81736)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = 72
	cA = base.F64_convert_i32_u(aj)
	*(*float64)(unsafe.Add(a, uint32(b)+1360)) = cA
	G = e + s
	t = eK
F:
	eL = *(*int32)(unsafe.Add(a, uint32(e+aj)))
	if eL <= t {
		goto G
	}
	f = b + 1232
	bd = *(*int32)(unsafe.Add(a, _consts[1]))
	ak = bd + aj
	eM = *(*int32)(unsafe.Add(a, uint32(ak)))
	if uint32(eM) <= uint32(t) {
		goto H
	}
	eN = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	if uint32(t) < uint32(eN) {
		goto I
	}
H:
	cD = 0
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = cD
	*(*int64)(unsafe.Add(a, uint32(f))) = cD
b:
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	if base.I32_wrap_i64(cF) != 0 {
		aC = cF
		goto J
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1216)) = cA
	cG = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = cG
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cG
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = gQ
	Fn2157(m, b+1232, b+144, t)
	a = m.M
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
	gR = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	aC = gR
J:
	gC = *(*float64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, _consts[55])) = aC
	*(*float64)(unsafe.Add(a, uint32(b)+1344)) = gC
	gS = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, _consts[56])) = gS
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = aC
	eQ = Fn1832(m)
	a = m.M
	eR = m.ExcPending
	if eR != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+1328)) = base.F64_convert_i32_u(eQ)
	eS = *(*int32)(unsafe.Add(a, _consts[55]))
	if eS != 1 {
		goto K
	}
	gT = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = gT
	gU = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = gU
	gV = *(*int64)(unsafe.Add(a, _consts[56]))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = gV
	gW = *(*int64)(unsafe.Add(a, _consts[55]))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = gW
	Fn1759(m, b+1312, b+96, b+80)
	a = m.M
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
L:
	eV = 0
	g3 = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, _consts[57])) = g3
	eW = 8
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, _consts[58])) = g4
	gD = *(*float64)(unsafe.Add(a, _consts[57]))
	*(*float64)(unsafe.Add(a, uint32(G)+8)) = gD
	g5 = *(*int64)(unsafe.Add(a, _consts[58]))
	*(*uint8)(unsafe.Add(a, uint32(G)+16)) = uint8(g5)
	eX = *(*int32)(unsafe.Add(a, _consts[58]))
	if uint32(eX) < 3 {
		goto M
	}
	Fn3723(m, s)
	a = m.M
M:
	eY = Fn1832(m)
	a = m.M
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
	g6 = *(*int64)(unsafe.Add(a, _consts[56]))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = g6
	g7 = *(*int64)(unsafe.Add(a, _consts[55]))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = g7
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+1328)) = base.F64_convert_i32_u(eY)
	gE = *(*float64)(unsafe.Add(a, uint32(G)+8))
	e0 = int32(*(*uint8)(unsafe.Add(a, uint32(G)+16)))
	be = int32(*(*uint8)(unsafe.Add(a, _consts[29])))
	bf = int32(*(*uint16)(unsafe.Add(a, uint32(be<<1)+uint32(_consts[30]))))
	al = be * 12
	H = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[31])))
	e1 = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[32])))
	if uint32(e1) <= uint32(H) {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[31]))) = H + bf
	e2 = *(*int32)(unsafe.Add(a, _consts[33]))
	e3 = 37
	*(*uint8)(unsafe.Add(a, uint32(e2+int32(uint32(H)>>4)))) = uint8(e3)
	y = H
O:
	e5 = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(e5+y))) = s
	bg = 0
	e6 = *(*int32)(unsafe.Add(a, _consts[1]))
	bh = e6 + y + bg
	*(*int64)(unsafe.Add(a, uint32(bh)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(bh)+16)) = uint8(bg)
	e7 = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(e7+y)+4)) = 1
	bi = e + y
	*(*uint8)(unsafe.Add(a, uint32(bi)+16)) = uint8(e0)
	*(*float64)(unsafe.Add(a, uint32(bi)+8)) = gE
	e8 = 0
	bj = Fn3674(m, e8, 6)
	a = m.M
	e9 = *(*int32)(unsafe.Add(a, _consts[1]))
	bk = bj + e9
	*(*int32)(unsafe.Add(a, uint32(bk)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(bk))) = d + 40
	bl = 4
	Fn1511(m, b+1296, bl)
	a = m.M
	gF = *(*float64)(unsafe.Add(a, uint32(b)+1296))
	u = e + base.I32_trunc_sat_f64_u(gF)
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = 33686022
	cH = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(u)+32)) = cH
	*(*float64)(unsafe.Add(a, uint32(u)+24)) = base.F64_convert_i32_u(bj)
	*(*int64)(unsafe.Add(a, uint32(u)+40)) = 0
	*(*int64)(unsafe.Add(a, uint32(u)+48)) = cH
	*(*uint16)(unsafe.Add(a, uint32(u))) = uint16(bl)
	bm = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[59])))
	if bm != 0 {
		goto P
	}
	fa = Fn3774(m, 81784)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1200)) = base.F64_convert_i32_u(fa)
	cI = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = cI
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cI
	g8 = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = g8
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = g9
	ha = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ha
	Fn2020(m, b+1232, b+64, 1050192, b+48)
	a = m.M
	fb = m.ExcPending
	if fb != 0 {
		goto a
	}
Q:
	hb = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = hb
	hc = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = hc
	hd = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = hd
	he = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = he
	hf = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b))) = hf
	hg = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = hg
	Fn1778(m, b+1232, b+32, b+16, b)
	a = m.M
	fc = m.ExcPending
	if fc != 0 {
		goto a
	}
	t = t + 1
	goto F
D:
	eq = Fn3696(m, aE, 37)
	a = m.M
	s = eq
	goto E
a:
	return
G:
	fd = 8
	E = 6
	*(*int64)(unsafe.Add(a, _consts[60])) = E
	fe = 0
	*(*int64)(unsafe.Add(a, _consts[61])) = 4680490707314540544
	*(*int64)(unsafe.Add(a, _consts[62])) = E
	*(*int64)(unsafe.Add(a, _consts[63])) = 4680492356581982208
	*(*int64)(unsafe.Add(a, _consts[64])) = E
	*(*int64)(unsafe.Add(a, _consts[65])) = 4680492906337796096
	*(*int64)(unsafe.Add(a, _consts[66])) = E
	*(*int64)(unsafe.Add(a, _consts[67])) = 4680493456093609984
	cJ = 4692296988295692288
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = cJ
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = E
	cK = 4645322278144311296
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = cK
	cL = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = cL
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = cJ
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = cK
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = cL
	Fn1777(m, b+1344, b+720, b+704, 132808088)
	a = m.M
	ff = m.ExcPending
	if ff != 0 {
		goto a
	}
	cM = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = cM
	cN = 4645322278144311296
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = cN
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = cN
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = cM
	hh = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = hh
	hi = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = hi
	hj = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = hj
	hk = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = hk
	Fn1531(m, b+1232, b+688, b+672, b+656, 0)
	a = m.M
	fg = m.ExcPending
	if fg != 0 {
		goto a
	}
	bn = 0
	bo = Fn3674(m, bn, 6)
	a = m.M
	fh = *(*int32)(unsafe.Add(a, _consts[1]))
	bp = bo + fh
	*(*int32)(unsafe.Add(a, uint32(bp)+4)) = bn
	*(*int32)(unsafe.Add(a, uint32(bp))) = d + 48
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = base.F64_convert_i32_u(bo)
	cO = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = cO
	cP = 4680322482035490816
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = cP
	cQ = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = cQ
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = cP
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = cO
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = cQ
	hl = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = hl
	hm = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = hm
	hn = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = hn
	Fn1872(m, b+1232, b+640, b+624, b+608)
	a = m.M
	fi = m.ExcPending
	if fi != 0 {
		goto a
	}
	cR = 4680498403895934976
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = cR
	cS = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = cS
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = cR
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = cS
	Fn1477(m, b+1232, b+592)
	a = m.M
	fj = m.ExcPending
	if fj != 0 {
		goto a
	}
	cT = 4680374708837810176
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = cT
	cU = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = cU
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = cT
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = cU
	Fn1478(m, b+1232, b+576)
	a = m.M
	fk = m.ExcPending
	if fk != 0 {
		goto a
	}
	fl = 4
	bq = int32(*(*uint8)(unsafe.Add(a, _consts[40])))
	br = int32(*(*uint16)(unsafe.Add(a, uint32(bq<<1)+uint32(_consts[30]))))
	am = bq * 12
	I = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[31])))
	fm = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[32])))
	if uint32(fm) <= uint32(I) {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[31]))) = I + br
	fn = *(*int32)(unsafe.Add(a, _consts[33]))
	fo = 72
	*(*uint8)(unsafe.Add(a, uint32(fn+int32(uint32(I)>>4)))) = uint8(fo)
	q = I
S:
	bs = 0
	fq = *(*int32)(unsafe.Add(a, _consts[1]))
	J = fq + q
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = bs
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = fl
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = q + 16
	*(*int32)(unsafe.Add(a, uint32(J))) = bs
	fr = 2
	bt = int32(*(*uint8)(unsafe.Add(a, _consts[36])))
	bu = int32(*(*uint16)(unsafe.Add(a, uint32(bt<<1)+uint32(_consts[30]))))
	an = bt * 12
	K = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[31])))
	fs = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[32])))
	if uint32(fs) <= uint32(K) {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[31]))) = K + bu
	ft = *(*int32)(unsafe.Add(a, _consts[33]))
	fu = 72
	*(*uint8)(unsafe.Add(a, uint32(ft+int32(uint32(K)>>4)))) = uint8(fu)
	z = K
U:
	bv = 0
	fw = *(*int32)(unsafe.Add(a, _consts[1]))
	L = fw + z
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = bv
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = fr
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = z + 16
	*(*int32)(unsafe.Add(a, uint32(L))) = bv
	ho = *(*int64)(unsafe.Add(a, _consts[68]))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ho
	fx = 0
	hp = *(*int64)(unsafe.Add(a, _consts[69]))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = hp
	Fn3768(m, z, fx, b+560)
	a = m.M
	cV = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = cV
	cW = 4680304889849446400
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = cW
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = cW
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = cV
	bw = b + 544
	g = *(*float64)(unsafe.Add(a, uint32(bw)))
	cX = *(*int64)(unsafe.Add(a, uint32(bw)+8))
	cY = cX + -1
	if 3 < uint64(cY) {
		goto c
	}
	switch base.I32_wrap_i64(cY) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto V
	}
	cZ = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(cZ) {
		goto W
	}
	c0 = cZ
X:
	Y = c0
l:
	fA = *(*int32)(unsafe.Add(a, _consts[1]))
	bA = fA + z
	*(*int32)(unsafe.Add(a, uint32(bA))) = 2
	if Y == 0 {
		goto Y
	}
	c2 = Y
Z:
	*(*int64)(unsafe.Add(a, uint32(bA+8)+16)) = c2
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = base.F64_convert_i32_u(z)
	c3 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = c3
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = c3
	hq = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = hq
	Fn3771(m, q, 0, b+528)
	a = m.M
	fB = 2
	bB = int32(*(*uint8)(unsafe.Add(a, _consts[36])))
	bC = int32(*(*uint16)(unsafe.Add(a, uint32(bB<<1)+uint32(_consts[30]))))
	ap = bB * 12
	N = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[31])))
	fC = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[32])))
	if uint32(fC) <= uint32(N) {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[31]))) = N + bC
	fD = *(*int32)(unsafe.Add(a, _consts[33]))
	fE = 72
	*(*uint8)(unsafe.Add(a, uint32(fD+int32(uint32(N)>>4)))) = uint8(fE)
	A = N
ab:
	bD = 0
	fG = *(*int32)(unsafe.Add(a, _consts[1]))
	O = fG + A
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = bD
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = fB
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = A + 16
	*(*int32)(unsafe.Add(a, uint32(O))) = bD
	hr = *(*int64)(unsafe.Add(a, _consts[70]))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = hr
	fH = 0
	hs = *(*int64)(unsafe.Add(a, _consts[71]))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = hs
	Fn3768(m, A, fH, b+512)
	a = m.M
	c4 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = c4
	c5 = 4680379106884321280
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = c5
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = c5
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = c4
	bE = b + 496
	h = *(*float64)(unsafe.Add(a, uint32(bE)))
	c6 = *(*int64)(unsafe.Add(a, uint32(bE)+8))
	c7 = c6 + -1
	if 3 < uint64(c7) {
		goto d
	}
	switch base.I32_wrap_i64(c7) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto ac
	}
	c8 = base.I64_reinterpret_f64(h)
	if 18444492273895866367 < uint64(c8) {
		goto ad
	}
	c9 = c8
ae:
	Z = c9
m:
	fK = *(*int32)(unsafe.Add(a, _consts[1]))
	bI = fK + A
	*(*int32)(unsafe.Add(a, uint32(bI))) = 2
	if Z == 0 {
		goto af
	}
	db = Z
ag:
	*(*int64)(unsafe.Add(a, uint32(bI+8)+16)) = db
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = base.F64_convert_i32_u(A)
	dc = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = dc
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = dc
	ht = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = ht
	Fn3771(m, q, 1, b+480)
	a = m.M
	fL = 2
	bJ = int32(*(*uint8)(unsafe.Add(a, _consts[36])))
	bK = int32(*(*uint16)(unsafe.Add(a, uint32(bJ<<1)+uint32(_consts[30]))))
	ar = bJ * 12
	P = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[31])))
	fM = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[32])))
	if uint32(fM) <= uint32(P) {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[31]))) = P + bK
	fN = *(*int32)(unsafe.Add(a, _consts[33]))
	fO = 72
	*(*uint8)(unsafe.Add(a, uint32(fN+int32(uint32(P)>>4)))) = uint8(fO)
	B = P
ai:
	bL = 0
	fQ = *(*int32)(unsafe.Add(a, _consts[1]))
	Q = fQ + B
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = bL
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = fL
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = B + 16
	*(*int32)(unsafe.Add(a, uint32(Q))) = bL
	hu = *(*int64)(unsafe.Add(a, _consts[72]))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = hu
	fR = 0
	hv = *(*int64)(unsafe.Add(a, _consts[73]))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = hv
	Fn3768(m, B, fR, b+464)
	a = m.M
	dd = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = dd
	de = 4680382405419204608
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = de
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = de
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = dd
	bM = b + 448
	i = *(*float64)(unsafe.Add(a, uint32(bM)))
	df = *(*int64)(unsafe.Add(a, uint32(bM)+8))
	dg = df + -1
	if 3 < uint64(dg) {
		goto e
	}
	switch base.I32_wrap_i64(dg) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto aj
	}
	dh = base.I64_reinterpret_f64(i)
	if 18444492273895866367 < uint64(dh) {
		goto ak
	}
	di = dh
al:
	aa = di
n:
	fU = *(*int32)(unsafe.Add(a, _consts[1]))
	bQ = fU + B
	*(*int32)(unsafe.Add(a, uint32(bQ))) = 2
	if aa == 0 {
		goto am
	}
	dk = aa
an:
	*(*int64)(unsafe.Add(a, uint32(bQ+8)+16)) = dk
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = base.F64_convert_i32_u(B)
	dl = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = dl
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = dl
	hw = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = hw
	bR = 2
	Fn3771(m, q, bR, b+432)
	a = m.M
	bS = int32(*(*uint8)(unsafe.Add(a, _consts[36])))
	bT = int32(*(*uint16)(unsafe.Add(a, uint32(bS<<1)+uint32(_consts[30]))))
	at = bS * 12
	R = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[31])))
	fV = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[32])))
	if uint32(fV) <= uint32(R) {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[31]))) = R + bT
	fW = *(*int32)(unsafe.Add(a, _consts[33]))
	fX = 72
	*(*uint8)(unsafe.Add(a, uint32(fW+int32(uint32(R)>>4)))) = uint8(fX)
	C = R
ap:
	bU = 0
	fZ = *(*int32)(unsafe.Add(a, _consts[1]))
	S = fZ + C
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = bU
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = bR
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = C + 16
	*(*int32)(unsafe.Add(a, uint32(S))) = bU
	hx = *(*int64)(unsafe.Add(a, _consts[74]))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = hx
	f0 = 0
	hy = *(*int64)(unsafe.Add(a, _consts[75]))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = hy
	Fn3768(m, C, f0, b+416)
	a = m.M
	dm = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = dm
	dn = 4680383504930832384
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = dn
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = dn
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = dm
	bV = b + 400
	j = *(*float64)(unsafe.Add(a, uint32(bV)))
	do = *(*int64)(unsafe.Add(a, uint32(bV)+8))
	dp = do + -1
	if 3 < uint64(dp) {
		goto f
	}
	switch base.I32_wrap_i64(dp) {
	default:
	case 1, 2:
		goto f
	case 3:
		goto aq
	}
	dq = base.I64_reinterpret_f64(j)
	if 18444492273895866367 < uint64(dq) {
		goto ar
	}
	dr = dq
as:
	ab = dr
o:
	f3 = *(*int32)(unsafe.Add(a, _consts[1]))
	bZ = f3 + C
	*(*int32)(unsafe.Add(a, uint32(bZ))) = 2
	if ab == 0 {
		goto at
	}
	dt = ab
au:
	*(*int64)(unsafe.Add(a, uint32(bZ+8)+16)) = dt
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = base.F64_convert_i32_u(C)
	ac = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ac
	hz = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = hz
	Fn3771(m, q, 3, b+384)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1360)) = base.F64_convert_i32_u(q)
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = ac
	du = 4679804062302994432
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = du
	dv = 6
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = dv
	dw = 0
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = dw
	dx = 7
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = dx
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = du
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = dv
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = dw
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = dx
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ac
	hA = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = hA
	Fn1512(m, b+1232, b+368, b+352, b+336)
	a = m.M
	f4 = m.ExcPending
	if f4 != 0 {
		goto a
	}
	f5 = 8
	hB = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, _consts[76])) = hB
	f6 = 0
	hC = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, _consts[77])) = hC
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = r
	dy = *(*int64)(unsafe.Add(a, _consts[67]))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = dy
	dz = *(*int64)(unsafe.Add(a, _consts[66]))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = dz
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = r
	dA = 1
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = dA
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = r
	dB = 2
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = dB
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = dy
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = dz
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = dA
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = dB
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = r
	Fn2469(m, b+1232, b+320, b+304, b+288, b+272)
	a = m.M
	f7 = m.ExcPending
	if f7 != 0 {
		goto a
	}
	f8 = 8
	dC = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, _consts[78])) = dC
	f9 = 0
	hD = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, _consts[79])) = hD
	dD = 1
	*(*int64)(unsafe.Add(a, _consts[80])) = dD
	dE = -4616189618054758400
	*(*int64)(unsafe.Add(a, _consts[81])) = dE
	*(*int64)(unsafe.Add(a, _consts[82])) = dD
	*(*int64)(unsafe.Add(a, _consts[83])) = dE
	*(*uint32)(unsafe.Add(a, _consts[84])) = uint32(dC)
	b0 = 72
	b1 = int32(*(*uint8)(unsafe.Add(a, _consts[85])))
	b2 = int32(*(*uint16)(unsafe.Add(a, uint32(b1<<1)+uint32(_consts[30]))))
	av = b1 * 12
	T = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[31])))
	ga = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[32])))
	if uint32(ga) <= uint32(T) {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[31]))) = T + b2
	gb = *(*int32)(unsafe.Add(a, _consts[33]))
	*(*uint8)(unsafe.Add(a, uint32(gb+int32(uint32(T)>>4)))) = uint8(b0)
	v = T
aw:
	U = e + v
	dF = 3
	*(*int64)(unsafe.Add(a, uint32(U)+8)) = dF
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = v + 16
	*(*int32)(unsafe.Add(a, uint32(U))) = 0
	dG = 4680387902977343488
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = dG
	dH = 195
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = dH
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = dH
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = dG
	b3 = b + 256
	k = *(*float64)(unsafe.Add(a, uint32(b3)))
	dI = *(*int64)(unsafe.Add(a, uint32(b3)+8))
	dJ = dI + -1
	if uint64(dF) < uint64(dJ) {
		goto g
	}
	switch base.I32_wrap_i64(dJ) {
	default:
	case 1, 2:
		goto g
	case 3:
		goto ax
	}
	dK = base.I64_reinterpret_f64(k)
	if 18444492273895866367 < uint64(dK) {
		goto ay
	}
	dL = dK
az:
	ad = dL
p:
	gf = 0
	gg = *(*int32)(unsafe.Add(a, _consts[1]))
	b7 = gg + v
	*(*int32)(unsafe.Add(a, uint32(b7))) = 1
	if ad == 0 {
		goto aA
	}
	dN = ad
aB:
	*(*int64)(unsafe.Add(a, uint32(b7+gf)+16)) = dN
	dO = 195
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = dO
	dP = 4680368111768043520
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = dP
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = dP
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = dO
	b8 = b + 240
	l = *(*float64)(unsafe.Add(a, uint32(b8)))
	dQ = *(*int64)(unsafe.Add(a, uint32(b8)+8))
	dR = dQ + -1
	if 3 < uint64(dR) {
		goto h
	}
	switch base.I32_wrap_i64(dR) {
	default:
	case 1, 2:
		goto h
	case 3:
		goto aC
	}
	dS = base.I64_reinterpret_f64(l)
	if 18444492273895866367 < uint64(dS) {
		goto aD
	}
	dT = dS
aE:
	ae = dT
q:
	gj = *(*int32)(unsafe.Add(a, _consts[1]))
	cc = gj + v
	*(*int32)(unsafe.Add(a, uint32(cc))) = 2
	if ae == 0 {
		goto aF
	}
	dV = ae
aG:
	*(*int64)(unsafe.Add(a, uint32(cc+8)+16)) = dV
	dW = 195
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = dW
	dX = 4680388452733157376
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = dX
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = dX
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = dW
	cd = b + 224
	n = *(*float64)(unsafe.Add(a, uint32(cd)))
	dY = *(*int64)(unsafe.Add(a, uint32(cd)+8))
	dZ = dY + -1
	if 3 < uint64(dZ) {
		goto i
	}
	switch base.I32_wrap_i64(dZ) {
	default:
	case 1, 2:
		goto i
	case 3:
		goto aH
	}
	d0 = base.I64_reinterpret_f64(n)
	if 18444492273895866367 < uint64(d0) {
		goto aI
	}
	d1 = d0
aJ:
	af = d1
r:
	gm = *(*int32)(unsafe.Add(a, _consts[1]))
	ch = gm + v
	*(*int32)(unsafe.Add(a, uint32(ch))) = 3
	if af == 0 {
		goto aK
	}
	d3 = af
aL:
	*(*int64)(unsafe.Add(a, uint32(ch+16)+16)) = d3
	*(*int32)(unsafe.Add(a, uint32(U))) = 3
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = base.F64_convert_i32_u(v)
	d4 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = d4
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = d4
	hE = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = hE
	Fn1479(m, b+1232, b+208)
	a = m.M
	gn = m.ExcPending
	if gn != 0 {
		goto a
	}
	hF = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, _consts[86])) = hF
	hG = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, _consts[87])) = hG
	ci = 72
	cj = int32(*(*uint8)(unsafe.Add(a, _consts[36])))
	ck = int32(*(*uint16)(unsafe.Add(a, uint32(cj<<1)+uint32(_consts[30]))))
	az = cj * 12
	V = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[31])))
	gp = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[32])))
	if uint32(gp) <= uint32(V) {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[31]))) = V + ck
	gq = *(*int32)(unsafe.Add(a, _consts[33]))
	*(*uint8)(unsafe.Add(a, uint32(gq+int32(uint32(V)>>4)))) = uint8(ci)
	D = V
aN:
	W = e + D
	*(*int64)(unsafe.Add(a, uint32(W)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = D + 16
	*(*int32)(unsafe.Add(a, uint32(W))) = 0
	d5 = 4680387902977343488
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = d5
	d6 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = d6
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = d6
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = d5
	cl = b + 192
	o = *(*float64)(unsafe.Add(a, uint32(cl)))
	d7 = *(*int64)(unsafe.Add(a, uint32(cl)+8))
	d8 = d7 + -1
	if 3 < uint64(d8) {
		goto j
	}
	switch base.I32_wrap_i64(d8) {
	default:
	case 1, 2:
		goto j
	case 3:
		goto aO
	}
	d9 = base.I64_reinterpret_f64(o)
	if 18444492273895866367 < uint64(d9) {
		goto aP
	}
	ea = d9
aQ:
	ag = ea
s:
	gu = 0
	gv = *(*int32)(unsafe.Add(a, _consts[1]))
	cp = gv + D
	*(*int32)(unsafe.Add(a, uint32(cp))) = 1
	if ag == 0 {
		goto aR
	}
	ec = ag
aS:
	*(*int64)(unsafe.Add(a, uint32(cp+gu)+16)) = ec
	ed = 195
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = ed
	ee = 4680390102000599040
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = ee
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ee
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ed
	cq = b + 176
	p = *(*float64)(unsafe.Add(a, uint32(cq)))
	ef = *(*int64)(unsafe.Add(a, uint32(cq)+8))
	eg = ef + -1
	if 3 < uint64(eg) {
		goto k
	}
	switch base.I32_wrap_i64(eg) {
	default:
	case 1, 2:
		goto k
	case 3:
		goto aT
	}
	eh = base.I64_reinterpret_f64(p)
	if 18444492273895866367 < uint64(eh) {
		goto aU
	}
	ei = eh
aV:
	ah = ei
t:
	gy = *(*int32)(unsafe.Add(a, _consts[1]))
	cu = gy + D
	*(*int32)(unsafe.Add(a, uint32(cu))) = 2
	if ah == 0 {
		goto aW
	}
	ek = ah
aX:
	*(*int64)(unsafe.Add(a, uint32(cu+8)+16)) = ek
	*(*int32)(unsafe.Add(a, uint32(W))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_u(D)
	el = 72
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = el
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = el
	hH = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = hH
	Fn1479(m, b+1232, b+160)
	a = m.M
	gz = m.ExcPending
	if gz != 0 {
		goto a
	}
	hI = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, _consts[88])) = hI
	hJ = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, _consts[89])) = hJ
	m.G0 = b + 1376
	return
I:
	eO = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	w = *(*int64)(unsafe.Add(a, uint32(bd+eO+t<<3)))
	if w == 0 {
		cE = 0
		*(*int64)(unsafe.Add(a, uint32(f)+8)) = cE
		*(*int64)(unsafe.Add(a, uint32(f))) = cE
		goto b
	}
	if !(18444492273895866367 < uint64(w)) {
		*(*int64)(unsafe.Add(a, uint32(f)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(f))) = w
		goto b
	}
	if w&4398046511104 != 0 {
		Fn3675(m, f, w)
		a = m.M
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = int64(uint64(w)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(f))) = base.F64_convert_i32_u(base.I32_wrap_i64(w))
	goto b
K:
	gX = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = gX
	gY = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = gY
	gZ = *(*int64)(unsafe.Add(a, _consts[56]))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = gZ
	g0 = *(*int64)(unsafe.Add(a, _consts[55]))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = g0
	Fn1759(m, b+1232, b+128, b+112)
	a = m.M
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = g1
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = g2
	goto L
N:
	e4 = Fn3696(m, bf, 37)
	a = m.M
	y = e4
	goto O
P:
	*(*uint16)(unsafe.Add(a, uint32(u)+6)) = uint16(bm)
	goto Q
R:
	fp = Fn3696(m, br, 72)
	a = m.M
	q = fp
	goto S
T:
	fv = Fn3696(m, bu, 72)
	a = m.M
	z = fv
	goto U
c:
	Y = cX<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto l
V:
	if base.F64_ge(g, float64(0)) == 0 {
		goto aY
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto c
	}
aY:
	if base.F64_ge(g, float64(2.251799813685248e+15)) == 0 {
		goto u
	}
	if base.F64_lt(g, float64(2.251804108652544e+15)) == 0 {
		goto u
	}
	bz = base.I32_trunc_sat_f64_u(base.F64_add(g, float64(-2.251799813685248e+15)))
aZ:
	Y = base.I64_extend_i32_u(bz) | -2212217395085312
	goto l
W:
	c0 = 9221120237041090560
	goto X
u:
	fy = 0
	bx = Fn3674(m, fy, 4)
	a = m.M
	fz = *(*int32)(unsafe.Add(a, _consts[1]))
	ao = bx + fz
	c1 = base.I64_trunc_sat_f64_u(base.F64_abs(g))
	*(*int64)(unsafe.Add(a, uint32(ao)+8)) = c1
	*(*int32)(unsafe.Add(a, uint32(ao))) = base.F64_lt(g, float64(0))
	if uint64(c1) < 4294967296 {
		goto a0
	}
	by = 2
a1:
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = by
	bz = bx
	goto aZ
a0:
	by = 1
	goto a1
Y:
	c2 = -2243003720663040
	goto Z
aa:
	fF = Fn3696(m, bC, 72)
	a = m.M
	A = fF
	goto ab
d:
	Z = c6<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(h)) | -2251799813685248
	goto m
ac:
	if base.F64_ge(h, float64(0)) == 0 {
		goto a2
	}
	if base.F64_lt(h, float64(4.294967296e+09)) != 0 {
		goto d
	}
a2:
	if base.F64_ge(h, float64(2.251799813685248e+15)) == 0 {
		goto v
	}
	if base.F64_lt(h, float64(2.251804108652544e+15)) == 0 {
		goto v
	}
	bH = base.I32_trunc_sat_f64_u(base.F64_add(h, float64(-2.251799813685248e+15)))
a3:
	Z = base.I64_extend_i32_u(bH) | -2212217395085312
	goto m
ad:
	c9 = 9221120237041090560
	goto ae
v:
	fI = 0
	bF = Fn3674(m, fI, 4)
	a = m.M
	fJ = *(*int32)(unsafe.Add(a, _consts[1]))
	aq = bF + fJ
	da = base.I64_trunc_sat_f64_u(base.F64_abs(h))
	*(*int64)(unsafe.Add(a, uint32(aq)+8)) = da
	*(*int32)(unsafe.Add(a, uint32(aq))) = base.F64_lt(h, float64(0))
	if uint64(da) < 4294967296 {
		goto a4
	}
	bG = 2
a5:
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = bG
	bH = bF
	goto a3
a4:
	bG = 1
	goto a5
af:
	db = -2243003720663040
	goto ag
ah:
	fP = Fn3696(m, bK, 72)
	a = m.M
	B = fP
	goto ai
e:
	aa = df<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(i)) | -2251799813685248
	goto n
aj:
	if base.F64_ge(i, float64(0)) == 0 {
		goto a6
	}
	if base.F64_lt(i, float64(4.294967296e+09)) != 0 {
		goto e
	}
a6:
	if base.F64_ge(i, float64(2.251799813685248e+15)) == 0 {
		goto w
	}
	if base.F64_lt(i, float64(2.251804108652544e+15)) == 0 {
		goto w
	}
	bP = base.I32_trunc_sat_f64_u(base.F64_add(i, float64(-2.251799813685248e+15)))
a7:
	aa = base.I64_extend_i32_u(bP) | -2212217395085312
	goto n
ak:
	di = 9221120237041090560
	goto al
w:
	fS = 0
	bN = Fn3674(m, fS, 4)
	a = m.M
	fT = *(*int32)(unsafe.Add(a, _consts[1]))
	as = bN + fT
	dj = base.I64_trunc_sat_f64_u(base.F64_abs(i))
	*(*int64)(unsafe.Add(a, uint32(as)+8)) = dj
	*(*int32)(unsafe.Add(a, uint32(as))) = base.F64_lt(i, float64(0))
	if uint64(dj) < 4294967296 {
		goto a8
	}
	bO = 2
a9:
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = bO
	bP = bN
	goto a7
a8:
	bO = 1
	goto a9
am:
	dk = -2243003720663040
	goto an
ao:
	fY = Fn3696(m, bT, 72)
	a = m.M
	C = fY
	goto ap
f:
	ab = do<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(j)) | -2251799813685248
	goto o
aq:
	if base.F64_ge(j, float64(0)) == 0 {
		goto ba
	}
	if base.F64_lt(j, float64(4.294967296e+09)) != 0 {
		goto f
	}
ba:
	if base.F64_ge(j, float64(2.251799813685248e+15)) == 0 {
		goto x
	}
	if base.F64_lt(j, float64(2.251804108652544e+15)) == 0 {
		goto x
	}
	bY = base.I32_trunc_sat_f64_u(base.F64_add(j, float64(-2.251799813685248e+15)))
bb:
	ab = base.I64_extend_i32_u(bY) | -2212217395085312
	goto o
ar:
	dr = 9221120237041090560
	goto as
x:
	f1 = 0
	bW = Fn3674(m, f1, 4)
	a = m.M
	f2 = *(*int32)(unsafe.Add(a, _consts[1]))
	au = bW + f2
	ds = base.I64_trunc_sat_f64_u(base.F64_abs(j))
	*(*int64)(unsafe.Add(a, uint32(au)+8)) = ds
	*(*int32)(unsafe.Add(a, uint32(au))) = base.F64_lt(j, float64(0))
	if uint64(ds) < 4294967296 {
		goto bc
	}
	bX = 2
bd:
	*(*int32)(unsafe.Add(a, uint32(au)+4)) = bX
	bY = bW
	goto bb
bc:
	bX = 1
	goto bd
at:
	dt = -2243003720663040
	goto au
av:
	gc = Fn3696(m, b2, b0)
	a = m.M
	v = gc
	goto aw
g:
	ad = dI<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(k)) | -2251799813685248
	goto p
ax:
	if base.F64_ge(k, float64(0)) == 0 {
		goto be
	}
	if base.F64_lt(k, float64(4.294967296e+09)) != 0 {
		goto g
	}
be:
	if base.F64_ge(k, float64(2.251799813685248e+15)) == 0 {
		goto y
	}
	if base.F64_lt(k, float64(2.251804108652544e+15)) == 0 {
		goto y
	}
	b6 = base.I32_trunc_sat_f64_u(base.F64_add(k, float64(-2.251799813685248e+15)))
bf:
	ad = base.I64_extend_i32_u(b6) | -2212217395085312
	goto p
ay:
	dL = 9221120237041090560
	goto az
y:
	gd = 0
	b4 = Fn3674(m, gd, 4)
	a = m.M
	ge = *(*int32)(unsafe.Add(a, _consts[1]))
	aw = b4 + ge
	dM = base.I64_trunc_sat_f64_u(base.F64_abs(k))
	*(*int64)(unsafe.Add(a, uint32(aw)+8)) = dM
	*(*int32)(unsafe.Add(a, uint32(aw))) = base.F64_lt(k, float64(0))
	if uint64(dM) < 4294967296 {
		goto bg
	}
	b5 = 2
bh:
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = b5
	b6 = b4
	goto bf
bg:
	b5 = 1
	goto bh
aA:
	dN = -2243003720663040
	goto aB
h:
	ae = dQ<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(l)) | -2251799813685248
	goto q
aC:
	if base.F64_ge(l, float64(0)) == 0 {
		goto bi
	}
	if base.F64_lt(l, float64(4.294967296e+09)) != 0 {
		goto h
	}
bi:
	if base.F64_ge(l, float64(2.251799813685248e+15)) == 0 {
		goto z
	}
	if base.F64_lt(l, float64(2.251804108652544e+15)) == 0 {
		goto z
	}
	cb = base.I32_trunc_sat_f64_u(base.F64_add(l, float64(-2.251799813685248e+15)))
bj:
	ae = base.I64_extend_i32_u(cb) | -2212217395085312
	goto q
aD:
	dT = 9221120237041090560
	goto aE
z:
	gh = 0
	b9 = Fn3674(m, gh, 4)
	a = m.M
	gi = *(*int32)(unsafe.Add(a, _consts[1]))
	ax = b9 + gi
	dU = base.I64_trunc_sat_f64_u(base.F64_abs(l))
	*(*int64)(unsafe.Add(a, uint32(ax)+8)) = dU
	*(*int32)(unsafe.Add(a, uint32(ax))) = base.F64_lt(l, float64(0))
	if uint64(dU) < 4294967296 {
		goto bk
	}
	ca = 2
bl:
	*(*int32)(unsafe.Add(a, uint32(ax)+4)) = ca
	cb = b9
	goto bj
bk:
	ca = 1
	goto bl
aF:
	dV = -2243003720663040
	goto aG
i:
	af = dY<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(n)) | -2251799813685248
	goto r
aH:
	if base.F64_ge(n, float64(0)) == 0 {
		goto bm
	}
	if base.F64_lt(n, float64(4.294967296e+09)) != 0 {
		goto i
	}
bm:
	if base.F64_ge(n, float64(2.251799813685248e+15)) == 0 {
		goto A
	}
	if base.F64_lt(n, float64(2.251804108652544e+15)) == 0 {
		goto A
	}
	cg = base.I32_trunc_sat_f64_u(base.F64_add(n, float64(-2.251799813685248e+15)))
bn:
	af = base.I64_extend_i32_u(cg) | -2212217395085312
	goto r
aI:
	d1 = 9221120237041090560
	goto aJ
A:
	gk = 0
	ce = Fn3674(m, gk, 4)
	a = m.M
	gl = *(*int32)(unsafe.Add(a, _consts[1]))
	ay = ce + gl
	d2 = base.I64_trunc_sat_f64_u(base.F64_abs(n))
	*(*int64)(unsafe.Add(a, uint32(ay)+8)) = d2
	*(*int32)(unsafe.Add(a, uint32(ay))) = base.F64_lt(n, float64(0))
	if uint64(d2) < 4294967296 {
		goto bo
	}
	cf = 2
bp:
	*(*int32)(unsafe.Add(a, uint32(ay)+4)) = cf
	cg = ce
	goto bn
bo:
	cf = 1
	goto bp
aK:
	d3 = -2243003720663040
	goto aL
aM:
	gr = Fn3696(m, ck, ci)
	a = m.M
	D = gr
	goto aN
j:
	ag = d7<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(o)) | -2251799813685248
	goto s
aO:
	if base.F64_ge(o, float64(0)) == 0 {
		goto bq
	}
	if base.F64_lt(o, float64(4.294967296e+09)) != 0 {
		goto j
	}
bq:
	if base.F64_ge(o, float64(2.251799813685248e+15)) == 0 {
		goto B
	}
	if base.F64_lt(o, float64(2.251804108652544e+15)) == 0 {
		goto B
	}
	co = base.I32_trunc_sat_f64_u(base.F64_add(o, float64(-2.251799813685248e+15)))
br:
	ag = base.I64_extend_i32_u(co) | -2212217395085312
	goto s
aP:
	ea = 9221120237041090560
	goto aQ
B:
	gs = 0
	cm = Fn3674(m, gs, 4)
	a = m.M
	gt = *(*int32)(unsafe.Add(a, _consts[1]))
	aA = cm + gt
	eb = base.I64_trunc_sat_f64_u(base.F64_abs(o))
	*(*int64)(unsafe.Add(a, uint32(aA)+8)) = eb
	*(*int32)(unsafe.Add(a, uint32(aA))) = base.F64_lt(o, float64(0))
	if uint64(eb) < 4294967296 {
		goto bs
	}
	cn = 2
bt:
	*(*int32)(unsafe.Add(a, uint32(aA)+4)) = cn
	co = cm
	goto br
bs:
	cn = 1
	goto bt
aR:
	ec = -2243003720663040
	goto aS
k:
	ah = ef<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(p)) | -2251799813685248
	goto t
aT:
	if base.F64_ge(p, float64(0)) == 0 {
		goto bu
	}
	if base.F64_lt(p, float64(4.294967296e+09)) != 0 {
		goto k
	}
bu:
	if base.F64_ge(p, float64(2.251799813685248e+15)) == 0 {
		goto C
	}
	if base.F64_lt(p, float64(2.251804108652544e+15)) == 0 {
		goto C
	}
	ct = base.I32_trunc_sat_f64_u(base.F64_add(p, float64(-2.251799813685248e+15)))
bv:
	ah = base.I64_extend_i32_u(ct) | -2212217395085312
	goto t
aU:
	ei = 9221120237041090560
	goto aV
C:
	gw = 0
	cr = Fn3674(m, gw, 4)
	a = m.M
	gx = *(*int32)(unsafe.Add(a, _consts[1]))
	aB = cr + gx
	ej = base.I64_trunc_sat_f64_u(base.F64_abs(p))
	*(*int64)(unsafe.Add(a, uint32(aB)+8)) = ej
	*(*int32)(unsafe.Add(a, uint32(aB))) = base.F64_lt(p, float64(0))
	if uint64(ej) < 4294967296 {
		goto bw
	}
	cs = 2
bx:
	*(*int32)(unsafe.Add(a, uint32(aB)+4)) = cs
	ct = cr
	goto bv
bw:
	cs = 1
	goto bx
aW:
	ek = -2243003720663040
	goto aX
}
func Fn1512(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, U, V, bx, by, W, bz, bA, X, Y, bB, bC, bD, bE, bF, bG int64
	var Z, aa, bH, bI, ab, ac, bJ, ad, ae, bK, bL, bM, bN, bO, bP, af int64
	var bQ, bR, bS, j, bT, bU, k, ag, ah, bV, bW, bX, ai, l, aj, bY int64
	var bZ, b0, b1, ak, b2, b3, b4, al, n, am, an, b5, b6, b7, b8, o int64
	var ao, ap, b9, ca, cb, cc, aq, ar, cd, ce, cf, cg, ch, ci, as, at int64
	var cj, ck, cl, cm, au, cn, co, av, aw, ax, ay, p, az, aA, aB, cp int64
	var cq, cr, cs, ct, cu, cv, cw, cx, cy, aC, aD, cz, cA, cB, cC, cD int64
	var cE, aE, aF, cF, cG, cH, cI, aG, cJ, cK, aH, aI, aJ, aK, q, aL int64
	var aM, aN, cL, cM, cN, cO, cP, cQ, aO, cR, cS, aP, aQ, cT, cU, cV int64
	var cW, cX, cY int64
	var cZ, b, aR, aS, C, w, c0, c1, c2, c3, r, c4, aT, x, aU, aV int32
	var aW, D, y, c5, c6, c7, c8, s, c9, aX, z, aY, aZ, A, E, t int32
	var da, db, dc, dd, de, df, a0, f, a1, a2, a3, d, B, a4, a5, a6 int32
	var dg, a7, a8, dh, a9, ba, di, dj, dk, bb, dl, dm, F, dn, do, dp int32
	var G, dq, dr, bc, ds, dt, du, dv, H, bd, dw, dx, dy, I, dz, dA int32
	var be, g, bf, dB, dC, J, h, bg, dD, dE, bh, dF, K, dG, dH, dI int32
	var bi, dJ, dK, dL, e, bj, L, dM, dN, dO, dP, dQ, u, i, v, bk int32
	var N, dR, dS, dT, bl, dU, bm, O, dV, dW, dX, bn, dY, dZ, d0, d1 int32
	var d2, P, d3, d4, d5, bo, d6, d7, d8, d9, Q, ea, eb, ec, bp, ed int32
	var ee, ef, eg, eh, ei, ej, R, bq, ek int32
	var S, T, br, el, em, en, bs, eo, ep, eq, bt, bu, er, es, et, bv float64
	var bw, eu, ev float64
	_, _, _ = dz, dK, dP
	c = 0
	cZ = m.G0
	b = cZ - 976
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = c
	U = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+8)))
	if U == c {
		goto I
	}
	aR = int32(*(*uint8)(unsafe.Add(a, _consts[40])))
	aS = int32(*(*uint16)(unsafe.Add(a, uint32(aR<<1)+uint32(_consts[30]))))
	C = aR * 12
	w = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[31])))
	c0 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[32])))
	if uint32(c0) <= uint32(w) {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[31]))) = w + aS
	c1 = *(*int32)(unsafe.Add(a, _consts[33]))
	c2 = 72
	*(*uint8)(unsafe.Add(a, uint32(c1+int32(uint32(w)>>4)))) = uint8(c2)
	r = w
K:
	c4 = 0
	aT = *(*int32)(unsafe.Add(a, _consts[1]))
	x = aT + r
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = c4
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = 4
	aU = r + 16
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = aU
	*(*int32)(unsafe.Add(a, uint32(x))) = 0
	base.MemoryFill(m, aT+aU, int32(0), int32(32))
	aV = int32(*(*uint8)(unsafe.Add(a, _consts[40])))
	aW = int32(*(*uint16)(unsafe.Add(a, uint32(aV<<1)+uint32(_consts[30]))))
	D = aV * 12
	y = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[31])))
	c5 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[32])))
	if uint32(c5) <= uint32(y) {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[31]))) = y + aW
	c6 = *(*int32)(unsafe.Add(a, _consts[33]))
	c7 = 72
	*(*uint8)(unsafe.Add(a, uint32(c6+int32(uint32(y)>>4)))) = uint8(c7)
	s = y
M:
	c9 = 0
	aX = *(*int32)(unsafe.Add(a, _consts[1]))
	z = aX + s
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = c9
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = 4
	aY = s + 16
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = aY
	*(*int32)(unsafe.Add(a, uint32(z))) = 0
	base.MemoryFill(m, aX+aY, int32(0), int32(32))
	aZ = int32(*(*uint8)(unsafe.Add(a, _consts[29])))
	A = int32(*(*uint16)(unsafe.Add(a, uint32(aZ<<1)+uint32(_consts[30]))))
	E = aZ * 12
	t = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[31])))
	da = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[32])))
	if uint32(da) <= uint32(t) {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[31]))) = t + A
	db = *(*int32)(unsafe.Add(a, _consts[33]))
	dc = -2
	*(*uint8)(unsafe.Add(a, uint32(db+int32(uint32(t)>>4)))) = uint8(dc)
	if A == 0 {
		a0 = t
		goto x
	}
	dd = 0
	de = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, de+t, dd, A)
	f = t
O:
	if -1 < r {
		a3 = r
		goto P
	}
	S = base.F64_convert_i32_u(r)
	if base.F64_lt(S, float64(0)) != 0 {
		goto Q
	}
	a1 = 2147483647
R:
	if base.F64_ne(S, S) != 0 {
		goto S
	}
	a2 = a1
T:
	a3 = a2
P:
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	B = d + f
	*(*int32)(unsafe.Add(a, uint32(B))) = a3
	if -1 < s {
		a6 = s
		goto U
	}
	T = base.F64_convert_i32_u(s)
	if base.F64_lt(T, float64(0)) != 0 {
		goto V
	}
	a4 = 2147483647
W:
	if base.F64_ne(T, T) != 0 {
		goto X
	}
	a5 = a4
Y:
	a6 = a5
U:
	V = 0
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = V
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = a6
	*(*int64)(unsafe.Add(a, uint32(B)+16)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = 12
	br = base.F64_convert_i32_u(f)
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = br
	if f == 0 {
		goto b
	}
	dg = 0
	a7 = *(*int32)(unsafe.Add(a, _consts[90]))
	if a7 == dg {
		goto b
	}
	a8 = int32(uint32(f) >> 4)
	if uint32(f) < uint32(a7) {
		goto Z
	}
	dh = *(*int32)(unsafe.Add(a, _consts[91]))
	a9 = int32(uint32(f) >> 5)
	ba = dh + a9&134217472 + a9&224
	bx = *(*int64)(unsafe.Add(a, uint32(ba)))
	by = *(*int64)(unsafe.Add(a, uint32(ba)+16))
	if bx&(int64(1)<<(uint(base.I64_extend_i32_u(a8))%64))&(by^-1) == 0 {
		goto aa
	}
Z:
	di = *(*int32)(unsafe.Add(a, _consts[92]))
	dj = 1
	*(*uint8)(unsafe.Add(a, uint32(di+int32(uint32(f)>>9)))) = uint8(dj)
aa:
	dk = *(*int32)(unsafe.Add(a, _consts[33]))
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(dk+a8))))
	if bb == 12 {
		goto b
	}
	if bb == 246 {
		goto b
	}
	dl = 12
	dm = *(*int32)(unsafe.Add(a, _consts[93]))
	F = int32(uint32(f) >> 13)
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(dm+F))))
	switch dn + -1 {
	case 0:
		goto ab
	case 1:
		goto ac
	default:
	}
b:
	W = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if W == 0 {
		goto d
	}
	if W != 7 {
		goto ad
	}
	el = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.I32_trunc_sat_f64_u(el) == 0 {
		goto d
	}
ad:
	if U != 6 {
		goto ae
	}
	em = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(em) == 73744 {
		goto e
	}
ae:
	bz = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bA
	X = 4645322278144311296
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = X
	Y = 195
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = Y
	bB = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = Y
	Fn1777(m, b+960, b+608, b+592, 132808088)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+968))
	if H&-129 == 67 {
		goto e
	}
	if H < 6 {
		goto e
	}
	en = *(*float64)(unsafe.Add(a, uint32(b)+960))
	bd = 0
	if base.B2i32(H != 7)|base.B2i32(base.I32_trunc_sat_f64_u(en) != bd) == bd {
		goto e
	}
	bD = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bG
	Fn1786(m, b+928, b+576, b+560)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
e:
	Z = 4659096959817089024
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = Z
	aa = 195
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = aa
	bH = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aa
	Fn1759(m, b+960, b+544, b+528)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+968))
	if base.I32_wrap_i64(ab) != 6 {
		goto af
	}
	bs = *(*float64)(unsafe.Add(a, uint32(b)+960))
	ac = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ac
	bJ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bJ
	ad = 0
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = ad
	ae = ac & 4294967295
	if ae == 72 {
		goto ag
	}
	bK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bL
	Fn1507(m, b+896, b+512)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	bM = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bN
	I = b + 496
	dz = 0
	dA = m.G0
	be = 48
	g = dA - be
	m.G0 = g
	eo = *(*float64)(unsafe.Add(a, uint32(I)))
	bO = *(*int64)(unsafe.Add(a, _consts[94]))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = bO
	bP = *(*int64)(unsafe.Add(a, _consts[95]))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = bP
	bf = base.I32_trunc_sat_f64_u(eo)
	Fn3771(m, bf, 4, g+16)
	a = m.M
	dB = *(*int32)(unsafe.Add(a, _consts[96]))
	dC = *(*int32)(unsafe.Add(a, _consts[97]))
	*(*float64)(unsafe.Add(a, uint32(g)+32)) = base.F64_convert_i32_s(dB - dC)
	af = 1
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = af
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = af
	bQ = *(*int64)(unsafe.Add(a, uint32(g)+32))
	*(*int64)(unsafe.Add(a, uint32(g))) = bQ
	Fn3771(m, bf, 5, g)
	a = m.M
	bR = *(*int64)(unsafe.Add(a, uint32(I)+8))
	*(*int64)(unsafe.Add(a, _consts[94])) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(I)))
	*(*int64)(unsafe.Add(a, _consts[95])) = bS
	m.G0 = g + be
ag:
	ep = *(*float64)(unsafe.Add(a, uint32(l0)))
	J = d + base.I32_trunc_sat_f64_u(ep)
	h = 0
y:
	if ae != 72 {
		goto ah
	}
	bg = *(*int32)(unsafe.Add(a, uint32(J)))
	if bg <= h {
		goto i
	}
	if uint32(bg) <= uint32(h) {
		goto j
	}
	dD = *(*int32)(unsafe.Add(a, uint32(J)+8))
	if uint32(dD) <= uint32(h) {
		goto j
	}
	dE = *(*int32)(unsafe.Add(a, uint32(J)+4))
	j = *(*int64)(unsafe.Add(a, uint32(d+dE+h<<3)))
	if j == 0 {
		goto j
	}
	if 18444492273895866367 < uint64(j) {
		goto ai
	}
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = j
k:
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = b3
	u = h + 1
l:
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = b4
	al = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = al
	i = base.I32_wrap_i64(al)
	if i&-129 == 67 {
		goto m
	}
	if i < 6 {
		goto m
	}
	et = *(*float64)(unsafe.Add(a, uint32(b)+880))
	v = base.I32_trunc_sat_f64_u(et)
	if base.B2i32(i == 7)&base.B2i32(v == 0) != 0 {
		goto m
	}
	if base.I32_trunc_sat_f64_u(bs) != 74656 {
		goto aj
	}
	bk = i + -67
	switch bk {
	case 0:
		goto z
	case 1, 2, 3, 4:
		goto ak
	case 5:
		goto al
	default:
	}
	if i == 195 {
		goto z
	}
ak:
	am = 0
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = am
	an = 1
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = an
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = b6
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = an
	Fn1759(m, b+960, b+208, b+192)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = b8
am:
	cD = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = cE
	switch bk {
	case 0:
		goto A
	case 1, 2, 3, 4:
		goto an
	case 5:
		goto B
	default:
	}
	if i == 195 {
		goto A
	}
an:
	aE = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = aE
	aF = 1
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aF
	cF = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cG
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aF
	Fn1759(m, b+960, b+144, b+128)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	cH = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = cI
C:
	ed = *(*int32)(unsafe.Add(a, uint32(b)+920))
	if ed != 12 {
		goto ao
	}
	cL = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cQ
	Fn1591(m, b+960, b+112, b+96, b+80)
	a = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	h = u
	goto y
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 12
	*(*float64)(unsafe.Add(a, uint32(l0))) = br
	aO = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if 1 < uint64(aO+-1) {
		goto ap
	}
	bv = *(*float64)(unsafe.Add(a, uint32(l1)))
	bw = float64(0)
	if base.F64_gt(bv, bw)|base.F64_lt(bv, bw) == 1 {
		goto n
	}
c:
	m.G0 = b + 976
	return
I:
	Fn3694(m, 42, 26728)
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
J:
	c3 = Fn3696(m, aS, 72)
	a = m.M
	r = c3
	goto K
L:
	c8 = Fn3696(m, aW, 72)
	a = m.M
	s = c8
	goto M
x:
	f = a0
	goto O
N:
	df = Fn3696(m, A, 0)
	a = m.M
	a0 = df
	goto x
Q:
	a1 = -2147483648
	goto R
S:
	a2 = 0
	goto T
V:
	a4 = -2147483648
	goto W
X:
	a5 = 0
	goto Y
D:
	du = *(*int32)(unsafe.Add(a, _consts[33]))
	*(*uint8)(unsafe.Add(a, uint32(du+int32(uint32(f)>>4)))) = uint8(dl)
	goto b
ac:
	if f&8191 != 0 {
		goto b
	}
	goto D
ab:
	do = 0
	dp = *(*int32)(unsafe.Add(a, _consts[98]))
	G = dp + F*12
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(G)+2)))
	if dq&8 == do {
		bc = F
		goto aq
	}
	dr = *(*int32)(unsafe.Add(a, uint32(G)+8))
	bc = dr
aq:
	ds = int32(*(*uint16)(unsafe.Add(a, uint32(G))))
	dt = base.I32_rem_u_s(f-bc<<13, ds)
	if dt == 0 {
		goto D
	}
	goto b
a:
	return
af:
	Fn3694(m, 42, 26768)
	a = m.M
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	Fn3694(m, 42, 26840)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	ak = 0
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = ak
	goto k
i:
	bX = *(*int64)(unsafe.Add(a, uint32(b)+904))
	if bX != 0 {
		goto ar
	}
	er = *(*float64)(unsafe.Add(a, uint32(b)+896))
	if base.I32_trunc_sat_f64_u(er) == 0 {
		goto d
	}
ar:
	dK = 0
	dL = m.G0
	e = dL - 16
	m.G0 = e
	bj = *(*int32)(unsafe.Add(a, _consts[1]))
	es = *(*float64)(unsafe.Add(a, _consts[95]))
	L = bj + base.I32_trunc_sat_f64_u(es)
	dM = *(*int32)(unsafe.Add(a, uint32(L)))
	if uint32(dM) < 5 {
		goto as
	}
	dN = *(*int32)(unsafe.Add(a, uint32(L)+8))
	if 4 < uint32(dN) {
		goto at
	}
as:
	ai = 0
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = ai
	*(*int64)(unsafe.Add(a, uint32(e))) = ai
f:
	dP = 0
	bY = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, _consts[94])) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, _consts[95])) = bZ
	m.G0 = e + 16
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = b1
	Fn1589(m, b+960, b+448)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	goto d
ah:
	bT = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bU
	Fn1681(m, b+864, b+480)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	eq = *(*float64)(unsafe.Add(a, uint32(b)+896))
	K = d + base.I32_trunc_sat_f64_u(eq)
	dG = *(*int32)(unsafe.Add(a, uint32(K)))
	if uint32(dG) < 3 {
		goto o
	}
	dH = *(*int32)(unsafe.Add(a, uint32(K)+8))
	if uint32(dH) <= 2 {
		goto o
	}
	dI = *(*int32)(unsafe.Add(a, uint32(K)+4))
	k = *(*int64)(unsafe.Add(a, uint32(d+dI)+16))
	if k == 0 {
		goto o
	}
	if 18444492273895866367 < uint64(k) {
		goto au
	}
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = k
p:
	ah = *(*int64)(unsafe.Add(a, uint32(b)+760))
	if 1 < uint64(ah+-1) {
		goto av
	}
	bt = *(*float64)(unsafe.Add(a, uint32(b)+752))
	bu = float64(0)
	if base.F64_gt(bt, bu)|base.F64_lt(bt, bu) != 1 {
		u = h
		goto l
	}
	goto i
ai:
	if j&4398046511104 != 0 {
		bh = b + 960
		*(*int64)(unsafe.Add(a, uint32(bh)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(bh))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(j)), float64(2.251799813685248e+15))
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = int64(uint64(j)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	goto k
o:
	ag = 0
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = ag
	goto p
au:
	if k&4398046511104 != 0 {
		bi = b + 752
		*(*int64)(unsafe.Add(a, uint32(bi)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(bi))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
		goto p
	}
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = int64(uint64(k)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	goto p
av:
	if ah == 0 {
		u = h
		goto l
	}
	bV = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bW
	dJ = Fn3680(m, b+464)
	a = m.M
	if dJ == 0 {
		u = h
		goto l
	}
	goto i
at:
	dO = *(*int32)(unsafe.Add(a, uint32(L)+4))
	l = *(*int64)(unsafe.Add(a, uint32(bj+dO)+32))
	if l == 0 {
		aj = 0
		*(*int64)(unsafe.Add(a, uint32(e)+8)) = aj
		*(*int64)(unsafe.Add(a, uint32(e))) = aj
		goto f
	}
	if !(18444492273895866367 < uint64(l)) {
		*(*int64)(unsafe.Add(a, uint32(e)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(e))) = l
		goto f
	}
	if l&4398046511104 != 0 {
		Fn3675(m, e, l)
		a = m.M
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = int64(uint64(l)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(e))) = base.F64_convert_i32_u(base.I32_wrap_i64(l))
	goto f
B:
	Q = d + v
	ea = *(*int32)(unsafe.Add(a, uint32(Q)))
	if uint32(ea) < 2 {
		goto q
	}
	eb = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	if uint32(eb) <= 1 {
		goto q
	}
	ec = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	q = *(*int64)(unsafe.Add(a, uint32(d+ec)+8))
	if q == 0 {
		goto q
	}
	if 18444492273895866367 < uint64(q) {
		goto aw
	}
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = q
r:
	aM = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = aM
	goto C
g:
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = aJ
	goto B
s:
	aI = 0
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = aI
	goto g
z:
	aC = 0
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = aC
	aD = 1
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = aD
	cz = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cA
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aD
	Fn1679(m, b+960, b+240, b+224)
	a = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	cB = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = cC
	goto am
t:
	cp = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cw
	Fn2469(m, b+960, b+304, b+288, b+272, b+256)
	a = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	cx = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = cy
	h = u
	goto y
E:
	P = d + v
	d3 = *(*int32)(unsafe.Add(a, uint32(P)))
	if uint32(d3) < 2 {
		goto u
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(P)+8))
	if uint32(d4) <= 1 {
		goto u
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(P)+4))
	p = *(*int64)(unsafe.Add(a, uint32(d+d5)+8))
	if p == 0 {
		goto u
	}
	if 18444492273895866367 < uint64(p) {
		goto ax
	}
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = p
v:
	aA = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = aA
	goto t
h:
	ax = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = ax
	goto E
w:
	aw = 0
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = aw
	goto h
F:
	ch = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = ci
	switch bm {
	case 0:
		goto G
	case 1, 2, 3, 4:
		goto ay
	case 5:
		goto E
	default:
	}
	if i == 195 {
		goto G
	}
ay:
	as = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = as
	at = 1
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = at
	cj = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ck
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = at
	Fn1759(m, b+960, b+336, b+320)
	a = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	cl = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = cm
	goto t
H:
	aq = 0
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = aq
	ar = 1
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = ar
	cd = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ce
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ar
	Fn1679(m, b+960, b+432, b+416)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	cf = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = cg
	goto F
m:
	Fn3694(m, 42, 26808)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = ab
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = bs
	bm = i + -67
	switch bm {
	case 0:
		goto H
	case 1, 2, 3, 4:
		goto az
	case 5:
		goto aA
	default:
	}
	if i == 195 {
		goto H
	}
az:
	ao = 0
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = ao
	ap = 1
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = ap
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ca
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ap
	Fn1759(m, b+960, b+400, b+384)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	cb = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = cc
	goto F
al:
	N = d + v
	dR = *(*int32)(unsafe.Add(a, uint32(N)))
	if dR == 0 {
		goto s
	}
	dS = *(*int32)(unsafe.Add(a, uint32(N)+8))
	if dS == 0 {
		goto s
	}
	dT = *(*int32)(unsafe.Add(a, uint32(N)+4))
	n = *(*int64)(unsafe.Add(a, uint32(d+dT)))
	if n == 0 {
		goto s
	}
	if !(18444492273895866367 < uint64(n)) {
		*(*int64)(unsafe.Add(a, uint32(b)+968)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+960)) = n
		goto g
	}
	if n&4398046511104 != 0 {
		bl = b + 960
		*(*int64)(unsafe.Add(a, uint32(bl)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(bl))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(n)), float64(2.251799813685248e+15))
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = int64(uint64(n)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = base.F64_convert_i32_u(base.I32_wrap_i64(n))
	goto g
aA:
	O = d + v
	dV = *(*int32)(unsafe.Add(a, uint32(O)))
	if dV == 0 {
		goto w
	}
	dW = *(*int32)(unsafe.Add(a, uint32(O)+8))
	if dW == 0 {
		goto w
	}
	dX = *(*int32)(unsafe.Add(a, uint32(O)+4))
	o = *(*int64)(unsafe.Add(a, uint32(d+dX)))
	if o == 0 {
		goto w
	}
	if !(18444492273895866367 < uint64(o)) {
		*(*int64)(unsafe.Add(a, uint32(b)+968)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+960)) = o
		goto h
	}
	if o&4398046511104 != 0 {
		bn = b + 960
		*(*int64)(unsafe.Add(a, uint32(bn)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(bn))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(o)), float64(2.251799813685248e+15))
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = int64(uint64(o)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = base.F64_convert_i32_u(base.I32_wrap_i64(o))
	goto h
G:
	au = 1
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = au
	cn = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = co
	av = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = au
	Fn1679(m, b+800, b+368, b+352)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	goto t
u:
	az = 0
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = az
	goto v
ax:
	if p&4398046511104 != 0 {
		bo = b + 960
		*(*int64)(unsafe.Add(a, uint32(bo)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(bo))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(p)), float64(2.251799813685248e+15))
		goto v
	}
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = int64(uint64(p)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = base.F64_convert_i32_u(base.I32_wrap_i64(p))
	goto v
A:
	aG = 1
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = aG
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cK
	aH = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aG
	Fn1679(m, b+832, b+176, b+160)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	goto C
q:
	aL = 0
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = aL
	goto r
aw:
	if q&4398046511104 != 0 {
		bp = b + 960
		*(*int64)(unsafe.Add(a, uint32(bp)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(bp))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(q)), float64(2.251799813685248e+15))
		goto r
	}
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = int64(uint64(q)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = base.F64_convert_i32_u(base.I32_wrap_i64(q))
	goto r
n:
	eu = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(eu) == 73744 {
		goto c
	}
	aP = 4645322278144311296
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = aP
	aQ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = aQ
	cT = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cU
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aQ
	Fn1777(m, b+960, b+48, b+32, 132808088)
	a = m.M
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+968))
	if R&-129 == 67 {
		goto c
	}
	if R < 6 {
		goto c
	}
	ev = *(*float64)(unsafe.Add(a, uint32(b)+960))
	bq = 0
	if base.B2i32(R != 7)|base.B2i32(base.I32_trunc_sat_f64_u(ev) != bq) == bq {
		goto c
	}
	cV = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b))) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cY
	Fn1786(m, b+928, b+16, b)
	a = m.M
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	goto c
ap:
	if aO == 0 {
		goto c
	}
	cR = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cS
	ei = Fn3680(m, b+64)
	a = m.M
	if ei == 0 {
		goto c
	}
	goto n
	goto n
}
func Fn1582(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var r, a5, a6, a7, a8, s, a9, ba, af, ag, bb, bc, t, bd, be, bf int64
	var bg, ah, ai, bh, bi, bj, bk, h, bl, bm, bn, bo, bp, bq, br, bs int64
	var bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI int64
	var bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, N, bU, bV, bW, bX int64
	var bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7, aj, b8, b9, ca, cb, cc int64
	var cd, ce, cf, cg, ch, ci, cj, ak, al, am, an, ck, ao, u, cl, cm int64
	var cn, co, cp, cq, cr, cs, ct, cu, cv, cw, cx, cy, cz, cA, cB, v int64
	var ap, cC, cD, cE, cF, cG, cH, cI, aq, ar, as, at, O, cJ, cK, P int64
	var au, cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW, av, aw, ax int64
	var ay, az int64
	var cX, b, Q, aA, w, cY, cZ, c0, c1, c2, c3, aB, c4, aC, c5, c6 int32
	var x, y, aD, c7, z, A, l, aE, aF, n, R, aG, aH, S, aI, aJ int32
	var aK, i, c8, c9, da, B, aL, db, C, D, o, aM, aN, p, T, aO int32
	var aP, U, aQ, aR, aS, q, V, W, X, aT, dc, dd, de, aU, aV, f int32
	var df, dg, dh, di, dj, dk, dl, aW, aX, Y, E, dm, dn, do, dp, F int32
	var dq, aY, G, aZ, dr, H, Z, ds, dt, aa, du, dv, dw, e, dx, dy int32
	var dz, dA, dB, dC, dD, dE, dF, dG, dH, dI, dJ, dK, dL, dM int32
	var dN, dO, I, a0, a1, J, a2, dP, ab, dQ, K, j, c, dR, L, k float64
	var d, ac, dS, g, a3, dT, dU, ad, ae, a4 float64
	r = 0
	cX = m.G0
	b = cX - 1008
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = r
	Q = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if Q&-129 == 67 {
		goto b
	}
	if Q < 6 {
		goto b
	}
	dN = *(*float64)(unsafe.Add(a, uint32(l2)))
	aA = 0
	if base.B2i32(Q != 7)|base.B2i32(base.I32_trunc_sat_f64_u(dN) != aA) == aA {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if w&-129 == 67 {
		goto c
	}
	if w < 6 {
		goto c
	}
	dO = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.B2i32(w == 7)&base.B2i32(base.I32_trunc_sat_f64_u(dO) == 0) != 0 {
		goto c
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = a6
	a7 = *(*int64)(unsafe.Add(a, _consts[99]))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = a7
	a8 = *(*int64)(unsafe.Add(a, _consts[100]))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = a8
	Fn1802(m, b+992, b+864, b+848)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	I = *(*float64)(unsafe.Add(a, uint32(b)+992))
	s = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	if base.I32_wrap_i64(s) != 0 {
		goto y
	}
	if base.I32_trunc_sat_f64_u(I) == 0 {
		goto z
	}
y:
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = s
	if 1 < uint64(s+-1) {
		goto A
	}
	a0 = float64(0)
	J = base.F64_convert_i32_s(base.F64_gt(I, a0) | base.F64_lt(I, a0))
f:
	if base.F64_eq(J, float64(0)) != 0 {
		goto c
	}
	af = 4676900252094038016
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = af
	ag = 195
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = ag
	bb = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = ag
	Fn1802(m, b+992, b+816, b+800)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	if t == 0 {
		goto m
	}
	a2 = *(*float64)(unsafe.Add(a, uint32(b)+992))
	if t != 7 {
		goto B
	}
	if base.I32_trunc_sat_f64_u(a2) == 0 {
		goto m
	}
B:
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = t
	if t&4294967167 != 67 {
		goto C
	}
	bd = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = be
D:
	ah = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = ai
	Fn1686(m, b+992, b+768, 103)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	dP = *(*float64)(unsafe.Add(a, uint32(b)+992))
	if base.F64_eq(dP, float64(0)) != 0 {
		goto E
	}
c:
	bh = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = bi
	bj = *(*int64)(unsafe.Add(a, _consts[101]))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bj
	bk = *(*int64)(unsafe.Add(a, _consts[102]))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bk
	Fn1802(m, b+992, b+752, b+736)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	ab = *(*float64)(unsafe.Add(a, uint32(b)+992))
	h = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	if h == 1 {
		goto g
	}
	if base.I32_wrap_i64(h) != 6 {
		goto F
	}
	aB = base.I32_trunc_sat_f64_u(ab)
	if aB != 79608 {
		aC = aB
		goto n
	}
	bl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bq
	Fn1583(m, l0, b+96, b+80, b+64)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
h:
	m.G0 = b + 1008
	return
i:
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = P
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = ae
	au = 1
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = au
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = base.F64_convert_i32_s(aa)
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = au
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = base.F64_convert_i32_s(i)
	du = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if du != 195 {
		goto G
	}
	cL = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cQ
	Fn2108(m, b+960, b+176, b+160, b+144)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
o:
	av = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = ax
	Fn3780(m, b+992, b+128, b+112)
	a = m.M
	a4 = *(*float64)(unsafe.Add(a, uint32(b)+992))
	az = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	if az&-129 != 67 {
		goto p
	}
	e = base.I32_trunc_sat_f64_u(a4)
	dx = *(*int32)(unsafe.Add(a, _consts[2]))
	if dx != e {
		goto H
	}
	dy = 0
	*(*int32)(unsafe.Add(a, _consts[3])) = dy
H:
	dz = *(*int32)(unsafe.Add(a, _consts[4]))
	if dz != e {
		goto I
	}
	dA = 0
	*(*int32)(unsafe.Add(a, _consts[5])) = dA
I:
	dB = *(*int32)(unsafe.Add(a, _consts[6]))
	if dB != e {
		goto J
	}
	dC = 0
	*(*int32)(unsafe.Add(a, _consts[7])) = dC
J:
	dD = *(*int32)(unsafe.Add(a, _consts[8]))
	if dD != e {
		goto K
	}
	dE = 0
	*(*int32)(unsafe.Add(a, _consts[9])) = dE
K:
	dF = *(*int32)(unsafe.Add(a, _consts[10]))
	if dF != e {
		goto L
	}
	dG = 0
	*(*int32)(unsafe.Add(a, _consts[11])) = dG
L:
	dH = *(*int32)(unsafe.Add(a, _consts[12]))
	if dH != e {
		goto M
	}
	dI = 0
	*(*int32)(unsafe.Add(a, _consts[13])) = dI
M:
	dJ = *(*int32)(unsafe.Add(a, _consts[14]))
	if dJ != e {
		goto N
	}
	dK = 0
	*(*int32)(unsafe.Add(a, _consts[15])) = dK
N:
	dL = *(*int32)(unsafe.Add(a, _consts[16]))
	if dL != e {
		goto p
	}
	dM = 0
	*(*int32)(unsafe.Add(a, _consts[17])) = dM
p:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = az
	*(*float64)(unsafe.Add(a, uint32(l0))) = a4
	goto h
E:
	Fn3694(m, 42, 52496)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	Fn3694(m, 42, 52456)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	by = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if by&4294967167 == 67 {
		goto O
	}
	bz = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bz&4294967167 != 67 {
		goto P
	}
	bA = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = bB
Q:
	bE = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(l1))) = bF
O:
	x = *(*int32)(unsafe.Add(a, _consts[1]))
	dQ = *(*float64)(unsafe.Add(a, uint32(l1)))
	y = x + base.I32_trunc_sat_f64_u(dQ)
	aD = *(*int32)(unsafe.Add(a, uint32(y)))
	if aD != -1 {
		i = aD
		goto q
	}
	K = float64(0)
	c7 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	z = *(*int32)(unsafe.Add(a, uint32(y)+8))
	A = *(*int32)(unsafe.Add(a, uint32(x+(c7-z)+-4)))
	if A < 0 {
		c = K
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 83 <= l {
		goto R
	}
	n = 1
j:
	R = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if -1 < R {
		goto S
	}
	if A < z {
		c = K
		goto d
	}
	j = base.F64_floor(base.F64_div(base.F64_convert_i32_s(A-z), base.F64_convert_i32_u(n)))
	if base.F64_gt(j, float64(-2.147483649e+09)) == 0 {
		goto r
	}
	if base.F64_lt(j, float64(2.147483648e+09)) == 0 {
		goto r
	}
	S = base.I32_trunc_sat_f64_s(j)
T:
	if S < 0 {
		c = K
		goto d
	}
	aI = S
U:
	c = base.F64_convert_i32_u(aI)
d:
	if base.F64_gt(c, float64(-2.147483649e+09)) == 0 {
		goto s
	}
	if base.F64_lt(c, float64(2.147483648e+09)) == 0 {
		goto s
	}
	i = base.I32_trunc_sat_f64_s(c)
q:
	bG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bG&4294967167 != 67 {
		goto V
	}
	bH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = bI
W:
	bL = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(l2))) = bM
	c9 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if c9 == 6 {
		goto X
	}
	bN = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if bN&4294967167 != 67 {
		goto Y
	}
	bO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = bP
Z:
	bS = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(l3))) = bT
X:
	dR = *(*float64)(unsafe.Add(a, uint32(l2)))
	B = x + base.I32_trunc_sat_f64_u(dR)
	aL = *(*int32)(unsafe.Add(a, uint32(B)))
	if aL != -1 {
		q = aL
		goto t
	}
	L = float64(0)
	db = *(*int32)(unsafe.Add(a, uint32(B)+4))
	C = *(*int32)(unsafe.Add(a, uint32(B)+8))
	D = *(*int32)(unsafe.Add(a, uint32(x+(db-C)+-4)))
	if D < 0 {
		d = L
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if 83 <= o {
		goto aa
	}
	p = 1
k:
	T = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if -1 < T {
		goto ab
	}
	if D < C {
		d = L
		goto e
	}
	k = base.F64_floor(base.F64_div(base.F64_convert_i32_s(D-C), base.F64_convert_i32_u(p)))
	if base.F64_gt(k, float64(-2.147483649e+09)) == 0 {
		goto u
	}
	if base.F64_lt(k, float64(2.147483648e+09)) == 0 {
		goto u
	}
	U = base.I32_trunc_sat_f64_s(k)
ac:
	if U < 0 {
		d = L
		goto e
	}
	aQ = U
ad:
	d = base.F64_convert_i32_u(aQ)
e:
	if base.F64_gt(d, float64(-2.147483649e+09)) == 0 {
		goto v
	}
	if base.F64_lt(d, float64(2.147483648e+09)) == 0 {
		goto v
	}
	q = base.I32_trunc_sat_f64_s(d)
t:
	if i < 0 {
		goto w
	}
	V = 0
	N = 195
	W = V
	X = V
	ac = float64(0)
	aT = V
ae:
	if q != 0 {
		goto af
	}
	g = base.F64_convert_i32_s(W)
ag:
	if base.F64_gt(g, float64(-2.147483649e+09)) == 0 {
		goto x
	}
	if base.F64_lt(g, float64(2.147483648e+09)) == 0 {
		goto x
	}
	f = base.I32_trunc_sat_f64_s(g)
ah:
	if f == -1 {
		goto ai
	}
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = N
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = ac
	aj = 1
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = aj
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = base.F64_convert_i32_s(X)
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = aj
	a3 = base.F64_convert_i32_s(f)
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = a3
	df = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if df != 195 {
		goto aj
	}
	b8 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = cd
	Fn2108(m, b+960, b+528, b+512, b+496)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
ak:
	ak = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = am
	Fn3780(m, b+992, b+480, b+464)
	a = m.M
	ck = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = ck
	dT = *(*float64)(unsafe.Add(a, uint32(b)+992))
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = dT
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = a3
	di = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	ao = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = ao
	if di != 6 {
		goto al
	}
	u = 0
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = u
	cl = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cm
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = u
	cn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	co = *(*int64)(unsafe.Add(a, uint32(l2)))
	cp = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cq
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = co
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cn
	cr = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cs
	Fn3633(m, b+992, b+352, b+336, b+320, b+304, b+288)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	if ct&4294967167 != 67 {
		goto am
	}
	cu = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = cv
l:
	aq = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aq
	Fn3780(m, b+992, b+256, b+240)
	a = m.M
	O = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	ad = *(*float64)(unsafe.Add(a, uint32(b)+992))
	H = f + q
	if q != 0 {
		Z = H
		goto an
	}
	if i <= f {
		P = O
		aa = H
		ae = ad
		goto i
	}
	Z = f + 1
an:
	if Z <= i {
		N = O
		W = Z
		X = H
		ac = ad
		aT = 1
		goto ae
	}
	P = O
	aa = H
	ae = ad
	goto i
a:
	return
z:
	if w == 9 {
		goto ao
	}
	a1 = float64(0)
ap:
	J = a1
	goto f
A:
	if base.B2i32(s == 0) != 0 {
		J = base.F64_convert_i32_s(int32(0))
		goto f
	}
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = ba
	cZ = Fn3680(m, b+832)
	a = m.M
	J = base.F64_convert_i32_s(cZ)
	goto f
ao:
	a1 = float64(1)
	goto ap
C:
	bf = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = bg
	Fn1506(m, b+976, b+784)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	goto D
g:
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = h
	br = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bx
	Fn2469(m, l0, b+48, b+32, b+16, b)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	goto h
n:
	if h != 7 {
		goto g
	}
	if aC == 0 {
		goto b
	}
	goto g
F:
	if h == 0 {
		goto b
	}
	aC = base.I32_trunc_sat_f64_u(ab)
	goto n
P:
	bC = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bD
	Fn1506(m, b+992, b+720)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	goto Q
R:
	if !(85 <= uint32(l)) {
		n = 2
		goto j
	}
	if !(87 <= uint32(l)) {
		n = 4
		goto j
	}
	if l == 90 {
		goto aq
	}
	aE = 8
ar:
	if l == 89 {
		goto as
	}
	aF = aE
at:
	n = aF
	goto j
aq:
	aE = 4
	goto ar
as:
	aF = 2
	goto at
r:
	if base.F64_lt(j, float64(0)) != 0 {
		goto au
	}
	aG = 2147483647
av:
	if base.F64_ne(j, j) != 0 {
		goto aw
	}
	aH = aG
ax:
	S = aH
	goto T
S:
	if R*n+z <= A {
		aI = R
		goto U
	}
	c = K
	goto d
au:
	aG = -2147483648
	goto av
aw:
	aH = 0
	goto ax
s:
	if base.F64_lt(c, float64(0)) != 0 {
		goto ay
	}
	aJ = 2147483647
az:
	if base.F64_ne(c, c) != 0 {
		goto aA
	}
	aK = aJ
aB:
	i = aK
	goto q
ay:
	aJ = -2147483648
	goto az
aA:
	aK = 0
	goto aB
V:
	bJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bK
	Fn1506(m, b+992, b+704)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	goto W
Y:
	bQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bR
	Fn1506(m, b+992, b+688)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	goto Z
aa:
	if !(85 <= uint32(o)) {
		p = 2
		goto k
	}
	if !(87 <= uint32(o)) {
		p = 4
		goto k
	}
	if o == 90 {
		goto aC
	}
	aM = 8
aD:
	if o == 89 {
		goto aE
	}
	aN = aM
aF:
	p = aN
	goto k
aC:
	aM = 4
	goto aD
aE:
	aN = 2
	goto aF
u:
	if base.F64_lt(k, float64(0)) != 0 {
		goto aG
	}
	aO = 2147483647
aH:
	if base.F64_ne(k, k) != 0 {
		goto aI
	}
	aP = aO
aJ:
	U = aP
	goto ac
ab:
	if T*p+C <= D {
		aQ = T
		goto ad
	}
	d = L
	goto e
aG:
	aO = -2147483648
	goto aH
aI:
	aP = 0
	goto aJ
v:
	if base.F64_lt(d, float64(0)) != 0 {
		goto aK
	}
	aR = 2147483647
aL:
	if base.F64_ne(d, d) != 0 {
		goto aM
	}
	aS = aR
aN:
	q = aS
	goto t
aK:
	aR = -2147483648
	goto aL
aM:
	aS = 0
	goto aN
w:
	cJ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cK
	goto h
ai:
	if aT&1 != 0 {
		P = N
		aa = X
		ae = ac
		goto i
	}
	goto w
af:
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = base.F64_convert_i32_s(W)
	dc = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if dc != 195 {
		goto aO
	}
	bU = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bZ
	Fn1665(m, b+976, b+624, b+608, b+592)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
aP:
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = b7
	dS = *(*float64)(unsafe.Add(a, uint32(b)+928))
	g = dS
	goto ag
aO:
	b0 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = b5
	Fn1703(m, b+976, b+672, b+656, b+640)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	goto aP
x:
	if base.F64_lt(g, float64(0)) != 0 {
		goto aQ
	}
	aU = 2147483647
aR:
	if base.F64_ne(g, g) != 0 {
		goto aS
	}
	aV = aU
aT:
	f = aV
	goto ah
aQ:
	aU = -2147483648
	goto aR
aS:
	aV = 0
	goto aT
aj:
	ce = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = cj
	Fn2165(m, b+960, b+576, b+560, b+544)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	goto ak
al:
	cy = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = cz
	Fn1686(m, b+976, b+448, 36)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	dU = *(*float64)(unsafe.Add(a, uint32(b)+976))
	if base.F64_ne(dU, float64(0)) != 0 {
		goto aU
	}
	cA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = cB
	goto l
am:
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cx
	Fn1506(m, b+880, b+272)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	goto l
aU:
	aW = int32(*(*uint8)(unsafe.Add(a, _consts[40])))
	aX = int32(*(*uint16)(unsafe.Add(a, uint32(aW<<1)+uint32(_consts[30]))))
	Y = aW * 12
	E = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[31])))
	dm = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[32])))
	if uint32(dm) <= uint32(E) {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[31]))) = E + aX
	dn = *(*int32)(unsafe.Add(a, _consts[33]))
	do = 72
	*(*uint8)(unsafe.Add(a, uint32(dn+int32(uint32(E)>>4)))) = uint8(do)
	F = E
aW:
	dq = 0
	aY = *(*int32)(unsafe.Add(a, _consts[1]))
	G = aY + F
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = dq
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = 4
	aZ = F + 16
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = aZ
	*(*int32)(unsafe.Add(a, uint32(G))) = 0
	base.MemoryFill(m, aY+aZ, int32(0), int32(32))
	v = 0
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = v
	ap = 72
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = ap
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = base.F64_convert_i32_u(F)
	cC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	cF = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cF
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = cE
	cG = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cG
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = v
	cH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cI
	Fn1736(m, b+880, b+432, b+416, f, b+400, b+384, b+368)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	goto l
aV:
	dp = Fn3696(m, aX, 72)
	a = m.M
	F = dp
	goto aW
G:
	cR = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cW
	Fn2165(m, b+960, b+224, b+208, b+192)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	goto o
	goto o
}
func Fn1660(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn1909(m, b+480, b+320, b+304, b+288)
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
	gC = *(*int32)(unsafe.Add(a, _consts[1]))
	gD = *(*int32)(unsafe.Add(a, uint32(gC+base.I32_trunc_sat_f64_u(eS))))
	d = base.F64_convert_i32_u(gD)
b:
	cm = 195
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = cm
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = 4676946431582404608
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
	c = *(*int32)(unsafe.Add(a, _consts[1]))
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
	dC = *(*int32)(unsafe.Add(a, _consts[1]))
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
	gR = Fn3696(m, dM, 72)
	a = m.M
	h = gR
B:
	dP = 0
	dQ = *(*int32)(unsafe.Add(a, _consts[1]))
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
	gX = *(*int32)(unsafe.Add(a, _consts[90]))
	if gX != 0 {
		goto az
	}
	Fn3698(m)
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
	h6 = *(*int32)(unsafe.Add(a, _consts[90]))
	if h6 != 0 {
		goto aC
	}
	Fn3698(m)
	a = m.M
	goto E
u:
	Fn3694(m, 42, 4816)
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
	gE = *(*int32)(unsafe.Add(a, _consts[1]))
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
	du = *(*int32)(unsafe.Add(a, _consts[1]))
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
	cj = 4644900065679245312
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = cj
	ck = 195
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ck
	fi = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = fj
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cj
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ck
	Fn1759(m, b+512, b+272, b+256)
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
	Fn1514(m, b+512, b+240)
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
	gH = Fn3683(m, aU)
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
	gI = Fn3683(m, i)
	a = m.M
	dy = gI
	goto aI
ae:
	fp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = fq
	Fn1506(m, b+512, b+208)
	a = m.M
	gM = m.ExcPending
	if gM != 0 {
		goto a
	}
	goto af
ag:
	Fn3694(m, 45, 48856)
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
	gP = Fn3683(m, aX)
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
	gQ = Fn3683(m, j)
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
	Fn3764(m, base.I64_extend_i32_u(aq))
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
av:
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ar+23)>>3))+uint32(_consts[103]))))
	dO = int32(*(*uint16)(unsafe.Add(a, uint32(dN<<1)+uint32(_consts[30]))))
	bz = dN * 12
	as = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[31])))
	gS = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[32])))
	if !(uint32(gS) <= uint32(as)) {
		*(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[31]))) = as + dO
		gT = *(*int32)(unsafe.Add(a, _consts[33]))
		gU = 72
		*(*uint8)(unsafe.Add(a, uint32(gT+int32(uint32(as)>>4)))) = uint8(gU)
		h = as
		goto B
	}
	gV = Fn3696(m, dO, 72)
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
	Fn1762(m, b+512, b+176, b+160)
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
	hB = *(*int32)(unsafe.Add(a, _consts[90]))
	if hB != 0 {
		goto bf
	}
	Fn3698(m)
	a = m.M
	goto J
ay:
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(au+7)>>3))+uint32(_consts[103]))))
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(dU<<1)+uint32(_consts[30]))))
	bD = dU * 12
	y = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[31])))
	ha = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[32])))
	if uint32(ha) <= uint32(y) {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[31]))) = y + aw
	hb = 0
	hc = *(*int32)(unsafe.Add(a, _consts[33]))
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
	g7 = *(*int32)(unsafe.Add(a, _consts[104]))
	*(*int32)(unsafe.Add(a, uint32(w+16))) = g7
	*(*int32)(unsafe.Add(a, uint32(w))) = R
	fA = *(*int64)(unsafe.Add(a, _consts[105]))
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = int64(uint64(fA) >> 20)
	g8 = *(*int32)(unsafe.Add(a, _consts[106]))
	g9 = Fn3668(m, g8, 33562026, w)
	a = m.M
	Fn2089(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	m.G0 = w + 32
	goto bh
bj:
	*(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[31]))) = x + av
	g2 = *(*int32)(unsafe.Add(a, _consts[33]))
	g3 = -2
	*(*uint8)(unsafe.Add(a, uint32(g2+int32(uint32(x)>>4)))) = uint8(g3)
	if av == 0 {
		bC = x
		goto l
	}
	g4 = 0
	g5 = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, g5+x, g4, av)
	bC = x
	goto l
az:
	gY = 0
	fw = *(*int64)(unsafe.Add(a, _consts[107]))
	fx = *(*int64)(unsafe.Add(a, _consts[108]))
	co = fw + fx
	a5 = int64(*(*uint32)(unsafe.Add(a, _consts[109])))
	fy = *(*int64)(unsafe.Add(a, _consts[110]))
	if fy < 51 {
		a7 = a5
		goto bk
	}
	fz = *(*int64)(unsafe.Add(a, _consts[111]))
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
	ct = int64(*(*uint32)(unsafe.Add(a, _consts[104])))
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
	*(*int64)(unsafe.Add(a, _consts[107])) = 0
	Fn3717(m, co)
	a = m.M
bv:
	if uint32(R) < 8193 {
		goto bw
	}
	gZ = Fn3718(m, R, 0)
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
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(R+7)>>3))+uint32(_consts[103]))))
	g0 = Fn3716(m, bA)
	a = m.M
	if g0 == 0 {
		goto bi
	}
	av = int32(*(*uint16)(unsafe.Add(a, uint32(bA<<1)+uint32(_consts[30]))))
	bB = bA * 12
	x = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[31])))
	g1 = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[32])))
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
	hf = *(*int32)(unsafe.Add(a, _consts[90]))
	if hf != 0 {
		goto bx
	}
	Fn3698(m)
	a = m.M
	goto K
by:
	T = bG
	goto f
bz:
	ho = 0
	hp = *(*int32)(unsafe.Add(a, _consts[104]))
	*(*int32)(unsafe.Add(a, uint32(z+16))) = hp
	*(*int32)(unsafe.Add(a, uint32(z))) = S
	fF = *(*int64)(unsafe.Add(a, _consts[105]))
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = int64(uint64(fF) >> 20)
	hq = *(*int32)(unsafe.Add(a, _consts[106]))
	hr = Fn3668(m, hq, 33562026, z)
	a = m.M
	Fn2089(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	m.G0 = z + 32
	goto by
bA:
	*(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[31]))) = A + ax
	hk = *(*int32)(unsafe.Add(a, _consts[33]))
	hl = -2
	*(*uint8)(unsafe.Add(a, uint32(hk+int32(uint32(A)>>4)))) = uint8(hl)
	if ax == 0 {
		bG = A
		goto m
	}
	hm = 0
	hn = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, hn+A, hm, ax)
	bG = A
	goto m
bx:
	hg = 0
	fB = *(*int64)(unsafe.Add(a, _consts[107]))
	fC = *(*int64)(unsafe.Add(a, _consts[108]))
	cx = fB + fC
	a8 = int64(*(*uint32)(unsafe.Add(a, _consts[109])))
	fD = *(*int64)(unsafe.Add(a, _consts[110]))
	if fD < 51 {
		ba = a8
		goto bB
	}
	fE = *(*int64)(unsafe.Add(a, _consts[111]))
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
	cC = int64(*(*uint32)(unsafe.Add(a, _consts[104])))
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
	*(*int64)(unsafe.Add(a, _consts[107])) = 0
	Fn3717(m, cx)
	a = m.M
bM:
	if uint32(S) < 8193 {
		goto bN
	}
	hh = Fn3718(m, S, 0)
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
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(S+7)>>3))+uint32(_consts[103]))))
	hi = Fn3716(m, bE)
	a = m.M
	if hi == 0 {
		goto bz
	}
	ax = int32(*(*uint16)(unsafe.Add(a, uint32(bE<<1)+uint32(_consts[30]))))
	bF = bE * 12
	A = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[31])))
	hj = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[32])))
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
	Fn3771(m, h, aA, b+80)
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
	d1 = *(*int32)(unsafe.Add(a, _consts[1]))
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
	Fn1506(m, b+496, b+144)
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
	Fn1764(m, b+432, b+128, b+112, b+96)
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
	hx = Fn3683(m, a0)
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
	hy = Fn3683(m, l)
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
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(C+13)>>3))+uint32(_consts[103]))))
	eb = int32(*(*uint16)(unsafe.Add(a, uint32(ea<<1)+uint32(_consts[30]))))
	bQ = ea * 12
	aG = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[31])))
	hL = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[32])))
	if uint32(hL) <= uint32(aG) {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[31]))) = aG + eb
	hM = *(*int32)(unsafe.Add(a, _consts[33]))
	hN = 195
	*(*uint8)(unsafe.Add(a, uint32(hM+int32(uint32(aG)>>4)))) = uint8(hN)
	F = aG
	goto o
ch:
	F = d9
	goto o
ci:
	hH = 0
	hI = *(*int32)(unsafe.Add(a, _consts[104]))
	*(*int32)(unsafe.Add(a, uint32(D+16))) = hI
	*(*int32)(unsafe.Add(a, uint32(D))) = W
	f3 = *(*int64)(unsafe.Add(a, _consts[105]))
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = int64(uint64(f3) >> 20)
	hJ = *(*int32)(unsafe.Add(a, _consts[106]))
	hK = Fn3668(m, hJ, 33562026, D)
	a = m.M
	Fn2089(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
R:
	m.G0 = D + 32
	goto ch
cj:
	*(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[31]))) = aF + d8
	hG = *(*int32)(unsafe.Add(a, _consts[33]))
	*(*uint8)(unsafe.Add(a, uint32(hG+int32(uint32(aF)>>4)))) = uint8(d7)
	d9 = aF
	goto R
bf:
	hC = 0
	fZ = *(*int64)(unsafe.Add(a, _consts[107]))
	f0 = *(*int64)(unsafe.Add(a, _consts[108]))
	cL = fZ + f0
	bb = int64(*(*uint32)(unsafe.Add(a, _consts[109])))
	f1 = *(*int64)(unsafe.Add(a, _consts[110]))
	if f1 < 51 {
		bd = bb
		goto ck
	}
	f2 = *(*int64)(unsafe.Add(a, _consts[111]))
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
	cQ = int64(*(*uint32)(unsafe.Add(a, _consts[104])))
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
	*(*int64)(unsafe.Add(a, _consts[107])) = 0
	Fn3717(m, cL)
	a = m.M
cv:
	if uint32(W) < 8193 {
		goto cw
	}
	hD = Fn3718(m, W, d7)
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
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(W+7)>>3))+uint32(_consts[103]))))
	hE = Fn3716(m, bO)
	a = m.M
	if hE == 0 {
		goto ci
	}
	d8 = int32(*(*uint16)(unsafe.Add(a, uint32(bO<<1)+uint32(_consts[30]))))
	bP = bO * 12
	aF = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[31])))
	hF = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[32])))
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
	hP = *(*int32)(unsafe.Add(a, _consts[90]))
	if hP != 0 {
		goto cx
	}
	Fn3698(m)
	a = m.M
	goto S
cy:
	F = ee
	goto o
cz:
	hV = 0
	hW = *(*int32)(unsafe.Add(a, _consts[104]))
	*(*int32)(unsafe.Add(a, uint32(E+16))) = hW
	*(*int32)(unsafe.Add(a, uint32(E))) = X
	f8 = *(*int64)(unsafe.Add(a, _consts[105]))
	*(*int64)(unsafe.Add(a, uint32(E)+8)) = int64(uint64(f8) >> 20)
	hX = *(*int32)(unsafe.Add(a, _consts[106]))
	hY = Fn3668(m, hX, 33562026, E)
	a = m.M
	Fn2089(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
T:
	m.G0 = E + 32
	goto cy
cA:
	*(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[31]))) = aH + ed
	hU = *(*int32)(unsafe.Add(a, _consts[33]))
	*(*uint8)(unsafe.Add(a, uint32(hU+int32(uint32(aH)>>4)))) = uint8(ec)
	ee = aH
	goto T
cx:
	hQ = 0
	f4 = *(*int64)(unsafe.Add(a, _consts[107]))
	f5 = *(*int64)(unsafe.Add(a, _consts[108]))
	cU = f4 + f5
	be = int64(*(*uint32)(unsafe.Add(a, _consts[109])))
	f6 = *(*int64)(unsafe.Add(a, _consts[110]))
	if f6 < 51 {
		bg = be
		goto cB
	}
	f7 = *(*int64)(unsafe.Add(a, _consts[111]))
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
	cZ = int64(*(*uint32)(unsafe.Add(a, _consts[104])))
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
	*(*int64)(unsafe.Add(a, _consts[107])) = 0
	Fn3717(m, cU)
	a = m.M
cM:
	if uint32(X) < 8193 {
		goto cN
	}
	hR = Fn3718(m, X, ec)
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
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(X+7)>>3))+uint32(_consts[103]))))
	hS = Fn3716(m, bR)
	a = m.M
	if hS == 0 {
		goto cz
	}
	ed = int32(*(*uint16)(unsafe.Add(a, uint32(bR<<1)+uint32(_consts[30]))))
	bS = bR * 12
	aH = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[31])))
	hT = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[32])))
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
	Fn1759(m, b+512, b+16, b)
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
	er = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(em+13)>>3))+uint32(_consts[103]))))
	es = int32(*(*uint16)(unsafe.Add(a, uint32(er<<1)+uint32(_consts[30]))))
	bX = er * 12
	aK = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[31])))
	ih = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[32])))
	if uint32(ih) <= uint32(aK) {
		goto c7
	}
	*(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[31]))) = aK + es
	ii = *(*int32)(unsafe.Add(a, _consts[33]))
	ij = 67
	*(*uint8)(unsafe.Add(a, uint32(ii+int32(uint32(aK)>>4)))) = uint8(ij)
	I = aK
	goto r
c8:
	I = eq
	goto r
c9:
	ic = 0
	id = *(*int32)(unsafe.Add(a, _consts[104]))
	*(*int32)(unsafe.Add(a, uint32(G+16))) = id
	*(*int32)(unsafe.Add(a, uint32(G))) = aa
	gk = *(*int64)(unsafe.Add(a, _consts[105]))
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = int64(uint64(gk) >> 20)
	ie = *(*int32)(unsafe.Add(a, _consts[106]))
	ig = Fn3668(m, ie, 33562026, G)
	a = m.M
	Fn2089(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
W:
	m.G0 = G + 32
	goto c8
da:
	*(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[31]))) = aJ + ep
	ib = *(*int32)(unsafe.Add(a, _consts[33]))
	*(*uint8)(unsafe.Add(a, uint32(ib+int32(uint32(aJ)>>4)))) = uint8(eo)
	eq = aJ
	goto W
aC:
	h7 = 0
	gg = *(*int64)(unsafe.Add(a, _consts[107]))
	gh = *(*int64)(unsafe.Add(a, _consts[108]))
	c6 = gg + gh
	bh = int64(*(*uint32)(unsafe.Add(a, _consts[109])))
	gi = *(*int64)(unsafe.Add(a, _consts[110]))
	if gi < 51 {
		bj = bh
		goto db
	}
	gj = *(*int64)(unsafe.Add(a, _consts[111]))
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
	db = int64(*(*uint32)(unsafe.Add(a, _consts[104])))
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
	*(*int64)(unsafe.Add(a, _consts[107])) = 0
	Fn3717(m, c6)
	a = m.M
dm:
	if uint32(aa) < 8193 {
		goto dn
	}
	h8 = Fn3718(m, aa, eo)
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
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aa+7)>>3))+uint32(_consts[103]))))
	h9 = Fn3716(m, bV)
	a = m.M
	if h9 == 0 {
		goto c9
	}
	ep = int32(*(*uint16)(unsafe.Add(a, uint32(bV<<1)+uint32(_consts[30]))))
	bW = bV * 12
	aJ = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[31])))
	ia = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[32])))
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
	il = *(*int32)(unsafe.Add(a, _consts[90]))
	if il != 0 {
		goto do
	}
	Fn3698(m)
	a = m.M
	goto X
dp:
	I = ev
	goto r
dq:
	ir = 0
	is = *(*int32)(unsafe.Add(a, _consts[104]))
	*(*int32)(unsafe.Add(a, uint32(H+16))) = is
	*(*int32)(unsafe.Add(a, uint32(H))) = ab
	gq = *(*int64)(unsafe.Add(a, _consts[105]))
	*(*int64)(unsafe.Add(a, uint32(H)+8)) = int64(uint64(gq) >> 20)
	it = *(*int32)(unsafe.Add(a, _consts[106]))
	iu = Fn3668(m, it, 33562026, H)
	a = m.M
	Fn2089(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	m.G0 = H + 32
	goto dp
dr:
	*(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[31]))) = aL + eu
	iq = *(*int32)(unsafe.Add(a, _consts[33]))
	*(*uint8)(unsafe.Add(a, uint32(iq+int32(uint32(aL)>>4)))) = uint8(et)
	ev = aL
	goto Y
do:
	im = 0
	gl = *(*int64)(unsafe.Add(a, _consts[107]))
	gm = *(*int64)(unsafe.Add(a, _consts[108]))
	df = gl + gm
	bk = int64(*(*uint32)(unsafe.Add(a, _consts[109])))
	gn = *(*int64)(unsafe.Add(a, _consts[110]))
	if gn < 51 {
		bm = bk
		goto ds
	}
	gp = *(*int64)(unsafe.Add(a, _consts[111]))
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
	dk = int64(*(*uint32)(unsafe.Add(a, _consts[104])))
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
	*(*int64)(unsafe.Add(a, _consts[107])) = 0
	Fn3717(m, df)
	a = m.M
dD:
	if uint32(ab) < 8193 {
		goto dE
	}
	in = Fn3718(m, ab, et)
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
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ab+7)>>3))+uint32(_consts[103]))))
	io = Fn3716(m, bY)
	a = m.M
	if io == 0 {
		goto dq
	}
	eu = int32(*(*uint16)(unsafe.Add(a, uint32(bY<<1)+uint32(_consts[30]))))
	bZ = bY * 12
	aL = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[31])))
	ip = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[32])))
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
	Fn1759(m, b+512, b+48, b+32)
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
func Fn1689(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var K, cF, gq, gr, gs, gt, gu, gv, gw, cG, cH, a8, gx, gy, cI, cJ int64
	var a9, gz, gA, gB, gC, cK, cL, ba, gD, gE, cM, cN, bb, gF, gG, gH int64
	var gI, cO, cP, bc, gJ, gK, gL, gM, gN, cQ, cR, gO, gP, gQ, gR, aj int64
	var cS, gS, gT, gU, gV, gW, gX, gY, gZ, g0, g1, g2, g3, g4, g5, cT int64
	var bd, g6, g7, cU, cV, be, cW, bf, cX, cY, ak, cZ, c0, c1, g8, g9 int64
	var ha, c2, bg, hb, hc, c3, c4, bh, c5, bi, c6, c7, al, c8, c9, da int64
	var hd, db, he, hf, hg, dc, hh, hi, hj, hk, hl, dd, bj, hm, hn, de int64
	var df, bk, dg, bl, dh, di, am, dj, dk, dl, ho, hp, hq, dm, bm, hr int64
	var hs, dn, do, bn, dp, bo, dq, dr, an, ds, dt, du, ht, hu, hv, hw int64
	var hx, dv, bp, hy, hz, dw, dx, bq, dy, br, dz, dA, ao, dB, dC, dD int64
	var hA, hB, hC, dE, bs, hD, hE, dF, dG, bt, dH, bu, dI, dJ, ap, dK int64
	var dL, dM, hF, hG, hH, dN, bv, hI, hJ, dO, dP, bw, dQ, bx, dR, dS int64
	var aq, dT, dU, dV, hK, hL, hM, dW, by, hN, hO, dX, dY, bz, dZ, bA int64
	var d0, d1, ar, d2, d3, d4, hP int64
	var hQ, b, hR, hS, d5, d6, hT, hU, hV, as, d7, d8, hW, hX, hY, at int32
	var d9, ea, hZ, h0, h1, au, eb, ec, h2, h3, h4, av, ed, h5, h6, h7 int32
	var ee, h8, c, L, bB, ef, eg, h9, eh, aw, ia, ax, ay, ei, N, ej int32
	var ek, O, bC, ib, bD, bE, ic, el, e, em, h, id, ie, ig, ih, en int32
	var az, ii, eo, i, j, ep, eq, ij, er, es, bF, aA, ik, il, im, in int32
	var k, et, eu, bG, bH, aB, aC, aD, io, ev, ip, ew, iq, ir, bI, bJ int32
	var ex, bK, bL, ey, is, ez, it, eA, eB, eC, iu, l, P, iv, iw, ix int32
	var bM, iy, aE, bN, n, iz, iA, iB, iC, iD, bO, iE, iF, iG, iH, eD int32
	var aF, bP, o, iI, iJ, iK, iL, iM, p, Q, iN, iO, iP, bQ, iQ, aG int32
	var bR, q, iR, iS, iT, iU, iV, bS, iW, iX, iY, iZ, R, eE, bT, bU int32
	var eF, S, aH, i0, eG, eH, f, i1, i2, eI, eJ, bV, bW, eK, bX, r int32
	var i3, eL, eM, i4, s, T, i5, i6, i7, bY, i8, aI, bZ, t, i9, ja int32
	var jb, jc, jd, b0, je, jf, jg, jh, eN, aJ, b1, u, ji, jj, jk, jl int32
	var jm, v, U, jn, jo, jp, b2, jq, aK, b3, w, jr, js, jt, ju, jv int32
	var b4, jw, jx, jy, jz, V, eO, b5, eP, eQ, eR, b6, eS, eT, eU, eV int32
	var jA, b7, x, eW, b8, W, b9, eX, eY, eZ, ca, X, cb, Y, aL, e0 int32
	var cc, cd, e1, e2, jB, e3, y, z, aM, jC, jD, e4, ce, jE, e5, e6 int32
	var e7, e8, e9, fa, fb, fc, Z, fd, jF, jG, fe, ff, jH, jI, fg, fh int32
	var fi, A, fj, fk, fl, fm, cf, fn, fo, fp, d, fq, cg, aN, fr, fs int32
	var ft, fu, jJ, fv, B, fw, fx, aa, fy, fz, fA, aO, fB, fC, fD, ch int32
	var aP, jK, jL, jM, fE, jN, C, ab, jO, jP, jQ, ci, jR, fF, cj, aQ int32
	var jS, jT, fG, jU, jV, jW, jX, aR, fH, fI, fJ, jY, D, ac, jZ, j0 int32
	var j1, ck, j2, fK, cl, aS, j3, j4, fL, j5, j6, j7, j8, fM, fN, cm int32
	var aT, j9, ka, kb, fO, kc, E, ad, kd, ke, kf, cn, kg, fP, co, aU int32
	var kh, ki, fQ, kj, kk, kl, km, F, fR, fS, fT, aV, cp, kn, aW, ko int32
	var cq, fU, fV, fW, fX, fY, kp, G, ae, kq, kr, ks, cr, kt, fZ, cs int32
	var aX, ku, kv, aY, kw, kx, ky, kz, kA, aZ, ct, cu, af, f0, f1, H int32
	var cv, a0, f2, kB, a1, kC, kD, kE, kF, kG, kH, kI, cw, cx, cy, cz int32
	var f3, kJ, kK, f4, ag, a2, f5, f6, kL int32
	var kM, f7, f8, cA, f9, ga, gb, gc, gd, cB, ge, gf, gg, ah, gh, gi float64
	var gj, a3, a4, kN, a5, kO, a6, g, kP, cC, kQ, kR, kS, kT, I, gk float64
	var J, cD, kU, gl, gm, ai, kV, gn, gp, cE, a7 float64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = iw, iE, iH, iO, iW, iZ, i6, je, jh, jo, jw, jz, jP, jU, jX, j0
	_, _, _, _, _, _, _, _ = j5, j8, ke, kj, km, kr, kw, kz
	K = 0
	hQ = m.G0
	b = hQ - 528
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = K
	cF = 2
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = cF
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = cF
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = K
	hR = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if hR != 0 {
		goto u
	}
	kM = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(kM) != 0 {
		goto u
	}
	a3 = float64(768)
	a4 = float64(1)
g:
	h8 = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	kN = *(*float64)(unsafe.Add(a, uint32(l1)))
	L = base.I32_trunc_sat_f64_u(kN)
	bB = c + L
	ef = *(*int32)(unsafe.Add(a, uint32(bB)))
	if ef != -1 {
		e = ef
		goto Z
	}
	gL = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = gL
	gM = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = gM
	eg = b + 192
	a5 = float64(0)
	h9 = 0
	eh = *(*int32)(unsafe.Add(a, _consts[1]))
	kO = *(*float64)(unsafe.Add(a, uint32(eg)))
	aw = eh + base.I32_trunc_sat_f64_u(kO)
	ia = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(eh+(ia-ax)+-4)))
	if ay < h9 {
		g = a5
		goto b
	}
	ei = *(*int32)(unsafe.Add(a, uint32(aw)))
	if -1 < ei {
		bE = ei
		goto v
	}
	gN = *(*int64)(unsafe.Add(a, uint32(eg)+8))
	N = base.I32_wrap_i64(gN)
	if 83 <= N {
		goto aa
	}
	O = 1
h:
	bC = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	if -1 < bC {
		goto ab
	}
	if ay < ax {
		g = a5
		goto b
	}
	a6 = base.F64_floor(base.F64_div(base.F64_convert_i32_s(ay-ax), base.F64_convert_i32_u(O)))
	if base.F64_gt(a6, float64(-2.147483649e+09)) == 0 {
		goto w
	}
	if base.F64_lt(a6, float64(2.147483648e+09)) == 0 {
		goto w
	}
	bD = base.I32_trunc_sat_f64_s(a6)
ac:
	if bD < 0 {
		g = a5
		goto b
	}
	bE = bD
v:
	g = base.F64_convert_i32_u(bE)
b:
	if base.F64_gt(g, float64(-2.147483649e+09)) == 0 {
		goto x
	}
	if base.F64_lt(g, float64(2.147483648e+09)) == 0 {
		goto x
	}
	el = base.I32_trunc_sat_f64_s(g)
ad:
	e = el
Z:
	if e < 1 {
		az = h8
		goto y
	}
	em = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if em|128 != 195 {
		goto ae
	}
	h = 0
af:
	if em != 195 {
		goto ag
	}
	cQ = 1
	id = *(*int32)(unsafe.Add(a, uint32(bB)))
	if id <= h {
		aj = cQ
		cC = math.Float64frombits(uint64(0x7ff8000000000000))
		goto z
	}
	ie = int32(*(*uint8)(unsafe.Add(a, uint32(bB+4+h))))
	aj = cQ
	cC = base.F64_convert_i32_u(ie)
z:
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = cC
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aj
	cS = 1
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = cS
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cS
	gS = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = gS
	gT = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = gT
	ih = Fn3799(m, b+144, b+128)
	a = m.M
	if ih != -1 {
		az = h
		goto y
	}
	en = h + 1
	if e != en {
		h = en
		goto af
	}
	az = e
y:
	if az != e {
		goto ah
	}
	gU = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gU
	gV = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = gV
i:
	m.G0 = b + 528
	return
ae:
	Fn3694(m, 42, 7128)
	a = m.M
	kL = m.ExcPending
	if kL != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*float64)(unsafe.Add(a, uint32(l0))) = a7
	f5 = 0
	if f5 < ag {
		goto ai
	}
	f6 = f5
aj:
	*(*int32)(unsafe.Add(a, uint32(c+a2))) = f6
	goto i
A:
	f0 = 3
	f1 = aZ & f0
	if uint32(aZ+-1) < uint32(f0) {
		cx = 0
		goto ak
	}
	H = cu + 20
	cv = 0
al:
	a0 = c + af + cv
	f2 = 4
	kB = *(*int32)(unsafe.Add(a, uint32(H+-12)))
	a1 = 8
	kC = int32(uint32(kB) >> (uint(a1) % 32))
	*(*uint8)(unsafe.Add(a, uint32(a0+f2))) = uint8(kC)
	kD = *(*int32)(unsafe.Add(a, uint32(H+-8)))
	kE = int32(uint32(kD) >> (uint(a1) % 32))
	*(*uint8)(unsafe.Add(a, uint32(a0+5))) = uint8(kE)
	kF = *(*int32)(unsafe.Add(a, uint32(H+-4)))
	kG = int32(uint32(kF) >> (uint(a1) % 32))
	*(*uint8)(unsafe.Add(a, uint32(a0+6))) = uint8(kG)
	kH = *(*int32)(unsafe.Add(a, uint32(H)))
	kI = int32(uint32(kH) >> (uint(a1) % 32))
	*(*uint8)(unsafe.Add(a, uint32(a0+7))) = uint8(kI)
	cw = cv + f2
	if aZ&-4 != cw {
		H = H + 16
		cv = cw
		goto al
	}
	if f1 == 0 {
		a7 = cE
		ag = ct
		a2 = af
		goto c
	}
	cx = cw
ak:
	cy = af + cx + c + 4
	cz = cx<<2 + cu + 8
	f3 = f1
am:
	kJ = *(*int32)(unsafe.Add(a, uint32(cz)))
	kK = int32(uint32(kJ) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(cy))) = uint8(kK)
	f4 = f3 + -1
	if f4 != 0 {
		cy = cy + 1
		cz = cz + 4
		f3 = f4
		goto am
	}
	a7 = cE
	ag = ct
	a2 = af
	goto c
j:
	Fn3694(m, 45, 7096)
	a = m.M
	kA = m.ExcPending
	if kA != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	gq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if gq&4294967167 != 67 {
		goto an
	}
	gr = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = gr
	gs = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = gs
ao:
	gv = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = gv
	gw = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(l2))) = gw
	cG = 195
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = cG
	cH = 4664488964839702528
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = cH
	a8 = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	f7 = *(*float64)(unsafe.Add(a, uint32(l2)))
	gx = *(*int64)(unsafe.Add(a, uint32(l2)))
	gy = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cG
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = gy
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = gx
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cH
	d5 = Fn3801(m, b+352, b+336)
	a = m.M
	if d5 != 2 {
		as = d5
		goto k
	}
	d6 = 0
	if base.B2i32(a8 != 2)&base.B2i32(a8 != 1) != 0 {
		as = d6
		goto k
	}
	if a8 == 2 {
		goto ap
	}
	f8 = f7
aq:
	if base.F64_ne(f8, float64(0)) != 0 {
		as = d6
		goto k
	}
	hT = 0
	hU = *(*int32)(unsafe.Add(a, _consts[1]))
	hV = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[112])))
	as = base.B2i32(hV == hT)
k:
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = 2
	cA = base.F64_convert_i32_s(as)
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = cA
	f9 = float64(0)
	if base.F64_gt(cA, f9)|base.F64_lt(cA, f9) != 0 {
		goto ar
	}
	cI = 195
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = cI
	cJ = 4664497760932724736
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = cJ
	a9 = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	ga = *(*float64)(unsafe.Add(a, uint32(l2)))
	gz = *(*int64)(unsafe.Add(a, uint32(l2)))
	gA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cI
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = gA
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = gz
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cJ
	d7 = Fn3801(m, b+320, b+304)
	a = m.M
	if d7 != 2 {
		at = d7
		goto l
	}
	d8 = 0
	if base.B2i32(a9 != 2)&base.B2i32(a9 != 1) != 0 {
		at = d8
		goto l
	}
	if a9 == 2 {
		goto as
	}
	gb = ga
at:
	if base.F64_ne(gb, float64(0)) != 0 {
		at = d8
		goto l
	}
	hW = 0
	hX = *(*int32)(unsafe.Add(a, _consts[1]))
	hY = *(*int32)(unsafe.Add(a, uint32(hX)+uint32(_consts[113])))
	at = base.B2i32(hY == hW)
l:
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = base.F64_convert_i32_s(at)
ar:
	gB = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = gB
	gC = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = gC
	cK = 195
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = cK
	cL = 4664506557025746944
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = cL
	ba = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	gc = *(*float64)(unsafe.Add(a, uint32(l2)))
	gD = *(*int64)(unsafe.Add(a, uint32(l2)))
	gE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cK
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = gE
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = gD
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cL
	d9 = Fn3801(m, b+288, b+272)
	a = m.M
	if d9 != 2 {
		au = d9
		goto m
	}
	ea = 0
	if base.B2i32(ba != 2)&base.B2i32(ba != 1) != 0 {
		au = ea
		goto m
	}
	if ba == 2 {
		goto au
	}
	gd = gc
av:
	if base.F64_ne(gd, float64(0)) != 0 {
		au = ea
		goto m
	}
	hZ = 0
	h0 = *(*int32)(unsafe.Add(a, _consts[1]))
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)+uint32(_consts[114])))
	au = base.B2i32(h1 == hZ)
m:
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = 2
	cB = base.F64_convert_i32_s(au)
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = cB
	ge = float64(0)
	if base.F64_gt(cB, ge)|base.F64_lt(cB, ge) != 0 {
		goto aw
	}
	cM = 195
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = cM
	cN = 4664488964839702528
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = cN
	bb = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	gf = *(*float64)(unsafe.Add(a, uint32(l2)))
	gF = *(*int64)(unsafe.Add(a, uint32(l2)))
	gG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cM
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = gG
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = gF
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cN
	eb = Fn3801(m, b+256, b+240)
	a = m.M
	if eb != 2 {
		av = eb
		goto n
	}
	ec = 0
	if base.B2i32(bb != 2)&base.B2i32(bb != 1) != 0 {
		av = ec
		goto n
	}
	if bb == 2 {
		goto ax
	}
	gg = gf
ay:
	if base.F64_ne(gg, float64(0)) != 0 {
		av = ec
		goto n
	}
	h2 = 0
	h3 = *(*int32)(unsafe.Add(a, _consts[1]))
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)+uint32(_consts[112])))
	av = base.B2i32(h4 == h2)
n:
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = base.F64_convert_i32_s(av)
aw:
	gH = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = gH
	gI = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = gI
	ah = *(*float64)(unsafe.Add(a, uint32(b)+448))
	gh = *(*float64)(unsafe.Add(a, uint32(b)+464))
	if base.F64_ne(gh, float64(0)) != 0 {
		goto B
	}
	if base.F64_ne(ah, float64(0)) != 0 {
		goto B
	}
	cO = 195
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = cO
	cP = 4664515353118769152
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = cP
	bc = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	gi = *(*float64)(unsafe.Add(a, uint32(l2)))
	gJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	gK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cO
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = gK
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = gJ
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cP
	ed = Fn3801(m, b+224, b+208)
	a = m.M
	if ed != 2 {
		ee = ed
		goto az
	}
	if base.B2i32(bc != 2)&base.B2i32(bc != 1) != 0 {
		goto j
	}
	if bc == 2 {
		goto aA
	}
	gj = gi
aB:
	if base.F64_ne(gj, float64(0)) != 0 {
		goto j
	}
	h5 = 0
	h6 = *(*int32)(unsafe.Add(a, _consts[1]))
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)+uint32(_consts[115])))
	ee = base.B2i32(h7 == h5)
az:
	if ee == 0 {
		goto j
	}
B:
	if base.F64_eq(gh, float64(0)) != 0 {
		goto aC
	}
	a3 = float64(160)
	a4 = ah
	goto g
an:
	gt = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = gt
	gu = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = gu
	Fn1506(m, b+512, b+368)
	a = m.M
	hS = m.ExcPending
	if hS == 0 {
		goto ao
	}
a:
	return
ap:
	f8 = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(f7))
	goto aq
as:
	gb = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(ga))
	goto at
au:
	gd = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(gc))
	goto av
ax:
	gg = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(gf))
	goto ay
aA:
	gj = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(gi))
	goto aB
aC:
	if base.F64_ne(ah, float64(0)) == 0 {
		a3 = float64(192)
		a4 = ah
		goto g
	}
	a3 = float64(768)
	a4 = ah
	goto g
aa:
	if !(85 <= uint32(N)) {
		O = 2
		goto h
	}
	if !(87 <= uint32(N)) {
		O = 4
		goto h
	}
	if N == 90 {
		goto aD
	}
	ej = 8
aE:
	if N == 89 {
		goto aF
	}
	ek = ej
aG:
	O = ek
	goto h
aD:
	ej = 4
	goto aE
aF:
	ek = 2
	goto aG
w:
	ib = Fn3683(m, a6)
	a = m.M
	bD = ib
	goto ac
ab:
	if bC*O+ax <= ay {
		bE = bC
		goto v
	}
	g = a5
	goto b
x:
	ic = Fn3683(m, g)
	a = m.M
	el = ic
	goto ad
ag:
	cR = 1
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cR
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = base.F64_convert_i32_u(h)
	gO = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	gP = *(*int64)(unsafe.Add(a, uint32(l1)))
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = gQ
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cR
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = gP
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = gO
	Fn1654(m, b+512, b+176, b+160)
	a = m.M
	ig = m.ExcPending
	if ig != 0 {
		goto a
	}
	gR = *(*int64)(unsafe.Add(a, uint32(b)+520))
	kP = *(*float64)(unsafe.Add(a, uint32(b)+512))
	aj = gR
	cC = kP
	goto z
ah:
	kQ = *(*float64)(unsafe.Add(a, _consts[116]))
	if base.F64_ne(kQ, float64(0)) != 0 {
		goto aH
	}
	Fn1621(m, b+512)
	a = m.M
aH:
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = 67
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = base.F64_convert_i32_u(L)
	ii = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ii != 195 {
		goto aI
	}
	eo = b + 512
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	j = *(*int32)(unsafe.Add(a, uint32(i+L)))
	ep = j << 1
	eq = ep + 6
	if uint32(eq) < 8193 {
		goto aJ
	}
	ij = Fn3696(m, eq, 67)
	a = m.M
	k = ij
C:
	*(*int32)(unsafe.Add(a, uint32(i+k))) = j
	if j == 0 {
		goto D
	}
	et = j & 3
	if uint32(j) < 4 {
		bJ = 0
		goto aK
	}
	eu = 0
	bG = k
	bH = L
aL:
	aB = i + bG
	aC = 4
	aD = i + bH
	io = int32(*(*uint8)(unsafe.Add(a, uint32(aD+aC))))
	*(*uint16)(unsafe.Add(a, uint32(aB+aC))) = uint16(io)
	ev = 6
	ip = int32(*(*uint8)(unsafe.Add(a, uint32(aD+5))))
	*(*uint16)(unsafe.Add(a, uint32(aB+ev))) = uint16(ip)
	ew = 8
	iq = int32(*(*uint8)(unsafe.Add(a, uint32(aD+ev))))
	*(*uint16)(unsafe.Add(a, uint32(aB+ew))) = uint16(iq)
	ir = int32(*(*uint8)(unsafe.Add(a, uint32(aD+7))))
	*(*uint16)(unsafe.Add(a, uint32(aB+10))) = uint16(ir)
	bI = eu + aC
	if j&-4 != bI {
		eu = bI
		bG = bG + ew
		bH = bH + aC
		goto aL
	}
	if et == 0 {
		goto D
	}
	bJ = bI
aK:
	ex = 4
	bK = bJ + L + i + ex
	bL = k + bJ<<1 + i + ex
	ey = et
aM:
	is = int32(*(*uint8)(unsafe.Add(a, uint32(bK))))
	*(*uint16)(unsafe.Add(a, uint32(bL))) = uint16(is)
	ez = ey + -1
	if ez != 0 {
		bK = bK + 1
		bL = bL + 2
		ey = ez
		goto aM
	}
D:
	*(*int64)(unsafe.Add(a, uint32(eo)+8)) = 67
	*(*float64)(unsafe.Add(a, uint32(eo))) = base.F64_convert_i32_u(k)
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = 67
	kR = *(*float64)(unsafe.Add(a, uint32(b)+512))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(kR))
aI:
	gW = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = gW
	gX = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = gX
	gY = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = gY
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = gZ
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = g0
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = g1
	Fn2062(m, b+512, b+112, az, b+96, b+80)
	a = m.M
	it = m.ExcPending
	if it != 0 {
		goto a
	}
	kS = *(*float64)(unsafe.Add(a, uint32(b)+512))
	if base.F64_eq(kS, float64(0)) != 0 {
		goto aN
	}
	g2 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = g2
	g3 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = g3
	goto i
aJ:
	er = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ep+13)>>3))+uint32(_consts[103]))))
	es = int32(*(*uint16)(unsafe.Add(a, uint32(er<<1)+uint32(_consts[30]))))
	bF = er * 12
	aA = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[31])))
	ik = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[32])))
	if !(uint32(ik) <= uint32(aA)) {
		*(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[31]))) = aA + es
		il = *(*int32)(unsafe.Add(a, _consts[33]))
		im = 67
		*(*uint8)(unsafe.Add(a, uint32(il+int32(uint32(aA)>>4)))) = uint8(im)
		k = aA
		goto C
	}
	in = Fn3696(m, es, 67)
	a = m.M
	k = in
	goto C
aN:
	eA = e + 16
	eB = eA << 2
	eC = eB + 8
	if uint32(eC) < 8193 {
		goto aO
	}
	iu = m.G0
	l = iu - 32
	m.G0 = l
	P = eC
E:
	iv = *(*int32)(unsafe.Add(a, _consts[90]))
	if iv != 0 {
		goto aP
	}
	Fn3698(m)
	a = m.M
	goto E
d:
	eE = 2147483647
	if uint32(R) < uint32(eE) {
		goto aQ
	}
	bT = eE
aR:
	bU = c + bT
	*(*int32)(unsafe.Add(a, uint32(bU)+4)) = eA
	eF = 0
	*(*int32)(unsafe.Add(a, uint32(bU))) = eF
	if e < 1 {
		eX = eF
		eY = bU
		goto F
	}
	kT = *(*float64)(unsafe.Add(a, uint32(b)+416))
	S = 0
	aH = bT
aS:
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = base.F64_convert_i32_s(S)
	db = 1
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = db
	he = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = he
	hf = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = hf
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = db
	hg = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = hg
	Fn1654(m, b+512, b+64, b+48)
	a = m.M
	i0 = m.ExcPending
	if i0 != 0 {
		goto a
	}
	I = *(*float64)(unsafe.Add(a, uint32(b)+512))
	if base.F64_gt(I, float64(-2.147483649e+09)) == 0 {
		goto G
	}
	if base.F64_lt(I, float64(2.147483648e+09)) == 0 {
		goto G
	}
	f = base.I32_trunc_sat_f64_s(I)
aT:
	if f&-1024 != 55296 {
		goto H
	}
	gk = base.F64_convert_i32_s(S + 1)
	i1 = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(kT))))
	if base.F64_lt(gk, base.F64_convert_i32_s(i1)) == 0 {
		goto H
	}
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = gk
	dc = 1
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = dc
	hh = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = hh
	hi = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = hi
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dc
	hj = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = hj
	Fn1654(m, b+512, b+32, b+16)
	a = m.M
	i2 = m.ExcPending
	if i2 != 0 {
		goto a
	}
	J = *(*float64)(unsafe.Add(a, uint32(b)+512))
	if base.F64_gt(J, float64(-2.147483649e+09)) == 0 {
		goto I
	}
	if base.F64_lt(J, float64(2.147483648e+09)) == 0 {
		goto I
	}
	bV = base.I32_trunc_sat_f64_s(J)
aU:
	if bV&-1024 == 56320 {
		goto aV
	}
	bW = f
aW:
	eU = S + base.B2i32(65535 < uint32(bW))
	eV = bW
aX:
	hu = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = hu
	hv = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b))) = hv
	jA = Fn1688(m, aH, eV, b)
	a = m.M
	b7 = eU
	x = jA
aY:
	eW = b7 + 1
	if eW < b7 {
		goto aZ
	}
	b8 = eW
a0:
	if b8 < e {
		S = b8
		aH = x
		goto aS
	}
	W = c + x
	b9 = *(*int32)(unsafe.Add(a, uint32(W)))
	if base.F64_ne(a4, float64(0)) != 0 {
		goto a1
	}
	d = b9
a2:
	if d < 1 {
		aa = d
		goto a3
	}
	fq = c + x
	cg = fq + 8
	aN = d
	fr = d
	fs = 0
a4:
	ft = aN + 1
	if ft < aN {
		goto a5
	}
	fu = ft
a6:
	jJ = *(*int32)(unsafe.Add(a, uint32(cg)))
	fv = jJ >> 8
	if 65535 < fv {
		goto a7
	}
	B = aN
a8:
	fw = fv | fs
	fx = fr + -1
	if fx != 0 {
		cg = cg + 4
		aN = B
		fr = fx
		fs = fw
		goto a4
	}
	if 255 < fw {
		goto a9
	}
	aa = B
a3:
	fy = aa + 6
	if 8193 <= uint32(fy) {
		goto ba
	}
	fz = d
	fA = base.B2i32(0 < d)
	aO = aa
	fB = W
bb:
	fC = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aO+13)>>3))+uint32(_consts[103]))))
	fD = int32(*(*uint16)(unsafe.Add(a, uint32(fC<<1)+uint32(_consts[30]))))
	ch = fC * 12
	aP = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[31])))
	jK = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[32])))
	if uint32(jK) <= uint32(aP) {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[31]))) = aP + fD
	jL = *(*int32)(unsafe.Add(a, _consts[33]))
	jM = 195
	*(*uint8)(unsafe.Add(a, uint32(jL+int32(uint32(aP)>>4)))) = uint8(jM)
	aR = aP
bd:
	gn = base.F64_convert_i32_u(aR)
	if fA == 0 {
		a7 = gn
		ag = aO
		a2 = aR
		goto c
	}
	aZ = fz
	cE = gn
	ct = aO
	cu = fB
	af = aR
	goto A
aO:
	eD = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(eB+15)>>3))+uint32(_consts[103]))))
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(eD<<1)+uint32(_consts[30]))))
	bP = eD * 12
	o = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[31])))
	iI = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[32])))
	if uint32(iI) <= uint32(o) {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[31]))) = o + aF
	iJ = 0
	iK = *(*int32)(unsafe.Add(a, _consts[33]))
	iL = 254
	*(*uint8)(unsafe.Add(a, uint32(iK+int32(uint32(o)>>4)))) = uint8(iL)
	if aF == iJ {
		R = o
		goto d
	}
	base.MemoryFill(m, c+o, int32(0), aF)
	R = o
	goto d
bf:
	R = bO
	goto d
bg:
	iE = 0
	iF = *(*int32)(unsafe.Add(a, _consts[104]))
	*(*int32)(unsafe.Add(a, uint32(l+16))) = iF
	*(*int32)(unsafe.Add(a, uint32(l))) = P
	g8 = *(*int64)(unsafe.Add(a, _consts[105]))
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = int64(uint64(g8) >> 20)
	iG = *(*int32)(unsafe.Add(a, _consts[106]))
	iH = Fn3668(m, iG, 33562026, l)
	a = m.M
	Fn2089(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	m.G0 = l + 32
	goto bf
bh:
	*(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[31]))) = n + aE
	iA = *(*int32)(unsafe.Add(a, _consts[33]))
	iB = -2
	*(*uint8)(unsafe.Add(a, uint32(iA+int32(uint32(n)>>4)))) = uint8(iB)
	if aE == 0 {
		bO = n
		goto o
	}
	iC = 0
	iD = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, iD+n, iC, aE)
	bO = n
	goto o
aP:
	iw = 0
	g4 = *(*int64)(unsafe.Add(a, _consts[107]))
	g5 = *(*int64)(unsafe.Add(a, _consts[108]))
	cT = g4 + g5
	bd = int64(*(*uint32)(unsafe.Add(a, _consts[109])))
	g6 = *(*int64)(unsafe.Add(a, _consts[110]))
	if g6 < 51 {
		bf = bd
		goto bi
	}
	g7 = *(*int64)(unsafe.Add(a, _consts[111]))
	cU = g7 << 1
	cV = 134217728
	if cU < cV {
		goto bj
	}
	be = cV
bk:
	if bd < be {
		goto bl
	}
	cW = bd
bm:
	bf = cW
bi:
	cX = 134217728
	cY = int64(*(*uint32)(unsafe.Add(a, _consts[104])))
	if uint64(cY) < uint64(cX) {
		goto bn
	}
	ak = 0
bo:
	cZ = 1048576
	if uint64(cZ) < uint64(ak) {
		goto bp
	}
	c0 = cZ
bq:
	if uint64(ak) < uint64(bf) {
		goto br
	}
	c1 = bf
bs:
	if cT < c1 {
		goto bt
	}
	*(*int64)(unsafe.Add(a, _consts[107])) = 0
	Fn3717(m, cT)
	a = m.M
bt:
	if uint32(P) < 8193 {
		goto bu
	}
	ix = Fn3718(m, P, 0)
	a = m.M
	bO = ix
	goto o
bj:
	be = cU
	goto bk
bl:
	cW = be
	goto bm
bn:
	ak = int64(uint64(cX-cY) >> 2)
	goto bo
bp:
	c0 = ak
	goto bq
br:
	c1 = c0
	goto bs
bu:
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(P+7)>>3))+uint32(_consts[103]))))
	iy = Fn3716(m, bM)
	a = m.M
	if iy == 0 {
		goto bg
	}
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(bM<<1)+uint32(_consts[30]))))
	bN = bM * 12
	n = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[31])))
	iz = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[32])))
	if uint32(iz) <= uint32(n) {
		P = aE
		goto E
	}
	goto bh
be:
	iM = m.G0
	p = iM - 32
	m.G0 = p
	Q = aF
J:
	iN = *(*int32)(unsafe.Add(a, _consts[90]))
	if iN != 0 {
		goto bv
	}
	Fn3698(m)
	a = m.M
	goto J
bw:
	R = bS
	goto d
bx:
	iW = 0
	iX = *(*int32)(unsafe.Add(a, _consts[104]))
	*(*int32)(unsafe.Add(a, uint32(p+16))) = iX
	*(*int32)(unsafe.Add(a, uint32(p))) = Q
	hd = *(*int64)(unsafe.Add(a, _consts[105]))
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = int64(uint64(hd) >> 20)
	iY = *(*int32)(unsafe.Add(a, _consts[106]))
	iZ = Fn3668(m, iY, 33562026, p)
	a = m.M
	Fn2089(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	m.G0 = p + 32
	goto bw
by:
	*(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[31]))) = q + aG
	iS = *(*int32)(unsafe.Add(a, _consts[33]))
	iT = -2
	*(*uint8)(unsafe.Add(a, uint32(iS+int32(uint32(q)>>4)))) = uint8(iT)
	if aG == 0 {
		bS = q
		goto p
	}
	iU = 0
	iV = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, iV+q, iU, aG)
	bS = q
	goto p
bv:
	iO = 0
	g9 = *(*int64)(unsafe.Add(a, _consts[107]))
	ha = *(*int64)(unsafe.Add(a, _consts[108]))
	c2 = g9 + ha
	bg = int64(*(*uint32)(unsafe.Add(a, _consts[109])))
	hb = *(*int64)(unsafe.Add(a, _consts[110]))
	if hb < 51 {
		bi = bg
		goto bz
	}
	hc = *(*int64)(unsafe.Add(a, _consts[111]))
	c3 = hc << 1
	c4 = 134217728
	if c3 < c4 {
		goto bA
	}
	bh = c4
bB:
	if bg < bh {
		goto bC
	}
	c5 = bg
bD:
	bi = c5
bz:
	c6 = 134217728
	c7 = int64(*(*uint32)(unsafe.Add(a, _consts[104])))
	if uint64(c7) < uint64(c6) {
		goto bE
	}
	al = 0
bF:
	c8 = 1048576
	if uint64(c8) < uint64(al) {
		goto bG
	}
	c9 = c8
bH:
	if uint64(al) < uint64(bi) {
		goto bI
	}
	da = bi
bJ:
	if c2 < da {
		goto bK
	}
	*(*int64)(unsafe.Add(a, _consts[107])) = 0
	Fn3717(m, c2)
	a = m.M
bK:
	if uint32(Q) < 8193 {
		goto bL
	}
	iP = Fn3718(m, Q, 0)
	a = m.M
	bS = iP
	goto p
bA:
	bh = c3
	goto bB
bC:
	c5 = bh
	goto bD
bE:
	al = int64(uint64(c6-c7) >> 2)
	goto bF
bG:
	c9 = al
	goto bH
bI:
	da = c9
	goto bJ
bL:
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(Q+7)>>3))+uint32(_consts[103]))))
	iQ = Fn3716(m, bQ)
	a = m.M
	if iQ == 0 {
		goto bx
	}
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(bQ<<1)+uint32(_consts[30]))))
	bR = bQ * 12
	q = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[31])))
	iR = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[32])))
	if uint32(iR) <= uint32(q) {
		Q = aG
		goto J
	}
	goto by
aQ:
	bT = R
	goto aR
ba:
	fY = 195
	kp = m.G0
	G = kp - 32
	m.G0 = G
	ae = fy
K:
	kq = *(*int32)(unsafe.Add(a, _consts[90]))
	if kq != 0 {
		goto bM
	}
	Fn3698(m)
	a = m.M
	goto K
a9:
	fH = B << 1
	fI = fH + 6
	if uint32(fI) < 8193 {
		goto bN
	}
	fJ = 67
	jY = m.G0
	D = jY - 32
	m.G0 = D
	ac = fI
L:
	jZ = *(*int32)(unsafe.Add(a, _consts[90]))
	if jZ != 0 {
		goto bO
	}
	Fn3698(m)
	a = m.M
	goto L
bP:
	ca = 0
	X = ca
	cb = c + x + 8
	Y = ca
	aL = ca
	e0 = b9
bQ:
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	cd = cc & 255
	if Y == 0 {
		goto q
	}
	e1 = 0
	if base.B2i32(aL == e1)|base.B2i32(uint32(aL) < uint32(cd)) == e1 {
		goto q
	}
	e2 = c + Y
	jB = *(*int32)(unsafe.Add(a, uint32(e2)+8))
	e3 = 8
	y = jB >> (uint(e3) % 32)
	z = cc >> (uint(e3) % 32)
	if 18 < uint32(y+-4352) {
		goto M
	}
	if 20 < uint32(z+-4449) {
		goto M
	}
	A = (y*21+z)*28 + -2639516
e:
	if A == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(e2)+8)) = A << 8
	cf = X
	fn = Y
	fo = aL
bR:
	fp = e0 + -1
	if fp != 0 {
		X = cf
		cb = cb + 4
		Y = fn
		aL = fo
		e0 = fp
		goto bQ
	}
	d = cf
	goto a2
F:
	eZ = 0
	fz = eZ
	fA = eX
	aO = eZ
	fB = eY
	goto bb
G:
	if base.F64_lt(I, float64(0)) != 0 {
		goto bS
	}
	eG = 2147483647
bT:
	if base.F64_ne(I, I) != 0 {
		goto bU
	}
	eH = eG
bV:
	f = eH
	goto aT
bS:
	eG = -2147483648
	goto bT
bU:
	eH = 0
	goto bV
H:
	eK = S + base.B2i32(65535 < f)
	if 159 < f {
		eU = eK
		eV = f
		goto aX
	}
	bX = c + aH
	r = *(*int32)(unsafe.Add(a, uint32(bX)))
	i3 = *(*int32)(unsafe.Add(a, uint32(bX)+4))
	if r == i3 {
		goto bW
	}
	b6 = aH
	eS = r << 2
bX:
	eT = c + b6
	*(*int32)(unsafe.Add(a, uint32(eT))) = r + 1
	*(*int32)(unsafe.Add(a, uint32(eT+eS)+8)) = f << 8
	b7 = eK
	x = b6
	goto aY
I:
	if base.F64_lt(J, float64(0)) != 0 {
		goto bY
	}
	eI = 2147483647
bZ:
	if base.F64_ne(J, J) != 0 {
		goto b0
	}
	eJ = eI
b1:
	bV = eJ
	goto aU
bY:
	eI = -2147483648
	goto bZ
b0:
	eJ = 0
	goto b1
aV:
	bW = f<<10 + bV + -56613888
	goto aW
bW:
	eL = r << 3
	eM = eL + 8
	if uint32(eM) < 8193 {
		goto b2
	}
	i4 = m.G0
	s = i4 - 32
	m.G0 = s
	T = eM
N:
	i5 = *(*int32)(unsafe.Add(a, _consts[90]))
	if i5 != 0 {
		goto b3
	}
	Fn3698(m)
	a = m.M
	goto N
f:
	eO = 2147483647
	if uint32(V) < uint32(eO) {
		goto b4
	}
	b5 = eO
b5:
	eP = c + b5
	eQ = r << 2
	eR = eQ + 8
	if eR == 0 {
		goto b6
	}
	base.MemoryCopy(m, eP, bX, eR)
b6:
	*(*int32)(unsafe.Add(a, uint32(eP)+4)) = r << 1
	b6 = b5
	eS = eQ
	goto bX
b2:
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(eL+15)>>3))+uint32(_consts[103]))))
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(eN<<1)+uint32(_consts[30]))))
	b1 = eN * 12
	u = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[31])))
	ji = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[32])))
	if uint32(ji) <= uint32(u) {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[31]))) = u + aJ
	jj = 0
	jk = *(*int32)(unsafe.Add(a, _consts[33]))
	jl = 254
	*(*uint8)(unsafe.Add(a, uint32(jk+int32(uint32(u)>>4)))) = uint8(jl)
	if aJ == jj {
		V = u
		goto f
	}
	base.MemoryFill(m, c+u, int32(0), aJ)
	V = u
	goto f
b8:
	V = b0
	goto f
b9:
	je = 0
	jf = *(*int32)(unsafe.Add(a, _consts[104]))
	*(*int32)(unsafe.Add(a, uint32(s+16))) = jf
	*(*int32)(unsafe.Add(a, uint32(s))) = T
	ho = *(*int64)(unsafe.Add(a, _consts[105]))
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = int64(uint64(ho) >> 20)
	jg = *(*int32)(unsafe.Add(a, _consts[106]))
	jh = Fn3668(m, jg, 33562026, s)
	a = m.M
	Fn2089(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	m.G0 = s + 32
	goto b8
ca:
	*(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[31]))) = t + aI
	ja = *(*int32)(unsafe.Add(a, _consts[33]))
	jb = -2
	*(*uint8)(unsafe.Add(a, uint32(ja+int32(uint32(t)>>4)))) = uint8(jb)
	if aI == 0 {
		b0 = t
		goto r
	}
	jc = 0
	jd = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, jd+t, jc, aI)
	b0 = t
	goto r
b3:
	i6 = 0
	hk = *(*int64)(unsafe.Add(a, _consts[107]))
	hl = *(*int64)(unsafe.Add(a, _consts[108]))
	dd = hk + hl
	bj = int64(*(*uint32)(unsafe.Add(a, _consts[109])))
	hm = *(*int64)(unsafe.Add(a, _consts[110]))
	if hm < 51 {
		bl = bj
		goto cb
	}
	hn = *(*int64)(unsafe.Add(a, _consts[111]))
	de = hn << 1
	df = 134217728
	if de < df {
		goto cc
	}
	bk = df
cd:
	if bj < bk {
		goto ce
	}
	dg = bj
cf:
	bl = dg
cb:
	dh = 134217728
	di = int64(*(*uint32)(unsafe.Add(a, _consts[104])))
	if uint64(di) < uint64(dh) {
		goto cg
	}
	am = 0
ch:
	dj = 1048576
	if uint64(dj) < uint64(am) {
		goto ci
	}
	dk = dj
cj:
	if uint64(am) < uint64(bl) {
		goto ck
	}
	dl = bl
cl:
	if dd < dl {
		goto cm
	}
	*(*int64)(unsafe.Add(a, _consts[107])) = 0
	Fn3717(m, dd)
	a = m.M
cm:
	if uint32(T) < 8193 {
		goto cn
	}
	i7 = Fn3718(m, T, 0)
	a = m.M
	b0 = i7
	goto r
cc:
	bk = de
	goto cd
ce:
	dg = bk
	goto cf
cg:
	am = int64(uint64(dh-di) >> 2)
	goto ch
ci:
	dk = am
	goto cj
ck:
	dl = dk
	goto cl
cn:
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(T+7)>>3))+uint32(_consts[103]))))
	i8 = Fn3716(m, bY)
	a = m.M
	if i8 == 0 {
		goto b9
	}
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(bY<<1)+uint32(_consts[30]))))
	bZ = bY * 12
	t = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[31])))
	i9 = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[32])))
	if uint32(i9) <= uint32(t) {
		T = aI
		goto N
	}
	goto ca
b7:
	jm = m.G0
	v = jm - 32
	m.G0 = v
	U = aJ
O:
	jn = *(*int32)(unsafe.Add(a, _consts[90]))
	if jn != 0 {
		goto co
	}
	Fn3698(m)
	a = m.M
	goto O
cp:
	V = b4
	goto f
cq:
	jw = 0
	jx = *(*int32)(unsafe.Add(a, _consts[104]))
	*(*int32)(unsafe.Add(a, uint32(v+16))) = jx
	*(*int32)(unsafe.Add(a, uint32(v))) = U
	ht = *(*int64)(unsafe.Add(a, _consts[105]))
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = int64(uint64(ht) >> 20)
	jy = *(*int32)(unsafe.Add(a, _consts[106]))
	jz = Fn3668(m, jy, 33562026, v)
	a = m.M
	Fn2089(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	m.G0 = v + 32
	goto cp
cr:
	*(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[31]))) = w + aK
	js = *(*int32)(unsafe.Add(a, _consts[33]))
	jt = -2
	*(*uint8)(unsafe.Add(a, uint32(js+int32(uint32(w)>>4)))) = uint8(jt)
	if aK == 0 {
		b4 = w
		goto s
	}
	ju = 0
	jv = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, jv+w, ju, aK)
	b4 = w
	goto s
co:
	jo = 0
	hp = *(*int64)(unsafe.Add(a, _consts[107]))
	hq = *(*int64)(unsafe.Add(a, _consts[108]))
	dm = hp + hq
	bm = int64(*(*uint32)(unsafe.Add(a, _consts[109])))
	hr = *(*int64)(unsafe.Add(a, _consts[110]))
	if hr < 51 {
		bo = bm
		goto cs
	}
	hs = *(*int64)(unsafe.Add(a, _consts[111]))
	dn = hs << 1
	do = 134217728
	if dn < do {
		goto ct
	}
	bn = do
cu:
	if bm < bn {
		goto cv
	}
	dp = bm
cw:
	bo = dp
cs:
	dq = 134217728
	dr = int64(*(*uint32)(unsafe.Add(a, _consts[104])))
	if uint64(dr) < uint64(dq) {
		goto cx
	}
	an = 0
cy:
	ds = 1048576
	if uint64(ds) < uint64(an) {
		goto cz
	}
	dt = ds
cA:
	if uint64(an) < uint64(bo) {
		goto cB
	}
	du = bo
cC:
	if dm < du {
		goto cD
	}
	*(*int64)(unsafe.Add(a, _consts[107])) = 0
	Fn3717(m, dm)
	a = m.M
cD:
	if uint32(U) < 8193 {
		goto cE
	}
	jp = Fn3718(m, U, 0)
	a = m.M
	b4 = jp
	goto s
ct:
	bn = dn
	goto cu
cv:
	dp = bn
	goto cw
cx:
	an = int64(uint64(dq-dr) >> 2)
	goto cy
cz:
	dt = an
	goto cA
cB:
	du = dt
	goto cC
cE:
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(U+7)>>3))+uint32(_consts[103]))))
	jq = Fn3716(m, b2)
	a = m.M
	if jq == 0 {
		goto cq
	}
	aK = int32(*(*uint16)(unsafe.Add(a, uint32(b2<<1)+uint32(_consts[30]))))
	b3 = b2 * 12
	w = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[31])))
	jr = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[32])))
	if uint32(jr) <= uint32(w) {
		U = aK
		goto O
	}
	goto cr
b4:
	b5 = V
	goto b5
aZ:
	b8 = 2147483647
	goto a0
a1:
	if 1 <= b9 {
		goto bP
	}
	eX = 0
	eY = W
	goto F
q:
	fj = X << 2
	*(*int32)(unsafe.Add(a, uint32(W+fj)+8)) = cc
	fk = X + 1
	if fk < X {
		goto cF
	}
	fl = fk
cG:
	if cd != 0 {
		goto cH
	}
	fm = fj + x
cI:
	cf = fl
	fn = fm
	fo = cd
	goto bR
M:
	aM = y + -44032
	if 11171 < uint32(aM) {
		goto P
	}
	if 26 < uint32(z+-4520) {
		goto P
	}
	cD = base.F64_convert_i32_u(aM)
	if aM == 0 {
		goto Q
	}
	if base.F64_ne(cD, cD) != 0 {
		goto Q
	}
	jC = base.I32_rem_u_s(aM&65535, int32(28))
	gl = base.F64_convert_i32_u(jC)
cJ:
	gm = float64(0)
	if base.F64_eq(gl, gm) != 0 {
		goto cK
	}
	ai = gm
cL:
	if base.F64_gt(ai, float64(-2.147483649e+09)) == 0 {
		goto R
	}
	if base.F64_lt(ai, float64(2.147483648e+09)) == 0 {
		goto R
	}
	A = base.I32_trunc_sat_f64_s(ai)
	goto e
P:
	e4 = 0
	ce = *(*int32)(unsafe.Add(a, _consts[1]))
	jE = *(*int32)(unsafe.Add(a, _consts[117]))
	e5 = ce + jE
	e6 = (z*3 + y*67) & 2047
	e7 = *(*int32)(unsafe.Add(a, uint32(e5+e6<<2)))
	if e7 == e4 {
		fi = e4
		goto S
	}
	kV = *(*float64)(unsafe.Add(a, _consts[116]))
	e8 = base.I32_trunc_sat_f64_u(kV)
	e9 = 2147483647
	if uint32(e8) < uint32(e9) {
		goto cM
	}
	fa = e9
cN:
	fb = ce + fa
	fc = *(*int32)(unsafe.Add(a, _consts[118]))
	Z = e7
	fd = e6
cO:
	if 196607 < Z {
		fe = fc
		goto cP
	}
	jF = int32(*(*uint8)(unsafe.Add(a, uint32(fb+Z>>8))))
	jG = int32(*(*uint16)(unsafe.Add(a, uint32(fb+768+jF<<9+Z<<1&510))))
	fe = jG<<2 + fc
cP:
	ff = ce + fe
	jH = *(*int32)(unsafe.Add(a, uint32(ff)+4))
	if jH != y {
		goto cQ
	}
	jI = *(*int32)(unsafe.Add(a, uint32(ff)+8))
	if jI == z {
		fi = Z
		goto S
	}
cQ:
	fg = (fd + 1) & 2047
	fh = *(*int32)(unsafe.Add(a, uint32(e5+fg<<2)))
	if fh != 0 {
		Z = fh
		fd = fg
		goto cO
	}
	A = 0
	goto e
Q:
	kU = Fn3843(m, cD, float64(28))
	a = m.M
	gl = kU
	goto cJ
R:
	jD = Fn3683(m, ai)
	a = m.M
	A = jD
	goto e
cK:
	ai = base.F64_convert_i32_u(y + z + -4519)
	goto cL
S:
	A = fi
	goto e
cM:
	fa = e8
	goto cN
cF:
	fl = 2147483647
	goto cG
cH:
	fm = Y
	goto cI
a5:
	fu = 2147483647
	goto a6
a7:
	B = fu
	goto a8
bc:
	fE = 195
	jN = m.G0
	C = jN - 32
	m.G0 = C
	ab = fD
T:
	jO = *(*int32)(unsafe.Add(a, _consts[90]))
	if jO != 0 {
		goto cR
	}
	Fn3698(m)
	a = m.M
	goto T
cS:
	aR = fG
	goto bd
cT:
	jU = 0
	jV = *(*int32)(unsafe.Add(a, _consts[104]))
	*(*int32)(unsafe.Add(a, uint32(C+16))) = jV
	*(*int32)(unsafe.Add(a, uint32(C))) = ab
	hA = *(*int64)(unsafe.Add(a, _consts[105]))
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = int64(uint64(hA) >> 20)
	jW = *(*int32)(unsafe.Add(a, _consts[106]))
	jX = Fn3668(m, jW, 33562026, C)
	a = m.M
	Fn2089(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
U:
	m.G0 = C + 32
	goto cS
cU:
	*(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[31]))) = aQ + fF
	jT = *(*int32)(unsafe.Add(a, _consts[33]))
	*(*uint8)(unsafe.Add(a, uint32(jT+int32(uint32(aQ)>>4)))) = uint8(fE)
	fG = aQ
	goto U
cR:
	jP = 0
	hw = *(*int64)(unsafe.Add(a, _consts[107]))
	hx = *(*int64)(unsafe.Add(a, _consts[108]))
	dv = hw + hx
	bp = int64(*(*uint32)(unsafe.Add(a, _consts[109])))
	hy = *(*int64)(unsafe.Add(a, _consts[110]))
	if hy < 51 {
		br = bp
		goto cV
	}
	hz = *(*int64)(unsafe.Add(a, _consts[111]))
	dw = hz << 1
	dx = 134217728
	if dw < dx {
		goto cW
	}
	bq = dx
cX:
	if bp < bq {
		goto cY
	}
	dy = bp
cZ:
	br = dy
cV:
	dz = 134217728
	dA = int64(*(*uint32)(unsafe.Add(a, _consts[104])))
	if uint64(dA) < uint64(dz) {
		goto c0
	}
	ao = 0
c1:
	dB = 1048576
	if uint64(dB) < uint64(ao) {
		goto c2
	}
	dC = dB
c3:
	if uint64(ao) < uint64(br) {
		goto c4
	}
	dD = br
c5:
	if dv < dD {
		goto c6
	}
	*(*int64)(unsafe.Add(a, _consts[107])) = 0
	Fn3717(m, dv)
	a = m.M
c6:
	if uint32(ab) < 8193 {
		goto c7
	}
	jQ = Fn3718(m, ab, fE)
	a = m.M
	fG = jQ
	goto U
cW:
	bq = dw
	goto cX
cY:
	dy = bq
	goto cZ
c0:
	ao = int64(uint64(dz-dA) >> 2)
	goto c1
c2:
	dC = ao
	goto c3
c4:
	dD = dC
	goto c5
c7:
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ab+7)>>3))+uint32(_consts[103]))))
	jR = Fn3716(m, ci)
	a = m.M
	if jR == 0 {
		goto cT
	}
	fF = int32(*(*uint16)(unsafe.Add(a, uint32(ci<<1)+uint32(_consts[30]))))
	cj = ci * 12
	aQ = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[31])))
	jS = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[32])))
	if uint32(jS) <= uint32(aQ) {
		ab = fF
		goto T
	}
	goto cU
t:
	fR = 2147483647
	if uint32(F) < uint32(fR) {
		goto c8
	}
	fS = fR
c9:
	fT = d
	aV = fS
	cp = fq + 8
da:
	kn = *(*int32)(unsafe.Add(a, uint32(cp)))
	aW = kn >> 8
	if aW < 65536 {
		cq = aV
		fU = aW
		goto db
	}
	ko = int32(uint32(aW+67043328)>>10) + -10240
	*(*uint16)(unsafe.Add(a, uint32(c+aV)+4)) = uint16(ko)
	cq = aV + 2
	fU = aW&1023 | 56320
db:
	*(*uint16)(unsafe.Add(a, uint32(c+cq)+4)) = uint16(fU)
	fV = fT + -1
	if fV != 0 {
		fT = fV
		aV = cq + 2
		cp = cp + 4
		goto da
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 67
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(F)
	fW = 0
	if fW < B {
		goto dc
	}
	fX = fW
dd:
	*(*int32)(unsafe.Add(a, uint32(c+F))) = fX
	goto i
bN:
	fM = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(fH+13)>>3))+uint32(_consts[103]))))
	fN = int32(*(*uint16)(unsafe.Add(a, uint32(fM<<1)+uint32(_consts[30]))))
	cm = fM * 12
	aT = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[31])))
	j9 = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[32])))
	if uint32(j9) <= uint32(aT) {
		goto de
	}
	*(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[31]))) = aT + fN
	ka = *(*int32)(unsafe.Add(a, _consts[33]))
	kb = 67
	*(*uint8)(unsafe.Add(a, uint32(ka+int32(uint32(aT)>>4)))) = uint8(kb)
	F = aT
	goto t
df:
	F = fL
	goto t
dg:
	j5 = 0
	j6 = *(*int32)(unsafe.Add(a, _consts[104]))
	*(*int32)(unsafe.Add(a, uint32(D+16))) = j6
	*(*int32)(unsafe.Add(a, uint32(D))) = ac
	hF = *(*int64)(unsafe.Add(a, _consts[105]))
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = int64(uint64(hF) >> 20)
	j7 = *(*int32)(unsafe.Add(a, _consts[106]))
	j8 = Fn3668(m, j7, 33562026, D)
	a = m.M
	Fn2089(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
V:
	m.G0 = D + 32
	goto df
dh:
	*(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[31]))) = aS + fK
	j4 = *(*int32)(unsafe.Add(a, _consts[33]))
	*(*uint8)(unsafe.Add(a, uint32(j4+int32(uint32(aS)>>4)))) = uint8(fJ)
	fL = aS
	goto V
bO:
	j0 = 0
	hB = *(*int64)(unsafe.Add(a, _consts[107]))
	hC = *(*int64)(unsafe.Add(a, _consts[108]))
	dE = hB + hC
	bs = int64(*(*uint32)(unsafe.Add(a, _consts[109])))
	hD = *(*int64)(unsafe.Add(a, _consts[110]))
	if hD < 51 {
		bu = bs
		goto di
	}
	hE = *(*int64)(unsafe.Add(a, _consts[111]))
	dF = hE << 1
	dG = 134217728
	if dF < dG {
		goto dj
	}
	bt = dG
dk:
	if bs < bt {
		goto dl
	}
	dH = bs
dm:
	bu = dH
di:
	dI = 134217728
	dJ = int64(*(*uint32)(unsafe.Add(a, _consts[104])))
	if uint64(dJ) < uint64(dI) {
		goto dn
	}
	ap = 0
do:
	dK = 1048576
	if uint64(dK) < uint64(ap) {
		goto dp
	}
	dL = dK
dq:
	if uint64(ap) < uint64(bu) {
		goto dr
	}
	dM = bu
ds:
	if dE < dM {
		goto dt
	}
	*(*int64)(unsafe.Add(a, _consts[107])) = 0
	Fn3717(m, dE)
	a = m.M
dt:
	if uint32(ac) < 8193 {
		goto du
	}
	j1 = Fn3718(m, ac, fJ)
	a = m.M
	fL = j1
	goto V
dj:
	bt = dF
	goto dk
dl:
	dH = bt
	goto dm
dn:
	ap = int64(uint64(dI-dJ) >> 2)
	goto do
dp:
	dL = ap
	goto dq
dr:
	dM = dL
	goto ds
du:
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ac+7)>>3))+uint32(_consts[103]))))
	j2 = Fn3716(m, ck)
	a = m.M
	if j2 == 0 {
		goto dg
	}
	fK = int32(*(*uint16)(unsafe.Add(a, uint32(ck<<1)+uint32(_consts[30]))))
	cl = ck * 12
	aS = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[31])))
	j3 = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[32])))
	if uint32(j3) <= uint32(aS) {
		ac = fK
		goto L
	}
	goto dh
de:
	fO = 67
	kc = m.G0
	E = kc - 32
	m.G0 = E
	ad = fN
W:
	kd = *(*int32)(unsafe.Add(a, _consts[90]))
	if kd != 0 {
		goto dv
	}
	Fn3698(m)
	a = m.M
	goto W
dw:
	F = fQ
	goto t
dx:
	kj = 0
	kk = *(*int32)(unsafe.Add(a, _consts[104]))
	*(*int32)(unsafe.Add(a, uint32(E+16))) = kk
	*(*int32)(unsafe.Add(a, uint32(E))) = ad
	hK = *(*int64)(unsafe.Add(a, _consts[105]))
	*(*int64)(unsafe.Add(a, uint32(E)+8)) = int64(uint64(hK) >> 20)
	kl = *(*int32)(unsafe.Add(a, _consts[106]))
	km = Fn3668(m, kl, 33562026, E)
	a = m.M
	Fn2089(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
X:
	m.G0 = E + 32
	goto dw
dy:
	*(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[31]))) = aU + fP
	ki = *(*int32)(unsafe.Add(a, _consts[33]))
	*(*uint8)(unsafe.Add(a, uint32(ki+int32(uint32(aU)>>4)))) = uint8(fO)
	fQ = aU
	goto X
dv:
	ke = 0
	hG = *(*int64)(unsafe.Add(a, _consts[107]))
	hH = *(*int64)(unsafe.Add(a, _consts[108]))
	dN = hG + hH
	bv = int64(*(*uint32)(unsafe.Add(a, _consts[109])))
	hI = *(*int64)(unsafe.Add(a, _consts[110]))
	if hI < 51 {
		bx = bv
		goto dz
	}
	hJ = *(*int64)(unsafe.Add(a, _consts[111]))
	dO = hJ << 1
	dP = 134217728
	if dO < dP {
		goto dA
	}
	bw = dP
dB:
	if bv < bw {
		goto dC
	}
	dQ = bv
dD:
	bx = dQ
dz:
	dR = 134217728
	dS = int64(*(*uint32)(unsafe.Add(a, _consts[104])))
	if uint64(dS) < uint64(dR) {
		goto dE
	}
	aq = 0
dF:
	dT = 1048576
	if uint64(dT) < uint64(aq) {
		goto dG
	}
	dU = dT
dH:
	if uint64(aq) < uint64(bx) {
		goto dI
	}
	dV = bx
dJ:
	if dN < dV {
		goto dK
	}
	*(*int64)(unsafe.Add(a, _consts[107])) = 0
	Fn3717(m, dN)
	a = m.M
dK:
	if uint32(ad) < 8193 {
		goto dL
	}
	kf = Fn3718(m, ad, fO)
	a = m.M
	fQ = kf
	goto X
dA:
	bw = dO
	goto dB
dC:
	dQ = bw
	goto dD
dE:
	aq = int64(uint64(dR-dS) >> 2)
	goto dF
dG:
	dU = aq
	goto dH
dI:
	dV = dU
	goto dJ
dL:
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ad+7)>>3))+uint32(_consts[103]))))
	kg = Fn3716(m, cn)
	a = m.M
	if kg == 0 {
		goto dx
	}
	fP = int32(*(*uint16)(unsafe.Add(a, uint32(cn<<1)+uint32(_consts[30]))))
	co = cn * 12
	aU = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[31])))
	kh = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[32])))
	if uint32(kh) <= uint32(aU) {
		ad = fP
		goto W
	}
	goto dy
c8:
	fS = F
	goto c9
dc:
	fX = B
	goto dd
dM:
	gp = base.F64_convert_i32_u(aY)
	if 0 < d {
		aZ = d
		cE = gp
		ct = aa
		cu = W
		af = aY
		goto A
	}
	a7 = gp
	ag = aa
	a2 = aY
	goto c
dN:
	kw = 0
	kx = *(*int32)(unsafe.Add(a, _consts[104]))
	*(*int32)(unsafe.Add(a, uint32(G+16))) = kx
	*(*int32)(unsafe.Add(a, uint32(G))) = ae
	hP = *(*int64)(unsafe.Add(a, _consts[105]))
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = int64(uint64(hP) >> 20)
	ky = *(*int32)(unsafe.Add(a, _consts[106]))
	kz = Fn3668(m, ky, 33562026, G)
	a = m.M
	Fn2089(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	m.G0 = G + 32
	goto dM
dO:
	*(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[31]))) = aX + fZ
	kv = *(*int32)(unsafe.Add(a, _consts[33]))
	*(*uint8)(unsafe.Add(a, uint32(kv+int32(uint32(aX)>>4)))) = uint8(fY)
	aY = aX
	goto Y
bM:
	kr = 0
	hL = *(*int64)(unsafe.Add(a, _consts[107]))
	hM = *(*int64)(unsafe.Add(a, _consts[108]))
	dW = hL + hM
	by = int64(*(*uint32)(unsafe.Add(a, _consts[109])))
	hN = *(*int64)(unsafe.Add(a, _consts[110]))
	if hN < 51 {
		bA = by
		goto dP
	}
	hO = *(*int64)(unsafe.Add(a, _consts[111]))
	dX = hO << 1
	dY = 134217728
	if dX < dY {
		goto dQ
	}
	bz = dY
dR:
	if by < bz {
		goto dS
	}
	dZ = by
dT:
	bA = dZ
dP:
	d0 = 134217728
	d1 = int64(*(*uint32)(unsafe.Add(a, _consts[104])))
	if uint64(d1) < uint64(d0) {
		goto dU
	}
	ar = 0
dV:
	d2 = 1048576
	if uint64(d2) < uint64(ar) {
		goto dW
	}
	d3 = d2
dX:
	if uint64(ar) < uint64(bA) {
		goto dY
	}
	d4 = bA
dZ:
	if dW < d4 {
		goto d0
	}
	*(*int64)(unsafe.Add(a, _consts[107])) = 0
	Fn3717(m, dW)
	a = m.M
d0:
	if uint32(ae) < 8193 {
		goto d1
	}
	ks = Fn3718(m, ae, fY)
	a = m.M
	aY = ks
	goto Y
dQ:
	bz = dX
	goto dR
dS:
	dZ = bz
	goto dT
dU:
	ar = int64(uint64(d0-d1) >> 2)
	goto dV
dW:
	d3 = ar
	goto dX
dY:
	d4 = d3
	goto dZ
d1:
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ae+7)>>3))+uint32(_consts[103]))))
	kt = Fn3716(m, cr)
	a = m.M
	if kt == 0 {
		goto dN
	}
	fZ = int32(*(*uint16)(unsafe.Add(a, uint32(cr<<1)+uint32(_consts[30]))))
	cs = cr * 12
	aX = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[31])))
	ku = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[32])))
	if uint32(ku) <= uint32(aX) {
		ae = fZ
		goto K
	}
	goto dO
ai:
	f6 = ag
	goto aj
}
func Fn1815(m *base.Module) int32 {
	b := m.M
	var be, a, g, bf, h, i, j, f, e, bg, bh, bi, d, c, k, l int32
	var n, o, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw int32
	var bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM int32
	var bN, bO, bP, bQ, p int32
	var q, r, s, t, u, bR, v, w, x, y, bS, bT, z, A, B, C int64
	var bU, bV, D, E, F, G, bW, bX, H, I, J, K, bY, bZ, L, N int64
	var O, P, b0, b1, Q, R, S, T, b2, b3, U, V, W, X, b4, b5 int64
	var Y, Z, aa, ab, b6, b7, ac, ad, ae, af, b8, b9, ag, ah, ai, aj int64
	var ca, cb, ak, al, am, an, cc, cd, ao, ap, aq, ar, ce, cf, as, at int64
	var au, av, cg, ch, aw, ax, ay, az, ci, cj, aA, aB, aC, aD, ck, cl int64
	var aE, aF, aG, aH, cm, cn, aI, aJ, aK, aL, co, cp, aM, aN, aO, aP int64
	var cq, cr, aQ, aR, aS, aT, cs, ct, aU, aV, aW, aX, cu, cv, aY, aZ int64
	var cw, cx, cy, cz, a0, a1, a2, a3, cA, cB, a4, a5, a6, a7, cC, cD int64
	var a8, a9, ba, bb, cE, cF, cG, cH, cI, cJ, cK, cL, bc, bd, cM, cN int64
	var cO, cP int64
	_ = bN
	be = m.G0
	a = be - 2160
	m.G0 = a
	g = *(*int32)(unsafe.Add(b, _consts[119]))
	if g != 0 {
		p = g
		goto b
	}
	bf = *(*int32)(unsafe.Add(b, _consts[1]))
	h = int32(*(*uint8)(unsafe.Add(b, _consts[120])))
	i = 7
	j = int32(*(*uint16)(unsafe.Add(b, uint32(h<<1)+uint32(_consts[30]))))
	f = h * 12
	e = *(*int32)(unsafe.Add(b, uint32(f)+uint32(_consts[31])))
	bg = *(*int32)(unsafe.Add(b, uint32(f)+uint32(_consts[32])))
	if uint32(bg) <= uint32(e) {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(f)+uint32(_consts[31]))) = e + j
	bh = *(*int32)(unsafe.Add(b, _consts[33]))
	*(*uint8)(unsafe.Add(b, uint32(bh+int32(uint32(e)>>4)))) = uint8(i)
	d = e
d:
	c = bf + d
	k = 0
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = k
	*(*uint8)(unsafe.Add(b, uint32(c)+5)) = uint8(k)
	l = d + 16
	n = 2147483647
	if uint32(l) < uint32(n) {
		goto e
	}
	o = n
f:
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = o
	*(*int32)(unsafe.Add(b, _consts[119])) = d
	bj = 1
	*(*uint16)(unsafe.Add(b, uint32(c)+6)) = uint16(bj)
	*(*int32)(unsafe.Add(b, uint32(c))) = 3145728
	bk = 2
	*(*uint8)(unsafe.Add(b, uint32(c)+4)) = uint8(bk)
	q = 4679815607175086080
	*(*int64)(unsafe.Add(b, uint32(a)+2112)) = q
	r = 4678380194745024512
	*(*int64)(unsafe.Add(b, uint32(a)+2128)) = r
	s = 7
	*(*int64)(unsafe.Add(b, uint32(a)+2152)) = s
	*(*float64)(unsafe.Add(b, uint32(a)+2144)) = base.F64_convert_i32_u(d)
	t = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2136)) = t
	u = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2120)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = s
	bR = *(*int64)(unsafe.Add(b, uint32(a)+2144))
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = bR
	Fn1811(m, a+2096, a+1280, a+1264, a+1248, 10)
	b = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	v = 4678381294256652288
	*(*int64)(unsafe.Add(b, uint32(a)+2080)) = v
	w = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = w
	x = 4679822204244852736
	*(*int64)(unsafe.Add(b, uint32(a)+2064)) = x
	y = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2072)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = y
	bS = *(*int64)(unsafe.Add(b, uint32(a)+2144))
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = bS
	bT = *(*int64)(unsafe.Add(b, uint32(a)+2152))
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = bT
	Fn1811(m, a+2096, a+1232, a+1216, a+1200, 10)
	b = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	z = 4678382393768280064
	*(*int64)(unsafe.Add(b, uint32(a)+2048)) = z
	A = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2056)) = A
	B = 4679821654489038848
	*(*int64)(unsafe.Add(b, uint32(a)+2032)) = B
	C = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2040)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = C
	bU = *(*int64)(unsafe.Add(b, uint32(a)+2144))
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = bU
	bV = *(*int64)(unsafe.Add(b, uint32(a)+2152))
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = bV
	Fn1811(m, a+2096, a+1184, a+1168, a+1152, 10)
	b = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	D = 4678383493279907840
	*(*int64)(unsafe.Add(b, uint32(a)+2016)) = D
	E = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2024)) = E
	F = 4679823303756480512
	*(*int64)(unsafe.Add(b, uint32(a)+2000)) = F
	G = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2008)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = G
	bW = *(*int64)(unsafe.Add(b, uint32(a)+2144))
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = bW
	bX = *(*int64)(unsafe.Add(b, uint32(a)+2152))
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = bX
	Fn1811(m, a+2096, a+1136, a+1120, a+1104, 10)
	b = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	H = 4678385692303163392
	*(*int64)(unsafe.Add(b, uint32(a)+1984)) = H
	I = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1992)) = I
	J = 4679826602291363840
	*(*int64)(unsafe.Add(b, uint32(a)+1968)) = J
	K = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1976)) = K
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = I
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = K
	bY = *(*int64)(unsafe.Add(b, uint32(a)+2144))
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = bY
	bZ = *(*int64)(unsafe.Add(b, uint32(a)+2152))
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = bZ
	Fn1811(m, a+2096, a+1088, a+1072, a+1056, 10)
	b = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	L = 4678387891326418944
	*(*int64)(unsafe.Add(b, uint32(a)+1952)) = L
	N = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1960)) = N
	O = 4679823853512294400
	*(*int64)(unsafe.Add(b, uint32(a)+1936)) = O
	P = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1944)) = P
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = L
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = N
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = O
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = P
	b0 = *(*int64)(unsafe.Add(b, uint32(a)+2144))
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = b0
	b1 = *(*int64)(unsafe.Add(b, uint32(a)+2152))
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = b1
	Fn1811(m, a+2096, a+1040, a+1024, a+1008, 10)
	b = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	Q = 4678390090349674496
	*(*int64)(unsafe.Add(b, uint32(a)+1920)) = Q
	R = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1928)) = R
	S = 4679825502779736064
	*(*int64)(unsafe.Add(b, uint32(a)+1904)) = S
	T = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1912)) = T
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = R
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = S
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = T
	b2 = *(*int64)(unsafe.Add(b, uint32(a)+2144))
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = b2
	b3 = *(*int64)(unsafe.Add(b, uint32(a)+2152))
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = b3
	Fn1811(m, a+2096, a+992, a+976, a+960, 10)
	b = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	U = 4678392289372930048
	*(*int64)(unsafe.Add(b, uint32(a)+1888)) = U
	V = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1896)) = V
	W = 4679818905709969408
	*(*int64)(unsafe.Add(b, uint32(a)+1872)) = W
	X = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1880)) = X
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = U
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = V
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = W
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = X
	b4 = *(*int64)(unsafe.Add(b, uint32(a)+2144))
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = b4
	b5 = *(*int64)(unsafe.Add(b, uint32(a)+2152))
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = b5
	Fn1811(m, a+2096, a+944, a+928, a+912, 10)
	b = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	Y = 4678394488396185600
	*(*int64)(unsafe.Add(b, uint32(a)+1856)) = Y
	Z = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1864)) = Z
	aa = 4679820554977411072
	*(*int64)(unsafe.Add(b, uint32(a)+1840)) = aa
	ab = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1848)) = ab
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = Y
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = Z
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = aa
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = ab
	b6 = *(*int64)(unsafe.Add(b, uint32(a)+2144))
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = b6
	b7 = *(*int64)(unsafe.Add(b, uint32(a)+2152))
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = b7
	Fn1811(m, a+2096, a+896, a+880, a+864, 10)
	b = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	ac = 4678396687419441152
	*(*int64)(unsafe.Add(b, uint32(a)+1824)) = ac
	ad = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1832)) = ad
	ae = 4679818355954155520
	*(*int64)(unsafe.Add(b, uint32(a)+1808)) = ae
	af = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1816)) = af
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = ac
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = ad
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = ae
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = af
	b8 = *(*int64)(unsafe.Add(b, uint32(a)+2144))
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = b8
	b9 = *(*int64)(unsafe.Add(b, uint32(a)+2152))
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = b9
	Fn1811(m, a+2096, a+848, a+832, a+816, 10)
	b = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	ag = 4678398886442696704
	*(*int64)(unsafe.Add(b, uint32(a)+1792)) = ag
	ah = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1800)) = ah
	ai = 4679816156930899968
	*(*int64)(unsafe.Add(b, uint32(a)+1776)) = ai
	aj = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1784)) = aj
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = ag
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = ah
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = ai
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = aj
	ca = *(*int64)(unsafe.Add(b, uint32(a)+2144))
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = ca
	cb = *(*int64)(unsafe.Add(b, uint32(a)+2152))
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = cb
	Fn1811(m, a+2096, a+800, a+784, a+768, 10)
	b = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	ak = 4678160292419469312
	*(*int64)(unsafe.Add(b, uint32(a)+1760)) = ak
	al = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1768)) = al
	am = 4679817806198341632
	*(*int64)(unsafe.Add(b, uint32(a)+1744)) = am
	an = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1752)) = an
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = ak
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = al
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = am
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = an
	cc = *(*int64)(unsafe.Add(b, uint32(a)+2144))
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = cc
	cd = *(*int64)(unsafe.Add(b, uint32(a)+2152))
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = cd
	Fn1811(m, a+2096, a+752, a+736, a+720, 10)
	b = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	ao = 4678401085465952256
	*(*int64)(unsafe.Add(b, uint32(a)+1728)) = ao
	ap = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1736)) = ap
	aq = 4679817256442527744
	*(*int64)(unsafe.Add(b, uint32(a)+1712)) = aq
	ar = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1720)) = ar
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = ao
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = ap
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = aq
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = ar
	ce = *(*int64)(unsafe.Add(b, uint32(a)+2144))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = ce
	cf = *(*int64)(unsafe.Add(b, uint32(a)+2152))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = cf
	Fn1811(m, a+2096, a+704, a+688, a+672, 10)
	b = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	as = 4678403284489207808
	*(*int64)(unsafe.Add(b, uint32(a)+1696)) = as
	at = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = at
	au = 4679821104733224960
	*(*int64)(unsafe.Add(b, uint32(a)+1680)) = au
	av = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1688)) = av
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = as
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = at
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = au
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = av
	cg = *(*int64)(unsafe.Add(b, uint32(a)+2144))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = cg
	ch = *(*int64)(unsafe.Add(b, uint32(a)+2152))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = ch
	Fn1811(m, a+2096, a+656, a+640, a+624, 10)
	b = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	aw = 4678404384000835584
	*(*int64)(unsafe.Add(b, uint32(a)+1664)) = aw
	ax = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1672)) = ax
	ay = 4679824403268108288
	*(*int64)(unsafe.Add(b, uint32(a)+1648)) = ay
	az = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1656)) = az
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = aw
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = ax
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = ay
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = az
	ci = *(*int64)(unsafe.Add(b, uint32(a)+2144))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = ci
	cj = *(*int64)(unsafe.Add(b, uint32(a)+2152))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = cj
	Fn1811(m, a+2096, a+608, a+592, a+576, 10)
	b = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	aA = 4678405483512463360
	*(*int64)(unsafe.Add(b, uint32(a)+1632)) = aA
	aB = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = aB
	aC = 4679822754000666624
	*(*int64)(unsafe.Add(b, uint32(a)+1616)) = aC
	aD = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = aD
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = aA
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = aB
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = aC
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = aD
	ck = *(*int64)(unsafe.Add(b, uint32(a)+2144))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = ck
	cl = *(*int64)(unsafe.Add(b, uint32(a)+2152))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = cl
	Fn1811(m, a+2096, a+560, a+544, a+528, 10)
	b = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	aE = 4678407682535718912
	*(*int64)(unsafe.Add(b, uint32(a)+1600)) = aE
	aF = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1608)) = aF
	aG = 4679824953023922176
	*(*int64)(unsafe.Add(b, uint32(a)+1584)) = aG
	aH = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1592)) = aH
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = aE
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = aF
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = aG
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = aH
	cm = *(*int64)(unsafe.Add(b, uint32(a)+2144))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = cm
	cn = *(*int64)(unsafe.Add(b, uint32(a)+2152))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = cn
	Fn1811(m, a+2096, a+512, a+496, a+480, 10)
	b = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	aI = 4676951929140543488
	*(*int64)(unsafe.Add(b, uint32(a)+1568)) = aI
	aJ = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = aJ
	aK = 4679819455465783296
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = aK
	aL = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = aL
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = aI
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = aJ
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = aK
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = aL
	co = *(*int64)(unsafe.Add(b, uint32(a)+2144))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = co
	cp = *(*int64)(unsafe.Add(b, uint32(a)+2152))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = cp
	Fn1811(m, a+2096, a+464, a+448, a+432, 10)
	b = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	aM = 4658604378607845376
	*(*int64)(unsafe.Add(b, uint32(a)+1536)) = aM
	aN = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = aN
	aO = 4679826052535549952
	*(*int64)(unsafe.Add(b, uint32(a)+1520)) = aO
	aP = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = aP
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = aM
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = aN
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = aO
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = aP
	cq = *(*int64)(unsafe.Add(b, uint32(a)+2144))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = cq
	cr = *(*int64)(unsafe.Add(b, uint32(a)+2152))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = cr
	Fn1811(m, a+2096, a+416, a+400, a+384, 10)
	b = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	aQ = 4677890912070664192
	*(*int64)(unsafe.Add(b, uint32(a)+1504)) = aQ
	aR = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = aR
	aS = 4692282282327670784
	*(*int64)(unsafe.Add(b, uint32(a)+1488)) = aS
	aT = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = aT
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = aQ
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = aR
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = aS
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = aT
	cs = *(*int64)(unsafe.Add(b, uint32(a)+2144))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = cs
	ct = *(*int64)(unsafe.Add(b, uint32(a)+2152))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = ct
	Fn1811(m, a+2096, a+368, a+352, a+336, 10)
	b = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	aU = 4658639562979934208
	*(*int64)(unsafe.Add(b, uint32(a)+1472)) = aU
	aV = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = aV
	aW = 4679827152047177728
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = aW
	aX = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = aX
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = aU
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = aV
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = aW
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = aX
	cu = *(*int64)(unsafe.Add(b, uint32(a)+2144))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = cu
	cv = *(*int64)(unsafe.Add(b, uint32(a)+2152))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = cv
	Fn1811(m, a+2096, a+320, a+304, a+288, 10)
	b = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	aY = 4679815057419272192
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = aY
	aZ = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = aZ
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = aY
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = aZ
	cw = *(*int64)(unsafe.Add(b, uint32(a)+2144))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = cw
	cx = *(*int64)(unsafe.Add(b, uint32(a)+2152))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = cx
	cy = *(*int64)(unsafe.Add(b, _consts[69]))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = cy
	cz = *(*int64)(unsafe.Add(b, _consts[68]))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = cz
	Fn1811(m, a+2096, a+272, a+256, a+240, 10)
	b = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	a0 = 4678170188024119296
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = a0
	a1 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = a1
	a2 = 4679820005221597184
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = a2
	a3 = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = a3
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = a0
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = a1
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = a2
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = a3
	cA = *(*int64)(unsafe.Add(b, uint32(a)+2144))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = cA
	cB = *(*int64)(unsafe.Add(b, uint32(a)+2152))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = cB
	Fn1811(m, a+2096, a+224, a+208, a+192, 10)
	b = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	a4 = 4678181183140397056
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = a4
	a5 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = a5
	a6 = 4679816706686713856
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = a6
	a7 = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = a7
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = a4
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = a5
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = a6
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = a7
	cC = *(*int64)(unsafe.Add(b, uint32(a)+2144))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = cC
	cD = *(*int64)(unsafe.Add(b, uint32(a)+2152))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = cD
	Fn1811(m, a+2096, a+176, a+160, a+144, 10)
	b = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	a8 = 4644900065679245312
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = a8
	a9 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = a9
	ba = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1344)) = ba
	bb = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = bb
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = a8
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = a9
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = ba
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = bb
	cE = *(*int64)(unsafe.Add(b, uint32(a)+2144))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = cE
	cF = *(*int64)(unsafe.Add(b, uint32(a)+2152))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = cF
	Fn1811(m, a+2096, a+128, a+112, a+96, 8)
	b = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	Fn2042(m, a+1328)
	b = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	cG = *(*int64)(unsafe.Add(b, uint32(a)+2144))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = cG
	cH = *(*int64)(unsafe.Add(b, uint32(a)+2152))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = cH
	cI = *(*int64)(unsafe.Add(b, _consts[121]))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = cI
	cJ = *(*int64)(unsafe.Add(b, _consts[122]))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = cJ
	cK = *(*int64)(unsafe.Add(b, uint32(a)+1328))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = cK
	cL = *(*int64)(unsafe.Add(b, uint32(a)+1336))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = cL
	Fn1811(m, a+2096, a+80, a+64, a+48, 2)
	b = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1312)) = 4635329916471083008
	bM = *(*int32)(unsafe.Add(b, _consts[123]))
	if bM != 0 {
		goto g
	}
	bN = Fn1813(m)
	b = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
g:
	bc = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = bc
	bd = 4679800763768111104
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = bd
	cM = *(*int64)(unsafe.Add(b, uint32(a)+2144))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = cM
	cN = *(*int64)(unsafe.Add(b, uint32(a)+2152))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = cN
	cO = *(*int64)(unsafe.Add(b, uint32(a)+1312))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = cO
	cP = *(*int64)(unsafe.Add(b, uint32(a)+1320))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = cP
	*(*int64)(unsafe.Add(b, uint32(a))) = bd
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = bc
	Fn1811(m, a+2096, a+32, a+16, a, 10)
	b = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	bQ = *(*int32)(unsafe.Add(b, _consts[119]))
	p = bQ
b:
	m.G0 = a + 2160
	return p
c:
	bi = Fn3696(m, j, i)
	b = m.M
	d = bi
	goto d
e:
	o = l
	goto f
a:
	return 0
}
func Fn1879(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, d, O, g, n, s, e, t, P, Q, u, v, R, S, o, w int64
	var T, U, V, W, X, Y, Z, aa, ab, ac, ad, x, ae, af, ag, ah int64
	var ai, aj, y, z, ak, al, A, am, B, an, ao, ap, C, aq, ar, as int64
	var at int64
	var au, b, i, f, av, aw, ax, D, ay, az, aA, E, aB, aC, aD, aE int32
	var p, aF, aG, aH, q, F, aI, aJ, aK, aL, aM, aN, aO, aP, aQ int32
	var aR, aS, j, r, G, H, I, J, k, aT, aU, aV, K, L, aW, h float64
	var N, l float64
	c = 0
	au = m.G0
	b = au - 400
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	aR = *(*float64)(unsafe.Add(a, uint32(l1)))
	f = i + base.I32_trunc_sat_f64_u(aR)
	av = *(*int32)(unsafe.Add(a, uint32(f)))
	if uint32(av) < 2 {
		goto b
	}
	aw = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if uint32(aw) < 2 {
		goto b
	}
	ax = *(*int32)(unsafe.Add(a, uint32(f)+4))
	d = *(*int64)(unsafe.Add(a, uint32(i+ax)+8))
	if d == 0 {
		goto b
	}
	if 18444492273895866367 < uint64(d) {
		goto j
	}
	r = base.F64_reinterpret_i64(d)
	n = 1
g:
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = n
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = r
	ay = *(*int32)(unsafe.Add(a, uint32(f)))
	if ay == 0 {
		goto k
	}
	az = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if az != 0 {
		goto l
	}
k:
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = s
c:
	P = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = Q
	u = 4677274086047481856
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = u
	v = 195
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = v
	R = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = v
	Fn1887(m, b+384, b+240, b+224)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	G = *(*float64)(unsafe.Add(a, uint32(b)+384))
	o = *(*int64)(unsafe.Add(a, uint32(b)+392))
	w = o & 4294967295
	if w != 0 {
		goto h
	}
	if base.I32_trunc_sat_f64_u(G) != 0 {
		goto h
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = V
	W = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = W
	Fn1878(m, l0, b+16, b)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
m:
	m.G0 = b + 400
	return
d:
	Fn3694(m, 42, 62960)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	Fn3694(m, 42, 62896)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	Fn3694(m, 42, 62824)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn3694(m, 42, 26296)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	if d&4398046511104 == 0 {
		goto p
	}
	D = b + 384
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(D))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(d)), float64(2.251799813685248e+15))
	O = *(*int64)(unsafe.Add(a, uint32(b)+392))
	aS = *(*float64)(unsafe.Add(a, uint32(b)+384))
	j = aS
	g = O
q:
	if g == 0 {
		goto b
	}
	if g != 7 {
		r = j
		n = g
		goto g
	}
	if base.I32_trunc_sat_f64_u(j) == 0 {
		goto b
	}
	r = j
	n = g
	goto g
p:
	j = base.F64_convert_i32_u(base.I32_wrap_i64(d))
	g = int64(uint64(d)>>43) & 255
	goto q
l:
	aA = *(*int32)(unsafe.Add(a, uint32(f)+4))
	e = *(*int64)(unsafe.Add(a, uint32(i+aA)))
	if e == 0 {
		t = 0
		*(*int64)(unsafe.Add(a, uint32(b)+392)) = t
		*(*int64)(unsafe.Add(a, uint32(b)+384)) = t
		goto c
	}
	if !(18444492273895866367 < uint64(e)) {
		*(*int64)(unsafe.Add(a, uint32(b)+392)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+384)) = e
		goto c
	}
	if e&4398046511104 != 0 {
		E = b + 384
		*(*int64)(unsafe.Add(a, uint32(E)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(E))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(e)), float64(2.251799813685248e+15))
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = int64(uint64(e)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = base.F64_convert_i32_u(base.I32_wrap_i64(e))
	goto c
a:
	return
h:
	if w != 6 {
		goto o
	}
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = o
	X = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ad
	Fn2469(m, b+320, b+208, b+192, b+176, b+160)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+328))
	if 1 < uint64(x+-1) {
		goto r
	}
	H = *(*float64)(unsafe.Add(a, uint32(b)+320))
	I = float64(0)
	p = base.F64_gt(H, I) | base.F64_lt(H, I)
s:
	J = base.F64_convert_i32_s(p)
	if p != 0 {
		l = J
		goto e
	}
	k = J
t:
	ag = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aj
	Fn1779(m, b+288, b+128, b+112)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if aG != 0 {
		goto u
	}
	aT = *(*float64)(unsafe.Add(a, uint32(b)+288))
	if base.I32_trunc_sat_f64_u(aT) == 0 {
		l = k
		goto e
	}
u:
	y = 4658921037956644864
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = y
	z = 195
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = z
	ak = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = z
	Fn1777(m, b+384, b+96, b+80, 378559351)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = A
	am = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = am
	if base.I32_wrap_i64(A) != 2 {
		goto v
	}
	aU = *(*float64)(unsafe.Add(a, uint32(b)+320))
	if base.I32_trunc_sat_f64_u(aU) == 0 {
		goto n
	}
v:
	q = *(*int32)(unsafe.Add(a, uint32(b)+344))
	if q&-129 == 67 {
		goto d
	}
	if q < 6 {
		goto d
	}
	aV = *(*float64)(unsafe.Add(a, uint32(b)+336))
	if base.B2i32(q == 7)&base.B2i32(base.I32_trunc_sat_f64_u(aV) == 0) != 0 {
		goto d
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = B
	an = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = an
	F = base.I32_wrap_i64(B)
	if F == 7 {
		goto i
	}
	if F != 33 {
		goto w
	}
	ao = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ap
	Fn1817(m, b+384, b+64)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+392))
	if 1 < uint64(C+-1) {
		goto x
	}
	K = *(*float64)(unsafe.Add(a, uint32(b)+384))
	L = float64(0)
	h = base.F64_convert_i32_u(base.F64_gt(K, L) | base.F64_lt(K, L) ^ 1)
f:
	N = float64(0)
	if base.F64_gt(h, N)|base.F64_lt(h, N) == 1 {
		goto d
	}
	l = k
e:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = l
	goto m
r:
	if base.B2i32(x == 0) != 0 {
		k = float64(0)
		goto t
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = af
	aE = Fn3680(m, b+144)
	a = m.M
	p = aE
	goto s
i:
	aW = *(*float64)(unsafe.Add(a, uint32(b)+368))
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(i+base.I32_trunc_sat_f64_u(aW))+4)))
	h = base.F64_convert_i32_u(aM & 1)
	goto f
w:
	as = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = at
	Fn1767(m, b+368, b+32)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(b)+376))
	if aL != 7 {
		l = k
		goto e
	}
	goto i
x:
	if base.B2i32(C == 0) != 0 {
		h = base.F64_convert_i32_u(int32(1))
		goto f
	}
	aq = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ar
	aJ = Fn3680(m, b+48)
	a = m.M
	h = base.F64_convert_i32_u(base.B2i32(aJ == 0))
	goto f
}
func Fn2094(m *base.Module) int32 {
	b := m.M
	var a6, a, a7, a8, a9, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk int32
	var bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw int32
	var x, y, z, A, B, c, bx, by, bz, bA, C, D, E, d, F, bB int64
	var bC, G, H, I, e, J, bD, bE, K, L, N, O, f, bF, bG, P int64
	var Q, R, S, g, bH, bI, T, U, V, W, h, bJ, bK, X, Y, Z int64
	var aa, i, bL, bM, ab, ac, ad, ae, j, bN, bO, af, ag, ah, ai, k int64
	var bP, bQ, aj, ak, al, am, l, bR, bS, an, ao, ap, aq, n, bT, bU int64
	var ar, as, at, au, o, bV, bW, av, aw, ax, ay, p, bX, bY, az, aA int64
	var aB, aC, q, bZ, b0, aD, aE, aF, aG, r, b1, b2, aH, aI, aJ, aK int64
	var s, b3, b4, aL, aM, aN, aO, b5, b6, aP, b7, b8, b9, ca, cb, aQ int64
	var aR, aS, aT, t, cc, cd, aU, aV, aW, aX, u, ce, cf, aY, aZ, a0 int64
	var a1, v, cg, ch, a2, a3, a4, a5, w, ci, cj int64
	a6 = m.G0
	a = a6 - 2448
	m.G0 = a
	x = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2440)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+2432)) = x
	a7 = *(*int32)(unsafe.Add(b, _consts[124]))
	if a7 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, _consts[124])) = 1
	y = 4679807910593691648
	*(*int64)(unsafe.Add(b, uint32(a)+2416)) = y
	z = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2424)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = z
	Fn1767(m, a+2432, a+1376)
	b = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	A = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2408)) = A
	B = 4680202635268063232
	*(*int64)(unsafe.Add(b, uint32(a)+2400)) = B
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2392)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2384)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1328)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1312)) = c
	bx = *(*int64)(unsafe.Add(b, uint32(a)+2432))
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = bx
	by = *(*int64)(unsafe.Add(b, uint32(a)+2440))
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = by
	bz = *(*int64)(unsafe.Add(b, _consts[125]))
	*(*int64)(unsafe.Add(b, uint32(a)+1344)) = bz
	bA = *(*int64)(unsafe.Add(b, _consts[126]))
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = bA
	Fn1814(m, a+2368, a+1360, a+1344, a+1328, a+1312, 3)
	b = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	C = 4676659459047555072
	*(*int64)(unsafe.Add(b, uint32(a)+2352)) = C
	D = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2360)) = D
	E = 4680203734779691008
	*(*int64)(unsafe.Add(b, uint32(a)+2336)) = E
	d = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2344)) = d
	F = 4680204284535504896
	*(*int64)(unsafe.Add(b, uint32(a)+2320)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+2328)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = d
	bB = *(*int64)(unsafe.Add(b, uint32(a)+2432))
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = bB
	bC = *(*int64)(unsafe.Add(b, uint32(a)+2440))
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = bC
	Fn1814(m, a+2368, a+1296, a+1280, a+1264, a+1248, 3)
	b = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	G = 4678603395605463040
	*(*int64)(unsafe.Add(b, uint32(a)+2304)) = G
	H = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2312)) = H
	I = 4680201535756435456
	*(*int64)(unsafe.Add(b, uint32(a)+2288)) = I
	e = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2296)) = e
	J = 4680202085512249344
	*(*int64)(unsafe.Add(b, uint32(a)+2272)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+2280)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = I
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = e
	bD = *(*int64)(unsafe.Add(b, uint32(a)+2432))
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = bD
	bE = *(*int64)(unsafe.Add(b, uint32(a)+2440))
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = bE
	Fn1814(m, a+2368, a+1232, a+1216, a+1200, a+1184, 3)
	b = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	K = 4678604495117090816
	*(*int64)(unsafe.Add(b, uint32(a)+2256)) = K
	L = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2264)) = L
	N = 4680204834291318784
	*(*int64)(unsafe.Add(b, uint32(a)+2240)) = N
	O = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2248)) = O
	f = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2232)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+2224)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = K
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = L
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = N
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = O
	bF = *(*int64)(unsafe.Add(b, uint32(a)+2432))
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = bF
	bG = *(*int64)(unsafe.Add(b, uint32(a)+2440))
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = bG
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = f
	Fn1814(m, a+2368, a+1168, a+1152, a+1136, a+1120, 3)
	b = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	P = 4678606694140346368
	*(*int64)(unsafe.Add(b, uint32(a)+2208)) = P
	Q = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2216)) = Q
	R = 4680205384047132672
	*(*int64)(unsafe.Add(b, uint32(a)+2192)) = R
	S = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2200)) = S
	g = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2184)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+2176)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = P
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = R
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = S
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = g
	bH = *(*int64)(unsafe.Add(b, uint32(a)+2432))
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = bH
	bI = *(*int64)(unsafe.Add(b, uint32(a)+2440))
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = bI
	Fn1814(m, a+2368, a+1104, a+1088, a+1072, a+1056, 3)
	b = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	T = 4678608893163601920
	*(*int64)(unsafe.Add(b, uint32(a)+2160)) = T
	U = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2168)) = U
	V = 4680205933802946560
	*(*int64)(unsafe.Add(b, uint32(a)+2144)) = V
	W = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2152)) = W
	h = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2136)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+2128)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = T
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = U
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = V
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = W
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = h
	bJ = *(*int64)(unsafe.Add(b, uint32(a)+2432))
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = bJ
	bK = *(*int64)(unsafe.Add(b, uint32(a)+2440))
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = bK
	Fn1814(m, a+2368, a+1040, a+1024, a+1008, a+992, 3)
	b = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	X = 4678611092186857472
	*(*int64)(unsafe.Add(b, uint32(a)+2112)) = X
	Y = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2120)) = Y
	Z = 4680216379163410432
	*(*int64)(unsafe.Add(b, uint32(a)+2096)) = Z
	aa = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = aa
	i = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+2080)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = X
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = Y
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = Z
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = aa
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = i
	bL = *(*int64)(unsafe.Add(b, uint32(a)+2432))
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = bL
	bM = *(*int64)(unsafe.Add(b, uint32(a)+2440))
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = bM
	Fn1814(m, a+2368, a+976, a+960, a+944, a+928, 3)
	b = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	ab = 4678613291210113024
	*(*int64)(unsafe.Add(b, uint32(a)+2064)) = ab
	ac = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2072)) = ac
	ad = 4680196587954110464
	*(*int64)(unsafe.Add(b, uint32(a)+2048)) = ad
	ae = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2056)) = ae
	j = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2040)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+2032)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = ab
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = ac
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = ad
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = ae
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = j
	bN = *(*int64)(unsafe.Add(b, uint32(a)+2432))
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = bN
	bO = *(*int64)(unsafe.Add(b, uint32(a)+2440))
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = bO
	Fn1814(m, a+2368, a+912, a+896, a+880, a+864, 3)
	b = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	af = 4678614390721740800
	*(*int64)(unsafe.Add(b, uint32(a)+2016)) = af
	ag = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2024)) = ag
	ah = 4680197137709924352
	*(*int64)(unsafe.Add(b, uint32(a)+2000)) = ah
	ai = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2008)) = ai
	k = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1992)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+1984)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = af
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = ag
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = ah
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = ai
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = k
	bP = *(*int64)(unsafe.Add(b, uint32(a)+2432))
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = bP
	bQ = *(*int64)(unsafe.Add(b, uint32(a)+2440))
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = bQ
	Fn1814(m, a+2368, a+848, a+832, a+816, a+800, 3)
	b = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	aj = 4678615490233368576
	*(*int64)(unsafe.Add(b, uint32(a)+1968)) = aj
	ak = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1976)) = ak
	al = 4680197687465738240
	*(*int64)(unsafe.Add(b, uint32(a)+1952)) = al
	am = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1960)) = am
	l = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1944)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+1936)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = aj
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = ak
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = al
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = am
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = l
	bR = *(*int64)(unsafe.Add(b, uint32(a)+2432))
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = bR
	bS = *(*int64)(unsafe.Add(b, uint32(a)+2440))
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = bS
	Fn1814(m, a+2368, a+784, a+768, a+752, a+736, 3)
	b = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	an = 4678616589744996352
	*(*int64)(unsafe.Add(b, uint32(a)+1920)) = an
	ao = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1928)) = ao
	ap = 4680198237221552128
	*(*int64)(unsafe.Add(b, uint32(a)+1904)) = ap
	aq = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1912)) = aq
	n = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1896)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+1888)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = an
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = ao
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = ap
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = aq
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = n
	bT = *(*int64)(unsafe.Add(b, uint32(a)+2432))
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = bT
	bU = *(*int64)(unsafe.Add(b, uint32(a)+2440))
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = bU
	Fn1814(m, a+2368, a+720, a+704, a+688, a+672, 3)
	b = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	ar = 4678617689256624128
	*(*int64)(unsafe.Add(b, uint32(a)+1872)) = ar
	as = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1880)) = as
	at = 4680198786977366016
	*(*int64)(unsafe.Add(b, uint32(a)+1856)) = at
	au = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1864)) = au
	o = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1848)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+1840)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = ar
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = as
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = at
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = au
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = o
	bV = *(*int64)(unsafe.Add(b, uint32(a)+2432))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = bV
	bW = *(*int64)(unsafe.Add(b, uint32(a)+2440))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = bW
	Fn1814(m, a+2368, a+656, a+640, a+624, a+608, 3)
	b = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	av = 4678618788768251904
	*(*int64)(unsafe.Add(b, uint32(a)+1824)) = av
	aw = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1832)) = aw
	ax = 4680199336733179904
	*(*int64)(unsafe.Add(b, uint32(a)+1808)) = ax
	ay = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1816)) = ay
	p = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1800)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+1792)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = av
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = aw
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = ax
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = ay
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = p
	bX = *(*int64)(unsafe.Add(b, uint32(a)+2432))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = bX
	bY = *(*int64)(unsafe.Add(b, uint32(a)+2440))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = bY
	Fn1814(m, a+2368, a+592, a+576, a+560, a+544, 3)
	b = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	az = 4678619888279879680
	*(*int64)(unsafe.Add(b, uint32(a)+1776)) = az
	aA = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1784)) = aA
	aB = 4680199886488993792
	*(*int64)(unsafe.Add(b, uint32(a)+1760)) = aB
	aC = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1768)) = aC
	q = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1752)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+1744)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = az
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = aA
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = aB
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = aC
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = q
	bZ = *(*int64)(unsafe.Add(b, uint32(a)+2432))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = bZ
	b0 = *(*int64)(unsafe.Add(b, uint32(a)+2440))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = b0
	Fn1814(m, a+2368, a+528, a+512, a+496, a+480, 3)
	b = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	aD = 4678620987791507456
	*(*int64)(unsafe.Add(b, uint32(a)+1728)) = aD
	aE = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1736)) = aE
	aF = 4680200436244807680
	*(*int64)(unsafe.Add(b, uint32(a)+1712)) = aF
	aG = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1720)) = aG
	r = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+1696)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = aD
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = aE
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = aF
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = aG
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = r
	b1 = *(*int64)(unsafe.Add(b, uint32(a)+2432))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = b1
	b2 = *(*int64)(unsafe.Add(b, uint32(a)+2440))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = b2
	Fn1814(m, a+2368, a+464, a+448, a+432, a+416, 3)
	b = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	aH = 4678622087303135232
	*(*int64)(unsafe.Add(b, uint32(a)+1680)) = aH
	aI = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1688)) = aI
	aJ = 4680200986000621568
	*(*int64)(unsafe.Add(b, uint32(a)+1664)) = aJ
	aK = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1672)) = aK
	s = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1656)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+1648)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = aH
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = aI
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = aJ
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = aK
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = s
	b3 = *(*int64)(unsafe.Add(b, uint32(a)+2432))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = b3
	b4 = *(*int64)(unsafe.Add(b, uint32(a)+2440))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = b4
	Fn1814(m, a+2368, a+400, a+384, a+368, a+352, 3)
	b = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	aL = 4678012957861347328
	*(*int64)(unsafe.Add(b, uint32(a)+1632)) = aL
	aM = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = aM
	aN = 4680203185023877120
	*(*int64)(unsafe.Add(b, uint32(a)+1616)) = aN
	aO = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = aO
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = aL
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = aM
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = aN
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = aO
	b5 = *(*int64)(unsafe.Add(b, uint32(a)+2432))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = b5
	b6 = *(*int64)(unsafe.Add(b, uint32(a)+2440))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = b6
	Fn1531(m, a+2368, a+336, a+320, a+304, 10)
	b = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1608)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1600)) = 4645322278144311296
	bq = Fn1860(m)
	b = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(b, uint32(a)+1584)) = base.F64_convert_i32_u(bq)
	aP = 7
	*(*int64)(unsafe.Add(b, uint32(a)+1592)) = aP
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = aP
	b7 = *(*int64)(unsafe.Add(b, uint32(a)+2432))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = b7
	b8 = *(*int64)(unsafe.Add(b, uint32(a)+2440))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = b8
	b9 = *(*int64)(unsafe.Add(b, uint32(a)+1600))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = b9
	ca = *(*int64)(unsafe.Add(b, uint32(a)+1608))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = ca
	cb = *(*int64)(unsafe.Add(b, uint32(a)+1584))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = cb
	Fn1531(m, a+2368, a+288, a+272, a+256, 0)
	b = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	aQ = 4678623186814763008
	*(*int64)(unsafe.Add(b, uint32(a)+1568)) = aQ
	aR = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = aR
	aS = 4680204834291318784
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = aS
	aT = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = aT
	t = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+1536)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = aQ
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = aR
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = aS
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = aT
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = t
	cc = *(*int64)(unsafe.Add(b, uint32(a)+2432))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = cc
	cd = *(*int64)(unsafe.Add(b, uint32(a)+2440))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = cd
	Fn1814(m, a+2368, a+240, a+224, a+208, a+192, 3)
	b = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	aU = 4678624286326390784
	*(*int64)(unsafe.Add(b, uint32(a)+1520)) = aU
	aV = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = aV
	aW = 4680205384047132672
	*(*int64)(unsafe.Add(b, uint32(a)+1504)) = aW
	aX = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = aX
	u = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+1488)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = aU
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = aV
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = aW
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = aX
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = u
	ce = *(*int64)(unsafe.Add(b, uint32(a)+2432))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = ce
	cf = *(*int64)(unsafe.Add(b, uint32(a)+2440))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = cf
	Fn1814(m, a+2368, a+176, a+160, a+144, a+128, 3)
	b = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	aY = 4678625385838018560
	*(*int64)(unsafe.Add(b, uint32(a)+1472)) = aY
	aZ = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = aZ
	a0 = 4680205933802946560
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = a0
	a1 = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = a1
	v = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = aY
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = aZ
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = a0
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = a1
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = v
	cg = *(*int64)(unsafe.Add(b, uint32(a)+2432))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = cg
	ch = *(*int64)(unsafe.Add(b, uint32(a)+2440))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = ch
	Fn1814(m, a+2368, a+112, a+96, a+80, a+64, 3)
	b = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	a2 = 4678626485349646336
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = a2
	a3 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = a3
	a4 = 4680216379163410432
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = a4
	a5 = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = a5
	w = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = a2
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = a3
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = a4
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = a5
	*(*int64)(unsafe.Add(b, uint32(a))) = w
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = w
	ci = *(*int64)(unsafe.Add(b, uint32(a)+2432))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = ci
	cj = *(*int64)(unsafe.Add(b, uint32(a)+2440))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = cj
	Fn1814(m, a+2368, a+48, a+32, a+16, a, 3)
	b = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
b:
	m.G0 = a + 2448
	return 73800
a:
	return 0
}
func Fn2353(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var u, b, v, w, g, h, e, x, y, z, k, A, B, C, D, l int32
	var E, F int32
	var n, o, c, p, q, G, r, H, d, I, i, s, J, K, f, L int64
	var N, O, P, Q, R, S, T, U int64
	var V, W, t, X, j float64
	u = m.G0
	b = u - 2240
	m.G0 = b
	if 33030144 <= uint32(b+192) {
		goto d
	}
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(v-(b+192)) < 131073 {
		goto d
	}
	Fn1427(m, b+192)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto c
	}
d:
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = n
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	V = *(*float64)(unsafe.Add(a, uint32(l3)))
	h = base.I32_trunc_sat_f64_u(V)
	e = g + h
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(x) < 2 {
		goto f
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 1 < uint32(y) {
		goto g
	}
f:
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = o
a:
	q = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = q
	G = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = G
	if base.I32_wrap_i64(q) != 0 {
		goto h
	}
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = base.F64_convert_i32_u(h)
	r = 72
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = r
	H = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = H
	Fn2157(m, b+176, b+96, 1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto c
	}
h:
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(B) < 3 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(C) < 3 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(e)+4))
	d = *(*int64)(unsafe.Add(a, uint32(g+D)+16))
	if d == 0 {
		goto b
	}
	if 18444492273895866367 < uint64(d) {
		goto i
	}
	f = 1
	j = base.F64_reinterpret_i64(d)
e:
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = j
	L = *(*int64)(unsafe.Add(a, _consts[127]))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = L
	N = *(*int64)(unsafe.Add(a, _consts[128]))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l2)))
	S = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = f
	U = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b))) = U
	Fn2505(m, l0, b+64, b+48, b+32, b+16, b)
	a = m.M
	F = m.ExcPending
	if F == 0 {
		m.G0 = b + 2240
		return
	}
c:
	return
g:
	z = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = *(*int64)(unsafe.Add(a, uint32(g+z)+8))
	if c == 0 {
		p = 0
		*(*int64)(unsafe.Add(a, uint32(b)+152)) = p
		*(*int64)(unsafe.Add(a, uint32(b)+144)) = p
		goto a
	}
	if !(18444492273895866367 < uint64(c)) {
		*(*int64)(unsafe.Add(a, uint32(b)+152)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+144)) = c
		goto a
	}
	if c&4398046511104 != 0 {
		k = b + 144
		*(*int64)(unsafe.Add(a, uint32(k)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(k))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(c)), float64(2.251799813685248e+15))
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = int64(uint64(c)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = base.F64_convert_i32_u(base.I32_wrap_i64(c))
	goto a
b:
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = base.F64_convert_i32_u(h)
	s = 72
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = s
	J = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = J
	Fn2157(m, b+144, b+80, 2)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto c
	}
	K = *(*int64)(unsafe.Add(a, uint32(b)+152))
	X = *(*float64)(unsafe.Add(a, uint32(b)+144))
	f = K
	j = X
	goto e
i:
	if d&4398046511104 == 0 {
		goto j
	}
	l = b + 144
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(l))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(d)), float64(2.251799813685248e+15))
	I = *(*int64)(unsafe.Add(a, uint32(b)+152))
	W = *(*float64)(unsafe.Add(a, uint32(b)+144))
	i = I
	t = W
k:
	if base.I32_wrap_i64(i) != 0 {
		f = i
		j = t
		goto e
	}
	goto b
j:
	i = int64(uint64(d)>>43) & 255
	t = base.F64_convert_i32_u(base.I32_wrap_i64(d))
	goto k
}
func Fn2406(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var u, b, v, w, g, h, e, x, y, z, k, A, B, C, D, l int32
	var E, F int32
	var n, o, c, p, q, G, r, H, d, I, i, s, J, K, f, L int64
	var N, O, P, Q, R, S, T, U int64
	var V, W, t, X, j float64
	u = m.G0
	b = u - 2240
	m.G0 = b
	if 33030144 <= uint32(b+192) {
		goto d
	}
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(v-(b+192)) < 131073 {
		goto d
	}
	Fn1427(m, b+192)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto c
	}
d:
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = n
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	V = *(*float64)(unsafe.Add(a, uint32(l3)))
	h = base.I32_trunc_sat_f64_u(V)
	e = g + h
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(x) < 2 {
		goto f
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 1 < uint32(y) {
		goto g
	}
f:
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = o
a:
	q = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = q
	G = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = G
	if base.I32_wrap_i64(q) != 0 {
		goto h
	}
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = base.F64_convert_i32_u(h)
	r = 72
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = r
	H = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = H
	Fn2157(m, b+176, b+96, 1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto c
	}
h:
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(B) < 3 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(C) < 3 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(e)+4))
	d = *(*int64)(unsafe.Add(a, uint32(g+D)+16))
	if d == 0 {
		goto b
	}
	if 18444492273895866367 < uint64(d) {
		goto i
	}
	f = 1
	j = base.F64_reinterpret_i64(d)
e:
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = j
	L = *(*int64)(unsafe.Add(a, _consts[127]))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = L
	N = *(*int64)(unsafe.Add(a, _consts[128]))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l2)))
	S = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = f
	U = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b))) = U
	Fn2508(m, l0, b+64, b+48, b+32, b+16, b)
	a = m.M
	F = m.ExcPending
	if F == 0 {
		m.G0 = b + 2240
		return
	}
c:
	return
g:
	z = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = *(*int64)(unsafe.Add(a, uint32(g+z)+8))
	if c == 0 {
		p = 0
		*(*int64)(unsafe.Add(a, uint32(b)+152)) = p
		*(*int64)(unsafe.Add(a, uint32(b)+144)) = p
		goto a
	}
	if !(18444492273895866367 < uint64(c)) {
		*(*int64)(unsafe.Add(a, uint32(b)+152)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+144)) = c
		goto a
	}
	if c&4398046511104 != 0 {
		k = b + 144
		*(*int64)(unsafe.Add(a, uint32(k)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(k))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(c)), float64(2.251799813685248e+15))
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = int64(uint64(c)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = base.F64_convert_i32_u(base.I32_wrap_i64(c))
	goto a
b:
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = base.F64_convert_i32_u(h)
	s = 72
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = s
	J = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = J
	Fn2157(m, b+144, b+80, 2)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto c
	}
	K = *(*int64)(unsafe.Add(a, uint32(b)+152))
	X = *(*float64)(unsafe.Add(a, uint32(b)+144))
	f = K
	j = X
	goto e
i:
	if d&4398046511104 == 0 {
		goto j
	}
	l = b + 144
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(l))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(d)), float64(2.251799813685248e+15))
	I = *(*int64)(unsafe.Add(a, uint32(b)+152))
	W = *(*float64)(unsafe.Add(a, uint32(b)+144))
	i = I
	t = W
k:
	if base.I32_wrap_i64(i) != 0 {
		f = i
		j = t
		goto e
	}
	goto b
j:
	i = int64(uint64(d)>>43) & 255
	t = base.F64_convert_i32_u(base.I32_wrap_i64(d))
	goto k
}
func Fn2505(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var A, b, B, C, n, D, o, p, q, k, e, E, F, G, c, f int32
	var r, H, I, s, t, u, l, g, J, K, L, d, h, v, N, O int32
	var P, Q, R, w, x, S, T, U, i, V, W int32
	var j, X, Y, Z, aa, ab, ac, ad, ae, y, af, ag, ah, ai, aj, ak int64
	var al, am, an, ao, ap, aq, ar, z, as, at, au, av, aw, ax, ay, az int64
	var aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP int64
	var aQ, aR, aS, aT, aU, aV, aW int64
	var aX float64
	_ = W
	A = m.G0
	b = A - 2528
	m.G0 = b
	if 33030144 <= uint32(b+480) {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(B-(b+480)) < 131073 {
		goto b
	}
	Fn1427(m, b+480)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
b:
	j = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(l0))) = j
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = j
	n = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if n == 195 {
		goto e
	}
	if n != 67 {
		goto f
	}
	D = *(*int32)(unsafe.Add(a, _consts[1]))
	o = int32(*(*uint8)(unsafe.Add(a, _consts[40])))
	p = 72
	q = int32(*(*uint16)(unsafe.Add(a, uint32(o<<1)+uint32(_consts[30]))))
	k = o * 12
	e = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[31])))
	E = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[32])))
	if uint32(E) <= uint32(e) {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[31]))) = e + q
	F = *(*int32)(unsafe.Add(a, _consts[33]))
	*(*uint8)(unsafe.Add(a, uint32(F+int32(uint32(e)>>4)))) = uint8(p)
	c = e
h:
	f = D + c
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = c + 16
	r = 0
	*(*int32)(unsafe.Add(a, uint32(f))) = r
	X = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = Y
	Fn3768(m, c, r, b+288)
	a = m.M
	Z = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aa
	Fn3768(m, c, 1, b+272)
	a = m.M
	ab = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ac
	Fn3768(m, c, 2, b+256)
	a = m.M
	ad = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ae
	Fn3768(m, c, 3, b+240)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f))) = 4
	y = 72
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = y
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = base.F64_convert_i32_u(c)
	af = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	ai = *(*int64)(unsafe.Add(a, uint32(l2)))
	aj = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ah
	Fn2353(m, l0, b+224, b+208, b+192)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
c:
	m.G0 = b + 2528
	return
a:
	return
i:
	U = m.G0
	i = U - 16
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 33561488
	*(*int32)(unsafe.Add(a, uint32(i))) = 33561850
	V = *(*int32)(unsafe.Add(a, _consts[106]))
	W = Fn3668(m, V, 33561868, i)
	a = m.M
	Fn2089(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ax = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ay
	Fn3806(m, b+464, b+176, 60112, 1725640)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+472))
	if P == 6 {
		goto j
	}
	az = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aK
	Fn2506(m, b+416, b+160, b+144, b+128, b+112, b+96, b+80)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
d:
	aV = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aW
	goto c
e:
	I = *(*int32)(unsafe.Add(a, _consts[1]))
	s = int32(*(*uint8)(unsafe.Add(a, _consts[40])))
	t = 72
	u = int32(*(*uint16)(unsafe.Add(a, uint32(s<<1)+uint32(_consts[30]))))
	l = s * 12
	g = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[31])))
	J = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[32])))
	if uint32(J) <= uint32(g) {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[31]))) = g + u
	K = *(*int32)(unsafe.Add(a, _consts[33]))
	*(*uint8)(unsafe.Add(a, uint32(K+int32(uint32(g)>>4)))) = uint8(t)
	d = g
l:
	h = I + d
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = d + 16
	v = 0
	*(*int32)(unsafe.Add(a, uint32(h))) = v
	ak = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = al
	Fn3768(m, d, v, b+400)
	a = m.M
	am = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = an
	Fn3768(m, d, 1, b+384)
	a = m.M
	ao = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ap
	Fn3768(m, d, 2, b+368)
	a = m.M
	aq = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ar
	Fn3768(m, d, 3, b+352)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h))) = 4
	z = 72
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = z
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = base.F64_convert_i32_u(d)
	as = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	av = *(*int64)(unsafe.Add(a, uint32(l2)))
	aw = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = au
	Fn2406(m, l0, b+336, b+320, b+304)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto c
g:
	G = Fn3696(m, q, p)
	a = m.M
	c = G
	goto h
k:
	L = Fn3696(m, u, t)
	a = m.M
	d = L
	goto l
j:
	R = *(*int32)(unsafe.Add(a, _consts[1]))
	aX = *(*float64)(unsafe.Add(a, uint32(b)+464))
	w = base.I32_trunc_sat_f64_u(aX)
	x = *(*int32)(unsafe.Add(a, uint32(R+w)))
	if 2646 <= uint32(x) {
		goto i
	}
	aL = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aU
	S = *(*int32)(unsafe.Add(a, uint32(x<<2)+uint32(_consts[129])))
	m.T0[S].(func(*base.Module, int32, int64, int32, int32, int32, int32, int32))(m, b+416, base.I64_extend_i32_u(w)|17179869184, b+64, b+48, b+32, b+16, b)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn2508(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var A, b, B, C, n, D, o, p, q, k, e, E, F, G, c, f int32
	var r, H, I, s, t, u, l, g, J, K, L, d, h, v, N, O int32
	var P, Q, R, w, x, S, T, U, i, V, W int32
	var j, X, Y, Z, aa, ab, ac, ad, ae, y, af, ag, ah, ai, aj, ak int64
	var al, am, an, ao, ap, aq, ar, z, as, at, au, av, aw, ax, ay, az int64
	var aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP int64
	var aQ, aR, aS, aT, aU, aV, aW int64
	var aX float64
	_ = W
	A = m.G0
	b = A - 2528
	m.G0 = b
	if 33030144 <= uint32(b+480) {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(B-(b+480)) < 131073 {
		goto b
	}
	Fn1427(m, b+480)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
b:
	j = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(l0))) = j
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = j
	n = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if n == 195 {
		goto e
	}
	if n != 67 {
		goto f
	}
	D = *(*int32)(unsafe.Add(a, _consts[1]))
	o = int32(*(*uint8)(unsafe.Add(a, _consts[40])))
	p = 72
	q = int32(*(*uint16)(unsafe.Add(a, uint32(o<<1)+uint32(_consts[30]))))
	k = o * 12
	e = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[31])))
	E = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[32])))
	if uint32(E) <= uint32(e) {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[31]))) = e + q
	F = *(*int32)(unsafe.Add(a, _consts[33]))
	*(*uint8)(unsafe.Add(a, uint32(F+int32(uint32(e)>>4)))) = uint8(p)
	c = e
h:
	f = D + c
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = c + 16
	r = 0
	*(*int32)(unsafe.Add(a, uint32(f))) = r
	X = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = Y
	Fn3768(m, c, r, b+288)
	a = m.M
	Z = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aa
	Fn3768(m, c, 1, b+272)
	a = m.M
	ab = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ac
	Fn3768(m, c, 2, b+256)
	a = m.M
	ad = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ae
	Fn3768(m, c, 3, b+240)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f))) = 4
	y = 72
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = y
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = base.F64_convert_i32_u(c)
	af = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	ai = *(*int64)(unsafe.Add(a, uint32(l2)))
	aj = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ah
	Fn2353(m, l0, b+224, b+208, b+192)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
c:
	m.G0 = b + 2528
	return
a:
	return
i:
	U = m.G0
	i = U - 16
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 33561488
	*(*int32)(unsafe.Add(a, uint32(i))) = 33561850
	V = *(*int32)(unsafe.Add(a, _consts[106]))
	W = Fn3668(m, V, 33561868, i)
	a = m.M
	Fn2089(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ax = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ay
	Fn3806(m, b+464, b+176, 60112, 1725568)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+472))
	if P == 6 {
		goto j
	}
	az = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aK
	Fn2506(m, b+416, b+160, b+144, b+128, b+112, b+96, b+80)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
d:
	aV = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aW
	goto c
e:
	I = *(*int32)(unsafe.Add(a, _consts[1]))
	s = int32(*(*uint8)(unsafe.Add(a, _consts[40])))
	t = 72
	u = int32(*(*uint16)(unsafe.Add(a, uint32(s<<1)+uint32(_consts[30]))))
	l = s * 12
	g = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[31])))
	J = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[32])))
	if uint32(J) <= uint32(g) {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[31]))) = g + u
	K = *(*int32)(unsafe.Add(a, _consts[33]))
	*(*uint8)(unsafe.Add(a, uint32(K+int32(uint32(g)>>4)))) = uint8(t)
	d = g
l:
	h = I + d
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = d + 16
	v = 0
	*(*int32)(unsafe.Add(a, uint32(h))) = v
	ak = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = al
	Fn3768(m, d, v, b+400)
	a = m.M
	am = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = an
	Fn3768(m, d, 1, b+384)
	a = m.M
	ao = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ap
	Fn3768(m, d, 2, b+368)
	a = m.M
	aq = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ar
	Fn3768(m, d, 3, b+352)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h))) = 4
	z = 72
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = z
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = base.F64_convert_i32_u(d)
	as = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	av = *(*int64)(unsafe.Add(a, uint32(l2)))
	aw = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = au
	Fn2406(m, l0, b+336, b+320, b+304)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto c
g:
	G = Fn3696(m, q, p)
	a = m.M
	c = G
	goto h
k:
	L = Fn3696(m, u, t)
	a = m.M
	d = L
	goto l
j:
	R = *(*int32)(unsafe.Add(a, _consts[1]))
	aX = *(*float64)(unsafe.Add(a, uint32(b)+464))
	w = base.I32_trunc_sat_f64_u(aX)
	x = *(*int32)(unsafe.Add(a, uint32(R+w)))
	if 2646 <= uint32(x) {
		goto i
	}
	aL = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aU
	S = *(*int32)(unsafe.Add(a, uint32(x<<2)+uint32(_consts[129])))
	m.T0[S].(func(*base.Module, int32, int64, int32, int32, int32, int32, int32))(m, b+416, base.I64_extend_i32_u(w)|17179869184, b+64, b+48, b+32, b+16, b)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn3833(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	i = *(*int32)(unsafe.Add(a, uint32(l4<<2)+uint32(_consts[130])))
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
	L = B<<(uint(bo)%32) - l3<<(uint(bo)%32) + 34158240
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
	ew = *(*int32)(unsafe.Add(a, uint32(ak<<2)+uint32(_consts[131])))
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
	eG = *(*int32)(unsafe.Add(a, uint32(B<<(uint(bC)%32)+34158232+U<<2)))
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
	e7 = *(*float64)(unsafe.Add(a, uint32(ae)+uint32(_consts[132])))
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
	eZ = *(*float64)(unsafe.Add(a, uint32(t)+uint32(_consts[132])))
	ad = ab + t
	e0 = *(*float64)(unsafe.Add(a, uint32(ad)))
	e1 = *(*float64)(unsafe.Add(a, uint32(t)+uint32(_consts[133])))
	e2 = *(*float64)(unsafe.Add(a, uint32(ad+8)))
	e3 = *(*float64)(unsafe.Add(a, uint32(t)+uint32(_consts[134])))
	e4 = *(*float64)(unsafe.Add(a, uint32(ad+16)))
	e5 = *(*float64)(unsafe.Add(a, uint32(t)+uint32(_consts[135])))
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
