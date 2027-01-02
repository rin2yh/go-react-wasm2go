package p158

import (
	base "github.com/rin2yh/goreact/compiler/internal/engine/base"
	_ "github.com/rin2yh/goreact/compiler/internal/engine/p157"
	"unsafe"
)

func Fn705(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var bC, b, bD, bE, e, c, bF, bG, bH, bI, bJ, bK, bL, bM, o, p int32
	var al, bN, bO, bP, q, am, bQ, bR, bS, bT, bU, r, s, an, bV, bW int32
	var bX, t, ao, bY, bZ, b0, b1, b2, u, v, ap, b3, b4, b5, w, aq int32
	var b6, b7, b8, b9, ca, x, y, ar, cb, cc, cd, z, as, ce, cf, cg int32
	var ch, ci, A, B, at, cj, ck, cl, C, au, g, D, cm, f, av, cn int32
	var co, cp, cq, aw, cr, cs, ct, cu, cv, cw, cx, E, F, ax, ay, cy int32
	var cz, cA, cB, cC, cD, cE, cF, cG int32
	var d, az, aA, G, aB, cH, H, aC, aD, aE, cI, cJ, cK, cL, aF, aG int64
	var aH, aI, aJ, aK, cM, cN, cO, cP, cQ, cR, cS, cT, aL, cU, cV, cW int64
	var cX, cY, cZ, c0, aM, aN, aO, aP, c1, c2, c3, c4, c5, c6, h, c7 int64
	var I, aQ, aR, J, K, c8, c9, da, db, dc, dd, de, df, aS, dg, dh int64
	var di, dj, dk, dl, dm, aT, aU, aV, aW, dn, do, dp, dq, dr, ds, dt int64
	var du, i, dv, L, aX, aY, N, O, dw, dx, dy, dz, dA, dB, dC, dD int64
	var aZ, dE, dF, dG, dH, dI, dJ, dK, a0, a1, P, Q, dL, dM, dN, dO int64
	var dP, dQ, dR, dS, j, dT, R, a2, a3, S, T, dU, dV, dW, dX, dY int64
	var dZ, d0, d1, a4, d2, d3, d4, d5, d6, d7, d8, a5, a6, U, V, d9 int64
	var ea, eb, ec, ed, ee, ef, eg, k, eh, W, a7, a8, X, Y, ei, ej int64
	var ek, el, em, en, eo, ep, a9, eq, er, es, et, eu, ev, ew, ba, bb int64
	var Z, aa, ex, ey, ez, eA, eB, eC, bc, eD, eE, eF, eG, eH, bd, eI int64
	var eJ, eK, eL, eM, eN, be, bf, eO, eP, bg, bh, bi, bj, eQ, ab, bk int64
	var bl, bm, eR, ac, bn, bo, eS, eT, bp, bq, eU, eV, eW, eX, eY, eZ int64
	var e0, e1, br, e2, e3, e4, e5, e6, e7, e8, e9, fa, fb, fc, fd, fe int64
	var ff, fg, fh int64
	var fi, fj, bs, bt, fk, bu, bv, ad, ae, bw, af, ag, bx, ah, ai, by float64
	var aj, ak, bz, fl, fm, bA, bB, l, n, fn float64
	bC = m.G0
	b = bC - 3696
	m.G0 = b
	if 33030144 <= uint32(b+1648) {
		goto d
	}
	bD = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(bD-(b+1648)) < 131073 {
		goto d
	}
	Fn8678(m, b+1648)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
d:
	d = 0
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
	az = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if base.I32_wrap_i64(az) != 0 {
		G = az
		goto u
	}
	Fn9120(m, b+1456, 2)
	a = m.M
	fi = *(*float64)(unsafe.Add(a, uint32(b)+1456))
	aA = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = aA
	*(*float64)(unsafe.Add(a, uint32(l3))) = fi
	G = aA
u:
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	c = e + l1
	fj = *(*float64)(unsafe.Add(a, uint32(c)+184))
	*(*float64)(unsafe.Add(a, uint32(b)+1632)) = fj
	aB = int64(*(*uint8)(unsafe.Add(a, uint32(c)+192)))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = aB
	cH = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = cH
	Fn9067(m, b+1456, b+1296)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = H
	bs = *(*float64)(unsafe.Add(a, uint32(b)+1456))
	*(*float64)(unsafe.Add(a, uint32(b)+1616)) = bs
	if base.I32_wrap_i64(H) != 4 {
		goto v
	}
	aC = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = aC
	aD = 4683343939988619264
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = aC
	Fn9085(m, b+1600, b+1280)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
w:
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = cL
	Fn9558(m, b+1584, b+1264, b+1248)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	fk = *(*float64)(unsafe.Add(a, uint32(b)+1584))
	aF = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*uint8)(unsafe.Add(a, uint32(c)+192)) = uint8(aF)
	*(*float64)(unsafe.Add(a, uint32(c)+184)) = fk
	if uint32(base.I32_wrap_i64(aF)) < 3 {
		goto e
	}
	Fn10056(m, l1)
	a = m.M
e:
	aG = int64(*(*uint8)(unsafe.Add(a, uint32(c)+208)))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = aG
	bu = *(*float64)(unsafe.Add(a, uint32(c)+200))
	*(*float64)(unsafe.Add(a, uint32(b)+1632)) = bu
	if aG != 72 {
		goto x
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(bu))+12))
	if bJ == 0 {
		goto y
	}
	aH = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = aH
	Fn10157(m, b+1568, b+1168, 111680, 2978088)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = aJ
	cM = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = cP
	Fn9870(m, b+1456, b+1152, b+1136, b+1120)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = cR
z:
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = c0
A:
	bv = *(*float64)(unsafe.Add(a, uint32(c)+216))
	*(*float64)(unsafe.Add(a, uint32(b)+1632)) = bv
	q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+224)))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = base.I64_extend_i32_u(q)
	if q == 0 {
		goto f
	}
	am = base.I32_trunc_sat_f64_u(bv)
	if q != 7 {
		goto B
	}
	if am == 0 {
		goto f
	}
B:
	c5 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = c6
	Fn10157(m, b+1456, b+1056, 246176, 2978160)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	h = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = h
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = c7
	if h == 0 {
		goto C
	}
	ad = *(*float64)(unsafe.Add(a, uint32(b)+1616))
	if h != 7 {
		ae = ad
		I = h
		goto g
	}
	if base.I32_trunc_sat_f64_u(ad) != 0 {
		ae = ad
		I = h
		goto g
	}
C:
	ae = float64(-1)
	I = 1
g:
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = I
	*(*float64)(unsafe.Add(a, uint32(b)+1600)) = ae
	if q != 72 {
		goto D
	}
	bR = *(*int32)(unsafe.Add(a, uint32(e+am)+12))
	if bR == 0 {
		goto E
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = aQ
	Fn10157(m, b+1456, b+976, 111680, 2978232)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = J
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = db
	Fn9870(m, b+1456, b+960, b+944, b+928)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	dc = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = dd
F:
	dl = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = dm
G:
	bw = *(*float64)(unsafe.Add(a, uint32(c)+232))
	*(*float64)(unsafe.Add(a, uint32(b)+1632)) = bw
	t = int32(*(*uint8)(unsafe.Add(a, uint32(c)+240)))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = base.I64_extend_i32_u(t)
	if t == 0 {
		goto h
	}
	ao = base.I32_trunc_sat_f64_u(bw)
	if t != 7 {
		goto H
	}
	if ao == 0 {
		goto h
	}
H:
	dt = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = du
	Fn10157(m, b+1456, b+864, 246088, 2978304)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	i = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = i
	dv = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = dv
	if i == 0 {
		goto I
	}
	af = *(*float64)(unsafe.Add(a, uint32(b)+1616))
	if i != 7 {
		ag = af
		L = i
		goto i
	}
	if base.I32_trunc_sat_f64_u(af) != 0 {
		ag = af
		L = i
		goto i
	}
I:
	ag = float64(0)
	L = 2
i:
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = L
	*(*float64)(unsafe.Add(a, uint32(b)+1600)) = ag
	if t != 72 {
		goto J
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(e+ao)+12))
	if bZ == 0 {
		goto K
	}
	aX = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = aX
	Fn10157(m, b+1456, b+784, 111680, 2978376)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = N
	dw = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = dz
	Fn9870(m, b+1456, b+768, b+752, b+736)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	dA = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = dB
L:
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = dK
M:
	bx = *(*float64)(unsafe.Add(a, uint32(c)+248))
	*(*float64)(unsafe.Add(a, uint32(b)+1632)) = bx
	w = int32(*(*uint8)(unsafe.Add(a, uint32(c)+256)))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = base.I64_extend_i32_u(w)
	if w == 0 {
		goto j
	}
	aq = base.I32_trunc_sat_f64_u(bx)
	if w != 7 {
		goto N
	}
	if aq == 0 {
		goto j
	}
N:
	dR = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = dS
	Fn10157(m, b+1456, b+672, 246104, 2978448)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	j = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = j
	dT = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = dT
	if j == 0 {
		goto O
	}
	ah = *(*float64)(unsafe.Add(a, uint32(b)+1616))
	if j != 7 {
		ai = ah
		R = j
		goto k
	}
	if base.I32_trunc_sat_f64_u(ah) != 0 {
		ai = ah
		R = j
		goto k
	}
O:
	ai = float64(0)
	R = 2
k:
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = R
	*(*float64)(unsafe.Add(a, uint32(b)+1600)) = ai
	if w != 72 {
		goto P
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(e+aq)+12))
	if b7 == 0 {
		goto Q
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = a2
	Fn10157(m, b+1456, b+592, 111680, 2978520)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = S
	dU = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = dX
	Fn9870(m, b+1456, b+576, b+560, b+544)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	dY = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = dZ
R:
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = d8
S:
	by = *(*float64)(unsafe.Add(a, uint32(c)+264))
	*(*float64)(unsafe.Add(a, uint32(b)+1632)) = by
	z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+272)))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = base.I64_extend_i32_u(z)
	if z == 0 {
		goto l
	}
	as = base.I32_trunc_sat_f64_u(by)
	if z != 7 {
		goto T
	}
	if as == 0 {
		goto l
	}
T:
	ef = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = eg
	Fn10157(m, b+1456, b+480, 142880, 2978592)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	k = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = k
	eh = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = eh
	if k == 0 {
		goto U
	}
	aj = *(*float64)(unsafe.Add(a, uint32(b)+1616))
	if k != 7 {
		ak = aj
		W = k
		goto m
	}
	if base.I32_trunc_sat_f64_u(aj) != 0 {
		ak = aj
		W = k
		goto m
	}
U:
	ak = float64(0)
	W = 2
m:
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = W
	*(*float64)(unsafe.Add(a, uint32(b)+1600)) = ak
	if z != 72 {
		goto V
	}
	cf = *(*int32)(unsafe.Add(a, uint32(e+as)+12))
	if cf == 0 {
		goto W
	}
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = a7
	Fn10157(m, b+1456, b+400, 111680, 2978664)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = X
	ei = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = el
	Fn9870(m, b+1456, b+384, b+368, b+352)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	em = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = em
	en = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = en
X:
	ev = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = ew
Y:
	bz = *(*float64)(unsafe.Add(a, uint32(c)+280))
	*(*float64)(unsafe.Add(a, uint32(b)+1632)) = bz
	C = int32(*(*uint8)(unsafe.Add(a, uint32(c)+288)))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = base.I64_extend_i32_u(C)
	if C == 0 {
		goto n
	}
	au = base.I32_trunc_sat_f64_u(bz)
	if C != 7 {
		goto Z
	}
	if au == 0 {
		goto n
	}
Z:
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1616)) = base.F64_convert_i32_u(l1)
	bc = int64(*(*uint8)(unsafe.Add(a, uint32(c)+304)))
	fl = *(*float64)(unsafe.Add(a, uint32(c)+296))
	*(*float64)(unsafe.Add(a, uint32(b)+1600)) = fl
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bc
	eD = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = eD
	g = b + 1344
	D = b + 288
	cm = m.G0
	f = cm - 48
	m.G0 = f
	av = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if av == 6 {
		goto aa
	}
	if av != 33 {
		goto ab
	}
	eE = *(*int64)(unsafe.Add(a, uint32(D)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(D)))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = eF
	Fn8721(m, f+32, f+16)
	a = m.M
	eG = *(*int64)(unsafe.Add(a, uint32(f)+40))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(f)+32))
	*(*int64)(unsafe.Add(a, uint32(f))) = eH
	Fn8779(m, g, f)
	a = m.M
o:
	m.G0 = f + 48
	bd = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	if 1 < uint64(bd+-1) {
		goto ac
	}
	bA = *(*float64)(unsafe.Add(a, uint32(b)+1344))
	bB = float64(0)
	if base.F64_gt(bA, bB)|base.F64_lt(bA, bB) == 1 {
		goto p
	}
q:
	Fn10017(m, 42, 243456)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
v:
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = 4607182418800017408
	aE = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = aE
	if H != aE {
		goto w
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = 1
	bt = base.F64_add(bs, float64(1))
	*(*float64)(unsafe.Add(a, uint32(b)+1584)) = bt
	bH = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+192)) = uint8(bH)
	*(*float64)(unsafe.Add(a, uint32(c)+184)) = bt
	goto e
x:
	aM = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = aM
	Fn10157(m, b+1536, b+1232, 111680, 6196920)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	aO = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = aP
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = c4
	Fn9870(m, b+1616, b+1216, b+1200, b+1184)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	goto A
y:
	bM = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
	o = Fn10049(m, bM, 72)
	a = m.M
	p = e + o
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = o + 16
	al = 0
	*(*int32)(unsafe.Add(a, uint32(p))) = al
	cS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = cT
	Fn10109(m, o, al, b+1104)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1424)) = base.F64_convert_i32_u(o)
	aL = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = aL
	cU = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = cW
	Fn9301(m, b+1456, b+1088, b+1072)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = cY
	goto z
n:
	Fn10017(m, 42, 97192)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	Fn10017(m, 42, 97192)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	Fn10017(m, 42, 97192)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn10017(m, 42, 97192)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn10017(m, 42, 97192)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	aT = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = aT
	Fn10157(m, b+1504, b+1040, 111680, 6196992)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	aV = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = aV
	dn = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = dq
	Fn9870(m, b+1456, b+1024, b+1008, b+992)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	dr = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = ds
	goto G
E:
	bU = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
	r = Fn10049(m, bU, 72)
	a = m.M
	s = e + r
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = r + 16
	an = 0
	*(*int32)(unsafe.Add(a, uint32(s))) = an
	de = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = df
	Fn10109(m, r, an, b+912)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1408)) = base.F64_convert_i32_u(r)
	aS = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = aS
	dg = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = di
	Fn9301(m, b+1456, b+896, b+880)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	dj = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = dk
	goto F
J:
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = a0
	Fn10157(m, b+1456, b+848, 111680, 6197064)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	P = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = P
	dL = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = dO
	Fn9870(m, b+1456, b+832, b+816, b+800)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	dP = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = dQ
	goto M
K:
	b2 = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
	u = Fn10049(m, b2, 72)
	a = m.M
	v = e + u
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = u + 16
	ap = 0
	*(*int32)(unsafe.Add(a, uint32(v))) = ap
	dC = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = dD
	Fn10109(m, u, ap, b+720)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1392)) = base.F64_convert_i32_u(u)
	aZ = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aZ
	dE = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = dG
	Fn9301(m, b+1456, b+704, b+688)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	dH = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = dI
	goto L
P:
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = a5
	Fn10157(m, b+1456, b+656, 111680, 6197136)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = U
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = ec
	Fn9870(m, b+1456, b+640, b+624, b+608)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	ed = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = ee
	goto S
Q:
	ca = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
	x = Fn10049(m, ca, 72)
	a = m.M
	y = e + x
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = x + 16
	ar = 0
	*(*int32)(unsafe.Add(a, uint32(y))) = ar
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = d1
	Fn10109(m, x, ar, b+528)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1376)) = base.F64_convert_i32_u(x)
	a4 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = a4
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = d4
	Fn9301(m, b+1456, b+512, b+496)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = d6
	goto R
V:
	ba = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ba
	Fn10157(m, b+1456, b+464, 111680, 6197208)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = Z
	ex = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = eA
	Fn9870(m, b+1456, b+448, b+432, b+416)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	eB = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = eC
	goto Y
W:
	ci = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
	A = Fn10049(m, ci, 72)
	a = m.M
	B = e + A
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = A + 16
	at = 0
	*(*int32)(unsafe.Add(a, uint32(B))) = at
	eo = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ep
	Fn10109(m, A, at, b+336)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1360)) = base.F64_convert_i32_u(A)
	a9 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = a9
	eq = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = er
	es = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = es
	Fn9301(m, b+1456, b+320, b+304)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	et = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = eu
	goto X
aa:
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 2
	cn = *(*int32)(unsafe.Add(a, _consts[0]))
	fm = *(*float64)(unsafe.Add(a, uint32(D)))
	co = *(*int32)(unsafe.Add(a, uint32(cn+base.I32_trunc_sat_f64_u(fm))))
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(co)+uint32(_consts[3]))))
	*(*float64)(unsafe.Add(a, uint32(g))) = base.F64_convert_i32_u(int32(uint32(cp)>>4) & 1)
	goto o
ab:
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(g))) = 0
	goto o
p:
	aw = b + 1456
	Fn9120(m, aw, 16)
	a = m.M
	eK = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = eN
	Fn10157(m, aw, b+256, 376, 2978736)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	be = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = bf
	eO = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = eP
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = be
	Fn9306(m, b+1456, b+240, b+224)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	l = *(*float64)(unsafe.Add(a, uint32(l2)))
	bg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	bh = bg + -1
	if 3 < uint64(bh) {
		goto b
	}
	switch base.I32_wrap_i64(bh) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto ad
	}
	bi = base.I64_reinterpret_f64(l)
	if 18444492273895866367 < uint64(bi) {
		goto ae
	}
	bj = bi
af:
	ab = bj
r:
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = ab
	n = *(*float64)(unsafe.Add(a, uint32(l3)))
	bk = G + -1
	if 3 < uint64(bk) {
		goto c
	}
	switch base.I32_wrap_i64(bk) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto ag
	}
	bl = base.I64_reinterpret_f64(n)
	if 18444492273895866367 < uint64(bl) {
		goto ah
	}
	bm = bl
ai:
	ac = bm
s:
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = ac
	bn = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bo
	eS = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = eT
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bo
	Fn9895(m, b+1552, b+208, b+192, b+176, 2, b+1328)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	if C != 72 {
		goto aj
	}
	cu = *(*int32)(unsafe.Add(a, uint32(e+au)+12))
	if cu == 0 {
		goto ak
	}
	bp = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bp
	Fn10157(m, b+1488, b+96, 111680, 2978808)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	eU = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = eZ
	Fn9870(m, b+1520, b+80, b+64, b+48)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
t:
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = e6
al:
	fh = int64(*(*uint8)(unsafe.Add(a, uint32(c)+192)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fh
	fn = *(*float64)(unsafe.Add(a, uint32(c)+184))
	*(*float64)(unsafe.Add(a, uint32(l0))) = fn
	m.G0 = b + 3696
	return
ac:
	if bd == 0 {
		goto q
	}
	eI = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = eJ
	cq = Fn10003(m, b+272)
	a = m.M
	if cq == 0 {
		goto q
	}
	goto p
b:
	ab = bg<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(l)) | -2251799813685248
	goto r
ad:
	if base.F64_ge(l, float64(0)) == 0 {
		goto am
	}
	if base.F64_lt(l, float64(4.294967296e+09)) != 0 {
		goto b
	}
am:
	eQ = Fn9997(m, l)
	a = m.M
	ab = eQ
	goto r
ae:
	bj = 9221120237041090560
	goto af
c:
	ac = G<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(n)) | -2251799813685248
	goto s
ag:
	if base.F64_ge(n, float64(0)) == 0 {
		goto an
	}
	if base.F64_lt(n, float64(4.294967296e+09)) != 0 {
		goto c
	}
an:
	eR = Fn9997(m, n)
	a = m.M
	ac = eR
	goto s
ah:
	bm = 9221120237041090560
	goto ai
aj:
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = e8
	Fn10157(m, b+1472, b+160, 111680, 6197280)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = fe
	Fn9870(m, b+1456, b+144, b+128, b+112)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	ff = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = fg
	goto al
ak:
	cx = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
	E = Fn10049(m, cx, 72)
	a = m.M
	F = e + E
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = 2
	ax = 16
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = E + ax
	ay = 0
	*(*int32)(unsafe.Add(a, uint32(F))) = ay
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = e1
	Fn10109(m, E, ay, b+32)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1312)) = base.F64_convert_i32_u(E)
	br = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = br
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b))) = e4
	Fn9301(m, b+1520, b+ax, b)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	goto t
	goto t
}
func Fn1516(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var bG, b, bH, bI, W, c, f, bJ, g, D, bK, X, Y, Z, bL, bM int32
	var bN, bO, bP, aa, h, bQ, i, E, bR, ab, ac, ad, bS, bT, ae, j int32
	var bU, k, F, bV, af, ag, ah, bW, bX, bY, ai, l, bZ, n, G, b0 int32
	var aj, ak, al, b1, b2, e, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc int32
	var cd, am, H, ce, cf, an, o, cg, p, I, ch, ao, ap, aq, ci, cj int32
	var ck, cl, cm, cn, co, cp, cq, cr, cs, ct, cu, cv, cw, ar, J, cx int32
	var cy, as, q, cz, r, K, cA, at, au, av, cB, cC, aw, s, cD, t int32
	var L, cE, ax, ay, az, cF, cG, aA, u, cH, v, N, cI, aB, aC, aD int32
	var cJ, cK, cL, cM, cN, aE, w, cO, x, O, cP, aF, aG, aH, cQ, cR int32
	var cS, cT int32
	var d, cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8 int64
	var c9, da, db, aI, dc, dd, de, df, dg, dh, di, dj, P, Q, aJ, aK int64
	var dk, dl, dm, dn, do, dp, dq, dr, aL, aM, ds, dt, du, dv, dw, dx int64
	var dy, dz, dA, dB, dC, dD, dE, dF, R, S, aN, aO, dG, dH, dI, dJ int64
	var dK, aP, aQ, y, dL, dM, aR, dN, dO, dP, dQ, dR, z, dS, dT, dU int64
	var dV, aS, dW, dX, dY, dZ, d0, d1, d2, d3, d4, d5, d6, d7, d8, d9 int64
	var aT, aU, ea, eb, ec, ed, ee, ef, eg, eh, ei, ej, ek, el, em, en int64
	var aV, aW, eo, ep, aX, aY, eq, er, es, et, eu, ev, aZ, ew, ex, ey int64
	var ez, eA, a0, a1, A, eB, eC, a2, eD, eE, eF, eG, eH, a3, a4, B int64
	var eI, eJ, a5, eK, eL, eM, eN, eO, eP, a6, a7, eQ, eR, a8, a9, T int64
	var eS, ba, eT, eU, eV, eW, eX, eY, eZ, e0, e1, e2, e3, e4, e5, e6 int64
	var U, V, bb, bc, e7, e8, e9, fa, fb, fc, bd, be, fd, fe, ff, fg int64
	var fh, fi, fj, fk, bf, bg, fl, fm, bh, bi, fn, fo, fp, fq, fr, fs int64
	var bj, ft, fu, bk, fv, fw, fx, fy, fz, fA, bl, bm, fB, fC, bn, bo int64
	var fD, fE, fF, fG, fH, fI, bp int64
	var fJ, fK, bq, br, fL, fM, fN, fO, fP, fQ, C, fR, bs, bt, fS, bu float64
	var bv, bw, bx, fT, fU, by, bz, fV, bA, bB, fW, bC, bD, bE, bF, fX float64
	var fY, fZ, f0, f1, f2, f3, f4 float64
	bG = m.G0
	b = bG - 3696
	m.G0 = b
	if 33030144 <= uint32(b+1648) {
		goto g
	}
	bH = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(bH-(b+1648)) < 131073 {
		goto g
	}
	Fn8678(m, b+1648)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
g:
	d = 0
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
	cU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = cV
	W = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	fJ = *(*float64)(unsafe.Add(a, uint32(l3)))
	cW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if cW == 7 {
		goto x
	}
	f = W
y:
	if f == 0 {
		g = W
		goto z
	}
	bJ = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	g = bJ
z:
	if g == 0 {
		goto h
	}
	D = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[4])))
	if int32(uint32(D)>>16) != g {
		goto h
	}
	bK = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	X = c + bK
	Y = D & 65535
	Z = Y << 3
	cX = int64(*(*uint8)(unsafe.Add(a, uint32(X+Y+Z&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = cX
	fK = *(*float64)(unsafe.Add(a, uint32(X+Z+D&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1472)) = fK
A:
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = c3
	Fn10157(m, b+1584, b+1264, 136208, 3911640)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	c7 = *(*int64)(unsafe.Add(a, uint32(l3)))
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = c9
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = c7
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = c6
	Fn9870(m, b+1472, b+1248, b+1232, b+1216)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	da = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = da
	db = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = db
	Fn10157(m, b+1632, b+1200, 130528, 3911712)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	aI = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	if 1 < uint64(aI+-1) {
		goto B
	}
	bq = *(*float64)(unsafe.Add(a, uint32(b)+1632))
	br = float64(0)
	if base.F64_gt(bq, br)|base.F64_lt(bq, br) == 1 {
		goto i
	}
j:
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = 37
	C = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+1616)) = C
	e = c + l1
	dI = int64(*(*uint8)(unsafe.Add(a, uint32(e)+64)))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = dI
	fR = *(*float64)(unsafe.Add(a, uint32(e)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+1600)) = fR
	dJ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = dK
	Fn10157(m, b+1472, b+960, 3152, 3912072)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	aP = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = aQ
	y = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = y
	dL = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = dM
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = aP
	Fn9870(m, b+1424, b+944, b+928, b+912)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	aR = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	if 1 < uint64(aR+-1) {
		goto C
	}
	bs = *(*float64)(unsafe.Add(a, uint32(b)+1424))
	bt = float64(0)
	if base.F64_gt(bs, bt)|base.F64_lt(bs, bt) == 1 {
		goto k
	}
c:
	ei = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = ej
	an = 0
	fT = *(*float64)(unsafe.Add(a, uint32(l3)))
	ek = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if ek == 7 {
		goto D
	}
	o = an
E:
	if o == 0 {
		p = an
		goto F
	}
	cg = int32(*(*uint16)(unsafe.Add(a, uint32(c+o)+6)))
	p = cg
F:
	if p == 0 {
		goto l
	}
	I = *(*int32)(unsafe.Add(a, uint32(c+p<<2&28)+uint32(_consts[5])))
	if int32(uint32(I)>>16) != p {
		goto l
	}
	ch = *(*int32)(unsafe.Add(a, uint32(c+o)+12))
	ao = c + ch
	ap = I & 65535
	aq = ap << 3
	el = int64(*(*uint8)(unsafe.Add(a, uint32(ao+ap+aq&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = el
	fU = *(*float64)(unsafe.Add(a, uint32(ao+aq+I&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1472)) = fU
G:
	aV = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = aV
	eo = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ep
	Fn10157(m, b+1472, b+560, 130592, 3912792)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	aX = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = aY
	eq = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = er
	es = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	et = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = et
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = es
	Fn9870(m, b+1472, b+544, b+528, b+512)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	eu = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ev
	Fn10157(m, b+1616, b+496, 140296, 3912864)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	if 1 < uint64(aZ+-1) {
		goto H
	}
	by = *(*float64)(unsafe.Add(a, uint32(b)+1616))
	bz = float64(0)
	if base.F64_gt(by, bz)|base.F64_lt(by, bz) == 1 {
		goto m
	}
b:
	e1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = e2
	as = 0
	fX = *(*float64)(unsafe.Add(a, uint32(l3)))
	e3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if e3 == 7 {
		goto I
	}
	q = as
J:
	if q == 0 {
		r = as
		goto K
	}
	cz = int32(*(*uint16)(unsafe.Add(a, uint32(c+q)+6)))
	r = cz
K:
	if r == 0 {
		goto n
	}
	K = *(*int32)(unsafe.Add(a, uint32(c+r<<2&28)+uint32(_consts[6])))
	if int32(uint32(K)>>16) != r {
		goto n
	}
	cA = *(*int32)(unsafe.Add(a, uint32(c+q)+12))
	at = c + cA
	au = K & 65535
	av = au << 3
	e4 = int64(*(*uint8)(unsafe.Add(a, uint32(at+au+av&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = e4
	fY = *(*float64)(unsafe.Add(a, uint32(at+av+K&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1472)) = fY
L:
	U = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = U
	bb = 4633359591634108416
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = bb
	bc = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = V
	e7 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = e8
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bb
	Fn9870(m, b+1472, b+160, b+144, b+128)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	aw = 0
	fZ = *(*float64)(unsafe.Add(a, uint32(l3)))
	e9 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if e9 == 7 {
		goto M
	}
	s = aw
N:
	if s == 0 {
		t = aw
		goto O
	}
	cD = int32(*(*uint16)(unsafe.Add(a, uint32(c+s)+6)))
	t = cD
O:
	if t == 0 {
		goto o
	}
	L = *(*int32)(unsafe.Add(a, uint32(c+t<<2&28)+uint32(_consts[7])))
	if int32(uint32(L)>>16) != t {
		goto o
	}
	cE = *(*int32)(unsafe.Add(a, uint32(c+s)+12))
	ax = c + cE
	ay = L & 65535
	az = ay << 3
	fa = int64(*(*uint8)(unsafe.Add(a, uint32(ax+ay+az&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = fa
	f0 = *(*float64)(unsafe.Add(a, uint32(ax+az+L&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1472)) = f0
P:
	bd = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bd
	fd = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = fe
	Fn9881(m, b+1472, b+96, b+80)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	ff = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = fg
	aA = 0
	f1 = *(*float64)(unsafe.Add(a, uint32(l3)))
	fh = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if fh == 7 {
		goto Q
	}
	u = aA
R:
	if u == 0 {
		v = aA
		goto S
	}
	cH = int32(*(*uint16)(unsafe.Add(a, uint32(c+u)+6)))
	v = cH
S:
	if v == 0 {
		goto p
	}
	N = *(*int32)(unsafe.Add(a, uint32(c+v<<2&28)+uint32(_consts[8])))
	if int32(uint32(N)>>16) != v {
		goto p
	}
	cI = *(*int32)(unsafe.Add(a, uint32(c+u)+12))
	aB = c + cI
	aC = N & 65535
	aD = aC << 3
	fi = int64(*(*uint8)(unsafe.Add(a, uint32(aB+aC+aD&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = fi
	f2 = *(*float64)(unsafe.Add(a, uint32(aB+aD+N&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1472)) = f2
T:
	bf = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = bf
	fl = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = fl
	fm = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = fm
	Fn10157(m, b+1472, b+48, 3152, 3913584)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	bh = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = bi
	fn = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	fq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = fq
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = fp
	Fn9870(m, b+1472, b+32, b+16, b)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	cM = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if cM == 0 {
		goto U
	}
	fr = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = fs
d:
	m.G0 = b + 3696
	return
a:
	return
x:
	f = base.I32_trunc_sat_f64_u(fJ)
	goto y
h:
	cY = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = cZ
	Fn9162(m, b+1472, b+1280, 444960, 3911568)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	goto A
e:
	fv = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = fv
	fw = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = fw
	aE = 0
	f3 = *(*float64)(unsafe.Add(a, uint32(l3)))
	fx = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if fx == 7 {
		goto V
	}
	w = aE
W:
	if w == 0 {
		x = aE
		goto X
	}
	cO = int32(*(*uint16)(unsafe.Add(a, uint32(c+w)+6)))
	x = cO
X:
	if x == 0 {
		goto q
	}
	O = *(*int32)(unsafe.Add(a, uint32(c+x<<2&28)+uint32(_consts[9])))
	if int32(uint32(O)>>16) != x {
		goto q
	}
	cP = *(*int32)(unsafe.Add(a, uint32(c+w)+12))
	aF = c + cP
	aG = O & 65535
	aH = aG << 3
	fy = int64(*(*uint8)(unsafe.Add(a, uint32(aF+aG+aH&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = fy
	f4 = *(*float64)(unsafe.Add(a, uint32(aF+aH+O&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1472)) = f4
Y:
	bl = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = bl
	fB = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = fB
	fC = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = fC
	Fn10157(m, b+1472, b+640, 3152, 3912648)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	bn = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = bo
	fD = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = fE
	fF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	fG = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = fG
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = fF
	Fn9870(m, b+1472, b+624, b+608, b+592)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	cT = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if cT == 0 {
		goto Z
	}
	fH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = fI
	goto d
f:
	cN = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if cN == 0 {
		goto aa
	}
	ft = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = fu
	goto d
i:
	de = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = de
	df = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = df
	aa = 0
	fL = *(*float64)(unsafe.Add(a, uint32(l3)))
	dg = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if dg == 7 {
		goto ab
	}
	h = aa
ac:
	if h == 0 {
		i = aa
		goto ad
	}
	bQ = int32(*(*uint16)(unsafe.Add(a, uint32(c+h)+6)))
	i = bQ
ad:
	if i == 0 {
		goto r
	}
	E = *(*int32)(unsafe.Add(a, uint32(c+i<<2&28)+uint32(_consts[10])))
	if int32(uint32(E)>>16) != i {
		goto r
	}
	bR = *(*int32)(unsafe.Add(a, uint32(c+h)+12))
	ab = c + bR
	ac = E & 65535
	ad = ac << 3
	dh = int64(*(*uint8)(unsafe.Add(a, uint32(ab+ac+ad&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = dh
	fM = *(*float64)(unsafe.Add(a, uint32(ab+ad+E&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1472)) = fM
ae:
	P = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = P
	aJ = 4636103972657037312
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = aJ
	aK = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = Q
	dk = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = dl
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = aJ
	Fn9870(m, b+1472, b+1152, b+1136, b+1120)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	dm = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = dn
	ae = 0
	fN = *(*float64)(unsafe.Add(a, uint32(l3)))
	do = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if do == 7 {
		goto af
	}
	j = ae
ag:
	if j == 0 {
		k = ae
		goto ah
	}
	bU = int32(*(*uint16)(unsafe.Add(a, uint32(c+j)+6)))
	k = bU
ah:
	if k == 0 {
		goto s
	}
	F = *(*int32)(unsafe.Add(a, uint32(c+k<<2&28)+uint32(_consts[11])))
	if int32(uint32(F)>>16) != k {
		goto s
	}
	bV = *(*int32)(unsafe.Add(a, uint32(c+j)+12))
	af = c + bV
	ag = F & 65535
	ah = ag << 3
	dp = int64(*(*uint8)(unsafe.Add(a, uint32(af+ag+ah&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = dp
	fO = *(*float64)(unsafe.Add(a, uint32(af+ah+F&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1472)) = fO
ai:
	aL = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = aL
	ds = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = dt
	Fn10157(m, b+1568, b+1088, 130592, 3911928)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	du = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	dx = *(*int64)(unsafe.Add(a, uint32(l3)))
	dy = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = dz
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = dx
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = dw
	Fn9870(m, b+1472, b+1072, b+1056, b+1040)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	dA = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = dB
	ai = 0
	fP = *(*float64)(unsafe.Add(a, uint32(l3)))
	dC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if dC == 7 {
		goto aj
	}
	l = ai
ak:
	if l == 0 {
		n = ai
		goto al
	}
	bZ = int32(*(*uint16)(unsafe.Add(a, uint32(c+l)+6)))
	n = bZ
al:
	if n == 0 {
		goto t
	}
	G = *(*int32)(unsafe.Add(a, uint32(c+n<<2&28)+uint32(_consts[12])))
	if int32(uint32(G)>>16) != n {
		goto t
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(c+l)+12))
	aj = c + b0
	ak = G & 65535
	al = ak << 3
	dD = int64(*(*uint8)(unsafe.Add(a, uint32(aj+ak+al&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = dD
	fQ = *(*float64)(unsafe.Add(a, uint32(aj+al+G&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1472)) = fQ
am:
	R = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = R
	aN = 4636244710145392640
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = aN
	aO = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = S
	dG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = dH
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = aN
	Fn9870(m, b+1472, b+1008, b+992, b+976)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	goto b
B:
	if aI == 0 {
		goto j
	}
	dc = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = dd
	bP = Fn10003(m, b+1184)
	a = m.M
	if bP == 0 {
		goto j
	}
	goto i
ab:
	h = base.I32_trunc_sat_f64_u(fL)
	goto ac
r:
	di = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = dj
	Fn9162(m, b+1472, b+1168, 444056, 3911784)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	goto ae
af:
	j = base.I32_trunc_sat_f64_u(fN)
	goto ag
s:
	dq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = dr
	Fn9162(m, b+1472, b+1104, 443768, 3911856)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	goto ai
aj:
	l = base.I32_trunc_sat_f64_u(fP)
	goto ak
t:
	dE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = dF
	Fn9162(m, b+1472, b+1024, 444056, 3912000)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	goto am
k:
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1568)) = C
	dP = int64(*(*uint8)(unsafe.Add(a, uint32(e)+80)))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = dP
	fS = *(*float64)(unsafe.Add(a, uint32(e)+72))
	*(*float64)(unsafe.Add(a, uint32(b)+1552)) = fS
	dQ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = dR
	Fn10157(m, b+1536, b+880, 130592, 3912144)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = z
	dS = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = dV
	Fn9870(m, b+1392, b+864, b+848, b+832)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	aS = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	if 1 < uint64(aS+-1) {
		goto an
	}
	bu = *(*float64)(unsafe.Add(a, uint32(b)+1392))
	bv = float64(0)
	if base.F64_gt(bu, bv)|base.F64_lt(bu, bv) == 1 {
		goto u
	}
	goto c
C:
	if aR == 0 {
		goto c
	}
	dN = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = dO
	b5 = Fn10003(m, b+896)
	a = m.M
	if b5 == 0 {
		goto c
	}
	goto k
u:
	dY = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = dZ
	Fn10157(m, b+1568, b+800, 130592, 3912216)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = d1
	Fn10157(m, b+1552, b+784, 368, 3912288)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = d5
	Fn10157(m, b+1520, b+768, 3152, 3912360)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = d7
	Fn10157(m, b+1504, b+752, 127160, 3912432)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = d9
	Fn10157(m, b+1488, b+736, 368, 3912504)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	bw = *(*float64)(unsafe.Add(a, uint32(b)+1552))
	aT = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	bx = *(*float64)(unsafe.Add(a, uint32(b)+1488))
	aU = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	if aU != 1 {
		goto ao
	}
	if aT != 1 {
		goto c
	}
	if base.F64_eq(bw, bx) != 0 {
		goto e
	}
	goto c
an:
	if aS == 0 {
		goto c
	}
	dW = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = dX
	b8 = Fn10003(m, b+816)
	a = m.M
	if b8 == 0 {
		goto c
	}
	goto u
ao:
	am = base.I32_wrap_i64(aT)
	H = base.I32_wrap_i64(aU)
	if H&-129 != 67 {
		goto ap
	}
	if am&-129 == 67 {
		goto aq
	}
ap:
	if H != am {
		goto c
	}
	if H != 4 {
		goto ar
	}
	ea = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = ed
	ce = Fn10146(m, b+720, b+704)
	a = m.M
	if ce == 0 {
		goto e
	}
	goto c
ar:
	if base.I32_trunc_sat_f64_u(bw) == base.I32_trunc_sat_f64_u(bx) {
		goto e
	}
	goto c
aq:
	ee = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = eh
	cf = Fn10130(m, b+688, b+672)
	a = m.M
	if cf == 0 {
		goto c
	}
	goto e
D:
	o = base.I32_trunc_sat_f64_u(fT)
	goto E
l:
	em = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = em
	en = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = en
	Fn9162(m, b+1472, b+576, 443768, 3912720)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	goto G
m:
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1600)) = C
	ey = int64(*(*uint8)(unsafe.Add(a, uint32(e)+80)))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = ey
	fV = *(*float64)(unsafe.Add(a, uint32(e)+72))
	*(*float64)(unsafe.Add(a, uint32(b)+1584)) = fV
	ez = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = eA
	Fn10157(m, b+1472, b+464, 130592, 3912936)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = a1
	A = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = A
	eB = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = eC
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = a0
	Fn9870(m, b+1360, b+448, b+432, b+416)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	if 1 < uint64(a2+-1) {
		goto as
	}
	bA = *(*float64)(unsafe.Add(a, uint32(b)+1360))
	bB = float64(0)
	if base.F64_gt(bA, bB)|base.F64_lt(bA, bB) == 1 {
		goto v
	}
	goto b
H:
	if aZ == 0 {
		goto b
	}
	ew = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = ex
	cm = Fn10003(m, b+480)
	a = m.M
	if cm == 0 {
		goto b
	}
	goto m
v:
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1600)) = C
	eF = int64(*(*uint8)(unsafe.Add(a, uint32(e)+80)))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = eF
	fW = *(*float64)(unsafe.Add(a, uint32(e)+72))
	*(*float64)(unsafe.Add(a, uint32(b)+1584)) = fW
	eG = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = eH
	Fn10157(m, b+1472, b+384, 3152, 3913008)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = a4
	B = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = B
	eI = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = eJ
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = a3
	Fn9870(m, b+1328, b+368, b+352, b+336)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	if 1 < uint64(a5+-1) {
		goto at
	}
	bC = *(*float64)(unsafe.Add(a, uint32(b)+1328))
	bD = float64(0)
	if base.F64_gt(bC, bD)|base.F64_lt(bC, bD) == 1 {
		goto w
	}
	goto b
as:
	if a2 == 0 {
		goto b
	}
	eD = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = eE
	cp = Fn10003(m, b+400)
	a = m.M
	if cp == 0 {
		goto b
	}
	goto v
w:
	eM = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = eN
	Fn10157(m, b+1600, b+304, 130592, 3913080)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	eO = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = eP
	Fn10157(m, b+1472, b+288, 368, 3913152)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = a6
	eQ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = eR
	Fn10157(m, b+1472, b+272, 3152, 3913224)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = a8
	Fn10157(m, b+1472, b+256, 368, 3913296)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = T
	eS = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = eS
	bE = *(*float64)(unsafe.Add(a, uint32(b)+1584))
	bF = *(*float64)(unsafe.Add(a, uint32(b)+1536))
	ba = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	if ba != 1 {
		goto au
	}
	if T != 1 {
		goto b
	}
	if base.F64_eq(bE, bF) != 0 {
		goto f
	}
	goto b
at:
	if a5 == 0 {
		goto b
	}
	eK = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = eL
	cs = Fn10003(m, b+320)
	a = m.M
	if cs == 0 {
		goto b
	}
	goto w
au:
	ar = base.I32_wrap_i64(T)
	J = base.I32_wrap_i64(ba)
	if J&-129 != 67 {
		goto av
	}
	if ar&-129 == 67 {
		goto aw
	}
av:
	if J != ar {
		goto b
	}
	if J != 4 {
		goto ax
	}
	eT = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = eW
	cx = Fn10146(m, b+240, b+224)
	a = m.M
	if cx == 0 {
		goto f
	}
	goto b
ax:
	if base.I32_trunc_sat_f64_u(bE) == base.I32_trunc_sat_f64_u(bF) {
		goto f
	}
	goto b
aw:
	eX = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = e0
	cy = Fn10130(m, b+208, b+192)
	a = m.M
	if cy == 0 {
		goto b
	}
	goto f
I:
	q = base.I32_trunc_sat_f64_u(fX)
	goto J
n:
	e5 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = e6
	Fn9162(m, b+1472, b+176, 444056, 3913368)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	goto L
M:
	s = base.I32_trunc_sat_f64_u(fZ)
	goto N
o:
	fb = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = fc
	Fn9162(m, b+1472, b+112, 444040, 3913440)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	goto P
Q:
	u = base.I32_trunc_sat_f64_u(f1)
	goto R
p:
	fj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = fj
	fk = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = fk
	Fn9162(m, b+1472, b+64, 443768, 3913512)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	goto T
U:
	bj = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bj
	*(*int64)(unsafe.Add(a, uint32(l0))) = bj
	goto d
aa:
	bk = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bk
	*(*int64)(unsafe.Add(a, uint32(l0))) = bk
	goto d
V:
	w = base.I32_trunc_sat_f64_u(f3)
	goto W
q:
	fz = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = fA
	Fn9162(m, b+1472, b+656, 443768, 3912576)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	goto Y
Z:
	bp = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bp
	*(*int64)(unsafe.Add(a, uint32(l0))) = bp
	goto d
}
func Fn2857(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var bF, b, bG, bH, bI, bJ, ab, f, h, bK, i, E, bL, ac, ad, ae int32
	var bM, bN, af, j, bO, k, F, bP, ag, ah, ai, bQ, bR, bS, bT, aj int32
	var g, l, bU, n, G, bV, ak, al, am, bW, bX, an, o, bY, p, H int32
	var bZ, ao, ap, aq, b0, b1, b2, b3, b4, b5, b6, ar, b7, e, as, q int32
	var b8, r, I, b9, at, au, av, ca, cb, cc, aw, s, cd, t, J, ce int32
	var ax, ay, az, cf, cg, c, aA, ch, ci, cj, ck, cl, cm, aB, u, cn int32
	var v, K, co, aC, aD, aE, cp, cq, cr, cs, ct, aF, w, cu, x, L int32
	var cv, aG, aH, aI, cw, cx, cy, cz, aJ, y, cA, z, N, cB, aK, aL int32
	var aM, cC, cD, aN, A, cE, B, O, cF, aO, aP, aQ, cG, cH, aR, C int32
	var cI, D, P, cJ, aS, aT, aU, cK, cL, cM, cN int32
	var d, cO, cP, aV, cQ, cR, cS, cT, cU, cV, cW, cX, Q, R, aW, aX int64
	var cY, cZ, c0, c1, c2, c3, aY, aZ, c4, c5, c6, c7, S, c8, c9, da int64
	var db, dc, dd, de, df, dg, T, U, a0, a1, dh, di, dj, dk, dl, dm int64
	var a2, a3, dn, do, dp, dq, a4, a5, dr, ds, dt, du, dv, dw, dx, dy int64
	var dz, dA, a6, a7, dB, dC, dD, dE, dF, dG, dH, dI, dJ, dK, dL, dM int64
	var a8, a9, dN, dO, ba, dP, dQ, bb, dR, dS, bc, bd, dT, dU, dV, dW int64
	var dX, dY, dZ, d0, d1, d2, d3, d4, d5, d6, d7, d8, d9, ea, be, bf int64
	var eb, ec, ed, ee, ef, eg, eh, ei, ej, ek, el, em, en, eo, bg, bh int64
	var ep, eq, bi, bj, er, es, et, eu, ev, ew, V, ex, ey, ez, eA, eB int64
	var eC, eD, eE, eF, W, X, bk, bl, eG, eH, eI, eJ, Y, eK, eL, eM int64
	var eN, eO, eP, eQ, eR, eS, Z, aa, bm, bn, eT, eU, eV, eW, eX, eY int64
	var bo, bp, eZ, e0, e1, e2, e3, e4, e5, e6, bq, br, e7, e8, bs, bt int64
	var e9, fa, fb, fc, fd, fe, bu int64
	var bv, bw, ff, fg, fh, fi, bx, by, fj, fk, fl, fm, fn, fo, fp, fq float64
	var fr, bz, bA, fs, ft, bB, bC, fu, fv, bD, bE, fw, fx, fy, fz, fA float64
	var fB float64
	bF = m.G0
	b = bF - 3376
	m.G0 = b
	if 33030144 <= uint32(b+1328) {
		goto f
	}
	bG = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(bG-(b+1328)) < 131073 {
		goto f
	}
	Fn8678(m, b+1328)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
f:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = d
	cO = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = cP
	Fn10157(m, b+1312, b+1104, 160680, 3945336)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	aV = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	if 1 < uint64(aV+-1) {
		goto x
	}
	bv = *(*float64)(unsafe.Add(a, uint32(b)+1312))
	bw = float64(0)
	if base.F64_gt(bv, bw)|base.F64_lt(bv, bw) == 1 {
		goto g
	}
b:
	c6 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = c7
	Fn10157(m, b+1200, b+960, 124360, 3945552)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = S
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = c8
	if 1 < uint64(S+-1) {
		goto y
	}
	bx = *(*float64)(unsafe.Add(a, uint32(b)+1312))
	by = float64(0)
	if base.F64_gt(bx, by)|base.F64_lt(bx, by) == 1 {
		goto h
	}
c:
	dp = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = dq
	Fn10157(m, b+1200, b+816, 139696, 3945768)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = a4
	b3 = Fn10129(m, b+800, 3120, 3)
	a = m.M
	if b3 == 0 {
		goto z
	}
	b4 = *(*int32)(unsafe.Add(a, _consts[0]))
	e = b4
A:
	dv = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = dw
	as = 0
	fn = *(*float64)(unsafe.Add(a, uint32(l3)))
	dx = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if dx == 7 {
		goto B
	}
	q = as
C:
	if q == 0 {
		r = as
		goto D
	}
	b8 = int32(*(*uint16)(unsafe.Add(a, uint32(e+q)+6)))
	r = b8
D:
	if r == 0 {
		goto i
	}
	I = *(*int32)(unsafe.Add(a, uint32(e+r<<2&28)+uint32(_consts[13])))
	if int32(uint32(I)>>16) != r {
		goto i
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(e+q)+12))
	at = e + b9
	au = I & 65535
	av = au << 3
	dy = int64(*(*uint8)(unsafe.Add(a, uint32(at+au+av&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = dy
	fo = *(*float64)(unsafe.Add(a, uint32(at+av+I&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1200)) = fo
E:
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = a6
	dB = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = dC
	Fn10157(m, b+1248, b+736, 139696, 3945984)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	dD = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	dG = *(*int64)(unsafe.Add(a, uint32(l3)))
	dH = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = dI
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = dG
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = dF
	Fn9870(m, b+1200, b+720, b+704, b+688)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	aw = 0
	fp = *(*float64)(unsafe.Add(a, uint32(l3)))
	dJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if dJ == 7 {
		goto F
	}
	s = aw
G:
	if s == 0 {
		t = aw
		goto H
	}
	cd = int32(*(*uint16)(unsafe.Add(a, uint32(e+s)+6)))
	t = cd
H:
	if t == 0 {
		goto j
	}
	J = *(*int32)(unsafe.Add(a, uint32(e+t<<2&28)+uint32(_consts[14])))
	if int32(uint32(J)>>16) != t {
		goto j
	}
	ce = *(*int32)(unsafe.Add(a, uint32(e+s)+12))
	ax = e + ce
	ay = J & 65535
	az = ay << 3
	dK = int64(*(*uint8)(unsafe.Add(a, uint32(ax+ay+az&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = dK
	fq = *(*float64)(unsafe.Add(a, uint32(ax+az+J&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1200)) = fq
I:
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = a8
	dN = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = dO
	Fn9881(m, b+1200, b+656, b+640)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	c = e
J:
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1312)) = base.F64_convert_i32_u(l1)
	aA = c + l1
	ba = int64(*(*uint8)(unsafe.Add(a, uint32(aA)+192)))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = ba
	fr = *(*float64)(unsafe.Add(a, uint32(aA)+184))
	*(*float64)(unsafe.Add(a, uint32(b)+1296)) = fr
	if ba != 6 {
		goto K
	}
	dP = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = dQ
	Fn8778(m, b+1152, b+544)
	a = m.M
	bb = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	if 1 < uint64(bb+-1) {
		goto L
	}
	bz = *(*float64)(unsafe.Add(a, uint32(b)+1152))
	bA = float64(0)
	if base.F64_gt(bz, bA)|base.F64_lt(bz, bA) == 1 {
		goto k
	}
l:
	be = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = be
	eb = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ee
	Fn9870(m, b+1200, b+432, b+416, b+400)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	ef = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = eg
M:
	eh = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = ei
N:
	ej = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = ek
	aB = 0
	fs = *(*float64)(unsafe.Add(a, uint32(l3)))
	el = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if el == 7 {
		goto O
	}
	u = aB
P:
	if u == 0 {
		v = aB
		goto Q
	}
	cn = int32(*(*uint16)(unsafe.Add(a, uint32(c+u)+6)))
	v = cn
Q:
	if v == 0 {
		goto m
	}
	K = *(*int32)(unsafe.Add(a, uint32(c+v<<2&28)+uint32(_consts[15])))
	if int32(uint32(K)>>16) != v {
		goto m
	}
	co = *(*int32)(unsafe.Add(a, uint32(c+u)+12))
	aC = c + co
	aD = K & 65535
	aE = aD << 3
	em = int64(*(*uint8)(unsafe.Add(a, uint32(aC+aD+aE&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = em
	ft = *(*float64)(unsafe.Add(a, uint32(aC+aE+K&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1200)) = ft
R:
	bg = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = bg
	ep = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = eq
	Fn10157(m, b+1200, b+368, 130592, 3946272)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	bi = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = bj
	er = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = er
	es = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = es
	et = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	eu = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = eu
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = et
	Fn9870(m, b+1200, b+352, b+336, b+320)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	ev = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ew
	Fn10157(m, b+1200, b+304, 128088, 3946344)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = V
	ex = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = ex
	if 1 < uint64(V+-1) {
		goto S
	}
	bB = *(*float64)(unsafe.Add(a, uint32(b)+1312))
	bC = float64(0)
	if base.F64_gt(bB, bC)|base.F64_lt(bB, bC) == 1 {
		goto n
	}
d:
	eI = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = eJ
	Fn10157(m, b+1200, b+208, 139872, 3946488)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	Y = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = Y
	eK = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = eK
	if 1 < uint64(Y+-1) {
		goto T
	}
	bD = *(*float64)(unsafe.Add(a, uint32(b)+1312))
	bE = float64(0)
	if base.F64_gt(bD, bE)|base.F64_lt(bD, bE) != 1 {
		goto e
	}
o:
	e1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = e2
	aR = 0
	fA = *(*float64)(unsafe.Add(a, uint32(l3)))
	e3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if e3 == 7 {
		goto U
	}
	C = aR
V:
	if C == 0 {
		D = aR
		goto W
	}
	cI = int32(*(*uint16)(unsafe.Add(a, uint32(c+C)+6)))
	D = cI
W:
	if D == 0 {
		goto p
	}
	P = *(*int32)(unsafe.Add(a, uint32(c+D<<2&28)+uint32(_consts[16])))
	if int32(uint32(P)>>16) != D {
		goto p
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(c+C)+12))
	aS = c + cJ
	aT = P & 65535
	aU = aT << 3
	e4 = int64(*(*uint8)(unsafe.Add(a, uint32(aS+aT+aU&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = e4
	fB = *(*float64)(unsafe.Add(a, uint32(aS+aU+P&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1200)) = fB
X:
	bq = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = bq
	e7 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = e8
	Fn10157(m, b+1200, b+48, 3152, 3946776)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	bs = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = bt
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	fc = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = fc
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = fb
	Fn9870(m, b+1200, b+32, b+16, b)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	cN = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if cN == 0 {
		goto Y
	}
	fd = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = fe
Z:
	m.G0 = b + 3376
	return
a:
	return
g:
	cS = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = cT
	ab = 0
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	ff = *(*float64)(unsafe.Add(a, uint32(l3)))
	cU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if cU == 7 {
		goto aa
	}
	h = ab
ab:
	if h == 0 {
		i = ab
		goto ac
	}
	bK = int32(*(*uint16)(unsafe.Add(a, uint32(f+h)+6)))
	i = bK
ac:
	if i == 0 {
		goto q
	}
	E = *(*int32)(unsafe.Add(a, uint32(f+i<<2&28)+uint32(_consts[17])))
	if int32(uint32(E)>>16) != i {
		goto q
	}
	bL = *(*int32)(unsafe.Add(a, uint32(f+h)+12))
	ac = f + bL
	ad = E & 65535
	ae = ad << 3
	cV = int64(*(*uint8)(unsafe.Add(a, uint32(ac+ad+ae&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = cV
	fg = *(*float64)(unsafe.Add(a, uint32(ac+ae+E&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1200)) = fg
ad:
	Q = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = Q
	aW = 4684760935598915584
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = aW
	aX = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = R
	cY = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = cZ
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = aW
	Fn9870(m, b+1200, b+1056, b+1040, b+1024)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	af = 0
	fh = *(*float64)(unsafe.Add(a, uint32(l3)))
	c0 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if c0 == 7 {
		goto ae
	}
	j = af
af:
	if j == 0 {
		k = af
		goto ag
	}
	bO = int32(*(*uint16)(unsafe.Add(a, uint32(f+j)+6)))
	k = bO
ag:
	if k == 0 {
		goto r
	}
	F = *(*int32)(unsafe.Add(a, uint32(f+k<<2&28)+uint32(_consts[18])))
	if int32(uint32(F)>>16) != k {
		goto r
	}
	bP = *(*int32)(unsafe.Add(a, uint32(f+j)+12))
	ag = f + bP
	ah = F & 65535
	ai = ah << 3
	c1 = int64(*(*uint8)(unsafe.Add(a, uint32(ag+ah+ai&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = c1
	fi = *(*float64)(unsafe.Add(a, uint32(ag+ai+F&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1200)) = fi
ah:
	aY = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = aY
	c4 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = c5
	Fn9881(m, b+1200, b+992, b+976)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	goto b
x:
	if aV == 0 {
		goto b
	}
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = cR
	bJ = Fn10003(m, b+1088)
	a = m.M
	if bJ == 0 {
		goto b
	}
	goto g
aa:
	h = base.I32_trunc_sat_f64_u(ff)
	goto ab
q:
	cW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = cX
	Fn9162(m, b+1200, b+1072, 444072, 3945408)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	goto ad
ae:
	j = base.I32_trunc_sat_f64_u(fh)
	goto af
r:
	c2 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = c3
	Fn9162(m, b+1200, b+1008, 444040, 3945480)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	goto ah
h:
	db = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = dc
	aj = 0
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	fj = *(*float64)(unsafe.Add(a, uint32(l3)))
	dd = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if dd == 7 {
		goto ai
	}
	l = aj
aj:
	if l == 0 {
		n = aj
		goto ak
	}
	bU = int32(*(*uint16)(unsafe.Add(a, uint32(g+l)+6)))
	n = bU
ak:
	if n == 0 {
		goto s
	}
	G = *(*int32)(unsafe.Add(a, uint32(g+n<<2&28)+uint32(_consts[19])))
	if int32(uint32(G)>>16) != n {
		goto s
	}
	bV = *(*int32)(unsafe.Add(a, uint32(g+l)+12))
	ak = g + bV
	al = G & 65535
	am = al << 3
	de = int64(*(*uint8)(unsafe.Add(a, uint32(ak+al+am&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = de
	fk = *(*float64)(unsafe.Add(a, uint32(ak+am+G&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1200)) = fk
al:
	T = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = T
	a0 = 4683282367337463808
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = a0
	a1 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = U
	dh = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = di
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = a0
	Fn9870(m, b+1200, b+912, b+896, b+880)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	an = 0
	fl = *(*float64)(unsafe.Add(a, uint32(l3)))
	dj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if dj == 7 {
		goto am
	}
	o = an
an:
	if o == 0 {
		p = an
		goto ao
	}
	bY = int32(*(*uint16)(unsafe.Add(a, uint32(g+o)+6)))
	p = bY
ao:
	if p == 0 {
		goto t
	}
	H = *(*int32)(unsafe.Add(a, uint32(g+p<<2&28)+uint32(_consts[20])))
	if int32(uint32(H)>>16) != p {
		goto t
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(g+o)+12))
	ao = g + bZ
	ap = H & 65535
	aq = ap << 3
	dk = int64(*(*uint8)(unsafe.Add(a, uint32(ao+ap+aq&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = dk
	fm = *(*float64)(unsafe.Add(a, uint32(ao+aq+H&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1200)) = fm
ap:
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = a2
	dn = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = do
	Fn9881(m, b+1200, b+848, b+832)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	goto c
y:
	if S == 0 {
		goto c
	}
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = da
	bT = Fn10003(m, b+944)
	a = m.M
	if bT == 0 {
		goto c
	}
	goto h
ai:
	l = base.I32_trunc_sat_f64_u(fj)
	goto aj
s:
	df = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = dg
	Fn9162(m, b+1200, b+928, 444072, 3945624)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	goto al
am:
	o = base.I32_trunc_sat_f64_u(fl)
	goto an
t:
	dl = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = dm
	Fn9162(m, b+1200, b+864, 444040, 3945696)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	goto ap
z:
	dr = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = ds
	Fn10157(m, b+1296, b+784, 139696, 3945840)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	dt = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = du
	b6 = 0
	ar = *(*int32)(unsafe.Add(a, _consts[0]))
	b7 = Fn10129(m, b+768, 3128, 3)
	a = m.M
	if b7 == b6 {
		c = ar
		goto J
	}
	e = ar
	goto A
B:
	q = base.I32_trunc_sat_f64_u(fn)
	goto C
i:
	dz = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = dA
	Fn9162(m, b+1200, b+752, 444072, 3945912)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	goto E
F:
	s = base.I32_trunc_sat_f64_u(fp)
	goto G
j:
	dL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = dM
	Fn9162(m, b+1200, b+672, 444040, 3946056)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	goto I
K:
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = d2
	Fn10157(m, b+1216, b+624, 96720, 6224352)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ea
	Fn9876(m, b+1280, b+608, b+592, b+576, b+560)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	goto N
k:
	bc = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bc
	Fn10157(m, b+1232, b+512, 96720, 3946128)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	dT = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = d0
	Fn9876(m, b+1264, b+496, b+480, b+464, b+448)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	goto M
L:
	if bb == 0 {
		goto l
	}
	dR = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = dS
	ch = Fn10003(m, b+528)
	a = m.M
	if ch == 0 {
		goto l
	}
	goto k
O:
	u = base.I32_trunc_sat_f64_u(fs)
	goto P
m:
	en = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = eo
	Fn9162(m, b+1200, b+384, 443768, 3946200)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	goto R
n:
	eA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = eB
	aF = 0
	fu = *(*float64)(unsafe.Add(a, uint32(l3)))
	eC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if eC == 7 {
		goto aq
	}
	w = aF
ar:
	if w == 0 {
		x = aF
		goto as
	}
	cu = int32(*(*uint16)(unsafe.Add(a, uint32(c+w)+6)))
	x = cu
as:
	if x == 0 {
		goto u
	}
	L = *(*int32)(unsafe.Add(a, uint32(c+x<<2&28)+uint32(_consts[21])))
	if int32(uint32(L)>>16) != x {
		goto u
	}
	cv = *(*int32)(unsafe.Add(a, uint32(c+w)+12))
	aG = c + cv
	aH = L & 65535
	aI = aH << 3
	eD = int64(*(*uint8)(unsafe.Add(a, uint32(aG+aH+aI&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = eD
	fv = *(*float64)(unsafe.Add(a, uint32(aG+aI+L&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1200)) = fv
at:
	W = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = W
	bk = 4634063279075885056
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = bk
	bl = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = X
	eG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = eH
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bk
	Fn9870(m, b+1200, b+256, b+240, b+224)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	goto d
S:
	if V == 0 {
		goto d
	}
	ey = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ez
	ct = Fn10003(m, b+288)
	a = m.M
	if ct == 0 {
		goto d
	}
	goto n
aq:
	w = base.I32_trunc_sat_f64_u(fu)
	goto ar
u:
	eE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = eF
	Fn9162(m, b+1200, b+272, 444056, 3946416)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	goto at
e:
	eN = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = eO
	aJ = 0
	fw = *(*float64)(unsafe.Add(a, uint32(l3)))
	eP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if eP == 7 {
		goto au
	}
	y = aJ
av:
	if y == 0 {
		z = aJ
		goto aw
	}
	cA = int32(*(*uint16)(unsafe.Add(a, uint32(c+y)+6)))
	z = cA
aw:
	if z == 0 {
		goto v
	}
	N = *(*int32)(unsafe.Add(a, uint32(c+z<<2&28)+uint32(_consts[22])))
	if int32(uint32(N)>>16) != z {
		goto v
	}
	cB = *(*int32)(unsafe.Add(a, uint32(c+y)+12))
	aK = c + cB
	aL = N & 65535
	aM = aL << 3
	eQ = int64(*(*uint8)(unsafe.Add(a, uint32(aK+aL+aM&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = eQ
	fx = *(*float64)(unsafe.Add(a, uint32(aK+aM+N&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1200)) = fx
ax:
	Z = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = Z
	bm = 4633359591634108416
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = bm
	bn = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aa
	eT = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = eU
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bm
	Fn9870(m, b+1200, b+160, b+144, b+128)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	aN = 0
	fy = *(*float64)(unsafe.Add(a, uint32(l3)))
	eV = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if eV == 7 {
		goto ay
	}
	A = aN
az:
	if A == 0 {
		B = aN
		goto aA
	}
	cE = int32(*(*uint16)(unsafe.Add(a, uint32(c+A)+6)))
	B = cE
aA:
	if B == 0 {
		goto w
	}
	O = *(*int32)(unsafe.Add(a, uint32(c+B<<2&28)+uint32(_consts[23])))
	if int32(uint32(O)>>16) != B {
		goto w
	}
	cF = *(*int32)(unsafe.Add(a, uint32(c+A)+12))
	aO = c + cF
	aP = O & 65535
	aQ = aP << 3
	eW = int64(*(*uint8)(unsafe.Add(a, uint32(aO+aP+aQ&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = eW
	fz = *(*float64)(unsafe.Add(a, uint32(aO+aQ+O&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1200)) = fz
aB:
	bo = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bo
	eZ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = e0
	Fn9881(m, b+1200, b+96, b+80)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	goto o
T:
	if Y == 0 {
		goto e
	}
	eL = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = eM
	cz = Fn10003(m, b+192)
	a = m.M
	if cz != 0 {
		goto o
	}
	goto e
au:
	y = base.I32_trunc_sat_f64_u(fw)
	goto av
v:
	eR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = eS
	Fn9162(m, b+1200, b+176, 444056, 3946560)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	goto ax
ay:
	A = base.I32_trunc_sat_f64_u(fy)
	goto az
w:
	eX = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = eY
	Fn9162(m, b+1200, b+112, 444040, 3946632)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	goto aB
U:
	C = base.I32_trunc_sat_f64_u(fA)
	goto V
p:
	e5 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = e6
	Fn9162(m, b+1200, b+64, 443768, 3946704)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	goto X
Y:
	bu = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bu
	*(*int64)(unsafe.Add(a, uint32(l0))) = bu
	goto Z
}
func Fn3635(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var a6, b, a7, a8, a9, ba, G, H, bb, I, d, g, bc, h, u, bd int32
	var J, K, L, be, N, i, bf, j, v, bg, O, P, Q, bh, bi, bj int32
	var bk, bl, w, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw, bx, by int32
	var bz, bA, bB, bC, R, S, x, bD, bE, bF, bG, bH, bI, bJ, bK, bL int32
	var bM, T, k, bN, l, y, bO, U, V, W, bP, bQ, bR, bS, bT, bU int32
	var bV, bW, n, o, X, bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7 int32
	var b8, b9, ca, cb, Y, p, q, Z, cc, cd, ce, cf int32
	var c, cg, ch, aa, ci, cj, ab, ck, cl, cm, cn, co, cp, ac, ad, cq int64
	var cr, cs, ct, cu, cv, ae, cw, cx, cy, af, ag, cz, cA, ah, cB, cC int64
	var ai, aj, cD, cE, cF, cG, cH, cI, cJ, cK, ak, cL, cM, cN, cO, e int64
	var cP, cQ, cR, cS, al, am, an, ao, cT, z, cU, cV, cW, cX, cY, cZ int64
	var c0, c1, ap, aq, c2, c3, ar, as, c4, c5, A, c6, at, c7, c8, c9 int64
	var da, db, dc, dd, de, au, df, dg, av, dh, di, aw, dj, dk, dl, dm int64
	var dn, do, r, dp, dq, dr, ds, ax, ay, az, aA, s, dt, du, dv, dw int64
	var dx, dy, dz, dA, dB, dC, dD, dE, B, dF, dG, dH, aB, dI, dJ, C int64
	var dK, dL, dM, dN, dO, dP, dQ, D, E, dR, dS, dT, dU, dV, dW, dX int64
	var dY, dZ, d0, F, aC, d1, d2, d3, d4, d5, d6, d7, aD, aE, aF, aG int64
	var aH, aI, d8, d9, ea, eb, ec, ed, ee, ef, aJ, eg, eh, ei, ej, ek int64
	var aK, el, em, aL, en, aM, eo, ep, aN, aO, eq, er, es, et, eu, ev int64
	var ew, ex, ey, ez, aP, eA, aQ, eB, eC, aR, t, eD, eE, eF, eG, eH int64
	var eI, eJ, eK, eL, eM, eN, eO, eP, aS, aT, aU, aV, aW, aX, eQ, eR int64
	var eS, eT, eU, eV, eW, eX, aY, eY, eZ, e0, e1, e2, aZ, e3, e4, a0 int64
	var e5, a1, e6, e7, a2, a3, e8, e9, fa, fb, fc, fd, fe, ff, fg, fh int64
	var fi, fj, fk, fl, fm, fn, fo, fp, fq, f, fr, a4, a5, fs, ft, fu float64
	var fv, fw, fx, fy, fz, fA, fB, fC, fD, fE float64
	a6 = m.G0
	b = a6 - 3984
	m.G0 = b
	if 33030144 <= uint32(b+1936) {
		goto f
	}
	a7 = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(a7-(b+1936)) < 131073 {
		goto f
	}
	Fn8678(m, b+1936)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
f:
	c = 0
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
	cg = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = ch
	Fn10157(m, b+1920, b+1320, 128016, 3989400)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	if aa == 0 {
		goto c
	}
	if aa != 7 {
		goto u
	}
	fi = *(*float64)(unsafe.Add(a, uint32(b)+1920))
	if base.I32_trunc_sat_f64_u(fi) == 0 {
		goto c
	}
u:
	ci = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = cj
	Fn10157(m, b+1904, b+1304, 128040, 3989472)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	if ab == 0 {
		goto c
	}
	if ab != 7 {
		goto g
	}
	fj = *(*float64)(unsafe.Add(a, uint32(b)+1904))
	if base.I32_trunc_sat_f64_u(fj) != 0 {
		goto g
	}
c:
	G = 0
	H = Fn10106(m, G, 2)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(H)
	bb = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(H+bb))) = G
v:
	m.G0 = b + 3984
	return
a:
	return
g:
	ck = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = cl
	I = 0
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	fk = *(*float64)(unsafe.Add(a, uint32(l2)))
	cm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cm == 7 {
		goto w
	}
	g = I
x:
	if g == 0 {
		h = I
		goto y
	}
	bc = int32(*(*uint16)(unsafe.Add(a, uint32(d+g)+6)))
	h = bc
y:
	if h == 0 {
		goto h
	}
	u = *(*int32)(unsafe.Add(a, uint32(d+h<<2&28)+uint32(_consts[24])))
	if int32(uint32(u)>>16) != h {
		goto h
	}
	bd = *(*int32)(unsafe.Add(a, uint32(d+g)+12))
	J = d + bd
	K = u & 65535
	L = K << 3
	cn = int64(*(*uint8)(unsafe.Add(a, uint32(J+K+L&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = cn
	fl = *(*float64)(unsafe.Add(a, uint32(J+L+u&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1632)) = fl
z:
	ac = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = ac
	cq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = cr
	N = 0
	fm = *(*float64)(unsafe.Add(a, uint32(l2)))
	cs = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if cs == 7 {
		goto A
	}
	i = N
B:
	if i == 0 {
		j = N
		goto C
	}
	bf = int32(*(*uint16)(unsafe.Add(a, uint32(d+i)+6)))
	j = bf
C:
	if j == 0 {
		goto i
	}
	v = *(*int32)(unsafe.Add(a, uint32(d+j<<2&28)+uint32(_consts[25])))
	if int32(uint32(v)>>16) != j {
		goto i
	}
	bg = *(*int32)(unsafe.Add(a, uint32(d+i)+12))
	O = d + bg
	P = v & 65535
	Q = P << 3
	ct = int64(*(*uint8)(unsafe.Add(a, uint32(O+P+Q&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = ct
	fn = *(*float64)(unsafe.Add(a, uint32(O+Q+v&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1632)) = fn
D:
	ae = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = ae
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = cw
	if base.I32_wrap_i64(ae) != 72 {
		goto E
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = 1
	fo = *(*float64)(unsafe.Add(a, uint32(b)+1840))
	bi = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(fo))))
	*(*float64)(unsafe.Add(a, uint32(b)+1824)) = base.F64_convert_i32_u(bi)
	w = b + 1824
j:
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = 1
	fp = *(*float64)(unsafe.Add(a, uint32(w)))
	*(*float64)(unsafe.Add(a, uint32(b)+1808)) = base.F64_add(fp, float64(-1))
F:
	ai = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = ai
	aj = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = aj
	cD = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	cI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = cI
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = cH
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = cK
	Fn9933(m, b+1888, b+1192, b+1176, b+1160, b+1144, b+1128)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	if ak == 0 {
		goto k
	}
	if ak != 7 {
		goto G
	}
	fq = *(*float64)(unsafe.Add(a, uint32(b)+1888))
	if base.I32_trunc_sat_f64_u(fq) == 0 {
		goto k
	}
G:
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = cM
	Fn10157(m, b+1792, b+1112, 450272, 3989688)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	cN = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = cO
	Fn10157(m, b+1760, b+1096, 450288, 3989760)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = e
	cP = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = cS
	bp = *(*int32)(unsafe.Add(a, _consts[26]))
	f = *(*float64)(unsafe.Add(a, uint32(l3)))
	al = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	am = al + -1
	if 3 < uint64(am) {
		goto d
	}
	switch base.I32_wrap_i64(am) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto H
	}
	an = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(an) {
		goto I
	}
	ao = an
J:
	z = ao
l:
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = z
	cU = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = cZ
	Fn9927(m, b+1728, 2, bp+3363, b+1080, l1, b+1064, b+1048, 1, b+1544)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	c0 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = c1
	Fn10157(m, b+1632, b+1032, 97528, 3990264)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = ap
	bs = Fn10129(m, b+1016, 99912, 22)
	a = m.M
	if bs != 0 {
		goto K
	}
	c2 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = c3
	Fn10157(m, b+1632, b+1000, 97528, 3990336)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	ar = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = ar
	bu = Fn10129(m, b+984, 99848, 24)
	a = m.M
	if bu == 0 {
		goto e
	}
K:
	c4 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = c5
	Fn10157(m, b+1632, b+968, 146776, 3990408)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = A
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = c6
	if A == 0 {
		goto L
	}
	if A != 7 {
		goto m
	}
	fr = *(*float64)(unsafe.Add(a, uint32(b)+1904))
	if base.I32_trunc_sat_f64_u(fr) != 0 {
		goto m
	}
L:
	at = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = at
M:
	db = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = dc
	bx = Fn10129(m, b+936, 98992, 16)
	a = m.M
	if bx == 0 {
		goto e
	}
	dd = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = de
	Fn8778(m, b+1528, b+920)
	a = m.M
	au = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	if 1 < uint64(au+-1) {
		goto N
	}
	a4 = *(*float64)(unsafe.Add(a, uint32(b)+1528))
	a5 = float64(0)
	if base.F64_gt(a4, a5)|base.F64_lt(a4, a5) == 1 {
		goto n
	}
o:
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = r
	dp = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = dq
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = r
	Fn8905(m, b+1632, b+824, b+808)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	dr = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = ds
e:
	R = 0
	S = Fn10106(m, R, 2)
	a = m.M
	x = d + S
	*(*int32)(unsafe.Add(a, uint32(x))) = R
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+1712)) = base.F64_convert_i32_u(S)
	ax = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = ay
	Fn9115(m, b+1632, b+792)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	az = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = az
	Fn10116(m, b+776)
	a = m.M
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = s
	dt = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = du
	bE = Fn9956(m, b+760, b+744, 0)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	if bE != 0 {
		goto O
	}
	bG = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
P:
	dv = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = dw
	Fn9957(m, b+1632, b+728)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	dx = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = dA
	bI = Fn9958(m, b+712)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	if bI == 0 {
		goto Q
	}
	dB = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = dC
	Fn9477(m, b+1632, b+696)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	dD = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = dE
Q:
	B = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = B
	dF = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = dF
	if B == 0 {
		goto b
	}
	if B != 7 {
		goto R
	}
	fs = *(*float64)(unsafe.Add(a, uint32(b)+1856))
	if base.I32_trunc_sat_f64_u(fs) == 0 {
		goto b
	}
R:
	dG = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = dH
	Fn10157(m, b+1840, b+680, 128016, 3990552)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	aB = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	if aB == 0 {
		goto b
	}
	if aB != 7 {
		goto S
	}
	ft = *(*float64)(unsafe.Add(a, uint32(b)+1840))
	if base.I32_trunc_sat_f64_u(ft) == 0 {
		goto b
	}
S:
	dI = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = dJ
	Fn10157(m, b+1632, b+664, 128040, 3990624)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = C
	dK = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = dK
	if C == 0 {
		goto b
	}
	if C != 7 {
		goto T
	}
	fu = *(*float64)(unsafe.Add(a, uint32(b)+1824))
	if base.I32_trunc_sat_f64_u(fu) == 0 {
		goto b
	}
T:
	dL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = dM
	T = 0
	fv = *(*float64)(unsafe.Add(a, uint32(l2)))
	dN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dN == 7 {
		goto U
	}
	k = T
V:
	if k == 0 {
		l = T
		goto W
	}
	bN = int32(*(*uint16)(unsafe.Add(a, uint32(d+k)+6)))
	l = bN
W:
	if l == 0 {
		goto p
	}
	y = *(*int32)(unsafe.Add(a, uint32(d+3990696+l<<2&28)))
	if int32(uint32(y)>>16) != l {
		goto p
	}
	bO = *(*int32)(unsafe.Add(a, uint32(d+k)+12))
	U = d + bO
	V = y & 65535
	W = V << 3
	dO = int64(*(*uint8)(unsafe.Add(a, uint32(U+V+W&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = dO
	fw = *(*float64)(unsafe.Add(a, uint32(U+W+y&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1632)) = fw
X:
	D = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = D
	dR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = dY
	Fn9933(m, b+1696, b+632, b+616, b+600, b+584, b+568)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = d0
	Fn10157(m, b+1632, b+552, 450272, 3990768)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = F
	aC = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = F
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = d2
	fx = *(*float64)(unsafe.Add(a, uint32(b)+1680))
Y:
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	if d3 != 1 {
		goto q
	}
	if F != 1 {
		goto q
	}
	fy = *(*float64)(unsafe.Add(a, uint32(b)+1664))
	if base.F64_lt(fy, fx) != 0 {
		goto r
	}
Z:
	ey = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = ez
	Fn10157(m, b+1632, b+504, 450288, 3990840)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	aP = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = aP
	eA = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = eA
	if aP != 1 {
		goto aa
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = 1
	fA = *(*float64)(unsafe.Add(a, uint32(b)+1840))
	*(*float64)(unsafe.Add(a, uint32(b)+1744)) = base.F64_add(fA, float64(1))
b:
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = t
	eD = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = eE
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = t
	b3 = Fn9956(m, b+264, b+248, 0)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	if b3 == 0 {
		goto P
	}
O:
	eF = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	if eF != 0 {
		goto ab
	}
	fB = *(*float64)(unsafe.Add(a, uint32(b)+1904))
	if base.I32_trunc_sat_f64_u(fB) == 0 {
		goto ac
	}
ab:
	Fn10117(m)
	a = m.M
	eG = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = eH
	Fn9116(m, b+1632, b+232)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
ac:
	eI = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = eJ
	b6 = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
	fC = *(*float64)(unsafe.Add(a, uint32(b)+1776))
	eK = *(*int64)(unsafe.Add(a, uint32(b)+1784))
ad:
	eL = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	if eL != 1 {
		goto s
	}
	if eK != 1 {
		goto s
	}
	fD = *(*float64)(unsafe.Add(a, uint32(b)+1648))
	if base.F64_le(fD, fC) != 0 {
		goto t
	}
ae:
	fg = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(l0))) = fh
	goto v
w:
	g = base.I32_trunc_sat_f64_u(fk)
	goto x
h:
	co = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = cp
	Fn9162(m, b+1632, b+1288, 450248, 3989544)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	goto z
A:
	i = base.I32_trunc_sat_f64_u(fm)
	goto B
i:
	cu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = cv
	Fn9162(m, b+1632, b+1272, 448304, 3989616)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	goto D
E:
	cx = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = cy
	Fn9872(m, b+1824, b+1256)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	if base.I32_wrap_i64(af) != 4 {
		goto af
	}
	ag = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = ag
	cz = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = cA
	ah = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = ag
	Fn9070(m, b+1808, 1, b+1224, b+1208)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	goto F
af:
	if af == 1 {
		w = b + 1824
		goto j
	}
	cB = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = cC
	Fn9067(m, b+1632, b+1240)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	w = b + 1632
	goto j
k:
	Fn10017(m, 42, 96968)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	z = al<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto l
H:
	if base.F64_ge(f, float64(0)) == 0 {
		goto ag
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto d
	}
ag:
	cT = Fn9997(m, f)
	a = m.M
	z = cT
	goto l
I:
	ao = 9221120237041090560
	goto J
m:
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = c8
	Fn10157(m, b+1856, b+952, 97528, 3990480)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = da
	goto M
n:
	av = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = av
	dh = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = di
	aw = 4662589008746905600
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = av
	Fn9303(m, b+1872, b+888, b+872, 1083501751)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	dj = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = dm
	Fn9881(m, b+1632, b+856, b+840)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	dn = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = do
	goto e
N:
	if au == 0 {
		goto o
	}
	df = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = dg
	by = Fn10003(m, b+904)
	a = m.M
	if by == 0 {
		goto o
	}
	goto n
U:
	k = base.I32_trunc_sat_f64_u(fv)
	goto V
p:
	dP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = dQ
	Fn9162(m, b+1632, b+648, 450248, 3990696)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	goto X
r:
	bU = *(*int32)(unsafe.Add(a, uint32(x)+12))
	if bU == 0 {
		goto ah
	}
	aD = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = aE
	aF = 4682411004372451328
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = aF
	aG = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aG
	Fn9303(m, b+1632, b+456, b+440, -378767545)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	aH = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aH
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = eb
	Fn9870(m, b+1632, b+424, b+408, b+392)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	ec = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = ed
ai:
	aK = int64(*(*uint32)(unsafe.Add(a, uint32(b)+1672)))
	if aK == 1 {
		aM = aK
		goto aj
	}
	el = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = el
	em = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = em
	Fn9067(m, b+1632, b+328)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	aL = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = aL
	en = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = en
	aM = aL & 4294967295
aj:
	eo = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = ep
	if base.I32_wrap_i64(aM) != 4 {
		goto ak
	}
	aN = 4683343939988619264
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = aN
	aO = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aO
	Fn9085(m, b+1432, b+312)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	eq = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = er
	es = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = es
	et = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = et
	Fn9070(m, b+1632, 0, b+296, b+280)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	eu = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = ev
al:
	ew = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = ex
	goto Y
q:
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = d7
	bS = Fn10149(m, b+536, b+520)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	if bS != -1 {
		goto Z
	}
	goto r
ah:
	n = Fn10049(m, bG, 72)
	a = m.M
	o = d + n
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = n + 16
	X = 0
	*(*int32)(unsafe.Add(a, uint32(o))) = X
	ee = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ef
	Fn10109(m, n, X, b+376)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1448)) = base.F64_convert_i32_u(n)
	aJ = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aJ
	eg = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ei
	Fn9301(m, b+1632, b+360, b+344)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	ej = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = ek
	goto ai
ak:
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = 1
	fz = *(*float64)(unsafe.Add(a, uint32(b)+1824))
	*(*float64)(unsafe.Add(a, uint32(b)+1664)) = base.F64_add(fz, float64(1))
	goto al
aa:
	aQ = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = aQ
	eB = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = eC
	aR = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aQ
	Fn9558(m, b+1744, b+488, b+472)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	goto b
t:
	b9 = *(*int32)(unsafe.Add(a, uint32(x)+12))
	if b9 == 0 {
		goto am
	}
	aS = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = aT
	aU = 4682411004372451328
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = aU
	aV = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aV
	Fn9303(m, b+1632, b+184, b+168, -378767545)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	aW = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aW
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = eT
	Fn9870(m, b+1632, b+152, b+136, b+120)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	eU = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = eV
an:
	aZ = int64(*(*uint32)(unsafe.Add(a, uint32(b)+1656)))
	if aZ == 1 {
		a1 = aZ
		goto ao
	}
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = e4
	Fn9067(m, b+1632, b+56)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = a0
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = e5
	a1 = a0 & 4294967295
ao:
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = e7
	if base.I32_wrap_i64(a1) != 4 {
		goto ap
	}
	a2 = 4683343939988619264
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = a2
	a3 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a3
	Fn9085(m, b+1352, b+40)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = fb
	Fn9070(m, b+1632, 0, b+24, b+8)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	fc = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = fd
aq:
	fe = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = ff
	goto ad
s:
	eM = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = eP
	b7 = Fn10149(m, b+216, b+200)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	if 0 < b7 {
		goto ae
	}
	goto t
am:
	Y = 72
	p = Fn10049(m, b6, Y)
	a = m.M
	q = d + p
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = p + 16
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(q))) = Z
	eW = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = eX
	Fn10109(m, p, Z, b+104)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1368)) = base.F64_convert_i32_u(p)
	aY = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aY
	eY = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = e0
	Fn9301(m, b+1632, b+88, b+Y)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = e2
	goto an
ap:
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = 1
	fE = *(*float64)(unsafe.Add(a, uint32(b)+1904))
	*(*float64)(unsafe.Add(a, uint32(b)+1648)) = base.F64_add(fE, float64(1))
	goto aq
}
func Fn5607(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var aM, b, aN, aO, aP, aQ, aR, aS, aT, aU, v, q, aV, aW, w, k int32
	var aX, aY, x, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb int32
	var bc, bd, be, y, r, bf, bg, s, bh, bi, z, i, bj, A, bk, bl int32
	var bm, d, B, C, D, bn, bo, E, bp, bq, t, F, g, br, bs, G int32
	var bt, bu, H, h, bv, bw, I, bx, by, bz, bA, bB, bC, bD, bE, bF int32
	var bG, bH, bI, bJ, bK, bL, J, bM, bN, bO, bP, bQ, K, j, L, bR int32
	var bS, l, u, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3, n, N int32
	var e, b4, O, b5, b6, b7, b8, b9 int32
	var c, ca, cb, cc, cd, ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, P int64
	var Q, co, cp, cq, cr, cs, ct, cu, cv, cw, cx, R, cy, cz, cA, cB int64
	var cC, cD, cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR int64
	var cS, cT, cU, cV, cW, cX, cY, cZ, c0, S, T, c1, c2, c3, c4, c5 int64
	var c6, U, V, c7, c8, W, X, c9, da, db, dc, dd, de, df, dg, dh int64
	var Y, di, dj, dk, dl, dm, dn, do, dp, dq, Z, aa, dr, ds, dt, du int64
	var dv, dw, dx, dy, dz, dA, dB, dC, dD, ab, ac, dE, dF, dG, dH, dI int64
	var ad, dJ, dK, dL, dM, dN, dO, dP, dQ, dR, dS, dT, dU, dV, ae, af int64
	var ag, ah, dW, dX, dY, dZ, ai, aj, d0, d1, d2, d3, d4, d5, d6, d7 int64
	var o, ak, d8, d9, ea, eb, al, am, an, ao, ec, ed, ee, ef, eg, eh int64
	var ei, ej, ek, el, em, p, en, eo, ep, eq, er, es, et, eu, ap, ev int64
	var ew, ex, ey, ez, aq, ar, eA, eB, as, at, au, av, eC, eD, eE, eF int64
	var eG, eH, aw, ax, ay, az, eI, eJ, aA, aB, eK, eL, aC, aD, eM, eN int64
	var f, eO, eP, eQ, eR, eS, eT, eU, eV, eW, eX, eY, eZ, e0, e1, e2 int64
	var e3, aE, e4, e5, e6, e7, e8, e9, fa, fb, fc, fd, fe, ff, fg, fh int64
	var fi, fj, fk, fl, fm, fn, fo int64
	var aF, aG, fp, aH, aI, fq, fr, aJ, fs, ft, fu, aK, aL, fv, fw, fx float64
	var fy, fz, fA, fB float64
	_ = b2
	aM = m.G0
	b = aM - 4128
	m.G0 = b
	if 33030144 <= uint32(b+2080) {
		goto h
	}
	aN = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(aN-(b+2080)) < 131073 {
		goto h
	}
	Fn8678(m, b+2080)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
h:
	c = 0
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
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = c
	ca = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = cb
	Fn10157(m, b+2064, b+1520, 139696, 5016336)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	cc = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = cd
	aQ = Fn10129(m, b+1504, 666728, 8)
	a = m.M
	if aQ == 0 {
		goto l
	}
	ce = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = cf
	Fn10157(m, b+2048, b+1488, 139696, 5016408)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	cg = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = ch
	aS = Fn10129(m, b+1472, 666728, 8)
	a = m.M
	if aS == 0 {
		goto d
	}
	ci = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = cj
	Fn10157(m, b+2032, b+1456, 666864, 5016480)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	ck = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = cn
	Fn10157(m, b+2000, b+1440, 666864, 5016552)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	aF = *(*float64)(unsafe.Add(a, uint32(b)+2032))
	P = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	aG = *(*float64)(unsafe.Add(a, uint32(b)+2000))
	Q = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	if Q != 1 {
		goto m
	}
	if P != 1 {
		goto d
	}
	if base.F64_eq(aF, aG) != 0 {
		goto e
	}
d:
	Fn9120(m, b+1744, 2)
	a = m.M
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = cx
	w = *(*int32)(unsafe.Add(a, _consts[0]))
	fp = *(*float64)(unsafe.Add(a, uint32(b)+2048))
	k = w + base.I32_trunc_sat_f64_u(fp)
	aX = 195
	*(*uint8)(unsafe.Add(a, uint32(k)+16)) = uint8(aX)
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = 4693974362003341312
	aY = 1
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(aY)
	x = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[27])))
	if x != 0 {
		goto n
	}
	aZ = Fn10115(m, 667056)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1728)) = base.F64_convert_i32_u(aZ)
	R = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = R
	cy = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = cA
	Fn9394(m, b+1744, b+1328, 2423328, b+1312)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
o:
	a1 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if a1 == 0 {
		goto p
	}
	cB = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = cE
	Fn10004(m, l0, b+1296, b+1280)
	a = m.M
b:
	m.G0 = b + 4128
	return
a:
	return
e:
	b9 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if b9 == 0 {
		goto q
	}
	fj = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = fj
	fk = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = fl
	fm = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = fm
	Fn10004(m, l0, b+1360, b+1344)
	a = m.M
	goto b
l:
	cH = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = cI
	Fn10157(m, b+2048, b+1264, 139696, 5016624)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = cK
	a3 = Fn10129(m, b+1248, 666728, 8)
	a = m.M
	if a3 == 0 {
		goto r
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if a4 == 0 {
		goto s
	}
	cL = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = cO
	Fn10004(m, l0, b+1232, b+1216)
	a = m.M
	goto b
m:
	v = base.I32_wrap_i64(P)
	q = base.I32_wrap_i64(Q)
	if q&-129 != 67 {
		goto t
	}
	if v&-129 == 67 {
		goto u
	}
t:
	if q != v {
		goto d
	}
	if q != 4 {
		goto v
	}
	co = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = cr
	aV = Fn10146(m, b+1424, b+1408)
	a = m.M
	if aV == 0 {
		goto e
	}
	goto d
v:
	if base.I32_trunc_sat_f64_u(aF) == base.I32_trunc_sat_f64_u(aG) {
		goto e
	}
	goto d
u:
	cs = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = cv
	aW = Fn10130(m, b+1392, b+1376)
	a = m.M
	if aW == 0 {
		goto d
	}
	goto e
n:
	*(*uint16)(unsafe.Add(a, uint32(k)+6)) = uint16(x)
	goto o
p:
	cF = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cG
	goto b
r:
	cR = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = cS
	Fn10157(m, b+2032, b+1200, 139696, 5016696)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	cT = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = cU
	a6 = Fn10129(m, b+1184, 666768, 3)
	a = m.M
	if a6 != 0 {
		goto w
	}
	cV = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = cW
	Fn10157(m, b+2016, b+1168, 139696, 5016768)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	cX = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = cY
	a8 = Fn10129(m, b+1152, 666768, 3)
	a = m.M
	if a8 == 0 {
		goto x
	}
w:
	cZ = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = c0
	Fn10157(m, b+1744, b+1136, 139696, 5016840)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = S
	ba = Fn10129(m, b+1120, 666768, 3)
	a = m.M
	if ba == 0 {
		goto c
	}
	c1 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = c2
	Fn10157(m, b+2000, b+1104, 139696, 5016912)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = c4
	bc = Fn10129(m, b+1088, 666768, 3)
	a = m.M
	if bc == 0 {
		goto c
	}
	c5 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = c6
	Fn10157(m, b+1744, b+1072, 666864, 5016984)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = U
	c7 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = c8
	Fn10157(m, b+1968, b+1056, 666864, 5017056)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	aH = *(*float64)(unsafe.Add(a, uint32(b)+2000))
	W = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	aI = *(*float64)(unsafe.Add(a, uint32(b)+1968))
	X = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	if X != 1 {
		goto y
	}
	if W != 1 {
		goto c
	}
	if base.F64_eq(aH, aI) != 0 {
		goto f
	}
c:
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2016)) = base.F64_convert_i32_u(l2)
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	bh = *(*int32)(unsafe.Add(a, uint32(s+l2)))
	Fn5606(m, b+2000, bh)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	z = 2
	Fn9120(m, b+1984, z)
	a = m.M
	fq = *(*float64)(unsafe.Add(a, uint32(b)+1984))
	i = s + base.I32_trunc_sat_f64_u(fq)
	bj = 195
	*(*uint8)(unsafe.Add(a, uint32(i)+16)) = uint8(bj)
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = 4693974705600724992
	fr = *(*float64)(unsafe.Add(a, uint32(b)+2000))
	*(*float64)(unsafe.Add(a, uint32(i)+32)) = fr
	dh = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*uint8)(unsafe.Add(a, uint32(i)+17)) = uint8(dh)
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(z)
	A = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[28])))
	if A != 0 {
		goto z
	}
	bk = Fn10115(m, 667080)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1712)) = base.F64_convert_i32_u(bk)
	Y = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = Y
	di = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = dk
	Fn9394(m, b+1744, b+944, 2423400, b+928)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
A:
	bm = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bm == 0 {
		goto B
	}
	dl = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = do
	Fn10004(m, l0, b+912, b+896)
	a = m.M
	goto b
s:
	cP = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cQ
	goto b
f:
	b8 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if b8 == 0 {
		goto C
	}
	fd = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = fg
	Fn10004(m, l0, b+976, b+960)
	a = m.M
	goto b
x:
	Z = 37
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = Z
	aJ = base.F64_convert_i32_u(l2)
	*(*float64)(unsafe.Add(a, uint32(b)+2016)) = aJ
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	B = d + l2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*float64)(unsafe.Add(a, uint32(b)+2000)) = base.F64_convert_i32_u(C)
	D = d + C
	aa = int64(*(*uint8)(unsafe.Add(a, uint32(D)+1120)))
	fs = *(*float64)(unsafe.Add(a, uint32(D)+1112))
	*(*float64)(unsafe.Add(a, uint32(b)+1984)) = fs
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = aa
	dr = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = dr
	Fn10157(m, b+1968, b+880, 487464, 5017128)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	ds = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = dv
	Fn10157(m, b+1936, b+864, 139696, 5017200)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	dw = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = dx
	E = Fn10129(m, b+848, 667112, 9)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+1920)) = base.F64_convert_i32_s(E)
	if E == 0 {
		goto D
	}
	dy = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = dz
	Fn10157(m, b+1904, b+832, 139696, 5017272)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	dA = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = dB
	bq = Fn10129(m, b+816, 667112, 9)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+1920)) = base.F64_convert_i32_s(bq)
D:
	dC = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = dD
	t = Fn10106(m, 0, 2)
	a = m.M
	F = 3
	Fn9120(m, b+1888, F)
	a = m.M
	ft = *(*float64)(unsafe.Add(a, uint32(b)+1888))
	g = d + base.I32_trunc_sat_f64_u(ft)
	br = 195
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(br)
	bs = 1799
	*(*uint16)(unsafe.Add(a, uint32(g)+17)) = uint16(bs)
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = 4688354277037441024
	ab = 0
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = ab
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = ab
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(F)
	G = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[29])))
	if G != 0 {
		goto E
	}
	bt = Fn10115(m, 667152)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1696)) = base.F64_convert_i32_u(bt)
	ac = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = ac
	dE = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = dG
	Fn9394(m, b+1744, b+800, 2423472, b+784)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
F:
	dH = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = dI
	Fn10112(m, t, 0, b+768)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+t))) = 1
	H = 3
	Fn9120(m, b+1872, H)
	a = m.M
	fu = *(*float64)(unsafe.Add(a, uint32(b)+1872))
	h = d + base.I32_trunc_sat_f64_u(fu)
	bv = 195
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(bv)
	bw = 18439
	*(*uint16)(unsafe.Add(a, uint32(h)+17)) = uint16(bw)
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = 4693977797977178112
	*(*int64)(unsafe.Add(a, uint32(h)+32)) = 0
	*(*float64)(unsafe.Add(a, uint32(h)+40)) = base.F64_convert_i32_u(t)
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(H)
	I = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[30])))
	if I != 0 {
		goto G
	}
	bx = Fn10115(m, 667192)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = base.F64_convert_i32_u(bx)
	ad = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = ad
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = dL
	Fn9394(m, b+1744, b+752, 2423544, b+736)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
H:
	dM = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = dT
	Fn9876(m, b+1744, b+720, b+704, b+688, b+672)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	dU = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = dV
	Fn10157(m, b+1744, b+656, 667232, 5017344)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = af
	ag = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = ag
	ah = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = ae
	bB = Fn10154(m, b+640, b+624)
	a = m.M
	if bB == 0 {
		goto I
	}
	dW = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = dX
	Fn10157(m, b+1984, b+608, 667232, 5017416)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	u = b + 1984
J:
	aq = *(*int64)(unsafe.Add(a, uint32(u)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(u)))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = aq
	eA = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = eB
	Fn10157(m, b+1744, b+288, 3152, 5018208)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	as = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = at
	au = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = au
	av = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = as
	bU = Fn10154(m, b+272, b+256)
	a = m.M
	if bU == 0 {
		goto K
	}
	eC = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = eD
	Fn10157(m, b+1744, b+240, 3152, 5018280)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	eE = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = eF
	n = b + 1984
i:
	eW = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(n)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = eZ
	N = 3
	Fn9120(m, b+1744, N)
	a = m.M
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = e1
	fz = *(*float64)(unsafe.Add(a, uint32(b)+1984))
	e = d + base.I32_trunc_sat_f64_u(fz)
	b4 = 195
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(b4)
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 4693977660538224640
	fA = *(*float64)(unsafe.Add(a, uint32(b)+2016))
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = fA
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*uint8)(unsafe.Add(a, uint32(e)+17)) = uint8(e2)
	fB = *(*float64)(unsafe.Add(a, uint32(b)+2000))
	*(*float64)(unsafe.Add(a, uint32(e)+40)) = fB
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*uint8)(unsafe.Add(a, uint32(e)+18)) = uint8(e3)
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(N)
	O = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[31])))
	if O != 0 {
		goto L
	}
	b5 = Fn10115(m, 667296)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1536)) = base.F64_convert_i32_u(b5)
	aE = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aE
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = e6
	Fn9394(m, b+1744, b+48, 2423688, b+32)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
M:
	b7 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if b7 == 0 {
		goto N
	}
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = fa
	Fn10004(m, l0, b+16, b)
	a = m.M
	goto b
y:
	y = base.I32_wrap_i64(W)
	r = base.I32_wrap_i64(X)
	if r&-129 != 67 {
		goto O
	}
	if y&-129 == 67 {
		goto P
	}
O:
	if r != y {
		goto c
	}
	if r != 4 {
		goto Q
	}
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = dc
	bf = Fn10146(m, b+1040, b+1024)
	a = m.M
	if bf == 0 {
		goto f
	}
	goto c
Q:
	if base.I32_trunc_sat_f64_u(aH) == base.I32_trunc_sat_f64_u(aI) {
		goto f
	}
	goto c
P:
	dd = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = dg
	bg = Fn10130(m, b+1008, b+992)
	a = m.M
	if bg == 0 {
		goto c
	}
	goto f
z:
	*(*uint16)(unsafe.Add(a, uint32(i)+6)) = uint16(A)
	goto A
B:
	dp = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dq
	goto b
E:
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(G)
	goto F
G:
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(I)
	goto H
I:
	dY = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = dZ
	Fn10157(m, b+1984, b+592, 667232, 5017488)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	ai = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = ai
	aj = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ai
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = d1
	bE = Fn10154(m, b+576, b+560)
	a = m.M
	if bE == 0 {
		goto R
	}
	d2 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = d3
	Fn10157(m, b+1952, b+544, 667232, 5017560)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	l = b + 1952
j:
	ey = *(*int64)(unsafe.Add(a, uint32(l)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = ez
	u = b + 1968
	goto J
R:
	d4 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = d5
	Fn10157(m, b+1952, b+528, 667232, 5017632)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = d7
	Fn10157(m, b+1744, b+512, 667240, 5017704)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = o
	ak = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = o
	if 1 < uint64(o+-1) {
		goto S
	}
	aK = *(*float64)(unsafe.Add(a, uint32(b)+1936))
	aL = float64(0)
	if base.F64_gt(aK, aL)|base.F64_lt(aK, aL) != 1 {
		goto g
	}
k:
	ec = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = ed
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1888)) = aJ
	bL = *(*int32)(unsafe.Add(a, uint32(B)))
	J = d + bL
	ee = int64(*(*uint8)(unsafe.Add(a, uint32(J)+uint32(_consts[32]))))
	fv = *(*float64)(unsafe.Add(a, uint32(J)+uint32(_consts[33])))
	*(*float64)(unsafe.Add(a, uint32(b)+1872)) = fv
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = eg
	Fn10157(m, b+1840, b+448, 667232, 5017920)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	eh = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ei
	Fn10157(m, b+1824, b+432, 127960, 5017992)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	ej = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ek
	Fn10157(m, b+1808, b+416, 667232, 5018064)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	el = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = el
	em = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = em
	Fn10157(m, b+1792, b+400, 127960, 5018136)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = p
	en = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = er
	es = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = es
	Fn9876(m, b+1744, b+384, b+368, b+352, b+336)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	fw = *(*float64)(unsafe.Add(a, uint32(b)+1744))
	et = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	K = 2
	Fn9120(m, b+1776, K)
	a = m.M
	fx = *(*float64)(unsafe.Add(a, uint32(b)+1776))
	j = d + base.I32_trunc_sat_f64_u(fx)
	fy = *(*float64)(unsafe.Add(a, uint32(b)+1904))
	*(*float64)(unsafe.Add(a, uint32(j)+24)) = fy
	eu = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*uint8)(unsafe.Add(a, uint32(j)+16)) = uint8(eu)
	*(*uint8)(unsafe.Add(a, uint32(j)+17)) = uint8(et)
	*(*float64)(unsafe.Add(a, uint32(j)+32)) = fw
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(K)
	L = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[34])))
	if L != 0 {
		goto T
	}
	bR = Fn10115(m, 667264)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1616)) = base.F64_convert_i32_u(bR)
	ap = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ap
	ev = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ex
	Fn9394(m, b+1744, b+320, 2423616, b+304)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	l = b + 1776
	goto j
g:
	ea = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = eb
	Fn10157(m, b+1744, b+480, 667232, 5017776)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = al
	Fn10157(m, b+1744, b+464, 667240, 5017848)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = an
	goto k
S:
	if o == 0 {
		goto g
	}
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = d9
	bI = Fn10003(m, b+496)
	a = m.M
	if bI != 0 {
		goto k
	}
	goto g
T:
	*(*uint16)(unsafe.Add(a, uint32(j)+6)) = uint16(L)
	l = b + 1776
	goto j
K:
	eG = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = eH
	Fn10157(m, b+1744, b+224, 3152, 5018352)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	aw = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = ax
	ay = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = ay
	az = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aw
	bX = Fn10154(m, b+208, b+192)
	a = m.M
	if bX == 0 {
		goto U
	}
	eI = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = eJ
	Fn10157(m, b+1744, b+176, 3152, 5018424)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	aA = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = aA
	n = b + 1968
	goto i
U:
	eK = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = eL
	Fn10157(m, b+1744, b+160, 3152, 5018496)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = aC
	eM = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = eN
	Fn10157(m, b+1920, b+144, 3152, 5018568)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	b1 = *(*int32)(unsafe.Add(a, _consts[26]))
	b2 = Fn10113(m, b1+8377, l2)
	a = m.M
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = f
	eO = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = eT
	Fn5607(m, b+1744, b+128, l2, b+112, b+96, b+80, b+64)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	eU = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = eV
	n = b + 1968
	goto i
L:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(O)
	goto M
N:
	fb = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(l0))) = fc
	goto b
C:
	fh = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = fi
	goto b
q:
	fn = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = fo
	goto b
}
func Fn5700(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var bo, b, bp, bq, E, e, F, p, br, h, bs, bt, bu, G, i, bv int32
	var bw, H, bx, by, bz, bA, bB, bC, bD, bE, bF, r, s, I, bG, bH int32
	var bI, bJ, bK, bL, J, K, bM, bN, L, N, bO, bP, bQ, bR, O, P int32
	var bS, bT, Q, R, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3, S, g int32
	var b4, b5, T, b6, b7, b8, b9, U, f, ca, V, cb, cc, W, X, B int32
	var cd, ce, cf, Y, j, cg, ch, Z, ci, cj, aa, ab, ck, ac, C, ad int32
	var ae, D, t, cl, cm, cn, co, k, af, cp, u, cq, ag, ah, cr, ai int32
	var l, aj, cs, ct, v, ak, al, am, an, d, cu, cv, cw, cx, ao, cy int32
	var cz int32
	var c, cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK, cL, ap, cM, cN int64
	var cO, aq, ar, cP, cQ, cR, cS, cT, cU, cV, cW, as, at, au, av, cX int64
	var cY, cZ, c0, c1, c2, c3, c4, c5, c6, aw, c7, c8, c9, da, db, dc int64
	var dd, de, df, dg, dh, di, dj, ax, dk, dl, ay, az, aA, aB, dm, dn int64
	var aC, do, dp, dq, w, aD, dr, ds, dt, du, dv, dw, dx, aE, dy, dz int64
	var dA, x, aF, dB, dC, dD, dE, dF, dG, dH, aG, aH, aI, aJ, dI, dJ int64
	var aK, dK, dL, dM, y, aL, dN, dO, dP, dQ, dR, dS, dT, aM, dU, dV int64
	var dW, z, aN, dX, dY, dZ, d0, d1, d2, d3, aO, aP, d4, d5, aQ, aR int64
	var d6, d7, aS, aT, aU, aV, aW, aX, d8, d9, ea, eb, aY, ec, ed, aZ int64
	var ee, ef, eg, eh, ei, ej, a0, ek, el, em, en, eo, a1, a2, n, a3 int64
	var a4, a5, o, a6, ep, eq, er, es, et, a7, eu, ev, ew, ex, ey, ez int64
	var eA, eB, eC, eD, eE, eF, eG, eH, eI, a8, eJ, eK, eL, eM, eN, eO int64
	var eP, eQ, eR, eS, eT, eU, eV, eW, eX, A, eY, a9, ba, bb, bc, eZ int64
	var e0, e1, e2, e3, bd, e4, e5, e6, e7, e8, q, e9, fa, fb, be, fc int64
	var fd, fe, ff, fg int64
	var bf, fh, fi, fj, fk, bg, bh, bi, bj, bk, bl, fl, fm, fn, fo, fp float64
	var fq, fr, fs, ft, fu, bm, fv, fw, fx, fy, bn, fz, fA, fB, fC, fD float64
	var fE, fF float64
	bo = m.G0
	b = bo - 4400
	m.G0 = b
	if 33030144 <= uint32(b+2304) {
		goto c
	}
	bp = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(bp-(b+2304)) < 131073 {
		goto c
	}
	Fn8678(m, b+2304)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = c
	E = 0
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	F = Fn10106(m, E, 2)
	a = m.M
	p = e + F
	*(*int32)(unsafe.Add(a, uint32(p))) = E
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+2288)) = base.F64_convert_i32_u(F)
	cA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = cD
	Fn5543(m, b+2272, l1, b+1440, b+1424)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = 37
	bf = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+2240)) = bf
	h = e + l1
	cE = int64(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[35]))))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = cE
	fh = *(*float64)(unsafe.Add(a, uint32(h)+uint32(_consts[36])))
	*(*float64)(unsafe.Add(a, uint32(b)+2224)) = fh
	cF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = cG
	Fn10157(m, b+4384, b+1408, 621792, 4642224)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	cH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = cK
	Fn2987(m, b+4368, l1, b+1392, b+1376)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	fi = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	cL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	fj = *(*float64)(unsafe.Add(a, uint32(h)+uint32(_consts[36])))
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[35]))))
	G = 5
	Fn9120(m, b+2016, G)
	a = m.M
	fk = *(*float64)(unsafe.Add(a, uint32(b)+2016))
	i = e + base.I32_trunc_sat_f64_u(fk)
	bv = 49922
	*(*uint16)(unsafe.Add(a, uint32(i)+18)) = uint16(bv)
	bw = 195
	*(*uint8)(unsafe.Add(a, uint32(i)+16)) = uint8(bw)
	*(*uint8)(unsafe.Add(a, uint32(i)+17)) = uint8(cL)
	*(*uint8)(unsafe.Add(a, uint32(i)+20)) = uint8(bu)
	*(*float64)(unsafe.Add(a, uint32(i)+32)) = fi
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = 4681760093488807936
	*(*int64)(unsafe.Add(a, uint32(i)+40)) = 0
	*(*int64)(unsafe.Add(a, uint32(i)+48)) = 4693342142817370112
	*(*float64)(unsafe.Add(a, uint32(i)+56)) = fj
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(G)
	H = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[41])))
	if H != 0 {
		goto d
	}
	bx = Fn10115(m, 621816)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = base.F64_convert_i32_u(bx)
	ap = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = ap
	cM = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = cO
	Fn9394(m, b+4352, b+1360, 2378112, b+1344)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
e:
	aq = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = ar
	Fn10157(m, b+2240, b+1328, 183536, 5107416)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	cP = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = cQ
	Fn5680(m, b+4384, l1, b+1312)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	cR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = cW
	Fn5701(m, b+2208, l1, b+1296, b+1280, b+1264)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	bC = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if bC == 0 {
		goto f
	}
	as = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = at
	au = 4682411004372451328
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = au
	av = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = av
	Fn9303(m, b+2192, b+1248, b+1232, -378767545)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	cX = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = c2
	Fn9870(m, b+4384, b+1216, b+1200, b+1184)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = c4
g:
	dc = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = df
	Fn5525(m, b+2176, l1, b+1120, b+1104)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	dg = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = dj
	Fn5702(m, b+2160, b+1088, b+1072)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	ax = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	if 1 < uint64(ax+-1) {
		goto h
	}
	bg = *(*float64)(unsafe.Add(a, uint32(b)+2160))
	bh = float64(0)
	if base.F64_gt(bg, bh)|base.F64_lt(bg, bh) != 1 {
		goto b
	}
i:
	bK = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if bK == 0 {
		goto j
	}
	ay = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = az
	aA = 4682411004372451328
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = aA
	aB = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = aB
	Fn9303(m, b+4384, b+1040, b+1024, -378767545)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	dm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = dn
	J = 0
	K = Fn10106(m, J, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e+K))) = J
	bi = base.F64_convert_i32_u(K)
	*(*float64)(unsafe.Add(a, uint32(b)+1952)) = bi
	aC = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = aC
	do = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = dq
	Fn9212(m, b+4384, b+1008, b+992)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1920)) = bi
	w = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = w
	aD = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = aD
	dr = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = dv
	Fn9894(m, b+4384, b+976, b+960, b+944, b+928)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	dw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = dx
k:
	bQ = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if bQ == 0 {
		goto l
	}
	aG = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = aH
	aI = 4682411004372451328
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = aI
	aJ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = aJ
	Fn9303(m, b+4384, b+816, b+800, -378767545)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	dI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = dJ
	O = 0
	P = Fn10106(m, O, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e+P))) = O
	bk = base.F64_convert_i32_u(P)
	*(*float64)(unsafe.Add(a, uint32(b)+1840)) = bk
	aK = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = aK
	dK = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = dM
	Fn9212(m, b+4384, b+784, b+768)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1808)) = bk
	y = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = y
	aL = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = aL
	dN = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = dR
	Fn9894(m, b+4384, b+752, b+736, b+720, b+704)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	dS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = dT
m:
	aO = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = aO
	aP = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aO
	Fn5682(m, b+2240, l1, b+592)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = d5
	aQ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = aQ
	aR = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aR
	Fn3492(m, b+4384, l1, b+576)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = d7
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[35]))))
	fl = *(*float64)(unsafe.Add(a, uint32(h)+uint32(_consts[36])))
	bZ = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if bZ == 0 {
		goto n
	}
	aS = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = aT
	aU = 4687831596697387008
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = aU
	aV = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aV
	Fn9303(m, b+2112, b+560, b+544, 2099370986)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	aW = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = aW
	aX = -4616189618054758400
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aW
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = eb
	Fn9870(m, b+2144, b+528, b+512, b+496)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
o:
	ee = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ef
	Fn10157(m, b+2128, b+448, 594632, 5110728)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	eg = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = eh
	S = 6
	Fn9120(m, b+2096, S)
	a = m.M
	fm = *(*float64)(unsafe.Add(a, uint32(b)+2096))
	g = e + base.I32_trunc_sat_f64_u(fm)
	fn = *(*float64)(unsafe.Add(a, uint32(b)+2192))
	*(*float64)(unsafe.Add(a, uint32(g)+24)) = fn
	ei = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = 4663002425118949376
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(ei)
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = 4693520263701069824
	*(*float64)(unsafe.Add(a, uint32(g)+48)) = fl
	b4 = 50115
	*(*uint16)(unsafe.Add(a, uint32(g)+17)) = uint16(b4)
	*(*uint8)(unsafe.Add(a, uint32(g)+19)) = uint8(bY)
	fo = *(*float64)(unsafe.Add(a, uint32(b)+2112))
	*(*float64)(unsafe.Add(a, uint32(g)+56)) = fo
	ej = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*uint8)(unsafe.Add(a, uint32(g)+20)) = uint8(ej)
	b5 = 7
	*(*uint8)(unsafe.Add(a, uint32(g)+21)) = uint8(b5)
	*(*int64)(unsafe.Add(a, uint32(g)+64)) = 0
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(S)
	T = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[42])))
	if T != 0 {
		goto p
	}
	b6 = Fn10115(m, 675360)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1664)) = base.F64_convert_i32_u(b6)
	a0 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = a0
	ek = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = el
	em = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = em
	Fn9394(m, b+4384, b+432, 2431248, b+416)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
q:
	en = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = eo
	a1 = 4680774931070320640
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = a1
	a2 = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = a2
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = n
	a3 = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = n
	Fn8869(m, b+4384, b+400, b+384, b+368)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	a4 = 4680774931070320640
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = a4
	a5 = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = a5
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = o
	a6 = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = o
	ep = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	fp = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	Fn8869(m, b+2064, b+352, b+336, b+320)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	U = 6
	Fn9120(m, b+2048, U)
	a = m.M
	fq = *(*float64)(unsafe.Add(a, uint32(b)+2048))
	f = e + base.I32_trunc_sat_f64_u(fq)
	ca = 195
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(ca)
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 4684135863238524928
	fr = *(*float64)(unsafe.Add(a, uint32(b)+2240))
	*(*float64)(unsafe.Add(a, uint32(f)+32)) = fr
	eq = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	fs = *(*float64)(unsafe.Add(a, uint32(b)+2224))
	*(*float64)(unsafe.Add(a, uint32(f)+40)) = fs
	*(*uint8)(unsafe.Add(a, uint32(f)+17)) = uint8(eq)
	er = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*uint8)(unsafe.Add(a, uint32(f)+18)) = uint8(er)
	ft = *(*float64)(unsafe.Add(a, uint32(b)+2080))
	*(*float64)(unsafe.Add(a, uint32(f)+48)) = ft
	*(*float64)(unsafe.Add(a, uint32(f)+56)) = fp
	es = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*uint8)(unsafe.Add(a, uint32(f)+19)) = uint8(es)
	*(*uint8)(unsafe.Add(a, uint32(f)+20)) = uint8(ep)
	fu = *(*float64)(unsafe.Add(a, uint32(b)+2064))
	*(*float64)(unsafe.Add(a, uint32(f)+64)) = fu
	et = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*uint8)(unsafe.Add(a, uint32(f)+21)) = uint8(et)
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(U)
	V = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[43])))
	if V != 0 {
		goto r
	}
	cb = Fn10115(m, 675424)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1552)) = base.F64_convert_i32_u(cb)
	a7 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = a7
	eu = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ew
	Fn9394(m, b+4384, b+304, 2431320, b+288)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
s:
	*(*float64)(unsafe.Add(a, uint32(b)+2240)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = 37
	bm = *(*float64)(unsafe.Add(a, uint32(h)+uint32(_consts[36])))
	*(*float64)(unsafe.Add(a, uint32(b)+2224)) = bm
	W = int32(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[35]))))
	ex = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = ey
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = base.I64_extend_i32_u(W) & 255
	X = 0
	B = Fn10106(m, X, 2)
	a = m.M
	ez = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = eA
	Fn10109(m, B, X, b+272)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e+B))) = 1
	eB = int64(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[35]))))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = eB
	fv = *(*float64)(unsafe.Add(a, uint32(h)+uint32(_consts[36])))
	*(*float64)(unsafe.Add(a, uint32(b)+2144)) = fv
	eC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = eD
	Fn10157(m, b+4384, b+256, 621792, 4642224)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	eE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = eH
	Fn2987(m, b+4368, l1, b+240, b+224)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	fw = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	eI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	fx = *(*float64)(unsafe.Add(a, uint32(h)+uint32(_consts[36])))
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[35]))))
	Y = 5
	Fn9120(m, b+2016, Y)
	a = m.M
	fy = *(*float64)(unsafe.Add(a, uint32(b)+2016))
	j = e + base.I32_trunc_sat_f64_u(fy)
	cg = 49922
	*(*uint16)(unsafe.Add(a, uint32(j)+18)) = uint16(cg)
	ch = 195
	*(*uint8)(unsafe.Add(a, uint32(j)+16)) = uint8(ch)
	*(*uint8)(unsafe.Add(a, uint32(j)+17)) = uint8(eI)
	*(*uint8)(unsafe.Add(a, uint32(j)+20)) = uint8(cf)
	*(*float64)(unsafe.Add(a, uint32(j)+32)) = fw
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = 4681760093488807936
	*(*int64)(unsafe.Add(a, uint32(j)+40)) = 0
	*(*int64)(unsafe.Add(a, uint32(j)+48)) = 4693342142817370112
	*(*float64)(unsafe.Add(a, uint32(j)+56)) = fx
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(Y)
	Z = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[41])))
	if Z != 0 {
		goto t
	}
	ci = Fn10115(m, 621816)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = base.F64_convert_i32_u(ci)
	a8 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = a8
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = eL
	Fn9394(m, b+4352, b+208, 2378112, b+192)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
u:
	eM = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = eN
	aa = 0
	ab = Fn10106(m, aa, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e+ab))) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = 72
	bn = base.F64_convert_i32_u(ab)
	*(*float64)(unsafe.Add(a, uint32(b)+2112)) = bn
	eO = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = eP
	Fn10157(m, b+4384, b+176, 111736, 2431392)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = eR
	ac = 2
	C = Fn10106(m, 0, ac)
	a = m.M
	ad = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(ad<<1)+uint32(_consts[44]))))
	D = ad * 12
	t = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[45])))
	cl = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[46])))
	if uint32(cl) <= uint32(t) {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[45]))) = t + ae
	cm = *(*int32)(unsafe.Add(a, _consts[47]))
	cn = 72
	*(*uint8)(unsafe.Add(a, uint32(cm+int32(uint32(t)>>4)))) = uint8(cn)
	k = t
w:
	af = 0
	cp = *(*int32)(unsafe.Add(a, _consts[0]))
	u = cp + k
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = af
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = ac
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = k + 16
	*(*int32)(unsafe.Add(a, uint32(u))) = af
	eS = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = eT
	Fn10157(m, b+1536, b+160, 111736, 2431464)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	eU = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = eV
	ag = 0
	Fn10112(m, k, ag, b+144)
	a = m.M
	eW = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = eX
	ah = 1
	Fn10112(m, k, ah, b+128)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1520)) = base.F64_convert_i32_u(k)
	A = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = A
	eY = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = eY
	Fn10112(m, C, ag, b+112)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e+C))) = ah
	a9 = 4680770533023809536
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = a9
	ba = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = ba
	*(*float64)(unsafe.Add(a, uint32(b)+2080)) = base.F64_convert_i32_u(C)
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = A
	bb = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = bb
	bc = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ba
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = eZ
	Fn9121(m, b+4384, b+96, b+80, b+64)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	fz = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	ai = 2
	Fn9120(m, b+4384, ai)
	a = m.M
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = e2
	fA = *(*float64)(unsafe.Add(a, uint32(b)+2064))
	l = e + base.I32_trunc_sat_f64_u(fA)
	fB = *(*float64)(unsafe.Add(a, uint32(b)+2096))
	*(*float64)(unsafe.Add(a, uint32(l)+24)) = fB
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*uint8)(unsafe.Add(a, uint32(l)+16)) = uint8(e3)
	*(*uint8)(unsafe.Add(a, uint32(l)+17)) = uint8(e0)
	*(*float64)(unsafe.Add(a, uint32(l)+32)) = fz
	*(*uint16)(unsafe.Add(a, uint32(l))) = uint16(ai)
	aj = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[48])))
	if aj != 0 {
		goto x
	}
	cs = Fn10115(m, 675488)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1472)) = base.F64_convert_i32_u(cs)
	bd = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bd
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = e6
	Fn9394(m, b+4384, b+48, 2431536, b+32)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
y:
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = e8
	v = 0
	ak = 2
	al = Fn10106(m, v, ak)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e+al))) = v
	am = Fn10106(m, v, ak)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e+am))) = v
	an = 14
	Fn9120(m, b+2032, an)
	a = m.M
	fC = *(*float64)(unsafe.Add(a, uint32(b)+2032))
	d = e + base.I32_trunc_sat_f64_u(fC)
	q = 0
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = q
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(W)
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = bm
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = q
	cu = 7
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(cu)
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = 4693585959520829440
	cv = 49927
	*(*uint16)(unsafe.Add(a, uint32(d)+18)) = uint16(cv)
	fD = *(*float64)(unsafe.Add(a, uint32(b)+2192))
	*(*float64)(unsafe.Add(a, uint32(d)+56)) = fD
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*float64)(unsafe.Add(a, uint32(d)+64)) = base.F64_convert_i32_u(B)
	*(*uint8)(unsafe.Add(a, uint32(d)+20)) = uint8(e9)
	*(*int64)(unsafe.Add(a, uint32(d)+72)) = q
	cw = 1864
	*(*uint16)(unsafe.Add(a, uint32(d)+21)) = uint16(cw)
	fE = *(*float64)(unsafe.Add(a, uint32(b)+2128))
	*(*float64)(unsafe.Add(a, uint32(d)+80)) = fE
	fa = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*float64)(unsafe.Add(a, uint32(d)+96)) = bn
	*(*uint8)(unsafe.Add(a, uint32(d)+23)) = uint8(fa)
	cx = 72
	*(*uint8)(unsafe.Add(a, uint32(d)+88)) = uint8(cx)
	fF = *(*float64)(unsafe.Add(a, uint32(b)+2048))
	*(*float64)(unsafe.Add(a, uint32(d)+104)) = fF
	fb = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*uint8)(unsafe.Add(a, uint32(d)+89)) = uint8(fb)
	*(*int32)(unsafe.Add(a, uint32(d)+90)) = 1212678658
	*(*int64)(unsafe.Add(a, uint32(d)+112)) = q
	*(*int64)(unsafe.Add(a, uint32(d)+120)) = q
	*(*float64)(unsafe.Add(a, uint32(d)+128)) = base.F64_convert_i32_u(al)
	*(*float64)(unsafe.Add(a, uint32(d)+136)) = base.F64_convert_i32_u(am)
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(an)
	ao = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[49])))
	if ao != 0 {
		goto z
	}
	cy = Fn10115(m, 675520)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1456)) = base.F64_convert_i32_u(cy)
	be = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = be
	fc = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b))) = fe
	Fn9394(m, b+4384, b+16, 2431608, b)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
A:
	ff = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(l0))) = fg
B:
	m.G0 = b + 4400
	return
a:
	return
d:
	*(*uint16)(unsafe.Add(a, uint32(i)+6)) = uint16(H)
	goto e
f:
	bF = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
	r = Fn10049(m, bF, 72)
	a = m.M
	s = e + r
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = r + 16
	I = 0
	*(*int32)(unsafe.Add(a, uint32(s))) = I
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = c6
	Fn10109(m, r, I, b+1168)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1984)) = base.F64_convert_i32_u(r)
	aw = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = aw
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = c9
	Fn9301(m, b+4384, b+1152, b+1136)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	da = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = db
	goto g
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto B
h:
	if ax == 0 {
		goto b
	}
	dk = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = dl
	bJ = Fn10003(m, b+1056)
	a = m.M
	if bJ != 0 {
		goto i
	}
	goto b
j:
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = 6
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = 4680794722279620608
	L = 0
	N = Fn10106(m, L, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e+N))) = L
	bj = base.F64_convert_i32_u(N)
	*(*float64)(unsafe.Add(a, uint32(b)+1904)) = bj
	aE = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = aE
	dy = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = dA
	Fn9212(m, b+4384, b+912, b+896)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1872)) = bj
	x = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = x
	aF = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = aF
	dB = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = dF
	Fn9894(m, b+4384, b+880, b+864, b+848, b+832)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	dG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = dH
	goto k
l:
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = 6
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = 4680794722279620608
	Q = 0
	R = Fn10106(m, Q, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e+R))) = Q
	bl = base.F64_convert_i32_u(R)
	*(*float64)(unsafe.Add(a, uint32(b)+1792)) = bl
	aM = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aM
	dU = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = dW
	Fn9212(m, b+4384, b+688, b+672)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1760)) = bl
	z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = z
	aN = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aN
	dX = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = d1
	Fn9894(m, b+4384, b+656, b+640, b+624, b+608)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = d3
	goto m
n:
	aY = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = aY
	ec = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ed
	aZ = -4616189618054758400
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aY
	Fn8722(m, b+2144, b+480, b+464)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	goto o
p:
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(T)
	goto q
r:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(V)
	goto s
t:
	*(*uint16)(unsafe.Add(a, uint32(j)+6)) = uint16(Z)
	goto u
v:
	co = Fn10019(m, ae, 72)
	a = m.M
	k = co
	goto w
x:
	*(*uint16)(unsafe.Add(a, uint32(l)+6)) = uint16(aj)
	goto y
z:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(ao)
	goto A
}
func Fn5792(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var aW, a, aX, aY, aZ, a0, a1, a2, v, a3, a4, a5, a6, a7, a8, w int32
	var x, a9, ba, bb, bc, bd, be, y, bf, bg, bh, bi, s, bj, z, bk int32
	var bl, bm, bn, A, bo, B, f, bp, bq, br, bs, bt, bu, bv, bw, bx int32
	var h, by, bz, bA, bB, i, bC, bD, bE, bF, bG, bH, bI, C, bJ, bK int32
	var bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, D, bX, bY, bZ int32
	var c, b0, b1, b2, b3, b4, b5, E, b6, F, G, b7, b8, b9, ca, cb int64
	var cc, cd, ce, cf, cg, ch, ci, cj, ck, H, cl, cm, I, J, cn, co int64
	var K, cp, cq, cr, cs, ct, cu, cv, cw, cx, j, cy, cz, cA, cB, cC int64
	var cD, cE, cF, cG, cH, L, cI, cJ, cK, cL, cM, N, O, P, Q, R int64
	var S, T, g, U, cN, cO, cP, cQ, V, W, X, Y, cR, cS, t, cT int64
	var cU, cV, cW, cX, u, Z, k, aa, cY, cZ, ab, ac, ad, c0, c1, c2 int64
	var c3, c4, c5, c6, c7, c8, c9, ae, da, db, dc, dd, de, df, dg, af int64
	var ag, ah, ai, dh, di, dj, dk, dl, l, dm, dn, do, dp, dq, dr, ds int64
	var dt, du, dv, dw, n, dx, dy, dz, dA, dB, dC, o, dD, dE, dF, dG int64
	var dH, dI, dJ, dK, dL, dM, dN, dO, aj, ak, dP, dQ, al, dR, dS, am int64
	var an, dT, dU, ao, dV, dW, ap, dX, dY, aq, ar, dZ, d0, d1, d2, d3 int64
	var d4, d5, d6, d7, d8, d9, ea, as, at, eb, ec, ed, ee, ef, eg, eh int64
	var ei, ej, ek, el, em, en, au, av, aw, ax, p, eo, ep, eq, er, es int64
	var et, ay, az, eu, ev, ew, ex, ey, ez, aA, eA, eB, eC, eD, eE, eF int64
	var eG, eH, aB, aC, aD, aE, aF, aG, eI, eJ, aH, eK, eL, eM, eN, eO int64
	var aI, aJ, q, eP, eQ, eR, eS, eT, eU, eV, eW, eX, aK, aL, aM, aN int64
	var r, eY, eZ, e0, e1, e2, e3 int64
	var e4, e5, e6, e7, aO, e8, e9, fa, d, fb, aP, aQ, aR, fc, aS, aT float64
	var aU, aV, fd, e, fe float64
	aW = m.G0
	a = aW - 4464
	m.G0 = a
	if 33030144 <= uint32(a+2352) {
		goto e
	}
	aX = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(aX-(a+2352)) < 131073 {
		goto e
	}
	Fn8678(m, a+2352)
	b = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
e:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2328)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2320)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2312)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2304)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2296)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2288)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2280)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2272)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2264)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2256)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2248)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2240)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2232)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2224)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2216)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2208)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2200)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2192)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2184)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2176)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2168)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2160)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2152)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2144)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2136)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2128)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2120)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2112)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2096)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2080)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2072)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2064)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2056)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2048)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2040)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2032)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2024)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2016)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2008)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2000)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1992)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1984)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1976)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1968)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1960)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1952)) = c
	b0 = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1672)) = b0
	b1 = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+1664)) = b1
	Fn10157(m, a+2336, a+1664, 139696, 5304984)
	b = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	b2 = *(*int64)(unsafe.Add(b, uint32(a)+2344))
	*(*int64)(unsafe.Add(b, uint32(a)+1656)) = b2
	b3 = *(*int64)(unsafe.Add(b, uint32(a)+2336))
	*(*int64)(unsafe.Add(b, uint32(a)+1648)) = b3
	a0 = Fn10129(m, a+1648, 605104, 12)
	b = m.M
	if a0 != 0 {
		goto l
	}
	b4 = *(*int64)(unsafe.Add(b, uint32(a)+2344))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = b4
	b5 = *(*int64)(unsafe.Add(b, uint32(a)+2336))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = b5
	a1 = Fn10129(m, a+224, 604472, 18)
	b = m.M
	if a1 == 0 {
		goto m
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2312)) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+2304)) = base.F64_convert_i32_u(l1)
	a2 = *(*int32)(unsafe.Add(b, _consts[0]))
	v = a2 + l1
	E = int64(*(*uint8)(unsafe.Add(b, uint32(v)+uint32(_consts[50]))))
	e4 = *(*float64)(unsafe.Add(b, uint32(v)+uint32(_consts[51])))
	*(*float64)(unsafe.Add(b, uint32(a)+2288)) = e4
	*(*int64)(unsafe.Add(b, uint32(a)+2296)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = E
	b6 = *(*int64)(unsafe.Add(b, uint32(a)+2288))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = b6
	Fn10157(m, a+4448, a+208, 185520, 5306856)
	b = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(b, uint32(a)+2280)) = F
	G = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(b, uint32(a)+2272)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+2256)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+2264)) = F
	b7 = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+2240)) = b7
	b8 = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2248)) = b8
	b9 = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = b9
	ca = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = ca
	Fn10157(m, a+2224, a+192, 141216, 5306928)
	b = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	cb = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = cb
	cc = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = cc
	cd = *(*int64)(unsafe.Add(b, uint32(a)+2224))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = cd
	ce = *(*int64)(unsafe.Add(b, uint32(a)+2232))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = ce
	Fn5778(m, a+2208, l1, a+176, a+160)
	b = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	cf = *(*int64)(unsafe.Add(b, uint32(a)+2280))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = cf
	cg = *(*int64)(unsafe.Add(b, uint32(a)+2272))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = cg
	ch = *(*int64)(unsafe.Add(b, uint32(a)+2288))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = ch
	ci = *(*int64)(unsafe.Add(b, uint32(a)+2296))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = ci
	cj = *(*int64)(unsafe.Add(b, uint32(a)+2208))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = cj
	ck = *(*int64)(unsafe.Add(b, uint32(a)+2216))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = ck
	Fn9870(m, l0, a+144, a+128, a+112)
	b = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
n:
	m.G0 = a + 4464
	return
a:
	return
f:
	dL = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2312)) = dL
	dM = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+2304)) = dM
	dN = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = dN
	dO = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = dO
	Fn10157(m, a+4448, a+960, 594416, 5305848)
	b = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	aj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(b, uint32(a)+2296)) = aj
	ak = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(b, uint32(a)+2288)) = ak
	dP = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = dP
	dQ = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = dQ
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = ak
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = aj
	Fn5778(m, a+2000, l1, a+944, a+928)
	b = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	al = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1992)) = al
	*(*int64)(unsafe.Add(b, uint32(a)+1984)) = al
	dR = *(*int64)(unsafe.Add(b, uint32(a)+2000))
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = dR
	dS = *(*int64)(unsafe.Add(b, uint32(a)+2008))
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = dS
	Fn10157(m, a+4448, a+912, 97528, 5305920)
	b = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	am = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(b, uint32(a)+2312)) = am
	an = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(b, uint32(a)+2304)) = an
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = an
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = am
	bB = Fn10129(m, a+896, 102240, 13)
	b = m.M
	if bB == 0 {
		goto o
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2296)) = 37
	dT = *(*int64)(unsafe.Add(b, uint32(a)+2008))
	*(*int64)(unsafe.Add(b, uint32(a)+1992)) = dT
	dU = *(*int64)(unsafe.Add(b, uint32(a)+2000))
	*(*int64)(unsafe.Add(b, uint32(a)+1984)) = dU
	d = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(b, uint32(a)+2288)) = d
	i = h + l1
	ao = int64(*(*uint8)(unsafe.Add(b, uint32(i)+uint32(_consts[54]))))
	fb = *(*float64)(unsafe.Add(b, uint32(i)+uint32(_consts[55])))
	*(*float64)(unsafe.Add(b, uint32(a)+2272)) = fb
	*(*int64)(unsafe.Add(b, uint32(a)+2280)) = ao
	if ao != 9 {
		goto p
	}
	dV = *(*int64)(unsafe.Add(b, uint32(a)+2280))
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = dV
	dW = *(*int64)(unsafe.Add(b, uint32(a)+2272))
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = dW
	Fn8778(m, a+1792, a+800)
	b = m.M
	ap = *(*int64)(unsafe.Add(b, uint32(a)+1800))
	if 1 < uint64(ap+-1) {
		goto q
	}
	aP = *(*float64)(unsafe.Add(b, uint32(a)+1792))
	aQ = float64(0)
	if base.F64_gt(aP, aQ)|base.F64_lt(aP, aQ) == 1 {
		goto g
	}
h:
	es = *(*int64)(unsafe.Add(b, uint32(a)+2000))
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = es
	et = *(*int64)(unsafe.Add(b, uint32(a)+2008))
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = et
	Fn10157(m, a+4448, a+688, 3152, 5306136)
	b = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	ay = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(b, uint32(a)+2232)) = ay
	az = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(b, uint32(a)+2224)) = az
	eu = *(*int64)(unsafe.Add(b, uint32(a)+2272))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = eu
	ev = *(*int64)(unsafe.Add(b, uint32(a)+2280))
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = ev
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = az
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = ay
	Fn8800(m, a+4448, a+672, a+656)
	b = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	ew = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(b, uint32(a)+2248)) = ew
	ex = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(b, uint32(a)+2240)) = ex
r:
	ey = *(*int64)(unsafe.Add(b, uint32(a)+2248))
	*(*int64)(unsafe.Add(b, uint32(a)+2264)) = ey
	ez = *(*int64)(unsafe.Add(b, uint32(a)+2240))
	*(*int64)(unsafe.Add(b, uint32(a)+2256)) = ez
s:
	aA = *(*int64)(unsafe.Add(b, uint32(a)+2264))
	if 1 < uint64(aA+-1) {
		goto t
	}
	aS = *(*float64)(unsafe.Add(b, uint32(a)+2256))
	aT = float64(0)
	if base.F64_gt(aS, aT)|base.F64_lt(aS, aT) == 1 {
		goto i
	}
	e = d
b:
	*(*int64)(unsafe.Add(b, uint32(a)+2312)) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+2304)) = e
	D = h + l1
	eV = int64(*(*uint8)(unsafe.Add(b, uint32(D)+uint32(_consts[56]))))
	*(*int64)(unsafe.Add(b, uint32(a)+2296)) = eV
	fe = *(*float64)(unsafe.Add(b, uint32(D)+uint32(_consts[57])))
	*(*float64)(unsafe.Add(b, uint32(a)+2288)) = fe
	eW = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = eW
	eX = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = eX
	Fn10157(m, a+4448, a+336, 594416, 5306712)
	b = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	aK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(b, uint32(a)+2280)) = aK
	aL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(b, uint32(a)+2272)) = aL
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = aL
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = aK
	Fn10157(m, a+4448, a+320, 128032, 5306784)
	b = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	aM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(b, uint32(a)+2264)) = aM
	aN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(b, uint32(a)+2256)) = aN
	r = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1728)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+1736)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = r
	eY = *(*int64)(unsafe.Add(b, uint32(a)+2288))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = eY
	eZ = *(*int64)(unsafe.Add(b, uint32(a)+2296))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = eZ
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = aN
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = aM
	e0 = *(*int64)(unsafe.Add(b, uint32(a)+2320))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = e0
	e1 = *(*int64)(unsafe.Add(b, uint32(a)+2328))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = e1
	e2 = *(*int64)(unsafe.Add(b, uint32(a)+1992))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = e2
	e3 = *(*int64)(unsafe.Add(b, uint32(a)+1984))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = e3
	Fn9933(m, l0, a+304, a+288, a+272, a+256, a+240)
	b = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	goto n
j:
	cP = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = cP
	cQ = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+1472)) = cQ
	Fn10157(m, a+2272, a+1472, 368, 5305344)
	b = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	V = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1912)) = V
	W = 4611686018427387904
	*(*int64)(unsafe.Add(b, uint32(a)+1888)) = W
	X = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1896)) = X
	Y = 4687607021447413760
	*(*int64)(unsafe.Add(b, uint32(a)+1904)) = Y
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = Y
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = V
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = W
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = X
	cR = *(*int64)(unsafe.Add(b, uint32(a)+2272))
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = cR
	cS = *(*int64)(unsafe.Add(b, uint32(a)+2280))
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = cS
	Fn9910(m, a+2176, a+1456, a+1440, a+1424)
	b = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	t = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2264)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+2256)) = t
	cT = *(*int64)(unsafe.Add(b, uint32(a)+2184))
	s = base.I32_wrap_i64(cT)
	if uint32(s+-80) < 12 {
		k = t
		goto d
	}
	if s == 72 {
		k = 0
		goto d
	}
	if s == 195 {
		k = 0
		goto d
	}
	cU = *(*int64)(unsafe.Add(b, uint32(a)+2184))
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = cU
	cV = *(*int64)(unsafe.Add(b, uint32(a)+2176))
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = cV
	Fn9115(m, a+2256, a+1408)
	b = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	cW = *(*int64)(unsafe.Add(b, uint32(a)+2264))
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = cW
	cX = *(*int64)(unsafe.Add(b, uint32(a)+2256))
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = cX
	Fn10116(m, a+1392)
	b = m.M
	e7 = *(*float64)(unsafe.Add(b, uint32(a)+2256))
	z = base.I32_trunc_sat_f64_u(e7)
	u = *(*int64)(unsafe.Add(b, uint32(a)+2264))
	Z = u & 4294967295
	if Z != 0 {
		goto k
	}
	if z != 0 {
		goto k
	}
	k = u
d:
	aa = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1880)) = aa
	cY = *(*int64)(unsafe.Add(b, uint32(a)+2176))
	*(*int64)(unsafe.Add(b, uint32(a)+1344)) = cY
	cZ = *(*int64)(unsafe.Add(b, uint32(a)+2184))
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = cZ
	ab = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1872)) = ab
	*(*int64)(unsafe.Add(b, uint32(a)+1328)) = ab
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = aa
	Fn9878(m, a+2240, a+1344, a+1328)
	b = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	ac = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+1856)) = ac
	ad = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1864)) = ad
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = ac
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = ad
	c0 = *(*int64)(unsafe.Add(b, uint32(a)+2248))
	*(*int64)(unsafe.Add(b, uint32(a)+2168)) = c0
	c1 = *(*int64)(unsafe.Add(b, uint32(a)+2240))
	*(*int64)(unsafe.Add(b, uint32(a)+2160)) = c1
	c2 = *(*int64)(unsafe.Add(b, uint32(a)+2176))
	*(*int64)(unsafe.Add(b, uint32(a)+1312)) = c2
	c3 = *(*int64)(unsafe.Add(b, uint32(a)+2184))
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = c3
	Fn9878(m, a+2224, a+1312, a+1296)
	b = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	A = 0
	ae = k
u:
	da = *(*int64)(unsafe.Add(b, uint32(a)+2232))
	*(*int64)(unsafe.Add(b, uint32(a)+2152)) = da
	db = *(*int64)(unsafe.Add(b, uint32(a)+2224))
	*(*int64)(unsafe.Add(b, uint32(a)+2144)) = db
	if ae != 0 {
		goto v
	}
	if A == 0 {
		goto w
	}
v:
	Fn10117(m)
	b = m.M
	dc = *(*int64)(unsafe.Add(b, uint32(a)+2256))
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = dc
	dd = *(*int64)(unsafe.Add(b, uint32(a)+2264))
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = dd
	Fn9116(m, a+4448, a+1280)
	b = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
w:
	*(*int64)(unsafe.Add(b, uint32(a)+2280)) = 37
	aO = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(b, uint32(a)+2272)) = aO
	B = *(*int32)(unsafe.Add(b, _consts[0]))
	f = B + l1
	de = int64(*(*uint8)(unsafe.Add(b, uint32(f)+uint32(_consts[58]))))
	*(*int64)(unsafe.Add(b, uint32(a)+2264)) = de
	e8 = *(*float64)(unsafe.Add(b, uint32(f)+uint32(_consts[59])))
	*(*float64)(unsafe.Add(b, uint32(a)+2256)) = e8
	df = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = df
	dg = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = dg
	Fn10157(m, a+4448, a+1264, 594416, 5305416)
	b = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	af = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(b, uint32(a)+2248)) = af
	ag = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(b, uint32(a)+2240)) = ag
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = ag
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = af
	Fn10157(m, a+4448, a+1248, 128032, 5305488)
	b = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	ah = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(b, uint32(a)+2232)) = ah
	ai = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(b, uint32(a)+2224)) = ai
	*(*int64)(unsafe.Add(b, uint32(a)+2200)) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+2192)) = aO
	*(*int64)(unsafe.Add(b, uint32(a)+2216)) = ah
	*(*int64)(unsafe.Add(b, uint32(a)+2208)) = ai
	dh = int64(*(*uint8)(unsafe.Add(b, uint32(f)+uint32(_consts[60]))))
	e9 = *(*float64)(unsafe.Add(b, uint32(f)+uint32(_consts[61])))
	*(*float64)(unsafe.Add(b, uint32(a)+2128)) = e9
	*(*int64)(unsafe.Add(b, uint32(a)+2136)) = dh
	di = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = di
	dj = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = dj
	Fn10157(m, a+2112, a+1232, 594416, 5305560)
	b = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	dk = *(*int64)(unsafe.Add(b, uint32(a)+2120))
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = dk
	dl = *(*int64)(unsafe.Add(b, uint32(a)+2112))
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = dl
	Fn10157(m, a+2096, a+1216, 128032, 5305632)
	b = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	l = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1848)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+1840)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = l
	dm = *(*int64)(unsafe.Add(b, uint32(a)+2128))
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = dm
	dn = *(*int64)(unsafe.Add(b, uint32(a)+2136))
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = dn
	do = *(*int64)(unsafe.Add(b, uint32(a)+2096))
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = do
	dp = *(*int64)(unsafe.Add(b, uint32(a)+2104))
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = dp
	dq = *(*int64)(unsafe.Add(b, uint32(a)+2160))
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = dq
	dr = *(*int64)(unsafe.Add(b, uint32(a)+2168))
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = dr
	Fn9876(m, a+2080, a+1200, a+1184, a+1168, a+1152)
	b = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	ds = int64(*(*uint8)(unsafe.Add(b, uint32(f)+uint32(_consts[60]))))
	*(*int64)(unsafe.Add(b, uint32(a)+2072)) = ds
	fa = *(*float64)(unsafe.Add(b, uint32(f)+uint32(_consts[61])))
	*(*float64)(unsafe.Add(b, uint32(a)+2064)) = fa
	dt = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = dt
	du = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = du
	Fn10157(m, a+2048, a+1136, 594416, 5305704)
	b = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	dv = *(*int64)(unsafe.Add(b, uint32(a)+2056))
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = dv
	dw = *(*int64)(unsafe.Add(b, uint32(a)+2048))
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = dw
	Fn10157(m, a+2032, a+1120, 128032, 5305776)
	b = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	n = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1832)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+1824)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = n
	dx = *(*int64)(unsafe.Add(b, uint32(a)+2064))
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = dx
	dy = *(*int64)(unsafe.Add(b, uint32(a)+2072))
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = dy
	dz = *(*int64)(unsafe.Add(b, uint32(a)+2032))
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = dz
	dA = *(*int64)(unsafe.Add(b, uint32(a)+2040))
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = dA
	dB = *(*int64)(unsafe.Add(b, uint32(a)+2144))
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = dB
	dC = *(*int64)(unsafe.Add(b, uint32(a)+2152))
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = dC
	Fn9876(m, a+2016, a+1104, a+1088, a+1072, a+1056)
	b = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	o = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1816)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+1808)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = o
	dD = *(*int64)(unsafe.Add(b, uint32(a)+2256))
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = dD
	dE = *(*int64)(unsafe.Add(b, uint32(a)+2264))
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = dE
	dF = *(*int64)(unsafe.Add(b, uint32(a)+2224))
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = dF
	dG = *(*int64)(unsafe.Add(b, uint32(a)+2232))
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = dG
	dH = *(*int64)(unsafe.Add(b, uint32(a)+2080))
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = dH
	dI = *(*int64)(unsafe.Add(b, uint32(a)+2088))
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = dI
	dJ = *(*int64)(unsafe.Add(b, uint32(a)+2016))
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = dJ
	dK = *(*int64)(unsafe.Add(b, uint32(a)+2024))
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = dK
	Fn9933(m, a+2320, a+1040, a+1024, a+1008, a+992, a+976)
	b = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	h = B
	goto f
m:
	cE = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2312)) = cE
	cF = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+2304)) = cF
	cG = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = cG
	cH = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = cH
	Fn10157(m, a+4448, a+96, 139696, 5307000)
	b = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(b, uint32(a)+2296)) = L
	cI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(b, uint32(a)+2288)) = cI
	if L&4294967167 != 67 {
		goto x
	}
	cJ = *(*int64)(unsafe.Add(b, uint32(a)+2296))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52]))) = cJ
	cK = *(*int64)(unsafe.Add(b, uint32(a)+2288))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[53]))) = cK
y:
	N = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(b, uint32(a)+2280)) = N
	O = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(b, uint32(a)+2272)) = O
	P = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1688)) = P
	*(*int64)(unsafe.Add(b, uint32(a)+1680)) = 4693644096198148096
	*(*int64)(unsafe.Add(b, uint32(a)+1696)) = O
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = N
	*(*int64)(unsafe.Add(b, uint32(a)+1720)) = P
	*(*int64)(unsafe.Add(b, uint32(a)+1712)) = 4681425292198150144
	y = a + 4448
	Fn10143(m, y, 3, a+1680)
	b = m.M
	Q = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(b, uint32(a)+2264)) = Q
	R = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(b, uint32(a)+2256)) = R
	S = 4680768883756367872
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = S
	T = 6
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = T
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[62]))) = S
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[63]))) = T
	g = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[64]))) = g
	U = 7
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[65]))) = U
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[66]))) = g
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[67]))) = g
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = U
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = R
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = g
	Fn9118(m, y, a+64, a+48, a+32, a+16)
	b = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	cN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = cN
	cO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(b, uint32(a))) = cO
	Fn10015(m, a)
	b = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	H = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2328)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+2320)) = H
	cl = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+1632)) = cl
	cm = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = cm
	Fn10157(m, a+2304, a+1632, 368, 5305056)
	b = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	I = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1944)) = I
	J = 4687607021447413760
	*(*int64)(unsafe.Add(b, uint32(a)+1936)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+1600)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+1608)) = I
	cn = *(*int64)(unsafe.Add(b, uint32(a)+2304))
	*(*int64)(unsafe.Add(b, uint32(a)+1616)) = cn
	co = *(*int64)(unsafe.Add(b, uint32(a)+2312))
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = co
	Fn9879(m, a+2288, a+1616, a+1600)
	b = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	K = *(*int64)(unsafe.Add(b, uint32(a)+2296))
	if K == 1 {
		goto z
	}
	if base.I32_wrap_i64(K) != 1 {
		goto j
	}
A:
	*(*int64)(unsafe.Add(b, uint32(a)+2280)) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+2272)) = base.F64_convert_i32_u(l1)
	w = *(*int32)(unsafe.Add(b, _consts[0]))
	x = w + l1
	cp = int64(*(*uint8)(unsafe.Add(b, uint32(x)+uint32(_consts[60]))))
	*(*int64)(unsafe.Add(b, uint32(a)+2264)) = cp
	e6 = *(*float64)(unsafe.Add(b, uint32(x)+uint32(_consts[61])))
	*(*float64)(unsafe.Add(b, uint32(a)+2256)) = e6
	cq = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+1584)) = cq
	cr = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1592)) = cr
	Fn10157(m, a+2240, a+1584, 594416, 5305128)
	b = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	cs = *(*int64)(unsafe.Add(b, uint32(a)+2248))
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = cs
	ct = *(*int64)(unsafe.Add(b, uint32(a)+2240))
	*(*int64)(unsafe.Add(b, uint32(a)+1568)) = ct
	Fn10157(m, a+2224, a+1568, 128032, 5305200)
	b = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	cu = *(*int64)(unsafe.Add(b, uint32(a)+2232))
	*(*int64)(unsafe.Add(b, uint32(a)+2216)) = cu
	cv = *(*int64)(unsafe.Add(b, uint32(a)+2224))
	*(*int64)(unsafe.Add(b, uint32(a)+2208)) = cv
	cw = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = cw
	cx = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = cx
	Fn10157(m, a+2192, a+1552, 368, 5305272)
	b = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	j = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1928)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+1920)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+1520)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = j
	cy = *(*int64)(unsafe.Add(b, uint32(a)+2256))
	*(*int64)(unsafe.Add(b, uint32(a)+1536)) = cy
	cz = *(*int64)(unsafe.Add(b, uint32(a)+2264))
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = cz
	cA = *(*int64)(unsafe.Add(b, uint32(a)+2224))
	*(*int64)(unsafe.Add(b, uint32(a)+1504)) = cA
	cB = *(*int64)(unsafe.Add(b, uint32(a)+2232))
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = cB
	cC = *(*int64)(unsafe.Add(b, uint32(a)+2192))
	*(*int64)(unsafe.Add(b, uint32(a)+1488)) = cC
	cD = *(*int64)(unsafe.Add(b, uint32(a)+2200))
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = cD
	Fn9876(m, a+2320, a+1536, a+1520, a+1504, a+1488)
	b = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	h = w
	goto f
z:
	e5 = *(*float64)(unsafe.Add(b, uint32(a)+2288))
	if base.F64_ne(e5, float64(-1)) != 0 {
		goto j
	}
	goto A
x:
	cL = *(*int64)(unsafe.Add(b, uint32(a)+2296))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = cL
	cM = *(*int64)(unsafe.Add(b, uint32(a)+2288))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = cM
	Fn9072(m, a+4448, a+80)
	b = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	goto y
k:
	c4 = *(*int64)(unsafe.Add(b, uint32(a)+2264))
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = c4
	c5 = *(*int64)(unsafe.Add(b, uint32(a)+2256))
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = c5
	Fn9207(m, a+2240, a+1376)
	b = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	c6 = *(*int64)(unsafe.Add(b, uint32(a)+2248))
	*(*int64)(unsafe.Add(b, uint32(a)+2168)) = c6
	c7 = *(*int64)(unsafe.Add(b, uint32(a)+2240))
	*(*int64)(unsafe.Add(b, uint32(a)+2160)) = c7
	c8 = *(*int64)(unsafe.Add(b, uint32(a)+2256))
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = c8
	c9 = *(*int64)(unsafe.Add(b, uint32(a)+2264))
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = c9
	Fn9207(m, a+2224, a+1360)
	b = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	A = base.B2i32(Z == 0) | base.B2i32(z != 0)
	ae = u
	goto u
o:
	*(*int64)(unsafe.Add(b, uint32(a)+2296)) = 37
	aR = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(b, uint32(a)+2288)) = aR
	C = h + l1
	el = int64(*(*uint8)(unsafe.Add(b, uint32(C)+uint32(_consts[68]))))
	*(*int64)(unsafe.Add(b, uint32(a)+2280)) = el
	fc = *(*float64)(unsafe.Add(b, uint32(C)+uint32(_consts[69])))
	*(*float64)(unsafe.Add(b, uint32(a)+2272)) = fc
	em = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = em
	en = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = en
	Fn10157(m, a+4448, a+432, 594416, 5306568)
	b = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	au = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(b, uint32(a)+2264)) = au
	av = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(b, uint32(a)+2256)) = av
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = av
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = au
	Fn10157(m, a+4448, a+416, 128032, 5306640)
	b = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	aw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(b, uint32(a)+2248)) = aw
	ax = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(b, uint32(a)+2240)) = ax
	p = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1744)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+1752)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = p
	eo = *(*int64)(unsafe.Add(b, uint32(a)+2272))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = eo
	ep = *(*int64)(unsafe.Add(b, uint32(a)+2280))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = ep
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = ax
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = aw
	eq = *(*int64)(unsafe.Add(b, uint32(a)+2000))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = eq
	er = *(*int64)(unsafe.Add(b, uint32(a)+2008))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = er
	Fn9876(m, a+1984, a+400, a+384, a+368, a+352)
	b = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	e = aR
	goto b
p:
	as = *(*int64)(unsafe.Add(b, uint32(a)+2280))
	*(*int64)(unsafe.Add(b, uint32(a)+2024)) = as
	at = *(*int64)(unsafe.Add(b, uint32(a)+2272))
	*(*int64)(unsafe.Add(b, uint32(a)+2016)) = at
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = at
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = as
	Fn10157(m, a+1968, a+880, 97168, 6284832)
	b = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	eb = *(*int64)(unsafe.Add(b, uint32(a)+2008))
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = eb
	ec = *(*int64)(unsafe.Add(b, uint32(a)+2000))
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = ec
	Fn10157(m, a+1952, a+864, 3152, 6284904)
	b = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	ed = *(*int64)(unsafe.Add(b, uint32(a)+1968))
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = ed
	ee = *(*int64)(unsafe.Add(b, uint32(a)+1976))
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = ee
	ef = *(*int64)(unsafe.Add(b, uint32(a)+2272))
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = ef
	eg = *(*int64)(unsafe.Add(b, uint32(a)+2280))
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = eg
	eh = *(*int64)(unsafe.Add(b, uint32(a)+1952))
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = eh
	ei = *(*int64)(unsafe.Add(b, uint32(a)+1960))
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = ei
	Fn9870(m, a+4448, a+848, a+832, a+816)
	b = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	ej = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(b, uint32(a)+2264)) = ej
	ek = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(b, uint32(a)+2256)) = ek
	goto s
g:
	aq = *(*int64)(unsafe.Add(b, uint32(a)+2280))
	*(*int64)(unsafe.Add(b, uint32(a)+2232)) = aq
	ar = *(*int64)(unsafe.Add(b, uint32(a)+2272))
	*(*int64)(unsafe.Add(b, uint32(a)+2224)) = ar
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = ar
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = aq
	Fn10157(m, a+2208, a+768, 97168, 5305992)
	b = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	dZ = *(*int64)(unsafe.Add(b, uint32(a)+2216))
	*(*int64)(unsafe.Add(b, uint32(a)+2200)) = dZ
	d0 = *(*int64)(unsafe.Add(b, uint32(a)+2208))
	*(*int64)(unsafe.Add(b, uint32(a)+2192)) = d0
	d1 = *(*int64)(unsafe.Add(b, uint32(a)+2000))
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = d1
	d2 = *(*int64)(unsafe.Add(b, uint32(a)+2008))
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = d2
	Fn10157(m, a+2128, a+752, 3152, 5306064)
	b = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	d3 = *(*int64)(unsafe.Add(b, uint32(a)+2208))
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = d3
	d4 = *(*int64)(unsafe.Add(b, uint32(a)+2216))
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = d4
	d5 = *(*int64)(unsafe.Add(b, uint32(a)+2272))
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = d5
	d6 = *(*int64)(unsafe.Add(b, uint32(a)+2280))
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = d6
	d7 = *(*int64)(unsafe.Add(b, uint32(a)+2128))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = d7
	d8 = *(*int64)(unsafe.Add(b, uint32(a)+2136))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = d8
	Fn9870(m, a+4448, a+736, a+720, a+704)
	b = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	d9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(b, uint32(a)+2248)) = d9
	ea = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(b, uint32(a)+2240)) = ea
	goto r
q:
	if ap == 0 {
		goto h
	}
	dX = *(*int64)(unsafe.Add(b, uint32(a)+1800))
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = dX
	dY = *(*int64)(unsafe.Add(b, uint32(a)+1792))
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = dY
	bC = Fn10003(m, a+784)
	b = m.M
	if bC == 0 {
		goto h
	}
	goto g
i:
	eC = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = eC
	eD = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = eD
	Fn10157(m, a+4448, a+624, 694672, 5306208)
	b = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	eE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(b, uint32(a)+2248)) = eE
	eF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(b, uint32(a)+2240)) = eF
	eG = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = eG
	eH = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = eH
	Fn10157(m, a+4448, a+608, 594416, 5306280)
	b = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	aB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(b, uint32(a)+2232)) = aB
	aC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(b, uint32(a)+2224)) = aC
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = aC
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = aB
	Fn10157(m, a+4448, a+592, 183536, 5306352)
	b = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	aD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(b, uint32(a)+2216)) = aD
	aE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(b, uint32(a)+2208)) = aE
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = aE
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = aD
	Fn10157(m, a+4448, a+576, 111736, 5306424)
	b = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	aF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(b, uint32(a)+2200)) = aF
	aG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(b, uint32(a)+2192)) = aG
	eI = *(*int64)(unsafe.Add(b, uint32(a)+2240))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = eI
	eJ = *(*int64)(unsafe.Add(b, uint32(a)+2248))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = eJ
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = aG
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = aF
	Fn9886(m, a+1776, a+560, a+544)
	b = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	aH = *(*int64)(unsafe.Add(b, uint32(a)+1784))
	if 1 < uint64(aH+-1) {
		goto B
	}
	aU = *(*float64)(unsafe.Add(b, uint32(a)+1776))
	aV = float64(0)
	if base.F64_gt(aU, aV)|base.F64_lt(aU, aV) != 1 {
		goto c
	}
	e = d
	goto b
t:
	if aA == 0 {
		e = d
		goto b
	}
	eA = *(*int64)(unsafe.Add(b, uint32(a)+2264))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = eA
	eB = *(*int64)(unsafe.Add(b, uint32(a)+2256))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = eB
	bO = Fn10003(m, a+640)
	b = m.M
	if bO == 0 {
		e = d
		goto b
	}
	goto i
c:
	*(*int64)(unsafe.Add(b, uint32(a)+2248)) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+2240)) = d
	eM = int64(*(*uint8)(unsafe.Add(b, uint32(i)+uint32(_consts[68]))))
	*(*int64)(unsafe.Add(b, uint32(a)+2232)) = eM
	fd = *(*float64)(unsafe.Add(b, uint32(i)+uint32(_consts[69])))
	*(*float64)(unsafe.Add(b, uint32(a)+2224)) = fd
	eN = *(*int64)(unsafe.Add(b, uint32(a)+1984))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = eN
	eO = *(*int64)(unsafe.Add(b, uint32(a)+1992))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = eO
	Fn10157(m, a+4448, a+512, 128032, 5306496)
	b = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	aI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(b, uint32(a)+2216)) = aI
	aJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(b, uint32(a)+2208)) = aJ
	q = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1760)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+1768)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = q
	eP = *(*int64)(unsafe.Add(b, uint32(a)+2224))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = eP
	eQ = *(*int64)(unsafe.Add(b, uint32(a)+2232))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = eQ
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = aI
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = aJ
	eR = *(*int64)(unsafe.Add(b, uint32(a)+1992))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = eR
	eS = *(*int64)(unsafe.Add(b, uint32(a)+1984))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = eS
	Fn9876(m, a+4448, a+496, a+480, a+464, a+448)
	b = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	eT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(b, uint32(a)+1992)) = eT
	eU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(b, uint32(a)+1984)) = eU
	e = d
	goto b
B:
	if aH == 0 {
		goto c
	}
	eK = *(*int64)(unsafe.Add(b, uint32(a)+1784))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = eK
	eL = *(*int64)(unsafe.Add(b, uint32(a)+1776))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = eL
	bU = Fn10003(m, a+528)
	b = m.M
	if bU != 0 {
		e = d
		goto b
	}
	goto c
	goto c
}
func Fn6865(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var r, a1, b, h, J, i, j, s, K, a2, a3, a4, C, a5, L, a6 int32
	var a7, a8, a9, ba, N, bb, bc, l, o, bd, be, bf, bg, O, P, bh int32
	var bi, Q, D, E, p, R, bj, bk, S, bl, T, bm, U, V, c, e int32
	var f, W, bn, bo, bp, bq, br, bs, bt, bu, bv, bw, bx, by, bz, bA int32
	var bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ int32
	var bR, bS, bT, X, Y, F, Z, aa, bU, G, bV, bW, bX, bY, bZ, b0 int32
	var k, b1, n, b2, ab, ac, d, b3, ad, ae, af, ag, b4, b5, ah, ai float64
	var aj, ak, b6, al, am, b7, an, ao, ap, aq, b8, b9, ca float64
	var g, ar, as, cb, cc, q, cd, ce, cf, cg, ch, t, u, at, au, ci int64
	var cj, ck, cl, av, aw, cm, cn, co, cp, cq, cr, ax, ay, cs, ct, az int64
	var cu, cv, cw, cx, aA, cy, aB, aC, cz, cA, aD, cB, cC, cD, cE, aE int64
	var aF, cF, cG, aG, aH, aI, aJ, aK, aL, cH, cI, cJ, aM, aN, v, cK int64
	var cL, cM, cN, cO, cP, cQ, cR, aO, cS, cT, cU, cV, cW, cX, aP, cY int64
	var cZ, c0, c1, aQ, c2, w, c3, c4, c5, c6, c7, c8, c9, da, db, dc int64
	var dd, de, df, dg, dh, di, dj, dk, dl, dm, dn, H, I, x, do, dp int64
	var dq, dr, aR, ds, dt, aS, du, dv, dw, dx, dy, dz, aT, dA, y, dB int64
	var dC, dD, dE, dF, dG, dH, dI, dJ, dK, dL, dM, dN, dO, aU, dP, dQ int64
	var dR, dS, dT, dU, aV, dV, z, dW, dX, dY, dZ, d0, d1, d2, d3, d4 int64
	var d5, aW, d6, d7, aX, d8, d9, ea, eb, ec, aY, aZ, A, ed, ee, ef int64
	var eg, eh, ei, a0, ej, B, ek, el, em, en, eo, ep, eq, er, es, et int64
	var eu, ev, ew, ex, ey int64
	_, _, _, _, _ = bg, bi, bj, by, bZ
	r = 0
	a1 = m.G0
	b = a1 - 4000
	m.G0 = b
	h = b + 1896
	J = -1
	i = r
	j = r
	k = float64(0)
	s = r
	K = r
t:
	if J == 1 {
		c = i
		e = j
		d = k
		f = s
		W = K
		goto j
	}
	if 33030144 <= uint32(b+1920) {
		goto k
	}
	a2 = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(a2-(b+1920)) < 131073 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3980)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3976)) = j
	*(*float64)(unsafe.Add(a, uint32(b)+3984)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3996)) = s
	Fn8678(m, b+1920)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
k:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = g
	ar = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = ar
	as = 4676634170280116224
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+3976)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+3980)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+3984)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3996)) = s
	cb = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = ar
	Fn9888(m, b+1904, b+1208, b+1192)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = q
	cd = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	C = base.I32_wrap_i64(cd)
	if uint32(C+-80) < 12 {
		u = q
		goto d
	}
	if C == 72 {
		u = q
		goto d
	}
	if C == 195 {
		u = q
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3980)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3976)) = j
	*(*float64)(unsafe.Add(a, uint32(b)+3984)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3996)) = h
	ce = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = cf
	Fn9115(m, b+1888, b+1176)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3980)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3976)) = j
	*(*float64)(unsafe.Add(a, uint32(b)+3984)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3996)) = h
	cg = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = ch
	Fn10116(m, b+1160)
	a = m.M
	b1 = *(*float64)(unsafe.Add(a, uint32(b)+1888))
	L = base.I32_trunc_sat_f64_u(b1)
	t = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	a6 = base.B2i32(t&4294967295 != 0)
	if t&4294967295 != 0 {
		goto l
	}
	if L != 0 {
		goto l
	}
	u = t
d:
	at = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = at
	au = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+3976)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+3980)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+3984)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3996)) = h
	ci = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = cj
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = at
	Fn9878(m, b+1856, b+1112, b+1096)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	ck = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = cl
	av = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = av
	aw = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+3976)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+3980)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+3984)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3996)) = h
	cm = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = av
	Fn9878(m, b+1600, b+1080, b+1064)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	co = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = cp
	N = 0
	az = u
u:
	cu = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = cv
	if az != 0 {
		goto v
	}
	if N == 0 {
		goto w
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b)+3980)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+3976)) = j
	*(*float64)(unsafe.Add(a, uint32(b)+3984)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3996)) = h
	Fn10117(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+3976)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+3980)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+3984)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3996)) = h
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = cx
	Fn9116(m, b+1568, b+1048)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
w:
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = 37
	n = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+1888)) = n
	bc = *(*int32)(unsafe.Add(a, _consts[0]))
	l = bc + l1
	aA = int64(*(*uint8)(unsafe.Add(a, uint32(l)+80)))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = aA
	b2 = *(*float64)(unsafe.Add(a, uint32(l)+72))
	*(*float64)(unsafe.Add(a, uint32(b)+1856)) = b2
	*(*int32)(unsafe.Add(a, uint32(b)+3996)) = h
	o = b + 1864
	*(*int32)(unsafe.Add(a, uint32(b)+3976)) = o
	*(*float64)(unsafe.Add(a, uint32(b)+3984)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+3980)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = aA
	cy = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = cy
	Fn10157(m, b+1552, b+1032, 488928, 4377768)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	aB = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+3976)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+3980)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+3984)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+3996)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = aC
	cz = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = cA
	Fn9878(m, b+1808, b+1016, b+1000)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	aD = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	if 1 < uint64(aD+-1) {
		goto x
	}
	ab = *(*float64)(unsafe.Add(a, uint32(b)+1808))
	ac = float64(0)
	if base.F64_gt(ab, ac)|base.F64_lt(ab, ac) != 1 {
		goto e
	}
y:
	bg = 0
	O = *(*int32)(unsafe.Add(a, _consts[70]))
	P = O + 1
	*(*int32)(unsafe.Add(a, _consts[70])) = P
	bh = *(*int32)(unsafe.Add(a, _consts[71]))
	if O < bh {
		T = P
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3980)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+3976)) = o
	*(*float64)(unsafe.Add(a, uint32(b)+3984)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+3996)) = h
	bi = 0
	Q = *(*int32)(unsafe.Add(a, _consts[70]))
	D = *(*int32)(unsafe.Add(a, _consts[71]))
	if Q <= D {
		R = D
		goto z
	}
	E = D
A:
	if E != 0 {
		goto B
	}
	p = 8
C:
	if p < Q {
		E = p
		goto A
	}
	*(*int32)(unsafe.Add(a, _consts[71])) = p
	R = p
z:
	bj = 0
	bk = *(*int32)(unsafe.Add(a, _consts[72]))
	S = Fn8674(m, bk, R*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[72])) = S
	if S != 0 {
		goto D
	}
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	m.G0 = b + 4000
	return
E:
	ex = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ey
	bZ = 0
	b0 = *(*int32)(unsafe.Add(a, _consts[70]))
	*(*int32)(unsafe.Add(a, _consts[70])) = b0 + -1
	goto f
b:
	goto E
a:
	bT = int32(m.ExcTag)
	ew = int64(m.ExcVals[0])
	m.ExcPending = 0
	if bT == 0 {
		goto F
	}
	m.ExcPending = 1
G:
	return
j:
	if W != 0 {
		goto b
	}
	aE = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = aE
	aF = 4663697316467703808
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+3976)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3980)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+3984)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3996)) = f
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = cG
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = aE
	Fn9888(m, b+1536, b+968, b+952)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	aG = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = aH
	aI = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = aI
	aJ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+3976)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3980)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+3984)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3996)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = aI
	Fn9878(m, b+1504, b+936, b+920)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	aK = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+3976)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3980)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+3984)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3996)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = aL
	Fn9919(m, b+1792, b+904)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(f))) = 37
	*(*int32)(unsafe.Add(a, uint32(b)+3980)) = c
	cH = int64(*(*uint8)(unsafe.Add(a, uint32(c)+144)))
	*(*int64)(unsafe.Add(a, uint32(e))) = cH
	*(*float64)(unsafe.Add(a, uint32(b)+1888)) = d
	b3 = *(*float64)(unsafe.Add(a, uint32(c)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+1856)) = b3
	*(*int32)(unsafe.Add(a, uint32(b)+3976)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3996)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+3984)) = d
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = cJ
	Fn10157(m, b+1472, b+888, 489544, 4377840)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = aN
	v = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+3976)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3980)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+3984)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3996)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = v
	cK = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = cN
	Fn9876(m, b+1776, b+872, b+856, b+840, b+824)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3980)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3976)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+3984)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3996)) = f
	cO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = cR
	Fn9878(m, b+1440, b+808, b+792)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	aO = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	if 1 < uint64(aO+-1) {
		goto H
	}
	ad = *(*float64)(unsafe.Add(a, uint32(b)+1440))
	ae = float64(0)
	if base.F64_gt(ad, ae)|base.F64_lt(ad, ae) != 1 {
		goto g
	}
I:
	*(*int32)(unsafe.Add(a, uint32(b)+3980)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3976)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+3984)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3996)) = f
	dh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = dk
	Fn9878(m, b+1696, b+760, b+744)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(f))) = 37
	*(*int32)(unsafe.Add(a, uint32(b)+3980)) = c
	dl = int64(*(*uint8)(unsafe.Add(a, uint32(c)+144)))
	*(*int64)(unsafe.Add(a, uint32(e))) = dl
	*(*float64)(unsafe.Add(a, uint32(b)+1888)) = d
	b5 = *(*float64)(unsafe.Add(a, uint32(c)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+1856)) = b5
	*(*int32)(unsafe.Add(a, uint32(b)+3976)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3996)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+3984)) = d
	dm = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = dn
	Fn10157(m, b+1376, b+728, 489544, 4377984)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = H
	x = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+3976)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3980)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+3984)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3996)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = x
	do = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = dr
	Fn9876(m, b+1680, b+712, b+696, b+680, b+664)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	aR = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	if 1 < uint64(aR+-1) {
		goto J
	}
	ah = *(*float64)(unsafe.Add(a, uint32(b)+1680))
	ai = float64(0)
	if base.F64_gt(ah, ai)|base.F64_lt(ah, ai) == 1 {
		goto n
	}
c:
	aU = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	if 1 < uint64(aU+-1) {
		goto K
	}
	al = *(*float64)(unsafe.Add(a, uint32(b)+1680))
	am = float64(0)
	if base.F64_gt(al, am)|base.F64_lt(al, am) == 1 {
		goto o
	}
p:
	aW = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	if 1 < uint64(aW+-1) {
		goto L
	}
	an = *(*float64)(unsafe.Add(a, uint32(b)+1680))
	ao = float64(0)
	if base.F64_gt(an, ao)|base.F64_lt(an, ao) != 1 {
		goto h
	}
	goto b
l:
	*(*int32)(unsafe.Add(a, uint32(b)+3976)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+3980)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+3984)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3996)) = h
	cq = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = cr
	Fn9207(m, b+1632, b+1144)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	ax = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+3976)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+3980)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+3984)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3996)) = h
	cs = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = ct
	Fn9207(m, b+1824, b+1128)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	N = a6&base.B2i32(L == 0) ^ 1
	az = t
	goto u
e:
	cD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cE
	goto f
x:
	if aD == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3980)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+3976)) = o
	*(*float64)(unsafe.Add(a, uint32(b)+3984)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+3996)) = h
	cB = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = cC
	bf = Fn10003(m, b+984)
	a = m.M
	if bf != 0 {
		goto y
	}
	goto e
m:
	bm = *(*int32)(unsafe.Add(a, _consts[72]))
	U = bm + T*164 + -164
	V = b + 1228
	if V == 0 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(U))) = V
	c = l
	e = o
	d = n
	f = h
	W = 0
	goto j
D:
	bl = *(*int32)(unsafe.Add(a, _consts[70]))
	T = bl
	goto m
B:
	p = E << 1
	goto C
M:
	base.Wasm_trap_unreachable()
	for {
	}
g:
	cU = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = cX
	aP = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	if 1 < uint64(aP+-1) {
		goto N
	}
	af = *(*float64)(unsafe.Add(a, uint32(b)+1776))
	ag = float64(0)
	if base.F64_gt(af, ag)|base.F64_lt(af, ag) == 1 {
		goto q
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b)+3976)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+3984)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3996)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+3980)) = c
	aQ = int64(*(*uint8)(unsafe.Add(a, uint32(c)+144)))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = aQ
	b4 = *(*float64)(unsafe.Add(a, uint32(c)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+1744)) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aQ
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c2
	Fn10157(m, b+1728, b+104, 489584, 4377912)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	w = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+3976)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3980)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+3984)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3996)) = f
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c4
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = w
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c6
	Fn9870(m, b+1424, b+88, b+72, b+56)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = c8
O:
	*(*int32)(unsafe.Add(a, uint32(b)+3976)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3980)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+3984)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3996)) = f
	c9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = de
	Fn9873(m, b+1392, b+40, b+24, b+8)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	df = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dg
	by = 0
	bz = *(*int32)(unsafe.Add(a, _consts[70]))
	*(*int32)(unsafe.Add(a, _consts[70])) = bz + -1
	goto f
H:
	if aO == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3980)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3976)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+3984)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3996)) = f
	cS = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = cT
	bt = Fn10003(m, b+776)
	a = m.M
	if bt != 0 {
		goto I
	}
	goto g
q:
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = c1
	goto O
N:
	if aP == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3980)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3976)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+3984)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3996)) = f
	cY = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cZ
	bu = Fn10003(m, b+120)
	a = m.M
	if bu == 0 {
		goto r
	}
	goto q
n:
	aS = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	if 1 < uint64(aS+-1) {
		goto P
	}
	aj = *(*float64)(unsafe.Add(a, uint32(b)+1776))
	ak = float64(0)
	if base.F64_gt(aj, ak)|base.F64_lt(aj, ak) != 1 {
		goto c
	}
Q:
	dw = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = dx
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1824)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3976)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+3984)) = d
	dy = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = dz
	*(*int32)(unsafe.Add(a, uint32(b)+3980)) = c
	aT = int64(*(*uint8)(unsafe.Add(a, uint32(c)+144)))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = aT
	b6 = *(*float64)(unsafe.Add(a, uint32(c)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+1760)) = b6
	*(*int32)(unsafe.Add(a, uint32(b)+3996)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = aT
	dA = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = dA
	Fn10157(m, b+1744, b+616, 489520, 4378056)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	y = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+3976)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3980)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+3984)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3996)) = f
	dB = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = dC
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = y
	dD = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = dI
	Fn9933(m, b+1712, b+600, b+584, b+568, b+552, b+536)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3976)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3980)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+3984)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3996)) = f
	dJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = dO
	Fn9873(m, b+1328, b+520, b+504, b+488)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	goto b
J:
	if aR == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3980)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3976)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+3984)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3996)) = f
	ds = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = dt
	bD = Fn10003(m, b+648)
	a = m.M
	if bD == 0 {
		goto c
	}
	goto n
P:
	if aS == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3980)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3976)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+3984)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3996)) = f
	du = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = dv
	bE = Fn10003(m, b+632)
	a = m.M
	if bE == 0 {
		goto c
	}
	goto Q
o:
	dR = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = dS
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1824)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3976)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+3984)) = d
	dT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = dU
	*(*int32)(unsafe.Add(a, uint32(b)+3980)) = c
	aV = int64(*(*uint8)(unsafe.Add(a, uint32(c)+144)))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = aV
	b7 = *(*float64)(unsafe.Add(a, uint32(c)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+1760)) = b7
	*(*int32)(unsafe.Add(a, uint32(b)+3996)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aV
	dV = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = dV
	Fn10157(m, b+1744, b+456, 489584, 4378128)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+3976)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3980)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+3984)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3996)) = f
	dW = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = dX
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = z
	dY = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = dZ
	Fn9870(m, b+1712, b+440, b+424, b+408)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3976)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3980)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+3984)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3996)) = f
	d0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = d5
	Fn9873(m, b+1296, b+392, b+376, b+360)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	goto b
K:
	if aU == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3980)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3976)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+3984)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3996)) = f
	dP = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = dQ
	bI = Fn10003(m, b+472)
	a = m.M
	if bI == 0 {
		goto p
	}
	goto o
h:
	aX = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	if 1 < uint64(aX+-1) {
		goto R
	}
	ap = *(*float64)(unsafe.Add(a, uint32(b)+1776))
	aq = float64(0)
	if base.F64_gt(ap, aq)|base.F64_lt(ap, aq) != 1 {
		goto i
	}
	goto b
L:
	if aW == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3980)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3976)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+3984)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3996)) = f
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = d7
	bM = Fn10003(m, b+344)
	a = m.M
	if bM != 0 {
		goto b
	}
	goto h
i:
	*(*int64)(unsafe.Add(a, uint32(f))) = 37
	*(*int32)(unsafe.Add(a, uint32(b)+3980)) = c
	ea = int64(*(*uint8)(unsafe.Add(a, uint32(c)+144)))
	*(*int64)(unsafe.Add(a, uint32(e))) = ea
	*(*float64)(unsafe.Add(a, uint32(b)+1888)) = d
	b8 = *(*float64)(unsafe.Add(a, uint32(c)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+1856)) = b8
	*(*int32)(unsafe.Add(a, uint32(b)+3976)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3996)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+3984)) = d
	eb = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ec
	Fn10157(m, b+1280, b+312, 489584, 4378200)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	aY = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = aZ
	A = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+3976)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3980)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+3984)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3996)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = A
	ed = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ee
	Fn9870(m, b+1664, b+296, b+280, b+264)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	ef = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = eg
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1824)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3976)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+3984)) = d
	eh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = ei
	*(*int32)(unsafe.Add(a, uint32(b)+3980)) = c
	a0 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+144)))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = a0
	b9 = *(*float64)(unsafe.Add(a, uint32(c)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+1760)) = b9
	*(*int32)(unsafe.Add(a, uint32(b)+3996)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = a0
	ej = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ej
	Fn10157(m, b+1744, b+248, 489568, 4378272)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	B = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+3976)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3980)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+3984)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3996)) = f
	ek = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = el
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = B
	em = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = em
	en = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ep
	Fn9876(m, b+1712, b+232, b+216, b+200, b+184)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3976)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3980)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+3984)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3996)) = f
	eq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = er
	es = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = es
	et = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ev
	Fn9873(m, b+1232, b+168, b+152, b+136)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	goto b
R:
	if aX == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+3980)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3976)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+3984)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3996)) = f
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = d9
	bN = Fn10003(m, b+328)
	a = m.M
	if bN != 0 {
		goto b
	}
	goto i
F:
	X = int32(ew)
	m.G0 = b
	Y = *(*int32)(unsafe.Add(a, uint32(X+4)))
	F = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = b + 1228
	aa = *(*int32)(unsafe.Add(a, uint32(F)+4))
	if aa == 0 {
		goto s
	}
	if Z == 0 {
		goto s
	}
	bU = *(*int32)(unsafe.Add(a, uint32(F)))
	if bU == Z {
		goto S
	}
	G = 0
T:
	if G != 0 {
		bV = *(*int32)(unsafe.Add(a, uint32(b)+3996))
		ca = *(*float64)(unsafe.Add(a, uint32(b)+3984))
		bW = *(*int32)(unsafe.Add(a, uint32(b)+3980))
		bX = *(*int32)(unsafe.Add(a, uint32(b)+3976))
		J = G
		i = bW
		j = bX
		k = ca
		s = bV
		K = Y
		goto t
	}
	Fn66(m, F, Y)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto G
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	base.Wasm_trap_unreachable()
	for {
	}
S:
	G = aa
	goto T
}
func Fn7904(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.M
	var aY, a, aZ, a0, d, C, a1, a2, a3, a4, D, a5, a6, a7, a8, n int32
	var a9, ba, E, e, bb, bc, F, bd, be, G, f, bf, bg, H, bh, bi int32
	var bj, o, bk, bl, bm, I, bn, J, bo, K, bp, L, bq, br, bs, bt int32
	var bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE, bF, p, bG, bH, bI int32
	var N, bJ, O, bK, P, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV int32
	var bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7 int32
	var c, Q, b8, b9, ca, cb, cc, cd, ce, R, S, cf, cg, ch, ci, cj int64
	var ck, cl, cm, cn, co, T, U, cp, cq, cr, cs, ct, cu, cv, cw, cx int64
	var cy, V, W, cz, cA, cB, X, cC, cD, cE, cF, cG, Y, cH, cI, cJ int64
	var cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX, Z, aa int64
	var cY, cZ, h, c0, ab, ac, q, r, c1, c2, c3, c4, c5, c6, i, c7 int64
	var c8, c9, da, db, dc, dd, de, df, dg, ad, dh, di, ae, af, s, t int64
	var dj, dk, dl, dm, dn, do, ag, ah, ai, dp, dq, dr, ds, dt, j, du int64
	var dv, dw, dx, dy, dz, dA, dB, aj, dC, dD, dE, ak, al, u, v, am int64
	var an, dF, dG, dH, dI, ao, ap, dJ, dK, dL, dM, dN, dO, dP, dQ, aq int64
	var ar, as, at, au, av, dR, dS, g, aw, ax, ay, w, x, dT, dU, dV int64
	var dW, dX, dY, k, dZ, d0, d1, d2, d3, d4, d5, d6, d7, d8, az, d9 int64
	var ea, aA, aB, y, z, eb, ec, ed, ee, ef, eg, aC, aD, aE, eh, ei int64
	var ej, ek, el, em, en, l, eo, ep, eq, er, es, et, eu, ev, aF, ew int64
	var ex, ey, aG, aH, A, B, aI, aJ, ez, eA, eB, eC, aK, aL, eD, eE int64
	var eF, eG, eH, eI, eJ, eK, eL, eM, aM, aN, eN, eO, eP, eQ, eR, eS int64
	var eT, eU, aO, aP, eV, eW, aQ, aR, eX, eY int64
	var eZ, e0, e1, e2, e3, e4, e5, aS, aT, e6, aU, e7, aV, aW, e8, aX float64
	var e9, fa, fb, fc float64
	aY = m.G0
	a = aY - 4112
	m.G0 = a
	if 33030144 <= uint32(a+2064) {
		goto e
	}
	aZ = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(aZ-(a+2064)) < 131073 {
		goto e
	}
	Fn8678(m, a+2064)
	b = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
e:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2040)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2032)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1960)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1952)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1944)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1936)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1928)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1920)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1912)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1904)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1896)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1888)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1880)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1872)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1864)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1856)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1848)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1840)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1832)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1824)) = c
	*(*float64)(unsafe.Add(b, uint32(a)+2048)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(b, uint32(a)+2056)) = 37
	d = *(*int32)(unsafe.Add(b, _consts[0]))
	C = d + l1
	Q = int64(*(*uint8)(unsafe.Add(b, uint32(C)+1120)))
	eZ = *(*float64)(unsafe.Add(b, uint32(C)+1112))
	*(*float64)(unsafe.Add(b, uint32(a)+2032)) = eZ
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+2040)) = Q
	b8 = *(*int64)(unsafe.Add(b, uint32(a)+2032))
	*(*int64)(unsafe.Add(b, uint32(a)+1520)) = b8
	Fn10157(m, a+2016, a+1520, 487464, 5325792)
	b = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	b9 = *(*int64)(unsafe.Add(b, uint32(a)+2024))
	*(*int64)(unsafe.Add(b, uint32(a)+2008)) = b9
	ca = *(*int64)(unsafe.Add(b, uint32(a)+2016))
	*(*int64)(unsafe.Add(b, uint32(a)+2000)) = ca
	cb = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+1504)) = cb
	cc = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = cc
	Fn10157(m, a+1984, a+1504, 183536, 5325864)
	b = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	cd = *(*int64)(unsafe.Add(b, uint32(a)+1992))
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = cd
	ce = *(*int64)(unsafe.Add(b, uint32(a)+1984))
	*(*int64)(unsafe.Add(b, uint32(a)+1488)) = ce
	Fn10157(m, a+1968, a+1488, 368, 5325936)
	b = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	R = *(*int64)(unsafe.Add(b, uint32(a)+1976))
	if R == 0 {
		goto t
	}
	if R != 7 {
		goto f
	}
	e0 = *(*float64)(unsafe.Add(b, uint32(a)+1968))
	if base.I32_trunc_sat_f64_u(e0) != 0 {
		goto f
	}
t:
	S = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1960)) = S
	*(*int64)(unsafe.Add(b, uint32(a)+1952)) = S
u:
	cj = *(*int64)(unsafe.Add(b, uint32(a)+1960))
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = cj
	ck = *(*int64)(unsafe.Add(b, uint32(a)+1952))
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = ck
	D = Fn10129(m, a+1456, 469880, 5)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+1944)) = 2
	*(*float64)(unsafe.Add(b, uint32(a)+1936)) = base.F64_convert_i32_s(D)
	if D == 0 {
		goto v
	}
	cl = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = cl
	cm = *(*int64)(unsafe.Add(b, uint32(l5)))
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = cm
	Fn10157(m, a+1920, a+1440, 183536, 5326080)
	b = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	cn = *(*int64)(unsafe.Add(b, uint32(a)+1928))
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = cn
	co = *(*int64)(unsafe.Add(b, uint32(a)+1920))
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = co
	Fn10157(m, a+1904, a+1424, 368, 5326152)
	b = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(b, uint32(a)+1912))
	if T == 0 {
		goto w
	}
	if T != 7 {
		goto g
	}
	e1 = *(*float64)(unsafe.Add(b, uint32(a)+1904))
	if base.I32_trunc_sat_f64_u(e1) != 0 {
		goto g
	}
w:
	U = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1896)) = U
	*(*int64)(unsafe.Add(b, uint32(a)+1888)) = U
x:
	ct = *(*int64)(unsafe.Add(b, uint32(a)+1896))
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = ct
	cu = *(*int64)(unsafe.Add(b, uint32(a)+1888))
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = cu
	a8 = Fn10129(m, a+1392, 469880, 5)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+1944)) = 2
	*(*float64)(unsafe.Add(b, uint32(a)+1936)) = base.F64_convert_i32_s(a8)
v:
	cv = *(*int64)(unsafe.Add(b, uint32(a)+1944))
	*(*int64)(unsafe.Add(b, uint32(a)+1928)) = cv
	cw = *(*int64)(unsafe.Add(b, uint32(a)+1936))
	*(*int64)(unsafe.Add(b, uint32(a)+1920)) = cw
	n = Fn10106(m, 0, 2)
	b = m.M
	cx = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = cx
	cy = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = cy
	Fn10157(m, a+1808, a+1376, 183536, 5326296)
	b = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	V = *(*int64)(unsafe.Add(b, uint32(a)+1816))
	*(*int64)(unsafe.Add(b, uint32(a)+1912)) = V
	W = *(*int64)(unsafe.Add(b, uint32(a)+1808))
	*(*int64)(unsafe.Add(b, uint32(a)+1904)) = W
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = W
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = V
	Fn10157(m, a+1888, a+1360, 128032, 5326368)
	b = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	cz = *(*int64)(unsafe.Add(b, uint32(a)+1896))
	*(*int64)(unsafe.Add(b, uint32(a)+1880)) = cz
	cA = *(*int64)(unsafe.Add(b, uint32(a)+1888))
	*(*int64)(unsafe.Add(b, uint32(a)+1872)) = cA
	E = 3
	Fn9120(m, a+1856, E)
	b = m.M
	e2 = *(*float64)(unsafe.Add(b, uint32(a)+1856))
	e = d + base.I32_trunc_sat_f64_u(e2)
	bb = 195
	*(*uint8)(unsafe.Add(b, uint32(e)+16)) = uint8(bb)
	*(*int64)(unsafe.Add(b, uint32(e)+24)) = 4688354277037441024
	e3 = *(*float64)(unsafe.Add(b, uint32(a)+1872))
	*(*float64)(unsafe.Add(b, uint32(e)+32)) = e3
	cB = *(*int64)(unsafe.Add(b, uint32(a)+1880))
	*(*uint8)(unsafe.Add(b, uint32(e)+17)) = uint8(cB)
	bc = 7
	*(*uint8)(unsafe.Add(b, uint32(e)+18)) = uint8(bc)
	*(*int64)(unsafe.Add(b, uint32(e)+40)) = 0
	*(*uint16)(unsafe.Add(b, uint32(e))) = uint16(E)
	F = *(*int32)(unsafe.Add(b, uint32(d)+uint32(_consts[73])))
	if F != 0 {
		goto y
	}
	bd = Fn10115(m, 699200)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+1792)) = base.F64_convert_i32_u(bd)
	X = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1800)) = X
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = X
	cC = *(*int64)(unsafe.Add(b, uint32(a)+1856))
	*(*int64)(unsafe.Add(b, uint32(a)+1344)) = cC
	cD = *(*int64)(unsafe.Add(b, uint32(a)+1864))
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = cD
	cE = *(*int64)(unsafe.Add(b, uint32(a)+1792))
	*(*int64)(unsafe.Add(b, uint32(a)+1328)) = cE
	Fn9394(m, a+1808, a+1344, 2460480, a+1328)
	b = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
z:
	cF = *(*int64)(unsafe.Add(b, uint32(a)+1864))
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = cF
	cG = *(*int64)(unsafe.Add(b, uint32(a)+1856))
	*(*int64)(unsafe.Add(b, uint32(a)+1312)) = cG
	Fn10112(m, n, 0, a+1312)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(d+n))) = 1
	G = 3
	Fn9120(m, a+1840, G)
	b = m.M
	e4 = *(*float64)(unsafe.Add(b, uint32(a)+1840))
	f = d + base.I32_trunc_sat_f64_u(e4)
	bf = 195
	*(*uint8)(unsafe.Add(b, uint32(f)+16)) = uint8(bf)
	bg = 18439
	*(*uint16)(unsafe.Add(b, uint32(f)+17)) = uint16(bg)
	*(*int64)(unsafe.Add(b, uint32(f)+24)) = 4694252813323075584
	*(*int64)(unsafe.Add(b, uint32(f)+32)) = 0
	*(*float64)(unsafe.Add(b, uint32(f)+40)) = base.F64_convert_i32_u(n)
	*(*uint16)(unsafe.Add(b, uint32(f))) = uint16(G)
	H = *(*int32)(unsafe.Add(b, uint32(d)+uint32(_consts[74])))
	if H != 0 {
		goto A
	}
	bh = Fn10115(m, 699240)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+1776)) = base.F64_convert_i32_u(bh)
	Y = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1784)) = Y
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = Y
	cH = *(*int64)(unsafe.Add(b, uint32(a)+1840))
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = cH
	cI = *(*int64)(unsafe.Add(b, uint32(a)+1848))
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = cI
	cJ = *(*int64)(unsafe.Add(b, uint32(a)+1776))
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = cJ
	Fn9394(m, a+1808, a+1296, 2460552, a+1280)
	b = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
B:
	cK = *(*int64)(unsafe.Add(b, uint32(a)+2000))
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = cK
	cL = *(*int64)(unsafe.Add(b, uint32(a)+2008))
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = cL
	cM = *(*int64)(unsafe.Add(b, uint32(a)+2032))
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = cM
	cN = *(*int64)(unsafe.Add(b, uint32(a)+2040))
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = cN
	cO = *(*int64)(unsafe.Add(b, uint32(a)+1936))
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = cO
	cP = *(*int64)(unsafe.Add(b, uint32(a)+1944))
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = cP
	cQ = *(*int64)(unsafe.Add(b, uint32(a)+1840))
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = cQ
	cR = *(*int64)(unsafe.Add(b, uint32(a)+1848))
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = cR
	Fn9876(m, a+1808, a+1264, a+1248, a+1232, a+1216)
	b = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	o = Fn10106(m, 0, 2)
	b = m.M
	cS = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = cS
	cT = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = cT
	Fn10157(m, a+2048, a+1200, 183536, 5326440)
	b = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	cU = *(*int64)(unsafe.Add(b, uint32(a)+2056))
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = cU
	cV = *(*int64)(unsafe.Add(b, uint32(a)+2048))
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = cV
	Fn10157(m, a+2032, a+1184, 368, 5326512)
	b = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	cW = *(*int64)(unsafe.Add(b, uint32(a)+2032))
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = cW
	cX = *(*int64)(unsafe.Add(b, uint32(a)+2040))
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = cX
	Fn10157(m, a+1808, a+1168, 3152, 5326584)
	b = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	Z = *(*int64)(unsafe.Add(b, uint32(a)+1816))
	*(*int64)(unsafe.Add(b, uint32(a)+2024)) = Z
	aa = *(*int64)(unsafe.Add(b, uint32(a)+1808))
	*(*int64)(unsafe.Add(b, uint32(a)+2016)) = aa
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = aa
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = Z
	Fn10112(m, o, 0, a+1152)
	b = m.M
	I = d + o
	*(*int32)(unsafe.Add(b, uint32(I))) = 1
	cY = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = cY
	cZ = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = cZ
	Fn10157(m, a+2000, a+1136, 430584, 5326656)
	b = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	h = *(*int64)(unsafe.Add(b, uint32(a)+2008))
	*(*int64)(unsafe.Add(b, uint32(a)+1992)) = h
	c0 = *(*int64)(unsafe.Add(b, uint32(a)+2000))
	*(*int64)(unsafe.Add(b, uint32(a)+1984)) = c0
	if h == 0 {
		goto h
	}
	e5 = *(*float64)(unsafe.Add(b, uint32(a)+1984))
	J = base.I32_trunc_sat_f64_u(e5)
	if h != 7 {
		goto C
	}
	if J == 0 {
		goto h
	}
C:
	bo = 0
	K = *(*int32)(unsafe.Add(b, _consts[26]))
	bp = Fn10113(m, K+7907, bo)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+1976)) = 6
	*(*float64)(unsafe.Add(b, uint32(a)+1968)) = base.F64_convert_i32_u(bp)
	L = base.I32_wrap_i64(h)
	if L == 81 {
		goto D
	}
	if L != 72 {
		goto E
	}
	bq = *(*int32)(unsafe.Add(b, uint32(d+J)+12))
	if bq == 0 {
		goto F
	}
	ab = *(*int64)(unsafe.Add(b, uint32(a)+2008))
	*(*int64)(unsafe.Add(b, uint32(a)+1928)) = ab
	ac = *(*int64)(unsafe.Add(b, uint32(a)+2000))
	*(*int64)(unsafe.Add(b, uint32(a)+1920)) = ac
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = ac
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = ab
	Fn10157(m, a+1808, a+976, 97256, 5326872)
	b = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(b, uint32(a)+1816))
	*(*int64)(unsafe.Add(b, uint32(a)+1912)) = q
	r = *(*int64)(unsafe.Add(b, uint32(a)+1808))
	*(*int64)(unsafe.Add(b, uint32(a)+1904)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+1888)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+1896)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = q
	c1 = *(*int64)(unsafe.Add(b, uint32(a)+2000))
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = c1
	c2 = *(*int64)(unsafe.Add(b, uint32(a)+2008))
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = c2
	c3 = *(*int64)(unsafe.Add(b, uint32(a)+1976))
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = c3
	c4 = *(*int64)(unsafe.Add(b, uint32(a)+1968))
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = c4
	Fn9870(m, a+1808, a+960, a+944, a+928)
	b = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	c5 = *(*int64)(unsafe.Add(b, uint32(a)+1816))
	*(*int64)(unsafe.Add(b, uint32(a)+1944)) = c5
	c6 = *(*int64)(unsafe.Add(b, uint32(a)+1808))
	*(*int64)(unsafe.Add(b, uint32(a)+1936)) = c6
G:
	dd = *(*int64)(unsafe.Add(b, uint32(a)+1944))
	*(*int64)(unsafe.Add(b, uint32(a)+1960)) = dd
	de = *(*int64)(unsafe.Add(b, uint32(a)+1936))
	*(*int64)(unsafe.Add(b, uint32(a)+1952)) = de
i:
	aU = base.F64_convert_i32_u(o)
	*(*float64)(unsafe.Add(b, uint32(a)+1712)) = aU
	aj = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1720)) = aj
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = aj
	dC = *(*int64)(unsafe.Add(b, uint32(a)+1952))
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = dC
	dD = *(*int64)(unsafe.Add(b, uint32(a)+1960))
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = dD
	dE = *(*int64)(unsafe.Add(b, uint32(a)+1712))
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = dE
	Fn9212(m, a+1808, a+800, a+784)
	b = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1944)) = 72
	*(*float64)(unsafe.Add(b, uint32(a)+1936)) = aU
	bC = *(*int32)(unsafe.Add(b, uint32(I)+12))
	if bC == 0 {
		goto H
	}
	ak = *(*int64)(unsafe.Add(b, uint32(a)+1944))
	*(*int64)(unsafe.Add(b, uint32(a)+1912)) = ak
	al = *(*int64)(unsafe.Add(b, uint32(a)+1936))
	*(*int64)(unsafe.Add(b, uint32(a)+1904)) = al
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = al
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = ak
	Fn10157(m, a+1808, a+768, 97264, 5327016)
	b = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(b, uint32(a)+1816))
	*(*int64)(unsafe.Add(b, uint32(a)+1896)) = u
	v = *(*int64)(unsafe.Add(b, uint32(a)+1808))
	*(*int64)(unsafe.Add(b, uint32(a)+1888)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+1872)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+1880)) = u
	am = 4682408805349195776
	*(*int64)(unsafe.Add(b, uint32(a)+1696)) = am
	an = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = an
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = an
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = am
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = u
	dF = *(*int64)(unsafe.Add(b, uint32(a)+1936))
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = dF
	dG = *(*int64)(unsafe.Add(b, uint32(a)+1944))
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = dG
	Fn9870(m, a+1808, a+752, a+736, a+720)
	b = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	dH = *(*int64)(unsafe.Add(b, uint32(a)+1816))
	*(*int64)(unsafe.Add(b, uint32(a)+1928)) = dH
	dI = *(*int64)(unsafe.Add(b, uint32(a)+1808))
	*(*int64)(unsafe.Add(b, uint32(a)+1920)) = dI
I:
	dN = *(*int64)(unsafe.Add(b, uint32(a)+1928))
	*(*int64)(unsafe.Add(b, uint32(a)+1832)) = dN
	dO = *(*int64)(unsafe.Add(b, uint32(a)+1920))
	*(*int64)(unsafe.Add(b, uint32(a)+1824)) = dO
	p = Fn10106(m, 0, 2)
	b = m.M
	dP = *(*int64)(unsafe.Add(b, uint32(l5)))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = dP
	dQ = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = dQ
	Fn10157(m, a+1808, a+672, 183536, 5327088)
	b = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	aq = *(*int64)(unsafe.Add(b, uint32(a)+1816))
	*(*int64)(unsafe.Add(b, uint32(a)+2056)) = aq
	ar = *(*int64)(unsafe.Add(b, uint32(a)+1808))
	*(*int64)(unsafe.Add(b, uint32(a)+2048)) = ar
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = ar
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = aq
	Fn10157(m, a+1808, a+656, 368, 5327160)
	b = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	as = *(*int64)(unsafe.Add(b, uint32(a)+1816))
	*(*int64)(unsafe.Add(b, uint32(a)+2040)) = as
	at = *(*int64)(unsafe.Add(b, uint32(a)+1808))
	*(*int64)(unsafe.Add(b, uint32(a)+2032)) = at
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = at
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = as
	Fn10157(m, a+1808, a+640, 3152, 5327232)
	b = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	au = *(*int64)(unsafe.Add(b, uint32(a)+1816))
	*(*int64)(unsafe.Add(b, uint32(a)+2024)) = au
	av = *(*int64)(unsafe.Add(b, uint32(a)+1808))
	*(*int64)(unsafe.Add(b, uint32(a)+2016)) = av
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = av
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = au
	Fn10112(m, p, 0, a+624)
	b = m.M
	N = d + p
	*(*int32)(unsafe.Add(b, uint32(N))) = 1
	dR = *(*int64)(unsafe.Add(b, uint32(l5)))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = dR
	dS = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = dS
	Fn10157(m, a+1808, a+608, 430584, 5327304)
	b = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	g = *(*int64)(unsafe.Add(b, uint32(a)+1816))
	*(*int64)(unsafe.Add(b, uint32(a)+2008)) = g
	aw = *(*int64)(unsafe.Add(b, uint32(a)+1808))
	*(*int64)(unsafe.Add(b, uint32(a)+2000)) = aw
	*(*int64)(unsafe.Add(b, uint32(a)+1992)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+1984)) = aw
	if g == 0 {
		goto j
	}
	e7 = *(*float64)(unsafe.Add(b, uint32(a)+1984))
	O = base.I32_trunc_sat_f64_u(e7)
	if g != 7 {
		goto J
	}
	if O == 0 {
		goto j
	}
J:
	bK = Fn10113(m, K+7908, 0)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+1976)) = 6
	*(*float64)(unsafe.Add(b, uint32(a)+1968)) = base.F64_convert_i32_u(bK)
	P = base.I32_wrap_i64(g)
	if P == 81 {
		goto K
	}
	if P != 72 {
		goto L
	}
	bL = *(*int32)(unsafe.Add(b, uint32(d+O)+12))
	if bL == 0 {
		goto M
	}
	ax = *(*int64)(unsafe.Add(b, uint32(a)+2008))
	*(*int64)(unsafe.Add(b, uint32(a)+1928)) = ax
	ay = *(*int64)(unsafe.Add(b, uint32(a)+2000))
	*(*int64)(unsafe.Add(b, uint32(a)+1920)) = ay
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = ay
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = ax
	Fn10157(m, a+1808, a+448, 97256, 5327520)
	b = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(b, uint32(a)+1816))
	*(*int64)(unsafe.Add(b, uint32(a)+1912)) = w
	x = *(*int64)(unsafe.Add(b, uint32(a)+1808))
	*(*int64)(unsafe.Add(b, uint32(a)+1904)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+1888)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+1896)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = w
	dT = *(*int64)(unsafe.Add(b, uint32(a)+2000))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = dT
	dU = *(*int64)(unsafe.Add(b, uint32(a)+2008))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = dU
	dV = *(*int64)(unsafe.Add(b, uint32(a)+1976))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = dV
	dW = *(*int64)(unsafe.Add(b, uint32(a)+1968))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = dW
	Fn9870(m, a+1808, a+432, a+416, a+400)
	b = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	dX = *(*int64)(unsafe.Add(b, uint32(a)+1816))
	*(*int64)(unsafe.Add(b, uint32(a)+1944)) = dX
	dY = *(*int64)(unsafe.Add(b, uint32(a)+1808))
	*(*int64)(unsafe.Add(b, uint32(a)+1936)) = dY
N:
	d5 = *(*int64)(unsafe.Add(b, uint32(a)+1944))
	*(*int64)(unsafe.Add(b, uint32(a)+1960)) = d5
	d6 = *(*int64)(unsafe.Add(b, uint32(a)+1936))
	*(*int64)(unsafe.Add(b, uint32(a)+1952)) = d6
k:
	aX = base.F64_convert_i32_u(p)
	*(*float64)(unsafe.Add(b, uint32(a)+1616)) = aX
	aF = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = aF
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = aF
	ew = *(*int64)(unsafe.Add(b, uint32(a)+1952))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = ew
	ex = *(*int64)(unsafe.Add(b, uint32(a)+1960))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = ex
	ey = *(*int64)(unsafe.Add(b, uint32(a)+1616))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = ey
	Fn9212(m, a+1808, a+272, a+256)
	b = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1944)) = 72
	*(*float64)(unsafe.Add(b, uint32(a)+1936)) = aX
	bX = *(*int32)(unsafe.Add(b, uint32(N)+12))
	if bX == 0 {
		goto O
	}
	aG = *(*int64)(unsafe.Add(b, uint32(a)+1944))
	*(*int64)(unsafe.Add(b, uint32(a)+1912)) = aG
	aH = *(*int64)(unsafe.Add(b, uint32(a)+1936))
	*(*int64)(unsafe.Add(b, uint32(a)+1904)) = aH
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = aH
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = aG
	Fn10157(m, a+1808, a+240, 97264, 5327664)
	b = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(b, uint32(a)+1816))
	*(*int64)(unsafe.Add(b, uint32(a)+1896)) = A
	B = *(*int64)(unsafe.Add(b, uint32(a)+1808))
	*(*int64)(unsafe.Add(b, uint32(a)+1888)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+1872)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+1880)) = A
	aI = 4682408805349195776
	*(*int64)(unsafe.Add(b, uint32(a)+1600)) = aI
	aJ = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1608)) = aJ
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = aJ
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = aI
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = A
	ez = *(*int64)(unsafe.Add(b, uint32(a)+1936))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = ez
	eA = *(*int64)(unsafe.Add(b, uint32(a)+1944))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = eA
	Fn9870(m, a+1808, a+224, a+208, a+192)
	b = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	eB = *(*int64)(unsafe.Add(b, uint32(a)+1816))
	*(*int64)(unsafe.Add(b, uint32(a)+1928)) = eB
	eC = *(*int64)(unsafe.Add(b, uint32(a)+1808))
	*(*int64)(unsafe.Add(b, uint32(a)+1920)) = eC
P:
	eH = *(*int64)(unsafe.Add(b, uint32(a)+1832))
	if eH != 1 {
		goto l
	}
	eI = *(*int64)(unsafe.Add(b, uint32(a)+1928))
	if eI != 1 {
		goto l
	}
	e9 = *(*float64)(unsafe.Add(b, uint32(a)+1824))
	fa = *(*float64)(unsafe.Add(b, uint32(a)+1920))
	if base.F64_lt(e9, fa) != 0 {
		goto m
	}
Q:
	eP = *(*int64)(unsafe.Add(b, uint32(a)+1832))
	if eP != 1 {
		goto n
	}
	eQ = *(*int64)(unsafe.Add(b, uint32(a)+1928))
	if eQ != 1 {
		goto n
	}
	fb = *(*float64)(unsafe.Add(b, uint32(a)+1824))
	fc = *(*float64)(unsafe.Add(b, uint32(a)+1920))
	if base.F64_gt(fb, fc) != 0 {
		goto o
	}
R:
	b7 = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	if b7 == 0 {
		goto S
	}
	aQ = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = aQ
	aR = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1536)) = aR
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = aR
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = aQ
	eX = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = eX
	eY = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = eY
	Fn10004(m, l0, a+80, a+64)
	b = m.M
b:
	m.G0 = a + 4112
	return
a:
	return
f:
	cf = *(*int64)(unsafe.Add(b, uint32(a)+1976))
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = cf
	cg = *(*int64)(unsafe.Add(b, uint32(a)+1968))
	*(*int64)(unsafe.Add(b, uint32(a)+1472)) = cg
	Fn10157(m, a+1936, a+1472, 139696, 5326008)
	b = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	ch = *(*int64)(unsafe.Add(b, uint32(a)+1944))
	*(*int64)(unsafe.Add(b, uint32(a)+1960)) = ch
	ci = *(*int64)(unsafe.Add(b, uint32(a)+1936))
	*(*int64)(unsafe.Add(b, uint32(a)+1952)) = ci
	goto u
g:
	cp = *(*int64)(unsafe.Add(b, uint32(a)+1912))
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = cp
	cq = *(*int64)(unsafe.Add(b, uint32(a)+1904))
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = cq
	Fn10157(m, a+1872, a+1408, 139696, 5326224)
	b = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	cr = *(*int64)(unsafe.Add(b, uint32(a)+1880))
	*(*int64)(unsafe.Add(b, uint32(a)+1896)) = cr
	cs = *(*int64)(unsafe.Add(b, uint32(a)+1872))
	*(*int64)(unsafe.Add(b, uint32(a)+1888)) = cs
	goto x
y:
	*(*uint16)(unsafe.Add(b, uint32(e)+6)) = uint16(F)
	goto z
A:
	*(*uint16)(unsafe.Add(b, uint32(f)+6)) = uint16(H)
	goto B
p:
	dA = *(*int64)(unsafe.Add(b, uint32(a)+1944))
	*(*int64)(unsafe.Add(b, uint32(a)+1960)) = dA
	dB = *(*int64)(unsafe.Add(b, uint32(a)+1936))
	*(*int64)(unsafe.Add(b, uint32(a)+1952)) = dB
	goto i
c:
	j = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1728)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+1736)) = j
	du = *(*int64)(unsafe.Add(b, uint32(a)+2000))
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = du
	dv = *(*int64)(unsafe.Add(b, uint32(a)+2008))
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = dv
	dw = *(*int64)(unsafe.Add(b, uint32(a)+1968))
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = dw
	dx = *(*int64)(unsafe.Add(b, uint32(a)+1976))
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = dx
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = j
	Fn9106(m, a+1808, a+1024, a+1008, a+992)
	b = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	dy = *(*int64)(unsafe.Add(b, uint32(a)+1816))
	*(*int64)(unsafe.Add(b, uint32(a)+1944)) = dy
	dz = *(*int64)(unsafe.Add(b, uint32(a)+1808))
	*(*int64)(unsafe.Add(b, uint32(a)+1936)) = dz
	goto p
h:
	Fn10017(m, 42, 97192)
	b = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
E:
	ag = *(*int64)(unsafe.Add(b, uint32(a)+2008))
	*(*int64)(unsafe.Add(b, uint32(a)+1864)) = ag
	ah = *(*int64)(unsafe.Add(b, uint32(a)+2000))
	*(*int64)(unsafe.Add(b, uint32(a)+1856)) = ah
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = ah
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = ag
	Fn10157(m, a+1808, a+864, 97256, 6285768)
	b = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	e6 = *(*float64)(unsafe.Add(b, uint32(a)+1808))
	*(*float64)(unsafe.Add(b, uint32(a)+1840)) = e6
	ai = *(*int64)(unsafe.Add(b, uint32(a)+1816))
	*(*int64)(unsafe.Add(b, uint32(a)+1848)) = ai
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = ai
	dp = *(*int64)(unsafe.Add(b, uint32(a)+2000))
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = dp
	dq = *(*int64)(unsafe.Add(b, uint32(a)+2008))
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = dq
	dr = *(*int64)(unsafe.Add(b, uint32(a)+1968))
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = dr
	ds = *(*int64)(unsafe.Add(b, uint32(a)+1976))
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = ds
	dt = *(*int64)(unsafe.Add(b, uint32(a)+1840))
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = dt
	Fn9870(m, a+1952, a+848, a+832, a+816)
	b = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	goto i
D:
	df = *(*int64)(unsafe.Add(b, uint32(a)+2008))
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = df
	dg = *(*int64)(unsafe.Add(b, uint32(a)+2000))
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = dg
	Fn8778(m, a+1744, a+1120)
	b = m.M
	ad = *(*int64)(unsafe.Add(b, uint32(a)+1752))
	if 1 < uint64(ad+-1) {
		goto T
	}
	aS = *(*float64)(unsafe.Add(b, uint32(a)+1744))
	aT = float64(0)
	if base.F64_gt(aS, aT)|base.F64_lt(aS, aT) == 1 {
		goto q
	}
	goto c
F:
	i = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1760)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+1768)) = i
	c7 = *(*int64)(unsafe.Add(b, uint32(a)+2000))
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = c7
	c8 = *(*int64)(unsafe.Add(b, uint32(a)+2008))
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = c8
	c9 = *(*int64)(unsafe.Add(b, uint32(a)+1968))
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = c9
	da = *(*int64)(unsafe.Add(b, uint32(a)+1976))
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = da
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = i
	Fn8733(m, a+1808, a+912, a+896, a+880)
	b = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	db = *(*int64)(unsafe.Add(b, uint32(a)+1816))
	*(*int64)(unsafe.Add(b, uint32(a)+1944)) = db
	dc = *(*int64)(unsafe.Add(b, uint32(a)+1808))
	*(*int64)(unsafe.Add(b, uint32(a)+1936)) = dc
	goto G
q:
	ae = *(*int64)(unsafe.Add(b, uint32(a)+2008))
	*(*int64)(unsafe.Add(b, uint32(a)+1928)) = ae
	af = *(*int64)(unsafe.Add(b, uint32(a)+2000))
	*(*int64)(unsafe.Add(b, uint32(a)+1920)) = af
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = af
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = ae
	Fn10157(m, a+1808, a+1088, 97256, 5326944)
	b = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(b, uint32(a)+1816))
	*(*int64)(unsafe.Add(b, uint32(a)+1912)) = s
	t = *(*int64)(unsafe.Add(b, uint32(a)+1808))
	*(*int64)(unsafe.Add(b, uint32(a)+1904)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+1888)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+1896)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = s
	dj = *(*int64)(unsafe.Add(b, uint32(a)+2000))
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = dj
	dk = *(*int64)(unsafe.Add(b, uint32(a)+2008))
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = dk
	dl = *(*int64)(unsafe.Add(b, uint32(a)+1976))
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = dl
	dm = *(*int64)(unsafe.Add(b, uint32(a)+1968))
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = dm
	Fn9870(m, a+1808, a+1072, a+1056, a+1040)
	b = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	dn = *(*int64)(unsafe.Add(b, uint32(a)+1816))
	*(*int64)(unsafe.Add(b, uint32(a)+1944)) = dn
	do = *(*int64)(unsafe.Add(b, uint32(a)+1808))
	*(*int64)(unsafe.Add(b, uint32(a)+1936)) = do
	goto p
T:
	if ad == 0 {
		goto c
	}
	dh = *(*int64)(unsafe.Add(b, uint32(a)+1752))
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = dh
	di = *(*int64)(unsafe.Add(b, uint32(a)+1744))
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = di
	bu = Fn10003(m, a+1104)
	b = m.M
	if bu == 0 {
		goto c
	}
	goto q
H:
	ao = 4682408805349195776
	*(*int64)(unsafe.Add(b, uint32(a)+1680)) = ao
	ap = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1688)) = ap
	dJ = *(*int64)(unsafe.Add(b, uint32(a)+1936))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = dJ
	dK = *(*int64)(unsafe.Add(b, uint32(a)+1944))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = dK
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = ao
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = ap
	Fn9192(m, a+1808, a+704, a+688)
	b = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	dL = *(*int64)(unsafe.Add(b, uint32(a)+1816))
	*(*int64)(unsafe.Add(b, uint32(a)+1928)) = dL
	dM = *(*int64)(unsafe.Add(b, uint32(a)+1808))
	*(*int64)(unsafe.Add(b, uint32(a)+1920)) = dM
	goto I
r:
	eu = *(*int64)(unsafe.Add(b, uint32(a)+1944))
	*(*int64)(unsafe.Add(b, uint32(a)+1960)) = eu
	ev = *(*int64)(unsafe.Add(b, uint32(a)+1936))
	*(*int64)(unsafe.Add(b, uint32(a)+1952)) = ev
	goto k
d:
	l = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1632)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = l
	eo = *(*int64)(unsafe.Add(b, uint32(a)+2000))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = eo
	ep = *(*int64)(unsafe.Add(b, uint32(a)+2008))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = ep
	eq = *(*int64)(unsafe.Add(b, uint32(a)+1968))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = eq
	er = *(*int64)(unsafe.Add(b, uint32(a)+1976))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = er
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = l
	Fn9106(m, a+1808, a+496, a+480, a+464)
	b = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	es = *(*int64)(unsafe.Add(b, uint32(a)+1816))
	*(*int64)(unsafe.Add(b, uint32(a)+1944)) = es
	et = *(*int64)(unsafe.Add(b, uint32(a)+1808))
	*(*int64)(unsafe.Add(b, uint32(a)+1936)) = et
	goto r
j:
	Fn10017(m, 42, 97192)
	b = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
L:
	aC = *(*int64)(unsafe.Add(b, uint32(a)+2008))
	*(*int64)(unsafe.Add(b, uint32(a)+1864)) = aC
	aD = *(*int64)(unsafe.Add(b, uint32(a)+2000))
	*(*int64)(unsafe.Add(b, uint32(a)+1856)) = aD
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = aD
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = aC
	Fn10157(m, a+1808, a+336, 97256, 6285840)
	b = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	e8 = *(*float64)(unsafe.Add(b, uint32(a)+1808))
	*(*float64)(unsafe.Add(b, uint32(a)+1840)) = e8
	aE = *(*int64)(unsafe.Add(b, uint32(a)+1816))
	*(*int64)(unsafe.Add(b, uint32(a)+1848)) = aE
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = aE
	eh = *(*int64)(unsafe.Add(b, uint32(a)+2000))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = eh
	ei = *(*int64)(unsafe.Add(b, uint32(a)+2008))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = ei
	ej = *(*int64)(unsafe.Add(b, uint32(a)+1968))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = ej
	ek = *(*int64)(unsafe.Add(b, uint32(a)+1976))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = ek
	el = *(*int64)(unsafe.Add(b, uint32(a)+1840))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = el
	Fn9870(m, a+1808, a+320, a+304, a+288)
	b = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	em = *(*int64)(unsafe.Add(b, uint32(a)+1816))
	*(*int64)(unsafe.Add(b, uint32(a)+1960)) = em
	en = *(*int64)(unsafe.Add(b, uint32(a)+1808))
	*(*int64)(unsafe.Add(b, uint32(a)+1952)) = en
	goto k
K:
	d7 = *(*int64)(unsafe.Add(b, uint32(a)+2008))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = d7
	d8 = *(*int64)(unsafe.Add(b, uint32(a)+2000))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = d8
	Fn8778(m, a+1648, a+592)
	b = m.M
	az = *(*int64)(unsafe.Add(b, uint32(a)+1656))
	if 1 < uint64(az+-1) {
		goto U
	}
	aV = *(*float64)(unsafe.Add(b, uint32(a)+1648))
	aW = float64(0)
	if base.F64_gt(aV, aW)|base.F64_lt(aV, aW) == 1 {
		goto s
	}
	goto d
M:
	k = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1664)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+1672)) = k
	dZ = *(*int64)(unsafe.Add(b, uint32(a)+2000))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = dZ
	d0 = *(*int64)(unsafe.Add(b, uint32(a)+2008))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = d0
	d1 = *(*int64)(unsafe.Add(b, uint32(a)+1968))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = d1
	d2 = *(*int64)(unsafe.Add(b, uint32(a)+1976))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = d2
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = k
	Fn8733(m, a+1808, a+384, a+368, a+352)
	b = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	d3 = *(*int64)(unsafe.Add(b, uint32(a)+1816))
	*(*int64)(unsafe.Add(b, uint32(a)+1944)) = d3
	d4 = *(*int64)(unsafe.Add(b, uint32(a)+1808))
	*(*int64)(unsafe.Add(b, uint32(a)+1936)) = d4
	goto N
s:
	aA = *(*int64)(unsafe.Add(b, uint32(a)+2008))
	*(*int64)(unsafe.Add(b, uint32(a)+1928)) = aA
	aB = *(*int64)(unsafe.Add(b, uint32(a)+2000))
	*(*int64)(unsafe.Add(b, uint32(a)+1920)) = aB
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = aB
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = aA
	Fn10157(m, a+1808, a+560, 97256, 5327592)
	b = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(b, uint32(a)+1816))
	*(*int64)(unsafe.Add(b, uint32(a)+1912)) = y
	z = *(*int64)(unsafe.Add(b, uint32(a)+1808))
	*(*int64)(unsafe.Add(b, uint32(a)+1904)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+1888)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+1896)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = y
	eb = *(*int64)(unsafe.Add(b, uint32(a)+2000))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = eb
	ec = *(*int64)(unsafe.Add(b, uint32(a)+2008))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = ec
	ed = *(*int64)(unsafe.Add(b, uint32(a)+1976))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = ed
	ee = *(*int64)(unsafe.Add(b, uint32(a)+1968))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = ee
	Fn9870(m, a+1808, a+544, a+528, a+512)
	b = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	ef = *(*int64)(unsafe.Add(b, uint32(a)+1816))
	*(*int64)(unsafe.Add(b, uint32(a)+1944)) = ef
	eg = *(*int64)(unsafe.Add(b, uint32(a)+1808))
	*(*int64)(unsafe.Add(b, uint32(a)+1936)) = eg
	goto r
U:
	if az == 0 {
		goto d
	}
	d9 = *(*int64)(unsafe.Add(b, uint32(a)+1656))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = d9
	ea = *(*int64)(unsafe.Add(b, uint32(a)+1648))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = ea
	bP = Fn10003(m, a+576)
	b = m.M
	if bP == 0 {
		goto d
	}
	goto s
O:
	aK = 4682408805349195776
	*(*int64)(unsafe.Add(b, uint32(a)+1584)) = aK
	aL = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1592)) = aL
	eD = *(*int64)(unsafe.Add(b, uint32(a)+1936))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = eD
	eE = *(*int64)(unsafe.Add(b, uint32(a)+1944))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = eE
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = aK
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = aL
	Fn9192(m, a+1808, a+176, a+160)
	b = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	eF = *(*int64)(unsafe.Add(b, uint32(a)+1816))
	*(*int64)(unsafe.Add(b, uint32(a)+1928)) = eF
	eG = *(*int64)(unsafe.Add(b, uint32(a)+1808))
	*(*int64)(unsafe.Add(b, uint32(a)+1920)) = eG
	goto P
m:
	b3 = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	if b3 == 0 {
		goto V
	}
	aM = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = aM
	aN = -4616189618054758400
	*(*int64)(unsafe.Add(b, uint32(a)+1568)) = aN
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = aN
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = aM
	eN = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a))) = eN
	eO = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = eO
	Fn10004(m, l0, a+16, a)
	b = m.M
	goto b
l:
	eJ = *(*int64)(unsafe.Add(b, uint32(a)+1832))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = eJ
	eK = *(*int64)(unsafe.Add(b, uint32(a)+1824))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = eK
	eL = *(*int64)(unsafe.Add(b, uint32(a)+1920))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = eL
	eM = *(*int64)(unsafe.Add(b, uint32(a)+1928))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = eM
	b1 = Fn10149(m, a+144, a+128)
	b = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	if b1 != -1 {
		goto Q
	}
	goto m
V:
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = 1
	*(*int64)(unsafe.Add(b, uint32(l0))) = -4616189618054758400
	goto b
o:
	b6 = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	if b6 == 0 {
		goto W
	}
	aO = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = aO
	aP = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = aP
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = aP
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = aO
	eV = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = eV
	eW = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = eW
	Fn10004(m, l0, a+48, a+32)
	b = m.M
	goto b
n:
	eR = *(*int64)(unsafe.Add(b, uint32(a)+1832))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = eR
	eS = *(*int64)(unsafe.Add(b, uint32(a)+1824))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = eS
	eT = *(*int64)(unsafe.Add(b, uint32(a)+1920))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = eT
	eU = *(*int64)(unsafe.Add(b, uint32(a)+1928))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = eU
	b4 = Fn10149(m, a+112, a+96)
	b = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	if b4 != 1 {
		goto R
	}
	goto o
W:
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = 1
	*(*int64)(unsafe.Add(b, uint32(l0))) = 4607182418800017408
	goto b
S:
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = 1
	*(*int64)(unsafe.Add(b, uint32(l0))) = 0
	goto b
}
func Fn8447(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var bA, a, bB, bC, bD, bE, bF, e, h, ab, l, A, bG, bH, u, bI int32
	var bJ, bK, bL, bM, bN, bO, bP, bQ, ac, v, bR, bS, bT, ad, B, f int32
	var ae, bU, bV, af, bW, bX, C, bY, bZ, b0, ag, b1, ah, b2, b3, ai int32
	var b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce, cf, cg, ch, ci, cj int32
	var ck, cl, cm, cn, co, cp, cq int32
	var c, aj, cr, cs, ct, cu, cv, cw, cx, cy, cz, cA, n, cB, ak, cC int64
	var w, al, am, x, cD, cE, cF, cG, D, cH, cI, cJ, cK, an, ao, cL int64
	var y, cM, cN, cO, cP, cQ, ap, cR, cS, cT, cU, aq, cV, cW, ar, as int64
	var cX, E, at, au, av, aw, cY, F, ax, ay, az, aA, cZ, G, aB, aC int64
	var aD, aE, c0, H, c1, c2, c3, c4, c5, c6, aF, aG, aH, aI, aJ, c7 int64
	var I, aK, aL, aM, aN, c8, J, aO, aP, aQ, aR, c9, K, aS, aT, aU int64
	var aV, da, L, db, dc, dd, de, df, dg, dh, di, dj, dk, dl, dm, dn int64
	var do, dp, dq, dr, ds, dt, du, dv, dw, N, aW, dx, dy, aX, dz, z int64
	var dA, dB, dC, dD, dE, dF, dG, aY, aZ, dH, a0, dI, dJ, a1, a2, dK int64
	var i, j, dL, O, a3, dM, dN, P, dO, dP, k, a4, a5, dQ, dR, dS int64
	var dT, a6, a7, Q, dU, dV, dW, dX, dY, dZ, d0, d1, d2, d3, d4, d5 int64
	var d6, R, d7, d8, a8, a9, S, d9, ea, ba, bb, eb, ec, ed, ee, ef int64
	var eg, bc, bd, eh, ei, ej, ek, el, em, be, bf, en, eo, ep, eq, er int64
	var bg, bh, bi, bj, es, et, T, eu, ev, ew, ex, bk, bl, bm, bn, bo int64
	var bp, ey, ez, eA, eB, bq int64
	var eC, g, br, eD, d, eE, eF, eG, eH, eI, bs, bt, o, p, q, r float64
	var s, t, eJ, eK, eL, eM, U, eN, bu, eO, V, eP, bv, bw, W, bx float64
	var by, eQ, X, bz, Y, Z, eR, aa, eS, eT float64
	_ = b4
	bA = m.G0
	a = bA - 3808
	m.G0 = a
	if 33030144 <= uint32(a+1744) {
		goto m
	}
	bB = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(bB-(a+1744)) < 131073 {
		goto m
	}
	Fn8678(m, a+1744)
	b = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
m:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1736)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1728)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1720)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1712)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1696)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1688)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1680)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1672)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1664)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1656)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1648)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1632)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1616)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1608)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1600)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1592)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1584)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1568)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1536)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1520)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1504)) = c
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
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1312)) = c
	aj = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	if aj == c {
		goto n
	}
	if aj != 7 {
		goto E
	}
	eC = *(*float64)(unsafe.Add(b, uint32(l3)))
	if base.I32_trunc_sat_f64_u(eC) == 0 {
		goto n
	}
E:
	cr = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = cr
	cs = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = cs
	Fn10157(m, a+1696, a+1056, 183536, 6124920)
	b = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	ct = *(*int64)(unsafe.Add(b, uint32(a)+1704))
	*(*int64)(unsafe.Add(b, uint32(a)+1720)) = ct
	cu = *(*int64)(unsafe.Add(b, uint32(a)+1696))
	*(*int64)(unsafe.Add(b, uint32(a)+1712)) = cu
	cv = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = cv
	cw = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = cw
	Fn10157(m, a+1664, a+1040, 593160, 6124992)
	b = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	cx = *(*int64)(unsafe.Add(b, uint32(a)+1672))
	*(*int64)(unsafe.Add(b, uint32(a)+1688)) = cx
	cy = *(*int64)(unsafe.Add(b, uint32(a)+1664))
	*(*int64)(unsafe.Add(b, uint32(a)+1680)) = cy
	cz = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = cz
	cA = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = cA
	Fn10157(m, a+1632, a+1024, 430584, 6125064)
	b = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	n = 37
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = n
	g = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(b, uint32(a)+1696)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+1672)) = n
	e = *(*int32)(unsafe.Add(b, _consts[0]))
	h = e + l1
	ab = *(*int32)(unsafe.Add(b, uint32(h)))
	br = base.F64_convert_i32_u(ab)
	*(*float64)(unsafe.Add(b, uint32(a)+1664)) = br
	cB = *(*int64)(unsafe.Add(b, uint32(a)+1640))
	l = e + ab
	ak = int64(*(*uint8)(unsafe.Add(b, uint32(l)+uint32(_consts[75]))))
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = ak
	cC = *(*int64)(unsafe.Add(b, uint32(a)+1632))
	eD = *(*float64)(unsafe.Add(b, uint32(l)+uint32(_consts[76])))
	*(*float64)(unsafe.Add(b, uint32(a)+1632)) = eD
	*(*int64)(unsafe.Add(b, uint32(a)+1608)) = n
	*(*float64)(unsafe.Add(b, uint32(a)+1600)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+1656)) = cB
	*(*int64)(unsafe.Add(b, uint32(a)+1648)) = cC
	A = int32(*(*uint8)(unsafe.Add(b, uint32(h)+16)))
	d = *(*float64)(unsafe.Add(b, uint32(h)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+1584)) = br
	*(*float64)(unsafe.Add(b, uint32(a)+1728)) = d
	w = base.I64_extend_i32_u(A)
	*(*int64)(unsafe.Add(b, uint32(a)+1736)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+1592)) = n
	al = int64(*(*uint8)(unsafe.Add(b, uint32(l)+uint32(_consts[77]))))
	eE = *(*float64)(unsafe.Add(b, uint32(l)+uint32(_consts[78])))
	*(*float64)(unsafe.Add(b, uint32(a)+1568)) = eE
	*(*float64)(unsafe.Add(b, uint32(a)+1552)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = al
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = n
	eF = *(*float64)(unsafe.Add(b, uint32(l)+uint32(_consts[79])))
	am = int64(*(*uint8)(unsafe.Add(b, uint32(l)+uint32(_consts[80]))))
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = am
	*(*float64)(unsafe.Add(b, uint32(a)+1536)) = eF
	x = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = x
	cD = *(*int64)(unsafe.Add(b, uint32(a)+1632))
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = cD
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = ak
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = x
	cE = *(*int64)(unsafe.Add(b, uint32(a)+1728))
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = cE
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = al
	cF = *(*int64)(unsafe.Add(b, uint32(a)+1568))
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = cF
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = am
	cG = *(*int64)(unsafe.Add(b, uint32(a)+1536))
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = cG
	Fn9933(m, a+1520, a+1008, a+992, a+976, a+960, a+944)
	b = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(b, uint32(a)+1528))
	if D == 0 {
		goto o
	}
	if D != 7 {
		goto F
	}
	eG = *(*float64)(unsafe.Add(b, uint32(a)+1520))
	if base.I32_trunc_sat_f64_u(eG) == 0 {
		goto o
	}
F:
	cH = *(*int64)(unsafe.Add(b, uint32(a)+1720))
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = cH
	cI = *(*int64)(unsafe.Add(b, uint32(a)+1712))
	*(*int64)(unsafe.Add(b, uint32(a)+1504)) = cI
	cJ = *(*int64)(unsafe.Add(b, uint32(a)+1680))
	*(*int64)(unsafe.Add(b, uint32(a)+1488)) = cJ
	cK = *(*int64)(unsafe.Add(b, uint32(a)+1688))
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = cK
	bH = *(*int32)(unsafe.Add(b, uint32(h)))
	u = e + bH
	eH = *(*float64)(unsafe.Add(b, uint32(u)+248))
	*(*float64)(unsafe.Add(b, uint32(a)+1472)) = eH
	an = int64(*(*uint8)(unsafe.Add(b, uint32(u)+256)))
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = an
	eI = *(*float64)(unsafe.Add(b, uint32(u)+uint32(_consts[81])))
	*(*float64)(unsafe.Add(b, uint32(a)+1456)) = eI
	ao = int64(*(*uint8)(unsafe.Add(b, uint32(u)+uint32(_consts[82]))))
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = ao
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = an
	cL = *(*int64)(unsafe.Add(b, uint32(a)+1472))
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = cL
	y = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = y
	cM = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = cM
	cN = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = cN
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = ao
	cO = *(*int64)(unsafe.Add(b, uint32(a)+1456))
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = cO
	Fn9876(m, a+1440, a+928, a+912, a+896, a+880)
	b = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = 4695945786351943680
	if base.I32_wrap_i64(D) != 6 {
		goto G
	}
	cP = *(*int64)(unsafe.Add(b, uint32(a)+1528))
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = cP
	cQ = *(*int64)(unsafe.Add(b, uint32(a)+1520))
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = cQ
	Fn8778(m, a+1264, a+800)
	b = m.M
	ap = *(*int64)(unsafe.Add(b, uint32(a)+1272))
	if 1 < uint64(ap+-1) {
		goto H
	}
	bs = *(*float64)(unsafe.Add(b, uint32(a)+1264))
	bt = float64(0)
	if base.F64_gt(bs, bt)|base.F64_lt(bs, bt) == 1 {
		goto p
	}
q:
	dh = *(*int64)(unsafe.Add(b, uint32(a)+1520))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = dh
	di = *(*int64)(unsafe.Add(b, uint32(a)+1528))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = di
	dj = *(*int64)(unsafe.Add(b, uint32(a)+1728))
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = dj
	dk = *(*int64)(unsafe.Add(b, uint32(a)+1736))
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = dk
	dl = *(*int64)(unsafe.Add(b, uint32(a)+1504))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = dl
	dm = *(*int64)(unsafe.Add(b, uint32(a)+1512))
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = dm
	dn = *(*int64)(unsafe.Add(b, uint32(a)+1488))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = dn
	do = *(*int64)(unsafe.Add(b, uint32(a)+1496))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = do
	dp = *(*int64)(unsafe.Add(b, uint32(a)+1448))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = dp
	dq = *(*int64)(unsafe.Add(b, uint32(a)+1440))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = dq
	dr = *(*int64)(unsafe.Add(b, uint32(a)+1432))
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = dr
	ds = *(*int64)(unsafe.Add(b, uint32(a)+1424))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = ds
	Fn9924(m, a+3792, a+704, a+688, a+672, a+656, a+640, a+624)
	b = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	dt = *(*int64)(unsafe.Add(b, uint32(a)+3800))
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = dt
	du = *(*int64)(unsafe.Add(b, uint32(a)+3792))
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = du
I:
	dv = *(*int64)(unsafe.Add(b, uint32(a)+1400))
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = dv
	dw = *(*int64)(unsafe.Add(b, uint32(a)+1392))
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = dw
J:
	N = 37
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = N
	*(*float64)(unsafe.Add(b, uint32(a)+1696)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+1672)) = N
	ac = *(*int32)(unsafe.Add(b, uint32(h)))
	*(*float64)(unsafe.Add(b, uint32(a)+1664)) = base.F64_convert_i32_u(ac)
	v = e + ac
	aW = int64(*(*uint8)(unsafe.Add(b, uint32(v)+256)))
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = aW
	eJ = *(*float64)(unsafe.Add(b, uint32(v)+248))
	*(*float64)(unsafe.Add(b, uint32(a)+1632)) = eJ
	dx = *(*int64)(unsafe.Add(b, uint32(a)+1416))
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = dx
	dy = *(*int64)(unsafe.Add(b, uint32(a)+1408))
	*(*int64)(unsafe.Add(b, uint32(a)+1616)) = dy
	*(*int64)(unsafe.Add(b, uint32(a)+1608)) = N
	*(*float64)(unsafe.Add(b, uint32(a)+1600)) = g
	aX = int64(*(*uint8)(unsafe.Add(b, uint32(v)+uint32(_consts[83]))))
	eK = *(*float64)(unsafe.Add(b, uint32(v)+uint32(_consts[84])))
	*(*float64)(unsafe.Add(b, uint32(a)+1584)) = eK
	*(*int64)(unsafe.Add(b, uint32(a)+1592)) = aX
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = aW
	dz = *(*int64)(unsafe.Add(b, uint32(a)+1632))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = dz
	z = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = z
	dA = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = dA
	dB = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = dB
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = aX
	dC = *(*int64)(unsafe.Add(b, uint32(a)+1584))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = dC
	Fn9876(m, a+1568, a+608, a+592, a+576, a+560)
	b = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	dD = *(*int64)(unsafe.Add(b, uint32(a)+1576))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = dD
	dE = *(*int64)(unsafe.Add(b, uint32(a)+1568))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = dE
	dF = *(*int64)(unsafe.Add(b, uint32(a)+1712))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = dF
	dG = *(*int64)(unsafe.Add(b, uint32(a)+1720))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = dG
	Fn9900(m, a+1344, a+544, a+528)
	b = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	aY = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1664)) = aY
	*(*int64)(unsafe.Add(b, uint32(a)+1672)) = aY
	aZ = *(*int64)(unsafe.Add(b, uint32(a)+1656))
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = aZ
	dH = *(*int64)(unsafe.Add(b, uint32(a)+1648))
	*(*int64)(unsafe.Add(b, uint32(a)+1696)) = dH
	a0 = aZ & 4294967295
	if a0 == 72 {
		goto K
	}
	dI = *(*int64)(unsafe.Add(b, uint32(a)+1648))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = dI
	dJ = *(*int64)(unsafe.Add(b, uint32(a)+1656))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = dJ
	Fn9115(m, a+3792, a+512)
	b = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	a1 = *(*int64)(unsafe.Add(b, uint32(a)+3800))
	*(*int64)(unsafe.Add(b, uint32(a)+1672)) = a1
	a2 = *(*int64)(unsafe.Add(b, uint32(a)+3792))
	*(*int64)(unsafe.Add(b, uint32(a)+1664)) = a2
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = a2
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = a1
	Fn10116(m, a+496)
	b = m.M
K:
	eL = *(*float64)(unsafe.Add(b, uint32(a)+1696))
	ad = base.I32_trunc_sat_f64_u(eL)
	B = e + ad
	dK = *(*int64)(unsafe.Add(b, uint32(a)+1352))
	eM = *(*float64)(unsafe.Add(b, uint32(a)+1344))
	f = 0
	i = dK
	U = eM
L:
	if a0 != 72 {
		goto M
	}
	ae = *(*int32)(unsafe.Add(b, uint32(B)))
	if ae <= f {
		goto b
	}
	if uint32(ae) <= uint32(f) {
		goto c
	}
	bU = *(*int32)(unsafe.Add(b, uint32(B)+8))
	if uint32(bU) <= uint32(f) {
		goto c
	}
	bV = *(*int32)(unsafe.Add(b, uint32(B)+4))
	j = *(*int64)(unsafe.Add(b, uint32(e+bV+f<<3)))
	if j == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(j) {
		goto N
	}
	P = 1
	V = base.F64_reinterpret_i64(j)
r:
	*(*int64)(unsafe.Add(b, uint32(a)+1608)) = P
	*(*float64)(unsafe.Add(b, uint32(a)+1600)) = V
	ah = f + 1
O:
	a6 = *(*int64)(unsafe.Add(b, uint32(a)+1608))
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = a6
	a7 = *(*int64)(unsafe.Add(b, uint32(a)+1600))
	*(*int64)(unsafe.Add(b, uint32(a)+1632)) = a7
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = a7
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = a6
	Fn10157(m, a+3792, a+432, 128088, 6125208)
	b = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	W = *(*float64)(unsafe.Add(b, uint32(a)+3792))
	Q = *(*int64)(unsafe.Add(b, uint32(a)+3800))
	*(*int64)(unsafe.Add(b, uint32(a)+3800)) = Q
	*(*float64)(unsafe.Add(b, uint32(a)+3792)) = W
	if 1 < uint64(Q+-1) {
		goto P
	}
	bx = float64(0)
	if base.F64_gt(W, bx)|base.F64_lt(W, bx) == 1 {
		goto s
	}
t:
	if i == 0 {
		goto b
	}
	if i != 7 {
		goto Q
	}
	if base.I32_trunc_sat_f64_u(U) == 0 {
		goto b
	}
Q:
	ef = *(*int64)(unsafe.Add(b, uint32(a)+1344))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = ef
	eg = *(*int64)(unsafe.Add(b, uint32(a)+1352))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = eg
	Fn10157(m, a+3792, a+240, 896072, 6125856)
	b = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	bc = *(*int64)(unsafe.Add(b, uint32(a)+3800))
	*(*int64)(unsafe.Add(b, uint32(a)+1592)) = bc
	bd = *(*int64)(unsafe.Add(b, uint32(a)+3792))
	*(*int64)(unsafe.Add(b, uint32(a)+1584)) = bd
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = bd
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = bc
	ce = Fn10129(m, a+224, 896056, 7)
	b = m.M
	if ce == 0 {
		goto b
	}
	eh = *(*int64)(unsafe.Add(b, uint32(a)+1344))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = eh
	ei = *(*int64)(unsafe.Add(b, uint32(a)+1352))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = ei
	Fn10157(m, a+3792, a+208, 130624, 6125928)
	b = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	ej = *(*int64)(unsafe.Add(b, uint32(a)+3800))
	*(*int64)(unsafe.Add(b, uint32(a)+1592)) = ej
	ek = *(*int64)(unsafe.Add(b, uint32(a)+3792))
	*(*int64)(unsafe.Add(b, uint32(a)+1584)) = ek
	el = *(*int64)(unsafe.Add(b, uint32(a)+1600))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = el
	em = *(*int64)(unsafe.Add(b, uint32(a)+1608))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = em
	Fn10157(m, a+3792, a+192, 111688, 6126000)
	b = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	be = *(*int64)(unsafe.Add(b, uint32(a)+3800))
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = be
	bf = *(*int64)(unsafe.Add(b, uint32(a)+3792))
	*(*int64)(unsafe.Add(b, uint32(a)+1568)) = bf
	en = *(*int64)(unsafe.Add(b, uint32(a)+1584))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = en
	eo = *(*int64)(unsafe.Add(b, uint32(a)+1592))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = eo
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = bf
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = be
	Fn9900(m, a+3792, a+176, a+160)
	b = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1592)) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+1584)) = g
	ep = *(*int64)(unsafe.Add(b, uint32(a)+1600))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = ep
	eq = *(*int64)(unsafe.Add(b, uint32(a)+1608))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = eq
	er = *(*int64)(unsafe.Add(b, uint32(a)+3800))
	eR = *(*float64)(unsafe.Add(b, uint32(a)+3792))
	Fn10157(m, a+3792, a+144, 111688, 6126072)
	b = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	bg = *(*int64)(unsafe.Add(b, uint32(a)+3800))
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = bg
	bh = *(*int64)(unsafe.Add(b, uint32(a)+3792))
	*(*int64)(unsafe.Add(b, uint32(a)+1568)) = bh
	bi = 4695945786351943680
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = bi
	bj = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = bj
	cj = *(*int32)(unsafe.Add(b, uint32(h)))
	es = *(*int64)(unsafe.Add(b, uint32(a)+1616))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = es
	et = *(*int64)(unsafe.Add(b, uint32(a)+1624))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = et
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = bh
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = bg
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = bi
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = bj
	Fn8448(m, a+3792, cj, a+128, a+112, a+96)
	b = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	T = er
	aa = eR
R:
	eS = *(*float64)(unsafe.Add(b, uint32(a)+3792))
	eu = *(*int64)(unsafe.Add(b, uint32(a)+3800))
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = eu
	*(*float64)(unsafe.Add(b, uint32(a)+1616)) = eS
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = T
	*(*float64)(unsafe.Add(b, uint32(a)+1344)) = aa
	f = ah
	i = T
	U = aa
	goto L
a:
	return
o:
	Fn10017(m, 42, 97192)
	b = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	Fn10017(m, 42, 96968)
	b = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
G:
	aF = *(*int64)(unsafe.Add(b, uint32(a)+1528))
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = aF
	aG = *(*int64)(unsafe.Add(b, uint32(a)+1520))
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = aG
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = aG
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = aF
	Fn10157(m, a+1312, a+864, 96720, 6324288)
	b = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	aH = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = aH
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = aH
	switch A + -1 {
	case 0:
		goto S
	default:
	case 3:
		goto T
	}
U:
	I = w<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(d)) | -2251799813685248
u:
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = I
	r = *(*float64)(unsafe.Add(b, uint32(a)+1504))
	aK = *(*int64)(unsafe.Add(b, uint32(a)+1512))
	aL = aK + -1
	if 3 < uint64(aL) {
		goto d
	}
	switch base.I32_wrap_i64(aL) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto V
	}
	aM = base.I64_reinterpret_f64(r)
	if 18444492273895866367 < uint64(aM) {
		goto W
	}
	aN = aM
X:
	J = aN
v:
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = J
	s = *(*float64)(unsafe.Add(b, uint32(a)+1488))
	aO = *(*int64)(unsafe.Add(b, uint32(a)+1496))
	aP = aO + -1
	if 3 < uint64(aP) {
		goto e
	}
	switch base.I32_wrap_i64(aP) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto Y
	}
	aQ = base.I64_reinterpret_f64(s)
	if 18444492273895866367 < uint64(aQ) {
		goto Z
	}
	aR = aQ
aa:
	K = aR
w:
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = K
	t = *(*float64)(unsafe.Add(b, uint32(a)+1440))
	aS = *(*int64)(unsafe.Add(b, uint32(a)+1448))
	aT = aS + -1
	if 3 < uint64(aT) {
		goto f
	}
	switch base.I32_wrap_i64(aT) {
	default:
	case 1, 2:
		goto f
	case 3:
		goto ab
	}
	aU = base.I64_reinterpret_f64(t)
	if 18444492273895866367 < uint64(aU) {
		goto ac
	}
	aV = aU
ad:
	L = aV
x:
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = -536561673458456
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = L
	db = *(*int64)(unsafe.Add(b, uint32(a)+1312))
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = db
	dc = *(*int64)(unsafe.Add(b, uint32(a)+1320))
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = dc
	dd = *(*int64)(unsafe.Add(b, uint32(a)+1520))
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = dd
	de = *(*int64)(unsafe.Add(b, uint32(a)+1528))
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = de
	df = *(*int64)(unsafe.Add(b, uint32(a)+1192))
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = df
	dg = *(*int64)(unsafe.Add(b, uint32(a)+1200))
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = dg
	Fn9895(m, a+1408, a+848, a+832, a+816, 5, a+1152)
	b = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	goto J
p:
	cT = *(*int64)(unsafe.Add(b, uint32(a)+1528))
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = cT
	cU = *(*int64)(unsafe.Add(b, uint32(a)+1520))
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = cU
	Fn10157(m, a+1376, a+768, 96720, 6125136)
	b = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	aq = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = aq
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = aq
	cV = *(*int64)(unsafe.Add(b, uint32(a)+1384))
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = cV
	cW = *(*int64)(unsafe.Add(b, uint32(a)+1376))
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = cW
	switch A + -1 {
	case 0:
		goto ae
	default:
	case 3:
		goto af
	}
ag:
	E = w<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(d)) | -2251799813685248
y:
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = E
	o = *(*float64)(unsafe.Add(b, uint32(a)+1504))
	at = *(*int64)(unsafe.Add(b, uint32(a)+1512))
	au = at + -1
	if 3 < uint64(au) {
		goto g
	}
	switch base.I32_wrap_i64(au) {
	default:
	case 1, 2:
		goto g
	case 3:
		goto ah
	}
	av = base.I64_reinterpret_f64(o)
	if 18444492273895866367 < uint64(av) {
		goto ai
	}
	aw = av
aj:
	F = aw
z:
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = F
	p = *(*float64)(unsafe.Add(b, uint32(a)+1488))
	ax = *(*int64)(unsafe.Add(b, uint32(a)+1496))
	ay = ax + -1
	if 3 < uint64(ay) {
		goto h
	}
	switch base.I32_wrap_i64(ay) {
	default:
	case 1, 2:
		goto h
	case 3:
		goto ak
	}
	az = base.I64_reinterpret_f64(p)
	if 18444492273895866367 < uint64(az) {
		goto al
	}
	aA = az
am:
	G = aA
A:
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = G
	q = *(*float64)(unsafe.Add(b, uint32(a)+1440))
	aB = *(*int64)(unsafe.Add(b, uint32(a)+1448))
	aC = aB + -1
	if 3 < uint64(aC) {
		goto i
	}
	switch base.I32_wrap_i64(aC) {
	default:
	case 1, 2:
		goto i
	case 3:
		goto an
	}
	aD = base.I64_reinterpret_f64(q)
	if 18444492273895866367 < uint64(aD) {
		goto ao
	}
	aE = aD
ap:
	H = aE
B:
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = -536561673458456
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = H
	c1 = *(*int64)(unsafe.Add(b, uint32(a)+1376))
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = c1
	c2 = *(*int64)(unsafe.Add(b, uint32(a)+1384))
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = c2
	c3 = *(*int64)(unsafe.Add(b, uint32(a)+1520))
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = c3
	c4 = *(*int64)(unsafe.Add(b, uint32(a)+1528))
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = c4
	c5 = *(*int64)(unsafe.Add(b, uint32(a)+1248))
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = c5
	c6 = *(*int64)(unsafe.Add(b, uint32(a)+1256))
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = c6
	Fn9895(m, a+1392, a+752, a+736, a+720, 5, a+1208)
	b = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	goto I
H:
	if ap == 0 {
		goto q
	}
	cR = *(*int64)(unsafe.Add(b, uint32(a)+1272))
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = cR
	cS = *(*int64)(unsafe.Add(b, uint32(a)+1264))
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = cS
	bJ = Fn10003(m, a+784)
	b = m.M
	if bJ == 0 {
		goto q
	}
	goto p
af:
	if base.F64_ge(d, float64(0)) == 0 {
		goto aq
	}
	if base.F64_lt(d, float64(4.294967296e+09)) != 0 {
		goto ag
	}
aq:
	cX = Fn9997(m, d)
	b = m.M
	E = cX
	goto y
ae:
	ar = base.I64_reinterpret_f64(d)
	if 18444492273895866367 < uint64(ar) {
		goto ar
	}
	as = ar
as:
	E = as
	goto y
ar:
	as = 9221120237041090560
	goto as
g:
	F = at<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(o)) | -2251799813685248
	goto z
ah:
	if base.F64_ge(o, float64(0)) == 0 {
		goto at
	}
	if base.F64_lt(o, float64(4.294967296e+09)) != 0 {
		goto g
	}
at:
	cY = Fn9997(m, o)
	b = m.M
	F = cY
	goto z
ai:
	aw = 9221120237041090560
	goto aj
h:
	G = ax<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(p)) | -2251799813685248
	goto A
ak:
	if base.F64_ge(p, float64(0)) == 0 {
		goto au
	}
	if base.F64_lt(p, float64(4.294967296e+09)) != 0 {
		goto h
	}
au:
	cZ = Fn9997(m, p)
	b = m.M
	G = cZ
	goto A
al:
	aA = 9221120237041090560
	goto am
i:
	H = aB<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(q)) | -2251799813685248
	goto B
an:
	if base.F64_ge(q, float64(0)) == 0 {
		goto av
	}
	if base.F64_lt(q, float64(4.294967296e+09)) != 0 {
		goto i
	}
av:
	c0 = Fn9997(m, q)
	b = m.M
	H = c0
	goto B
ao:
	aE = 9221120237041090560
	goto ap
T:
	if base.F64_ge(d, float64(0)) == 0 {
		goto aw
	}
	if base.F64_lt(d, float64(4.294967296e+09)) != 0 {
		goto U
	}
aw:
	c7 = Fn9997(m, d)
	b = m.M
	I = c7
	goto u
S:
	aI = base.I64_reinterpret_f64(d)
	if 18444492273895866367 < uint64(aI) {
		goto ax
	}
	aJ = aI
ay:
	I = aJ
	goto u
ax:
	aJ = 9221120237041090560
	goto ay
d:
	J = aK<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(r)) | -2251799813685248
	goto v
V:
	if base.F64_ge(r, float64(0)) == 0 {
		goto az
	}
	if base.F64_lt(r, float64(4.294967296e+09)) != 0 {
		goto d
	}
az:
	c8 = Fn9997(m, r)
	b = m.M
	J = c8
	goto v
W:
	aN = 9221120237041090560
	goto X
e:
	K = aO<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(s)) | -2251799813685248
	goto w
Y:
	if base.F64_ge(s, float64(0)) == 0 {
		goto aA
	}
	if base.F64_lt(s, float64(4.294967296e+09)) != 0 {
		goto e
	}
aA:
	c9 = Fn9997(m, s)
	b = m.M
	K = c9
	goto w
Z:
	aR = 9221120237041090560
	goto aa
f:
	L = aS<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(t)) | -2251799813685248
	goto x
ab:
	if base.F64_ge(t, float64(0)) == 0 {
		goto aB
	}
	if base.F64_lt(t, float64(4.294967296e+09)) != 0 {
		goto f
	}
aB:
	da = Fn9997(m, t)
	b = m.M
	L = da
	goto x
ac:
	aV = 9221120237041090560
	goto ad
b:
	ev = *(*int64)(unsafe.Add(b, uint32(a)+1672))
	if ev != 0 {
		goto aC
	}
	eT = *(*float64)(unsafe.Add(b, uint32(a)+1664))
	if base.I32_trunc_sat_f64_u(eT) == 0 {
		goto aD
	}
aC:
	Fn10117(m)
	b = m.M
	ew = *(*int64)(unsafe.Add(b, uint32(a)+1664))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = ew
	ex = *(*int64)(unsafe.Add(b, uint32(a)+1672))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = ex
	Fn9116(m, a+3792, a+80)
	b = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
aD:
	bk = *(*int64)(unsafe.Add(b, uint32(a)+1624))
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = bk
	bl = *(*int64)(unsafe.Add(b, uint32(a)+1616))
	*(*int64)(unsafe.Add(b, uint32(a)+1696)) = bl
	*(*int64)(unsafe.Add(b, uint32(a)+1672)) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+1664)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = bl
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = bk
	Fn10157(m, a+3792, a+64, 896072, 6126144)
	b = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	bm = *(*int64)(unsafe.Add(b, uint32(a)+3800))
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = bm
	bn = *(*int64)(unsafe.Add(b, uint32(a)+3792))
	*(*int64)(unsafe.Add(b, uint32(a)+1632)) = bn
	bo = 4695946473546711040
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = bo
	bp = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = bp
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = bo
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = bp
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = bn
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = bm
	Fn8449(m, a+1600, a, a+48, a+32)
	b = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	co = *(*int32)(unsafe.Add(b, uint32(a)+1704))
	if co == 0 {
		goto aE
	}
	ey = *(*int64)(unsafe.Add(b, uint32(a)+1616))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = ey
	ez = *(*int64)(unsafe.Add(b, uint32(a)+1624))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = ez
	eA = *(*int64)(unsafe.Add(b, uint32(a)+1600))
	*(*int64)(unsafe.Add(b, uint32(a))) = eA
	eB = *(*int64)(unsafe.Add(b, uint32(a)+1608))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = eB
	Fn9166(m, a+3792, a+16, 896072, a, 6126216, 1)
	b = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	bq = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = bq
	*(*int64)(unsafe.Add(b, uint32(l0))) = bq
	m.G0 = a + 3808
	return
M:
	dO = *(*int64)(unsafe.Add(b, uint32(a)+1672))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = dO
	dP = *(*int64)(unsafe.Add(b, uint32(a)+1664))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = dP
	Fn9207(m, a+1360, a+480)
	b = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	eP = *(*float64)(unsafe.Add(b, uint32(a)+1664))
	C = e + base.I32_trunc_sat_f64_u(eP)
	bY = *(*int32)(unsafe.Add(b, uint32(C)))
	if uint32(bY) < 3 {
		goto j
	}
	bZ = *(*int32)(unsafe.Add(b, uint32(C)+8))
	if uint32(bZ) <= 2 {
		goto j
	}
	b0 = *(*int32)(unsafe.Add(b, uint32(C)+4))
	k = *(*int64)(unsafe.Add(b, uint32(e+b0)+16))
	if k == 0 {
		goto j
	}
	if 18444492273895866367 < uint64(k) {
		goto aF
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = k
k:
	a5 = *(*int64)(unsafe.Add(b, uint32(a)+1112))
	if 1 < uint64(a5+-1) {
		goto aG
	}
	bv = *(*float64)(unsafe.Add(b, uint32(a)+1104))
	bw = float64(0)
	if base.F64_gt(bv, bw)|base.F64_lt(bv, bw) != 1 {
		goto l
	}
	goto b
c:
	*(*float64)(unsafe.Add(b, uint32(a)+1120)) = base.F64_convert_i32_u(ad)
	a3 = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = a3
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = a3
	dM = *(*int64)(unsafe.Add(b, uint32(a)+1120))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = dM
	Fn9424(m, a+3792, a+448, f)
	b = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	dN = *(*int64)(unsafe.Add(b, uint32(a)+3800))
	eO = *(*float64)(unsafe.Add(b, uint32(a)+3792))
	P = dN
	V = eO
	goto r
N:
	if j&4398046511104 == 0 {
		goto aH
	}
	af = a + 3792
	*(*int64)(unsafe.Add(b, uint32(af)+8)) = 4
	*(*float64)(unsafe.Add(b, uint32(af))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(j)), float64(2.251799813685248e+15))
	dL = *(*int64)(unsafe.Add(b, uint32(a)+3800))
	eN = *(*float64)(unsafe.Add(b, uint32(a)+3792))
	O = dL
	bu = eN
aI:
	if base.I32_wrap_i64(O) != 0 {
		P = O
		V = bu
		goto r
	}
	goto c
aH:
	O = int64(uint64(j)>>43) & 255
	bu = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	goto aI
j:
	a4 = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = a4
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = a4
	goto k
aF:
	if k&4398046511104 != 0 {
		ag = a + 1104
		*(*int64)(unsafe.Add(b, uint32(ag)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(ag))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
		goto k
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = int64(uint64(k)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+1104)) = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	goto k
l:
	dS = *(*int64)(unsafe.Add(b, uint32(a)+1368))
	*(*int64)(unsafe.Add(b, uint32(a)+1608)) = dS
	dT = *(*int64)(unsafe.Add(b, uint32(a)+1360))
	*(*int64)(unsafe.Add(b, uint32(a)+1600)) = dT
	ah = f
	goto O
aG:
	if a5 == 0 {
		goto l
	}
	dQ = *(*int64)(unsafe.Add(b, uint32(a)+1112))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = dQ
	dR = *(*int64)(unsafe.Add(b, uint32(a)+1104))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = dR
	b1 = Fn10003(m, a+464)
	b = m.M
	if b1 != 0 {
		goto b
	}
	goto l
s:
	by = float64(896256)
	if base.B2i32(i == 0) == 0 {
		goto aJ
	}
	S = 0
	Y = float64(0)
	Z = by
C:
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = 195
	*(*float64)(unsafe.Add(b, uint32(a)+1328)) = Z
	*(*int64)(unsafe.Add(b, uint32(a)+1592)) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+1584)) = g
	d9 = *(*int64)(unsafe.Add(b, uint32(a)+1600))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = d9
	ea = *(*int64)(unsafe.Add(b, uint32(a)+1608))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = ea
	Fn10157(m, a+3792, a+304, 111688, 6125784)
	b = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	ba = *(*int64)(unsafe.Add(b, uint32(a)+3800))
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = ba
	bb = *(*int64)(unsafe.Add(b, uint32(a)+3792))
	*(*int64)(unsafe.Add(b, uint32(a)+1568)) = bb
	cb = *(*int32)(unsafe.Add(b, uint32(h)))
	eb = *(*int64)(unsafe.Add(b, uint32(a)+1624))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = eb
	ec = *(*int64)(unsafe.Add(b, uint32(a)+1616))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = ec
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = bb
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = ba
	ed = *(*int64)(unsafe.Add(b, uint32(a)+1328))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = ed
	ee = *(*int64)(unsafe.Add(b, uint32(a)+1336))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = ee
	Fn8448(m, a+3792, cb, a+288, a+272, a+256)
	b = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	T = S
	aa = Y
	goto R
P:
	if Q == 0 {
		goto t
	}
	dU = *(*int64)(unsafe.Add(b, uint32(a)+3800))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = dU
	dV = *(*int64)(unsafe.Add(b, uint32(a)+3792))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = dV
	b3 = Fn10003(m, a+416)
	b = m.M
	if b3 == 0 {
		goto t
	}
	goto s
aJ:
	ai = base.I32_trunc_sat_f64_u(U)
	b4 = base.B2i32(i != 7)
	if i != 7 {
		goto D
	}
	if ai != 0 {
		goto D
	}
	R = 0
	X = float64(0)
aK:
	if i != 7 {
		goto aL
	}
	if ai == 0 {
		S = R
		Y = X
		Z = by
		goto C
	}
aL:
	d7 = *(*int64)(unsafe.Add(b, uint32(a)+1344))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = d7
	d8 = *(*int64)(unsafe.Add(b, uint32(a)+1352))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = d8
	Fn10157(m, a+3792, a+336, 896072, 6125424)
	b = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	a8 = *(*int64)(unsafe.Add(b, uint32(a)+3800))
	*(*int64)(unsafe.Add(b, uint32(a)+1592)) = a8
	a9 = *(*int64)(unsafe.Add(b, uint32(a)+3792))
	*(*int64)(unsafe.Add(b, uint32(a)+1584)) = a9
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = a9
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = a8
	b9 = Fn10129(m, a+320, 896056, 7)
	b = m.M
	if b9 != 0 {
		goto aM
	}
	bz = float64(896256)
aN:
	S = R
	Y = X
	Z = bz
	goto C
D:
	dW = *(*int64)(unsafe.Add(b, uint32(a)+1344))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = dW
	dX = *(*int64)(unsafe.Add(b, uint32(a)+1352))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = dX
	Fn10157(m, a+3792, a+400, 130624, 6125280)
	b = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	dY = *(*int64)(unsafe.Add(b, uint32(a)+3800))
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = dY
	dZ = *(*int64)(unsafe.Add(b, uint32(a)+3792))
	*(*int64)(unsafe.Add(b, uint32(a)+1568)) = dZ
	d0 = *(*int64)(unsafe.Add(b, uint32(a)+1600))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = d0
	d1 = *(*int64)(unsafe.Add(b, uint32(a)+1608))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = d1
	Fn10157(m, a+1552, a+384, 111688, 6125352)
	b = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	d2 = *(*int64)(unsafe.Add(b, uint32(a)+1576))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = d2
	d3 = *(*int64)(unsafe.Add(b, uint32(a)+1568))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = d3
	d4 = *(*int64)(unsafe.Add(b, uint32(a)+1552))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = d4
	d5 = *(*int64)(unsafe.Add(b, uint32(a)+1560))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = d5
	Fn9900(m, a+1584, a+368, a+352)
	b = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	eQ = *(*float64)(unsafe.Add(b, uint32(a)+1584))
	d6 = *(*int64)(unsafe.Add(b, uint32(a)+1592))
	R = d6
	X = eQ
	goto aK
aM:
	bz = float64(896232)
	goto aN
aE:
	Fn10017(m, 42, 96824)
	b = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
